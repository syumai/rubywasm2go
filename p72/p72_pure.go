package p72

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p62"
	"unsafe"
)

func Fn579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, g9, ha, hb, hc, hd, D, he, hf, hg, hh, hi, hj, hk, hl, hm int32
	var hn, ho, hp, P, R, K, d, ee, cv, cw, E, F, ef, aa, ab, hq int32
	var hr, hs, ht, hu, hv, hw, g, hx, eg, eh, ei, cx, c, hy, ej, hz int32
	var hA, cy, hB, cz, hC, ek, hD, S, h, cA, hE, hF, el, em, en, eo int32
	var hG, ep, cB, eq, hH, hI, hJ, bb, av, af, hK, er, hL, hM, hN, hO int32
	var hP, cC, hQ, hR, hS, bc, bd, es, hT, hU, hV, hW, hX, hY, hZ, et int32
	var h0, h1, eu, aw, h2, ev, h3, h4, cD, h5, h6, h7, h8, ew, h9, ia int32
	var ex, cE, ib, ic, id, ie, ig, ih, cF, ii, ij, ik, ey, ez, il, ac int32
	var im, be, in, io, eA, cG, eB, ip, iq, ir, bf, bg, is, cH, it, iu int32
	var iv, iw, ix, ax, iy, iz, iA, iB, iC, L, ay, T, eC, ag, iD, iE int32
	var iF, iG, iH, iI, iJ, az, iK, aA, iL, iM, cI, cJ, iN, eD, iO, iP int32
	var ah, iQ, eE, iR, U, aB, iS, iT, iU, eF, iV, iW, eG, iX, cK, iY int32
	var iZ, bh, i0, i1, i2, eH, eI, i3, aC, bi, bj, i4, i5, i6, bk, bl int32
	var bm, bn, i7, i8, i9, ja, jb, jc, aD, jd, je, jf, bo, jg, eJ, jh int32
	var cL, cM, ji, cN, jj, jk, jl, jm, jn, cO, jo, jp, jq, bp, eK, eL int32
	var jr, js, jt, ju, jv, jw, jx, bq, jy, jz, cP, V, br, jA, eM, jB int32
	var jC, ai, jD, jE, bs, jF, jG, bt, bu, jH, eN, jI, jJ, aE, aj, jK int32
	var jL, bv, jM, jN, jO, cQ, cR, jP, cS, cT, cU, cV, jQ, jR, jS, jT int32
	var jU, jV, cW, jW, jX, jY, eO, jZ, cX, j0, j1, bw, bx, j2, j3, j4 int32
	var ad, by, W, cY, j5, G, i, j, j6, eP, eQ, cZ, eR, eS, j7, eT int32
	var c0, eU, j8, j9, ka, bz, aF, ak, c1, kb, eV, kc, kd, ke, kf, kg int32
	var c2, kh, ki, kj, bA, bB, eW, kk, kl, km, kn, ko, kp, kq, eX, kr int32
	var ks, eY, aG, kt, eZ, ku, kv, c3, kw, kx, ky, kz, e0, kA, kB, e1 int32
	var c4, kC, kD, kE, kF, kG, kH, c5, kI, kJ, kK, e2, kL, ae, kM, bC int32
	var kN, kO, e3, c6, e4, kP, kQ, kR, bD, bE, kS, c7, kT, kU, kV, kW int32
	var kX, aH, kY, kZ, k0, k1, k2, N, aI, X, e5, al, k3, k4, k5, k6 int32
	var k7, k8, k9, aJ, la, aK, lb, lc, c8, c9, ld, e6, le, lf, am, lg int32
	var e7, lh, Y, aL, li, lj, lk, e8, ll, lm, e9, ln, da, lo, lp, bF int32
	var lq, lr, ls, fa, fb, lt, aM, bG, bH, lu, lv, lw, bI, bJ, bK, bL int32
	var lx, ly, lz, lA, lB, lC, aN, lD, lE, lF, bM, lG, fc, lH, db, bN int32
	var lI, dc, lJ, lK, lL, lM, lN, dd, lO, lP, lQ, bO, fd, fe, lR, lS int32
	var lT, lU, lV, lW, lX, bP, lY, lZ, de, Z, bQ, l4, ff, l5, l6, an int32
	var l7, l8, bR, l9, ma, bS, bT, mb, fg, mc, md, aO, ao, me, mf, bU int32
	var mg, mh, mi, df, dg, mj, dh, di, dj, dk, mk, ml, mm, mn, mo, mp int32
	var dl, mq, mr, ms, fh, mt, dm, mu, mv, bV, mw, mx, my, f, e, l int32
	var fi, mz, bW, mA, fj, dn, fk, bX, fl, mB, do, mC, mD, fm, fn, ap int32
	var C, k, mE, I, Q, fo, fp, bY, fq, aP, dp, bZ, mF, fr, mG, fs int32
	var mH, ft, mI, b0, dq, fu, dr, fv, ds, mJ, fw, fx, fy, dt, b1, fz int32
	var fA, fB, fC, fD, fE, fF, fG, fH, fI, aQ, du, dv, dw, aq, fJ, fK int32
	var fL, fM, b2, dx, fN, fO, b3, b4, dy, dz, aR, b5, fP, fQ, fR, fS int32
	var dA, dB, dC, mK, mL, dD, dE, mM, dF, dG, aS, aT, fT, dH, fU, dI int32
	var dJ, b6, mN, fV, b7, fW, b8, fX, mO, fY, dK, dL, fZ, f0, dM, f1 int32
	var mP, f2, dN, dO, dP, dQ, dR, mQ, f3, dS, dT, ar, as, at, mR, f4 int32
	var mS, mT, au, mU, mV, b9, mW, mX, mY, ca, mZ, m0, cb, m1, aU, m2 int32
	var m3, m4, m5, m6, cc, m7, m8, m9, na, n, f5, f6, f7, nb, nc, nd int32
	var ne, nf, ng, nh, f8, ni, f9, aV, dU, nj, ga, nk, gb, gc, cd, dV int32
	var nl, ce, dW, nm, gd, ge, cf, dX, nn, cg, ch, no, gf, np, nq, gg int32
	var nr, ns, gh, gi, nt, gj, gk, nu, nv, nw, nx, ny, nz, nA, ci, nB int32
	var nC, nD, nE, nF, nG, nH, dY, dZ, nI, aW, nJ, nK, nL, nM, nN, cj int32
	var nO, nP, nQ, nR, o, gl, gm, gn, nS, nT, nU, nV, nW, nX, nY, gp int32
	var nZ, gq, aX, d0, n0, gr, n1, gs, gt, ck, d1, n2, cl, d2, n3, gu int32
	var gv, cm, d3, n4, cn, co, n5, gw, n6, n7, gx, n8, n9, gy, gz, oa int32
	var gA, gB, ob, oc, od, oe, of, og, oh, cp, oi, oj, ok, ol, om, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, on, gC, oo, op int32
	var oq, or, os, gD, ot, ou, d4, cq, ov, ow, ox, oy, oz, oA, oB, gE int32
	var oC, oD, gF, oE, gG, oF, oG, oH, oI, oJ, oK, oL, oM, gH, oN, oO int32
	var oP, oQ, oR, gI, d5, gJ, gK, gL, gM, gN, gO, gP, gQ, d6, gR, gS int32
	var oS, oT, d7, d8, d9, ea, gT, gU, gV, gW, gX, gY, eb, gZ, g0, oU int32
	var oV, J, oW, p, q, r, s, t, u, v, w, x, y, z, A, B int32
	var oX, oY, oZ, o0, o1, o2, H, o3, o4, o5 int32
	var cr, g1, o6, g2, g3, ec, g4, o7, g5, cs, g6, g7, ed, o8, ct, g8 int64
	var cu int64
	_, _ = iT, lj
	O = 0
	g9 = m.G1
	if g9 == 2 {
		goto F
	}
	P = l0
	R = l1
	K = l2
	d = l3
	ee = O
	cv = O
	cw = O
	E = O
	F = O
	ef = O
	aa = O
	ab = O
G:
	hq = m.G1
	if hq == 2 {
		goto H
	}
	g = O
I:
	hx = m.G1
	if hx == 0 {
		goto J
	}
	cx = ee
	c = ef
K:
	hy = m.G1
	ej = 0
	if base.B2i32(hy == ej)|base.B2i32(g == ej) != 0 {
		goto L
	}
	cy = cx
M:
	hB = m.G1
	if hB != 0 {
		goto N
	}
	cz = base.B2i32(cy == 0)
O:
	hC = m.G1
	if hC == 0 {
		goto P
	}
	S = cz
	h = cv
	cA = cw
Q:
	hE = m.G1
	if hE == 0 {
		goto R
	}
	bb = P
	av = R
	af = cA
S:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(g == 1) != 0 {
		goto T
	}
	ac = S
U:
	im = m.G1
	if im != 0 {
		goto V
	}
	be = base.B2i32(ac != 2)
W:
	in = m.G1
	if in == 0 {
		goto X
	}
	bf = be
	bg = av
Y:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(g == 2) != 0 {
		goto Z
	}
	eJ = bf
aa:
	jh = m.G1
	if jh == 0 {
		J = c
		goto b
	}
	cL = eJ
	cM = bg
ab:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(g == 3) != 0 {
		goto ac
	}
	cX = cL
ad:
	j0 = m.G1
	if j0 == 0 {
		goto ae
	}
	bw = cX
	bx = cM
af:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(g == 4) != 0 {
		goto ag
	}
ah:
	j4 = m.G1
	if j4 == 0 {
		goto ai
	}
	ad = bw
	by = bx
	W = ac
	cY = af
n:
	j5 = m.G1
	if j5 == 0 {
		goto aj
	}
	G = cY
	i = aa
	j = ab
ak:
	j6 = m.G1
	if j6 == 0 {
		goto al
	}
	bz = ad
	aF = by
	ak = K
	c1 = W
am:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(g == 5) != 0 {
		goto an
	}
	ae = c1
ao:
	kM = m.G1
	if kM != 0 {
		goto ap
	}
	bC = base.B2i32(ae != 2)
aq:
	kN = m.G1
	if kN == 0 {
		goto ar
	}
	bD = bC
	bE = aF
as:
	kS = m.G1
	if base.B2i32(kS == 0)|base.B2i32(g == 6) != 0 {
		goto at
	}
	fc = bD
au:
	lH = m.G1
	if lH == 0 {
		J = c
		goto b
	}
	db = fc
	bN = bE
av:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(g == 7) != 0 {
		goto aw
	}
	dm = db
ax:
	mu = m.G1
	if mu == 0 {
		goto ay
	}
	bV = dm
az:
	mw = m.G1
	if base.B2i32(mw == 0)|base.B2i32(g == 8) != 0 {
		goto aA
	}
aB:
	my = m.G1
	if my == 0 {
		goto aC
	}
	f = bV
	e = bN
	l = ak
	fi = ae
aD:
	mz = m.G1
	if mz != 0 {
		goto aE
	}
	bW = base.B2i32(h == 65535)
aF:
	mA = m.G1
	if mA == 0 {
		goto aG
	}
	ap = bW
	C = E
	k = F
aH:
	mE = m.G1
	if mE == 0 {
		goto aI
	}
	dT = ap
	ar = h
	as = G
	at = C
aJ:
	mR = m.G1
	if base.B2i32(mR == 0)|base.B2i32(g == 9) != 0 {
		goto aK
	}
	au = dT
aL:
	mU = m.G1
	if mU == 0 {
		goto aM
	}
	b9 = d
aN:
	mW = m.G1
	if base.B2i32(mW == 0)|base.B2i32(g == 10) != 0 {
		goto aO
	}
	ca = b9
aP:
	mZ = m.G1
	if mZ == 0 {
		goto aQ
	}
	cb = ca
aR:
	m1 = m.G1
	if base.B2i32(m1 == 0)|base.B2i32(g == 11) != 0 {
		goto aS
	}
aT:
	nF = m.G1
	if nF == 0 {
		goto aU
	}
	dZ = f
aV:
	nI = m.G1
	if base.B2i32(nI == 0)|base.B2i32(g == 12) != 0 {
		goto aW
	}
aX:
	om = m.G1
	if om == 0 {
		J = c
		goto b
	}
	aY = dZ
	aZ = e
	a0 = l
	a1 = cb
	a2 = au
	a3 = ar
	a4 = as
	a5 = g
	a6 = at
	a7 = k
	a8 = c
	a9 = i
	ba = j
i:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(a5 == 13) != 0 {
		goto aY
	}
aZ:
	oR = m.G1
	if oR == 0 {
		goto a0
	}
	gI = aY
	d5 = aZ
	gJ = a0
	gK = a1
	gL = a2
	gM = a3
	gN = a4
	gO = a5
	gP = a6
	gQ = a7
	d6 = a8
	gR = a9
	gS = ba
a1:
	oS = m.G1
	if oS == 0 {
		goto a2
	}
	d7 = gI
	d8 = d5
	d9 = gJ
	ea = gK
	gT = gL
	gU = gM
	gV = gN
	gW = gO
	gX = gP
	gY = gQ
	eb = d6
	gZ = gR
	g0 = gS
a3:
	oU = m.G1
	if base.B2i32(oU == 0)|base.B2i32(gW == 14) != 0 {
		goto a4
	}
a5:
	J = eb
b:
	oW = m.G1
	if oW == 0 {
		goto a6
	}
a7:
	m.StepsLeft = b
	return
F:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 48
	hd = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(hd)))
	he = *(*int32)(unsafe.Add(a, uint32(D)))
	hf = *(*int32)(unsafe.Add(a, uint32(D)+8))
	hg = *(*int32)(unsafe.Add(a, uint32(D)+12))
	hh = *(*int32)(unsafe.Add(a, uint32(D)+16))
	hi = *(*int32)(unsafe.Add(a, uint32(D)+20))
	hj = *(*int32)(unsafe.Add(a, uint32(D)+24))
	hk = *(*int32)(unsafe.Add(a, uint32(D)+28))
	hl = *(*int32)(unsafe.Add(a, uint32(D)+32))
	hm = *(*int32)(unsafe.Add(a, uint32(D)+36))
	hn = *(*int32)(unsafe.Add(a, uint32(D)+40))
	ho = *(*int32)(unsafe.Add(a, uint32(D)+44))
	hp = *(*int32)(unsafe.Add(a, uint32(D)+4))
	P = he
	R = hp
	K = hf
	d = hg
	ee = hh
	cv = hi
	cw = hj
	E = hk
	F = hl
	ef = hm
	aa = hn
	ab = ho
	goto G
a:
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = B
	oZ = m.G2
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o1 + 4
	o2 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(H))) = p
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(H)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(H)+44)) = A
	o3 = m.G2
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = o5 + 48
	m.StepsLeft = b
	return
H:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 4
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	g = hw
	goto I
J:
	eg = m.G0
	eh = eg - 32
	m.G0 = eh
	ei = 0
	*(*uint16)(unsafe.Add(a, uint32(R)+12)) = uint16(ei)
	*(*int64)(unsafe.Add(a, uint32(R)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = ei
	cx = eg
	c = eh
	goto K
L:
	m.StepsLeft = b - 1
	hz = Fn580(m, P, K, d, 4)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		p = P
		q = R
		r = K
		s = d
		t = cx
		u = cv
		v = cw
		w = E
		x = F
		y = c
		z = aa
		A = ab
		B = 0
		goto a
	}
	cy = hz
	goto M
N:
	cz = cy
	goto O
P:
	if cz != 0 {
		J = c
		goto b
	}
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(K)+12)))
	hD = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	S = hD
	h = ek
	cA = base.B2i32(ek == 65535)
	goto Q
R:
	if cA == 0 {
		goto a8
	}
a9:
	el = base.B2i32(S == 65535)
	if el == 0 {
		goto ba
	}
	en = el
bb:
	eo = 0
	*(*uint16)(unsafe.Add(a, uint32(P)+12)) = uint16(eo)
	*(*int64)(unsafe.Add(a, uint32(P)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = eo
	hG = m.G0
	ep = 16
	cB = hG - ep
	m.G0 = cB
	m.StepsLeft = b - 1
	eq = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cB)+12)) = eq
	hH = *(*int32)(unsafe.Add(a, uint32(eq+28)))
	hI = *(*int32)(unsafe.Add(a, uint32(hH+8)))
	m.G0 = cB + ep
	hJ = *(*int32)(unsafe.Add(a, _consts[0]))
	bb = hI
	av = hJ
	af = en
	goto S
a8:
	hF = base.B2i32(h != 1)
	if h != 1 {
		ad = P
		by = R
		W = S
		cY = hF
		goto n
	}
	goto a9
ba:
	em = base.B2i32(S != 1)
	if S != 1 {
		ad = P
		by = R
		W = S
		cY = em
		goto n
	}
	en = em
	goto bb
T:
	er = 0
	hL = m.G1
	if hL == 2 {
		goto bc
	}
	bc = bb
	bd = av
	es = er
bd:
	hT = m.G1
	if hT == 2 {
		goto be
	}
	et = er
bf:
	h0 = m.G1
	if h0 == 0 {
		goto bg
	}
	aw = es
bh:
	h2 = m.G1
	ev = 0
	if base.B2i32(h2 == ev)|base.B2i32(et == ev) != 0 {
		goto bi
	}
	cD = bc
bj:
	h5 = m.G1
	if h5 == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ez = 1
	il = m.G1
	if il == ez {
		p = bb
		q = av
		r = K
		s = d
		t = S
		u = h
		v = af
		w = E
		x = F
		y = c
		z = aa
		A = ab
		B = ez
		goto a
	}
	ac = ey
	goto U
bc:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 12
	hP = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(hP)))
	hQ = *(*int32)(unsafe.Add(a, uint32(cC)))
	hR = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	bc = hQ
	bd = hR
	es = hS
	goto bd
bl:
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = 0
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 4
	ih = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = bc
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(cF)+8)) = aw
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 12
	ey = 0
	goto o
be:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 4
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	et = hZ
	goto bf
bg:
	h1 = m.G0
	eu = h1 - 16
	m.G0 = eu
	aw = eu
	goto bh
bi:
	m.StepsLeft = b - 1
	h3 = Fn5024(m, bc, 27869648)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		goto bl
	}
	cD = h3
	goto bj
bk:
	if bd == 3249 {
		goto bm
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(cD+24)))
	ew = *(*int32)(unsafe.Add(a, uint32(h8+48)))
	if ew == 0 {
		cE = 2
		goto p
	}
	m.StepsLeft = b - 1
	h9 = Fn9926(m, ew, bd, aw+12)
	a = m.M
	b = m.StepsLeft
	ia = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if h9 != 0 {
		goto bn
	}
	ex = 2
bo:
	cE = ex
p:
	m.G0 = aw + 16
	ey = cE
	goto o
bm:
	h6 = *(*int32)(unsafe.Add(a, uint32(cD+24)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6+52)))
	cE = h7
	goto p
bn:
	ex = ia
	goto bo
V:
	be = bb
	goto W
X:
	if be != 0 {
		cL = be
		cM = av
		goto ab
	}
	io = m.G0
	eA = 16
	cG = io - eA
	m.G0 = cG
	m.StepsLeft = b - 1
	eB = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = eB
	ip = *(*int32)(unsafe.Add(a, uint32(eB+28)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip+8)))
	m.G0 = cG + eA
	ir = *(*int32)(unsafe.Add(a, _consts[0]))
	bf = iq
	bg = ir
	goto Y
Z:
	cH = 0
	it = m.G1
	if it == 2 {
		goto bp
	}
	L = bf
	ay = bg
	T = 1
	eC = cH
	ag = cH
bq:
	iD = m.G1
	if iD == 2 {
		goto br
	}
	az = cH
bs:
	iK = m.G1
	if iK != 0 {
		goto bt
	}
	aA = base.B2i32(L == 0)
bu:
	iL = m.G1
	if iL == 0 {
		goto bv
	}
	cJ = aA
bw:
	iN = m.G1
	eD = 0
	if base.B2i32(iN == eD)|base.B2i32(az == eD) != 0 {
		goto bx
	}
	ah = cJ
by:
	iQ = m.G1
	if iQ == 0 {
		goto bz
	}
	U = L
	aB = ag
bA:
	iS = m.G1
	if iS|aB == 0 {
		goto bB
	}
	iU = m.G1
	if U != 0 {
		goto bC
	}
	eF = 1
bD:
	if eF != 0 {
		goto bE
	}
	bh = U
bF:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(az == 2) != 0 {
		goto bG
	}
	eH = bh
bH:
	eI = eH
bI:
	i3 = m.G1
	if i3 == 0 {
		goto bJ
	}
	aC = eI
	bi = ah
	bj = aB
j:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(az == 3) != 0 {
		goto bK
	}
bL:
	i6 = m.G1
	if i6 == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	jg = m.G1
	if jg == 1 {
		p = bf
		q = bg
		r = K
		s = d
		t = ac
		u = h
		v = af
		w = E
		x = F
		y = c
		z = aa
		A = ab
		B = 2
		goto a
	}
	eJ = bo
	goto aa
bp:
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw - 20
	ix = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(ix)))
	iy = *(*int32)(unsafe.Add(a, uint32(ax)))
	iz = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	iA = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	iB = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	iC = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	L = iy
	ay = iC
	T = iz
	eC = iA
	ag = iB
	goto bq
f:
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = bn
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb + 4
	jc = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bk
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = bm
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf + 20
	bo = 0
	goto e
br:
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG - 4
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	az = iJ
	goto bs
bt:
	aA = eC
	goto bu
bv:
	if aA != 0 {
		aC = L
		bi = aA
		bj = ag
		goto j
	}
	if L&3 != 0 {
		aC = L
		bi = aA
		bj = ag
		goto j
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	cI = iM & 8
	if cI != 0 {
		aC = L
		bi = cI
		bj = ag
		goto j
	}
	cJ = cI
	goto bw
bx:
	m.StepsLeft = b - 1
	iO = Fn5024(m, L, 27869648)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		bk = L
		bl = cJ
		bm = ag
		bn = 0
		goto f
	}
	ah = iO
	goto by
bz:
	eE = *(*int32)(unsafe.Add(a, uint32(ah+24)))
	if ay != 3249 {
		iR = *(*int32)(unsafe.Add(a, uint32(eE+48)))
		U = iR
		aB = base.B2i32(T != 2)
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(eE+52))) = T
	bo = T
	goto e
bB:
	if U == 0 {
		eI = U
		goto bI
	}
	m.StepsLeft = b - 1
	iT = Fn9929(m, U, ay)
	a = m.M
	b = m.StepsLeft
	bo = T
	goto e
bC:
	eF = iU
	goto bD
bE:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(az == 1) != 0 {
		goto bN
	}
	cK = U
bO:
	iY = m.G1
	if iY == 0 {
		goto bP
	}
bQ:
	bh = cK
	goto bF
bN:
	m.StepsLeft = b - 1
	iW = Fn9921(m, 0)
	a = m.M
	b = m.StepsLeft
	eG = 1
	iX = m.G1
	if iX == eG {
		bk = U
		bl = ah
		bm = aB
		bn = eG
		goto f
	}
	cK = iW
	goto bO
bP:
	iZ = *(*int32)(unsafe.Add(a, uint32(ah+24)))
	*(*int32)(unsafe.Add(a, uint32(iZ+48))) = cK
	goto bQ
bG:
	m.StepsLeft = b - 1
	i1 = Fn9927(m, bh, ay, T)
	a = m.M
	b = m.StepsLeft
	i2 = m.G1
	if i2 == 1 {
		bk = bh
		bl = ah
		bm = aB
		bn = 2
		goto f
	}
	eH = i1
	goto bH
bJ:
	bo = T
	goto e
bK:
	m.StepsLeft = b - 1
	Fn5119(m, aC, 25196311, 0)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		bk = aC
		bl = bi
		bm = bj
		bn = 3
		goto f
	}
	goto bL
bM:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	cN = 0
	jj = m.G1
	if jj == 2 {
		goto bR
	}
	bp = ac
	eK = cN
	eL = cN
bS:
	jr = m.G1
	if jr == 2 {
		goto bT
	}
	bq = cN
bU:
	jy = m.G1
	if jy == 0 {
		goto bV
	}
	V = eK
	br = eL
bW:
	jA = m.G1
	eM = 0
	if base.B2i32(jA == eM)|base.B2i32(bq == eM) != 0 {
		goto bX
	}
	ai = bp
bY:
	jD = m.G1
	if jD == 0 {
		goto bZ
	}
	bs = br
b0:
	jF = m.G1
	if jF == 0 {
		goto b1
	}
	bt = ai
	bu = V
b2:
	jH = m.G1
	if base.B2i32(jH == 0)|base.B2i32(bq == 1) != 0 {
		goto b3
	}
b4:
	jJ = m.G1
	if jJ == 0 {
		goto b5
	}
	aE = bt
	aj = bu
b6:
	jK = m.G1
	if jK == 0 {
		goto b7
	}
	bv = aE
b8:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(bq == 2) != 0 {
		goto b9
	}
ca:
	jO = m.G1
	if jO == 0 {
		goto cb
	}
	cQ = bv
	cR = aj
q:
	jP = m.G1
	if jP == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	jZ = m.G1
	if jZ == 1 {
		p = cL
		q = cM
		r = K
		s = d
		t = ac
		u = h
		v = af
		w = E
		x = F
		y = c
		z = aa
		A = ab
		B = 3
		goto a
	}
	cX = eO
	goto ad
bR:
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm - 12
	jn = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(jn)))
	jo = *(*int32)(unsafe.Add(a, uint32(cO)))
	jp = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	jq = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	bp = jo
	eK = jq
	eL = jp
	goto bS
k:
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = cV
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU + 4
	jV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cS
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(cW)+8)) = cU
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 12
	eO = 0
	goto r
bT:
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju - 4
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	bq = jx
	goto bU
bV:
	jz = m.G0
	cP = jz - 32
	m.G0 = cP
	V = cP
	br = cP + 28
	goto bW
bX:
	m.StepsLeft = b - 1
	jB = Fn7372(m, bp, br)
	a = m.M
	b = m.StepsLeft
	jC = m.G1
	if jC == 1 {
		cS = bp
		cT = V
		cU = br
		cV = 0
		goto k
	}
	ai = jB
	goto bY
bZ:
	jE = *(*int32)(unsafe.Add(a, uint32(V)+28))
	bs = base.B2i32(jE == 0)
	goto b0
b1:
	if bs != 0 {
		aE = ai
		aj = V
		goto b6
	}
	if 4294934527 < uint32(ai) {
		cQ = ai
		cR = V
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = ai
	jG = *(*int32)(unsafe.Add(a, _consts[1]))
	bt = jG
	bu = V + 16
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn4979(m, bt, 25366984, bu)
	a = m.M
	b = m.StepsLeft
	eN = 1
	jI = m.G1
	if jI == eN {
		cS = bt
		cT = bu
		cU = bs
		cV = eN
		goto k
	}
	goto b4
b5:
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	if uint32(aE) < 65536 {
		cQ = aE
		cR = aj
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aE
	jL = *(*int32)(unsafe.Add(a, _consts[1]))
	bv = jL
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn4979(m, bv, 25367037, aj)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == 1 {
		cS = bv
		cT = aj
		cU = bs
		cV = 2
		goto k
	}
	goto ca
cb:
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	m.G0 = cR + 32
	eO = cQ & 65535
	goto r
ae:
	if cX&2 == 0 {
		J = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25368903
	j1 = *(*int32)(unsafe.Add(a, _consts[2]))
	bw = j1
	bx = c + 16
	goto af
ag:
	m.StepsLeft = b - 1
	Fn4979(m, bw, 25208518, bx)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		p = bw
		q = bx
		r = K
		s = d
		t = ac
		u = h
		v = af
		w = E
		x = F
		y = c
		z = aa
		A = ab
		B = 4
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	G = base.B2i32(W == 65535)
	i = base.I32_extend16_s(W)
	j = base.I32_extend16_s(h)
	goto ak
al:
	if G == 0 {
		goto cd
	}
	eQ = W
ce:
	*(*int64)(unsafe.Add(a, uint32(ad)+4)) = 1
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = cZ
	eR = base.B2i32(cZ < i)
	if eR^base.B2i32(j <= cZ) != 0 {
		goto cf
	}
	eS = -3
cg:
	*(*uint16)(unsafe.Add(a, uint32(ad)+12)) = uint16(eS)
	j7 = m.G0
	eT = 16
	c0 = j7 - eT
	m.G0 = c0
	m.StepsLeft = b - 1
	eU = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c0)+12)) = eU
	j8 = *(*int32)(unsafe.Add(a, uint32(eU+28)))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8+8)))
	m.G0 = c0 + eT
	ka = *(*int32)(unsafe.Add(a, _consts[0]))
	bz = j9
	aF = ka
	ak = eR
	c1 = eQ
	goto am
cd:
	eP = base.B2i32(W != 1)
	if W != 1 {
		f = ad
		e = by
		l = K
		fi = eP
		goto aD
	}
	eQ = eP
	goto ce
cf:
	eS = 3
	goto cg
an:
	eV = 0
	kc = m.G1
	if kc == 2 {
		goto ch
	}
	bA = bz
	bB = aF
	eW = eV
ci:
	kk = m.G1
	if kk == 2 {
		goto cj
	}
	eX = eV
ck:
	kr = m.G1
	if kr == 0 {
		goto cl
	}
	aG = eW
cm:
	kt = m.G1
	eZ = 0
	if base.B2i32(kt == eZ)|base.B2i32(eX == eZ) != 0 {
		goto cn
	}
	c3 = bA
co:
	kw = m.G1
	if kw == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	kL = m.G1
	if kL == 1 {
		p = bz
		q = aF
		r = ak
		s = d
		t = c1
		u = h
		v = G
		w = E
		x = F
		y = c
		z = i
		A = j
		B = 5
		goto a
	}
	ae = e2
	goto ao
ch:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 12
	kg = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(kg)))
	kh = *(*int32)(unsafe.Add(a, uint32(c2)))
	ki = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	kj = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	bA = kh
	bB = ki
	eW = kj
	goto ci
cq:
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = 0
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG + 4
	kH = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = bA
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(c5)+8)) = aG
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK + 12
	e2 = 0
	goto s
cj:
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn - 4
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	eX = kq
	goto ck
cl:
	ks = m.G0
	eY = ks - 16
	m.G0 = eY
	aG = eY
	goto cm
cn:
	m.StepsLeft = b - 1
	ku = Fn5024(m, bA, 27869648)
	a = m.M
	b = m.StepsLeft
	kv = m.G1
	if kv == 1 {
		goto cq
	}
	c3 = ku
	goto co
cp:
	if bB == 3249 {
		goto cr
	}
	kz = *(*int32)(unsafe.Add(a, uint32(c3+24)))
	e0 = *(*int32)(unsafe.Add(a, uint32(kz+48)))
	if e0 == 0 {
		c4 = 2
		goto t
	}
	m.StepsLeft = b - 1
	kA = Fn9926(m, e0, bB, aG+12)
	a = m.M
	b = m.StepsLeft
	kB = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	if kA != 0 {
		goto cs
	}
	e1 = 2
ct:
	c4 = e1
t:
	m.G0 = aG + 16
	e2 = c4
	goto s
cr:
	kx = *(*int32)(unsafe.Add(a, uint32(c3+24)))
	ky = *(*int32)(unsafe.Add(a, uint32(kx+52)))
	c4 = ky
	goto t
cs:
	e1 = kB
	goto ct
ap:
	bC = bz
	goto aq
ar:
	if bC != 0 {
		db = bC
		bN = aF
		goto av
	}
	kO = m.G0
	e3 = 16
	c6 = kO - e3
	m.G0 = c6
	m.StepsLeft = b - 1
	e4 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c6)+12)) = e4
	kP = *(*int32)(unsafe.Add(a, uint32(e4+28)))
	kQ = *(*int32)(unsafe.Add(a, uint32(kP+8)))
	m.G0 = c6 + e3
	kR = *(*int32)(unsafe.Add(a, _consts[0]))
	bD = kQ
	bE = kR
	goto as
at:
	c7 = 0
	kT = m.G1
	if kT == 2 {
		goto cu
	}
	N = bD
	aI = bE
	X = 1
	e5 = c7
	al = c7
cv:
	k3 = m.G1
	if k3 == 2 {
		goto cw
	}
	aJ = c7
cx:
	la = m.G1
	if la != 0 {
		goto cy
	}
	aK = base.B2i32(N == 0)
cz:
	lb = m.G1
	if lb == 0 {
		goto cA
	}
	c9 = aK
cB:
	ld = m.G1
	e6 = 0
	if base.B2i32(ld == e6)|base.B2i32(aJ == e6) != 0 {
		goto cC
	}
	am = c9
cD:
	lg = m.G1
	if lg == 0 {
		goto cE
	}
	Y = N
	aL = al
cF:
	li = m.G1
	if li|aL == 0 {
		goto cG
	}
	lk = m.G1
	if Y != 0 {
		goto cH
	}
	e8 = 1
cI:
	if e8 != 0 {
		goto cJ
	}
	bF = Y
cK:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(aJ == 2) != 0 {
		goto cL
	}
	fa = bF
cM:
	fb = fa
cN:
	lt = m.G1
	if lt == 0 {
		goto cO
	}
	aM = fb
	bG = am
	bH = aL
l:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(aJ == 3) != 0 {
		goto cP
	}
cQ:
	lw = m.G1
	if lw == 0 {
		goto cR
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	lG = m.G1
	if lG == 1 {
		p = bD
		q = bE
		r = ak
		s = d
		t = ae
		u = h
		v = G
		w = E
		x = F
		y = c
		z = i
		A = j
		B = 6
		goto a
	}
	fc = bM
	goto au
cu:
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW - 20
	kX = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(kX)))
	kY = *(*int32)(unsafe.Add(a, uint32(aH)))
	kZ = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	k0 = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	k1 = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	k2 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	N = kY
	aI = k2
	X = kZ
	e5 = k0
	al = k1
	goto cv
h:
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = bL
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB + 4
	lC = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = bI
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = bJ
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = bK
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF + 20
	bM = 0
	goto g
cw:
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 - 4
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	aJ = k9
	goto cx
cy:
	aK = e5
	goto cz
cA:
	if aK != 0 {
		aM = N
		bG = aK
		bH = al
		goto l
	}
	if N&3 != 0 {
		aM = N
		bG = aK
		bH = al
		goto l
	}
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	c8 = lc & 8
	if c8 != 0 {
		aM = N
		bG = c8
		bH = al
		goto l
	}
	c9 = c8
	goto cB
cC:
	m.StepsLeft = b - 1
	le = Fn5024(m, N, 27869648)
	a = m.M
	b = m.StepsLeft
	lf = m.G1
	if lf == 1 {
		bI = N
		bJ = c9
		bK = al
		bL = 0
		goto h
	}
	am = le
	goto cD
cE:
	e7 = *(*int32)(unsafe.Add(a, uint32(am+24)))
	if aI != 3249 {
		lh = *(*int32)(unsafe.Add(a, uint32(e7+48)))
		Y = lh
		aL = base.B2i32(X != 2)
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(e7+52))) = X
	bM = X
	goto g
cG:
	if Y == 0 {
		fb = Y
		goto cN
	}
	m.StepsLeft = b - 1
	lj = Fn9929(m, Y, aI)
	a = m.M
	b = m.StepsLeft
	bM = X
	goto g
cH:
	e8 = lk
	goto cI
cJ:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(aJ == 1) != 0 {
		goto cS
	}
	da = Y
cT:
	lo = m.G1
	if lo == 0 {
		goto cU
	}
cV:
	bF = da
	goto cK
cS:
	m.StepsLeft = b - 1
	lm = Fn9921(m, 0)
	a = m.M
	b = m.StepsLeft
	e9 = 1
	ln = m.G1
	if ln == e9 {
		bI = Y
		bJ = am
		bK = aL
		bL = e9
		goto h
	}
	da = lm
	goto cT
cU:
	lp = *(*int32)(unsafe.Add(a, uint32(am+24)))
	*(*int32)(unsafe.Add(a, uint32(lp+48))) = da
	goto cV
cL:
	m.StepsLeft = b - 1
	lr = Fn9927(m, bF, aI, X)
	a = m.M
	b = m.StepsLeft
	ls = m.G1
	if ls == 1 {
		bI = bF
		bJ = am
		bK = aL
		bL = 2
		goto h
	}
	fa = lr
	goto cM
cO:
	bM = X
	goto g
cP:
	m.StepsLeft = b - 1
	Fn5119(m, aM, 25196311, 0)
	a = m.M
	b = m.StepsLeft
	lv = m.G1
	if lv == 1 {
		bI = aM
		bJ = bG
		bK = bH
		bL = 3
		goto h
	}
	goto cQ
cR:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	dc = 0
	lJ = m.G1
	if lJ == 2 {
		goto cW
	}
	bO = ae
	fd = dc
	fe = dc
cX:
	lR = m.G1
	if lR == 2 {
		goto cY
	}
	bP = dc
cZ:
	lY = m.G1
	if lY == 0 {
		goto c0
	}
	Z = fd
	bQ = fe
c1:
	l4 = m.G1
	ff = 0
	if base.B2i32(l4 == ff)|base.B2i32(bP == ff) != 0 {
		goto c2
	}
	an = bO
c3:
	l7 = m.G1
	if l7 == 0 {
		goto c4
	}
	bR = bQ
c5:
	l9 = m.G1
	if l9 == 0 {
		goto c6
	}
	bS = an
	bT = Z
c7:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(bP == 1) != 0 {
		goto c8
	}
c9:
	md = m.G1
	if md == 0 {
		goto da
	}
	aO = bS
	ao = bT
db:
	me = m.G1
	if me == 0 {
		goto dc
	}
	bU = aO
dd:
	mg = m.G1
	if base.B2i32(mg == 0)|base.B2i32(bP == 2) != 0 {
		goto de
	}
df:
	mi = m.G1
	if mi == 0 {
		goto dg
	}
	df = bU
	dg = ao
u:
	mj = m.G1
	if mj == 0 {
		goto dh
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	mt = m.G1
	if mt == 1 {
		p = db
		q = bN
		r = ak
		s = d
		t = ae
		u = h
		v = G
		w = E
		x = F
		y = c
		z = i
		A = j
		B = 7
		goto a
	}
	dm = fh
	goto ax
cW:
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM - 12
	lN = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(lN)))
	lO = *(*int32)(unsafe.Add(a, uint32(dd)))
	lP = *(*int32)(unsafe.Add(a, uint32(dd)+8))
	lQ = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	bO = lO
	fd = lQ
	fe = lP
	goto cX
m:
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = dk
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo + 4
	mp = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dh
	*(*int32)(unsafe.Add(a, uint32(dl)+4)) = di
	*(*int32)(unsafe.Add(a, uint32(dl)+8)) = dj
	mq = m.G2
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ms + 12
	fh = 0
	goto v
cY:
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU - 4
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	bP = lX
	goto cZ
c0:
	lZ = m.G0
	de = lZ - 32
	m.G0 = de
	Z = de
	bQ = de + 28
	goto c1
c2:
	m.StepsLeft = b - 1
	l5 = Fn7372(m, bO, bQ)
	a = m.M
	b = m.StepsLeft
	l6 = m.G1
	if l6 == 1 {
		dh = bO
		di = Z
		dj = bQ
		dk = 0
		goto m
	}
	an = l5
	goto c3
c4:
	l8 = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	bR = base.B2i32(l8 == 0)
	goto c5
c6:
	if bR != 0 {
		aO = an
		ao = Z
		goto db
	}
	if 4294934527 < uint32(an) {
		df = an
		dg = Z
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = an
	ma = *(*int32)(unsafe.Add(a, _consts[1]))
	bS = ma
	bT = Z + 16
	goto c7
c8:
	m.StepsLeft = b - 1
	Fn4979(m, bS, 25366984, bT)
	a = m.M
	b = m.StepsLeft
	fg = 1
	mc = m.G1
	if mc == fg {
		dh = bS
		di = bT
		dj = bR
		dk = fg
		goto m
	}
	goto c9
da:
	base.Wasm_trap_unreachable()
	for {
	}
dc:
	if uint32(aO) < 65536 {
		df = aO
		dg = ao
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aO
	mf = *(*int32)(unsafe.Add(a, _consts[1]))
	bU = mf
	goto dd
de:
	m.StepsLeft = b - 1
	Fn4979(m, bU, 25367037, ao)
	a = m.M
	b = m.StepsLeft
	mh = m.G1
	if mh == 1 {
		dh = bU
		di = ao
		dj = bR
		dk = 2
		goto m
	}
	goto df
dg:
	base.Wasm_trap_unreachable()
	for {
	}
dh:
	m.G0 = dg + 32
	fh = df & 65535
	goto v
ay:
	if dm&16 == 0 {
		J = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 25225944
	mv = *(*int32)(unsafe.Add(a, _consts[2]))
	bV = mv
	goto az
aA:
	m.StepsLeft = b - 1
	Fn4979(m, bV, 25208518, c)
	a = m.M
	b = m.StepsLeft
	mx = m.G1
	if mx == 1 {
		p = bV
		q = bN
		r = ak
		s = d
		t = ae
		u = h
		v = G
		w = E
		x = F
		y = c
		z = i
		A = j
		B = 8
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	bW = fi
	goto aF
aG:
	fj = 0
	if base.B2i32(bW == fj)&base.B2i32(h != 1) != fj {
		fm = *(*int32)(unsafe.Add(a, uint32(l)+4))
		fn = *(*int32)(unsafe.Add(a, uint32(e)))
		ap = base.B2i32(uint32(fn) < uint32(fm))
		C = fm
		k = fn
		goto aH
	}
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = dn
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 1
	if base.B2i32(j <= dn)^base.B2i32(dn < i) != 0 {
		goto di
	}
	fk = -1
dj:
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(fk)
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bX
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 1
	fl = int32(*(*int16)(unsafe.Add(a, uint32(l)+12)))
	mB = int32(*(*int16)(unsafe.Add(a, uint32(d)+12)))
	do = base.B2i32(bX < mB)
	mC = base.B2i32(base.B2i32(fl <= bX) == do)
	if base.B2i32(fl <= bX) == do {
		gI = mC
		d5 = e
		gJ = do
		gK = d
		gL = bW
		gM = h
		gN = G
		gO = g
		gP = E
		gQ = F
		d6 = c
		gR = i
		gS = j
		goto a1
	}
	mD = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(mD)
	J = c
	goto b
di:
	fk = 1
	goto dj
aI:
	if ap != 0 {
		aY = f
		aZ = e
		a0 = l
		a1 = d
		a2 = ap
		a3 = h
		a4 = G
		a5 = g
		a6 = C
		a7 = k
		a8 = c
		a9 = i
		ba = j
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(k) <= uint32(I+Q-2) {
		aY = f
		aZ = e
		a0 = l
		a1 = d
		a2 = ap
		a3 = h
		a4 = G
		a5 = g
		a6 = C
		a7 = k
		a8 = c
		a9 = i
		ba = j
		goto i
	}
	if base.B2i32(99 < uint32(I))&base.B2i32(100 <= uint32(Q)) != 0 {
		d7 = f
		d8 = e
		d9 = l
		ea = d
		gT = ap
		gU = h
		gV = G
		gW = g
		gX = C
		gY = k
		eb = c
		gZ = i
		g0 = j
		goto a3
	}
	if C == 0 {
		dt = h
		b1 = G
		goto w
	}
	fo = C & 3
	fp = 0
	if 4 <= uint32(C) {
		goto dk
	}
	dq = fp
dl:
	fu = dq<<2 + 16
	dr = fu + l
	fv = fo
	ds = e + fu
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = mJ
	fw = 4
	fx = ds + fw
	fy = fv - 1
	if fy != 0 {
		dr = dr + fw
		fv = fy
		ds = fx
		goto dm
	}
	dt = fx
	b1 = dq
w:
	if uint32(k) <= uint32(C) {
		goto x
	}
	fz = (k - C) << 2
	if fz == 0 {
		goto x
	}
	base.MemoryFill(m, C<<2+e+16, int32(0), fz)
x:
	if Q == 0 {
		goto y
	}
	fA = Q << 2
	if fA == 0 {
		goto y
	}
	base.MemoryFill(m, f+16, int32(0), fA)
y:
	cr = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	if uint32(I) <= 1 {
		goto dn
	}
	o6 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+20)))
	g2 = o6 + cr*1000000000
	g3 = cr + 1
	ec = g2 + base.I64_extend_i32_u(base.B2i32(I != 2))
	g4 = g2
do:
	if Q == 0 {
		dP = dt
		dQ = b1
		dR = C
		goto z
	}
	fB = e + 16
	if uint32(Q) < uint32(k) {
		goto dp
	}
	fC = k
dq:
	fD = 1
	if uint32(I) <= uint32(fD) {
		goto dr
	}
	fE = I
ds:
	fF = 16
	fG = 24
	fH = 2
	fI = f + fF
	aQ = 0
	du = b1
	dv = C
	dw = e + fG
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = aQ + 1
	fJ = aQ << 2
	fK = fB + fJ
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	if fL != 0 {
		goto du
	}
	dN = du
	dO = dv
dv:
	if fC != aq {
		aQ = aq
		du = dN
		dv = dO
		dw = dw + 4
		goto dt
	}
	dP = aq
	dQ = dN
	dR = dO
z:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Q
	mQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = mQ
	f3 = 0
	if base.B2i32(j <= f3)^base.B2i32(f3 < i) != 0 {
		goto dw
	}
	dS = -2
dx:
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(dS)
	dT = dS
	ar = dP
	as = dQ
	at = dR
	goto aJ
dk:
	bY = 0
	fq = fp
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = e + bY
	dp = 16
	bZ = l + bY
	mF = *(*int32)(unsafe.Add(a, uint32(bZ+dp)))
	*(*int32)(unsafe.Add(a, uint32(aP+dp))) = mF
	fr = 20
	mG = *(*int32)(unsafe.Add(a, uint32(bZ+fr)))
	*(*int32)(unsafe.Add(a, uint32(aP+fr))) = mG
	fs = 24
	mH = *(*int32)(unsafe.Add(a, uint32(bZ+fs)))
	*(*int32)(unsafe.Add(a, uint32(aP+fs))) = mH
	ft = 28
	mI = *(*int32)(unsafe.Add(a, uint32(bZ+ft)))
	*(*int32)(unsafe.Add(a, uint32(aP+ft))) = mI
	b0 = fq + 4
	if C&-4 != b0 {
		bY = bY + dp
		fq = b0
		goto dy
	}
	if fo == 0 {
		dt = aP
		b1 = b0
		goto w
	}
	dq = b0
	goto dl
dn:
	g1 = cr * 1000000000
	g3 = cr
	ec = g1
	g4 = g1
	goto do
dp:
	fC = Q
	goto dq
dr:
	fE = fD
	goto ds
du:
	fM = aQ + (I - 1)
	b2 = fJ + fI
	dx = aq << 2
	fN = fI + dx
	fO = fL
	b3 = dx
	b4 = du
	dy = dv
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aq) < uint32(k) {
		goto dA
	}
	g5 = 0
dB:
	cs = g5 + base.I64_extend_i32_u(fO)*1000000000
	if cs == g4 {
		goto dC
	}
	if uint64(cs) < uint64(ec) {
		dD = b3
		dE = b4
		goto A
	}
	mL = *(*int32)(unsafe.Add(a, uint32(b2)))
	g6 = base.I64_div_u_s(cs, ec)
	*(*int32)(unsafe.Add(a, uint32(b2))) = mL + base.I32_wrap_i64(g6)
	dF = b3
	dG = b4
	ed = g6
	aS = fM
B:
	if uint32(k) <= uint32(aS) {
		aY = f
		aZ = e
		a0 = l
		a1 = d
		a2 = aS
		a3 = dF
		a4 = dG
		a5 = g
		a6 = dy
		a7 = k
		a8 = c
		a9 = i
		ba = j
		goto i
	}
	aT = e + fF + aS<<2
	fT = fE
	dH = I<<(uint(fH)%32) + d + 12
	fU = 0
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o8 = int64(*(*uint32)(unsafe.Add(a, uint32(dH))))
	ct = ed * o8
	if uint64(ct) < 1000000000 {
		goto dE
	}
	g8 = base.I64_div_u_s(ct, int64(1000000000))
	cu = g8&4294967295*-1000000000 + ct
	dI = base.I32_wrap_i64(g8)
dF:
	dJ = *(*int32)(unsafe.Add(a, uint32(aT)))
	b6 = dJ - base.I32_wrap_i64(cu)
	mN = base.B2i32(uint64(base.I64_extend_i32_u(dJ)) < uint64(cu))
	if uint64(base.I64_extend_i32_u(dJ)) < uint64(cu) {
		goto dG
	}
	fV = b6
dH:
	*(*int32)(unsafe.Add(a, uint32(aT))) = fV
	b7 = fU + mN + dI
	if b7 == 0 {
		goto dI
	}
	fW = aT - 4
	b8 = *(*int32)(unsafe.Add(a, uint32(fW)))
	fX = b8 - b7
	mO = base.B2i32(uint32(b8) < uint32(b7))
	if uint32(b8) < uint32(b7) {
		goto dJ
	}
	fY = fX
dK:
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY
	dK = b8
	dL = mO
dL:
	fZ = 4
	f0 = dH - fZ
	dM = aT - fZ
	f1 = fT - 1
	if f1 != 0 {
		aT = dM
		fT = f1
		dH = f0
		fU = dL
		goto dD
	}
	mP = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = mP - dL
	f2 = *(*int32)(unsafe.Add(a, uint32(fK)))
	if f2 != 0 {
		fO = f2
		b3 = f0
		b4 = dK
		dy = b6
		goto dz
	}
	dN = dK
	dO = b6
	goto dv
A:
	if uint32(Q) <= uint32(aq) {
		dP = dD
		dQ = dE
		dR = dy
		goto z
	}
	mM = *(*int32)(unsafe.Add(a, uint32(fN)))
	g7 = base.I64_div_u_s(cs, g3)
	*(*int32)(unsafe.Add(a, uint32(fN))) = mM + base.I32_wrap_i64(g7)
	dF = dD
	dG = dE
	ed = g7
	aS = aQ + I
	goto B
dA:
	o7 = int64(*(*uint32)(unsafe.Add(a, uint32(dx+fB))))
	g5 = o7
	goto dB
dC:
	if uint32(I) < 3 {
		dB = b3
		dC = b4
		goto C
	}
	dz = d + fG
	aR = dw
	b5 = I - fH
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aR)))
	fQ = *(*int32)(unsafe.Add(a, uint32(dz)))
	if uint32(fP) < uint32(fQ) {
		dD = aR
		dE = b5
		goto A
	}
	if uint32(fQ) < uint32(fP) {
		dB = aR
		dC = b5
		goto C
	}
	fR = 4
	fS = aR + fR
	dA = b5 - 1
	if dA != 0 {
		dz = dz + fR
		aR = fS
		b5 = dA
		goto dM
	}
	dB = fS
	dC = dA
C:
	mK = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = mK + 1
	dF = dB
	dG = dC
	ed = 1
	aS = fM
	goto B
dE:
	cu = ct
	dI = 0
	goto dF
dG:
	fV = b6 + 1000000000
	goto dH
dI:
	dK = dI
	dL = 0
	goto dL
dJ:
	fY = fX + 1000000000
	goto dK
dw:
	dS = 2
	goto dx
aK:
	f4 = 1
	m.StepsLeft = b - 1
	mS = Fn581(m, f, f4)
	a = m.M
	b = m.StepsLeft
	mT = m.G1
	if mT == f4 {
		p = f
		q = e
		r = l
		s = d
		t = dT
		u = ar
		v = as
		w = at
		x = k
		y = c
		z = i
		A = j
		B = 9
		goto a
	}
	au = mS
	goto aL
aM:
	if au == 0 {
		J = c
		goto b
	}
	mV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b9 = 0 - mV
	goto aN
aO:
	m.StepsLeft = b - 1
	mX = Fn581(m, f, b9)
	a = m.M
	b = m.StepsLeft
	mY = m.G1
	if mY == 1 {
		p = f
		q = e
		r = l
		s = b9
		t = au
		u = ar
		v = as
		w = at
		x = k
		y = c
		z = i
		A = j
		B = 10
		goto a
	}
	ca = mX
	goto aP
aQ:
	m0 = base.B2i32(ca == 0)
	if ca == 0 {
		J = c
		goto b
	}
	cb = m0
	goto aR
aS:
	aU = 0
	m2 = m.G1
	if m2 == 2 {
		goto dN
	}
	n = f
	f5 = aU
	f6 = aU
	f7 = aU
dO:
	nb = m.G1
	if nb == 2 {
		goto dP
	}
	f8 = aU
dQ:
	ni = m.G1
	if ni == 0 {
		goto dR
	}
	aV = aU
	dU = f5
dS:
	nj = m.G1
	if nj == 0 {
		goto dT
	}
	gb = aV
	gc = dU
	cd = f6
	dV = f7
dU:
	nl = m.G1
	if nl == 0 {
		goto dV
	}
	cg = gc
	ch = dV
dW:
	no = m.G1
	gf = 0
	if base.B2i32(no == gf)|base.B2i32(f8 == gf) != 0 {
		goto dX
	}
	gg = cg
dY:
	nr = m.G1
	if nr == 0 {
		goto dZ
	}
	gi = ch
d0:
	nt = m.G1
	if nt == 0 {
		goto d1
	}
D:
	nu = m.G1
	if nu == 0 {
		goto d2
	}
c:
	nE = m.G1
	if nE == 1 {
		p = f
		q = e
		r = l
		s = cb
		t = au
		u = ar
		v = as
		w = at
		x = k
		y = c
		z = i
		A = j
		B = 11
		goto a
	}
	goto aT
dN:
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 - 16
	m6 = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(m6)))
	m7 = *(*int32)(unsafe.Add(a, uint32(cc)))
	m8 = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	m9 = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	na = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	n = m7
	f5 = m8
	f6 = na
	f7 = m9
	goto dO
d3:
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = 0
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz + 4
	nA = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = n
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = ch
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = cd
	nB = m.G2
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = nD + 16
	goto c
dP:
	nc = m.G2
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = ne - 4
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	f8 = nh
	goto dQ
dR:
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(n)+12)))
	aV = f9
	dU = base.B2i32(3 < uint32(f9))
	goto dS
dT:
	if base.B2i32(dU == 0)&base.B2i32(aV != 2) != 0 {
		goto D
	}
	ga = aV - 65533
	switch ga {
	case 0, 2:
		goto D
	default:
	}
	nk = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gb = nk
	gc = ga
	cd = n + 16
	dV = base.I32_extend16_s(aV)
	goto dU
dV:
	ce = gb
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ce == 0 {
		gi = dV
		goto d0
	}
	dW = ce - 1
	nm = *(*int32)(unsafe.Add(a, uint32(cd+dW<<2)))
	if nm == 0 {
		ce = dW
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ce
	gd = 1
	ge = n + 12
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = gd - 1
	dX = ge + 4
	nn = *(*int32)(unsafe.Add(a, uint32(dX)))
	if nn == 0 {
		gd = cf
		ge = dX
		goto d5
	}
	if cf == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = dW + cf + 1
	cg = cf
	ch = dX
	goto dW
dX:
	m.StepsLeft = b - 1
	np = Fn581(m, n, cg)
	a = m.M
	b = m.StepsLeft
	nq = m.G1
	if nq == 1 {
		goto d3
	}
	gg = np
	goto dY
dZ:
	if gg == 0 {
		goto c
	}
	ns = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gh = ns << 2
	if gh == 0 {
		goto c
	}
	base.MemoryCopy(m, cd, ch, gh)
	goto c
d1:
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 1
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = gj
	if gi <= gj {
		goto d6
	}
	gk = 1
d7:
	*(*uint16)(unsafe.Add(a, uint32(n)+12)) = uint16(gk)
	goto c
d6:
	gk = -1
	goto d7
d2:
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	goto c
aU:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	nG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = nG
	nH = int32(*(*int16)(unsafe.Add(a, uint32(l)+12)))
	if 0 < nH {
		goto d8
	}
	dY = -2
d9:
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(dY)
	dZ = dY
	goto aV
d8:
	dY = 2
	goto d9
aW:
	aW = 0
	nJ = m.G1
	if nJ == 2 {
		goto ea
	}
	o = e
	gl = aW
	gm = aW
	gn = aW
eb:
	nS = m.G1
	if nS == 2 {
		goto ec
	}
	gp = aW
ed:
	nZ = m.G1
	if nZ == 0 {
		goto ee
	}
	aX = aW
	d0 = gl
ef:
	n0 = m.G1
	if n0 == 0 {
		goto eg
	}
	gs = aX
	gt = d0
	ck = gm
	d1 = gn
eh:
	n2 = m.G1
	if n2 == 0 {
		goto ei
	}
	cn = gt
	co = d1
ej:
	n5 = m.G1
	gw = 0
	if base.B2i32(n5 == gw)|base.B2i32(gp == gw) != 0 {
		goto ek
	}
	gx = cn
el:
	n8 = m.G1
	if n8 == 0 {
		goto em
	}
	gz = co
en:
	oa = m.G1
	if oa == 0 {
		goto eo
	}
E:
	ob = m.G1
	if ob == 0 {
		goto ep
	}
d:
	ol = m.G1
	if ol == 1 {
		p = dZ
		q = e
		r = l
		s = cb
		t = au
		u = ar
		v = as
		w = at
		x = k
		y = c
		z = i
		A = j
		B = 12
		goto a
	}
	goto aX
ea:
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM - 16
	nN = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(nN)))
	nO = *(*int32)(unsafe.Add(a, uint32(cj)))
	nP = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	nQ = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	nR = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	o = nO
	gl = nP
	gm = nR
	gn = nQ
	goto eb
eq:
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(od))) = 0
	oe = m.G2
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = og + 4
	oh = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = o
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(cp)+8)) = co
	*(*int32)(unsafe.Add(a, uint32(cp)+12)) = ck
	oi = m.G2
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(oi))) = ok + 16
	goto d
ec:
	nT = m.G2
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = nV - 4
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	gp = nY
	goto ed
ee:
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(o)+12)))
	aX = gq
	d0 = base.B2i32(3 < uint32(gq))
	goto ef
eg:
	if base.B2i32(d0 == 0)&base.B2i32(aX != 2) != 0 {
		goto E
	}
	gr = aX - 65533
	switch gr {
	case 0, 2:
		goto E
	default:
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gs = n1
	gt = gr
	ck = o + 16
	d1 = base.I32_extend16_s(aX)
	goto eh
ei:
	cl = gs
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cl == 0 {
		gz = d1
		goto en
	}
	d2 = cl - 1
	n3 = *(*int32)(unsafe.Add(a, uint32(ck+d2<<2)))
	if n3 == 0 {
		cl = d2
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = cl
	gu = 1
	gv = o + 12
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = gu - 1
	d3 = gv + 4
	n4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if n4 == 0 {
		gu = cm
		gv = d3
		goto es
	}
	if cm == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d2 + cm + 1
	cn = cm
	co = d3
	goto ej
ek:
	m.StepsLeft = b - 1
	n6 = Fn581(m, o, cn)
	a = m.M
	b = m.StepsLeft
	n7 = m.G1
	if n7 == 1 {
		goto eq
	}
	gx = n6
	goto el
em:
	if gx == 0 {
		goto d
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gy = n9 << 2
	if gy == 0 {
		goto d
	}
	base.MemoryCopy(m, ck, co, gy)
	goto d
eo:
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = 1
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = gA
	if gz <= gA {
		goto et
	}
	gB = 1
eu:
	*(*uint16)(unsafe.Add(a, uint32(o)+12)) = uint16(gB)
	goto d
et:
	gB = -1
	goto eu
ep:
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 0
	goto d
aY:
	gC = 0
	oo = m.G1
	if oo == 2 {
		goto ev
	}
	d4 = 25344793
	cq = gC
ew:
	ov = m.G1
	if ov == 2 {
		goto ex
	}
	gE = gC
ey:
	oC = m.G1
	if oC == 0 {
		goto ez
	}
eA:
	oE = m.G1
	gG = 0
	if base.B2i32(oE == gG)|base.B2i32(gE == gG) != 0 {
		goto eB
	}
eC:
	oG = m.G1
	if oG == 0 {
		goto eD
	}
eE:
	oQ = m.G1
	if oQ == 1 {
		p = aY
		q = aZ
		r = a0
		s = a1
		t = a2
		u = a3
		v = a4
		w = a6
		x = a7
		y = a8
		z = a9
		A = ba
		B = 13
		goto a
	}
	goto aZ
ev:
	op = m.G2
	oq = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(op))) = or - 8
	os = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(os)))
	ot = *(*int32)(unsafe.Add(a, uint32(gD)))
	ou = *(*int32)(unsafe.Add(a, uint32(gD)+4))
	d4 = ot
	cq = ou
	goto ew
eF:
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = 0
	oJ = m.G2
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = oL + 4
	oM = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = d4
	*(*int32)(unsafe.Add(a, uint32(gH)+4)) = cq
	oN = m.G2
	oO = m.G2
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	*(*int32)(unsafe.Add(a, uint32(oN))) = oP + 8
	goto eE
ex:
	ow = m.G2
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = oy - 4
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	gE = oB
	goto ey
ez:
	oD = m.G0
	gF = oD - 16
	m.G0 = gF
	*(*int32)(unsafe.Add(a, uint32(gF)+12)) = cq
	goto eA
eB:
	m.StepsLeft = b - 1
	Fn5007(m, d4, cq)
	a = m.M
	b = m.StepsLeft
	oF = m.G1
	if oF == 1 {
		goto eF
	}
	goto eC
eD:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	oT = 65535
	*(*uint16)(unsafe.Add(a, uint32(d5)+12)) = uint16(oT)
	J = d6
	goto b
a4:
	m.StepsLeft = b - 1
	Fn583(m, d7, d8, d9, ea)
	a = m.M
	b = m.StepsLeft
	oV = m.G1
	if oV == 1 {
		p = d7
		q = d8
		r = d9
		s = ea
		t = gT
		u = gU
		v = gV
		w = gX
		x = gY
		y = eb
		z = gZ
		A = g0
		B = 14
		goto a
	}
	goto a5
a6:
	m.G0 = J + 32
	goto a7
}
func Fn2461(m *base.Module, l0 int32) int64 {
	c := m.StepsLeft
	a := m.M
	var aF, b, f, z, aG, e, aP, I, aH, aQ, aR, R, aI, J, aS, aT int32
	var g, A, S, T, U, V, W, B, C, aU, D, E, aV, aW, n, X int32
	var Y, Z, aa, ab, ac, o, p, aX, q, r, aY, aZ, L, ad, ae, af int32
	var N, O, a0, P, Q, a1, a2, h, ag, ah, ai, aj, ak, al, am, an int32
	var i, j, a3, k, l, a4, a5, ao, ap, aq, ar, as, a6, at, au, a7 int32
	var a8, s, av, aw, ax, ay, az, aA, t, u, a9, v, w, ba, bb, d int32
	var aJ, aB, aC, aK, aD, aL, bc, aE, aM, aN, bd, x, y, F, G, H int32
	var be, K int32
	var aO, bf int64
	aF = 0
	b = l0
	f = aF
	z = aF
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aG = 0
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch e {
	case 0:
		goto o
	default:
	case 9, 10, 12, 13, 32:
		goto u
	case 34, 39, 96:
		goto v
	case 40:
		goto w
	case 41:
		goto x
	case 45:
		goto y
	case 47:
		goto z
	case 59:
		F = b
		G = aG
		H = f
		goto i
	case 91:
		goto A
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[3]))))
	if aR&70 == 0 {
		x = b
		y = f
		goto d
	}
	R = aG
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aI = 1
	J = R + aI
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b+R+aI))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[3]))))
	if aT&70 != 0 {
		R = J
		goto B
	}
	g = 2
	switch e - 67 {
	case 0, 32:
		goto C
	default:
		d = g
	case 2, 34:
		goto D
	case 17, 49:
		goto E
	}
a:
	F = b + J - 1
	G = d
	H = f
i:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(z<<3|G)+uint32(_consts[4]))))
	b = F + 1
	f = H
	z = be
	goto t
l:
	if z != 1 {
		goto F
	}
	aO = 0
G:
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[5]))))
	m.StepsLeft = c
	return base.I64_extend_i32_u(K)<<16 | aO | bf<<8 | base.I64_extend_i32_u(base.B2i32(K != 0)|base.B2i32(1 < uint32(z)))
H:
	K = 45
	goto l
d:
	F = x
	G = 2
	H = y
	goto i
y:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bc != 45 {
		x = b
		y = f
		goto d
	}
	aE = b
	aM = 45
I:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch aM & 255 {
	case 0:
		goto H
	default:
	case 10:
		goto J
	}
	aN = aE + 1
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	aE = aN
	aM = bd
	goto I
A:
	aK = b
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aD = aK + 1
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if aL != 0 {
		goto L
	}
	K = 93
	goto l
o:
	if (e|z)&255 != 0 {
		K = e
		goto l
	}
	m.StepsLeft = c
	return 16
v:
	aJ = b
M:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aB = aJ + 1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if aC != 0 {
		goto N
	}
O:
	if aC != 0 {
		x = aB
		y = f
		goto d
	}
	goto o
x:
	x = b
	y = f - 1
	goto d
w:
	x = b
	y = f + 1
	goto d
z:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aP != 42 {
		x = b
		y = f
		goto d
	}
	I = b + 3
P:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(I-1))))
	if aH != 42 {
		goto Q
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aQ != 47 {
		goto p
	}
	F = I
	G = 1
	H = f
	goto i
u:
	F = b
	G = 1
	H = f
	goto i
p:
	I = I + 1
	goto P
R:
	K = 47
	goto l
Q:
	if aH == 0 {
		goto R
	}
	goto p
S:
	d = 7
	goto a
q:
	d = 5
	goto a
T:
	d = 6
	goto a
D:
	switch J - 3 {
	case 0:
		goto U
	default:
		d = g
		goto a
	case 4:
		goto V
	}
E:
	switch J - 4 {
	case 0:
		goto W
	default:
		d = g
		goto a
	case 3:
		goto X
	case 5:
		goto Y
	}
C:
	if J != 6 {
		d = g
		goto a
	}
	if e&223 != 67 {
		goto Z
	}
	A = 0
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if S == A {
		goto aa
	}
	if S&223 != 82 {
		goto ab
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if T == 0 {
		goto ac
	}
	if T&223 != 69 {
		goto ad
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if U == 0 {
		goto ae
	}
	if U&223 != 65 {
		goto af
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if V == 0 {
		goto ag
	}
	if V&223 != 84 {
		goto ah
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if W == 0 {
		goto ai
	}
	if W&223 == 69 {
		goto aj
	}
	B = W + 27705872
	C = 25260613
j:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	D = C
	E = aU
k:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[6]))))
	if E != aW {
		d = g
		goto a
	}
	d = 4
	goto a
Z:
	B = e + 27705872
	C = 25260608
	goto j
aa:
	D = 25260609
	E = A
	goto k
ab:
	B = S + 27705872
	C = 25260609
	goto j
ac:
	D = 25260610
	E = A
	goto k
ad:
	B = T + 27705872
	C = 25260610
	goto j
ae:
	D = 25260611
	E = A
	goto k
af:
	B = U + 27705872
	C = 25260611
	goto j
ag:
	D = 25260612
	E = A
	goto k
ah:
	B = V + 27705872
	C = 25260612
	goto j
ai:
	D = 25260613
	E = A
	goto k
aj:
	d = 4
	goto a
Y:
	if e&223 != 84 {
		goto ak
	}
	h = 0
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ag == h {
		goto al
	}
	if ag&223 != 69 {
		goto am
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ah == 0 {
		goto an
	}
	if ah&223 != 77 {
		goto ao
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if ai == 0 {
		goto ap
	}
	if ai&223 != 80 {
		goto aq
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aj == 0 {
		goto ar
	}
	if aj&223 != 79 {
		goto as
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if ak == 0 {
		goto at
	}
	if ak&223 != 82 {
		goto au
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if al == 0 {
		goto av
	}
	if al&223 != 65 {
		goto aw
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if am == 0 {
		goto ax
	}
	if am&223 != 82 {
		goto ay
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if an == 0 {
		goto az
	}
	if an&223 == 89 {
		goto q
	}
	i = an + 27705872
	j = 25167913
b:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	k = j
	l = a3
c:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[6]))))
	if l != a5 {
		d = g
		goto a
	}
	d = 5
	goto a
W:
	if e&223 != 84 {
		goto aA
	}
	L = 0
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ad == L {
		goto aB
	}
	if ad&223 != 69 {
		goto aC
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ae == 0 {
		goto aD
	}
	if ae&223 != 77 {
		goto aE
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if af == 0 {
		goto aF
	}
	if af&223 == 80 {
		goto q
	}
	N = af + 27705872
	O = 25222566
m:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	P = O
	Q = a0
n:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[6]))))
	if Q != a2 {
		d = g
		goto a
	}
	d = 5
	goto a
X:
	if e&223 != 84 {
		goto aG
	}
	n = 0
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if X == n {
		goto aH
	}
	if X&223 != 82 {
		goto aI
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Y == 0 {
		goto aJ
	}
	if Y&223 != 73 {
		goto aK
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Z == 0 {
		goto aL
	}
	if Z&223 != 71 {
		goto aM
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aa == 0 {
		goto aN
	}
	if aa&223 != 71 {
		goto aO
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if ab == 0 {
		goto aP
	}
	if ab&223 != 69 {
		goto aQ
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if ac == 0 {
		goto aR
	}
	if ac&223 == 82 {
		goto T
	}
	o = ac + 27705872
	p = 25217946
e:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	q = p
	r = aX
f:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[6]))))
	if r != aZ {
		d = g
		goto a
	}
	d = 6
	goto a
aG:
	o = e + 27705872
	p = 25217940
	goto e
aH:
	q = 25217941
	r = n
	goto f
aI:
	o = X + 27705872
	p = 25217941
	goto e
aJ:
	q = 25217942
	r = n
	goto f
aK:
	o = Y + 27705872
	p = 25217942
	goto e
aL:
	q = 25217943
	r = n
	goto f
aM:
	o = Z + 27705872
	p = 25217943
	goto e
aN:
	q = 25217944
	r = n
	goto f
aO:
	o = aa + 27705872
	p = 25217944
	goto e
aP:
	q = 25217945
	r = n
	goto f
aQ:
	o = ab + 27705872
	p = 25217945
	goto e
aR:
	q = 25217946
	r = n
	goto f
aA:
	N = e + 27705872
	O = 25222563
	goto m
aB:
	P = 25222564
	Q = L
	goto n
aC:
	N = ad + 27705872
	O = 25222564
	goto m
aD:
	P = 25222565
	Q = L
	goto n
aE:
	N = ae + 27705872
	O = 25222565
	goto m
aF:
	P = 25222566
	Q = L
	goto n
ak:
	i = e + 27705872
	j = 25167905
	goto b
al:
	k = 25167906
	l = h
	goto c
am:
	i = ag + 27705872
	j = 25167906
	goto b
an:
	k = 25167907
	l = h
	goto c
ao:
	i = ah + 27705872
	j = 25167907
	goto b
ap:
	k = 25167908
	l = h
	goto c
aq:
	i = ai + 27705872
	j = 25167908
	goto b
ar:
	k = 25167909
	l = h
	goto c
as:
	i = aj + 27705872
	j = 25167909
	goto b
at:
	k = 25167910
	l = h
	goto c
au:
	i = ak + 27705872
	j = 25167910
	goto b
av:
	k = 25167911
	l = h
	goto c
aw:
	i = al + 27705872
	j = 25167911
	goto b
ax:
	k = 25167912
	l = h
	goto c
ay:
	i = am + 27705872
	j = 25167912
	goto b
az:
	k = 25167913
	l = h
	goto c
V:
	if e&223 != 69 {
		goto aS
	}
	s = 0
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if av == s {
		goto aT
	}
	if av&223 != 88 {
		goto aU
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aw == 0 {
		goto aV
	}
	if aw&223 != 80 {
		goto aW
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if ax == 0 {
		goto aX
	}
	if ax&223 != 76 {
		goto aY
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ay == 0 {
		goto aZ
	}
	if ay&223 != 65 {
		goto a0
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if az == 0 {
		goto a1
	}
	if az&223 != 73 {
		goto a2
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if aA == 0 {
		goto a3
	}
	if aA&223 == 78 {
		goto a4
	}
	t = aA + 27705872
	u = 25234447
g:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	v = u
	w = a9
h:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[6]))))
	if w != bb {
		d = g
		goto a
	}
a4:
	d = 3
	goto a
U:
	if e&223 != 69 {
		goto a5
	}
	ao = 0
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ap == ao {
		goto a6
	}
	if ap&223 != 78 {
		goto a7
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aq == 0 {
		goto a8
	}
	if aq&223 == 68 {
		goto S
	}
	ar = aq + 27705872
	as = 25282894
r:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	at = as
	au = a6
s:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[6]))))
	if au != a8 {
		d = g
		goto a
	}
	d = 7
	goto a
a5:
	ar = e + 27705872
	as = 25282892
	goto r
a6:
	at = 25282893
	au = ao
	goto s
a7:
	ar = ap + 27705872
	as = 25282893
	goto r
a8:
	at = 25282894
	au = ao
	goto s
aS:
	t = e + 27705872
	u = 25234441
	goto g
aT:
	v = 25234442
	w = s
	goto h
aU:
	t = av + 27705872
	u = 25234442
	goto g
aV:
	v = 25234443
	w = s
	goto h
aW:
	t = aw + 27705872
	u = 25234443
	goto g
aX:
	v = 25234444
	w = s
	goto h
aY:
	t = ax + 27705872
	u = 25234444
	goto g
aZ:
	v = 25234445
	w = s
	goto h
a0:
	t = ay + 27705872
	u = 25234445
	goto g
a1:
	v = 25234446
	w = s
	goto h
a2:
	t = az + 27705872
	u = 25234446
	goto g
a3:
	v = 25234447
	w = s
	goto h
N:
	if e != aC {
		aJ = aB
		goto M
	}
	goto O
L:
	if aL != 93 {
		aK = aD
		goto K
	}
	x = aD
	y = f
	goto d
J:
	F = aE
	G = 1
	H = f
	goto i
F:
	aO = base.I64_extend_i32_u(f) << 32
	goto G
}
func Fn2760(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, e7, e8, e9, fa, fb, P, fc, fd, fe, ff, fg, fh, fi, fj, fk int32
	var fl, fm, f, an, c, cb, do, dp, aA, aX, bl, A, cc, fn, fo, fp int32
	var fq, fr, fs, ft, g, fu, fv, cd, bm, d, fw, dq, dr, ds, bn, ce int32
	var fx, dt, fy, fz, du, dv, fA, fB, bo, e, fC, cf, cg, dw, fD, fE int32
	var fF, aY, aZ, bp, bq, fG, fH, dx, fI, X, fJ, fK, ac, br, fL, fM int32
	var w, fN, fO, ad, fP, fQ, aB, ae, dy, fR, fS, dz, a0, bs, bt, bu int32
	var dA, dB, dC, dD, S, ch, dE, dF, dG, ao, fT, ci, fU, fV, bv, u int32
	var B, fW, a1, dH, fX, cj, ck, bw, fY, fZ, f0, cl, f1, cm, bx, f2 int32
	var dI, dJ, f3, by, aC, f4, dK, f5, f6, f7, cn, f8, co, f9, ga, gb int32
	var dL, aD, bz, gc, dM, dN, gd, dO, dP, bA, dQ, dR, dS, dT, dU, dV int32
	var ge, a2, aE, C, D, gf, dW, gg, bB, gh, gi, gj, bC, gk, dX, dY int32
	var Q, cp, gl, cq, gm, gn, bD, x, E, gp, a3, dZ, gq, cr, cs, bE int32
	var gr, gs, gt, ct, gu, cu, bF, gv, d0, d1, gw, bG, aF, gx, d2, gy int32
	var gz, gA, cv, gB, cw, gC, gD, gE, d3, aG, bH, gF, d4, d5, gG, gH int32
	var a4, gI, d6, d7, d8, h, a5, cx, T, U, gJ, gK, bI, gL, a6, gM int32
	var gN, gO, cy, d9, cz, cA, gP, gQ, cB, ea, eb, ec, gR, cC, a7, v int32
	var aH, gS, a8, bJ, gT, gU, gV, ap, cD, gW, a9, gX, gY, gZ, bK, g0 int32
	var ed, g1, ee, ef, eg, eh, g2, ei, ej, cE, aI, y, aq, F, g3, ba int32
	var bL, g4, g5, g6, Y, bb, g7, g8, ar, g9, cF, ha, hb, hc, hd, he int32
	var cG, hf, hg, hh, Z, ek, el, hi, hj, hk, hl, hm, hn, ho, bM, hp int32
	var hq, hr, bN, aJ, hs, em, en, eo, ep, cH, cI, ht, eq, hu, hv, cJ int32
	var hw, aK, cK, af, hx, hy, bO, hz, hA, er, hB, bP, es, et, hC, hD int32
	var eu, hE, cL, hF, cM, hG, hH, hI, ev, ew, hJ, cN, cO, cP, cQ, hK int32
	var hL, hM, hN, hO, hP, cR, hQ, hR, hS, bc, hT, bQ, hU, ex, bR, cS int32
	var ey, ez, eA, hV, cT, hW, as, aL, hX, bd, hY, hZ, aM, aN, aO, cU int32
	var bS, bT, bU, bV, h0, eB, h1, h2, h3, h4, h5, cV, h6, h7, h8, aP int32
	var bW, eC, h9, ia, ib, ic, id, ie, ig, cW, ih, ii, bX, ij, ik, bY int32
	var il, eD, im, in, be, io, bf, ip, iq, eE, cX, ir, is, eF, it, eG int32
	var iu, eH, eI, eJ, iv, iw, ix, iy, iz, iA, cY, iB, iC, iD, bZ, iE int32
	var cZ, iF, aQ, bg, ag, ah, V, ai, aj, aa, iG, b0, iH, iI, iJ, b1 int32
	var iK, eK, eL, ak, c0, iL, iM, aR, iN, c1, iO, iP, iQ, iR, iS, c2 int32
	var iT, iU, iV, ab, eM, eN, iW, iX, iY, iZ, i0, i1, i2, b2, i3, i4 int32
	var i5, b3, aS, i6, eO, eP, eQ, eR, c3, c4, i7, eS, i8, i9, c5, ja int32
	var aT, c6, al, jb, jc, b4, jd, je, eT, jf, b5, eU, eV, jg, jh, eW int32
	var ji, c7, jj, c8, jk, jl, jm, eX, eY, jn, c9, da, db, dc, jo, jp int32
	var jq, jr, js, jt, dd, ju, jv, jw, bh, jx, b6, jy, jz, eZ, b7, e0 int32
	var e1, jA, jB, G, z, H, I, J, K, L, N, O, jC, aU, am, at int32
	var au, av, aw, ax, ay, az, jD, jE, aV, jF, bi, e2, jG, b8, jH, jI int32
	var de, df, dg, aW, dh, di, dj, dk, dl, dm, jJ, e3, bj, jK, b9, jL int32
	var jM, dn, jN, jO, ca, jP, i, j, k, l, n, o, p, q, r, s int32
	var t, jQ, jR, jS, jT, jU, jV, R, jW, jX, jY int32
	var jZ, e4, j0, j1, e5, j2, bk, j3, e6, j4 int64
	W = 0
	e7 = m.G1
	if e7 == 2 {
		goto w
	}
	f = l0
	an = l1
	c = l2
	cb = W
	do = W
	dp = W
	aA = W
	aX = W
	bl = W
	A = W
	cc = W
x:
	fn = m.G1
	if fn == 2 {
		goto y
	}
	g = W
z:
	fu = m.G1
	if fu == 0 {
		goto A
	}
	bm = do
	d = dp
B:
	fw = m.G1
	if fw == 0 {
		goto C
	}
	bn = cb
	ce = bm
D:
	fx = m.G1
	dt = 0
	if base.B2i32(fx == dt)|base.B2i32(g == dt) != 0 {
		goto E
	}
F:
	fz = m.G1
	if fz == 0 {
		ca = bn
		goto h
	}
	du = bn
	dv = ce
G:
	fA = m.G1
	if fA == 0 {
		goto H
	}
	bo = dv
	e = cc
I:
	fC = m.G1
	if fC == 0 {
		goto J
	}
	aY = an
	aZ = du
	bp = bo
	bq = bl
K:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(g == 1) != 0 {
		goto L
	}
	X = aX
M:
	fJ = m.G1
	if fJ == 0 {
		goto N
	}
	dA = aY
	dB = aZ
	dC = bp
	dD = aA
O:
	S = dA
	ch = dB
	dE = dC
	dF = dD
	dG = X
	ao = bq
P:
	fT = m.G1
	if fT == 0 {
		goto Q
	}
	bv = dE
	u = dF
	B = dG
R:
	fW = m.G1
	if fW == 0 {
		goto S
	}
	ck = ch
	bw = bv
T:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(g == 2) != 0 {
		goto U
	}
	cl = ck
V:
	f1 = m.G1
	if f1 == 0 {
		aD = cl
		bz = bw
		goto l
	}
	cm = cl
	bx = bw
m:
	f2 = m.G1
	if f2 == 0 {
		goto W
	}
	by = cm
	aC = bx
X:
	f4 = m.G1
	if aC != 0 {
		goto Y
	}
	dK = 1
Z:
	if dK != 0 {
		goto aa
	}
	co = by
ab:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(g == 4) != 0 {
		goto ac
	}
	dL = co
ad:
	aD = dL
	bz = aC
l:
	gc = m.G1
	if gc == 0 {
		goto ae
	}
af:
	dM = aD
	dN = bz
ag:
	gd = m.G1
	if gd == 0 {
		goto ah
	}
	a2 = dM
	aE = dN
	C = B
	D = ao
ai:
	gf = m.G1
	if aE != 0 {
		goto aj
	}
	dW = 1
ak:
	if dW == 0 {
		h = S
		a5 = a2
		cx = aE
		T = u
		U = A
		goto n
	}
	gg = m.G1
	if gg == 0 {
		goto al
	}
	bB = S
am:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(g == 5) != 0 {
		goto an
	}
	bC = a2
ao:
	gk = m.G1
	if gk == 0 {
		goto ap
	}
	dY = bB
aq:
	Q = dY
	cp = bC
ar:
	gl = m.G1
	if gl == 0 {
		goto as
	}
	bD = aE
	x = u
	E = A
at:
	gp = m.G1
	if gp == 0 {
		goto au
	}
	cs = cp
	bE = bD
av:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(g == 6) != 0 {
		goto aw
	}
	ct = cs
ax:
	gu = m.G1
	if gu == 0 {
		aG = ct
		bH = bE
		goto o
	}
	cu = ct
	bF = bE
p:
	gv = m.G1
	if gv == 0 {
		goto ay
	}
	bG = cu
	aF = bF
az:
	gx = m.G1
	if aF != 0 {
		goto aA
	}
	d2 = 1
aB:
	if d2 != 0 {
		goto aC
	}
	cw = bG
aD:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(g == 8) != 0 {
		goto aE
	}
	d3 = cw
aF:
	aG = d3
	bH = aF
o:
	gF = m.G1
	if gF == 0 {
		goto aG
	}
aH:
	d4 = aG
	d5 = bH
aI:
	gG = m.G1
	if gG == 0 {
		goto aJ
	}
	d7 = d4
	d8 = d5
aK:
	h = Q
	a5 = d7
	cx = d8
	T = x
	U = E
n:
	gJ = m.G1
	if gJ == 0 {
		goto aL
	}
	bI = cx
aM:
	gL = m.G1
	if gL == 0 {
		goto aN
	}
	a6 = bI
aO:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(g == 9) != 0 {
		goto aP
	}
aQ:
	gO = m.G1
	if gO == 0 {
		goto aR
	}
	d9 = a5
aS:
	cz = d9
	cA = a6
aT:
	gP = m.G1
	if gP == 0 {
		goto aU
	}
	cC = cz
	a7 = cA
	v = C
	aH = D
aV:
	gS = m.G1
	if gS == 0 {
		goto aW
	}
	a8 = f
	bJ = cC
aX:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(g == 10) != 0 {
		goto aY
	}
aZ:
	gV = m.G1
	if gV == 0 {
		G = a8
		z = h
		H = bJ
		I = a7
		J = T
		K = v
		L = aH
		N = U
		O = e
		goto b
	}
	ap = a8
	cD = bJ
a0:
	gW = m.G1
	if gW != 0 {
		goto a1
	}
	a9 = d + 60
a2:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(g == 11) != 0 {
		goto a3
	}
	bK = cD
a4:
	g0 = m.G1
	if g0 == 0 {
		goto a5
	}
	cE = bK
	aI = a9
	y = T
	aq = aH
	F = U
a6:
	g3 = m.G1
	if g3 == 0 {
		goto a7
	}
	ba = ap
	bL = cE
a8:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(g == 12) != 0 {
		goto a9
	}
ba:
	g6 = m.G1
	if g6 == 0 {
		G = ba
		z = h
		H = bL
		I = aI
		J = y
		K = v
		L = aq
		N = F
		O = e
		goto b
	}
	Y = ba
	bb = bL
bb:
	g7 = m.G1
	if g7 == 0 {
		goto bc
	}
	ar = aI
bd:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(g == 13) != 0 {
		goto be
	}
	bQ = bb
bf:
	hU = m.G1
	if hU == 0 {
		goto bg
	}
	cU = bQ
	bS = y
	bT = v
	bU = aq
	bV = e
bh:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(g == 14) != 0 {
		goto bi
	}
	cZ = cU
bj:
	iF = m.G1
	if iF == 0 {
		G = Y
		z = h
		H = cZ
		I = ar
		J = bS
		K = bT
		L = bU
		N = F
		O = bV
		goto b
	}
	aQ = Y
	bg = cZ
	ag = ar
	ah = bS
	V = bT
	ai = bU
	aj = F
	aa = bV
q:
	iG = m.G1
	if iG == 0 {
		goto bk
	}
	b0 = h
bl:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(g == 15) != 0 {
		goto bm
	}
	b1 = bg
bn:
	iK = m.G1
	if iK == 0 {
		goto bo
	}
	eL = b0
bp:
	ak = eL
	c0 = b1
bq:
	iL = m.G1
	if iL == 0 {
		goto br
	}
	aR = aQ
bs:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(g == 16) != 0 {
		goto bt
	}
	b6 = c0
bu:
	jy = m.G1
	if jy == 0 {
		goto bv
	}
	G = aR
	z = ak
	H = b6
	I = ag
	J = ah
	K = V
	L = ai
	N = aj
	O = aa
b:
	jC = m.G1
	if jC|z == 0 {
		de = G
		df = z
		dg = c
		aW = H
		dh = I
		di = J
		dj = K
		dk = L
		dl = N
		dm = O
		goto r
	}
	aU = G
	am = z
	at = H
	au = I
	av = J
	aw = K
	ax = L
	ay = N
	az = O
f:
	jD = m.G1
	if jD == 0 {
		goto bw
	}
	b8 = c
bx:
	jH = m.G1
	if base.B2i32(jH == 0)|base.B2i32(g == 17) != 0 {
		goto by
	}
bz:
	de = aU
	df = am
	dg = b8
	aW = at
	dh = au
	di = av
	dj = aw
	dk = ax
	dl = ay
	dm = az
r:
	jJ = m.G1
	if jJ == 0 {
		goto bA
	}
	dn = dg
bB:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(g == 18) != 0 {
		goto bC
	}
bD:
	ca = aW
h:
	jP = m.G1
	if jP == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 44
	fb = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(P)))
	fd = *(*int32)(unsafe.Add(a, uint32(P)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(P)+16))
	fg = *(*int32)(unsafe.Add(a, uint32(P)+20))
	fh = *(*int32)(unsafe.Add(a, uint32(P)+24))
	fi = *(*int32)(unsafe.Add(a, uint32(P)+28))
	fj = *(*int32)(unsafe.Add(a, uint32(P)+32))
	fk = *(*int32)(unsafe.Add(a, uint32(P)+36))
	fl = *(*int32)(unsafe.Add(a, uint32(P)+40))
	fm = *(*int32)(unsafe.Add(a, uint32(P)+4))
	f = fc
	an = fm
	c = fd
	cb = fe
	do = ff
	dp = fg
	aA = fh
	aX = fi
	bl = fj
	A = fk
	cc = fl
	goto x
a:
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = t
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU + 4
	jV = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(R))) = i
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(R)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(R)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(R)+40)) = s
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 44
	m.StepsLeft = b
	return 0
y:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	g = ft
	goto z
A:
	fv = m.G0
	cd = fv + -64
	m.G0 = cd
	*(*int32)(unsafe.Add(a, uint32(cd)+60)) = 0
	bm = base.B2i32(uint32(c) < 2)
	d = cd
	goto B
C:
	if bm == 0 {
		goto bF
	}
	ds = bm
bG:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25337003
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 81024
	*(*int32)(unsafe.Add(a, uint32(d))) = 25227700
	bn = 11
	ce = ds
	goto D
bF:
	dq = *(*int32)(unsafe.Add(a, uint32(f)+48))
	dr = base.B2i32(uint32(c) <= uint32(dq))
	if uint32(c) <= uint32(dq) {
		du = cb
		dv = dr
		goto G
	}
	ds = dr
	goto bG
E:
	m.StepsLeft = b - 1
	Fn2179(m, 11, 25302729, d)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		i = f
		j = an
		k = c
		l = bn
		n = ce
		o = aA
		p = aX
		q = bl
		r = A
		s = cc
		t = 0
		goto a
	}
	goto F
H:
	fB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bo = base.B2i32(an == 0)
	e = fB
	goto I
J:
	if bo != 0 {
		dw = *(*int32)(unsafe.Add(a, uint32(f)))
		fD = *(*int32)(unsafe.Add(a, uint32(dw)+228))
		fE = *(*int32)(unsafe.Add(a, uint32(fD)+52))
		fF = *(*int32)(unsafe.Add(a, _consts[7]))
		aY = 0
		aZ = dw
		bp = fF
		bq = fE
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = an
	cf = *(*int32)(unsafe.Add(a, uint32(an)+72))
	jZ = *(*int64)(unsafe.Add(a, uint32(cf)+32))
	e4 = 1
	*(*int64)(unsafe.Add(a, uint32(cf)+32)) = jZ + e4
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	j0 = *(*int64)(unsafe.Add(a, uint32(cg)+16))
	*(*int64)(unsafe.Add(a, uint32(cg)+16)) = j0 + e4
	S = an
	ch = cg
	dE = bo
	dF = aA
	dG = aX
	ao = bl
	goto P
L:
	m.StepsLeft = b - 1
	fH = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, bq, c, 0)
	a = m.M
	b = m.StepsLeft
	dx = 1
	fI = m.G1
	if fI == dx {
		i = f
		j = aY
		k = c
		l = aZ
		n = bp
		o = aA
		p = aX
		q = bq
		r = A
		s = e
		t = dx
		goto a
	}
	X = fH
	goto M
N:
	fK = base.B2i32(X == 0)
	if X == 0 {
		a0 = aY
		bs = aZ
		bt = fK
		bu = aA
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(aZ)+228))
	br = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(br)))
	if fL != 0 {
		goto bH
	}
	fM = *(*int32)(unsafe.Add(a, uint32(X)+4))
	w = fM
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = bk
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = bk
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = bk
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = bk
	fN = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(w)+48)) = bk
	*(*int32)(unsafe.Add(a, uint32(w))) = X
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = w + 48
	fO = 1
	*(*uint16)(unsafe.Add(a, uint32(w)+28)) = uint16(fO)
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = fN
	ad = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if fP == 0 {
		w = ad
		goto bI
	}
	j3 = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	e6 = 1
	*(*int64)(unsafe.Add(a, uint32(ac)+16)) = j3 + e6
	j4 = *(*int64)(unsafe.Add(a, uint32(ad)+32))
	*(*int64)(unsafe.Add(a, uint32(ad)+32)) = j4 + e6
	fQ = base.B2i32(ad == 0)
	if ad == 0 {
		a0 = aY
		bs = ad
		bt = fQ
		bu = ac
		goto i
	}
	aB = ad
bJ:
	ae = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	fR = base.B2i32(dy == c)
	if dy == c {
		a0 = ae
		bs = aB
		bt = fR
		bu = ac
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+72)) = aB
	*(*int32)(unsafe.Add(a, uint32(ae)+52)) = f
	fS = 0
	*(*uint8)(unsafe.Add(a, uint32(ae)+9)) = uint8(fS)
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = c
	dz = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	*(*int32)(unsafe.Add(a, uint32(ae)+56)) = dz
	a0 = ae
	bs = aB
	bt = dz
	bu = ac
i:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = a0
	dA = a0
	dB = bs
	dC = bt
	dD = bu
	goto O
bH:
	j1 = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	e5 = 1
	*(*int64)(unsafe.Add(a, uint32(ac)+16)) = j1 + e5
	j2 = *(*int64)(unsafe.Add(a, uint32(br)+32))
	*(*int64)(unsafe.Add(a, uint32(br)+32)) = j2 + e5
	aB = br
	goto bJ
Q:
	ci = *(*int32)(unsafe.Add(a, uint32(e)+72))
	fU = *(*int32)(unsafe.Add(a, uint32(ci)+20))
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+28)))
	bv = base.B2i32(fV&4 == 0)
	u = ci
	B = fU
	goto R
S:
	if bv != 0 {
		cm = ch
		bx = bv
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(B)+28))
	dH = *(*int32)(unsafe.Add(a, uint32(u)+24))
	fX = base.B2i32(uint32(a1) < uint32(dH))
	if uint32(a1) < uint32(dH) {
		cm = a1
		bx = fX
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, uint32(B)+104))
	if cj != 0 {
		ck = a1
		bw = cj
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 0
	dM = a1
	dN = cj
	goto ag
U:
	m.StepsLeft = b - 1
	fZ = Fn2285(m, u)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		i = f
		j = S
		k = c
		l = ck
		n = bw
		o = u
		p = B
		q = ao
		r = A
		s = e
		t = 2
		goto a
	}
	cl = fZ
	goto V
W:
	dI = *(*int32)(unsafe.Add(a, uint32(B)+44))
	if dI != 0 {
		G = f
		z = S
		H = dI
		I = bx
		J = u
		K = B
		L = ao
		N = A
		O = e
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(B)+156))
	f3 = *(*int32)(unsafe.Add(a, uint32(B)+168))
	by = dJ
	aC = base.B2i32(uint32(dJ) <= uint32(f3))
	goto X
Y:
	dK = f4
	goto Z
aa:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(g == 3) != 0 {
		goto bK
	}
	cn = by
bL:
	f8 = m.G1
	if f8 == 0 {
		aD = cn
		bz = aC
		goto l
	}
	co = cn
	goto ab
bK:
	m.StepsLeft = b - 1
	f6 = Fn2286(m, u)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		i = f
		j = S
		k = c
		l = by
		n = aC
		o = u
		p = B
		q = ao
		r = A
		s = e
		t = 3
		goto a
	}
	cn = f6
	goto bL
ac:
	m.StepsLeft = b - 1
	ga = Fn2287(m, u)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		i = f
		j = S
		k = c
		l = co
		n = aC
		o = u
		p = B
		q = ao
		r = A
		s = e
		t = 4
		goto a
	}
	dL = ga
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aD
	if aD != 0 {
		G = f
		z = S
		H = aD
		I = bz
		J = u
		K = B
		L = ao
		N = A
		O = e
		goto b
	}
	goto af
ah:
	dO = *(*int32)(unsafe.Add(a, uint32(e)+56))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+36))
	bA = 16711935
	dQ = 8
	dR = 24
	dS = base.I32_rotr(dP&bA, dQ) | base.I32_rotr(dP, dR)&bA
	dT = dS + 1
	dU = base.I32_rotr(dT&bA, dQ)
	dV = dU | base.I32_rotr(dT, dR)&bA
	*(*int32)(unsafe.Add(a, uint32(dO)+36)) = dV
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	a2 = dV
	aE = base.B2i32(ge&4 == 0)
	C = dS
	D = dU
	goto ai
aj:
	dW = gf
	goto ak
al:
	if S != 0 {
		Q = S
		cp = a2
		goto ar
	}
	bB = d + 56
	goto am
an:
	m.StepsLeft = b - 1
	gi = Fn2583(m, f, c, bB, 0)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		i = f
		j = bB
		k = c
		l = a2
		n = aE
		o = u
		p = C
		q = D
		r = A
		s = e
		t = 5
		goto a
	}
	bC = gi
	goto ao
ap:
	dX = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if bC != 0 {
		G = f
		z = dX
		H = bC
		I = aE
		J = u
		K = C
		L = D
		N = A
		O = e
		goto b
	}
	dY = dX
	goto aq
as:
	cq = *(*int32)(unsafe.Add(a, uint32(Q)+72))
	gm = *(*int32)(unsafe.Add(a, uint32(cq)+20))
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+28)))
	bD = base.B2i32(gn&4 == 0)
	x = gm
	E = cq
	goto at
au:
	if bD != 0 {
		cu = cp
		bF = bD
		goto p
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(x)+28))
	dZ = *(*int32)(unsafe.Add(a, uint32(E)+24))
	gq = base.B2i32(uint32(a3) < uint32(dZ))
	if uint32(a3) < uint32(dZ) {
		cu = a3
		bF = gq
		goto p
	}
	cr = *(*int32)(unsafe.Add(a, uint32(x)+104))
	if cr != 0 {
		cs = a3
		bE = cr
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 0
	d4 = a3
	d5 = cr
	goto aI
aw:
	m.StepsLeft = b - 1
	gs = Fn2285(m, E)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		i = f
		j = Q
		k = c
		l = cs
		n = bE
		o = x
		p = C
		q = D
		r = E
		s = e
		t = 6
		goto a
	}
	ct = gs
	goto ax
ay:
	d0 = *(*int32)(unsafe.Add(a, uint32(x)+44))
	if d0 != 0 {
		aU = f
		am = Q
		at = d0
		au = bF
		av = x
		aw = C
		ax = D
		ay = E
		az = e
		goto f
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(x)+156))
	gw = *(*int32)(unsafe.Add(a, uint32(x)+168))
	bG = d1
	aF = base.B2i32(uint32(d1) <= uint32(gw))
	goto az
aA:
	d2 = gx
	goto aB
aC:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(g == 7) != 0 {
		goto bM
	}
	cv = bG
bN:
	gB = m.G1
	if gB == 0 {
		aG = cv
		bH = aF
		goto o
	}
	cw = cv
	goto aD
bM:
	m.StepsLeft = b - 1
	gz = Fn2286(m, E)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		i = f
		j = Q
		k = c
		l = bG
		n = aF
		o = x
		p = C
		q = D
		r = E
		s = e
		t = 7
		goto a
	}
	cv = gz
	goto bN
aE:
	m.StepsLeft = b - 1
	gD = Fn2287(m, E)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		i = f
		j = Q
		k = c
		l = cw
		n = aF
		o = x
		p = C
		q = D
		r = E
		s = e
		t = 8
		goto a
	}
	d3 = gD
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aG
	if aG != 0 {
		aU = f
		am = Q
		at = aG
		au = bH
		av = x
		aw = C
		ax = D
		ay = E
		az = e
		goto f
	}
	goto aH
aJ:
	gH = *(*int32)(unsafe.Add(a, uint32(Q)+52))
	a4 = *(*int32)(unsafe.Add(a, uint32(gH)+36))
	gI = base.B2i32(a4 == 0)
	if a4 == 0 {
		h = Q
		a5 = a4
		cx = gI
		T = x
		U = E
		goto n
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	base.MemoryFill(m, d6, int32(0), a4)
	d7 = a4
	d8 = d6
	goto aK
aL:
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	bI = base.B2i32(gK == 0)
	goto aM
aN:
	if bI != 0 {
		cz = a5
		cA = bI
		goto aT
	}
	a6 = d + 52
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn2638(m, f, c, 2, 0, a6)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		i = f
		j = h
		k = c
		l = a5
		n = a6
		o = T
		p = C
		q = D
		r = U
		s = e
		t = 9
		goto a
	}
	goto aQ
aR:
	cy = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if cy != 0 {
		G = f
		z = h
		H = cy
		I = a6
		J = T
		K = C
		L = D
		N = U
		O = e
		goto b
	}
	d9 = cy
	goto aS
aU:
	if C != 0 {
		gQ = *(*int32)(unsafe.Add(a, uint32(e)+56))
		cB = *(*int32)(unsafe.Add(a, uint32(gQ)+32))
		ea = 16711935
		eb = base.I32_rotr(cB&ea, int32(8))
		ec = eb | base.I32_rotr(cB, int32(24))&ea
		gR = *(*int32)(unsafe.Add(a, uint32(f)+48))
		cC = cB
		a7 = base.B2i32(uint32(ec) <= uint32(gR))
		v = ec
		aH = eb
		goto aV
	}
	aQ = f
	bg = cz
	ag = cA
	ah = T
	V = 0
	ai = D
	aj = U
	aa = e
	goto q
aW:
	if a7 != 0 {
		ap = f
		cD = cC
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 25337003
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 81071
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25227700
	a8 = d + 16
	bJ = 11
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn2179(m, 11, 25302729, a8)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		i = a8
		j = h
		k = c
		l = bJ
		n = a7
		o = T
		p = v
		q = aH
		r = U
		s = e
		t = 10
		goto a
	}
	goto aZ
a1:
	a9 = a7
	goto a2
a3:
	m.StepsLeft = b - 1
	gY = Fn2583(m, ap, v, a9, 0)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		i = ap
		j = h
		k = c
		l = cD
		n = a9
		o = T
		p = v
		q = aH
		r = U
		s = e
		t = 11
		goto a
	}
	bK = gY
	goto a4
a5:
	if bK != 0 {
		G = ap
		z = h
		H = bK
		I = a9
		J = T
		K = v
		L = aH
		N = U
		O = e
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(d)+60))
	g1 = *(*int32)(unsafe.Add(a, uint32(ed)+56))
	ee = *(*int32)(unsafe.Add(a, uint32(g1)+4))
	ef = 16711935
	eg = base.I32_rotr(ee&ef, int32(8))
	eh = eg | base.I32_rotr(ee, int32(24))&ef
	g2 = *(*int32)(unsafe.Add(a, uint32(ap)+40))
	ei = 2
	ej = int32(uint32(g2) >> (uint(ei) % 32))
	cE = ej
	aI = base.B2i32(uint32(eh) <= uint32(ej-ei))
	y = eh
	aq = eg
	F = ed
	goto a6
a7:
	if aI != 0 {
		Y = ap
		bb = cE
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 25337003
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 81082
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 25227700
	ba = d + 32
	bL = 11
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn2179(m, 11, 25302729, ba)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		i = ba
		j = h
		k = c
		l = bL
		n = aI
		o = y
		p = v
		q = aq
		r = F
		s = e
		t = 12
		goto a
	}
	goto ba
bc:
	if uint32(bb-8) <= uint32(y) {
		aQ = Y
		bg = bb
		ag = aI
		ah = y
		V = v
		ai = aq
		aj = F
		aa = e
		goto q
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(F)+72))
	ar = g8
	goto bd
be:
	cF = 0
	ha = m.G1
	if ha == 2 {
		goto bO
	}
	Z = ar
	ek = cF
	el = cF
bP:
	hi = m.G1
	if hi == 2 {
		goto bQ
	}
	bM = cF
bR:
	hp = m.G1
	if hp == 0 {
		goto bS
	}
	bN = ek
	aJ = el
bT:
	hs = m.G1
	if hs == 0 {
		goto bU
	}
	cH = bN
	cI = aJ
bV:
	ht = m.G1
	eq = 0
	if base.B2i32(ht == eq)|base.B2i32(bM == eq) != 0 {
		goto bW
	}
	cJ = Z
bX:
	hw = m.G1
	if hw == 0 {
		goto bY
	}
	aK = cJ
	cK = cH
	af = cI
s:
	hx = m.G1
	if hx == 0 {
		goto bZ
	}
	bO = cK
b0:
	hz = m.G1
	hA = m.G1
	if hA != 0 {
		goto b1
	}
	if bO != 0 {
		ew = bO
		goto b2
	}
	er = *(*int32)(unsafe.Add(a, uint32(af)+156))
	hB = *(*int32)(unsafe.Add(a, uint32(af)+168))
	bP = er
	es = base.B2i32(uint32(er) <= uint32(hB))
b3:
	if es != 0 {
		goto b4
	}
	et = 1
b5:
	if et != 0 {
		goto b6
	}
	cM = aK
b7:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(bM == 2) != 0 {
		goto b8
	}
	ev = bP
b9:
	ew = ev
b2:
	hJ = m.G1
	if hJ == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	hT = m.G1
	if hT == 1 {
		i = Y
		j = h
		k = c
		l = bb
		n = ar
		o = y
		p = v
		q = aq
		r = F
		s = e
		t = 13
		goto a
	}
	bQ = bc
	goto bf
bO:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 12
	he = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(he)))
	hf = *(*int32)(unsafe.Add(a, uint32(cG)))
	hg = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	Z = hf
	ek = hg
	el = hh
	goto bP
j:
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = cQ
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 4
	hP = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cN
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(cR)+8)) = cP
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 12
	bc = 0
	goto c
bQ:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 4
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	bM = ho
	goto bR
bS:
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+28)))
	hr = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	bN = base.B2i32(hq&4 == 0)
	aJ = hr
	goto bT
bU:
	if bN != 0 {
		aK = Z
		cK = bN
		af = aJ
		goto s
	}
	em = *(*int32)(unsafe.Add(a, uint32(aJ)+28))
	en = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	eo = base.B2i32(uint32(em) < uint32(en))
	if uint32(em) < uint32(en) {
		aK = Z
		cK = eo
		af = aJ
		goto s
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aJ)+104))
	if ep != 0 {
		cH = eo
		cI = ep
		goto bV
	}
	bc = 0
	goto c
bW:
	m.StepsLeft = b - 1
	hu = Fn2285(m, Z)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		cN = Z
		cO = cH
		cP = cI
		cQ = 0
		goto j
	}
	cJ = hu
	goto bX
bY:
	bc = cJ
	goto c
bZ:
	hy = *(*int32)(unsafe.Add(a, uint32(af)+44))
	bO = hy
	goto b0
b1:
	bP = bO
	es = af
	goto b3
b4:
	et = hz
	goto b5
b6:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(bM == 1) != 0 {
		goto cb
	}
	cL = aK
cc:
	hF = m.G1
	if hF == 0 {
		goto cd
	}
	cM = cL
	goto b7
cb:
	m.StepsLeft = b - 1
	hD = Fn2286(m, aK)
	a = m.M
	b = m.StepsLeft
	eu = 1
	hE = m.G1
	if hE == eu {
		cN = aK
		cO = bP
		cP = af
		cQ = eu
		goto j
	}
	cL = hD
	goto cc
cd:
	bc = cL
	goto c
b8:
	m.StepsLeft = b - 1
	hH = Fn2287(m, cM)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		cN = cM
		cO = bP
		cP = af
		cQ = 2
		goto j
	}
	ev = hH
	goto b9
ca:
	bc = ew
	goto c
bg:
	if bQ != 0 {
		G = Y
		z = h
		H = bQ
		I = ar
		J = y
		K = v
		L = aq
		N = F
		O = e
		goto b
	}
	ex = y + 1
	bR = 16711935
	cS = 8
	ey = base.I32_rotr(ex&bR, cS)
	ez = *(*int32)(unsafe.Add(a, uint32(F)+56))
	eA = 24
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = ey | base.I32_rotr(ex, eA)&bR
	hV = *(*int32)(unsafe.Add(a, uint32(F)+56))
	cT = base.I32_rotr(c&bR, cS)
	*(*int32)(unsafe.Add(a, uint32(hV+y<<2+cS))) = cT | base.I32_rotr(c, eA)&bR
	if h == 0 {
		aM = cT
		aN = y
		aO = v
		goto d
	}
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+24)))
	if hW&4 != 0 {
		aM = cT
		aN = y
		aO = v
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)+72))
	aL = *(*int32)(unsafe.Add(a, uint32(as)+20))
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+12)))
	if hX != 0 {
		aM = as
		aN = y
		aO = aL
		goto d
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(as)+28)))
	if bd&2 == 0 {
		aM = as
		aN = bd
		aO = aL
		goto d
	}
	hY = *(*int32)(unsafe.Add(a, uint32(aL)+104))
	if hY != 0 {
		aM = as
		aN = bd
		aO = aL
		goto d
	}
	hZ = bd&65515 | 16
	*(*uint16)(unsafe.Add(a, uint32(as)+28)) = uint16(hZ)
	aM = as
	aN = bd
	aO = aL
d:
	cU = aM
	bS = aN
	bT = aO
	bU = ey
	bV = ez
	goto bh
bi:
	eB = 0
	h1 = m.G1
	if h1 == 2 {
		goto ce
	}
	aP = Y
	bW = c
	eC = eB
cf:
	h9 = m.G1
	if h9 == 2 {
		goto cg
	}
	cW = eB
ch:
	ih = m.G1
	if ih == 0 {
		goto ci
	}
	bX = eC
cj:
	ij = m.G1
	if ij == 0 {
		goto ck
	}
	bY = bX
cl:
	il = m.G1
	eD = 0
	if base.B2i32(il == eD)|base.B2i32(cW == eD) != 0 {
		goto cm
	}
	be = bY
cn:
	io = m.G1
	if io == 0 {
		goto co
	}
	bf = be
t:
	ip = m.G1
	if ip == 0 {
		goto cp
	}
	cX = aP
cq:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(cW == 1) != 0 {
		goto cr
	}
	eG = cX
cs:
	iu = m.G1
	if iu == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	iE = m.G1
	if iE == 1 {
		i = Y
		j = h
		k = c
		l = cU
		n = ar
		o = bS
		p = bT
		q = bU
		r = F
		s = bV
		t = 14
		goto a
	}
	cZ = bZ
	goto bj
ce:
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 - 12
	h5 = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(h5)))
	h6 = *(*int32)(unsafe.Add(a, uint32(cV)))
	h7 = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	h8 = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	aP = h6
	bW = h8
	eC = h7
	goto cf
u:
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = eJ
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 4
	iA = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = eH
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = bW
	*(*int32)(unsafe.Add(a, uint32(cY)+8)) = eI
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 12
	bZ = 0
	goto g
cg:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 4
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	cW = ig
	goto ch
ci:
	ii = *(*int32)(unsafe.Add(a, uint32(aP)+64))
	bX = ii
	goto cj
ck:
	if bX != 0 {
		bf = bX
		goto t
	}
	ik = *(*int32)(unsafe.Add(a, uint32(aP)+48))
	bY = ik
	goto cl
cm:
	m.StepsLeft = b - 1
	im = Fn2516(m, bY)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		eH = aP
		eI = bY
		eJ = 0
		goto u
	}
	be = im
	goto cn
co:
	*(*int32)(unsafe.Add(a, uint32(aP)+64)) = be
	if be != 0 {
		bf = be
		goto t
	}
	bZ = 7
	goto g
cp:
	iq = *(*int32)(unsafe.Add(a, uint32(bf)))
	eE = base.B2i32(uint32(bW) <= uint32(iq))
	if eE != 0 {
		cX = eE
		goto cq
	}
	bZ = 0
	goto g
cr:
	m.StepsLeft = b - 1
	is = Fn2517(m, bf, bW)
	a = m.M
	b = m.StepsLeft
	eF = 1
	it = m.G1
	if it == eF {
		eH = cX
		eI = bf
		eJ = eF
		goto u
	}
	eG = is
	goto cs
ct:
	bZ = eG
	goto g
bk:
	if h != 0 {
		ak = h
		c0 = bg
		goto bq
	}
	b0 = d + 56
	goto bl
bm:
	m.StepsLeft = b - 1
	iI = Fn2583(m, aQ, c, b0, 0)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		i = aQ
		j = b0
		k = c
		l = bg
		n = ag
		o = ah
		p = V
		q = ai
		r = aj
		s = aa
		t = 15
		goto a
	}
	b1 = iI
	goto bn
bo:
	eK = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if b1 != 0 {
		G = aQ
		z = eK
		H = b1
		I = ag
		J = ah
		K = V
		L = ai
		N = aj
		O = aa
		goto b
	}
	eL = eK
	goto bp
br:
	iM = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	aR = iM
	goto bs
bt:
	c1 = 0
	iO = m.G1
	if iO == 2 {
		goto cu
	}
	ab = aR
	eM = c1
	eN = c1
cv:
	iW = m.G1
	if iW == 2 {
		goto cw
	}
	b2 = c1
cx:
	i3 = m.G1
	if i3 == 0 {
		goto cy
	}
	b3 = eM
	aS = eN
cz:
	i6 = m.G1
	if i6 == 0 {
		goto cA
	}
	c3 = b3
	c4 = aS
cB:
	i7 = m.G1
	eS = 0
	if base.B2i32(i7 == eS)|base.B2i32(b2 == eS) != 0 {
		goto cC
	}
	c5 = ab
cD:
	ja = m.G1
	if ja == 0 {
		goto cE
	}
	aT = c5
	c6 = c3
	al = c4
v:
	jb = m.G1
	if jb == 0 {
		goto cF
	}
	b4 = c6
cG:
	jd = m.G1
	je = m.G1
	if je != 0 {
		goto cH
	}
	if b4 != 0 {
		eY = b4
		goto cI
	}
	eT = *(*int32)(unsafe.Add(a, uint32(al)+156))
	jf = *(*int32)(unsafe.Add(a, uint32(al)+168))
	b5 = eT
	eU = base.B2i32(uint32(eT) <= uint32(jf))
cJ:
	if eU != 0 {
		goto cK
	}
	eV = 1
cL:
	if eV != 0 {
		goto cM
	}
	c8 = aT
cN:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(b2 == 2) != 0 {
		goto cO
	}
	eX = b5
cP:
	eY = eX
cI:
	jn = m.G1
	if jn == 0 {
		goto cQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	jx = m.G1
	if jx == 1 {
		i = aR
		j = ak
		k = c
		l = c0
		n = ag
		o = ah
		p = V
		q = ai
		r = aj
		s = aa
		t = 16
		goto a
	}
	b6 = bh
	goto bu
cu:
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR - 12
	iS = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(iS)))
	iT = *(*int32)(unsafe.Add(a, uint32(c2)))
	iU = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	iV = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	ab = iT
	eM = iU
	eN = iV
	goto cv
k:
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = dc
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 4
	jt = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = c9
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = da
	*(*int32)(unsafe.Add(a, uint32(dd)+8)) = db
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 12
	bh = 0
	goto e
cw:
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ - 4
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	b2 = i2
	goto cx
cy:
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+28)))
	i5 = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	b3 = base.B2i32(i4&4 == 0)
	aS = i5
	goto cz
cA:
	if b3 != 0 {
		aT = ab
		c6 = b3
		al = aS
		goto v
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aS)+28))
	eP = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	eQ = base.B2i32(uint32(eO) < uint32(eP))
	if uint32(eO) < uint32(eP) {
		aT = ab
		c6 = eQ
		al = aS
		goto v
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aS)+104))
	if eR != 0 {
		c3 = eQ
		c4 = eR
		goto cB
	}
	bh = 0
	goto e
cC:
	m.StepsLeft = b - 1
	i8 = Fn2285(m, ab)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		c9 = ab
		da = c3
		db = c4
		dc = 0
		goto k
	}
	c5 = i8
	goto cD
cE:
	bh = c5
	goto e
cF:
	jc = *(*int32)(unsafe.Add(a, uint32(al)+44))
	b4 = jc
	goto cG
cH:
	b5 = b4
	eU = al
	goto cJ
cK:
	eV = jd
	goto cL
cM:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(b2 == 1) != 0 {
		goto cR
	}
	c7 = aT
cS:
	jj = m.G1
	if jj == 0 {
		goto cT
	}
	c8 = c7
	goto cN
cR:
	m.StepsLeft = b - 1
	jh = Fn2286(m, aT)
	a = m.M
	b = m.StepsLeft
	eW = 1
	ji = m.G1
	if ji == eW {
		c9 = aT
		da = b5
		db = al
		dc = eW
		goto k
	}
	c7 = jh
	goto cS
cT:
	bh = c7
	goto e
cO:
	m.StepsLeft = b - 1
	jl = Fn2287(m, c8)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		c9 = c8
		da = b5
		db = al
		dc = 2
		goto k
	}
	eX = jl
	goto cP
cQ:
	bh = eY
	goto e
bv:
	if b6 != 0 {
		aU = aR
		am = ak
		at = b6
		au = ag
		av = ah
		aw = V
		ax = ai
		ay = aj
		az = aa
		goto f
	}
	jz = *(*int32)(unsafe.Add(a, uint32(ak)+56))
	eZ = 24
	b7 = 16711935
	e0 = 8
	*(*int32)(unsafe.Add(a, uint32(jz))) = base.I32_rotr(V, eZ)&b7 | base.I32_rotr(V&b7, e0)
	e1 = 0
	jA = *(*int32)(unsafe.Add(a, uint32(ak)+56))
	*(*int32)(unsafe.Add(a, uint32(jA)+4)) = e1
	jB = *(*int32)(unsafe.Add(a, uint32(aa)+56))
	*(*int32)(unsafe.Add(a, uint32(jB)+32)) = base.I32_rotr(c, eZ)&b7 | base.I32_rotr(c&b7, e0)
	aU = aR
	am = ak
	at = e1
	au = ag
	av = ah
	aw = V
	ax = ai
	ay = aj
	az = aa
	goto f
bw:
	jE = 0
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(jE)
	aV = *(*int32)(unsafe.Add(a, uint32(am)+72))
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+28)))
	if jF&32 == 0 {
		b8 = aV
		goto bx
	}
	bi = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	e2 = *(*int32)(unsafe.Add(a, uint32(bi)+144))
	*(*int32)(unsafe.Add(a, uint32(bi)+144)) = aV
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = e2
	jG = *(*int32)(unsafe.Add(a, uint32(bi)+128))
	*(*int32)(unsafe.Add(a, uint32(bi)+128)) = jG - 1
	de = e2
	df = bi
	dg = aV
	aW = at
	dh = au
	di = av
	dj = aw
	dk = ax
	dl = ay
	dm = az
	goto r
by:
	m.StepsLeft = b - 1
	Fn2247(m, b8)
	a = m.M
	b = m.StepsLeft
	jI = m.G1
	if jI == 1 {
		i = aU
		j = am
		k = b8
		l = at
		n = au
		o = av
		p = aw
		q = ax
		r = ay
		s = az
		t = 17
		goto a
	}
	goto bz
bA:
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if e3 == 0 {
		ca = aW
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+28)))
	if jK&32 == 0 {
		dn = bj
		goto bB
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(bj)+20))
	jL = *(*int32)(unsafe.Add(a, uint32(b9)+144))
	*(*int32)(unsafe.Add(a, uint32(b9)+144)) = bj
	*(*int32)(unsafe.Add(a, uint32(bj)+16)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(b9)+128))
	*(*int32)(unsafe.Add(a, uint32(b9)+128)) = jM - 1
	ca = aW
	goto h
bC:
	m.StepsLeft = b - 1
	Fn2247(m, dn)
	a = m.M
	b = m.StepsLeft
	jO = m.G1
	if jO == 1 {
		i = de
		j = df
		k = dn
		l = aW
		n = dh
		o = di
		p = dj
		q = dk
		r = dl
		s = dm
		t = 18
		goto a
	}
	goto bD
bE:
	m.G0 = d - -64
	m.StepsLeft = b
	return ca
}
func Fn2966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var R, dB, dC, dD, dE, dF, v, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, dS, dT, h, L, aL, g, w, z, A, b5, b6, br, bs int32
	var ae, b7, bt, dU, dV, dW, dX, dY, dZ, d0, i, d1, d2, b8, b9, d3 int32
	var aM, b, t, d4, d5, bu, d6, d7, d8, af, aN, P, S, d9, ca, ea int32
	var cb, bv, eb, ec, aO, ed, cc, bw, ee, cd, aP, ag, ef, ce, cf, cg int32
	var W, X, ch, eg, eh, ei, ej, aQ, ek, aR, el, em, ci, en, aS, eo int32
	var cj, ck, ep, cl, aT, cm, cn, co, cp, cq, bx, by, eq, er, cr, es int32
	var et, cs, ct, aU, aV, Y, Q, e, eu, ev, cu, aW, aX, ew, ex, aY int32
	var ey, ez, eA, bz, cv, eB, ah, bA, cw, ai, aZ, a0, a1, eC, eD, eE int32
	var bB, bC, bD, bE, eF, eG, aj, cx, bF, bG, eH, a2, eI, eJ, eK, cy int32
	var eL, a3, eM, eN, a4, a5, eO, cz, bH, cA, cB, cC, cD, cE, cF, f int32
	var bI, J, ak, al, eP, a6, eQ, eR, cG, eS, eT, am, eU, cH, cI, cJ int32
	var eV, cK, an, Z, aa, eW, ao, eX, eY, eZ, ap, e0, a7, e1, e2, e3 int32
	var cL, e4, a8, e5, e6, e7, cM, a9, ba, cN, bJ, cO, cP, cQ, cR, cS int32
	var cT, d, bK, K, aq, ar, e8, bb, e9, fa, cU, fb, fc, as, fd, cV int32
	var cW, cX, fe, cY, at, ab, ac, ff, fg, fh, fi, fj, bc, fk, fl, fm int32
	var cZ, fn, bd, fo, fp, fq, au, be, c0, bL, c1, c2, c3, c4, c5, c6 int32
	var bM, bf, N, x, fr, bg, fs, ft, fu, bh, av, c7, fv, bN, bO, bi int32
	var aw, fw, c8, fx, fy, bj, fz, c9, ax, bk, ay, fA, fB, az, fC, da int32
	var fD, db, dc, bP, fE, fF, fG, dd, de, u, fH, df, dg, dh, di, dj int32
	var dk, dl, dm, bQ, O, fI, fJ, fK, bl, fL, fM, fN, aA, fO, fP, fQ int32
	var dn, do, T, bm, U, fR, dp, fS, fT, fU, dq, fV, bn, V, dr, ds int32
	var fW, dt, fX, fY, bR, fZ, bo, f0, du, f1, aB, ad, bS, bT, bU, bV int32
	var bW, bp, bX, f2, f3, I, B, C, D, E, F, G, H, f4, dv, dw int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, f5, f6, dx, bY, bZ, b0, b1, b2 int32
	var b3, b4, f7, f8, aK, dy, f9, ga, gb, gc, dz, dA, gd, ge, gf, j int32
	var k, l, n, o, p, q, r, s, gg, gh, gi, gj, gk, gl, y, gm int32
	var gn, gp int32
	var bq int64
	R = 0
	dB = m.G1
	if dB == 2 {
		goto j
	}
	h = l0
	L = l1
	aL = l2
	g = l3
	w = l4
	z = l5
	A = l6
	b5 = R
	b6 = R
	br = R
	bs = R
	ae = R
	b7 = R
	bt = R
k:
	dU = m.G1
	if dU == 2 {
		goto l
	}
	i = R
m:
	d1 = m.G1
	if d1 == 0 {
		goto n
	}
	aM = b5
	b = b6
	t = b7
o:
	d4 = m.G1
	if d4 == 0 {
		goto p
	}
	af = aM
	aN = br
	P = bs
	S = bt
q:
	d9 = m.G1
	if af != 0 {
		goto r
	}
	ca = 1
s:
	if ca != 0 {
		goto t
	}
	bw = ae
u:
	ee = m.G1
	if ee == 0 {
		goto v
	}
	aP = af
	ag = aN
w:
	ef = m.G1
	if ef == 0 {
		goto x
	}
	cf = aP
	cg = ag
y:
	W = cf
	X = cg
	ch = bw
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eg = m.G1
	if eg == 0 {
		goto A
	}
	aQ = ch
B:
	ek = m.G1
	if ek == 0 {
		goto C
	}
	aR = aQ
D:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(i == 1) != 0 {
		goto E
	}
	aS = aR
F:
	eo = m.G1
	if aS != 0 {
		goto G
	}
	cj = 1
H:
	if cj == 0 {
		ad = h
		bS = L
		bT = g
		bU = W
		bV = X
		bW = P
		bp = aS
		bX = S
		goto e
	}
	ck = aS
I:
	ep = m.G1
	if ep == 0 {
		goto J
	}
	cn = W
	co = X
	cp = ck
K:
	cq = cn
	bx = co
	by = cp
L:
	eq = m.G1
	if eq == 0 {
		goto M
	}
	ct = cq
N:
	aU = ct
	aV = bx
	Y = P
	Q = by
	e = S
f:
	eu = m.G1
	if eu == 0 {
		goto O
	}
	aW = aU
	aX = aV
P:
	ew = m.G1
	if ew == 0 {
		goto Q
	}
	aY = aW
R:
	ey = m.G1
	if ey == 0 {
		goto S
	}
	ai = L
	aZ = aY
	a0 = aX
	a1 = Y
T:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(i == 2) != 0 {
		goto U
	}
V:
	eE = m.G1
	if eE == 0 {
		aC = h
		aD = ai
		aE = g
		aF = aZ
		aG = a0
		aH = a1
		aI = Q
		aJ = e
		goto c
	}
	bB = ai
	bC = aZ
	bD = a0
	bE = a1
W:
	eF = m.G1
	if eF == 0 {
		goto X
	}
	aj = bB
	cx = bC
	bF = bD
	bG = bE
Y:
	eH = m.G1
	if eH != 0 {
		goto Z
	}
	a2 = b + 84
aa:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(i == 3) != 0 {
		goto ab
	}
	cy = a2
ac:
	eL = m.G1
	if eL == 0 {
		goto ad
	}
	cC = cy
	cD = bF
	cE = bG
	cF = Q
ae:
	f = aj
	bI = cC
	J = cD
	ak = cE
	al = cF
g:
	eP = m.G1
	if eP != 0 {
		goto af
	}
	a6 = base.B2i32(z == 0)
ag:
	eQ = m.G1
	if eQ == 0 {
		goto ah
	}
	an = a6
	Z = ak
	aa = al
ai:
	eW = m.G1
	if eW == 0 {
		goto aj
	}
	ao = h
ak:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(i == 4) != 0 {
		goto al
	}
am:
	eZ = m.G1
	if eZ == 0 {
		I = ao
		B = f
		C = g
		D = an
		E = J
		F = Z
		G = aa
		H = e
		goto b
	}
	ap = ao
an:
	e0 = m.G1
	if e0 != 0 {
		goto ao
	}
	a7 = b + 84
ap:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(i == 5) != 0 {
		goto aq
	}
	cL = a7
ar:
	e4 = m.G1
	if e4 == 0 {
		goto as
	}
	cQ = cL
	cR = J
	cS = Z
	cT = aa
at:
	d = ap
	bK = cQ
	K = cR
	aq = cS
	ar = cT
h:
	e8 = m.G1
	if e8 != 0 {
		goto au
	}
	bb = base.B2i32(A == 0)
av:
	e9 = m.G1
	if e9 == 0 {
		goto aw
	}
	at = bb
	ab = aq
	ac = ar
ax:
	ff = m.G1
	if ff == 0 {
		goto ay
	}
az:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(i == 6) != 0 {
		goto aA
	}
aB:
	fi = m.G1
	if fi == 0 {
		I = d
		B = f
		C = g
		D = at
		E = K
		F = ab
		G = ac
		H = e
		goto b
	}
aC:
	fj = m.G1
	if fj != 0 {
		goto aD
	}
	bc = b + 84
aE:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(i == 7) != 0 {
		goto aF
	}
	cZ = bc
aG:
	fn = m.G1
	if fn == 0 {
		goto aH
	}
	c3 = cZ
	c4 = K
	c5 = ab
	c6 = ac
aI:
	bM = c3
	bf = c4
	N = c5
	x = c6
i:
	fr = m.G1
	if fr != 0 {
		goto aJ
	}
	bg = base.B2i32(g == 0)
aK:
	fs = m.G1
	if fs == 0 {
		goto aL
	}
	bO = g
	bi = bg
	aw = bf
aM:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(i == 8) != 0 {
		goto aN
	}
	bj = bO
aO:
	fz = m.G1
	if bj != 0 {
		goto aP
	}
	c9 = 1
aQ:
	if c9 == 0 {
		I = d
		B = f
		C = bj
		D = bi
		E = aw
		F = N
		G = x
		H = e
		goto b
	}
	ax = bj
	bk = bi
	ay = aw
d:
	fA = m.G1
	if fA == 0 {
		goto aR
	}
	az = bk
aS:
	fC = m.G1
	if fC == 0 {
		goto aT
	}
	bP = ax
aU:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(i == 9) != 0 {
		goto aV
	}
	dd = az
aW:
	de = bP
	u = dd
aX:
	fH = m.G1
	if fH == 0 {
		goto aY
	}
	bQ = de
	O = ay
aZ:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(i == 10) != 0 {
		goto a0
	}
a1:
	fK = m.G1
	if fK != 0 {
		goto a2
	}
	bl = O + 1
a3:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(i == 11) != 0 {
		goto a4
	}
a5:
	fN = m.G1
	if fN != 0 {
		goto a6
	}
	aA = O + 2
a7:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(i == 12) != 0 {
		goto a8
	}
a9:
	fQ = m.G1
	if fQ == 0 {
		goto ba
	}
	T = aA
	bm = O
	U = N
bb:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(i == 13) != 0 {
		goto bc
	}
bd:
	fT = m.G1
	fU = m.G1
	if fU != 0 {
		goto be
	}
	dq = *(*int32)(unsafe.Add(a, uint32(u)+108))
	fV = *(*int32)(unsafe.Add(a, uint32(u)+112))
	bn = dq
	V = base.B2i32(f == 24)
	dr = base.B2i32(dq < fV)
bf:
	if dr != 0 {
		goto bg
	}
	ds = 1
bh:
	if ds != 0 {
		goto bi
	}
	bo = bn
bj:
	f0 = m.G1
	if f0 == 0 {
		goto bk
	}
	ad = bo
	bS = f
	bT = T
	bU = u
	bV = V
	bW = U
	bp = x
	bX = e
e:
	f2 = m.G1
	if f2 == 0 {
		goto bl
	}
bm:
	I = ad
	B = bS
	C = bT
	D = bU
	E = bV
	F = bW
	G = bp
	H = bX
b:
	f4 = m.G1
	if f4 == 0 {
		goto bn
	}
	dw = I
bo:
	aC = dw
	aD = B
	aE = C
	aF = D
	aG = E
	aH = F
	aI = G
	aJ = H
c:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(i == 15) != 0 {
		goto bp
	}
bq:
	dx = aC
	bY = aD
	bZ = aE
	b0 = aF
	b1 = aG
	b2 = aH
	b3 = aI
	b4 = aJ
br:
	f7 = m.G1
	f8 = m.G1
	if f8 != 0 {
		goto bs
	}
	aK = base.B2i32(z == 0)
bt:
	if aK != 0 {
		goto bu
	}
	dy = 1
bv:
	if dy != 0 {
		goto bw
	}
bx:
	gb = m.G1
	gc = m.G1
	if gc != 0 {
		goto by
	}
	dz = base.B2i32(A == 0)
bz:
	if dz != 0 {
		goto bA
	}
	dA = 1
bB:
	if dA != 0 {
		goto bC
	}
bD:
	gf = m.G1
	if gf == 0 {
		goto bE
	}
bF:
	m.StepsLeft = c
	return
j:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 56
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
	dQ = *(*int32)(unsafe.Add(a, uint32(v)+44))
	dR = *(*int32)(unsafe.Add(a, uint32(v)+48))
	dS = *(*int32)(unsafe.Add(a, uint32(v)+52))
	dT = *(*int32)(unsafe.Add(a, uint32(v)+4))
	h = dG
	L = dT
	aL = dH
	g = dI
	w = dJ
	z = dK
	A = dL
	b5 = dM
	b6 = dN
	br = dO
	bs = dP
	ae = dQ
	b7 = dR
	bt = dS
	goto k
a:
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = s
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 4
	gl = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(y))) = j
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = b
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(y)+52)) = r
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 56
	m.StepsLeft = c
	return
l:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	i = d0
	goto m
n:
	d2 = m.G0
	b8 = d2 - 112
	m.G0 = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(h)))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+201)))
	aM = d3
	b = b8
	t = b9
	goto o
p:
	if aM != 0 {
		aU = aM
		aV = br
		Y = bs
		Q = ae
		e = bt
		goto f
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+77)))
	*(*uint8)(unsafe.Add(a, uint32(t)+80)) = uint8(d6)
	d7 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+78)))
	af = d8 & 1
	aN = bu
	P = h + 4
	S = d7
	goto q
r:
	ca = d9
	goto s
t:
	ea = m.G1
	cb = 0
	if base.B2i32(ea == cb)|base.B2i32(i == cb) != 0 {
		goto bG
	}
	aO = ae
bH:
	ed = m.G1
	if aO != 0 {
		goto bI
	}
	cc = 1
bJ:
	if cc == 0 {
		ad = h
		bS = L
		bT = g
		bU = af
		bV = aN
		bW = P
		bp = aO
		bX = S
		goto e
	}
	bw = aO
	goto u
bG:
	bv = 0
	m.StepsLeft = c - 1
	eb = Fn2416(m, t, bv, P, bv)
	a = m.M
	c = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		j = h
		k = L
		l = g
		n = af
		o = aN
		p = P
		q = ae
		r = S
		s = bv
		goto a
	}
	aO = eb
	goto bH
bI:
	cc = ed
	goto bJ
v:
	cd = *(*int32)(unsafe.Add(a, uint32(t)+20))
	aP = base.B2i32(cd < 2)
	ag = cd
	goto w
x:
	if aP != 0 {
		cq = aP
		bx = ag
		by = bw
		goto L
	}
	ce = 4
	cf = ag + 1
	cg = ag<<(uint(ce)%32) - ce
	goto y
A:
	eh = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(eh+X)))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(ei)+78)))
	aQ = ej & 1
	goto B
C:
	if aQ != 0 {
		ck = aQ
		goto I
	}
	aR = W - 2
	goto D
E:
	m.StepsLeft = c - 1
	em = Fn2416(m, t, aR, P, 0)
	a = m.M
	c = m.StepsLeft
	ci = 1
	en = m.G1
	if en == ci {
		j = h
		k = L
		l = g
		n = W
		o = X
		p = P
		q = aR
		r = S
		s = ci
		goto a
	}
	aS = em
	goto F
G:
	cj = eo
	goto H
J:
	cl = X - 16
	aT = W - 1
	cm = base.B2i32(2 < uint32(aT))
	if 2 < uint32(aT) {
		W = aT
		X = cl
		ch = cm
		goto z
	}
	cn = aT
	co = cl
	cp = cm
	goto K
M:
	if S&1 == 0 {
		goto bK
	}
bL:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(t)+91)))
	es = base.B2i32(cr == 0)
	if cr == 0 {
		aU = es
		aV = bx
		Y = P
		Q = by
		e = S
		goto f
	}
	et = *(*int32)(unsafe.Add(a, uint32(t)+24))
	cs = et | 16
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = cs
	ct = cs
	goto N
bK:
	er = *(*int32)(unsafe.Add(a, uint32(t)+24))
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = er & -2
	goto bL
O:
	ev = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if ev != 0 {
		I = h
		B = L
		C = g
		D = aU
		E = aV
		F = Y
		G = Q
		H = e
		goto b
	}
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	cu = 0
	aW = base.B2i32(w == cu)
	aX = cu
	goto P
Q:
	if aW != 0 {
		f = L
		bI = aW
		J = aX
		ak = Y
		al = Q
		goto g
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aY = base.B2i32(ex == 60)
	goto R
S:
	if aY != 0 {
		bB = L
		bC = aY
		bD = aX
		bE = Y
		goto W
	}
	ez = *(*int32)(unsafe.Add(a, uint32(h)+248))
	eA = *(*int32)(unsafe.Add(a, uint32(w)+24))
	bz = ez + eA
	*(*int32)(unsafe.Add(a, uint32(h)+248)) = bz
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 1438
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1439
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	eB = *(*int32)(unsafe.Add(a, uint32(h)))
	ah = *(*int32)(unsafe.Add(a, uint32(eB)+140))
	bA = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	cw = base.B2i32(bz <= ah)
	if bz <= ah {
		aj = L
		cx = cw
		bF = ah
		bG = bA
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = b + 32
	aZ = cw
	a0 = ah
	a1 = bA
	goto T
U:
	m.StepsLeft = c - 1
	Fn2254(m, h, 25359757, ai)
	a = m.M
	c = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		j = h
		k = ai
		l = g
		n = aZ
		o = a0
		p = a1
		q = Q
		r = e
		s = 2
		goto a
	}
	goto V
X:
	eG = 118
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(eG)
	f = bB
	bI = bC
	J = bD
	ak = bE
	al = Q
	goto g
Z:
	a2 = cx
	goto aa
ab:
	m.StepsLeft = c - 1
	eJ = Fn2409(m, a2, w)
	a = m.M
	c = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		j = h
		k = aj
		l = g
		n = a2
		o = bF
		p = bG
		q = Q
		r = e
		s = 3
		goto a
	}
	cy = eJ
	goto ac
ad:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	eM = *(*int32)(unsafe.Add(a, uint32(a3)+248))
	eN = *(*int32)(unsafe.Add(a, uint32(w)+24))
	*(*int32)(unsafe.Add(a, uint32(a3)+248)) = eM - eN
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a5 = a4 & 32784
	eO = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = a5 | eO
	cz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bH = base.B2i32(0 < cz)
	if 0 < cz {
		aC = h
		aD = aj
		aE = g
		aF = a3
		aG = a4
		aH = bH
		aI = a5
		aJ = e
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(a3)+40))
	cB = base.B2i32(0 < cA)
	if 0 < cA {
		aC = h
		aD = aj
		aE = g
		aF = cB
		aG = a4
		aH = bH
		aI = a5
		aJ = e
		goto c
	}
	cC = cB
	cD = a4
	cE = bH
	cF = a5
	goto ae
af:
	a6 = bI
	goto ag
ah:
	if a6 != 0 {
		d = h
		bK = a6
		K = J
		aq = ak
		ar = al
		goto h
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	cG = base.B2i32(eR != 60)
	if cG == 0 {
		goto bM
	}
	eT = *(*int32)(unsafe.Add(a, uint32(z)+24))
	am = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eU = *(*int32)(unsafe.Add(a, uint32(am)+248))
	cH = eT + eU
	*(*int32)(unsafe.Add(a, uint32(am)+248)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1439
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J & -134254609
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cI
	if J&524288 != 0 {
		goto bN
	}
	cJ = 1438
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 48
	eV = *(*int32)(unsafe.Add(a, uint32(am)))
	cK = *(*int32)(unsafe.Add(a, uint32(eV)+140))
	an = am
	Z = base.B2i32(cH <= cK)
	aa = cK
	goto ai
bM:
	eS = 118
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(eS)
	d = h
	bK = cG
	K = J
	aq = ak
	ar = al
	goto h
bN:
	cJ = cI
	goto bO
aj:
	if Z != 0 {
		ap = h
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	ao = b + 16
	goto ak
al:
	m.StepsLeft = c - 1
	Fn2254(m, an, 25359757, ao)
	a = m.M
	c = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		j = ao
		k = f
		l = g
		n = an
		o = J
		p = Z
		q = aa
		r = e
		s = 4
		goto a
	}
	goto am
ao:
	a7 = an
	goto ap
aq:
	m.StepsLeft = c - 1
	e2 = Fn2409(m, a7, z)
	a = m.M
	c = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		j = ap
		k = f
		l = g
		n = a7
		o = J
		p = Z
		q = aa
		r = e
		s = 5
		goto a
	}
	cL = e2
	goto ar
as:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e5 = *(*int32)(unsafe.Add(a, uint32(a8)+248))
	e6 = *(*int32)(unsafe.Add(a, uint32(z)+24))
	*(*int32)(unsafe.Add(a, uint32(a8)+248)) = e5 - e6
	e7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a9 = e7 | cM&32784
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = a9
	ba = cM | J&134254608
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	cN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bJ = base.B2i32(0 < cN)
	if 0 < cN {
		I = ap
		B = f
		C = g
		D = a8
		E = ba
		F = bJ
		G = a9
		H = e
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(a8)+40))
	cP = base.B2i32(0 < cO)
	if 0 < cO {
		I = ap
		B = f
		C = g
		D = cP
		E = ba
		F = bJ
		G = a9
		H = e
		goto b
	}
	cQ = cP
	cR = ba
	cS = bJ
	cT = a9
	goto at
au:
	bb = bK
	goto av
aw:
	if bb != 0 {
		bM = bb
		bf = K
		N = aq
		x = ar
		goto i
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	cU = base.B2i32(fa != 60)
	if cU == 0 {
		goto bP
	}
	fc = *(*int32)(unsafe.Add(a, uint32(A)+24))
	as = *(*int32)(unsafe.Add(a, uint32(b)+48))
	fd = *(*int32)(unsafe.Add(a, uint32(as)+248))
	cV = fc + fd
	*(*int32)(unsafe.Add(a, uint32(as)+248)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1439
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K & -134254609
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cW
	if K&524288 != 0 {
		goto bQ
	}
	cX = 1438
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 48
	fe = *(*int32)(unsafe.Add(a, uint32(as)))
	cY = *(*int32)(unsafe.Add(a, uint32(fe)+140))
	at = as
	ab = base.B2i32(cV <= cY)
	ac = cY
	goto ax
bP:
	fb = 118
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(fb)
	bM = cU
	bf = K
	N = aq
	x = ar
	goto i
bQ:
	cX = cW
	goto bR
ay:
	if ab != 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	goto az
aA:
	m.StepsLeft = c - 1
	Fn2254(m, at, 25359757, b)
	a = m.M
	c = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		j = d
		k = f
		l = g
		n = at
		o = K
		p = ab
		q = ac
		r = e
		s = 6
		goto a
	}
	goto aB
aD:
	bc = at
	goto aE
aF:
	m.StepsLeft = c - 1
	fl = Fn2409(m, bc, A)
	a = m.M
	c = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		j = d
		k = f
		l = g
		n = bc
		o = K
		p = ab
		q = ac
		r = e
		s = 7
		goto a
	}
	cZ = fl
	goto aG
aH:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fo = *(*int32)(unsafe.Add(a, uint32(bd)+248))
	fp = *(*int32)(unsafe.Add(a, uint32(A)+24))
	*(*int32)(unsafe.Add(a, uint32(bd)+248)) = fo - fp
	fq = *(*int32)(unsafe.Add(a, uint32(A)+4))
	au = *(*int32)(unsafe.Add(a, uint32(b)+72))
	be = fq | au&32784
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au | K&134254608
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bL = base.B2i32(0 < c0)
	if 0 < c0 {
		I = d
		B = f
		C = g
		D = bd
		E = bL
		F = au
		G = be
		H = e
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bd)+40))
	c2 = base.B2i32(0 < c1)
	if 0 < c1 {
		I = d
		B = f
		C = g
		D = c2
		E = bL
		F = au
		G = be
		H = e
		goto b
	}
	c3 = c2
	c4 = bL
	c5 = au
	c6 = be
	goto aI
aJ:
	bg = bM
	goto aK
aL:
	if bg != 0 {
		ax = g
		bk = bg
		ay = bf
		goto d
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ft == 118 {
		goto bS
	}
	bh = 0
bT:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	c7 = *(*int32)(unsafe.Add(a, uint32(av)+388))
	fv = base.B2i32(c7 == 0)
	if c7 == 0 {
		ax = fv
		bk = av
		ay = bh
		goto d
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(av)+201)))
	if bN != 0 {
		ax = bN
		bk = av
		ay = bh
		goto d
	}
	bO = bN
	bi = av
	aw = bh
	goto aM
bS:
	fu = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bh = fu
	goto bT
aN:
	c8 = 0
	m.StepsLeft = c - 1
	fx = Fn2991(m, d, f, aw, c8, c8)
	a = m.M
	c = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		j = d
		k = f
		l = bO
		n = bi
		o = aw
		p = N
		q = x
		r = e
		s = 8
		goto a
	}
	bj = fx
	goto aO
aP:
	c9 = fz
	goto aQ
aR:
	fB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	az = fB
	goto aS
aT:
	if az != 0 {
		de = ax
		u = az
		goto aX
	}
	da = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if da == 0 {
		goto bU
	}
	dc = da
bV:
	bP = dc
	goto aU
bU:
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(d)+27)))
	db = fD | 128
	*(*uint16)(unsafe.Add(a, uint32(d)+27)) = uint16(db)
	dc = db
	goto bV
aV:
	m.StepsLeft = c - 1
	fF = Fn2410(m, d)
	a = m.M
	c = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		j = d
		k = f
		l = bP
		n = az
		o = ay
		p = N
		q = x
		r = e
		s = 9
		goto a
	}
	dd = fF
	goto aW
aY:
	df = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if 4 <= df {
		goto bW
	}
	dj = *(*int32)(unsafe.Add(a, uint32(d)+48))
	dk = dj + 4
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dk
	dl = dk
	dm = dj + 1
bX:
	bQ = dl
	O = dm
	goto aZ
bW:
	dg = 4
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = df - dg
	dh = *(*int32)(unsafe.Add(a, uint32(d)+36))
	di = dh + dg
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = di
	dl = di
	dm = dh
	goto bX
a0:
	m.StepsLeft = c - 1
	Fn2990(m, d, w, O)
	a = m.M
	c = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		j = d
		k = f
		l = bQ
		n = u
		o = O
		p = N
		q = x
		r = e
		s = 10
		goto a
	}
	goto a1
a2:
	bl = bQ
	goto a3
a4:
	m.StepsLeft = c - 1
	Fn2990(m, d, z, bl)
	a = m.M
	c = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		j = d
		k = f
		l = bl
		n = u
		o = O
		p = N
		q = x
		r = e
		s = 11
		goto a
	}
	goto a5
a6:
	aA = bl
	goto a7
a8:
	m.StepsLeft = c - 1
	Fn2990(m, d, A, aA)
	a = m.M
	c = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		j = d
		k = f
		l = aA
		n = u
		o = O
		p = N
		q = x
		r = e
		s = 12
		goto a
	}
	goto a9
ba:
	if u == 0 {
		I = d
		B = f
		C = aA
		D = u
		E = O
		F = N
		G = x
		H = e
		goto b
	}
	dn = O + 3
	do = int32(*(*int16)(unsafe.Add(a, uint32(aL))))
	T = dn - do
	bm = dn
	U = do
	goto bb
bc:
	dp = 0
	m.StepsLeft = c - 1
	Fn3225(m, d, dp, T, bm, U, aL, dp)
	a = m.M
	c = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		j = d
		k = f
		l = T
		n = u
		o = bm
		p = U
		q = x
		r = e
		s = 13
		goto a
	}
	goto bd
be:
	bn = d
	V = bm
	dr = f
	goto bf
bg:
	ds = fT
	goto bh
bi:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(i == 14) != 0 {
		goto bY
	}
	bR = bn
bZ:
	fZ = m.G1
	if fZ == 0 {
		I = bR
		B = f
		C = T
		D = u
		E = V
		F = U
		G = x
		H = e
		goto b
	}
	bo = bR
	goto bj
bY:
	dt = 0
	m.StepsLeft = c - 1
	fX = Fn2425(m, u, 170, V, dt, dt)
	a = m.M
	c = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		j = bn
		k = f
		l = T
		n = u
		o = V
		p = U
		q = x
		r = e
		s = 14
		goto a
	}
	bR = fX
	goto bZ
bk:
	*(*int32)(unsafe.Add(a, uint32(u)+108)) = bo + 1
	du = bo * 20
	f1 = *(*int32)(unsafe.Add(a, uint32(u)+104))
	aB = du + f1
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(aB))) = 170
	I = du
	B = f
	C = T
	D = aB
	E = V
	F = U
	G = x
	H = e
	goto b
bl:
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bp
	f3 = *(*int32)(unsafe.Add(a, uint32(ad)+40))
	*(*int32)(unsafe.Add(a, uint32(ad)+40)) = f3 + 1
	goto bm
bn:
	dv = base.B2i32(w == 0)
	if w == 0 {
		dx = dv
		bY = B
		bZ = C
		b0 = D
		b1 = E
		b2 = F
		b3 = G
		b4 = H
		goto br
	}
	dw = dv
	goto bo
bp:
	m.StepsLeft = c - 1
	Fn2186(m, t, w)
	a = m.M
	c = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		j = aC
		k = aD
		l = aE
		n = aF
		o = aG
		p = aH
		q = aI
		r = aJ
		s = 15
		goto a
	}
	goto bq
bs:
	aK = dx
	goto bt
bu:
	dy = f7
	goto bv
bw:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(i == 16) != 0 {
		goto b0
	}
b1:
	goto bx
b0:
	m.StepsLeft = c - 1
	Fn2186(m, t, z)
	a = m.M
	c = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		j = aK
		k = bY
		l = bZ
		n = b0
		o = b1
		p = b2
		q = b3
		r = b4
		s = 16
		goto a
	}
	goto b1
by:
	dz = aK
	goto bz
bA:
	dA = gb
	goto bB
bC:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(i == 17) != 0 {
		goto b2
	}
b3:
	goto bD
b2:
	m.StepsLeft = c - 1
	Fn2186(m, t, A)
	a = m.M
	c = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		j = aK
		k = bY
		l = bZ
		n = b0
		o = b1
		p = b2
		q = b3
		r = b4
		s = 17
		goto a
	}
	goto b3
bE:
	m.G0 = b + 112
	goto bF
}
func Fn2968(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, dU, dV, dW, dX, dY, L, dZ, d0, d1, d2, d3, d4, d5, d6, d7 int32
	var d8, d9, c, an, t, bl, b7, b8, av, bm, bn, b9, u, ea, eb, ec int32
	var ed, ee, ef, eg, f, eh, ei, ca, cb, ej, d, aS, aw, ek, el, bo int32
	var em, en, eo, bp, aT, ad, ao, ep, cc, eq, cd, bq, er, es, aU, et int32
	var ce, br, eu, cf, ax, aV, ev, cg, ch, ci, ay, az, cj, ew, ex, ey int32
	var ez, aW, eA, aX, eB, eC, ck, eD, aY, eE, cl, cm, eF, cn, aZ, co int32
	var cp, cq, cr, bs, cs, bt, eG, eH, ct, eI, eJ, cu, cv, ae, aa, Y int32
	var v, w, eK, cw, cx, bu, eL, eM, eN, cy, cz, cA, cB, bv, aA, eO int32
	var eP, eQ, a0, cC, cD, bw, bx, eR, A, a1, eS, eT, aB, eU, af, eV int32
	var eW, eX, ab, eY, eZ, aC, cE, e0, e1, e2, e3, by, bz, bA, ac, e4 int32
	var cF, e5, ap, aq, e6, cG, e7, e8, e9, fa, fb, fc, ag, fd, ar, fe int32
	var ff, fg, fh, fi, cH, cI, fj, cJ, fk, cK, cL, cM, bB, ah, a2, bC int32
	var V, fl, a3, cN, cO, a4, ai, as, fm, fn, fo, e, fp, cP, a5, fq int32
	var aD, a6, aE, cQ, bD, fr, cR, cS, cT, fs, cU, cV, cW, cX, cY, ft int32
	var aF, cZ, c0, a7, fu, bE, bF, bG, c1, fv, fw, c2, a8, bH, c3, fx int32
	var fy, c4, c5, bI, c6, c7, c8, bJ, c9, fz, fA, da, db, dc, dd, de int32
	var df, dg, a9, fB, fC, bK, bL, bM, dh, fD, fE, di, dj, bN, dk, dl int32
	var bO, ba, bP, bQ, bR, x, fF, dm, dn, fG, fH, bS, do, dp, fI, bT int32
	var dq, dr, bU, ds, aG, aj, B, O, bb, P, fJ, dt, bV, fK, fL, fM int32
	var du, bW, fN, dv, dw, fO, bc, at, bX, fP, fQ, fR, fS, fT, aH, W int32
	var fU, fV, fW, fX, aI, fY, dx, fZ, dy, dz, bY, f0, f1, f2, aJ, f3 int32
	var dA, dB, dC, Z, f4, f5, dD, f6, bd, dE, dF, f7, dG, f8, f9, bZ int32
	var ga, be, gb, dH, gc, aK, b0, b1, aL, au, aM, aN, gd, ge, gf, ak int32
	var gg, dI, b2, gh, gi, al, Q, R, S, T, U, gj, gk, gl, gm, gn int32
	var gp, gq, aO, gr, dJ, gs, gt, gu, gv, gw, bf, gx, gy, bg, gz, gA int32
	var gB, b3, gC, gD, gE, gF, gG, dK, dL, dM, b4, gH, gI, bh, gJ, gK int32
	var D, E, F, G, C, H, I, J, gL, gM, gN, aP, gO, gP, gQ, gR int32
	var gS, gT, gU, bi, gV, gW, dN, dO, am, gX, dP, gY, aQ, bj, gZ, dQ int32
	var g0, b5, g1, g2, dR, g3, dS, g4, g5, bk, g6, aR, b6, g7, g8, g9 int32
	var g, h, i, j, k, l, n, o, p, q, r, ha, hb, hc, hd, he int32
	var hf, N, hg, hh, hi int32
	var hj, y, z, K, dT, s int64
	_, _ = gD, gF
	X = 0
	dU = m.G1
	if dU == 2 {
		goto n
	}
	c = l0
	an = l1
	t = l2
	bl = X
	b7 = X
	b8 = X
	av = X
	bm = X
	bn = X
	b9 = X
	y = 0
	u = X
o:
	ea = m.G1
	if ea == 2 {
		goto p
	}
	f = X
q:
	eh = m.G1
	if eh == 0 {
		goto r
	}
	d = b7
	aS = b8
	aw = b9
s:
	ek = m.G1
	if ek == 0 {
		goto t
	}
	bp = bl
	aT = aS
	ad = bm
	ao = bn
u:
	ep = m.G1
	if aT != 0 {
		goto v
	}
	cc = 1
w:
	if cc != 0 {
		goto x
	}
	br = av
y:
	eu = m.G1
	if eu == 0 {
		goto z
	}
	ax = bp
	aV = aT
A:
	ev = m.G1
	if ev == 0 {
		goto B
	}
	ch = ax
	ci = aV
C:
	ay = ch
	az = ci
	cj = br
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = m.G1
	if ew == 0 {
		goto E
	}
	aW = cj
F:
	eA = m.G1
	if eA == 0 {
		goto G
	}
	aX = aW
H:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(f == 1) != 0 {
		goto I
	}
	aY = aX
J:
	eE = m.G1
	if aY != 0 {
		goto K
	}
	cl = 1
L:
	if cl == 0 {
		aR = c
		b6 = aY
		goto h
	}
	cm = aY
M:
	eF = m.G1
	if eF == 0 {
		goto N
	}
	cp = ay
	cq = az
	cr = cm
O:
	bs = cp
	cs = cq
	bt = cr
P:
	eG = m.G1
	if eG == 0 {
		goto Q
	}
	cv = cs
R:
	ae = bs
	aa = cv
	Y = bt
	v = ad
	w = ao
i:
	eK = m.G1
	if eK == 0 {
		goto S
	}
	bu = an
T:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(f == 2) != 0 {
		goto U
	}
V:
	eN = m.G1
	if eN == 0 {
		goto W
	}
	cA = bu
	cB = ae
X:
	bv = cA
	aA = cB
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(f == 3) != 0 {
		goto Z
	}
aa:
	eQ = m.G1
	if eQ == 0 {
		goto ab
	}
	bw = bv
	bx = aA
ac:
	eR = m.G1
	if eR == 0 {
		D = bw
		E = t
		F = bx
		G = aa
		C = Y
		H = v
		I = w
		K = y
		J = u
		goto b
	}
	A = bw
	a1 = bx
ad:
	eS = m.G1
	if eS == 0 {
		goto ae
	}
	aB = aa
af:
	eU = m.G1
	if eU == 0 {
		goto ag
	}
	af = Y
ah:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(f == 4) != 0 {
		goto ai
	}
	ab = a1
aj:
	eY = m.G1
	eZ = m.G1
	if eZ != 0 {
		goto ak
	}
	aC = base.B2i32(ab < 0)
al:
	if aC != 0 {
		goto am
	}
	cE = 1
an:
	if cE != 0 {
		goto ao
	}
ap:
	e3 = m.G1
	if e3 == 0 {
		goto aq
	}
	bz = ab
	bA = aC
	ac = af
j:
	e4 = m.G1
	if e4 == 0 {
		goto ar
	}
	ap = bz
	aq = bA
as:
	e6 = m.G1
	if aq != 0 {
		goto at
	}
	cG = 1
au:
	if cG != 0 {
		goto av
	}
aw:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(f == 7) != 0 {
		goto ax
	}
	ag = ap
ay:
	fd = m.G1
	if fd != 0 {
		goto az
	}
	ar = base.B2i32(0 <= ag)
aA:
	fe = m.G1
	if fe == 0 {
		goto aB
	}
aC:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(f == 8) != 0 {
		goto aD
	}
aE:
	fh = m.G1
	if fh == 0 {
		D = A
		E = t
		F = ag
		G = ar
		C = ac
		H = v
		I = w
		K = y
		J = u
		goto b
	}
aF:
	fi = m.G1
	if fi == 0 {
		goto aG
	}
	cK = A
	cL = ar
	cM = ac
aH:
	bB = cK
	ah = t
	a2 = ag
	bC = cL
	V = cM
k:
	fl = m.G1
	if fl == 0 {
		goto aI
	}
	a4 = bB
	ai = a2
	as = bC
	z = y
aJ:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(f == 9) != 0 {
		goto aK
	}
	e = ah
aL:
	fp = m.G1
	if fp == 0 {
		goto aM
	}
	ba = a4
	bP = ai
	bQ = as
	bR = v
	x = w
aN:
	fF = m.G1
	if fF == 0 {
		goto aO
	}
	aG = ba
	aj = bP
	B = bQ
	O = V
	bb = bR
	P = u
aP:
	fJ = m.G1
	if fJ == 0 {
		goto aQ
	}
	bV = bb
aR:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(f == 10) != 0 {
		goto aS
	}
	du = bV
aT:
	bW = du
l:
	fN = m.G1
	if fN == 0 {
		goto aU
	}
	bc = aG
	at = aj
	bX = bW
aV:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(f == 11) != 0 {
		goto aW
	}
aX:
	fR = m.G1
	if fR == 0 {
		goto aY
	}
	aH = bc
	W = bX
aZ:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(f == 12) != 0 {
		goto a0
	}
a1:
	fW = m.G1
	if fW == 0 {
		goto a2
	}
	aI = at
a3:
	fY = m.G1
	if fY == 0 {
		goto a4
	}
	bY = aH
a5:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(f == 13) != 0 {
		goto a6
	}
	aJ = aI
a7:
	f3 = m.G1
	if f3 == 0 {
		goto a8
	}
	dB = bY
a9:
	dC = dB
	Z = aJ
ba:
	f4 = m.G1
	f5 = m.G1
	if f5 != 0 {
		goto bb
	}
	dD = *(*int32)(unsafe.Add(a, uint32(Z)+108))
	f6 = *(*int32)(unsafe.Add(a, uint32(Z)+112))
	bd = dD
	dE = base.B2i32(dD < f6)
bc:
	if dE != 0 {
		goto bd
	}
	dF = 1
be:
	if dF != 0 {
		goto bf
	}
	be = bd
bg:
	gb = m.G1
	if gb == 0 {
		goto bh
	}
	b0 = be
	b1 = Z
	aL = B
	au = O
	aM = W
	aN = P
bi:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(f == 15) != 0 {
		goto bj
	}
	ak = b1
bk:
	gg = m.G1
	if gg == 0 {
		goto bl
	}
	b2 = b0
bm:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(f == 16) != 0 {
		goto bn
	}
bo:
	al = b2
	Q = ak
	R = aL
	S = au
	T = aM
	U = aN
d:
	gj = m.G1
	if gj == 0 {
		goto bp
	}
	aO = al
bq:
	gr = m.G1
	if aO != 0 {
		goto br
	}
	dJ = 1
bs:
	if dJ != 0 {
		goto bt
	}
bu:
	gv = m.G1
	if gv == 0 {
		goto bv
	}
	bf = aO
bw:
	gx = m.G1
	if gx == 0 {
		goto bx
	}
	bg = bf
by:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(f == 18) != 0 {
		goto bz
	}
	b3 = Q
bA:
	gC = m.G1
	if gC == 0 {
		goto bB
	}
	dL = bg
bC:
	dM = dL
	b4 = b3
bD:
	gH = m.G1
	if gH == 0 {
		goto bE
	}
	bh = dM
bF:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(f == 19) != 0 {
		goto bG
	}
bH:
	D = bh
	E = e
	F = b4
	G = R
	C = S
	H = T
	I = x
	K = z
	J = U
b:
	gL = m.G1
	if gL == 0 {
		goto bI
	}
	aP = d
bJ:
	gO = m.G1
	if gO == 0 {
		goto bK
	}
bL:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(f == 20) != 0 {
		goto bM
	}
	bi = aP
bN:
	gV = m.G1
	if gV == 0 {
		goto bO
	}
	dN = c
bP:
	dO = dN
	am = bi
bQ:
	gX = m.G1
	if gX == 0 {
		goto bR
	}
	aQ = dO
	bj = F
bS:
	gZ = m.G1
	if aQ != 0 {
		goto bT
	}
	dQ = 1
bU:
	if dQ != 0 {
		goto bV
	}
	dS = aQ
bW:
	g4 = m.G1
	if g4 == 0 {
		goto bX
	}
	aR = dS
	b6 = C
h:
	g7 = m.G1
	if g7 == 0 {
		goto bY
	}
c:
	g9 = m.G1
	if g9 == 0 {
		goto bZ
	}
b0:
	m.StepsLeft = b
	return
n:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 52
	dY = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(L)))
	d0 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	d3 = *(*int32)(unsafe.Add(a, uint32(L)+20))
	d4 = *(*int32)(unsafe.Add(a, uint32(L)+24))
	d5 = *(*int32)(unsafe.Add(a, uint32(L)+28))
	d6 = *(*int32)(unsafe.Add(a, uint32(L)+32))
	d7 = *(*int32)(unsafe.Add(a, uint32(L)+36))
	hj = *(*int64)(unsafe.Add(a, uint32(L)+40))
	d8 = *(*int32)(unsafe.Add(a, uint32(L)+48))
	d9 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	c = dZ
	an = d9
	t = d0
	bl = d1
	b7 = d2
	b8 = d3
	av = d4
	bm = d5
	bn = d6
	b9 = d7
	y = hj
	u = d8
	goto o
a:
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = r
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 4
	hf = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(N))) = g
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(N)+36)) = aw
	*(*int64)(unsafe.Add(a, uint32(N)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(N)+48)) = q
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 52
	m.StepsLeft = b
	return
p:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	f = eg
	goto q
r:
	ei = m.G0
	ca = ei - 16
	m.G0 = ca
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+201)))
	d = cb
	aS = ej
	aw = ca
	goto s
t:
	if aS != 0 {
		ae = bl
		aa = aS
		Y = av
		v = bm
		w = bn
		goto i
	}
	el = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(el)+12))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+77)))
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(em)
	en = *(*int32)(unsafe.Add(a, uint32(d)+24))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+78)))
	bp = bo
	aT = eo & 1
	ad = c + 4
	ao = en
	goto u
v:
	cc = ep
	goto w
x:
	eq = m.G1
	cd = 0
	if base.B2i32(eq == cd)|base.B2i32(f == cd) != 0 {
		goto b1
	}
	aU = av
b2:
	et = m.G1
	if aU != 0 {
		goto b3
	}
	ce = 1
b4:
	if ce == 0 {
		aR = c
		b6 = aU
		goto h
	}
	br = aU
	goto y
b1:
	bq = 0
	m.StepsLeft = b - 1
	er = Fn2416(m, d, bq, ad, bq)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		g = c
		h = an
		i = t
		j = bp
		k = d
		l = aT
		n = av
		o = ad
		p = ao
		s = y
		q = u
		r = bq
		goto a
	}
	aU = er
	goto b2
b3:
	ce = et
	goto b4
z:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ax = cf
	aV = base.B2i32(cf < 2)
	goto A
B:
	if aV != 0 {
		bs = ax
		cs = aV
		bt = br
		goto P
	}
	cg = 4
	ch = ax<<(uint(cg)%32) - cg
	ci = ax + 1
	goto C
E:
	ex = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ey = *(*int32)(unsafe.Add(a, uint32(ex+ay)))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(ey)+78)))
	aW = ez & 1
	goto F
G:
	if aW != 0 {
		cm = aW
		goto M
	}
	aX = az - 2
	goto H
I:
	m.StepsLeft = b - 1
	eC = Fn2416(m, d, aX, ad, 0)
	a = m.M
	b = m.StepsLeft
	ck = 1
	eD = m.G1
	if eD == ck {
		g = c
		h = an
		i = t
		j = ay
		k = d
		l = az
		n = aX
		o = ad
		p = ao
		s = y
		q = u
		r = ck
		goto a
	}
	aY = eC
	goto J
K:
	cl = eE
	goto L
N:
	cn = ay - 16
	aZ = az - 1
	co = base.B2i32(2 < uint32(aZ))
	if 2 < uint32(aZ) {
		ay = cn
		az = aZ
		cj = co
		goto D
	}
	cp = cn
	cq = aZ
	cr = co
	goto O
Q:
	if ao&1 == 0 {
		goto b5
	}
b6:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d)+91)))
	eI = base.B2i32(ct == 0)
	if ct == 0 {
		ae = bs
		aa = eI
		Y = bt
		v = ad
		w = ao
		goto i
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cu = eJ | 16
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cu
	cv = cu
	goto R
b5:
	eH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = eH & -2
	goto b6
S:
	if an != 0 {
		A = an
		a1 = ae
		goto ad
	}
	cw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cx = base.B2i32(cw <= 0)
	if cw <= 0 {
		D = cx
		E = t
		F = ae
		G = aa
		C = Y
		H = v
		I = w
		K = y
		J = u
		goto b
	}
	bu = cx
	goto T
U:
	m.StepsLeft = b - 1
	Fn3187(m, c, 0)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		g = c
		h = bu
		i = t
		j = ae
		k = d
		l = aa
		n = Y
		o = v
		p = w
		s = y
		q = u
		r = 2
		goto a
	}
	goto V
W:
	cy = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cz = base.B2i32(cy < 3)
	if cy < 3 {
		D = cz
		E = t
		F = ae
		G = aa
		C = Y
		H = v
		I = w
		K = y
		J = u
		goto b
	}
	cA = cz
	cB = 2
	goto X
Z:
	m.StepsLeft = b - 1
	Fn3187(m, c, aA)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		g = c
		h = bv
		i = t
		j = aA
		k = d
		l = aa
		n = Y
		o = v
		p = w
		s = y
		q = u
		r = 3
		goto a
	}
	goto aa
ab:
	a0 = aA + 1
	cC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cD = base.B2i32(a0 < cC)
	if a0 < cC {
		bv = cD
		aA = a0
		goto Y
	}
	bw = cD
	bx = a0
	goto ac
ae:
	eT = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aB = eT
	goto af
ag:
	if aB != 0 {
		bz = a1
		bA = aB
		ac = Y
		goto j
	}
	af = 0
	goto ah
ai:
	m.StepsLeft = b - 1
	eW = Fn2992(m, d, A)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		g = c
		h = A
		i = t
		j = a1
		k = d
		l = aB
		n = af
		o = v
		p = w
		s = y
		q = u
		r = 4
		goto a
	}
	ab = eW
	goto aj
ak:
	aC = aB
	goto al
am:
	cE = eY
	goto an
ao:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(f == 5) != 0 {
		goto b7
	}
b8:
	e2 = m.G1
	if e2 == 0 {
		D = A
		E = t
		F = ab
		G = aC
		C = af
		H = v
		I = w
		K = y
		J = u
		goto b
	}
	goto ap
b7:
	m.StepsLeft = b - 1
	Fn3187(m, c, ab)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		g = c
		h = A
		i = t
		j = ab
		k = d
		l = aC
		n = af
		o = v
		p = w
		s = y
		q = u
		r = 5
		goto a
	}
	goto b8
aq:
	by = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if by != 0 {
		bz = ab
		bA = by
		ac = af
		goto j
	}
	bB = A
	ah = A
	a2 = ab
	bC = by
	V = af
	goto k
ar:
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+201)))
	ap = cF
	aq = base.B2i32(e5 == 0)
	goto as
at:
	cG = e6
	goto au
av:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(f == 6) != 0 {
		goto b9
	}
ca:
	e9 = m.G1
	if e9 == 0 {
		D = A
		E = t
		F = ap
		G = aq
		C = ac
		H = v
		I = w
		K = y
		J = u
		goto b
	}
	goto aw
b9:
	m.StepsLeft = b - 1
	Fn2254(m, c, 25263156, 0)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		g = c
		h = A
		i = t
		j = ap
		k = d
		l = aq
		n = ac
		o = v
		p = w
		s = y
		q = u
		r = 6
		goto a
	}
	goto ca
ax:
	m.StepsLeft = b - 1
	fb = Fn2992(m, ap, A)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		g = c
		h = A
		i = t
		j = ap
		k = d
		l = aq
		n = ac
		o = v
		p = w
		s = y
		q = u
		r = 7
		goto a
	}
	ag = fb
	goto ay
az:
	ar = aq
	goto aA
aB:
	if ar != 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = A
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn2254(m, c, 25307462, aw)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		g = c
		h = A
		i = t
		j = ag
		k = d
		l = ar
		n = ac
		o = v
		p = w
		s = y
		q = u
		r = 8
		goto a
	}
	goto aE
aG:
	cH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if cH != 0 {
		cI = ag << 4
		fj = *(*int32)(unsafe.Add(a, uint32(d)+16))
		cJ = cI + fj
		fk = *(*int32)(unsafe.Add(a, uint32(cJ)))
		cK = cJ
		cL = cI
		cM = fk
		goto aH
	}
	bB = cH
	ah = t
	a2 = ag
	bC = ar
	V = 0
	goto k
aI:
	a3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	cN = base.B2i32(a3 == 0)
	if a3 == 0 {
		D = cN
		E = ah
		F = a2
		G = a3
		C = V
		H = v
		I = w
		K = y
		J = u
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	a4 = cN
	ai = cO
	as = a3
	z = base.I64_extend_i32_u(cO) + 1
	goto aJ
aK:
	m.StepsLeft = b - 1
	fn = Fn2210(m, d, z)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		g = c
		h = a4
		i = ah
		j = ai
		k = d
		l = as
		n = V
		o = v
		p = w
		s = z
		q = u
		r = 9
		goto a
	}
	e = fn
	goto aL
aM:
	if e == 0 {
		D = a4
		E = e
		F = ai
		G = as
		C = V
		H = v
		I = w
		K = z
		J = u
		goto b
	}
	if ai != 0 {
		goto cb
	}
cc:
	cP = 0
	*(*uint8)(unsafe.Add(a, uint32(e+ai))) = uint8(cP)
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	fq = int32(*(*int8)(unsafe.Add(a, uint32(a5)+uint32(_consts[3]))))
	if fq < cP {
		goto cd
	}
	cU = a5
	cV = as
	cW = v
ce:
	cX = 0
	cY = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if cX < cY {
		goto cf
	}
cg:
	bO = 0
ch:
	ba = base.B2i32(bO == 0)
	bP = cU
	bQ = cV
	bR = cW
	x = bO
	goto aN
cb:
	base.MemoryCopy(m, e, as, ai)
	goto cc
cd:
	if a5 == 91 {
		goto ci
	}
	aD = a5
cj:
	a6 = 1
	aE = e
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(e+a6))))
	if cQ == aD {
		goto cl
	}
	cR = cQ
	cS = a6
cm:
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(cR)
	cT = 1
	a6 = cS + cT
	aE = aE + cT
	goto ck
ci:
	aD = 93
	goto cj
cn:
	fs = 0
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(fs)
	cU = bD
	cV = aE
	cW = aD
	goto ce
cl:
	bD = a6 + 1
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(bD+e))))
	if aD != fr {
		goto cn
	}
	cR = aD
	cS = bD
	goto cm
cf:
	ft = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aF = cX
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = base.B2i32(uint32(aF) < 2)
	c0 = ft + (aF^cZ)<<4
	a7 = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	if V == 0 {
		goto e
	}
	fu = *(*int32)(unsafe.Add(a, uint32(c0)))
	bE = fu
	bF = V
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if bG == c1 {
		goto cq
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+uint32(_consts[6]))))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+uint32(_consts[6]))))
	if fv != fw {
		goto cr
	}
cs:
	c2 = 1
	bE = bE + c2
	bF = bF + c2
	goto cp
f:
	dl = aF + 1
	if dl != cY {
		aF = dl
		goto co
	}
	goto cg
e:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if c4 == 0 {
		goto ct
	}
	c5 = c4
	bI = e + 1
	c6 = 0
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = (c6 + c5&223) * -1640531535
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if c8 != 0 {
		c5 = c8
		bI = bI + 1
		c6 = c7
		goto cu
	}
	bJ = c7
cv:
	c9 = *(*int32)(unsafe.Add(a, uint32(a7)+36))
	if c9 != 0 {
		goto cw
	}
	db = a7 + 28
	dc = a7 + 32
cx:
	dd = 28480084
	de = *(*int32)(unsafe.Add(a, uint32(db)))
	if de == 0 {
		bN = dd
		goto g
	}
	df = dc
	dg = de
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(df)))
	fB = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	if bJ != fB {
		goto m
	}
	fC = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	bK = fC
	bL = e
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if bM == dh {
		goto cA
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+uint32(_consts[6]))))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+uint32(_consts[6]))))
	if fD != fE {
		goto m
	}
cB:
	di = 1
	bK = bK + di
	bL = bL + di
	goto cz
cr:
	if cZ != aF {
		goto f
	}
	a8 = 0
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[8]))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(a8+V))))
	if bH == c3 {
		goto cD
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+uint32(_consts[6]))))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+uint32(_consts[6]))))
	if fx != fy {
		goto f
	}
cE:
	a8 = a8 + 1
	goto cC
cq:
	if bG != 0 {
		goto cs
	}
	goto e
cD:
	if bH != 0 {
		goto cE
	}
	goto e
ct:
	bJ = 0
	goto cv
cw:
	fz = *(*int32)(unsafe.Add(a, uint32(a7)+24))
	fA = base.I32_rem_u_s(bJ, fz)
	da = c9 + fA<<3
	db = da
	dc = da + 4
	goto cx
g:
	dk = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	if dk != 0 {
		bO = dk
		goto ch
	}
	goto f
cF:
	bN = dd
	goto g
m:
	dj = dg - 1
	if dj != 0 {
		df = a9
		dg = dj
		goto cy
	}
	goto cF
cA:
	if bM != 0 {
		goto cB
	}
	bN = a9
	goto g
aO:
	if ba != 0 {
		b0 = ba
		b1 = bP
		aL = bQ
		au = V
		aM = bR
		aN = u
		goto bi
	}
	dm = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+60))
	if dn == 0 {
		goto cG
	}
	fG = *(*int32)(unsafe.Add(a, uint32(c)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+16))
	bS = fH + 12
	do = -1
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = do + 1
	fI = *(*int32)(unsafe.Add(a, uint32(bS)))
	if fI != dn {
		bS = bS + 16
		do = dp
		goto cH
	}
	bT = dp
cI:
	dq = int32(1) << (uint(bT) % 32)
	dr = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if dr != 0 {
		goto cJ
	}
	bU = c
cK:
	ds = *(*int32)(unsafe.Add(a, uint32(bU)+92))
	aG = dq
	aj = bU
	B = bT
	O = dm
	bb = ds
	P = dq & ds
	goto aP
cG:
	bT = -32768
	goto cI
cJ:
	bU = dr
	goto cK
aQ:
	if P != 0 {
		bW = bb
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+92)) = aG | bb
	dt = base.B2i32(B != 1)
	if B != 1 {
		bW = dt
		goto l
	}
	bV = dt
	goto aR
aS:
	m.StepsLeft = b - 1
	fL = Fn2274(m, aj)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		g = c
		h = aG
		i = e
		j = aj
		k = d
		l = B
		n = O
		o = bV
		p = x
		s = z
		q = P
		r = 10
		goto a
	}
	du = fL
	goto aT
aU:
	dv = *(*int32)(unsafe.Add(a, uint32(aj)+88))
	*(*int32)(unsafe.Add(a, uint32(aj)+88)) = dv | aG
	dw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dw + 3
	fO = *(*int32)(unsafe.Add(a, uint32(x)))
	bc = fO
	at = dw
	bX = dv
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn3188(m, c, B, at, bc, 25171482)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		g = c
		h = bc
		i = e
		j = at
		k = d
		l = B
		n = O
		o = bX
		p = x
		s = z
		q = P
		r = 11
		goto a
	}
	goto aX
aY:
	fS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fT = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aH = fT + 1
	W = fS
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn3189(m, c, O, x, at, aH, W)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		g = c
		h = aH
		i = e
		j = at
		k = d
		l = B
		n = O
		o = W
		p = x
		s = z
		q = P
		r = 12
		goto a
	}
	goto a1
a2:
	fX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aI = fX
	goto a3
a4:
	if aI != 0 {
		dC = aH
		Z = aI
		goto ba
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if dx == 0 {
		goto cL
	}
	dz = dx
cM:
	bY = dz
	goto a5
cL:
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	dy = fZ | 128
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(dy)
	dz = dy
	goto cM
a6:
	m.StepsLeft = b - 1
	f1 = Fn2410(m, c)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		g = c
		h = bY
		i = e
		j = aI
		k = d
		l = B
		n = O
		o = W
		p = x
		s = z
		q = P
		r = 13
		goto a
	}
	aJ = f1
	goto a7
a8:
	dA = base.B2i32(aJ == 0)
	if aJ == 0 {
		al = dA
		Q = aJ
		R = B
		S = O
		T = W
		U = P
		goto d
	}
	dB = dA
	goto a9
bb:
	bd = dC
	dE = W
	goto bc
bd:
	dF = f4
	goto be
bf:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(f == 14) != 0 {
		goto cN
	}
	bZ = bd
cO:
	ga = m.G1
	if ga == 0 {
		al = bZ
		Q = Z
		R = B
		S = O
		T = W
		U = P
		goto d
	}
	be = bZ
	goto bg
cN:
	dG = 0
	m.StepsLeft = b - 1
	f8 = Fn2425(m, Z, 155, B, dG, dG)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		g = c
		h = bd
		i = e
		j = Z
		k = d
		l = B
		n = O
		o = W
		p = x
		s = z
		q = P
		r = 14
		goto a
	}
	bZ = f8
	goto cO
bh:
	*(*int32)(unsafe.Add(a, uint32(Z)+108)) = be + 1
	dH = be * 20
	gc = *(*int32)(unsafe.Add(a, uint32(Z)+104))
	aK = dH + gc
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(aK))) = 155
	al = dH
	Q = aK
	R = B
	S = O
	T = W
	U = P
	goto d
bj:
	m.StepsLeft = b - 1
	ge = Fn2405(m, c, 0, e, au)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		g = c
		h = b0
		i = e
		j = b1
		k = d
		l = aL
		n = au
		o = aM
		p = x
		s = z
		q = aN
		r = 15
		goto a
	}
	ak = ge
	goto bk
bl:
	dI = base.B2i32(ak == 0)
	if ak == 0 {
		al = dI
		Q = ak
		R = aL
		S = au
		T = aM
		U = aN
		goto d
	}
	b2 = dI
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn3190(m, c, ak, 0)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		g = c
		h = b2
		i = e
		j = ak
		k = d
		l = aL
		n = au
		o = aM
		p = x
		s = z
		q = aN
		r = 16
		goto a
	}
	goto bo
bp:
	gk = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(gk) <= uint32(e) {
		goto cP
	}
	gl = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(gl) <= uint32(e) {
		goto cQ
	}
	gn = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(e) < uint32(gn)) {
		gp = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(e))) = gp
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = e
		D = al
		E = e
		F = Q
		G = R
		C = S
		H = T
		I = x
		K = z
		J = U
		goto b
	}
cP:
	gq = *(*int32)(unsafe.Add(a, uint32(d)+552))
	aO = base.B2i32(gq == 0)
	goto bq
cQ:
	gm = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(e))) = gm
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = e
	D = al
	E = e
	F = Q
	G = R
	C = S
	H = T
	I = x
	K = z
	J = U
	goto b
br:
	dJ = gr
	goto bs
bt:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(f == 17) != 0 {
		goto cR
	}
cS:
	gu = m.G1
	if gu == 0 {
		D = aO
		E = e
		F = Q
		G = R
		C = S
		H = T
		I = x
		K = z
		J = U
		goto b
	}
	goto bu
cR:
	m.StepsLeft = b - 1
	Fn2185(m, d, e)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		g = c
		h = aO
		i = e
		j = Q
		k = d
		l = R
		n = S
		o = T
		p = x
		s = z
		q = U
		r = 17
		goto a
	}
	goto cS
bv:
	gw = *(*int32)(unsafe.Add(a, _consts[9]))
	bf = base.B2i32(gw == 0)
	goto bw
bx:
	if bf != 0 {
		dM = bf
		b4 = Q
		goto bD
	}
	gy = *(*int32)(unsafe.Add(a, _consts[10]))
	bg = gy
	goto by
bz:
	m.StepsLeft = b - 1
	gA = m.T0[bg].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		g = c
		h = bg
		i = e
		j = Q
		k = d
		l = R
		n = S
		o = T
		p = x
		s = z
		q = U
		r = 18
		goto a
	}
	b3 = gA
	goto bA
bB:
	gD = 28479688
	gE = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = gE - b3
	gF = 28479724
	gG = *(*int32)(unsafe.Add(a, _consts[12]))
	dK = gG - 1
	*(*int32)(unsafe.Add(a, _consts[12])) = dK
	dL = dK
	goto bC
bE:
	gI = *(*int32)(unsafe.Add(a, _consts[13]))
	bh = gI
	goto bF
bG:
	m.StepsLeft = b - 1
	m.T0[bh].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		g = c
		h = bh
		i = e
		j = b4
		k = d
		l = R
		n = S
		o = T
		p = x
		s = z
		q = U
		r = 19
		goto a
	}
	goto bH
bI:
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if gM != 0 {
		goto c
	}
	gN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aP = gN
	goto bJ
bK:
	if aP != 0 {
		dO = c
		am = aP
		goto bQ
	}
	gP = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if gP == 0 {
		goto cT
	}
cU:
	goto bL
cT:
	gQ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	gR = gQ | 128
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(gR)
	goto cU
bM:
	m.StepsLeft = b - 1
	gT = Fn2410(m, c)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		g = c
		h = D
		i = E
		j = F
		k = aP
		l = G
		n = C
		o = H
		p = I
		s = K
		q = J
		r = 20
		goto a
	}
	bi = gT
	goto bN
bO:
	gW = base.B2i32(bi == 0)
	if bi == 0 {
		goto c
	}
	dN = gW
	goto bP
bR:
	dP = *(*int32)(unsafe.Add(a, uint32(am)+108))
	gY = *(*int32)(unsafe.Add(a, uint32(am)+112))
	aQ = base.B2i32(dP < gY)
	bj = dP
	goto bS
bT:
	dQ = gZ
	goto bU
bV:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(f == 21) != 0 {
		goto cV
	}
	dR = aQ
cW:
	g3 = m.G1
	if g3 == 0 {
		goto c
	}
	dS = dR
	goto bW
cV:
	b5 = 0
	m.StepsLeft = b - 1
	g1 = Fn2425(m, am, 170, b5, b5, b5)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		g = aQ
		h = D
		i = E
		j = bj
		k = am
		l = G
		n = C
		o = H
		p = I
		s = K
		q = J
		r = 21
		goto a
	}
	dR = g1
	goto cW
bX:
	*(*int32)(unsafe.Add(a, uint32(am)+108)) = bj + 1
	g5 = *(*int32)(unsafe.Add(a, uint32(am)+104))
	bk = g5 + bj*20
	dT = 0
	*(*int64)(unsafe.Add(a, uint32(bk)+1)) = dT
	g6 = 170
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(g6)
	*(*int64)(unsafe.Add(a, uint32(bk)+9)) = dT
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = 0
	goto c
bY:
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = b6
	g8 = *(*int32)(unsafe.Add(a, uint32(aR)+40))
	*(*int32)(unsafe.Add(a, uint32(aR)+40)) = g8 + 1
	goto c
bZ:
	m.G0 = aw + 16
	goto b0
}
func Fn3052(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, R, S, T, U, V, c, W, X, Y, Z, aa, ab, ac, d, g int32
	var l, u, v, w, x, ad, ae, af, ag, ah, ai, aj, y, ak, z, n int32
	var o, al, p, A, am, q, B, C, D, E, F, i, G, r, an, H int32
	var I, ao, J, ap, K, aq, ar, j, s, as, L, N, at, au, k, av int32
	var O, t, P, aw, Q, e, ax, ay, az, aA, aB, aC, aD, f, aE, aF int32
	var aG int32
	h = 0
	R = m.G1
	if R == 2 {
		goto b
	}
	d = l0
	g = l1
	l = l2
	u = h
	v = h
	w = h
	x = h
c:
	ad = m.G1
	if ad == 2 {
		goto d
	}
	y = h
e:
	ak = m.G1
	if ak == 0 {
		goto f
	}
	n = u
	o = v
g:
	al = m.G1
	if al == 0 {
		goto h
	}
	C = n
	D = o
	E = x
i:
	F = C
	i = D
	G = w
	r = E
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = m.G1
	if an == 0 {
		goto k
	}
	j = F
	s = G
l:
	as = m.G1
	L = 0
	if base.B2i32(as == L)|base.B2i32(y == L) != 0 {
		goto m
	}
	k = j
n:
	av = m.G1
	if av == 0 {
		goto o
	}
	Q = k
p:
	e = Q
a:
	ax = m.G1
	if ax == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 28
	V = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = W
	g = ac
	l = X
	u = Y
	v = Z
	w = aa
	x = ab
	goto c
r:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = N
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = r
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 28
	m.StepsLeft = b
	return 0
d:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	y = aj
	goto e
f:
	z = 0
	n = z
	o = base.B2i32(d|g == z)
	goto g
h:
	if o != 0 {
		e = n
		goto a
	}
	p = 1
	if d == 0 {
		e = p
		goto a
	}
	if g == 0 {
		e = p
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if A != am {
		e = p
		goto a
	}
	q = 0
	if A <= q {
		e = q
		goto a
	}
	B = 0
	C = q
	D = B
	E = B
	goto i
k:
	H = d + i
	I = 16
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(H+I))))
	J = g + i
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(J+I))))
	if ao == ap {
		K = 8
		aq = *(*int32)(unsafe.Add(a, uint32(J+K)))
		ar = *(*int32)(unsafe.Add(a, uint32(H+K)))
		j = ar
		s = aq
		goto l
	}
	m.StepsLeft = b
	return 1
m:
	N = 0
	m.StepsLeft = b - 1
	at = Fn3226(m, N, j, s, l)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		goto r
	}
	k = at
	goto n
o:
	if k != 0 {
		e = k
		goto a
	}
	O = 0
	t = r + 1
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = base.B2i32(t < P)
	if t < P {
		F = O
		i = i + 16
		G = aw
		r = t
		goto j
	}
	Q = O
	goto p
q:
	m.StepsLeft = b
	return e
}
func Fn3226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, cR, cS, cT, cU, cV, l, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int32
	var c5, B, c, d, n, bG, a3, a4, r, a5, j, c6, c7, c8, c9, da int32
	var db, dc, s, dd, bH, bI, bJ, an, de, bK, bL, a6, df, bM, dg, dh int32
	var a7, di, g, a8, dj, bN, bO, bP, R, S, aa, k, dk, dl, bQ, a9 int32
	var dm, bR, dn, T, U, ao, do, bS, bT, ab, ap, dp, dq, aq, dr, ds int32
	var bU, dt, ba, du, dv, bV, bb, dw, ar, dx, dy, as, dz, dA, dB, at int32
	var dC, dD, bc, dE, ac, dF, dG, dH, bW, dI, bX, bY, bZ, b0, t, bd int32
	var be, dJ, bf, ad, ae, V, dK, bg, dL, b1, b2, W, X, b3, b4, b5 int32
	var dM, b6, b7, af, au, u, dN, dO, av, b8, b9, bh, dP, aw, dQ, ax int32
	var dR, dS, dT, dU, ay, ag, az, ah, dV, ca, dW, dX, aA, dY, dZ, aB int32
	var aC, aD, aE, d0, cb, C, ai, bi, bj, Y, d1, v, aF, aG, bk, aH int32
	var cc, bl, bm, bn, aI, cd, aj, ak, ce, cf, cg, ch, ci, aJ, aK, aL int32
	var aM, aN, aO, aP, d2, bo, bp, bq, cj, ck, cl, cm, d3, br, cn, aQ int32
	var aR, aS, bs, d4, d5, co, i, f, w, x, o, y, p, d6, aT, cp int32
	var d7, aU, bt, h, d8, d9, ea, aV, aW, eb, ec, ed, bu, ee, cq, cr int32
	var cs, ef, eg, eh, aX, aY, ei, ej, ek, bv, el, em, en, aZ, bw, eo int32
	var al, ep, eq, er, es, et, D, eu, ev, ew, ex, ey, ez, eA, E, Z int32
	var bx, ct, cu, cv, cw, eB, eC, eD, eE, eF, eG, eH, cx, eI, cy, by int32
	var bz, eJ, bA, cz, eK, bB, cA, cB, cC, cD, cE, am, cF, bC, eL, cG int32
	var cH, eM, cI, eN, cJ, eO, eP, a0, bD, eQ, cK, cL, eR, eS, a1, eT int32
	var cM, bE, cN, eU, cO, F, eV, eW, eX, eY, eZ, e0, e1, G, e2, e3 int32
	var e4, bF, e5, cP, e6, a2, e7, e8, e9, fa, cQ, fb, z, fc, e, fd int32
	var H, I, J, K, L, N, O, P, Q, fe, ff, fg, fh, fi, fj, q int32
	var fk, fl, fm int32
	A = 0
	cR = m.G1
	if cR == 2 {
		goto m
	}
	B = l0
	c = l1
	d = l2
	n = l3
	bG = A
	a3 = A
	a4 = A
	r = A
	a5 = A
	j = A
n:
	c6 = m.G1
	if c6 == 2 {
		goto o
	}
	s = A
p:
	dd = m.G1
	if dd == 0 {
		goto q
	}
	an = bG
r:
	de = m.G1
	if de == 0 {
		goto s
	}
	a6 = an
t:
	df = m.G1
	bM = 0
	if base.B2i32(df == bM)|base.B2i32(s == bM) != 0 {
		goto u
	}
	a7 = B
v:
	di = m.G1
	if di == 0 {
		goto w
	}
	g = a7
	a8 = a6
i:
	dj = m.G1
	if dj == 0 {
		goto x
	}
	R = a8
	S = a3
	aa = a4
	k = a5
y:
	dk = m.G1
	if dk == 0 {
		goto z
	}
	T = R
	U = S
	ao = aa
A:
	do = m.G1
	if do == 0 {
		goto B
	}
	ab = U
	ap = ao
C:
	dp = m.G1
	if dp == 0 {
		goto D
	}
	aq = T
E:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(s == 1) != 0 {
		goto F
	}
	ba = aq
G:
	du = m.G1
	if du == 0 {
		goto H
	}
	bV = ba
I:
	bb = bV
J:
	dw = m.G1
	if dw != 0 {
		goto K
	}
	ar = base.B2i32(bb&255 != 114)
L:
	dx = m.G1
	if dx == 0 {
		goto M
	}
	as = ar
N:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(s == 2) != 0 {
		goto O
	}
	at = as
P:
	dC = m.G1
	if dC == 0 {
		goto Q
	}
	bc = at
j:
	dE = m.G1
	if dE == 0 {
		goto R
	}
	bX = bc
	bY = ab
	bZ = r
S:
	b0 = bX
	t = bY
	bd = ap
	be = bZ
T:
	dJ = m.G1
	if dJ == 0 {
		goto U
	}
	ad = b0
	ae = bd
	V = be
V:
	dK = m.G1
	if dK == 0 {
		goto W
	}
	b1 = t
	b2 = ae
X:
	W = ad
	X = b1
	b3 = b2
	b4 = V
	b5 = j
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = m.G1
	if dM == 0 {
		goto Z
	}
	af = b3
	au = b4
	u = b5
aa:
	dN = m.G1
	if dN == 0 {
		goto ab
	}
	ay = W
	ag = X
	az = af
	ah = au
ac:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(s == 3) != 0 {
		goto ad
	}
	aA = ay
ae:
	dY = m.G1
	if dY == 0 {
		goto af
	}
	aB = aA
	aC = ag
	aD = az
	aE = ah
k:
	d0 = m.G1
	if d0 == 0 {
		goto ag
	}
	C = aB
	ai = aC
	bi = aD
	bj = aE
	Y = u
l:
	d1 = m.G1
	if d1 == 0 {
		goto ah
	}
	cf = C
	cg = ai
	ch = bi
	ci = bj
ai:
	aJ = g
	aK = c
	aL = cf
	aM = cg
	aN = ch
	aO = ci
	aP = Y
f:
	d2 = m.G1
	if d2 == 0 {
		goto aj
	}
	bo = aJ
	bp = aK
	bq = aL
	cj = aM
	ck = aN
	cl = aO
	cm = aP
ak:
	d3 = m.G1
	if d3 == 0 {
		goto al
	}
	i = bo
	f = bp
	w = bq
	x = cj
	o = ck
	y = cl
	p = cm
b:
	d6 = m.G1
	if d6 == 0 {
		goto am
	}
	aU = w
	bt = x
	h = y
an:
	d8 = m.G1
	if d8 == 0 {
		goto ao
	}
	aV = aU
	aW = bt
ap:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(s == 4) != 0 {
		goto aq
	}
	bu = aV
ar:
	ee = m.G1
	if bu != 0 {
		goto as
	}
	cq = 1
at:
	if cq == 0 {
		e = h
		goto a
	}
	cr = bu
	cs = aW
au:
	ef = m.G1
	if ef == 0 {
		goto av
	}
	aX = cr
	aY = cs
aw:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(s == 5) != 0 {
		goto ax
	}
	bv = i
ay:
	el = m.G1
	if el == 0 {
		goto az
	}
	aZ = bv
	bw = aX
aA:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(s == 6) != 0 {
		goto aB
	}
	cP = aZ
aC:
	e6 = m.G1
	if e6 == 0 {
		goto aD
	}
aE:
	z = h
c:
	fc = m.G1
	if fc == 0 {
		goto aF
	}
	e = z
a:
	fd = m.G1
	if fd == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 40
	cV = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(l)))
	cX = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	c1 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	c2 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	c3 = *(*int32)(unsafe.Add(a, uint32(l)+32))
	c4 = *(*int32)(unsafe.Add(a, uint32(l)+36))
	c5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	B = cW
	c = c5
	d = cX
	n = cY
	bG = cZ
	a3 = c0
	a4 = c1
	r = c2
	a5 = c3
	j = c4
	goto n
d:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = Q
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(q))) = H
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = P
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 40
	m.StepsLeft = b
	return 0
o:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	s = dc
	goto p
q:
	bH = 0
	if d != 0 {
		goto aH
	}
	bI = bH
aI:
	if bI == 0 {
		goto aJ
	}
	an = base.B2i32(B == 0)
	goto r
aH:
	bI = base.B2i32(c != bH)
	goto aI
aJ:
	if c != d {
		goto aK
	}
	bJ = 0
aL:
	m.StepsLeft = b
	return bJ
aK:
	bJ = 2
	goto aL
s:
	if an != 0 {
		g = B
		a8 = an
		goto i
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bL = base.B2i32(bK != 157)
	if bK != 157 {
		g = B
		a8 = bL
		goto i
	}
	a6 = bL
	goto t
u:
	m.StepsLeft = b - 1
	dg = Fn3233(m, B, c, d)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		H = B
		I = c
		J = a6
		K = a3
		L = a4
		N = r
		O = a5
		P = j
		Q = 0
		goto d
	}
	a7 = dg
	goto v
w:
	m.StepsLeft = b
	return a7
x:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bP = bN | bO
	R = bN
	S = bO
	aa = base.B2i32(bP&2048 == 0)
	k = bP
	goto y
z:
	if aa != 0 {
		bR = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		dn = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		T = dn
		U = bR
		ao = base.B2i32(bR == 72)
		goto A
	}
	dl = base.B2i32(R&S&2048 == 0)
	if R&S&2048 == 0 {
		aJ = dl
		aK = c
		aL = R
		aM = S
		aN = aa
		aO = r
		aP = j
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dm = base.B2i32(bQ == a9)
	if bQ == a9 {
		z = r
		goto c
	}
	aJ = dm
	aK = a9
	aL = R
	aM = S
	aN = aa
	aO = r
	aP = j
	goto f
B:
	if ao == 0 {
		goto aM
	}
	bT = ao
aN:
	ab = base.B2i32(U != 114)
	ap = bT
	goto C
aM:
	bS = base.B2i32(U == T&255)
	if U == T&255 {
		b0 = T
		t = U
		bd = bS
		be = r
		goto T
	}
	bT = bS
	goto aN
D:
	if ab != 0 {
		bb = T
		goto J
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = dq
	goto E
F:
	m.StepsLeft = b - 1
	ds = Fn3226(m, g, aq, d, n)
	a = m.M
	b = m.StepsLeft
	bU = 1
	dt = m.G1
	if dt == bU {
		H = g
		I = c
		J = aq
		K = ab
		L = ap
		N = r
		O = k
		P = j
		Q = bU
		goto d
	}
	ba = ds
	goto G
H:
	if !(uint32(ba) < 2) {
		dv = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		bV = dv
		goto I
	}
	m.StepsLeft = b
	return 1
K:
	ar = bb
	goto L
M:
	if ar != 0 {
		bc = ar
		goto j
	}
	dy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = dy
	goto N
O:
	m.StepsLeft = b - 1
	dA = Fn3226(m, g, c, as, n)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		H = g
		I = c
		J = as
		K = ab
		L = ap
		N = r
		O = k
		P = j
		Q = 2
		goto d
	}
	at = dA
	goto P
Q:
	dD = base.B2i32(2 <= uint32(at))
	if 2 <= uint32(at) {
		bc = dD
		goto j
	}
	m.StepsLeft = b
	return 1
R:
	ac = 2
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dF != 170 {
		e = ac
		goto a
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if dG != 168 {
		e = ac
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if 0 <= dH {
		e = ac
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dI = base.B2i32(bW != n)
	if bW != n {
		e = ac
		goto a
	}
	bX = dI
	bY = 170
	bZ = ac
	goto S
U:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bf == 0 {
		i = g
		f = c
		w = bf
		x = t
		o = bd
		y = be
		p = j
		goto b
	}
	ad = bf
	ae = t - 114
	V = 0
	goto V
W:
	switch ae {
	case 0:
		bo = g
		bp = c
		bq = ad
		cj = t
		ck = ae
		cl = V
		cm = j
		goto ak
	case 1, 2, 3, 4, 5, 6, 7:
		C = ad
		ai = t
		bi = ae
		bj = V
		Y = j
		goto l
	case 8:
		e = V
		goto a
	default:
	}
	bg = t - 169
	switch bg {
	case 0, 3:
	default:
		C = ad
		ai = t
		bi = bg
		bj = V
		Y = j
		goto l
	}
	dL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b1 = dL
	b2 = bg
	goto X
Z:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	af = b6
	au = b7
	u = base.B2i32(b6 != b7)
	goto aa
ab:
	if u == 0 {
		goto aO
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[6]))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[6]))))
	b9 = base.B2i32(av == b8)
	if av == b8 {
		aB = W
		aC = X
		aD = b9
		aE = av
		goto k
	}
	aJ = g
	aK = c
	aL = W
	aM = X
	aN = b9
	aO = av
	aP = u
	goto f
aP:
	bh = 2
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	aw = dP & 1
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = dQ & 16777216
	dR = base.B2i32(aw != int32(uint32(ax)>>24))
	if aw != int32(uint32(ax)>>24) {
		e = bh
		goto a
	}
	dS = base.B2i32(ax == 0)
	if ax == 0 {
		i = g
		f = c
		w = dS
		x = dR
		o = aw
		y = bh
		p = u
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(d)+44))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ay = dU
	ag = dT
	az = aw
	ah = bh
	goto ac
aO:
	dO = base.B2i32(af == 0)
	if af == 0 {
		goto aP
	}
	aB = W
	aC = X
	aD = dO
	aE = au
	goto k
ad:
	ca = 1
	m.StepsLeft = b - 1
	dW = Fn3234(m, g, ay, ag, ca)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == ca {
		H = g
		I = c
		J = ay
		K = ag
		L = az
		N = ah
		O = k
		P = u
		Q = 3
		goto d
	}
	aA = dW
	goto ae
af:
	dZ = base.B2i32(aA == 0)
	if aA == 0 {
		i = g
		f = c
		w = dZ
		x = ag
		o = az
		y = ah
		p = u
		goto b
	}
	e = ah
	goto a
ag:
	cb = 1
	W = aB + cb
	X = aC + cb
	b3 = aD
	b4 = aE
	b5 = u
	goto Y
ah:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aF = base.B2i32(v == 0)
	if v == 0 {
		i = g
		f = c
		w = C
		x = ai
		o = v
		y = aF
		p = Y
		goto b
	}
	aG = ai - 168
	switch aG {
	case 0, 2:
		i = g
		f = c
		w = C
		x = aG
		o = v
		y = aF
		p = Y
		goto b
	default:
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aH == 0 {
		aj = bk
		ak = aH
		goto g
	}
	if bk != aH {
		aj = bk
		ak = aH
		goto g
	}
	cc = 1
	bl = C + cc
	bm = v + cc
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if aI == 0 {
		aj = bn
		ak = aI
		goto g
	}
	cd = 1
	if bn == aI {
		bl = bl + cd
		bm = bm + cd
		goto aQ
	}
	aj = bn
	ak = aI
g:
	ce = base.B2i32(ak-aj == 0)
	if ak-aj == 0 {
		i = g
		f = c
		w = ce
		x = aG
		o = v
		y = aF
		p = Y
		goto b
	}
	cf = ce
	cg = aG
	ch = v
	ci = aF
	goto ai
aj:
	e = 2
	goto a
al:
	br = 2
	cn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cn == 0 {
		e = br
		goto a
	}
	aQ = bq
	aR = cn
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if aS == bs {
		goto aS
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[6]))))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[6]))))
	if d4 != d5 {
		e = br
		goto a
	}
aT:
	co = 1
	aQ = aQ + co
	aR = aR + co
	goto aR
aS:
	if aS != 0 {
		goto aT
	}
	i = bo
	f = bp
	w = aQ
	x = aR
	o = aS
	y = br
	p = bs
	goto b
am:
	aT = 2
	cp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if (cp^d7)&1028 != 0 {
		e = aT
		goto a
	}
	if k&65536 != 0 {
		z = aT
		goto c
	}
	if k&4096 != 0 {
		e = aT
		goto a
	}
	aU = k & 32
	bt = cp
	h = aT
	goto an
ao:
	if aU != 0 {
		cr = aU
		cs = bt
		goto au
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aV = ea
	aW = d9
	goto ap
aq:
	m.StepsLeft = b - 1
	ec = Fn3226(m, i, aV, aW, n)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		H = i
		I = f
		J = aV
		K = aW
		L = o
		N = h
		O = k
		P = p
		Q = 4
		goto d
	}
	bu = ec
	goto ar
as:
	cq = ee
	goto at
av:
	eg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eh = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aX = eh
	aY = eg
	goto aw
ax:
	m.StepsLeft = b - 1
	ej = Fn3226(m, i, aX, aY, n)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		H = i
		I = f
		J = aX
		K = aY
		L = o
		N = h
		O = k
		P = p
		Q = 5
		goto d
	}
	bv = ej
	goto ay
az:
	if bv != 0 {
		e = h
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(d)+20))
	en = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aZ = en
	bw = em
	goto aA
aB:
	al = 0
	ep = m.G1
	if ep == 2 {
		goto aU
	}
	E = aZ
	Z = bw
	bx = n
	ct = al
	cu = al
	cv = al
	cw = al
aV:
	eB = m.G1
	if eB == 2 {
		goto aW
	}
	cx = al
aX:
	eI = m.G1
	if eI == 0 {
		goto aY
	}
	by = ct
	bz = cu
aZ:
	eJ = m.G1
	if eJ == 0 {
		goto a0
	}
	cB = by
	cC = bz
	cD = cw
a1:
	cE = cB
	am = cC
	cF = cv
	bC = cD
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = m.G1
	if eL == 0 {
		goto a3
	}
	a0 = cE
	bD = cF
a4:
	eQ = m.G1
	cK = 0
	if base.B2i32(eQ == cK)|base.B2i32(cx == cK) != 0 {
		goto a5
	}
	a1 = a0
a6:
	eT = m.G1
	if eT == 0 {
		goto a7
	}
	cO = a1
a8:
	F = cO
e:
	eV = m.G1
	if eV == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e5 = m.G1
	if e5 == 1 {
		H = aZ
		I = f
		J = bw
		K = aY
		L = o
		N = h
		O = k
		P = p
		Q = 6
		goto d
	}
	cP = bF
	goto aC
aU:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 28
	et = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(D)))
	ev = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(D)+16))
	ey = *(*int32)(unsafe.Add(a, uint32(D)+20))
	ez = *(*int32)(unsafe.Add(a, uint32(D)+24))
	eA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = eu
	Z = eA
	bx = ev
	ct = ew
	cu = ex
	cv = ey
	cw = ez
	goto aV
ba:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = cL
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(G))) = E
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = bD
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = bC
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 28
	bF = 0
	goto h
aW:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	cx = eH
	goto aX
aY:
	cy = 0
	by = cy
	bz = base.B2i32(E|Z == cy)
	goto aZ
a0:
	if bz != 0 {
		F = by
		goto e
	}
	bA = 1
	if E == 0 {
		F = bA
		goto e
	}
	if Z == 0 {
		F = bA
		goto e
	}
	cz = *(*int32)(unsafe.Add(a, uint32(E)))
	eK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cz != eK {
		F = bA
		goto e
	}
	bB = 0
	if cz <= bB {
		F = bB
		goto e
	}
	cA = 0
	cB = bB
	cC = cA
	cD = cA
	goto a1
a3:
	cG = E + am
	cH = 16
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(cG+cH))))
	cI = Z + am
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(cI+cH))))
	if eM == eN {
		cJ = 8
		eO = *(*int32)(unsafe.Add(a, uint32(cI+cJ)))
		eP = *(*int32)(unsafe.Add(a, uint32(cG+cJ)))
		a0 = eP
		bD = eO
		goto a4
	}
	bF = 1
	goto h
a5:
	cL = 0
	m.StepsLeft = b - 1
	eR = Fn3226(m, cL, a0, bD, bx)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		goto ba
	}
	a1 = eR
	goto a6
a7:
	if a1 != 0 {
		F = a1
		goto e
	}
	cM = 0
	bE = bC + 1
	cN = *(*int32)(unsafe.Add(a, uint32(E)))
	eU = base.B2i32(bE < cN)
	if bE < cN {
		cE = cM
		am = am + 16
		cF = eU
		bC = bE
		goto a2
	}
	cO = cM
	goto a8
a9:
	bF = F
	goto h
aD:
	if cP != 0 {
		e = h
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if a2 == 118 {
		z = h
		goto c
	}
	if a2 == 171 {
		z = h
		goto c
	}
	if k&16384 != 0 {
		z = h
		goto c
	}
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+32)))
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+32)))
	if e7 != e8 {
		e = h
		goto a
	}
	if a2 == 175 {
		goto bb
	}
bc:
	if a2 == 50 {
		z = h
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if n == cQ {
		z = h
		goto c
	}
	fb = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if cQ != fb {
		e = h
		goto a
	}
	goto aE
bb:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if e9 != fa {
		e = h
		goto a
	}
	goto bc
aF:
	m.StepsLeft = b
	return 0
aG:
	m.StepsLeft = b
	return e
}
func Fn3234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, bm, bn, bo, bp, bq, g, br, bs, bt, bu, bv, bw, bx, x, c int32
	var d, h, aw, ax, ay, by, bz, bA, bB, bC, bD, bE, s, bF, Y, e int32
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, K, L, bR, az, bS int32
	var bT, Z, bU, bV, bW, N, t, bX, bY, aA, bZ, aa, b0, b1, b2, O int32
	var P, b3, y, b4, b5, b6, b7, b8, i, b9, ca, cb, cc, cd, ce, cf int32
	var j, u, ab, aB, aC, aD, aE, cg, ch, ci, cj, ck, cl, cm, aF, cn int32
	var aG, ac, ad, co, ae, aH, cp, af, aI, aJ, aK, aL, aM, z, aN, ag int32
	var cq, aO, aP, cr, aQ, cs, aR, ct, cu, Q, ah, cv, aS, aT, cw, cx int32
	var R, cy, aU, ai, aV, cz, aW, k, cA, cB, cC, cD, cE, cF, cG, l int32
	var cH, cI, cJ, aj, cK, S, cL, cM, cN, T, U, cO, A, cP, cQ, cR int32
	var cS, cT, n, cU, cV, cW, cX, cY, cZ, c0, o, v, ak, aX, aY, aZ int32
	var a0, c1, c2, c3, c4, c5, c6, c7, a1, c8, a2, al, am, c9, an, a3 int32
	var da, ao, a4, a5, a6, a7, a8, B, a9, ap, db, ba, bb, dc, bc, dd int32
	var bd, de, df, V, aq, dg, be, bf, dh, di, W, dj, bg, ar, bh, dk int32
	var bi, p, dl, dm, dn, do, dp, dq, dr, q, ds, dt, du, as, dv, w int32
	var dw, at, dx, dy, dz, au, av, dA, dB, dC, X, dD, bj, bk, dE, bl int32
	var f, dF, C, D, E, F, G, H, I, dG, dH, dI, dJ, dK, dL, r int32
	var dM, dN, dO int32
	J = 0
	bm = m.G1
	if bm == 2 {
		goto g
	}
	x = l0
	c = l1
	d = l2
	h = l3
	aw = J
	ax = J
	ay = J
h:
	by = m.G1
	if by == 2 {
		goto i
	}
	s = J
j:
	bF = m.G1
	if bF == 0 {
		goto k
	}
	Y = aw
	e = ax
l:
	bG = m.G1
	if bG == 0 {
		goto m
	}
	K = Y
	L = ay
n:
	bR = m.G1
	az = 0
	if base.B2i32(bR == az)|base.B2i32(s == az) != 0 {
		goto o
	}
	Z = K
p:
	bU = m.G1
	if bU == 0 {
		goto q
	}
	N = Z
	t = L
r:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(s == 1) != 0 {
		goto s
	}
	aa = N
t:
	b0 = m.G1
	if b0 == 0 {
		goto u
	}
	O = aa
	P = e
v:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(s == 2) != 0 {
		goto w
	}
	S = P
x:
	cL = m.G1
	if cL == 0 {
		goto y
	}
	T = O
	U = S
z:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(s == 3) != 0 {
		goto A
	}
	w = U
B:
	dw = m.G1
	if dw == 0 {
		goto C
	}
	at = h
D:
	dx = m.G1
	if dx == 0 {
		goto E
	}
	au = c
	av = d
F:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(s == 4) != 0 {
		goto G
	}
	X = w
H:
	dD = m.G1
	if X != 0 {
		goto I
	}
	bj = 1
J:
	if bj == 0 {
		f = X
		goto a
	}
	bk = X
K:
	dE = m.G1
	if dE != 0 {
		goto L
	}
	bl = 0
M:
	f = bl
a:
	dF = m.G1
	if dF == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 28
	bq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	x = br
	c = bx
	d = bs
	h = bt
	aw = bu
	ax = bv
	ay = bw
	goto h
d:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = I
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(r))) = x
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = H
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 28
	m.StepsLeft = b
	return 0
i:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	s = bE
	goto j
k:
	Y = base.B2i32(c == 0)
	e = 1
	goto l
m:
	if Y != 0 {
		f = e
		goto a
	}
	if d == 0 {
		f = e
		goto a
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if bH != bI {
		f = e
		goto a
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if bJ != bK {
		f = e
		goto a
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if bL != bM {
		f = e
		goto a
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if bN != bO {
		f = e
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	K = bQ
	L = bP
	goto n
o:
	m.StepsLeft = b - 1
	bS = Fn3226(m, x, K, L, -1)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		C = c
		D = d
		E = h
		F = K
		G = e
		H = L
		I = 0
		goto d
	}
	Z = bS
	goto p
q:
	if Z != 0 {
		f = e
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	N = bW
	t = bV
	goto r
s:
	m.StepsLeft = b - 1
	bY = Fn3226(m, x, N, t, -1)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bZ = m.G1
	if bZ == aA {
		C = c
		D = d
		E = h
		F = N
		G = e
		H = t
		I = aA
		goto d
	}
	aa = bY
	goto t
u:
	if aa != 0 {
		f = e
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = b2
	P = b1
	goto v
w:
	y = 0
	b4 = m.G1
	if b4 == 2 {
		goto O
	}
	j = P
	u = O
	ab = -1
	aB = y
	aC = y
	aD = y
	aE = y
P:
	cg = m.G1
	if cg == 2 {
		goto Q
	}
	aF = y
R:
	cn = m.G1
	if cn == 0 {
		goto S
	}
	ac = aB
	ad = aC
T:
	co = m.G1
	if co == 0 {
		goto U
	}
	aJ = ac
	aK = ad
	aL = aE
V:
	aM = aJ
	z = aK
	aN = aD
	ag = aL
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = m.G1
	if cq == 0 {
		goto X
	}
	Q = aM
	ah = aN
Y:
	cv = m.G1
	aS = 0
	if base.B2i32(cv == aS)|base.B2i32(aF == aS) != 0 {
		goto Z
	}
	R = Q
aa:
	cy = m.G1
	if cy == 0 {
		goto ab
	}
	aW = R
ac:
	k = aW
b:
	cA = m.G1
	if cA == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cK = m.G1
	if cK == 1 {
		C = c
		D = d
		E = h
		F = O
		G = P
		H = t
		I = 2
		goto d
	}
	S = aj
	goto x
O:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 28
	b8 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)))
	ca = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = b9
	u = cf
	ab = ca
	aB = cb
	aC = cc
	aD = cd
	aE = ce
	goto P
ae:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = aT
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(l))) = j
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = ag
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 28
	aj = 0
	goto e
Q:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aF = cm
	goto R
S:
	aG = 0
	ac = aG
	ad = base.B2i32(j|u == aG)
	goto T
U:
	if ad != 0 {
		k = ac
		goto b
	}
	ae = 1
	if j == 0 {
		k = ae
		goto b
	}
	if u == 0 {
		k = ae
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	cp = *(*int32)(unsafe.Add(a, uint32(u)))
	if aH != cp {
		k = ae
		goto b
	}
	af = 0
	if aH <= af {
		k = af
		goto b
	}
	aI = 0
	aJ = af
	aK = aI
	aL = aI
	goto V
X:
	aO = j + z
	aP = 16
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aO+aP))))
	aQ = u + z
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+aP))))
	if cr == cs {
		aR = 8
		ct = *(*int32)(unsafe.Add(a, uint32(aQ+aR)))
		cu = *(*int32)(unsafe.Add(a, uint32(aO+aR)))
		Q = cu
		ah = ct
		goto Y
	}
	aj = 1
	goto e
Z:
	aT = 0
	m.StepsLeft = b - 1
	cw = Fn3226(m, aT, Q, ah, ab)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		goto ae
	}
	R = cw
	goto aa
ab:
	if R != 0 {
		k = R
		goto b
	}
	aU = 0
	ai = ag + 1
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	cz = base.B2i32(ai < aV)
	if ai < aV {
		aM = aU
		z = z + 16
		aN = cz
		ag = ai
		goto W
	}
	aW = aU
	goto ac
ad:
	aj = k
	goto e
y:
	if S != 0 {
		f = S
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = cN
	U = cM
	goto z
A:
	A = 0
	cP = m.G1
	if cP == 2 {
		goto af
	}
	o = U
	v = T
	ak = -1
	aX = A
	aY = A
	aZ = A
	a0 = A
ag:
	c1 = m.G1
	if c1 == 2 {
		goto ah
	}
	a1 = A
ai:
	c8 = m.G1
	if c8 == 0 {
		goto aj
	}
	al = aX
	am = aY
ak:
	c9 = m.G1
	if c9 == 0 {
		goto al
	}
	a5 = al
	a6 = am
	a7 = a0
am:
	a8 = a5
	B = a6
	a9 = aZ
	ap = a7
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = m.G1
	if db == 0 {
		goto ao
	}
	V = a8
	aq = a9
ap:
	dg = m.G1
	be = 0
	if base.B2i32(dg == be)|base.B2i32(a1 == be) != 0 {
		goto aq
	}
	W = V
ar:
	dj = m.G1
	if dj == 0 {
		goto as
	}
	bi = W
at:
	p = bi
c:
	dl = m.G1
	if dl == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dv = m.G1
	if dv == 1 {
		C = c
		D = d
		E = h
		F = T
		G = U
		H = t
		I = 3
		goto d
	}
	w = as
	goto B
af:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 28
	cT = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(n)))
	cV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cZ = *(*int32)(unsafe.Add(a, uint32(n)+24))
	c0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = cU
	v = c0
	ak = cV
	aX = cW
	aY = cX
	aZ = cY
	a0 = cZ
	goto ag
av:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = bf
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(q))) = o
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = ap
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 28
	as = 0
	goto f
ah:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	a1 = c7
	goto ai
aj:
	a2 = 0
	al = a2
	am = base.B2i32(o|v == a2)
	goto ak
al:
	if am != 0 {
		p = al
		goto c
	}
	an = 1
	if o == 0 {
		p = an
		goto c
	}
	if v == 0 {
		p = an
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	da = *(*int32)(unsafe.Add(a, uint32(v)))
	if a3 != da {
		p = an
		goto c
	}
	ao = 0
	if a3 <= ao {
		p = ao
		goto c
	}
	a4 = 0
	a5 = ao
	a6 = a4
	a7 = a4
	goto am
ao:
	ba = o + B
	bb = 16
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ba+bb))))
	bc = v + B
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(bc+bb))))
	if dc == dd {
		bd = 8
		de = *(*int32)(unsafe.Add(a, uint32(bc+bd)))
		df = *(*int32)(unsafe.Add(a, uint32(ba+bd)))
		V = df
		aq = de
		goto ap
	}
	as = 1
	goto f
aq:
	bf = 0
	m.StepsLeft = b - 1
	dh = Fn3226(m, bf, V, aq, ak)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		goto av
	}
	W = dh
	goto ar
as:
	if W != 0 {
		p = W
		goto c
	}
	bg = 0
	ar = ap + 1
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	dk = base.B2i32(ar < bh)
	if ar < bh {
		a8 = bg
		B = B + 16
		a9 = dk
		ap = ar
		goto an
	}
	bi = bg
	goto at
au:
	as = p
	goto f
C:
	if w != 0 {
		f = w
		goto a
	}
	at = base.B2i32(h == 0)
	goto D
E:
	if at != 0 {
		bk = w
		goto K
	}
	dy = *(*int32)(unsafe.Add(a, uint32(d)+40))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+40))
	au = dz
	av = dy
	goto F
G:
	m.StepsLeft = b - 1
	dB = Fn3226(m, x, au, av, -1)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		C = au
		D = av
		E = at
		F = T
		G = w
		H = t
		I = 4
		goto d
	}
	X = dB
	goto H
I:
	bj = dD
	goto J
L:
	bl = bk
	goto M
N:
	m.StepsLeft = b
	return f
}
func Fn3605(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, cy, cz, cA, cB, cC, r, cD, cE, cF, cG, cH, cI, j, a8, a9 int32
	var aK, o, p, cJ, cK, cL, cM, cN, cO, cP, c, cQ, ba, L, N, cR int32
	var bb, bc, bd, cS, be, cT, O, aL, cU, bf, cV, bg, G, cW, bh, P int32
	var s, cX, cY, Q, cZ, c0, R, c1, c2, bi, c3, aM, c4, c5, bj, c6 int32
	var c7, bk, bl, bm, bn, aN, c8, c9, S, da, db, bo, H, dc, bp, T int32
	var t, dd, de, U, df, dg, V, dh, di, dj, aO, dk, dl, bq, dm, dn int32
	var br, bs, bt, bu, aP, do, dp, W, dq, dr, bv, I, ds, bw, X, u int32
	var dt, du, Y, dv, dw, Z, dx, dy, dz, aQ, dA, dB, bx, dC, dD, by int32
	var bz, bA, bB, aR, dE, dF, aa, dG, dH, aS, bC, dI, bD, ab, aT, dJ int32
	var bE, bF, bG, J, v, aU, bH, bI, dK, dL, bJ, w, x, dM, dN, ac int32
	var dO, dP, ad, dQ, dR, dS, aV, dT, dU, bK, dV, dW, bL, bM, bN, bO int32
	var aW, dX, dY, ae, dZ, d0, d1, d2, bP, K, aX, d3, bQ, af, bR, bS int32
	var bT, bU, bV, bW, k, l, n, d4, bX, ag, y, d5, d6, ah, d7, d8 int32
	var ai, d9, ea, eb, aY, ec, ed, ee, ef, eg, bY, bZ, b0, eh, ei, aj int32
	var ej, ek, b1, el, b2, ak, z, em, en, al, eo, ep, am, eq, er, es int32
	var aZ, et, eu, ev, ew, ex, b3, b4, b5, ey, ez, an, eA, eB, b6, eC int32
	var b7, ao, A, eD, eE, ap, eF, eG, aq, eH, eI, eJ, a0, eK, eL, eM int32
	var eN, eO, b8, b9, ca, eP, eQ, ar, eR, eS, cb, eT, cc, as, B, eU int32
	var eV, at, eW, eX, au, eY, eZ, e0, a1, e1, e2, e3, e4, e5, cd, ce int32
	var cf, e6, e7, av, e8, e9, cg, fa, ch, aw, C, fb, fc, ax, fd, fe int32
	var ay, ff, fg, fh, a2, fi, fj, fk, fl, fm, ci, cj, ck, fn, fo, az int32
	var fp, fq, cl, fr, cm, aA, D, fs, ft, aB, fu, fv, aC, fw, fx, fy int32
	var a3, fz, fA, fB, fC, fD, cn, co, cp, fE, fF, aD, fG, fH, cq, fI int32
	var cr, aE, E, fJ, fK, aF, fL, fM, aG, fN, fO, fP, a4, fQ, fR, fS int32
	var fT, fU, cs, ct, cu, fV, fW, aH, fX, fY, a5, fZ, f0, aI, f1, f2 int32
	var aJ, f3, f4, f5, a6, f6, f7, f8, f9, ga, cv, cw, cx, gb, gc, a7 int32
	var gd, ge, d, e, f, g, h, i, gf, gg, gh, gi, gj, gk, F, gl int32
	var gm, gn int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = c5, c6, dl, dm, dB, dC, dU, dV, ed, ef, eu, ew, eL, eN, e2, e4
	_, _, _, _, _, _, _, _ = fj, fl, fA, fC, fR, fT, f7, f9
	q = 0
	cy = m.G1
	if cy == 2 {
		goto c
	}
	j = l0
	a8 = q
	a9 = q
	aK = q
	o = q
	p = q
d:
	cJ = m.G1
	if cJ == 2 {
		goto e
	}
	c = q
f:
	cQ = m.G1
	if cQ == 0 {
		goto g
	}
	L = a8
	N = a9
h:
	cR = m.G1
	if cR == 0 {
		goto i
	}
	O = L
	aL = aK
j:
	cU = m.G1
	bf = 0
	if base.B2i32(cU == bf)|base.B2i32(c == bf) != 0 {
		goto k
	}
l:
	bg = O
	G = aL
m:
	cW = m.G1
	if cW == 0 {
		goto n
	}
	P = bg
	s = N
o:
	cX = m.G1
	if cX == 0 {
		goto p
	}
	Q = P
q:
	cZ = m.G1
	if cZ == 0 {
		goto r
	}
	R = Q
s:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(c == 1) != 0 {
		goto t
	}
	aM = R
u:
	c4 = m.G1
	if c4 == 0 {
		goto v
	}
	bl = aM
	bm = G
w:
	bn = bl
	aN = bm
x:
	c8 = m.G1
	if c8 == 0 {
		goto y
	}
	S = bn
z:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(c == 2) != 0 {
		goto A
	}
B:
	bo = S
	H = aN
C:
	dc = m.G1
	if dc == 0 {
		goto D
	}
	T = bo
	t = s
E:
	dd = m.G1
	if dd == 0 {
		goto F
	}
	U = T
G:
	df = m.G1
	if df == 0 {
		goto H
	}
	V = U
I:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(c == 3) != 0 {
		goto J
	}
	aO = V
K:
	dk = m.G1
	if dk == 0 {
		goto L
	}
	bs = aO
	bt = H
M:
	bu = bs
	aP = bt
N:
	do = m.G1
	if do == 0 {
		goto O
	}
	W = bu
P:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(c == 4) != 0 {
		goto Q
	}
R:
	bv = W
	I = aP
S:
	ds = m.G1
	if ds == 0 {
		goto T
	}
	X = bv
	u = t
U:
	dt = m.G1
	if dt == 0 {
		goto V
	}
	Y = X
W:
	dv = m.G1
	if dv == 0 {
		goto X
	}
	Z = Y
Y:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(c == 5) != 0 {
		goto Z
	}
	aQ = Z
aa:
	dA = m.G1
	if dA == 0 {
		goto ab
	}
	bz = aQ
	bA = I
ac:
	bB = bz
	aR = bA
ad:
	dE = m.G1
	if dE == 0 {
		goto ae
	}
	aa = bB
af:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(c == 6) != 0 {
		goto ag
	}
ah:
	aS = aa
	bC = aR
ai:
	dI = m.G1
	if dI == 0 {
		goto aj
	}
	ab = u
	aT = bC
ak:
	dJ = m.G1
	if dJ == 0 {
		goto al
	}
	bF = aS
	bG = ab
am:
	J = bF
	v = bG
	aU = aT
	bH = o
	bI = p
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = m.G1
	if dK == 0 {
		goto ao
	}
	w = bH
	x = bI
ap:
	dM = m.G1
	if dM == 0 {
		goto aq
	}
	ac = aU
ar:
	dO = m.G1
	if dO == 0 {
		goto as
	}
	ad = ac
at:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(c == 7) != 0 {
		goto au
	}
	aV = ad
av:
	dT = m.G1
	if dT == 0 {
		goto aw
	}
	bM = aV
	bN = x
ax:
	bO = bM
	aW = bN
ay:
	dX = m.G1
	if dX == 0 {
		goto az
	}
	ae = bO
aA:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(c == 8) != 0 {
		goto aB
	}
aC:
	d1 = m.G1
	if d1 == 0 {
		goto aD
	}
	bP = ae
aE:
	K = bP
	aX = aW
aF:
	d3 = m.G1
	if d3 == 0 {
		goto aG
	}
	bS = J
	bT = v
	bU = w
aH:
	bV = bS
	bW = bT
	k = K
	l = bU
	n = aX
aI:
	d4 = m.G1
	if d4 == 0 {
		goto aJ
	}
	ag = bV
	y = bW
aK:
	d5 = m.G1
	if d5 == 0 {
		goto aL
	}
	ah = ag
aM:
	d7 = m.G1
	if d7 == 0 {
		goto aN
	}
	ai = ah
aO:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(c == 9) != 0 {
		goto aP
	}
	aY = ai
aQ:
	ec = m.G1
	if ec == 0 {
		goto aR
	}
	bZ = aY
aS:
	b0 = bZ
aT:
	eh = m.G1
	if eh == 0 {
		goto aU
	}
	aj = b0
aV:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(c == 10) != 0 {
		goto aW
	}
aX:
	b1 = aj
aY:
	el = m.G1
	if el == 0 {
		goto aZ
	}
	ak = b1
	z = y
a0:
	em = m.G1
	if em == 0 {
		goto a1
	}
	al = ak
a2:
	eo = m.G1
	if eo == 0 {
		goto a3
	}
	am = al
a4:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(c == 11) != 0 {
		goto a5
	}
	aZ = am
a6:
	et = m.G1
	if et == 0 {
		goto a7
	}
	b4 = aZ
a8:
	b5 = b4
a9:
	ey = m.G1
	if ey == 0 {
		goto ba
	}
	an = b5
bb:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(c == 12) != 0 {
		goto bc
	}
bd:
	b6 = an
be:
	eC = m.G1
	if eC == 0 {
		goto bf
	}
	ao = b6
	A = z
bg:
	eD = m.G1
	if eD == 0 {
		goto bh
	}
	ap = ao
bi:
	eF = m.G1
	if eF == 0 {
		goto bj
	}
	aq = ap
bk:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(c == 13) != 0 {
		goto bl
	}
	a0 = aq
bm:
	eK = m.G1
	if eK == 0 {
		goto bn
	}
	b9 = a0
bo:
	ca = b9
bp:
	eP = m.G1
	if eP == 0 {
		goto bq
	}
	ar = ca
br:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(c == 14) != 0 {
		goto bs
	}
bt:
	cb = ar
bu:
	eT = m.G1
	if eT == 0 {
		goto bv
	}
	as = cb
	B = A
bw:
	eU = m.G1
	if eU == 0 {
		goto bx
	}
	at = as
by:
	eW = m.G1
	if eW == 0 {
		goto bz
	}
	au = at
bA:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(c == 15) != 0 {
		goto bB
	}
	a1 = au
bC:
	e1 = m.G1
	if e1 == 0 {
		goto bD
	}
	ce = a1
bE:
	cf = ce
bF:
	e6 = m.G1
	if e6 == 0 {
		goto bG
	}
	av = cf
bH:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(c == 16) != 0 {
		goto bI
	}
bJ:
	cg = av
bK:
	fa = m.G1
	if fa == 0 {
		goto bL
	}
	aw = cg
	C = B
bM:
	fb = m.G1
	if fb == 0 {
		goto bN
	}
	ax = aw
bO:
	fd = m.G1
	if fd == 0 {
		goto bP
	}
	ay = ax
bQ:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(c == 17) != 0 {
		goto bR
	}
	a2 = ay
bS:
	fi = m.G1
	if fi == 0 {
		goto bT
	}
	cj = a2
bU:
	ck = cj
bV:
	fn = m.G1
	if fn == 0 {
		goto bW
	}
	az = ck
bX:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(c == 18) != 0 {
		goto bY
	}
bZ:
	cl = az
b0:
	fr = m.G1
	if fr == 0 {
		goto b1
	}
	aA = cl
	D = C
b2:
	fs = m.G1
	if fs == 0 {
		goto b3
	}
	aB = aA
b4:
	fu = m.G1
	if fu == 0 {
		goto b5
	}
	aC = aB
b6:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(c == 19) != 0 {
		goto b7
	}
	a3 = aC
b8:
	fz = m.G1
	if fz == 0 {
		goto b9
	}
	co = a3
ca:
	cp = co
cb:
	fE = m.G1
	if fE == 0 {
		goto cc
	}
	aD = cp
cd:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(c == 20) != 0 {
		goto ce
	}
cf:
	cq = aD
cg:
	fI = m.G1
	if fI == 0 {
		goto ch
	}
	aE = cq
	E = D
ci:
	fJ = m.G1
	if fJ == 0 {
		goto cj
	}
	aF = aE
ck:
	fL = m.G1
	if fL == 0 {
		goto cl
	}
	aG = aF
cm:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(c == 21) != 0 {
		goto cn
	}
	a4 = aG
co:
	fQ = m.G1
	if fQ == 0 {
		goto cp
	}
	ct = a4
cq:
	cu = ct
cr:
	fV = m.G1
	if fV == 0 {
		goto cs
	}
	aH = cu
ct:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(c == 22) != 0 {
		goto cu
	}
cv:
	a5 = aH
cw:
	fZ = m.G1
	if fZ == 0 {
		goto cx
	}
	aI = E
cy:
	f1 = m.G1
	if f1 == 0 {
		goto cz
	}
	aJ = aI
cA:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(c == 23) != 0 {
		goto cB
	}
	a6 = aJ
cC:
	f6 = m.G1
	if f6 == 0 {
		goto cD
	}
	cw = a6
cE:
	cx = cw
cF:
	gb = m.G1
	if gb == 0 {
		goto cG
	}
	a7 = cx
cH:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(c == 24) != 0 {
		goto cI
	}
b:
	m.StepsLeft = b
	return
c:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 24
	cC = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(r)))
	cE = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(r)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(r)+4))
	j = cD
	a8 = cI
	a9 = cE
	aK = cF
	o = cG
	p = cH
	goto d
a:
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = i
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 4
	gk = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(F))) = j
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = h
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 24
	m.StepsLeft = b
	return
e:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	c = cP
	goto f
g:
	if j == 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)+76))
	L = base.B2i32(ba == 0)
	N = ba
	goto h
i:
	if L != 0 {
		bg = L
		G = aK
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j)+84))
	bc = 0
	bd = base.B2i32(bb == bc)
	if bd == bc {
		goto cJ
	}
	cS = *(*int32)(unsafe.Add(a, uint32(j)+80))
	be = cS + 8
cK:
	cT = *(*int32)(unsafe.Add(a, uint32(be)))
	O = cT
	aL = bd
	goto j
cJ:
	be = bb + 4
	goto cK
k:
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, N)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		d = O
		e = N
		f = aL
		g = o
		h = p
		i = 0
		goto a
	}
	goto l
n:
	bh = *(*int32)(unsafe.Add(a, uint32(j)+88))
	P = base.B2i32(bh == 0)
	s = bh
	goto o
p:
	if P != 0 {
		bo = P
		H = G
		goto C
	}
	cY = *(*int32)(unsafe.Add(a, _consts[9]))
	Q = base.B2i32(cY == 0)
	goto q
r:
	if Q != 0 {
		bn = Q
		aN = G
		goto x
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[10]))
	R = c0
	goto s
t:
	m.StepsLeft = b - 1
	c2 = m.T0[R].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	bi = 1
	c3 = m.G1
	if c3 == bi {
		d = R
		e = s
		f = G
		g = o
		h = p
		i = bi
		goto a
	}
	aM = c2
	goto u
v:
	c5 = 28479688
	bj = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = bj - aM
	c6 = 28479724
	c7 = *(*int32)(unsafe.Add(a, _consts[12]))
	bk = c7 - 1
	*(*int32)(unsafe.Add(a, _consts[12])) = bk
	bl = bk
	bm = bj
	goto w
y:
	c9 = *(*int32)(unsafe.Add(a, _consts[13]))
	S = c9
	goto z
A:
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		d = S
		e = s
		f = aN
		g = o
		h = p
		i = 2
		goto a
	}
	goto B
D:
	bp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	T = base.B2i32(bp == 0)
	t = bp
	goto E
F:
	if T != 0 {
		bv = T
		I = H
		goto S
	}
	de = *(*int32)(unsafe.Add(a, _consts[9]))
	U = base.B2i32(de == 0)
	goto G
H:
	if U != 0 {
		bu = U
		aP = H
		goto N
	}
	dg = *(*int32)(unsafe.Add(a, _consts[10]))
	V = dg
	goto I
J:
	m.StepsLeft = b - 1
	di = m.T0[V].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		d = V
		e = t
		f = H
		g = o
		h = p
		i = 3
		goto a
	}
	aO = di
	goto K
L:
	dl = 28479688
	bq = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = bq - aO
	dm = 28479724
	dn = *(*int32)(unsafe.Add(a, _consts[12]))
	br = dn - 1
	*(*int32)(unsafe.Add(a, _consts[12])) = br
	bs = br
	bt = bq
	goto M
O:
	dp = *(*int32)(unsafe.Add(a, _consts[13]))
	W = dp
	goto P
Q:
	m.StepsLeft = b - 1
	m.T0[W].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		d = W
		e = t
		f = aP
		g = o
		h = p
		i = 4
		goto a
	}
	goto R
T:
	bw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	X = base.B2i32(bw == 0)
	u = bw
	goto U
V:
	if X != 0 {
		aS = X
		bC = I
		goto ai
	}
	du = *(*int32)(unsafe.Add(a, _consts[9]))
	Y = base.B2i32(du == 0)
	goto W
X:
	if Y != 0 {
		bB = Y
		aR = I
		goto ad
	}
	dw = *(*int32)(unsafe.Add(a, _consts[10]))
	Z = dw
	goto Y
Z:
	m.StepsLeft = b - 1
	dy = m.T0[Z].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		d = Z
		e = u
		f = I
		g = o
		h = p
		i = 5
		goto a
	}
	aQ = dy
	goto aa
ab:
	dB = 28479688
	bx = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = bx - aQ
	dC = 28479724
	dD = *(*int32)(unsafe.Add(a, _consts[12]))
	by = dD - 1
	*(*int32)(unsafe.Add(a, _consts[12])) = by
	bz = by
	bA = bx
	goto ac
ae:
	dF = *(*int32)(unsafe.Add(a, _consts[13]))
	aa = dF
	goto af
ag:
	m.StepsLeft = b - 1
	m.T0[aa].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		d = aa
		e = u
		f = aR
		g = o
		h = p
		i = 6
		goto a
	}
	goto ah
aj:
	bD = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ab = base.B2i32(bD <= 0)
	aT = bD
	goto ak
al:
	if ab != 0 {
		bV = aS
		bW = ab
		k = aT
		l = o
		n = p
		goto aI
	}
	bE = 0
	bF = bE
	bG = bE
	goto am
ao:
	dL = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(dL+v)))
	w = bJ
	x = base.B2i32(bJ == 0)
	goto ap
aq:
	if x != 0 {
		K = aU
		aX = x
		goto aF
	}
	dN = *(*int32)(unsafe.Add(a, _consts[9]))
	ac = base.B2i32(dN == 0)
	goto ar
as:
	if ac != 0 {
		bO = ac
		aW = x
		goto ay
	}
	dP = *(*int32)(unsafe.Add(a, _consts[10]))
	ad = dP
	goto at
au:
	m.StepsLeft = b - 1
	dR = m.T0[ad].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		d = J
		e = v
		f = ad
		g = w
		h = x
		i = 7
		goto a
	}
	aV = dR
	goto av
aw:
	dU = 28479688
	bK = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = bK - aV
	dV = 28479724
	dW = *(*int32)(unsafe.Add(a, _consts[12]))
	bL = dW - 1
	*(*int32)(unsafe.Add(a, _consts[12])) = bL
	bM = bL
	bN = bK
	goto ax
az:
	dY = *(*int32)(unsafe.Add(a, _consts[13]))
	ae = dY
	goto aA
aB:
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		d = J
		e = v
		f = ae
		g = w
		h = aW
		i = 8
		goto a
	}
	goto aC
aD:
	d2 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bP = d2
	goto aE
aG:
	bQ = v + 4
	af = J + 1
	bR = base.B2i32(af < K)
	if af < K {
		J = af
		v = bQ
		aU = K
		bH = bR
		bI = aX
		goto an
	}
	bS = af
	bT = bQ
	bU = bR
	goto aH
aJ:
	bX = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ag = base.B2i32(bX == 0)
	y = bX
	goto aK
aL:
	if ag != 0 {
		b1 = ag
		goto aY
	}
	d6 = *(*int32)(unsafe.Add(a, _consts[9]))
	ah = base.B2i32(d6 == 0)
	goto aM
aN:
	if ah != 0 {
		b0 = ah
		goto aT
	}
	d8 = *(*int32)(unsafe.Add(a, _consts[10]))
	ai = d8
	goto aO
aP:
	m.StepsLeft = b - 1
	ea = m.T0[ai].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		d = ai
		e = y
		f = k
		g = l
		h = n
		i = 9
		goto a
	}
	aY = ea
	goto aQ
aR:
	ed = 28479688
	ee = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = ee - aY
	ef = 28479724
	eg = *(*int32)(unsafe.Add(a, _consts[12]))
	bY = eg - 1
	*(*int32)(unsafe.Add(a, _consts[12])) = bY
	bZ = bY
	goto aS
aU:
	ei = *(*int32)(unsafe.Add(a, _consts[13]))
	aj = ei
	goto aV
aW:
	m.StepsLeft = b - 1
	m.T0[aj].(func(*base.Module, int32))(m, y)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		d = aj
		e = y
		f = k
		g = l
		h = n
		i = 10
		goto a
	}
	goto aX
aZ:
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+32))
	ak = base.B2i32(b2 == 0)
	z = b2
	goto a0
a1:
	if ak != 0 {
		b6 = ak
		goto be
	}
	en = *(*int32)(unsafe.Add(a, _consts[9]))
	al = base.B2i32(en == 0)
	goto a2
a3:
	if al != 0 {
		b5 = al
		goto a9
	}
	ep = *(*int32)(unsafe.Add(a, _consts[10]))
	am = ep
	goto a4
a5:
	m.StepsLeft = b - 1
	er = m.T0[am].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		d = am
		e = z
		f = k
		g = l
		h = n
		i = 11
		goto a
	}
	aZ = er
	goto a6
a7:
	eu = 28479688
	ev = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = ev - aZ
	ew = 28479724
	ex = *(*int32)(unsafe.Add(a, _consts[12]))
	b3 = ex - 1
	*(*int32)(unsafe.Add(a, _consts[12])) = b3
	b4 = b3
	goto a8
ba:
	ez = *(*int32)(unsafe.Add(a, _consts[13]))
	an = ez
	goto bb
bc:
	m.StepsLeft = b - 1
	m.T0[an].(func(*base.Module, int32))(m, z)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		d = an
		e = z
		f = k
		g = l
		h = n
		i = 12
		goto a
	}
	goto bd
bf:
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+144))
	ao = base.B2i32(b7 == 0)
	A = b7
	goto bg
bh:
	if ao != 0 {
		cb = ao
		goto bu
	}
	eE = *(*int32)(unsafe.Add(a, _consts[9]))
	ap = base.B2i32(eE == 0)
	goto bi
bj:
	if ap != 0 {
		ca = ap
		goto bp
	}
	eG = *(*int32)(unsafe.Add(a, _consts[10]))
	aq = eG
	goto bk
bl:
	m.StepsLeft = b - 1
	eI = m.T0[aq].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		d = aq
		e = A
		f = k
		g = l
		h = n
		i = 13
		goto a
	}
	a0 = eI
	goto bm
bn:
	eL = 28479688
	eM = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = eM - a0
	eN = 28479724
	eO = *(*int32)(unsafe.Add(a, _consts[12]))
	b8 = eO - 1
	*(*int32)(unsafe.Add(a, _consts[12])) = b8
	b9 = b8
	goto bo
bq:
	eQ = *(*int32)(unsafe.Add(a, _consts[13]))
	ar = eQ
	goto br
bs:
	m.StepsLeft = b - 1
	m.T0[ar].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		d = ar
		e = A
		f = k
		g = l
		h = n
		i = 14
		goto a
	}
	goto bt
bv:
	cc = *(*int32)(unsafe.Add(a, uint32(j)+148))
	as = base.B2i32(cc == 0)
	B = cc
	goto bw
bx:
	if as != 0 {
		cg = as
		goto bK
	}
	eV = *(*int32)(unsafe.Add(a, _consts[9]))
	at = base.B2i32(eV == 0)
	goto by
bz:
	if at != 0 {
		cf = at
		goto bF
	}
	eX = *(*int32)(unsafe.Add(a, _consts[10]))
	au = eX
	goto bA
bB:
	m.StepsLeft = b - 1
	eZ = m.T0[au].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		d = au
		e = B
		f = k
		g = l
		h = n
		i = 15
		goto a
	}
	a1 = eZ
	goto bC
bD:
	e2 = 28479688
	e3 = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = e3 - a1
	e4 = 28479724
	e5 = *(*int32)(unsafe.Add(a, _consts[12]))
	cd = e5 - 1
	*(*int32)(unsafe.Add(a, _consts[12])) = cd
	ce = cd
	goto bE
bG:
	e7 = *(*int32)(unsafe.Add(a, _consts[13]))
	av = e7
	goto bH
bI:
	m.StepsLeft = b - 1
	m.T0[av].(func(*base.Module, int32))(m, B)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		d = av
		e = B
		f = k
		g = l
		h = n
		i = 16
		goto a
	}
	goto bJ
bL:
	ch = *(*int32)(unsafe.Add(a, uint32(j)+48))
	aw = base.B2i32(ch == 0)
	C = ch
	goto bM
bN:
	if aw != 0 {
		cl = aw
		goto b0
	}
	fc = *(*int32)(unsafe.Add(a, _consts[9]))
	ax = base.B2i32(fc == 0)
	goto bO
bP:
	if ax != 0 {
		ck = ax
		goto bV
	}
	fe = *(*int32)(unsafe.Add(a, _consts[10]))
	ay = fe
	goto bQ
bR:
	m.StepsLeft = b - 1
	fg = m.T0[ay].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		d = ay
		e = C
		f = k
		g = l
		h = n
		i = 17
		goto a
	}
	a2 = fg
	goto bS
bT:
	fj = 28479688
	fk = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = fk - a2
	fl = 28479724
	fm = *(*int32)(unsafe.Add(a, _consts[12]))
	ci = fm - 1
	*(*int32)(unsafe.Add(a, _consts[12])) = ci
	cj = ci
	goto bU
bW:
	fo = *(*int32)(unsafe.Add(a, _consts[13]))
	az = fo
	goto bX
bY:
	m.StepsLeft = b - 1
	m.T0[az].(func(*base.Module, int32))(m, C)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		d = az
		e = C
		f = k
		g = l
		h = n
		i = 18
		goto a
	}
	goto bZ
b1:
	cm = *(*int32)(unsafe.Add(a, uint32(j)+52))
	aA = base.B2i32(cm == 0)
	D = cm
	goto b2
b3:
	if aA != 0 {
		cq = aA
		goto cg
	}
	ft = *(*int32)(unsafe.Add(a, _consts[9]))
	aB = base.B2i32(ft == 0)
	goto b4
b5:
	if aB != 0 {
		cp = aB
		goto cb
	}
	fv = *(*int32)(unsafe.Add(a, _consts[10]))
	aC = fv
	goto b6
b7:
	m.StepsLeft = b - 1
	fx = m.T0[aC].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		d = aC
		e = D
		f = k
		g = l
		h = n
		i = 19
		goto a
	}
	a3 = fx
	goto b8
b9:
	fA = 28479688
	fB = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = fB - a3
	fC = 28479724
	fD = *(*int32)(unsafe.Add(a, _consts[12]))
	cn = fD - 1
	*(*int32)(unsafe.Add(a, _consts[12])) = cn
	co = cn
	goto ca
cc:
	fF = *(*int32)(unsafe.Add(a, _consts[13]))
	aD = fF
	goto cd
ce:
	m.StepsLeft = b - 1
	m.T0[aD].(func(*base.Module, int32))(m, D)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		d = aD
		e = D
		f = k
		g = l
		h = n
		i = 20
		goto a
	}
	goto cf
ch:
	cr = *(*int32)(unsafe.Add(a, uint32(j)+72))
	aE = base.B2i32(cr == 0)
	E = cr
	goto ci
cj:
	if aE != 0 {
		a5 = aE
		goto cw
	}
	fK = *(*int32)(unsafe.Add(a, _consts[9]))
	aF = base.B2i32(fK == 0)
	goto ck
cl:
	if aF != 0 {
		cu = aF
		goto cr
	}
	fM = *(*int32)(unsafe.Add(a, _consts[10]))
	aG = fM
	goto cm
cn:
	m.StepsLeft = b - 1
	fO = m.T0[aG].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		d = aG
		e = E
		f = k
		g = l
		h = n
		i = 21
		goto a
	}
	a4 = fO
	goto co
cp:
	fR = 28479688
	fS = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = fS - a4
	fT = 28479724
	fU = *(*int32)(unsafe.Add(a, _consts[12]))
	cs = fU - 1
	*(*int32)(unsafe.Add(a, _consts[12])) = cs
	ct = cs
	goto cq
cs:
	fW = *(*int32)(unsafe.Add(a, _consts[13]))
	aH = fW
	goto ct
cu:
	m.StepsLeft = b - 1
	m.T0[aH].(func(*base.Module, int32))(m, E)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		d = aH
		e = E
		f = k
		g = l
		h = n
		i = 22
		goto a
	}
	goto cv
cx:
	f0 = *(*int32)(unsafe.Add(a, _consts[9]))
	aI = base.B2i32(f0 == 0)
	goto cy
cz:
	if aI != 0 {
		cx = aI
		goto cF
	}
	f2 = *(*int32)(unsafe.Add(a, _consts[10]))
	aJ = f2
	goto cA
cB:
	m.StepsLeft = b - 1
	f4 = m.T0[aJ].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		d = a5
		e = aJ
		f = k
		g = l
		h = n
		i = 23
		goto a
	}
	a6 = f4
	goto cC
cD:
	f7 = 28479688
	f8 = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = f8 - a6
	f9 = 28479724
	ga = *(*int32)(unsafe.Add(a, _consts[12]))
	cv = ga - 1
	*(*int32)(unsafe.Add(a, _consts[12])) = cv
	cw = cv
	goto cE
cG:
	gc = *(*int32)(unsafe.Add(a, _consts[13]))
	a7 = gc
	goto cH
cI:
	m.StepsLeft = b - 1
	m.T0[a7].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		d = a5
		e = a7
		f = k
		g = l
		h = n
		i = 24
		goto a
	}
	goto b
	goto b
}
func Fn3611(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cR, cS, cT, cU, cV, A, cW, cX, cY, cZ, c0, c1, c2, c, bw int32
	var bx, O, y, by, s, c3, c4, c5, c6, c7, c8, c9, d, da, db, bz int32
	var U, E, V, dc, dd, W, de, df, X, dg, bA, dh, di, aV, dj, dk int32
	var bB, dl, dm, bC, bD, bE, bF, aW, dn, do, Y, dp, bG, dq, bH, P int32
	var dr, bI, Z, F, ds, dt, aa, du, dv, ab, dw, dx, dy, aX, dz, dA int32
	var bJ, dB, dC, bK, bL, bM, bN, aY, dD, dE, ac, dF, dG, bO, aZ, dH int32
	var bP, ad, n, dI, dJ, dK, dL, bQ, bR, dM, G, ae, dN, dO, Q, t int32
	var dP, bS, dQ, dR, dS, H, dT, dU, dV, I, dW, bT, dX, dY, dZ, bU int32
	var bV, a0, d0, a1, d1, d2, d3, d4, d5, bW, d6, d7, o, af, d8, d9 int32
	var ea, eb, ec, ed, ee, bX, ef, eg, ag, bY, eh, ei, bZ, ah, ej, b0 int32
	var ek, a2, a3, a4, el, b1, em, en, b2, eo, ep, eq, er, es, et, eu int32
	var ev, b3, ew, ex, ey, a5, ez, b4, a6, a7, eA, a8, a9, ba, bb, eB int32
	var eC, eD, b5, bc, B, p, l, eE, b6, ai, u, eF, eG, aj, eH, eI int32
	var eJ, b7, eK, eL, ak, eM, eN, al, eO, eP, eQ, bd, eR, eS, b8, eT int32
	var eU, b9, ca, cb, cc, be, eV, eW, am, eX, eY, cd, R, eZ, e0, an int32
	var e1, S, e2, e3, ao, q, e4, e5, e6, ce, J, ap, e7, e8, aq, e9 int32
	var fa, ar, fb, fc, fd, bf, fe, ff, fg, fh, fi, cf, cg, ch, bg, fj int32
	var fk, as, fl, fm, at, au, fn, fo, av, fp, fq, aw, fr, fs, ft, bh int32
	var fu, fv, ci, fw, fx, cj, ck, cl, cm, bi, fy, fz, ax, fA, fB, bj int32
	var bk, ay, az, fC, cn, aA, bl, fD, co, cp, r, cq, cr, fE, cs, fF int32
	var v, aB, K, fG, fH, aC, fI, fJ, ct, fK, fL, aD, fM, fN, aE, fO int32
	var fP, fQ, bm, fR, fS, fT, fU, fV, cu, cv, cw, aF, fW, fX, T, fY int32
	var fZ, f0, cx, cy, bn, w, x, f1, f2, aG, f3, f4, f5, cz, f6, cA int32
	var aH, C, f7, f8, aI, f9, ga, aJ, gb, gc, gd, bo, ge, gf, gg, gh int32
	var gi, cB, cC, cD, gj, gk, aK, gl, gm, cE, gn, gp, aL, gq, cF, aM int32
	var L, gr, gs, aN, gt, gu, aO, gv, gw, gx, bp, gy, gz, gA, gB, gC int32
	var cG, cH, cI, gD, gE, aP, gF, gG, cJ, gH, aQ, gI, gJ, aR, N, gK int32
	var gL, aS, gM, gN, gO, bq, gP, gQ, gR, gS, gT, cK, cL, cM, gU, gV int32
	var aT, gW, gX, br, bs, gY, cN, cO, bt, bu, aU, bv, gZ, g0, g1, g2 int32
	var g3, cP, e, f, g, h, i, j, k, g4, g5, g6, g7, g8, g9, D int32
	var ha, hb, hc int32
	var hd, cQ int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dk, dl, dA, dB, eS, eT, ff, fh, fv, fw, fS, fU, gf, gh, gz, gB
	_, _, _ = gQ, gS, g1
	z = 0
	cR = m.G1
	if cR == 2 {
		goto h
	}
	c = l0
	bw = z
	bx = z
	O = z
	y = z
	by = z
	s = z
i:
	c3 = m.G1
	if c3 == 2 {
		goto j
	}
	d = z
k:
	da = m.G1
	if da == 0 {
		goto l
	}
	U = bw
	E = bx
	V = by
m:
	dc = m.G1
	if dc == 0 {
		goto n
	}
	W = U
o:
	de = m.G1
	if de == 0 {
		goto p
	}
	X = W
q:
	dg = m.G1
	bA = 0
	if base.B2i32(dg == bA)|base.B2i32(d == bA) != 0 {
		goto r
	}
	aV = X
s:
	dj = m.G1
	if dj == 0 {
		goto t
	}
	bD = aV
	bE = O
u:
	bF = bD
	aW = bE
v:
	dn = m.G1
	if dn == 0 {
		goto w
	}
	Y = bF
x:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(d == 1) != 0 {
		goto y
	}
z:
	bH = Y
	P = aW
A:
	dr = m.G1
	if dr == 0 {
		goto B
	}
	Z = bH
	F = E
C:
	ds = m.G1
	if ds == 0 {
		goto D
	}
	aa = Z
E:
	du = m.G1
	if du == 0 {
		goto F
	}
	ab = aa
G:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(d == 2) != 0 {
		goto H
	}
	aX = ab
I:
	dz = m.G1
	if dz == 0 {
		goto J
	}
	bL = aX
	bM = P
K:
	bN = bL
	aY = bM
L:
	dD = m.G1
	if dD == 0 {
		goto M
	}
	ac = bN
N:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(d == 3) != 0 {
		goto O
	}
P:
	bO = ac
	aZ = aY
Q:
	dH = m.G1
	if dH == 0 {
		goto R
	}
	ad = bO
	n = F
S:
	dI = m.G1
	if dI == 0 {
		goto T
	}
	G = ad
	ae = aZ
U:
	dN = m.G1
	if dN == 0 {
		goto V
	}
	Q = ae
	t = y
W:
	dP = m.G1
	if Q != 0 {
		goto X
	}
	bS = 1
Y:
	if bS != 0 {
		goto Z
	}
aa:
	dS = m.G1
	if dS != 0 {
		goto ab
	}
	H = G + 32
ac:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(d == 5) != 0 {
		goto ad
	}
	I = G
ae:
	dW = m.G1
	if dW == 0 {
		goto af
	}
ag:
	dZ = m.G1
	if dZ|I == 0 {
		goto ah
	}
	a0 = Q
ai:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(d == 6) != 0 {
		goto aj
	}
	b4 = I
ak:
	a6 = b4
	a7 = a0
al:
	eA = m.G1
	if eA == 0 {
		goto am
	}
	a8 = a6
	a9 = a7
	ba = t
	bb = H
an:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(d == 7) != 0 {
		goto ao
	}
	b5 = a8
ap:
	bc = b5
	B = a9
	p = ba
	l = bb
c:
	eE = m.G1
	if eE == 0 {
		goto aq
	}
	ai = bc
	u = n
ar:
	eF = m.G1
	if eF == 0 {
		goto as
	}
	aj = ai
at:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(d == 8) != 0 {
		goto au
	}
	b7 = aj
av:
	eK = m.G1
	if eK == 0 {
		goto aw
	}
	ak = b7
ax:
	eM = m.G1
	if eM == 0 {
		goto ay
	}
	al = ak
az:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(d == 9) != 0 {
		goto aA
	}
	bd = al
aB:
	eR = m.G1
	if eR == 0 {
		goto aC
	}
	ca = bd
	cb = B
aD:
	cc = ca
	be = cb
aE:
	eV = m.G1
	if eV == 0 {
		goto aF
	}
	am = cc
aG:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(d == 10) != 0 {
		goto aH
	}
aI:
	cd = am
	R = be
aJ:
	eZ = m.G1
	if eZ == 0 {
		goto aK
	}
	an = cd
aL:
	e1 = m.G1
	if e1 == 0 {
		goto aM
	}
	ao = an
	q = u
aN:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(d == 11) != 0 {
		goto aO
	}
aP:
	e6 = m.G1
	if e6 == 0 {
		goto aQ
	}
	J = ao
	ap = R
aR:
	e7 = m.G1
	if e7 == 0 {
		goto aS
	}
	aq = ap
aT:
	e9 = m.G1
	if e9 == 0 {
		goto aU
	}
	ar = aq
aV:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(d == 12) != 0 {
		goto aW
	}
	bf = p
aX:
	fe = m.G1
	if fe == 0 {
		goto aY
	}
	cg = ar
aZ:
	ch = cg
	bg = bf
a0:
	fj = m.G1
	if fj == 0 {
		goto a1
	}
	as = ch
a2:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(d == 13) != 0 {
		goto a3
	}
a4:
	at = as
	au = bg
a5:
	fn = m.G1
	if fn == 0 {
		goto a6
	}
	av = J
a7:
	fp = m.G1
	if fp == 0 {
		goto a8
	}
	aw = av
a9:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(d == 14) != 0 {
		goto ba
	}
	bh = aw
bb:
	fu = m.G1
	if fu == 0 {
		goto bc
	}
	ck = bh
	cl = at
bd:
	cm = ck
	bi = cl
be:
	fy = m.G1
	if fy == 0 {
		goto bf
	}
	ax = cm
bg:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(d == 15) != 0 {
		goto bh
	}
bi:
	bj = ax
	bk = q
	ay = bi
	az = au
d:
	fC = m.G1
	if fC == 0 {
		goto bj
	}
	aA = bj
	bl = bk
bk:
	fD = m.G1
	if aA != 0 {
		goto bl
	}
	co = 1
bm:
	if co != 0 {
		goto bn
	}
	cy = aA
	bn = bl
	w = ay
	x = az
bo:
	f1 = m.G1
	if f1 == 0 {
		goto bp
	}
	aG = cy
bq:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(d == 19) != 0 {
		goto br
	}
	cz = aG
bs:
	f6 = m.G1
	if f6 == 0 {
		goto bt
	}
	aH = cz
	C = bn
bu:
	f7 = m.G1
	if f7 == 0 {
		goto bv
	}
	aI = aH
bw:
	f9 = m.G1
	if f9 == 0 {
		goto bx
	}
	aJ = aI
by:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(d == 20) != 0 {
		goto bz
	}
	bo = aJ
bA:
	ge = m.G1
	if ge == 0 {
		goto bB
	}
	cC = bo
bC:
	cD = cC
bD:
	gj = m.G1
	if gj == 0 {
		goto bE
	}
	aK = cD
bF:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(d == 21) != 0 {
		goto bG
	}
bH:
	cE = aK
bI:
	gn = m.G1
	if gn == 0 {
		goto bJ
	}
	aL = cE
bK:
	gq = m.G1
	if gq == 0 {
		goto bL
	}
	aM = aL
	L = C
bM:
	gr = m.G1
	if gr == 0 {
		goto bN
	}
	aN = aM
bO:
	gt = m.G1
	if gt == 0 {
		goto bP
	}
	aO = aN
bQ:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(d == 22) != 0 {
		goto bR
	}
	bp = aO
bS:
	gy = m.G1
	if gy == 0 {
		goto bT
	}
	cH = bp
bU:
	cI = cH
bV:
	gD = m.G1
	if gD == 0 {
		goto bW
	}
	aP = cI
bX:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(d == 23) != 0 {
		goto bY
	}
bZ:
	cJ = aP
b0:
	gH = m.G1
	if gH == 0 {
		goto b1
	}
	aR = cJ
	N = L
b2:
	gK = m.G1
	if gK == 0 {
		goto b3
	}
	aS = aR
b4:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(d == 24) != 0 {
		goto b5
	}
	bq = aS
b6:
	gP = m.G1
	if gP == 0 {
		goto b7
	}
	cL = bq
b8:
	cM = cL
b9:
	gU = m.G1
	if gU == 0 {
		goto ca
	}
	aT = cM
cb:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(d == 25) != 0 {
		goto cc
	}
cd:
	br = aT
	bs = N
e:
	gY = m.G1
	if gY == 0 {
		goto ce
	}
	bt = c
	bu = br
	aU = bs
	bv = x
cf:
	gZ = m.G1
	if gZ == 0 {
		goto cg
	}
ch:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(d == 26) != 0 {
		goto ci
	}
f:
	g3 = m.G1
	if g3 == 0 {
		goto cj
	}
ck:
	m.StepsLeft = b
	return
h:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 28
	cV = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(A)))
	cX = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(A)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	c1 = *(*int32)(unsafe.Add(a, uint32(A)+24))
	c2 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c = cW
	bw = c2
	bx = cX
	O = cY
	y = cZ
	by = c0
	s = c1
	goto i
a:
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = k
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 4
	g9 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(D))) = e
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = j
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 28
	m.StepsLeft = b
	return
j:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	d = c9
	goto k
l:
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+104))
	U = base.B2i32(bz == 0)
	E = bz
	V = db
	goto m
n:
	if U != 0 {
		bH = U
		P = O
		goto A
	}
	dd = *(*int32)(unsafe.Add(a, _consts[9]))
	W = base.B2i32(dd == 0)
	goto o
p:
	if W != 0 {
		bF = W
		aW = O
		goto v
	}
	df = *(*int32)(unsafe.Add(a, _consts[10]))
	X = df
	goto q
r:
	m.StepsLeft = b - 1
	dh = m.T0[X].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		e = c
		f = X
		g = E
		h = O
		i = y
		j = s
		k = 0
		goto a
	}
	aV = dh
	goto s
t:
	dk = 28479688
	bB = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = bB - aV
	dl = 28479724
	dm = *(*int32)(unsafe.Add(a, _consts[12]))
	bC = dm - 1
	*(*int32)(unsafe.Add(a, _consts[12])) = bC
	bD = bC
	bE = bB
	goto u
w:
	do = *(*int32)(unsafe.Add(a, _consts[13]))
	Y = do
	goto x
y:
	m.StepsLeft = b - 1
	m.T0[Y].(func(*base.Module, int32))(m, E)
	a = m.M
	b = m.StepsLeft
	bG = 1
	dq = m.G1
	if dq == bG {
		e = c
		f = Y
		g = E
		h = aW
		i = y
		j = s
		k = bG
		goto a
	}
	goto z
B:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+116))
	Z = base.B2i32(bI == 0)
	F = bI
	goto C
D:
	if Z != 0 {
		bO = Z
		aZ = P
		goto Q
	}
	dt = *(*int32)(unsafe.Add(a, _consts[9]))
	aa = base.B2i32(dt == 0)
	goto E
F:
	if aa != 0 {
		bN = aa
		aY = P
		goto L
	}
	dv = *(*int32)(unsafe.Add(a, _consts[10]))
	ab = dv
	goto G
H:
	m.StepsLeft = b - 1
	dx = m.T0[ab].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		e = c
		f = ab
		g = F
		h = P
		i = y
		j = s
		k = 2
		goto a
	}
	aX = dx
	goto I
J:
	dA = 28479688
	bJ = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = bJ - aX
	dB = 28479724
	dC = *(*int32)(unsafe.Add(a, _consts[12]))
	bK = dC - 1
	*(*int32)(unsafe.Add(a, _consts[12])) = bK
	bL = bK
	bM = bJ
	goto K
M:
	dE = *(*int32)(unsafe.Add(a, _consts[13]))
	ac = dE
	goto N
O:
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32))(m, F)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		e = c
		f = ac
		g = F
		h = aY
		i = y
		j = s
		k = 3
		goto a
	}
	goto P
R:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ad = base.B2i32(bP == 0)
	n = bP
	goto S
T:
	if ad != 0 {
		bc = ad
		B = aZ
		p = y
		l = s
		goto c
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(V)+20))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if dK == 5 {
		goto cl
	}
	bQ = 2
cm:
	bR = dJ + bQ<<2
	dM = *(*int32)(unsafe.Add(a, uint32(bR)+32))
	G = bR
	ae = dM
	goto U
cl:
	dL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bQ = base.B2i32(dL != 0)
	goto cm
V:
	if ae != 0 {
		a8 = G
		a9 = ae
		ba = y
		bb = s
		goto an
	}
	dO = *(*int32)(unsafe.Add(a, uint32(n)))
	hd = *(*int64)(unsafe.Add(a, uint32(n)+136))
	Q = base.B2i32(hd <= 0)
	t = dO
	goto W
X:
	bS = dP
	goto Y
Z:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(d == 4) != 0 {
		goto cn
	}
co:
	goto aa
cn:
	m.StepsLeft = b - 1
	Fn2251(m, t, n)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		e = c
		f = G
		g = n
		h = Q
		i = t
		j = s
		k = 4
		goto a
	}
	goto co
ab:
	H = s
	goto ac
ad:
	m.StepsLeft = b - 1
	dU = Fn2252(m, n)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		e = c
		f = G
		g = n
		h = Q
		i = t
		j = H
		k = 5
		goto a
	}
	I = dU
	goto ae
af:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = bT
	dX = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+151)) = uint8(dX)
	cQ = 0
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = cQ
	dY = 65282
	*(*uint16)(unsafe.Add(a, uint32(n)+148)) = uint16(dY)
	*(*int64)(unsafe.Add(a, uint32(n)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(n)+64)) = cQ
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = bT
	goto ag
ah:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(t)+83)))
	bV = base.B2i32(bU == 0)
	if bU == 0 {
		a6 = I
		a7 = bV
		goto al
	}
	a0 = bV
	goto ai
aj:
	a1 = 0
	d1 = m.G1
	if d1 == 2 {
		goto cp
	}
	o = t
	af = I
cq:
	d8 = m.G1
	if d8 == 2 {
		goto cr
	}
	bX = a1
cs:
	ef = m.G1
	if ef == 0 {
		goto ct
	}
	ag = a1
	bY = a1
cu:
	eh = m.G1
	if eh == 0 {
		goto cv
	}
	a4 = af
cw:
	el = m.G1
	b1 = 0
	if base.B2i32(el == b1)|base.B2i32(bX == b1) != 0 {
		goto cx
	}
cy:
	en = m.G1
	if en == 0 {
		goto cz
	}
	b2 = a4
cA:
	eo = m.G1
	if eo == 0 {
		goto cB
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ez = m.G1
	if ez == 1 {
		e = c
		f = I
		g = n
		h = a0
		i = t
		j = H
		k = 6
		goto a
	}
	b4 = a5
	goto ak
cp:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 8
	d5 = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(bW)))
	d7 = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	o = d6
	af = d7
	goto cq
cC:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = 0
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = o
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = a4
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 8
	a5 = 0
	goto b
cr:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	bX = ee
	goto cs
ct:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(o)+83)))
	ag = eg
	bY = base.B2i32(af == 3082)
	goto cu
cv:
	if bY|ag&255 == 0 {
		b2 = af
		goto cA
	}
	ei = base.B2i32(ag&255 == 0)
	if ag&255 == 0 {
		a3 = ei
		goto g
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(o)+220))
	if bZ != 0 {
		a3 = bZ
		goto g
	}
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(o)+320)) = ah
	*(*uint8)(unsafe.Add(a, uint32(o)+83)) = uint8(ah)
	ej = *(*int32)(unsafe.Add(a, uint32(o)+328))
	b0 = ej - 1
	*(*int32)(unsafe.Add(a, uint32(o)+328)) = b0
	if b0 == ah {
		goto cD
	}
	a2 = ah
cE:
	*(*uint16)(unsafe.Add(a, uint32(o)+332)) = uint16(a2)
	a3 = a2
g:
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = 7
	a4 = a3
	goto cw
cD:
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(o)+334)))
	a2 = ek
	goto cE
cx:
	m.StepsLeft = b - 1
	Fn2262(m, o, 7)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		goto cC
	}
	goto cy
cz:
	a5 = 7
	goto b
cB:
	ep = *(*int32)(unsafe.Add(a, uint32(o)+72))
	a5 = b2 & ep
	goto b
am:
	*(*int32)(unsafe.Add(a, uint32(H))) = n
	bc = a6
	B = a7
	p = t
	l = H
	goto c
ao:
	m.StepsLeft = b - 1
	eC = Fn2248(m, n)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		e = c
		f = a8
		g = n
		h = a9
		i = ba
		j = bb
		k = 7
		goto a
	}
	b5 = eC
	goto ap
aq:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ai = base.B2i32(b6 == 0)
	u = b6
	goto ar
as:
	if ai != 0 {
		cd = ai
		R = B
		goto aJ
	}
	eG = *(*int32)(unsafe.Add(a, uint32(u)))
	aj = eG
	goto at
au:
	m.StepsLeft = b - 1
	eI = Fn2248(m, aj)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		e = c
		f = aj
		g = u
		h = B
		i = p
		j = l
		k = 8
		goto a
	}
	b7 = eI
	goto av
aw:
	eL = *(*int32)(unsafe.Add(a, _consts[9]))
	ak = base.B2i32(eL == 0)
	goto ax
ay:
	if ak != 0 {
		cc = ak
		be = B
		goto aE
	}
	eN = *(*int32)(unsafe.Add(a, _consts[10]))
	al = eN
	goto az
aA:
	m.StepsLeft = b - 1
	eP = m.T0[al].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		e = c
		f = al
		g = u
		h = B
		i = p
		j = l
		k = 9
		goto a
	}
	bd = eP
	goto aB
aC:
	eS = 28479688
	b8 = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = b8 - bd
	eT = 28479724
	eU = *(*int32)(unsafe.Add(a, _consts[12]))
	b9 = eU - 1
	*(*int32)(unsafe.Add(a, _consts[12])) = b9
	ca = b9
	cb = b8
	goto aD
aF:
	eW = *(*int32)(unsafe.Add(a, _consts[13]))
	am = eW
	goto aG
aH:
	m.StepsLeft = b - 1
	m.T0[am].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		e = c
		f = am
		g = u
		h = be
		i = p
		j = l
		k = 10
		goto a
	}
	goto aI
aK:
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	an = base.B2i32(e0 == 2)
	goto aL
aM:
	if an != 0 {
		bj = an
		bk = u
		ay = R
		az = p
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+52))
	e2 = base.B2i32(S == 0)
	if S == 0 {
		bj = e2
		bk = S
		ay = R
		az = p
		goto d
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ao = e3
	q = S
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn3624(m, ao)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		e = c
		f = ao
		g = q
		h = R
		i = p
		j = l
		k = 11
		goto a
	}
	goto aP
aQ:
	ce = *(*int32)(unsafe.Add(a, uint32(q)+20))
	J = ce
	ap = base.B2i32(ce == 0)
	goto aR
aS:
	if ap != 0 {
		at = ap
		au = p
		goto a5
	}
	e8 = *(*int32)(unsafe.Add(a, _consts[9]))
	aq = base.B2i32(e8 == 0)
	goto aT
aU:
	if aq != 0 {
		ch = aq
		bg = p
		goto a0
	}
	fa = *(*int32)(unsafe.Add(a, _consts[10]))
	ar = fa
	goto aV
aW:
	m.StepsLeft = b - 1
	fc = m.T0[ar].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		e = c
		f = J
		g = q
		h = ar
		i = p
		j = l
		k = 12
		goto a
	}
	bf = fc
	goto aX
aY:
	ff = 28479688
	fg = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = fg - bf
	fh = 28479724
	fi = *(*int32)(unsafe.Add(a, _consts[12]))
	cf = fi - 1
	*(*int32)(unsafe.Add(a, _consts[12])) = cf
	cg = cf
	goto aZ
a1:
	fk = *(*int32)(unsafe.Add(a, _consts[13]))
	as = fk
	goto a2
a3:
	m.StepsLeft = b - 1
	m.T0[as].(func(*base.Module, int32))(m, J)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		e = c
		f = J
		g = q
		h = as
		i = bg
		j = l
		k = 13
		goto a
	}
	goto a4
a6:
	fo = *(*int32)(unsafe.Add(a, _consts[9]))
	av = base.B2i32(fo == 0)
	goto a7
a8:
	if av != 0 {
		cm = av
		bi = at
		goto be
	}
	fq = *(*int32)(unsafe.Add(a, _consts[10]))
	aw = fq
	goto a9
ba:
	m.StepsLeft = b - 1
	fs = m.T0[aw].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		e = c
		f = aw
		g = q
		h = at
		i = au
		j = l
		k = 14
		goto a
	}
	bh = fs
	goto bb
bc:
	fv = 28479688
	ci = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = ci - bh
	fw = 28479724
	fx = *(*int32)(unsafe.Add(a, _consts[12]))
	cj = fx - 1
	*(*int32)(unsafe.Add(a, _consts[12])) = cj
	ck = cj
	cl = ci
	goto bd
bf:
	fz = *(*int32)(unsafe.Add(a, _consts[13]))
	ax = fz
	goto bg
bh:
	m.StepsLeft = b - 1
	m.T0[ax].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		e = c
		f = ax
		g = q
		h = bi
		i = au
		j = l
		k = 15
		goto a
	}
	goto bi
bj:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+100))
	aA = base.B2i32(cn == 0)
	bl = cn
	goto bk
bl:
	co = fD
	goto bm
bn:
	cp = aA
	r = bl
	cq = ay
	cr = az
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = m.G1
	if fE == 0 {
		goto cG
	}
	v = cp
	aB = cq
	K = cr
cH:
	fG = m.G1
	if fG == 0 {
		goto cI
	}
	aC = aB
cJ:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(d == 16) != 0 {
		goto cK
	}
cL:
	ct = aC
cM:
	fK = m.G1
	if fK == 0 {
		goto cN
	}
	aD = ct
cO:
	fM = m.G1
	if fM == 0 {
		goto cP
	}
	aE = aD
cQ:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(d == 17) != 0 {
		goto cR
	}
	bm = K
cS:
	fR = m.G1
	if fR == 0 {
		goto cT
	}
	cv = aE
cU:
	cw = cv
	aF = bm
cV:
	fW = m.G1
	if fW == 0 {
		goto cW
	}
	T = cw
cX:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(d == 18) != 0 {
		goto cY
	}
cZ:
	f0 = m.G1
	if f0 == 0 {
		goto c0
	}
	cx = r
c1:
	cy = v
	bn = cx
	w = T
	x = aF
	goto bo
cG:
	cs = *(*int32)(unsafe.Add(a, uint32(r)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(r)+12))
	v = fF
	aB = base.B2i32(cs == 0)
	K = cs
	goto cH
cI:
	if aB != 0 {
		ct = aB
		goto cM
	}
	fH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aC = fH
	goto cJ
cK:
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32))(m, aC)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		e = c
		f = v
		g = r
		h = aC
		i = K
		j = l
		k = 16
		goto a
	}
	goto cL
cN:
	fL = *(*int32)(unsafe.Add(a, _consts[9]))
	aD = base.B2i32(fL == 0)
	goto cO
cP:
	if aD != 0 {
		cw = aD
		aF = K
		goto cV
	}
	fN = *(*int32)(unsafe.Add(a, _consts[10]))
	aE = fN
	goto cQ
cR:
	m.StepsLeft = b - 1
	fP = m.T0[aE].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		e = c
		f = v
		g = r
		h = aE
		i = K
		j = l
		k = 17
		goto a
	}
	bm = fP
	goto cS
cT:
	fS = 28479688
	fT = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = fT - bm
	fU = 28479724
	fV = *(*int32)(unsafe.Add(a, _consts[12]))
	cu = fV - 1
	*(*int32)(unsafe.Add(a, _consts[12])) = cu
	cv = cu
	goto cU
cW:
	fX = *(*int32)(unsafe.Add(a, _consts[13]))
	T = fX
	goto cX
cY:
	m.StepsLeft = b - 1
	m.T0[T].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		e = c
		f = v
		g = r
		h = T
		i = aF
		j = l
		k = 18
		goto a
	}
	goto cZ
c0:
	if v != 0 {
		cp = v
		r = v
		cq = T
		cr = aF
		goto cF
	}
	cx = v
	goto c1
bp:
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	aG = f2
	goto bq
br:
	m.StepsLeft = b - 1
	f4 = Fn2248(m, aG)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		e = c
		f = aG
		g = bn
		h = w
		i = x
		j = l
		k = 19
		goto a
	}
	cz = f4
	goto bs
bt:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+88))
	aH = base.B2i32(cA == 0)
	C = cA
	goto bu
bv:
	if aH != 0 {
		cE = aH
		goto bI
	}
	f8 = *(*int32)(unsafe.Add(a, _consts[9]))
	aI = base.B2i32(f8 == 0)
	goto bw
bx:
	if aI != 0 {
		cD = aI
		goto bD
	}
	ga = *(*int32)(unsafe.Add(a, _consts[10]))
	aJ = ga
	goto by
bz:
	m.StepsLeft = b - 1
	gc = m.T0[aJ].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		e = c
		f = aJ
		g = C
		h = w
		i = x
		j = l
		k = 20
		goto a
	}
	bo = gc
	goto bA
bB:
	gf = 28479688
	gg = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = gg - bo
	gh = 28479724
	gi = *(*int32)(unsafe.Add(a, _consts[12]))
	cB = gi - 1
	*(*int32)(unsafe.Add(a, _consts[12])) = cB
	cC = cB
	goto bC
bE:
	gk = *(*int32)(unsafe.Add(a, _consts[13]))
	aK = gk
	goto bF
bG:
	m.StepsLeft = b - 1
	m.T0[aK].(func(*base.Module, int32))(m, C)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		e = c
		f = aK
		g = C
		h = w
		i = x
		j = l
		k = 21
		goto a
	}
	goto bH
bJ:
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	aL = base.B2i32(gp&16 == 0)
	goto bK
bL:
	if aL != 0 {
		br = aL
		bs = C
		goto e
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aM = base.B2i32(cF == 0)
	L = cF
	goto bM
bN:
	if aM != 0 {
		cJ = aM
		goto b0
	}
	gs = *(*int32)(unsafe.Add(a, _consts[9]))
	aN = base.B2i32(gs == 0)
	goto bO
bP:
	if aN != 0 {
		cI = aN
		goto bV
	}
	gu = *(*int32)(unsafe.Add(a, _consts[10]))
	aO = gu
	goto bQ
bR:
	m.StepsLeft = b - 1
	gw = m.T0[aO].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		e = c
		f = aO
		g = L
		h = w
		i = x
		j = l
		k = 22
		goto a
	}
	bp = gw
	goto bS
bT:
	gz = 28479688
	gA = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = gA - bp
	gB = 28479724
	gC = *(*int32)(unsafe.Add(a, _consts[12]))
	cG = gC - 1
	*(*int32)(unsafe.Add(a, _consts[12])) = cG
	cH = cG
	goto bU
bW:
	gE = *(*int32)(unsafe.Add(a, _consts[13]))
	aP = gE
	goto bX
bY:
	m.StepsLeft = b - 1
	m.T0[aP].(func(*base.Module, int32))(m, L)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		e = c
		f = aP
		g = L
		h = w
		i = x
		j = l
		k = 23
		goto a
	}
	goto bZ
b1:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+76))
	gI = base.B2i32(aQ == 0)
	if aQ == 0 {
		br = gI
		bs = aQ
		goto e
	}
	gJ = *(*int32)(unsafe.Add(a, _consts[9]))
	aR = base.B2i32(gJ == 0)
	N = aQ
	goto b2
b3:
	if aR != 0 {
		cM = aR
		goto b9
	}
	gL = *(*int32)(unsafe.Add(a, _consts[10]))
	aS = gL
	goto b4
b5:
	m.StepsLeft = b - 1
	gN = m.T0[aS].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		e = c
		f = aS
		g = N
		h = w
		i = x
		j = l
		k = 24
		goto a
	}
	bq = gN
	goto b6
b7:
	gQ = 28479688
	gR = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = gR - bq
	gS = 28479724
	gT = *(*int32)(unsafe.Add(a, _consts[12]))
	cK = gT - 1
	*(*int32)(unsafe.Add(a, _consts[12])) = cK
	cL = cK
	goto b8
ca:
	gV = *(*int32)(unsafe.Add(a, _consts[13]))
	aT = gV
	goto cb
cc:
	m.StepsLeft = b - 1
	m.T0[aT].(func(*base.Module, int32))(m, N)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		e = c
		f = aT
		g = N
		h = w
		i = x
		j = l
		k = 25
		goto a
	}
	goto cd
ce:
	cN = *(*int32)(unsafe.Add(a, uint32(V)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+56))
	bt = base.B2i32(cO == 0)
	bu = c + 24
	aU = cN
	bv = cO
	goto cf
cg:
	if bt != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+56)) = 0
	goto ch
ci:
	m.StepsLeft = b - 1
	g1 = Fn2432(m, bv)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		e = bt
		f = bu
		g = aU
		h = w
		i = bv
		j = l
		k = 26
		goto a
	}
	goto f
cj:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(aU)+44)) = cP
	base.MemoryFill(m, bu, cP, int32(96))
	goto ck
}
func Fn3742(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, gS, gT, gU, gV, gW, q, gX, gY, gZ, g0, g1, g2, g3, g4, g5 int32
	var g6, v, c, au, c5, c6, c7, c8, c9, aW, bQ, g7, g8, g9, ha, hb int32
	var hc, hd, s, he, hf, da, hg, hh, db, dc, dd, n, aX, av, aY, g int32
	var hi, aZ, hj, h, de, bR, df, dg, dh, di, w, bS, dj, dk, dl, bT int32
	var dm, aw, dn, a0, do, bU, dp, dq, bV, a1, dr, ds, dt, du, dv, hk int32
	var dw, hl, a2, a3, i, dx, bW, a4, dy, dz, dA, dB, dC, dD, bX, dE int32
	var x, bY, dF, dG, dH, bZ, dI, ax, dJ, a5, dK, b0, dL, dM, b1, a6 int32
	var dN, dO, dP, dQ, dR, dS, hm, dT, t, hn, y, u, b2, dU, dV, dW int32
	var b3, dX, ay, dY, a7, dZ, b4, d0, d1, b5, a8, d2, d3, d4, d5, d6 int32
	var d7, ho, d8, z, d9, ac, ah, ai, aj, ak, ea, hp, eb, ec, k, ed int32
	var az, a9, ba, bb, ad, hq, ee, hr, ef, hs, ht, Y, al, bc, eg, eh int32
	var aA, A, b6, ei, ej, ek, b7, el, aB, em, bd, en, b8, eo, ep, b9 int32
	var be, eq, er, es, et, eu, ev, hu, ew, B, ca, aC, ex, hv, hw, o int32
	var ey, cb, ez, eA, eB, C, cc, eC, eD, eE, cd, eF, aD, eG, bf, eH int32
	var ce, eI, eJ, cf, bg, eK, eL, eM, eN, eO, eP, hx, eQ, D, hy, aE int32
	var hz, hA, j, eR, cg, eS, eT, eU, eV, E, ch, eW, eX, eY, ci, eZ int32
	var aF, e0, bh, e1, cj, e2, e3, ck, bi, e4, e5, e6, e7, e8, e9, hB int32
	var fa, F, hC, am, bj, bk, ae, af, aG, aH, fb, fc, cl, fd, cm, cn int32
	var hD, fe, hE, ff, fg, fh, co, cp, cq, bl, hF, fi, hG, hH, fj, cr int32
	var fk, fl, fm, fn, fo, hI, cs, ct, hJ, fp, fq, fr, cu, d, fs, an int32
	var Z, aI, aJ, ao, hK, hL, ap, hM, hN, bm, hO, hP, bn, hQ, hR, hS int32
	var cv, hT, hU, hV, hW, hX, ft, fu, fv, cw, hY, hZ, bo, h0, h1, h2 int32
	var aq, cx, h3, h4, h5, h6, bp, h7, G, h8, h9, ia, fw, fx, fy, cy int32
	var fz, ib, fA, cz, ic, id, ie, bq, fB, cA, fC, fD, fE, ig, ih, cB int32
	var cC, cD, fF, fG, ii, aK, br, e, fH, cE, ar, bs, bt, bu, ij, ik int32
	var bv, il, bw, im, bx, fI, fJ, in, by, bz, bA, io, ip, bB, iq, ir int32
	var is, cF, it, iu, iv, iw, ix, fK, fL, fM, cG, iy, iz, bC, iA, iB int32
	var iC, bD, f, cH, iD, bE, aL, ag, iE, iF, fN, fO, iG, iH, iI, aM int32
	var aa, fP, cI, fQ, iJ, iK, fR, iL, fS, iM, iN, fT, aN, fU, fV, bF int32
	var fW, fX, fY, iO, fZ, cJ, cK, f0, H, p, bG, cL, iP, f1, bH, cM int32
	var iQ, iR, f2, iS, iT, aO, aP, iU, f3, iV, iW, iX, cN, iY, f4, cO int32
	var iZ, i0, i1, bI, i2, i3, f5, f6, f7, i4, i5, i6, i7, I, cP, f8 int32
	var f9, ga, cQ, gb, aQ, gc, bJ, gd, cR, ge, gf, cS, bK, gg, gh, gi int32
	var gj, gk, gl, i8, gm, J, gn, gp, as, gq, i9, ja, l, gr, gs, cT int32
	var gt, gu, gv, K, cU, gw, gx, gy, cV, gz, aR, gA, bL, gB, cW, gC int32
	var gD, cX, bM, gE, gF, gG, gH, gI, gJ, jb, gK, L, jc, bN, cY, gL int32
	var jd, je, N, O, P, Q, R, S, T, U, V, jf, jg, jh, ji, jj int32
	var jk, r, jl, jm, jn int32
	var jo, cZ, jp, jq, gM, aS, c0, gN, aT, c1, gO, aU, jr, at, bO, ab int64
	var c2, c3, c4, gP, gQ, aV, gR, bP, W int64
	_, _, _, _, _ = hU, hW, iu, iw, iK
	X = 0
	gS = m.G1
	if gS == 2 {
		goto x
	}
	v = l0
	c = l1
	au = l2
	c5 = X
	c6 = X
	c7 = X
	c8 = X
	c9 = X
	aW = X
	bQ = X
	cZ = 0
y:
	g7 = m.G1
	if g7 == 2 {
		goto z
	}
	s = X
A:
	he = m.G1
	if he == 0 {
		goto B
	}
	n = c5
	aX = c6
	av = c7
	aY = c8
	g = c9
C:
	hi = m.G1
	if hi == 0 {
		goto D
	}
	ec = n
	k = aW
	ed = bQ
E:
	az = ec
	a9 = aX
	ba = av
	bb = aY
	ad = ed
	aS = cZ
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = m.G1
	if az != 0 {
		goto G
	}
	ee = 1
H:
	if ee == 0 {
		fj = v
		cr = c
		fk = az
		fl = a9
		fm = ba
		fn = bb
		fo = ad
		gO = aS
		goto I
	}
	hr = m.G1
	ef = 0
	if base.B2i32(hr == ef)|base.B2i32(s == ef) != 0 {
		goto J
	}
K:
	ht = m.G1
	if ht == 0 {
		goto L
	}
	fc = az
	cl = a9
	fd = ba
	cm = bb
	cn = ad
	c1 = aS
M:
	hD = m.G1
	if hD == 0 {
		goto N
	}
	co = v
	cp = c
	cq = fc
	bl = fd
O:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(s == 1) != 0 {
		goto P
	}
Q:
	hH = m.G1
	if hH == 0 {
		goto a
	}
	fj = co
	cr = cp
	fk = cq
	fl = cl
	fm = bl
	fn = cm
	fo = cn
	gO = c1
I:
	hI = m.G1
	if hI == 0 {
		goto R
	}
	fp = fk
	fq = fl
	fr = fm
S:
	cu = fj
	d = cr
	fs = fp
	an = fq
	Z = fr
	aI = fn
	aJ = k
	ao = fo
	aU = gO
T:
	hK = m.G1
	if hK == 0 {
		goto U
	}
	ap = fs
V:
	hM = m.G1
	if hM == 0 {
		goto W
	}
	bm = cu
X:
	hO = m.G1
	if hO == 0 {
		goto Y
	}
	bn = bm
Z:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(s == 2) != 0 {
		goto aa
	}
	cv = ap
ab:
	hT = m.G1
	if hT == 0 {
		goto ac
	}
	fu = bn
ad:
	fv = fu
	cw = cv
ae:
	hY = m.G1
	if hY == 0 {
		goto af
	}
	bo = fv
ag:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(s == 3) != 0 {
		goto ah
	}
ai:
	h2 = m.G1
	if h2 == 0 {
		goto aj
	}
	aq = bo
	cx = cw
ak:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(s == 4) != 0 {
		goto al
	}
am:
	h5 = m.G1
	if h5 == 0 {
		goto an
	}
	br = aq
	e = d
	fH = cx
	cE = an
	ar = Z
	bs = aI
	bt = aJ
	bu = ao
	at = aU
ao:
	ij = m.G1
	if ij == 0 {
		goto ap
	}
	bv = fH
aq:
	il = m.G1
	if il == 0 {
		goto ar
	}
	by = br
	bz = bv
	bA = cE
as:
	io = m.G1
	if io == 0 {
		goto at
	}
	bB = by
au:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(s == 5) != 0 {
		goto av
	}
	cF = bz
aw:
	it = m.G1
	if it == 0 {
		goto ax
	}
	fL = bB
ay:
	fM = fL
	cG = cF
az:
	iy = m.G1
	if iy == 0 {
		goto aA
	}
	bC = fM
aB:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(s == 6) != 0 {
		goto aC
	}
aD:
	iC = m.G1
	if iC == 0 {
		goto aE
	}
	bD = bC
	f = cG
	cH = bA
aF:
	iD = m.G1
	if iD == 0 {
		goto aG
	}
	cK = f
	f0 = cH
	H = ar
	p = bs
	bG = bt
	cL = bu
aH:
	iP = m.G1
	if iP == 0 {
		goto aI
	}
	bH = cK
	cM = f0
aJ:
	iQ = m.G1
	if iQ == 0 {
		goto aK
	}
	aO = bH
	aP = cM
	ab = at
aL:
	iU = m.G1
	if aP != 0 {
		goto aM
	}
	f3 = 1
aN:
	if f3 != 0 {
		goto aO
	}
	cO = aP
aP:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(s == 8) != 0 {
		goto aQ
	}
	bI = aO
aR:
	i2 = m.G1
	if i2 != 0 {
		goto aS
	}
	if bI == 0 {
		c3 = ab
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = bI
	*(*uint32)(unsafe.Add(a, uint32(e)+80)) = uint32(ab)
	i3 = *(*int32)(unsafe.Add(a, uint32(e)+76))
	f5 = i3
aT:
	f6 = bI
	c2 = ab
	f7 = f5
aU:
	i4 = m.G1
	if i4 == 0 {
		goto aV
	}
	c3 = c2
s:
	i6 = m.G1
	if i6 == 0 {
		goto aW
	}
aX:
	c4 = c3
t:
	i7 = m.G1
	if i7 == 0 {
		goto aY
	}
	gp = H
	gQ = c4
aZ:
	as = e
	gq = gp
	aV = gQ
a0:
	i9 = m.G1
	if i9 == 0 {
		goto a1
	}
a:
	je = m.G1
	if je == 0 {
		goto a2
	}
a3:
	m.StepsLeft = b
	return
x:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 48
	gW = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(gW)))
	gX = *(*int32)(unsafe.Add(a, uint32(q)))
	gY = *(*int32)(unsafe.Add(a, uint32(q)+8))
	gZ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	g0 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	g1 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	g2 = *(*int32)(unsafe.Add(a, uint32(q)+24))
	g3 = *(*int32)(unsafe.Add(a, uint32(q)+28))
	g4 = *(*int32)(unsafe.Add(a, uint32(q)+32))
	g5 = *(*int32)(unsafe.Add(a, uint32(q)+36))
	jo = *(*int64)(unsafe.Add(a, uint32(q)+40))
	g6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	v = gX
	c = g6
	au = gY
	c5 = gZ
	c6 = g0
	c7 = g1
	c8 = g2
	c9 = g3
	aW = g4
	bQ = g5
	cZ = jo
	goto y
b:
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = V
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj + 4
	jk = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(r))) = N
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = T
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = U
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = W
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn + 48
	m.StepsLeft = b
	return
z:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 4
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	s = hd
	goto A
B:
	hf = m.G0
	da = hf - 32
	m.G0 = da
	hg = *(*int32)(unsafe.Add(a, uint32(c)+96))
	hh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	db = hg + hh
	dc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	n = db
	aX = dd
	av = dc
	aY = base.B2i32(dd <= db)
	g = da
	goto C
D:
	if aY == 0 {
		goto a4
	}
	ea = *(*int32)(unsafe.Add(a, uint32(c)))
	hp = base.B2i32(ea == 0)
	if ea == 0 {
		br = v
		e = c
		fH = hp
		cE = aX
		ar = av
		bs = aY
		bt = aW
		bu = bQ
		at = cZ
		goto ao
	}
	eb = 0
	ec = eb
	k = c + 88
	ed = eb
	goto E
a4:
	aZ = *(*int32)(unsafe.Add(a, uint32(av)))
	hj = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if hj <= n {
		goto a5
	}
	y = n + aZ
	u = g + 24
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	if 0 <= b2 {
		goto a6
	}
	dU = 255
	dV = b2 & dU
	dW = int32(*(*int8)(unsafe.Add(a, uint32(y)+1)))
	b3 = dW & dU
	if 0 <= dW {
		goto a7
	}
	dX = int32(*(*int8)(unsafe.Add(a, uint32(y)+2)))
	ay = (dX&127 | dV<<14) & 2080895
	if 0 <= dX {
		goto a8
	}
	dY = int32(*(*int8)(unsafe.Add(a, uint32(y)+3)))
	a7 = (b3<<14 | dY&127) & 2080895
	if 0 <= dY {
		goto a9
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	b4 = dZ | ay<<14
	d0 = base.I32_extend8_s(dZ)
	if 0 <= d0 {
		goto ba
	}
	d1 = int32(*(*int8)(unsafe.Add(a, uint32(y)+5)))
	b5 = d1&255 | a7<<14
	a8 = a7 | ay<<7
	if 0 <= d1 {
		goto bb
	}
	d2 = int32(*(*int8)(unsafe.Add(a, uint32(y)+6)))
	d3 = d2&255 | b4<<14
	if 0 <= d2 {
		goto bc
	}
	d5 = int32(*(*int8)(unsafe.Add(a, uint32(y)+7)))
	d6 = d5&255 | b5<<14
	d7 = d3 & 2080895
	if 0 <= d5 {
		goto bd
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	d8 = 15
	*(*int64)(unsafe.Add(a, uint32(u))) = base.I64_extend_i32_u(d6<<8&532709120|(ho|d7<<(uint(d8)%32))) | base.I64_extend_i32_u(int32(uint32(d0)>>3)&d8|a8<<4)<<32
	z = 9
c:
	jp = *(*int64)(unsafe.Add(a, uint32(c)+88))
	jq = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = jp + jq
	d9 = 0
	ac = n + z
	ah = d9
	ai = u
	aj = aW
	ak = d9
k:
	gM = base.I64_extend_i32_s(ac)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = gM
	cu = v
	d = c
	fs = ac
	an = ah
	Z = av
	aI = ai
	aJ = aj
	ao = ak
	aU = gM
	goto T
a5:
	h = aX + aZ
	de = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	bR = de & 255
	if 0 <= de {
		a2 = bR
		a3 = h
		goto n
	}
	df = int32(*(*int8)(unsafe.Add(a, uint32(h)+1)))
	dg = df & 255
	if 0 <= df {
		goto be
	}
	dh = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	if 0 <= dh {
		goto bf
	}
	w = g + 24
	bS = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if 0 <= bS {
		goto bg
	}
	dj = 255
	dk = bS & dj
	dl = int32(*(*int8)(unsafe.Add(a, uint32(h)+1)))
	bT = dl & dj
	if 0 <= dl {
		goto bh
	}
	dm = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	aw = (dm&127 | dk<<14) & 2080895
	if 0 <= dm {
		goto bi
	}
	dn = int32(*(*int8)(unsafe.Add(a, uint32(h)+3)))
	a0 = (bT<<14 | dn&127) & 2080895
	if 0 <= dn {
		goto bj
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	bU = do | aw<<14
	dp = base.I32_extend8_s(do)
	if 0 <= dp {
		goto bk
	}
	dq = int32(*(*int8)(unsafe.Add(a, uint32(h)+5)))
	bV = dq&255 | a0<<14
	a1 = a0 | aw<<7
	if 0 <= dq {
		goto bl
	}
	dr = int32(*(*int8)(unsafe.Add(a, uint32(h)+6)))
	ds = dr&255 | bU<<14
	if 0 <= dr {
		goto bm
	}
	dt = int32(*(*int8)(unsafe.Add(a, uint32(h)+7)))
	du = dt&255 | bV<<14
	dv = ds & 2080895
	if 0 <= dt {
		goto bn
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	dw = 15
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(du<<8&532709120|(hk|dv<<(uint(dw)%32))) | base.I64_extend_i32_u(int32(uint32(dp)>>3)&dw|a1<<4)<<32
d:
	hl = *(*int32)(unsafe.Add(a, uint32(g)+24))
	a2 = hl & 2147483647
	a3 = h
n:
	if n == a2 {
		goto bo
	}
	i = n + aZ
	dx = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	bW = dx & 255
	a4 = 1
	dy = 0
	dz = base.B2i32(dx < dy)
	if dz == dy {
		goto bp
	}
	dA = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	dB = dA & 255
	dC = 0
	dD = base.B2i32(dA < dC)
	if dD == dC {
		goto bq
	}
	bX = int32(*(*int8)(unsafe.Add(a, uint32(i)+2)))
	if 0 <= bX {
		goto br
	}
	x = g + 24
	bY = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if 0 <= bY {
		goto bs
	}
	dF = 255
	dG = bY & dF
	dH = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	bZ = dH & dF
	if 0 <= dH {
		goto bt
	}
	dI = int32(*(*int8)(unsafe.Add(a, uint32(i)+2)))
	ax = (dI&127 | dG<<14) & 2080895
	if 0 <= dI {
		goto bu
	}
	dJ = int32(*(*int8)(unsafe.Add(a, uint32(i)+3)))
	a5 = (bZ<<14 | dJ&127) & 2080895
	if 0 <= dJ {
		goto bv
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	b0 = dK | ax<<14
	dL = base.I32_extend8_s(dK)
	if 0 <= dL {
		goto bw
	}
	dM = int32(*(*int8)(unsafe.Add(a, uint32(i)+5)))
	b1 = dM&255 | a5<<14
	a6 = a5 | ax<<7
	if 0 <= dM {
		goto bx
	}
	dN = int32(*(*int8)(unsafe.Add(a, uint32(i)+6)))
	dO = dN&255 | b0<<14
	if 0 <= dN {
		goto by
	}
	dQ = int32(*(*int8)(unsafe.Add(a, uint32(i)+7)))
	dR = dQ&255 | b1<<14
	dS = dO & 2080895
	if 0 <= dQ {
		goto bz
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	dT = 15
	*(*int64)(unsafe.Add(a, uint32(x))) = base.I64_extend_i32_u(dR<<8&532709120|(hm|dS<<(uint(dT)%32))) | base.I64_extend_i32_u(int32(uint32(dL)>>3)&dT|a6<<4)<<32
	t = 9
e:
	hn = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ac = n + t
	ah = hn & 2147483647
	ai = t
	aj = i
	ak = a4
	goto k
be:
	a2 = dg | bR<<7&16256
	a3 = h
	goto n
bf:
	di = dg << 7 & 16256
	a2 = dh | (di | bR<<14&2080768)
	a3 = di
	goto n
bg:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(bS) & 255
	goto d
bh:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(dk<<7&16256 | bT)
	goto d
bi:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(aw | bT<<7&16256)
	goto d
bj:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(a0 | aw<<7)
	goto d
bk:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(bU|a0<<7) | base.I64_extend_i32_u(int32(uint32(aw)>>18))<<32
	goto d
bl:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(bV|bU<<7&266354560) | base.I64_extend_i32_u(int32(uint32(a1)>>18))<<32
	goto d
bm:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(ds&-266354561|bV<<7&266354560) | base.I64_extend_i32_u(int32(uint32(a1)>>11))<<32
	goto d
bn:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(du&-266354561|dv<<7) | base.I64_extend_i32_u(int32(uint32(a1)>>4))<<32
	goto d
bo:
	ac = n
	ah = 0
	ai = aZ
	aj = a3
	ak = 1
	goto k
bp:
	ac = n + 1
	ah = bW
	ai = dz
	aj = i
	ak = a4
	goto k
bq:
	ac = n + 2
	ah = dB | bW<<7&16256
	ai = dD
	aj = i
	ak = a4
	goto k
br:
	dE = dB << 7 & 16256
	ac = n + 3
	ah = bX | (dE | bW<<14&2080768)
	ai = bX
	aj = dE
	ak = a4
	goto k
bs:
	*(*int64)(unsafe.Add(a, uint32(x))) = base.I64_extend_i32_u(bY) & 255
	t = 1
	goto e
bt:
	*(*int64)(unsafe.Add(a, uint32(x))) = base.I64_extend_i32_u(dG<<7&16256 | bZ)
	t = 2
	goto e
bu:
	*(*int64)(unsafe.Add(a, uint32(x))) = base.I64_extend_i32_u(ax | bZ<<7&16256)
	t = 3
	goto e
bv:
	*(*int64)(unsafe.Add(a, uint32(x))) = base.I64_extend_i32_u(a5 | ax<<7)
	t = 4
	goto e
bw:
	*(*int64)(unsafe.Add(a, uint32(x))) = base.I64_extend_i32_u(b0|a5<<7) | base.I64_extend_i32_u(int32(uint32(ax)>>18))<<32
	t = 5
	goto e
bx:
	*(*int64)(unsafe.Add(a, uint32(x))) = base.I64_extend_i32_u(b1|b0<<7&266354560) | base.I64_extend_i32_u(int32(uint32(a6)>>18))<<32
	t = 6
	goto e
by:
	dP = 7
	*(*int64)(unsafe.Add(a, uint32(x))) = base.I64_extend_i32_u(dO&-266354561|b1<<(uint(dP)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(a6)>>11))<<32
	t = dP
	goto e
bz:
	*(*int64)(unsafe.Add(a, uint32(x))) = base.I64_extend_i32_u(dR&-266354561|dS<<7) | base.I64_extend_i32_u(int32(uint32(a6)>>4))<<32
	t = 8
	goto e
a6:
	*(*int64)(unsafe.Add(a, uint32(u))) = base.I64_extend_i32_u(b2) & 255
	z = 1
	goto c
a7:
	*(*int64)(unsafe.Add(a, uint32(u))) = base.I64_extend_i32_u(dV<<7&16256 | b3)
	z = 2
	goto c
a8:
	*(*int64)(unsafe.Add(a, uint32(u))) = base.I64_extend_i32_u(ay | b3<<7&16256)
	z = 3
	goto c
a9:
	*(*int64)(unsafe.Add(a, uint32(u))) = base.I64_extend_i32_u(a7 | ay<<7)
	z = 4
	goto c
ba:
	*(*int64)(unsafe.Add(a, uint32(u))) = base.I64_extend_i32_u(b4|a7<<7) | base.I64_extend_i32_u(int32(uint32(ay)>>18))<<32
	z = 5
	goto c
bb:
	*(*int64)(unsafe.Add(a, uint32(u))) = base.I64_extend_i32_u(b5|b4<<7&266354560) | base.I64_extend_i32_u(int32(uint32(a8)>>18))<<32
	z = 6
	goto c
bc:
	d4 = 7
	*(*int64)(unsafe.Add(a, uint32(u))) = base.I64_extend_i32_u(d3&-266354561|b5<<(uint(d4)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(a8)>>11))<<32
	z = d4
	goto c
bd:
	*(*int64)(unsafe.Add(a, uint32(u))) = base.I64_extend_i32_u(d6&-266354561|d7<<7) | base.I64_extend_i32_u(int32(uint32(a8)>>4))<<32
	z = 8
	goto c
G:
	ee = hq
	goto H
J:
	m.StepsLeft = b - 1
	Fn3720(m, v, c)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		N = v
		O = c
		P = az
		Q = a9
		R = ba
		S = bb
		T = k
		U = ad
		W = aS
		V = 0
		goto b
	}
	goto K
L:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Y == 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(Y)))
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	eh = 8
	aA = (eg<<(uint(eh)%32) | int32(uint32(eg)>>(uint(eh)%32))) & 65535
	if aA == 0 {
		goto u
	}
	if al <= aA {
		goto u
	}
	A = aA + bc
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	if 0 <= b6 {
		goto bA
	}
	ei = 255
	ej = b6 & ei
	ek = int32(*(*int8)(unsafe.Add(a, uint32(A)+1)))
	b7 = ek & ei
	if 0 <= ek {
		goto bB
	}
	el = int32(*(*int8)(unsafe.Add(a, uint32(A)+2)))
	aB = (el&127 | ej<<14) & 2080895
	if 0 <= el {
		goto bC
	}
	em = int32(*(*int8)(unsafe.Add(a, uint32(A)+3)))
	bd = (b7<<14 | em&127) & 2080895
	if 0 <= em {
		goto bD
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	b8 = en | aB<<14
	eo = base.I32_extend8_s(en)
	if 0 <= eo {
		goto bE
	}
	ep = int32(*(*int8)(unsafe.Add(a, uint32(A)+5)))
	b9 = ep&255 | bd<<14
	be = bd | aB<<7
	if 0 <= ep {
		goto bF
	}
	eq = int32(*(*int8)(unsafe.Add(a, uint32(A)+6)))
	er = eq&255 | b8<<14
	if 0 <= eq {
		goto bG
	}
	et = int32(*(*int8)(unsafe.Add(a, uint32(A)+7)))
	eu = et&255 | b9<<14
	ev = er & 2080895
	if 0 <= et {
		goto bH
	}
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	ew = 15
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(eu<<8&532709120|(hu|ev<<(uint(ew)%32))) | base.I64_extend_i32_u(int32(uint32(eo)>>3)&ew|be<<4)<<32
	B = 9
f:
	ca = B + aA
	c0 = base.I64_extend_i32_u(ca)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = c0
	aC = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	hv = base.B2i32(ex <= aC)
	if ex <= aC {
		ae = ca
		af = aC
		aG = hv
		aH = ad
		aT = c0
		goto o
	}
	hw = *(*int32)(unsafe.Add(a, uint32(Y)))
	o = hw + aC
	ey = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	cb = ey & 255
	if 0 <= ey {
		goto bI
	}
	ez = int32(*(*int8)(unsafe.Add(a, uint32(o)+1)))
	eA = ez & 255
	if 0 <= ez {
		goto bJ
	}
	eB = int32(*(*int8)(unsafe.Add(a, uint32(o)+2)))
	if 0 <= eB {
		goto bK
	}
	C = g + 24
	cc = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if 0 <= cc {
		goto bL
	}
	eC = 255
	eD = cc & eC
	eE = int32(*(*int8)(unsafe.Add(a, uint32(o)+1)))
	cd = eE & eC
	if 0 <= eE {
		goto bM
	}
	eF = int32(*(*int8)(unsafe.Add(a, uint32(o)+2)))
	aD = (eF&127 | eD<<14) & 2080895
	if 0 <= eF {
		goto bN
	}
	eG = int32(*(*int8)(unsafe.Add(a, uint32(o)+3)))
	bf = (cd<<14 | eG&127) & 2080895
	if 0 <= eG {
		goto bO
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	ce = eH | aD<<14
	eI = base.I32_extend8_s(eH)
	if 0 <= eI {
		goto bP
	}
	eJ = int32(*(*int8)(unsafe.Add(a, uint32(o)+5)))
	cf = eJ&255 | bf<<14
	bg = bf | aD<<7
	if 0 <= eJ {
		goto bQ
	}
	eK = int32(*(*int8)(unsafe.Add(a, uint32(o)+6)))
	eL = eK&255 | ce<<14
	if 0 <= eK {
		goto bR
	}
	eN = int32(*(*int8)(unsafe.Add(a, uint32(o)+7)))
	eO = eN&255 | cf<<14
	eP = eL & 2080895
	if 0 <= eN {
		goto bS
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	eQ = 15
	*(*int64)(unsafe.Add(a, uint32(C))) = base.I64_extend_i32_u(eO<<8&532709120|(hx|eP<<(uint(eQ)%32))) | base.I64_extend_i32_u(int32(uint32(eI)>>3)&eQ|bg<<4)<<32
	D = 9
g:
	hy = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = hy & 2147483647
	aE = D
p:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aC + aE
	hz = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	ae = ca
	af = hz
	aG = aE
	aH = ad
	aT = c0
o:
	fb = base.B2i32(ae < af)
	if ae < af {
		az = ae
		a9 = af
		ba = fb
		bb = aG
		ad = aH
		aS = aT
		goto F
	}
	fc = ae
	cl = af
	fd = fb
	cm = aG
	cn = aH
	c1 = aT
	goto M
u:
	hA = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if hA <= al {
		ae = aA
		af = al
		aG = bc
		aH = ad
		aT = aS
		goto o
	}
	j = al + bc
	eR = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	cg = eR & 255
	if 0 <= eR {
		goto bT
	}
	eS = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	eT = eS & 255
	if 0 <= eS {
		goto bU
	}
	eU = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	if 0 <= eU {
		goto bV
	}
	E = g + 24
	ch = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if 0 <= ch {
		goto bW
	}
	eW = 255
	eX = ch & eW
	eY = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	ci = eY & eW
	if 0 <= eY {
		goto bX
	}
	eZ = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	aF = (eZ&127 | eX<<14) & 2080895
	if 0 <= eZ {
		goto bY
	}
	e0 = int32(*(*int8)(unsafe.Add(a, uint32(j)+3)))
	bh = (ci<<14 | e0&127) & 2080895
	if 0 <= e0 {
		goto bZ
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	cj = e1 | aF<<14
	e2 = base.I32_extend8_s(e1)
	if 0 <= e2 {
		goto b0
	}
	e3 = int32(*(*int8)(unsafe.Add(a, uint32(j)+5)))
	ck = e3&255 | bh<<14
	bi = bh | aF<<7
	if 0 <= e3 {
		goto b1
	}
	e4 = int32(*(*int8)(unsafe.Add(a, uint32(j)+6)))
	e5 = e4&255 | cj<<14
	if 0 <= e4 {
		goto b2
	}
	e7 = int32(*(*int8)(unsafe.Add(a, uint32(j)+7)))
	e8 = e7&255 | ck<<14
	e9 = e5 & 2080895
	if 0 <= e7 {
		goto b3
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	fa = 15
	*(*int64)(unsafe.Add(a, uint32(E))) = base.I64_extend_i32_u(e8<<8&532709120|(hB|e9<<(uint(fa)%32))) | base.I64_extend_i32_u(int32(uint32(e2)>>3)&fa|bi<<4)<<32
	F = 9
h:
	hC = *(*int32)(unsafe.Add(a, uint32(g)+24))
	am = hC & 2147483647
	bj = F
	bk = j
q:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = am
	gN = base.I64_extend_i32_u(am)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = gN
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = al + bj
	ae = am
	af = al
	aG = bk
	aH = 1
	aT = gN
	goto o
bA:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(b6) & 255
	B = 1
	goto f
bB:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(ej<<7&16256 | b7)
	B = 2
	goto f
bC:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(aB | b7<<7&16256)
	B = 3
	goto f
bD:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(bd | aB<<7)
	B = 4
	goto f
bE:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(b8|bd<<7) | base.I64_extend_i32_u(int32(uint32(aB)>>18))<<32
	B = 5
	goto f
bF:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(b9|b8<<7&266354560) | base.I64_extend_i32_u(int32(uint32(be)>>18))<<32
	B = 6
	goto f
bG:
	es = 7
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(er&-266354561|b9<<(uint(es)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(be)>>11))<<32
	B = es
	goto f
bH:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(eu&-266354561|ev<<7) | base.I64_extend_i32_u(int32(uint32(be)>>4))<<32
	B = 8
	goto f
bI:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cb
	aE = 1
	goto p
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = eA | cb<<7&16256
	aE = 2
	goto p
bK:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cb<<14&2080768 | eA<<7&16256 | eB
	aE = 3
	goto p
bL:
	*(*int64)(unsafe.Add(a, uint32(C))) = base.I64_extend_i32_u(cc) & 255
	D = 1
	goto g
bM:
	*(*int64)(unsafe.Add(a, uint32(C))) = base.I64_extend_i32_u(eD<<7&16256 | cd)
	D = 2
	goto g
bN:
	*(*int64)(unsafe.Add(a, uint32(C))) = base.I64_extend_i32_u(aD | cd<<7&16256)
	D = 3
	goto g
bO:
	*(*int64)(unsafe.Add(a, uint32(C))) = base.I64_extend_i32_u(bf | aD<<7)
	D = 4
	goto g
bP:
	*(*int64)(unsafe.Add(a, uint32(C))) = base.I64_extend_i32_u(ce|bf<<7) | base.I64_extend_i32_u(int32(uint32(aD)>>18))<<32
	D = 5
	goto g
bQ:
	*(*int64)(unsafe.Add(a, uint32(C))) = base.I64_extend_i32_u(cf|ce<<7&266354560) | base.I64_extend_i32_u(int32(uint32(bg)>>18))<<32
	D = 6
	goto g
bR:
	eM = 7
	*(*int64)(unsafe.Add(a, uint32(C))) = base.I64_extend_i32_u(eL&-266354561|cf<<(uint(eM)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(bg)>>11))<<32
	D = eM
	goto g
bS:
	*(*int64)(unsafe.Add(a, uint32(C))) = base.I64_extend_i32_u(eO&-266354561|eP<<7) | base.I64_extend_i32_u(int32(uint32(bg)>>4))<<32
	D = 8
	goto g
bT:
	am = cg
	bj = 1
	bk = j
	goto q
bU:
	am = eT | cg<<7&16256
	bj = 2
	bk = j
	goto q
bV:
	eV = eT << 7 & 16256
	am = eU | (eV | cg<<14&2080768)
	bj = 3
	bk = eV
	goto q
bW:
	*(*int64)(unsafe.Add(a, uint32(E))) = base.I64_extend_i32_u(ch) & 255
	F = 1
	goto h
bX:
	*(*int64)(unsafe.Add(a, uint32(E))) = base.I64_extend_i32_u(eX<<7&16256 | ci)
	F = 2
	goto h
bY:
	*(*int64)(unsafe.Add(a, uint32(E))) = base.I64_extend_i32_u(aF | ci<<7&16256)
	F = 3
	goto h
bZ:
	*(*int64)(unsafe.Add(a, uint32(E))) = base.I64_extend_i32_u(bh | aF<<7)
	F = 4
	goto h
b0:
	*(*int64)(unsafe.Add(a, uint32(E))) = base.I64_extend_i32_u(cj|bh<<7) | base.I64_extend_i32_u(int32(uint32(aF)>>18))<<32
	F = 5
	goto h
b1:
	*(*int64)(unsafe.Add(a, uint32(E))) = base.I64_extend_i32_u(ck|cj<<7&266354560) | base.I64_extend_i32_u(int32(uint32(bi)>>18))<<32
	F = 6
	goto h
b2:
	e6 = 7
	*(*int64)(unsafe.Add(a, uint32(E))) = base.I64_extend_i32_u(e5&-266354561|ck<<(uint(e6)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(bi)>>11))<<32
	F = e6
	goto h
b3:
	*(*int64)(unsafe.Add(a, uint32(E))) = base.I64_extend_i32_u(e8&-266354561|e9<<7) | base.I64_extend_i32_u(int32(uint32(bi)>>4))<<32
	F = 8
	goto h
N:
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = 267
	fe = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hE = *(*int32)(unsafe.Add(a, uint32(c)))
	ff = *(*int32)(unsafe.Add(a, uint32(hE)))
	fg = *(*int32)(unsafe.Add(a, uint32(v)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = fh
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ff
	*(*int32)(unsafe.Add(a, uint32(g))) = fe
	co = fh
	cp = ff
	cq = fe
	bl = fg
	goto O
P:
	m.StepsLeft = b - 1
	Fn3657(m, bl, 25371953, g)
	a = m.M
	b = m.StepsLeft
	fi = 1
	hG = m.G1
	if hG == fi {
		N = co
		O = cp
		P = cq
		Q = cl
		R = bl
		S = cm
		T = k
		U = cn
		W = c1
		V = fi
		goto b
	}
	goto Q
R:
	cs = 0
	ct = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	hJ = base.B2i32(ct == cs)
	if ct == cs {
		goto a
	}
	fp = hJ
	fq = cs
	fr = ct
	goto S
U:
	if ao != 0 {
		hL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
		ap = base.B2i32(hL&1 == 0)
		goto V
	}
	jr = *(*int64)(unsafe.Add(a, uint32(d)+24))
	as = d
	gq = Z
	aV = jr
	goto a0
W:
	if ap != 0 {
		aq = cu
		cx = ap
		goto ak
	}
	hN = *(*int32)(unsafe.Add(a, _consts[9]))
	bm = base.B2i32(hN == 0)
	goto X
Y:
	if bm != 0 {
		fv = bm
		cw = ap
		goto ae
	}
	hP = *(*int32)(unsafe.Add(a, _consts[10]))
	bn = hP
	goto Z
aa:
	m.StepsLeft = b - 1
	hR = m.T0[bn].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		N = bn
		O = d
		P = ap
		Q = an
		R = Z
		S = aI
		T = aJ
		U = ao
		W = aU
		V = 2
		goto b
	}
	cv = hR
	goto ab
ac:
	hU = 28479688
	hV = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = hV - cv
	hW = 28479724
	hX = *(*int32)(unsafe.Add(a, _consts[12]))
	ft = hX - 1
	*(*int32)(unsafe.Add(a, _consts[12])) = ft
	fu = ft
	goto ad
af:
	hZ = *(*int32)(unsafe.Add(a, _consts[13]))
	bo = hZ
	goto ag
ah:
	m.StepsLeft = b - 1
	m.T0[bo].(func(*base.Module, int32))(m, Z)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		N = bo
		O = d
		P = cw
		Q = an
		R = Z
		S = aI
		T = aJ
		U = ao
		W = aU
		V = 3
		goto b
	}
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto a
al:
	m.StepsLeft = b - 1
	Fn3743(m, aq, d, an)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		N = aq
		O = d
		P = cx
		Q = an
		R = Z
		S = aI
		T = aJ
		U = ao
		W = aU
		V = 4
		goto b
	}
	goto am
an:
	h6 = m.G0
	bp = h6 - 16
	m.G0 = bp
	h7 = *(*int32)(unsafe.Add(a, uint32(aq)+44))
	if h7 == 0 {
		goto b4
	}
b5:
	m.G0 = bp + 16
	if au == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = 1
	goto a
b4:
	G = *(*int32)(unsafe.Add(a, uint32(d)+24))
	h8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+68))
	if h9 == 1 {
		goto b6
	}
	id = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	bq = ie + G
	fB = int32(*(*int8)(unsafe.Add(a, uint32(bq))))
	cA = fB & 255
	if 0 <= fB {
		goto b7
	}
	fC = int32(*(*int8)(unsafe.Add(a, uint32(bq)+1)))
	fD = fC & 255
	if 0 <= fC {
		goto b8
	}
	fE = int32(*(*int8)(unsafe.Add(a, uint32(bq)+2)))
	if 0 <= fE {
		goto b9
	}
	m.StepsLeft = b - 1
	ig = Fn3721(m, bq, bp+8)
	a = m.M
	b = m.StepsLeft
	ih = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	cB = ig
	cC = ih & 2147483647
v:
	cD = cC
	fF = cB + G
ca:
	fG = 1
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = int32(uint32(cD) >> (uint(fG) % 32))
	ii = cD & fG
	*(*uint8)(unsafe.Add(a, uint32(d)+100)) = uint8(ii)
	aK = fF
l:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_s(aK)
	goto b5
b6:
	ia = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+100)) = uint8(ia)
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 1
	fw = *(*int32)(unsafe.Add(a, uint32(d)+52))
	fx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+8))
	if fw < fy {
		goto cb
	}
	cy = fy
cc:
	if cy <= G {
		goto cd
	}
	fz = *(*int32)(unsafe.Add(a, uint32(fx)))
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(fz+G))))
	if ib != 0 {
		goto ce
	}
	fA = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+100)) = uint8(fA)
	cz = G + fA
	if cy <= cz {
		goto w
	}
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(cz+fz))))
	if ic != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 1
	aK = G + 2
	goto l
cb:
	cy = fw
	goto cc
cd:
	aK = G
	goto l
ce:
	aK = G
	goto l
w:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 0
	aK = cz
	goto l
b7:
	cD = cA
	fF = G + 1
	goto ca
b8:
	cB = 2
	cC = cA<<7&16256 | fD
	goto v
b9:
	cB = 3
	cC = fD<<7&16256 | cA<<14&2080768 | fE
	goto v
ap:
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	bv = ik & 1
	goto aq
ar:
	if bv == 0 {
		goto cf
	}
	fI = bv
	fJ = cE
cg:
	in = *(*int32)(unsafe.Add(a, _consts[9]))
	by = base.B2i32(in == 0)
	bz = fI
	bA = fJ
	goto as
cf:
	bw = *(*int32)(unsafe.Add(a, uint32(br)+12))
	im = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(im)+4))
	*(*int32)(unsafe.Add(a, uint32(bw)+16)) = bx
	if bx != 0 {
		bD = br
		f = bx
		cH = bw
		goto aF
	}
	fI = bx
	fJ = bw
	goto cg
at:
	if by != 0 {
		fM = by
		cG = bz
		goto az
	}
	ip = *(*int32)(unsafe.Add(a, _consts[10]))
	bB = ip
	goto au
av:
	m.StepsLeft = b - 1
	ir = m.T0[bB].(func(*base.Module, int32) int32)(m, ar)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		N = bB
		O = e
		P = bz
		Q = bA
		R = ar
		S = bs
		T = bt
		U = bu
		W = at
		V = 5
		goto b
	}
	cF = ir
	goto aw
ax:
	iu = 28479688
	iv = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = iv - cF
	iw = 28479724
	ix = *(*int32)(unsafe.Add(a, _consts[12]))
	fK = ix - 1
	*(*int32)(unsafe.Add(a, _consts[12])) = fK
	fL = fK
	goto ay
aA:
	iz = *(*int32)(unsafe.Add(a, _consts[13]))
	bC = iz
	goto aB
aC:
	m.StepsLeft = b - 1
	m.T0[bC].(func(*base.Module, int32))(m, ar)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		N = bC
		O = e
		P = cG
		Q = bA
		R = ar
		S = bs
		T = bt
		U = bu
		W = at
		V = 6
		goto b
	}
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	goto a
aG:
	bE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aL == 0 {
		goto ch
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+16))
	iE = *(*int32)(unsafe.Add(a, uint32(cH)))
	if iE == 1 {
		goto ci
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	aM = ag + (aL ^ -1)
	aa = iI + aM<<1
	if aa <= 127 {
		goto cj
	}
	if 16384 <= uint32(aa) {
		goto ck
	}
	if aM != 0 {
		goto cl
	}
cm:
	iL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fS = f + iL
	iM = aa & 127
	*(*uint8)(unsafe.Add(a, uint32(fS)+1)) = uint8(iM)
	iN = int32(uint32(aa)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(fS))) = uint8(iN)
	fT = 2
cn:
	aN = ag + fT - 1
m:
	fU = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+24)) = uint16(fU)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = fU
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aN
ch:
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = fV
	bF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fW = 40
	fX = f + fW
	fY = fX + bE
	*(*int32)(unsafe.Add(a, uint32(bF))) = fY
	iO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fZ = iO - bE
	cJ = fZ - fW
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = cJ
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = fZ - 39
	cK = base.B2i32(bE == fV)
	f0 = bF
	H = bE
	p = fY
	bG = fX
	cL = cJ
	goto aH
ci:
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if iF == 0 {
		aN = ag
		goto m
	}
	fN = 0
	*(*uint8)(unsafe.Add(a, uint32(ag+f))) = uint8(fN)
	fO = ag + 1
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+25)))
	if iG != fN {
		iH = 0
		*(*uint8)(unsafe.Add(a, uint32(fO+f))) = uint8(iH)
		aN = ag + 2
		goto m
	}
	aN = fO
	goto m
cj:
	*(*uint8)(unsafe.Add(a, uint32(aL+f))) = uint8(aa)
	aN = ag
	goto m
ck:
	if uint32(aa) < 268435456 {
		goto co
	}
	fP = 5
cp:
	if uint32(aa) < 2097152 {
		goto cq
	}
	cI = fP
cr:
	if aM != 0 {
		goto cs
	}
ct:
	iJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	iK = Fn3688(m, f+iJ, base.I64_extend_i32_u(aa))
	a = m.M
	b = m.StepsLeft
	fT = cI
	goto cn
co:
	fP = 4
	goto cp
cq:
	cI = 3
	goto cr
cs:
	fQ = aL + f
	base.MemoryCopy(m, fQ+cI, fQ+1, aM)
	goto ct
cl:
	fR = aL + f
	base.MemoryCopy(m, fR+2, fR+1, aM)
	goto cm
aI:
	if cK != 0 {
		c4 = at
		goto t
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(e)+80))
	bH = f1
	cM = base.B2i32(uint32(f1) < uint32(H))
	goto aJ
aK:
	if cM == 0 {
		goto cu
	}
	if bH != 0 {
		goto cv
	}
	f2 = 64
cw:
	bO = base.I64_extend_i32_s(f2)
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(bO) < uint64(base.I64_extend_i32_u(H)) {
		bO = bO << 1
		goto cx
	}
	iS = *(*int32)(unsafe.Add(a, _consts[14]))
	iT = *(*int32)(unsafe.Add(a, uint32(e)+72))
	aO = iT
	aP = iS
	ab = bO
	goto aL
cu:
	iR = *(*int32)(unsafe.Add(a, uint32(e)+72))
	f6 = iR
	c2 = at
	f7 = 0
	goto aU
cv:
	f2 = bH
	goto cw
aM:
	f3 = iU
	goto aN
aO:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(s == 7) != 0 {
		goto cy
	}
	cN = aP
cz:
	iY = m.G1
	if cN != 0 {
		goto cA
	}
	f4 = 1
cB:
	if f4 == 0 {
		c3 = ab
		goto s
	}
	cO = cN
	goto aP
cy:
	m.StepsLeft = b - 1
	iW = Fn2190(m)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == 1 {
		N = bD
		O = e
		P = aO
		Q = aP
		R = H
		S = p
		T = bG
		U = cL
		W = ab
		V = 7
		goto b
	}
	cN = iW
	goto cz
cA:
	f4 = iY
	goto cB
aQ:
	m.StepsLeft = b - 1
	i0 = Fn2197(m, aO, ab)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		N = bD
		O = e
		P = aO
		Q = cO
		R = H
		S = p
		T = bG
		U = cL
		W = ab
		V = 8
		goto b
	}
	bI = i0
	goto aR
aS:
	f5 = cO
	goto aT
aV:
	if H != 0 {
		goto cC
	}
cD:
	i5 = *(*int32)(unsafe.Add(a, uint32(e)+76))
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = H + i5
	c4 = c2
	goto t
cC:
	base.MemoryCopy(m, f6+f7, bG, H)
	goto cD
aW:
	*(*int32)(unsafe.Add(a, uint32(bD)+44)) = 7
	goto aX
aY:
	I = e + 88
	cP = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if 0 <= cP {
		goto cE
	}
	f8 = 255
	f9 = cP & f8
	ga = int32(*(*int8)(unsafe.Add(a, uint32(p)+1)))
	cQ = ga & f8
	if 0 <= ga {
		goto cF
	}
	gb = int32(*(*int8)(unsafe.Add(a, uint32(p)+2)))
	aQ = (gb&127 | f9<<14) & 2080895
	if 0 <= gb {
		goto cG
	}
	gc = int32(*(*int8)(unsafe.Add(a, uint32(p)+3)))
	bJ = (cQ<<14 | gc&127) & 2080895
	if 0 <= gc {
		goto cH
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	cR = gd | aQ<<14
	ge = base.I32_extend8_s(gd)
	if 0 <= ge {
		goto cI
	}
	gf = int32(*(*int8)(unsafe.Add(a, uint32(p)+5)))
	cS = gf&255 | bJ<<14
	bK = bJ | aQ<<7
	if 0 <= gf {
		goto cJ
	}
	gg = int32(*(*int8)(unsafe.Add(a, uint32(p)+6)))
	gh = gg&255 | cR<<14
	if 0 <= gg {
		goto cK
	}
	gj = int32(*(*int8)(unsafe.Add(a, uint32(p)+7)))
	gk = gj&255 | cS<<14
	gl = gh & 2080895
	if 0 <= gj {
		goto cL
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	gm = 15
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(gk<<8&532709120|(i8|gl<<(uint(gm)%32))) | base.I64_extend_i32_u(int32(uint32(ge)>>3)&gm|bK<<4)<<32
	J = 9
i:
	*(*int32)(unsafe.Add(a, uint32(au))) = 1
	gP = base.I64_extend_i32_u(J)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = gP
	gn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if gn == 0 {
		goto a
	}
	gp = gn
	gQ = gP
	goto aZ
cE:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(cP) & 255
	J = 1
	goto i
cF:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(f9<<7&16256 | cQ)
	J = 2
	goto i
cG:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(aQ | cQ<<7&16256)
	J = 3
	goto i
cH:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(bJ | aQ<<7)
	J = 4
	goto i
cI:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(cR|bJ<<7) | base.I64_extend_i32_u(int32(uint32(aQ)>>18))<<32
	J = 5
	goto i
cJ:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(cS|cR<<7&266354560) | base.I64_extend_i32_u(int32(uint32(bK)>>18))<<32
	J = 6
	goto i
cK:
	gi = 7
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(gh&-266354561|cS<<(uint(gi)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(bK)>>11))<<32
	J = gi
	goto i
cL:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(gk&-266354561|gl<<7) | base.I64_extend_i32_u(int32(uint32(bK)>>4))<<32
	J = 8
	goto i
a1:
	gR = 1
	*(*int64)(unsafe.Add(a, uint32(as)+24)) = aV + gR
	ja = *(*int32)(unsafe.Add(a, uint32(gq)))
	l = ja + base.I32_wrap_i64(aV)
	gr = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if gr < 0 {
		goto cM
	}
	cY = gr
cN:
	gL = 1
	*(*int32)(unsafe.Add(a, uint32(as)+96)) = int32(uint32(cY) >> (uint(gL) % 32))
	jd = cY & gL
	*(*uint8)(unsafe.Add(a, uint32(as)+100)) = uint8(jd)
	goto a
cM:
	*(*int64)(unsafe.Add(a, uint32(as)+24)) = aV
	gs = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	cT = gs & 255
	if 0 <= gs {
		bN = cT
		bP = gR
		goto r
	}
	gt = int32(*(*int8)(unsafe.Add(a, uint32(l)+1)))
	gu = gt & 255
	if 0 <= gt {
		goto cO
	}
	gv = int32(*(*int8)(unsafe.Add(a, uint32(l)+2)))
	if 0 <= gv {
		goto cP
	}
	K = g + 24
	cU = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if 0 <= cU {
		goto cQ
	}
	gw = 255
	gx = cU & gw
	gy = int32(*(*int8)(unsafe.Add(a, uint32(l)+1)))
	cV = gy & gw
	if 0 <= gy {
		goto cR
	}
	gz = int32(*(*int8)(unsafe.Add(a, uint32(l)+2)))
	aR = (gz&127 | gx<<14) & 2080895
	if 0 <= gz {
		goto cS
	}
	gA = int32(*(*int8)(unsafe.Add(a, uint32(l)+3)))
	bL = (cV<<14 | gA&127) & 2080895
	if 0 <= gA {
		goto cT
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	cW = gB | aR<<14
	gC = base.I32_extend8_s(gB)
	if 0 <= gC {
		goto cU
	}
	gD = int32(*(*int8)(unsafe.Add(a, uint32(l)+5)))
	cX = gD&255 | bL<<14
	bM = bL | aR<<7
	if 0 <= gD {
		goto cV
	}
	gE = int32(*(*int8)(unsafe.Add(a, uint32(l)+6)))
	gF = gE&255 | cW<<14
	if 0 <= gE {
		goto cW
	}
	gH = int32(*(*int8)(unsafe.Add(a, uint32(l)+7)))
	gI = gH&255 | cX<<14
	gJ = gF & 2080895
	if 0 <= gH {
		goto cX
	}
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	gK = 15
	*(*int64)(unsafe.Add(a, uint32(K))) = base.I64_extend_i32_u(gI<<8&532709120|(jb|gJ<<(uint(gK)%32))) | base.I64_extend_i32_u(int32(uint32(gC)>>3)&gK|bM<<4)<<32
	L = 9
j:
	jc = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bN = jc & 2147483647
	bP = base.I64_extend_i32_u(L)
r:
	*(*int64)(unsafe.Add(a, uint32(as)+24)) = aV + bP
	cY = bN
	goto cN
cO:
	bN = gu | cT<<7&16256
	bP = 2
	goto r
cP:
	bN = gv | (gu<<7&16256 | cT<<14&2080768)
	bP = 3
	goto r
cQ:
	*(*int64)(unsafe.Add(a, uint32(K))) = base.I64_extend_i32_u(cU) & 255
	L = 1
	goto j
cR:
	*(*int64)(unsafe.Add(a, uint32(K))) = base.I64_extend_i32_u(gx<<7&16256 | cV)
	L = 2
	goto j
cS:
	*(*int64)(unsafe.Add(a, uint32(K))) = base.I64_extend_i32_u(aR | cV<<7&16256)
	L = 3
	goto j
cT:
	*(*int64)(unsafe.Add(a, uint32(K))) = base.I64_extend_i32_u(bL | aR<<7)
	L = 4
	goto j
cU:
	*(*int64)(unsafe.Add(a, uint32(K))) = base.I64_extend_i32_u(cW|bL<<7) | base.I64_extend_i32_u(int32(uint32(aR)>>18))<<32
	L = 5
	goto j
cV:
	*(*int64)(unsafe.Add(a, uint32(K))) = base.I64_extend_i32_u(cX|cW<<7&266354560) | base.I64_extend_i32_u(int32(uint32(bM)>>18))<<32
	L = 6
	goto j
cW:
	gG = 7
	*(*int64)(unsafe.Add(a, uint32(K))) = base.I64_extend_i32_u(gF&-266354561|cX<<(uint(gG)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(bM)>>11))<<32
	L = gG
	goto j
cX:
	*(*int64)(unsafe.Add(a, uint32(K))) = base.I64_extend_i32_u(gI&-266354561|gJ<<7) | base.I64_extend_i32_u(int32(uint32(bM)>>4))<<32
	L = 8
	goto j
a2:
	m.G0 = g + 32
	goto a3
}
func Fn4166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, fg, fh, fi, fj, fk, f, fl, fm, fn, fo, fp, fq, fr, fs, ft int32
	var fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, aM, a9, c, r, ag, av int32
	var c5, c6, aN, aw, ax, bR, c7, ba, ay, aO, az, aA, aB, fE, fF, fG int32
	var fH, fI, fJ, fK, s, fL, fM, c8, bb, k, fN, bc, bS, bT, bU, c9 int32
	var da, db, fO, fP, bd, be, aC, bV, bW, fQ, dc, fR, fS, dd, fT, bX int32
	var fU, fV, h, d, bf, bY, bg, fW, de, fX, df, fY, fZ, f0, f1, bh int32
	var bi, i, f2, f3, f4, ah, f5, dg, f6, f7, dh, di, f8, bj, bZ, b0 int32
	var x, f9, b1, dj, dk, dl, dm, t, u, v, w, dn, b2, aD, n, ai int32
	var bk, o, ga, gb, b3, b4, gc, do, W, b5, b6, b7, dp, X, dq, dr int32
	var b8, bl, b9, gd, ge, ds, dt, du, ca, bm, aE, dv, cb, cc, dw, dx int32
	var gf, cd, ce, gg, Y, bn, bo, aP, cf, gh, gi, gj, aF, gk, dy, dz int32
	var cg, gl, gm, ch, ci, dA, cj, ck, cl, cm, cn, gn, aj, ak, al, am int32
	var an, ao, Z, ap, aq, ar, as, gp, dB, dC, aQ, aG, aa, aR, aS, co int32
	var aT, aU, aV, aW, gq, dD, cp, gr, aX, cq, cr, gs, dE, y, cs, ct int32
	var gt, dF, aH, cu, dG, dH, cv, cw, cx, gu, gv, dI, dJ, cy, dK, cz int32
	var dL, gw, gx, dM, dN, aY, dO, dP, dQ, cA, dR, dS, dT, bp, cB, gy int32
	var dU, dV, dW, dX, dY, cC, cD, cE, cF, cG, gz, gA, gB, ab, aZ, a0 int32
	var e, l, z, at, p, a1, ac, ad, ae, gC, dZ, gD, bq, d0, d1, cH int32
	var d2, cI, aI, br, A, gE, d3, bs, gF, gG, gH, d4, gI, cJ, d5, aJ int32
	var aK, d6, cK, d7, d8, d9, ea, cL, bt, eb, ec, ed, ee, cM, cN, ef int32
	var eg, eh, cO, cP, ei, ej, au, ek, el, em, en, bu, cQ, bv, eo, ep int32
	var eq, er, bw, es, et, eu, ev, ew, ex, cR, bx, a2, by, aL, gJ, gK int32
	var gL, gM, bz, bA, bB, cS, bC, ey, ez, a3, eA, gN, eB, eC, eD, eE int32
	var eF, cT, eG, eH, eI, eJ, eK, eL, bD, bE, bF, bG, a4, a5, gO, cU int32
	var eM, cV, cW, gP, eN, bH, eO, gQ, bI, bJ, bK, a6, a7, bL, gR, gS int32
	var gT, bM, bN, gU, eP, cX, cY, cZ, bO, c0, eQ, eR, c1, gV, gW, gX int32
	var B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, T, gY, gZ, g0, g1, g2, g3, g, g4, g5, g6 int32
	var c2, g7, U, q, eS, g8, eT, g9, ha, eU, bP, hb, hc, eV, hd, he int64
	var eW, hf, eX, eY, eZ, hg, e0, hh, e1, e2, hi, e3, hj, hk, e4, bQ int64
	var hl, hm, e5, hn, ho, e6, hp, c3, e7, e8, hq, e9, hr, fa, fb, af int64
	var fc, fd, fe, hs, c4, ht, ff, hu, hv, a8, V int64
	j = 0
	c2 = 0
	fg = m.G1
	if fg == 2 {
		goto p
	}
	aM = l0
	a9 = l1
	c = l2
	r = l3
	ag = l4
	av = l5
	c5 = j
	c6 = j
	aN = j
	aw = j
	ax = j
	U = c2
	bR = j
	c7 = j
	ba = j
	ay = j
	aO = j
	az = j
	aA = j
	aB = j
q:
	fE = m.G1
	if fE == 2 {
		goto r
	}
	s = j
s:
	fL = m.G1
	if fL == 0 {
		goto t
	}
	bb = c6
	k = c7
u:
	fN = m.G1
	if fN == 0 {
		goto v
	}
	bd = aM
	be = a9
	aC = c5
	bV = bb
	bW = bR
w:
	fQ = m.G1
	dc = 0
	if base.B2i32(fQ == dc)|base.B2i32(s == dc) != 0 {
		goto x
	}
	dd = bd
y:
	fT = m.G1
	if fT == 0 {
		goto z
	}
	h = dd
	d = be
	bf = aC
	bY = bV
	bg = bW
A:
	fW = m.G1
	if ag != 0 {
		goto B
	}
	de = 1
C:
	if de != 0 {
		goto D
	}
E:
	f0 = m.G1
	if f0 == 0 {
		goto F
	}
	bh = ag
	bi = bY
	i = ba
G:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(s == 2) != 0 {
		goto H
	}
	ah = bf
I:
	f5 = m.G1
	if f5 == 0 {
		goto J
	}
	bj = bh
	bZ = bi
	b0 = aN
	x = aO
K:
	f9 = m.G1
	if f9 == 0 {
		goto L
	}
	dl = bj
	dm = bg
	t = ay
	u = az
	v = aA
	w = aB
M:
	dn = dl
	b2 = ah
	aD = bZ
	n = b0
	ai = aw
	bk = ax
	o = dm
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ga = m.G1
	if ga == 0 {
		goto O
	}
	Y = dn
	bn = b2
	bo = aD
	aP = ai
	cf = bk
P:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(s == 3) != 0 {
		goto Q
	}
	aF = bn
R:
	gk = m.G1
	if gk == 0 {
		goto S
	}
	cj = aF
	ck = bo
	cl = n
	cm = cf
	cn = o
T:
	gn = m.G1
	if gn == 0 {
		dC = Y
		aQ = cj
		aG = ck
		aa = cl
		aR = aP
		aS = cm
		co = cn
		aT = t
		aU = u
		aV = v
		aW = w
		goto U
	}
	aj = Y
	ak = cj
	al = ck
	am = cl
	an = aP
	ao = cm
	Z = cn
	ap = t
	aq = u
	ar = v
	as = w
b:
	gp = m.G1
	if Z != 0 {
		goto V
	}
	dB = 1
W:
	if dB == 0 {
		ab = r
		aZ = aj
		a0 = ak
		e = al
		l = am
		z = an
		at = ao
		p = Z
		a1 = ap
		ac = aq
		ad = ar
		ae = as
		goto d
	}
	dC = aj
	aQ = ak
	aG = al
	aa = am
	aR = an
	aS = ao
	co = Z
	aT = ap
	aU = aq
	aV = ar
	aW = as
U:
	gq = m.G1
	if gq == 0 {
		goto X
	}
	cC = r
	cD = dC
	cE = aQ
	cF = aG
	cG = co
Y:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(s == 4) != 0 {
		goto Z
	}
aa:
	gB = m.G1
	if gB == 0 {
		goto c
	}
	ab = cC
	aZ = cD
	a0 = cE
	e = cF
	l = aa
	z = aR
	at = aS
	p = cG
	a1 = aT
	ac = aU
	ad = aV
	ae = aW
d:
	gC = m.G1
	if gC == 0 {
		goto ab
	}
	cI = aZ
	aI = a0
	br = at
	A = a1
ac:
	gE = m.G1
	if gE == 0 {
		goto ad
	}
	bs = cI
ae:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(s == 5) != 0 {
		goto af
	}
ag:
	gH = m.G1
	if gH == 0 {
		bD = bs
		bE = aI
		bF = l
		bG = z
		a4 = br
		a8 = U
		a5 = i
		goto e
	}
	d4 = bs
ah:
	gI = m.G1
	if gI == 0 {
		goto ai
	}
	cR = d4
	bx = aI
	a2 = l
	by = z
	aL = br
	af = U
aj:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(s == 6) != 0 {
		goto ak
	}
al:
	gL = m.G1
	if gL == 0 {
		goto am
	}
	eG = cR
	eH = bx
	eI = a2
	eJ = by
	eK = aL
	eL = i
an:
	bD = eG
	bE = eH
	bF = eI
	bG = eJ
	a4 = eK
	a8 = af
	a5 = eL
e:
	gO = m.G1
	if gO == 0 {
		goto ao
	}
	bI = c
	bJ = ab
	bK = bD
	a6 = bE
	a7 = bF
	bL = bG
ap:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(s == 7) != 0 {
		goto aq
	}
ar:
	gT = m.G1
	if gT == 0 {
		goto as
	}
	c0 = bI
	eQ = a6
	eR = e
	c1 = a7
at:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(s == 8) != 0 {
		goto au
	}
c:
	gX = m.G1
	if gX == 0 {
		goto av
	}
aw:
	m.StepsLeft = b
	return
p:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 84
	fk = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(f)))
	fm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fp = *(*int32)(unsafe.Add(a, uint32(f)+20))
	fq = *(*int32)(unsafe.Add(a, uint32(f)+24))
	fr = *(*int32)(unsafe.Add(a, uint32(f)+28))
	fs = *(*int32)(unsafe.Add(a, uint32(f)+32))
	ft = *(*int32)(unsafe.Add(a, uint32(f)+36))
	fu = *(*int32)(unsafe.Add(a, uint32(f)+40))
	g7 = *(*int64)(unsafe.Add(a, uint32(f)+44))
	fv = *(*int32)(unsafe.Add(a, uint32(f)+52))
	fw = *(*int32)(unsafe.Add(a, uint32(f)+56))
	fx = *(*int32)(unsafe.Add(a, uint32(f)+60))
	fy = *(*int32)(unsafe.Add(a, uint32(f)+64))
	fz = *(*int32)(unsafe.Add(a, uint32(f)+68))
	fA = *(*int32)(unsafe.Add(a, uint32(f)+72))
	fB = *(*int32)(unsafe.Add(a, uint32(f)+76))
	fC = *(*int32)(unsafe.Add(a, uint32(f)+80))
	fD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aM = fl
	a9 = fD
	c = fm
	r = fn
	ag = fo
	av = fp
	c5 = fq
	c6 = fr
	aN = fs
	aw = ft
	ax = fu
	U = g7
	bR = fv
	c7 = fw
	ba = fx
	ay = fy
	aO = fz
	az = fA
	aA = fB
	aB = fC
	goto q
a:
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = T
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 4
	g3 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = av
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = K
	*(*int64)(unsafe.Add(a, uint32(g)+44)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = S
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 84
	m.StepsLeft = b
	return
r:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	s = fK
	goto s
t:
	fM = m.G0
	c8 = fM - 16
	m.G0 = c8
	bb = base.B2i32(c == 0)
	k = c8
	goto u
v:
	if bb == 0 {
		goto ax
	}
	c9 = bb
	da = bR
ay:
	db = aM + 24
	fO = *(*int32)(unsafe.Add(a, uint32(db)))
	if fO == 0 {
		goto c
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	bd = fP
	be = k + 8
	aC = db
	bV = c9
	bW = da
	goto w
ax:
	bc = c<<2 + a9 - 4
	bS = c
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bc)))
	if bT != 0 {
		h = aM
		d = a9
		bf = bc
		bY = bS
		bg = bT
		goto A
	}
	bU = bS - 1
	if bU != 0 {
		bc = bc - 4
		bS = bU
		goto az
	}
	c9 = bU
	da = bT
	goto ay
x:
	m.StepsLeft = b - 1
	fR = Fn4156(m, bd, ag, be)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		B = bd
		C = be
		D = c
		E = r
		F = ag
		G = aC
		H = bV
		I = aN
		J = aw
		K = ax
		V = U
		L = bW
		N = ba
		O = ay
		P = aO
		Q = az
		R = aA
		S = aB
		T = 0
		goto a
	}
	dd = fR
	goto y
z:
	bX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bX != 0 {
		goto aA
	}
aB:
	fV = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bX + fV
	goto c
aA:
	fU = *(*int32)(unsafe.Add(a, uint32(aC)))
	base.MemoryFill(m, fU, int32(48), bX)
	goto aB
B:
	de = fW
	goto C
D:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(s == 1) != 0 {
		goto aC
	}
aD:
	fZ = m.G1
	if fZ == 0 {
		goto c
	}
	goto E
aC:
	m.StepsLeft = b - 1
	Fn4239(m, h, d, c, av)
	a = m.M
	b = m.StepsLeft
	df = 1
	fY = m.G1
	if fY == df {
		B = h
		C = d
		D = c
		E = r
		F = ag
		G = bf
		H = bY
		I = aN
		J = aw
		K = ax
		V = U
		L = bg
		N = ba
		O = ay
		P = aO
		Q = az
		R = aA
		S = aB
		T = df
		goto a
	}
	goto aD
F:
	f1 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	bh = k + 12
	bi = f1
	i = ag - 1
	goto G
H:
	m.StepsLeft = b - 1
	f3 = Fn4156(m, bi, i, bh)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		B = h
		C = d
		D = c
		E = r
		F = bh
		G = bf
		H = bi
		I = aN
		J = aw
		K = ax
		V = U
		L = bg
		N = i
		O = ay
		P = aO
		Q = az
		R = aA
		S = aB
		T = 2
		goto a
	}
	ah = f3
	goto I
J:
	dg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if dg&16384 != 0 {
		goto aE
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	f7 = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	dh = f6
	di = f7
aF:
	f8 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bj = base.B2i32(0 < i)
	bZ = di
	b0 = dh
	x = f8
	goto K
aE:
	dh = ah + 12
	di = int32(uint32(dg)>>15) & 511
	goto aF
L:
	if bj != 0 {
		b1 = 4
		dj = c << 2
		dk = dj - b1
		dl = dj
		dm = i
		t = h + b1
		u = d - b1
		v = dk
		w = dk + d
		goto M
	}
	aj = bj
	ak = ah
	al = bZ
	am = b0
	an = aw
	ao = ax
	Z = i
	ap = ay
	aq = az
	ar = aA
	as = aB
	goto b
O:
	if uint32(c) < uint32(aD) {
		cd = ai
		ce = bk
		goto f
	}
	gb = base.B2i32(c != aD)
	if c != aD {
		ab = r
		aZ = gb
		a0 = b2
		e = aD
		l = n
		z = ai
		at = bk
		p = o
		a1 = t
		ac = u
		ad = v
		ae = w
		goto d
	}
	b3 = w
	b4 = c
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gc = *(*int32)(unsafe.Add(a, uint32(b3)))
	if gc != 0 {
		W = b4
		goto aH
	}
	do = b4 - 1
	if do != 0 {
		b3 = b3 - 4
		b4 = do
		goto aG
	}
	W = 0
aH:
	b5 = c
	b6 = n + v
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if b7 != 0 {
		X = b5
		goto aJ
	}
	dp = b5 - 1
	if dp != 0 {
		b5 = dp
		b6 = b6 - 4
		goto aI
	}
	X = 0
aJ:
	if uint32(W) < uint32(X) {
		cd = ai
		ce = b7
		goto f
	}
	dq = base.B2i32(uint32(W) <= uint32(X))
	if dq == 0 {
		goto aK
	}
	if W == 0 {
		goto aL
	}
	dr = 2
	b8 = u + W<<(uint(dr)%32)
	bl = X<<(uint(dr)%32) + n - 4
	b9 = 0
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = *(*int32)(unsafe.Add(a, uint32(b8)))
	ge = *(*int32)(unsafe.Add(a, uint32(bl)))
	if gd != ge {
		bm = bl
		aE = b9
		goto h
	}
	ds = 4
	dt = b8 - ds
	du = bl - ds
	ca = b9 + 1
	if ca != W {
		b8 = dt
		bl = du
		b9 = ca
		goto aM
	}
	aj = X
	ak = dt
	al = c
	am = n
	an = du
	ao = ca
	Z = o
	ap = t
	aq = u
	ar = v
	as = w
	goto b
f:
	gg = *(*int32)(unsafe.Add(a, uint32(t)))
	Y = o - 1
	bn = k + 12
	bo = gg
	aP = cd
	cf = ce
	goto P
aK:
	aj = X
	ak = dq
	al = c
	am = n
	an = ai
	ao = b7
	Z = o
	ap = t
	aq = u
	ar = v
	as = w
	goto b
h:
	dv = base.B2i32(W != aE)
	if dv == 0 {
		goto aN
	}
	cb = 2
	cc = (aE ^ -1) << (uint(cb) % 32)
	dw = *(*int32)(unsafe.Add(a, uint32(cc+(W<<(uint(cb)%32)+d))))
	dx = *(*int32)(unsafe.Add(a, uint32(cc+(n+X<<(uint(cb)%32)))))
	gf = base.B2i32(uint32(dw) < uint32(dx))
	if uint32(dw) < uint32(dx) {
		cd = bm
		ce = aE
		goto f
	}
	aj = gf
	ak = cc
	al = c
	am = n
	an = bm
	ao = aE
	Z = o
	ap = t
	aq = u
	ar = v
	as = w
	goto b
aL:
	bm = ai
	aE = 0
	goto h
aN:
	aj = X
	ak = dv
	al = c
	am = n
	an = bm
	ao = aE
	Z = o
	ap = t
	aq = u
	ar = v
	as = w
	goto b
Q:
	m.StepsLeft = b - 1
	gi = Fn4156(m, bo, Y, bn)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		B = h
		C = d
		D = c
		E = r
		F = Y
		G = bn
		H = bo
		I = n
		J = aP
		K = cf
		V = U
		L = o
		N = i
		O = t
		P = x
		Q = u
		R = v
		S = w
		T = 3
		goto a
	}
	aF = gi
	goto R
S:
	dy = *(*int32)(unsafe.Add(a, uint32(aF)))
	dz = 0
	cg = base.B2i32(dy&16384 == dz)
	if cg == dz {
		goto aO
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aF+16)))
	gm = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	ch = gl
	ci = gm
aP:
	dA = base.B2i32(1 < o)
	if 1 < o {
		dn = Y
		b2 = dA
		aD = ci
		n = ch
		ai = aP
		bk = cg
		o = Y
		goto N
	}
	cj = dA
	ck = ci
	cl = ch
	cm = cg
	cn = Y
	goto T
aO:
	ch = aF + 12
	ci = int32(uint32(dy)>>15) & 511
	goto aP
V:
	dB = gp
	goto W
X:
	dD = base.B2i32(uint32(c) < uint32(aG))
	if dD == 0 {
		goto aQ
	}
	dP = dD
	dQ = co
aR:
	cA = *(*int32)(unsafe.Add(a, uint32(h+24)))
	dR = 0
	dS = base.B2i32(cA == dR)
	if dS == dR {
		goto aS
	}
	dV = dS
	dW = dP
	dX = aQ
	dY = cA
aT:
	cC = dV
	cD = dW
	cE = dX
	cF = dY
	cG = dQ
	goto Y
aQ:
	cp = 0
	gr = base.B2i32(c != aG)
	if c != aG {
		ab = r
		aZ = gr
		a0 = aQ
		e = aG
		l = aa
		z = aR
		at = aS
		p = cp
		a1 = aT
		ac = aU
		ad = aV
		ae = aW
		goto d
	}
	aX = 0
	if c == aX {
		y = aX
		goto i
	}
	cq = c
	cr = c<<2 + d - 4
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gs = *(*int32)(unsafe.Add(a, uint32(cr)))
	if gs != 0 {
		y = cq
		goto i
	}
	dE = cq - 1
	if dE != 0 {
		cq = dE
		cr = cr - 4
		goto aU
	}
	y = 0
i:
	if c == 0 {
		aH = aX
		goto j
	}
	cs = c
	ct = c<<2 + aa - 4
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gt = *(*int32)(unsafe.Add(a, uint32(ct)))
	if gt != 0 {
		goto aW
	}
	dF = cs - 1
	if dF != 0 {
		cs = dF
		ct = ct - 4
		goto aV
	}
	aH = aX
j:
	if uint32(y) < uint32(aH) {
		goto aX
	}
	if uint32(aH) < uint32(y) {
		goto aY
	}
	cu = 0
	if y == cu {
		cy = cu
		goto k
	}
	dG = 2
	dH = 4
	cv = cu
	cw = aH<<(uint(dG)%32) + aa - dH
	cx = y<<(uint(dG)%32) + d - dH
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gu = *(*int32)(unsafe.Add(a, uint32(cx)))
	gv = *(*int32)(unsafe.Add(a, uint32(cw)))
	if gu != gv {
		cy = cv
		goto k
	}
	dI = 4
	dJ = cv + 1
	if y != dJ {
		cv = dJ
		cw = cw - dI
		cx = cx - dI
		goto aZ
	}
	aY = 0
g:
	dO = base.B2i32(0 <= aY)
	if 0 <= aY {
		ab = r
		aZ = dO
		a0 = aQ
		e = c
		l = aa
		z = aR
		at = aS
		p = cp
		a1 = aT
		ac = aU
		ad = aV
		ae = aW
		goto d
	}
	dP = dO
	dQ = cp
	goto aR
aW:
	aH = cs
	goto j
aX:
	aY = -1
	goto g
aY:
	aY = 1
	goto g
k:
	if cy != y {
		goto a0
	}
	dN = aX
a1:
	aY = dN
	goto g
a0:
	dK = -1
	cz = 2
	dL = (cy ^ dK) << (uint(cz) % 32)
	gw = *(*int32)(unsafe.Add(a, uint32(dL+(d+y<<(uint(cz)%32)))))
	gx = *(*int32)(unsafe.Add(a, uint32(aa+aH<<(uint(cz)%32)+dL)))
	if uint32(gw) < uint32(gx) {
		goto a2
	}
	dM = 1
a3:
	dN = dM
	goto a1
a2:
	dM = dK
	goto a3
aS:
	dT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bp = x<<1 - dT
	if bp != 0 {
		goto a4
	}
a5:
	cB = h + 24
	gy = *(*int32)(unsafe.Add(a, uint32(cB)))
	dU = bp + gy
	*(*int32)(unsafe.Add(a, uint32(cB))) = dU
	dV = dU
	dW = dT
	dX = bp
	dY = cB
	goto aT
a4:
	base.MemoryFill(m, cA, int32(48), bp)
	goto a5
Z:
	m.StepsLeft = b - 1
	Fn4239(m, h, d, c, av)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		B = h
		C = d
		D = c
		E = cC
		F = cD
		G = cE
		H = cF
		I = aa
		J = aR
		K = aS
		V = U
		L = cG
		N = i
		O = aT
		P = x
		Q = aU
		R = aV
		S = aW
		T = 4
		goto a
	}
	goto aa
ab:
	if p == i {
		cH = at
		goto l
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if dZ == 0 {
		cH = at
		goto l
	}
	gD = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bq = (x - gD) << 1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bq
	if bq != 0 {
		goto a6
	}
a7:
	d0 = h + 24
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d1 + bq
	cH = d1
l:
	d2 = *(*int32)(unsafe.Add(a, uint32(l+e<<2-4)))
	cI = d2
	aI = base.I32_clz(d2)
	br = cH
	A = c + 1
	goto ac
a6:
	base.MemoryFill(m, dZ, int32(48), bq)
	goto a7
ad:
	if aI != 0 {
		d4 = cI
		goto ah
	}
	d3 = c<<2 + d
	*(*int32)(unsafe.Add(a, uint32(d3))) = 0
	bs = d3
	goto ae
af:
	m.StepsLeft = b - 1
	Fn4129(m, d, A, l, e)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		B = h
		C = d
		D = c
		E = ab
		F = bs
		G = aI
		H = e
		I = l
		J = z
		K = br
		V = U
		L = p
		N = i
		O = A
		P = x
		Q = ac
		R = ad
		S = ae
		T = 5
		goto a
	}
	goto ag
ai:
	cJ = A<<2 + d
	q = base.I64_extend_i32_u(aI)
	if e == 0 {
		cO = l
		cP = z
		goto m
	}
	d5 = e & 3
	if uint32(e) < 4 {
		goto a8
	}
	aJ = cJ
	eS = c2
	aK = l
	d6 = e & -4
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g8 = int64(*(*uint32)(unsafe.Add(a, uint32(aK))))
	eT = g8 << (uint(q) % 64)
	g9 = eT | eS
	*(*uint32)(unsafe.Add(a, uint32(aJ))) = uint32(g9)
	cK = 4
	ha = int64(*(*uint32)(unsafe.Add(a, uint32(aK+cK))))
	eU = ha << (uint(q) % 64)
	bP = 32
	hb = eU | int64(uint64(eT)>>(uint(bP)%64))
	*(*uint32)(unsafe.Add(a, uint32(aJ+cK))) = uint32(hb)
	d7 = 8
	hc = int64(*(*uint32)(unsafe.Add(a, uint32(aK+d7))))
	eV = hc << (uint(q) % 64)
	hd = eV | int64(uint64(eU)>>(uint(bP)%64))
	*(*uint32)(unsafe.Add(a, uint32(aJ+d7))) = uint32(hd)
	d8 = 12
	he = int64(*(*uint32)(unsafe.Add(a, uint32(aK+d8))))
	eW = he << (uint(q) % 64)
	hf = eW | int64(uint64(eV)>>(uint(bP)%64))
	*(*uint32)(unsafe.Add(a, uint32(aJ+d8))) = uint32(hf)
	d9 = 16
	ea = aJ + d9
	cL = aK + d9
	eX = int64(uint64(eW) >> (uint(bP) % 64))
	bt = d6 - cK
	if bt != 0 {
		aJ = ea
		eS = eX
		aK = cL
		d6 = bt
		goto a9
	}
	if d5 == 0 {
		cO = cL
		cP = bt
		goto m
	}
	eb = ea
	eY = eX
	ec = cL
	ed = bt
ba:
	ee = d5
	cM = eb
	eZ = eY
	cN = ec
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hg = int64(*(*uint32)(unsafe.Add(a, uint32(cN))))
	e0 = hg << (uint(q) % 64)
	hh = e0 | eZ
	*(*uint32)(unsafe.Add(a, uint32(cM))) = uint32(hh)
	ef = 4
	eg = cN + ef
	eh = ee - 1
	if eh != 0 {
		ee = eh
		cM = cM + ef
		eZ = int64(uint64(e0) >> 32)
		cN = eg
		goto bb
	}
	cO = eg
	cP = ed
m:
	ei = 3
	ej = c & ei
	e1 = 0
	if uint32(ei) <= uint32(c-1) {
		goto bc
	}
	eo = d
	e7 = e1
	ep = cO
	eq = cP
bd:
	er = ej
	bw = eo
	e8 = e7
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = int64(*(*uint32)(unsafe.Add(a, uint32(bw))))
	e9 = hq << (uint(q) % 64)
	hr = e9 | e8
	*(*uint32)(unsafe.Add(a, uint32(bw))) = uint32(hr)
	es = bw + 4
	fa = int64(uint64(e9) >> 32)
	et = er - 1
	if et != 0 {
		er = et
		bw = es
		e8 = fa
		goto be
	}
	eu = es
	fb = fa
	ev = ep
	ew = eq
bf:
	ex = c<<2 + d
	*(*uint32)(unsafe.Add(a, uint32(ex))) = uint32(fb)
	cR = ex
	bx = eu
	a2 = ev
	by = ew
	aL = cJ
	af = q
	goto aj
a8:
	eb = cJ
	eY = c2
	ec = l
	ed = z
	goto ba
bc:
	au = d
	e2 = e1
	ek = c & -4
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hi = int64(*(*uint32)(unsafe.Add(a, uint32(au))))
	e3 = hi << (uint(q) % 64)
	hj = e3 | e2
	*(*uint32)(unsafe.Add(a, uint32(au))) = uint32(hj)
	el = 4
	em = au + el
	hk = int64(*(*uint32)(unsafe.Add(a, uint32(em))))
	e4 = hk << (uint(q) % 64)
	bQ = 32
	hl = e4 | int64(uint64(e3)>>(uint(bQ)%64))
	*(*uint32)(unsafe.Add(a, uint32(em))) = uint32(hl)
	en = au + 8
	hm = int64(*(*uint32)(unsafe.Add(a, uint32(en))))
	e5 = hm << (uint(q) % 64)
	hn = e5 | int64(uint64(e4)>>(uint(bQ)%64))
	*(*uint32)(unsafe.Add(a, uint32(en))) = uint32(hn)
	bu = au + 12
	ho = int64(*(*uint32)(unsafe.Add(a, uint32(bu))))
	e6 = ho << (uint(q) % 64)
	hp = e6 | int64(uint64(e5)>>(uint(bQ)%64))
	*(*uint32)(unsafe.Add(a, uint32(bu))) = uint32(hp)
	cQ = au + 16
	c3 = int64(uint64(e6) >> (uint(bQ) % 64))
	bv = ek - el
	if bv != 0 {
		au = cQ
		e2 = c3
		ek = bv
		goto bg
	}
	if ej == 0 {
		eu = cQ
		fb = c3
		ev = bv
		ew = bu
		goto bf
	}
	eo = cQ
	e7 = c3
	ep = bv
	eq = bu
	goto bd
ak:
	m.StepsLeft = b - 1
	Fn4129(m, d, A, aL, e)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		B = h
		C = d
		D = c
		E = ab
		F = cR
		G = bx
		H = e
		I = a2
		J = by
		K = aL
		V = af
		L = p
		N = i
		O = A
		P = x
		Q = ac
		R = ad
		S = ae
		T = 6
		goto a
	}
	goto al
am:
	gM = base.B2i32(e == 0)
	if e == 0 {
		bD = gM
		bE = bx
		bF = a2
		bG = by
		a4 = aL
		a8 = af
		a5 = i
		goto e
	}
	bz = e<<2 + d
	if e == 1 {
		goto bh
	}
	bA = e & 1
	bB = e & -2
	cS = 0
	bC = e<<2 + d - 4
	fc = 0
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = 32
	fe = int64(*(*uint32)(unsafe.Add(a, uint32(bC))))
	hs = int64(uint64(fc<<(uint(fd)%64)|fe) >> (uint(af) % 64))
	*(*uint32)(unsafe.Add(a, uint32(bC))) = uint32(hs)
	ey = 2
	ez = bz + (cS^1073741822)<<(uint(ey)%32)
	c4 = int64(*(*uint32)(unsafe.Add(a, uint32(ez))))
	ht = int64(uint64(fe<<(uint(fd)%64)|c4) >> (uint(af) % 64))
	*(*uint32)(unsafe.Add(a, uint32(ez))) = uint32(ht)
	a3 = cS + ey
	eA = base.B2i32(bB != a3)
	if bB != a3 {
		cS = a3
		bC = bC - 8
		fc = c4
		goto bi
	}
	gN = base.B2i32(bA == 0)
	if bA == 0 {
		bD = a3
		bE = gN
		bF = eA
		bG = bz
		a4 = bB
		a8 = af
		a5 = bA
		goto e
	}
	eB = a3
	ff = c4
	eC = eA
	eD = bB
	eE = bA
bj:
	eF = (eB ^ -1) << 2
	cT = bz + eF
	hu = int64(*(*uint32)(unsafe.Add(a, uint32(cT))))
	hv = int64(uint64(hu|ff<<32) >> (uint(af) % 64))
	*(*uint32)(unsafe.Add(a, uint32(cT))) = uint32(hv)
	eG = eF
	eH = cT
	eI = eC
	eJ = bz
	eK = eD
	eL = eE
	goto an
bh:
	eB = 0
	ff = 0
	eC = a2
	eD = aL
	eE = i
	goto bj
ao:
	cU = 0
	eM = A - e
	if eM == cU {
		bH = cU
		goto n
	}
	cV = eM
	cW = c<<2 + d
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gP = *(*int32)(unsafe.Add(a, uint32(cW)))
	if gP != 0 {
		bH = cV
		goto n
	}
	eN = cV - 1
	if eN != 0 {
		cV = eN
		cW = cW - 4
		goto bk
	}
	bH = 0
n:
	eO = c + ab
	gQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bI = eO - (bH + e)
	bJ = av + gQ
	bK = eO
	a6 = bH
	a7 = cU
	bL = e<<2 + d
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4166(m, h, bL, a6, bI, p, bJ)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		B = h
		C = d
		D = bI
		E = bJ
		F = bK
		G = a6
		H = e
		I = a7
		J = bL
		K = a4
		V = a8
		L = p
		N = a5
		O = A
		P = x
		Q = ac
		R = ad
		S = ae
		T = 7
		goto a
	}
	goto ar
as:
	if e == 0 {
		cY = a6
		cZ = e
		bO = a7
		goto o
	}
	bM = e<<2 + d - 4
	bN = e
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bM)))
	if gU != 0 {
		goto bm
	}
	eP = bM - 4
	cX = bN - 1
	if cX != 0 {
		bM = eP
		bN = cX
		goto bl
	}
	cY = eP
	cZ = cX
	bO = a7
o:
	c0 = bK - bO
	eQ = cY
	eR = cZ
	c1 = bO
	goto at
bm:
	cY = bM
	cZ = bN
	bO = bN
	goto o
au:
	m.StepsLeft = b - 1
	Fn4166(m, h, d, c1, c0, p, av)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		B = h
		C = d
		D = c0
		E = bJ
		F = bK
		G = eQ
		H = eR
		I = c1
		J = bL
		K = a4
		V = a8
		L = p
		N = a5
		O = A
		P = x
		Q = ac
		R = ad
		S = ae
		T = 8
		goto a
	}
	goto c
av:
	m.G0 = k + 16
	goto aw
}
func Fn5512(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, hS, hT, hU, hV, hW, E, hX, hY, hZ, h0, h1, h2, h3, h4, h5 int32
	var h6, h7, h8, h9, ia, ib, ic, ag, eG, cV, cW, eH, eI, cX, cY, cZ int32
	var c0, c1, c2, c3, c4, c5, c6, id, ie, ig, ih, ii, ij, ik, c7, il int32
	var im, eJ, c8, in, eK, bS, c9, da, io, eL, eM, eN, eO, eP, eQ, e int32
	var eR, ab, au, ah, h, c, eS, av, aO, aP, bT, f, aQ, aR, aS, aT int32
	var ip, db, iq, dc, ir, bU, eT, dd, eU, bV, de, df, is, eV, aU, it int32
	var iu, iv, iw, ix, aV, iy, iz, iA, iB, iC, bW, eW, eX, eY, eZ, iD int32
	var iE, iF, iG, iH, iI, iJ, bX, iK, iL, e0, e1, e2, dg, iM, iN, aW int32
	var aX, aY, bY, iO, e3, bZ, iP, e4, iQ, iR, aZ, iS, e5, aw, e6, iT int32
	var e7, b0, iU, iV, e8, iW, ax, iX, dh, iY, b1, iZ, i0, di, i1, i2 int32
	var e9, i3, dj, dk, dl, dm, i4, i5, i6, i7, i8, i9, a0, ja, jb, jc int32
	var fa, jd, d, je, fb, fc, fd, fe, A, ff, B, C, fg, fh, fi, F int32
	var H, I, g, O, J, jf, dn, jg, jh, ji, fj, do, P, b2, b3, jj int32
	var fk, fl, aa, ay, jk, jl, fm, dp, jm, fn, jn, jo, jp, jq, jr, fo int32
	var js, jt, b4, dq, ju, jv, jw, jx, jy, jz, jA, fp, jB, jC, jD, fq int32
	var fr, dr, fs, ft, ds, jE, fu, jF, jG, fv, jH, jI, jJ, jK, jL, jM int32
	var jN, jO, fw, jP, jQ, jR, fx, fy, jS, az, jT, fz, jU, jV, dt, fA int32
	var a1, a2, jW, b5, jX, b6, jY, jZ, j0, j1, j2, du, j3, j4, j5, a3 int32
	var fB, fC, j6, j7, j8, j9, ka, kb, kc, a4, kd, ke, fD, fE, ai, fF int32
	var a5, kf, kg, kh, fG, ki, kj, dv, kk, b7, kl, a6, km, kn, fH, ko int32
	var b8, kp, fI, kq, b9, kr, ks, kt, dw, ku, dx, kv, kw, kx, ca, cb int32
	var cc, ky, kz, kA, kB, kC, kD, dy, kE, kF, kG, fJ, kH, dz, kI, aj int32
	var a7, fK, kJ, fL, cd, kK, fM, kL, kM, kN, kO, kP, ce, kQ, kR, kS int32
	var kT, cf, dA, dB, fN, kU, kV, kW, kX, kY, kZ, k0, fO, k1, k2, dC int32
	var k3, fP, dD, k4, k5, fQ, k6, k7, k8, k9, la, lb, lc, cg, ld, le int32
	var lf, fR, lg, ch, lh, ac, ci, ad, li, lj, a8, lk, fS, ll, lm, ln int32
	var dE, lo, aA, lp, a9, lq, dF, lr, ls, lt, lu, lv, ba, lw, lx, ly int32
	var lz, lA, cj, dG, dH, dI, dJ, lB, lC, lD, lE, lF, lG, lH, lI, fT int32
	var fU, lJ, lK, fV, lL, lM, lN, lO, lP, lQ, lR, bb, lS, lT, lU, fW int32
	var lV, dK, lW, ck, lX, dL, lY, lZ, l1, l2, l3, fX, l4, l5, cl, fY int32
	var l6, l7, l8, l9, ma, mb, mc, fZ, md, f0, ak, f1, me, mf, mg, f2 int32
	var mh, mi, dM, mj, f3, mk, ml, mm, mn, mo, mp, mq, f4, mr, ms, mt int32
	var f5, mu, f6, mv, mw, cm, mx, cn, my, mz, mA, mB, mC, co, mD, mE int32
	var mF, mG, N, f7, f8, bc, mH, mI, mJ, mK, mL, mM, mN, aB, mO, mP int32
	var f9, ga, cp, dN, mQ, gb, dO, mR, gc, mS, mT, S, mU, cq, mV, cr int32
	var gd, ge, bd, dP, mW, mX, gf, mY, be, mZ, m0, m1, cs, ct, m2, m3 int32
	var m4, gg, al, aC, aD, aE, m5, m6, m7, cu, m8, m9, na, gh, nb, bf int32
	var bg, bh, bi, bj, nc, nd, ne, nf, ng, nh, cv, ni, nj, nk, gi, nl int32
	var dQ, nm, dR, am, dS, K, nn, gj, no, np, gk, dT, Q, nq, nr, bk int32
	var ns, nt, nu, nv, nw, nx, gl, ny, nz, dU, cw, nA, nB, nC, nD, nE int32
	var nF, nG, dV, nH, gm, nI, nJ, dW, nK, nL, gn, nM, gp, gq, nN, nO int32
	var nP, nQ, nR, nS, gr, nT, nU, nV, nW, nX, gs, nY, nZ, cx, n0, gt int32
	var n1, n2, n3, n4, n5, gu, n6, n7, cy, gv, n8, dX, n9, oa, ob, oc int32
	var od, oe, of, og, gw, oh, oi, dY, oj, gx, ok, ol, dZ, om, on, oo int32
	var op, oq, or, gy, os, ot, ou, gz, ov, ae, ow, gA, cz, d0, L, ox int32
	var gB, gC, cA, d1, af, oy, oz, cB, oA, aF, gD, oB, cC, d2, oC, oD int32
	var oE, oF, d3, oG, gE, gF, d4, d5, bl, oH, gG, gH, d6, cD, d7, T int32
	var oI, gI, oJ, bm, an, oK, gJ, oL, oM, cE, gK, oN, bn, cF, oO, oP int32
	var oQ, d8, bo, oR, gL, d9, oS, gM, oT, oU, gN, bp, cG, U, V, W int32
	var X, oV, oW, Y, oX, oY, oZ, aG, o0, o1, gO, bq, o2, gP, o3, o4 int32
	var o5, br, o6, o7, cH, gQ, o8, o9, pa, gR, cI, pb, gS, gT, pc, pd int32
	var ea, gU, bs, gV, pe, pf, cJ, pg, ph, pi, cK, pj, pk, pl, pm, pn int32
	var po, gW, pp, pq, bt, bu, pr, ps, pt, pu, pv, pw, px, eb, py, gX int32
	var pz, gY, gZ, pA, pB, ec, pC, cL, pD, pE, ed, pF, pG, g0, pH, g1 int32
	var pI, g2, g3, g4, pJ, pK, pL, pM, pN, pO, g5, pP, pQ, pR, ee, pS int32
	var ef, pT, eg, eh, ei, ej, ek, el, em, en, pU, pV, cM, pW, pX, pY int32
	var eo, aH, cN, bv, bw, bx, ep, by, bz, pZ, p0, g6, p1, eq, bA, bB int32
	var p2, p3, p4, er, p5, cO, p6, p7, p8, aI, cP, bC, ao, Z, es, ap int32
	var aJ, bD, et, aq, ar, as, at, p9, eu, R, bE, cQ, qa, g7, bF, g8 int32
	var bG, bH, bI, qb, g9, qc, ha, qd, qe, qf, qg, qh, hb, qi, qj, cR int32
	var ev, qk, ql, qm, qn, qo, qp, qq, hc, qr, qs, qt, hd, he, ew, hf int32
	var hg, ex, qu, hh, qv, qw, hi, qx, qy, qz, qA, qB, qC, qD, qE, hj int32
	var qF, qG, qH, hk, qI, aK, qJ, qK, qL, ey, qM, hl, hm, hn, ho, hp int32
	var qN, hq, qO, hr, hs, bJ, bK, aL, bL, bM, qP, aM, bN, aN, bO, bP int32
	var qQ, qR, ht, qS, ez, bQ, bR, qT, qU, qV, cS, qW, qX, qY, qZ, hu int32
	var hv, hw, hx, eA, hy, eB, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI int32
	var q0, cT, q1, q2, q3, q4, q5, eC, q6, q7, q8, cU, eD, hJ, q9, ra int32
	var rb, rc, rd, re, rf, hK, rg, rh, eE, ri, hL, hM, rj, rk, hN, rl int32
	var rm, rn, ro, rp, rq, rr, eF, rs, rt, ru, hO, rv, hP, hQ, hR, rw int32
	var i, j, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, rx, ry, rz, rA, rB, rC, G, rD, rE, rF int32
	_ = nL
	D = 0
	hS = m.G1
	if hS == 2 {
		goto I
	}
	ag = l0
	eG = D
	cV = D
	cW = D
	eH = D
	eI = D
	cX = D
	cY = D
	cZ = D
	c0 = D
	c1 = D
	c2 = D
	c3 = D
	c4 = D
	c5 = D
	c6 = D
J:
	id = m.G1
	if id == 2 {
		goto K
	}
	c7 = D
L:
	il = m.G1
	if il == 0 {
		goto M
	}
	bS = eG
	c9 = eH
	da = eI
N:
	io = m.G1
	if io == 0 {
		goto O
	}
	eM = cV
	eN = cW
	eO = cY
	eP = cZ
	eQ = c2
P:
	e = ag
	eR = bS
	ab = eM
	au = eN
	ah = c9
	h = c7
	c = da
	eS = cX
	av = eO
	aO = eP
	aP = c0
	bT = c1
	f = eQ
	aQ = c3
	aR = c4
	aS = c5
	aT = c6
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ip = m.G1
	if ip != 0 {
		goto R
	}
	db = ah & 8192
S:
	iq = m.G1
	if iq == 0 {
		goto T
	}
	bV = db
	de = eS
	df = bT
U:
	is = m.G1
	eV = 0
	if base.B2i32(is == eV)|base.B2i32(h == eV) != 0 {
		goto V
	}
	d = ah
W:
	je = m.G1
	if je == 0 {
		goto X
	}
	fd = bV
	fe = aP
	A = df
	ff = aQ
	B = aS
	C = aT
Y:
	fg = fd
	fh = ab
	fi = au
	F = de
	H = av
	I = aO
	g = fe
	O = ff
	J = aR
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jf = m.G1
	if jf == 0 {
		goto aa
	}
	P = fg
	b2 = fh
	b3 = fi
ab:
	jj = m.G1
	if jj == 0 {
		goto ac
	}
	aa = b2
	ay = b3
ad:
	jk = m.G1
	if jk == 0 {
		goto ae
	}
af:
	jl = m.G1
	if jl == 0 {
		goto ag
	}
	dp = ay
ah:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(h == 1) != 0 {
		goto ai
	}
	az = aa
aj:
	jT = m.G1
	if jT == 0 {
		goto ak
	}
	fA = dp
al:
	a1 = az
	a2 = fA
j:
	jW = m.G1
	if jW != 0 {
		goto am
	}
	b5 = c + 24
an:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(h == 2) != 0 {
		goto ao
	}
	dz = b5
ap:
	kI = m.G1
	if kI == 0 {
		dR = dz
		am = a1
		dS = a2
		K = O
		goto k
	}
	aj = dz
	a7 = a1
	fK = a2
aq:
	kJ = m.G1
	if kJ == 0 {
		goto ar
	}
	cd = fK
as:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(h == 3) != 0 {
		goto at
	}
	ch = aj
au:
	lh = m.G1
	if lh == 0 {
		goto av
	}
	ac = ch
	ci = a7
	ad = cd
e:
	li = m.G1
	if li == 0 {
		goto aw
	}
	a8 = ci
ax:
	lk = m.G1
	if a8 != 0 {
		goto ay
	}
	fS = 1
az:
	if fS != 0 {
		goto aA
	}
	aA = a8
aB:
	lp = m.G1
	if lp != 0 {
		goto aC
	}
	a9 = 0
aD:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(h == 5) != 0 {
		goto aE
	}
	dK = ac
aF:
	lW = m.G1
	if lW == 0 {
		goto aG
	}
	ck = dK
aH:
	lX = m.G1
	if base.B2i32(lX == 0)|base.B2i32(h == 6) != 0 {
		goto aI
	}
	f6 = ck
aJ:
	mv = m.G1
	if mv == 0 {
		goto aK
	}
	cm = f6
aL:
	mx = m.G1
	if base.B2i32(mx == 0)|base.B2i32(h == 7) != 0 {
		goto aM
	}
	dQ = cm
aN:
	nm = m.G1
	if nm == 0 {
		goto aO
	}
aP:
	dR = dQ
	am = aA
	dS = ad
	K = a9
k:
	nn = m.G1
	if nn == 0 {
		goto aQ
	}
	dT = dR
	Q = dS
aR:
	nq = m.G1
	if nq == 0 {
		goto aS
	}
	bk = dT
aT:
	ns = m.G1
	if base.B2i32(ns == 0)|base.B2i32(h == 8) != 0 {
		goto aU
	}
aV:
	nX = m.G1
	if nX == 0 {
		bp = bk
		cG = am
		U = F
		V = H
		W = I
		X = J
		goto f
	}
	gs = bk
aW:
	nY = m.G1
	if nY == 0 {
		goto aX
	}
	cx = gs
aY:
	n0 = m.G1
	if base.B2i32(n0 == 0)|base.B2i32(h == 9) != 0 {
		goto aZ
	}
	ae = J
a0:
	ow = m.G1
	if ow == 0 {
		goto a1
	}
	cz = cx
	d0 = H
	L = I
a2:
	ox = m.G1
	if cz != 0 {
		goto a3
	}
	gB = 1
a4:
	if gB == 0 {
		d6 = cz
		cD = am
		d7 = F
		T = d0
		goto l
	}
	gC = cz
	cA = am
	d1 = F
	af = d0
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oy = m.G1
	if oy == 0 {
		goto a6
	}
	cB = gC
a7:
	oA = m.G1
	if oA|cB == 0 {
		goto a8
	}
	oD = m.G1
	if base.B2i32(oD == 0)|base.B2i32(h == 10) != 0 {
		goto a9
	}
	d3 = cB
ba:
	oG = m.G1
	if oG != 0 {
		goto bb
	}
	gE = d3 + af
bc:
	gF = d3
	d4 = cA
	d5 = d1
	bl = gE
bd:
	oH = m.G1
	if oH == 0 {
		goto be
	}
	gH = gF
bf:
	d6 = gH
	cD = d4
	d7 = d5
	T = bl
l:
	oI = m.G1
	if oI == 0 {
		goto bg
	}
	bm = d6
	an = d7
bh:
	oK = m.G1
	if oK == 0 {
		goto bi
	}
	bn = bm
	cF = cD
bj:
	oO = m.G1
	if base.B2i32(oO == 0)|base.B2i32(h == 11) != 0 {
		goto bk
	}
bl:
	oQ = m.G1
	if oQ == 0 {
		bp = bn
		cG = cF
		U = an
		V = T
		W = L
		X = ae
		goto f
	}
	d8 = bn
	bo = cF
m:
	oR = m.G1
	if oR == 0 {
		goto bm
	}
	d9 = d8
bn:
	oS = m.G1
	if base.B2i32(oS == 0)|base.B2i32(h == 12) != 0 {
		goto bo
	}
	gN = d9
bp:
	bp = gN
	cG = bo
	U = an
	V = T
	W = L
	X = ae
f:
	oV = m.G1
	if oV == 0 {
		goto bq
	}
	Y = cG
br:
	oX = m.G1
	if base.B2i32(oX == 0)|base.B2i32(h == 13) != 0 {
		goto bs
	}
	aG = bp
bt:
	o0 = m.G1
	if o0 == 0 {
		goto bu
	}
	bq = Q
bv:
	o2 = m.G1
	if bq != 0 {
		goto bw
	}
	gP = 1
bx:
	if gP != 0 {
		goto by
	}
	bs = aG
	gV = bq
bz:
	pe = m.G1
	if pe == 0 {
		goto bA
	}
	cJ = gV
bB:
	pg = m.G1
	if base.B2i32(pg == 0)|base.B2i32(h == 16) != 0 {
		goto bC
	}
	cK = cJ
bD:
	pj = m.G1
	if base.B2i32(pj == 0)|base.B2i32(h == 17) != 0 {
		goto bE
	}
	ef = bs
bF:
	pT = m.G1
	if pT == 0 {
		goto bG
	}
	eg = ef
	eh = Y
	ei = cK
	ej = U
	ek = V
	el = W
	em = K
	en = X
bH:
	pU = m.G1
	if pU == 0 {
		goto bI
	}
	cM = e
bJ:
	pW = m.G1
	if base.B2i32(pW == 0)|base.B2i32(h == 18) != 0 {
		goto bK
	}
bL:
	pY = m.G1
	if pY == 0 {
		goto bM
	}
	eo = cM
	aH = eg
	cN = eh
	bv = ei
	bw = ej
	bx = ek
	ep = el
	by = em
	bz = en
n:
	pZ = m.G1
	if pZ == 0 {
		goto bN
	}
	eq = eo
	bA = cN
	bB = ep
bO:
	p2 = m.G1
	if base.B2i32(p2 == 0)|base.B2i32(h == 19) != 0 {
		goto bP
	}
	er = eq
bQ:
	p5 = m.G1
	if p5 == 0 {
		goto bR
	}
	cO = er
bS:
	p6 = m.G1
	if base.B2i32(p6 == 0)|base.B2i32(h == 20) != 0 {
		goto bT
	}
bU:
	p8 = m.G1
	if p8 == 0 {
		goto bV
	}
	aI = cO
	cP = aH
	bC = bA
	ao = bv
	Z = d
	es = bw
	ap = bx
	aJ = bB
	bD = g
	et = A
	aq = by
	ar = bz
	as = B
	at = C
o:
	p9 = m.G1
	if p9 == 0 {
		goto bW
	}
	R = cP
	bE = es
	cQ = et
bX:
	qa = m.G1
	if qa == 0 {
		goto bY
	}
	bG = bE
	bH = bD
	bI = cQ
bZ:
	qb = m.G1
	if bG != 0 {
		goto b0
	}
	g9 = 1
b1:
	if g9 != 0 {
		goto b2
	}
	hn = Z
	ho = bG
	hp = bI
b3:
	qN = m.G1
	if qN == 0 {
		goto b4
	}
	hr = R
	hs = ho
b5:
	bJ = hr
	bK = hn
	aL = hs
	bL = bH
	bM = hp
g:
	qP = m.G1
	if qP == 0 {
		goto b6
	}
	aM = bJ
	bN = bK
	aN = aL
	bO = bL
	bP = bM
p:
	qQ = m.G1
	if qQ == 0 {
		goto b7
	}
	ez = aI
	bQ = bC
	bR = aJ
b8:
	qT = m.G1
	if base.B2i32(qT == 0)|base.B2i32(h == 22) != 0 {
		goto b9
	}
	cS = ez
ca:
	qW = m.G1
	if qW == 0 {
		goto cb
	}
cc:
	qX = m.G1
	if base.B2i32(qX == 0)|base.B2i32(h == 23) != 0 {
		goto cd
	}
ce:
	qZ = m.G1
	if qZ == 0 {
		goto cf
	}
	hu = cS
	hv = aM
	hw = bQ
	hx = ao
	eA = bN
	hy = h
	eB = c
	hz = aN
	hA = ap
	hB = bR
	hC = bO
	hD = bP
	hE = f
	hF = aq
	hG = ar
	hH = as
	hI = at
cg:
	q0 = m.G1
	if base.B2i32(q0 == 0)|base.B2i32(hy == 24) != 0 {
		goto ch
	}
	hP = eA
ci:
	hQ = hP
	hR = eB
cj:
	rw = m.G1
	if rw == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + -64
	hW = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(hW)))
	hX = *(*int32)(unsafe.Add(a, uint32(E)))
	hY = *(*int32)(unsafe.Add(a, uint32(E)+8))
	hZ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	h0 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	h1 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	h2 = *(*int32)(unsafe.Add(a, uint32(E)+24))
	h3 = *(*int32)(unsafe.Add(a, uint32(E)+28))
	h4 = *(*int32)(unsafe.Add(a, uint32(E)+32))
	h5 = *(*int32)(unsafe.Add(a, uint32(E)+36))
	h6 = *(*int32)(unsafe.Add(a, uint32(E)+40))
	h7 = *(*int32)(unsafe.Add(a, uint32(E)+44))
	h8 = *(*int32)(unsafe.Add(a, uint32(E)+48))
	h9 = *(*int32)(unsafe.Add(a, uint32(E)+52))
	ia = *(*int32)(unsafe.Add(a, uint32(E)+56))
	ib = *(*int32)(unsafe.Add(a, uint32(E)+60))
	ic = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ag = hX
	eG = ic
	cV = hY
	cW = hZ
	eH = h0
	eI = h1
	cX = h2
	cY = h4
	cZ = h3
	c0 = h6
	c1 = h5
	c2 = h7
	c3 = h8
	c4 = ib
	c5 = h9
	c6 = ia
	goto J
a:
	rx = m.G2
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	*(*int32)(unsafe.Add(a, uint32(ry))) = z
	rz = m.G2
	rA = m.G2
	rB = *(*int32)(unsafe.Add(a, uint32(rA)))
	*(*int32)(unsafe.Add(a, uint32(rz))) = rB + 4
	rC = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(rC)))
	*(*int32)(unsafe.Add(a, uint32(G))) = i
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(G)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(G)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(G)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(G)+56)) = y
	*(*int32)(unsafe.Add(a, uint32(G)+60)) = w
	rD = m.G2
	rE = m.G2
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	*(*int32)(unsafe.Add(a, uint32(rD))) = rF - -64
	m.StepsLeft = b
	return 0
K:
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih - 4
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	c7 = ik
	goto L
M:
	im = m.G0
	eJ = im - 32
	m.G0 = eJ
	c8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if c8&8192 != 0 {
		goto cl
	}
	in = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	eK = in
cm:
	bS = base.B2i32(eK == 0)
	c9 = c8
	da = eJ
	goto N
cl:
	eK = int32(uint32(c8)>>15) & 127
	goto cm
O:
	if bS != 0 {
		hu = ag
		hv = bS
		hw = cV
		hx = cW
		eA = c9
		hy = c7
		eB = da
		hz = cX
		hA = cY
		hB = cZ
		hC = c0
		hD = c1
		hE = c2
		hF = c3
		hG = c4
		hH = c5
		hI = c6
		goto cg
	}
	eL = 0
	eM = eL
	eN = ag + 20
	eO = 1
	eP = eL
	eQ = ag + 12
	goto P
R:
	db = eR
	goto S
T:
	if db == 0 {
		goto cn
	}
	bU = int32(uint32(ah)>>15) & 127
	eT = base.B2i32(uint32(ab) < uint32(bU))
	if uint32(ab) < uint32(bU) {
		aI = e
		cP = f
		bC = ab
		ao = au
		Z = ah
		es = bU
		ap = av
		aJ = aO
		bD = aP
		et = eT
		aq = aQ
		ar = aR
		as = aS
		at = aT
		goto o
	}
	dd = bU
	eU = eT
co:
	bV = dd + av - 1
	de = dd
	df = eU
	goto U
cn:
	dc = *(*int32)(unsafe.Add(a, uint32(f)))
	if dc <= ab {
		dd = dc
		eU = bT
		goto co
	}
	ir = *(*int32)(unsafe.Add(a, uint32(au)))
	aI = e
	cP = ir
	bC = ab
	ao = au
	Z = ah
	es = dc
	ap = av
	aJ = aO
	bD = aP
	et = bT
	aq = aQ
	ar = aR
	as = aS
	at = aT
	goto o
V:
	aU = 0
	it = m.G1
	if it == 2 {
		goto cp
	}
	bW = bV
	eW = aU
	eX = aU
	eY = aU
	eZ = aU
cq:
	iD = m.G1
	if iD == 2 {
		goto cr
	}
	bX = aU
cs:
	iK = m.G1
	if iK == 0 {
		goto ct
	}
	aW = eW
	aX = eX
	aY = eY
	bY = eZ
cu:
	iO = m.G1
	if iO == 0 {
		goto cv
	}
	bZ = bW
cw:
	iP = m.G1
	e4 = 0
	if base.B2i32(iP == e4)|base.B2i32(bX == e4) != 0 {
		goto cx
	}
	aZ = aW
cy:
	iS = m.G1
	if iS == 0 {
		goto cz
	}
	aw = bZ
	e6 = aZ
cA:
	iT = m.G1
	if iT == 0 {
		goto cB
	}
	b0 = e6
cC:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(bX == 1) != 0 {
		goto cD
	}
	ax = b0
cE:
	iX = m.G1
	if iX == 0 {
		goto cF
	}
	dh = aX
cG:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(bX == 2) != 0 {
		goto cH
	}
	di = aw
cI:
	i1 = m.G1
	if i1 == 0 {
		goto cJ
	}
cK:
	e9 = ax
cL:
	i3 = m.G1
	if i3 == 0 {
		goto cM
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	jd = m.G1
	if jd == 1 {
		i = e
		j = bV
		k = ab
		l = au
		n = ah
		o = c
		p = de
		q = av
		r = aO
		s = aP
		t = df
		u = f
		v = aQ
		w = aR
		x = aS
		y = aT
		z = 0
		goto a
	}
	d = fa
	goto W
cp:
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw - 20
	ix = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(ix)))
	iy = *(*int32)(unsafe.Add(a, uint32(aV)))
	iz = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	iA = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	iB = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	iC = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	bW = iy
	eW = iC
	eX = iz
	eY = iA
	eZ = iB
	goto cq
h:
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = dm
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 + 4
	i9 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = dj
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = dl
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = bY
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + 20
	fa = 0
	goto q
cr:
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG - 4
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	bX = iJ
	goto cs
ct:
	iL = m.G0
	e0 = iL - 16
	m.G0 = e0
	e1 = bW + 17
	e2 = 24
	if uint32(e2) < uint32(e1) {
		goto cN
	}
	dg = e2
cO:
	m.StepsLeft = b - 1
	iM = Fn5695(m, dg)
	a = m.M
	b = m.StepsLeft
	iN = *(*int32)(unsafe.Add(a, _consts[15]))
	aW = base.B2i32(iM == 0)
	aX = dg
	aY = e0
	bY = iN
	goto cu
cN:
	dg = e1
	goto cO
cv:
	if aW != 0 {
		aw = bW
		e6 = aW
		goto cA
	}
	m.StepsLeft = b - 1
	e3 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = e3
	bZ = e3
	goto cw
cx:
	m.StepsLeft = b - 1
	iQ = Fn5541(m, bZ, bY, 5, aX)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		dj = bZ
		dk = aW
		dl = aX
		dm = 0
		goto h
	}
	aZ = iQ
	goto cy
cz:
	e5 = 0
	*(*uint8)(unsafe.Add(a, uint32(aZ+16))) = uint8(e5)
	*(*int32)(unsafe.Add(a, uint32(aZ+12))) = e5
	e9 = aZ
	goto cL
cB:
	m.StepsLeft = b - 1
	e7 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = e7
	b0 = e7
	goto cC
cD:
	m.StepsLeft = b - 1
	iV = Fn5541(m, b0, bY, 8197, 24)
	a = m.M
	b = m.StepsLeft
	e8 = 1
	iW = m.G1
	if iW == e8 {
		dj = aw
		dk = b0
		dl = aX
		dm = e8
		goto h
	}
	ax = iV
	goto cE
cF:
	*(*int32)(unsafe.Add(a, uint32(ax+20))) = aw
	*(*int64)(unsafe.Add(a, uint32(ax+12))) = 0
	dh = ax + 16
	goto cG
cH:
	b1 = 1
	m.StepsLeft = b - 1
	iZ = Fn5743(m, b1, aw, b1, b1)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == b1 {
		dj = aw
		dk = ax
		dl = dh
		dm = 2
		goto h
	}
	di = iZ
	goto cI
cJ:
	*(*int32)(unsafe.Add(a, uint32(dh))) = di
	i2 = 0
	*(*uint8)(unsafe.Add(a, uint32(di))) = uint8(i2)
	goto cK
cM:
	m.G0 = aY + 16
	fa = e9
	goto q
X:
	fb = d + 4
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(fb))) = fc
	fd = fb
	fe = fc
	A = d + 16
	ff = 1
	B = e + 20
	C = d + 12
	goto Y
aa:
	dn = *(*int32)(unsafe.Add(a, uint32(e)))
	if dn&8192 == 0 {
		goto cP
	}
	if g < int32(uint32(dn)>>15)&127 {
		fj = f
		goto r
	}
cQ:
	ji = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(d+4))) = ji
	hQ = d
	hR = c
	goto cj
r:
	do = *(*int32)(unsafe.Add(a, uint32(g<<2+fj)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = do
	P = do
	b2 = dn
	b3 = base.B2i32(do == 0)
	goto ab
cP:
	jg = *(*int32)(unsafe.Add(a, uint32(f)))
	if jg <= g {
		goto cQ
	}
	jh = *(*int32)(unsafe.Add(a, uint32(B)))
	fj = jh
	goto r
ac:
	if b3 != 0 {
		ac = P
		ci = b2
		ad = b3
		goto e
	}
	fk = P & 3
	if fk != 0 {
		ac = P
		ci = b2
		ad = fk
		goto e
	}
	fl = *(*int32)(unsafe.Add(a, uint32(P)))
	aa = fl
	ay = fl&31 - 5
	goto ad
ae:
	switch ay {
	case 0:
	default:
		ac = P
		ci = aa
		ad = ay
		goto e
	case 2:
		aj = P
		a7 = aa
		fK = ay
		goto aq
	}
	goto af
ag:
	if O != 0 {
		a1 = aa
		a2 = ay
		goto j
	}
	fm = base.B2i32(uint32(aa&532676608) < 12582912)
	if uint32(aa&532676608) < 12582912 {
		a1 = aa
		a2 = fm
		goto j
	}
	dp = fm
	goto ah
ai:
	fn = 0
	jn = m.G1
	if jn == 2 {
		goto cR
	}
	b4 = P
	dq = fn
cS:
	ju = m.G1
	if ju == 2 {
		goto cT
	}
	fp = fn
cU:
	jB = m.G1
	jC = m.G1
	if jC != 0 {
		goto cV
	}
	jD = *(*int32)(unsafe.Add(a, uint32(b4)))
	fq = 127
	fr = int32(uint32(jD)>>22) & fq
	dr = fr
	fs = base.B2i32(fr != fq)
cW:
	if fs != 0 {
		goto cX
	}
	ft = 1
cY:
	ds = 0
	jE = m.G1
	if base.B2i32(jE == ds)|base.B2i32(fp == ds) != 0 {
		goto cZ
	}
	fu = ds
c0:
	if fu != 0 {
		goto c1
	}
	fv = dr
c2:
	jH = m.G1
	if jH == 0 {
		goto c3
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	fy = 1
	jS = m.G1
	if jS == fy {
		i = e
		j = P
		k = aa
		l = dp
		n = d
		o = c
		p = F
		q = H
		r = I
		s = g
		t = A
		u = f
		v = O
		w = J
		x = B
		y = C
		z = fy
		goto a
	}
	az = fx
	goto aj
cR:
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq - 8
	jr = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(jr)))
	js = *(*int32)(unsafe.Add(a, uint32(fo)))
	jt = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	b4 = js
	dq = jt
	goto cS
c4:
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = 0
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + 4
	jO = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = b4
	*(*int32)(unsafe.Add(a, uint32(fw)+4)) = dr
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR + 8
	fx = 0
	goto s
cT:
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx - 4
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	fp = jA
	goto cU
cV:
	dr = dq
	fs = dq
	goto cW
cX:
	ft = jB
	goto cY
cZ:
	fu = ft
	goto c0
c1:
	m.StepsLeft = b - 1
	jF = Fn4504(m, b4)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == 1 {
		goto c4
	}
	fv = jF
	goto c2
c3:
	m.StepsLeft = b - 1
	jI = Fn4511(m, fv)
	a = m.M
	b = m.StepsLeft
	fx = jI
	goto s
ak:
	fz = *(*int32)(unsafe.Add(a, uint32(az+12)))
	jU = base.B2i32(fz != 1)
	if fz != 1 {
		eo = e
		aH = P
		cN = az
		bv = jU
		bw = F
		bx = H
		ep = I
		by = O
		bz = J
		goto n
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(az+71))))
	dt = jV & 1
	if dt != 0 {
		eo = e
		aH = P
		cN = az
		bv = dt
		bw = F
		bx = H
		ep = I
		by = O
		bz = J
		goto n
	}
	fA = dt
	goto al
am:
	b5 = P
	goto an
ao:
	b6 = 0
	jY = m.G1
	if jY == 2 {
		goto c5
	}
	a3 = b5
	fB = b6
	fC = b6
c6:
	j6 = m.G1
	if j6 == 2 {
		goto c7
	}
	a4 = b6
c8:
	kd = m.G1
	if kd == 0 {
		goto c9
	}
	ai = fB
	fF = b6
	a5 = fC
da:
	kf = m.G1
	if kf == 0 {
		goto db
	}
dc:
	kh = m.G1
	fG = 0
	if base.B2i32(kh == fG)|base.B2i32(a4 == fG) != 0 {
		goto dd
	}
	dv = ai
de:
	kk = m.G1
	if kk == 0 {
		goto df
	}
dg:
	b7 = dv
dh:
	kl = m.G1
	if kl != 0 {
		goto di
	}
	a6 = a5 + 12
dj:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(a4 == 1) != 0 {
		goto dk
	}
	b8 = b7
dl:
	kp = m.G1
	if kp == 0 {
		goto dm
	}
	b9 = b8
dn:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(a4 == 2) != 0 {
		goto do
	}
dp:
	kt = m.G1
	if kt == 0 {
		goto dq
	}
	dw = b9
dr:
	ku = m.G1
	if ku == 0 {
		goto ds
	}
	dx = dw
dt:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(a4 == 3) != 0 {
		goto du
	}
dv:
	kx = m.G1
	if kx == 0 {
		goto dw
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	kH = m.G1
	if kH == 1 {
		i = e
		j = b5
		k = a1
		l = a2
		n = d
		o = c
		p = F
		q = H
		r = I
		s = g
		t = A
		u = f
		v = O
		w = J
		x = B
		y = C
		z = 2
		goto a
	}
	dz = fJ
	goto ap
c5:
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 - 12
	j2 = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(j2)))
	j3 = *(*int32)(unsafe.Add(a, uint32(du)))
	j4 = *(*int32)(unsafe.Add(a, uint32(du)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(du)+8))
	a3 = j3
	fB = j4
	fC = j5
	goto c6
c:
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = cc
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC + 4
	kD = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = ca
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(dy)+8)) = a5
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG + 12
	fJ = 0
	goto t
c7:
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 - 4
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	a4 = kc
	goto c8
c9:
	ke = m.G0
	fD = ke - 16
	m.G0 = fD
	fE = *(*int32)(unsafe.Add(a, uint32(a3)))
	ai = fE
	fF = base.B2i32(fE == 0)
	a5 = fD
	goto da
db:
	if fF != 0 {
		goto u
	}
	if ai&3 != 0 {
		goto u
	}
	kg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if kg&31 == 5 {
		b7 = ai
		goto dh
	}
u:
	goto dc
dd:
	m.StepsLeft = b - 1
	ki = Fn7561(m, ai, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	kj = m.G1
	if kj == 1 {
		ca = a3
		cb = ai
		cc = 0
		goto c
	}
	dv = ki
	goto de
df:
	*(*int32)(unsafe.Add(a, uint32(a3))) = dv
	goto dg
di:
	a6 = a3
	goto dj
dk:
	m.StepsLeft = b - 1
	kn = Fn9516(m, b7, a6)
	a = m.M
	b = m.StepsLeft
	fH = 1
	ko = m.G1
	if ko == fH {
		ca = a6
		cb = b7
		cc = fH
		goto c
	}
	b8 = kn
	goto dl
dm:
	if b8 != 0 {
		dw = b8
		goto dr
	}
	fI = *(*int32)(unsafe.Add(a, _consts[16]))
	kq = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	if kq != 0 {
		dx = fI
		goto dt
	}
	b9 = fI
	goto dn
do:
	m.StepsLeft = b - 1
	Fn4979(m, b9, 25257646, 0)
	a = m.M
	b = m.StepsLeft
	ks = m.G1
	if ks == 1 {
		ca = a6
		cb = b9
		cc = 2
		goto c
	}
	goto dp
dq:
	base.Wasm_trap_unreachable()
	for {
	}
ds:
	m.G0 = a5 + 16
	fJ = dw
	goto t
du:
	m.StepsLeft = b - 1
	Fn4979(m, dx, 25220787, 0)
	a = m.M
	b = m.StepsLeft
	kw = m.G1
	if kw == 1 {
		ca = a6
		cb = dx
		cc = 3
		goto c
	}
	goto dv
dw:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	fL = base.B2i32(e == aj)
	if e == aj {
		eg = aj
		eh = a7
		ei = fL
		ej = F
		ek = H
		el = I
		em = O
		en = J
		goto bH
	}
	cd = fL
	goto as
at:
	fM = 0
	kL = m.G1
	if kL == 2 {
		goto dx
	}
	cf = 2746
	dA = e
	dB = aj
	fN = fM
dy:
	kU = m.G1
	if kU == 2 {
		goto dz
	}
	fO = fM
dA:
	k1 = m.G1
	if k1 == 0 {
		goto dB
	}
	dC = fN
dC:
	k3 = m.G1
	fP = 0
	if base.B2i32(k3 == fP)|base.B2i32(fO == fP) != 0 {
		goto dD
	}
	fQ = cf
dE:
	k6 = m.G1
	if k6 == 0 {
		goto dF
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	lg = m.G1
	if lg == 1 {
		i = e
		j = aj
		k = a7
		l = cd
		n = d
		o = c
		p = F
		q = H
		r = I
		s = g
		t = A
		u = f
		v = O
		w = J
		x = B
		y = C
		z = 3
		goto a
	}
	ch = fR
	goto au
dx:
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO - 16
	kP = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(kP)))
	kQ = *(*int32)(unsafe.Add(a, uint32(ce)))
	kR = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	kS = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	kT = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	cf = kQ
	dA = kR
	dB = kS
	fN = kT
	goto dy
dG:
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = dD
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb + 4
	lc = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = cf
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = dA
	*(*int32)(unsafe.Add(a, uint32(cg)+8)) = dB
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = dC
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf + 16
	fR = 0
	goto v
dz:
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX - 4
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	fO = k0
	goto dA
dB:
	m.StepsLeft = b - 1
	k2 = Fn5197(m)
	a = m.M
	b = m.StepsLeft
	dC = k2
	goto dC
dD:
	dD = 0
	m.StepsLeft = b - 1
	k4 = Fn10144(m, cf, dA, dD, dB, dD, dC)
	a = m.M
	b = m.StepsLeft
	k5 = m.G1
	if k5 == 1 {
		goto dG
	}
	fQ = k4
	goto dE
dF:
	fR = fQ
	goto v
av:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ch
	dR = ch
	am = a7
	dS = cd
	K = O
	goto k
aw:
	lj = *(*int32)(unsafe.Add(a, _consts[17]))
	a8 = lj
	goto ax
ay:
	fS = lk
	goto az
aA:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(h == 4) != 0 {
		goto dH
	}
	dE = a8
dI:
	lo = m.G1
	if lo == 0 {
		goto dJ
	}
dK:
	aA = dE
	goto aB
dH:
	m.StepsLeft = b - 1
	lm = Fn9884(m, 25246150, 7)
	a = m.M
	b = m.StepsLeft
	ln = m.G1
	if ln == 1 {
		i = e
		j = ac
		k = a8
		l = ad
		n = d
		o = c
		p = F
		q = H
		r = I
		s = g
		t = A
		u = f
		v = O
		w = J
		x = B
		y = C
		z = 4
		goto a
	}
	dE = lm
	goto dI
dJ:
	*(*int32)(unsafe.Add(a, _consts[17])) = dE
	goto dK
aC:
	a9 = O
	goto aD
aE:
	dF = 0
	lr = m.G1
	if lr == 2 {
		goto dL
	}
	cj = ac
	dG = aA
	dH = dF
	dI = dF
	dJ = ac
dM:
	lB = m.G1
	lC = m.G1
	if lC == 2 {
		goto dN
	}
	fT = dF
dO:
	if base.B2i32(lB == 0)|base.B2i32(fT == 0) != 0 {
		goto dP
	}
	fV = cj
dQ:
	lL = m.G1
	if lL == 0 {
		goto dR
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	lV = m.G1
	if lV == 1 {
		i = e
		j = ac
		k = aA
		l = ad
		n = d
		o = c
		p = F
		q = H
		r = I
		s = g
		t = A
		u = f
		v = a9
		w = J
		x = B
		y = C
		z = 5
		goto a
	}
	dK = fW
	goto aF
dL:
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu - 20
	lv = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(lv)))
	lw = *(*int32)(unsafe.Add(a, uint32(ba)))
	lx = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	ly = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	lz = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	lA = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	cj = lw
	dG = lx
	dH = ly
	dI = lz
	dJ = lA
	goto dM
dS:
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = fU
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ + 4
	lR = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = cj
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = dG
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = dH
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = dI
	*(*int32)(unsafe.Add(a, uint32(bb)+16)) = dJ
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU + 20
	fW = 0
	goto w
dN:
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF - 4
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	fT = lI
	goto dO
dP:
	fU = 0
	m.StepsLeft = b - 1
	lJ = Fn10787(m, cj, dG, dH, dI, dJ, fU)
	a = m.M
	b = m.StepsLeft
	lK = m.G1
	if lK == 1 {
		goto dS
	}
	fV = lJ
	goto dQ
dR:
	fW = fV
	goto w
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dK
	ck = c + 28
	goto aH
aI:
	dL = 0
	lY = m.G1
	if lY == 2 {
		goto dT
	}
	cl = ck
	fY = dL
dU:
	l6 = m.G1
	if l6 == 2 {
		goto dV
	}
	fZ = dL
dW:
	md = m.G1
	if md == 0 {
		goto dX
	}
	ak = fY
	f1 = dL
dY:
	me = m.G1
	if me == 0 {
		goto dZ
	}
d0:
	mg = m.G1
	f2 = 0
	if base.B2i32(mg == f2)|base.B2i32(fZ == f2) != 0 {
		goto d1
	}
	dM = ak
d2:
	mj = m.G1
	if mj == 0 {
		goto d3
	}
d4:
	f3 = dM
d5:
	mk = m.G1
	if mk == 0 {
		goto d6
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	mu = m.G1
	if mu == 1 {
		i = e
		j = ck
		k = aA
		l = ad
		n = d
		o = c
		p = F
		q = H
		r = I
		s = g
		t = A
		u = f
		v = a9
		w = J
		x = B
		y = C
		z = 6
		goto a
	}
	f6 = f5
	goto aJ
dT:
	lZ = m.G2
	l1 = m.G2
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l2 - 8
	l3 = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(l3)))
	l4 = *(*int32)(unsafe.Add(a, uint32(fX)))
	l5 = *(*int32)(unsafe.Add(a, uint32(fX)+4))
	cl = l4
	fY = l5
	goto dU
d7:
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = 0
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp + 4
	mq = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = cl
	*(*int32)(unsafe.Add(a, uint32(f4)+4)) = ak
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt + 8
	f5 = 0
	goto x
dV:
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 - 4
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	fZ = mc
	goto dW
dX:
	f0 = *(*int32)(unsafe.Add(a, uint32(cl)))
	ak = f0
	f1 = base.B2i32(f0 == 0)
	goto dY
dZ:
	if f1 != 0 {
		goto y
	}
	if ak&3 != 0 {
		goto y
	}
	mf = *(*int32)(unsafe.Add(a, uint32(ak)))
	if mf&31 == 5 {
		f3 = ak
		goto d5
	}
y:
	goto d0
d1:
	m.StepsLeft = b - 1
	mh = Fn7561(m, ak, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	mi = m.G1
	if mi == 1 {
		goto d7
	}
	dM = mh
	goto d2
d3:
	*(*int32)(unsafe.Add(a, uint32(cl))) = dM
	goto d4
d6:
	f5 = f3
	goto x
aK:
	mw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cm = mw
	goto aL
aM:
	cn = 0
	my = m.G1
	if my == 2 {
		goto d8
	}
	N = cm
	f7 = cn
	f8 = cn
	bc = cn
d9:
	mH = m.G1
	if mH == 2 {
		goto ea
	}
	aB = cn
eb:
	mO = m.G1
	if mO == 0 {
		goto ec
	}
	cp = f7
	dN = f8
ed:
	mQ = m.G1
	if cp != 0 {
		goto ee
	}
	gb = 1
ef:
	dO = 0
	mR = m.G1
	if base.B2i32(mR == dO)|base.B2i32(aB == dO) != 0 {
		goto eg
	}
	gc = dO
eh:
	if gc != 0 {
		goto ei
	}
	S = dN
ej:
	mU = m.G1
	if mU != 0 {
		goto ek
	}
	cq = base.B2i32(S&-3 == 0)
el:
	mV = m.G1
	if mV == 0 {
		goto em
	}
	bd = cq
	dP = bc
en:
	mW = m.G1
	if base.B2i32(mW == 0)|base.B2i32(aB == 1) != 0 {
		goto eo
	}
	be = dP
ep:
	mZ = m.G1
	if mZ == 0 {
		goto eq
	}
	cs = bd
	ct = S
er:
	m2 = m.G1
	if base.B2i32(m2 == 0)|base.B2i32(aB == 2) != 0 {
		goto es
	}
	gg = N
et:
	al = gg
	aC = cs
	aD = ct
	aE = be
d:
	m5 = m.G1
	if base.B2i32(m5 == 0)|base.B2i32(aB == 3) != 0 {
		goto eu
	}
	cu = al
ev:
	m8 = m.G1
	if base.B2i32(m8 == 0)|base.B2i32(aB == 4) != 0 {
		goto ew
	}
	gh = cu
ex:
	nb = m.G1
	if nb == 0 {
		goto ey
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	nl = m.G1
	if nl == 1 {
		i = e
		j = cm
		k = aA
		l = ad
		n = d
		o = c
		p = F
		q = H
		r = I
		s = g
		t = A
		u = f
		v = a9
		w = J
		x = B
		y = C
		z = 7
		goto a
	}
	dQ = gi
	goto aN
d8:
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB - 16
	mC = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(mC)))
	mD = *(*int32)(unsafe.Add(a, uint32(co)))
	mE = *(*int32)(unsafe.Add(a, uint32(co)+12))
	mF = *(*int32)(unsafe.Add(a, uint32(co)+8))
	mG = *(*int32)(unsafe.Add(a, uint32(co)+4))
	N = mD
	f7 = mG
	f8 = mF
	bc = mE
	goto d9
b:
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = bj
	ne = m.G2
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = ng + 4
	nh = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = bf
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(cv)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = bi
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk + 16
	gi = 0
	goto z
ea:
	mI = m.G2
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = mK - 4
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	aB = mN
	goto eb
ec:
	mP = *(*int32)(unsafe.Add(a, uint32(N)))
	f9 = 127
	ga = int32(uint32(mP)>>22) & f9
	cp = base.B2i32(ga != f9)
	dN = ga
	goto ed
ee:
	gb = mQ
	goto ef
eg:
	gc = gb
	goto eh
ei:
	m.StepsLeft = b - 1
	mS = Fn4504(m, N)
	a = m.M
	b = m.StepsLeft
	mT = m.G1
	if mT == 1 {
		bf = N
		bg = cp
		bh = dN
		bi = bc
		bj = 0
		goto b
	}
	S = mS
	goto ej
ek:
	cq = cp
	goto el
em:
	if cq != 0 {
		al = N
		aC = cq
		aD = S
		aE = bc
		goto d
	}
	m.StepsLeft = b - 1
	cr = Fn4560(m)
	a = m.M
	b = m.StepsLeft
	if cr == S {
		al = N
		aC = cr
		aD = S
		aE = bc
		goto d
	}
	m.StepsLeft = b - 1
	gd = Fn4566(m)
	a = m.M
	b = m.StepsLeft
	ge = base.B2i32(gd == 0)
	if gd == 0 {
		al = N
		aC = cr
		aD = S
		aE = ge
		goto d
	}
	bd = cr
	dP = ge
	goto en
eo:
	m.StepsLeft = b - 1
	mX = Fn9433(m, N)
	a = m.M
	b = m.StepsLeft
	gf = 1
	mY = m.G1
	if mY == gf {
		bf = N
		bg = bd
		bh = S
		bi = dP
		bj = gf
		goto b
	}
	be = mX
	goto ep
eq:
	if be != 0 {
		al = N
		aC = bd
		aD = S
		aE = be
		goto d
	}
	m.StepsLeft = b - 1
	m0 = Fn4511(m, S)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	m1 = Fn4511(m, bd)
	a = m.M
	b = m.StepsLeft
	cs = m1
	ct = m0
	goto er
es:
	m.StepsLeft = b - 1
	m3 = Fn9458(m, N, ct, cs)
	a = m.M
	b = m.StepsLeft
	m4 = m.G1
	if m4 == 1 {
		bf = N
		bg = cs
		bh = ct
		bi = be
		bj = 2
		goto b
	}
	gg = m3
	goto et
eu:
	m.StepsLeft = b - 1
	m6 = Fn5338(m, al)
	a = m.M
	b = m.StepsLeft
	m7 = m.G1
	if m7 == 1 {
		bf = al
		bg = aC
		bh = aD
		bi = aE
		bj = 3
		goto b
	}
	cu = m6
	goto ev
ew:
	m.StepsLeft = b - 1
	m9 = Fn9465(m, cu)
	a = m.M
	b = m.StepsLeft
	na = m.G1
	if na == 1 {
		bf = cu
		bg = aC
		bh = aD
		bi = aE
		bj = 4
		goto b
	}
	gh = m9
	goto ex
ey:
	gi = gh
	goto z
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dQ
	goto aP
aQ:
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	no = base.B2i32(gj&32 == 0)
	if gj&32 == 0 {
		goto ez
	}
	np = *(*int32)(unsafe.Add(a, uint32(A)))
	gk = np
eA:
	dT = no
	Q = gk
	goto aR
ez:
	gk = A
	goto eA
aS:
	if g != 0 {
		gs = dT
		goto aW
	}
	nr = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bk = nr
	goto aT
aU:
	nt = m.G1
	if nt == 2 {
		goto eB
	}
	dU = d
	cw = bk
eC:
	nA = m.G1
	if nA == 2 {
		goto eD
	}
	dV = 0
eE:
	nH = m.G1
	gm = 0
	if base.B2i32(nH == gm)|base.B2i32(dV == gm) != 0 {
		goto eF
	}
	dW = cw
eG:
	nK = m.G1
	if base.B2i32(nK == 0)|base.B2i32(dV == 1) != 0 {
		goto eH
	}
A:
	nW = m.G1
	if nW == 1 {
		i = e
		j = bk
		k = am
		l = Q
		n = d
		o = c
		p = F
		q = H
		r = I
		s = g
		t = A
		u = f
		v = K
		w = J
		x = B
		y = C
		z = 8
		goto a
	}
	goto aV
eB:
	nu = m.G2
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nu))) = nw - 8
	nx = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(nx)))
	ny = *(*int32)(unsafe.Add(a, uint32(gl)))
	nz = *(*int32)(unsafe.Add(a, uint32(gl)+4))
	dU = ny
	cw = nz
	goto eC
B:
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = gq
	nP = m.G2
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = nR + 4
	nS = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = dU
	*(*int32)(unsafe.Add(a, uint32(gr)+4)) = gp
	nT = m.G2
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = nV + 8
	goto A
eD:
	nB = m.G2
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = nD - 4
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	dV = nG
	goto eE
eF:
	m.StepsLeft = b - 1
	nI = Fn4504(m, cw)
	a = m.M
	b = m.StepsLeft
	nJ = m.G1
	if nJ == 1 {
		gp = cw
		gq = 0
		goto B
	}
	dW = nI
	goto eG
eH:
	m.StepsLeft = b - 1
	nL = Fn4536(m, dU, dW)
	a = m.M
	b = m.StepsLeft
	gn = 1
	nM = m.G1
	if nM == gn {
		gp = dW
		gq = gn
		goto B
	}
	goto A
aX:
	nZ = *(*int32)(unsafe.Add(a, uint32(C)))
	cx = nZ
	goto aY
aZ:
	gt = 0
	n1 = m.G1
	if n1 == 2 {
		goto eI
	}
	cy = d
	gv = gt
eJ:
	n8 = m.G1
	if n8 != 0 {
		goto eK
	}
	dX = 0
eL:
	n9 = m.G1
	oa = m.G1
	if oa == 2 {
		goto eM
	}
	gw = gt
eN:
	if base.B2i32(n9 == 0)|base.B2i32(gw == 0) != 0 {
		goto eO
	}
	dY = cy
eP:
	oj = m.G1
	if oj == 0 {
		goto eQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ov = m.G1
	if ov == 1 {
		i = e
		j = cx
		k = am
		l = Q
		n = d
		o = c
		p = F
		q = H
		r = I
		s = g
		t = A
		u = f
		v = K
		w = J
		x = B
		y = C
		z = 9
		goto a
	}
	ae = gz
	goto a0
eR:
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(on))) = 0
	oo = m.G2
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = oq + 4
	or = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = cy
	*(*int32)(unsafe.Add(a, uint32(gy)+4)) = dX
	os = m.G2
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(os))) = ou + 8
	gz = 0
	goto C
eI:
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 - 8
	n5 = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(n5)))
	n6 = *(*int32)(unsafe.Add(a, uint32(gu)))
	n7 = *(*int32)(unsafe.Add(a, uint32(gu)+4))
	cy = n6
	gv = n7
	goto eJ
eK:
	dX = gv
	goto eL
eM:
	ob = m.G2
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(ob))) = od - 4
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	gw = og
	goto eN
eO:
	m.StepsLeft = b - 1
	oh = Fn4504(m, cy)
	a = m.M
	b = m.StepsLeft
	oi = m.G1
	if oi == 1 {
		goto eR
	}
	dY = oh
	goto eP
eQ:
	if dY < 0 {
		dZ = dX
		goto D
	}
	gx = dY & 16777215
	ok = *(*int32)(unsafe.Add(a, _consts[18]))
	if ok <= gx {
		dZ = 0
		goto D
	}
	ol = *(*int32)(unsafe.Add(a, uint32(gx<<4)+uint32(_consts[19])))
	dZ = ol
D:
	gz = dZ
	goto C
a1:
	gA = cx + Q
	cz = base.B2i32(uint32(gA) <= uint32(Q))
	d0 = Q
	L = gA
	goto a2
a3:
	gB = ox
	goto a4
a6:
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	cB = base.B2i32(oz != 47)
	goto a7
a8:
	aF = af + 1
	gD = cA
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oB = base.B2i32(uint32(L) <= uint32(aF))
	if uint32(L) <= uint32(aF) {
		d6 = aF
		cD = gD
		d7 = oB
		T = af
		goto l
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	d2 = aF + 1
	oC = base.B2i32(cC == 47)
	if cC == 47 {
		aF = d2
		gD = cC
		goto eS
	}
	gF = d2
	d4 = cC
	d5 = oC
	bl = d2 - 1
	goto bd
a9:
	m.StepsLeft = b - 1
	oE = Fn4547(m, af, L, ae)
	a = m.M
	b = m.StepsLeft
	oF = m.G1
	if oF == 1 {
		i = e
		j = cB
		k = cA
		l = Q
		n = d
		o = c
		p = d1
		q = af
		r = L
		s = g
		t = A
		u = f
		v = K
		w = ae
		x = B
		y = C
		z = 10
		goto a
	}
	d3 = oE
	goto ba
bb:
	gE = af
	goto bc
be:
	gG = base.B2i32(uint32(bl) < uint32(L))
	if uint32(bl) < uint32(L) {
		gC = gG
		cA = d4
		d1 = d5
		af = bl
		goto a5
	}
	gH = gG
	goto bf
bg:
	gI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	oJ = *(*int32)(unsafe.Add(a, uint32(gI+12)))
	bm = gI
	an = base.B2i32(oJ <= 0)
	goto bh
bi:
	if an != 0 {
		d8 = bm
		bo = cD
		goto m
	}
	gJ = bm + 16
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+1)))
	if oL&32 != 0 {
		goto eT
	}
	cE = gJ
eU:
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	oN = base.B2i32(gK != 47)
	if gK != 47 {
		d8 = oN
		bo = cE
		goto m
	}
	bn = T - Q
	cF = cE
	goto bj
eT:
	oM = *(*int32)(unsafe.Add(a, uint32(gJ)))
	cE = oM
	goto eU
bk:
	m.StepsLeft = b - 1
	Fn9453(m, d, bn)
	a = m.M
	b = m.StepsLeft
	oP = m.G1
	if oP == 1 {
		i = e
		j = bn
		k = cF
		l = Q
		n = d
		o = c
		p = an
		q = T
		r = L
		s = g
		t = A
		u = f
		v = K
		w = ae
		x = B
		y = C
		z = 11
		goto a
	}
	goto bl
bm:
	gL = base.B2i32(T != L)
	if T != L {
		bp = gL
		cG = bo
		U = an
		V = T
		W = L
		X = ae
		goto f
	}
	d9 = gL
	goto bn
bo:
	gM = 1
	m.StepsLeft = b - 1
	oT = Fn9457(m, d, 25342699, gM)
	a = m.M
	b = m.StepsLeft
	oU = m.G1
	if oU == gM {
		i = e
		j = d9
		k = bo
		l = Q
		n = d
		o = c
		p = an
		q = T
		r = L
		s = g
		t = A
		u = f
		v = K
		w = ae
		x = B
		y = C
		z = 12
		goto a
	}
	gN = oT
	goto bp
bq:
	oW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Y = oW
	goto br
bs:
	m.StepsLeft = b - 1
	oY = Fn4539(m, d, Y)
	a = m.M
	b = m.StepsLeft
	oZ = m.G1
	if oZ == 1 {
		i = e
		j = bp
		k = Y
		l = Q
		n = d
		o = c
		p = U
		q = V
		r = W
		s = g
		t = A
		u = f
		v = K
		w = X
		x = B
		y = C
		z = 13
		goto a
	}
	aG = oY
	goto bt
bu:
	if aG == 0 {
		goto eV
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(aG+68)))
	gO = o1 & 16777215
eW:
	bq = base.B2i32(gO != 2)
	goto bv
eV:
	gO = 0
	goto eW
bw:
	gP = o2
	goto bx
by:
	o3 = m.G1
	if base.B2i32(o3 == 0)|base.B2i32(h == 14) != 0 {
		goto eX
	}
	br = aG
eY:
	o6 = m.G1
	o7 = m.G1
	if o7 != 0 {
		goto eZ
	}
	cH = base.B2i32(br != 2)
e0:
	if cH != 0 {
		goto e1
	}
	gQ = 1
e2:
	if gQ != 0 {
		goto e3
	}
	cI = br
e4:
	pb = m.G1
	if pb != 0 {
		goto e5
	}
	gS = 0
	if cI < gS {
		ea = gS
		goto E
	}
	gT = cI & 16777215
	pc = *(*int32)(unsafe.Add(a, _consts[18]))
	if pc <= gT {
		ea = 0
		goto E
	}
	pd = *(*int32)(unsafe.Add(a, uint32(gT<<4)+uint32(_consts[19])))
	ea = pd
E:
	gU = ea
e6:
	bs = gU
	gV = cH
	goto bz
eX:
	m.StepsLeft = b - 1
	o4 = Fn4504(m, d)
	a = m.M
	b = m.StepsLeft
	o5 = m.G1
	if o5 == 1 {
		i = e
		j = aG
		k = Y
		l = bq
		n = d
		o = c
		p = U
		q = V
		r = W
		s = g
		t = A
		u = f
		v = K
		w = X
		x = B
		y = C
		z = 14
		goto a
	}
	br = o4
	goto eY
eZ:
	cH = bq
	goto e0
e1:
	gQ = o6
	goto e2
e3:
	o8 = m.G1
	if base.B2i32(o8 == 0)|base.B2i32(h == 15) != 0 {
		goto e7
	}
	gR = br
e8:
	cI = gR
	goto e4
e7:
	m.StepsLeft = b - 1
	o9 = Fn4504(m, Y)
	a = m.M
	b = m.StepsLeft
	pa = m.G1
	if pa == 1 {
		i = e
		j = br
		k = Y
		l = cH
		n = d
		o = c
		p = U
		q = V
		r = W
		s = g
		t = A
		u = f
		v = K
		w = X
		x = B
		y = C
		z = 15
		goto a
	}
	gR = o9
	goto e8
e5:
	gU = cI
	goto e6
bA:
	pf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cJ = pf
	goto bB
bC:
	m.StepsLeft = b - 1
	ph = Fn9545(m, d, cJ)
	a = m.M
	b = m.StepsLeft
	pi = m.G1
	if pi == 1 {
		i = e
		j = bs
		k = Y
		l = cJ
		n = d
		o = c
		p = U
		q = V
		r = W
		s = g
		t = A
		u = f
		v = K
		w = X
		x = B
		y = C
		z = 16
		goto a
	}
	cK = ph
	goto bD
bE:
	pk = m.G1
	if pk == 2 {
		goto e9
	}
	bt = d
	bu = bs
fa:
	pr = m.G1
	if pr == 2 {
		goto fb
	}
	eb = 0
fc:
	py = m.G1
	if bu != 0 {
		goto fd
	}
	gX = 1
fe:
	if gX != 0 {
		goto ff
	}
	cL = bt
fg:
	pD = m.G1
	if pD == 0 {
		goto fh
	}
	ed = bu
fi:
	pF = m.G1
	if base.B2i32(pF == 0)|base.B2i32(eb == 1) != 0 {
		goto fj
	}
	g1 = cL
fk:
	pI = m.G1
	if pI == 0 {
		goto fl
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	pS = m.G1
	if pS == 1 {
		i = e
		j = bs
		k = Y
		l = cK
		n = d
		o = c
		p = U
		q = V
		r = W
		s = g
		t = A
		u = f
		v = K
		w = X
		x = B
		y = C
		z = 17
		goto a
	}
	ef = ee
	goto bF
e9:
	pl = m.G2
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = pn - 8
	po = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(po)))
	pp = *(*int32)(unsafe.Add(a, uint32(gW)))
	pq = *(*int32)(unsafe.Add(a, uint32(gW)+4))
	bt = pp
	bu = pq
	goto fa
F:
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = g4
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN + 4
	pO = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(pO)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g2
	*(*int32)(unsafe.Add(a, uint32(g5)+4)) = g3
	pP = m.G2
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = pR + 8
	ee = 0
	goto i
fb:
	ps = m.G2
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(ps))) = pu - 4
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	eb = px
	goto fc
fd:
	gX = py
	goto fe
ff:
	pz = m.G1
	gY = 0
	if base.B2i32(pz == gY)|base.B2i32(eb == gY) != 0 {
		goto fm
	}
	ec = bt
fn:
	pC = m.G1
	if pC == 0 {
		goto fo
	}
	cL = ec
	goto fg
fm:
	gZ = 0
	m.StepsLeft = b - 1
	pA = Fn4536(m, bt, gZ)
	a = m.M
	b = m.StepsLeft
	pB = m.G1
	if pB == 1 {
		g2 = bt
		g3 = bu
		g4 = gZ
		goto F
	}
	ec = pA
	goto fn
fo:
	ee = ec
	goto i
fh:
	pE = *(*int32)(unsafe.Add(a, uint32(bu+68)))
	ed = pE & 16777215
	goto fi
fj:
	m.StepsLeft = b - 1
	pG = Fn4536(m, cL, ed)
	a = m.M
	b = m.StepsLeft
	g0 = 1
	pH = m.G1
	if pH == g0 {
		g2 = cL
		g3 = ed
		g4 = g0
		goto F
	}
	g1 = pG
	goto fk
fl:
	ee = g1
	goto i
bG:
	fg = ef
	fh = Y
	fi = cK
	F = U
	H = V
	I = W
	g = g + 1
	O = K
	J = X
	goto Z
bI:
	pV = *(*int32)(unsafe.Add(a, _consts[16]))
	cM = pV
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn4979(m, cM, 25169894, 0)
	a = m.M
	b = m.StepsLeft
	pX = m.G1
	if pX == 1 {
		i = cM
		j = eg
		k = eh
		l = ei
		n = d
		o = c
		p = ej
		q = ek
		r = el
		s = g
		t = A
		u = f
		v = em
		w = en
		x = B
		y = C
		z = 18
		goto a
	}
	goto bL
bM:
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	p0 = *(*int32)(unsafe.Add(a, _consts[20]))
	g6 = cN + 4
	p1 = *(*int32)(unsafe.Add(a, uint32(g6)))
	eq = g6
	bA = p1
	bB = p0
	goto bO
bP:
	m.StepsLeft = b - 1
	p3 = Fn9579(m, aH)
	a = m.M
	b = m.StepsLeft
	p4 = m.G1
	if p4 == 1 {
		i = eq
		j = aH
		k = bA
		l = bv
		n = d
		o = c
		p = bw
		q = bx
		r = bB
		s = g
		t = A
		u = f
		v = by
		w = bz
		x = B
		y = C
		z = 19
		goto a
	}
	er = p3
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = er
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bA
	cO = c + 16
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn4979(m, bB, 25387060, cO)
	a = m.M
	b = m.StepsLeft
	p7 = m.G1
	if p7 == 1 {
		i = cO
		j = aH
		k = bA
		l = bv
		n = d
		o = c
		p = bw
		q = bx
		r = bB
		s = g
		t = A
		u = f
		v = by
		w = bz
		x = B
		y = C
		z = 20
		goto a
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	eu = *(*int32)(unsafe.Add(a, uint32(cP+aJ)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eu
	R = eu
	bE = 10
	cQ = base.B2i32(eu == 0)
	goto bX
bY:
	if cQ != 0 {
		bJ = R
		bK = Z
		aL = bE
		bL = bD
		bM = cQ
		goto g
	}
	g7 = R & 3
	if g7 != 0 {
		bJ = R
		bK = Z
		aL = bE
		bL = bD
		bM = g7
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(R)))
	g8 = base.B2i32(bF&31 != 5)
	if bF&31 != 5 {
		bJ = R
		bK = Z
		aL = bE
		bL = bF
		bM = g8
		goto g
	}
	bG = base.B2i32(uint32(bF&532676608) < 12582912)
	bH = bF
	bI = g8
	goto bZ
b0:
	g9 = qb
	goto b1
b2:
	qc = m.G1
	if base.B2i32(qc == 0)|base.B2i32(h == 21) != 0 {
		goto fp
	}
	aK = bG
fq:
	qJ = m.G1
	if qJ != 0 {
		goto fr
	}
	qK = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	if qK != 1 {
		aM = R
		bN = Z
		aN = aK
		bO = bH
		bP = bI
		goto p
	}
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(aK+71))))
	ey = qL & 1
	if ey != 0 {
		aM = R
		bN = Z
		aN = aK
		bO = bH
		bP = ey
		goto p
	}
	qM = *(*int32)(unsafe.Add(a, uint32(aI)))
	hl = ey
	hm = qM
fs:
	hn = hm
	ho = aK
	hp = hl
	goto b3
fp:
	ha = 0
	qd = m.G1
	if qd == 2 {
		goto ft
	}
	cR = R
	ev = ha
fu:
	qk = m.G1
	if qk == 2 {
		goto fv
	}
	hc = ha
fw:
	qr = m.G1
	qs = m.G1
	if qs != 0 {
		goto fx
	}
	qt = *(*int32)(unsafe.Add(a, uint32(cR)))
	hd = 127
	he = int32(uint32(qt)>>22) & hd
	ew = he
	hf = base.B2i32(he != hd)
fy:
	if hf != 0 {
		goto fz
	}
	hg = 1
fA:
	ex = 0
	qu = m.G1
	if base.B2i32(qu == ex)|base.B2i32(hc == ex) != 0 {
		goto fB
	}
	hh = ex
fC:
	if hh != 0 {
		goto fD
	}
	hi = ew
fE:
	qx = m.G1
	if qx == 0 {
		goto fF
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	qI = m.G1
	if qI == 1 {
		i = aI
		j = R
		k = bC
		l = ao
		n = Z
		o = c
		p = bG
		q = ap
		r = aJ
		s = bH
		t = bI
		u = f
		v = aq
		w = ar
		x = as
		y = at
		z = 21
		goto a
	}
	aK = hk
	goto fq
ft:
	qe = m.G2
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(qe))) = qg - 8
	qh = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(qh)))
	qi = *(*int32)(unsafe.Add(a, uint32(hb)))
	qj = *(*int32)(unsafe.Add(a, uint32(hb)+4))
	cR = qi
	ev = qj
	goto fu
fG:
	qz = m.G2
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qA))) = 0
	qB = m.G2
	qC = m.G2
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	*(*int32)(unsafe.Add(a, uint32(qB))) = qD + 4
	qE = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(qE)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = cR
	*(*int32)(unsafe.Add(a, uint32(hj)+4)) = ew
	qF = m.G2
	qG = m.G2
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	*(*int32)(unsafe.Add(a, uint32(qF))) = qH + 8
	hk = 0
	goto G
fv:
	ql = m.G2
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = qn - 4
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	hc = qq
	goto fw
fx:
	ew = ev
	hf = ev
	goto fy
fz:
	hg = qr
	goto fA
fB:
	hh = hg
	goto fC
fD:
	m.StepsLeft = b - 1
	qv = Fn4504(m, cR)
	a = m.M
	b = m.StepsLeft
	qw = m.G1
	if qw == 1 {
		goto fG
	}
	hi = qv
	goto fE
fF:
	m.StepsLeft = b - 1
	qy = Fn4511(m, hi)
	a = m.M
	b = m.StepsLeft
	hk = qy
	goto G
fr:
	hl = bI
	hm = Z
	goto fs
b4:
	hq = R + 12
	qO = *(*int32)(unsafe.Add(a, uint32(hq)))
	hr = hq
	hs = qO
	goto b5
b6:
	e = aI
	eR = bJ
	ab = bC + 1
	au = ao
	ah = bK
	eS = aL
	av = aL + ap
	aO = aJ + 4
	aP = bL
	bT = bM
	aQ = aq
	aR = ar
	aS = as
	aT = at
	goto Q
b7:
	qR = *(*int32)(unsafe.Add(a, _consts[20]))
	ht = aN + 4
	qS = *(*int32)(unsafe.Add(a, uint32(ht)))
	ez = ht
	bQ = qS
	bR = qR
	goto b8
b9:
	m.StepsLeft = b - 1
	qU = Fn9579(m, aM)
	a = m.M
	b = m.StepsLeft
	qV = m.G1
	if qV == 1 {
		i = ez
		j = aM
		k = bQ
		l = ao
		n = bN
		o = c
		p = aN
		q = ap
		r = bR
		s = bO
		t = bP
		u = f
		v = aq
		w = ar
		x = as
		y = at
		z = 22
		goto a
	}
	cS = qU
	goto ca
cb:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn4979(m, bR, 25387060, c)
	a = m.M
	b = m.StepsLeft
	qY = m.G1
	if qY == 1 {
		i = cS
		j = aM
		k = bQ
		l = ao
		n = bN
		o = c
		p = aN
		q = ap
		r = bR
		s = bO
		t = bP
		u = f
		v = aq
		w = ar
		x = as
		y = at
		z = 23
		goto a
	}
	goto ce
cf:
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	cT = 0
	q1 = m.G1
	if q1 == 2 {
		goto fH
	}
	cU = cT
	eD = cT
	hJ = cT
fI:
	q9 = m.G1
	if q9 == 2 {
		goto fJ
	}
	hK = cT
fK:
	rg = m.G1
	if rg == 0 {
		goto fL
	}
	eE = hJ
fM:
	ri = m.G1
	hL = 0
	if base.B2i32(ri == hL)|base.B2i32(hK == hL) != 0 {
		goto fN
	}
	hN = cU
fO:
	rl = m.G1
	if rl == 0 {
		goto fP
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	rv = m.G1
	if rv == 1 {
		i = hu
		j = hv
		k = hw
		l = hx
		n = eA
		o = eB
		p = hz
		q = hA
		r = hB
		s = hC
		t = hD
		u = hE
		v = hF
		w = hG
		x = hH
		y = hI
		z = 24
		goto a
	}
	hP = hO
	goto ci
fH:
	q2 = m.G2
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	*(*int32)(unsafe.Add(a, uint32(q2))) = q4 - 12
	q5 = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(q5)))
	q6 = *(*int32)(unsafe.Add(a, uint32(eC)))
	q7 = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	q8 = *(*int32)(unsafe.Add(a, uint32(eC)+8))
	cU = q6
	eD = q7
	hJ = q8
	goto fI
fQ:
	rm = m.G2
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	*(*int32)(unsafe.Add(a, uint32(rn))) = hM
	ro = m.G2
	rp = m.G2
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	*(*int32)(unsafe.Add(a, uint32(ro))) = rq + 4
	rr = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(rr)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = cU
	*(*int32)(unsafe.Add(a, uint32(eF)+4)) = eD
	*(*int32)(unsafe.Add(a, uint32(eF)+8)) = eE
	rs = m.G2
	rt = m.G2
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	*(*int32)(unsafe.Add(a, uint32(rs))) = ru + 12
	hO = 0
	goto H
fJ:
	ra = m.G2
	rb = m.G2
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	*(*int32)(unsafe.Add(a, uint32(ra))) = rc - 4
	rd = m.G2
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	hK = rf
	goto fK
fL:
	rh = *(*int32)(unsafe.Add(a, _consts[15]))
	eE = rh
	goto fM
fN:
	hM = 0
	m.StepsLeft = b - 1
	rj = Fn9443(m, eE, cU, eD, hM)
	a = m.M
	b = m.StepsLeft
	rk = m.G1
	if rk == 1 {
		goto fQ
	}
	hN = rj
	goto fO
fP:
	hO = hN
	goto H
ck:
	m.G0 = hR + 32
	m.StepsLeft = b
	return hQ
}
func Fn5801(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, dL, dM, dN, dO, dP, F, dQ, dR, dS, dT, dU, dV, dW, c, d int32
	var bO, bP, L, bQ, o, dX, dY, dZ, d0, d1, d2, d3, e, d4, d5, bR int32
	var bS, d6, am, aY, t, d7, d8, d9, an, ea, bT, bU, eb, ec, U, ed int32
	var ee, ao, ef, eg, ap, eh, bV, ei, aq, ej, aZ, ek, el, em, en, eo int32
	var bW, ep, eq, bX, bY, er, es, et, eu, ev, ew, ex, a0, ey, ez, a1 int32
	var ar, D, eA, bZ, eB, eC, a2, eD, a3, eE, a4, eF, b0, eG, eH, b1 int32
	var b2, eI, eJ, eK, eL, eM, eN, b3, eO, eP, eQ, b4, eR, eS, a5, eT int32
	var eU, as, eV, at, eW, eX, eY, eZ, e0, e1, b5, e2, w, e3, e4, e5 int32
	var e6, e7, e8, e9, b6, fa, b7, fb, fc, b8, fd, fe, ff, fg, fh, fi int32
	var fj, fk, fl, fm, fn, b9, fo, fp, fq, au, fr, av, fs, ft, ca, cb int32
	var a6, cc, cd, ce, cf, cg, x, fu, a7, fv, aw, V, fw, fx, ax, fy int32
	var ch, fz, fA, W, fB, ci, fC, fD, fE, cj, fF, ad, ck, fG, cl, cm int32
	var fH, ay, ae, fI, cn, a8, fJ, co, fK, fL, az, fM, cp, a9, fN, ba int32
	var fO, fP, X, Y, fQ, fR, fS, fT, fU, fV, bb, G, H, fW, fX, af int32
	var fY, fZ, f0, aA, f1, cq, cr, bc, f2, bd, f3, f4, f5, f6, f7, cs int32
	var f8, f9, ct, cu, ga, gb, gc, gd, ge, gf, gg, be, gh, gi, bf, aB int32
	var E, gj, cv, gk, gl, bg, gm, bh, gn, bi, gp, cw, gq, gr, cx, cy int32
	var gs, gt, gu, gv, gw, gx, cz, gy, gz, gA, gB, gC, cA, cB, bj, gD int32
	var gE, aC, gF, aD, gG, gH, gI, gJ, gK, gL, cC, gM, y, gN, gO, gP int32
	var gQ, gR, gS, gT, cD, gU, cE, gV, gW, cF, gX, gY, gZ, g0, g1, g2 int32
	var g3, g4, g5, g6, g7, cG, g8, g9, ha, aE, hb, aF, hc, hd, cH, cI int32
	var bk, cJ, cK, cL, cM, cN, bl, he, bm, p, bn, hf, hg, hh, ag, hi int32
	var Z, hj, cO, cP, cQ, cR, bo, hk, hl, hm, cS, bp, hn, z, ho, hp int32
	var hq, ah, hr, aa, hs, cT, cU, cV, cW, bq, ht, hu, hv, cX, br, aG int32
	var hw, A, hx, hy, hz, ai, hA, ab, hB, cY, cZ, c0, c1, bs, hC, hD int32
	var hE, c2, bt, aH, hF, B, hG, hH, hI, aj, hJ, v, hK, c3, c4, c5 int32
	var c6, bu, hL, hM, hN, c7, bv, aI, hO, u, hP, hQ, hR, I, hS, c8 int32
	var c9, da, db, dc, bw, hT, hU, hV, bx, hW, ac, q, r, s, hX, hY int32
	var dd, hZ, aJ, de, df, h0, h1, h2, h3, h4, h5, dg, h6, aK, aL, h7 int32
	var aM, h8, h9, ia, ib, ic, dh, id, di, ie, aN, aO, ig, aP, ih, ii int32
	var ij, ik, il, dj, im, dk, in, aQ, aR, io, aS, ip, iq, ir, is, it int32
	var dl, iu, dm, iv, aT, aU, iw, aV, ix, iy, iz, iA, iB, ak, iC, dn int32
	var iD, by, bz, iE, iF, N, O, P, Q, R, iG, iH, bA, bB, bC, bD int32
	var bE, iI, bF, iJ, do, iK, iL, f, g, h, i, j, k, iM, iN, iO int32
	var iP, iQ, iR, J, iS, iT, iU int32
	var iV, S, iW, dp, iX, dq, iY, dr, ds, dt, du, dv, bG, al, iZ, bH int64
	var i0, bI, dw, dx, dy, aW, i1, bJ, dz, C, K, i2, dA, i3, dB, i4 int64
	var dC, dD, dE, dF, dG, bK, n, i5, bL, i6, bM, dH, dI, dJ, aX, i7 int64
	var dK, bN, l int64
	_, _, _, _, _ = h1, h9, ii, iq, iy
	T = 0
	dL = m.G1
	if dL == 2 {
		goto A
	}
	c = l0
	d = l1
	bO = T
	bP = T
	L = T
	bQ = T
	o = T
	S = 0
B:
	dX = m.G1
	if dX == 2 {
		goto C
	}
	e = T
D:
	d4 = m.G1
	if d4 == 0 {
		goto E
	}
	am = bO
	aY = bP
	t = bQ
F:
	d7 = m.G1
	if d7 == 0 {
		goto G
	}
	an = aY
H:
	ea = m.G1
	bT = 0
	if base.B2i32(ea == bT)|base.B2i32(e == bT) != 0 {
		goto I
	}
	U = an
J:
	ed = m.G1
	if ed == 0 {
		goto K
	}
	ao = am
L:
	ef = m.G1
	if ef == 0 {
		goto M
	}
	ap = ao
N:
	eh = m.G1
	if eh == 0 {
		goto O
	}
	aq = ap
P:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(e == 1) != 0 {
		goto Q
	}
	bG = S
R:
	eS = m.G1
	if eS == 0 {
		goto S
	}
T:
	a5 = aq
	al = bG
g:
	eT = m.G1
	if eT == 0 {
		goto U
	}
	as = a5
V:
	eV = m.G1
	if eV == 0 {
		goto W
	}
	at = as
X:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(e == 2) != 0 {
		goto Y
	}
	av = at
Z:
	fs = m.G1
	if fs == 0 {
		goto aa
	}
	cc = av
	cd = U
	ce = L
	dz = al
ab:
	cf = cc
	cg = cd
	x = ce
	C = dz
ac:
	fu = m.G1
	if fu == 0 {
		goto ad
	}
	aw = cf
	V = cg
ae:
	fw = m.G1
	if fw == 0 {
		goto af
	}
	ax = aw
ag:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(e == 3) != 0 {
		goto ah
	}
	W = ax
ai:
	fB = m.G1
	if W != 0 {
		goto aj
	}
	ci = 1
ak:
	if ci == 0 {
		X = W
		Y = V
		goto h
	}
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(e == 4) != 0 {
		goto al
	}
am:
	fE = m.G1
	if fE == 0 {
		bb = W
		G = V
		H = x
		K = C
		goto i
	}
	cj = W
an:
	fF = m.G1
	if fF == 0 {
		goto ao
	}
	ay = cj
	ae = V
ap:
	fI = m.G1
	if ay != 0 {
		goto aq
	}
	cn = 1
ar:
	if cn != 0 {
		goto as
	}
	ba = ay
at:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(e == 6) != 0 {
		goto au
	}
av:
	X = ba
	Y = ae
h:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(e == 7) != 0 {
		goto aw
	}
ax:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(e == 8) != 0 {
		goto ay
	}
az:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(e == 9) != 0 {
		goto aA
	}
aB:
	bb = X
	G = Y
	H = x
	K = C
i:
	fW = m.G1
	if fW == 0 {
		goto aC
	}
	af = bb
aD:
	fY = m.G1
	if fY == 0 {
		goto aE
	}
	aA = af
aF:
	f1 = m.G1
	if f1 == 0 {
		goto aG
	}
	bc = aA
aH:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(e == 10) != 0 {
		goto aI
	}
	bK = K
aJ:
	gC = m.G1
	if gC == 0 {
		goto aK
	}
	cB = bc
aL:
	bj = cB
	n = bK
j:
	gD = m.G1
	if gD == 0 {
		goto aM
	}
	aC = bj
aN:
	gF = m.G1
	if gF == 0 {
		goto aO
	}
	aD = aC
aP:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(e == 11) != 0 {
		goto aQ
	}
	aF = aD
aR:
	hc = m.G1
	if hc == 0 {
		goto aS
	}
	cJ = aF
	cK = G
	cL = H
aT:
	cM = cJ
	cN = cK
	bl = cL
aU:
	he = m.G1
	if he == 0 {
		goto aV
	}
	p = cM
	bn = cN
aW:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(e == 12) != 0 {
		goto aX
	}
	ag = bn
aY:
	hi = m.G1
	if hi != 0 {
		goto aZ
	}
	Z = base.B2i32(d != p)
a0:
	hj = m.G1
	if hj == 0 {
		goto a1
	}
	bo = ag
a2:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(e == 13) != 0 {
		goto a3
	}
	cS = bo
a4:
	bp = cS
k:
	hn = m.G1
	if hn != 0 {
		goto a5
	}
	z = c + 112
a6:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(e == 14) != 0 {
		goto a7
	}
	ah = Z
a8:
	hr = m.G1
	if hr != 0 {
		goto a9
	}
	aa = base.B2i32(d != z)
ba:
	hs = m.G1
	if hs == 0 {
		goto bb
	}
	bq = ah
bc:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(e == 15) != 0 {
		goto bd
	}
	cX = z
be:
	br = cX
	aG = bq
l:
	hw = m.G1
	if hw != 0 {
		goto bf
	}
	A = c + 200
bg:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(e == 16) != 0 {
		goto bh
	}
	ai = aG
bi:
	hA = m.G1
	if hA != 0 {
		goto bj
	}
	ab = base.B2i32(d != A)
bk:
	hB = m.G1
	if hB == 0 {
		goto bl
	}
	bs = ai
bm:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(e == 17) != 0 {
		goto bn
	}
	c2 = A
bo:
	bt = c2
	aH = bs
m:
	hF = m.G1
	if hF != 0 {
		goto bp
	}
	B = c + 288
bq:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(e == 18) != 0 {
		goto br
	}
	aj = aH
bs:
	hJ = m.G1
	if hJ != 0 {
		goto bt
	}
	v = base.B2i32(d != B)
bu:
	hK = m.G1
	if hK == 0 {
		goto bv
	}
	bu = aj
bw:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(e == 19) != 0 {
		goto bx
	}
	c7 = B
by:
	bv = c7
	aI = bu
n:
	hO = m.G1
	if hO != 0 {
		goto bz
	}
	u = c + 376
bA:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(e == 20) != 0 {
		goto bB
	}
	I = aI
bC:
	hS = m.G1
	if hS == 0 {
		goto bD
	}
	bw = d
bE:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(e == 21) != 0 {
		goto bF
	}
	bx = bw
bG:
	hW = m.G1
	if hW == 0 {
		N = bx
		O = p
		P = u
		Q = I
		R = v
		goto b
	}
	ac = bx
	q = u
	r = I
	s = v
c:
	hX = m.G1
	hY = m.G1
	if hY != 0 {
		goto bH
	}
	dd = c + 88
	hZ = *(*int32)(unsafe.Add(a, uint32(dd)))
	aJ = dd
	de = base.B2i32(hZ == 0)
bI:
	if de != 0 {
		goto bJ
	}
	df = 1
bK:
	if df != 0 {
		goto o
	}
bL:
	h5 = m.G1
	if h5 == 0 {
		goto bM
	}
	aK = aJ
	aL = p
bN:
	h7 = m.G1
	if h7 == 0 {
		goto bO
	}
	aM = aL
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(e == 23) != 0 {
		goto bP
	}
bQ:
	ib = m.G1
	if ib == 0 {
		goto bR
	}
bS:
	dh = aM
bT:
	id = m.G1
	if id == 0 {
		goto bU
	}
	aN = aK
	aO = dh
bV:
	ig = m.G1
	if ig == 0 {
		goto bW
	}
	aP = aO
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(e == 24) != 0 {
		goto bX
	}
bY:
	ik = m.G1
	if ik == 0 {
		goto bZ
	}
b0:
	dj = aP
b1:
	im = m.G1
	if im == 0 {
		goto b2
	}
	aQ = aN
	aR = dj
b3:
	io = m.G1
	if io == 0 {
		goto b4
	}
	aS = aR
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(e == 25) != 0 {
		goto b5
	}
b6:
	is = m.G1
	if is == 0 {
		goto b7
	}
b8:
	dl = aS
b9:
	iu = m.G1
	if iu == 0 {
		goto ca
	}
	aT = aQ
	aU = dl
cb:
	iw = m.G1
	if iw == 0 {
		goto cc
	}
	aV = aU
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(e == 26) != 0 {
		goto cd
	}
ce:
	iA = m.G1
	if iA == 0 {
		goto cf
	}
cg:
	ak = aV
ch:
	iC = m.G1
	if iC == 0 {
		goto ci
	}
	bz = aT
cj:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(e == 27) != 0 {
		goto ck
	}
cl:
	N = bz
	O = ak
	P = q
	Q = r
	R = s
b:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(e == 28) != 0 {
		goto cm
	}
cn:
	bA = N
	bB = O
	bC = P
	bD = Q
	bE = R
	bN = n
t:
	iI = m.G1
	if iI != 0 {
		goto co
	}
	bF = t + 12
cp:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(e == 29) != 0 {
		goto cq
	}
f:
	iL = m.G1
	if iL == 0 {
		goto cr
	}
cs:
	m.StepsLeft = b
	return
A:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 36
	dP = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(F)))
	dR = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(F)+16))
	dU = *(*int32)(unsafe.Add(a, uint32(F)+20))
	dV = *(*int32)(unsafe.Add(a, uint32(F)+24))
	iV = *(*int64)(unsafe.Add(a, uint32(F)+28))
	dW = *(*int32)(unsafe.Add(a, uint32(F)+4))
	c = dQ
	d = dW
	bO = dR
	bP = dS
	L = dT
	bQ = dU
	o = dV
	S = iV
	goto B
a:
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = k
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 4
	iR = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(J))) = c
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(J)+28)) = l
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 36
	m.StepsLeft = b
	return
C:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	e = d3
	goto D
E:
	d5 = m.G0
	bR = d5 - 48
	m.G0 = bR
	bS = c + 1400
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	am = bS
	aY = d6
	t = bR
	goto F
G:
	if aY == 0 {
		goto ct
	}
cu:
	an = t + 12
	goto H
ct:
	d8 = *(*int32)(unsafe.Add(a, uint32(d+52)))
	if d8 != 0 {
		goto f
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c+1340)))
	if d9 == 0 {
		goto f
	}
	goto cu
I:
	bU = 1
	m.StepsLeft = b - 1
	eb = Fn5803(m, c, bU, an)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == bU {
		f = d
		g = am
		h = an
		i = L
		j = o
		l = S
		k = 0
		goto a
	}
	U = eb
	goto J
K:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	ao = base.B2i32(ee != 1)
	goto L
M:
	if ao != 0 {
		bb = ao
		G = U
		H = L
		K = S
		goto i
	}
	eg = *(*int32)(unsafe.Add(a, uint32(c+560)))
	ap = base.B2i32(eg == 0)
	goto N
O:
	if ap != 0 {
		a5 = ap
		al = S
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c+572)))
	ei = base.B2i32(bV == 0)
	if bV == 0 {
		a5 = ei
		al = S
		goto g
	}
	aq = c + 696
	goto P
Q:
	aZ = 0
	ek = m.G1
	if ek == 2 {
		goto cv
	}
	bX = aZ
	bY = aZ
cw:
	er = m.G1
	if er == 2 {
		goto cx
	}
	a0 = aZ
cy:
	ey = m.G1
	if ey == 0 {
		goto cz
	}
	ar = bX
	D = bY
cA:
	eA = m.G1
	bZ = 0
	if base.B2i32(eA == bZ)|base.B2i32(a0 == bZ) != 0 {
		goto cB
	}
	a2 = ar
cC:
	eD = m.G1
	if eD != 0 {
		goto cD
	}
	a3 = base.B2i32(a2 == 0)
cE:
	eE = m.G1
	if eE == 0 {
		goto cF
	}
	a4 = a3
cG:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(a0 == 1) != 0 {
		goto cH
	}
u:
	eH = m.G1
	if eH == 0 {
		goto cI
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	b4 = 1
	eR = m.G1
	if eR == b4 {
		f = d
		g = aq
		h = U
		i = L
		j = o
		l = S
		k = b4
		goto a
	}
	bG = dv
	goto R
cv:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 8
	eo = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(bW)))
	eq = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	bX = eq
	bY = ep
	goto cw
w:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = b2
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = D
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = b1
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 8
	dv = 0
	goto v
cx:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	a0 = ex
	goto cy
cz:
	ez = m.G0
	a1 = ez - 32
	m.G0 = a1
	ar = a1 + 16
	D = a1
	goto cA
cB:
	m.StepsLeft = b - 1
	eB = Fn12369(m, 28445120, ar)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		b1 = ar
		b2 = 0
		goto w
	}
	a2 = eB
	goto cC
cD:
	a3 = a2
	goto cE
cF:
	if a3 != 0 {
		goto u
	}
	a4 = D + 16
	goto cG
cH:
	m.StepsLeft = b - 1
	Fn10254(m, a4)
	a = m.M
	b = m.StepsLeft
	b0 = 1
	eG = m.G1
	if eG == b0 {
		b1 = a4
		b2 = b0
		goto w
	}
	goto u
cI:
	iW = *(*int64)(unsafe.Add(a, uint32(D)+16))
	dp = 0
	m.StepsLeft = b - 1
	Fn12652(m, D, iW, dp, 1000000000, dp)
	a = m.M
	b = m.StepsLeft
	iX = int64(*(*int32)(unsafe.Add(a, uint32(D)+24)))
	dq = *(*int64)(unsafe.Add(a, uint32(D)))
	iY = *(*int64)(unsafe.Add(a, uint32(D)+8))
	m.G0 = D + 32
	dr = iX + dq
	ds = -1
	if uint64(dr) < uint64(dq) {
		goto cJ
	}
	dt = dr
cK:
	if iY != 0 {
		goto cL
	}
	du = dt
cM:
	dv = du
	goto v
cJ:
	dt = ds
	goto cK
cL:
	du = ds
	goto cM
S:
	*(*int64)(unsafe.Add(a, uint32(aq))) = bG
	goto T
U:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(c+17))))
	as = base.B2i32(eU&64 == 0)
	goto V
W:
	if as != 0 {
		cf = as
		cg = U
		x = L
		C = al
		goto ac
	}
	at = t + 16
	goto X
Y:
	eX = m.G1
	if eX == 2 {
		goto cN
	}
	w = at
	bH = 0
cO:
	e3 = m.G1
	if e3 == 2 {
		goto cP
	}
	b6 = 0
cQ:
	fa = m.G1
	if fa != 0 {
		goto cR
	}
	b7 = 0
cS:
	fb = m.G1
	if fb == 0 {
		goto cT
	}
cU:
	fc = m.G1
	b8 = 0
	if base.B2i32(fc == b8)|base.B2i32(b6 == b8) != 0 {
		goto cV
	}
	bI = bH
cW:
	fe = m.G1
	if fe == 0 {
		goto cX
	}
cY:
	fg = m.G1
	if fg == 0 {
		goto cZ
	}
c0:
	fh = m.G1
	if fh == 0 {
		goto c1
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fr = m.G1
	if fr == 1 {
		f = d
		g = at
		h = U
		i = L
		j = o
		l = al
		k = 2
		goto a
	}
	av = au
	goto Z
cN:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 12
	e1 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(b5)))
	iZ = *(*int64)(unsafe.Add(a, uint32(b5)+4))
	w = e2
	bH = iZ
	goto cO
c2:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = 0
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = w
	*(*int64)(unsafe.Add(a, uint32(b9)+4)) = bH
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 12
	au = 0
	goto d
cP:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 4
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	b6 = e9
	goto cQ
cR:
	b7 = 1
	goto cS
cT:
	switch b7 {
	case 0:
	case 1:
		goto cY
	default:
		goto c0
	}
	goto cU
cV:
	m.StepsLeft = b - 1
	i0 = Fn12332(m)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		goto c2
	}
	bI = i0
	goto cW
cX:
	dw = 0
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = dw
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = dw
	dx = 1000000000
	dy = base.I64_div_u_s(bI, dx)
	*(*int64)(unsafe.Add(a, uint32(w))) = dy
	ff = base.I32_div_u_s(base.I32_wrap_i64(bI-dy*dx), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = base.I64_extend_i32_u(ff)
	au = 0
	goto d
cZ:
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = aW
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = aW
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(w))) = aW
	au = 0
	goto d
c1:
	*(*int32)(unsafe.Add(a, _consts[21])) = 28
	au = -1
	goto d
aa:
	ft = *(*int32)(unsafe.Add(a, uint32(t)+24))
	i1 = *(*int64)(unsafe.Add(a, uint32(t)+16))
	if av != 0 {
		goto c3
	}
	bJ = i1
c4:
	*(*int64)(unsafe.Add(a, uint32(c+728))) = bJ
	ca = c + 736
	cb = ft * 1000
	if av != 0 {
		goto c5
	}
	a6 = cb
c6:
	*(*int32)(unsafe.Add(a, uint32(ca))) = a6
	cc = a6
	cd = cb
	ce = ca
	dz = bJ
	goto ab
c3:
	bJ = 0
	goto c4
c5:
	a6 = 0
	goto c6
ad:
	a7 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = a7
	*(*int32)(unsafe.Add(a, uint32(c+1348))) = a7
	fv = *(*int32)(unsafe.Add(a, uint32(d+52)))
	aw = base.B2i32(fv == 0)
	V = a7
	goto ae
af:
	if aw != 0 {
		cj = aw
		goto an
	}
	fx = *(*int32)(unsafe.Add(a, uint32(c+1324)))
	ax = fx
	goto ag
ah:
	ch = 1
	m.StepsLeft = b - 1
	fz = Fn5804(m, c, ch, ax)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == ch {
		f = d
		g = ax
		h = V
		i = x
		j = o
		l = C
		k = 3
		goto a
	}
	W = fz
	goto ai
aj:
	ci = fB
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5805(m, c)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		f = d
		g = W
		h = V
		i = x
		j = o
		l = C
		k = 4
		goto a
	}
	goto am
ao:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(c+452))) = ad
	*(*int32)(unsafe.Add(a, uint32(c+364))) = ad
	*(*int32)(unsafe.Add(a, uint32(c+276))) = ad
	*(*int32)(unsafe.Add(a, uint32(c+188))) = ad
	*(*int32)(unsafe.Add(a, uint32(c+100))) = ad
	ck = d + 12
	fG = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = 1
	cm = fG + cl
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(c+1400))))
	ay = base.B2i32(fH != cl)
	ae = cm
	goto ap
aq:
	cn = fI
	goto ar
as:
	a8 = ay
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(e == 5) != 0 {
		goto c8
	}
	az = a8
c9:
	fM = m.G1
	if fM == 0 {
		goto da
	}
	a9 = az
db:
	fN = m.G1
	if fN == 0 {
		X = a9
		Y = ae
		goto h
	}
	ba = a9
	goto at
c8:
	co = 1
	m.StepsLeft = b - 1
	fK = Fn5804(m, c, co, 2147483647)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == co {
		f = d
		g = a8
		h = ae
		i = x
		j = o
		l = C
		k = 5
		goto a
	}
	az = fK
	goto c9
da:
	cp = base.B2i32(az == 0)
	if az == 0 {
		a8 = cp
		goto c7
	}
	a9 = cp
	goto db
au:
	m.StepsLeft = b - 1
	Fn5806(m, c)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		f = d
		g = ba
		h = ae
		i = x
		j = o
		l = C
		k = 6
		goto a
	}
	goto av
aw:
	m.StepsLeft = b - 1
	Fn5807(m, c)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		f = d
		g = X
		h = Y
		i = x
		j = o
		l = C
		k = 7
		goto a
	}
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn5805(m, c)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		f = d
		g = X
		h = Y
		i = x
		j = o
		l = C
		k = 8
		goto a
	}
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5808(m, c)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		f = d
		g = X
		h = Y
		i = x
		j = o
		l = C
		k = 9
		goto a
	}
	goto aB
aC:
	fX = *(*int32)(unsafe.Add(a, uint32(d+52)))
	af = fX
	goto aD
aE:
	if af != 0 {
		bA = d
		bB = af
		bC = G
		bD = H
		bE = o
		bN = K
		goto t
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(c+1340)))
	if fZ == 0 {
		bA = d
		bB = af
		bC = G
		bD = H
		bE = o
		bN = K
		goto t
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(c+560)))
	aA = base.B2i32(f0 == 0)
	goto aF
aG:
	if aA != 0 {
		bj = aA
		n = K
		goto j
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c+572)))
	cr = base.B2i32(cq == 0)
	if cq == 0 {
		bj = cr
		n = K
		goto j
	}
	bc = cr
	goto aH
aI:
	bd = 0
	f3 = m.G1
	if f3 == 2 {
		goto dc
	}
	ct = bd
	cu = bd
dd:
	ga = m.G1
	if ga == 2 {
		goto de
	}
	be = bd
df:
	gh = m.G1
	if gh == 0 {
		goto dg
	}
	aB = ct
	E = cu
dh:
	gj = m.G1
	cv = 0
	if base.B2i32(gj == cv)|base.B2i32(be == cv) != 0 {
		goto di
	}
	bg = aB
dj:
	gm = m.G1
	if gm != 0 {
		goto dk
	}
	bh = base.B2i32(bg == 0)
dl:
	gn = m.G1
	if gn == 0 {
		goto dm
	}
	bi = bh
dn:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(be == 1) != 0 {
		goto do
	}
x:
	gr = m.G1
	if gr == 0 {
		goto dp
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	gB = m.G1
	if gB == 1 {
		f = d
		g = bc
		h = G
		i = H
		j = o
		l = K
		k = 10
		goto a
	}
	bK = dG
	goto aJ
dc:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 8
	f7 = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(f7)))
	f8 = *(*int32)(unsafe.Add(a, uint32(cs)))
	f9 = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	ct = f9
	cu = f8
	goto dd
z:
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = cy
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 4
	gx = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = E
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = cx
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 8
	dG = 0
	goto y
de:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 4
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	be = gg
	goto df
dg:
	gi = m.G0
	bf = gi - 32
	m.G0 = bf
	aB = bf + 16
	E = bf
	goto dh
di:
	m.StepsLeft = b - 1
	gk = Fn12369(m, 28445120, aB)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		cx = aB
		cy = 0
		goto z
	}
	bg = gk
	goto dj
dk:
	bh = bg
	goto dl
dm:
	if bh != 0 {
		goto x
	}
	bi = E + 16
	goto dn
do:
	m.StepsLeft = b - 1
	Fn10254(m, bi)
	a = m.M
	b = m.StepsLeft
	cw = 1
	gq = m.G1
	if gq == cw {
		cx = bi
		cy = cw
		goto z
	}
	goto x
dp:
	i2 = *(*int64)(unsafe.Add(a, uint32(E)+16))
	dA = 0
	m.StepsLeft = b - 1
	Fn12652(m, E, i2, dA, 1000000000, dA)
	a = m.M
	b = m.StepsLeft
	i3 = int64(*(*int32)(unsafe.Add(a, uint32(E)+24)))
	dB = *(*int64)(unsafe.Add(a, uint32(E)))
	i4 = *(*int64)(unsafe.Add(a, uint32(E)+8))
	m.G0 = E + 32
	dC = i3 + dB
	dD = -1
	if uint64(dC) < uint64(dB) {
		goto dq
	}
	dE = dC
dr:
	if i4 != 0 {
		goto ds
	}
	dF = dE
dt:
	dG = dF
	goto y
dq:
	dE = dD
	goto dr
ds:
	dF = dD
	goto dt
aK:
	*(*int64)(unsafe.Add(a, uint32(c+664))) = 0
	cA = c + 704
	*(*int64)(unsafe.Add(a, uint32(cA))) = bK
	cB = cA
	goto aL
aM:
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(c+17))))
	aC = base.B2i32(gE&64 == 0)
	goto aN
aO:
	if aC != 0 {
		cM = aC
		cN = G
		bl = H
		goto aU
	}
	aD = t + 16
	goto aP
aQ:
	gH = m.G1
	if gH == 2 {
		goto du
	}
	y = aD
	bL = 0
dv:
	gN = m.G1
	if gN == 2 {
		goto dw
	}
	cD = 0
dx:
	gU = m.G1
	if gU != 0 {
		goto dy
	}
	cE = 0
dz:
	gV = m.G1
	if gV == 0 {
		goto dA
	}
dB:
	gW = m.G1
	cF = 0
	if base.B2i32(gW == cF)|base.B2i32(cD == cF) != 0 {
		goto dC
	}
	bM = bL
dD:
	gY = m.G1
	if gY == 0 {
		goto dE
	}
dF:
	g0 = m.G1
	if g0 == 0 {
		goto dG
	}
dH:
	g1 = m.G1
	if g1 == 0 {
		goto dI
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	hb = m.G1
	if hb == 1 {
		f = d
		g = aD
		h = G
		i = H
		j = o
		l = n
		k = 11
		goto a
	}
	aF = aE
	goto aR
du:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 12
	gL = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(gL)))
	gM = *(*int32)(unsafe.Add(a, uint32(cC)))
	i5 = *(*int64)(unsafe.Add(a, uint32(cC)+4))
	y = gM
	bL = i5
	goto dv
dJ:
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = 0
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 4
	g7 = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = y
	*(*int64)(unsafe.Add(a, uint32(cG)+4)) = bL
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 12
	aE = 0
	goto e
dw:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 4
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	cD = gT
	goto dx
dy:
	cE = 1
	goto dz
dA:
	switch cE {
	case 0:
	case 1:
		goto dF
	default:
		goto dH
	}
	goto dB
dC:
	m.StepsLeft = b - 1
	i6 = Fn12332(m)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		goto dJ
	}
	bM = i6
	goto dD
dE:
	dH = 0
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = dH
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = dH
	dI = 1000000000
	dJ = base.I64_div_u_s(bM, dI)
	*(*int64)(unsafe.Add(a, uint32(y))) = dJ
	gZ = base.I32_div_u_s(base.I32_wrap_i64(bM-dJ*dI), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = base.I64_extend_i32_u(gZ)
	aE = 0
	goto e
dG:
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = aX
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = aX
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = aX
	*(*int64)(unsafe.Add(a, uint32(y))) = aX
	aE = 0
	goto e
dI:
	*(*int32)(unsafe.Add(a, _consts[21])) = 28
	aE = -1
	goto e
aS:
	hd = *(*int32)(unsafe.Add(a, uint32(t)+24))
	i7 = *(*int64)(unsafe.Add(a, uint32(t)+16))
	if aF != 0 {
		goto dK
	}
	dK = i7
dL:
	*(*int64)(unsafe.Add(a, uint32(c+752))) = dK
	cH = c + 760
	cI = hd * 1000
	if aF != 0 {
		goto dM
	}
	bk = cI
dN:
	*(*int32)(unsafe.Add(a, uint32(cH))) = bk
	cJ = bk
	cK = cI
	cL = cH
	goto aT
dK:
	dK = 0
	goto dL
dM:
	bk = 0
	goto dN
aV:
	bm = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bm
	*(*int32)(unsafe.Add(a, uint32(c+1348))) = bm
	p = c + 24
	bn = bm
	goto aW
aX:
	m.StepsLeft = b - 1
	hg = Fn5809(m, c, p)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		f = d
		g = p
		h = bn
		i = bl
		j = o
		l = n
		k = 12
		goto a
	}
	ag = hg
	goto aY
aZ:
	Z = bl
	goto a0
a1:
	if Z != 0 {
		bp = ag
		goto k
	}
	if ag != 0 {
		bp = ag
		goto k
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c+464)))
	if cO == 0 {
		goto dO
	}
	cR = cO
dP:
	bo = cR
	goto a2
dO:
	cP = *(*int32)(unsafe.Add(a, uint32(c+548)))
	cQ = base.B2i32(cP == 0)
	if cP == 0 {
		ac = d
		q = cQ
		r = Z
		s = o
		goto c
	}
	cR = cQ
	goto dP
a3:
	m.StepsLeft = b - 1
	hl = Fn5802(m, c, p)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		f = d
		g = p
		h = bo
		i = Z
		j = o
		l = n
		k = 13
		goto a
	}
	cS = hl
	goto a4
a5:
	z = bp
	goto a6
a7:
	m.StepsLeft = b - 1
	hp = Fn5809(m, c, z)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		f = d
		g = p
		h = z
		i = Z
		j = o
		l = n
		k = 14
		goto a
	}
	ah = hp
	goto a8
a9:
	aa = o
	goto ba
bb:
	if aa != 0 {
		br = z
		aG = ah
		goto l
	}
	if ah != 0 {
		br = z
		aG = ah
		goto l
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c+464)))
	if cT == 0 {
		goto dQ
	}
	cW = cT
dR:
	bq = cW
	goto bc
dQ:
	cU = *(*int32)(unsafe.Add(a, uint32(c+548)))
	cV = base.B2i32(cU == 0)
	if cU == 0 {
		ac = d
		q = z
		r = cV
		s = aa
		goto c
	}
	cW = cV
	goto dR
bd:
	m.StepsLeft = b - 1
	hu = Fn5802(m, c, z)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		f = d
		g = p
		h = z
		i = bq
		j = aa
		l = n
		k = 15
		goto a
	}
	cX = hu
	goto be
bf:
	A = br
	goto bg
bh:
	m.StepsLeft = b - 1
	hy = Fn5809(m, c, A)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		f = d
		g = p
		h = A
		i = aG
		j = aa
		l = n
		k = 16
		goto a
	}
	ai = hy
	goto bi
bj:
	ab = aa
	goto bk
bl:
	if ab != 0 {
		bt = A
		aH = ai
		goto m
	}
	if ai != 0 {
		bt = A
		aH = ai
		goto m
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c+464)))
	if cY == 0 {
		goto dS
	}
	c1 = cY
dT:
	bs = c1
	goto bm
dS:
	cZ = *(*int32)(unsafe.Add(a, uint32(c+548)))
	c0 = base.B2i32(cZ == 0)
	if cZ == 0 {
		ac = d
		q = A
		r = c0
		s = ab
		goto c
	}
	c1 = c0
	goto dT
bn:
	m.StepsLeft = b - 1
	hD = Fn5802(m, c, A)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		f = d
		g = p
		h = A
		i = bs
		j = ab
		l = n
		k = 17
		goto a
	}
	c2 = hD
	goto bo
bp:
	B = bt
	goto bq
br:
	m.StepsLeft = b - 1
	hH = Fn5809(m, c, B)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		f = d
		g = p
		h = B
		i = aH
		j = ab
		l = n
		k = 18
		goto a
	}
	aj = hH
	goto bs
bt:
	v = ab
	goto bu
bv:
	if v != 0 {
		bv = B
		aI = aj
		goto n
	}
	if aj != 0 {
		bv = B
		aI = aj
		goto n
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c+464)))
	if c3 == 0 {
		goto dU
	}
	c6 = c3
dV:
	bu = c6
	goto bw
dU:
	c4 = *(*int32)(unsafe.Add(a, uint32(c+548)))
	c5 = base.B2i32(c4 == 0)
	if c4 == 0 {
		ac = d
		q = B
		r = c5
		s = v
		goto c
	}
	c6 = c5
	goto dV
bx:
	m.StepsLeft = b - 1
	hM = Fn5802(m, c, B)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		f = d
		g = p
		h = B
		i = bu
		j = v
		l = n
		k = 19
		goto a
	}
	c7 = hM
	goto by
bz:
	u = bv
	goto bA
bB:
	m.StepsLeft = b - 1
	hQ = Fn5809(m, c, u)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		f = d
		g = p
		h = u
		i = aI
		j = v
		l = n
		k = 20
		goto a
	}
	I = hQ
	goto bC
bD:
	c8 = base.B2i32(d != u)
	if d != u {
		N = c8
		O = p
		P = u
		Q = I
		R = v
		goto b
	}
	if I != 0 {
		N = c8
		O = p
		P = u
		Q = I
		R = v
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c+464)))
	if c9 == 0 {
		goto dW
	}
	dc = c9
dX:
	bw = dc
	goto bE
dW:
	da = *(*int32)(unsafe.Add(a, uint32(c+548)))
	db = base.B2i32(da == 0)
	if da == 0 {
		ac = db
		q = u
		r = I
		s = v
		goto c
	}
	dc = db
	goto dX
bF:
	m.StepsLeft = b - 1
	hU = Fn5802(m, c, u)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		f = bw
		g = p
		h = u
		i = I
		j = v
		l = n
		k = 21
		goto a
	}
	bx = hU
	goto bG
bH:
	aJ = ac
	de = q
	goto bI
bJ:
	df = hX
	goto bK
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(e == 22) != 0 {
		goto dY
	}
dZ:
	h3 = m.G1
	if h3 == 0 {
		goto d0
	}
d1:
	goto bL
dY:
	m.StepsLeft = b - 1
	h1 = Fn5809(m, c, p)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		f = aJ
		g = p
		h = q
		i = r
		j = s
		l = n
		k = 22
		goto a
	}
	goto dZ
d0:
	h4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if h4 != 0 {
		goto o
	}
	goto d1
bM:
	dg = c + 176
	h6 = *(*int32)(unsafe.Add(a, uint32(dg)))
	aK = dg
	aL = base.B2i32(h6 == 0)
	goto bN
bO:
	if aL != 0 {
		dh = aL
		goto bT
	}
	aM = c + 112
	goto p
bP:
	m.StepsLeft = b - 1
	h9 = Fn5809(m, c, aM)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		f = aK
		g = aM
		h = q
		i = r
		j = s
		l = n
		k = 23
		goto a
	}
	goto bQ
bR:
	ic = *(*int32)(unsafe.Add(a, uint32(aK)))
	if ic != 0 {
		goto p
	}
	goto bS
bU:
	di = c + 264
	ie = *(*int32)(unsafe.Add(a, uint32(di)))
	aN = di
	aO = base.B2i32(ie == 0)
	goto bV
bW:
	if aO != 0 {
		dj = aO
		goto b1
	}
	aP = c + 200
	goto q
bX:
	m.StepsLeft = b - 1
	ii = Fn5809(m, c, aP)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		f = aN
		g = aP
		h = q
		i = r
		j = s
		l = n
		k = 24
		goto a
	}
	goto bY
bZ:
	il = *(*int32)(unsafe.Add(a, uint32(aN)))
	if il != 0 {
		goto q
	}
	goto b0
b2:
	dk = c + 352
	in = *(*int32)(unsafe.Add(a, uint32(dk)))
	aQ = dk
	aR = base.B2i32(in == 0)
	goto b3
b4:
	if aR != 0 {
		dl = aR
		goto b9
	}
	aS = c + 288
	goto r
b5:
	m.StepsLeft = b - 1
	iq = Fn5809(m, c, aS)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		f = aQ
		g = aS
		h = q
		i = r
		j = s
		l = n
		k = 25
		goto a
	}
	goto b6
b7:
	it = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if it != 0 {
		goto r
	}
	goto b8
ca:
	dm = c + 440
	iv = *(*int32)(unsafe.Add(a, uint32(dm)))
	aT = dm
	aU = base.B2i32(iv == 0)
	goto cb
cc:
	if aU != 0 {
		ak = aU
		goto ch
	}
	aV = c + 376
	goto s
cd:
	m.StepsLeft = b - 1
	iy = Fn5809(m, c, aV)
	a = m.M
	b = m.StepsLeft
	iz = m.G1
	if iz == 1 {
		f = aT
		g = aV
		h = q
		i = r
		j = s
		l = n
		k = 26
		goto a
	}
	goto ce
cf:
	iB = *(*int32)(unsafe.Add(a, uint32(aT)))
	if iB != 0 {
		goto s
	}
	goto cg
ci:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	iD = base.B2i32(dn&3 == 0)
	if dn&3 == 0 {
		N = iD
		O = ak
		P = q
		Q = r
		R = s
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(c+1340)))
	if by != 0 {
		N = by
		O = ak
		P = q
		Q = r
		R = s
		goto b
	}
	bz = by
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn5810(m, c)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		f = bz
		g = ak
		h = q
		i = r
		j = s
		l = n
		k = 27
		goto a
	}
	goto cl
cm:
	m.StepsLeft = b - 1
	Fn5811(m, c)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		f = N
		g = O
		h = P
		i = Q
		j = R
		l = n
		k = 28
		goto a
	}
	goto cn
co:
	bF = bA
	goto cp
cq:
	do = 1
	m.StepsLeft = b - 1
	Fn5577(m, c, do, bF)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == do {
		f = bF
		g = bB
		h = bC
		i = bD
		j = bE
		l = bN
		k = 29
		goto a
	}
	goto f
cr:
	m.G0 = t + 48
	goto cs
}
func Fn6257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, gc, gd, ge, gf, gg, y, gh, gi, gj, gk, gl, gm, gn, gp, gq int32
	var gr, gs, gt, gu, gv, gw, a1, b0, b1, b2, b3, ac, dB, dC, dD, b4 int32
	var b5, a2, b6, b7, b8, gx, gy, gz, gA, gB, gC, gD, e, gE, dE, b9 int32
	var dF, ca, cb, c, gF, dG, cc, gG, gH, gI, gJ, gK, dH, gL, gM, dI int32
	var dJ, gN, gO, gP, gQ, gR, gS, gT, dK, gU, gV, a3, gW, cd, dL, gX int32
	var gY, ce, cf, a4, gZ, dM, g0, g1, cg, g2, dN, g3, g4, dO, a5, g5 int32
	var g6, g7, g8, g9, ha, hb, dP, hc, hd, he, ch, hf, L, hg, hh, ci int32
	var dQ, dR, hi, hj, cj, ck, ad, hk, dS, cl, dT, cm, dU, dV, dW, dX int32
	var dY, v, f, d, dZ, ae, t, aq, N, O, G, D, hl, ar, hm, hn int32
	var cn, ho, hp, hq, hr, hs, d0, ht, hu, H, as, hv, hw, hx, hy, hz int32
	var hA, hB, co, hC, cp, hD, hE, d1, d2, d3, hF, hG, hH, d4, hI, hJ int32
	var d5, a6, hK, d6, hL, d7, hM, P, hN, cq, hO, d8, d9, af, hP, ea int32
	var eb, hQ, hR, hS, hT, hU, hV, ec, hW, hX, hY, cr, ed, hZ, E, h0 int32
	var a7, h1, a8, h2, h3, h4, h5, ee, U, h6, cs, a9, ef, eg, eh, ei int32
	var ej, ek, at, h7, ba, h8, ct, h9, ia, ib, ic, id, el, ie, ig, bb int32
	var em, ih, ii, ij, ik, il, im, in, en, io, eo, V, ep, ip, iq, ir int32
	var eq, is, it, cu, iu, er, iv, iw, ix, iy, iz, iA, iB, es, iC, iD int32
	var iE, et, iF, eu, iG, bc, iH, bd, iI, iJ, iK, iL, iM, cv, iN, iO int32
	var iP, au, ev, ew, iQ, iR, iS, iT, iU, iV, iW, av, iX, iY, ex, ey int32
	var W, ez, aw, iZ, i0, i1, eA, i2, i3, cw, i4, be, i5, ax, i6, i7 int32
	var eB, i8, bf, i9, eC, ja, bg, jb, jc, jd, cx, je, cy, jf, jg, jh int32
	var bh, bi, bj, ji, jj, jk, jl, jm, jn, cz, jo, jp, jq, eD, jr, ay int32
	var js, jt, ju, Q, jv, jw, eE, eF, eG, eH, jx, cA, bk, ag, az, bl int32
	var jy, eI, jz, ah, bm, aA, jA, eJ, jB, jC, jD, jE, jF, eK, jG, jH int32
	var bn, eL, jI, cB, jJ, jK, jL, jM, jN, jO, jP, jQ, eM, jR, jS, cC int32
	var jT, eN, jU, jV, cD, jW, jX, jY, jZ, j0, j1, eO, j2, j3, j4, eP int32
	var j5, aB, j6, aC, aD, aE, j7, j8, j9, eQ, aF, cE, eR, cF, cG, ka int32
	var eS, bo, bp, kb, kc, kd, cH, ke, kf, kg, kh, ki, eT, kj, kk, eU int32
	var eV, kl, km, kn, ko, kp, kq, kr, eW, ks, kt, bq, ku, cI, eX, kv int32
	var kw, cJ, cK, br, kx, eY, ky, kz, cL, kA, eZ, kB, kC, e0, bs, kD int32
	var kE, kF, kG, kH, kI, kJ, e1, kK, kL, kM, cM, kN, e2, J, kO, kP int32
	var cN, e3, e4, kQ, kR, cO, cP, ai, e5, e6, bt, bu, e7, e8, bv, aj int32
	var z, A, w, u, x, kS, cQ, kT, R, e9, bw, fa, S, fb, kU, cR int32
	var fc, fd, kV, kW, cS, cT, ak, fe, ff, fg, fh, cU, bx, by, bz, kX int32
	var kY, bA, kZ, k0, k1, X, k2, k3, fi, fj, k4, bB, cV, k5, k6, k7 int32
	var C, cW, bC, k8, k9, bD, la, lb, lc, al, ld, le, aG, fk, lf, lg int32
	var lh, am, fl, li, bE, lj, lk, ll, lm, fm, bF, ln, fn, bG, K, lo int32
	var fo, fp, lp, cX, lq, lr, ls, lt, lu, cY, lv, lw, lx, aH, fq, fr int32
	var ly, lz, lA, lB, lC, lD, lE, fs, lF, ft, lG, bH, bI, lH, fu, cZ int32
	var lI, lJ, Y, lK, c0, fv, lL, fw, fx, lM, lN, lO, lP, lQ, lR, c1 int32
	var lS, lT, lU, fy, lV, fz, fA, c2, lW, c3, aI, fB, fC, fD, fE, fF int32
	var fG, fH, fI, fJ, c4, aJ, T, aK, lX, bJ, lY, lZ, l6, c5, aL, l7 int32
	var c6, fK, fL, l8, l9, c7, c8, aM, bK, bL, c9, da, ma, bM, I, db int32
	var Z, mb, mc, md, aN, me, fM, mf, bN, aO, aP, mg, mh, mi, dc, mj int32
	var fN, fO, mk, fP, bO, bP, dd, ml, mm, mn, fQ, an, bQ, bR, aQ, aa int32
	var bS, ao, aR, mo, mp, mq, bT, aS, aT, mr, de, ms, mt, mu, mv, mw int32
	var aU, mx, my, mz, mA, mB, ab, aV, ap, fR, fS, mC, mD, mE, mF, mG int32
	var mH, mI, bU, mJ, fT, bV, aW, mK, mL, fU, df, mM, fV, mN, mO, aX int32
	var mP, mQ, fW, fX, mR, bW, dg, mS, fY, mT, mU, aY, dh, mV, di, fZ int32
	var bX, aZ, mW, f0, f1, f2, mX, mY, dj, mZ, m0, m1, dk, dl, dm, m2 int32
	var m3, m4, m5, m6, m7, a0, m8, m9, na, nb, nc, nd, ne, nf, f3, dn int32
	var do, dp, dq, dr, ds, dt, ng, nh, bY, ni, nj, nk, f4, du, dv, dw int32
	var dx, f5, dy, dz, nl, nm, bZ, nn, no, np, f6, f7, f8, f9, dA, ga int32
	var gb, nq, g, h, i, j, k, l, n, o, p, q, r, s, nr, ns int32
	var nt, nu, nv, nw, B, nx, ny, nz int32
	F = 0
	gc = m.G1
	if gc == 2 {
		goto P
	}
	a1 = l0
	b0 = l1
	b1 = l2
	b2 = l3
	b3 = l4
	ac = l5
	dB = F
	dC = F
	dD = F
	b4 = F
	b5 = F
	a2 = F
	b6 = F
	b7 = F
	b8 = F
Q:
	gx = m.G1
	if gx == 2 {
		goto R
	}
	e = F
S:
	gE = m.G1
	if gE == 0 {
		goto T
	}
	ca = dB
	cb = dC
	c = dD
U:
	gF = m.G1
	dG = 0
	if base.B2i32(gF == dG)|base.B2i32(e == dG) != 0 {
		goto V
	}
	L = b4
W:
	hg = m.G1
	if hg == 0 {
		goto X
	}
	dU = ca
	dV = L
	dW = b5
	dX = a2
	dY = b7
Y:
	v = a1
	f = b0
	d = b1
	dZ = dU
	ae = cb
	t = dV
	aq = dW
	N = dX
	O = b6
	G = dY
	D = b8
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hl = m.G1
	if hl != 0 {
		goto aa
	}
	ar = base.B2i32(ae != 2)
ab:
	hm = m.G1
	if ar|hm == 0 {
		goto ac
	}
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(e == 1) != 0 {
		goto ad
	}
	E = ae
ae:
	h0 = m.G1
	if h0 != 0 {
		goto af
	}
	a7 = base.B2i32(E == 2)
ag:
	h1 = m.G1
	if h1 == 0 {
		goto ah
	}
	a8 = a7
ai:
	h2 = m.G1
	if h2|a8 != 0 {
		goto aj
	}
	U = E >> 1
ak:
	h6 = m.G1
	if h6 == 0 {
		goto al
	}
	ek = a8
	at = U
am:
	h7 = m.G1
	if h7 != 0 {
		goto an
	}
	ba = c + 28
ao:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(e == 3) != 0 {
		goto ap
	}
	eu = ba
aq:
	iG = m.G1
	if iG != 0 {
		goto ar
	}
	bc = c + 28
as:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(e == 4) != 0 {
		goto at
	}
	ay = bc
au:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(e == 5) != 0 {
		goto av
	}
	Q = E
aw:
	jv = m.G1
	if jv == 0 {
		goto ax
	}
	bk = ay
	ag = at
	az = N
	bl = O
ay:
	jy = m.G1
	if jy == 0 {
		goto az
	}
	ah = bk
	bm = Q
	aA = G
aA:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(e == 6) != 0 {
		goto aB
	}
	aB = bm
aC:
	j6 = m.G1
	if j6 == 0 {
		goto aD
	}
	aC = az
	aD = bl
	aE = D
aE:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(e == 7) != 0 {
		goto aF
	}
aG:
	j9 = m.G1
	if j9 == 0 {
		bv = ah
		aj = aB
		z = ag
		A = aC
		w = aD
		u = aA
		x = aE
		goto d
	}
	eQ = ah
	aF = aB
	cE = aC
	eR = aD
	cF = aA
	cG = aE
aH:
	ka = m.G1
	if ka == 0 {
		goto aI
	}
	bo = eQ
	bp = eR
aJ:
	kb = m.G1
	if kb|bo == 0 {
		goto aK
	}
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(e == 8) != 0 {
		goto aL
	}
	e2 = bo
aM:
	J = e2
aN:
	kO = m.G1
	if kO == 0 {
		goto aO
	}
	e7 = aF
	e8 = cE
aP:
	bv = J
	aj = e7
	z = ag
	A = e8
	w = bp
	u = cF
	x = cG
d:
	kS = m.G1
	if kS != 0 {
		goto aQ
	}
	cQ = base.B2i32(d != 2)
aR:
	kT = m.G1
	if kT == 0 {
		goto aS
	}
	bz = cQ
aT:
	kX = m.G1
	if kX == 0 {
		goto aU
	}
	bA = bz
aV:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(e == 9) != 0 {
		goto aW
	}
	X = aj
aX:
	k2 = m.G1
	if k2 == 0 {
		goto aY
	}
	bB = v
	cV = bA
aZ:
	k5 = m.G1
	if base.B2i32(k5 == 0)|base.B2i32(e == 10) != 0 {
		goto a0
	}
a1:
	k7 = m.G1
	if k7 == 0 {
		goto a2
	}
	C = bB
	cW = cV
	bC = X
n:
	k8 = m.G1
	if k8 == 0 {
		goto a3
	}
	bD = cW
a4:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(e == 11) != 0 {
		goto a5
	}
	al = bC
a6:
	ld = m.G1
	le = m.G1
	if le != 0 {
		goto a7
	}
	aG = base.B2i32(al == 2)
a8:
	if aG != 0 {
		goto a9
	}
	fk = 1
ba:
	if fk != 0 {
		goto bb
	}
	fJ = aG
	c4 = al
	aJ = t
	T = z
	aK = A
bc:
	lX = m.G1
	if lX != 0 {
		goto bd
	}
	bJ = c + 24
be:
	lY = m.G1
	if base.B2i32(lY == 0)|base.B2i32(e == 15) != 0 {
		goto bf
	}
bg:
	l6 = m.G1
	if l6 == 0 {
		goto bh
	}
	bM = bJ
	I = c4
	db = aJ
	Z = aK
bi:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(e == 16) != 0 {
		goto bj
	}
	aN = db
bk:
	me = m.G1
	if me == 0 {
		goto bl
	}
	bN = f
	aO = bM
	aP = aN
bm:
	mg = m.G1
	if base.B2i32(mg == 0)|base.B2i32(e == 17) != 0 {
		goto bn
	}
	dc = bN
bo:
	mj = m.G1
	if mj == 0 {
		goto bp
	}
	bO = dc
	bP = aO
	dd = aP
bq:
	ml = m.G1
	if base.B2i32(ml == 0)|base.B2i32(e == 18) != 0 {
		goto br
	}
	fQ = I
bs:
	an = C
	bQ = bO
	bR = d
	aQ = bP
	aa = fQ
	bS = dd
	ao = T
	aR = Z
e:
	mo = m.G1
	if mo == 0 {
		goto bt
	}
	bT = bQ
	aS = bR
	aT = bS
bu:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(e == 19) != 0 {
		goto bv
	}
bw:
	nc = m.G1
	if nc == 0 {
		goto bx
	}
	f3 = an
	dn = bT
	do = aS
	dp = aQ
	dq = aa
	dr = aT
	ds = ao
	dt = aR
by:
	ng = m.G1
	if ng == 0 {
		goto bz
	}
	bY = f3
bA:
	ni = m.G1
	if base.B2i32(ni == 0)|base.B2i32(e == 20) != 0 {
		goto bB
	}
bC:
	nk = m.G1
	if nk == 0 {
		goto bD
	}
	f4 = bY
	du = dn
	dv = do
	dw = dp
	dx = dq
	f5 = dr
	dy = ds
	dz = dt
bE:
	nl = m.G1
	if nl == 0 {
		goto bF
	}
	bZ = f4
bG:
	nn = m.G1
	if base.B2i32(nn == 0)|base.B2i32(e == 21) != 0 {
		goto bH
	}
bI:
	np = m.G1
	if np == 0 {
		goto bJ
	}
	f6 = bZ
	f7 = du
	f8 = dv
	f9 = dw
	dA = dx
	ga = dy
	gb = dz
bK:
	nq = m.G1
	if nq == 0 {
		goto bL
	}
	m.StepsLeft = b
	return
P:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 60
	gg = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = *(*int32)(unsafe.Add(a, uint32(y)))
	gi = *(*int32)(unsafe.Add(a, uint32(y)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(y)+12))
	gk = *(*int32)(unsafe.Add(a, uint32(y)+16))
	gl = *(*int32)(unsafe.Add(a, uint32(y)+20))
	gm = *(*int32)(unsafe.Add(a, uint32(y)+24))
	gn = *(*int32)(unsafe.Add(a, uint32(y)+28))
	gp = *(*int32)(unsafe.Add(a, uint32(y)+32))
	gq = *(*int32)(unsafe.Add(a, uint32(y)+36))
	gr = *(*int32)(unsafe.Add(a, uint32(y)+40))
	gs = *(*int32)(unsafe.Add(a, uint32(y)+44))
	gt = *(*int32)(unsafe.Add(a, uint32(y)+48))
	gu = *(*int32)(unsafe.Add(a, uint32(y)+52))
	gv = *(*int32)(unsafe.Add(a, uint32(y)+56))
	gw = *(*int32)(unsafe.Add(a, uint32(y)+4))
	a1 = gh
	b0 = gw
	b1 = gi
	b2 = gj
	b3 = gk
	ac = gl
	dB = gm
	dC = gn
	dD = gp
	b4 = gq
	b5 = gr
	a2 = gs
	b6 = gt
	b7 = gu
	b8 = gv
	goto Q
a:
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = s
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv + 4
	nw = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = b2
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = b3
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+48)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+56)) = r
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz + 60
	m.StepsLeft = b
	return
R:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 4
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	e = gD
	goto S
T:
	dE = m.G0
	b9 = dE - 32
	m.G0 = b9
	dF = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(b9)+28)) = dF
	ca = dE
	cb = dF
	c = b9
	goto U
V:
	cc = 0
	gG = m.G1
	if gG == 2 {
		goto bM
	}
	dI = cc
	dJ = cc
bN:
	gN = m.G1
	if gN == 2 {
		goto bO
	}
	dK = cc
bP:
	gU = m.G1
	if gU == 0 {
		goto bQ
	}
	a3 = dJ
bR:
	gW = m.G1
	if gW == 0 {
		goto bS
	}
	cf = dI
	a4 = a3
bT:
	gZ = m.G1
	dM = 0
	if base.B2i32(gZ == dM)|base.B2i32(dK == dM) != 0 {
		goto bU
	}
	cg = cf
bV:
	g2 = m.G1
	if g2 == 0 {
		goto bW
	}
	dO = a4
bX:
	a5 = dO
f:
	g5 = m.G1
	if g5 == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	hf = m.G1
	if hf == 1 {
		g = a1
		h = b0
		i = b1
		j = ca
		k = cb
		l = b4
		n = b5
		o = a2
		p = b6
		q = b7
		r = b8
		s = 0
		goto a
	}
	L = ch
	goto W
bM:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 8
	gK = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = *(*int32)(unsafe.Add(a, uint32(dH)))
	gM = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	dI = gM
	dJ = gL
	goto bN
bZ:
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = 0
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 4
	hb = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = a4
	*(*int32)(unsafe.Add(a, uint32(dP)+4)) = cf
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 8
	ch = 0
	goto g
bO:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 4
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	dK = gT
	goto bP
bQ:
	gV = *(*int32)(unsafe.Add(a, _consts[23]))
	a3 = gV
	goto bR
bS:
	if a3 != 0 {
		a5 = a3
		goto f
	}
	cd = *(*int32)(unsafe.Add(a, _consts[24]))
	if !(0 <= cd) {
		cf = cd
		a4 = 0
		goto bT
	}
	dL = cd & 16777215
	gX = *(*int32)(unsafe.Add(a, _consts[18]))
	if dL < gX {
		goto b0
	}
	ce = 0
b1:
	*(*int32)(unsafe.Add(a, _consts[23])) = ce
	ch = ce
	goto g
b0:
	gY = *(*int32)(unsafe.Add(a, uint32(dL<<4)+uint32(_consts[19])))
	ce = gY
	goto b1
bU:
	m.StepsLeft = b - 1
	g0 = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		goto bZ
	}
	cg = g0
	goto bV
bW:
	if cg < 0 {
		a5 = a4
		goto f
	}
	dN = cg & 16777215
	g3 = *(*int32)(unsafe.Add(a, _consts[18]))
	if g3 <= dN {
		a5 = 0
		goto f
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(dN<<4)+uint32(_consts[19])))
	dO = g4
	goto bX
bY:
	ch = a5
	goto g
X:
	hh = *(*int32)(unsafe.Add(a, _consts[25]))
	if hh == L {
		goto b2
	}
	ci = *(*int32)(unsafe.Add(a, _consts[26]))
	if ci != 0 {
		ck = ci
		goto o
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[27]))
	if dQ < 0 {
		ck = ci
		goto o
	}
	dR = dQ & 16777215
	hi = *(*int32)(unsafe.Add(a, _consts[18]))
	if dR < hi {
		goto b3
	}
	cj = 0
b4:
	*(*int32)(unsafe.Add(a, _consts[26])) = cj
	ck = cj
o:
	ad = ck
b5:
	switch ad {
	case 0, 2:
		goto p
	default:
	}
	if L == ad {
		goto p
	}
	cl = ad
	dT = a2
	cm = L
b6:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cm
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cl
	dU = cm
	dV = 1
	dW = cl
	dX = dT
	dY = 0
	goto Y
p:
	hk = base.B2i32(L == ad)
	if L == ad {
		goto b7
	}
	dS = 0
b8:
	cl = dS
	dT = hk
	cm = 0
	goto b6
b2:
	ad = 0
	goto b5
b3:
	hj = *(*int32)(unsafe.Add(a, uint32(dR<<4)+uint32(_consts[19])))
	cj = hj
	goto b4
b7:
	dS = L
	goto b8
aa:
	ar = dZ
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	bv = ar
	aj = ae
	z = 67108864
	A = N
	w = O
	u = G
	x = D
	goto d
ad:
	cn = 0
	ho = m.G1
	if ho == 2 {
		goto b9
	}
	H = ae
	as = 25178043
ca:
	hv = m.G1
	if hv == 2 {
		goto cb
	}
	co = cn
cc:
	hC = m.G1
	if hC != 0 {
		goto cd
	}
	cp = H & 1
ce:
	hD = m.G1
	if hD != 0 {
		goto cf
	}
	if cp != 0 {
		af = H
		goto b
	}
	if H == 0 {
		goto q
	}
	if H&2 != 0 {
		goto q
	}
	hE = *(*int32)(unsafe.Add(a, uint32(H)))
	if hE&31 == 10 {
		af = H
		goto b
	}
q:
	m.StepsLeft = b - 1
	d1 = Fn7560(m, as)
	a = m.M
	b = m.StepsLeft
	d2 = d1
	d3 = base.B2i32(11 < uint32(d1))
cg:
	hF = m.G1
	if d3|hF == 0 {
		goto ch
	}
	hH = m.G1
	d4 = 0
	if base.B2i32(hH == d4)|base.B2i32(co == d4) != 0 {
		goto ci
	}
	d5 = as
cj:
	a6 = d5
ck:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(co == 1) != 0 {
		goto cl
	}
	P = a6
cm:
	hN = m.G1
	if hN == 0 {
		goto cn
	}
	d9 = H
co:
	af = d9
b:
	hP = m.G1
	if hP == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ed = 1
	hZ = m.G1
	if hZ == ed {
		g = v
		h = f
		i = d
		j = ar
		k = ae
		l = t
		n = aq
		o = N
		p = O
		q = G
		r = D
		s = ed
		goto a
	}
	E = cr
	goto ae
b9:
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr - 8
	hs = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(hs)))
	ht = *(*int32)(unsafe.Add(a, uint32(d0)))
	hu = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	H = ht
	as = hu
	goto ca
r:
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = eb
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 4
	hV = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = H
	*(*int32)(unsafe.Add(a, uint32(ec)+4)) = ea
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 8
	cr = 0
	goto h
cb:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 4
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	co = hB
	goto cc
cd:
	cp = cn
	goto ce
cf:
	d2 = cp
	d3 = cn
	goto cg
ch:
	hG = int32(*(*uint16)(unsafe.Add(a, uint32(d2<<3)+uint32(_consts[28]))))
	a6 = hG
	goto ck
ci:
	m.StepsLeft = b - 1
	hI = Fn9885(m, as)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		ea = as
		eb = 0
		goto r
	}
	d5 = hI
	goto cj
cl:
	d6 = 0
	m.StepsLeft = b - 1
	hL = Fn10952(m, H, a6, d6, d6)
	a = m.M
	b = m.StepsLeft
	d7 = 1
	hM = m.G1
	if hM == d7 {
		ea = a6
		eb = d7
		goto r
	}
	P = hL
	goto cm
cn:
	cq = 2
	if P == 10 {
		af = cq
		goto b
	}
	if P&1 != 0 {
		goto cq
	}
	if P == 0 {
		af = cq
		goto b
	}
	if P&2 != 0 {
		af = cq
		goto b
	}
	hO = *(*int32)(unsafe.Add(a, uint32(P)))
	if hO&31 != 10 {
		goto cr
	}
	d8 = P
cs:
	d9 = d8
	goto co
cq:
	cr = P
	goto h
cr:
	d8 = 2
	goto cs
cp:
	cr = af
	goto h
af:
	a7 = ar
	goto ag
ah:
	if a7 != 0 {
		ek = a7
		at = aq
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = E
	a8 = base.B2i32(E&1 == 0)
	goto ai
aj:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(e == 2) != 0 {
		goto ct
	}
	ee = aq
cu:
	U = ee
	goto ak
ct:
	m.StepsLeft = b - 1
	h4 = Fn7346(m, E)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		g = v
		h = f
		i = d
		j = a8
		k = E
		l = t
		n = aq
		o = N
		p = O
		q = G
		r = D
		s = 2
		goto a
	}
	ee = h4
	goto cu
al:
	cs = U & 503316480
	if cs != 335544320 {
		goto cv
	}
	a9 = 3
i:
	ef = int32(uint32(U)>>5) & 128
	eg = int32(uint32(U) >> 4)
	eh = ef | (eg&2048 | U<<6&64)
	ei = eh | eg&1024
	ej = a9 | ei
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ej
	bv = ej
	aj = ei
	z = U
	A = eh
	w = ef
	u = G
	x = D
	goto d
cv:
	if cs == 268435456 {
		a9 = 2
		goto i
	}
	if cs != 67108864 {
		a9 = 0
		goto i
	}
	a9 = 1
	goto i
an:
	ba = ek
	goto ao
ap:
	ct = 0
	h9 = m.G1
	if h9 == 2 {
		goto cw
	}
	bb = ba
	em = ct
cx:
	ih = m.G1
	if ih == 2 {
		goto cy
	}
	en = ct
cz:
	io = m.G1
	if io == 0 {
		goto cA
	}
	V = em
	ep = ct
cB:
	ip = m.G1
	if ip == 0 {
		goto cC
	}
cD:
	ir = m.G1
	eq = 0
	if base.B2i32(ir == eq)|base.B2i32(en == eq) != 0 {
		goto cE
	}
	cu = V
cF:
	iu = m.G1
	if iu == 0 {
		goto cG
	}
cH:
	er = cu
cI:
	iv = m.G1
	if iv == 0 {
		goto cJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	iF = m.G1
	if iF == 1 {
		g = v
		h = f
		i = d
		j = ba
		k = E
		l = t
		n = at
		o = N
		p = O
		q = G
		r = D
		s = 3
		goto a
	}
	eu = et
	goto aq
cw:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 8
	id = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(id)))
	ie = *(*int32)(unsafe.Add(a, uint32(el)))
	ig = *(*int32)(unsafe.Add(a, uint32(el)+4))
	bb = ie
	em = ig
	goto cx
cK:
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = 0
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 4
	iB = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(es))) = bb
	*(*int32)(unsafe.Add(a, uint32(es)+4)) = V
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 8
	et = 0
	goto s
cy:
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik - 4
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	en = in
	goto cz
cA:
	eo = *(*int32)(unsafe.Add(a, uint32(bb)))
	V = eo
	ep = base.B2i32(eo == 0)
	goto cB
cC:
	if ep != 0 {
		goto t
	}
	if V&3 != 0 {
		goto t
	}
	iq = *(*int32)(unsafe.Add(a, uint32(V)))
	if iq&31 == 5 {
		er = V
		goto cI
	}
t:
	goto cD
cE:
	m.StepsLeft = b - 1
	is = Fn7561(m, V, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		goto cK
	}
	cu = is
	goto cF
cG:
	*(*int32)(unsafe.Add(a, uint32(bb))) = cu
	goto cH
cJ:
	et = er
	goto s
ar:
	bc = eu
	goto as
at:
	bd = 0
	iI = m.G1
	if iI == 2 {
		goto cL
	}
	au = bc
	ev = bd
	ew = bd
cM:
	iQ = m.G1
	if iQ == 2 {
		goto cN
	}
	av = bd
cO:
	iX = m.G1
	if iX == 0 {
		goto cP
	}
	W = ev
	ez = bd
	aw = ew
cQ:
	iZ = m.G1
	if iZ == 0 {
		goto cR
	}
cS:
	i1 = m.G1
	eA = 0
	if base.B2i32(i1 == eA)|base.B2i32(av == eA) != 0 {
		goto cT
	}
	cw = W
cU:
	i4 = m.G1
	if i4 == 0 {
		goto cV
	}
cW:
	be = cw
cX:
	i5 = m.G1
	if i5 != 0 {
		goto cY
	}
	ax = aw + 12
cZ:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(av == 1) != 0 {
		goto c0
	}
	bf = be
c1:
	i9 = m.G1
	if i9 == 0 {
		goto c2
	}
	bg = bf
c3:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(av == 2) != 0 {
		goto c4
	}
c5:
	jd = m.G1
	if jd == 0 {
		goto c6
	}
	cx = bg
c7:
	je = m.G1
	if je == 0 {
		goto c8
	}
	cy = cx
c9:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(av == 3) != 0 {
		goto da
	}
db:
	jh = m.G1
	if jh == 0 {
		goto dc
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jr = m.G1
	if jr == 1 {
		g = v
		h = f
		i = d
		j = bc
		k = E
		l = t
		n = at
		o = N
		p = O
		q = G
		r = D
		s = 4
		goto a
	}
	ay = eD
	goto au
cL:
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL - 12
	iM = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(iM)))
	iN = *(*int32)(unsafe.Add(a, uint32(cv)))
	iO = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	iP = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	au = iN
	ev = iO
	ew = iP
	goto cM
c:
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = bj
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm + 4
	jn = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = bh
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(cz)+8)) = aw
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + 12
	eD = 0
	goto u
cN:
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT - 4
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	av = iW
	goto cO
cP:
	iY = m.G0
	ex = iY - 16
	m.G0 = ex
	ey = *(*int32)(unsafe.Add(a, uint32(au)))
	W = ey
	ez = base.B2i32(ey == 0)
	aw = ex
	goto cQ
cR:
	if ez != 0 {
		goto v
	}
	if W&3 != 0 {
		goto v
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if i0&31 == 5 {
		be = W
		goto cX
	}
v:
	goto cS
cT:
	m.StepsLeft = b - 1
	i2 = Fn7561(m, W, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == 1 {
		bh = au
		bi = W
		bj = 0
		goto c
	}
	cw = i2
	goto cU
cV:
	*(*int32)(unsafe.Add(a, uint32(au))) = cw
	goto cW
cY:
	ax = au
	goto cZ
c0:
	m.StepsLeft = b - 1
	i7 = Fn9516(m, be, ax)
	a = m.M
	b = m.StepsLeft
	eB = 1
	i8 = m.G1
	if i8 == eB {
		bh = ax
		bi = be
		bj = eB
		goto c
	}
	bf = i7
	goto c1
c2:
	if bf != 0 {
		cx = bf
		goto c7
	}
	eC = *(*int32)(unsafe.Add(a, _consts[16]))
	ja = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if ja != 0 {
		cy = eC
		goto c9
	}
	bg = eC
	goto c3
c4:
	m.StepsLeft = b - 1
	Fn4979(m, bg, 25257646, 0)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		bh = ax
		bi = bg
		bj = 2
		goto c
	}
	goto c5
c6:
	base.Wasm_trap_unreachable()
	for {
	}
c8:
	m.G0 = aw + 16
	eD = cx
	goto u
da:
	m.StepsLeft = b - 1
	Fn4979(m, cy, 25220787, 0)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == 1 {
		bh = ax
		bi = cy
		bj = 3
		goto c
	}
	goto db
dc:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	m.StepsLeft = b - 1
	jt = Fn6253(m, ay)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		g = v
		h = f
		i = d
		j = ay
		k = E
		l = t
		n = at
		o = N
		p = O
		q = G
		r = D
		s = 5
		goto a
	}
	Q = jt
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Q
	jw = *(*int32)(unsafe.Add(a, uint32(Q&3<<2)+uint32(_consts[29])))
	eE = Q << 5 & 4096
	eF = Q << 4
	eG = 58
	m.StepsLeft = b - 1
	eH = Fn12606(m, ay, eG)
	a = m.M
	b = m.StepsLeft
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(eH))))
	if jx == eG {
		goto dd
	}
	cA = 0
de:
	bk = cA
	ag = jw | (eE | (eF&32768 | int32(uint32(Q)>>6)&1) | eF&16384)
	az = base.B2i32(cA == 0)
	bl = eE
	goto ay
dd:
	cA = eH
	goto de
az:
	if az != 0 {
		eQ = bk
		aF = Q
		cE = az
		eR = bl
		cF = G
		cG = D
		goto aH
	}
	eI = 1
	jz = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ah = bk + eI
	bm = jz
	aA = eI
	goto aA
aB:
	eJ = 0
	jB = m.G1
	if jB == 2 {
		goto df
	}
	bn = bm
	eL = eJ
dg:
	jI = m.G1
	if jI != 0 {
		goto dh
	}
	cB = 0
di:
	jJ = m.G1
	jK = m.G1
	if jK == 2 {
		goto dj
	}
	eM = eJ
dk:
	if base.B2i32(jJ == 0)|base.B2i32(eM == 0) != 0 {
		goto dl
	}
	cC = bn
dm:
	jT = m.G1
	if jT == 0 {
		goto dn
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	j5 = m.G1
	if j5 == 1 {
		g = v
		h = f
		i = d
		j = ah
		k = bm
		l = t
		n = ag
		o = az
		p = bl
		q = aA
		r = D
		s = 6
		goto a
	}
	aB = eP
	goto aC
do:
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = 0
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 + 4
	j1 = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = bn
	*(*int32)(unsafe.Add(a, uint32(eO)+4)) = cB
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 + 8
	eP = 0
	goto w
df:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 8
	jF = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(jF)))
	jG = *(*int32)(unsafe.Add(a, uint32(eK)))
	jH = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	bn = jG
	eL = jH
	goto dg
dh:
	cB = eL
	goto di
dj:
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN - 4
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	eM = jQ
	goto dk
dl:
	m.StepsLeft = b - 1
	jR = Fn4504(m, bn)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		goto do
	}
	cC = jR
	goto dm
dn:
	if cC < 0 {
		cD = cB
		goto x
	}
	eN = cC & 16777215
	jU = *(*int32)(unsafe.Add(a, _consts[18]))
	if jU <= eN {
		cD = 0
		goto x
	}
	jV = *(*int32)(unsafe.Add(a, uint32(eN<<4)+uint32(_consts[19])))
	cD = jV
x:
	eP = cD
	goto w
aD:
	aC = c + 20
	aD = c + 16
	aE = c + 24
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn6256(m, ah, aB, aC, aD, aE)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == 1 {
		g = v
		h = f
		i = d
		j = ah
		k = aB
		l = t
		n = ag
		o = aC
		p = aD
		q = aA
		r = aE
		s = 7
		goto a
	}
	goto aG
aI:
	eS = aF & 4
	bo = base.B2i32(eS == 0)
	bp = eS
	goto aJ
aK:
	kc = *(*int32)(unsafe.Add(a, _consts[25]))
	J = kc
	goto aN
aL:
	cH = 0
	ke = m.G1
	if ke == 2 {
		goto dp
	}
	eU = cH
	eV = cH
dq:
	kl = m.G1
	if kl == 2 {
		goto dr
	}
	eW = cH
ds:
	ks = m.G1
	if ks == 0 {
		goto dt
	}
	bq = eV
du:
	ku = m.G1
	if ku == 0 {
		goto dv
	}
	cK = eU
	br = bq
dw:
	kx = m.G1
	eY = 0
	if base.B2i32(kx == eY)|base.B2i32(eW == eY) != 0 {
		goto dx
	}
	cL = cK
dy:
	kA = m.G1
	if kA == 0 {
		goto dz
	}
	e0 = br
dA:
	bs = e0
j:
	kD = m.G1
	if kD == 0 {
		goto dB
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	kN = m.G1
	if kN == 1 {
		g = v
		h = f
		i = d
		j = bo
		k = aF
		l = t
		n = ag
		o = cE
		p = bp
		q = cF
		r = cG
		s = 8
		goto a
	}
	e2 = cM
	goto aM
dp:
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh - 8
	ki = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(ki)))
	kj = *(*int32)(unsafe.Add(a, uint32(eT)))
	kk = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	eU = kk
	eV = kj
	goto dq
dC:
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = 0
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI + 4
	kJ = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = br
	*(*int32)(unsafe.Add(a, uint32(e1)+4)) = cK
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM + 8
	cM = 0
	goto k
dr:
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko - 4
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	eW = kr
	goto ds
dt:
	kt = *(*int32)(unsafe.Add(a, _consts[23]))
	bq = kt
	goto du
dv:
	if bq != 0 {
		bs = bq
		goto j
	}
	cI = *(*int32)(unsafe.Add(a, _consts[24]))
	if !(0 <= cI) {
		cK = cI
		br = 0
		goto dw
	}
	eX = cI & 16777215
	kv = *(*int32)(unsafe.Add(a, _consts[18]))
	if eX < kv {
		goto dD
	}
	cJ = 0
dE:
	*(*int32)(unsafe.Add(a, _consts[23])) = cJ
	cM = cJ
	goto k
dD:
	kw = *(*int32)(unsafe.Add(a, uint32(eX<<4)+uint32(_consts[19])))
	cJ = kw
	goto dE
dx:
	m.StepsLeft = b - 1
	ky = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	kz = m.G1
	if kz == 1 {
		goto dC
	}
	cL = ky
	goto dy
dz:
	if cL < 0 {
		bs = br
		goto j
	}
	eZ = cL & 16777215
	kB = *(*int32)(unsafe.Add(a, _consts[18]))
	if kB <= eZ {
		bs = 0
		goto j
	}
	kC = *(*int32)(unsafe.Add(a, uint32(eZ<<4)+uint32(_consts[19])))
	e0 = kC
	goto dA
dB:
	cM = bs
	goto k
aO:
	kP = *(*int32)(unsafe.Add(a, _consts[25]))
	if kP == J {
		goto dF
	}
	cN = *(*int32)(unsafe.Add(a, _consts[26]))
	if cN != 0 {
		cP = cN
		goto y
	}
	e3 = *(*int32)(unsafe.Add(a, _consts[27]))
	if e3 < 0 {
		cP = cN
		goto y
	}
	e4 = e3 & 16777215
	kQ = *(*int32)(unsafe.Add(a, _consts[18]))
	if e4 < kQ {
		goto dG
	}
	cO = 0
dH:
	*(*int32)(unsafe.Add(a, _consts[26])) = cO
	cP = cO
y:
	ai = cP
dI:
	switch ai {
	case 0, 2:
		goto z
	default:
	}
	if aF&1048576 != 0 {
		bt = ai
		bu = J
		goto A
	}
	if J == ai {
		goto z
	}
	bt = ai
	bu = J
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bu
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bt
	e7 = bu
	e8 = bt
	goto aP
z:
	if J == ai {
		goto dJ
	}
	e5 = 0
dK:
	if bp != 0 {
		goto dL
	}
	e6 = e5
dM:
	bt = e6
	bu = 0
	goto A
dF:
	ai = 0
	goto dI
dG:
	kR = *(*int32)(unsafe.Add(a, uint32(e4<<4)+uint32(_consts[19])))
	cO = kR
	goto dH
dJ:
	e5 = J
	goto dK
dL:
	e6 = J
	goto dM
aQ:
	cQ = bv
	goto aR
aS:
	if cQ != 0 {
		bz = base.B2i32(t&1 == 0)
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	R = *(*int32)(unsafe.Add(a, uint32(c)+24))
	e9 = base.B2i32(R&5 == 1)
	if R&5 == 1 {
		goto dN
	}
	bw = 0
dO:
	fa = base.B2i32(R&4 == 0)
	if R&4 == 0 {
		an = v
		bQ = fa
		bR = R
		aQ = e9
		aa = bw
		bS = t
		ao = z
		aR = A
		goto e
	}
	if u != 0 {
		an = v
		bQ = fa
		bR = R
		aQ = e9
		aa = bw
		bS = t
		ao = z
		aR = A
		goto e
	}
	S = *(*int32)(unsafe.Add(a, _consts[25]))
	fb = *(*int32)(unsafe.Add(a, _consts[25]))
	kU = base.B2i32(fb != S)
	if fb != S {
		goto dP
	}
	ak = 0
dQ:
	switch ak {
	case 0, 2:
		fh = kU
		goto B
	default:
	}
	fe = 0
	ff = base.B2i32(R&1048576 == fe)
	if ff == fe {
		cU = ff
		bx = ak
		by = S
		goto C
	}
	fg = base.B2i32(S == ak)
	if S == ak {
		fh = fg
		goto B
	}
	cU = fg
	bx = ak
	by = S
C:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bx
	an = v
	bQ = cU
	bR = by
	aQ = S
	aa = bw
	bS = bx
	ao = z
	aR = A
	goto e
dN:
	bw = int32(uint32(R)>>4) & 256
	goto dO
B:
	cU = fh
	bx = S
	by = 0
	goto C
dP:
	cR = *(*int32)(unsafe.Add(a, _consts[26]))
	if cR != 0 {
		cT = cR
		goto D
	}
	fc = *(*int32)(unsafe.Add(a, _consts[27]))
	if fc < 0 {
		cT = cR
		goto D
	}
	fd = fc & 16777215
	kV = *(*int32)(unsafe.Add(a, _consts[18]))
	if fd < kV {
		goto dR
	}
	cS = 0
dS:
	*(*int32)(unsafe.Add(a, _consts[26])) = cS
	cT = cS
D:
	ak = cT
	goto dQ
dR:
	kW = *(*int32)(unsafe.Add(a, uint32(fd<<4)+uint32(_consts[19])))
	cS = kW
	goto dS
aU:
	if bz != 0 {
		C = v
		cW = bz
		bC = aj
		goto n
	}
	kY = *(*int32)(unsafe.Add(a, _consts[30]))
	bA = kY
	goto aV
aW:
	m.StepsLeft = b - 1
	k0 = Fn5914(m, d, bA)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == 1 {
		g = v
		h = f
		i = d
		j = bA
		k = aj
		l = t
		n = z
		o = A
		p = w
		q = u
		r = x
		s = 9
		goto a
	}
	X = k0
	goto aX
aY:
	k3 = base.B2i32(X == 2)
	if X == 2 {
		C = v
		cW = k3
		bC = X
		goto n
	}
	fi = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fj = base.B2i32(fi == 2)
	if fi == 2 {
		f6 = v
		f7 = f
		f8 = d
		f9 = fj
		dA = X
		ga = z
		gb = A
		goto bK
	}
	k4 = *(*int32)(unsafe.Add(a, _consts[16]))
	bB = k4
	cV = fj
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn4979(m, bB, 25280145, 0)
	a = m.M
	b = m.StepsLeft
	k6 = m.G1
	if k6 == 1 {
		g = bB
		h = f
		i = d
		j = cV
		k = X
		l = t
		n = z
		o = A
		p = w
		q = u
		r = x
		s = 10
		goto a
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	k9 = *(*int32)(unsafe.Add(a, _consts[31]))
	bD = k9
	goto a4
a5:
	m.StepsLeft = b - 1
	lb = Fn5914(m, d, bD)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		g = C
		h = f
		i = d
		j = bD
		k = bC
		l = t
		n = z
		o = A
		p = w
		q = u
		r = x
		s = 11
		goto a
	}
	al = lb
	goto a6
a7:
	aG = bD
	goto a8
a9:
	fk = ld
	goto ba
bb:
	lf = m.G1
	if base.B2i32(lf == 0)|base.B2i32(e == 12) != 0 {
		goto dT
	}
	am = al
dU:
	fl = 1
	li = m.G1
	if li != 0 {
		goto dV
	}
	bE = base.B2i32(am&fl == 0)
dW:
	lj = m.G1
	if bE|lj == 0 {
		bF = am >> (uint(fl) % 32)
		goto dX
	}
	lk = m.G1
	if base.B2i32(lk == 0)|base.B2i32(e == 13) != 0 {
		goto dY
	}
	fm = am
dZ:
	bF = fm
dX:
	ln = m.G1
	if ln == 0 {
		goto d0
	}
	bG = bE
	K = z
d1:
	lo = m.G1
	if lo|bG == 0 {
		goto d2
	}
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(e == 14) != 0 {
		goto d3
	}
	fz = bF
d4:
	fA = bG
	c2 = fz
d5:
	lW = m.G1
	if lW == 0 {
		goto d6
	}
	fF = fA
	fG = c2
	fH = t
	fI = A
d7:
	fJ = fF
	c4 = fG
	aJ = fH
	T = K
	aK = fI
	goto bc
dT:
	m.StepsLeft = b - 1
	lg = Fn7566(m, al)
	a = m.M
	b = m.StepsLeft
	lh = m.G1
	if lh == 1 {
		g = C
		h = f
		i = d
		j = aG
		k = al
		l = t
		n = z
		o = A
		p = w
		q = u
		r = x
		s = 12
		goto a
	}
	am = lg
	goto dU
dV:
	bE = aG
	goto dW
dY:
	m.StepsLeft = b - 1
	ll = Fn7346(m, am)
	a = m.M
	b = m.StepsLeft
	lm = m.G1
	if lm == 1 {
		g = C
		h = f
		i = d
		j = bE
		k = am
		l = t
		n = z
		o = A
		p = w
		q = u
		r = x
		s = 13
		goto a
	}
	fm = ll
	goto dZ
d0:
	fn = bF | z
	bG = base.B2i32(fn+1073741824 < 0)
	K = fn
	goto d1
d2:
	fo = 1
	fp = K << (uint(fo) % 32)
	fA = fp
	c2 = fp | fo
	goto d5
d3:
	cX = 0
	lq = m.G1
	if lq == 2 {
		goto d8
	}
	aH = K
	fq = cX
	fr = cX
d9:
	ly = m.G1
	if ly == 2 {
		goto ea
	}
	fs = cX
eb:
	lF = m.G1
	if lF == 0 {
		goto ec
	}
	bH = fq
	bI = fr
ed:
	lH = m.G1
	fu = 0
	if base.B2i32(lH == fu)|base.B2i32(fs == fu) != 0 {
		goto ee
	}
	Y = bH
ef:
	lK = m.G1
	if lK == 0 {
		goto eg
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	lV = m.G1
	if lV == 1 {
		g = C
		h = f
		i = d
		j = bG
		k = bF
		l = t
		n = K
		o = A
		p = w
		q = u
		r = x
		s = 14
		goto a
	}
	fz = fy
	goto d4
d8:
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt - 12
	lu = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(lu)))
	lv = *(*int32)(unsafe.Add(a, uint32(cY)))
	lw = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	lx = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	aH = lv
	fq = lw
	fr = lx
	goto d9
eh:
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = 0
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ + 4
	lR = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = aH
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(c1)+8)) = bI
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU + 12
	fy = 0
	goto E
ea:
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB - 4
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	fs = lE
	goto eb
ec:
	ft = aH >> 31
	lG = *(*int32)(unsafe.Add(a, _consts[32]))
	bH = lG
	bI = ft ^ aH - ft
	goto ed
ee:
	cZ = 1
	m.StepsLeft = b - 1
	lI = Fn4117(m, bH, cZ, cZ)
	a = m.M
	b = m.StepsLeft
	lJ = m.G1
	if lJ == cZ {
		goto eh
	}
	Y = lI
	goto ef
eg:
	c0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if c0&16384 != 0 {
		goto ei
	}
	lL = *(*int32)(unsafe.Add(a, uint32(Y+16)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = bI
	fw = c0
	fx = 1
ej:
	*(*int32)(unsafe.Add(a, uint32(Y+12))) = fx
	if aH < 0 {
		goto ek
	}
el:
	fy = Y
	goto E
ei:
	fv = c0&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(Y))) = fv
	fw = fv
	fx = bI
	goto ej
ek:
	*(*int32)(unsafe.Add(a, uint32(Y))) = fw & -8193
	goto el
d6:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c2
	c3 = K & 503316480
	if c3 != 335544320 {
		goto em
	}
	aI = 3
l:
	fB = int32(uint32(K)>>5) & 128
	fC = int32(uint32(K) >> 4)
	fD = fC & 1024
	fE = aI | (fB | (fC&2048 | K<<6&64) | fD)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fE
	fF = fE
	fG = aI
	fH = fD
	fI = fB
	goto d7
em:
	if c3 == 268435456 {
		aI = 2
		goto l
	}
	if c3 != 67108864 {
		aI = 0
		goto l
	}
	aI = 1
	goto l
bd:
	bJ = fJ
	goto be
bf:
	m.StepsLeft = b - 1
	Fn6258(m, d, bJ)
	a = m.M
	b = m.StepsLeft
	lZ = m.G1
	if lZ == 1 {
		g = C
		h = f
		i = d
		j = bJ
		k = c4
		l = aJ
		n = T
		o = aK
		p = w
		q = u
		r = x
		s = 15
		goto a
	}
	goto bg
bh:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if c5&4 == 0 {
		c9 = aJ
		da = aK
		goto F
	}
	if u != 0 {
		c9 = aJ
		da = aK
		goto F
	}
	aL = *(*int32)(unsafe.Add(a, _consts[25]))
	l7 = *(*int32)(unsafe.Add(a, _consts[25]))
	if aL == l7 {
		goto en
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[26]))
	if c6 != 0 {
		c8 = c6
		goto G
	}
	fK = *(*int32)(unsafe.Add(a, _consts[27]))
	if fK < 0 {
		c8 = c6
		goto G
	}
	fL = fK & 16777215
	l8 = *(*int32)(unsafe.Add(a, _consts[18]))
	if fL < l8 {
		goto eo
	}
	c7 = 0
ep:
	*(*int32)(unsafe.Add(a, _consts[26])) = c7
	c8 = c7
G:
	aM = c8
eq:
	switch aM {
	case 0, 2:
		goto H
	default:
	}
	if c5&1048576 != 0 {
		bK = aM
		bL = aL
		goto I
	}
	if aL == aM {
		goto H
	}
	bK = aM
	bL = aL
I:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bL
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bK
	c9 = bK
	da = bL
F:
	ma = *(*int32)(unsafe.Add(a, _consts[33]))
	bM = ma
	I = c5
	db = c9
	Z = da
	goto bi
H:
	bK = aL
	bL = 0
	goto I
en:
	aM = 0
	goto eq
eo:
	l9 = *(*int32)(unsafe.Add(a, uint32(fL<<4)+uint32(_consts[19])))
	c7 = l9
	goto ep
bj:
	m.StepsLeft = b - 1
	mc = Fn5914(m, d, bM)
	a = m.M
	b = m.StepsLeft
	md = m.G1
	if md == 1 {
		g = C
		h = f
		i = d
		j = bM
		k = I
		l = db
		n = T
		o = Z
		p = w
		q = u
		r = x
		s = 16
		goto a
	}
	aN = mc
	goto bk
bl:
	if f == 0 {
		goto J
	}
	if aN == 2 {
		goto J
	}
	fM = *(*int32)(unsafe.Add(a, uint32(f)))
	mf = base.B2i32(fM != 2)
	if fM != 2 {
		f3 = C
		dn = f
		do = d
		dp = mf
		dq = I
		dr = aN
		ds = T
		dt = Z
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
J:
	bN = c + 20
	aO = c + 16
	aP = c + 24
	goto bm
bn:
	m.StepsLeft = b - 1
	mh = Fn6255(m, d, bN, aO, aP)
	a = m.M
	b = m.StepsLeft
	mi = m.G1
	if mi == 1 {
		g = C
		h = bN
		i = d
		j = aO
		k = I
		l = aP
		n = T
		o = Z
		p = w
		q = u
		r = x
		s = 17
		goto a
	}
	dc = mh
	goto bo
bp:
	fN = 0
	fO = base.B2i32(dc == fN)
	if u&base.B2i32(fO == fN) != 0 {
		f4 = C
		du = fO
		dv = d
		dw = aO
		dx = I
		f5 = aP
		dy = T
		dz = Z
		goto bE
	}
	mk = base.B2i32(I&5 == 1)
	if I&5 == 1 {
		goto er
	}
	fP = 0
es:
	bO = c + 12
	bP = fP
	dd = mk
	goto bq
er:
	fP = int32(uint32(I)>>4) & 256
	goto es
br:
	m.StepsLeft = b - 1
	mm = Fn10416(m, d, bO, bP)
	a = m.M
	b = m.StepsLeft
	mn = m.G1
	if mn == 1 {
		g = C
		h = bO
		i = d
		j = bP
		k = I
		l = dd
		n = T
		o = Z
		p = w
		q = u
		r = x
		s = 18
		goto a
	}
	fQ = mm
	goto bs
bt:
	mp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	mq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bT = c + 24
	aS = mp
	aT = mq
	goto bu
bv:
	de = 0
	ms = m.G1
	if ms == 2 {
		goto et
	}
	ab = bT
	aV = aa
	ap = aS
	fR = de
	fS = de
eu:
	mC = m.G1
	if mC == 2 {
		goto ev
	}
	bU = de
ew:
	mJ = m.G1
	if mJ == 0 {
		goto ex
	}
	bV = fR
	aW = fS
ey:
	mK = m.G1
	if mK == 0 {
		goto ez
	}
eA:
	mL = m.G1
	if ap != 0 {
		goto eB
	}
	fU = 1
eC:
	df = 0
	mM = m.G1
	if base.B2i32(mM == df)|base.B2i32(bU == df) != 0 {
		goto eD
	}
	fV = df
eE:
	if fV != 0 {
		goto eF
	}
	aX = ap
eG:
	mP = m.G1
	if mP == 0 {
		goto eH
	}
	bW = ab
	dg = aX
eI:
	mS = m.G1
	if base.B2i32(mS == 0)|base.B2i32(bU == 1) != 0 {
		goto eJ
	}
eK:
	mU = m.G1
	if mU == 0 {
		goto eL
	}
	aY = bW
	dh = dg
K:
	mV = m.G1
	if mV == 0 {
		goto eM
	}
	fZ = dh
eN:
	bX = aY
	aZ = fZ
L:
	mW = m.G1
	if mW == 0 {
		goto eO
	}
	f1 = bX
	f2 = aZ
eP:
	mX = m.G1
	if mX == 0 {
		goto eQ
	}
	dj = f1
eR:
	mZ = m.G1
	if base.B2i32(mZ == 0)|base.B2i32(bU == 2) != 0 {
		goto eS
	}
eT:
	m1 = m.G1
	if m1 == 0 {
		goto eU
	}
M:
	nb = m.G1
	if nb == 1 {
		g = an
		h = bT
		i = aS
		j = aQ
		k = aa
		l = aT
		n = ao
		o = aR
		p = w
		q = u
		r = x
		s = 19
		goto a
	}
	goto bw
et:
	mt = m.G2
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = mv - 20
	mw = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(mw)))
	mx = *(*int32)(unsafe.Add(a, uint32(aU)))
	my = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	mz = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	mA = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	mB = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	ab = mx
	aV = my
	ap = mz
	fR = mB
	fS = mA
	goto eu
m:
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = dm
	m4 = m.G2
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m6 + 4
	m7 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = dk
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = dl
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = bV
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na + 20
	goto M
ev:
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF - 4
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	bU = mI
	goto ew
ex:
	fT = *(*int32)(unsafe.Add(a, uint32(ab)))
	bV = fT & 4
	aW = fT
	goto ey
ez:
	if aT != 0 {
		aY = ab
		dh = ap
		goto K
	}
	if aW&5 != 1 {
		aY = ab
		dh = ap
		goto K
	}
	goto eA
eB:
	fU = mL
	goto eC
eD:
	fV = fU
	goto eE
eF:
	m.StepsLeft = b - 1
	mN = Fn4562(m)
	a = m.M
	b = m.StepsLeft
	mO = m.G1
	if mO == 1 {
		dk = ab
		dl = ap
		dm = 0
		goto m
	}
	aX = mN
	goto eG
eH:
	mQ = *(*int32)(unsafe.Add(a, uint32(aX+12)))
	if mQ != 1 {
		fX = aX
		goto N
	}
	m.StepsLeft = b - 1
	fW = Fn4501(m, aX)
	a = m.M
	b = m.StepsLeft
	if fW != 0 {
		fX = fW
		goto N
	}
	bX = ab
	aZ = base.B2i32(aV&32512 == 0)
	goto L
N:
	mR = *(*int32)(unsafe.Add(a, _consts[16]))
	bW = mR
	dg = fX
	goto eI
eJ:
	m.StepsLeft = b - 1
	Fn4979(m, bW, 25275097, 0)
	a = m.M
	b = m.StepsLeft
	fY = 1
	mT = m.G1
	if mT == fY {
		dk = bW
		dl = dg
		dm = fY
		goto m
	}
	goto eK
eL:
	base.Wasm_trap_unreachable()
	for {
	}
eM:
	di = base.B2i32(aV&32512 == 0)
	if aV&32512 == 0 {
		bX = aY
		aZ = di
		goto L
	}
	if bV != 0 {
		f1 = aY
		f2 = di
		goto eP
	}
	fZ = di
	goto eN
eO:
	if aZ != 0 {
		goto O
	}
	if bV != 0 {
		goto O
	}
	f0 = aW | 4096
eV:
	*(*int32)(unsafe.Add(a, uint32(bX))) = f0
eW:
	goto M
O:
	if aZ == 0 {
		goto eW
	}
	f0 = aW & -4097
	goto eV
eQ:
	mY = *(*int32)(unsafe.Add(a, _consts[16]))
	dj = mY
	goto eR
eS:
	m.StepsLeft = b - 1
	Fn4979(m, dj, 25275306, 0)
	a = m.M
	b = m.StepsLeft
	m0 = m.G1
	if m0 == 1 {
		dk = dj
		dl = f2
		dm = 2
		goto m
	}
	goto eT
eU:
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(b2))) = ao
	nd = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(an))) = nd
	ne = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b3))) = ne
	*(*int32)(unsafe.Add(a, uint32(ac+4))) = aT
	*(*int32)(unsafe.Add(a, uint32(ac))) = aS
	nf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ac+12))) = nf
	*(*int32)(unsafe.Add(a, uint32(ac+8))) = aa
	m.G0 = c + 32
	m.StepsLeft = b
	return
bz:
	nh = *(*int32)(unsafe.Add(a, _consts[16]))
	bY = nh
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn4979(m, bY, 25280071, 0)
	a = m.M
	b = m.StepsLeft
	nj = m.G1
	if nj == 1 {
		g = bY
		h = dn
		i = do
		j = dp
		k = dq
		l = dr
		n = ds
		o = dt
		p = w
		q = u
		r = x
		s = 20
		goto a
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	nm = *(*int32)(unsafe.Add(a, _consts[16]))
	bZ = nm
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn4979(m, bZ, 25280092, 0)
	a = m.M
	b = m.StepsLeft
	no = m.G1
	if no == 1 {
		g = bZ
		h = du
		i = dv
		j = dw
		k = dx
		l = f5
		n = dy
		o = dz
		p = w
		q = u
		r = x
		s = 21
		goto a
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dA
	v = f6
	f = f7
	d = f8
	dZ = f9
	ae = dA
	t = 0
	aq = ga
	N = gb
	O = w
	G = u
	D = x
	goto Z
}
func Fn6470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, hK, hL, hM, hN, hO, G, hP, hQ, hR, hS, hT, hU, hV, hW, hX int32
	var hY, w, ae, d, f, e, eC, R, eD, H, I, hZ, h0, h1, h2, h3 int32
	var h4, h5, g, h6, h7, cD, a7, c, h8, h9, eE, ia, ib, eF, t, ic int32
	var a8, id, av, ie, eG, ig, a9, ih, ii, ij, ik, il, ba, im, in, io int32
	var ip, bb, cE, eH, eI, iq, ir, is, it, iu, iv, iw, eJ, ix, iy, iz int32
	var cF, cG, iA, eK, iB, iC, eL, iD, iE, iF, iG, iH, iI, iJ, bc, iK int32
	var iL, iM, eM, eN, iN, bd, iO, eO, iP, be, iQ, cH, iR, iS, iT, iU int32
	var iV, eP, iW, iX, bf, eQ, iY, iZ, i0, i1, i2, i3, i4, eR, i5, eS int32
	var V, eT, i6, i7, i8, eU, i9, ja, cI, jb, eV, jc, jd, je, jf, jg int32
	var jh, ji, eW, jj, jk, jl, eX, jm, aw, jn, jo, jp, bg, jq, jr, bh int32
	var S, js, bi, jt, ju, jv, jw, jx, cJ, jy, jz, jA, C, eY, eZ, jB int32
	var jC, jD, jE, jF, jG, jH, e0, jI, e1, bj, cK, e2, jJ, e3, e4, cL int32
	var bk, jK, e5, cM, jL, e6, jM, jN, cN, jO, jP, jQ, jR, e7, e8, af int32
	var cO, jS, e9, jT, cP, fa, jU, jV, jW, jX, jY, jZ, j0, j1, j2, cQ int32
	var j3, j4, j5, ax, j6, bl, j7, bm, bn, fb, bo, cR, cS, j8, j9, bp int32
	var ag, x, y, ka, kb, fc, cT, cU, bq, B, kc, fd, kd, ke, kf, ah int32
	var kg, fe, ff, W, cV, kh, ki, kj, cW, ai, kk, fg, kl, aj, J, km int32
	var fh, kn, ko, kp, kq, kr, fi, cX, ks, br, kt, ku, kv, kw, kx, cY int32
	var ky, kz, kA, D, fj, fk, kB, kC, kD, kE, kF, kG, kH, fl, kI, fm int32
	var bs, cZ, fn, kJ, fo, fp, c0, bt, kK, fq, c1, kL, fr, kM, kN, c2 int32
	var kO, kP, kQ, kR, fs, ft, ak, c3, kS, fu, kT, c4, fv, kU, kV, kW int32
	var kX, kY, kZ, k0, k1, k2, c5, k3, k4, k5, ay, k6, bu, k7, fw, c6 int32
	var k8, k9, la, fx, bv, lb, lc, u, v, ld, le, fy, lf, fz, fA, lg int32
	var lh, c7, c8, fB, fC, z, fD, bw, bx, li, by, lj, lk, X, ll, lm int32
	var ln, az, lo, c9, bz, da, lp, lq, lr, fE, db, al, Y, ls, lt, aA int32
	var lu, fF, lv, bA, lw, lx, ly, lz, lA, bB, lB, lC, lD, lE, bC, dc int32
	var fG, fH, lF, lG, lH, lI, lJ, lK, lL, fI, lM, lN, lO, dd, de, lP int32
	var fJ, lQ, lR, fK, lS, lT, lU, lV, lW, lX, lY, bD, lZ, l5, l6, fL int32
	var l7, bE, l8, fM, l9, aB, ma, df, mb, mc, md, me, mf, fN, mg, mh int32
	var bF, fO, mi, mj, mk, ml, mm, mn, mo, fP, mp, fQ, Z, fR, mq, mr int32
	var ms, fS, mt, mu, dg, mv, fT, mw, mx, my, mz, mA, mB, mC, fU, mD int32
	var mE, mF, fV, mG, aC, mH, mI, mJ, fW, bG, fX, T, bH, dh, mK, bI int32
	var mL, mM, mN, mO, mP, di, mQ, mR, mS, E, fY, fZ, mT, mU, mV, mW int32
	var mX, mY, mZ, f0, m0, f1, bJ, dj, f2, m1, f3, f4, dk, bK, m2, f5 int32
	var dl, m3, f6, m4, m5, dm, m6, m7, m8, m9, f7, f8, am, dn, na, f9 int32
	var nb, do, ga, nc, nd, ne, nf, ng, nh, ni, nj, nk, dp, nl, nm, nn int32
	var aD, no, bL, np, bM, gb, gc, bN, dq, nq, nr, ns, nt, gd, an, aE int32
	var aF, nu, bO, nv, nw, nx, ny, nz, bP, nA, nB, nC, nD, aa, ge, gf int32
	var gg, nE, nF, nG, nH, nI, nJ, nK, bQ, nL, dr, bR, aG, ds, nM, gh int32
	var gi, dt, bS, nN, gj, du, nO, gk, nP, nQ, dv, nR, nS, gl, nT, gm int32
	var gn, gp, bT, nU, nV, aH, nW, nX, gq, nY, dw, nZ, dx, n0, n1, dy int32
	var dz, dA, dB, n2, n3, n4, n5, n6, n7, bU, n8, n9, oa, ob, oc, od int32
	var gr, dC, gs, oe, of, og, dD, gt, oh, gu, gv, oi, gw, bV, bW, P int32
	var oj, dE, ok, ol, om, on, oo, bX, op, oq, or, os, A, dF, dG, gx int32
	var ot, ou, ov, ow, ox, oy, oz, aI, oA, aJ, oB, oC, bY, bZ, gy, gz int32
	var oD, gA, oE, oF, oG, gB, ao, oH, oI, oJ, gC, oK, dH, oL, ap, aK int32
	var oM, oN, oO, gD, gE, oP, oQ, dI, oR, oS, oT, b0, b1, b2, oU, oV int32
	var oW, oX, oY, oZ, b3, o0, o1, o2, gF, o3, aL, o4, gG, o5, Q, b4 int32
	var o6, gH, o7, dJ, o8, o9, pa, pb, pc, dK, pd, pe, pf, ab, gI, gJ int32
	var pg, ph, pi, pj, pk, pl, pm, aq, pn, po, pp, pq, b5, b6, pr, gK int32
	var ps, pt, K, pu, ar, pv, pw, b7, px, gL, py, pz, dL, pA, pB, pC int32
	var gM, dM, b8, pD, gN, gO, gP, pE, dN, aM, pF, gQ, pG, dO, pH, pI int32
	var pJ, pK, dP, pL, pM, pN, dQ, pO, aN, aO, aP, aQ, pP, pQ, pR, pS int32
	var pT, pU, dR, pV, pW, pX, gR, pY, aR, pZ, b9, p0, gS, gT, gU, p1 int32
	var dS, dT, p2, p3, p4, gV, ca, dU, dV, dW, dX, p5, p6, cb, p7, p8 int32
	var p9, as, aS, aT, aU, aV, aW, qa, qb, qc, gW, dY, dZ, d0, d1, d2 int32
	var qd, qe, cc, qf, qg, qh, d3, cd, ce, cf, cg, ch, qi, d4, qj, qk int32
	var ql, qm, qn, gX, qo, qp, gY, gZ, qq, qr, qs, qt, qu, qv, qw, g0 int32
	var qx, qy, d5, g1, d6, d7, qz, g2, qA, qB, qC, qD, qE, qF, qG, qH int32
	var g3, qI, qJ, qK, qL, qM, qN, ci, qO, qP, qQ, g4, d8, d9, ea, eb int32
	var ec, qR, qS, cj, qT, qU, qV, ed, ck, cl, cm, cn, co, qW, ee, qX int32
	var qY, qZ, q0, q1, g5, q2, q3, g6, g7, q4, q5, q6, q7, q8, q9, ra int32
	var g8, rb, rc, ef, g9, eg, eh, rd, ha, re, rf, rg, rh, ri, rj, rk int32
	var rl, hb, rm, rn, ro, rp, rq, rr, cp, rs, rt, ru, cq, cr, aX, cs int32
	var ct, cu, rv, rw, cv, rx, ry, rz, rA, rB, rC, ei, rD, rE, rF, cw int32
	var ej, ek, rG, rH, rI, rJ, rK, rL, rM, el, rN, hc, rO, rP, em, rQ int32
	var hd, rR, rS, he, hf, rT, rU, rV, rW, rX, rY, en, rZ, r0, r1, r2 int32
	var r3, aY, cx, hg, hh, cy, eo, hi, hj, hk, hl, r4, cz, at, r5, r6 int32
	var r7, ep, r8, hm, hn, ho, hp, hq, hr, hs, ac, aZ, a0, L, a1, a2 int32
	var U, a3, a4, r9, ht, sa, a5, N, sb, hu, sc, sd, se, sf, sg, sh int32
	var eq, si, cA, sj, sk, sl, sm, sn, er, so, sp, sq, F, hv, hw, sr int32
	var ss, st, su, sv, sw, sx, hx, sy, hy, cB, es, hz, sz, hA, hB, et int32
	var cC, sA, hC, eu, sB, hD, sC, sD, ev, sE, sF, sG, sH, hE, hF, au int32
	var ew, sI, hG, sJ, ex, hH, sK, sL, sM, sN, sO, sP, sQ, sR, sS, ey int32
	var sT, sU, sV, a6, sW, ez, sX, sY, sZ, s0, s1, s2, hI, hJ, eA, eB int32
	var s3, h, i, j, k, l, n, o, p, q, r, s, s4, s5, s6, s7 int32
	var s8, s9, O, ta, tb, tc int32
	_ = sZ
	ad = 0
	hK = m.G1
	if hK == 2 {
		goto J
	}
	w = l0
	ae = l1
	d = l2
	f = l3
	e = l4
	eC = ad
	R = ad
	eD = ad
	H = ad
	I = ad
K:
	hZ = m.G1
	if hZ == 2 {
		goto L
	}
	g = ad
M:
	h6 = m.G1
	if h6 == 0 {
		goto N
	}
	a7 = eC
	c = eD
O:
	h8 = m.G1
	if h8|a7 != 0 {
		goto P
	}
	t = ae >> 1
Q:
	ic = m.G1
	if ic != 0 {
		goto R
	}
	a8 = base.B2i32(t < 0)
S:
	id = m.G1
	if id == 0 {
		goto T
	}
	av = a8
U:
	ie = m.G1
	if av != 0 {
		goto V
	}
	eG = 1
W:
	if eG != 0 {
		goto X
	}
	eO = av
Y:
	iP = m.G1
	if iP != 0 {
		goto Z
	}
	be = c + 60
aa:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(g == 2) != 0 {
		goto ab
	}
	aw = be
ac:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(g == 3) != 0 {
		goto ad
	}
ae:
	jp = m.G1
	if jp == 0 {
		goto af
	}
	bh = aw
	S = R
ag:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(g == 4) != 0 {
		goto ah
	}
	bl = H
ai:
	j7 = m.G1
	if j7 == 0 {
		goto aj
	}
	bo = bh
	cR = bl
	cS = I
ak:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(g == 5) != 0 {
		goto al
	}
am:
	bp = bo
	ag = S
	x = cR
	y = cS
m:
	ka = m.G1
	if ka == 0 {
		goto an
	}
	bq = bp
	B = ag
ao:
	kc = m.G1
	if bq != 0 {
		goto ap
	}
	fd = 1
aq:
	if fd != 0 {
		goto ar
	}
as:
	kf = m.G1
	if kf == 0 {
		goto at
	}
	W = w
	cV = bq
au:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(g == 7) != 0 {
		goto av
	}
aw:
	kj = m.G1
	if kj == 0 {
		goto ax
	}
	ai = cV
ay:
	kk = m.G1
	if kk == 0 {
		goto az
	}
	aj = W
	J = t
aA:
	km = m.G1
	if aj != 0 {
		goto aB
	}
	fh = 1
aC:
	if fh == 0 {
		bv = aj
		goto n
	}
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(g == 8) != 0 {
		goto aD
	}
aE:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(g == 9) != 0 {
		goto aF
	}
aG:
	kr = m.G1
	if kr == 0 {
		goto aH
	}
	cX = aj
aI:
	ks = m.G1
	if base.B2i32(ks == 0)|base.B2i32(g == 10) != 0 {
		goto aJ
	}
	bu = cX
aK:
	k7 = m.G1
	if k7 == 0 {
		goto aL
	}
	c6 = bu
aM:
	k8 = m.G1
	if base.B2i32(k8 == 0)|base.B2i32(g == 11) != 0 {
		goto aN
	}
	fx = c6
aO:
	bv = fx
n:
	lb = m.G1
	if lb == 0 {
		goto aP
	}
	u = bv
	v = J
aQ:
	ld = m.G1
	if ld == 0 {
		goto aR
	}
	fB = ai
	fC = B
	z = x
aS:
	fD = fB
	bw = fC
	bx = y
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	li = m.G1
	if li != 0 {
		goto aU
	}
	by = base.B2i32(e == 0)
aV:
	lj = m.G1
	if lj == 0 {
		goto aW
	}
	X = by
aX:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(g == 12) != 0 {
		goto aY
	}
	az = bw
aZ:
	lo = m.G1
	if lo == 0 {
		goto a0
	}
	bz = az
	da = bx
a1:
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(g == 13) != 0 {
		goto a2
	}
	fE = X
a3:
	db = fE
	al = bz
	Y = da
t:
	ls = m.G1
	if ls == 0 {
		goto a4
	}
	aA = db
a5:
	lu = m.G1
	if aA != 0 {
		goto a6
	}
	fF = 1
a7:
	if fF != 0 {
		goto a8
	}
	fM = aA
a9:
	l9 = m.G1
	if l9 != 0 {
		goto ba
	}
	aB = c + 60
bb:
	ma = m.G1
	if base.B2i32(ma == 0)|base.B2i32(g == 15) != 0 {
		goto bc
	}
	aC = al
bd:
	mH = m.G1
	if base.B2i32(mH == 0)|base.B2i32(g == 16) != 0 {
		goto be
	}
bf:
	mJ = m.G1
	if mJ == 0 {
		goto bg
	}
	T = aB
	bH = aC
	dh = Y
bh:
	mK = m.G1
	if base.B2i32(mK == 0)|base.B2i32(g == 17) != 0 {
		goto bi
	}
	bL = dh
bj:
	np = m.G1
	if np == 0 {
		goto bk
	}
	bN = bH
	dq = bL
bl:
	nq = m.G1
	if base.B2i32(nq == 0)|base.B2i32(g == 18) != 0 {
		goto bm
	}
bn:
	ns = m.G1
	if ns == 0 {
		goto bo
	}
	gd = T
bp:
	an = gd
	aE = bN
	aF = dq
o:
	nu = m.G1
	if base.B2i32(nu == 0)|base.B2i32(g == 19) != 0 {
		goto bq
	}
br:
	oc = m.G1
	if oc == 0 {
		goto bs
	}
	bV = an
	bW = aE
	P = aF
bt:
	oj = m.G1
	if base.B2i32(oj == 0)|base.B2i32(g == 20) != 0 {
		goto bu
	}
	aL = bV
bv:
	o4 = m.G1
	if o4 == 0 {
		goto bw
	}
	Q = aL
	b4 = bW
bx:
	o6 = m.G1
	if e != 0 {
		goto by
	}
	gH = 1
bz:
	if gH != 0 {
		goto bA
	}
	b9 = b4
bB:
	p0 = m.G1
	if p0 == 0 {
		goto bC
	}
	dS = u
	dT = v
bD:
	p2 = m.G1
	if base.B2i32(p2 == 0)|base.B2i32(g == 22) != 0 {
		goto bE
	}
bF:
	p4 = m.G1
	if p4 == 0 {
		goto bG
	}
	gV = dS
	ca = dT
	dU = Q
	dV = b9
	dW = z
	dX = P
bH:
	p5 = m.G1
	if p5 == 0 {
		goto bI
	}
	cb = gV
bJ:
	p7 = m.G1
	if base.B2i32(p7 == 0)|base.B2i32(g == 23) != 0 {
		goto bK
	}
bL:
	p9 = m.G1
	if p9 == 0 {
		goto bM
	}
	as = cb
	aS = ca
	aT = dU
	aU = dV
	aV = dW
	aW = dX
p:
	qa = m.G1
	if base.B2i32(qa == 0)|base.B2i32(g == 24) != 0 {
		goto bN
	}
bO:
	qc = m.G1
	if qc == 0 {
		goto bP
	}
	gW = as
	dY = aS
	dZ = aT
	d0 = aU
	d1 = aV
	d2 = aW
bQ:
	qd = m.G1
	if qd == 0 {
		goto bR
	}
	cc = gW
bS:
	qf = m.G1
	if base.B2i32(qf == 0)|base.B2i32(g == 25) != 0 {
		goto bT
	}
bU:
	qh = m.G1
	if qh == 0 {
		goto bV
	}
	d3 = cc
	cd = dY
	ce = dZ
	cf = d0
	cg = d1
	ch = d2
bW:
	qi = m.G1
	if base.B2i32(qi == 0)|base.B2i32(g == 26) != 0 {
		goto bX
	}
bY:
	qM = m.G1
	if qM == 0 {
		goto bZ
	}
	ci = d3
b0:
	qO = m.G1
	if base.B2i32(qO == 0)|base.B2i32(g == 27) != 0 {
		goto b1
	}
b2:
	qQ = m.G1
	if qQ == 0 {
		goto b3
	}
	g4 = ci
	d8 = cd
	d9 = ce
	ea = cf
	eb = cg
	ec = ch
b4:
	qR = m.G1
	if qR == 0 {
		goto b5
	}
	cj = g4
b6:
	qT = m.G1
	if base.B2i32(qT == 0)|base.B2i32(g == 28) != 0 {
		goto b7
	}
b8:
	qV = m.G1
	if qV == 0 {
		goto b9
	}
	ed = cj
	ck = d8
	cl = d9
	cm = ea
	cn = eb
	co = ec
ca:
	qW = m.G1
	if base.B2i32(qW == 0)|base.B2i32(g == 29) != 0 {
		goto cb
	}
cc:
	rq = m.G1
	if rq == 0 {
		goto cd
	}
	cp = ed
ce:
	rs = m.G1
	if base.B2i32(rs == 0)|base.B2i32(g == 30) != 0 {
		goto cf
	}
cg:
	ru = m.G1
	if ru == 0 {
		goto ch
	}
	cq = cp
	cr = ck
	aX = cl
	cs = cm
	ct = cn
	cu = co
u:
	rv = m.G1
	if rv == 0 {
		goto ci
	}
	cv = cq
cj:
	rx = m.G1
	if base.B2i32(rx == 0)|base.B2i32(g == 31) != 0 {
		goto ck
	}
cl:
	r3 = m.G1
	if r3 == 0 {
		goto cm
	}
	aY = cv
	cx = cr
	hg = d
	hh = f
	cy = aX
	eo = cs
	hi = g
	hj = c
	hk = ct
	hl = cu
cn:
	r4 = m.G1
	if r4 == 0 {
		goto co
	}
	hn = aY
	ho = cx
	hp = e
	hq = cy
cp:
	hr = hn
	hs = ho
	ac = hg
	aZ = hh
	a0 = hp
	L = hq
	a1 = eo
	a2 = hi
	U = hj
	a3 = hk
	a4 = hl
cq:
	r9 = m.G1
	if r9 == 0 {
		goto cr
	}
	a5 = hr
	N = hs
cs:
	sb = m.G1
	if a5 != 0 {
		goto ct
	}
	hu = 1
cu:
	if hu == 0 {
		goto g
	}
	sc = m.G1
	if base.B2i32(sc == 0)|base.B2i32(a2 == 32) != 0 {
		goto cv
	}
cw:
	se = m.G1
	if base.B2i32(se == 0)|base.B2i32(a2 == 33) != 0 {
		goto cx
	}
cy:
	sg = m.G1
	if sg == 0 {
		goto cz
	}
	eq = a5
cA:
	si = m.G1
	if base.B2i32(si == 0)|base.B2i32(a2 == 34) != 0 {
		goto cB
	}
	ez = eq
cC:
	sX = m.G1
	if base.B2i32(sX == 0)&base.B2i32(uint32(ez-L) < 4097) != 0 {
		goto g
	}
	sY = m.G1
	if base.B2i32(sY == 0)|base.B2i32(a2 == 35) != 0 {
		goto cD
	}
g:
	s1 = m.G1
	if s1 != 0 {
		goto cE
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(U)+60))
	if L != 0 {
		goto cF
	}
	hI = 2
cG:
	hJ = hI
cH:
	eA = U
	eB = hJ
v:
	s3 = m.G1
	if s3 == 0 {
		goto cI
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 40
	hO = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(hO)))
	hP = *(*int32)(unsafe.Add(a, uint32(G)))
	hQ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	hR = *(*int32)(unsafe.Add(a, uint32(G)+12))
	hS = *(*int32)(unsafe.Add(a, uint32(G)+16))
	hT = *(*int32)(unsafe.Add(a, uint32(G)+20))
	hU = *(*int32)(unsafe.Add(a, uint32(G)+24))
	hV = *(*int32)(unsafe.Add(a, uint32(G)+28))
	hW = *(*int32)(unsafe.Add(a, uint32(G)+32))
	hX = *(*int32)(unsafe.Add(a, uint32(G)+36))
	hY = *(*int32)(unsafe.Add(a, uint32(G)+4))
	w = hP
	ae = hY
	d = hQ
	f = hR
	e = hS
	eC = hT
	R = hU
	eD = hV
	H = hW
	I = hX
	goto K
a:
	s4 = m.G2
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	*(*int32)(unsafe.Add(a, uint32(s5))) = s
	s6 = m.G2
	s7 = m.G2
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)))
	*(*int32)(unsafe.Add(a, uint32(s6))) = s8 + 4
	s9 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(s9)))
	*(*int32)(unsafe.Add(a, uint32(O))) = h
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(O)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(O)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(O)+36)) = r
	ta = m.G2
	tb = m.G2
	tc = *(*int32)(unsafe.Add(a, uint32(tb)))
	*(*int32)(unsafe.Add(a, uint32(ta))) = tc + 40
	m.StepsLeft = b
	return 0
L:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 4
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	g = h5
	goto M
N:
	h7 = m.G0
	cD = h7 + -64
	m.G0 = cD
	*(*int32)(unsafe.Add(a, uint32(cD)+60)) = d
	a7 = base.B2i32(ae&1 == 0)
	c = cD
	goto O
P:
	h9 = m.G1
	eE = 0
	if base.B2i32(h9 == eE)|base.B2i32(g == eE) != 0 {
		goto cJ
	}
	eF = ae
cK:
	t = eF
	goto Q
cJ:
	m.StepsLeft = b - 1
	ia = Fn7346(m, ae)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == 1 {
		h = w
		i = ae
		j = d
		k = f
		l = e
		n = a7
		o = R
		p = c
		q = H
		r = I
		s = 0
		goto a
	}
	eF = ia
	goto cK
R:
	a8 = a7
	goto S
T:
	if a8 != 0 {
		gV = w
		ca = t
		dU = a8
		dV = R
		dW = H
		dX = I
		goto bH
	}
	av = base.B2i32(d != 2)
	goto U
V:
	eG = ie
	goto W
X:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(g == 1) != 0 {
		goto cL
	}
	bd = av
cM:
	iO = m.G1
	if iO == 0 {
		goto cN
	}
	eO = bd
	goto Y
cL:
	a9 = 0
	ih = m.G1
	if ih == 2 {
		goto cO
	}
	bb = a9
	cE = t
	eH = a9
	eI = a9
cP:
	iq = m.G1
	if iq == 2 {
		goto cQ
	}
	eJ = a9
cR:
	ix = m.G1
	if ix == 0 {
		goto cS
	}
	cF = eH
	cG = eI
cT:
	iA = m.G1
	eK = 0
	if base.B2i32(iA == eK)|base.B2i32(eJ == eK) != 0 {
		goto cU
	}
	eL = bb
cV:
	iD = m.G1
	if iD == 0 {
		goto cW
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	eN = 1
	iN = m.G1
	if iN == eN {
		h = w
		i = t
		j = d
		k = f
		l = e
		n = av
		o = R
		p = c
		q = H
		r = I
		s = eN
		goto a
	}
	bd = eM
	goto cM
cO:
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik - 16
	il = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(il)))
	im = *(*int32)(unsafe.Add(a, uint32(ba)))
	in = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	io = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	ip = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	bb = im
	cE = in
	eH = ip
	eI = io
	goto cP
cX:
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = 0
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 4
	iJ = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = cE
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = cF
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 16
	eM = 0
	goto w
cQ:
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - 4
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	eJ = iw
	goto cR
cS:
	iy = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	iz = Fn4522(m)
	a = m.M
	b = m.StepsLeft
	cF = iy
	cG = iz
	goto cT
cU:
	m.StepsLeft = b - 1
	iB = Fn9412(m, cF, bb, cE, cG)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		goto cX
	}
	eL = iB
	goto cV
cW:
	eM = eL
	goto w
cN:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bd
	bp = bd
	ag = R
	x = H
	y = I
	goto m
Z:
	be = eO
	goto aa
ab:
	cH = 0
	iR = m.G1
	if iR == 2 {
		goto cY
	}
	bf = be
	eQ = cH
cZ:
	iY = m.G1
	if iY == 2 {
		goto c0
	}
	eR = cH
c1:
	i5 = m.G1
	if i5 == 0 {
		goto c2
	}
	V = eQ
	eT = cH
c3:
	i6 = m.G1
	if i6 == 0 {
		goto c4
	}
c5:
	i8 = m.G1
	eU = 0
	if base.B2i32(i8 == eU)|base.B2i32(eR == eU) != 0 {
		goto c6
	}
	cI = V
c7:
	jb = m.G1
	if jb == 0 {
		goto c8
	}
c9:
	eV = cI
da:
	jc = m.G1
	if jc == 0 {
		goto db
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	jm = m.G1
	if jm == 1 {
		h = w
		i = t
		j = d
		k = f
		l = e
		n = be
		o = R
		p = c
		q = H
		r = I
		s = 2
		goto a
	}
	aw = eX
	goto ac
cY:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 8
	iV = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(iV)))
	iW = *(*int32)(unsafe.Add(a, uint32(eP)))
	iX = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	bf = iW
	eQ = iX
	goto cZ
dc:
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(je))) = 0
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + 4
	ji = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = bf
	*(*int32)(unsafe.Add(a, uint32(eW)+4)) = V
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl + 8
	eX = 0
	goto x
c0:
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 - 4
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	eR = i4
	goto c1
c2:
	eS = *(*int32)(unsafe.Add(a, uint32(bf)))
	V = eS
	eT = base.B2i32(eS == 0)
	goto c3
c4:
	if eT != 0 {
		goto y
	}
	if V&3 != 0 {
		goto y
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if i7&31 == 5 {
		eV = V
		goto da
	}
y:
	goto c5
c6:
	m.StepsLeft = b - 1
	i9 = Fn7561(m, V, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		goto dc
	}
	cI = i9
	goto c7
c8:
	*(*int32)(unsafe.Add(a, uint32(bf))) = cI
	goto c9
db:
	eX = eV
	goto x
ad:
	m.StepsLeft = b - 1
	Fn9456(m, aw)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		h = w
		i = t
		j = d
		k = f
		l = e
		n = aw
		o = R
		p = c
		q = H
		r = I
		s = 3
		goto a
	}
	goto ae
af:
	bg = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	jq = base.B2i32(t <= bg)
	if t <= bg {
		bp = bg
		ag = jq
		x = H
		y = I
		goto m
	}
	jr = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bh = bg
	S = jr
	goto ag
ah:
	bi = 0
	jt = m.G1
	if jt == 2 {
		goto dd
	}
	C = S
	eY = bi
	eZ = bi
de:
	jB = m.G1
	if jB == 2 {
		goto df
	}
	e0 = bi
dg:
	jI = m.G1
	if jI == 0 {
		goto dh
	}
	bj = eY
	cK = eZ
	e2 = bi
di:
	jJ = m.G1
	if jJ == 0 {
		goto dj
	}
	cL = bj
	bk = cK
dk:
	jK = m.G1
	if bk != 0 {
		goto dl
	}
	e5 = 1
dm:
	cM = 0
	jL = m.G1
	if base.B2i32(jL == cM)|base.B2i32(e0 == cM) != 0 {
		goto dn
	}
	e6 = cM
do:
	if e6 != 0 {
		goto dp
	}
	cN = cL
dq:
	jO = m.G1
	if jO == 0 {
		goto dr
	}
	e7 = cN
	e8 = bk
ds:
	af = e7
	cO = e8
dt:
	jS = m.G1
	if jS == 0 {
		goto du
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	j6 = m.G1
	if j6 == 1 {
		h = w
		i = t
		j = d
		k = f
		l = e
		n = bh
		o = S
		p = c
		q = H
		r = I
		s = 4
		goto a
	}
	bl = ax
	goto ai
dd:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 12
	jx = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(jx)))
	jy = *(*int32)(unsafe.Add(a, uint32(cJ)))
	jz = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	jA = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	C = jy
	eY = jz
	eZ = jA
	goto de
dv:
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = 0
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 + 4
	j2 = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = C
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(cQ)+8)) = bk
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 + 12
	ax = 0
	goto b
df:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 4
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	e0 = jH
	goto dg
dh:
	e1 = *(*int32)(unsafe.Add(a, uint32(C)))
	bj = e1
	cK = -17
	e2 = base.B2i32(uint32(e1&532676608) < 12582912)
	goto di
dj:
	if e2 != 0 {
		af = bj
		cO = cK
		goto dt
	}
	e3 = 127
	e4 = int32(uint32(bj)>>22) & e3
	cL = e4
	bk = base.B2i32(e4 != e3)
	goto dk
dl:
	e5 = jK
	goto dm
dn:
	e6 = e5
	goto do
dp:
	m.StepsLeft = b - 1
	jM = Fn4504(m, C)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == 1 {
		goto dv
	}
	cN = jM
	goto dq
dr:
	m.StepsLeft = b - 1
	jP = Fn4511(m, cN)
	a = m.M
	b = m.StepsLeft
	jQ = *(*int32)(unsafe.Add(a, uint32(jP+12)))
	jR = *(*int32)(unsafe.Add(a, uint32(C)))
	e7 = jR
	e8 = -16 - jQ
	goto ds
du:
	if af&8192 == 0 {
		goto dw
	}
	if af&1073745920 != 0 {
		goto dx
	}
	jW = *(*int32)(unsafe.Add(a, uint32(C+20)))
	ax = jW
	goto b
dw:
	if C == 0 {
		goto h
	}
	if C&3 != 0 {
		goto h
	}
	if af&31 != 26 {
		goto h
	}
	if af&118810 == 53274 {
		goto h
	}
	if af&131072 != 0 {
		goto dy
	}
	e9 = 1610612736
dz:
	cP = e9
dA:
	fa = 66584576
	if cP&fa != fa {
		goto dB
	}
	m.StepsLeft = b - 1
	jU = Fn5537(m, C)
	a = m.M
	b = m.StepsLeft
	ax = jU + cO
	goto b
h:
	jT = *(*int32)(unsafe.Add(a, uint32(C+8)))
	cP = jT
	goto dA
dy:
	e9 = 1879048193
	goto dz
dB:
	ax = cO + (int32(uint32(cP)>>17)&508 + 12)
	goto b
dx:
	jV = *(*int32)(unsafe.Add(a, uint32(C+12)))
	ax = jV
	goto b
aj:
	bm = t - bh
	bn = *(*int32)(unsafe.Add(a, uint32(S+12)))
	fb = base.B2i32(uint32(bm) <= uint32(bl-bn))
	if uint32(bm) <= uint32(bl-bn) {
		bp = bm
		ag = S
		x = fb
		y = bn
		goto m
	}
	bo = bm
	cR = fb
	cS = bn
	goto ak
al:
	m.StepsLeft = b - 1
	Fn9510(m, S, bo)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		h = w
		i = t
		j = d
		k = f
		l = e
		n = bo
		o = S
		p = c
		q = cR
		r = cS
		s = 5
		goto a
	}
	goto am
an:
	kb = base.B2i32(w == 0)
	if w == 0 {
		as = w
		aS = t
		aT = kb
		aU = ag
		aV = x
		aW = y
		goto p
	}
	fc = w & 3
	if fc != 0 {
		as = w
		aS = t
		aT = fc
		aU = ag
		aV = x
		aW = y
		goto p
	}
	cT = *(*int32)(unsafe.Add(a, uint32(w)))
	cU = cT & 2048
	if cU != 0 {
		as = w
		aS = t
		aT = cT
		aU = cU
		aV = x
		aW = y
		goto p
	}
	bq = base.B2i32(cT&16415 != 16389)
	B = cU
	goto ao
ap:
	fd = kc
	goto aq
ar:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(g == 6) != 0 {
		goto dC
	}
dD:
	goto as
dC:
	m.StepsLeft = b - 1
	Fn9456(m, w)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == 1 {
		h = w
		i = t
		j = d
		k = f
		l = e
		n = bq
		o = B
		p = c
		q = x
		r = y
		s = 6
		goto a
	}
	goto dD
at:
	ah = *(*int32)(unsafe.Add(a, uint32(w+12)))
	kg = base.B2i32(ah == 0)
	if ah == 0 {
		gW = ah
		dY = t
		dZ = kg
		d0 = B
		d1 = x
		d2 = y
		goto bQ
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	ff = base.B2i32(fe < 0)
	if fe < 0 {
		d3 = ah
		cd = t
		ce = ff
		cf = B
		cg = x
		ch = y
		goto bW
	}
	W = ah
	cV = ff
	goto au
av:
	m.StepsLeft = b - 1
	Fn6201(m, W)
	a = m.M
	b = m.StepsLeft
	ki = m.G1
	if ki == 1 {
		h = W
		i = t
		j = d
		k = f
		l = e
		n = cV
		o = B
		p = c
		q = x
		r = y
		s = 7
		goto a
	}
	goto aw
ax:
	cW = *(*int32)(unsafe.Add(a, uint32(W+96)))
	if cW != 0 {
		g4 = W
		d8 = t
		d9 = cW
		ea = B
		eb = x
		ec = y
		goto b4
	}
	ai = cW
	goto ay
az:
	if t != 0 {
		u = W
		v = t
		goto aQ
	}
	fg = *(*int32)(unsafe.Add(a, uint32(c)+60))
	kl = *(*int32)(unsafe.Add(a, uint32(fg+12)))
	aj = base.B2i32(kl == 0)
	J = fg
	goto aA
aB:
	fh = km
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn9456(m, J)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == 1 {
		h = aj
		i = J
		j = d
		k = f
		l = e
		n = ai
		o = B
		p = c
		q = x
		r = y
		s = 8
		goto a
	}
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn9453(m, J, 0)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		h = aj
		i = J
		j = d
		k = f
		l = e
		n = ai
		o = B
		p = c
		q = x
		r = y
		s = 9
		goto a
	}
	goto aG
aH:
	fi = base.B2i32(d != 2)
	if d != 2 {
		bv = fi
		goto n
	}
	cX = fi
	goto aI
aJ:
	br = 0
	kt = m.G1
	if kt == 2 {
		goto dE
	}
	D = J
	fj = br
	fk = br
dF:
	kB = m.G1
	if kB == 2 {
		goto dG
	}
	fl = br
dH:
	kI = m.G1
	if kI == 0 {
		goto dI
	}
	bs = fj
	cZ = fk
	fn = br
dJ:
	kJ = m.G1
	if kJ == 0 {
		goto dK
	}
	c0 = bs
	bt = cZ
dL:
	kK = m.G1
	if bt != 0 {
		goto dM
	}
	fq = 1
dN:
	c1 = 0
	kL = m.G1
	if base.B2i32(kL == c1)|base.B2i32(fl == c1) != 0 {
		goto dO
	}
	fr = c1
dP:
	if fr != 0 {
		goto dQ
	}
	c2 = c0
dR:
	kO = m.G1
	if kO == 0 {
		goto dS
	}
	fs = c2
	ft = bt
dT:
	ak = fs
	c3 = ft
dU:
	kS = m.G1
	if kS == 0 {
		goto dV
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k6 = m.G1
	if k6 == 1 {
		h = cX
		i = J
		j = d
		k = f
		l = e
		n = ai
		o = B
		p = c
		q = x
		r = y
		s = 10
		goto a
	}
	bu = ay
	goto aK
dE:
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw - 12
	kx = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(kx)))
	ky = *(*int32)(unsafe.Add(a, uint32(cY)))
	kz = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	kA = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	D = ky
	fj = kz
	fk = kA
	goto dF
dW:
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = 0
	kZ = m.G2
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k1 + 4
	k2 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = D
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = c0
	*(*int32)(unsafe.Add(a, uint32(c5)+8)) = bt
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 + 12
	ay = 0
	goto c
dG:
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE - 4
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	fl = kH
	goto dH
dI:
	fm = *(*int32)(unsafe.Add(a, uint32(D)))
	bs = fm
	cZ = -17
	fn = base.B2i32(uint32(fm&532676608) < 12582912)
	goto dJ
dK:
	if fn != 0 {
		ak = bs
		c3 = cZ
		goto dU
	}
	fo = 127
	fp = int32(uint32(bs)>>22) & fo
	c0 = fp
	bt = base.B2i32(fp != fo)
	goto dL
dM:
	fq = kK
	goto dN
dO:
	fr = fq
	goto dP
dQ:
	m.StepsLeft = b - 1
	kM = Fn4504(m, D)
	a = m.M
	b = m.StepsLeft
	kN = m.G1
	if kN == 1 {
		goto dW
	}
	c2 = kM
	goto dR
dS:
	m.StepsLeft = b - 1
	kP = Fn4511(m, c2)
	a = m.M
	b = m.StepsLeft
	kQ = *(*int32)(unsafe.Add(a, uint32(kP+12)))
	kR = *(*int32)(unsafe.Add(a, uint32(D)))
	fs = kR
	ft = -16 - kQ
	goto dT
dV:
	if ak&8192 == 0 {
		goto dX
	}
	if ak&1073745920 != 0 {
		goto dY
	}
	kW = *(*int32)(unsafe.Add(a, uint32(D+20)))
	ay = kW
	goto c
dX:
	if D == 0 {
		goto i
	}
	if D&3 != 0 {
		goto i
	}
	if ak&31 != 26 {
		goto i
	}
	if ak&118810 == 53274 {
		goto i
	}
	if ak&131072 != 0 {
		goto dZ
	}
	fu = 1610612736
d0:
	c4 = fu
d1:
	fv = 66584576
	if c4&fv != fv {
		goto d2
	}
	m.StepsLeft = b - 1
	kU = Fn5537(m, D)
	a = m.M
	b = m.StepsLeft
	ay = kU + c3
	goto c
i:
	kT = *(*int32)(unsafe.Add(a, uint32(D+8)))
	c4 = kT
	goto d1
dZ:
	fu = 1879048193
	goto d0
d2:
	ay = c3 + (int32(uint32(c4)>>17)&508 + 12)
	goto c
dY:
	kV = *(*int32)(unsafe.Add(a, uint32(D+12)))
	ay = kV
	goto c
aL:
	fw = base.B2i32(uint32(bu) < 4097)
	if uint32(bu) < 4097 {
		bv = fw
		goto n
	}
	c6 = fw
	goto aM
aN:
	m.StepsLeft = b - 1
	k9 = Fn9415(m, J, 0)
	a = m.M
	b = m.StepsLeft
	la = m.G1
	if la == 1 {
		h = c6
		i = J
		j = d
		k = f
		l = e
		n = ai
		o = B
		p = c
		q = x
		r = y
		s = 11
		goto a
	}
	fx = k9
	goto aO
aP:
	lc = *(*int32)(unsafe.Add(a, uint32(c)+60))
	eA = c
	eB = lc
	goto v
aR:
	if e != 0 {
		goto z
	}
	le = *(*int32)(unsafe.Add(a, uint32(u+56)))
	if le != 0 {
		goto z
	}
	fy = *(*int32)(unsafe.Add(a, uint32(u+8)))
	lf = base.B2i32(fy < 0)
	if fy < 0 {
		ed = u
		ck = v
		cl = lf
		cm = B
		cn = x
		co = y
		goto ca
	}
z:
	fz = *(*int32)(unsafe.Add(a, uint32(c)+60))
	fA = fz + 16
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(fz)+1)))
	if lg&32 != 0 {
		goto d3
	}
	c7 = fA
d4:
	c8 = *(*int32)(unsafe.Add(a, uint32(u+56)))
	if 0 < c8 {
		aY = u
		cx = v
		hg = d
		hh = f
		cy = c8
		eo = c7
		hi = g
		hj = c
		hk = x
		hl = y
		goto cn
	}
	fB = c8
	fC = c7
	z = u + 8
	goto aS
d3:
	lh = *(*int32)(unsafe.Add(a, uint32(fA)))
	c7 = lh
	goto d4
aU:
	by = fD
	goto aV
aW:
	if by != 0 {
		db = by
		al = bw
		Y = bx
		goto t
	}
	lk = *(*int32)(unsafe.Add(a, uint32(z)))
	X = lk
	goto aX
aY:
	m.StepsLeft = b - 1
	lm = Fn12356(m, X, 3, 0)
	a = m.M
	b = m.StepsLeft
	ln = m.G1
	if ln == 1 {
		h = u
		i = v
		j = d
		k = f
		l = e
		n = X
		o = bw
		p = c
		q = z
		r = bx
		s = 12
		goto a
	}
	az = lm
	goto aZ
a0:
	c9 = az & 4
	if c9 != 0 {
		db = X
		al = az
		Y = c9
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = az | 4
	bz = c + 16
	da = c9
	goto a1
a2:
	m.StepsLeft = b - 1
	lq = Fn12356(m, X, 4, bz)
	a = m.M
	b = m.StepsLeft
	lr = m.G1
	if lr == 1 {
		h = u
		i = v
		j = d
		k = f
		l = e
		n = X
		o = bz
		p = c
		q = z
		r = da
		s = 13
		goto a
	}
	fE = lq
	goto a3
a4:
	lt = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aA = base.B2i32(lt != 2)
	goto a5
a6:
	fF = lu
	goto a7
a8:
	lv = m.G1
	if base.B2i32(lv == 0)|base.B2i32(g == 14) != 0 {
		goto d5
	}
	bE = aA
d6:
	l8 = m.G1
	if l8 == 0 {
		goto d7
	}
	fM = bE
	goto a9
d5:
	bA = 0
	lw = m.G1
	if lw == 2 {
		goto d8
	}
	bC = bA
	dc = v
	fG = bA
	fH = bA
d9:
	lF = m.G1
	if lF == 2 {
		goto ea
	}
	fI = bA
eb:
	lM = m.G1
	if lM == 0 {
		goto ec
	}
	dd = fG
	de = fH
ed:
	lP = m.G1
	fJ = 0
	if base.B2i32(lP == fJ)|base.B2i32(fI == fJ) != 0 {
		goto ee
	}
	fK = bC
ef:
	lS = m.G1
	if lS == 0 {
		goto eg
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	l7 = m.G1
	if l7 == 1 {
		h = u
		i = v
		j = d
		k = f
		l = e
		n = aA
		o = al
		p = c
		q = z
		r = Y
		s = 14
		goto a
	}
	bE = fL
	goto d6
d8:
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz - 16
	lA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lB = *(*int32)(unsafe.Add(a, uint32(bB)))
	lC = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	lD = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	lE = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	bC = lB
	dc = lC
	fG = lE
	fH = lD
	goto d9
eh:
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = 0
	lV = m.G2
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = lX + 4
	lY = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = dc
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = de
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = dd
	lZ = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l6 + 16
	fL = 0
	goto A
ea:
	lG = m.G2
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = lI - 4
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	fI = lL
	goto eb
ec:
	lN = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	lO = Fn4522(m)
	a = m.M
	b = m.StepsLeft
	dd = lN
	de = lO
	goto ed
ee:
	m.StepsLeft = b - 1
	lQ = Fn9412(m, dd, bC, dc, de)
	a = m.M
	b = m.StepsLeft
	lR = m.G1
	if lR == 1 {
		goto eh
	}
	fK = lQ
	goto ef
eg:
	fL = fK
	goto A
d7:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bE
	an = bE
	aE = al
	aF = Y
	goto o
ba:
	aB = fM
	goto bb
bc:
	df = 0
	mb = m.G1
	if mb == 2 {
		goto ei
	}
	bF = aB
	fO = df
ej:
	mi = m.G1
	if mi == 2 {
		goto ek
	}
	fP = df
el:
	mp = m.G1
	if mp == 0 {
		goto em
	}
	Z = fO
	fR = df
en:
	mq = m.G1
	if mq == 0 {
		goto eo
	}
ep:
	ms = m.G1
	fS = 0
	if base.B2i32(ms == fS)|base.B2i32(fP == fS) != 0 {
		goto eq
	}
	dg = Z
er:
	mv = m.G1
	if mv == 0 {
		goto es
	}
et:
	fT = dg
eu:
	mw = m.G1
	if mw == 0 {
		goto ev
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	mG = m.G1
	if mG == 1 {
		h = u
		i = v
		j = d
		k = f
		l = e
		n = aB
		o = al
		p = c
		q = z
		r = Y
		s = 15
		goto a
	}
	aC = fV
	goto bd
ei:
	mc = m.G2
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = me - 8
	mf = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(mf)))
	mg = *(*int32)(unsafe.Add(a, uint32(fN)))
	mh = *(*int32)(unsafe.Add(a, uint32(fN)+4))
	bF = mg
	fO = mh
	goto ej
ew:
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(my))) = 0
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB + 4
	mC = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = bF
	*(*int32)(unsafe.Add(a, uint32(fU)+4)) = Z
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF + 8
	fV = 0
	goto B
ek:
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml - 4
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	fP = mo
	goto el
em:
	fQ = *(*int32)(unsafe.Add(a, uint32(bF)))
	Z = fQ
	fR = base.B2i32(fQ == 0)
	goto en
eo:
	if fR != 0 {
		goto C
	}
	if Z&3 != 0 {
		goto C
	}
	mr = *(*int32)(unsafe.Add(a, uint32(Z)))
	if mr&31 == 5 {
		fT = Z
		goto eu
	}
C:
	goto ep
eq:
	m.StepsLeft = b - 1
	mt = Fn7561(m, Z, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	mu = m.G1
	if mu == 1 {
		goto ew
	}
	dg = mt
	goto er
es:
	*(*int32)(unsafe.Add(a, uint32(bF))) = dg
	goto et
ev:
	fV = fT
	goto B
be:
	m.StepsLeft = b - 1
	Fn9456(m, aC)
	a = m.M
	b = m.StepsLeft
	mI = m.G1
	if mI == 1 {
		h = u
		i = v
		j = d
		k = f
		l = e
		n = aB
		o = aC
		p = c
		q = z
		r = Y
		s = 16
		goto a
	}
	goto bf
bg:
	fW = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bG = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	fX = base.B2i32(v <= bG)
	if v <= bG {
		an = fW
		aE = bG
		aF = fX
		goto o
	}
	T = fW
	bH = bG
	dh = fX
	goto bh
bi:
	bI = 0
	mL = m.G1
	if mL == 2 {
		goto ex
	}
	E = T
	fY = bI
	fZ = bI
ey:
	mT = m.G1
	if mT == 2 {
		goto ez
	}
	f0 = bI
eA:
	m0 = m.G1
	if m0 == 0 {
		goto eB
	}
	bJ = fY
	dj = fZ
	f2 = bI
eC:
	m1 = m.G1
	if m1 == 0 {
		goto eD
	}
	dk = bJ
	bK = dj
eE:
	m2 = m.G1
	if bK != 0 {
		goto eF
	}
	f5 = 1
eG:
	dl = 0
	m3 = m.G1
	if base.B2i32(m3 == dl)|base.B2i32(f0 == dl) != 0 {
		goto eH
	}
	f6 = dl
eI:
	if f6 != 0 {
		goto eJ
	}
	dm = dk
eK:
	m6 = m.G1
	if m6 == 0 {
		goto eL
	}
	f7 = dm
	f8 = bK
eM:
	am = f7
	dn = f8
eN:
	na = m.G1
	if na == 0 {
		goto eO
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	no = m.G1
	if no == 1 {
		h = u
		i = v
		j = d
		k = f
		l = e
		n = T
		o = bH
		p = c
		q = z
		r = dh
		s = 17
		goto a
	}
	bL = aD
	goto bj
ex:
	mM = m.G2
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = mO - 12
	mP = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(mP)))
	mQ = *(*int32)(unsafe.Add(a, uint32(di)))
	mR = *(*int32)(unsafe.Add(a, uint32(di)+4))
	mS = *(*int32)(unsafe.Add(a, uint32(di)+8))
	E = mQ
	fY = mR
	fZ = mS
	goto ey
eP:
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ng))) = 0
	nh = m.G2
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = nj + 4
	nk = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = E
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(dp)+8)) = bK
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn + 12
	aD = 0
	goto d
ez:
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW - 4
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	f0 = mZ
	goto eA
eB:
	f1 = *(*int32)(unsafe.Add(a, uint32(E)))
	bJ = f1
	dj = -17
	f2 = base.B2i32(uint32(f1&532676608) < 12582912)
	goto eC
eD:
	if f2 != 0 {
		am = bJ
		dn = dj
		goto eN
	}
	f3 = 127
	f4 = int32(uint32(bJ)>>22) & f3
	dk = f4
	bK = base.B2i32(f4 != f3)
	goto eE
eF:
	f5 = m2
	goto eG
eH:
	f6 = f5
	goto eI
eJ:
	m.StepsLeft = b - 1
	m4 = Fn4504(m, E)
	a = m.M
	b = m.StepsLeft
	m5 = m.G1
	if m5 == 1 {
		goto eP
	}
	dm = m4
	goto eK
eL:
	m.StepsLeft = b - 1
	m7 = Fn4511(m, dm)
	a = m.M
	b = m.StepsLeft
	m8 = *(*int32)(unsafe.Add(a, uint32(m7+12)))
	m9 = *(*int32)(unsafe.Add(a, uint32(E)))
	f7 = m9
	f8 = -16 - m8
	goto eM
eO:
	if am&8192 == 0 {
		goto eQ
	}
	if am&1073745920 != 0 {
		goto eR
	}
	ne = *(*int32)(unsafe.Add(a, uint32(E+20)))
	aD = ne
	goto d
eQ:
	if E == 0 {
		goto j
	}
	if E&3 != 0 {
		goto j
	}
	if am&31 != 26 {
		goto j
	}
	if am&118810 == 53274 {
		goto j
	}
	if am&131072 != 0 {
		goto eS
	}
	f9 = 1610612736
eT:
	do = f9
eU:
	ga = 66584576
	if do&ga != ga {
		goto eV
	}
	m.StepsLeft = b - 1
	nc = Fn5537(m, E)
	a = m.M
	b = m.StepsLeft
	aD = nc + dn
	goto d
j:
	nb = *(*int32)(unsafe.Add(a, uint32(E+8)))
	do = nb
	goto eU
eS:
	f9 = 1879048193
	goto eT
eV:
	aD = dn + (int32(uint32(do)>>17)&508 + 12)
	goto d
eR:
	nd = *(*int32)(unsafe.Add(a, uint32(E+12)))
	aD = nd
	goto d
bk:
	bM = v - bH
	gb = *(*int32)(unsafe.Add(a, uint32(T+12)))
	gc = base.B2i32(uint32(bM) <= uint32(bL-gb))
	if uint32(bM) <= uint32(bL-gb) {
		an = T
		aE = bM
		aF = gc
		goto o
	}
	bN = bM
	dq = gc
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn9510(m, T, bN)
	a = m.M
	b = m.StepsLeft
	nr = m.G1
	if nr == 1 {
		h = u
		i = v
		j = d
		k = f
		l = e
		n = T
		o = bN
		p = c
		q = z
		r = dq
		s = 18
		goto a
	}
	goto bn
bo:
	nt = *(*int32)(unsafe.Add(a, uint32(c)+60))
	gd = nt
	goto bp
bq:
	bO = 0
	nv = m.G1
	if nv == 2 {
		goto eW
	}
	aa = an
	ge = bO
	gf = bO
	gg = bO
eX:
	nE = m.G1
	if nE == 2 {
		goto eY
	}
	bQ = bO
eZ:
	nL = m.G1
	if nL == 0 {
		goto e0
	}
	bR = ge
	aG = gf
	ds = gg
e1:
	nM = m.G1
	if nM == 0 {
		goto e2
	}
	dt = bR
	bS = ds
e3:
	nN = m.G1
	if bS != 0 {
		goto e4
	}
	gj = 1
e5:
	du = 0
	nO = m.G1
	if base.B2i32(nO == du)|base.B2i32(bQ == du) != 0 {
		goto e6
	}
	gk = du
e7:
	if gk != 0 {
		goto e8
	}
	dv = dt
e9:
	nR = m.G1
	if nR == 0 {
		goto fa
	}
	gm = dv
	gn = bS
fb:
	gp = gm
	bT = gn
fc:
	nU = m.G1
	if nU == 0 {
		goto fd
	}
	aH = gp
fe:
	nW = m.G1
	if base.B2i32(nW == 0)|base.B2i32(bQ == 1) != 0 {
		goto ff
	}
	dw = aG
fg:
	nZ = m.G1
	if nZ != 0 {
		goto fh
	}
	dx = dw - aH
fi:
	n0 = m.G1
	if base.B2i32(n0 == 0)|base.B2i32(bQ == 2) != 0 {
		goto fj
	}
q:
	ob = m.G1
	if ob == 1 {
		h = u
		i = v
		j = d
		k = f
		l = e
		n = an
		o = aE
		p = c
		q = z
		r = aF
		s = 19
		goto a
	}
	goto br
eW:
	nw = m.G2
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = ny - 16
	nz = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(nz)))
	nA = *(*int32)(unsafe.Add(a, uint32(bP)))
	nB = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	nC = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	nD = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	aa = nA
	ge = nD
	gf = nB
	gg = nC
	goto eX
r:
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = dB
	n4 = m.G2
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = n6 + 4
	n7 = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = aa
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = dy
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = dz
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = dA
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa + 16
	goto q
eY:
	nF = m.G2
	nG = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = nH - 4
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	bQ = nK
	goto eZ
e0:
	dr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if dr&8192 != 0 {
		goto q
	}
	bR = dr
	aG = base.B2i32(uint32(dr&532676608) < 12582912)
	ds = 1
	goto e1
e2:
	if aG != 0 {
		gp = bR
		bT = ds
		goto fc
	}
	gh = 127
	gi = int32(uint32(bR)>>22) & gh
	dt = gi
	bS = base.B2i32(gi != gh)
	goto e3
e4:
	gj = nN
	goto e5
e6:
	gk = gj
	goto e7
e8:
	m.StepsLeft = b - 1
	nP = Fn4504(m, aa)
	a = m.M
	b = m.StepsLeft
	nQ = m.G1
	if nQ == 1 {
		dy = dt
		dz = aG
		dA = bS
		dB = 0
		goto r
	}
	dv = nP
	goto e9
fa:
	m.StepsLeft = b - 1
	nS = Fn4511(m, dv)
	a = m.M
	b = m.StepsLeft
	gl = nS + 12
	nT = *(*int32)(unsafe.Add(a, uint32(gl)))
	gm = gl
	gn = nT
	goto fb
fd:
	nV = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	aH = nV
	goto fe
ff:
	m.StepsLeft = b - 1
	nX = Fn9407(m, aa)
	a = m.M
	b = m.StepsLeft
	gq = 1
	nY = m.G1
	if nY == gq {
		dy = aH
		dz = aG
		dA = bT
		dB = gq
		goto r
	}
	dw = nX
	goto fg
fh:
	dx = dw
	goto fi
fj:
	m.StepsLeft = b - 1
	Fn9402(m, aa, aH, dx, bT)
	a = m.M
	b = m.StepsLeft
	n1 = m.G1
	if n1 == 1 {
		dy = aH
		dz = dx
		dA = bT
		dB = 2
		goto r
	}
	goto q
bs:
	od = m.G0
	gr = 16
	dC = od - gr
	m.G0 = dC
	m.StepsLeft = b - 1
	gs = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dC)+12)) = gs
	oe = *(*int32)(unsafe.Add(a, uint32(gs+28)))
	of = *(*int32)(unsafe.Add(a, uint32(oe+8)))
	m.G0 = dC + gr
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = of
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = u
	og = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = og
	dD = *(*int32)(unsafe.Add(a, uint32(c)+60))
	gt = dD + 16
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(dD)+1)))
	gu = 0
	gv = base.B2i32(oh&32 == gu)
	if gv == gu {
		goto fk
	}
	gw = gt
fl:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gw
	bV = dD
	bW = c + 32
	P = gv
	goto bt
fk:
	oi = *(*int32)(unsafe.Add(a, uint32(gt)))
	gw = oi
	goto fl
bu:
	dE = 0
	ok = m.G1
	if ok == 2 {
		goto fm
	}
	A = bV
	dF = 3227
	dG = bW
	gx = dE
fn:
	ot = m.G1
	if ot == 2 {
		goto fo
	}
	aI = dE
fp:
	oA = m.G1
	if oA != 0 {
		goto fq
	}
	aJ = base.B2i32(A == 0)
fr:
	oB = m.G1
	oC = m.G1
	if oC != 0 {
		goto fs
	}
	if aJ != 0 {
		ap = A
		aK = aJ
		goto s
	}
	if A&3 != 0 {
		ap = A
		aK = aJ
		goto s
	}
	bY = *(*int32)(unsafe.Add(a, uint32(A)))
	if bY&2048 != 0 {
		ap = A
		aK = bY
		goto s
	}
	bZ = bY
	gy = base.B2i32(bY&16415 != 16389)
ft:
	if gy != 0 {
		goto fu
	}
	gz = 1
fv:
	if gz != 0 {
		goto fw
	}
	ao = bZ
fx:
	oH = m.G1
	if oH == 0 {
		goto fy
	}
fz:
	oI = m.G1
	if base.B2i32(oI == 0)|base.B2i32(aI == 1) != 0 {
		goto fA
	}
	dH = A
fB:
	oL = m.G1
	if oL == 0 {
		goto fC
	}
	ap = dH
	aK = ao
s:
	oM = m.G1
	if base.B2i32(oM == 0)|base.B2i32(aI == 2) != 0 {
		goto fD
	}
fE:
	oO = m.G1
	if oO == 0 {
		goto fF
	}
	gD = ap
	gE = aK
fG:
	oP = m.G1
	if oP == 0 {
		goto fH
	}
	dI = gD
fI:
	oR = m.G1
	if base.B2i32(oR == 0)|base.B2i32(aI == 3) != 0 {
		goto fJ
	}
fK:
	oT = m.G1
	if oT == 0 {
		goto fL
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	o3 = m.G1
	if o3 == 1 {
		h = u
		i = v
		j = d
		k = f
		l = e
		n = bV
		o = bW
		p = c
		q = z
		r = P
		s = 20
		goto a
	}
	aL = gF
	goto bv
fm:
	ol = m.G2
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = on - 16
	oo = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(oo)))
	op = *(*int32)(unsafe.Add(a, uint32(bX)))
	oq = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	or = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	os = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	A = op
	dF = oq
	dG = or
	gx = os
	goto fn
k:
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = b2
	oW = m.G2
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = oY + 4
	oZ = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b0
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = dF
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = dG
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = b1
	o0 = m.G2
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = o2 + 16
	gF = 0
	goto D
fo:
	ou = m.G2
	ov = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(ou))) = ow - 4
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	aI = oz
	goto fp
fq:
	aJ = gx
	goto fr
fs:
	bZ = aJ
	gy = dE
	goto ft
fu:
	gz = oB
	goto fv
fw:
	oD = m.G1
	gA = 0
	if base.B2i32(oD == gA)|base.B2i32(aI == gA) != 0 {
		goto fM
	}
fN:
	oF = m.G1
	if oF != 0 {
		goto fO
	}
	oG = *(*int32)(unsafe.Add(a, uint32(A)))
	gB = oG
fP:
	ao = gB
	goto fx
fM:
	m.StepsLeft = b - 1
	Fn9456(m, A)
	a = m.M
	b = m.StepsLeft
	oE = m.G1
	if oE == 1 {
		b0 = A
		b1 = bZ
		b2 = 0
		goto k
	}
	goto fN
fO:
	gB = bZ
	goto fP
fy:
	if ao&524288 != 0 {
		gD = A
		gE = ao
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ao | 524288
	goto fz
fA:
	m.StepsLeft = b - 1
	oJ = Fn5194(m, dF, dG, 3229, A)
	a = m.M
	b = m.StepsLeft
	gC = 1
	oK = m.G1
	if oK == gC {
		b0 = A
		b1 = ao
		b2 = gC
		goto k
	}
	dH = oJ
	goto fB
fC:
	gF = dH
	goto D
fD:
	m.StepsLeft = b - 1
	Fn5120(m, ap)
	a = m.M
	b = m.StepsLeft
	oN = m.G1
	if oN == 1 {
		b0 = ap
		b1 = aK
		b2 = 2
		goto k
	}
	goto fE
fF:
	base.Wasm_trap_unreachable()
	for {
	}
fH:
	oQ = *(*int32)(unsafe.Add(a, _consts[34]))
	dI = oQ
	goto fI
fJ:
	m.StepsLeft = b - 1
	Fn4979(m, dI, 25250188, 0)
	a = m.M
	b = m.StepsLeft
	oS = m.G1
	if oS == 1 {
		b0 = dI
		b1 = gE
		b2 = 3
		goto k
	}
	goto fK
fL:
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	gG = base.B2i32(0 <= aL)
	if 0 <= aL {
		hr = u
		hs = v
		ac = d
		aZ = f
		a0 = e
		L = aL
		a1 = gG
		a2 = g
		U = c
		a3 = z
		a4 = P
		goto cq
	}
	o5 = *(*int32)(unsafe.Add(a, _consts[21]))
	Q = o5
	b4 = gG
	goto bx
by:
	gH = o6
	goto bz
bA:
	o7 = m.G1
	if base.B2i32(o7 == 0)|base.B2i32(g == 21) != 0 {
		goto fQ
	}
	aR = b4
fR:
	pZ = m.G1
	if pZ == 0 {
		goto fS
	}
	b9 = aR
	goto bB
fQ:
	dJ = 0
	o8 = m.G1
	if o8 == 2 {
		goto fT
	}
	ab = u
	gI = dJ
	gJ = dJ
fU:
	pg = m.G1
	if pg == 2 {
		goto fV
	}
	aq = dJ
fW:
	pn = m.G1
	if pn == 0 {
		goto fX
	}
	b5 = gI
	b6 = gJ
fY:
	pr = m.G1
	gK = 0
	if base.B2i32(pr == gK)|base.B2i32(aq == gK) != 0 {
		goto fZ
	}
	K = b5
f0:
	pu = m.G1
	if pu != 0 {
		goto f1
	}
	ar = base.B2i32(K&-3 == 0)
f2:
	pv = m.G1
	if pv == 0 {
		goto f3
	}
	b7 = ab
f4:
	px = m.G1
	if base.B2i32(px == 0)|base.B2i32(aq == 1) != 0 {
		goto f5
	}
f6:
	pz = m.G1
	if pz == 0 {
		goto f7
	}
	dL = b7
f8:
	pA = m.G1
	if base.B2i32(pA == 0)|base.B2i32(aq == 2) != 0 {
		goto f9
	}
	gM = K
ga:
	dM = dL
	b8 = gM
gb:
	pD = m.G1
	if b8 != 0 {
		goto gc
	}
	gN = 1
gd:
	if gN == 0 {
		dN = dM
		aM = b8
		goto ge
	}
	gO = dM
	gP = b8
gf:
	pE = m.G1
	if pE == 0 {
		goto gg
	}
	dN = gO
	aM = gP
ge:
	pF = m.G1
	if pF == 0 {
		goto gh
	}
	dO = dN
gi:
	pH = m.G1
	if base.B2i32(pH == 0)|base.B2i32(aq == 3) != 0 {
		goto gj
	}
gk:
	pJ = m.G1
	if pJ == 0 {
		goto gl
	}
	dP = dO
gm:
	pL = m.G1
	if base.B2i32(pL == 0)|base.B2i32(aq == 4) != 0 {
		goto gn
	}
gp:
	pN = m.G1
	if pN == 0 {
		goto gq
	}
	dQ = aM
E:
	pO = m.G1
	if pO == 0 {
		goto gr
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	pY = m.G1
	if pY == 1 {
		h = u
		i = v
		j = d
		k = f
		l = e
		n = Q
		o = b4
		p = c
		q = z
		r = P
		s = 21
		goto a
	}
	aR = gR
	goto fR
fT:
	o9 = m.G2
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(o9))) = pb - 12
	pc = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(pc)))
	pd = *(*int32)(unsafe.Add(a, uint32(dK)))
	pe = *(*int32)(unsafe.Add(a, uint32(dK)+8))
	pf = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	ab = pd
	gI = pf
	gJ = pe
	goto fU
e:
	pP = m.G2
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(pQ))) = aQ
	pR = m.G2
	pS = m.G2
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	*(*int32)(unsafe.Add(a, uint32(pR))) = pT + 4
	pU = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = aN
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(dR)+8)) = aP
	pV = m.G2
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = pX + 12
	gR = 0
	goto F
fV:
	ph = m.G2
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = pj - 4
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	aq = pm
	goto fW
fX:
	m.StepsLeft = b - 1
	po = Fn5242(m)
	a = m.M
	b = m.StepsLeft
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	pq = *(*int32)(unsafe.Add(a, uint32(ab)))
	b5 = pp
	b6 = pq
	goto fY
fZ:
	m.StepsLeft = b - 1
	ps = Fn6205(m, b5, b6, 3, 2)
	a = m.M
	b = m.StepsLeft
	pt = m.G1
	if pt == 1 {
		aN = ab
		aO = b5
		aP = b6
		aQ = 0
		goto e
	}
	K = ps
	goto f0
f1:
	ar = b6
	goto f2
f3:
	if ar == 0 {
		goto gs
	}
	if K != 0 {
		gO = ab
		gP = K
		goto gf
	}
	pw = *(*int32)(unsafe.Add(a, _consts[35]))
	b7 = pw
	goto f4
gs:
	if K&1 == 0 {
		dL = ab
		goto f8
	}
	dM = ab
	b8 = K >> 1
	goto gb
f5:
	m.StepsLeft = b - 1
	Fn4979(m, b7, 25376027, 0)
	a = m.M
	b = m.StepsLeft
	gL = 1
	py = m.G1
	if py == gL {
		aN = b7
		aO = K
		aP = ar
		aQ = gL
		goto e
	}
	goto f6
f7:
	base.Wasm_trap_unreachable()
	for {
	}
f9:
	m.StepsLeft = b - 1
	pB = Fn7346(m, K)
	a = m.M
	b = m.StepsLeft
	pC = m.G1
	if pC == 1 {
		aN = dL
		aO = K
		aP = ar
		aQ = 2
		goto e
	}
	gM = pB
	goto ga
gc:
	gN = pD
	goto gd
gg:
	dQ = 0
	goto E
gh:
	gQ = *(*int32)(unsafe.Add(a, uint32(dN+8)))
	pG = base.B2i32(0 <= gQ)
	if 0 <= gQ {
		dQ = aM
		goto E
	}
	dO = pG
	goto gi
gj:
	m.StepsLeft = b - 1
	Fn10084(m)
	a = m.M
	b = m.StepsLeft
	pI = m.G1
	if pI == 1 {
		aN = dO
		aO = aM
		aP = ar
		aQ = 3
		goto e
	}
	goto gk
gl:
	pK = *(*int32)(unsafe.Add(a, _consts[36]))
	dP = pK
	goto gm
gn:
	m.StepsLeft = b - 1
	Fn4979(m, dP, 27749648, 0)
	a = m.M
	b = m.StepsLeft
	pM = m.G1
	if pM == 1 {
		aN = dP
		aO = aM
		aP = ar
		aQ = 4
		goto e
	}
	goto gp
gq:
	base.Wasm_trap_unreachable()
	for {
	}
gr:
	gR = dQ
	goto F
fS:
	if aR != 0 {
		fD = Q
		bw = aR
		bx = P
		goto aT
	}
	cq = u
	cr = v
	aX = Q
	cs = aR
	ct = z
	cu = P
	goto u
bC:
	gS = base.B2i32(Q != 6)
	if Q != 6 {
		cq = u
		cr = gS
		aX = Q
		cs = b9
		ct = z
		cu = P
		goto u
	}
	gT = 0
	gU = base.B2i32(f == gT)
	if gU != gT {
		dS = gU
		dT = gS
		goto bD
	}
	p1 = *(*int32)(unsafe.Add(a, _consts[37]))
	eA = c
	eB = p1
	goto v
bE:
	m.StepsLeft = b - 1
	Fn6303(m, 0, 6, 25243564)
	a = m.M
	b = m.StepsLeft
	p3 = m.G1
	if p3 == 1 {
		h = dS
		i = dT
		j = d
		k = f
		l = e
		n = Q
		o = b9
		p = c
		q = z
		r = P
		s = 22
		goto a
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	*(*int32)(unsafe.Add(a, uint32(c))) = ca
	p6 = *(*int32)(unsafe.Add(a, _consts[16]))
	cb = p6
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn4979(m, cb, 25235268, c)
	a = m.M
	b = m.StepsLeft
	p8 = m.G1
	if p8 == 1 {
		h = cb
		i = ca
		j = d
		k = f
		l = e
		n = dU
		o = dV
		p = c
		q = dW
		r = dX
		s = 23
		goto a
	}
	goto bL
bM:
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	m.StepsLeft = b - 1
	Fn5120(m, as)
	a = m.M
	b = m.StepsLeft
	qb = m.G1
	if qb == 1 {
		h = as
		i = aS
		j = d
		k = f
		l = e
		n = aT
		o = aU
		p = c
		q = aV
		r = aW
		s = 24
		goto a
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	qe = *(*int32)(unsafe.Add(a, _consts[36]))
	cc = qe
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn4979(m, cc, 25238017, 0)
	a = m.M
	b = m.StepsLeft
	qg = m.G1
	if qg == 1 {
		h = cc
		i = dY
		j = d
		k = f
		l = e
		n = dZ
		o = d0
		p = c
		q = d1
		r = d2
		s = 25
		goto a
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	d4 = 0
	qj = m.G1
	if qj == 2 {
		goto gt
	}
	gY = d4
	gZ = d4
gu:
	qq = m.G1
	if qq == 2 {
		goto gv
	}
	g0 = d4
gw:
	qx = m.G1
	if qx == 0 {
		goto gx
	}
	d6 = gY
	d7 = gZ
gy:
	qz = m.G1
	g2 = 0
	if base.B2i32(qz == g2)|base.B2i32(g0 == g2) != 0 {
		goto gz
	}
gA:
	qB = m.G1
	if qB == 0 {
		goto gB
	}
G:
	qL = m.G1
	if qL == 1 {
		h = d3
		i = cd
		j = d
		k = f
		l = e
		n = ce
		o = cf
		p = c
		q = cg
		r = ch
		s = 26
		goto a
	}
	goto bY
gt:
	qk = m.G2
	ql = m.G2
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	*(*int32)(unsafe.Add(a, uint32(qk))) = qm - 8
	qn = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(qn)))
	qo = *(*int32)(unsafe.Add(a, uint32(gX)))
	qp = *(*int32)(unsafe.Add(a, uint32(gX)+4))
	gY = qp
	gZ = qo
	goto gu
gC:
	qC = m.G2
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	*(*int32)(unsafe.Add(a, uint32(qD))) = 0
	qE = m.G2
	qF = m.G2
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	*(*int32)(unsafe.Add(a, uint32(qE))) = qG + 4
	qH = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = d7
	*(*int32)(unsafe.Add(a, uint32(g3)+4)) = d6
	qI = m.G2
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	*(*int32)(unsafe.Add(a, uint32(qI))) = qK + 8
	goto G
gv:
	qr = m.G2
	qs = m.G2
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	*(*int32)(unsafe.Add(a, uint32(qr))) = qt - 4
	qu = m.G2
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	g0 = qw
	goto gw
gx:
	qy = m.G0
	d5 = qy - 16
	m.G0 = d5
	m.StepsLeft = b - 1
	g1 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d5)+12)) = g1
	d6 = g1
	d7 = d5
	goto gy
gz:
	m.StepsLeft = b - 1
	Fn10083(m, d6)
	a = m.M
	b = m.StepsLeft
	qA = m.G1
	if qA == 1 {
		goto gC
	}
	goto gA
gB:
	m.G0 = d7 + 16
	goto G
bZ:
	qN = *(*int32)(unsafe.Add(a, _consts[36]))
	ci = qN
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn4979(m, ci, 27749648, 0)
	a = m.M
	b = m.StepsLeft
	qP = m.G1
	if qP == 1 {
		h = ci
		i = cd
		j = d
		k = f
		l = e
		n = ce
		o = cf
		p = c
		q = cg
		r = ch
		s = 27
		goto a
	}
	goto b2
b3:
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	qS = *(*int32)(unsafe.Add(a, _consts[36]))
	cj = qS
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn4979(m, cj, 25313096, 0)
	a = m.M
	b = m.StepsLeft
	qU = m.G1
	if qU == 1 {
		h = cj
		i = d8
		j = d
		k = f
		l = e
		n = d9
		o = ea
		p = c
		q = eb
		r = ec
		s = 28
		goto a
	}
	goto b8
b9:
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	ee = 0
	qX = m.G1
	if qX == 2 {
		goto gD
	}
	g6 = ee
	g7 = ee
gE:
	q4 = m.G1
	if q4 == 2 {
		goto gF
	}
	g8 = ee
gG:
	rb = m.G1
	if rb == 0 {
		goto gH
	}
	eg = g6
	eh = g7
gI:
	rd = m.G1
	ha = 0
	if base.B2i32(rd == ha)|base.B2i32(g8 == ha) != 0 {
		goto gJ
	}
gK:
	rf = m.G1
	if rf == 0 {
		goto gL
	}
H:
	rp = m.G1
	if rp == 1 {
		h = ed
		i = ck
		j = d
		k = f
		l = e
		n = cl
		o = cm
		p = c
		q = cn
		r = co
		s = 29
		goto a
	}
	goto cc
gD:
	qY = m.G2
	qZ = m.G2
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)))
	*(*int32)(unsafe.Add(a, uint32(qY))) = q0 - 8
	q1 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(q1)))
	q2 = *(*int32)(unsafe.Add(a, uint32(g5)))
	q3 = *(*int32)(unsafe.Add(a, uint32(g5)+4))
	g6 = q3
	g7 = q2
	goto gE
gM:
	rg = m.G2
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	*(*int32)(unsafe.Add(a, uint32(rh))) = 0
	ri = m.G2
	rj = m.G2
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	*(*int32)(unsafe.Add(a, uint32(ri))) = rk + 4
	rl = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(rl)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = eh
	*(*int32)(unsafe.Add(a, uint32(hb)+4)) = eg
	rm = m.G2
	rn = m.G2
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(rm))) = ro + 8
	goto H
gF:
	q5 = m.G2
	q6 = m.G2
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, uint32(q5))) = q7 - 4
	q8 = m.G2
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	g8 = ra
	goto gG
gH:
	rc = m.G0
	ef = rc - 16
	m.G0 = ef
	m.StepsLeft = b - 1
	g9 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ef)+12)) = g9
	eg = g9
	eh = ef
	goto gI
gJ:
	m.StepsLeft = b - 1
	Fn10083(m, eg)
	a = m.M
	b = m.StepsLeft
	re = m.G1
	if re == 1 {
		goto gM
	}
	goto gK
gL:
	m.G0 = eh + 16
	goto H
cd:
	rr = *(*int32)(unsafe.Add(a, _consts[36]))
	cp = rr
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn4979(m, cp, 27749648, 0)
	a = m.M
	b = m.StepsLeft
	rt = m.G1
	if rt == 1 {
		h = cp
		i = ck
		j = d
		k = f
		l = e
		n = cl
		o = cm
		p = c
		q = cn
		r = co
		s = 30
		goto a
	}
	goto cg
ch:
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	rw = *(*int32)(unsafe.Add(a, uint32(cq+24)))
	cv = rw
	goto cj
ck:
	ry = m.G1
	if ry == 2 {
		goto gN
	}
	cw = 25241689
	ej = aX
	ek = cv
gO:
	rG = m.G1
	if rG == 2 {
		goto gP
	}
	el = 0
gQ:
	rN = m.G1
	hc = 0
	if base.B2i32(rN == hc)|base.B2i32(el == hc) != 0 {
		goto gR
	}
	em = cw
gS:
	rQ = m.G1
	if base.B2i32(rQ == 0)|base.B2i32(el == 1) != 0 {
		goto gT
	}
gU:
	rS = m.G1
	if rS == 0 {
		goto gV
	}
gW:
	r2 = m.G1
	if r2 == 1 {
		h = cv
		i = cr
		j = d
		k = f
		l = e
		n = aX
		o = cs
		p = c
		q = ct
		r = cu
		s = 31
		goto a
	}
	goto cl
gN:
	rz = m.G2
	rA = m.G2
	rB = *(*int32)(unsafe.Add(a, uint32(rA)))
	*(*int32)(unsafe.Add(a, uint32(rz))) = rB - 12
	rC = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(rC)))
	rD = *(*int32)(unsafe.Add(a, uint32(ei)))
	rE = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	rF = *(*int32)(unsafe.Add(a, uint32(ei)+8))
	cw = rD
	ej = rE
	ek = rF
	goto gO
I:
	rT = m.G2
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = hf
	rV = m.G2
	rW = m.G2
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	*(*int32)(unsafe.Add(a, uint32(rV))) = rX + 4
	rY = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(rY)))
	*(*int32)(unsafe.Add(a, uint32(en))) = he
	*(*int32)(unsafe.Add(a, uint32(en)+4)) = ej
	*(*int32)(unsafe.Add(a, uint32(en)+8)) = ek
	rZ = m.G2
	r0 = m.G2
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)))
	*(*int32)(unsafe.Add(a, uint32(rZ))) = r1 + 12
	goto gW
gP:
	rH = m.G2
	rI = m.G2
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(rH))) = rJ - 4
	rK = m.G2
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	el = rM
	goto gQ
gR:
	m.StepsLeft = b - 1
	rO = Fn5113(m, cw, ej, ek)
	a = m.M
	b = m.StepsLeft
	rP = m.G1
	if rP == 1 {
		he = cw
		hf = 0
		goto I
	}
	em = rO
	goto gS
gT:
	m.StepsLeft = b - 1
	Fn5150(m, em)
	a = m.M
	b = m.StepsLeft
	hd = 1
	rR = m.G1
	if rR == hd {
		he = em
		hf = hd
		goto I
	}
	goto gU
gV:
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	base.Wasm_trap_unreachable()
	for {
	}
co:
	cz = aY + 52
	if uint32(cy) < uint32(cx) {
		goto gX
	}
	at = cx
gY:
	if at != 0 {
		goto gZ
	}
g0:
	r7 = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = at + r7
	ep = aY + 56
	r8 = *(*int32)(unsafe.Add(a, uint32(ep)))
	hm = r8 - at
	*(*int32)(unsafe.Add(a, uint32(ep))) = hm
	hn = hm
	ho = ep
	hp = cz
	hq = at
	goto cp
gX:
	at = cy
	goto gY
gZ:
	r5 = *(*int32)(unsafe.Add(a, uint32(aY+48)))
	r6 = *(*int32)(unsafe.Add(a, uint32(cz)))
	base.MemoryCopy(m, eo, r5+r6, at)
	goto g0
cr:
	ht = *(*int32)(unsafe.Add(a, uint32(U)+60))
	sa = *(*int32)(unsafe.Add(a, uint32(ht+12)))
	a5 = base.B2i32(L == sa)
	N = ht
	goto cs
ct:
	hu = sb
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn9456(m, N)
	a = m.M
	b = m.StepsLeft
	sd = m.G1
	if sd == 1 {
		h = a5
		i = N
		j = ac
		k = aZ
		l = a0
		n = L
		o = a1
		p = U
		q = a3
		r = a4
		s = 32
		goto a
	}
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn9453(m, N, L)
	a = m.M
	b = m.StepsLeft
	sf = m.G1
	if sf == 1 {
		h = a5
		i = N
		j = ac
		k = aZ
		l = a0
		n = L
		o = a1
		p = U
		q = a3
		r = a4
		s = 33
		goto a
	}
	goto cy
cz:
	sh = base.B2i32(ac != 2)
	if ac != 2 {
		goto g
	}
	eq = sh
	goto cA
cB:
	cA = 0
	sj = m.G1
	if sj == 2 {
		goto g1
	}
	F = N
	hv = cA
	hw = cA
g2:
	sr = m.G1
	if sr == 2 {
		goto g3
	}
	hx = cA
g4:
	sy = m.G1
	if sy == 0 {
		goto g5
	}
	cB = hv
	es = hw
	hz = cA
g6:
	sz = m.G1
	if sz == 0 {
		goto g7
	}
	et = cB
	cC = es
g8:
	sA = m.G1
	if cC != 0 {
		goto g9
	}
	hC = 1
ha:
	eu = 0
	sB = m.G1
	if base.B2i32(sB == eu)|base.B2i32(hx == eu) != 0 {
		goto hb
	}
	hD = eu
hc:
	if hD != 0 {
		goto hd
	}
	ev = et
he:
	sE = m.G1
	if sE == 0 {
		goto hf
	}
	hE = ev
	hF = cC
hg:
	au = hE
	ew = hF
hh:
	sI = m.G1
	if sI == 0 {
		goto hi
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	sW = m.G1
	if sW == 1 {
		h = eq
		i = N
		j = ac
		k = aZ
		l = a0
		n = L
		o = a1
		p = U
		q = a3
		r = a4
		s = 34
		goto a
	}
	ez = a6
	goto cC
g1:
	sk = m.G2
	sl = m.G2
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	*(*int32)(unsafe.Add(a, uint32(sk))) = sm - 12
	sn = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(sn)))
	so = *(*int32)(unsafe.Add(a, uint32(er)))
	sp = *(*int32)(unsafe.Add(a, uint32(er)+4))
	sq = *(*int32)(unsafe.Add(a, uint32(er)+8))
	F = so
	hv = sp
	hw = sq
	goto g2
hj:
	sN = m.G2
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	*(*int32)(unsafe.Add(a, uint32(sO))) = 0
	sP = m.G2
	sQ = m.G2
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)))
	*(*int32)(unsafe.Add(a, uint32(sP))) = sR + 4
	sS = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(sS)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = F
	*(*int32)(unsafe.Add(a, uint32(ey)+4)) = et
	*(*int32)(unsafe.Add(a, uint32(ey)+8)) = cC
	sT = m.G2
	sU = m.G2
	sV = *(*int32)(unsafe.Add(a, uint32(sU)))
	*(*int32)(unsafe.Add(a, uint32(sT))) = sV + 12
	a6 = 0
	goto f
g3:
	ss = m.G2
	st = m.G2
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	*(*int32)(unsafe.Add(a, uint32(ss))) = su - 4
	sv = m.G2
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	hx = sx
	goto g4
g5:
	hy = *(*int32)(unsafe.Add(a, uint32(F)))
	cB = hy
	es = -17
	hz = base.B2i32(uint32(hy&532676608) < 12582912)
	goto g6
g7:
	if hz != 0 {
		au = cB
		ew = es
		goto hh
	}
	hA = 127
	hB = int32(uint32(cB)>>22) & hA
	et = hB
	cC = base.B2i32(hB != hA)
	goto g8
g9:
	hC = sA
	goto ha
hb:
	hD = hC
	goto hc
hd:
	m.StepsLeft = b - 1
	sC = Fn4504(m, F)
	a = m.M
	b = m.StepsLeft
	sD = m.G1
	if sD == 1 {
		goto hj
	}
	ev = sC
	goto he
hf:
	m.StepsLeft = b - 1
	sF = Fn4511(m, ev)
	a = m.M
	b = m.StepsLeft
	sG = *(*int32)(unsafe.Add(a, uint32(sF+12)))
	sH = *(*int32)(unsafe.Add(a, uint32(F)))
	hE = sH
	hF = -16 - sG
	goto hg
hi:
	if au&8192 == 0 {
		goto hk
	}
	if au&1073745920 != 0 {
		goto hl
	}
	sM = *(*int32)(unsafe.Add(a, uint32(F+20)))
	a6 = sM
	goto f
hk:
	if F == 0 {
		goto l
	}
	if F&3 != 0 {
		goto l
	}
	if au&31 != 26 {
		goto l
	}
	if au&118810 == 53274 {
		goto l
	}
	if au&131072 != 0 {
		goto hm
	}
	hG = 1610612736
hn:
	ex = hG
ho:
	hH = 66584576
	if ex&hH != hH {
		goto hp
	}
	m.StepsLeft = b - 1
	sK = Fn5537(m, F)
	a = m.M
	b = m.StepsLeft
	a6 = sK + ew
	goto f
l:
	sJ = *(*int32)(unsafe.Add(a, uint32(F+8)))
	ex = sJ
	goto ho
hm:
	hG = 1879048193
	goto hn
hp:
	a6 = ew + (int32(uint32(ex)>>17)&508 + 12)
	goto f
hl:
	sL = *(*int32)(unsafe.Add(a, uint32(F+12)))
	a6 = sL
	goto f
cD:
	m.StepsLeft = b - 1
	sZ = Fn9415(m, N, L)
	a = m.M
	b = m.StepsLeft
	s0 = m.G1
	if s0 == 1 {
		h = ez
		i = N
		j = ac
		k = aZ
		l = a0
		n = L
		o = a1
		p = U
		q = a3
		r = a4
		s = 35
		goto a
	}
	goto g
cE:
	hJ = N
	goto cH
cF:
	hI = s2
	goto cG
cI:
	m.G0 = eA - -64
	m.StepsLeft = b
	return eB
}
func Fn6824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cn, co, cp, cq, cr, w, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, h, y, d, aK, bk, aL, bl, aM, bm, bn, bo, cD, cE, cF int32
	var cG, cH, cI, cJ, i, cK, cL, bp, bq, cM, cN, cO, aN, W, B, X int32
	var aO, v, cP, br, cQ, cR, f, cS, aP, cT, bs, bt, bu, bv, aQ, cU int32
	var cV, cW, cX, aR, Y, Z, A, aS, aT, cY, cZ, bw, c0, g, c1, c2 int32
	var bx, by, bz, aU, c3, bA, aa, aV, aW, c4, c5, bB, bC, c6, bD, c7 int32
	var bE, bF, aX, ab, c8, bG, c9, da, C, db, aY, aZ, bH, a0, ac, dc int32
	var ad, dd, de, df, ae, dg, dh, bI, a1, bJ, bK, bL, di, dj, bM, dk int32
	var af, e, ag, dl, bN, dm, dn, E, do, a2, bO, dp, dq, c, ah, ai int32
	var u, dr, bP, bQ, ds, dt, F, du, bR, dv, dw, aj, ak, al, dx, bS int32
	var dy, dz, G, dA, a3, dB, dC, am, an, a4, dD, bT, dE, dF, H, dG int32
	var bU, dH, dI, ao, ap, aq, dJ, bV, dK, dL, I, dM, a5, bW, dN, dO int32
	var dP, ar, as, a6, dQ, bX, dR, dS, J, dT, bY, dU, dV, at, au, av int32
	var dW, bZ, dX, dY, K, dZ, a7, d0, d1, aw, ax, a8, d2, b0, d3, d4 int32
	var L, d5, b1, d6, d7, d8, ay, az, aA, d9, b2, ea, eb, N, ec, a9 int32
	var ed, ee, aB, aC, ba, ef, b3, eg, eh, O, ei, b4, ej, ek, el, P int32
	var Q, R, em, b5, en, eo, ep, bb, eq, aD, er, b6, es, et, S, eu int32
	var bc, ev, ew, aE, aF, bd, ex, b7, ey, ez, T, eA, b8, eB, b9, aG int32
	var aH, be, eC, ca, eD, eE, U, eF, bf, cb, eG, eH, eI, aI, aJ, bg int32
	var eJ, cc, eK, eL, D, eM, cd, bh, ce, eN, eO, bi, bj, cf, eP, cg int32
	var eQ, eR, V, eS, ch, ci, cj, ck, eT, j, k, l, n, o, p, q int32
	var r, s, t, eU, eV, eW, eX, eY, eZ, x, e0, e1, e2 int32
	var cl, cm int64
	z = 0
	cn = m.G1
	if cn == 2 {
		goto b
	}
	h = l0
	y = l1
	d = l2
	aK = z
	bk = z
	aL = z
	bl = z
	aM = z
	bm = z
	bn = z
	bo = z
c:
	cD = m.G1
	if cD == 2 {
		goto d
	}
	i = z
e:
	cK = m.G1
	if cK == 0 {
		goto f
	}
	W = bk
	B = bl
	X = bm
	aO = bn
	v = bo
g:
	cP = m.G1
	br = 0
	if base.B2i32(cP == br)|base.B2i32(i == br) != 0 {
		goto h
	}
	f = aO
i:
	cS = m.G1
	if cS == 0 {
		goto j
	}
	Y = aK
	Z = W
	A = aL
	aS = aM
	aT = X
k:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(i == 1) != 0 {
		goto l
	}
	g = aT
m:
	c1 = m.G1
	if c1 == 0 {
		goto n
	}
	aa = Y
	aV = Z
	aW = aS
o:
	c4 = m.G1
	if c4 == 0 {
		goto p
	}
	aX = aV
	ab = B
q:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(i == 2) != 0 {
		goto r
	}
	C = ab
s:
	db = m.G1
	if db == 0 {
		goto t
	}
	a0 = aX
	ac = C
u:
	dc = m.G1
	if dc != 0 {
		goto v
	}
	ad = 0
w:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(i == 3) != 0 {
		goto x
	}
	ae = a0
y:
	dg = m.G1
	if dg == 0 {
		goto z
	}
	bI = ae
A:
	a1 = aa
	bJ = bI
	bK = ac
	bL = ad
B:
	di = m.G1
	if di == 0 {
		goto C
	}
	af = bJ
	e = bK
	ag = bL
D:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(i == 4) != 0 {
		goto E
	}
	E = a1
F:
	do = m.G1
	if do == 0 {
		goto G
	}
	c = y
	ah = E
	ai = af
	u = ag
H:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(i == 5) != 0 {
		goto I
	}
	F = ah
J:
	du = m.G1
	if du == 0 {
		goto K
	}
	aj = F
	ak = ai
	al = A
L:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(i == 6) != 0 {
		goto M
	}
	G = aj
N:
	dA = m.G1
	if dA == 0 {
		goto O
	}
	am = G
	an = ak
	a4 = al
P:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(i == 7) != 0 {
		goto Q
	}
	H = am
R:
	dG = m.G1
	if dG == 0 {
		goto S
	}
	ao = H
	ap = an
	aq = a4
T:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(i == 8) != 0 {
		goto U
	}
	I = ao
V:
	dM = m.G1
	if dM == 0 {
		goto W
	}
	ar = I
	as = ap
	a6 = aq
X:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(i == 9) != 0 {
		goto Y
	}
	J = ar
Z:
	dT = m.G1
	if dT == 0 {
		goto aa
	}
	at = J
	au = as
	av = a6
ab:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(i == 10) != 0 {
		goto ac
	}
	K = at
ad:
	dZ = m.G1
	if dZ == 0 {
		goto ae
	}
	aw = K
	ax = au
	a8 = av
af:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(i == 11) != 0 {
		goto ag
	}
	L = aw
ah:
	d5 = m.G1
	if d5 == 0 {
		goto ai
	}
	ay = L
	az = ax
	aA = a8
aj:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(i == 12) != 0 {
		goto ak
	}
	N = ay
al:
	ec = m.G1
	if ec == 0 {
		goto am
	}
	aB = N
	aC = az
	ba = aA
an:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(i == 13) != 0 {
		goto ao
	}
	O = aB
ap:
	ei = m.G1
	if ei == 0 {
		goto aq
	}
	P = O
	Q = aC
	R = ba
ar:
	em = m.G1
	if P != 0 {
		goto as
	}
	b5 = 1
at:
	if b5 != 0 {
		goto au
	}
	aD = P
av:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(i == 15) != 0 {
		goto aw
	}
	S = aD
ax:
	eu = m.G1
	if eu == 0 {
		goto ay
	}
	aE = S
	aF = Q
	bd = R
az:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(i == 16) != 0 {
		goto aA
	}
	T = aE
aB:
	eA = m.G1
	if eA == 0 {
		goto aC
	}
	aG = T
	aH = aF
	be = bd
aD:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(i == 17) != 0 {
		goto aE
	}
	U = aG
aF:
	eF = m.G1
	if eF == 0 {
		goto aG
	}
	aI = U
	aJ = aH
	bg = be
aH:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(i == 18) != 0 {
		goto aI
	}
	D = aI
aJ:
	eM = m.G1
	if eM == 0 {
		goto aK
	}
	bi = d
	bj = aJ
	cf = bg
aL:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(i == 19) != 0 {
		goto aM
	}
	V = h
aN:
	eS = m.G1
	if eS == 0 {
		goto aO
	}
aP:
	ck = u
aQ:
	eT = m.G1
	if eT == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 44
	cr = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(w)))
	ct = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(w)+24))
	cy = *(*int32)(unsafe.Add(a, uint32(w)+28))
	cz = *(*int32)(unsafe.Add(a, uint32(w)+32))
	cA = *(*int32)(unsafe.Add(a, uint32(w)+36))
	cB = *(*int32)(unsafe.Add(a, uint32(w)+40))
	cC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h = cs
	y = cC
	d = ct
	aK = cu
	bk = cv
	aL = cw
	bl = cx
	aM = cy
	bm = cz
	bn = cA
	bo = cB
	goto c
a:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = t
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = v
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 44
	m.StepsLeft = b
	return 0
d:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	i = cJ
	goto e
f:
	cL = m.G0
	bp = cL - 80
	m.G0 = bp
	bq = 0
	cM = *(*int32)(unsafe.Add(a, uint32(d+24)))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if cN&16 != 0 {
		goto aS
	}
	aN = bq
aT:
	W = aN + 44
	B = cM
	X = bq
	aO = aN
	v = bp
	goto g
aS:
	cO = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aN = cO
	goto aT
h:
	m.StepsLeft = b - 1
	cQ = Fn6676(m, W, 36)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		j = y
		k = d
		l = aK
		n = W
		o = aL
		p = B
		q = aM
		r = X
		s = aO
		t = 0
		goto a
	}
	f = cQ
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f))) = 1
	aP = h + 8
	cT = *(*int32)(unsafe.Add(a, uint32(aP)))
	bs = cT + 68
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = bt + 1
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu
	cl = 4294967295
	*(*int64)(unsafe.Add(a, uint32(f+24))) = cl
	bv = 16
	*(*int64)(unsafe.Add(a, uint32(f+bv))) = cl
	*(*int32)(unsafe.Add(a, uint32(f+12))) = bt
	aQ = f + 32
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	cV = cU & 192
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(cV)
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if cW&bv != 0 {
		goto aU
	}
	aR = X
aV:
	Y = aP
	Z = aR + 44
	A = bu
	aS = aQ
	aT = aR
	goto k
aU:
	cX = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = cX
	goto aV
l:
	m.StepsLeft = b - 1
	cZ = Fn6676(m, Z, 36)
	a = m.M
	b = m.StepsLeft
	bw = 1
	c0 = m.G1
	if c0 == bw {
		j = y
		k = d
		l = Y
		n = Z
		o = A
		p = B
		q = aS
		r = aT
		s = f
		t = bw
		goto a
	}
	g = cZ
	goto m
n:
	*(*int64)(unsafe.Add(a, uint32(g))) = 1
	c2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	bx = c2 + 68
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = by + 1
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz
	cm = 4294967295
	*(*int64)(unsafe.Add(a, uint32(g+24))) = cm
	*(*int64)(unsafe.Add(a, uint32(g+16))) = cm
	*(*int32)(unsafe.Add(a, uint32(g+12))) = by
	aU = g + 32
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	bA = c3 & 192
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(bA)
	aa = aU
	aV = bA
	aW = bz
	goto o
p:
	if B != 0 {
		a0 = aV
		ac = B
		goto u
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	bB = c5 - -64
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if bC != 0 {
		goto aW
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	bD = c6 + 36
	c7 = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = bD
	bF = c7
aX:
	aX = bE
	ab = bF
	goto q
aW:
	bE = bB
	bF = bC
	goto aX
r:
	bG = 0
	m.StepsLeft = b - 1
	c9 = Fn6672(m, h, ab, -1, 14, bG, bG)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		j = y
		k = d
		l = aa
		n = aX
		o = A
		p = ab
		q = aW
		r = g
		s = f
		t = 2
		goto a
	}
	C = c9
	goto s
t:
	aY = y + 12
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(C+8))) = aZ
	*(*int32)(unsafe.Add(a, uint32(aY))) = C
	bH = aZ + 4
	*(*int32)(unsafe.Add(a, uint32(bH))) = C
	a1 = aY
	bJ = bH
	bK = C
	bL = aZ
	goto B
v:
	ad = aW
	goto w
x:
	m.StepsLeft = b - 1
	de = Fn6682(m, h, y, ac, 0)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		j = y
		k = d
		l = aa
		n = a0
		o = A
		p = ac
		q = ad
		r = g
		s = f
		t = 3
		goto a
	}
	ae = de
	goto y
z:
	dh = base.B2i32(ae == 0)
	if ae == 0 {
		ck = ad
		goto aQ
	}
	bI = dh
	goto A
C:
	dj = *(*int32)(unsafe.Add(a, uint32(d)))
	bM = d + 20
	dk = *(*int32)(unsafe.Add(a, uint32(bM)))
	af = dk
	e = bM
	ag = dj >> 15
	goto D
E:
	bN = 0
	m.StepsLeft = b - 1
	dm = Fn6672(m, h, ag, af, 18, bN, bN)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		j = y
		k = d
		l = a1
		n = af
		o = A
		p = e
		q = ag
		r = g
		s = f
		t = 4
		goto a
	}
	E = dm
	goto F
G:
	a2 = y + 12
	bO = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(E+8))) = bO
	*(*int32)(unsafe.Add(a, uint32(a2))) = E
	*(*int32)(unsafe.Add(a, uint32(bO+4))) = E
	dp = *(*int32)(unsafe.Add(a, uint32(e)))
	dq = *(*int32)(unsafe.Add(a, uint32(d)))
	c = a2
	ah = dq >> 15
	ai = dp
	u = 1
	goto H
I:
	bP = 1
	bQ = 0
	m.StepsLeft = b - 1
	ds = Fn6739(m, h, ah, ai, 3089, bP, bQ, 9, bQ)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == bP {
		j = c
		k = d
		l = ah
		n = ai
		o = A
		p = e
		q = u
		r = g
		s = f
		t = 5
		goto a
	}
	F = ds
	goto J
K:
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(F+8))) = bR
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	*(*int32)(unsafe.Add(a, uint32(bR+4))) = F
	dv = *(*int32)(unsafe.Add(a, uint32(e)))
	dw = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = 3
	aj = dv
	ak = v - -64
	al = dw >> 15
	goto L
M:
	bS = 1
	m.StepsLeft = b - 1
	dy = Fn6675(m, h, al, aj, 7, bS, ak)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == bS {
		j = c
		k = d
		l = aj
		n = ak
		o = al
		p = e
		q = u
		r = g
		s = f
		t = 6
		goto a
	}
	G = dy
	goto N
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(G+8))) = a3
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	*(*int32)(unsafe.Add(a, uint32(a3+4))) = G
	dB = *(*int32)(unsafe.Add(a, uint32(e)))
	dC = *(*int32)(unsafe.Add(a, uint32(d)))
	am = dC >> 15
	an = dB
	a4 = a3
	goto P
Q:
	bT = 0
	m.StepsLeft = b - 1
	dE = Fn6739(m, h, am, an, 140, 3, bT, 9, bT)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		j = c
		k = d
		l = am
		n = an
		o = a4
		p = e
		q = u
		r = g
		s = f
		t = 7
		goto a
	}
	H = dE
	goto R
S:
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(H+8))) = bU
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	*(*int32)(unsafe.Add(a, uint32(bU+4))) = H
	dH = *(*int32)(unsafe.Add(a, uint32(d)))
	dI = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = f
	ao = dH >> 15
	ap = v + 48
	aq = dI
	goto T
U:
	bV = 1
	m.StepsLeft = b - 1
	dK = Fn6675(m, h, ao, aq, 15, bV, ap)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == bV {
		j = c
		k = d
		l = ao
		n = ap
		o = aq
		p = e
		q = u
		r = g
		s = f
		t = 8
		goto a
	}
	I = dK
	goto V
W:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(I+8))) = a5
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	*(*int32)(unsafe.Add(a, uint32(a5+4))) = I
	bW = f + 28
	dN = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = dN + 1
	dO = *(*int32)(unsafe.Add(a, uint32(e)))
	dP = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = dP >> 15
	as = dO
	a6 = a5
	goto X
Y:
	bX = 0
	m.StepsLeft = b - 1
	dR = Fn6672(m, h, ar, as, 18, bX, bX)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		j = c
		k = d
		l = ar
		n = as
		o = a6
		p = e
		q = u
		r = g
		s = f
		t = 9
		goto a
	}
	J = dR
	goto Z
aa:
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(J+8))) = bY
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	*(*int32)(unsafe.Add(a, uint32(bY+4))) = J
	dU = *(*int32)(unsafe.Add(a, uint32(e)))
	dV = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = 1
	at = dU
	au = v + 32
	av = dV >> 15
	goto ab
ac:
	bZ = 1
	m.StepsLeft = b - 1
	dX = Fn6675(m, h, av, at, 7, bZ, au)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == bZ {
		j = c
		k = d
		l = at
		n = au
		o = av
		p = e
		q = u
		r = g
		s = f
		t = 10
		goto a
	}
	K = dX
	goto ad
ae:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(K+8))) = a7
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	*(*int32)(unsafe.Add(a, uint32(a7+4))) = K
	d0 = *(*int32)(unsafe.Add(a, uint32(e)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = d1 >> 15
	ax = d0
	a8 = a7
	goto af
ag:
	b0 = 0
	m.StepsLeft = b - 1
	d3 = Fn6739(m, h, aw, ax, 145, 3, b0, 9, b0)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		j = c
		k = d
		l = aw
		n = ax
		o = a8
		p = e
		q = u
		r = g
		s = f
		t = 11
		goto a
	}
	L = d3
	goto ah
ai:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(L+8))) = b1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	*(*int32)(unsafe.Add(a, uint32(b1+4))) = L
	d6 = *(*int32)(unsafe.Add(a, uint32(e)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d)))
	d8 = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = d8
	ay = d6
	az = v + 16
	aA = d7 >> 15
	goto aj
ak:
	b2 = 1
	m.StepsLeft = b - 1
	ea = Fn6675(m, h, aA, ay, 7, b2, az)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == b2 {
		j = c
		k = d
		l = ay
		n = az
		o = aA
		p = e
		q = u
		r = g
		s = f
		t = 12
		goto a
	}
	N = ea
	goto al
am:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(N+8))) = a9
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	*(*int32)(unsafe.Add(a, uint32(a9+4))) = N
	ed = *(*int32)(unsafe.Add(a, uint32(e)))
	ee = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = ee >> 15
	aC = ed
	ba = a9
	goto an
ao:
	b3 = 0
	m.StepsLeft = b - 1
	eg = Fn6672(m, h, aB, aC, 57, b3, b3)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		j = c
		k = d
		l = aB
		n = aC
		o = ba
		p = e
		q = u
		r = g
		s = f
		t = 13
		goto a
	}
	O = eg
	goto ap
aq:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(O+8))) = b4
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	*(*int32)(unsafe.Add(a, uint32(b4+4))) = O
	ej = *(*int32)(unsafe.Add(a, uint32(d)))
	ek = *(*int32)(unsafe.Add(a, uint32(e)))
	el = *(*int32)(unsafe.Add(a, _consts[39]))
	P = el
	Q = ek
	R = ej >> 15
	goto ar
as:
	b5 = em
	goto at
au:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(i == 14) != 0 {
		goto aY
	}
	bb = P
aZ:
	eq = m.G1
	if eq == 0 {
		goto a0
	}
a1:
	aD = bb
	goto av
aY:
	m.StepsLeft = b - 1
	eo = Fn9884(m, 25176391, 11)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		j = c
		k = d
		l = P
		n = Q
		o = R
		p = e
		q = u
		r = g
		s = f
		t = 14
		goto a
	}
	bb = eo
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, _consts[39])) = bb
	goto a1
aw:
	b6 = 0
	m.StepsLeft = b - 1
	es = Fn6739(m, h, R, Q, aD, 3, b6, 9, b6)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		j = c
		k = d
		l = aD
		n = Q
		o = R
		p = e
		q = u
		r = g
		s = f
		t = 15
		goto a
	}
	S = es
	goto ax
ay:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(S+8))) = bc
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	*(*int32)(unsafe.Add(a, uint32(bc+4))) = S
	ev = *(*int32)(unsafe.Add(a, uint32(e)))
	ew = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = ew >> 15
	aF = ev
	bd = bc
	goto az
aA:
	b7 = 0
	m.StepsLeft = b - 1
	ey = Fn6672(m, h, aE, aF, 18, b7, b7)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		j = c
		k = d
		l = aE
		n = aF
		o = bd
		p = e
		q = u
		r = g
		s = f
		t = 16
		goto a
	}
	T = ey
	goto aB
aC:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(T+8))) = b8
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	*(*int32)(unsafe.Add(a, uint32(b8+4))) = T
	eB = *(*int32)(unsafe.Add(a, uint32(e)))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	aG = eB
	aH = b9 >> 15
	be = b9
	goto aD
aE:
	ca = 1
	m.StepsLeft = b - 1
	eD = Fn6675(m, h, aH, aG, 15, ca, v)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == ca {
		j = c
		k = d
		l = aG
		n = aH
		o = be
		p = e
		q = u
		r = g
		s = f
		t = 17
		goto a
	}
	U = eD
	goto aF
aG:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(U+8))) = bf
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	*(*int32)(unsafe.Add(a, uint32(bf+4))) = U
	cb = g + 28
	eG = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = eG + 1
	eH = *(*int32)(unsafe.Add(a, uint32(e)))
	eI = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = eI >> 15
	aJ = eH
	bg = bf
	goto aH
aI:
	cc = 0
	m.StepsLeft = b - 1
	eK = Fn6672(m, h, aI, aJ, 57, cc, cc)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		j = c
		k = d
		l = aI
		n = aJ
		o = bg
		p = e
		q = u
		r = g
		s = f
		t = 18
		goto a
	}
	D = eK
	goto aJ
aK:
	cd = 8
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(D+cd))) = bh
	ce = 4
	*(*int32)(unsafe.Add(a, uint32(bh+ce))) = D
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	*(*int32)(unsafe.Add(a, uint32(g+cd))) = D
	*(*int32)(unsafe.Add(a, uint32(D+ce))) = g
	eN = *(*int32)(unsafe.Add(a, uint32(d)))
	eO = *(*int32)(unsafe.Add(a, uint32(e)))
	bi = eO
	bj = eN >> 15
	cf = bh
	goto aL
aM:
	cg = 0
	m.StepsLeft = b - 1
	eQ = Fn6672(m, h, bj, bi, 9, cg, cg)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		j = c
		k = bi
		l = D
		n = bj
		o = cf
		p = e
		q = u
		r = g
		s = f
		t = 19
		goto a
	}
	V = eQ
	goto aN
aO:
	ch = 8
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(V+ch))) = ci
	cj = 4
	*(*int32)(unsafe.Add(a, uint32(ci+cj))) = V
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(f+ch))) = V
	*(*int32)(unsafe.Add(a, uint32(V+cj))) = f
	goto aP
aR:
	m.G0 = v + 80
	m.StepsLeft = b
	return ck
}
func Fn8700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, gB, gC, gD, gE, gF, u, gG, gH, gI, gJ, gK, gL, gM, gN, gO int32
	var gP, gQ, gR, gS, t, z, F, v, s, d, C, ac, ea, eb, ec, aI int32
	var G, gT, gU, gV, gW, gX, gY, gZ, f, g0, g1, ed, g2, bl, c, x int32
	var g3, ee, bm, bn, ad, g4, ef, g5, eg, g6, g7, g8, eh, cn, g9, bo int32
	var ha, hb, ei, ej, bp, bq, hc, hd, ek, he, Q, hf, el, R, em, hg int32
	var en, eo, hh, aJ, br, ep, hi, hj, eq, hk, co, bs, er, cp, hl, hm int32
	var hn, ae, es, ho, et, eu, bt, bu, bv, af, ag, D, cq, cr, H, hp int32
	var bw, bx, aK, aL, hq, hr, hs, aM, ht, ev, ew, aN, by, ah, ai, hu int32
	var bz, hv, cs, hw, hx, hy, hz, hA, ex, hB, hC, I, ey, hD, hE, hF int32
	var hG, hH, hI, hJ, ct, hK, hL, hM, hN, ez, bA, eA, hO, eB, hP, eC int32
	var hQ, hR, hS, hT, eD, hU, eE, hV, hW, hX, hY, hZ, h0, eF, h1, h2 int32
	var h3, h4, h5, bB, h6, h7, h8, eG, h9, aO, eH, eI, S, aP, aQ, eJ int32
	var aj, eK, T, eL, ia, eM, eN, ib, ic, eO, eP, eQ, eR, eS, id, ie int32
	var eT, cu, U, ig, aR, ih, bC, ii, ij, ik, il, im, aS, in, io, ip int32
	var iq, ir, aT, ak, eU, eV, cv, is, it, iu, iv, iw, ix, iy, bD, iz int32
	var iA, eW, iB, iC, cw, J, iD, bE, iE, eX, iF, iG, bF, iH, iI, bG int32
	var iJ, iK, eY, iL, cx, iM, iN, iO, cy, cz, cA, iP, eZ, iQ, iR, iS int32
	var cB, cC, cD, cE, cF, iT, iU, iV, iW, iX, iY, aU, iZ, i0, i1, i2 int32
	var i3, e0, i4, bH, i5, cG, i6, i7, i8, i9, ja, aV, jb, jc, jd, je int32
	var jf, bI, bJ, bK, aW, e1, jg, jh, ji, jj, jk, jl, jm, cH, jn, jo int32
	var e2, jp, jq, al, e3, jr, js, e4, e5, jt, ju, cI, jv, jw, jx, cJ int32
	var cK, cL, jy, cM, jz, jA, jB, e6, e7, e8, e9, fa, jC, jD, jE, jF int32
	var jG, jH, aX, jI, jJ, jK, jL, cN, jM, fb, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, jN, jO, bL, jP, jQ, jR, e, fc, aY, A, y, aZ, a0 int32
	var bM, a1, a2, jS, jT, bN, jU, bO, jV, cX, jW, jX, jY, jZ, j0, fd int32
	var j1, j2, K, fe, j3, j4, j5, j6, j7, j8, j9, cY, ka, kb, kc, kd int32
	var ff, bP, fg, ke, fh, kf, fi, kg, kh, ki, kj, fj, kk, fk, kl, km int32
	var kn, ko, kp, kq, fl, kr, ks, kt, ku, kv, cZ, bQ, B, kw, fm, fn int32
	var fo, V, am, fp, fq, E, W, kx, bR, ky, kz, kA, fr, fs, kB, ft int32
	var fu, fv, fw, kC, kD, fx, bS, a3, kE, a4, kF, bT, kG, kH, kI, kJ int32
	var kK, a5, kL, kM, kN, kO, kP, a6, an, fy, fz, c0, kQ, kR, kS, kT int32
	var kU, kV, kW, bU, kX, kY, fA, kZ, k0, c1, L, k1, bV, k2, fB, k3 int32
	var k4, bW, k5, k6, bX, k7, k8, fC, k9, c2, la, lb, lc, c3, c4, c5 int32
	var ld, fD, le, lf, lg, c6, c7, c8, c9, da, lh, li, lj, lk, ll, lm int32
	var a7, ln, lo, lp, lq, lr, db, ls, bY, lt, dc, lu, lv, lw, lx, ly int32
	var a8, lz, lA, lB, lC, lD, bZ, b0, b1, a9, fE, lE, lF, lG, lH, lI int32
	var lJ, lK, dd, lL, lM, fF, lN, lO, ao, fG, lP, lQ, fH, fI, lR, lS int32
	var de, lT, lU, lV, df, dg, dh, lW, di, lX, lY, lZ, fJ, fK, fL, fM int32
	var fN, l8, l9, ma, mb, mc, md, ba, me, mf, mg, mh, dj, mi, dk, ap int32
	var dl, aq, ar, as, mj, b2, fO, b3, b4, mk, fP, ml, mm, mn, mo, fQ int32
	var b5, mp, dm, fR, fS, fT, dn, b6, b7, X, Y, mq, fU, fV, do, b8 int32
	var mr, ms, mt, mu, mv, mw, fW, mx, my, bb, bc, mz, mA, mB, mC, mD int32
	var mE, mF, dp, mG, fX, mH, fY, fZ, mI, mJ, dq, mK, b9, mL, mM, dr int32
	var mN, mO, f0, mP, f1, mQ, f2, f3, f4, mR, mS, mT, mU, mV, mW, f5 int32
	var mX, mY, mZ, ds, m0, f6, m1, dt, du, f7, at, f8, bd, N, f9, ga int32
	var gb, au, dv, gc, O, Z, m2, dw, m3, m4, gd, ge, m5, gf, dx, gg int32
	var m6, m7, gh, av, be, m8, m9, ca, na, nb, nc, nd, ne, bf, nf, ng int32
	var nh, ni, nj, bg, aw, gi, gj, dy, nk, nl, nm, nn, no, np, nq, cb int32
	var nr, ns, gk, nt, nu, dz, P, nv, cc, nw, gl, nx, ny, cd, nz, nA int32
	var ce, nB, nC, gm, nD, dA, nE, nF, nG, dB, dC, dD, nH, gn, nI, nJ int32
	var nK, dE, dF, dG, dH, dI, nL, nM, nN, nO, nP, nQ, bh, nR, nS, nT int32
	var nU, nV, nW, cf, nX, dJ, nY, nZ, n0, n1, n2, bi, n3, n4, n5, n6 int32
	var n7, cg, ch, ci, bj, gp, n8, n9, oa, ob, oc, od, oe, dK, of, og int32
	var gq, oh, oi, ax, gr, oj, ok, gs, gt, ol, om, dL, on, oo, op, dM int32
	var dN, dO, oq, dP, or, os, ot, gu, gv, gw, gx, gy, ou, ov, ow, ox int32
	var oy, oz, bk, oA, oB, oC, oD, dQ, oE, dR, dS, dT, dU, dV, dW, dX int32
	var dY, dZ, oF, oG, cj, oH, oI, oJ, aa, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, oK, oL, oM, aH, d0, d1, d2, d3, d4, d5, d6, d7, d8, oN int32
	var oO, oP, d9, ck, oQ, oR, oS, oT, oU, cl, oV, gz, cm, oW, g, h int32
	var i, j, k, l, n, o, p, q, r, oX, oY, oZ, o0, o1, o2, w int32
	var o3, o4, o5 int32
	var o6, o7, o8, o9, pa, pb, pc, pd, pe, gA int64
	_, _, _, _, _, _, _, _, _, _ = hg, hn, hT, iQ, jz, kj, le, lX, nI, or
	ab = 0
	gB = m.G1
	if gB == 2 {
		goto L
	}
	t = l0
	z = l1
	F = l2
	v = l3
	s = l4
	d = l5
	C = l6
	ac = l7
	ea = ab
	eb = ab
	ec = ab
	aI = ab
	G = ab
M:
	gT = m.G1
	if gT == 2 {
		goto N
	}
	f = ab
O:
	g0 = m.G1
	if g0 == 0 {
		goto P
	}
	bl = ea
	c = eb
	x = ec
Q:
	g3 = m.G1
	if g3 == 0 {
		goto R
	}
	bn = bl
	ad = aI
S:
	g4 = m.G1
	if ad != 0 {
		goto T
	}
	ef = 1
U:
	if ef != 0 {
		goto V
	}
	cn = bn
W:
	g9 = m.G1
	if g9 != 0 {
		goto X
	}
	bo = cn & 131072
Y:
	ha = m.G1
	if ha == 0 {
		goto Z
	}
	bp = F
	bq = bo
aa:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(f == 1) != 0 {
		goto ab
	}
	Q = z
ac:
	hf = m.G1
	if hf == 0 {
		goto ad
	}
	bu = Q
	bv = bp
	af = v
	ag = s
	D = bq
	cq = x
	cr = ad
	H = G
ae:
	hp = m.G1
	if hp == 0 {
		goto af
	}
	bw = bu
	bx = bv
	aK = cq
	aL = cr
ag:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(f == 2) != 0 {
		goto ah
	}
	aM = bw
ai:
	ht = m.G1
	if ht == 0 {
		goto aj
	}
	ew = bx
ak:
	aN = aM
	by = ew
	ah = aK
	ai = aL
al:
	hu = m.G1
	if hu != 0 {
		goto am
	}
	bz = c + 104
an:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(f == 3) != 0 {
		goto ao
	}
ap:
	h5 = m.G1
	if h5 == 0 {
		goto aq
	}
	bB = bz
ar:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(f == 4) != 0 {
		goto as
	}
	eG = bB
at:
	h9 = m.G1
	if h9 == 0 {
		goto au
	}
	eI = eG
	S = aN
	aP = by
	aQ = ag
	eJ = d
av:
	aj = eI
	eK = af
	T = eJ
	eL = D
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ia = m.G1
	if ia == 0 {
		goto ax
	}
	cu = eK
	U = eL
ay:
	ig = m.G1
	if ig == 0 {
		goto az
	}
	aR = cu
aA:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(f == 5) != 0 {
		goto aB
	}
aC:
	i3 = m.G1
	if i3 == 0 {
		cN = aR
		goto aD
	}
	e0 = aR
aE:
	i4 = m.G1
	if i4 == 0 {
		goto aF
	}
	bH = e0
aG:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(f == 6) != 0 {
		goto aH
	}
aI:
	cN = bH
aD:
	jM = m.G1
	if jM == 0 {
		goto aJ
	}
	fb = aj
	cO = S
	cP = aP
	cQ = cN
	cR = aQ
	cS = T
	cT = U
	cU = ah
	cV = ai
	cW = H
aK:
	jN = m.G1
	if jN == 0 {
		goto aL
	}
	bL = fb
aM:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(f == 7) != 0 {
		goto aN
	}
aO:
	jR = m.G1
	if jR == 0 {
		goto aP
	}
	e = bL
	fc = cO
	aY = cP
	A = cQ
	y = cR
	aZ = cS
	a0 = cT
	bM = cU
	a1 = cV
	a2 = cW
aQ:
	jS = m.G1
	if jS == 0 {
		goto aR
	}
	bN = fc
aS:
	jU = m.G1
	if jU == 0 {
		goto aT
	}
	bO = bN
aU:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(f == 8) != 0 {
		goto aV
	}
aW:
	kv = m.G1
	if kv == 0 {
		goto aX
	}
	bQ = bO
	B = bM
aY:
	kw = m.G1
	if kw == 0 {
		goto aZ
	}
	fn = aZ
	fo = a0
	V = a1
	am = a2
a0:
	fp = bQ
	fq = aY
	E = fn
	W = fo
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kx = m.G1
	if kx == 0 {
		goto a2
	}
	bS = fp
	a3 = fq
a3:
	kE = m.G1
	if kE == 0 {
		goto a4
	}
	a4 = bS
a5:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(f == 9) != 0 {
		goto a6
	}
a7:
	lr = m.G1
	if lr == 0 {
		dj = a4
		goto a8
	}
	db = a4
a9:
	ls = m.G1
	if ls == 0 {
		goto ba
	}
	bY = db
bb:
	lt = m.G1
	if base.B2i32(lt == 0)|base.B2i32(f == 10) != 0 {
		goto bc
	}
bd:
	dj = bY
a8:
	mi = m.G1
	if mi == 0 {
		goto be
	}
	dk = dj
	ap = a3
	dl = E
	aq = W
	ar = V
	as = am
m:
	mj = m.G1
	if mj == 0 {
		goto bf
	}
	b3 = dk
	b4 = dl
bg:
	mk = m.G1
	if b3 != 0 {
		goto bh
	}
	fP = 1
bi:
	if fP != 0 {
		goto bj
	}
	b5 = b4
bk:
	mp = m.G1
	if mp == 0 {
		goto bl
	}
	fR = b3
bm:
	fS = fR
	fT = ap
	dn = b5
	b6 = aq
	b7 = B
	X = ar
	Y = as
bn:
	mq = m.G1
	if mq == 0 {
		goto bo
	}
	do = fS
	b8 = fT
bp:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(f == 12) != 0 {
		goto bq
	}
	f6 = do
br:
	m1 = m.G1
	if m1 == 0 {
		goto bs
	}
	bd = f6
	N = b8
	f9 = A
	ga = dn
	gb = b6
	au = b7
bt:
	dv = f9
	gc = y
	O = ga
	Z = gb
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m2 = m.G1
	if m2 == 0 {
		goto bv
	}
	av = dv
	be = gc
bw:
	m8 = m.G1
	if m8 == 0 {
		goto bx
	}
by:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(f == 13) != 0 {
		goto bz
	}
bA:
	nV = m.G1
	if nV == 0 {
		dQ = av
		goto bB
	}
bC:
	nW = m.G1
	if nW == 0 {
		goto bD
	}
	cf = av
bE:
	nX = m.G1
	if base.B2i32(nX == 0)|base.B2i32(f == 14) != 0 {
		goto bF
	}
bG:
	dQ = cf
bB:
	oE = m.G1
	if oE == 0 {
		goto bH
	}
	dR = bd
	dS = N
	dT = dQ
	dU = be
	dV = O
	dW = Z
	dX = au
	dY = X
	dZ = Y
bI:
	oF = m.G1
	if oF == 0 {
		goto bJ
	}
	cj = e
bK:
	oH = m.G1
	if base.B2i32(oH == 0)|base.B2i32(f == 15) != 0 {
		goto bL
	}
bM:
	oJ = m.G1
	if oJ == 0 {
		goto bN
	}
	aa = cj
	ay = dR
	az = dS
	aA = dT
	aB = dU
	aC = dV
	aD = dW
	aE = dX
	aF = dY
	aG = dZ
b:
	oK = m.G1
	if base.B2i32(oK == 0)|base.B2i32(f == 16) != 0 {
		goto bO
	}
bP:
	oM = m.G1
	if oM == 0 {
		goto bQ
	}
	aH = aa
	d0 = ay
	d1 = az
	d2 = aA
	d3 = aB
	d4 = aC
	d5 = aD
	d6 = aE
	d7 = aF
	d8 = aG
n:
	oN = m.G1
	if oN == 0 {
		goto bR
	}
	d9 = d0
	ck = d5
bS:
	oQ = m.G1
	if oQ == 0 {
		goto bT
	}
bU:
	oS = m.G1
	if base.B2i32(oS == 0)|base.B2i32(f == 17) != 0 {
		goto bV
	}
c:
	oU = m.G1
	if oU == 0 {
		goto bW
	}
	cl = ck
d:
	oV = m.G1
	if oV != 0 {
		goto bX
	}
	gz = -1
bY:
	cm = gz
e:
	oW = m.G1
	if oW == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 52
	gF = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(gF)))
	gG = *(*int32)(unsafe.Add(a, uint32(u)))
	gH = *(*int32)(unsafe.Add(a, uint32(u)+8))
	gI = *(*int32)(unsafe.Add(a, uint32(u)+12))
	gJ = *(*int32)(unsafe.Add(a, uint32(u)+16))
	gK = *(*int32)(unsafe.Add(a, uint32(u)+20))
	gL = *(*int32)(unsafe.Add(a, uint32(u)+24))
	gM = *(*int32)(unsafe.Add(a, uint32(u)+28))
	gN = *(*int32)(unsafe.Add(a, uint32(u)+32))
	gO = *(*int32)(unsafe.Add(a, uint32(u)+36))
	gP = *(*int32)(unsafe.Add(a, uint32(u)+40))
	gQ = *(*int32)(unsafe.Add(a, uint32(u)+44))
	gR = *(*int32)(unsafe.Add(a, uint32(u)+48))
	gS = *(*int32)(unsafe.Add(a, uint32(u)+4))
	t = gG
	z = gS
	F = gH
	v = gI
	s = gJ
	d = gK
	C = gL
	ac = gM
	ea = gN
	eb = gO
	ec = gP
	aI = gQ
	G = gR
	goto M
a:
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = r
	oZ = m.G2
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o1 + 4
	o2 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = ac
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = q
	o3 = m.G2
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = o5 + 52
	m.StepsLeft = b
	return 0
N:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	f = gZ
	goto O
P:
	g1 = m.G0
	ed = g1 - 528
	m.G0 = ed
	g2 = *(*int32)(unsafe.Add(a, _consts[25]))
	bl = base.B2i32(t == 0)
	c = ed
	x = g2
	goto Q
R:
	if bl != 0 {
		aa = t
		ay = z
		az = F
		aA = v
		aB = s
		aC = d
		aD = bl
		aE = x
		aF = aI
		aG = G
		goto b
	}
	ee = t & 3
	if ee != 0 {
		aa = t
		ay = z
		az = F
		aA = v
		aB = s
		aC = d
		aD = ee
		aE = x
		aF = aI
		aG = G
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(t)))
	if bm&2048 != 0 {
		aa = t
		ay = z
		az = F
		aA = v
		aB = s
		aC = d
		aD = bm
		aE = x
		aF = aI
		aG = G
		goto b
	}
	bn = bm
	ad = base.B2i32(bm&16415 != 16389)
	goto S
T:
	ef = g4
	goto U
V:
	g5 = m.G1
	eg = 0
	if base.B2i32(g5 == eg)|base.B2i32(f == eg) != 0 {
		goto b0
	}
b1:
	g7 = m.G1
	if g7 != 0 {
		goto b2
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(t)))
	eh = g8
b3:
	cn = eh
	goto W
b0:
	m.StepsLeft = b - 1
	Fn9456(m, t)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		g = t
		h = z
		i = F
		j = v
		k = s
		l = d
		n = bn
		o = x
		p = ad
		q = G
		r = 0
		goto a
	}
	goto b1
b2:
	eh = bn
	goto b3
X:
	bo = cn
	goto Y
Z:
	if bo != 0 {
		fb = t
		cO = z
		cP = F
		cQ = v
		cR = s
		cS = d
		cT = bo
		cU = x
		cV = ad
		cW = G
		goto aK
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(v+71))))
	ei = 0
	ej = base.B2i32(hb&1 == ei)
	if ej != ei {
		bp = z + F
		bq = c + 504
		goto aa
	}
	o6 = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(d)+30)) = o6
	o7 = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = o7
	o8 = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = o8
	o9 = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = o9
	pa = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(d))) = pa
	cl = ej
	goto d
ab:
	m.StepsLeft = b - 1
	hd = Fn8670(m, z, bp, v, bq, d, s)
	a = m.M
	b = m.StepsLeft
	ek = 1
	he = m.G1
	if he == ek {
		g = t
		h = z
		i = bp
		j = v
		k = s
		l = d
		n = bq
		o = x
		p = ad
		q = G
		r = ek
		goto a
	}
	Q = hd
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+508)) = Q
	el = -1
	if Q == 2 {
		cm = el
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+504))
	if R != 0 {
		goto b4
	}
	if s&16 != 0 {
		aJ = v
		br = s
		goto o
	}
	hh = *(*int32)(unsafe.Add(a, _consts[45]))
	aJ = hh
	br = s
o:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 0
	ep = Q + 16
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if hi&32 != 0 {
		goto b5
	}
	eq = ep
b6:
	hk = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	co = c + 104
	bs = br & 7
	er = *(*int32)(unsafe.Add(a, _consts[46]))
	cp = *(*int32)(unsafe.Add(a, _consts[47]))
	hl = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if hl == 0 {
		goto b7
	}
b8:
	if co == 0 {
		goto b9
	}
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(co))) = ae
	*(*int32)(unsafe.Add(a, uint32(c+496))) = ae
	*(*int32)(unsafe.Add(a, uint32(c+204))) = ae
	*(*int32)(unsafe.Add(a, uint32(c+172))) = ae
	*(*int32)(unsafe.Add(a, uint32(c+160))) = ae
	if aJ == ae {
		goto ca
	}
	es = 384
	if bs&es == es {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(c+164))) = aJ
	*(*int32)(unsafe.Add(a, uint32(c+180))) = 0
	*(*int32)(unsafe.Add(a, uint32(co - -64))) = cp
	gA = 0
	*(*int64)(unsafe.Add(a, uint32(c+488))) = gA
	*(*int32)(unsafe.Add(a, uint32(c+176))) = er
	*(*int64)(unsafe.Add(a, uint32(c+108))) = gA
	ho = *(*int32)(unsafe.Add(a, uint32(cp+12)))
	et = ho | bs
	if bs&64 != 0 {
		goto cc
	}
	eu = et
cd:
	*(*int32)(unsafe.Add(a, uint32(c+156))) = eu
	bt = 0
f:
	bu = bt
	bv = hk
	af = aJ
	ag = br
	D = eq
	cq = er
	cr = bs
	H = cp
	goto ae
b4:
	em = 0
	if base.B2i32(s&16 != em)&base.B2i32(R != v) == em {
		goto ce
	}
cf:
	pb = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = pb
	pc = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = pc
	pd = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = pd
	pe = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(d))) = pe
	cm = el
	goto e
p:
	hg = base.B2i32(R == x)
	if R == x {
		goto cg
	}
	en = s | 16
ch:
	if R == x {
		goto ci
	}
	eo = R
cj:
	aJ = eo
	br = en
	goto o
ce:
	if s&32 == 0 {
		goto p
	}
	if R == x {
		goto p
	}
	goto cf
cg:
	en = s
	goto ch
ci:
	eo = v
	goto cj
b5:
	hj = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = hj
	goto b6
b7:
	hm = 1
	*(*uint8)(unsafe.Add(a, _consts[48])) = uint8(hm)
	m.StepsLeft = b - 1
	hn = Fn8844(m)
	a = m.M
	b = m.StepsLeft
	goto b8
b9:
	bt = -30
	goto f
ca:
	bt = -21
	goto f
cb:
	bt = -403
	goto f
cc:
	eu = et & -9
	goto cd
af:
	if bu != 0 {
		aN = bu
		by = bv
		ah = cq
		ai = cr
		goto al
	}
	bw = c + 104
	bx = bv + D
	aK = c + 100
	aL = c + 512
	goto ag
ah:
	m.StepsLeft = b - 1
	hr = Fn8801(m, bw, D, bx, aL, C, ac, aK)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		g = t
		h = bw
		i = bx
		j = af
		k = ag
		l = d
		n = D
		o = aK
		p = aL
		q = H
		r = 2
		goto a
	}
	aM = hr
	goto ai
aj:
	ev = base.B2i32(aM == 0)
	if aM == 0 {
		e = t
		fc = aM
		aY = ev
		A = af
		y = ag
		aZ = d
		a0 = D
		bM = aK
		a1 = aL
		a2 = H
		goto aQ
	}
	ew = ev
	goto ak
am:
	bz = t
	goto an
ao:
	cs = 0
	hw = m.G1
	if hw == 2 {
		goto ck
	}
	I = bz
	ey = cs
cl:
	hD = m.G1
	if hD == 2 {
		goto cm
	}
	ct = cs
cn:
	hK = m.G1
	if hK == 0 {
		goto co
	}
	bA = ey
	eA = cs
cp:
	hO = m.G1
	eB = 0
	if eA&base.B2i32(hO == eB) == eB {
		goto cq
	}
cr:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(ct == 1) != 0 {
		goto cs
	}
g:
	h4 = m.G1
	if h4 == 1 {
		g = bz
		h = aN
		i = by
		j = af
		k = ag
		l = d
		n = D
		o = ah
		p = ai
		q = H
		r = 3
		goto a
	}
	goto ap
ck:
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz - 8
	hA = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(hA)))
	hB = *(*int32)(unsafe.Add(a, uint32(ex)))
	hC = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	I = hB
	ey = hC
	goto cl
q:
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = eE
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 4
	h0 = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = I
	*(*int32)(unsafe.Add(a, uint32(eF)+4)) = bA
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 8
	goto g
cm:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 4
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	ct = hJ
	goto cn
co:
	if I == 0 {
		goto g
	}
	hL = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	Fn12630(m, hL)
	a = m.M
	b = m.StepsLeft
	hM = *(*int32)(unsafe.Add(a, uint32(I+100)))
	m.StepsLeft = b - 1
	Fn12630(m, hM)
	a = m.M
	b = m.StepsLeft
	hN = *(*int32)(unsafe.Add(a, uint32(I+56)))
	m.StepsLeft = b - 1
	Fn12630(m, hN)
	a = m.M
	b = m.StepsLeft
	ez = *(*int32)(unsafe.Add(a, uint32(I+392)))
	bA = ez
	eA = base.B2i32(ez == 0)
	goto cp
cq:
	hP = m.G1
	eC = 0
	if base.B2i32(hP == eC)|base.B2i32(ct == eC) != 0 {
		goto ct
	}
cu:
	hR = m.G1
	if hR == 0 {
		goto cv
	}
cw:
	goto cr
ct:
	m.StepsLeft = b - 1
	Fn8796(m, bA)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		eE = 0
		goto q
	}
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn12630(m, bA)
	a = m.M
	b = m.StepsLeft
	goto cw
cs:
	m.StepsLeft = b - 1
	hT = Fn8912(m, I)
	a = m.M
	b = m.StepsLeft
	eD = 1
	hU = m.G1
	if hU == eD {
		eE = eD
		goto q
	}
	goto g
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = c + 512
	bB = c + 96
	goto ar
as:
	m.StepsLeft = b - 1
	h7 = Fn8885(m, d, aN, bB)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		g = bB
		h = aN
		i = by
		j = af
		k = ag
		l = d
		n = D
		o = ah
		p = ai
		q = H
		r = 4
		goto a
	}
	eG = h7
	goto at
au:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = aO
	if aO == 0 {
		cl = D
		goto d
	}
	eH = 0
	eI = eH
	S = aO + 12
	aP = aO + 20
	aQ = aO
	eJ = eH
	goto av
ax:
	eM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	eN = eM & 8192
	if eN == 0 {
		goto cx
	}
	if uint32(T) < uint32(int32(uint32(eM)>>15)&127) {
		eP = S
		goto r
	}
	eO = S
cy:
	*(*int32)(unsafe.Add(a, uint32(c)+524)) = c + 512
	cl = eO
	goto d
r:
	eQ = *(*int32)(unsafe.Add(a, uint32(aj+eP)))
	eR = eQ + 16
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(eQ)+1)))
	id = base.B2i32(eS&32 == 0)
	if eS&32 == 0 {
		goto cz
	}
	ie = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = ie
cA:
	cu = id
	U = eT
	goto ay
cx:
	ib = *(*int32)(unsafe.Add(a, uint32(S)))
	if ib <= T {
		eO = eN
		goto cy
	}
	ic = *(*int32)(unsafe.Add(a, uint32(aP)))
	eP = ic
	goto r
cz:
	eT = eR
	goto cA
az:
	if C != 0 {
		e0 = cu
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = U
	aR = c - -64
	goto aA
aB:
	bC = 0
	ii = m.G1
	if ii == 2 {
		goto cB
	}
	aT = 25208518
	ak = aR
	eU = bC
	eV = bC
	cv = bC
cC:
	is = m.G1
	if is == 2 {
		goto cD
	}
	bD = bC
cE:
	iz = m.G1
	if iz == 0 {
		goto cF
	}
	cw = eU
	J = eV
cG:
	iD = m.G1
	if iD == 0 {
		goto cH
	}
	bE = cw
cI:
	iE = m.G1
	eX = 0
	if base.B2i32(iE == eX)|base.B2i32(bD == eX) != 0 {
		goto cJ
	}
	bF = bE
cK:
	iH = m.G1
	if iH == 0 {
		goto cL
	}
	bG = cv
cM:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(bD == 1) != 0 {
		goto cN
	}
	cx = ak
cO:
	iM = m.G1
	if iM == 0 {
		goto cP
	}
	cy = aT
	cz = cx
	cA = bF
cQ:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(bD == 2) != 0 {
		goto cR
	}
s:
	iS = m.G1
	if iS == 0 {
		goto cS
	}
t:
	i2 = m.G1
	if i2 == 1 {
		g = aj
		h = S
		i = aP
		j = aR
		k = aQ
		l = T
		n = U
		o = ah
		p = ai
		q = H
		r = 5
		goto a
	}
	goto aC
cB:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 20
	im = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(im)))
	in = *(*int32)(unsafe.Add(a, uint32(aS)))
	io = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	ip = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	iq = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	ir = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	aT = in
	ak = ir
	eU = io
	eV = ip
	cv = iq
	goto cC
h:
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = cF
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 4
	iY = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = cB
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = cD
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = cE
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 20
	goto t
cD:
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv - 4
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	bD = iy
	goto cE
cF:
	iA = m.G0
	eW = iA - 16
	m.G0 = eW
	m.StepsLeft = b - 1
	iB = Fn10914(m)
	a = m.M
	b = m.StepsLeft
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	cw = base.B2i32(iC == 2)
	J = eW
	goto cG
cH:
	if cw != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ak
	bE = J + 8
	goto cI
cJ:
	m.StepsLeft = b - 1
	iF = Fn11036(m, bE)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		cB = aT
		cC = ak
		cD = bE
		cE = cv
		cF = 0
		goto h
	}
	bF = iF
	goto cK
cL:
	iI = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bG = iI
	goto cM
cN:
	m.StepsLeft = b - 1
	iK = Fn4987(m, 0, bF, bG, aT, ak)
	a = m.M
	b = m.StepsLeft
	eY = 1
	iL = m.G1
	if iL == eY {
		cB = aT
		cC = ak
		cD = bF
		cE = bG
		cF = eY
		goto h
	}
	cx = iK
	goto cO
cP:
	iN = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = cx
	iO = *(*int32)(unsafe.Add(a, _consts[54]))
	cy = iN
	cz = iO
	cA = J + 12
	goto cQ
cR:
	eZ = 1
	m.StepsLeft = b - 1
	iQ = Fn10891(m, cy, cz, eZ, cA)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == eZ {
		cB = cy
		cC = cz
		cD = cA
		cE = bG
		cF = 2
		goto h
	}
	goto s
cS:
	m.G0 = J + 16
	goto t
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = U
	bH = c + 80
	goto aG
aH:
	cG = 0
	i6 = m.G1
	if i6 == 2 {
		goto cT
	}
	bI = C
	bJ = ac
	bK = 25208518
	aW = bH
	e1 = cG
cU:
	jg = m.G1
	if jg == 2 {
		goto cV
	}
	cH = cG
cW:
	jn = m.G1
	if jn == 0 {
		goto cX
	}
	al = e1
	e3 = cG
cY:
	jr = m.G1
	if jr == 0 {
		goto cZ
	}
c0:
	js = m.G1
	e4 = 0
	if base.B2i32(js == e4)|base.B2i32(cH == e4) != 0 {
		goto c1
	}
	cI = aW
c2:
	jv = m.G1
	if jv == 0 {
		goto c3
	}
	cJ = bI
	cK = bJ
	cL = bK
c4:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(cH == 1) != 0 {
		goto c5
	}
u:
	jB = m.G1
	if jB == 0 {
		goto c6
	}
v:
	jL = m.G1
	if jL == 1 {
		g = aj
		h = S
		i = aP
		j = bH
		k = aQ
		l = T
		n = U
		o = ah
		p = ai
		q = H
		r = 6
		goto a
	}
	goto aI
cT:
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 - 20
	ja = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(ja)))
	jb = *(*int32)(unsafe.Add(a, uint32(aV)))
	jc = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	je = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	jf = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	bI = jb
	bJ = jc
	bK = jd
	aW = je
	e1 = jf
	goto cU
w:
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = fa
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + 4
	jH = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = e6
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = e7
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = e8
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = e9
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = al
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK + 20
	goto v
cV:
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj - 4
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	cH = jm
	goto cW
cX:
	jo = m.G0
	e2 = jo - 16
	m.G0 = e2
	m.StepsLeft = b - 1
	jp = Fn10914(m)
	a = m.M
	b = m.StepsLeft
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	al = e2
	e3 = base.B2i32(jq == 2)
	goto cY
cZ:
	if e3 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = aW
	goto c0
c1:
	e5 = 0
	m.StepsLeft = b - 1
	jt = Fn4987(m, e5, bI, bJ, bK, aW)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		e6 = bI
		e7 = bJ
		e8 = bK
		e9 = aW
		fa = e5
		goto w
	}
	cI = jt
	goto c2
c3:
	jw = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = cI
	jx = *(*int32)(unsafe.Add(a, _consts[54]))
	cJ = jx
	cK = al + 12
	cL = jw
	goto c4
c5:
	cM = 1
	m.StepsLeft = b - 1
	jz = Fn10891(m, cL, cJ, cM, cK)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == cM {
		e6 = cJ
		e7 = cK
		e8 = cL
		e9 = cI
		fa = cM
		goto w
	}
	goto u
c6:
	m.G0 = al + 16
	goto v
aJ:
	aj = aj + 4
	eK = cN
	T = T + 1
	eL = U
	goto aw
aL:
	jO = *(*int32)(unsafe.Add(a, _consts[55]))
	bL = jO
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn4979(m, bL, 25221203, 0)
	a = m.M
	b = m.StepsLeft
	jQ = m.G1
	if jQ == 1 {
		g = bL
		h = cO
		i = cP
		j = cQ
		k = cR
		l = cS
		n = cT
		o = cU
		p = cV
		q = cW
		r = 7
		goto a
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	jT = int32(*(*uint16)(unsafe.Add(a, uint32(e)+1)))
	bN = base.B2i32(jT&520 == 0)
	goto aS
aT:
	if bN != 0 {
		fS = bN
		fT = aY
		dn = aZ
		b6 = a0
		b7 = bM
		X = a1
		Y = a2
		goto bn
	}
	bO = c + 104
	goto aU
aV:
	cX = 0
	jW = m.G1
	if jW == 2 {
		goto c7
	}
	K = bO
	fe = cX
c8:
	j3 = m.G1
	if j3 == 2 {
		goto c9
	}
	cY = cX
da:
	ka = m.G1
	if ka == 0 {
		goto db
	}
	bP = fe
	fg = cX
dc:
	ke = m.G1
	fh = 0
	if fg&base.B2i32(ke == fh) == fh {
		goto dd
	}
de:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(cY == 1) != 0 {
		goto df
	}
i:
	ku = m.G1
	if ku == 1 {
		g = e
		h = bO
		i = aY
		j = A
		k = y
		l = aZ
		n = a0
		o = bM
		p = a1
		q = a2
		r = 8
		goto a
	}
	goto aW
c7:
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ - 8
	j0 = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(j0)))
	j1 = *(*int32)(unsafe.Add(a, uint32(fd)))
	j2 = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	K = j1
	fe = j2
	goto c8
x:
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(km))) = fk
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp + 4
	kq = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = K
	*(*int32)(unsafe.Add(a, uint32(fl)+4)) = bP
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt + 8
	goto i
c9:
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 - 4
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	cY = j9
	goto da
db:
	if K == 0 {
		goto i
	}
	kb = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	Fn12630(m, kb)
	a = m.M
	b = m.StepsLeft
	kc = *(*int32)(unsafe.Add(a, uint32(K+100)))
	m.StepsLeft = b - 1
	Fn12630(m, kc)
	a = m.M
	b = m.StepsLeft
	kd = *(*int32)(unsafe.Add(a, uint32(K+56)))
	m.StepsLeft = b - 1
	Fn12630(m, kd)
	a = m.M
	b = m.StepsLeft
	ff = *(*int32)(unsafe.Add(a, uint32(K+392)))
	bP = ff
	fg = base.B2i32(ff == 0)
	goto dc
dd:
	kf = m.G1
	fi = 0
	if base.B2i32(kf == fi)|base.B2i32(cY == fi) != 0 {
		goto dg
	}
dh:
	kh = m.G1
	if kh == 0 {
		goto di
	}
dj:
	goto de
dg:
	m.StepsLeft = b - 1
	Fn8796(m, bP)
	a = m.M
	b = m.StepsLeft
	kg = m.G1
	if kg == 1 {
		fk = 0
		goto x
	}
	goto dh
di:
	m.StepsLeft = b - 1
	Fn12630(m, bP)
	a = m.M
	b = m.StepsLeft
	goto dj
df:
	m.StepsLeft = b - 1
	kj = Fn8912(m, K)
	a = m.M
	b = m.StepsLeft
	fj = 1
	kk = m.G1
	if kk == fj {
		fk = fj
		goto x
	}
	goto i
aX:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = cZ
	bQ = base.B2i32(cZ == 0)
	B = cZ
	goto aY
aZ:
	if bQ != 0 {
		dk = bQ
		ap = aY
		dl = aZ
		aq = a0
		ar = a1
		as = a2
		goto m
	}
	fm = 0
	fn = fm
	fo = fm
	V = B + 12
	am = B + 20
	goto a0
a2:
	bR = *(*int32)(unsafe.Add(a, uint32(B)))
	if bR&8192 == 0 {
		goto dk
	}
	kA = base.B2i32(uint32(E) < uint32(int32(uint32(bR)>>15)&127))
	if uint32(E) < uint32(int32(uint32(bR)>>15)&127) {
		ft = V
		goto y
	}
	fr = kA
dl:
	fs = c + 512
	*(*int32)(unsafe.Add(a, uint32(c)+524)) = fs
	kB = *(*int32)(unsafe.Add(a, uint32(fs)))
	dk = kB
	ap = fr
	dl = E
	aq = W
	ar = V
	as = am
	goto m
y:
	fu = *(*int32)(unsafe.Add(a, uint32(ft+W)))
	fv = fu + 16
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(fu)+1)))
	kC = base.B2i32(fw&32 == 0)
	if fw&32 == 0 {
		goto dm
	}
	kD = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = kD
dn:
	bS = fx
	a3 = kC
	goto a3
dk:
	ky = *(*int32)(unsafe.Add(a, uint32(V)))
	if ky <= E {
		fr = bR
		goto dl
	}
	kz = *(*int32)(unsafe.Add(a, uint32(am)))
	ft = kz
	goto y
dm:
	fx = fv
	goto dn
a4:
	if C != 0 {
		db = bS
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bS
	a4 = c + 32
	goto a5
a6:
	bT = 0
	kG = m.G1
	if kG == 2 {
		goto do
	}
	a6 = 25208518
	an = a4
	fy = bT
	fz = bT
	c0 = bT
dp:
	kQ = m.G1
	if kQ == 2 {
		goto dq
	}
	bU = bT
dr:
	kX = m.G1
	if kX == 0 {
		goto ds
	}
	c1 = fy
	L = fz
dt:
	k1 = m.G1
	if k1 == 0 {
		goto du
	}
	bV = c1
dv:
	k2 = m.G1
	fB = 0
	if base.B2i32(k2 == fB)|base.B2i32(bU == fB) != 0 {
		goto dw
	}
	bW = bV
dx:
	k5 = m.G1
	if k5 == 0 {
		goto dy
	}
	bX = c0
dz:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(bU == 1) != 0 {
		goto dA
	}
	c2 = an
dB:
	la = m.G1
	if la == 0 {
		goto dC
	}
	c3 = a6
	c4 = c2
	c5 = bW
dD:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(bU == 2) != 0 {
		goto dE
	}
z:
	lg = m.G1
	if lg == 0 {
		goto dF
	}
A:
	lq = m.G1
	if lq == 1 {
		g = e
		h = a4
		i = a3
		j = A
		k = y
		l = E
		n = W
		o = B
		p = V
		q = am
		r = 9
		goto a
	}
	goto a7
do:
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ - 20
	kK = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(kK)))
	kL = *(*int32)(unsafe.Add(a, uint32(a5)))
	kM = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	kN = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	kO = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	kP = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	a6 = kL
	an = kP
	fy = kM
	fz = kN
	c0 = kO
	goto dp
j:
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(li))) = da
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll + 4
	lm = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = c6
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = c8
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(a7)+16)) = c9
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp + 20
	goto A
dq:
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT - 4
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	bU = kW
	goto dr
ds:
	kY = m.G0
	fA = kY - 16
	m.G0 = fA
	m.StepsLeft = b - 1
	kZ = Fn10914(m)
	a = m.M
	b = m.StepsLeft
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	c1 = base.B2i32(k0 == 2)
	L = fA
	goto dt
du:
	if c1 != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = an
	bV = L + 8
	goto dv
dw:
	m.StepsLeft = b - 1
	k3 = Fn11036(m, bV)
	a = m.M
	b = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		c6 = a6
		c7 = an
		c8 = bV
		c9 = c0
		da = 0
		goto j
	}
	bW = k3
	goto dx
dy:
	k6 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bX = k6
	goto dz
dA:
	m.StepsLeft = b - 1
	k8 = Fn4987(m, 0, bW, bX, a6, an)
	a = m.M
	b = m.StepsLeft
	fC = 1
	k9 = m.G1
	if k9 == fC {
		c6 = a6
		c7 = an
		c8 = bW
		c9 = bX
		da = fC
		goto j
	}
	c2 = k8
	goto dB
dC:
	lb = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = c2
	lc = *(*int32)(unsafe.Add(a, _consts[54]))
	c3 = lb
	c4 = lc
	c5 = L + 12
	goto dD
dE:
	fD = 1
	m.StepsLeft = b - 1
	le = Fn10891(m, c3, c4, fD, c5)
	a = m.M
	b = m.StepsLeft
	lf = m.G1
	if lf == fD {
		c6 = c3
		c7 = c4
		c8 = c5
		c9 = bX
		da = 2
		goto j
	}
	goto z
dF:
	m.G0 = L + 16
	goto A
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = db
	bY = c + 48
	goto bb
bc:
	dc = 0
	lu = m.G1
	if lu == 2 {
		goto dG
	}
	bZ = C
	b0 = ac
	b1 = 25208518
	a9 = bY
	fE = dc
dH:
	lE = m.G1
	if lE == 2 {
		goto dI
	}
	dd = dc
dJ:
	lL = m.G1
	if lL == 0 {
		goto dK
	}
	ao = fE
	fG = dc
dL:
	lP = m.G1
	if lP == 0 {
		goto dM
	}
dN:
	lQ = m.G1
	fH = 0
	if base.B2i32(lQ == fH)|base.B2i32(dd == fH) != 0 {
		goto dO
	}
	de = a9
dP:
	lT = m.G1
	if lT == 0 {
		goto dQ
	}
	df = bZ
	dg = b0
	dh = b1
dR:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(dd == 1) != 0 {
		goto dS
	}
B:
	lZ = m.G1
	if lZ == 0 {
		goto dT
	}
C:
	mh = m.G1
	if mh == 1 {
		g = e
		h = bY
		i = a3
		j = A
		k = y
		l = E
		n = W
		o = B
		p = V
		q = am
		r = 10
		goto a
	}
	goto bd
dG:
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx - 20
	ly = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(ly)))
	lz = *(*int32)(unsafe.Add(a, uint32(a8)))
	lA = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	lB = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	lC = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	lD = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	bZ = lz
	b0 = lA
	b1 = lB
	a9 = lC
	fE = lD
	goto dH
D:
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l9))) = fN
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc + 4
	md = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = fJ
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = fK
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = fL
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = fM
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = ao
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg + 20
	goto C
dI:
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH - 4
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	dd = lK
	goto dJ
dK:
	lM = m.G0
	fF = lM - 16
	m.G0 = fF
	m.StepsLeft = b - 1
	lN = Fn10914(m)
	a = m.M
	b = m.StepsLeft
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	ao = fF
	fG = base.B2i32(lO == 2)
	goto dL
dM:
	if fG != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = a9
	goto dN
dO:
	fI = 0
	m.StepsLeft = b - 1
	lR = Fn4987(m, fI, bZ, b0, b1, a9)
	a = m.M
	b = m.StepsLeft
	lS = m.G1
	if lS == 1 {
		fJ = bZ
		fK = b0
		fL = b1
		fM = a9
		fN = fI
		goto D
	}
	de = lR
	goto dP
dQ:
	lU = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = de
	lV = *(*int32)(unsafe.Add(a, _consts[54]))
	df = lV
	dg = ao + 12
	dh = lU
	goto dR
dS:
	di = 1
	m.StepsLeft = b - 1
	lX = Fn10891(m, dh, df, di, dg)
	a = m.M
	b = m.StepsLeft
	lY = m.G1
	if lY == di {
		fJ = df
		fK = dg
		fL = dh
		fM = de
		fN = di
		goto D
	}
	goto B
dT:
	m.G0 = ao + 16
	goto C
be:
	fp = dj
	fq = a3
	E = E + 1
	W = W + 4
	goto a1
bf:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	fO = b2 & 2048
	if fO != 0 {
		aa = e
		ay = fO
		az = ap
		aA = A
		aB = y
		aC = b2
		aD = aq
		aE = B
		aF = ar
		aG = as
		goto b
	}
	b3 = base.B2i32(b2&16415 != 16389)
	b4 = b2
	goto bg
bh:
	fP = mk
	goto bi
bj:
	ml = m.G1
	if base.B2i32(ml == 0)|base.B2i32(f == 11) != 0 {
		goto dU
	}
dV:
	mn = m.G1
	if mn != 0 {
		goto dW
	}
	mo = *(*int32)(unsafe.Add(a, uint32(e)))
	fQ = mo
dX:
	b5 = fQ
	goto bk
dU:
	m.StepsLeft = b - 1
	Fn9456(m, e)
	a = m.M
	b = m.StepsLeft
	mm = m.G1
	if mm == 1 {
		g = e
		h = b3
		i = ap
		j = A
		k = y
		l = b4
		n = aq
		o = B
		p = ar
		q = as
		r = 11
		goto a
	}
	goto dV
dW:
	fQ = b4
	goto dX
bl:
	dm = b5 & 131072
	if dm != 0 {
		dR = dm
		dS = ap
		dT = A
		dU = y
		dV = b5
		dW = aq
		dX = B
		dY = ar
		dZ = as
		goto bI
	}
	fR = dm
	goto bm
bo:
	fU = e + 20
	fV = c + 104
	base.MemoryCopy(m, fU, fV, int32(400))
	do = fU
	b8 = fV
	goto bp
bq:
	ms = m.G1
	if ms == 2 {
		goto dY
	}
	bb = e
	bc = A
dZ:
	mz = m.G1
	if mz == 2 {
		goto d0
	}
	dp = 0
d1:
	mG = m.G1
	if bc != 0 {
		goto d2
	}
	fX = 1
d3:
	if fX != 0 {
		goto d4
	}
	b9 = bb
d5:
	mL = m.G1
	if mL == 0 {
		goto d6
	}
	dr = bc
d7:
	mN = m.G1
	if base.B2i32(mN == 0)|base.B2i32(dp == 1) != 0 {
		goto d8
	}
	f1 = b9
d9:
	mQ = m.G1
	if mQ == 0 {
		goto ea
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m0 = m.G1
	if m0 == 1 {
		g = e
		h = do
		i = b8
		j = A
		k = y
		l = dn
		n = b6
		o = b7
		p = X
		q = Y
		r = 12
		goto a
	}
	f6 = ds
	goto br
dY:
	mt = m.G2
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = mv - 8
	mw = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(mw)))
	mx = *(*int32)(unsafe.Add(a, uint32(fW)))
	my = *(*int32)(unsafe.Add(a, uint32(fW)+4))
	bb = mx
	bc = my
	goto dZ
E:
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = f4
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV + 4
	mW = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f2
	*(*int32)(unsafe.Add(a, uint32(f5)+4)) = f3
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ + 8
	ds = 0
	goto k
d0:
	mA = m.G2
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = mC - 4
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	dp = mF
	goto d1
d2:
	fX = mG
	goto d3
d4:
	mH = m.G1
	fY = 0
	if base.B2i32(mH == fY)|base.B2i32(dp == fY) != 0 {
		goto eb
	}
	dq = bb
ec:
	mK = m.G1
	if mK == 0 {
		goto ed
	}
	b9 = dq
	goto d5
eb:
	fZ = 0
	m.StepsLeft = b - 1
	mI = Fn4536(m, bb, fZ)
	a = m.M
	b = m.StepsLeft
	mJ = m.G1
	if mJ == 1 {
		f2 = bb
		f3 = bc
		f4 = fZ
		goto E
	}
	dq = mI
	goto ec
ed:
	ds = dq
	goto k
d6:
	mM = *(*int32)(unsafe.Add(a, uint32(bc+68)))
	dr = mM & 16777215
	goto d7
d8:
	m.StepsLeft = b - 1
	mO = Fn4536(m, b9, dr)
	a = m.M
	b = m.StepsLeft
	f0 = 1
	mP = m.G1
	if mP == f0 {
		f2 = b9
		f3 = dr
		f4 = f0
		goto E
	}
	f1 = mO
	goto d9
ea:
	ds = f1
	goto k
bs:
	dt = *(*int32)(unsafe.Add(a, uint32(e)))
	du = *(*int32)(unsafe.Add(a, uint32(c)+504))
	if du|y&16 != 0 {
		goto ee
	}
	f7 = dt
ef:
	*(*int32)(unsafe.Add(a, uint32(e))) = y<<13&262144 | f7 | 131072
	at = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = at
	if at == 0 {
		aH = e
		d0 = at
		d1 = b8
		d2 = du
		d3 = y
		d4 = dt
		d5 = b6
		d6 = b7
		d7 = X
		d8 = Y
		goto n
	}
	f8 = 0
	bd = at
	N = at + 12
	f9 = du
	ga = f8
	gb = f8
	au = at + 20
	goto bt
ee:
	f7 = dt | 65536
	goto ef
bv:
	dw = *(*int32)(unsafe.Add(a, uint32(bd)))
	if dw&8192 == 0 {
		goto eg
	}
	if uint32(O) < uint32(int32(uint32(dw)>>15)&127) {
		gf = N
		goto F
	}
	gd = N
eh:
	ge = c + 512
	*(*int32)(unsafe.Add(a, uint32(c)+524)) = ge
	m5 = *(*int32)(unsafe.Add(a, uint32(ge)))
	aH = e
	d0 = m5
	d1 = N
	d2 = gd
	d3 = dw
	d4 = O
	d5 = Z
	d6 = au
	d7 = X
	d8 = Y
	goto n
F:
	dx = *(*int32)(unsafe.Add(a, uint32(gf+Z)))
	gg = dx + 16
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+1)))
	if m6&32 != 0 {
		goto ei
	}
	gh = gg
ej:
	av = gh
	be = dx
	goto bw
eg:
	m3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if m3 <= O {
		gd = dv
		goto eh
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(au)))
	gf = m4
	goto F
ei:
	m7 = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = m7
	goto ej
bx:
	if C != 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	goto by
bz:
	ca = 0
	na = m.G1
	if na == 2 {
		goto ek
	}
	bg = 25208518
	aw = c
	gi = ca
	gj = ca
	dy = ca
el:
	nk = m.G1
	if nk == 2 {
		goto em
	}
	cb = ca
en:
	nr = m.G1
	if nr == 0 {
		goto eo
	}
	dz = gi
	P = gj
ep:
	nv = m.G1
	if nv == 0 {
		goto eq
	}
	cc = dz
er:
	nw = m.G1
	gl = 0
	if base.B2i32(nw == gl)|base.B2i32(cb == gl) != 0 {
		goto es
	}
	cd = cc
et:
	nz = m.G1
	if nz == 0 {
		goto eu
	}
	ce = dy
ev:
	nB = m.G1
	if base.B2i32(nB == 0)|base.B2i32(cb == 1) != 0 {
		goto ew
	}
	dA = aw
ex:
	nE = m.G1
	if nE == 0 {
		goto ey
	}
	dB = bg
	dC = dA
	dD = cd
ez:
	nH = m.G1
	if base.B2i32(nH == 0)|base.B2i32(cb == 2) != 0 {
		goto eA
	}
G:
	nK = m.G1
	if nK == 0 {
		goto eB
	}
H:
	nU = m.G1
	if nU == 1 {
		g = e
		h = bd
		i = N
		j = av
		k = be
		l = O
		n = Z
		o = au
		p = X
		q = Y
		r = 13
		goto a
	}
	goto bA
ek:
	nb = m.G2
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nb))) = nd - 20
	ne = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(ne)))
	nf = *(*int32)(unsafe.Add(a, uint32(bf)))
	ng = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	nh = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	ni = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	nj = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	bg = nf
	aw = nj
	gi = ng
	gj = nh
	dy = ni
	goto el
l:
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = dI
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP + 4
	nQ = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = dE
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = dF
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = dG
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = dH
	nR = m.G2
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = nT + 20
	goto H
em:
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn - 4
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	cb = nq
	goto en
eo:
	ns = m.G0
	gk = ns - 16
	m.G0 = gk
	m.StepsLeft = b - 1
	nt = Fn10914(m)
	a = m.M
	b = m.StepsLeft
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	dz = base.B2i32(nu == 2)
	P = gk
	goto ep
eq:
	if dz != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aw
	cc = P + 8
	goto er
es:
	m.StepsLeft = b - 1
	nx = Fn11036(m, cc)
	a = m.M
	b = m.StepsLeft
	ny = m.G1
	if ny == 1 {
		dE = bg
		dF = aw
		dG = cc
		dH = dy
		dI = 0
		goto l
	}
	cd = nx
	goto et
eu:
	nA = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ce = nA
	goto ev
ew:
	m.StepsLeft = b - 1
	nC = Fn4987(m, 0, cd, ce, bg, aw)
	a = m.M
	b = m.StepsLeft
	gm = 1
	nD = m.G1
	if nD == gm {
		dE = bg
		dF = aw
		dG = cd
		dH = ce
		dI = gm
		goto l
	}
	dA = nC
	goto ex
ey:
	nF = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = dA
	nG = *(*int32)(unsafe.Add(a, _consts[54]))
	dB = nF
	dC = nG
	dD = P + 12
	goto ez
eA:
	gn = 1
	m.StepsLeft = b - 1
	nI = Fn10891(m, dB, dC, gn, dD)
	a = m.M
	b = m.StepsLeft
	nJ = m.G1
	if nJ == gn {
		dE = dB
		dF = dC
		dG = dD
		dH = ce
		dI = 2
		goto l
	}
	goto G
eB:
	m.G0 = P + 16
	goto H
bD:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = av
	cf = c + 16
	goto bE
bF:
	dJ = 0
	nY = m.G1
	if nY == 2 {
		goto eC
	}
	cg = C
	ch = ac
	ci = 25208518
	bj = cf
	gp = dJ
eD:
	n8 = m.G1
	if n8 == 2 {
		goto eE
	}
	dK = dJ
eF:
	of = m.G1
	if of == 0 {
		goto eG
	}
	ax = gp
	gr = dJ
eH:
	oj = m.G1
	if oj == 0 {
		goto eI
	}
eJ:
	ok = m.G1
	gs = 0
	if base.B2i32(ok == gs)|base.B2i32(dK == gs) != 0 {
		goto eK
	}
	dL = bj
eL:
	on = m.G1
	if on == 0 {
		goto eM
	}
	dM = cg
	dN = ch
	dO = ci
eN:
	oq = m.G1
	if base.B2i32(oq == 0)|base.B2i32(dK == 1) != 0 {
		goto eO
	}
I:
	ot = m.G1
	if ot == 0 {
		goto eP
	}
J:
	oD = m.G1
	if oD == 1 {
		g = e
		h = bd
		i = N
		j = cf
		k = be
		l = O
		n = Z
		o = au
		p = X
		q = Y
		r = 14
		goto a
	}
	goto bG
eC:
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 - 20
	n2 = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(n2)))
	n3 = *(*int32)(unsafe.Add(a, uint32(bi)))
	n4 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	n5 = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	n6 = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	n7 = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	cg = n3
	ch = n4
	ci = n5
	bj = n6
	gp = n7
	goto eD
K:
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = gy
	ow = m.G2
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = oy + 4
	oz = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = gu
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = gv
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = gw
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = gx
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = ax
	oA = m.G2
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = oC + 20
	goto J
eE:
	n9 = m.G2
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = ob - 4
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	dK = oe
	goto eF
eG:
	og = m.G0
	gq = og - 16
	m.G0 = gq
	m.StepsLeft = b - 1
	oh = Fn10914(m)
	a = m.M
	b = m.StepsLeft
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	ax = gq
	gr = base.B2i32(oi == 2)
	goto eH
eI:
	if gr != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bj
	goto eJ
eK:
	gt = 0
	m.StepsLeft = b - 1
	ol = Fn4987(m, gt, cg, ch, ci, bj)
	a = m.M
	b = m.StepsLeft
	om = m.G1
	if om == 1 {
		gu = cg
		gv = ch
		gw = ci
		gx = bj
		gy = gt
		goto K
	}
	dL = ol
	goto eL
eM:
	oo = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = dL
	op = *(*int32)(unsafe.Add(a, _consts[54]))
	dM = op
	dN = ax + 12
	dO = oo
	goto eN
eO:
	dP = 1
	m.StepsLeft = b - 1
	or = Fn10891(m, dO, dM, dP, dN)
	a = m.M
	b = m.StepsLeft
	os = m.G1
	if os == dP {
		gu = dM
		gv = dN
		gw = dO
		gx = dL
		gy = dP
		goto K
	}
	goto I
eP:
	m.G0 = ax + 16
	goto J
bH:
	dv = dQ
	gc = be
	O = O + 1
	Z = Z + 4
	goto bu
bJ:
	oG = *(*int32)(unsafe.Add(a, _consts[55]))
	cj = oG
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn4979(m, cj, 25221203, 0)
	a = m.M
	b = m.StepsLeft
	oI = m.G1
	if oI == 1 {
		g = cj
		h = dR
		i = dS
		j = dT
		k = dU
		l = dV
		n = dW
		o = dX
		p = dY
		q = dZ
		r = 15
		goto a
	}
	goto bM
bN:
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	m.StepsLeft = b - 1
	Fn5120(m, aa)
	a = m.M
	b = m.StepsLeft
	oL = m.G1
	if oL == 1 {
		g = aa
		h = ay
		i = az
		j = aA
		k = aB
		l = aC
		n = aD
		o = aE
		p = aF
		q = aG
		r = 16
		goto a
	}
	goto bP
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	oO = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	oP = *(*int32)(unsafe.Add(a, _consts[56]))
	d9 = base.B2i32(oO != oP)
	ck = 0
	goto bS
bT:
	if d9 != 0 {
		goto c
	}
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+1)))
	if oR&8 != 0 {
		goto c
	}
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn10498(m, aH)
	a = m.M
	b = m.StepsLeft
	oT = m.G1
	if oT == 1 {
		g = aH
		h = d9
		i = d1
		j = d2
		k = d3
		l = d4
		n = ck
		o = d6
		p = d7
		q = d8
		r = 17
		goto a
	}
	goto c
bW:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = c + 508
	cm = ck
	goto e
bX:
	gz = cl
	goto bY
bZ:
	m.G0 = c + 528
	m.StepsLeft = b
	return cm
}
func Fn8774(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, hr, hs, ht, hu, hv, F, hw, hx, hy, hz, hA, hB, hC, hD, hE int32
	var hF, ab, d6, d7, aq, d8, s, t, w, u, d9, hG, hH, hI, hJ, hK int32
	var hL, hM, d, hN, hO, ea, co, eb, ec, hP, ed, ee, aB, c, ar, as int32
	var hQ, hR, ef, eg, hS, hT, hU, hV, hW, cp, hX, hY, hZ, aY, cq, eh int32
	var h0, h1, h2, h3, h4, h5, h6, ei, h7, h8, cr, h9, ej, ek, ia, ib int32
	var el, ic, id, ie, ig, ih, ii, ij, cs, ik, il, im, em, in, ct, io int32
	var ip, aC, aD, iq, ir, is, it, iu, iv, cu, iw, ix, iy, aZ, cv, cw int32
	var iz, iA, iB, iC, iD, iE, iF, iG, en, eo, iH, iI, ep, iJ, iK, iL int32
	var iM, iN, iO, iP, cx, iQ, iR, iS, eq, er, iT, cy, iU, a0, G, cz int32
	var iV, iW, p, iX, iY, iZ, ac, i0, i1, a1, i2, i3, es, i4, a2, et int32
	var aE, i5, cA, i6, i7, eu, a3, i8, cB, ev, i9, ja, cC, ew, jb, jc int32
	var cD, ex, jd, je, ey, a4, jf, cE, cF, cG, cH, jg, jh, ji, jj, jk int32
	var jl, jm, jn, a5, jo, jp, jq, jr, js, jt, ju, jv, ez, jw, jx, eA int32
	var jy, jz, jA, jB, jC, jD, eB, jE, jF, jG, jH, jI, eC, jJ, eD, a6 int32
	var aF, jK, jL, jM, Y, jN, jO, eE, a7, a8, jP, cI, jQ, jR, jS, jT int32
	var jU, at, jV, jW, jX, jY, jZ, j0, cJ, a9, ba, bb, eF, eG, j1, j2 int32
	var j3, j4, j5, j6, j7, cK, j8, j9, cL, eH, ka, kb, kc, bc, bd, cM int32
	var kd, eI, eJ, ke, kf, Z, kg, kh, eK, be, bf, cN, ki, eL, eM, eN int32
	var kj, eO, eP, eQ, eR, kk, eS, kl, km, eT, eU, eV, eW, kn, ko, kp int32
	var kq, kr, ks, au, kt, ku, kv, eX, kw, ad, kx, eY, eZ, bg, ky, cO int32
	var kz, kA, bh, kB, kC, bi, kD, e0, kE, kF, kG, kH, kI, cP, kJ, kK int32
	var kL, bj, cQ, cR, kM, kN, kO, kP, kQ, kR, kS, cS, kT, e1, kU, kV int32
	var cT, kW, e2, kX, kY, e3, e4, kZ, k0, k1, k2, k3, k4, cU, k5, k6 int32
	var k7, k8, k9, bk, cV, e5, bl, la, bm, lb, av, lc, ld, le, lf, lg int32
	var aG, lh, li, lj, lk, ll, bn, e6, e7, e8, e9, lm, ln, lo, lp, lq int32
	var lr, ls, bo, lt, lu, fa, fb, fc, cW, lv, lw, aH, aI, aJ, bp, lx int32
	var fd, bq, ly, fe, lz, lA, aK, lB, ff, aw, fg, lC, fh, br, lD, lE int32
	var fi, lF, ax, lG, cX, lH, bs, lI, lJ, cY, lK, lL, fj, lM, cZ, c0 int32
	var c1, c2, lN, lO, lP, lQ, lR, lS, aL, lT, lU, lV, fk, lW, o, lX int32
	var bt, lY, c3, fl, fm, fn, H, fo, q, A, fp, r, B, lZ, fq, bu int32
	var ae, l1, fr, l2, l3, l4, fs, l5, l6, ft, bv, l7, l8, l9, bw, ma int32
	var bx, mb, mc, by, md, fu, me, mf, mg, mh, mi, fv, mj, mk, bz, fw int32
	var ml, c4, mm, mn, mo, mp, mq, mr, ms, mt, fx, mu, mv, c5, mw, fy int32
	var mx, my, c6, mz, mA, mB, mC, mD, mE, fz, mF, mG, mH, fA, mI, C int32
	var mJ, mK, bA, mL, fB, fC, fD, fE, fF, fG, mM, mN, bB, bC, c7, c8 int32
	var mO, mP, mQ, af, I, ag, fH, mR, aM, mS, c9, fI, fJ, O, ah, P int32
	var Q, R, S, T, mT, mU, bD, mV, mW, mX, da, mY, ai, fK, x, aj int32
	var bE, y, J, mZ, bF, m0, db, m1, m2, m3, m4, m5, fL, m6, m7, bG int32
	var fM, m8, m9, na, nb, nc, nd, ne, fN, nf, fO, ak, fP, ng, nh, ni int32
	var fQ, nj, nk, dc, nl, fR, nm, nn, no, np, nq, nr, ns, fS, nt, nu int32
	var nv, fT, nw, fU, nx, ny, bH, nz, fV, nA, nB, nC, nD, nE, fW, nF int32
	var nG, bI, fX, nH, dd, nI, nJ, nK, nL, nM, nN, nO, nP, fY, nQ, nR int32
	var de, nS, fZ, nT, nU, df, nV, nW, nX, nY, nZ, n0, f0, n1, n2, n3 int32
	var f1, n4, D, n5, n6, bJ, n7, f2, f3, f4, f5, f6, f7, n8, n9, bK int32
	var bL, dg, dh, oa, ob, oc, ay, U, az, f8, od, oe, bM, of, og, oh int32
	var di, oi, f9, dj, ga, gb, al, aN, am, an, aO, ao, ap, oj, gc, v int32
	var bN, ok, ol, gd, om, bO, ge, aP, on, dk, oo, op, gf, bP, oq, dl int32
	var gg, or, os, dm, gh, ot, ou, dn, gi, ov, ow, gj, bQ, ox, do, dp int32
	var dq, dr, oy, oz, oA, oB, oC, oD, oE, oF, bR, oG, oH, oI, oJ, oK int32
	var oL, oM, oN, gk, oO, oP, gl, oQ, oR, oS, oT, oU, oV, gm, oW, oX int32
	var oY, oZ, o0, gn, o1, gp, aQ, bS, o2, o3, o4, gq, V, ds, K, aa int32
	var W, z, L, o5, gr, bT, dt, o6, o7, bU, o8, o9, pa, pb, pc, pd int32
	var gs, pe, pf, du, bV, pg, ph, pi, pj, pk, pl, pm, dv, pn, gt, po int32
	var pp, dw, pq, pr, gu, ps, gv, gw, pt, pu, pv, pw, px, py, gx, pz int32
	var pA, pB, pC, gy, pD, pE, bW, pF, dx, pG, pH, pI, pJ, pK, dy, pL int32
	var pM, pN, dz, X, gz, pO, pP, pQ, pR, pS, pT, pU, dA, pV, pW, dB int32
	var gA, bX, pX, pY, pZ, gB, p0, p1, dC, p2, bY, p3, p4, gC, p5, gD int32
	var p6, gE, gF, p7, p8, p9, qa, qb, qc, dD, qd, qe, qf, gG, qg, gH int32
	var qh, bZ, gI, b0, b1, qi, gJ, gK, gL, gM, gN, gO, gP, gQ, qj, qk int32
	var gR, b2, b3, aA, aR, aS, aT, aU, ql, qm, qn, qo, qp, qq, gS, qr int32
	var qs, aV, aW, qt, qu, qv, qw, qx, qy, qz, dE, qA, gT, qB, gU, gV int32
	var qC, qD, dF, qE, b4, qF, qG, dG, qH, qI, gW, qJ, gX, qK, gY, gZ int32
	var g0, qL, qM, qN, qO, qP, qQ, g1, qR, qS, qT, dH, qU, g2, qV, qW int32
	var b5, b6, qX, qY, qZ, q0, q1, q2, dI, q3, q4, q5, b7, dJ, dK, q6 int32
	var q7, q8, q9, ra, rb, rc, rd, g3, g4, re, rf, g5, rg, rh, ri, rj int32
	var rk, rl, rm, dL, rn, ro, rp, g6, rq, g7, b8, b9, ca, aX, cb, cc int32
	var cd, ce, rr, g8, dM, dN, g9, dO, cf, dP, dQ, rs, ha, hb, rt, ru int32
	var cg, ch, dR, rv, rw, rx, hc, dS, dT, hd, dU, ci, dV, dW, ry, he int32
	var hf, rz, rA, cj, ck, dX, rB, rC, rD, hg, hh, cl, dY, dZ, d0, d1 int32
	var d2, rE, rF, rG, cm, cn, rH, rI, rJ, hi, hj, d3, hk, hl, d4, hm int32
	var hn, rK, ho, hp, rL, rM, d5, hq, rN, rO, rP, e, f, g, h, i int32
	var j, k, l, n, rQ, rR, rS, rT, rU, rV, N, rW, rX, rY int32
	_ = pr
	E = 0
	hr = m.G1
	if hr == 2 {
		goto R
	}
	ab = l0
	d6 = E
	d7 = E
	aq = E
	d8 = E
	s = E
	t = E
	w = E
	u = E
	d9 = E
S:
	hG = m.G1
	if hG == 2 {
		goto T
	}
	d = E
U:
	hN = m.G1
	if hN == 0 {
		goto V
	}
	aB = d6
	c = d7
	ar = d8
	as = d9
W:
	hQ = m.G1
	if hQ == 0 {
		goto X
	}
Y:
	hR = m.G1
	ef = 0
	if base.B2i32(hR == ef)|base.B2i32(d == ef) != 0 {
		goto Z
	}
	ct = ab
aa:
	io = m.G1
	if io == 0 {
		goto ab
	}
	aC = ct
	aD = aB
ac:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(d == 1) != 0 {
		goto ad
	}
	cy = ar
ae:
	iU = m.G1
	if iU == 0 {
		b8 = aC
		b9 = aD
		ca = aq
		aX = cy
		cb = s
		cc = t
		cd = w
		ce = u
		goto d
	}
	a0 = aC
	G = aD
	cz = cy
af:
	iV = m.G1
	if iV == 0 {
		goto ag
	}
	p = aq
ah:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(d == 2) != 0 {
		goto ai
	}
	ac = cz
aj:
	i0 = m.G1
	if i0 == 0 {
		goto ak
	}
	a1 = a0
al:
	i2 = m.G1
	if i2 == 0 {
		goto am
	}
	cH = a1
an:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(d == 3) != 0 {
		goto ao
	}
	eD = p
ap:
	a6 = cH
	aF = eD
j:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(d == 4) != 0 {
		goto aq
	}
	Y = aF
ar:
	jN = m.G1
	if jN == 0 {
		goto as
	}
	a7 = a6
	a8 = ac
at:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(d == 5) != 0 {
		goto au
	}
	ad = a8
av:
	kx = m.G1
	if kx == 0 {
		goto aw
	}
	bg = a7
ax:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(d == 6) != 0 {
		goto ay
	}
	bh = bg
az:
	kB = m.G1
	if kB == 0 {
		goto aA
	}
	bi = bh
aB:
	kD = m.G1
	if base.B2i32(kD == 0)|base.B2i32(d == 7) != 0 {
		goto aC
	}
aD:
	k9 = m.G1
	if k9 == 0 {
		goto aE
	}
	bk = bi
	cV = G
	e5 = Y
	bl = ad
aF:
	la = m.G1
	if la != 0 {
		goto aG
	}
	bm = 0
aH:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(d == 8) != 0 {
		goto aI
	}
	o = w
aJ:
	lX = m.G1
	if lX == 0 {
		goto aK
	}
	bt = cV
aL:
	lY = m.G1
	if lY == 0 {
		goto aM
	}
	fl = bl
	fm = t
	fn = u
aN:
	H = bk
	fo = bt
	q = bm
	A = fl
	fp = s
	r = fm
	B = fn
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lZ = m.G1
	if lZ == 0 {
		goto aP
	}
	bu = fo
	ae = fp
aQ:
	l1 = m.G1
	if ae != 0 {
		goto aR
	}
	fr = 1
aS:
	if fr != 0 {
		goto aT
	}
	bv = bu
aU:
	l7 = m.G1
	if base.B2i32(l7 == 0)|base.B2i32(d == 10) != 0 {
		goto aV
	}
	bw = bv
aW:
	ma = m.G1
	if ma == 0 {
		goto aX
	}
	bx = bw
aY:
	mb = m.G1
	if mb == 0 {
		goto aZ
	}
	by = bx
a0:
	md = m.G1
	if base.B2i32(md == 0)|base.B2i32(d == 11) != 0 {
		goto a1
	}
	C = by
a2:
	mJ = m.G1
	if mJ == 0 {
		goto a3
	}
	bA = ae
a4:
	mL = m.G1
	if mL == 0 {
		goto a5
	}
	bB = H
	bC = C
	c7 = A
	c8 = bA
a6:
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(d == 12) != 0 {
		goto a7
	}
a8:
	mQ = m.G1
	if mQ == 0 {
		goto a9
	}
	af = bB
	I = bC
	ag = c7
	fH = c8
ba:
	mR = m.G1
	if mR == 0 {
		goto bb
	}
	fJ = fH
bc:
	O = af
	ah = I
	P = q
	Q = ag
	R = fJ
	S = r
	T = B
b:
	mT = m.G1
	if mT == 0 {
		goto bd
	}
	bD = ah
be:
	mV = m.G1
	if base.B2i32(mV == 0)|base.B2i32(d == 13) != 0 {
		goto bf
	}
	da = bD
bg:
	mY = m.G1
	if mY == 0 {
		V = O
		ds = da
		K = P
		aa = Q
		W = R
		z = S
		L = T
		goto bh
	}
	ai = O
	fK = da
	x = P
	aj = Q
	bE = R
	y = S
	J = T
bi:
	mZ = m.G1
	if mZ != 0 {
		goto bj
	}
	bF = c + 88
bk:
	m0 = m.G1
	if base.B2i32(m0 == 0)|base.B2i32(d == 14) != 0 {
		goto bl
	}
	fU = bF
bm:
	nx = m.G1
	if nx == 0 {
		goto bn
	}
	bH = fU
bo:
	nz = m.G1
	if base.B2i32(nz == 0)|base.B2i32(d == 15) != 0 {
		goto bp
	}
	D = bH
bq:
	n5 = m.G1
	if n5 == 0 {
		goto br
	}
	bJ = bE
bs:
	n7 = m.G1
	if n7 == 0 {
		goto bt
	}
	bK = ai
	bL = D
	dg = aj
	dh = bJ
bu:
	oa = m.G1
	if base.B2i32(oa == 0)|base.B2i32(d == 16) != 0 {
		goto bv
	}
bw:
	oc = m.G1
	if oc == 0 {
		goto bx
	}
	ay = bK
	U = bL
	az = dg
	f8 = dh
by:
	od = m.G1
	if od == 0 {
		goto bz
	}
	bM = f8
bA:
	of = m.G1
	if base.B2i32(of == 0)|base.B2i32(d == 17) != 0 {
		goto bB
	}
	di = bM
bC:
	oi = m.G1
	if oi == 0 {
		goto bD
	}
	gb = di
bE:
	al = ay
	aN = U
	am = x
	an = az
	aO = gb
	ao = y
	ap = J
c:
	oj = m.G1
	if oj == 0 {
		goto bF
	}
	v = aN
	bN = aO
bG:
	ok = m.G1
	if ok == 0 {
		goto bH
	}
	dr = bN
bI:
	oy = m.G1
	if base.B2i32(oy == 0)|base.B2i32(d == 18) != 0 {
		goto bJ
	}
	gp = v
bK:
	aQ = gp
	bS = dr
k:
	o2 = m.G1
	if base.B2i32(o2 == 0)|base.B2i32(d == 19) != 0 {
		goto bL
	}
	gq = aQ
bM:
	V = al
	ds = gq
	K = am
	aa = an
	W = bS
	z = ao
	L = ap
bh:
	o5 = m.G1
	if o5 == 0 {
		goto bN
	}
	dt = ds
bO:
	o6 = m.G1
	if o6 == 0 {
		goto bP
	}
	bU = dt
bQ:
	o8 = m.G1
	if base.B2i32(o8 == 0)|base.B2i32(d == 20) != 0 {
		goto bR
	}
bS:
	gy = bU
bT:
	pD = m.G1
	if pD == 0 {
		goto bU
	}
	bW = gy
bV:
	pF = m.G1
	if base.B2i32(pF == 0)|base.B2i32(d == 21) != 0 {
		goto bW
	}
	gH = bW
bX:
	qh = m.G1
	if qh == 0 {
		goto bY
	}
	b0 = gH
	b1 = aa
bZ:
	qi = m.G1
	if qi == 0 {
		goto b0
	}
	gJ = K
b1:
	gK = V
	gL = b0
	gM = gJ
	gN = b1
	gO = W
	gP = z
	gQ = L
b2:
	qj = m.G1
	if qj == 0 {
		goto b3
	}
	gR = gM
b4:
	b2 = gK
	b3 = gL
	aA = gR
	aR = gN
	aS = gO
	aT = gP
	aU = gQ
l:
	ql = m.G1
	if base.B2i32(ql == 0)|base.B2i32(d == 22) != 0 {
		goto b5
	}
	g2 = b2
b6:
	qV = m.G1
	if qV == 0 {
		goto b7
	}
	b5 = g2
	b6 = b3
b8:
	qX = m.G1
	if base.B2i32(qX == 0)|base.B2i32(d == 23) != 0 {
		goto b9
	}
	g7 = aR
ca:
	b8 = b5
	b9 = b6
	ca = aA
	aX = g7
	cb = aS
	cc = aT
	cd = o
	ce = aU
d:
	rr = m.G1
	if rr == 0 {
		goto cb
	}
	g8 = b8
	dM = b9
	dN = ca
	g9 = aX
	dO = cb
	cf = cc
	dP = cd
	dQ = ce
cc:
	rs = m.G1
	if rs == 0 {
		goto cd
	}
	cg = g8
	ch = dM
	dR = g9
ce:
	rv = m.G1
	if base.B2i32(rv == 0)|base.B2i32(d == 24) != 0 {
		goto cf
	}
cg:
	rx = m.G1
	if rx == 0 {
		goto ch
	}
	hc = cg
	dS = ch
	dT = dN
	hd = dR
	dU = dO
	ci = cf
	dV = dP
	dW = dQ
ci:
	ry = m.G1
	if ry == 0 {
		goto cj
	}
	cj = hc
	ck = dS
	dX = hd
ck:
	rB = m.G1
	if base.B2i32(rB == 0)|base.B2i32(d == 25) != 0 {
		goto cl
	}
cm:
	rD = m.G1
	if rD == 0 {
		goto cn
	}
	hg = cj
	hh = ck
	cl = dT
	dY = dX
	dZ = dU
	d0 = ci
	d1 = dV
	d2 = dW
co:
	rE = m.G1
	if rE == 0 {
		goto cp
	}
	cm = hg
	cn = hh
cq:
	rH = m.G1
	if base.B2i32(rH == 0)|base.B2i32(d == 26) != 0 {
		goto cr
	}
cs:
	rJ = m.G1
	if rJ == 0 {
		goto ct
	}
	hi = cm
	hj = cn
	d3 = cl
	hk = dY
	hl = dZ
	d4 = d0
	hm = d1
	hn = d2
cu:
	rK = m.G1
	if rK == 0 {
		goto cv
	}
	d5 = hi
	hq = hk
cw:
	rN = m.G1
	if base.B2i32(rN == 0)|base.B2i32(d == 27) != 0 {
		goto cx
	}
cy:
	rP = m.G1
	if rP == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 40
	hv = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(hv)))
	hw = *(*int32)(unsafe.Add(a, uint32(F)))
	hx = *(*int32)(unsafe.Add(a, uint32(F)+8))
	hy = *(*int32)(unsafe.Add(a, uint32(F)+12))
	hz = *(*int32)(unsafe.Add(a, uint32(F)+16))
	hA = *(*int32)(unsafe.Add(a, uint32(F)+20))
	hB = *(*int32)(unsafe.Add(a, uint32(F)+24))
	hC = *(*int32)(unsafe.Add(a, uint32(F)+28))
	hD = *(*int32)(unsafe.Add(a, uint32(F)+32))
	hE = *(*int32)(unsafe.Add(a, uint32(F)+36))
	hF = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ab = hw
	d6 = hF
	d7 = hx
	aq = hy
	d8 = hA
	s = hz
	t = hB
	w = hC
	u = hD
	d9 = hE
	goto S
a:
	rQ = m.G2
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)))
	*(*int32)(unsafe.Add(a, uint32(rR))) = n
	rS = m.G2
	rT = m.G2
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	*(*int32)(unsafe.Add(a, uint32(rS))) = rU + 4
	rV = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(rV)))
	*(*int32)(unsafe.Add(a, uint32(N))) = e
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(N)+36)) = as
	rW = m.G2
	rX = m.G2
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	*(*int32)(unsafe.Add(a, uint32(rW))) = rY + 40
	m.StepsLeft = b
	return 0
T:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 4
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	d = hM
	goto U
V:
	hO = m.G0
	ea = hO - 192
	m.G0 = ea
	co = *(*int32)(unsafe.Add(a, uint32(ab)))
	if co&8192 != 0 {
		goto cA
	}
	ec = ab + 12
	hP = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = ec
	ee = hP
cB:
	aB = ed
	c = ea
	ar = co
	as = ee
	goto W
cA:
	eb = int32(uint32(co) >> 15)
	ed = eb
	ee = eb & 127
	goto cB
X:
	switch as {
	case 0:
	case 1:
		a0 = ab
		G = aB
		cz = ar
		goto af
	default:
		bk = ab
		cV = aB
		e5 = aq
		bl = ar
		goto aF
	}
	goto Y
Z:
	eg = 0
	hS = m.G1
	if hS == 2 {
		goto cC
	}
	aY = 25365512
	cq = 4
	eh = eg
cD:
	h0 = m.G1
	if h0 == 2 {
		goto cE
	}
	ei = eg
cF:
	h7 = m.G1
	if h7 == 0 {
		goto cG
	}
	cr = eh
cH:
	h9 = m.G1
	ej = 0
	if base.B2i32(h9 == ej)|base.B2i32(ei == ej) != 0 {
		goto cI
	}
	el = aY
cJ:
	ic = m.G1
	if ic == 0 {
		goto cK
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	in = m.G1
	if in == 1 {
		e = ab
		f = aB
		g = aq
		h = ar
		i = s
		j = t
		k = w
		l = u
		n = 0
		goto a
	}
	ct = em
	goto aa
cC:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 12
	hW = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(hW)))
	hX = *(*int32)(unsafe.Add(a, uint32(cp)))
	hY = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	hZ = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	aY = hX
	cq = hY
	eh = hZ
	goto cD
cL:
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ek
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 4
	ij = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aY
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = cq
	*(*int32)(unsafe.Add(a, uint32(cs)+8)) = cr
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 12
	em = 0
	goto m
cE:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 4
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	ei = h6
	goto cF
cG:
	h8 = *(*int32)(unsafe.Add(a, _consts[15]))
	cr = h8
	goto cH
cI:
	ek = 0
	m.StepsLeft = b - 1
	ia = Fn9443(m, cr, aY, cq, ek)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == 1 {
		goto cL
	}
	el = ia
	goto cJ
cK:
	em = el
	goto m
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ct
	ip = *(*int32)(unsafe.Add(a, _consts[56]))
	aC = c + 96
	aD = ip
	goto ac
ad:
	ir = m.G1
	if ir == 2 {
		goto cM
	}
	aZ = 1
	cv = aC
	cw = aD
cN:
	iz = m.G1
	iA = m.G1
	if iA == 2 {
		goto cO
	}
	en = 0
cP:
	if base.B2i32(iz == 0)|base.B2i32(en == 0) != 0 {
		goto cQ
	}
	ep = aZ
cR:
	iJ = m.G1
	if iJ == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	er = 1
	iT = m.G1
	if iT == er {
		e = aC
		f = aD
		g = aq
		h = ar
		i = s
		j = t
		k = w
		l = u
		n = er
		goto a
	}
	cy = eq
	goto ae
cM:
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu - 12
	iv = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(iv)))
	iw = *(*int32)(unsafe.Add(a, uint32(cu)))
	ix = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	aZ = iw
	cv = ix
	cw = iy
	goto cN
cT:
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = eo
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 4
	iP = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = aZ
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = cw
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 12
	eq = 0
	goto n
cO:
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD - 4
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	en = iG
	goto cP
cQ:
	eo = 0
	m.StepsLeft = b - 1
	iH = Fn7551(m, aZ, cv, cw, eo)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		goto cT
	}
	ep = iH
	goto cR
cS:
	eq = ep
	goto n
ag:
	m.StepsLeft = b - 1
	iW = Fn3937(m, a0, 0)
	a = m.M
	b = m.StepsLeft
	p = iW
	goto ah
ai:
	m.StepsLeft = b - 1
	iY = Fn7563(m, p, 6, 25221400, 25221137)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		e = a0
		f = G
		g = p
		h = cz
		i = s
		j = t
		k = w
		l = u
		n = 2
		goto a
	}
	ac = iY
	goto aj
ak:
	i1 = base.B2i32(ac != 2)
	if ac != 2 {
		b8 = i1
		b9 = G
		ca = p
		aX = ac
		cb = s
		cc = t
		cd = w
		ce = u
		goto d
	}
	a1 = base.B2i32(p&255 == 14)
	goto al
am:
	if a1 != 0 {
		et = a1
		goto o
	}
	i3 = base.B2i32(p == 0)
	if p == 0 {
		cG = i3
		goto p
	}
	es = p & 3
	if es != 0 {
		cG = es
		goto p
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(p)))
	a2 = i4&31 - 5
	switch a2 {
	case 0:
		a6 = a2
		aF = p
		goto j
	default:
		cG = a2
	case 15:
		et = a2
		goto o
	}
p:
	cH = cG
	goto an
o:
	aE = 0
	i5 = m.G0
	cA = i5 - 16
	if p == aE {
		goto e
	}
	if p&3 != 0 {
		goto e
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if i6&31 != 20 {
		goto e
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(p+16)))
	cF = i7
q:
	a6 = et
	aF = cF
	goto j
e:
	if 44799 < uint32(p) {
		goto cU
	}
	eu = 8
cV:
	a3 = int32(uint32(p) >> (uint(eu) % 32))
	if a3 == 0 {
		cE = aE
		goto r
	}
	i8 = *(*int32)(unsafe.Add(a, _consts[57]))
	if uint32(i8) <= uint32(a3) {
		cE = aE
		goto r
	}
	cB = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = cB
	ev = cB + 20
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(cB+16))))
	if i9&1 == 0 {
		goto cW
	}
	cC = ev
cX:
	ew = int32(uint32(a3) >> 9)
	jb = *(*int32)(unsafe.Add(a, uint32(cC)))
	if uint32(jb) <= uint32(ew) {
		a4 = aE
		goto s
	}
	jc = *(*int32)(unsafe.Add(a, uint32(cC+4)))
	cD = *(*int32)(unsafe.Add(a, uint32(jc+ew<<2)))
	if cD == 0 {
		a4 = aE
		goto s
	}
	ex = cD + 20
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(cD+16))))
	if jd&1 == 0 {
		goto cY
	}
	ey = ex
cZ:
	a4 = ey + a3&511<<3 + 8
s:
	*(*int32)(unsafe.Add(a, uint32(cA)+8)) = cA + 12
	if a4 == 0 {
		goto c0
	}
	jf = *(*int32)(unsafe.Add(a, uint32(a4+4)))
	cE = jf
r:
	cF = cE
	goto q
cU:
	eu = 12
	goto cV
cW:
	ja = *(*int32)(unsafe.Add(a, uint32(ev)))
	cC = ja
	goto cX
cY:
	je = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = je
	goto cZ
c0:
	cF = 0
	goto q
ao:
	jh = m.G1
	if jh == 2 {
		goto c1
	}
	a5 = p
c2:
	jo = m.G1
	jp = m.G1
	if jp == 2 {
		goto c3
	}
	ez = 0
c4:
	if base.B2i32(jo == 0)|base.B2i32(ez == 0) != 0 {
		goto c5
	}
	eA = a5
c6:
	jy = m.G1
	if jy == 0 {
		goto c7
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jJ = m.G1
	if jJ == 1 {
		e = cH
		f = G
		g = p
		h = ac
		i = s
		j = t
		k = w
		l = u
		n = 3
		goto a
	}
	eD = eC
	goto ap
c1:
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk - 4
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	a5 = jn
	goto c2
c8:
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = 0
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	eB = 4
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD + eB
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = a5
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + eB
	eC = 0
	goto t
c3:
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js - 4
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	ez = jv
	goto c4
c5:
	m.StepsLeft = b - 1
	jw = Fn7561(m, a5, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		goto c8
	}
	eA = jw
	goto c6
c7:
	eC = eA
	goto t
aq:
	m.StepsLeft = b - 1
	jL = Fn8713(m, aF)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		e = a6
		f = G
		g = aF
		h = ac
		i = s
		j = t
		k = w
		l = u
		n = 4
		goto a
	}
	Y = jL
	goto ar
as:
	jO = *(*int32)(unsafe.Add(a, _consts[56]))
	eE = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = eE
	a7 = eE
	a8 = jO
	goto at
au:
	cI = 0
	jQ = m.G1
	if jQ == 2 {
		goto c9
	}
	cJ = a7
	a9 = a8
	ba = 6
	bb = 424
	eF = cI
	eG = cI
da:
	j1 = m.G1
	if j1 == 2 {
		goto db
	}
	cK = cI
dc:
	j8 = m.G1
	if j8 == 0 {
		goto dd
	}
	bc = cJ
	bd = eF
	cM = eG
de:
	kd = m.G1
	eI = 0
	if base.B2i32(kd == eI)|base.B2i32(cK == eI) != 0 {
		goto df
	}
	Z = bc
dg:
	kg = m.G1
	kh = m.G1
	if kh != 0 {
		goto dh
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	if Z&3 != 0 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(Z)))
	if be&31 != 26 {
		goto f
	}
	if be&127002 == 53274 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = be & -131078
	eM = be
	eN = eK
di:
	kj = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	eO = eM
	eP = eN
	eQ = base.B2i32(kj&64 == 0)
dj:
	if eQ != 0 {
		goto dk
	}
	eR = 1
dl:
	if eR != 0 {
		goto dm
	}
dn:
	km = m.G1
	if km == 0 {
		goto do
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	kw = m.G1
	if kw == 1 {
		e = a7
		f = G
		g = Y
		h = a8
		i = s
		j = t
		k = w
		l = u
		n = 5
		goto a
	}
	ad = eX
	goto av
c9:
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT - 24
	jU = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(jU)))
	jV = *(*int32)(unsafe.Add(a, uint32(at)))
	jW = *(*int32)(unsafe.Add(a, uint32(at)+8))
	jX = *(*int32)(unsafe.Add(a, uint32(at)+12))
	jY = *(*int32)(unsafe.Add(a, uint32(at)+16))
	jZ = *(*int32)(unsafe.Add(a, uint32(at)+20))
	j0 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	cJ = jV
	a9 = j0
	ba = jW
	bb = jX
	eF = jY
	eG = jZ
	goto da
v:
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = eW
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr + 4
	ks = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(au))) = eT
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = eU
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = eV
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(au)+20)) = cM
	kt = m.G2
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = kv + 24
	eX = 0
	goto u
db:
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 - 4
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	cK = j7
	goto dc
dd:
	j9 = m.G0
	cL = j9 - 16
	m.G0 = cL
	eH = 12
	ka = *(*int32)(unsafe.Add(a, uint32(cJ+28)))
	kb = *(*int32)(unsafe.Add(a, uint32(ka+eH)))
	kc = *(*int32)(unsafe.Add(a, uint32(kb+328)))
	bc = kc
	bd = cL
	cM = cL + eH
	goto de
df:
	eJ = 1
	m.StepsLeft = b - 1
	ke = Fn5539(m, bc, a9, ba, eJ, bb, cM)
	a = m.M
	b = m.StepsLeft
	kf = m.G1
	if kf == eJ {
		eT = bc
		eU = ba
		eV = bb
		eW = 0
		goto v
	}
	Z = ke
	goto dg
dh:
	eO = ba
	eP = bb
	eQ = a9
	goto dj
f:
	bf = int32(uint32(eK-12) >> 2)
	cN = 127
	ki = base.B2i32(uint32(bf) < uint32(cN))
	if uint32(bf) < uint32(cN) {
		goto dp
	}
	eL = cN
dq:
	*(*int32)(unsafe.Add(a, uint32(Z+8))) = eL<<19 | 1610612736
	eM = ki
	eN = bf
	goto di
dp:
	eL = bf
	goto dq
dk:
	eR = kg
	goto dl
dm:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(cK == 1) != 0 {
		goto dr
	}
ds:
	goto dn
dr:
	m.StepsLeft = b - 1
	Fn5540(m, Z)
	a = m.M
	b = m.StepsLeft
	eS = 1
	kl = m.G1
	if kl == eS {
		eT = Z
		eU = eO
		eV = eP
		eW = eS
		goto v
	}
	goto ds
do:
	m.G0 = bd + 16
	eX = Z
	goto u
aw:
	eY = 0
	base.MemoryFill(m, ad+12, eY, int32(408))
	eZ = c + 96
	base.MemoryFill(m, eZ, eY, int32(90))
	bg = eZ
	goto ax
ay:
	cO = 0
	m.StepsLeft = b - 1
	kz = Fn8697(m, ad, Y, cO, bg, cO, cO)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == 1 {
		e = bg
		f = G
		g = Y
		h = ad
		i = s
		j = t
		k = w
		l = u
		n = 6
		goto a
	}
	bh = kz
	goto az
aA:
	kC = base.B2i32(bh == 0)
	if bh == 0 {
		b8 = kC
		b9 = G
		ca = Y
		aX = ad
		cb = s
		cc = t
		cd = w
		ce = u
		goto d
	}
	bi = c + 96
	goto aB
aC:
	e0 = 0
	kE = m.G1
	if kE == 2 {
		goto dt
	}
	bj = Y
	cQ = e0
	cR = bi
du:
	kM = m.G1
	if kM == 2 {
		goto dv
	}
	cS = e0
dw:
	kT = m.G1
	e1 = 0
	if base.B2i32(kT == e1)|base.B2i32(cS == e1) != 0 {
		goto dx
	}
	cT = bj
dy:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(cS == 1) != 0 {
		goto dz
	}
dA:
	kY = m.G1
	if kY == 0 {
		goto dB
	}
dC:
	k8 = m.G1
	if k8 == 1 {
		e = bi
		f = G
		g = Y
		h = ad
		i = s
		j = t
		k = w
		l = u
		n = 7
		goto a
	}
	goto aD
dt:
	kF = m.G2
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = kH - 12
	kI = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(kI)))
	kJ = *(*int32)(unsafe.Add(a, uint32(cP)))
	kK = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	kL = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	bj = kJ
	cQ = kK
	cR = kL
	goto du
w:
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = e4
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 + 4
	k4 = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = e3
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = cQ
	*(*int32)(unsafe.Add(a, uint32(cU)+8)) = cR
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 + 12
	goto dC
dv:
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP - 4
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	cS = kS
	goto dw
dx:
	m.StepsLeft = b - 1
	kU = Fn8695(m, bj, cQ, cR)
	a = m.M
	b = m.StepsLeft
	kV = m.G1
	if kV == 1 {
		e3 = bj
		e4 = 0
		goto w
	}
	cT = kU
	goto dy
dz:
	m.StepsLeft = b - 1
	Fn5150(m, cT)
	a = m.M
	b = m.StepsLeft
	e2 = 1
	kX = m.G1
	if kX == e2 {
		e3 = cT
		e4 = e2
		goto w
	}
	goto dA
dB:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	bm = e5
	goto aH
aI:
	av = 0
	lc = m.G1
	if lc == 2 {
		goto dD
	}
	bn = av
	e6 = av
	e7 = av
	e8 = av
	e9 = av
dE:
	lm = m.G1
	if lm == 2 {
		goto dF
	}
	bo = av
dG:
	lt = m.G1
	if lt == 0 {
		goto dH
	}
	aH = e6
	aI = e7
	aJ = e8
	bp = e9
dI:
	lx = m.G1
	if lx == 0 {
		goto dJ
	}
	bq = bn
dK:
	ly = m.G1
	fe = 0
	if base.B2i32(ly == fe)|base.B2i32(bo == fe) != 0 {
		goto dL
	}
	aK = aH
dM:
	lB = m.G1
	if lB == 0 {
		goto dN
	}
	aw = bq
	fg = aK
dO:
	lC = m.G1
	if lC == 0 {
		goto dP
	}
	br = fg
dQ:
	lD = m.G1
	if base.B2i32(lD == 0)|base.B2i32(bo == 1) != 0 {
		goto dR
	}
	ax = br
dS:
	lG = m.G1
	if lG == 0 {
		goto dT
	}
	cX = aI
dU:
	lH = m.G1
	if base.B2i32(lH == 0)|base.B2i32(bo == 2) != 0 {
		goto dV
	}
	cY = aw
dW:
	lK = m.G1
	if lK == 0 {
		goto dX
	}
dY:
	fj = ax
dZ:
	lM = m.G1
	if lM == 0 {
		goto d0
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	lW = m.G1
	if lW == 1 {
		e = bk
		f = cV
		g = bm
		h = bl
		i = s
		j = t
		k = w
		l = u
		n = 8
		goto a
	}
	o = fk
	goto aJ
dD:
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf - 20
	lg = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(lg)))
	lh = *(*int32)(unsafe.Add(a, uint32(aG)))
	li = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	lj = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	lk = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	ll = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	bn = lh
	e6 = ll
	e7 = li
	e8 = lj
	e9 = lk
	goto dE
g:
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = c2
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR + 4
	lS = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = cZ
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = c0
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = bp
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV + 20
	fk = 0
	goto x
dF:
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp - 4
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	bo = ls
	goto dG
dH:
	lu = m.G0
	fa = lu - 16
	m.G0 = fa
	fb = bn + 17
	fc = 24
	if uint32(fc) < uint32(fb) {
		goto d1
	}
	cW = fc
d2:
	m.StepsLeft = b - 1
	lv = Fn5695(m, cW)
	a = m.M
	b = m.StepsLeft
	lw = *(*int32)(unsafe.Add(a, _consts[15]))
	aH = base.B2i32(lv == 0)
	aI = cW
	aJ = fa
	bp = lw
	goto dI
d1:
	cW = fb
	goto d2
dJ:
	if aH != 0 {
		aw = bn
		fg = aH
		goto dO
	}
	m.StepsLeft = b - 1
	fd = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = fd
	bq = fd
	goto dK
dL:
	m.StepsLeft = b - 1
	lz = Fn5541(m, bq, bp, 5, aI)
	a = m.M
	b = m.StepsLeft
	lA = m.G1
	if lA == 1 {
		cZ = bq
		c0 = aH
		c1 = aI
		c2 = 0
		goto g
	}
	aK = lz
	goto dM
dN:
	ff = 0
	*(*uint8)(unsafe.Add(a, uint32(aK+16))) = uint8(ff)
	*(*int32)(unsafe.Add(a, uint32(aK+12))) = ff
	fj = aK
	goto dZ
dP:
	m.StepsLeft = b - 1
	fh = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = fh
	br = fh
	goto dQ
dR:
	m.StepsLeft = b - 1
	lE = Fn5541(m, br, bp, 8197, 24)
	a = m.M
	b = m.StepsLeft
	fi = 1
	lF = m.G1
	if lF == fi {
		cZ = aw
		c0 = br
		c1 = aI
		c2 = fi
		goto g
	}
	ax = lE
	goto dS
dT:
	*(*int32)(unsafe.Add(a, uint32(ax+20))) = aw
	*(*int64)(unsafe.Add(a, uint32(ax+12))) = 0
	cX = ax + 16
	goto dU
dV:
	bs = 1
	m.StepsLeft = b - 1
	lI = Fn5743(m, bs, aw, bs, bs)
	a = m.M
	b = m.StepsLeft
	lJ = m.G1
	if lJ == bs {
		cZ = aw
		c0 = ax
		c1 = cX
		c2 = 2
		goto g
	}
	cY = lI
	goto dW
dX:
	*(*int32)(unsafe.Add(a, uint32(cX))) = cY
	lL = 0
	*(*uint8)(unsafe.Add(a, uint32(cY))) = uint8(lL)
	goto dY
d0:
	m.G0 = aJ + 16
	fk = fj
	goto x
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = o
	bt = base.B2i32(as <= 0)
	goto aL
aM:
	if bt != 0 {
		gK = bk
		gL = bt
		gM = bm
		gN = bl
		gO = s
		gP = t
		gQ = u
		goto b2
	}
	c3 = 0
	fl = c3
	fm = c3
	fn = c3
	goto aN
aP:
	m.StepsLeft = b - 1
	fq = Fn3937(m, H, A)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = fq
	bu = fq
	ae = base.B2i32(A == 0)
	goto aQ
aR:
	fr = l1
	goto aS
aT:
	l2 = m.G1
	if base.B2i32(l2 == 0)|base.B2i32(d == 9) != 0 {
		goto d3
	}
	fs = bu
d4:
	l5 = m.G1
	if l5 != 0 {
		goto d5
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	ft = l6
d6:
	bv = ft
	goto aU
d3:
	m.StepsLeft = b - 1
	l3 = Fn9544(m, o, 25165944)
	a = m.M
	b = m.StepsLeft
	l4 = m.G1
	if l4 == 1 {
		e = H
		f = bu
		g = q
		h = A
		i = ae
		j = r
		k = o
		l = B
		n = 9
		goto a
	}
	fs = l3
	goto d4
d5:
	ft = fs
	goto d6
aV:
	m.StepsLeft = b - 1
	l8 = Fn7563(m, bv, 6, 25221400, 25221137)
	a = m.M
	b = m.StepsLeft
	l9 = m.G1
	if l9 == 1 {
		e = H
		f = bv
		g = q
		h = A
		i = ae
		j = r
		k = o
		l = B
		n = 10
		goto a
	}
	bw = l8
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bw
	bx = base.B2i32(bw == 2)
	goto aY
aZ:
	if bx != 0 {
		ai = H
		fK = bx
		x = q
		aj = A
		bE = ae
		y = r
		J = B
		goto bi
	}
	mc = *(*int32)(unsafe.Add(a, uint32(c)+92))
	by = mc
	goto a0
a1:
	fu = 0
	me = m.G1
	if me == 2 {
		goto d7
	}
	bz = by
	fw = fu
d8:
	ml = m.G1
	if ml != 0 {
		goto d9
	}
	c4 = 0
ea:
	mm = m.G1
	mn = m.G1
	if mn == 2 {
		goto eb
	}
	fx = fu
ec:
	if base.B2i32(mm == 0)|base.B2i32(fx == 0) != 0 {
		goto ed
	}
	c5 = bz
ee:
	mw = m.G1
	if mw == 0 {
		goto ef
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	mI = m.G1
	if mI == 1 {
		e = H
		f = by
		g = q
		h = A
		i = ae
		j = r
		k = o
		l = B
		n = 11
		goto a
	}
	C = fA
	goto a2
eg:
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = 0
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD + 4
	mE = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = bz
	*(*int32)(unsafe.Add(a, uint32(fz)+4)) = c4
	mF = m.G2
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = mH + 8
	fA = 0
	goto y
d7:
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh - 8
	mi = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(mi)))
	mj = *(*int32)(unsafe.Add(a, uint32(fv)))
	mk = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	bz = mj
	fw = mk
	goto d8
d9:
	c4 = fw
	goto ea
eb:
	mo = m.G2
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = mq - 4
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	fx = mt
	goto ec
ed:
	m.StepsLeft = b - 1
	mu = Fn4504(m, bz)
	a = m.M
	b = m.StepsLeft
	mv = m.G1
	if mv == 1 {
		goto eg
	}
	c5 = mu
	goto ee
ef:
	if c5 < 0 {
		c6 = c4
		goto z
	}
	fy = c5 & 16777215
	mx = *(*int32)(unsafe.Add(a, _consts[18]))
	if mx <= fy {
		c6 = 0
		goto z
	}
	my = *(*int32)(unsafe.Add(a, uint32(fy<<4)+uint32(_consts[19])))
	c6 = my
z:
	fA = c6
	goto y
a3:
	mK = *(*int32)(unsafe.Add(a, uint32(C+12)))
	bA = base.B2i32(mK != 1)
	goto a4
a5:
	if bA == 0 {
		goto eh
	}
	fD = bA
ei:
	if q == 0 {
		goto ej
	}
	fE = base.B2i32(C == q)
	if C == q {
		O = H
		ah = C
		P = q
		Q = A
		R = fE
		S = r
		T = B
		goto b
	}
	fF = 4
	fG = *(*int32)(unsafe.Add(a, uint32(C+fF)))
	mM = *(*int32)(unsafe.Add(a, uint32(q+fF)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = mM
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = fG
	mN = *(*int32)(unsafe.Add(a, _consts[16]))
	bB = mN
	bC = c + 80
	c7 = fG
	c8 = fE
	goto a6
eh:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(C+71))))
	fC = base.B2i32(fB&1 == 0)
	if fB&1 == 0 {
		af = H
		I = C
		ag = A
		fH = fC
		goto ba
	}
	fD = fC
	goto ei
ej:
	O = H
	ah = C
	P = C
	Q = A
	R = fD
	S = r
	T = B
	goto b
a7:
	m.StepsLeft = b - 1
	Fn4979(m, bB, 25203580, bC)
	a = m.M
	b = m.StepsLeft
	mP = m.G1
	if mP == 1 {
		e = bB
		f = bC
		g = q
		h = c7
		i = c8
		j = r
		k = o
		l = B
		n = 12
		goto a
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if aM == 0 {
		goto ek
	}
	if aM&3 != 0 {
		goto el
	}
	mS = *(*int32)(unsafe.Add(a, uint32(aM)))
	c9 = mS & 65536
	if c9 == 0 {
		goto em
	}
	if r == 0 {
		goto en
	}
	fI = base.B2i32(I != r)
	if I != r {
		g8 = af
		dM = I
		dN = q
		g9 = ag
		dO = fI
		cf = r
		dP = o
		dQ = B
		goto cc
	}
	fJ = fI
	goto bc
ek:
	O = af
	ah = I
	P = q
	Q = ag
	R = aM
	S = r
	T = 1
	goto b
el:
	O = af
	ah = I
	P = q
	Q = ag
	R = aM
	S = r
	T = 1
	goto b
em:
	O = af
	ah = I
	P = q
	Q = ag
	R = c9
	S = r
	T = 1
	goto b
en:
	O = af
	ah = I
	P = q
	Q = ag
	R = c9
	S = I
	T = B
	goto b
bd:
	mU = *(*int32)(unsafe.Add(a, uint32(c)+92))
	bD = mU
	goto be
bf:
	m.StepsLeft = b - 1
	mW = Fn8777(m, bD, -1)
	a = m.M
	b = m.StepsLeft
	mX = m.G1
	if mX == 1 {
		e = O
		f = bD
		g = P
		h = Q
		i = R
		j = S
		k = o
		l = T
		n = 13
		goto a
	}
	da = mW
	goto bg
bj:
	bF = fK
	goto bk
bl:
	db = 0
	m1 = m.G1
	if m1 == 2 {
		goto eo
	}
	bG = bF
	fM = db
ep:
	m8 = m.G1
	if m8 == 2 {
		goto eq
	}
	fN = db
er:
	nf = m.G1
	if nf == 0 {
		goto es
	}
	ak = fM
	fP = db
et:
	ng = m.G1
	if ng == 0 {
		goto eu
	}
ev:
	ni = m.G1
	fQ = 0
	if base.B2i32(ni == fQ)|base.B2i32(fN == fQ) != 0 {
		goto ew
	}
	dc = ak
ex:
	nl = m.G1
	if nl == 0 {
		goto ey
	}
ez:
	fR = dc
eA:
	nm = m.G1
	if nm == 0 {
		goto eB
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	nw = m.G1
	if nw == 1 {
		e = ai
		f = bF
		g = x
		h = aj
		i = bE
		j = y
		k = o
		l = J
		n = 14
		goto a
	}
	fU = fT
	goto bm
eo:
	m2 = m.G2
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = m4 - 8
	m5 = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(m5)))
	m6 = *(*int32)(unsafe.Add(a, uint32(fL)))
	m7 = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	bG = m6
	fM = m7
	goto ep
eC:
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(no))) = 0
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr + 4
	ns = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = bG
	*(*int32)(unsafe.Add(a, uint32(fS)+4)) = ak
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv + 8
	fT = 0
	goto A
eq:
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb - 4
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	fN = ne
	goto er
es:
	fO = *(*int32)(unsafe.Add(a, uint32(bG)))
	ak = fO
	fP = base.B2i32(fO == 0)
	goto et
eu:
	if fP != 0 {
		goto B
	}
	if ak&3 != 0 {
		goto B
	}
	nh = *(*int32)(unsafe.Add(a, uint32(ak)))
	if nh&31 == 5 {
		fR = ak
		goto eA
	}
B:
	goto ev
ew:
	m.StepsLeft = b - 1
	nj = Fn7561(m, ak, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	nk = m.G1
	if nk == 1 {
		goto eC
	}
	dc = nj
	goto ex
ey:
	*(*int32)(unsafe.Add(a, uint32(bG))) = dc
	goto ez
eB:
	fT = fR
	goto A
bn:
	ny = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bH = ny
	goto bo
bp:
	fV = 0
	nA = m.G1
	if nA == 2 {
		goto eD
	}
	bI = bH
	fX = fV
eE:
	nH = m.G1
	if nH != 0 {
		goto eF
	}
	dd = 0
eG:
	nI = m.G1
	nJ = m.G1
	if nJ == 2 {
		goto eH
	}
	fY = fV
eI:
	if base.B2i32(nI == 0)|base.B2i32(fY == 0) != 0 {
		goto eJ
	}
	de = bI
eK:
	nS = m.G1
	if nS == 0 {
		goto eL
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	n4 = m.G1
	if n4 == 1 {
		e = ai
		f = bH
		g = x
		h = aj
		i = bE
		j = y
		k = o
		l = J
		n = 15
		goto a
	}
	D = f1
	goto bq
eM:
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nW))) = 0
	nX = m.G2
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = nZ + 4
	n0 = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = bI
	*(*int32)(unsafe.Add(a, uint32(f0)+4)) = dd
	n1 = m.G2
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(n1))) = n3 + 8
	f1 = 0
	goto C
eD:
	nB = m.G2
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = nD - 8
	nE = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(nE)))
	nF = *(*int32)(unsafe.Add(a, uint32(fW)))
	nG = *(*int32)(unsafe.Add(a, uint32(fW)+4))
	bI = nF
	fX = nG
	goto eE
eF:
	dd = fX
	goto eG
eH:
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM - 4
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	fY = nP
	goto eI
eJ:
	m.StepsLeft = b - 1
	nQ = Fn4504(m, bI)
	a = m.M
	b = m.StepsLeft
	nR = m.G1
	if nR == 1 {
		goto eM
	}
	de = nQ
	goto eK
eL:
	if de < 0 {
		df = dd
		goto D
	}
	fZ = de & 16777215
	nT = *(*int32)(unsafe.Add(a, _consts[18]))
	if nT <= fZ {
		df = 0
		goto D
	}
	nU = *(*int32)(unsafe.Add(a, uint32(fZ<<4)+uint32(_consts[19])))
	df = nU
D:
	f1 = df
	goto C
br:
	n6 = *(*int32)(unsafe.Add(a, uint32(D+12)))
	bJ = base.B2i32(n6 != 1)
	goto bs
bt:
	if bJ == 0 {
		goto eN
	}
	f4 = bJ
eO:
	if x == 0 {
		goto eP
	}
	f5 = base.B2i32(D == x)
	if D == x {
		al = ai
		aN = D
		am = x
		an = aj
		aO = f5
		ao = y
		ap = J
		goto c
	}
	f6 = 4
	f7 = *(*int32)(unsafe.Add(a, uint32(D+f6)))
	n8 = *(*int32)(unsafe.Add(a, uint32(x+f6)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = n8
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f7
	n9 = *(*int32)(unsafe.Add(a, _consts[16]))
	bK = n9
	bL = c + 48
	dg = f7
	dh = f5
	goto bu
eN:
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(D+71))))
	f3 = base.B2i32(f2&1 == 0)
	if f2&1 == 0 {
		ay = ai
		U = D
		az = aj
		f8 = f3
		goto by
	}
	f4 = f3
	goto eO
eP:
	al = ai
	aN = D
	am = D
	an = aj
	aO = f4
	ao = y
	ap = J
	goto c
bv:
	m.StepsLeft = b - 1
	Fn4979(m, bK, 25203580, bL)
	a = m.M
	b = m.StepsLeft
	ob = m.G1
	if ob == 1 {
		e = bK
		f = bL
		g = x
		h = dg
		i = dh
		j = y
		k = o
		l = J
		n = 16
		goto a
	}
	goto bw
bx:
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	oe = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bM = oe
	goto bA
bB:
	m.StepsLeft = b - 1
	og = Fn9433(m, bM)
	a = m.M
	b = m.StepsLeft
	oh = m.G1
	if oh == 1 {
		e = ay
		f = U
		g = x
		h = az
		i = bM
		j = y
		k = o
		l = J
		n = 17
		goto a
	}
	di = og
	goto bC
bD:
	f9 = 0
	dj = base.B2i32(di == f9)
	if dj == f9 {
		goto eQ
	}
	if y == 0 {
		goto eR
	}
	ga = base.B2i32(U != y)
	if U != y {
		hc = ay
		dS = U
		dT = x
		hd = az
		dU = ga
		ci = y
		dV = o
		dW = J
		goto ci
	}
	gb = ga
	goto bE
eQ:
	al = ay
	aN = U
	am = x
	an = az
	aO = dj
	ao = y
	ap = 1
	goto c
eR:
	al = ay
	aN = U
	am = x
	an = az
	aO = dj
	ao = U
	ap = J
	goto c
bF:
	gc = *(*int32)(unsafe.Add(a, uint32(c)+88))
	v = gc
	bN = base.B2i32(gc&255 == 14)
	goto bG
bH:
	if bN != 0 {
		ge = bN
		goto E
	}
	ol = base.B2i32(v == 0)
	if v == 0 {
		dq = ol
		goto F
	}
	gd = v & 3
	if gd != 0 {
		dq = gd
		goto F
	}
	om = *(*int32)(unsafe.Add(a, uint32(v)))
	bO = om&31 - 5
	switch bO {
	case 0:
		aQ = v
		bS = bO
		goto k
	default:
		dq = bO
	case 15:
		ge = bO
		goto E
	}
F:
	dr = dq
	goto bI
E:
	aP = 0
	on = m.G0
	dk = on - 16
	if v == aP {
		goto h
	}
	if v&3 != 0 {
		goto h
	}
	oo = *(*int32)(unsafe.Add(a, uint32(v)))
	if oo&31 != 20 {
		goto h
	}
	op = *(*int32)(unsafe.Add(a, uint32(v+16)))
	dp = op
G:
	aQ = dp
	bS = ge
	goto k
h:
	if 44799 < uint32(v) {
		goto eS
	}
	gf = 8
eT:
	bP = int32(uint32(v) >> (uint(gf) % 32))
	if bP == 0 {
		do = aP
		goto H
	}
	oq = *(*int32)(unsafe.Add(a, _consts[57]))
	if uint32(oq) <= uint32(bP) {
		do = aP
		goto H
	}
	dl = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(dk)+12)) = dl
	gg = dl + 20
	or = int32(*(*uint8)(unsafe.Add(a, uint32(dl+16))))
	if or&1 == 0 {
		goto eU
	}
	dm = gg
eV:
	gh = int32(uint32(bP) >> 9)
	ot = *(*int32)(unsafe.Add(a, uint32(dm)))
	if uint32(ot) <= uint32(gh) {
		bQ = aP
		goto I
	}
	ou = *(*int32)(unsafe.Add(a, uint32(dm+4)))
	dn = *(*int32)(unsafe.Add(a, uint32(ou+gh<<2)))
	if dn == 0 {
		bQ = aP
		goto I
	}
	gi = dn + 20
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(dn+16))))
	if ov&1 == 0 {
		goto eW
	}
	gj = gi
eX:
	bQ = gj + bP&511<<3 + 8
I:
	*(*int32)(unsafe.Add(a, uint32(dk)+8)) = dk + 12
	if bQ == 0 {
		goto eY
	}
	ox = *(*int32)(unsafe.Add(a, uint32(bQ+4)))
	do = ox
H:
	dp = do
	goto G
eS:
	gf = 12
	goto eT
eU:
	os = *(*int32)(unsafe.Add(a, uint32(gg)))
	dm = os
	goto eV
eW:
	ow = *(*int32)(unsafe.Add(a, uint32(gi)))
	gj = ow
	goto eX
eY:
	dp = 0
	goto G
bJ:
	oz = m.G1
	if oz == 2 {
		goto eZ
	}
	bR = v
e0:
	oG = m.G1
	oH = m.G1
	if oH == 2 {
		goto e1
	}
	gk = 0
e2:
	if base.B2i32(oG == 0)|base.B2i32(gk == 0) != 0 {
		goto e3
	}
	gl = bR
e4:
	oQ = m.G1
	if oQ == 0 {
		goto e5
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	o1 = m.G1
	if o1 == 1 {
		e = al
		f = v
		g = am
		h = an
		i = dr
		j = ao
		k = o
		l = ap
		n = 18
		goto a
	}
	gp = gn
	goto bK
eZ:
	oA = m.G2
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = oC - 4
	oD = m.G2
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	bR = oF
	goto e0
e6:
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = 0
	oT = m.G2
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	gm = 4
	*(*int32)(unsafe.Add(a, uint32(oT))) = oV + gm
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oX))) = bR
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 + gm
	gn = 0
	goto J
e1:
	oI = m.G2
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = oK - 4
	oL = m.G2
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	gk = oN
	goto e2
e3:
	m.StepsLeft = b - 1
	oO = Fn7561(m, bR, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	oP = m.G1
	if oP == 1 {
		goto e6
	}
	gl = oO
	goto e4
e5:
	gn = gl
	goto J
bL:
	m.StepsLeft = b - 1
	o3 = Fn8713(m, aQ)
	a = m.M
	b = m.StepsLeft
	o4 = m.G1
	if o4 == 1 {
		e = al
		f = aQ
		g = am
		h = an
		i = bS
		j = ao
		k = o
		l = ap
		n = 19
		goto a
	}
	gq = o3
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = ds
	gr = 0
	bT = base.B2i32(K == gr)
	if bT == gr {
		goto e7
	}
e8:
	dt = bT
	goto bO
e7:
	if L != 0 {
		hg = V
		hh = bT
		cl = K
		dY = aa
		dZ = W
		d0 = z
		d1 = o
		d2 = L
		goto co
	}
	if z != 0 {
		hi = V
		hj = bT
		d3 = K
		hk = aa
		hl = W
		d4 = z
		hm = o
		hn = L
		goto cu
	}
	goto e8
bP:
	if aa != 0 {
		gy = dt
		goto bT
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	bU = o7
	goto bQ
bR:
	o9 = m.G1
	if o9 == 2 {
		goto e9
	}
	du = o
	bV = bU
fa:
	pg = m.G1
	if pg == 2 {
		goto fb
	}
	dv = 0
fc:
	pn = m.G1
	gt = 0
	if base.B2i32(pn == gt)|base.B2i32(dv == gt) != 0 {
		goto fd
	}
	dw = bV
fe:
	pq = m.G1
	if base.B2i32(pq == 0)|base.B2i32(dv == 1) != 0 {
		goto ff
	}
K:
	pC = m.G1
	if pC == 1 {
		e = V
		f = bU
		g = K
		h = aa
		i = W
		j = z
		k = o
		l = L
		n = 20
		goto a
	}
	goto bS
e9:
	pa = m.G2
	pb = m.G2
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	*(*int32)(unsafe.Add(a, uint32(pa))) = pc - 8
	pd = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(pd)))
	pe = *(*int32)(unsafe.Add(a, uint32(gs)))
	pf = *(*int32)(unsafe.Add(a, uint32(gs)+4))
	du = pe
	bV = pf
	goto fa
L:
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = gw
	pv = m.G2
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(pv))) = px + 4
	py = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = du
	*(*int32)(unsafe.Add(a, uint32(gx)+4)) = gv
	pz = m.G2
	pA = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	*(*int32)(unsafe.Add(a, uint32(pz))) = pB + 8
	goto K
fb:
	ph = m.G2
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = pj - 4
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	dv = pm
	goto fc
fd:
	m.StepsLeft = b - 1
	po = Fn4504(m, bV)
	a = m.M
	b = m.StepsLeft
	pp = m.G1
	if pp == 1 {
		gv = bV
		gw = 0
		goto L
	}
	dw = po
	goto fe
ff:
	m.StepsLeft = b - 1
	pr = Fn4536(m, du, dw)
	a = m.M
	b = m.StepsLeft
	gu = 1
	ps = m.G1
	if ps == gu {
		gv = dw
		gw = gu
		goto L
	}
	goto K
bU:
	pE = *(*int32)(unsafe.Add(a, uint32(c)+92))
	bW = pE
	goto bV
bW:
	dx = 0
	pG = m.G1
	if pG == 2 {
		goto fg
	}
	dz = o
	X = bW
	gz = dx
fh:
	pO = m.G1
	if pO == 2 {
		goto fi
	}
	dA = dx
fj:
	pV = m.G1
	if pV == 0 {
		goto fk
	}
	gA = dx
	bX = gz
fl:
	pX = m.G1
	if pX == 0 {
		goto fm
	}
fn:
	pZ = m.G1
	gB = 0
	if base.B2i32(pZ == gB)|base.B2i32(dA == gB) != 0 {
		goto fo
	}
	dC = X
fp:
	p2 = m.G1
	if p2 == 0 {
		goto fq
	}
fr:
	bY = dC
fs:
	p3 = m.G1
	if base.B2i32(p3 == 0)|base.B2i32(dA == 1) != 0 {
		goto ft
	}
	gD = bY
fu:
	p6 = m.G1
	if p6 == 0 {
		goto fv
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	qg = m.G1
	if qg == 1 {
		e = V
		f = bW
		g = K
		h = aa
		i = W
		j = z
		k = o
		l = L
		n = 21
		goto a
	}
	gH = gG
	goto bX
fg:
	pH = m.G2
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pH))) = pJ - 12
	pK = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(pK)))
	pL = *(*int32)(unsafe.Add(a, uint32(dy)))
	pM = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	pN = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	dz = pL
	X = pM
	gz = pN
	goto fh
N:
	p7 = m.G2
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	*(*int32)(unsafe.Add(a, uint32(p8))) = gF
	p9 = m.G2
	qa = m.G2
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	*(*int32)(unsafe.Add(a, uint32(p9))) = qb + 4
	qc = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(qc)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dz
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = gE
	*(*int32)(unsafe.Add(a, uint32(dD)+8)) = bX
	qd = m.G2
	qe = m.G2
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(qd))) = qf + 12
	gG = 0
	goto M
fi:
	pP = m.G2
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = pR - 4
	pS = m.G2
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	dA = pU
	goto fj
fk:
	pW = m.G0
	dB = pW - 16
	m.G0 = dB
	*(*int32)(unsafe.Add(a, uint32(dB)+12)) = X
	gA = base.B2i32(X == 0)
	bX = dB
	goto fl
fm:
	if gA != 0 {
		goto O
	}
	if X&3 != 0 {
		goto O
	}
	pY = *(*int32)(unsafe.Add(a, uint32(X)))
	if pY&31 == 5 {
		bY = X
		goto fs
	}
O:
	goto fn
fo:
	m.StepsLeft = b - 1
	p0 = Fn7561(m, X, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	p1 = m.G1
	if p1 == 1 {
		gE = X
		gF = 0
		goto N
	}
	dC = p0
	goto fp
fq:
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = dC
	goto fr
ft:
	m.StepsLeft = b - 1
	p4 = Fn9545(m, dz, bY)
	a = m.M
	b = m.StepsLeft
	gC = 1
	p5 = m.G1
	if p5 == gC {
		gE = bY
		gF = gC
		goto N
	}
	gD = p4
	goto fu
fv:
	m.G0 = bX + 16
	gG = gD
	goto M
bY:
	bZ = aa + 1
	gI = base.B2i32(as != bZ)
	if as != bZ {
		H = V
		fo = gI
		q = K
		A = bZ
		fp = W
		r = z
		B = L
		goto aO
	}
	b0 = gI
	b1 = bZ
	goto bZ
b0:
	if K != 0 {
		b2 = V
		b3 = b0
		aA = K
		aR = b1
		aS = W
		aT = z
		aU = L
		goto l
	}
	if z != 0 {
		b2 = V
		b3 = b0
		aA = z
		aR = b1
		aS = W
		aT = z
		aU = L
		goto l
	}
	gJ = z
	goto b1
b3:
	qk = *(*int32)(unsafe.Add(a, _consts[25]))
	gR = qk
	goto b4
b5:
	qm = m.G1
	if qm == 2 {
		goto fw
	}
	aV = o
	aW = aA
fx:
	qt = m.G1
	if qt == 2 {
		goto fy
	}
	dE = 0
fz:
	qA = m.G1
	if aW != 0 {
		goto fA
	}
	gT = 1
fB:
	if gT != 0 {
		goto fC
	}
	b4 = aV
fD:
	qF = m.G1
	if qF == 0 {
		goto fE
	}
	dG = aW
fF:
	qH = m.G1
	if base.B2i32(qH == 0)|base.B2i32(dE == 1) != 0 {
		goto fG
	}
	gX = b4
fH:
	qK = m.G1
	if qK == 0 {
		goto fI
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	qU = m.G1
	if qU == 1 {
		e = b2
		f = b3
		g = aA
		h = aR
		i = aS
		j = aT
		k = o
		l = aU
		n = 22
		goto a
	}
	g2 = dH
	goto b6
fw:
	qn = m.G2
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(qn))) = qp - 8
	qq = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(qq)))
	qr = *(*int32)(unsafe.Add(a, uint32(gS)))
	qs = *(*int32)(unsafe.Add(a, uint32(gS)+4))
	aV = qr
	aW = qs
	goto fx
P:
	qL = m.G2
	qM = *(*int32)(unsafe.Add(a, uint32(qL)))
	*(*int32)(unsafe.Add(a, uint32(qM))) = g0
	qN = m.G2
	qO = m.G2
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(qN))) = qP + 4
	qQ = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = gY
	*(*int32)(unsafe.Add(a, uint32(g1)+4)) = gZ
	qR = m.G2
	qS = m.G2
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	*(*int32)(unsafe.Add(a, uint32(qR))) = qT + 8
	dH = 0
	goto i
fy:
	qu = m.G2
	qv = m.G2
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qu))) = qw - 4
	qx = m.G2
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	dE = qz
	goto fz
fA:
	gT = qA
	goto fB
fC:
	qB = m.G1
	gU = 0
	if base.B2i32(qB == gU)|base.B2i32(dE == gU) != 0 {
		goto fJ
	}
	dF = aV
fK:
	qE = m.G1
	if qE == 0 {
		goto fL
	}
	b4 = dF
	goto fD
fJ:
	gV = 0
	m.StepsLeft = b - 1
	qC = Fn4536(m, aV, gV)
	a = m.M
	b = m.StepsLeft
	qD = m.G1
	if qD == 1 {
		gY = aV
		gZ = aW
		g0 = gV
		goto P
	}
	dF = qC
	goto fK
fL:
	dH = dF
	goto i
fE:
	qG = *(*int32)(unsafe.Add(a, uint32(aW+68)))
	dG = qG & 16777215
	goto fF
fG:
	m.StepsLeft = b - 1
	qI = Fn4536(m, b4, dG)
	a = m.M
	b = m.StepsLeft
	gW = 1
	qJ = m.G1
	if qJ == gW {
		gY = b4
		gZ = dG
		g0 = gW
		goto P
	}
	gX = qI
	goto fH
fI:
	dH = gX
	goto i
b7:
	qW = *(*int32)(unsafe.Add(a, _consts[56]))
	b5 = c + 96
	b6 = qW
	goto b8
b9:
	qY = m.G1
	if qY == 2 {
		goto fM
	}
	b7 = 1
	dJ = b5
	dK = b6
fN:
	q6 = m.G1
	q7 = m.G1
	if q7 == 2 {
		goto fO
	}
	g3 = 0
fP:
	if base.B2i32(q6 == 0)|base.B2i32(g3 == 0) != 0 {
		goto fQ
	}
	g5 = b7
fR:
	rg = m.G1
	if rg == 0 {
		goto fS
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	rq = m.G1
	if rq == 1 {
		e = b5
		f = b6
		g = aA
		h = aR
		i = aS
		j = aT
		k = o
		l = aU
		n = 23
		goto a
	}
	g7 = g6
	goto ca
fM:
	qZ = m.G2
	q0 = m.G2
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	*(*int32)(unsafe.Add(a, uint32(qZ))) = q1 - 12
	q2 = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(q2)))
	q3 = *(*int32)(unsafe.Add(a, uint32(dI)))
	q4 = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	q5 = *(*int32)(unsafe.Add(a, uint32(dI)+8))
	b7 = q3
	dJ = q4
	dK = q5
	goto fN
fT:
	rh = m.G2
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	*(*int32)(unsafe.Add(a, uint32(ri))) = g4
	rj = m.G2
	rk = m.G2
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	*(*int32)(unsafe.Add(a, uint32(rj))) = rl + 4
	rm = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(rm)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = b7
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = dJ
	*(*int32)(unsafe.Add(a, uint32(dL)+8)) = dK
	rn = m.G2
	ro = m.G2
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(rn))) = rp + 12
	g6 = 0
	goto Q
fO:
	q8 = m.G2
	q9 = m.G2
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	*(*int32)(unsafe.Add(a, uint32(q8))) = ra - 4
	rb = m.G2
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	g3 = rd
	goto fP
fQ:
	g4 = 0
	m.StepsLeft = b - 1
	re = Fn7551(m, b7, dJ, dK, g4)
	a = m.M
	b = m.StepsLeft
	rf = m.G1
	if rf == 1 {
		goto fT
	}
	g5 = re
	goto fR
fS:
	g6 = g5
	goto Q
cb:
	m.G0 = c + 192
	m.StepsLeft = b
	return aX
cd:
	ha = 4
	hb = *(*int32)(unsafe.Add(a, uint32(dM+ha)))
	rt = *(*int32)(unsafe.Add(a, uint32(cf+ha)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = rt
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = hb
	ru = *(*int32)(unsafe.Add(a, _consts[16]))
	cg = ru
	ch = c - -64
	dR = hb
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn4979(m, cg, 25203580, ch)
	a = m.M
	b = m.StepsLeft
	rw = m.G1
	if rw == 1 {
		e = cg
		f = ch
		g = dN
		h = dR
		i = dO
		j = cf
		k = dP
		l = dQ
		n = 24
		goto a
	}
	goto cg
ch:
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	he = 4
	hf = *(*int32)(unsafe.Add(a, uint32(dS+he)))
	rz = *(*int32)(unsafe.Add(a, uint32(ci+he)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = rz
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = hf
	rA = *(*int32)(unsafe.Add(a, _consts[16]))
	cj = rA
	ck = c + 32
	dX = hf
	goto ck
cl:
	m.StepsLeft = b - 1
	Fn4979(m, cj, 25203580, ck)
	a = m.M
	b = m.StepsLeft
	rC = m.G1
	if rC == 1 {
		e = cj
		f = ck
		g = dT
		h = dX
		i = dU
		j = ci
		k = dV
		l = dW
		n = 25
		goto a
	}
	goto cm
cn:
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	rF = *(*int32)(unsafe.Add(a, uint32(cl+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = rF
	rG = *(*int32)(unsafe.Add(a, _consts[16]))
	cm = rG
	cn = c + 16
	goto cq
cr:
	m.StepsLeft = b - 1
	Fn4979(m, cm, 25205792, cn)
	a = m.M
	b = m.StepsLeft
	rI = m.G1
	if rI == 1 {
		e = cm
		f = cn
		g = cl
		h = dY
		i = dZ
		j = d0
		k = d1
		l = d2
		n = 26
		goto a
	}
	goto cs
ct:
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	ho = 4
	hp = *(*int32)(unsafe.Add(a, uint32(d4+ho)))
	rL = *(*int32)(unsafe.Add(a, uint32(d3+ho)))
	*(*int32)(unsafe.Add(a, uint32(c))) = rL
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = hp
	rM = *(*int32)(unsafe.Add(a, _consts[16]))
	d5 = rM
	hq = hp
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn4979(m, d5, 25203580, c)
	a = m.M
	b = m.StepsLeft
	rO = m.G1
	if rO == 1 {
		e = d5
		f = hj
		g = d3
		h = hq
		i = hl
		j = d4
		k = hm
		l = hn
		n = 27
		goto a
	}
	goto cy
cz:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, fb, fc, fd, fe, ff, s, fg, fh, fi, fj, fk, fl, fm, fn, fo int32
	var fp, fq, fr, fs, d, ad, bp, F, cy, cz, cA, cB, cC, cD, O, P int32
	var Q, ft, fu, fv, fw, fx, fy, fz, f, fA, fB, e, bq, cE, cF, cG int32
	var fC, fD, fE, ae, fF, cH, fG, br, cI, aE, bs, cJ, fH, cK, bt, fI int32
	var fJ, cL, fK, bu, c, G, bv, R, S, T, fL, cM, fM, fN, U, fO int32
	var fP, cN, fQ, fR, fS, fT, fU, cO, fV, fW, aF, cP, fX, fY, bw, fZ int32
	var f0, f1, f2, f3, f4, f5, f6, cQ, f7, f8, cR, f9, ga, gb, gc, gd int32
	var ge, gf, cS, gg, gh, gi, cT, cU, gj, bx, gk, af, gl, gm, ag, gn int32
	var ah, gp, gq, gr, gs, gt, aG, gu, gv, gw, gx, ai, cV, cW, cX, gy int32
	var gz, gA, gB, gC, gD, gE, cY, gF, gG, cZ, c0, c1, c2, gH, c3, c4 int32
	var c5, gI, gJ, gK, by, c6, bz, bA, bB, c7, c8, bC, gL, c9, gM, gN int32
	var gO, gP, gQ, gR, gS, gT, aH, gU, gV, gW, da, gX, bD, gY, B, t int32
	var gZ, aj, aI, db, dc, dd, v, w, x, ak, al, am, C, g0, de, aJ int32
	var V, W, g1, df, g2, g3, dg, g4, g5, dh, g6, g7, g8, aK, g9, di int32
	var ha, hb, hc, hd, he, dj, hf, hg, aL, dk, hh, hi, bE, hj, hk, hl int32
	var hm, hn, ho, hp, hq, dl, hr, hs, dm, ht, hu, hv, hw, hx, hy, hz int32
	var dn, hA, hB, hC, do, hD, dp, hE, hF, hG, hH, hI, bF, hJ, hK, hL int32
	var bG, hM, hN, X, dq, dr, ds, dt, bH, hO, hP, hQ, du, hR, dv, dw int32
	var hS, dx, hT, dy, bI, dz, hU, dA, dB, dC, dD, aM, bJ, H, I, hV int32
	var an, dE, hW, hX, hY, dF, hZ, bK, dG, dH, dI, dJ, aN, aO, h0, bL int32
	var h1, h2, h3, h4, h5, Y, h6, h7, h8, h9, ia, ib, bM, bN, bO, aP int32
	var dK, dL, ic, id, ie, ig, ih, ii, ij, dM, ik, il, bP, dN, bQ, bR int32
	var im, dO, in, io, dP, ip, iq, ir, is, it, iu, iv, Z, iw, ix, iy int32
	var dQ, iz, bS, iA, iB, aa, aQ, dR, dS, iC, dT, aR, dU, dV, dW, iD int32
	var iE, bT, iF, dX, dY, dZ, ao, bU, J, z, iG, d0, iH, iI, bV, iJ int32
	var iK, bW, d1, iL, iM, iN, ap, d2, aS, aT, iO, aU, iP, iQ, iR, iS int32
	var iT, aV, iU, iV, iW, iX, aW, d3, d4, bX, iY, iZ, i0, i1, i2, i3 int32
	var i4, bY, i5, i6, d5, i7, aX, aq, i8, d6, bZ, i9, ja, aY, jb, b0 int32
	var jc, jd, aZ, je, b1, jf, jg, d7, d8, jh, d9, ea, eb, ji, jj, jk int32
	var jl, jm, jn, a0, jo, jp, jq, ec, jr, b2, js, ar, as, at, K, jt int32
	var ed, ee, ef, b3, eg, eh, ju, ei, ej, ek, A, a1, b4, D, jv, jw int32
	var b5, b6, el, jx, jy, b7, jz, em, en, eo, b8, a2, jA, ep, jB, jC int32
	var b9, jD, eq, a3, jE, ca, jF, jG, au, er, cb, a4, cc, jH, a5, jI int32
	var jJ, jK, jL, jM, a6, jN, jO, jP, jQ, a7, es, et, cd, jR, jS, jT int32
	var jU, jV, jW, jX, ce, jY, jZ, eu, j0, a8, av, j1, ev, cf, j2, j3 int32
	var a9, j4, cg, j5, j6, ba, j7, ch, j8, j9, ew, ex, ka, ey, ez, eA int32
	var kb, kc, kd, ke, kf, kg, bb, kh, ki, kj, eB, kk, eC, bc, bd, be int32
	var kl, km, eD, eE, eF, eG, L, aw, ax, ay, az, aA, kn, ko, kp, bf int32
	var kq, ci, kr, eH, cj, ck, eI, ks, aB, kt, ku, bg, kv, kw, eJ, kx int32
	var ky, eK, bh, N, ab, kz, eL, kA, bi, kB, kC, kD, kE, kF, cl, kG int32
	var kH, kI, E, aC, eM, kJ, kK, kL, kM, kN, kO, kP, cm, kQ, ac, kR int32
	var kS, eN, eO, eP, bj, bk, kT, cn, eQ, kU, eR, kV, kW, kX, eS, kY int32
	var co, kZ, bl, bm, k0, eT, k1, k2, eU, eV, eW, k3, k4, k5, k6, k7 int32
	var k8, cp, k9, la, lb, lc, ld, aD, le, bn, lf, lg, lh, cq, li, eX int32
	var lj, cr, cs, eY, eZ, e0, e1, e2, ct, cu, lk, e3, ll, lm, ln, lo int32
	var bo, lp, lq, lr, ls, lt, lu, lv, lw, cv, lx, ly, lz, lA, lB, lC int32
	var lD, e4, lE, e5, lF, cw, lG, e6, e7, lH, lI, lJ, lK, lL, lM, lN int32
	var e8, lO, lP, lQ, lR, lS, lT, lU, e9, lV, lW, cx, lX, lY, lZ, g int32
	var h, i, j, k, l, n, o, p, q, r, l4, l5, l6, l7, l8, l9 int32
	var u, ma, mb, mc int32
	var fa, md int64
	y = 0
	fb = m.G1
	if fb == 2 {
		goto r
	}
	d = l0
	ad = l1
	bp = l2
	F = l3
	cy = y
	cz = y
	cA = y
	cB = y
	cC = y
	cD = y
	O = y
	P = y
	Q = y
s:
	ft = m.G1
	if ft == 2 {
		goto t
	}
	f = y
u:
	fA = m.G1
	if fA == 0 {
		goto v
	}
	c = cy
	G = cz
	bv = cA
	R = cB
	S = cC
	T = cD
w:
	fL = m.G1
	cM = 0
	if base.B2i32(fL == cM)|base.B2i32(f == cM) != 0 {
		goto x
	}
	U = bv
y:
	fO = m.G1
	if fO == 0 {
		goto z
	}
A:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
	bx = U
C:
	gk = m.G1
	if gk != 0 {
		goto D
	}
	af = base.B2i32(bx == 0)
E:
	gl = m.G1
	if gl == 0 {
		goto F
	}
	ag = ad
G:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
	bD = R
I:
	gY = m.G1
	if gY == 0 {
		eE = ag
		eF = G
		eG = af
		L = bD
		aw = S
		ax = T
		ay = O
		az = P
		aA = Q
		goto J
	}
	B = ag
	t = bD
K:
	gZ = m.G1
	if gZ == 0 {
		goto L
	}
	dc = G
	dd = af
	v = O
	w = P
	x = Q
M:
	ak = dc
	al = dd
	am = S
	C = T
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g0 = m.G1
	if g0 == 0 {
		goto N
	}
	aJ = ak
	V = al
	W = am
O:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(f == 3) != 0 {
		goto P
	}
	dg = aJ
Q:
	g4 = m.G1
	if g4 == 0 {
		goto R
	}
	aK = dg
S:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(f == 4) != 0 {
		goto T
	}
	dp = aK
U:
	hE = m.G1
	if hE == 0 {
		goto V
	}
	bF = dp
W:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(f == 5) != 0 {
		goto X
	}
	bG = bF
Y:
	hM = m.G1
	if hM == 0 {
		goto Z
	}
	aM = bG
	bJ = V
	H = W
	I = C
aa:
	hV = m.G1
	if hV == 0 {
		goto ab
	}
	aN = aM
	aO = bJ
ac:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(f == 6) != 0 {
		goto ad
	}
	bS = aN
ae:
	iA = m.G1
	if iA == 0 {
		goto af
	}
	ao = bS
	bU = aO
	J = H
	z = I
ag:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(f == 7) != 0 {
		goto ah
	}
	bV = bU
ai:
	iJ = m.G1
	if iJ == 0 {
		goto aj
	}
	aS = ao
	aT = bV
ak:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(f == 8) != 0 {
		goto al
	}
	b2 = aS
am:
	js = m.G1
	if js == 0 {
		ak = b2
		al = aT
		am = J
		C = z
		goto b
	}
	ar = b2
	as = aT
	at = J
	K = z
c:
	jt = m.G1
	if jt == 0 {
		goto an
	}
	ek = B
	A = ar
	a1 = as
	b4 = t
	D = at
ao:
	jv = m.G1
	if jv == 0 {
		goto ap
	}
	b8 = ek
	a2 = b4
aq:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(f == 9) != 0 {
		goto ar
	}
	b9 = b8
as:
	jD = m.G1
	if jD == 0 {
		goto at
	}
	cb = b9
	a4 = A
	cc = a2
au:
	jH = m.G1
	if base.B2i32(jH == 0)|base.B2i32(f == 10) != 0 {
		goto av
	}
	eC = cb
aw:
	bc = eC
	bd = a4
	be = cc
e:
	kl = m.G1
	if kl == 0 {
		goto ax
	}
	eD = be
ay:
	eE = bc
	eF = bd
	eG = a1
	L = eD
	aw = D
	ax = K
	ay = v
	az = w
	aA = x
J:
	kn = m.G1
	if kn == 0 {
		goto az
	}
	bh = eE
	N = eF
	ab = eG
aA:
	kz = m.G1
	if bh != 0 {
		goto aB
	}
	eL = 1
aC:
	if eL != 0 {
		goto aD
	}
aE:
	ld = m.G1
	if ld != 0 {
		goto aF
	}
	aD = base.B2i32(N&-3 == 0)
aG:
	le = m.G1
	if le == 0 {
		goto aH
	}
	bn = d
aI:
	lf = m.G1
	if base.B2i32(lf == 0)|base.B2i32(f == 12) != 0 {
		goto aJ
	}
	cq = bn
aK:
	li = m.G1
	if li == 0 {
		e2 = cq
		ct = N
		cu = ab
		goto aL
	}
	eX = cq
aM:
	lj = m.G1
	if lj == 0 {
		goto aN
	}
	eZ = eX
	e0 = N
	e1 = ab
aO:
	e2 = eZ
	ct = e0
	cu = e1
aL:
	lk = m.G1
	if lk == 0 {
		goto aP
	}
	bo = e2
aQ:
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(f == 13) != 0 {
		goto aR
	}
aS:
	lU = m.G1
	if lU == 0 {
		goto aT
	}
	e9 = bo
aU:
	lV = m.G1
	if lV == 0 {
		goto aV
	}
	cx = e9
aW:
	lX = m.G1
	if base.B2i32(lX == 0)|base.B2i32(f == 14) != 0 {
		goto aX
	}
aY:
	lZ = m.G1
	if lZ == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 52
	ff = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(s)))
	fh = *(*int32)(unsafe.Add(a, uint32(s)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(s)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(s)+16))
	fk = *(*int32)(unsafe.Add(a, uint32(s)+20))
	fl = *(*int32)(unsafe.Add(a, uint32(s)+24))
	fm = *(*int32)(unsafe.Add(a, uint32(s)+28))
	fn = *(*int32)(unsafe.Add(a, uint32(s)+32))
	fo = *(*int32)(unsafe.Add(a, uint32(s)+36))
	fp = *(*int32)(unsafe.Add(a, uint32(s)+40))
	fq = *(*int32)(unsafe.Add(a, uint32(s)+44))
	fr = *(*int32)(unsafe.Add(a, uint32(s)+48))
	fs = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = fg
	ad = fs
	bp = fh
	F = fi
	cy = fj
	cz = fk
	cA = fl
	cB = fm
	cC = fn
	cD = fo
	O = fp
	P = fq
	Q = fr
	goto s
a:
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = r
	l6 = m.G2
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = l8 + 4
	l9 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = q
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc + 52
	m.StepsLeft = b
	return 0
t:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	f = fz
	goto u
v:
	fB = m.G0
	e = fB - 12400
	m.G0 = e
	bq = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60]))) = bq
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = bq
	cE = *(*int32)(unsafe.Add(a, uint32(bq+28)))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = cE
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = 10
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = cF
	cG = cE + 136
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	*(*uint8)(unsafe.Add(a, uint32(e)+55)) = uint8(fC)
	*(*uint8)(unsafe.Add(a, uint32(cG))) = uint8(cF)
	fD = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 2
	fE = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = fE
	ae = d + 132
	fF = *(*int32)(unsafe.Add(a, _consts[61]))
	fa = *(*int64)(unsafe.Add(a, uint32(fF+192)))
	cH = d + 152
	md = *(*int64)(unsafe.Add(a, uint32(cH)))
	if fa == md {
		goto a0
	}
	*(*int64)(unsafe.Add(a, uint32(cH))) = fa
	*(*int32)(unsafe.Add(a, uint32(d+136))) = ae
	br = ae
a1:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ae
	cI = e + 32
	*(*int32)(unsafe.Add(a, uint32(ae))) = cI
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = br
	*(*int32)(unsafe.Add(a, uint32(br+4))) = cI
	aE = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aE
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 10
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bs
	cJ = 12
	fH = *(*int32)(unsafe.Add(a, uint32(aE+cJ)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = fH
	cK = *(*int32)(unsafe.Add(a, uint32(aE+28)))
	bt = *(*int32)(unsafe.Add(a, uint32(cK+16)))
	fI = *(*int32)(unsafe.Add(a, uint32(bt+44)))
	fJ = *(*int32)(unsafe.Add(a, uint32(cK+cJ)))
	cL = base.B2i32(fI != fJ)
	if cL == bs {
		goto a2
	}
	bu = bs
a3:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bu
	c = e
	G = aE
	bv = bu
	R = fD
	S = cL
	T = bt
	goto w
a0:
	fG = *(*int32)(unsafe.Add(a, uint32(ae)))
	br = fG
	goto a1
a2:
	fK = *(*int32)(unsafe.Add(a, uint32(bt+48)))
	bu = fK
	goto a3
x:
	m.StepsLeft = b - 1
	fM = Fn5715(m, 98328)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		g = d
		h = ad
		i = G
		j = bv
		k = R
		l = S
		n = T
		o = O
		p = P
		q = Q
		r = 0
		goto a
	}
	U = fM
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[62]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	goto A
B:
	cN = 0
	fQ = m.G1
	if fQ == 2 {
		goto a4
	}
	aF = U
	cP = cN
a5:
	fX = m.G0
	fY = m.G1
	if fY != 0 {
		goto a6
	}
	bw = fX
a7:
	fZ = m.G1
	f0 = m.G1
	if f0 == 2 {
		goto a8
	}
	cQ = cN
a9:
	if base.B2i32(fZ == 0)|base.B2i32(cQ == 0) != 0 {
		goto ba
	}
	cR = aF
bb:
	f9 = m.G1
	if f9 == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cU = 1
	gj = m.G1
	if gj == cU {
		g = d
		h = ad
		i = G
		j = U
		k = R
		l = S
		n = T
		o = O
		p = P
		q = Q
		r = cU
		goto a
	}
	bx = cT
	goto C
bd:
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = 0
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 4
	gf = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = aF
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = bw
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 8
	cT = 0
	goto h
a4:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 8
	fU = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(fU)))
	fV = *(*int32)(unsafe.Add(a, uint32(cO)))
	fW = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	aF = fV
	cP = fW
	goto a5
a6:
	bw = cP
	goto a7
a8:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	cQ = f6
	goto a9
ba:
	m.StepsLeft = b - 1
	f7 = Fn12298(m, aF)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		goto bd
	}
	cR = f7
	goto bb
bc:
	m.G0 = bw
	cT = cR
	goto h
D:
	af = bx
	goto E
F:
	if af != 0 {
		B = ad
		t = R
		goto K
	}
	gm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ag = gm
	goto G
H:
	ah = 0
	gp = m.G1
	if gp == 2 {
		goto be
	}
	ai = ag
	cV = ah
	cW = ah
	cX = ah
bf:
	gy = m.G1
	if gy == 2 {
		goto bg
	}
	cY = ah
bh:
	gF = m.G1
	gG = m.G1
	if gG != 0 {
		goto bi
	}
	cZ = 12
	c0 = *(*int32)(unsafe.Add(a, uint32(ai+cZ)))
	c1 = 16
	c2 = c0 + c1
	gH = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(c2))) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(ai+28)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4+c1)))
	gI = *(*int32)(unsafe.Add(a, uint32(c5+44)))
	gJ = *(*int32)(unsafe.Add(a, uint32(c4+cZ)))
	if gI == gJ {
		goto bj
	}
	by = c3
bk:
	c6 = *(*int32)(unsafe.Add(a, uint32(c0+20)))
	bz = gH
	bA = c6
	bB = by
	c7 = base.B2i32(by == c6)
bl:
	if c7 != 0 {
		goto bm
	}
	c8 = 1
bn:
	bC = 0
	gL = m.G1
	if base.B2i32(gL == bC)|base.B2i32(cY == bC) != 0 {
		goto bo
	}
	c9 = bC
bp:
	if c9 != 0 {
		goto bq
	}
br:
	gN = m.G1
	if gN == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	gX = m.G1
	if gX == 1 {
		g = d
		h = ag
		i = G
		j = af
		k = R
		l = S
		n = T
		o = O
		p = P
		q = Q
		r = 2
		goto a
	}
	bD = da
	goto I
be:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 16
	gt = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(gt)))
	gu = *(*int32)(unsafe.Add(a, uint32(aG)))
	gv = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	ai = gu
	cV = gx
	cW = gv
	cX = gw
	goto bf
bt:
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = 0
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 4
	gT = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = ai
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bz
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 16
	da = 0
	goto i
bg:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	cY = gE
	goto bh
bi:
	bz = cV
	bA = cW
	bB = cX
	c7 = ah
	goto bl
bj:
	gK = *(*int32)(unsafe.Add(a, uint32(c5+48)))
	by = gK
	goto bk
bm:
	c8 = gF
	goto bn
bo:
	c9 = c8
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn11382(m, ai, bA, bB)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		goto bt
	}
	goto br
bs:
	da = bz
	goto i
L:
	*(*int32)(unsafe.Add(a, uint32(G+12))) = c + 4
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	aI = base.B2i32(t < aj)
	db = base.B2i32(F&1 == aj)
	dc = aI
	dd = db
	v = db | aI
	w = aI | base.B2i32(F&512 == aj)
	x = base.B2i32(F&2 == aj) | aI
	goto M
N:
	de = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aJ = de
	V = c + 8300
	W = de
	goto O
P:
	df = 0
	m.StepsLeft = b - 1
	g2 = Fn10090(m, aJ, V, df, W, df)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		g = d
		h = B
		i = aJ
		j = V
		k = t
		l = W
		n = C
		o = v
		p = w
		q = x
		r = 3
		goto a
	}
	dg = g2
	goto Q
R:
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dh = 24
	g6 = *(*int32)(unsafe.Add(a, uint32(g5+dh)))
	*(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[63]))) = 0
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7+dh)))
	aK = g8 + 112
	goto S
T:
	di = 0
	ha = m.G1
	if ha == 2 {
		goto bu
	}
	aL = aK
	dk = di
bv:
	hh = m.G0
	hi = m.G1
	if hi != 0 {
		goto bw
	}
	bE = hh
bx:
	hj = m.G1
	hk = m.G1
	if hk == 2 {
		goto by
	}
	dl = di
bz:
	if base.B2i32(hj == 0)|base.B2i32(dl == 0) != 0 {
		goto bA
	}
	dm = aL
bB:
	ht = m.G1
	if ht == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hD = m.G1
	if hD == 1 {
		g = d
		h = B
		i = aK
		j = V
		k = t
		l = W
		n = C
		o = v
		p = w
		q = x
		r = 4
		goto a
	}
	dp = do
	goto U
bD:
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = 0
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 4
	hz = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = aL
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = bE
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 8
	do = 0
	goto j
bu:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 8
	he = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(he)))
	hf = *(*int32)(unsafe.Add(a, uint32(dj)))
	hg = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	aL = hf
	dk = hg
	goto bv
bw:
	bE = dk
	goto bx
by:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 4
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	dl = hq
	goto bz
bA:
	m.StepsLeft = b - 1
	hr = Fn12298(m, aL)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		goto bD
	}
	dm = hr
	goto bB
bC:
	m.G0 = bE
	do = dm
	goto j
V:
	hF = *(*int32)(unsafe.Add(a, uint32(c)+64))
	hG = *(*int32)(unsafe.Add(a, uint32(hF+24)))
	hH = m.G0
	*(*int32)(unsafe.Add(a, uint32(hG+104))) = hH - 4
	hI = 28744564
	*(*int32)(unsafe.Add(a, _consts[21])) = 0
	bF = hI
	goto W
X:
	m.StepsLeft = b - 1
	hK = m.T0[B].(func(*base.Module, int32) int32)(m, bp)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		g = d
		h = B
		i = bF
		j = V
		k = t
		l = W
		n = C
		o = v
		p = w
		q = x
		r = 5
		goto a
	}
	bG = hK
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bG
	hN = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = hN
	X = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(X+192))) = 0
	dq = X + 24
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = X + 12
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	bH = dt + 228
	hO = *(*int32)(unsafe.Add(a, uint32(bH)))
	if dr != hO {
		goto bE
	}
bF:
	*(*int32)(unsafe.Add(a, uint32(bH))) = dr
	hP = *(*int32)(unsafe.Add(a, uint32(dt+244)))
	if hP != 0 {
		goto bG
	}
	dw = bH
bH:
	*(*int32)(unsafe.Add(a, uint32(X+168))) = 0
	hS = *(*int32)(unsafe.Add(a, uint32(ds)))
	dx = hS + 172
	hT = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = hT - 1
	dy = X + 160
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	dz = base.B2i32(bI&3 != 1)
	if dz == 0 {
		goto bI
	}
	dC = bI
	dD = dz
bJ:
	aM = base.B2i32(F == 0)
	bJ = dC
	H = dD
	I = dw
	goto aa
bE:
	*(*int32)(unsafe.Add(a, uint32(X+164))) = 0
	goto bF
bG:
	hQ = *(*int32)(unsafe.Add(a, uint32(dq)))
	du = hQ + 16
	hR = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = hR | 4
	*(*int32)(unsafe.Add(a, uint32(du))) = dv
	dw = dv
	goto bH
bI:
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[60]))))
	dA = hU & 3
	dB = dA | bI&252
	*(*uint8)(unsafe.Add(a, uint32(dy))) = uint8(dB)
	dC = dB
	dD = dA
	goto bJ
ab:
	if aM != 0 {
		ar = aM
		as = bJ
		at = H
		K = I
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+60))
	hW = base.B2i32(dE != -1)
	if dE != -1 {
		ar = hW
		as = an
		at = H
		K = I
		goto c
	}
	hX = base.B2i32(an != 6)
	if an != 6 {
		ar = hX
		as = an
		at = H
		K = I
		goto c
	}
	hY = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(hY+136))))
	hZ = base.B2i32(dF != 1)
	if dF != 1 {
		ar = hZ
		as = an
		at = H
		K = I
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	bK = 0
	if v != 0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))) = t
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60]))) = 1
	dG = c + 8300
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = dG
	if x != 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))) = t
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))) = 1
	dH = c + 4200
bN:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = dH
	if w == 0 {
		goto bO
	}
	dI = bK
bP:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = dI
	dJ = c + 72
	aN = dJ
	aO = dJ
	goto ac
bK:
	dG = bK
	goto bL
bM:
	dH = bK
	goto bN
bO:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 1
	dI = c + 100
	goto bP
ad:
	bL = 0
	h1 = m.G1
	if h1 == 2 {
		goto bQ
	}
	bM = 4647
	bN = aN
	bO = 4648
	aP = aO
	dK = bL
	dL = bL
bR:
	ic = m.G1
	if ic == 2 {
		goto bS
	}
	dM = bL
bT:
	ik = m.G1
	if ik == 0 {
		goto bU
	}
	bQ = dK
	bR = dL
bV:
	im = m.G1
	dO = 0
	if base.B2i32(im == dO)|base.B2i32(dM == dO) != 0 {
		goto bW
	}
	dP = aP
bX:
	ip = m.G1
	if ip == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	iz = m.G1
	if iz == 1 {
		g = d
		h = B
		i = aN
		j = aO
		k = t
		l = H
		n = I
		o = v
		p = w
		q = x
		r = 6
		goto a
	}
	bS = dQ
	goto ae
bQ:
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 - 24
	h5 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(h5)))
	h6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	h7 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	h9 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	ia = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	ib = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	bM = h6
	bN = h7
	bO = h8
	aP = h9
	dK = ib
	dL = ia
	goto bR
bZ:
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = 0
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 4
	iv = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = bM
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = bR
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = bQ
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 24
	dQ = 0
	goto k
bS:
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig - 4
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	dM = ij
	goto bT
bU:
	il = m.G0
	bP = il - 16
	m.G0 = bP
	m.StepsLeft = b - 1
	dN = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = dN
	bQ = dN
	bR = bP
	goto bV
bW:
	m.StepsLeft = b - 1
	in = Fn5193(m, bQ, bM, bN, bO, aP)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		goto bZ
	}
	dP = in
	goto bX
bY:
	m.G0 = bR + 16
	dQ = dP
	goto k
af:
	if bS == -1 {
		goto b0
	}
b1:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aQ = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	dR = *(*int32)(unsafe.Add(a, uint32(aQ+180)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	if dS&8192 != 0 {
		goto b2
	}
	iC = *(*int32)(unsafe.Add(a, uint32(dR+12)))
	dT = iC
b3:
	if dT == 0 {
		goto b4
	}
	dW = aQ + 160
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	iE = iD & 127
	*(*uint8)(unsafe.Add(a, uint32(dW))) = uint8(iE)
	bT = aa + 16
	iF = *(*int32)(unsafe.Add(a, uint32(bT)))
	dX = iF | 2
	*(*int32)(unsafe.Add(a, uint32(bT))) = dX
	dY = bT
	dZ = dX
b5:
	ao = aa
	bU = dY
	J = dZ
	z = aQ
	goto ag
b0:
	iB = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, _consts[21])) = iB
	goto b1
b2:
	dT = int32(uint32(dS)>>15) & 127
	goto b3
b4:
	aR = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	dU = *(*int32)(unsafe.Add(a, uint32(aa+20)))
	dV = base.B2i32(aR&(dU^-1) == 0)
	if aR&(dU^-1) == 0 {
		ak = aa
		al = dV
		am = aR
		C = aQ
		goto b
	}
	dY = dV
	dZ = aR
	goto b5
ah:
	d0 = 1
	m.StepsLeft = b - 1
	iH = Fn9968(m, z, d0)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == d0 {
		g = d
		h = B
		i = ao
		j = bU
		k = t
		l = J
		n = z
		o = v
		p = w
		q = x
		r = 7
		goto a
	}
	bV = iH
	goto ai
aj:
	if bV == 0 {
		goto b6
	}
b7:
	iM = *(*int32)(unsafe.Add(a, uint32(z+248)))
	if iM == 0 {
		goto b8
	}
	ap = 2
b9:
	d2 = base.B2i32(ap == 2)
	if ap == 2 {
		ak = ap
		al = d2
		am = J
		C = z
		goto b
	}
	aS = ap
	aT = d2
	goto ak
b6:
	iK = *(*int32)(unsafe.Add(a, uint32(ao+20)))
	bW = iK ^ -1
	d1 = *(*int32)(unsafe.Add(a, uint32(ao+16)))
	iL = base.B2i32(bW&d1&10 == 0)
	if bW&d1&10 == 0 {
		ak = iL
		al = bW
		am = J
		C = z
		goto b
	}
	goto b7
b8:
	iN = *(*int32)(unsafe.Add(a, uint32(z+244)))
	ap = iN
	goto b9
al:
	aU = 0
	iP = m.G1
	if iP == 2 {
		goto ca
	}
	aW = aS
	d3 = aU
	d4 = aU
	bX = aU
cb:
	iY = m.G1
	if iY == 2 {
		goto cc
	}
	bY = aU
cd:
	i5 = m.G1
	if i5 == 0 {
		goto ce
	}
	aX = d3
	aq = d4
cf:
	i8 = m.G1
	d6 = 0
	if base.B2i32(i8 == d6)|base.B2i32(bY == d6) != 0 {
		goto cg
	}
	aY = aX
ch:
	jb = m.G1
	if jb != 0 {
		goto ci
	}
	b0 = base.B2i32(aY != 10)
cj:
	jc = m.G1
	if jc == 0 {
		goto ck
	}
	aZ = aY
cl:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(bY == 1) != 0 {
		goto cm
	}
	d7 = aZ
cn:
	d8 = d7
co:
	jh = m.G1
	if jh == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	jr = m.G1
	if jr == 1 {
		g = d
		h = B
		i = aS
		j = aT
		k = t
		l = J
		n = z
		o = v
		p = w
		q = x
		r = 8
		goto a
	}
	b2 = ec
	goto am
ca:
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS - 16
	iT = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(iT)))
	iU = *(*int32)(unsafe.Add(a, uint32(aV)))
	iV = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	iW = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	iX = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	aW = iU
	d3 = iX
	d4 = iV
	bX = iW
	goto cb
m:
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = eb
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm + 4
	jn = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = aW
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = d9
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = ea
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + 16
	ec = 0
	goto l
cc:
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 - 4
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	bY = i4
	goto cd
ce:
	i6 = m.G0
	d5 = i6 - 16
	m.G0 = d5
	i7 = *(*int32)(unsafe.Add(a, _consts[67]))
	aX = i7
	aq = d5
	goto cf
cg:
	bZ = 0
	m.StepsLeft = b - 1
	i9 = Fn10952(m, aW, aX, bZ, bZ)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		d9 = aX
		ea = bX
		eb = bZ
		goto m
	}
	aY = i9
	goto ch
ci:
	b0 = bX
	goto cj
ck:
	if b0 != 0 {
		d8 = aY
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = 1
	jd = *(*int32)(unsafe.Add(a, _consts[68]))
	aZ = jd
	goto cl
cm:
	b1 = 1
	m.StepsLeft = b - 1
	jf = Fn10772(m, aW, aZ, b1, aq)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == b1 {
		d9 = aZ
		ea = b0
		eb = b1
		goto m
	}
	d7 = jf
	goto cn
cp:
	m.G0 = aq + 16
	ec = d8
	goto l
an:
	ed = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ee = *(*int32)(unsafe.Add(a, uint32(ed+28)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee+180)))
	b3 = *(*int32)(unsafe.Add(a, uint32(ef)))
	if b3&8192 != 0 {
		goto cq
	}
	eh = ef + 12
	ju = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = eh
	ej = ju
cr:
	ek = ei
	A = ed
	a1 = b3
	b4 = ej
	D = ee
	goto ao
cq:
	eg = int32(uint32(b3) >> 15)
	ei = eg
	ej = eg & 127
	goto cr
ap:
	if b4 == 0 {
		goto cs
	}
	el = D + 160
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	jy = jx & 127
	*(*uint8)(unsafe.Add(a, uint32(el))) = uint8(jy)
	b7 = A + 16
	jz = *(*int32)(unsafe.Add(a, uint32(b7)))
	em = jz | 2
	*(*int32)(unsafe.Add(a, uint32(b7))) = em
	en = em
	eo = b7
ct:
	b8 = en
	a2 = eo
	goto aq
cs:
	jw = *(*int32)(unsafe.Add(a, uint32(A+16)))
	b5 = *(*int32)(unsafe.Add(a, uint32(A+20)))
	b6 = jw & (b5 ^ -1)
	if b6 != 0 {
		en = b6
		eo = b5
		goto ct
	}
	bc = b6
	bd = A
	be = b5
	goto e
ar:
	ep = 1
	m.StepsLeft = b - 1
	jB = Fn9968(m, D, ep)
	a = m.M
	b = m.StepsLeft
	jC = m.G1
	if jC == ep {
		g = d
		h = b8
		i = A
		j = a1
		k = a2
		l = D
		n = K
		o = v
		p = w
		q = x
		r = 9
		goto a
	}
	b9 = jB
	goto as
at:
	if b9 == 0 {
		goto cu
	}
	ca = a2
cv:
	jF = *(*int32)(unsafe.Add(a, uint32(D+248)))
	if jF == 0 {
		goto cw
	}
	au = 2
cx:
	er = base.B2i32(au == 2)
	if au == 2 {
		bc = er
		bd = au
		be = ca
		goto e
	}
	cb = er
	a4 = au
	cc = ca
	goto au
cu:
	eq = *(*int32)(unsafe.Add(a, uint32(A+16)))
	a3 = *(*int32)(unsafe.Add(a, uint32(A+20)))
	jE = base.B2i32(eq&(a3^-1)&10 == 0)
	if eq&(a3^-1)&10 == 0 {
		bc = jE
		bd = A
		be = a3
		goto e
	}
	ca = a3
	goto cv
cw:
	jG = *(*int32)(unsafe.Add(a, uint32(D+244)))
	au = jG
	goto cx
av:
	a5 = 0
	jI = m.G1
	if jI == 2 {
		goto cy
	}
	a7 = a4
	es = a5
	et = a5
	cd = a5
cz:
	jR = m.G1
	if jR == 2 {
		goto cA
	}
	ce = a5
cB:
	jY = m.G1
	if jY == 0 {
		goto cC
	}
	a8 = es
	av = et
cD:
	j1 = m.G1
	ev = 0
	if base.B2i32(j1 == ev)|base.B2i32(ce == ev) != 0 {
		goto cE
	}
	a9 = a8
cF:
	j4 = m.G1
	if j4 != 0 {
		goto cG
	}
	cg = base.B2i32(a9 != 10)
cH:
	j5 = m.G1
	if j5 == 0 {
		goto cI
	}
	ba = a9
cJ:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(ce == 1) != 0 {
		goto cK
	}
	ew = ba
cL:
	ex = ew
cM:
	ka = m.G1
	if ka == 0 {
		goto cN
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	kk = m.G1
	if kk == 1 {
		g = d
		h = cb
		i = a4
		j = a1
		k = cc
		l = D
		n = K
		o = v
		p = w
		q = x
		r = 10
		goto a
	}
	eC = eB
	goto aw
cy:
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL - 16
	jM = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(jM)))
	jN = *(*int32)(unsafe.Add(a, uint32(a6)))
	jO = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	jP = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	jQ = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	a7 = jN
	es = jQ
	et = jO
	cd = jP
	goto cz
o:
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = eA
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 4
	kg = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = a7
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = ey
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = ez
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 16
	eB = 0
	goto n
cA:
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU - 4
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	ce = jX
	goto cB
cC:
	jZ = m.G0
	eu = jZ - 16
	m.G0 = eu
	j0 = *(*int32)(unsafe.Add(a, _consts[67]))
	a8 = j0
	av = eu
	goto cD
cE:
	cf = 0
	m.StepsLeft = b - 1
	j2 = Fn10952(m, a7, a8, cf, cf)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		ey = a8
		ez = cd
		eA = cf
		goto o
	}
	a9 = j2
	goto cF
cG:
	cg = cd
	goto cH
cI:
	if cg != 0 {
		ex = a9
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = 1
	j6 = *(*int32)(unsafe.Add(a, _consts[68]))
	ba = j6
	goto cJ
cK:
	ch = 1
	m.StepsLeft = b - 1
	j8 = Fn10772(m, a7, ba, ch, av)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == ch {
		ey = ba
		ez = cg
		eA = ch
		goto o
	}
	ew = j8
	goto cL
cN:
	m.G0 = av + 16
	eB = ex
	goto n
ax:
	km = *(*int32)(unsafe.Add(a, uint32(c)))
	eD = km
	goto ay
az:
	ko = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(ko+12))) = kp
	bf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	kq = m.G0
	ci = kq - 16
	m.G0 = ci
	if bf == 0 {
		goto f
	}
	kr = *(*int32)(unsafe.Add(a, _consts[61]))
	if kr != 0 {
		goto cO
	}
	m.StepsLeft = b - 1
	Fn12630(m, bf)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = ci + 16
	kw = *(*int32)(unsafe.Add(a, uint32(c)+68))
	eJ = *(*int32)(unsafe.Add(a, uint32(kw+28)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = eJ
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+55)))
	*(*uint8)(unsafe.Add(a, uint32(eJ+136))) = uint8(kx)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	ky = *(*int32)(unsafe.Add(a, uint32(d+144)))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bh = base.B2i32(eK == 2)
	N = ky
	ab = eK
	goto aA
cO:
	eH = *(*int32)(unsafe.Add(a, _consts[69]))
	if eH == 0 {
		goto cP
	}
	aB = eH
cQ:
	if aB == 0 {
		bg = aB
		goto d
	}
	kt = *(*int32)(unsafe.Add(a, _consts[70]))
	if kt != 0 {
		bg = aB
		goto d
	}
	ku = *(*int32)(unsafe.Add(a, uint32(aB+328)))
	m.StepsLeft = b - 1
	Fn5640(m, ku, bf)
	a = m.M
	b = m.StepsLeft
	goto f
d:
	m.StepsLeft = b - 1
	kv = Fn5522(m, bg)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5640(m, kv, bf)
	a = m.M
	b = m.StepsLeft
	goto f
cP:
	m.StepsLeft = b - 1
	cj = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = cj
	ck = 0
	if cj == ck {
		bg = ck
		goto d
	}
	eI = *(*int32)(unsafe.Add(a, uint32(cj+28)))
	if eI == 0 {
		bg = ck
		goto d
	}
	ks = *(*int32)(unsafe.Add(a, uint32(eI+12)))
	aB = ks
	goto cQ
aB:
	eL = kz
	goto aC
aD:
	kA = m.G1
	if base.B2i32(kA == 0)|base.B2i32(f == 11) != 0 {
		goto cR
	}
cS:
	goto aE
cR:
	bi = 0
	kB = m.G1
	if kB == 2 {
		goto cT
	}
	E = ab
	aC = bi
	eM = bi
cU:
	kJ = m.G1
	if kJ == 2 {
		goto cV
	}
	cm = bi
cW:
	kQ = m.G1
	if kQ != 0 {
		goto cX
	}
	ac = base.B2i32(E == 0)
cY:
	kR = m.G1
	if kR == 0 {
		goto cZ
	}
	eP = bi
	bj = aC
	bk = ac
c0:
	kT = m.G1
	if kT == 0 {
		goto c1
	}
c2:
	kU = m.G1
	eR = 0
	if base.B2i32(kU == eR)|base.B2i32(cm == eR) != 0 {
		goto c3
	}
c4:
	kW = m.G1
	if kW == 0 {
		goto c5
	}
c6:
	kX = m.G1
	if kX == 0 {
		goto c7
	}
	bl = bj
	bm = bk
g:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(cm == 1) != 0 {
		goto c8
	}
c9:
	k2 = m.G1
	if k2 == 0 {
		goto da
	}
p:
	lc = m.G1
	if lc == 1 {
		g = d
		h = bh
		i = N
		j = ab
		k = L
		l = aw
		n = ax
		o = ay
		p = az
		q = aA
		r = 11
		goto a
	}
	goto cS
cT:
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE - 12
	kF = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(kF)))
	kG = *(*int32)(unsafe.Add(a, uint32(cl)))
	kH = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	kI = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	E = kG
	aC = kI
	eM = kH
	goto cU
q:
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = eW
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 + 4
	k8 = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = E
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = eV
	*(*int32)(unsafe.Add(a, uint32(cp)+8)) = eU
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb + 12
	goto p
cV:
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM - 4
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	cm = kP
	goto cW
cX:
	ac = eM
	goto cY
cZ:
	if ac != 0 {
		bl = aC
		bm = ac
		goto g
	}
	if E&3 != 0 {
		bl = aC
		bm = ac
		goto g
	}
	kS = *(*int32)(unsafe.Add(a, uint32(E)))
	if kS&31 != 12 {
		bl = aC
		bm = ac
		goto g
	}
	eN = *(*int32)(unsafe.Add(a, uint32(E+16)))
	eO = eN & -2
	eP = eO
	bj = eN
	bk = eO
	goto c0
c1:
	cn = eP
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cn == 27861372 {
		goto c6
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(cn+52)))
	if eQ != 0 {
		cn = eQ
		goto db
	}
	goto c2
c3:
	m.StepsLeft = b - 1
	Fn5019(m, bk, 27861372)
	a = m.M
	b = m.StepsLeft
	kV = m.G1
	if kV == 1 {
		eU = bj
		eV = bk
		eW = 0
		goto q
	}
	goto c4
c5:
	base.Wasm_trap_unreachable()
	for {
	}
c7:
	eS = E + 20
	if bj&1 == 0 {
		goto dc
	}
	co = eS
dd:
	*(*int64)(unsafe.Add(a, uint32(co))) = 8589934594
	kZ = 0
	*(*uint8)(unsafe.Add(a, uint32(co+8))) = uint8(kZ)
	goto p
dc:
	kY = *(*int32)(unsafe.Add(a, uint32(eS)))
	co = kY
	goto dd
c8:
	m.StepsLeft = b - 1
	Fn5020(m, E, 25185410)
	a = m.M
	b = m.StepsLeft
	eT = 1
	k1 = m.G1
	if k1 == eT {
		eU = bl
		eV = bm
		eW = eT
		goto q
	}
	goto c9
da:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	aD = bh
	goto aG
aH:
	if aD != 0 {
		eX = d
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))) = c + 32
	bn = c + 8300
	goto aI
aJ:
	m.StepsLeft = b - 1
	lg = Fn10017(m, N, 4646, bn)
	a = m.M
	b = m.StepsLeft
	lh = m.G1
	if lh == 1 {
		g = bn
		h = aD
		i = N
		j = ab
		k = L
		l = aw
		n = ax
		o = ay
		p = az
		q = aA
		r = 12
		goto a
	}
	cq = lg
	goto aK
aN:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs
	eY = cs + 4
	*(*int32)(unsafe.Add(a, uint32(eY))) = cr
	eZ = eY
	e0 = cr
	e1 = cs
	goto aO
aP:
	if L != 0 {
		lo = *(*int32)(unsafe.Add(a, uint32(c)+68))
		bo = lo
		goto aQ
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ll = base.B2i32(e3 == 73)
	if e3 == 73 {
		e9 = ll
		goto aU
	}
	lm = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, _consts[21])) = lm
	ln = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.G0 = c + 12400
	m.StepsLeft = b
	return ln
aR:
	lq = m.G1
	if lq == 2 {
		goto de
	}
	cv = bo
df:
	lx = m.G1
	if lx == 2 {
		goto dg
	}
	e4 = 0
dh:
	lE = m.G1
	if lE == 0 {
		goto di
	}
	cw = cv
dj:
	lG = m.G1
	e6 = 0
	if base.B2i32(lG == e6)|base.B2i32(e4 == e6) != 0 {
		goto dk
	}
dl:
	lI = m.G1
	if lI == 0 {
		goto dm
	}
dn:
	lT = m.G1
	if lT == 1 {
		g = bo
		h = aD
		i = ct
		j = cu
		k = L
		l = aw
		n = ax
		o = ay
		p = az
		q = aA
		r = 13
		goto a
	}
	goto aS
de:
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt - 4
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	cv = lw
	goto df
do:
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = 0
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	e8 = 4
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN + e8
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = cw
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS + e8
	goto dn
dg:
	ly = m.G2
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = lA - 4
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	e4 = lD
	goto dh
di:
	e5 = *(*int32)(unsafe.Add(a, uint32(cv+12)))
	*(*int32)(unsafe.Add(a, uint32(e5+16))) = L
	lF = *(*int32)(unsafe.Add(a, uint32(e5+8)))
	cw = lF
	goto dj
dk:
	e7 = 1
	m.StepsLeft = b - 1
	Fn12299(m, cw, e7)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == e7 {
		goto do
	}
	goto dl
dm:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	lW = *(*int32)(unsafe.Add(a, _consts[35]))
	cx = lW
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn4979(m, cx, 25374207, 0)
	a = m.M
	b = m.StepsLeft
	lY = m.G1
	if lY == 1 {
		g = cx
		h = aD
		i = ct
		j = cu
		k = L
		l = aw
		n = ax
		o = ay
		p = az
		q = aA
		r = 14
		goto a
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10336(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var az, eo, ep, eq, er, es, X, et, eu, ev, ew, ex, ey, d, p, ck int32
	var cl, cm, o, ez, eA, eB, eC, eD, eE, eF, e, eG, eH, cn, co, O int32
	var b, aA, eI, cp, aO, eJ, cq, cr, eK, eL, aB, eM, eN, cs, eO, aP int32
	var eP, ct, cu, aQ, aR, eQ, eR, eS, aS, P, eT, eU, eV, aT, eW, eX int32
	var eY, cv, aC, eZ, e0, cw, e1, e2, e3, e4, e5, bz, e6, cx, e7, e8 int32
	var e9, fa, fb, fc, fd, cy, fe, cz, ff, aU, fg, cA, cB, fh, fi, E int32
	var fj, cC, cD, cE, fk, cF, fl, fm, fn, fo, fp, fq, fr, bA, fs, ft int32
	var fu, bB, fv, x, fw, bC, fx, fy, cG, fz, fA, r, cH, cI, fB, cJ int32
	var cK, cL, t, bD, fC, bE, fD, fE, fF, fG, fH, bF, fI, fJ, fK, aV int32
	var ag, cM, fL, fM, fN, fO, fP, fQ, fR, cN, fS, fT, cO, ah, fU, cP int32
	var fV, fW, Q, fX, cQ, cR, fY, fZ, bG, cS, aW, bH, aD, bI, cT, cU int32
	var f0, bJ, f1, cV, bK, f2, f3, f4, f5, f6, f7, bL, f8, f9, ga, cW int32
	var gb, aX, gc, gd, aY, ge, cX, gf, gg, ai, gh, Y, cY, gi, cZ, C int32
	var F, G, gj, aj, ak, al, gk, aZ, a0, n, gl, gm, gn, a1, aE, gp int32
	var gq, gr, bM, gs, a2, gt, a3, am, an, gu, gv, gw, aF, gx, gy, gz int32
	var w, c0, c1, gA, c2, aG, a4, gB, gC, gD, gE, c3, bN, gF, gG, c4 int32
	var a5, c5, c6, bO, c7, aH, a6, gH, gI, c8, gJ, gK, gL, gM, gN, bP int32
	var gO, c9, gP, gQ, gR, gS, gT, gU, gV, da, gW, db, gX, a7, gY, dc int32
	var dd, gZ, g0, H, g1, de, df, dg, g2, dh, g3, g4, g5, g6, g7, g8 int32
	var g9, bQ, ha, hb, hc, bR, hd, y, he, bS, hf, hg, di, hh, hi, s int32
	var dj, dk, hj, dl, dm, dn, u, bT, hk, bU, hl, hm, hn, ho, hp, bV int32
	var hq, hr, hs, a8, ao, do, ht, hu, hv, hw, hx, hy, hz, dp, hA, hB int32
	var dq, ap, hC, dr, hD, hE, R, hF, ds, dt, hG, hH, bW, du, a9, bX int32
	var aI, bY, dv, dw, hI, bZ, hJ, dx, b0, hK, hL, hM, hN, hO, hP, b1 int32
	var hQ, hR, hS, dy, hT, ba, hU, hV, bb, hW, dz, hX, hY, aq, hZ, Z int32
	var dA, h0, dB, D, I, J, h1, ar, as, at, h2, bc, aa, ab, h3, h4 int32
	var h5, dC, z, b2, h6, h7, h8, dD, h9, S, dE, dF, v, bd, ia, dG int32
	var dH, dI, b3, ib, b4, ic, id, ie, ig, ih, b5, ii, ij, ik, be, au int32
	var dJ, il, im, in, io, ip, iq, ir, dK, is, it, dL, av, iu, dM, iv int32
	var iw, T, ix, dN, dO, iy, iz, b6, dP, bf, b7, aJ, b8, dQ, dR, iA int32
	var b9, iB, dS, ca, iC, iD, iE, iF, iG, iH, cb, iI, iJ, iK, dT, iL int32
	var bg, iM, iN, bh, iO, dU, iP, iQ, aw, iR, dV, iS, dW, cc, dX, aK int32
	var iT, ax, ay, iU, bi, bj, iV, iW, bk, bl, bm, bn, iX, dY, cd, dZ int32
	var d0, iY, iZ, ce, cf, i0, i1, i2, f, g, h, i, j, k, i3, i4 int32
	var i5, i6, i7, i8, ac, i9, ja, jb int32
	var jc, U, cg, d1, A, d2, jd, je, ad, d3, d4, V, aL, bo, d5, bp int64
	var d6, K, d7, L, d8, jf, d9, bq, ea, jg, eb, ch, ci, jh, ec, br int64
	var bs, ed, B, ee, ji, jj, ae, ef, eg, W, aM, bt, eh, bu, ei, N int64
	var ej, q, ek, bv, bw, el, bx, em, cj, aN, af, jk, jl, by, en, l int64
	az = 0
	eo = m.G1
	if eo == 2 {
		goto w
	}
	d = l0
	p = l1
	ck = az
	cl = az
	cm = az
	U = 0
	o = az
x:
	ez = m.G1
	if ez == 2 {
		goto y
	}
	e = az
z:
	eG = m.G1
	if eG == 0 {
		goto A
	}
	O = ck
	b = cl
	aA = cm
B:
	eI = m.G1
	if eI == 0 {
		goto C
	}
	aO = aA
D:
	eJ = m.G1
	cq = 0
	if base.B2i32(eJ == cq)|base.B2i32(e == cq) != 0 {
		goto E
	}
	aB = aO
F:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(e == 1) != 0 {
		goto G
	}
	aP = O
H:
	eP = m.G1
	if eP == 0 {
		goto I
	}
	cu = aP
J:
	aQ = cu
	aR = aB
K:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(e == 2) != 0 {
		goto L
	}
M:
	eS = m.G1
	if eS == 0 {
		bk = p
		bl = aQ
		bm = aR
		by = U
		bn = o
		goto h
	}
	aS = aQ
	P = aR
o:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(e == 3) != 0 {
		goto N
	}
O:
	eV = m.G1
	if eV != 0 {
		goto P
	}
	aT = b + 168
Q:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(e == 4) != 0 {
		goto R
	}
S:
	eY = m.G1
	if eY == 0 {
		goto T
	}
	aC = aT
	A = U
U:
	eZ = m.G1
	if eZ|aC == 0 {
		goto V
	}
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(e == 5) != 0 {
		goto W
	}
	x = aC
X:
	fw = m.G1
	if fw != 0 {
		goto Y
	}
	bC = base.B2i32(x == 0)
Z:
	fx = m.G1
	if fx == 0 {
		goto aa
	}
	t = x
	bD = bC
ab:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(e == 6) != 0 {
		goto ac
	}
	aX = bD
ad:
	gc = m.G1
	if gc == 0 {
		goto ae
	}
	aY = aX
	aL = A
af:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(e == 7) != 0 {
		goto ag
	}
	ai = aY
ah:
	gh = m.G1
	if gh == 0 {
		goto ai
	}
	C = t
	F = ai
	K = aL
	G = o
b:
	gj = m.G1
	if gj != 0 {
		goto aj
	}
	d7 = base.I64_extend_i32_u(C)
ak:
	aj = C
	ak = F
	L = d7
	al = G
d:
	gk = m.G1
	if gk == 0 {
		goto al
	}
	aZ = aj
	a0 = ak
	n = al
am:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(e == 8) != 0 {
		goto an
	}
ao:
	gn = m.G1
	if gn == 0 {
		goto ap
	}
	a1 = aZ
	aE = a0
	bq = L
aq:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(e == 9) != 0 {
		goto ar
	}
	bM = a1
as:
	gs = m.G1
	if gs != 0 {
		goto at
	}
	a2 = base.B2i32(0 <= bM)
au:
	gt = m.G1
	if gt == 0 {
		goto av
	}
	a3 = p
	am = a2
	an = aE
	ci = bq
aw:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(e == 10) != 0 {
		goto ax
	}
ay:
	gw = m.G1
	if gw == 0 {
		goto az
	}
	aF = a3
	br = ci
aA:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(e == 11) != 0 {
		goto aB
	}
aC:
	gz = m.G1
	if gz == 0 {
		bk = aF
		bl = am
		bm = an
		by = br
		bn = n
		goto h
	}
	w = aF
	c0 = am
	c1 = an
	bs = br
aD:
	gA = m.G1
	if gA == 0 {
		goto aE
	}
	aG = c0
	a4 = c1
aF:
	gB = m.G1
	if gB|a4 == 0 {
		bN = aG >> 1
		goto aG
	}
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(e == 12) != 0 {
		goto aH
	}
	c3 = aG
aI:
	bN = c3
aG:
	gF = m.G1
	if gF == 0 {
		goto aJ
	}
	aH = bN
	a6 = a4
	B = bs
aK:
	gH = m.G1
	if gH|aH == 0 {
		goto aL
	}
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(e == 13) != 0 {
		goto aM
	}
	y = aH
aN:
	he = m.G1
	if he != 0 {
		goto aO
	}
	bS = base.B2i32(y == 0)
aP:
	hf = m.G1
	if hf == 0 {
		goto aQ
	}
	u = y
	bT = bS
aR:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(e == 14) != 0 {
		goto aS
	}
	ba = bT
aT:
	hU = m.G1
	if hU == 0 {
		goto aU
	}
	bb = ba
	aM = B
aV:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(e == 15) != 0 {
		goto aW
	}
	aq = bb
aX:
	hZ = m.G1
	if hZ == 0 {
		goto aY
	}
	D = u
	I = aq
	N = aM
	J = n
c:
	h1 = m.G1
	if h1 != 0 {
		goto aZ
	}
	ej = base.I64_extend_i32_u(D)
a0:
	ar = D
	as = I
	q = ej
	at = J
e:
	h2 = m.G1
	if h2 == 0 {
		goto a1
	}
	bc = ar
	aa = as
	ab = at
a2:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(e == 16) != 0 {
		goto a3
	}
a4:
	h5 = m.G1
	if h5 == 0 {
		goto a5
	}
	z = w
	b2 = bc
a6:
	h6 = m.G1
	if h6 == 0 {
		goto a7
	}
	v = z
	bd = b2
a8:
	ia = m.G1
	if ia == 0 {
		goto a9
	}
	b3 = bd
ba:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(e == 17) != 0 {
		goto bb
	}
	bg = b3
bc:
	iM = m.G1
	if iM == 0 {
		goto bd
	}
	bh = bg
	bv = q
be:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(e == 18) != 0 {
		goto bf
	}
	aw = bh
bg:
	iR = m.G1
	if iR == 0 {
		goto bh
	}
	aK = aw
	aN = bv
g:
	iT = m.G1
	if iT == 0 {
		goto bi
	}
bj:
	ax = v
	ay = aK
	af = aN
f:
	iU = m.G1
	if iU == 0 {
		goto bk
	}
	bi = ax
	bj = ay
bl:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(e == 19) != 0 {
		goto bm
	}
bn:
	bk = bi
	bl = bj
	bm = aa
	by = af
	bn = ab
h:
	iX = m.G1
	if iX == 0 {
		goto bo
	}
	dY = bk
	cd = bl
	dZ = bm
	en = by
	d0 = bn
bp:
	iY = m.G1
	if iY == 0 {
		goto bq
	}
	ce = d
	cf = dY
br:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(e == 20) != 0 {
		goto bs
	}
bt:
	i2 = m.G1
	if i2 == 0 {
		goto bu
	}
	m.StepsLeft = c
	return
w:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 32
	es = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(X)))
	eu = *(*int32)(unsafe.Add(a, uint32(X)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(X)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(X)+16))
	jc = *(*int64)(unsafe.Add(a, uint32(X)+20))
	ex = *(*int32)(unsafe.Add(a, uint32(X)+28))
	ey = *(*int32)(unsafe.Add(a, uint32(X)+4))
	d = et
	p = ey
	ck = eu
	cl = ev
	cm = ew
	U = jc
	o = ex
	goto x
a:
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = k
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 + 4
	i8 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = f
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(ac)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(ac)+28)) = j
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb + 32
	m.StepsLeft = c
	return
y:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	e = eF
	goto z
A:
	eH = m.G0
	cn = eH - 240
	m.G0 = cn
	co = *(*int32)(unsafe.Add(a, uint32(p)))
	O = co
	b = cn
	aA = base.B2i32(co&1 == 0)
	goto B
C:
	if aA != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
		aO = b + 112
		goto D
	}
	cp = base.B2i32(O < 3945)
	if O < 3945 {
		aQ = cp
		aR = aA
		goto K
	}
	aS = cp
	P = aA
	goto o
E:
	cr = 1
	m.StepsLeft = c - 1
	eK = Fn10772(m, 3945, 135, cr, aO)
	a = m.M
	c = m.StepsLeft
	eL = m.G1
	if eL == cr {
		f = d
		g = p
		h = O
		i = aO
		l = U
		j = o
		k = 0
		goto a
	}
	aB = eK
	goto F
G:
	m.StepsLeft = c - 1
	eN = Fn4132(m, aB, 3945, O)
	a = m.M
	c = m.StepsLeft
	cs = 1
	eO = m.G1
	if eO == cs {
		f = d
		g = p
		h = O
		i = aB
		l = U
		j = o
		k = cs
		goto a
	}
	aP = eN
	goto H
I:
	ct = base.B2i32(aP <= 0)
	if aP <= 0 {
		aS = ct
		P = aB
		goto o
	}
	cu = ct
	goto J
L:
	m.StepsLeft = c - 1
	Fn10369(m, d, p)
	a = m.M
	c = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		f = d
		g = p
		h = aQ
		i = aR
		l = U
		j = o
		k = 2
		goto a
	}
	goto M
N:
	m.StepsLeft = c - 1
	Fn10367(m)
	a = m.M
	c = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		f = d
		g = p
		h = aS
		i = P
		l = U
		j = o
		k = 3
		goto a
	}
	goto O
P:
	aT = aS
	goto Q
R:
	m.StepsLeft = c - 1
	Fn10369(m, aT, p)
	a = m.M
	c = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		f = d
		g = p
		h = aT
		i = P
		l = U
		j = o
		k = 4
		goto a
	}
	goto S
T:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cg
	cv = *(*int32)(unsafe.Add(a, _consts[71]))
	if cv != 0 {
		d1 = *(*int64)(unsafe.Add(a, _consts[72]))
		aC = base.B2i32(d1 - -4611686018427387904 < 0)
		A = d1
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = cg
	bk = p
	bl = cv
	bm = P
	by = cg
	bn = o
	goto h
V:
	d2 = 1
	aj = aC
	ak = P
	L = A<<(uint(d2)%64) | d2
	al = o
	goto d
W:
	cw = 0
	e1 = m.G1
	if e1 == 2 {
		goto bv
	}
	ad = A
	cx = cw
	d3 = 0
bw:
	e7 = m.G1
	if e7 == 2 {
		goto bx
	}
	cy = cw
by:
	fe = m.G1
	if fe == 0 {
		goto bz
	}
	aU = cx
	V = d3
bA:
	fg = m.G1
	cA = 0
	if base.B2i32(fg == cA)|base.B2i32(cy == cA) != 0 {
		goto bB
	}
	E = aU
bC:
	fj = m.G1
	if fj == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fv = m.G1
	if fv == 1 {
		f = d
		g = p
		h = aC
		i = P
		l = A
		j = o
		k = 5
		goto a
	}
	x = bB
	goto X
bv:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 20
	e5 = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(e5)))
	jd = *(*int64)(unsafe.Add(a, uint32(bz)))
	je = *(*int64)(unsafe.Add(a, uint32(bz)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	ad = jd
	cx = e6
	d3 = je
	goto bw
bE:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = 0
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int64)(unsafe.Add(a, uint32(bA))) = ad
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(bA)+12)) = V
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 20
	bB = 0
	goto i
bx:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	cy = fd
	goto by
bz:
	if !(uint64(ad+1073741824) <= 2147483647) {
		d4 = ad >> 63
		ff = *(*int32)(unsafe.Add(a, _consts[32]))
		aU = ff
		V = d4 ^ ad - d4
		goto bA
	}
	cz = 1
	bB = base.I32_wrap_i64(ad)<<(uint(cz)%32) | cz
	goto i
bB:
	cB = 1
	m.StepsLeft = c - 1
	fh = Fn4117(m, aU, 2, cB)
	a = m.M
	c = m.StepsLeft
	fi = m.G1
	if fi == cB {
		goto bE
	}
	E = fh
	goto bC
bD:
	cC = *(*int32)(unsafe.Add(a, uint32(E)))
	if cC&16384 != 0 {
		goto bF
	}
	fk = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int64)(unsafe.Add(a, uint32(fk))) = V
	if 4294967296 <= uint64(V) {
		goto bG
	}
	cF = base.B2i32(base.I32_wrap_i64(V) != 0)
bH:
	*(*int32)(unsafe.Add(a, uint32(E+12))) = cF
bI:
	if ad < 0 {
		goto bJ
	}
bK:
	bB = E
	goto i
bF:
	*(*int64)(unsafe.Add(a, uint32(E+12))) = V
	if base.I32_wrap_i64(V) != 0 {
		goto bL
	}
	cD = 0
bM:
	if 4294967296 <= uint64(V) {
		goto bN
	}
	cE = cD
bO:
	*(*int32)(unsafe.Add(a, uint32(E))) = cC&-16744449 | cE
	goto bI
bL:
	cD = 32768
	goto bM
bN:
	cE = 65536
	goto bO
bG:
	cF = 2
	goto bH
bJ:
	fl = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = fl & -8193
	goto bK
Y:
	bC = P
	goto Z
aa:
	if bC != 0 {
		r = x
		goto j
	}
	if x&3 != 0 {
		r = x
		goto j
	}
	fy = *(*int32)(unsafe.Add(a, uint32(x)))
	if fy&31 != 15 {
		r = x
		goto j
	}
	cG = *(*int32)(unsafe.Add(a, uint32(x+16)))
	fz = base.B2i32(cG != 3)
	if cG != 3 {
		C = x
		F = fz
		K = A
		G = o
		goto b
	}
	fA = *(*int32)(unsafe.Add(a, uint32(x+12)))
	r = fA
j:
	cH = 0
	cI = base.B2i32(r&1 == cH)
	if cI == cH {
		goto bP
	}
	fB = base.B2i32(r == 0)
	if r == 0 {
		C = r
		F = fB
		K = A
		G = o
		goto b
	}
	cJ = r & 2
	if cJ != 0 {
		C = r
		F = cJ
		K = A
		G = o
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(r)))
	cL = base.B2i32(cK&31 != 10)
	if cK&31 != 10 {
		C = r
		F = cL
		K = A
		G = o
		goto b
	}
	t = r
	bD = cL
	goto ab
bP:
	aj = r
	ak = cI
	L = base.I64_extend_i32_s(r)
	al = o
	goto d
ac:
	bE = 0
	fD = m.G1
	if fD == 2 {
		goto bQ
	}
	aV = t
	ag = bE
	cM = bE
bR:
	fL = m.G1
	if fL == 2 {
		goto bS
	}
	cN = bE
bT:
	fS = m.G1
	if fS == 0 {
		goto bU
	}
	ah = cM
bV:
	fU = m.G1
	cP = 0
	if base.B2i32(fU == cP)|base.B2i32(cN == cP) != 0 {
		goto bW
	}
	Q = aV
bX:
	fX = m.G1
	if fX == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gb = m.G1
	if gb == 1 {
		f = d
		g = p
		h = t
		i = bD
		l = A
		j = o
		k = 6
		goto a
	}
	aX = cW
	goto ad
bQ:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 12
	fH = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = *(*int32)(unsafe.Add(a, uint32(bF)))
	fJ = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	aV = fI
	ag = fK
	cM = fJ
	goto bR
bZ:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = 0
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 4
	f7 = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = aV
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = ah
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 12
	cW = 0
	goto p
bS:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 4
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	cN = fR
	goto bT
bU:
	fT = m.G0
	cO = fT - 16
	m.G0 = cO
	ah = cO
	goto bV
bW:
	m.StepsLeft = c - 1
	fV = Fn7566(m, aV)
	a = m.M
	c = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		goto bZ
	}
	Q = fV
	goto bX
bY:
	if Q&1 != 0 {
		goto b0
	}
	cR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cR&16384 == 0 {
		goto b1
	}
	bG = Q + 12
	cS = int32(uint32(cR)>>15) & 511
b2:
	aW = bG
	bH = cS<<2 + bG
b3:
	aD = bH
	bI = aW - bH
b4:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(aD) <= uint32(aW) {
		goto b5
	}
	cT = 4
	cU = aD - cT
	f0 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if f0 == 0 {
		aD = cU
		bI = bI + cT
		goto b4
	}
b5:
	if aD == aW {
		goto b6
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aD-4)))
	cV = base.I32_clz(f1)
	if ag != 0 {
		goto b7
	}
b8:
	bK = 0 - (bI + int32(uint32(cV)>>3))
q:
	m.G0 = ah + 16
	cW = bK
	goto p
b0:
	cQ = Q >> 31
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = Q>>1 ^ cQ - cQ
	aW = ah + 12
	bH = ah + 16
	goto b3
b1:
	fY = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	fZ = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	bG = fY
	cS = fZ
	goto b2
b6:
	bJ = 0
	if ag == bJ {
		bK = bJ
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	bK = bJ
	goto q
b7:
	*(*int32)(unsafe.Add(a, uint32(ag))) = cV & 7
	goto b8
ae:
	gd = base.B2i32(8 < uint32(aX))
	if 8 < uint32(aX) {
		C = t
		F = gd
		K = A
		G = o
		goto b
	}
	aY = b + 168
	aL = 1
	goto af
ag:
	cX = 1
	m.StepsLeft = c - 1
	gf = Fn4142(m, t, aY, cX, 8, 0, 64)
	a = m.M
	c = m.StepsLeft
	gg = m.G1
	if gg == cX {
		f = d
		g = p
		h = t
		i = aY
		l = aL
		j = o
		k = 7
		goto a
	}
	ai = gf
	goto ah
ai:
	Y = ai + 1
	switch Y {
	case 0:
		goto b9
	case 1:
		aj = t
		ak = ai
		L = aL
		al = Y
		goto d
	default:
	}
	gi = base.B2i32(ai != 1)
	if ai != 1 {
		C = t
		F = gi
		K = aL
		G = Y
		goto b
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+168))
	cZ = base.B2i32(4611686018427387903 < uint64(bp))
	if 4611686018427387903 < uint64(bp) {
		C = t
		F = cZ
		K = bp
		G = Y
		goto b
	}
	d6 = 1
	aj = t
	ak = cZ
	L = bp<<(uint(d6)%64) | d6
	al = Y
	goto d
b9:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+168))
	cY = base.B2i32(4611686018427387904 < uint64(bo))
	if 4611686018427387904 < uint64(bo) {
		C = t
		F = cY
		K = bo
		G = Y
		goto b
	}
	d5 = 1
	aj = t
	ak = cY
	L = d5 - bo<<(uint(d5)%64)
	al = Y
	goto d
aj:
	d7 = K
	goto ak
al:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	d8 = 2000000001
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d8
	aZ = b + 152
	a0 = b + 104
	n = b + 96
	goto am
an:
	m.StepsLeft = c - 1
	Fn10256(m, aZ, a0, n)
	a = m.M
	c = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		f = d
		g = p
		h = aZ
		i = a0
		l = L
		j = n
		k = 8
		goto a
	}
	goto ao
ap:
	jf = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jf
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d9
	a1 = b + 88
	aE = b + 80
	bq = d9
	goto aq
ar:
	m.StepsLeft = c - 1
	gq = Fn10339(m, a1, aE)
	a = m.M
	c = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		f = d
		g = p
		h = a1
		i = aE
		l = bq
		j = n
		k = 9
		goto a
	}
	bM = gq
	goto as
at:
	a2 = bM
	goto au
av:
	if a2 != 0 {
		w = p
		c0 = a2
		c1 = aE
		bs = bq
		goto aD
	}
	ea = 2000000001
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ea
	jg = int64(*(*int32)(unsafe.Add(a, _consts[71])))
	eb = 1
	ch = jg<<(uint(eb)%64) | eb
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ch
	a3 = b + 144
	am = b + 24
	an = b + 16
	ci = ch
	goto aw
ax:
	m.StepsLeft = c - 1
	Fn10256(m, a3, am, an)
	a = m.M
	c = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		f = d
		g = a3
		h = am
		i = an
		l = ci
		j = n
		k = 10
		goto a
	}
	goto ay
az:
	jh = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jh
	ec = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = ec
	aF = b + 8
	br = ec
	goto aA
aB:
	m.StepsLeft = c - 1
	Fn10257(m, d, aF, b)
	a = m.M
	c = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		f = d
		g = aF
		h = am
		i = an
		l = br
		j = n
		k = 11
		goto a
	}
	goto aC
aE:
	c2 = *(*int32)(unsafe.Add(a, uint32(w)))
	aG = c2
	a4 = base.B2i32(c2&1 == 0)
	goto aF
aH:
	m.StepsLeft = c - 1
	gD = Fn7346(m, aG)
	a = m.M
	c = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		f = d
		g = w
		h = aG
		i = a4
		l = bs
		j = n
		k = 12
		goto a
	}
	c3 = gD
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bN - 1900
	gG = int32(*(*uint16)(unsafe.Add(a, uint32(w+20))))
	c4 = 63
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gG & c4
	a5 = *(*int32)(unsafe.Add(a, uint32(w+16)))
	c5 = 31
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = int32(uint32(a5)>>13) & c5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = int32(uint32(a5)>>18) & c5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = int32(uint32(a5)>>23) & c4
	c6 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = int32(uint32(a5)>>9)&15 - c6
	bO = b + 160
	m.StepsLeft = c - 1
	c7 = Fn10377(m, b+168, c6, bO)
	a = m.M
	c = m.StepsLeft
	if c7 != 0 {
		dY = w
		cd = c7
		dZ = bO
		en = bs
		d0 = n
		goto bp
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+160))
	aH = base.B2i32(ed - -4611686018427387904 < 0)
	a6 = bO
	B = ed
	goto aK
aL:
	ee = 1
	ar = aH
	as = a6
	q = B<<(uint(ee)%64) | ee
	at = n
	goto e
aM:
	c8 = 0
	gJ = m.G1
	if gJ == 2 {
		goto ca
	}
	ae = B
	c9 = c8
	ef = 0
cb:
	gP = m.G1
	if gP == 2 {
		goto cc
	}
	da = c8
cd:
	gW = m.G1
	if gW == 0 {
		goto ce
	}
	a7 = c9
	W = ef
cf:
	gY = m.G1
	dc = 0
	if base.B2i32(gY == dc)|base.B2i32(da == dc) != 0 {
		goto cg
	}
	H = a7
ch:
	g1 = m.G1
	if g1 == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	hd = m.G1
	if hd == 1 {
		f = d
		g = w
		h = aH
		i = a6
		l = B
		j = n
		k = 13
		goto a
	}
	y = bR
	goto aN
ca:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 20
	gN = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(gN)))
	ji = *(*int64)(unsafe.Add(a, uint32(bP)))
	jj = *(*int64)(unsafe.Add(a, uint32(bP)+12))
	gO = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	ae = ji
	c9 = gO
	ef = jj
	goto cb
cj:
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = 0
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 4
	g9 = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int64)(unsafe.Add(a, uint32(bQ))) = ae
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = a7
	*(*int64)(unsafe.Add(a, uint32(bQ)+12)) = W
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 20
	bR = 0
	goto k
cc:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 4
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	da = gV
	goto cd
ce:
	if !(uint64(ae+1073741824) <= 2147483647) {
		eg = ae >> 63
		gX = *(*int32)(unsafe.Add(a, _consts[32]))
		a7 = gX
		W = eg ^ ae - eg
		goto cf
	}
	db = 1
	bR = base.I32_wrap_i64(ae)<<(uint(db)%32) | db
	goto k
cg:
	dd = 1
	m.StepsLeft = c - 1
	gZ = Fn4117(m, a7, 2, dd)
	a = m.M
	c = m.StepsLeft
	g0 = m.G1
	if g0 == dd {
		goto cj
	}
	H = gZ
	goto ch
ci:
	de = *(*int32)(unsafe.Add(a, uint32(H)))
	if de&16384 != 0 {
		goto ck
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(H+16)))
	*(*int64)(unsafe.Add(a, uint32(g2))) = W
	if 4294967296 <= uint64(W) {
		goto cl
	}
	dh = base.B2i32(base.I32_wrap_i64(W) != 0)
cm:
	*(*int32)(unsafe.Add(a, uint32(H+12))) = dh
cn:
	if ae < 0 {
		goto co
	}
cp:
	bR = H
	goto k
ck:
	*(*int64)(unsafe.Add(a, uint32(H+12))) = W
	if base.I32_wrap_i64(W) != 0 {
		goto cq
	}
	df = 0
cr:
	if 4294967296 <= uint64(W) {
		goto cs
	}
	dg = df
ct:
	*(*int32)(unsafe.Add(a, uint32(H))) = de&-16744449 | dg
	goto cn
cq:
	df = 32768
	goto cr
cs:
	dg = 65536
	goto ct
cl:
	dh = 2
	goto cm
co:
	g3 = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = g3 & -8193
	goto cp
aO:
	bS = a6
	goto aP
aQ:
	if bS != 0 {
		s = y
		goto l
	}
	if y&3 != 0 {
		s = y
		goto l
	}
	hg = *(*int32)(unsafe.Add(a, uint32(y)))
	if hg&31 != 15 {
		s = y
		goto l
	}
	di = *(*int32)(unsafe.Add(a, uint32(y+16)))
	hh = base.B2i32(di != 3)
	if di != 3 {
		D = y
		I = hh
		N = B
		J = n
		goto c
	}
	hi = *(*int32)(unsafe.Add(a, uint32(y+12)))
	s = hi
l:
	dj = 0
	dk = base.B2i32(s&1 == dj)
	if dk == dj {
		goto cu
	}
	hj = base.B2i32(s == 0)
	if s == 0 {
		D = s
		I = hj
		N = B
		J = n
		goto c
	}
	dl = s & 2
	if dl != 0 {
		D = s
		I = dl
		N = B
		J = n
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(s)))
	dn = base.B2i32(dm&31 != 10)
	if dm&31 != 10 {
		D = s
		I = dn
		N = B
		J = n
		goto c
	}
	u = s
	bT = dn
	goto aR
cu:
	ar = s
	as = dk
	q = base.I64_extend_i32_s(s)
	at = n
	goto e
aS:
	bU = 0
	hl = m.G1
	if hl == 2 {
		goto cv
	}
	a8 = u
	ao = bU
	do = bU
cw:
	ht = m.G1
	if ht == 2 {
		goto cx
	}
	dp = bU
cy:
	hA = m.G1
	if hA == 0 {
		goto cz
	}
	ap = do
cA:
	hC = m.G1
	dr = 0
	if base.B2i32(hC == dr)|base.B2i32(dp == dr) != 0 {
		goto cB
	}
	R = a8
cC:
	hF = m.G1
	if hF == 0 {
		goto cD
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hT = m.G1
	if hT == 1 {
		f = d
		g = w
		h = u
		i = bT
		l = B
		j = n
		k = 14
		goto a
	}
	ba = dy
	goto aT
cv:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 12
	hp = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(hp)))
	hq = *(*int32)(unsafe.Add(a, uint32(bV)))
	hr = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	hs = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	a8 = hq
	ao = hs
	do = hr
	goto cw
cE:
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = 0
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 4
	hP = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = a8
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = ap
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 12
	dy = 0
	goto r
cx:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 4
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	dp = hz
	goto cy
cz:
	hB = m.G0
	dq = hB - 16
	m.G0 = dq
	ap = dq
	goto cA
cB:
	m.StepsLeft = c - 1
	hD = Fn7566(m, a8)
	a = m.M
	c = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		goto cE
	}
	R = hD
	goto cC
cD:
	if R&1 != 0 {
		goto cF
	}
	dt = *(*int32)(unsafe.Add(a, uint32(R)))
	if dt&16384 == 0 {
		goto cG
	}
	bW = R + 12
	du = int32(uint32(dt)>>15) & 511
cH:
	a9 = bW
	bX = du<<2 + bW
cI:
	aI = bX
	bY = a9 - bX
cJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(aI) <= uint32(a9) {
		goto cK
	}
	dv = 4
	dw = aI - dv
	hI = *(*int32)(unsafe.Add(a, uint32(dw)))
	if hI == 0 {
		aI = dw
		bY = bY + dv
		goto cJ
	}
cK:
	if aI == a9 {
		goto cL
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(aI-4)))
	dx = base.I32_clz(hJ)
	if ao != 0 {
		goto cM
	}
cN:
	b0 = 0 - (bY + int32(uint32(dx)>>3))
s:
	m.G0 = ap + 16
	dy = b0
	goto r
cF:
	ds = R >> 31
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = R>>1 ^ ds - ds
	a9 = ap + 12
	bX = ap + 16
	goto cI
cG:
	hG = *(*int32)(unsafe.Add(a, uint32(R+16)))
	hH = *(*int32)(unsafe.Add(a, uint32(R+12)))
	bW = hG
	du = hH
	goto cH
cL:
	bZ = 0
	if ao == bZ {
		b0 = bZ
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	b0 = bZ
	goto s
cM:
	*(*int32)(unsafe.Add(a, uint32(ao))) = dx & 7
	goto cN
aU:
	hV = base.B2i32(8 < uint32(ba))
	if 8 < uint32(ba) {
		D = u
		I = hV
		N = B
		J = n
		goto c
	}
	bb = b + 232
	aM = 1
	goto aV
aW:
	dz = 1
	m.StepsLeft = c - 1
	hX = Fn4142(m, u, bb, dz, 8, 0, 64)
	a = m.M
	c = m.StepsLeft
	hY = m.G1
	if hY == dz {
		f = d
		g = w
		h = u
		i = bb
		l = aM
		j = n
		k = 15
		goto a
	}
	aq = hX
	goto aX
aY:
	Z = aq + 1
	switch Z {
	case 0:
		goto cO
	case 1:
		ar = u
		as = aq
		q = aM
		at = Z
		goto e
	default:
	}
	h0 = base.B2i32(aq != 1)
	if aq != 1 {
		D = u
		I = h0
		N = aM
		J = Z
		goto c
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+232))
	dB = base.B2i32(4611686018427387903 < uint64(bu))
	if 4611686018427387903 < uint64(bu) {
		D = u
		I = dB
		N = bu
		J = Z
		goto c
	}
	ei = 1
	ar = u
	as = dB
	q = bu<<(uint(ei)%64) | ei
	at = Z
	goto e
cO:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+232))
	dA = base.B2i32(4611686018427387904 < uint64(bt))
	if 4611686018427387904 < uint64(bt) {
		D = u
		I = dA
		N = bt
		J = Z
		goto c
	}
	eh = 1
	ar = u
	as = dA
	q = eh - bt<<(uint(eh)%64)
	at = Z
	goto e
aZ:
	ej = N
	goto a0
a1:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	ek = 2000000001
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ek
	bc = b + 136
	aa = b + 56
	ab = b + 48
	goto a2
a3:
	m.StepsLeft = c - 1
	Fn10256(m, bc, aa, ab)
	a = m.M
	c = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		f = d
		g = w
		h = bc
		i = aa
		l = q
		j = ab
		k = 16
		goto a
	}
	goto a4
a5:
	dC = *(*int32)(unsafe.Add(a, uint32(w+4)))
	z = dC
	b2 = base.B2i32(dC == 0)
	goto a6
a7:
	if b2 != 0 {
		S = z
		goto m
	}
	if z&3 != 0 {
		S = z
		goto m
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if h7&31 != 15 {
		S = z
		goto m
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(z+16)))
	dD = base.B2i32(h8 == 3)
	if dD == 0 {
		goto cP
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(z+12)))
	S = h9
m:
	dE = 0
	dF = base.B2i32(S&1 == dE)
	if dF == dE {
		goto cQ
	}
	v = S
	bd = base.B2i32(S == 0)
	goto a8
cP:
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = base.I64_extend_i32_u(z)
	ax = z
	ay = dD
	af = q
	goto f
cQ:
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = base.I64_extend_i32_s(S)
	ax = S
	ay = dF
	af = q
	goto f
a9:
	if bd != 0 {
		aK = bd
		aN = q
		goto g
	}
	dG = v & 2
	if dG != 0 {
		aK = dG
		aN = q
		goto g
	}
	dH = *(*int32)(unsafe.Add(a, uint32(v)))
	dI = base.B2i32(dH&31 != 10)
	if dH&31 != 10 {
		aK = dI
		aN = q
		goto g
	}
	b3 = dI
	goto ba
bb:
	b4 = 0
	ic = m.G1
	if ic == 2 {
		goto cR
	}
	be = v
	au = b4
	dJ = b4
cS:
	il = m.G1
	if il == 2 {
		goto cT
	}
	dK = b4
cU:
	is = m.G1
	if is == 0 {
		goto cV
	}
	av = dJ
cW:
	iu = m.G1
	dM = 0
	if base.B2i32(iu == dM)|base.B2i32(dK == dM) != 0 {
		goto cX
	}
	T = be
cY:
	ix = m.G1
	if ix == 0 {
		goto cZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	iL = m.G1
	if iL == 1 {
		f = d
		g = v
		h = b3
		i = aa
		l = q
		j = ab
		k = 17
		goto a
	}
	bg = dT
	goto bc
cR:
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig - 12
	ih = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(ih)))
	ii = *(*int32)(unsafe.Add(a, uint32(b5)))
	ij = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	ik = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	be = ii
	au = ik
	dJ = ij
	goto cS
c0:
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = 0
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 4
	iH = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = be
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = av
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 12
	dT = 0
	goto t
cT:
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io - 4
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	dK = ir
	goto cU
cV:
	it = m.G0
	dL = it - 16
	m.G0 = dL
	av = dL
	goto cW
cX:
	m.StepsLeft = c - 1
	iv = Fn7566(m, be)
	a = m.M
	c = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		goto c0
	}
	T = iv
	goto cY
cZ:
	if T&1 != 0 {
		goto c1
	}
	dO = *(*int32)(unsafe.Add(a, uint32(T)))
	if dO&16384 == 0 {
		goto c2
	}
	b6 = T + 12
	dP = int32(uint32(dO)>>15) & 511
c3:
	bf = b6
	b7 = dP<<2 + b6
c4:
	aJ = b7
	b8 = bf - b7
c5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(aJ) <= uint32(bf) {
		goto c6
	}
	dQ = 4
	dR = aJ - dQ
	iA = *(*int32)(unsafe.Add(a, uint32(dR)))
	if iA == 0 {
		aJ = dR
		b8 = b8 + dQ
		goto c5
	}
c6:
	if aJ == bf {
		goto c7
	}
	iB = *(*int32)(unsafe.Add(a, uint32(aJ-4)))
	dS = base.I32_clz(iB)
	if au != 0 {
		goto c8
	}
c9:
	ca = 0 - (b8 + int32(uint32(dS)>>3))
u:
	m.G0 = av + 16
	dT = ca
	goto t
c1:
	dN = T >> 31
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = T>>1 ^ dN - dN
	bf = av + 12
	b7 = av + 16
	goto c4
c2:
	iy = *(*int32)(unsafe.Add(a, uint32(T+16)))
	iz = *(*int32)(unsafe.Add(a, uint32(T+12)))
	b6 = iy
	dP = iz
	goto c3
c7:
	b9 = 0
	if au == b9 {
		ca = b9
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	ca = b9
	goto u
c8:
	*(*int32)(unsafe.Add(a, uint32(au))) = dS & 7
	goto c9
bd:
	iN = base.B2i32(8 < uint32(bg))
	if 8 < uint32(bg) {
		aK = iN
		aN = q
		goto g
	}
	bh = b + 232
	bv = 1
	goto be
bf:
	dU = 1
	m.StepsLeft = c - 1
	iP = Fn4142(m, v, bh, dU, 8, 0, 64)
	a = m.M
	c = m.StepsLeft
	iQ = m.G1
	if iQ == dU {
		f = d
		g = v
		h = bh
		i = aa
		l = bv
		j = ab
		k = 18
		goto a
	}
	aw = iP
	goto bg
bh:
	switch aw + 1 {
	case 0:
		goto da
	case 1:
		dX = aw
		cj = bv
		goto v
	default:
	}
	iS = base.B2i32(aw != 1)
	if aw != 1 {
		cc = iS
		goto n
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+232))
	dW = base.B2i32(4611686018427387903 < uint64(bx))
	if 4611686018427387903 < uint64(bx) {
		cc = dW
		goto n
	}
	em = 1
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bx<<(uint(em)%64) | em
	ax = v
	ay = dW
	af = bx
	goto f
v:
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cj
	ax = v
	ay = dX
	af = cj
	goto f
n:
	dX = cc
	cj = base.I64_extend_i32_u(v)
	goto v
da:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+232))
	dV = base.B2i32(4611686018427387904 < uint64(bw))
	if 4611686018427387904 < uint64(bw) {
		cc = dV
		goto n
	}
	el = 1
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = el - bw<<(uint(el)%64)
	ax = v
	ay = dV
	af = bw
	goto f
bi:
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = base.I64_extend_i32_u(v)
	goto bj
bk:
	jk = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jl
	bi = b + 40
	bj = b + 32
	goto bl
bm:
	m.StepsLeft = c - 1
	Fn10257(m, d, bi, bj)
	a = m.M
	c = m.StepsLeft
	iW = m.G1
	if iW == 1 {
		f = d
		g = bi
		h = bj
		i = aa
		l = af
		j = ab
		k = 19
		goto a
	}
	goto bn
bo:
	m.G0 = b + 240
	m.StepsLeft = c
	return
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cd
	iZ = *(*int32)(unsafe.Add(a, _consts[16]))
	ce = iZ
	cf = b - -64
	goto br
bs:
	m.StepsLeft = c - 1
	Fn4979(m, ce, 25208518, cf)
	a = m.M
	c = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		f = ce
		g = cf
		h = cd
		i = dZ
		l = en
		j = d0
		k = 20
		goto a
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, fD, fE, fF, fG, fH, p, fI, fJ, fK, fL, fM, fN, fO, fP, fQ int32
	var fR, fS, fT, fU, fV, fW, fX, fY, e, k, q, aB, g, b7, dl, dm int32
	var dn, do, b8, dp, dq, dr, ds, dt, du, fZ, f0, f1, f2, f3, f4, f5 int32
	var n, f6, dv, dw, dx, dy, dz, dA, dB, dC, dD, aH, a7, d, c, b9 int32
	var aR, aC, f, o, h, i, f7, a8, dE, dF, ca, cb, a9, f8, cc, ba int32
	var dG, dH, ac, bb, X, w, aS, f9, dI, ga, gb, dJ, gc, cd, aT, Y int32
	var gd, bc, ge, dK, dL, bd, gf, gg, be, ce, gh, dM, gi, gj, gk, gl int32
	var gm, gn, gp, ad, gq, gr, gs, gt, gu, gv, gw, dN, gx, dO, gy, gz int32
	var gA, dP, gB, gC, dQ, dR, gD, gE, gF, gG, gH, gI, dS, gJ, gK, gL int32
	var gM, gN, dT, dU, gO, H, gP, dV, gQ, dW, dX, dY, gR, cf, gS, cg int32
	var gT, ch, aI, ci, dZ, aU, d0, gU, gV, d1, d2, d3, gW, gX, gY, d4 int32
	var gZ, cj, d5, g0, g1, d6, d7, g2, ck, d8, d9, aJ, ae, u, g3, cl int32
	var ea, aV, cm, eb, cn, aK, ec, ed, ee, aW, ef, eg, eh, co, ei, cp int32
	var ej, cq, cr, cs, ct, cu, bf, bg, aL, g4, ek, bh, bi, aX, bj, g5 int32
	var cv, cw, cx, bk, cy, g6, g7, g8, s, aD, aE, Z, cz, cA, aY, bl int32
	var g9, cB, ha, cC, el, cD, em, hb, en, hc, eo, ep, aa, N, O, aZ int32
	var P, hd, eq, he, er, es, j, W, hf, hg, hh, et, hi, cE, af, hj int32
	var bm, hk, hl, hm, bn, hn, eu, ho, hp, hq, hr, hs, ht, hu, ag, hv int32
	var hw, hx, hy, hz, hA, hB, ev, hC, ew, hD, hE, hF, ex, hG, hH, ey int32
	var ez, hI, hJ, hK, hL, hM, hN, eA, hO, hP, hQ, hR, hS, eB, hT, Q int32
	var hU, eC, eD, hV, eE, hW, cF, hX, cG, hY, cH, ab, eF, eG, a0, eH int32
	var eI, a1, eJ, eK, hZ, h0, eL, h1, h2, h3, eM, h4, a2, eN, h5, cI int32
	var eO, eP, h6, h7, eQ, eR, cJ, bo, cK, cL, cM, eS, eT, eU, eV, eW int32
	var eX, eY, a3, aF, x, aM, ah, bp, h8, cN, eZ, a4, cO, e0, cP, aN int32
	var e1, e2, e3, a5, e4, e5, e6, cQ, e7, cR, e8, cS, cT, cU, cV, cW int32
	var bq, br, aO, bs, bt, cX, h9, e9, bu, bv, a6, bw, bx, by, ia, cY int32
	var cZ, c0, bz, c1, c2, c3, ib, ic, id, bA, c4, bB, bC, bD, fa, c5 int32
	var c6, bE, c7, c8, c9, da, bF, db, dc, dd, de, ie, bG, ig, ih, ii int32
	var fb, y, B, R, S, C, T, U, V, v, I, J, D, t, z, K int32
	var A, E, F, ij, df, bH, fc, bI, fd, aP, aG, fe, bJ, ik, il, im int32
	var in, dg, ff, fg, fh, aQ, fi, dh, fj, fk, fl, di, fm, fn, fo, fp int32
	var fq, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, io, fr, ip, iq, ir, is, it, iu, iv, fs, iw, ix, iy int32
	var iz, iA, iB, iC, ft, iD, iE, fu, fv, dj, iF, fw, fx, iG, iH, iI int32
	var iJ, iK, iL, iM, fy, iN, iO, iP, iQ, iR, iS, iT, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, iU, iV int32
	var iW, iX, iY, iZ, r, i0, i1, i2 int32
	var fz, i3, fA, b2, fB, l, fC, b3, b4, dk, L, b5, b6, aA int64
	G = 0
	fz = 0
	fD = m.G1
	if fD == 2 {
		goto o
	}
	e = l0
	k = l1
	q = l2
	aB = l3
	g = l4
	b7 = l5
	dl = G
	dm = G
	dn = G
	do = G
	b8 = G
	dp = G
	dq = G
	dr = G
	ds = G
	dt = G
	du = G
	fA = fz
p:
	fZ = m.G1
	if fZ == 2 {
		goto q
	}
	n = G
r:
	f6 = m.G1
	if f6 == 0 {
		goto s
	}
	aH = b7
	a7 = dl
	d = dm
	c = dn
	b9 = do
	aR = dp
	aC = dq
	f = dr
	o = ds
	h = dt
	i = du
	l = fA
	fC = fz
t:
	f7 = m.G1
	if f7 == 0 {
		goto u
	}
	ac = aH
	bb = a7
	X = b9
	w = b8
	aS = aR
v:
	f9 = m.G1
	dI = 0
	if base.B2i32(f9 == dI)|base.B2i32(n == dI) != 0 {
		goto w
	}
x:
	gb = m.G1
	if gb == 0 {
		goto y
	}
	cd = aB
	aT = bb
	Y = aC
z:
	gd = m.G1
	if gd == 0 {
		goto A
	}
	bc = cd
B:
	ge = m.G1
	if ge == 0 {
		goto C
	}
	be = bc
	ce = aT
D:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(n == 1) != 0 {
		goto E
	}
	H = ac
F:
	gP = m.G1
	if gP == 0 {
		goto G
	}
	d8 = be
	d9 = ce
H:
	aJ = d8
	ae = H
	u = d9
c:
	g3 = m.G1
	if g3 == 0 {
		goto I
	}
	bf = aJ
	bg = ae
	aL = u
J:
	g4 = m.G1
	if g4 == 0 {
		goto K
	}
	bh = bf
	bi = bg
	aX = aL
	bj = aS
L:
	g5 = m.G1
	if g5 == 0 {
		goto M
	}
	cv = q
	cw = bh
	cx = bi
	bk = aX
	cy = bj
N:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(n == 2) != 0 {
		goto O
	}
P:
	g8 = m.G1
	if g8 == 0 {
		goto Q
	}
	s = cv
	aD = cw
	aE = cx
	Z = bk
	cz = X
	cA = w
	aY = cy
	bl = Y
f:
	g9 = m.G1
	if g9 == 0 {
		goto R
	}
	aa = aE
	N = cz
	O = cA
	aZ = aY
	P = bl
S:
	hd = m.G1
	if hd == 0 {
		goto T
	}
	j = d
	W = aZ
U:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(n == 3) != 0 {
		goto V
	}
W:
	hh = m.G1
	if hh == 0 {
		goto X
	}
	cE = aD
	af = Z
Y:
	hj = m.G1
	if hj == 0 {
		goto Z
	}
	bm = cE
aa:
	hk = m.G1
	if hk == 0 {
		goto ab
	}
	bn = bm
ac:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(n == 4) != 0 {
		goto ad
	}
	Q = bn
ae:
	hU = m.G1
	if hU == 0 {
		goto af
	}
	eT = Q
	eU = aa
	eV = af
	eW = N
	eX = O
	eY = W
ag:
	a3 = eT
	aF = eU
	x = eV
	aM = eW
	ah = eX
	bp = eY
d:
	h8 = m.G1
	if h8 == 0 {
		goto ah
	}
	bq = a3
	br = aF
	aO = x
	bs = aM
	bt = ah
	cX = bp
ai:
	h9 = m.G1
	if h9 == 0 {
		goto aj
	}
	bu = bq
	bv = br
	a6 = aO
	bw = bs
	bx = bt
	by = cX
ak:
	ia = m.G1
	if ia == 0 {
		goto al
	}
	cY = s
	cZ = bu
	c0 = bv
	bz = a6
	c1 = bw
	c2 = bx
	c3 = by
am:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(n == 5) != 0 {
		goto an
	}
ao:
	id = m.G1
	if id == 0 {
		goto ap
	}
	bA = e
	c4 = k
	bB = cY
	bC = cZ
	bD = g
	fa = c0
	c5 = bz
	c6 = j
	bE = c
	c7 = c1
	c8 = c2
	c9 = c3
	da = P
	bF = f
	db = n
	dc = o
	dd = h
	de = i
	dk = l
aq:
	ie = m.G1
	if ie != 0 {
		goto ar
	}
	bG = bD ^ 1
as:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(db == 6) != 0 {
		goto at
	}
	fb = c9
au:
	y = bA
	B = c4
	R = bB
	S = bC
	C = bD
	T = bG
	U = c5
	V = c6
	v = bE
	I = c7
	J = c8
	D = fb
	t = da
	z = bF
	K = db
	A = dc
	E = dd
	F = de
	L = dk
a:
	ij = m.G1
	if ij == 0 {
		goto av
	}
	bK = y
	bL = B
	bM = R
	bN = S
	bO = C
	bP = T
	bQ = U
	bR = V
	bS = v
	bT = I
	bU = J
	bV = D
	bW = t
	bX = z
	bY = K
	bZ = A
	b0 = E
	b1 = F
	b6 = L
e:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(bY == 7) != 0 {
		goto aw
	}
ax:
	iT = m.G1
	if iT == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 76
	fH = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = *(*int32)(unsafe.Add(a, uint32(p)))
	fJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(p)+16))
	fM = *(*int32)(unsafe.Add(a, uint32(p)+20))
	fN = *(*int32)(unsafe.Add(a, uint32(p)+24))
	fO = *(*int32)(unsafe.Add(a, uint32(p)+28))
	fP = *(*int32)(unsafe.Add(a, uint32(p)+32))
	fQ = *(*int32)(unsafe.Add(a, uint32(p)+36))
	fR = *(*int32)(unsafe.Add(a, uint32(p)+40))
	fS = *(*int32)(unsafe.Add(a, uint32(p)+44))
	fT = *(*int32)(unsafe.Add(a, uint32(p)+48))
	fU = *(*int32)(unsafe.Add(a, uint32(p)+52))
	fV = *(*int32)(unsafe.Add(a, uint32(p)+56))
	fW = *(*int32)(unsafe.Add(a, uint32(p)+60))
	fX = *(*int32)(unsafe.Add(a, uint32(p)+64))
	i3 = *(*int64)(unsafe.Add(a, uint32(p)+68))
	fY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e = fI
	k = fY
	q = fJ
	aB = fK
	g = fL
	b7 = fM
	dl = fN
	dm = fO
	dn = fP
	do = fQ
	b8 = fS
	dp = fR
	dq = fT
	dr = fU
	ds = fV
	dt = fW
	du = fX
	fA = i3
	goto p
b:
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = az
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 4
	iZ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = ao
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = ap
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = aq
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = ar
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = at
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = as
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = au
	*(*int32)(unsafe.Add(a, uint32(r)+52)) = av
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = aw
	*(*int32)(unsafe.Add(a, uint32(r)+60)) = ax
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = ay
	*(*int64)(unsafe.Add(a, uint32(r)+68)) = aA
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 76
	m.StepsLeft = b
	return 0
q:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	n = f5
	goto r
s:
	dv = b7 & -4
	dw = *(*int32)(unsafe.Add(a, uint32(dv+8)))
	dx = 4
	dy = *(*int32)(unsafe.Add(a, uint32(dw+dx)))
	dz = 16
	dA = dy + dz
	b2 = *(*int64)(unsafe.Add(a, uint32(dA)))
	dB = base.I32_wrap_i64(b2)
	fB = b2 & 1
	dC = *(*int32)(unsafe.Add(a, uint32(k+dx)))
	dD = *(*int32)(unsafe.Add(a, uint32(q+dz)))
	aH = dy
	a7 = dB
	d = int32(uint32(dB) >> 24)
	c = dC - dD<<2
	b9 = dA
	aR = base.B2i32(fB == 0)
	aC = base.I32_wrap_i64(int64(uint64(b2) >> 40))
	f = dw
	o = dv
	h = dC
	i = dD
	l = fB
	fC = b2
	goto t
u:
	if aR != 0 {
		s = q
		aD = aB
		aE = aH
		Z = a7
		cz = b9
		cA = b8
		aY = aR
		bl = aC
		goto f
	}
	a8 = base.I32_wrap_i64(int64(uint64(fC) >> 8))
	dE = a8 & 24958
	if dE != 0 {
		s = q
		aD = aB
		aE = aH
		Z = a7
		cz = dE
		cA = a8
		aY = aR
		bl = aC
		goto f
	}
	dF = 8
	ca = *(*int32)(unsafe.Add(a, uint32(e+dF)))
	cb = 28
	a9 = ca - cb
	f8 = *(*int32)(unsafe.Add(a, uint32(aH+dF)))
	cc = 2
	ba = c + f8<<(uint(cc)%32)
	dG = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	dH = base.B2i32(uint32(a9) <= uint32(ba+dG<<(uint(cc)%32)+cb))
	if uint32(a9) <= uint32(ba+dG<<(uint(cc)%32)+cb) {
		bK = e
		bL = k
		bM = q
		bN = aB
		bO = g
		bP = dH
		bQ = ca
		bR = d
		bS = c
		bT = a9
		bU = a8
		bV = ba
		bW = aC
		bX = f
		bY = n
		bZ = o
		b0 = h
		b1 = i
		b6 = l
		goto e
	}
	ac = dH
	bb = ca
	X = a9
	w = a8
	aS = ba
	goto v
w:
	m.StepsLeft = b - 1
	Fn11150(m, bb, q, aB, d)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		ai = e
		aj = k
		ak = q
		al = aB
		am = g
		an = ac
		ao = bb
		ap = d
		aq = c
		ar = X
		as = w
		at = aS
		au = aC
		av = f
		aw = o
		ax = h
		ay = i
		aA = l
		az = 0
		goto b
	}
	goto x
y:
	dJ = q + 16
	gc = *(*int32)(unsafe.Add(a, uint32(dJ)))
	cd = dJ
	aT = gc
	Y = aC & 255
	goto z
A:
	if g != 0 {
		bf = cd
		bg = ac
		aL = aT
		goto J
	}
	bc = base.B2i32(aT != 1)
	goto B
C:
	if bc != 0 {
		aJ = bc
		ae = ac
		u = aT
		goto c
	}
	dK = 0
	dL = base.B2i32(w&128 == dK)
	if dL == dK {
		goto az
	}
	bd = 1
	gf = base.B2i32(w&bd == 0)
	if w&bd == 0 {
		aJ = gf
		ae = ac
		u = bd
		goto c
	}
	gg = *(*int32)(unsafe.Add(a, uint32(c)))
	be = gg
	ce = bd
	goto D
az:
	aJ = dL
	ae = ac
	u = 1
	goto c
E:
	dM = 0
	gi = m.G1
	if gi == 2 {
		goto aA
	}
	ad = be
aB:
	gq = m.G1
	if gq == 2 {
		goto aC
	}
	dN = dM
aD:
	gx = m.G1
	if gx != 0 {
		goto aE
	}
	dO = base.B2i32(ad == 0)
aF:
	gy = m.G1
	if gy == 0 {
		goto aG
	}
aH:
	gA = m.G1
	dP = 0
	if base.B2i32(gA == dP)|base.B2i32(dN == dP) != 0 {
		goto aI
	}
	dQ = ad
aJ:
	dR = dQ
aK:
	gD = m.G1
	if gD == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dU = 1
	gO = m.G1
	if gO == dU {
		ai = e
		aj = k
		ak = q
		al = be
		am = g
		an = ac
		ao = ce
		ap = d
		aq = c
		ar = X
		as = w
		at = aS
		au = Y
		av = f
		aw = o
		ax = h
		ay = i
		aA = l
		az = dU
		goto b
	}
	H = dT
	goto F
aA:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 4
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	ad = gp
	goto aB
aM:
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = 0
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	dS = 4
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + dS
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = ad
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + dS
	dT = 0
	goto g
aC:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 4
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	dN = gw
	goto aD
aE:
	dO = dM
	goto aF
aG:
	if dO != 0 {
		goto h
	}
	if ad&3 != 0 {
		goto h
	}
	gz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if gz&31 == 7 {
		dR = ad
		goto aK
	}
h:
	goto aH
aI:
	m.StepsLeft = b - 1
	gB = Fn7564(m, ad, 7, 25170061, 3361)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		goto aM
	}
	dQ = gB
	goto aJ
aL:
	dT = dR
	goto g
G:
	if H == 2 {
		goto aN
	}
	dW = q + 16
	dX = 0
	dY = *(*int32)(unsafe.Add(a, uint32(H)))
	if dY&8192 != 0 {
		goto aO
	}
	gR = *(*int32)(unsafe.Add(a, uint32(H+12)))
	cf = gR
aP:
	gS = *(*int32)(unsafe.Add(a, uint32(f+4)))
	cg = *(*int32)(unsafe.Add(a, uint32(gS+16)))
	if cg&1 == 0 {
		goto aQ
	}
	ch = int32(uint32(cg) >> 24)
aR:
	if cf < ch {
		goto aS
	}
	aI = ch
aT:
	if aI <= 0 {
		goto aU
	}
	ci = H + 12
	if aI != 1 {
		goto aV
	}
	d5 = dX
aW:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if g0&32 == 0 {
		goto aX
	}
	d6 = ci
aY:
	d7 = d5 << 2
	g2 = *(*int32)(unsafe.Add(a, uint32(d7+d6)))
	*(*int32)(unsafe.Add(a, uint32(c+d7))) = g2
aZ:
	ck = aI
a0:
	*(*int32)(unsafe.Add(a, uint32(dW))) = ck
	d8 = dW
	d9 = ck
	goto H
aN:
	dV = q + 16
	gQ = *(*int32)(unsafe.Add(a, uint32(dV)))
	aJ = dV
	ae = H
	u = gQ
	goto c
aO:
	cf = int32(uint32(dY)>>15) & 127
	goto aP
aQ:
	gT = *(*int32)(unsafe.Add(a, uint32(cg+8)))
	ch = gT
	goto aR
aS:
	aI = cf
	goto aT
aU:
	ck = 0
	goto a0
aV:
	dZ = H + 20
	aU = 4
	d0 = dX
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if gU&32 == 0 {
		goto a2
	}
	d1 = ci
a3:
	d2 = c + aU
	d3 = 4
	gW = *(*int32)(unsafe.Add(a, uint32(d1+aU-d3)))
	*(*int32)(unsafe.Add(a, uint32(d2-d3))) = gW
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if gX&32 == 0 {
		goto a4
	}
	d4 = ci
a5:
	gZ = *(*int32)(unsafe.Add(a, uint32(d4+aU)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = gZ
	cj = d0 + 2
	if aI&2147483646 != cj {
		aU = aU + 8
		d0 = cj
		goto a1
	}
	if aI&1 == 0 {
		goto aZ
	}
	d5 = cj
	goto aW
a2:
	gV = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = gV
	goto a3
a4:
	gY = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d4 = gY
	goto a5
aX:
	g1 = *(*int32)(unsafe.Add(a, uint32(H+20)))
	d6 = g1
	goto aY
I:
	cl = 0
	if u == d {
		y = e
		B = k
		R = q
		S = aJ
		C = g
		T = ae
		U = u
		V = d
		v = c
		I = X
		J = w
		D = cl
		t = Y
		z = f
		K = n
		A = o
		E = h
		F = i
		L = l
		goto a
	}
	ea = base.B2i32(d <= u)
	if d <= u {
		bh = ea
		bi = ae
		aX = u
		bj = cl
		goto L
	}
	aV = d - u
	if aV <= 0 {
		cr = ea
		cs = ae
		ct = aV
		cu = w
		goto i
	}
	cm = aV & 7
	if uint32(u-d) <= 4294967288 {
		goto a6
	}
	ef = aV
	eg = w
	eh = 0
a7:
	co = 2
	ei = cm
	cp = h + (eh<<(uint(co)%32) + u<<(uint(co)%32) - i<<(uint(co)%32))
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = 2
	ej = cp + 4
	cq = ei - 1
	if cq != 0 {
		ei = cq
		cp = ej
		goto a8
	}
	cr = cq
	cs = ej
	ct = ef
	cu = eg
i:
	*(*int32)(unsafe.Add(a, uint32(q+16))) = d
	y = e
	B = k
	R = q
	S = cr
	C = g
	T = cs
	U = u
	V = d
	v = c
	I = ct
	J = cu
	D = cl
	t = Y
	z = f
	K = n
	A = o
	E = h
	F = i
	L = l
	goto a
a6:
	eb = 0
	cn = eb - aV&2147483640
	aK = c + u<<2
	ec = eb
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = 8589934594
	*(*int64)(unsafe.Add(a, uint32(aK))) = b3
	*(*int64)(unsafe.Add(a, uint32(aK+24))) = b3
	*(*int64)(unsafe.Add(a, uint32(aK+16))) = b3
	ed = 8
	*(*int64)(unsafe.Add(a, uint32(aK+ed))) = b3
	ee = aK + 32
	aW = ec - ed
	if aW != cn {
		aK = ee
		ec = aW
		goto a9
	}
	if cm == 0 {
		cr = cm
		cs = ee
		ct = cn
		cu = aW
		goto i
	}
	ef = cn
	eg = aW
	eh = 0 - aW
	goto a7
K:
	ek = base.B2i32(aL != d)
	if aL != d {
		cv = ek
		cw = bf
		cx = bg
		bk = aL
		cy = aS
		goto N
	}
	y = e
	B = k
	R = ek
	S = bf
	C = g
	T = bg
	U = aL
	V = d
	v = c
	I = X
	J = w
	D = 0
	t = Y
	z = f
	K = n
	A = o
	E = h
	F = i
	L = l
	goto a
M:
	if uint32(aX) <= uint32(d) {
		y = e
		B = k
		R = q
		S = bh
		C = g
		T = bi
		U = aX
		V = d
		v = c
		I = X
		J = w
		D = bj
		t = Y
		z = f
		K = n
		A = o
		E = h
		F = i
		L = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q+16))) = d
	y = e
	B = k
	R = q
	S = bh
	C = g
	T = bi
	U = aX
	V = d
	v = c
	I = X
	J = w
	D = bj
	t = Y
	z = f
	K = n
	A = o
	E = h
	F = i
	L = l
	goto a
O:
	m.StepsLeft = b - 1
	Fn11187(m, e, f, 0, bk, d, d)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		ai = e
		aj = k
		ak = cv
		al = cw
		am = g
		an = cx
		ao = bk
		ap = d
		aq = c
		ar = X
		as = w
		at = cy
		au = Y
		av = f
		aw = o
		ax = h
		ay = i
		aA = l
		az = 2
		goto b
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cB = base.I32_wrap_i64(l)
	if cB == 0 {
		goto ba
	}
	cC = bl & 255
bb:
	el = 8
	cD = *(*int32)(unsafe.Add(a, uint32(e+el)))
	em = 28
	hb = *(*int32)(unsafe.Add(a, uint32(aE+el)))
	en = 2
	hc = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	if uint32(cD-em) <= uint32(hb<<(uint(en)%32)+c+hc<<(uint(en)%32)+em) {
		bK = e
		bL = k
		bM = s
		bN = aD
		bO = g
		bP = aE
		bQ = Z
		bR = d
		bS = c
		bT = cD
		bU = cB
		bV = aY
		bW = cC
		bX = f
		bY = n
		bZ = o
		b0 = h
		b1 = i
		b6 = l
		goto e
	}
	if aY != 0 {
		goto bc
	}
	eo = aE + 17
bd:
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(eo))))
	aa = ep
	N = cD
	O = cB
	aZ = ep & 24958
	P = cC
	goto S
ba:
	ha = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	cC = ha
	goto bb
bc:
	eo = Z
	goto bd
T:
	if aZ != 0 {
		bA = e
		c4 = k
		bB = s
		bC = aD
		bD = g
		fa = aa
		c5 = Z
		c6 = d
		bE = c
		c7 = N
		c8 = O
		c9 = aZ
		da = P
		bF = f
		db = n
		dc = o
		dd = h
		de = i
		dk = l
		goto aq
	}
	if O != 0 {
		goto be
	}
	eq = Z + 8
	he = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = eq
	es = he
bf:
	j = es
	W = er
	goto U
be:
	er = aZ
	es = d
	goto bf
V:
	m.StepsLeft = b - 1
	Fn11150(m, N, s, aD, j)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		ai = e
		aj = k
		ak = s
		al = aD
		am = g
		an = aa
		ao = Z
		ap = j
		aq = c
		ar = N
		as = O
		at = W
		au = P
		av = f
		aw = o
		ax = h
		ay = i
		aA = l
		az = 3
		goto b
	}
	goto W
X:
	et = s + 16
	hi = *(*int32)(unsafe.Add(a, uint32(et)))
	cE = et
	af = hi
	goto Y
Z:
	if g != 0 {
		bq = cE
		br = aa
		aO = af
		bs = N
		bt = O
		cX = W
		goto ai
	}
	bm = base.B2i32(aa&129 != 1)
	goto aa
ab:
	if bm != 0 {
		a3 = bm
		aF = aa
		x = af
		aM = N
		ah = O
		bp = W
		goto d
	}
	hl = base.B2i32(af != 1)
	if af != 1 {
		a3 = hl
		aF = aa
		x = af
		aM = N
		ah = O
		bp = W
		goto d
	}
	hm = *(*int32)(unsafe.Add(a, uint32(c)))
	bn = hm
	goto ac
ad:
	eu = 0
	ho = m.G1
	if ho == 2 {
		goto bg
	}
	ag = bn
bh:
	hv = m.G1
	if hv == 2 {
		goto bi
	}
	ev = eu
bj:
	hC = m.G1
	if hC != 0 {
		goto bk
	}
	ew = base.B2i32(ag == 0)
bl:
	hD = m.G1
	if hD == 0 {
		goto bm
	}
bn:
	hF = m.G1
	ex = 0
	if base.B2i32(hF == ex)|base.B2i32(ev == ex) != 0 {
		goto bo
	}
	ey = ag
bp:
	ez = ey
bq:
	hI = m.G1
	if hI == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hT = m.G1
	if hT == 1 {
		ai = e
		aj = k
		ak = s
		al = bn
		am = g
		an = aa
		ao = af
		ap = j
		aq = c
		ar = N
		as = O
		at = W
		au = P
		av = f
		aw = o
		ax = h
		ay = i
		aA = l
		az = 4
		goto b
	}
	Q = eB
	goto ae
bg:
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr - 4
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	ag = hu
	goto bh
bs:
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = 0
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	eA = 4
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + eA
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = ag
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + eA
	eB = 0
	goto j
bi:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 4
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	ev = hB
	goto bj
bk:
	ew = eu
	goto bl
bm:
	if ew != 0 {
		goto k
	}
	if ag&3 != 0 {
		goto k
	}
	hE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if hE&31 == 7 {
		ez = ag
		goto bq
	}
k:
	goto bn
bo:
	m.StepsLeft = b - 1
	hG = Fn7564(m, ag, 7, 25170061, 3361)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		goto bs
	}
	ey = hG
	goto bp
br:
	eB = ez
	goto j
af:
	eC = base.B2i32(Q != 2)
	if eC == 0 {
		goto bt
	}
	eE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if eE&8192 != 0 {
		goto bu
	}
	hW = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	cF = hW
bv:
	hX = *(*int32)(unsafe.Add(a, uint32(f+4)))
	cG = *(*int32)(unsafe.Add(a, uint32(hX+16)))
	if cG&1 == 0 {
		goto bw
	}
	cH = int32(uint32(cG) >> 24)
bx:
	if cF < cH {
		goto by
	}
	ab = cH
bz:
	eF = 0
	eG = base.B2i32(eF < ab)
	if eG == eF {
		goto bA
	}
	a0 = Q + 12
	eH = 0
	if ab != 1 {
		goto bB
	}
	cI = eH
	eO = W
bC:
	eP = cI << 2
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if h6&32 != 0 {
		goto bD
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(Q+20)))
	eQ = h7
bE:
	eR = *(*int32)(unsafe.Add(a, uint32(eQ+eP)))
	*(*int32)(unsafe.Add(a, uint32(c+eP))) = eR
	cJ = eR
	bo = ab
	cK = a0
	cL = cI
	cM = eO
l:
	eS = s + 16
	*(*int32)(unsafe.Add(a, uint32(eS))) = bo
	eT = eS
	eU = cJ
	eV = bo
	eW = cK
	eX = cL
	eY = cM
	goto ag
bt:
	eD = s + 16
	hV = *(*int32)(unsafe.Add(a, uint32(eD)))
	a3 = eD
	aF = eC
	x = hV
	aM = N
	ah = O
	bp = W
	goto d
bu:
	cF = int32(uint32(eE)>>15) & 127
	goto bv
bw:
	hY = *(*int32)(unsafe.Add(a, uint32(cG+8)))
	cH = hY
	goto bx
by:
	ab = cF
	goto bz
bA:
	cJ = eG
	bo = 0
	cK = N
	cL = O
	cM = W
	goto l
bB:
	eI = Q + 20
	a1 = 4
	eJ = eH
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = a1 + c
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if hZ&32 != 0 {
		goto bG
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(eI)))
	eL = h0
bH:
	h1 = *(*int32)(unsafe.Add(a, uint32(eL+a1-4)))
	*(*int32)(unsafe.Add(a, uint32(eK-4))) = h1
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if h2&32 != 0 {
		goto bI
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(eI)))
	eM = h3
bJ:
	h4 = *(*int32)(unsafe.Add(a, uint32(eM+a1)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = h4
	a2 = eJ + 2
	eN = base.B2i32(ab&2147483646 != a2)
	if ab&2147483646 != a2 {
		a1 = a1 + 8
		eJ = a2
		goto bF
	}
	h5 = base.B2i32(ab&1 == 0)
	if ab&1 == 0 {
		cJ = h5
		bo = ab
		cK = a0
		cL = a2
		cM = eN
		goto l
	}
	cI = a2
	eO = eN
	goto bC
bG:
	eL = a0
	goto bH
bI:
	eM = a0
	goto bJ
bD:
	eQ = a0
	goto bE
ah:
	cN = 0
	if x == j {
		y = e
		B = k
		R = s
		S = a3
		C = g
		T = aF
		U = x
		V = j
		v = c
		I = aM
		J = ah
		D = cN
		t = P
		z = f
		K = n
		A = o
		E = h
		F = i
		L = l
		goto a
	}
	eZ = base.B2i32(j <= x)
	if j <= x {
		bu = eZ
		bv = aF
		a6 = x
		bw = aM
		bx = ah
		by = cN
		goto ak
	}
	a4 = j - x
	if a4 <= 0 {
		cT = eZ
		cU = aF
		cV = a4
		cW = ah
		goto m
	}
	cO = a4 & 7
	if uint32(x-j) <= 4294967288 {
		goto bK
	}
	e4 = a4
	e5 = ah
	e6 = 0
bL:
	cQ = 2
	e7 = cO
	cR = h + (e6<<(uint(cQ)%32) + x<<(uint(cQ)%32) - i<<(uint(cQ)%32))
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = 2
	e8 = cR + 4
	cS = e7 - 1
	if cS != 0 {
		e7 = cS
		cR = e8
		goto bM
	}
	cT = cS
	cU = e8
	cV = e4
	cW = e5
m:
	*(*int32)(unsafe.Add(a, uint32(s+16))) = j
	y = e
	B = k
	R = s
	S = cT
	C = g
	T = cU
	U = x
	V = j
	v = c
	I = cV
	J = cW
	D = cN
	t = P
	z = f
	K = n
	A = o
	E = h
	F = i
	L = l
	goto a
bK:
	e0 = 0
	cP = e0 - a4&2147483640
	aN = c + x<<2
	e1 = e0
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = 8589934594
	*(*int64)(unsafe.Add(a, uint32(aN))) = b4
	*(*int64)(unsafe.Add(a, uint32(aN+24))) = b4
	*(*int64)(unsafe.Add(a, uint32(aN+16))) = b4
	e2 = 8
	*(*int64)(unsafe.Add(a, uint32(aN+e2))) = b4
	e3 = aN + 32
	a5 = e1 - e2
	if a5 != cP {
		aN = e3
		e1 = a5
		goto bN
	}
	if cO == 0 {
		cT = cO
		cU = e3
		cV = cP
		cW = a5
		goto m
	}
	e4 = cP
	e5 = a5
	e6 = 0 - a5
	goto bL
aj:
	e9 = base.B2i32(aO != j)
	if aO != j {
		cY = e9
		cZ = bq
		c0 = br
		bz = aO
		c1 = bs
		c2 = bt
		c3 = cX
		goto am
	}
	y = e
	B = k
	R = e9
	S = bq
	C = g
	T = br
	U = aO
	V = j
	v = c
	I = bs
	J = bt
	D = 0
	t = P
	z = f
	K = n
	A = o
	E = h
	F = i
	L = l
	goto a
al:
	if a6 <= j {
		y = e
		B = k
		R = s
		S = bu
		C = g
		T = bv
		U = a6
		V = j
		v = c
		I = bw
		J = bx
		D = by
		t = P
		z = f
		K = n
		A = o
		E = h
		F = i
		L = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s+16))) = j
	y = e
	B = k
	R = s
	S = bu
	C = g
	T = bv
	U = a6
	V = j
	v = c
	I = bw
	J = bx
	D = by
	t = P
	z = f
	K = n
	A = o
	E = h
	F = i
	L = l
	goto a
an:
	m.StepsLeft = b - 1
	Fn11187(m, e, f, 0, bz, j, j)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		ai = e
		aj = k
		ak = cY
		al = cZ
		am = g
		an = c0
		ao = bz
		ap = j
		aq = c
		ar = c1
		as = c2
		at = c3
		au = P
		av = f
		aw = o
		ax = h
		ay = i
		aA = l
		az = 5
		goto b
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	bG = fa
	goto as
at:
	m.StepsLeft = b - 1
	ih = Fn11191(m, bA, bF, bB, bC, bE, bG)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		ai = bA
		aj = c4
		ak = bB
		al = bC
		am = bD
		an = bG
		ao = c5
		ap = c6
		aq = bE
		ar = c7
		as = c8
		at = c9
		au = da
		av = bF
		aw = dc
		ax = dd
		ay = de
		aA = dk
		az = 6
		goto b
	}
	fb = ih
	goto au
av:
	df = 4
	*(*int32)(unsafe.Add(a, uint32(B+df))) = v
	bH = *(*int32)(unsafe.Add(a, uint32(z+df)))
	fc = 8
	bI = *(*int32)(unsafe.Add(a, uint32(bH+fc)))
	fd = 2
	aP = v + bI<<(uint(fd)%32)
	aG = *(*int32)(unsafe.Add(a, uint32(y+fc)))
	fe = 28
	bJ = aG - fe
	ik = *(*int32)(unsafe.Add(a, uint32(bH+df)))
	if uint32(bJ) <= uint32(aP+ik<<(uint(fd)%32)+fe) {
		bK = y
		bL = B
		bM = bH
		bN = aP
		bO = C
		bP = bI
		bQ = bJ
		bR = aG
		bS = v
		bT = I
		bU = J
		bV = D
		bW = t
		bX = z
		bY = K
		bZ = A
		b0 = E
		b1 = F
		b6 = L
		goto e
	}
	il = *(*int32)(unsafe.Add(a, uint32(A+4)))
	im = *(*int32)(unsafe.Add(a, uint32(bH)))
	in = *(*int32)(unsafe.Add(a, uint32(A)))
	dg = bI - t
	if dg <= 0 {
		goto n
	}
	ff = dg & 7
	if uint32(t-bI) <= 4294967288 {
		goto bO
	}
	fj = 0
bP:
	fk = 2
	fl = ff
	di = E + (t<<2 + fj<<(uint(fk)%32) - F<<(uint(fk)%32))
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = 2
	fm = fl - 1
	if fm != 0 {
		fl = fm
		di = di + 4
		goto bQ
	}
n:
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	fn = aP + 8
	if C != 0 {
		goto bR
	}
	fo = 572653569
bS:
	*(*int32)(unsafe.Add(a, uint32(fn))) = fo
	*(*int32)(unsafe.Add(a, uint32(aP+4))) = il | 1
	fp = 8
	*(*int64)(unsafe.Add(a, uint32(aG-fp))) = 0
	fq = 12
	*(*int32)(unsafe.Add(a, uint32(aG-fq))) = fn
	*(*int32)(unsafe.Add(a, uint32(aG-20))) = z
	*(*int32)(unsafe.Add(a, uint32(aG-24))) = aP + fq
	*(*int32)(unsafe.Add(a, uint32(bJ))) = im + D<<2
	*(*int32)(unsafe.Add(a, uint32(aG-16))) = in
	*(*int32)(unsafe.Add(a, uint32(y+fp))) = bJ
	m.StepsLeft = b
	return 10
bO:
	fg = 0
	fh = fg
	aQ = v + t<<2
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = 8589934594
	*(*int64)(unsafe.Add(a, uint32(aQ))) = b5
	*(*int64)(unsafe.Add(a, uint32(aQ+24))) = b5
	*(*int64)(unsafe.Add(a, uint32(aQ+16))) = b5
	fi = 8
	*(*int64)(unsafe.Add(a, uint32(aQ+fi))) = b5
	dh = fh - fi
	if dh != fg-dg&2147483640 {
		fh = dh
		aQ = aQ + 32
		goto bT
	}
	if ff == 0 {
		goto n
	}
	fj = 0 - dh
	goto bP
bR:
	fo = 572653825
	goto bS
aw:
	fr = 0
	ip = m.G1
	if ip == 2 {
		goto bU
	}
	fs = fr
bV:
	iw = m.G1
	if iw == 2 {
		goto bW
	}
	ft = fr
bX:
	iD = m.G1
	if iD == 0 {
		goto bY
	}
	dj = fs
bZ:
	iF = m.G1
	fw = 0
	if base.B2i32(iF == fw)|base.B2i32(ft == fw) != 0 {
		goto b0
	}
b1:
	iH = m.G1
	if iH == 0 {
		goto b2
	}
b3:
	iS = m.G1
	if iS == 1 {
		ai = bK
		aj = bL
		ak = bM
		al = bN
		am = bO
		an = bP
		ao = bQ
		ap = bR
		aq = bS
		ar = bT
		as = bU
		at = bV
		au = bW
		av = bX
		aw = bZ
		ax = b0
		ay = b1
		aA = b6
		az = 7
		goto b
	}
	goto ax
bU:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 4
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	fs = iv
	goto bV
b4:
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = 0
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	fy = 4
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + fy
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = dj
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + fy
	goto b3
bW:
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 4
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	ft = iC
	goto bX
bY:
	iE = m.G0
	fu = iE - 16
	m.G0 = fu
	fv = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(fu)+12)) = fv
	dj = fv
	goto bZ
b0:
	fx = 1
	m.StepsLeft = b - 1
	Fn10730(m, dj, fx)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == fx {
		goto b4
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, ge, gf, gg, gh, gi, r, gj, gk, gl, gm, gn, gp, gq, gr, gs int32
	var gt, gu, gv, gw, gx, gy, gz, gA, gB, e, h, t, aB, g, bf, bg int32
	var cn, co, cp, bh, cq, cr, cs, ct, cu, cv, cw, gC, gD, gE, gF, gG int32
	var gH, gI, l, gJ, dU, bi, gK, gL, gM, gN, gO, cx, gP, gQ, gR, aI int32
	var dV, dW, gS, gT, gU, gV, gW, gX, gY, cy, gZ, dX, dY, g0, g1, cz int32
	var g2, cA, aY, dZ, g3, g4, g5, bj, g6, d0, cB, g7, d1, g8, g9, ha int32
	var cC, hb, hc, d2, hd, bk, he, hf, hg, d3, hh, d4, d5, hi, d6, d7 int32
	var hj, hk, hl, hm, hn, ho, cD, hp, hq, hr, d8, hs, p, ht, d9, ea int32
	var eb, ec, ed, ee, ef, eg, eh, aO, c, bl, d, cE, aZ, aJ, f, q int32
	var i, j, hu, bm, ei, ej, cF, cG, bn, hv, cH, bo, ek, el, aC, bp int32
	var ab, y, a0, hw, em, hx, hy, en, hz, cI, a1, ac, hA, bq, hB, eo int32
	var ep, br, hC, hD, bs, cJ, hE, eq, hF, hG, hH, hI, hJ, hK, hL, aD int32
	var hM, hN, hO, hP, hQ, hR, hS, er, hT, es, hU, hV, hW, et, hX, hY int32
	var eu, ev, hZ, h0, h1, h2, h3, h4, ew, h5, h6, h7, h8, h9, ex, ia int32
	var K, ib, ey, ic, ez, eA, eB, id, cK, ie, cL, ig, cM, aP, cN, eC int32
	var a2, eD, ih, ii, eE, eF, eG, ij, ik, il, eH, im, cO, eI, in, io int32
	var eJ, eK, ip, cP, eL, eM, aQ, aE, w, iq, cQ, eN, a3, cR, eO, cS int32
	var aR, eP, eQ, eR, a4, eS, eT, eU, cT, eV, cU, eW, cV, cW, cX, cY int32
	var cZ, bt, bu, aS, ir, eX, bv, bw, a5, bx, is, c0, c1, c2, by, c3 int32
	var it, iu, iv, u, aK, aL, ad, c4, c5, a6, bz, iw, c6, ix, c7, eY int32
	var c8, eZ, iy, e0, iz, e1, e2, ae, R, S, a7, T, iA, e3, iB, e4 int32
	var e5, k, aa, iC, iD, iE, e6, iF, c9, aF, iG, bA, iH, iI, iJ, bB int32
	var iK, e7, iL, iM, iN, iO, iP, iQ, iR, aG, iS, iT, iU, iV, iW, iX int32
	var iY, e8, iZ, e9, i0, i1, i2, fa, i3, i4, fb, fc, i5, i6, i7, i8 int32
	var i9, ja, fd, jb, jc, jd, je, jf, fe, jg, U, jh, ff, fg, ji, fh int32
	var jj, da, jk, db, jl, dc, af, fi, fj, a8, fk, fl, a9, fm, fn, jm int32
	var jn, fo, jo, jp, jq, fp, jr, ba, fq, js, dd, fr, fs, jt, ju, ft int32
	var fu, de, bC, df, dg, dh, fv, fw, fx, fy, fz, fA, fB, bb, aM, z int32
	var aT, aH, bD, jv, di, fC, bc, dj, fD, dk, aU, fE, fF, fG, bd, fH int32
	var fI, fJ, dl, fK, dm, fL, dn, do, dp, dq, dr, bE, bF, aV, bG, bH int32
	var ds, jw, fM, bI, bJ, be, bK, bL, bM, jx, dt, du, dv, bN, dw, dx int32
	var dy, jy, jz, jA, bO, dz, bP, bQ, bR, fN, bS, dA, dB, dC, dD, dE int32
	var dF, bT, dG, dH, dI, dJ, dK, jB, bU, jC, jD, jE, fO, A, D, V int32
	var W, E, X, x, Y, Z, L, N, F, v, B, O, C, G, H, I int32
	var jF, dL, bV, fP, bW, fQ, aW, aN, fR, bX, jG, jH, jI, jJ, dM, fS int32
	var fT, fU, aX, fV, dN, fW, fX, fY, dO, fZ, f0, f1, f2, f3, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, jK, f4, jL, jM, jN, jO, jP, jQ, jR, f5, jS, jT, jU, jV, jW int32
	var jX, jY, f6, jZ, j0, f7, f8, dP, j1, f9, ga, j2, j3, j4, j5, j6 int32
	var j7, j8, gb, j9, ka, kb, kc, kd, ke, kf, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, kg, kh, ki int32
	var kj, kk, kl, s, km, kn, ko int32
	var gc, kp, kq, dQ, dR, ch, gd, n, o, ci, cj, dS, dT, P, Q, ck int64
	var cl, cm, az, aA int64
	J = 0
	gc = 0
	ge = m.G1
	if ge == 2 {
		goto q
	}
	e = l0
	h = l1
	t = l2
	aB = l3
	g = l4
	bf = l5
	bg = l6
	cn = J
	co = J
	cp = J
	bh = J
	cq = J
	cr = J
	cs = J
	ct = J
	dQ = gc
	cu = J
	cv = J
	cw = J
	dR = gc
r:
	gC = m.G1
	if gC == 2 {
		goto s
	}
	l = J
t:
	gJ = m.G1
	dU = 0
	if base.B2i32(gJ == dU)|base.B2i32(l == dU) != 0 {
		goto u
	}
	p = cw
v:
	ht = m.G1
	if ht == 0 {
		goto w
	}
	aO = bf
	c = bg
	bl = cn
	d = co
	cE = cp
	aZ = cq
	aJ = cr
	f = cs
	q = ct
	n = dQ
	i = cu
	j = cv
	o = dR
x:
	hu = m.G1
	if hu == 0 {
		goto y
	}
	aC = aO
	bp = bl
	ab = cE
	y = bh
	a0 = aZ
z:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(l == 1) != 0 {
		goto A
	}
B:
	hy = m.G1
	if hy == 0 {
		goto C
	}
	cI = aB
	a1 = bp
	ac = aJ
D:
	hA = m.G1
	if hA == 0 {
		goto E
	}
	bq = cI
F:
	hB = m.G1
	if hB == 0 {
		goto G
	}
	bs = bq
	cJ = a1
H:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(l == 2) != 0 {
		goto I
	}
	K = aC
J:
	ib = m.G1
	if ib == 0 {
		goto K
	}
	eL = bs
	eM = cJ
L:
	aQ = eL
	aE = K
	w = eM
c:
	iq = m.G1
	if iq == 0 {
		goto M
	}
	bt = aQ
	bu = aE
	aS = w
N:
	ir = m.G1
	if ir == 0 {
		goto O
	}
	bv = bt
	bw = bu
	a5 = aS
	bx = a0
P:
	is = m.G1
	if is == 0 {
		goto Q
	}
	c0 = t
	c1 = bv
	c2 = bw
	by = a5
	c3 = bx
R:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(l == 3) != 0 {
		goto S
	}
T:
	iv = m.G1
	if iv == 0 {
		goto U
	}
	u = c0
	aK = c1
	aL = c2
	ad = by
	c4 = ab
	c5 = y
	a6 = c3
	bz = ac
f:
	iw = m.G1
	if iw == 0 {
		goto V
	}
	ae = aL
	R = c4
	S = c5
	a7 = a6
	T = bz
W:
	iA = m.G1
	if iA == 0 {
		goto X
	}
	k = d
	aa = a7
Y:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(l == 4) != 0 {
		goto Z
	}
aa:
	iE = m.G1
	if iE == 0 {
		goto ab
	}
	c9 = aK
	aF = ad
ac:
	iG = m.G1
	if iG == 0 {
		goto ad
	}
	bA = c9
ae:
	iH = m.G1
	if iH == 0 {
		goto af
	}
	bB = bA
ag:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(l == 5) != 0 {
		goto ah
	}
	U = bB
ai:
	jh = m.G1
	if jh == 0 {
		goto aj
	}
	fw = U
	fx = ae
	fy = aF
	fz = R
	fA = S
	fB = aa
ak:
	bb = fw
	aM = fx
	z = fy
	aT = fz
	aH = fA
	bD = fB
d:
	jv = m.G1
	if jv == 0 {
		goto al
	}
	bE = bb
	bF = aM
	aV = z
	bG = aT
	bH = aH
	ds = bD
am:
	jw = m.G1
	if jw == 0 {
		goto an
	}
	bI = bE
	bJ = bF
	be = aV
	bK = bG
	bL = bH
	bM = ds
ao:
	jx = m.G1
	if jx == 0 {
		goto ap
	}
	dt = u
	du = bI
	dv = bJ
	bN = be
	dw = bK
	dx = bL
	dy = bM
aq:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(l == 6) != 0 {
		goto ar
	}
as:
	jA = m.G1
	if jA == 0 {
		goto at
	}
	bO = e
	dz = h
	bP = dt
	bQ = du
	bR = g
	fN = dv
	bS = c
	dA = bN
	dB = k
	dC = dw
	dD = dx
	dE = dy
	dF = T
	bT = f
	dG = l
	dH = q
	dS = n
	dI = i
	dJ = j
	dK = p
	dT = o
au:
	jB = m.G1
	if jB != 0 {
		goto av
	}
	bU = bR ^ 1
aw:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(dG == 7) != 0 {
		goto ax
	}
	fO = dE
ay:
	A = bO
	D = dz
	V = bP
	W = bQ
	E = bR
	X = bU
	x = bS
	Y = dA
	Z = dB
	L = dC
	N = dD
	F = fO
	v = dF
	B = bT
	O = dG
	C = dH
	P = dS
	G = dI
	H = dJ
	I = dK
	Q = dT
a:
	jF = m.G1
	if jF == 0 {
		goto az
	}
	bY = A
	bZ = D
	b0 = V
	b1 = W
	b2 = E
	b3 = X
	b4 = x
	b5 = Y
	b6 = Z
	b7 = L
	b8 = N
	b9 = F
	ca = v
	cb = B
	cc = O
	cd = C
	cl = P
	ce = G
	cf = H
	cg = I
	cm = Q
e:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(cc == 8) != 0 {
		goto aA
	}
aB:
	kf = m.G1
	if kf == 0 {
		goto aC
	}
	m.StepsLeft = b
	return
q:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 88
	gi = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(gi)))
	gj = *(*int32)(unsafe.Add(a, uint32(r)))
	gk = *(*int32)(unsafe.Add(a, uint32(r)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(r)+12))
	gm = *(*int32)(unsafe.Add(a, uint32(r)+16))
	gn = *(*int32)(unsafe.Add(a, uint32(r)+20))
	gp = *(*int32)(unsafe.Add(a, uint32(r)+24))
	gq = *(*int32)(unsafe.Add(a, uint32(r)+28))
	gr = *(*int32)(unsafe.Add(a, uint32(r)+32))
	gs = *(*int32)(unsafe.Add(a, uint32(r)+36))
	gt = *(*int32)(unsafe.Add(a, uint32(r)+40))
	gu = *(*int32)(unsafe.Add(a, uint32(r)+44))
	gv = *(*int32)(unsafe.Add(a, uint32(r)+48))
	gw = *(*int32)(unsafe.Add(a, uint32(r)+52))
	gx = *(*int32)(unsafe.Add(a, uint32(r)+56))
	kp = *(*int64)(unsafe.Add(a, uint32(r)+60))
	gy = *(*int32)(unsafe.Add(a, uint32(r)+68))
	gz = *(*int32)(unsafe.Add(a, uint32(r)+72))
	gA = *(*int32)(unsafe.Add(a, uint32(r)+76))
	kq = *(*int64)(unsafe.Add(a, uint32(r)+80))
	gB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	e = gj
	h = gB
	t = gk
	aB = gl
	g = gm
	bf = gn
	bg = gp
	cn = gq
	co = gr
	cp = gs
	bh = gt
	cq = gu
	cr = gv
	cs = gw
	ct = gx
	dQ = kp
	cu = gy
	cv = gz
	cw = gA
	dR = kq
	goto r
b:
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = ay
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + 4
	kl = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ag
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = am
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = an
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = ao
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = ap
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = aq
	*(*int32)(unsafe.Add(a, uint32(s)+44)) = ar
	*(*int32)(unsafe.Add(a, uint32(s)+48)) = as
	*(*int32)(unsafe.Add(a, uint32(s)+52)) = at
	*(*int32)(unsafe.Add(a, uint32(s)+56)) = au
	*(*int64)(unsafe.Add(a, uint32(s)+60)) = az
	*(*int32)(unsafe.Add(a, uint32(s)+68)) = av
	*(*int32)(unsafe.Add(a, uint32(s)+72)) = aw
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = ax
	*(*int64)(unsafe.Add(a, uint32(s)+80)) = aA
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko + 88
	m.StepsLeft = b
	return
s:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 4
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	l = gI
	goto t
u:
	bi = 0
	gK = m.G1
	if gK == 2 {
		goto aD
	}
	aI = bg
	dV = bi
	dW = bi
aE:
	gS = m.G1
	if gS == 2 {
		goto aF
	}
	cy = bi
aG:
	gZ = m.G1
	if gZ == 0 {
		goto aH
	}
	cA = dV
	aY = dW
	dZ = bi
aI:
	g3 = m.G1
	if g3 == 0 {
		goto aJ
	}
	bj = cA
aK:
	g6 = m.G1
	if bj != 0 {
		goto aL
	}
	d0 = 1
aM:
	cB = 0
	g7 = m.G1
	if base.B2i32(g7 == cB)|base.B2i32(cy == cB) != 0 {
		goto aN
	}
	d1 = cB
aO:
	if d1 != 0 {
		goto aP
	}
aQ:
	g9 = m.G1
	if g9 == 0 {
		goto aR
	}
	cC = aY
aS:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(cy == 1) != 0 {
		goto aT
	}
	bk = aI
aU:
	he = m.G1
	if he == 0 {
		goto aV
	}
	d4 = bj
aW:
	d5 = d4
aX:
	hi = m.G1
	if hi == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	hs = m.G1
	if hs == 1 {
		ag = e
		ah = h
		ai = t
		aj = aB
		ak = g
		al = bf
		am = bg
		an = cn
		ao = co
		ap = cp
		aq = bh
		ar = cq
		as = cr
		at = cs
		au = ct
		az = dQ
		av = cu
		aw = cv
		ax = cw
		aA = dR
		ay = 0
		goto b
	}
	p = d8
	goto v
aD:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 12
	gO = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(cx)))
	gQ = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	aI = gP
	dV = gR
	dW = gQ
	goto aE
h:
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = d7
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 4
	ho = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = aI
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = d6
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = bj
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 12
	d8 = 0
	goto g
aF:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 4
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	cy = gY
	goto aG
aH:
	dX = aI + 20
	dY = 0
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(aI+16))))
	if g0&1 == dY {
		goto aZ
	}
	cz = dX
a0:
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+1)))
	cA = dY
	aY = cz
	dZ = base.B2i32(g2&8 == 0)
	goto aI
aZ:
	g1 = *(*int32)(unsafe.Add(a, uint32(dX)))
	cz = g1
	goto a0
aJ:
	if dZ != 0 {
		d5 = cA
		goto aX
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aY+12)))
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(g4)+2)))
	bj = g5 & 64
	goto aK
aL:
	d0 = g6
	goto aM
aN:
	d1 = d0
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn7980(m, aI, aY)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		d6 = aY
		d7 = 0
		goto h
	}
	goto aQ
aR:
	ha = *(*int32)(unsafe.Add(a, _consts[73]))
	cC = ha
	goto aS
aT:
	m.StepsLeft = b - 1
	hc = Fn10583(m, aI, cC)
	a = m.M
	b = m.StepsLeft
	d2 = 1
	hd = m.G1
	if hd == d2 {
		d6 = cC
		d7 = d2
		goto h
	}
	bk = hc
	goto aU
aV:
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+1)))
	if hf&32 != 0 {
		goto a1
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bk+20)))
	d3 = hg
a2:
	hh = *(*int32)(unsafe.Add(a, uint32(d3+4)))
	d4 = hh
	goto aW
a1:
	d3 = bk + 12
	goto a2
aY:
	d8 = d5
	goto g
w:
	d9 = bf & -4
	ea = *(*int32)(unsafe.Add(a, uint32(d9+8)))
	eb = 4
	ec = *(*int32)(unsafe.Add(a, uint32(ea+eb)))
	ed = 16
	ee = ec + ed
	ch = *(*int64)(unsafe.Add(a, uint32(ee)))
	ef = base.I32_wrap_i64(ch)
	gd = ch & 1
	eg = *(*int32)(unsafe.Add(a, uint32(h+eb)))
	eh = *(*int32)(unsafe.Add(a, uint32(t+ed)))
	aO = ec
	c = eg - eh<<2
	bl = ef
	d = int32(uint32(ef) >> 24)
	cE = ee
	aZ = base.B2i32(gd == 0)
	aJ = base.I32_wrap_i64(int64(uint64(ch) >> 40))
	f = ea
	q = d9
	n = ch
	i = eg
	j = eh
	o = gd
	goto x
y:
	if aZ != 0 {
		u = t
		aK = aB
		aL = aO
		ad = bl
		c4 = cE
		c5 = bh
		a6 = aZ
		bz = aJ
		goto f
	}
	bm = base.I32_wrap_i64(int64(uint64(n) >> 8))
	ei = bm & 24958
	if ei != 0 {
		u = t
		aK = aB
		aL = aO
		ad = bl
		c4 = ei
		c5 = bm
		a6 = aZ
		bz = aJ
		goto f
	}
	ej = 8
	cF = *(*int32)(unsafe.Add(a, uint32(e+ej)))
	cG = 28
	bn = cF - cG
	hv = *(*int32)(unsafe.Add(a, uint32(aO+ej)))
	cH = 2
	bo = hv<<(uint(cH)%32) + c
	ek = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	el = base.B2i32(uint32(bn) <= uint32(bo+ek<<(uint(cH)%32)+cG))
	if uint32(bn) <= uint32(bo+ek<<(uint(cH)%32)+cG) {
		bY = e
		bZ = h
		b0 = t
		b1 = aB
		b2 = g
		b3 = el
		b4 = c
		b5 = cF
		b6 = d
		b7 = bn
		b8 = bm
		b9 = bo
		ca = aJ
		cb = f
		cc = l
		cd = q
		cl = n
		ce = i
		cf = j
		cg = p
		cm = o
		goto e
	}
	aC = el
	bp = cF
	ab = bn
	y = bm
	a0 = bo
	goto z
A:
	m.StepsLeft = b - 1
	Fn11150(m, bp, t, aB, d)
	a = m.M
	b = m.StepsLeft
	em = 1
	hx = m.G1
	if hx == em {
		ag = e
		ah = h
		ai = t
		aj = aB
		ak = g
		al = aC
		am = c
		an = bp
		ao = d
		ap = ab
		aq = y
		ar = a0
		as = aJ
		at = f
		au = q
		az = n
		av = i
		aw = j
		ax = p
		aA = o
		ay = em
		goto b
	}
	goto B
C:
	en = t + 16
	hz = *(*int32)(unsafe.Add(a, uint32(en)))
	cI = en
	a1 = hz
	ac = aJ & 255
	goto D
E:
	if g != 0 {
		bt = cI
		bu = aC
		aS = a1
		goto N
	}
	bq = base.B2i32(a1 != 1)
	goto F
G:
	if bq != 0 {
		aQ = bq
		aE = aC
		w = a1
		goto c
	}
	eo = 0
	ep = base.B2i32(y&128 == eo)
	if ep == eo {
		goto a3
	}
	br = 1
	hC = base.B2i32(y&br == 0)
	if y&br == 0 {
		aQ = hC
		aE = aC
		w = br
		goto c
	}
	hD = *(*int32)(unsafe.Add(a, uint32(c)))
	bs = hD
	cJ = br
	goto H
a3:
	aQ = ep
	aE = aC
	w = 1
	goto c
I:
	eq = 0
	hF = m.G1
	if hF == 2 {
		goto a4
	}
	aD = bs
a5:
	hM = m.G1
	if hM == 2 {
		goto a6
	}
	er = eq
a7:
	hT = m.G1
	if hT != 0 {
		goto a8
	}
	es = base.B2i32(aD == 0)
a9:
	hU = m.G1
	if hU == 0 {
		goto ba
	}
bb:
	hW = m.G1
	et = 0
	if base.B2i32(hW == et)|base.B2i32(er == et) != 0 {
		goto bc
	}
	eu = aD
bd:
	ev = eu
be:
	hZ = m.G1
	if hZ == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ia = m.G1
	if ia == 1 {
		ag = e
		ah = h
		ai = t
		aj = bs
		ak = g
		al = aC
		am = c
		an = cJ
		ao = d
		ap = ab
		aq = y
		ar = a0
		as = ac
		at = f
		au = q
		az = n
		av = i
		aw = j
		ax = p
		aA = o
		ay = 2
		goto b
	}
	K = ex
	goto J
a4:
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI - 4
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	aD = hL
	goto a5
bg:
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = 0
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	ew = 4
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + ew
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = aD
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + ew
	ex = 0
	goto i
a6:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 4
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	er = hS
	goto a7
a8:
	es = eq
	goto a9
ba:
	if es != 0 {
		goto j
	}
	if aD&3 != 0 {
		goto j
	}
	hV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if hV&31 == 7 {
		ev = aD
		goto be
	}
j:
	goto bb
bc:
	m.StepsLeft = b - 1
	hX = Fn7564(m, aD, 7, 25170061, 3361)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		goto bg
	}
	eu = hX
	goto bd
bf:
	ex = ev
	goto i
K:
	if K == 2 {
		goto bh
	}
	ez = t + 16
	eA = 0
	eB = *(*int32)(unsafe.Add(a, uint32(K)))
	if eB&8192 != 0 {
		goto bi
	}
	id = *(*int32)(unsafe.Add(a, uint32(K+12)))
	cK = id
bj:
	ie = *(*int32)(unsafe.Add(a, uint32(f+4)))
	cL = *(*int32)(unsafe.Add(a, uint32(ie+16)))
	if cL&1 == 0 {
		goto bk
	}
	cM = int32(uint32(cL) >> 24)
bl:
	if cK < cM {
		goto bm
	}
	aP = cM
bn:
	if aP <= 0 {
		goto bo
	}
	cN = K + 12
	if aP != 1 {
		goto bp
	}
	eI = eA
bq:
	in = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if in&32 == 0 {
		goto br
	}
	eJ = cN
bs:
	eK = eI << 2
	ip = *(*int32)(unsafe.Add(a, uint32(eK+eJ)))
	*(*int32)(unsafe.Add(a, uint32(c+eK))) = ip
bt:
	cP = aP
bu:
	*(*int32)(unsafe.Add(a, uint32(ez))) = cP
	eL = ez
	eM = cP
	goto L
bh:
	ey = t + 16
	ic = *(*int32)(unsafe.Add(a, uint32(ey)))
	aQ = ey
	aE = K
	w = ic
	goto c
bi:
	cK = int32(uint32(eB)>>15) & 127
	goto bj
bk:
	ig = *(*int32)(unsafe.Add(a, uint32(cL+8)))
	cM = ig
	goto bl
bm:
	aP = cK
	goto bn
bo:
	cP = 0
	goto bu
bp:
	eC = K + 20
	a2 = 4
	eD = eA
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if ih&32 == 0 {
		goto bw
	}
	eE = cN
bx:
	eF = c + a2
	eG = 4
	ij = *(*int32)(unsafe.Add(a, uint32(eE+a2-eG)))
	*(*int32)(unsafe.Add(a, uint32(eF-eG))) = ij
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if ik&32 == 0 {
		goto by
	}
	eH = cN
bz:
	im = *(*int32)(unsafe.Add(a, uint32(eH+a2)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = im
	cO = eD + 2
	if aP&2147483646 != cO {
		a2 = a2 + 8
		eD = cO
		goto bv
	}
	if aP&1 == 0 {
		goto bt
	}
	eI = cO
	goto bq
bw:
	ii = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = ii
	goto bx
by:
	il = *(*int32)(unsafe.Add(a, uint32(eC)))
	eH = il
	goto bz
br:
	io = *(*int32)(unsafe.Add(a, uint32(K+20)))
	eJ = io
	goto bs
M:
	cQ = 0
	if w == d {
		A = e
		D = h
		V = t
		W = aQ
		E = g
		X = aE
		x = c
		Y = w
		Z = d
		L = ab
		N = y
		F = cQ
		v = ac
		B = f
		O = l
		C = q
		P = n
		G = i
		H = j
		I = p
		Q = o
		goto a
	}
	eN = base.B2i32(d <= w)
	if d <= w {
		bv = eN
		bw = aE
		a5 = w
		bx = cQ
		goto P
	}
	a3 = d - w
	if a3 <= 0 {
		cW = eN
		cX = aE
		cY = a3
		cZ = y
		goto k
	}
	cR = a3 & 7
	if uint32(w-d) <= 4294967288 {
		goto bA
	}
	eS = a3
	eT = y
	eU = 0
bB:
	cT = 2
	eV = cR
	cU = i + (eU<<(uint(cT)%32) + w<<(uint(cT)%32) - j<<(uint(cT)%32))
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = 2
	eW = cU + 4
	cV = eV - 1
	if cV != 0 {
		eV = cV
		cU = eW
		goto bC
	}
	cW = cV
	cX = eW
	cY = eS
	cZ = eT
k:
	*(*int32)(unsafe.Add(a, uint32(t+16))) = d
	A = e
	D = h
	V = t
	W = cW
	E = g
	X = cX
	x = c
	Y = w
	Z = d
	L = cY
	N = cZ
	F = cQ
	v = ac
	B = f
	O = l
	C = q
	P = n
	G = i
	H = j
	I = p
	Q = o
	goto a
bA:
	eO = 0
	cS = eO - a3&2147483640
	aR = c + w<<2
	eP = eO
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = 8589934594
	*(*int64)(unsafe.Add(a, uint32(aR))) = ci
	*(*int64)(unsafe.Add(a, uint32(aR+24))) = ci
	*(*int64)(unsafe.Add(a, uint32(aR+16))) = ci
	eQ = 8
	*(*int64)(unsafe.Add(a, uint32(aR+eQ))) = ci
	eR = aR + 32
	a4 = eP - eQ
	if a4 != cS {
		aR = eR
		eP = a4
		goto bD
	}
	if cR == 0 {
		cW = cR
		cX = eR
		cY = cS
		cZ = a4
		goto k
	}
	eS = cS
	eT = a4
	eU = 0 - a4
	goto bB
O:
	eX = base.B2i32(aS != d)
	if aS != d {
		c0 = eX
		c1 = bt
		c2 = bu
		by = aS
		c3 = a0
		goto R
	}
	A = e
	D = h
	V = eX
	W = bt
	E = g
	X = bu
	x = c
	Y = aS
	Z = d
	L = ab
	N = y
	F = 0
	v = ac
	B = f
	O = l
	C = q
	P = n
	G = i
	H = j
	I = p
	Q = o
	goto a
Q:
	if uint32(a5) <= uint32(d) {
		A = e
		D = h
		V = t
		W = bv
		E = g
		X = bw
		x = c
		Y = a5
		Z = d
		L = ab
		N = y
		F = bx
		v = ac
		B = f
		O = l
		C = q
		P = n
		G = i
		H = j
		I = p
		Q = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t+16))) = d
	A = e
	D = h
	V = t
	W = bv
	E = g
	X = bw
	x = c
	Y = a5
	Z = d
	L = ab
	N = y
	F = bx
	v = ac
	B = f
	O = l
	C = q
	P = n
	G = i
	H = j
	I = p
	Q = o
	goto a
S:
	m.StepsLeft = b - 1
	Fn11187(m, e, f, 0, by, d, d)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		ag = e
		ah = h
		ai = c0
		aj = c1
		ak = g
		al = c2
		am = c
		an = by
		ao = d
		ap = ab
		aq = y
		ar = c3
		as = ac
		at = f
		au = q
		az = n
		av = i
		aw = j
		ax = p
		aA = o
		ay = 3
		goto b
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	c6 = base.I32_wrap_i64(o)
	if c6 == 0 {
		goto bE
	}
	c7 = bz & 255
bF:
	eY = 8
	c8 = *(*int32)(unsafe.Add(a, uint32(e+eY)))
	eZ = 28
	iy = *(*int32)(unsafe.Add(a, uint32(aL+eY)))
	e0 = 2
	iz = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	if uint32(c8-eZ) <= uint32(iy<<(uint(e0)%32)+c+iz<<(uint(e0)%32)+eZ) {
		bY = e
		bZ = h
		b0 = u
		b1 = aK
		b2 = g
		b3 = aL
		b4 = c
		b5 = ad
		b6 = d
		b7 = c8
		b8 = c6
		b9 = a6
		ca = c7
		cb = f
		cc = l
		cd = q
		cl = n
		ce = i
		cf = j
		cg = p
		cm = o
		goto e
	}
	if a6 != 0 {
		goto bG
	}
	e1 = aL + 17
bH:
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(e1))))
	ae = e2
	R = c8
	S = c6
	a7 = e2 & 24958
	T = c7
	goto W
bE:
	ix = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	c7 = ix
	goto bF
bG:
	e1 = ad
	goto bH
X:
	if a7 != 0 {
		bO = e
		dz = h
		bP = u
		bQ = aK
		bR = g
		fN = ae
		bS = c
		dA = ad
		dB = d
		dC = R
		dD = S
		dE = a7
		dF = T
		bT = f
		dG = l
		dH = q
		dS = n
		dI = i
		dJ = j
		dK = p
		dT = o
		goto au
	}
	if S != 0 {
		goto bI
	}
	e3 = ad + 8
	iB = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = e3
	e5 = iB
bJ:
	k = e5
	aa = e4
	goto Y
bI:
	e4 = a7
	e5 = d
	goto bJ
Z:
	m.StepsLeft = b - 1
	Fn11150(m, R, u, aK, k)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		ag = e
		ah = h
		ai = u
		aj = aK
		ak = g
		al = ae
		am = c
		an = ad
		ao = k
		ap = R
		aq = S
		ar = aa
		as = T
		at = f
		au = q
		az = n
		av = i
		aw = j
		ax = p
		aA = o
		ay = 4
		goto b
	}
	goto aa
ab:
	e6 = u + 16
	iF = *(*int32)(unsafe.Add(a, uint32(e6)))
	c9 = e6
	aF = iF
	goto ac
ad:
	if g != 0 {
		bE = c9
		bF = ae
		aV = aF
		bG = R
		bH = S
		ds = aa
		goto am
	}
	bA = base.B2i32(ae&129 != 1)
	goto ae
af:
	if bA != 0 {
		bb = bA
		aM = ae
		z = aF
		aT = R
		aH = S
		bD = aa
		goto d
	}
	iI = base.B2i32(aF != 1)
	if aF != 1 {
		bb = iI
		aM = ae
		z = aF
		aT = R
		aH = S
		bD = aa
		goto d
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(c)))
	bB = iJ
	goto ag
ah:
	e7 = 0
	iL = m.G1
	if iL == 2 {
		goto bK
	}
	aG = bB
bL:
	iS = m.G1
	if iS == 2 {
		goto bM
	}
	e8 = e7
bN:
	iZ = m.G1
	if iZ != 0 {
		goto bO
	}
	e9 = base.B2i32(aG == 0)
bP:
	i0 = m.G1
	if i0 == 0 {
		goto bQ
	}
bR:
	i2 = m.G1
	fa = 0
	if base.B2i32(i2 == fa)|base.B2i32(e8 == fa) != 0 {
		goto bS
	}
	fb = aG
bT:
	fc = fb
bU:
	i5 = m.G1
	if i5 == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	jg = m.G1
	if jg == 1 {
		ag = e
		ah = h
		ai = u
		aj = bB
		ak = g
		al = ae
		am = c
		an = aF
		ao = k
		ap = R
		aq = S
		ar = aa
		as = T
		at = f
		au = q
		az = n
		av = i
		aw = j
		ax = p
		aA = o
		ay = 5
		goto b
	}
	U = fe
	goto ai
bK:
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO - 4
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	aG = iR
	goto bL
bW:
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = 0
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	fd = 4
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + fd
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = aG
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf + fd
	fe = 0
	goto l
bM:
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV - 4
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	e8 = iY
	goto bN
bO:
	e9 = e7
	goto bP
bQ:
	if e9 != 0 {
		goto m
	}
	if aG&3 != 0 {
		goto m
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if i1&31 == 7 {
		fc = aG
		goto bU
	}
m:
	goto bR
bS:
	m.StepsLeft = b - 1
	i3 = Fn7564(m, aG, 7, 25170061, 3361)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		goto bW
	}
	fb = i3
	goto bT
bV:
	fe = fc
	goto l
aj:
	ff = base.B2i32(U != 2)
	if ff == 0 {
		goto bX
	}
	fh = *(*int32)(unsafe.Add(a, uint32(U)))
	if fh&8192 != 0 {
		goto bY
	}
	jj = *(*int32)(unsafe.Add(a, uint32(U+12)))
	da = jj
bZ:
	jk = *(*int32)(unsafe.Add(a, uint32(f+4)))
	db = *(*int32)(unsafe.Add(a, uint32(jk+16)))
	if db&1 == 0 {
		goto b0
	}
	dc = int32(uint32(db) >> 24)
b1:
	if da < dc {
		goto b2
	}
	af = dc
b3:
	fi = 0
	fj = base.B2i32(fi < af)
	if fj == fi {
		goto b4
	}
	a8 = U + 12
	fk = 0
	if af != 1 {
		goto b5
	}
	dd = fk
	fr = aa
b6:
	fs = dd << 2
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	if jt&32 != 0 {
		goto b7
	}
	ju = *(*int32)(unsafe.Add(a, uint32(U+20)))
	ft = ju
b8:
	fu = *(*int32)(unsafe.Add(a, uint32(ft+fs)))
	*(*int32)(unsafe.Add(a, uint32(c+fs))) = fu
	de = fu
	bC = af
	df = a8
	dg = dd
	dh = fr
n:
	fv = u + 16
	*(*int32)(unsafe.Add(a, uint32(fv))) = bC
	fw = fv
	fx = de
	fy = bC
	fz = df
	fA = dg
	fB = dh
	goto ak
bX:
	fg = u + 16
	ji = *(*int32)(unsafe.Add(a, uint32(fg)))
	bb = fg
	aM = ff
	z = ji
	aT = R
	aH = S
	bD = aa
	goto d
bY:
	da = int32(uint32(fh)>>15) & 127
	goto bZ
b0:
	jl = *(*int32)(unsafe.Add(a, uint32(db+8)))
	dc = jl
	goto b1
b2:
	af = da
	goto b3
b4:
	de = fj
	bC = 0
	df = R
	dg = S
	dh = aa
	goto n
b5:
	fl = U + 20
	a9 = 4
	fm = fk
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = a9 + c
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	if jm&32 != 0 {
		goto ca
	}
	jn = *(*int32)(unsafe.Add(a, uint32(fl)))
	fo = jn
cb:
	jo = *(*int32)(unsafe.Add(a, uint32(fo+a9-4)))
	*(*int32)(unsafe.Add(a, uint32(fn-4))) = jo
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	if jp&32 != 0 {
		goto cc
	}
	jq = *(*int32)(unsafe.Add(a, uint32(fl)))
	fp = jq
cd:
	jr = *(*int32)(unsafe.Add(a, uint32(fp+a9)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = jr
	ba = fm + 2
	fq = base.B2i32(af&2147483646 != ba)
	if af&2147483646 != ba {
		a9 = a9 + 8
		fm = ba
		goto b9
	}
	js = base.B2i32(af&1 == 0)
	if af&1 == 0 {
		de = js
		bC = af
		df = a8
		dg = ba
		dh = fq
		goto n
	}
	dd = ba
	fr = fq
	goto b6
ca:
	fo = a8
	goto cb
cc:
	fp = a8
	goto cd
b7:
	ft = a8
	goto b8
al:
	di = 0
	if z == k {
		A = e
		D = h
		V = u
		W = bb
		E = g
		X = aM
		x = c
		Y = z
		Z = k
		L = aT
		N = aH
		F = di
		v = T
		B = f
		O = l
		C = q
		P = n
		G = i
		H = j
		I = p
		Q = o
		goto a
	}
	fC = base.B2i32(k <= z)
	if k <= z {
		bI = fC
		bJ = aM
		be = z
		bK = aT
		bL = aH
		bM = di
		goto ao
	}
	bc = k - z
	if bc <= 0 {
		do = fC
		dp = aM
		dq = bc
		dr = aH
		goto o
	}
	dj = bc & 7
	if uint32(z-k) <= 4294967288 {
		goto ce
	}
	fH = bc
	fI = aH
	fJ = 0
cf:
	dl = 2
	fK = dj
	dm = i + (fJ<<(uint(dl)%32) + z<<(uint(dl)%32) - j<<(uint(dl)%32))
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = 2
	fL = dm + 4
	dn = fK - 1
	if dn != 0 {
		fK = dn
		dm = fL
		goto cg
	}
	do = dn
	dp = fL
	dq = fH
	dr = fI
o:
	*(*int32)(unsafe.Add(a, uint32(u+16))) = k
	A = e
	D = h
	V = u
	W = do
	E = g
	X = dp
	x = c
	Y = z
	Z = k
	L = dq
	N = dr
	F = di
	v = T
	B = f
	O = l
	C = q
	P = n
	G = i
	H = j
	I = p
	Q = o
	goto a
ce:
	fD = 0
	dk = fD - bc&2147483640
	aU = c + z<<2
	fE = fD
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = 8589934594
	*(*int64)(unsafe.Add(a, uint32(aU))) = cj
	*(*int64)(unsafe.Add(a, uint32(aU+24))) = cj
	*(*int64)(unsafe.Add(a, uint32(aU+16))) = cj
	fF = 8
	*(*int64)(unsafe.Add(a, uint32(aU+fF))) = cj
	fG = aU + 32
	bd = fE - fF
	if bd != dk {
		aU = fG
		fE = bd
		goto ch
	}
	if dj == 0 {
		do = dj
		dp = fG
		dq = dk
		dr = bd
		goto o
	}
	fH = dk
	fI = bd
	fJ = 0 - bd
	goto cf
an:
	fM = base.B2i32(aV != k)
	if aV != k {
		dt = fM
		du = bE
		dv = bF
		bN = aV
		dw = bG
		dx = bH
		dy = ds
		goto aq
	}
	A = e
	D = h
	V = fM
	W = bE
	E = g
	X = bF
	x = c
	Y = aV
	Z = k
	L = bG
	N = bH
	F = 0
	v = T
	B = f
	O = l
	C = q
	P = n
	G = i
	H = j
	I = p
	Q = o
	goto a
ap:
	if be <= k {
		A = e
		D = h
		V = u
		W = bI
		E = g
		X = bJ
		x = c
		Y = be
		Z = k
		L = bK
		N = bL
		F = bM
		v = T
		B = f
		O = l
		C = q
		P = n
		G = i
		H = j
		I = p
		Q = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u+16))) = k
	A = e
	D = h
	V = u
	W = bI
	E = g
	X = bJ
	x = c
	Y = be
	Z = k
	L = bK
	N = bL
	F = bM
	v = T
	B = f
	O = l
	C = q
	P = n
	G = i
	H = j
	I = p
	Q = o
	goto a
ar:
	m.StepsLeft = b - 1
	Fn11187(m, e, f, 0, bN, k, k)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		ag = e
		ah = h
		ai = dt
		aj = du
		ak = g
		al = dv
		am = c
		an = bN
		ao = k
		ap = dw
		aq = dx
		ar = dy
		as = T
		at = f
		au = q
		az = n
		av = i
		aw = j
		ax = p
		aA = o
		ay = 6
		goto b
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	bU = fN
	goto aw
ax:
	m.StepsLeft = b - 1
	jD = Fn11191(m, bO, bT, bP, bQ, bS, bU)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		ag = bO
		ah = dz
		ai = bP
		aj = bQ
		ak = bR
		al = bU
		am = bS
		an = dA
		ao = dB
		ap = dC
		aq = dD
		ar = dE
		as = dF
		at = bT
		au = dH
		az = dS
		av = dI
		aw = dJ
		ax = dK
		aA = dT
		ay = 7
		goto b
	}
	fO = jD
	goto ay
az:
	dL = 4
	*(*int32)(unsafe.Add(a, uint32(D+dL))) = x
	bV = *(*int32)(unsafe.Add(a, uint32(B+dL)))
	fP = 8
	bW = *(*int32)(unsafe.Add(a, uint32(bV+fP)))
	fQ = 2
	aW = x + bW<<(uint(fQ)%32)
	aN = *(*int32)(unsafe.Add(a, uint32(A+fP)))
	fR = 28
	bX = aN - fR
	jG = *(*int32)(unsafe.Add(a, uint32(bV+dL)))
	if uint32(bX) <= uint32(aW+jG<<(uint(fQ)%32)+fR) {
		bY = A
		bZ = D
		b0 = bV
		b1 = aW
		b2 = E
		b3 = bW
		b4 = x
		b5 = bX
		b6 = aN
		b7 = L
		b8 = N
		b9 = F
		ca = v
		cb = B
		cc = O
		cd = C
		cl = P
		ce = G
		cf = H
		cg = I
		cm = Q
		goto e
	}
	jH = *(*int32)(unsafe.Add(a, uint32(C+4)))
	jI = *(*int32)(unsafe.Add(a, uint32(bV)))
	jJ = *(*int32)(unsafe.Add(a, uint32(C)))
	dM = bW - v
	if dM <= 0 {
		goto p
	}
	fS = dM & 7
	if uint32(v-bW) <= 4294967288 {
		goto ci
	}
	fW = 0
cj:
	fX = 2
	fY = fS
	dO = G + (v<<2 + fW<<(uint(fX)%32) - H<<(uint(fX)%32))
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = 2
	fZ = fY - 1
	if fZ != 0 {
		fY = fZ
		dO = dO + 4
		goto ck
	}
p:
	*(*int32)(unsafe.Add(a, uint32(aW))) = I
	f0 = aW + 8
	if E != 0 {
		goto cl
	}
	f1 = 572653569
cm:
	*(*int32)(unsafe.Add(a, uint32(f0))) = f1
	*(*int32)(unsafe.Add(a, uint32(aW+4))) = jH | 1
	f2 = 8
	*(*int64)(unsafe.Add(a, uint32(aN-f2))) = 0
	f3 = 12
	*(*int32)(unsafe.Add(a, uint32(aN-f3))) = f0
	*(*int32)(unsafe.Add(a, uint32(aN-20))) = B
	*(*int32)(unsafe.Add(a, uint32(aN-24))) = aW + f3
	*(*int32)(unsafe.Add(a, uint32(bX))) = jI + F<<2
	*(*int32)(unsafe.Add(a, uint32(aN-16))) = jJ
	*(*int32)(unsafe.Add(a, uint32(A+f2))) = bX
	m.StepsLeft = b
	return
ci:
	fT = 0
	fU = fT
	aX = x + v<<2
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = 8589934594
	*(*int64)(unsafe.Add(a, uint32(aX))) = ck
	*(*int64)(unsafe.Add(a, uint32(aX+24))) = ck
	*(*int64)(unsafe.Add(a, uint32(aX+16))) = ck
	fV = 8
	*(*int64)(unsafe.Add(a, uint32(aX+fV))) = ck
	dN = fU - fV
	if dN != fT-dM&2147483640 {
		fU = dN
		aX = aX + 32
		goto cn
	}
	if fS == 0 {
		goto p
	}
	fW = 0 - dN
	goto cj
cl:
	f1 = 572653825
	goto cm
aA:
	f4 = 0
	jL = m.G1
	if jL == 2 {
		goto co
	}
	f5 = f4
cp:
	jS = m.G1
	if jS == 2 {
		goto cq
	}
	f6 = f4
cr:
	jZ = m.G1
	if jZ == 0 {
		goto cs
	}
	dP = f5
ct:
	j1 = m.G1
	f9 = 0
	if base.B2i32(j1 == f9)|base.B2i32(f6 == f9) != 0 {
		goto cu
	}
cv:
	j3 = m.G1
	if j3 == 0 {
		goto cw
	}
cx:
	ke = m.G1
	if ke == 1 {
		ag = bY
		ah = bZ
		ai = b0
		aj = b1
		ak = b2
		al = b3
		am = b4
		an = b5
		ao = b6
		ap = b7
		aq = b8
		ar = b9
		as = ca
		at = cb
		au = cd
		az = cl
		av = ce
		aw = cf
		ax = cg
		aA = cm
		ay = 8
		goto b
	}
	goto aB
co:
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO - 4
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	f5 = jR
	goto cp
cy:
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = 0
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	gb = 4
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 + gb
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = dP
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + gb
	goto cx
cq:
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV - 4
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	f6 = jY
	goto cr
cs:
	j0 = m.G0
	f7 = j0 - 16
	m.G0 = f7
	f8 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(f7)+12)) = f8
	dP = f8
	goto ct
cu:
	ga = 1
	m.StepsLeft = b - 1
	Fn10730(m, dP, ga)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == ga {
		goto cy
	}
	goto cv
cw:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var H, ef, eg, eh, ei, ej, u, ek, el, em, en, eo, ep, eq, er, es int32
	var f, S, bg, d, cG, cH, cI, bh, cJ, et, eu, ev, ew, ex, ey, ez int32
	var h, eA, cK, cL, bi, b, cM, eB, eC, eD, bj, cN, cO, eE, cP, T int32
	var bk, bl, ak, eF, bm, al, eG, eH, cQ, am, bn, bo, eI, cR, U, eJ int32
	var eK, eL, eM, eN, I, eO, eP, eQ, eR, eS, eT, an, J, bp, cS, cT int32
	var cU, eU, eV, eW, eX, eY, eZ, e0, ao, e1, e2, bq, e3, ap, aq, br int32
	var e4, cV, e5, e6, bs, e7, bt, e8, e9, bu, bv, fa, bw, fb, fc, V int32
	var fd, fe, bx, ff, fg, fh, by, fi, bz, bA, bB, fj, fk, fl, fm, fn int32
	var fo, K, fp, fq, fr, cW, fs, cX, ft, cY, fu, cZ, c0, c1, t, g int32
	var c2, fv, fw, c3, c4, L, ar, W, fx, N, fy, fz, c5, fA, as, at int32
	var fB, fC, X, c6, fD, fE, A, c7, c8, au, av, bC, fF, bD, fG, c9 int32
	var aw, bE, fH, ax, fI, da, fJ, bF, db, Y, dc, fK, fL, B, dd, ay int32
	var bG, bH, bI, fM, de, fN, bJ, bK, bL, bM, fO, df, fP, e, az, dg int32
	var y, aA, fQ, aB, fR, aC, dh, di, dj, fS, fT, Z, fU, dk, fV, dl int32
	var fW, aD, aE, i, z, fX, fY, dm, aF, aG, fZ, dn, f0, do, aH, f1 int32
	var aI, f2, dp, f3, bN, dq, dr, aJ, bO, bP, f4, ds, f5, bQ, bR, bS int32
	var f6, dt, bT, f7, bU, bV, f8, f9, bW, ga, du, bX, aK, gb, gc, aa int32
	var gd, dv, ge, aL, aM, ab, C, gf, gg, bY, gh, bZ, b0, gi, gj, b1 int32
	var gk, dw, aN, aO, gl, b2, gm, dx, ac, b3, gn, gp, dy, aP, aQ, gq int32
	var dz, gr, dA, dB, gs, dC, gt, aR, ad, gu, b4, aS, gv, dD, gw, dE int32
	var dF, b5, O, ae, gx, af, gy, gz, gA, gB, gC, P, gD, gE, gF, gG int32
	var gH, gI, aT, Q, b6, dG, dH, dI, gJ, gK, gL, gM, gN, gO, gP, aU int32
	var gQ, gR, b7, gS, aV, aW, b8, gT, dJ, gU, gV, b9, gW, ca, gX, gY int32
	var cb, cc, gZ, cd, g0, g1, ag, g2, ce, g3, g4, g5, cf, g6, cg, ch int32
	var ci, g7, g8, g9, ha, hb, hc, R, hd, he, hf, dK, hg, v, hh, hi int32
	var dL, hj, aX, dM, cj, hk, ck, cl, hl, hm, cm, hn, dN, aY, aZ, ho int32
	var cn, hp, dO, ah, co, hq, hr, dP, a0, cp, cq, cr, hs, dQ, ht, a1 int32
	var a2, a3, a4, a5, hu, dR, hv, w, dS, dT, D, E, a6, cs, hw, hx int32
	var dU, hy, a7, a8, hz, hA, ai, dV, hB, hC, F, dW, a9, ba, ct, hD int32
	var dX, hE, dY, bb, cu, hF, bc, hG, dZ, hH, cv, d0, aj, d1, hI, hJ int32
	var G, d2, bd, cw, cx, cy, hK, d3, hL, cz, cA, cB, cC, hM, d4, hN int32
	var be, d5, d6, bf, d7, d8, d9, hO, hP, cD, hQ, ea, eb, cE, cF, ec int32
	var ed, hR, ee, hS, hT, j, k, l, n, o, p, q, r, s, hU, hV int32
	var hW, hX, hY, hZ, x, h0, h1, h2 int32
	var h3, h4 int64
	_, _ = fg, g4
	H = 0
	ef = m.G1
	if ef == 2 {
		goto u
	}
	f = l0
	S = l1
	bg = l2
	d = l3
	cG = H
	cH = H
	cI = H
	bh = H
	cJ = H
v:
	et = m.G1
	if et == 2 {
		goto w
	}
	h = H
x:
	eA = m.G1
	if eA == 0 {
		goto y
	}
	bi = bg
	b = cG
	cM = cH
z:
	eB = m.G1
	if eB == 0 {
		goto A
	}
	T = bi
	bk = cM
	bl = cI
	ak = cJ
B:
	eF = m.G1
	if eF == 0 {
		goto C
	}
	am = bk
	bn = bl
	bo = ak
D:
	eI = m.G1
	cR = 0
	if base.B2i32(eI == cR)|base.B2i32(h == cR) != 0 {
		goto E
	}
	cX = bn
F:
	ft = m.G1
	if ft == 0 {
		goto G
	}
	cZ = T
	c0 = am
H:
	c1 = cZ
	t = c0
	g = cX
	c2 = bo
I:
	fv = m.G1
	if fv == 0 {
		goto J
	}
	L = c1
	ar = bh
	W = c2
K:
	fx = m.G1
	if fx == 0 {
		goto L
	}
	N = ar
M:
	fy = m.G1
	if fy == 0 {
		goto N
	}
	as = S
	at = L
O:
	fB = m.G1
	if fB == 0 {
		goto P
	}
	au = as
	av = at
	bC = W
Q:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(h == 1) != 0 {
		goto R
	}
S:
	c9 = au
	aw = av
	bE = bC
T:
	fH = m.G1
	if fH != 0 {
		goto U
	}
	ax = base.B2i32(g == 0)
V:
	fI = m.G1
	if fI == 0 {
		goto W
	}
	ay = f
	bG = ax
	bH = aw
	bI = t
X:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(h == 2) != 0 {
		goto Y
	}
Z:
	bJ = ay
	bK = bG
	bL = bH
	bM = bI
n:
	fO = m.G1
	if fO == 0 {
		goto aa
	}
	e = bJ
	az = bK
	dg = bL
	y = bM
	aA = bE
ab:
	fQ = m.G1
	if fQ != 0 {
		goto ac
	}
	aB = base.B2i32(aA&64 == 0)
ad:
	fR = m.G1
	if fR == 0 {
		goto ae
	}
	aD = az
	aE = aB
	i = N
	z = aA
af:
	fX = m.G1
	if fX == 0 {
		goto ag
	}
	aF = aD
	aG = aE
ah:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(h == 3) != 0 {
		goto ai
	}
aj:
	do = aF
	aH = aG
ak:
	f1 = m.G1
	if f1 != 0 {
		goto al
	}
	aI = base.B2i32(g == 0)
am:
	f2 = m.G1
	if f2 == 0 {
		goto an
	}
	aJ = aI
	bO = aH
	bP = y
ao:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(h == 4) != 0 {
		goto ap
	}
aq:
	bQ = aJ
	bR = bO
	bS = bP
o:
	f6 = m.G1
	if f6 == 0 {
		goto ar
	}
	aL = bQ
	aM = bR
	ab = bS
	C = g
as:
	gf = m.G1
	if gf == 0 {
		goto at
	}
	aP = aL
	aQ = aM
au:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(h == 5) != 0 {
		goto av
	}
aw:
	dA = aP
	dB = aQ
ax:
	gs = m.G1
	if gs == 0 {
		goto ay
	}
	aR = dA
	ad = dB
az:
	gu = m.G1
	if gu == 0 {
		goto aA
	}
	b5 = aR
	O = ab
	ae = C
aB:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(h == 6) != 0 {
		goto aC
	}
	v = ad
aD:
	hh = m.G1
	if hh == 0 {
		goto aE
	}
	a0 = e
	cp = b5
	cq = O
	cr = ae
aF:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(h == 7) != 0 {
		goto aG
	}
aH:
	a1 = a0
	a2 = cp
	a3 = v
	a4 = cq
	a5 = cr
k:
	hu = m.G1
	if hu == 0 {
		goto aI
	}
	w = a1
	dS = a2
	dT = a3
	D = a4
	E = a5
	a6 = i
	cs = z
aJ:
	hw = m.G1
	if hw == 0 {
		goto aK
	}
	a7 = dS
	a8 = dT
aL:
	hz = m.G1
	if hz == 0 {
		goto aM
	}
	a9 = a7
	ba = a8
	ct = cs
aN:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(h == 8) != 0 {
		goto aO
	}
aP:
	dY = a9
	bb = ba
	cu = ct
aQ:
	hF = m.G1
	if hF != 0 {
		goto aR
	}
	bc = base.B2i32(E == 0)
aS:
	hG = m.G1
	if hG == 0 {
		goto aT
	}
	bd = w
	cw = bc
	cx = bb
	cy = D
aU:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(h == 9) != 0 {
		goto aV
	}
aW:
	cz = bd
	cA = cw
	cB = cx
	cC = cy
p:
	hM = m.G1
	if hM == 0 {
		goto aX
	}
	be = cz
	d5 = cA
	d6 = cB
	bf = cC
	d7 = E
	d8 = a6
	d9 = cu
aY:
	hO = m.G1
	if hO == 0 {
		goto aZ
	}
	cE = be
	cF = d5
	ec = d6
	ed = d
a0:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(h == 10) != 0 {
		goto a1
	}
a:
	hT = m.G1
	if hT == 0 {
		goto a2
	}
a3:
	m.StepsLeft = c
	return
u:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 36
	ej = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(u)))
	el = *(*int32)(unsafe.Add(a, uint32(u)+8))
	em = *(*int32)(unsafe.Add(a, uint32(u)+12))
	en = *(*int32)(unsafe.Add(a, uint32(u)+16))
	eo = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ep = *(*int32)(unsafe.Add(a, uint32(u)+24))
	eq = *(*int32)(unsafe.Add(a, uint32(u)+28))
	er = *(*int32)(unsafe.Add(a, uint32(u)+32))
	es = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f = ek
	S = es
	bg = el
	d = em
	cG = en
	cH = eo
	cI = ep
	bh = eq
	cJ = er
	goto v
b:
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = s
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 4
	hZ = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = r
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 36
	m.StepsLeft = c
	return
w:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	h = ez
	goto x
y:
	cK = m.G0
	cL = cK - 48
	m.G0 = cL
	bi = base.B2i32(bg != 6)
	b = cL
	cM = cK
	goto z
A:
	if bi == 0 {
		goto a4
	}
a5:
	bj = 8
	cN = *(*int32)(unsafe.Add(a, uint32(f+bj)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN+bj)))
	eE = *(*int32)(unsafe.Add(a, uint32(cO+bj)))
	cP = 0
	T = cO
	bk = cN
	bl = cP
	ak = base.B2i32(eE == cP)
	goto B
a4:
	eC = *(*int32)(unsafe.Add(a, uint32(d+4)))
	eD = *(*int32)(unsafe.Add(a, _consts[74]))
	if eC == eD {
		goto a
	}
	goto a5
C:
	if ak != 0 {
		c1 = T
		t = bk
		g = bl
		c2 = ak
		goto I
	}
	bm = 0
	al = *(*int32)(unsafe.Add(a, uint32(f+28)))
	eG = base.B2i32(al == bm)
	if al == bm {
		goto a6
	}
	eH = *(*int32)(unsafe.Add(a, uint32(al+12)))
	cQ = eH
a7:
	am = cQ
	bn = al
	bo = eG
	goto D
a6:
	cQ = bm
	goto a7
E:
	U = 0
	eJ = m.G1
	if eJ == 2 {
		goto a8
	}
	an = T
	J = am
	bp = U
	cS = U
	cT = U
	cU = U
a9:
	eU = m.G1
	if eU == 2 {
		goto ba
	}
	ao = U
bb:
	e1 = m.G1
	if e1 == 0 {
		goto bc
	}
	ap = cS
	aq = cT
	br = cU
bd:
	e4 = m.G1
	cV = 0
	if base.B2i32(e4 == cV)|base.B2i32(ao == cV) != 0 {
		goto be
	}
	bs = ap
bf:
	e7 = m.G1
	if e7 != 0 {
		goto bg
	}
	bt = base.B2i32(bs == 0)
bh:
	e8 = m.G1
	if e8 == 0 {
		goto bi
	}
	bv = bt
bj:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(ao == 1) != 0 {
		goto bk
	}
	V = bv
bl:
	fd = m.G1
	if fd == 0 {
		goto bm
	}
	bx = J
bn:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(ao == 2) != 0 {
		goto bo
	}
bp:
	by = V
q:
	fi = m.G1
	if fi == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fs = m.G1
	if fs == 1 {
		j = f
		k = S
		l = T
		n = d
		o = am
		p = bn
		q = bh
		r = bo
		s = 0
		goto b
	}
	cX = cW
	goto F
a8:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 24
	eN = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(I)))
	eP = *(*int32)(unsafe.Add(a, uint32(I)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(I)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(I)+16))
	eS = *(*int32)(unsafe.Add(a, uint32(I)+20))
	eT = *(*int32)(unsafe.Add(a, uint32(I)+4))
	an = eO
	J = eT
	bp = eP
	cS = eQ
	cT = eR
	cU = eS
	goto a9
l:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = bB
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 4
	fo = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(K))) = an
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = br
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 24
	cW = 0
	goto r
ba:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	ao = e0
	goto bb
bc:
	e2 = m.G0
	bq = e2 - 16
	m.G0 = bq
	m.StepsLeft = c - 1
	e3 = Fn8289(m, J)
	a = m.M
	c = m.StepsLeft
	ap = e3
	aq = bq
	br = bq + 12
	goto bd
be:
	m.StepsLeft = c - 1
	e5 = Fn9322(m, ap, an, br)
	a = m.M
	c = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		bz = J
		bA = ap
		bB = 0
		goto l
	}
	bs = e5
	goto bf
bg:
	bt = bs
	goto bh
bi:
	if bt == 0 {
		goto br
	}
	bu = 0
	if bp == bu {
		by = bu
		goto q
	}
	bv = bu
	goto bj
br:
	e9 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	by = e9
	goto q
bk:
	bw = 1
	m.StepsLeft = c - 1
	fb = Fn5554(m, bw, 20)
	a = m.M
	c = m.StepsLeft
	fc = m.G1
	if fc == bw {
		bz = J
		bA = bv
		bB = bw
		goto l
	}
	V = fb
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = 1
	m.StepsLeft = c - 1
	fe = Fn8289(m, J)
	a = m.M
	c = m.StepsLeft
	bx = fe
	goto bn
bo:
	m.StepsLeft = c - 1
	fg = Fn9325(m, bx, an, V)
	a = m.M
	c = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		bz = bx
		bA = V
		bB = 2
		goto l
	}
	goto bp
bq:
	m.G0 = aq + 16
	cW = by
	goto r
G:
	cY = f + 8
	fu = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = cY
	c0 = fu
	goto H
J:
	fw = *(*int32)(unsafe.Add(a, uint32(t+16)))
	c3 = *(*int32)(unsafe.Add(a, uint32(fw)))
	c4 = c3 & 2147418113
	L = c4
	ar = base.B2i32(c4 == 858980353)
	W = c3
	goto K
L:
	if ar != 0 {
		be = f
		d5 = S
		d6 = L
		bf = t
		d7 = g
		d8 = ar
		d9 = W
		goto aY
	}
	N = base.B2i32(L == 572653569)
	goto M
N:
	if N != 0 {
		e = f
		az = S
		dg = L
		y = t
		aA = W
		goto ab
	}
	if L != 286326785 {
		goto a
	}
	fz = *(*int32)(unsafe.Add(a, uint32(f+28)))
	c5 = *(*int32)(unsafe.Add(a, uint32(fz+12)))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(c5+20))))
	as = base.B2i32(fA&16 == 0)
	at = c5
	goto O
P:
	if as != 0 {
		c9 = as
		aw = at
		bE = W
		goto T
	}
	fC = *(*int32)(unsafe.Add(a, uint32(t+12)))
	X = 2
	if d == 0 {
		A = X
		goto c
	}
	if d&3 != 0 {
		A = X
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c6&31 != 26 {
		A = X
		goto c
	}
	fD = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if fD != 2 {
		A = X
		goto c
	}
	if c6&262144 != 0 {
		A = X
		goto c
	}
	fE = *(*int32)(unsafe.Add(a, uint32(d+4)))
	A = fE
c:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fC
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c7
	c8 = 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c8
	au = b + 4
	av = at + c8
	bC = A
	goto Q
R:
	bD = 1
	m.StepsLeft = c - 1
	Fn11396(m, au, av, bD)
	a = m.M
	c = m.StepsLeft
	fG = m.G1
	if fG == bD {
		j = f
		k = au
		l = av
		n = d
		o = t
		p = g
		q = N
		r = bC
		s = bD
		goto b
	}
	goto S
U:
	ax = c9
	goto V
W:
	if ax != 0 {
		bJ = f
		bK = ax
		bL = aw
		bM = t
		goto n
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	fJ = base.B2i32(da&16 == 0)
	if da&16 == 0 {
		bJ = f
		bK = fJ
		bL = aw
		bM = t
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, uint32(f+8)))
	db = *(*int32)(unsafe.Add(a, uint32(bF+12)))
	Y = 2
	if d == 0 {
		B = Y
		goto d
	}
	if d&3 != 0 {
		B = Y
		goto d
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)))
	if dc&31 != 26 {
		B = Y
		goto d
	}
	fK = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if fK != 2 {
		B = Y
		goto d
	}
	if dc&262144 != 0 {
		B = Y
		goto d
	}
	fL = *(*int32)(unsafe.Add(a, uint32(d+4)))
	B = fL
d:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dd
	ay = b + 4
	bG = B
	bH = bF
	bI = db
	goto X
Y:
	de = 1
	m.StepsLeft = c - 1
	Fn11396(m, ay, g, de)
	a = m.M
	c = m.StepsLeft
	fN = m.G1
	if fN == de {
		j = ay
		k = bG
		l = bH
		n = d
		o = bI
		p = g
		q = N
		r = bE
		s = 2
		goto b
	}
	goto Z
aa:
	if d == 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	if df&31 != 26 {
		goto a
	}
	fP = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if fP != 2 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = df | 262144
	goto a
ac:
	aB = dg
	goto ad
ae:
	if aB != 0 {
		w = e
		dS = az
		dT = aB
		D = y
		E = g
		a6 = N
		cs = aA
		goto aJ
	}
	aC = 2
	dh = 0
	di = base.B2i32(d == dh) | base.B2i32(d&3 != dh)
	if di != 0 {
		Z = aC
		goto g
	}
	dj = *(*int32)(unsafe.Add(a, uint32(d)))
	if dj&31 != 26 {
		Z = aC
		goto g
	}
	if dj&262144 != 0 {
		Z = aC
		goto g
	}
	fS = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if fS != 2 {
		Z = aC
		goto g
	}
	fT = *(*int32)(unsafe.Add(a, uint32(d+4)))
	Z = fT
g:
	if az != 0 {
		goto bs
	}
	dk = Z
bt:
	fV = *(*int32)(unsafe.Add(a, uint32(e+28)))
	dl = *(*int32)(unsafe.Add(a, uint32(fV+12)))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(dl+21))))
	aD = base.B2i32(fW&2 == 0)
	aE = dl
	i = dk
	z = di
	goto af
bs:
	fU = *(*int32)(unsafe.Add(a, uint32(d+4)))
	dk = fU
	goto bt
ag:
	if aD != 0 {
		do = aD
		aH = aE
		goto ak
	}
	fY = *(*int32)(unsafe.Add(a, uint32(y+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 512
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dm
	aF = b + 4
	aG = aE + 16
	goto ah
ai:
	dn = 1
	m.StepsLeft = c - 1
	Fn11396(m, aF, aG, dn)
	a = m.M
	c = m.StepsLeft
	f0 = m.G1
	if f0 == dn {
		j = e
		k = aF
		l = aG
		n = d
		o = y
		p = g
		q = i
		r = z
		s = 3
		goto b
	}
	goto aj
al:
	aI = do
	goto am
an:
	if aI != 0 {
		bQ = aI
		bR = aH
		bS = y
		goto o
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	f3 = base.B2i32(dp&2 == 0)
	if dp&2 == 0 {
		bQ = f3
		bR = aH
		bS = y
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e+8)))
	dq = *(*int32)(unsafe.Add(a, uint32(bN+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 512
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dr
	aJ = b + 4
	bO = bN
	bP = dq
	goto ao
ap:
	ds = 1
	m.StepsLeft = c - 1
	Fn11396(m, aJ, g, ds)
	a = m.M
	c = m.StepsLeft
	f5 = m.G1
	if f5 == ds {
		j = e
		k = aJ
		l = bO
		n = d
		o = bP
		p = g
		q = i
		r = z
		s = 4
		goto b
	}
	goto aq
ar:
	dt = *(*int32)(unsafe.Add(a, uint32(e+8)))
	bT = *(*int32)(unsafe.Add(a, uint32(dt+16)))
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if f7&2 == 0 {
		goto bu
	}
	du = bT
bv:
	bX = 0
	aK = *(*int32)(unsafe.Add(a, uint32(du-8)))
	if aK == bX {
		aa = bX
		goto h
	}
	gb = *(*int32)(unsafe.Add(a, uint32(aK)))
	switch int32(uint32(gb)>>12)&31 - 2 {
	case 0:
		goto bw
	default:
		aa = bX
	case 4:
		goto bx
	}
h:
	gd = *(*int32)(unsafe.Add(a, uint32(e+28)))
	dv = *(*int32)(unsafe.Add(a, uint32(gd+12)))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(dv+20))))
	aL = base.B2i32(ge&16 == 0)
	aM = dv
	ab = aa
	C = dt
	goto as
bu:
	bU = bT
by:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(bU-8)))
	if bV != 0 {
		goto bz
	}
bA:
	f9 = *(*int32)(unsafe.Add(a, uint32(bU-4)))
	bW = f9 & -4
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if ga&2 == 0 {
		bU = bW
		goto by
	}
	du = bW
	goto bv
bz:
	f8 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if f8&126976 == 24576 {
		aa = bV
		goto h
	}
	goto bA
bw:
	gc = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	aa = gc
	goto h
bx:
	aa = aK
	goto h
at:
	if aL != 0 {
		dA = aL
		dB = aM
		goto ax
	}
	gg = *(*int32)(unsafe.Add(a, uint32(C+12)))
	bY = *(*int32)(unsafe.Add(a, uint32(C+16)))
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if gh&2 == 0 {
		goto bB
	}
	dw = bY
bC:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, uint32(dw-8)))
	if aO == aN {
		ac = aN
		goto i
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aO)))
	switch int32(uint32(gl)>>12)&31 - 2 {
	case 0:
		goto bD
	default:
		ac = aN
	case 4:
		goto bE
	}
i:
	b3 = ac
bF:
	gn = *(*int32)(unsafe.Add(a, uint32(b3+8)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn+32)))
	h3 = *(*int64)(unsafe.Add(a, uint32(b3+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gp
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	dy = 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dy
	aP = b + 4
	aQ = aM + dy
	goto au
bB:
	bZ = bY
bG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ-8)))
	if b0 != 0 {
		goto bH
	}
bI:
	gj = *(*int32)(unsafe.Add(a, uint32(bZ-4)))
	b1 = gj & -4
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if gk&2 == 0 {
		bZ = b1
		goto bG
	}
	dw = b1
	goto bC
bH:
	gi = *(*int32)(unsafe.Add(a, uint32(b0)))
	if gi&126976 == 24576 {
		ac = b0
		goto i
	}
	goto bI
bD:
	b2 = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	if b2 == 0 {
		ac = aN
		goto i
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b2)))
	if gm&126976 == 24576 {
		goto bJ
	}
	dx = 0
bK:
	ac = dx
	goto i
bE:
	b3 = aO
	goto bF
bJ:
	dx = b2
	goto bK
av:
	dz = 1
	m.StepsLeft = c - 1
	Fn11396(m, aP, aQ, dz)
	a = m.M
	c = m.StepsLeft
	gr = m.G1
	if gr == dz {
		j = e
		k = aP
		l = aQ
		n = d
		o = ab
		p = C
		q = i
		r = z
		s = 5
		goto b
	}
	goto aw
ay:
	dC = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	gt = *(*int32)(unsafe.Add(a, uint32(dC+24)))
	aR = base.B2i32(gt == 0)
	ad = dC
	goto az
aA:
	if aR != 0 {
		a1 = e
		a2 = aR
		a3 = ad
		a4 = ab
		a5 = C
		goto k
	}
	b4 = 0
	aS = *(*int32)(unsafe.Add(a, uint32(e+28)))
	gv = base.B2i32(aS == b4)
	if aS == b4 {
		goto bL
	}
	dD = aS + 12
	gw = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = dD
	dF = gw
bM:
	b5 = dE
	O = dF
	ae = aS
	goto aB
bL:
	dE = gv
	dF = b4
	goto bM
aC:
	af = 0
	gy = m.G1
	if gy == 2 {
		goto bN
	}
	aT = ad
	Q = O
	b6 = af
	dG = af
	dH = af
	dI = af
bO:
	gJ = m.G1
	if gJ == 2 {
		goto bP
	}
	aU = af
bQ:
	gQ = m.G1
	if gQ == 0 {
		goto bR
	}
	aV = dG
	aW = dH
	b8 = dI
bS:
	gT = m.G1
	dJ = 0
	if base.B2i32(gT == dJ)|base.B2i32(aU == dJ) != 0 {
		goto bT
	}
	b9 = aV
bU:
	gW = m.G1
	if gW != 0 {
		goto bV
	}
	ca = base.B2i32(b9 == 0)
bW:
	gX = m.G1
	if gX == 0 {
		goto bX
	}
	cc = ca
bY:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(aU == 1) != 0 {
		goto bZ
	}
	ag = cc
b0:
	g2 = m.G1
	if g2 == 0 {
		goto b1
	}
	ce = Q
b2:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(aU == 2) != 0 {
		goto b3
	}
b4:
	cf = ag
s:
	g6 = m.G1
	if g6 == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hg = m.G1
	if hg == 1 {
		j = e
		k = b5
		l = ad
		n = d
		o = O
		p = ae
		q = i
		r = z
		s = 6
		goto b
	}
	v = dK
	goto aD
bN:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 24
	gC = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(gC)))
	gD = *(*int32)(unsafe.Add(a, uint32(P)))
	gE = *(*int32)(unsafe.Add(a, uint32(P)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(P)+12))
	gG = *(*int32)(unsafe.Add(a, uint32(P)+16))
	gH = *(*int32)(unsafe.Add(a, uint32(P)+20))
	gI = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aT = gD
	Q = gI
	b6 = gE
	dG = gF
	dH = gG
	dI = gH
	goto bO
m:
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ci
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 4
	hc = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aT
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ch
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = b8
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 24
	dK = 0
	goto t
bP:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 4
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	aU = gP
	goto bQ
bR:
	gR = m.G0
	b7 = gR - 16
	m.G0 = b7
	m.StepsLeft = c - 1
	gS = Fn8289(m, Q)
	a = m.M
	c = m.StepsLeft
	aV = gS
	aW = b7
	b8 = b7 + 12
	goto bS
bT:
	m.StepsLeft = c - 1
	gU = Fn9322(m, aV, aT, b8)
	a = m.M
	c = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		cg = Q
		ch = aV
		ci = 0
		goto m
	}
	b9 = gU
	goto bU
bV:
	ca = b9
	goto bW
bX:
	if ca == 0 {
		goto b6
	}
	cb = 0
	if b6 == cb {
		cf = cb
		goto s
	}
	cc = cb
	goto bY
b6:
	gY = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	cf = gY
	goto s
bZ:
	cd = 1
	m.StepsLeft = c - 1
	g0 = Fn5554(m, cd, 20)
	a = m.M
	c = m.StepsLeft
	g1 = m.G1
	if g1 == cd {
		cg = Q
		ch = cc
		ci = cd
		goto m
	}
	ag = g0
	goto b0
b1:
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = 2
	ce = Q + 36
	goto b2
b3:
	m.StepsLeft = c - 1
	g4 = Fn9325(m, ce, aT, ag)
	a = m.M
	c = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		cg = ce
		ch = ag
		ci = 2
		goto m
	}
	goto b4
b5:
	m.G0 = aW + 16
	dK = cf
	goto t
aE:
	hi = base.B2i32(v == 0)
	if v == 0 {
		a1 = e
		a2 = hi
		a3 = v
		a4 = O
		a5 = ae
		goto k
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(v+4))))
	hj = base.B2i32(dL&16 == 0)
	if dL&16 == 0 {
		a1 = e
		a2 = hj
		a3 = v
		a4 = O
		a5 = ae
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e+8)))
	dM = *(*int32)(unsafe.Add(a, uint32(aX+12)))
	cj = *(*int32)(unsafe.Add(a, uint32(aX+16)))
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if hk&2 == 0 {
		goto b7
	}
	dN = cj
b8:
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(dN-8)))
	if aZ == aY {
		ah = aY
		goto j
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aZ)))
	switch int32(uint32(ho)>>12)&31 - 2 {
	case 0:
		goto b9
	default:
		ah = aY
	case 4:
		goto ca
	}
j:
	co = ah
cb:
	hq = *(*int32)(unsafe.Add(a, uint32(co+8)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq+32)))
	dP = co + 12
	h4 = *(*int64)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hr
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dM
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	a0 = b + 4
	cp = dP
	cq = aX
	cr = dM
	goto aF
b7:
	ck = cj
cc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ck-8)))
	if cl != 0 {
		goto cd
	}
ce:
	hm = *(*int32)(unsafe.Add(a, uint32(ck-4)))
	cm = hm & -4
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if hn&2 == 0 {
		ck = cm
		goto cc
	}
	dN = cm
	goto b8
cd:
	hl = *(*int32)(unsafe.Add(a, uint32(cl)))
	if hl&126976 == 24576 {
		ah = cl
		goto j
	}
	goto ce
b9:
	cn = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	if cn == 0 {
		ah = aY
		goto j
	}
	hp = *(*int32)(unsafe.Add(a, uint32(cn)))
	if hp&126976 == 24576 {
		goto cf
	}
	dO = 0
cg:
	ah = dO
	goto j
ca:
	co = aZ
	goto cb
cf:
	dO = cn
	goto cg
aG:
	dQ = 1
	m.StepsLeft = c - 1
	Fn11396(m, a0, v, dQ)
	a = m.M
	c = m.StepsLeft
	ht = m.G1
	if ht == dQ {
		j = a0
		k = cp
		l = v
		n = d
		o = cq
		p = cr
		q = i
		r = z
		s = 7
		goto b
	}
	goto aH
aI:
	if z != 0 {
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(d)))
	if dR&31 != 26 {
		goto a
	}
	hv = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if hv != 2 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dR | 262144
	goto a
aK:
	hx = *(*int32)(unsafe.Add(a, uint32(w+28)))
	dU = *(*int32)(unsafe.Add(a, uint32(hx+12)))
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(dU+21))))
	a7 = base.B2i32(hy&2 == 0)
	a8 = dU
	goto aL
aM:
	if a7 != 0 {
		dY = a7
		bb = a8
		cu = cs
		goto aQ
	}
	hA = *(*int32)(unsafe.Add(a, uint32(D+12)))
	ai = 2
	if d == 0 {
		F = ai
		goto e
	}
	if d&3 != 0 {
		F = ai
		goto e
	}
	dV = *(*int32)(unsafe.Add(a, uint32(d)))
	if dV&31 != 26 {
		F = ai
		goto e
	}
	hB = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if hB != 2 {
		F = ai
		goto e
	}
	if dV&262144 != 0 {
		F = ai
		goto e
	}
	hC = *(*int32)(unsafe.Add(a, uint32(d+4)))
	F = hC
e:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hA
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 512
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dW
	a9 = b + 4
	ba = a8 + 16
	ct = F
	goto aN
aO:
	dX = 1
	m.StepsLeft = c - 1
	Fn11396(m, a9, ba, dX)
	a = m.M
	c = m.StepsLeft
	hE = m.G1
	if hE == dX {
		j = w
		k = a9
		l = ba
		n = d
		o = D
		p = E
		q = a6
		r = ct
		s = 8
		goto b
	}
	goto aP
aR:
	bc = dY
	goto aS
aT:
	if bc != 0 {
		cz = w
		cA = bc
		cB = bb
		cC = D
		goto p
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(E+5))))
	hH = base.B2i32(dZ&2 == 0)
	if dZ&2 == 0 {
		cz = w
		cA = hH
		cB = bb
		cC = D
		goto p
	}
	cv = *(*int32)(unsafe.Add(a, uint32(w+8)))
	d0 = *(*int32)(unsafe.Add(a, uint32(cv+12)))
	aj = 2
	if d == 0 {
		G = aj
		goto f
	}
	if d&3 != 0 {
		G = aj
		goto f
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d1&31 != 26 {
		G = aj
		goto f
	}
	hI = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if hI != 2 {
		G = aj
		goto f
	}
	if d1&262144 != 0 {
		G = aj
		goto f
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	G = hJ
f:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 512
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d2
	bd = b + 4
	cw = G
	cx = cv
	cy = d0
	goto aU
aV:
	d3 = 1
	m.StepsLeft = c - 1
	Fn11396(m, bd, E, d3)
	a = m.M
	c = m.StepsLeft
	hL = m.G1
	if hL == d3 {
		j = bd
		k = cw
		l = cx
		n = d
		o = cy
		p = E
		q = a6
		r = cu
		s = 9
		goto b
	}
	goto aW
aX:
	if d == 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d4&31 != 26 {
		goto a
	}
	hN = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if hN != 2 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = d4 | 262144
	goto a
aZ:
	hP = *(*int32)(unsafe.Add(a, uint32(be+28)))
	cD = *(*int32)(unsafe.Add(a, uint32(hP+12)))
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(cD+20))))
	if hQ&4 == 0 {
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, uint32(bf+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 10
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = be
	eb = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	cE = b + eb
	cF = cD + 16
	ec = cD
	ed = ea
	goto a0
a1:
	ee = 1
	m.StepsLeft = c - 1
	Fn11396(m, cE, cF, ee)
	a = m.M
	c = m.StepsLeft
	hS = m.G1
	if hS == ee {
		j = cE
		k = cF
		l = ec
		n = ed
		o = bf
		p = d7
		q = d8
		r = d9
		s = 10
		goto b
	}
	goto a
a2:
	m.G0 = b + 48
	goto a3
}
func Fn11354(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, fU, fV, fW, fX, fY, O, fZ, f0, f1, f2, f3, f4, f5, f6, f7 int32
	var f8, f9, U, dY, P, aI, e, K, N, aJ, dZ, aK, y, ga, gb, gc int32
	var gd, ge, gf, gg, z, gh, gi, d0, bq, h, gj, d1, d2, gk, d3, d4 int32
	var d5, d6, cg, br, ac, gl, aL, gm, d7, ch, ci, cj, gn, d8, gp, gq int32
	var d9, ck, gr, ea, gs, eb, cl, aM, gt, ec, gu, gv, c, ed, ap, V int32
	var gw, ee, gx, ef, gy, eg, bs, bt, gz, eh, cm, aN, gA, gB, gC, gD int32
	var gE, gF, ei, gG, gH, bu, cn, gI, co, gJ, gK, gL, gM, gN, gO, gP int32
	var gQ, ej, gR, gS, ek, gT, gU, gV, gW, gX, gY, gZ, el, g0, g1, g2 int32
	var em, en, g3, cp, g4, cq, eo, g5, cr, g6, g7, g8, ep, cs, bv, g9 int32
	var ha, hb, eq, er, bw, f, hc, hd, ct, he, hf, hg, au, es, hh, et int32
	var hi, eu, ev, hj, av, ew, hk, ex, hl, cu, ey, ez, bx, aw, d, aO int32
	var i, hm, by, eA, cv, ax, hn, ho, hp, cw, hq, cx, hr, cy, hs, cz int32
	var cA, aj, cB, cC, cD, eB, cE, ht, eC, eD, aP, aQ, aR, hu, cF, eE int32
	var eF, eG, hv, cG, aq, J, hw, hx, eH, ay, hy, eI, hz, eJ, hA, aS int32
	var eK, hB, bz, hC, hD, aT, ak, ad, hE, eL, hF, hG, hH, aU, hI, cH int32
	var hJ, hK, hL, bA, hM, eM, eN, eO, hN, cI, hO, eP, aV, hP, cJ, hQ int32
	var eQ, cK, bB, hR, hS, eR, bC, ae, Q, W, hT, bD, hU, eS, hV, hW int32
	var bE, hX, eT, eU, hY, bF, aW, hZ, eV, h0, h1, bG, h2, eW, eX, eY int32
	var eZ, h3, af, cL, e0, h4, cM, e1, h5, cN, e2, h6, bH, e3, e4, e5 int32
	var e6, e7, cO, cP, cQ, e8, e9, h7, h8, az, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, h9, ia, ib, fa, cR, cS, cT, cU, cV, cW, cX, cY, ic, id int32
	var bI, ie, ig, ih, cZ, bJ, bK, bL, bM, bN, bO, bP, bQ, ii, ij, bR int32
	var ik, il, im, fb, c0, c1, c2, c3, c4, c5, c6, c7, in, io, bS, ip int32
	var iq, ir, E, I, G, A, B, H, F, j, C, is, ar, it, a5, iu int32
	var c8, iv, iw, ix, iy, iz, bT, iA, iB, iC, iD, a6, c9, fc, da, iE int32
	var iF, iG, iH, iI, iJ, iK, bU, iL, iM, db, as, iN, fd, iO, iP, dc int32
	var iQ, fe, iR, ff, bV, bW, iS, iT, fg, iU, a7, iV, iW, dd, iX, iY int32
	var iZ, fh, i0, de, df, dg, i1, i2, i3, i4, i5, i6, bX, i7, i8, i9 int32
	var fi, ja, aA, jb, dh, jc, jd, je, jf, jg, aB, jh, ji, jj, jk, jl int32
	var jm, di, dj, dk, bY, fj, fk, jn, jo, jp, jq, jr, js, jt, fl, ju int32
	var jv, dl, fm, dm, dn, jw, fn, jx, jy, fo, jz, jA, jB, jC, jD, jE int32
	var jF, aC, jG, jH, jI, fp, jJ, do, jK, dp, dq, dr, jL, jM, bZ, jN int32
	var jO, jP, a8, ds, a9, at, ba, bb, bc, bd, be, bf, bg, b0, jQ, dt int32
	var du, jR, fq, jS, jT, jU, jV, jW, dv, jX, jY, jZ, b1, dw, fr, j0 int32
	var j1, j2, j3, j4, j5, j6, fs, j7, j8, dx, j9, ft, fu, ka, kb, fv int32
	var kc, kd, ke, kf, kg, kh, ki, dy, kj, kk, kl, fw, km, fx, al, dz int32
	var dA, ag, am, dB, Z, X, ah, L, Y, aa, kn, fy, fz, bh, bi, bj int32
	var ko, fA, kp, kq, kr, b2, ks, fB, fC, fD, kt, fE, fF, fG, fH, fI int32
	var bk, ai, aD, ku, b3, kv, b4, kw, kx, ky, bl, kz, fJ, kA, kB, b5 int32
	var bm, bn, kC, kD, kE, b6, kF, fK, fL, fM, dC, dD, kG, b7, kH, b8 int32
	var kI, kJ, kK, kL, kM, aE, kN, kO, kP, kQ, kR, kS, an, aF, b9, fN int32
	var dE, dF, kT, kU, kV, kW, kX, kY, kZ, ca, k0, k1, cb, k2, fO, k3 int32
	var k4, ao, k5, fP, k6, k7, dG, aG, cc, k8, k9, fQ, la, lb, dH, lc int32
	var ld, le, lf, fR, dI, dJ, dK, dL, dM, lg, lh, li, lj, lk, ll, aH int32
	var lm, ln, lo, fS, lp, dN, lq, fT, dO, dP, dQ, lr, ls, cd, lt, lu int32
	var lv, dR, dS, dT, dU, lw, lx, dV, ly, lz, lA, k, l, n, o, p int32
	var q, r, s, t, u, v, w, lB, lC, lD, lE, lF, lG, R, lH, lI int32
	var lJ int32
	var lK, S, ce, g, bo, dW, cf, dX, D, bp, ab, lL, lM, x int64
	T = 0
	fU = m.G1
	if fU == 2 {
		goto v
	}
	U = l0
	dY = T
	P = T
	aI = T
	e = T
	K = T
	N = T
	aJ = T
	dZ = T
	aK = T
	y = T
	S = 0
w:
	ga = m.G1
	if ga == 2 {
		goto x
	}
	z = T
y:
	gh = m.G1
	if gh == 0 {
		goto z
	}
	bq = dY
	h = dZ
A:
	gj = m.G1
	if gj == 0 {
		goto B
	}
	d6 = bq
	cg = aI
	br = aJ
	ac = aK
C:
	gl = m.G1
	if gl == 0 {
		goto D
	}
	ci = d6
	cj = cg
E:
	gn = m.G1
	d8 = 0
	if base.B2i32(gn == d8)|base.B2i32(z == d8) != 0 {
		goto F
	}
G:
	gq = m.G1
	if gq == 0 {
		goto H
	}
	d9 = ci
	ck = cj
I:
	gr = m.G1
	if gr == 0 {
		goto J
	}
	c = U
	ed = d9
	ap = ck
	V = br
K:
	gw = m.G1
	if gw == 0 {
		goto L
	}
	bs = ed
	bt = ap
M:
	gz = m.G1
	if gz == 0 {
		goto N
	}
	cm = bs
	aN = bt
O:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(z == 1) != 0 {
		goto P
	}
	cp = cm
Q:
	g4 = m.G1
	if g4 == 0 {
		goto R
	}
	cq = cp
	eo = aN
S:
	g5 = m.G1
	if g5 != 0 {
		goto T
	}
	cr = 0
U:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(z == 2) != 0 {
		goto V
	}
	ep = cq
W:
	cs = ep
	bv = cr
X:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(z == 3) != 0 {
		goto Y
	}
	eq = ac
Z:
	er = cs
	bw = bv
	f = eq
aa:
	hc = m.G1
	if hc == 0 {
		goto ab
	}
	bx = er
	aw = P
	d = bw
	aO = N
	i = V
	g = S
ac:
	hm = m.G1
	if hm == 0 {
		goto ad
	}
	cv = bx
	ax = K
ae:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(z == 4) != 0 {
		goto af
	}
	cw = aO
ag:
	hq = m.G1
	if hq == 0 {
		goto ah
	}
	cG = cv
	aq = ax
	J = cw
i:
	hw = m.G1
	if hw == 0 {
		goto ai
	}
	aT = cG
	ak = aw
	ad = aq
aj:
	hE = m.G1
	if aT != 0 {
		goto ak
	}
	eL = 1
al:
	if eL != 0 {
		goto am
	}
	cH = aT
an:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(z == 6) != 0 {
		goto ao
	}
	bA = cH
ap:
	hM = m.G1
	if hM == 0 {
		goto aq
	}
	eN = bA
ar:
	eO = eN
as:
	hN = m.G1
	if hN != 0 {
		goto at
	}
	cI = c
au:
	hO = m.G1
	if hO == 0 {
		goto av
	}
	bC = eO
	ae = cI
	Q = ad
	W = J
aw:
	hT = m.G1
	if hT == 0 {
		goto ax
	}
	bD = bC
ay:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(z == 7) != 0 {
		goto az
	}
	bE = bD
aA:
	hX = m.G1
	if hX == 0 {
		goto aB
	}
	eU = bE
aC:
	hY = m.G1
	if hY == 0 {
		goto aD
	}
	bF = eU
	aW = e
aE:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(z == 8) != 0 {
		goto aF
	}
	bG = bF
aG:
	h2 = m.G1
	if h2 == 0 {
		goto aH
	}
	eX = bG
aI:
	eY = eX
	eZ = aW
aJ:
	h3 = m.G1
	if h3 == 0 {
		goto aK
	}
	e5 = eY
	e6 = ae
	e7 = eZ
aL:
	cO = e5
	cP = e6
	cQ = e7
	e8 = Q
	e9 = W
aM:
	h7 = m.G1
	if h7 == 0 {
		goto aN
	}
	az = c
	aX = cO
	aY = cP
	aZ = d
	a0 = cQ
	a1 = e8
	a2 = e9
	a3 = i
	a4 = f
	bo = g
d:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(z == 9) != 0 {
		goto aO
	}
aP:
	ib = m.G1
	if ib == 0 {
		goto aQ
	}
	fa = az
	cR = aX
	cS = aY
	cT = aZ
	cU = a0
	cV = a1
	cW = a2
	cX = a3
	cY = a4
	dW = bo
aR:
	ic = m.G1
	if ic == 0 {
		goto aS
	}
	bI = fa
aT:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(z == 10) != 0 {
		goto aU
	}
aV:
	ih = m.G1
	if ih == 0 {
		goto aW
	}
	cZ = bI
	bJ = cR
	bK = cS
	bL = cT
	bM = cU
	bN = cV
	bO = cW
	bP = cX
	bQ = cY
	cf = dW
j:
	ii = m.G1
	if ii == 0 {
		goto aX
	}
	bR = cZ
aY:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(z == 11) != 0 {
		goto aZ
	}
a0:
	im = m.G1
	if im == 0 {
		goto a1
	}
	fb = bR
	c0 = bJ
	c1 = bK
	c2 = bL
	c3 = bM
	c4 = bN
	c5 = bO
	c6 = bP
	c7 = bQ
	dX = cf
a2:
	in = m.G1
	if in == 0 {
		goto a3
	}
	bS = fb
a4:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(z == 12) != 0 {
		goto a5
	}
a6:
	ir = m.G1
	if ir == 0 {
		goto a7
	}
	E = bS
	I = c0
	G = c1
	A = c2
	B = c3
	H = c4
	F = c5
	j = c6
	C = c7
	D = dX
b:
	is = m.G1
	if is != 0 {
		goto a8
	}
	ar = base.B2i32(j == 2)
a9:
	it = m.G1
	if it == 0 {
		goto ba
	}
	a5 = H
bb:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(z == 13) != 0 {
		goto bc
	}
	aA = G
bd:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(z == 14) != 0 {
		goto be
	}
	do = F
bf:
	jK = m.G1
	if jK == 0 {
		al = E
		dz = ar
		dA = aA
		ag = A
		am = z
		dB = B
		Z = a5
		X = do
		ah = j
		L = h
		Y = C
		ab = D
		aa = j
		goto k
	}
	dp = aA
	dq = a5
	dr = do
bg:
	jL = m.G1
	if jL == 0 {
		goto bh
	}
	bZ = E
bi:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(z == 15) != 0 {
		goto bj
	}
bk:
	jP = m.G1
	if jP == 0 {
		goto bl
	}
	a8 = bZ
	ds = ar
	a9 = dp
	at = A
	ba = z
	bb = B
	bc = dq
	bd = dr
	be = j
	bf = h
	bg = C
	b0 = y
	bp = D
l:
	jQ = m.G1
	if jQ == 0 {
		goto bm
	}
	du = ds
bn:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(ba == 16) != 0 {
		goto bo
	}
	fx = b0
bp:
	al = a8
	dz = du
	dA = a9
	ag = at
	am = ba
	dB = bb
	Z = bc
	X = bd
	ah = be
	L = bf
	Y = bg
	ab = bp
	aa = fx
k:
	kn = m.G1
	if kn == 0 {
		goto bq
	}
	bh = dz
	bi = dA
	bj = dB
br:
	ko = m.G1
	if bh != 0 {
		goto bs
	}
	fA = 1
bt:
	if fA != 0 {
		goto bu
	}
	fI = al
	bk = bh
	ai = bi
	aD = bj
bv:
	ku = m.G1
	if ku != 0 {
		goto bw
	}
	b3 = base.B2i32(ai&32 == 0)
bx:
	kv = m.G1
	if kv == 0 {
		goto by
	}
	b4 = b3
bz:
	kw = m.G1
	if base.B2i32(kw == 0)|base.B2i32(am == 18) != 0 {
		goto bA
	}
	bl = b4
bB:
	kz = m.G1
	if kz == 0 {
		goto bC
	}
	fJ = bl
bD:
	kA = m.G1
	if kA == 0 {
		goto bE
	}
	b5 = fJ
	bm = bk
	bn = aD
bF:
	kC = m.G1
	if base.B2i32(kC == 0)|base.B2i32(am == 19) != 0 {
		goto bG
	}
	b6 = b5
bH:
	kF = m.G1
	if kF == 0 {
		goto bI
	}
	fL = b6
bJ:
	fM = fL
	dC = bm
	dD = bn
bK:
	kG = m.G1
	if kG != 0 {
		goto bL
	}
	b7 = L + 16
bM:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(am == 20) != 0 {
		goto bN
	}
	dN = b7
bO:
	lq = m.G1
	if lq == 0 {
		goto bP
	}
	fT = dN
	dO = dC
	dP = ai
	dQ = dD
bQ:
	lr = m.G1
	if lr == 0 {
		goto bR
	}
	cd = fT
bS:
	lt = m.G1
	if base.B2i32(lt == 0)|base.B2i32(am == 21) != 0 {
		goto bT
	}
bU:
	lv = m.G1
	if lv == 0 {
		goto bV
	}
	dR = cd
	dS = dO
	dT = dP
	dU = dQ
m:
	lw = m.G1
	if lw == 0 {
		goto bW
	}
	dV = dR
bX:
	ly = m.G1
	if base.B2i32(ly == 0)|base.B2i32(am == 22) != 0 {
		goto bY
	}
bZ:
	lA = m.G1
	if lA == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 52
	fY = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(fY)))
	fZ = *(*int32)(unsafe.Add(a, uint32(O)))
	f0 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(O)+16))
	f3 = *(*int32)(unsafe.Add(a, uint32(O)+20))
	f4 = *(*int32)(unsafe.Add(a, uint32(O)+24))
	f5 = *(*int32)(unsafe.Add(a, uint32(O)+28))
	f6 = *(*int32)(unsafe.Add(a, uint32(O)+32))
	f7 = *(*int32)(unsafe.Add(a, uint32(O)+36))
	f8 = *(*int32)(unsafe.Add(a, uint32(O)+40))
	lK = *(*int64)(unsafe.Add(a, uint32(O)+44))
	f9 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	U = fZ
	dY = f9
	P = f0
	aI = f1
	e = f2
	K = f3
	N = f6
	aJ = f4
	dZ = f5
	aK = f7
	y = f8
	S = lK
	goto w
a:
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = w
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF + 4
	lG = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(R))) = k
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(R)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(R)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(R)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(R)+44)) = x
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ + 52
	m.StepsLeft = b
	return 0
x:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 4
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	z = gg
	goto y
z:
	gi = m.G0
	d0 = gi - 32
	m.G0 = d0
	bq = base.B2i32(U == 0)
	h = d0
	goto A
B:
	if bq != 0 {
		az = U
		aX = bq
		aY = P
		aZ = aI
		a0 = e
		a1 = K
		a2 = N
		a3 = aJ
		a4 = aK
		bo = S
		goto d
	}
	d1 = U & 3
	if d1 != 0 {
		az = U
		aX = d1
		aY = P
		aZ = aI
		a0 = e
		a1 = K
		a2 = N
		a3 = aJ
		a4 = aK
		bo = S
		goto d
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(U)))
	gk = base.B2i32(d2&31 != 12)
	if d2&31 != 12 {
		az = U
		aX = gk
		aY = P
		aZ = aI
		a0 = e
		a1 = K
		a2 = N
		a3 = aJ
		a4 = aK
		bo = S
		goto d
	}
	d3 = U + 16
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = d4 & -2
	d6 = d3
	cg = d5
	br = d4
	ac = d5
	goto C
D:
	aL = cg
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = base.B2i32(aL == 27871288)
	if aL == 27871288 {
		d9 = gm
		ck = aL
		goto I
	}
	d7 = aL + 52
	ch = *(*int32)(unsafe.Add(a, uint32(d7)))
	if ch != 0 {
		aL = ch
		goto b1
	}
	ci = d7
	cj = ch
	goto E
F:
	m.StepsLeft = b - 1
	Fn5019(m, ac, 27871288)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		k = U
		l = ci
		n = P
		o = cj
		p = e
		q = K
		r = N
		s = br
		t = h
		u = ac
		v = y
		x = S
		w = 0
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	ea = U + 20
	if br&1 != 0 {
		goto b2
	}
	gs = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = gs
b3:
	cl = *(*int32)(unsafe.Add(a, uint32(eb)))
	aM = *(*int32)(unsafe.Add(a, uint32(cl+4)))
	gt = base.B2i32(aM == 0)
	if aM == 0 {
		fa = aM
		cR = gt
		cS = P
		cT = ck
		cU = e
		cV = K
		cW = N
		cX = cl
		cY = ac
		dW = S
		goto aR
	}
	ec = cl + 8
	gu = *(*int32)(unsafe.Add(a, uint32(ec)))
	gv = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	c = aM
	ed = ec
	ap = gv
	V = gu
	goto K
b2:
	eb = ea
	goto b3
L:
	if V != 0 {
		eg = *(*int32)(unsafe.Add(a, uint32(ap)))
		bs = base.B2i32(V == eg)
		bt = eg
		goto M
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ap+84))))
	gx = base.B2i32(ee&31 == 0)
	if ee&31 == 0 {
		cZ = c
		bJ = gx
		bK = P
		bL = ap
		bM = e
		bN = K
		bO = N
		bP = V
		bQ = ac
		cf = S
		goto j
	}
	ef = ap + 40
	gy = *(*int32)(unsafe.Add(a, uint32(ef)))
	er = ef
	bw = ap
	f = gy
	goto aa
N:
	if bs != 0 {
		cq = bs
		eo = bt
		goto S
	}
	eh = V - bt
	cm = eh
	aN = eh >> 2
	goto O
P:
	gB = m.G1
	if gB == 2 {
		goto b4
	}
	bu = c
	cn = aN
b5:
	gI = m.G1
	if gI != 0 {
		goto b6
	}
	co = cn - 1
b7:
	gJ = m.G1
	gK = m.G1
	if gK == 2 {
		goto b8
	}
	ej = 0
b9:
	if base.B2i32(gJ == 0)|base.B2i32(ej == 0) != 0 {
		goto ca
	}
	ek = bu
cb:
	gT = m.G1
	if gT == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	en = 1
	g3 = m.G1
	if g3 == en {
		k = c
		l = cm
		n = P
		o = aN
		p = e
		q = K
		r = N
		s = V
		t = h
		u = ac
		v = y
		x = S
		w = en
		goto a
	}
	cp = em
	goto Q
cd:
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = 0
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 4
	gZ = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(el))) = bu
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = co
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 8
	em = 0
	goto n
b4:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 8
	gF = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(gF)))
	gG = *(*int32)(unsafe.Add(a, uint32(ei)))
	gH = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	bu = gG
	cn = gH
	goto b5
b6:
	co = cn
	goto b7
b8:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	ej = gQ
	goto b9
ca:
	m.StepsLeft = b - 1
	gR = Fn7061(m, bu, co)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		goto cd
	}
	ek = gR
	goto cb
cc:
	em = ek
	goto n
R:
	cs = cp
	bv = aN - 1
	goto X
T:
	cr = eo
	goto U
V:
	m.StepsLeft = b - 1
	g7 = Fn7061(m, c, 0)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		k = c
		l = cq
		n = P
		o = cr
		p = e
		q = K
		r = N
		s = V
		t = h
		u = ac
		v = y
		x = S
		w = 2
		goto a
	}
	ep = g7
	goto W
Y:
	m.StepsLeft = b - 1
	ha = Fn7065(m, c, bv)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		k = c
		l = cs
		n = P
		o = bv
		p = e
		q = K
		r = N
		s = V
		t = h
		u = ac
		v = y
		x = S
		w = 3
		goto a
	}
	eq = ha
	goto Z
ab:
	hd = base.B2i32(f == -1)
	if f == -1 {
		cZ = c
		bJ = hd
		bK = P
		bL = bw
		bM = e
		bN = K
		bO = N
		bP = V
		bQ = f
		cf = S
		goto j
	}
	ct = c + 4
	he = *(*int32)(unsafe.Add(a, uint32(ct)))
	ce = *(*int64)(unsafe.Add(a, uint32(he+96)))
	hf = base.B2i32(ce == 0)
	if ce == 0 {
		fb = c
		c0 = hf
		c1 = ct
		c2 = bw
		c3 = e
		c4 = K
		c5 = N
		c6 = V
		c7 = f
		dX = ce
		goto a2
	}
	hg = *(*int32)(unsafe.Add(a, uint32(c+4)))
	au = *(*int32)(unsafe.Add(a, uint32(hg+28)))
	es = *(*int32)(unsafe.Add(a, uint32(au)))
	if au == 0 {
		goto o
	}
	if au&3 != 0 {
		goto o
	}
	if es&31 == 5 {
		eu = au
		goto ce
	}
o:
	if es&8192 != 0 {
		goto cf
	}
	hh = *(*int32)(unsafe.Add(a, uint32(au+20)))
	et = hh
cg:
	hi = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = hi
ce:
	ev = *(*int32)(unsafe.Add(a, uint32(c+4)))
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(ev+84))))
	if hj&64 != 0 {
		cu = 2
		goto p
	}
	av = *(*int32)(unsafe.Add(a, uint32(ev+28)))
	ew = *(*int32)(unsafe.Add(a, uint32(av)))
	if av == 0 {
		goto q
	}
	if av&3 != 0 {
		goto q
	}
	if ew&31 == 5 {
		cu = av
		goto p
	}
q:
	if ew&8192 != 0 {
		goto ch
	}
	hk = *(*int32)(unsafe.Add(a, uint32(av+20)))
	ex = hk
ci:
	hl = *(*int32)(unsafe.Add(a, uint32(ex+4)))
	cu = hl
p:
	ey = *(*int32)(unsafe.Add(a, uint32(ct)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey+80)))
	bx = base.B2i32(ez == 0)
	aw = ez
	d = eu
	aO = ey
	i = cu
	g = ce
	goto ac
cf:
	et = au + 12
	goto cg
ch:
	ex = av + 12
	goto ci
ad:
	if bx != 0 {
		cG = bx
		aq = K
		J = aO
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	eA = base.B2i32(by == 2)
	if by == 2 {
		cG = eA
		aq = by
		J = aO
		goto i
	}
	cv = eA
	ax = by
	goto ae
af:
	m.StepsLeft = b - 1
	ho = Fn3957(m, ax, 2)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		k = c
		l = cv
		n = aw
		o = d
		p = e
		q = ax
		r = aO
		s = i
		t = h
		u = f
		v = y
		x = g
		w = 4
		goto a
	}
	cw = ho
	goto ag
ah:
	cx = *(*int32)(unsafe.Add(a, uint32(c+4)))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(cx+86))))
	if hr&32 != 0 {
		goto cj
	}
	cF = cx
	eE = e
	eF = y
ck:
	eG = cF + 36
	hv = *(*int32)(unsafe.Add(a, uint32(eG)))
	a8 = c
	ds = eG
	a9 = cF
	at = d
	ba = z
	bb = eE
	bc = hv
	bd = cw
	be = i
	bf = h
	bg = f
	b0 = eF
	bp = g
	goto l
cj:
	cy = *(*int32)(unsafe.Add(a, uint32(cx+104)))
	hs = base.B2i32(cy == 0)
	if cy == 0 {
		aP = c
		aQ = hs
		aR = y
		goto c
	}
	cA = c
	cB = cy
	cz = cA
	aj = cB
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC+80)))
	if cD == 0 {
		aP = cz
		aQ = aj
		aR = cD
		goto c
	}
	eB = *(*int32)(unsafe.Add(a, uint32(cD+4)))
	cE = base.B2i32(eB != ax)
	if eB != ax {
		aP = cz
		aQ = aj
		aR = cE
		goto c
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(cC+86))))
	if ht&32 == 0 {
		goto cm
	}
	eC = cC + 104
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	if eD != 0 {
		cA = aj
		cB = eD
		cz = cA
		aj = cB
		goto cl
	}
	aP = aj
	aQ = eC
	aR = cE
c:
	hu = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	cF = hu
	eE = aQ
	eF = aR
	goto ck
cm:
	aP = aj
	aQ = aj
	aR = cE
	goto c
ai:
	hx = base.B2i32(d == 0)
	if d == 0 {
		E = c
		I = hx
		G = aw
		A = d
		B = e
		H = aq
		F = J
		j = i
		C = f
		D = g
		goto b
	}
	eH = d & 3
	if eH != 0 {
		E = c
		I = eH
		G = aw
		A = d
		B = e
		H = aq
		F = J
		j = i
		C = f
		D = g
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	hy = base.B2i32(ay&31 != 5)
	if ay&31 != 5 {
		E = c
		I = hy
		G = ay
		A = d
		B = e
		H = aq
		F = J
		j = i
		C = f
		D = g
		goto b
	}
	eI = *(*int32)(unsafe.Add(a, uint32(d+12)))
	hz = base.B2i32(eI != 2)
	if eI != 2 {
		E = c
		I = hz
		G = ay
		A = d
		B = e
		H = aq
		F = J
		j = i
		C = f
		D = g
		goto b
	}
	eJ = d + 16
	if ay&8192 != 0 {
		goto cn
	}
	aS = eJ
co:
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	hB = base.B2i32(eK != 25901)
	if eK != 25901 {
		E = c
		I = hB
		G = ay
		A = d
		B = e
		H = aS
		F = J
		j = i
		C = f
		D = g
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, _consts[75]))
	hC = base.B2i32(bz&-3 == 0)
	if bz&-3 == 0 {
		E = c
		I = hC
		G = bz
		A = d
		B = e
		H = aS
		F = J
		j = i
		C = f
		D = g
		goto b
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(J+84))))
	aT = base.B2i32(hD&32 == 0)
	ak = bz
	ad = aS
	goto aj
cn:
	hA = *(*int32)(unsafe.Add(a, uint32(eJ)))
	aS = hA
	goto co
ak:
	eL = hE
	goto al
am:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(z == 5) != 0 {
		goto cp
	}
	aU = aT
cq:
	hI = m.G1
	if hI == 0 {
		goto cr
	}
	cH = aU
	goto an
cp:
	m.StepsLeft = b - 1
	hG = Fn6795(m, ak, d, g)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		k = c
		l = aT
		n = ak
		o = d
		p = e
		q = ad
		r = J
		s = i
		t = h
		u = f
		v = y
		x = g
		w = 5
		goto a
	}
	aU = hG
	goto cq
cr:
	if aU != 0 {
		eO = aU
		goto as
	}
	E = c
	I = aU
	G = ak
	A = d
	B = e
	H = ad
	F = J
	j = i
	C = f
	D = g
	goto b
ao:
	m.StepsLeft = b - 1
	hK = Fn11361(m, ak, g)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		k = c
		l = cH
		n = ak
		o = d
		p = e
		q = ad
		r = J
		s = i
		t = h
		u = f
		v = y
		x = g
		w = 6
		goto a
	}
	bA = hK
	goto ap
aq:
	eM = base.B2i32(bA == 0)
	if bA == 0 {
		E = c
		I = eM
		G = ak
		A = d
		B = e
		H = ad
		F = J
		j = i
		C = f
		D = g
		goto b
	}
	eN = eM
	goto ar
at:
	cI = ak
	goto au
av:
	eP = cI
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(eP+4)))
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(aV+84))))
	cJ = hP&31 - 6
	switch cJ {
	case 0:
		E = c
		I = cJ
		G = aV
		A = d
		B = e
		H = ad
		F = J
		j = i
		C = f
		D = g
		goto b
	case 1:
		cO = cJ
		cP = aV
		cQ = e
		e8 = ad
		e9 = J
		goto aM
	default:
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(aV+86))))
	if hQ&32 != 0 {
		goto ct
	}
cu:
	cK = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bB = *(*int32)(unsafe.Add(a, uint32(cK+40)))
	hR = base.B2i32(bB == -1)
	if bB == -1 {
		E = c
		I = hR
		G = bB
		A = d
		B = e
		H = ad
		F = cK
		j = i
		C = f
		D = g
		goto b
	}
	hS = *(*int32)(unsafe.Add(a, _consts[75]))
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(cK+84))))
	bC = base.B2i32(eR&32 == 0)
	ae = bB
	Q = hS
	W = eR
	goto aw
ct:
	eQ = *(*int32)(unsafe.Add(a, uint32(aV+104)))
	if eQ != 0 {
		eP = eQ
		goto cs
	}
	goto cu
ax:
	if bC != 0 {
		eU = bC
		goto aC
	}
	bD = h + 16
	goto ay
az:
	eS = 1
	m.StepsLeft = b - 1
	hV = Fn6796(m, Q, d, eS, ae, g, bD)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == eS {
		k = c
		l = bD
		n = ae
		o = d
		p = e
		q = Q
		r = W
		s = i
		t = h
		u = f
		v = y
		x = g
		w = 7
		goto a
	}
	bE = hV
	goto aA
aB:
	eT = base.B2i32(bE == 0)
	if bE == 0 {
		E = c
		I = eT
		G = ae
		A = d
		B = e
		H = Q
		F = W
		j = i
		C = f
		D = g
		goto b
	}
	eY = eT
	eZ = e
	goto aJ
aD:
	bF = base.B2i32(W&31 == 2)
	aW = h + 16
	goto aE
aF:
	eV = 1
	m.StepsLeft = b - 1
	h0 = Fn6136(m, Q, d, eV, ae, bF, ae, aW)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == eV {
		k = c
		l = bF
		n = ae
		o = d
		p = aW
		q = Q
		r = W
		s = i
		t = h
		u = f
		v = y
		x = g
		w = 8
		goto a
	}
	bG = h0
	goto aG
aH:
	eW = base.B2i32(bG == 0)
	if bG == 0 {
		E = c
		I = eW
		G = ae
		A = d
		B = aW
		H = Q
		F = W
		j = i
		C = f
		D = g
		goto b
	}
	eX = eW
	goto aI
aK:
	af = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cL = *(*int32)(unsafe.Add(a, uint32(af+44)))
	e0 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	h4 = base.B2i32(cL != e0)
	if cL != e0 {
		E = c
		I = h4
		G = af
		A = d
		B = cL
		H = Q
		F = W
		j = i
		C = f
		D = g
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(af+48)))
	e1 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	h5 = base.B2i32(cM != e1)
	if cM != e1 {
		E = c
		I = h5
		G = af
		A = d
		B = cM
		H = Q
		F = W
		j = i
		C = f
		D = g
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(af+52)))
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	h6 = base.B2i32(cN != e2)
	if cN != e2 {
		E = c
		I = h6
		G = af
		A = d
		B = cN
		H = Q
		F = W
		j = i
		C = f
		D = g
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(af+56)))
	e3 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	e4 = base.B2i32(bH != e3)
	if bH != e3 {
		E = c
		I = e4
		G = af
		A = d
		B = bH
		H = Q
		F = W
		j = i
		C = f
		D = g
		goto b
	}
	e5 = e4
	e6 = af
	e7 = bH
	goto aL
aN:
	h8 = *(*int32)(unsafe.Add(a, _consts[75]))
	a8 = c
	ds = cO
	a9 = cP
	at = d
	ba = z
	bb = cQ
	bc = 1
	bd = h8
	be = i
	bf = h
	bg = f
	b0 = y
	bp = g
	goto l
aO:
	m.StepsLeft = b - 1
	Fn5020(m, az, 25226465)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		k = az
		l = aX
		n = aY
		o = aZ
		p = a0
		q = a1
		r = a2
		s = a3
		t = h
		u = a4
		v = y
		x = bo
		w = 9
		goto a
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	id = *(*int32)(unsafe.Add(a, _consts[34]))
	bI = id
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn4979(m, bI, 25275459, 0)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		k = bI
		l = cR
		n = cS
		o = cT
		p = cU
		q = cV
		r = cW
		s = cX
		t = h
		u = cY
		v = y
		x = dW
		w = 10
		goto a
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	ij = *(*int32)(unsafe.Add(a, _consts[34]))
	bR = ij
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn4979(m, bR, 25326116, 0)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		k = bR
		l = bJ
		n = bK
		o = bL
		p = bM
		q = bN
		r = bO
		s = bP
		t = h
		u = bQ
		v = y
		x = cf
		w = 11
		goto a
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	io = *(*int32)(unsafe.Add(a, _consts[34]))
	bS = io
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn4979(m, bS, 25271020, 0)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		k = bS
		l = c0
		n = c1
		o = c2
		p = c3
		q = c4
		r = c5
		s = c6
		t = h
		u = c7
		v = y
		x = dX
		w = 12
		goto a
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	ar = I
	goto a9
ba:
	if ar != 0 {
		dp = G
		dq = H
		dr = F
		goto bg
	}
	a5 = 1
	goto bb
bc:
	c8 = 0
	iv = m.G1
	if iv == 2 {
		goto cv
	}
	a6 = j
	c9 = 25299401
	fc = c8
	da = c8
cw:
	iE = m.G1
	if iE == 2 {
		goto cx
	}
	bU = c8
cy:
	iL = m.G1
	if iL == 0 {
		goto cz
	}
	as = fc
cA:
	iN = m.G1
	fd = 0
	if base.B2i32(iN == fd)|base.B2i32(bU == fd) != 0 {
		goto cB
	}
	dc = a6
cC:
	iQ = m.G1
	if iQ == 0 {
		goto cD
	}
	bV = dc
	bW = da
cE:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(bU == 1) != 0 {
		goto cF
	}
	a7 = bV
cG:
	iV = m.G1
	if iV == 0 {
		goto cH
	}
	dd = bW
cI:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(bU == 2) != 0 {
		goto cJ
	}
	fh = a7
cK:
	i0 = m.G1
	if i0 == 0 {
		goto cL
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ja = m.G1
	if ja == 1 {
		k = E
		l = ar
		n = G
		o = A
		p = B
		q = a5
		r = F
		s = j
		t = h
		u = C
		v = y
		x = D
		w = 13
		goto a
	}
	aA = fi
	goto bd
cv:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 16
	iz = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(iz)))
	iA = *(*int32)(unsafe.Add(a, uint32(bT)))
	iB = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	iC = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	iD = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	a6 = iA
	c9 = iD
	fc = iB
	da = iC
	goto cw
e:
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = dg
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 + 4
	i6 = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = de
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = c9
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = df
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 + 16
	fi = 0
	goto r
cx:
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH - 4
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	bU = iK
	goto cy
cz:
	iM = m.G0
	db = iM - 16
	m.G0 = db
	*(*int32)(unsafe.Add(a, uint32(db)+8)) = a6
	as = db
	goto cA
cB:
	m.StepsLeft = b - 1
	iO = Fn5340(m, a6)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		de = a6
		df = da
		dg = 0
		goto e
	}
	dc = iO
	goto cC
cD:
	fe = as + 8
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = fe
	*(*int32)(unsafe.Add(a, uint32(fe))) = dc
	iR = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	ff = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = ff
	bV = iR
	bW = ff
	goto cE
cF:
	m.StepsLeft = b - 1
	iT = Fn5538(m, bW, bV, 11, 1610612736, 0, 16)
	a = m.M
	b = m.StepsLeft
	fg = 1
	iU = m.G1
	if iU == fg {
		de = bV
		df = bW
		dg = fg
		goto e
	}
	a7 = iT
	goto cG
cH:
	*(*int32)(unsafe.Add(a, uint32(a7+12))) = 0
	iW = *(*int32)(unsafe.Add(a, uint32(as)+8))
	dd = iW
	goto cI
cJ:
	m.StepsLeft = b - 1
	iY = Fn6261(m, a7, dd, c9)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		de = a7
		df = dd
		dg = 2
		goto e
	}
	fh = iY
	goto cK
cL:
	m.G0 = as + 16
	fi = fh
	goto r
be:
	dh = 0
	jc = m.G1
	if jc == 2 {
		goto cM
	}
	di = 5158
	dj = aA
	dk = 3218
	bY = aA
	fj = dh
	fk = dh
cN:
	jn = m.G1
	if jn == 2 {
		goto cO
	}
	fl = dh
cP:
	ju = m.G1
	if ju == 0 {
		goto cQ
	}
	dm = fj
	dn = fk
cR:
	jw = m.G1
	fn = 0
	if base.B2i32(jw == fn)|base.B2i32(fl == fn) != 0 {
		goto cS
	}
	fo = bY
cT:
	jz = m.G1
	if jz == 0 {
		goto cU
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	jJ = m.G1
	if jJ == 1 {
		k = E
		l = ar
		n = aA
		o = A
		p = B
		q = a5
		r = F
		s = j
		t = h
		u = C
		v = y
		x = D
		w = 14
		goto a
	}
	do = fp
	goto bf
cM:
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf - 24
	jg = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(jg)))
	jh = *(*int32)(unsafe.Add(a, uint32(aB)))
	ji = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	jj = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	jk = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	jl = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	jm = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	di = jh
	dj = ji
	dk = jj
	bY = jk
	fj = jm
	fk = jl
	goto cN
cV:
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = 0
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE + 4
	jF = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = di
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = dj
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = dk
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = bY
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = dn
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = dm
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + 24
	fp = 0
	goto s
cO:
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq - 4
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	fl = jt
	goto cP
cQ:
	jv = m.G0
	dl = jv - 16
	m.G0 = dl
	m.StepsLeft = b - 1
	fm = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dl)+12)) = fm
	dm = fm
	dn = dl
	goto cR
cS:
	m.StepsLeft = b - 1
	jx = Fn5193(m, dm, di, dj, dk, bY)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		goto cV
	}
	fo = jx
	goto cT
cU:
	m.G0 = dn + 16
	fp = fo
	goto s
bh:
	jM = *(*int32)(unsafe.Add(a, _consts[16]))
	bZ = jM
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn4979(m, bZ, 25240339, 0)
	a = m.M
	b = m.StepsLeft
	jO = m.G1
	if jO == 1 {
		k = bZ
		l = ar
		n = dp
		o = A
		p = B
		q = dq
		r = dr
		s = j
		t = h
		u = C
		v = y
		x = D
		w = 15
		goto a
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	dt = base.B2i32(at == 2)
	if dt == 0 {
		al = a8
		dz = dt
		dA = a9
		ag = at
		am = ba
		dB = bb
		Z = bc
		X = bd
		ah = be
		L = bf
		Y = bg
		ab = bp
		aa = at
		goto k
	}
	du = dt
	goto bn
bo:
	fq = 0
	jS = m.G1
	if jS == 2 {
		goto cW
	}
	b1 = 25355296
	dw = 6
	fr = fq
cX:
	j0 = m.G1
	if j0 == 2 {
		goto cY
	}
	fs = fq
cZ:
	j7 = m.G1
	if j7 == 0 {
		goto c0
	}
	dx = fr
c1:
	j9 = m.G1
	ft = 0
	if base.B2i32(j9 == ft)|base.B2i32(fs == ft) != 0 {
		goto c2
	}
	fv = b1
c3:
	kc = m.G1
	if kc == 0 {
		goto c4
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	km = m.G1
	if km == 1 {
		k = a8
		l = du
		n = a9
		o = at
		p = bb
		q = bc
		r = bd
		s = be
		t = bf
		u = bg
		v = b0
		x = bp
		w = 16
		goto a
	}
	fx = fw
	goto bp
cW:
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV - 12
	jW = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(jW)))
	jX = *(*int32)(unsafe.Add(a, uint32(dv)))
	jY = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(dv)+8))
	b1 = jX
	dw = jY
	fr = jZ
	goto cX
c5:
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = fu
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 4
	ki = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = b1
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = dw
	*(*int32)(unsafe.Add(a, uint32(dy)+8)) = dx
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl + 12
	fw = 0
	goto t
cY:
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 - 4
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	fs = j6
	goto cZ
c0:
	j8 = *(*int32)(unsafe.Add(a, _consts[15]))
	dx = j8
	goto c1
c2:
	fu = 0
	m.StepsLeft = b - 1
	ka = Fn9443(m, dx, b1, dw, fu)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == 1 {
		goto c5
	}
	fv = ka
	goto c3
c4:
	fw = fv
	goto t
bq:
	fy = *(*int32)(unsafe.Add(a, uint32(al+4)))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(fy+84))))
	bh = fz & 32
	bi = fz
	bj = fy
	goto br
bs:
	fA = ko
	goto bt
bu:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(am == 17) != 0 {
		goto c6
	}
	b2 = bh
c7:
	ks = m.G1
	if ks != 0 {
		goto c8
	}
	fB = base.B2i32(b2 == 0)
	if b2 == 0 {
		fT = al
		dO = fB
		dP = bi
		dQ = bj
		goto bQ
	}
	fC = *(*int32)(unsafe.Add(a, uint32(al+4)))
	fD = fC + 84
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(fD))))
	fE = fD
	fF = fB
	fG = fC
	fH = kt
c9:
	fI = fE
	bk = fF
	ai = fH
	aD = fG
	goto bv
c6:
	m.StepsLeft = b - 1
	kq = Fn11361(m, X, ab)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		k = al
		l = bh
		n = bi
		o = ag
		p = bj
		q = Z
		r = X
		s = ah
		t = L
		u = Y
		v = aa
		x = ab
		w = 17
		goto a
	}
	b2 = kq
	goto c7
c8:
	fE = al
	fF = b2
	fG = bj
	fH = bi
	goto c9
bw:
	b3 = fI
	goto bx
by:
	if b3 != 0 {
		fJ = b3
		goto bD
	}
	b4 = L + 16
	goto bz
bA:
	m.StepsLeft = b - 1
	kx = Fn6796(m, X, aa, Z, Y, ab, b4)
	a = m.M
	b = m.StepsLeft
	ky = m.G1
	if ky == 1 {
		k = b4
		l = bk
		n = ai
		o = ag
		p = aD
		q = Z
		r = X
		s = ah
		t = L
		u = Y
		v = aa
		x = ab
		w = 18
		goto a
	}
	bl = kx
	goto bB
bC:
	if bl != 0 {
		fM = bl
		dC = bk
		dD = aD
		goto bK
	}
	dR = bl
	dS = bk
	dT = ai
	dU = aD
	goto m
bE:
	kB = *(*int32)(unsafe.Add(a, uint32(aD+40)))
	b5 = base.B2i32(ai&31 == 2)
	bm = kB
	bn = L + 16
	goto bF
bG:
	m.StepsLeft = b - 1
	kD = Fn6136(m, X, aa, Z, Y, b5, bm, bn)
	a = m.M
	b = m.StepsLeft
	kE = m.G1
	if kE == 1 {
		k = b5
		l = bm
		n = ai
		o = ag
		p = bn
		q = Z
		r = X
		s = ah
		t = L
		u = Y
		v = aa
		x = ab
		w = 19
		goto a
	}
	b6 = kD
	goto bH
bI:
	fK = base.B2i32(b6 == 0)
	if b6 == 0 {
		dR = fK
		dS = bm
		dT = ai
		dU = bn
		goto m
	}
	fL = fK
	goto bJ
bL:
	b7 = fM
	goto bM
bN:
	b8 = 0
	kI = m.G1
	if kI == 2 {
		goto da
	}
	an = ag
	aF = ah
	b9 = b7
	fN = b8
	dE = b8
	dF = b8
db:
	kT = m.G1
	if kT == 2 {
		goto dc
	}
	ca = b8
dd:
	k0 = m.G1
	if k0 == 0 {
		goto de
	}
	cb = fN
df:
	k2 = m.G1
	fO = 0
	if base.B2i32(k2 == fO)|base.B2i32(ca == fO) != 0 {
		goto dg
	}
	ao = dE
dh:
	k5 = m.G1
	if k5 == 0 {
		goto di
	}
	aG = cb
	cc = dF
dj:
	k8 = m.G1
	if k8 == 0 {
		goto dk
	}
dl:
	k9 = m.G1
	if base.B2i32(k9 == 0)|base.B2i32(ca == 1) != 0 {
		goto dm
	}
f:
	lb = m.G1
	if lb == 0 {
		goto dn
	}
	dH = an
do:
	lc = m.G1
	if lc == 0 {
		goto dp
	}
dq:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(ca == 2) != 0 {
		goto dr
	}
g:
	lf = m.G1
	if lf == 0 {
		goto ds
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	lp = m.G1
	if lp == 1 {
		k = b7
		l = dC
		n = ai
		o = ag
		p = dD
		q = Z
		r = X
		s = ah
		t = L
		u = Y
		v = aa
		x = ab
		w = 20
		goto a
	}
	dN = fS
	goto bO
da:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 24
	kM = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(kM)))
	kN = *(*int32)(unsafe.Add(a, uint32(aE)))
	kO = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	kP = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	kQ = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	kR = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	kS = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	an = kN
	aF = kS
	b9 = kO
	fN = kP
	dE = kQ
	dF = kR
	goto db
h:
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = dM
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk + 4
	ll = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = dI
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = dJ
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = dK
	*(*int32)(unsafe.Add(a, uint32(aH)+20)) = dL
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo + 24
	fS = 0
	goto u
dc:
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW - 4
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	ca = kZ
	goto dd
de:
	k1 = *(*int32)(unsafe.Add(a, _consts[77]))
	cb = k1
	goto df
dg:
	m.StepsLeft = b - 1
	k3 = Fn5552(m, cb, 24, 27854752)
	a = m.M
	b = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		dI = an
		dJ = cb
		dK = dE
		dL = dF
		dM = 0
		goto h
	}
	ao = k3
	goto dh
di:
	fP = ao + 20
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+16))))
	if k6&1 == 0 {
		goto dt
	}
	dG = fP
du:
	*(*int32)(unsafe.Add(a, uint32(dG))) = an
	aG = dG
	cc = base.B2i32(an == 0)
	goto dj
dt:
	k7 = *(*int32)(unsafe.Add(a, uint32(fP)))
	dG = k7
	goto du
dk:
	if cc != 0 {
		goto f
	}
	if an&3 != 0 {
		goto f
	}
	goto dl
dm:
	m.StepsLeft = b - 1
	Fn5546(m, ao, an)
	a = m.M
	b = m.StepsLeft
	fQ = 1
	la = m.G1
	if la == fQ {
		dI = an
		dJ = aG
		dK = ao
		dL = cc
		dM = fQ
		goto h
	}
	goto f
dn:
	*(*int32)(unsafe.Add(a, uint32(aG+4))) = aF
	dH = base.B2i32(aF == 0)
	goto do
dp:
	if dH != 0 {
		goto g
	}
	if aF&3 != 0 {
		goto g
	}
	goto dq
dr:
	m.StepsLeft = b - 1
	Fn5546(m, ao, aF)
	a = m.M
	b = m.StepsLeft
	le = m.G1
	if le == 1 {
		dI = dH
		dJ = aG
		dK = ao
		dL = cc
		dM = 2
		goto h
	}
	goto g
ds:
	fR = 8
	lL = *(*int64)(unsafe.Add(a, uint32(b9)))
	*(*int64)(unsafe.Add(a, uint32(aG+fR))) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b9+fR)))
	*(*int64)(unsafe.Add(a, uint32(aG+16))) = lM
	fS = ao
	goto u
bP:
	m.G0 = L + 32
	m.StepsLeft = b
	return dN
bR:
	ls = *(*int32)(unsafe.Add(a, _consts[34]))
	cd = ls
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn4979(m, cd, 25291361, 0)
	a = m.M
	b = m.StepsLeft
	lu = m.G1
	if lu == 1 {
		k = cd
		l = dO
		n = dP
		o = ag
		p = dQ
		q = Z
		r = X
		s = ah
		t = L
		u = Y
		v = aa
		x = ab
		w = 21
		goto a
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	*(*int32)(unsafe.Add(a, uint32(L))) = Y
	lx = *(*int32)(unsafe.Add(a, _consts[34]))
	dV = lx
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn4979(m, dV, 25278409, L)
	a = m.M
	b = m.StepsLeft
	lz = m.G1
	if lz == 1 {
		k = dV
		l = dS
		n = dT
		o = ag
		p = dU
		q = Z
		r = X
		s = ah
		t = L
		u = Y
		v = aa
		x = ab
		w = 22
		goto a
	}
	goto bZ
b0:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12037(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, eC, eD, eE, eF, eG, I, eH, eI, eJ, eK, eL, eM, eN, e, cJ int32
	var cK, cL, cM, cN, cO, eO, eP, eQ, eR, eS, eT, eU, g, eV, cP, cQ int32
	var c, cR, i, k, cS, cT, cU, eW, bF, bG, eX, f, j, eY, l, bH int32
	var eZ, e0, e1, e2, cV, ar, cW, e3, cX, e4, e5, e6, as, at, R, au int32
	var av, e7, cY, cZ, e8, e9, fa, c0, aw, J, c1, S, fb, c2, ax, ay int32
	var fc, c3, fd, bI, fe, ff, c4, az, aA, fg, c5, fh, c6, fi, fj, fk int32
	var c7, bJ, T, c8, bK, fl, fm, fn, c9, da, fo, fp, aB, aC, aD, aE int32
	var aF, fq, fr, fs, U, db, bL, V, dc, dd, ft, fu, fv, de, fw, fx int32
	var aG, aH, aI, aJ, aK, aL, fy, fz, fA, aM, df, bM, aN, dg, dh, fB int32
	var di, fC, fD, aO, aP, aQ, aR, aS, aT, fE, fF, fG, aU, dj, bN, aV int32
	var dk, dl, fH, dm, fI, fJ, aW, aX, aY, aZ, a0, a1, fK, fL, fM, K int32
	var W, N, B, dn, X, fN, do, fO, fP, fQ, fR, a2, a3, a4, a5, fS int32
	var fT, fU, O, a6, Y, P, h, a7, a8, Z, fV, dp, fW, fX, a9, ba int32
	var bb, bc, bd, be, fY, fZ, f0, aa, dq, dr, bO, ab, ds, dt, bP, f1 int32
	var v, du, f2, dv, f3, dw, f4, bQ, bR, f5, bS, dx, f6, dy, f7, bT int32
	var dz, bU, bV, f8, f9, ga, gb, gc, dA, C, ac, gd, ge, gf, dB, bf int32
	var bg, bh, bW, bi, bj, gg, gh, gi, ad, dC, dD, bX, ae, dE, dF, bY int32
	var gj, w, dG, gk, dH, gl, dI, gm, bZ, b0, gn, b1, dJ, gp, dK, gq int32
	var b2, dL, b3, b4, gr, gs, gt, gu, gv, dM, D, af, gw, gx, gy, dN int32
	var bk, bl, bm, b5, bn, bo, gz, gA, gB, ag, dO, dP, b6, ah, dQ, dR int32
	var b7, gC, x, dS, gD, dT, gE, dU, gF, b8, b9, gG, ca, dV, gH, dW int32
	var gI, cb, dX, cc, cd, gJ, gK, gL, gM, gN, dY, E, ai, gO, gP, gQ int32
	var dZ, bp, bq, br, ce, bs, bt, gR, gS, gT, aj, d0, d1, cf, ak, d2 int32
	var d3, cg, gU, y, d4, gV, d5, gW, d6, gX, ch, ci, gY, cj, d7, gZ int32
	var d8, g0, ck, d9, cl, cm, g1, g2, g3, g4, g5, ea, F, al, g6, g7 int32
	var g8, eb, bu, bv, bw, cn, bx, by, g9, ha, hb, am, ec, ed, co, an int32
	var ee, ef, cp, hc, z, eg, hd, eh, he, ei, hf, cq, cr, hg, cs, ej int32
	var hh, ek, hi, ct, el, cu, cv, hj, hk, hl, hm, hn, em, G, ao, ho int32
	var hp, hq, en, bz, bA, bB, cw, bC, bD, hr, hs, ht, ap, eo, ep, cx int32
	var bE, eq, er, es, hu, A, et, hv, eu, hw, ev, hx, cy, cz, hy, cA int32
	var ew, hz, ex, hA, cB, ey, cC, cD, hB, hC, hD, hE, hF, ez, H, aq int32
	var hG, hH, hI, eA, cE, cF, cG, eB, cH, cI, hJ, hK, d, hL, n, o int32
	var p, q, r, s, t, u, hM, hN, hO, hP, hQ, hR, L, hS, hT, hU int32
	var hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4 int64
	Q = 0
	eC = m.G1
	if eC == 2 {
		goto q
	}
	e = l0
	cJ = l1
	cK = l2
	cL = Q
	cM = Q
	cN = Q
	cO = Q
r:
	eO = m.G1
	if eO == 2 {
		goto s
	}
	g = Q
t:
	eV = m.G1
	if eV == 0 {
		goto u
	}
	c = cM
	cR = cN
v:
	i = cJ
	k = cK
	cS = cL
	cT = cR
	cU = cO
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = m.G1
	if eW == 0 {
		goto x
	}
	bF = cS
	bG = cU
y:
	eX = m.G1
	if eX == 0 {
		goto z
	}
	as = i
	at = k
	R = bF
	au = cT
	av = bG
A:
	e7 = m.G1
	cY = 0
	if base.B2i32(e7 == cY)|base.B2i32(g == cY) != 0 {
		goto B
	}
C:
	e9 = m.G1
	if e9 == 0 {
		goto D
	}
	c0 = as
	aw = at
	J = R
	c1 = au
	S = av
E:
	fb = m.G1
	if fb == 0 {
		goto F
	}
	ax = c0
	ay = c1
G:
	fc = m.G1
	if ax != 0 {
		goto H
	}
	c3 = 1
I:
	if c3 != 0 {
		goto J
	}
K:
	ff = m.G1
	if ff == 0 {
		goto L
	}
	az = ax
	aA = ay
M:
	fg = m.G1
	if az != 0 {
		goto N
	}
	c5 = 1
O:
	if c5 != 0 {
		goto P
	}
Q:
	fj = m.G1
	if fj == 0 {
		goto R
	}
	c7 = az
	bJ = aw
	T = J
	c8 = aA
	bK = S
S:
	fl = m.G1
	if fl == 0 {
		goto T
	}
	aB = e
	aC = c7
	aD = bJ
	aE = T
	aF = c8
U:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(g == 3) != 0 {
		goto V
	}
W:
	fs = m.G1
	if fs == 0 {
		d = c
		goto a
	}
	U = aB
	db = aC
	bL = aD
	V = aE
	dc = aF
	dd = bK
X:
	ft = m.G1
	if ft == 0 {
		goto Y
	}
	aG = U
	aH = db
	aI = bL
	aJ = V
	aK = dc
	aL = dd
Z:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(g == 4) != 0 {
		goto aa
	}
ab:
	fA = m.G1
	if fA == 0 {
		d = c
		goto a
	}
	aM = aG
	df = aH
	bM = aI
	aN = aJ
	dg = aK
	dh = aL
ac:
	fB = m.G1
	if fB == 0 {
		goto ad
	}
	aO = aM
	aP = df
	aQ = bM
	aR = aN
	aS = dg
	aT = dh
ae:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(g == 5) != 0 {
		goto af
	}
ag:
	fG = m.G1
	if fG == 0 {
		d = c
		goto a
	}
	aU = aO
	dj = aP
	bN = aQ
	aV = aR
	dk = aS
	dl = aT
ah:
	fH = m.G1
	if fH == 0 {
		goto ai
	}
	aW = aU
	aX = dj
	aY = bN
	aZ = aV
	a0 = dk
	a1 = dl
aj:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(g == 6) != 0 {
		goto ak
	}
al:
	fM = m.G1
	if fM == 0 {
		d = c
		goto a
	}
	K = aW
	W = aX
	N = aY
	B = aZ
	dn = a0
	X = a1
am:
	fN = m.G1
	if fN == 0 {
		goto an
	}
	a2 = K
	a3 = W
	a4 = N
	a5 = dn
ao:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(g == 7) != 0 {
		goto ap
	}
aq:
	fU = m.G1
	if fU == 0 {
		d = c
		goto a
	}
	O = a2
	a6 = a3
	Y = a4
	P = B
	h = c
	a7 = a5
	a8 = X
	Z = g
o:
	fV = m.G1
	if fV == 0 {
		goto ar
	}
	a9 = O
	ba = a6
	bb = Y
	bc = P
	bd = a7
	be = a8
as:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(Z == 8) != 0 {
		goto at
	}
au:
	f0 = m.G1
	if f0 == 0 {
		d = h
		goto a
	}
	aa = a9
	dq = ba
	dr = bb
	bO = bc
	ab = h
	ds = bd
	dt = be
	bP = Z
av:
	f1 = m.G1
	if f1 == 0 {
		goto aw
	}
	bf = aa
	bg = dq
	bh = dr
	bW = bO
	bi = ds
	bj = dt
ax:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(bP == 9) != 0 {
		goto ay
	}
az:
	gi = m.G1
	if gi == 0 {
		d = ab
		goto a
	}
	ad = bf
	dC = bg
	dD = bh
	bX = bW
	ae = ab
	dE = bi
	dF = bj
	bY = bP
aA:
	gj = m.G1
	if gj == 0 {
		goto aB
	}
	bk = ad
	bl = dC
	bm = dD
	b5 = bX
	bn = dE
	bo = dF
aC:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(bY == 10) != 0 {
		goto aD
	}
aE:
	gB = m.G1
	if gB == 0 {
		d = ae
		goto a
	}
	ag = bk
	dO = bl
	dP = bm
	b6 = b5
	ah = ae
	dQ = bn
	dR = bo
	b7 = bY
aF:
	gC = m.G1
	if gC == 0 {
		goto aG
	}
	bp = ag
	bq = dO
	br = dP
	ce = b6
	bs = dQ
	bt = dR
aH:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(b7 == 11) != 0 {
		goto aI
	}
aJ:
	gT = m.G1
	if gT == 0 {
		d = ah
		goto a
	}
	aj = bp
	d0 = bq
	d1 = br
	cf = ce
	ak = ah
	d2 = bs
	d3 = bt
	cg = b7
aK:
	gU = m.G1
	if gU == 0 {
		goto aL
	}
	bu = aj
	bv = d0
	bw = d1
	cn = cf
	bx = d2
	by = d3
aM:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(cg == 12) != 0 {
		goto aN
	}
aO:
	hb = m.G1
	if hb == 0 {
		d = ak
		goto a
	}
	am = bu
	ec = bv
	ed = bw
	co = cn
	an = ak
	ee = bx
	ef = by
	cp = cg
aP:
	hc = m.G1
	if hc == 0 {
		goto aQ
	}
	bz = am
	bA = ec
	bB = ed
	cw = co
	bC = ee
	bD = ef
aR:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(cp == 13) != 0 {
		goto aS
	}
aT:
	ht = m.G1
	if ht == 0 {
		d = an
		goto a
	}
	ap = bz
	eo = bA
	ep = bB
	cx = cw
	bE = an
	eq = bC
	er = bD
	es = cp
aU:
	hu = m.G1
	if hu == 0 {
		goto aV
	}
	cE = ap
	cF = eo
	cG = ep
	eB = cx
	cH = eq
	cI = er
aW:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(es == 14) != 0 {
		goto aX
	}
aY:
	d = bE
a:
	hL = m.G1
	if hL == 0 {
		goto aZ
	}
a0:
	m.StepsLeft = b
	return
q:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 28
	eG = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = *(*int32)(unsafe.Add(a, uint32(I)))
	eI = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(I)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(I)+16))
	eM = *(*int32)(unsafe.Add(a, uint32(I)+20))
	eN = *(*int32)(unsafe.Add(a, uint32(I)+24))
	e = eH
	cJ = eI
	cK = eJ
	cL = eK
	cM = eL
	cN = eM
	cO = eN
	goto r
b:
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = u
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 4
	hR = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(L))) = n
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = t
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 28
	m.StepsLeft = b
	return
s:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	g = eU
	goto t
u:
	cP = m.G0
	cQ = cP - 96
	m.G0 = cQ
	c = cQ
	cR = cP
	goto v
x:
	bF = i
	bG = 1
	goto y
z:
	f = bF
	j = bG
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	l = eY - 4
	switch l {
	case 0, 111:
	default:
		d = c
		goto a
	case 7:
		goto a2
	case 28:
		aa = e
		dq = i
		dr = k
		bO = f
		ab = c
		ds = l
		dt = j
		bP = g
		goto av
	case 40:
		ad = e
		dC = i
		dD = k
		bX = f
		ae = c
		dE = l
		dF = j
		bY = g
		goto aA
	case 51, 65, 120, 133, 135:
		O = e
		a6 = i
		Y = k
		P = f
		h = c
		a7 = l
		a8 = j
		Z = g
		goto o
	case 61:
		ag = e
		dO = i
		dP = k
		b6 = f
		ah = c
		dQ = l
		dR = j
		b7 = g
		goto aF
	case 78:
		aj = e
		d0 = i
		d1 = k
		cf = f
		ak = c
		d2 = l
		d3 = j
		cg = g
		goto aK
	case 79:
		K = e
		W = i
		N = k
		B = f
		dn = l
		X = j
		goto am
	case 81:
		U = e
		db = i
		bL = k
		V = f
		dc = l
		dd = j
		goto X
	case 82, 134, 138:
		aM = e
		df = i
		bM = k
		aN = f
		dg = l
		dh = j
		goto ac
	case 83, 140:
		aU = e
		dj = i
		bN = k
		aV = f
		dk = l
		dl = j
		goto ah
	case 95:
		am = e
		ec = i
		ed = k
		co = f
		an = c
		ee = l
		ef = j
		cp = g
		goto aP
	case 102:
		ap = e
		eo = i
		ep = k
		cx = f
		bE = c
		eq = l
		er = j
		es = g
		goto aU
	case 113:
		goto a3
	case 119:
		c0 = i
		aw = k
		J = f
		c1 = l
		S = j
		goto E
	case 122:
		c7 = i
		bJ = k
		T = f
		c8 = l
		bK = j
		goto S
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	as = e6
	at = 0
	R = f
	au = l
	av = j
	goto A
p:
	cW = *(*int32)(unsafe.Add(a, uint32(ar+16)))
	if cW == 1 {
		goto a4
	}
	cX = 0
a5:
	e4 = *(*int32)(unsafe.Add(a, uint32(ar+20)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4+cW<<2-4)))
	f = e5
	j = cX
	goto a1
a2:
	e0 = *(*int32)(unsafe.Add(a, uint32(f+28)))
	if e0 != 0 {
		d = c
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if e1 != 0 {
		d = c
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(f+36)))
	if e2 != 0 {
		d = c
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if cV == 0 {
		d = c
		goto a
	}
	ar = cV
	goto p
a3:
	bH = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if bH == 0 {
		d = c
		goto a
	}
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(bH))))
	if eZ == 141 {
		ar = bH
		goto p
	}
	d = c
	goto a
a4:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(ar+2))))
	cX = j & base.B2i32(e3&8 == 0)
	goto a5
B:
	cZ = 0
	m.StepsLeft = b - 1
	Fn12037(m, e, as, cZ)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		n = e
		o = as
		p = at
		q = R
		r = c
		s = au
		t = av
		u = cZ
		goto b
	}
	goto C
D:
	fa = *(*int32)(unsafe.Add(a, uint32(R+20)))
	i = fa
	k = at
	cS = R
	cT = au
	cU = av
	goto w
F:
	if S&1 == 0 {
		d = c
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(J+16)))
	ax = base.B2i32(c2 == 0)
	ay = c2
	goto G
H:
	c3 = fc
	goto I
J:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(g == 1) != 0 {
		goto a6
	}
a7:
	goto K
a6:
	bI = 1
	m.StepsLeft = b - 1
	Fn12037(m, e, ay, bI)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == bI {
		n = e
		o = ax
		p = aw
		q = J
		r = c
		s = ay
		t = S
		u = bI
		goto b
	}
	goto a7
L:
	c4 = *(*int32)(unsafe.Add(a, uint32(J+20)))
	az = base.B2i32(c4 == 0)
	aA = c4
	goto M
N:
	c5 = fg
	goto O
P:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(g == 2) != 0 {
		goto a8
	}
a9:
	goto Q
a8:
	c6 = 1
	m.StepsLeft = b - 1
	Fn12037(m, e, aA, c6)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == c6 {
		n = e
		o = az
		p = aw
		q = J
		r = c
		s = aA
		t = S
		u = 2
		goto b
	}
	goto a9
R:
	fk = 54
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(fk)
	d = c
	goto a
T:
	fm = 100
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(fm)
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(e+476))))
	if fn&2 != 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25376790
	switch bJ - 1 {
	case 0:
		goto ba
	case 1:
		d = c
		goto a
	default:
		c9 = 25229670
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 9
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = c9
	da = 8
	fo = *(*int32)(unsafe.Add(a, uint32(T+da)))
	fp = *(*int32)(unsafe.Add(a, uint32(T+12)))
	hV = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c))) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = hW
	aB = e + 264
	aC = e + 4
	aD = c + da
	aE = fp
	aF = fo
	goto U
ba:
	c9 = 25222157
	goto bb
V:
	m.StepsLeft = b - 1
	Fn11578(m, aC, aB, aF, aE, 323, aD, c)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		n = aB
		o = aC
		p = aD
		q = aE
		r = c
		s = aF
		t = bK
		u = 3
		goto b
	}
	goto W
Y:
	fu = 84
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(fu)
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(U+476))))
	if fv&2 != 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25376790
	switch bL - 1 {
	case 0:
		goto bc
	case 1:
		d = c
		goto a
	default:
		de = 25229670
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 9
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = de
	fw = *(*int32)(unsafe.Add(a, uint32(V+8)))
	fx = *(*int32)(unsafe.Add(a, uint32(V+12)))
	hX = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = hY
	aG = U + 264
	aH = U + 4
	aI = c + 24
	aJ = fx
	aK = fw
	aL = c + 16
	goto Z
bc:
	de = 25222157
	goto bd
aa:
	m.StepsLeft = b - 1
	Fn11578(m, aH, aG, aK, aJ, 324, aI, aL)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		n = aG
		o = aH
		p = aI
		q = aJ
		r = c
		s = aK
		t = aL
		u = 4
		goto b
	}
	goto ab
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 7
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25377475
	switch bM - 1 {
	case 0:
		goto be
	case 1:
		d = c
		goto a
	default:
		di = 25229670
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 9
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = di
	fC = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	fD = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	hZ = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = h0
	aO = aM + 264
	aP = aM + 4
	aQ = c + 40
	aR = fD
	aS = fC
	aT = c + 32
	goto ae
be:
	di = 25222157
	goto bf
af:
	m.StepsLeft = b - 1
	Fn11578(m, aP, aO, aS, aR, 323, aQ, aT)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		n = aO
		o = aP
		p = aQ
		q = aR
		r = c
		s = aS
		t = aT
		u = 5
		goto b
	}
	goto ag
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 7
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25377460
	switch bN - 1 {
	case 0:
		goto bg
	case 1:
		d = c
		goto a
	default:
		dm = 25229670
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 9
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = dm
	fI = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	fJ = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	h1 = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = h2
	aW = aU + 264
	aX = aU + 4
	aY = c + 56
	aZ = fJ
	a0 = fI
	a1 = c + 48
	goto aj
bg:
	dm = 25222157
	goto bh
ak:
	m.StepsLeft = b - 1
	Fn11578(m, aX, aW, a0, aZ, 324, aY, a1)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		n = aW
		o = aX
		p = aY
		q = aZ
		r = c
		s = a0
		t = a1
		u = 6
		goto b
	}
	goto al
an:
	do = base.B2i32(N != 1)
	if N != 1 {
		O = K
		a6 = W
		Y = N
		P = B
		h = c
		a7 = do
		a8 = X
		Z = g
		goto o
	}
	fO = base.B2i32(W != B)
	if W != B {
		O = K
		a6 = fO
		Y = N
		P = B
		h = c
		a7 = do
		a8 = X
		Z = g
		goto o
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(K+476))))
	if fP&2 != 0 {
		d = c
		goto a
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(B+8)))
	fR = *(*int32)(unsafe.Add(a, uint32(B+12)))
	a2 = K + 264
	a3 = K + 4
	a4 = fQ
	a5 = fR
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn11569(m, a3, a2, a4, a5, 318)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		n = a2
		o = a3
		p = a4
		q = B
		r = c
		s = a5
		t = X
		u = 7
		goto b
	}
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = 27887048
	switch Y - 1 {
	case 0:
		goto bi
	case 1:
		d = h
		goto a
	default:
		dp = 25229670
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(h)+92)) = 9
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = dp
	fW = *(*int32)(unsafe.Add(a, uint32(P+8)))
	fX = *(*int32)(unsafe.Add(a, uint32(P+12)))
	h3 = *(*int64)(unsafe.Add(a, uint32(h)+88))
	*(*int64)(unsafe.Add(a, uint32(h)+64)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(h)+80))
	*(*int64)(unsafe.Add(a, uint32(h)+72)) = h4
	a9 = O + 264
	ba = O + 4
	bb = h + 72
	bc = fX
	bd = fW
	be = h - -64
	goto as
bi:
	dp = 25222157
	goto bj
at:
	m.StepsLeft = b - 1
	Fn11578(m, ba, a9, bd, bc, 324, bb, be)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		n = a9
		o = ba
		p = bb
		q = bc
		r = h
		s = bd
		t = be
		u = 8
		goto b
	}
	goto au
aw:
	v = *(*int32)(unsafe.Add(a, uint32(bO+28)))
	du = 1
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	switch f2 - 6 {
	case 0:
		goto bk
	default:
	case 46, 49, 63, 77, 102, 118, 120, 131, 132, 133, 136, 138, 139:
		C = du
		goto c
	case 60:
		goto bl
	}
	C = 0
c:
	ac = C
i:
	if ac == 0 {
		d = ab
		goto a
	}
	gd = *(*int32)(unsafe.Add(a, uint32(v+8)))
	ge = *(*int32)(unsafe.Add(a, uint32(v+12)))
	gf = *(*int32)(unsafe.Add(a, uint32(aa+472)))
	if uint32(gf) < 2 {
		goto bm
	}
	dB = 310
bn:
	bf = dB
	bg = aa + 4
	bh = aa + 264
	bW = v
	bi = gd
	bj = ge
	goto ax
bl:
	dx = 2
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(v+dx))))
	if f6&dx != 0 {
		goto bo
	}
	dy = *(*int32)(unsafe.Add(a, uint32(v+24)))
	if dy == 0 {
		goto bp
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(v+28)))
	bT = f7
	dz = dy
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = 0
	bV = *(*int32)(unsafe.Add(a, uint32(bT)))
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(bV))))
	if f8 != 8 {
		C = bU
		goto c
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bV+16)))
	m.StepsLeft = b - 1
	ga = Fn12102(m, f9)
	a = m.M
	b = m.StepsLeft
	if ga == 0 {
		C = bU
		goto c
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bV+20)))
	m.StepsLeft = b - 1
	gc = Fn12102(m, gb)
	a = m.M
	b = m.StepsLeft
	if gc == 0 {
		C = bU
		goto c
	}
	dA = dz - 1
	if dA != 0 {
		bT = bT + 4
		dz = dA
		goto bq
	}
	ac = 1
	goto i
bk:
	dv = 2
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(v+dv))))
	if f3&dv != 0 {
		goto br
	}
	dw = *(*int32)(unsafe.Add(a, uint32(v+16)))
	if dw == 0 {
		C = du
		goto c
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(v+20)))
	bQ = f4
	bR = dw - 1
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	m.StepsLeft = b - 1
	bS = Fn12102(m, f5)
	a = m.M
	b = m.StepsLeft
	if bS == 0 {
		C = bS
		goto c
	}
	if bR != 0 {
		bQ = bQ + 4
		bR = bR - 1
		goto bs
	}
	C = bS
	goto c
br:
	ac = 1
	goto i
bo:
	ac = 1
	goto i
bp:
	ac = 1
	goto i
bm:
	dB = 311
	goto bn
ay:
	m.StepsLeft = b - 1
	Fn11569(m, bg, bh, bi, bj, bf)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		n = bf
		o = bg
		p = bh
		q = bW
		r = ab
		s = bi
		t = bj
		u = 9
		goto b
	}
	goto az
aB:
	w = *(*int32)(unsafe.Add(a, uint32(bX+28)))
	dG = 1
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	switch gk - 6 {
	case 0:
		goto bt
	default:
	case 46, 49, 63, 77, 102, 118, 120, 131, 132, 133, 136, 138, 139:
		D = dG
		goto d
	case 60:
		goto bu
	}
	D = 0
d:
	af = D
j:
	if af == 0 {
		d = ae
		goto a
	}
	gw = *(*int32)(unsafe.Add(a, uint32(w+8)))
	gx = *(*int32)(unsafe.Add(a, uint32(w+12)))
	gy = *(*int32)(unsafe.Add(a, uint32(ad+472)))
	if uint32(gy) < 2 {
		goto bv
	}
	dN = 310
bw:
	bk = dN
	bl = ad + 4
	bm = ad + 264
	b5 = w
	bn = gw
	bo = gx
	goto aC
bu:
	dJ = 2
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(w+dJ))))
	if gp&dJ != 0 {
		goto bx
	}
	dK = *(*int32)(unsafe.Add(a, uint32(w+24)))
	if dK == 0 {
		goto by
	}
	gq = *(*int32)(unsafe.Add(a, uint32(w+28)))
	b2 = gq
	dL = dK
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(b2)))
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(b4))))
	if gr != 8 {
		D = b3
		goto d
	}
	gs = *(*int32)(unsafe.Add(a, uint32(b4+16)))
	m.StepsLeft = b - 1
	gt = Fn12102(m, gs)
	a = m.M
	b = m.StepsLeft
	if gt == 0 {
		D = b3
		goto d
	}
	gu = *(*int32)(unsafe.Add(a, uint32(b4+20)))
	m.StepsLeft = b - 1
	gv = Fn12102(m, gu)
	a = m.M
	b = m.StepsLeft
	if gv == 0 {
		D = b3
		goto d
	}
	dM = dL - 1
	if dM != 0 {
		b2 = b2 + 4
		dL = dM
		goto bz
	}
	af = 1
	goto j
bt:
	dH = 2
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(w+dH))))
	if gl&dH != 0 {
		goto bA
	}
	dI = *(*int32)(unsafe.Add(a, uint32(w+16)))
	if dI == 0 {
		D = dG
		goto d
	}
	gm = *(*int32)(unsafe.Add(a, uint32(w+20)))
	bZ = gm
	b0 = dI - 1
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bZ)))
	m.StepsLeft = b - 1
	b1 = Fn12102(m, gn)
	a = m.M
	b = m.StepsLeft
	if b1 == 0 {
		D = b1
		goto d
	}
	if b0 != 0 {
		bZ = bZ + 4
		b0 = b0 - 1
		goto bB
	}
	D = b1
	goto d
bA:
	af = 1
	goto j
bx:
	af = 1
	goto j
by:
	af = 1
	goto j
bv:
	dN = 311
	goto bw
aD:
	m.StepsLeft = b - 1
	Fn11569(m, bl, bm, bn, bo, bk)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		n = bk
		o = bl
		p = bm
		q = b5
		r = ae
		s = bn
		t = bo
		u = 10
		goto b
	}
	goto aE
aG:
	x = *(*int32)(unsafe.Add(a, uint32(b6+28)))
	dS = 1
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	switch gD - 6 {
	case 0:
		goto bC
	default:
	case 46, 49, 63, 77, 102, 118, 120, 131, 132, 133, 136, 138, 139:
		E = dS
		goto e
	case 60:
		goto bD
	}
	E = 0
e:
	ai = E
k:
	if ai == 0 {
		d = ah
		goto a
	}
	gO = *(*int32)(unsafe.Add(a, uint32(x+8)))
	gP = *(*int32)(unsafe.Add(a, uint32(x+12)))
	gQ = *(*int32)(unsafe.Add(a, uint32(ag+472)))
	if uint32(gQ) < 2 {
		goto bE
	}
	dZ = 310
bF:
	bp = dZ
	bq = ag + 4
	br = ag + 264
	ce = x
	bs = gO
	bt = gP
	goto aH
bD:
	dV = 2
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(x+dV))))
	if gH&dV != 0 {
		goto bG
	}
	dW = *(*int32)(unsafe.Add(a, uint32(x+24)))
	if dW == 0 {
		goto bH
	}
	gI = *(*int32)(unsafe.Add(a, uint32(x+28)))
	cb = gI
	dX = dW
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = 0
	cd = *(*int32)(unsafe.Add(a, uint32(cb)))
	gJ = int32(*(*uint16)(unsafe.Add(a, uint32(cd))))
	if gJ != 8 {
		E = cc
		goto e
	}
	gK = *(*int32)(unsafe.Add(a, uint32(cd+16)))
	m.StepsLeft = b - 1
	gL = Fn12102(m, gK)
	a = m.M
	b = m.StepsLeft
	if gL == 0 {
		E = cc
		goto e
	}
	gM = *(*int32)(unsafe.Add(a, uint32(cd+20)))
	m.StepsLeft = b - 1
	gN = Fn12102(m, gM)
	a = m.M
	b = m.StepsLeft
	if gN == 0 {
		E = cc
		goto e
	}
	dY = dX - 1
	if dY != 0 {
		cb = cb + 4
		dX = dY
		goto bI
	}
	ai = 1
	goto k
bC:
	dT = 2
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(x+dT))))
	if gE&dT != 0 {
		goto bJ
	}
	dU = *(*int32)(unsafe.Add(a, uint32(x+16)))
	if dU == 0 {
		E = dS
		goto e
	}
	gF = *(*int32)(unsafe.Add(a, uint32(x+20)))
	b8 = gF
	b9 = dU - 1
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b8)))
	m.StepsLeft = b - 1
	ca = Fn12102(m, gG)
	a = m.M
	b = m.StepsLeft
	if ca == 0 {
		E = ca
		goto e
	}
	if b9 != 0 {
		b8 = b8 + 4
		b9 = b9 - 1
		goto bK
	}
	E = ca
	goto e
bJ:
	ai = 1
	goto k
bG:
	ai = 1
	goto k
bH:
	ai = 1
	goto k
bE:
	dZ = 311
	goto bF
aI:
	m.StepsLeft = b - 1
	Fn11569(m, bq, br, bs, bt, bp)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		n = bp
		o = bq
		p = br
		q = ce
		r = ah
		s = bs
		t = bt
		u = 11
		goto b
	}
	goto aJ
aL:
	y = *(*int32)(unsafe.Add(a, uint32(cf+28)))
	d4 = 1
	gV = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	switch gV - 6 {
	case 0:
		goto bL
	default:
	case 46, 49, 63, 77, 102, 118, 120, 131, 132, 133, 136, 138, 139:
		F = d4
		goto f
	case 60:
		goto bM
	}
	F = 0
f:
	al = F
l:
	if al == 0 {
		d = ak
		goto a
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(y+8)))
	g7 = *(*int32)(unsafe.Add(a, uint32(y+12)))
	g8 = *(*int32)(unsafe.Add(a, uint32(aj+472)))
	if uint32(g8) < 2 {
		goto bN
	}
	eb = 310
bO:
	bu = eb
	bv = aj + 4
	bw = aj + 264
	cn = y
	bx = g6
	by = g7
	goto aM
bM:
	d7 = 2
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(y+d7))))
	if gZ&d7 != 0 {
		goto bP
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(y+24)))
	if d8 == 0 {
		goto bQ
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(y+28)))
	ck = g0
	d9 = d8
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = 0
	cm = *(*int32)(unsafe.Add(a, uint32(ck)))
	g1 = int32(*(*uint16)(unsafe.Add(a, uint32(cm))))
	if g1 != 8 {
		F = cl
		goto f
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(cm+16)))
	m.StepsLeft = b - 1
	g3 = Fn12102(m, g2)
	a = m.M
	b = m.StepsLeft
	if g3 == 0 {
		F = cl
		goto f
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(cm+20)))
	m.StepsLeft = b - 1
	g5 = Fn12102(m, g4)
	a = m.M
	b = m.StepsLeft
	if g5 == 0 {
		F = cl
		goto f
	}
	ea = d9 - 1
	if ea != 0 {
		ck = ck + 4
		d9 = ea
		goto bR
	}
	al = 1
	goto l
bL:
	d5 = 2
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(y+d5))))
	if gW&d5 != 0 {
		goto bS
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(y+16)))
	if d6 == 0 {
		F = d4
		goto f
	}
	gX = *(*int32)(unsafe.Add(a, uint32(y+20)))
	ch = gX
	ci = d6 - 1
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ch)))
	m.StepsLeft = b - 1
	cj = Fn12102(m, gY)
	a = m.M
	b = m.StepsLeft
	if cj == 0 {
		F = cj
		goto f
	}
	if ci != 0 {
		ch = ch + 4
		ci = ci - 1
		goto bT
	}
	F = cj
	goto f
bS:
	al = 1
	goto l
bP:
	al = 1
	goto l
bQ:
	al = 1
	goto l
bN:
	eb = 311
	goto bO
aN:
	m.StepsLeft = b - 1
	Fn11569(m, bv, bw, bx, by, bu)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		n = bu
		o = bv
		p = bw
		q = cn
		r = ak
		s = bx
		t = by
		u = 12
		goto b
	}
	goto aO
aQ:
	z = *(*int32)(unsafe.Add(a, uint32(co+32)))
	eg = 1
	hd = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	switch hd - 6 {
	case 0:
		goto bU
	default:
	case 46, 49, 63, 77, 102, 118, 120, 131, 132, 133, 136, 138, 139:
		G = eg
		goto g
	case 60:
		goto bV
	}
	G = 0
g:
	ao = G
m:
	if ao == 0 {
		d = an
		goto a
	}
	ho = *(*int32)(unsafe.Add(a, uint32(z+8)))
	hp = *(*int32)(unsafe.Add(a, uint32(z+12)))
	hq = *(*int32)(unsafe.Add(a, uint32(am+472)))
	if uint32(hq) < 2 {
		goto bW
	}
	en = 310
bX:
	bz = en
	bA = am + 4
	bB = am + 264
	cw = z
	bC = ho
	bD = hp
	goto aR
bV:
	ej = 2
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(z+ej))))
	if hh&ej != 0 {
		goto bY
	}
	ek = *(*int32)(unsafe.Add(a, uint32(z+24)))
	if ek == 0 {
		goto bZ
	}
	hi = *(*int32)(unsafe.Add(a, uint32(z+28)))
	ct = hi
	el = ek
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = 0
	cv = *(*int32)(unsafe.Add(a, uint32(ct)))
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(cv))))
	if hj != 8 {
		G = cu
		goto g
	}
	hk = *(*int32)(unsafe.Add(a, uint32(cv+16)))
	m.StepsLeft = b - 1
	hl = Fn12102(m, hk)
	a = m.M
	b = m.StepsLeft
	if hl == 0 {
		G = cu
		goto g
	}
	hm = *(*int32)(unsafe.Add(a, uint32(cv+20)))
	m.StepsLeft = b - 1
	hn = Fn12102(m, hm)
	a = m.M
	b = m.StepsLeft
	if hn == 0 {
		G = cu
		goto g
	}
	em = el - 1
	if em != 0 {
		ct = ct + 4
		el = em
		goto b0
	}
	ao = 1
	goto m
bU:
	eh = 2
	he = int32(*(*uint8)(unsafe.Add(a, uint32(z+eh))))
	if he&eh != 0 {
		goto b1
	}
	ei = *(*int32)(unsafe.Add(a, uint32(z+16)))
	if ei == 0 {
		G = eg
		goto g
	}
	hf = *(*int32)(unsafe.Add(a, uint32(z+20)))
	cq = hf
	cr = ei - 1
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hg = *(*int32)(unsafe.Add(a, uint32(cq)))
	m.StepsLeft = b - 1
	cs = Fn12102(m, hg)
	a = m.M
	b = m.StepsLeft
	if cs == 0 {
		G = cs
		goto g
	}
	if cr != 0 {
		cq = cq + 4
		cr = cr - 1
		goto b2
	}
	G = cs
	goto g
b1:
	ao = 1
	goto m
bY:
	ao = 1
	goto m
bZ:
	ao = 1
	goto m
bW:
	en = 311
	goto bX
aS:
	m.StepsLeft = b - 1
	Fn11569(m, bA, bB, bC, bD, bz)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		n = bz
		o = bA
		p = bB
		q = cw
		r = an
		s = bC
		t = bD
		u = 13
		goto b
	}
	goto aT
aV:
	A = *(*int32)(unsafe.Add(a, uint32(cx+60)))
	et = 1
	hv = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	switch hv - 6 {
	case 0:
		goto b3
	default:
	case 46, 49, 63, 77, 102, 118, 120, 131, 132, 133, 136, 138, 139:
		H = et
		goto h
	case 60:
		goto b4
	}
	H = 0
h:
	aq = H
n:
	if aq == 0 {
		d = bE
		goto a
	}
	hG = *(*int32)(unsafe.Add(a, uint32(A+8)))
	hH = *(*int32)(unsafe.Add(a, uint32(A+12)))
	hI = *(*int32)(unsafe.Add(a, uint32(ap+472)))
	if uint32(hI) < 2 {
		goto b5
	}
	eA = 310
b6:
	cE = eA
	cF = ap + 4
	cG = ap + 264
	eB = A
	cH = hG
	cI = hH
	goto aW
b4:
	ew = 2
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(A+ew))))
	if hz&ew != 0 {
		goto b7
	}
	ex = *(*int32)(unsafe.Add(a, uint32(A+24)))
	if ex == 0 {
		goto b8
	}
	hA = *(*int32)(unsafe.Add(a, uint32(A+28)))
	cB = hA
	ey = ex
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = 0
	cD = *(*int32)(unsafe.Add(a, uint32(cB)))
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(cD))))
	if hB != 8 {
		H = cC
		goto h
	}
	hC = *(*int32)(unsafe.Add(a, uint32(cD+16)))
	m.StepsLeft = b - 1
	hD = Fn12102(m, hC)
	a = m.M
	b = m.StepsLeft
	if hD == 0 {
		H = cC
		goto h
	}
	hE = *(*int32)(unsafe.Add(a, uint32(cD+20)))
	m.StepsLeft = b - 1
	hF = Fn12102(m, hE)
	a = m.M
	b = m.StepsLeft
	if hF == 0 {
		H = cC
		goto h
	}
	ez = ey - 1
	if ez != 0 {
		cB = cB + 4
		ey = ez
		goto b9
	}
	aq = 1
	goto n
b3:
	eu = 2
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(A+eu))))
	if hw&eu != 0 {
		goto ca
	}
	ev = *(*int32)(unsafe.Add(a, uint32(A+16)))
	if ev == 0 {
		H = et
		goto h
	}
	hx = *(*int32)(unsafe.Add(a, uint32(A+20)))
	cy = hx
	cz = ev - 1
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hy = *(*int32)(unsafe.Add(a, uint32(cy)))
	m.StepsLeft = b - 1
	cA = Fn12102(m, hy)
	a = m.M
	b = m.StepsLeft
	if cA == 0 {
		H = cA
		goto h
	}
	if cz != 0 {
		cy = cy + 4
		cz = cz - 1
		goto cb
	}
	H = cA
	goto h
ca:
	aq = 1
	goto n
b7:
	aq = 1
	goto n
b8:
	aq = 1
	goto n
b5:
	eA = 311
	goto b6
aX:
	m.StepsLeft = b - 1
	Fn11569(m, cF, cG, cH, cI, cE)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		n = cE
		o = cF
		p = cG
		q = eB
		r = bE
		s = cH
		t = cI
		u = 14
		goto b
	}
	goto aY
aZ:
	m.G0 = d + 96
	goto a0
}
func Fn12133(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, hp, hq, hr, hs, ht, A, hu, hv, hw, hx, hy, hz, hA, hB, hC int32
	var hD, hE, hF, hG, hH, hI, w, aO, cY, eH, eI, aw, eJ, cZ, W, bx int32
	var eK, X, P, Q, R, hJ, hK, hL, hM, hN, hO, hP, f, hQ, hR, eL int32
	var eM, eN, hS, c0, ax, B, hT, c1, hU, c2, hV, hW, ak, c3, c4, c5 int32
	var c6, by, c7, eO, c8, c9, hX, ay, da, eP, hY, hZ, bz, aP, eQ, eR int32
	var Y, h0, aQ, db, bA, dc, eS, dd, de, h1, Z, df, eT, bB, h2, dg int32
	var eU, h3, dh, bC, eV, eW, di, dj, h4, h5, h6, al, dk, dl, dm, dn int32
	var bD, do, eX, dp, dq, h7, az, dr, eY, h8, h9, bE, aR, eZ, e0, am int32
	var ia, bF, ds, bG, dt, e1, du, dv, ib, an, dw, ic, id, dx, bH, e2 int32
	var e3, e4, e5, e6, e7, aA, bI, aa, dy, aB, aS, ie, e8, bJ, bK, bL int32
	var ig, e9, ih, ii, dz, fa, bM, ij, ik, il, bN, bO, im, fb, in, io int32
	var c, ao, ap, aT, fc, d, fd, ip, bP, ab, bQ, iq, ir, bR, is, it int32
	var fe, iu, aC, bS, bT, iv, iw, ix, aq, iy, iz, iA, aU, iB, iC, iD int32
	var J, iE, iF, ff, iG, iH, dA, fg, iI, iJ, fh, bU, fi, fj, fk, bV int32
	var bW, bX, bY, iK, fl, fm, dB, iL, fn, fo, fp, fq, fr, fs, dC, dD int32
	var aD, aE, iM, iN, iO, ft, aV, K, bZ, iP, iQ, aW, iR, iS, iT, dE int32
	var iU, ar, dF, iV, iW, iX, iY, iZ, i0, i1, i2, fu, i3, fv, fw, i4 int32
	var i5, fx, i6, i7, fy, i8, i9, fz, fA, ja, jb, jc, dG, jd, fB, je int32
	var jf, jg, jh, ji, jj, jk, aX, jl, fC, b0, fD, jm, dH, jn, fE, fF int32
	var dI, fG, fH, dJ, b1, dK, dL, dM, jo, fI, fJ, x, G, e, fK, dN int32
	var H, ac, E, C, z, fL, S, jp, fM, b2, y, jq, jr, aY, b3, js int32
	var jt, aZ, ju, jv, jw, dO, jx, ad, dP, jy, jz, jA, jB, jC, jD, jE int32
	var jF, fN, jG, fO, fP, jH, jI, fQ, jJ, jK, fR, jL, jM, fS, fT, jN int32
	var jO, jP, dQ, jQ, fU, jR, jS, jT, jU, jV, jW, jX, a0, jY, fV, b4 int32
	var fW, jZ, fX, b5, fY, fZ, b6, dR, dS, j0, f0, b7, T, j1, j2, f1 int32
	var j3, b8, as, j4, j5, j6, b9, ca, j7, j8, j9, U, ka, kb, kc, cb int32
	var kd, ke, kf, V, kg, kh, ki, dT, dU, f2, kj, kk, f3, cc, f4, f5 int32
	var cd, ce, aF, kl, dV, dW, km, f6, kn, ko, cf, a1, L, cg, kp, kq int32
	var a2, kr, ks, kt, dX, ku, dY, at, kv, kw, kx, ky, kz, kA, kB, kC int32
	var f7, kD, f8, f9, kE, kF, ga, kG, kH, gb, kI, kJ, gc, gd, kK, kL int32
	var kM, dZ, kN, ge, kO, kP, kQ, kR, kS, kT, kU, a3, kV, gf, gg, ch int32
	var kW, d0, gh, d1, kX, gi, gj, gk, gl, gm, gn, ci, d2, d3, gp, a4 int32
	var aG, kY, gq, gr, cj, d4, aH, kZ, aI, a5, a6, gs, d5, ae, gt, gu int32
	var k0, k1, k2, ck, a7, N, a8, k3, k4, a9, k5, k6, k7, d6, k8, d7 int32
	var af, k9, la, lb, lc, ld, le, lf, lg, gv, lh, gw, gx, li, lj, gy int32
	var lk, ll, gz, lm, ln, gA, gB, lo, lp, lq, d8, lr, gC, ls, lt, lu int32
	var lv, lw, lx, ly, ba, lz, gD, gE, cl, lA, lB, gF, gG, bb, cm, aJ int32
	var lC, lD, gH, d9, gI, bc, cn, gJ, lE, lF, gK, gL, gM, co, cp, bd int32
	var ea, eb, ec, ed, ee, ef, lG, lH, lI, gN, ag, I, be, bf, bg, bh int32
	var aK, bi, bj, bk, bl, lJ, cq, lK, lL, lM, bm, lN, gO, lO, bn, lP int32
	var lQ, lR, lS, lT, ah, lU, lV, lW, lX, lY, lZ, l3, l4, au, eg, eh int32
	var cr, cs, gP, gQ, gR, l5, l6, l7, l8, l9, ma, mb, ei, mc, md, gS int32
	var me, mf, gT, gU, aL, ct, ej, gV, ai, ek, mg, gW, cu, cv, cw, mh int32
	var gX, mi, mj, el, em, en, mk, ml, mm, eo, ep, mn, gY, mo, mp, gZ int32
	var g0, g1, g2, mq, mr, ms, mt, mu, mv, aj, mw, mx, my, mz, mA, mB int32
	var eq, cx, mC, mD, mE, cy, cz, aM, g3, cA, g4, bo, cB, cC, bp, cD int32
	var bq, mF, mG, O, cE, mH, mI, br, mJ, mK, mL, er, mM, av, es, mN int32
	var mO, mP, mQ, mR, mS, mT, mU, g5, mV, g6, g7, mW, mX, g8, mY, mZ int32
	var g9, m0, m1, ha, hb, m2, m3, m4, et, m5, hc, m6, m7, m8, m9, na int32
	var nb, nc, bs, nd, hd, cF, he, ne, hf, hg, hh, hi, cG, cH, eu, cI int32
	var aN, cJ, ev, cK, bt, cL, cM, cN, nf, ng, bu, cO, hj, hk, hl, hm int32
	var ew, cP, cQ, ex, ey, ez, eA, eB, cR, eC, eD, eE, nh, ni, cS, nj int32
	var nk, cT, cU, cV, nl, bv, bw, eF, eG, nm, nn, hn, ho, cW, cX, no int32
	var g, h, i, j, k, l, n, o, p, q, r, s, t, u, v, np int32
	var nq, nr, ns, nt, nu, D, nv, nw, nx int32
	var ny, nz int64
	_, _, _, _ = hX, h1, h7, ib
	F = 0
	hp = m.G1
	if hp == 2 {
		goto J
	}
	w = l0
	aO = l1
	cY = l2
	eH = F
	eI = F
	aw = F
	eJ = F
	cZ = F
	W = F
	bx = F
	eK = F
	X = F
	P = F
	Q = F
	R = F
K:
	hJ = m.G1
	if hJ == 2 {
		goto L
	}
	f = F
M:
	hQ = m.G1
	if hQ == 0 {
		goto N
	}
	c0 = eI
	ax = eJ
	B = eK
O:
	hT = m.G1
	if hT == 0 {
		goto P
	}
	aA = aO
	bI = cY
	aa = eH
	dy = c0
	aB = ax
	aS = cZ
Q:
	ie = m.G1
	if ie == 0 {
		goto R
	}
	bJ = w
	bK = bI
	bL = dy
S:
	ig = m.G1
	e9 = 0
	if base.B2i32(ig == e9)|base.B2i32(f == e9) != 0 {
		goto T
	}
U:
	ii = m.G1
	if ii == 0 {
		cW = aA
		cX = B
		goto g
	}
	dz = bJ
	fa = bK
	bM = bL
V:
	ij = m.G1
	if ij == 0 {
		goto W
	}
	bN = dz
	bO = fa
X:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(f == 1) != 0 {
		goto Y
	}
Z:
	io = m.G1
	if io == 0 {
		cW = aA
		cX = B
		goto g
	}
	c = bN
	ao = aA
	ap = bO
	aT = aa
	fc = bM
	d = aB
	fd = aS
aa:
	ip = m.G1
	if ip == 0 {
		goto ab
	}
	bP = fc
	ab = fd
	bQ = bx
ac:
	iq = m.G1
	if iq == 0 {
		goto ad
	}
	bR = bP
ae:
	is = m.G1
	if is == 0 {
		goto af
	}
	aC = aT
	bS = bR
	bT = bQ
ag:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(f == 2) != 0 {
		goto ah
	}
	aq = bS
ai:
	iy = m.G1
	if iy == 0 {
		goto aj
	}
	aU = bT
ak:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(f == 3) != 0 {
		goto al
	}
	J = aC
am:
	iE = m.G1
	if iE == 0 {
		goto an
	}
	fi = aq
	fj = ab
	fk = aU
ao:
	bV = J
	bW = fi
	bX = fj
	bY = fk
h:
	iK = m.G1
	if iK == 0 {
		goto ap
	}
	fp = bV
	fq = bW
	fr = bX
	fs = bY
aq:
	dC = fp
	dD = fq
	aD = fr
	aE = fs
p:
	iM = m.G1
	if iM == 0 {
		goto ar
	}
	aV = dC
	K = dD
	bZ = aw
as:
	iP = m.G1
	if iP == 0 {
		goto at
	}
	aW = bZ
au:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(f == 4) != 0 {
		goto av
	}
	dE = aV
aw:
	iU = m.G1
	if iU == 0 {
		b0 = dE
		fD = aW
		goto ax
	}
	ar = dE
	dF = aW
ay:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(f == 5) != 0 {
		goto az
	}
	fC = ar
aA:
	b0 = fC
	fD = dF
ax:
	jm = m.G1
	if jm == 0 {
		goto aB
	}
	dJ = b0
	b1 = K
	dK = fD
	dL = W
	dM = X
aC:
	jo = m.G1
	if jo == 0 {
		goto aD
	}
	fI = P
	fJ = R
aE:
	x = ao
	G = ap
	e = dJ
	fK = b1
	dN = dK
	H = aD
	ac = dL
	E = aE
	C = dM
	z = fI
	fL = Q
	S = fJ
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jp = m.G1
	if jp == 0 {
		goto aG
	}
	b2 = fK
	y = fL
aH:
	jq = m.G1
	if jq == 0 {
		goto aI
	}
	aY = b2
	b3 = dN
aJ:
	js = m.G1
	if js == 0 {
		goto aK
	}
	aZ = b3
aL:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(f == 6) != 0 {
		goto aM
	}
	dO = aY
aN:
	jx = m.G1
	if jx == 0 {
		b4 = dO
		fW = aZ
		goto aO
	}
	ad = dO
	dP = aZ
aP:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(f == 7) != 0 {
		goto aQ
	}
	fV = ad
aR:
	b4 = fV
	fW = dP
aO:
	jZ = m.G1
	if jZ == 0 {
		goto aS
	}
	b7 = b4
	T = fW
aT:
	j1 = m.G1
	if j1 == 0 {
		goto aU
	}
	b8 = b7
	as = H
aV:
	j4 = m.G1
	if j4 == 0 {
		goto aW
	}
	b9 = b8
	ca = ac
aX:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(f == 8) != 0 {
		goto aY
	}
	U = b9
aZ:
	ka = m.G1
	if ka == 0 {
		goto a0
	}
	cb = ca
a1:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(f == 9) != 0 {
		goto a2
	}
	V = e
a3:
	kg = m.G1
	if kg == 0 {
		goto a4
	}
	f4 = V
	f5 = cb
a5:
	cd = f4
	ce = U
	aF = f5
i:
	kl = m.G1
	if kl == 0 {
		goto a6
	}
	cf = G
	a1 = cd
	L = ce
	cg = S
a7:
	kp = m.G1
	if kp == 0 {
		goto a8
	}
	a2 = cf
a9:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(f == 10) != 0 {
		goto ba
	}
	dX = a1
bb:
	ku = m.G1
	if ku == 0 {
		gg = a2
		ch = dX
		goto bc
	}
	dY = a2
	at = dX
bd:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(f == 11) != 0 {
		goto be
	}
	gf = at
bf:
	gg = dY
	ch = gf
bc:
	kW = m.G1
	if kW == 0 {
		goto bg
	}
	gj = gg
	gk = L
	gl = E
bh:
	gm = gj
	gn = ch
	ci = gk
	d2 = T
	d3 = as
	gp = aF
	a4 = gl
	aG = cg
bi:
	kY = m.G1
	if kY == 0 {
		goto bj
	}
	cj = gm
	d4 = gn
	aH = gp
bk:
	kZ = m.G1
	if kZ == 0 {
		goto bl
	}
	aI = d2
	a5 = z
	a6 = y
bm:
	gs = cj
	d5 = d4
	ae = ci
	gt = d3
	gu = C
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k0 = m.G1
	if k0 == 0 {
		goto bo
	}
	ck = gs
	a7 = d5
	N = gt
	a8 = gu
bp:
	k3 = m.G1
	if k3 == 0 {
		goto bq
	}
	a9 = ck
br:
	k5 = m.G1
	if base.B2i32(k5 == 0)|base.B2i32(f == 12) != 0 {
		goto bs
	}
	d6 = a7
bt:
	k8 = m.G1
	if k8 == 0 {
		gE = a9
		cl = d6
		goto bu
	}
	d7 = a9
	af = d6
bv:
	k9 = m.G1
	if base.B2i32(k9 == 0)|base.B2i32(f == 13) != 0 {
		goto bw
	}
	gD = af
bx:
	gE = d7
	cl = gD
bu:
	lA = m.G1
	if lA == 0 {
		goto by
	}
	gI = gE
	bc = cl
	cn = ae
	gJ = a8
bz:
	lE = m.G1
	if lE == 0 {
		goto bA
	}
	gL = x
	gM = bc
bB:
	co = gL
	cp = gI
	bd = gM
	ea = cn
	eb = aI
	ec = N
	ed = gJ
	ee = a5
	ef = a6
bC:
	lG = m.G1
	if base.B2i32(lG == 0)|base.B2i32(f == 14) != 0 {
		goto bD
	}
bE:
	lI = m.G1
	if lI == 0 {
		cT = co
		cU = cp
		cV = bd
		goto j
	}
	gN = co
	ag = cp
	I = bd
	be = ea
	bf = eb
	bg = ec
	bh = aH
	aK = a4
	bi = ed
	bj = ee
	bk = ef
	bl = aG
bF:
	lJ = m.G1
	if lJ != 0 {
		goto bG
	}
	cq = B + 8
bH:
	lK = m.G1
	if base.B2i32(lK == 0)|base.B2i32(f == 15) != 0 {
		goto bI
	}
	bm = cq
bJ:
	lN = m.G1
	if bm != 0 {
		goto bK
	}
	gO = 1
bL:
	if gO != 0 {
		goto bM
	}
bN:
	mB = m.G1
	if mB == 0 {
		goto bO
	}
	cx = bm
bP:
	mC = m.G1
	if base.B2i32(mC == 0)|base.B2i32(f == 17) != 0 {
		goto bQ
	}
bR:
	mE = m.G1
	if mE == 0 {
		cT = cx
		cU = ag
		cV = I
		goto j
	}
	cy = cx
	cz = ag
	aM = I
	g3 = be
	cA = bf
	g4 = bg
	bo = bh
	cB = aK
	cC = bi
	bp = bj
	cD = bk
	bq = bl
bS:
	mF = m.G1
	if mF == 0 {
		goto bT
	}
	O = g3
	cE = g4
bU:
	mH = m.G1
	if mH == 0 {
		goto bV
	}
	br = cE
bW:
	mJ = m.G1
	if base.B2i32(mJ == 0)|base.B2i32(f == 18) != 0 {
		goto bX
	}
	er = aM
bY:
	mM = m.G1
	if mM == 0 {
		cF = er
		he = br
		goto bZ
	}
	av = er
	es = br
b0:
	mN = m.G1
	if base.B2i32(mN == 0)|base.B2i32(f == 19) != 0 {
		goto b1
	}
	hd = av
b2:
	cF = hd
	he = es
bZ:
	ne = m.G1
	if ne == 0 {
		goto b3
	}
	hh = O
	hi = he
b4:
	cG = cy
	cH = cz
	eu = cF
	cI = hh
	aN = cA
	cJ = hi
	ev = bo
	cK = cB
	bt = cC
	cL = bp
	cM = cD
	cN = bq
q:
	nf = m.G1
	if nf == 0 {
		goto b5
	}
	hk = eu
	hl = cI
	hm = ev
b6:
	ew = cG
	cP = cH
	cQ = hk
	ex = hl
	ey = aN
	ez = cJ
	eA = hm
	eB = cK
	cR = bt
	eC = cL
	eD = cM
	eE = cN
r:
	nh = m.G1
	if nh == 0 {
		goto b7
	}
	cS = ew
b8:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(f == 20) != 0 {
		goto b9
	}
ca:
	cT = cS
	cU = cP
	cV = cQ
j:
	nl = m.G1
	if nl == 0 {
		goto cb
	}
	bv = cT
	bw = cU
	eF = cV
	eG = B
s:
	nm = m.G1
	if nm == 0 {
		goto cc
	}
	ho = bv
cd:
	cW = ho
	cX = eG
g:
	no = m.G1
	if no == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 60
	ht = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = *(*int32)(unsafe.Add(a, uint32(A)))
	hv = *(*int32)(unsafe.Add(a, uint32(A)+8))
	hw = *(*int32)(unsafe.Add(a, uint32(A)+12))
	hx = *(*int32)(unsafe.Add(a, uint32(A)+16))
	hy = *(*int32)(unsafe.Add(a, uint32(A)+20))
	hz = *(*int32)(unsafe.Add(a, uint32(A)+24))
	hA = *(*int32)(unsafe.Add(a, uint32(A)+28))
	hB = *(*int32)(unsafe.Add(a, uint32(A)+32))
	hC = *(*int32)(unsafe.Add(a, uint32(A)+36))
	hD = *(*int32)(unsafe.Add(a, uint32(A)+40))
	hE = *(*int32)(unsafe.Add(a, uint32(A)+44))
	hF = *(*int32)(unsafe.Add(a, uint32(A)+48))
	hG = *(*int32)(unsafe.Add(a, uint32(A)+52))
	hH = *(*int32)(unsafe.Add(a, uint32(A)+56))
	hI = *(*int32)(unsafe.Add(a, uint32(A)+4))
	w = hu
	aO = hI
	cY = hv
	eH = hx
	eI = hw
	aw = hy
	eJ = hz
	cZ = hA
	W = hB
	bx = hC
	eK = hD
	X = hE
	P = hF
	Q = hH
	R = hG
	goto K
a:
	np = m.G2
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = v
	nr = m.G2
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = nt + 4
	nu = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(D)+56)) = t
	nv = m.G2
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nv))) = nx + 60
	m.StepsLeft = b
	return 0
L:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 4
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	f = hP
	goto M
N:
	hR = m.G0
	eL = 16
	eM = hR - eL
	m.G0 = eM
	eN = *(*int32)(unsafe.Add(a, uint32(w+12)))
	hS = *(*int32)(unsafe.Add(a, uint32(w+eL)))
	c0 = base.B2i32(uint32(hS) <= uint32(eN))
	ax = eN
	B = eM
	goto O
P:
	if c0 == 0 {
		goto cf
	}
cg:
	c2 = *(*int32)(unsafe.Add(a, uint32(w+24)))
	if c2 == 0 {
		goto ch
	}
	hW = *(*int32)(unsafe.Add(a, uint32(w+8)))
	ak = ax - hW
	c3 = *(*int32)(unsafe.Add(a, uint32(w+20)))
	if c3 == 0 {
		Y = ak
		goto t
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(c3+4)))
	if c6 == c5 {
		bz = c5
		aP = ak
		goto u
	}
	by = c5
	c7 = c6
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = 1
	c8 = int32(uint32(c7-by)>>(uint(eO)%32)) + by
	c9 = *(*int32)(unsafe.Add(a, uint32(c4+c8<<3)))
	hX = base.B2i32(uint32(ak) < uint32(c9))
	if uint32(ak) < uint32(c9) {
		goto cj
	}
	ay = c8 + eO
ck:
	if uint32(ak) < uint32(c9) {
		goto cl
	}
	da = c7
cm:
	if uint32(ay) < uint32(da) {
		by = ay
		c7 = da
		goto ci
	}
	if ay == 0 {
		goto cn
	}
	eP = c4 + ay<<3
	hY = *(*int32)(unsafe.Add(a, uint32(eP-8)))
	hZ = *(*int32)(unsafe.Add(a, uint32(eP-4)))
	bz = ay
	aP = ak - hY + hZ
u:
	if uint32(c6) <= uint32(bz) {
		Y = aP
		goto t
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(c4+bz<<3+4)))
	if uint32(aP) < uint32(eQ) {
		goto co
	}
	eR = eQ
cp:
	Y = eR
t:
	h0 = *(*int32)(unsafe.Add(a, uint32(w+28)))
	aQ = *(*int32)(unsafe.Add(a, uint32(c2)))
	db = *(*int32)(unsafe.Add(a, uint32(c2+4)))
	if db == 0 {
		goto v
	}
	bA = 0
	dc = db
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = 1
	dd = int32(uint32(dc-bA)>>(uint(eS)%32)) + bA
	de = *(*int32)(unsafe.Add(a, uint32(aQ+dd<<3)))
	h1 = base.B2i32(uint32(Y) < uint32(de))
	if uint32(Y) < uint32(de) {
		goto cr
	}
	Z = dd + eS
cs:
	if uint32(Y) < uint32(de) {
		goto ct
	}
	df = dc
cu:
	if uint32(Z) < uint32(df) {
		bA = Z
		dc = df
		goto cq
	}
	if Z == 0 {
		bB = Z
		goto cv
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aQ+Z<<3-8)))
	if eT != Y {
		dg = Z
		eU = eT
		goto cw
	}
	bB = Z - 1
cv:
	if bB == 0 {
		goto v
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(aQ+bB<<3-8)))
	dg = bB
	eU = h2
cw:
	h3 = *(*int32)(unsafe.Add(a, uint32(aQ+dg<<3-4)))
	dh = dg
	bC = h3 + (Y - eU)
cx:
	if uint32(db) <= uint32(dh) {
		di = bC
		goto w
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aQ+dh<<3+4)))
	if uint32(bC) < uint32(eV) {
		goto cy
	}
	eW = eV
cz:
	di = eW
w:
	dj = *(*int32)(unsafe.Add(a, uint32(w+24)))
	if dj == 0 {
		goto cA
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(w+8)))
	al = ax - h6
	dk = *(*int32)(unsafe.Add(a, uint32(w+20)))
	if dk == 0 {
		am = al
		goto x
	}
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = 0
	dn = *(*int32)(unsafe.Add(a, uint32(dk+4)))
	if dn == dm {
		bE = dm
		aR = al
		goto y
	}
	bD = dm
	do = dn
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = 1
	dp = int32(uint32(do-bD)>>(uint(eX)%32)) + bD
	dq = *(*int32)(unsafe.Add(a, uint32(dl+dp<<3)))
	h7 = base.B2i32(uint32(al) < uint32(dq))
	if uint32(al) < uint32(dq) {
		goto cC
	}
	az = dp + eX
cD:
	if uint32(al) < uint32(dq) {
		goto cE
	}
	dr = do
cF:
	if uint32(az) < uint32(dr) {
		bD = az
		do = dr
		goto cB
	}
	if az == 0 {
		goto cG
	}
	eY = dl + az<<3
	h8 = *(*int32)(unsafe.Add(a, uint32(eY-8)))
	h9 = *(*int32)(unsafe.Add(a, uint32(eY-4)))
	bE = az
	aR = al - h8 + h9
y:
	if uint32(dn) <= uint32(bE) {
		am = aR
		goto x
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(dl+bE<<3+4)))
	if uint32(aR) < uint32(eZ) {
		goto cH
	}
	e0 = eZ
cI:
	am = e0
x:
	ia = *(*int32)(unsafe.Add(a, uint32(w+28)))
	bF = *(*int32)(unsafe.Add(a, uint32(dj)))
	ds = *(*int32)(unsafe.Add(a, uint32(dj+4)))
	if ds == 0 {
		goto z
	}
	bG = 0
	dt = ds
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = 1
	du = int32(uint32(dt-bG)>>(uint(e1)%32)) + bG
	dv = *(*int32)(unsafe.Add(a, uint32(bF+du<<3)))
	ib = base.B2i32(uint32(am) < uint32(dv))
	if uint32(am) < uint32(dv) {
		goto cK
	}
	an = du + e1
cL:
	if uint32(am) < uint32(dv) {
		goto cM
	}
	dw = dt
cN:
	if uint32(an) < uint32(dw) {
		bG = an
		dt = dw
		goto cJ
	}
	if an == 0 {
		goto z
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bF+an<<3-8)))
	id = *(*int32)(unsafe.Add(a, uint32(bF+an<<3-4)))
	dx = an
	bH = id + (am - ic)
cO:
	if uint32(ds) <= uint32(dx) {
		e4 = bH
		goto cP
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bF+dx<<3+4)))
	if uint32(bH) < uint32(e2) {
		goto cQ
	}
	e3 = e2
cR:
	e4 = e3
cP:
	e5 = e4
cS:
	e6 = w + 62
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e6))))
	aA = 0
	bI = base.B2i32(e7 != 8)
	aa = di
	dy = e6
	aB = e5
	aS = e7
	goto Q
cf:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	hU = base.B2i32(c1 != aO)
	if c1 != aO {
		c = w
		ao = aO
		ap = cY
		aT = c1
		fc = hU
		d = ax
		fd = cZ
		goto aa
	}
	goto cg
ch:
	hV = *(*int32)(unsafe.Add(a, uint32(w+32)))
	di = hV
	goto w
cj:
	ay = by
	goto ck
cl:
	da = c8
	goto cm
cn:
	bz = 0
	aP = ak
	goto u
co:
	eR = aP
	goto cp
v:
	dh = 0
	bC = Y + h0
	goto cx
cr:
	Z = bA
	goto cs
ct:
	df = dd
	goto cu
cy:
	eW = bC
	goto cz
cA:
	h4 = *(*int32)(unsafe.Add(a, uint32(w+32)))
	h5 = *(*int32)(unsafe.Add(a, uint32(w+36)))
	e5 = h5 + h4
	goto cS
cC:
	az = bD
	goto cD
cE:
	dr = dp
	goto cF
cG:
	bE = 0
	aR = al
	goto y
cH:
	e0 = aR
	goto cI
z:
	dx = 0
	bH = am + ia
	goto cO
cK:
	an = bG
	goto cL
cM:
	dw = du
	goto cN
cQ:
	e3 = bH
	goto cR
R:
	if bI != 0 {
		dz = w
		fa = bI
		bM = dy
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 19
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 25166243
	e8 = *(*int32)(unsafe.Add(a, uint32(w)))
	ny = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(B))) = ny
	bJ = e8 + 276
	bK = e8 + 4
	bL = aB - aa
	goto S
T:
	m.StepsLeft = b - 1
	Fn11575(m, bK, bJ, aa, bL, 253, B)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		g = bJ
		h = aA
		i = bK
		j = aa
		k = bL
		l = aw
		n = aB
		o = aS
		p = W
		q = bx
		r = X
		s = P
		t = Q
		u = R
		v = 0
		goto a
	}
	goto U
W:
	ik = aS + 1
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(ik)
	il = *(*int32)(unsafe.Add(a, uint32(dz+4)))
	bN = il
	bO = aB - aa
	goto X
Y:
	m.StepsLeft = b - 1
	Fn12115(m, bN, aa, bO, 25166243, 19)
	a = m.M
	b = m.StepsLeft
	fb = 1
	in = m.G1
	if in == fb {
		g = bN
		h = aA
		i = bO
		j = aa
		k = bM
		l = aw
		n = aB
		o = aS
		p = W
		q = bx
		r = X
		s = P
		t = Q
		u = R
		v = fb
		goto a
	}
	goto Z
ab:
	bP = base.B2i32(uint32((aT-48)&255) < 10)
	ab = 1
	bQ = d
	goto ac
ad:
	if bP != 0 {
		dC = aT
		dD = bP
		aD = ab
		aE = bQ
		goto p
	}
	ir = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	bR = base.B2i32(0 <= ir)
	goto ae
af:
	if bR != 0 {
		bV = aT
		bW = bR
		bX = ab
		bY = bQ
		goto h
	}
	it = *(*int32)(unsafe.Add(a, uint32(c+16)))
	fe = c + 40
	iu = *(*int32)(unsafe.Add(a, uint32(fe)))
	aC = fe
	bS = iu
	bT = it - d
	goto ag
ah:
	m.StepsLeft = b - 1
	iw = Fn11585(m, bS, d, bT)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		g = c
		h = ao
		i = ap
		j = aC
		k = bS
		l = aw
		n = d
		o = ab
		p = W
		q = bT
		r = X
		s = P
		t = Q
		u = R
		v = 2
		goto a
	}
	aq = iw
	goto ai
aj:
	iz = base.B2i32(aq == 0)
	if aq == 0 {
		bV = aC
		bW = aq
		bX = ab
		bY = iz
		goto h
	}
	iA = *(*int32)(unsafe.Add(a, uint32(aC)))
	aU = iA
	goto ak
al:
	m.StepsLeft = b - 1
	iC = Fn11584(m, aU, d, aq)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		g = c
		h = ao
		i = ap
		j = aC
		k = aq
		l = aw
		n = d
		o = ab
		p = W
		q = aU
		r = X
		s = P
		t = Q
		u = R
		v = 3
		goto a
	}
	J = iC
	goto am
an:
	iF = base.B2i32(J < 0)
	if J < 0 {
		bV = J
		bW = iF
		bX = ab
		bY = aU
		goto h
	}
	ff = 1
	iG = *(*int32)(unsafe.Add(a, uint32(c)))
	iH = *(*int32)(unsafe.Add(a, uint32(iG+472)))
	if uint32(J) <= 130047 {
		goto cT
	}
	bU = 0
cU:
	if bU != 0 {
		dC = J
		dD = bU
		aD = ff
		aE = d
		goto p
	}
	fi = bU
	fj = ff
	fk = d
	goto ao
cT:
	dA = 3
	fg = 8
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(fg)%32)))+uint32(_consts[78]))))
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(dA)%32))&31|iI<<5)+uint32(_consts[79]))))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(J&7|iJ<<(uint(dA)%32))+uint32(_consts[80]))))
	bU = base.B2i32(uint32(int32(uint32(fh&240)>>4)) <= uint32(iH)) & int32(uint32(fh&fg)>>(uint(dA)%32))
	goto cU
ap:
	fl = *(*int32)(unsafe.Add(a, uint32(c+12)))
	fm = fl + 1
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	iL = base.B2i32(dB == 45)
	if dB == 45 {
		goto cV
	}
	fn = d
cW:
	if dB == 45 {
		goto cX
	}
	fo = 0
cY:
	fp = iL
	fq = fm
	fr = fo
	fs = fn
	goto aq
cV:
	fn = fm
	goto cW
cX:
	fo = 2
	goto cY
ar:
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(c+61))))
	iO = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ft = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aV = ft
	K = iO - ft
	bZ = base.B2i32(iN != 1)
	goto as
at:
	if bZ != 0 {
		ar = aV
		dF = bZ
		goto ay
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(c+40)))
	aW = iQ
	goto au
av:
	m.StepsLeft = b - 1
	iS = Fn11585(m, aW, aV, K)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		g = c
		h = ao
		i = ap
		j = aV
		k = K
		l = aW
		n = d
		o = aD
		p = W
		q = aE
		r = X
		s = P
		t = Q
		u = R
		v = 4
		goto a
	}
	dE = iS
	goto aw
az:
	iW = m.G1
	if iW == 2 {
		goto cZ
	}
	fu = 0
c0:
	i3 = m.G1
	fv = 0
	if base.B2i32(i3 == fv)&base.B2i32(fv <= K) != 0 {
		goto c1
	}
	jd = m.G1
	fB = 0
	if base.B2i32(jd == fB)|base.B2i32(fu == fB) != 0 {
		goto c2
	}
c3:
	jf = m.G1
	if jf == 0 {
		goto c4
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	jl = m.G1
	if jl == 1 {
		g = c
		h = ao
		i = ap
		j = ar
		k = K
		l = dF
		n = d
		o = aD
		p = W
		q = aE
		r = X
		s = P
		t = Q
		u = R
		v = 5
		goto a
	}
	fC = aX
	goto aA
c5:
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = 0
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 4
	aX = 0
	goto b
cZ:
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ - 4
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	fu = i2
	goto c0
c1:
	fw = 0
	if K == fw {
		dG = fw
		goto A
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(i4)+uint32(_consts[81]))))
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(i5)+uint32(_consts[82]))))
	if fx == 0 {
		goto c6
	}
	if K == 1 {
		goto k
	}
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(ar+1))))
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(i6)+uint32(_consts[81]))))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(i7+fx<<4)+uint32(_consts[82]))))
	if fy == 0 {
		goto c7
	}
	if K == 2 {
		goto k
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(ar+2))))
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(i8)+uint32(_consts[81]))))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(i9+fy<<4)+uint32(_consts[82]))))
	if fz == 0 {
		goto c8
	}
	if K == 3 {
		goto k
	}
	fA = 4
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(ar+3))))
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(ja)+uint32(_consts[81]))))
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(jb+fz<<(uint(fA)%32))+uint32(_consts[82]))))
	if jc == 0 {
		dG = fA
		goto A
	}
k:
	dG = 0
A:
	aX = dG
	goto b
c6:
	aX = 1
	goto b
c7:
	aX = 2
	goto b
c8:
	aX = 3
	goto b
c2:
	m.StepsLeft = b - 1
	Fn12479(m, 25341692, 25298587, 365, 25245916)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		goto c5
	}
	goto c3
c4:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	dH = c + 12
	jn = *(*int32)(unsafe.Add(a, uint32(dH)))
	fE = 1
	if uint32(b0) <= uint32(fE) {
		goto c9
	}
	fF = b0
da:
	dI = jn + fF
	*(*int32)(unsafe.Add(a, uint32(dH))) = dI
	fG = c + 16
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	dJ = dI
	b1 = base.B2i32(uint32(fH) <= uint32(dI))
	dK = dH
	dL = fH
	dM = fG
	goto aC
c9:
	fF = fE
	goto da
aD:
	if b1 != 0 {
		ew = ao
		cP = ap
		cQ = dJ
		ex = b1
		ey = dK
		ez = aD
		eA = dL
		eB = aE
		cR = dM
		eC = P
		eD = Q
		eE = R
		goto r
	}
	fI = c + 40
	fJ = c + 61
	goto aE
aG:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	b2 = fM
	y = base.B2i32(fM == x)
	goto aH
aI:
	if base.B2i32(y == 0)&base.B2i32(b2 != 41) != 0 {
		b7 = b2
		T = dN
		goto aT
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(c+61))))
	aY = ac - e
	b3 = base.B2i32(jr != 1)
	goto aJ
aK:
	if b3 != 0 {
		ad = aY
		dP = b3
		goto aP
	}
	jt = *(*int32)(unsafe.Add(a, uint32(c+40)))
	aZ = jt
	goto aL
aM:
	m.StepsLeft = b - 1
	jv = Fn11585(m, aZ, e, aY)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		g = c
		h = x
		i = G
		j = e
		k = aY
		l = aZ
		n = d
		o = H
		p = ac
		q = E
		r = C
		s = z
		t = y
		u = S
		v = 6
		goto a
	}
	dO = jv
	goto aN
aQ:
	jz = m.G1
	if jz == 2 {
		goto db
	}
	fN = 0
dc:
	jG = m.G1
	fO = 0
	if base.B2i32(jG == fO)&base.B2i32(fO <= ad) != 0 {
		goto dd
	}
	jQ = m.G1
	fU = 0
	if base.B2i32(jQ == fU)|base.B2i32(fN == fU) != 0 {
		goto de
	}
df:
	jS = m.G1
	if jS == 0 {
		goto dg
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	jY = m.G1
	if jY == 1 {
		g = c
		h = x
		i = G
		j = e
		k = ad
		l = dP
		n = d
		o = H
		p = ac
		q = E
		r = C
		s = z
		t = y
		u = S
		v = 7
		goto a
	}
	fV = a0
	goto aR
dh:
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = 0
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX + 4
	a0 = 0
	goto c
db:
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC - 4
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	fN = jF
	goto dc
dd:
	fP = 0
	if ad == fP {
		dQ = fP
		goto B
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(jH)+uint32(_consts[81]))))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(jI)+uint32(_consts[82]))))
	if fQ == 0 {
		goto di
	}
	if ad == 1 {
		goto l
	}
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(jJ)+uint32(_consts[81]))))
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(jK+fQ<<4)+uint32(_consts[82]))))
	if fR == 0 {
		goto dj
	}
	if ad == 2 {
		goto l
	}
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(jL)+uint32(_consts[81]))))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(jM+fR<<4)+uint32(_consts[82]))))
	if fS == 0 {
		goto dk
	}
	if ad == 3 {
		goto l
	}
	fT = 4
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(jN)+uint32(_consts[81]))))
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(jO+fS<<(uint(fT)%32))+uint32(_consts[82]))))
	if jP == 0 {
		dQ = fT
		goto B
	}
l:
	dQ = 0
B:
	a0 = dQ
	goto c
di:
	a0 = 1
	goto c
dj:
	a0 = 2
	goto c
dk:
	a0 = 3
	goto c
de:
	m.StepsLeft = b - 1
	Fn12479(m, 25341692, 25298587, 365, 25245916)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == 1 {
		goto dh
	}
	goto df
dg:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	fX = c + 12
	b5 = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = 1
	if uint32(b4) <= uint32(fY) {
		goto dl
	}
	fZ = b4
dm:
	b6 = b5 + fZ
	*(*int32)(unsafe.Add(a, uint32(fX))) = b6
	dR = 27887212
	dS = base.B2i32(H == 2)
	if H == 2 {
		gm = G
		gn = e
		ci = b6
		d2 = dS
		d3 = H
		gp = b5
		a4 = E
		aG = dR
		goto bi
	}
	j0 = base.B2i32(y == 0)
	if y == 0 {
		ew = j0
		cP = G
		cQ = e
		ex = b6
		ey = dS
		ez = H
		eA = b5
		eB = E
		cR = C
		eC = z
		eD = y
		eE = dR
		goto r
	}
	f0 = 0
	if H != 0 {
		gN = f0
		ag = G
		I = e
		be = b6
		bf = dS
		bg = H
		bh = b5
		aK = E
		bi = C
		bj = z
		bk = y
		bl = dR
		goto bF
	}
	bv = f0
	bw = G
	eF = e
	eG = B
	goto s
dl:
	fZ = fY
	goto dm
aU:
	j2 = base.B2i32(H == 0)
	if H == 0 {
		cy = x
		cz = G
		aM = e
		g3 = b7
		cA = T
		g4 = j2
		bo = ac
		cB = E
		cC = C
		bp = z
		cD = y
		bq = S
		goto bS
	}
	f1 = 1
	if !(uint32((b7-48)&255) < 10) {
		j3 = int32(*(*int8)(unsafe.Add(a, uint32(e))))
		b8 = base.B2i32(0 <= j3)
		as = f1
		goto aV
	}
	cG = x
	cH = G
	eu = e
	cI = 1
	aN = T
	cJ = f1
	ev = ac
	cK = E
	bt = C
	cL = z
	cM = y
	cN = S
	goto q
aW:
	if b8 != 0 {
		cd = e
		ce = b8
		aF = ac
		goto i
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(C)))
	j6 = *(*int32)(unsafe.Add(a, uint32(z)))
	b9 = j6
	ca = j5 - e
	goto aX
aY:
	m.StepsLeft = b - 1
	j8 = Fn11585(m, b9, e, ca)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		g = c
		h = x
		i = G
		j = e
		k = b9
		l = T
		n = d
		o = as
		p = ca
		q = E
		r = C
		s = z
		t = y
		u = S
		v = 8
		goto a
	}
	U = j8
	goto aZ
a0:
	kb = base.B2i32(U == 0)
	if U == 0 {
		cd = e
		ce = U
		aF = kb
		goto i
	}
	kc = *(*int32)(unsafe.Add(a, uint32(z)))
	cb = kc
	goto a1
a2:
	m.StepsLeft = b - 1
	ke = Fn11584(m, cb, e, U)
	a = m.M
	b = m.StepsLeft
	kf = m.G1
	if kf == 1 {
		g = c
		h = x
		i = G
		j = e
		k = U
		l = T
		n = d
		o = as
		p = cb
		q = E
		r = C
		s = z
		t = y
		u = S
		v = 9
		goto a
	}
	V = ke
	goto a3
a4:
	kh = base.B2i32(V < 0)
	if V < 0 {
		cd = V
		ce = U
		aF = kh
		goto i
	}
	ki = *(*int32)(unsafe.Add(a, uint32(c)))
	dT = *(*int32)(unsafe.Add(a, uint32(ki+472)))
	if uint32(V) <= 130047 {
		goto dn
	}
	cc = 0
do:
	if cc != 0 {
		cG = x
		cH = G
		eu = cc
		cI = U
		aN = T
		cJ = as
		ev = dT
		cK = E
		bt = C
		cL = z
		cM = y
		cN = S
		goto q
	}
	f4 = cc
	f5 = dT
	goto a5
dn:
	dU = 3
	f2 = 8
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(f2)%32)))+uint32(_consts[78]))))
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(dU)%32))&31|kj<<5)+uint32(_consts[79]))))
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(V&7|kk<<(uint(dU)%32))+uint32(_consts[80]))))
	cc = base.B2i32(uint32(int32(uint32(f3&240)>>4)) <= uint32(dT)) & int32(uint32(f3&f2)>>(uint(dU)%32))
	goto do
a6:
	dV = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dW = int32(*(*int8)(unsafe.Add(a, uint32(dV))))
	if 0 <= dW {
		goto dp
	}
dq:
	f6 = 27887212
dr:
	kn = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(c+61))))
	cf = base.B2i32(ko != 1)
	a1 = dV
	L = kn - dV
	cg = f6
	goto a7
dp:
	km = int32(*(*uint8)(unsafe.Add(a, uint32(dW)+uint32(_consts[83]))))
	if int32(uint32(km&2)>>1)|base.B2i32(dW == 95) == 0 {
		f6 = 27887224
		goto dr
	}
	goto dq
a8:
	if cf != 0 {
		dY = cf
		at = a1
		goto bd
	}
	kq = *(*int32)(unsafe.Add(a, uint32(c+40)))
	a2 = kq
	goto a9
ba:
	m.StepsLeft = b - 1
	ks = Fn11585(m, a2, a1, L)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == 1 {
		g = c
		h = x
		i = a2
		j = a1
		k = L
		l = T
		n = d
		o = as
		p = aF
		q = E
		r = C
		s = z
		t = y
		u = cg
		v = 10
		goto a
	}
	dX = ks
	goto bb
be:
	kw = m.G1
	if kw == 2 {
		goto ds
	}
	f7 = 0
dt:
	kD = m.G1
	f8 = 0
	if base.B2i32(kD == f8)&base.B2i32(f8 <= L) != 0 {
		goto du
	}
	kN = m.G1
	ge = 0
	if base.B2i32(kN == ge)|base.B2i32(f7 == ge) != 0 {
		goto dv
	}
dw:
	kP = m.G1
	if kP == 0 {
		goto dx
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	kV = m.G1
	if kV == 1 {
		g = c
		h = x
		i = dY
		j = at
		k = L
		l = T
		n = d
		o = as
		p = aF
		q = E
		r = C
		s = z
		t = y
		u = cg
		v = 11
		goto a
	}
	gf = a3
	goto bf
dy:
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = 0
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU + 4
	a3 = 0
	goto d
ds:
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz - 4
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	f7 = kC
	goto dt
du:
	f9 = 0
	if L == f9 {
		dZ = f9
		goto C
	}
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(kE)+uint32(_consts[81]))))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(kF)+uint32(_consts[82]))))
	if ga == 0 {
		goto dz
	}
	if L == 1 {
		goto m
	}
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(at+1))))
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(kG)+uint32(_consts[81]))))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(kH+ga<<4)+uint32(_consts[82]))))
	if gb == 0 {
		goto dA
	}
	if L == 2 {
		goto m
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(at+2))))
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(kI)+uint32(_consts[81]))))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(kJ+gb<<4)+uint32(_consts[82]))))
	if gc == 0 {
		goto dB
	}
	if L == 3 {
		goto m
	}
	gd = 4
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(at+3))))
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(kK)+uint32(_consts[81]))))
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(kL+gc<<(uint(gd)%32))+uint32(_consts[82]))))
	if kM == 0 {
		dZ = gd
		goto C
	}
m:
	dZ = 0
C:
	a3 = dZ
	goto d
dz:
	a3 = 1
	goto d
dA:
	a3 = 2
	goto d
dB:
	a3 = 3
	goto d
dv:
	m.StepsLeft = b - 1
	Fn12479(m, 25341692, 25298587, 365, 25245916)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == 1 {
		goto dy
	}
	goto dw
dx:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	d0 = c + 12
	gh = 1
	if uint32(ch) <= uint32(gh) {
		goto dC
	}
	d1 = ch
dD:
	kX = *(*int32)(unsafe.Add(a, uint32(d0)))
	gi = d1 + kX
	*(*int32)(unsafe.Add(a, uint32(d0))) = gi
	gj = d0
	gk = gi
	gl = d1
	goto bh
dC:
	d1 = gh
	goto dD
bj:
	gq = c + 16
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	cj = base.B2i32(uint32(gr) <= uint32(ci))
	d4 = gr
	aH = gq
	goto bk
bl:
	if cj != 0 {
		co = x
		cp = cj
		bd = d4
		ea = ci
		eb = d2
		ec = d3
		ed = C
		ee = z
		ef = y
		goto bC
	}
	aI = c + 12
	a5 = c + 40
	a6 = c + 61
	goto bm
bo:
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	ck = base.B2i32(k2 != 1)
	a7 = d5 - ae
	N = ae
	a8 = k1
	goto bp
bq:
	if ck != 0 {
		d7 = ck
		af = a7
		goto bv
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a9 = k4
	goto br
bs:
	m.StepsLeft = b - 1
	k6 = Fn11585(m, a9, ae, a7)
	a = m.M
	b = m.StepsLeft
	k7 = m.G1
	if k7 == 1 {
		g = c
		h = x
		i = a9
		j = a7
		k = ae
		l = aI
		n = d
		o = N
		p = aH
		q = a4
		r = a8
		s = a5
		t = a6
		u = aG
		v = 12
		goto a
	}
	d6 = k6
	goto bt
bw:
	la = m.G1
	if la == 2 {
		goto dE
	}
	gv = 0
dF:
	lh = m.G1
	gw = 0
	if base.B2i32(lh == gw)&base.B2i32(gw <= af) != 0 {
		goto dG
	}
	lr = m.G1
	gC = 0
	if base.B2i32(lr == gC)|base.B2i32(gv == gC) != 0 {
		goto dH
	}
dI:
	lt = m.G1
	if lt == 0 {
		goto dJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	lz = m.G1
	if lz == 1 {
		g = c
		h = x
		i = d7
		j = af
		k = ae
		l = aI
		n = d
		o = N
		p = aH
		q = a4
		r = a8
		s = a5
		t = a6
		u = aG
		v = 13
		goto a
	}
	gD = ba
	goto bx
dK:
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = 0
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly + 4
	ba = 0
	goto e
dE:
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld - 4
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	gv = lg
	goto dF
dG:
	gx = 0
	if af == gx {
		d8 = gx
		goto D
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(li)+uint32(_consts[81]))))
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(lj)+uint32(_consts[82]))))
	if gy == 0 {
		goto dL
	}
	if af == 1 {
		goto n
	}
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(N+1))))
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(lk)+uint32(_consts[81]))))
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(ll+gy<<4)+uint32(_consts[82]))))
	if gz == 0 {
		goto dM
	}
	if af == 2 {
		goto n
	}
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(N+2))))
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(lm)+uint32(_consts[81]))))
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(ln+gz<<4)+uint32(_consts[82]))))
	if gA == 0 {
		goto dN
	}
	if af == 3 {
		goto n
	}
	gB = 4
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(N+3))))
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(lo)+uint32(_consts[81]))))
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(lp+gA<<(uint(gB)%32))+uint32(_consts[82]))))
	if lq == 0 {
		d8 = gB
		goto D
	}
n:
	d8 = 0
D:
	ba = d8
	goto e
dL:
	ba = 1
	goto e
dM:
	ba = 2
	goto e
dN:
	ba = 3
	goto e
dH:
	m.StepsLeft = b - 1
	Fn12479(m, 25341692, 25298587, 365, 25245916)
	a = m.M
	b = m.StepsLeft
	ls = m.G1
	if ls == 1 {
		goto dK
	}
	goto dI
dJ:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	lB = *(*int32)(unsafe.Add(a, uint32(aI)))
	gF = 1
	if uint32(cl) <= uint32(gF) {
		goto dO
	}
	gG = cl
dP:
	bb = lB + gG
	*(*int32)(unsafe.Add(a, uint32(aI))) = bb
	cm = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = a8 & 255
	lC = base.B2i32(aJ == x)
	if aJ == x {
		d9 = lC
		goto E
	}
	lD = base.B2i32(aJ == 41)
	if aJ == 41 {
		d9 = lD
		goto E
	}
	gH = base.B2i32(uint32(bb) < uint32(cm))
	if uint32(bb) < uint32(cm) {
		gs = gH
		d5 = cm
		ae = bb
		gt = N
		gu = aJ
		goto bn
	}
	d9 = gH
E:
	gI = d9
	bc = cm
	cn = bb
	gJ = aJ
	goto bz
dO:
	gG = gF
	goto dP
bA:
	lF = base.B2i32(uint32(cn) < uint32(bc))
	if uint32(cn) < uint32(bc) {
		goto dQ
	}
	gK = bc
dR:
	gL = lF
	gM = gK
	goto bB
dQ:
	gK = N
	goto dR
bD:
	m.StepsLeft = b - 1
	Fn12116(m, c, d, bd, aG)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		g = c
		h = co
		i = cp
		j = bd
		k = ea
		l = eb
		n = d
		o = ec
		p = aH
		q = a4
		r = ed
		s = ee
		t = ef
		u = aG
		v = 14
		goto a
	}
	goto bE
bG:
	cq = gN
	goto bH
bI:
	m.StepsLeft = b - 1
	lL = Fn12145(m, c, aK, I, cq)
	a = m.M
	b = m.StepsLeft
	lM = m.G1
	if lM == 1 {
		g = c
		h = cq
		i = ag
		j = I
		k = be
		l = bf
		n = d
		o = bg
		p = bh
		q = aK
		r = bi
		s = bj
		t = bk
		u = bl
		v = 15
		goto a
	}
	bm = lL
	goto bJ
bK:
	gO = lN
	goto bL
bM:
	lO = m.G1
	if base.B2i32(lO == 0)|base.B2i32(f == 16) != 0 {
		goto dS
	}
dT:
	mA = m.G1
	if mA == 0 {
		cT = bm
		cU = ag
		cV = I
		goto j
	}
	goto bN
dS:
	bn = 0
	lP = m.G1
	if lP == 2 {
		goto dU
	}
	au = c
	eg = d
	eh = I
	cr = 25219541
	cs = 14
	gP = bn
	gQ = bn
	gR = bn
dV:
	l5 = m.G1
	if l5 == 2 {
		goto dW
	}
	ei = bn
dX:
	mc = m.G1
	if mc == 0 {
		goto dY
	}
	aL = eg
	ct = eh
	ej = gP
	gV = bn
	ai = gQ
	ek = gR
dZ:
	mg = m.G1
	if mg == 0 {
		goto d0
	}
	cu = au
	cv = ct
	cw = cr
d1:
	mh = m.G1
	gX = 0
	if base.B2i32(mh == gX)|base.B2i32(ei == gX) != 0 {
		goto d2
	}
d3:
	mj = m.G1
	if mj == 0 {
		goto F
	}
	el = cu
	em = cv
	en = cw
d4:
	mk = m.G1
	if mk == 0 {
		goto d5
	}
	eo = el
	ep = em
d6:
	mn = m.G1
	if base.B2i32(mn == 0)|base.B2i32(ei == 1) != 0 {
		goto d7
	}
F:
	mp = m.G1
	if mp == 0 {
		goto d8
	}
G:
	mz = m.G1
	if mz == 1 {
		g = c
		h = bm
		i = ag
		j = I
		k = be
		l = bf
		n = d
		o = bg
		p = bh
		q = aK
		r = bi
		s = bj
		t = bk
		u = bl
		v = 16
		goto a
	}
	goto dT
dU:
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS - 32
	lT = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(lT)))
	lU = *(*int32)(unsafe.Add(a, uint32(ah)))
	lV = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	lW = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	lX = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	lY = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	lZ = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	l3 = *(*int32)(unsafe.Add(a, uint32(ah)+24))
	l4 = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	au = lU
	eg = lV
	eh = lW
	cr = lX
	cs = lY
	gP = l4
	gQ = lZ
	gR = l3
	goto dV
H:
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = g2
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu + 4
	mv = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = gZ
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = g0
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = g1
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = cs
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(aj)+24)) = ek
	*(*int32)(unsafe.Add(a, uint32(aj)+28)) = ej
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my + 32
	goto G
dW:
	l6 = m.G2
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = l8 - 4
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	ei = mb
	goto dX
dY:
	md = m.G0
	gS = md - 16
	m.G0 = gS
	m.StepsLeft = b - 1
	me = Fn12114(m, au, eg, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	mf = Fn12114(m, au, eh, 0)
	a = m.M
	b = m.StepsLeft
	gT = au + 62
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(gT))))
	aL = me
	ct = mf
	ej = gU
	gV = base.B2i32(gU != 8)
	ai = gS
	ek = gT
	goto dZ
d0:
	if gV != 0 {
		el = au
		em = ct
		en = cr
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = cs
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = cr
	gW = *(*int32)(unsafe.Add(a, uint32(au)))
	nz = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(ai))) = nz
	cu = gW + 276
	cv = ct - aL
	cw = gW + 4
	goto d1
d2:
	m.StepsLeft = b - 1
	Fn11575(m, cw, cu, aL, cv, 253, ai)
	a = m.M
	b = m.StepsLeft
	mi = m.G1
	if mi == 1 {
		gZ = cu
		g0 = cv
		g1 = cw
		g2 = 0
		goto H
	}
	goto d3
d5:
	ml = ej + 1
	*(*uint8)(unsafe.Add(a, uint32(ek))) = uint8(ml)
	mm = *(*int32)(unsafe.Add(a, uint32(el+4)))
	eo = mm
	ep = em - aL
	goto d6
d7:
	m.StepsLeft = b - 1
	Fn12115(m, eo, aL, ep, en, cs)
	a = m.M
	b = m.StepsLeft
	gY = 1
	mo = m.G1
	if mo == gY {
		gZ = eo
		g0 = ep
		g1 = en
		g2 = gY
		goto H
	}
	goto F
d8:
	m.G0 = ai + 16
	goto G
bO:
	eq = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if eq != 0 {
		bv = eq
		bw = ag
		eF = I
		eG = B
		goto s
	}
	cx = eq
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn12116(m, c, d, I, 27887212)
	a = m.M
	b = m.StepsLeft
	mD = m.G1
	if mD == 1 {
		g = c
		h = cx
		i = ag
		j = I
		k = be
		l = bf
		n = d
		o = bg
		p = bh
		q = aK
		r = bi
		s = bj
		t = bk
		u = bl
		v = 17
		goto a
	}
	goto bR
bT:
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	O = bo - aM
	cE = base.B2i32(mG != 1)
	goto bU
bV:
	if cE != 0 {
		av = aM
		es = cE
		goto b0
	}
	mI = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = mI
	goto bW
bX:
	m.StepsLeft = b - 1
	mK = Fn11585(m, br, aM, O)
	a = m.M
	b = m.StepsLeft
	mL = m.G1
	if mL == 1 {
		g = c
		h = cy
		i = cz
		j = aM
		k = O
		l = cA
		n = d
		o = br
		p = bo
		q = cB
		r = cC
		s = bp
		t = cD
		u = bq
		v = 18
		goto a
	}
	er = mK
	goto bY
b1:
	mO = m.G1
	if mO == 2 {
		goto d9
	}
	g5 = 0
ea:
	mV = m.G1
	g6 = 0
	if base.B2i32(mV == g6)&base.B2i32(g6 <= O) != 0 {
		goto eb
	}
	m5 = m.G1
	hc = 0
	if base.B2i32(m5 == hc)|base.B2i32(g5 == hc) != 0 {
		goto ec
	}
ed:
	m7 = m.G1
	if m7 == 0 {
		goto ee
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	nd = m.G1
	if nd == 1 {
		g = c
		h = cy
		i = cz
		j = av
		k = O
		l = cA
		n = d
		o = es
		p = bo
		q = cB
		r = cC
		s = bp
		t = cD
		u = bq
		v = 19
		goto a
	}
	hd = bs
	goto b2
ef:
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = 0
	na = m.G2
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(na))) = nc + 4
	bs = 0
	goto f
d9:
	mP = m.G2
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR - 4
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	g5 = mU
	goto ea
eb:
	g7 = 0
	if O == g7 {
		et = g7
		goto I
	}
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(mW)+uint32(_consts[81]))))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(mX)+uint32(_consts[82]))))
	if g8 == 0 {
		goto eg
	}
	if O == 1 {
		goto o
	}
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(av+1))))
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(mY)+uint32(_consts[81]))))
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(mZ+g8<<4)+uint32(_consts[82]))))
	if g9 == 0 {
		goto eh
	}
	if O == 2 {
		goto o
	}
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(av+2))))
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(m0)+uint32(_consts[81]))))
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(m1+g9<<4)+uint32(_consts[82]))))
	if ha == 0 {
		goto ei
	}
	if O == 3 {
		goto o
	}
	hb = 4
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(av+3))))
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(m2)+uint32(_consts[81]))))
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(m3+ha<<(uint(hb)%32))+uint32(_consts[82]))))
	if m4 == 0 {
		et = hb
		goto I
	}
o:
	et = 0
I:
	bs = et
	goto f
eg:
	bs = 1
	goto f
eh:
	bs = 2
	goto f
ei:
	bs = 3
	goto f
ec:
	m.StepsLeft = b - 1
	Fn12479(m, 25341692, 25298587, 365, 25245916)
	a = m.M
	b = m.StepsLeft
	m6 = m.G1
	if m6 == 1 {
		goto ef
	}
	goto ed
ee:
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	hf = 1
	if uint32(cF) <= uint32(hf) {
		goto ej
	}
	hg = cF
ek:
	hh = hg
	hi = 0
	goto b4
ej:
	hg = hf
	goto ek
b5:
	ng = *(*int32)(unsafe.Add(a, uint32(aN)))
	bu = ng + cI
	*(*int32)(unsafe.Add(a, uint32(aN))) = bu
	cO = *(*int32)(unsafe.Add(a, uint32(bt)))
	hj = base.B2i32(uint32(bu) < uint32(cO))
	if uint32(bu) < uint32(cO) {
		x = cG
		G = cH
		e = bu
		fK = hj
		dN = aN
		H = cJ
		ac = cO
		E = cK
		C = bt
		z = cL
		fL = cM
		S = cN
		goto aF
	}
	hk = bu
	hl = hj
	hm = cO
	goto b6
b7:
	ni = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = ni
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn12116(m, c, d, cS, 27887212)
	a = m.M
	b = m.StepsLeft
	nk = m.G1
	if nk == 1 {
		g = c
		h = cS
		i = cP
		j = cQ
		k = ex
		l = ey
		n = d
		o = ez
		p = eA
		q = eB
		r = cR
		s = eC
		t = eD
		u = eE
		v = 20
		goto a
	}
	goto ca
cb:
	cW = 0
	cX = B
	goto g
cc:
	*(*int32)(unsafe.Add(a, uint32(bw))) = d
	*(*int32)(unsafe.Add(a, uint32(bw+4))) = eF
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if nn == 45 {
		goto el
	}
	hn = bv
em:
	*(*int32)(unsafe.Add(a, uint32(bw+8))) = hn
	ho = 1
	goto cd
el:
	hn = 0 - bv
	goto em
ce:
	m.G0 = cX + 16
	m.StepsLeft = b
	return cW
}
func Fn12560(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = c - 1 | c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d&8 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = d | 32
		return -1
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b + e
	return 0
}
