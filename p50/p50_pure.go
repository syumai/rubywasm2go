package p50

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p40"
	"unsafe"
)

func Fn1451(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, at, au, av, aw, ax, g, ay, az, aA, aB, aC, b, e, J, K int32
	var z, aD, aE, aF, aG, aH, aI, aJ, h, aK, L, aL, A, l, d, aM int32
	var N, aN, n, o, aO, O, aP, P, Q, B, aQ, aR, aS, R, i, aT int32
	var S, T, U, aU, aV, aW, p, q, aX, V, r, s, aY, W, aZ, C int32
	var a0, a1, X, a2, Y, Z, a3, D, aa, a4, ab, t, E, a5, ac, a6 int32
	var ad, a7, a8, ae, a9, af, ag, ah, ai, F, ba, bb, aj, ak, al, am int32
	var bc, an, f, ao, bd, ap, be, bf, aq, u, G, ar, as, bg, v, H int32
	var bh, bi, bj, I, bk, w, x, y, bl, bm, bn, bo, bp, bq, j, br int32
	var bs, bt int32
	k = 0
	at = m.G1
	if at == 2 {
		goto d
	}
	b = l0
	e = l1
	J = k
	K = k
	z = k
e:
	aD = m.G1
	if aD == 2 {
		goto f
	}
	h = k
g:
	aK = m.G1
	if aK == 0 {
		goto h
	}
	l = J
	d = K
i:
	aM = m.G1
	if aM == 0 {
		goto j
	}
	n = l
	o = z
k:
	aO = m.G1
	if o != 0 {
		goto l
	}
	O = 1
m:
	if O != 0 {
		goto n
	}
	i = n
o:
	aT = m.G1
	if aT == 0 {
		goto p
	}
	T = i
	U = o
q:
	aU = m.G1
	if aU == 0 {
		goto r
	}
	p = T
	q = U
s:
	aX = m.G1
	if aX == 0 {
		goto t
	}
	r = p
	s = q
u:
	aY = m.G1
	if r != 0 {
		goto v
	}
	W = 1
w:
	if W != 0 {
		goto x
	}
y:
	a1 = m.G1
	if a1 == 0 {
		goto z
	}
	D = r
	aa = s
A:
	a4 = m.G1
	if a4 == 0 {
		goto B
	}
	t = D
	E = aa
C:
	a5 = m.G1
	if t != 0 {
		goto D
	}
	ac = 1
E:
	if ac != 0 {
		goto F
	}
G:
	a8 = m.G1
	if a8 == 0 {
		goto H
	}
	ah = t
I:
	ai = ah
	F = E
J:
	ba = m.G1
	if ba == 0 {
		goto K
	}
	ak = ai
L:
	al = ak
	am = F
M:
	bc = m.G1
	if bc != 0 {
		goto N
	}
	an = 0
O:
	f = an
	ao = am
P:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bd = m.G1
	if bd == 0 {
		goto Q
	}
	H = ao
R:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(h == 3) != 0 {
		goto S
	}
T:
	bj = m.G1
	if bj == 0 {
		goto U
	}
b:
	m.StepsLeft = c
	return
d:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 20
	ax = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	az = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b = ay
	e = az
	J = aA
	K = aC
	z = aB
	goto e
a:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = y
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = d
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 20
	m.StepsLeft = c
	return
f:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	h = aJ
	goto g
h:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if L&8192 != 0 {
		goto V
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = aL
W:
	l = base.B2i32(15 < uint32(A))
	d = A
	goto i
V:
	A = int32(uint32(L)>>15) & 127
	goto W
j:
	if l != 0 {
		T = l
		U = z
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = N
	o = base.B2i32(N != aN)
	goto k
l:
	O = aO
	goto m
n:
	aP = m.G1
	P = 0
	if base.B2i32(aP == P)|base.B2i32(h == P) != 0 {
		goto X
	}
Y:
	aR = m.G1
	if aR != 0 {
		goto Z
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = aS
aa:
	i = R
	goto o
X:
	Q = 0
	B = 1
	m.StepsLeft = c - 1
	Fn1421(m, b, Q, B, B)
	a = m.M
	c = m.StepsLeft
	aQ = m.G1
	if aQ == B {
		w = n
		x = o
		y = Q
		goto a
	}
	goto Y
Z:
	R = n
	goto aa
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 1
	S = d | 144
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(S)
	if d != 0 {
		al = i
		am = S
		goto M
	}
	goto b
r:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = aV - aW
	q = base.B2i32(65535 < uint32(d))
	goto s
t:
	if q != 0 {
		D = p
		aa = q
		goto A
	}
	V = 2
	r = base.B2i32(uint32(V) < uint32(p))
	s = V
	goto u
v:
	W = aY
	goto w
x:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(h == 1) != 0 {
		goto ab
	}
ac:
	goto y
ab:
	C = 1
	m.StepsLeft = c - 1
	Fn1421(m, b, 0, 3, C)
	a = m.M
	c = m.StepsLeft
	a0 = m.G1
	if a0 == C {
		w = r
		x = s
		y = C
		goto a
	}
	goto ac
z:
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 1
	a2 = 220
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(a2)
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Z = 8
	a3 = (d<<(uint(Z)%32) | int32(uint32(d)>>(uint(Z)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(a3)
	ai = Y
	F = s
	goto J
B:
	ab = 4
	t = base.B2i32(uint32(ab) < uint32(D))
	E = ab
	goto C
D:
	ac = a5
	goto E
F:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(h == 2) != 0 {
		goto ad
	}
ae:
	goto G
ad:
	ad = 1
	m.StepsLeft = c - 1
	Fn1421(m, b, 0, 5, ad)
	a = m.M
	c = m.StepsLeft
	a7 = m.G1
	if a7 == ad {
		w = t
		x = E
		y = 2
		goto a
	}
	goto ae
H:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae + 1
	a9 = 221
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(a9)
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ag = 16711935
	*(*int32)(unsafe.Add(a, uint32(af))) = base.I32_rotr(d, int32(24))&ag | base.I32_rotr(d&ag, int32(8))
	ah = af
	goto I
K:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aj = F + bb
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	ak = aj
	goto L
N:
	an = al
	goto O
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if ap&8192 != 0 {
		goto af
	}
	be = *(*int32)(unsafe.Add(a, uint32(e+20)))
	bf = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aq = be
	u = bf
ag:
	G = 2
	if u == 0 {
		v = G
		goto c
	}
	if f < 0 {
		goto ah
	}
	if u <= f {
		v = G
		goto c
	}
	as = f
ai:
	bg = *(*int32)(unsafe.Add(a, uint32(aq+as<<2)))
	v = bg
c:
	H = v
	goto R
af:
	aq = e + 12
	u = int32(uint32(ap)>>15) & 127
	goto ag
ah:
	ar = u + f
	if 0 <= ar {
		as = ar
		goto ai
	}
	v = G
	goto c
S:
	m.StepsLeft = c - 1
	Fn1452(m, b, H)
	a = m.M
	c = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		w = f
		x = H
		y = 3
		goto a
	}
	goto T
U:
	I = f + 1
	bk = base.B2i32(d != I)
	if d != I {
		f = I
		ao = bk
		goto P
	}
	goto b
	goto b
}
func Fn1452(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var af, hY, hZ, h0, h1, h2, G, h3, h4, h5, h6, h7, h8, d, t, dQ int32
	var dR, dS, v, h9, ia, ib, ic, id, ie, ig, e, ih, ii, dT, dU, dV int32
	var u, dW, C, ij, ik, ag, dX, y, dY, dZ, il, aI, aJ, cv, im, d0 int32
	var in, d1, d2, cw, io, ip, iq, d3, aK, ir, is, cx, cy, aL, it, d4 int32
	var iu, aM, aN, iv, d5, iw, aO, ix, iy, iz, d6, aP, iA, iB, cz, cA int32
	var aQ, iC, d7, iD, aR, aS, iE, d8, iF, cB, iG, iH, iI, d9, aT, iJ int32
	var iK, cC, ea, aU, iL, eb, r, aV, iM, aW, iN, iO, ec, aX, cD, iP int32
	var ed, iQ, ee, iR, iS, ef, iT, iU, eg, iV, eh, ei, iW, iX, ej, cE int32
	var ah, ai, iY, aY, iZ, ek, i0, el, i1, i2, em, i3, i4, en, eo, ep int32
	var i5, i6, aZ, i7, eq, i8, a0, er, i9, es, ja, jb, jc, et, a1, jd int32
	var eu, je, ev, ew, cF, R, jf, a2, jg, ex, jh, a3, a4, ji, ey, jj int32
	var cG, jk, jl, jm, ez, a5, jn, eA, cH, jo, a6, jp, jq, eB, a7, a8 int32
	var jr, eC, js, eD, jt, ju, jv, eE, a9, jw, eF, jx, eG, eH, cI, jy int32
	var ba, jz, jA, eI, bb, cJ, jB, eJ, jC, eK, jD, jE, eL, jF, jG, eM int32
	var jH, jI, eN, eO, jJ, jK, eP, bc, cK, jL, eQ, jM, eR, jN, jO, eS int32
	var jP, jQ, eT, jR, z, eU, aj, ak, jS, jT, al, jU, eV, jV, jW, jX int32
	var cL, jY, jZ, j0, bd, be, j1, eW, j2, j3, eX, j4, bf, cM, j5, am int32
	var j6, cN, j7, j8, eY, bg, j9, cO, eZ, ka, kb, cP, e0, kc, kd, cQ int32
	var e1, ke, kf, e2, bh, kg, cR, cS, bi, kh, ki, kj, S, D, cT, e3 int32
	var bj, kk, e4, an, e5, kl, ao, bk, km, e6, kn, ko, kp, cU, kq, e7 int32
	var cV, kr, ks, kt, T, E, cW, e8, bl, ku, e9, ap, fa, kv, aq, bm int32
	var kw, fb, kx, ky, kz, cX, kA, fc, cY, kB, kC, kD, U, F, cZ, fd int32
	var bn, kE, fe, ar, ff, kF, as, bo, kG, fg, kH, kI, kJ, c0, kK, fh int32
	var c1, kL, kM, kN, b, B, fi, c2, K, kO, bp, kP, fj, kQ, kR, kS int32
	var kT, kU, c3, kV, kW, kX, bq, V, fk, kY, kZ, k0, k1, k2, k3, k4 int32
	var fl, k5, k6, fm, W, k7, fn, k8, k9, H, la, fo, fp, lb, lc, c4 int32
	var fq, br, c5, at, c6, fr, fs, ld, c7, le, ft, c8, lf, lg, lh, li int32
	var lj, lk, c9, ll, lm, ln, fu, lo, bs, lp, lq, L, lr, bt, ls, fv int32
	var fw, da, lt, lu, lv, db, lw, fx, au, lx, ly, lz, lA, lB, lC, fy int32
	var lD, av, lE, lF, lG, lH, lI, lJ, lK, dc, lL, fz, lM, lN, lO, lP int32
	var dd, lQ, fA, lR, lS, fB, fC, lT, lU, lV, lW, lX, lY, fD, lZ, l2 int32
	var l3, l4, l5, bu, l6, l7, l8, X, bv, Y, aw, l9, bw, ma, fE, mb int32
	var de, mc, md, me, fF, bx, mf, ax, df, mg, fG, mh, by, fH, mi, fI int32
	var mj, mk, ml, fJ, bz, mm, fK, mn, fL, fM, dg, dh, ay, mo, bA, mp int32
	var mq, fN, bB, bC, di, mr, fO, ms, fP, mt, mu, fQ, mv, mw, fR, fS int32
	var fT, mx, my, fU, dj, dk, mz, bD, mA, mB, fV, az, bE, dl, mC, fW int32
	var mD, fX, mE, mF, fY, mG, mH, fZ, mI, f0, f1, dm, mJ, mK, f2, bF int32
	var bG, mL, f3, mM, f4, mN, mO, mP, f5, bH, mQ, mR, mS, mT, Z, dn int32
	var f6, x, mU, mV, f7, bI, N, mW, f8, f9, do, mX, mY, mZ, dp, m0 int32
	var ga, O, m1, m2, m3, m4, m5, m6, gb, m7, aA, m8, m9, na, nb, nc int32
	var nd, ne, dq, nf, gc, ng, nh, ni, nj, dr, nk, gd, nl, nm, ge, gf int32
	var nn, no, np, nq, nr, ns, gg, nt, nu, nv, nw, nx, bJ, ny, bK, nz int32
	var bL, nA, nB, gh, bM, bN, nC, gi, nD, gj, nE, nF, nG, gk, bO, nH int32
	var nI, nJ, nK, gl, gm, nL, nM, gn, aB, bP, ds, nN, gp, nO, gq, nP int32
	var nQ, gr, nR, nS, gs, nT, gt, gu, gv, nU, nV, gw, dt, bQ, bR, nW int32
	var bS, bT, nX, gx, nY, gy, nZ, n0, gz, n1, n2, gA, gB, gC, n3, n4 int32
	var bU, du, n5, bV, bW, n6, gD, n7, gE, n8, n9, oa, gF, bX, ob, gG int32
	var oc, gH, gI, dv, dw, od, bY, oe, gJ, of, bZ, b0, b1, og, gK, oh int32
	var dx, oi, oj, ok, gL, b2, ol, gM, dy, dz, om, b3, on, oo, gN, aC int32
	var b4, b5, op, b6, b7, oq, gO, or, gP, os, ot, ou, gQ, b8, ov, gR int32
	var ow, gS, gT, dA, dB, ox, b9, ca, oy, gU, oz, gV, oA, oB, gW, oC int32
	var oD, gX, gY, gZ, oE, oF, g0, dC, cb, oG, cc, oH, oI, oJ, aD, cd int32
	var oK, g1, oL, g2, oM, oN, g3, oO, oP, g4, oQ, g5, g6, oR, oS, g7 int32
	var ce, cf, oT, g8, oU, g9, oV, oW, oX, ha, cg, oY, oZ, o0, o1, A int32
	var ch, dD, ci, cj, o2, hb, o3, o4, o5, o6, o7, dE, o8, o9, w, hc int32
	var pa, pb, pc, pd, pe, pf, pg, aa, ph, dF, pi, pj, hd, he, dG, pk int32
	var hf, pl, pm, hg, pn, po, ab, pp, pq, hh, pr, ps, pt, pu, pv, pw int32
	var px, py, pz, hi, pA, pB, hj, pC, aE, aF, pD, pE, pF, pG, pH, pI int32
	var dH, pJ, pK, pL, pM, pN, pO, hk, ck, cl, pP, hl, pQ, hm, pR, pS int32
	var pT, hn, cm, pU, pV, pW, pX, P, ac, cn, co, cp, pY, pZ, p0, dI int32
	var p1, p2, p3, dJ, p4, ho, p5, p6, p7, g, h, i, j, k, l, p8 int32
	var p9, qa, qb, qc, qd, I, qe, qf, qg int32
	var qh, q, qi, dK, qj, aG, hp, hq, hr, s, hs, ht, hu, hv, hw, hx int64
	var hy, cq, qk, dL, ql, ad, hz, hA, hB, n, hC, hD, hE, hF, hG, hH int64
	var hI, hJ, hK, hL, hM, hN, hO, hP, cr, J, hQ, hR, hS, hT, hU, hV int64
	var hW, cs, o int64
	var qm, f, qn, Q, qo, qp, dM, dN, qq, dO, dP, hX, qr, aH, ae, ct float64
	var cu, p float64
	_ = p5
	af = 0
	hY = m.G1
	if hY == 2 {
		goto x
	}
	d = l0
	t = l1
	dQ = af
	dR = af
	dS = af
	v = af
	q = 0
	f = float64(0)
y:
	h9 = m.G1
	if h9 == 2 {
		goto z
	}
	e = af
A:
	ih = m.G1
	if ih == 0 {
		goto B
	}
	u = dQ
	dW = dR
	C = dS
C:
	ij = m.G1
	if ij == 0 {
		goto D
	}
	aI = t
	aJ = u
	cv = dW
E:
	im = m.G1
	if aJ != 0 {
		goto F
	}
	d0 = 1
G:
	if d0 != 0 {
		goto H
	}
	aK = aI
I:
	ir = m.G1
	if ir == 0 {
		goto J
	}
	cx = aK
	cy = aJ
	aL = cv
i:
	it = m.G1
	if it == 0 {
		goto K
	}
	aM = cx
	aN = cy
L:
	iv = m.G1
	if aN != 0 {
		goto M
	}
	d5 = 1
N:
	if d5 != 0 {
		goto O
	}
	aP = aM
P:
	iA = m.G1
	if iA == 0 {
		goto Q
	}
	cz = aP
	cA = aN
	aQ = aL
j:
	iC = m.G1
	if iC == 0 {
		goto R
	}
	aR = cz
	aS = cA
S:
	iE = m.G1
	if aS != 0 {
		goto T
	}
	d8 = 1
U:
	if d8 != 0 {
		goto V
	}
	aT = aR
W:
	iJ = m.G1
	if iJ == 0 {
		goto X
	}
	cC = aT
	ea = aS
	aU = aQ
Y:
	iL = m.G1
	if iL == 0 {
		goto Z
	}
	r = cC
	aV = ea
aa:
	iM = m.G1
	if iM == 0 {
		goto ab
	}
	aW = aV
ac:
	iN = m.G1
	if iN == 0 {
		goto ad
	}
	aX = aW
	cD = aU
ae:
	iP = m.G1
	if aX != 0 {
		goto af
	}
	ed = 1
ag:
	if ed != 0 {
		goto ah
	}
ai:
	iS = m.G1
	if iS == 0 {
		goto aj
	}
	eh = aX
	ei = cD
ak:
	iW = m.G1
	if iW == 0 {
		goto al
	}
	cE = eh
	ah = ei
	ai = v
am:
	iY = m.G1
	if iY == 0 {
		goto an
	}
	aY = cE
ao:
	iZ = m.G1
	if aY != 0 {
		goto ap
	}
	ek = 1
aq:
	if ek != 0 {
		goto ar
	}
as:
	i2 = m.G1
	if i2 == 0 {
		goto at
	}
	aZ = aY
au:
	i7 = m.G1
	eq = 1
	i8 = m.G1
	if i8 != 0 {
		goto av
	}
	a0 = base.B2i32(uint32(eq) < uint32(ah))
aw:
	if a0 != 0 {
		goto ax
	}
	er = eq
ay:
	if er != 0 {
		goto az
	}
	a1 = aZ
aA:
	jd = m.G1
	if jd == 0 {
		goto aB
	}
	ew = a1
	cF = a0
	R = ai
aC:
	jf = m.G1
	if jf != 0 {
		goto aD
	}
	a2 = base.B2i32(127 < r)
aE:
	jg = m.G1
	if jg == 0 {
		goto aF
	}
	a3 = a2
	a4 = cF
aG:
	ji = m.G1
	if a4 != 0 {
		goto aH
	}
	ey = 1
aI:
	if ey != 0 {
		goto aJ
	}
	a5 = a3
aK:
	jn = m.G1
	if jn == 0 {
		goto aL
	}
	eA = a5
	cH = a4
aM:
	jo = m.G1
	if jo != 0 {
		goto aN
	}
	a6 = base.B2i32(255 < uint32(r))
aO:
	jp = m.G1
	if jp == 0 {
		goto aP
	}
	a7 = a6
	a8 = cH
aQ:
	jr = m.G1
	if a8 != 0 {
		goto aR
	}
	eC = 1
aS:
	if eC != 0 {
		goto aT
	}
	a9 = a7
aU:
	jw = m.G1
	if jw == 0 {
		goto aV
	}
	eH = a9
	cI = a8
aW:
	jy = m.G1
	if jy != 0 {
		goto aX
	}
	ba = base.B2i32(65535 < uint32(r))
aY:
	jz = m.G1
	if jz == 0 {
		goto aZ
	}
	bb = ba
	cJ = cI
a0:
	jB = m.G1
	if bb != 0 {
		goto a1
	}
	eJ = 1
a2:
	if eJ != 0 {
		goto a3
	}
a4:
	jE = m.G1
	if jE == 0 {
		goto a5
	}
	eN = bb
	eO = cJ
a6:
	jJ = m.G1
	if jJ == 0 {
		goto a7
	}
	bc = eN
	cK = eO
a8:
	jL = m.G1
	if bc != 0 {
		goto a9
	}
	eQ = 1
ba:
	if eQ != 0 {
		goto bb
	}
bc:
	jO = m.G1
	if jO == 0 {
		goto bd
	}
	z = r
	eU = bc
	aj = cK
	ak = R
be:
	jS = m.G1
	if jS == 0 {
		goto bf
	}
	al = eU
bg:
	jU = m.G1
	if al != 0 {
		goto bh
	}
	eV = 1
bi:
	if eV != 0 {
		goto bj
	}
	bf = d
	cM = al
bk:
	j5 = m.G1
	if j5 == 0 {
		goto bl
	}
	bi = z
bm:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(e == 12) != 0 {
		goto bn
	}
bo:
	kj = m.G1
	if kj == 0 {
		goto b
	}
	S = bf
	D = bi
	cT = cM
	e3 = aj
	bj = ak
bp:
	kk = m.G1
	if kk == 0 {
		goto bq
	}
	ao = cT
	bk = e3
br:
	km = m.G1
	if ao != 0 {
		goto bs
	}
	e6 = 1
bt:
	if e6 != 0 {
		goto bu
	}
	cV = ao
bv:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(e == 14) != 0 {
		goto bw
	}
bx:
	kt = m.G1
	if kt == 0 {
		goto b
	}
	T = S
	E = D
	cW = cV
	e8 = bk
	bl = bj
by:
	ku = m.G1
	if ku == 0 {
		goto bz
	}
	aq = cW
	bm = e8
bA:
	kw = m.G1
	if aq != 0 {
		goto bB
	}
	fb = 1
bC:
	if fb != 0 {
		goto bD
	}
	cY = aq
bE:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(e == 16) != 0 {
		goto bF
	}
bG:
	kD = m.G1
	if kD == 0 {
		goto b
	}
	U = T
	F = E
	cZ = cY
	fd = bm
	bn = bl
bH:
	kE = m.G1
	if kE == 0 {
		goto bI
	}
	as = cZ
	bo = fd
bJ:
	kG = m.G1
	if as != 0 {
		goto bK
	}
	fg = 1
bL:
	if fg != 0 {
		goto bM
	}
	c1 = as
bN:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(e == 18) != 0 {
		goto bO
	}
bP:
	kN = m.G1
	if kN == 0 {
		goto b
	}
	b = U
	B = F
	fi = c1
	c2 = bo
	K = bn
bQ:
	kO = m.G1
	if kO != 0 {
		goto bR
	}
	bp = C + 28
bS:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(e == 19) != 0 {
		goto bT
	}
	bs = bp
bU:
	lp = m.G1
	if lp == 0 {
		goto bV
	}
	L = c2
bW:
	lr = m.G1
	if lr == 0 {
		goto bX
	}
	bt = bs
bY:
	ls = m.G1
	if ls == 0 {
		goto bZ
	}
	da = bt
b0:
	lt = m.G1
	if base.B2i32(lt == 0)|base.B2i32(e == 20) != 0 {
		goto b1
	}
	db = da
b2:
	lw = m.G1
	if db != 0 {
		goto b3
	}
	fx = 1
b4:
	if fx == 0 {
		goto b
	}
	au = db
k:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(e == 21) != 0 {
		goto b5
	}
	s = q
b6:
	l5 = m.G1
	if l5 != 0 {
		goto b7
	}
	bu = base.B2i32(255 < uint64(s))
b8:
	l6 = m.G1
	if l6 == 0 {
		goto b9
	}
	X = bu
	bv = au
	Y = L
	aw = K
ca:
	l9 = m.G1
	if l9 == 0 {
		goto cb
	}
	bw = bv
cc:
	ma = m.G1
	if bw != 0 {
		goto cd
	}
	fE = 1
ce:
	if fE != 0 {
		goto cf
	}
	bx = X
cg:
	mf = m.G1
	if mf == 0 {
		goto ch
	}
	ax = bx
	df = bw
ci:
	mg = m.G1
	fG = 1
	mh = m.G1
	if mh != 0 {
		goto cj
	}
	by = base.B2i32(uint32(fG) < uint32(df-ax))
ck:
	if by != 0 {
		goto cl
	}
	fH = fG
cm:
	if fH != 0 {
		goto cn
	}
	bz = ax
co:
	mm = m.G1
	if mm == 0 {
		goto cp
	}
	fM = bz
	dg = by
	dh = Y
	ay = aw
cq:
	mo = m.G1
	if mo != 0 {
		goto cr
	}
	bA = base.B2i32(65535 < uint64(s))
cs:
	mp = m.G1
	if mp == 0 {
		goto ct
	}
	bB = bA
	bC = dg
	di = dh
cu:
	mr = m.G1
	if bC != 0 {
		goto cv
	}
	fO = 1
cw:
	if fO != 0 {
		goto cx
	}
cy:
	mu = m.G1
	if mu == 0 {
		goto cz
	}
	fU = bB
	dj = bC
	dk = di
cA:
	mz = m.G1
	if mz != 0 {
		goto cB
	}
	bD = base.B2i32(4294967295 < uint64(s))
cC:
	mA = m.G1
	if mA == 0 {
		goto cD
	}
	az = bD
	bE = dj
	dl = dk
cE:
	mC = m.G1
	if bE != 0 {
		goto cF
	}
	fW = 1
cG:
	if fW != 0 {
		goto cH
	}
cI:
	mF = m.G1
	if mF == 0 {
		goto cJ
	}
	f0 = az
	f1 = bE
	dm = dl
cK:
	mJ = m.G1
	if mJ == 0 {
		goto cL
	}
	bF = f0
	bG = f1
cM:
	mL = m.G1
	if bG != 0 {
		goto cN
	}
	f3 = 1
cO:
	if f3 != 0 {
		goto cP
	}
	bH = bF
cQ:
	mQ = m.G1
	if mQ == 0 {
		goto cR
	}
	Z = bH
	dn = bG
	f6 = dm
	x = ay
	cq = s
cS:
	mU = m.G1
	if mU == 0 {
		goto cT
	}
	bI = dn
	N = f6
cU:
	mW = m.G1
	if mW == 0 {
		goto cV
	}
	do = bI
cW:
	mX = m.G1
	if base.B2i32(mX == 0)|base.B2i32(e == 27) != 0 {
		goto cX
	}
	dp = do
cY:
	m0 = m.G1
	if dp != 0 {
		goto cZ
	}
	ga = 1
c0:
	if ga == 0 {
		goto b
	}
	O = dp
l:
	m1 = m.G1
	if base.B2i32(m1 == 0)|base.B2i32(e == 28) != 0 {
		goto c1
	}
	n = cq
c2:
	nx = m.G1
	if nx != 0 {
		goto c3
	}
	bJ = base.B2i32(-33 < n)
c4:
	ny = m.G1
	if ny == 0 {
		goto c5
	}
	bK = bJ
c6:
	nz = m.G1
	if nz == 0 {
		goto c7
	}
	bL = bK
c8:
	nA = m.G1
	if nA == 0 {
		goto c9
	}
	bM = bL
	bN = O
da:
	nC = m.G1
	if bN != 0 {
		goto db
	}
	gi = 1
dc:
	if gi != 0 {
		goto dd
	}
	bO = bM
de:
	nH = m.G1
	if nH == 0 {
		goto df
	}
	gl = bO
	gm = bN
dg:
	nL = m.G1
	if nL == 0 {
		goto dh
	}
	aB = gl
	bP = gm
	ds = N
di:
	nN = m.G1
	if bP != 0 {
		goto dj
	}
	gp = 1
dk:
	if gp != 0 {
		goto dl
	}
dm:
	nQ = m.G1
	if nQ == 0 {
		goto dn
	}
	gt = aB
	gu = bP
	gv = ds
do:
	nU = m.G1
	if nU == 0 {
		goto dp
	}
	dt = gt
	bQ = gu
	bR = gv
dq:
	nW = m.G1
	if nW == 0 {
		goto dr
	}
	bS = dt
	bT = bQ
ds:
	nX = m.G1
	if bT != 0 {
		goto dt
	}
	gx = 1
du:
	if gx != 0 {
		goto dv
	}
dw:
	n0 = m.G1
	if n0 == 0 {
		goto dx
	}
	bU = bS
	du = bT
dy:
	n5 = m.G1
	if n5 == 0 {
		goto dz
	}
	bV = du
	bW = bR
dA:
	n6 = m.G1
	if bV != 0 {
		goto dB
	}
	gD = 1
dC:
	if gD != 0 {
		goto dD
	}
	bX = bU
dE:
	ob = m.G1
	if ob == 0 {
		goto dF
	}
	gI = bX
	dv = bV
	dw = bW
dG:
	od = m.G1
	if od != 0 {
		goto dH
	}
	bY = base.B2i32(127 < n)
dI:
	oe = m.G1
	if oe == 0 {
		goto dJ
	}
	bZ = bY
	b0 = dv
	b1 = dw
dK:
	og = m.G1
	if b1 != 0 {
		goto dL
	}
	gK = 1
dM:
	if gK != 0 {
		goto dN
	}
	b2 = bZ
dO:
	ol = m.G1
	if ol == 0 {
		goto dP
	}
	gM = b2
	dy = b0
	dz = b1
dQ:
	om = m.G1
	if om != 0 {
		goto dR
	}
	b3 = base.B2i32(65535 < uint64(n))
dS:
	on = m.G1
	if on == 0 {
		goto dT
	}
	aC = b3
	b4 = dy
	b5 = dz
dU:
	op = m.G1
	if op == 0 {
		goto dV
	}
	b6 = b4
	b7 = b5
dW:
	oq = m.G1
	if b6 != 0 {
		goto dX
	}
	gO = 1
dY:
	if gO != 0 {
		goto dZ
	}
	b8 = aC
d0:
	ov = m.G1
	if ov == 0 {
		goto d1
	}
	gT = b8
	dA = b6
	dB = b7
d2:
	ox = m.G1
	if ox == 0 {
		goto d3
	}
	b9 = gT
	ca = dA
d4:
	oy = m.G1
	if ca != 0 {
		goto d5
	}
	gU = 1
d6:
	if gU != 0 {
		goto d7
	}
d8:
	oB = m.G1
	if oB == 0 {
		goto d9
	}
	g0 = b9
	dC = ca
	cb = dB
ea:
	oG = m.G1
	if oG != 0 {
		goto eb
	}
	cc = base.B2i32(4294967295 < uint64(n))
ec:
	oH = m.G1
	if oH == 0 {
		goto ed
	}
	aD = cc
	cd = dC
ee:
	oK = m.G1
	if cd != 0 {
		goto ef
	}
	g1 = 1
eg:
	if g1 != 0 {
		goto eh
	}
ei:
	oN = m.G1
	if oN == 0 {
		goto ej
	}
	g5 = aD
	g6 = cd
ek:
	oR = m.G1
	if oR == 0 {
		goto el
	}
	ce = g5
	cf = g6
em:
	oT = m.G1
	if cf != 0 {
		goto en
	}
	g8 = 1
eo:
	if g8 != 0 {
		goto ep
	}
	cg = ce
eq:
	oY = m.G1
	if oY == 0 {
		goto er
	}
	A = b
	ch = cg
	dD = cf
	ci = cb
	cj = x
	cr = n
es:
	o2 = m.G1
	if base.B2i32(o2 == 0)|base.B2i32(e == 38) != 0 {
		goto et
	}
	ct = f
eu:
	pN = m.G1
	if pN == 0 {
		goto ev
	}
	ck = ch
	cl = dD
ew:
	pP = m.G1
	if cl != 0 {
		goto ex
	}
	hl = 1
ey:
	if hl != 0 {
		goto ez
	}
	cm = ck
eA:
	pU = m.G1
	if pU == 0 {
		goto eB
	}
	P = A
	ac = cm
	cn = cl
	co = ci
	cp = cj
	cs = cr
	cu = ct
m:
	pY = m.G1
	if base.B2i32(pY == 0)|base.B2i32(e == 40) != 0 {
		goto eC
	}
	dI = cn
eD:
	p1 = m.G1
	if p1 == 0 {
		goto eE
	}
	dJ = dI
eF:
	p4 = m.G1
	if base.B2i32(p4 == 0)|base.B2i32(e == 41) != 0 {
		goto eG
	}
b:
	p7 = m.G1
	if p7 == 0 {
		goto eH
	}
eI:
	m.StepsLeft = c
	return
x:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 40
	h2 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(h2)))
	h3 = *(*int32)(unsafe.Add(a, uint32(G)))
	h4 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	qh = *(*int64)(unsafe.Add(a, uint32(G)+12))
	h5 = *(*int32)(unsafe.Add(a, uint32(G)+20))
	h6 = *(*int32)(unsafe.Add(a, uint32(G)+24))
	h7 = *(*int32)(unsafe.Add(a, uint32(G)+28))
	qm = *(*float64)(unsafe.Add(a, uint32(G)+32))
	h8 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	d = h3
	t = h8
	dQ = h4
	dR = h5
	dS = h6
	v = h7
	q = qh
	f = qm
	goto y
a:
	p8 = m.G2
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	*(*int32)(unsafe.Add(a, uint32(p9))) = l
	qa = m.G2
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(qa))) = qc + 4
	qd = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(I))) = g
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(I)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = k
	*(*float64)(unsafe.Add(a, uint32(I)+32)) = p
	qe = m.G2
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(qe))) = qg + 40
	m.StepsLeft = c
	return
z:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 4
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	e = ig
	goto A
B:
	ii = m.G0
	dT = ii - 32
	m.G0 = dT
	dU = 0
	dV = base.B2i32(t&3 != dU)
	u = dV | base.B2i32(t == dU)
	dW = dV
	C = dT
	goto C
D:
	if u == 0 {
		goto eJ
	}
	ag = base.I32_rotl(t, int32(31))
	switch ag {
	case 0:
		cz = t
		cA = u
		aQ = ag
		goto j
	case 1:
		dY = ag
		goto eK
	default:
	case 3:
		cx = t
		cy = u
		aL = ag
		goto i
	case 5:
		P = d
		ac = t
		cn = u
		co = ag
		cp = v
		cs = q
		cu = f
		goto m
	}
	dX = t&1 | 20
eL:
	y = dX - 4
	switch y {
	case 0:
		A = d
		ch = t
		dD = u
		ci = y
		cj = v
		cr = q
		goto es
	case 1:
		S = d
		D = t
		cT = u
		e3 = y
		bj = v
		goto bp
	default:
		P = d
		ac = t
		cn = u
		co = y
		cp = v
		cs = q
		cu = f
		goto m
	case 3:
		T = d
		E = t
		cW = u
		e8 = y
		bl = v
		goto by
	case 4:
		U = d
		F = t
		cZ = u
		fd = y
		bn = v
		goto bH
	case 6:
		b = d
		B = t
		fi = u
		c2 = y
		K = v
		goto bQ
	case 13:
		dY = y
	case 14:
		cx = t
		cy = u
		aL = y
		goto i
	case 15:
		cz = t
		cA = u
		aQ = y
		goto j
	case 16:
		z = t
		eU = u
		aj = y
		ak = v
		goto be
	case 17:
		cC = t
		ea = u
		aU = y
		goto Y
	}
eK:
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	il = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aI = dZ
	aJ = base.B2i32(dZ != il)
	cv = dY
	goto E
eJ:
	ik = *(*int32)(unsafe.Add(a, uint32(t)))
	dX = ik & 31
	goto eL
F:
	d0 = im
	goto G
H:
	in = m.G1
	d1 = 0
	if base.B2i32(in == d1)|base.B2i32(e == d1) != 0 {
		goto eM
	}
eN:
	ip = m.G1
	if ip != 0 {
		goto eO
	}
	iq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d3 = iq
eP:
	aK = d3
	goto I
eM:
	d2 = 0
	cw = 1
	m.StepsLeft = c - 1
	Fn1421(m, d, d2, cw, cw)
	a = m.M
	c = m.StepsLeft
	io = m.G1
	if io == cw {
		g = d
		h = aI
		i = aJ
		j = cv
		k = v
		o = q
		p = f
		l = d2
		goto a
	}
	goto eN
eO:
	d3 = aI
	goto eP
J:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aK + 1
	is = 192
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(is)
	goto b
K:
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	iu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aM = d4
	aN = base.B2i32(d4 != iu)
	goto L
M:
	d5 = iv
	goto N
O:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(e == 1) != 0 {
		goto eQ
	}
eR:
	iy = m.G1
	if iy != 0 {
		goto eS
	}
	iz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d6 = iz
eT:
	aP = d6
	goto P
eQ:
	aO = 1
	m.StepsLeft = c - 1
	Fn1421(m, d, 0, aO, aO)
	a = m.M
	c = m.StepsLeft
	ix = m.G1
	if ix == aO {
		g = d
		h = aM
		i = aN
		j = aL
		k = v
		o = q
		p = f
		l = aO
		goto a
	}
	goto eR
eS:
	d6 = aM
	goto eT
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aP + 1
	iB = 195
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(iB)
	goto b
R:
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	iD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = d7
	aS = base.B2i32(d7 != iD)
	goto S
T:
	d8 = iE
	goto U
V:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(e == 2) != 0 {
		goto eU
	}
eV:
	iH = m.G1
	if iH != 0 {
		goto eW
	}
	iI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d9 = iI
eX:
	aT = d9
	goto W
eU:
	cB = 1
	m.StepsLeft = c - 1
	Fn1421(m, d, 0, cB, cB)
	a = m.M
	c = m.StepsLeft
	iG = m.G1
	if iG == cB {
		g = d
		h = aR
		i = aS
		j = aQ
		k = v
		o = q
		p = f
		l = 2
		goto a
	}
	goto eV
eW:
	d9 = aR
	goto eX
X:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aT + 1
	iK = 194
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(iK)
	goto b
Z:
	eb = cC >> 1
	r = eb
	aV = base.B2i32(-33 < eb)
	goto aa
ab:
	if aV != 0 {
		ew = aV
		cF = aU
		R = v
		goto aC
	}
	aW = base.B2i32(4294934527 < uint32(r))
	goto ac
ad:
	if aW != 0 {
		eh = aW
		ei = aU
		goto ak
	}
	iO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aX = base.B2i32(4 < uint32(iO-ec))
	cD = ec
	goto ae
af:
	ed = iP
	goto ag
ah:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(e == 3) != 0 {
		goto eY
	}
eZ:
	goto ai
eY:
	ee = 1
	m.StepsLeft = c - 1
	Fn1421(m, d, 0, 5, ee)
	a = m.M
	c = m.StepsLeft
	iR = m.G1
	if iR == ee {
		g = d
		h = r
		i = aX
		j = cD
		k = v
		o = q
		p = f
		l = 3
		goto a
	}
	goto eZ
aj:
	ef = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ef + 1
	iT = 210
	*(*uint8)(unsafe.Add(a, uint32(ef))) = uint8(iT)
	iU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eg = 16711935
	*(*int32)(unsafe.Add(a, uint32(iU))) = base.I32_rotr(r, int32(24))&eg | base.I32_rotr(r&eg, int32(8))
	iV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = iV + 4
	goto b
al:
	iX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cE = ej
	ah = iX - ej
	ai = base.B2i32(4294967167 < uint32(r))
	goto am
an:
	if ai != 0 {
		aZ = cE
		goto au
	}
	aY = base.B2i32(2 < uint32(ah))
	goto ao
ap:
	ek = iZ
	goto aq
ar:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(e == 4) != 0 {
		goto e0
	}
e1:
	goto as
e0:
	el = 1
	m.StepsLeft = c - 1
	Fn1421(m, d, 0, 3, el)
	a = m.M
	c = m.StepsLeft
	i1 = m.G1
	if i1 == el {
		g = d
		h = r
		i = aY
		j = ah
		k = ai
		o = q
		p = f
		l = 4
		goto a
	}
	goto e1
at:
	em = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = em + 1
	i3 = 209
	*(*uint8)(unsafe.Add(a, uint32(em))) = uint8(i3)
	i4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	en = 65535
	eo = r & en
	ep = 8
	i5 = (eo<<(uint(ep)%32) | int32(uint32(eo)>>(uint(ep)%32))) & en
	*(*uint16)(unsafe.Add(a, uint32(i4))) = uint16(i5)
	i6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i6 + 2
	goto b
av:
	a0 = ah
	goto aw
ax:
	er = i7
	goto ay
az:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(e == 5) != 0 {
		goto e2
	}
e3:
	jb = m.G1
	if jb != 0 {
		goto e4
	}
	jc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	et = jc
e5:
	a1 = et
	goto aA
e2:
	es = 1
	m.StepsLeft = c - 1
	Fn1421(m, d, 0, 2, es)
	a = m.M
	c = m.StepsLeft
	ja = m.G1
	if ja == es {
		g = d
		h = r
		i = aZ
		j = a0
		k = ai
		o = q
		p = f
		l = 5
		goto a
	}
	goto e3
e4:
	et = aZ
	goto e5
aB:
	eu = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a1 + eu
	je = 208
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(je)
	ev = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ev + eu
	*(*uint8)(unsafe.Add(a, uint32(ev))) = uint8(r)
	goto b
aD:
	a2 = ew
	goto aE
aF:
	if a2 != 0 {
		eA = a2
		cH = cF
		goto aM
	}
	ex = *(*int32)(unsafe.Add(a, uint32(d)+12))
	jh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a3 = ex
	a4 = base.B2i32(ex != jh)
	goto aG
aH:
	ey = ji
	goto aI
aJ:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(e == 6) != 0 {
		goto e6
	}
e7:
	jl = m.G1
	if jl != 0 {
		goto e8
	}
	jm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ez = jm
e9:
	a5 = ez
	goto aK
e6:
	cG = 1
	m.StepsLeft = c - 1
	Fn1421(m, d, 0, cG, cG)
	a = m.M
	c = m.StepsLeft
	jk = m.G1
	if jk == cG {
		g = d
		h = r
		i = a3
		j = a4
		k = R
		o = q
		p = f
		l = 6
		goto a
	}
	goto e7
e8:
	ez = a3
	goto e9
aL:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a5 + 1
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(r)
	goto b
aN:
	a6 = eA
	goto aO
aP:
	if a6 != 0 {
		eH = a6
		cI = cH
		goto aW
	}
	jq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a7 = eB
	a8 = base.B2i32(1 < uint32(jq-eB))
	goto aQ
aR:
	eC = jr
	goto aS
aT:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(e == 7) != 0 {
		goto fa
	}
fb:
	ju = m.G1
	if ju != 0 {
		goto fc
	}
	jv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eE = jv
fd:
	a9 = eE
	goto aU
fa:
	eD = 1
	m.StepsLeft = c - 1
	Fn1421(m, d, 0, 2, eD)
	a = m.M
	c = m.StepsLeft
	jt = m.G1
	if jt == eD {
		g = d
		h = r
		i = a7
		j = a8
		k = R
		o = q
		p = f
		l = 7
		goto a
	}
	goto fb
fc:
	eE = a7
	goto fd
aV:
	eF = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a9 + eF
	jx = 204
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(jx)
	eG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = eG + eF
	*(*uint8)(unsafe.Add(a, uint32(eG))) = uint8(r)
	goto b
aX:
	ba = eH
	goto aY
aZ:
	if ba != 0 {
		eN = ba
		eO = cI
		goto a6
	}
	jA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bb = base.B2i32(2 < uint32(jA-eI))
	cJ = eI
	goto a0
a1:
	eJ = jB
	goto a2
a3:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(e == 8) != 0 {
		goto fe
	}
ff:
	goto a4
fe:
	eK = 1
	m.StepsLeft = c - 1
	Fn1421(m, d, 0, 3, eK)
	a = m.M
	c = m.StepsLeft
	jD = m.G1
	if jD == eK {
		g = d
		h = r
		i = bb
		j = cJ
		k = R
		o = q
		p = f
		l = 8
		goto a
	}
	goto ff
a5:
	eL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = eL + 1
	jF = 205
	*(*uint8)(unsafe.Add(a, uint32(eL))) = uint8(jF)
	jG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eM = 8
	jH = (r<<(uint(eM)%32) | int32(uint32(r)>>(uint(eM)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(jG))) = uint16(jH)
	jI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = jI + 2
	goto b
a7:
	jK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bc = base.B2i32(4 < uint32(jK-eP))
	cK = eP
	goto a8
a9:
	eQ = jL
	goto ba
bb:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(e == 9) != 0 {
		goto fg
	}
fh:
	goto bc
fg:
	eR = 1
	m.StepsLeft = c - 1
	Fn1421(m, d, 0, 5, eR)
	a = m.M
	c = m.StepsLeft
	jN = m.G1
	if jN == eR {
		g = d
		h = r
		i = bc
		j = cK
		k = R
		o = q
		p = f
		l = 9
		goto a
	}
	goto fh
bd:
	eS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = eS + 1
	jP = 206
	*(*uint8)(unsafe.Add(a, uint32(eS))) = uint8(jP)
	jQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eT = 16711935
	*(*int32)(unsafe.Add(a, uint32(jQ))) = base.I32_rotr(r, int32(24))&eT | base.I32_rotr(r&eT, int32(8))
	jR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = jR + 4
	goto b
bf:
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+94)))
	al = base.B2i32(jT != 1)
	goto bg
bh:
	eV = jU
	goto bi
bj:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(e == 10) != 0 {
		goto fi
	}
	cL = al
fj:
	jY = m.G1
	if jY == 0 {
		goto fk
	}
	bd = d
	be = cL
fl:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(e == 11) != 0 {
		goto fm
	}
	eX = bd
fn:
	j4 = m.G1
	if j4 == 0 {
		goto b
	}
	bf = eX
	cM = be
	goto bk
fi:
	m.StepsLeft = c - 1
	jW = Fn1453(m, d, z)
	a = m.M
	c = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		g = d
		h = z
		i = al
		j = aj
		k = ak
		o = q
		p = f
		l = 10
		goto a
	}
	cL = jW
	goto fj
fk:
	if cL != 0 {
		goto b
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(d)+80))
	j0 = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = j0
	bd = C + 16
	be = jZ
	goto fl
fm:
	eW = 1
	m.StepsLeft = c - 1
	j2 = Fn8594(m, z, be, eW, bd)
	a = m.M
	c = m.StepsLeft
	j3 = m.G1
	if j3 == eW {
		g = bd
		h = z
		i = be
		j = aj
		k = ak
		o = q
		p = f
		l = 11
		goto a
	}
	eX = j2
	goto fn
bl:
	am = 0
	j6 = m.G0
	cN = j6 - 16
	if z == am {
		goto h
	}
	if z&3 != 0 {
		goto h
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if j7&31 != 20 {
		goto h
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(z+16)))
	cS = j8
n:
	bi = cS
	goto bm
h:
	if 44799 < uint32(z) {
		goto fo
	}
	eY = 8
fp:
	bg = int32(uint32(z) >> (uint(eY) % 32))
	if bg == 0 {
		cR = am
		goto o
	}
	j9 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j9) <= uint32(bg) {
		cR = am
		goto o
	}
	cO = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = cO
	eZ = cO + 20
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(cO+16))))
	if ka&1 == 0 {
		goto fq
	}
	cP = eZ
fr:
	e0 = int32(uint32(bg) >> 9)
	kc = *(*int32)(unsafe.Add(a, uint32(cP)))
	if uint32(kc) <= uint32(e0) {
		bh = am
		goto p
	}
	kd = *(*int32)(unsafe.Add(a, uint32(cP+4)))
	cQ = *(*int32)(unsafe.Add(a, uint32(kd+e0<<2)))
	if cQ == 0 {
		bh = am
		goto p
	}
	e1 = cQ + 20
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(cQ+16))))
	if ke&1 != 0 {
		goto fs
	}
	kf = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = kf
ft:
	bh = e2 + bg&511<<3 + 8
p:
	*(*int32)(unsafe.Add(a, uint32(cN)+8)) = cN + 12
	if bh == 0 {
		goto fu
	}
	kg = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	cR = kg
o:
	cS = cR
	goto n
fo:
	eY = 12
	goto fp
fq:
	kb = *(*int32)(unsafe.Add(a, uint32(eZ)))
	cP = kb
	goto fr
fs:
	e2 = e1
	goto ft
fu:
	cS = 0
	goto n
bn:
	m.StepsLeft = c - 1
	Fn1454(m, bf, bi)
	a = m.M
	c = m.StepsLeft
	ki = m.G1
	if ki == 1 {
		g = bf
		h = bi
		i = cM
		j = aj
		k = ak
		o = q
		p = f
		l = 12
		goto a
	}
	goto bo
bq:
	if cT == 0 {
		goto fv
	}
	switch D {
	case 0:
		an = 18731348
		goto e
	default:
	case 2:
		goto fw
	case 6:
		goto fx
	}
	if D&1 != 0 {
		goto fy
	}
	e4 = 18732892
fz:
	an = e4
e:
	e5 = *(*int32)(unsafe.Add(a, _consts[2]))
	kl = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = base.B2i32(e5 == kl)
	bk = e5
	goto br
fv:
	an = D + 4
	goto e
fx:
	an = 18731344
	goto e
fw:
	an = 18731340
	goto e
fy:
	e4 = 18731276
	goto fz
bs:
	e6 = km
	goto bt
bu:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(e == 13) != 0 {
		goto fA
	}
	cU = ao
fB:
	kq = m.G1
	if cU != 0 {
		goto fC
	}
	e7 = 1
fD:
	if e7 == 0 {
		goto b
	}
	cV = cU
	goto bv
fA:
	m.StepsLeft = c - 1
	ko = Fn1453(m, S, D)
	a = m.M
	c = m.StepsLeft
	kp = m.G1
	if kp == 1 {
		g = S
		h = D
		i = ao
		j = bk
		k = bj
		o = q
		p = f
		l = 13
		goto a
	}
	cU = ko
	goto fB
fC:
	e7 = kq
	goto fD
bw:
	m.StepsLeft = c - 1
	Fn1454(m, S, D)
	a = m.M
	c = m.StepsLeft
	ks = m.G1
	if ks == 1 {
		g = S
		h = D
		i = cV
		j = bk
		k = bj
		o = q
		p = f
		l = 14
		goto a
	}
	goto bx
bz:
	if cW == 0 {
		goto fE
	}
	switch E {
	case 0:
		ap = 18731348
		goto f
	default:
	case 2:
		goto fF
	case 6:
		goto fG
	}
	if E&1 != 0 {
		goto fH
	}
	e9 = 18732892
fI:
	ap = e9
f:
	fa = *(*int32)(unsafe.Add(a, _consts[3]))
	kv = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = base.B2i32(fa == kv)
	bm = fa
	goto bA
fE:
	ap = E + 4
	goto f
fG:
	ap = 18731344
	goto f
fF:
	ap = 18731340
	goto f
fH:
	e9 = 18731276
	goto fI
bB:
	fb = kw
	goto bC
bD:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(e == 15) != 0 {
		goto fJ
	}
	cX = aq
fK:
	kA = m.G1
	if cX != 0 {
		goto fL
	}
	fc = 1
fM:
	if fc == 0 {
		goto b
	}
	cY = cX
	goto bE
fJ:
	m.StepsLeft = c - 1
	ky = Fn1453(m, T, E)
	a = m.M
	c = m.StepsLeft
	kz = m.G1
	if kz == 1 {
		g = T
		h = E
		i = aq
		j = bm
		k = bl
		o = q
		p = f
		l = 15
		goto a
	}
	cX = ky
	goto fK
fL:
	fc = kA
	goto fM
bF:
	m.StepsLeft = c - 1
	Fn1451(m, T, E)
	a = m.M
	c = m.StepsLeft
	kC = m.G1
	if kC == 1 {
		g = T
		h = E
		i = cY
		j = bm
		k = bl
		o = q
		p = f
		l = 16
		goto a
	}
	goto bG
bI:
	if cZ == 0 {
		goto fN
	}
	switch F {
	case 0:
		ar = 18731348
		goto g
	default:
	case 2:
		goto fO
	case 6:
		goto fP
	}
	if F&1 != 0 {
		goto fQ
	}
	fe = 18732892
fR:
	ar = fe
g:
	ff = *(*int32)(unsafe.Add(a, _consts[4]))
	kF = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = base.B2i32(ff == kF)
	bo = ff
	goto bJ
fN:
	ar = F + 4
	goto g
fP:
	ar = 18731344
	goto g
fO:
	ar = 18731340
	goto g
fQ:
	fe = 18731276
	goto fR
bK:
	fg = kG
	goto bL
bM:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(e == 17) != 0 {
		goto fS
	}
	c0 = as
fT:
	kK = m.G1
	if c0 != 0 {
		goto fU
	}
	fh = 1
fV:
	if fh == 0 {
		goto b
	}
	c1 = c0
	goto bN
fS:
	m.StepsLeft = c - 1
	kI = Fn1453(m, U, F)
	a = m.M
	c = m.StepsLeft
	kJ = m.G1
	if kJ == 1 {
		g = U
		h = F
		i = as
		j = bo
		k = bn
		o = q
		p = f
		l = 17
		goto a
	}
	c0 = kI
	goto fT
fU:
	fh = kK
	goto fV
bO:
	m.StepsLeft = c - 1
	Fn1455(m, U, F)
	a = m.M
	c = m.StepsLeft
	kM = m.G1
	if kM == 1 {
		g = U
		h = F
		i = c1
		j = bo
		k = bn
		o = q
		p = f
		l = 18
		goto a
	}
	goto bP
bR:
	bp = fi
	goto bS
bT:
	fj = 0
	kQ = m.G1
	if kQ == 2 {
		goto fW
	}
	bq = B
	V = bp
	fk = fj
fX:
	kY = m.G1
	if kY == 2 {
		goto fY
	}
	fl = fj
fZ:
	k5 = m.G1
	if k5 == 0 {
		goto f0
	}
	W = fk
f1:
	k7 = m.G1
	fn = 0
	if base.B2i32(k7 == fn)|base.B2i32(fl == fn) != 0 {
		goto f2
	}
	H = bq
f3:
	la = m.G1
	if la == 0 {
		goto f4
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	lo = m.G1
	if lo == 1 {
		g = b
		h = B
		i = bp
		j = c2
		k = K
		o = q
		p = f
		l = 19
		goto a
	}
	bs = fu
	goto bU
fW:
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT - 12
	kU = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(kU)))
	kV = *(*int32)(unsafe.Add(a, uint32(c3)))
	kW = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	kX = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	bq = kV
	V = kX
	fk = kW
	goto fX
f5:
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = 0
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj + 4
	lk = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = bq
	*(*int32)(unsafe.Add(a, uint32(c9)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(c9)+8)) = W
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln + 12
	fu = 0
	goto q
fY:
	kZ = m.G2
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k1 - 4
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	fl = k4
	goto fZ
f0:
	k6 = m.G0
	fm = k6 - 16
	m.G0 = fm
	W = fm
	goto f1
f2:
	m.StepsLeft = c - 1
	k8 = Fn6067(m, bq)
	a = m.M
	c = m.StepsLeft
	k9 = m.G1
	if k9 == 1 {
		goto f5
	}
	H = k8
	goto f3
f4:
	if H&1 != 0 {
		goto f6
	}
	fp = *(*int32)(unsafe.Add(a, uint32(H)))
	if fp&16384 == 0 {
		goto f7
	}
	c4 = H + 12
	fq = int32(uint32(fp)>>15) & 511
f8:
	br = c4
	c5 = fq<<2 + c4
f9:
	at = c5
	c6 = br - c5
ga:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(at) <= uint32(br) {
		goto gb
	}
	fr = 4
	fs = at - fr
	ld = *(*int32)(unsafe.Add(a, uint32(fs)))
	if ld == 0 {
		at = fs
		c6 = c6 + fr
		goto ga
	}
gb:
	if at == br {
		goto gc
	}
	le = *(*int32)(unsafe.Add(a, uint32(at-4)))
	ft = base.I32_clz(le)
	if V != 0 {
		goto gd
	}
ge:
	c8 = 0 - (c6 + int32(uint32(ft)>>3))
r:
	m.G0 = W + 16
	fu = c8
	goto q
f6:
	fo = H >> 31
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = H>>1 ^ fo - fo
	br = W + 12
	c5 = W + 16
	goto f9
f7:
	lb = *(*int32)(unsafe.Add(a, uint32(H+16)))
	lc = *(*int32)(unsafe.Add(a, uint32(H+12)))
	c4 = lb
	fq = lc
	goto f8
gc:
	c7 = 0
	if V == c7 {
		c8 = c7
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	c8 = c7
	goto r
gd:
	*(*int32)(unsafe.Add(a, uint32(V))) = ft & 7
	goto ge
bV:
	lq = *(*int32)(unsafe.Add(a, uint32(B)))
	L = base.B2i32(int32(uint32(lq)>>13)&1 == 0)
	goto bW
bX:
	if L != 0 {
		Z = B
		dn = bs
		f6 = L
		x = K
		cq = q
		goto cS
	}
	bt = base.B2i32(uint32(bs) < 9)
	goto bY
bZ:
	if bt != 0 {
		au = bt
		goto k
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+93)))
	fw = base.B2i32(fv != 1)
	if fv != 1 {
		au = fw
		goto k
	}
	da = fw
	goto b0
b1:
	m.StepsLeft = c - 1
	lu = Fn1453(m, b, B)
	a = m.M
	c = m.StepsLeft
	lv = m.G1
	if lv == 1 {
		g = b
		h = B
		i = da
		j = L
		k = K
		o = q
		p = f
		l = 20
		goto a
	}
	db = lu
	goto b2
b3:
	fx = lw
	goto b4
b5:
	ly = m.G1
	if ly == 2 {
		goto gf
	}
	av = B
	dK = 0
gg:
	lE = m.G1
	if lE == 2 {
		goto gh
	}
	dc = 0
gi:
	lL = m.G1
	fz = 0
	if base.B2i32(lL == fz)|base.B2i32(dc == fz) != 0 {
		goto gj
	}
	aG = dK
gk:
	lN = m.G1
	if lN == 0 {
		goto gl
	}
	dd = av
gm:
	lQ = m.G1
	if base.B2i32(lQ == 0)|base.B2i32(dc == 1) != 0 {
		goto gn
	}
gp:
	lS = m.G1
	if lS == 0 {
		goto gq
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	l4 = m.G1
	if l4 == 1 {
		g = b
		h = B
		i = au
		j = L
		k = K
		o = q
		p = f
		l = 21
		goto a
	}
	s = hr
	goto b6
gf:
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB - 12
	lC = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(lC)))
	lD = *(*int32)(unsafe.Add(a, uint32(fy)))
	qi = *(*int64)(unsafe.Add(a, uint32(fy)+4))
	av = lD
	dK = qi
	goto gg
t:
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = fC
	lV = m.G2
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = lX + 4
	lY = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fB
	*(*int64)(unsafe.Add(a, uint32(fD)+4)) = hq
	lZ = m.G2
	l2 = m.G2
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l3 + 12
	hr = 0
	goto s
gh:
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH - 4
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	dc = lK
	goto gi
gj:
	m.StepsLeft = c - 1
	qj = Fn3265(m, av, 16858487)
	a = m.M
	c = m.StepsLeft
	lM = m.G1
	if lM == 1 {
		fB = av
		hq = dK
		fC = 0
		goto t
	}
	aG = qj
	goto gk
gl:
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	if lO&32 != 0 {
		goto gr
	}
	if 9223372036854775808 < uint64(aG) {
		goto gs
	}
	hp = 0 - aG
gt:
	hr = hp
	goto s
gs:
	lP = *(*int32)(unsafe.Add(a, _consts[5]))
	dd = lP
	goto gm
gr:
	hp = aG
	goto gt
gn:
	m.StepsLeft = c - 1
	Fn3962(m, dd, 16858464, 0)
	a = m.M
	c = m.StepsLeft
	fA = 1
	lR = m.G1
	if lR == fA {
		fB = dd
		hq = aG
		fC = fA
		goto t
	}
	goto gp
gq:
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	bu = B
	goto b8
b9:
	if bu != 0 {
		fM = bu
		dg = au
		dh = L
		ay = K
		goto cq
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = l8
	bv = l7
	Y = base.I32_wrap_i64(s)
	aw = base.B2i32(127 < uint64(s))
	goto ca
cb:
	if aw != 0 {
		ax = X
		df = bv
		goto ci
	}
	bw = base.B2i32(X != bv)
	goto cc
cd:
	fE = ma
	goto ce
cf:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(e == 22) != 0 {
		goto gu
	}
gv:
	md = m.G1
	if md != 0 {
		goto gw
	}
	me = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fF = me
gx:
	bx = fF
	goto cg
gu:
	de = 1
	m.StepsLeft = c - 1
	Fn1421(m, b, 0, de, de)
	a = m.M
	c = m.StepsLeft
	mc = m.G1
	if mc == de {
		g = b
		h = X
		i = bw
		j = Y
		k = aw
		o = s
		p = f
		l = 22
		goto a
	}
	goto gv
gw:
	fF = X
	goto gx
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bx + 1
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(Y)
	goto b
cj:
	by = df
	goto ck
cl:
	fH = mg
	goto cm
cn:
	mi = m.G1
	if base.B2i32(mi == 0)|base.B2i32(e == 23) != 0 {
		goto gy
	}
gz:
	mk = m.G1
	if mk != 0 {
		goto gA
	}
	ml = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fJ = ml
gB:
	bz = fJ
	goto co
gy:
	fI = 1
	m.StepsLeft = c - 1
	Fn1421(m, b, 0, 2, fI)
	a = m.M
	c = m.StepsLeft
	mj = m.G1
	if mj == fI {
		g = b
		h = ax
		i = by
		j = Y
		k = aw
		o = s
		p = f
		l = 23
		goto a
	}
	goto gz
gA:
	fJ = ax
	goto gB
cp:
	fK = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bz + fK
	mn = 204
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(mn)
	fL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fL + fK
	*(*uint8)(unsafe.Add(a, uint32(fL))) = uint8(Y)
	goto b
cr:
	bA = fM
	goto cs
ct:
	if bA != 0 {
		fU = bA
		dj = dg
		dk = dh
		goto cA
	}
	mq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bB = base.I32_wrap_i64(s)
	bC = base.B2i32(2 < uint32(mq-fN))
	di = fN
	goto cu
cv:
	fO = mr
	goto cw
cx:
	ms = m.G1
	if base.B2i32(ms == 0)|base.B2i32(e == 24) != 0 {
		goto gC
	}
gD:
	goto cy
gC:
	fP = 1
	m.StepsLeft = c - 1
	Fn1421(m, b, 0, 3, fP)
	a = m.M
	c = m.StepsLeft
	mt = m.G1
	if mt == fP {
		g = b
		h = bB
		i = bC
		j = di
		k = ay
		o = s
		p = f
		l = 24
		goto a
	}
	goto gD
cz:
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fQ + 1
	mv = 205
	*(*uint8)(unsafe.Add(a, uint32(fQ))) = uint8(mv)
	mw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fR = 65535
	fS = bB & fR
	fT = 8
	mx = (fS<<(uint(fT)%32) | int32(uint32(fS)>>(uint(fT)%32))) & fR
	*(*uint16)(unsafe.Add(a, uint32(mw))) = uint16(mx)
	my = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = my + 2
	goto b
cB:
	bD = fU
	goto cC
cD:
	if bD != 0 {
		f0 = bD
		f1 = dj
		dm = dk
		goto cK
	}
	mB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = base.I32_wrap_i64(s)
	bE = base.B2i32(4 < uint32(mB-fV))
	dl = fV
	goto cE
cF:
	fW = mC
	goto cG
cH:
	mD = m.G1
	if base.B2i32(mD == 0)|base.B2i32(e == 25) != 0 {
		goto gE
	}
gF:
	goto cI
gE:
	fX = 1
	m.StepsLeft = c - 1
	Fn1421(m, b, 0, 5, fX)
	a = m.M
	c = m.StepsLeft
	mE = m.G1
	if mE == fX {
		g = b
		h = az
		i = bE
		j = dl
		k = ay
		o = s
		p = f
		l = 25
		goto a
	}
	goto gF
cJ:
	fY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fY + 1
	mG = 206
	*(*uint8)(unsafe.Add(a, uint32(fY))) = uint8(mG)
	mH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fZ = 16711935
	*(*int32)(unsafe.Add(a, uint32(mH))) = base.I32_rotr(az, int32(24))&fZ | base.I32_rotr(az&fZ, int32(8))
	mI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = mI + 4
	goto b
cL:
	mK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bF = f2
	bG = base.B2i32(8 < uint32(mK-f2))
	goto cM
cN:
	f3 = mL
	goto cO
cP:
	mM = m.G1
	if base.B2i32(mM == 0)|base.B2i32(e == 26) != 0 {
		goto gG
	}
gH:
	mO = m.G1
	if mO != 0 {
		goto gI
	}
	mP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f5 = mP
gJ:
	bH = f5
	goto cQ
gG:
	f4 = 1
	m.StepsLeft = c - 1
	Fn1421(m, b, 0, 9, f4)
	a = m.M
	c = m.StepsLeft
	mN = m.G1
	if mN == f4 {
		g = b
		h = bF
		i = bG
		j = dm
		k = ay
		o = s
		p = f
		l = 26
		goto a
	}
	goto gH
gI:
	f5 = bF
	goto gJ
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bH + 1
	mR = 207
	*(*uint8)(unsafe.Add(a, uint32(bH))) = uint8(mR)
	mS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hs = 40
	ht = 65280
	hu = 56
	hv = 8
	hw = 4278190080
	hx = 24
	hy = 16711680
	*(*int64)(unsafe.Add(a, uint32(mS))) = int64(uint64(s)>>(uint(hs)%64))&ht | int64(uint64(s)>>(uint(hu)%64)) | (int64(uint64(s)>>(uint(hv)%64))&hw | int64(uint64(s)>>(uint(hx)%64))&hy) | (s&hy<<(uint(hx)%64) | s&hw<<(uint(hv)%64) | (s&ht<<(uint(hs)%64) | s<<(uint(hu)%64)))
	mT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = mT + 8
	goto b
cT:
	mV = *(*int32)(unsafe.Add(a, uint32(C)+28))
	f7 = base.B2i32(mV == 0)
	bI = base.B2i32(uint32(f7+dn) < 9)
	N = f7
	goto cU
cV:
	if bI != 0 {
		O = bI
		goto l
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+93)))
	f9 = base.B2i32(f8 != 1)
	if f8 != 1 {
		O = f9
		goto l
	}
	do = f9
	goto cW
cX:
	m.StepsLeft = c - 1
	mY = Fn1453(m, b, Z)
	a = m.M
	c = m.StepsLeft
	mZ = m.G1
	if mZ == 1 {
		g = b
		h = Z
		i = do
		j = N
		k = x
		o = cq
		p = f
		l = 27
		goto a
	}
	dp = mY
	goto cY
cZ:
	ga = m0
	goto c0
c1:
	m2 = m.G1
	if m2 == 2 {
		goto gK
	}
	aA = Z
	dL = 0
gL:
	m8 = m.G1
	if m8 == 2 {
		goto gM
	}
	dq = 0
gN:
	nf = m.G1
	gc = 0
	if base.B2i32(nf == gc)|base.B2i32(dq == gc) != 0 {
		goto gO
	}
	ad = dL
gP:
	nh = m.G1
	if nh == 0 {
		goto gQ
	}
	dr = aA
gR:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(dq == 1) != 0 {
		goto gS
	}
gT:
	nm = m.G1
	if nm == 0 {
		goto gU
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	nw = m.G1
	if nw == 1 {
		g = b
		h = Z
		i = O
		j = N
		k = x
		o = cq
		p = f
		l = 28
		goto a
	}
	n = hB
	goto c2
gK:
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 - 12
	m6 = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(m6)))
	m7 = *(*int32)(unsafe.Add(a, uint32(gb)))
	qk = *(*int64)(unsafe.Add(a, uint32(gb)+4))
	aA = m7
	dL = qk
	goto gL
v:
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(no))) = gf
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr + 4
	ns = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = ge
	*(*int64)(unsafe.Add(a, uint32(gg)+4)) = hA
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv + 12
	hB = 0
	goto u
gM:
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb - 4
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	dq = ne
	goto gN
gO:
	m.StepsLeft = c - 1
	ql = Fn3265(m, aA, 16858496)
	a = m.M
	c = m.StepsLeft
	ng = m.G1
	if ng == 1 {
		ge = aA
		hA = dL
		gf = 0
		goto v
	}
	ad = ql
	goto gP
gQ:
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+1)))
	if ni&32 != 0 {
		goto gV
	}
	if 9223372036854775808 < uint64(ad) {
		goto w
	}
	hz = 0 - ad
gW:
	hB = hz
	goto u
w:
	nj = *(*int32)(unsafe.Add(a, _consts[5]))
	dr = nj
	goto gR
gV:
	if 0 <= ad {
		hz = ad
		goto gW
	}
	goto w
gS:
	m.StepsLeft = c - 1
	Fn3962(m, dr, 16976796, 0)
	a = m.M
	c = m.StepsLeft
	gd = 1
	nl = m.G1
	if nl == gd {
		ge = dr
		hA = ad
		gf = gd
		goto v
	}
	goto gT
gU:
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	bJ = Z
	goto c4
c5:
	if bJ != 0 {
		gI = bJ
		dv = O
		dw = N
		goto dG
	}
	bK = base.B2i32(18446744073709518847 < uint64(n))
	goto c6
c7:
	if bK != 0 {
		gt = bK
		gu = O
		gv = N
		goto do
	}
	bL = base.B2i32(18446744071562067967 < uint64(n))
	goto c8
c9:
	if bL != 0 {
		gl = bL
		gm = O
		goto dg
	}
	nB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bM = gh
	bN = base.B2i32(8 < uint32(nB-gh))
	goto da
db:
	gi = nC
	goto dc
dd:
	nD = m.G1
	if base.B2i32(nD == 0)|base.B2i32(e == 29) != 0 {
		goto gX
	}
gY:
	nF = m.G1
	if nF != 0 {
		goto gZ
	}
	nG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gk = nG
g0:
	bO = gk
	goto de
gX:
	gj = 1
	m.StepsLeft = c - 1
	Fn1421(m, b, 0, 9, gj)
	a = m.M
	c = m.StepsLeft
	nE = m.G1
	if nE == gj {
		g = b
		h = bM
		i = bN
		j = N
		k = x
		o = n
		p = f
		l = 29
		goto a
	}
	goto gY
gZ:
	gk = bM
	goto g0
df:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bO + 1
	nI = 211
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(nI)
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hC = 40
	hD = 65280
	hE = 56
	hF = 8
	hG = 4278190080
	hH = 24
	hI = 16711680
	*(*int64)(unsafe.Add(a, uint32(nJ))) = int64(uint64(n)>>(uint(hC)%64))&hD | int64(uint64(n)>>(uint(hE)%64)) | (int64(uint64(n)>>(uint(hF)%64))&hG | int64(uint64(n)>>(uint(hH)%64))&hI) | (n&hI<<(uint(hH)%64) | n&hG<<(uint(hF)%64) | (n&hD<<(uint(hC)%64) | n<<(uint(hE)%64)))
	nK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = nK + 8
	goto b
dh:
	nM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aB = base.I32_wrap_i64(n)
	bP = base.B2i32(4 < uint32(nM-gn))
	ds = gn
	goto di
dj:
	gp = nN
	goto dk
dl:
	nO = m.G1
	if base.B2i32(nO == 0)|base.B2i32(e == 30) != 0 {
		goto g1
	}
g2:
	goto dm
g1:
	gq = 1
	m.StepsLeft = c - 1
	Fn1421(m, b, 0, 5, gq)
	a = m.M
	c = m.StepsLeft
	nP = m.G1
	if nP == gq {
		g = b
		h = aB
		i = bP
		j = ds
		k = x
		o = n
		p = f
		l = 30
		goto a
	}
	goto g2
dn:
	gr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gr + 1
	nR = 210
	*(*uint8)(unsafe.Add(a, uint32(gr))) = uint8(nR)
	nS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gs = 16711935
	*(*int32)(unsafe.Add(a, uint32(nS))) = base.I32_rotr(aB, int32(24))&gs | base.I32_rotr(aB&gs, int32(8))
	nT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = nT + 4
	goto b
dp:
	nV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dt = gw
	bQ = nV - gw
	bR = base.B2i32(18446744073709551487 < uint64(n))
	goto dq
dr:
	if bR != 0 {
		bU = dt
		du = bQ
		goto dy
	}
	bS = base.I32_wrap_i64(n)
	bT = base.B2i32(2 < uint32(bQ))
	goto ds
dt:
	gx = nX
	goto du
dv:
	nY = m.G1
	if base.B2i32(nY == 0)|base.B2i32(e == 31) != 0 {
		goto g3
	}
g4:
	goto dw
g3:
	gy = 1
	m.StepsLeft = c - 1
	Fn1421(m, b, 0, 3, gy)
	a = m.M
	c = m.StepsLeft
	nZ = m.G1
	if nZ == gy {
		g = b
		h = bS
		i = bT
		j = bR
		k = x
		o = n
		p = f
		l = 31
		goto a
	}
	goto g4
dx:
	gz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gz + 1
	n1 = 209
	*(*uint8)(unsafe.Add(a, uint32(gz))) = uint8(n1)
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gA = 65535
	gB = bS & gA
	gC = 8
	n3 = (gB<<(uint(gC)%32) | int32(uint32(gB)>>(uint(gC)%32))) & gA
	*(*uint16)(unsafe.Add(a, uint32(n2))) = uint16(n3)
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n4 + 2
	goto b
dz:
	bV = base.B2i32(1 < uint32(du))
	bW = base.I32_wrap_i64(n)
	goto dA
dB:
	gD = n6
	goto dC
dD:
	n7 = m.G1
	if base.B2i32(n7 == 0)|base.B2i32(e == 32) != 0 {
		goto g5
	}
g6:
	n9 = m.G1
	if n9 != 0 {
		goto g7
	}
	oa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gF = oa
g8:
	bX = gF
	goto dE
g5:
	gE = 1
	m.StepsLeft = c - 1
	Fn1421(m, b, 0, 2, gE)
	a = m.M
	c = m.StepsLeft
	n8 = m.G1
	if n8 == gE {
		g = b
		h = bU
		i = bV
		j = bW
		k = x
		o = n
		p = f
		l = 32
		goto a
	}
	goto g6
g7:
	gF = bU
	goto g8
dF:
	gG = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bX + gG
	oc = 208
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(oc)
	gH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gH + gG
	*(*uint8)(unsafe.Add(a, uint32(gH))) = uint8(bW)
	goto b
dH:
	bY = gI
	goto dI
dJ:
	if bY != 0 {
		gM = bY
		dy = dv
		dz = dw
		goto dQ
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	of = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bZ = gJ
	b0 = base.I32_wrap_i64(n)
	b1 = base.B2i32(gJ != of)
	goto dK
dL:
	gK = og
	goto dM
dN:
	oh = m.G1
	if base.B2i32(oh == 0)|base.B2i32(e == 33) != 0 {
		goto g9
	}
ha:
	oj = m.G1
	if oj != 0 {
		goto hb
	}
	ok = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gL = ok
hc:
	b2 = gL
	goto dO
g9:
	dx = 1
	m.StepsLeft = c - 1
	Fn1421(m, b, 0, dx, dx)
	a = m.M
	c = m.StepsLeft
	oi = m.G1
	if oi == dx {
		g = b
		h = bZ
		i = b0
		j = b1
		k = x
		o = n
		p = f
		l = 33
		goto a
	}
	goto ha
hb:
	gL = bZ
	goto hc
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b2 + 1
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(b0)
	goto b
dR:
	b3 = gM
	goto dS
dT:
	if b3 != 0 {
		g0 = b3
		dC = dy
		cb = dz
		goto ea
	}
	oo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aC = gN
	b4 = oo - gN
	b5 = base.B2i32(255 < uint64(n))
	goto dU
dV:
	if b5 != 0 {
		gT = aC
		dA = b4
		dB = b5
		goto d2
	}
	b6 = base.B2i32(1 < uint32(b4))
	b7 = base.I32_wrap_i64(n)
	goto dW
dX:
	gO = oq
	goto dY
dZ:
	or = m.G1
	if base.B2i32(or == 0)|base.B2i32(e == 34) != 0 {
		goto hd
	}
he:
	ot = m.G1
	if ot != 0 {
		goto hf
	}
	ou = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gQ = ou
hg:
	b8 = gQ
	goto d0
hd:
	gP = 1
	m.StepsLeft = c - 1
	Fn1421(m, b, 0, 2, gP)
	a = m.M
	c = m.StepsLeft
	os = m.G1
	if os == gP {
		g = b
		h = aC
		i = b6
		j = b7
		k = x
		o = n
		p = f
		l = 34
		goto a
	}
	goto he
hf:
	gQ = aC
	goto hg
d1:
	gR = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b8 + gR
	ow = 204
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(ow)
	gS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gS + gR
	*(*uint8)(unsafe.Add(a, uint32(gS))) = uint8(b7)
	goto b
d3:
	b9 = base.I32_wrap_i64(n)
	ca = base.B2i32(2 < uint32(dA))
	goto d4
d5:
	gU = oy
	goto d6
d7:
	oz = m.G1
	if base.B2i32(oz == 0)|base.B2i32(e == 35) != 0 {
		goto hh
	}
hi:
	goto d8
hh:
	gV = 1
	m.StepsLeft = c - 1
	Fn1421(m, b, 0, 3, gV)
	a = m.M
	c = m.StepsLeft
	oA = m.G1
	if oA == gV {
		g = b
		h = b9
		i = ca
		j = dB
		k = x
		o = n
		p = f
		l = 35
		goto a
	}
	goto hi
d9:
	gW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gW + 1
	oC = 205
	*(*uint8)(unsafe.Add(a, uint32(gW))) = uint8(oC)
	oD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gX = 65535
	gY = b9 & gX
	gZ = 8
	oE = (gY<<(uint(gZ)%32) | int32(uint32(gY)>>(uint(gZ)%32))) & gX
	*(*uint16)(unsafe.Add(a, uint32(oD))) = uint16(oE)
	oF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = oF + 2
	goto b
eb:
	cc = g0
	goto ec
ed:
	if cc != 0 {
		g5 = cc
		g6 = dC
		goto ek
	}
	oI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aD = base.I32_wrap_i64(n)
	cd = base.B2i32(4 < uint32(oI-oJ))
	goto ee
ef:
	g1 = oK
	goto eg
eh:
	oL = m.G1
	if base.B2i32(oL == 0)|base.B2i32(e == 36) != 0 {
		goto hj
	}
hk:
	goto ei
hj:
	g2 = 1
	m.StepsLeft = c - 1
	Fn1421(m, b, 0, 5, g2)
	a = m.M
	c = m.StepsLeft
	oM = m.G1
	if oM == g2 {
		g = b
		h = aD
		i = cd
		j = cb
		k = x
		o = n
		p = f
		l = 36
		goto a
	}
	goto hk
ej:
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g3 + 1
	oO = 206
	*(*uint8)(unsafe.Add(a, uint32(g3))) = uint8(oO)
	oP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g4 = 16711935
	*(*int32)(unsafe.Add(a, uint32(oP))) = base.I32_rotr(aD, int32(24))&g4 | base.I32_rotr(aD&g4, int32(8))
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = oQ + 4
	goto b
el:
	oS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ce = g7
	cf = base.B2i32(8 < uint32(oS-g7))
	goto em
en:
	g8 = oT
	goto eo
ep:
	oU = m.G1
	if base.B2i32(oU == 0)|base.B2i32(e == 37) != 0 {
		goto hl
	}
hm:
	oW = m.G1
	if oW != 0 {
		goto hn
	}
	oX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ha = oX
ho:
	cg = ha
	goto eq
hl:
	g9 = 1
	m.StepsLeft = c - 1
	Fn1421(m, b, 0, 9, g9)
	a = m.M
	c = m.StepsLeft
	oV = m.G1
	if oV == g9 {
		g = b
		h = ce
		i = cf
		j = cb
		k = x
		o = n
		p = f
		l = 37
		goto a
	}
	goto hm
hn:
	ha = ce
	goto ho
er:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cg + 1
	oZ = 207
	*(*uint8)(unsafe.Add(a, uint32(cg))) = uint8(oZ)
	o0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hJ = 40
	hK = 65280
	hL = 56
	hM = 8
	hN = 4278190080
	hO = 24
	hP = 16711680
	*(*int64)(unsafe.Add(a, uint32(o0))) = int64(uint64(n)>>(uint(hJ)%64))&hK | int64(uint64(n)>>(uint(hL)%64)) | (int64(uint64(n)>>(uint(hM)%64))&hN | int64(uint64(n)>>(uint(hO)%64))&hP) | (n&hP<<(uint(hO)%64) | n&hN<<(uint(hM)%64) | (n&hK<<(uint(hJ)%64) | n<<(uint(hL)%64)))
	o1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o1 + 8
	goto b
et:
	hb = 0
	o3 = m.G1
	if o3 == 2 {
		goto hp
	}
	w = ch
	hc = hb
	Q = float64(0)
hq:
	pa = m.G1
	if pa == 2 {
		goto hr
	}
	aa = hb
hs:
	ph = m.G1
	if ph != 0 {
		goto ht
	}
	dF = base.B2i32(w == 0)
hu:
	pi = m.G1
	if pi == 0 {
		goto hv
	}
	dG = dF
hw:
	pk = m.G1
	hf = 0
	if base.B2i32(pk == hf)|base.B2i32(aa == hf) != 0 {
		goto hx
	}
hy:
	pm = m.G1
	if pm == 0 {
		goto hz
	}
	hg = dG
hA:
	pn = m.G1
	if pn == 0 {
		goto hB
	}
	ab = hg
hC:
	pp = m.G1
	if pp == 0 {
		goto hD
	}
hE:
	pq = m.G1
	if base.B2i32(pq == 0)|base.B2i32(aa == 1) != 0 {
		goto hF
	}
	dM = Q
hG:
	ps = m.G1
	if ps == 0 {
		goto hH
	}
	dN = dM
hI:
	pt = m.G1
	if base.B2i32(pt == 0)|base.B2i32(aa == 2) != 0 {
		goto hJ
	}
	dO = dN
hK:
	pv = m.G1
	if pv == 0 {
		goto hL
	}
	dP = dO
hM:
	pw = m.G1
	if base.B2i32(pw == 0)|base.B2i32(aa == 3) != 0 {
		goto hN
	}
hO:
	py = m.G1
	if py == 0 {
		goto hP
	}
	hX = dP
hQ:
	pz = m.G1
	if base.B2i32(pz == 0)|base.B2i32(aa == 4) != 0 {
		goto hR
	}
	hj = w
hS:
	pC = m.G1
	if pC == 0 {
		goto hT
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	pM = m.G1
	if pM == 1 {
		g = A
		h = ch
		i = dD
		j = ci
		k = cj
		o = cr
		p = f
		l = 38
		goto a
	}
	ct = ae
	goto eu
hp:
	o4 = m.G2
	o5 = m.G2
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	*(*int32)(unsafe.Add(a, uint32(o4))) = o6 - 16
	o7 = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(o7)))
	o8 = *(*int32)(unsafe.Add(a, uint32(dE)))
	o9 = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	qn = *(*float64)(unsafe.Add(a, uint32(dE)+8))
	w = o8
	hc = o9
	Q = qn
	goto hq
d:
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(pE))) = aF
	pF = m.G2
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = pH + 4
	pI = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = w
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = aE
	*(*float64)(unsafe.Add(a, uint32(dH)+8)) = aH
	pJ = m.G2
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pL + 16
	ae = float64(0)
	goto c
hr:
	pb = m.G2
	pc = m.G2
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	*(*int32)(unsafe.Add(a, uint32(pb))) = pd - 4
	pe = m.G2
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	aa = pg
	goto hs
ht:
	dF = hc
	goto hu
hv:
	if dF == 0 {
		goto hU
	}
hV:
	hd = 0
	he = base.B2i32(w&1 == hd)
	if he == hd {
		goto hW
	}
	dG = he
	goto hw
hU:
	pj = base.B2i32(w&3 == 0)
	if w&3 == 0 {
		hg = pj
		goto hA
	}
	goto hV
hW:
	ae = base.F64_convert_i32_s(w >> 1)
	goto c
hx:
	m.StepsLeft = c - 1
	Fn4005(m, w, 16798824)
	a = m.M
	c = m.StepsLeft
	pl = m.G1
	if pl == 1 {
		aE = dG
		aH = Q
		aF = 0
		goto d
	}
	goto hy
hz:
	base.Wasm_trap_unreachable()
	for {
	}
hB:
	po = *(*int32)(unsafe.Add(a, uint32(w)))
	ab = po&31 - 4
	goto hC
hD:
	switch ab {
	case 0:
		goto hX
	case 1:
		dP = Q
		goto hM
	default:
		hX = Q
		goto hQ
	case 6:
	case 11:
		dN = Q
		goto hI
	}
	goto hE
hX:
	qo = *(*float64)(unsafe.Add(a, uint32(w+12)))
	ae = qo
	goto c
hF:
	m.StepsLeft = c - 1
	qp = Fn3269(m, w)
	a = m.M
	c = m.StepsLeft
	hh = 1
	pr = m.G1
	if pr == hh {
		aE = ab
		aH = Q
		aF = hh
		goto d
	}
	dM = qp
	goto hG
hH:
	ae = dM
	goto c
hJ:
	m.StepsLeft = c - 1
	qq = Fn6084(m, w)
	a = m.M
	c = m.StepsLeft
	pu = m.G1
	if pu == 1 {
		aE = ab
		aH = dN
		aF = 2
		goto d
	}
	dO = qq
	goto hK
hL:
	ae = dO
	goto c
hN:
	m.StepsLeft = c - 1
	Fn4005(m, w, 16798824)
	a = m.M
	c = m.StepsLeft
	px = m.G1
	if px == 1 {
		aE = ab
		aH = dP
		aF = 3
		goto d
	}
	goto hO
hP:
	base.Wasm_trap_unreachable()
	for {
	}
hR:
	hi = 4
	m.StepsLeft = c - 1
	pA = Fn6063(m, w, hi, 16798824, 3505)
	a = m.M
	c = m.StepsLeft
	pB = m.G1
	if pB == 1 {
		aE = ab
		aH = hX
		aF = hi
		goto d
	}
	hj = pA
	goto hS
hT:
	qr = *(*float64)(unsafe.Add(a, uint32(hj+12)))
	ae = qr
	goto c
ev:
	pO = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ck = hk
	cl = base.B2i32(8 < uint32(pO-hk))
	goto ew
ex:
	hl = pP
	goto ey
ez:
	pQ = m.G1
	if base.B2i32(pQ == 0)|base.B2i32(e == 39) != 0 {
		goto hY
	}
hZ:
	pS = m.G1
	if pS != 0 {
		goto h0
	}
	pT = *(*int32)(unsafe.Add(a, uint32(A)+12))
	hn = pT
h1:
	cm = hn
	goto eA
hY:
	hm = 1
	m.StepsLeft = c - 1
	Fn1421(m, A, 0, 9, hm)
	a = m.M
	c = m.StepsLeft
	pR = m.G1
	if pR == hm {
		g = A
		h = ck
		i = cl
		j = ci
		k = cj
		o = cr
		p = ct
		l = 39
		goto a
	}
	goto hZ
h0:
	hn = ck
	goto h1
eB:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = cm + 1
	pV = 203
	*(*uint8)(unsafe.Add(a, uint32(cm))) = uint8(pV)
	J = base.I64_reinterpret_f64(ct)
	hQ = 56
	pW = *(*int32)(unsafe.Add(a, uint32(A)+12))
	hR = 40
	hS = 65280
	hT = 8
	hU = 4278190080
	hV = 24
	hW = 16711680
	*(*int64)(unsafe.Add(a, uint32(pW))) = int64(uint64(J)>>(uint(hR)%64))&hS | int64(uint64(J)>>(uint(hQ)%64)) | (int64(uint64(J)>>(uint(hT)%64))&hU | int64(uint64(J)>>(uint(hV)%64))&hW) | (J&hW<<(uint(hV)%64) | J&hU<<(uint(hT)%64) | (J<<(uint(hQ)%64) | J&hS<<(uint(hR)%64)))
	pX = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = pX + 8
	goto b
eC:
	m.StepsLeft = c - 1
	pZ = Fn1453(m, P, ac)
	a = m.M
	c = m.StepsLeft
	p0 = m.G1
	if p0 == 1 {
		g = P
		h = ac
		i = cn
		j = co
		k = cp
		o = cs
		p = cu
		l = 40
		goto a
	}
	dI = pZ
	goto eD
eE:
	if dI != 0 {
		goto b
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(P)+80))
	p3 = *(*int32)(unsafe.Add(a, uint32(P)+84))
	*(*int32)(unsafe.Add(a, uint32(C))) = p3
	dJ = p2
	goto eF
eG:
	ho = 1
	m.StepsLeft = c - 1
	p5 = Fn8594(m, ac, dJ, ho, C)
	a = m.M
	c = m.StepsLeft
	p6 = m.G1
	if p6 == ho {
		g = P
		h = ac
		i = dJ
		j = co
		k = cp
		o = cs
		p = cu
		l = 41
		goto a
	}
	goto b
eH:
	m.G0 = C + 32
	goto eI
}
func Fn2600(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, lm, ln, lo, lp, lq, V, lr, ls, lt, lu, lv, lw, lx, ly, lz int32
	var lA, lB, lC, lD, z, hg, bR, hh, hi, hj, hk, hl, e8, Y, Q, v int32
	var cQ, lE, lF, lG, lH, lI, lJ, lK, w, lL, lM, bS, lN, lO, aZ, hm int32
	var e9, c, aO, bT, d, a0, lP, bU, hn, lQ, lR, ho, fa, fb, fc, fd int32
	var lS, hp, hq, lT, lU, hr, aP, bV, ag, lV, hs, aF, cR, lW, cS, cT int32
	var lX, ht, hu, lY, fe, ff, fg, fh, lZ, fi, l3, l4, hv, bW, ah, Z int32
	var l5, hw, l6, cU, x, l7, fj, l8, l9, cV, cW, ma, hx, mb, mc, hy int32
	var md, me, mf, bX, fk, R, mg, hz, mh, mi, mj, fl, mk, hA, hB, ml int32
	var hC, bY, hD, fm, cX, fn, fo, fp, cY, hE, cZ, c0, hF, a1, c1, mm int32
	var mn, mo, a2, mp, mq, al, mr, ms, mt, ax, mu, c2, mv, mw, mx, hG int32
	var hH, hI, hJ, fq, c3, my, hK, hL, hM, hN, hO, hP, hQ, mz, c4, c5 int32
	var bZ, b0, mA, mB, mC, mD, c6, mE, hR, mF, mG, mH, mI, mJ, mK, b1 int32
	var mL, mM, mN, mO, mP, b2, hS, hT, hU, hV, mQ, mR, mS, mT, mU, mV int32
	var mW, hW, mX, fr, mY, hX, hY, hZ, h0, h1, c7, mZ, h2, h3, c8, aG int32
	var c9, m0, m1, m2, fs, m3, m4, da, ft, m5, h4, m6, h5, m7, h6, m8 int32
	var h7, m9, na, nb, nc, nd, ne, b3, nf, ng, nh, ni, nj, fu, h8, h9 int32
	var fv, nk, fw, ia, nl, db, fx, dc, dd, nm, nn, no, ib, ic, de, fy int32
	var b4, df, dg, np, id, ie, fz, b5, B, nq, a3, b6, a4, fA, b7, dh int32
	var fB, fC, ig, nr, b8, di, fD, fE, fF, ih, ns, ii, ij, ik, fG, il int32
	var im, in, io, a5, b9, ca, dj, A, cb, cc, nt, ip, nu, nv, nw, aH int32
	var nx, cd, ce, ny, nz, iq, nA, nB, nC, fH, nD, ai, nE, ir, nF, nG int32
	var is, it, nH, iu, dk, fI, nI, nJ, nK, iv, iw, dl, nL, nM, ix, dm int32
	var a6, nN, nO, fJ, nP, nQ, nR, dn, aI, S, aJ, aK, aa, nS, nT, nU int32
	var cf, nV, iy, iz, nW, nX, fK, nY, do, iA, dp, fL, nZ, n0, n1, iB int32
	var dq, n2, cg, n3, iC, fM, iD, iE, a7, ay, n4, n5, n6, dr, az, n7 int32
	var iF, n8, n9, iG, oa, ob, ds, oc, od, dt, oe, of, og, fN, oh, oi int32
	var oj, ok, ol, iH, iI, iJ, fO, om, on, du, oo, op, oq, aQ, iK, iL int32
	var or, os, iM, iN, iO, iP, ot, ou, dv, dw, ch, dx, ov, ow, ox, aR int32
	var oy, oz, oA, dy, oB, dz, oC, iQ, dA, oD, fP, a8, iR, iS, iT, iU int32
	var fQ, iV, iW, iX, fR, iY, iZ, oE, ci, fS, i0, fT, a9, oF, oG, oH int32
	var aA, oI, oJ, i1, fU, oK, cj, ck, oL, oM, fV, oN, oO, oP, oQ, oR int32
	var dB, oS, oT, oU, oV, fW, fX, cl, i2, oW, oX, oY, oZ, o0, o1, o2 int32
	var i3, o3, o4, fY, fZ, o5, i4, o6, o7, i5, o8, o9, pa, pb, pc, pd int32
	var pe, dC, pf, pg, ph, i6, pi, f0, pj, i7, f1, f2, pk, pl, dD, f3 int32
	var dE, dF, dG, dH, dI, dJ, pm, dK, pn, i8, po, pp, pq, pr, ps, dL int32
	var pt, pu, pv, pw, f4, f5, cm, i9, px, py, pz, pA, pB, pC, pD, ja int32
	var pE, pF, f6, f7, pG, jb, pH, pI, jc, pJ, pK, pL, pM, pN, pO, pP int32
	var dM, pQ, pR, pS, jd, pT, f8, pU, dN, dO, dP, dQ, dR, cn, dS, dT int32
	var pV, pW, je, pX, pY, pZ, p0, p1, dU, p2, p3, p4, p5, f9, ga, co int32
	var jf, p6, p7, p8, p9, qa, qb, qc, jg, qd, qe, gb, gc, qf, jh, qg int32
	var qh, ji, qi, qj, qk, ql, qm, qn, qo, dV, qp, qq, qr, jj, qs, jk int32
	var gd, dW, jl, ge, gf, gg, gh, gi, qt, ba, gj, gk, ad, aj, gl, bb int32
	var aS, cp, bc, cq, cr, dX, bd, qu, gm, jm, jn, dY, gn, dZ, qv, qw int32
	var qx, aL, qy, qz, cs, jo, jp, qA, d0, jq, jr, gp, gq, gr, gs, qB int32
	var gt, qC, qD, qE, qF, qG, d1, qH, qI, qJ, qK, gu, gv, ct, js, qL int32
	var qM, qN, qO, qP, qQ, qR, jt, qS, qT, gw, gx, qU, ju, qV, qW, jv int32
	var qX, qY, qZ, q0, q1, q2, q3, d2, q4, q5, q6, jw, q7, gy, q8, jx int32
	var d3, cu, d4, aT, q9, jy, d5, am, jz, ra, jA, rb, jB, rc, gz, jC int32
	var rd, re, jD, rf, rg, rh, gA, d6, jE, jF, d7, d8, jG, d9, ri, rj int32
	var gB, gC, rk, jH, jI, jJ, jK, jL, jM, jN, jO, F, gD, aU, e, gE int32
	var be, G, y, bf, C, aB, aM, H, D, rl, jP, ea, eb, rm, aV, rn int32
	var ro, rp, rq, rr, bg, ec, rs, rt, ed, ru, rv, rw, gF, rx, ry, jQ int32
	var rz, rA, jR, jS, jT, jU, gG, rB, rC, ee, rD, rE, gH, ef, bh, rF int32
	var rG, gI, eg, cv, jV, gJ, gK, eh, gL, jW, ei, rH, rI, rJ, jX, gM int32
	var ej, rK, rL, rM, jY, ek, gN, gO, jZ, j0, gP, el, rN, j1, rO, j2 int32
	var cw, em, en, eo, j3, j4, j5, j6, rP, j7, rQ, rR, j8, j9, rS, ep int32
	var eq, cx, cy, aW, bi, bj, rT, cz, rU, ka, rV, rW, er, rX, kb, kc int32
	var kd, rY, ke, cA, es, rZ, kf, kg, kh, bk, ki, bl, gQ, r0, r1, r2 int32
	var r3, et, r4, eu, cB, r5, r6, r7, ev, r8, kj, kk, gR, r9, kl, ew int32
	var km, kn, ko, kp, kq, kr, ks, kt, sa, sb, ex, I, cC, O, cD, T int32
	var U, sc, sd, se, ku, sf, kv, kw, sg, kx, cE, cF, ab, ky, kz, sh int32
	var si, sj, sk, gS, kA, kB, bm, sl, sm, sn, gT, so, sp, sq, ey, sr int32
	var kC, ss, st, gU, su, ez, kD, eA, gV, sv, sw, sx, kE, eB, sy, cG int32
	var sz, kF, gW, kG, kH, cH, cI, sA, kI, P, eC, sB, sC, sD, kJ, sE int32
	var kK, sF, cJ, sG, kL, sH, sI, sJ, sK, sL, eD, sM, sN, eE, sO, sP int32
	var sQ, gX, sR, sS, sT, sU, sV, kM, kN, kO, sW, sX, eF, sY, sZ, aX int32
	var s0, gY, s1, s2, s3, s4, s5, eG, s6, s7, s8, s9, gZ, g0, cK, kP int32
	var ta, tb, tc, td, te, tf, tg, kQ, th, ti, g1, g2, tj, kR, tk, tl int32
	var kS, tm, tn, to, tp, tq, tr, ts, eH, tt, tu, tv, kT, tw, g3, tx int32
	var kU, eI, ty, kV, eJ, tz, kW, tA, tB, tC, tD, tE, eK, tF, tG, tH int32
	var tI, g4, g5, cL, kX, tJ, tK, tL, tM, tN, tO, tP, kY, tQ, tR, g6 int32
	var g7, tS, kZ, tT, tU, k0, tV, tW, tX, tY, tZ, t0, t1, eL, t2, t3 int32
	var t4, k1, t5, k2, eM, g8, t6, eN, eO, eP, eQ, eR, eS, eT, cM, eU int32
	var eV, eW, eX, eY, eZ, t7, t8, k3, bn, aN, bo, bp, cN, bq, br, bs int32
	var bt, bu, bv, bw, bx, by, t9, k4, k5, ae, e0, an, J, k6, ao, ap int32
	var ak, aq, ar, as, at, au, av, ua, ub, cO, uc, k7, ud, ue, k8, uf int32
	var g9, K, bz, ug, uh, ui, uj, uk, ul, k9, la, e1, um, un, uo, cP int32
	var up, uq, e2, ur, us, e3, ut, uu, uv, ha, uw, ux, uy, uz, uA, lb int32
	var lc, ld, hb, uB, uC, e4, uD, uE, aC, bA, W, bB, bC, bD, bE, aD int32
	var bF, bG, bH, bI, bJ, bK, uF, uG, uH, le, bL, uI, bM, bN, hc, lf int32
	var uJ, lg, uK, ac, uL, f, g, h, i, j, k, l, n, o, p, q int32
	var r, s, t, uM, uN, uO, uP, uQ, uR, X, uS, uT, uU int32
	var uV, E, uW, uX, uY, lh, af, li, aE, lj, hd, lk, ll, he, aY, e5 int64
	var e6, hf, bO, L, e7, bP, aw, bQ, u int64
	_, _, _, _, _, _, _, _ = oi, ok, ry, rz, sS, sU, ux, uz
	N = 0
	lm = m.G1
	if lm == 2 {
		goto K
	}
	z = l0
	hg = l1
	bR = l2
	hh = N
	hi = N
	hj = N
	hk = N
	hl = N
	e8 = N
	Y = N
	Q = N
	v = N
	cQ = N
	E = 0
L:
	lE = m.G1
	if lE == 2 {
		goto M
	}
	w = N
N:
	lL = m.G1
	if lL == 0 {
		goto O
	}
	e9 = hg
	c = hh
	aO = hi
	bT = hj
	d = hk
	a0 = hl
P:
	lP = m.G1
	if lP == 0 {
		goto Q
	}
	fb = e9
	fc = bT
	fd = e8
R:
	lS = m.G1
	hp = 0
	if base.B2i32(lS == hp)|base.B2i32(w == hp) != 0 {
		goto S
	}
	hr = fb
T:
	aP = hr
	bV = fc
	ag = fd
k:
	lV = m.G1
	if lV == 0 {
		goto U
	}
	aF = bR
	cR = aO
V:
	lW = m.G1
	if lW == 0 {
		goto W
	}
	fg = cR
	fh = bV
X:
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(w == 1) != 0 {
		goto Y
	}
	hv = a0
Z:
	bW = fg
	ah = fh
	Z = hv
l:
	l5 = m.G1
	if l5 == 0 {
		goto aa
	}
	cU = aP
	x = cQ
ab:
	l7 = m.G1
	if l7 == 0 {
		goto ac
	}
	bX = cU
	fk = aF
	R = bW
ad:
	mg = m.G1
	if bX != 0 {
		goto ae
	}
	hz = 1
af:
	if hz != 0 {
		goto ag
	}
	hB = bX
ah:
	ml = m.G1
	if ml == 0 {
		goto ai
	}
	a1 = hB
	c1 = fk
aj:
	mm = m.G1
	if base.B2i32(mm == 0)|base.B2i32(w == 3) != 0 {
		goto ak
	}
	a2 = c1
al:
	mp = m.G1
	if mp == 0 {
		goto am
	}
	al = ag
an:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(w == 4) != 0 {
		goto ao
	}
	ax = ah
ap:
	mu = m.G1
	if mu != 0 {
		goto aq
	}
	c2 = base.B2i32(ax == 0)
ar:
	mv = m.G1
	if mv == 0 {
		goto as
	}
	c4 = c2
	c5 = a2
	bZ = Z
	b0 = Y
at:
	mA = m.G1
	if base.B2i32(mA == 0)|base.B2i32(w == 5) != 0 {
		goto au
	}
av:
	mC = m.G1
	if mC == 0 {
		goto aw
	}
	c6 = c4
ax:
	mE = m.G1
	if c6 != 0 {
		goto ay
	}
	hR = 1
az:
	if hR != 0 {
		goto aA
	}
aB:
	nj = m.G1
	if nj == 0 {
		goto aC
	}
	db = c6
	fx = c5
	dc = bZ
	dd = b0
aD:
	nm = m.G1
	if base.B2i32(nm == 0)|base.B2i32(w == 7) != 0 {
		goto aE
	}
aF:
	no = m.G1
	if no == 0 {
		goto aG
	}
	ib = db
	ic = fx
	de = R
	fy = ax
	b4 = dc
	df = al
	dg = dd
aH:
	np = m.G1
	if np == 0 {
		goto aI
	}
	fz = ib
	b5 = ic
	B = Q
aJ:
	nq = m.G1
	if nq == 0 {
		goto aK
	}
	a5 = fz
	b9 = b5
	ca = de
	dj = fy
	A = b4
	cb = df
	cc = dg
aL:
	nt = m.G1
	if a5 != 0 {
		goto aM
	}
	ip = 1
aN:
	if ip != 0 {
		goto aO
	}
	ce = dj
aP:
	ny = m.G1
	if ny == 0 {
		goto aQ
	}
	af = E
aR:
	nz = m.G1
	if ce != 0 {
		goto aS
	}
	iq = 1
aT:
	if iq != 0 {
		goto aU
	}
	ai = ce
aV:
	nE = m.G1
	if nE == 0 {
		goto aW
	}
	fI = a5
aX:
	nI = m.G1
	if base.B2i32(nI == 0)|base.B2i32(w == 10) != 0 {
		goto aY
	}
	iv = ai
aZ:
	iw = fI
	dl = iv
a0:
	nL = m.G1
	if nL == 0 {
		goto a1
	}
	ix = iw
a2:
	dm = ix
	a6 = dl
	aE = af
m:
	nN = m.G1
	if nN == 0 {
		goto a3
	}
	dn = dm
	aI = b9
	S = ca
	aJ = a6
	aK = cb
	aa = cc
a4:
	nS = m.G1
	if base.B2i32(nS == 0)|base.B2i32(w == 11) != 0 {
		goto a5
	}
	cf = dn
a6:
	nV = m.G1
	if nV == 0 {
		goto a7
	}
	dp = cf
	fL = aI
a8:
	nZ = m.G1
	if base.B2i32(nZ == 0)|base.B2i32(w == 12) != 0 {
		goto a9
	}
ba:
	n1 = m.G1
	if n1 == 0 {
		goto bb
	}
	iD = dp
	iE = fL
bc:
	a7 = iD
	ay = iE
c:
	n4 = m.G1
	if n4 == 0 {
		goto bd
	}
	dr = z
	az = a7
be:
	n7 = m.G1
	if base.B2i32(n7 == 0)|base.B2i32(w == 13) != 0 {
		goto bf
	}
	iG = dr
bg:
	oa = m.G1
	if oa == 0 {
		goto bh
	}
	ds = iG
bi:
	oc = m.G1
	if oc == 0 {
		goto bj
	}
	dt = ds
bk:
	oe = m.G1
	if base.B2i32(oe == 0)|base.B2i32(w == 14) != 0 {
		goto bl
	}
	fN = ay
bm:
	oh = m.G1
	if oh == 0 {
		goto bn
	}
	iI = dt
bo:
	iJ = iI
	fO = fN
bp:
	om = m.G1
	if om == 0 {
		goto bq
	}
	du = iJ
br:
	oo = m.G1
	if base.B2i32(oo == 0)|base.B2i32(w == 15) != 0 {
		goto bs
	}
bt:
	oq = m.G1
	if oq == 0 {
		ac = d
		goto b
	}
	aQ = du
	iK = az
	iL = fO
bu:
	or = m.G1
	if or == 0 {
		goto bv
	}
	dv = iK
	dw = iL
	ch = aJ
	dx = aK
	he = aE
bw:
	ov = m.G1
	if base.B2i32(ov == 0)|base.B2i32(w == 16) != 0 {
		goto bx
	}
	aR = dw
by:
	oy = m.G1
	if oy == 0 {
		goto bz
	}
	fT = dv
	a9 = dx
	aY = he
bA:
	oF = m.G1
	if base.B2i32(oF == 0)|base.B2i32(w == 17) != 0 {
		goto bB
	}
	aA = fT
bC:
	oI = m.G1
	if oI == 0 {
		goto bD
	}
	cj = ch
	ck = a9
bE:
	oL = m.G1
	if oL == 0 {
		goto bF
	}
bG:
	oM = m.G1
	if base.B2i32(oM == 0)|base.B2i32(w == 18) != 0 {
		goto bH
	}
	f0 = aA
bI:
	pj = m.G1
	if pj == 0 {
		goto bJ
	}
	i7 = aR
bK:
	f1 = f0
	f2 = i7
bL:
	pk = m.G1
	if pk == 0 {
		goto bM
	}
	dD = aQ
	f3 = f1
	dE = f2
	dF = S
	dG = cj
	dH = A
	dI = ck
	dJ = aa
	e5 = aY
bN:
	pm = m.G1
	if pm == 0 {
		goto bO
	}
	dK = f3
bP:
	pn = m.G1
	if base.B2i32(pn == 0)|base.B2i32(w == 19) != 0 {
		goto bQ
	}
	f8 = dK
bR:
	pU = m.G1
	if pU == 0 {
		gd = dD
		dW = f8
		jl = dE
		ge = dF
		gf = dG
		gg = dH
		gh = dI
		gi = dJ
		hf = e5
		goto bS
	}
	dN = dD
	dO = f8
	dP = dE
	dQ = dF
	dR = dG
	cn = dH
	dS = dI
	dT = dJ
	e6 = e5
v:
	pV = m.G1
	if pV == 0 {
		goto bT
	}
bU:
	pW = m.G1
	if base.B2i32(pW == 0)|base.B2i32(w == 20) != 0 {
		goto bV
	}
	jk = dO
bW:
	gd = dN
	dW = jk
	jl = dP
	ge = dQ
	gf = dR
	gg = cn
	gh = dS
	gi = dT
	hf = e6
bS:
	qt = m.G1
	if qt == 0 {
		goto bX
	}
	ba = gd
	gj = dW
	gk = jl
	ad = c
	aj = ge
	gl = gf
	bb = w
	aS = d
	cp = gg
	bc = gh
	cq = gi
	cr = B
	dX = v
	bd = x
	bO = hf
w:
	qu = m.G1
	if qu == 0 {
		goto bY
	}
	dY = gj
	gn = gk
	dZ = gl
bZ:
	qv = m.G1
	if base.B2i32(qv == 0)|base.B2i32(bb == 21) != 0 {
		goto b0
	}
	aL = dY
b1:
	qy = m.G1
	if qy == 0 {
		goto b2
	}
b3:
	qz = m.G1
	if qz == 0 {
		goto b4
	}
	gp = aL
	gq = gn
	gr = dZ
	gs = dX
b5:
	qB = m.G1
	if base.B2i32(qB == 0)|base.B2i32(bb == 22) != 0 {
		goto b6
	}
	gy = gp
b7:
	q8 = m.G1
	if q8 == 0 {
		goto b8
	}
	jx = gq
b9:
	d3 = gy
	cu = jx
	d4 = gr
	aT = gs
n:
	q9 = m.G1
	if q9 == 0 {
		goto ca
	}
	jJ = d3
	jK = cu
	jL = d4
	jM = cp
	jN = cq
	jO = cr
cb:
	F = ba
	gD = jJ
	aU = jK
	e = ad
	gE = aj
	be = jL
	G = bb
	y = aS
	bf = jM
	C = bc
	aB = jN
	aM = jO
	H = aT
	D = bd
	L = bO
x:
	rl = m.G1
	if rl == 0 {
		goto cc
	}
	ea = gD
	eb = gE
cd:
	rm = m.G1
	if rm == 0 {
		goto ce
	}
	bg = ea
	ec = eb
cf:
	rs = m.G1
	if rs == 0 {
		goto cg
	}
	ed = ec
ch:
	ru = m.G1
	if base.B2i32(ru == 0)|base.B2i32(G == 23) != 0 {
		goto ci
	}
	gF = ed
cj:
	rx = m.G1
	if rx == 0 {
		goto ck
	}
	jS = gF
	jT = be
cl:
	jU = jS
	gG = jT
cm:
	rB = m.G1
	if rB == 0 {
		goto cn
	}
	ee = jU
co:
	rD = m.G1
	if base.B2i32(rD == 0)|base.B2i32(G == 24) != 0 {
		goto cp
	}
cq:
	gH = bg
	ef = ee
	bh = gG
cr:
	rF = m.G1
	if rF == 0 {
		goto cs
	}
	ep = gH
	eq = aU
	cx = ef
	cy = bh
	aW = bf
	bi = aB
	bj = aM
ct:
	rT = m.G1
	if rT == 0 {
		goto cu
	}
	cz = ep
cv:
	rU = m.G1
	if base.B2i32(rU == 0)|base.B2i32(G == 25) != 0 {
		goto cw
	}
	er = eq
cx:
	rX = m.G1
	if er != 0 {
		goto cy
	}
	kb = 1
cz:
	if kb == 0 {
		ex = cz
		I = er
		cC = cx
		O = cy
		cD = aW
		T = bi
		U = bj
		goto o
	}
	kc = cz
	kd = er
cA:
	rY = m.G1
	if rY == 0 {
		goto cB
	}
	cA = kc
	es = kd
cC:
	rZ = m.G1
	if rZ == 0 {
		goto cD
	}
	kg = cA
	kh = cx
cE:
	bk = kg
	ki = es
	bl = kh
	gQ = cy
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r0 = m.G1
	if r0 == 0 {
		goto cG
	}
	et = ki
cH:
	r4 = m.G1
	if r4 == 0 {
		goto cI
	}
	eu = et
	cB = gQ
cJ:
	r5 = m.G1
	if base.B2i32(r5 == 0)|base.B2i32(G == 26) != 0 {
		goto cK
	}
	ev = eu
cL:
	r8 = m.G1
	if ev != 0 {
		goto cM
	}
	kj = 1
cN:
	if kj == 0 {
		ex = bk
		I = ev
		cC = bl
		O = cB
		cD = aW
		T = bi
		U = bj
		goto o
	}
	kk = ev
	gR = cB
cO:
	r9 = m.G1
	if r9 == 0 {
		goto cP
	}
	kn = bk
	ko = kk
	kp = bl
cQ:
	kq = kn
	kr = ko
	ks = kp
	kt = gR
cR:
	sa = m.G1
	if sa == 0 {
		goto cS
	}
	ex = kq
	I = kr
	cC = ks
	O = kt
	cD = aW
	T = bi
	U = bj
o:
	sc = m.G1
	sd = m.G1
	if sd != 0 {
		goto cT
	}
	se = int32(*(*uint8)(unsafe.Add(a, uint32(e)+202)))
	ku = se & 8
	if ku != 0 {
		eN = F
		eO = ku
		eP = I
		eQ = e
		eR = cC
		eS = O
		eT = G
		cM = y
		eU = cD
		eV = C
		eW = T
		eX = U
		eY = H
		eZ = D
		e7 = L
		goto p
	}
	sf = *(*int32)(unsafe.Add(a, uint32(e)+20))
	kv = sf - 1
	kw = kv << 4
	sg = *(*int32)(unsafe.Add(a, uint32(e)+16))
	kx = *(*int32)(unsafe.Add(a, uint32(kw+sg)+4))
	cE = kv
	cF = kw
	ab = kx
	ky = base.B2i32(kx == 0)
cU:
	if ky != 0 {
		goto cV
	}
	kz = 1
cW:
	if kz != 0 {
		goto cX
	}
	bm = cF
cY:
	sl = m.G1
	if base.B2i32(sl == 0)|base.B2i32(G == 28) != 0 {
		goto cZ
	}
c0:
	sn = m.G1
	if sn == 0 {
		goto c1
	}
	gT = cE
c2:
	so = m.G1
	if so == 0 {
		goto c3
	}
	ey = gT
c4:
	sr = m.G1
	if sr == 0 {
		goto c5
	}
	eA = ey
	gV = bm
c6:
	sv = m.G1
	if base.B2i32(sv == 0)|base.B2i32(G == 29) != 0 {
		goto c7
	}
c8:
	sx = m.G1
	if sx == 0 {
		goto c9
	}
	kG = eA
	kH = gV
da:
	cH = kG
	cI = kH
f:
	sA = m.G1
	if sA == 0 {
		goto db
	}
	P = cH
	eC = cI
dc:
	sB = m.G1
	if sB == 0 {
		goto dd
	}
	cJ = eC
de:
	sG = m.G1
	if cJ != 0 {
		goto df
	}
	kL = 1
dg:
	if kL != 0 {
		goto dh
	}
di:
	sK = m.G1
	if sK == 0 {
		goto dj
	}
	eD = cJ
dk:
	sM = m.G1
	if sM == 0 {
		goto dl
	}
	eE = eD
dm:
	sO = m.G1
	if base.B2i32(sO == 0)|base.B2i32(G == 31) != 0 {
		goto dn
	}
	gX = eE
do:
	sR = m.G1
	if sR == 0 {
		goto dp
	}
	kN = gX
dq:
	kO = kN
dr:
	sW = m.G1
	if sW == 0 {
		goto ds
	}
	eF = kO
dt:
	sY = m.G1
	if base.B2i32(sY == 0)|base.B2i32(G == 32) != 0 {
		goto du
	}
dv:
	aX = eF
g:
	s0 = m.G1
	if base.B2i32(s0 == 0)|base.B2i32(G == 33) != 0 {
		goto dw
	}
	g3 = P
dx:
	tx = m.G1
	if tx == 0 {
		eM = g3
		g8 = aX
		goto dy
	}
	kU = g3
	eI = aX
dz:
	ty = m.G1
	if ty == 0 {
		goto dA
	}
	eJ = kU
dB:
	tz = m.G1
	if base.B2i32(tz == 0)|base.B2i32(G == 34) != 0 {
		goto dC
	}
	k2 = eJ
dD:
	eM = k2
	g8 = eI
dy:
	t6 = m.G1
	if t6 == 0 {
		goto dE
	}
	eN = F
	eO = eM
	eP = I
	eQ = e
	eR = g8
	eS = O
	eT = G
	cM = y
	eU = ab
	eV = C
	eW = T
	eX = U
	eY = H
	eZ = D
	e7 = L
p:
	t7 = m.G1
	if t7 == 0 {
		goto dF
	}
	k3 = eO
dG:
	bn = eN
	aN = k3
	bo = eP
	bp = eQ
	cN = eR
	bq = eS
	br = eT
	bs = cM
	bt = eU
	bu = eV
	bv = eW
	bw = eX
	bx = eY
	by = eZ
	bP = e7
h:
	t9 = m.G1
	if t9 == 0 {
		goto dH
	}
	k5 = cN
dI:
	ae = bn
	e0 = aN
	an = bo
	J = bp
	k6 = k5
	ao = bq
	ap = br
	ak = bs
	aq = bt
	ar = bu
	as = bv
	at = bw
	au = bx
	av = by
	aw = bP
dJ:
	ua = m.G1
	if ua == 0 {
		goto dK
	}
	cO = k6
dL:
	uc = m.G1
	if base.B2i32(uc == 0)|base.B2i32(ap == 35) != 0 {
		goto dM
	}
	k8 = e0
dN:
	uf = m.G1
	if uf == 0 {
		goto dO
	}
	K = k8
	bz = cO
dP:
	ug = m.G1
	if ug == 0 {
		goto dQ
	}
	e1 = bz
dR:
	um = m.G1
	if base.B2i32(um == 0)|base.B2i32(ap == 36) != 0 {
		goto dS
	}
dT:
	uo = m.G1
	if uo == 0 {
		aC = ae
		bA = K
		W = an
		bB = J
		bC = e1
		bD = ao
		bE = ap
		aD = ak
		bF = aq
		bG = ar
		bH = as
		bI = at
		bJ = au
		bK = av
		bQ = aw
		goto d
	}
	cP = e1
y:
	up = m.G1
	if up == 0 {
		goto dU
	}
	e2 = J
dV:
	ur = m.G1
	if ur == 0 {
		goto dW
	}
	e3 = e2
dX:
	ut = m.G1
	if base.B2i32(ut == 0)|base.B2i32(ap == 37) != 0 {
		goto dY
	}
	ha = cP
dZ:
	uw = m.G1
	if uw == 0 {
		goto d0
	}
	lc = e3
d1:
	ld = lc
	hb = ha
d2:
	uB = m.G1
	if uB == 0 {
		goto d3
	}
	e4 = ld
d4:
	uD = m.G1
	if base.B2i32(uD == 0)|base.B2i32(ap == 38) != 0 {
		goto d5
	}
d6:
	aC = ae
	bA = K
	W = an
	bB = e4
	bC = hb
	bD = ao
	bE = ap
	aD = ak
	bF = aq
	bG = ar
	bH = as
	bI = at
	bJ = au
	bK = av
	bQ = aw
d:
	uF = m.G1
	if uF == 0 {
		goto d7
	}
	hc = bA
	lf = W
d8:
	uJ = m.G1
	if base.B2i32(uJ == 0)|base.B2i32(bE == 39) != 0 {
		goto d9
	}
ea:
	ac = aD
b:
	uL = m.G1
	if uL == 0 {
		goto eb
	}
ec:
	m.StepsLeft = b
	return
K:
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp - 60
	lq = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(lq)))
	lr = *(*int32)(unsafe.Add(a, uint32(V)))
	ls = *(*int32)(unsafe.Add(a, uint32(V)+8))
	lt = *(*int32)(unsafe.Add(a, uint32(V)+12))
	lu = *(*int32)(unsafe.Add(a, uint32(V)+16))
	lv = *(*int32)(unsafe.Add(a, uint32(V)+20))
	lw = *(*int32)(unsafe.Add(a, uint32(V)+24))
	lx = *(*int32)(unsafe.Add(a, uint32(V)+28))
	ly = *(*int32)(unsafe.Add(a, uint32(V)+32))
	lz = *(*int32)(unsafe.Add(a, uint32(V)+36))
	uV = *(*int64)(unsafe.Add(a, uint32(V)+40))
	lA = *(*int32)(unsafe.Add(a, uint32(V)+48))
	lB = *(*int32)(unsafe.Add(a, uint32(V)+52))
	lC = *(*int32)(unsafe.Add(a, uint32(V)+56))
	lD = *(*int32)(unsafe.Add(a, uint32(V)+4))
	z = lr
	hg = lD
	bR = ls
	hh = lt
	hi = lu
	hj = lv
	hk = lw
	hl = lx
	e8 = ly
	Y = lz
	Q = lA
	v = lB
	cQ = lC
	E = uV
	goto L
a:
	uM = m.G2
	uN = *(*int32)(unsafe.Add(a, uint32(uM)))
	*(*int32)(unsafe.Add(a, uint32(uN))) = t
	uO = m.G2
	uP = m.G2
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)))
	*(*int32)(unsafe.Add(a, uint32(uO))) = uQ + 4
	uR = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(uR)))
	*(*int32)(unsafe.Add(a, uint32(X))) = f
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(X)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(X)+36)) = p
	*(*int64)(unsafe.Add(a, uint32(X)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(X)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(X)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(X)+56)) = s
	uS = m.G2
	uT = m.G2
	uU = *(*int32)(unsafe.Add(a, uint32(uT)))
	*(*int32)(unsafe.Add(a, uint32(uS))) = uU + 60
	m.StepsLeft = b
	return
M:
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH - 4
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	w = lK
	goto N
O:
	lM = m.G0
	bS = lM + -64
	m.G0 = bS
	lN = *(*int32)(unsafe.Add(a, uint32(z)))
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+20))
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(bS)+60)) = aZ
	*(*int32)(unsafe.Add(a, uint32(bS)+56)) = aZ
	*(*int32)(unsafe.Add(a, uint32(bS)+48)) = aZ
	hm = *(*int32)(unsafe.Add(a, uint32(bR)))
	e9 = aZ
	c = lO
	aO = hm
	bT = base.B2i32(hm == aZ)
	d = bS
	a0 = aZ
	goto P
Q:
	if bT != 0 {
		aP = e9
		bV = bT
		ag = e8
		goto k
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+16)))
	hn = 514
	if bU&hn != hn {
		goto ed
	}
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+18)))
	if lQ == 1 {
		lR = *(*int32)(unsafe.Add(a, uint32(aO)+8))
		aP = lR
		bV = bT
		ag = bU
		goto k
	}
ed:
	ho = 0
	fa = bU & 1
	if fa != 0 {
		aP = ho
		bV = fa
		ag = bU
		goto k
	}
	fb = ho
	fc = fa
	fd = bU
	goto R
S:
	hq = 1
	m.StepsLeft = b - 1
	lT = Fn1670(m, aO, hq)
	a = m.M
	b = m.StepsLeft
	lU = m.G1
	if lU == hq {
		f = z
		g = fb
		h = bR
		i = c
		j = aO
		k = fc
		l = d
		n = a0
		o = fd
		p = Y
		q = Q
		r = v
		s = cQ
		u = E
		t = 0
		goto a
	}
	hr = lT
	goto T
U:
	hs = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	aF = hs
	cR = base.B2i32(hs == 0)
	goto V
W:
	if cR != 0 {
		bW = cR
		ah = bV
		Z = a0
		goto l
	}
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(aF)+16)))
	cT = 514
	lX = base.B2i32(cS&cT != cT)
	if cS&cT != cT {
		fe = lX
		goto z
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+18)))
	hu = base.B2i32(ht != 1)
	if ht != 1 {
		fe = hu
		goto z
	}
	lY = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	bW = cS
	ah = hu
	Z = lY
	goto l
z:
	ff = cS & 1
	if ff != 0 {
		bW = ff
		ah = fe
		Z = a0
		goto l
	}
	fg = ff
	fh = fe
	goto X
Y:
	fi = 1
	m.StepsLeft = b - 1
	l3 = Fn1670(m, aF, fi)
	a = m.M
	b = m.StepsLeft
	l4 = m.G1
	if l4 == fi {
		f = z
		g = aP
		h = aF
		i = c
		j = fg
		k = fh
		l = d
		n = a0
		o = ag
		p = Y
		q = Q
		r = v
		s = cQ
		u = E
		t = fi
		goto a
	}
	hv = l3
	goto Z
aa:
	if aP != 0 {
		goto ee
	}
	hw = 17012021
ef:
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+202)))
	cU = base.B2i32(l6&8 == 0)
	x = hw
	goto ab
ee:
	hw = aP
	goto ef
ac:
	if cU != 0 {
		ib = cU
		ic = aF
		de = bW
		fy = ah
		b4 = Z
		df = ag
		dg = Y
		goto aH
	}
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = fj
	l8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+200)))
	cV = l8 + l9<<4
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	ma = base.B2i32(cW == fj)
	if cW == fj {
		hy = ma
		goto A
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+8)))
	mb = base.B2i32(hx == 0)
	if hx == 0 {
		hy = mb
		goto A
	}
	mc = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bn = z
	aN = mc
	bo = 5
	bp = c
	cN = cV
	bq = ah
	br = w
	bs = d
	bt = Z
	bu = ag
	bv = Y
	bw = Q
	bx = v
	by = x
	bP = E
	goto h
A:
	md = *(*int32)(unsafe.Add(a, uint32(cW)+16))
	if md == 0 {
		mf = *(*int32)(unsafe.Add(a, _consts[6]))
		bX = mf
		fk = hy
		R = cV
		goto ad
	}
	me = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bn = z
	aN = me
	bo = 5
	bp = c
	cN = cV
	bq = ah
	br = w
	bs = d
	bt = Z
	bu = ag
	bv = Y
	bw = Q
	bx = v
	by = x
	bP = E
	goto h
ae:
	hz = mg
	goto af
ag:
	mh = m.G1
	if base.B2i32(mh == 0)|base.B2i32(w == 2) != 0 {
		goto eg
	}
	fl = bX
eh:
	mk = m.G1
	if fl != 0 {
		goto ei
	}
	hA = 1
ej:
	if hA == 0 {
		ac = d
		goto b
	}
	hB = fl
	goto ah
eg:
	m.StepsLeft = b - 1
	mi = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	mj = m.G1
	if mj == 1 {
		f = z
		g = bX
		h = fk
		i = c
		j = R
		k = ah
		l = d
		n = Z
		o = ag
		p = Y
		q = Q
		r = v
		s = x
		u = E
		t = 2
		goto a
	}
	fl = mi
	goto eh
ei:
	hA = mk
	goto ej
ai:
	hC = *(*int32)(unsafe.Add(a, _consts[7]))
	if hC == 0 {
		ac = d
		goto b
	}
	bY = hC
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bY)+16))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(hD))))
	cX = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if cX == 0 {
		cZ = fm
		c0 = cX
		goto q
	}
	if fm != cX {
		cZ = fm
		c0 = cX
		goto q
	}
	fn = 16909004
	fo = hD + 1
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(fo))))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(fn))))
	if cY == 0 {
		cZ = fp
		c0 = cY
		goto q
	}
	hE = 1
	if fp == cY {
		fn = fn + hE
		fo = fo + hE
		goto el
	}
	cZ = fp
	c0 = cY
q:
	if c0-cZ == 0 {
		goto em
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	if hF != 0 {
		bY = hF
		goto ek
	}
	ac = d
	goto b
em:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bY
	a1 = bY
	c1 = d + 52
	goto aj
ak:
	m.StepsLeft = b - 1
	mn = Fn1848(m, a1, 17946524, c, c1, 0, 256)
	a = m.M
	b = m.StepsLeft
	mo = m.G1
	if mo == 1 {
		f = z
		g = a1
		h = c1
		i = c
		j = R
		k = ah
		l = d
		n = Z
		o = ag
		p = Y
		q = Q
		r = v
		s = x
		u = E
		t = 3
		goto a
	}
	a2 = mn
	goto al
am:
	if a2 != 0 {
		eN = z
		eO = a1
		eP = a2
		eQ = c
		eR = R
		eS = ah
		eT = w
		cM = d
		eU = Z
		eV = ag
		eW = Y
		eX = Q
		eY = v
		eZ = x
		e7 = E
		goto p
	}
	mq = *(*int32)(unsafe.Add(a, uint32(d)+52))
	al = mq
	goto an
ao:
	m.StepsLeft = b - 1
	ms = Fn1901(m, c, al)
	a = m.M
	b = m.StepsLeft
	mt = m.G1
	if mt == 1 {
		f = z
		g = a1
		h = a2
		i = c
		j = R
		k = ah
		l = d
		n = Z
		o = al
		p = Y
		q = Q
		r = v
		s = x
		u = E
		t = 4
		goto a
	}
	ax = ms
	goto ap
aq:
	c2 = a1
	goto ar
as:
	if c2 != 0 {
		db = c2
		fx = a2
		dc = Z
		dd = Y
		goto aD
	}
	mw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+28))
	hG = *(*int32)(unsafe.Add(a, uint32(mx)+48))
	hH = 0
	hI = base.B2i32(hG == hH)
	if hI == hH {
		goto en
	}
	hO = hI
	hP = Z
	hQ = Y
eo:
	mz = *(*int32)(unsafe.Add(a, uint32(R)+4))
	c4 = mz
	c5 = hO
	bZ = hP
	b0 = hQ
	goto at
en:
	hJ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	fq = hG
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(fq)+8))
	my = *(*int32)(unsafe.Add(a, uint32(c3)+28))
	hK = base.B2i32(hJ != my)
	if hK == 0 {
		goto eq
	}
	hM = hK
er:
	hN = *(*int32)(unsafe.Add(a, uint32(fq)))
	if hN != 0 {
		fq = hN
		goto ep
	}
	hO = c3
	hP = hJ
	hQ = hM
	goto eo
eq:
	hL = *(*int32)(unsafe.Add(a, uint32(c3)+24))
	*(*int32)(unsafe.Add(a, uint32(c3)+28)) = hL
	hM = hL
	goto er
au:
	m.StepsLeft = b - 1
	Fn1777(m, c4)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == 1 {
		f = z
		g = c4
		h = c5
		i = c
		j = R
		k = ax
		l = d
		n = bZ
		o = al
		p = b0
		q = Q
		r = v
		s = x
		u = E
		t = 5
		goto a
	}
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = al
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+200)))
	c6 = mD
	goto ax
ay:
	hR = mE
	goto az
aA:
	mF = m.G1
	if base.B2i32(mF == 0)|base.B2i32(w == 6) != 0 {
		goto es
	}
et:
	goto aB
es:
	mG = m.G1
	if mG == 2 {
		goto eu
	}
	b2 = c
	hS = N
	hT = N
	hU = N
	hV = N
ev:
	mQ = m.G1
	if mQ == 2 {
		goto ew
	}
	hW = N
ex:
	mX = m.G1
	if mX == 0 {
		goto ey
	}
	hX = hT
	hY = hV
ez:
	hZ = hS
	h0 = hX
	h1 = hU
	c7 = hY
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mZ = m.G1
	if mZ == 0 {
		goto eB
	}
	c8 = hZ
	aG = h0
	c9 = h1
eC:
	m0 = m.G1
	if m0 == 0 {
		goto eD
	}
	fs = c9
eE:
	m3 = m.G1
	if m3|fs == 0 {
		goto eF
	}
	ft = fs
eG:
	m5 = m.G1
	h4 = 0
	if base.B2i32(m5 == h4)|base.B2i32(hW == h4) != 0 {
		goto eH
	}
eI:
	h5 = ft
eJ:
	m7 = m.G1
	if m7 == 0 {
		goto eK
	}
eL:
	h6 = h5
eM:
	m8 = m.G1
	if m8 == 0 {
		goto eN
	}
r:
	ni = m.G1
	if ni == 1 {
		f = z
		g = c6
		h = c5
		i = c
		j = R
		k = ax
		l = d
		n = bZ
		o = al
		p = b0
		q = Q
		r = v
		s = x
		u = E
		t = 6
		goto a
	}
	goto et
eu:
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ - 20
	mK = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(mK)))
	mL = *(*int32)(unsafe.Add(a, uint32(b1)))
	mM = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	mN = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	mO = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	mP = *(*int32)(unsafe.Add(a, uint32(b1)+16))
	b2 = mL
	hS = mP
	hT = mM
	hU = mN
	hV = mO
	goto ev
eO:
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(na))) = 0
	nb = m.G2
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nb))) = nd + 4
	ne = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b2
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = ft
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = c7
	*(*int32)(unsafe.Add(a, uint32(b3)+16)) = c8
	nf = m.G2
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = nh + 20
	goto r
ew:
	mR = m.G2
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = mT - 4
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	hW = mW
	goto ex
ey:
	fr = *(*int32)(unsafe.Add(a, uint32(b2)+420))
	mY = base.B2i32(fr == 0)
	if fr == 0 {
		goto r
	}
	hX = mY
	hY = fr
	goto ez
eB:
	h2 = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+20))
	c8 = h2
	aG = h3
	c9 = base.B2i32(h3 == 0)
	goto eC
eD:
	if c9 != 0 {
		h6 = c9
		goto eM
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(aG)+28))
	*(*int32)(unsafe.Add(a, uint32(aG)+28)) = m1 | 16384
	m2 = *(*int32)(unsafe.Add(a, uint32(b2)+552))
	fs = m2
	goto eE
eF:
	m4 = *(*int32)(unsafe.Add(a, uint32(aG)+24))
	da = m4 - 1
	*(*int32)(unsafe.Add(a, uint32(aG)+24)) = da
	if da != 0 {
		h5 = da
		goto eJ
	}
	ft = da
	goto eG
eH:
	m.StepsLeft = b - 1
	Fn1653(m, b2, aG)
	a = m.M
	b = m.StepsLeft
	m6 = m.G1
	if m6 == 1 {
		goto eO
	}
	goto eI
eK:
	*(*int32)(unsafe.Add(a, uint32(c8)+20)) = 0
	goto eL
eN:
	h7 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if h7 != 0 {
		hZ = c8
		h0 = aG
		h1 = h6
		c7 = h7
		goto eA
	}
	goto r
aC:
	fu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h8 = 0
	h9 = base.B2i32(fu == h8)
	if h9 == h8 {
		goto eP
	}
	ia = fu
eQ:
	nl = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+91)) = uint8(nl)
	ba = z
	gj = ia
	gk = h9
	ad = c
	aj = R
	gl = ax
	bb = w
	aS = d
	cp = bZ
	bc = c + 91
	cq = b0
	cr = Q
	dX = v
	bd = x
	bO = E
	goto w
eP:
	fv = fu
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nk = 2
	*(*uint8)(unsafe.Add(a, uint32(fv)+152)) = uint8(nk)
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+8))
	if fw != 0 {
		fv = fw
		goto eR
	}
	ia = fw
	goto eQ
aE:
	m.StepsLeft = b - 1
	Fn1777(m, al)
	a = m.M
	b = m.StepsLeft
	nn = m.G1
	if nn == 1 {
		f = z
		g = db
		h = fx
		i = c
		j = R
		k = ax
		l = d
		n = dc
		o = al
		p = dd
		q = Q
		r = v
		s = x
		u = E
		t = 7
		goto a
	}
	goto aF
aG:
	eN = z
	eO = db
	eP = 7
	eQ = c
	eR = R
	eS = ax
	eT = w
	cM = d
	eU = dc
	eV = al
	eW = dd
	eX = Q
	eY = v
	eZ = x
	e7 = E
	goto p
aI:
	id = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ie = *(*int32)(unsafe.Add(a, uint32(c)+156))
	fz = ie
	b5 = base.B2i32(ie+2 <= id)
	B = id
	goto aJ
aK:
	if b5 != 0 {
		dD = z
		f3 = fz
		dE = b5
		dF = de
		dG = fy
		dH = b4
		dI = df
		dJ = dg
		e5 = E
		goto bN
	}
	if b4 != 0 {
		goto eS
	}
	a3 = 17012021
eT:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 0 < B {
		goto eU
	}
	il = b5
	im = de
	in = df
	io = dg
eV:
	a5 = base.B2i32(b6 != c+484)
	b9 = il
	ca = im
	dj = b6
	A = a3
	cb = in
	cc = io
	goto aL
eS:
	a3 = b4
	goto eT
eU:
	a4 = 0
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b6+a4<<4)))
	b7 = 0
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(b7+fA))))
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(b7+a3))))
	if dh == fB {
		goto eY
	}
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(fB)+uint32(_consts[9]))))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+uint32(_consts[9]))))
	nr = base.B2i32(fC != ig)
	if fC != ig {
		goto eZ
	}
e0:
	b7 = b7 + 1
	goto eX
e1:
	il = ii
	im = ij
	in = ik
	io = fG
	goto eV
eZ:
	if a4 != 0 {
		ii = nr
		ij = fC
		ik = fA
		goto B
	}
	b8 = 0
e2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+uint32(_consts[10]))))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(b8+a3))))
	fE = base.B2i32(di != fD)
	if fE == 0 {
		goto e3
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(fD)+uint32(_consts[9]))))
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(di)+uint32(_consts[9]))))
	ns = base.B2i32(fF != ih)
	if fF != ih {
		ii = ns
		ij = fF
		ik = fE
		goto B
	}
e4:
	b8 = b8 + 1
	goto e2
eY:
	if dh != 0 {
		goto e0
	}
	dN = z
	dO = b7
	dP = dh
	dQ = fB
	dR = b6
	cn = a3
	dS = fA
	dT = a4
	e6 = E
	goto v
B:
	fG = a4 + 1
	if B != fG {
		a4 = fG
		goto eW
	}
	goto e1
e3:
	if di != 0 {
		goto e4
	}
	dN = z
	dO = b8
	dP = di
	dQ = fD
	dR = b6
	cn = a3
	dS = fE
	dT = a4
	e6 = E
	goto v
aM:
	ip = nt
	goto aN
aO:
	nu = m.G1
	if base.B2i32(nu == 0)|base.B2i32(w == 8) != 0 {
		goto e5
	}
	aH = dj
e6:
	nx = m.G1
	if nx == 0 {
		goto e7
	}
	ce = aH
	goto aP
e5:
	m.StepsLeft = b - 1
	nv = Fn1677(m, c, 48)
	a = m.M
	b = m.StepsLeft
	nw = m.G1
	if nw == 1 {
		f = z
		g = a5
		h = b9
		i = c
		j = ca
		k = dj
		l = d
		n = A
		o = cb
		p = cc
		q = B
		r = v
		s = x
		u = E
		t = 8
		goto a
	}
	aH = nv
	goto e6
e7:
	if aH == 0 {
		ac = d
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	uW = *(*int64)(unsafe.Add(a, uint32(cd)+24))
	*(*int64)(unsafe.Add(a, uint32(aH)+24)) = uW
	uX = *(*int64)(unsafe.Add(a, uint32(cd)+16))
	*(*int64)(unsafe.Add(a, uint32(aH)+16)) = uX
	uY = *(*int64)(unsafe.Add(a, uint32(cd)+8))
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = uY
	lh = *(*int64)(unsafe.Add(a, uint32(cd)))
	*(*int64)(unsafe.Add(a, uint32(aH))) = lh
	dm = cd
	a6 = aH
	aE = lh
	goto m
aQ:
	af = base.I64_extend_i32_s(B)<<4 + 16
	goto aR
aS:
	iq = nz
	goto aT
aU:
	nA = m.G1
	if base.B2i32(nA == 0)|base.B2i32(w == 9) != 0 {
		goto e8
	}
	fH = ce
e9:
	nD = m.G1
	if nD == 0 {
		iw = a5
		dl = fH
		goto a0
	}
	ai = fH
	goto aV
e8:
	m.StepsLeft = b - 1
	nB = Fn1677(m, c, af)
	a = m.M
	b = m.StepsLeft
	nC = m.G1
	if nC == 1 {
		f = z
		g = a5
		h = b9
		i = c
		j = ca
		k = ce
		l = d
		n = A
		o = cb
		p = cc
		q = B
		r = v
		s = x
		u = af
		t = 9
		goto a
	}
	fH = nB
	goto e9
aW:
	ir = *(*int32)(unsafe.Add(a, uint32(c)+380))
	nF = base.B2i32(uint32(ir) <= uint32(ai))
	if uint32(ir) <= uint32(ai) {
		dk = nF
		goto s
	}
	nG = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(nG) <= uint32(ai) {
		goto fa
	}
	it = *(*int32)(unsafe.Add(a, uint32(c)+376))
	nH = base.B2i32(uint32(ai) < uint32(it))
	if uint32(ai) < uint32(it) {
		dk = nH
		goto s
	}
	li = int64(*(*uint16)(unsafe.Add(a, uint32(c)+334)))
	iu = base.B2i32(uint64(af) <= uint64(li))
	if uint64(af) <= uint64(li) {
		dm = iu
		a6 = ai
		aE = af
		goto m
	}
	dk = iu
s:
	fI = dk
	goto aX
fa:
	is = base.B2i32(129 <= uint64(af))
	if 129 <= uint64(af) {
		dk = is
		goto s
	}
	dm = is
	a6 = ai
	aE = af
	goto m
aY:
	m.StepsLeft = b - 1
	nJ = Fn1678(m, c, ai, af)
	a = m.M
	b = m.StepsLeft
	nK = m.G1
	if nK == 1 {
		f = z
		g = fI
		h = b9
		i = c
		j = ca
		k = ai
		l = d
		n = A
		o = cb
		p = cc
		q = B
		r = v
		s = x
		u = af
		t = 10
		goto a
	}
	iv = nJ
	goto aZ
a1:
	nM = base.B2i32(dl == 0)
	if dl == 0 {
		ac = d
		goto b
	}
	ix = nM
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a6
	nO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fJ = a6 + nO<<4
	lj = 0
	*(*int64)(unsafe.Add(a, uint32(fJ)+8)) = lj
	*(*int64)(unsafe.Add(a, uint32(fJ))) = lj
	nP = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = nP
	nQ = *(*int32)(unsafe.Add(a, uint32(c)))
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+16))
	dn = nR
	aI = d + 52
	S = fJ
	aJ = d + 44
	aK = d + 60
	aa = d + 56
	goto a4
a5:
	m.StepsLeft = b - 1
	nT = Fn1900(m, dn, x, aI, aJ, aK, aa)
	a = m.M
	b = m.StepsLeft
	nU = m.G1
	if nU == 1 {
		f = z
		g = dn
		h = aI
		i = c
		j = S
		k = aJ
		l = d
		n = A
		o = aK
		p = aa
		q = B
		r = v
		s = x
		u = aE
		t = 11
		goto a
	}
	cf = nT
	goto a6
a7:
	switch cf {
	case 0:
		aQ = z
		iK = cf
		iL = aI
		goto bu
	default:
		a7 = cf
		ay = aI
		goto c
	case 7:
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if iy != 0 {
		a7 = iy
		ay = aI
		goto c
	}
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if iz != 0 {
		a7 = iz
		ay = aI
		goto c
	}
	nW = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(nW)
	nX = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if 0 < nX {
		goto fb
	}
fc:
	fK = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(fK)
	nY = *(*int32)(unsafe.Add(a, uint32(c)+328))
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = nY + 1
	do = *(*int32)(unsafe.Add(a, uint32(c)+288))
	iA = base.B2i32(do == fK)
	if do == fK {
		a7 = do
		ay = iA
		goto c
	}
	dp = do
	fL = iA
	goto a8
fb:
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 1
	goto fc
a9:
	m.StepsLeft = b - 1
	Fn1718(m, dp, 16779097, 0)
	a = m.M
	b = m.StepsLeft
	n0 = m.G1
	if n0 == 1 {
		f = z
		g = dp
		h = fL
		i = c
		j = S
		k = aJ
		l = d
		n = A
		o = aK
		p = aa
		q = B
		r = v
		s = x
		u = aE
		t = 12
		goto a
	}
	goto ba
bb:
	iB = *(*int32)(unsafe.Add(a, uint32(c)+288))
	*(*int32)(unsafe.Add(a, uint32(iB)+12)) = 7
	dq = *(*int32)(unsafe.Add(a, uint32(iB)+164))
	n2 = base.B2i32(dq == 0)
	if dq == 0 {
		a7 = dq
		ay = n2
		goto c
	}
	cg = dq
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = 7
	n3 = *(*int32)(unsafe.Add(a, uint32(cg)+40))
	iC = n3 + 1
	*(*int32)(unsafe.Add(a, uint32(cg)+40)) = iC
	fM = *(*int32)(unsafe.Add(a, uint32(cg)+164))
	if fM != 0 {
		cg = fM
		goto fd
	}
	iD = fM
	iE = iC
	goto bc
bd:
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = 1
	n5 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	n6 = *(*int32)(unsafe.Add(a, uint32(z)))
	dr = n6
	az = n5
	goto be
bf:
	iF = 1
	m.StepsLeft = b - 1
	n8 = Fn1722(m, dr, az, -1, iF, -1)
	a = m.M
	b = m.StepsLeft
	n9 = m.G1
	if n9 == iF {
		f = dr
		g = az
		h = ay
		i = c
		j = S
		k = aJ
		l = d
		n = A
		o = aK
		p = aa
		q = B
		r = v
		s = x
		u = aE
		t = 13
		goto a
	}
	iG = n8
	goto bg
bh:
	if az == 0 {
		ac = d
		goto b
	}
	ob = *(*int32)(unsafe.Add(a, _consts[11]))
	ds = base.B2i32(ob == 0)
	goto bi
bj:
	if ds != 0 {
		iJ = ds
		fO = ay
		goto bp
	}
	od = *(*int32)(unsafe.Add(a, _consts[12]))
	dt = od
	goto bk
bl:
	m.StepsLeft = b - 1
	of = m.T0[dt].(func(*base.Module, int32) int32)(m, az)
	a = m.M
	b = m.StepsLeft
	og = m.G1
	if og == 1 {
		f = dt
		g = az
		h = ay
		i = c
		j = S
		k = aJ
		l = d
		n = A
		o = aK
		p = aa
		q = B
		r = v
		s = x
		u = aE
		t = 14
		goto a
	}
	fN = of
	goto bm
bn:
	oi = 18705640
	oj = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[13])) = oj - fN
	ok = 18705676
	ol = *(*int32)(unsafe.Add(a, _consts[14]))
	iH = ol - 1
	*(*int32)(unsafe.Add(a, _consts[14])) = iH
	iI = iH
	goto bo
bq:
	on = *(*int32)(unsafe.Add(a, _consts[15]))
	du = on
	goto br
bs:
	m.StepsLeft = b - 1
	m.T0[du].(func(*base.Module, int32))(m, az)
	a = m.M
	b = m.StepsLeft
	op = m.G1
	if op == 1 {
		f = du
		g = az
		h = fO
		i = c
		j = S
		k = aJ
		l = d
		n = A
		o = aK
		p = aa
		q = B
		r = v
		s = x
		u = aE
		t = 15
		goto a
	}
	goto bt
bv:
	hd = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if hd&137438953472 == 0 {
		goto fe
	}
	iM = *(*int32)(unsafe.Add(a, uint32(d)+52))
	lk = hd & 68719476736
	if lk == 0 {
		goto ff
	}
	iN = iM
fg:
	ll = lk
	iO = iN
fh:
	iP = iO | 256
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = iP
	ot = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ou = *(*int32)(unsafe.Add(a, uint32(d)+44))
	dv = iP
	dw = ou
	ch = ot
	dx = S + 4
	he = ll
	goto bw
fe:
	os = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ll = hd
	iO = os&-8 | 1
	goto fh
ff:
	iN = iM & -5
	goto fg
bx:
	m.StepsLeft = b - 1
	ow = Fn1848(m, dw, ch, c, dx, 0, dv)
	a = m.M
	b = m.StepsLeft
	ox = m.G1
	if ox == 1 {
		f = aQ
		g = dv
		h = dw
		i = c
		j = S
		k = ch
		l = d
		n = A
		o = dx
		p = aa
		q = B
		r = v
		s = x
		u = he
		t = 16
		goto a
	}
	aR = ow
	goto by
bz:
	oz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = oz + 1
	if A&3 == 0 {
		a8 = A
		goto i
	}
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if oA == 0 {
		goto fi
	}
	dy = A + 1
	if dy&3 == 0 {
		a8 = dy
		goto i
	}
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	if oB == 0 {
		ci = dy
		goto j
	}
	dz = A + 2
	if dz&3 == 0 {
		a8 = dz
		goto i
	}
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	if oC == 0 {
		ci = dz
		goto j
	}
	iQ = 3
	dA = A + iQ
	if dA&iQ == 0 {
		a8 = dA
		goto i
	}
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	if oD == 0 {
		ci = dA
		goto j
	}
	fP = A + 4
	if fP&3 != 0 {
		ci = fP
		goto j
	}
	a8 = fP
i:
	iR = a8 - 5
	iS = a8 - 4
fj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iT = 4
	iU = iR + iT
	fQ = iS + iT
	iV = *(*int32)(unsafe.Add(a, uint32(fQ)))
	iW = -2139062144
	if (16843008-iV|iV)&iW == iW {
		iR = iU
		iS = fQ
		goto fj
	}
	iX = iU
	fR = fQ
fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iY = 1
	iZ = iX + iY
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(fR))))
	if oE != 0 {
		iX = iZ
		fR = fR + iY
		goto fk
	}
	ci = iZ
j:
	fS = ci - A
fl:
	i0 = fS + 1
	fT = fS
	a9 = i0
	aY = base.I64_extend_i32_u(i0)
	goto bA
fi:
	fS = 0
	goto fl
bB:
	m.StepsLeft = b - 1
	oG = Fn1677(m, c, aY)
	a = m.M
	b = m.StepsLeft
	oH = m.G1
	if oH == 1 {
		f = aQ
		g = fT
		h = aR
		i = c
		j = S
		k = ch
		l = d
		n = A
		o = a9
		p = aa
		q = B
		r = v
		s = x
		u = aY
		t = 17
		goto a
	}
	aA = oG
	goto bC
bD:
	oJ = base.B2i32(aA == 0)
	if aA == 0 {
		fU = oJ
		goto C
	}
	i1 = base.B2i32(a9 == 0)
	if a9 == 0 {
		fU = i1
		goto C
	}
	base.MemoryCopy(m, aA, A, a9)
	fU = i1
C:
	oK = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+91)) = uint8(oK)
	*(*int32)(unsafe.Add(a, uint32(S))) = aA
	cj = fU
	ck = c + 91
	goto bE
bF:
	switch aR {
	case 0:
		ba = aQ
		gj = aA
		gk = aR
		ad = c
		aj = S
		gl = cj
		bb = w
		aS = d
		cp = A
		bc = ck
		cq = aa
		cr = B
		dX = v
		bd = x
		bO = aY
		goto w
	default:
		f1 = aA
		f2 = aR
		goto bL
	case 19:
	}
	goto bG
bH:
	fV = 0
	oN = m.G1
	if oN == 2 {
		goto fm
	}
	fW = c
	fX = 16901769
	cl = fV
	i2 = fV
fn:
	oW = m.G1
	if oW == 2 {
		goto fo
	}
	i3 = fV
fp:
	o3 = m.G1
	if o3 == 0 {
		goto fq
	}
	fZ = i2
fr:
	o5 = m.G1
	i4 = 0
	if base.B2i32(o5 == i4)|base.B2i32(i3 == i4) != 0 {
		goto fs
	}
	i5 = cl
ft:
	o8 = m.G1
	if o8 == 0 {
		goto fu
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	pi = m.G1
	if pi == 1 {
		f = aQ
		g = aA
		h = aR
		i = c
		j = S
		k = cj
		l = d
		n = A
		o = ck
		p = aa
		q = B
		r = v
		s = x
		u = aY
		t = 18
		goto a
	}
	f0 = i6
	goto bI
fm:
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ - 16
	oR = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(oR)))
	oS = *(*int32)(unsafe.Add(a, uint32(dB)))
	oT = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	oU = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	oV = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	fW = oS
	fX = oT
	cl = oU
	i2 = oV
	goto fn
fv:
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(pa))) = 0
	pb = m.G2
	pc = m.G2
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	*(*int32)(unsafe.Add(a, uint32(pb))) = pd + 4
	pe = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(pe)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = fW
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = fX
	*(*int32)(unsafe.Add(a, uint32(dC)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(dC)+12)) = fZ
	pf = m.G2
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(pf))) = ph + 16
	i6 = 0
	goto D
fo:
	oX = m.G2
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(oX))) = oZ - 4
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	i3 = o2
	goto fp
fq:
	o4 = m.G0
	fY = o4 - 16
	m.G0 = fY
	*(*int32)(unsafe.Add(a, uint32(fY)+12)) = cl
	fZ = fY
	goto fr
fs:
	m.StepsLeft = b - 1
	o6 = Fn1733(m, fW, fX, cl)
	a = m.M
	b = m.StepsLeft
	o7 = m.G1
	if o7 == 1 {
		goto fv
	}
	i5 = o6
	goto ft
fu:
	m.G0 = fZ + 16
	i6 = i5
	goto D
bJ:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = f0
	i7 = 1
	goto bK
bM:
	pl = 3
	*(*uint8)(unsafe.Add(a, uint32(S)+8)) = uint8(pl)
	F = aQ
	gD = f1
	aU = f2
	e = c
	gE = S
	be = cj
	G = w
	y = d
	bf = A
	C = ck
	aB = aa
	aM = B
	H = v
	D = x
	L = aY
	goto x
bO:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = f3
	dK = d + 32
	goto bP
bQ:
	i8 = 0
	po = m.G1
	if po == 2 {
		goto fw
	}
	f4 = c
	f5 = 16904412
	cm = dK
	i9 = i8
fx:
	px = m.G1
	if px == 2 {
		goto fy
	}
	ja = i8
fz:
	pE = m.G1
	if pE == 0 {
		goto fA
	}
	f7 = i9
fB:
	pG = m.G1
	jb = 0
	if base.B2i32(pG == jb)|base.B2i32(ja == jb) != 0 {
		goto fC
	}
	jc = cm
fD:
	pJ = m.G1
	if pJ == 0 {
		goto fE
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	pT = m.G1
	if pT == 1 {
		f = dD
		g = dK
		h = dE
		i = c
		j = dF
		k = dG
		l = d
		n = dH
		o = dI
		p = dJ
		q = B
		r = v
		s = x
		u = e5
		t = 19
		goto a
	}
	f8 = jd
	goto bR
fw:
	pp = m.G2
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(pp))) = pr - 16
	ps = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(ps)))
	pt = *(*int32)(unsafe.Add(a, uint32(dL)))
	pu = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	pv = *(*int32)(unsafe.Add(a, uint32(dL)+8))
	pw = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	f4 = pt
	f5 = pu
	cm = pv
	i9 = pw
	goto fx
fF:
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = 0
	pM = m.G2
	pN = m.G2
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	*(*int32)(unsafe.Add(a, uint32(pM))) = pO + 4
	pP = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = f4
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = f5
	*(*int32)(unsafe.Add(a, uint32(dM)+8)) = cm
	*(*int32)(unsafe.Add(a, uint32(dM)+12)) = f7
	pQ = m.G2
	pR = m.G2
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	*(*int32)(unsafe.Add(a, uint32(pQ))) = pS + 16
	jd = 0
	goto E
fy:
	py = m.G2
	pz = m.G2
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	*(*int32)(unsafe.Add(a, uint32(py))) = pA - 4
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	ja = pD
	goto fz
fA:
	pF = m.G0
	f6 = pF - 16
	m.G0 = f6
	*(*int32)(unsafe.Add(a, uint32(f6)+12)) = cm
	f7 = f6
	goto fB
fC:
	m.StepsLeft = b - 1
	pH = Fn1733(m, f4, f5, cm)
	a = m.M
	b = m.StepsLeft
	pI = m.G1
	if pI == 1 {
		goto fF
	}
	jc = pH
	goto fD
fE:
	m.G0 = f7 + 16
	jd = jc
	goto E
bT:
	*(*int32)(unsafe.Add(a, uint32(d))) = cn
	goto bU
bV:
	je = 0
	pX = m.G1
	if pX == 2 {
		goto fG
	}
	f9 = c
	ga = 16871701
	co = d
	jf = je
fH:
	p6 = m.G1
	if p6 == 2 {
		goto fI
	}
	jg = je
fJ:
	qd = m.G1
	if qd == 0 {
		goto fK
	}
	gc = jf
fL:
	qf = m.G1
	jh = 0
	if base.B2i32(qf == jh)|base.B2i32(jg == jh) != 0 {
		goto fM
	}
	ji = co
fN:
	qi = m.G1
	if qi == 0 {
		goto fO
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	qs = m.G1
	if qs == 1 {
		f = dN
		g = dO
		h = dP
		i = c
		j = dQ
		k = dR
		l = d
		n = cn
		o = dS
		p = dT
		q = B
		r = v
		s = x
		u = e6
		t = 20
		goto a
	}
	jk = jj
	goto bW
fG:
	pY = m.G2
	pZ = m.G2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(pY))) = p0 - 16
	p1 = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(p1)))
	p2 = *(*int32)(unsafe.Add(a, uint32(dU)))
	p3 = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	p4 = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	p5 = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	f9 = p2
	ga = p3
	co = p4
	jf = p5
	goto fH
fP:
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(qk))) = 0
	ql = m.G2
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = qn + 4
	qo = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = f9
	*(*int32)(unsafe.Add(a, uint32(dV)+4)) = ga
	*(*int32)(unsafe.Add(a, uint32(dV)+8)) = co
	*(*int32)(unsafe.Add(a, uint32(dV)+12)) = gc
	qp = m.G2
	qq = m.G2
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	*(*int32)(unsafe.Add(a, uint32(qp))) = qr + 16
	jj = 0
	goto F
fI:
	p7 = m.G2
	p8 = m.G2
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	*(*int32)(unsafe.Add(a, uint32(p7))) = p9 - 4
	qa = m.G2
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	jg = qc
	goto fJ
fK:
	qe = m.G0
	gb = qe - 16
	m.G0 = gb
	*(*int32)(unsafe.Add(a, uint32(gb)+12)) = co
	gc = gb
	goto fL
fM:
	m.StepsLeft = b - 1
	qg = Fn1733(m, f9, ga, co)
	a = m.M
	b = m.StepsLeft
	qh = m.G1
	if qh == 1 {
		goto fP
	}
	ji = qg
	goto fN
fO:
	m.G0 = gc + 16
	jj = ji
	goto F
bX:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dW
	bn = gd
	aN = dW
	bo = 0
	bp = c
	cN = ge
	bq = gf
	br = w
	bs = d
	bt = gg
	bu = gh
	bv = gi
	bw = B
	bx = v
	by = x
	bP = hf
	goto h
bY:
	gm = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	jm = *(*int32)(unsafe.Add(a, uint32(gm)+4))
	jn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(jm)+4)) = jn
	dY = gm
	gn = jm
	dZ = jn
	goto bZ
b0:
	m.StepsLeft = b - 1
	qw = Fn1901(m, ad, dY)
	a = m.M
	b = m.StepsLeft
	qx = m.G1
	if qx == 1 {
		f = ba
		g = dY
		h = gn
		i = ad
		j = aj
		k = dZ
		l = aS
		n = cp
		o = bc
		p = cq
		q = cr
		r = dX
		s = bd
		u = bO
		t = 21
		goto a
	}
	aL = qw
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aL
	goto b3
b4:
	if aL == 0 {
		goto fQ
	}
	cs = 0
	jo = 1
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+76)))
	qA = base.B2i32(jp == cs)
	if jp == cs {
		d3 = aL
		cu = cs
		d4 = qA
		aT = jo
		goto n
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+80)))
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+77)))
	jr = base.B2i32(d0 == jq)
	if d0 == jq {
		d3 = jr
		cu = cs
		d4 = d0
		aT = jo
		goto n
	}
	gp = jr
	gq = cs
	gr = d0
	gs = 0
	goto b5
fQ:
	d3 = aL
	cu = 7
	d4 = dZ
	aT = 0
	goto n
b6:
	gt = 0
	qC = m.G1
	if qC == 2 {
		goto fR
	}
	gu = ad
	gv = 16873010
	ct = gt
	js = gt
fS:
	qL = m.G1
	if qL == 2 {
		goto fT
	}
	jt = gt
fU:
	qS = m.G1
	if qS == 0 {
		goto fV
	}
	gx = js
fW:
	qU = m.G1
	ju = 0
	if base.B2i32(qU == ju)|base.B2i32(jt == ju) != 0 {
		goto fX
	}
	jv = ct
fY:
	qX = m.G1
	if qX == 0 {
		goto fZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	q7 = m.G1
	if q7 == 1 {
		f = ba
		g = gp
		h = gq
		i = ad
		j = aj
		k = gr
		l = aS
		n = cp
		o = bc
		p = cq
		q = cr
		r = gs
		s = bd
		u = bO
		t = 22
		goto a
	}
	gy = jw
	goto b7
fR:
	qD = m.G2
	qE = m.G2
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	*(*int32)(unsafe.Add(a, uint32(qD))) = qF - 16
	qG = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(qG)))
	qH = *(*int32)(unsafe.Add(a, uint32(d1)))
	qI = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	qJ = *(*int32)(unsafe.Add(a, uint32(d1)+8))
	qK = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	gu = qH
	gv = qI
	ct = qJ
	js = qK
	goto fS
f0:
	qY = m.G2
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	*(*int32)(unsafe.Add(a, uint32(qZ))) = 0
	q0 = m.G2
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q0))) = q2 + 4
	q3 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(q3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = gu
	*(*int32)(unsafe.Add(a, uint32(d2)+4)) = gv
	*(*int32)(unsafe.Add(a, uint32(d2)+8)) = ct
	*(*int32)(unsafe.Add(a, uint32(d2)+12)) = gx
	q4 = m.G2
	q5 = m.G2
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	*(*int32)(unsafe.Add(a, uint32(q4))) = q6 + 16
	jw = 0
	goto G
fT:
	qM = m.G2
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(qM))) = qO - 4
	qP = m.G2
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	jt = qR
	goto fU
fV:
	qT = m.G0
	gw = qT - 16
	m.G0 = gw
	*(*int32)(unsafe.Add(a, uint32(gw)+12)) = ct
	gx = gw
	goto fW
fX:
	m.StepsLeft = b - 1
	qV = Fn1733(m, gu, gv, ct)
	a = m.M
	b = m.StepsLeft
	qW = m.G1
	if qW == 1 {
		goto f0
	}
	jv = qV
	goto fY
fZ:
	m.G0 = gx + 16
	jw = jv
	goto G
b8:
	*(*int32)(unsafe.Add(a, uint32(aS)+48)) = gy
	jx = 1
	goto b9
ca:
	jy = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(jy)+4))
	am = *(*int32)(unsafe.Add(a, uint32(d5)))
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(am)+12)))
	if jz != 0 {
		goto H
	}
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+85)))
	jA = *(*int32)(unsafe.Add(a, uint32(am)+232))
	if jA != 0 {
		goto f1
	}
f2:
	*(*uint8)(unsafe.Add(a, uint32(am)+4)) = uint8(ra)
H:
	jB = 0
	rc = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	gz = *(*int32)(unsafe.Add(a, uint32(rc)+4))
	if gz != 0 {
		goto f3
	}
	jD = jB
f4:
	rf = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(d5)+4)) = rf
	rg = int32(*(*uint16)(unsafe.Add(a, uint32(d5)+24)))
	rh = rg&65523 | jD
	*(*uint16)(unsafe.Add(a, uint32(d5)+24)) = uint16(rh)
	gA = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	if jz != 0 {
		goto f5
	}
	if gA&8 != 0 {
		goto f6
	}
	d6 = 2
f7:
	if gA&16 != 0 {
		goto f8
	}
	jE = d6 << 2
f9:
	jF = d6
	d7 = 0
	d8 = 1
	jG = jE | d6
ga:
	*(*uint8)(unsafe.Add(a, uint32(am)+11)) = uint8(jG)
	*(*uint8)(unsafe.Add(a, uint32(am)+10)) = uint8(jF)
	d9 = 0
	*(*uint8)(unsafe.Add(a, uint32(am)+9)) = uint8(d9)
	*(*uint8)(unsafe.Add(a, uint32(am)+8)) = uint8(d8)
	*(*uint8)(unsafe.Add(a, uint32(am)+7)) = uint8(d7)
	ri = 3
	*(*uint8)(unsafe.Add(a, uint32(aj)+8)) = uint8(ri)
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(am)+21)))
	gB = rj & 254
	gC = gB | base.B2i32(gA&32 == d9)
	*(*uint8)(unsafe.Add(a, uint32(am)+21)) = uint8(gC)
	rk = base.B2i32(aT == d9)
	if aT == d9 {
		F = ba
		gD = rk
		aU = cu
		e = ad
		gE = aj
		be = gC
		G = bb
		y = aS
		bf = gB
		C = bc
		aB = d7
		aM = d8
		H = aT
		D = bd
		L = bO
		goto x
	}
	jH = *(*int32)(unsafe.Add(a, uint32(aj)))
	if jH != 0 {
		goto gb
	}
	jI = 7
gc:
	jJ = jH
	jK = jI
	jL = gC
	jM = gB
	jN = d7
	jO = d8
	goto cb
f1:
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(jA)+43)))
	if rb == 2 {
		goto H
	}
	goto f2
f3:
	jC = *(*int32)(unsafe.Add(a, uint32(gz)+4))
	rd = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(jC)+4)) = rd
	re = int32(*(*uint16)(unsafe.Add(a, uint32(jC)+24)))
	jD = re & 12
	goto f4
f5:
	jF = 0
	d7 = 1
	d8 = jB
	jG = 0
	goto ga
f6:
	d6 = 3
	goto f7
f8:
	jE = 12
	goto f9
gb:
	jI = 0
	goto gc
cc:
	jP = *(*int32)(unsafe.Add(a, uint32(y)+60))
	ea = jP
	eb = base.B2i32(jP == 0)
	goto cd
ce:
	if eb != 0 {
		gH = ea
		ef = eb
		bh = be
		goto cr
	}
	aV = ea - 4
gd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(aV+3))))
	if rn != 0 {
		goto t
	}
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(aV+2))))
	if ro != 0 {
		goto t
	}
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(aV+1))))
	if rp != 0 {
		goto t
	}
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if rq == 0 {
		goto ge
	}
t:
	aV = aV - 1
	goto gd
ge:
	rr = *(*int32)(unsafe.Add(a, _consts[11]))
	bg = aV
	ec = base.B2i32(rr == 0)
	goto cf
cg:
	if ec != 0 {
		jU = ec
		gG = be
		goto cm
	}
	rt = *(*int32)(unsafe.Add(a, _consts[12]))
	ed = rt
	goto ch
ci:
	m.StepsLeft = b - 1
	rv = m.T0[ed].(func(*base.Module, int32) int32)(m, bg)
	a = m.M
	b = m.StepsLeft
	rw = m.G1
	if rw == 1 {
		f = F
		g = bg
		h = aU
		i = e
		j = ed
		k = be
		l = y
		n = bf
		o = C
		p = aB
		q = aM
		r = H
		s = D
		u = L
		t = 23
		goto a
	}
	gF = rv
	goto cj
ck:
	ry = 18705640
	jQ = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[13])) = jQ - gF
	rz = 18705676
	rA = *(*int32)(unsafe.Add(a, _consts[14]))
	jR = rA - 1
	*(*int32)(unsafe.Add(a, _consts[14])) = jR
	jS = jR
	jT = jQ
	goto cl
cn:
	rC = *(*int32)(unsafe.Add(a, _consts[15]))
	ee = rC
	goto co
cp:
	m.StepsLeft = b - 1
	m.T0[ee].(func(*base.Module, int32))(m, bg)
	a = m.M
	b = m.StepsLeft
	rE = m.G1
	if rE == 1 {
		f = F
		g = bg
		h = aU
		i = e
		j = ee
		k = gG
		l = y
		n = bf
		o = C
		p = aB
		q = aM
		r = H
		s = D
		u = L
		t = 24
		goto a
	}
	goto cq
cs:
	if aU != 0 {
		ex = gH
		I = aU
		cC = ef
		O = bh
		cD = bf
		T = aB
		U = aM
		goto o
	}
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if rG == 0 {
		goto gf
	}
	j3 = ef
	j4 = bh
	j5 = aB
	j6 = aM
gg:
	rP = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+200)) = uint8(rP)
	j7 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = j7 & -17
	rQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+202)))
	if rQ&8 != 0 {
		ac = y
		goto b
	}
	rR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	j8 = *(*int32)(unsafe.Add(a, uint32(rR)+12))
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(j8)+77)))
	*(*uint8)(unsafe.Add(a, uint32(e)+80)) = uint8(j9)
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(j8)+78)))
	ep = rS & 1
	eq = j9
	cx = j3
	cy = j4
	aW = j7
	bi = j5
	bj = j6
	goto ct
gf:
	gI = 1
	eg = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if eg <= 0 {
		cw = gI
		em = bh
		en = aB
		eo = aM
		goto u
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e)+16))
	jV = 0
	if eg != 1 {
		goto gh
	}
	gO = gI
	jZ = bh
	j0 = jV
	gP = aB
gi:
	el = *(*int32)(unsafe.Add(a, uint32(cv+j0<<4)+4))
	if el == 0 {
		cw = gO
		em = jZ
		en = gP
		eo = cv
		goto u
	}
	rN = *(*int32)(unsafe.Add(a, uint32(el)+4))
	j1 = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(rN)+4)) = j1
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(el)+9)))
	if rO != 0 {
		goto gj
	}
	j2 = gO
gk:
	cw = j2
	em = j1
	en = gP
	eo = cv
u:
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(cw)
	j3 = cw
	j4 = em
	j5 = en
	j6 = eo
	goto gg
gh:
	gJ = eg & 1
	gK = eg & 2147483646
	eh = cv + 20
	gL = gI
	jW = jV
gl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = *(*int32)(unsafe.Add(a, uint32(eh-16)))
	if ei != 0 {
		goto gm
	}
	gM = gL
gn:
	ej = *(*int32)(unsafe.Add(a, uint32(eh)))
	if ej != 0 {
		goto gp
	}
	ek = gM
gq:
	gN = jW + 2
	if gN != gK {
		eh = eh + 32
		gL = ek
		jW = gN
		goto gl
	}
	if gJ == 0 {
		cw = ek
		em = gK
		en = gJ
		eo = cv
		goto u
	}
	gO = ek
	jZ = gK
	j0 = gN
	gP = gJ
	goto gi
gm:
	rH = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	rI = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(rH)+4)) = rI
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(ei)+9)))
	if rJ != 0 {
		goto gr
	}
	jX = gL
gs:
	gM = jX
	goto gn
gr:
	jX = 0
	goto gs
gp:
	rK = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	rL = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(rK)+4)) = rL
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(ej)+9)))
	if rM != 0 {
		goto gt
	}
	jY = gM
gu:
	ek = jY
	goto gq
gt:
	jY = 0
	goto gu
gj:
	j2 = 0
	goto gk
cu:
	if ep != 0 {
		kc = ep
		kd = eq
		goto cA
	}
	cz = y + 48
	goto cv
cw:
	ka = 0
	m.StepsLeft = b - 1
	rV = Fn1844(m, e, ka, cz, ka)
	a = m.M
	b = m.StepsLeft
	rW = m.G1
	if rW == 1 {
		f = F
		g = cz
		h = eq
		i = e
		j = cx
		k = cy
		l = y
		n = aW
		o = C
		p = bi
		q = bj
		r = H
		s = D
		u = L
		t = 25
		goto a
	}
	er = rV
	goto cx
cy:
	kb = rX
	goto cz
cB:
	ke = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cA = ke
	es = base.B2i32(ke < 2)
	goto cC
cD:
	if es != 0 {
		kq = cA
		kr = es
		ks = cx
		kt = cy
		goto cR
	}
	kf = 4
	kg = cA<<(uint(kf)%32) - kf
	kh = cA + 1
	goto cE
cG:
	r1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	r2 = *(*int32)(unsafe.Add(a, uint32(r1+bk)))
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(r2)+78)))
	et = r3 & 1
	goto cH
cI:
	if et != 0 {
		kk = et
		gR = gQ
		goto cO
	}
	eu = bl - 2
	cB = y + 48
	goto cJ
cK:
	m.StepsLeft = b - 1
	r6 = Fn1844(m, e, eu, cB, 0)
	a = m.M
	b = m.StepsLeft
	r7 = m.G1
	if r7 == 1 {
		f = F
		g = bk
		h = eu
		i = e
		j = bl
		k = cB
		l = y
		n = aW
		o = C
		p = bi
		q = bj
		r = H
		s = D
		u = L
		t = 26
		goto a
	}
	ev = r6
	goto cL
cM:
	kj = r8
	goto cN
cP:
	kl = bk - 16
	ew = bl - 1
	km = base.B2i32(2 < uint32(ew))
	if 2 < uint32(ew) {
		bk = kl
		ki = km
		bl = ew
		gQ = gR
		goto cF
	}
	kn = kl
	ko = km
	kp = ew
	goto cQ
cS:
	if aW&1 != 0 {
		ac = y
		goto b
	}
	sb = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = sb & -2
	ac = y
	goto b
cT:
	cE = ex
	cF = cC
	ab = cD
	ky = O
	goto cU
cV:
	kz = sc
	goto cW
cX:
	sh = m.G1
	if base.B2i32(sh == 0)|base.B2i32(G == 27) != 0 {
		goto gv
	}
gw:
	sj = m.G1
	if sj == 0 {
		goto gx
	}
	kB = cF
gy:
	bm = kB
	goto cY
gv:
	m.StepsLeft = b - 1
	Fn1777(m, ab)
	a = m.M
	b = m.StepsLeft
	si = m.G1
	if si == 1 {
		f = F
		g = cE
		h = I
		i = e
		j = cF
		k = O
		l = y
		n = ab
		o = C
		p = T
		q = U
		r = H
		s = D
		u = L
		t = 27
		goto a
	}
	goto gw
gx:
	sk = *(*int32)(unsafe.Add(a, uint32(e)+16))
	gS = sk + cF
	kA = 0
	*(*int32)(unsafe.Add(a, uint32(gS)+12)) = kA
	*(*int32)(unsafe.Add(a, uint32(gS)+4)) = kA
	kB = gS
	goto gy
cZ:
	m.StepsLeft = b - 1
	Fn1744(m, e)
	a = m.M
	b = m.StepsLeft
	sm = m.G1
	if sm == 1 {
		f = F
		g = cE
		h = I
		i = e
		j = bm
		k = O
		l = y
		n = ab
		o = C
		p = T
		q = U
		r = H
		s = D
		u = L
		t = 28
		goto a
	}
	goto c0
c1:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cE
	gT = base.B2i32(I == 3082)
	goto c2
c3:
	if gT == 0 {
		goto gz
	}
gA:
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	ey = sq
	goto c4
gz:
	sp = base.B2i32(I != 7)
	if I != 7 {
		kU = sp
		eI = bm
		goto dz
	}
	goto gA
c5:
	if ey != 0 {
		cH = ey
		cI = bm
		goto f
	}
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+84)))
	if kC != 0 {
		cH = kC
		cI = bm
		goto f
	}
	ss = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+83)) = uint8(ss)
	st = *(*int32)(unsafe.Add(a, uint32(e)+220))
	if 0 < st {
		goto gB
	}
gC:
	gU = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+332)) = uint16(gU)
	su = *(*int32)(unsafe.Add(a, uint32(e)+328))
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = su + 1
	ez = *(*int32)(unsafe.Add(a, uint32(e)+288))
	kD = base.B2i32(ez == gU)
	if ez == gU {
		cH = ez
		cI = kD
		goto f
	}
	eA = ez
	gV = kD
	goto c6
gB:
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = 1
	goto gC
c7:
	m.StepsLeft = b - 1
	Fn1718(m, eA, 16779097, 0)
	a = m.M
	b = m.StepsLeft
	sw = m.G1
	if sw == 1 {
		f = F
		g = eA
		h = I
		i = e
		j = gV
		k = O
		l = y
		n = ab
		o = C
		p = T
		q = U
		r = H
		s = D
		u = L
		t = 29
		goto a
	}
	goto c8
c9:
	kE = *(*int32)(unsafe.Add(a, uint32(e)+288))
	*(*int32)(unsafe.Add(a, uint32(kE)+12)) = 7
	eB = *(*int32)(unsafe.Add(a, uint32(kE)+164))
	sy = base.B2i32(eB == 0)
	if eB == 0 {
		cH = eB
		cI = sy
		goto f
	}
	cG = eB
gD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = 7
	sz = *(*int32)(unsafe.Add(a, uint32(cG)+40))
	kF = sz + 1
	*(*int32)(unsafe.Add(a, uint32(cG)+40)) = kF
	gW = *(*int32)(unsafe.Add(a, uint32(cG)+164))
	if gW != 0 {
		cG = gW
		goto gD
	}
	kG = gW
	kH = kF
	goto da
db:
	kI = *(*int32)(unsafe.Add(a, uint32(y)+48))
	P = kI
	eC = base.B2i32(kI == 0)
	goto dc
dd:
	if eC != 0 {
		aX = eC
		goto g
	}
	sC = *(*int32)(unsafe.Add(a, uint32(e)+380))
	if uint32(sC) <= uint32(P) {
		goto gE
	}
	sD = *(*int32)(unsafe.Add(a, uint32(e)+372))
	if uint32(sD) <= uint32(P) {
		goto gF
	}
	sE = *(*int32)(unsafe.Add(a, uint32(e)+376))
	if !(uint32(P) < uint32(sE)) {
		kK = *(*int32)(unsafe.Add(a, uint32(e)+360))
		*(*int32)(unsafe.Add(a, uint32(P))) = kK
		*(*int32)(unsafe.Add(a, uint32(e)+360)) = P
		aX = kK
		goto g
	}
gE:
	sF = *(*int32)(unsafe.Add(a, uint32(e)+552))
	cJ = base.B2i32(sF == 0)
	goto de
gF:
	kJ = *(*int32)(unsafe.Add(a, uint32(e)+368))
	*(*int32)(unsafe.Add(a, uint32(P))) = kJ
	*(*int32)(unsafe.Add(a, uint32(e)+368)) = P
	aX = kJ
	goto g
df:
	kL = sG
	goto dg
dh:
	sH = m.G1
	if base.B2i32(sH == 0)|base.B2i32(G == 30) != 0 {
		goto gG
	}
gH:
	sJ = m.G1
	if sJ == 0 {
		aX = cJ
		goto g
	}
	goto di
gG:
	m.StepsLeft = b - 1
	Fn1656(m, e, P)
	a = m.M
	b = m.StepsLeft
	sI = m.G1
	if sI == 1 {
		f = F
		g = P
		h = I
		i = e
		j = cJ
		k = O
		l = y
		n = ab
		o = C
		p = T
		q = U
		r = H
		s = D
		u = L
		t = 30
		goto a
	}
	goto gH
dj:
	sL = *(*int32)(unsafe.Add(a, _consts[11]))
	eD = base.B2i32(sL == 0)
	goto dk
dl:
	if eD != 0 {
		kO = eD
		goto dr
	}
	sN = *(*int32)(unsafe.Add(a, _consts[12]))
	eE = sN
	goto dm
dn:
	m.StepsLeft = b - 1
	sP = m.T0[eE].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	b = m.StepsLeft
	sQ = m.G1
	if sQ == 1 {
		f = F
		g = P
		h = I
		i = e
		j = eE
		k = O
		l = y
		n = ab
		o = C
		p = T
		q = U
		r = H
		s = D
		u = L
		t = 31
		goto a
	}
	gX = sP
	goto do
dp:
	sS = 18705640
	sT = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[13])) = sT - gX
	sU = 18705676
	sV = *(*int32)(unsafe.Add(a, _consts[14]))
	kM = sV - 1
	*(*int32)(unsafe.Add(a, _consts[14])) = kM
	kN = kM
	goto dq
ds:
	sX = *(*int32)(unsafe.Add(a, _consts[15]))
	eF = sX
	goto dt
du:
	m.StepsLeft = b - 1
	m.T0[eF].(func(*base.Module, int32))(m, P)
	a = m.M
	b = m.StepsLeft
	sZ = m.G1
	if sZ == 1 {
		f = F
		g = P
		h = I
		i = e
		j = eF
		k = O
		l = y
		n = ab
		o = C
		p = T
		q = U
		r = H
		s = D
		u = L
		t = 32
		goto a
	}
	goto dv
dw:
	gY = 0
	s1 = m.G1
	if s1 == 2 {
		goto gI
	}
	gZ = e
	g0 = 16779097
	cK = gY
	kP = gY
gJ:
	ta = m.G1
	if ta == 2 {
		goto gK
	}
	kQ = gY
gL:
	th = m.G1
	if th == 0 {
		goto gM
	}
	g2 = kP
gN:
	tj = m.G1
	kR = 0
	if base.B2i32(tj == kR)|base.B2i32(kQ == kR) != 0 {
		goto gO
	}
	kS = cK
gP:
	tm = m.G1
	if tm == 0 {
		goto gQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	tw = m.G1
	if tw == 1 {
		f = F
		g = P
		h = I
		i = e
		j = aX
		k = O
		l = y
		n = ab
		o = C
		p = T
		q = U
		r = H
		s = D
		u = L
		t = 33
		goto a
	}
	g3 = kT
	goto dx
gI:
	s2 = m.G2
	s3 = m.G2
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	*(*int32)(unsafe.Add(a, uint32(s2))) = s4 - 16
	s5 = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(s5)))
	s6 = *(*int32)(unsafe.Add(a, uint32(eG)))
	s7 = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	s8 = *(*int32)(unsafe.Add(a, uint32(eG)+8))
	s9 = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	gZ = s6
	g0 = s7
	cK = s8
	kP = s9
	goto gJ
gR:
	tn = m.G2
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	*(*int32)(unsafe.Add(a, uint32(to))) = 0
	tp = m.G2
	tq = m.G2
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	*(*int32)(unsafe.Add(a, uint32(tp))) = tr + 4
	ts = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(ts)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = gZ
	*(*int32)(unsafe.Add(a, uint32(eH)+4)) = g0
	*(*int32)(unsafe.Add(a, uint32(eH)+8)) = cK
	*(*int32)(unsafe.Add(a, uint32(eH)+12)) = g2
	tt = m.G2
	tu = m.G2
	tv = *(*int32)(unsafe.Add(a, uint32(tu)))
	*(*int32)(unsafe.Add(a, uint32(tt))) = tv + 16
	kT = 0
	goto I
gK:
	tb = m.G2
	tc = m.G2
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	*(*int32)(unsafe.Add(a, uint32(tb))) = td - 4
	te = m.G2
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	tg = *(*int32)(unsafe.Add(a, uint32(tf)))
	kQ = tg
	goto gL
gM:
	ti = m.G0
	g1 = ti - 16
	m.G0 = g1
	*(*int32)(unsafe.Add(a, uint32(g1)+12)) = cK
	g2 = g1
	goto gN
gO:
	m.StepsLeft = b - 1
	tk = Fn1733(m, gZ, g0, cK)
	a = m.M
	b = m.StepsLeft
	tl = m.G1
	if tl == 1 {
		goto gR
	}
	kS = tk
	goto gP
gQ:
	m.G0 = g2 + 16
	kT = kS
	goto I
dA:
	kV = *(*int32)(unsafe.Add(a, uint32(y)+48))
	if kV != 0 {
		ae = F
		e0 = kV
		an = I
		J = e
		k6 = eI
		ao = O
		ap = G
		ak = y
		aq = ab
		ar = C
		as = T
		at = U
		au = H
		av = D
		aw = L
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = D
	eJ = y + 16
	goto dB
dC:
	kW = 0
	tA = m.G1
	if tA == 2 {
		goto gS
	}
	g4 = e
	g5 = 16817040
	cL = eJ
	kX = kW
gT:
	tJ = m.G1
	if tJ == 2 {
		goto gU
	}
	kY = kW
gV:
	tQ = m.G1
	if tQ == 0 {
		goto gW
	}
	g7 = kX
gX:
	tS = m.G1
	kZ = 0
	if base.B2i32(tS == kZ)|base.B2i32(kY == kZ) != 0 {
		goto gY
	}
	k0 = cL
gZ:
	tV = m.G1
	if tV == 0 {
		goto g0
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	t5 = m.G1
	if t5 == 1 {
		f = F
		g = eJ
		h = I
		i = e
		j = eI
		k = O
		l = y
		n = ab
		o = C
		p = T
		q = U
		r = H
		s = D
		u = L
		t = 34
		goto a
	}
	k2 = k1
	goto dD
gS:
	tB = m.G2
	tC = m.G2
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	*(*int32)(unsafe.Add(a, uint32(tB))) = tD - 16
	tE = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(tE)))
	tF = *(*int32)(unsafe.Add(a, uint32(eK)))
	tG = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	tH = *(*int32)(unsafe.Add(a, uint32(eK)+8))
	tI = *(*int32)(unsafe.Add(a, uint32(eK)+12))
	g4 = tF
	g5 = tG
	cL = tH
	kX = tI
	goto gT
g1:
	tW = m.G2
	tX = *(*int32)(unsafe.Add(a, uint32(tW)))
	*(*int32)(unsafe.Add(a, uint32(tX))) = 0
	tY = m.G2
	tZ = m.G2
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	*(*int32)(unsafe.Add(a, uint32(tY))) = t0 + 4
	t1 = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(t1)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = g4
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = g5
	*(*int32)(unsafe.Add(a, uint32(eL)+8)) = cL
	*(*int32)(unsafe.Add(a, uint32(eL)+12)) = g7
	t2 = m.G2
	t3 = m.G2
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)))
	*(*int32)(unsafe.Add(a, uint32(t2))) = t4 + 16
	k1 = 0
	goto J
gU:
	tK = m.G2
	tL = m.G2
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	*(*int32)(unsafe.Add(a, uint32(tK))) = tM - 4
	tN = m.G2
	tO = *(*int32)(unsafe.Add(a, uint32(tN)))
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	kY = tP
	goto gV
gW:
	tR = m.G0
	g6 = tR - 16
	m.G0 = g6
	*(*int32)(unsafe.Add(a, uint32(g6)+12)) = cL
	g7 = g6
	goto gX
gY:
	m.StepsLeft = b - 1
	tT = Fn1733(m, g4, g5, cL)
	a = m.M
	b = m.StepsLeft
	tU = m.G1
	if tU == 1 {
		goto g1
	}
	k0 = tT
	goto gZ
g0:
	m.G0 = g7 + 16
	k1 = k0
	goto J
dE:
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = eM
	bn = F
	aN = eM
	bo = I
	bp = e
	cN = g8
	bq = O
	br = G
	bs = y
	bt = ab
	bu = C
	bv = T
	bw = U
	bx = H
	by = D
	bP = L
	goto h
dF:
	t8 = *(*int32)(unsafe.Add(a, uint32(cM)+48))
	k3 = t8
	goto dG
dH:
	k4 = base.B2i32(aN == 0)
	if aN == 0 {
		aC = bn
		bA = aN
		W = bo
		bB = bp
		bC = k4
		bD = bq
		bE = br
		aD = bs
		bF = bt
		bG = bu
		bH = bv
		bI = bw
		bJ = bx
		bK = by
		bQ = bP
		goto d
	}
	k5 = k4
	goto dI
dK:
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = 1
	ub = *(*int32)(unsafe.Add(a, uint32(ae)))
	cO = ub
	goto dL
dM:
	k7 = 1
	m.StepsLeft = b - 1
	ud = Fn1722(m, cO, e0, -1, k7, -1)
	a = m.M
	b = m.StepsLeft
	ue = m.G1
	if ue == k7 {
		f = ae
		g = e0
		h = an
		i = J
		j = cO
		k = ao
		l = ak
		n = aq
		o = ar
		p = as
		q = at
		r = au
		s = av
		u = aw
		t = 35
		goto a
	}
	k8 = ud
	goto dN
dO:
	g9 = *(*int32)(unsafe.Add(a, uint32(ak)+48))
	if g9 == 0 {
		aC = ae
		bA = g9
		W = an
		bB = J
		bC = cO
		bD = ao
		bE = ap
		aD = ak
		bF = aq
		bG = ar
		bH = as
		bI = at
		bJ = au
		bK = av
		bQ = aw
		goto d
	}
	K = g9
	bz = base.B2i32(J == 0)
	goto dP
dQ:
	if bz != 0 {
		cP = bz
		goto y
	}
	uh = *(*int32)(unsafe.Add(a, uint32(J)+380))
	if uint32(uh) <= uint32(K) {
		goto g2
	}
	ui = *(*int32)(unsafe.Add(a, uint32(J)+372))
	if uint32(ui) <= uint32(K) {
		goto g3
	}
	uk = *(*int32)(unsafe.Add(a, uint32(J)+376))
	if !(uint32(K) < uint32(uk)) {
		ul = *(*int32)(unsafe.Add(a, uint32(J)+360))
		*(*int32)(unsafe.Add(a, uint32(K))) = ul
		*(*int32)(unsafe.Add(a, uint32(J)+360)) = K
		aC = ae
		bA = K
		W = an
		bB = J
		bC = bz
		bD = ao
		bE = ap
		aD = ak
		bF = aq
		bG = ar
		bH = as
		bI = at
		bJ = au
		bK = av
		bQ = aw
		goto d
	}
g2:
	k9 = *(*int32)(unsafe.Add(a, uint32(J)+552))
	la = base.B2i32(k9 == 0)
	if k9 == 0 {
		cP = la
		goto y
	}
	e1 = la
	goto dR
g3:
	uj = *(*int32)(unsafe.Add(a, uint32(J)+368))
	*(*int32)(unsafe.Add(a, uint32(K))) = uj
	*(*int32)(unsafe.Add(a, uint32(J)+368)) = K
	aC = ae
	bA = K
	W = an
	bB = J
	bC = bz
	bD = ao
	bE = ap
	aD = ak
	bF = aq
	bG = ar
	bH = as
	bI = at
	bJ = au
	bK = av
	bQ = aw
	goto d
dS:
	m.StepsLeft = b - 1
	Fn1656(m, J, K)
	a = m.M
	b = m.StepsLeft
	un = m.G1
	if un == 1 {
		f = ae
		g = K
		h = an
		i = J
		j = e1
		k = ao
		l = ak
		n = aq
		o = ar
		p = as
		q = at
		r = au
		s = av
		u = aw
		t = 36
		goto a
	}
	goto dT
dU:
	uq = *(*int32)(unsafe.Add(a, _consts[11]))
	e2 = base.B2i32(uq == 0)
	goto dV
dW:
	if e2 != 0 {
		ld = e2
		hb = cP
		goto d2
	}
	us = *(*int32)(unsafe.Add(a, _consts[12]))
	e3 = us
	goto dX
dY:
	m.StepsLeft = b - 1
	uu = m.T0[e3].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	b = m.StepsLeft
	uv = m.G1
	if uv == 1 {
		f = ae
		g = K
		h = an
		i = e3
		j = cP
		k = ao
		l = ak
		n = aq
		o = ar
		p = as
		q = at
		r = au
		s = av
		u = aw
		t = 37
		goto a
	}
	ha = uu
	goto dZ
d0:
	ux = 18705640
	uy = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[13])) = uy - ha
	uz = 18705676
	uA = *(*int32)(unsafe.Add(a, _consts[14]))
	lb = uA - 1
	*(*int32)(unsafe.Add(a, _consts[14])) = lb
	lc = lb
	goto d1
d3:
	uC = *(*int32)(unsafe.Add(a, _consts[15]))
	e4 = uC
	goto d4
d5:
	m.StepsLeft = b - 1
	m.T0[e4].(func(*base.Module, int32))(m, K)
	a = m.M
	b = m.StepsLeft
	uE = m.G1
	if uE == 1 {
		f = ae
		g = K
		h = an
		i = e4
		j = hb
		k = ao
		l = ak
		n = aq
		o = ar
		p = as
		q = at
		r = au
		s = av
		u = aw
		t = 38
		goto a
	}
	goto d6
d7:
	if W == 0 {
		ac = aD
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = W
	uG = *(*int32)(unsafe.Add(a, uint32(aC)))
	uH = int32(*(*uint8)(unsafe.Add(a, uint32(uG)+16)))
	if uH&1 == 0 {
		ac = aD
		goto b
	}
	switch W - 100 {
	case 0:
		goto g4
	case 1:
		goto g5
	default:
	}
	if W == 516 {
		bM = 16925572
		bN = W
		goto e
	}
	le = 16824015
	bL = W & 255
	if 28 < uint32(bL) {
		bM = le
		bN = bL
		goto e
	}
	if int32(1)<<(uint(bL)%32)&21037060 != 0 {
		bM = le
		bN = bL
		goto e
	}
	uI = *(*int32)(unsafe.Add(a, uint32(bL<<2)+uint32(_consts[16])))
	bM = uI
	bN = bL
e:
	hc = bM
	lf = bN
	goto d8
g5:
	bM = 16880933
	bN = W
	goto e
g4:
	bM = 16880911
	bN = W
	goto e
d9:
	lg = 1
	m.StepsLeft = b - 1
	Fn1793(m, aC, hc, -1, lg, 0)
	a = m.M
	b = m.StepsLeft
	uK = m.G1
	if uK == lg {
		f = aC
		g = hc
		h = lf
		i = bB
		j = bC
		k = bD
		l = aD
		n = bF
		o = bG
		p = bH
		q = bI
		r = bJ
		s = bK
		u = bQ
		t = 39
		goto a
	}
	goto ea
eb:
	m.G0 = ac - -64
	goto ec
}
func Fn4457(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, sO, sP, sQ, sR, sS, an, sT, sU, sV, sW, sX, sY, sZ, s0, s1 int32
	var f, c, lA, lB, lC, E, lD, F, G, s2, s3, s4, s5, s6, s7, s8 int32
	var j, s9, ta, lE, lF, lG, n, z, d, A, tb, tc, lH, lI, td, te int32
	var tf, c5, tg, lJ, th, ti, tj, bs, tk, tl, lK, tm, tn, to, lL, tp int32
	var tq, lM, tr, c6, ts, fK, tt, tu, tv, tw, tx, lN, ty, tz, av, lO int32
	var tA, tB, tC, tD, tE, tF, tG, fL, tH, tI, tJ, tK, lP, c7, lQ, tL int32
	var lR, tM, lS, tN, tO, tP, lT, tQ, lU, tR, tS, tT, tU, tV, tW, lV int32
	var tX, tY, tZ, t0, t1, c8, t2, lW, lX, bt, lY, lZ, t3, t4, aQ, cc int32
	var t5, fM, t6, t7, t8, t9, ua, l2, ub, uc, aw, l3, ud, ue, uf, ug int32
	var uh, ui, uj, fN, uk, ul, um, un, l4, c9, l5, uo, l6, up, l7, uq int32
	var ur, us, l8, ut, l9, uu, uv, uw, ux, uy, uz, ma, uA, uB, uC, uD int32
	var uE, fO, uF, aR, mb, mc, uG, md, me, fP, uH, ax, mf, fQ, uI, mg int32
	var mh, mi, fR, fS, mj, uJ, cd, uK, x, da, bu, bv, mk, uL, ml, uM int32
	var mm, db, mn, mo, fT, mp, fU, dc, mq, mr, fV, uN, ms, mt, uO, mu int32
	var uP, mv, dd, mw, mx, fW, my, fX, de, mz, mA, fY, mB, df, mC, mD int32
	var fZ, mE, f0, dg, mF, mG, f1, mH, ce, uQ, uR, mI, uS, uT, uU, uV int32
	var mJ, uW, v, dh, bw, bx, mK, uX, mL, uY, mM, di, mN, mO, f2, mP int32
	var f3, dj, mQ, mR, f4, uZ, mS, mT, u0, mU, u1, mV, dk, mW, mX, f5 int32
	var mY, f6, dl, mZ, m0, f7, m1, dm, m2, m3, f8, m4, f9, dn, m5, m6 int32
	var ga, m7, m8, Z, cf, do, dp, dq, u2, m9, u3, u4, u5, na, u6, nb int32
	var nc, nd, gb, gc, ne, u7, cg, u8, y, dr, by, bz, nf, u9, ng, va int32
	var nh, ds, ni, nj, gd, nk, ge, dt, nl, nm, gf, vb, nn, no, vc, np int32
	var vd, nq, du, nr, ns, gg, nt, gh, dv, nu, nv, gi, nw, dw, nx, ny int32
	var gj, nz, gk, dx, nA, nB, gl, nC, ch, ve, vf, nD, vg, vh, vi, vj int32
	var nE, vk, w, dy, bA, bB, nF, vl, nG, vm, nH, dz, nI, nJ, gm, nK int32
	var gn, dA, nL, nM, gp, vn, nN, nO, vo, nP, vp, nQ, dB, nR, nS, gq int32
	var nT, gr, dC, nU, nV, gs, nW, dD, nX, nY, gt, nZ, gu, dE, n0, n1 int32
	var gv, n2, vq, gw, vr, dF, dG, n3, n4, n5, vs, n6, vt, vu, gx, vv int32
	var dH, n7, n8, n9, oa, ob, vw, dI, vx, vy, vz, vA, oc, od, gy, gz int32
	var gA, gB, vB, dJ, vC, bC, gC, vD, vE, vF, vG, vH, vI, oe, vJ, vK int32
	var ao, of, vL, vM, vN, vO, vP, vQ, vR, og, vS, oh, gD, vT, gE, vU int32
	var gF, vV, oi, vW, vX, vY, gG, vZ, oj, gH, gI, ok, v0, ci, v1, v2 int32
	var dK, v3, ol, gJ, v4, v5, v6, v7, v8, v9, wa, om, wb, wc, wd, on int32
	var we, gK, wf, wg, gL, wh, dL, dM, oo, op, oq, wi, or, wj, wk, os int32
	var wl, dN, ot, gM, gN, gO, gP, wm, dO, wn, wo, wp, wq, bD, wr, ws int32
	var dP, ou, ov, ow, ox, oy, wt, dQ, dR, gQ, gR, gS, gT, gU, wu, dS int32
	var wv, ww, wx, cj, dT, oz, oA, oB, oC, oD, wy, dU, o, p, q, r int32
	var s, t, u, wz, oE, wA, wB, wC, wD, wE, gV, wF, wG, wH, oF, K int32
	var oG, wI, wJ, wK, wL, wM, wN, wO, B, wP, oH, aa, ap, wQ, dV, oI int32
	var oJ, oK, wR, wS, dW, dX, ck, wT, oL, oM, oN, dY, wU, wV, wW, wX int32
	var wY, gW, wZ, w0, w1, gX, oO, gY, w2, w3, w4, w5, w6, w7, w8, gZ int32
	var w9, xa, oP, ay, oQ, xb, oR, g0, g1, xc, g2, xd, oS, xe, xf, g3 int32
	var xg, oT, xh, oU, xi, xj, oV, oW, xk, xl, xm, xn, xo, xp, g4, xq int32
	var xr, xs, oX, xt, oY, xu, az, aq, aA, xv, xw, xx, xy, xz, xA, C int32
	var xB, xC, xD, xE, xF, xG, xH, xI, xJ, xK, xL, xM, xN, xO, xP, xQ int32
	var g5, dZ, cl, bE, bF, oZ, bG, o0, ab, bH, cm, bI, bJ, bK, bL, bM int32
	var xR, xS, xT, xU, xV, xW, xX, aS, xY, xZ, o1, cn, H, x0, d0, o2 int32
	var aT, co, cp, x1, o3, o4, x2, g6, x3, x4, d1, g7, d2, o5, o6, o7 int32
	var o8, o9, cq, d3, pa, g8, g9, ha, hb, pb, hc, cr, hd, pc, he, hf int32
	var x5, pd, pe, cs, d4, aU, x6, pf, L, pg, ph, aV, aW, hg, pi, d5 int32
	var d6, d7, I, aB, x7, pj, hh, pk, x8, x9, pl, J, d8, hi, pm, pn int32
	var po, hj, aC, pp, ya, hk, pq, pr, ps, pt, pu, pv, pw, px, py, pz int32
	var pA, pB, pC, yb, aD, yc, yd, ye, yf, yg, yh, pD, pE, hl, pF, yi int32
	var hm, hn, pG, pH, d9, ho, hp, ea, pI, pJ, pK, pL, pM, hq, pN, pO int32
	var hr, pP, pQ, hs, pR, pS, yj, ht, eb, bN, N, O, hu, yk, bO, pT int32
	var hv, yl, hw, hx, ec, pU, pV, hy, pW, pX, hz, hA, hB, pY, pZ, p0 int32
	var hC, hD, hE, p1, p2, p3, p4, ym, p5, yn, p6, yo, hF, ac, ed, yp int32
	var p7, yq, yr, p8, ys, ee, p9, yt, hG, hH, ef, qa, qb, hI, qc, qd int32
	var hJ, hK, hL, qe, qf, qg, hM, hN, hO, qh, qi, qj, qk, yu, ql, yv int32
	var qm, yw, hP, yx, yy, qn, qo, aX, aY, aZ, yz, bP, bQ, bR, bS, bT int32
	var ct, bU, bV, bW, bX, yA, eg, qp, qq, qr, yB, yC, qs, a0, a1, h int32
	var a2, a3, hQ, a4, a5, hR, hS, eh, a6, a7, a8, a9, ba, ar, bb, bc int32
	var bd, be, bf, ad, bg, bh, bi, bj, bk, bl, bm, bn, bo, yD, qt, qu int32
	var qv, qw, qx, qy, qz, qA, hT, yE, yF, hU, hV, qB, bp, yG, yH, yI int32
	var yJ, bq, yK, qC, cu, yL, hW, yM, yN, qD, hX, hY, qE, ei, cv, yO int32
	var yP, yQ, yR, yS, hZ, yT, yU, ej, qF, qG, h0, ek, qH, qI, yV, h1 int32
	var qJ, yW, qK, qL, h2, yX, bY, qM, qN, yY, yZ, y0, el, em, qO, qP int32
	var qQ, h3, qR, y1, y2, y3, y4, bZ, qS, h4, qT, qU, h5, qV, h6, y5 int32
	var qW, qX, qY, qZ, q0, en, eo, h7, ep, eq, h8, er, es, h9, ia, ib int32
	var ic, et, eu, ev, ew, id, ex, ey, ez, eA, eB, ie, ig, ih, ii, ij int32
	var eC, ik, il, im, in, y6, io, ip, iq, ir, is, it, iu, iv, iw, eD int32
	var ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM int32
	var iN, iO, iP, iQ, iR, iS, y7, q1, y8, y9, za, zb, zc, q2, zd, ze int32
	var iT, q3, zf, zg, zh, zi, zj, zk, zl, q4, zm, zn, eE, zo, iU, iV int32
	var zp, q5, zq, zr, zs, zt, zu, zv, zw, zx, q6, zy, zz, zA, q7, zB int32
	var zC, iW, iX, iY, iZ, i0, i1, i2, i3, eF, i4, i5, i6, i7, i8, i9 int32
	var ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp int32
	var jq, zD, q8, zE, zF, zG, zH, zI, q9, zJ, zK, jr, ra, zL, zM, zN int32
	var zO, zP, zQ, zR, rb, zS, zT, eG, zU, js, jt, zV, rc, zW, zX, zY int32
	var zZ, z0, z1, z2, z3, rd, z4, z5, z6, z7, z8, ju, jv, jw, jx, jy int32
	var jz, jA, jB, eH, jC, eI, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM int32
	var jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, z9, re, Aa, Ab, Ac int32
	var Ad, Ae, rf, Af, Ag, jY, rg, Ah, Ai, Aj, Ak, Al, Am, An, rh, Ao int32
	var Ap, eJ, Aq, jZ, j0, Ar, ri, As, At, Au, Av, Aw, Ax, Ay, Az, rj int32
	var AA, AB, AC, AD, AE, j1, j2, rk, j3, j4, rl, j5, j6, j7, rm, rn int32
	var ro, j8, j9, ka, kb, rp, kc, eK, kd, ke, kf, rq, rr, rs, rt, ru int32
	var kg, rv, rw, rx, ry, AF, AG, AH, AI, cw, cx, cy, cz, cA, cB, cC int32
	var cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, AJ, AK, AL, AM, AN, AO, D int32
	var AP, AQ, AR, eL, eM, eN, eO, eP, eQ, kh, eR, eS, eT, eU, eV, eW int32
	var eX, eY, rz, AS, ki, kj, kk, rA, kl, rB, rC, km, kn, ko, rD, kp int32
	var kq, kr, ks, AT, eZ, e0, e1, kt, e2, e3, ku, e4, e5, e6, kv, e7 int32
	var e8, e9, fa, AU, rE, AV, AW, AX, AY, AZ, A0, A1, kw, A2, A3, A4 int32
	var A5, A6, A7, A8, rF, A9, kx, rG, rH, ky, rI, Ba, Bb, rJ, Bc, Bd int32
	var Be, Bf, Bg, Bh, Bi, Bj, rK, Bk, Bl, Bm, Bn, Bo, Bp, Bq, kz, kA int32
	var kB, rL, kC, kD, rM, kE, kF, kG, rN, kH, kI, kJ, kK, Br, Bs, b0 int32
	var b1, b2, rO, b3, b4, rP, b5, b6, b7, fb, b8, b9, ca, cb, Bt, Bu int32
	var Bv, Bw, fc, fd, fe, rQ, ff, kL, rR, fg, fh, fi, kM, fj, fk, fl int32
	var fm, Bx, By, kN, kO, kP, rS, kQ, fn, rT, kR, kS, kT, rU, kU, kV int32
	var kW, kX, Bz, BA, BB, kY, kZ, k0, rV, k1, k2, rW, k3, k4, k5, rX int32
	var k6, k7, k8, k9, BC, BD, BE, rY, rZ, r0, r1, r2, r3, r4, r5, r6 int32
	var r7, r8, r9, BF, BG, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, BH int32
	var BI, BJ, BK, BL, BM, la, BN, BO, BP, ae, af, ag, ah, ai, aj, as int32
	var ak, at, al, am, BQ, lb, lc, ld, sa, le, sb, sc, sd, se, sf, sg int32
	var BR, lf, fD, fE, fF, br, lg, lh, li, sh, lj, lk, BS, BT, BU, BV int32
	var ll, fG, lm, si, ln, sj, sk, sl, sm, sn, so, BW, c2, BX, BY, BZ int32
	var B0, B1, c3, B2, B3, B4, B5, B6, sp, aP, sq, sr, ss, B7, B8, B9 int32
	var Ca, Cb, Cc, Cd, st, Ce, fH, Cf, Cg, lo, su, sv, sw, lp, Ch, sx int32
	var sy, lq, lr, Ci, sz, ls, Cj, sA, Ck, Cl, lt, Cm, Cn, Co, Cp, Cq int32
	var Cr, Cs, Ct, Cu, c4, Cv, Cw, Cx, Cy, k, g, l, i, Cz, CA, lu int32
	var CB, fI, fJ, sB, sC, sD, CC, sE, CD, CE, lv, CF, sF, lw, lx, CG int32
	var sG, ly, lz, CH, P, Q, R, S, T, U, V, W, X, Y, CI, CJ int32
	var CK, CL, CM, CN, au, CO, CP, CQ int32
	var sH, sI, sJ, sK, sL, sM, sN, CR int64
	e = 0
	sO = m.G1
	if sO == 2 {
		goto S
	}
	f = l0
	c = l1
	lA = e
	lB = e
	lC = e
	E = e
	lD = e
	F = e
	G = e
T:
	s2 = m.G1
	if s2 == 2 {
		goto U
	}
	j = e
V:
	s9 = m.G1
	if s9 == 0 {
		goto W
	}
	n = lA
	z = lB
	d = lC
	A = lD
X:
	tb = m.G1
	if tb == 0 {
		goto Y
	}
Z:
	tc = m.G1
	lH = 0
	if base.B2i32(tc == lH)|base.B2i32(j == lH) != 0 {
		goto aa
	}
ab:
	te = m.G1
	if te == 0 {
		goto ac
	}
ad:
	tf = m.G1
	if tf == 0 {
		goto ae
	}
	c5 = z
af:
	tg = m.G1
	if base.B2i32(tg == 0)|base.B2i32(j == 1) != 0 {
		goto ag
	}
ah:
	ti = m.G1
	if ti == 0 {
		goto ai
	}
	lK = c5
aj:
	tm = m.G1
	if tm == 0 {
		goto ak
	}
	lL = lK
al:
	tp = m.G1
	if tp == 0 {
		goto am
	}
	lM = lL
an:
	tr = m.G1
	if tr == 0 {
		goto ao
	}
	c6 = lM
ap:
	ts = m.G1
	if base.B2i32(ts == 0)|base.B2i32(j == 2) != 0 {
		goto aq
	}
ar:
	t1 = m.G1
	if t1 == 0 {
		goto as
	}
	lW = n
	lX = c6
at:
	bt = lW
	lY = lX
	lZ = A
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t3 = m.G1
	if t3 == 0 {
		goto av
	}
	aQ = lY
	cc = lZ
aw:
	t5 = m.G1
	if base.B2i32(t5 == 0)|base.B2i32(j == 3) != 0 {
		goto ax
	}
ay:
	uE = m.G1
	if uE == 0 {
		goto az
	}
	fO = bt
aA:
	uF = m.G1
	if uF == 0 {
		k = f
		g = c
		l = fO
		i = d
		goto a
	}
	aR = fO
	mb = aQ
	mc = cc
aB:
	uG = m.G1
	if uG == 0 {
		goto aC
	}
	Z = mb
	cf = E
	do = mc
	dp = F
	dq = G
aD:
	u2 = m.G1
	if do != 0 {
		goto aE
	}
	m9 = 1
aF:
	if m9 != 0 {
		goto aG
	}
aH:
	vq = m.G1
	if vq == 0 {
		goto aI
	}
	dH = aR
	n7 = Z
	n8 = cf
	n9 = do
	oa = dp
	ob = dq
aJ:
	vw = m.G1
	if vw == 0 {
		goto aK
	}
	oc = dH
	od = n7
	gy = n8
	gz = n9
	gA = oa
	gB = ob
aL:
	vB = m.G1
	if vB == 0 {
		goto aM
	}
	bC = oc
	gC = od
aN:
	vD = m.G1
	if base.B2i32(vD == 0)|base.B2i32(j == 5) != 0 {
		goto aO
	}
	gK = gC
aP:
	wf = m.G1
	if wf == 0 {
		goto aQ
	}
	dN = bC
	ot = gK
	gM = gy
	gN = gz
	gO = gA
	gP = gB
aR:
	wm = m.G1
	if wm == 0 {
		goto aS
	}
	dO = ot
aT:
	wn = m.G1
	if base.B2i32(wn == 0)|base.B2i32(j == 6) != 0 {
		goto aU
	}
aV:
	wp = m.G1
	if wp == 0 {
		goto aW
	}
	dP = dN
	ou = dO
	ov = gM
	ow = gN
	ox = gO
	oy = gP
aX:
	wt = m.G1
	if wt == 0 {
		goto aY
	}
	dR = dP
	gQ = ou
	gR = ov
	gS = ow
	gT = ox
	gU = oy
aZ:
	wu = m.G1
	if wu == 0 {
		goto a0
	}
	dS = f
a1:
	wv = m.G1
	if base.B2i32(wv == 0)|base.B2i32(j == 7) != 0 {
		goto a2
	}
a3:
	wx = m.G1
	if wx == 0 {
		goto a4
	}
	cj = dS
	dT = dR
	oz = gQ
	oA = gR
	oB = gS
	oC = gT
	oD = gU
a5:
	wy = m.G1
	if wy == 0 {
		goto a6
	}
	o = cj
	p = dT
	q = oz
	r = oA
	s = oB
	t = oC
	u = oD
a7:
	wz = m.G1
	if base.B2i32(wz == 0)|base.B2i32(j == 8) != 0 {
		goto a8
	}
	lb = o
	lc = c
	ld = p
	sa = q
	le = d
	sb = r
	sc = j
	sd = s
	se = e
	sf = t
	sg = u
a9:
	BR = m.G1
	if BR == 0 {
		k = lb
		g = lc
		l = ld
		i = le
		goto a
	}
	lf = lb
	fD = lc
	fE = ld
	fF = sa
	br = le
	lg = sb
	lh = sc
	li = sd
	sh = se
	lj = sf
	lk = sg
ba:
	BS = m.G1
	if BS == 0 {
		goto bb
	}
bc:
	BT = m.G1
	if base.B2i32(BT == 0)|base.B2i32(lh == 9) != 0 {
		goto bd
	}
be:
	BV = m.G1
	if BV == 0 {
		goto bf
	}
	ll = lf
	fG = fD
	lm = fE
	si = fF
	ln = br
	sj = lg
	sk = lh
	sl = li
	sm = sh
	sn = lj
	so = lk
bg:
	BW = m.G1
	if base.B2i32(BW == 0)|base.B2i32(sk == 10) != 0 {
		goto bh
	}
bi:
	k = ll
	g = fG
	l = lm
	i = ln
a:
	Cz = m.G1
	if Cz == 0 {
		goto bj
	}
	sF = l
bk:
	lw = sF
	lx = i
A:
	CG = m.G1
	if CG != 0 {
		goto bl
	}
	sG = 0
bm:
	ly = lx
	lz = sG
B:
	CH = m.G1
	if CH == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	sP = m.G2
	sQ = m.G2
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)))
	*(*int32)(unsafe.Add(a, uint32(sP))) = sR - 36
	sS = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(sS)))
	sT = *(*int32)(unsafe.Add(a, uint32(an)))
	sU = *(*int32)(unsafe.Add(a, uint32(an)+8))
	sV = *(*int32)(unsafe.Add(a, uint32(an)+12))
	sW = *(*int32)(unsafe.Add(a, uint32(an)+16))
	sX = *(*int32)(unsafe.Add(a, uint32(an)+20))
	sY = *(*int32)(unsafe.Add(a, uint32(an)+24))
	sZ = *(*int32)(unsafe.Add(a, uint32(an)+28))
	s0 = *(*int32)(unsafe.Add(a, uint32(an)+32))
	s1 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	f = sT
	c = s1
	lA = sU
	lB = sV
	lC = sW
	E = sX
	lD = sY
	F = sZ
	G = s0
	goto T
b:
	CI = m.G2
	CJ = *(*int32)(unsafe.Add(a, uint32(CI)))
	*(*int32)(unsafe.Add(a, uint32(CJ))) = Y
	CK = m.G2
	CL = m.G2
	CM = *(*int32)(unsafe.Add(a, uint32(CL)))
	*(*int32)(unsafe.Add(a, uint32(CK))) = CM + 4
	CN = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(CN)))
	*(*int32)(unsafe.Add(a, uint32(au))) = P
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(au)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(au)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(au)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(au)+32)) = X
	CO = m.G2
	CP = m.G2
	CQ = *(*int32)(unsafe.Add(a, uint32(CP)))
	*(*int32)(unsafe.Add(a, uint32(CO))) = CQ + 36
	m.StepsLeft = b
	return 0
U:
	s3 = m.G2
	s4 = m.G2
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	*(*int32)(unsafe.Add(a, uint32(s3))) = s5 - 4
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)))
	j = s8
	goto V
W:
	ta = m.G0
	lE = ta - 48
	m.G0 = lE
	lF = *(*int32)(unsafe.Add(a, uint32(c)))
	lG = lF & 31
	n = lF
	z = lG
	d = lE
	A = lG - 1
	goto X
Y:
	switch A {
	case 0, 3, 13, 14, 19, 29:
		k = f
		g = c
		l = n
		i = d
		goto a
	case 1, 2:
		goto ad
	case 4:
		ll = f
		fG = c
		lm = n
		si = z
		ln = d
		sj = E
		sk = j
		sl = A
		sm = e
		sn = F
		so = G
		goto bg
	case 5:
		lM = z
		goto an
	case 6:
		lK = z
		goto aj
	case 7:
		lL = z
		goto al
	case 8:
		cj = f
		dT = n
		oz = z
		oA = E
		oB = A
		oC = F
		oD = G
		goto a5
	case 9:
		dP = n
		ou = z
		ov = E
		ow = A
		ox = F
		oy = G
		goto aX
	case 10:
		oc = n
		od = z
		gy = E
		gz = A
		gA = F
		gB = G
		goto aL
	case 11:
		aR = n
		mb = z
		mc = A
		goto aB
	case 12:
		dH = n
		n7 = z
		n8 = E
		n9 = A
		oa = F
		ob = G
		goto aJ
	default:
		lf = f
		fD = c
		fE = n
		fF = z
		br = d
		lg = E
		lh = j
		li = A
		sh = e
		lj = F
		lk = G
		goto ba
	case 16, 17, 18, 20:
	case 25:
		o = f
		p = n
		q = z
		r = E
		s = A
		t = F
		u = G
		goto a7
	case 26:
		dR = n
		gQ = z
		gR = E
		gS = A
		gT = F
		gU = G
		goto aZ
	case 27:
		dN = n
		ot = z
		gM = E
		gN = A
		gO = F
		gP = G
		goto aR
	}
	goto Z
aa:
	lI = 0
	m.StepsLeft = b - 1
	Fn3982(m, 16797924, lI)
	a = m.M
	b = m.StepsLeft
	td = m.G1
	if td == 1 {
		P = f
		Q = c
		R = n
		S = z
		T = d
		U = E
		V = A
		W = F
		X = G
		Y = lI
		goto b
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = c
	c5 = d + 40
	goto af
ag:
	m.StepsLeft = b - 1
	Fn3362(m, c, 2502, c5)
	a = m.M
	b = m.StepsLeft
	lJ = 1
	th = m.G1
	if th == lJ {
		P = f
		Q = c
		R = n
		S = c5
		T = d
		U = E
		V = A
		W = F
		X = G
		Y = lJ
		goto b
	}
	goto ah
ai:
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if tj&1 == 0 {
		k = f
		g = c
		l = n
		i = d
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if bs == 0 {
		k = f
		g = c
		l = bs
		i = d
		goto a
	}
	tk = *(*int32)(unsafe.Add(a, uint32(bs+20)))
	tl = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if !(5 <= uint32(tl)) {
	}
	m.StepsLeft = b - 1
	Fn4584(m, tk)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4584(m, bs)
	a = m.M
	b = m.StepsLeft
	k = f
	g = c
	l = bs
	i = d
	goto a
ak:
	tn = *(*int32)(unsafe.Add(a, uint32(c)))
	if tn&12288 == 0 {
		goto bo
	}
bp:
	k = f
	g = c
	l = n
	i = d
	goto a
bo:
	to = *(*int32)(unsafe.Add(a, uint32(c+20)))
	m.StepsLeft = b - 1
	Fn4584(m, to)
	a = m.M
	b = m.StepsLeft
	goto bp
am:
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if tq&128 != 0 {
		goto bq
	}
br:
	k = f
	g = c
	l = n
	i = d
	goto a
bq:
	m.StepsLeft = b - 1
	Fn7429(m, c+16)
	a = m.M
	b = m.StepsLeft
	goto br
ao:
	if n&131072 == 0 {
		k = f
		g = c
		l = n
		i = d
		goto a
	}
	c6 = c + 20
	goto ap
aq:
	fK = 0
	tt = m.G1
	if tt == 2 {
		goto bs
	}
	av = c6
	lO = fK
bt:
	tA = m.G1
	if tA == 2 {
		goto bu
	}
	fL = fK
bv:
	tH = m.G1
	if tH == 0 {
		goto bw
	}
	c7 = lO
	lQ = fK
bx:
	tL = m.G1
	lR = 0
	if lQ&base.B2i32(tL == lR) == lR {
		goto by
	}
bz:
	tP = m.G1
	if base.B2i32(tP == 0)|base.B2i32(fL == 1) != 0 {
		goto bA
	}
n:
	t0 = m.G1
	if t0 == 1 {
		P = f
		Q = c
		R = n
		S = c6
		T = d
		U = E
		V = A
		W = F
		X = G
		Y = 2
		goto b
	}
	goto ar
bs:
	tu = m.G2
	tv = m.G2
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	*(*int32)(unsafe.Add(a, uint32(tu))) = tw - 8
	tx = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(tx)))
	ty = *(*int32)(unsafe.Add(a, uint32(lN)))
	tz = *(*int32)(unsafe.Add(a, uint32(lN)+4))
	av = ty
	lO = tz
	goto bt
C:
	tR = m.G2
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	*(*int32)(unsafe.Add(a, uint32(tS))) = lU
	tT = m.G2
	tU = m.G2
	tV = *(*int32)(unsafe.Add(a, uint32(tU)))
	*(*int32)(unsafe.Add(a, uint32(tT))) = tV + 4
	tW = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(tW)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = av
	*(*int32)(unsafe.Add(a, uint32(lV)+4)) = c7
	tX = m.G2
	tY = m.G2
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	*(*int32)(unsafe.Add(a, uint32(tX))) = tZ + 8
	goto n
bu:
	tB = m.G2
	tC = m.G2
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	*(*int32)(unsafe.Add(a, uint32(tB))) = tD - 4
	tE = m.G2
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	tG = *(*int32)(unsafe.Add(a, uint32(tF)))
	fL = tG
	goto bv
bw:
	if av == 0 {
		goto n
	}
	tI = *(*int32)(unsafe.Add(a, uint32(av)))
	m.StepsLeft = b - 1
	Fn9834(m, tI)
	a = m.M
	b = m.StepsLeft
	tJ = *(*int32)(unsafe.Add(a, uint32(av+100)))
	m.StepsLeft = b - 1
	Fn9834(m, tJ)
	a = m.M
	b = m.StepsLeft
	tK = *(*int32)(unsafe.Add(a, uint32(av+56)))
	m.StepsLeft = b - 1
	Fn9834(m, tK)
	a = m.M
	b = m.StepsLeft
	lP = *(*int32)(unsafe.Add(a, uint32(av+392)))
	c7 = lP
	lQ = base.B2i32(lP == 0)
	goto bx
by:
	tM = m.G1
	lS = 0
	if base.B2i32(tM == lS)|base.B2i32(fL == lS) != 0 {
		goto bB
	}
bC:
	tO = m.G1
	if tO == 0 {
		goto bD
	}
bE:
	goto bz
bB:
	m.StepsLeft = b - 1
	Fn7028(m, c7)
	a = m.M
	b = m.StepsLeft
	tN = m.G1
	if tN == 1 {
		lU = 0
		goto C
	}
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn9834(m, c7)
	a = m.M
	b = m.StepsLeft
	goto bE
bA:
	m.StepsLeft = b - 1
	Fn7118(m, av)
	a = m.M
	b = m.StepsLeft
	lT = 1
	tQ = m.G1
	if tQ == lT {
		lU = lT
		goto C
	}
	goto n
as:
	c8 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	t2 = base.B2i32(c8 == 0)
	if c8 == 0 {
		k = f
		g = c
		l = c8
		i = d
		goto a
	}
	lW = c8
	lX = t2
	goto at
av:
	t4 = *(*int32)(unsafe.Add(a, uint32(bt)))
	aQ = t4
	cc = bt + 8
	goto aw
ax:
	fM = 0
	t6 = m.G1
	if t6 == 2 {
		goto bF
	}
	aw = cc
	l3 = fM
bG:
	ud = m.G1
	if ud == 2 {
		goto bH
	}
	fN = fM
bI:
	uk = m.G1
	if uk == 0 {
		goto bJ
	}
	c9 = l3
	l5 = fM
bK:
	uo = m.G1
	l6 = 0
	if l5&base.B2i32(uo == l6) == l6 {
		goto bL
	}
bM:
	us = m.G1
	if base.B2i32(us == 0)|base.B2i32(fN == 1) != 0 {
		goto bN
	}
o:
	uD = m.G1
	if uD == 1 {
		P = f
		Q = c
		R = bt
		S = aQ
		T = d
		U = E
		V = cc
		W = F
		X = G
		Y = 3
		goto b
	}
	goto ay
bF:
	t7 = m.G2
	t8 = m.G2
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	*(*int32)(unsafe.Add(a, uint32(t7))) = t9 - 8
	ua = m.G2
	l2 = *(*int32)(unsafe.Add(a, uint32(ua)))
	ub = *(*int32)(unsafe.Add(a, uint32(l2)))
	uc = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aw = ub
	l3 = uc
	goto bG
D:
	uu = m.G2
	uv = *(*int32)(unsafe.Add(a, uint32(uu)))
	*(*int32)(unsafe.Add(a, uint32(uv))) = l9
	uw = m.G2
	ux = m.G2
	uy = *(*int32)(unsafe.Add(a, uint32(ux)))
	*(*int32)(unsafe.Add(a, uint32(uw))) = uy + 4
	uz = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(uz)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = aw
	*(*int32)(unsafe.Add(a, uint32(ma)+4)) = c9
	uA = m.G2
	uB = m.G2
	uC = *(*int32)(unsafe.Add(a, uint32(uB)))
	*(*int32)(unsafe.Add(a, uint32(uA))) = uC + 8
	goto o
bH:
	ue = m.G2
	uf = m.G2
	ug = *(*int32)(unsafe.Add(a, uint32(uf)))
	*(*int32)(unsafe.Add(a, uint32(ue))) = ug - 4
	uh = m.G2
	ui = *(*int32)(unsafe.Add(a, uint32(uh)))
	uj = *(*int32)(unsafe.Add(a, uint32(ui)))
	fN = uj
	goto bI
bJ:
	if aw == 0 {
		goto o
	}
	ul = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.StepsLeft = b - 1
	Fn9834(m, ul)
	a = m.M
	b = m.StepsLeft
	um = *(*int32)(unsafe.Add(a, uint32(aw+100)))
	m.StepsLeft = b - 1
	Fn9834(m, um)
	a = m.M
	b = m.StepsLeft
	un = *(*int32)(unsafe.Add(a, uint32(aw+56)))
	m.StepsLeft = b - 1
	Fn9834(m, un)
	a = m.M
	b = m.StepsLeft
	l4 = *(*int32)(unsafe.Add(a, uint32(aw+392)))
	c9 = l4
	l5 = base.B2i32(l4 == 0)
	goto bK
bL:
	up = m.G1
	l7 = 0
	if base.B2i32(up == l7)|base.B2i32(fN == l7) != 0 {
		goto bO
	}
bP:
	ur = m.G1
	if ur == 0 {
		goto bQ
	}
bR:
	goto bM
bO:
	m.StepsLeft = b - 1
	Fn7028(m, c9)
	a = m.M
	b = m.StepsLeft
	uq = m.G1
	if uq == 1 {
		l9 = 0
		goto D
	}
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn9834(m, c9)
	a = m.M
	b = m.StepsLeft
	goto bR
bN:
	m.StepsLeft = b - 1
	Fn7118(m, aw)
	a = m.M
	b = m.StepsLeft
	l8 = 1
	ut = m.G1
	if ut == l8 {
		l9 = l8
		goto D
	}
	goto o
az:
	m.StepsLeft = b - 1
	Fn4584(m, bt)
	a = m.M
	b = m.StepsLeft
	if aQ != 0 {
		bt = aQ
		lY = aQ
		lZ = cc
		goto au
	}
	fO = aQ
	goto aA
aC:
	md = c + 20
	me = *(*int32)(unsafe.Add(a, uint32(c+16)))
	fP = me & 1
	if fP == 0 {
		goto bS
	}
	ax = md
bT:
	if ax == 0 {
		k = f
		g = c
		l = aR
		i = d
		goto a
	}
	mf = me & -2
	fQ = *(*int32)(unsafe.Add(a, uint32(mf+8)))
	if fQ == 0 {
		k = f
		g = c
		l = aR
		i = d
		goto a
	}
	if fQ == -1 {
		goto bU
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(mf+60)))
	Z = ax
	cf = fQ
	do = base.B2i32(m8&5 == 0)
	dp = fP
	dq = m8
	goto aD
bS:
	uH = *(*int32)(unsafe.Add(a, uint32(md)))
	ax = uH
	goto bT
bU:
	if fP != 0 {
		k = f
		g = c
		l = aR
		i = d
		goto a
	}
	uI = *(*int32)(unsafe.Add(a, _consts[17]))
	mg = 0
	mh = base.B2i32(uI == mg)
	if mh != mg {
		m.StepsLeft = b - 1
		Fn9834(m, ax)
		a = m.M
		b = m.StepsLeft
		k = f
		g = c
		l = mh
		i = d
		goto a
	}
	mi = *(*int32)(unsafe.Add(a, _consts[18]))
	if mi == 0 {
		goto bV
	}
	cd = mi
bW:
	if cd == 0 {
		ce = cd
		goto g
	}
	uK = *(*int32)(unsafe.Add(a, _consts[19]))
	if uK != 0 {
		ce = cd
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(cd+328)))
	m.StepsLeft = b - 1
	da = Fn9838(m, ax)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9834(m, ax)
	a = m.M
	b = m.StepsLeft
	bu = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(da) <= 8191 {
		goto bX
	}
	if bu == 0 {
		goto p
	}
	mt = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = mt
	if mt < bu {
		goto bY
	}
	mv = 0 - bu
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = *(*int32)(unsafe.Add(a, uint32(x)))
	mw = dd - mv
	if uint32(mw) <= uint32(dd) {
		goto b0
	}
	mx = 0
b1:
	fW = *(*int32)(unsafe.Add(a, uint32(x)))
	if dd == fW {
		goto b2
	}
	my = fW
b3:
	*(*int32)(unsafe.Add(a, uint32(x))) = my
	if dd != fW {
		goto bZ
	}
	fX = x + 4
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = *(*int32)(unsafe.Add(a, uint32(fX)))
	mz = de - mv
	if uint32(mz) <= uint32(de) {
		goto b5
	}
	mA = 0
b6:
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	if de == fY {
		goto b7
	}
	mB = fY
b8:
	*(*int32)(unsafe.Add(a, uint32(fX))) = mB
	if de != fY {
		goto b4
	}
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = *(*int32)(unsafe.Add(a, uint32(x)))
	mC = df - da
	if uint32(mC) <= uint32(df) {
		goto b9
	}
	mD = 0
ca:
	fZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if df == fZ {
		goto cb
	}
	mE = fZ
cc:
	*(*int32)(unsafe.Add(a, uint32(x))) = mE
	if df != fZ {
		goto p
	}
	f0 = x + 4
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f0)))
	mF = dg - da
	if uint32(mF) <= uint32(dg) {
		goto ce
	}
	mG = 0
cf:
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	if dg == f1 {
		goto cg
	}
	mH = f1
ch:
	*(*int32)(unsafe.Add(a, uint32(f0))) = mH
	if dg != f1 {
		goto cd
	}
q:
	k = f
	g = c
	l = x
	i = d
	goto a
g:
	uQ = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if uQ == 1 {
		goto ci
	}
cj:
	if ce == 0 {
		goto ck
	}
	mJ = ce + 328
cl:
	uW = *(*int32)(unsafe.Add(a, uint32(mJ)))
	v = uW
cm:
	m.StepsLeft = b - 1
	dh = Fn9838(m, ax)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9834(m, ax)
	a = m.M
	b = m.StepsLeft
	bw = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(dh) <= 8191 {
		goto cn
	}
	if bw == 0 {
		goto r
	}
	mT = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = mT
	if mT < bw {
		goto co
	}
	mV = 0 - bw
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = *(*int32)(unsafe.Add(a, uint32(v)))
	mW = dk - mV
	if uint32(mW) <= uint32(dk) {
		goto cq
	}
	mX = 0
cr:
	f5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if dk == f5 {
		goto cs
	}
	mY = f5
ct:
	*(*int32)(unsafe.Add(a, uint32(v))) = mY
	if dk != f5 {
		goto cp
	}
	f6 = v + 4
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = *(*int32)(unsafe.Add(a, uint32(f6)))
	mZ = dl - mV
	if uint32(mZ) <= uint32(dl) {
		goto cv
	}
	m0 = 0
cw:
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	if dl == f7 {
		goto cx
	}
	m1 = f7
cy:
	*(*int32)(unsafe.Add(a, uint32(f6))) = m1
	if dl != f7 {
		goto cu
	}
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = *(*int32)(unsafe.Add(a, uint32(v)))
	m2 = dm - dh
	if uint32(m2) <= uint32(dm) {
		goto cz
	}
	m3 = 0
cA:
	f8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if dm == f8 {
		goto cB
	}
	m4 = f8
cC:
	*(*int32)(unsafe.Add(a, uint32(v))) = m4
	if dm != f8 {
		goto r
	}
	f9 = v + 4
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = *(*int32)(unsafe.Add(a, uint32(f9)))
	m5 = dn - dh
	if uint32(m5) <= uint32(dn) {
		goto cE
	}
	m6 = 0
cF:
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	if dn == ga {
		goto cG
	}
	m7 = ga
cH:
	*(*int32)(unsafe.Add(a, uint32(f9))) = m7
	if dn != ga {
		goto cD
	}
s:
	k = f
	g = c
	l = v
	i = d
	goto a
bV:
	fR = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = fR
	fS = 0
	if fR == fS {
		ce = fS
		goto g
	}
	mj = *(*int32)(unsafe.Add(a, uint32(fR+28)))
	if mj == 0 {
		ce = fS
		goto g
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(mj+12)))
	cd = uJ
	goto bW
bX:
	bv = bu - da
	*(*int32)(unsafe.Add(a, _consts[20])) = bv
	if 4294950912 < uint32(bv+-8192) {
		goto q
	}
	mk = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = mk
	if mk < bv {
		goto cI
	}
	mm = 0 - bv
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = *(*int32)(unsafe.Add(a, uint32(x)))
	mn = db - mm
	if uint32(mn) <= uint32(db) {
		goto cK
	}
	mo = 0
cL:
	fT = *(*int32)(unsafe.Add(a, uint32(x)))
	if db == fT {
		goto cM
	}
	mp = fT
cN:
	*(*int32)(unsafe.Add(a, uint32(x))) = mp
	if db != fT {
		goto cJ
	}
	fU = x + 4
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = *(*int32)(unsafe.Add(a, uint32(fU)))
	mq = dc - mm
	if uint32(mq) <= uint32(dc) {
		goto cP
	}
	mr = 0
cQ:
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	uN = base.B2i32(dc == fV)
	if dc == fV {
		goto cR
	}
	ms = fV
cS:
	*(*int32)(unsafe.Add(a, uint32(fU))) = ms
	if uN == 0 {
		goto cO
	}
	goto q
cI:
	uL = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = uL + bv
	ml = x + 4
	uM = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = uM + bv
	goto q
cK:
	mo = mn
	goto cL
cM:
	mp = mo
	goto cN
cP:
	mr = mq
	goto cQ
cR:
	ms = mr
	goto cS
bY:
	uO = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = uO + bu
	mu = x + 4
	uP = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = uP + bu
	goto p
b0:
	mx = mw
	goto b1
b2:
	my = mx
	goto b3
b5:
	mA = mz
	goto b6
b7:
	mB = mA
	goto b8
b9:
	mD = mC
	goto ca
cb:
	mE = mD
	goto cc
ce:
	mG = mF
	goto cf
cg:
	mH = mG
	goto ch
ci:
	uR = *(*int32)(unsafe.Add(a, _consts[17]))
	mI = uR + 616
	uS = *(*int32)(unsafe.Add(a, uint32(mI)))
	if uS != 0 {
		mJ = mI
		goto cl
	}
	goto cj
ck:
	uT = *(*int32)(unsafe.Add(a, _consts[17]))
	uU = *(*int32)(unsafe.Add(a, uint32(uT+32)))
	uV = *(*int32)(unsafe.Add(a, uint32(uU+328)))
	v = uV
	goto cm
cn:
	bx = bw - dh
	*(*int32)(unsafe.Add(a, _consts[20])) = bx
	if 4294950912 < uint32(bx+-8192) {
		goto s
	}
	mK = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = mK
	if mK < bx {
		goto cT
	}
	mM = 0 - bx
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = *(*int32)(unsafe.Add(a, uint32(v)))
	mN = di - mM
	if uint32(mN) <= uint32(di) {
		goto cV
	}
	mO = 0
cW:
	f2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if di == f2 {
		goto cX
	}
	mP = f2
cY:
	*(*int32)(unsafe.Add(a, uint32(v))) = mP
	if di != f2 {
		goto cU
	}
	f3 = v + 4
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = *(*int32)(unsafe.Add(a, uint32(f3)))
	mQ = dj - mM
	if uint32(mQ) <= uint32(dj) {
		goto c0
	}
	mR = 0
c1:
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	uZ = base.B2i32(dj == f4)
	if dj == f4 {
		goto c2
	}
	mS = f4
c3:
	*(*int32)(unsafe.Add(a, uint32(f3))) = mS
	if uZ == 0 {
		goto cZ
	}
	goto s
cT:
	uX = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = uX + bx
	mL = v + 4
	uY = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = uY + bx
	goto s
cV:
	mO = mN
	goto cW
cX:
	mP = mO
	goto cY
c0:
	mR = mQ
	goto c1
c2:
	mS = mR
	goto c3
co:
	u0 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u0 + bw
	mU = v + 4
	u1 = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = u1 + bw
	goto r
cq:
	mX = mW
	goto cr
cs:
	mY = mX
	goto ct
cv:
	m0 = mZ
	goto cw
cx:
	m1 = m0
	goto cy
cz:
	m3 = m2
	goto cA
cB:
	m4 = m3
	goto cC
cE:
	m6 = m5
	goto cF
cG:
	m7 = m6
	goto cH
aE:
	m9 = u2
	goto aF
aG:
	u3 = m.G1
	if base.B2i32(u3 == 0)|base.B2i32(j == 4) != 0 {
		goto c4
	}
c5:
	u5 = m.G1
	if u5 == 0 {
		goto c6
	}
	goto aH
c4:
	m.StepsLeft = b - 1
	m.T0[cf].(func(*base.Module, int32))(m, Z)
	a = m.M
	b = m.StepsLeft
	u4 = m.G1
	if u4 == 1 {
		P = f
		Q = c
		R = aR
		S = Z
		T = d
		U = cf
		V = do
		W = dp
		X = dq
		Y = 4
		goto b
	}
	goto c5
c6:
	na = dp | base.B2i32(dq&2 == 0)
	if na != 0 {
		k = f
		g = c
		l = na
		i = d
		goto a
	}
	u6 = *(*int32)(unsafe.Add(a, _consts[17]))
	nb = 0
	nc = base.B2i32(u6 == nb)
	if nc != nb {
		m.StepsLeft = b - 1
		Fn9834(m, Z)
		a = m.M
		b = m.StepsLeft
		k = f
		g = c
		l = nc
		i = d
		goto a
	}
	nd = *(*int32)(unsafe.Add(a, _consts[18]))
	if nd == 0 {
		goto c7
	}
	cg = nd
c8:
	if cg == 0 {
		ch = cg
		goto h
	}
	u8 = *(*int32)(unsafe.Add(a, _consts[19]))
	if u8 != 0 {
		ch = cg
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(cg+328)))
	m.StepsLeft = b - 1
	dr = Fn9838(m, Z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9834(m, Z)
	a = m.M
	b = m.StepsLeft
	by = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(dr) <= 8191 {
		goto c9
	}
	if by == 0 {
		goto t
	}
	no = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = no
	if no < by {
		goto da
	}
	nq = 0 - by
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = *(*int32)(unsafe.Add(a, uint32(y)))
	nr = du - nq
	if uint32(nr) <= uint32(du) {
		goto dc
	}
	ns = 0
dd:
	gg = *(*int32)(unsafe.Add(a, uint32(y)))
	if du == gg {
		goto de
	}
	nt = gg
df:
	*(*int32)(unsafe.Add(a, uint32(y))) = nt
	if du != gg {
		goto db
	}
	gh = y + 4
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = *(*int32)(unsafe.Add(a, uint32(gh)))
	nu = dv - nq
	if uint32(nu) <= uint32(dv) {
		goto dh
	}
	nv = 0
di:
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	if dv == gi {
		goto dj
	}
	nw = gi
dk:
	*(*int32)(unsafe.Add(a, uint32(gh))) = nw
	if dv != gi {
		goto dg
	}
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = *(*int32)(unsafe.Add(a, uint32(y)))
	nx = dw - dr
	if uint32(nx) <= uint32(dw) {
		goto dl
	}
	ny = 0
dm:
	gj = *(*int32)(unsafe.Add(a, uint32(y)))
	if dw == gj {
		goto dn
	}
	nz = gj
do:
	*(*int32)(unsafe.Add(a, uint32(y))) = nz
	if dw != gj {
		goto t
	}
	gk = y + 4
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = *(*int32)(unsafe.Add(a, uint32(gk)))
	nA = dx - dr
	if uint32(nA) <= uint32(dx) {
		goto dq
	}
	nB = 0
dr:
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	if dx == gl {
		goto ds
	}
	nC = gl
dt:
	*(*int32)(unsafe.Add(a, uint32(gk))) = nC
	if dx != gl {
		goto dp
	}
u:
	k = f
	g = c
	l = y
	i = d
	goto a
h:
	ve = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if ve == 1 {
		goto du
	}
dv:
	if ch == 0 {
		goto dw
	}
	nE = ch + 328
dx:
	vk = *(*int32)(unsafe.Add(a, uint32(nE)))
	w = vk
dy:
	m.StepsLeft = b - 1
	dy = Fn9838(m, Z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9834(m, Z)
	a = m.M
	b = m.StepsLeft
	bA = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(dy) <= 8191 {
		goto dz
	}
	if bA == 0 {
		goto v
	}
	nO = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = nO
	if nO < bA {
		goto dA
	}
	nQ = 0 - bA
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = *(*int32)(unsafe.Add(a, uint32(w)))
	nR = dB - nQ
	if uint32(nR) <= uint32(dB) {
		goto dC
	}
	nS = 0
dD:
	gq = *(*int32)(unsafe.Add(a, uint32(w)))
	if dB == gq {
		goto dE
	}
	nT = gq
dF:
	*(*int32)(unsafe.Add(a, uint32(w))) = nT
	if dB != gq {
		goto dB
	}
	gr = w + 4
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = *(*int32)(unsafe.Add(a, uint32(gr)))
	nU = dC - nQ
	if uint32(nU) <= uint32(dC) {
		goto dH
	}
	nV = 0
dI:
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	if dC == gs {
		goto dJ
	}
	nW = gs
dK:
	*(*int32)(unsafe.Add(a, uint32(gr))) = nW
	if dC != gs {
		goto dG
	}
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = *(*int32)(unsafe.Add(a, uint32(w)))
	nX = dD - dy
	if uint32(nX) <= uint32(dD) {
		goto dL
	}
	nY = 0
dM:
	gt = *(*int32)(unsafe.Add(a, uint32(w)))
	if dD == gt {
		goto dN
	}
	nZ = gt
dO:
	*(*int32)(unsafe.Add(a, uint32(w))) = nZ
	if dD != gt {
		goto v
	}
	gu = w + 4
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = *(*int32)(unsafe.Add(a, uint32(gu)))
	n0 = dE - dy
	if uint32(n0) <= uint32(dE) {
		goto dQ
	}
	n1 = 0
dR:
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	if dE == gv {
		goto dS
	}
	n2 = gv
dT:
	*(*int32)(unsafe.Add(a, uint32(gu))) = n2
	if dE != gv {
		goto dP
	}
w:
	k = f
	g = c
	l = w
	i = d
	goto a
c7:
	gb = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = gb
	gc = 0
	if gb == gc {
		ch = gc
		goto h
	}
	ne = *(*int32)(unsafe.Add(a, uint32(gb+28)))
	if ne == 0 {
		ch = gc
		goto h
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(ne+12)))
	cg = u7
	goto c8
c9:
	bz = by - dr
	*(*int32)(unsafe.Add(a, _consts[20])) = bz
	if 4294950912 < uint32(bz+-8192) {
		goto u
	}
	nf = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = nf
	if nf < bz {
		goto dU
	}
	nh = 0 - bz
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = *(*int32)(unsafe.Add(a, uint32(y)))
	ni = ds - nh
	if uint32(ni) <= uint32(ds) {
		goto dW
	}
	nj = 0
dX:
	gd = *(*int32)(unsafe.Add(a, uint32(y)))
	if ds == gd {
		goto dY
	}
	nk = gd
dZ:
	*(*int32)(unsafe.Add(a, uint32(y))) = nk
	if ds != gd {
		goto dV
	}
	ge = y + 4
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ge)))
	nl = dt - nh
	if uint32(nl) <= uint32(dt) {
		goto d1
	}
	nm = 0
d2:
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	vb = base.B2i32(dt == gf)
	if dt == gf {
		goto d3
	}
	nn = gf
d4:
	*(*int32)(unsafe.Add(a, uint32(ge))) = nn
	if vb == 0 {
		goto d0
	}
	goto u
dU:
	u9 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = u9 + bz
	ng = y + 4
	va = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(ng))) = va + bz
	goto u
dW:
	nj = ni
	goto dX
dY:
	nk = nj
	goto dZ
d1:
	nm = nl
	goto d2
d3:
	nn = nm
	goto d4
da:
	vc = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = vc + by
	np = y + 4
	vd = *(*int32)(unsafe.Add(a, uint32(np)))
	*(*int32)(unsafe.Add(a, uint32(np))) = vd + by
	goto t
dc:
	ns = nr
	goto dd
de:
	nt = ns
	goto df
dh:
	nv = nu
	goto di
dj:
	nw = nv
	goto dk
dl:
	ny = nx
	goto dm
dn:
	nz = ny
	goto do
dq:
	nB = nA
	goto dr
ds:
	nC = nB
	goto dt
du:
	vf = *(*int32)(unsafe.Add(a, _consts[17]))
	nD = vf + 616
	vg = *(*int32)(unsafe.Add(a, uint32(nD)))
	if vg != 0 {
		nE = nD
		goto dx
	}
	goto dv
dw:
	vh = *(*int32)(unsafe.Add(a, _consts[17]))
	vi = *(*int32)(unsafe.Add(a, uint32(vh+32)))
	vj = *(*int32)(unsafe.Add(a, uint32(vi+328)))
	w = vj
	goto dy
dz:
	bB = bA - dy
	*(*int32)(unsafe.Add(a, _consts[20])) = bB
	if 4294950912 < uint32(bB+-8192) {
		goto w
	}
	nF = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = nF
	if nF < bB {
		goto d5
	}
	nH = 0 - bB
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = *(*int32)(unsafe.Add(a, uint32(w)))
	nI = dz - nH
	if uint32(nI) <= uint32(dz) {
		goto d7
	}
	nJ = 0
d8:
	gm = *(*int32)(unsafe.Add(a, uint32(w)))
	if dz == gm {
		goto d9
	}
	nK = gm
ea:
	*(*int32)(unsafe.Add(a, uint32(w))) = nK
	if dz != gm {
		goto d6
	}
	gn = w + 4
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = *(*int32)(unsafe.Add(a, uint32(gn)))
	nL = dA - nH
	if uint32(nL) <= uint32(dA) {
		goto ec
	}
	nM = 0
ed:
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	vn = base.B2i32(dA == gp)
	if dA == gp {
		goto ee
	}
	nN = gp
ef:
	*(*int32)(unsafe.Add(a, uint32(gn))) = nN
	if vn == 0 {
		goto eb
	}
	goto w
d5:
	vl = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = vl + bB
	nG = w + 4
	vm = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = vm + bB
	goto w
d7:
	nJ = nI
	goto d8
d9:
	nK = nJ
	goto ea
ec:
	nM = nL
	goto ed
ee:
	nN = nM
	goto ef
dA:
	vo = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = vo + bA
	nP = w + 4
	vp = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = vp + bA
	goto v
dC:
	nS = nR
	goto dD
dE:
	nT = nS
	goto dF
dH:
	nV = nU
	goto dI
dJ:
	nW = nV
	goto dK
dL:
	nY = nX
	goto dM
dN:
	nZ = nY
	goto dO
dQ:
	n1 = n0
	goto dR
dS:
	n2 = n1
	goto dT
aI:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = Z
	*(*int32)(unsafe.Add(a, uint32(c+8))) = cf
	*(*int32)(unsafe.Add(a, uint32(c))) = aR&128 | 29
	gw = f + 552
	vr = *(*int32)(unsafe.Add(a, uint32(gw)))
	dF = vr
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(gw)))
	if dF == dG {
		goto eh
	}
	n3 = dG
ei:
	*(*int32)(unsafe.Add(a, uint32(gw))) = n3
	if dF != dG {
		dF = dG
		goto eg
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	n5 = n4 + 22
	vs = int32(*(*uint16)(unsafe.Add(a, uint32(n5))))
	n6 = 1
	vt = vs + n6
	*(*uint16)(unsafe.Add(a, uint32(n5))) = uint16(vt)
	vu = *(*int32)(unsafe.Add(a, uint32(n4+32)))
	gx = vu + 24
	vv = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = vv + n6
	lw = gx
	lx = d
	goto A
eh:
	n3 = c
	goto ei
aK:
	if dH&8192 != 0 {
		goto ej
	}
ek:
	vA = *(*int32)(unsafe.Add(a, uint32(c+24)))
	m.StepsLeft = b - 1
	Fn4584(m, vA)
	a = m.M
	b = m.StepsLeft
	k = f
	g = c
	l = dH
	i = d
	goto a
ej:
	dI = c + 36
	if dI != 0 {
		goto el
	}
em:
	goto ek
el:
	vx = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 0 < vx {
		goto en
	}
eo:
	sH = 0
	*(*int64)(unsafe.Add(a, uint32(dI)+8)) = sH
	*(*int64)(unsafe.Add(a, uint32(dI))) = sH
	goto em
en:
	vy = *(*int32)(unsafe.Add(a, uint32(c+44)))
	m.StepsLeft = b - 1
	Fn9834(m, vy)
	a = m.M
	b = m.StepsLeft
	vz = *(*int32)(unsafe.Add(a, uint32(c+48)))
	m.StepsLeft = b - 1
	Fn9834(m, vz)
	a = m.M
	b = m.StepsLeft
	goto eo
aM:
	dJ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	vC = base.B2i32(dJ == 0)
	if dJ == 0 {
		k = f
		g = c
		l = dJ
		i = d
		goto a
	}
	bC = dJ
	gC = vC
	goto aN
aO:
	vE = m.G1
	if vE == 2 {
		goto ep
	}
	ao = bC
	of = e
eq:
	vL = m.G1
	if vL == 2 {
		goto er
	}
	og = e
es:
	vS = m.G1
	if vS == 0 {
		goto et
	}
	oh = e
	gD = of
eu:
	vT = m.G1
	if vT == 0 {
		goto ev
	}
	gF = gD
ew:
	vV = m.G1
	oi = 0
	if base.B2i32(vV == oi)|base.B2i32(og == oi) != 0 {
		goto ex
	}
ey:
	vX = m.G1
	if vX == 0 {
		goto ez
	}
	ol = gF
eA:
	gJ = ol
E:
	v4 = m.G1
	if v4 == 0 {
		on = gJ
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	we = m.G1
	if we == 1 {
		P = f
		Q = c
		R = bC
		S = gC
		T = d
		U = gy
		V = gz
		W = gA
		X = gB
		Y = 5
		goto b
	}
	gK = on
	goto aP
ep:
	vF = m.G2
	vG = m.G2
	vH = *(*int32)(unsafe.Add(a, uint32(vG)))
	*(*int32)(unsafe.Add(a, uint32(vF))) = vH - 8
	vI = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(vI)))
	vJ = *(*int32)(unsafe.Add(a, uint32(oe)))
	vK = *(*int32)(unsafe.Add(a, uint32(oe)+4))
	ao = vJ
	of = vK
	goto eq
eB:
	v5 = m.G2
	v6 = *(*int32)(unsafe.Add(a, uint32(v5)))
	*(*int32)(unsafe.Add(a, uint32(v6))) = 0
	v7 = m.G2
	v8 = m.G2
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	*(*int32)(unsafe.Add(a, uint32(v7))) = v9 + 4
	wa = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(wa)))
	*(*int32)(unsafe.Add(a, uint32(om))) = ao
	*(*int32)(unsafe.Add(a, uint32(om)+4)) = gF
	wb = m.G2
	wc = m.G2
	wd = *(*int32)(unsafe.Add(a, uint32(wc)))
	*(*int32)(unsafe.Add(a, uint32(wb))) = wd + 8
	on = 0
	goto F
er:
	vM = m.G2
	vN = m.G2
	vO = *(*int32)(unsafe.Add(a, uint32(vN)))
	*(*int32)(unsafe.Add(a, uint32(vM))) = vO - 4
	vP = m.G2
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)))
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)))
	og = vR
	goto es
et:
	oh = base.B2i32(ao == 0)
	gD = 1
	goto eu
ev:
	if oh != 0 {
		gJ = gD
		goto E
	}
	gE = 0
	vU = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	if gE <= vU {
		gJ = gE
		goto E
	}
	gF = gE
	goto ew
ex:
	m.StepsLeft = b - 1
	Fn5023(m, ao)
	a = m.M
	b = m.StepsLeft
	vW = m.G1
	if vW == 1 {
		goto eB
	}
	goto ey
ez:
	vY = m.G0
	gG = vY - 16
	m.G0 = gG
	if ao == 0 {
		goto x
	}
	vZ = *(*int32)(unsafe.Add(a, _consts[17]))
	if vZ != 0 {
		goto eC
	}
	m.StepsLeft = b - 1
	Fn9834(m, ao)
	a = m.M
	b = m.StepsLeft
x:
	m.G0 = gG + 16
	ol = 1
	goto eA
eC:
	oj = *(*int32)(unsafe.Add(a, _consts[18]))
	if oj == 0 {
		goto eD
	}
	ci = oj
eE:
	if ci == 0 {
		dK = ci
		goto i
	}
	v1 = *(*int32)(unsafe.Add(a, _consts[19]))
	if v1 != 0 {
		dK = ci
		goto i
	}
	v2 = *(*int32)(unsafe.Add(a, uint32(ci+328)))
	m.StepsLeft = b - 1
	Fn4507(m, v2, ao)
	a = m.M
	b = m.StepsLeft
	goto x
i:
	m.StepsLeft = b - 1
	v3 = Fn4417(m, dK)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4507(m, v3, ao)
	a = m.M
	b = m.StepsLeft
	goto x
eD:
	gH = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(gG)+12)) = gH
	gI = 0
	if gH == gI {
		dK = gI
		goto i
	}
	ok = *(*int32)(unsafe.Add(a, uint32(gH+28)))
	if ok == 0 {
		dK = gI
		goto i
	}
	v0 = *(*int32)(unsafe.Add(a, uint32(ok+12)))
	ci = v0
	goto eE
aQ:
	if gK != 0 {
		ly = d
		lz = 1
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = bC
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 2503
	wg = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = wg&128 | 29
	gL = f + 552
	wh = *(*int32)(unsafe.Add(a, uint32(gL)))
	dL = wh
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(gL)))
	if dL == dM {
		goto eG
	}
	oo = dM
eH:
	*(*int32)(unsafe.Add(a, uint32(gL))) = oo
	if dL != dM {
		dL = dM
		goto eF
	}
	op = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	oq = op + 22
	wi = int32(*(*uint16)(unsafe.Add(a, uint32(oq))))
	or = 1
	wj = wi + or
	*(*uint16)(unsafe.Add(a, uint32(oq))) = uint16(wj)
	wk = *(*int32)(unsafe.Add(a, uint32(op+32)))
	os = wk + 24
	wl = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(os))) = wl + or
	lw = bC
	lx = d
	goto A
eG:
	oo = c
	goto eH
aS:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = c
	dO = d + 40
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn3362(m, c, 2504, dO)
	a = m.M
	b = m.StepsLeft
	wo = m.G1
	if wo == 1 {
		P = f
		Q = c
		R = dN
		S = dO
		T = d
		U = gM
		V = gN
		W = gO
		X = gP
		Y = 6
		goto b
	}
	goto aV
aW:
	wq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if wq&1 == 0 {
		k = f
		g = c
		l = dN
		i = d
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if bD == 0 {
		k = f
		g = c
		l = bD
		i = d
		goto a
	}
	wr = *(*int32)(unsafe.Add(a, uint32(bD+20)))
	ws = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if !(5 <= uint32(ws)) {
	}
	m.StepsLeft = b - 1
	Fn4584(m, wr)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4584(m, bD)
	a = m.M
	b = m.StepsLeft
	k = f
	g = c
	l = bD
	i = d
	goto a
aY:
	if dP&16384 != 0 {
		k = f
		g = c
		l = dP
		i = d
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if dQ == 0 {
		k = f
		g = c
		l = dQ
		i = d
		goto a
	}
	m.StepsLeft = b - 1
	Fn4584(m, dQ)
	a = m.M
	b = m.StepsLeft
	k = f
	g = c
	l = dQ
	i = d
	goto a
a0:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = dR
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 27
	dS = d + 16
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn3982(m, 16782018, dS)
	a = m.M
	b = m.StepsLeft
	ww = m.G1
	if ww == 1 {
		P = dS
		Q = c
		R = dR
		S = gQ
		T = d
		U = gR
		V = gS
		W = gT
		X = gU
		Y = 7
		goto b
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	if dT&1040384 != 0 {
		k = cj
		g = c
		l = dT
		i = d
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if dU == 0 {
		k = cj
		g = c
		l = dU
		i = d
		goto a
	}
	m.StepsLeft = b - 1
	Fn4584(m, dU)
	a = m.M
	b = m.StepsLeft
	k = cj
	g = c
	l = dU
	i = d
	goto a
a8:
	oE = 0
	wA = m.G1
	if wA == 2 {
		goto eI
	}
	oF = oE
	K = c
	oG = e
eJ:
	wI = m.G1
	if wI == 2 {
		goto eK
	}
	B = oE
eL:
	wP = m.G1
	if wP == 0 {
		goto eM
	}
	aa = oF
	ap = oG
eN:
	wQ = m.G1
	if wQ == 0 {
		goto eO
	}
	dW = aa
	dX = K
	ck = ap
eP:
	wT = m.G1
	oL = 0
	if base.B2i32(wT == oL)|base.B2i32(B == oL) != 0 {
		goto eQ
	}
	oY = dW
eR:
	xu = m.G1
	if xu == 0 {
		goto eS
	}
	az = oY
	aq = dX
	aA = ck
eT:
	xv = m.G1
	if base.B2i32(xv == 0)|base.B2i32(B == 1) != 0 {
		goto eU
	}
	ki = o
	kj = c
	kk = p
	rA = az
	kl = q
	rB = aq
	rC = B
	km = d
	kn = r
	ko = j
	rD = aA
	kp = s
	kq = e
	kr = t
	ks = u
eV:
	AT = m.G1
	if AT == 0 {
		ae = ki
		af = kj
		ag = kk
		ah = kl
		ai = km
		aj = kn
		as = ko
		ak = kp
		at = kq
		al = kr
		am = ks
		goto c
	}
	eZ = ki
	e0 = kj
	e1 = kk
	kt = rA
	e2 = kl
	e3 = rB
	ku = rC
	e4 = km
	e5 = kn
	e6 = ko
	kv = rD
	e7 = kp
	e8 = kq
	e9 = kr
	fa = ks
eW:
	AU = m.G1
	if base.B2i32(AU == 0)|base.B2i32(ku == 2) != 0 {
		goto eX
	}
eY:
	Bq = m.G1
	if Bq == 0 {
		ae = eZ
		af = e0
		ag = e1
		ah = e2
		ai = e4
		aj = e5
		as = e6
		ak = e7
		at = e8
		al = e9
		am = fa
		goto c
	}
	kz = eZ
	kA = e0
	kB = e1
	rL = kt
	kC = e2
	kD = e3
	rM = ku
	kE = e4
	kF = e5
	kG = e6
	rN = kv
	kH = e7
	kI = e8
	kJ = e9
	kK = fa
eZ:
	Br = m.G1
	if Br == 0 {
		goto e0
	}
	b0 = kz
	b1 = kA
	b2 = kB
	rO = rL
	b3 = kC
	b4 = kD
	rP = rM
	b5 = kE
	b6 = kF
	b7 = kG
	fb = rN
	b8 = kH
	b9 = kI
	ca = kJ
	cb = kK
e1:
	Bt = m.G1
	if Bt == 0 {
		goto e2
	}
	fc = b0
	fd = b1
	fe = b2
	rQ = rO
	ff = b3
	kL = b4
	rR = rP
	fg = b5
	fh = b6
	fi = b7
	kM = fb
	fj = b8
	fk = b9
	fl = ca
	fm = cb
e3:
	Bx = m.G1
	if Bx == 0 {
		goto e4
	}
	kN = fc
	kO = fd
	kP = fe
	rS = rQ
	kQ = ff
	fn = kL
	rT = rR
	kR = fg
	kS = fh
	kT = fi
	rU = kM
	kU = fj
	kV = fk
	kW = fl
	kX = fm
e5:
	Bz = m.G1
	if Bz == 0 {
		goto e6
	}
	kY = kN
	kZ = kO
	k0 = kP
	rV = rS
	k1 = kQ
	k2 = fn
	rW = rT
	k3 = kR
	k4 = kS
	k5 = kT
	rX = rU
	k6 = kU
	k7 = kV
	k8 = kW
	k9 = kX
e7:
	BC = m.G1
	if base.B2i32(BC == 0)|base.B2i32(rW == 3) != 0 {
		goto e8
	}
e9:
	BE = m.G1
	if BE == 0 {
		goto fa
	}
	rY = kY
	rZ = kZ
	r0 = k0
	r1 = k1
	r2 = k2
	r3 = k3
	r4 = k4
	r5 = k5
	r6 = k6
	r7 = k7
	r8 = k8
	r9 = k9
fb:
	BF = m.G1
	if BF == 0 {
		goto fc
	}
fd:
	aE = rY
	aF = rZ
	aG = r0
	aH = r1
	aI = r3
	aJ = r4
	aK = r5
	aL = r6
	aM = r7
	aN = r8
	aO = r9
d:
	ae = aE
	af = aF
	ag = aG
	ah = aH
	ai = aI
	aj = aJ
	as = aK
	ak = aL
	at = aM
	al = aN
	am = aO
c:
	BQ = m.G1
	if BQ == 1 {
		P = ae
		Q = af
		R = ag
		S = ah
		T = ai
		U = aj
		V = ak
		W = al
		X = am
		Y = 8
		goto b
	}
	lb = ae
	lc = af
	ld = ag
	sa = ah
	le = ai
	sb = aj
	sc = as
	sd = ak
	se = at
	sf = al
	sg = am
	goto a9
eI:
	wB = m.G2
	wC = m.G2
	wD = *(*int32)(unsafe.Add(a, uint32(wC)))
	*(*int32)(unsafe.Add(a, uint32(wB))) = wD - 12
	wE = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(wE)))
	wF = *(*int32)(unsafe.Add(a, uint32(gV)))
	wG = *(*int32)(unsafe.Add(a, uint32(gV)+8))
	wH = *(*int32)(unsafe.Add(a, uint32(gV)+4))
	oF = wH
	K = wF
	oG = wG
	goto eJ
j:
	BH = m.G2
	BI = *(*int32)(unsafe.Add(a, uint32(BH)))
	*(*int32)(unsafe.Add(a, uint32(BI))) = fC
	BJ = m.G2
	BK = m.G2
	BL = *(*int32)(unsafe.Add(a, uint32(BK)))
	*(*int32)(unsafe.Add(a, uint32(BJ))) = BL + 4
	BM = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(BM)))
	*(*int32)(unsafe.Add(a, uint32(la))) = ft
	*(*int32)(unsafe.Add(a, uint32(la)+4)) = fr
	*(*int32)(unsafe.Add(a, uint32(la)+8)) = fx
	BN = m.G2
	BO = m.G2
	BP = *(*int32)(unsafe.Add(a, uint32(BO)))
	*(*int32)(unsafe.Add(a, uint32(BN))) = BP + 12
	ae = fo
	af = fp
	ag = fq
	ah = fs
	ai = fu
	aj = fv
	as = fw
	ak = fy
	at = fz
	al = fA
	am = fB
	goto c
eK:
	wJ = m.G2
	wK = m.G2
	wL = *(*int32)(unsafe.Add(a, uint32(wK)))
	*(*int32)(unsafe.Add(a, uint32(wJ))) = wL - 4
	wM = m.G2
	wN = *(*int32)(unsafe.Add(a, uint32(wM)))
	wO = *(*int32)(unsafe.Add(a, uint32(wN)))
	B = wO
	goto eL
eM:
	oH = *(*int32)(unsafe.Add(a, uint32(K)))
	aa = int32(uint32(oH)>>12) & 31
	ap = oH
	goto eN
eO:
	switch aa {
	case 0:
		rY = o
		rZ = c
		r0 = p
		r1 = q
		r2 = K
		r3 = d
		r4 = r
		r5 = j
		r6 = s
		r7 = e
		r8 = t
		r9 = u
		goto fb
	case 1, 2, 3, 4, 5, 9, 11, 12, 16:
		aE = o
		aF = c
		aG = p
		aH = q
		aI = d
		aJ = r
		aK = j
		aL = s
		aM = e
		aN = t
		aO = u
		goto d
	case 6:
		eZ = o
		e0 = c
		e1 = p
		kt = aa
		e2 = q
		e3 = K
		ku = B
		e4 = d
		e5 = r
		e6 = j
		kv = ap
		e7 = s
		e8 = e
		e9 = t
		fa = u
		goto eW
	case 7:
		az = aa
		aq = K
		aA = ap
		goto eT
	case 8:
		kz = o
		kA = c
		kB = p
		rL = aa
		kC = q
		kD = K
		rM = B
		kE = d
		kF = r
		kG = j
		rN = ap
		kH = s
		kI = e
		kJ = t
		kK = u
		goto eZ
	case 10:
	case 13:
		b0 = o
		b1 = c
		b2 = p
		rO = aa
		b3 = q
		b4 = K
		rP = B
		b5 = d
		b6 = r
		b7 = j
		fb = ap
		b8 = s
		b9 = e
		ca = t
		cb = u
		goto e1
	case 14:
		fc = o
		fd = c
		fe = p
		rQ = aa
		ff = q
		kL = K
		rR = B
		fg = d
		fh = r
		fi = j
		kM = ap
		fj = s
		fk = e
		fl = t
		fm = u
		goto e3
	case 15:
		kN = o
		kO = c
		kP = p
		rS = aa
		kQ = q
		fn = K
		rT = B
		kR = d
		kS = r
		kT = j
		rU = ap
		kU = s
		kV = e
		kW = t
		kX = u
		goto e5
	default:
		kY = o
		kZ = c
		k0 = p
		rV = aa
		k1 = q
		k2 = K
		rW = B
		k3 = d
		k4 = r
		k5 = j
		rX = ap
		k6 = s
		k7 = e
		k8 = t
		k9 = u
		goto e7
	}
	dV = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if dV == 0 {
		aE = o
		aF = c
		aG = p
		aH = q
		aI = d
		aJ = r
		aK = j
		aL = s
		aM = e
		aN = t
		aO = u
		goto d
	}
	oI = dV + 4
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	oK = 1
	*(*int32)(unsafe.Add(a, uint32(oI))) = oJ - oK
	if oJ != oK {
		aE = o
		aF = c
		aG = p
		aH = q
		aI = d
		aJ = r
		aK = j
		aL = s
		aM = e
		aN = t
		aO = u
		goto d
	}
	wR = *(*int32)(unsafe.Add(a, uint32(dV)))
	wS = *(*int32)(unsafe.Add(a, _consts[23]))
	dW = wS
	dX = dV
	ck = wR
	goto eP
eQ:
	oM = 4
	oN = 8
	dY = 0
	wU = m.G1
	if wU == 2 {
		goto fe
	}
	gX = dW
	oO = dY
	gY = dY
ff:
	w2 = m.G1
	if w2 == 2 {
		goto fg
	}
	gZ = dY
fh:
	w9 = m.G1
	if w9 == 0 {
		goto fi
	}
	ay = oO
	oQ = dY
	sJ = 0
fj:
	xb = m.G1
	if xb == 0 {
		goto fk
	}
	g2 = gY
fl:
	xd = m.G1
	oS = 0
	if base.B2i32(xd == oS)|base.B2i32(gZ == oS) != 0 {
		goto fm
	}
fn:
	xf = m.G1
	if xf == 0 {
		goto fo
	}
	g3 = g2
fp:
	xg = m.G1
	if xg == 0 {
		goto fq
	}
	oT = g3
fr:
	xh = m.G1
	if base.B2i32(xh == 0)|base.B2i32(gZ == 1) != 0 {
		goto fs
	}
ft:
	xj = m.G1
	if xj == 0 {
		goto fu
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	xt = m.G1
	if xt == 1 {
		fo = o
		fp = c
		fq = p
		fr = dW
		fs = q
		ft = dX
		fu = d
		fv = r
		fw = j
		fx = ck
		fy = s
		fz = e
		fA = t
		fB = u
		fC = 0
		goto j
	}
	oY = oX
	goto eR
fe:
	wV = m.G2
	wW = m.G2
	wX = *(*int32)(unsafe.Add(a, uint32(wW)))
	*(*int32)(unsafe.Add(a, uint32(wV))) = wX - 12
	wY = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(wY)))
	wZ = *(*int32)(unsafe.Add(a, uint32(gW)))
	w0 = *(*int32)(unsafe.Add(a, uint32(gW)+4))
	w1 = *(*int32)(unsafe.Add(a, uint32(gW)+8))
	gX = wZ
	oO = w0
	gY = w1
	goto ff
H:
	xk = m.G2
	xl = *(*int32)(unsafe.Add(a, uint32(xk)))
	*(*int32)(unsafe.Add(a, uint32(xl))) = oW
	xm = m.G2
	xn = m.G2
	xo = *(*int32)(unsafe.Add(a, uint32(xn)))
	*(*int32)(unsafe.Add(a, uint32(xm))) = xo + 4
	xp = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(xp)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = gX
	*(*int32)(unsafe.Add(a, uint32(g4)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(g4)+8)) = oV
	xq = m.G2
	xr = m.G2
	xs = *(*int32)(unsafe.Add(a, uint32(xr)))
	*(*int32)(unsafe.Add(a, uint32(xq))) = xs + 12
	oX = 0
	goto G
fg:
	w3 = m.G2
	w4 = m.G2
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)))
	*(*int32)(unsafe.Add(a, uint32(w3))) = w5 - 4
	w6 = m.G2
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)))
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)))
	gZ = w8
	goto fh
fi:
	xa = m.G0
	oP = xa - 16
	m.G0 = oP
	sI = base.I64_extend_i32_u(ck) * base.I64_extend_i32_u(oM)
	ay = oP
	oQ = base.I32_wrap_i64(int64(uint64(sI) >> 32))
	sJ = sI
	goto fj
fk:
	if oQ == 0 {
		goto fv
	}
	g1 = gY
fw:
	m.StepsLeft = b - 1
	xc = Fn4419(m)
	a = m.M
	b = m.StepsLeft
	if xc != 0 {
		oT = g1
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = oN
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = oM
	*(*int32)(unsafe.Add(a, uint32(ay))) = ck
	g2 = g1
	goto fl
fv:
	oR = base.I32_wrap_i64(sJ)
	g0 = oR + oN
	if uint32(oR) <= uint32(g0) {
		g3 = g0
		goto fp
	}
	g1 = g0
	goto fw
fm:
	m.StepsLeft = b - 1
	Fn4420(m, gX, 16784114, ay)
	a = m.M
	b = m.StepsLeft
	xe = m.G1
	if xe == 1 {
		oV = g2
		oW = 0
		goto H
	}
	goto fn
fo:
	base.Wasm_trap_unreachable()
	for {
	}
fq:
	m.G0 = ay + 16
	oX = g3
	goto G
fs:
	m.StepsLeft = b - 1
	Fn4421(m)
	a = m.M
	b = m.StepsLeft
	oU = 1
	xi = m.G1
	if xi == oU {
		oV = oT
		oW = oU
		goto H
	}
	goto ft
fu:
	base.Wasm_trap_unreachable()
	for {
	}
eS:
	m.StepsLeft = b - 1
	Fn4584(m, dX)
	a = m.M
	b = m.StepsLeft
	ae = o
	af = c
	ag = p
	ah = q
	ai = d
	aj = r
	as = j
	ak = s
	at = e
	al = t
	am = u
	goto c
eU:
	xw = m.G1
	if xw == 2 {
		goto fx
	}
	g5 = e
	dZ = e
	cl = e
	bE = e
	bF = e
	oZ = e
	bG = e
	o0 = e
	ab = aq
	bH = e
	cm = e
	bI = e
	bJ = e
	bK = e
	bL = e
	bM = e
fy:
	xR = m.G1
	if xR == 2 {
		goto fz
	}
	aS = e
fA:
	xY = m.G1
	if xY == 0 {
		goto fB
	}
	cn = oZ
	H = o0
fC:
	x0 = m.G1
	if x0 == 0 {
		goto fD
	}
	aT = g5
	co = dZ
	cp = cn
fE:
	x1 = m.G1
	if x1 == 0 {
		goto fF
	}
	o6 = cl
	o7 = bE
	o8 = cp
	o9 = bH
	cq = cm
	d3 = bK
fG:
	pa = aT
	g8 = co
	g9 = o6
	ha = o7
	hb = bF
	pb = o8
	hc = bG
	cr = o9
	hd = bI
	pc = bJ
	he = bL
	hf = bM
fH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x5 = m.G1
	if x5 == 0 {
		goto fI
	}
	cs = pa
	d4 = pb
	aU = pc
fJ:
	x6 = m.G1
	if x6 == 0 {
		goto fK
	}
	L = d4
	pg = hc
	ph = hd
	aV = he
	aW = hf
fL:
	hg = cs
	pi = g8
	d5 = g9
	d6 = ha
	d7 = hb
	I = pg
	aB = ph
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x7 = m.G1
	if x7 == 0 {
		goto fN
	}
	eb = hg
	bN = pi
	N = d5
	O = d6
	hu = d7
fO:
	yk = m.G1
	if yk == 0 {
		goto fP
	}
	ac = eb
	ed = hu
fQ:
	yp = m.G1
	p7 = 0
	if base.B2i32(yp == p7)|base.B2i32(aS == p7) != 0 {
		goto fR
	}
	p8 = ed
fS:
	ys = m.G1
	if ys == 0 {
		goto fT
	}
	qn = bN
	qo = p8
fU:
	aX = ac
	aY = qn
	aZ = qo
e:
	yz = m.G1
	if yz == 0 {
		goto fV
	}
	bP = aX
	bQ = aY
	bR = N
	bS = O
	bT = aZ
	ct = L
	bU = I
	bV = aB
	bW = aV
	bX = aW
k:
	yA = m.G1
	if yA == 0 {
		goto fW
	}
	qq = ct
	qr = cr
fX:
	yB = m.G1
	if yB == 0 {
		goto fY
	}
	qs = bP
fZ:
	a0 = o
	a1 = c
	h = qs
	a2 = p
	a3 = az
	hQ = bQ
	a4 = q
	a5 = aq
	hR = bR
	hS = bS
	eh = bT
	a6 = qq
	a7 = B
	a8 = d
	a9 = r
	ba = j
	ar = bU
	bb = aA
	bc = H
	bd = s
	be = e
	bf = t
	ad = ab
	bg = aS
	bh = qr
	bi = cq
	bj = bV
	bk = u
	bl = aU
	bm = d3
	bn = bW
	bo = bX
I:
	yD = m.G1
	if yD == 0 {
		goto f0
	}
	qW = hQ
	qX = hR
	qY = hS
	qZ = eh
	q0 = ar
f1:
	en = a0
	eo = a1
	h7 = h
	ep = a2
	eq = a3
	h8 = qW
	er = a4
	es = a5
	h9 = qX
	ia = qY
	ib = qZ
	ic = a6
	et = a7
	eu = a8
	ev = a9
	ew = ba
	id = q0
	ex = bb
	ey = bc
	ez = bd
	eA = be
	eB = bf
	ie = ad
	ig = bg
	ih = bh
	ii = bi
	ij = bj
	eC = bk
	ik = bl
	il = bm
	im = bn
	in = bo
J:
	y6 = m.G1
	if y6 == 0 {
		goto f2
	}
	io = en
	ip = eo
	iq = h7
	ir = ep
	is = eq
	it = h8
	iu = er
	iv = es
	iw = h9
	eD = ia
	ix = ib
	iy = ic
	iz = et
	iA = eu
	iB = ev
	iC = ew
	iD = id
	iE = ex
	iF = ey
	iG = ez
	iH = eA
	iI = eB
	iJ = ie
	iK = ig
	iL = ih
	iM = ii
	iN = ij
	iO = eC
	iP = ik
	iQ = il
	iR = im
	iS = in
f3:
	y7 = m.G1
	if base.B2i32(y7 == 0)|base.B2i32(iK == 1) != 0 {
		goto f4
	}
f5:
	zC = m.G1
	if zC == 0 {
		goto f6
	}
	iW = io
	iX = ip
	iY = iq
	iZ = ir
	i0 = is
	i1 = it
	i2 = iu
	i3 = iv
	eF = iw
	i4 = eD
	i5 = ix
	i6 = iy
	i7 = iz
	i8 = iA
	i9 = iB
	ja = iC
	jb = iD
	jc = iE
	jd = iF
	je = iG
	jf = iH
	jg = iI
	jh = iJ
	ji = iK
	jj = iL
	jk = iM
	jl = iN
	jm = iO
	jn = iP
	jo = iQ
	jp = iR
	jq = iS
f7:
	zD = m.G1
	if base.B2i32(zD == 0)|base.B2i32(ji == 2) != 0 {
		goto f8
	}
f9:
	z8 = m.G1
	if z8 == 0 {
		goto ga
	}
	ju = iW
	jv = iX
	jw = iY
	jx = iZ
	jy = i0
	jz = i1
	jA = i2
	jB = i3
	eH = eF
	jC = i4
	eI = i5
	jD = i6
	jE = i7
	jF = i8
	jG = i9
	jH = ja
	jI = jb
	jJ = jc
	jK = jd
	jL = je
	jM = jf
	jN = jg
	jO = jh
	jP = ji
	jQ = jj
	jR = jk
	jS = jl
	jT = jm
	jU = jn
	jV = jo
	jW = jp
	jX = jq
gb:
	z9 = m.G1
	if base.B2i32(z9 == 0)|base.B2i32(jP == 3) != 0 {
		goto gc
	}
gd:
	AE = m.G1
	if AE == 0 {
		goto ge
	}
	j1 = ju
	j2 = jv
	rk = jw
	j3 = jx
	j4 = jy
	rl = jz
	j5 = jA
	j6 = jB
	j7 = eH
	rm = jC
	rn = eI
	ro = jD
	j8 = jE
	j9 = jF
	ka = jG
	kb = jH
	rp = jI
	kc = jJ
	eK = jK
	kd = jL
	ke = jM
	kf = jN
	rq = jO
	rr = jP
	rs = jQ
	rt = jR
	ru = jS
	kg = jT
	rv = jU
	rw = jV
	rx = jW
	ry = jX
gf:
	AF = m.G1
	if AF == 0 {
		goto gg
	}
gh:
	AG = m.G1
	if base.B2i32(AG == 0)|base.B2i32(rr == 4) != 0 {
		goto gi
	}
gj:
	AI = m.G1
	if AI == 0 {
		goto gk
	}
	eL = j1
	eM = j2
	eN = j3
	eO = j4
	eP = j5
	eQ = j6
	kh = j8
	eR = j9
	eS = ka
	eT = kb
	eU = kc
	eV = kd
	eW = ke
	eX = kf
	eY = kg
K:
	rz = 1
	AS = m.G1
	if AS == rz {
		fo = eL
		fp = eM
		fq = eN
		fr = eO
		fs = eP
		ft = eQ
		fu = eR
		fv = eS
		fw = eT
		fx = eU
		fy = eV
		fz = eW
		fA = eX
		fB = eY
		fC = rz
		goto j
	}
	ki = eL
	kj = eM
	kk = eN
	rA = eO
	kl = eP
	rB = eQ
	rC = kh
	km = eR
	kn = eS
	ko = eT
	rD = eU
	kp = eV
	kq = eW
	kr = eX
	ks = eY
	goto eV
fx:
	xx = m.G2
	xy = m.G2
	xz = *(*int32)(unsafe.Add(a, uint32(xy)))
	*(*int32)(unsafe.Add(a, uint32(xx))) = xz + -64
	xA = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(xA)))
	xB = *(*int32)(unsafe.Add(a, uint32(C)))
	xC = *(*int32)(unsafe.Add(a, uint32(C)+4))
	xD = *(*int32)(unsafe.Add(a, uint32(C)+8))
	xE = *(*int32)(unsafe.Add(a, uint32(C)+12))
	xF = *(*int32)(unsafe.Add(a, uint32(C)+16))
	xG = *(*int32)(unsafe.Add(a, uint32(C)+20))
	xH = *(*int32)(unsafe.Add(a, uint32(C)+28))
	xI = *(*int32)(unsafe.Add(a, uint32(C)+32))
	xJ = *(*int32)(unsafe.Add(a, uint32(C)+36))
	xK = *(*int32)(unsafe.Add(a, uint32(C)+40))
	xL = *(*int32)(unsafe.Add(a, uint32(C)+44))
	xM = *(*int32)(unsafe.Add(a, uint32(C)+48))
	xN = *(*int32)(unsafe.Add(a, uint32(C)+52))
	xO = *(*int32)(unsafe.Add(a, uint32(C)+56))
	xP = *(*int32)(unsafe.Add(a, uint32(C)+60))
	xQ = *(*int32)(unsafe.Add(a, uint32(C)+24))
	g5 = xC
	dZ = xD
	cl = xE
	bE = xF
	bF = xG
	oZ = xQ
	bG = xH
	o0 = xI
	ab = xB
	bH = xJ
	cm = xK
	bI = xL
	bJ = xM
	bK = xN
	bL = xO
	bM = xP
	goto fy
f:
	AJ = m.G2
	AK = *(*int32)(unsafe.Add(a, uint32(AJ)))
	*(*int32)(unsafe.Add(a, uint32(AK))) = c1
	AL = m.G2
	AM = m.G2
	AN = *(*int32)(unsafe.Add(a, uint32(AM)))
	*(*int32)(unsafe.Add(a, uint32(AL))) = AN + 4
	AO = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(AO)))
	*(*int32)(unsafe.Add(a, uint32(D))) = cS
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = cE
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = cF
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = cG
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = cH
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = cM
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = cO
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = cT
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = cU
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = cV
	*(*int32)(unsafe.Add(a, uint32(D)+48)) = cX
	*(*int32)(unsafe.Add(a, uint32(D)+52)) = cY
	*(*int32)(unsafe.Add(a, uint32(D)+56)) = cZ
	*(*int32)(unsafe.Add(a, uint32(D)+60)) = c0
	AP = m.G2
	AQ = m.G2
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)))
	*(*int32)(unsafe.Add(a, uint32(AP))) = AR - -64
	eL = cw
	eM = cx
	eN = cz
	eO = cA
	eP = cC
	eQ = cD
	kh = cI
	eR = cJ
	eS = cK
	eT = cL
	eU = cN
	eV = cP
	eW = cQ
	eX = cR
	eY = cW
	goto K
fz:
	xS = m.G2
	xT = m.G2
	xU = *(*int32)(unsafe.Add(a, uint32(xT)))
	*(*int32)(unsafe.Add(a, uint32(xS))) = xU - 4
	xV = m.G2
	xW = *(*int32)(unsafe.Add(a, uint32(xV)))
	xX = *(*int32)(unsafe.Add(a, uint32(xW)))
	aS = xX
	goto fA
fB:
	xZ = m.G0
	o1 = xZ - 16
	m.G0 = o1
	cn = base.B2i32(ab == 0)
	H = o1
	goto fC
fD:
	if cn != 0 {
		en = o
		eo = c
		h7 = g5
		ep = p
		eq = az
		h8 = dZ
		er = q
		es = aq
		h9 = cl
		ia = bE
		ib = bF
		ic = cn
		et = B
		eu = d
		ev = r
		ew = j
		id = bG
		ex = aA
		ey = H
		ez = s
		eA = e
		eB = t
		ie = ab
		ig = aS
		ih = bH
		ii = cm
		ij = bI
		eC = u
		ik = bJ
		il = bK
		im = bL
		in = bM
		goto J
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if d0 == 0 {
		en = o
		eo = c
		h7 = d0
		ep = p
		eq = az
		h8 = dZ
		er = q
		es = aq
		h9 = cl
		ia = bE
		ib = bF
		ic = cn
		et = B
		eu = d
		ev = r
		ew = j
		id = bG
		ex = aA
		ey = H
		ez = s
		eA = e
		eB = t
		ie = ab
		ig = aS
		ih = bH
		ii = cm
		ij = bI
		eC = u
		ik = bJ
		il = bK
		im = bL
		in = bM
		goto J
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(d0+72)))
	aT = d0
	co = o2
	cp = base.B2i32(o2 == 0)
	goto fE
fF:
	if cp != 0 {
		a0 = o
		a1 = c
		h = aT
		a2 = p
		a3 = az
		hQ = co
		a4 = q
		a5 = aq
		hR = cl
		hS = bE
		eh = bF
		a6 = cp
		a7 = B
		a8 = d
		a9 = r
		ba = j
		ar = bG
		bb = aA
		bc = H
		bd = s
		be = e
		bf = t
		ad = ab
		bg = aS
		bh = bH
		bi = cm
		bj = bI
		bk = u
		bl = bJ
		bm = bK
		bn = bL
		bo = bM
		goto I
	}
	o3 = int32(*(*uint16)(unsafe.Add(a, uint32(aT+86))))
	if o3&128 == 0 {
		goto gl
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aT+80)))
	x3 = *(*int32)(unsafe.Add(a, uint32(g6+32)))
	x4 = *(*int32)(unsafe.Add(a, uint32(g6+28)))
	d1 = x3
	g7 = g6
	d2 = x4
gm:
	if d2 == 0 {
		a0 = o
		a1 = c
		h = aT
		a2 = p
		a3 = az
		hQ = co
		a4 = q
		a5 = aq
		hR = d1
		hS = g7
		eh = bF
		a6 = cp
		a7 = B
		a8 = d
		a9 = r
		ba = j
		ar = bG
		bb = aA
		bc = H
		bd = s
		be = e
		bf = t
		ad = ab
		bg = aS
		bh = bH
		bi = d2
		bj = bI
		bk = u
		bl = bJ
		bm = bK
		bn = bL
		bo = bM
		goto I
	}
	o5 = d1 << 3
	o6 = d1
	o7 = g7
	o8 = o5
	o9 = 0
	cq = d2
	d3 = co + o5
	goto fG
gl:
	o4 = 127
	x2 = *(*int32)(unsafe.Add(a, uint32(aT+88)))
	d1 = int32(uint32(x2)>>13) & o4
	g7 = bE
	d2 = int32(uint32(o3)>>8) & o4
	goto gm
fI:
	pd = d3 + cr<<3
	pe = *(*int32)(unsafe.Add(a, uint32(pd+4)))
	cs = pe
	d4 = base.B2i32(pe == 0)
	aU = pd
	goto fJ
fK:
	if d4 != 0 {
		bP = cs
		bQ = g8
		bR = g9
		bS = ha
		bT = hb
		ct = d4
		bU = hc
		bV = hd
		bW = he
		bX = hf
		goto k
	}
	pf = int32(uint32(cs) >> 2)
	L = pf
	pg = 0
	ph = 7
	aV = cs & 1
	aW = pf * 12
	goto fL
fN:
	if aV != 0 {
		goto gn
	}
	hh = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = hh
	pk = hh + 20
	x8 = int32(*(*uint8)(unsafe.Add(a, uint32(hh+16))))
	if x8&1 != 0 {
		goto gp
	}
	x9 = *(*int32)(unsafe.Add(a, uint32(pk)))
	pl = x9
gq:
	J = pl + 8
	d8 = aW + J
	hi = *(*int32)(unsafe.Add(a, uint32(d8)))
	if hi == 0 {
		goto gr
	}
	pm = 1
	pn = hi
gs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	po = pm + 1
	hj = *(*int32)(unsafe.Add(a, uint32(pn*12+J)))
	if hj != 0 {
		pm = po
		pn = hj
		goto gs
	}
	aC = po
	pp = hj
gt:
	ya = base.B2i32(uint32(aC) <= uint32(I))
	if uint32(aC) <= uint32(I) {
		bP = J
		bQ = aC
		bR = pp
		bS = d8
		bT = ya
		ct = L
		bU = I
		bV = aB
		bW = aV
		bX = aW
		goto k
	}
	hk = aC - 1
	if uint32(hk) <= uint32(I) {
		hl = L
		goto L
	}
	if (I^-1+aC)&7 != 0 {
		goto gu
	}
	py = hk
	pz = d8
	pA = L
gv:
	if uint32(aC-I-2) < 7 {
		hl = pA
		goto L
	}
	pB = py
	pC = pz
gw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yb = *(*int32)(unsafe.Add(a, uint32(pC)))
	aD = 12
	yc = *(*int32)(unsafe.Add(a, uint32(J+yb*aD)))
	yd = *(*int32)(unsafe.Add(a, uint32(J+yc*aD)))
	ye = *(*int32)(unsafe.Add(a, uint32(J+yd*aD)))
	yf = *(*int32)(unsafe.Add(a, uint32(J+ye*aD)))
	yg = *(*int32)(unsafe.Add(a, uint32(J+yf*aD)))
	yh = *(*int32)(unsafe.Add(a, uint32(J+yg*aD)))
	pD = *(*int32)(unsafe.Add(a, uint32(J+yh*aD)))
	pE = pB - 8
	if uint32(I) < uint32(pE) {
		pB = pE
		pC = J + pD*aD
		goto gw
	}
	hl = pD
L:
	pF = 12
	yi = *(*int32)(unsafe.Add(a, uint32(J+hl*pF+4)))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = H + pF
	hm = yi
gx:
	hn = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aU
	pG = hn + 720
	pH = hm & 1
	d9 = pH | hm<<3 | 10
	ho = 0
	hp = *(*int32)(unsafe.Add(a, uint32(pG)))
	if hp <= ho {
		ht = ho
		goto M
	}
	if 174 < uint32(d9) {
		goto gy
	}
	ea = d9
gz:
	pI = *(*int32)(unsafe.Add(a, uint32(hn+732)))
	pJ = 2
	pK = pI + hp<<(uint(pJ)%32)
	pL = 1
	pM = hp - pL
	hq = ea & pM
	pN = *(*int32)(unsafe.Add(a, uint32(pK+hq<<(uint(pJ)%32))))
	if ea != int32(uint32(pN)>>(uint(pL)%32)) {
		goto gA
	}
	pS = hq
gB:
	yj = *(*int32)(unsafe.Add(a, uint32(pI+pS<<2)))
	*(*int32)(unsafe.Add(a, uint32(H+12))) = yj
	ht = 1
M:
	eb = base.B2i32(ht == 0)
	bN = hn
	N = d9
	O = pG
	hu = pH
	goto fO
gn:
	pj = base.B2i32(L == 0)
	if L == 0 {
		bP = hg
		bQ = pj
		bR = d5
		bS = d6
		bT = d7
		ct = L
		bU = I
		bV = aB
		bW = aV
		bX = aW
		goto k
	}
	if I != 0 {
		bP = L
		bQ = pj
		bR = d5
		bS = d6
		bT = d7
		ct = L
		bU = I
		bV = aB
		bW = aV
		bX = aW
		goto k
	}
	hm = L
	goto gx
gp:
	pl = pk
	goto gq
gr:
	aC = 1
	pp = hi
	goto gt
gu:
	pq = (aC + aB) & 7
	pr = hk
	ps = d8
gC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pt = 1
	pu = pr - pt
	pv = *(*int32)(unsafe.Add(a, uint32(ps)))
	pw = pv*12 + J
	px = pq - pt
	if px != 0 {
		pq = px
		pr = pu
		ps = pw
		goto gC
	}
	py = pu
	pz = pw
	pA = pv
	goto gv
gy:
	ea = int32(uint32(d9) >> 4)
	goto gz
gA:
	pO = hq
	hr = 1
	pP = pN
gD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if pP&1 == 0 {
		ht = ho
		goto M
	}
	pQ = 1
	hs = (pO + hr) & pM
	pR = *(*int32)(unsafe.Add(a, uint32(pK+hs<<2)))
	if ea != int32(uint32(pR)>>(uint(pQ)%32)) {
		pO = hs
		hr = hr + pQ
		pP = pR
		goto gD
	}
	pS = hs
	goto gB
fP:
	if eb != 0 {
		aX = eb
		aY = bN
		aZ = hu
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(H)+12))
	pT = 0
	hv = base.B2i32(bO&1 == pT)
	if hv != pT {
		ac = bO
		ed = H + 8
		goto fQ
	}
	yl = base.B2i32(aU != bO&-2)
	if aU != bO&-2 {
		aX = bO
		aY = yl
		aZ = hv
		goto e
	}
	hw = 0
	hx = *(*int32)(unsafe.Add(a, uint32(O)))
	if hx <= hw {
		hF = hw
		goto N
	}
	if 174 < uint32(N) {
		goto gE
	}
	ec = N
gF:
	pU = *(*int32)(unsafe.Add(a, uint32(O+12)))
	pV = 2
	hy = pU + hx<<(uint(pV)%32)
	pW = 1
	pX = hx - pW
	hz = ec & pX
	hA = *(*int32)(unsafe.Add(a, uint32(hy+hz<<(uint(pV)%32))))
	if ec != int32(uint32(hA)>>(uint(pW)%32)) {
		goto gG
	}
	hE = hz
	p1 = hA
gH:
	p2 = hy + hE<<2
	p3 = 1
	if p1&p3 == 0 {
		goto gI
	}
gJ:
	p5 = O + 4
	yn = *(*int32)(unsafe.Add(a, uint32(p5)))
	p6 = 1
	*(*int32)(unsafe.Add(a, uint32(p5))) = yn - p6
	*(*int32)(unsafe.Add(a, uint32(pU+hE<<2))) = 0
	yo = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p2))) = yo & p6
	hF = p3
N:
	aX = bO
	aY = hF
	aZ = hv
	goto e
gE:
	ec = int32(uint32(N) >> 4)
	goto gF
gG:
	hB = 1
	pY = hz
	pZ = hA
gK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if pZ&1 == 0 {
		hF = hw
		goto N
	}
	p0 = 1
	hC = (hB + pY) & pX
	hD = *(*int32)(unsafe.Add(a, uint32(hy+hC<<2)))
	if ec != int32(uint32(hD)>>(uint(p0)%32)) {
		hB = hB + p0
		pY = hC
		pZ = hD
		goto gK
	}
	hE = hC
	p1 = hD
	goto gH
gI:
	p4 = O + 8
	ym = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = ym - 1
	goto gJ
fR:
	m.StepsLeft = b - 1
	yq = Fn7471(m, ac, ed)
	a = m.M
	b = m.StepsLeft
	yr = m.G1
	if yr == 1 {
		cw = o
		cx = c
		cy = ac
		cz = p
		cA = az
		cB = bN
		cC = q
		cD = aq
		cE = N
		cF = O
		cG = ed
		cH = L
		cI = B
		cJ = d
		cK = r
		cL = j
		cM = I
		cN = aA
		cO = H
		cP = s
		cQ = e
		cR = t
		cS = ab
		cT = cr
		cU = cq
		cV = aB
		cW = u
		cX = aU
		cY = d3
		cZ = aV
		c0 = aW
		c1 = 0
		goto f
	}
	p8 = yq
	goto fS
fT:
	ee = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	if ee != 0 {
		aX = ac
		aY = bN
		aZ = ee
		goto e
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(bN+736)))
	yt = base.B2i32(N == p9)
	if N == p9 {
		aX = ac
		aY = yt
		aZ = ee
		goto e
	}
	hG = 0
	hH = *(*int32)(unsafe.Add(a, uint32(O)))
	if hH <= hG {
		hP = hG
		goto O
	}
	if 174 < uint32(N) {
		goto gL
	}
	ef = N
gM:
	qa = *(*int32)(unsafe.Add(a, uint32(O+12)))
	qb = 2
	hI = qa + hH<<(uint(qb)%32)
	qc = 1
	qd = hH - qc
	hJ = ef & qd
	hK = *(*int32)(unsafe.Add(a, uint32(hI+hJ<<(uint(qb)%32))))
	if ef != int32(uint32(hK)>>(uint(qc)%32)) {
		goto gN
	}
	hO = hJ
	qh = hK
gO:
	qi = hI + hO<<2
	qj = 1
	if qh&qj == 0 {
		goto gP
	}
gQ:
	ql = O + 4
	yv = *(*int32)(unsafe.Add(a, uint32(ql)))
	qm = 1
	*(*int32)(unsafe.Add(a, uint32(ql))) = yv - qm
	*(*int32)(unsafe.Add(a, uint32(qa+hO<<2))) = 0
	yw = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(qi))) = yw & qm
	hP = qj
O:
	yx = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	yy = *(*int32)(unsafe.Add(a, uint32(ac+20)))
	if !(5 <= uint32(yx)) {
	}
	m.StepsLeft = b - 1
	Fn4584(m, yy)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4584(m, ac)
	a = m.M
	b = m.StepsLeft
	qn = hP
	qo = ee
	goto fU
gL:
	ef = int32(uint32(N) >> 4)
	goto gM
gN:
	hL = 1
	qe = hJ
	qf = hK
gR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if qf&1 == 0 {
		hP = hG
		goto O
	}
	qg = 1
	hM = (hL + qe) & qd
	hN = *(*int32)(unsafe.Add(a, uint32(hI+hM<<2)))
	if ef != int32(uint32(hN)>>(uint(qg)%32)) {
		hL = hL + qg
		qe = hM
		qf = hN
		goto gR
	}
	hO = hM
	qh = hN
	goto gO
gP:
	qk = O + 8
	yu = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(qk))) = yu - 1
	goto gQ
fV:
	hg = aX
	pi = aY
	d5 = N
	d6 = O
	d7 = aZ
	I = I + 1
	aB = aB + 7
	goto fM
fW:
	eg = cr + 1
	qp = base.B2i32(cq != eg)
	if cq != eg {
		pa = bP
		g8 = bQ
		g9 = bR
		ha = bS
		hb = bT
		pb = qp
		hc = bU
		cr = eg
		hd = bV
		pc = aU
		he = bW
		hf = bX
		goto fH
	}
	qq = qp
	qr = eg
	goto fX
fY:
	yC = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	qs = yC
	goto fZ
f0:
	qt = *(*int32)(unsafe.Add(a, uint32(h)))
	qu = int32(*(*uint16)(unsafe.Add(a, uint32(h+86))))
	if qu&128 != 0 {
	}
	if qt != 0 {
		goto gS
	}
	hT = eh
gT:
	yE = int32(*(*int8)(unsafe.Add(a, uint32(h+84))))
	if yE < 0 {
		goto gU
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h+60)))
	if bp == 0 {
		ei = hT
		cv = ar
		goto y
	}
	yG = int32(*(*uint8)(unsafe.Add(a, uint32(h+86))))
	if yG&128 == 0 {
		goto gV
	}
	yI = *(*int32)(unsafe.Add(a, uint32(h+80)))
	yJ = *(*int32)(unsafe.Add(a, uint32(yI+24)))
	bq = yJ
gW:
	yK = base.I32_div_s(bq+8, int32(9))
	qC = base.B2i32(bq < 54)
	if bq < 54 {
		goto gX
	}
	cu = 6
gY:
	if 536870912 <= uint32(cu) {
		io = a0
		ip = a1
		iq = h
		ir = a2
		is = a3
		it = bp
		iu = a4
		iv = a5
		iw = bq
		eD = cu
		ix = qC
		iy = a6
		iz = a7
		iA = a8
		iB = a9
		iC = ba
		iD = ar
		iE = bb
		iF = bc
		iG = bd
		iH = be
		iI = bf
		iJ = ad
		iK = bg
		iL = bh
		iM = bi
		iN = bj
		iO = bk
		iP = bl
		iQ = bm
		iR = bn
		iS = bo
		goto f3
	}
	yL = base.I32_div_s(bq+457, int32(512))
	if bq < 54 {
		goto gZ
	}
	hW = yL
g0:
	sM = base.I64_extend_i32_u(hW) * 80
	if base.I32_wrap_i64(int64(uint64(sM)>>32)) != 0 {
		iW = a0
		iX = a1
		iY = h
		iZ = a2
		i0 = a3
		i1 = bp
		i2 = a4
		i3 = a5
		eF = hW
		i4 = cu
		i5 = qC
		i6 = a6
		i7 = a7
		i8 = a8
		i9 = a9
		ja = ba
		jb = ar
		jc = bb
		jd = bc
		je = bd
		jf = be
		jg = bf
		jh = ad
		ji = bg
		jj = bh
		jk = bi
		jl = bj
		jm = bk
		jn = bl
		jo = bm
		jp = bn
		jq = bo
		goto f7
	}
	yM = *(*int32)(unsafe.Add(a, uint32(bp+4)))
	yN = *(*int32)(unsafe.Add(a, uint32(bp)))
	qD = 3
	hX = (yM + yN<<(uint(qD)%32) + 15) & -8
	hY = base.I32_wrap_i64(sM) + cu<<(uint(qD)%32)
	qE = hY + hX
	if uint32(qE) < uint32(hX) {
		ju = a0
		jv = a1
		jw = h
		jx = a2
		jy = a3
		jz = bp
		jA = a4
		jB = a5
		eH = hX
		jC = qE
		eI = hY
		jD = a6
		jE = a7
		jF = a8
		jG = a9
		jH = ba
		jI = ar
		jJ = bb
		jK = bc
		jL = bd
		jM = be
		jN = bf
		jO = ad
		jP = bg
		jQ = bh
		jR = bi
		jS = bj
		jT = bk
		jU = bl
		jV = bm
		jW = bn
		jX = bo
		goto gb
	}
	m.StepsLeft = b - 1
	Fn4584(m, bp)
	a = m.M
	b = m.StepsLeft
	ei = hY
	cv = ar
y:
	yO = *(*int32)(unsafe.Add(a, uint32(h+72)))
	yP = int32(*(*uint16)(unsafe.Add(a, uint32(h+86))))
	if yP&128 == 0 {
		goto g1
	}
	yR = *(*int32)(unsafe.Add(a, uint32(h+80)))
	yS = *(*int32)(unsafe.Add(a, uint32(yR+36)))
	hZ = yS
g2:
	m.StepsLeft = b - 1
	Fn4584(m, yO)
	a = m.M
	b = m.StepsLeft
	yT = *(*int32)(unsafe.Add(a, uint32(h+76)))
	yU = int32(*(*uint8)(unsafe.Add(a, uint32(h+86))))
	if yU&128 != 0 {
	}
	m.StepsLeft = b - 1
	Fn4584(m, yT)
	a = m.M
	b = m.StepsLeft
	ej = *(*int32)(unsafe.Add(a, uint32(h+68)))
	if ej != 0 {
		goto g3
	}
g4:
	qG = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	h0 = *(*int32)(unsafe.Add(a, uint32(qG+80)))
	if h0 == 0 {
		h1 = hZ
		goto P
	}
	ek = h0 + 16
	qH = *(*int32)(unsafe.Add(a, uint32(ek)))
	if qH == 0 {
		h1 = ek
		goto P
	}
	qI = 0
	*(*int32)(unsafe.Add(a, uint32(ek))) = qI
	yV = int32(*(*uint8)(unsafe.Add(a, uint32(qG+86))))
	if yV&128 != qI {
	}
	m.StepsLeft = b - 1
	Fn4584(m, qH)
	a = m.M
	b = m.StepsLeft
	h1 = ek
P:
	qJ = *(*int32)(unsafe.Add(a, uint32(h+80)))
	yW = int32(*(*uint8)(unsafe.Add(a, uint32(h+86))))
	if yW&128 != 0 {
		goto g5
	}
	if qJ == 0 {
		qL = h0
		goto g6
	}
	qK = 24
g7:
	m.StepsLeft = b - 1
	Fn4584(m, qJ)
	a = m.M
	b = m.StepsLeft
	qL = qK
g6:
	h2 = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if h2 != 17963068 {
		goto g8
	}
	qO = qL
	qP = h1
	qQ = cv
g9:
	CR = *(*int64)(unsafe.Add(a, uint32(h+16)))
	h3 = base.I32_wrap_i64(CR)
	if h3&1 == 0 {
		goto ha
	}
	qR = h2
hb:
	y1 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if 20 <= uint32(y1+3) {
		goto hc
	}
hd:
	y3 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+2)))
	if y3&16 != 0 {
		goto he
	}
	bZ = 0
hf:
	if bZ != 0 {
		goto hg
	}
hh:
	m.StepsLeft = b - 1
	Fn4584(m, h)
	a = m.M
	b = m.StepsLeft
	qW = 0
	qX = qO
	qY = qP
	qZ = qR
	q0 = qQ
	goto f1
gS:
	sK = *(*int64)(unsafe.Add(a, uint32(h+16)))
	qv = base.I32_wrap_i64(sK)
	if qv&1 == 0 {
		goto hi
	}
	sL = int64(uint64(sK) >> 56)
	if sL == 0 {
		goto hj
	}
	qz = base.I32_wrap_i64(sL) ^ -1
hk:
	qA = qz
hl:
	m.StepsLeft = b - 1
	Fn4584(m, qt+qA<<2)
	a = m.M
	b = m.StepsLeft
	hT = qu & 64
	goto gT
hi:
	qw = *(*int32)(unsafe.Add(a, uint32(qv+12)))
	qx = 0
	if qx < qw {
		goto hm
	}
	qy = qx
hn:
	qA = qy
	goto hl
hm:
	qy = qw ^ -1
	goto hn
hj:
	qz = 0
	goto hk
gU:
	yF = int32(*(*uint8)(unsafe.Add(a, uint32(h+86))))
	if yF&30 != 0 {
		ei = hT
		cv = ar
		goto y
	}
	hU = *(*int32)(unsafe.Add(a, uint32(h+60)))
	hV = 0
ho:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qB = int32(*(*int8)(unsafe.Add(a, uint32(hV+hU))))
	if qB < 0 {
		hV = hV + 1
		goto ho
	}
	m.StepsLeft = b - 1
	Fn4584(m, hU)
	a = m.M
	b = m.StepsLeft
	ei = qB
	cv = hU
	goto y
gV:
	yH = *(*int32)(unsafe.Add(a, uint32(h+88)))
	bq = yH & 8191
	goto gW
gX:
	cu = yK
	goto gY
gZ:
	hW = 0
	goto g0
g1:
	yQ = *(*int32)(unsafe.Add(a, uint32(h+88)))
	hZ = int32(uint32(yQ)>>20) & 7
	goto g2
g3:
	qF = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 89478486 <= qF {
		j1 = a0
		j2 = a1
		rk = h
		j3 = a2
		j4 = a3
		rl = ej
		j5 = a4
		j6 = a5
		j7 = qF
		rm = hZ
		rn = ei
		ro = a6
		j8 = a7
		j9 = a8
		ka = a9
		kb = ba
		rp = cv
		kc = bb
		eK = bc
		kd = bd
		ke = be
		kf = bf
		rq = ad
		rr = bg
		rs = bh
		rt = bi
		ru = bj
		kg = bk
		rv = bl
		rw = bm
		rx = bn
		ry = bo
		goto gf
	}
	m.StepsLeft = b - 1
	Fn4584(m, ej)
	a = m.M
	b = m.StepsLeft
	goto g4
g5:
	qK = 44
	goto g7
g8:
	yX = *(*int32)(unsafe.Add(a, uint32(h+8)))
	sN = *(*int64)(unsafe.Add(a, uint32(h+16)))
	bY = base.I32_wrap_i64(sN)
	if bY&1 == 0 {
		goto hp
	}
	el = base.I32_wrap_i64(int64(uint64(sN)>>48)) & 255
	em = int32(uint32(bY)>>1) & 127
z:
	m.StepsLeft = b - 1
	Fn4584(m, h2)
	a = m.M
	b = m.StepsLeft
	qO = em
	qP = el
	qQ = yX
	goto g9
hq:
	qN = 0
	yY = int32(*(*uint16)(unsafe.Add(a, uint32(bY))))
	if yY&48 == qN {
		el = qM
		em = qN
		goto z
	}
	yZ = *(*int32)(unsafe.Add(a, uint32(bY+24)))
	y0 = *(*int32)(unsafe.Add(a, uint32(bY+28)))
	el = yZ
	em = y0
	goto z
hp:
	qM = 0
	if bY != -24 {
		goto hq
	}
	el = qM
	em = 0
	goto z
ha:
	m.StepsLeft = b - 1
	Fn4584(m, h3)
	a = m.M
	b = m.StepsLeft
	qR = base.B2i32(h3 == -24)
	goto hb
hc:
	y2 = *(*int32)(unsafe.Add(a, uint32(h - -64)))
	m.StepsLeft = b - 1
	Fn4584(m, y2)
	a = m.M
	b = m.StepsLeft
	goto hd
he:
	y4 = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	bZ = y4
	goto hf
hg:
	qS = *(*int32)(unsafe.Add(a, uint32(bZ+40)))
	if qS != 0 {
		goto hr
	}
hs:
	qU = *(*int32)(unsafe.Add(a, uint32(bZ+48)))
	if qU != 0 {
		goto ht
	}
hu:
	h6 = *(*int32)(unsafe.Add(a, uint32(bZ+104)))
	if h6 != 0 {
		goto hv
	}
hw:
	m.StepsLeft = b - 1
	Fn4584(m, bZ)
	a = m.M
	b = m.StepsLeft
	goto hh
hr:
	h4 = qS
hx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qT = *(*int32)(unsafe.Add(a, uint32(h4)))
	m.StepsLeft = b - 1
	Fn4584(m, h4)
	a = m.M
	b = m.StepsLeft
	if qT != 0 {
		h4 = qT
		goto hx
	}
	goto hs
ht:
	h5 = qU
hy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qV = *(*int32)(unsafe.Add(a, uint32(h5)))
	m.StepsLeft = b - 1
	Fn4584(m, h5)
	a = m.M
	b = m.StepsLeft
	if qV != 0 {
		h5 = qV
		goto hy
	}
	goto hu
hv:
	y5 = *(*int32)(unsafe.Add(a, uint32(h6+12)))
	m.StepsLeft = b - 1
	Fn4510(m, y5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4510(m, h6)
	a = m.M
	b = m.StepsLeft
	goto hw
f2:
	m.G0 = ey + 16
	eL = en
	eM = eo
	eN = ep
	eO = eq
	eP = er
	eQ = es
	kh = et
	eR = eu
	eS = ev
	eT = ew
	eU = ex
	eV = ez
	eW = eA
	eX = eB
	eY = eC
	goto K
f4:
	q1 = 0
	y8 = m.G1
	if y8 == 2 {
		goto hz
	}
	iT = eD
	q3 = q1
hA:
	zf = m.G1
	if zf == 2 {
		goto hB
	}
	q4 = q1
hC:
	zm = m.G1
	if zm == 0 {
		goto hD
	}
	iU = iT
	iV = q3
hE:
	zp = m.G1
	q5 = 0
	if base.B2i32(zp == q5)|base.B2i32(q4 == q5) != 0 {
		goto hF
	}
hG:
	zr = m.G1
	if zr == 0 {
		goto hH
	}
hI:
	q7 = 1
	zB = m.G1
	if zB == q7 {
		cw = io
		cx = ip
		cy = iq
		cz = ir
		cA = is
		cB = it
		cC = iu
		cD = iv
		cE = iw
		cF = eD
		cG = ix
		cH = iy
		cI = iz
		cJ = iA
		cK = iB
		cL = iC
		cM = iD
		cN = iE
		cO = iF
		cP = iG
		cQ = iH
		cR = iI
		cS = iJ
		cT = iL
		cU = iM
		cV = iN
		cW = iO
		cX = iP
		cY = iQ
		cZ = iR
		c0 = iS
		c1 = q7
		goto f
	}
	goto f5
hz:
	y9 = m.G2
	za = m.G2
	zb = *(*int32)(unsafe.Add(a, uint32(za)))
	*(*int32)(unsafe.Add(a, uint32(y9))) = zb - 8
	zc = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(zc)))
	zd = *(*int32)(unsafe.Add(a, uint32(q2)))
	ze = *(*int32)(unsafe.Add(a, uint32(q2)+4))
	iT = zd
	q3 = ze
	goto hA
hJ:
	zs = m.G2
	zt = *(*int32)(unsafe.Add(a, uint32(zs)))
	*(*int32)(unsafe.Add(a, uint32(zt))) = 0
	zu = m.G2
	zv = m.G2
	zw = *(*int32)(unsafe.Add(a, uint32(zv)))
	*(*int32)(unsafe.Add(a, uint32(zu))) = zw + 4
	zx = m.G2
	q6 = *(*int32)(unsafe.Add(a, uint32(zx)))
	*(*int32)(unsafe.Add(a, uint32(q6))) = iU
	*(*int32)(unsafe.Add(a, uint32(q6)+4)) = iV
	zy = m.G2
	zz = m.G2
	zA = *(*int32)(unsafe.Add(a, uint32(zz)))
	*(*int32)(unsafe.Add(a, uint32(zy))) = zA + 8
	goto hI
hB:
	zg = m.G2
	zh = m.G2
	zi = *(*int32)(unsafe.Add(a, uint32(zh)))
	*(*int32)(unsafe.Add(a, uint32(zg))) = zi - 4
	zj = m.G2
	zk = *(*int32)(unsafe.Add(a, uint32(zj)))
	zl = *(*int32)(unsafe.Add(a, uint32(zk)))
	q4 = zl
	goto hC
hD:
	zn = m.G0
	eE = zn - 16
	m.G0 = eE
	*(*int32)(unsafe.Add(a, uint32(eE))) = iT
	*(*int32)(unsafe.Add(a, uint32(eE)+4)) = 8
	zo = *(*int32)(unsafe.Add(a, _consts[25]))
	iU = zo
	iV = eE
	goto hE
hF:
	m.StepsLeft = b - 1
	Fn3962(m, iU, 16957968, iV)
	a = m.M
	b = m.StepsLeft
	zq = m.G1
	if zq == 1 {
		goto hJ
	}
	goto hG
hH:
	base.Wasm_trap_unreachable()
	for {
	}
f6:
	base.Wasm_trap_unreachable()
	for {
	}
f8:
	q8 = 0
	zE = m.G1
	if zE == 2 {
		goto hK
	}
	jr = eF
	ra = q8
hL:
	zL = m.G1
	if zL == 2 {
		goto hM
	}
	rb = q8
hN:
	zS = m.G1
	if zS == 0 {
		goto hO
	}
	js = jr
	jt = ra
hP:
	zV = m.G1
	rc = 0
	if base.B2i32(zV == rc)|base.B2i32(rb == rc) != 0 {
		goto hQ
	}
hR:
	zX = m.G1
	if zX == 0 {
		goto hS
	}
hT:
	z7 = m.G1
	if z7 == 1 {
		cw = iW
		cx = iX
		cy = iY
		cz = iZ
		cA = i0
		cB = i1
		cC = i2
		cD = i3
		cE = eF
		cF = i4
		cG = i5
		cH = i6
		cI = i7
		cJ = i8
		cK = i9
		cL = ja
		cM = jb
		cN = jc
		cO = jd
		cP = je
		cQ = jf
		cR = jg
		cS = jh
		cT = jj
		cU = jk
		cV = jl
		cW = jm
		cX = jn
		cY = jo
		cZ = jp
		c0 = jq
		c1 = 2
		goto f
	}
	goto f9
hK:
	zF = m.G2
	zG = m.G2
	zH = *(*int32)(unsafe.Add(a, uint32(zG)))
	*(*int32)(unsafe.Add(a, uint32(zF))) = zH - 8
	zI = m.G2
	q9 = *(*int32)(unsafe.Add(a, uint32(zI)))
	zJ = *(*int32)(unsafe.Add(a, uint32(q9)))
	zK = *(*int32)(unsafe.Add(a, uint32(q9)+4))
	jr = zJ
	ra = zK
	goto hL
hU:
	zY = m.G2
	zZ = *(*int32)(unsafe.Add(a, uint32(zY)))
	*(*int32)(unsafe.Add(a, uint32(zZ))) = 0
	z0 = m.G2
	z1 = m.G2
	z2 = *(*int32)(unsafe.Add(a, uint32(z1)))
	*(*int32)(unsafe.Add(a, uint32(z0))) = z2 + 4
	z3 = m.G2
	rd = *(*int32)(unsafe.Add(a, uint32(z3)))
	*(*int32)(unsafe.Add(a, uint32(rd))) = js
	*(*int32)(unsafe.Add(a, uint32(rd)+4)) = jt
	z4 = m.G2
	z5 = m.G2
	z6 = *(*int32)(unsafe.Add(a, uint32(z5)))
	*(*int32)(unsafe.Add(a, uint32(z4))) = z6 + 8
	goto hT
hM:
	zM = m.G2
	zN = m.G2
	zO = *(*int32)(unsafe.Add(a, uint32(zN)))
	*(*int32)(unsafe.Add(a, uint32(zM))) = zO - 4
	zP = m.G2
	zQ = *(*int32)(unsafe.Add(a, uint32(zP)))
	zR = *(*int32)(unsafe.Add(a, uint32(zQ)))
	rb = zR
	goto hN
hO:
	zT = m.G0
	eG = zT - 16
	m.G0 = eG
	*(*int32)(unsafe.Add(a, uint32(eG))) = jr
	*(*int32)(unsafe.Add(a, uint32(eG)+4)) = 80
	zU = *(*int32)(unsafe.Add(a, _consts[25]))
	js = zU
	jt = eG
	goto hP
hQ:
	m.StepsLeft = b - 1
	Fn3962(m, js, 16957968, jt)
	a = m.M
	b = m.StepsLeft
	zW = m.G1
	if zW == 1 {
		goto hU
	}
	goto hR
hS:
	base.Wasm_trap_unreachable()
	for {
	}
ga:
	base.Wasm_trap_unreachable()
	for {
	}
gc:
	re = 0
	Aa = m.G1
	if Aa == 2 {
		goto hV
	}
	jY = eH
	rg = re
hW:
	Ah = m.G1
	if Ah == 2 {
		goto hX
	}
	rh = re
hY:
	Ao = m.G1
	if Ao == 0 {
		goto hZ
	}
	jZ = jY
	j0 = rg
h0:
	Ar = m.G1
	ri = 0
	if base.B2i32(Ar == ri)|base.B2i32(rh == ri) != 0 {
		goto h1
	}
h2:
	At = m.G1
	if At == 0 {
		goto h3
	}
h4:
	AD = m.G1
	if AD == 1 {
		cw = ju
		cx = jv
		cy = jw
		cz = jx
		cA = jy
		cB = jz
		cC = jA
		cD = jB
		cE = eH
		cF = jC
		cG = eI
		cH = jD
		cI = jE
		cJ = jF
		cK = jG
		cL = jH
		cM = jI
		cN = jJ
		cO = jK
		cP = jL
		cQ = jM
		cR = jN
		cS = jO
		cT = jQ
		cU = jR
		cV = jS
		cW = jT
		cX = jU
		cY = jV
		cZ = jW
		c0 = jX
		c1 = 3
		goto f
	}
	goto gd
hV:
	Ab = m.G2
	Ac = m.G2
	Ad = *(*int32)(unsafe.Add(a, uint32(Ac)))
	*(*int32)(unsafe.Add(a, uint32(Ab))) = Ad - 8
	Ae = m.G2
	rf = *(*int32)(unsafe.Add(a, uint32(Ae)))
	Af = *(*int32)(unsafe.Add(a, uint32(rf)))
	Ag = *(*int32)(unsafe.Add(a, uint32(rf)+4))
	jY = Af
	rg = Ag
	goto hW
h5:
	Au = m.G2
	Av = *(*int32)(unsafe.Add(a, uint32(Au)))
	*(*int32)(unsafe.Add(a, uint32(Av))) = 0
	Aw = m.G2
	Ax = m.G2
	Ay = *(*int32)(unsafe.Add(a, uint32(Ax)))
	*(*int32)(unsafe.Add(a, uint32(Aw))) = Ay + 4
	Az = m.G2
	rj = *(*int32)(unsafe.Add(a, uint32(Az)))
	*(*int32)(unsafe.Add(a, uint32(rj))) = jZ
	*(*int32)(unsafe.Add(a, uint32(rj)+4)) = j0
	AA = m.G2
	AB = m.G2
	AC = *(*int32)(unsafe.Add(a, uint32(AB)))
	*(*int32)(unsafe.Add(a, uint32(AA))) = AC + 8
	goto h4
hX:
	Ai = m.G2
	Aj = m.G2
	Ak = *(*int32)(unsafe.Add(a, uint32(Aj)))
	*(*int32)(unsafe.Add(a, uint32(Ai))) = Ak - 4
	Al = m.G2
	Am = *(*int32)(unsafe.Add(a, uint32(Al)))
	An = *(*int32)(unsafe.Add(a, uint32(Am)))
	rh = An
	goto hY
hZ:
	Ap = m.G0
	eJ = Ap - 16
	m.G0 = eJ
	*(*int32)(unsafe.Add(a, uint32(eJ))) = jY
	*(*int32)(unsafe.Add(a, uint32(eJ)+4)) = eI
	Aq = *(*int32)(unsafe.Add(a, _consts[25]))
	jZ = Aq
	j0 = eJ
	goto h0
h1:
	m.StepsLeft = b - 1
	Fn3962(m, jZ, 16957924, j0)
	a = m.M
	b = m.StepsLeft
	As = m.G1
	if As == 1 {
		goto h5
	}
	goto h2
h3:
	base.Wasm_trap_unreachable()
	for {
	}
ge:
	base.Wasm_trap_unreachable()
	for {
	}
gg:
	*(*int32)(unsafe.Add(a, uint32(eK))) = j7
	goto gh
gi:
	m.StepsLeft = b - 1
	Fn4060(m, 16906376, eK)
	a = m.M
	b = m.StepsLeft
	AH = m.G1
	if AH == 1 {
		cw = j1
		cx = j2
		cy = rk
		cz = j3
		cA = j4
		cB = rl
		cC = j5
		cD = j6
		cE = j7
		cF = rm
		cG = rn
		cH = ro
		cI = j8
		cJ = j9
		cK = ka
		cL = kb
		cM = rp
		cN = kc
		cO = eK
		cP = kd
		cQ = ke
		cR = kf
		cS = rq
		cT = rs
		cU = rt
		cV = ru
		cW = kg
		cX = rv
		cY = rw
		cZ = rx
		c0 = ry
		c1 = 4
		goto f
	}
	goto gj
gk:
	base.Wasm_trap_unreachable()
	for {
	}
eX:
	rE = 0
	AV = m.G1
	if AV == 2 {
		goto h6
	}
	kw = e3
h7:
	A2 = m.G1
	if A2 == 2 {
		goto h8
	}
	rF = rE
h9:
	A9 = m.G1
	if A9 == 0 {
		goto ia
	}
	ky = kw
	rI = rE
ib:
	Ba = m.G1
	if Ba == 0 {
		goto ic
	}
id:
	Bb = m.G1
	rJ = 0
	if base.B2i32(Bb == rJ)|base.B2i32(rF == rJ) != 0 {
		goto ie
	}
ig:
	Bd = m.G1
	if Bd == 0 {
		goto ih
	}
ii:
	Be = m.G1
	if Be == 0 {
		goto ij
	}
l:
	Bp = m.G1
	if Bp == 1 {
		fo = eZ
		fp = e0
		fq = e1
		fr = kt
		fs = e2
		ft = e3
		fu = e4
		fv = e5
		fw = e6
		fx = kv
		fy = e7
		fz = e8
		fA = e9
		fB = fa
		fC = 2
		goto j
	}
	goto eY
h6:
	AW = m.G2
	AX = m.G2
	AY = *(*int32)(unsafe.Add(a, uint32(AX)))
	*(*int32)(unsafe.Add(a, uint32(AW))) = AY - 4
	AZ = m.G2
	A0 = *(*int32)(unsafe.Add(a, uint32(AZ)))
	A1 = *(*int32)(unsafe.Add(a, uint32(A0)))
	kw = A1
	goto h7
ik:
	Bf = m.G2
	Bg = *(*int32)(unsafe.Add(a, uint32(Bf)))
	*(*int32)(unsafe.Add(a, uint32(Bg))) = 0
	Bh = m.G2
	Bi = m.G2
	Bj = *(*int32)(unsafe.Add(a, uint32(Bi)))
	rK = 4
	*(*int32)(unsafe.Add(a, uint32(Bh))) = Bj + rK
	Bk = m.G2
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)))
	*(*int32)(unsafe.Add(a, uint32(Bl))) = ky
	Bm = m.G2
	Bn = m.G2
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)))
	*(*int32)(unsafe.Add(a, uint32(Bm))) = Bo + rK
	goto l
h8:
	A3 = m.G2
	A4 = m.G2
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)))
	*(*int32)(unsafe.Add(a, uint32(A3))) = A5 - 4
	A6 = m.G2
	A7 = *(*int32)(unsafe.Add(a, uint32(A6)))
	A8 = *(*int32)(unsafe.Add(a, uint32(A7)))
	rF = A8
	goto h9
ia:
	kx = *(*int32)(unsafe.Add(a, uint32(kw+8)))
	if kx == 0 {
		goto l
	}
	rG = kx + 4
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	*(*int32)(unsafe.Add(a, uint32(rG))) = rH - 1
	ky = kx
	rI = rH
	goto ib
ic:
	switch rI {
	case 0:
	case 1:
		goto ii
	default:
		goto l
	}
	goto id
ie:
	m.StepsLeft = b - 1
	Fn3986(m, 16908157, 1026, 16872434, 16950810)
	a = m.M
	b = m.StepsLeft
	Bc = m.G1
	if Bc == 1 {
		goto ik
	}
	goto ig
ih:
	base.Wasm_trap_unreachable()
	for {
	}
ij:
	m.StepsLeft = b - 1
	Fn4584(m, ky)
	a = m.M
	b = m.StepsLeft
	goto l
e0:
	Bs = *(*int32)(unsafe.Add(a, uint32(kD+4)))
	m.StepsLeft = b - 1
	Fn4584(m, Bs)
	a = m.M
	b = m.StepsLeft
	ae = kz
	af = kA
	ag = kB
	ah = kC
	ai = kE
	aj = kF
	as = kG
	ak = kH
	at = kI
	al = kJ
	am = kK
	goto c
e2:
	if b4&3 != 0 {
		aE = b0
		aF = b1
		aG = b2
		aH = b3
		aI = b5
		aJ = b6
		aK = b7
		aL = b8
		aM = b9
		aN = ca
		aO = cb
		goto d
	}
	if base.B2i32(fb&31 == 26)&base.B2i32(fb&127002 != 53274) != 0 {
		aE = b0
		aF = b1
		aG = b2
		aH = b3
		aI = b5
		aJ = b6
		aK = b7
		aL = b8
		aM = b9
		aN = ca
		aO = cb
		goto d
	}
	Bu = int32(*(*uint8)(unsafe.Add(a, uint32(b4+11))))
	if Bu&4 == 0 {
		aE = b0
		aF = b1
		aG = b2
		aH = b3
		aI = b5
		aJ = b6
		aK = b7
		aL = b8
		aM = b9
		aN = ca
		aO = cb
		goto d
	}
	Bv = *(*int32)(unsafe.Add(a, uint32(b4+32)))
	Bw = int32(*(*uint8)(unsafe.Add(a, uint32(b4+12))))
	if !(5 <= uint32(Bw)) {
	}
	m.StepsLeft = b - 1
	Fn4584(m, Bv)
	a = m.M
	b = m.StepsLeft
	ae = b0
	af = b1
	ag = b2
	ah = b3
	ai = b5
	aj = b6
	as = b7
	ak = b8
	at = b9
	al = ca
	am = cb
	goto c
e4:
	if kM&262144 == 0 {
		aE = fc
		aF = fd
		aG = fe
		aH = ff
		aI = fg
		aJ = fh
		aK = fi
		aL = fj
		aM = fk
		aN = fl
		aO = fm
		goto d
	}
	By = *(*int32)(unsafe.Add(a, uint32(kL+12)))
	m.StepsLeft = b - 1
	Fn4584(m, By)
	a = m.M
	b = m.StepsLeft
	ae = fc
	af = fd
	ag = fe
	ah = ff
	ai = fg
	aj = fh
	as = fi
	ak = fj
	at = fk
	al = fl
	am = fm
	goto c
e6:
	BA = *(*int32)(unsafe.Add(a, uint32(fn+24)))
	BB = int32(*(*uint8)(unsafe.Add(a, uint32(fn+4))))
	if !(5 <= uint32(BB)) {
	}
	m.StepsLeft = b - 1
	Fn4584(m, BA)
	a = m.M
	b = m.StepsLeft
	ae = kN
	af = kO
	ag = kP
	ah = kQ
	ai = kR
	aj = kS
	as = kT
	ak = kU
	at = kV
	al = kW
	am = kX
	goto c
e8:
	m.StepsLeft = b - 1
	Fn3982(m, 16882142, 0)
	a = m.M
	b = m.StepsLeft
	BD = m.G1
	if BD == 1 {
		fo = kY
		fp = kZ
		fq = k0
		fr = rV
		fs = k1
		ft = k2
		fu = k3
		fv = k4
		fw = k5
		fx = rX
		fy = k6
		fz = k7
		fA = k8
		fB = k9
		fC = 3
		goto j
	}
	goto e9
fa:
	base.Wasm_trap_unreachable()
	for {
	}
fc:
	BG = *(*int32)(unsafe.Add(a, uint32(r2+12)))
	m.StepsLeft = b - 1
	Fn4584(m, BG)
	a = m.M
	b = m.StepsLeft
	goto fd
bb:
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = fE
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = fD
	*(*int32)(unsafe.Add(a, uint32(br))) = fF
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn3982(m, 16781737, br)
	a = m.M
	b = m.StepsLeft
	BU = m.G1
	if BU == 1 {
		P = lf
		Q = fD
		R = fE
		S = fF
		T = br
		U = lg
		V = li
		W = lj
		X = lk
		Y = 9
		goto b
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	c2 = 0
	BX = m.G1
	if BX == 2 {
		goto il
	}
	sp = c2
	aP = fG
	sq = c2
	sr = c2
	ss = sm
im:
	B7 = m.G1
	if B7 == 2 {
		goto in
	}
	st = c2
io:
	Ce = m.G1
	if Ce == 0 {
		goto ip
	}
	lo = sp
	su = c2
	sv = sq
	sw = sr
	lp = ss
iq:
	Ch = m.G1
	if Ch == 0 {
		goto ir
	}
	lq = lo
	lr = sv
is:
	Ci = m.G1
	if lr != 0 {
		goto it
	}
	sz = 1
iu:
	ls = 0
	Cj = m.G1
	if base.B2i32(Cj == ls)|base.B2i32(st == ls) != 0 {
		goto iv
	}
	sA = ls
iw:
	if sA != 0 {
		goto ix
	}
	lt = lq
iy:
	Cm = m.G1
	if Cm == 0 {
		goto iz
	}
Q:
	Co = m.G1
	if Co == 0 {
		goto iA
	}
m:
	Cy = m.G1
	if Cy == 1 {
		P = ll
		Q = fG
		R = lm
		S = si
		T = ln
		U = sj
		V = sl
		W = sn
		X = so
		Y = 10
		goto b
	}
	goto bi
il:
	BY = m.G2
	BZ = m.G2
	B0 = *(*int32)(unsafe.Add(a, uint32(BZ)))
	*(*int32)(unsafe.Add(a, uint32(BY))) = B0 - 20
	B1 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(B1)))
	B2 = *(*int32)(unsafe.Add(a, uint32(c3)))
	B3 = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	B4 = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	B5 = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	B6 = *(*int32)(unsafe.Add(a, uint32(c3)+16))
	sp = B3
	aP = B2
	sq = B4
	sr = B5
	ss = B6
	goto im
iB:
	Cp = m.G2
	Cq = *(*int32)(unsafe.Add(a, uint32(Cp)))
	*(*int32)(unsafe.Add(a, uint32(Cq))) = 0
	Cr = m.G2
	Cs = m.G2
	Ct = *(*int32)(unsafe.Add(a, uint32(Cs)))
	*(*int32)(unsafe.Add(a, uint32(Cr))) = Ct + 4
	Cu = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(Cu)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = aP
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = lq
	*(*int32)(unsafe.Add(a, uint32(c4)+8)) = lr
	*(*int32)(unsafe.Add(a, uint32(c4)+12)) = sw
	*(*int32)(unsafe.Add(a, uint32(c4)+16)) = lp
	Cv = m.G2
	Cw = m.G2
	Cx = *(*int32)(unsafe.Add(a, uint32(Cw)))
	*(*int32)(unsafe.Add(a, uint32(Cv))) = Cx + 20
	goto m
in:
	B8 = m.G2
	B9 = m.G2
	Ca = *(*int32)(unsafe.Add(a, uint32(B9)))
	*(*int32)(unsafe.Add(a, uint32(B8))) = Ca - 4
	Cb = m.G2
	Cc = *(*int32)(unsafe.Add(a, uint32(Cb)))
	Cd = *(*int32)(unsafe.Add(a, uint32(Cc)))
	st = Cd
	goto io
ip:
	fH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if fH&8192 == 0 {
		goto m
	}
	if aP == 0 {
		goto R
	}
	if aP&3 != 0 {
		goto R
	}
	if fH&1073745920 != 0 {
		goto m
	}
R:
	Cf = *(*int32)(unsafe.Add(a, uint32(aP+20)))
	Cg = *(*int32)(unsafe.Add(a, uint32(aP+16)))
	lo = fH
	su = base.B2i32(uint32(fH&532676608) < 12582912)
	sv = 1
	sw = Cf
	lp = Cg
	goto iq
ir:
	if su != 0 {
		goto Q
	}
	sx = 127
	sy = int32(uint32(lo)>>22) & sx
	lq = sy
	lr = base.B2i32(sy != sx)
	goto is
it:
	sz = Ci
	goto iu
iv:
	sA = sz
	goto iw
ix:
	m.StepsLeft = b - 1
	Ck = Fn3537(m, aP)
	a = m.M
	b = m.StepsLeft
	Cl = m.G1
	if Cl == 1 {
		goto iB
	}
	lt = Ck
	goto iy
iz:
	if lt < 0 {
		goto iC
	}
	Cn = *(*int32)(unsafe.Add(a, _consts[26]))
	if !(Cn <= lt&16777215) {
	}
iC:
	goto Q
iA:
	m.StepsLeft = b - 1
	Fn4584(m, lp)
	a = m.M
	b = m.StepsLeft
	goto m
bj:
	CA = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if CA&128 == 0 {
		ly = i
		lz = 1
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 157
	*(*int64)(unsafe.Add(a, uint32(g+8))) = 0
	lu = k + 552
	CB = *(*int32)(unsafe.Add(a, uint32(lu)))
	fI = CB
iD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(lu)))
	if fI == fJ {
		goto iE
	}
	sB = fJ
iF:
	*(*int32)(unsafe.Add(a, uint32(lu))) = sB
	if fI != fJ {
		fI = fJ
		goto iD
	}
	sC = *(*int32)(unsafe.Add(a, uint32(g&-65536)))
	sD = sC + 22
	CC = int32(*(*uint16)(unsafe.Add(a, uint32(sD))))
	sE = 1
	CD = CC + sE
	*(*uint16)(unsafe.Add(a, uint32(sD))) = uint16(CD)
	CE = *(*int32)(unsafe.Add(a, uint32(sC+32)))
	lv = CE + 24
	CF = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = CF + sE
	sF = lv
	goto bk
iE:
	sB = g
	goto iF
bl:
	sG = lw
	goto bm
bn:
	m.G0 = ly + 48
	m.StepsLeft = b
	return lz
}
func Fn5481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, ln, lo, lp, lq, lr, E, ls, lt, lu, lv, lw, lx, ly, lz, lA int32
	var lB, lC, lD, lE, lF, ax, ay, ah, b4, aZ, gc, az, el, aA, gd, ge int32
	var gf, aB, aC, lG, lH, lI, lJ, lK, lL, lM, i, lN, lO, gg, gh, b5 int32
	var c, a0, lP, em, b6, b7, gi, gj, gk, gl, lQ, gm, b8, en, eo, ep int32
	var eq, b9, ca, lR, gn, gp, lS, lT, a1, lU, gq, gr, a2, er, cb, cc int32
	var cd, ai, ce, a3, lV, es, lW, lX, lY, lZ, l5, gs, l6, l7, gt, gu int32
	var l8, l9, ma, mb, mc, md, me, gv, mf, mg, gw, mh, gx, cf, a4, mi int32
	var mj, gy, mk, ml, mm, mn, mo, mp, mq, mr, ms, gz, mt, mu, mv, gA int32
	var gB, mw, et, mx, cg, ch, my, aD, mz, mA, mB, mC, mD, U, mE, mF int32
	var mG, mH, mI, mJ, mK, mL, mM, a5, ci, eu, a6, gC, gD, gE, gF, gG int32
	var mN, mO, mP, mQ, mR, mS, mT, cj, mU, mV, ev, gH, mW, ew, mX, gI int32
	var ex, ey, ck, ez, eA, mY, gJ, gK, mZ, m0, Y, m1, m2, cl, m3, m4 int32
	var gL, m5, m6, m7, m8, m9, na, nb, eB, eC, eD, nc, nd, ne, nf, ng int32
	var nh, V, ni, nj, nk, nl, nm, d, h, eE, eF, a7, gM, eG, eH, eI int32
	var nn, no, cm, gN, gO, a8, gP, np, gQ, a9, ba, nq, gR, nr, ns, nt int32
	var gS, gT, nu, eJ, eK, gU, eL, nv, eM, gV, gW, nw, gX, gY, gZ, g0 int32
	var f, g, y, e, eN, C, A, cn, R, eO, co, nx, eP, g1, ny, nz int32
	var nA, nB, nC, nD, nE, cp, g2, cq, eQ, nF, g3, nG, g4, cr, eR, eS int32
	var g5, nH, nI, nJ, nK, nL, nM, nN, cs, eT, g6, g7, g8, nO, g9, eU int32
	var ct, ha, hb, eV, cu, W, J, nP, hc, eW, nQ, nR, nS, nT, nU, nV int32
	var nW, nX, cv, nY, nZ, n0, n1, n2, n3, n4, n5, hd, he, n6, n7, hf int32
	var n8, n9, oa, ob, oc, od, hg, oe, of, og, oh, oi, hh, oj, cw, ok int32
	var cx, ol, hi, hj, eX, aj, S, om, on, cy, oo, op, oq, K, or, cz int32
	var os, hk, ot, bb, ou, hl, ov, ow, ox, oy, oz, oA, oB, oC, oD, oE int32
	var cA, oF, oG, oH, oI, oJ, oK, oL, oM, hm, oN, oO, oP, oQ, oR, oS int32
	var oT, hn, oU, oV, oW, oX, oY, ho, oZ, hp, eY, cB, o0, hq, o1, o2 int32
	var ak, cC, o3, o4, o5, L, o6, cD, o7, hr, o8, bc, o9, hs, pa, pb int32
	var pc, pd, pe, pf, pg, ph, pi, pj, cE, pk, pl, pm, pn, po, pp, pq int32
	var pr, ht, ps, pt, pu, pv, pw, px, py, hu, pz, pA, pB, pC, pD, hv int32
	var pE, hw, eZ, e0, pF, pG, bd, cF, pH, hx, e1, pI, pJ, pK, pL, pM int32
	var be, pN, pO, pP, pQ, pR, N, e2, bf, hy, hz, pS, pT, pU, pV, pW int32
	var pX, pY, e3, pZ, hA, hB, hC, p0, hD, e4, cG, p1, hE, p2, p3, e5 int32
	var p4, hF, p5, p6, hG, hH, hI, hJ, p7, p8, p9, qa, qb, qc, bg, qd int32
	var qe, qf, e6, qg, hK, qh, qi, e7, hL, e8, hM, hN, hO, qj, qk, hP int32
	var cH, hQ, F, hR, ql, hS, hT, hU, qm, e9, qn, cI, fa, fb, qo, cJ int32
	var qp, qq, qr, qs, qt, cK, qu, qv, qw, qx, cL, aE, hV, hW, qy, qz int32
	var qA, qB, qC, qD, qE, fc, qF, qG, hX, cM, cN, qH, hY, qI, qJ, Z int32
	var qK, hZ, h0, qL, qM, h1, fd, fe, qN, qO, h2, qP, qQ, qR, qS, h3 int32
	var h4, h5, h6, qT, qU, qV, qW, qX, qY, cO, qZ, q0, q1, h7, q2, D int32
	var q3, cP, ff, q4, q5, h8, h9, cQ, cR, aa, q6, q7, q8, H, bh, q9 int32
	var ra, fg, fh, rb, rc, bi, rd, re, rf, rg, rh, ri, rj, rk, cS, rl int32
	var rm, rn, ro, rp, rq, rr, rs, ia, rt, ru, rv, rw, rx, ry, rz, ib int32
	var rA, rB, rC, rD, rE, ic, rF, id, rG, bj, rH, cT, rI, ie, ig, ih int32
	var rJ, rK, ii, rL, rM, ij, bk, cU, bl, cV, rN, ik, rO, rP, fi, rQ int32
	var il, bm, im, in, rR, rS, rT, cW, cX, cY, rU, io, rV, rW, bn, rX int32
	var ip, iq, rY, rZ, cZ, c0, fj, r0, ir, r1, r2, al, r3, is, it, iu int32
	var iv, iw, r4, r5, ix, r6, r7, c1, c2, c3, fk, r8, iy, iz, r9, sa int32
	var iA, iB, bo, iC, fl, sb, fm, iD, iE, bp, iF, fn, bq, sc, sd, se int32
	var sf, br, c4, bs, sg, iG, sh, si, fo, sj, iH, fp, fq, fr, fs, bt int32
	var ft, sk, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, ab, ac, iS, z int32
	var B, aF, sl, iT, bu, c5, sm, bv, sn, so, sp, iU, sq, sr, ss, c6 int32
	var st, su, iV, sv, sw, iW, c7, sx, iX, sy, sz, aG, sA, iY, iZ, i0 int32
	var c8, sB, c9, sC, sD, sE, i1, i2, i3, ad, sF, da, fu, db, dc, dd int32
	var sG, i4, i5, i6, sH, sI, i7, sJ, sK, i8, bw, bx, de, df, sL, i9 int32
	var sM, sN, fv, sO, ja, jb, by, jc, sP, sQ, sR, dg, dh, di, sS, jd int32
	var sT, sU, bz, sV, je, jf, sW, sX, dj, dk, fw, sY, jg, sZ, s0, am int32
	var s1, jh, ji, jj, jk, jl, s2, s3, jm, s4, s5, dl, dm, dn, fx, s6 int32
	var jn, jo, s7, s8, jp, jq, jr, aH, fy, s9, js, jt, ju, jv, bA, aI int32
	var bB, aJ, ta, do, tb, dp, tc, jw, jx, jy, td, te, jz, tf, tg, jA int32
	var bC, bD, dq, dr, th, jB, ti, tj, fz, tk, jC, jD, bE, jE, tl, tm int32
	var tn, ds, dt, du, to, jF, tp, tq, bF, tr, jG, jH, ts, tt, dv, dw int32
	var fA, tu, jI, tv, tw, an, tx, jJ, jK, jL, jM, jN, ty, tz, jO, tA int32
	var tB, dx, dy, dz, fB, tC, jP, jQ, tD, tE, jR, jS, jT, bG, jU, tF int32
	var jV, jW, jX, jY, jZ, j0, dA, j1, j2, tG, j3, j4, tH, j5, dB, X int32
	var dC, bH, tI, tJ, dD, fC, j6, j7, tK, tL, j8, fD, fE, j9, tM, ka int32
	var kb, kc, bI, bJ, aK, ao, tN, tO, dE, tP, tQ, tR, fF, tS, bK, fG int32
	var tT, dF, tU, tV, tW, dG, dH, dI, dJ, tX, kd, tY, tZ, aL, t0, ke int32
	var kf, kg, aM, aN, O, fH, bL, t1, bM, t2, t3, dK, t4, t5, t6, fI int32
	var t7, bN, fJ, t8, t9, ua, dL, dM, dN, ub, kh, uc, ud, bO, ue, ki int32
	var kj, uf, ug, dO, bP, aO, aP, uh, bQ, ui, kk, uj, uk, fK, ul, fL int32
	var dP, um, kl, un, uo, km, kn, bR, up, ko, kp, kq, fM, dQ, dR, uq int32
	var ur, us, kr, ut, uu, uv, dS, dT, uw, ks, kt, ux, uy, bS, uz, ku int32
	var kv, kw, kx, ky, aQ, aR, aS, aT, aU, uA, kz, kA, fN, fO, fP, fQ int32
	var uB, kB, uC, fR, kC, fS, kD, kE, kF, bT, ap, T, aq, aV, dU, ar int32
	var uD, dV, uE, kG, kH, fT, uF, uG, kI, uH, kJ, kK, bU, bV, dW, dX int32
	var dY, uI, kL, uJ, uK, fU, uL, ae, kM, kN, kO, kP, uM, kQ, uN, kR int32
	var dZ, aW, d0, d1, fV, uO, kS, uP, uQ, aX, uR, fW, fX, uS, uT, d2 int32
	var bW, fY, as, uU, kT, uV, uW, af, uX, kU, fZ, uY, uZ, u0, u1, d3 int32
	var d4, d5, f0, u2, kV, kW, u3, u4, kX, kY, kZ, k0, k1, k2, aY, k3 int32
	var u5, k4, k5, P, at, I, au, f1, f2, f3, av, ag, aw, u6, u7, u8 int32
	var d6, d7, d8, u9, k6, va, vb, bX, vc, k7, k8, vd, ve, d9, ea, f4 int32
	var vf, k9, vg, vh, bY, vi, la, vj, vk, eb, ec, ed, vl, lb, vm, vn int32
	var bZ, vo, lc, ld, vp, vq, ee, ef, f5, vr, le, lf, vs, vt, lg, f6 int32
	var f7, b0, eg, lh, b1, li, b2, b3, f8, vu, lj, f9, lk, ga, gb, vv int32
	var vw, vx, vy, ll, eh, ei, vz, lm, ej, ek, vA, j, k, l, n, o int32
	var p, q, r, s, t, u, v, w, x, vB, vC, vD, vE, vF, vG, G int32
	var vH, vI, vJ int32
	_ = qO
	Q = 0
	ln = m.G1
	if ln == 2 {
		goto E
	}
	ax = l0
	ay = l1
	ah = l2
	b4 = l3
	aZ = l4
	gc = Q
	az = Q
	el = Q
	aA = Q
	gd = Q
	ge = Q
	gf = Q
	aB = Q
	aC = Q
F:
	lG = m.G1
	if lG == 2 {
		goto G
	}
	i = Q
H:
	lN = m.G1
	if lN == 0 {
		goto I
	}
	b5 = gc
	c = gd
	a0 = ge
J:
	lP = m.G1
	if lP == 0 {
		goto K
	}
	b8 = ah
	en = b4
	eo = aZ
	ep = b5
	eq = el
	b9 = a0
	ca = gf
L:
	lR = m.G1
	gn = 0
	if base.B2i32(lR == gn)|base.B2i32(i == gn) != 0 {
		goto M
	}
	a1 = ax
N:
	lU = m.G1
	if lU == 0 {
		goto O
	}
	a2 = a1
	er = b8
	cb = en
	cc = eo
	cd = ep
	ai = eq
	ce = b9
	a3 = ca
P:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(i == 1) != 0 {
		goto Q
	}
	et = ay
R:
	mx = m.G1
	if mx == 0 {
		goto S
	}
	cg = et
	ch = er
T:
	my = m.G1
	if base.B2i32(my == 0)|base.B2i32(i == 2) != 0 {
		goto U
	}
V:
	nm = m.G1
	if nm == 0 {
		goto W
	}
	d = a2
	h = cg
	eE = ch
	eF = cb
	a7 = cc
	gM = cd
	eG = ai
	eH = ce
	eI = a3
X:
	nn = m.G1
	no = m.G1
	if no != 0 {
		goto Y
	}
	cm = base.B2i32(a7 == 0)
Z:
	if cm != 0 {
		goto aa
	}
	gN = 1
ab:
	if gN != 0 {
		goto ac
	}
	eM = eE
	gV = eH
	gW = eI
ad:
	nw = m.G1
	if nw == 0 {
		goto ae
	}
	gY = a7
	gZ = az
	g0 = eG
	f = aB
af:
	g = eM
	y = eF
	e = gY
	eN = cm
	C = gZ
	A = g0
	cn = aA
	R = gV
	eO = gW
	co = aC
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nx = m.G1
	if nx == 0 {
		goto ag
	}
	cq = eN
	eQ = eO
ah:
	nF = m.G1
	if nF == 0 {
		goto ai
	}
	eV = cq
	cu = cn
	W = eQ
	J = co
aj:
	nP = m.G1
	if nP|eV == 0 {
		goto ak
	}
	eW = eV
al:
	nQ = m.G1
	if base.B2i32(nQ == 0)|base.B2i32(i == 4) != 0 {
		goto am
	}
	cw = eW
an:
	ok = m.G1
	if ok == 0 {
		goto ao
	}
	cx = cu
ap:
	ol = m.G1
	if cx != 0 {
		goto aq
	}
	hi = 1
ar:
	if hi != 0 {
		goto as
	}
	cH = cw
	hQ = cx
	F = R
	hR = W
at:
	ql = m.G1
	if ql == 0 {
		goto au
	}
	cI = cH
	fa = hQ
	fb = hR
av:
	qo = m.G1
	if base.B2i32(qo == 0)|base.B2i32(i == 12) != 0 {
		goto aw
	}
	D = fb
ax:
	q3 = m.G1
	if q3 == 0 {
		goto ay
	}
	cQ = cI
	cR = fa
	aa = J
az:
	q6 = m.G1
	if base.B2i32(q6 == 0)|base.B2i32(i == 13) != 0 {
		goto aA
	}
aB:
	q8 = m.G1
	if q8 == 0 {
		goto aC
	}
	H = cQ
	bh = cR
aD:
	q9 = m.G1
	if q9 == 0 {
		goto aE
	}
	fh = bh
aF:
	rb = m.G1
	if base.B2i32(rb == 0)|base.B2i32(i == 14) != 0 {
		goto aG
	}
aH:
	bi = fh
c:
	rd = m.G1
	if base.B2i32(rd == 0)|base.B2i32(i == 15) != 0 {
		goto aI
	}
	id = bi
aJ:
	rG = m.G1
	if rG != 0 {
		goto aK
	}
	bj = base.B2i32(A == 0)
aL:
	rH = m.G1
	if rH == 0 {
		goto aM
	}
	cT = C
aN:
	rI = m.G1
	if rI == 0 {
		goto aO
	}
	bk = cT
	cU = A
	bl = bj
	cV = aa
aP:
	rN = m.G1
	if base.B2i32(rN == 0)|base.B2i32(i == 16) != 0 {
		goto aQ
	}
	fi = cU
aR:
	rQ = m.G1
	if rQ == 0 {
		iB = bk
		bo = fi
		iC = bl
		fl = cV
		goto aS
	}
	il = bk
	bm = fi
	im = bl
	in = cV
aT:
	rR = m.G1
	if rR == 0 {
		goto aU
	}
	cW = il
	cX = im
	cY = in
aV:
	rU = m.G1
	if base.B2i32(rU == 0)|base.B2i32(i == 17) != 0 {
		goto aW
	}
	bn = cW
aX:
	rX = m.G1
	if rX == 0 {
		goto aY
	}
	cZ = bn
	c0 = cX
	fj = cY
aZ:
	r0 = m.G1
	if base.B2i32(r0 == 0)|base.B2i32(i == 18) != 0 {
		goto a0
	}
	al = cZ
a1:
	r3 = m.G1
	if r3 == 0 {
		goto a2
	}
	c1 = al
	c2 = bm
	c3 = c0
	fk = fj
a3:
	r8 = m.G1
	if base.B2i32(r8 == 0)|base.B2i32(i == 19) != 0 {
		goto a4
	}
	iA = c2
a5:
	iB = c1
	bo = iA
	iC = c3
	fl = fk
aS:
	sb = m.G1
	if sb == 0 {
		goto a6
	}
	bp = iB
	iF = bo
	fn = iC
	bq = fl
a7:
	sc = m.G1
	if sc == 0 {
		goto a8
	}
	br = bp
	c4 = iF
	bs = fn
a9:
	sg = m.G1
	if base.B2i32(sg == 0)|base.B2i32(i == 20) != 0 {
		goto ba
	}
	fo = c4
bb:
	sj = m.G1
	if sj == 0 {
		f6 = g
		f7 = y
		b0 = e
		eg = H
		lh = br
		b1 = fo
		li = bs
		b2 = F
		b3 = D
		f8 = bq
		goto bc
	}
	iH = H
	fp = br
	fq = fo
	fr = bs
	fs = F
	bt = D
	ft = bq
bd:
	sk = m.G1
	if sk == 0 {
		goto be
	}
	iJ = iH
bf:
	iK = iJ
	iL = fp
	iM = fq
	iN = fr
	iO = fs
	iP = bt
	iQ = ft
bg:
	iR = iK
	ab = iL
	ac = iM
	iS = iN
	z = iO
	B = iP
	aF = iQ
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sl = m.G1
	if sl == 0 {
		goto bi
	}
	bu = iR
	c5 = iS
bj:
	sm = m.G1
	if sm == 0 {
		goto bk
	}
	bv = c5
bl:
	sn = m.G1
	if base.B2i32(sn == 0)|base.B2i32(i == 21) != 0 {
		goto bm
	}
	iU = bu
bn:
	sq = m.G1
	if sq == 0 {
		goto bo
	}
	c6 = iU
bp:
	st = m.G1
	if st == 0 {
		goto bq
	}
	c7 = c6
br:
	sx = m.G1
	if base.B2i32(sx == 0)|base.B2i32(i == 22) != 0 {
		goto bs
	}
	aG = c7
bt:
	sA = m.G1
	if sA == 0 {
		goto bu
	}
	c8 = aG
bv:
	sB = m.G1
	if sB != 0 {
		goto bw
	}
	c9 = c + 256
bx:
	sC = m.G1
	if base.B2i32(sC == 0)|base.B2i32(i == 23) != 0 {
		goto by
	}
	i1 = c8
bz:
	i2 = i1
	i3 = c9
	ad = aF
bA:
	sF = m.G1
	if sF == 0 {
		goto bB
	}
	db = i2
	dc = ab
	dd = i3
bC:
	sG = m.G1
	if sG == 0 {
		goto bD
	}
	bw = db
	bx = dc
	de = ac
	df = dd
bE:
	sL = m.G1
	if base.B2i32(sL == 0)|base.B2i32(i == 24) != 0 {
		goto bF
	}
	fv = de
bG:
	sO = m.G1
	if sO == 0 {
		jq = bw
		jr = bx
		aH = fv
		fy = df
		goto bH
	}
	ja = bw
	jb = bx
	by = fv
	jc = df
bI:
	sP = m.G1
	if sP == 0 {
		goto bJ
	}
	dg = ja
	dh = jb
	di = jc
bK:
	sS = m.G1
	if base.B2i32(sS == 0)|base.B2i32(i == 25) != 0 {
		goto bL
	}
	bz = dh
bM:
	sV = m.G1
	if sV == 0 {
		goto bN
	}
	dj = dg
	dk = bz
	fw = di
bO:
	sY = m.G1
	if base.B2i32(sY == 0)|base.B2i32(i == 26) != 0 {
		goto bP
	}
	am = dk
bQ:
	s1 = m.G1
	if s1 == 0 {
		goto bR
	}
	dl = dj
	dm = am
	dn = by
	fx = fw
bS:
	s6 = m.G1
	if base.B2i32(s6 == 0)|base.B2i32(i == 27) != 0 {
		goto bT
	}
	jp = dn
bU:
	jq = dl
	jr = dm
	aH = jp
	fy = fx
bH:
	s9 = m.G1
	if s9 == 0 {
		goto bV
	}
	jv = jq
	bA = jr
	aI = aH
	bB = fy
	aJ = ad
bW:
	ta = m.G1
	if ta != 0 {
		goto bX
	}
	do = base.B2i32(aI == 0)
bY:
	tb = m.G1
	if tb == 0 {
		goto bZ
	}
	dp = do
b0:
	tc = m.G1
	if tc == 0 {
		goto b1
	}
	bC = dp
	bD = bA
	dq = aI
	dr = bB
b2:
	th = m.G1
	if base.B2i32(th == 0)|base.B2i32(i == 28) != 0 {
		goto b3
	}
	fz = dq
b4:
	tk = m.G1
	if tk == 0 {
		jS = bC
		jT = bD
		bG = fz
		jU = dr
		goto b5
	}
	jC = bC
	jD = bD
	bE = fz
	jE = dr
b6:
	tl = m.G1
	if tl == 0 {
		goto b7
	}
	ds = jC
	dt = jD
	du = jE
b8:
	to = m.G1
	if base.B2i32(to == 0)|base.B2i32(i == 29) != 0 {
		goto b9
	}
	bF = dt
ca:
	tr = m.G1
	if tr == 0 {
		goto cb
	}
	dv = ds
	dw = bF
	fA = du
cc:
	tu = m.G1
	if base.B2i32(tu == 0)|base.B2i32(i == 30) != 0 {
		goto cd
	}
	an = dw
ce:
	tx = m.G1
	if tx == 0 {
		goto cf
	}
	dx = dv
	dy = an
	dz = bE
	fB = fA
cg:
	tC = m.G1
	if base.B2i32(tC == 0)|base.B2i32(i == 31) != 0 {
		goto ch
	}
	jR = dz
ci:
	jS = dx
	jT = dy
	bG = jR
	jU = fB
b5:
	tF = m.G1
	if tF == 0 {
		goto cj
	}
	jY = jS
	jZ = jT
ck:
	j0 = jY
	dA = jZ
	j1 = bG
	j2 = jU
cl:
	tG = m.G1
	if tG == 0 {
		goto cm
	}
	dB = j0
	X = j1
	dC = j2
	bH = aJ
cn:
	tI = m.G1
	if tI == 0 {
		goto co
	}
	bI = dB
	bJ = dA
	aK = dC
	ao = bH
cp:
	tN = m.G1
	if tN == 0 {
		goto cq
	}
	dE = bJ
cr:
	tP = m.G1
	if base.B2i32(tP == 0)|base.B2i32(i == 32) != 0 {
		goto cs
	}
	fF = bI
ct:
	tS = m.G1
	if tS == 0 {
		aQ = fF
		aR = dE
		aS = X
		aT = aK
		aU = ao
		goto b
	}
	bK = fF
	fG = dE
n:
	tT = m.G1
	if tT == 0 {
		goto cu
	}
	dG = bK
	dH = fG
	dI = X
	dJ = aK
cv:
	tX = m.G1
	if base.B2i32(tX == 0)|base.B2i32(i == 33) != 0 {
		goto cw
	}
	aL = dI
cx:
	t0 = m.G1
	if t0 == 0 {
		goto cy
	}
	aM = dG
	aN = dH
	O = aL
	fH = dJ
	bL = ao
o:
	t1 = m.G1
	if t1 != 0 {
		goto cz
	}
	bM = base.B2i32(y == 0)
cA:
	t2 = m.G1
	if t2 == 0 {
		goto cB
	}
	dK = aN
cC:
	t4 = m.G1
	if base.B2i32(t4 == 0)|base.B2i32(i == 34) != 0 {
		goto cD
	}
	fI = aM
cE:
	t7 = m.G1
	if t7 == 0 {
		aQ = fI
		aR = dK
		aS = O
		aT = bM
		aU = bL
		goto b
	}
	bN = fI
	fJ = dK
p:
	t8 = m.G1
	if t8 == 0 {
		goto cF
	}
	dL = fJ
	dM = bM
	dN = bL
cG:
	ub = m.G1
	if base.B2i32(ub == 0)|base.B2i32(i == 35) != 0 {
		goto cH
	}
	bO = dL
cI:
	ue = m.G1
	if ue == 0 {
		goto cJ
	}
	dO = bN
	bP = bO
	aO = dM
	aP = dN
cK:
	uh = m.G1
	if uh == 0 {
		goto cL
	}
	bQ = dO
cM:
	ui = m.G1
	if base.B2i32(ui == 0)|base.B2i32(i == 36) != 0 {
		goto cN
	}
	fK = bP
cO:
	ul = m.G1
	if ul == 0 {
		kn = bQ
		bR = fK
		goto cP
	}
	fL = bQ
	dP = fK
cQ:
	um = m.G1
	if base.B2i32(um == 0)|base.B2i32(i == 37) != 0 {
		goto cR
	}
	km = dP
cS:
	kn = fL
	bR = km
cP:
	up = m.G1
	if up == 0 {
		goto cT
	}
	fM = kn
	dQ = bR
	dR = aO
cU:
	uq = m.G1
	if base.B2i32(uq == 0)|base.B2i32(i == 38) != 0 {
		goto cV
	}
	kr = fM
cW:
	ut = m.G1
	if ut == 0 {
		goto cX
	}
	dS = kr
	dT = O
cY:
	uw = m.G1
	if base.B2i32(uw == 0)|base.B2i32(i == 39) != 0 {
		goto cZ
	}
	bS = dT
c0:
	uz = m.G1
	if uz == 0 {
		goto c1
	}
	kx = dS
	ky = dR
c2:
	aQ = kx
	aR = dQ
	aS = bS
	aT = ky
	aU = aP
b:
	uA = m.G1
	if uA != 0 {
		goto c3
	}
	kz = 0
c4:
	kA = aQ
	fN = aR
	fO = aT
	fP = aU
	fQ = kz
c5:
	uB = m.G1
	if uB == 0 {
		goto c6
	}
	kD = kA
	kE = z
	kF = B
c7:
	bT = kD
	ap = fN
	T = fQ
	aq = fO
	aV = kE
	dU = kF
	ar = fP
c8:
	uD = m.G1
	if uD == 0 {
		goto c9
	}
	dV = y
da:
	uE = m.G1
	if uE == 0 {
		goto db
	}
	bU = g
	bV = dV
	dW = e
	dX = aV
	dY = dU
dc:
	uI = m.G1
	if base.B2i32(uI == 0)|base.B2i32(i == 40) != 0 {
		goto dd
	}
	fU = dX
de:
	uL = m.G1
	if uL == 0 {
		kY = bU
		kZ = bV
		k0 = dW
		k1 = bT
		k2 = ap
		aY = fU
		k3 = dY
		goto df
	}
	ae = bU
	kM = bV
	kN = dW
	kO = fU
	kP = dY
dg:
	uM = m.G1
	if uM == 0 {
		goto dh
	}
	dZ = kM
	aW = kN
	d0 = bT
	d1 = kO
	fV = kP
di:
	uO = m.G1
	if base.B2i32(uO == 0)|base.B2i32(i == 41) != 0 {
		goto dj
	}
	aX = d1
dk:
	uR = m.G1
	if uR == 0 {
		goto dl
	}
	d2 = dZ
	bW = d0
	fY = ap
	as = fV
dm:
	uU = m.G1
	if base.B2i32(uU == 0)|base.B2i32(i == 42) != 0 {
		goto dn
	}
	af = aX
do:
	uX = m.G1
	if uX == 0 {
		goto dp
	}
	d3 = ae
	d4 = d2
	d5 = aW
	f0 = fY
dq:
	u2 = m.G1
	if base.B2i32(u2 == 0)|base.B2i32(i == 43) != 0 {
		goto dr
	}
	kX = af
ds:
	kY = d3
	kZ = d4
	k0 = d5
	k1 = bW
	k2 = f0
	aY = kX
	k3 = as
df:
	u5 = m.G1
	if u5 == 0 {
		goto dt
	}
	P = kY
	at = kZ
	I = k0
	au = k1
	f1 = k2
	f2 = T
	f3 = aq
	av = aY
	ag = k3
	aw = ar
q:
	u6 = m.G1
	if u6 == 0 {
		goto du
	}
	d6 = f1
	d7 = f2
	d8 = f3
dv:
	u9 = m.G1
	if base.B2i32(u9 == 0)|base.B2i32(i == 44) != 0 {
		goto dw
	}
	bX = d7
dx:
	vc = m.G1
	if vc == 0 {
		goto dy
	}
	d9 = d6
	ea = bX
	f4 = d8
dz:
	vf = m.G1
	if base.B2i32(vf == 0)|base.B2i32(i == 45) != 0 {
		goto dA
	}
	bY = ea
dB:
	vi = m.G1
	if vi == 0 {
		goto dC
	}
	eb = d9
	ec = bY
	ed = f4
dD:
	vl = m.G1
	if base.B2i32(vl == 0)|base.B2i32(i == 46) != 0 {
		goto dE
	}
	bZ = ec
dF:
	vo = m.G1
	if vo == 0 {
		goto dG
	}
	ee = eb
	ef = bZ
	f5 = ed
dH:
	vr = m.G1
	if base.B2i32(vr == 0)|base.B2i32(i == 47) != 0 {
		goto dI
	}
	lg = ef
dJ:
	f6 = P
	f7 = at
	b0 = I
	eg = au
	lh = ee
	b1 = lg
	li = f5
	b2 = av
	b3 = ag
	f8 = aw
bc:
	vu = m.G1
	if vu == 0 {
		goto dK
	}
	lk = lh
	ga = b1
	gb = li
dL:
	vv = m.G1
	if vv == 0 {
		goto dM
	}
dN:
	vw = m.G1
	if base.B2i32(vw == 0)|base.B2i32(i == 48) != 0 {
		goto dO
	}
d:
	vy = m.G1
	if vy == 0 {
		goto dP
	}
dQ:
	eh = c
	ei = b2
e:
	vz = m.G1
	if vz != 0 {
		goto dR
	}
	lm = 1
dS:
	ej = eh
	ek = lm
f:
	vA = m.G1
	if vA == 0 {
		goto dT
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq - 56
	lr = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(lr)))
	ls = *(*int32)(unsafe.Add(a, uint32(E)))
	lt = *(*int32)(unsafe.Add(a, uint32(E)+8))
	lu = *(*int32)(unsafe.Add(a, uint32(E)+12))
	lv = *(*int32)(unsafe.Add(a, uint32(E)+16))
	lw = *(*int32)(unsafe.Add(a, uint32(E)+20))
	lx = *(*int32)(unsafe.Add(a, uint32(E)+24))
	ly = *(*int32)(unsafe.Add(a, uint32(E)+28))
	lz = *(*int32)(unsafe.Add(a, uint32(E)+32))
	lA = *(*int32)(unsafe.Add(a, uint32(E)+36))
	lB = *(*int32)(unsafe.Add(a, uint32(E)+40))
	lC = *(*int32)(unsafe.Add(a, uint32(E)+44))
	lD = *(*int32)(unsafe.Add(a, uint32(E)+48))
	lE = *(*int32)(unsafe.Add(a, uint32(E)+52))
	lF = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ax = ls
	ay = lF
	ah = lt
	b4 = lu
	aZ = lv
	gc = lw
	az = lx
	el = lz
	aA = ly
	gd = lA
	ge = lB
	gf = lC
	aB = lD
	aC = lE
	goto F
a:
	vB = m.G2
	vC = *(*int32)(unsafe.Add(a, uint32(vB)))
	*(*int32)(unsafe.Add(a, uint32(vC))) = x
	vD = m.G2
	vE = m.G2
	vF = *(*int32)(unsafe.Add(a, uint32(vE)))
	*(*int32)(unsafe.Add(a, uint32(vD))) = vF + 4
	vG = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(vG)))
	*(*int32)(unsafe.Add(a, uint32(G))) = j
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(G)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(G)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(G)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(G)+52)) = w
	vH = m.G2
	vI = m.G2
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)))
	*(*int32)(unsafe.Add(a, uint32(vH))) = vJ + 56
	m.StepsLeft = b
	return 0
G:
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ - 4
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	i = lM
	goto H
I:
	lO = m.G0
	gg = lO - 272
	m.G0 = gg
	gh = *(*int32)(unsafe.Add(a, uint32(ah+24)))
	b5 = base.B2i32(gh == 0)
	c = gg
	a0 = gh
	goto J
K:
	if b5 != 0 {
		gi = b5
		gj = el
		goto dU
	}
	em = *(*int32)(unsafe.Add(a, uint32(a0)))
	b6 = int32(uint32(em)>>8) & 127
	b7 = b6 - 43
	switch b7 {
	case 0:
		d = ax
		h = ay
		eE = ah
		eF = b4
		a7 = aZ
		gM = b7
		eG = b6
		eH = a0
		eI = em
		goto X
	case 1:
		gi = b7
		gj = b6
	default:
		a2 = ax
		er = ah
		cb = b4
		cc = aZ
		cd = b7
		ai = b6
		ce = a0
		a3 = em
		goto P
	}
dU:
	gk = 0
	if aZ != 0 {
		ej = c
		ek = gk
		goto f
	}
	gl = ah + 20
	lQ = *(*int32)(unsafe.Add(a, uint32(gl)))
	gm = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	b8 = gm >> 15
	en = gl
	eo = gm
	ep = gi
	eq = gj
	b9 = gk
	ca = lQ
	goto L
M:
	gp = 1
	m.StepsLeft = b - 1
	lS = Fn5386(m, ax, b8, ca, 26, gp, c)
	a = m.M
	b = m.StepsLeft
	lT = m.G1
	if lT == gp {
		j = ax
		k = ay
		l = b8
		n = en
		o = eo
		p = ep
		q = az
		r = eq
		s = aA
		t = b9
		u = ca
		v = aB
		w = aC
		x = 0
		goto a
	}
	a1 = lS
	goto N
O:
	gq = ay + 12
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(a1+8))) = gr
	*(*int32)(unsafe.Add(a, uint32(gq))) = a1
	*(*int32)(unsafe.Add(a, uint32(gr+4))) = a1
	ej = c
	ek = b9
	goto f
Q:
	es = 0
	lW = m.G1
	if lW == 2 {
		goto dV
	}
	gt = es
	gu = es
dW:
	l8 = m.G1
	if l8 == 2 {
		goto dX
	}
	gv = es
dY:
	mf = m.G1
	if mf == 0 {
		goto dZ
	}
	cf = gt
	a4 = gu
d0:
	mi = m.G1
	if mi == 0 {
		goto d1
	}
d2:
	mj = m.G1
	gy = 0
	if base.B2i32(mj == gy)|base.B2i32(gv == gy) != 0 {
		goto d3
	}
d4:
	ml = m.G1
	if ml == 0 {
		goto d5
	}
d6:
	mm = m.G1
	if mm == 0 {
		goto d7
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gB = 1
	mw = m.G1
	if mw == gB {
		j = a2
		k = ay
		l = er
		n = cb
		o = cc
		p = cd
		q = az
		r = ai
		s = aA
		t = ce
		u = a3
		v = aB
		w = aC
		x = gB
		goto a
	}
	et = gA
	goto R
dV:
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ - 8
	l5 = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(l5)))
	l6 = *(*int32)(unsafe.Add(a, uint32(gs)))
	l7 = *(*int32)(unsafe.Add(a, uint32(gs)+4))
	gt = l7
	gu = l6
	goto dW
d8:
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = 0
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr + 4
	ms = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = a4
	*(*int32)(unsafe.Add(a, uint32(gz)+4)) = cf
	mt = m.G2
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = mv + 8
	gA = 0
	goto r
dX:
	l9 = m.G2
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(l9))) = mb - 4
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	gv = me
	goto dY
dZ:
	mg = m.G0
	gw = mg - 16
	m.G0 = gw
	if uint32(ai) <= 111 {
		goto d9
	}
	gx = 0
ea:
	cf = gx
	a4 = gw
	goto d0
d9:
	mh = *(*int32)(unsafe.Add(a, uint32(ai<<2)+uint32(_consts[27])))
	gx = mh
	goto ea
d1:
	if cf != 0 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = ai
	goto d2
d3:
	m.StepsLeft = b - 1
	Fn3982(m, 16906327, a4)
	a = m.M
	b = m.StepsLeft
	mk = m.G1
	if mk == 1 {
		goto d8
	}
	goto d4
d5:
	base.Wasm_trap_unreachable()
	for {
	}
d7:
	m.G0 = a4 + 16
	gA = cf
	goto r
S:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = et
	cg = a3 >> 15
	ch = c + 16
	goto T
U:
	aD = 0
	mz = m.G1
	if mz == 2 {
		goto eb
	}
	a5 = a2
	ci = cg
	eu = 16812270
	a6 = ch
	gC = aD
	gD = aD
	gE = aD
	gF = aD
	gG = aD
ec:
	mN = m.G1
	if mN == 2 {
		goto ed
	}
	cj = aD
ee:
	mU = m.G1
	if mU == 0 {
		goto ef
	}
	ex = gC
	ey = gD
	ck = gE
	ez = gF
	eA = gG
eg:
	mY = m.G1
	gJ = 0
	if base.B2i32(mY == gJ)|base.B2i32(cj == gJ) != 0 {
		goto eh
	}
	Y = a6
ei:
	m1 = m.G1
	if m1 == 0 {
		goto ej
	}
	cl = ci
ek:
	m3 = m.G1
	if m3 == 0 {
		goto el
	}
em:
	m4 = m.G1
	if base.B2i32(m4 == 0)|base.B2i32(cj == 1) != 0 {
		goto en
	}
g:
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(cj == 2) != 0 {
		goto eo
	}
ep:
	m8 = m.G1
	if m8 == 0 {
		goto h
	}
eq:
	m9 = m.G1
	if m9 == 0 {
		goto er
	}
h:
	nb = m.G1
	if nb == 0 {
		goto es
	}
s:
	nl = m.G1
	if nl == 1 {
		j = a2
		k = cg
		l = ch
		n = cb
		o = cc
		p = cd
		q = az
		r = ai
		s = aA
		t = ce
		u = a3
		v = aB
		w = aC
		x = 2
		goto a
	}
	goto V
eb:
	mA = m.G2
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = mC - 36
	mD = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(mD)))
	mE = *(*int32)(unsafe.Add(a, uint32(U)))
	mF = *(*int32)(unsafe.Add(a, uint32(U)+8))
	mG = *(*int32)(unsafe.Add(a, uint32(U)+12))
	mH = *(*int32)(unsafe.Add(a, uint32(U)+16))
	mI = *(*int32)(unsafe.Add(a, uint32(U)+20))
	mJ = *(*int32)(unsafe.Add(a, uint32(U)+24))
	mK = *(*int32)(unsafe.Add(a, uint32(U)+28))
	mL = *(*int32)(unsafe.Add(a, uint32(U)+32))
	mM = *(*int32)(unsafe.Add(a, uint32(U)+4))
	a5 = mE
	ci = mM
	eu = mF
	a6 = mG
	gC = mH
	gD = mI
	gE = mJ
	gF = mK
	gG = mL
	goto ec
i:
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = eD
	ne = m.G2
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = ng + 4
	nh = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(V))) = a5
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = eB
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = eu
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = eC
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = ex
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = ey
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = ck
	*(*int32)(unsafe.Add(a, uint32(V)+28)) = ez
	*(*int32)(unsafe.Add(a, uint32(V)+32)) = eA
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk + 36
	goto s
ed:
	mO = m.G2
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mQ - 4
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	cj = mT
	goto ee
ef:
	mV = m.G0
	ev = mV - 16
	m.G0 = ev
	gH = a5 + 8
	mW = *(*int32)(unsafe.Add(a, uint32(gH)))
	ew = *(*int32)(unsafe.Add(a, uint32(mW)))
	m.StepsLeft = b - 1
	mX = Fn5636(m, a5)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ev)+12)) = a6
	if ew != 6 {
		goto et
	}
	gI = 0
eu:
	ex = ew
	ey = ev
	ck = gH
	ez = gI
	eA = mX
	goto eg
et:
	gI = ew
	goto eu
eh:
	gK = 0
	m.StepsLeft = b - 1
	mZ = Fn3961(m, ez, eA, ci, -1, gK, eu, a6)
	a = m.M
	b = m.StepsLeft
	m0 = m.G1
	if m0 == 1 {
		eB = ci
		eC = a6
		eD = gK
		goto i
	}
	Y = mZ
	goto ei
ej:
	switch ex {
	case 0:
		goto eq
	default:
		goto h
	case 2:
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = Y
	cl = base.B2i32(Y == 0)
	goto ek
el:
	if cl != 0 {
		goto g
	}
	if Y&3 != 0 {
		goto g
	}
	goto em
en:
	m.StepsLeft = b - 1
	Fn4436(m, a5, Y)
	a = m.M
	b = m.StepsLeft
	gL = 1
	m5 = m.G1
	if m5 == gL {
		eB = cl
		eC = Y
		eD = gL
		goto i
	}
	goto g
eo:
	m.StepsLeft = b - 1
	Fn4130(m, Y)
	a = m.M
	b = m.StepsLeft
	m7 = m.G1
	if m7 == 1 {
		eB = cl
		eC = Y
		eD = 2
		goto i
	}
	goto ep
er:
	na = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(na))) = 6
	goto h
es:
	m.G0 = ey + 16
	goto s
W:
	ej = c
	ek = -1
	goto f
Y:
	cm = gM
	goto Z
aa:
	gN = nn
	goto ab
ac:
	gO = eE
	a8 = eH
	gP = eI
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	np = m.G1
	if np == 0 {
		goto ew
	}
	a9 = gO
	ba = gP
ex:
	nq = m.G1
	if a9 != 0 {
		goto ey
	}
	gR = 1
ez:
	if gR != 0 {
		goto eA
	}
	gT = a9
eB:
	nu = m.G1
	if nu == 0 {
		goto eC
	}
	gU = gT
	eL = a8
eD:
	nv = m.G1
	if nv == 0 {
		eh = c
		ei = eL
		goto e
	}
	eM = gU
	gV = eL
	gW = ba
	goto ad
ew:
	gQ = *(*int32)(unsafe.Add(a, uint32(a8+24)))
	a9 = base.B2i32(gQ == 0)
	ba = gQ
	goto ex
ey:
	gR = nq
	goto ez
eA:
	nr = m.G1
	if base.B2i32(nr == 0)|base.B2i32(i == 3) != 0 {
		goto eE
	}
	gS = a9
eF:
	gT = gS
	goto eB
eE:
	m.StepsLeft = b - 1
	ns = Fn5390(m, d, h, ba, a7)
	a = m.M
	b = m.StepsLeft
	nt = m.G1
	if nt == 1 {
		j = d
		k = h
		l = a9
		n = eF
		o = a7
		p = cm
		q = az
		r = eG
		s = aA
		t = a8
		u = ba
		v = aB
		w = aC
		x = 3
		goto a
	}
	gS = ns
	goto eF
eC:
	eJ = a8 + 32
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if eK != 0 {
		gO = eJ
		a8 = eK
		gP = ba
		goto ev
	}
	gU = eJ
	eL = eK
	goto eD
ae:
	gX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = gX
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = c + 256
	gY = h + 12
	gZ = 1
	g0 = gX
	f = eM + 20
	goto af
ag:
	eP = 0
	g1 = *(*int32)(unsafe.Add(a, uint32(R+24)))
	if g1 == eP {
		cp = eP
		goto j
	}
	ny = *(*int32)(unsafe.Add(a, uint32(g1)))
	switch int32(uint32(ny)>>8)&127 - 59 {
	case 0, 1, 2, 3, 4, 9, 36, 37, 38, 42, 50, 52:
		goto eG
	default:
		cp = eP
	}
j:
	g2 = cp
eH:
	cq = base.B2i32(g2 == 0)
	eQ = 1
	goto ah
eG:
	nz = *(*int32)(unsafe.Add(a, uint32(R+32)))
	nA = *(*int32)(unsafe.Add(a, uint32(nz+24)))
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	switch int32(uint32(nB)>>8)&127 - 59 {
	case 0, 1, 2, 3, 9, 36, 37, 38, 42, 50, 52:
		cp = 1
		goto j
	case 4:
		goto eI
	default:
	}
	cp = 0
	goto j
eI:
	nC = *(*int32)(unsafe.Add(a, uint32(d+8)))
	nD = *(*int32)(unsafe.Add(a, uint32(nC+100)))
	nE = int32(*(*uint16)(unsafe.Add(a, uint32(nD))))
	g2 = base.B2i32(nE&192 == 64)
	goto eH
ai:
	if cq != 0 {
		iK = cq
		iL = C
		iM = A
		iN = cn
		iO = R
		iP = eQ
		iQ = co
		goto bg
	}
	g3 = 32
	nG = *(*int32)(unsafe.Add(a, uint32(R+g3)))
	g4 = *(*int32)(unsafe.Add(a, uint32(nG+g3)))
	if g4 == 0 {
		goto eJ
	}
	cr = g4
	eR = 1
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = 0
	g5 = *(*int32)(unsafe.Add(a, uint32(cr+24)))
	if g5 == eS {
		cs = eS
		goto k
	}
	nH = *(*int32)(unsafe.Add(a, uint32(g5)))
	switch int32(uint32(nH)>>8)&127 - 59 {
	case 0, 1, 2, 3, 4, 9, 36, 37, 38, 42, 50, 52:
		goto eL
	default:
		cs = eS
	}
k:
	eT = cs
eM:
	g6 = base.B2i32(eT == 0)
	if eT == 0 {
		eU = eR
		ct = g6
		goto t
	}
	g7 = eR + 1
	g8 = 32
	nO = *(*int32)(unsafe.Add(a, uint32(cr+g8)))
	g9 = *(*int32)(unsafe.Add(a, uint32(nO+g8)))
	if g9 != 0 {
		cr = g9
		eR = g7
		goto eK
	}
	eU = g7
	ct = g6
t:
	ha = 0
	hb = base.B2i32(A != ha)
	eV = base.B2i32(ct|(hb|base.B2i32(C == ha)) != 1)
	cu = hb
	W = eU
	J = ct
	goto aj
eJ:
	eU = 1
	ct = 0
	goto t
eL:
	nI = *(*int32)(unsafe.Add(a, uint32(cr+32)))
	nJ = *(*int32)(unsafe.Add(a, uint32(nI+24)))
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	switch int32(uint32(nK)>>8)&127 - 59 {
	case 0, 1, 2, 3, 9, 36, 37, 38, 42, 50, 52:
		cs = 1
		goto k
	case 4:
		goto eN
	default:
	}
	cs = 0
	goto k
eN:
	nL = *(*int32)(unsafe.Add(a, uint32(d+8)))
	nM = *(*int32)(unsafe.Add(a, uint32(nL+100)))
	nN = int32(*(*uint16)(unsafe.Add(a, uint32(nM))))
	eT = base.B2i32(nN&192 == 64)
	goto eM
ak:
	hc = base.B2i32(W < 2048)
	if W < 2048 {
		iH = hc
		fp = C
		fq = A
		fr = cu
		fs = R
		bt = W
		ft = J
		goto bd
	}
	eW = hc
	goto al
am:
	nR = m.G1
	if nR == 2 {
		goto eO
	}
	cv = W
eP:
	nY = m.G1
	nZ = m.G1
	if nZ == 2 {
		goto eQ
	}
	hd = 0
eR:
	if base.B2i32(nY == 0)|base.B2i32(hd == 0) != 0 {
		goto eS
	}
	hf = cv
eT:
	n8 = m.G1
	if n8 == 0 {
		goto eU
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	oj = m.G1
	if oj == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = eW
		q = C
		r = A
		s = cu
		t = R
		u = W
		v = f
		w = J
		x = 4
		goto a
	}
	cw = hh
	goto an
eO:
	nS = m.G2
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = nU - 4
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	cv = nX
	goto eP
eV:
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = he
	ob = m.G2
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	hg = 4
	*(*int32)(unsafe.Add(a, uint32(ob))) = od + hg
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(of))) = cv
	og = m.G2
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(og))) = oi + hg
	hh = 0
	goto u
eQ:
	n0 = m.G2
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(n0))) = n2 - 4
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	hd = n5
	goto eR
eS:
	he = 0
	m.StepsLeft = b - 1
	n6 = Fn3032(m, he, cv)
	a = m.M
	b = m.StepsLeft
	n7 = m.G1
	if n7 == 1 {
		goto eV
	}
	hf = n6
	goto eT
eU:
	hh = hf
	goto u
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = cw
	cx = base.B2i32(W == 0)
	goto ap
aq:
	hi = ol
	goto ar
as:
	hj = cw
	eX = cx
	aj = R
	S = W
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	om = m.G1
	if om == 0 {
		goto eX
	}
	cy = hj
eY:
	oo = m.G1
	if base.B2i32(oo == 0)|base.B2i32(i == 5) != 0 {
		goto eZ
	}
	K = cy
e0:
	or = m.G1
	if or == 0 {
		goto e1
	}
	cz = eX
e2:
	os = m.G1
	if os == 0 {
		goto e3
	}
	bb = cz
e4:
	ou = m.G1
	if bb != 0 {
		goto e5
	}
	hl = 1
e6:
	if hl != 0 {
		goto e7
	}
e8:
	ox = m.G1
	if base.B2i32(ox == 0)|base.B2i32(i == 7) != 0 {
		goto e9
	}
	hp = K
fa:
	eY = hp
	cB = bb
v:
	o0 = m.G1
	if o0 == 0 {
		goto fb
	}
	ak = eY
	cC = aj
fc:
	o3 = m.G1
	if base.B2i32(o3 == 0)|base.B2i32(i == 8) != 0 {
		goto fd
	}
	L = cC
fe:
	o6 = m.G1
	if o6 == 0 {
		goto ff
	}
	cD = cB
fg:
	o7 = m.G1
	if o7 == 0 {
		goto fh
	}
	bc = cD
fi:
	o9 = m.G1
	if bc != 0 {
		goto fj
	}
	hs = 1
fk:
	if hs != 0 {
		goto fl
	}
fm:
	pc = m.G1
	if base.B2i32(pc == 0)|base.B2i32(i == 10) != 0 {
		goto fn
	}
	hw = L
fo:
	eZ = bc
	e0 = hw
w:
	pF = m.G1
	if pF == 0 {
		goto fp
	}
	bd = eZ
	cF = e0
fq:
	pH = m.G1
	if base.B2i32(pH == 0)|base.B2i32(i == 11) != 0 {
		goto fr
	}
	hK = cF
fs:
	qh = m.G1
	if qh == 0 {
		goto ft
	}
	hM = ak
	hN = hK
	hO = S
fu:
	qj = m.G1
	if qj != 0 {
		goto fv
	}
	qk = *(*int32)(unsafe.Add(a, uint32(c)+252))
	hP = qk
fw:
	cH = hP
	hQ = bd
	F = hN
	hR = hO
	goto at
eX:
	on = *(*int32)(unsafe.Add(a, uint32(aj+24)))
	cy = on
	goto eY
eZ:
	m.StepsLeft = b - 1
	op = Fn5487(m, cy, d)
	a = m.M
	b = m.StepsLeft
	oq = m.G1
	if oq == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = cy
		q = C
		r = A
		s = eX
		t = aj
		u = S
		v = f
		w = J
		x = 5
		goto a
	}
	K = op
	goto e0
e1:
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = K
	cz = base.B2i32(K == 0)
	goto e2
e3:
	if cz != 0 {
		eY = K
		cB = cz
		goto v
	}
	hk = K & 3
	if hk != 0 {
		eY = K
		cB = hk
		goto v
	}
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	bb = ot & 8
	goto e4
e5:
	hl = ou
	goto e6
e7:
	ov = m.G1
	if base.B2i32(ov == 0)|base.B2i32(i == 6) != 0 {
		goto fx
	}
fy:
	goto e8
fx:
	m.StepsLeft = b - 1
	Fn8400(m, K)
	a = m.M
	b = m.StepsLeft
	ow = m.G1
	if ow == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = K
		q = C
		r = A
		s = bb
		t = aj
		u = S
		v = f
		w = J
		x = 6
		goto a
	}
	goto fy
e9:
	oy = m.G1
	if oy == 2 {
		goto fz
	}
	cA = K
fA:
	oF = m.G1
	oG = m.G1
	if oG == 2 {
		goto fB
	}
	hm = 0
fC:
	if base.B2i32(oF == 0)|base.B2i32(hm == 0) != 0 {
		goto fD
	}
fE:
	oO = m.G1
	if oO == 0 {
		goto fF
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	oZ = m.G1
	if oZ == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = K
		q = C
		r = A
		s = bb
		t = aj
		u = S
		v = f
		w = J
		x = 7
		goto a
	}
	hp = ho
	goto fa
fz:
	oz = m.G2
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(oz))) = oB - 4
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	cA = oE
	goto fA
fG:
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = 0
	oR = m.G2
	oS = m.G2
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	hn = 4
	*(*int32)(unsafe.Add(a, uint32(oR))) = oT + hn
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = cA
	oW = m.G2
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = oY + hn
	ho = 0
	goto x
fB:
	oH = m.G2
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = oJ - 4
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	hm = oM
	goto fC
fD:
	m.StepsLeft = b - 1
	Fn6599(m, cA)
	a = m.M
	b = m.StepsLeft
	oN = m.G1
	if oN == 1 {
		goto fG
	}
	goto fE
fF:
	ho = cA
	goto x
fb:
	hq = aj + 32
	o1 = *(*int32)(unsafe.Add(a, uint32(hq)))
	o2 = *(*int32)(unsafe.Add(a, uint32(o1+24)))
	ak = hq
	cC = o2
	goto fc
fd:
	m.StepsLeft = b - 1
	o4 = Fn5487(m, cC, d)
	a = m.M
	b = m.StepsLeft
	o5 = m.G1
	if o5 == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = ak
		q = C
		r = A
		s = cB
		t = cC
		u = S
		v = f
		w = J
		x = 8
		goto a
	}
	L = o4
	goto fe
ff:
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = L
	cD = base.B2i32(L == 0)
	goto fg
fh:
	if cD != 0 {
		eZ = cD
		e0 = L
		goto w
	}
	hr = L & 3
	if hr != 0 {
		eZ = hr
		e0 = L
		goto w
	}
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	bc = o8 & 8
	goto fi
fj:
	hs = o9
	goto fk
fl:
	pa = m.G1
	if base.B2i32(pa == 0)|base.B2i32(i == 9) != 0 {
		goto fH
	}
fI:
	goto fm
fH:
	m.StepsLeft = b - 1
	Fn8400(m, L)
	a = m.M
	b = m.StepsLeft
	pb = m.G1
	if pb == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = ak
		q = C
		r = A
		s = bc
		t = L
		u = S
		v = f
		w = J
		x = 9
		goto a
	}
	goto fI
fn:
	pd = m.G1
	if pd == 2 {
		goto fJ
	}
	cE = L
fK:
	pk = m.G1
	pl = m.G1
	if pl == 2 {
		goto fL
	}
	ht = 0
fM:
	if base.B2i32(pk == 0)|base.B2i32(ht == 0) != 0 {
		goto fN
	}
fO:
	pt = m.G1
	if pt == 0 {
		goto fP
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	pE = m.G1
	if pE == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = ak
		q = C
		r = A
		s = bc
		t = L
		u = S
		v = f
		w = J
		x = 10
		goto a
	}
	hw = hv
	goto fo
fJ:
	pe = m.G2
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(pe))) = pg - 4
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	cE = pj
	goto fK
fQ:
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pv))) = 0
	pw = m.G2
	px = m.G2
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	hu = 4
	*(*int32)(unsafe.Add(a, uint32(pw))) = py + hu
	pz = m.G2
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = cE
	pB = m.G2
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pB))) = pD + hu
	hv = 0
	goto y
fL:
	pm = m.G2
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(pm))) = po - 4
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	ht = pr
	goto fM
fN:
	m.StepsLeft = b - 1
	Fn6599(m, cE)
	a = m.M
	b = m.StepsLeft
	ps = m.G1
	if ps == 1 {
		goto fQ
	}
	goto fO
fP:
	hv = cE
	goto y
fp:
	pG = *(*int32)(unsafe.Add(a, uint32(c)+252))
	bd = c + 244
	cF = pG
	goto fq
fr:
	hx = 2
	e1 = 0
	pI = m.G1
	if pI == hx {
		goto fR
	}
	N = cF
	e2 = bd
	bf = hx
	hy = e1
	hz = e1
fS:
	pS = m.G1
	if pS == 2 {
		goto fT
	}
	e3 = e1
fU:
	pZ = m.G1
	if pZ == 0 {
		goto fV
	}
	e4 = hy
	cG = hz
fW:
	p1 = m.G1
	hE = 0
	if base.B2i32(p1 == hE)|base.B2i32(e3 == hE) != 0 {
		goto fX
	}
	e5 = e4
fY:
	p4 = m.G1
	if base.B2i32(p4 == 0)|base.B2i32(e3 == 1) != 0 {
		goto fZ
	}
f0:
	p6 = m.G1
	if p6 == 0 {
		goto f1
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	qg = m.G1
	if qg == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = ak
		q = C
		r = A
		s = bd
		t = cF
		u = S
		v = f
		w = J
		x = 11
		goto a
	}
	hK = e6
	goto fs
fR:
	pJ = m.G2
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pL - 20
	pM = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(pM)))
	pN = *(*int32)(unsafe.Add(a, uint32(be)))
	pO = *(*int32)(unsafe.Add(a, uint32(be)+4))
	pP = *(*int32)(unsafe.Add(a, uint32(be)+8))
	pQ = *(*int32)(unsafe.Add(a, uint32(be)+12))
	pR = *(*int32)(unsafe.Add(a, uint32(be)+16))
	N = pN
	e2 = pO
	bf = pP
	hy = pR
	hz = pQ
	goto fS
z:
	p7 = m.G2
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	*(*int32)(unsafe.Add(a, uint32(p8))) = hJ
	p9 = m.G2
	qa = m.G2
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	*(*int32)(unsafe.Add(a, uint32(p9))) = qb + 4
	qc = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(qc)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = N
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = e2
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = cG
	*(*int32)(unsafe.Add(a, uint32(bg)+16)) = hI
	qd = m.G2
	qe = m.G2
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(qd))) = qf + 20
	e6 = 0
	goto l
fT:
	pT = m.G2
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pT))) = pV - 4
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	e3 = pY
	goto fU
fV:
	hA = *(*int32)(unsafe.Add(a, uint32(N)))
	hB = 0
	hC = base.B2i32(hA&8192 == hB)
	if hC == hB {
		goto f2
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(N+12)))
	hD = p0
f3:
	e4 = hC
	cG = hD
	goto fW
f2:
	hD = int32(uint32(hA)>>15) & 127
	goto f3
fX:
	m.StepsLeft = b - 1
	p2 = Fn3047(m, N, bf)
	a = m.M
	b = m.StepsLeft
	p3 = m.G1
	if p3 == 1 {
		hI = e4
		hJ = 0
		goto z
	}
	e5 = p2
	goto fY
fZ:
	m.StepsLeft = b - 1
	Fn3036(m, N, cG, bf, e2, e5)
	a = m.M
	b = m.StepsLeft
	hF = 1
	p5 = m.G1
	if p5 == hF {
		hI = e5
		hJ = hF
		goto z
	}
	goto f0
f1:
	hG = bf + cG
	hH = *(*int32)(unsafe.Add(a, uint32(N)))
	if hH&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(N+12))) = hG
		e6 = N
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = hH&-4161537 | hG<<15
	e6 = N
	goto l
ft:
	qi = *(*int32)(unsafe.Add(a, uint32(ak)))
	e7 = qi + 32
	hL = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = S - 1
	if e8 != 0 {
		hj = e7
		eX = bd
		aj = hL
		S = e8
		goto eW
	}
	hM = e7
	hN = hL
	hO = e8
	goto fu
fv:
	hP = hM
	goto fw
au:
	hS = *(*int32)(unsafe.Add(a, uint32(cH)))
	hT = 0
	hU = base.B2i32(hS&8192 == hT)
	if hU == hT {
		goto f4
	}
	qm = *(*int32)(unsafe.Add(a, uint32(cH+12)))
	e9 = qm
f5:
	qn = base.I32_div_s(e9, int32(2))
	cI = qn
	fa = hU
	fb = e9
	goto av
f4:
	e9 = int32(uint32(hS)>>15) & 127
	goto f5
aw:
	cJ = 0
	qp = m.G1
	if qp == 2 {
		goto f6
	}
	cL = cJ
	aE = cI
	hV = cJ
	hW = cJ
f7:
	qy = m.G1
	if qy == 2 {
		goto f8
	}
	fc = cJ
f9:
	qF = m.G1
	if qF == 0 {
		goto ga
	}
	cM = hV
	cN = hW
gb:
	qH = m.G1
	hY = 0
	if base.B2i32(qH == hY)|base.B2i32(fc == hY) != 0 {
		goto gc
	}
	Z = cL
gd:
	qK = m.G1
	if qK == 0 {
		goto ge
	}
	h0 = cM
gf:
	qL = m.G1
	if qL == 0 {
		goto gg
	}
	fd = h0
	fe = cN
gh:
	qN = m.G1
	if base.B2i32(qN == 0)|base.B2i32(fc == 1) != 0 {
		goto gi
	}
gj:
	qQ = m.G1
	if qQ == 0 {
		goto gk
	}
A:
	qS = m.G1
	if qS == 0 {
		goto gl
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	q2 = m.G1
	if q2 == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = cI
		q = C
		r = A
		s = fa
		t = F
		u = fb
		v = f
		w = J
		x = 12
		goto a
	}
	D = h7
	goto ax
f6:
	qq = m.G2
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	*(*int32)(unsafe.Add(a, uint32(qq))) = qs - 16
	qt = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(qt)))
	qu = *(*int32)(unsafe.Add(a, uint32(cK)))
	qv = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	qw = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	qx = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	cL = qu
	aE = qx
	hV = qv
	hW = qw
	goto f7
C:
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(qU))) = h6
	qV = m.G2
	qW = m.G2
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	*(*int32)(unsafe.Add(a, uint32(qV))) = qX + 4
	qY = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(qY)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = h3
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(cO)+8)) = h4
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = h5
	qZ = m.G2
	q0 = m.G2
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	*(*int32)(unsafe.Add(a, uint32(qZ))) = q1 + 16
	h7 = 0
	goto B
f8:
	qz = m.G2
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(qz))) = qB - 4
	qC = m.G2
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	fc = qE
	goto f9
ga:
	qG = base.B2i32(uint32(aE) < 5)
	if uint32(aE) < 5 {
		goto gm
	}
	hX = 40
gn:
	cM = hX
	cN = qG
	goto gb
gm:
	hX = aE<<3 + 20
	goto gn
gc:
	m.StepsLeft = b - 1
	qI = Fn4432(m, cL, 8, cM)
	a = m.M
	b = m.StepsLeft
	qJ = m.G1
	if qJ == 1 {
		h3 = cL
		h4 = cM
		h5 = cN
		h6 = 0
		goto C
	}
	Z = qI
	goto gd
ge:
	hZ = Z + 12
	*(*int64)(unsafe.Add(a, uint32(hZ))) = 2
	h0 = hZ
	goto gf
gg:
	if cN != 0 {
		goto A
	}
	qM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if qM&16777216 != 0 {
		goto gp
	}
	h1 = 17962144
gq:
	fd = h1
	fe = Z + 16
	goto gh
gp:
	h1 = 17962032
	goto gq
gi:
	m.StepsLeft = b - 1
	qO = Fn7419(m, fe, fd, aE)
	a = m.M
	b = m.StepsLeft
	h2 = 1
	qP = m.G1
	if qP == h2 {
		h3 = Z
		h4 = fd
		h5 = fe
		h6 = h2
		goto C
	}
	goto gj
gk:
	qR = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = qR | 32768
	goto A
gl:
	h7 = Z
	goto B
ay:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+252))
	ff = *(*int32)(unsafe.Add(a, uint32(cP)))
	if ff&8192 != 0 {
		goto gr
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(cP+20)))
	q5 = *(*int32)(unsafe.Add(a, uint32(cP+12)))
	h8 = q4
	h9 = q5
gs:
	cQ = h9
	cR = h8
	aa = ff
	goto az
gr:
	h8 = cP + 12
	h9 = int32(uint32(ff)>>15) & 127
	goto gs
aA:
	m.StepsLeft = b - 1
	Fn4769(m, cQ, cR, D)
	a = m.M
	b = m.StepsLeft
	q7 = m.G1
	if q7 == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = cQ
		q = C
		r = A
		s = cR
		t = F
		u = D
		v = f
		w = aa
		x = 13
		goto a
	}
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = c + 252
	H = D & 3
	bh = base.B2i32(D == 0)
	goto aD
aE:
	if bh != 0 {
		bi = bh
		goto c
	}
	if H != 0 {
		bi = bh
		goto c
	}
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	fg = ra & 8
	if fg != 0 {
		bi = fg
		goto c
	}
	fh = fg
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn8400(m, D)
	a = m.M
	b = m.StepsLeft
	rc = m.G1
	if rc == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = H
		q = C
		r = A
		s = fh
		t = F
		u = D
		v = f
		w = aa
		x = 14
		goto a
	}
	goto aH
aI:
	re = m.G1
	if re == 2 {
		goto gt
	}
	cS = D
gu:
	rl = m.G1
	rm = m.G1
	if rm == 2 {
		goto gv
	}
	ia = 0
gw:
	if base.B2i32(rl == 0)|base.B2i32(ia == 0) != 0 {
		goto gx
	}
gy:
	ru = m.G1
	if ru == 0 {
		goto gz
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	rF = m.G1
	if rF == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = H
		q = C
		r = A
		s = bi
		t = F
		u = D
		v = f
		w = aa
		x = 15
		goto a
	}
	id = ic
	goto aJ
gt:
	rf = m.G2
	rg = m.G2
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	*(*int32)(unsafe.Add(a, uint32(rf))) = rh - 4
	ri = m.G2
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	cS = rk
	goto gu
gA:
	rv = m.G2
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	*(*int32)(unsafe.Add(a, uint32(rw))) = 0
	rx = m.G2
	ry = m.G2
	rz = *(*int32)(unsafe.Add(a, uint32(ry)))
	ib = 4
	*(*int32)(unsafe.Add(a, uint32(rx))) = rz + ib
	rA = m.G2
	rB = *(*int32)(unsafe.Add(a, uint32(rA)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = cS
	rC = m.G2
	rD = m.G2
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	*(*int32)(unsafe.Add(a, uint32(rC))) = rE + ib
	ic = 0
	goto D
gv:
	rn = m.G2
	ro = m.G2
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(rn))) = rp - 4
	rq = m.G2
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	ia = rs
	goto gw
gx:
	m.StepsLeft = b - 1
	Fn6599(m, cS)
	a = m.M
	b = m.StepsLeft
	rt = m.G1
	if rt == 1 {
		goto gA
	}
	goto gy
gz:
	ic = cS
	goto D
aK:
	bj = id
	goto aL
aM:
	if bj != 0 {
		bp = C
		iF = A
		fn = bj
		bq = aa
		goto a7
	}
	cT = base.B2i32(C == 0)
	goto aN
aO:
	if cT != 0 {
		il = cT
		bm = A
		im = bj
		in = aa
		goto aT
	}
	ie = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if ie != 0 {
		goto gB
	}
	ii = aa
gC:
	rL = *(*int32)(unsafe.Add(a, uint32(f)))
	rM = *(*int32)(unsafe.Add(a, uint32(g)))
	ij = 1
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = A<<(uint(ij)%32) | ij
	bk = rL
	cU = rM >> 15
	bl = c + 240
	cV = ii
	goto aP
gB:
	ig = *(*int32)(unsafe.Add(a, uint32(e)))
	ih = ig + 4
	*(*int32)(unsafe.Add(a, uint32(ih))) = ie
	rJ = *(*int32)(unsafe.Add(a, uint32(c)+268))
	*(*int32)(unsafe.Add(a, uint32(e))) = rJ
	rK = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*int32)(unsafe.Add(a, uint32(rK+8))) = ig
	ii = ih
	goto gC
aQ:
	ik = 1
	m.StepsLeft = b - 1
	rO = Fn5386(m, d, cU, bk, 26, ik, bl)
	a = m.M
	b = m.StepsLeft
	rP = m.G1
	if rP == ik {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = H
		q = bk
		r = cU
		s = bl
		t = F
		u = D
		v = f
		w = cV
		x = 16
		goto a
	}
	fi = rO
	goto aR
aU:
	rS = *(*int32)(unsafe.Add(a, uint32(f)))
	rT = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 3
	cW = rS
	cX = rT >> 15
	cY = c + 224
	goto aV
aW:
	io = 1
	m.StepsLeft = b - 1
	rV = Fn5386(m, d, cX, cW, 16, io, cY)
	a = m.M
	b = m.StepsLeft
	rW = m.G1
	if rW == io {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = H
		q = cW
		r = bm
		s = cX
		t = F
		u = D
		v = f
		w = cY
		x = 17
		goto a
	}
	bn = rV
	goto aX
aY:
	ip = bn + 8
	iq = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = iq
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	*(*int32)(unsafe.Add(a, uint32(iq+4))) = bn
	rY = *(*int32)(unsafe.Add(a, uint32(f)))
	rZ = *(*int32)(unsafe.Add(a, uint32(g)))
	cZ = rZ >> 15
	c0 = rY
	fj = ip
	goto aZ
a0:
	ir = 0
	m.StepsLeft = b - 1
	r1 = Fn5383(m, d, cZ, c0, 57, ir, ir)
	a = m.M
	b = m.StepsLeft
	r2 = m.G1
	if r2 == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = H
		q = cZ
		r = bm
		s = c0
		t = F
		u = D
		v = f
		w = fj
		x = 18
		goto a
	}
	al = r1
	goto a1
a2:
	is = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(is+4))) = al
	*(*int32)(unsafe.Add(a, uint32(al+8))) = is
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	it = *(*int32)(unsafe.Add(a, uint32(c)+260))
	iu = 0
	iv = base.B2i32(it == iu)
	if iv == iu {
		goto gD
	}
	ix = iv
gE:
	r6 = *(*int32)(unsafe.Add(a, uint32(g)))
	r7 = *(*int32)(unsafe.Add(a, uint32(f)))
	c1 = r6 >> 15
	c2 = bm<<1 + 3
	c3 = r7
	fk = ix
	goto a3
gD:
	iw = al + 4
	*(*int32)(unsafe.Add(a, uint32(iw))) = it
	r4 = *(*int32)(unsafe.Add(a, uint32(c)+268))
	*(*int32)(unsafe.Add(a, uint32(e))) = r4
	r5 = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*int32)(unsafe.Add(a, uint32(r5+8))) = al
	ix = iw
	goto gE
a4:
	iy = 0
	iz = 1
	m.StepsLeft = b - 1
	r9 = Fn5424(m, d, c1, c3, 169, c2, iy, iz, iy)
	a = m.M
	b = m.StepsLeft
	sa = m.G1
	if sa == iz {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = H
		q = c1
		r = c2
		s = c3
		t = F
		u = D
		v = f
		w = fk
		x = 19
		goto a
	}
	iA = r9
	goto a5
a6:
	fm = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(fm+4))) = bo
	iD = bo + 8
	*(*int32)(unsafe.Add(a, uint32(iD))) = fm
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = 0
	iE = c + 256
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = iE
	P = g
	at = y
	I = e
	au = H
	f1 = fm
	f2 = iE
	f3 = iD
	av = F
	ag = D
	aw = fl
	goto q
a8:
	sd = base.B2i32(bp == 0)
	if bp == 0 {
		P = g
		at = y
		I = e
		au = H
		f1 = bp
		f2 = sd
		f3 = fn
		av = F
		ag = D
		aw = bq
		goto q
	}
	se = *(*int32)(unsafe.Add(a, uint32(f)))
	sf = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = D
	br = sf >> 15
	c4 = se
	bs = c + 208
	goto a9
ba:
	iG = 1
	m.StepsLeft = b - 1
	sh = Fn5386(m, d, br, c4, 48, iG, bs)
	a = m.M
	b = m.StepsLeft
	si = m.G1
	if si == iG {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = H
		q = br
		r = c4
		s = bs
		t = F
		u = D
		v = f
		w = bq
		x = 20
		goto a
	}
	fo = sh
	goto bb
be:
	iI = base.B2i32(bt == 0)
	if bt == 0 {
		bT = iI
		ap = fp
		T = fq
		aq = fr
		aV = fs
		dU = bt
		ar = ft
		goto c8
	}
	iJ = iI
	goto bf
bi:
	iT = *(*int32)(unsafe.Add(a, uint32(z+24)))
	bu = iT
	c5 = base.B2i32(iT == 0)
	goto bj
bk:
	if c5 != 0 {
		jv = bu
		bA = ab
		aI = ac
		bB = c5
		aJ = aF
		goto bW
	}
	bv = c + 256
	goto bl
bm:
	m.StepsLeft = b - 1
	so = Fn5390(m, d, bv, bu, 0)
	a = m.M
	b = m.StepsLeft
	sp = m.G1
	if sp == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = bu
		q = ab
		r = ac
		s = bv
		t = z
		u = B
		v = f
		w = aF
		x = 21
		goto a
	}
	iU = so
	goto bn
bo:
	sr = *(*int32)(unsafe.Add(a, uint32(z+32)))
	ss = *(*int32)(unsafe.Add(a, uint32(sr+24)))
	c6 = ss
	goto bp
bq:
	if c6 != 0 {
		c8 = c6
		goto bv
	}
	su = *(*int32)(unsafe.Add(a, uint32(d+8)))
	iV = *(*int32)(unsafe.Add(a, uint32(su - -64)))
	if iV != 0 {
		goto gF
	}
	sv = *(*int32)(unsafe.Add(a, uint32(d+4)))
	sw = *(*int32)(unsafe.Add(a, uint32(sv+36)))
	iW = sw
gG:
	c7 = iW
	goto br
gF:
	iW = iV
	goto gG
bs:
	iX = 0
	m.StepsLeft = b - 1
	sy = Fn5383(m, d, c7, -1, 14, iX, iX)
	a = m.M
	b = m.StepsLeft
	sz = m.G1
	if sz == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = c7
		q = ab
		r = ac
		s = bv
		t = z
		u = B
		v = f
		w = aF
		x = 22
		goto a
	}
	aG = sy
	goto bt
bu:
	iY = aG + 8
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+268))
	*(*int32)(unsafe.Add(a, uint32(iY))) = iZ
	i0 = iZ + 4
	*(*int32)(unsafe.Add(a, uint32(i0))) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = aG
	i2 = aG
	i3 = i0
	ad = iY
	goto bA
bw:
	c9 = bv
	goto bx
by:
	m.StepsLeft = b - 1
	sD = Fn5390(m, d, c9, c8, 0)
	a = m.M
	b = m.StepsLeft
	sE = m.G1
	if sE == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = c8
		q = ab
		r = ac
		s = c9
		t = z
		u = B
		v = f
		w = aF
		x = 23
		goto a
	}
	i1 = sD
	goto bz
bB:
	da = ac + 2
	fu = base.B2i32(256 <= da)
	if fu != 0 {
		db = da
		dc = base.B2i32(ab == 0)
		dd = fu
		goto bC
	}
	kA = da
	fN = ab
	fO = fu
	fP = ad
	fQ = da
	goto c5
bD:
	if dc != 0 {
		ja = db
		jb = dc
		by = ac
		jc = dd
		goto bI
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if i4 != 0 {
		goto gH
	}
	i7 = dd
gI:
	sJ = *(*int32)(unsafe.Add(a, uint32(f)))
	sK = *(*int32)(unsafe.Add(a, uint32(g)))
	i8 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = db<<(uint(i8)%32) | i8
	bw = sK >> 15
	bx = c + 160
	de = sJ
	df = i7
	goto bE
gH:
	i5 = *(*int32)(unsafe.Add(a, uint32(e)))
	i6 = i5 + 4
	*(*int32)(unsafe.Add(a, uint32(i6))) = i4
	sH = *(*int32)(unsafe.Add(a, uint32(c)+268))
	*(*int32)(unsafe.Add(a, uint32(e))) = sH
	sI = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*int32)(unsafe.Add(a, uint32(sI+8))) = i5
	i7 = i6
	goto gI
bF:
	i9 = 1
	m.StepsLeft = b - 1
	sM = Fn5386(m, d, bw, de, 26, i9, bx)
	a = m.M
	b = m.StepsLeft
	sN = m.G1
	if sN == i9 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = bw
		q = bx
		r = de
		s = df
		t = z
		u = B
		v = f
		w = ad
		x = 24
		goto a
	}
	fv = sM
	goto bG
bJ:
	sQ = *(*int32)(unsafe.Add(a, uint32(f)))
	sR = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 3
	dg = sR >> 15
	dh = sQ
	di = c + 144
	goto bK
bL:
	jd = 1
	m.StepsLeft = b - 1
	sT = Fn5386(m, d, dg, dh, 16, jd, di)
	a = m.M
	b = m.StepsLeft
	sU = m.G1
	if sU == jd {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = dg
		q = dh
		r = by
		s = di
		t = z
		u = B
		v = f
		w = ad
		x = 25
		goto a
	}
	bz = sT
	goto bM
bN:
	je = bz + 8
	jf = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jf
	*(*int32)(unsafe.Add(a, uint32(e))) = bz
	*(*int32)(unsafe.Add(a, uint32(jf+4))) = bz
	sW = *(*int32)(unsafe.Add(a, uint32(f)))
	sX = *(*int32)(unsafe.Add(a, uint32(g)))
	dj = sX >> 15
	dk = sW
	fw = je
	goto bO
bP:
	jg = 0
	m.StepsLeft = b - 1
	sZ = Fn5383(m, d, dj, dk, 57, jg, jg)
	a = m.M
	b = m.StepsLeft
	s0 = m.G1
	if s0 == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = dj
		q = dk
		r = by
		s = fw
		t = z
		u = B
		v = f
		w = ad
		x = 26
		goto a
	}
	am = sZ
	goto bQ
bR:
	jh = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(jh+4))) = am
	*(*int32)(unsafe.Add(a, uint32(am+8))) = jh
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	ji = *(*int32)(unsafe.Add(a, uint32(c)+260))
	jj = 0
	jk = base.B2i32(ji == jj)
	if jk == jj {
		goto gJ
	}
	jm = jk
gK:
	s4 = *(*int32)(unsafe.Add(a, uint32(g)))
	s5 = *(*int32)(unsafe.Add(a, uint32(f)))
	dl = s4 >> 15
	dm = s5
	dn = by<<1 + 7
	fx = jm
	goto bS
gJ:
	jl = am + 4
	*(*int32)(unsafe.Add(a, uint32(jl))) = ji
	s2 = *(*int32)(unsafe.Add(a, uint32(c)+268))
	*(*int32)(unsafe.Add(a, uint32(e))) = s2
	s3 = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*int32)(unsafe.Add(a, uint32(s3+8))) = am
	jm = jl
	goto gK
bT:
	jn = 0
	jo = 1
	m.StepsLeft = b - 1
	s7 = Fn5424(m, d, dl, dm, 169, dn, jn, jo, jn)
	a = m.M
	b = m.StepsLeft
	s8 = m.G1
	if s8 == jo {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = dl
		q = dm
		r = dn
		s = fx
		t = z
		u = B
		v = f
		w = ad
		x = 27
		goto a
	}
	jp = s7
	goto bU
bV:
	js = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(js+4))) = aH
	*(*int32)(unsafe.Add(a, uint32(aH+8))) = js
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	jt = 0
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = jt
	ju = c + 256
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = ju
	aQ = ju
	aR = jt
	aS = aH
	aT = fy
	aU = ad
	goto b
bX:
	do = jv
	goto bY
bZ:
	if do != 0 {
		j0 = do
		dA = bA
		j1 = aI
		j2 = bB
		goto cl
	}
	dp = base.B2i32(bA == 0)
	goto b0
b1:
	if dp != 0 {
		jC = dp
		jD = bA
		bE = aI
		jE = bB
		goto b6
	}
	jw = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if jw != 0 {
		goto gL
	}
	jz = bB
gM:
	tf = *(*int32)(unsafe.Add(a, uint32(f)))
	tg = *(*int32)(unsafe.Add(a, uint32(g)))
	jA = 1
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = aI<<(uint(jA)%32) | jA
	bC = tg >> 15
	bD = tf
	dq = c + 128
	dr = jz
	goto b2
gL:
	jx = *(*int32)(unsafe.Add(a, uint32(e)))
	jy = jx + 4
	*(*int32)(unsafe.Add(a, uint32(jy))) = jw
	td = *(*int32)(unsafe.Add(a, uint32(c)+268))
	*(*int32)(unsafe.Add(a, uint32(e))) = td
	te = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*int32)(unsafe.Add(a, uint32(te+8))) = jx
	jz = jy
	goto gM
b3:
	jB = 1
	m.StepsLeft = b - 1
	ti = Fn5386(m, d, bC, bD, 26, jB, dq)
	a = m.M
	b = m.StepsLeft
	tj = m.G1
	if tj == jB {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = bC
		q = bD
		r = dq
		s = dr
		t = z
		u = B
		v = f
		w = aJ
		x = 28
		goto a
	}
	fz = ti
	goto b4
b7:
	tm = *(*int32)(unsafe.Add(a, uint32(f)))
	tn = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 3
	ds = tn >> 15
	dt = tm
	du = c + 112
	goto b8
b9:
	jF = 1
	m.StepsLeft = b - 1
	tp = Fn5386(m, d, ds, dt, 16, jF, du)
	a = m.M
	b = m.StepsLeft
	tq = m.G1
	if tq == jF {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = ds
		q = dt
		r = bE
		s = du
		t = z
		u = B
		v = f
		w = aJ
		x = 29
		goto a
	}
	bF = tp
	goto ca
cb:
	jG = bF + 8
	jH = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jH
	*(*int32)(unsafe.Add(a, uint32(e))) = bF
	*(*int32)(unsafe.Add(a, uint32(jH+4))) = bF
	ts = *(*int32)(unsafe.Add(a, uint32(f)))
	tt = *(*int32)(unsafe.Add(a, uint32(g)))
	dv = tt >> 15
	dw = ts
	fA = jG
	goto cc
cd:
	jI = 0
	m.StepsLeft = b - 1
	tv = Fn5383(m, d, dv, dw, 57, jI, jI)
	a = m.M
	b = m.StepsLeft
	tw = m.G1
	if tw == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = dv
		q = dw
		r = bE
		s = fA
		t = z
		u = B
		v = f
		w = aJ
		x = 30
		goto a
	}
	an = tv
	goto ce
cf:
	jJ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(jJ+4))) = an
	*(*int32)(unsafe.Add(a, uint32(an+8))) = jJ
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	jK = *(*int32)(unsafe.Add(a, uint32(c)+260))
	jL = 0
	jM = base.B2i32(jK == jL)
	if jM == jL {
		goto gN
	}
	jO = jM
gO:
	tA = *(*int32)(unsafe.Add(a, uint32(g)))
	tB = *(*int32)(unsafe.Add(a, uint32(f)))
	dx = tA >> 15
	dy = tB
	dz = bE<<1 + 3
	fB = jO
	goto cg
gN:
	jN = an + 4
	*(*int32)(unsafe.Add(a, uint32(jN))) = jK
	ty = *(*int32)(unsafe.Add(a, uint32(c)+268))
	*(*int32)(unsafe.Add(a, uint32(e))) = ty
	tz = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*int32)(unsafe.Add(a, uint32(tz+8))) = an
	jO = jN
	goto gO
ch:
	jP = 0
	jQ = 1
	m.StepsLeft = b - 1
	tD = Fn5424(m, d, dx, dy, 169, dz, jP, jQ, jP)
	a = m.M
	b = m.StepsLeft
	tE = m.G1
	if tE == jQ {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = dx
		q = dy
		r = dz
		s = fB
		t = z
		u = B
		v = f
		w = aJ
		x = 31
		goto a
	}
	jR = tD
	goto ci
cj:
	jV = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(jV+4))) = bG
	*(*int32)(unsafe.Add(a, uint32(bG+8))) = jV
	*(*int32)(unsafe.Add(a, uint32(e))) = bG
	jW = 0
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = jW
	jX = c + 256
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = jX
	jY = jX
	jZ = jW
	goto ck
cm:
	j3 = *(*int32)(unsafe.Add(a, uint32(z+32)))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3+24)))
	tH = *(*int32)(unsafe.Add(a, uint32(j4)))
	j5 = int32(uint32(tH)>>8) & 127
	dB = j3
	X = j4
	dC = j5
	bH = base.B2i32(j5 != 45)
	goto cn
co:
	if bH == 0 {
		goto gP
	}
	tL = *(*int32)(unsafe.Add(a, uint32(dB+32)))
	j8 = 0
	fD = base.B2i32(tL == j8)
	fE = base.B2i32(dA != j8)
	j9 = fD & fE
	tM = base.B2i32(dC != 95)
	if dC != 95 {
		aM = fE
		aN = j9
		O = X
		fH = tM
		bL = fD
		goto o
	}
	ka = fE
	kb = j9
	kc = fD
gQ:
	bI = ka
	bJ = kb
	aK = base.B2i32(y == 0)
	ao = kc
	goto cp
gP:
	tJ = *(*int32)(unsafe.Add(a, uint32(dB+32)))
	dD = 0
	fC = base.B2i32(dA != dD)
	j6 = base.B2i32(tJ == dD) & fC
	j7 = *(*int32)(unsafe.Add(a, uint32(X+24)))
	tK = base.B2i32(j7 == dD)
	if j7 == dD {
		ka = fC
		kb = j6
		kc = bH
		goto gQ
	}
	aM = fC
	aN = j6
	O = X
	fH = tK
	bL = bH
	goto o
cq:
	if aK != 0 {
		bK = bI
		fG = bJ
		goto n
	}
	tO = base.B2i32(bJ == 0)
	if bJ == 0 {
		bK = bI
		fG = tO
		goto n
	}
	dE = 0
	goto cr
cs:
	m.StepsLeft = b - 1
	tQ = Fn5390(m, d, h, X, 0)
	a = m.M
	b = m.StepsLeft
	tR = m.G1
	if tR == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = bI
		q = dE
		r = X
		s = aK
		t = z
		u = B
		v = f
		w = ao
		x = 32
		goto a
	}
	fF = tQ
	goto ct
cu:
	dF = 0
	tU = base.B2i32(bK == dF)
	if bK == dF {
		aQ = tU
		aR = dF
		aS = X
		aT = aK
		aU = ao
		goto b
	}
	tV = *(*int32)(unsafe.Add(a, uint32(f)))
	tW = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 1
	dG = tW >> 15
	dH = dF
	dI = tV
	dJ = c - -64
	goto cv
cw:
	kd = 1
	m.StepsLeft = b - 1
	tY = Fn5386(m, d, dG, dI, 26, kd, dJ)
	a = m.M
	b = m.StepsLeft
	tZ = m.G1
	if tZ == kd {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = dG
		q = dH
		r = dI
		s = dJ
		t = z
		u = B
		v = f
		w = ao
		x = 33
		goto a
	}
	aL = tY
	goto cx
cy:
	ke = aL + 8
	kf = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kf
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	kg = kf + 4
	*(*int32)(unsafe.Add(a, uint32(kg))) = aL
	aQ = kg
	aR = dH
	aS = aL
	aT = ke
	aU = ao
	goto b
cz:
	bM = fH
	goto cA
cB:
	if bM != 0 {
		bN = aM
		fJ = aN
		goto p
	}
	t3 = base.B2i32(aN == 0)
	if aN == 0 {
		bN = aM
		fJ = t3
		goto p
	}
	dK = 0
	goto cC
cD:
	m.StepsLeft = b - 1
	t5 = Fn5390(m, d, h, O, 0)
	a = m.M
	b = m.StepsLeft
	t6 = m.G1
	if t6 == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = aM
		q = dK
		r = O
		s = bM
		t = z
		u = B
		v = f
		w = bL
		x = 34
		goto a
	}
	fI = t5
	goto cE
cF:
	t9 = *(*int32)(unsafe.Add(a, uint32(f)))
	ua = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 3
	dL = t9
	dM = ua >> 15
	dN = c + 96
	goto cG
cH:
	kh = 1
	m.StepsLeft = b - 1
	uc = Fn5386(m, d, dM, dL, 16, kh, dN)
	a = m.M
	b = m.StepsLeft
	ud = m.G1
	if ud == kh {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = bN
		q = dL
		r = O
		s = dM
		t = z
		u = B
		v = f
		w = dN
		x = 35
		goto a
	}
	bO = uc
	goto cI
cJ:
	ki = bO + 8
	kj = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kj
	*(*int32)(unsafe.Add(a, uint32(e))) = bO
	*(*int32)(unsafe.Add(a, uint32(kj+4))) = bO
	uf = *(*int32)(unsafe.Add(a, uint32(g)))
	ug = *(*int32)(unsafe.Add(a, uint32(f)))
	dO = base.B2i32(bN == 0)
	bP = uf >> 15
	aO = ug
	aP = ki
	goto cK
cL:
	if dO != 0 {
		fL = dO
		dP = bP
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 1
	bQ = c + 80
	goto cM
cN:
	kk = 1
	m.StepsLeft = b - 1
	uj = Fn5386(m, d, bP, aO, 26, kk, bQ)
	a = m.M
	b = m.StepsLeft
	uk = m.G1
	if uk == kk {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = bQ
		q = bP
		r = O
		s = aO
		t = z
		u = B
		v = f
		w = aP
		x = 36
		goto a
	}
	fK = uj
	goto cO
cR:
	kl = 0
	m.StepsLeft = b - 1
	un = Fn5383(m, d, dP, aO, 57, kl, kl)
	a = m.M
	b = m.StepsLeft
	uo = m.G1
	if uo == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = fL
		q = dP
		r = O
		s = aO
		t = z
		u = B
		v = f
		w = aP
		x = 37
		goto a
	}
	km = un
	goto cS
cT:
	ko = bR + 8
	kp = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kp
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	kq = kp + 4
	*(*int32)(unsafe.Add(a, uint32(kq))) = bR
	fM = kq
	dQ = 0
	dR = ko
	goto cU
cV:
	m.StepsLeft = b - 1
	ur = Fn5390(m, d, h, O, 0)
	a = m.M
	b = m.StepsLeft
	us = m.G1
	if us == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = fM
		q = dQ
		r = O
		s = dR
		t = z
		u = B
		v = f
		w = aP
		x = 38
		goto a
	}
	kr = ur
	goto cW
cX:
	uu = *(*int32)(unsafe.Add(a, uint32(g)))
	uv = *(*int32)(unsafe.Add(a, uint32(f)))
	dS = uu >> 15
	dT = uv
	goto cY
cZ:
	ks = 0
	kt = 1
	m.StepsLeft = b - 1
	ux = Fn5424(m, d, dS, dT, 171, 5, ks, kt, ks)
	a = m.M
	b = m.StepsLeft
	uy = m.G1
	if uy == kt {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = dS
		q = dQ
		r = dT
		s = dR
		t = z
		u = B
		v = f
		w = aP
		x = 39
		goto a
	}
	bS = ux
	goto c0
c1:
	ku = bS + 8
	kv = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kv
	*(*int32)(unsafe.Add(a, uint32(e))) = bS
	kw = kv + 4
	*(*int32)(unsafe.Add(a, uint32(kw))) = bS
	kx = kw
	ky = ku
	goto c2
c3:
	kz = aS
	goto c4
c6:
	kB = 32
	uC = *(*int32)(unsafe.Add(a, uint32(z+kB)))
	fR = uC + kB
	kC = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = B - 1
	if fS != 0 {
		iR = fR
		ab = fN
		ac = fQ
		iS = fO
		z = kC
		B = fS
		aF = fP
		goto bh
	}
	kD = fR
	kE = kC
	kF = fS
	goto c7
c9:
	if aV != 0 {
		eN = bT
		C = ap
		A = T
		cn = aq
		R = aV
		eO = dU
		co = ar
		goto m
	}
	if T == 0 {
		eh = c
		ei = aV
		goto e
	}
	dV = base.B2i32(ap == 0)
	goto da
db:
	if dV != 0 {
		ae = g
		kM = dV
		kN = e
		kO = aV
		kP = dU
		goto dg
	}
	kG = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if kG != 0 {
		goto gR
	}
	kI = e
gS:
	uH = *(*int32)(unsafe.Add(a, uint32(g+20)))
	kJ = *(*int32)(unsafe.Add(a, uint32(g)))
	kK = 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = T<<(uint(kK)%32) | kK
	bU = kJ >> 15
	bV = c + 48
	dW = kI
	dX = uH
	dY = kJ
	goto dc
gR:
	kH = h + 12
	fT = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(fT+4))) = kG
	uF = *(*int32)(unsafe.Add(a, uint32(c)+268))
	*(*int32)(unsafe.Add(a, uint32(kH))) = uF
	uG = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*int32)(unsafe.Add(a, uint32(uG+8))) = fT
	kI = fT
	goto gS
dd:
	kL = 1
	m.StepsLeft = b - 1
	uJ = Fn5386(m, d, bU, dX, 26, kL, bV)
	a = m.M
	b = m.StepsLeft
	uK = m.G1
	if uK == kL {
		j = d
		k = h
		l = bU
		n = bV
		o = dW
		p = bT
		q = ap
		r = T
		s = aq
		t = dX
		u = dY
		v = f
		w = ar
		x = 40
		goto a
	}
	fU = uJ
	goto de
dh:
	kQ = ae + 20
	uN = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kR = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 3
	dZ = kR >> 15
	aW = kQ
	d0 = c + 32
	d1 = uN
	fV = kR
	goto di
dj:
	kS = 1
	m.StepsLeft = b - 1
	uP = Fn5386(m, d, dZ, d1, 16, kS, d0)
	a = m.M
	b = m.StepsLeft
	uQ = m.G1
	if uQ == kS {
		j = d
		k = h
		l = ae
		n = dZ
		o = aW
		p = d0
		q = ap
		r = T
		s = aq
		t = d1
		u = fV
		v = f
		w = ar
		x = 41
		goto a
	}
	aX = uP
	goto dk
dl:
	fW = h + 12
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(aX+8))) = fX
	*(*int32)(unsafe.Add(a, uint32(fW))) = aX
	*(*int32)(unsafe.Add(a, uint32(fX+4))) = aX
	uS = *(*int32)(unsafe.Add(a, uint32(aW)))
	uT = *(*int32)(unsafe.Add(a, uint32(ae)))
	d2 = uT >> 15
	bW = uS
	fY = fX
	as = fW
	goto dm
dn:
	kT = 0
	m.StepsLeft = b - 1
	uV = Fn5383(m, d, d2, bW, 57, kT, kT)
	a = m.M
	b = m.StepsLeft
	uW = m.G1
	if uW == 1 {
		j = d
		k = h
		l = ae
		n = d2
		o = aW
		p = bW
		q = fY
		r = T
		s = aq
		t = aX
		u = as
		v = f
		w = ar
		x = 42
		goto a
	}
	af = uV
	goto do
dp:
	kU = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(kU+4))) = af
	*(*int32)(unsafe.Add(a, uint32(af+8))) = kU
	*(*int32)(unsafe.Add(a, uint32(as))) = af
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if fZ != 0 {
		goto gT
	}
gU:
	u0 = *(*int32)(unsafe.Add(a, uint32(aW)))
	u1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	d3 = u1 >> 15
	d4 = u0
	d5 = T<<1 + 3
	f0 = fZ
	goto dq
gT:
	*(*int32)(unsafe.Add(a, uint32(af+4))) = fZ
	uY = *(*int32)(unsafe.Add(a, uint32(c)+268))
	*(*int32)(unsafe.Add(a, uint32(as))) = uY
	uZ = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*int32)(unsafe.Add(a, uint32(uZ+8))) = af
	goto gU
dr:
	kV = 0
	kW = 1
	m.StepsLeft = b - 1
	u3 = Fn5424(m, d, d3, d4, 169, d5, kV, kW, kV)
	a = m.M
	b = m.StepsLeft
	u4 = m.G1
	if u4 == kW {
		j = d
		k = h
		l = d3
		n = d4
		o = d5
		p = bW
		q = f0
		r = T
		s = aq
		t = af
		u = as
		v = f
		w = ar
		x = 43
		goto a
	}
	kX = u3
	goto ds
dt:
	k4 = h + 12
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(aY+8))) = k5
	*(*int32)(unsafe.Add(a, uint32(k4))) = aY
	*(*int32)(unsafe.Add(a, uint32(k5+4))) = aY
	eh = c
	ei = aY
	goto e
du:
	u7 = *(*int32)(unsafe.Add(a, uint32(f)))
	u8 = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 3
	d6 = u8 >> 15
	d7 = u7
	d8 = c + 192
	goto dv
dw:
	k6 = 1
	m.StepsLeft = b - 1
	va = Fn5386(m, d, d6, d7, 16, k6, d8)
	a = m.M
	b = m.StepsLeft
	vb = m.G1
	if vb == k6 {
		j = d
		k = h
		l = P
		n = at
		o = I
		p = au
		q = d6
		r = d7
		s = d8
		t = av
		u = ag
		v = f
		w = aw
		x = 44
		goto a
	}
	bX = va
	goto dx
dy:
	k7 = bX + 8
	k8 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k8
	*(*int32)(unsafe.Add(a, uint32(I))) = bX
	*(*int32)(unsafe.Add(a, uint32(k8+4))) = bX
	vd = *(*int32)(unsafe.Add(a, uint32(f)))
	ve = *(*int32)(unsafe.Add(a, uint32(P)))
	d9 = vd
	ea = ve >> 15
	f4 = k7
	goto dz
dA:
	k9 = 0
	m.StepsLeft = b - 1
	vg = Fn5383(m, d, ea, d9, 57, k9, k9)
	a = m.M
	b = m.StepsLeft
	vh = m.G1
	if vh == 1 {
		j = d
		k = h
		l = P
		n = at
		o = I
		p = au
		q = d9
		r = ea
		s = f4
		t = av
		u = ag
		v = f
		w = aw
		x = 45
		goto a
	}
	bY = vg
	goto dB
dC:
	la = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(bY+8))) = la
	*(*int32)(unsafe.Add(a, uint32(I))) = bY
	*(*int32)(unsafe.Add(a, uint32(la+4))) = bY
	vj = *(*int32)(unsafe.Add(a, uint32(f)))
	vk = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = ag
	eb = vk >> 15
	ec = vj
	ed = c + 176
	goto dD
dE:
	lb = 1
	m.StepsLeft = b - 1
	vm = Fn5386(m, d, eb, ec, 7, lb, ed)
	a = m.M
	b = m.StepsLeft
	vn = m.G1
	if vn == lb {
		j = d
		k = h
		l = P
		n = at
		o = I
		p = au
		q = eb
		r = ec
		s = ed
		t = av
		u = ag
		v = f
		w = aw
		x = 46
		goto a
	}
	bZ = vm
	goto dF
dG:
	lc = bZ + 8
	ld = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = ld
	*(*int32)(unsafe.Add(a, uint32(I))) = bZ
	*(*int32)(unsafe.Add(a, uint32(ld+4))) = bZ
	vp = *(*int32)(unsafe.Add(a, uint32(f)))
	vq = *(*int32)(unsafe.Add(a, uint32(P)))
	ee = vp
	ef = vq >> 15
	f5 = lc
	goto dH
dI:
	le = 0
	lf = 1
	m.StepsLeft = b - 1
	vs = Fn5424(m, d, ef, ee, 171, 5, le, lf, le)
	a = m.M
	b = m.StepsLeft
	vt = m.G1
	if vt == lf {
		j = d
		k = h
		l = P
		n = at
		o = I
		p = au
		q = ee
		r = ef
		s = f5
		t = av
		u = ag
		v = f
		w = aw
		x = 47
		goto a
	}
	lg = vs
	goto dJ
dK:
	lj = b1 + 8
	f9 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = f9
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1
	*(*int32)(unsafe.Add(a, uint32(f9+4))) = b1
	lk = f9
	ga = base.B2i32(b3 == 0)
	gb = lj
	goto dL
dM:
	if ga != 0 {
		goto d
	}
	if eg != 0 {
		goto d
	}
	goto dN
dO:
	m.StepsLeft = b - 1
	Fn4436(m, d, b3)
	a = m.M
	b = m.StepsLeft
	vx = m.G1
	if vx == 1 {
		j = d
		k = h
		l = f6
		n = f7
		o = b0
		p = eg
		q = lk
		r = ga
		s = gb
		t = b2
		u = b3
		v = f
		w = f8
		x = 48
		goto a
	}
	goto d
dP:
	ll = 0
	if b2 != 0 {
		g = f6
		y = f7
		e = b0
		eN = eg
		C = ll
		A = ll
		cn = gb
		R = b2
		eO = b3
		co = f8
		goto m
	}
	goto dQ
dR:
	lm = ei
	goto dS
dT:
	m.G0 = ej + 272
	m.StepsLeft = b
	return ek
}
func Fn6457(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, rE, rF, rG, rH, rI, ap, rJ, rK, rL, rM, rN, rO, rP, rQ, rR int32
	var rS, rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2, r3, r4, r5, r6, F int32
	var b8, b9, kR, bi, bj, bk, bl, bm, kS, ar, O, ca, ad, Y, W, Q int32
	var R, aj, ah, af, ae, T, P, r7, r8, r9, sa, sb, sc, sd, e, se int32
	var sf, kT, bO, ay, sg, sh, kU, kV, f9, dt, du, si, cb, kW, ga, gb int32
	var gc, sj, kX, sk, sl, gd, kY, sm, ge, sn, kZ, k0, cc, dv, so, k1 int32
	var gf, sp, k2, k3, dw, an, Z, sq, dx, sr, ss, st, su, sv, cd, sw int32
	var sx, sy, sz, sA, gg, dy, k4, gh, k5, sB, sC, sD, sE, sF, sG, sH int32
	var gi, sI, k6, gj, gk, gl, sJ, k7, sK, sL, bP, sM, k8, sN, sO, k9 int32
	var gm, sP, la, sQ, sR, lb, lc, ld, sS, sT, sU, sV, sW, sX, ce, sY int32
	var sZ, s0, le, lf, s1, c, s2, lg, s3, a5, s4, s5, dz, lh, s6, gn int32
	var s7, s8, gp, li, gq, s9, a6, lj, ta, tb, dA, lk, gr, aP, a7, gs int32
	var cf, X, tc, a8, td, ll, lm, ln, te, dB, dC, bn, gt, tf, gu, tg int32
	var th, ti, tj, tk, gv, tl, tm, tn, dD, dE, cg, to, tp, tq, tr, ts int32
	var tt, tu, a9, tv, lo, gw, tw, tx, dF, ty, tz, lp, tA, az, tB, tC int32
	var ch, tD, lq, tE, tF, tG, lr, bQ, tH, tI, gx, tJ, ls, lt, dG, tK int32
	var tL, tM, dH, tN, ci, gy, tO, tP, tQ, cj, tR, tS, gz, tT, tU, tV int32
	var gA, tW, lu, lv, lw, tX, tY, tZ, lx, dI, t0, bo, bp, bq, br, t1 int32
	var t2, t3, t4, t5, t6, gB, t7, t8, t9, ly, ua, dJ, ub, uc, ud, ck int32
	var ue, lz, lA, dK, dL, dM, uf, lB, ug, uh, ui, uj, uk, dN, ul, um int32
	var un, uo, gC, gD, cl, lC, up, uq, ur, us, ut, uu, uv, lD, uw, ux int32
	var gE, gF, uy, lE, uz, uA, lF, uB, uC, uD, uE, uF, uG, uH, dO, uI int32
	var uJ, uK, lG, uL, gG, uM, cm, gH, aD, cn, uN, uO, aG, uP, lH, uQ int32
	var aE, gI, uR, gJ, uS, uT, uU, uV, uW, gK, uX, uY, uZ, dP, dQ, co int32
	var u0, u1, u2, u3, u4, u5, u6, ba, u7, lI, gL, u8, u9, dR, va, vb int32
	var lJ, vc, aA, vd, ve, cp, vf, lK, vg, vh, vi, lL, bR, vj, vk, gM int32
	var vl, lM, lN, dS, vm, vn, vo, dT, vp, cq, gN, vq, vr, vs, cr, vt int32
	var vu, gO, vv, vw, vx, gP, vy, lO, lP, lQ, vz, vA, vB, lR, dU, vC int32
	var bs, bt, bu, bv, vD, vE, vF, vG, vH, vI, gQ, vJ, vK, vL, lS, vM int32
	var dV, vN, vO, vP, lT, vQ, lU, lV, gR, bw, vR, lW, vS, vT, gS, vU int32
	var gT, vV, vW, vX, vY, vZ, gU, v0, v1, v2, dW, dX, cs, v3, v4, v5 int32
	var v6, v7, v8, v9, bb, wa, lX, gV, wb, wc, dY, wd, we, lY, wf, aB int32
	var wg, wh, ct, wi, lZ, wj, wk, wl, l1, bS, wm, wn, gW, wo, l2, l3 int32
	var dZ, wp, wq, wr, d0, ws, cu, gX, wt, wu, wv, cv, ww, wx, gY, wy int32
	var wz, wA, gZ, wB, l4, l5, l6, wC, wD, wE, l7, d1, wF, bx, by, bz int32
	var bA, wG, wH, wI, wJ, wK, wL, g0, wM, wN, wO, l8, wP, d2, wQ, wR int32
	var wS, g1, wT, l9, wU, wV, g2, wW, ma, aL, mb, wX, bB, wY, wZ, cw int32
	var mc, cx, d3, d4, w0, bT, w1, d5, md, me, g3, g4, mf, mg, aQ, d6 int32
	var mh, bU, g5, w2, d7, w3, g6, g7, mi, mj, g8, bV, w4, g9, w5, w6 int32
	var w7, w8, w9, mk, xa, xb, ml, mm, xc, xd, xe, xf, xg, xh, xi, mn int32
	var xj, xk, mo, xl, d8, d9, xm, xn, mp, ea, xo, mq, xp, xq, mr, ha int32
	var xr, xs, xt, xu, xv, xw, xx, ms, xy, xz, xA, mt, xB, aR, xC, xD int32
	var mu, xE, mv, eb, bW, xF, ec, xG, xH, cy, ed, cz, xI, xJ, xK, ee int32
	var xL, mw, xM, mx, my, ef, eg, bX, eh, mz, xN, mA, bY, hb, cA, bZ int32
	var ei, xO, bc, xP, mB, ej, mC, mD, mE, mF, aM, aS, b0, bC, aT, xQ int32
	var hc, xR, xS, xT, xU, xV, hd, xW, xX, xY, ek, el, cB, xZ, x0, x1 int32
	var x2, x3, x4, x5, bd, x6, mG, he, x7, x8, em, x9, ya, mH, yb, aC int32
	var yc, yd, cC, ye, mI, yf, yg, yh, mJ, b1, yi, yj, hf, yk, mK, mL int32
	var en, yl, ym, yn, eo, yo, cD, hg, yp, yq, yr, cE, ys, yt, hh, yu int32
	var yv, yw, hi, yx, mM, mN, mO, yy, yz, yA, mP, ep, yB, bD, bE, bF int32
	var bG, yC, yD, yE, yF, yG, yH, hj, yI, yJ, yK, mQ, yL, eq, yM, yN int32
	var yO, er, yP, mR, mS, hk, es, hl, yQ, mT, yR, yS, yT, yU, yV, et int32
	var yW, yX, yY, yZ, hm, hn, cF, mU, y0, y1, y2, y3, y4, y5, y6, mV int32
	var y7, y8, ho, hp, y9, mW, za, zb, mX, zc, zd, ze, zf, zg, zh, zi int32
	var eu, zj, zk, zl, mY, zm, mZ, bH, bI, as, at, aH, au, zn, m0, zo int32
	var zp, zq, zr, zs, hq, zt, zu, zv, hr, cG, hs, zw, zx, zy, zz, zA int32
	var zB, zC, ht, zD, zE, ev, zF, m1, m2, zG, zH, ew, zI, zJ, hu, zK int32
	var zL, m3, zM, m4, zN, m5, m6, m7, zO, zP, zQ, zR, zS, zT, hv, zU int32
	var zV, zW, m8, zX, hw, zY, m9, na, zZ, hx, ex, z0, hy, cH, z1, hz int32
	var nb, z2, z3, hA, nc, z4, z5, hB, nd, z6, z7, ne, ey, z8, hC, nf int32
	var ez, eA, z9, hD, Aa, Ab, Ac, Ad, Ae, hE, Af, Ag, Ah, hF, aU, ng int32
	var Ai, Aj, Ak, Al, Am, An, Ao, hG, Ap, Aq, hH, nh, eB, Ar, As, At int32
	var ni, Au, Av, hI, Aw, eC, Ax, Ay, nj, Az, nk, AA, nl, nm, AB, AC int32
	var AD, AE, AF, AG, hJ, AH, AI, AJ, nn, AK, no, AL, AM, np, nq, be int32
	var ax, eD, AN, eE, AO, hK, cI, AP, hL, nr, AQ, AR, hM, ns, AS, AT int32
	var hN, nt, AU, AV, nu, eF, AW, hO, nv, eG, AX, nw, AY, AZ, A0, A1 int32
	var A2, eH, A3, A4, A5, A6, hP, hQ, cJ, nx, A7, A8, A9, Ba, Bb, Bc int32
	var Bd, ny, Be, Bf, hR, hS, Bg, nz, Bh, Bi, nA, Bj, Bk, Bl, Bm, Bn int32
	var Bo, Bp, eI, Bq, Br, Bs, nB, Bt, nC, nD, Bu, Bv, cK, Bw, nE, Bx int32
	var By, Bz, nF, eJ, BA, BB, BC, E, BD, BE, cL, BF, nG, BG, BH, BI int32
	var hT, BJ, cM, BK, nH, nI, nJ, BL, nK, nL, BM, cN, hU, G, BN, nM int32
	var BO, BP, BQ, hV, BR, cO, BS, nN, nO, nP, BT, nQ, nR, BU, cP, hW int32
	var H, BV, nS, BW, BX, BY, hX, BZ, cQ, B0, nT, nU, nV, B1, nW, nX int32
	var B2, cR, hY, I, B3, nY, B4, B5, B6, hZ, B7, cS, B8, nZ, n0, n1 int32
	var B9, n2, n3, Ca, cT, h0, K, Cb, n4, Cc, Cd, Ce, h1, Cf, cU, Cg int32
	var n5, n6, n7, Ch, n8, n9, Ci, cV, h2, J, Cj, oa, Ck, Cl, Cm, h3 int32
	var Cn, cW, Co, ob, oc, od, Cp, oe, of, Cq, cX, h4, L, Cr, og, Cs int32
	var Ct, Cu, h5, Cv, cY, Cw, oh, oi, oj, Cx, ok, ol, Cy, cZ, h6, N int32
	var Cz, om, CA, CB, CC, h7, CD, c0, CE, on, oo, op, CF, oq, or, CG int32
	var c1, h8, U, CH, os, CI, CJ, CK, h9, CL, b2, CM, ot, ou, ov, ow int32
	var CN, ox, oy, ia, aF, V, CO, oz, CP, CQ, oA, CR, oB, CS, CT, oC int32
	var ib, CU, oD, CV, oE, CW, oF, b3, eK, CX, CY, CZ, oG, ic, C0, oH int32
	var C1, oI, C2, oJ, eL, C3, C4, C5, oK, id, C6, oL, C7, oM, C8, oN int32
	var ie, oO, C9, oP, aI, aJ, aK, oQ, oR, oS, oT, S, aa, ab, ac, bf int32
	var aN, oU, c2, eM, oV, bg, aV, Da, oW, ig, aO, Db, oX, Dc, Dd, oY int32
	var oZ, o0, eN, bh, De, o1, Df, Dg, o2, Dh, Di, eO, Dj, o3, o4, o5 int32
	var o6, ih, bJ, bK, Dk, c3, Dl, o7, ii, ij, ik, Dm, Dn, Do, o8, il int32
	var Dp, Dq, im, Dr, Ds, eP, c4, Dt, Du, Dv, bL, Dw, eQ, Dx, o9, Dy int32
	var pa, Dz, pb, in, io, ip, DA, pc, DB, DC, DD, DE, DF, eR, DG, DH int32
	var DI, DJ, iq, ir, c5, pd, DK, DL, DM, DN, DO, DP, DQ, pe, DR, DS int32
	var is, it, DT, pf, DU, DV, pg, DW, DX, DY, DZ, D0, D1, D2, eS, D3 int32
	var D4, D5, ph, D6, pi, iu, iv, D7, pj, D8, D9, pk, Ea, eT, iw, ix int32
	var iy, iz, Eb, Ec, Ed, ak, ag, eU, ai, iA, al, Ee, eV, pl, iB, pm int32
	var Ef, iC, pn, po, iD, Eg, eW, iE, iF, iG, bM, d, am, Eh, eX, Ei int32
	var c6, Ej, iH, Ek, El, pp, eY, Em, iI, pq, En, Eo, iJ, pr, Ep, Eq int32
	var iK, ps, Er, Es, pt, eZ, Et, iL, iM, e0, Eu, iN, Ev, Ew, Ex, Ey int32
	var Ez, iO, EA, EB, EC, iP, aW, pu, ED, EE, EF, EG, EH, EI, EJ, iQ int32
	var EK, EL, iR, pv, e1, EM, EN, EO, pw, EP, EQ, iS, ER, e2, ES, ET int32
	var px, EU, py, EV, pz, pA, EW, EX, EY, EZ, E0, E1, iT, E2, E3, E4 int32
	var pB, E5, iU, E6, iV, E7, pC, E8, E9, Fa, Fb, Fc, iW, Fd, Fe, Ff int32
	var iX, c7, iY, Fg, Fh, Fi, Fj, Fk, Fl, Fm, iZ, Fn, Fo, e3, Fp, pD int32
	var pE, Fq, Fr, e4, Fs, Ft, i0, Fu, Fv, pF, Fw, pG, Fx, pH, pI, pJ int32
	var Fy, Fz, FA, FB, FC, FD, i1, FE, FF, FG, pK, FH, i2, FI, e5, FJ int32
	var aX, FK, e6, FL, c8, FM, i3, FN, FO, pL, e7, FP, i4, pM, FQ, FR int32
	var i5, pN, FS, FT, i6, pO, FU, FV, pP, e8, FW, i7, i8, e9, FX, i9 int32
	var FY, FZ, F0, F1, F2, ja, F3, F4, F5, jb, aY, pQ, F6, F7, F8, F9 int32
	var Ga, Gb, Gc, jc, Gd, Ge, jd, pR, fa, Gf, Gg, Gh, pS, Gi, Gj, je int32
	var Gk, fb, Gl, Gm, pT, Gn, pU, Go, pV, pW, Gp, Gq, Gr, Gs, Gt, Gu int32
	var jf, Gv, Gw, Gx, pX, Gy, jg, Gz, GA, GB, jh, GC, ji, GD, pY, GE int32
	var GF, GG, GH, GI, jj, GJ, GK, GL, jk, c9, jl, GM, GN, GO, GP, GQ int32
	var GR, GS, jm, GT, GU, fc, GV, pZ, p0, GW, GX, fd, GY, GZ, jn, G3 int32
	var G4, p1, G5, p2, G6, p3, p4, p5, G7, G8, G9, Ha, Hb, Hc, jo, Hd int32
	var He, Hf, p6, Hg, jp, Hh, Hi, Hj, jq, Hk, fe, Hl, b4, Hm, ff, Hn int32
	var da, Ho, jr, Hp, Hq, p7, fg, Hr, js, p8, Hs, Ht, jt, p9, Hu, Hv int32
	var ju, qa, Hw, Hx, qb, fh, Hy, jv, jw, fi, Hz, jx, HA, HB, HC, HD int32
	var HE, jy, HF, HG, HH, jz, aZ, qc, HI, HJ, HK, HL, HM, HN, HO, jA int32
	var HP, HQ, jB, qd, fj, HR, HS, HT, qe, HU, HV, jC, HW, fk, HX, HY int32
	var qf, HZ, qg, H0, qh, qi, H1, H2, H3, H4, H5, H6, jD, H7, H8, H9 int32
	var qj, Ia, qk, jE, Ib, ql, Ic, Id, jF, Ie, fl, If, b5, Ig, fm, Ih int32
	var db, Ii, jG, Ij, Ik, qm, fn, Il, jH, qn, Im, In, jI, qo, Io, Ip int32
	var jJ, qp, Iq, Ir, qq, fo, Is, jK, jL, fp, It, jM, Iu, Iv, Iw, Ix int32
	var Iy, jN, Iz, IA, IB, jO, a0, qr, IC, ID, IE, IF, IG, IH, II, jP int32
	var IJ, IK, jQ, qs, fq, IL, IM, IN, qt, IO, IP, jR, IQ, fr, IR, IS int32
	var qu, IT, qv, IU, qw, qx, IV, IW, IX, IY, IZ, I0, jS, I1, I2, I3 int32
	var qy, I4, qz, jT, I5, I6, I7, jU, I8, dc, I9, Ja, dd, qA, Jb, qB int32
	var Jc, Jd, Je, Jf, Jg, jV, Jh, Ji, Jj, jW, de, jX, Jk, Jl, Jm, Jn int32
	var Jo, Jp, Jq, jY, Jr, Js, fs, Jt, qC, qD, Ju, Jv, ft, Jw, Jx, jZ int32
	var Jy, Jz, qE, JA, qF, JB, qG, qH, qI, JC, JD, JE, JF, JG, JH, j0 int32
	var JI, JJ, JK, qJ, JL, qK, JM, j1, j2, JN, df, JO, j3, JP, JQ, qL int32
	var fu, JR, j4, qM, JS, JT, j5, qN, JU, JV, j6, qO, JW, JX, qP, fv int32
	var JY, j7, j8, fw, fx, JZ, j9, J0, J1, J2, J3, J4, ka, J5, J6, J7 int32
	var kb, a1, qQ, J8, J9, Ka, Kb, Kc, Kd, Ke, kc, Kf, Kg, kd, qR, fy int32
	var Kh, Ki, Kj, qS, Kk, Kl, ke, Km, fz, Kn, Ko, qT, Kp, qU, Kq, qV int32
	var qW, Kr, Ks, Kt, Ku, Kv, Kw, kf, Kx, Ky, Kz, qX, KA, kg, KB, fA int32
	var qY, KC, b6, KD, KE, dg, KF, qZ, KG, KH, KI, dh, KJ, KK, di, KL int32
	var kh, KM, KN, q0, fB, KO, ki, q1, KP, KQ, kj, q2, KR, KS, kk, q3 int32
	var KT, KU, q4, fC, KV, kl, km, dj, KW, kn, KX, KY, KZ, K0, K1, ko int32
	var K2, K3, K4, kp, a2, q5, K5, K6, K7, K8, K9, La, Lb, kq, Lc, Ld int32
	var kr, q6, fD, Le, Lf, Lg, q7, Lh, Li, ks, Lj, fE, Lk, Ll, q8, Lm int32
	var q9, Ln, ra, rb, Lo, Lp, Lq, Lr, Ls, Lt, kt, Lu, Lv, Lw, rc, Lx int32
	var ku, Ly, rd, b7, Lz, fF, LA, LB, dk, LC, LD, LE, kv, LF, LG, LH int32
	var kw, LI, fG, re, LJ, a3, LK, LL, dl, LM, rf, LN, LO, dm, LP, LQ int32
	var LR, kx, LS, LT, LU, ky, LV, kz, LW, rg, LX, LY, dn, LZ, L0, do int32
	var L2, kA, L6, L9, rh, fH, Ma, kB, ri, Mb, Mc, kC, rj, Md, Me, kD int32
	var rk, Mf, Mg, rl, fI, Mh, kE, kF, dp, Mi, kG, Mj, Mk, Ml, Mm, Mn int32
	var kH, Mo, Mp, Mq, kI, a4, rm, Mr, Ms, Mt, Mu, Mv, Mw, Mx, kJ, My int32
	var Mz, kK, rn, fJ, MA, MB, MC, ro, MD, ME, kL, MF, fK, MG, MH, rp int32
	var MI, rq, MJ, rr, rs, MK, ML, MM, MN, MO, MP, kM, MQ, MR, MS, rt int32
	var MT, kN, MU, dq, ru, MV, MW, bN, rv, MX, MY, MZ, kO, M0, fL, M1 int32
	var rw, kP, M2, M3, M4, rx, av, aw, M5, ry, rz, rA, M6, rB, dr, fM int32
	var M7, rC, M8, M9, Na, rD, kQ, Nb, ds, fN, fO, fP, fQ, fR, fS, fT int32
	var fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, Nc int32
	var Nd, Ne, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, Nf, Ng, Nh, Ni, Nj, Nk int32
	var aq, Nl, Nm, Nn int32
	var No int64
	ao = 0
	rE = m.G1
	if rE == 2 {
		goto a0
	}
	F = l0
	b8 = ao
	b9 = ao
	kR = ao
	bi = ao
	bj = ao
	bk = ao
	bl = ao
	bm = ao
	kS = ao
	ar = ao
	O = ao
	ca = ao
	ad = ao
	Y = ao
	W = ao
	Q = ao
	R = ao
	aj = ao
	ah = ao
	af = ao
	ae = ao
	T = ao
	P = ao
a1:
	r7 = m.G1
	if r7 == 2 {
		goto a2
	}
	e = ao
a3:
	se = m.G1
	if se == 0 {
		goto a4
	}
	bO = kR
	ay = kS
a5:
	sg = m.G1
	if sg == 0 {
		goto a6
	}
	f9 = b8
	dt = b9
	du = bO
a7:
	si = m.G1
	if si == 0 {
		goto a8
	}
	gb = f9
	gc = ca
a9:
	sj = m.G1
	kX = 0
	if base.B2i32(sj == kX)|base.B2i32(e == kX) != 0 {
		goto ba
	}
bb:
	sl = m.G1
	if sl == 0 {
		goto bc
	}
	gd = gb
	kY = gc
bd:
	sm = m.G1
	if sm == 0 {
		goto be
	}
	dw = dt
	an = du
	Z = kY
bf:
	sq = m.G1
	if base.B2i32(sq == 0)|base.B2i32(e == 1) != 0 {
		goto bg
	}
	c = bk
bh:
	s2 = m.G1
	if s2 == 0 {
		goto bi
	}
	gr = gd
	aP = dw
	a7 = bi
	gs = bj
	cf = bl
	X = bm
bj:
	tc = m.G1
	if tc == 0 {
		goto bk
	}
	bn = gr
	gt = gs
bl:
	tf = m.G1
	if base.B2i32(tf == 0)|base.B2i32(e == 2) != 0 {
		goto bm
	}
	dJ = gt
bn:
	ub = m.G1
	if base.B2i32(ub == 0)|base.B2i32(e == 3) != 0 {
		goto bo
	}
	ck = dJ
bp:
	ue = m.G1
	if ue == 0 {
		goto bq
	}
	dK = bn
	dL = aP
	dM = cf
br:
	uf = m.G1
	if base.B2i32(uf == 0)|base.B2i32(e == 4) != 0 {
		goto bs
	}
	gG = dL
bt:
	uM = m.G1
	if uM == 0 {
		bH = dK
		bI = gG
		as = a7
		at = ck
		aH = dM
		au = ar
		goto h
	}
	cm = dK
	gH = gG
	aD = ck
	cn = dM
bu:
	uN = m.G1
	if uN == 0 {
		goto bv
	}
	aG = a7
bw:
	uP = m.G1
	if uP == 0 {
		goto bx
	}
	aE = cm
	gI = gH
by:
	uR = m.G1
	if base.B2i32(uR == 0)|base.B2i32(e == 5) != 0 {
		goto bz
	}
	dV = gI
bA:
	vN = m.G1
	if base.B2i32(vN == 0)|base.B2i32(e == 6) != 0 {
		goto bB
	}
	lT = dV
bC:
	vQ = m.G1
	if vQ == 0 {
		goto bD
	}
	gR = lT
	bw = cn
bE:
	vR = m.G1
	if base.B2i32(vR == 0)|base.B2i32(e == 7) != 0 {
		goto bF
	}
	gS = gR
bG:
	vU = m.G1
	if base.B2i32(vU == 0)|base.B2i32(e == 8) != 0 {
		goto bH
	}
	d2 = gS
bI:
	wQ = m.G1
	if base.B2i32(wQ == 0)|base.B2i32(e == 9) != 0 {
		goto bJ
	}
	g1 = d2
bK:
	wT = m.G1
	if base.B2i32(wT == 0)|base.B2i32(e == 10) != 0 {
		goto bL
	}
	g2 = g1
bM:
	wW = m.G1
	if wW == 0 {
		bH = aE
		bI = g2
		as = aG
		at = aD
		aH = bw
		au = ar
		goto h
	}
	ma = aE
	aL = g2
	mb = bw
bN:
	wX = m.G1
	if wX == 0 {
		goto bO
	}
	cx = ma
	d3 = aD
	d4 = mb
bP:
	w0 = m.G1
	if w0 == 0 {
		goto bQ
	}
	mf = aG
	mg = d3
bR:
	aQ = cx
	d6 = mf
	mh = mg
	bU = d4
	g5 = ar
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w2 = m.G1
	if w2 != 0 {
		goto bT
	}
	d7 = base.B2i32(bU&65536 == 0)
bU:
	w3 = m.G1
	if w3 == 0 {
		goto bV
	}
	g8 = d7
	bV = g5
bW:
	w4 = m.G1
	if base.B2i32(w4 == 0)|base.B2i32(e == 11) != 0 {
		goto bX
	}
	aR = g8
bY:
	xC = m.G1
	if xC == 0 {
		goto bZ
	}
	eb = d6
	bW = bU
b0:
	xF = m.G1
	if xF == 0 {
		goto b1
	}
	cy = eb
	ed = aR
	cz = bV
b2:
	xI = m.G1
	if base.B2i32(xI == 0)|base.B2i32(e == 12) != 0 {
		goto b3
	}
	ee = ed
b4:
	xL = m.G1
	if xL == 0 {
		goto b5
	}
	mx = ee
	my = bW
b6:
	ef = cy
	eg = mx
	bX = my
	eh = cz
k:
	if bX != 0 {
		goto b7
	}
	mz = aQ + 16
b8:
	xN = m.G1
	if xN != 0 {
		goto b9
	}
	mA = mz
ca:
	bY = ef
	hb = eg
	cA = bX
	bZ = eh
	ei = mA
B:
	xO = m.G1
	if xO == 0 {
		goto cb
	}
	mD = ei
	mE = hb
	mF = cA
cc:
	aM = mD
	aS = bY
	b0 = mE
	bC = mF
	aT = bZ
i:
	xQ = m.G1
	if base.B2i32(xQ == 0)|base.B2i32(e == 13) != 0 {
		goto cd
	}
	eq = b0
ce:
	yM = m.G1
	if base.B2i32(yM == 0)|base.B2i32(e == 14) != 0 {
		goto cf
	}
	er = eq
cg:
	yP = m.G1
	if yP == 0 {
		goto ch
	}
	hk = aM
	es = aL
	hl = bC
ci:
	yQ = m.G1
	if base.B2i32(yQ == 0)|base.B2i32(e == 15) != 0 {
		goto cj
	}
	mZ = es
ck:
	bH = hk
	bI = mZ
	as = aS
	at = er
	aH = hl
	au = aT
h:
	zn = m.G1
	if base.B2i32(zn == 0)|base.B2i32(e == 16) != 0 {
		goto cl
	}
	hw = bI
cm:
	zY = m.G1
	if zY == 0 {
		goto cn
	}
	ez = bH
	eA = an
co:
	z9 = m.G1
	if base.B2i32(z9 == 0)|base.B2i32(e == 17) != 0 {
		goto cp
	}
	no = eA
cq:
	AL = m.G1
	if AL == 0 {
		goto cr
	}
	be = ez
	ax = hw
	eD = no
cs:
	AN = m.G1
	if AN == 0 {
		goto ct
	}
	eG = eD
cu:
	AX = m.G1
	if base.B2i32(AX == 0)|base.B2i32(e == 18) != 0 {
		goto cv
	}
	nC = eG
cw:
	nD = nC
cx:
	Bu = m.G1
	if Bu == 0 {
		goto cy
	}
	cK = nD
cz:
	Bw = m.G1
	if cK != 0 {
		goto cA
	}
	nE = 1
cB:
	if nE != 0 {
		goto cC
	}
	eJ = cK
cD:
	BA = m.G1
	if base.B2i32(BA == 0)|base.B2i32(e == 20) != 0 {
		goto cE
	}
	E = aH
cF:
	BD = m.G1
	if BD == 0 {
		goto cG
	}
	cL = be
cH:
	BF = m.G1
	if cL != 0 {
		goto cI
	}
	nG = 1
cJ:
	if nG != 0 {
		goto cK
	}
	cM = cL
cL:
	BK = m.G1
	if BK == 0 {
		goto cM
	}
	cN = cM
	hU = eJ
	G = aj
cN:
	BN = m.G1
	if cN != 0 {
		goto cO
	}
	nM = 1
cP:
	if nM != 0 {
		goto cQ
	}
	cO = cN
cR:
	BS = m.G1
	if BS == 0 {
		goto cS
	}
	cP = cO
	hW = hU
	H = ah
cT:
	BV = m.G1
	if cP != 0 {
		goto cU
	}
	nS = 1
cV:
	if nS != 0 {
		goto cW
	}
	cQ = cP
cX:
	B0 = m.G1
	if B0 == 0 {
		goto cY
	}
	cR = cQ
	hY = hW
	I = af
cZ:
	B3 = m.G1
	if cR != 0 {
		goto c0
	}
	nY = 1
c1:
	if nY != 0 {
		goto c2
	}
	cS = cR
c3:
	B8 = m.G1
	if B8 == 0 {
		goto c4
	}
	cT = cS
	h0 = hY
	K = ae
c5:
	Cb = m.G1
	if cT != 0 {
		goto c6
	}
	n4 = 1
c7:
	if n4 != 0 {
		goto c8
	}
	cU = cT
c9:
	Cg = m.G1
	if Cg == 0 {
		goto da
	}
	cV = cU
	h2 = h0
	J = ad
db:
	Cj = m.G1
	if cV != 0 {
		goto dc
	}
	oa = 1
dd:
	if oa != 0 {
		goto de
	}
	cW = cV
df:
	Co = m.G1
	if Co == 0 {
		goto dg
	}
	cX = cW
	h4 = h2
	L = Y
dh:
	Cr = m.G1
	if cX != 0 {
		goto di
	}
	og = 1
dj:
	if og != 0 {
		goto dk
	}
	cY = cX
dl:
	Cw = m.G1
	if Cw == 0 {
		goto dm
	}
	cZ = cY
	h6 = h4
	N = W
dn:
	Cz = m.G1
	if cZ != 0 {
		goto do
	}
	om = 1
dp:
	if om != 0 {
		goto dq
	}
	c0 = cZ
dr:
	CE = m.G1
	if CE == 0 {
		goto ds
	}
	c1 = c0
	h8 = h6
	U = T
dt:
	CH = m.G1
	if c1 != 0 {
		goto du
	}
	os = 1
dv:
	if os != 0 {
		goto dw
	}
	b2 = c1
dx:
	CM = m.G1
	if CM == 0 {
		goto dy
	}
	ia = h8
	aF = Q
	V = R
dz:
	CO = m.G1
	if base.B2i32(CO == 0)|base.B2i32(e == 30) != 0 {
		goto dA
	}
	oA = ia
dB:
	CR = m.G1
	if CR == 0 {
		goto dC
	}
	oR = b2
	oS = ax
	oT = oA
	S = at
	aa = O
	ab = aF
	ac = P
dD:
	bf = F
	aN = oR
	oU = oS
	c2 = oT
	eM = as
	oV = X
	bg = au
	aV = Z
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Da = m.G1
	if Da == 0 {
		goto dF
	}
	ig = oU
	aO = oV
dG:
	Db = m.G1
	if Db == 0 {
		goto dH
	}
	eN = ig
	bh = eM
dI:
	De = m.G1
	if base.B2i32(De == 0)|base.B2i32(e == 31) != 0 {
		goto dJ
	}
	o2 = c2
dK:
	Dh = m.G1
	if Dh == 0 {
		goto dL
	}
	eO = o2
dM:
	Dj = m.G1
	if Dj == 0 {
		goto dN
	}
	o6 = bf
	ih = aN
	bJ = eN
	bK = eO
dO:
	Dk = m.G1
	if Dk == 0 {
		goto dP
	}
	ij = o6
	ik = ih
dQ:
	Dm = m.G1
	if base.B2i32(Dm == 0)|base.B2i32(e == 32) != 0 {
		goto dR
	}
dS:
	Do = m.G1
	if Do == 0 {
		goto dT
	}
	o8 = ij
	il = ik
dU:
	Dp = m.G1
	if Dp == 0 {
		goto dV
	}
	eP = o8
	c4 = aV
dW:
	Dt = m.G1
	if base.B2i32(Dt == 0)|base.B2i32(e == 33) != 0 {
		goto dX
	}
	bL = il
dY:
	Dw = m.G1
	if Dw != 0 {
		goto dZ
	}
	eQ = base.B2i32(bL == 2)
d0:
	Dx = m.G1
	if Dx == 0 {
		goto d1
	}
	io = eQ
	ip = bL
d2:
	DA = m.G1
	if base.B2i32(DA == 0)|base.B2i32(e == 34) != 0 {
		goto d3
	}
	pi = io
d4:
	iu = pi
	iv = ip
d5:
	D7 = m.G1
	if base.B2i32(D7 == 0)|base.B2i32(e == 35) != 0 {
		goto d6
	}
	pk = iu
d7:
	Ea = m.G1
	if Ea == 0 {
		goto d8
	}
	eT = pk
	iw = iv
	ix = bJ
	iy = bK
	iz = c4
d9:
	Eb = m.G1
	if base.B2i32(Eb == 0)|base.B2i32(e == 36) != 0 {
		goto ea
	}
eb:
	Ed = m.G1
	if Ed == 0 {
		goto ec
	}
	ak = eT
	ag = iw
	eU = ix
	ai = iy
	iA = bh
	al = iz
C:
	Ee = m.G1
	if Ee == 0 {
		goto ed
	}
	iG = eU
	bM = iA
	d = aO
	am = bg
ee:
	Eh = m.G1
	if Eh == 0 {
		goto ef
	}
	eX = iG
eg:
	Ei = m.G1
	if Ei == 0 {
		goto eh
	}
	e0 = eX
ei:
	Eu = m.G1
	if base.B2i32(Eu == 0)|base.B2i32(e == 37) != 0 {
		goto ej
	}
	iU = e0
ek:
	E6 = m.G1
	if E6 == 0 {
		av = iU
		aw = bM
		goto b
	}
	iV = iU
el:
	E7 = m.G1
	if base.B2i32(E7 == 0)|base.B2i32(e == 38) != 0 {
		goto em
	}
	i2 = iV
en:
	FI = m.G1
	if FI == 0 {
		av = i2
		aw = bM
		goto b
	}
	e5 = i2
eo:
	FJ = m.G1
	if FJ != 0 {
		goto ep
	}
	aX = base.B2i32(e5 != H)
eq:
	FK = m.G1
	if FK == 0 {
		goto er
	}
	e6 = e5
es:
	FL = m.G1
	if FL == 0 {
		goto et
	}
	e9 = e6
eu:
	FX = m.G1
	if base.B2i32(FX == 0)|base.B2i32(e == 39) != 0 {
		goto ev
	}
	jg = e9
ew:
	Gz = m.G1
	if base.B2i32(Gz == 0)|base.B2i32(e == 40) != 0 {
		goto ex
	}
	jh = jg
ey:
	GC = m.G1
	if GC == 0 {
		av = jh
		aw = aX
		goto b
	}
	ji = jh
ez:
	GD = m.G1
	if base.B2i32(GD == 0)|base.B2i32(e == 41) != 0 {
		goto eA
	}
	jp = ji
eB:
	Hh = m.G1
	if base.B2i32(Hh == 0)|base.B2i32(e == 42) != 0 {
		goto eC
	}
	jq = jp
eD:
	Hk = m.G1
	if Hk == 0 {
		av = jq
		aw = aX
		goto b
	}
	fe = jq
eE:
	Hl = m.G1
	if Hl != 0 {
		goto eF
	}
	b4 = base.B2i32(fe != I)
eG:
	Hm = m.G1
	if Hm == 0 {
		goto eH
	}
	ff = fe
eI:
	Hn = m.G1
	if Hn == 0 {
		goto eJ
	}
	fi = ff
eK:
	Hz = m.G1
	if base.B2i32(Hz == 0)|base.B2i32(e == 43) != 0 {
		goto eL
	}
	qk = fi
eM:
	jE = qk
eN:
	Ib = m.G1
	if base.B2i32(Ib == 0)|base.B2i32(e == 44) != 0 {
		goto eO
	}
	jF = jE
eP:
	Ie = m.G1
	if Ie == 0 {
		av = jF
		aw = b4
		goto b
	}
	fl = jF
eQ:
	If = m.G1
	if If != 0 {
		goto eR
	}
	b5 = base.B2i32(fl != K)
eS:
	Ig = m.G1
	if Ig == 0 {
		goto eT
	}
	fm = fl
eU:
	Ih = m.G1
	if Ih == 0 {
		goto eV
	}
	fp = fm
eW:
	It = m.G1
	if base.B2i32(It == 0)|base.B2i32(e == 45) != 0 {
		goto eX
	}
	qz = fp
eY:
	jT = qz
eZ:
	I5 = m.G1
	if base.B2i32(I5 == 0)|base.B2i32(e == 46) != 0 {
		goto e0
	}
	jU = jT
e1:
	I8 = m.G1
	if I8 == 0 {
		av = jU
		aw = b5
		goto b
	}
	dc = jU
e2:
	I9 = m.G1
	Ja = m.G1
	if Ja != 0 {
		goto e3
	}
	dd = base.B2i32(dc != J)
e4:
	if dd != 0 {
		goto e5
	}
	qA = 1
e6:
	if qA != 0 {
		goto e7
	}
	fA = dc
	qY = dd
e8:
	KC = m.G1
	if KC != 0 {
		goto e9
	}
	b6 = base.B2i32(fA != L)
fa:
	KD = m.G1
	if KD == 0 {
		goto fb
	}
	dg = fA
fc:
	KF = m.G1
	if dg != 0 {
		goto fd
	}
	qZ = 1
fe:
	if qZ != 0 {
		goto ff
	}
	rd = dg
	b7 = b6
fg:
	Lz = m.G1
	if Lz != 0 {
		goto fh
	}
	fF = base.B2i32(ag <= 0)
fi:
	LA = m.G1
	if LA == 0 {
		goto fj
	}
	dk = fF
fk:
	LC = m.G1
	if base.B2i32(LC == 0)|base.B2i32(e == 51) != 0 {
		goto fl
	}
fm:
	LE = m.G1
	if LE == 0 {
		av = dk
		aw = b7
		goto b
	}
	kv = dk
fn:
	LF = m.G1
	if base.B2i32(LF == 0)|base.B2i32(e == 52) != 0 {
		goto fo
	}
	kw = kv
fp:
	LI = m.G1
	if LI == 0 {
		av = kw
		aw = b7
		goto b
	}
	fG = kw
	re = b7
fq:
	LJ = m.G1
	if LJ != 0 {
		goto fr
	}
	a3 = base.B2i32(fG != N)
fs:
	LK = m.G1
	if LK == 0 {
		goto ft
	}
	dl = fG
fu:
	LM = m.G1
	if dl != 0 {
		goto fv
	}
	rf = 1
fw:
	if rf != 0 {
		goto fx
	}
	kz = dl
fy:
	LW = m.G1
	if base.B2i32(LW == 0)|base.B2i32(e == 55) != 0 {
		goto fz
	}
	dn = kz
fA:
	LZ = m.G1
	if LZ == 0 {
		goto fB
	}
	dp = a3
fC:
	Mi = m.G1
	if base.B2i32(Mi == 0)|base.B2i32(e == 56) != 0 {
		goto fD
	}
	kN = dn
fE:
	MU = m.G1
	if MU == 0 {
		av = kN
		aw = dp
		goto b
	}
	dq = kN
	ru = dp
fF:
	MV = m.G1
	MW = m.G1
	if MW != 0 {
		goto fG
	}
	bN = base.B2i32(dq != U)
fH:
	if bN != 0 {
		goto fI
	}
	rv = 1
fJ:
	if rv != 0 {
		goto fK
	}
	fL = dq
fL:
	M1 = m.G1
	if M1 == 0 {
		goto fM
	}
	kP = fL
fN:
	M2 = m.G1
	if base.B2i32(M2 == 0)|base.B2i32(e == 58) != 0 {
		goto fO
	}
	rx = kP
fP:
	av = rx
	aw = bN
b:
	M5 = m.G1
	if M5 == 0 {
		goto fQ
	}
	dr = av
	fM = aw
fR:
	M7 = m.G1
	if dr != 0 {
		goto fS
	}
	rC = 1
fT:
	if rC != 0 {
		goto fU
	}
	kQ = dr
fV:
	Nb = m.G1
	if Nb == 0 {
		goto fW
	}
	ds = ak
	fN = ag
	fO = kQ
	fP = ai
	fQ = fM
	fR = S
	fS = c
	fT = E
	fU = d
	fV = am
	fW = aa
	fX = al
	fY = J
	fZ = L
	f0 = N
	f1 = ab
	f2 = V
	f3 = G
	f4 = H
	f5 = I
	f6 = K
	f7 = U
	f8 = ac
l:
	Nc = m.G1
	if base.B2i32(Nc == 0)|base.B2i32(e == 60) != 0 {
		goto fX
	}
fY:
	Ne = m.G1
	if Ne == 0 {
		goto fZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	rF = m.G2
	rG = m.G2
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	*(*int32)(unsafe.Add(a, uint32(rF))) = rH - 96
	rI = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(rI)))
	rJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	rK = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	rL = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	rM = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	rN = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	rO = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	rP = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	rQ = *(*int32)(unsafe.Add(a, uint32(ap)+32))
	rR = *(*int32)(unsafe.Add(a, uint32(ap)+36))
	rS = *(*int32)(unsafe.Add(a, uint32(ap)+40))
	rT = *(*int32)(unsafe.Add(a, uint32(ap)+44))
	rU = *(*int32)(unsafe.Add(a, uint32(ap)+48))
	rV = *(*int32)(unsafe.Add(a, uint32(ap)+52))
	rW = *(*int32)(unsafe.Add(a, uint32(ap)+56))
	rX = *(*int32)(unsafe.Add(a, uint32(ap)+60))
	rY = *(*int32)(unsafe.Add(a, uint32(ap)+64))
	rZ = *(*int32)(unsafe.Add(a, uint32(ap)+68))
	r0 = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	r1 = *(*int32)(unsafe.Add(a, uint32(ap)+76))
	r2 = *(*int32)(unsafe.Add(a, uint32(ap)+80))
	r3 = *(*int32)(unsafe.Add(a, uint32(ap)+84))
	r4 = *(*int32)(unsafe.Add(a, uint32(ap)+88))
	r5 = *(*int32)(unsafe.Add(a, uint32(ap)+92))
	r6 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	F = rJ
	b8 = rK
	b9 = r6
	kR = rL
	bi = rM
	bj = rN
	bk = rO
	bl = rP
	bm = rQ
	kS = rR
	ar = rS
	O = rT
	ca = rU
	ad = rV
	Y = rW
	W = rX
	Q = rY
	R = rZ
	aj = r0
	ah = r1
	af = r2
	ae = r3
	T = r4
	P = r5
	goto a1
a:
	Nf = m.G2
	Ng = *(*int32)(unsafe.Add(a, uint32(Nf)))
	*(*int32)(unsafe.Add(a, uint32(Ng))) = D
	Nh = m.G2
	Ni = m.G2
	Nj = *(*int32)(unsafe.Add(a, uint32(Ni)))
	*(*int32)(unsafe.Add(a, uint32(Nh))) = Nj + 4
	Nk = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(Nk)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = f
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(aq)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(aq)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(aq)+36)) = ay
	*(*int32)(unsafe.Add(a, uint32(aq)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(aq)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(aq)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(aq)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(aq)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(aq)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(aq)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(aq)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(aq)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(aq)+76)) = y
	*(*int32)(unsafe.Add(a, uint32(aq)+80)) = z
	*(*int32)(unsafe.Add(a, uint32(aq)+84)) = A
	*(*int32)(unsafe.Add(a, uint32(aq)+88)) = B
	*(*int32)(unsafe.Add(a, uint32(aq)+92)) = C
	Nl = m.G2
	Nm = m.G2
	Nn = *(*int32)(unsafe.Add(a, uint32(Nm)))
	*(*int32)(unsafe.Add(a, uint32(Nl))) = Nn + 96
	m.StepsLeft = b
	return 0
a2:
	r8 = m.G2
	r9 = m.G2
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	*(*int32)(unsafe.Add(a, uint32(r8))) = sa - 4
	sb = m.G2
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	e = sd
	goto a3
a4:
	sf = m.G0
	kT = sf - 80
	m.G0 = kT
	bO = base.B2i32(F == 0)
	ay = kT
	goto a5
a6:
	if bO != 0 {
		ds = F
		fN = b8
		fO = b9
		fP = bO
		fQ = bi
		fR = bj
		fS = bk
		fT = bl
		fU = bm
		fV = ar
		fW = O
		fX = ca
		fY = ad
		fZ = Y
		f0 = W
		f1 = Q
		f2 = R
		f3 = aj
		f4 = ah
		f5 = af
		f6 = ae
		f7 = T
		f8 = P
		goto l
	}
	if F&3 != 0 {
		ds = F
		fN = b8
		fO = b9
		fP = bO
		fQ = bi
		fR = bj
		fS = bk
		fT = bl
		fU = bm
		fV = ar
		fW = O
		fX = ca
		fY = ad
		fZ = Y
		f0 = W
		f1 = Q
		f2 = R
		f3 = aj
		f4 = ah
		f5 = af
		f6 = ae
		f7 = T
		f8 = P
		goto l
	}
	sh = *(*int32)(unsafe.Add(a, uint32(F)))
	if sh&31 != 12 {
		ds = F
		fN = b8
		fO = b9
		fP = bO
		fQ = bi
		fR = bj
		fS = bk
		fT = bl
		fU = bm
		fV = ar
		fW = O
		fX = ca
		fY = ad
		fZ = Y
		f0 = W
		f1 = Q
		f2 = R
		f3 = aj
		f4 = ah
		f5 = af
		f6 = ae
		f7 = T
		f8 = P
		goto l
	}
	kU = *(*int32)(unsafe.Add(a, uint32(F+16)))
	kV = kU & -2
	f9 = kV
	dt = kU
	du = kV
	goto a7
a8:
	cb = f9
f0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kW = base.B2i32(cb == 18068064)
	if cb == 18068064 {
		gd = cb
		kY = kW
		goto bd
	}
	ga = *(*int32)(unsafe.Add(a, uint32(cb+52)))
	if ga != 0 {
		cb = ga
		goto f0
	}
	gb = ga
	gc = kW
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn3988(m, du, 18068064)
	a = m.M
	b = m.StepsLeft
	sk = m.G1
	if sk == 1 {
		f = F
		g = gb
		h = dt
		i = du
		j = bi
		k = bj
		l = bk
		n = bl
		o = bm
		p = ar
		q = O
		r = gc
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 0
		goto a
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	ge = F + 20
	if dt&1 == 0 {
		goto f1
	}
	kZ = ge
f2:
	if F == 0 {
		goto D
	}
	if F&3 != 0 {
		goto D
	}
	cc = F + 4
j:
	dv = *(*int32)(unsafe.Add(a, uint32(cc)))
	if dv == 0 {
		goto f3
	}
	so = int32(*(*uint16)(unsafe.Add(a, uint32(dv))))
	if so&8220 != 0 {
		goto f4
	}
	k2 = dv
f5:
	k3 = k2
f6:
	*(*int32)(unsafe.Add(a, uint32(ay)+64)) = k3
	dw = ay - -64
	an = kZ
	Z = ge
	goto bf
f1:
	sn = *(*int32)(unsafe.Add(a, uint32(ge)))
	kZ = sn
	goto f2
D:
	switch F {
	case 0:
		cc = 18731348
		goto j
	default:
	case 2:
		goto f7
	case 6:
		goto f8
	}
	if F&1 != 0 {
		goto f9
	}
	k0 = 18732892
ga:
	cc = k0
	goto j
f8:
	cc = 18731344
	goto j
f7:
	cc = 18731340
	goto j
f9:
	k0 = 18731276
	goto ga
f3:
	k3 = 0
	goto f6
f4:
	k1 = dv
gb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = *(*int32)(unsafe.Add(a, uint32(k1+20)))
	sp = int32(*(*uint16)(unsafe.Add(a, uint32(gf))))
	if sp&8220 != 0 {
		k1 = gf
		goto gb
	}
	k2 = gf
	goto f5
bg:
	dx = 0
	sr = m.G1
	if sr == 2 {
		goto gc
	}
	gg = 16992103
	dy = dw
	k4 = dx
	gh = dx
	k5 = dx
gd:
	sB = m.G1
	if sB == 2 {
		goto ge
	}
	gi = dx
gf:
	sI = m.G1
	if sI == 0 {
		goto gg
	}
	gk = k4
	gl = k5
gh:
	sJ = m.G1
	k7 = 0
	if base.B2i32(sJ == k7)|base.B2i32(gi == k7) != 0 {
		goto gi
	}
	bP = gk
gj:
	sM = m.G1
	if sM == 0 {
		goto gk
	}
	gm = gh
gl:
	sP = m.G1
	if base.B2i32(sP == 0)|base.B2i32(gi == 1) != 0 {
		goto gm
	}
gn:
	sR = m.G1
	if sR == 0 {
		goto gp
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	lf = 1
	s1 = m.G1
	if s1 == lf {
		f = F
		g = gd
		h = dw
		i = an
		j = bi
		k = bj
		l = bk
		n = bl
		o = bm
		p = ar
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = lf
		goto a
	}
	c = le
	goto bh
gc:
	ss = m.G2
	st = m.G2
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	*(*int32)(unsafe.Add(a, uint32(ss))) = su - 20
	sv = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(sv)))
	sw = *(*int32)(unsafe.Add(a, uint32(cd)))
	sx = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	sy = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	sz = *(*int32)(unsafe.Add(a, uint32(cd)+16))
	sA = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	gg = sw
	dy = sA
	k4 = sx
	gh = sy
	k5 = sz
	goto gd
F:
	sS = m.G2
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	*(*int32)(unsafe.Add(a, uint32(sT))) = ld
	sU = m.G2
	sV = m.G2
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	*(*int32)(unsafe.Add(a, uint32(sU))) = sW + 4
	sX = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(sX)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = gg
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = dy
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = lb
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = lc
	*(*int32)(unsafe.Add(a, uint32(ce)+16)) = gl
	sY = m.G2
	sZ = m.G2
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	*(*int32)(unsafe.Add(a, uint32(sY))) = s0 + 20
	le = 0
	goto E
ge:
	sC = m.G2
	sD = m.G2
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	*(*int32)(unsafe.Add(a, uint32(sC))) = sE - 4
	sF = m.G2
	sG = *(*int32)(unsafe.Add(a, uint32(sF)))
	sH = *(*int32)(unsafe.Add(a, uint32(sG)))
	gi = sH
	goto gf
gg:
	k6 = m.G0
	gj = k6 - 16
	m.G0 = gj
	*(*int32)(unsafe.Add(a, uint32(gj)+12)) = dy
	gk = k6
	gl = gj
	goto gh
gi:
	m.StepsLeft = b - 1
	sK = Fn7527(m, 120)
	a = m.M
	b = m.StepsLeft
	sL = m.G1
	if sL == 1 {
		lb = gk
		lc = gh
		ld = 0
		goto F
	}
	bP = sK
	goto gj
gk:
	k8 = bP + 16
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+1)))
	if sN&32 != 0 {
		goto gq
	}
	k9 = k8
gr:
	gm = k9
	goto gl
gq:
	sO = *(*int32)(unsafe.Add(a, uint32(k8)))
	k9 = sO
	goto gr
gm:
	m.StepsLeft = b - 1
	Fn7414(m, bP, gm, gg, dy)
	a = m.M
	b = m.StepsLeft
	la = 1
	sQ = m.G1
	if sQ == la {
		lb = bP
		lc = gm
		ld = la
		goto F
	}
	goto gn
gp:
	m.G0 = gl + 16
	le = bP
	goto E
bi:
	lg = *(*int32)(unsafe.Add(a, uint32(an+8)))
	if lg == 0 {
		goto gs
	}
	a5 = lg
gt:
	if a5 == 0 {
		dz = a5
		goto m
	}
	if a5&3 != 0 {
		dz = a5
		goto m
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if s4&31 != 28 {
		dz = a5
		goto m
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	dz = s5
m:
	lh = an + 16
	s6 = *(*int32)(unsafe.Add(a, uint32(lh)))
	gn = *(*int32)(unsafe.Add(a, uint32(s6+8)))
	s7 = int32(*(*uint8)(unsafe.Add(a, uint32(gn))))
	if s7&15 == 6 {
		goto gu
	}
	gp = *(*int32)(unsafe.Add(a, uint32(lh)))
	li = *(*int32)(unsafe.Add(a, uint32(gp+4)))
	if li != 0 {
		a6 = li
		lj = gp
		goto gv
	}
	gq = gp
gw:
	s9 = *(*int32)(unsafe.Add(a, uint32(gq+16)))
	a6 = s9
	lj = gq
gv:
	if a6 == 0 {
		dA = a6
		goto n
	}
	if a6&3 != 0 {
		dA = a6
		goto n
	}
	ta = *(*int32)(unsafe.Add(a, uint32(a6)))
	if ta&31 != 28 {
		dA = a6
		goto n
	}
	tb = *(*int32)(unsafe.Add(a, uint32(a6+4)))
	dA = tb
n:
	lk = *(*int32)(unsafe.Add(a, uint32(an)))
	gr = dz
	aP = dA
	a7 = base.B2i32(lk != 10)
	gs = lk
	cf = lj
	X = gn
	goto bj
gs:
	s3 = *(*int32)(unsafe.Add(a, uint32(an+4)))
	a5 = s3
	goto gt
gu:
	s8 = *(*int32)(unsafe.Add(a, uint32(gn+8)))
	gq = s8
	goto gw
bk:
	if a7 != 0 {
		cm = gr
		gH = aP
		aD = gs
		cn = cf
		goto bu
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(an+12)))
	td = base.B2i32(a8 == 0)
	if a8 == 0 {
		dB = a8
		dC = td
		goto o
	}
	ll = a8 & 3
	if ll != 0 {
		dB = a8
		dC = ll
		goto o
	}
	lm = *(*int32)(unsafe.Add(a, uint32(a8)))
	ln = base.B2i32(lm&31 != 28)
	if lm&31 != 28 {
		dB = a8
		dC = ln
		goto o
	}
	te = *(*int32)(unsafe.Add(a, uint32(a8+4)))
	dB = te
	dC = ln
o:
	bn = dB
	gt = dC
	goto bl
bm:
	gu = 0
	tg = m.G1
	if tg == 2 {
		goto gx
	}
	dD = bn
	dE = gu
	cg = gu
gy:
	to = m.G1
	if to == 2 {
		goto gz
	}
	a9 = gu
gA:
	tv = m.G1
	lo = 0
	if base.B2i32(tv == lo)|base.B2i32(a9 == lo) != 0 {
		goto gB
	}
	dF = dD
gC:
	ty = m.G1
	if base.B2i32(ty == 0)|base.B2i32(a9 == 1) != 0 {
		goto gD
	}
	az = dF
gE:
	tB = m.G1
	if tB == 0 {
		goto gF
	}
	ch = dE
gG:
	tD = m.G1
	if ch != 0 {
		goto gH
	}
	lq = 1
gI:
	if lq != 0 {
		goto gJ
	}
	bQ = ch
gK:
	tH = m.G1
	if tH == 0 {
		goto gL
	}
	gx = cg
gM:
	tJ = m.G1
	if tJ|gx == 0 {
		goto gN
	}
	dG = gx
gO:
	tK = m.G1
	if base.B2i32(tK == 0)|base.B2i32(a9 == 3) != 0 {
		goto gP
	}
	dH = bQ
gQ:
	tN = m.G1
	if tN == 0 {
		goto gR
	}
	ci = dH
	gy = dG
gS:
	tO = m.G1
	if base.B2i32(tO == 0)|base.B2i32(a9 == 4) != 0 {
		goto gT
	}
	cj = gy
gU:
	tR = m.G1
	if tR == 0 {
		goto gV
	}
	gz = ci
gW:
	tT = m.G1
	if base.B2i32(tT == 0)|base.B2i32(a9 == 5) != 0 {
		goto gX
	}
	gA = gz
gY:
	tW = m.G1
	if gA != 0 {
		goto gZ
	}
	lu = 1
g0:
	if lu == 0 {
		dI = az
		goto p
	}
	lv = gA
	lw = cj
g1:
	tX = m.G1
	if base.B2i32(tX == 0)|base.B2i32(a9 == 6) != 0 {
		goto g2
	}
	lx = az
g3:
	dI = lx
p:
	t0 = m.G1
	if t0 == 0 {
		goto g4
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ua = m.G1
	if ua == 1 {
		f = F
		g = bn
		h = aP
		i = an
		j = a7
		k = gt
		l = c
		n = cf
		o = X
		p = ar
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 2
		goto a
	}
	dJ = ly
	goto bn
gx:
	th = m.G2
	ti = m.G2
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	*(*int32)(unsafe.Add(a, uint32(th))) = tj - 12
	tk = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(tk)))
	tl = *(*int32)(unsafe.Add(a, uint32(gv)))
	tm = *(*int32)(unsafe.Add(a, uint32(gv)+8))
	tn = *(*int32)(unsafe.Add(a, uint32(gv)+4))
	dD = tl
	dE = tn
	cg = tm
	goto gy
d:
	t1 = m.G2
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)))
	*(*int32)(unsafe.Add(a, uint32(t2))) = br
	t3 = m.G2
	t4 = m.G2
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)))
	*(*int32)(unsafe.Add(a, uint32(t3))) = t5 + 4
	t6 = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(t6)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = bo
	*(*int32)(unsafe.Add(a, uint32(gB)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(gB)+8)) = bq
	t7 = m.G2
	t8 = m.G2
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	*(*int32)(unsafe.Add(a, uint32(t7))) = t9 + 12
	ly = 0
	goto G
gz:
	tp = m.G2
	tq = m.G2
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	*(*int32)(unsafe.Add(a, uint32(tp))) = tr - 4
	ts = m.G2
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	a9 = tu
	goto gA
gB:
	gw = 0
	m.StepsLeft = b - 1
	tw = Fn8681(m, dD, 2865, gw, gw)
	a = m.M
	b = m.StepsLeft
	tx = m.G1
	if tx == 1 {
		bo = dD
		bp = dE
		bq = cg
		br = gw
		goto d
	}
	dF = tw
	goto gC
gD:
	m.StepsLeft = b - 1
	tz = Fn7555(m, dF)
	a = m.M
	b = m.StepsLeft
	lp = 1
	tA = m.G1
	if tA == lp {
		bo = dF
		bp = dE
		bq = cg
		br = lp
		goto d
	}
	az = tz
	goto gE
gF:
	m.StepsLeft = b - 1
	tC = Fn3590(m)
	a = m.M
	b = m.StepsLeft
	ch = tC
	goto gG
gH:
	lq = tD
	goto gI
gJ:
	tE = m.G1
	if base.B2i32(tE == 0)|base.B2i32(a9 == 2) != 0 {
		goto g5
	}
	lr = ch
g6:
	bQ = lr
	goto gK
g5:
	m.StepsLeft = b - 1
	tF = Fn3586(m)
	a = m.M
	b = m.StepsLeft
	tG = m.G1
	if tG == 1 {
		bo = az
		bp = ch
		bq = cg
		br = 2
		goto d
	}
	lr = tF
	goto g6
gL:
	tI = *(*int32)(unsafe.Add(a, uint32(bQ+12)))
	gx = base.B2i32(tI != 1)
	goto gM
gN:
	m.StepsLeft = b - 1
	ls = Fn3534(m, bQ)
	a = m.M
	b = m.StepsLeft
	lt = base.B2i32(ls == 0)
	if ls == 0 {
		ci = bQ
		gy = lt
		goto gS
	}
	dG = lt
	goto gO
gP:
	m.StepsLeft = b - 1
	tL = Fn7511(m, az)
	a = m.M
	b = m.StepsLeft
	tM = m.G1
	if tM == 1 {
		bo = az
		bp = bQ
		bq = dG
		br = 3
		goto d
	}
	dH = tL
	goto gQ
gR:
	if dH == 0 {
		lv = dH
		lw = dG
		goto g1
	}
	dI = az
	goto p
gT:
	m.StepsLeft = b - 1
	tP = Fn3539(m, az)
	a = m.M
	b = m.StepsLeft
	tQ = m.G1
	if tQ == 1 {
		bo = az
		bp = ci
		bq = gy
		br = 4
		goto d
	}
	cj = tP
	goto gU
gV:
	tS = base.B2i32(ci == cj)
	if ci == cj {
		dI = az
		goto p
	}
	gz = tS
	goto gW
gX:
	m.StepsLeft = b - 1
	tU = Fn7511(m, az)
	a = m.M
	b = m.StepsLeft
	tV = m.G1
	if tV == 1 {
		bo = az
		bp = gz
		bq = cj
		br = 5
		goto d
	}
	gA = tU
	goto gY
gZ:
	lu = tW
	goto g0
g2:
	m.StepsLeft = b - 1
	tY = Fn7628(m, az)
	a = m.M
	b = m.StepsLeft
	tZ = m.G1
	if tZ == 1 {
		bo = az
		bp = lv
		bq = lw
		br = 6
		goto d
	}
	lx = tY
	goto g3
g4:
	ly = dI
	goto G
bo:
	m.StepsLeft = b - 1
	uc = Fn7602(m, c, dJ)
	a = m.M
	b = m.StepsLeft
	ud = m.G1
	if ud == 1 {
		f = F
		g = bn
		h = aP
		i = an
		j = a7
		k = dJ
		l = c
		n = cf
		o = X
		p = ar
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 3
		goto a
	}
	ck = uc
	goto bp
bq:
	lz = 16979194
	lA = base.B2i32(bn == aP)
	if bn == aP {
		bH = lA
		bI = aP
		as = a7
		at = ck
		aH = lz
		au = ar
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+32)) = aP
	dK = lA
	dL = ay + 32
	dM = lz
	goto br
bs:
	lB = 0
	ug = m.G1
	if ug == 2 {
		goto g7
	}
	gC = c
	gD = 16975004
	cl = dL
	lC = lB
g8:
	up = m.G1
	if up == 2 {
		goto g9
	}
	lD = lB
ha:
	uw = m.G1
	if uw == 0 {
		goto hb
	}
	gF = lC
hc:
	uy = m.G1
	lE = 0
	if base.B2i32(uy == lE)|base.B2i32(lD == lE) != 0 {
		goto hd
	}
	lF = cl
he:
	uB = m.G1
	if uB == 0 {
		goto hf
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	uL = m.G1
	if uL == 1 {
		f = F
		g = dK
		h = dL
		i = an
		j = a7
		k = ck
		l = c
		n = dM
		o = X
		p = ar
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 4
		goto a
	}
	gG = lG
	goto bt
g7:
	uh = m.G2
	ui = m.G2
	uj = *(*int32)(unsafe.Add(a, uint32(ui)))
	*(*int32)(unsafe.Add(a, uint32(uh))) = uj - 16
	uk = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(uk)))
	ul = *(*int32)(unsafe.Add(a, uint32(dN)))
	um = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	un = *(*int32)(unsafe.Add(a, uint32(dN)+8))
	uo = *(*int32)(unsafe.Add(a, uint32(dN)+12))
	gC = ul
	gD = um
	cl = un
	lC = uo
	goto g8
hg:
	uC = m.G2
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	*(*int32)(unsafe.Add(a, uint32(uD))) = 0
	uE = m.G2
	uF = m.G2
	uG = *(*int32)(unsafe.Add(a, uint32(uF)))
	*(*int32)(unsafe.Add(a, uint32(uE))) = uG + 4
	uH = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(uH)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = gC
	*(*int32)(unsafe.Add(a, uint32(dO)+4)) = gD
	*(*int32)(unsafe.Add(a, uint32(dO)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(dO)+12)) = gF
	uI = m.G2
	uJ = m.G2
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	*(*int32)(unsafe.Add(a, uint32(uI))) = uK + 16
	lG = 0
	goto H
g9:
	uq = m.G2
	ur = m.G2
	us = *(*int32)(unsafe.Add(a, uint32(ur)))
	*(*int32)(unsafe.Add(a, uint32(uq))) = us - 4
	ut = m.G2
	uu = *(*int32)(unsafe.Add(a, uint32(ut)))
	uv = *(*int32)(unsafe.Add(a, uint32(uu)))
	lD = uv
	goto ha
hb:
	ux = m.G0
	gE = ux - 16
	m.G0 = gE
	*(*int32)(unsafe.Add(a, uint32(gE)+12)) = cl
	gF = gE
	goto hc
hd:
	m.StepsLeft = b - 1
	uz = Fn7409(m, gC, gD, cl)
	a = m.M
	b = m.StepsLeft
	uA = m.G1
	if uA == 1 {
		goto hg
	}
	lF = uz
	goto he
hf:
	m.G0 = gF + 16
	lG = lF
	goto H
bv:
	uO = *(*int32)(unsafe.Add(a, uint32(cm)))
	aG = base.B2i32(uO&8223 != 8194)
	goto bw
bx:
	if aG != 0 {
		ma = cm
		aL = gH
		mb = cn
		goto bN
	}
	lH = cm + 68
	uQ = *(*int32)(unsafe.Add(a, uint32(lH)))
	aE = uQ
	gI = lH
	goto by
bz:
	gJ = 0
	uS = m.G1
	if uS == 2 {
		goto hh
	}
	dP = aD
	dQ = gJ
	co = gJ
hi:
	u0 = m.G1
	if u0 == 2 {
		goto hj
	}
	ba = gJ
hk:
	u7 = m.G1
	lI = 0
	if base.B2i32(u7 == lI)|base.B2i32(ba == lI) != 0 {
		goto hl
	}
	dR = dP
hm:
	va = m.G1
	if base.B2i32(va == 0)|base.B2i32(ba == 1) != 0 {
		goto hn
	}
	aA = dR
ho:
	vd = m.G1
	if vd == 0 {
		goto hp
	}
	cp = dQ
hq:
	vf = m.G1
	if cp != 0 {
		goto hr
	}
	lK = 1
hs:
	if lK != 0 {
		goto ht
	}
	bR = cp
hu:
	vj = m.G1
	if vj == 0 {
		goto hv
	}
	gM = co
hw:
	vl = m.G1
	if vl|gM == 0 {
		goto hx
	}
	dS = gM
hy:
	vm = m.G1
	if base.B2i32(vm == 0)|base.B2i32(ba == 3) != 0 {
		goto hz
	}
	dT = bR
hA:
	vp = m.G1
	if vp == 0 {
		goto hB
	}
	cq = dT
	gN = dS
hC:
	vq = m.G1
	if base.B2i32(vq == 0)|base.B2i32(ba == 4) != 0 {
		goto hD
	}
	cr = gN
hE:
	vt = m.G1
	if vt == 0 {
		goto hF
	}
	gO = cq
hG:
	vv = m.G1
	if base.B2i32(vv == 0)|base.B2i32(ba == 5) != 0 {
		goto hH
	}
	gP = gO
hI:
	vy = m.G1
	if gP != 0 {
		goto hJ
	}
	lO = 1
hK:
	if lO == 0 {
		dU = aA
		goto q
	}
	lP = gP
	lQ = cr
hL:
	vz = m.G1
	if base.B2i32(vz == 0)|base.B2i32(ba == 6) != 0 {
		goto hM
	}
	lR = aA
hN:
	dU = lR
q:
	vC = m.G1
	if vC == 0 {
		goto hO
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	vM = m.G1
	if vM == 1 {
		f = F
		g = aE
		h = gI
		i = an
		j = aG
		k = aD
		l = c
		n = cn
		o = X
		p = ar
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 5
		goto a
	}
	dV = lS
	goto bA
hh:
	uT = m.G2
	uU = m.G2
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	*(*int32)(unsafe.Add(a, uint32(uT))) = uV - 12
	uW = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(uW)))
	uX = *(*int32)(unsafe.Add(a, uint32(gK)))
	uY = *(*int32)(unsafe.Add(a, uint32(gK)+8))
	uZ = *(*int32)(unsafe.Add(a, uint32(gK)+4))
	dP = uX
	dQ = uZ
	co = uY
	goto hi
e:
	vD = m.G2
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	*(*int32)(unsafe.Add(a, uint32(vE))) = bv
	vF = m.G2
	vG = m.G2
	vH = *(*int32)(unsafe.Add(a, uint32(vG)))
	*(*int32)(unsafe.Add(a, uint32(vF))) = vH + 4
	vI = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(vI)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = bs
	*(*int32)(unsafe.Add(a, uint32(gQ)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(gQ)+8)) = bu
	vJ = m.G2
	vK = m.G2
	vL = *(*int32)(unsafe.Add(a, uint32(vK)))
	*(*int32)(unsafe.Add(a, uint32(vJ))) = vL + 12
	lS = 0
	goto I
hj:
	u1 = m.G2
	u2 = m.G2
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	*(*int32)(unsafe.Add(a, uint32(u1))) = u3 - 4
	u4 = m.G2
	u5 = *(*int32)(unsafe.Add(a, uint32(u4)))
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	ba = u6
	goto hk
hl:
	gL = 0
	m.StepsLeft = b - 1
	u8 = Fn8681(m, dP, 2865, gL, gL)
	a = m.M
	b = m.StepsLeft
	u9 = m.G1
	if u9 == 1 {
		bs = dP
		bt = dQ
		bu = co
		bv = gL
		goto e
	}
	dR = u8
	goto hm
hn:
	m.StepsLeft = b - 1
	vb = Fn7555(m, dR)
	a = m.M
	b = m.StepsLeft
	lJ = 1
	vc = m.G1
	if vc == lJ {
		bs = dR
		bt = dQ
		bu = co
		bv = lJ
		goto e
	}
	aA = vb
	goto ho
hp:
	m.StepsLeft = b - 1
	ve = Fn3590(m)
	a = m.M
	b = m.StepsLeft
	cp = ve
	goto hq
hr:
	lK = vf
	goto hs
ht:
	vg = m.G1
	if base.B2i32(vg == 0)|base.B2i32(ba == 2) != 0 {
		goto hP
	}
	lL = cp
hQ:
	bR = lL
	goto hu
hP:
	m.StepsLeft = b - 1
	vh = Fn3586(m)
	a = m.M
	b = m.StepsLeft
	vi = m.G1
	if vi == 1 {
		bs = aA
		bt = cp
		bu = co
		bv = 2
		goto e
	}
	lL = vh
	goto hQ
hv:
	vk = *(*int32)(unsafe.Add(a, uint32(bR+12)))
	gM = base.B2i32(vk != 1)
	goto hw
hx:
	m.StepsLeft = b - 1
	lM = Fn3534(m, bR)
	a = m.M
	b = m.StepsLeft
	lN = base.B2i32(lM == 0)
	if lM == 0 {
		cq = bR
		gN = lN
		goto hC
	}
	dS = lN
	goto hy
hz:
	m.StepsLeft = b - 1
	vn = Fn7511(m, aA)
	a = m.M
	b = m.StepsLeft
	vo = m.G1
	if vo == 1 {
		bs = aA
		bt = bR
		bu = dS
		bv = 3
		goto e
	}
	dT = vn
	goto hA
hB:
	if dT == 0 {
		lP = dT
		lQ = dS
		goto hL
	}
	dU = aA
	goto q
hD:
	m.StepsLeft = b - 1
	vr = Fn3539(m, aA)
	a = m.M
	b = m.StepsLeft
	vs = m.G1
	if vs == 1 {
		bs = aA
		bt = cq
		bu = gN
		bv = 4
		goto e
	}
	cr = vr
	goto hE
hF:
	vu = base.B2i32(cq == cr)
	if cq == cr {
		dU = aA
		goto q
	}
	gO = vu
	goto hG
hH:
	m.StepsLeft = b - 1
	vw = Fn7511(m, aA)
	a = m.M
	b = m.StepsLeft
	vx = m.G1
	if vx == 1 {
		bs = aA
		bt = gO
		bu = cr
		bv = 5
		goto e
	}
	gP = vw
	goto hI
hJ:
	lO = vy
	goto hK
hM:
	m.StepsLeft = b - 1
	vA = Fn7628(m, aA)
	a = m.M
	b = m.StepsLeft
	vB = m.G1
	if vB == 1 {
		bs = aA
		bt = lP
		bu = lQ
		bv = 6
		goto e
	}
	lR = vA
	goto hN
hO:
	lS = dU
	goto I
bB:
	m.StepsLeft = b - 1
	vO = Fn7602(m, c, dV)
	a = m.M
	b = m.StepsLeft
	vP = m.G1
	if vP == 1 {
		f = F
		g = aE
		h = dV
		i = an
		j = aG
		k = aD
		l = c
		n = cn
		o = X
		p = ar
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 6
		goto a
	}
	lT = vO
	goto bC
bD:
	lU = 16956827
	lV = base.B2i32(aE == aD)
	if aE == aD {
		bH = aE
		bI = lV
		as = aG
		at = aD
		aH = lU
		au = ar
		goto h
	}
	gR = lV
	bw = lU
	goto bE
bF:
	lW = 1
	m.StepsLeft = b - 1
	vS = Fn7534(m, c, 16975099, lW)
	a = m.M
	b = m.StepsLeft
	vT = m.G1
	if vT == lW {
		f = F
		g = aE
		h = gR
		i = an
		j = aG
		k = aD
		l = c
		n = bw
		o = X
		p = ar
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 7
		goto a
	}
	gS = vS
	goto bG
bH:
	gT = 0
	vV = m.G1
	if vV == 2 {
		goto hR
	}
	dW = aE
	dX = gT
	cs = gT
hS:
	v3 = m.G1
	if v3 == 2 {
		goto hT
	}
	bb = gT
hU:
	wa = m.G1
	lX = 0
	if base.B2i32(wa == lX)|base.B2i32(bb == lX) != 0 {
		goto hV
	}
	dY = dW
hW:
	wd = m.G1
	if base.B2i32(wd == 0)|base.B2i32(bb == 1) != 0 {
		goto hX
	}
	aB = dY
hY:
	wg = m.G1
	if wg == 0 {
		goto hZ
	}
	ct = dX
h0:
	wi = m.G1
	if ct != 0 {
		goto h1
	}
	lZ = 1
h2:
	if lZ != 0 {
		goto h3
	}
	bS = ct
h4:
	wm = m.G1
	if wm == 0 {
		goto h5
	}
	gW = cs
h6:
	wo = m.G1
	if wo|gW == 0 {
		goto h7
	}
	dZ = gW
h8:
	wp = m.G1
	if base.B2i32(wp == 0)|base.B2i32(bb == 3) != 0 {
		goto h9
	}
	d0 = bS
ia:
	ws = m.G1
	if ws == 0 {
		goto ib
	}
	cu = d0
	gX = dZ
ic:
	wt = m.G1
	if base.B2i32(wt == 0)|base.B2i32(bb == 4) != 0 {
		goto id
	}
	cv = gX
ie:
	ww = m.G1
	if ww == 0 {
		goto ig
	}
	gY = cu
ih:
	wy = m.G1
	if base.B2i32(wy == 0)|base.B2i32(bb == 5) != 0 {
		goto ii
	}
	gZ = gY
ij:
	wB = m.G1
	if gZ != 0 {
		goto ik
	}
	l4 = 1
il:
	if l4 == 0 {
		d1 = aB
		goto r
	}
	l5 = gZ
	l6 = cv
im:
	wC = m.G1
	if base.B2i32(wC == 0)|base.B2i32(bb == 6) != 0 {
		goto in
	}
	l7 = aB
io:
	d1 = l7
r:
	wF = m.G1
	if wF == 0 {
		goto ip
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	wP = m.G1
	if wP == 1 {
		f = F
		g = aE
		h = gS
		i = an
		j = aG
		k = aD
		l = c
		n = bw
		o = X
		p = ar
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 8
		goto a
	}
	d2 = l8
	goto bI
hR:
	vW = m.G2
	vX = m.G2
	vY = *(*int32)(unsafe.Add(a, uint32(vX)))
	*(*int32)(unsafe.Add(a, uint32(vW))) = vY - 12
	vZ = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(vZ)))
	v0 = *(*int32)(unsafe.Add(a, uint32(gU)))
	v1 = *(*int32)(unsafe.Add(a, uint32(gU)+8))
	v2 = *(*int32)(unsafe.Add(a, uint32(gU)+4))
	dW = v0
	dX = v2
	cs = v1
	goto hS
f:
	wG = m.G2
	wH = *(*int32)(unsafe.Add(a, uint32(wG)))
	*(*int32)(unsafe.Add(a, uint32(wH))) = bA
	wI = m.G2
	wJ = m.G2
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	*(*int32)(unsafe.Add(a, uint32(wI))) = wK + 4
	wL = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(wL)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = bx
	*(*int32)(unsafe.Add(a, uint32(g0)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(g0)+8)) = bz
	wM = m.G2
	wN = m.G2
	wO = *(*int32)(unsafe.Add(a, uint32(wN)))
	*(*int32)(unsafe.Add(a, uint32(wM))) = wO + 12
	l8 = 0
	goto J
hT:
	v4 = m.G2
	v5 = m.G2
	v6 = *(*int32)(unsafe.Add(a, uint32(v5)))
	*(*int32)(unsafe.Add(a, uint32(v4))) = v6 - 4
	v7 = m.G2
	v8 = *(*int32)(unsafe.Add(a, uint32(v7)))
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	bb = v9
	goto hU
hV:
	gV = 0
	m.StepsLeft = b - 1
	wb = Fn8681(m, dW, 2865, gV, gV)
	a = m.M
	b = m.StepsLeft
	wc = m.G1
	if wc == 1 {
		bx = dW
		by = dX
		bz = cs
		bA = gV
		goto f
	}
	dY = wb
	goto hW
hX:
	m.StepsLeft = b - 1
	we = Fn7555(m, dY)
	a = m.M
	b = m.StepsLeft
	lY = 1
	wf = m.G1
	if wf == lY {
		bx = dY
		by = dX
		bz = cs
		bA = lY
		goto f
	}
	aB = we
	goto hY
hZ:
	m.StepsLeft = b - 1
	wh = Fn3590(m)
	a = m.M
	b = m.StepsLeft
	ct = wh
	goto h0
h1:
	lZ = wi
	goto h2
h3:
	wj = m.G1
	if base.B2i32(wj == 0)|base.B2i32(bb == 2) != 0 {
		goto iq
	}
	l1 = ct
ir:
	bS = l1
	goto h4
iq:
	m.StepsLeft = b - 1
	wk = Fn3586(m)
	a = m.M
	b = m.StepsLeft
	wl = m.G1
	if wl == 1 {
		bx = aB
		by = ct
		bz = cs
		bA = 2
		goto f
	}
	l1 = wk
	goto ir
h5:
	wn = *(*int32)(unsafe.Add(a, uint32(bS+12)))
	gW = base.B2i32(wn != 1)
	goto h6
h7:
	m.StepsLeft = b - 1
	l2 = Fn3534(m, bS)
	a = m.M
	b = m.StepsLeft
	l3 = base.B2i32(l2 == 0)
	if l2 == 0 {
		cu = bS
		gX = l3
		goto ic
	}
	dZ = l3
	goto h8
h9:
	m.StepsLeft = b - 1
	wq = Fn7511(m, aB)
	a = m.M
	b = m.StepsLeft
	wr = m.G1
	if wr == 1 {
		bx = aB
		by = bS
		bz = dZ
		bA = 3
		goto f
	}
	d0 = wq
	goto ia
ib:
	if d0 == 0 {
		l5 = d0
		l6 = dZ
		goto im
	}
	d1 = aB
	goto r
id:
	m.StepsLeft = b - 1
	wu = Fn3539(m, aB)
	a = m.M
	b = m.StepsLeft
	wv = m.G1
	if wv == 1 {
		bx = aB
		by = cu
		bz = gX
		bA = 4
		goto f
	}
	cv = wu
	goto ie
ig:
	wx = base.B2i32(cu == cv)
	if cu == cv {
		d1 = aB
		goto r
	}
	gY = wx
	goto ih
ii:
	m.StepsLeft = b - 1
	wz = Fn7511(m, aB)
	a = m.M
	b = m.StepsLeft
	wA = m.G1
	if wA == 1 {
		bx = aB
		by = gY
		bz = cv
		bA = 5
		goto f
	}
	gZ = wz
	goto ij
ik:
	l4 = wB
	goto il
in:
	m.StepsLeft = b - 1
	wD = Fn7628(m, aB)
	a = m.M
	b = m.StepsLeft
	wE = m.G1
	if wE == 1 {
		bx = aB
		by = l5
		bz = l6
		bA = 6
		goto f
	}
	l7 = wD
	goto io
ip:
	l8 = d1
	goto J
bJ:
	m.StepsLeft = b - 1
	wR = Fn7602(m, c, d2)
	a = m.M
	b = m.StepsLeft
	wS = m.G1
	if wS == 1 {
		f = F
		g = aE
		h = d2
		i = an
		j = aG
		k = aD
		l = c
		n = bw
		o = X
		p = ar
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 9
		goto a
	}
	g1 = wR
	goto bK
bL:
	l9 = 1
	m.StepsLeft = b - 1
	wU = Fn7534(m, c, 16975013, l9)
	a = m.M
	b = m.StepsLeft
	wV = m.G1
	if wV == l9 {
		f = F
		g = aE
		h = g1
		i = an
		j = aG
		k = aD
		l = c
		n = bw
		o = X
		p = ar
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 10
		goto a
	}
	g2 = wU
	goto bM
bO:
	bB = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if bB == 0 {
		cw = bB
		goto s
	}
	if bB&3 != 0 {
		cw = bB
		goto s
	}
	wY = *(*int32)(unsafe.Add(a, uint32(bB)))
	if wY&31 != 28 {
		cw = bB
		goto s
	}
	wZ = *(*int32)(unsafe.Add(a, uint32(bB+4)))
	cw = wZ
s:
	mc = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = cw
	d3 = base.B2i32(mc&8223 != 8194)
	d4 = mc
	goto bP
bQ:
	if d3 != 0 {
		aM = cx
		aS = aG
		b0 = d3
		bC = d4
		aT = ar
		goto i
	}
	bT = *(*int32)(unsafe.Add(a, uint32(cx+68)))
	w1 = base.B2i32(bT == 0)
	if bT == 0 {
		g3 = w1
		g4 = bT
		goto K
	}
	d5 = bT & 3
	if d5 != 0 {
		g3 = d5
		g4 = bT
		goto K
	}
	md = *(*int32)(unsafe.Add(a, uint32(bT)))
	me = base.B2i32(md&30 == 2)
	if md&30 == 2 {
		aM = cx
		aS = d5
		b0 = me
		bC = d4
		aT = ar
		goto i
	}
	g3 = d5
	g4 = me
K:
	mf = g3
	mg = g4
	goto bR
bT:
	d7 = mh
	goto bU
bV:
	if d7 == 0 {
		goto is
	}
	mi = d7
	mj = g5
it:
	bY = d6
	hb = mi
	cA = bU
	bZ = mj
	ei = aQ + 16
	goto B
iu:
	g8 = g7
	bV = g6
	goto bW
is:
	g6 = aQ + 96
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	if g7 != 0 {
		goto iu
	}
	mi = g7
	mj = g6
	goto it
bX:
	g9 = 0
	w5 = m.G1
	if w5 == 2 {
		goto iv
	}
	ml = g9
	mm = g9
iw:
	xc = m.G1
	if xc == 2 {
		goto ix
	}
	mn = g9
iy:
	xj = m.G1
	if xj == 0 {
		goto iz
	}
	d8 = ml
	d9 = mm
iA:
	xm = m.G1
	if xm == 0 {
		goto iB
	}
	ea = d8
iC:
	xo = m.G1
	mq = 0
	if base.B2i32(xo == mq)|base.B2i32(mn == mq) != 0 {
		goto iD
	}
	mr = ea
iE:
	ha = mr
L:
	xr = m.G1
	if xr == 0 {
		goto iF
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	xB = m.G1
	if xB == 1 {
		f = F
		g = aQ
		h = aL
		i = an
		j = d6
		k = g8
		l = c
		n = bU
		o = X
		p = bV
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 11
		goto a
	}
	aR = mt
	goto bY
iv:
	w6 = m.G2
	w7 = m.G2
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)))
	*(*int32)(unsafe.Add(a, uint32(w6))) = w8 - 8
	w9 = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(w9)))
	xa = *(*int32)(unsafe.Add(a, uint32(mk)))
	xb = *(*int32)(unsafe.Add(a, uint32(mk)+4))
	ml = xa
	mm = xb
	goto iw
iG:
	xs = m.G2
	xt = *(*int32)(unsafe.Add(a, uint32(xs)))
	*(*int32)(unsafe.Add(a, uint32(xt))) = 0
	xu = m.G2
	xv = m.G2
	xw = *(*int32)(unsafe.Add(a, uint32(xv)))
	*(*int32)(unsafe.Add(a, uint32(xu))) = xw + 4
	xx = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(xx)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = ea
	*(*int32)(unsafe.Add(a, uint32(ms)+4)) = d9
	xy = m.G2
	xz = m.G2
	xA = *(*int32)(unsafe.Add(a, uint32(xz)))
	*(*int32)(unsafe.Add(a, uint32(xy))) = xA + 8
	mt = 0
	goto M
ix:
	xd = m.G2
	xe = m.G2
	xf = *(*int32)(unsafe.Add(a, uint32(xe)))
	*(*int32)(unsafe.Add(a, uint32(xd))) = xf - 4
	xg = m.G2
	xh = *(*int32)(unsafe.Add(a, uint32(xg)))
	xi = *(*int32)(unsafe.Add(a, uint32(xh)))
	mn = xi
	goto iy
iz:
	xk = m.G0
	mo = xk - 16
	m.G0 = mo
	xl = *(*int32)(unsafe.Add(a, _consts[28]))
	d8 = xl
	d9 = mo
	goto iA
iB:
	if d8 == 0 {
		goto iH
	}
	xn = *(*int32)(unsafe.Add(a, _consts[29]))
	if xn == 0 {
		ha = d8
		goto L
	}
	mp = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(d9)+12)) = mp
	ea = mp
	goto iC
iH:
	ha = 18715472
	goto L
iD:
	m.StepsLeft = b - 1
	xp = Fn8833(m, ea)
	a = m.M
	b = m.StepsLeft
	xq = m.G1
	if xq == 1 {
		goto iG
	}
	mr = xp
	goto iE
iF:
	m.G0 = d9 + 16
	mt = ha
	goto M
bZ:
	if aR == 0 {
		goto N
	}
	xD = int32(*(*uint8)(unsafe.Add(a, uint32(aR+72))))
	if xD != 0 {
		goto N
	}
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(aR+73))))
	if mu == 0 {
		bY = mu
		hb = aR
		cA = bU
		bZ = bV
		ei = aQ + 16
		goto B
	}
N:
	xE = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+2)))
	mv = 0
	eb = base.B2i32(xE&1 == mv)
	bW = mv
	goto b0
b1:
	if eb != 0 {
		ef = eb
		eg = aR
		bX = bW
		eh = bV
		goto k
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bV)))
	xG = base.B2i32(ec == 0)
	if ec == 0 {
		ef = xG
		eg = aR
		bX = bW
		eh = ec
		goto k
	}
	xH = *(*int32)(unsafe.Add(a, uint32(aR)))
	cy = xH
	ed = ay + 76
	cz = ec
	goto b2
b3:
	m.StepsLeft = b - 1
	xJ = Fn7433(m, cz, cy, ed)
	a = m.M
	b = m.StepsLeft
	xK = m.G1
	if xK == 1 {
		f = F
		g = aQ
		h = aL
		i = an
		j = cy
		k = ed
		l = c
		n = bW
		o = X
		p = cz
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 12
		goto a
	}
	ee = xJ
	goto b4
b5:
	mw = base.B2i32(ee == 0)
	if ee == 0 {
		ef = cy
		eg = mw
		bX = bW
		eh = cz
		goto k
	}
	xM = *(*int32)(unsafe.Add(a, uint32(ay)+76))
	mx = mw
	my = xM
	goto b6
b7:
	mz = bX
	goto b8
b9:
	mA = aQ
	goto ca
cb:
	bc = *(*int32)(unsafe.Add(a, uint32(ei+4)))
	xP = base.B2i32(bc == 0)
	if bc == 0 {
		aM = bc
		aS = bY
		b0 = xP
		bC = cA
		aT = bZ
		goto i
	}
	mB = bc & 3
	if mB != 0 {
		aM = bc
		aS = bY
		b0 = mB
		bC = cA
		aT = bZ
		goto i
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bc)))
	mC = base.B2i32(ej&31 == 28)
	if ej&31 == 28 {
		aQ = bc
		d6 = bY
		mh = mC
		bU = ej
		g5 = bZ
		goto bS
	}
	mD = bc
	mE = mC
	mF = ej
	goto cc
cd:
	hc = 0
	xR = m.G1
	if xR == 2 {
		goto iI
	}
	ek = aM
	el = hc
	cB = hc
iJ:
	xZ = m.G1
	if xZ == 2 {
		goto iK
	}
	bd = hc
iL:
	x6 = m.G1
	mG = 0
	if base.B2i32(x6 == mG)|base.B2i32(bd == mG) != 0 {
		goto iM
	}
	em = ek
iN:
	x9 = m.G1
	if base.B2i32(x9 == 0)|base.B2i32(bd == 1) != 0 {
		goto iO
	}
	aC = em
iP:
	yc = m.G1
	if yc == 0 {
		goto iQ
	}
	cC = el
iR:
	ye = m.G1
	if cC != 0 {
		goto iS
	}
	mI = 1
iT:
	if mI != 0 {
		goto iU
	}
	b1 = cC
iV:
	yi = m.G1
	if yi == 0 {
		goto iW
	}
	hf = cB
iX:
	yk = m.G1
	if yk|hf == 0 {
		goto iY
	}
	en = hf
iZ:
	yl = m.G1
	if base.B2i32(yl == 0)|base.B2i32(bd == 3) != 0 {
		goto i0
	}
	eo = b1
i1:
	yo = m.G1
	if yo == 0 {
		goto i2
	}
	cD = eo
	hg = en
i3:
	yp = m.G1
	if base.B2i32(yp == 0)|base.B2i32(bd == 4) != 0 {
		goto i4
	}
	cE = hg
i5:
	ys = m.G1
	if ys == 0 {
		goto i6
	}
	hh = cD
i7:
	yu = m.G1
	if base.B2i32(yu == 0)|base.B2i32(bd == 5) != 0 {
		goto i8
	}
	hi = hh
i9:
	yx = m.G1
	if hi != 0 {
		goto ja
	}
	mM = 1
jb:
	if mM == 0 {
		ep = aC
		goto t
	}
	mN = hi
	mO = cE
jc:
	yy = m.G1
	if base.B2i32(yy == 0)|base.B2i32(bd == 6) != 0 {
		goto jd
	}
	mP = aC
je:
	ep = mP
t:
	yB = m.G1
	if yB == 0 {
		goto jf
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	yL = m.G1
	if yL == 1 {
		f = F
		g = aM
		h = aL
		i = an
		j = aS
		k = b0
		l = c
		n = bC
		o = X
		p = aT
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 13
		goto a
	}
	eq = mQ
	goto ce
iI:
	xS = m.G2
	xT = m.G2
	xU = *(*int32)(unsafe.Add(a, uint32(xT)))
	*(*int32)(unsafe.Add(a, uint32(xS))) = xU - 12
	xV = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(xV)))
	xW = *(*int32)(unsafe.Add(a, uint32(hd)))
	xX = *(*int32)(unsafe.Add(a, uint32(hd)+8))
	xY = *(*int32)(unsafe.Add(a, uint32(hd)+4))
	ek = xW
	el = xY
	cB = xX
	goto iJ
g:
	yC = m.G2
	yD = *(*int32)(unsafe.Add(a, uint32(yC)))
	*(*int32)(unsafe.Add(a, uint32(yD))) = bG
	yE = m.G2
	yF = m.G2
	yG = *(*int32)(unsafe.Add(a, uint32(yF)))
	*(*int32)(unsafe.Add(a, uint32(yE))) = yG + 4
	yH = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(yH)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = bD
	*(*int32)(unsafe.Add(a, uint32(hj)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(hj)+8)) = bF
	yI = m.G2
	yJ = m.G2
	yK = *(*int32)(unsafe.Add(a, uint32(yJ)))
	*(*int32)(unsafe.Add(a, uint32(yI))) = yK + 12
	mQ = 0
	goto O
iK:
	x0 = m.G2
	x1 = m.G2
	x2 = *(*int32)(unsafe.Add(a, uint32(x1)))
	*(*int32)(unsafe.Add(a, uint32(x0))) = x2 - 4
	x3 = m.G2
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)))
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)))
	bd = x5
	goto iL
iM:
	he = 0
	m.StepsLeft = b - 1
	x7 = Fn8681(m, ek, 2865, he, he)
	a = m.M
	b = m.StepsLeft
	x8 = m.G1
	if x8 == 1 {
		bD = ek
		bE = el
		bF = cB
		bG = he
		goto g
	}
	em = x7
	goto iN
iO:
	m.StepsLeft = b - 1
	ya = Fn7555(m, em)
	a = m.M
	b = m.StepsLeft
	mH = 1
	yb = m.G1
	if yb == mH {
		bD = em
		bE = el
		bF = cB
		bG = mH
		goto g
	}
	aC = ya
	goto iP
iQ:
	m.StepsLeft = b - 1
	yd = Fn3590(m)
	a = m.M
	b = m.StepsLeft
	cC = yd
	goto iR
iS:
	mI = ye
	goto iT
iU:
	yf = m.G1
	if base.B2i32(yf == 0)|base.B2i32(bd == 2) != 0 {
		goto jg
	}
	mJ = cC
jh:
	b1 = mJ
	goto iV
jg:
	m.StepsLeft = b - 1
	yg = Fn3586(m)
	a = m.M
	b = m.StepsLeft
	yh = m.G1
	if yh == 1 {
		bD = aC
		bE = cC
		bF = cB
		bG = 2
		goto g
	}
	mJ = yg
	goto jh
iW:
	yj = *(*int32)(unsafe.Add(a, uint32(b1+12)))
	hf = base.B2i32(yj != 1)
	goto iX
iY:
	m.StepsLeft = b - 1
	mK = Fn3534(m, b1)
	a = m.M
	b = m.StepsLeft
	mL = base.B2i32(mK == 0)
	if mK == 0 {
		cD = b1
		hg = mL
		goto i3
	}
	en = mL
	goto iZ
i0:
	m.StepsLeft = b - 1
	ym = Fn7511(m, aC)
	a = m.M
	b = m.StepsLeft
	yn = m.G1
	if yn == 1 {
		bD = aC
		bE = b1
		bF = en
		bG = 3
		goto g
	}
	eo = ym
	goto i1
i2:
	if eo == 0 {
		mN = eo
		mO = en
		goto jc
	}
	ep = aC
	goto t
i4:
	m.StepsLeft = b - 1
	yq = Fn3539(m, aC)
	a = m.M
	b = m.StepsLeft
	yr = m.G1
	if yr == 1 {
		bD = aC
		bE = cD
		bF = hg
		bG = 4
		goto g
	}
	cE = yq
	goto i5
i6:
	yt = base.B2i32(cD == cE)
	if cD == cE {
		ep = aC
		goto t
	}
	hh = yt
	goto i7
i8:
	m.StepsLeft = b - 1
	yv = Fn7511(m, aC)
	a = m.M
	b = m.StepsLeft
	yw = m.G1
	if yw == 1 {
		bD = aC
		bE = hh
		bF = cE
		bG = 5
		goto g
	}
	hi = yv
	goto i9
ja:
	mM = yx
	goto jb
jd:
	m.StepsLeft = b - 1
	yz = Fn7628(m, aC)
	a = m.M
	b = m.StepsLeft
	yA = m.G1
	if yA == 1 {
		bD = aC
		bE = mN
		bF = mO
		bG = 6
		goto g
	}
	mP = yz
	goto je
jf:
	mQ = ep
	goto O
cf:
	m.StepsLeft = b - 1
	yN = Fn7602(m, c, eq)
	a = m.M
	b = m.StepsLeft
	yO = m.G1
	if yO == 1 {
		f = F
		g = aM
		h = aL
		i = an
		j = aS
		k = eq
		l = c
		n = bC
		o = X
		p = aT
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 14
		goto a
	}
	er = yN
	goto cg
ch:
	mR = 16979194
	mS = base.B2i32(aM == aL)
	if aM == aL {
		bH = mS
		bI = aL
		as = aS
		at = er
		aH = mR
		au = aT
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+48)) = aL
	hk = mS
	es = ay + 48
	hl = mR
	goto ci
cj:
	mT = 0
	yR = m.G1
	if yR == 2 {
		goto ji
	}
	hm = c
	hn = 16975004
	cF = es
	mU = mT
jj:
	y0 = m.G1
	if y0 == 2 {
		goto jk
	}
	mV = mT
jl:
	y7 = m.G1
	if y7 == 0 {
		goto jm
	}
	hp = mU
jn:
	y9 = m.G1
	mW = 0
	if base.B2i32(y9 == mW)|base.B2i32(mV == mW) != 0 {
		goto jo
	}
	mX = cF
jp:
	zc = m.G1
	if zc == 0 {
		goto jq
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	zm = m.G1
	if zm == 1 {
		f = F
		g = hk
		h = es
		i = an
		j = aS
		k = er
		l = c
		n = hl
		o = X
		p = aT
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 15
		goto a
	}
	mZ = mY
	goto ck
ji:
	yS = m.G2
	yT = m.G2
	yU = *(*int32)(unsafe.Add(a, uint32(yT)))
	*(*int32)(unsafe.Add(a, uint32(yS))) = yU - 16
	yV = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(yV)))
	yW = *(*int32)(unsafe.Add(a, uint32(et)))
	yX = *(*int32)(unsafe.Add(a, uint32(et)+4))
	yY = *(*int32)(unsafe.Add(a, uint32(et)+8))
	yZ = *(*int32)(unsafe.Add(a, uint32(et)+12))
	hm = yW
	hn = yX
	cF = yY
	mU = yZ
	goto jj
jr:
	zd = m.G2
	ze = *(*int32)(unsafe.Add(a, uint32(zd)))
	*(*int32)(unsafe.Add(a, uint32(ze))) = 0
	zf = m.G2
	zg = m.G2
	zh = *(*int32)(unsafe.Add(a, uint32(zg)))
	*(*int32)(unsafe.Add(a, uint32(zf))) = zh + 4
	zi = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(zi)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = hm
	*(*int32)(unsafe.Add(a, uint32(eu)+4)) = hn
	*(*int32)(unsafe.Add(a, uint32(eu)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(eu)+12)) = hp
	zj = m.G2
	zk = m.G2
	zl = *(*int32)(unsafe.Add(a, uint32(zk)))
	*(*int32)(unsafe.Add(a, uint32(zj))) = zl + 16
	mY = 0
	goto P
jk:
	y1 = m.G2
	y2 = m.G2
	y3 = *(*int32)(unsafe.Add(a, uint32(y2)))
	*(*int32)(unsafe.Add(a, uint32(y1))) = y3 - 4
	y4 = m.G2
	y5 = *(*int32)(unsafe.Add(a, uint32(y4)))
	y6 = *(*int32)(unsafe.Add(a, uint32(y5)))
	mV = y6
	goto jl
jm:
	y8 = m.G0
	ho = y8 - 16
	m.G0 = ho
	*(*int32)(unsafe.Add(a, uint32(ho)+12)) = cF
	hp = ho
	goto jn
jo:
	m.StepsLeft = b - 1
	za = Fn7409(m, hm, hn, cF)
	a = m.M
	b = m.StepsLeft
	zb = m.G1
	if zb == 1 {
		goto jr
	}
	mX = za
	goto jp
jq:
	m.G0 = hp + 16
	mY = mX
	goto P
cl:
	m0 = 0
	zo = m.G1
	if zo == 2 {
		goto js
	}
	hr = c
	cG = aH
	hs = m0
jt:
	zw = m.G1
	if zw == 2 {
		goto ju
	}
	ht = m0
jv:
	zD = m.G1
	if zD == 0 {
		goto jw
	}
	ev = hr
jx:
	zF = m.G1
	m1 = 0
	if base.B2i32(zF == m1)|base.B2i32(ht == m1) != 0 {
		goto jy
	}
jz:
	zH = m.G1
	if zH == 0 {
		goto jA
	}
	ew = ev
jB:
	zI = m.G1
	if zI == 0 {
		goto jC
	}
	hu = hs
jD:
	zK = m.G1
	if base.B2i32(zK == 0)|base.B2i32(ht == 1) != 0 {
		goto jE
	}
	m4 = ew
jF:
	zN = m.G1
	if zN == 0 {
		goto jG
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	zX = m.G1
	if zX == 1 {
		f = F
		g = bH
		h = bI
		i = an
		j = as
		k = at
		l = c
		n = aH
		o = X
		p = au
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 16
		goto a
	}
	hw = m8
	goto cm
js:
	zp = m.G2
	zq = m.G2
	zr = *(*int32)(unsafe.Add(a, uint32(zq)))
	*(*int32)(unsafe.Add(a, uint32(zp))) = zr - 12
	zs = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(zs)))
	zt = *(*int32)(unsafe.Add(a, uint32(hq)))
	zu = *(*int32)(unsafe.Add(a, uint32(hq)+4))
	zv = *(*int32)(unsafe.Add(a, uint32(hq)+8))
	hr = zt
	cG = zu
	hs = zv
	goto jt
R:
	zO = m.G2
	zP = *(*int32)(unsafe.Add(a, uint32(zO)))
	*(*int32)(unsafe.Add(a, uint32(zP))) = m7
	zQ = m.G2
	zR = m.G2
	zS = *(*int32)(unsafe.Add(a, uint32(zR)))
	*(*int32)(unsafe.Add(a, uint32(zQ))) = zS + 4
	zT = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(zT)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = m5
	*(*int32)(unsafe.Add(a, uint32(hv)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(hv)+8)) = m6
	zU = m.G2
	zV = m.G2
	zW = *(*int32)(unsafe.Add(a, uint32(zV)))
	*(*int32)(unsafe.Add(a, uint32(zU))) = zW + 12
	m8 = 0
	goto Q
ju:
	zx = m.G2
	zy = m.G2
	zz = *(*int32)(unsafe.Add(a, uint32(zy)))
	*(*int32)(unsafe.Add(a, uint32(zx))) = zz - 4
	zA = m.G2
	zB = *(*int32)(unsafe.Add(a, uint32(zA)))
	zC = *(*int32)(unsafe.Add(a, uint32(zB)))
	ht = zC
	goto jv
jw:
	if cG != 0 {
		ew = hr
		goto jB
	}
	zE = *(*int32)(unsafe.Add(a, _consts[25]))
	ev = zE
	goto jx
jy:
	m2 = 0
	m.StepsLeft = b - 1
	Fn3962(m, ev, 16845058, m2)
	a = m.M
	b = m.StepsLeft
	zG = m.G1
	if zG == 1 {
		m5 = ev
		m6 = hs
		m7 = m2
		goto R
	}
	goto jz
jA:
	base.Wasm_trap_unreachable()
	for {
	}
jC:
	m.StepsLeft = b - 1
	zJ = Fn9825(m, cG)
	a = m.M
	b = m.StepsLeft
	hu = zJ
	goto jD
jE:
	m.StepsLeft = b - 1
	zL = Fn7534(m, ew, cG, hu)
	a = m.M
	b = m.StepsLeft
	m3 = 1
	zM = m.G1
	if zM == m3 {
		m5 = ew
		m6 = hu
		m7 = m3
		goto R
	}
	m4 = zL
	goto jF
jG:
	m8 = m4
	goto Q
cn:
	m9 = 16
	na = an + m9
	zZ = *(*int32)(unsafe.Add(a, uint32(na)))
	hx = *(*int32)(unsafe.Add(a, uint32(zZ+12)))
	ex = 0
	z0 = m.G0
	hy = z0 - m9
	if 174 < uint32(hx) {
		goto jH
	}
	cH = hx
jI:
	if cH == 0 {
		hC = ex
		goto S
	}
	z1 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z1) <= uint32(cH) {
		hC = ex
		goto S
	}
	hz = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(hy)+12)) = hz
	nb = hz + 20
	z2 = int32(*(*uint8)(unsafe.Add(a, uint32(hz+16))))
	if z2&1 == 0 {
		goto jJ
	}
	hA = nb
jK:
	nc = int32(uint32(cH) >> 9)
	z4 = *(*int32)(unsafe.Add(a, uint32(hA)))
	if uint32(z4) <= uint32(nc) {
		ey = ex
		goto T
	}
	z5 = *(*int32)(unsafe.Add(a, uint32(hA+4)))
	hB = *(*int32)(unsafe.Add(a, uint32(z5+nc<<2)))
	if hB == 0 {
		ey = ex
		goto T
	}
	nd = hB + 20
	z6 = int32(*(*uint8)(unsafe.Add(a, uint32(hB+16))))
	if z6&1 != 0 {
		goto jL
	}
	z7 = *(*int32)(unsafe.Add(a, uint32(nd)))
	ne = z7
jM:
	ey = ne + cH&511<<3 + 8
T:
	*(*int32)(unsafe.Add(a, uint32(hy)+8)) = hy + 12
	if ey == 0 {
		goto jN
	}
	z8 = *(*int32)(unsafe.Add(a, uint32(ey+4)))
	hC = z8
S:
	nf = hC
jO:
	ez = na
	eA = nf
	goto co
jH:
	cH = int32(uint32(hx) >> 4)
	goto jI
jJ:
	z3 = *(*int32)(unsafe.Add(a, uint32(nb)))
	hA = z3
	goto jK
jL:
	ne = nd
	goto jM
jN:
	nf = 0
	goto jO
cp:
	hD = 0
	Aa = m.G1
	if Aa == 2 {
		goto jP
	}
	hF = c
	aU = eA
	ng = hD
jQ:
	Ai = m.G1
	if Ai == 2 {
		goto jR
	}
	hG = hD
jS:
	Ap = m.G1
	if Ap == 0 {
		goto jT
	}
	nh = hD
	eB = ng
jU:
	Ar = m.G1
	if Ar == 0 {
		goto jV
	}
jW:
	At = m.G1
	ni = 0
	if base.B2i32(At == ni)|base.B2i32(hG == ni) != 0 {
		goto jX
	}
	hI = aU
jY:
	Aw = m.G1
	if Aw == 0 {
		goto jZ
	}
j0:
	eC = hI
j1:
	Ax = m.G1
	if base.B2i32(Ax == 0)|base.B2i32(hG == 1) != 0 {
		goto j2
	}
	nk = eC
j3:
	AA = m.G1
	if AA == 0 {
		goto j4
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	AK = m.G1
	if AK == 1 {
		f = F
		g = ez
		h = hw
		i = eA
		j = as
		k = at
		l = c
		n = aH
		o = X
		p = au
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 17
		goto a
	}
	no = nn
	goto cq
jP:
	Ab = m.G2
	Ac = m.G2
	Ad = *(*int32)(unsafe.Add(a, uint32(Ac)))
	*(*int32)(unsafe.Add(a, uint32(Ab))) = Ad - 12
	Ae = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(Ae)))
	Af = *(*int32)(unsafe.Add(a, uint32(hE)))
	Ag = *(*int32)(unsafe.Add(a, uint32(hE)+4))
	Ah = *(*int32)(unsafe.Add(a, uint32(hE)+8))
	hF = Af
	aU = Ag
	ng = Ah
	goto jQ
V:
	AB = m.G2
	AC = *(*int32)(unsafe.Add(a, uint32(AB)))
	*(*int32)(unsafe.Add(a, uint32(AC))) = nm
	AD = m.G2
	AE = m.G2
	AF = *(*int32)(unsafe.Add(a, uint32(AE)))
	*(*int32)(unsafe.Add(a, uint32(AD))) = AF + 4
	AG = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(AG)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hF
	*(*int32)(unsafe.Add(a, uint32(hJ)+4)) = nl
	*(*int32)(unsafe.Add(a, uint32(hJ)+8)) = eB
	AH = m.G2
	AI = m.G2
	AJ = *(*int32)(unsafe.Add(a, uint32(AI)))
	*(*int32)(unsafe.Add(a, uint32(AH))) = AJ + 12
	nn = 0
	goto U
jR:
	Aj = m.G2
	Ak = m.G2
	Al = *(*int32)(unsafe.Add(a, uint32(Ak)))
	*(*int32)(unsafe.Add(a, uint32(Aj))) = Al - 4
	Am = m.G2
	An = *(*int32)(unsafe.Add(a, uint32(Am)))
	Ao = *(*int32)(unsafe.Add(a, uint32(An)))
	hG = Ao
	goto jS
jT:
	Aq = m.G0
	hH = Aq - 16
	m.G0 = hH
	*(*int32)(unsafe.Add(a, uint32(hH)+12)) = aU
	nh = base.B2i32(aU == 0)
	eB = hH
	goto jU
jV:
	if nh != 0 {
		goto W
	}
	if aU&3 != 0 {
		goto W
	}
	As = *(*int32)(unsafe.Add(a, uint32(aU)))
	if As&31 == 5 {
		eC = aU
		goto j1
	}
W:
	goto jW
jX:
	m.StepsLeft = b - 1
	Au = Fn6063(m, aU, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	Av = m.G1
	if Av == 1 {
		nl = aU
		nm = 0
		goto V
	}
	hI = Au
	goto jY
jZ:
	*(*int32)(unsafe.Add(a, uint32(eB)+12)) = hI
	goto j0
j2:
	m.StepsLeft = b - 1
	Ay = Fn7602(m, hF, eC)
	a = m.M
	b = m.StepsLeft
	nj = 1
	Az = m.G1
	if Az == nj {
		nl = eC
		nm = nj
		goto V
	}
	nk = Ay
	goto j3
j4:
	m.G0 = eB + 16
	nn = nk
	goto U
cr:
	AM = *(*int32)(unsafe.Add(a, uint32(ez)))
	np = *(*int32)(unsafe.Add(a, uint32(AM+12)))
	nq = *(*int32)(unsafe.Add(a, uint32(X+32)))
	be = nq
	ax = np
	eD = base.B2i32(np == nq)
	goto cs
ct:
	if eD != 0 {
		nD = eD
		goto cx
	}
	eE = 0
	AO = m.G0
	hK = AO - 16
	if 174 < uint32(be) {
		goto j5
	}
	cI = be
j6:
	if cI == 0 {
		hO = eE
		goto X
	}
	AP = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(AP) <= uint32(cI) {
		hO = eE
		goto X
	}
	hL = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(hK)+12)) = hL
	nr = hL + 20
	AQ = int32(*(*uint8)(unsafe.Add(a, uint32(hL+16))))
	if AQ&1 == 0 {
		goto j7
	}
	hM = nr
j8:
	ns = int32(uint32(cI) >> 9)
	AS = *(*int32)(unsafe.Add(a, uint32(hM)))
	if uint32(AS) <= uint32(ns) {
		eF = eE
		goto Y
	}
	AT = *(*int32)(unsafe.Add(a, uint32(hM+4)))
	hN = *(*int32)(unsafe.Add(a, uint32(AT+ns<<2)))
	if hN == 0 {
		eF = eE
		goto Y
	}
	nt = hN + 20
	AU = int32(*(*uint8)(unsafe.Add(a, uint32(hN+16))))
	if AU&1 != 0 {
		goto j9
	}
	AV = *(*int32)(unsafe.Add(a, uint32(nt)))
	nu = AV
ka:
	eF = nu + cI&511<<3 + 8
Y:
	*(*int32)(unsafe.Add(a, uint32(hK)+8)) = hK + 12
	if eF == 0 {
		goto kb
	}
	AW = *(*int32)(unsafe.Add(a, uint32(eF+4)))
	hO = AW
X:
	nv = hO
kc:
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = nv
	eG = ay + 16
	goto cu
j5:
	cI = int32(uint32(be) >> 4)
	goto j6
j7:
	AR = *(*int32)(unsafe.Add(a, uint32(nr)))
	hM = AR
	goto j8
j9:
	nu = nt
	goto ka
kb:
	nv = 0
	goto kc
cv:
	nw = 0
	AY = m.G1
	if AY == 2 {
		goto kd
	}
	hP = c
	hQ = 16974418
	cJ = eG
	nx = nw
ke:
	A7 = m.G1
	if A7 == 2 {
		goto kf
	}
	ny = nw
kg:
	Be = m.G1
	if Be == 0 {
		goto kh
	}
	hS = nx
ki:
	Bg = m.G1
	nz = 0
	if base.B2i32(Bg == nz)|base.B2i32(ny == nz) != 0 {
		goto kj
	}
	nA = cJ
kk:
	Bj = m.G1
	if Bj == 0 {
		goto kl
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Bt = m.G1
	if Bt == 1 {
		f = F
		g = be
		h = ax
		i = eG
		j = as
		k = at
		l = c
		n = aH
		o = X
		p = au
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 18
		goto a
	}
	nC = nB
	goto cw
kd:
	AZ = m.G2
	A0 = m.G2
	A1 = *(*int32)(unsafe.Add(a, uint32(A0)))
	*(*int32)(unsafe.Add(a, uint32(AZ))) = A1 - 16
	A2 = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(A2)))
	A3 = *(*int32)(unsafe.Add(a, uint32(eH)))
	A4 = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	A5 = *(*int32)(unsafe.Add(a, uint32(eH)+8))
	A6 = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	hP = A3
	hQ = A4
	cJ = A5
	nx = A6
	goto ke
km:
	Bk = m.G2
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)))
	*(*int32)(unsafe.Add(a, uint32(Bl))) = 0
	Bm = m.G2
	Bn = m.G2
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)))
	*(*int32)(unsafe.Add(a, uint32(Bm))) = Bo + 4
	Bp = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(Bp)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = hP
	*(*int32)(unsafe.Add(a, uint32(eI)+4)) = hQ
	*(*int32)(unsafe.Add(a, uint32(eI)+8)) = cJ
	*(*int32)(unsafe.Add(a, uint32(eI)+12)) = hS
	Bq = m.G2
	Br = m.G2
	Bs = *(*int32)(unsafe.Add(a, uint32(Br)))
	*(*int32)(unsafe.Add(a, uint32(Bq))) = Bs + 16
	nB = 0
	goto Z
kf:
	A8 = m.G2
	A9 = m.G2
	Ba = *(*int32)(unsafe.Add(a, uint32(A9)))
	*(*int32)(unsafe.Add(a, uint32(A8))) = Ba - 4
	Bb = m.G2
	Bc = *(*int32)(unsafe.Add(a, uint32(Bb)))
	Bd = *(*int32)(unsafe.Add(a, uint32(Bc)))
	ny = Bd
	goto kg
kh:
	Bf = m.G0
	hR = Bf - 16
	m.G0 = hR
	*(*int32)(unsafe.Add(a, uint32(hR)+12)) = cJ
	hS = hR
	goto ki
kj:
	m.StepsLeft = b - 1
	Bh = Fn7409(m, hP, hQ, cJ)
	a = m.M
	b = m.StepsLeft
	Bi = m.G1
	if Bi == 1 {
		goto km
	}
	nA = Bh
	goto kk
kl:
	m.G0 = hS + 16
	nB = nA
	goto Z
cy:
	Bv = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	cK = base.B2i32(Bv&15 != 8)
	goto cz
cA:
	nE = Bw
	goto cB
cC:
	Bx = m.G1
	if base.B2i32(Bx == 0)|base.B2i32(e == 19) != 0 {
		goto kn
	}
	nF = cK
ko:
	eJ = nF
	goto cD
kn:
	m.StepsLeft = b - 1
	By = Fn7534(m, c, 16967154, 18)
	a = m.M
	b = m.StepsLeft
	Bz = m.G1
	if Bz == 1 {
		f = F
		g = be
		h = ax
		i = cK
		j = as
		k = at
		l = c
		n = aH
		o = X
		p = au
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 19
		goto a
	}
	nF = By
	goto ko
cE:
	m.StepsLeft = b - 1
	BB = Fn6464(m, F)
	a = m.M
	b = m.StepsLeft
	BC = m.G1
	if BC == 1 {
		f = F
		g = be
		h = ax
		i = eJ
		j = as
		k = at
		l = c
		n = aH
		o = X
		p = au
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 20
		goto a
	}
	E = BB
	goto cF
cG:
	BE = *(*int32)(unsafe.Add(a, _consts[30]))
	cL = BE
	goto cH
cI:
	nG = BF
	goto cJ
cK:
	BG = m.G1
	if base.B2i32(BG == 0)|base.B2i32(e == 21) != 0 {
		goto kp
	}
	hT = cL
kq:
	BJ = m.G1
	if BJ == 0 {
		goto kr
	}
ks:
	cM = hT
	goto cL
kp:
	m.StepsLeft = b - 1
	BH = Fn7908(m, 16831936, 3)
	a = m.M
	b = m.StepsLeft
	BI = m.G1
	if BI == 1 {
		f = F
		g = cL
		h = ax
		i = eJ
		j = as
		k = at
		l = c
		n = E
		o = X
		p = au
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 21
		goto a
	}
	hT = BH
	goto kq
kr:
	*(*int32)(unsafe.Add(a, _consts[30])) = hT
	goto ks
cM:
	nH = 0
	nI = base.B2i32(cM&1 == nH)
	if nI == nH {
		goto kt
	}
	m.StepsLeft = b - 1
	BL = Fn7914(m, cM)
	a = m.M
	b = m.StepsLeft
	nK = nI
	nL = BL
ku:
	BM = *(*int32)(unsafe.Add(a, _consts[31]))
	cN = BM
	hU = nK
	G = nL
	goto cN
kt:
	nJ = cM << 8
	nK = nJ
	nL = nJ | 14
	goto ku
cO:
	nM = BN
	goto cP
cQ:
	BO = m.G1
	if base.B2i32(BO == 0)|base.B2i32(e == 22) != 0 {
		goto kv
	}
	hV = cN
kw:
	BR = m.G1
	if BR == 0 {
		goto kx
	}
ky:
	cO = hV
	goto cR
kv:
	m.StepsLeft = b - 1
	BP = Fn7908(m, 16788269, 3)
	a = m.M
	b = m.StepsLeft
	BQ = m.G1
	if BQ == 1 {
		f = F
		g = cN
		h = ax
		i = hU
		j = as
		k = at
		l = c
		n = E
		o = X
		p = au
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = G
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 22
		goto a
	}
	hV = BP
	goto kw
kx:
	*(*int32)(unsafe.Add(a, _consts[31])) = hV
	goto ky
cS:
	nN = 0
	nO = base.B2i32(cO&1 == nN)
	if nO == nN {
		goto kz
	}
	m.StepsLeft = b - 1
	BT = Fn7914(m, cO)
	a = m.M
	b = m.StepsLeft
	nQ = nO
	nR = BT
kA:
	BU = *(*int32)(unsafe.Add(a, _consts[32]))
	cP = BU
	hW = nQ
	H = nR
	goto cT
kz:
	nP = cO << 8
	nQ = nP
	nR = nP | 14
	goto kA
cU:
	nS = BV
	goto cV
cW:
	BW = m.G1
	if base.B2i32(BW == 0)|base.B2i32(e == 23) != 0 {
		goto kB
	}
	hX = cP
kC:
	BZ = m.G1
	if BZ == 0 {
		goto kD
	}
kE:
	cQ = hX
	goto cX
kB:
	m.StepsLeft = b - 1
	BX = Fn7908(m, 16831933, 6)
	a = m.M
	b = m.StepsLeft
	BY = m.G1
	if BY == 1 {
		f = F
		g = cP
		h = ax
		i = hW
		j = as
		k = at
		l = c
		n = E
		o = X
		p = au
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = G
		y = H
		z = af
		A = ae
		B = T
		C = P
		D = 23
		goto a
	}
	hX = BX
	goto kC
kD:
	*(*int32)(unsafe.Add(a, _consts[32])) = hX
	goto kE
cY:
	nT = 0
	nU = base.B2i32(cQ&1 == nT)
	if nU == nT {
		goto kF
	}
	m.StepsLeft = b - 1
	B1 = Fn7914(m, cQ)
	a = m.M
	b = m.StepsLeft
	nW = nU
	nX = B1
kG:
	B2 = *(*int32)(unsafe.Add(a, _consts[33]))
	cR = B2
	hY = nW
	I = nX
	goto cZ
kF:
	nV = cQ << 8
	nW = nV
	nX = nV | 14
	goto kG
c0:
	nY = B3
	goto c1
c2:
	B4 = m.G1
	if base.B2i32(B4 == 0)|base.B2i32(e == 24) != 0 {
		goto kH
	}
	hZ = cR
kI:
	B7 = m.G1
	if B7 == 0 {
		goto kJ
	}
kK:
	cS = hZ
	goto c3
kH:
	m.StepsLeft = b - 1
	B5 = Fn7908(m, 16780612, 3)
	a = m.M
	b = m.StepsLeft
	B6 = m.G1
	if B6 == 1 {
		f = F
		g = cR
		h = ax
		i = hY
		j = as
		k = at
		l = c
		n = E
		o = X
		p = au
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = G
		y = H
		z = I
		A = ae
		B = T
		C = P
		D = 24
		goto a
	}
	hZ = B5
	goto kI
kJ:
	*(*int32)(unsafe.Add(a, _consts[33])) = hZ
	goto kK
c4:
	nZ = 0
	n0 = base.B2i32(cS&1 == nZ)
	if n0 == nZ {
		goto kL
	}
	m.StepsLeft = b - 1
	B9 = Fn7914(m, cS)
	a = m.M
	b = m.StepsLeft
	n2 = n0
	n3 = B9
kM:
	Ca = *(*int32)(unsafe.Add(a, _consts[34]))
	cT = Ca
	h0 = n2
	K = n3
	goto c5
kL:
	n1 = cS << 8
	n2 = n1
	n3 = n1 | 14
	goto kM
c6:
	n4 = Cb
	goto c7
c8:
	Cc = m.G1
	if base.B2i32(Cc == 0)|base.B2i32(e == 25) != 0 {
		goto kN
	}
	h1 = cT
kO:
	Cf = m.G1
	if Cf == 0 {
		goto kP
	}
kQ:
	cU = h1
	goto c9
kN:
	m.StepsLeft = b - 1
	Cd = Fn7908(m, 16787294, 4)
	a = m.M
	b = m.StepsLeft
	Ce = m.G1
	if Ce == 1 {
		f = F
		g = cT
		h = ax
		i = h0
		j = as
		k = at
		l = c
		n = E
		o = X
		p = au
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = G
		y = H
		z = I
		A = K
		B = T
		C = P
		D = 25
		goto a
	}
	h1 = Cd
	goto kO
kP:
	*(*int32)(unsafe.Add(a, _consts[34])) = h1
	goto kQ
da:
	n5 = 0
	n6 = base.B2i32(cU&1 == n5)
	if n6 == n5 {
		goto kR
	}
	m.StepsLeft = b - 1
	Ch = Fn7914(m, cU)
	a = m.M
	b = m.StepsLeft
	n8 = n6
	n9 = Ch
kS:
	Ci = *(*int32)(unsafe.Add(a, _consts[35]))
	cV = Ci
	h2 = n8
	J = n9
	goto db
kR:
	n7 = cU << 8
	n8 = n7
	n9 = n7 | 14
	goto kS
dc:
	oa = Cj
	goto dd
de:
	Ck = m.G1
	if base.B2i32(Ck == 0)|base.B2i32(e == 26) != 0 {
		goto kT
	}
	h3 = cV
kU:
	Cn = m.G1
	if Cn == 0 {
		goto kV
	}
kW:
	cW = h3
	goto df
kT:
	m.StepsLeft = b - 1
	Cl = Fn7908(m, 16787008, 7)
	a = m.M
	b = m.StepsLeft
	Cm = m.G1
	if Cm == 1 {
		f = F
		g = cV
		h = ax
		i = h2
		j = as
		k = at
		l = c
		n = E
		o = X
		p = au
		q = O
		r = Z
		s = J
		t = Y
		u = W
		v = Q
		w = R
		x = G
		y = H
		z = I
		A = K
		B = T
		C = P
		D = 26
		goto a
	}
	h3 = Cl
	goto kU
kV:
	*(*int32)(unsafe.Add(a, _consts[35])) = h3
	goto kW
dg:
	ob = 0
	oc = base.B2i32(cW&1 == ob)
	if oc == ob {
		goto kX
	}
	m.StepsLeft = b - 1
	Cp = Fn7914(m, cW)
	a = m.M
	b = m.StepsLeft
	oe = oc
	of = Cp
kY:
	Cq = *(*int32)(unsafe.Add(a, _consts[36]))
	cX = Cq
	h4 = oe
	L = of
	goto dh
kX:
	od = cW << 8
	oe = od
	of = od | 14
	goto kY
di:
	og = Cr
	goto dj
dk:
	Cs = m.G1
	if base.B2i32(Cs == 0)|base.B2i32(e == 27) != 0 {
		goto kZ
	}
	h5 = cX
k0:
	Cv = m.G1
	if Cv == 0 {
		goto k1
	}
k2:
	cY = h5
	goto dl
kZ:
	m.StepsLeft = b - 1
	Ct = Fn7908(m, 16854342, 5)
	a = m.M
	b = m.StepsLeft
	Cu = m.G1
	if Cu == 1 {
		f = F
		g = cX
		h = ax
		i = h4
		j = as
		k = at
		l = c
		n = E
		o = X
		p = au
		q = O
		r = Z
		s = J
		t = L
		u = W
		v = Q
		w = R
		x = G
		y = H
		z = I
		A = K
		B = T
		C = P
		D = 27
		goto a
	}
	h5 = Ct
	goto k0
k1:
	*(*int32)(unsafe.Add(a, _consts[36])) = h5
	goto k2
dm:
	oh = 0
	oi = base.B2i32(cY&1 == oh)
	if oi == oh {
		goto k3
	}
	m.StepsLeft = b - 1
	Cx = Fn7914(m, cY)
	a = m.M
	b = m.StepsLeft
	ok = oi
	ol = Cx
k4:
	Cy = *(*int32)(unsafe.Add(a, _consts[37]))
	cZ = Cy
	h6 = ok
	N = ol
	goto dn
k3:
	oj = cY << 8
	ok = oj
	ol = oj | 14
	goto k4
do:
	om = Cz
	goto dp
dq:
	CA = m.G1
	if base.B2i32(CA == 0)|base.B2i32(e == 28) != 0 {
		goto k5
	}
	h7 = cZ
k6:
	CD = m.G1
	if CD == 0 {
		goto k7
	}
k8:
	c0 = h7
	goto dr
k5:
	m.StepsLeft = b - 1
	CB = Fn7908(m, 16780334, 5)
	a = m.M
	b = m.StepsLeft
	CC = m.G1
	if CC == 1 {
		f = F
		g = cZ
		h = ax
		i = h6
		j = as
		k = at
		l = c
		n = E
		o = X
		p = au
		q = O
		r = Z
		s = J
		t = L
		u = N
		v = Q
		w = R
		x = G
		y = H
		z = I
		A = K
		B = T
		C = P
		D = 28
		goto a
	}
	h7 = CB
	goto k6
k7:
	*(*int32)(unsafe.Add(a, _consts[37])) = h7
	goto k8
ds:
	on = 0
	oo = base.B2i32(c0&1 == on)
	if oo == on {
		goto k9
	}
	m.StepsLeft = b - 1
	CF = Fn7914(m, c0)
	a = m.M
	b = m.StepsLeft
	oq = oo
	or = CF
la:
	CG = *(*int32)(unsafe.Add(a, _consts[38]))
	c1 = CG
	h8 = oq
	U = or
	goto dt
k9:
	op = c0 << 8
	oq = op
	or = op | 14
	goto la
du:
	os = CH
	goto dv
dw:
	CI = m.G1
	if base.B2i32(CI == 0)|base.B2i32(e == 29) != 0 {
		goto lb
	}
	h9 = c1
lc:
	CL = m.G1
	if CL == 0 {
		goto ld
	}
le:
	b2 = h9
	goto dx
lb:
	m.StepsLeft = b - 1
	CJ = Fn7908(m, 16852531, 7)
	a = m.M
	b = m.StepsLeft
	CK = m.G1
	if CK == 1 {
		f = F
		g = c1
		h = ax
		i = h8
		j = as
		k = at
		l = c
		n = E
		o = X
		p = au
		q = O
		r = Z
		s = J
		t = L
		u = N
		v = Q
		w = R
		x = G
		y = H
		z = I
		A = K
		B = U
		C = P
		D = 29
		goto a
	}
	h9 = CJ
	goto lc
ld:
	*(*int32)(unsafe.Add(a, _consts[38])) = h9
	goto le
dy:
	ot = 1
	ou = 0
	ov = base.B2i32(b2&ot == ou)
	if ov == ou {
		goto lf
	}
	m.StepsLeft = b - 1
	CN = Fn7914(m, b2)
	a = m.M
	b = m.StepsLeft
	ox = ov
	oy = CN
lg:
	ia = ox
	aF = ot
	V = oy
	goto dz
lf:
	ow = b2 << 8
	ox = ow
	oy = ow | 14
	goto lg
dA:
	oz = 1
	m.StepsLeft = b - 1
	CP = Fn7534(m, c, 16975099, oz)
	a = m.M
	b = m.StepsLeft
	CQ = m.G1
	if CQ == oz {
		f = F
		g = b2
		h = ax
		i = ia
		j = as
		k = at
		l = c
		n = E
		o = X
		p = au
		q = O
		r = Z
		s = J
		t = L
		u = N
		v = aF
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = P
		D = 30
		goto a
	}
	oA = CP
	goto dB
dC:
	oB = *(*int32)(unsafe.Add(a, uint32(E)))
	if oB&8192 == 0 {
		goto lh
	}
	if oB&4161536 != 98304 {
		goto li
	}
	oC = E + 12
lj:
	ib = *(*int32)(unsafe.Add(a, uint32(oC)))
	CU = int32(*(*uint8)(unsafe.Add(a, uint32(ib)+1)))
	if CU&32 == 0 {
		goto lk
	}
	oE = ib + 12
	CW = *(*int32)(unsafe.Add(a, uint32(oE)))
	if J == CW {
		oF = oE
		goto aa
	}
	aI = ax
	aJ = 16957066
	aK = aF
c:
	oQ = 0
	oR = oQ
	oS = aI
	oT = oQ
	S = E + 12
	aa = aJ
	ab = aK
	ac = E + 20
	goto dD
aa:
	b3 = 16957066
	eK = *(*int32)(unsafe.Add(a, uint32(oF+4)))
	m.StepsLeft = b - 1
	CX = Fn7914(m, 42)
	a = m.M
	b = m.StepsLeft
	if CX != eK {
		aI = eK
		aJ = b3
		aK = aF
		goto c
	}
	CY = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if CY&32 != 0 {
		goto ll
	}
	CZ = *(*int32)(unsafe.Add(a, uint32(E+20)))
	oG = CZ
lm:
	ic = *(*int32)(unsafe.Add(a, uint32(oG+4)))
	C0 = int32(*(*uint8)(unsafe.Add(a, uint32(ic)+1)))
	if C0&32 == 0 {
		goto ln
	}
	oI = ic + 12
	C2 = *(*int32)(unsafe.Add(a, uint32(oI)))
	if L != C2 {
		aI = eK
		aJ = b3
		aK = aF
		goto c
	}
	oJ = oI
lo:
	eL = *(*int32)(unsafe.Add(a, uint32(oJ+4)))
	m.StepsLeft = b - 1
	C3 = Fn7914(m, 134)
	a = m.M
	b = m.StepsLeft
	if C3 != eL {
		aI = eL
		aJ = b3
		aK = aF
		goto c
	}
	C4 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if C4&32 != 0 {
		goto lp
	}
	C5 = *(*int32)(unsafe.Add(a, uint32(E+20)))
	oK = C5
lq:
	id = *(*int32)(unsafe.Add(a, uint32(oK+8)))
	C6 = int32(*(*uint8)(unsafe.Add(a, uint32(id)+1)))
	if C6&32 == 0 {
		goto lr
	}
	oM = id + 12
	C8 = *(*int32)(unsafe.Add(a, uint32(oM)))
	if N != C8 {
		aI = eL
		aJ = b3
		aK = aF
		goto c
	}
	oN = oM
ls:
	ie = *(*int32)(unsafe.Add(a, uint32(oN+4)))
	m.StepsLeft = b - 1
	oO = Fn7914(m, 38)
	a = m.M
	b = m.StepsLeft
	C9 = base.B2i32(oO != ie)
	if oO != ie {
		goto lt
	}
	oP = 16956004
lu:
	aI = ie
	aJ = oP
	aK = C9
	goto c
lv:
	CT = *(*int32)(unsafe.Add(a, uint32(E+20)))
	oC = CT
	goto lj
lh:
	CS = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if CS == 3 {
		goto lv
	}
	aI = ax
	aJ = 16957066
	aK = aF
	goto c
li:
	aI = ax
	aJ = 16957066
	aK = aF
	goto c
lk:
	oD = *(*int32)(unsafe.Add(a, uint32(ib+20)))
	CV = *(*int32)(unsafe.Add(a, uint32(oD)))
	if J == CV {
		oF = oD
		goto aa
	}
	aI = ax
	aJ = 16957066
	aK = aF
	goto c
ll:
	oG = E + 12
	goto lm
ln:
	oH = *(*int32)(unsafe.Add(a, uint32(ic+20)))
	C1 = *(*int32)(unsafe.Add(a, uint32(oH)))
	if L == C1 {
		oJ = oH
		goto lo
	}
	aI = eK
	aJ = b3
	aK = aF
	goto c
lp:
	oK = E + 12
	goto lq
lr:
	oL = *(*int32)(unsafe.Add(a, uint32(id+20)))
	C7 = *(*int32)(unsafe.Add(a, uint32(oL)))
	if N == C7 {
		oN = oL
		goto ls
	}
	aI = eL
	aJ = b3
	aK = aF
	goto c
lt:
	oP = 16957066
	goto lu
dF:
	oW = *(*int32)(unsafe.Add(a, uint32(E)))
	ig = oW & 8192
	aO = oW
	goto dG
dH:
	if ig == 0 {
		goto lw
	}
	oY = base.B2i32(aN < int32(uint32(aO)>>15)&127)
	if aN < int32(uint32(aO)>>15)&127 {
		ak = bf
		ag = aN
		eU = S
		ai = c2
		iA = oY
		al = aV
		goto C
	}
	oZ = S
	o0 = oY
lx:
	eN = oZ
	bh = o0
	goto dI
lw:
	oX = *(*int32)(unsafe.Add(a, uint32(S)))
	Dc = base.B2i32(oX <= aN)
	if oX <= aN {
		oZ = Dc
		o0 = eM
		goto lx
	}
	Dd = *(*int32)(unsafe.Add(a, uint32(ac)))
	ak = bf
	ag = aN
	eU = Dd
	ai = c2
	iA = eM
	al = aV
	goto C
dJ:
	o1 = 1
	m.StepsLeft = b - 1
	Df = Fn7534(m, c, 16975013, o1)
	a = m.M
	b = m.StepsLeft
	Dg = m.G1
	if Dg == o1 {
		f = bf
		g = aN
		h = eN
		i = c2
		j = bh
		k = S
		l = c
		n = E
		o = aO
		p = bg
		q = aa
		r = aV
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 31
		goto a
	}
	o2 = Df
	goto dK
dL:
	Di = *(*int32)(unsafe.Add(a, uint32(bf)))
	eO = base.B2i32(Di&31 != 12)
	goto dM
dN:
	if eO != 0 {
		eT = bf
		iw = aN
		ix = eN
		iy = eO
		iz = aV
		goto d9
	}
	o3 = bf + 16
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	o5 = o4 & -2
	o6 = o3
	ih = o5
	bJ = o5
	bK = o4
	goto dO
dP:
	c3 = ih
ly:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Dl = base.B2i32(c3 == 18068064)
	if c3 == 18068064 {
		o8 = Dl
		il = c3
		goto dU
	}
	o7 = c3 + 52
	ii = *(*int32)(unsafe.Add(a, uint32(o7)))
	if ii != 0 {
		c3 = ii
		goto ly
	}
	ij = o7
	ik = ii
	goto dQ
dR:
	m.StepsLeft = b - 1
	Fn3988(m, bJ, 18068064)
	a = m.M
	b = m.StepsLeft
	Dn = m.G1
	if Dn == 1 {
		f = ij
		g = ik
		h = bJ
		i = bK
		j = bh
		k = S
		l = c
		n = E
		o = aO
		p = bg
		q = aa
		r = aV
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 32
		goto a
	}
	goto dS
dT:
	base.Wasm_trap_unreachable()
	for {
	}
dV:
	if bK&1 == 0 {
		goto lz
	}
	im = aV
lA:
	Dr = *(*int32)(unsafe.Add(a, uint32(im+16)))
	Ds = *(*int32)(unsafe.Add(a, uint32(Dr+8)))
	eP = Ds
	c4 = im
	goto dW
lz:
	Dq = *(*int32)(unsafe.Add(a, uint32(aV)))
	im = Dq
	goto lA
dX:
	m.StepsLeft = b - 1
	Du = Fn6420(m, eP)
	a = m.M
	b = m.StepsLeft
	Dv = m.G1
	if Dv == 1 {
		f = eP
		g = il
		h = bJ
		i = bK
		j = bh
		k = S
		l = c
		n = E
		o = aO
		p = bg
		q = aa
		r = c4
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 33
		goto a
	}
	bL = Du
	goto dY
dZ:
	eQ = eP
	goto d0
d1:
	if eQ != 0 {
		iu = eQ
		iv = bL
		goto d5
	}
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+1)))
	Dy = base.B2i32(o9&32 == 0)
	if o9&32 == 0 {
		goto lB
	}
	pb = Dy
	in = bL + 12
lC:
	No = *(*int64)(unsafe.Add(a, uint32(in)))
	*(*int64)(unsafe.Add(a, uint32(ay))) = No
	io = pb
	ip = in
	goto d2
lB:
	pa = bL + 20
	Dz = *(*int32)(unsafe.Add(a, uint32(pa)))
	pb = pa
	in = Dz
	goto lC
d3:
	pc = 0
	DB = m.G1
	if DB == 2 {
		goto lD
	}
	iq = c
	ir = 16993013
	c5 = ay
	pd = pc
lE:
	DK = m.G1
	if DK == 2 {
		goto lF
	}
	pe = pc
lG:
	DR = m.G1
	if DR == 0 {
		goto lH
	}
	it = pd
lI:
	DT = m.G1
	pf = 0
	if base.B2i32(DT == pf)|base.B2i32(pe == pf) != 0 {
		goto lJ
	}
	pg = c5
lK:
	DW = m.G1
	if DW == 0 {
		goto lL
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	D6 = m.G1
	if D6 == 1 {
		f = io
		g = ip
		h = bJ
		i = bK
		j = bh
		k = S
		l = c
		n = E
		o = aO
		p = bg
		q = aa
		r = c4
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 34
		goto a
	}
	pi = ph
	goto d4
lD:
	DC = m.G2
	DD = m.G2
	DE = *(*int32)(unsafe.Add(a, uint32(DD)))
	*(*int32)(unsafe.Add(a, uint32(DC))) = DE - 16
	DF = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(DF)))
	DG = *(*int32)(unsafe.Add(a, uint32(eR)))
	DH = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	DI = *(*int32)(unsafe.Add(a, uint32(eR)+8))
	DJ = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	iq = DG
	ir = DH
	c5 = DI
	pd = DJ
	goto lE
lM:
	DX = m.G2
	DY = *(*int32)(unsafe.Add(a, uint32(DX)))
	*(*int32)(unsafe.Add(a, uint32(DY))) = 0
	DZ = m.G2
	D0 = m.G2
	D1 = *(*int32)(unsafe.Add(a, uint32(D0)))
	*(*int32)(unsafe.Add(a, uint32(DZ))) = D1 + 4
	D2 = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(D2)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = iq
	*(*int32)(unsafe.Add(a, uint32(eS)+4)) = ir
	*(*int32)(unsafe.Add(a, uint32(eS)+8)) = c5
	*(*int32)(unsafe.Add(a, uint32(eS)+12)) = it
	D3 = m.G2
	D4 = m.G2
	D5 = *(*int32)(unsafe.Add(a, uint32(D4)))
	*(*int32)(unsafe.Add(a, uint32(D3))) = D5 + 16
	ph = 0
	goto ab
lF:
	DL = m.G2
	DM = m.G2
	DN = *(*int32)(unsafe.Add(a, uint32(DM)))
	*(*int32)(unsafe.Add(a, uint32(DL))) = DN - 4
	DO = m.G2
	DP = *(*int32)(unsafe.Add(a, uint32(DO)))
	DQ = *(*int32)(unsafe.Add(a, uint32(DP)))
	pe = DQ
	goto lG
lH:
	DS = m.G0
	is = DS - 16
	m.G0 = is
	*(*int32)(unsafe.Add(a, uint32(is)+12)) = c5
	it = is
	goto lI
lJ:
	m.StepsLeft = b - 1
	DU = Fn7409(m, iq, ir, c5)
	a = m.M
	b = m.StepsLeft
	DV = m.G1
	if DV == 1 {
		goto lM
	}
	pg = DU
	goto lK
lL:
	m.G0 = it + 16
	ph = pg
	goto ab
d6:
	pj = 1
	m.StepsLeft = b - 1
	D8 = Fn7534(m, c, 16940310, pj)
	a = m.M
	b = m.StepsLeft
	D9 = m.G1
	if D9 == pj {
		f = iu
		g = iv
		h = bJ
		i = bK
		j = bh
		k = S
		l = c
		n = E
		o = aO
		p = bg
		q = aa
		r = c4
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 35
		goto a
	}
	pk = D8
	goto d7
d8:
	m.G0 = ay + 80
	m.StepsLeft = b
	return c
ea:
	m.StepsLeft = b - 1
	Fn3989(m, eT, 16891610)
	a = m.M
	b = m.StepsLeft
	Ec = m.G1
	if Ec == 1 {
		f = eT
		g = iw
		h = ix
		i = iy
		j = bh
		k = S
		l = c
		n = E
		o = aO
		p = bg
		q = aa
		r = iz
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 36
		goto a
	}
	goto eb
ec:
	base.Wasm_trap_unreachable()
	for {
	}
ed:
	eV = *(*int32)(unsafe.Add(a, uint32(eU+ai)))
	pl = *(*int32)(unsafe.Add(a, uint32(eV)))
	if pl&8192 == 0 {
		goto lN
	}
	iC = eV + 12
	pn = *(*int32)(unsafe.Add(a, uint32(iC)))
	if pl&4128768 != 0 {
		po = pn
		iD = iC
		goto ac
	}
	eW = pn
	iE = iC
	iF = 2
ad:
	iG = eW
	bM = base.B2i32(eW != G)
	d = iF
	am = iE
	goto ee
ac:
	Eg = *(*int32)(unsafe.Add(a, uint32(iD+4)))
	eW = po
	iE = iD
	iF = Eg
	goto ad
lN:
	iB = *(*int32)(unsafe.Add(a, uint32(eV+20)))
	pm = *(*int32)(unsafe.Add(a, uint32(iB)))
	Ef = *(*int32)(unsafe.Add(a, uint32(eV+12)))
	if 1 < Ef {
		po = pm
		iD = iB
		goto ac
	}
	eW = pm
	iE = iB
	iF = 2
	goto ad
ef:
	if bM != 0 {
		e5 = iG
		goto eo
	}
	eX = base.B2i32(d == 2)
	goto eg
eh:
	if eX != 0 {
		iV = eX
		goto el
	}
	c6 = 0
	Ej = m.G0
	iH = Ej - 16
	if d == c6 {
		goto u
	}
	if d&3 != 0 {
		goto u
	}
	Ek = *(*int32)(unsafe.Add(a, uint32(d)))
	if Ek&31 != 20 {
		goto u
	}
	El = *(*int32)(unsafe.Add(a, uint32(d+16)))
	iM = El
ae:
	e0 = iM
	goto ei
u:
	if 44799 < uint32(d) {
		goto lO
	}
	pp = 8
lP:
	eY = int32(uint32(d) >> (uint(pp) % 32))
	if eY == 0 {
		iL = c6
		goto af
	}
	Em = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Em) <= uint32(eY) {
		iL = c6
		goto af
	}
	iI = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(iH)+12)) = iI
	pq = iI + 20
	En = int32(*(*uint8)(unsafe.Add(a, uint32(iI+16))))
	if En&1 == 0 {
		goto lQ
	}
	iJ = pq
lR:
	pr = int32(uint32(eY) >> 9)
	Ep = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if uint32(Ep) <= uint32(pr) {
		eZ = c6
		goto ag
	}
	Eq = *(*int32)(unsafe.Add(a, uint32(iJ+4)))
	iK = *(*int32)(unsafe.Add(a, uint32(Eq+pr<<2)))
	if iK == 0 {
		eZ = c6
		goto ag
	}
	ps = iK + 20
	Er = int32(*(*uint8)(unsafe.Add(a, uint32(iK+16))))
	if Er&1 != 0 {
		goto lS
	}
	Es = *(*int32)(unsafe.Add(a, uint32(ps)))
	pt = Es
lT:
	eZ = pt + eY&511<<3 + 8
ag:
	*(*int32)(unsafe.Add(a, uint32(iH)+8)) = iH + 12
	if eZ == 0 {
		goto lU
	}
	Et = *(*int32)(unsafe.Add(a, uint32(eZ+4)))
	iL = Et
af:
	iM = iL
	goto ae
lO:
	pp = 12
	goto lP
lQ:
	Eo = *(*int32)(unsafe.Add(a, uint32(pq)))
	iJ = Eo
	goto lR
lS:
	pt = ps
	goto lT
lU:
	iM = 0
	goto ae
ej:
	iN = 0
	Ev = m.G1
	if Ev == 2 {
		goto lV
	}
	iP = c
	aW = e0
	pu = iN
lW:
	ED = m.G1
	if ED == 2 {
		goto lX
	}
	iQ = iN
lY:
	EK = m.G1
	if EK == 0 {
		goto lZ
	}
	pv = iN
	e1 = pu
l0:
	EM = m.G1
	if EM == 0 {
		goto l1
	}
l2:
	EO = m.G1
	pw = 0
	if base.B2i32(EO == pw)|base.B2i32(iQ == pw) != 0 {
		goto l3
	}
	iS = aW
l4:
	ER = m.G1
	if ER == 0 {
		goto l5
	}
l6:
	e2 = iS
l7:
	ES = m.G1
	if base.B2i32(ES == 0)|base.B2i32(iQ == 1) != 0 {
		goto l8
	}
	py = e2
l9:
	EV = m.G1
	if EV == 0 {
		goto ma
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	E5 = m.G1
	if E5 == 1 {
		f = ak
		g = ag
		h = e0
		i = ai
		j = bM
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 37
		goto a
	}
	iU = pB
	goto ek
lV:
	Ew = m.G2
	Ex = m.G2
	Ey = *(*int32)(unsafe.Add(a, uint32(Ex)))
	*(*int32)(unsafe.Add(a, uint32(Ew))) = Ey - 12
	Ez = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(Ez)))
	EA = *(*int32)(unsafe.Add(a, uint32(iO)))
	EB = *(*int32)(unsafe.Add(a, uint32(iO)+4))
	EC = *(*int32)(unsafe.Add(a, uint32(iO)+8))
	iP = EA
	aW = EB
	pu = EC
	goto lW
ai:
	EW = m.G2
	EX = *(*int32)(unsafe.Add(a, uint32(EW)))
	*(*int32)(unsafe.Add(a, uint32(EX))) = pA
	EY = m.G2
	EZ = m.G2
	E0 = *(*int32)(unsafe.Add(a, uint32(EZ)))
	*(*int32)(unsafe.Add(a, uint32(EY))) = E0 + 4
	E1 = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(E1)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iP
	*(*int32)(unsafe.Add(a, uint32(iT)+4)) = pz
	*(*int32)(unsafe.Add(a, uint32(iT)+8)) = e1
	E2 = m.G2
	E3 = m.G2
	E4 = *(*int32)(unsafe.Add(a, uint32(E3)))
	*(*int32)(unsafe.Add(a, uint32(E2))) = E4 + 12
	pB = 0
	goto ah
lX:
	EE = m.G2
	EF = m.G2
	EG = *(*int32)(unsafe.Add(a, uint32(EF)))
	*(*int32)(unsafe.Add(a, uint32(EE))) = EG - 4
	EH = m.G2
	EI = *(*int32)(unsafe.Add(a, uint32(EH)))
	EJ = *(*int32)(unsafe.Add(a, uint32(EI)))
	iQ = EJ
	goto lY
lZ:
	EL = m.G0
	iR = EL - 16
	m.G0 = iR
	*(*int32)(unsafe.Add(a, uint32(iR)+12)) = aW
	pv = base.B2i32(aW == 0)
	e1 = iR
	goto l0
l1:
	if pv != 0 {
		goto aj
	}
	if aW&3 != 0 {
		goto aj
	}
	EN = *(*int32)(unsafe.Add(a, uint32(aW)))
	if EN&31 == 5 {
		e2 = aW
		goto l7
	}
aj:
	goto l2
l3:
	m.StepsLeft = b - 1
	EP = Fn6063(m, aW, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	EQ = m.G1
	if EQ == 1 {
		pz = aW
		pA = 0
		goto ai
	}
	iS = EP
	goto l4
l5:
	*(*int32)(unsafe.Add(a, uint32(e1)+12)) = iS
	goto l6
l8:
	m.StepsLeft = b - 1
	ET = Fn7602(m, iP, e2)
	a = m.M
	b = m.StepsLeft
	px = 1
	EU = m.G1
	if EU == px {
		pz = e2
		pA = px
		goto ai
	}
	py = ET
	goto l9
ma:
	m.G0 = e1 + 16
	pB = py
	goto ah
em:
	pC = 0
	E8 = m.G1
	if E8 == 2 {
		goto mb
	}
	iX = c
	c7 = 16912217
	iY = pC
mc:
	Fg = m.G1
	if Fg == 2 {
		goto md
	}
	iZ = pC
me:
	Fn = m.G1
	if Fn == 0 {
		goto mf
	}
	e3 = iX
mg:
	Fp = m.G1
	pD = 0
	if base.B2i32(Fp == pD)|base.B2i32(iZ == pD) != 0 {
		goto mh
	}
mi:
	Fr = m.G1
	if Fr == 0 {
		goto mj
	}
	e4 = e3
mk:
	Fs = m.G1
	if Fs == 0 {
		goto ml
	}
	i0 = iY
mm:
	Fu = m.G1
	if base.B2i32(Fu == 0)|base.B2i32(iZ == 1) != 0 {
		goto mn
	}
	pG = e4
mo:
	Fx = m.G1
	if Fx == 0 {
		goto mp
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	FH = m.G1
	if FH == 1 {
		f = ak
		g = ag
		h = iV
		i = ai
		j = bM
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 38
		goto a
	}
	i2 = pK
	goto en
mb:
	E9 = m.G2
	Fa = m.G2
	Fb = *(*int32)(unsafe.Add(a, uint32(Fa)))
	*(*int32)(unsafe.Add(a, uint32(E9))) = Fb - 12
	Fc = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(Fc)))
	Fd = *(*int32)(unsafe.Add(a, uint32(iW)))
	Fe = *(*int32)(unsafe.Add(a, uint32(iW)+4))
	Ff = *(*int32)(unsafe.Add(a, uint32(iW)+8))
	iX = Fd
	c7 = Fe
	iY = Ff
	goto mc
al:
	Fy = m.G2
	Fz = *(*int32)(unsafe.Add(a, uint32(Fy)))
	*(*int32)(unsafe.Add(a, uint32(Fz))) = pJ
	FA = m.G2
	FB = m.G2
	FC = *(*int32)(unsafe.Add(a, uint32(FB)))
	*(*int32)(unsafe.Add(a, uint32(FA))) = FC + 4
	FD = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(FD)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = pH
	*(*int32)(unsafe.Add(a, uint32(i1)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(i1)+8)) = pI
	FE = m.G2
	FF = m.G2
	FG = *(*int32)(unsafe.Add(a, uint32(FF)))
	*(*int32)(unsafe.Add(a, uint32(FE))) = FG + 12
	pK = 0
	goto ak
md:
	Fh = m.G2
	Fi = m.G2
	Fj = *(*int32)(unsafe.Add(a, uint32(Fi)))
	*(*int32)(unsafe.Add(a, uint32(Fh))) = Fj - 4
	Fk = m.G2
	Fl = *(*int32)(unsafe.Add(a, uint32(Fk)))
	Fm = *(*int32)(unsafe.Add(a, uint32(Fl)))
	iZ = Fm
	goto me
mf:
	if c7 != 0 {
		e4 = iX
		goto mk
	}
	Fo = *(*int32)(unsafe.Add(a, _consts[25]))
	e3 = Fo
	goto mg
mh:
	pE = 0
	m.StepsLeft = b - 1
	Fn3962(m, e3, 16845058, pE)
	a = m.M
	b = m.StepsLeft
	Fq = m.G1
	if Fq == 1 {
		pH = e3
		pI = iY
		pJ = pE
		goto al
	}
	goto mi
mj:
	base.Wasm_trap_unreachable()
	for {
	}
ml:
	m.StepsLeft = b - 1
	Ft = Fn9825(m, c7)
	a = m.M
	b = m.StepsLeft
	i0 = Ft
	goto mm
mn:
	m.StepsLeft = b - 1
	Fv = Fn7534(m, e4, c7, i0)
	a = m.M
	b = m.StepsLeft
	pF = 1
	Fw = m.G1
	if Fw == pF {
		pH = e4
		pI = i0
		pJ = pF
		goto al
	}
	pG = Fv
	goto mo
mp:
	pK = pG
	goto ak
ep:
	aX = bM
	goto eq
er:
	if aX != 0 {
		fe = e5
		goto eE
	}
	e6 = base.B2i32(d == 2)
	goto es
et:
	if e6 != 0 {
		ji = e6
		goto ez
	}
	c8 = 0
	FM = m.G0
	i3 = FM - 16
	if d == c8 {
		goto v
	}
	if d&3 != 0 {
		goto v
	}
	FN = *(*int32)(unsafe.Add(a, uint32(d)))
	if FN&31 != 20 {
		goto v
	}
	FO = *(*int32)(unsafe.Add(a, uint32(d+16)))
	i8 = FO
am:
	e9 = i8
	goto eu
v:
	if 44799 < uint32(d) {
		goto mq
	}
	pL = 8
mr:
	e7 = int32(uint32(d) >> (uint(pL) % 32))
	if e7 == 0 {
		i7 = c8
		goto an
	}
	FP = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(FP) <= uint32(e7) {
		i7 = c8
		goto an
	}
	i4 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(i3)+12)) = i4
	pM = i4 + 20
	FQ = int32(*(*uint8)(unsafe.Add(a, uint32(i4+16))))
	if FQ&1 == 0 {
		goto ms
	}
	i5 = pM
mt:
	pN = int32(uint32(e7) >> 9)
	FS = *(*int32)(unsafe.Add(a, uint32(i5)))
	if uint32(FS) <= uint32(pN) {
		e8 = c8
		goto ao
	}
	FT = *(*int32)(unsafe.Add(a, uint32(i5+4)))
	i6 = *(*int32)(unsafe.Add(a, uint32(FT+pN<<2)))
	if i6 == 0 {
		e8 = c8
		goto ao
	}
	pO = i6 + 20
	FU = int32(*(*uint8)(unsafe.Add(a, uint32(i6+16))))
	if FU&1 != 0 {
		goto mu
	}
	FV = *(*int32)(unsafe.Add(a, uint32(pO)))
	pP = FV
mv:
	e8 = pP + e7&511<<3 + 8
ao:
	*(*int32)(unsafe.Add(a, uint32(i3)+8)) = i3 + 12
	if e8 == 0 {
		goto mw
	}
	FW = *(*int32)(unsafe.Add(a, uint32(e8+4)))
	i7 = FW
an:
	i8 = i7
	goto am
mq:
	pL = 12
	goto mr
ms:
	FR = *(*int32)(unsafe.Add(a, uint32(pM)))
	i5 = FR
	goto mt
mu:
	pP = pO
	goto mv
mw:
	i8 = 0
	goto am
ev:
	i9 = 0
	FY = m.G1
	if FY == 2 {
		goto mx
	}
	jb = c
	aY = e9
	pQ = i9
my:
	F6 = m.G1
	if F6 == 2 {
		goto mz
	}
	jc = i9
mA:
	Gd = m.G1
	if Gd == 0 {
		goto mB
	}
	pR = i9
	fa = pQ
mC:
	Gf = m.G1
	if Gf == 0 {
		goto mD
	}
mE:
	Gh = m.G1
	pS = 0
	if base.B2i32(Gh == pS)|base.B2i32(jc == pS) != 0 {
		goto mF
	}
	je = aY
mG:
	Gk = m.G1
	if Gk == 0 {
		goto mH
	}
mI:
	fb = je
mJ:
	Gl = m.G1
	if base.B2i32(Gl == 0)|base.B2i32(jc == 1) != 0 {
		goto mK
	}
	pU = fb
mL:
	Go = m.G1
	if Go == 0 {
		goto mM
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Gy = m.G1
	if Gy == 1 {
		f = ak
		g = ag
		h = e9
		i = ai
		j = aX
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 39
		goto a
	}
	jg = pX
	goto ew
mx:
	FZ = m.G2
	F0 = m.G2
	F1 = *(*int32)(unsafe.Add(a, uint32(F0)))
	*(*int32)(unsafe.Add(a, uint32(FZ))) = F1 - 12
	F2 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(F2)))
	F3 = *(*int32)(unsafe.Add(a, uint32(ja)))
	F4 = *(*int32)(unsafe.Add(a, uint32(ja)+4))
	F5 = *(*int32)(unsafe.Add(a, uint32(ja)+8))
	jb = F3
	aY = F4
	pQ = F5
	goto my
aq:
	Gp = m.G2
	Gq = *(*int32)(unsafe.Add(a, uint32(Gp)))
	*(*int32)(unsafe.Add(a, uint32(Gq))) = pW
	Gr = m.G2
	Gs = m.G2
	Gt = *(*int32)(unsafe.Add(a, uint32(Gs)))
	*(*int32)(unsafe.Add(a, uint32(Gr))) = Gt + 4
	Gu = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(Gu)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jb
	*(*int32)(unsafe.Add(a, uint32(jf)+4)) = pV
	*(*int32)(unsafe.Add(a, uint32(jf)+8)) = fa
	Gv = m.G2
	Gw = m.G2
	Gx = *(*int32)(unsafe.Add(a, uint32(Gw)))
	*(*int32)(unsafe.Add(a, uint32(Gv))) = Gx + 12
	pX = 0
	goto ap
mz:
	F7 = m.G2
	F8 = m.G2
	F9 = *(*int32)(unsafe.Add(a, uint32(F8)))
	*(*int32)(unsafe.Add(a, uint32(F7))) = F9 - 4
	Ga = m.G2
	Gb = *(*int32)(unsafe.Add(a, uint32(Ga)))
	Gc = *(*int32)(unsafe.Add(a, uint32(Gb)))
	jc = Gc
	goto mA
mB:
	Ge = m.G0
	jd = Ge - 16
	m.G0 = jd
	*(*int32)(unsafe.Add(a, uint32(jd)+12)) = aY
	pR = base.B2i32(aY == 0)
	fa = jd
	goto mC
mD:
	if pR != 0 {
		goto ar
	}
	if aY&3 != 0 {
		goto ar
	}
	Gg = *(*int32)(unsafe.Add(a, uint32(aY)))
	if Gg&31 == 5 {
		fb = aY
		goto mJ
	}
ar:
	goto mE
mF:
	m.StepsLeft = b - 1
	Gi = Fn6063(m, aY, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	Gj = m.G1
	if Gj == 1 {
		pV = aY
		pW = 0
		goto aq
	}
	je = Gi
	goto mG
mH:
	*(*int32)(unsafe.Add(a, uint32(fa)+12)) = je
	goto mI
mK:
	m.StepsLeft = b - 1
	Gm = Fn7602(m, jb, fb)
	a = m.M
	b = m.StepsLeft
	pT = 1
	Gn = m.G1
	if Gn == pT {
		pV = fb
		pW = pT
		goto aq
	}
	pU = Gm
	goto mL
mM:
	m.G0 = fa + 16
	pX = pU
	goto ap
ex:
	m.StepsLeft = b - 1
	GA = Fn7534(m, c, 16955982, 4)
	a = m.M
	b = m.StepsLeft
	GB = m.G1
	if GB == 1 {
		f = ak
		g = ag
		h = jg
		i = ai
		j = aX
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 40
		goto a
	}
	jh = GA
	goto ey
eA:
	pY = 0
	GE = m.G1
	if GE == 2 {
		goto mN
	}
	jk = c
	c9 = 16912217
	jl = pY
mO:
	GM = m.G1
	if GM == 2 {
		goto mP
	}
	jm = pY
mQ:
	GT = m.G1
	if GT == 0 {
		goto mR
	}
	fc = jk
mS:
	GV = m.G1
	pZ = 0
	if base.B2i32(GV == pZ)|base.B2i32(jm == pZ) != 0 {
		goto mT
	}
mU:
	GX = m.G1
	if GX == 0 {
		goto mV
	}
	fd = fc
mW:
	GY = m.G1
	if GY == 0 {
		goto mX
	}
	jn = jl
mY:
	G3 = m.G1
	if base.B2i32(G3 == 0)|base.B2i32(jm == 1) != 0 {
		goto mZ
	}
	p2 = fd
m0:
	G6 = m.G1
	if G6 == 0 {
		goto m1
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Hg = m.G1
	if Hg == 1 {
		f = ak
		g = ag
		h = ji
		i = ai
		j = aX
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 41
		goto a
	}
	jp = p6
	goto eB
mN:
	GF = m.G2
	GG = m.G2
	GH = *(*int32)(unsafe.Add(a, uint32(GG)))
	*(*int32)(unsafe.Add(a, uint32(GF))) = GH - 12
	GI = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(GI)))
	GJ = *(*int32)(unsafe.Add(a, uint32(jj)))
	GK = *(*int32)(unsafe.Add(a, uint32(jj)+4))
	GL = *(*int32)(unsafe.Add(a, uint32(jj)+8))
	jk = GJ
	c9 = GK
	jl = GL
	goto mO
at:
	G7 = m.G2
	G8 = *(*int32)(unsafe.Add(a, uint32(G7)))
	*(*int32)(unsafe.Add(a, uint32(G8))) = p5
	G9 = m.G2
	Ha = m.G2
	Hb = *(*int32)(unsafe.Add(a, uint32(Ha)))
	*(*int32)(unsafe.Add(a, uint32(G9))) = Hb + 4
	Hc = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(Hc)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = p3
	*(*int32)(unsafe.Add(a, uint32(jo)+4)) = c9
	*(*int32)(unsafe.Add(a, uint32(jo)+8)) = p4
	Hd = m.G2
	He = m.G2
	Hf = *(*int32)(unsafe.Add(a, uint32(He)))
	*(*int32)(unsafe.Add(a, uint32(Hd))) = Hf + 12
	p6 = 0
	goto as
mP:
	GN = m.G2
	GO = m.G2
	GP = *(*int32)(unsafe.Add(a, uint32(GO)))
	*(*int32)(unsafe.Add(a, uint32(GN))) = GP - 4
	GQ = m.G2
	GR = *(*int32)(unsafe.Add(a, uint32(GQ)))
	GS = *(*int32)(unsafe.Add(a, uint32(GR)))
	jm = GS
	goto mQ
mR:
	if c9 != 0 {
		fd = jk
		goto mW
	}
	GU = *(*int32)(unsafe.Add(a, _consts[25]))
	fc = GU
	goto mS
mT:
	p0 = 0
	m.StepsLeft = b - 1
	Fn3962(m, fc, 16845058, p0)
	a = m.M
	b = m.StepsLeft
	GW = m.G1
	if GW == 1 {
		p3 = fc
		p4 = jl
		p5 = p0
		goto at
	}
	goto mU
mV:
	base.Wasm_trap_unreachable()
	for {
	}
mX:
	m.StepsLeft = b - 1
	GZ = Fn9825(m, c9)
	a = m.M
	b = m.StepsLeft
	jn = GZ
	goto mY
mZ:
	m.StepsLeft = b - 1
	G4 = Fn7534(m, fd, c9, jn)
	a = m.M
	b = m.StepsLeft
	p1 = 1
	G5 = m.G1
	if G5 == p1 {
		p3 = fd
		p4 = jn
		p5 = p1
		goto at
	}
	p2 = G4
	goto m0
m1:
	p6 = p2
	goto as
eC:
	m.StepsLeft = b - 1
	Hi = Fn7534(m, c, 16955982, 4)
	a = m.M
	b = m.StepsLeft
	Hj = m.G1
	if Hj == 1 {
		f = ak
		g = ag
		h = jp
		i = ai
		j = aX
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 42
		goto a
	}
	jq = Hi
	goto eD
eF:
	b4 = aX
	goto eG
eH:
	if b4 != 0 {
		fl = fe
		goto eQ
	}
	ff = base.B2i32(d == 2)
	goto eI
eJ:
	if ff != 0 {
		jE = ff
		goto eN
	}
	da = 0
	Ho = m.G0
	jr = Ho - 16
	if d == da {
		goto w
	}
	if d&3 != 0 {
		goto w
	}
	Hp = *(*int32)(unsafe.Add(a, uint32(d)))
	if Hp&31 != 20 {
		goto w
	}
	Hq = *(*int32)(unsafe.Add(a, uint32(d+16)))
	jw = Hq
au:
	fi = jw
	goto eK
w:
	if 44799 < uint32(d) {
		goto m2
	}
	p7 = 8
m3:
	fg = int32(uint32(d) >> (uint(p7) % 32))
	if fg == 0 {
		jv = da
		goto av
	}
	Hr = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Hr) <= uint32(fg) {
		jv = da
		goto av
	}
	js = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(jr)+12)) = js
	p8 = js + 20
	Hs = int32(*(*uint8)(unsafe.Add(a, uint32(js+16))))
	if Hs&1 == 0 {
		goto m4
	}
	jt = p8
m5:
	p9 = int32(uint32(fg) >> 9)
	Hu = *(*int32)(unsafe.Add(a, uint32(jt)))
	if uint32(Hu) <= uint32(p9) {
		fh = da
		goto aw
	}
	Hv = *(*int32)(unsafe.Add(a, uint32(jt+4)))
	ju = *(*int32)(unsafe.Add(a, uint32(Hv+p9<<2)))
	if ju == 0 {
		fh = da
		goto aw
	}
	qa = ju + 20
	Hw = int32(*(*uint8)(unsafe.Add(a, uint32(ju+16))))
	if Hw&1 != 0 {
		goto m6
	}
	Hx = *(*int32)(unsafe.Add(a, uint32(qa)))
	qb = Hx
m7:
	fh = qb + fg&511<<3 + 8
aw:
	*(*int32)(unsafe.Add(a, uint32(jr)+8)) = jr + 12
	if fh == 0 {
		goto m8
	}
	Hy = *(*int32)(unsafe.Add(a, uint32(fh+4)))
	jv = Hy
av:
	jw = jv
	goto au
m2:
	p7 = 12
	goto m3
m4:
	Ht = *(*int32)(unsafe.Add(a, uint32(p8)))
	jt = Ht
	goto m5
m6:
	qb = qa
	goto m7
m8:
	jw = 0
	goto au
eL:
	jx = 0
	HA = m.G1
	if HA == 2 {
		goto m9
	}
	jz = c
	aZ = fi
	qc = jx
na:
	HI = m.G1
	if HI == 2 {
		goto nb
	}
	jA = jx
nc:
	HP = m.G1
	if HP == 0 {
		goto nd
	}
	qd = jx
	fj = qc
ne:
	HR = m.G1
	if HR == 0 {
		goto nf
	}
ng:
	HT = m.G1
	qe = 0
	if base.B2i32(HT == qe)|base.B2i32(jA == qe) != 0 {
		goto nh
	}
	jC = aZ
ni:
	HW = m.G1
	if HW == 0 {
		goto nj
	}
nk:
	fk = jC
nl:
	HX = m.G1
	if base.B2i32(HX == 0)|base.B2i32(jA == 1) != 0 {
		goto nm
	}
	qg = fk
nn:
	H0 = m.G1
	if H0 == 0 {
		goto no
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Ia = m.G1
	if Ia == 1 {
		f = ak
		g = ag
		h = fi
		i = ai
		j = b4
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 43
		goto a
	}
	qk = qj
	goto eM
m9:
	HB = m.G2
	HC = m.G2
	HD = *(*int32)(unsafe.Add(a, uint32(HC)))
	*(*int32)(unsafe.Add(a, uint32(HB))) = HD - 12
	HE = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(HE)))
	HF = *(*int32)(unsafe.Add(a, uint32(jy)))
	HG = *(*int32)(unsafe.Add(a, uint32(jy)+4))
	HH = *(*int32)(unsafe.Add(a, uint32(jy)+8))
	jz = HF
	aZ = HG
	qc = HH
	goto na
ay:
	H1 = m.G2
	H2 = *(*int32)(unsafe.Add(a, uint32(H1)))
	*(*int32)(unsafe.Add(a, uint32(H2))) = qi
	H3 = m.G2
	H4 = m.G2
	H5 = *(*int32)(unsafe.Add(a, uint32(H4)))
	*(*int32)(unsafe.Add(a, uint32(H3))) = H5 + 4
	H6 = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(H6)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jz
	*(*int32)(unsafe.Add(a, uint32(jD)+4)) = qh
	*(*int32)(unsafe.Add(a, uint32(jD)+8)) = fj
	H7 = m.G2
	H8 = m.G2
	H9 = *(*int32)(unsafe.Add(a, uint32(H8)))
	*(*int32)(unsafe.Add(a, uint32(H7))) = H9 + 12
	qj = 0
	goto ax
nb:
	HJ = m.G2
	HK = m.G2
	HL = *(*int32)(unsafe.Add(a, uint32(HK)))
	*(*int32)(unsafe.Add(a, uint32(HJ))) = HL - 4
	HM = m.G2
	HN = *(*int32)(unsafe.Add(a, uint32(HM)))
	HO = *(*int32)(unsafe.Add(a, uint32(HN)))
	jA = HO
	goto nc
nd:
	HQ = m.G0
	jB = HQ - 16
	m.G0 = jB
	*(*int32)(unsafe.Add(a, uint32(jB)+12)) = aZ
	qd = base.B2i32(aZ == 0)
	fj = jB
	goto ne
nf:
	if qd != 0 {
		goto az
	}
	if aZ&3 != 0 {
		goto az
	}
	HS = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if HS&31 == 5 {
		fk = aZ
		goto nl
	}
az:
	goto ng
nh:
	m.StepsLeft = b - 1
	HU = Fn6063(m, aZ, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	HV = m.G1
	if HV == 1 {
		qh = aZ
		qi = 0
		goto ay
	}
	jC = HU
	goto ni
nj:
	*(*int32)(unsafe.Add(a, uint32(fj)+12)) = jC
	goto nk
nm:
	m.StepsLeft = b - 1
	HY = Fn7602(m, jz, fk)
	a = m.M
	b = m.StepsLeft
	qf = 1
	HZ = m.G1
	if HZ == qf {
		qh = fk
		qi = qf
		goto ay
	}
	qg = HY
	goto nn
no:
	m.G0 = fj + 16
	qj = qg
	goto ax
eO:
	ql = 1
	m.StepsLeft = b - 1
	Ic = Fn7534(m, c, 16944122, ql)
	a = m.M
	b = m.StepsLeft
	Id = m.G1
	if Id == ql {
		f = ak
		g = ag
		h = jE
		i = ai
		j = b4
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 44
		goto a
	}
	jF = Ic
	goto eP
eR:
	b5 = b4
	goto eS
eT:
	if b5 != 0 {
		dc = fl
		goto e2
	}
	fm = base.B2i32(d == 2)
	goto eU
eV:
	if fm != 0 {
		jT = fm
		goto eZ
	}
	db = 0
	Ii = m.G0
	jG = Ii - 16
	if d == db {
		goto x
	}
	if d&3 != 0 {
		goto x
	}
	Ij = *(*int32)(unsafe.Add(a, uint32(d)))
	if Ij&31 != 20 {
		goto x
	}
	Ik = *(*int32)(unsafe.Add(a, uint32(d+16)))
	jL = Ik
aA:
	fp = jL
	goto eW
x:
	if 44799 < uint32(d) {
		goto np
	}
	qm = 8
nq:
	fn = int32(uint32(d) >> (uint(qm) % 32))
	if fn == 0 {
		jK = db
		goto aB
	}
	Il = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Il) <= uint32(fn) {
		jK = db
		goto aB
	}
	jH = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(jG)+12)) = jH
	qn = jH + 20
	Im = int32(*(*uint8)(unsafe.Add(a, uint32(jH+16))))
	if Im&1 == 0 {
		goto nr
	}
	jI = qn
ns:
	qo = int32(uint32(fn) >> 9)
	Io = *(*int32)(unsafe.Add(a, uint32(jI)))
	if uint32(Io) <= uint32(qo) {
		fo = db
		goto aC
	}
	Ip = *(*int32)(unsafe.Add(a, uint32(jI+4)))
	jJ = *(*int32)(unsafe.Add(a, uint32(Ip+qo<<2)))
	if jJ == 0 {
		fo = db
		goto aC
	}
	qp = jJ + 20
	Iq = int32(*(*uint8)(unsafe.Add(a, uint32(jJ+16))))
	if Iq&1 != 0 {
		goto nt
	}
	Ir = *(*int32)(unsafe.Add(a, uint32(qp)))
	qq = Ir
nu:
	fo = qq + fn&511<<3 + 8
aC:
	*(*int32)(unsafe.Add(a, uint32(jG)+8)) = jG + 12
	if fo == 0 {
		goto nv
	}
	Is = *(*int32)(unsafe.Add(a, uint32(fo+4)))
	jK = Is
aB:
	jL = jK
	goto aA
np:
	qm = 12
	goto nq
nr:
	In = *(*int32)(unsafe.Add(a, uint32(qn)))
	jI = In
	goto ns
nt:
	qq = qp
	goto nu
nv:
	jL = 0
	goto aA
eX:
	jM = 0
	Iu = m.G1
	if Iu == 2 {
		goto nw
	}
	jO = c
	a0 = fp
	qr = jM
nx:
	IC = m.G1
	if IC == 2 {
		goto ny
	}
	jP = jM
nz:
	IJ = m.G1
	if IJ == 0 {
		goto nA
	}
	qs = jM
	fq = qr
nB:
	IL = m.G1
	if IL == 0 {
		goto nC
	}
nD:
	IN = m.G1
	qt = 0
	if base.B2i32(IN == qt)|base.B2i32(jP == qt) != 0 {
		goto nE
	}
	jR = a0
nF:
	IQ = m.G1
	if IQ == 0 {
		goto nG
	}
nH:
	fr = jR
nI:
	IR = m.G1
	if base.B2i32(IR == 0)|base.B2i32(jP == 1) != 0 {
		goto nJ
	}
	qv = fr
nK:
	IU = m.G1
	if IU == 0 {
		goto nL
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	I4 = m.G1
	if I4 == 1 {
		f = ak
		g = ag
		h = fp
		i = ai
		j = b5
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 45
		goto a
	}
	qz = qy
	goto eY
nw:
	Iv = m.G2
	Iw = m.G2
	Ix = *(*int32)(unsafe.Add(a, uint32(Iw)))
	*(*int32)(unsafe.Add(a, uint32(Iv))) = Ix - 12
	Iy = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(Iy)))
	Iz = *(*int32)(unsafe.Add(a, uint32(jN)))
	IA = *(*int32)(unsafe.Add(a, uint32(jN)+4))
	IB = *(*int32)(unsafe.Add(a, uint32(jN)+8))
	jO = Iz
	a0 = IA
	qr = IB
	goto nx
aE:
	IV = m.G2
	IW = *(*int32)(unsafe.Add(a, uint32(IV)))
	*(*int32)(unsafe.Add(a, uint32(IW))) = qx
	IX = m.G2
	IY = m.G2
	IZ = *(*int32)(unsafe.Add(a, uint32(IY)))
	*(*int32)(unsafe.Add(a, uint32(IX))) = IZ + 4
	I0 = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(I0)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jO
	*(*int32)(unsafe.Add(a, uint32(jS)+4)) = qw
	*(*int32)(unsafe.Add(a, uint32(jS)+8)) = fq
	I1 = m.G2
	I2 = m.G2
	I3 = *(*int32)(unsafe.Add(a, uint32(I2)))
	*(*int32)(unsafe.Add(a, uint32(I1))) = I3 + 12
	qy = 0
	goto aD
ny:
	ID = m.G2
	IE = m.G2
	IF = *(*int32)(unsafe.Add(a, uint32(IE)))
	*(*int32)(unsafe.Add(a, uint32(ID))) = IF - 4
	IG = m.G2
	IH = *(*int32)(unsafe.Add(a, uint32(IG)))
	II = *(*int32)(unsafe.Add(a, uint32(IH)))
	jP = II
	goto nz
nA:
	IK = m.G0
	jQ = IK - 16
	m.G0 = jQ
	*(*int32)(unsafe.Add(a, uint32(jQ)+12)) = a0
	qs = base.B2i32(a0 == 0)
	fq = jQ
	goto nB
nC:
	if qs != 0 {
		goto aF
	}
	if a0&3 != 0 {
		goto aF
	}
	IM = *(*int32)(unsafe.Add(a, uint32(a0)))
	if IM&31 == 5 {
		fr = a0
		goto nI
	}
aF:
	goto nD
nE:
	m.StepsLeft = b - 1
	IO = Fn6063(m, a0, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	IP = m.G1
	if IP == 1 {
		qw = a0
		qx = 0
		goto aE
	}
	jR = IO
	goto nF
nG:
	*(*int32)(unsafe.Add(a, uint32(fq)+12)) = jR
	goto nH
nJ:
	m.StepsLeft = b - 1
	IS = Fn7602(m, jO, fr)
	a = m.M
	b = m.StepsLeft
	qu = 1
	IT = m.G1
	if IT == qu {
		qw = fr
		qx = qu
		goto aE
	}
	qv = IS
	goto nK
nL:
	m.G0 = fq + 16
	qy = qv
	goto aD
e0:
	m.StepsLeft = b - 1
	I6 = Fn7534(m, c, 16956002, 5)
	a = m.M
	b = m.StepsLeft
	I7 = m.G1
	if I7 == 1 {
		f = ak
		g = ag
		h = jT
		i = ai
		j = b5
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 46
		goto a
	}
	jU = I6
	goto e1
e3:
	dd = b5
	goto e4
e5:
	qA = I9
	goto e6
e7:
	Jb = m.G1
	if base.B2i32(Jb == 0)|base.B2i32(e == 47) != 0 {
		goto nM
	}
	qK = dc
nN:
	JM = m.G1
	if JM == 0 {
		goto nO
	}
	fw = qK
	fx = dd
nP:
	JZ = m.G1
	if base.B2i32(JZ == 0)|base.B2i32(e == 48) != 0 {
		goto nQ
	}
	kg = fw
nR:
	KB = m.G1
	if KB == 0 {
		av = kg
		aw = fx
		goto b
	}
	fA = kg
	qY = fx
	goto e8
nM:
	qB = 0
	Jc = m.G1
	if Jc == 2 {
		goto nS
	}
	jW = c
	de = aa
	jX = qB
nT:
	Jk = m.G1
	if Jk == 2 {
		goto nU
	}
	jY = qB
nV:
	Jr = m.G1
	if Jr == 0 {
		goto nW
	}
	fs = jW
nX:
	Jt = m.G1
	qC = 0
	if base.B2i32(Jt == qC)|base.B2i32(jY == qC) != 0 {
		goto nY
	}
nZ:
	Jv = m.G1
	if Jv == 0 {
		goto n0
	}
	ft = fs
n1:
	Jw = m.G1
	if Jw == 0 {
		goto n2
	}
	jZ = jX
n3:
	Jy = m.G1
	if base.B2i32(Jy == 0)|base.B2i32(jY == 1) != 0 {
		goto n4
	}
	qF = ft
n5:
	JB = m.G1
	if JB == 0 {
		goto n6
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	JL = m.G1
	if JL == 1 {
		f = ak
		g = ag
		h = dc
		i = ai
		j = dd
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 47
		goto a
	}
	qK = qJ
	goto nN
nS:
	Jd = m.G2
	Je = m.G2
	Jf = *(*int32)(unsafe.Add(a, uint32(Je)))
	*(*int32)(unsafe.Add(a, uint32(Jd))) = Jf - 12
	Jg = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(Jg)))
	Jh = *(*int32)(unsafe.Add(a, uint32(jV)))
	Ji = *(*int32)(unsafe.Add(a, uint32(jV)+4))
	Jj = *(*int32)(unsafe.Add(a, uint32(jV)+8))
	jW = Jh
	de = Ji
	jX = Jj
	goto nT
aH:
	JC = m.G2
	JD = *(*int32)(unsafe.Add(a, uint32(JC)))
	*(*int32)(unsafe.Add(a, uint32(JD))) = qI
	JE = m.G2
	JF = m.G2
	JG = *(*int32)(unsafe.Add(a, uint32(JF)))
	*(*int32)(unsafe.Add(a, uint32(JE))) = JG + 4
	JH = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(JH)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = qG
	*(*int32)(unsafe.Add(a, uint32(j0)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(j0)+8)) = qH
	JI = m.G2
	JJ = m.G2
	JK = *(*int32)(unsafe.Add(a, uint32(JJ)))
	*(*int32)(unsafe.Add(a, uint32(JI))) = JK + 12
	qJ = 0
	goto aG
nU:
	Jl = m.G2
	Jm = m.G2
	Jn = *(*int32)(unsafe.Add(a, uint32(Jm)))
	*(*int32)(unsafe.Add(a, uint32(Jl))) = Jn - 4
	Jo = m.G2
	Jp = *(*int32)(unsafe.Add(a, uint32(Jo)))
	Jq = *(*int32)(unsafe.Add(a, uint32(Jp)))
	jY = Jq
	goto nV
nW:
	if de != 0 {
		ft = jW
		goto n1
	}
	Js = *(*int32)(unsafe.Add(a, _consts[25]))
	fs = Js
	goto nX
nY:
	qD = 0
	m.StepsLeft = b - 1
	Fn3962(m, fs, 16845058, qD)
	a = m.M
	b = m.StepsLeft
	Ju = m.G1
	if Ju == 1 {
		qG = fs
		qH = jX
		qI = qD
		goto aH
	}
	goto nZ
n0:
	base.Wasm_trap_unreachable()
	for {
	}
n2:
	m.StepsLeft = b - 1
	Jx = Fn9825(m, de)
	a = m.M
	b = m.StepsLeft
	jZ = Jx
	goto n3
n4:
	m.StepsLeft = b - 1
	Jz = Fn7534(m, ft, de, jZ)
	a = m.M
	b = m.StepsLeft
	qE = 1
	JA = m.G1
	if JA == qE {
		qG = ft
		qH = jZ
		qI = qE
		goto aH
	}
	qF = Jz
	goto n5
n6:
	qJ = qF
	goto aG
nO:
	m.StepsLeft = b - 1
	j1 = Fn7914(m, 42)
	a = m.M
	b = m.StepsLeft
	j2 = base.B2i32(d == 2)
	if d == 2 {
		av = j1
		aw = j2
		goto b
	}
	JN = base.B2i32(j1 == d)
	if j1 == d {
		av = JN
		aw = j2
		goto b
	}
	df = 0
	JO = m.G0
	j3 = JO - 16
	if d == df {
		goto y
	}
	if d&3 != 0 {
		goto y
	}
	JP = *(*int32)(unsafe.Add(a, uint32(d)))
	if JP&31 != 20 {
		goto y
	}
	JQ = *(*int32)(unsafe.Add(a, uint32(d+16)))
	j8 = JQ
aI:
	fw = j8
	fx = j2
	goto nP
y:
	if 44799 < uint32(d) {
		goto n7
	}
	qL = 8
n8:
	fu = int32(uint32(d) >> (uint(qL) % 32))
	if fu == 0 {
		j7 = df
		goto aJ
	}
	JR = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(JR) <= uint32(fu) {
		j7 = df
		goto aJ
	}
	j4 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(j3)+12)) = j4
	qM = j4 + 20
	JS = int32(*(*uint8)(unsafe.Add(a, uint32(j4+16))))
	if JS&1 == 0 {
		goto n9
	}
	j5 = qM
oa:
	qN = int32(uint32(fu) >> 9)
	JU = *(*int32)(unsafe.Add(a, uint32(j5)))
	if uint32(JU) <= uint32(qN) {
		fv = df
		goto aK
	}
	JV = *(*int32)(unsafe.Add(a, uint32(j5+4)))
	j6 = *(*int32)(unsafe.Add(a, uint32(JV+qN<<2)))
	if j6 == 0 {
		fv = df
		goto aK
	}
	qO = j6 + 20
	JW = int32(*(*uint8)(unsafe.Add(a, uint32(j6+16))))
	if JW&1 != 0 {
		goto ob
	}
	JX = *(*int32)(unsafe.Add(a, uint32(qO)))
	qP = JX
oc:
	fv = qP + fu&511<<3 + 8
aK:
	*(*int32)(unsafe.Add(a, uint32(j3)+8)) = j3 + 12
	if fv == 0 {
		goto od
	}
	JY = *(*int32)(unsafe.Add(a, uint32(fv+4)))
	j7 = JY
aJ:
	j8 = j7
	goto aI
n7:
	qL = 12
	goto n8
n9:
	JT = *(*int32)(unsafe.Add(a, uint32(qM)))
	j5 = JT
	goto oa
ob:
	qP = qO
	goto oc
od:
	j8 = 0
	goto aI
nQ:
	j9 = 0
	J0 = m.G1
	if J0 == 2 {
		goto oe
	}
	kb = c
	a1 = fw
	qQ = j9
of:
	J8 = m.G1
	if J8 == 2 {
		goto og
	}
	kc = j9
oh:
	Kf = m.G1
	if Kf == 0 {
		goto oi
	}
	qR = j9
	fy = qQ
oj:
	Kh = m.G1
	if Kh == 0 {
		goto ok
	}
ol:
	Kj = m.G1
	qS = 0
	if base.B2i32(Kj == qS)|base.B2i32(kc == qS) != 0 {
		goto om
	}
	ke = a1
on:
	Km = m.G1
	if Km == 0 {
		goto oo
	}
op:
	fz = ke
oq:
	Kn = m.G1
	if base.B2i32(Kn == 0)|base.B2i32(kc == 1) != 0 {
		goto or
	}
	qU = fz
os:
	Kq = m.G1
	if Kq == 0 {
		goto ot
	}
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	KA = m.G1
	if KA == 1 {
		f = ak
		g = ag
		h = fw
		i = ai
		j = fx
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 48
		goto a
	}
	kg = qX
	goto nR
oe:
	J1 = m.G2
	J2 = m.G2
	J3 = *(*int32)(unsafe.Add(a, uint32(J2)))
	*(*int32)(unsafe.Add(a, uint32(J1))) = J3 - 12
	J4 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(J4)))
	J5 = *(*int32)(unsafe.Add(a, uint32(ka)))
	J6 = *(*int32)(unsafe.Add(a, uint32(ka)+4))
	J7 = *(*int32)(unsafe.Add(a, uint32(ka)+8))
	kb = J5
	a1 = J6
	qQ = J7
	goto of
aM:
	Kr = m.G2
	Ks = *(*int32)(unsafe.Add(a, uint32(Kr)))
	*(*int32)(unsafe.Add(a, uint32(Ks))) = qW
	Kt = m.G2
	Ku = m.G2
	Kv = *(*int32)(unsafe.Add(a, uint32(Ku)))
	*(*int32)(unsafe.Add(a, uint32(Kt))) = Kv + 4
	Kw = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(Kw)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kb
	*(*int32)(unsafe.Add(a, uint32(kf)+4)) = qV
	*(*int32)(unsafe.Add(a, uint32(kf)+8)) = fy
	Kx = m.G2
	Ky = m.G2
	Kz = *(*int32)(unsafe.Add(a, uint32(Ky)))
	*(*int32)(unsafe.Add(a, uint32(Kx))) = Kz + 12
	qX = 0
	goto aL
og:
	J9 = m.G2
	Ka = m.G2
	Kb = *(*int32)(unsafe.Add(a, uint32(Ka)))
	*(*int32)(unsafe.Add(a, uint32(J9))) = Kb - 4
	Kc = m.G2
	Kd = *(*int32)(unsafe.Add(a, uint32(Kc)))
	Ke = *(*int32)(unsafe.Add(a, uint32(Kd)))
	kc = Ke
	goto oh
oi:
	Kg = m.G0
	kd = Kg - 16
	m.G0 = kd
	*(*int32)(unsafe.Add(a, uint32(kd)+12)) = a1
	qR = base.B2i32(a1 == 0)
	fy = kd
	goto oj
ok:
	if qR != 0 {
		goto aN
	}
	if a1&3 != 0 {
		goto aN
	}
	Ki = *(*int32)(unsafe.Add(a, uint32(a1)))
	if Ki&31 == 5 {
		fz = a1
		goto oq
	}
aN:
	goto ol
om:
	m.StepsLeft = b - 1
	Kk = Fn6063(m, a1, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	Kl = m.G1
	if Kl == 1 {
		qV = a1
		qW = 0
		goto aM
	}
	ke = Kk
	goto on
oo:
	*(*int32)(unsafe.Add(a, uint32(fy)+12)) = ke
	goto op
or:
	m.StepsLeft = b - 1
	Ko = Fn7602(m, kb, fz)
	a = m.M
	b = m.StepsLeft
	qT = 1
	Kp = m.G1
	if Kp == qT {
		qV = fz
		qW = qT
		goto aM
	}
	qU = Ko
	goto os
ot:
	m.G0 = fy + 16
	qX = qU
	goto aL
e9:
	b6 = qY
	goto fa
fb:
	if b6 != 0 {
		fG = fA
		re = b6
		goto fq
	}
	m.StepsLeft = b - 1
	KE = Fn7914(m, 134)
	a = m.M
	b = m.StepsLeft
	dg = base.B2i32(KE == d)
	goto fc
fd:
	qZ = KF
	goto fe
ff:
	KG = m.G1
	if base.B2i32(KG == 0)|base.B2i32(e == 49) != 0 {
		goto ou
	}
	dh = dg
ov:
	KJ = m.G1
	if KJ == 0 {
		goto ow
	}
	dj = b6
ox:
	KW = m.G1
	if base.B2i32(KW == 0)|base.B2i32(e == 50) != 0 {
		goto oy
	}
	ku = dh
oz:
	Ly = m.G1
	if Ly == 0 {
		av = ku
		aw = dj
		goto b
	}
	rd = ku
	b7 = dj
	goto fg
ou:
	m.StepsLeft = b - 1
	KH = Fn7534(m, c, 16957062, 2)
	a = m.M
	b = m.StepsLeft
	KI = m.G1
	if KI == 1 {
		f = ak
		g = ag
		h = dg
		i = ai
		j = b6
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 49
		goto a
	}
	dh = KH
	goto ov
ow:
	KK = base.B2i32(d == 2)
	if d == 2 {
		av = dh
		aw = KK
		goto b
	}
	di = 0
	KL = m.G0
	kh = KL - 16
	if d == di {
		goto z
	}
	if d&3 != 0 {
		goto z
	}
	KM = *(*int32)(unsafe.Add(a, uint32(d)))
	if KM&31 != 20 {
		goto z
	}
	KN = *(*int32)(unsafe.Add(a, uint32(d+16)))
	km = KN
aO:
	dj = km
	goto ox
z:
	if 44799 < uint32(d) {
		goto oA
	}
	q0 = 8
oB:
	fB = int32(uint32(d) >> (uint(q0) % 32))
	if fB == 0 {
		kl = di
		goto aP
	}
	KO = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(KO) <= uint32(fB) {
		kl = di
		goto aP
	}
	ki = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(kh)+12)) = ki
	q1 = ki + 20
	KP = int32(*(*uint8)(unsafe.Add(a, uint32(ki+16))))
	if KP&1 == 0 {
		goto oC
	}
	kj = q1
oD:
	q2 = int32(uint32(fB) >> 9)
	KR = *(*int32)(unsafe.Add(a, uint32(kj)))
	if uint32(KR) <= uint32(q2) {
		fC = di
		goto aQ
	}
	KS = *(*int32)(unsafe.Add(a, uint32(kj+4)))
	kk = *(*int32)(unsafe.Add(a, uint32(KS+q2<<2)))
	if kk == 0 {
		fC = di
		goto aQ
	}
	q3 = kk + 20
	KT = int32(*(*uint8)(unsafe.Add(a, uint32(kk+16))))
	if KT&1 != 0 {
		goto oE
	}
	KU = *(*int32)(unsafe.Add(a, uint32(q3)))
	q4 = KU
oF:
	fC = q4 + fB&511<<3 + 8
aQ:
	*(*int32)(unsafe.Add(a, uint32(kh)+8)) = kh + 12
	if fC == 0 {
		goto oG
	}
	KV = *(*int32)(unsafe.Add(a, uint32(fC+4)))
	kl = KV
aP:
	km = kl
	goto aO
oA:
	q0 = 12
	goto oB
oC:
	KQ = *(*int32)(unsafe.Add(a, uint32(q1)))
	kj = KQ
	goto oD
oE:
	q4 = q3
	goto oF
oG:
	km = 0
	goto aO
oy:
	kn = 0
	KX = m.G1
	if KX == 2 {
		goto oH
	}
	kp = dh
	a2 = dj
	q5 = kn
oI:
	K5 = m.G1
	if K5 == 2 {
		goto oJ
	}
	kq = kn
oK:
	Lc = m.G1
	if Lc == 0 {
		goto oL
	}
	q6 = kn
	fD = q5
oM:
	Le = m.G1
	if Le == 0 {
		goto oN
	}
oO:
	Lg = m.G1
	q7 = 0
	if base.B2i32(Lg == q7)|base.B2i32(kq == q7) != 0 {
		goto oP
	}
	ks = a2
oQ:
	Lj = m.G1
	if Lj == 0 {
		goto oR
	}
oS:
	fE = ks
oT:
	Lk = m.G1
	if base.B2i32(Lk == 0)|base.B2i32(kq == 1) != 0 {
		goto oU
	}
	q9 = fE
oV:
	Ln = m.G1
	if Ln == 0 {
		goto oW
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Lx = m.G1
	if Lx == 1 {
		f = ak
		g = ag
		h = dh
		i = ai
		j = dj
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 50
		goto a
	}
	ku = rc
	goto oz
oH:
	KY = m.G2
	KZ = m.G2
	K0 = *(*int32)(unsafe.Add(a, uint32(KZ)))
	*(*int32)(unsafe.Add(a, uint32(KY))) = K0 - 12
	K1 = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(K1)))
	K2 = *(*int32)(unsafe.Add(a, uint32(ko)))
	K3 = *(*int32)(unsafe.Add(a, uint32(ko)+4))
	K4 = *(*int32)(unsafe.Add(a, uint32(ko)+8))
	kp = K2
	a2 = K3
	q5 = K4
	goto oI
aS:
	Lo = m.G2
	Lp = *(*int32)(unsafe.Add(a, uint32(Lo)))
	*(*int32)(unsafe.Add(a, uint32(Lp))) = rb
	Lq = m.G2
	Lr = m.G2
	Ls = *(*int32)(unsafe.Add(a, uint32(Lr)))
	*(*int32)(unsafe.Add(a, uint32(Lq))) = Ls + 4
	Lt = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(Lt)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = kp
	*(*int32)(unsafe.Add(a, uint32(kt)+4)) = ra
	*(*int32)(unsafe.Add(a, uint32(kt)+8)) = fD
	Lu = m.G2
	Lv = m.G2
	Lw = *(*int32)(unsafe.Add(a, uint32(Lv)))
	*(*int32)(unsafe.Add(a, uint32(Lu))) = Lw + 12
	rc = 0
	goto aR
oJ:
	K6 = m.G2
	K7 = m.G2
	K8 = *(*int32)(unsafe.Add(a, uint32(K7)))
	*(*int32)(unsafe.Add(a, uint32(K6))) = K8 - 4
	K9 = m.G2
	La = *(*int32)(unsafe.Add(a, uint32(K9)))
	Lb = *(*int32)(unsafe.Add(a, uint32(La)))
	kq = Lb
	goto oK
oL:
	Ld = m.G0
	kr = Ld - 16
	m.G0 = kr
	*(*int32)(unsafe.Add(a, uint32(kr)+12)) = a2
	q6 = base.B2i32(a2 == 0)
	fD = kr
	goto oM
oN:
	if q6 != 0 {
		goto aT
	}
	if a2&3 != 0 {
		goto aT
	}
	Lf = *(*int32)(unsafe.Add(a, uint32(a2)))
	if Lf&31 == 5 {
		fE = a2
		goto oT
	}
aT:
	goto oO
oP:
	m.StepsLeft = b - 1
	Lh = Fn6063(m, a2, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	Li = m.G1
	if Li == 1 {
		ra = a2
		rb = 0
		goto aS
	}
	ks = Lh
	goto oQ
oR:
	*(*int32)(unsafe.Add(a, uint32(fD)+12)) = ks
	goto oS
oU:
	m.StepsLeft = b - 1
	Ll = Fn7602(m, kp, fE)
	a = m.M
	b = m.StepsLeft
	q8 = 1
	Lm = m.G1
	if Lm == q8 {
		ra = fE
		rb = q8
		goto aS
	}
	q9 = Ll
	goto oV
oW:
	m.G0 = fD + 16
	rc = q9
	goto aR
fh:
	fF = rd
	goto fi
fj:
	if fF != 0 {
		kv = fF
		goto fn
	}
	LB = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dk = LB - 2
	goto fk
fl:
	m.StepsLeft = b - 1
	Fn7530(m, c, dk)
	a = m.M
	b = m.StepsLeft
	LD = m.G1
	if LD == 1 {
		f = ak
		g = ag
		h = dk
		i = ai
		j = b7
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 51
		goto a
	}
	goto fm
fo:
	m.StepsLeft = b - 1
	LG = Fn7534(m, c, 16957062, 2)
	a = m.M
	b = m.StepsLeft
	LH = m.G1
	if LH == 1 {
		f = ak
		g = ag
		h = kv
		i = ai
		j = b7
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 52
		goto a
	}
	kw = LG
	goto fp
fr:
	a3 = re
	goto fs
ft:
	if a3 != 0 {
		dq = fG
		ru = a3
		goto fF
	}
	m.StepsLeft = b - 1
	LL = Fn7914(m, 38)
	a = m.M
	b = m.StepsLeft
	dl = base.B2i32(LL != d)
	goto fu
fv:
	rf = LM
	goto fw
fx:
	LN = m.G1
	if LN == 0 {
		goto oX
	}
	dm = dl
oY:
	LP = m.G1
	if base.B2i32(LP == 0)|base.B2i32(e == 53) != 0 {
		goto oZ
	}
o0:
	LR = m.G1
	if LR == 0 {
		av = dm
		aw = a3
		goto b
	}
	kx = dm
o1:
	LS = m.G1
	if base.B2i32(LS == 0)|base.B2i32(e == 54) != 0 {
		goto o2
	}
	ky = kx
o3:
	LV = m.G1
	if LV == 0 {
		av = ky
		aw = a3
		goto b
	}
	kz = ky
	goto fy
oX:
	if ab != 0 {
		kx = dl
		goto o1
	}
	LO = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dm = LO - 2
	goto oY
oZ:
	m.StepsLeft = b - 1
	Fn7530(m, c, dm)
	a = m.M
	b = m.StepsLeft
	LQ = m.G1
	if LQ == 1 {
		f = ak
		g = ag
		h = dm
		i = ai
		j = a3
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 53
		goto a
	}
	goto o0
o2:
	m.StepsLeft = b - 1
	LT = Fn7534(m, c, 16956004, 3)
	a = m.M
	b = m.StepsLeft
	LU = m.G1
	if LU == 1 {
		f = ak
		g = ag
		h = kx
		i = ai
		j = a3
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 54
		goto a
	}
	ky = LT
	goto o3
fz:
	rg = 1
	m.StepsLeft = b - 1
	LX = Fn7534(m, c, 16979032, rg)
	a = m.M
	b = m.StepsLeft
	LY = m.G1
	if LY == rg {
		f = ak
		g = ag
		h = kz
		i = ai
		j = a3
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 55
		goto a
	}
	dn = LX
	goto fA
fB:
	L0 = base.B2i32(d == 2)
	if d == 2 {
		av = dn
		aw = L0
		goto b
	}
	do = 0
	L2 = m.G0
	kA = L2 - 16
	if d == do {
		goto A
	}
	if d&3 != 0 {
		goto A
	}
	L6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if L6&31 != 20 {
		goto A
	}
	L9 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	kF = L9
aU:
	dp = kF
	goto fC
A:
	if 44799 < uint32(d) {
		goto o4
	}
	rh = 8
o5:
	fH = int32(uint32(d) >> (uint(rh) % 32))
	if fH == 0 {
		kE = do
		goto aV
	}
	Ma = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Ma) <= uint32(fH) {
		kE = do
		goto aV
	}
	kB = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(kA)+12)) = kB
	ri = kB + 20
	Mb = int32(*(*uint8)(unsafe.Add(a, uint32(kB+16))))
	if Mb&1 == 0 {
		goto o6
	}
	kC = ri
o7:
	rj = int32(uint32(fH) >> 9)
	Md = *(*int32)(unsafe.Add(a, uint32(kC)))
	if uint32(Md) <= uint32(rj) {
		fI = do
		goto aW
	}
	Me = *(*int32)(unsafe.Add(a, uint32(kC+4)))
	kD = *(*int32)(unsafe.Add(a, uint32(Me+rj<<2)))
	if kD == 0 {
		fI = do
		goto aW
	}
	rk = kD + 20
	Mf = int32(*(*uint8)(unsafe.Add(a, uint32(kD+16))))
	if Mf&1 != 0 {
		goto o8
	}
	Mg = *(*int32)(unsafe.Add(a, uint32(rk)))
	rl = Mg
o9:
	fI = rl + fH&511<<3 + 8
aW:
	*(*int32)(unsafe.Add(a, uint32(kA)+8)) = kA + 12
	if fI == 0 {
		goto pa
	}
	Mh = *(*int32)(unsafe.Add(a, uint32(fI+4)))
	kE = Mh
aV:
	kF = kE
	goto aU
o4:
	rh = 12
	goto o5
o6:
	Mc = *(*int32)(unsafe.Add(a, uint32(ri)))
	kC = Mc
	goto o7
o8:
	rl = rk
	goto o9
pa:
	kF = 0
	goto aU
fD:
	kG = 0
	Mj = m.G1
	if Mj == 2 {
		goto pb
	}
	kI = dn
	a4 = dp
	rm = kG
pc:
	Mr = m.G1
	if Mr == 2 {
		goto pd
	}
	kJ = kG
pe:
	My = m.G1
	if My == 0 {
		goto pf
	}
	rn = kG
	fJ = rm
pg:
	MA = m.G1
	if MA == 0 {
		goto ph
	}
pi:
	MC = m.G1
	ro = 0
	if base.B2i32(MC == ro)|base.B2i32(kJ == ro) != 0 {
		goto pj
	}
	kL = a4
pk:
	MF = m.G1
	if MF == 0 {
		goto pl
	}
pm:
	fK = kL
pn:
	MG = m.G1
	if base.B2i32(MG == 0)|base.B2i32(kJ == 1) != 0 {
		goto po
	}
	rq = fK
pp:
	MJ = m.G1
	if MJ == 0 {
		goto pq
	}
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	MT = m.G1
	if MT == 1 {
		f = ak
		g = ag
		h = dn
		i = ai
		j = dp
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 56
		goto a
	}
	kN = rt
	goto fE
pb:
	Mk = m.G2
	Ml = m.G2
	Mm = *(*int32)(unsafe.Add(a, uint32(Ml)))
	*(*int32)(unsafe.Add(a, uint32(Mk))) = Mm - 12
	Mn = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(Mn)))
	Mo = *(*int32)(unsafe.Add(a, uint32(kH)))
	Mp = *(*int32)(unsafe.Add(a, uint32(kH)+4))
	Mq = *(*int32)(unsafe.Add(a, uint32(kH)+8))
	kI = Mo
	a4 = Mp
	rm = Mq
	goto pc
aY:
	MK = m.G2
	ML = *(*int32)(unsafe.Add(a, uint32(MK)))
	*(*int32)(unsafe.Add(a, uint32(ML))) = rs
	MM = m.G2
	MN = m.G2
	MO = *(*int32)(unsafe.Add(a, uint32(MN)))
	*(*int32)(unsafe.Add(a, uint32(MM))) = MO + 4
	MP = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(MP)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kI
	*(*int32)(unsafe.Add(a, uint32(kM)+4)) = rr
	*(*int32)(unsafe.Add(a, uint32(kM)+8)) = fJ
	MQ = m.G2
	MR = m.G2
	MS = *(*int32)(unsafe.Add(a, uint32(MR)))
	*(*int32)(unsafe.Add(a, uint32(MQ))) = MS + 12
	rt = 0
	goto aX
pd:
	Ms = m.G2
	Mt = m.G2
	Mu = *(*int32)(unsafe.Add(a, uint32(Mt)))
	*(*int32)(unsafe.Add(a, uint32(Ms))) = Mu - 4
	Mv = m.G2
	Mw = *(*int32)(unsafe.Add(a, uint32(Mv)))
	Mx = *(*int32)(unsafe.Add(a, uint32(Mw)))
	kJ = Mx
	goto pe
pf:
	Mz = m.G0
	kK = Mz - 16
	m.G0 = kK
	*(*int32)(unsafe.Add(a, uint32(kK)+12)) = a4
	rn = base.B2i32(a4 == 0)
	fJ = kK
	goto pg
ph:
	if rn != 0 {
		goto aZ
	}
	if a4&3 != 0 {
		goto aZ
	}
	MB = *(*int32)(unsafe.Add(a, uint32(a4)))
	if MB&31 == 5 {
		fK = a4
		goto pn
	}
aZ:
	goto pi
pj:
	m.StepsLeft = b - 1
	MD = Fn6063(m, a4, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	ME = m.G1
	if ME == 1 {
		rr = a4
		rs = 0
		goto aY
	}
	kL = MD
	goto pk
pl:
	*(*int32)(unsafe.Add(a, uint32(fJ)+12)) = kL
	goto pm
po:
	m.StepsLeft = b - 1
	MH = Fn7602(m, kI, fK)
	a = m.M
	b = m.StepsLeft
	rp = 1
	MI = m.G1
	if MI == rp {
		rr = fK
		rs = rp
		goto aY
	}
	rq = MH
	goto pp
pq:
	m.G0 = fJ + 16
	rt = rq
	goto aX
fG:
	bN = ru
	goto fH
fI:
	rv = MV
	goto fJ
fK:
	MX = m.G1
	if base.B2i32(MX == 0)|base.B2i32(e == 57) != 0 {
		goto pr
	}
	kO = dq
ps:
	M0 = m.G1
	if M0 == 0 {
		av = kO
		aw = bN
		goto b
	}
	fL = kO
	goto fL
pr:
	m.StepsLeft = b - 1
	MY = Fn7534(m, c, 16849566, 5)
	a = m.M
	b = m.StepsLeft
	MZ = m.G1
	if MZ == 1 {
		f = ak
		g = ag
		h = dq
		i = ai
		j = bN
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 57
		goto a
	}
	kO = MY
	goto ps
fM:
	rw = base.B2i32(fL != V)
	if fL != V {
		av = rw
		aw = bN
		goto b
	}
	kP = rw
	goto fN
fO:
	m.StepsLeft = b - 1
	M3 = Fn7534(m, c, 16849572, 4)
	a = m.M
	b = m.StepsLeft
	M4 = m.G1
	if M4 == 1 {
		f = ak
		g = ag
		h = kP
		i = ai
		j = bN
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 58
		goto a
	}
	rx = M3
	goto fP
fQ:
	ry = *(*int32)(unsafe.Add(a, uint32(E)))
	rz = 0
	rA = base.B2i32(ry&8192 == rz)
	if rA == rz {
		goto pt
	}
	M6 = *(*int32)(unsafe.Add(a, uint32(S)))
	rB = M6
pu:
	dr = base.B2i32(rB-1 <= ag)
	fM = rA
	goto fR
pt:
	rB = int32(uint32(ry)>>15) & 127
	goto pu
fS:
	rC = M7
	goto fT
fU:
	M8 = m.G1
	if base.B2i32(M8 == 0)|base.B2i32(e == 59) != 0 {
		goto pv
	}
	rD = dr
pw:
	kQ = rD
	goto fV
pv:
	m.StepsLeft = b - 1
	M9 = Fn7534(m, c, 16992332, 2)
	a = m.M
	b = m.StepsLeft
	Na = m.G1
	if Na == 1 {
		f = ak
		g = ag
		h = dr
		i = ai
		j = fM
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 59
		goto a
	}
	rD = M9
	goto pw
fW:
	bf = ak
	aN = ag + 1
	oU = kQ
	c2 = ai + 4
	eM = fM
	oV = d
	bg = am
	aV = al
	goto dE
fX:
	m.StepsLeft = b - 1
	Fn3989(m, ds, 16891610)
	a = m.M
	b = m.StepsLeft
	Nd = m.G1
	if Nd == 1 {
		f = ds
		g = fN
		h = fO
		i = fP
		j = fQ
		k = fR
		l = fS
		n = fT
		o = fU
		p = fV
		q = fW
		r = fX
		s = fY
		t = fZ
		u = f0
		v = f1
		w = f2
		x = f3
		y = f4
		z = f5
		A = f6
		B = f7
		C = f8
		D = 60
		goto a
	}
	goto fY
fZ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, rI, rJ, rK, rL, rM, P, rN, rO, rP, rQ, rR, rS, rT, rU, rV int32
	var rW, rX, rY, rZ, r0, r1, F, ao, C, ap, j6, j7, j8, at, au, ai int32
	var bH, W, x, z, w, r2, r3, r4, r5, r6, r7, r8, u, r9, sa, dl int32
	var O, c, a9, sb, sc, sd, j9, gc, aQ, se, bI, ka, gd, ge, gf, sf int32
	var kb, sg, sh, kc, K, si, dm, sj, sk, bJ, sl, bK, sm, sn, so, sp int32
	var sq, aR, sr, ss, st, su, sv, sw, sx, gg, bL, gh, kd, ke, dn, do int32
	var sy, sz, sA, sB, sC, sD, sE, dp, sF, sG, kf, dq, dr, sH, sI, ds int32
	var sJ, kg, kh, sK, sL, bM, sM, ki, dt, sN, kj, sO, kk, sP, ba, sQ int32
	var kl, sR, km, gi, gj, sS, sT, sU, gk, sV, gl, gm, gn, gp, gq, sW int32
	var sX, sY, sZ, s0, s1, aS, s2, s3, s4, kn, ko, s5, gr, s6, kp, kq int32
	var s7, gs, gt, kr, ks, kt, ku, T, s8, kv, gu, kw, kx, ky, du, aT int32
	var U, bb, s9, kz, ta, gv, gw, tb, kA, tc, td, te, tf, tg, th, ti int32
	var aE, tj, tk, tl, tm, tn, to, tp, kB, tq, kC, tr, ts, tt, kD, tu int32
	var tv, kE, kF, tw, tx, ty, tz, tA, tB, kG, tC, tD, tE, tF, tG, kH int32
	var tH, dv, tI, kI, dw, kJ, kK, kL, aj, bc, y, tJ, tK, av, tL, kM int32
	var kN, kO, tM, gx, gy, gz, tN, kP, tO, tP, tQ, tR, tS, tT, tU, aF int32
	var tV, tW, tX, tY, tZ, t0, t1, kQ, t2, kR, t3, t4, t5, kS, t6, t7 int32
	var kT, kU, t8, t9, ua, ub, uc, ud, kV, ue, uf, ug, uh, ui, kW, uj int32
	var dx, uk, kX, dy, kY, kZ, k0, k1, G, bN, v, B, ul, um, dz, ak int32
	var un, k2, uo, up, uq, ur, us, ut, uu, aG, uv, uw, ux, uy, uz, uA int32
	var uB, k3, uC, k4, uD, uE, uF, k5, uG, uH, k6, k7, uI, uJ, uK, uL int32
	var uM, uN, k8, uO, uP, uQ, uR, uS, k9, uT, aq, uU, bd, uV, dA, uW int32
	var uX, dB, la, uY, dC, gA, gB, uZ, gC, u0, u1, u2, u3, u4, lb, u5 int32
	var u6, dD, lc, u7, u8, u9, va, vb, vc, vd, ld, ve, le, aU, lf, vf int32
	var vg, vh, lg, vi, vj, gD, vk, lh, vl, vm, vn, vo, vp, vq, vr, li int32
	var vs, vt, vu, lj, vv, lk, vw, ll, vx, lm, ln, bO, dE, aV, vy, lo int32
	var vz, vA, vB, lp, aW, vC, lq, lr, vD, vE, gE, vF, vG, dF, vH, vI int32
	var vJ, ls, vK, vL, dG, vM, lt, vN, vO, vP, vQ, vR, lu, vS, vT, aX int32
	var lv, vU, vV, vW, vX, vY, vZ, v0, lw, v1, v2, gF, v3, v4, gG, v5 int32
	var lx, ly, v6, v7, lz, lA, v8, v9, wa, wb, wc, wd, we, lB, wf, wg int32
	var wh, lC, wi, lD, lE, lF, lG, aw, wj, lH, lI, aH, ar, gH, lJ, gI int32
	var wk, wl, dH, wm, gJ, wn, wo, wp, wq, wr, lK, ws, wt, dI, lL, wu int32
	var wv, ww, wx, wy, wz, wA, lM, wB, lN, aY, lO, wC, wD, wE, lP, wF int32
	var wG, gK, wH, lQ, wI, wJ, wK, wL, wM, wN, wO, lR, wP, wQ, wR, lS int32
	var wS, lT, wT, lU, wU, lV, lW, dJ, bP, H, wV, lX, wW, wX, wY, lY int32
	var dK, wZ, lZ, l4, w0, w1, gL, l5, l6, w2, aI, dL, w3, w4, w5, l7 int32
	var w6, w7, dM, w8, l8, w9, xa, xb, xc, xd, l9, xe, xf, aZ, ma, xg int32
	var xh, xi, xj, xk, xl, xm, mb, xn, xo, gM, xp, xq, gN, xr, mc, md int32
	var xs, xt, me, mf, xu, xv, xw, xx, xy, xz, xA, mg, xB, xC, xD, mh int32
	var xE, a0, xF, mi, gO, mj, mk, xG, xH, ml, mm, mn, mo, gP, E, be int32
	var V, L, xI, xJ, mp, mq, dN, gQ, al, xK, bQ, xL, mr, gR, gS, gT int32
	var xM, xN, xO, ms, gU, xP, mt, xQ, gV, dO, D, xR, mu, xS, bR, mv int32
	var gW, gX, xT, xU, xV, mw, gY, bf, xW, xX, bS, mx, xY, bg, xZ, x0 int32
	var x1, x2, x3, bT, x4, x5, x6, x7, x8, my, mz, mA, gZ, dP, x9, ya int32
	var yb, yc, yd, ye, yf, dQ, yg, yh, mB, yi, yj, bU, dR, dS, yk, mC int32
	var yl, mD, ym, yn, g0, yo, dT, yp, mE, dU, yq, yr, mF, ys, bV, yt int32
	var mG, mH, g1, g2, yu, yv, yw, mI, yx, mJ, yy, g3, g4, g5, g6, yz int32
	var yA, yB, yC, yD, yE, bW, yF, yG, yH, mK, yI, bX, yJ, mL, dV, yK int32
	var yL, yM, mM, yN, yO, mN, mO, mP, mQ, mR, g7, yP, dW, yQ, g8, yR int32
	var yS, yT, yU, yV, mS, yW, yX, dX, mT, yY, yZ, y0, y1, y2, y3, y4 int32
	var mU, y5, mV, a1, mW, y6, y7, y8, mX, y9, za, g9, zb, mY, zc, zd int32
	var ze, zf, zg, zh, zi, mZ, zj, zk, zl, m0, zm, m1, zn, m2, zo, m3 int32
	var m4, dY, dZ, ax, zp, m5, zq, zr, zs, m6, bh, zt, m7, m8, zu, zv int32
	var ha, zw, d0, zx, zy, d1, zz, zA, zB, m9, zC, na, nb, hb, zD, nc int32
	var d2, d3, d4, N, zE, bY, zF, zG, zH, bi, zI, zJ, zK, hc, nd, ne int32
	var hd, J, af, ag, zL, nf, d5, he, bj, aJ, aK, d6, bZ, hf, ng, d7 int32
	var d8, zM, a2, d9, ea, zN, b0, zO, zP, zQ, nh, ni, zR, eb, hg, zS int32
	var nj, nk, nl, nm, hh, nn, hi, ec, ed, ee, no, zT, np, nq, bk, nr int32
	var ef, ns, nt, aL, nu, b1, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE int32
	var hj, hk, nF, nG, nH, nI, nJ, nK, nL, nM, nN, eg, eh, ei, ej, ek int32
	var el, em, zU, en, zV, zW, zX, eo, zY, nO, nP, zZ, hl, z0, nQ, nR int32
	var nS, ep, bl, ay, bm, eq, az, aA, z1, nT, z2, b2, as, z3, nU, z4 int32
	var bn, z5, z6, z7, z8, z9, b3, Aa, Ab, Ac, Ad, Ae, er, nV, nW, nX int32
	var nY, Af, Ag, Ah, Ai, Aj, Ak, Al, es, Am, An, nZ, n0, n1, hm, Ao int32
	var Ap, b4, b5, b6, et, Aq, n2, eu, Ar, n3, As, At, b7, Au, n4, bo int32
	var n5, Av, n6, ev, Aw, Ax, n7, Ay, bp, Az, hn, AA, n8, AB, AC, ho int32
	var AD, AE, n9, AF, hp, hq, hr, hs, AG, AH, AI, AJ, AK, AL, b8, AM int32
	var AN, AO, oa, AP, Q, AQ, AR, AS, ew, b9, AT, AU, AV, ht, AW, ob int32
	var AX, AY, oc, AZ, A0, A1, od, ex, hu, A2, oe, of, hv, og, oh, oi int32
	var A3, oj, ok, am, ca, ol, cb, A4, om, cc, cd, A5, A6, A7, ey, ce int32
	var cf, on, cg, ez, eA, bq, br, ch, ci, A8, A9, Ba, hw, Bb, oo, Bc int32
	var Bd, op, Be, hx, eB, eC, eD, eE, Bf, oq, or, eF, os, ot, ou, ov int32
	var ow, cj, hy, hz, hA, Bg, ox, oy, oz, hB, eG, eH, eI, Bh, Bi, eJ int32
	var Bj, oA, Bk, Bl, Bm, Bn, Bo, hC, Bp, Bq, Br, eK, hD, eL, Bs, Bt int32
	var Bu, Bv, Bw, Bx, By, hE, Bz, oB, BA, BB, eM, BC, oC, BD, BE, oD int32
	var oE, BF, BG, BH, BI, BJ, BK, hF, BL, BM, BN, oF, BO, bs, BP, oG int32
	var hG, BQ, BR, BS, BT, BU, BV, oH, BW, BX, hH, eN, BY, BZ, B0, B1 int32
	var B2, B3, B4, hI, B5, oI, B6, B7, hJ, B8, B9, oJ, Ca, oK, oL, Cb int32
	var Cc, Cd, Ce, Cf, Cg, oM, Ch, Ci, Cj, Ck, oN, oO, oP, oQ, oR, oS int32
	var Cl, Cm, oT, an, oU, I, eO, hK, A, X, aM, Y, aN, Z, aa, ab int32
	var ac, ad, ae, Cn, eP, Co, oV, hL, oW, Cp, Cq, hM, oX, oY, Cr, Cs int32
	var oZ, ck, eQ, cl, Ct, Cu, Cv, Cw, Cx, Cy, cm, Cz, CA, CB, CC, CD int32
	var cn, o0, hN, hO, hP, CE, CF, CG, CH, CI, CJ, CK, hQ, o1, CL, eR int32
	var CM, CN, o2, co, CO, CP, CQ, CR, CS, CT, CU, a3, CV, CW, CX, CY int32
	var CZ, C0, C1, C2, o3, C3, C4, o4, hR, C5, hS, o5, hT, hU, C6, o6 int32
	var C7, o7, cp, C8, C9, Da, Db, Dc, o8, Dd, De, Df, Dg, Dh, hV, Di int32
	var cq, Dj, o9, Dk, hW, eS, pa, pb, cr, eT, pc, Dl, eU, Dm, hX, Dn int32
	var Do, pd, Dp, pe, pf, pg, Dq, Dr, Ds, Dt, Du, Dv, cs, Dw, Dx, Dy int32
	var ph, Dz, ct, DA, DB, eV, DC, DD, DE, DF, DG, eW, DH, DI, DJ, DK int32
	var eX, hY, hZ, h0, DL, DM, DN, DO, DP, DQ, DR, h1, DS, DT, eY, DU int32
	var pi, pj, DV, DW, cu, DX, DY, DZ, D0, h2, h3, h4, D1, D2, pk, D3 int32
	var pl, D4, pm, pn, po, pp, pq, D5, D6, D7, D8, D9, Ea, eZ, Eb, Ec int32
	var Ed, pr, Ee, ps, h5, Ef, pt, Eg, pu, pv, pw, bt, bu, Eh, e0, Ei int32
	var h6, h7, Ej, bv, Ek, El, Em, En, Eo, cv, Ep, Eq, Er, Es, Et, e1 int32
	var px, py, pz, pA, Eu, Ev, Ew, Ex, Ey, Ez, EA, e2, EB, EC, pB, pC int32
	var pD, h8, ED, EE, cw, cx, cy, e3, EF, pE, e4, EG, pF, EH, EI, cz int32
	var EJ, pG, bw, pH, EK, pI, e5, EL, EM, pJ, EN, bx, EO, h9, EP, pK int32
	var EQ, ER, ia, ES, ET, pL, EU, ib, ic, id, ie, EV, EW, EX, EY, EZ int32
	var E0, cA, E1, E2, E3, pM, E4, aO, E5, pN, e6, E6, pO, pP, pQ, cB int32
	var by, E7, ig, pR, E8, E9, pS, Fa, e7, bz, Fb, Fc, Fd, ih, Fe, pT int32
	var Ff, Fg, ii, Fh, pU, ij, pV, pW, pX, pY, pZ, p0, Fi, p1, Fj, p2 int32
	var p3, ik, a4, cC, aB, aC, Fk, bA, Fl, e8, Fm, cD, Fn, Fo, Fp, Fq int32
	var Fr, cE, Fs, Ft, Fu, Fv, Fw, e9, p4, p5, p6, p7, Fx, Fy, Fz, FA int32
	var FB, FC, FD, fa, FE, FF, p8, p9, qa, il, FG, FH, cF, cG, cH, fb int32
	var FI, qb, fc, FJ, qc, FK, FL, cI, FM, qd, bB, qe, FN, qf, fd, FO int32
	var FP, qg, FQ, bC, FR, im, FS, qh, FT, FU, in, FV, FW, qi, FX, io int32
	var ip, iq, ir, FY, FZ, F0, F1, F2, F3, cJ, F4, F5, F6, qj, F7, ah int32
	var F8, fe, F9, Ga, Gb, qk, Gc, is, ql, Gd, Ge, cK, Gf, qm, ff, aP int32
	var it, Gg, qn, qo, iu, Gh, fg, Gi, Gj, Gk, qp, Gl, aD, Gm, fh, Gn int32
	var fi, Go, qq, fj, Gp, iv, bD, qr, qs, qt, qu, iw, qv, qw, qx, ix int32
	var qy, qz, Gq, cL, qA, cM, qB, qC, qD, qE, fk, Gr, fl, Gs, Gt, Gu int32
	var qF, Gv, fm, Gw, iy, Gx, Gy, Gz, GA, GB, qG, GC, GD, fn, qH, GE int32
	var GF, GG, GH, GI, GJ, GK, qI, GL, qJ, a5, qK, GM, GN, GO, qL, GP int32
	var GQ, iz, GR, qM, GS, GT, GU, GV, GW, GX, GY, qN, GZ, G3, G4, qO int32
	var G5, qP, G6, G7, G8, fo, a6, G9, bE, Ha, Hb, Hc, Hd, He, a7, Hf int32
	var Hg, Hh, Hi, Hj, Hk, Hl, iA, cN, iB, qQ, qR, fp, fq, Hm, Hn, Ho int32
	var Hp, Hq, Hr, Hs, fr, Ht, Hu, qS, fs, ft, Hv, Hw, fu, Hx, qT, qU int32
	var Hy, Hz, cO, HA, qV, fv, HB, qW, HC, qX, HD, bF, HE, qY, HF, qZ int32
	var iC, iD, HG, HH, HI, iE, HJ, iF, iG, iH, iI, iJ, HK, HL, HM, HN int32
	var HO, HP, a8, HQ, HR, HS, q0, HT, q1, HU, q2, q3, HV, HW, iK, q4 int32
	var HX, HY, iL, q5, q6, q7, q8, q9, ra, rb, rc, HZ, H0, rd, re, rf int32
	var H1, iM, iN, iO, iP, fw, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ int32
	var i0, H2, i1, H3, H4, H5, H6, H7, i2, H8, H9, Ia, fx, rg, rh, Ib int32
	var Ic, Id, Ie, If, Ig, Ih, i3, Ii, Ij, ri, Ik, fy, i4, Il, rj, Im int32
	var In, i5, Io, Ip, Iq, rk, Ir, Is, rl, rm, It, Iu, Iv, Iw, Ix, Iy int32
	var i6, Iz, IA, IB, IC, ID, cP, cQ, cR, bG, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, c3, IE, IF, IG, i7, i8, i9, ja, jb, jc, jd int32
	var fz, je, jf, jg, jh, ji, jj, jk, jl, IH, jm, II, IJ, IK, IL, IM int32
	var jn, IN, IO, IP, fA, rn, ro, IQ, IR, IS, IT, IU, IV, IW, jo, IX int32
	var IY, rp, IZ, fB, jp, I0, rq, I1, I2, jq, I3, I4, I5, rr, I6, I7 int32
	var rs, rt, I8, I9, Ja, Jb, Jc, Jd, jr, Je, Jf, Jg, Jh, Ji, js, jt int32
	var ju, jv, fC, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, Jj, jH int32
	var Jk, Jl, Jm, Jn, Jo, jI, Jp, Jq, Jr, fD, ru, rv, Js, Jt, Ju, Jv int32
	var Jw, Jx, Jy, jJ, Jz, JA, rw, JB, fE, jK, JC, rx, JD, JE, jL, JF int32
	var JG, JH, ry, JI, JJ, rz, rA, JK, JL, JM, JN, JO, JP, jM, JQ, JR int32
	var JS, JT, JU, jN, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ int32
	var fR, fS, fT, JV, JW, fU, JX, JY, JZ, c4, c5, c6, c7, c8, c9, da int32
	var db, dc, dd, de, df, dg, dh, di, dj, J0, rB, J1, J2, fV, jO, jP int32
	var jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, J3, rC, J4 int32
	var J5, J6, J7, J8, rD, J9, Ka, j3, rE, Kb, Kc, Kd, Ke, Kf, Kg, Kh int32
	var rF, Ki, Kj, fW, Kk, j4, j5, Kl, rG, Km, Kn, Ko, Kp, Kq, Kr, Ks int32
	var Kt, rH, Ku, Kv, Kw, Kx, Ky, fX, fY, fZ, dk, f0, f1, f2, f3, f4 int32
	var f5, f6, f7, f8, f9, ga, gb, Kz, KA, KB, d, e, f, g, h, i int32
	var j, k, l, n, o, p, q, r, s, t, KC, KD, KE, KF, KG, KH int32
	var R, KI, KJ, KK int32
	_ = B9
	S = 0
	rI = m.G1
	if rI == 2 {
		goto am
	}
	F = l0
	ao = l1
	C = l2
	ap = l3
	j6 = S
	j7 = S
	j8 = S
	at = S
	au = S
	ai = S
	bH = S
	W = S
	x = S
	z = S
	w = S
an:
	r2 = m.G1
	if r2 == 2 {
		goto ao
	}
	u = S
ap:
	r9 = m.G1
	if r9 == 0 {
		goto aq
	}
	O = j6
	c = j7
	a9 = j8
ar:
	sb = m.G1
	if sb == 0 {
		goto as
	}
	gc = ap
	aQ = a9
at:
	se = m.G1
	if se == 0 {
		goto au
	}
	ge = gc
	gf = bH
av:
	sf = m.G1
	kb = 0
	if base.B2i32(sf == kb)|base.B2i32(u == kb) != 0 {
		goto aw
	}
ax:
	sh = m.G1
	if sh == 0 {
		goto ay
	}
	kc = ge
	K = gf
az:
	si = m.G1
	if si != 0 {
		goto aA
	}
	dm = base.B2i32(uint32(F) < 256)
aB:
	sj = m.G1
	if sj == 0 {
		goto aC
	}
	bJ = dm
aD:
	sl = m.G1
	if base.B2i32(sl == 0)|base.B2i32(u == 1) != 0 {
		goto aE
	}
	gr = au
aF:
	s6 = m.G1
	if s6 == 0 {
		ku = bJ
		T = gr
		goto aG
	}
	kp = bJ
	kq = gr
aH:
	s7 = m.G1
	if s7 == 0 {
		goto aI
	}
	ks = kp
	kt = kq
aJ:
	ku = ks
	T = kt
aG:
	s8 = m.G1
	if s8 == 0 {
		goto aK
	}
	du = ao
	aT = ku
	U = aQ
	bb = at
aL:
	s9 = m.G1
	if s9 == 0 {
		goto aM
	}
	gw = du
aN:
	tb = m.G1
	if base.B2i32(tb == 0)|base.B2i32(u == 2) != 0 {
		goto aO
	}
	dv = bb
aP:
	tI = m.G1
	if tI == 0 {
		goto aQ
	}
	kK = F
	kL = gw
aR:
	aj = kK
	bc = kL
	y = dv
b:
	tJ = m.G1
	if tJ == 0 {
		goto aS
	}
	av = aT
aT:
	tL = m.G1
	if tL == 0 {
		goto aU
	}
	gy = bc
	gz = ai
aV:
	tN = m.G1
	if base.B2i32(tN == 0)|base.B2i32(u == 3) != 0 {
		goto aW
	}
	dx = gz
aX:
	uk = m.G1
	if uk == 0 {
		goto aY
	}
	kZ = aj
	k0 = gy
	k1 = T
aZ:
	G = kZ
	bN = k0
	v = k1
	B = dx
c:
	ul = m.G1
	if ul == 0 {
		goto a0
	}
	dz = bN
	ak = W
a1:
	un = m.G1
	if base.B2i32(un == 0)|base.B2i32(u == 4) != 0 {
		goto a2
	}
	aq = av
a3:
	uU = m.G1
	if uU != 0 {
		goto a4
	}
	bd = base.B2i32(aq == 2)
a5:
	uV = m.G1
	if uV == 0 {
		goto a6
	}
	dC = bd
	gA = aq
	gB = O
a7:
	uZ = m.G1
	if base.B2i32(uZ == 0)|base.B2i32(u == 5) != 0 {
		goto a8
	}
	lk = dC
a9:
	vw = m.G1
	if vw == 0 {
		goto ba
	}
	bO = lk
	dE = gA
	aV = gB
bb:
	vy = m.G1
	if bO != 0 {
		goto bc
	}
	lo = 1
bd:
	if lo != 0 {
		goto be
	}
	aW = dE
bf:
	vC = m.G1
	if vC == 0 {
		goto bg
	}
	dF = bO
bh:
	vH = m.G1
	if base.B2i32(vH == 0)|base.B2i32(u == 7) != 0 {
		goto bi
	}
	ls = dF
bj:
	vK = m.G1
	if vK == 0 {
		goto bk
	}
	dG = ls
bl:
	vM = m.G1
	if base.B2i32(vM == 0)|base.B2i32(u == 8) != 0 {
		goto bm
	}
	lD = ak
bn:
	lE = dG
	lF = aW
	lG = aV
	aw = lD
bo:
	wj = m.G1
	if wj == 0 {
		goto bp
	}
	lH = lE
	lI = lF
bq:
	aH = lH
	ar = lI
	gH = lG
	lJ = U
	gI = K
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wk = m.G1
	if wk == 0 {
		goto bs
	}
	dH = lJ
bt:
	wm = m.G1
	if base.B2i32(wm == 0)|base.B2i32(u == 9) != 0 {
		goto bu
	}
	lT = dH
bv:
	wT = m.G1
	if wT == 0 {
		goto bw
	}
	dJ = gH
	bP = lT
	H = gI
bx:
	wV = m.G1
	if H != 0 {
		goto by
	}
	lX = 1
bz:
	if lX != 0 {
		goto bA
	}
	dK = dJ
bB:
	wZ = m.G1
	if wZ == 0 {
		goto bC
	}
	aI = dK
	dL = bP
bD:
	w3 = m.G1
	if base.B2i32(w3 == 0)|base.B2i32(u == 11) != 0 {
		goto bE
	}
	l7 = dL
bF:
	w6 = m.G1
	if w6 == 0 {
		goto bG
	}
	dM = l7
bH:
	w8 = m.G1
	if base.B2i32(w8 == 0)|base.B2i32(u == 12) != 0 {
		goto bI
	}
	a0 = dM
bJ:
	xF = m.G1
	if xF == 0 {
		goto bK
	}
	mj = aH
	mk = ar
bL:
	xG = m.G1
	if xG == 0 {
		goto bM
	}
	E = G
	be = mj
	V = mk
	L = aw
bN:
	xI = m.G1
	if xI == 0 {
		goto bO
	}
	dN = be
	gQ = aI
	al = a0
bP:
	xK = m.G1
	if xK == 0 {
		goto bQ
	}
	gS = C
	gT = gQ
bR:
	xM = m.G1
	if base.B2i32(xM == 0)|base.B2i32(u == 13) != 0 {
		goto bS
	}
bT:
	xO = m.G1
	if xO == 0 {
		goto bU
	}
	ms = gS
	gU = gT
bV:
	xP = m.G1
	if xP == 0 {
		goto bW
	}
	dO = dN
	D = ms
bX:
	xR = m.G1
	if xR == 0 {
		goto bY
	}
	gW = dO
	gX = gU
bZ:
	xT = m.G1
	if base.B2i32(xT == 0)|base.B2i32(u == 14) != 0 {
		goto b0
	}
	mw = gW
b1:
	gY = mw
	bf = gX
u:
	xW = m.G1
	xX = m.G1
	if xX != 0 {
		goto b2
	}
	bS = base.B2i32(B == 2)
b3:
	if bS != 0 {
		goto b4
	}
	mx = 1
b5:
	if mx != 0 {
		goto b6
	}
	mR = bS
	g7 = V
b7:
	yP = m.G1
	if yP == 0 {
		goto b8
	}
	dW = mR
b9:
	yQ = m.G1
	if base.B2i32(yQ == 0)|base.B2i32(u == 17) != 0 {
		goto ca
	}
	m1 = dW
cb:
	zn = m.G1
	if zn == 0 {
		goto cc
	}
	dY = m1
	dZ = g7
	ax = bf
cd:
	zp = m.G1
	if dY != 0 {
		goto ce
	}
	m5 = 1
cf:
	if m5 != 0 {
		goto cg
	}
	bh = dZ
ch:
	zt = m.G1
	if zt == 0 {
		goto ci
	}
	d0 = dY
cj:
	zx = m.G1
	if zx == 0 {
		goto ck
	}
	d1 = d0
cl:
	zz = m.G1
	if base.B2i32(zz == 0)|base.B2i32(u == 19) != 0 {
		goto cm
	}
	m9 = d1
cn:
	zC = m.G1
	if zC == 0 {
		goto co
	}
	d2 = m9
	d3 = bh
	d4 = al
	N = z
cp:
	zE = m.G1
	if zE == 0 {
		goto cq
	}
	bY = x
cr:
	zF = m.G1
	if base.B2i32(zF == 0)|base.B2i32(u == 20) != 0 {
		goto cs
	}
	bi = d3
ct:
	zI = m.G1
	if zI == 0 {
		goto cu
	}
	hd = d2
	J = d4
	af = bY
	ag = w
cv:
	zL = m.G1
	if zL == 0 {
		goto cw
	}
	eg = hd
	eh = bi
	ei = ax
	ej = y
	ek = B
	el = H
	em = L
cx:
	zU = m.G1
	if zU == 0 {
		goto cy
	}
	en = eg
cz:
	zV = m.G1
	if base.B2i32(zV == 0)|base.B2i32(u == 21) != 0 {
		goto cA
	}
	eo = en
cB:
	zY = m.G1
	if eo != 0 {
		goto cC
	}
	nO = 1
cD:
	if nO == 0 {
		ep = eo
		bl = eh
		ay = ei
		bm = ej
		eq = ek
		az = el
		aA = em
		goto g
	}
	nP = eo
cE:
	zZ = m.G1
	if zZ == 0 {
		goto cF
	}
	nR = nP
	nS = eh
cG:
	ep = nR
	bl = nS
	ay = ei
	bm = ej
	eq = ek
	az = el
	aA = em
g:
	z1 = m.G1
	if z1 == 0 {
		goto cH
	}
	b2 = ep
	as = eq
cI:
	z3 = m.G1
	if b2 != 0 {
		goto cJ
	}
	nU = 1
cK:
	if nU != 0 {
		goto cL
	}
	oN = b2
	oO = bl
	oP = ay
	oQ = bm
	oR = az
	oS = aA
cM:
	Cl = m.G1
	if Cl == 0 {
		goto cN
	}
	oT = oO
cO:
	an = E
	oU = oN
	I = D
	eO = oT
	hK = oP
	A = c
	X = u
	aM = J
	Y = oQ
	aN = v
	Z = as
	aa = oR
	ab = oS
	ac = af
	ad = N
	ae = ag
cP:
	Cn = m.G1
	if Cn != 0 {
		goto cQ
	}
	eP = eO & 1
cR:
	Co = m.G1
	if Co == 0 {
		goto cS
	}
	ck = eP
	eQ = eO
	cl = hK
cT:
	Ct = m.G1
	if base.B2i32(Ct == 0)|base.B2i32(X == 29) != 0 {
		goto cU
	}
	ct = eQ
cV:
	DA = m.G1
	if DA|ct != 0 {
		goto cW
	}
	h5 = 2
cX:
	Ef = m.G1
	if Ef == 0 {
		goto cY
	}
	pu = ck
	pv = h5
cZ:
	pw = pu
	bt = pv
	bu = cl
c0:
	Eh = m.G1
	if Eh != 0 {
		goto c1
	}
	e0 = bt & 1
c2:
	Ei = m.G1
	if Ei == 0 {
		goto c3
	}
	h7 = e0
c4:
	Ej = m.G1
	if base.B2i32(Ej == 0)|base.B2i32(X == 31) != 0 {
		goto c5
	}
	aO = h7
c6:
	E5 = m.G1
	if E5 == 0 {
		goto c7
	}
	e6 = bt
c8:
	E6 = m.G1
	if E6 == 0 {
		goto c9
	}
	pO = aM
da:
	pP = e6
	pQ = bu
	cB = pO
	by = aN
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E7 = m.G1
	if E7 == 0 {
		goto dc
	}
	e7 = pP
	bz = pQ
dd:
	Fb = m.G1
	if base.B2i32(Fb == 0)|base.B2i32(X == 32) != 0 {
		goto de
	}
	ih = e7
df:
	Fe = m.G1
	if base.B2i32(Fe == 0)|base.B2i32(X == 33) != 0 {
		goto dg
	}
	ii = ih
dh:
	Fh = m.G1
	if Fh == 0 {
		goto di
	}
	pV = cB
	pW = by
dj:
	pX = ii
	pY = bz
	pZ = pV
	p0 = pW
dk:
	Fi = m.G1
	if Fi == 0 {
		goto dl
	}
	p2 = aO
	p3 = pX
dm:
	ik = p2
	a4 = p3
	cC = pY
	aB = pZ
	aC = p0
v:
	Fk = m.G1
	if Fk != 0 {
		goto dn
	}
	bA = a4 & 1
do:
	Fl = m.G1
	if Fl == 0 {
		goto dp
	}
	e8 = an
dq:
	Fm = m.G1
	if base.B2i32(Fm == 0)|base.B2i32(X == 34) != 0 {
		goto dr
	}
	ah = cC
ds:
	F8 = m.G1
	if F8 == 0 {
		goto dt
	}
	fe = e8
du:
	F9 = m.G1
	if base.B2i32(F9 == 0)|base.B2i32(X == 35) != 0 {
		goto dv
	}
	qk = fe
dw:
	Gc = m.G1
	if Gc == 0 {
		goto dx
	}
	ff = qk
	aP = bA
	it = a4
dy:
	Gg = m.G1
	if ff != 0 {
		goto dz
	}
	qn = 1
dA:
	if qn != 0 {
		goto dB
	}
	qE = ff
	fk = it
dC:
	Gr = m.G1
	if Gr != 0 {
		goto dD
	}
	fl = A + 8
dE:
	Gs = m.G1
	if base.B2i32(Gs == 0)|base.B2i32(X == 37) != 0 {
		goto dF
	}
	qF = fl
dG:
	Gv = m.G1
	if Gv == 0 {
		goto dH
	}
	fm = qF
dI:
	Gw = m.G1
	if base.B2i32(Gw == 0)|base.B2i32(X == 38) != 0 {
		goto dJ
	}
	qP = fm
dK:
	G6 = m.G1
	if G6 == 0 {
		goto dL
	}
	fo = qP
	a6 = fk
dM:
	G9 = m.G1
	if base.B2i32(G9 == 0)|base.B2i32(X == 39) != 0 {
		goto dN
	}
	q1 = fo
dO:
	HU = m.G1
	if HU == 0 {
		goto dP
	}
	q6 = q1
	q7 = aP
	q8 = ah
dQ:
	q9 = q6
	ra = q7
	rb = a6
	rc = q8
dR:
	HZ = m.G1
	if HZ == 0 {
		goto dS
	}
	iM = q9
	iN = ra
	iO = I
	iP = rb
	fw = rc
	iQ = A
	iR = X
	iS = aB
	iT = Y
	iU = aC
	iV = Z
	iW = aa
	iX = ab
	iY = ac
	iZ = ad
	i0 = ae
dT:
	H2 = m.G1
	if base.B2i32(H2 == 0)|base.B2i32(iR == 40) != 0 {
		goto dU
	}
dV:
	ID = m.G1
	if ID == 0 {
		goto dW
	}
	cP = iM
	cQ = iN
	cR = iO
	bG = iP
	cS = fw
	cT = iQ
	cU = iR
	cV = iS
	cW = iT
	cX = iU
	cY = iV
	cZ = iW
	c0 = iX
	c1 = iY
	c2 = iZ
	c3 = i0
h:
	IE = m.G1
	if base.B2i32(IE == 0)|base.B2i32(cU == 41) != 0 {
		goto dX
	}
dY:
	IG = m.G1
	if IG == 0 {
		goto dZ
	}
	i7 = cP
	i8 = cQ
	i9 = cR
	ja = bG
	jb = cS
	jc = cT
	jd = cU
	fz = cV
	je = cW
	jf = cX
	jg = cY
	jh = cZ
	ji = c0
	jj = c1
	jk = c2
	jl = c3
d0:
	IH = m.G1
	if base.B2i32(IH == 0)|base.B2i32(jd == 42) != 0 {
		goto d1
	}
d2:
	Ji = m.G1
	if Ji == 0 {
		goto d3
	}
	js = i7
	jt = i8
	ju = i9
	jv = ja
	fC = jb
	jw = jc
	jx = jd
	jy = fz
	jz = je
	jA = jf
	jB = jg
	jC = jh
	jD = ji
	jE = jj
	jF = jk
	jG = jl
d4:
	Jj = m.G1
	if base.B2i32(Jj == 0)|base.B2i32(jx == 43) != 0 {
		goto d5
	}
d6:
	JU = m.G1
	if JU == 0 {
		goto d7
	}
	jN = js
	fF = jt
	fG = ju
	fH = jv
	fI = fC
	fJ = jw
	fK = jx
	fL = jy
	fM = jz
	fN = jA
	fO = jB
	fP = jC
	fQ = jD
	fR = jE
	fS = jF
	fT = jG
w:
	JV = m.G1
	if JV == 0 {
		goto d8
	}
	fU = jN
d9:
	JX = m.G1
	if base.B2i32(JX == 0)|base.B2i32(fK == 44) != 0 {
		goto ea
	}
eb:
	JZ = m.G1
	if JZ == 0 {
		goto ec
	}
	c4 = fU
	c5 = fF
	c6 = fG
	c7 = fH
	c8 = fI
	c9 = fJ
	da = fK
	db = fL
	dc = fM
	dd = fN
	de = fO
	df = fP
	dg = fQ
	dh = fR
	di = fS
	dj = fT
i:
	J0 = m.G1
	if base.B2i32(J0 == 0)|base.B2i32(da == 45) != 0 {
		goto ed
	}
ee:
	J2 = m.G1
	if J2 == 0 {
		goto ef
	}
	fV = c4
	jO = c5
	jP = c6
	jQ = c7
	jR = c8
	jS = c9
	jT = da
	jU = db
	jV = dc
	jW = dd
	jX = de
	jY = df
	jZ = dg
	j0 = dh
	j1 = di
	j2 = dj
eg:
	J3 = m.G1
	if base.B2i32(J3 == 0)|base.B2i32(jT == 46) != 0 {
		goto eh
	}
ei:
	Ky = m.G1
	if Ky == 0 {
		goto ej
	}
	fX = fV
	fY = jO
	fZ = jP
	dk = jQ
	f0 = jR
	f1 = jS
	f2 = jT
	f3 = jU
	f4 = jV
	f5 = jW
	f6 = jX
	f7 = jY
	f8 = jZ
	f9 = j0
	ga = j1
	gb = j2
j:
	Kz = m.G1
	if base.B2i32(Kz == 0)|base.B2i32(f2 == 47) != 0 {
		goto ek
	}
el:
	KB = m.G1
	if KB == 0 {
		goto em
	}
	m.StepsLeft = b
	return
am:
	rJ = m.G2
	rK = m.G2
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	*(*int32)(unsafe.Add(a, uint32(rJ))) = rL - 60
	rM = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(rM)))
	rN = *(*int32)(unsafe.Add(a, uint32(P)))
	rO = *(*int32)(unsafe.Add(a, uint32(P)+8))
	rP = *(*int32)(unsafe.Add(a, uint32(P)+12))
	rQ = *(*int32)(unsafe.Add(a, uint32(P)+16))
	rR = *(*int32)(unsafe.Add(a, uint32(P)+20))
	rS = *(*int32)(unsafe.Add(a, uint32(P)+24))
	rT = *(*int32)(unsafe.Add(a, uint32(P)+28))
	rU = *(*int32)(unsafe.Add(a, uint32(P)+32))
	rV = *(*int32)(unsafe.Add(a, uint32(P)+36))
	rW = *(*int32)(unsafe.Add(a, uint32(P)+40))
	rX = *(*int32)(unsafe.Add(a, uint32(P)+44))
	rY = *(*int32)(unsafe.Add(a, uint32(P)+48))
	rZ = *(*int32)(unsafe.Add(a, uint32(P)+52))
	r0 = *(*int32)(unsafe.Add(a, uint32(P)+56))
	r1 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	F = rN
	ao = r1
	C = rO
	ap = rP
	j6 = rQ
	j7 = rR
	j8 = rS
	at = rT
	au = rU
	ai = rW
	bH = rV
	W = rX
	x = rY
	z = rZ
	w = r0
	goto an
a:
	KC = m.G2
	KD = *(*int32)(unsafe.Add(a, uint32(KC)))
	*(*int32)(unsafe.Add(a, uint32(KD))) = t
	KE = m.G2
	KF = m.G2
	KG = *(*int32)(unsafe.Add(a, uint32(KF)))
	*(*int32)(unsafe.Add(a, uint32(KE))) = KG + 4
	KH = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(KH)))
	*(*int32)(unsafe.Add(a, uint32(R))) = d
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(R)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(R)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(R)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(R)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(R)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(R)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(R)+56)) = s
	KI = m.G2
	KJ = m.G2
	KK = *(*int32)(unsafe.Add(a, uint32(KJ)))
	*(*int32)(unsafe.Add(a, uint32(KI))) = KK + 60
	m.StepsLeft = b
	return
ao:
	r3 = m.G2
	r4 = m.G2
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	*(*int32)(unsafe.Add(a, uint32(r3))) = r5 - 4
	r6 = m.G2
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	u = r8
	goto ap
aq:
	sa = m.G0
	dl = sa - 4128
	m.G0 = dl
	*(*int32)(unsafe.Add(a, uint32(dl)+4)) = ap
	O = dl
	c = dl
	a9 = base.B2i32(ap == 0)
	goto ar
as:
	if a9 != 0 {
		fX = F
		fY = ao
		fZ = C
		dk = ap
		f0 = O
		f1 = c
		f2 = u
		f3 = a9
		f4 = at
		f5 = au
		f6 = ai
		f7 = bH
		f8 = W
		f9 = x
		ga = z
		gb = w
		goto j
	}
	if ap&3 != 0 {
		fX = F
		fY = ao
		fZ = C
		dk = ap
		f0 = O
		f1 = c
		f2 = u
		f3 = a9
		f4 = at
		f5 = au
		f6 = ai
		f7 = bH
		f8 = W
		f9 = x
		ga = z
		gb = w
		goto j
	}
	sc = *(*int32)(unsafe.Add(a, uint32(ap)))
	if sc&31 != 12 {
		fX = F
		fY = ao
		fZ = C
		dk = ap
		f0 = O
		f1 = c
		f2 = u
		f3 = a9
		f4 = at
		f5 = au
		f6 = ai
		f7 = bH
		f8 = W
		f9 = x
		ga = z
		gb = w
		goto j
	}
	sd = *(*int32)(unsafe.Add(a, uint32(ap+16)))
	j9 = sd & -2
	gc = j9
	aQ = j9
	goto at
au:
	bI = gc
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ka = base.B2i32(bI == 18068332)
	if bI == 18068332 {
		kc = bI
		K = ka
		goto az
	}
	gd = *(*int32)(unsafe.Add(a, uint32(bI+52)))
	if gd != 0 {
		bI = gd
		goto en
	}
	ge = gd
	gf = ka
	goto av
aw:
	m.StepsLeft = b - 1
	Fn3988(m, aQ, 18068332)
	a = m.M
	b = m.StepsLeft
	sg = m.G1
	if sg == 1 {
		d = F
		e = ao
		f = C
		g = ge
		h = O
		i = c
		j = aQ
		k = at
		l = au
		n = ai
		o = gf
		p = W
		q = x
		r = z
		s = w
		t = 0
		goto a
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	dm = kc
	goto aB
aC:
	if dm != 0 {
		kp = dm
		kq = au
		goto aH
	}
	sk = base.B2i32(1073741824 <= uint32(F))
	if 1073741824 <= uint32(F) {
		fV = F
		jO = ao
		jP = C
		jQ = sk
		jR = O
		jS = c
		jT = u
		jU = aQ
		jV = at
		jW = au
		jX = ai
		jY = K
		jZ = W
		j0 = x
		j1 = z
		j2 = w
		goto eg
	}
	bJ = F << 2
	goto aD
aE:
	bK = 0
	sm = m.G1
	if sm == 2 {
		goto eo
	}
	gg = c
	bL = bJ
	gh = 1
	kd = bK
	ke = bK
	dn = bK
	do = bK
ep:
	sy = m.G1
	if sy == 2 {
		goto eq
	}
	dp = bK
er:
	sF = m.G1
	if sF == 0 {
		goto es
	}
	dq = kd
	dr = ke
et:
	sH = m.G1
	if sH == 0 {
		goto eu
	}
	ds = gg
ev:
	sJ = m.G1
	kg = 0
	if base.B2i32(sJ == kg)|base.B2i32(dp == kg) != 0 {
		goto ew
	}
ex:
	sL = m.G1
	if sL == 0 {
		goto ey
	}
	bM = ds
ez:
	sM = m.G1
	if sM == 0 {
		goto eA
	}
	dt = dq
eB:
	sN = m.G1
	if base.B2i32(sN == 0)|base.B2i32(dp == 1) != 0 {
		goto eC
	}
	ba = dt
eD:
	sQ = m.G1
	if sQ == 0 {
		goto eE
	}
	gi = dn
	gj = do
eF:
	sS = m.G1
	if base.B2i32(sS == 0)|base.B2i32(dp == 2) != 0 {
		goto eG
	}
	gk = bM
eH:
	sV = m.G1
	if sV == 0 {
		goto eI
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ko = 1
	s5 = m.G1
	if s5 == ko {
		d = F
		e = ao
		f = C
		g = bJ
		h = O
		i = c
		j = aQ
		k = at
		l = au
		n = ai
		o = K
		p = W
		q = x
		r = z
		s = w
		t = ko
		goto a
	}
	gr = kn
	goto aF
eo:
	sn = m.G2
	so = m.G2
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	*(*int32)(unsafe.Add(a, uint32(sn))) = sp - 28
	sq = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(sq)))
	sr = *(*int32)(unsafe.Add(a, uint32(aR)))
	ss = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	st = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	su = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	sv = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	sw = *(*int32)(unsafe.Add(a, uint32(aR)+24))
	sx = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	gg = sr
	bL = sx
	gh = ss
	kd = st
	ke = su
	dn = sv
	do = sw
	goto ep
k:
	sW = m.G2
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	*(*int32)(unsafe.Add(a, uint32(sX))) = gq
	sY = m.G2
	sZ = m.G2
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	*(*int32)(unsafe.Add(a, uint32(sY))) = s0 + 4
	s1 = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(s1)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = gl
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = gh
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = gm
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = dr
	*(*int32)(unsafe.Add(a, uint32(aS)+20)) = gn
	*(*int32)(unsafe.Add(a, uint32(aS)+24)) = gp
	s2 = m.G2
	s3 = m.G2
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	*(*int32)(unsafe.Add(a, uint32(s2))) = s4 + 28
	kn = 0
	goto x
eq:
	sz = m.G2
	sA = m.G2
	sB = *(*int32)(unsafe.Add(a, uint32(sA)))
	*(*int32)(unsafe.Add(a, uint32(sz))) = sB - 4
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	dp = sE
	goto er
es:
	sG = m.G0
	kf = sG - 16
	m.G0 = kf
	dq = base.B2i32(0 <= bL)
	dr = kf
	goto et
eu:
	if dq != 0 {
		bM = gg
		goto ez
	}
	sI = *(*int32)(unsafe.Add(a, _consts[25]))
	ds = sI
	goto ev
ew:
	kh = 0
	m.StepsLeft = b - 1
	Fn3962(m, ds, 16964780, kh)
	a = m.M
	b = m.StepsLeft
	sK = m.G1
	if sK == 1 {
		gl = ds
		gm = dq
		gn = dn
		gp = do
		gq = kh
		goto k
	}
	goto ex
ey:
	base.Wasm_trap_unreachable()
	for {
	}
eA:
	ki = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(dr)+12)) = ki
	dt = ki
	goto eB
eC:
	kj = 0
	m.StepsLeft = b - 1
	sO = Fn4428(m, dt, kj, 32794, 1610612736, kj, 16)
	a = m.M
	b = m.StepsLeft
	kk = 1
	sP = m.G1
	if sP == kk {
		gl = bM
		gm = dt
		gn = dn
		gp = do
		gq = kk
		goto k
	}
	ba = sO
	goto eD
eE:
	m.StepsLeft = b - 1
	Fn4438(m)
	a = m.M
	b = m.StepsLeft
	kl = ba + 12
	sR = 0
	*(*uint8)(unsafe.Add(a, uint32(kl))) = uint8(sR)
	km = ba + 4
	*(*int64)(unsafe.Add(a, uint32(km))) = 0
	*(*int32)(unsafe.Add(a, uint32(bM))) = ba
	gi = kl
	gj = km
	goto eF
eG:
	m.StepsLeft = b - 1
	sT = Fn4561(m, bL)
	a = m.M
	b = m.StepsLeft
	sU = m.G1
	if sU == 1 {
		gl = bM
		gm = ba
		gn = gi
		gp = gj
		gq = 2
		goto k
	}
	gk = sT
	goto eH
eI:
	*(*int32)(unsafe.Add(a, uint32(ba+8))) = bL
	*(*int32)(unsafe.Add(a, uint32(gj))) = gk
	*(*uint8)(unsafe.Add(a, uint32(gi))) = uint8(gh)
	m.G0 = dr + 16
	kn = gk
	goto x
aI:
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = gs
	gt = O - (F<<2+15)&-16
	m.G0 = gt
	kr = base.B2i32(F == gs)
	if F == gs {
		c4 = F
		c5 = ao
		c6 = C
		c7 = kr
		c8 = O
		c9 = c
		da = u
		db = aQ
		dc = at
		dd = gt
		de = ai
		df = K
		dg = W
		dh = x
		di = z
		dj = w
		goto i
	}
	ks = kr
	kt = gt
	goto aJ
aK:
	kv = 2
	gu = F << (uint(kv) % 32)
	kw = 0
	kx = base.B2i32(gu == kw)
	if kx == kw {
		goto eJ
	}
eK:
	ky = *(*int32)(unsafe.Add(a, uint32(gu+T-4)))
	du = base.B2i32(ky == 0)
	aT = ky
	U = kx
	bb = kv
	goto aL
eJ:
	base.MemoryCopy(m, T, ao, gu)
	goto eK
aM:
	if du != 0 {
		aj = F
		bc = du
		y = bb
		goto b
	}
	kz = aT & 3
	if kz != 0 {
		aj = F
		bc = kz
		y = bb
		goto b
	}
	ta = *(*int32)(unsafe.Add(a, uint32(aT)))
	gv = ta&31 - 5
	switch gv {
	case 0, 2:
		aj = F
		bc = gv
		y = bb
		goto b
	default:
	}
	gw = gv
	goto aN
aO:
	kA = 0
	tc = m.G1
	if tc == 2 {
		goto eL
	}
	aE = aT
eM:
	tj = m.G1
	if tj == 2 {
		goto eN
	}
	kB = kA
eO:
	tq = m.G1
	if tq != 0 {
		goto eP
	}
	kC = base.B2i32(aE == 0)
eQ:
	tr = m.G1
	if tr == 0 {
		goto eR
	}
eS:
	tt = m.G1
	kD = 0
	if base.B2i32(tt == kD)|base.B2i32(kB == kD) != 0 {
		goto eT
	}
	kE = aE
eU:
	kF = kE
eV:
	tw = m.G1
	if tw == 0 {
		goto eW
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	tH = m.G1
	if tH == 1 {
		d = F
		e = gw
		f = C
		g = aT
		h = O
		i = c
		j = U
		k = bb
		l = T
		n = ai
		o = K
		p = W
		q = x
		r = z
		s = w
		t = 2
		goto a
	}
	dv = kH
	goto aP
eL:
	td = m.G2
	te = m.G2
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	*(*int32)(unsafe.Add(a, uint32(td))) = tf - 4
	tg = m.G2
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	ti = *(*int32)(unsafe.Add(a, uint32(th)))
	aE = ti
	goto eM
eX:
	tx = m.G2
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	*(*int32)(unsafe.Add(a, uint32(ty))) = 0
	tz = m.G2
	tA = m.G2
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	kG = 4
	*(*int32)(unsafe.Add(a, uint32(tz))) = tB + kG
	tC = m.G2
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	*(*int32)(unsafe.Add(a, uint32(tD))) = aE
	tE = m.G2
	tF = m.G2
	tG = *(*int32)(unsafe.Add(a, uint32(tF)))
	*(*int32)(unsafe.Add(a, uint32(tE))) = tG + kG
	kH = 0
	goto y
eN:
	tk = m.G2
	tl = m.G2
	tm = *(*int32)(unsafe.Add(a, uint32(tl)))
	*(*int32)(unsafe.Add(a, uint32(tk))) = tm - 4
	tn = m.G2
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	tp = *(*int32)(unsafe.Add(a, uint32(to)))
	kB = tp
	goto eO
eP:
	kC = kA
	goto eQ
eR:
	if kC != 0 {
		goto z
	}
	if aE&3 != 0 {
		goto z
	}
	ts = *(*int32)(unsafe.Add(a, uint32(aE)))
	if ts&31 == 8 {
		kF = aE
		goto eV
	}
z:
	goto eS
eT:
	m.StepsLeft = b - 1
	tu = Fn6065(m, aE, 8, 16857204, 3409)
	a = m.M
	b = m.StepsLeft
	tv = m.G1
	if tv == 1 {
		goto eX
	}
	kE = tu
	goto eU
eW:
	kH = kF
	goto y
aQ:
	kI = base.B2i32(dv != 2)
	if kI == 0 {
		goto eY
	}
	dw = F - 1
	kJ = base.B2i32(dw == 0)
	if dw == 0 {
		c4 = dw
		c5 = kJ
		c6 = C
		c7 = aT
		c8 = O
		c9 = c
		da = u
		db = U
		dc = dv
		dd = T
		de = ai
		df = K
		dg = W
		dh = x
		di = z
		dj = w
		goto i
	}
	kK = dw
	kL = kJ
	goto aR
eY:
	aj = F
	bc = kI
	y = 2
	goto b
aS:
	tK = *(*int32)(unsafe.Add(a, uint32(T)))
	av = tK
	goto aT
aU:
	if av == 0 {
		goto eZ
	}
	kM = 0
	kN = base.B2i32(av&3 == kM)
	if kN == kM {
		goto e0
	}
	kO = 2
	tM = *(*int32)(unsafe.Add(a, uint32(av)))
	gx = tM&31 - 5
	switch gx {
	case 0, 2:
		G = aj
		bN = gx
		v = T
		B = kO
		goto c
	default:
	}
	gy = gx
	gz = kO
	goto aV
eZ:
	G = aj
	bN = bc
	v = T
	B = 2
	goto c
e0:
	G = aj
	bN = kN
	v = T
	B = 2
	goto c
aW:
	kP = 0
	tO = m.G1
	if tO == 2 {
		goto e1
	}
	aF = av
e2:
	tV = m.G1
	if tV == 2 {
		goto e3
	}
	kQ = kP
e4:
	t2 = m.G1
	if t2 != 0 {
		goto e5
	}
	kR = base.B2i32(aF == 0)
e6:
	t3 = m.G1
	if t3 == 0 {
		goto e7
	}
e8:
	t5 = m.G1
	kS = 0
	if base.B2i32(t5 == kS)|base.B2i32(kQ == kS) != 0 {
		goto e9
	}
	kT = aF
fa:
	kU = kT
fb:
	t8 = m.G1
	if t8 == 0 {
		goto fc
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	uj = m.G1
	if uj == 1 {
		d = aj
		e = gy
		f = C
		g = av
		h = O
		i = c
		j = U
		k = y
		l = T
		n = gz
		o = K
		p = W
		q = x
		r = z
		s = w
		t = 3
		goto a
	}
	dx = kW
	goto aX
e1:
	tP = m.G2
	tQ = m.G2
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	*(*int32)(unsafe.Add(a, uint32(tP))) = tR - 4
	tS = m.G2
	tT = *(*int32)(unsafe.Add(a, uint32(tS)))
	tU = *(*int32)(unsafe.Add(a, uint32(tT)))
	aF = tU
	goto e2
fd:
	t9 = m.G2
	ua = *(*int32)(unsafe.Add(a, uint32(t9)))
	*(*int32)(unsafe.Add(a, uint32(ua))) = 0
	ub = m.G2
	uc = m.G2
	ud = *(*int32)(unsafe.Add(a, uint32(uc)))
	kV = 4
	*(*int32)(unsafe.Add(a, uint32(ub))) = ud + kV
	ue = m.G2
	uf = *(*int32)(unsafe.Add(a, uint32(ue)))
	*(*int32)(unsafe.Add(a, uint32(uf))) = aF
	ug = m.G2
	uh = m.G2
	ui = *(*int32)(unsafe.Add(a, uint32(uh)))
	*(*int32)(unsafe.Add(a, uint32(ug))) = ui + kV
	kW = 0
	goto A
e3:
	tW = m.G2
	tX = m.G2
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	*(*int32)(unsafe.Add(a, uint32(tW))) = tY - 4
	tZ = m.G2
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)))
	kQ = t1
	goto e4
e5:
	kR = kP
	goto e6
e7:
	if kR != 0 {
		goto B
	}
	if aF&3 != 0 {
		goto B
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if t4&31 == 8 {
		kU = aF
		goto fb
	}
B:
	goto e8
e9:
	m.StepsLeft = b - 1
	t6 = Fn6065(m, aF, 8, 16857204, 3409)
	a = m.M
	b = m.StepsLeft
	t7 = m.G1
	if t7 == 1 {
		goto fd
	}
	kT = t6
	goto fa
fc:
	kW = kU
	goto A
aY:
	kX = base.B2i32(dx != 2)
	if kX == 0 {
		goto fe
	}
	dy = aj - 1
	kY = base.B2i32(dy == 0)
	if dy == 0 {
		c4 = dy
		c5 = kY
		c6 = C
		c7 = av
		c8 = O
		c9 = c
		da = u
		db = U
		dc = y
		dd = T
		de = dx
		df = K
		dg = W
		dh = x
		di = z
		dj = w
		goto i
	}
	kZ = dy
	k0 = kY
	k1 = T + 4
	goto aZ
fe:
	G = aj
	bN = kX
	v = T
	B = 2
	goto c
a0:
	um = *(*int32)(unsafe.Add(a, uint32(v)))
	dz = um
	ak = 0
	goto a1
a2:
	k2 = 0
	uo = m.G1
	if uo == 2 {
		goto ff
	}
	aG = dz
fg:
	uv = m.G1
	if uv == 2 {
		goto fh
	}
	k3 = k2
fi:
	uC = m.G1
	if uC != 0 {
		goto fj
	}
	k4 = base.B2i32(aG == 0)
fk:
	uD = m.G1
	if uD == 0 {
		goto fl
	}
fm:
	uF = m.G1
	k5 = 0
	if base.B2i32(uF == k5)|base.B2i32(k3 == k5) != 0 {
		goto fn
	}
	k6 = aG
fo:
	k7 = k6
fp:
	uI = m.G1
	if uI == 0 {
		goto fq
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	uT = m.G1
	if uT == 1 {
		d = G
		e = dz
		f = C
		g = av
		h = O
		i = c
		j = U
		k = y
		l = v
		n = B
		o = K
		p = ak
		q = x
		r = z
		s = w
		t = 4
		goto a
	}
	aq = k9
	goto a3
ff:
	up = m.G2
	uq = m.G2
	ur = *(*int32)(unsafe.Add(a, uint32(uq)))
	*(*int32)(unsafe.Add(a, uint32(up))) = ur - 4
	us = m.G2
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	uu = *(*int32)(unsafe.Add(a, uint32(ut)))
	aG = uu
	goto fg
fr:
	uJ = m.G2
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	*(*int32)(unsafe.Add(a, uint32(uK))) = 0
	uL = m.G2
	uM = m.G2
	uN = *(*int32)(unsafe.Add(a, uint32(uM)))
	k8 = 4
	*(*int32)(unsafe.Add(a, uint32(uL))) = uN + k8
	uO = m.G2
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	*(*int32)(unsafe.Add(a, uint32(uP))) = aG
	uQ = m.G2
	uR = m.G2
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	*(*int32)(unsafe.Add(a, uint32(uQ))) = uS + k8
	k9 = 0
	goto C
fh:
	uw = m.G2
	ux = m.G2
	uy = *(*int32)(unsafe.Add(a, uint32(ux)))
	*(*int32)(unsafe.Add(a, uint32(uw))) = uy - 4
	uz = m.G2
	uA = *(*int32)(unsafe.Add(a, uint32(uz)))
	uB = *(*int32)(unsafe.Add(a, uint32(uA)))
	k3 = uB
	goto fi
fj:
	k4 = k2
	goto fk
fl:
	if k4 != 0 {
		goto D
	}
	if aG&3 != 0 {
		goto D
	}
	uE = *(*int32)(unsafe.Add(a, uint32(aG)))
	if uE&31 == 7 {
		k7 = aG
		goto fp
	}
D:
	goto fm
fn:
	m.StepsLeft = b - 1
	uG = Fn6065(m, aG, 7, 16781379, 3361)
	a = m.M
	b = m.StepsLeft
	uH = m.G1
	if uH == 1 {
		goto fr
	}
	k6 = uG
	goto fo
fq:
	k9 = k7
	goto C
a4:
	bd = dz
	goto a5
a6:
	if bd != 0 {
		lE = bd
		lF = aq
		lG = O
		aw = ak
		goto bo
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if dA&8192 == 0 {
		goto fs
	}
	if dA&4161536 != 65536 {
		jN = G
		fF = bd
		fG = C
		fH = aq
		fI = dA
		fJ = c
		fK = u
		fL = U
		fM = y
		fN = v
		fO = B
		fP = K
		fQ = ak
		fR = x
		fS = z
		fT = w
		goto w
	}
	dB = aq + 12
ft:
	la = *(*int32)(unsafe.Add(a, uint32(dB)))
	uY = *(*int32)(unsafe.Add(a, uint32(dB+4)))
	*(*int32)(unsafe.Add(a, uint32(v))) = uY
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = la
	dC = c + 16
	gA = dB
	gB = la
	goto a7
fs:
	uW = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	if uW != 2 {
		jN = G
		fF = bd
		fG = C
		fH = aq
		fI = dA
		fJ = c
		fK = u
		fL = U
		fM = y
		fN = v
		fO = B
		fP = K
		fQ = ak
		fR = x
		fS = z
		fT = w
		goto w
	}
	uX = *(*int32)(unsafe.Add(a, uint32(aq+20)))
	dB = uX
	goto ft
a8:
	gC = 0
	u0 = m.G1
	if u0 == 2 {
		goto fu
	}
	dD = dC
	lc = gC
fv:
	u7 = m.G1
	if u7 == 2 {
		goto fw
	}
	ld = gC
fx:
	ve = m.G1
	if ve == 0 {
		goto fy
	}
	aU = lc
	lf = gC
fz:
	vf = m.G1
	if vf == 0 {
		goto fA
	}
fB:
	vh = m.G1
	lg = 0
	if base.B2i32(vh == lg)|base.B2i32(ld == lg) != 0 {
		goto fC
	}
	gD = aU
fD:
	vk = m.G1
	if vk == 0 {
		goto fE
	}
fF:
	lh = gD
fG:
	vl = m.G1
	if vl == 0 {
		goto fH
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	vv = m.G1
	if vv == 1 {
		d = G
		e = dC
		f = C
		g = gA
		h = gB
		i = c
		j = U
		k = y
		l = v
		n = B
		o = K
		p = ak
		q = x
		r = z
		s = w
		t = 5
		goto a
	}
	lk = lj
	goto a9
fu:
	u1 = m.G2
	u2 = m.G2
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	*(*int32)(unsafe.Add(a, uint32(u1))) = u3 - 8
	u4 = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(u4)))
	u5 = *(*int32)(unsafe.Add(a, uint32(lb)))
	u6 = *(*int32)(unsafe.Add(a, uint32(lb)+4))
	dD = u5
	lc = u6
	goto fv
fI:
	vm = m.G2
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	*(*int32)(unsafe.Add(a, uint32(vn))) = 0
	vo = m.G2
	vp = m.G2
	vq = *(*int32)(unsafe.Add(a, uint32(vp)))
	*(*int32)(unsafe.Add(a, uint32(vo))) = vq + 4
	vr = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(vr)))
	*(*int32)(unsafe.Add(a, uint32(li))) = dD
	*(*int32)(unsafe.Add(a, uint32(li)+4)) = aU
	vs = m.G2
	vt = m.G2
	vu = *(*int32)(unsafe.Add(a, uint32(vt)))
	*(*int32)(unsafe.Add(a, uint32(vs))) = vu + 8
	lj = 0
	goto E
fw:
	u8 = m.G2
	u9 = m.G2
	va = *(*int32)(unsafe.Add(a, uint32(u9)))
	*(*int32)(unsafe.Add(a, uint32(u8))) = va - 4
	vb = m.G2
	vc = *(*int32)(unsafe.Add(a, uint32(vb)))
	vd = *(*int32)(unsafe.Add(a, uint32(vc)))
	ld = vd
	goto fx
fy:
	le = *(*int32)(unsafe.Add(a, uint32(dD)))
	aU = le
	lf = base.B2i32(le == 0)
	goto fz
fA:
	if lf != 0 {
		goto F
	}
	if aU&3 != 0 {
		goto F
	}
	vg = *(*int32)(unsafe.Add(a, uint32(aU)))
	if vg&31 == 5 {
		lh = aU
		goto fG
	}
F:
	goto fB
fC:
	m.StepsLeft = b - 1
	vi = Fn6063(m, aU, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	vj = m.G1
	if vj == 1 {
		goto fI
	}
	gD = vi
	goto fD
fE:
	*(*int32)(unsafe.Add(a, uint32(dD))) = gD
	goto fF
fH:
	lj = lh
	goto E
ba:
	ll = *(*int32)(unsafe.Add(a, uint32(c)+16))
	vx = *(*int32)(unsafe.Add(a, uint32(ll)))
	lm = 127
	ln = int32(uint32(vx)>>22) & lm
	bO = base.B2i32(ln != lm)
	dE = ln
	aV = ll
	goto bb
bc:
	lo = vy
	goto bd
be:
	vz = m.G1
	if base.B2i32(vz == 0)|base.B2i32(u == 6) != 0 {
		goto fJ
	}
	lp = dE
fK:
	aW = lp
	goto bf
fJ:
	m.StepsLeft = b - 1
	vA = Fn3537(m, aV)
	a = m.M
	b = m.StepsLeft
	vB = m.G1
	if vB == 1 {
		d = G
		e = bO
		f = C
		g = dE
		h = aV
		i = c
		j = U
		k = y
		l = v
		n = B
		o = K
		p = ak
		q = x
		r = z
		s = w
		t = 6
		goto a
	}
	lp = vA
	goto fK
bg:
	lq = 0
	if aW < lq {
		gE = lq
		goto G
	}
	lr = aW & 16777215
	vD = *(*int32)(unsafe.Add(a, _consts[26]))
	if vD <= lr {
		gE = 0
		goto G
	}
	vE = *(*int32)(unsafe.Add(a, uint32(lr<<4)+uint32(_consts[39])))
	gE = vE
G:
	vF = *(*int32)(unsafe.Add(a, uint32(gE+12)))
	if 2 <= vF {
		js = G
		jt = bO
		ju = C
		jv = aW
		fC = aV
		jw = c
		jx = u
		jy = U
		jz = y
		jA = v
		jB = B
		jC = K
		jD = ak
		jE = x
		jF = z
		jG = w
		goto d4
	}
	vG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dF = vG
	goto bh
bi:
	m.StepsLeft = b - 1
	vI = Fn7582(m, dF)
	a = m.M
	b = m.StepsLeft
	vJ = m.G1
	if vJ == 1 {
		d = G
		e = dF
		f = C
		g = aW
		h = aV
		i = c
		j = U
		k = y
		l = v
		n = B
		o = K
		p = ak
		q = x
		r = z
		s = w
		t = 7
		goto a
	}
	ls = vI
	goto bj
bk:
	vL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dG = vL
	goto bl
bm:
	lt = 0
	vN = m.G1
	if vN == 2 {
		goto fL
	}
	aX = dG
	lv = lt
fM:
	vU = m.G1
	if vU == 2 {
		goto fN
	}
	lw = lt
fO:
	v1 = m.G1
	if v1 == 0 {
		goto fP
	}
	gF = lv
fQ:
	v3 = m.G1
	if v3 == 0 {
		goto fR
	}
	gG = gF
fS:
	v5 = m.G1
	lx = 0
	if base.B2i32(v5 == lx)|base.B2i32(lw == lx) != 0 {
		goto fT
	}
	lz = aX
fU:
	lA = lz
fV:
	v8 = m.G1
	if v8 == 0 {
		goto fW
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	wi = m.G1
	if wi == 1 {
		d = G
		e = dG
		f = C
		g = aW
		h = aV
		i = c
		j = U
		k = y
		l = v
		n = B
		o = K
		p = ak
		q = x
		r = z
		s = w
		t = 8
		goto a
	}
	lD = lC
	goto bn
fL:
	vO = m.G2
	vP = m.G2
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)))
	*(*int32)(unsafe.Add(a, uint32(vO))) = vQ - 8
	vR = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(vR)))
	vS = *(*int32)(unsafe.Add(a, uint32(lu)))
	vT = *(*int32)(unsafe.Add(a, uint32(lu)+4))
	aX = vS
	lv = vT
	goto fM
fX:
	v9 = m.G2
	wa = *(*int32)(unsafe.Add(a, uint32(v9)))
	*(*int32)(unsafe.Add(a, uint32(wa))) = 0
	wb = m.G2
	wc = m.G2
	wd = *(*int32)(unsafe.Add(a, uint32(wc)))
	*(*int32)(unsafe.Add(a, uint32(wb))) = wd + 4
	we = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(we)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = aX
	*(*int32)(unsafe.Add(a, uint32(lB)+4)) = gG
	wf = m.G2
	wg = m.G2
	wh = *(*int32)(unsafe.Add(a, uint32(wg)))
	*(*int32)(unsafe.Add(a, uint32(wf))) = wh + 8
	lC = 0
	goto H
fN:
	vV = m.G2
	vW = m.G2
	vX = *(*int32)(unsafe.Add(a, uint32(vW)))
	*(*int32)(unsafe.Add(a, uint32(vV))) = vX - 4
	vY = m.G2
	vZ = *(*int32)(unsafe.Add(a, uint32(vY)))
	v0 = *(*int32)(unsafe.Add(a, uint32(vZ)))
	lw = v0
	goto fO
fP:
	v2 = *(*int32)(unsafe.Add(a, uint32(aX)))
	gF = base.B2i32(v2&18432 == 2048)
	goto fQ
fR:
	if gF != 0 {
		lA = aX
		goto fV
	}
	m.StepsLeft = b - 1
	v4 = Fn6026(m, aX)
	a = m.M
	b = m.StepsLeft
	gG = v4
	goto fS
fT:
	ly = 1
	m.StepsLeft = b - 1
	v6 = Fn7501(m, gG, aX, ly)
	a = m.M
	b = m.StepsLeft
	v7 = m.G1
	if v7 == ly {
		goto fX
	}
	lz = v6
	goto fU
fW:
	lC = lA
	goto H
bp:
	lH = G
	lI = v
	goto bq
bs:
	wl = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = wl
	dH = c + 16
	goto bt
bu:
	gJ = 0
	wn = m.G1
	if wn == 2 {
		goto fY
	}
	dI = dH
	lL = gJ
fZ:
	wu = m.G1
	if wu == 2 {
		goto f0
	}
	lM = gJ
f1:
	wB = m.G1
	if wB == 0 {
		goto f2
	}
	aY = lL
	lO = gJ
f3:
	wC = m.G1
	if wC == 0 {
		goto f4
	}
f5:
	wE = m.G1
	lP = 0
	if base.B2i32(wE == lP)|base.B2i32(lM == lP) != 0 {
		goto f6
	}
	gK = aY
f7:
	wH = m.G1
	if wH == 0 {
		goto f8
	}
f9:
	lQ = gK
ga:
	wI = m.G1
	if wI == 0 {
		goto gb
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	wS = m.G1
	if wS == 1 {
		d = G
		e = aH
		f = C
		g = ar
		h = gH
		i = c
		j = dH
		k = y
		l = v
		n = B
		o = gI
		p = aw
		q = x
		r = z
		s = w
		t = 9
		goto a
	}
	lT = lS
	goto bv
fY:
	wo = m.G2
	wp = m.G2
	wq = *(*int32)(unsafe.Add(a, uint32(wp)))
	*(*int32)(unsafe.Add(a, uint32(wo))) = wq - 8
	wr = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(wr)))
	ws = *(*int32)(unsafe.Add(a, uint32(lK)))
	wt = *(*int32)(unsafe.Add(a, uint32(lK)+4))
	dI = ws
	lL = wt
	goto fZ
gc:
	wJ = m.G2
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	*(*int32)(unsafe.Add(a, uint32(wK))) = 0
	wL = m.G2
	wM = m.G2
	wN = *(*int32)(unsafe.Add(a, uint32(wM)))
	*(*int32)(unsafe.Add(a, uint32(wL))) = wN + 4
	wO = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(wO)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = dI
	*(*int32)(unsafe.Add(a, uint32(lR)+4)) = aY
	wP = m.G2
	wQ = m.G2
	wR = *(*int32)(unsafe.Add(a, uint32(wQ)))
	*(*int32)(unsafe.Add(a, uint32(wP))) = wR + 8
	lS = 0
	goto I
f0:
	wv = m.G2
	ww = m.G2
	wx = *(*int32)(unsafe.Add(a, uint32(ww)))
	*(*int32)(unsafe.Add(a, uint32(wv))) = wx - 4
	wy = m.G2
	wz = *(*int32)(unsafe.Add(a, uint32(wy)))
	wA = *(*int32)(unsafe.Add(a, uint32(wz)))
	lM = wA
	goto f1
f2:
	lN = *(*int32)(unsafe.Add(a, uint32(dI)))
	aY = lN
	lO = base.B2i32(lN == 0)
	goto f3
f4:
	if lO != 0 {
		goto J
	}
	if aY&3 != 0 {
		goto J
	}
	wD = *(*int32)(unsafe.Add(a, uint32(aY)))
	if wD&31 == 5 {
		lQ = aY
		goto ga
	}
J:
	goto f5
f6:
	m.StepsLeft = b - 1
	wF = Fn6063(m, aY, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	wG = m.G1
	if wG == 1 {
		goto gc
	}
	gK = wF
	goto f7
f8:
	*(*int32)(unsafe.Add(a, uint32(dI))) = gK
	goto f9
gb:
	lS = lQ
	goto I
bw:
	lU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	wU = *(*int32)(unsafe.Add(a, uint32(lU)))
	lV = 127
	lW = int32(uint32(wU)>>22) & lV
	dJ = lW
	bP = lU
	H = base.B2i32(lW != lV)
	goto bx
by:
	lX = wV
	goto bz
bA:
	wW = m.G1
	if base.B2i32(wW == 0)|base.B2i32(u == 10) != 0 {
		goto gd
	}
	lY = dJ
ge:
	dK = lY
	goto bB
gd:
	m.StepsLeft = b - 1
	wX = Fn3537(m, bP)
	a = m.M
	b = m.StepsLeft
	wY = m.G1
	if wY == 1 {
		d = G
		e = aH
		f = C
		g = ar
		h = dJ
		i = c
		j = bP
		k = y
		l = v
		n = B
		o = H
		p = aw
		q = x
		r = z
		s = w
		t = 10
		goto a
	}
	lY = wX
	goto ge
bC:
	lZ = 0
	if dK < lZ {
		gL = lZ
		goto K
	}
	l4 = dK & 16777215
	w0 = *(*int32)(unsafe.Add(a, _consts[26]))
	if w0 <= l4 {
		gL = 0
		goto K
	}
	w1 = *(*int32)(unsafe.Add(a, uint32(l4<<4)+uint32(_consts[39])))
	gL = w1
K:
	l5 = *(*int32)(unsafe.Add(a, uint32(gL+12)))
	l6 = base.B2i32(2 <= l5)
	if 2 <= l5 {
		i7 = G
		i8 = aH
		i9 = C
		ja = ar
		jb = l6
		jc = c
		jd = u
		fz = bP
		je = y
		jf = v
		jg = B
		jh = H
		ji = aw
		jj = x
		jk = z
		jl = w
		goto d0
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aI = l6
	dL = w2
	goto bD
bE:
	m.StepsLeft = b - 1
	w4 = Fn7582(m, dL)
	a = m.M
	b = m.StepsLeft
	w5 = m.G1
	if w5 == 1 {
		d = G
		e = aH
		f = C
		g = ar
		h = aI
		i = c
		j = dL
		k = y
		l = v
		n = B
		o = H
		p = aw
		q = x
		r = z
		s = w
		t = 11
		goto a
	}
	l7 = w4
	goto bF
bG:
	w7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dM = w7
	goto bH
bI:
	l8 = 0
	w9 = m.G1
	if w9 == 2 {
		goto gf
	}
	aZ = dM
	ma = l8
gg:
	xg = m.G1
	if xg == 2 {
		goto gh
	}
	mb = l8
gi:
	xn = m.G1
	if xn == 0 {
		goto gj
	}
	gM = ma
gk:
	xp = m.G1
	if xp == 0 {
		goto gl
	}
	gN = gM
gm:
	xr = m.G1
	mc = 0
	if base.B2i32(xr == mc)|base.B2i32(mb == mc) != 0 {
		goto gn
	}
	me = aZ
gp:
	mf = me
gq:
	xu = m.G1
	if xu == 0 {
		goto gr
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	xE = m.G1
	if xE == 1 {
		d = G
		e = aH
		f = C
		g = ar
		h = aI
		i = c
		j = dM
		k = y
		l = v
		n = B
		o = H
		p = aw
		q = x
		r = z
		s = w
		t = 12
		goto a
	}
	a0 = mh
	goto bJ
gf:
	xa = m.G2
	xb = m.G2
	xc = *(*int32)(unsafe.Add(a, uint32(xb)))
	*(*int32)(unsafe.Add(a, uint32(xa))) = xc - 8
	xd = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(xd)))
	xe = *(*int32)(unsafe.Add(a, uint32(l9)))
	xf = *(*int32)(unsafe.Add(a, uint32(l9)+4))
	aZ = xe
	ma = xf
	goto gg
gs:
	xv = m.G2
	xw = *(*int32)(unsafe.Add(a, uint32(xv)))
	*(*int32)(unsafe.Add(a, uint32(xw))) = 0
	xx = m.G2
	xy = m.G2
	xz = *(*int32)(unsafe.Add(a, uint32(xy)))
	*(*int32)(unsafe.Add(a, uint32(xx))) = xz + 4
	xA = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(xA)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = aZ
	*(*int32)(unsafe.Add(a, uint32(mg)+4)) = gN
	xB = m.G2
	xC = m.G2
	xD = *(*int32)(unsafe.Add(a, uint32(xC)))
	*(*int32)(unsafe.Add(a, uint32(xB))) = xD + 8
	mh = 0
	goto L
gh:
	xh = m.G2
	xi = m.G2
	xj = *(*int32)(unsafe.Add(a, uint32(xi)))
	*(*int32)(unsafe.Add(a, uint32(xh))) = xj - 4
	xk = m.G2
	xl = *(*int32)(unsafe.Add(a, uint32(xk)))
	xm = *(*int32)(unsafe.Add(a, uint32(xl)))
	mb = xm
	goto gi
gj:
	xo = *(*int32)(unsafe.Add(a, uint32(aZ)))
	gM = base.B2i32(xo&18432 == 2048)
	goto gk
gl:
	if gM != 0 {
		mf = aZ
		goto gq
	}
	m.StepsLeft = b - 1
	xq = Fn6026(m, aZ)
	a = m.M
	b = m.StepsLeft
	gN = xq
	goto gm
gn:
	md = 1
	m.StepsLeft = b - 1
	xs = Fn7501(m, gN, aZ, md)
	a = m.M
	b = m.StepsLeft
	xt = m.G1
	if xt == md {
		goto gs
	}
	me = xs
	goto gp
gr:
	mh = mf
	goto L
bK:
	*(*int32)(unsafe.Add(a, uint32(ar))) = a0
	mi = ar + 4
	gO = aH - 1
	if gO != 0 {
		aH = gO
		ar = mi
		gH = aI
		lJ = a0
		gI = H
		goto br
	}
	mj = gO
	mk = mi
	goto bL
bM:
	if aw == 0 {
		goto gt
	}
	mn = G
	mo = aw
gu:
	gP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = gP
	E = mn
	be = base.B2i32(gP == 0)
	V = gP
	L = mo
	goto bN
gt:
	xH = *(*int32)(unsafe.Add(a, uint32(v)))
	if G != 1 {
		goto gv
	}
	ml = 0
gw:
	if C != 0 {
		goto gx
	}
	mm = G
gy:
	mn = mm
	mo = xH
	goto gu
gv:
	ml = G
	goto gw
gx:
	mm = ml
	goto gy
bO:
	if be != 0 {
		cP = E
		cQ = be
		cR = C
		bG = V
		cS = aI
		cT = c
		cU = u
		cV = a0
		cW = y
		cX = v
		cY = B
		cZ = H
		c0 = L
		c1 = x
		c2 = z
		c3 = w
		goto h
	}
	if V&3 != 0 {
		cP = E
		cQ = be
		cR = C
		bG = V
		cS = aI
		cT = c
		cU = u
		cV = a0
		cW = y
		cX = v
		cY = B
		cZ = H
		c0 = L
		c1 = x
		c2 = z
		c3 = w
		goto h
	}
	xJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if xJ&31 != 12 {
		cP = E
		cQ = be
		cR = C
		bG = V
		cS = aI
		cT = c
		cU = u
		cV = a0
		cW = y
		cX = v
		cY = B
		cZ = H
		c0 = L
		c1 = x
		c2 = z
		c3 = w
		goto h
	}
	mp = *(*int32)(unsafe.Add(a, uint32(V+16)))
	mq = mp & -2
	dN = mp
	gQ = mq
	al = mq
	goto bP
bQ:
	bQ = gQ
gz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xL = base.B2i32(bQ == 18068332)
	if bQ == 18068332 {
		ms = xL
		gU = bQ
		goto bV
	}
	mr = bQ + 52
	gR = *(*int32)(unsafe.Add(a, uint32(mr)))
	if gR != 0 {
		bQ = gR
		goto gz
	}
	gS = mr
	gT = gR
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn3988(m, al, 18068332)
	a = m.M
	b = m.StepsLeft
	xN = m.G1
	if xN == 1 {
		d = E
		e = dN
		f = gS
		g = V
		h = gT
		i = c
		j = al
		k = y
		l = v
		n = B
		o = H
		p = L
		q = x
		r = z
		s = w
		t = 13
		goto a
	}
	goto bT
bU:
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	mt = V + 20
	if dN&1 == 0 {
		goto gA
	}
	gV = mt
gB:
	base.MemoryFill(m, gV, int32(0), int32(96))
	dO = base.B2i32(y == 2)
	D = gV
	goto bX
gA:
	xQ = *(*int32)(unsafe.Add(a, uint32(mt)))
	gV = xQ
	goto gB
bY:
	if dO != 0 {
		gY = dO
		bf = gU
		goto u
	}
	mu = *(*int32)(unsafe.Add(a, uint32(y)))
	if mu&32768 == 0 {
		goto gC
	}
	xS = *(*int32)(unsafe.Add(a, uint32(y+28)))
	bR = xS
gD:
	mv = base.B2i32(bR == 0)
	if bR == 0 {
		gY = mv
		bf = bR
		goto u
	}
	gW = mv
	gX = bR
	goto bZ
gC:
	bR = int32(uint32(mu)>>16) & 15
	goto gD
b0:
	m.StepsLeft = b - 1
	xU = Fn4702(m, y, 3610, V)
	a = m.M
	b = m.StepsLeft
	xV = m.G1
	if xV == 1 {
		d = E
		e = gW
		f = D
		g = V
		h = gX
		i = c
		j = al
		k = y
		l = v
		n = B
		o = H
		p = L
		q = x
		r = z
		s = w
		t = 14
		goto a
	}
	mw = xU
	goto b1
b2:
	bS = gY
	goto b3
b4:
	mx = xW
	goto b5
b6:
	xY = m.G1
	if base.B2i32(xY == 0)|base.B2i32(u == 15) != 0 {
		goto gE
	}
	bX = V
gF:
	yJ = m.G1
	if yJ == 0 {
		goto gG
	}
	dV = bS
gH:
	yK = m.G1
	if base.B2i32(yK == 0)|base.B2i32(u == 16) != 0 {
		goto gI
	}
	mM = dV
gJ:
	yN = m.G1
	if yN == 0 {
		goto gK
	}
	mP = mM
	mQ = bX
gL:
	mR = mP
	g7 = mQ
	goto b7
gE:
	bg = 0
	xZ = m.G1
	if xZ == 2 {
		goto gM
	}
	my = bg
	mz = bg
	mA = bg
	gZ = bg
	dP = bg
gN:
	x9 = m.G1
	if x9 == 2 {
		goto gO
	}
	dQ = bg
gP:
	yg = m.G1
	if yg == 0 {
		goto gQ
	}
	bU = my
	dR = mz
	dS = mA
gR:
	yk = m.G1
	if dR != 0 {
		goto gS
	}
	mC = 1
gT:
	if mC != 0 {
		goto gU
	}
	dT = bU
gV:
	yp = m.G1
	if yp == 0 {
		goto gW
	}
	dU = dR
gX:
	yq = m.G1
	if base.B2i32(yq == 0)|base.B2i32(dQ == 1) != 0 {
		goto gY
	}
	bV = dT
gZ:
	yt = m.G1
	if yt == 0 {
		goto g0
	}
	g1 = dU
	g2 = dP
g1:
	yu = m.G1
	if base.B2i32(yu == 0)|base.B2i32(dQ == 2) != 0 {
		goto g2
	}
	mI = gZ
g3:
	yx = m.G1
	if yx == 0 {
		goto g4
	}
g5:
	mJ = bV
g6:
	yy = m.G1
	if yy == 0 {
		goto g7
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	yI = m.G1
	if yI == 1 {
		d = E
		e = bS
		f = D
		g = V
		h = bf
		i = c
		j = al
		k = y
		l = v
		n = B
		o = H
		p = L
		q = x
		r = z
		s = w
		t = 15
		goto a
	}
	bX = mK
	goto gF
gM:
	x0 = m.G2
	x1 = m.G2
	x2 = *(*int32)(unsafe.Add(a, uint32(x1)))
	*(*int32)(unsafe.Add(a, uint32(x0))) = x2 - 20
	x3 = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(x3)))
	x4 = *(*int32)(unsafe.Add(a, uint32(bT)))
	x5 = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	x6 = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	x7 = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	x8 = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	my = x4
	mz = x5
	mA = x6
	gZ = x8
	dP = x7
	goto gN
l:
	yz = m.G2
	yA = *(*int32)(unsafe.Add(a, uint32(yz)))
	*(*int32)(unsafe.Add(a, uint32(yA))) = g6
	yB = m.G2
	yC = m.G2
	yD = *(*int32)(unsafe.Add(a, uint32(yC)))
	*(*int32)(unsafe.Add(a, uint32(yB))) = yD + 4
	yE = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(yE)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = g3
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = g4
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = dS
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = g5
	*(*int32)(unsafe.Add(a, uint32(bW)+16)) = gZ
	yF = m.G2
	yG = m.G2
	yH = *(*int32)(unsafe.Add(a, uint32(yG)))
	*(*int32)(unsafe.Add(a, uint32(yF))) = yH + 20
	mK = 0
	goto M
gO:
	ya = m.G2
	yb = m.G2
	yc = *(*int32)(unsafe.Add(a, uint32(yb)))
	*(*int32)(unsafe.Add(a, uint32(ya))) = yc - 4
	yd = m.G2
	ye = *(*int32)(unsafe.Add(a, uint32(yd)))
	yf = *(*int32)(unsafe.Add(a, uint32(ye)))
	dQ = yf
	goto gP
gQ:
	yh = m.G0
	mB = yh - 16
	m.G0 = mB
	yi = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	yj = Fn4548(m, 24)
	a = m.M
	b = m.StepsLeft
	bU = yi
	dR = base.B2i32(yj == 0)
	dS = mB
	goto gR
gS:
	mC = yk
	goto gT
gU:
	yl = m.G1
	mD = 0
	if base.B2i32(yl == mD)|base.B2i32(dQ == mD) != 0 {
		goto g8
	}
	g0 = bU
g9:
	yo = m.G1
	if yo == 0 {
		mJ = g0
		goto g6
	}
	dT = g0
	goto gV
g8:
	m.StepsLeft = b - 1
	ym = Fn4432(m, bU, 8199, 24)
	a = m.M
	b = m.StepsLeft
	yn = m.G1
	if yn == 1 {
		g3 = bU
		g4 = dR
		g5 = dP
		g6 = 0
		goto l
	}
	g0 = ym
	goto g9
gW:
	mE = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(dS)+12)) = mE
	dU = mE
	goto gX
gY:
	m.StepsLeft = b - 1
	yr = Fn4431(m, dU, dT, 7, 24)
	a = m.M
	b = m.StepsLeft
	mF = 1
	ys = m.G1
	if ys == mF {
		g3 = dT
		g4 = dU
		g5 = dP
		g6 = mF
		goto l
	}
	bV = yr
	goto gZ
g0:
	mG = bV + 20
	*(*int32)(unsafe.Add(a, uint32(mG))) = 0
	mH = bV + 12
	*(*int64)(unsafe.Add(a, uint32(mH))) = 0
	g1 = mG
	g2 = mH
	goto g1
g2:
	m.StepsLeft = b - 1
	yv = Fn4506(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	yw = m.G1
	if yw == 1 {
		g3 = bV
		g4 = g1
		g5 = g2
		g6 = 2
		goto l
	}
	mI = yv
	goto g3
g4:
	*(*int32)(unsafe.Add(a, uint32(g2))) = 0
	*(*int32)(unsafe.Add(a, uint32(g1))) = mI
	goto g5
g7:
	m.G0 = dS + 16
	mK = mJ
	goto M
gG:
	mL = 0
	*(*int32)(unsafe.Add(a, uint32(bX+4))) = mL
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = mL
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bX
	dV = c + 16
	goto gH
gI:
	m.StepsLeft = b - 1
	yL = Fn4702(m, B, 3611, dV)
	a = m.M
	b = m.StepsLeft
	yM = m.G1
	if yM == 1 {
		d = E
		e = dV
		f = D
		g = bX
		h = bf
		i = c
		j = al
		k = y
		l = v
		n = B
		o = H
		p = L
		q = x
		r = z
		s = w
		t = 16
		goto a
	}
	mM = yL
	goto gJ
gK:
	yO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(D+88))) = yO
	mN = D + 84
	mO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(mN))) = mO
	mP = mN
	mQ = mO
	goto gL
b8:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = L
	dW = c + 16
	goto b9
ca:
	g8 = 0
	yR = m.G1
	if yR == 2 {
		goto ha
	}
	dX = dW
	mT = g8
hb:
	yY = m.G1
	if yY == 2 {
		goto hc
	}
	mU = g8
hd:
	y5 = m.G1
	if y5 == 0 {
		goto he
	}
	a1 = mT
	mW = g8
hf:
	y6 = m.G1
	if y6 == 0 {
		goto hg
	}
hh:
	y8 = m.G1
	mX = 0
	if base.B2i32(y8 == mX)|base.B2i32(mU == mX) != 0 {
		goto hi
	}
	g9 = a1
hj:
	zb = m.G1
	if zb == 0 {
		goto hk
	}
hl:
	mY = g9
hm:
	zc = m.G1
	if zc == 0 {
		goto hn
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	zm = m.G1
	if zm == 1 {
		d = E
		e = dW
		f = D
		g = g7
		h = bf
		i = c
		j = al
		k = y
		l = v
		n = B
		o = H
		p = L
		q = x
		r = z
		s = w
		t = 17
		goto a
	}
	m1 = m0
	goto cb
ha:
	yS = m.G2
	yT = m.G2
	yU = *(*int32)(unsafe.Add(a, uint32(yT)))
	*(*int32)(unsafe.Add(a, uint32(yS))) = yU - 8
	yV = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(yV)))
	yW = *(*int32)(unsafe.Add(a, uint32(mS)))
	yX = *(*int32)(unsafe.Add(a, uint32(mS)+4))
	dX = yW
	mT = yX
	goto hb
ho:
	zd = m.G2
	ze = *(*int32)(unsafe.Add(a, uint32(zd)))
	*(*int32)(unsafe.Add(a, uint32(ze))) = 0
	zf = m.G2
	zg = m.G2
	zh = *(*int32)(unsafe.Add(a, uint32(zg)))
	*(*int32)(unsafe.Add(a, uint32(zf))) = zh + 4
	zi = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(zi)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = dX
	*(*int32)(unsafe.Add(a, uint32(mZ)+4)) = a1
	zj = m.G2
	zk = m.G2
	zl = *(*int32)(unsafe.Add(a, uint32(zk)))
	*(*int32)(unsafe.Add(a, uint32(zj))) = zl + 8
	m0 = 0
	goto N
hc:
	yZ = m.G2
	y0 = m.G2
	y1 = *(*int32)(unsafe.Add(a, uint32(y0)))
	*(*int32)(unsafe.Add(a, uint32(yZ))) = y1 - 4
	y2 = m.G2
	y3 = *(*int32)(unsafe.Add(a, uint32(y2)))
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)))
	mU = y4
	goto hd
he:
	mV = *(*int32)(unsafe.Add(a, uint32(dX)))
	a1 = mV
	mW = base.B2i32(mV == 0)
	goto hf
hg:
	if mW != 0 {
		goto O
	}
	if a1&3 != 0 {
		goto O
	}
	y7 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if y7&31 == 5 {
		mY = a1
		goto hm
	}
O:
	goto hh
hi:
	m.StepsLeft = b - 1
	y9 = Fn6063(m, a1, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	za = m.G1
	if za == 1 {
		goto ho
	}
	g9 = y9
	goto hj
hk:
	*(*int32)(unsafe.Add(a, uint32(dX))) = g9
	goto hl
hn:
	m0 = mY
	goto N
cc:
	m2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	zo = *(*int32)(unsafe.Add(a, uint32(m2)))
	m3 = 127
	m4 = int32(uint32(zo)>>22) & m3
	dY = base.B2i32(m4 != m3)
	dZ = m4
	ax = m2
	goto cd
ce:
	m5 = zp
	goto cf
cg:
	zq = m.G1
	if base.B2i32(zq == 0)|base.B2i32(u == 18) != 0 {
		goto hp
	}
	m6 = dZ
hq:
	bh = m6
	goto ch
hp:
	m.StepsLeft = b - 1
	zr = Fn3537(m, ax)
	a = m.M
	b = m.StepsLeft
	zs = m.G1
	if zs == 1 {
		d = E
		e = dY
		f = D
		g = dZ
		h = ax
		i = c
		j = al
		k = y
		l = v
		n = B
		o = H
		p = L
		q = x
		r = z
		s = w
		t = 18
		goto a
	}
	m6 = zr
	goto hq
ci:
	m7 = 0
	if bh < m7 {
		ha = m7
		goto P
	}
	m8 = bh & 16777215
	zu = *(*int32)(unsafe.Add(a, _consts[26]))
	if zu <= m8 {
		ha = 0
		goto P
	}
	zv = *(*int32)(unsafe.Add(a, uint32(m8<<4)+uint32(_consts[39])))
	ha = zv
P:
	zw = *(*int32)(unsafe.Add(a, uint32(ha+12)))
	d0 = base.B2i32(2 <= zw)
	goto cj
ck:
	if d0 != 0 {
		iM = E
		iN = d0
		iO = D
		iP = bh
		fw = ax
		iQ = c
		iR = u
		iS = al
		iT = y
		iU = v
		iV = B
		iW = H
		iX = L
		iY = x
		iZ = z
		i0 = w
		goto dT
	}
	zy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d1 = zy
	goto cl
cm:
	m.StepsLeft = b - 1
	zA = Fn7582(m, d1)
	a = m.M
	b = m.StepsLeft
	zB = m.G1
	if zB == 1 {
		d = E
		e = d1
		f = D
		g = bh
		h = ax
		i = c
		j = al
		k = y
		l = v
		n = B
		o = H
		p = L
		q = x
		r = z
		s = w
		t = 19
		goto a
	}
	m9 = zA
	goto cn
co:
	na = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(D))) = na
	nb = base.B2i32(E == 0)
	hb = D + 32
	zD = int32(*(*uint16)(unsafe.Add(a, uint32(hb))))
	nc = nb | zD&-2
	*(*uint16)(unsafe.Add(a, uint32(hb))) = uint16(nc)
	d2 = hb
	d3 = nc
	d4 = nb
	N = na
	goto cp
cq:
	if E != 0 {
		an = E
		oU = d2
		I = D
		eO = d3
		hK = ax
		A = c
		X = u
		aM = d4
		Y = y
		aN = v
		Z = B
		aa = H
		ab = L
		ac = x
		ad = N
		ae = w
		goto cP
	}
	bY = N + 16
	goto cr
cs:
	m.StepsLeft = b - 1
	zG = Fn7582(m, N)
	a = m.M
	b = m.StepsLeft
	zH = m.G1
	if zH == 1 {
		d = E
		e = d2
		f = D
		g = d3
		h = ax
		i = c
		j = d4
		k = y
		l = v
		n = B
		o = H
		p = L
		q = bY
		r = N
		s = w
		t = 20
		goto a
	}
	bi = zG
	goto ct
cu:
	zJ = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	if zJ&32 != 0 {
		goto hr
	}
	hc = bY
hs:
	nd = *(*int32)(unsafe.Add(a, uint32(N+12)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	ne = hc + nd
	hd = base.B2i32(uint32(bi) < uint32(ne))
	J = ne
	af = hc
	ag = nd
	goto cv
hr:
	zK = *(*int32)(unsafe.Add(a, uint32(bY)))
	hc = zK
	goto hs
cw:
	if hd == 0 {
		goto ht
	}
	d5 = af + ag
	he = 0
	bj = he
	aJ = bi
	aK = he
	d6 = he
	bZ = bi
hu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if base.B2i32(hf != 32)&base.B2i32(hf != 9) == 0 {
		goto hv
	}
	if aK != 0 {
		a2 = bj
		d9 = aK
		ea = hf
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aJ
	d7 = bj
	d8 = aJ
m:
	zM = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	a2 = d7
	d9 = d8
	ea = zM
hw:
	zN = 16979174
	b0 = base.I32_extend8_s(ea)
	zO = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if zO == b0&255 {
		goto hx
	}
	zP = 16979175
	zQ = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if zQ == b0&255 {
		ec = zP
		ed = 21
		goto n
	}
	nh = 20
	ni = 16979176
	zR = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if zR == b0&255 {
		nn = ni
		hi = nh
		goto hy
	}
	eb = ni
	hg = nh
hz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zS = *(*int32)(unsafe.Add(a, uint32(eb)))
	nj = zS ^ b0&255*16843009
	nk = -2139062144
	if (16843008-nj|nj)&nk != nk {
		ec = eb
		ed = hg
		goto n
	}
	nl = 4
	nm = eb + nl
	hh = hg - nl
	if 3 < uint32(hh) {
		eb = nm
		hg = hh
		goto hz
	}
	nn = nm
	hi = hh
hy:
	if hi == 0 {
		goto hA
	}
	ec = nn
	ed = hi
n:
	ee = ec
	no = ed
hB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zT = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	if b0&255 == zT {
		goto hC
	}
	np = 1
	nq = no - np
	if nq != 0 {
		ee = ee + np
		no = nq
		goto hB
	}
hA:
	bk = 0
hD:
	if a2 != 0 {
		ns = ea
		goto hE
	}
	nr = 1
	ef = ea&255 - 47
	switch ef {
	case 0:
		nt = ef
		aL = nr
		goto hF
	default:
		ns = ef
	case 14:
		ep = a2
		bl = aJ
		ay = ef
		bm = nr
		eq = bk
		az = d6
		aA = bZ
		goto g
	}
hE:
	nt = ns
	aL = d6
hF:
	if bk != 0 {
		ep = a2
		bl = aJ
		ay = nt
		bm = aL
		eq = bk
		az = d6
		aA = bZ
		goto g
	}
	nu = 1
	b1 = bZ + nu
	nv = base.B2i32(d5 != b1)
	if d5 != b1 {
		bj = a2
		aJ = aJ + nu
		aK = d9
		d6 = aL
		bZ = b1
		goto hu
	}
	nw = base.B2i32(aL != 0)
	if d9 != 0 {
		hj = a2
		hk = nw
		nF = d9
		nG = nv
		nH = aL
		nI = d5
		nJ = bk
		nK = aL
		nL = b1
		goto hG
	}
	nx = a2
	ny = nw
	nz = nv
	nA = aL
	nB = d5
	nC = bk
	nD = aL
	nE = b1
hH:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	hj = nx
	hk = ny
	nF = J
	nG = nz
	nH = nA
	nI = nB
	nJ = nC
	nK = nD
	nL = nE
hG:
	if hj == 0 {
		goto hI
	}
	nN = hj
hJ:
	eg = (hk | base.B2i32(uint32(nN-10) < 4294967287)) & 1
	eh = hk
	ei = nG
	ej = nH
	ek = nJ
	el = nK
	em = nL
	goto cx
ht:
	nf = 0
	nx = nf
	ny = nf
	nz = ax
	nA = y
	nB = bi
	nC = B
	nD = H
	nE = L
	goto hH
hv:
	if bj != 0 {
		d7 = bj
		d8 = aK
		goto m
	}
	if aK == 0 {
		d7 = bj
		d8 = aK
		goto m
	}
	ng = bZ - aK
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ng
	d7 = ng
	d8 = aK
	goto m
hx:
	ec = zN
	ed = 22
	goto n
hC:
	bk = ee
	goto hD
hI:
	nM = nI - nF
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = nM
	nN = nM
	goto hJ
cy:
	if eg != 0 {
		nP = eg
		goto cE
	}
	en = c + 16
	goto cz
cA:
	m.StepsLeft = b - 1
	zW = Fn9806(m, en, 18068400, 29, 9, 3612)
	a = m.M
	b = m.StepsLeft
	zX = m.G1
	if zX == 1 {
		d = E
		e = en
		f = D
		g = eh
		h = ei
		i = c
		j = J
		k = ej
		l = v
		n = ek
		o = el
		p = em
		q = af
		r = N
		s = ag
		t = 21
		goto a
	}
	eo = zW
	goto cB
cC:
	nO = zY
	goto cD
cF:
	hl = D + 32
	z0 = int32(*(*uint16)(unsafe.Add(a, uint32(hl))))
	nQ = z0 & 65534
	*(*uint16)(unsafe.Add(a, uint32(hl))) = uint16(nQ)
	nR = nQ
	nS = hl
	goto cG
cH:
	nT = D + 32
	z2 = int32(*(*uint8)(unsafe.Add(a, uint32(nT))))
	b2 = z2 & 1
	as = nT
	goto cI
cJ:
	nU = z3
	goto cK
cL:
	z4 = m.G1
	if base.B2i32(z4 == 0)|base.B2i32(u == 22) != 0 {
		goto hK
	}
	Q = bm
hL:
	AQ = m.G1
	if AQ == 0 {
		goto hM
	}
	ew = b2
	b9 = bl
hN:
	AT = m.G1
	if base.B2i32(AT == 0)|base.B2i32(u == 23) != 0 {
		goto hO
	}
	ht = ew
hP:
	AW = m.G1
	if base.B2i32(AW == 0)|base.B2i32(u == 24) != 0 {
		goto hQ
	}
	oc = ht
hR:
	AZ = m.G1
	if AZ == 0 {
		goto hS
	}
	ex = oc
	hu = b9
hT:
	A2 = m.G1
	if ex != 0 {
		goto hU
	}
	oe = 1
hV:
	if oe != 0 {
		goto hW
	}
	oz = ex
	hB = hu
	eG = ay
	eH = az
	eI = aA
hX:
	Bh = m.G1
	if Bh == 0 {
		goto hY
	}
	eJ = oz
hZ:
	Bj = m.G1
	if base.B2i32(Bj == 0)|base.B2i32(u == 27) != 0 {
		goto h0
	}
	bs = hB
h1:
	BP = m.G1
	if BP == 0 {
		goto h2
	}
	hG = eJ
h3:
	BQ = m.G1
	if base.B2i32(BQ == 0)|base.B2i32(u == 28) != 0 {
		goto h4
	}
h5:
	oN = hG
	oO = bs
	oP = eG
	oQ = Q
	oR = eH
	oS = eI
	goto cM
hK:
	bn = 0
	z5 = m.G1
	if z5 == 2 {
		goto h6
	}
	er = bn
	nV = bn
	nW = bn
	nX = bn
	nY = bn
h7:
	Af = m.G1
	if Af == 2 {
		goto h8
	}
	es = bn
h9:
	Am = m.G1
	if Am == 0 {
		goto ia
	}
	b4 = nV
	b5 = nW
	b6 = nX
	et = nY
ib:
	Aq = m.G1
	if Aq == 0 {
		goto ic
	}
	eu = er
id:
	Ar = m.G1
	n3 = 0
	if base.B2i32(Ar == n3)|base.B2i32(es == n3) != 0 {
		goto ie
	}
	b7 = b4
ig:
	Au = m.G1
	if Au == 0 {
		goto ih
	}
	bo = eu
	n5 = b7
ii:
	Av = m.G1
	if Av == 0 {
		goto ij
	}
	ev = n5
ik:
	Aw = m.G1
	if base.B2i32(Aw == 0)|base.B2i32(es == 1) != 0 {
		goto il
	}
	bp = ev
im:
	Az = m.G1
	if Az == 0 {
		goto in
	}
	hn = b5
io:
	AA = m.G1
	if base.B2i32(AA == 0)|base.B2i32(es == 2) != 0 {
		goto ip
	}
	ho = bo
iq:
	AD = m.G1
	if AD == 0 {
		goto ir
	}
is:
	n9 = bp
it:
	AF = m.G1
	if AF == 0 {
		goto iu
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	AP = m.G1
	if AP == 1 {
		d = E
		e = b2
		f = D
		g = bl
		h = ay
		i = c
		j = J
		k = bm
		l = v
		n = as
		o = az
		p = aA
		q = af
		r = N
		s = ag
		t = 22
		goto a
	}
	Q = oa
	goto hL
h6:
	z6 = m.G2
	z7 = m.G2
	z8 = *(*int32)(unsafe.Add(a, uint32(z7)))
	*(*int32)(unsafe.Add(a, uint32(z6))) = z8 - 20
	z9 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(z9)))
	Aa = *(*int32)(unsafe.Add(a, uint32(b3)))
	Ab = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	Ac = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	Ad = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	Ae = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	er = Aa
	nV = Ae
	nW = Ab
	nX = Ac
	nY = Ad
	goto h7
o:
	AG = m.G2
	AH = *(*int32)(unsafe.Add(a, uint32(AG)))
	*(*int32)(unsafe.Add(a, uint32(AH))) = hs
	AI = m.G2
	AJ = m.G2
	AK = *(*int32)(unsafe.Add(a, uint32(AJ)))
	*(*int32)(unsafe.Add(a, uint32(AI))) = AK + 4
	AL = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(AL)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = hp
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = hq
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = hr
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = b6
	*(*int32)(unsafe.Add(a, uint32(b8)+16)) = et
	AM = m.G2
	AN = m.G2
	AO = *(*int32)(unsafe.Add(a, uint32(AN)))
	*(*int32)(unsafe.Add(a, uint32(AM))) = AO + 20
	oa = 0
	goto Q
h8:
	Ag = m.G2
	Ah = m.G2
	Ai = *(*int32)(unsafe.Add(a, uint32(Ah)))
	*(*int32)(unsafe.Add(a, uint32(Ag))) = Ai - 4
	Aj = m.G2
	Ak = *(*int32)(unsafe.Add(a, uint32(Aj)))
	Al = *(*int32)(unsafe.Add(a, uint32(Ak)))
	es = Al
	goto h9
ia:
	An = m.G0
	nZ = An - 16
	m.G0 = nZ
	n0 = er + 17
	n1 = 24
	if uint32(n1) < uint32(n0) {
		goto iv
	}
	hm = n1
iw:
	m.StepsLeft = b - 1
	Ao = Fn4548(m, hm)
	a = m.M
	b = m.StepsLeft
	Ap = *(*int32)(unsafe.Add(a, _consts[2]))
	b4 = base.B2i32(Ao == 0)
	b5 = hm
	b6 = nZ
	et = Ap
	goto ib
iv:
	hm = n0
	goto iw
ic:
	if b4 != 0 {
		bo = er
		n5 = b4
		goto ii
	}
	n2 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = n2
	eu = n2
	goto id
ie:
	m.StepsLeft = b - 1
	As = Fn4431(m, eu, et, 5, b5)
	a = m.M
	b = m.StepsLeft
	At = m.G1
	if At == 1 {
		hp = eu
		hq = b4
		hr = b5
		hs = 0
		goto o
	}
	b7 = As
	goto ig
ih:
	n4 = 0
	*(*uint8)(unsafe.Add(a, uint32(b7+16))) = uint8(n4)
	*(*int32)(unsafe.Add(a, uint32(b7+12))) = n4
	n9 = b7
	goto it
ij:
	n6 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = n6
	ev = n6
	goto ik
il:
	m.StepsLeft = b - 1
	Ax = Fn4431(m, ev, et, 8197, 24)
	a = m.M
	b = m.StepsLeft
	n7 = 1
	Ay = m.G1
	if Ay == n7 {
		hp = bo
		hq = ev
		hr = b5
		hs = n7
		goto o
	}
	bp = Ax
	goto im
in:
	*(*int32)(unsafe.Add(a, uint32(bp+20))) = bo
	*(*int64)(unsafe.Add(a, uint32(bp+12))) = 0
	hn = bp + 16
	goto io
ip:
	n8 = 1
	m.StepsLeft = b - 1
	AB = Fn4586(m, bo, n8)
	a = m.M
	b = m.StepsLeft
	AC = m.G1
	if AC == n8 {
		hp = bo
		hq = bp
		hr = hn
		hs = 2
		goto o
	}
	ho = AB
	goto iq
ir:
	*(*int32)(unsafe.Add(a, uint32(hn))) = ho
	AE = 0
	*(*uint8)(unsafe.Add(a, uint32(ho))) = uint8(AE)
	goto is
iu:
	m.G0 = b6 + 16
	oa = n9
	goto Q
hM:
	*(*int32)(unsafe.Add(a, uint32(Q+4))) = 0
	AR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	AS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ew = AS
	b9 = AR
	goto hN
hO:
	m.StepsLeft = b - 1
	AU = Fn7534(m, Q, ew, b9)
	a = m.M
	b = m.StepsLeft
	AV = m.G1
	if AV == 1 {
		d = E
		e = ew
		f = D
		g = b9
		h = ay
		i = c
		j = J
		k = Q
		l = v
		n = as
		o = az
		p = aA
		q = af
		r = N
		s = ag
		t = 23
		goto a
	}
	ht = AU
	goto hP
hQ:
	ob = 1
	m.StepsLeft = b - 1
	AX = Fn7534(m, Q, 17012021, ob)
	a = m.M
	b = m.StepsLeft
	AY = m.G1
	if AY == ob {
		d = E
		e = ht
		f = D
		g = b9
		h = ay
		i = c
		j = J
		k = Q
		l = v
		n = as
		o = az
		p = aA
		q = af
		r = N
		s = ag
		t = 24
		goto a
	}
	oc = AX
	goto hR
hS:
	A0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	od = A0 + A1
	ex = base.B2i32(uint32(J) <= uint32(od))
	hu = od
	goto hT
hU:
	oe = A2
	goto hV
hW:
	of = ex
	hv = hu
	og = ay
	oh = az
	oi = aA
ix:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A3 = m.G1
	if A3 != 0 {
		goto iy
	}
	oj = hv
iz:
	ok = of
	am = hv
	ca = oj
	ol = oh
	cb = oi
iA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A4 = m.G1
	if A4 == 0 {
		goto iB
	}
	cc = ok
	cd = ol
iC:
	A5 = m.G1
	if A5 == 0 {
		goto iD
	}
	bq = cc
	br = ca
	ch = cd
	ci = cb
iE:
	A8 = m.G1
	if base.B2i32(A8 == 0)|base.B2i32(u == 25) != 0 {
		goto iF
	}
	hw = am
iG:
	Bb = m.G1
	if base.B2i32(Bb == 0)|base.B2i32(u == 26) != 0 {
		goto iH
	}
	op = hw
iI:
	Be = m.G1
	if Be == 0 {
		goto iJ
	}
	hx = bq
	eB = op
	eC = br
	eD = ch
	eE = ci
R:
	Bf = m.G1
	if Bf == 0 {
		goto iK
	}
	ot = hx
	ou = eB
	ov = eC
iL:
	ow = ot
	cj = ou
	hy = ov
	hz = eD
	hA = eE
iM:
	Bg = m.G1
	if Bg == 0 {
		goto iN
	}
	oy = ow
iO:
	oz = oy
	hB = cj
	eG = hy
	eH = hz
	eI = hA
	goto hX
iy:
	oj = og
	goto iz
iB:
	om = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	cc = om
	cd = base.B2i32(om == 9)
	goto iC
iD:
	if cd != 0 {
		hx = cc
		eB = am
		eC = ca
		eD = cd
		eE = cb
		goto R
	}
	A6 = base.B2i32(cc == 32)
	if cc == 32 {
		hx = A6
		eB = am
		eC = ca
		eD = cd
		eE = cb
		goto R
	}
	A7 = base.B2i32(uint32(J) <= uint32(am))
	if uint32(J) <= uint32(am) {
		cg = am
		ez = A7
		eA = cb
		goto p
	}
	ey = af + ag
	ce = am
iP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	if cf == 9 {
		cg = ce
		ez = ey
		eA = cf
		goto p
	}
	if cf == 32 {
		cg = ce
		ez = ey
		eA = cf
		goto p
	}
	on = ce + 1
	if uint32(on) < uint32(J) {
		ce = on
		goto iP
	}
	cg = ey
	ez = ey
	eA = cf
p:
	bq = cg
	br = cg - ca
	ch = ez
	ci = eA
	goto iE
iF:
	m.StepsLeft = b - 1
	A9 = Fn7534(m, Q, am, br)
	a = m.M
	b = m.StepsLeft
	Ba = m.G1
	if Ba == 1 {
		d = E
		e = bq
		f = D
		g = am
		h = br
		i = c
		j = J
		k = Q
		l = v
		n = as
		o = ch
		p = ci
		q = af
		r = N
		s = ag
		t = 25
		goto a
	}
	hw = A9
	goto iG
iH:
	oo = 1
	m.StepsLeft = b - 1
	Bc = Fn7534(m, Q, 17012021, oo)
	a = m.M
	b = m.StepsLeft
	Bd = m.G1
	if Bd == oo {
		d = E
		e = bq
		f = D
		g = hw
		h = br
		i = c
		j = J
		k = Q
		l = v
		n = as
		o = ch
		p = ci
		q = af
		r = N
		s = ag
		t = 26
		goto a
	}
	op = Bc
	goto iI
iJ:
	ow = bq
	cj = bq
	hy = br
	hz = ch
	hA = ci
	goto iM
iK:
	oq = 1
	or = eC + oq
	eF = eB + oq
	os = base.B2i32(uint32(eF) < uint32(J))
	if uint32(eF) < uint32(J) {
		ok = os
		am = eF
		ca = or
		ol = eD
		cb = eE
		goto iA
	}
	ot = os
	ou = eF
	ov = or
	goto iL
iN:
	ox = base.B2i32(uint32(cj) < uint32(J))
	if uint32(cj) < uint32(J) {
		of = ox
		hv = cj
		og = hy
		oh = hz
		oi = hA
		goto ix
	}
	oy = ox
	goto iO
hY:
	*(*int32)(unsafe.Add(a, uint32(D+12))) = Q
	Bi = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eJ = Bi
	goto hZ
h0:
	oA = 0
	Bk = m.G1
	if Bk == 2 {
		goto iQ
	}
	eK = Q
	hD = oA
	eL = eJ
iR:
	Bs = m.G1
	if Bs == 2 {
		goto iS
	}
	hE = oA
iT:
	Bz = m.G1
	oB = 0
	if base.B2i32(Bz == oB)|base.B2i32(hE == oB) != 0 {
		goto iU
	}
	eM = eL
iV:
	BC = m.G1
	if base.B2i32(BC == 0)|base.B2i32(hE == 1) != 0 {
		goto iW
	}
iX:
	BE = m.G1
	if BE == 0 {
		goto iY
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	BO = m.G1
	if BO == 1 {
		d = E
		e = eJ
		f = D
		g = hB
		h = eG
		i = c
		j = J
		k = Q
		l = v
		n = as
		o = eH
		p = eI
		q = af
		r = N
		s = ag
		t = 27
		goto a
	}
	bs = oF
	goto h1
iQ:
	Bl = m.G2
	Bm = m.G2
	Bn = *(*int32)(unsafe.Add(a, uint32(Bm)))
	*(*int32)(unsafe.Add(a, uint32(Bl))) = Bn - 12
	Bo = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(Bo)))
	Bp = *(*int32)(unsafe.Add(a, uint32(hC)))
	Bq = *(*int32)(unsafe.Add(a, uint32(hC)+4))
	Br = *(*int32)(unsafe.Add(a, uint32(hC)+8))
	eK = Bp
	hD = Bq
	eL = Br
	goto iR
T:
	BF = m.G2
	BG = *(*int32)(unsafe.Add(a, uint32(BF)))
	*(*int32)(unsafe.Add(a, uint32(BG))) = oE
	BH = m.G2
	BI = m.G2
	BJ = *(*int32)(unsafe.Add(a, uint32(BI)))
	*(*int32)(unsafe.Add(a, uint32(BH))) = BJ + 4
	BK = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(BK)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = eK
	*(*int32)(unsafe.Add(a, uint32(hF)+4)) = hD
	*(*int32)(unsafe.Add(a, uint32(hF)+8)) = oD
	BL = m.G2
	BM = m.G2
	BN = *(*int32)(unsafe.Add(a, uint32(BM)))
	*(*int32)(unsafe.Add(a, uint32(BL))) = BN + 12
	oF = 0
	goto S
iS:
	Bt = m.G2
	Bu = m.G2
	Bv = *(*int32)(unsafe.Add(a, uint32(Bu)))
	*(*int32)(unsafe.Add(a, uint32(Bt))) = Bv - 4
	Bw = m.G2
	Bx = *(*int32)(unsafe.Add(a, uint32(Bw)))
	By = *(*int32)(unsafe.Add(a, uint32(Bx)))
	hE = By
	goto iT
iU:
	m.StepsLeft = b - 1
	BA = Fn7591(m, eK, hD, eL)
	a = m.M
	b = m.StepsLeft
	BB = m.G1
	if BB == 1 {
		oD = eL
		oE = 0
		goto T
	}
	eM = BA
	goto iV
iW:
	m.StepsLeft = b - 1
	Fn7577(m, eM, eK)
	a = m.M
	b = m.StepsLeft
	oC = 1
	BD = m.G1
	if BD == oC {
		oD = eM
		oE = oC
		goto T
	}
	goto iX
iY:
	oF = eM
	goto S
h2:
	oG = bs + 4
	*(*int32)(unsafe.Add(a, uint32(oG))) = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = bs
	hG = oG
	goto h3
h4:
	BR = m.G1
	if BR == 2 {
		goto iZ
	}
	hH = bs
	eN = N
i0:
	BY = m.G1
	if BY == 2 {
		goto i1
	}
	hI = 0
i2:
	B5 = m.G1
	oI = 0
	if base.B2i32(B5 == oI)|base.B2i32(hI == oI) != 0 {
		goto i3
	}
	hJ = eN
i4:
	B8 = m.G1
	if base.B2i32(B8 == 0)|base.B2i32(hI == 1) != 0 {
		goto i5
	}
U:
	Ck = m.G1
	if Ck == 1 {
		d = E
		e = hG
		f = D
		g = bs
		h = eG
		i = c
		j = J
		k = Q
		l = v
		n = as
		o = eH
		p = eI
		q = af
		r = N
		s = ag
		t = 28
		goto a
	}
	goto h5
iZ:
	BS = m.G2
	BT = m.G2
	BU = *(*int32)(unsafe.Add(a, uint32(BT)))
	*(*int32)(unsafe.Add(a, uint32(BS))) = BU - 8
	BV = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(BV)))
	BW = *(*int32)(unsafe.Add(a, uint32(oH)))
	BX = *(*int32)(unsafe.Add(a, uint32(oH)+4))
	hH = BW
	eN = BX
	goto i0
V:
	Cb = m.G2
	Cc = *(*int32)(unsafe.Add(a, uint32(Cb)))
	*(*int32)(unsafe.Add(a, uint32(Cc))) = oL
	Cd = m.G2
	Ce = m.G2
	Cf = *(*int32)(unsafe.Add(a, uint32(Ce)))
	*(*int32)(unsafe.Add(a, uint32(Cd))) = Cf + 4
	Cg = m.G2
	oM = *(*int32)(unsafe.Add(a, uint32(Cg)))
	*(*int32)(unsafe.Add(a, uint32(oM))) = hH
	*(*int32)(unsafe.Add(a, uint32(oM)+4)) = oK
	Ch = m.G2
	Ci = m.G2
	Cj = *(*int32)(unsafe.Add(a, uint32(Ci)))
	*(*int32)(unsafe.Add(a, uint32(Ch))) = Cj + 8
	goto U
i1:
	BZ = m.G2
	B0 = m.G2
	B1 = *(*int32)(unsafe.Add(a, uint32(B0)))
	*(*int32)(unsafe.Add(a, uint32(BZ))) = B1 - 4
	B2 = m.G2
	B3 = *(*int32)(unsafe.Add(a, uint32(B2)))
	B4 = *(*int32)(unsafe.Add(a, uint32(B3)))
	hI = B4
	goto i2
i3:
	m.StepsLeft = b - 1
	B6 = Fn3537(m, eN)
	a = m.M
	b = m.StepsLeft
	B7 = m.G1
	if B7 == 1 {
		oK = eN
		oL = 0
		goto V
	}
	hJ = B6
	goto i4
i5:
	m.StepsLeft = b - 1
	B9 = Fn3566(m, hH, hJ)
	a = m.M
	b = m.StepsLeft
	oJ = 1
	Ca = m.G1
	if Ca == oJ {
		oK = hJ
		oL = oJ
		goto V
	}
	goto U
cN:
	Cm = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	oT = Cm
	goto cO
cQ:
	eP = oU
	goto cR
cS:
	if eP != 0 {
		pw = eP
		bt = eO
		bu = hK
		goto c0
	}
	oV = 0
	hL = *(*int32)(unsafe.Add(a, uint32(I+88)))
	if hL&-3 == oV {
		hM = oV
		goto W
	}
	oW = hL + 16
	Cp = int32(*(*uint8)(unsafe.Add(a, uint32(hL)+1)))
	if Cp&32 == 0 {
		hM = oW
		goto W
	}
	Cq = *(*int32)(unsafe.Add(a, uint32(oW)))
	hM = Cq
W:
	oX = *(*int32)(unsafe.Add(a, uint32(I)))
	oY = oX + 16
	Cr = int32(*(*uint8)(unsafe.Add(a, uint32(oX)+1)))
	if Cr&32 != 0 {
		goto i6
	}
	oZ = oY
i7:
	ck = A + 16
	eQ = oZ
	cl = hM
	goto cT
i6:
	Cs = *(*int32)(unsafe.Add(a, uint32(oY)))
	oZ = Cs
	goto i7
cU:
	Cu = m.G1
	if Cu == 2 {
		goto i8
	}
	cn = cl
	o0 = S
	hN = eQ
	hO = ck
	hP = 4096
i9:
	CE = m.G1
	if CE == 2 {
		goto ja
	}
	hQ = S
jb:
	o1 = 0
	CL = m.G1
	if CL != 0 {
		goto jc
	}
	eR = base.B2i32(cn == o1)
jd:
	CM = m.G1
	if eR|CM == 0 {
		cr = cn
		eT = o1
		goto X
	}
	CN = m.G1
	o2 = 0
	if base.B2i32(CN == o2)|base.B2i32(hQ == o2) != 0 {
		goto je
	}
	cq = cn
jf:
	Dj = m.G1
	if Dj != 0 {
		goto jg
	}
	if cq == 0 {
		goto jh
	}
	m.StepsLeft = b - 1
	Dk = Fn9825(m, cq)
	a = m.M
	b = m.StepsLeft
	hW = Dk + 1
	m.StepsLeft = b - 1
	eS = Fn9833(m, hW)
	a = m.M
	b = m.StepsLeft
	if eS == 0 {
		goto Y
	}
	if hW == 0 {
		goto Y
	}
	base.MemoryCopy(m, eS, cq, hW)
Y:
	pa = eS
	pb = eS
ji:
	cr = pa
	eT = pb
X:
	if cr != 0 {
		goto jj
	}
	pc = 16955897
jk:
	Dl = m.G1
	if Dl != 0 {
		goto jl
	}
	eU = pc
jm:
	Dm = m.G1
	if base.B2i32(Dm == 0)|base.B2i32(hQ == 1) != 0 {
		goto jn
	}
	pd = eU
jo:
	Dp = m.G1
	if Dp == 0 {
		goto jp
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Dz = m.G1
	if Dz == 1 {
		d = an
		e = ck
		f = I
		g = eQ
		h = cl
		i = A
		j = aM
		k = Y
		l = aN
		n = Z
		o = aa
		p = ab
		q = ac
		r = ad
		s = ae
		t = 29
		goto a
	}
	ct = ph
	goto cV
i8:
	Cv = m.G2
	Cw = m.G2
	Cx = *(*int32)(unsafe.Add(a, uint32(Cw)))
	*(*int32)(unsafe.Add(a, uint32(Cv))) = Cx - 20
	Cy = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(Cy)))
	Cz = *(*int32)(unsafe.Add(a, uint32(cm)))
	CA = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	CB = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	CC = *(*int32)(unsafe.Add(a, uint32(cm)+16))
	CD = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	cn = CD
	o0 = CC
	hN = Cz
	hO = CA
	hP = CB
	goto i9
aa:
	Dq = m.G2
	Dr = *(*int32)(unsafe.Add(a, uint32(Dq)))
	*(*int32)(unsafe.Add(a, uint32(Dr))) = pg
	Ds = m.G2
	Dt = m.G2
	Du = *(*int32)(unsafe.Add(a, uint32(Dt)))
	*(*int32)(unsafe.Add(a, uint32(Ds))) = Du + 4
	Dv = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(Dv)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = hN
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = pe
	*(*int32)(unsafe.Add(a, uint32(cs)+8)) = hO
	*(*int32)(unsafe.Add(a, uint32(cs)+12)) = hP
	*(*int32)(unsafe.Add(a, uint32(cs)+16)) = pf
	Dw = m.G2
	Dx = m.G2
	Dy = *(*int32)(unsafe.Add(a, uint32(Dx)))
	*(*int32)(unsafe.Add(a, uint32(Dw))) = Dy + 20
	ph = 0
	goto Z
ja:
	CF = m.G2
	CG = m.G2
	CH = *(*int32)(unsafe.Add(a, uint32(CG)))
	*(*int32)(unsafe.Add(a, uint32(CF))) = CH - 4
	CI = m.G2
	CJ = *(*int32)(unsafe.Add(a, uint32(CI)))
	CK = *(*int32)(unsafe.Add(a, uint32(CJ)))
	hQ = CK
	goto jb
jc:
	eR = o0
	goto jd
je:
	co = 0
	CO = m.G1
	if CO == 2 {
		goto jq
	}
	a3 = 16925839
jr:
	CV = m.G1
	CW = m.G1
	if CW == 2 {
		goto js
	}
	o3 = co
jt:
	if base.B2i32(CV == 0)|base.B2i32(o3 == 0) != 0 {
		goto ju
	}
jv:
	C4 = m.G1
	if C4 == 0 {
		goto jw
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Di = m.G1
	if Di == 1 {
		pe = cn
		pf = eR
		pg = 0
		goto aa
	}
	cq = hV
	goto jf
jq:
	CP = m.G2
	CQ = m.G2
	CR = *(*int32)(unsafe.Add(a, uint32(CQ)))
	*(*int32)(unsafe.Add(a, uint32(CP))) = CR - 4
	CS = m.G2
	CT = *(*int32)(unsafe.Add(a, uint32(CS)))
	CU = *(*int32)(unsafe.Add(a, uint32(CT)))
	a3 = CU
	goto jr
jx:
	C8 = m.G2
	C9 = *(*int32)(unsafe.Add(a, uint32(C8)))
	*(*int32)(unsafe.Add(a, uint32(C9))) = 0
	Da = m.G2
	Db = m.G2
	Dc = *(*int32)(unsafe.Add(a, uint32(Db)))
	o8 = 4
	*(*int32)(unsafe.Add(a, uint32(Da))) = Dc + o8
	Dd = m.G2
	De = *(*int32)(unsafe.Add(a, uint32(Dd)))
	*(*int32)(unsafe.Add(a, uint32(De))) = a3
	Df = m.G2
	Dg = m.G2
	Dh = *(*int32)(unsafe.Add(a, uint32(Dg)))
	*(*int32)(unsafe.Add(a, uint32(Df))) = Dh + o8
	hV = 0
	goto q
js:
	CX = m.G2
	CY = m.G2
	CZ = *(*int32)(unsafe.Add(a, uint32(CY)))
	*(*int32)(unsafe.Add(a, uint32(CX))) = CZ - 4
	C0 = m.G2
	C1 = *(*int32)(unsafe.Add(a, uint32(C0)))
	C2 = *(*int32)(unsafe.Add(a, uint32(C1)))
	o3 = C2
	goto jt
ju:
	m.StepsLeft = b - 1
	Fn9698(m)
	a = m.M
	b = m.StepsLeft
	C3 = m.G1
	if C3 == 1 {
		goto jx
	}
	goto jv
jw:
	m.StepsLeft = b - 1
	o4 = Fn9819(m, a3, 61)
	a = m.M
	b = m.StepsLeft
	if a3 == o4 {
		goto jy
	}
	hR = o4 - a3
	C5 = int32(*(*uint8)(unsafe.Add(a, uint32(hR+a3))))
	if C5 != 0 {
		cp = co
		goto d
	}
	hS = *(*int32)(unsafe.Add(a, _consts[44]))
	if hS == 0 {
		cp = co
		goto d
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(hS)))
	if o5 == 0 {
		cp = co
		goto d
	}
	hT = o5
	hU = hS + 4
jz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	C6 = Fn9827(m, a3, hT, hR)
	a = m.M
	b = m.StepsLeft
	if C6 == 0 {
		goto jA
	}
jB:
	o7 = *(*int32)(unsafe.Add(a, uint32(hU)))
	if o7 != 0 {
		hT = o7
		hU = hU + 4
		goto jz
	}
	cp = co
d:
	hV = cp
	goto q
jy:
	hV = 0
	goto q
jC:
	cp = o6 + 1
	goto d
jA:
	o6 = hT + hR
	C7 = int32(*(*uint8)(unsafe.Add(a, uint32(o6))))
	if C7 == 61 {
		goto jC
	}
	goto jB
jg:
	pa = cq
	pb = eR
	goto ji
jh:
	o9 = 0
	cr = o9
	eT = o9
	goto X
jj:
	pc = cr
	goto jk
jl:
	eU = cr
	goto jm
jn:
	hX = 1
	m.StepsLeft = b - 1
	Dn = Fn6499(m, hN, eU, hO, hP, hX)
	a = m.M
	b = m.StepsLeft
	Do = m.G1
	if Do == hX {
		pe = eU
		pf = eT
		pg = hX
		goto aa
	}
	pd = Dn
	goto jo
jp:
	m.StepsLeft = b - 1
	Fn9834(m, eT)
	a = m.M
	b = m.StepsLeft
	ph = pd
	goto Z
cW:
	DB = m.G1
	if base.B2i32(DB == 0)|base.B2i32(X == 30) != 0 {
		goto jD
	}
	ps = ct
jE:
	h5 = ps
	goto cX
jD:
	eV = 0
	DC = m.G1
	if DC == 2 {
		goto jF
	}
	eX = ct
	hY = eV
	hZ = eV
	h0 = eV
jG:
	DL = m.G1
	if DL == 2 {
		goto jH
	}
	h1 = eV
jI:
	DS = m.G1
	if DS == 0 {
		goto jJ
	}
	eY = eX
jK:
	DU = m.G1
	pi = 0
	if base.B2i32(DU == pi)|base.B2i32(h1 == pi) != 0 {
		goto jL
	}
jM:
	DW = m.G1
	if DW == 0 {
		goto jN
	}
	cu = eY
jO:
	DX = m.G1
	if DX == 0 {
		goto jP
	}
	h2 = hY
	h3 = hZ
	h4 = h0
jQ:
	D1 = m.G1
	if base.B2i32(D1 == 0)|base.B2i32(h1 == 1) != 0 {
		goto jR
	}
	pl = cu
jS:
	D4 = m.G1
	if D4 == 0 {
		goto jT
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Ee = m.G1
	if Ee == 1 {
		d = an
		e = ck
		f = I
		g = ct
		h = cl
		i = A
		j = aM
		k = Y
		l = aN
		n = Z
		o = aa
		p = ab
		q = ac
		r = ad
		s = ae
		t = 30
		goto a
	}
	ps = pr
	goto jE
jF:
	DD = m.G2
	DE = m.G2
	DF = *(*int32)(unsafe.Add(a, uint32(DE)))
	*(*int32)(unsafe.Add(a, uint32(DD))) = DF - 16
	DG = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(DG)))
	DH = *(*int32)(unsafe.Add(a, uint32(eW)))
	DI = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	DJ = *(*int32)(unsafe.Add(a, uint32(eW)+8))
	DK = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	eX = DH
	hY = DK
	hZ = DI
	h0 = DJ
	goto jG
ac:
	D5 = m.G2
	D6 = *(*int32)(unsafe.Add(a, uint32(D5)))
	*(*int32)(unsafe.Add(a, uint32(D6))) = pq
	D7 = m.G2
	D8 = m.G2
	D9 = *(*int32)(unsafe.Add(a, uint32(D8)))
	*(*int32)(unsafe.Add(a, uint32(D7))) = D9 + 4
	Ea = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(Ea)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = pm
	*(*int32)(unsafe.Add(a, uint32(eZ)+4)) = po
	*(*int32)(unsafe.Add(a, uint32(eZ)+8)) = pp
	*(*int32)(unsafe.Add(a, uint32(eZ)+12)) = pn
	Eb = m.G2
	Ec = m.G2
	Ed = *(*int32)(unsafe.Add(a, uint32(Ec)))
	*(*int32)(unsafe.Add(a, uint32(Eb))) = Ed + 16
	pr = 0
	goto ab
jH:
	DM = m.G2
	DN = m.G2
	DO = *(*int32)(unsafe.Add(a, uint32(DN)))
	*(*int32)(unsafe.Add(a, uint32(DM))) = DO - 4
	DP = m.G2
	DQ = *(*int32)(unsafe.Add(a, uint32(DP)))
	DR = *(*int32)(unsafe.Add(a, uint32(DQ)))
	h1 = DR
	goto jI
jJ:
	if eX != 0 {
		cu = eX
		goto jO
	}
	DT = *(*int32)(unsafe.Add(a, _consts[25]))
	eY = DT
	goto jK
jL:
	pj = 0
	m.StepsLeft = b - 1
	Fn3962(m, eY, 16845058, pj)
	a = m.M
	b = m.StepsLeft
	DV = m.G1
	if DV == 1 {
		pm = eY
		pn = hY
		po = hZ
		pp = h0
		pq = pj
		goto ac
	}
	goto jM
jN:
	base.Wasm_trap_unreachable()
	for {
	}
jP:
	DY = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	DZ = Fn9825(m, cu)
	a = m.M
	b = m.StepsLeft
	D0 = *(*int32)(unsafe.Add(a, _consts[45]))
	h2 = DZ
	h3 = D0
	h4 = DY
	goto jQ
jR:
	m.StepsLeft = b - 1
	D2 = Fn7496(m, h4, cu, h2, h3)
	a = m.M
	b = m.StepsLeft
	pk = 1
	D3 = m.G1
	if D3 == pk {
		pm = cu
		pn = h2
		po = h3
		pp = h4
		pq = pk
		goto ac
	}
	pl = D2
	goto jS
jT:
	pr = pl
	goto ab
cY:
	*(*int32)(unsafe.Add(a, uint32(I+4))) = h5
	pt = I + 32
	Eg = int32(*(*uint16)(unsafe.Add(a, uint32(pt))))
	pu = pt
	pv = Eg
	goto cZ
c1:
	e0 = pw
	goto c2
c3:
	if e0 != 0 {
		ik = e0
		a4 = bt
		cC = bu
		aB = aM
		aC = aN
		goto v
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if h6 != 0 {
		ik = h6
		a4 = bt
		cC = bu
		aB = aM
		aC = aN
		goto v
	}
	h7 = h6
	goto c4
c5:
	bv = 0
	Ek = m.G1
	if Ek == 2 {
		goto jU
	}
	e1 = bv
	px = bv
	py = bv
	pz = bv
	pA = bv
jV:
	Eu = m.G1
	if Eu == 2 {
		goto jW
	}
	e2 = bv
jX:
	EB = m.G1
	if EB == 0 {
		goto jY
	}
	cw = px
	cx = py
	cy = pz
	e3 = pA
jZ:
	EF = m.G1
	if EF == 0 {
		goto j0
	}
	e4 = e1
j1:
	EG = m.G1
	pF = 0
	if base.B2i32(EG == pF)|base.B2i32(e2 == pF) != 0 {
		goto j2
	}
	cz = cw
j3:
	EJ = m.G1
	if EJ == 0 {
		goto j4
	}
	bw = e4
	pH = cz
j5:
	EK = m.G1
	if EK == 0 {
		goto j6
	}
	e5 = pH
j7:
	EL = m.G1
	if base.B2i32(EL == 0)|base.B2i32(e2 == 1) != 0 {
		goto j8
	}
	bx = e5
j9:
	EO = m.G1
	if EO == 0 {
		goto ka
	}
	h9 = cx
kb:
	EP = m.G1
	if base.B2i32(EP == 0)|base.B2i32(e2 == 2) != 0 {
		goto kc
	}
	ia = bw
kd:
	ES = m.G1
	if ES == 0 {
		goto ke
	}
kf:
	pL = bx
kg:
	EU = m.G1
	if EU == 0 {
		goto kh
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	E4 = m.G1
	if E4 == 1 {
		d = an
		e = h7
		f = I
		g = bt
		h = bu
		i = A
		j = aM
		k = Y
		l = aN
		n = Z
		o = aa
		p = ab
		q = ac
		r = ad
		s = ae
		t = 31
		goto a
	}
	aO = pM
	goto c6
jU:
	El = m.G2
	Em = m.G2
	En = *(*int32)(unsafe.Add(a, uint32(Em)))
	*(*int32)(unsafe.Add(a, uint32(El))) = En - 20
	Eo = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(Eo)))
	Ep = *(*int32)(unsafe.Add(a, uint32(cv)))
	Eq = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	Er = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	Es = *(*int32)(unsafe.Add(a, uint32(cv)+16))
	Et = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	e1 = Ep
	px = Et
	py = Eq
	pz = Er
	pA = Es
	goto jV
r:
	EV = m.G2
	EW = *(*int32)(unsafe.Add(a, uint32(EV)))
	*(*int32)(unsafe.Add(a, uint32(EW))) = ie
	EX = m.G2
	EY = m.G2
	EZ = *(*int32)(unsafe.Add(a, uint32(EY)))
	*(*int32)(unsafe.Add(a, uint32(EX))) = EZ + 4
	E0 = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(E0)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = ib
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = ic
	*(*int32)(unsafe.Add(a, uint32(cA)+8)) = id
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = cy
	*(*int32)(unsafe.Add(a, uint32(cA)+16)) = e3
	E1 = m.G2
	E2 = m.G2
	E3 = *(*int32)(unsafe.Add(a, uint32(E2)))
	*(*int32)(unsafe.Add(a, uint32(E1))) = E3 + 20
	pM = 0
	goto ad
jW:
	Ev = m.G2
	Ew = m.G2
	Ex = *(*int32)(unsafe.Add(a, uint32(Ew)))
	*(*int32)(unsafe.Add(a, uint32(Ev))) = Ex - 4
	Ey = m.G2
	Ez = *(*int32)(unsafe.Add(a, uint32(Ey)))
	EA = *(*int32)(unsafe.Add(a, uint32(Ez)))
	e2 = EA
	goto jX
jY:
	EC = m.G0
	pB = EC - 16
	m.G0 = pB
	pC = e1 + 17
	pD = 24
	if uint32(pD) < uint32(pC) {
		goto ki
	}
	h8 = pD
kj:
	m.StepsLeft = b - 1
	ED = Fn4548(m, h8)
	a = m.M
	b = m.StepsLeft
	EE = *(*int32)(unsafe.Add(a, _consts[2]))
	cw = base.B2i32(ED == 0)
	cx = h8
	cy = pB
	e3 = EE
	goto jZ
ki:
	h8 = pC
	goto kj
j0:
	if cw != 0 {
		bw = e1
		pH = cw
		goto j5
	}
	pE = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(cy)+8)) = pE
	e4 = pE
	goto j1
j2:
	m.StepsLeft = b - 1
	EH = Fn4431(m, e4, e3, 5, cx)
	a = m.M
	b = m.StepsLeft
	EI = m.G1
	if EI == 1 {
		ib = e4
		ic = cw
		id = cx
		ie = 0
		goto r
	}
	cz = EH
	goto j3
j4:
	pG = 0
	*(*uint8)(unsafe.Add(a, uint32(cz+16))) = uint8(pG)
	*(*int32)(unsafe.Add(a, uint32(cz+12))) = pG
	pL = cz
	goto kg
j6:
	pI = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(cy)+12)) = pI
	e5 = pI
	goto j7
j8:
	m.StepsLeft = b - 1
	EM = Fn4431(m, e5, e3, 8197, 24)
	a = m.M
	b = m.StepsLeft
	pJ = 1
	EN = m.G1
	if EN == pJ {
		ib = bw
		ic = e5
		id = cx
		ie = pJ
		goto r
	}
	bx = EM
	goto j9
ka:
	*(*int32)(unsafe.Add(a, uint32(bx+20))) = bw
	*(*int64)(unsafe.Add(a, uint32(bx+12))) = 0
	h9 = bx + 16
	goto kb
kc:
	pK = 1
	m.StepsLeft = b - 1
	EQ = Fn4586(m, bw, pK)
	a = m.M
	b = m.StepsLeft
	ER = m.G1
	if ER == pK {
		ib = bw
		ic = bx
		id = h9
		ie = 2
		goto r
	}
	ia = EQ
	goto kd
ke:
	*(*int32)(unsafe.Add(a, uint32(h9))) = ia
	ET = 0
	*(*uint8)(unsafe.Add(a, uint32(ia))) = uint8(ET)
	goto kf
kh:
	m.G0 = cy + 16
	pM = pL
	goto ad
c7:
	pN = 0
	*(*int32)(unsafe.Add(a, uint32(aO+4))) = pN
	e6 = base.B2i32(an <= pN)
	goto c8
c9:
	if e6 != 0 {
		pX = e6
		pY = bu
		pZ = aM
		p0 = aN
		goto dk
	}
	pO = an
	goto da
dc:
	ig = *(*int32)(unsafe.Add(a, uint32(by)))
	pR = ig + 16
	E8 = int32(*(*uint8)(unsafe.Add(a, uint32(ig)+1)))
	if E8&32 != 0 {
		goto kk
	}
	pS = pR
kl:
	Fa = *(*int32)(unsafe.Add(a, uint32(ig+12)))
	e7 = Fa
	bz = pS
	goto dd
kk:
	E9 = *(*int32)(unsafe.Add(a, uint32(pR)))
	pS = E9
	goto kl
de:
	m.StepsLeft = b - 1
	Fc = Fn7534(m, aO, bz, e7)
	a = m.M
	b = m.StepsLeft
	Fd = m.G1
	if Fd == 1 {
		d = an
		e = aO
		f = I
		g = e7
		h = bz
		i = A
		j = cB
		k = Y
		l = by
		n = Z
		o = aa
		p = ab
		q = ac
		r = ad
		s = ae
		t = 32
		goto a
	}
	ih = Fc
	goto df
dg:
	pT = 1
	m.StepsLeft = b - 1
	Ff = Fn7534(m, aO, 17012021, pT)
	a = m.M
	b = m.StepsLeft
	Fg = m.G1
	if Fg == pT {
		d = an
		e = aO
		f = I
		g = ih
		h = bz
		i = A
		j = cB
		k = Y
		l = by
		n = Z
		o = aa
		p = ab
		q = ac
		r = ad
		s = ae
		t = 33
		goto a
	}
	ii = Ff
	goto dh
di:
	pU = by + 4
	ij = cB - 1
	if ij != 0 {
		pP = ii
		pQ = bz
		cB = ij
		by = pU
		goto db
	}
	pV = ij
	pW = pU
	goto dj
dl:
	*(*int32)(unsafe.Add(a, uint32(I+12))) = aO
	p1 = I + 32
	Fj = int32(*(*uint16)(unsafe.Add(a, uint32(p1))))
	p2 = p1
	p3 = Fj
	goto dm
dn:
	bA = ik
	goto do
dp:
	if bA != 0 {
		q9 = an
		ra = bA
		rb = a4
		rc = cC
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	e8 = an<<2 + 8
	goto dq
dr:
	cD = 0
	Fn = m.G1
	if Fn == 2 {
		goto km
	}
	e9 = e8
	p4 = cD
	p5 = cD
	p6 = cD
	p7 = cD
kn:
	Fx = m.G1
	if Fx == 2 {
		goto ko
	}
	fa = cD
kp:
	FE = m.G1
	if FE == 0 {
		goto kq
	}
	cF = p4
	cG = p5
	cH = p6
	fb = p7
kr:
	FI = m.G1
	if FI == 0 {
		goto ks
	}
	fc = e9
kt:
	FJ = m.G1
	qc = 0
	if base.B2i32(FJ == qc)|base.B2i32(fa == qc) != 0 {
		goto ku
	}
	cI = cF
kv:
	FM = m.G1
	if FM == 0 {
		goto kw
	}
	bB = fc
	qe = cI
kx:
	FN = m.G1
	if FN == 0 {
		goto ky
	}
	fd = qe
kz:
	FO = m.G1
	if base.B2i32(FO == 0)|base.B2i32(fa == 1) != 0 {
		goto kA
	}
	bC = fd
kB:
	FR = m.G1
	if FR == 0 {
		goto kC
	}
	im = cG
kD:
	FS = m.G1
	if base.B2i32(FS == 0)|base.B2i32(fa == 2) != 0 {
		goto kE
	}
	in = bB
kF:
	FV = m.G1
	if FV == 0 {
		goto kG
	}
kH:
	qi = bC
kI:
	FX = m.G1
	if FX == 0 {
		goto kJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	F7 = m.G1
	if F7 == 1 {
		d = e8
		e = bA
		f = I
		g = a4
		h = cC
		i = A
		j = aB
		k = Y
		l = aC
		n = Z
		o = aa
		p = ab
		q = ac
		r = ad
		s = ae
		t = 34
		goto a
	}
	ah = qj
	goto ds
km:
	Fo = m.G2
	Fp = m.G2
	Fq = *(*int32)(unsafe.Add(a, uint32(Fp)))
	*(*int32)(unsafe.Add(a, uint32(Fo))) = Fq - 20
	Fr = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(Fr)))
	Fs = *(*int32)(unsafe.Add(a, uint32(cE)))
	Ft = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	Fu = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	Fv = *(*int32)(unsafe.Add(a, uint32(cE)+16))
	Fw = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	e9 = Fs
	p4 = Fw
	p5 = Ft
	p6 = Fu
	p7 = Fv
	goto kn
s:
	FY = m.G2
	FZ = *(*int32)(unsafe.Add(a, uint32(FY)))
	*(*int32)(unsafe.Add(a, uint32(FZ))) = ir
	F0 = m.G2
	F1 = m.G2
	F2 = *(*int32)(unsafe.Add(a, uint32(F1)))
	*(*int32)(unsafe.Add(a, uint32(F0))) = F2 + 4
	F3 = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(F3)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = io
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = ip
	*(*int32)(unsafe.Add(a, uint32(cJ)+8)) = iq
	*(*int32)(unsafe.Add(a, uint32(cJ)+12)) = cH
	*(*int32)(unsafe.Add(a, uint32(cJ)+16)) = fb
	F4 = m.G2
	F5 = m.G2
	F6 = *(*int32)(unsafe.Add(a, uint32(F5)))
	*(*int32)(unsafe.Add(a, uint32(F4))) = F6 + 20
	qj = 0
	goto ae
ko:
	Fy = m.G2
	Fz = m.G2
	FA = *(*int32)(unsafe.Add(a, uint32(Fz)))
	*(*int32)(unsafe.Add(a, uint32(Fy))) = FA - 4
	FB = m.G2
	FC = *(*int32)(unsafe.Add(a, uint32(FB)))
	FD = *(*int32)(unsafe.Add(a, uint32(FC)))
	fa = FD
	goto kp
kq:
	FF = m.G0
	p8 = FF - 16
	m.G0 = p8
	p9 = e9 + 17
	qa = 24
	if uint32(qa) < uint32(p9) {
		goto kK
	}
	il = qa
kL:
	m.StepsLeft = b - 1
	FG = Fn4548(m, il)
	a = m.M
	b = m.StepsLeft
	FH = *(*int32)(unsafe.Add(a, _consts[2]))
	cF = base.B2i32(FG == 0)
	cG = il
	cH = p8
	fb = FH
	goto kr
kK:
	il = p9
	goto kL
ks:
	if cF != 0 {
		bB = e9
		qe = cF
		goto kx
	}
	qb = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(cH)+8)) = qb
	fc = qb
	goto kt
ku:
	m.StepsLeft = b - 1
	FK = Fn4431(m, fc, fb, 5, cG)
	a = m.M
	b = m.StepsLeft
	FL = m.G1
	if FL == 1 {
		io = fc
		ip = cF
		iq = cG
		ir = 0
		goto s
	}
	cI = FK
	goto kv
kw:
	qd = 0
	*(*uint8)(unsafe.Add(a, uint32(cI+16))) = uint8(qd)
	*(*int32)(unsafe.Add(a, uint32(cI+12))) = qd
	qi = cI
	goto kI
ky:
	qf = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = qf
	fd = qf
	goto kz
kA:
	m.StepsLeft = b - 1
	FP = Fn4431(m, fd, fb, 8197, 24)
	a = m.M
	b = m.StepsLeft
	qg = 1
	FQ = m.G1
	if FQ == qg {
		io = bB
		ip = fd
		iq = cG
		ir = qg
		goto s
	}
	bC = FP
	goto kB
kC:
	*(*int32)(unsafe.Add(a, uint32(bC+20))) = bB
	*(*int64)(unsafe.Add(a, uint32(bC+12))) = 0
	im = bC + 16
	goto kD
kE:
	qh = 1
	m.StepsLeft = b - 1
	FT = Fn4586(m, bB, qh)
	a = m.M
	b = m.StepsLeft
	FU = m.G1
	if FU == qh {
		io = bB
		ip = bC
		iq = im
		ir = 2
		goto s
	}
	in = FT
	goto kF
kG:
	*(*int32)(unsafe.Add(a, uint32(im))) = in
	FW = 0
	*(*uint8)(unsafe.Add(a, uint32(in))) = uint8(FW)
	goto kH
kJ:
	m.G0 = cH + 16
	qj = qi
	goto ae
dt:
	*(*int32)(unsafe.Add(a, uint32(ah+4))) = 0
	fe = A + 8
	goto du
dv:
	m.StepsLeft = b - 1
	Ga = Fn7534(m, ah, fe, 4)
	a = m.M
	b = m.StepsLeft
	Gb = m.G1
	if Gb == 1 {
		d = fe
		e = bA
		f = I
		g = a4
		h = ah
		i = A
		j = aB
		k = Y
		l = aC
		n = Z
		o = aa
		p = ab
		q = ac
		r = ad
		s = ae
		t = 35
		goto a
	}
	qk = Ga
	goto dw
dx:
	is = *(*int32)(unsafe.Add(a, uint32(I+12)))
	ql = is + 16
	Gd = int32(*(*uint8)(unsafe.Add(a, uint32(is)+1)))
	if Gd&32 != 0 {
		goto kM
	}
	cK = ql
kN:
	Gf = *(*int32)(unsafe.Add(a, uint32(is+12)))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = cK
	qm = Gf + cK
	ff = base.B2i32(uint32(qm) <= uint32(cK))
	aP = qm
	it = cK
	goto dy
kM:
	Ge = *(*int32)(unsafe.Add(a, uint32(ql)))
	cK = Ge
	goto kN
dz:
	qn = Gg
	goto dA
dB:
	qo = ff
	iu = it
kO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gh = m.G1
	if Gh != 0 {
		goto kP
	}
	fg = A + 12
kQ:
	Gi = m.G1
	if base.B2i32(Gi == 0)|base.B2i32(X == 36) != 0 {
		goto kR
	}
	qp = fg
kS:
	Gl = m.G1
	if Gl == 0 {
		goto kT
	}
	qC = qp
	qD = iu
kU:
	qE = qC
	fk = qD
	goto dC
kP:
	fg = qo
	goto kQ
kR:
	m.StepsLeft = b - 1
	Gj = Fn7534(m, ah, fg, 4)
	a = m.M
	b = m.StepsLeft
	Gk = m.G1
	if Gk == 1 {
		d = fg
		e = aP
		f = I
		g = iu
		h = ah
		i = A
		j = aB
		k = Y
		l = aC
		n = Z
		o = aa
		p = ab
		q = ac
		r = ad
		s = ae
		t = 36
		goto a
	}
	qp = Gj
	goto kS
kT:
	aD = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if aD&3 == 0 {
		bD = aD
		goto e
	}
	Gm = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if Gm == 0 {
		goto kV
	}
	fh = aD + 1
	if fh&3 == 0 {
		bD = fh
		goto e
	}
	Gn = int32(*(*uint8)(unsafe.Add(a, uint32(fh))))
	if Gn == 0 {
		cL = fh
		goto f
	}
	fi = aD + 2
	if fi&3 == 0 {
		bD = fi
		goto e
	}
	Go = int32(*(*uint8)(unsafe.Add(a, uint32(fi))))
	if Go == 0 {
		cL = fi
		goto f
	}
	qq = 3
	fj = aD + qq
	if fj&qq == 0 {
		bD = fj
		goto e
	}
	Gp = int32(*(*uint8)(unsafe.Add(a, uint32(fj))))
	if Gp == 0 {
		cL = fj
		goto f
	}
	iv = aD + 4
	if iv&3 != 0 {
		cL = iv
		goto f
	}
	bD = iv
e:
	qr = bD - 5
	qs = bD - 4
kW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qt = 4
	qu = qr + qt
	iw = qs + qt
	qv = *(*int32)(unsafe.Add(a, uint32(iw)))
	qw = -2139062144
	if (16843008-qv|qv)&qw == qw {
		qr = qu
		qs = iw
		goto kW
	}
	qx = qu
	ix = iw
kX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qy = 1
	qz = qx + qy
	Gq = int32(*(*uint8)(unsafe.Add(a, uint32(ix))))
	if Gq != 0 {
		qx = qz
		ix = ix + qy
		goto kX
	}
	cL = qz
f:
	qA = cL - aD
kY:
	cM = qA + aD + 1
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = cM
	qB = base.B2i32(uint32(cM) < uint32(aP))
	if uint32(cM) < uint32(aP) {
		qo = qB
		iu = cM
		goto kO
	}
	qC = qB
	qD = cM
	goto kU
kV:
	qA = 0
	goto kY
dD:
	fl = qE
	goto dE
dF:
	m.StepsLeft = b - 1
	Gt = Fn7534(m, ah, fl, 4)
	a = m.M
	b = m.StepsLeft
	Gu = m.G1
	if Gu == 1 {
		d = fl
		e = aP
		f = I
		g = fk
		h = ah
		i = A
		j = aB
		k = Y
		l = aC
		n = Z
		o = aa
		p = ab
		q = ac
		r = ad
		s = ae
		t = 37
		goto a
	}
	qF = Gt
	goto dG
dH:
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[46]))) = ah
	fm = A + 4124
	goto dI
dJ:
	iy = 0
	Gx = m.G1
	if Gx == 2 {
		goto kZ
	}
	fn = fm
	qH = iy
k0:
	GE = m.G1
	if GE == 2 {
		goto k1
	}
	qI = iy
k2:
	GL = m.G1
	if GL == 0 {
		goto k3
	}
	a5 = qH
	qK = iy
k4:
	GM = m.G1
	if GM == 0 {
		goto k5
	}
k6:
	GO = m.G1
	qL = 0
	if base.B2i32(GO == qL)|base.B2i32(qI == qL) != 0 {
		goto k7
	}
	iz = a5
k8:
	GR = m.G1
	if GR == 0 {
		goto k9
	}
la:
	qM = iz
lb:
	GS = m.G1
	if GS == 0 {
		goto lc
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	G5 = m.G1
	if G5 == 1 {
		d = fm
		e = aP
		f = I
		g = fk
		h = ah
		i = A
		j = aB
		k = Y
		l = aC
		n = Z
		o = aa
		p = ab
		q = ac
		r = ad
		s = ae
		t = 38
		goto a
	}
	qP = qO
	goto dK
kZ:
	Gy = m.G2
	Gz = m.G2
	GA = *(*int32)(unsafe.Add(a, uint32(Gz)))
	*(*int32)(unsafe.Add(a, uint32(Gy))) = GA - 8
	GB = m.G2
	qG = *(*int32)(unsafe.Add(a, uint32(GB)))
	GC = *(*int32)(unsafe.Add(a, uint32(qG)))
	GD = *(*int32)(unsafe.Add(a, uint32(qG)+4))
	fn = GC
	qH = GD
	goto k0
ld:
	GT = m.G2
	GU = *(*int32)(unsafe.Add(a, uint32(GT)))
	*(*int32)(unsafe.Add(a, uint32(GU))) = 0
	GV = m.G2
	GW = m.G2
	GX = *(*int32)(unsafe.Add(a, uint32(GW)))
	*(*int32)(unsafe.Add(a, uint32(GV))) = GX + 4
	GY = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(GY)))
	*(*int32)(unsafe.Add(a, uint32(qN))) = fn
	*(*int32)(unsafe.Add(a, uint32(qN)+4)) = a5
	GZ = m.G2
	G3 = m.G2
	G4 = *(*int32)(unsafe.Add(a, uint32(G3)))
	*(*int32)(unsafe.Add(a, uint32(GZ))) = G4 + 8
	qO = 0
	goto af
k1:
	GF = m.G2
	GG = m.G2
	GH = *(*int32)(unsafe.Add(a, uint32(GG)))
	*(*int32)(unsafe.Add(a, uint32(GF))) = GH - 4
	GI = m.G2
	GJ = *(*int32)(unsafe.Add(a, uint32(GI)))
	GK = *(*int32)(unsafe.Add(a, uint32(GJ)))
	qI = GK
	goto k2
k3:
	qJ = *(*int32)(unsafe.Add(a, uint32(fn)))
	a5 = qJ
	qK = base.B2i32(qJ == 0)
	goto k4
k5:
	if qK != 0 {
		goto ag
	}
	if a5&3 != 0 {
		goto ag
	}
	GN = *(*int32)(unsafe.Add(a, uint32(a5)))
	if GN&31 == 5 {
		qM = a5
		goto lb
	}
ag:
	goto k6
k7:
	m.StepsLeft = b - 1
	GP = Fn6063(m, a5, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	GQ = m.G1
	if GQ == 1 {
		goto ld
	}
	iz = GP
	goto k8
k9:
	*(*int32)(unsafe.Add(a, uint32(fn))) = iz
	goto la
lc:
	qO = qM
	goto af
dL:
	G7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[46])))
	G8 = *(*int32)(unsafe.Add(a, uint32(G7+12)))
	fo = A + 4120
	a6 = G8
	goto dM
dN:
	bE = 0
	Ha = m.G1
	if Ha == 2 {
		goto le
	}
	iA = fo
	cN = a6
	iB = bE
	qQ = bE
	qR = bE
	fp = bE
	fq = bE
lf:
	Hm = m.G1
	if Hm == 2 {
		goto lg
	}
	fr = bE
lh:
	Ht = m.G1
	if Ht == 0 {
		goto li
	}
	fs = qQ
	ft = qR
lj:
	Hv = m.G1
	if Hv == 0 {
		goto lk
	}
	fu = iA
ll:
	Hx = m.G1
	qT = 0
	if base.B2i32(Hx == qT)|base.B2i32(fr == qT) != 0 {
		goto lm
	}
ln:
	Hz = m.G1
	if Hz == 0 {
		goto lo
	}
	cO = fu
lp:
	HA = m.G1
	if HA == 0 {
		goto lq
	}
	fv = fs
lr:
	HB = m.G1
	if base.B2i32(HB == 0)|base.B2i32(fr == 1) != 0 {
		goto ls
	}
	bF = fv
lt:
	HE = m.G1
	if HE == 0 {
		goto lu
	}
	iC = fp
	iD = fq
lv:
	HG = m.G1
	if base.B2i32(HG == 0)|base.B2i32(fr == 2) != 0 {
		goto lw
	}
	iE = cO
lx:
	HJ = m.G1
	if HJ == 0 {
		goto ly
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	HT = m.G1
	if HT == 1 {
		d = fo
		e = aP
		f = I
		g = a6
		h = ah
		i = A
		j = aB
		k = Y
		l = aC
		n = Z
		o = aa
		p = ab
		q = ac
		r = ad
		s = ae
		t = 39
		goto a
	}
	q1 = q0
	goto dO
le:
	Hb = m.G2
	Hc = m.G2
	Hd = *(*int32)(unsafe.Add(a, uint32(Hc)))
	*(*int32)(unsafe.Add(a, uint32(Hb))) = Hd - 28
	He = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(He)))
	Hf = *(*int32)(unsafe.Add(a, uint32(a7)))
	Hg = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	Hh = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	Hi = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	Hj = *(*int32)(unsafe.Add(a, uint32(a7)+20))
	Hk = *(*int32)(unsafe.Add(a, uint32(a7)+24))
	Hl = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	iA = Hf
	cN = Hl
	iB = Hg
	qQ = Hh
	qR = Hi
	fp = Hj
	fq = Hk
	goto lf
t:
	HK = m.G2
	HL = *(*int32)(unsafe.Add(a, uint32(HK)))
	*(*int32)(unsafe.Add(a, uint32(HL))) = iJ
	HM = m.G2
	HN = m.G2
	HO = *(*int32)(unsafe.Add(a, uint32(HN)))
	*(*int32)(unsafe.Add(a, uint32(HM))) = HO + 4
	HP = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(HP)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = iF
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = cN
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = iB
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = iG
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = ft
	*(*int32)(unsafe.Add(a, uint32(a8)+20)) = iH
	*(*int32)(unsafe.Add(a, uint32(a8)+24)) = iI
	HQ = m.G2
	HR = m.G2
	HS = *(*int32)(unsafe.Add(a, uint32(HR)))
	*(*int32)(unsafe.Add(a, uint32(HQ))) = HS + 28
	q0 = 0
	goto ah
lg:
	Hn = m.G2
	Ho = m.G2
	Hp = *(*int32)(unsafe.Add(a, uint32(Ho)))
	*(*int32)(unsafe.Add(a, uint32(Hn))) = Hp - 4
	Hq = m.G2
	Hr = *(*int32)(unsafe.Add(a, uint32(Hq)))
	Hs = *(*int32)(unsafe.Add(a, uint32(Hr)))
	fr = Hs
	goto lh
li:
	Hu = m.G0
	qS = Hu - 16
	m.G0 = qS
	fs = base.B2i32(0 <= cN)
	ft = qS
	goto lj
lk:
	if fs != 0 {
		cO = iA
		goto lp
	}
	Hw = *(*int32)(unsafe.Add(a, _consts[25]))
	fu = Hw
	goto ll
lm:
	qU = 0
	m.StepsLeft = b - 1
	Fn3962(m, fu, 16964780, qU)
	a = m.M
	b = m.StepsLeft
	Hy = m.G1
	if Hy == 1 {
		iF = fu
		iG = fs
		iH = fp
		iI = fq
		iJ = qU
		goto t
	}
	goto ln
lo:
	base.Wasm_trap_unreachable()
	for {
	}
lq:
	qV = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(ft)+12)) = qV
	fv = qV
	goto lr
ls:
	qW = 0
	m.StepsLeft = b - 1
	HC = Fn4428(m, fv, qW, 32794, 1610612736, qW, 16)
	a = m.M
	b = m.StepsLeft
	qX = 1
	HD = m.G1
	if HD == qX {
		iF = cO
		iG = fv
		iH = fp
		iI = fq
		iJ = qX
		goto t
	}
	bF = HC
	goto lt
lu:
	m.StepsLeft = b - 1
	Fn4438(m)
	a = m.M
	b = m.StepsLeft
	qY = bF + 12
	HF = 0
	*(*uint8)(unsafe.Add(a, uint32(qY))) = uint8(HF)
	qZ = bF + 4
	*(*int64)(unsafe.Add(a, uint32(qZ))) = 0
	*(*int32)(unsafe.Add(a, uint32(cO))) = bF
	iC = qY
	iD = qZ
	goto lv
lw:
	m.StepsLeft = b - 1
	HH = Fn4561(m, cN)
	a = m.M
	b = m.StepsLeft
	HI = m.G1
	if HI == 1 {
		iF = cO
		iG = bF
		iH = iC
		iI = iD
		iJ = 2
		goto t
	}
	iE = HH
	goto lx
ly:
	*(*int32)(unsafe.Add(a, uint32(bF+8))) = cN
	*(*int32)(unsafe.Add(a, uint32(iD))) = iE
	*(*uint8)(unsafe.Add(a, uint32(iC))) = uint8(iB)
	m.G0 = ft + 16
	q0 = iE
	goto ah
dP:
	q2 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[46])))
	q3 = q2 + 16
	HV = int32(*(*uint8)(unsafe.Add(a, uint32(q2)+1)))
	if HV&32 != 0 {
		goto lz
	}
	iK = q3
lA:
	q4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[47])))
	if a6 != 0 {
		goto lB
	}
	iL = q4
lC:
	q5 = I + 8
	*(*int32)(unsafe.Add(a, uint32(q5))) = iL
	q6 = q5
	q7 = iK
	q8 = iL
	goto dQ
lz:
	HW = *(*int32)(unsafe.Add(a, uint32(q3)))
	iK = HW
	goto lA
lB:
	if a6 != 0 {
		goto lD
	}
lE:
	HY = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[47])))
	iL = HY
	goto lC
lD:
	HX = *(*int32)(unsafe.Add(a, uint32(q4+4)))
	base.MemoryCopy(m, HX, iK, a6)
	goto lE
dS:
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[46]))) = A + 4116
	H0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if H0 == 0 {
		goto ai
	}
	rd = *(*int32)(unsafe.Add(a, uint32(A)))
	re = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = re
	if rd == re {
		goto ai
	}
	rf = rd + 4
	H1 = *(*int32)(unsafe.Add(a, uint32(rf)))
	*(*int64)(unsafe.Add(a, uint32(rf))) = 0
	m.StepsLeft = b - 1
	Fn4584(m, H1)
	a = m.M
	b = m.StepsLeft
ai:
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = A + 4
	m.G0 = A + 4128
	m.StepsLeft = b
	return
dU:
	i1 = 0
	H3 = m.G1
	if H3 == 2 {
		goto lF
	}
	fx = fw
	rg = i1
	rh = i1
lG:
	Ib = m.G1
	if Ib == 2 {
		goto lH
	}
	i3 = i1
lI:
	Ii = m.G1
	if Ii == 0 {
		goto lJ
	}
	fy = rg
	i4 = rh
lK:
	Il = m.G1
	rj = 0
	if base.B2i32(Il == rj)|base.B2i32(i3 == rj) != 0 {
		goto lL
	}
	i5 = fx
lM:
	Io = m.G1
	if Io == 0 {
		goto lN
	}
lO:
	Iq = m.G1
	if base.B2i32(Iq == 0)|base.B2i32(i3 == 1) != 0 {
		goto lP
	}
lQ:
	Is = m.G1
	if Is == 0 {
		goto lR
	}
lS:
	IC = m.G1
	if IC == 1 {
		d = iM
		e = iN
		f = iO
		g = iP
		h = fw
		i = iQ
		j = iS
		k = iT
		l = iU
		n = iV
		o = iW
		p = iX
		q = iY
		r = iZ
		s = i0
		t = 40
		goto a
	}
	goto dV
lF:
	H4 = m.G2
	H5 = m.G2
	H6 = *(*int32)(unsafe.Add(a, uint32(H5)))
	*(*int32)(unsafe.Add(a, uint32(H4))) = H6 - 12
	H7 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(H7)))
	H8 = *(*int32)(unsafe.Add(a, uint32(i2)))
	H9 = *(*int32)(unsafe.Add(a, uint32(i2)+8))
	Ia = *(*int32)(unsafe.Add(a, uint32(i2)+4))
	fx = H8
	rg = Ia
	rh = H9
	goto lG
aj:
	It = m.G2
	Iu = *(*int32)(unsafe.Add(a, uint32(It)))
	*(*int32)(unsafe.Add(a, uint32(Iu))) = rm
	Iv = m.G2
	Iw = m.G2
	Ix = *(*int32)(unsafe.Add(a, uint32(Iw)))
	*(*int32)(unsafe.Add(a, uint32(Iv))) = Ix + 4
	Iy = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(Iy)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = rl
	*(*int32)(unsafe.Add(a, uint32(i6)+4)) = fy
	*(*int32)(unsafe.Add(a, uint32(i6)+8)) = i4
	Iz = m.G2
	IA = m.G2
	IB = *(*int32)(unsafe.Add(a, uint32(IA)))
	*(*int32)(unsafe.Add(a, uint32(Iz))) = IB + 12
	goto lS
lH:
	Ic = m.G2
	Id = m.G2
	Ie = *(*int32)(unsafe.Add(a, uint32(Id)))
	*(*int32)(unsafe.Add(a, uint32(Ic))) = Ie - 4
	If = m.G2
	Ig = *(*int32)(unsafe.Add(a, uint32(If)))
	Ih = *(*int32)(unsafe.Add(a, uint32(Ig)))
	i3 = Ih
	goto lI
lJ:
	Ij = m.G0
	ri = Ij - 16
	m.G0 = ri
	Ik = *(*int32)(unsafe.Add(a, _consts[25]))
	fy = ri
	i4 = Ik
	goto lK
lL:
	m.StepsLeft = b - 1
	Im = Fn4254(m, fx)
	a = m.M
	b = m.StepsLeft
	In = m.G1
	if In == 1 {
		rl = fx
		rm = 0
		goto aj
	}
	i5 = Im
	goto lM
lN:
	Ip = *(*int32)(unsafe.Add(a, uint32(i5+4)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = Ip
	goto lO
lP:
	m.StepsLeft = b - 1
	Fn3962(m, i4, 16816665, fy)
	a = m.M
	b = m.StepsLeft
	rk = 1
	Ir = m.G1
	if Ir == rk {
		rl = i5
		rm = rk
		goto aj
	}
	goto lQ
lR:
	base.Wasm_trap_unreachable()
	for {
	}
dW:
	base.Wasm_trap_unreachable()
	for {
	}
dX:
	m.StepsLeft = b - 1
	Fn3989(m, bG, 16858222)
	a = m.M
	b = m.StepsLeft
	IF = m.G1
	if IF == 1 {
		d = cP
		e = cQ
		f = cR
		g = bG
		h = cS
		i = cT
		j = cV
		k = cW
		l = cX
		n = cY
		o = cZ
		p = c0
		q = c1
		r = c2
		s = c3
		t = 41
		goto a
	}
	goto dY
dZ:
	base.Wasm_trap_unreachable()
	for {
	}
d1:
	jm = 0
	II = m.G1
	if II == 2 {
		goto lT
	}
	fA = fz
	rn = jm
	ro = jm
lU:
	IQ = m.G1
	if IQ == 2 {
		goto lV
	}
	jo = jm
lW:
	IX = m.G1
	if IX == 0 {
		goto lX
	}
	fB = rn
	jp = ro
lY:
	I0 = m.G1
	rq = 0
	if base.B2i32(I0 == rq)|base.B2i32(jo == rq) != 0 {
		goto lZ
	}
	jq = fA
l0:
	I3 = m.G1
	if I3 == 0 {
		goto l1
	}
l2:
	I5 = m.G1
	if base.B2i32(I5 == 0)|base.B2i32(jo == 1) != 0 {
		goto l3
	}
l4:
	I7 = m.G1
	if I7 == 0 {
		goto l5
	}
l6:
	Jh = m.G1
	if Jh == 1 {
		d = i7
		e = i8
		f = i9
		g = ja
		h = jb
		i = jc
		j = fz
		k = je
		l = jf
		n = jg
		o = jh
		p = ji
		q = jj
		r = jk
		s = jl
		t = 42
		goto a
	}
	goto d2
lT:
	IJ = m.G2
	IK = m.G2
	IL = *(*int32)(unsafe.Add(a, uint32(IK)))
	*(*int32)(unsafe.Add(a, uint32(IJ))) = IL - 12
	IM = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(IM)))
	IN = *(*int32)(unsafe.Add(a, uint32(jn)))
	IO = *(*int32)(unsafe.Add(a, uint32(jn)+8))
	IP = *(*int32)(unsafe.Add(a, uint32(jn)+4))
	fA = IN
	rn = IP
	ro = IO
	goto lU
ak:
	I8 = m.G2
	I9 = *(*int32)(unsafe.Add(a, uint32(I8)))
	*(*int32)(unsafe.Add(a, uint32(I9))) = rt
	Ja = m.G2
	Jb = m.G2
	Jc = *(*int32)(unsafe.Add(a, uint32(Jb)))
	*(*int32)(unsafe.Add(a, uint32(Ja))) = Jc + 4
	Jd = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(Jd)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = rs
	*(*int32)(unsafe.Add(a, uint32(jr)+4)) = fB
	*(*int32)(unsafe.Add(a, uint32(jr)+8)) = jp
	Je = m.G2
	Jf = m.G2
	Jg = *(*int32)(unsafe.Add(a, uint32(Jf)))
	*(*int32)(unsafe.Add(a, uint32(Je))) = Jg + 12
	goto l6
lV:
	IR = m.G2
	IS = m.G2
	IT = *(*int32)(unsafe.Add(a, uint32(IS)))
	*(*int32)(unsafe.Add(a, uint32(IR))) = IT - 4
	IU = m.G2
	IV = *(*int32)(unsafe.Add(a, uint32(IU)))
	IW = *(*int32)(unsafe.Add(a, uint32(IV)))
	jo = IW
	goto lW
lX:
	IY = m.G0
	rp = IY - 16
	m.G0 = rp
	IZ = *(*int32)(unsafe.Add(a, _consts[25]))
	fB = rp
	jp = IZ
	goto lY
lZ:
	m.StepsLeft = b - 1
	I1 = Fn4254(m, fA)
	a = m.M
	b = m.StepsLeft
	I2 = m.G1
	if I2 == 1 {
		rs = fA
		rt = 0
		goto ak
	}
	jq = I1
	goto l0
l1:
	I4 = *(*int32)(unsafe.Add(a, uint32(jq+4)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = I4
	goto l2
l3:
	m.StepsLeft = b - 1
	Fn3962(m, jp, 16816665, fB)
	a = m.M
	b = m.StepsLeft
	rr = 1
	I6 = m.G1
	if I6 == rr {
		rs = jq
		rt = rr
		goto ak
	}
	goto l4
l5:
	base.Wasm_trap_unreachable()
	for {
	}
d3:
	base.Wasm_trap_unreachable()
	for {
	}
d5:
	jH = 0
	Jk = m.G1
	if Jk == 2 {
		goto l7
	}
	fD = fC
	ru = jH
	rv = jH
l8:
	Js = m.G1
	if Js == 2 {
		goto l9
	}
	jJ = jH
ma:
	Jz = m.G1
	if Jz == 0 {
		goto mb
	}
	fE = ru
	jK = rv
mc:
	JC = m.G1
	rx = 0
	if base.B2i32(JC == rx)|base.B2i32(jJ == rx) != 0 {
		goto md
	}
	jL = fD
me:
	JF = m.G1
	if JF == 0 {
		goto mf
	}
mg:
	JH = m.G1
	if base.B2i32(JH == 0)|base.B2i32(jJ == 1) != 0 {
		goto mh
	}
mi:
	JJ = m.G1
	if JJ == 0 {
		goto mj
	}
mk:
	JT = m.G1
	if JT == 1 {
		d = js
		e = jt
		f = ju
		g = jv
		h = fC
		i = jw
		j = jy
		k = jz
		l = jA
		n = jB
		o = jC
		p = jD
		q = jE
		r = jF
		s = jG
		t = 43
		goto a
	}
	goto d6
l7:
	Jl = m.G2
	Jm = m.G2
	Jn = *(*int32)(unsafe.Add(a, uint32(Jm)))
	*(*int32)(unsafe.Add(a, uint32(Jl))) = Jn - 12
	Jo = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(Jo)))
	Jp = *(*int32)(unsafe.Add(a, uint32(jI)))
	Jq = *(*int32)(unsafe.Add(a, uint32(jI)+8))
	Jr = *(*int32)(unsafe.Add(a, uint32(jI)+4))
	fD = Jp
	ru = Jr
	rv = Jq
	goto l8
al:
	JK = m.G2
	JL = *(*int32)(unsafe.Add(a, uint32(JK)))
	*(*int32)(unsafe.Add(a, uint32(JL))) = rA
	JM = m.G2
	JN = m.G2
	JO = *(*int32)(unsafe.Add(a, uint32(JN)))
	*(*int32)(unsafe.Add(a, uint32(JM))) = JO + 4
	JP = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(JP)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = rz
	*(*int32)(unsafe.Add(a, uint32(jM)+4)) = fE
	*(*int32)(unsafe.Add(a, uint32(jM)+8)) = jK
	JQ = m.G2
	JR = m.G2
	JS = *(*int32)(unsafe.Add(a, uint32(JR)))
	*(*int32)(unsafe.Add(a, uint32(JQ))) = JS + 12
	goto mk
l9:
	Jt = m.G2
	Ju = m.G2
	Jv = *(*int32)(unsafe.Add(a, uint32(Ju)))
	*(*int32)(unsafe.Add(a, uint32(Jt))) = Jv - 4
	Jw = m.G2
	Jx = *(*int32)(unsafe.Add(a, uint32(Jw)))
	Jy = *(*int32)(unsafe.Add(a, uint32(Jx)))
	jJ = Jy
	goto ma
mb:
	JA = m.G0
	rw = JA - 16
	m.G0 = rw
	JB = *(*int32)(unsafe.Add(a, _consts[25]))
	fE = rw
	jK = JB
	goto mc
md:
	m.StepsLeft = b - 1
	JD = Fn4254(m, fD)
	a = m.M
	b = m.StepsLeft
	JE = m.G1
	if JE == 1 {
		rz = fD
		rA = 0
		goto al
	}
	jL = JD
	goto me
mf:
	JG = *(*int32)(unsafe.Add(a, uint32(jL+4)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = JG
	goto mg
mh:
	m.StepsLeft = b - 1
	Fn3962(m, jK, 16816665, fE)
	a = m.M
	b = m.StepsLeft
	ry = 1
	JI = m.G1
	if JI == ry {
		rz = jL
		rA = ry
		goto al
	}
	goto mi
mj:
	base.Wasm_trap_unreachable()
	for {
	}
d7:
	base.Wasm_trap_unreachable()
	for {
	}
d8:
	JW = *(*int32)(unsafe.Add(a, _consts[25]))
	fU = JW
	goto d9
ea:
	m.StepsLeft = b - 1
	Fn3962(m, fU, 16790246, 0)
	a = m.M
	b = m.StepsLeft
	JY = m.G1
	if JY == 1 {
		d = fU
		e = fF
		f = fG
		g = fH
		h = fI
		i = fJ
		j = fL
		k = fM
		l = fN
		n = fO
		o = fP
		p = fQ
		q = fR
		r = fS
		s = fT
		t = 44
		goto a
	}
	goto eb
ec:
	base.Wasm_trap_unreachable()
	for {
	}
ed:
	rB = 1
	m.StepsLeft = b - 1
	Fn8570(m, 0, rB, -1)
	a = m.M
	b = m.StepsLeft
	J1 = m.G1
	if J1 == rB {
		d = c4
		e = c5
		f = c6
		g = c7
		h = c8
		i = c9
		j = db
		k = dc
		l = dd
		n = de
		o = df
		p = dg
		q = dh
		r = di
		s = dj
		t = 45
		goto a
	}
	goto ee
ef:
	base.Wasm_trap_unreachable()
	for {
	}
eh:
	rC = 0
	J4 = m.G1
	if J4 == 2 {
		goto ml
	}
	j3 = fV
	rE = rC
mm:
	Kb = m.G1
	if Kb == 2 {
		goto mn
	}
	rF = rC
mo:
	Ki = m.G1
	if Ki == 0 {
		goto mp
	}
	j4 = j3
	j5 = rE
mq:
	Kl = m.G1
	rG = 0
	if base.B2i32(Kl == rG)|base.B2i32(rF == rG) != 0 {
		goto mr
	}
ms:
	Kn = m.G1
	if Kn == 0 {
		goto mt
	}
mu:
	Kx = m.G1
	if Kx == 1 {
		d = fV
		e = jO
		f = jP
		g = jQ
		h = jR
		i = jS
		j = jU
		k = jV
		l = jW
		n = jX
		o = jY
		p = jZ
		q = j0
		r = j1
		s = j2
		t = 46
		goto a
	}
	goto ei
ml:
	J5 = m.G2
	J6 = m.G2
	J7 = *(*int32)(unsafe.Add(a, uint32(J6)))
	*(*int32)(unsafe.Add(a, uint32(J5))) = J7 - 8
	J8 = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(J8)))
	J9 = *(*int32)(unsafe.Add(a, uint32(rD)))
	Ka = *(*int32)(unsafe.Add(a, uint32(rD)+4))
	j3 = J9
	rE = Ka
	goto mm
mv:
	Ko = m.G2
	Kp = *(*int32)(unsafe.Add(a, uint32(Ko)))
	*(*int32)(unsafe.Add(a, uint32(Kp))) = 0
	Kq = m.G2
	Kr = m.G2
	Ks = *(*int32)(unsafe.Add(a, uint32(Kr)))
	*(*int32)(unsafe.Add(a, uint32(Kq))) = Ks + 4
	Kt = m.G2
	rH = *(*int32)(unsafe.Add(a, uint32(Kt)))
	*(*int32)(unsafe.Add(a, uint32(rH))) = j4
	*(*int32)(unsafe.Add(a, uint32(rH)+4)) = j5
	Ku = m.G2
	Kv = m.G2
	Kw = *(*int32)(unsafe.Add(a, uint32(Kv)))
	*(*int32)(unsafe.Add(a, uint32(Ku))) = Kw + 8
	goto mu
mn:
	Kc = m.G2
	Kd = m.G2
	Ke = *(*int32)(unsafe.Add(a, uint32(Kd)))
	*(*int32)(unsafe.Add(a, uint32(Kc))) = Ke - 4
	Kf = m.G2
	Kg = *(*int32)(unsafe.Add(a, uint32(Kf)))
	Kh = *(*int32)(unsafe.Add(a, uint32(Kg)))
	rF = Kh
	goto mo
mp:
	Kj = m.G0
	fW = Kj - 16
	m.G0 = fW
	*(*int32)(unsafe.Add(a, uint32(fW))) = j3
	*(*int32)(unsafe.Add(a, uint32(fW)+4)) = 4
	Kk = *(*int32)(unsafe.Add(a, _consts[25]))
	j4 = Kk
	j5 = fW
	goto mq
mr:
	m.StepsLeft = b - 1
	Fn3962(m, j4, 16957968, j5)
	a = m.M
	b = m.StepsLeft
	Km = m.G1
	if Km == 1 {
		goto mv
	}
	goto ms
mt:
	base.Wasm_trap_unreachable()
	for {
	}
ej:
	base.Wasm_trap_unreachable()
	for {
	}
ek:
	m.StepsLeft = b - 1
	Fn3989(m, dk, 16858222)
	a = m.M
	b = m.StepsLeft
	KA = m.G1
	if KA == 1 {
		d = fX
		e = fY
		f = fZ
		g = dk
		h = f0
		i = f1
		j = f3
		k = f4
		l = f5
		n = f6
		o = f7
		p = f8
		q = f9
		r = ga
		s = gb
		t = 47
		goto a
	}
	goto el
em:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, qi, qj, qk, ql, qm, ab, qn, qo, qp, qq, qr, qs, qt, qu, qv int32
	var qw, qx, qy, qz, qA, qB, qC, qD, qE, qF, qG, qH, qI, qJ, qK, qL int32
	var qM, K, cX, cY, W, kd, ke, aZ, cZ, c0, kf, aR, Q, aJ, aA, af int32
	var a6, Y, Z, aS, aK, R, S, T, U, V, I, qN, qO, qP, qQ, qR int32
	var qS, qT, f, qU, kg, ez, eA, hj, bt, c, qV, kh, ki, kj, hk, hl int32
	var qW, kk, qX, qY, hm, qZ, kl, ao, q0, km, eB, bu, q1, kn, ko, kp int32
	var hn, ho, q2, q3, kq, q4, hp, q5, kr, aL, q6, q7, eC, eD, q8, eE int32
	var q9, ra, c1, ks, rb, eF, aa, c2, c3, rc, eG, rd, kt, re, rf, hq int32
	var rg, eH, rh, ri, rj, ap, rk, rl, aB, rm, rn, ro, d, rp, bR, rq int32
	var rr, rs, hr, rt, ru, eI, ku, rv, rw, rx, kv, P, ry, kw, rz, rA int32
	var eJ, hs, kx, bv, c4, bS, eK, bT, rB, eL, rC, rD, rE, eM, rF, rG int32
	var ht, c5, ky, kz, kA, kB, kC, eN, eO, aM, e, rH, hu, kD, rI, kE int32
	var kF, rJ, eP, hv, rK, kG, hw, hx, hy, ag, ak, rL, hz, c6, kH, kI int32
	var eQ, hA, eR, eS, rM, rN, rO, eT, rP, rQ, eU, kJ, kK, a7, c7, bU int32
	var rR, eV, rS, kL, kM, rT, kN, rU, kO, rV, rW, rX, rY, rZ, r0, r1 int32
	var kP, r2, r3, r4, r5, r6, r7, r8, kQ, r9, sa, eW, sb, kR, sc, sd int32
	var hB, se, sf, sg, sh, si, sj, kS, sk, sl, sm, sn, so, kT, sp, kU int32
	var c8, sq, eX, sr, kV, kW, ss, kX, st, su, sv, sw, sx, kY, sy, sz int32
	var eY, kZ, sA, sB, sC, sD, sE, sF, sG, k0, sH, sI, eZ, sJ, k1, hC int32
	var sK, sL, bV, sM, k2, sN, k3, sO, sP, sQ, sR, sS, sT, k4, sU, sV int32
	var sW, k5, sX, k6, hD, e0, sY, sZ, s0, k7, k8, hE, e1, e2, s1, e3 int32
	var s2, s3, s4, c9, s5, k9, la, lb, e4, e5, da, lc, s6, e6, s7, s8 int32
	var s9, e7, ta, ld, le, tb, tc, a8, e8, td, te, tf, db, tg, hF, lf int32
	var dc, th, lg, lh, li, ti, lj, lk, ll, tj, hG, lm, hH, tk, ln, hI int32
	var tl, lo, lp, hJ, lq, a0, hK, a1, tm, e9, fa, tn, to, tp, fb, tq int32
	var hL, lr, ls, lt, aT, hM, ba, hN, bk, tr, fc, ts, tt, tu, dd, tv int32
	var tw, tx, lu, bW, fd, hO, ty, lv, lw, fe, ff, tz, tA, tB, fg, tC int32
	var tD, lx, bl, hP, bX, tE, ly, tF, lz, tG, tH, tI, tJ, tK, tL, tM int32
	var lA, tN, tO, tP, tQ, tR, tS, tT, lB, tU, tV, fh, tW, lC, tX, tY int32
	var hQ, tZ, t0, t1, t2, t3, t4, lD, t5, t6, t7, t8, t9, lE, ua, lF int32
	var bY, ub, fi, uc, lG, lH, ud, lI, ue, uf, ug, uh, ui, lJ, uj, uk int32
	var fj, lK, ul, um, un, uo, up, uq, ur, lL, us, ut, fk, uu, lM, hR int32
	var uv, uw, bZ, ux, lN, uy, lO, uz, uA, uB, uC, uD, uE, lP, uF, uG int32
	var uH, lQ, uI, lR, lS, de, uJ, df, uK, uL, lT, uM, uN, uO, uP, uQ int32
	var lU, uR, uS, fl, lV, uT, uU, uV, uW, uX, uY, uZ, lW, u0, u1, fm int32
	var u2, lX, hS, u3, u4, b0, u5, lY, u6, lZ, u7, u8, u9, va, vb, vc int32
	var l4, vd, ve, vf, l5, vg, l6, l7, fn, vh, vi, vj, l8, l9, hT, ma int32
	var fo, fp, fq, vk, fr, fs, vl, vm, vn, dg, vo, mb, mc, vp, md, b1 int32
	var bw, hU, b2, bx, by, N, ft, O, vq, vr, me, vs, vt, mf, mg, hV int32
	var hW, hX, b3, vu, dh, vv, vw, vx, vy, vz, di, vA, vB, vC, vD, vE int32
	var aU, mh, mi, hY, hZ, vF, vG, vH, vI, vJ, vK, vL, fu, vM, mj, fv int32
	var fw, vN, mk, vO, ml, vP, vQ, bm, vR, fx, h0, fy, fz, vS, mm, mn int32
	var fA, fB, vT, mo, vU, vV, mp, vW, mq, h1, vX, vY, mr, vZ, ms, mt int32
	var h2, h3, v0, v1, v2, v3, mu, bz, v4, mv, h4, h5, h6, h7, h8, v5 int32
	var v6, v7, v8, v9, wa, dj, wb, wc, wd, we, wf, wg, wh, h9, mw, mx int32
	var my, wi, b4, fC, fD, L, b5, J, wj, fE, wk, fF, wl, wm, wn, wo int32
	var wp, fG, wq, wr, ws, wt, bA, mz, mA, mB, wu, wv, ww, wx, wy, wz int32
	var wA, fH, wB, wC, mC, wD, ia, bb, wE, mD, fI, wF, mE, ib, wG, mF int32
	var wH, wI, fJ, wJ, wK, mG, wL, ic, wM, mH, mI, wN, wO, wP, id, ie int32
	var ig, wQ, wR, wS, wT, wU, wV, fK, wW, wX, wY, mJ, wZ, dk, w0, fL int32
	var w1, mK, mL, mM, aC, aD, aE, aq, ah, bc, aV, ih, dl, aw, al, ii int32
	var ax, dm, ai, ar, ay, aN, w2, w3, w4, bn, w5, fM, w6, w7, fN, w8 int32
	var w9, xa, as, xb, fO, bB, xc, mN, xd, xe, xf, mO, aW, xg, aO, ij int32
	var xh, mP, xi, xj, fP, xk, xl, mQ, xm, xn, xo, xp, xq, mR, xr, xs int32
	var fQ, mS, xt, xu, xv, xw, xx, xy, xz, mT, xA, xB, fR, xC, mU, ik int32
	var xD, xE, b6, xF, mV, xG, mW, xH, xI, xJ, xK, xL, xM, mX, xN, xO int32
	var xP, mY, xQ, mZ, m0, fS, xR, il, xS, xT, xU, xV, xW, fT, xX, xY int32
	var xZ, x0, im, fU, m1, m2, x1, x2, x3, x4, x5, x6, x7, m3, x8, x9 int32
	var in, io, fV, ya, m4, yb, yc, m5, yd, ye, m6, yf, yg, yh, yi, yj int32
	var yk, fW, yl, ym, yn, m7, yo, bo, yp, ip, yq, m8, iq, ir, yr, ys int32
	var yt, m9, aX, fX, yu, fY, fZ, yv, yw, na, f0, f1, f2, yx, yy, yz int32
	var is, yA, it, iu, iv, iw, ix, iy, yB, yC, yD, f3, f4, yE, yF, yG int32
	var dn, do, dp, dq, dr, b7, ds, dt, yH, nb, nc, nd, du, b8, bC, bD int32
	var bE, a2, ne, dv, iz, b9, yI, yJ, nf, ng, f5, f6, dw, yK, nh, f7 int32
	var f8, iA, yL, yM, yN, iB, yO, ni, ca, iC, iD, iE, yP, yQ, f9, yR int32
	var yS, yT, nj, yU, iF, iG, nk, yV, yW, nl, iH, nm, nn, no, np, iI int32
	var yX, nq, nr, ns, nt, nu, nv, ga, gb, cb, gc, iJ, gd, ge, gf, gg int32
	var gh, gi, gj, gk, gl, gm, yY, nw, nx, aF, cc, ny, cd, nz, iK, bd int32
	var bp, iL, iM, ce, cf, cg, ch, ci, cj, ck, cl, yZ, nA, cm, gn, y0 int32
	var y1, y2, gp, gq, gr, gs, y3, nB, nC, gt, gu, y4, nD, y5, y6, y7 int32
	var nE, gv, y8, nF, nG, y9, za, iN, nH, zb, nI, nJ, nK, iO, nL, zc int32
	var nM, dx, dy, dz, dA, dB, zd, ze, nN, iP, iQ, iR, iS, iT, iU, gw int32
	var iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, zf, zg, zh, gx, gy, zi int32
	var zj, zk, ac, ad, be, i5, aj, dC, dD, bF, cn, bG, co, bH, bf, bI int32
	var bJ, bK, bL, bM, zl, zm, nO, i6, cp, nP, nQ, i7, nR, nS, i8, nT int32
	var nU, nV, gz, nW, gA, i9, gB, ja, nX, gC, nY, jb, gD, gE, nZ, n0 int32
	var n1, jc, n2, n3, jd, je, n4, jf, n5, n6, gF, dE, zn, gG, zo, zp int32
	var zq, zr, zs, gH, zt, zu, zv, zw, bN, n7, n8, n9, zx, zy, zz, zA int32
	var zB, zC, zD, gI, zE, zF, oa, zG, jg, bg, zH, ob, gJ, zI, oc, jh int32
	var zJ, od, zK, zL, gK, zM, zN, oe, zO, ji, zP, of, og, zQ, zR, zS int32
	var jj, jk, jl, zT, zU, zV, zW, zX, zY, gL, zZ, z0, z1, oh, z2, dF int32
	var z3, gM, z4, oi, oj, an, aG, aH, am, aY, dG, aP, gN, dH, cq, az int32
	var at, aI, jm, a3, a4, z5, z6, z7, au, z8, z9, gO, Aa, Ab, Ac, av int32
	var Ad, gP, gQ, Ae, ok, Af, Ag, Ah, ol, bh, Ai, jn, Aj, om, Ak, on int32
	var gR, gS, Al, Am, oo, An, Ao, Ap, Aq, Ar, op, As, At, gT, oq, Au int32
	var Av, Aw, Ax, Ay, Az, AA, or, AB, AC, gU, AD, os, jo, AE, AF, cr int32
	var AG, ot, AH, ou, AI, AJ, AK, AL, AM, AN, ov, AO, AP, AQ, ow, AR int32
	var ox, oy, gV, AS, jp, AT, AU, AV, AW, AX, gW, AY, AZ, A0, A1, jq int32
	var gX, oz, oA, A2, A3, A4, A5, A6, A7, A8, oB, A9, Ba, jr, js, gY int32
	var Bb, oC, Bc, Bd, oD, Be, Bf, oE, Bg, Bh, Bi, Bj, Bk, Bl, gZ, Bm int32
	var Bn, Bo, oF, Bp, bq, Bq, Br, oG, oH, jt, ju, Bs, Bt, Bu, oI, dI int32
	var a5, Bv, oJ, jv, jw, jx, Bw, Bx, By, oK, Bz, oL, oM, bi, a9, dJ int32
	var aQ, dK, br, BA, oN, oO, g0, g1, cs, BB, oP, g2, jy, g3, BC, BD int32
	var BE, jz, BF, oQ, ct, g4, g5, g6, BG, BH, g7, BI, BJ, BK, BL, jA int32
	var jB, oR, BM, BN, oS, jC, oT, oU, oV, jD, oW, oX, jE, oY, g8, oZ int32
	var o0, o1, o2, o3, o4, o5, cu, dL, dM, bs, dN, dO, dP, bO, dQ, dR int32
	var dS, dT, dU, dV, dW, dX, BO, BP, BQ, o6, o7, BR, BS, BT, BU, BV int32
	var BW, g9, BX, BY, BZ, B0, cv, o8, o9, pa, B1, B2, B3, B4, B5, B6 int32
	var B7, pb, B8, B9, Ca, pc, pd, jF, pe, pf, jG, Cb, Cc, pg, ph, jH int32
	var pi, pj, jI, Cd, pk, Ce, Cf, jJ, Cg, Ch, Ci, Cj, Ck, Cl, Cm, Cn int32
	var Co, ha, Cp, Cq, Cr, Cs, Ct, Cu, hb, pl, pm, pn, po, pp, pq, pr int32
	var ps, pt, pu, pv, pw, px, py, pz, pA, pB, pC, Cv, Cw, cw, dY, dZ int32
	var d0, d1, d2, d3, d4, d5, d6, d7, d8, cx, d9, ea, eb, ec, ed, ee int32
	var Cx, bj, ef, eg, cy, eh, ei, ej, ek, el, em, en, bP, eo, ep, eq int32
	var er, es, et, eu, ev, Cy, Cz, CA, CB, CC, CD, CE, CF, pD, CG, CH int32
	var ew, ex, CI, CJ, CK, CL, CM, CN, CO, jK, CP, pE, CQ, pF, pG, CR int32
	var CS, jL, CT, hc, CU, CV, jM, CW, CX, pH, CY, pI, CZ, pJ, pK, pL int32
	var C0, C1, C2, C3, C4, C5, pM, C6, C7, C8, jN, C9, pN, Da, pO, cz int32
	var bQ, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, cU, cV, cW, Db, pP, pQ, jO, jP, jQ, jR, jS int32
	var jT, jU, jV, ey, jW, hd, jX, jY, jZ, he, j0, j1, j2, j3, j4, j5 int32
	var j6, j7, j8, j9, Dc, Dd, De, hf, hg, Df, Dg, Dh, pR, ka, pS, pT int32
	var pU, pV, pW, pX, pY, pZ, hh, p0, kb, p1, p2, p3, p4, p5, p6, p7 int32
	var p8, p9, qa, qb, qc, qd, qe, Di, Dj, Dk, kc, Dl, Dm, Dn, g, h int32
	var i, j, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, E, F, G, H, Do, Dp, Dq, Dr, Ds, Dt, ae int32
	var Du, Dv, Dw int32
	var qf, hi, qg, qh int64
	_ = BJ
	X = 0
	qi = m.G1
	if qi == 2 {
		goto M
	}
	K = l0
	cX = l1
	cY = l2
	W = l3
	kd = X
	ke = X
	aZ = X
	cZ = X
	c0 = X
	kf = X
	aR = X
	Q = X
	aJ = X
	aA = X
	af = X
	a6 = X
	Y = X
	Z = X
	aS = X
	aK = X
	R = X
	S = X
	T = X
	U = X
	V = X
	I = X
N:
	qN = m.G1
	if qN == 2 {
		goto O
	}
	f = X
P:
	qU = m.G1
	if qU == 0 {
		goto Q
	}
	eA = cX
	hj = kd
	bt = ke
	c = kf
R:
	qV = m.G1
	if qV == 0 {
		goto S
	}
	hl = eA
T:
	qW = m.G1
	kk = 0
	if base.B2i32(qW == kk)|base.B2i32(f == kk) != 0 {
		goto U
	}
	hm = bt
V:
	qZ = m.G1
	if qZ == 0 {
		goto W
	}
X:
	kl = hl
	ao = hm
Y:
	q0 = m.G1
	if q0 == 0 {
		goto Z
	}
	eB = kl
	bu = hj
aa:
	q1 = m.G1
	if q1 == 0 {
		goto ab
	}
	ho = eB
ac:
	q2 = m.G1
	if base.B2i32(q2 == 0)|base.B2i32(f == 1) != 0 {
		goto ad
	}
	hp = bu
ae:
	q5 = m.G1
	if q5 == 0 {
		goto af
	}
ag:
	kr = ho
	aL = hp
ah:
	q6 = m.G1
	if q6 == 0 {
		goto ai
	}
	eC = kr
	eD = cY
aj:
	q8 = m.G1
	if q8 == 0 {
		goto ak
	}
	eF = eC
	aa = eD
	c2 = cZ
	c3 = c0
al:
	rc = m.G1
	if rc == 0 {
		goto am
	}
	eG = eF
an:
	rd = m.G1
	if base.B2i32(rd == 0)|base.B2i32(f == 2) != 0 {
		goto ao
	}
	hq = eG
ap:
	rg = m.G1
	if rg == 0 {
		cz = K
		bQ = hq
		cA = aa
		cB = W
		cC = aL
		cD = ao
		cE = aZ
		cF = c2
		cG = c3
		cH = aR
		cI = Q
		cJ = aJ
		cK = aA
		cL = af
		cM = a6
		cN = Y
		cO = Z
		cP = aS
		cQ = aK
		cR = R
		cS = S
		cT = T
		cU = U
		cV = V
		cW = I
		goto b
	}
	eH = hq
aq:
	rh = m.G1
	if base.B2i32(rh == 0)|base.B2i32(f == 3) != 0 {
		goto ar
	}
	ap = c2
as:
	rk = m.G1
	if rk == 0 {
		goto at
	}
	aB = c3
au:
	rm = m.G1
	if base.B2i32(rm == 0)|base.B2i32(f == 4) != 0 {
		goto av
	}
	d = a6
aw:
	rp = m.G1
	if rp != 0 {
		goto ax
	}
	bR = d
ay:
	rq = m.G1
	if base.B2i32(rq == 0)|base.B2i32(f == 5) != 0 {
		goto az
	}
	hr = aZ
aA:
	rt = m.G1
	ru = m.G1
	if ru != 0 {
		goto aB
	}
	eI = base.B2i32(bR == hr)
aC:
	if eI != 0 {
		goto aD
	}
	ku = 1
aE:
	if ku != 0 {
		goto aF
	}
	P = bR
aG:
	ry = m.G1
	if ry == 0 {
		goto aH
	}
	bv = aL
	c4 = ao
	bS = eI
	eK = aR
	bT = aS
aI:
	rB = m.G1
	if rB == 0 {
		goto aJ
	}
	eL = eK
aK:
	rC = m.G1
	if base.B2i32(rC == 0)|base.B2i32(f == 7) != 0 {
		goto aL
	}
	eM = eL
aM:
	rF = m.G1
	if rF == 0 {
		goto aN
	}
	kz = bv
	kA = c4
	kB = eM
	kC = bT
aO:
	eN = kz
	eO = kA
	aM = kB
	e = kC
g:
	rH = m.G1
	if rH == 0 {
		goto aP
	}
	hw = eN
	hx = eO
	hy = bS
	ag = aJ
	ak = aK
aQ:
	rL = m.G1
	if rL == 0 {
		goto aR
	}
	eQ = hw
	hA = hx
	eR = hy
	eS = aA
aS:
	rM = m.G1
	if base.B2i32(rM == 0)|base.B2i32(f == 8) != 0 {
		goto aT
	}
	eT = hA
aU:
	rP = m.G1
	rQ = m.G1
	if rQ != 0 {
		goto aV
	}
	eU = base.B2i32(eT == -1)
aW:
	if eU != 0 {
		goto aX
	}
	kJ = 1
aY:
	if kJ != 0 {
		goto aZ
	}
	lb = eU
	e4 = eT
	e5 = eR
	da = eS
a0:
	lc = lb
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s6 = m.G1
	if s6 != 0 {
		goto a2
	}
	e6 = c + 56
a3:
	s7 = m.G1
	if base.B2i32(s7 == 0)|base.B2i32(f == 13) != 0 {
		goto a4
	}
	e7 = e6
a5:
	ta = m.G1
	if ta == 0 {
		goto a6
	}
	le = e7
a7:
	tb = m.G1
	if tb == 0 {
		goto a8
	}
	a8 = le
	e8 = aB
a9:
	td = m.G1
	if base.B2i32(td == 0)|base.B2i32(f == 14) != 0 {
		goto ba
	}
	db = af
bb:
	tg = m.G1
	if tg == 0 {
		goto bc
	}
	lp = a8
	hJ = e4
	lq = e5
	a0 = e8
	hK = da
	a1 = db
bd:
	tm = m.G1
	if tm == 0 {
		goto be
	}
	e9 = lp
	fa = lq
bf:
	tn = m.G1
	if base.B2i32(tn == 0)|base.B2i32(f == 15) != 0 {
		goto bg
	}
	fb = hJ
bh:
	tq = m.G1
	if tq == 0 {
		goto bi
	}
	lr = fa
	ls = hK
bj:
	lt = e9
	aT = fb
	hM = lr
	ba = ap
	hN = aM
	bk = ls
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tr = m.G1
	if tr != 0 {
		goto bl
	}
	fc = c + 56
bm:
	ts = m.G1
	if base.B2i32(ts == 0)|base.B2i32(f == 16) != 0 {
		goto bn
	}
	dd = fc
bo:
	tv = m.G1
	if tv == 0 {
		goto bp
	}
	bW = dd
	fd = hM
	hO = hN
bq:
	ty = m.G1
	if ty == 0 {
		goto br
	}
	fe = fd
	ff = hO
bs:
	tz = m.G1
	if base.B2i32(tz == 0)|base.B2i32(f == 17) != 0 {
		goto bt
	}
	fg = bW
bu:
	tC = m.G1
	if tC == 0 {
		goto bv
	}
	bl = fg
	hP = fe
	bX = ff
bw:
	tE = m.G1
	if bk != 0 {
		goto bx
	}
	ly = 1
by:
	if ly != 0 {
		goto bz
	}
	bY = bk
bA:
	ub = m.G1
	if ub != 0 {
		goto bB
	}
	fi = base.B2i32(1073741823 < uint32(aT))
bC:
	uc = m.G1
	if fi|uc == 0 {
		goto bD
	}
	ud = m.G1
	if base.B2i32(ud == 0)|base.B2i32(f == 19) != 0 {
		goto bE
	}
	lR = aT
bF:
	lS = fi
	de = lR
bG:
	uJ = m.G1
	if uJ != 0 {
		goto bH
	}
	df = base.B2i32(1073741823 < uint32(bl))
bI:
	uK = m.G1
	if df|uK != 0 {
		goto bJ
	}
	l7 = 1
	fn = bl<<(uint(l7)%32) | l7
bK:
	vh = m.G1
	if base.B2i32(vh == 0)|base.B2i32(f == 21) != 0 {
		goto bL
	}
	l8 = fn
bM:
	l9 = l8
	hT = de
	ma = df
	fo = ba
	fp = bX
	fq = bY
bN:
	vk = m.G1
	if vk == 0 {
		goto bO
	}
	fr = l9
	fs = ma
bP:
	vl = m.G1
	if base.B2i32(vl == 0)|base.B2i32(f == 22) != 0 {
		goto bQ
	}
	dg = hT
bR:
	vo = m.G1
	if vo == 0 {
		goto bS
	}
	mc = fs
bT:
	vp = m.G1
	if vp != 0 {
		goto bU
	}
	md = 0
bV:
	b1 = fr
	bw = dg
	hU = mc
	b2 = fo
	bx = a0
	by = fp
	N = fq
	ft = a1
	O = md
n:
	vq = m.G1
	if vq == 0 {
		goto bW
	}
	hX = hU
	b3 = ag
bX:
	vu = m.G1
	if base.B2i32(vu == 0)|base.B2i32(f == 23) != 0 {
		goto bY
	}
bZ:
	wf = m.G1
	if wf == 0 {
		goto b0
	}
	b4 = aa
	fC = W
	fD = hX
	L = ft
	b5 = Y
	J = Z
b1:
	wj = m.G1
	if wj == 0 {
		goto b2
	}
	fE = fC
b3:
	wk = m.G1
	if base.B2i32(wk == 0)|base.B2i32(f == 24) != 0 {
		goto b4
	}
	dk = fD
b5:
	w0 = m.G1
	if w0 != 0 {
		goto b6
	}
	fL = base.B2i32(uint32(b4) < uint32(L))
b7:
	w1 = m.G1
	if w1 == 0 {
		goto b8
	}
	mK = fE
	mL = b2
	mM = by
	aC = S
	aD = T
	aE = V
b9:
	aq = K
	ah = P
	bc = b4
	aV = mK
	ih = fL
	dl = bw
	aw = dk
	al = mL
	ii = bx
	ax = mM
	dm = Q
	ai = b3
	ar = b5
	ay = R
	aN = U
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w2 = m.G1
	if base.B2i32(w2 == 0)|base.B2i32(f == 25) != 0 {
		goto cb
	}
	bn = ih
cc:
	w5 = m.G1
	if w5 != 0 {
		goto cd
	}
	fM = base.B2i32(bn <= 0)
ce:
	w6 = m.G1
	if w6 == 0 {
		goto cf
	}
	fN = fM
cg:
	w8 = m.G1
	if base.B2i32(w8 == 0)|base.B2i32(f == 26) != 0 {
		goto ch
	}
	as = fN
ci:
	xb = m.G1
	if xb == 0 {
		goto cj
	}
	fO = dl
	bB = dm
ck:
	xc = m.G1
	if bB != 0 {
		goto cl
	}
	mN = 1
cm:
	if mN != 0 {
		goto cn
	}
	aW = fO
co:
	xg = m.G1
	if xg == 0 {
		goto cp
	}
	aO = bc
	ij = bn
cq:
	xh = m.G1
	if xh == 0 {
		goto cr
	}
	fP = ij
cs:
	xk = m.G1
	if xk|fP != 0 {
		goto ct
	}
	m0 = 1
	fS = as<<(uint(m0)%32) | m0
cu:
	xR = m.G1
	if base.B2i32(xR == 0)|base.B2i32(f == 29) != 0 {
		goto cv
	}
	bo = fS
cw:
	yp = m.G1
	if yp == 0 {
		goto cx
	}
	ir = bB
cy:
	yr = m.G1
	if base.B2i32(yr == 0)|base.B2i32(f == 30) != 0 {
		goto cz
	}
	m9 = bo
cA:
	aX = m9
	fX = ir
h:
	yu = m.G1
	if yu == 0 {
		goto cB
	}
	f0 = as
	f1 = fX
	f2 = ay
cC:
	yx = m.G1
	if base.B2i32(yx == 0)|base.B2i32(f == 31) != 0 {
		goto cD
	}
	is = aW
cE:
	yA = m.G1
	if yA == 0 {
		goto cF
	}
	it = aO
	iu = aX
	iv = is
	iw = f0
	ix = f1
	iy = f2
cG:
	yB = m.G1
	if yB == 0 {
		goto cH
	}
	f3 = aq
	f4 = ah
cI:
	yE = m.G1
	if base.B2i32(yE == 0)|base.B2i32(f == 32) != 0 {
		goto cJ
	}
cK:
	yG = m.G1
	if yG == 0 {
		goto cL
	}
	dn = f3
	do = f4
	dp = it
	dq = iu
	dr = iv
	b7 = iw
	ds = ix
	dt = iy
d:
	yH = m.G1
	if yH == 0 {
		goto cM
	}
	nb = dq
	nc = ax
	nd = dt
cN:
	du = dn
	b8 = do
	bC = dp
	bD = aV
	bE = nb
	a2 = dr
	ne = b7
	dv = nc
	iz = ds
	b9 = nd
cO:
	yI = m.G1
	if yI == 0 {
		goto cP
	}
	f5 = ne
	f6 = iz
	dw = aN
cQ:
	yK = m.G1
	if yK == 0 {
		goto cR
	}
	f7 = aw
	f8 = f6
	iA = ar
cS:
	yL = m.G1
	if base.B2i32(yL == 0)|base.B2i32(f == 33) != 0 {
		goto cT
	}
	iB = al
cU:
	yO = m.G1
	if yO != 0 {
		goto cV
	}
	ni = iB + f5
cW:
	ca = ni
	iC = iB
	iD = f8
	iE = iA
cX:
	yP = m.G1
	if yP == 0 {
		goto cY
	}
	f9 = f5
cZ:
	yR = m.G1
	if base.B2i32(yR == 0)|base.B2i32(f == 34) != 0 {
		goto c0
	}
	nj = f9
c1:
	yU = m.G1
	if yU == 0 {
		goto c2
	}
	nr = bD
	ns = bE
	nt = ca
	nu = nj
	nv = ai
c3:
	ga = du
	gb = b8
	cb = bC
	gc = nr
	iJ = ns
	gd = a2
	ge = nt
	gf = iC
	gg = nu
	gh = dv
	gi = iD
	gj = nv
	gk = iE
	gl = b9
	gm = dw
o:
	yY = m.G1
	if yY == 0 {
		goto c4
	}
	nx = iJ
c5:
	aF = ga
	cc = gb
	ny = cb
	cd = gc
	nz = nx
	iK = gd
	bd = ge
	bp = gf
	iL = gg
	iM = gh
	ce = gi
	cf = gj
	cg = gk
	ch = gl
	ci = aC
	cj = aD
	ck = gm
	cl = aE
c6:
	yZ = m.G1
	if yZ == 0 {
		goto c7
	}
	cm = ny
	gn = nz
c8:
	y0 = m.G1
	if y0 == 0 {
		goto c9
	}
	gp = gn
	gq = iK
	gr = iL
	gs = iM
da:
	y3 = m.G1
	if y3 == 0 {
		goto db
	}
	gt = cm
	gu = gs
dc:
	y4 = m.G1
	if gu != 0 {
		goto dd
	}
	nD = 1
de:
	if nD != 0 {
		goto df
	}
	gv = gt
dg:
	y8 = m.G1
	if y8 == 0 {
		goto dh
	}
	nI = gv
	nJ = gq
di:
	nK = nI
	iO = nJ
	nL = gu
dj:
	zc = m.G1
	if zc == 0 {
		goto dk
	}
	nM = nK
dl:
	dx = nM
	dy = gp
	dz = iO
	dA = gr
	dB = nL
dm:
	zd = m.G1
	if zd == 0 {
		goto dn
	}
	nN = aF
	iP = cc
	iQ = dx
	iR = cd
	iS = dy
	iT = dz
	iU = bd
	gw = bp
	iV = dA
	iW = dB
	iX = ce
	iY = cf
	iZ = cg
	i0 = ch
	i1 = ci
	i2 = cj
	i3 = ck
	i4 = cl
do:
	zf = m.G1
	if zf == 0 {
		goto dp
	}
	gx = nN
	gy = iP
dq:
	zi = m.G1
	if base.B2i32(zi == 0)|base.B2i32(f == 36) != 0 {
		goto dr
	}
ds:
	zk = m.G1
	if zk == 0 {
		goto dt
	}
	ac = gx
	ad = gy
	be = iQ
	i5 = iR
	aj = iS
	dC = iT
	dD = iU
	bF = gw
	cn = iV
	bG = iW
	co = iX
	bH = iY
	bf = iZ
	bI = i0
	bJ = i1
	bK = i2
	bL = i3
	bM = i4
du:
	zl = m.G1
	if zl == 0 {
		goto dv
	}
	gF = i5
	dE = bf
dw:
	zn = m.G1
	if base.B2i32(zn == 0)|base.B2i32(f == 37) != 0 {
		goto dx
	}
	dF = dD
dy:
	z3 = m.G1
	if z3 != 0 {
		goto dz
	}
	gM = base.B2i32(uint32(be) < uint32(L))
dA:
	z4 = m.G1
	if z4 == 0 {
		goto dB
	}
	oi = gF
	oj = co
	an = bK
	aG = bL
	aH = bM
dC:
	am = be
	aY = oi
	dG = dC
	aP = dF
	gN = gM
	dH = cn
	cq = bG
	az = oj
	at = bH
	aI = dE
	jm = bI
	a3 = bJ
	a4 = I
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z5 = m.G1
	if base.B2i32(z5 == 0)|base.B2i32(f == 38) != 0 {
		goto dE
	}
	au = jm
dF:
	z8 = m.G1
	if z8 == 0 {
		goto dG
	}
	gO = gN
dH:
	Aa = m.G1
	if base.B2i32(Aa == 0)|base.B2i32(f == 39) != 0 {
		goto dI
	}
	av = dG
dJ:
	Ad = m.G1
	if Ad == 0 {
		goto dK
	}
	gP = gO
	gQ = dH
dL:
	Ae = m.G1
	if gP != 0 {
		goto dM
	}
	ok = 1
dN:
	if ok != 0 {
		goto dO
	}
	bh = gQ
dP:
	Ai = m.G1
	if Ai != 0 {
		goto dQ
	}
	jn = base.B2i32(255 < uint32(av))
dR:
	Aj = m.G1
	if Aj == 0 {
		goto dS
	}
	gR = jn
	gS = cq
dT:
	Al = m.G1
	if Al|gR != 0 {
		goto dU
	}
	oy = 1
	gV = av<<(uint(oy)%32) | oy
dV:
	AS = m.G1
	if base.B2i32(AS == 0)|base.B2i32(f == 42) != 0 {
		goto dW
	}
	bq = gV
dX:
	Bq = m.G1
	if Bq == 0 {
		goto dY
	}
	ju = gS
dZ:
	Bs = m.G1
	if base.B2i32(Bs == 0)|base.B2i32(f == 43) != 0 {
		goto d0
	}
	oI = bq
d1:
	dI = ju
	a5 = oI
e:
	Bv = m.G1
	if Bv == 0 {
		goto d2
	}
	jv = aY
	jw = dI
	jx = a3
d3:
	Bw = m.G1
	if base.B2i32(Bw == 0)|base.B2i32(f == 44) != 0 {
		goto d4
	}
	oK = bh
d5:
	Bz = m.G1
	if Bz != 0 {
		goto d6
	}
	oL = a5
	oM = 1
d7:
	bi = jv
	a9 = oL
	dJ = a5
	aQ = oK
	dK = jx
	br = oM
i:
	BA = m.G1
	if BA == 0 {
		goto d8
	}
	g0 = dJ
	g1 = dK
	cs = a4
d9:
	BB = m.G1
	if BB == 0 {
		goto ea
	}
	g2 = aP
	jy = aI
	g3 = g1
eb:
	BC = m.G1
	if base.B2i32(BC == 0)|base.B2i32(f == 45) != 0 {
		goto ec
	}
	jz = az
ed:
	BF = m.G1
	if BF != 0 {
		goto ee
	}
	oQ = g0 + jz
ef:
	ct = oQ
	g4 = jz
	g5 = jy
	g6 = g3
eg:
	BG = m.G1
	if BG == 0 {
		goto eh
	}
	g7 = g0
ei:
	BI = m.G1
	if base.B2i32(BI == 0)|base.B2i32(f == 46) != 0 {
		goto ej
	}
ek:
	BL = m.G1
	if BL == 0 {
		goto el
	}
	o0 = am
	o1 = bi
	o2 = ct
	o3 = g7
	o4 = br
	o5 = at
em:
	cu = o0
	dL = o1
	dM = a9
	bs = o2
	dN = o3
	dO = aQ
	dP = o4
	bO = g4
	dQ = o5
	dR = g5
	dS = au
	dT = g6
	dU = an
	dV = aG
	dW = aH
	dX = cs
en:
	BO = m.G1
	BP = m.G1
	if BP != 0 {
		goto eo
	}
	BQ = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	o6 = base.B2i32(BQ&32 == 0)
ep:
	if o6 != 0 {
		goto eq
	}
	o7 = 1
er:
	if o7 != 0 {
		goto es
	}
et:
	Ct = m.G1
	if Ct == 0 {
		goto eu
	}
ev:
	hb = ac
	pl = ad
	pm = cu
	pn = dL
	po = aj
	pp = dM
	pq = bs
	pr = dN
	ps = dO
	pt = dP
	pu = bO
	pv = dQ
	pw = dR
	px = dS
	py = dT
	pz = dU
	pA = dV
	pB = dW
	pC = dX
ew:
	Cv = m.G1
	if Cv == 0 {
		goto ex
	}
ey:
	cw = hb
	dY = pl
	dZ = pm
	d0 = pn
	d1 = po
	d2 = pp
	d3 = pq
	d4 = pr
	d5 = ps
	d6 = pt
	d7 = pu
	d8 = pv
	cx = pw
	d9 = px
	ea = py
	eb = pz
	ec = pA
	ed = pB
	ee = pC
f:
	Cx = m.G1
	if Cx == 0 {
		goto ez
	}
eA:
	bj = cw
	ef = dY
	eg = dZ
	cy = d0
	eh = d1
	ei = d2
	ej = d3
	ek = d4
	el = d5
	em = d6
	en = d7
	bP = d8
	eo = L
	ep = cx
	eq = d9
	er = ea
	es = eb
	et = ec
	eu = ed
	ev = ee
p:
	Cy = m.G1
	if Cy == 0 {
		goto eB
	}
eC:
	CA = m.G1
	if base.B2i32(CA == 0)|base.B2i32(f == 48) != 0 {
		goto eD
	}
	pN = ef
eE:
	Da = m.G1
	if Da != 0 {
		goto eF
	}
	pO = bj
eG:
	cz = bj
	bQ = pO
	cA = eg
	cB = cy
	cC = eh
	cD = ei
	cE = ej
	cF = ek
	cG = el
	cH = em
	cI = en
	cJ = bP
	cK = N
	cL = eo
	cM = d
	cN = ep
	cO = J
	cP = e
	cQ = O
	cR = eq
	cS = er
	cT = es
	cU = et
	cV = eu
	cW = ev
b:
	Db = m.G1
	if Db == 0 {
		goto eH
	}
	pP = cz
	pQ = bQ
	jO = cA
	jP = cB
	jQ = cC
	jR = cD
	jS = cE
	jT = cF
	jU = f
	jV = cG
	ey = c
	jW = cH
	hd = cI
	jX = cJ
	jY = cK
	jZ = cL
	he = cM
	j0 = cN
	j1 = cO
	j2 = cP
	j3 = cQ
	j4 = cR
	j5 = cS
	j6 = cT
	j7 = cU
	j8 = cV
	j9 = cW
eI:
	Dc = m.G1
	if Dc == 0 {
		goto eJ
	}
	hf = pP
	hg = pQ
eK:
	Df = m.G1
	if base.B2i32(Df == 0)|base.B2i32(jU == 49) != 0 {
		goto eL
	}
eM:
	Dh = m.G1
	if Dh == 0 {
		goto eN
	}
	pR = hf
	ka = hg
	pS = jO
	pT = jP
	pU = jQ
	pV = jR
	pW = jS
	pX = jT
	pY = jU
	pZ = jV
	hh = ey
	p0 = jW
	kb = hd
	p1 = jX
	p2 = jY
	p3 = jZ
	p4 = he
	p5 = j0
	p6 = j1
	p7 = j2
	p8 = j3
	p9 = j4
	qa = j5
	qb = j6
	qc = j7
	qd = j8
	qe = j9
eO:
	Di = m.G1
	if Di == 0 {
		goto eP
	}
	kc = pR
eQ:
	Dl = m.G1
	if base.B2i32(Dl == 0)|base.B2i32(pY == 50) != 0 {
		goto eR
	}
eS:
	Dn = m.G1
	if Dn == 0 {
		goto eT
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	qj = m.G2
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(qj))) = ql - 104
	qm = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(qm)))
	qn = *(*int32)(unsafe.Add(a, uint32(ab)))
	qo = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	qp = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	qq = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	qr = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	qs = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	qt = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	qu = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	qv = *(*int32)(unsafe.Add(a, uint32(ab)+36))
	qw = *(*int32)(unsafe.Add(a, uint32(ab)+40))
	qx = *(*int32)(unsafe.Add(a, uint32(ab)+44))
	qy = *(*int32)(unsafe.Add(a, uint32(ab)+48))
	qz = *(*int32)(unsafe.Add(a, uint32(ab)+52))
	qA = *(*int32)(unsafe.Add(a, uint32(ab)+56))
	qB = *(*int32)(unsafe.Add(a, uint32(ab)+60))
	qC = *(*int32)(unsafe.Add(a, uint32(ab)+64))
	qD = *(*int32)(unsafe.Add(a, uint32(ab)+68))
	qE = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	qF = *(*int32)(unsafe.Add(a, uint32(ab)+76))
	qG = *(*int32)(unsafe.Add(a, uint32(ab)+80))
	qH = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	qI = *(*int32)(unsafe.Add(a, uint32(ab)+88))
	qJ = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	qK = *(*int32)(unsafe.Add(a, uint32(ab)+96))
	qL = *(*int32)(unsafe.Add(a, uint32(ab)+100))
	qM = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	K = qn
	cX = qM
	cY = qo
	W = qp
	kd = qq
	ke = qr
	aZ = qs
	cZ = qt
	c0 = qv
	kf = qu
	aR = qw
	Q = qx
	aJ = qy
	aA = qD
	af = qC
	a6 = qB
	Y = qz
	Z = qA
	aS = qE
	aK = qF
	R = qH
	S = qG
	T = qI
	U = qJ
	V = qK
	I = qL
	goto N
a:
	Do = m.G2
	Dp = *(*int32)(unsafe.Add(a, uint32(Do)))
	*(*int32)(unsafe.Add(a, uint32(Dp))) = H
	Dq = m.G2
	Dr = m.G2
	Ds = *(*int32)(unsafe.Add(a, uint32(Dr)))
	*(*int32)(unsafe.Add(a, uint32(Dq))) = Ds + 4
	Dt = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(Dt)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = g
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(ae)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(ae)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(ae)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(ae)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(ae)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(ae)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(ae)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(ae)+56)) = y
	*(*int32)(unsafe.Add(a, uint32(ae)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(ae)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(ae)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(ae)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = A
	*(*int32)(unsafe.Add(a, uint32(ae)+80)) = C
	*(*int32)(unsafe.Add(a, uint32(ae)+84)) = B
	*(*int32)(unsafe.Add(a, uint32(ae)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(ae)+92)) = E
	*(*int32)(unsafe.Add(a, uint32(ae)+96)) = F
	*(*int32)(unsafe.Add(a, uint32(ae)+100)) = G
	Du = m.G2
	Dv = m.G2
	Dw = *(*int32)(unsafe.Add(a, uint32(Dv)))
	*(*int32)(unsafe.Add(a, uint32(Du))) = Dw + 104
	m.StepsLeft = b
	return 0
O:
	qO = m.G2
	qP = m.G2
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	*(*int32)(unsafe.Add(a, uint32(qO))) = qQ - 4
	qR = m.G2
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	f = qT
	goto P
Q:
	kg = m.G0
	ez = kg - 1136
	m.G0 = ez
	*(*int32)(unsafe.Add(a, uint32(ez)+1132)) = cX
	*(*int32)(unsafe.Add(a, uint32(ez)+1128)) = cY
	eA = base.B2i32(cX == 0)
	hj = kg
	bt = cX
	c = ez
	goto R
S:
	if eA != 0 {
		hk = eA
		goto q
	}
	kh = bt & 3
	if kh != 0 {
		hk = kh
		goto q
	}
	ki = *(*int32)(unsafe.Add(a, uint32(bt)))
	kj = base.B2i32(ki&31 == 5)
	if ki&31 == 5 {
		kl = kj
		ao = bt
		goto Y
	}
	hk = kj
q:
	hl = hk
	goto T
U:
	m.StepsLeft = b - 1
	qX = Fn6063(m, bt, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	qY = m.G1
	if qY == 1 {
		g = K
		h = hl
		i = cY
		j = W
		k = hj
		l = bt
		n = aZ
		o = cZ
		p = c0
		q = c
		r = aR
		s = Q
		t = aJ
		u = aA
		v = af
		w = a6
		x = Y
		y = Z
		z = aS
		A = aK
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 0
		goto a
	}
	hm = qX
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(c)+1132)) = hm
	goto X
Z:
	km = *(*int32)(unsafe.Add(a, uint32(c)+1128))
	eB = base.B2i32(km == 0)
	bu = km
	goto aa
ab:
	if eB != 0 {
		hn = eB
		goto r
	}
	kn = bu & 3
	if kn != 0 {
		hn = kn
		goto r
	}
	ko = *(*int32)(unsafe.Add(a, uint32(bu)))
	kp = base.B2i32(ko&31 == 5)
	if ko&31 == 5 {
		kr = kp
		aL = bu
		goto ah
	}
	hn = kp
r:
	ho = hn
	goto ac
ad:
	m.StepsLeft = b - 1
	q3 = Fn6063(m, bu, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	kq = 1
	q4 = m.G1
	if q4 == kq {
		g = K
		h = ho
		i = cY
		j = W
		k = bu
		l = ao
		n = aZ
		o = cZ
		p = c0
		q = c
		r = aR
		s = Q
		t = aJ
		u = aA
		v = af
		w = a6
		x = Y
		y = Z
		z = aS
		A = aK
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = kq
		goto a
	}
	hp = q3
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(c)+1128)) = hp
	goto ag
ai:
	q7 = *(*int32)(unsafe.Add(a, uint32(K+12)))
	eC = 2
	eD = base.B2i32(q7 == 0)
	goto aj
ak:
	if eD != 0 {
		cz = K
		bQ = eC
		cA = eD
		cB = W
		cC = aL
		cD = ao
		cE = aZ
		cF = cZ
		cG = c0
		cH = aR
		cI = Q
		cJ = aJ
		cK = aA
		cL = af
		cM = a6
		cN = Y
		cO = Z
		cP = aS
		cQ = aK
		cR = R
		cS = S
		cT = T
		cU = U
		cV = V
		cW = I
		goto b
	}
	eE = K + 16
	q9 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if q9&32 != 0 {
		goto eU
	}
	c1 = eE
eV:
	ks = base.B2i32(c1 == 0)
	if c1 == 0 {
		cz = K
		bQ = eC
		cA = eE
		cB = W
		cC = aL
		cD = ao
		cE = aZ
		cF = ks
		cG = c1
		cH = aR
		cI = Q
		cJ = aJ
		cK = aA
		cL = af
		cM = a6
		cN = Y
		cO = Z
		cP = aS
		cQ = aK
		cR = R
		cS = S
		cT = T
		cU = U
		cV = V
		cW = I
		goto b
	}
	rb = *(*int32)(unsafe.Add(a, uint32(aL+12)))
	eF = rb
	aa = eE
	c2 = ks
	c3 = c1
	goto al
eU:
	ra = *(*int32)(unsafe.Add(a, uint32(eE)))
	c1 = ra
	goto eV
am:
	if eF != 0 {
		eH = eF
		goto aq
	}
	eG = c + 1132
	goto an
ao:
	kt = 1
	m.StepsLeft = b - 1
	re = Fn7754(m, kt, eG, K)
	a = m.M
	b = m.StepsLeft
	rf = m.G1
	if rf == kt {
		g = K
		h = eG
		i = aa
		j = W
		k = aL
		l = ao
		n = aZ
		o = c2
		p = c3
		q = c
		r = aR
		s = Q
		t = aJ
		u = aA
		v = af
		w = a6
		x = Y
		y = Z
		z = aS
		A = aK
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 2
		goto a
	}
	hq = re
	goto ap
ar:
	m.StepsLeft = b - 1
	ri = Fn7571(m, K)
	a = m.M
	b = m.StepsLeft
	rj = m.G1
	if rj == 1 {
		g = K
		h = eH
		i = aa
		j = W
		k = aL
		l = ao
		n = aZ
		o = c2
		p = c3
		q = c
		r = aR
		s = Q
		t = aJ
		u = aA
		v = af
		w = a6
		x = Y
		y = Z
		z = aS
		A = aK
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 3
		goto a
	}
	ap = ri
	goto as
at:
	rl = *(*int32)(unsafe.Add(a, uint32(K)))
	aB = rl
	goto au
av:
	m.StepsLeft = b - 1
	rn = Fn3571(m, K, ao)
	a = m.M
	b = m.StepsLeft
	ro = m.G1
	if ro == 1 {
		g = K
		h = eH
		i = aa
		j = W
		k = aL
		l = ao
		n = aZ
		o = ap
		p = aB
		q = c
		r = aR
		s = Q
		t = aJ
		u = aA
		v = af
		w = a6
		x = Y
		y = Z
		z = aS
		A = aK
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 4
		goto a
	}
	d = rn
	goto aw
ax:
	bR = eH
	goto ay
az:
	m.StepsLeft = b - 1
	rr = Fn3571(m, K, aL)
	a = m.M
	b = m.StepsLeft
	rs = m.G1
	if rs == 1 {
		g = K
		h = bR
		i = aa
		j = W
		k = aL
		l = ao
		n = aZ
		o = ap
		p = aB
		q = c
		r = aR
		s = Q
		t = aJ
		u = aA
		v = af
		w = d
		x = Y
		y = Z
		z = aS
		A = aK
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 5
		goto a
	}
	hr = rr
	goto aA
aB:
	eI = hr
	goto aC
aD:
	ku = rt
	goto aE
aF:
	rv = m.G1
	if base.B2i32(rv == 0)|base.B2i32(f == 6) != 0 {
		goto eW
	}
	kv = bR
eX:
	P = kv
	goto aG
eW:
	m.StepsLeft = b - 1
	rw = Fn3571(m, ao, aL)
	a = m.M
	b = m.StepsLeft
	rx = m.G1
	if rx == 1 {
		g = K
		h = bR
		i = aa
		j = W
		k = aL
		l = ao
		n = eI
		o = ap
		p = aB
		q = c
		r = aR
		s = Q
		t = aJ
		u = aA
		v = af
		w = d
		x = Y
		y = Z
		z = aS
		A = aK
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 6
		goto a
	}
	kv = rw
	goto eX
aH:
	kw = ao + 16
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+1)))
	if rz&32 != 0 {
		goto eY
	}
	eJ = kw
eZ:
	hs = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = eJ
	kx = eJ + hs
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = kx
	bv = eJ
	c4 = hs
	bS = kx
	eK = base.B2i32(hs < 2)
	bT = 1
	goto aI
eY:
	rA = *(*int32)(unsafe.Add(a, uint32(kw)))
	eJ = rA
	goto eZ
aJ:
	if eK != 0 {
		eN = bv
		eO = c4
		aM = eK
		e = bT
		goto g
	}
	eL = c + 52
	goto aK
aL:
	m.StepsLeft = b - 1
	rD = Fn3579(m, bv, bS, eL, P)
	a = m.M
	b = m.StepsLeft
	rE = m.G1
	if rE == 1 {
		g = K
		h = P
		i = aa
		j = W
		k = bv
		l = c4
		n = bS
		o = ap
		p = aB
		q = c
		r = eL
		s = Q
		t = aJ
		u = aA
		v = af
		w = d
		x = Y
		y = Z
		z = bT
		A = aK
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 7
		goto a
	}
	eM = rD
	goto aM
aN:
	rG = base.B2i32(eM != 94)
	if eM != 94 {
		eN = bv
		eO = c4
		aM = rG
		e = bT
		goto g
	}
	ht = *(*int32)(unsafe.Add(a, uint32(c)+52))
	c5 = ht + bv
	ky = base.B2i32(uint32(bS) <= uint32(c5))
	if uint32(bS) <= uint32(c5) {
		eN = ky
		eO = c5
		aM = ht
		e = bT
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = c5
	kz = ky
	kA = c5
	kB = ht
	kC = 0
	goto aO
aP:
	hu = *(*int32)(unsafe.Add(a, uint32(c)+1128))
	kD = hu + 16
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(hu)+1)))
	kE = 0
	kF = base.B2i32(rI&32 == kE)
	if kF == kE {
		goto e0
	}
	eP = kD
e1:
	hv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = hv
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = hv
	qf = 0
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = qf
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = qf
	rK = *(*int32)(unsafe.Add(a, uint32(hu+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eP
	kG = rK + eP
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = kG
	hw = kG
	hx = eP
	hy = kF
	ag = aB & 3145728
	ak = hv
	goto aQ
e0:
	rJ = *(*int32)(unsafe.Add(a, uint32(kD)))
	eP = rJ
	goto e1
aR:
	if e != 0 {
		lp = hw
		hJ = hx
		lq = hy
		a0 = aB
		hK = aA
		a1 = af
		goto bd
	}
	hz = -1024
e2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = c + 96 + hz
	hi = 4294967297
	*(*int64)(unsafe.Add(a, uint32(c6+1048))) = hi
	*(*int64)(unsafe.Add(a, uint32(c6+1040))) = hi
	*(*int64)(unsafe.Add(a, uint32(c6+1032))) = hi
	kH = c6 + 1024
	*(*int64)(unsafe.Add(a, uint32(kH))) = hi
	kI = hz + 32
	if kI != 0 {
		hz = kI
		goto e2
	}
	eQ = c + 76
	hA = c6
	eR = kH
	eS = 0
	goto aS
aT:
	m.StepsLeft = b - 1
	rN = Fn7836(m, eQ, P)
	a = m.M
	b = m.StepsLeft
	rO = m.G1
	if rO == 1 {
		g = K
		h = P
		i = aa
		j = W
		k = eQ
		l = hA
		n = eR
		o = ap
		p = aB
		q = c
		r = aM
		s = Q
		t = ag
		u = eS
		v = af
		w = d
		x = Y
		y = Z
		z = e
		A = ak
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 8
		goto a
	}
	eT = rN
	goto aU
aV:
	eU = eQ
	goto aW
aX:
	kJ = rP
	goto aY
aZ:
	kK = eU
	a7 = eT
	c7 = eR
	bU = eS
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rR = m.G1
	if rR != 0 {
		goto e4
	}
	eV = base.B2i32(255 < uint32(a7))
e5:
	rS = m.G1
	if eV|rS == 0 {
		goto e6
	}
	rT = m.G1
	if bU != 0 {
		goto e7
	}
	kN = 1
e8:
	if kN != 0 {
		goto e9
	}
	c8 = bU
fa:
	sq = m.G1
	if sq != 0 {
		goto fb
	}
	eX = base.B2i32(1073741823 < uint32(a7))
fc:
	sr = m.G1
	if eX|sr == 0 {
		goto fd
	}
	ss = m.G1
	if base.B2i32(ss == 0)|base.B2i32(f == 10) != 0 {
		goto fe
	}
	k6 = a7
ff:
	hD = eX
	e0 = k6
fg:
	sY = m.G1
	if base.B2i32(sY == 0)|base.B2i32(f == 11) != 0 {
		goto fh
	}
	k7 = hD
fi:
	k8 = k7
	hE = e0
	e1 = c7
	e2 = c8
fj:
	s1 = m.G1
	if s1 != 0 {
		goto fk
	}
	e3 = c + 76
fl:
	s2 = m.G1
	if base.B2i32(s2 == 0)|base.B2i32(f == 12) != 0 {
		goto fm
	}
	c9 = hE
fn:
	s5 = m.G1
	if s5 == 0 {
		goto fo
	}
	la = e3
fp:
	lb = la
	e4 = c9
	e5 = e1
	da = e2
	goto a0
e4:
	eV = kK
	goto e5
e6:
	kL = a7 << 2
	kM = kL + (c + 96)
	*(*int32)(unsafe.Add(a, uint32(kM))) = -1
	k8 = kM
	hE = a7
	e1 = kL
	e2 = bU
	goto fj
e7:
	kN = rT
	goto e8
e9:
	rU = m.G1
	if base.B2i32(rU == 0)|base.B2i32(f == 9) != 0 {
		goto fq
	}
	kU = bU
fr:
	c8 = kU
	goto fa
fq:
	kO = 0
	rV = m.G1
	if rV == 2 {
		goto fs
	}
	kP = kO
ft:
	r2 = m.G1
	if r2 == 2 {
		goto fu
	}
	kQ = kO
fv:
	r9 = m.G1
	if r9 == 0 {
		goto fw
	}
	eW = kP
fx:
	sb = m.G1
	kR = 0
	if base.B2i32(sb == kR)|base.B2i32(kQ == kR) != 0 {
		goto fy
	}
	hB = eW
fz:
	se = m.G1
	if se == 0 {
		goto fA
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	sp = m.G1
	if sp == 1 {
		g = K
		h = P
		i = aa
		j = W
		k = eV
		l = a7
		n = c7
		o = ap
		p = aB
		q = c
		r = aM
		s = Q
		t = ag
		u = bU
		v = af
		w = d
		x = Y
		y = Z
		z = e
		A = ak
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 9
		goto a
	}
	kU = kT
	goto fr
fs:
	rW = m.G2
	rX = m.G2
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	*(*int32)(unsafe.Add(a, uint32(rW))) = rY - 4
	rZ = m.G2
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)))
	kP = r1
	goto ft
fB:
	sf = m.G2
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	*(*int32)(unsafe.Add(a, uint32(sg))) = 0
	sh = m.G2
	si = m.G2
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	kS = 4
	*(*int32)(unsafe.Add(a, uint32(sh))) = sj + kS
	sk = m.G2
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	*(*int32)(unsafe.Add(a, uint32(sl))) = eW
	sm = m.G2
	sn = m.G2
	so = *(*int32)(unsafe.Add(a, uint32(sn)))
	*(*int32)(unsafe.Add(a, uint32(sm))) = so + kS
	kT = 0
	goto s
fu:
	r3 = m.G2
	r4 = m.G2
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	*(*int32)(unsafe.Add(a, uint32(r3))) = r5 - 4
	r6 = m.G2
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	kQ = r8
	goto fv
fw:
	sa = *(*int32)(unsafe.Add(a, _consts[4]))
	eW = sa
	goto fx
fy:
	m.StepsLeft = b - 1
	sc = Fn4432(m, eW, 8, 40)
	a = m.M
	b = m.StepsLeft
	sd = m.G1
	if sd == 1 {
		goto fB
	}
	hB = sc
	goto fz
fA:
	*(*int64)(unsafe.Add(a, uint32(hB+12))) = 2
	kT = hB
	goto s
fb:
	eX = eV
	goto fc
fd:
	kV = 1
	kW = a7 << (uint(kV) % 32)
	hD = kW
	e0 = kW | kV
	goto fg
fe:
	kX = 0
	st = m.G1
	if st == 2 {
		goto fC
	}
	eY = a7
	kZ = kX
fD:
	sA = m.G1
	if sA == 2 {
		goto fE
	}
	k0 = kX
fF:
	sH = m.G1
	if sH == 0 {
		goto fG
	}
	eZ = kZ
fH:
	sJ = m.G1
	k1 = 0
	if base.B2i32(sJ == k1)|base.B2i32(k0 == k1) != 0 {
		goto fI
	}
	bV = eZ
fJ:
	sM = m.G1
	if sM == 0 {
		goto fK
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	sX = m.G1
	if sX == 1 {
		g = K
		h = P
		i = aa
		j = W
		k = eX
		l = a7
		n = c7
		o = ap
		p = aB
		q = c
		r = aM
		s = Q
		t = ag
		u = c8
		v = af
		w = d
		x = Y
		y = Z
		z = e
		A = ak
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 10
		goto a
	}
	k6 = k5
	goto ff
fC:
	su = m.G2
	sv = m.G2
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	*(*int32)(unsafe.Add(a, uint32(su))) = sw - 8
	sx = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(sx)))
	sy = *(*int32)(unsafe.Add(a, uint32(kY)))
	sz = *(*int32)(unsafe.Add(a, uint32(kY)+4))
	eY = sy
	kZ = sz
	goto fD
fL:
	sO = m.G2
	sP = *(*int32)(unsafe.Add(a, uint32(sO)))
	*(*int32)(unsafe.Add(a, uint32(sP))) = 0
	sQ = m.G2
	sR = m.G2
	sS = *(*int32)(unsafe.Add(a, uint32(sR)))
	*(*int32)(unsafe.Add(a, uint32(sQ))) = sS + 4
	sT = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(sT)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = eY
	*(*int32)(unsafe.Add(a, uint32(k4)+4)) = eZ
	sU = m.G2
	sV = m.G2
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	*(*int32)(unsafe.Add(a, uint32(sU))) = sW + 8
	k5 = 0
	goto t
fE:
	sB = m.G2
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	*(*int32)(unsafe.Add(a, uint32(sB))) = sD - 4
	sE = m.G2
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	sG = *(*int32)(unsafe.Add(a, uint32(sF)))
	k0 = sG
	goto fF
fG:
	sI = *(*int32)(unsafe.Add(a, _consts[48]))
	eZ = sI
	goto fH
fI:
	hC = 1
	m.StepsLeft = b - 1
	sK = Fn3221(m, eZ, hC, hC)
	a = m.M
	b = m.StepsLeft
	sL = m.G1
	if sL == hC {
		goto fL
	}
	bV = sK
	goto fJ
fK:
	k2 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if k2&16384 != 0 {
		goto fM
	}
	sN = *(*int32)(unsafe.Add(a, uint32(bV+16)))
	*(*int32)(unsafe.Add(a, uint32(sN))) = eY
	k3 = 1
fN:
	*(*int32)(unsafe.Add(a, uint32(bV+12))) = k3
	k5 = bV
	goto t
fM:
	*(*int32)(unsafe.Add(a, uint32(bV))) = k2&-16744449 | 32768
	k3 = eY
	goto fN
fh:
	m.StepsLeft = b - 1
	sZ = Fn4744(m, c8, e0, 6)
	a = m.M
	b = m.StepsLeft
	s0 = m.G1
	if s0 == 1 {
		g = K
		h = P
		i = aa
		j = W
		k = hD
		l = e0
		n = c7
		o = ap
		p = aB
		q = c
		r = aM
		s = Q
		t = ag
		u = c8
		v = af
		w = d
		x = Y
		y = Z
		z = e
		A = ak
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 11
		goto a
	}
	k7 = sZ
	goto fi
fk:
	e3 = k8
	goto fl
fm:
	m.StepsLeft = b - 1
	s3 = Fn7836(m, e3, P)
	a = m.M
	b = m.StepsLeft
	s4 = m.G1
	if s4 == 1 {
		g = K
		h = P
		i = aa
		j = W
		k = e3
		l = hE
		n = e1
		o = ap
		p = aB
		q = c
		r = aM
		s = Q
		t = ag
		u = e2
		v = af
		w = d
		x = Y
		y = Z
		z = e
		A = ak
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 12
		goto a
	}
	c9 = s3
	goto fn
fo:
	k9 = base.B2i32(c9 != -1)
	if c9 != -1 {
		kK = k9
		a7 = c9
		c7 = e1
		bU = e2
		goto e3
	}
	la = k9
	goto fp
a2:
	e6 = lc
	goto a3
a4:
	m.StepsLeft = b - 1
	s8 = Fn7836(m, e6, P)
	a = m.M
	b = m.StepsLeft
	s9 = m.G1
	if s9 == 1 {
		g = K
		h = P
		i = aa
		j = W
		k = e6
		l = e4
		n = e5
		o = ap
		p = aB
		q = c
		r = aM
		s = Q
		t = ag
		u = da
		v = af
		w = d
		x = Y
		y = Z
		z = e
		A = ak
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 13
		goto a
	}
	e7 = s8
	goto a5
a6:
	ld = base.B2i32(e7 != -1)
	if e7 != -1 {
		lc = ld
		goto a1
	}
	le = ld
	goto a7
a8:
	tc = *(*int32)(unsafe.Add(a, uint32(c)+60))
	a8 = tc
	e8 = 0
	goto a9
ba:
	m.StepsLeft = b - 1
	te = Fn3581(m, a8, P)
	a = m.M
	b = m.StepsLeft
	tf = m.G1
	if tf == 1 {
		g = K
		h = P
		i = aa
		j = W
		k = a8
		l = e4
		n = e5
		o = ap
		p = e8
		q = c
		r = aM
		s = Q
		t = ag
		u = da
		v = af
		w = d
		x = Y
		y = Z
		z = e
		A = ak
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 14
		goto a
	}
	db = te
	goto bb
bc:
	hF = e8
fO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lf = -1
	dc = hF + (c + 96)
	th = *(*int32)(unsafe.Add(a, uint32(dc)))
	if th == lf {
		goto fP
	}
	lg = a8
fQ:
	*(*int32)(unsafe.Add(a, uint32(dc))) = lg
	lh = -1
	li = dc + 4
	ti = *(*int32)(unsafe.Add(a, uint32(li)))
	if ti == lh {
		goto fR
	}
	lj = a8
fS:
	*(*int32)(unsafe.Add(a, uint32(li))) = lj
	lk = -1
	ll = dc + 8
	tj = *(*int32)(unsafe.Add(a, uint32(ll)))
	if tj == lk {
		goto fT
	}
	hG = a8
fU:
	*(*int32)(unsafe.Add(a, uint32(ll))) = hG
	lm = -1
	hH = dc + 12
	tk = *(*int32)(unsafe.Add(a, uint32(hH)))
	if tk == lm {
		goto fV
	}
	ln = a8
fW:
	*(*int32)(unsafe.Add(a, uint32(hH))) = ln
	hI = hF + 16
	if hI != 1024 {
		hF = hI
		goto fO
	}
	tl = base.B2i32(db == 1)
	if db == 1 {
		goto fX
	}
	lo = 0
fY:
	b1 = a8
	bw = hH
	hU = tl
	b2 = lo
	bx = hI
	by = hG
	N = da
	ft = db
	O = a8
	goto n
fP:
	lg = lf
	goto fQ
fR:
	lj = lh
	goto fS
fT:
	hG = lk
	goto fU
fV:
	ln = lm
	goto fW
fX:
	lo = ap
	goto fY
be:
	base.MemoryFill(m, c+96, int32(255), int32(1024))
	e9 = -1
	fa = c + 76
	goto bf
bg:
	m.StepsLeft = b - 1
	to = Fn7836(m, fa, P)
	a = m.M
	b = m.StepsLeft
	tp = m.G1
	if tp == 1 {
		g = K
		h = P
		i = aa
		j = W
		k = e9
		l = hJ
		n = fa
		o = ap
		p = a0
		q = c
		r = aM
		s = Q
		t = ag
		u = hK
		v = a1
		w = d
		x = Y
		y = Z
		z = e
		A = ak
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 15
		goto a
	}
	fb = to
	goto bh
bi:
	hL = base.B2i32(fb != -1)
	if hL != 0 {
		lr = hL
		ls = 0
		goto bj
	}
	b1 = e9
	bw = fb
	hU = hL
	b2 = ap
	bx = a0
	by = aM
	N = 0
	ft = a1
	O = ak
	goto n
bl:
	fc = lt
	goto bm
bn:
	m.StepsLeft = b - 1
	tt = Fn7836(m, fc, P)
	a = m.M
	b = m.StepsLeft
	tu = m.G1
	if tu == 1 {
		g = K
		h = P
		i = aa
		j = W
		k = fc
		l = aT
		n = hM
		o = ba
		p = a0
		q = c
		r = hN
		s = Q
		t = ag
		u = bk
		v = a1
		w = d
		x = Y
		y = Z
		z = e
		A = ak
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 16
		goto a
	}
	dd = tt
	goto bo
bp:
	tw = *(*int32)(unsafe.Add(a, uint32(c)+60))
	tx = base.B2i32(dd == -1)
	if dd == -1 {
		goto fZ
	}
	lu = dd
f0:
	bW = lu
	fd = base.B2i32(255 < uint32(aT))
	hO = tx
	goto bq
fZ:
	lu = tw
	goto f0
br:
	if fd != 0 {
		bl = bW
		hP = fd
		bX = hO
		goto bw
	}
	lv = aT << 2
	lw = lv + (c + 96)
	*(*int32)(unsafe.Add(a, uint32(lw))) = bW
	fe = lw
	ff = lv
	goto bs
bt:
	m.StepsLeft = b - 1
	tA = Fn3581(m, bW, P)
	a = m.M
	b = m.StepsLeft
	tB = m.G1
	if tB == 1 {
		g = K
		h = P
		i = aa
		j = W
		k = bW
		l = aT
		n = fe
		o = ba
		p = a0
		q = c
		r = ff
		s = Q
		t = ag
		u = bk
		v = a1
		w = d
		x = Y
		y = Z
		z = e
		A = ak
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 17
		goto a
	}
	fg = tA
	goto bu
bv:
	tD = base.B2i32(fg == 1)
	if fg == 1 {
		goto f1
	}
	lx = 0
f2:
	l9 = tD
	hT = aT
	ma = fe
	fo = lx
	fp = ff
	fq = bk
	goto bN
f1:
	lx = ba
	goto f2
bx:
	ly = tE
	goto by
bz:
	tF = m.G1
	if base.B2i32(tF == 0)|base.B2i32(f == 18) != 0 {
		goto f3
	}
	lF = bk
f4:
	bY = lF
	goto bA
f3:
	lz = 0
	tG = m.G1
	if tG == 2 {
		goto f5
	}
	lA = lz
f6:
	tN = m.G1
	if tN == 2 {
		goto f7
	}
	lB = lz
f8:
	tU = m.G1
	if tU == 0 {
		goto f9
	}
	fh = lA
ga:
	tW = m.G1
	lC = 0
	if base.B2i32(tW == lC)|base.B2i32(lB == lC) != 0 {
		goto gb
	}
	hQ = fh
gc:
	tZ = m.G1
	if tZ == 0 {
		goto gd
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ua = m.G1
	if ua == 1 {
		g = K
		h = P
		i = aa
		j = W
		k = bl
		l = aT
		n = hP
		o = ba
		p = a0
		q = c
		r = bX
		s = Q
		t = ag
		u = bk
		v = a1
		w = d
		x = Y
		y = Z
		z = e
		A = ak
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 18
		goto a
	}
	lF = lE
	goto f4
f5:
	tH = m.G2
	tI = m.G2
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	*(*int32)(unsafe.Add(a, uint32(tH))) = tJ - 4
	tK = m.G2
	tL = *(*int32)(unsafe.Add(a, uint32(tK)))
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	lA = tM
	goto f6
ge:
	t0 = m.G2
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)))
	*(*int32)(unsafe.Add(a, uint32(t1))) = 0
	t2 = m.G2
	t3 = m.G2
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)))
	lD = 4
	*(*int32)(unsafe.Add(a, uint32(t2))) = t4 + lD
	t5 = m.G2
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)))
	*(*int32)(unsafe.Add(a, uint32(t6))) = fh
	t7 = m.G2
	t8 = m.G2
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	*(*int32)(unsafe.Add(a, uint32(t7))) = t9 + lD
	lE = 0
	goto u
f7:
	tO = m.G2
	tP = m.G2
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)))
	*(*int32)(unsafe.Add(a, uint32(tO))) = tQ - 4
	tR = m.G2
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	tT = *(*int32)(unsafe.Add(a, uint32(tS)))
	lB = tT
	goto f8
f9:
	tV = *(*int32)(unsafe.Add(a, _consts[4]))
	fh = tV
	goto ga
gb:
	m.StepsLeft = b - 1
	tX = Fn4432(m, fh, 8, 40)
	a = m.M
	b = m.StepsLeft
	tY = m.G1
	if tY == 1 {
		goto ge
	}
	hQ = tX
	goto gc
gd:
	*(*int64)(unsafe.Add(a, uint32(hQ+12))) = 2
	lE = hQ
	goto u
bB:
	fi = hP
	goto bC
bD:
	lG = 1
	lH = aT << (uint(lG) % 32)
	lS = lH
	de = lH | lG
	goto bG
bE:
	lI = 0
	ue = m.G1
	if ue == 2 {
		goto gf
	}
	fj = aT
	lK = lI
gg:
	ul = m.G1
	if ul == 2 {
		goto gh
	}
	lL = lI
gi:
	us = m.G1
	if us == 0 {
		goto gj
	}
	fk = lK
gk:
	uu = m.G1
	lM = 0
	if base.B2i32(uu == lM)|base.B2i32(lL == lM) != 0 {
		goto gl
	}
	bZ = fk
gm:
	ux = m.G1
	if ux == 0 {
		goto gn
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	uI = m.G1
	if uI == 1 {
		g = K
		h = P
		i = aa
		j = W
		k = bl
		l = aT
		n = fi
		o = ba
		p = a0
		q = c
		r = bX
		s = Q
		t = ag
		u = bY
		v = a1
		w = d
		x = Y
		y = Z
		z = e
		A = ak
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 19
		goto a
	}
	lR = lQ
	goto bF
gf:
	uf = m.G2
	ug = m.G2
	uh = *(*int32)(unsafe.Add(a, uint32(ug)))
	*(*int32)(unsafe.Add(a, uint32(uf))) = uh - 8
	ui = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(ui)))
	uj = *(*int32)(unsafe.Add(a, uint32(lJ)))
	uk = *(*int32)(unsafe.Add(a, uint32(lJ)+4))
	fj = uj
	lK = uk
	goto gg
gp:
	uz = m.G2
	uA = *(*int32)(unsafe.Add(a, uint32(uz)))
	*(*int32)(unsafe.Add(a, uint32(uA))) = 0
	uB = m.G2
	uC = m.G2
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	*(*int32)(unsafe.Add(a, uint32(uB))) = uD + 4
	uE = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(uE)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = fj
	*(*int32)(unsafe.Add(a, uint32(lP)+4)) = fk
	uF = m.G2
	uG = m.G2
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	*(*int32)(unsafe.Add(a, uint32(uF))) = uH + 8
	lQ = 0
	goto v
gh:
	um = m.G2
	un = m.G2
	uo = *(*int32)(unsafe.Add(a, uint32(un)))
	*(*int32)(unsafe.Add(a, uint32(um))) = uo - 4
	up = m.G2
	uq = *(*int32)(unsafe.Add(a, uint32(up)))
	ur = *(*int32)(unsafe.Add(a, uint32(uq)))
	lL = ur
	goto gi
gj:
	ut = *(*int32)(unsafe.Add(a, _consts[48]))
	fk = ut
	goto gk
gl:
	hR = 1
	m.StepsLeft = b - 1
	uv = Fn3221(m, fk, hR, hR)
	a = m.M
	b = m.StepsLeft
	uw = m.G1
	if uw == hR {
		goto gp
	}
	bZ = uv
	goto gm
gn:
	lN = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if lN&16384 != 0 {
		goto gq
	}
	uy = *(*int32)(unsafe.Add(a, uint32(bZ+16)))
	*(*int32)(unsafe.Add(a, uint32(uy))) = fj
	lO = 1
gr:
	*(*int32)(unsafe.Add(a, uint32(bZ+12))) = lO
	lQ = bZ
	goto v
gq:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = lN&-16744449 | 32768
	lO = fj
	goto gr
bH:
	df = lS
	goto bI
bJ:
	uL = m.G1
	if base.B2i32(uL == 0)|base.B2i32(f == 20) != 0 {
		goto gs
	}
	l6 = bl
gt:
	fn = l6
	goto bK
gs:
	lT = 0
	uM = m.G1
	if uM == 2 {
		goto gu
	}
	fl = bl
	lV = lT
gv:
	uT = m.G1
	if uT == 2 {
		goto gw
	}
	lW = lT
gx:
	u0 = m.G1
	if u0 == 0 {
		goto gy
	}
	fm = lV
gz:
	u2 = m.G1
	lX = 0
	if base.B2i32(u2 == lX)|base.B2i32(lW == lX) != 0 {
		goto gA
	}
	b0 = fm
gB:
	u5 = m.G1
	if u5 == 0 {
		goto gC
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	vg = m.G1
	if vg == 1 {
		g = K
		h = P
		i = aa
		j = W
		k = bl
		l = de
		n = df
		o = ba
		p = a0
		q = c
		r = bX
		s = Q
		t = ag
		u = bY
		v = a1
		w = d
		x = Y
		y = Z
		z = e
		A = ak
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 20
		goto a
	}
	l6 = l5
	goto gt
gu:
	uN = m.G2
	uO = m.G2
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	*(*int32)(unsafe.Add(a, uint32(uN))) = uP - 8
	uQ = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(uQ)))
	uR = *(*int32)(unsafe.Add(a, uint32(lU)))
	uS = *(*int32)(unsafe.Add(a, uint32(lU)+4))
	fl = uR
	lV = uS
	goto gv
gD:
	u7 = m.G2
	u8 = *(*int32)(unsafe.Add(a, uint32(u7)))
	*(*int32)(unsafe.Add(a, uint32(u8))) = 0
	u9 = m.G2
	va = m.G2
	vb = *(*int32)(unsafe.Add(a, uint32(va)))
	*(*int32)(unsafe.Add(a, uint32(u9))) = vb + 4
	vc = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(vc)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = fl
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = fm
	vd = m.G2
	ve = m.G2
	vf = *(*int32)(unsafe.Add(a, uint32(ve)))
	*(*int32)(unsafe.Add(a, uint32(vd))) = vf + 8
	l5 = 0
	goto w
gw:
	uU = m.G2
	uV = m.G2
	uW = *(*int32)(unsafe.Add(a, uint32(uV)))
	*(*int32)(unsafe.Add(a, uint32(uU))) = uW - 4
	uX = m.G2
	uY = *(*int32)(unsafe.Add(a, uint32(uX)))
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)))
	lW = uZ
	goto gx
gy:
	u1 = *(*int32)(unsafe.Add(a, _consts[48]))
	fm = u1
	goto gz
gA:
	hS = 1
	m.StepsLeft = b - 1
	u3 = Fn3221(m, fm, hS, hS)
	a = m.M
	b = m.StepsLeft
	u4 = m.G1
	if u4 == hS {
		goto gD
	}
	b0 = u3
	goto gB
gC:
	lY = *(*int32)(unsafe.Add(a, uint32(b0)))
	if lY&16384 != 0 {
		goto gE
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(b0+16)))
	*(*int32)(unsafe.Add(a, uint32(u6))) = fl
	lZ = 1
gF:
	*(*int32)(unsafe.Add(a, uint32(b0+12))) = lZ
	l5 = b0
	goto w
gE:
	*(*int32)(unsafe.Add(a, uint32(b0))) = lY&-16744449 | 32768
	lZ = fl
	goto gF
bL:
	m.StepsLeft = b - 1
	vi = Fn4744(m, bY, de, fn)
	a = m.M
	b = m.StepsLeft
	vj = m.G1
	if vj == 1 {
		g = K
		h = P
		i = aa
		j = W
		k = fn
		l = de
		n = df
		o = ba
		p = a0
		q = c
		r = bX
		s = Q
		t = ag
		u = bY
		v = a1
		w = d
		x = Y
		y = Z
		z = e
		A = ak
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 21
		goto a
	}
	l8 = vi
	goto bM
bO:
	fr = -1
	fs = c + 76
	goto bP
bQ:
	m.StepsLeft = b - 1
	vm = Fn7836(m, fs, P)
	a = m.M
	b = m.StepsLeft
	vn = m.G1
	if vn == 1 {
		g = K
		h = P
		i = aa
		j = W
		k = fr
		l = hT
		n = fs
		o = fo
		p = a0
		q = c
		r = fp
		s = Q
		t = ag
		u = fq
		v = a1
		w = d
		x = Y
		y = Z
		z = e
		A = ak
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 22
		goto a
	}
	dg = vm
	goto bR
bS:
	mb = base.B2i32(dg != -1)
	if dg != -1 {
		lt = fr
		aT = dg
		hM = mb
		ba = fo
		hN = fp
		bk = fq
		goto bk
	}
	mc = mb
	goto bT
bU:
	md = ak
	goto bV
bW:
	vr = base.B2i32(ag != 2097152)
	if ag != 2097152 {
		hV = vr
		hW = ag
		goto x
	}
	me = *(*int32)(unsafe.Add(a, uint32(d+12)))
	vs = base.B2i32(me != 1)
	if me != 1 {
		hV = vs
		hW = 2097152
		goto x
	}
	vt = int32(*(*uint8)(unsafe.Add(a, uint32(d+71))))
	mf = vt & 1
	if mf != 0 {
		goto gG
	}
	mg = 1048576
gH:
	hV = mf
	hW = mg
x:
	hX = hV
	b3 = hW
	goto bX
gG:
	mg = 2097152
	goto gH
bY:
	dh = 0
	vv = m.G1
	if vv == 2 {
		goto gI
	}
	aU = K
	mh = dh
	mi = dh
	hY = dh
	hZ = dh
gJ:
	vF = m.G1
	if vF == 2 {
		goto gK
	}
	fu = dh
gL:
	vM = m.G1
	if vM == 0 {
		goto gM
	}
	fv = mh
	fw = mi
gN:
	vN = m.G1
	if fw != 0 {
		goto gO
	}
	mk = 1
gP:
	if mk == 0 {
		bz = fv
		goto c
	}
	vO = m.G1
	ml = 0
	if base.B2i32(vO == ml)|base.B2i32(fu == ml) != 0 {
		goto gQ
	}
gR:
	vQ = m.G1
	if vQ == 0 {
		goto gS
	}
	fx = fv
	h0 = fw
	fy = hY
	fz = hZ
gT:
	vS = m.G1
	if vS == 0 {
		goto gU
	}
	fA = fx
	fB = h0
gV:
	vT = m.G1
	if fB != 0 {
		goto gW
	}
	mo = 1
gX:
	if mo != 0 {
		goto gY
	}
	h1 = fA
gZ:
	vX = m.G1
	if vX == 0 {
		goto g0
	}
	ms = h1
	mt = fB
g1:
	h2 = ms
	h3 = mt
g2:
	v0 = m.G1
	if base.B2i32(v0 == 0)|base.B2i32(fu == 2) != 0 {
		goto g3
	}
g4:
	v2 = m.G1
	if v2 == 0 {
		goto g5
	}
	mu = h2
g6:
	bz = mu
c:
	v4 = m.G1
	mv = 3145728
	if base.B2i32(v4 == 0)&base.B2i32(bz&mv == mv) != 0 {
		goto g7
	}
y:
	we = m.G1
	if we == 1 {
		g = K
		h = P
		i = aa
		j = W
		k = b1
		l = bw
		n = hX
		o = b2
		p = bx
		q = c
		r = by
		s = Q
		t = b3
		u = N
		v = ft
		w = d
		x = Y
		y = Z
		z = e
		A = O
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 23
		goto a
	}
	goto bZ
gI:
	vw = m.G2
	vx = m.G2
	vy = *(*int32)(unsafe.Add(a, uint32(vx)))
	*(*int32)(unsafe.Add(a, uint32(vw))) = vy - 20
	vz = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(vz)))
	vA = *(*int32)(unsafe.Add(a, uint32(di)))
	vB = *(*int32)(unsafe.Add(a, uint32(di)+8))
	vC = *(*int32)(unsafe.Add(a, uint32(di)+12))
	vD = *(*int32)(unsafe.Add(a, uint32(di)+16))
	vE = *(*int32)(unsafe.Add(a, uint32(di)+4))
	aU = vA
	mh = vE
	mi = vB
	hY = vD
	hZ = vC
	goto gJ
j:
	v5 = m.G2
	v6 = *(*int32)(unsafe.Add(a, uint32(v5)))
	*(*int32)(unsafe.Add(a, uint32(v6))) = h8
	v7 = m.G2
	v8 = m.G2
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	*(*int32)(unsafe.Add(a, uint32(v7))) = v9 + 4
	wa = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(wa)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = aU
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = h4
	*(*int32)(unsafe.Add(a, uint32(dj)+8)) = h5
	*(*int32)(unsafe.Add(a, uint32(dj)+12)) = h7
	*(*int32)(unsafe.Add(a, uint32(dj)+16)) = h6
	wb = m.G2
	wc = m.G2
	wd = *(*int32)(unsafe.Add(a, uint32(wc)))
	*(*int32)(unsafe.Add(a, uint32(wb))) = wd + 20
	goto y
gK:
	vG = m.G2
	vH = m.G2
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	*(*int32)(unsafe.Add(a, uint32(vG))) = vI - 4
	vJ = m.G2
	vK = *(*int32)(unsafe.Add(a, uint32(vJ)))
	vL = *(*int32)(unsafe.Add(a, uint32(vK)))
	fu = vL
	goto gL
gM:
	mj = *(*int32)(unsafe.Add(a, uint32(aU)))
	fv = mj
	fw = base.B2i32(mj&1074288640 == 0)
	goto gN
gO:
	mk = vN
	goto gP
gQ:
	m.StepsLeft = b - 1
	Fn7500(m, aU)
	a = m.M
	b = m.StepsLeft
	vP = m.G1
	if vP == 1 {
		h4 = fv
		h5 = fw
		h6 = hY
		h7 = hZ
		h8 = 0
		goto j
	}
	goto gR
gS:
	bm = *(*int32)(unsafe.Add(a, uint32(aU)))
	if bm&8192 == 0 {
		bz = bm
		goto c
	}
	if aU == 0 {
		bz = bm
		goto c
	}
	if aU&3 != 0 {
		bz = bm
		goto c
	}
	if bm&1073745920 == 0 {
		bz = bm
		goto c
	}
	vR = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	fx = bm
	h0 = 1
	fy = base.B2i32(uint32(bm&532676608) < 12582912)
	fz = vR
	goto gT
gU:
	if fy != 0 {
		h2 = fx
		h3 = h0
		goto g2
	}
	mm = 127
	mn = int32(uint32(fx)>>22) & mm
	fA = mn
	fB = base.B2i32(mn != mm)
	goto gV
gW:
	mo = vT
	goto gX
gY:
	vU = m.G1
	if base.B2i32(vU == 0)|base.B2i32(fu == 1) != 0 {
		goto g8
	}
	mq = fA
g9:
	h1 = mq
	goto gZ
g8:
	m.StepsLeft = b - 1
	vV = Fn3537(m, aU)
	a = m.M
	b = m.StepsLeft
	mp = 1
	vW = m.G1
	if vW == mp {
		h4 = fA
		h5 = fB
		h6 = fy
		h7 = fz
		h8 = mp
		goto j
	}
	mq = vV
	goto g9
g0:
	m.StepsLeft = b - 1
	vY = Fn3544(m, h1)
	a = m.M
	b = m.StepsLeft
	mr = vY + 12
	vZ = *(*int32)(unsafe.Add(a, uint32(mr)))
	ms = mr
	mt = vZ
	goto g1
g3:
	m.StepsLeft = b - 1
	Fn7490(m, aU, fz, 0, h3)
	a = m.M
	b = m.StepsLeft
	v1 = m.G1
	if v1 == 1 {
		h4 = h2
		h5 = h3
		h6 = fy
		h7 = fz
		h8 = 2
		goto j
	}
	goto g4
g5:
	v3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	mu = v3
	goto g6
g7:
	*(*int32)(unsafe.Add(a, uint32(aU))) = bz & -3145729
	goto y
b0:
	wg = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if wg&32 != 0 {
		goto ha
	}
	h9 = aa
hb:
	mw = 12
	mx = *(*int32)(unsafe.Add(a, uint32(K+mw)))
	my = P + mw
	wi = *(*int32)(unsafe.Add(a, uint32(my)))
	b4 = h9
	fC = base.B2i32(W == 0)
	fD = my
	L = mx + h9
	b5 = mx
	J = wi
	goto b1
ha:
	wh = *(*int32)(unsafe.Add(a, uint32(aa)))
	h9 = wh
	goto hb
b2:
	if fC != 0 {
		ac = K
		ad = P
		be = b4
		i5 = fC
		aj = b1
		dC = bw
		dD = fD
		bF = b2
		cn = bx
		bG = by
		co = Q
		bH = b3
		bf = b5
		bI = R
		bJ = S
		bK = T
		bL = U
		bM = V
		goto du
	}
	fE = 0
	goto b3
b4:
	fF = 0
	wl = m.G1
	if wl == 2 {
		goto hc
	}
	bA = b5
	mz = fF
	mA = fF
	mB = fF
hd:
	wu = m.G1
	if wu == 2 {
		goto he
	}
	fH = fF
hf:
	wB = m.G1
	if wB == 0 {
		goto hg
	}
	ia = mz
	bb = mA
	qg = 0
hh:
	wE = m.G1
	if wE == 0 {
		goto hi
	}
	ib = mB
hj:
	wG = m.G1
	mF = 0
	if base.B2i32(wG == mF)|base.B2i32(fH == mF) != 0 {
		goto hk
	}
hl:
	wI = m.G1
	if wI == 0 {
		goto hm
	}
	fJ = ib
hn:
	wJ = m.G1
	if base.B2i32(wJ == 0)|base.B2i32(fH == 1) != 0 {
		goto ho
	}
	ic = bA
hp:
	wM = m.G1
	if wM == 0 {
		goto hq
	}
	mH = ic
	mI = fJ
hr:
	wN = m.G1
	if base.B2i32(wN == 0)|base.B2i32(fH == 2) != 0 {
		goto hs
	}
ht:
	wP = m.G1
	if wP == 0 {
		goto hu
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	wZ = m.G1
	if wZ == 1 {
		g = K
		h = P
		i = b4
		j = fE
		k = b1
		l = bw
		n = fD
		o = b2
		p = bx
		q = c
		r = by
		s = Q
		t = b3
		u = N
		v = L
		w = d
		x = b5
		y = J
		z = e
		A = O
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 24
		goto a
	}
	dk = mJ
	goto b5
hc:
	wm = m.G2
	wn = m.G2
	wo = *(*int32)(unsafe.Add(a, uint32(wn)))
	*(*int32)(unsafe.Add(a, uint32(wm))) = wo - 16
	wp = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(wp)))
	wq = *(*int32)(unsafe.Add(a, uint32(fG)))
	wr = *(*int32)(unsafe.Add(a, uint32(fG)+4))
	ws = *(*int32)(unsafe.Add(a, uint32(fG)+8))
	wt = *(*int32)(unsafe.Add(a, uint32(fG)+12))
	bA = wq
	mz = wt
	mA = wr
	mB = ws
	goto hd
k:
	wQ = m.G2
	wR = *(*int32)(unsafe.Add(a, uint32(wQ)))
	*(*int32)(unsafe.Add(a, uint32(wR))) = ig
	wS = m.G2
	wT = m.G2
	wU = *(*int32)(unsafe.Add(a, uint32(wT)))
	*(*int32)(unsafe.Add(a, uint32(wS))) = wU + 4
	wV = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(wV)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = id
	*(*int32)(unsafe.Add(a, uint32(fK)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(fK)+8)) = ie
	*(*int32)(unsafe.Add(a, uint32(fK)+12)) = ia
	wW = m.G2
	wX = m.G2
	wY = *(*int32)(unsafe.Add(a, uint32(wX)))
	*(*int32)(unsafe.Add(a, uint32(wW))) = wY + 16
	mJ = 0
	goto z
he:
	wv = m.G2
	ww = m.G2
	wx = *(*int32)(unsafe.Add(a, uint32(ww)))
	*(*int32)(unsafe.Add(a, uint32(wv))) = wx - 4
	wy = m.G2
	wz = *(*int32)(unsafe.Add(a, uint32(wy)))
	wA = *(*int32)(unsafe.Add(a, uint32(wz)))
	fH = wA
	goto hf
hg:
	wC = m.G0
	mC = wC - 32
	m.G0 = mC
	wD = *(*int32)(unsafe.Add(a, _consts[25]))
	ia = wD
	bb = mC
	qg = base.I64_extend_i32_u(bA)
	goto hh
hi:
	mD = base.I32_wrap_i64(qg)
	fI = J + mD
	if uint32(mD) <= uint32(fI) {
		fJ = fI
		goto hn
	}
	m.StepsLeft = b - 1
	wF = Fn4419(m)
	a = m.M
	b = m.StepsLeft
	if wF != 0 {
		mH = bA
		mI = fI
		goto hr
	}
	*(*int32)(unsafe.Add(a, uint32(bb+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = J
	mE = 1
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = mE
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(bb))) = mE
	ib = fI
	goto hj
hk:
	m.StepsLeft = b - 1
	Fn4420(m, ia, 16890515, bb)
	a = m.M
	b = m.StepsLeft
	wH = m.G1
	if wH == 1 {
		id = bA
		ie = ib
		ig = 0
		goto k
	}
	goto hl
hm:
	base.Wasm_trap_unreachable()
	for {
	}
ho:
	m.StepsLeft = b - 1
	wK = Fn4561(m, fJ)
	a = m.M
	b = m.StepsLeft
	mG = 1
	wL = m.G1
	if wL == mG {
		id = bA
		ie = fJ
		ig = mG
		goto k
	}
	ic = wK
	goto hp
hq:
	m.G0 = bb + 32
	mJ = ic
	goto z
hs:
	m.StepsLeft = b - 1
	Fn4421(m)
	a = m.M
	b = m.StepsLeft
	wO = m.G1
	if wO == 1 {
		id = mH
		ie = mI
		ig = 2
		goto k
	}
	goto ht
hu:
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	fL = b1
	goto b7
b8:
	if fL != 0 {
		mK = 0
		mL = dk
		mM = -1
		aC = d + 20
		aD = P + 28
		aE = base.B2i32(P == d)
		goto b9
	}
	aF = K
	cc = P
	ny = b4
	cd = fE
	nz = fL
	iK = bw
	bd = dk
	bp = dk
	iL = bx
	iM = by
	ce = Q
	cf = b3
	cg = b5
	ch = R
	ci = S
	cj = T
	ck = U
	cl = V
	goto c6
cb:
	m.StepsLeft = b - 1
	w3 = Fn3578(m, bc, L, d)
	a = m.M
	b = m.StepsLeft
	w4 = m.G1
	if w4 == 1 {
		g = aq
		h = ah
		i = bc
		j = aV
		k = ih
		l = dl
		n = aw
		o = al
		p = ii
		q = c
		r = ax
		s = dm
		t = ai
		u = N
		v = L
		w = d
		x = ar
		y = J
		z = e
		A = O
		B = ay
		C = aC
		D = aD
		E = aN
		F = aE
		G = I
		H = 25
		goto a
	}
	bn = w3
	goto cc
cd:
	fM = ii
	goto ce
cf:
	if fM != 0 {
		it = bc
		iu = bn
		iv = dl
		iw = fM
		ix = dm
		iy = ay
		goto cG
	}
	w7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	fN = w7
	goto cg
ch:
	m.StepsLeft = b - 1
	w9 = m.T0[fN].(func(*base.Module, int32, int32, int32) int32)(m, bc, L, d)
	a = m.M
	b = m.StepsLeft
	xa = m.G1
	if xa == 1 {
		g = aq
		h = ah
		i = bc
		j = aV
		k = bn
		l = dl
		n = aw
		o = al
		p = fN
		q = c
		r = ax
		s = dm
		t = ai
		u = N
		v = L
		w = d
		x = ar
		y = J
		z = e
		A = O
		B = ay
		C = aC
		D = aD
		E = aN
		F = aE
		G = I
		H = 26
		goto a
	}
	as = w9
	goto ci
cj:
	fO = bn
	bB = base.B2i32(ah == d)
	goto ck
cl:
	mN = xc
	goto cm
cn:
	xd = m.G1
	if base.B2i32(xd == 0)|base.B2i32(f == 27) != 0 {
		goto hv
	}
	mO = fO
hw:
	aW = mO
	goto co
hv:
	m.StepsLeft = b - 1
	xe = Fn3581(m, as, ah)
	a = m.M
	b = m.StepsLeft
	xf = m.G1
	if xf == 1 {
		g = aq
		h = ah
		i = bc
		j = aV
		k = bn
		l = fO
		n = aw
		o = al
		p = as
		q = c
		r = ax
		s = bB
		t = ai
		u = N
		v = L
		w = d
		x = ar
		y = J
		z = e
		A = O
		B = ay
		C = aC
		D = aD
		E = aN
		F = aE
		G = I
		H = 27
		goto a
	}
	mO = xe
	goto hw
cp:
	aO = bc + bn
	ij = base.B2i32(255 < uint32(as))
	goto cq
cr:
	if ij == 0 {
		goto hx
	}
	xj = base.B2i32(N == 0)
	if N == 0 {
		dn = aq
		do = ah
		dp = aO
		dq = xj
		dr = aW
		b7 = as
		ds = bB
		dt = ay
		goto d
	}
	fP = base.B2i32(1073741823 < uint32(as))
	goto cs
hx:
	mP = as << 2
	xi = *(*int32)(unsafe.Add(a, uint32(mP+(c+96))))
	aX = xi
	fX = mP
	goto h
ct:
	xl = m.G1
	if base.B2i32(xl == 0)|base.B2i32(f == 28) != 0 {
		goto hy
	}
	mZ = fP
hz:
	fS = mZ
	goto cu
hy:
	mQ = 0
	xm = m.G1
	if xm == 2 {
		goto hA
	}
	fQ = as
	mS = mQ
hB:
	xt = m.G1
	if xt == 2 {
		goto hC
	}
	mT = mQ
hD:
	xA = m.G1
	if xA == 0 {
		goto hE
	}
	fR = mS
hF:
	xC = m.G1
	mU = 0
	if base.B2i32(xC == mU)|base.B2i32(mT == mU) != 0 {
		goto hG
	}
	b6 = fR
hH:
	xF = m.G1
	if xF == 0 {
		goto hI
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	xQ = m.G1
	if xQ == 1 {
		g = aq
		h = ah
		i = aO
		j = aV
		k = fP
		l = aW
		n = aw
		o = al
		p = as
		q = c
		r = ax
		s = bB
		t = ai
		u = N
		v = L
		w = d
		x = ar
		y = J
		z = e
		A = O
		B = ay
		C = aC
		D = aD
		E = aN
		F = aE
		G = I
		H = 28
		goto a
	}
	mZ = mY
	goto hz
hA:
	xn = m.G2
	xo = m.G2
	xp = *(*int32)(unsafe.Add(a, uint32(xo)))
	*(*int32)(unsafe.Add(a, uint32(xn))) = xp - 8
	xq = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(xq)))
	xr = *(*int32)(unsafe.Add(a, uint32(mR)))
	xs = *(*int32)(unsafe.Add(a, uint32(mR)+4))
	fQ = xr
	mS = xs
	goto hB
hJ:
	xH = m.G2
	xI = *(*int32)(unsafe.Add(a, uint32(xH)))
	*(*int32)(unsafe.Add(a, uint32(xI))) = 0
	xJ = m.G2
	xK = m.G2
	xL = *(*int32)(unsafe.Add(a, uint32(xK)))
	*(*int32)(unsafe.Add(a, uint32(xJ))) = xL + 4
	xM = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(xM)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = fQ
	*(*int32)(unsafe.Add(a, uint32(mX)+4)) = fR
	xN = m.G2
	xO = m.G2
	xP = *(*int32)(unsafe.Add(a, uint32(xO)))
	*(*int32)(unsafe.Add(a, uint32(xN))) = xP + 8
	mY = 0
	goto A
hC:
	xu = m.G2
	xv = m.G2
	xw = *(*int32)(unsafe.Add(a, uint32(xv)))
	*(*int32)(unsafe.Add(a, uint32(xu))) = xw - 4
	xx = m.G2
	xy = *(*int32)(unsafe.Add(a, uint32(xx)))
	xz = *(*int32)(unsafe.Add(a, uint32(xy)))
	mT = xz
	goto hD
hE:
	xB = *(*int32)(unsafe.Add(a, _consts[48]))
	fR = xB
	goto hF
hG:
	ik = 1
	m.StepsLeft = b - 1
	xD = Fn3221(m, fR, ik, ik)
	a = m.M
	b = m.StepsLeft
	xE = m.G1
	if xE == ik {
		goto hJ
	}
	b6 = xD
	goto hH
hI:
	mV = *(*int32)(unsafe.Add(a, uint32(b6)))
	if mV&16384 != 0 {
		goto hK
	}
	xG = *(*int32)(unsafe.Add(a, uint32(b6+16)))
	*(*int32)(unsafe.Add(a, uint32(xG))) = fQ
	mW = 1
hL:
	*(*int32)(unsafe.Add(a, uint32(b6+12))) = mW
	mY = b6
	goto A
hK:
	*(*int32)(unsafe.Add(a, uint32(b6))) = mV&-16744449 | 32768
	mW = fQ
	goto hL
cv:
	il = 0
	xS = m.G1
	if xS == 2 {
		goto hM
	}
	im = N
	fU = fS
	m1 = il
	m2 = il
hN:
	x1 = m.G1
	if x1 == 2 {
		goto hO
	}
	m3 = il
hP:
	x8 = m.G1
	if x8 == 0 {
		goto hQ
	}
	io = m1
	fV = m2
hR:
	ya = m.G1
	m4 = 0
	if base.B2i32(ya == m4)|base.B2i32(m3 == m4) != 0 {
		goto hS
	}
	m5 = fU
hT:
	yd = m.G1
	if yd == 0 {
		goto hU
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	yo = m.G1
	if yo == 1 {
		g = aq
		h = ah
		i = aO
		j = aV
		k = fS
		l = aW
		n = aw
		o = al
		p = as
		q = c
		r = ax
		s = bB
		t = ai
		u = N
		v = L
		w = d
		x = ar
		y = J
		z = e
		A = O
		B = ay
		C = aC
		D = aD
		E = aN
		F = aE
		G = I
		H = 29
		goto a
	}
	bo = m7
	goto cw
hM:
	xT = m.G2
	xU = m.G2
	xV = *(*int32)(unsafe.Add(a, uint32(xU)))
	*(*int32)(unsafe.Add(a, uint32(xT))) = xV - 16
	xW = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(xW)))
	xX = *(*int32)(unsafe.Add(a, uint32(fT)))
	xY = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	xZ = *(*int32)(unsafe.Add(a, uint32(fT)+8))
	x0 = *(*int32)(unsafe.Add(a, uint32(fT)+12))
	im = xX
	fU = xY
	m1 = x0
	m2 = xZ
	goto hN
hV:
	yf = m.G2
	yg = *(*int32)(unsafe.Add(a, uint32(yf)))
	*(*int32)(unsafe.Add(a, uint32(yg))) = 0
	yh = m.G2
	yi = m.G2
	yj = *(*int32)(unsafe.Add(a, uint32(yi)))
	*(*int32)(unsafe.Add(a, uint32(yh))) = yj + 4
	yk = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(yk)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = im
	*(*int32)(unsafe.Add(a, uint32(fW)+4)) = fU
	*(*int32)(unsafe.Add(a, uint32(fW)+8)) = fV
	*(*int32)(unsafe.Add(a, uint32(fW)+12)) = io
	yl = m.G2
	ym = m.G2
	yn = *(*int32)(unsafe.Add(a, uint32(ym)))
	*(*int32)(unsafe.Add(a, uint32(yl))) = yn + 16
	m7 = 0
	goto B
hO:
	x2 = m.G2
	x3 = m.G2
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)))
	*(*int32)(unsafe.Add(a, uint32(x2))) = x4 - 4
	x5 = m.G2
	x6 = *(*int32)(unsafe.Add(a, uint32(x5)))
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)))
	m3 = x7
	goto hP
hQ:
	x9 = m.G0
	in = x9 - 16
	m.G0 = in
	io = in + 12
	fV = in
	goto hR
hS:
	m.StepsLeft = b - 1
	yb = Fn4728(m, im, fU, io)
	a = m.M
	b = m.StepsLeft
	yc = m.G1
	if yc == 1 {
		goto hV
	}
	m5 = yb
	goto hT
hU:
	ye = *(*int32)(unsafe.Add(a, uint32(fV)+12))
	m.G0 = fV + 16
	if m5 != 0 {
		goto hW
	}
	m6 = 2
hX:
	m7 = m6
	goto B
hW:
	m6 = ye
	goto hX
cx:
	ip = base.B2i32(bo != 2)
	if ip == 0 {
		goto hY
	}
	yq = base.B2i32(e == 0)
	if e == 0 {
		dn = aq
		do = ah
		dp = aO
		dq = bo
		dr = aW
		b7 = as
		ds = yq
		dt = ay
		goto d
	}
	m8 = 0
	iq = base.B2i32(bo&1 == m8)
	if iq == m8 {
		goto hZ
	}
	ir = iq
	goto cy
hY:
	if e != 0 {
		dn = aq
		do = ah
		dp = aO
		dq = O
		dr = aW
		b7 = as
		ds = ip
		dt = ay
		goto d
	}
	aX = O
	fX = ip
	goto h
hZ:
	aX = bo >> 1
	fX = iq
	goto h
cz:
	m.StepsLeft = b - 1
	ys = Fn5870(m, bo)
	a = m.M
	b = m.StepsLeft
	yt = m.G1
	if yt == 1 {
		g = aq
		h = ah
		i = aO
		j = aV
		k = bo
		l = aW
		n = aw
		o = al
		p = as
		q = c
		r = ax
		s = ir
		t = ai
		u = N
		v = L
		w = d
		x = ar
		y = J
		z = e
		A = O
		B = ay
		C = aC
		D = aD
		E = aN
		F = aE
		G = I
		H = 30
		goto a
	}
	m9 = ys
	goto cA
cB:
	fY = base.B2i32(aX == -1)
	if aX == -1 {
		dn = aq
		do = ah
		dp = aO
		dq = aX
		dr = aW
		b7 = as
		ds = fY
		dt = ay
		goto d
	}
	fZ = base.B2i32(aX != ax)
	if fZ != 0 {
		f0 = fZ
		f1 = fY
		f2 = 1
		goto cC
	}
	yv = base.B2i32(ai != 1048576)
	if ai != 1048576 {
		ga = aq
		gb = ah
		cb = aO
		gc = aV
		iJ = yv
		gd = aW
		ge = aw
		gf = al
		gg = fZ
		gh = ax
		gi = fY
		gj = ai
		gk = ar
		gl = ay
		gm = aN
		goto o
	}
	yw = base.B2i32(127 < uint32(ax))
	if 127 < uint32(ax) {
		goto h0
	}
	na = 1048576
h1:
	ga = aq
	gb = ah
	cb = aO
	gc = aV
	iJ = yw
	gd = aW
	ge = aw
	gf = al
	gg = fZ
	gh = ax
	gi = fY
	gj = na
	gk = ar
	gl = ay
	gm = aN
	goto o
h0:
	na = 2097152
	goto h1
cD:
	m.StepsLeft = b - 1
	yy = Fn3581(m, aX, ah)
	a = m.M
	b = m.StepsLeft
	yz = m.G1
	if yz == 1 {
		g = aq
		h = ah
		i = aO
		j = aV
		k = aX
		l = aW
		n = aw
		o = al
		p = f0
		q = c
		r = ax
		s = f1
		t = ai
		u = N
		v = L
		w = d
		x = ar
		y = J
		z = e
		A = O
		B = f2
		C = aC
		D = aD
		E = aN
		F = aE
		G = I
		H = 31
		goto a
	}
	is = yy
	goto cE
cF:
	du = aq
	b8 = ah
	bC = aO
	bD = 1
	bE = aX
	a2 = is
	ne = f0
	dv = aX
	iz = f1
	b9 = f2
	goto cO
cH:
	m.StepsLeft = b - 1
	Fn4584(m, al)
	a = m.M
	b = m.StepsLeft
	yC = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = yC
	yD = *(*int32)(unsafe.Add(a, _consts[25]))
	f3 = yD
	f4 = c + 48
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn3962(m, f3, 16813564, f4)
	a = m.M
	b = m.StepsLeft
	yF = m.G1
	if yF == 1 {
		g = f3
		h = f4
		i = it
		j = aV
		k = iu
		l = iv
		n = aw
		o = al
		p = iw
		q = c
		r = ax
		s = ix
		t = ai
		u = N
		v = L
		w = d
		x = ar
		y = J
		z = e
		A = O
		B = iy
		C = aC
		D = aD
		E = aN
		F = aE
		G = I
		H = 32
		goto a
	}
	goto cK
cL:
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	nb = b7
	nc = -1
	nd = aE
	goto cN
cP:
	yJ = base.B2i32(a2 <= 0)
	if a2 <= 0 {
		nN = du
		iP = b8
		iQ = bC
		iR = bD
		iS = bE
		iT = a2
		iU = aw
		gw = al
		iV = yJ
		iW = dv
		iX = iz
		iY = ai
		iZ = ar
		i0 = b9
		i1 = aC
		i2 = aD
		i3 = aN
		i4 = aE
		goto do
	}
	nf = aw - al
	ng = nf + a2
	f5 = nf
	f6 = ng
	dw = base.B2i32(ng <= ar)
	goto cQ
cR:
	if dw != 0 {
		ca = aw
		iC = al
		iD = f6
		iE = ar
		goto cX
	}
	nh = L - bC + f6
	f7 = ar + J
	f8 = J + nh
	iA = nh
	goto cS
cT:
	m.StepsLeft = b - 1
	yM = Fn4579(m, al, f8, f7)
	a = m.M
	b = m.StepsLeft
	yN = m.G1
	if yN == 1 {
		g = du
		h = b8
		i = bC
		j = bD
		k = bE
		l = a2
		n = f7
		o = al
		p = f5
		q = c
		r = dv
		s = f8
		t = ai
		u = N
		v = L
		w = d
		x = iA
		y = J
		z = e
		A = O
		B = b9
		C = aC
		D = aD
		E = dw
		F = aE
		G = I
		H = 33
		goto a
	}
	iB = yM
	goto cU
cV:
	ni = f7
	goto cW
cY:
	yQ = *(*int32)(unsafe.Add(a, uint32(aD)))
	f9 = yQ
	goto cZ
c0:
	m.StepsLeft = b - 1
	yS = m.T0[f9].(func(*base.Module, int32, int32, int32) int32)(m, bE, ca, b8)
	a = m.M
	b = m.StepsLeft
	yT = m.G1
	if yT == 1 {
		g = du
		h = b8
		i = bC
		j = bD
		k = bE
		l = a2
		n = ca
		o = iC
		p = f9
		q = c
		r = dv
		s = iD
		t = ai
		u = N
		v = L
		w = d
		x = iE
		y = J
		z = e
		A = O
		B = b9
		C = aC
		D = aD
		E = dw
		F = aE
		G = I
		H = 34
		goto a
	}
	nj = yS
	goto c1
c2:
	if b9 == 0 {
		goto h2
	}
	np = bD
h3:
	if 127 < uint32(bE) {
		goto h4
	}
	iI = 1048576
h5:
	yX = base.B2i32(ai == 1048576)
	if ai == 1048576 {
		goto h6
	}
	nq = ai
h7:
	nr = np
	ns = iI
	nt = a2 + ca
	nu = yX
	nv = nq
	goto c3
h2:
	if a2 != 0 {
		goto h8
	}
h9:
	nn = 0
ia:
	if nn != 0 {
		goto ib
	}
	no = bD
ic:
	np = no
	goto h3
h8:
	iF = bC
	iG = ca
	nk = a2
id:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yV = int32(*(*uint8)(unsafe.Add(a, uint32(iF))))
	yW = int32(*(*uint8)(unsafe.Add(a, uint32(iG))))
	nl = yV - yW
	if nl != 0 {
		nn = nl
		goto ia
	}
	iH = 1
	nm = nk - iH
	if nm != 0 {
		iF = iF + iH
		iG = iG + iH
		nk = nm
		goto id
	}
	goto h9
ib:
	no = 1
	goto ic
h4:
	iI = 2097152
	goto h5
h6:
	nq = iI
	goto h7
c4:
	nw = base.B2i32(uint32(cb) < uint32(L))
	if uint32(cb) < uint32(L) {
		aq = ga
		ah = gb
		bc = cb
		aV = gc
		ih = nw
		dl = gd
		aw = ge
		al = gf
		ii = gg
		ax = gh
		dm = gi
		ai = gj
		ar = gk
		ay = gl
		aN = gm
		goto ca
	}
	nx = nw
	goto c5
c7:
	nA = *(*int32)(unsafe.Add(a, uint32(aF)))
	cm = nA
	gn = base.B2i32(nA&8192 == 0)
	goto c8
c9:
	if gn != 0 {
		dx = cm
		dy = gn
		dz = iK
		dA = iL
		dB = iM
		goto dm
	}
	y1 = *(*int32)(unsafe.Add(a, uint32(aF+16)))
	y2 = *(*int32)(unsafe.Add(a, uint32(aF+20)))
	gp = y2
	gq = 1
	gr = y1
	gs = base.B2i32(uint32(cm&532676608) < 12582912)
	goto da
db:
	if gs != 0 {
		nK = cm
		iO = gq
		nL = gs
		goto dj
	}
	nB = 127
	nC = int32(uint32(cm)>>22) & nB
	gt = nC
	gu = base.B2i32(nC != nB)
	goto dc
dd:
	nD = y4
	goto de
df:
	y5 = m.G1
	if base.B2i32(y5 == 0)|base.B2i32(f == 35) != 0 {
		goto ie
	}
	nE = gt
ig:
	gv = nE
	goto dg
ie:
	m.StepsLeft = b - 1
	y6 = Fn3537(m, aF)
	a = m.M
	b = m.StepsLeft
	y7 = m.G1
	if y7 == 1 {
		g = aF
		h = cc
		i = gt
		j = cd
		k = gp
		l = gq
		n = bd
		o = bp
		p = gr
		q = c
		r = gu
		s = ce
		t = cf
		u = N
		v = L
		w = d
		x = cg
		y = J
		z = e
		A = O
		B = ch
		C = ci
		D = cj
		E = ck
		F = cl
		G = I
		H = 35
		goto a
	}
	nE = y6
	goto ig
dh:
	nF = 0
	if gv < nF {
		iN = nF
		goto C
	}
	nG = gv & 16777215
	y9 = *(*int32)(unsafe.Add(a, _consts[26]))
	if y9 <= nG {
		iN = 0
		goto C
	}
	za = *(*int32)(unsafe.Add(a, uint32(nG<<4)+uint32(_consts[39])))
	iN = za
C:
	nH = iN + 12
	zb = *(*int32)(unsafe.Add(a, uint32(nH)))
	nI = nH
	nJ = zb
	goto di
dk:
	m.StepsLeft = b - 1
	Fn4584(m, gr)
	a = m.M
	b = m.StepsLeft
	nM = gp + iO
	goto dl
dn:
	ze = 0
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(ze)
	if J < 2 {
		goto D
	}
	if J == 0 {
		goto D
	}
	base.MemoryFill(m, bd, int32(0), J)
D:
	*(*int32)(unsafe.Add(a, uint32(aF+12))) = bd - bp
	*(*int32)(unsafe.Add(a, uint32(aF+16))) = bp
	if aF == 0 {
		cw = aF
		dY = cc
		dZ = dx
		d0 = cd
		d1 = dy
		d2 = dz
		d3 = bd
		d4 = bp
		d5 = dA
		d6 = dB
		d7 = ce
		d8 = cf
		cx = cg
		d9 = ch
		ea = ci
		eb = cj
		ec = ck
		ed = cl
		ee = I
		goto f
	}
	if aF&3 == 0 {
		hb = aF
		pl = cc
		pm = dx
		pn = cd
		po = dy
		pp = dz
		pq = bd
		pr = bp
		ps = dA
		pt = dB
		pu = ce
		pv = cf
		pw = cg
		px = ch
		py = ci
		pz = cj
		pA = ck
		pB = cl
		pC = I
		goto ew
	}
	cw = aF
	dY = cc
	dZ = dx
	d0 = cd
	d1 = dy
	d2 = dz
	d3 = bd
	d4 = bp
	d5 = dA
	d6 = dB
	d7 = ce
	d8 = cf
	cx = cg
	d9 = ch
	ea = ci
	eb = cj
	ec = ck
	ed = cl
	ee = I
	goto f
dp:
	m.StepsLeft = b - 1
	Fn4584(m, gw)
	a = m.M
	b = m.StepsLeft
	zg = *(*int32)(unsafe.Add(a, uint32(iP+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = zg
	zh = *(*int32)(unsafe.Add(a, _consts[25]))
	gx = zh
	gy = c + 32
	goto dq
dr:
	m.StepsLeft = b - 1
	Fn3962(m, gx, 16813540, gy)
	a = m.M
	b = m.StepsLeft
	zj = m.G1
	if zj == 1 {
		g = gx
		h = gy
		i = iQ
		j = iR
		k = iS
		l = iT
		n = iU
		o = gw
		p = iV
		q = c
		r = iW
		s = iX
		t = iY
		u = N
		v = L
		w = d
		x = iZ
		y = J
		z = e
		A = O
		B = i0
		C = i1
		D = i2
		E = i3
		F = i4
		G = I
		H = 36
		goto a
	}
	goto ds
dt:
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	zm = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	if zm != 1 {
		goto ih
	}
ii:
	if uint32(L) <= uint32(be) {
		goto ij
	}
	nO = 0
	if bf != 1 {
		goto ik
	}
	gE = be
	nZ = nO
	n0 = dD
	n1 = cn
	jc = bH
	n2 = L
il:
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(gE))))
	jd = *(*int32)(unsafe.Add(a, uint32(c+96+n3<<2)))
	if jd != -1 {
		goto im
	}
	n4 = nZ
	jf = n3
in:
	if 127 < uint32(jf) {
		goto io
	}
	n5 = 1048576
ip:
	if jc == 1048576 {
		goto iq
	}
	n6 = jc
ir:
	bj = ac
	ef = ad
	eg = gE
	cy = n4
	eh = jd
	ei = jf
	ej = n0
	ek = bF
	el = n1
	em = bG
	en = co
	bP = n6
	eo = n2
	ep = bf
	eq = bI
	er = bJ
	es = bK
	et = bL
	eu = bM
	ev = I
	goto p
E:
	gF = 0
	dE = base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(bf), float64(1.2)))
	goto dw
ih:
	if bF == 0 {
		goto E
	}
	if N != 0 {
		goto E
	}
	goto ii
ij:
	cz = ac
	bQ = 2
	cA = be
	cB = i5
	cC = aj
	cD = dC
	cE = dD
	cF = bF
	cG = cn
	cH = bG
	cI = co
	cJ = bH
	cK = N
	cL = L
	cM = d
	cN = bf
	cO = J
	cP = e
	cQ = O
	cR = bI
	cS = bJ
	cT = bK
	cU = bL
	cV = bM
	cW = I
	goto b
ik:
	i6 = bf & 1
	cp = be
	nP = nO
	nQ = bf & -2
	i7 = bH
is:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	nS = *(*int32)(unsafe.Add(a, uint32(c+96+nR<<2)))
	if nS != -1 {
		goto it
	}
	nT = nP
	nU = nR
iu:
	if 127 < uint32(nU) {
		goto iv
	}
	nV = 1048576
iw:
	if i7 == 1048576 {
		goto ix
	}
	gz = i7
iy:
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(cp+1))))
	gA = *(*int32)(unsafe.Add(a, uint32(c+96+nW<<2)))
	if gA != -1 {
		goto iz
	}
	gB = nT
	ja = nW
iA:
	if 127 < uint32(ja) {
		goto iB
	}
	nX = 1048576
iC:
	if gz == 1048576 {
		goto iD
	}
	gC = gz
iE:
	nY = 2
	jb = cp + nY
	gD = nQ - nY
	if gD != 0 {
		cp = jb
		nP = gB
		nQ = gD
		i7 = gC
		goto is
	}
	if i6 == 0 {
		bj = ac
		ef = ad
		eg = jb
		cy = gB
		eh = ja
		ei = gz
		ej = gA
		ek = bF
		el = gD
		em = bG
		en = co
		bP = gC
		eo = i6
		ep = bf
		eq = bI
		er = bJ
		es = bK
		et = bL
		eu = bM
		ev = I
		goto p
	}
	gE = jb
	nZ = gB
	n0 = gA
	n1 = gD
	jc = gC
	n2 = i6
	goto il
it:
	if e != 0 {
		goto iF
	}
	i8 = O
iG:
	*(*uint8)(unsafe.Add(a, uint32(cp))) = uint8(i8)
	nT = 1
	nU = i8
	goto iu
iF:
	i8 = nS
	goto iG
iv:
	nV = 2097152
	goto iw
ix:
	gz = nV
	goto iy
iz:
	if e != 0 {
		goto iH
	}
	i9 = O
iI:
	*(*uint8)(unsafe.Add(a, uint32(cp+1))) = uint8(i9)
	gB = 1
	ja = i9
	goto iA
iH:
	i9 = gA
	goto iI
iB:
	nX = 2097152
	goto iC
iD:
	gC = nX
	goto iE
im:
	if e != 0 {
		goto iJ
	}
	je = O
iK:
	*(*uint8)(unsafe.Add(a, uint32(gE))) = uint8(je)
	n4 = 1
	jf = je
	goto in
iJ:
	je = jd
	goto iK
io:
	n5 = 2097152
	goto ip
iq:
	n6 = n5
	goto ir
dx:
	gG = 0
	zo = m.G1
	if zo == 2 {
		goto iL
	}
	bN = dE
	n7 = gG
	n8 = gG
	n9 = gG
iM:
	zx = m.G1
	if zx == 2 {
		goto iN
	}
	gI = gG
iO:
	zE = m.G1
	if zE == 0 {
		goto iP
	}
	jg = n7
	bg = n8
	qh = 0
iQ:
	zH = m.G1
	if zH == 0 {
		goto iR
	}
	jh = n9
iS:
	zJ = m.G1
	od = 0
	if base.B2i32(zJ == od)|base.B2i32(gI == od) != 0 {
		goto iT
	}
iU:
	zL = m.G1
	if zL == 0 {
		goto iV
	}
	gK = jh
iW:
	zM = m.G1
	if base.B2i32(zM == 0)|base.B2i32(gI == 1) != 0 {
		goto iX
	}
	ji = bN
iY:
	zP = m.G1
	if zP == 0 {
		goto iZ
	}
	of = ji
	og = gK
i0:
	zQ = m.G1
	if base.B2i32(zQ == 0)|base.B2i32(gI == 2) != 0 {
		goto i1
	}
i2:
	zS = m.G1
	if zS == 0 {
		goto i3
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	z2 = m.G1
	if z2 == 1 {
		g = ac
		h = ad
		i = be
		j = gF
		k = aj
		l = dC
		n = dD
		o = bF
		p = cn
		q = c
		r = bG
		s = co
		t = bH
		u = N
		v = L
		w = d
		x = dE
		y = J
		z = e
		A = O
		B = bI
		C = bJ
		D = bK
		E = bL
		F = bM
		G = I
		H = 37
		goto a
	}
	dF = oh
	goto dy
iL:
	zp = m.G2
	zq = m.G2
	zr = *(*int32)(unsafe.Add(a, uint32(zq)))
	*(*int32)(unsafe.Add(a, uint32(zp))) = zr - 16
	zs = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(zs)))
	zt = *(*int32)(unsafe.Add(a, uint32(gH)))
	zu = *(*int32)(unsafe.Add(a, uint32(gH)+4))
	zv = *(*int32)(unsafe.Add(a, uint32(gH)+8))
	zw = *(*int32)(unsafe.Add(a, uint32(gH)+12))
	bN = zt
	n7 = zw
	n8 = zu
	n9 = zv
	goto iM
l:
	zT = m.G2
	zU = *(*int32)(unsafe.Add(a, uint32(zT)))
	*(*int32)(unsafe.Add(a, uint32(zU))) = jl
	zV = m.G2
	zW = m.G2
	zX = *(*int32)(unsafe.Add(a, uint32(zW)))
	*(*int32)(unsafe.Add(a, uint32(zV))) = zX + 4
	zY = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(zY)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = jj
	*(*int32)(unsafe.Add(a, uint32(gL)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(gL)+8)) = jk
	*(*int32)(unsafe.Add(a, uint32(gL)+12)) = jg
	zZ = m.G2
	z0 = m.G2
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)))
	*(*int32)(unsafe.Add(a, uint32(zZ))) = z1 + 16
	oh = 0
	goto F
iN:
	zy = m.G2
	zz = m.G2
	zA = *(*int32)(unsafe.Add(a, uint32(zz)))
	*(*int32)(unsafe.Add(a, uint32(zy))) = zA - 4
	zB = m.G2
	zC = *(*int32)(unsafe.Add(a, uint32(zB)))
	zD = *(*int32)(unsafe.Add(a, uint32(zC)))
	gI = zD
	goto iO
iP:
	zF = m.G0
	oa = zF - 32
	m.G0 = oa
	zG = *(*int32)(unsafe.Add(a, _consts[25]))
	jg = zG
	bg = oa
	qh = base.I64_extend_i32_u(bN)
	goto iQ
iR:
	ob = base.I32_wrap_i64(qh)
	gJ = J + ob
	if uint32(ob) <= uint32(gJ) {
		gK = gJ
		goto iW
	}
	m.StepsLeft = b - 1
	zI = Fn4419(m)
	a = m.M
	b = m.StepsLeft
	if zI != 0 {
		of = bN
		og = gJ
		goto i0
	}
	*(*int32)(unsafe.Add(a, uint32(bg+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = J
	oc = 1
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = oc
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(bg))) = oc
	jh = gJ
	goto iS
iT:
	m.StepsLeft = b - 1
	Fn4420(m, jg, 16890515, bg)
	a = m.M
	b = m.StepsLeft
	zK = m.G1
	if zK == 1 {
		jj = bN
		jk = jh
		jl = 0
		goto l
	}
	goto iU
iV:
	base.Wasm_trap_unreachable()
	for {
	}
iX:
	m.StepsLeft = b - 1
	zN = Fn4561(m, gK)
	a = m.M
	b = m.StepsLeft
	oe = 1
	zO = m.G1
	if zO == oe {
		jj = bN
		jk = gK
		jl = oe
		goto l
	}
	ji = zN
	goto iY
iZ:
	m.G0 = bg + 32
	oh = ji
	goto F
i1:
	m.StepsLeft = b - 1
	Fn4421(m)
	a = m.M
	b = m.StepsLeft
	zR = m.G1
	if zR == 1 {
		jj = of
		jk = og
		jl = 2
		goto l
	}
	goto i2
i3:
	base.Wasm_trap_unreachable()
	for {
	}
dz:
	gM = bF
	goto dA
dB:
	if gM != 0 {
		oi = 0
		oj = dF
		an = base.B2i32(ad == d)
		aG = ad + 28
		aH = d + 20
		goto dC
	}
	cu = be
	dL = gF
	dM = dC
	bs = dF
	dN = gM
	dO = cn
	dP = bG
	bO = dF
	dQ = bH
	dR = dE
	dS = bI
	dT = bJ
	dU = bK
	dV = bL
	dW = bM
	dX = I
	goto en
dE:
	m.StepsLeft = b - 1
	z6 = Fn3578(m, am, L, d)
	a = m.M
	b = m.StepsLeft
	z7 = m.G1
	if z7 == 1 {
		g = ac
		h = ad
		i = am
		j = aY
		k = aj
		l = dG
		n = aP
		o = gN
		p = dH
		q = c
		r = cq
		s = az
		t = at
		u = N
		v = L
		w = d
		x = aI
		y = J
		z = e
		A = O
		B = jm
		C = a3
		D = an
		E = aG
		F = aH
		G = a4
		H = 38
		goto a
	}
	au = z6
	goto dF
dG:
	if au <= 0 {
		pP = ac
		pQ = ad
		jO = am
		jP = aY
		jQ = aj
		jR = dG
		jS = aP
		jT = gN
		jU = f
		jV = dH
		ey = c
		jW = cq
		hd = az
		jX = at
		jY = N
		jZ = L
		he = d
		j0 = aI
		j1 = J
		j2 = e
		j3 = O
		j4 = au
		j5 = a3
		j6 = an
		j7 = aG
		j8 = aH
		j9 = a4
		goto eI
	}
	z9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	gO = z9
	goto dH
dI:
	m.StepsLeft = b - 1
	Ab = m.T0[gO].(func(*base.Module, int32, int32, int32) int32)(m, am, L, d)
	a = m.M
	b = m.StepsLeft
	Ac = m.G1
	if Ac == 1 {
		g = ac
		h = ad
		i = am
		j = aY
		k = aj
		l = dG
		n = aP
		o = gO
		p = dH
		q = c
		r = cq
		s = az
		t = at
		u = N
		v = L
		w = d
		x = aI
		y = J
		z = e
		A = O
		B = au
		C = a3
		D = an
		E = aG
		F = aH
		G = a4
		H = 39
		goto a
	}
	av = Ab
	goto dJ
dK:
	gP = base.B2i32(ad == d)
	gQ = au
	goto dL
dM:
	ok = Ae
	goto dN
dO:
	Af = m.G1
	if base.B2i32(Af == 0)|base.B2i32(f == 40) != 0 {
		goto i4
	}
	ol = gQ
i5:
	bh = ol
	goto dP
i4:
	m.StepsLeft = b - 1
	Ag = Fn3581(m, av, ad)
	a = m.M
	b = m.StepsLeft
	Ah = m.G1
	if Ah == 1 {
		g = ac
		h = ad
		i = am
		j = aY
		k = aj
		l = av
		n = aP
		o = gP
		p = gQ
		q = c
		r = cq
		s = az
		t = at
		u = N
		v = L
		w = d
		x = aI
		y = J
		z = e
		A = O
		B = au
		C = a3
		D = an
		E = aG
		F = aH
		G = a4
		H = 40
		goto a
	}
	ol = Ag
	goto i5
dQ:
	jn = gP
	goto dR
dS:
	if jn == 0 {
		goto i6
	}
	on = base.B2i32(N == 0)
	if N == 0 {
		dI = on
		a5 = aj
		goto e
	}
	gR = base.B2i32(1073741823 < uint32(av))
	gS = on
	goto dT
i6:
	om = av << 2
	Ak = *(*int32)(unsafe.Add(a, uint32(om+(c+96))))
	dI = om
	a5 = Ak
	goto e
dU:
	Am = m.G1
	if base.B2i32(Am == 0)|base.B2i32(f == 41) != 0 {
		goto i7
	}
	ox = gR
i8:
	gV = ox
	goto dV
i7:
	oo = 0
	An = m.G1
	if An == 2 {
		goto i9
	}
	gT = av
	oq = oo
ja:
	Au = m.G1
	if Au == 2 {
		goto jb
	}
	or = oo
jc:
	AB = m.G1
	if AB == 0 {
		goto jd
	}
	gU = oq
je:
	AD = m.G1
	os = 0
	if base.B2i32(AD == os)|base.B2i32(or == os) != 0 {
		goto jf
	}
	cr = gU
jg:
	AG = m.G1
	if AG == 0 {
		goto jh
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	AR = m.G1
	if AR == 1 {
		g = ac
		h = ad
		i = am
		j = aY
		k = aj
		l = av
		n = aP
		o = gR
		p = bh
		q = c
		r = gS
		s = az
		t = at
		u = N
		v = L
		w = d
		x = aI
		y = J
		z = e
		A = O
		B = au
		C = a3
		D = an
		E = aG
		F = aH
		G = a4
		H = 41
		goto a
	}
	ox = ow
	goto i8
i9:
	Ao = m.G2
	Ap = m.G2
	Aq = *(*int32)(unsafe.Add(a, uint32(Ap)))
	*(*int32)(unsafe.Add(a, uint32(Ao))) = Aq - 8
	Ar = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(Ar)))
	As = *(*int32)(unsafe.Add(a, uint32(op)))
	At = *(*int32)(unsafe.Add(a, uint32(op)+4))
	gT = As
	oq = At
	goto ja
ji:
	AI = m.G2
	AJ = *(*int32)(unsafe.Add(a, uint32(AI)))
	*(*int32)(unsafe.Add(a, uint32(AJ))) = 0
	AK = m.G2
	AL = m.G2
	AM = *(*int32)(unsafe.Add(a, uint32(AL)))
	*(*int32)(unsafe.Add(a, uint32(AK))) = AM + 4
	AN = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(AN)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = gT
	*(*int32)(unsafe.Add(a, uint32(ov)+4)) = gU
	AO = m.G2
	AP = m.G2
	AQ = *(*int32)(unsafe.Add(a, uint32(AP)))
	*(*int32)(unsafe.Add(a, uint32(AO))) = AQ + 8
	ow = 0
	goto G
jb:
	Av = m.G2
	Aw = m.G2
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)))
	*(*int32)(unsafe.Add(a, uint32(Av))) = Ax - 4
	Ay = m.G2
	Az = *(*int32)(unsafe.Add(a, uint32(Ay)))
	AA = *(*int32)(unsafe.Add(a, uint32(Az)))
	or = AA
	goto jc
jd:
	AC = *(*int32)(unsafe.Add(a, _consts[48]))
	gU = AC
	goto je
jf:
	jo = 1
	m.StepsLeft = b - 1
	AE = Fn3221(m, gU, jo, jo)
	a = m.M
	b = m.StepsLeft
	AF = m.G1
	if AF == jo {
		goto ji
	}
	cr = AE
	goto jg
jh:
	ot = *(*int32)(unsafe.Add(a, uint32(cr)))
	if ot&16384 != 0 {
		goto jj
	}
	AH = *(*int32)(unsafe.Add(a, uint32(cr+16)))
	*(*int32)(unsafe.Add(a, uint32(AH))) = gT
	ou = 1
jk:
	*(*int32)(unsafe.Add(a, uint32(cr+12))) = ou
	ow = cr
	goto G
jj:
	*(*int32)(unsafe.Add(a, uint32(cr))) = ot&-16744449 | 32768
	ou = gT
	goto jk
dW:
	jp = 0
	AT = m.G1
	if AT == 2 {
		goto jl
	}
	jq = N
	gX = gV
	oz = jp
	oA = jp
jm:
	A2 = m.G1
	if A2 == 2 {
		goto jn
	}
	oB = jp
jo:
	A9 = m.G1
	if A9 == 0 {
		goto jp
	}
	js = oz
	gY = oA
jq:
	Bb = m.G1
	oC = 0
	if base.B2i32(Bb == oC)|base.B2i32(oB == oC) != 0 {
		goto jr
	}
	oD = gX
js:
	Be = m.G1
	if Be == 0 {
		goto jt
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Bp = m.G1
	if Bp == 1 {
		g = ac
		h = ad
		i = am
		j = aY
		k = aj
		l = av
		n = aP
		o = gV
		p = bh
		q = c
		r = gS
		s = az
		t = at
		u = N
		v = L
		w = d
		x = aI
		y = J
		z = e
		A = O
		B = au
		C = a3
		D = an
		E = aG
		F = aH
		G = a4
		H = 42
		goto a
	}
	bq = oF
	goto dX
jl:
	AU = m.G2
	AV = m.G2
	AW = *(*int32)(unsafe.Add(a, uint32(AV)))
	*(*int32)(unsafe.Add(a, uint32(AU))) = AW - 16
	AX = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(AX)))
	AY = *(*int32)(unsafe.Add(a, uint32(gW)))
	AZ = *(*int32)(unsafe.Add(a, uint32(gW)+4))
	A0 = *(*int32)(unsafe.Add(a, uint32(gW)+8))
	A1 = *(*int32)(unsafe.Add(a, uint32(gW)+12))
	jq = AY
	gX = AZ
	oz = A1
	oA = A0
	goto jm
ju:
	Bg = m.G2
	Bh = *(*int32)(unsafe.Add(a, uint32(Bg)))
	*(*int32)(unsafe.Add(a, uint32(Bh))) = 0
	Bi = m.G2
	Bj = m.G2
	Bk = *(*int32)(unsafe.Add(a, uint32(Bj)))
	*(*int32)(unsafe.Add(a, uint32(Bi))) = Bk + 4
	Bl = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(Bl)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = jq
	*(*int32)(unsafe.Add(a, uint32(gZ)+4)) = gX
	*(*int32)(unsafe.Add(a, uint32(gZ)+8)) = gY
	*(*int32)(unsafe.Add(a, uint32(gZ)+12)) = js
	Bm = m.G2
	Bn = m.G2
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)))
	*(*int32)(unsafe.Add(a, uint32(Bm))) = Bo + 16
	oF = 0
	goto H
jn:
	A3 = m.G2
	A4 = m.G2
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)))
	*(*int32)(unsafe.Add(a, uint32(A3))) = A5 - 4
	A6 = m.G2
	A7 = *(*int32)(unsafe.Add(a, uint32(A6)))
	A8 = *(*int32)(unsafe.Add(a, uint32(A7)))
	oB = A8
	goto jo
jp:
	Ba = m.G0
	jr = Ba - 16
	m.G0 = jr
	js = jr + 12
	gY = jr
	goto jq
jr:
	m.StepsLeft = b - 1
	Bc = Fn4728(m, jq, gX, js)
	a = m.M
	b = m.StepsLeft
	Bd = m.G1
	if Bd == 1 {
		goto ju
	}
	oD = Bc
	goto js
jt:
	Bf = *(*int32)(unsafe.Add(a, uint32(gY)+12))
	m.G0 = gY + 16
	if oD != 0 {
		goto jv
	}
	oE = 2
jw:
	oF = oE
	goto H
jv:
	oE = Bf
	goto jw
dY:
	if bq == 2 {
		goto jx
	}
	if e == 0 {
		bi = aY
		a9 = av
		dJ = bq
		aQ = bh
		dK = a3
		br = an
		goto i
	}
	oG = 1
	oH = 0
	jt = base.B2i32(bq&oG == oH)
	if jt == oH {
		dI = jt
		a5 = bq >> (uint(oG) % 32)
		goto e
	}
	ju = jt
	goto dZ
jx:
	Br = base.B2i32(e == 0)
	if e == 0 {
		dI = Br
		a5 = O
		goto e
	}
	bi = aY
	a9 = av
	dJ = O
	aQ = bh
	dK = a3
	br = an
	goto i
d0:
	m.StepsLeft = b - 1
	Bt = Fn5870(m, bq)
	a = m.M
	b = m.StepsLeft
	Bu = m.G1
	if Bu == 1 {
		g = ac
		h = ad
		i = am
		j = aY
		k = aj
		l = av
		n = aP
		o = bq
		p = bh
		q = c
		r = ju
		s = az
		t = at
		u = N
		v = L
		w = d
		x = aI
		y = J
		z = e
		A = O
		B = au
		C = a3
		D = an
		E = aG
		F = aH
		G = a4
		H = 43
		goto a
	}
	oI = Bt
	goto d1
d2:
	oJ = base.B2i32(a5 == -1)
	if a5 == -1 {
		bi = aY
		a9 = av
		dJ = a5
		aQ = bh
		dK = oJ
		br = an
		goto i
	}
	jv = 1
	jw = an
	jx = oJ
	goto d3
d4:
	m.StepsLeft = b - 1
	Bx = Fn3581(m, a5, ad)
	a = m.M
	b = m.StepsLeft
	By = m.G1
	if By == 1 {
		g = ac
		h = ad
		i = am
		j = jv
		k = aj
		l = av
		n = aP
		o = a5
		p = bh
		q = c
		r = jw
		s = az
		t = at
		u = N
		v = L
		w = d
		x = aI
		y = J
		z = e
		A = O
		B = au
		C = jx
		D = an
		E = aG
		F = aH
		G = a4
		H = 44
		goto a
	}
	oK = Bx
	goto d5
d6:
	oL = av
	oM = jw
	goto d7
d8:
	if aQ <= 0 {
		pR = ac
		ka = ad
		pS = am
		pT = bi
		pU = aj
		pV = a9
		pW = aP
		pX = dJ
		pY = f
		pZ = aQ
		hh = c
		p0 = br
		kb = az
		p1 = at
		p2 = N
		p3 = L
		p4 = d
		p5 = aI
		p6 = J
		p7 = e
		p8 = O
		p9 = au
		qa = dK
		qb = an
		qc = aG
		qd = aH
		qe = a4
		goto eO
	}
	oN = aP - az
	oO = aQ + oN
	g0 = oN
	g1 = oO
	cs = base.B2i32(oO <= aI)
	goto d9
ea:
	if cs != 0 {
		ct = aP
		g4 = az
		g5 = aI
		g6 = g1
		goto eg
	}
	oP = g1 + base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(L-am), float64(1.2)))
	g2 = aI + J
	jy = oP
	g3 = J + oP
	goto eb
ec:
	m.StepsLeft = b - 1
	BD = Fn4579(m, az, g3, g2)
	a = m.M
	b = m.StepsLeft
	BE = m.G1
	if BE == 1 {
		g = ac
		h = ad
		i = am
		j = bi
		k = aj
		l = a9
		n = g2
		o = g0
		p = aQ
		q = c
		r = br
		s = az
		t = at
		u = N
		v = L
		w = d
		x = jy
		y = J
		z = e
		A = O
		B = au
		C = g3
		D = an
		E = aG
		F = aH
		G = cs
		H = 45
		goto a
	}
	jz = BD
	goto ed
ee:
	oQ = g2
	goto ef
eh:
	BH = *(*int32)(unsafe.Add(a, uint32(aG)))
	g7 = BH
	goto ei
ej:
	m.StepsLeft = b - 1
	BJ = m.T0[g7].(func(*base.Module, int32, int32, int32) int32)(m, a9, ct, ad)
	a = m.M
	b = m.StepsLeft
	BK = m.G1
	if BK == 1 {
		g = ac
		h = ad
		i = am
		j = bi
		k = aj
		l = a9
		n = ct
		o = g7
		p = aQ
		q = c
		r = br
		s = g4
		t = at
		u = N
		v = L
		w = d
		x = g5
		y = J
		z = e
		A = O
		B = au
		C = g6
		D = an
		E = aG
		F = aH
		G = cs
		H = 46
		goto a
	}
	goto ek
el:
	if br == 0 {
		goto jy
	}
	jD = bi
jz:
	if 127 < uint32(a9) {
		goto jA
	}
	oW = 1048576
jB:
	oX = base.B2i32(at == 1048576)
	if at == 1048576 {
		goto jC
	}
	jE = at
jD:
	oY = ct + aQ
	g8 = am + au
	oZ = base.B2i32(uint32(g8) < uint32(L))
	if uint32(g8) < uint32(L) {
		am = g8
		aY = jD
		dG = a9
		aP = oY
		gN = oZ
		dH = aQ
		cq = oX
		az = g4
		at = jE
		aI = g5
		jm = au
		a3 = g6
		a4 = cs
		goto dD
	}
	o0 = g8
	o1 = jD
	o2 = oY
	o3 = oZ
	o4 = oX
	o5 = jE
	goto em
jy:
	if aQ != 0 {
		goto jE
	}
jF:
	oU = 0
jG:
	if oU != 0 {
		goto jH
	}
	oV = bi
jI:
	jD = oV
	goto jz
jE:
	jA = am
	jB = ct
	oR = aQ
jJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BM = int32(*(*uint8)(unsafe.Add(a, uint32(jA))))
	BN = int32(*(*uint8)(unsafe.Add(a, uint32(jB))))
	oS = BM - BN
	if oS != 0 {
		oU = oS
		goto jG
	}
	jC = 1
	oT = oR - jC
	if oT != 0 {
		jA = jA + jC
		jB = jB + jC
		oR = oT
		goto jJ
	}
	goto jF
jH:
	oV = 1
	goto jI
jA:
	oW = 2097152
	goto jB
jC:
	jE = oW
	goto jD
eo:
	o6 = cu
	goto ep
eq:
	o7 = BO
	goto er
es:
	BR = m.G1
	if base.B2i32(BR == 0)|base.B2i32(f == 47) != 0 {
		goto jK
	}
jL:
	goto et
jK:
	BS = m.G1
	if BS == 2 {
		goto jM
	}
	cv = ac
	o8 = X
	o9 = X
	pa = X
jN:
	B1 = m.G1
	if B1 == 2 {
		goto jO
	}
	pb = X
jP:
	B8 = m.G1
	if B8 == 0 {
		goto jQ
	}
	pd = X
	jF = o8
	pe = o9
	pf = pa
	jG = X
jR:
	Cb = m.G1
	Cc = m.G1
	if Cc != 0 {
		goto jS
	}
	if pd != 0 {
		goto I
	}
	pg = 127
	ph = int32(uint32(jG)>>22) & pg
	jH = ph
	pi = base.B2i32(ph != pg)
jT:
	if pi != 0 {
		goto jU
	}
	pj = 1
jV:
	jI = 0
	Cd = m.G1
	if base.B2i32(Cd == jI)|base.B2i32(pb == jI) != 0 {
		goto jW
	}
	pk = jI
jX:
	if pk != 0 {
		goto jY
	}
	jJ = jH
jZ:
	Cg = m.G1
	if Cg == 0 {
		goto j0
	}
I:
	Ci = m.G1
	if Ci == 0 {
		goto j1
	}
J:
	Cs = m.G1
	if Cs == 1 {
		g = ac
		h = ad
		i = cu
		j = dL
		k = aj
		l = dM
		n = bs
		o = dN
		p = dO
		q = c
		r = dP
		s = bO
		t = dQ
		u = N
		v = L
		w = d
		x = dR
		y = J
		z = e
		A = O
		B = dS
		C = dT
		D = dU
		E = dV
		F = dW
		G = dX
		H = 47
		goto a
	}
	goto jL
jM:
	BT = m.G2
	BU = m.G2
	BV = *(*int32)(unsafe.Add(a, uint32(BU)))
	*(*int32)(unsafe.Add(a, uint32(BT))) = BV - 16
	BW = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(BW)))
	BX = *(*int32)(unsafe.Add(a, uint32(g9)))
	BY = *(*int32)(unsafe.Add(a, uint32(g9)+4))
	BZ = *(*int32)(unsafe.Add(a, uint32(g9)+8))
	B0 = *(*int32)(unsafe.Add(a, uint32(g9)+12))
	cv = BX
	o8 = B0
	o9 = BY
	pa = BZ
	goto jN
j2:
	Cj = m.G2
	Ck = *(*int32)(unsafe.Add(a, uint32(Cj)))
	*(*int32)(unsafe.Add(a, uint32(Ck))) = 0
	Cl = m.G2
	Cm = m.G2
	Cn = *(*int32)(unsafe.Add(a, uint32(Cm)))
	*(*int32)(unsafe.Add(a, uint32(Cl))) = Cn + 4
	Co = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(Co)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = cv
	*(*int32)(unsafe.Add(a, uint32(ha)+4)) = jH
	*(*int32)(unsafe.Add(a, uint32(ha)+8)) = pf
	*(*int32)(unsafe.Add(a, uint32(ha)+12)) = jF
	Cp = m.G2
	Cq = m.G2
	Cr = *(*int32)(unsafe.Add(a, uint32(Cq)))
	*(*int32)(unsafe.Add(a, uint32(Cp))) = Cr + 16
	goto J
jO:
	B2 = m.G2
	B3 = m.G2
	B4 = *(*int32)(unsafe.Add(a, uint32(B3)))
	*(*int32)(unsafe.Add(a, uint32(B2))) = B4 - 4
	B5 = m.G2
	B6 = *(*int32)(unsafe.Add(a, uint32(B5)))
	B7 = *(*int32)(unsafe.Add(a, uint32(B6)))
	pb = B7
	goto jP
jQ:
	B9 = *(*int32)(unsafe.Add(a, uint32(cv+20)))
	Ca = *(*int32)(unsafe.Add(a, uint32(cv+16)))
	pc = *(*int32)(unsafe.Add(a, uint32(cv)))
	pd = base.B2i32(uint32(pc&532676608) < 12582912)
	jF = Ca
	pe = 1
	pf = B9
	jG = pc
	goto jR
jS:
	jH = pe
	pi = jG
	goto jT
jU:
	pj = Cb
	goto jV
jW:
	pk = pj
	goto jX
jY:
	m.StepsLeft = b - 1
	Ce = Fn3537(m, cv)
	a = m.M
	b = m.StepsLeft
	Cf = m.G1
	if Cf == 1 {
		goto j2
	}
	jJ = Ce
	goto jZ
j0:
	if jJ < 0 {
		goto j3
	}
	Ch = *(*int32)(unsafe.Add(a, _consts[26]))
	if !(Ch <= jJ&16777215) {
	}
j3:
	goto I
j1:
	m.StepsLeft = b - 1
	Fn4584(m, jF)
	a = m.M
	b = m.StepsLeft
	goto J
eu:
	Cu = 0
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(Cu)
	if J < 2 {
		goto K
	}
	if J == 0 {
		goto K
	}
	base.MemoryFill(m, bs, int32(0), J)
K:
	*(*int32)(unsafe.Add(a, uint32(ac+12))) = bs - bO
	*(*int32)(unsafe.Add(a, uint32(ac+16))) = bO
	if ac == 0 {
		cw = ac
		dY = ad
		dZ = cu
		d0 = dL
		d1 = aj
		d2 = dM
		d3 = bs
		d4 = dN
		d5 = dO
		d6 = dP
		d7 = bO
		d8 = dQ
		cx = dR
		d9 = dS
		ea = dT
		eb = dU
		ec = dV
		ed = dW
		ee = dX
		goto f
	}
	if ac&3 != 0 {
		cw = ac
		dY = ad
		dZ = cu
		d0 = dL
		d1 = aj
		d2 = dM
		d3 = bs
		d4 = dN
		d5 = dO
		d6 = dP
		d7 = bO
		d8 = dQ
		cx = dR
		d9 = dS
		ea = dT
		eb = dU
		ec = dV
		ed = dW
		ee = dX
		goto f
	}
	goto ev
ex:
	Cw = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = Cw&-405505 | 8192
	goto ey
ez:
	*(*int32)(unsafe.Add(a, uint32(cw+20))) = cx
	goto eA
eB:
	if cy == 0 {
		goto j4
	}
	if bP != 3145728 {
		goto j5
	}
j6:
	goto eC
j4:
	cz = bj
	bQ = 2
	cA = eg
	cB = cy
	cC = eh
	cD = ei
	cE = ej
	cF = ek
	cG = el
	cH = em
	cI = en
	cJ = bP
	cK = N
	cL = eo
	cM = d
	cN = ep
	cO = J
	cP = e
	cQ = O
	cR = eq
	cS = er
	cT = es
	cU = et
	cV = eu
	cW = ev
	goto b
j5:
	Cz = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bP | Cz&-3145729
	goto j6
eD:
	CB = m.G1
	if CB == 2 {
		goto j7
	}
	ew = bj
	ex = ef
j8:
	CI = m.G1
	if CI == 2 {
		goto j9
	}
	jK = 0
ka:
	CP = m.G1
	if ex != 0 {
		goto kb
	}
	pE = 1
kc:
	if pE != 0 {
		goto kd
	}
	hc = ew
ke:
	CU = m.G1
	if CU == 0 {
		goto kf
	}
	jM = ex
kg:
	CW = m.G1
	if base.B2i32(CW == 0)|base.B2i32(jK == 1) != 0 {
		goto kh
	}
	pI = hc
ki:
	CZ = m.G1
	if CZ == 0 {
		goto kj
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	C9 = m.G1
	if C9 == 1 {
		g = bj
		h = ef
		i = eg
		j = cy
		k = eh
		l = ei
		n = ej
		o = ek
		p = el
		q = c
		r = em
		s = en
		t = bP
		u = N
		v = eo
		w = d
		x = ep
		y = J
		z = e
		A = O
		B = eq
		C = er
		D = es
		E = et
		F = eu
		G = ev
		H = 48
		goto a
	}
	pN = jN
	goto eE
j7:
	CC = m.G2
	CD = m.G2
	CE = *(*int32)(unsafe.Add(a, uint32(CD)))
	*(*int32)(unsafe.Add(a, uint32(CC))) = CE - 8
	CF = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(CF)))
	CG = *(*int32)(unsafe.Add(a, uint32(pD)))
	CH = *(*int32)(unsafe.Add(a, uint32(pD)+4))
	ew = CG
	ex = CH
	goto j8
L:
	C0 = m.G2
	C1 = *(*int32)(unsafe.Add(a, uint32(C0)))
	*(*int32)(unsafe.Add(a, uint32(C1))) = pL
	C2 = m.G2
	C3 = m.G2
	C4 = *(*int32)(unsafe.Add(a, uint32(C3)))
	*(*int32)(unsafe.Add(a, uint32(C2))) = C4 + 4
	C5 = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(C5)))
	*(*int32)(unsafe.Add(a, uint32(pM))) = pJ
	*(*int32)(unsafe.Add(a, uint32(pM)+4)) = pK
	C6 = m.G2
	C7 = m.G2
	C8 = *(*int32)(unsafe.Add(a, uint32(C7)))
	*(*int32)(unsafe.Add(a, uint32(C6))) = C8 + 8
	jN = 0
	goto m
j9:
	CJ = m.G2
	CK = m.G2
	CL = *(*int32)(unsafe.Add(a, uint32(CK)))
	*(*int32)(unsafe.Add(a, uint32(CJ))) = CL - 4
	CM = m.G2
	CN = *(*int32)(unsafe.Add(a, uint32(CM)))
	CO = *(*int32)(unsafe.Add(a, uint32(CN)))
	jK = CO
	goto ka
kb:
	pE = CP
	goto kc
kd:
	CQ = m.G1
	pF = 0
	if base.B2i32(CQ == pF)|base.B2i32(jK == pF) != 0 {
		goto kk
	}
	jL = ew
kl:
	CT = m.G1
	if CT == 0 {
		goto km
	}
	hc = jL
	goto ke
kk:
	pG = 0
	m.StepsLeft = b - 1
	CR = Fn3566(m, ew, pG)
	a = m.M
	b = m.StepsLeft
	CS = m.G1
	if CS == 1 {
		pJ = ew
		pK = ex
		pL = pG
		goto L
	}
	jL = CR
	goto kl
km:
	jN = jL
	goto m
kf:
	CV = *(*int32)(unsafe.Add(a, uint32(ex+68)))
	jM = CV & 16777215
	goto kg
kh:
	m.StepsLeft = b - 1
	CX = Fn3566(m, hc, jM)
	a = m.M
	b = m.StepsLeft
	pH = 1
	CY = m.G1
	if CY == pH {
		pJ = hc
		pK = jM
		pL = pH
		goto L
	}
	pI = CX
	goto ki
kj:
	jN = pI
	goto m
eF:
	pO = pN
	goto eG
eH:
	m.G0 = c + 1136
	m.StepsLeft = b
	return bQ
eJ:
	m.StepsLeft = b - 1
	Fn4584(m, hd)
	a = m.M
	b = m.StepsLeft
	Dd = *(*int32)(unsafe.Add(a, uint32(he+4)))
	*(*int32)(unsafe.Add(a, uint32(ey)+16)) = Dd
	De = *(*int32)(unsafe.Add(a, _consts[25]))
	hf = De
	hg = ey + 16
	goto eK
eL:
	m.StepsLeft = b - 1
	Fn3962(m, hf, 16813564, hg)
	a = m.M
	b = m.StepsLeft
	Dg = m.G1
	if Dg == 1 {
		g = hf
		h = hg
		i = jO
		j = jP
		k = jQ
		l = jR
		n = jS
		o = jT
		p = jV
		q = ey
		r = jW
		s = hd
		t = jX
		u = jY
		v = jZ
		w = he
		x = j0
		y = j1
		z = j2
		A = j3
		B = j4
		C = j5
		D = j6
		E = j7
		F = j8
		G = j9
		H = 49
		goto a
	}
	goto eM
eN:
	base.Wasm_trap_unreachable()
	for {
	}
eP:
	m.StepsLeft = b - 1
	Fn4584(m, kb)
	a = m.M
	b = m.StepsLeft
	Dj = *(*int32)(unsafe.Add(a, uint32(ka+4)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = Dj
	Dk = *(*int32)(unsafe.Add(a, _consts[25]))
	kc = Dk
	goto eQ
eR:
	m.StepsLeft = b - 1
	Fn3962(m, kc, 16813540, hh)
	a = m.M
	b = m.StepsLeft
	Dm = m.G1
	if Dm == 1 {
		g = kc
		h = ka
		i = pS
		j = pT
		k = pU
		l = pV
		n = pW
		o = pX
		p = pZ
		q = hh
		r = p0
		s = kb
		t = p1
		u = p2
		v = p3
		w = p4
		x = p5
		y = p6
		z = p7
		A = p8
		B = p9
		C = qa
		D = qb
		E = qc
		F = qd
		G = qe
		H = 50
		goto a
	}
	goto eS
eT:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7982(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, pn, po, pp, pq, pr, q, ps, pt, pu, pv, pw, px, py, pz, pA int32
	var pB, pC, pD, pE, pF, pG, pH, pI, pJ, pK, pL, pM, pN, pO, pP, a6 int32
	var iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0 int32
	var i1, i2, i3, i4, i5, i6, i7, pQ, pR, pS, pT, pU, pV, pW, i8, pX int32
	var pY, i9, ja, jb, pZ, fS, fT, fU, fV, jc, p0, jd, p1, je, jf, jg int32
	var jh, ji, jj, jk, jl, jm, ae, i, jn, cZ, jo, jp, c, jq, j, d int32
	var an, jr, bq, ao, ap, js, e, g, k, l, aq, ar, n, o, h, p2 int32
	var c0, p3, fW, bc, p4, bC, p5, jt, p6, p7, ju, c1, fX, bd, be, br int32
	var as, f, p8, c2, c3, p9, jv, c4, qa, jw, bX, qb, qc, qd, qe, qf int32
	var c5, qg, qh, qi, qj, c6, jx, jy, jz, qk, ql, qm, qn, qo, qp, qq int32
	var jA, qr, qs, fY, jB, jC, jD, jE, jF, qt, c7, qu, jG, c8, jH, c9 int32
	var qv, jI, qw, jJ, jK, jL, jM, jN, qx, fZ, f0, qy, jO, qz, qA, qB int32
	var qC, qD, qE, qF, qG, da, qH, qI, qJ, qK, qL, jP, jQ, db, qM, qN int32
	var f1, qO, jR, qP, jS, dc, qQ, dd, bD, qR, jT, qS, bE, qT, qU, qV int32
	var qW, qX, bY, qY, qZ, q0, q1, q2, jU, jV, jW, jX, jY, q3, q4, q5 int32
	var q6, q7, q8, q9, bZ, ra, rb, ag, bs, f2, rc, jZ, rd, re, rf, j0 int32
	var j1, rg, j2, j3, rh, j4, ri, rj, f3, j5, j6, j7, f4, j8, rk, j9 int32
	var rl, ka, kb, f5, bf, bF, W, b0, rm, kc, rn, ro, bG, rp, rq, rr int32
	var rs, rt, ru, rv, kd, rw, rx, ab, ke, ry, rz, f6, rA, rB, rC, rD int32
	var rE, rF, rG, rH, kf, rI, kg, rJ, f7, rK, kh, rL, rM, rN, rO, rP int32
	var rQ, rR, ki, rS, rT, rU, kj, kk, rV, f8, rW, de, rX, rY, b1, rZ int32
	var b2, r0, r1, r2, r3, r4, df, r5, r6, r7, r8, dg, kl, km, kn, r9 int32
	var sa, sb, sc, sd, se, sf, ko, sg, sh, kp, kq, kr, ks, si, kt, ku int32
	var kv, sj, sk, sl, f9, kw, ga, gb, gc, kx, ky, gd, sm, kz, sn, so int32
	var sp, sq, sr, ss, st, su, dh, sv, sw, sx, kA, sy, kB, sz, kC, kD int32
	var sA, kE, sB, kF, kG, kH, kI, sC, kJ, kK, kL, sD, sE, di, dj, sF int32
	var sG, sH, ge, kM, sI, sJ, sK, kN, kO, gf, gg, sL, dk, sM, gh, sN int32
	var kP, gi, gj, kQ, sO, b3, sP, sQ, dl, sR, kR, sS, sT, sU, sV, sW int32
	var kS, sX, kT, kU, sY, kV, kW, sZ, dm, dn, do, s0, s1, s2, s3, s4 int32
	var s5, b4, s6, s7, s8, kX, s9, ta, dp, tb, tc, td, dq, te, gk, tf int32
	var kY, dr, kZ, k0, ds, tg, th, gl, b5, aN, ti, tj, tk, tl, k1, k2 int32
	var k3, dt, b6, tm, k4, tn, to, b7, k5, du, dv, tp, bt, tq, tr, ts int32
	var tt, tu, dw, tv, tw, tx, ty, b8, aO, k6, k7, tz, tA, tB, tC, tD int32
	var tE, tF, b9, tG, tH, tI, ca, cb, tJ, cc, tK, tL, gm, tM, k8, tN int32
	var tO, tP, tQ, tR, dx, tS, tT, tU, tV, k9, la, gn, lb, tW, tX, tY int32
	var tZ, t0, t1, t2, cd, t3, t4, lc, ld, t5, le, lf, t6, lg, dy, gp int32
	var aP, dz, t7, t8, dA, t9, lh, dB, ua, ub, uc, ud, ue, dC, uf, ug int32
	var uh, ui, gq, dD, dE, li, uj, uk, ul, um, un, uo, up, gr, uq, ur int32
	var lj, ce, us, lk, ut, uu, gs, uv, gt, uw, gu, ux, uy, ll, uz, lm int32
	var ln, uA, uB, uC, uD, uE, uF, dF, uG, uH, uI, lo, uJ, bH, uK, uL int32
	var lp, lq, dG, uM, uN, uO, uP, uQ, uR, gv, uS, uT, uU, bI, dH, dI int32
	var uV, uW, uX, uY, uZ, u0, u1, lr, u2, ls, u3, u4, lt, dJ, gw, u5 int32
	var u6, lu, u7, u8, gx, dK, u9, lv, cf, lw, va, gy, gz, bg, vb, vc int32
	var lx, gA, vd, gB, gC, ve, ly, vf, vg, vh, vi, vj, vk, vl, vm, gD int32
	var vn, vo, vp, lz, vq, vr, vs, dL, vt, vu, vv, lA, vw, lB, vx, vy int32
	var vz, lC, vA, lD, lE, vB, gE, lF, gF, vC, vD, vE, dM, dN, dO, dP int32
	var vF, vG, vH, vI, vJ, vK, dQ, vL, vM, vN, vO, lG, vP, dR, vQ, lH int32
	var vR, vS, vT, vU, vV, gG, vW, vX, vY, gH, gI, lI, vZ, v0, v1, v2 int32
	var v3, v4, v5, lJ, v6, v7, lK, cg, v8, lL, v9, wa, gJ, gK, gL, wb int32
	var lM, wc, wd, we, wf, wg, wh, wi, wj, gM, wk, wl, wm, lN, wn, lO int32
	var wo, gN, gO, wp, gP, wq, wr, ws, wt, wu, gQ, wv, ww, wx, lP, dS int32
	var lQ, wy, wz, wA, wB, wC, wD, wE, gR, wF, wG, gS, lR, gT, ch, wH int32
	var lS, lT, wI, wJ, wK, wL, wM, gU, wN, wO, wP, dT, gV, lU, wQ, wR int32
	var wS, wT, wU, wV, wW, lV, wX, wY, gW, wZ, lW, lX, w0, w1, lY, w2 int32
	var w3, w4, w5, w6, w7, w8, gX, w9, xa, xb, lZ, xc, gY, xd, xe, xf int32
	var gZ, g0, xg, l2, xh, xi, l3, l4, l5, xj, xk, xl, xm, xn, xo, g1 int32
	var xp, xq, xr, xs, l6, xt, g2, g3, xu, xv, xw, l7, g4, xx, dU, dV int32
	var dW, xy, xz, xA, xB, xC, xD, dX, xE, xF, xG, ci, xH, dY, xI, l8 int32
	var l9, xJ, xK, ma, mb, mc, md, g5, cj, xL, dZ, xM, g6, me, mf, mg int32
	var ck, mh, aQ, mi, mj, mk, xN, ml, mm, mn, mo, mp, xO, g7, d0, cl int32
	var d1, xP, xQ, xR, mq, xS, d2, mr, ms, mt, xT, xU, mu, mv, g8, cm int32
	var bJ, cn, co, bK, xV, xW, mw, xX, d3, d4, xY, cp, mx, my, mz, mA int32
	var mB, mC, cq, cr, bu, cs, d5, mD, d6, ct, cu, cv, t, d7, d8, xZ int32
	var g9, mE, x0, x1, x2, mF, bv, mG, bw, d9, ea, mH, mI, mJ, x3, x4 int32
	var mK, ha, cw, mL, x5, mM, mN, mO, u, af, mP, ac, Y, a7, mQ, bx int32
	var bh, mR, bi, hb, bj, x6, mS, mT, hc, p, Z, x7, x8, mU, mV, x9 int32
	var mW, ya, mX, yb, mY, yc, mZ, m0, yd, eb, hd, ye, yf, yg, cx, ec int32
	var yh, m1, m2, m3, aR, X, m4, m5, ed, bL, yi, m6, he, cy, yj, yk int32
	var ee, yl, hf, hg, m7, m8, hh, bM, ym, hi, yn, yo, yp, yq, yr, m9 int32
	var ys, yt, na, nb, yu, yv, yw, yx, yy, yz, yA, nc, yB, yC, nd, yD int32
	var ef, eg, yE, yF, ne, eh, yG, nf, yH, yI, ng, hj, yJ, yK, yL, yM int32
	var yN, yO, yP, nh, yQ, yR, yS, ni, yT, bk, yU, yV, nj, yW, nk, bN int32
	var ei, yX, ej, yY, yZ, ek, cz, cA, y0, y1, y2, el, y3, nl, y4, nm int32
	var nn, bO, em, en, eo, no, y5, np, hk, ep, eq, er, y6, nq, nr, ns int32
	var nt, es, hl, bl, bm, y7, y8, y9, ad, za, cB, nu, zb, nv, zc, nw int32
	var nx, zd, et, hm, hn, ze, zf, zg, bP, at, ho, cC, eu, bQ, zh, zi int32
	var ev, zj, hp, hq, ny, nz, hr, bR, zk, hs, zl, zm, zn, zo, zp, nA int32
	var zq, zr, nB, nC, zs, zt, zu, zv, zw, zx, zy, nD, zz, zA, nE, zB int32
	var ew, ex, zC, zD, nF, ey, zE, nG, zF, zG, nH, ht, zH, zI, zJ, zK int32
	var zL, zM, zN, nI, zO, zP, zQ, nJ, zR, a8, zS, zT, nK, zU, nL, bS int32
	var ez, zV, eA, zW, zX, eB, cD, cE, zY, zZ, z0, eC, z1, nM, z2, nN int32
	var nO, bT, eD, eE, eF, nP, z3, nQ, eG, eH, eI, eJ, eK, z4, hu, nR int32
	var cF, hv, cG, cH, cI, cJ, z5, nS, hw, z6, eL, eM, eN, eO, eP, eQ int32
	var z7, nT, eR, hx, hy, eS, eT, eU, z8, nU, z9, nV, eV, cK, eW, cL int32
	var eX, eY, eZ, e0, e1, e2, e3, e4, Aa, Ab, e5, Ac, cM, Ad, Ae, Af int32
	var Ag, Ah, cN, Ai, Aj, Ak, Al, Am, e6, nW, nX, e7, nY, An, Ao, Ap int32
	var Aq, Ar, As, At, cO, Au, Av, hz, nZ, n0, Aw, Ax, n1, n2, Ay, e8 int32
	var e9, fa, Az, n3, AA, AB, by, AC, AD, n4, AE, bz, AF, n5, n6, n7 int32
	var n8, AG, hA, n9, fb, AH, AI, AJ, AK, AL, fc, fd, fe, ff, AM, AN int32
	var AO, AP, AQ, AR, cP, AS, AT, AU, oa, AV, fg, AW, fh, AX, AY, AZ int32
	var hB, ob, oc, od, oe, of, hC, og, oh, oi, oj, ok, hD, ol, om, on int32
	var oo, op, oq, or, os, ot, hE, ou, ov, A0, A1, fi, fj, hF, fk, fl int32
	var fm, fn, fo, fp, bU, fq, fr, hG, fs, ft, fu, fv, fw, fx, fy, fz int32
	var fA, fB, fC, fD, A2, A3, ow, ah, a9, bV, aS, au, av, aw, ax, ay int32
	var az, aa, aA, bA, aB, ai, aC, aD, aj, aE, aF, aG, aH, aI, aJ, aK int32
	var A4, A5, fE, A6, A7, A8, ox, A9, hH, hI, oy, Ba, Bb, cQ, hJ, fF int32
	var Bc, oz, Bd, oA, Be, Bf, Bg, Bh, Bi, oB, Bj, Bk, fG, oC, Bl, Bm int32
	var Bn, Bo, Bp, Bq, Br, hK, Bs, Bt, Bu, fH, Bv, oD, Bw, Bx, fI, By int32
	var oE, Bz, BA, oF, oG, BB, BC, BD, BE, BF, BG, oH, BH, BI, BJ, oI int32
	var BK, oJ, fJ, BL, hL, hM, oK, oL, oM, oN, hN, hO, hP, BM, BN, BO int32
	var BP, BQ, BR, BS, BT, hQ, BU, BV, BW, BX, BY, BZ, B0, B1, oO, B2 int32
	var B3, B4, B5, B6, B7, B8, oP, B9, Ca, Cb, Cc, Cd, Ce, Cf, aT, aU int32
	var bB, bn, ba, bo, v, bp, aV, aL, aW, bb, aX, aY, aZ, ak, a0, a1 int32
	var al, am, a2, a3, a4, aM, a5, Cg, fK, Ch, Ci, oQ, hR, hS, Cj, Ck int32
	var oR, oS, Cl, oT, Cm, cR, cS, cT, fL, Cn, hT, oU, fM, hU, fN, hV int32
	var Co, Cp, hW, hX, hY, hZ, Cq, cU, Cr, Cs, Ct, Cu, Cv, cV, Cw, Cx int32
	var Cy, Cz, CA, h0, oV, h1, oW, h2, CB, CC, CD, CE, CF, CG, CH, oX int32
	var CI, CJ, h3, oY, oZ, h4, cW, o0, CK, h5, h6, h7, CL, h8, o1, fO int32
	var o2, CM, o3, h9, o4, CN, o5, o6, cX, ia, ib, ic, CO, o7, CP, CQ int32
	var CR, CS, o8, o9, CT, CU, CV, pa, CW, CX, CY, CZ, C0, C1, C2, C3 int32
	var cY, C4, C5, C6, C7, id, pb, ie, ig, ih, ii, C8, C9, fP, ij, ik int32
	var il, im, in, fQ, io, ip, iq, ir, is, fR, it, iu, iv, iw, ix, iy int32
	var iz, iA, iB, iC, iD, iE, Da, pc, Db, Dc, Dd, De, Df, Dg, Dh, bW int32
	var Di, Dj, Dk, Dl, Dm, Dn, Do, iF, Dp, pd, Dq, Dr, Ds, Dt, Du, Dv int32
	var Dw, iG, Dx, Dy, Dz, DA, DB, DC, DD, pe, DE, DF, iH, DG, pf, DH int32
	var DI, DJ, DK, DL, DM, DN, pg, DO, DP, DQ, DR, DS, DT, DU, ph, DV int32
	var DW, pi, iI, DX, pj, DY, DZ, pk, pl, D0, D1, D2, D3, D4, pm, D5 int32
	var D6, D7, D8, D9, Ea, Eb, iJ, iK, Ec, w, x, y, z, A, B, C int32
	var D, E, F, G, H, I, J, K, L, N, O, P, Q, R, S, T int32
	var U, V, Ed, Ee, Ef, Eg, Eh, Ei, r, Ej, Ek, El int32
	_, _, _, _, _ = re, tn, vf, CP, DH
	s = 0
	pn = m.G1
	if pn == 2 {
		goto an
	}
	a6 = l0
	iL = l1
	iM = s
	iN = s
	iO = s
	iP = s
	iQ = s
	iR = s
	iS = s
	iT = s
	iU = s
	iV = s
	iW = s
	iX = s
	iY = s
	iZ = s
	i0 = s
	i1 = s
	i2 = s
	i3 = s
	i4 = s
	i5 = s
	i6 = s
	i7 = s
ao:
	pQ = m.G1
	if pQ == 2 {
		goto ap
	}
	i8 = s
aq:
	pX = m.G1
	if pX == 0 {
		goto ar
	}
	fS = iM
	fT = iN
	fU = iQ
	fV = iV
	jc = i1
as:
	p0 = m.G1
	if p0 == 0 {
		goto at
	}
	je = fS
	jf = iS
	jg = fV
	jh = iZ
	ji = i0
	jj = i2
	jk = i5
	jl = i6
	jm = i7
au:
	ae = a6
	i = iL
	jn = je
	cZ = fT
	jo = iO
	jp = iP
	c = fU
	jq = iR
	j = i8
	d = jf
	an = iT
	jr = iU
	bq = jg
	ao = iW
	ap = iX
	js = iY
	e = jh
	g = ji
	k = jc
	l = jj
	aq = i3
	ar = i4
	n = jk
	o = jl
	h = jm
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p2 = m.G1
	if p2 == 0 {
		goto aw
	}
	c1 = jn
	fX = cZ
	bd = jo
	be = jp
	br = jq
	as = jr
	f = js
ax:
	p8 = m.G1
	if p8 == 0 {
		goto ay
	}
	c2 = c1
	c3 = fX
az:
	p9 = m.G1
	if p9 == 0 {
		goto aA
	}
	c4 = c3
aB:
	qa = m.G1
	jw = 0
	if base.B2i32(qa == jw)|base.B2i32(j == jw) != 0 {
		goto aC
	}
aD:
	qL = m.G1
	if qL == 0 {
		goto aE
	}
	jS = c4
aF:
	dc = jS
n:
	qQ = m.G1
	if qQ == 0 {
		goto aG
	}
	dd = c2
	bD = dc
aH:
	qR = m.G1
	if dd != 0 {
		goto aI
	}
	jT = 1
aJ:
	if jT != 0 {
		goto aK
	}
aL:
	ta = m.G1
	if ta != 0 {
		goto aM
	}
	dp = base.B2i32(bD == 0)
aN:
	tb = m.G1
	if tb == 0 {
		goto aO
	}
	dq = dp
aP:
	te = m.G1
	if te == 0 {
		goto aQ
	}
	kY = dq
	dr = bD
aR:
	kZ = kY
	k0 = br
	ds = bq
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tg = m.G1
	if tg == 0 {
		goto aT
	}
	du = kZ
	dv = k0
aU:
	tp = m.G1
	if base.B2i32(tp == 0)|base.B2i32(j == 2) != 0 {
		goto aV
	}
	dY = du
aW:
	xI = m.G1
	if xI == 0 {
		goto aX
	}
	l8 = dY
	l9 = dv
aY:
	xJ = m.G1
	if xJ == 0 {
		goto aZ
	}
	mb = l8
a0:
	mc = mb
	md = dr
	g5 = l9
	cj = ds
a1:
	xL = m.G1
	if xL == 0 {
		goto a2
	}
	mf = mc
	mg = md
	ck = bd
	mh = g5
a3:
	aQ = mf
	mi = mg
	mj = be
	mk = mh
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xN = m.G1
	if xN == 0 {
		goto a5
	}
	d0 = mi
	cl = mj
	d1 = mk
a6:
	xP = m.G1
	if base.B2i32(xP == 0)|base.B2i32(j == 3) != 0 {
		goto a7
	}
	mq = d0
a8:
	xS = m.G1
	if xS == 0 {
		goto a9
	}
	ms = aQ
	mt = mq
ba:
	xT = m.G1
	if xT == 0 {
		goto bb
	}
	mv = ms
bc:
	g8 = mv
	cm = mt
	bJ = ck
	cn = cl
	co = d1
	bK = cj
w:
	xV = m.G1
	if xV == 0 {
		goto bd
	}
	my = g8
	mz = cm
	mA = cn
	mB = co
	mC = ap
be:
	cq = ae
	cr = my
	bu = mz
	cs = bJ
	d5 = mA
	mD = mB
	d6 = an
	ct = as
	cu = bK
	cv = ao
	t = mC
	d7 = aq
	d8 = ar
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xZ = m.G1
	if xZ == 0 {
		goto bg
	}
	mM = cr
	mN = bu
	mO = d5
	u = mD
	af = d6
	mP = cu
	ac = d7
	Y = d8
bh:
	a7 = cq
	mQ = mM
	bx = mN
	bh = cs
	mR = mO
	bi = ct
	hb = mP
	bj = cv
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x6 = m.G1
	if x6 == 0 {
		goto bj
	}
	hc = mQ
	p = mR
	Z = hb
bk:
	x7 = m.G1
	if x7 == 0 {
		goto bl
	}
	eb = a7
	hd = hc
bm:
	ye = m.G1
	if base.B2i32(ye == 0)|base.B2i32(j == 4) != 0 {
		goto bn
	}
bo:
	yg = m.G1
	if yg == 0 {
		goto bp
	}
	cx = eb
	ec = hd
o:
	yh = m.G1
	if yh == 0 {
		goto bq
	}
	m2 = ec
	m3 = bx
br:
	aR = cx
	X = m2
	m4 = m3
	m5 = bh
	ed = bi
	bL = bj
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yi = m.G1
	if yi == 0 {
		goto bt
	}
	he = m4
	cy = m5
bu:
	yj = m.G1
	if yj == 0 {
		goto bv
	}
	ee = he
bw:
	yl = m.G1
	if yl == 0 {
		goto bx
	}
	hh = ee
	bM = ed
by:
	ym = m.G1
	if base.B2i32(ym == 0)|base.B2i32(j == 5) != 0 {
		goto bz
	}
	bk = cy
bA:
	yU = m.G1
	if yU == 0 {
		goto bB
	}
	bN = hh
	ei = bL
bC:
	yX = m.G1
	if yX == 0 {
		goto bD
	}
	ek = bk
	cz = bM
	cA = ei
bE:
	y0 = m.G1
	if base.B2i32(y0 == 0)|base.B2i32(j == 6) != 0 {
		goto bF
	}
	el = ek
bG:
	y3 = m.G1
	if y3 == 0 {
		goto bH
	}
	nm = bN
	nn = el
bI:
	bO = nm
	em = nn
	en = cz
	eo = cA
p:
	if bO != 0 {
		goto bJ
	}
	no = X + 16
bK:
	y5 = m.G1
	if y5 != 0 {
		goto bL
	}
	np = no
bM:
	hk = bO
	ep = en
	eq = eo
	er = np
x:
	y6 = m.G1
	if y6 == 0 {
		goto bN
	}
	ns = hk
	nt = er
bO:
	es = ns
	hl = nt
	bl = ep
	bm = eq
bP:
	y7 = m.G1
	if base.B2i32(y7 == 0)|base.B2i32(j == 7) != 0 {
		goto bQ
	}
	ad = es
bR:
	za = m.G1
	if za == 0 {
		goto bS
	}
	et = aR
	hm = X
	hn = hl
bT:
	ze = m.G1
	if base.B2i32(ze == 0)|base.B2i32(j == 8) != 0 {
		goto bU
	}
bV:
	zg = m.G1
	if zg == 0 {
		goto bW
	}
	bP = et
	at = hm
	ho = ad
	cC = hn
	eu = bl
	bQ = bm
y:
	zh = m.G1
	if zh == 0 {
		goto bX
	}
	ev = ho
bY:
	zj = m.G1
	if zj == 0 {
		goto bZ
	}
	hr = ev
	bR = eu
b0:
	zk = m.G1
	if base.B2i32(zk == 0)|base.B2i32(j == 9) != 0 {
		goto b1
	}
	a8 = cC
b2:
	zS = m.G1
	if zS == 0 {
		goto b3
	}
	bS = hr
	ez = bQ
b4:
	zV = m.G1
	if zV == 0 {
		goto b5
	}
	eB = a8
	cD = bR
	cE = ez
b6:
	zY = m.G1
	if base.B2i32(zY == 0)|base.B2i32(j == 10) != 0 {
		goto b7
	}
	eC = eB
b8:
	z1 = m.G1
	if z1 == 0 {
		goto b9
	}
	nN = bS
	nO = eC
ca:
	bT = nN
	eD = nO
	eE = cD
	eF = cE
q:
	if bT != 0 {
		goto cb
	}
	nP = at + 16
cc:
	z3 = m.G1
	if z3 != 0 {
		goto cd
	}
	nQ = nP
ce:
	eG = bT
	eH = eD
	eI = eE
	eJ = eF
	eK = nQ
z:
	z4 = m.G1
	if z4 == 0 {
		goto cf
	}
	nR = eK
cg:
	cF = bP
	hv = nR
	cG = eG
	cH = eH
	cI = eI
	cJ = eJ
A:
	z5 = m.G1
	if z5 == 0 {
		goto ch
	}
	hw = hv
ci:
	z6 = m.G1
	if z6 == 0 {
		ah = cF
		a9 = i
		bV = hw
		aS = cG
		au = cH
		av = p
		aw = c
		ax = u
		ay = j
		az = d
		aa = af
		aA = cI
		bA = Z
		aB = cJ
		ai = t
		aC = f
		aD = e
		aj = g
		aE = k
		aF = l
		aG = ac
		aH = Y
		aI = n
		aJ = o
		aK = h
		goto b
	}
	eL = cF
	eM = hw
	eN = cG
	eO = cH
	eP = cI
	eQ = cJ
B:
	z7 = m.G1
	if i != 0 {
		goto cj
	}
	nT = 1
ck:
	if nT == 0 {
		ah = eL
		a9 = i
		bV = eM
		aS = eN
		au = eO
		av = p
		aw = c
		ax = u
		ay = j
		az = d
		aa = af
		aA = eP
		bA = Z
		aB = eQ
		ai = t
		aC = f
		aD = e
		aj = g
		aE = k
		aF = l
		aG = ac
		aH = Y
		aI = n
		aJ = o
		aK = h
		goto b
	}
	eR = eL
	hx = eM
	hy = eN
	eS = eO
	eT = eP
	eU = eQ
C:
	z8 = m.G1
	if z8 == 0 {
		goto cl
	}
	nV = eR
	eV = hx
	cK = hy
	eW = eS
	cL = p
	eX = u
	eY = af
	eZ = eT
	e0 = Z
	e1 = eU
	e2 = t
	e3 = ac
	e4 = Y
cm:
	Aa = m.G1
	if Aa == 0 {
		goto cn
	}
	e5 = nV
co:
	Ac = m.G1
	if base.B2i32(Ac == 0)|base.B2i32(j == 11) != 0 {
		goto cp
	}
	fg = e5
cq:
	AW = m.G1
	if AW != 0 {
		goto cr
	}
	fh = c + 4
cs:
	AX = m.G1
	if base.B2i32(AX == 0)|base.B2i32(j == 12) != 0 {
		goto ct
	}
cu:
	AZ = m.G1
	if AZ == 0 {
		goto cv
	}
	hB = fg
	ob = fh
	oc = eV
	od = cK
	oe = eW
	of = cL
	hC = c
	og = eX
	oh = j
	oi = d
	oj = eY
	ok = eZ
	hD = e0
	ol = e1
	om = e2
	on = f
	oo = e
	op = g
	oq = k
	or = l
	os = e3
	ot = e4
	hE = n
	ou = o
	ov = h
cw:
	A0 = m.G1
	if A0 == 0 {
		goto cx
	}
	fi = hB
	fj = ob
	hF = oc
	fk = od
	fl = oe
	fm = of
	fn = hC
	fo = og
	fp = oh
	bU = oi
	fq = oj
	fr = ok
	hG = hD
	fs = ol
	ft = om
	fu = on
	fv = oo
	fw = op
	fx = oq
	fy = or
	fz = os
	fA = ot
	fB = hE
	fC = ou
	fD = ov
D:
	A2 = m.G1
	if A2 == 0 {
		goto cy
	}
	ah = fi
	a9 = fj
	bV = hF
	aS = fk
	au = fl
	av = fm
	aw = fn
	ax = fo
	ay = fp
	az = bU
	aa = fq
	aA = fr
	bA = hG
	aB = fs
	ai = ft
	aC = fu
	aD = fv
	aj = fw
	aE = fx
	aF = fy
	aG = fz
	aH = fA
	aI = fB
	aJ = fC
	aK = fD
b:
	A4 = m.G1
	if A4 == 0 {
		goto cz
	}
	fE = bV
cA:
	A6 = m.G1
	if base.B2i32(A6 == 0)|base.B2i32(ay == 13) != 0 {
		goto cB
	}
	ox = fE
cC:
	A9 = m.G1
	if A9 == 0 {
		goto cD
	}
	cQ = a9
	hJ = ox
	fF = bA
cE:
	Bc = m.G1
	if cQ != 0 {
		goto cF
	}
	oz = 1
cG:
	if oz != 0 {
		goto cH
	}
	fJ = aa
cI:
	BL = m.G1
	if BL == 0 {
		goto cJ
	}
	hN = ah
	hO = hJ
	hP = aS
cK:
	BM = m.G1
	if base.B2i32(BM == 0)|base.B2i32(ay == 15) != 0 {
		goto cL
	}
cM:
	Cf = m.G1
	if Cf == 0 {
		goto cN
	}
	aT = hN
	aU = cQ
	bB = hO
	bn = hP
	ba = au
	bo = av
	v = aw
	bp = ax
	aV = ay
	aL = az
	aW = fJ
	bb = aA
	aX = fF
	aY = aB
	aZ = ai
	ak = aC
	a0 = aD
	a1 = aj
	al = aE
	am = aF
	a2 = aG
	a3 = aH
	a4 = aI
	aM = aJ
	a5 = aK
c:
	Cg = m.G1
	if Cg == 0 {
		goto cO
	}
	fK = bB
cP:
	Ch = m.G1
	if Ch == 0 {
		goto cQ
	}
	cR = fK
	cS = bn
	cT = bo
	fL = bp
cR:
	Cn = m.G1
	if Cn == 0 {
		goto cS
	}
	fM = cS
	hU = ba
	fN = fL
	hV = bb
cT:
	Co = m.G1
	if base.B2i32(Co == 0)|base.B2i32(aV == 16) != 0 {
		goto cU
	}
cV:
	hW = fM
	hX = hU
	hY = fN
	hZ = hV
cW:
	Cq = m.G1
	if base.B2i32(Cq == 0)|base.B2i32(aV == 17) != 0 {
		goto cX
	}
cY:
	id = cR
	pb = hW
	ie = hX
	ig = cT
	ih = hY
	ii = hZ
cZ:
	C8 = m.G1
	if C8 == 0 {
		goto c0
	}
	fP = aT
	ij = aU
	ik = id
	il = pb
	im = ie
	in = ig
	fQ = v
	io = ih
	ip = aV
	iq = aL
	ir = aW
	is = ii
	fR = aX
	it = aY
	iu = aZ
	iv = ak
	iw = a0
	ix = a1
	iy = al
	iz = am
	iA = a2
	iB = a3
	iC = a4
	iD = aM
	iE = a5
E:
	Da = m.G1
	if base.B2i32(Da == 0)|base.B2i32(ip == 18) != 0 {
		goto c1
	}
c2:
	Eb = m.G1
	if Eb == 0 {
		goto c3
	}
	iJ = fQ
	iK = fR
F:
	Ec = m.G1
	if Ec == 0 {
		goto c4
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	po = m.G2
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(po))) = pq - 96
	pr = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(pr)))
	ps = *(*int32)(unsafe.Add(a, uint32(q)))
	pt = *(*int32)(unsafe.Add(a, uint32(q)+8))
	pu = *(*int32)(unsafe.Add(a, uint32(q)+12))
	pv = *(*int32)(unsafe.Add(a, uint32(q)+16))
	pw = *(*int32)(unsafe.Add(a, uint32(q)+20))
	px = *(*int32)(unsafe.Add(a, uint32(q)+24))
	py = *(*int32)(unsafe.Add(a, uint32(q)+28))
	pz = *(*int32)(unsafe.Add(a, uint32(q)+32))
	pA = *(*int32)(unsafe.Add(a, uint32(q)+36))
	pB = *(*int32)(unsafe.Add(a, uint32(q)+40))
	pC = *(*int32)(unsafe.Add(a, uint32(q)+44))
	pD = *(*int32)(unsafe.Add(a, uint32(q)+48))
	pE = *(*int32)(unsafe.Add(a, uint32(q)+52))
	pF = *(*int32)(unsafe.Add(a, uint32(q)+56))
	pG = *(*int32)(unsafe.Add(a, uint32(q)+60))
	pH = *(*int32)(unsafe.Add(a, uint32(q)+64))
	pI = *(*int32)(unsafe.Add(a, uint32(q)+68))
	pJ = *(*int32)(unsafe.Add(a, uint32(q)+72))
	pK = *(*int32)(unsafe.Add(a, uint32(q)+76))
	pL = *(*int32)(unsafe.Add(a, uint32(q)+80))
	pM = *(*int32)(unsafe.Add(a, uint32(q)+84))
	pN = *(*int32)(unsafe.Add(a, uint32(q)+88))
	pO = *(*int32)(unsafe.Add(a, uint32(q)+92))
	pP = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a6 = ps
	iL = pP
	iM = pt
	iN = pu
	iO = pv
	iP = pw
	iQ = px
	iR = py
	iS = pz
	iT = pB
	iU = pA
	iV = pC
	iW = pD
	iX = pE
	iY = pF
	iZ = pG
	i0 = pH
	i1 = pI
	i2 = pJ
	i3 = pK
	i4 = pL
	i5 = pM
	i6 = pN
	i7 = pO
	goto ao
a:
	Ed = m.G2
	Ee = *(*int32)(unsafe.Add(a, uint32(Ed)))
	*(*int32)(unsafe.Add(a, uint32(Ee))) = V
	Ef = m.G2
	Eg = m.G2
	Eh = *(*int32)(unsafe.Add(a, uint32(Eg)))
	*(*int32)(unsafe.Add(a, uint32(Ef))) = Eh + 4
	Ei = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(Ei)))
	*(*int32)(unsafe.Add(a, uint32(r))) = w
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = H
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = I
	*(*int32)(unsafe.Add(a, uint32(r)+52)) = J
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = K
	*(*int32)(unsafe.Add(a, uint32(r)+60)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = N
	*(*int32)(unsafe.Add(a, uint32(r)+68)) = O
	*(*int32)(unsafe.Add(a, uint32(r)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(r)+76)) = Q
	*(*int32)(unsafe.Add(a, uint32(r)+80)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+84)) = S
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = T
	*(*int32)(unsafe.Add(a, uint32(r)+92)) = U
	Ej = m.G2
	Ek = m.G2
	El = *(*int32)(unsafe.Add(a, uint32(Ek)))
	*(*int32)(unsafe.Add(a, uint32(Ej))) = El + 96
	m.StepsLeft = b
	return 0
ap:
	pR = m.G2
	pS = m.G2
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	*(*int32)(unsafe.Add(a, uint32(pR))) = pT - 4
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	i8 = pW
	goto aq
ar:
	pY = m.G0
	i9 = pY - 48
	m.G0 = i9
	ja = a6 + 24
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(jb+84))))
	fS = pZ
	fT = jb
	fU = i9
	fV = 0
	jc = ja
	goto as
at:
	if fS != 0 {
		iJ = fU
		iK = fV
		goto F
	}
	jd = fT + 76
	p1 = *(*int32)(unsafe.Add(a, uint32(jd)))
	je = jd
	jf = a6 + 160
	jg = 0
	jh = a6 + 212
	ji = a6 + 180
	jj = a6 + 164
	jk = p1
	jl = a6 + 161
	jm = a6 + 184
	goto au
aw:
	c0 = cZ + 16
	p3 = *(*int32)(unsafe.Add(a, uint32(c0)))
	fW = cZ + 20
	bc = p3
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(fW)))
	bC = *(*int32)(unsafe.Add(a, uint32(c0)))
	p5 = base.B2i32(bc == bC)
	if bc == bC {
		goto c6
	}
	jt = bC
c7:
	*(*int32)(unsafe.Add(a, uint32(c0))) = jt
	p6 = base.B2i32(bC != bc)
	if bC != bc {
		bc = bC
		goto c5
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(fW)))
	ju = bc & (p7 ^ -1)
	c1 = base.B2i32(ju == 0)
	fX = bc
	bd = fW
	be = c0
	br = p6
	as = p5
	f = ju
	goto ax
c6:
	jt = p4 & bc
	goto c7
ay:
	if c1 != 0 {
		hB = ae
		ob = i
		oc = c1
		od = fX
		oe = bd
		of = be
		hC = c
		og = br
		oh = j
		oi = d
		oj = an
		ok = as
		hD = bq
		ol = ao
		om = ap
		on = f
		oo = e
		op = g
		oq = k
		or = l
		os = aq
		ot = ar
		hE = n
		ou = o
		ov = h
		goto cw
	}
	c2 = f & 4
	c3 = base.B2i32(f&32 == 0)
	goto az
aA:
	if c3 != 0 {
		dc = c3
		goto n
	}
	jv = *(*int32)(unsafe.Add(a, _consts[18]))
	if jv != 0 {
		dc = jv
		goto n
	}
	c4 = c + 4
	goto aB
aC:
	bX = 0
	qb = m.G1
	if qb == 2 {
		goto c8
	}
	c6 = c4
	jx = bX
	jy = bX
	jz = bX
c9:
	qk = m.G1
	if qk == 2 {
		goto da
	}
	jA = bX
db:
	qr = m.G1
	if qr == 0 {
		goto dc
	}
	jG = bX
	c8 = jx
	jH = jy
	c9 = jz
dd:
	qv = m.G1
	if qv == 0 {
		goto de
	}
	f0 = jH
df:
	qy = m.G1
	jO = 0
	if base.B2i32(qy == jO)|base.B2i32(jA == jO) != 0 {
		goto dg
	}
G:
	qA = m.G1
	if qA == 0 {
		goto dh
	}
H:
	qK = m.G1
	if qK == 1 {
		w = ae
		x = i
		y = c2
		z = c4
		A = bd
		B = be
		C = c
		D = br
		E = d
		F = an
		G = as
		H = bq
		I = ao
		J = ap
		K = f
		L = e
		N = g
		O = k
		P = l
		Q = aq
		R = ar
		S = n
		T = o
		U = h
		V = 0
		goto a
	}
	goto aD
c8:
	qc = m.G2
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = qe - 16
	qf = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(qf)))
	qg = *(*int32)(unsafe.Add(a, uint32(c5)))
	qh = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	qi = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	qj = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	c6 = qg
	jx = qj
	jy = qh
	jz = qi
	goto c9
di:
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = 0
	qD = m.G2
	qE = m.G2
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	*(*int32)(unsafe.Add(a, uint32(qD))) = qF + 4
	qG = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(qG)))
	*(*int32)(unsafe.Add(a, uint32(da))) = c6
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = f0
	*(*int32)(unsafe.Add(a, uint32(da)+8)) = c9
	*(*int32)(unsafe.Add(a, uint32(da)+12)) = c8
	qH = m.G2
	qI = m.G2
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	*(*int32)(unsafe.Add(a, uint32(qH))) = qJ + 16
	goto H
da:
	ql = m.G2
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = qn - 4
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	jA = qq
	goto db
dc:
	qs = m.G0
	fY = qs - 16
	m.G0 = fY
	jB = *(*int32)(unsafe.Add(a, _consts[17]))
	jC = *(*int32)(unsafe.Add(a, _consts[18]))
	if jC != 0 {
		c7 = jC
		goto I
	}
	jD = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(fY)+8)) = jD
	jE = 0
	jF = *(*int32)(unsafe.Add(a, uint32(jD+28)))
	if jF == jE {
		c7 = jE
		goto I
	}
	qt = *(*int32)(unsafe.Add(a, uint32(jF+12)))
	c7 = qt
I:
	qu = *(*int32)(unsafe.Add(a, uint32(jB+44)))
	jG = base.B2i32(c7 != qu)
	c8 = fY
	jH = c7
	c9 = jB
	goto dd
de:
	if jG == 0 {
		goto dj
	}
	jK = *(*int32)(unsafe.Add(a, _consts[18]))
	if jK != 0 {
		fZ = jK
		goto J
	}
	jL = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(c8)+12)) = jL
	jM = 0
	jN = *(*int32)(unsafe.Add(a, uint32(jL+28)))
	if jN == jM {
		fZ = jM
		goto J
	}
	qx = *(*int32)(unsafe.Add(a, uint32(jN+12)))
	fZ = qx
J:
	f0 = fZ
	goto df
dj:
	jI = c9 + 48
	qw = *(*int32)(unsafe.Add(a, uint32(jI)))
	jJ = qw + 1
	*(*int32)(unsafe.Add(a, uint32(jI))) = jJ
	*(*int32)(unsafe.Add(a, uint32(c6))) = jJ
	goto G
dg:
	m.StepsLeft = b - 1
	Fn9054(m, f0, c9, c6)
	a = m.M
	b = m.StepsLeft
	qz = m.G1
	if qz == 1 {
		goto di
	}
	goto G
dh:
	m.G0 = c8 + 16
	goto H
aE:
	jP = *(*int32)(unsafe.Add(a, _consts[18]))
	if jP != 0 {
		dc = jP
		goto n
	}
	jQ = c + 4
	db = *(*int32)(unsafe.Add(a, _consts[17]))
	qM = *(*int32)(unsafe.Add(a, uint32(db+184)))
	qN = *(*int32)(unsafe.Add(a, uint32(db+44)))
	if qM == qN {
	}
	f1 = db + 48
	qO = *(*int32)(unsafe.Add(a, uint32(f1)))
	jR = qO - 1
	*(*int32)(unsafe.Add(a, uint32(f1))) = jR
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jR
	qP = *(*int32)(unsafe.Add(a, uint32(f1)))
	if qP == 0 {
		goto dk
	}
dl:
	jS = jQ
	goto aF
dk:
	*(*int32)(unsafe.Add(a, uint32(db+44))) = 0
	goto dl
aG:
	dd = base.B2i32(c2 == 0)
	bD = f & 8
	goto aH
aI:
	jT = qR
	goto aJ
aK:
	qS = m.G1
	if base.B2i32(qS == 0)|base.B2i32(j == 1) != 0 {
		goto dm
	}
dn:
	goto aL
dm:
	bE = 0
	qT = m.G1
	if qT == 2 {
		goto do
	}
	jU = bE
	jV = bE
	jW = bE
	jX = bE
	jY = bE
dp:
	q3 = m.G1
	if q3 == 2 {
		goto dq
	}
	bZ = bE
dr:
	ra = m.G1
	if ra == 0 {
		goto ds
	}
	f5 = jU
	bf = jV
	bF = jW
	W = jX
	b0 = jY
dt:
	rm = m.G1
	kc = 0
	if base.B2i32(rm == kc)|base.B2i32(bZ == kc) != 0 {
		goto du
	}
	bG = f5
dv:
	rp = m.G1
	if rp == 0 {
		goto dw
	}
dx:
	rq = m.G1
	if base.B2i32(rq == 0)|base.B2i32(bZ == 1) != 0 {
		goto dy
	}
	f8 = bG
dz:
	rW = m.G1
	if rW != 0 {
		goto dA
	}
	de = base.B2i32(f8 == 0)
dB:
	rX = m.G1
	if rX == 0 {
		goto dC
	}
	b1 = de
dD:
	rZ = m.G1
	if base.B2i32(rZ == 0)|base.B2i32(bZ == 2) != 0 {
		goto dE
	}
	kB = bF
dF:
	sz = m.G1
	if sz == 0 {
		gf = b1
		gg = b0
		goto K
	}
	kC = b1
	kD = kB
dG:
	sA = m.G1
	if sA == 0 {
		goto dH
	}
	kF = kC
	kG = kD
dI:
	kH = kF
	kI = kG
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sC = m.G1
	if sC == 0 {
		goto dK
	}
	di = kH
	dj = kI
dL:
	sF = m.G1
	if base.B2i32(sF == 0)|base.B2i32(bZ == 3) != 0 {
		goto dM
	}
dN:
	sH = m.G1
	if sH == 0 {
		goto dO
	}
	kM = di
dP:
	sI = m.G1
	if sI == 0 {
		goto dQ
	}
	kN = kM
	kO = b0
dR:
	gf = kN
	gg = kO
K:
	sL = m.G1
	if sL == 0 {
		goto dS
	}
L:
	kX = 1
	s9 = m.G1
	if s9 == kX {
		w = ae
		x = i
		y = dd
		z = bD
		A = bd
		B = be
		C = c
		D = br
		E = d
		F = an
		G = as
		H = bq
		I = ao
		J = ap
		K = f
		L = e
		N = g
		O = k
		P = l
		Q = aq
		R = ar
		S = n
		T = o
		U = h
		V = kX
		goto a
	}
	goto dn
do:
	qU = m.G2
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(qU))) = qW - 20
	qX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(qX)))
	qY = *(*int32)(unsafe.Add(a, uint32(bY)))
	qZ = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	q0 = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	q1 = *(*int32)(unsafe.Add(a, uint32(bY)+16))
	q2 = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	jU = qY
	jV = q2
	jW = q1
	jX = qZ
	jY = q0
	goto dp
e:
	s0 = m.G2
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)))
	*(*int32)(unsafe.Add(a, uint32(s1))) = do
	s2 = m.G2
	s3 = m.G2
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	*(*int32)(unsafe.Add(a, uint32(s2))) = s4 + 4
	s5 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(s5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = dm
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = b0
	*(*int32)(unsafe.Add(a, uint32(b4)+16)) = dn
	s6 = m.G2
	s7 = m.G2
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)))
	*(*int32)(unsafe.Add(a, uint32(s6))) = s8 + 20
	goto L
dq:
	q4 = m.G2
	q5 = m.G2
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	*(*int32)(unsafe.Add(a, uint32(q4))) = q6 - 4
	q7 = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	bZ = q9
	goto dr
ds:
	rb = m.G0
	ag = rb - 48
	m.G0 = ag
	bs = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bs
	f2 = bs + 20
	rc = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(ag)+44)) = rc & 12
	jZ = bs + 76
	rd = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(ag)+40)) = rd
	re = 18739780
	rf = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+36)) = rf
	j0 = bs + 28
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	if j1 != 0 {
		goto dT
	}
	j2 = 0
dU:
	j3 = j2 + 244
	rh = *(*int32)(unsafe.Add(a, uint32(j3)))
	j4 = 0
	*(*int32)(unsafe.Add(a, uint32(j3))) = j4
	*(*int32)(unsafe.Add(a, uint32(jZ))) = 2
	ri = *(*int32)(unsafe.Add(a, uint32(ag)+36))
	*(*int32)(unsafe.Add(a, uint32(ag)+36)) = rh | ri
	rj = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = 12
	*(*int32)(unsafe.Add(a, uint32(f2))) = rj | f3
	*(*int32)(unsafe.Add(a, uint32(ag)+32)) = bs
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = 10
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(bs+f3)))
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(j0)))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6+16)))
	f4 = *(*int32)(unsafe.Add(a, uint32(j7+44)))
	j8 = *(*int32)(unsafe.Add(a, uint32(j6+f3)))
	rk = base.B2i32(f4 != j8)
	if f4 != j8 {
		goto dV
	}
	j9 = j7 + 48
	rl = *(*int32)(unsafe.Add(a, uint32(j9)))
	ka = j9
	kb = rl
dW:
	*(*int32)(unsafe.Add(a, uint32(ag)+28)) = kb
	f5 = ka
	bf = bs
	bF = f4
	W = ag
	b0 = j5
	goto dt
dT:
	rg = *(*int32)(unsafe.Add(a, uint32(j1+12)))
	j2 = rg
	goto dU
dV:
	ka = rk
	kb = 0
	goto dW
du:
	m.StepsLeft = b - 1
	rn = Fn4561(m, 24600)
	a = m.M
	b = m.StepsLeft
	ro = m.G1
	if ro == 1 {
		dm = f5
		dn = bF
		do = 0
		goto e
	}
	bG = rn
	goto dv
dw:
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[50]))) = 0
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = bG
	goto dx
dy:
	rr = m.G1
	if rr == 2 {
		goto dX
	}
	ab = bG
	ke = 0
dY:
	ry = m.G0
	rz = m.G1
	if rz != 0 {
		goto dZ
	}
	f6 = ry
d0:
	rA = m.G1
	rB = m.G1
	if rB == 2 {
		goto d1
	}
	kf = 0
d2:
	if base.B2i32(rA == 0)|base.B2i32(kf == 0) != 0 {
		goto d3
	}
	kh = ab
d4:
	rL = m.G1
	if rL == 0 {
		goto d5
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	kk = 1
	rV = m.G1
	if rV == kk {
		dm = bG
		dn = bF
		do = kk
		goto e
	}
	f8 = kj
	goto dz
d6:
	rM = m.G2
	rN = *(*int32)(unsafe.Add(a, uint32(rM)))
	*(*int32)(unsafe.Add(a, uint32(rN))) = 0
	rO = m.G2
	rP = m.G2
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	*(*int32)(unsafe.Add(a, uint32(rO))) = rQ + 4
	rR = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(rR)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = ab
	*(*int32)(unsafe.Add(a, uint32(ki)+4)) = f6
	rS = m.G2
	rT = m.G2
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	*(*int32)(unsafe.Add(a, uint32(rS))) = rU + 8
	kj = 0
	goto M
dX:
	rs = m.G2
	rt = m.G2
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	*(*int32)(unsafe.Add(a, uint32(rs))) = ru - 8
	rv = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(rv)))
	rw = *(*int32)(unsafe.Add(a, uint32(kd)))
	rx = *(*int32)(unsafe.Add(a, uint32(kd)+4))
	ab = rw
	ke = rx
	goto dY
dZ:
	f6 = ke
	goto d0
d1:
	rC = m.G2
	rD = m.G2
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	*(*int32)(unsafe.Add(a, uint32(rC))) = rE - 4
	rF = m.G2
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	kf = rH
	goto d2
d3:
	rI = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[50])))
	switch rI {
	case 0:
		goto d7
	case 1:
		goto d8
	default:
	case 3:
		goto d9
	}
	m.StepsLeft = b - 1
	Fn9721(m, 16981085, 16908010, 108, 16851228)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r:
	rK = m.G1
	if rK == 1 {
		goto d6
	}
	kh = f7
	goto d4
d7:
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[51]))) = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = ab
	*(*int32)(unsafe.Add(a, uint32(ab+4))) = ab + 24584
	*(*int32)(unsafe.Add(a, uint32(ab))) = ab + 8
	*(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[53]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[54])) = ab
	m.StepsLeft = b - 1
	Fn9847(m, ab)
	a = m.M
	b = m.StepsLeft
	f7 = -1
	goto r
d9:
	m.StepsLeft = b - 1
	Fn9848(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[50]))) = 2
	*(*int32)(unsafe.Add(a, _consts[52])) = 0
	rJ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[53])))
	f7 = rJ
	goto r
d8:
	m.StepsLeft = b - 1
	Fn9848(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[50]))) = 2
	kg = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = kg
	f7 = kg
	goto r
d5:
	m.G0 = f6
	kj = kh
	goto M
dA:
	de = f8
	goto dB
dC:
	if de != 0 {
		kC = de
		kD = bF
		goto dG
	}
	rY = *(*int32)(unsafe.Add(a, uint32(W)+32))
	b1 = rY
	goto dD
dE:
	b2 = 0
	r0 = m.G1
	if r0 == 2 {
		goto ea
	}
	dg = b1
	kl = b2
	km = b2
	kn = b2
eb:
	r9 = m.G1
	if r9 == 2 {
		goto ec
	}
	ko = b2
ed:
	sg = m.G1
	sh = m.G1
	if sh != 0 {
		goto ee
	}
	kp = 12
	kq = *(*int32)(unsafe.Add(a, uint32(dg+kp)))
	kr = 16
	ks = kq + kr
	si = *(*int32)(unsafe.Add(a, uint32(ks)))
	kt = 0
	*(*int32)(unsafe.Add(a, uint32(ks))) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(dg+28)))
	kv = *(*int32)(unsafe.Add(a, uint32(ku+kr)))
	sj = *(*int32)(unsafe.Add(a, uint32(kv+44)))
	sk = *(*int32)(unsafe.Add(a, uint32(ku+kp)))
	if sj == sk {
		goto ef
	}
	f9 = kt
eg:
	kw = *(*int32)(unsafe.Add(a, uint32(kq+20)))
	ga = si
	gb = kw
	gc = f9
	kx = base.B2i32(f9 == kw)
eh:
	if kx != 0 {
		goto ei
	}
	ky = 1
ej:
	gd = 0
	sm = m.G1
	if base.B2i32(sm == gd)|base.B2i32(ko == gd) != 0 {
		goto ek
	}
	kz = gd
el:
	if kz != 0 {
		goto em
	}
en:
	so = m.G1
	if so == 0 {
		goto eo
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	sy = m.G1
	if sy == 1 {
		dm = b1
		dn = bF
		do = 2
		goto e
	}
	kB = kA
	goto dF
ea:
	r1 = m.G2
	r2 = m.G2
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	*(*int32)(unsafe.Add(a, uint32(r1))) = r3 - 16
	r4 = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(r4)))
	r5 = *(*int32)(unsafe.Add(a, uint32(df)))
	r6 = *(*int32)(unsafe.Add(a, uint32(df)+4))
	r7 = *(*int32)(unsafe.Add(a, uint32(df)+8))
	r8 = *(*int32)(unsafe.Add(a, uint32(df)+12))
	dg = r5
	kl = r8
	km = r6
	kn = r7
	goto eb
ep:
	sp = m.G2
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	*(*int32)(unsafe.Add(a, uint32(sq))) = 0
	sr = m.G2
	ss = m.G2
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	*(*int32)(unsafe.Add(a, uint32(sr))) = st + 4
	su = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(su)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dg
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = gb
	*(*int32)(unsafe.Add(a, uint32(dh)+8)) = gc
	*(*int32)(unsafe.Add(a, uint32(dh)+12)) = ga
	sv = m.G2
	sw = m.G2
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	*(*int32)(unsafe.Add(a, uint32(sv))) = sx + 16
	kA = 0
	goto N
ec:
	sa = m.G2
	sb = m.G2
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	*(*int32)(unsafe.Add(a, uint32(sa))) = sc - 4
	sd = m.G2
	se = *(*int32)(unsafe.Add(a, uint32(sd)))
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	ko = sf
	goto ed
ee:
	ga = kl
	gb = km
	gc = kn
	kx = b2
	goto eh
ef:
	sl = *(*int32)(unsafe.Add(a, uint32(kv+48)))
	f9 = sl
	goto eg
ei:
	ky = sg
	goto ej
ek:
	kz = ky
	goto el
em:
	m.StepsLeft = b - 1
	Fn9060(m, gb, gc)
	a = m.M
	b = m.StepsLeft
	sn = m.G1
	if sn == 1 {
		goto ep
	}
	goto en
eo:
	kA = ga
	goto N
dH:
	*(*int32)(unsafe.Add(a, uint32(bf+12))) = W + 8
	kE = *(*int32)(unsafe.Add(a, uint32(W)+36))
	sB = base.B2i32(kE == 0)
	if kE == 0 {
		gf = bf
		gg = b0
		goto K
	}
	kF = bf
	kG = sB
	goto dI
dK:
	kJ = *(*int32)(unsafe.Add(a, uint32(W)+36))
	kK = base.I32_clz(kJ)
	*(*int32)(unsafe.Add(a, uint32(W)+36)) = kJ ^ int32(base.Ui32(int32(-2147483648))>>(uint(kK)%32))
	kL = (31 - kK) << 3
	sD = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[55])))
	sE = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[56])))
	di = sE
	dj = sD
	goto dL
dM:
	m.StepsLeft = b - 1
	m.T0[di].(func(*base.Module, int32))(m, dj)
	a = m.M
	b = m.StepsLeft
	sG = m.G1
	if sG == 1 {
		dm = di
		dn = dj
		do = 3
		goto e
	}
	goto dN
dO:
	ge = *(*int32)(unsafe.Add(a, uint32(W)+36))
	if ge != 0 {
		kH = ge
		kI = dj
		goto dJ
	}
	kM = ge
	goto dP
dQ:
	sJ = *(*int32)(unsafe.Add(a, uint32(W)+20))
	sK = *(*int32)(unsafe.Add(a, uint32(W)+32))
	kN = sK
	kO = sJ
	goto dR
dS:
	*(*int32)(unsafe.Add(a, uint32(gf+12))) = gg
	dk = *(*int32)(unsafe.Add(a, uint32(W)+16))
	sM = m.G0
	gh = sM - 16
	m.G0 = gh
	if dk == 0 {
		goto s
	}
	sN = *(*int32)(unsafe.Add(a, _consts[17]))
	if sN != 0 {
		goto eq
	}
	m.StepsLeft = b - 1
	Fn9834(m, dk)
	a = m.M
	b = m.StepsLeft
s:
	m.G0 = gh + 16
	kR = bf + 20
	sS = *(*int32)(unsafe.Add(a, uint32(kR)))
	sT = *(*int32)(unsafe.Add(a, uint32(W)+44))
	*(*int32)(unsafe.Add(a, uint32(kR))) = sS & (sT ^ -13)
	sU = *(*int32)(unsafe.Add(a, uint32(W)+40))
	*(*int32)(unsafe.Add(a, uint32(bf+76))) = sU
	sV = *(*int32)(unsafe.Add(a, uint32(W)+36))
	if sV != 0 {
		goto er
	}
es:
	m.G0 = W + 48
	goto L
eq:
	kP = *(*int32)(unsafe.Add(a, _consts[18]))
	if kP == 0 {
		goto et
	}
	b3 = kP
eu:
	if b3 == 0 {
		dl = b3
		goto f
	}
	sP = *(*int32)(unsafe.Add(a, _consts[19]))
	if sP != 0 {
		dl = b3
		goto f
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(b3+328)))
	m.StepsLeft = b - 1
	Fn4507(m, sQ, dk)
	a = m.M
	b = m.StepsLeft
	goto s
f:
	m.StepsLeft = b - 1
	sR = Fn4417(m, dl)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4507(m, sR, dk)
	a = m.M
	b = m.StepsLeft
	goto s
et:
	gi = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(gh)+12)) = gi
	gj = 0
	if gi == gj {
		dl = gj
		goto f
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(gi+28)))
	if kQ == 0 {
		dl = gj
		goto f
	}
	sO = *(*int32)(unsafe.Add(a, uint32(kQ+12)))
	b3 = sO
	goto eu
er:
	sW = *(*int32)(unsafe.Add(a, uint32(W)+36))
	kS = *(*int32)(unsafe.Add(a, uint32(bf+28)))
	if kS != 0 {
		goto ev
	}
	kT = 0
ew:
	kU = kT + 244
	sY = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = sW | sY
	kV = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = kV
	kW = kV + 16
	sZ = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = sZ | 4
	goto es
ev:
	sX = *(*int32)(unsafe.Add(a, uint32(kS+12)))
	kT = sX
	goto ew
aM:
	dp = dd
	goto aN
aO:
	if dp != 0 {
		g8 = dp
		cm = bD
		bJ = bd
		cn = be
		co = br
		bK = bq
		goto w
	}
	tc = *(*int32)(unsafe.Add(a, uint32(ae+16)))
	td = *(*int32)(unsafe.Add(a, uint32(tc+36)))
	dq = base.B2i32(td != ae)
	goto aP
aQ:
	if dq != 0 {
		mc = dq
		md = bD
		g5 = br
		cj = bq
		goto a1
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	tf = gk & 252
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(tf)
	kY = gk
	dr = gk & 3
	goto aR
aT:
	th = *(*int32)(unsafe.Add(a, _consts[57]))
	if th != 0 {
		goto ex
	}
	k3 = 0
ey:
	b7 = k3
ez:
	k5 = base.B2i32(b7 == 0)
	if b7 == 0 {
		l8 = b7
		l9 = k5
		goto aY
	}
	du = b7
	dv = k5
	goto aU
g:
	tm = *(*int32)(unsafe.Add(a, uint32(b6)))
	k4 = 1
	*(*int32)(unsafe.Add(a, uint32(b6))) = tm - k4
	tn = 18732812
	to = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = to - k4
	b7 = dt
	goto ez
eA:
	dt = b5 + 1
	b6 = aN + 18732560
	goto g
eB:
	dt = b5 + 2
	b6 = aN + 18732564
	goto g
eC:
	dt = gl
	b6 = aN + 18732568
	goto g
ex:
	gl = 4
	b5 = 1
	aN = 0
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ti = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[58])))
	if ti != 0 {
		dt = b5
		b6 = aN + 18732556
		goto g
	}
	tj = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[59])))
	if tj != 0 {
		goto eA
	}
	tk = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[60])))
	if tk != 0 {
		goto eB
	}
	tl = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[61])))
	if tl != 0 {
		goto eC
	}
	k1 = 4
	k2 = aN + 16
	if k2 != 256 {
		gl = gl + k1
		b5 = b5 + k1
		aN = k2
		goto eD
	}
	k3 = 0
	goto ey
aV:
	bt = 0
	tq = m.G1
	if tq == 2 {
		goto eE
	}
	b8 = ae
	aO = du
	k6 = bt
	k7 = bt
eF:
	tz = m.G1
	if tz == 2 {
		goto eG
	}
	b9 = bt
eH:
	tG = m.G1
	if tG == 0 {
		goto eI
	}
	ca = k6
	cb = k7
eJ:
	tJ = m.G1
	if tJ == 0 {
		goto eK
	}
	cc = cb
eL:
	tK = m.G1
	if tK == 0 {
		goto eM
	}
	gm = aO
eN:
	tM = m.G1
	k8 = 0
	if base.B2i32(tM == k8)|base.B2i32(b9 == k8) != 0 {
		goto eO
	}
eP:
	lG = 0
	vP = m.G1
	if vP == lG {
		ci = lG
		goto d
	}
	dR = gm
eQ:
	vQ = m.G1
	if base.B2i32(vQ == 0)|base.B2i32(b9 == 1) != 0 {
		goto eR
	}
eS:
	lO = 0
	wo = m.G1
	if wo == lO {
		ci = lO
		goto d
	}
	gN = dR
	gO = cc
eT:
	wp = m.G1
	if base.B2i32(wp == 0)|base.B2i32(b9 == 2) != 0 {
		goto eU
	}
eV:
	l6 = 0
	xt = m.G1
	if xt == l6 {
		ci = l6
		goto d
	}
	g2 = gN
	g3 = gO
eW:
	xu = m.G1
	if base.B2i32(xu == 0)|base.B2i32(b9 == 3) != 0 {
		goto eX
	}
	l7 = ca
eY:
	g4 = l7
O:
	xx = m.G1
	if xx == 0 {
		ci = g4
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	xH = m.G1
	if xH == 1 {
		w = ae
		x = i
		y = du
		z = dr
		A = bd
		B = be
		C = c
		D = dv
		E = d
		F = an
		G = as
		H = ds
		I = ao
		J = ap
		K = f
		L = e
		N = g
		O = k
		P = l
		Q = aq
		R = ar
		S = n
		T = o
		U = h
		V = 2
		goto a
	}
	dY = ci
	goto aW
eE:
	tr = m.G2
	ts = m.G2
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	*(*int32)(unsafe.Add(a, uint32(tr))) = tt - 16
	tu = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(tu)))
	tv = *(*int32)(unsafe.Add(a, uint32(dw)))
	tw = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	tx = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	ty = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	b8 = tv
	aO = tw
	k6 = ty
	k7 = tx
	goto eF
h:
	xy = m.G2
	xz = *(*int32)(unsafe.Add(a, uint32(xy)))
	*(*int32)(unsafe.Add(a, uint32(xz))) = dW
	xA = m.G2
	xB = m.G2
	xC = *(*int32)(unsafe.Add(a, uint32(xB)))
	*(*int32)(unsafe.Add(a, uint32(xA))) = xC + 4
	xD = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(xD)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = b8
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = dU
	*(*int32)(unsafe.Add(a, uint32(dX)+8)) = dV
	*(*int32)(unsafe.Add(a, uint32(dX)+12)) = ca
	xE = m.G2
	xF = m.G2
	xG = *(*int32)(unsafe.Add(a, uint32(xF)))
	*(*int32)(unsafe.Add(a, uint32(xE))) = xG + 16
	ci = 0
	goto d
eG:
	tA = m.G2
	tB = m.G2
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	*(*int32)(unsafe.Add(a, uint32(tA))) = tC - 4
	tD = m.G2
	tE = *(*int32)(unsafe.Add(a, uint32(tD)))
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	b9 = tF
	goto eH
eI:
	tH = *(*int32)(unsafe.Add(a, _consts[17]))
	tI = *(*int32)(unsafe.Add(a, uint32(tH+aO<<2+260)))
	ca = 0
	cb = tI
	goto eJ
eK:
	switch cb {
	case 0:
	default:
		g2 = aO
		g3 = cb
		goto eW
	case 10:
		gN = aO
		gO = cb
		goto eT
	}
	if 15 < uint32(aO) {
		g4 = ca
		goto O
	}
	cc = int32(1) << (uint(aO) % 32) & 54282
	goto eL
eM:
	if cc != 0 {
		dR = aO
		goto eQ
	}
	tL = base.B2i32(aO != 2)
	if aO != 2 {
		g4 = ca
		goto O
	}
	gm = tL
	goto eN
eO:
	tN = m.G1
	if tN == 2 {
		goto eZ
	}
	k9 = bt
	la = bt
	gn = b8
	lb = bt
e0:
	tW = m.G1
	if tW == 2 {
		goto e1
	}
	cd = bt
e2:
	t3 = m.G1
	if t3 == 0 {
		goto e3
	}
	dy = k9
	gp = la
	aP = gn
	dz = lb
e4:
	t7 = m.G1
	if t7 == 0 {
		goto e5
	}
	dA = gp
e6:
	t9 = m.G1
	lh = 0
	if base.B2i32(t9 == lh)|base.B2i32(cd == lh) != 0 {
		goto e7
	}
	bH = dA
e8:
	uK = m.G1
	if uK == 0 {
		goto e9
	}
	dG = dy
fa:
	uM = m.G1
	if base.B2i32(uM == 0)|base.B2i32(cd == 1) != 0 {
		goto fb
	}
fc:
	vr = m.G1
	if vr == 0 {
		goto fd
	}
	dL = dG
fe:
	vt = m.G1
	if base.B2i32(vt == 0)|base.B2i32(cd == 2) != 0 {
		goto ff
	}
	lA = dL
fg:
	vw = m.G1
	if vw == 0 {
		goto fh
	}
	gE = lA
	lF = bH
	gF = aP
fi:
	vC = m.G1
	if base.B2i32(vC == 0)|base.B2i32(cd == 3) != 0 {
		goto fj
	}
i:
	vE = m.G1
	if vE == 0 {
		goto fk
	}
P:
	vO = m.G1
	if vO == 1 {
		dU = gm
		dV = cc
		dW = 0
		goto h
	}
	goto eP
eZ:
	tO = m.G2
	tP = m.G2
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)))
	*(*int32)(unsafe.Add(a, uint32(tO))) = tQ - 16
	tR = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(tR)))
	tS = *(*int32)(unsafe.Add(a, uint32(dx)))
	tT = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	tU = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	tV = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	k9 = tV
	la = tT
	gn = tS
	lb = tU
	goto e0
j:
	vF = m.G2
	vG = *(*int32)(unsafe.Add(a, uint32(vF)))
	*(*int32)(unsafe.Add(a, uint32(vG))) = dP
	vH = m.G2
	vI = m.G2
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)))
	*(*int32)(unsafe.Add(a, uint32(vH))) = vJ + 4
	vK = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(vK)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dO
	*(*int32)(unsafe.Add(a, uint32(dQ)+4)) = dM
	*(*int32)(unsafe.Add(a, uint32(dQ)+8)) = dN
	*(*int32)(unsafe.Add(a, uint32(dQ)+12)) = dz
	vL = m.G2
	vM = m.G2
	vN = *(*int32)(unsafe.Add(a, uint32(vM)))
	*(*int32)(unsafe.Add(a, uint32(vL))) = vN + 16
	goto P
e1:
	tX = m.G2
	tY = m.G2
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	*(*int32)(unsafe.Add(a, uint32(tX))) = tZ - 4
	t0 = m.G2
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)))
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)))
	cd = t2
	goto e2
e3:
	t4 = m.G0
	lc = 16
	ld = t4 - lc
	m.G0 = ld
	t5 = *(*int32)(unsafe.Add(a, uint32(gn+lc)))
	le = *(*int32)(unsafe.Add(a, uint32(t5+36)))
	lf = le + 160
	t6 = int32(*(*uint8)(unsafe.Add(a, uint32(lf))))
	lg = 3
	dy = lf
	gp = base.B2i32(t6&lg == lg)
	aP = le
	dz = ld
	goto e4
e5:
	if gp != 0 {
		goto i
	}
	t8 = *(*int32)(unsafe.Add(a, _consts[62]))
	dA = t8
	goto e6
e7:
	dB = 0
	ua = m.G1
	if ua == 2 {
		goto fl
	}
	gq = dA
	dD = dB
	dE = dB
	li = dB
fm:
	uj = m.G1
	if uj == 2 {
		goto fn
	}
	gr = dB
fo:
	uq = m.G1
	if uq == 0 {
		goto fp
	}
	ce = li
fq:
	us = m.G1
	lk = 0
	if base.B2i32(us == lk)|base.B2i32(gr == lk) != 0 {
		goto fr
	}
	gs = dD
fs:
	uv = m.G1
	if uv == 0 {
		goto ft
	}
	gt = gs
fu:
	uw = m.G1
	if base.B2i32(uw == 0)|base.B2i32(gr == 1) != 0 {
		goto fv
	}
	ll = dE
fw:
	uz = m.G1
	if uz == 0 {
		goto fx
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	uJ = m.G1
	if uJ == 1 {
		dM = dy
		dN = dA
		dO = aP
		dP = 0
		goto j
	}
	bH = lo
	goto e8
fl:
	ub = m.G2
	uc = m.G2
	ud = *(*int32)(unsafe.Add(a, uint32(uc)))
	*(*int32)(unsafe.Add(a, uint32(ub))) = ud - 16
	ue = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(ue)))
	uf = *(*int32)(unsafe.Add(a, uint32(dC)))
	ug = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	uh = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	ui = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	gq = uf
	dD = ui
	dE = ug
	li = uh
	goto fm
R:
	uA = m.G2
	uB = *(*int32)(unsafe.Add(a, uint32(uA)))
	*(*int32)(unsafe.Add(a, uint32(uB))) = ln
	uC = m.G2
	uD = m.G2
	uE = *(*int32)(unsafe.Add(a, uint32(uD)))
	*(*int32)(unsafe.Add(a, uint32(uC))) = uE + 4
	uF = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(uF)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = gq
	*(*int32)(unsafe.Add(a, uint32(dF)+4)) = lm
	*(*int32)(unsafe.Add(a, uint32(dF)+8)) = dE
	*(*int32)(unsafe.Add(a, uint32(dF)+12)) = ce
	uG = m.G2
	uH = m.G2
	uI = *(*int32)(unsafe.Add(a, uint32(uH)))
	*(*int32)(unsafe.Add(a, uint32(uG))) = uI + 16
	lo = 0
	goto Q
fn:
	uk = m.G2
	ul = m.G2
	um = *(*int32)(unsafe.Add(a, uint32(ul)))
	*(*int32)(unsafe.Add(a, uint32(uk))) = um - 4
	un = m.G2
	uo = *(*int32)(unsafe.Add(a, uint32(un)))
	up = *(*int32)(unsafe.Add(a, uint32(uo)))
	gr = up
	goto fo
fp:
	ur = m.G0
	lj = ur - 16
	m.G0 = lj
	ce = lj
	goto fq
fr:
	m.StepsLeft = b - 1
	ut = Fn7512(m, dD, dE)
	a = m.M
	b = m.StepsLeft
	uu = m.G1
	if uu == 1 {
		lm = dD
		ln = 0
		goto R
	}
	gs = ut
	goto fs
ft:
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = gs
	gt = ce + 12
	goto fu
fv:
	gu = 1
	m.StepsLeft = b - 1
	ux = Fn6056(m, gu, gt, gq)
	a = m.M
	b = m.StepsLeft
	uy = m.G1
	if uy == gu {
		lm = gt
		ln = gu
		goto R
	}
	ll = ux
	goto fw
fx:
	m.G0 = ce + 16
	lo = ll
	goto Q
e9:
	uL = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	lp = 3
	if uL&lp == lp {
		goto i
	}
	lq = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(dz)+12)) = lq
	dG = lq
	goto fa
fb:
	uN = m.G1
	if uN == 2 {
		goto fy
	}
	bI = dG
	dH = bH
	dI = 10
fz:
	uV = m.G1
	if uV == 2 {
		goto fA
	}
	lr = 0
fB:
	u2 = m.G1
	if u2 == 0 {
		goto fC
	}
	gz = bI
	bg = dI
fD:
	vb = m.G1
	if vb == 0 {
		goto fE
	}
	gB = gz
	gC = bg
fF:
	ve = m.G1
	ly = 0
	if base.B2i32(ve == ly)|base.B2i32(lr == ly) != 0 {
		goto fG
	}
t:
	lz = 1
	vq = m.G1
	if vq == lz {
		dM = dG
		dN = bH
		dO = aP
		dP = lz
		goto j
	}
	goto fc
fy:
	uO = m.G2
	uP = m.G2
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)))
	*(*int32)(unsafe.Add(a, uint32(uO))) = uQ - 12
	uR = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(uR)))
	uS = *(*int32)(unsafe.Add(a, uint32(gv)))
	uT = *(*int32)(unsafe.Add(a, uint32(gv)+4))
	uU = *(*int32)(unsafe.Add(a, uint32(gv)+8))
	bI = uS
	dH = uT
	dI = uU
	goto fz
fH:
	vh = m.G2
	vi = *(*int32)(unsafe.Add(a, uint32(vh)))
	*(*int32)(unsafe.Add(a, uint32(vi))) = 0
	vj = m.G2
	vk = m.G2
	vl = *(*int32)(unsafe.Add(a, uint32(vk)))
	*(*int32)(unsafe.Add(a, uint32(vj))) = vl + 4
	vm = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(vm)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gB
	*(*int32)(unsafe.Add(a, uint32(gD)+4)) = dH
	*(*int32)(unsafe.Add(a, uint32(gD)+8)) = gC
	vn = m.G2
	vo = m.G2
	vp = *(*int32)(unsafe.Add(a, uint32(vo)))
	*(*int32)(unsafe.Add(a, uint32(vn))) = vp + 12
	goto t
fA:
	uW = m.G2
	uX = m.G2
	uY = *(*int32)(unsafe.Add(a, uint32(uX)))
	*(*int32)(unsafe.Add(a, uint32(uW))) = uY - 4
	uZ = m.G2
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)))
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)))
	lr = u1
	goto fB
fC:
	if dI == 10 {
		goto fI
	}
	gy = dI
fJ:
	gz = base.B2i32(dH == gy)
	bg = gy
	goto fD
fI:
	ls = *(*int32)(unsafe.Add(a, uint32(bI+8)))
	u3 = *(*int32)(unsafe.Add(a, uint32(bI)))
	u4 = *(*int32)(unsafe.Add(a, uint32(bI+4)))
	lt = u3 + u4<<2
	if uint32(ls) < uint32(lt) {
		goto fK
	}
fL:
	cf = 0
u:
	if cf != 0 {
		goto fM
	}
	lw = bI + 76
fN:
	va = *(*int32)(unsafe.Add(a, uint32(lw)))
	gy = va
	goto fJ
fK:
	dJ = ls
fO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gw = *(*int32)(unsafe.Add(a, uint32(dJ+16)))
	u5 = int32(*(*uint8)(unsafe.Add(a, uint32(gw))))
	if u5&128 != 0 {
		goto v
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(dJ+8)))
	lu = 4
	u7 = *(*int32)(unsafe.Add(a, uint32(u6+lu)))
	u8 = int32(*(*uint8)(unsafe.Add(a, uint32(u7+84))))
	switch u8&31 - lu {
	case 0:
		goto fP
	case 1:
		goto fQ
	default:
	}
v:
	lv = dJ + 28
	if uint32(lv) < uint32(lt) {
		dJ = lv
		goto fO
	}
	goto fL
fQ:
	gx = gw - 12
	dK = *(*int32)(unsafe.Add(a, uint32(gx)))
	if dK == 0 {
		goto S
	}
	if dK&3 != 0 {
		goto S
	}
	u9 = *(*int32)(unsafe.Add(a, uint32(dK)))
	if u9&31 == 26 {
		goto v
	}
	cf = gx
	goto u
fP:
	cf = gw - 12
	goto u
S:
	if dK&1 == 0 {
		cf = gx
		goto u
	}
	goto v
fM:
	lw = cf
	goto fN
fE:
	if gz != 0 {
		goto t
	}
	if bg == 0 {
		gA = bg
		goto T
	}
	if bg&3 != 0 {
		gA = bg
		goto T
	}
	vc = *(*int32)(unsafe.Add(a, uint32(bg)))
	if vc&31 == 26 {
		goto fR
	}
	lx = bg
fS:
	gA = lx
T:
	vd = *(*int32)(unsafe.Add(a, _consts[63]))
	gB = vd
	gC = gA
	goto fF
fR:
	lx = 2
	goto fS
fG:
	m.StepsLeft = b - 1
	vf = Fn8469(m, dH, gB, gC)
	a = m.M
	b = m.StepsLeft
	vg = m.G1
	if vg == 1 {
		goto fH
	}
	goto t
fd:
	vs = *(*int32)(unsafe.Add(a, uint32(aP+180)))
	dL = vs
	goto fe
ff:
	m.StepsLeft = b - 1
	vu = Fn3046(m, dL, bH)
	a = m.M
	b = m.StepsLeft
	vv = m.G1
	if vv == 1 {
		dM = dL
		dN = bH
		dO = aP
		dP = 2
		goto j
	}
	lA = vu
	goto fg
fh:
	lB = aP + 160
	vx = int32(*(*uint8)(unsafe.Add(a, uint32(lB))))
	vy = vx & 127
	*(*uint8)(unsafe.Add(a, uint32(lB))) = uint8(vy)
	vz = *(*int32)(unsafe.Add(a, uint32(aP+24)))
	lC = vz + 16
	vA = *(*int32)(unsafe.Add(a, uint32(lC)))
	lD = vA | 2
	*(*int32)(unsafe.Add(a, uint32(lC))) = lD
	lE = *(*int32)(unsafe.Add(a, uint32(aP+192)))
	if lE == 0 {
		goto i
	}
	vB = *(*int32)(unsafe.Add(a, uint32(aP+196)))
	gE = lE
	lF = lD
	gF = vB
	goto fi
fj:
	m.StepsLeft = b - 1
	m.T0[gE].(func(*base.Module, int32))(m, gF)
	a = m.M
	b = m.StepsLeft
	vD = m.G1
	if vD == 1 {
		dM = gE
		dN = lF
		dO = gF
		dP = 3
		goto j
	}
	goto i
fk:
	m.G0 = dz + 16
	goto P
eR:
	lH = 0
	vR = m.G1
	if vR == 2 {
		goto fT
	}
	gH = b8
	gI = dR
	lI = lH
fU:
	vZ = m.G1
	if vZ == 2 {
		goto fV
	}
	lJ = lH
fW:
	v6 = m.G1
	if v6 == 0 {
		goto fX
	}
	gJ = gH
	gK = gI
	gL = lI
fY:
	wb = m.G1
	lM = 0
	if base.B2i32(wb == lM)|base.B2i32(lJ == lM) != 0 {
		goto fZ
	}
f0:
	wd = m.G1
	if wd == 0 {
		goto f1
	}
U:
	lN = 1
	wn = m.G1
	if wn == lN {
		dU = dR
		dV = cc
		dW = lN
		goto h
	}
	goto eS
fT:
	vS = m.G2
	vT = m.G2
	vU = *(*int32)(unsafe.Add(a, uint32(vT)))
	*(*int32)(unsafe.Add(a, uint32(vS))) = vU - 12
	vV = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(vV)))
	vW = *(*int32)(unsafe.Add(a, uint32(gG)))
	vX = *(*int32)(unsafe.Add(a, uint32(gG)+4))
	vY = *(*int32)(unsafe.Add(a, uint32(gG)+8))
	gH = vW
	gI = vX
	lI = vY
	goto fU
f2:
	we = m.G2
	wf = *(*int32)(unsafe.Add(a, uint32(we)))
	*(*int32)(unsafe.Add(a, uint32(wf))) = 0
	wg = m.G2
	wh = m.G2
	wi = *(*int32)(unsafe.Add(a, uint32(wh)))
	*(*int32)(unsafe.Add(a, uint32(wg))) = wi + 4
	wj = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(wj)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gJ
	*(*int32)(unsafe.Add(a, uint32(gM)+4)) = gK
	*(*int32)(unsafe.Add(a, uint32(gM)+8)) = gL
	wk = m.G2
	wl = m.G2
	wm = *(*int32)(unsafe.Add(a, uint32(wl)))
	*(*int32)(unsafe.Add(a, uint32(wk))) = wm + 12
	goto U
fV:
	v0 = m.G2
	v1 = m.G2
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)))
	*(*int32)(unsafe.Add(a, uint32(v0))) = v2 - 4
	v3 = m.G2
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)))
	lJ = v5
	goto fW
fX:
	v7 = m.G0
	lK = 16
	cg = v7 - lK
	m.G0 = cg
	v8 = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(cg)+8)) = v8
	lL = 1
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = gI<<(uint(lL)%32) | lL
	v9 = *(*int32)(unsafe.Add(a, uint32(gH+lK)))
	wa = *(*int32)(unsafe.Add(a, uint32(v9+36)))
	gJ = wa
	gK = cg + 8
	gL = cg
	goto fY
fZ:
	m.StepsLeft = b - 1
	Fn8078(m, gJ, gK)
	a = m.M
	b = m.StepsLeft
	wc = m.G1
	if wc == 1 {
		goto f2
	}
	goto f0
f1:
	m.G0 = gL + 16
	goto U
eU:
	gP = 0
	wq = m.G1
	if wq == 2 {
		goto f3
	}
	lP = gP
	dS = b8
	lQ = gP
f4:
	wy = m.G1
	if wy == 2 {
		goto f5
	}
	gR = gP
f6:
	wF = m.G1
	if wF == 0 {
		goto f7
	}
	gT = lP
	ch = lQ
f8:
	wH = m.G1
	lS = 0
	if base.B2i32(wH == lS)|base.B2i32(gR == lS) != 0 {
		goto f9
	}
	gY = gT
ga:
	xd = m.G1
	if xd == 0 {
		goto gb
	}
	gZ = gY
	g0 = dS
gc:
	xg = m.G1
	if base.B2i32(xg == 0)|base.B2i32(gR == 1) != 0 {
		goto gd
	}
ge:
	xi = m.G1
	if xi == 0 {
		goto gf
	}
V:
	xs = m.G1
	if xs == 1 {
		dU = gN
		dV = gO
		dW = 2
		goto h
	}
	goto eV
f3:
	wr = m.G2
	ws = m.G2
	wt = *(*int32)(unsafe.Add(a, uint32(ws)))
	*(*int32)(unsafe.Add(a, uint32(wr))) = wt - 12
	wu = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(wu)))
	wv = *(*int32)(unsafe.Add(a, uint32(gQ)))
	ww = *(*int32)(unsafe.Add(a, uint32(gQ)+4))
	wx = *(*int32)(unsafe.Add(a, uint32(gQ)+8))
	lP = wx
	dS = wv
	lQ = ww
	goto f4
W:
	xj = m.G2
	xk = *(*int32)(unsafe.Add(a, uint32(xj)))
	*(*int32)(unsafe.Add(a, uint32(xk))) = l5
	xl = m.G2
	xm = m.G2
	xn = *(*int32)(unsafe.Add(a, uint32(xm)))
	*(*int32)(unsafe.Add(a, uint32(xl))) = xn + 4
	xo = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(xo)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = l4
	*(*int32)(unsafe.Add(a, uint32(g1)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(g1)+8)) = l3
	xp = m.G2
	xq = m.G2
	xr = *(*int32)(unsafe.Add(a, uint32(xq)))
	*(*int32)(unsafe.Add(a, uint32(xp))) = xr + 12
	goto V
f5:
	wz = m.G2
	wA = m.G2
	wB = *(*int32)(unsafe.Add(a, uint32(wA)))
	*(*int32)(unsafe.Add(a, uint32(wz))) = wB - 4
	wC = m.G2
	wD = *(*int32)(unsafe.Add(a, uint32(wC)))
	wE = *(*int32)(unsafe.Add(a, uint32(wD)))
	gR = wE
	goto f6
f7:
	wG = m.G0
	gS = wG - 16
	m.G0 = gS
	lR = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(gS)+8)) = lR
	gT = lR
	ch = gS
	goto f8
f9:
	lT = 0
	wI = m.G1
	if wI == 2 {
		goto gg
	}
	dT = 16794127
	gV = 4
	lU = lT
gh:
	wQ = m.G1
	if wQ == 2 {
		goto gi
	}
	lV = lT
gj:
	wX = m.G1
	if wX == 0 {
		goto gk
	}
	gW = lU
gl:
	wZ = m.G1
	lW = 0
	if base.B2i32(wZ == lW)|base.B2i32(lV == lW) != 0 {
		goto gm
	}
	lY = dT
gn:
	w2 = m.G1
	if w2 == 0 {
		goto gp
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	xc = m.G1
	if xc == 1 {
		l3 = gT
		l4 = dS
		l5 = 0
		goto W
	}
	gY = lZ
	goto ga
gg:
	wJ = m.G2
	wK = m.G2
	wL = *(*int32)(unsafe.Add(a, uint32(wK)))
	*(*int32)(unsafe.Add(a, uint32(wJ))) = wL - 12
	wM = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(wM)))
	wN = *(*int32)(unsafe.Add(a, uint32(gU)))
	wO = *(*int32)(unsafe.Add(a, uint32(gU)+4))
	wP = *(*int32)(unsafe.Add(a, uint32(gU)+8))
	dT = wN
	gV = wO
	lU = wP
	goto gh
gq:
	w3 = m.G2
	w4 = *(*int32)(unsafe.Add(a, uint32(w3)))
	*(*int32)(unsafe.Add(a, uint32(w4))) = lX
	w5 = m.G2
	w6 = m.G2
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)))
	*(*int32)(unsafe.Add(a, uint32(w5))) = w7 + 4
	w8 = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(w8)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = dT
	*(*int32)(unsafe.Add(a, uint32(gX)+4)) = gV
	*(*int32)(unsafe.Add(a, uint32(gX)+8)) = gW
	w9 = m.G2
	xa = m.G2
	xb = *(*int32)(unsafe.Add(a, uint32(xa)))
	*(*int32)(unsafe.Add(a, uint32(w9))) = xb + 12
	lZ = 0
	goto X
gi:
	wR = m.G2
	wS = m.G2
	wT = *(*int32)(unsafe.Add(a, uint32(wS)))
	*(*int32)(unsafe.Add(a, uint32(wR))) = wT - 4
	wU = m.G2
	wV = *(*int32)(unsafe.Add(a, uint32(wU)))
	wW = *(*int32)(unsafe.Add(a, uint32(wV)))
	lV = wW
	goto gj
gk:
	wY = *(*int32)(unsafe.Add(a, _consts[2]))
	gW = wY
	goto gl
gm:
	lX = 0
	m.StepsLeft = b - 1
	w0 = Fn7521(m, gW, dT, gV, lX)
	a = m.M
	b = m.StepsLeft
	w1 = m.G1
	if w1 == 1 {
		goto gq
	}
	lY = w0
	goto gn
gp:
	lZ = lY
	goto X
gb:
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = gY
	xe = *(*int32)(unsafe.Add(a, uint32(dS+16)))
	xf = *(*int32)(unsafe.Add(a, uint32(xe+36)))
	gZ = ch + 8
	g0 = xf
	goto gc
gd:
	m.StepsLeft = b - 1
	Fn8078(m, g0, gZ)
	a = m.M
	b = m.StepsLeft
	l2 = 1
	xh = m.G1
	if xh == l2 {
		l3 = gZ
		l4 = g0
		l5 = l2
		goto W
	}
	goto ge
gf:
	m.G0 = ch + 16
	goto V
eX:
	m.StepsLeft = b - 1
	xv = Fn7390(m, g3, g2)
	a = m.M
	b = m.StepsLeft
	xw = m.G1
	if xw == 1 {
		dU = g2
		dV = g3
		dW = 3
		goto h
	}
	l7 = xv
	goto eY
aX:
	kZ = dY
	k0 = dv
	ds = dY | ds
	goto aS
aZ:
	xK = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ma = dr | xK&252
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ma)
	mb = ma
	goto a0
a2:
	dZ = *(*int32)(unsafe.Add(a, uint32(e)))
	xM = base.B2i32(e == dZ)
	if e == dZ {
		g8 = dZ
		cm = xM
		bJ = bd
		cn = be
		co = g5
		bK = cj
		goto w
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	me = g6 & 252
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(me)
	mf = dZ
	mg = g6
	ck = g6 & 3
	mh = me
	goto a3
a5:
	ml = *(*int32)(unsafe.Add(a, uint32(aQ)))
	mm = 4
	mn = *(*int32)(unsafe.Add(a, uint32(aQ+mm)))
	*(*int32)(unsafe.Add(a, uint32(ml+mm))) = mn
	*(*int32)(unsafe.Add(a, uint32(mn))) = ml
	mo = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	mp = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	xO = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+16))))
	g7 = xO & 2
	if g7 != 0 {
		nV = ae
		eV = aQ
		cK = mo
		eW = ck
		cL = mp
		eX = g7
		eY = an
		eZ = as
		e0 = cj
		e1 = ao
		e2 = ap
		e3 = aq
		e4 = ar
		goto cm
	}
	d0 = mo
	cl = mp
	d1 = g7
	goto a6
a7:
	m.StepsLeft = b - 1
	xQ = m.T0[cl].(func(*base.Module, int32) int32)(m, d0)
	a = m.M
	b = m.StepsLeft
	xR = m.G1
	if xR == 1 {
		w = ae
		x = i
		y = aQ
		z = d0
		A = ck
		B = cl
		C = c
		D = d1
		E = d
		F = an
		G = as
		H = cj
		I = ao
		J = ap
		K = f
		L = e
		N = g
		O = k
		P = l
		Q = aq
		R = ar
		S = n
		T = o
		U = h
		V = 3
		goto a
	}
	mq = xQ
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn4584(m, aQ)
	a = m.M
	b = m.StepsLeft
	d2 = *(*int32)(unsafe.Add(a, uint32(e)))
	mr = base.B2i32(e != d2)
	if e != d2 {
		aQ = d2
		mi = mr
		mj = cl
		mk = d1
		goto a4
	}
	ms = d2
	mt = mr
	goto ba
bb:
	xU = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	mu = ck | xU&252
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(mu)
	mv = mu
	goto bc
bd:
	xW = base.B2i32(f&2 == 0)
	if f&2 == 0 {
		aT = ae
		aU = i
		bB = xW
		bn = cm
		ba = bJ
		bo = cn
		v = c
		bp = co
		aV = j
		aL = d
		aW = an
		bb = as
		aX = bK
		aY = ao
		aZ = ap
		ak = f
		a0 = e
		a1 = g
		al = k
		am = l
		a2 = aq
		a3 = ar
		a4 = n
		aM = o
		a5 = h
		goto c
	}
	mw = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	xX = base.B2i32(mw < 0)
	if mw < 0 {
		aT = ae
		aU = i
		bB = xX
		bn = cm
		ba = bJ
		bo = cn
		v = c
		bp = co
		aV = j
		aL = d
		aW = an
		bb = as
		aX = bK
		aY = ao
		aZ = ap
		ak = f
		a0 = e
		a1 = g
		al = k
		am = l
		a2 = aq
		a3 = ar
		a4 = n
		aM = o
		a5 = h
		goto c
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(g)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if d4&8192 != 0 {
		goto gr
	}
	xY = *(*int32)(unsafe.Add(a, uint32(d3+12)))
	cp = xY
gs:
	mx = base.B2i32(cp == 0)
	if cp == 0 {
		aT = ae
		aU = i
		bB = d4
		bn = d3
		ba = bJ
		bo = cp
		v = c
		bp = mx
		aV = j
		aL = d
		aW = an
		bb = as
		aX = bK
		aY = ao
		aZ = ap
		ak = f
		a0 = e
		a1 = g
		al = k
		am = l
		a2 = aq
		a3 = ar
		a4 = n
		aM = o
		a5 = h
		goto c
	}
	my = d4
	mz = d3
	mA = cp
	mB = mx
	mC = 0
	goto be
gr:
	cp = int32(uint32(d4)>>15) & 127
	goto gs
bg:
	g9 = cr & 8192
	if g9 == 0 {
		goto gt
	}
	x2 = base.B2i32(int32(uint32(cr)>>15)&127 <= t)
	if int32(uint32(cr)>>15)&127 <= t {
		fi = cq
		fj = i
		hF = x2
		fk = bu
		fl = cs
		fm = d5
		fn = c
		fo = g9
		fp = j
		bU = d
		fq = d6
		fr = ct
		hG = cu
		fs = cv
		ft = t
		fu = f
		fv = e
		fw = g
		fx = k
		fy = l
		fz = d7
		fA = d8
		fB = n
		fC = o
		fD = h
		goto D
	}
	mF = bu + 12
gu:
	bv = *(*int32)(unsafe.Add(a, uint32(mF+t<<2)))
	if bv == 0 {
		goto Y
	}
	if bv&3 != 0 {
		goto Y
	}
	bw = bv + 4
k:
	d9 = *(*int32)(unsafe.Add(a, uint32(h)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	mH = 0
	mI = base.B2i32(ea&8192 == mH)
	if mI == mH {
		goto gv
	}
	mJ = d9 + 20
	x3 = *(*int32)(unsafe.Add(a, uint32(mJ)))
	x4 = *(*int32)(unsafe.Add(a, uint32(d9+12)))
	mK = mJ
	ha = x3
	cw = x4
gw:
	mL = base.B2i32(cw <= 0)
	if cw <= 0 {
		ah = cq
		a9 = i
		bV = mL
		aS = bw
		au = cs
		av = ea
		aw = c
		ax = mK
		ay = j
		az = d
		aa = bv
		aA = ct
		bA = cu
		aB = cv
		ai = t
		aC = f
		aD = e
		aj = g
		aE = k
		aF = l
		aG = ha
		aH = cw
		aI = n
		aJ = o
		aK = h
		goto b
	}
	x5 = *(*int32)(unsafe.Add(a, uint32(bw)))
	mM = mL
	mN = bw
	mO = ea
	u = x5
	af = bv
	mP = 0
	ac = ha
	Y = cw
	goto bh
Y:
	switch bv {
	case 0:
		bw = 18731348
		goto k
	default:
	case 2:
		goto gx
	case 6:
		goto gy
	}
	if bv&1 != 0 {
		goto gz
	}
	mG = 18732892
gA:
	bw = mG
	goto k
gt:
	mE = *(*int32)(unsafe.Add(a, uint32(bu+12)))
	x0 = base.B2i32(mE <= t)
	if mE <= t {
		fi = cq
		fj = i
		hF = x0
		fk = bu
		fl = cs
		fm = d5
		fn = c
		fo = g9
		fp = j
		bU = d
		fq = d6
		fr = ct
		hG = cu
		fs = cv
		ft = t
		fu = f
		fv = e
		fw = g
		fx = k
		fy = l
		fz = d7
		fA = d8
		fB = n
		fC = o
		fD = h
		goto D
	}
	x1 = *(*int32)(unsafe.Add(a, uint32(bu+20)))
	mF = x1
	goto gu
gy:
	bw = 18731344
	goto k
gx:
	bw = 18731340
	goto k
gz:
	mG = 18731276
	goto gA
gv:
	mK = mI
	ha = d9 + 12
	cw = int32(uint32(ea)>>15) & 127
	goto gw
bj:
	mS = hb + 1
	mT = *(*int32)(unsafe.Add(a, uint32(ac+(Y-mS)<<2)))
	hc = base.B2i32(mT&255 == 14)
	p = mT
	Z = mS
	goto bk
bl:
	if hc == 0 {
		goto gB
	}
gC:
	mW = *(*int32)(unsafe.Add(a, _consts[48]))
	ya = base.B2i32(u == mW)
	if u == mW {
		cF = a7
		hv = ya
		cG = bx
		cH = bh
		cI = bi
		cJ = bj
		goto A
	}
	mX = *(*int32)(unsafe.Add(a, _consts[66]))
	yb = base.B2i32(p == mX)
	if p == mX {
		ah = a7
		a9 = i
		bV = yb
		aS = bx
		au = bh
		av = p
		aw = c
		ax = u
		ay = j
		az = d
		aa = af
		aA = bi
		bA = Z
		aB = bj
		ai = t
		aC = f
		aD = e
		aj = g
		aE = k
		aF = l
		aG = ac
		aH = Y
		aI = n
		aJ = o
		aK = h
		goto b
	}
	mY = *(*int32)(unsafe.Add(a, _consts[67]))
	yc = base.B2i32(p == mY)
	if p == mY {
		eL = a7
		eM = yc
		eN = bx
		eO = bh
		eP = bi
		eQ = bj
		goto B
	}
	mZ = *(*int32)(unsafe.Add(a, _consts[68]))
	m0 = base.B2i32(p == mZ)
	if p == mZ {
		eR = a7
		hx = m0
		hy = bx
		eS = bh
		eT = bi
		eU = bj
		goto C
	}
	yd = *(*int32)(unsafe.Add(a, _consts[69]))
	eb = yd
	hd = m0
	goto bm
gB:
	x8 = base.B2i32(p == 0)
	if p == 0 {
		cx = a7
		ec = x8
		goto o
	}
	mU = p & 3
	if mU != 0 {
		cx = a7
		ec = mU
		goto o
	}
	mV = *(*int32)(unsafe.Add(a, uint32(p)))
	x9 = base.B2i32(mV&31 != 20)
	if mV&31 != 20 {
		cx = a7
		ec = x9
		goto o
	}
	goto gC
bn:
	m.StepsLeft = b - 1
	Fn3962(m, eb, 16873428, 0)
	a = m.M
	b = m.StepsLeft
	yf = m.G1
	if yf == 1 {
		w = eb
		x = i
		y = hd
		z = bx
		A = bh
		B = p
		C = c
		D = u
		E = d
		F = af
		G = bi
		H = Z
		I = bj
		J = t
		K = f
		L = e
		N = g
		O = k
		P = l
		Q = ac
		R = Y
		S = n
		T = o
		U = h
		V = 4
		goto a
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	m1 = base.B2i32(u == 0)
	if u == 0 {
		cF = cx
		hv = u
		cG = m1
		cH = bh
		cI = bi
		cJ = bj
		goto A
	}
	m2 = u
	m3 = m1
	goto br
bt:
	m6 = *(*int32)(unsafe.Add(a, uint32(X)))
	he = m6
	cy = base.B2i32(m6&31 != 28)
	goto bu
bv:
	if cy != 0 {
		ee = base.B2i32(he&65536 == 0)
		goto bw
	}
	yk = *(*int32)(unsafe.Add(a, uint32(X+4)))
	es = yk
	hl = cy
	bl = ed
	bm = bL
	goto bP
bx:
	if ee == 0 {
		goto gD
	}
	m7 = ee
	m8 = ed
gE:
	hk = m7
	ep = m8
	eq = bL
	er = X + 16
	goto x
gF:
	hh = hg
	bM = hf
	goto by
gD:
	hf = X + 96
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	if hg != 0 {
		goto gF
	}
	m7 = hg
	m8 = hf
	goto gE
bz:
	hi = 0
	yn = m.G1
	if yn == 2 {
		goto gG
	}
	na = hi
	nb = hi
gH:
	yu = m.G1
	if yu == 2 {
		goto gI
	}
	nc = hi
gJ:
	yB = m.G1
	if yB == 0 {
		goto gK
	}
	ef = na
	eg = nb
gL:
	yE = m.G1
	if yE == 0 {
		goto gM
	}
	eh = ef
gN:
	yG = m.G1
	nf = 0
	if base.B2i32(yG == nf)|base.B2i32(nc == nf) != 0 {
		goto gO
	}
	ng = eh
gP:
	hj = ng
Z:
	yJ = m.G1
	if yJ == 0 {
		goto gQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	yT = m.G1
	if yT == 1 {
		w = aR
		x = i
		y = X
		z = hh
		A = cy
		B = p
		C = c
		D = u
		E = d
		F = af
		G = bM
		H = Z
		I = bL
		J = t
		K = f
		L = e
		N = g
		O = k
		P = l
		Q = ac
		R = Y
		S = n
		T = o
		U = h
		V = 5
		goto a
	}
	bk = ni
	goto bA
gG:
	yo = m.G2
	yp = m.G2
	yq = *(*int32)(unsafe.Add(a, uint32(yp)))
	*(*int32)(unsafe.Add(a, uint32(yo))) = yq - 8
	yr = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(yr)))
	ys = *(*int32)(unsafe.Add(a, uint32(m9)))
	yt = *(*int32)(unsafe.Add(a, uint32(m9)+4))
	na = ys
	nb = yt
	goto gH
gR:
	yK = m.G2
	yL = *(*int32)(unsafe.Add(a, uint32(yK)))
	*(*int32)(unsafe.Add(a, uint32(yL))) = 0
	yM = m.G2
	yN = m.G2
	yO = *(*int32)(unsafe.Add(a, uint32(yN)))
	*(*int32)(unsafe.Add(a, uint32(yM))) = yO + 4
	yP = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(yP)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = eh
	*(*int32)(unsafe.Add(a, uint32(nh)+4)) = eg
	yQ = m.G2
	yR = m.G2
	yS = *(*int32)(unsafe.Add(a, uint32(yR)))
	*(*int32)(unsafe.Add(a, uint32(yQ))) = yS + 8
	ni = 0
	goto aa
gI:
	yv = m.G2
	yw = m.G2
	yx = *(*int32)(unsafe.Add(a, uint32(yw)))
	*(*int32)(unsafe.Add(a, uint32(yv))) = yx - 4
	yy = m.G2
	yz = *(*int32)(unsafe.Add(a, uint32(yy)))
	yA = *(*int32)(unsafe.Add(a, uint32(yz)))
	nc = yA
	goto gJ
gK:
	yC = m.G0
	nd = yC - 16
	m.G0 = nd
	yD = *(*int32)(unsafe.Add(a, _consts[28]))
	ef = yD
	eg = nd
	goto gL
gM:
	if ef == 0 {
		goto gS
	}
	yF = *(*int32)(unsafe.Add(a, _consts[29]))
	if yF == 0 {
		hj = ef
		goto Z
	}
	ne = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(eg)+12)) = ne
	eh = ne
	goto gN
gS:
	hj = 18715472
	goto Z
gO:
	m.StepsLeft = b - 1
	yH = Fn8833(m, eh)
	a = m.M
	b = m.StepsLeft
	yI = m.G1
	if yI == 1 {
		goto gR
	}
	ng = yH
	goto gP
gQ:
	m.G0 = eg + 16
	ni = hj
	goto aa
bB:
	if bk == 0 {
		goto ab
	}
	yV = int32(*(*uint8)(unsafe.Add(a, uint32(bk+72))))
	if yV != 0 {
		goto ab
	}
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(bk+73))))
	if nj == 0 {
		hk = nj
		ep = bM
		eq = bL
		er = X + 16
		goto x
	}
ab:
	yW = int32(*(*uint8)(unsafe.Add(a, uint32(X)+2)))
	nk = 0
	bN = nk
	ei = base.B2i32(yW&1 == nk)
	goto bC
bD:
	if ei != 0 {
		bO = bN
		em = bk
		en = bM
		eo = ei
		goto p
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bM)))
	yY = base.B2i32(ej == 0)
	if ej == 0 {
		bO = bN
		em = bk
		en = ej
		eo = yY
		goto p
	}
	yZ = *(*int32)(unsafe.Add(a, uint32(bk)))
	ek = yZ
	cz = ej
	cA = c + 4
	goto bE
bF:
	m.StepsLeft = b - 1
	y1 = Fn7433(m, cz, ek, cA)
	a = m.M
	b = m.StepsLeft
	y2 = m.G1
	if y2 == 1 {
		w = aR
		x = i
		y = X
		z = bN
		A = ek
		B = p
		C = c
		D = u
		E = d
		F = af
		G = cz
		H = Z
		I = cA
		J = t
		K = f
		L = e
		N = g
		O = k
		P = l
		Q = ac
		R = Y
		S = n
		T = o
		U = h
		V = 6
		goto a
	}
	el = y1
	goto bG
bH:
	nl = base.B2i32(el == 0)
	if el == 0 {
		bO = bN
		em = nl
		en = cz
		eo = cA
		goto p
	}
	y4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nm = y4
	nn = nl
	goto bI
bJ:
	no = bO
	goto bK
bL:
	np = em
	goto bM
bN:
	nq = *(*int32)(unsafe.Add(a, uint32(er+44)))
	nr = base.B2i32(nq != X)
	if nq != X {
		bP = aR
		at = X
		ho = X
		cC = nr
		eu = ep
		bQ = eq
		goto y
	}
	ns = X
	nt = nr
	goto bO
bQ:
	m.StepsLeft = b - 1
	y8 = Fn4729(m, p, es)
	a = m.M
	b = m.StepsLeft
	y9 = m.G1
	if y9 == 1 {
		w = aR
		x = i
		y = X
		z = es
		A = hl
		B = p
		C = c
		D = u
		E = d
		F = af
		G = bl
		H = Z
		I = bm
		J = t
		K = f
		L = e
		N = g
		O = k
		P = l
		Q = ac
		R = Y
		S = n
		T = o
		U = h
		V = 7
		goto a
	}
	ad = y8
	goto bR
bS:
	cB = base.B2i32(ad == 2)
	if ad == 2 {
		bP = aR
		at = X
		ho = ad
		cC = cB
		eu = bl
		bQ = bm
		goto y
	}
	nu = *(*int32)(unsafe.Add(a, _consts[66]))
	zb = base.B2i32(ad == nu)
	if ad == nu {
		ah = aR
		a9 = i
		bV = zb
		aS = ad
		au = cB
		av = p
		aw = c
		ax = u
		ay = j
		az = d
		aa = af
		aA = bl
		bA = Z
		aB = bm
		ai = t
		aC = f
		aD = e
		aj = g
		aE = k
		aF = l
		aG = ac
		aH = Y
		aI = n
		aJ = o
		aK = h
		goto b
	}
	nv = *(*int32)(unsafe.Add(a, _consts[67]))
	zc = base.B2i32(ad == nv)
	if ad == nv {
		eL = aR
		eM = zc
		eN = ad
		eO = cB
		eP = bl
		eQ = bm
		goto B
	}
	nw = *(*int32)(unsafe.Add(a, _consts[68]))
	nx = base.B2i32(ad == nw)
	if ad == nw {
		eR = aR
		hx = nx
		hy = ad
		eS = cB
		eT = bl
		eU = bm
		goto C
	}
	zd = *(*int32)(unsafe.Add(a, _consts[69]))
	et = zd
	hm = nx
	hn = cB
	goto bT
bU:
	m.StepsLeft = b - 1
	Fn3962(m, et, 16873428, 0)
	a = m.M
	b = m.StepsLeft
	zf = m.G1
	if zf == 1 {
		w = et
		x = i
		y = hm
		z = ad
		A = hn
		B = p
		C = c
		D = u
		E = d
		F = af
		G = bl
		H = Z
		I = bm
		J = t
		K = f
		L = e
		N = g
		O = k
		P = l
		Q = ac
		R = Y
		S = n
		T = o
		U = h
		V = 8
		goto a
	}
	goto bV
bW:
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	zi = int32(*(*uint8)(unsafe.Add(a, uint32(at)+2)))
	ev = base.B2i32(zi&1 == 0)
	goto bY
bZ:
	if ev == 0 {
		goto gT
	}
	ny = ev
	nz = eu
gU:
	eG = ny
	eH = cC
	eI = nz
	eJ = bQ
	eK = at + 16
	goto z
gV:
	hr = hq
	bR = hp
	goto b0
gT:
	hp = at + 96
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	if hq != 0 {
		goto gV
	}
	ny = hq
	nz = hp
	goto gU
b1:
	hs = 0
	zl = m.G1
	if zl == 2 {
		goto gW
	}
	nB = hs
	nC = hs
gX:
	zs = m.G1
	if zs == 2 {
		goto gY
	}
	nD = hs
gZ:
	zz = m.G1
	if zz == 0 {
		goto g0
	}
	ew = nB
	ex = nC
g1:
	zC = m.G1
	if zC == 0 {
		goto g2
	}
	ey = ew
g3:
	zE = m.G1
	nG = 0
	if base.B2i32(zE == nG)|base.B2i32(nD == nG) != 0 {
		goto g4
	}
	nH = ey
g5:
	ht = nH
ac:
	zH = m.G1
	if zH == 0 {
		goto g6
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	zR = m.G1
	if zR == 1 {
		w = bP
		x = i
		y = at
		z = hr
		A = cC
		B = p
		C = c
		D = u
		E = d
		F = af
		G = bR
		H = Z
		I = bQ
		J = t
		K = f
		L = e
		N = g
		O = k
		P = l
		Q = ac
		R = Y
		S = n
		T = o
		U = h
		V = 9
		goto a
	}
	a8 = nJ
	goto b2
gW:
	zm = m.G2
	zn = m.G2
	zo = *(*int32)(unsafe.Add(a, uint32(zn)))
	*(*int32)(unsafe.Add(a, uint32(zm))) = zo - 8
	zp = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(zp)))
	zq = *(*int32)(unsafe.Add(a, uint32(nA)))
	zr = *(*int32)(unsafe.Add(a, uint32(nA)+4))
	nB = zq
	nC = zr
	goto gX
g7:
	zI = m.G2
	zJ = *(*int32)(unsafe.Add(a, uint32(zI)))
	*(*int32)(unsafe.Add(a, uint32(zJ))) = 0
	zK = m.G2
	zL = m.G2
	zM = *(*int32)(unsafe.Add(a, uint32(zL)))
	*(*int32)(unsafe.Add(a, uint32(zK))) = zM + 4
	zN = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(zN)))
	*(*int32)(unsafe.Add(a, uint32(nI))) = ey
	*(*int32)(unsafe.Add(a, uint32(nI)+4)) = ex
	zO = m.G2
	zP = m.G2
	zQ = *(*int32)(unsafe.Add(a, uint32(zP)))
	*(*int32)(unsafe.Add(a, uint32(zO))) = zQ + 8
	nJ = 0
	goto ad
gY:
	zt = m.G2
	zu = m.G2
	zv = *(*int32)(unsafe.Add(a, uint32(zu)))
	*(*int32)(unsafe.Add(a, uint32(zt))) = zv - 4
	zw = m.G2
	zx = *(*int32)(unsafe.Add(a, uint32(zw)))
	zy = *(*int32)(unsafe.Add(a, uint32(zx)))
	nD = zy
	goto gZ
g0:
	zA = m.G0
	nE = zA - 16
	m.G0 = nE
	zB = *(*int32)(unsafe.Add(a, _consts[28]))
	ew = zB
	ex = nE
	goto g1
g2:
	if ew == 0 {
		goto g8
	}
	zD = *(*int32)(unsafe.Add(a, _consts[29]))
	if zD == 0 {
		ht = ew
		goto ac
	}
	nF = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(ex)+12)) = nF
	ey = nF
	goto g3
g8:
	ht = 18715472
	goto ac
g4:
	m.StepsLeft = b - 1
	zF = Fn8833(m, ey)
	a = m.M
	b = m.StepsLeft
	zG = m.G1
	if zG == 1 {
		goto g7
	}
	nH = zF
	goto g5
g6:
	m.G0 = ex + 16
	nJ = ht
	goto ad
b3:
	if a8 == 0 {
		goto ae
	}
	zT = int32(*(*uint8)(unsafe.Add(a, uint32(a8+72))))
	if zT != 0 {
		goto ae
	}
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(a8+73))))
	if nK == 0 {
		eG = nK
		eH = a8
		eI = bR
		eJ = bQ
		eK = at + 16
		goto z
	}
ae:
	zU = int32(*(*uint8)(unsafe.Add(a, uint32(at)+2)))
	nL = 0
	bS = nL
	ez = base.B2i32(zU&1 == nL)
	goto b4
b5:
	if ez != 0 {
		bT = bS
		eD = a8
		eE = bR
		eF = ez
		goto q
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bR)))
	zW = base.B2i32(eA == 0)
	if eA == 0 {
		bT = bS
		eD = a8
		eE = eA
		eF = zW
		goto q
	}
	zX = *(*int32)(unsafe.Add(a, uint32(a8)))
	eB = zX
	cD = eA
	cE = c + 4
	goto b6
b7:
	m.StepsLeft = b - 1
	zZ = Fn7433(m, cD, eB, cE)
	a = m.M
	b = m.StepsLeft
	z0 = m.G1
	if z0 == 1 {
		w = bP
		x = i
		y = at
		z = bS
		A = eB
		B = p
		C = c
		D = u
		E = d
		F = af
		G = cD
		H = Z
		I = cE
		J = t
		K = f
		L = e
		N = g
		O = k
		P = l
		Q = ac
		R = Y
		S = n
		T = o
		U = h
		V = 10
		goto a
	}
	eC = zZ
	goto b8
b9:
	nM = base.B2i32(eC == 0)
	if eC == 0 {
		bT = bS
		eD = nM
		eE = cD
		eF = cE
		goto q
	}
	z2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nN = z2
	nO = nM
	goto ca
cb:
	nP = bT
	goto cc
cd:
	nQ = at
	goto ce
cf:
	hu = *(*int32)(unsafe.Add(a, uint32(eK+4)))
	if hu != 0 {
		aR = bP
		X = hu
		m4 = eG
		m5 = eH
		ed = eI
		bL = eJ
		goto bs
	}
	nR = hu
	goto cg
ch:
	nS = base.B2i32(Z != Y)
	if Z != Y {
		a7 = cF
		mQ = nS
		bx = cG
		bh = cH
		mR = p
		bi = cI
		hb = Z
		bj = cJ
		goto bi
	}
	hw = nS
	goto ci
cj:
	nT = z7
	goto ck
cl:
	nU = *(*int32)(unsafe.Add(a, uint32(g)))
	z9 = *(*int32)(unsafe.Add(a, uint32(nU)))
	cq = eR
	cr = z9
	bu = nU
	cs = eS
	d5 = p
	mD = u
	d6 = af
	ct = eT
	cu = Z
	cv = eU
	t = t + 1
	d7 = ac
	d8 = Y
	goto bf
cn:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cL
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cK
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 3
	Ab = *(*int32)(unsafe.Add(a, _consts[70]))
	e5 = Ab
	goto co
cp:
	cM = 0
	Ad = m.G1
	if Ad == 2 {
		goto g9
	}
	e6 = e5
	nW = cM
	nX = cM
	e7 = cM
	nY = cM
ha:
	An = m.G1
	if An == 2 {
		goto hb
	}
	cO = cM
hc:
	Au = m.G1
	if Au == 0 {
		goto hd
	}
	e8 = nW
	e9 = nX
	fa = nY
he:
	Az = m.G1
	n3 = 0
	if base.B2i32(Az == n3)|base.B2i32(cO == n3) != 0 {
		goto hf
	}
	by = e6
hg:
	AC = m.G1
	if base.B2i32(AC == 0)|base.B2i32(cO == 1) != 0 {
		goto hh
	}
	bz = e8
hi:
	AF = m.G1
	if AF == 0 {
		goto hj
	}
	fb = e7
hk:
	AH = m.G1
	if base.B2i32(AH == 0)|base.B2i32(cO == 2) != 0 {
		goto hl
	}
hm:
	AJ = m.G1
	if base.B2i32(AJ == 0)|base.B2i32(cO == 3) != 0 {
		goto hn
	}
ho:
	AL = m.G1
	if AL == 0 {
		goto hp
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	AV = m.G1
	if AV == 1 {
		w = e5
		x = i
		y = eV
		z = cK
		A = eW
		B = cL
		C = c
		D = eX
		E = d
		F = eY
		G = eZ
		H = e0
		I = e1
		J = e2
		K = f
		L = e
		N = g
		O = k
		P = l
		Q = e3
		R = e4
		S = n
		T = o
		U = h
		V = 11
		goto a
	}
	fg = oa
	goto cq
g9:
	Ae = m.G2
	Af = m.G2
	Ag = *(*int32)(unsafe.Add(a, uint32(Af)))
	*(*int32)(unsafe.Add(a, uint32(Ae))) = Ag - 20
	Ah = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(Ah)))
	Ai = *(*int32)(unsafe.Add(a, uint32(cN)))
	Aj = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	Ak = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	Al = *(*int32)(unsafe.Add(a, uint32(cN)+16))
	Am = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	e6 = Ai
	nW = Am
	nX = Aj
	e7 = Ak
	nY = Al
	goto ha
l:
	AM = m.G2
	AN = *(*int32)(unsafe.Add(a, uint32(AM)))
	*(*int32)(unsafe.Add(a, uint32(AN))) = ff
	AO = m.G2
	AP = m.G2
	AQ = *(*int32)(unsafe.Add(a, uint32(AP)))
	*(*int32)(unsafe.Add(a, uint32(AO))) = AQ + 4
	AR = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(AR)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = fc
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = fd
	*(*int32)(unsafe.Add(a, uint32(cP)+8)) = e9
	*(*int32)(unsafe.Add(a, uint32(cP)+12)) = fe
	*(*int32)(unsafe.Add(a, uint32(cP)+16)) = fa
	AS = m.G2
	AT = m.G2
	AU = *(*int32)(unsafe.Add(a, uint32(AT)))
	*(*int32)(unsafe.Add(a, uint32(AS))) = AU + 20
	oa = 0
	goto af
hb:
	Ao = m.G2
	Ap = m.G2
	Aq = *(*int32)(unsafe.Add(a, uint32(Ap)))
	*(*int32)(unsafe.Add(a, uint32(Ao))) = Aq - 4
	Ar = m.G2
	As = *(*int32)(unsafe.Add(a, uint32(Ar)))
	At = *(*int32)(unsafe.Add(a, uint32(As)))
	cO = At
	goto hc
hd:
	Av = m.G0
	hz = Av - 16
	m.G0 = hz
	nZ = *(*int32)(unsafe.Add(a, _consts[18]))
	if nZ != 0 {
		goto hq
	}
	n0 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(hz)+8)) = n0
	Aw = *(*int32)(unsafe.Add(a, uint32(n0+28)))
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw+12)))
	n1 = Ax
hr:
	n2 = n1 + 328
	Ay = *(*int32)(unsafe.Add(a, uint32(n2)))
	e8 = n2
	e9 = hz
	fa = Ay
	goto he
hq:
	n1 = nZ
	goto hr
hf:
	m.StepsLeft = b - 1
	AA = Fn4445(m, fa, e6)
	a = m.M
	b = m.StepsLeft
	AB = m.G1
	if AB == 1 {
		fc = e6
		fd = e8
		fe = e7
		ff = 0
		goto l
	}
	by = AA
	goto hg
hh:
	m.StepsLeft = b - 1
	AD = Fn3990(m, by, 18082768)
	a = m.M
	b = m.StepsLeft
	n4 = 1
	AE = m.G1
	if AE == n4 {
		fc = by
		fd = e8
		fe = e7
		ff = n4
		goto l
	}
	bz = AD
	goto hi
hj:
	n5 = *(*int32)(unsafe.Add(a, _consts[18]))
	if n5 != 0 {
		hA = n5
		goto ag
	}
	n6 = 0
	n7 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(e9)+12)) = n7
	n8 = *(*int32)(unsafe.Add(a, uint32(n7+28)))
	if n8 == n6 {
		hA = n6
		goto ag
	}
	AG = *(*int32)(unsafe.Add(a, uint32(n8+12)))
	hA = AG
ag:
	*(*int32)(unsafe.Add(a, uint32(bz+12))) = hA
	n9 = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(bz+16))) = n9
	fb = n9
	goto hk
hl:
	m.StepsLeft = b - 1
	Fn8849(m, bz, by, fb)
	a = m.M
	b = m.StepsLeft
	AI = m.G1
	if AI == 1 {
		fc = by
		fd = bz
		fe = fb
		ff = 2
		goto l
	}
	goto hm
hn:
	m.StepsLeft = b - 1
	Fn3772(m, bz, fa)
	a = m.M
	b = m.StepsLeft
	AK = m.G1
	if AK == 1 {
		fc = by
		fd = bz
		fe = fb
		ff = 3
		goto l
	}
	goto ho
hp:
	m.G0 = e9 + 16
	oa = by
	goto af
cr:
	fh = i
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn8052(m, fg, fh)
	a = m.M
	b = m.StepsLeft
	AY = m.G1
	if AY == 1 {
		w = fg
		x = fh
		y = eV
		z = cK
		A = eW
		B = cL
		C = c
		D = eX
		E = d
		F = eY
		G = eZ
		H = e0
		I = e1
		J = e2
		K = f
		L = e
		N = g
		O = k
		P = l
		Q = e3
		R = e4
		S = n
		T = o
		U = h
		V = 12
		goto a
	}
	goto cu
cv:
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	A1 = *(*int32)(unsafe.Add(a, uint32(hB+24)))
	*(*int32)(unsafe.Add(a, uint32(A1+76))) = hE
	iJ = hC
	iK = hD
	goto F
cy:
	A3 = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	ow = A3 | 128
	*(*uint8)(unsafe.Add(a, uint32(bU))) = uint8(ow)
	aT = fi
	aU = fj
	bB = ow
	bn = fk
	ba = fl
	bo = fm
	v = fn
	bp = fo
	aV = fp
	aL = bU
	aW = fq
	bb = fr
	aX = 1
	aY = fs
	aZ = ft
	ak = fu
	a0 = fv
	a1 = fw
	al = fx
	am = fy
	a2 = fz
	a3 = fA
	a4 = fB
	aM = fC
	a5 = fD
	goto c
cz:
	A5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	fE = A5
	goto cA
cB:
	m.StepsLeft = b - 1
	A7 = Fn3093(m, fE, ai)
	a = m.M
	b = m.StepsLeft
	A8 = m.G1
	if A8 == 1 {
		w = ah
		x = a9
		y = fE
		z = aS
		A = au
		B = av
		C = aw
		D = ax
		E = az
		F = aa
		G = aA
		H = bA
		I = aB
		J = ai
		K = aC
		L = aD
		N = aj
		O = aE
		P = aF
		Q = aG
		R = aH
		S = aI
		T = aJ
		U = aK
		V = 13
		goto a
	}
	ox = A7
	goto cC
cD:
	hH = 1
	hI = base.B2i32(aa == 10)
	if aa == 10 {
		aT = ah
		aU = a9
		bB = hI
		bn = aS
		ba = au
		bo = av
		v = aw
		bp = ax
		aV = ay
		aL = az
		aW = aa
		bb = aA
		aX = hH
		aY = aB
		aZ = ai
		ak = aC
		a0 = aD
		a1 = aj
		al = aE
		am = aF
		a2 = aG
		a3 = aH
		a4 = aI
		aM = aJ
		a5 = aK
		goto c
	}
	if int32(1)<<(uint(aa)%32)&131082 != 0 {
		goto hs
	}
	oy = 0
ht:
	if oy != 0 {
		fP = ah
		ij = a9
		ik = hI
		il = aS
		im = au
		in = av
		fQ = aw
		io = ax
		ip = ay
		iq = az
		ir = aa
		is = aA
		fR = hH
		it = aB
		iu = ai
		iv = aC
		iw = aD
		ix = aj
		iy = aE
		iz = aF
		iA = aG
		iB = aH
		iC = aI
		iD = aJ
		iE = aK
		goto E
	}
	Ba = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	Bb = *(*int32)(unsafe.Add(a, uint32(Ba+220)))
	cQ = base.B2i32(aa != Bb)
	hJ = hI
	fF = hH
	goto cE
hs:
	oy = base.B2i32(uint32(aa) <= 17)
	goto ht
cF:
	oz = Bc
	goto cG
cH:
	Bd = m.G1
	if base.B2i32(Bd == 0)|base.B2i32(ay == 14) != 0 {
		goto hu
	}
	oJ = aa
hv:
	fJ = oJ
	goto cI
hu:
	oA = 0
	Be = m.G1
	if Be == 2 {
		goto hw
	}
	fG = aa
	oC = oA
hx:
	Bl = m.G1
	if Bl == 2 {
		goto hy
	}
	hK = oA
hz:
	Bs = m.G1
	if Bs == 0 {
		goto hA
	}
	fH = oC
hB:
	Bv = m.G1
	oD = 0
	if base.B2i32(Bv == oD)|base.B2i32(hK == oD) != 0 {
		goto hC
	}
	fI = fH
hD:
	By = m.G1
	if base.B2i32(By == 0)|base.B2i32(hK == 1) != 0 {
		goto hE
	}
hF:
	BA = m.G1
	if BA == 0 {
		goto hG
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	BK = m.G1
	if BK == 1 {
		w = ah
		x = cQ
		y = hJ
		z = aS
		A = au
		B = av
		C = aw
		D = ax
		E = az
		F = aa
		G = aA
		H = fF
		I = aB
		J = ai
		K = aC
		L = aD
		N = aj
		O = aE
		P = aF
		Q = aG
		R = aH
		S = aI
		T = aJ
		U = aK
		V = 14
		goto a
	}
	oJ = oI
	goto hv
hw:
	Bf = m.G2
	Bg = m.G2
	Bh = *(*int32)(unsafe.Add(a, uint32(Bg)))
	*(*int32)(unsafe.Add(a, uint32(Bf))) = Bh - 8
	Bi = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(Bi)))
	Bj = *(*int32)(unsafe.Add(a, uint32(oB)))
	Bk = *(*int32)(unsafe.Add(a, uint32(oB)+4))
	fG = Bj
	oC = Bk
	goto hx
ai:
	BB = m.G2
	BC = *(*int32)(unsafe.Add(a, uint32(BB)))
	*(*int32)(unsafe.Add(a, uint32(BC))) = oG
	BD = m.G2
	BE = m.G2
	BF = *(*int32)(unsafe.Add(a, uint32(BE)))
	*(*int32)(unsafe.Add(a, uint32(BD))) = BF + 4
	BG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(BG)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = fG
	*(*int32)(unsafe.Add(a, uint32(oH)+4)) = oF
	BH = m.G2
	BI = m.G2
	BJ = *(*int32)(unsafe.Add(a, uint32(BI)))
	*(*int32)(unsafe.Add(a, uint32(BH))) = BJ + 8
	oI = 0
	goto ah
hy:
	Bm = m.G2
	Bn = m.G2
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)))
	*(*int32)(unsafe.Add(a, uint32(Bm))) = Bo - 4
	Bp = m.G2
	Bq = *(*int32)(unsafe.Add(a, uint32(Bp)))
	Br = *(*int32)(unsafe.Add(a, uint32(Bq)))
	hK = Br
	goto hz
hA:
	Bt = *(*int32)(unsafe.Add(a, uint32(fG+4)))
	m.StepsLeft = b - 1
	Bu = Fn6025(m, Bt)
	a = m.M
	b = m.StepsLeft
	fH = Bu
	goto hB
hC:
	m.StepsLeft = b - 1
	Bw = Fn6037(m, fH)
	a = m.M
	b = m.StepsLeft
	Bx = m.G1
	if Bx == 1 {
		oF = fH
		oG = 0
		goto ai
	}
	fI = Bw
	goto hD
hE:
	m.StepsLeft = b - 1
	Fn6027(m, fI, fG)
	a = m.M
	b = m.StepsLeft
	oE = 1
	Bz = m.G1
	if Bz == oE {
		oF = fI
		oG = oE
		goto ai
	}
	goto hF
hG:
	oI = fI
	goto ah
cJ:
	hL = ah + 160
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(hL))))
	oK = 1
	oL = base.B2i32(uint32(oK) < uint32(hM&3-oK))
	if oL == 0 {
		goto hH
	}
	oN = oL
hI:
	hN = oN
	hO = hL
	hP = hM
	goto cK
hH:
	oM = hM & 252
	*(*uint8)(unsafe.Add(a, uint32(hL))) = uint8(oM)
	oN = oM
	goto hI
cL:
	BN = m.G1
	if BN == 2 {
		goto hJ
	}
	hQ = fJ
hK:
	BU = m.G1
	BV = m.G1
	if BV == 2 {
		goto hL
	}
	oO = 0
hM:
	if base.B2i32(BU == 0)|base.B2i32(oO == 0) != 0 {
		goto hN
	}
hO:
	B3 = m.G1
	if B3 == 0 {
		goto hP
	}
hQ:
	Ce = m.G1
	if Ce == 1 {
		w = hN
		x = cQ
		y = hO
		z = hP
		A = au
		B = av
		C = aw
		D = ax
		E = az
		F = fJ
		G = aA
		H = fF
		I = aB
		J = ai
		K = aC
		L = aD
		N = aj
		O = aE
		P = aF
		Q = aG
		R = aH
		S = aI
		T = aJ
		U = aK
		V = 15
		goto a
	}
	goto cM
hJ:
	BO = m.G2
	BP = m.G2
	BQ = *(*int32)(unsafe.Add(a, uint32(BP)))
	*(*int32)(unsafe.Add(a, uint32(BO))) = BQ - 4
	BR = m.G2
	BS = *(*int32)(unsafe.Add(a, uint32(BR)))
	BT = *(*int32)(unsafe.Add(a, uint32(BS)))
	hQ = BT
	goto hK
hR:
	B4 = m.G2
	B5 = *(*int32)(unsafe.Add(a, uint32(B4)))
	*(*int32)(unsafe.Add(a, uint32(B5))) = 0
	B6 = m.G2
	B7 = m.G2
	B8 = *(*int32)(unsafe.Add(a, uint32(B7)))
	oP = 4
	*(*int32)(unsafe.Add(a, uint32(B6))) = B8 + oP
	B9 = m.G2
	Ca = *(*int32)(unsafe.Add(a, uint32(B9)))
	*(*int32)(unsafe.Add(a, uint32(Ca))) = hQ
	Cb = m.G2
	Cc = m.G2
	Cd = *(*int32)(unsafe.Add(a, uint32(Cc)))
	*(*int32)(unsafe.Add(a, uint32(Cb))) = Cd + oP
	goto hQ
hL:
	BW = m.G2
	BX = m.G2
	BY = *(*int32)(unsafe.Add(a, uint32(BX)))
	*(*int32)(unsafe.Add(a, uint32(BW))) = BY - 4
	BZ = m.G2
	B0 = *(*int32)(unsafe.Add(a, uint32(BZ)))
	B1 = *(*int32)(unsafe.Add(a, uint32(B0)))
	oO = B1
	goto hM
hN:
	m.StepsLeft = b - 1
	Fn4103(m, hQ, 6, 10)
	a = m.M
	b = m.StepsLeft
	B2 = m.G1
	if B2 == 1 {
		goto hR
	}
	goto hO
hP:
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	if ak&16 != 0 {
		fP = aT
		ij = aU
		ik = bB
		il = bn
		im = ba
		in = bo
		fQ = v
		io = bp
		ip = aV
		iq = aL
		ir = aW
		is = bb
		fR = aX
		it = aY
		iu = aZ
		iv = ak
		iw = a0
		ix = a1
		iy = al
		iz = am
		iA = a2
		iB = a3
		iC = a4
		iD = aM
		iE = a5
		goto E
	}
	fK = base.B2i32(ak&1 == 0)
	goto cP
cQ:
	if fK != 0 {
		id = fK
		pb = bn
		ie = ba
		ig = bo
		ih = bp
		ii = bb
		goto cZ
	}
	Ci = *(*int32)(unsafe.Add(a, _consts[71]))
	oQ = Ci * 1000
	hR = int32(*(*int8)(unsafe.Add(a, uint32(aM))))
	hS = 0
	Cj = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if Cj&3 == hS {
		goto hS
	}
hT:
	if hS < hR {
		goto hU
	}
	oR = int32(uint32(oQ) >> (uint(hS-hR) % 32))
hV:
	oS = *(*int32)(unsafe.Add(a, uint32(al)))
	Cl = *(*int32)(unsafe.Add(a, uint32(oS+28)))
	oT = *(*int32)(unsafe.Add(a, uint32(Cl+12)))
	Cm = int32(*(*uint8)(unsafe.Add(a, uint32(oT+22))))
	cR = oR
	cS = oS
	cT = oT
	fL = base.B2i32(Cm&32 == 0)
	goto cR
hS:
	Ck = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = Ck + 10000
	goto hT
hU:
	oR = oQ << (uint(hR) % 32)
	goto hV
cS:
	if fL != 0 {
		hW = cS
		hX = ba
		hY = fL
		hZ = bb
		goto cW
	}
	hT = *(*int32)(unsafe.Add(a, uint32(cS+8)))
	oU = *(*int32)(unsafe.Add(a, uint32(hT+12)))
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = 10
	*(*int64)(unsafe.Add(a, uint32(v)+28)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(v)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = oU
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = hT
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = cS
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = 0
	fM = v + 4
	hU = hT
	fN = cT + 16
	hV = oU
	goto cT
cU:
	m.StepsLeft = b - 1
	Fn9069(m, fM, fN, 0)
	a = m.M
	b = m.StepsLeft
	Cp = m.G1
	if Cp == 1 {
		w = aT
		x = aU
		y = cR
		z = fM
		A = hU
		B = cT
		C = v
		D = fN
		E = aL
		F = aW
		G = hV
		H = aX
		I = aY
		J = aZ
		K = ak
		L = a0
		N = a1
		O = al
		P = am
		Q = a2
		R = a3
		S = a4
		T = aM
		U = a5
		V = 16
		goto a
	}
	goto cV
cX:
	cU = 0
	Cr = m.G1
	if Cr == 2 {
		goto hW
	}
	h0 = cR
	oV = cU
	h1 = cU
	oW = cU
	h2 = cU
hX:
	CB = m.G1
	if CB == 2 {
		goto hY
	}
	oX = cU
hZ:
	CI = m.G1
	if CI == 0 {
		goto h0
	}
	h8 = oV
	o1 = h1
	fO = oW
	o2 = h2
h1:
	CM = m.G1
	if CM == 0 {
		goto h2
	}
	cX = h0
	ia = h8
	ib = o1
	ic = o2
h3:
	CO = m.G1
	o7 = 0
	if base.B2i32(CO == o7)|base.B2i32(oX == o7) != 0 {
		goto h4
	}
h5:
	CR = m.G1
	if CR == 0 {
		goto h6
	}
m:
	CX = m.G1
	if CX == 0 {
		goto h7
	}
aj:
	C7 = m.G1
	if C7 == 1 {
		w = aT
		x = aU
		y = cR
		z = hW
		A = hX
		B = cT
		C = v
		D = hY
		E = aL
		F = aW
		G = hZ
		H = aX
		I = aY
		J = aZ
		K = ak
		L = a0
		N = a1
		O = al
		P = am
		Q = a2
		R = a3
		S = a4
		T = aM
		U = a5
		V = 17
		goto a
	}
	goto cY
hW:
	Cs = m.G2
	Ct = m.G2
	Cu = *(*int32)(unsafe.Add(a, uint32(Ct)))
	*(*int32)(unsafe.Add(a, uint32(Cs))) = Cu - 20
	Cv = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(Cv)))
	Cw = *(*int32)(unsafe.Add(a, uint32(cV)))
	Cx = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	Cy = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	Cz = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	CA = *(*int32)(unsafe.Add(a, uint32(cV)+16))
	h0 = Cw
	oV = Cx
	h1 = CA
	oW = Cy
	h2 = Cz
	goto hX
h8:
	CY = m.G2
	CZ = *(*int32)(unsafe.Add(a, uint32(CY)))
	*(*int32)(unsafe.Add(a, uint32(CZ))) = 0
	C0 = m.G2
	C1 = m.G2
	C2 = *(*int32)(unsafe.Add(a, uint32(C1)))
	*(*int32)(unsafe.Add(a, uint32(C0))) = C2 + 4
	C3 = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(C3)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = cX
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = ia
	*(*int32)(unsafe.Add(a, uint32(cY)+8)) = fO
	*(*int32)(unsafe.Add(a, uint32(cY)+12)) = ic
	*(*int32)(unsafe.Add(a, uint32(cY)+16)) = ib
	C4 = m.G2
	C5 = m.G2
	C6 = *(*int32)(unsafe.Add(a, uint32(C5)))
	*(*int32)(unsafe.Add(a, uint32(C4))) = C6 + 20
	goto aj
hY:
	CC = m.G2
	CD = m.G2
	CE = *(*int32)(unsafe.Add(a, uint32(CD)))
	*(*int32)(unsafe.Add(a, uint32(CC))) = CE - 4
	CF = m.G2
	CG = *(*int32)(unsafe.Add(a, uint32(CF)))
	CH = *(*int32)(unsafe.Add(a, uint32(CG)))
	oX = CH
	goto hZ
h0:
	CJ = m.G0
	h3 = CJ - 16
	m.G0 = h3
	oY = *(*int32)(unsafe.Add(a, _consts[18]))
	if oY != 0 {
		h5 = oY
		h6 = h1
		h7 = h2
		goto ak
	}
	oZ = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(h3)+8)) = oZ
	h4 = 0
	cW = *(*int32)(unsafe.Add(a, uint32(oZ+28)))
	o0 = base.B2i32(cW == h4)
	if cW == h4 {
		h5 = h4
		h6 = cW
		h7 = o0
		goto ak
	}
	CK = *(*int32)(unsafe.Add(a, uint32(cW+12)))
	h5 = CK
	h6 = cW
	h7 = o0
ak:
	m.StepsLeft = b - 1
	CL = Fn6608(m, h5)
	a = m.M
	b = m.StepsLeft
	h8 = base.B2i32(CL == 1)
	o1 = h6
	fO = h3
	o2 = h7
	goto h1
h2:
	if h8 != 0 {
		goto m
	}
	o3 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(fO)+12)) = o3
	h9 = *(*int32)(unsafe.Add(a, uint32(o3+28)))
	o4 = h9 + 164
	CN = *(*int32)(unsafe.Add(a, uint32(o4)))
	if uint32(CN) < uint32(h0) {
		goto m
	}
	o5 = h9 + 24
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	*(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[72]))) = 0
	cX = o5
	ia = h9
	ib = o4
	ic = o6 + 112
	goto h3
h4:
	m.StepsLeft = b - 1
	CP = Fn9630(m, ic)
	a = m.M
	b = m.StepsLeft
	CQ = m.G1
	if CQ == 1 {
		goto h8
	}
	goto h5
h6:
	CS = *(*int32)(unsafe.Add(a, uint32(cX)))
	m.StepsLeft = b - 1
	Fn8060(m, CS+104)
	a = m.M
	b = m.StepsLeft
	o8 = 0
	*(*int32)(unsafe.Add(a, uint32(ib))) = o8
	o9 = *(*int32)(unsafe.Add(a, uint32(ia+12)))
	CT = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(o9+228))) = CT
	CU = *(*int32)(unsafe.Add(a, uint32(o9+244)))
	if CU == o8 {
		goto m
	}
	CV = *(*int32)(unsafe.Add(a, uint32(cX)))
	pa = CV + 16
	CW = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(pa))) = CW | 4
	goto m
h7:
	m.G0 = fO + 16
	goto aj
c0:
	C9 = *(*int32)(unsafe.Add(a, uint32(al)))
	ae = aT
	i = aU
	jn = id
	cZ = C9
	jo = ie
	jp = ig
	c = v
	jq = ih
	j = aV
	d = aL
	an = aW
	jr = ii
	bq = aX
	ao = aY
	ap = aZ
	js = ak
	e = a0
	g = a1
	k = al
	l = am
	aq = a2
	ar = a3
	n = a4
	o = aM
	h = a5
	goto av
c1:
	pc = 0
	Db = m.G1
	if Db == 2 {
		goto h9
	}
	bW = fP
ia:
	Di = m.G1
	if Di == 2 {
		goto ib
	}
	iF = pc
ic:
	Dp = m.G1
	pd = 0
	if base.B2i32(Dp == pd)|base.B2i32(iF == pd) != 0 {
		goto id
	}
ie:
	DU = m.G1
	if DU == 0 {
		goto ig
	}
	iI = bW
ih:
	DX = m.G1
	if base.B2i32(DX == 0)|base.B2i32(iF == 1) != 0 {
		goto ii
	}
ij:
	DZ = m.G1
	if DZ == 0 {
		goto ik
	}
il:
	Ea = m.G1
	if Ea == 1 {
		w = fP
		x = ij
		y = ik
		z = il
		A = im
		B = in
		C = fQ
		D = io
		E = iq
		F = ir
		G = is
		H = fR
		I = it
		J = iu
		K = iv
		L = iw
		N = ix
		O = iy
		P = iz
		Q = iA
		R = iB
		S = iC
		T = iD
		U = iE
		V = 18
		goto a
	}
	goto c2
h9:
	Dc = m.G2
	Dd = m.G2
	De = *(*int32)(unsafe.Add(a, uint32(Dd)))
	*(*int32)(unsafe.Add(a, uint32(Dc))) = De - 4
	Df = m.G2
	Dg = *(*int32)(unsafe.Add(a, uint32(Df)))
	Dh = *(*int32)(unsafe.Add(a, uint32(Dg)))
	bW = Dh
	goto ia
al:
	D0 = m.G2
	D1 = *(*int32)(unsafe.Add(a, uint32(D0)))
	*(*int32)(unsafe.Add(a, uint32(D1))) = pl
	D2 = m.G2
	D3 = m.G2
	D4 = *(*int32)(unsafe.Add(a, uint32(D3)))
	pm = 4
	*(*int32)(unsafe.Add(a, uint32(D2))) = D4 + pm
	D5 = m.G2
	D6 = *(*int32)(unsafe.Add(a, uint32(D5)))
	*(*int32)(unsafe.Add(a, uint32(D6))) = pk
	D7 = m.G2
	D8 = m.G2
	D9 = *(*int32)(unsafe.Add(a, uint32(D8)))
	*(*int32)(unsafe.Add(a, uint32(D7))) = D9 + pm
	goto il
ib:
	Dj = m.G2
	Dk = m.G2
	Dl = *(*int32)(unsafe.Add(a, uint32(Dk)))
	*(*int32)(unsafe.Add(a, uint32(Dj))) = Dl - 4
	Dm = m.G2
	Dn = *(*int32)(unsafe.Add(a, uint32(Dm)))
	Do = *(*int32)(unsafe.Add(a, uint32(Dn)))
	iF = Do
	goto ic
id:
	Dq = m.G1
	if Dq == 2 {
		goto im
	}
	iG = bW
in:
	Dx = m.G1
	if Dx == 2 {
		goto io
	}
	pe = pc
ip:
	DE = m.G1
	if DE == 0 {
		goto iq
	}
	iH = iG
ir:
	DG = m.G1
	pf = 0
	if base.B2i32(DG == pf)|base.B2i32(pe == pf) != 0 {
		goto is
	}
am:
	DT = m.G1
	if DT == 1 {
		pk = bW
		pl = 0
		goto al
	}
	goto ie
im:
	Dr = m.G2
	Ds = m.G2
	Dt = *(*int32)(unsafe.Add(a, uint32(Ds)))
	*(*int32)(unsafe.Add(a, uint32(Dr))) = Dt - 4
	Du = m.G2
	Dv = *(*int32)(unsafe.Add(a, uint32(Du)))
	Dw = *(*int32)(unsafe.Add(a, uint32(Dv)))
	iG = Dw
	goto in
it:
	DJ = m.G2
	DK = *(*int32)(unsafe.Add(a, uint32(DJ)))
	*(*int32)(unsafe.Add(a, uint32(DK))) = 0
	DL = m.G2
	DM = m.G2
	DN = *(*int32)(unsafe.Add(a, uint32(DM)))
	pg = 4
	*(*int32)(unsafe.Add(a, uint32(DL))) = DN + pg
	DO = m.G2
	DP = *(*int32)(unsafe.Add(a, uint32(DO)))
	*(*int32)(unsafe.Add(a, uint32(DP))) = iH
	DQ = m.G2
	DR = m.G2
	DS = *(*int32)(unsafe.Add(a, uint32(DR)))
	*(*int32)(unsafe.Add(a, uint32(DQ))) = DS + pg
	goto am
io:
	Dy = m.G2
	Dz = m.G2
	DA = *(*int32)(unsafe.Add(a, uint32(Dz)))
	*(*int32)(unsafe.Add(a, uint32(Dy))) = DA - 4
	DB = m.G2
	DC = *(*int32)(unsafe.Add(a, uint32(DB)))
	DD = *(*int32)(unsafe.Add(a, uint32(DC)))
	pe = DD
	goto ip
iq:
	DF = *(*int32)(unsafe.Add(a, uint32(iG+180)))
	iH = DF
	goto ir
is:
	m.StepsLeft = b - 1
	DH = Fn3095(m, iH)
	a = m.M
	b = m.StepsLeft
	DI = m.G1
	if DI == 1 {
		goto it
	}
	goto am
ig:
	ph = bW + 160
	DV = int32(*(*uint8)(unsafe.Add(a, uint32(ph))))
	DW = DV&236 | 16
	*(*uint8)(unsafe.Add(a, uint32(ph))) = uint8(DW)
	pi = *(*int32)(unsafe.Add(a, uint32(bW+24)))
	*(*int32)(unsafe.Add(a, uint32(pi+76))) = 17
	iI = pi
	goto ih
ii:
	m.StepsLeft = b - 1
	Fn4111(m, iI, 8)
	a = m.M
	b = m.StepsLeft
	pj = 1
	DY = m.G1
	if DY == pj {
		pk = iI
		pl = pj
		goto al
	}
	goto ij
ik:
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	m.G0 = iJ + 48
	m.StepsLeft = b
	return iK
}
func Fn8760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, ub, uc, ud, ue, uf, I, ug, uh, ui, uj, uk, ul, um, un, uo int32
	var up, uq, ur, us, ut, uu, uv, uw, ux, uy, uz, uA, uB, uC, uD, uE int32
	var at, bk, dh, W, ns, nt, ia, eH, aA, ib, aB, eI, aC, aD, aE, aF int32
	var aG, aH, eJ, di, aI, aJ, aK, aL, eK, uF, uG, uH, uI, uJ, uK, uL int32
	var d, uM, uN, nu, uO, eL, c, uP, dj, ic, nv, uQ, uR, uS, nw, nx int32
	var id, ie, F, uT, ny, nz, uU, uV, uW, uX, uY, ig, uZ, u0, u1, eM int32
	var bl, nA, u2, u3, u4, u5, u6, u7, u8, eN, u9, va, ih, au, vb, nB int32
	var ii, vc, nC, vd, ve, eO, vf, vg, vh, eP, vi, vj, nD, vk, ij, vl int32
	var eQ, ik, vm, vn, vo, nE, vp, il, im, in, vq, vr, vs, vt, vu, vv int32
	var io, vw, vx, vy, nF, vz, G, vA, vB, vC, vD, nG, vE, ip, vF, nH int32
	var nI, iq, ir, is, nJ, it, nK, nL, nM, nN, nO, vG, iu, eR, nP, iv int32
	var iw, ix, iy, iz, iA, aM, iB, H, vH, eS, vI, vJ, nQ, nR, nS, dk int32
	var dl, eT, dm, eU, vK, eV, vL, nT, vM, eW, vN, dn, iC, vO, eX, vP int32
	var vQ, vR, vS, vT, iD, vU, vV, vW, do, nU, nV, vX, vY, vZ, v0, v1 int32
	var v2, v3, iE, v4, v5, v6, eY, iF, v7, eZ, v8, v9, wa, bK, bL, dp int32
	var nW, wb, wc, wd, nX, dq, nY, we, e0, wf, nZ, wg, wh, iG, wi, n0 int32
	var iH, wj, wk, n1, wl, n2, dr, wm, wn, n3, iI, wo, wp, n4, e1, wq int32
	var n5, n6, n7, wr, ws, wt, wu, wv, ww, iJ, wx, wy, wz, n8, n9, wA int32
	var oa, wB, wC, wD, bM, ob, wE, oc, wF, od, oe, e2, iK, iL, iM, wG int32
	var bm, aT, of, aZ, a0, wH, bn, aU, wI, wJ, wK, wL, e3, wM, wN, og int32
	var wO, wP, wQ, wR, wS, oh, wT, wU, e4, oi, wV, iN, wW, wX, wY, wZ int32
	var w0, w1, w2, w3, oj, w4, w5, iO, w6, ok, w7, w8, iP, w9, xa, xb int32
	var xc, xd, xe, ol, xf, xg, xh, om, xi, bc, xj, on, xk, xl, oo, e5 int32
	var xm, e6, xn, xo, xp, xq, xr, iQ, xs, xt, xu, ds, op, oq, xv, xw int32
	var xx, xy, xz, xA, xB, dt, xC, xD, or, os, bo, ot, du, xE, xF, xG int32
	var ou, xH, xI, iR, xJ, e7, xK, dv, xL, xM, ov, xN, e8, xO, ow, xP int32
	var e9, xQ, xR, xS, iS, xT, iT, xU, xV, xW, fa, fb, fc, xX, xY, xZ int32
	var x0, x1, x2, iU, x3, x4, x5, ox, x6, iV, x7, iW, iX, x8, dw, x9 int32
	var ya, yb, yc, yd, iY, ye, yf, yg, oy, oz, oA, yh, yi, yj, yk, yl int32
	var ym, yn, fd, yo, yp, iZ, fe, yq, yr, oB, oC, ff, fg, oD, bN, ys int32
	var fh, yt, yu, i0, dx, yv, oE, yw, yx, fi, yy, yz, fj, i1, yA, yB int32
	var oF, yC, fk, yD, yE, yF, i2, yG, fl, yH, yI, oG, oH, yJ, i3, i4 int32
	var i5, yK, yL, yM, yN, yO, yP, i6, yQ, yR, yS, oI, yT, i7, yU, oJ int32
	var i8, fm, L, yV, fn, yW, bO, yX, yY, yZ, y0, y1, bP, y2, y3, y4 int32
	var y5, y6, y7, bQ, i9, oK, oL, fo, fp, y8, y9, za, zb, zc, zd, ze int32
	var fq, zf, zg, oM, oN, fr, dy, zh, oO, zi, zj, fs, zk, dz, zl, zm int32
	var oP, zn, ft, zo, oQ, ja, jb, zp, zq, zr, zs, zt, oR, oS, zu, zv int32
	var zw, jc, jd, je, jf, jg, zx, zy, zz, zA, zB, zC, bR, zD, zE, zF int32
	var zG, zH, oT, oU, P, Q, oV, U, dA, oW, fu, jh, bS, bT, fv, bU int32
	var ji, dB, bV, bW, jj, jk, jl, bX, zI, oX, fw, fx, zJ, zK, oY, oZ int32
	var jm, o0, o1, dC, o2, jn, fy, jo, zL, jp, jq, o3, jr, zM, zN, bY int32
	var o4, o5, fz, zO, js, dD, zP, jt, o6, zQ, zR, ju, o7, zS, zT, jv int32
	var o8, zU, zV, o9, fA, zW, jw, pa, pb, pc, jx, jy, pd, jz, jA, jB int32
	var pe, zX, jC, zY, zZ, pf, jD, jE, jF, z0, fB, bZ, dE, dF, dG, dH int32
	var N, R, aV, O, z1, jG, z2, z3, z4, z5, z6, fC, z7, z8, z9, Aa int32
	var fD, b0, jH, pg, Ab, Ac, Ad, Ae, Af, Ag, Ah, ph, Ai, jI, Aj, jJ int32
	var Ak, pi, Al, Am, pj, An, Ao, Ap, Aq, Ar, As, At, Au, fE, Av, Aw int32
	var Ax, pk, Ay, jK, Az, AA, AB, AC, pl, S, AD, fF, AE, pm, pn, po int32
	var pp, fG, jL, fH, dI, fI, dJ, pq, jM, pr, ps, dK, AF, pt, AG, AH int32
	var pu, pv, AI, jN, jO, bp, b1, bq, AJ, pw, AK, AL, AM, AN, AO, jP int32
	var AP, AQ, AR, dL, dM, px, AS, AT, AU, AV, AW, AX, AY, jQ, AZ, A0 int32
	var fJ, py, A1, pz, A2, A3, A4, A5, pA, A6, pB, A7, A8, pC, A9, Ba int32
	var Bb, Bc, Bd, Be, jR, Bf, Bg, Bh, Bi, Bj, jS, jT, jU, aW, br, bd int32
	var Bk, aN, Bl, Bm, bs, fK, Bn, jV, dN, Bo, jW, pD, Bp, Bq, jX, pE int32
	var Br, Bs, jY, pF, Bt, Bu, pG, fL, Bv, jZ, dO, pH, dP, Bw, Bx, j0 int32
	var be, bf, bg, j1, j2, j3, j4, j5, fM, By, fN, Bz, BA, j6, fO, pI int32
	var pJ, pK, pL, pM, pN, pO, pP, pQ, pR, pS, j7, j8, j9, b2, b3, b4 int32
	var b5, b6, b7, b8, ao, BB, BC, BD, fP, BE, ka, BF, BG, BH, BI, BJ int32
	var kb, BK, BL, BM, dQ, dR, pT, BN, BO, BP, BQ, BR, BS, BT, kc, BU int32
	var BV, fQ, pU, BW, pV, BX, BY, BZ, B0, pW, B1, pX, B2, B3, pY, B4 int32
	var B5, B6, B7, B8, B9, kd, Ca, Cb, Cc, Cd, Ce, Cf, pZ, p0, dS, fR int32
	var b9, dT, Cg, Ch, Ci, dU, Cj, fS, Ck, p1, p2, p3, ke, fT, kf, kg int32
	var fU, kh, ki, ca, kj, bt, bu, bv, Cl, p4, Cm, Cn, V, Co, Cp, p5 int32
	var Cq, p6, p7, Cr, Cs, Ct, p8, cb, fV, kk, a1, cc, cd, Cu, Cv, Cw int32
	var dV, Cx, p9, qa, Cy, Cz, fW, fX, fY, CA, fZ, CB, CC, CD, CE, CF int32
	var f0, CG, CH, CI, CJ, ce, f1, cf, f2, CK, CL, CM, CN, CO, CP, CQ int32
	var kl, CR, qb, qc, a2, dW, CS, CT, km, qd, qe, f3, CU, qf, CV, CW int32
	var qg, f4, CX, f5, kn, CY, qh, qi, CZ, qj, C0, C1, qk, ql, qm, C2 int32
	var C3, C4, C5, C6, C7, f6, C8, C9, Da, Db, Dc, qn, f7, ko, kp, qo int32
	var Dd, qp, qq, kq, De, cg, f8, Df, f9, Dg, kr, qr, Dh, qs, qt, qu int32
	var qv, qw, ks, kt, Di, qx, qy, ku, kv, kw, kx, ga, Dj, ky, Dk, kz int32
	var gb, qz, qA, qB, qC, qD, qE, qF, qG, qH, qI, qJ, qK, gc, kA, ch int32
	var ci, cj, a3, a4, a5, a6, a7, Dl, Dm, gd, ge, Dn, gf, qL, Do, Dp int32
	var Dq, Dr, Ds, aO, Dt, Du, Dv, Dw, Dx, Dy, Dz, DA, DB, DC, DD, gg int32
	var kB, qM, qN, ck, bw, kC, gh, gi, kD, kE, DE, DF, DG, DH, DI, DJ int32
	var DK, dX, DL, DM, qO, DN, DO, gj, ap, DP, DQ, dY, qP, kF, a8, DR int32
	var qQ, DS, DT, DU, DV, DW, qR, DX, DY, gk, kG, DZ, D0, D1, D2, D3 int32
	var D4, D5, D6, qS, qT, D7, D8, qU, D9, qV, Ea, Eb, Ec, Ed, Ee, Ef int32
	var qW, Eg, Eh, Ei, qX, Ej, gl, Ek, El, Em, kH, En, Eo, qY, gm, Ep int32
	var Eq, qZ, Er, gn, Es, Et, Eu, cl, cm, Ev, kI, Ew, Ex, Ey, Ez, EA int32
	var EB, q0, gp, gq, gr, gs, EC, ED, EE, EF, EG, EH, aP, EI, EJ, EK int32
	var q1, EL, a9, EM, kJ, dZ, gt, EN, gu, EO, kK, EP, q2, kL, kM, q3 int32
	var EQ, d0, ER, ES, gv, ET, q4, q5, cn, kN, gw, EU, kO, EV, EW, EX int32
	var EY, EZ, kP, E0, E1, E2, X, q6, q7, E3, E4, E5, E6, E7, E8, E9 int32
	var kQ, Fa, Fb, Fc, Fd, Fe, Ff, Fg, q8, Fh, q9, Fi, ra, gx, gy, Fj int32
	var Fk, gz, Fl, rb, Fm, rc, Fn, rd, kR, kS, Fo, Fp, kT, Fq, re, Fr int32
	var rf, rg, rh, ri, Fs, Ft, Fu, Fv, Fw, Fx, kU, Fy, Fz, FA, FB, FC int32
	var FD, gA, FE, d1, FF, kV, FG, rj, rk, FH, d2, co, cp, gB, cq, cr int32
	var cs, FI, FJ, FK, FL, rl, FM, FN, rm, d3, d4, FO, rn, d5, FP, FQ int32
	var FR, kW, kX, kY, gC, kZ, k0, k1, k2, FS, k3, FT, FU, FV, FW, FX int32
	var ro, FY, FZ, d6, rp, F0, F1, F2, F3, F4, F5, F6, k4, F7, F8, rq int32
	var d7, rr, F9, Ga, rs, Gb, Gc, Gd, Ge, k5, Gf, rt, Gg, Gh, ru, rv int32
	var Gi, Gj, Gk, Gl, Gm, Gn, rw, Go, Gp, Gq, Gr, Gs, k6, rx, k7, k8 int32
	var k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln, Gt int32
	var Gu, ry, Gv, lo, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO int32
	var gP, gQ, gR, gS, gT, gU, gV, gW, Gw, Gx, gX, Gy, Gz, GA, T, d8 int32
	var gY, bx, lp, lq, lr, ls, lt, lu, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, GB, GC, GD, av, GE, gZ, rz, GF, GG, GH int32
	var rA, GI, GJ, GK, rB, GL, lv, GM, rC, rD, lw, lx, ly, rE, rF, lz int32
	var rG, rH, rI, rJ, GN, lA, g0, rK, lB, lC, lD, lE, lF, aw, lG, am int32
	var lH, bh, GO, lI, g1, g2, GP, GQ, by, g3, GR, g4, GS, rL, GT, g5 int32
	var GU, lJ, lK, d9, lL, lM, GV, g6, GW, GX, GY, GZ, G3, lN, G4, G5 int32
	var G6, ea, rM, rN, G7, G8, G9, Ha, Hb, Hc, Hd, lO, He, Hf, Hg, g7 int32
	var lP, Hh, g8, Hi, Hj, Hk, ct, cu, eb, rO, Hl, Hm, Hn, rP, ec, rQ int32
	var Ho, g9, Hp, rR, Hq, Hr, lQ, Hs, rS, lR, Ht, Hu, rT, Hv, rU, ed int32
	var Hw, Hx, rV, lS, Hy, Hz, rW, ha, HA, rX, rY, rZ, HB, HC, HD, HE int32
	var HF, HG, lT, HH, HI, HJ, r0, HK, r1, HL, HM, HN, cv, r2, HO, r3 int32
	var HP, r4, r5, bz, cw, r6, cx, cy, HQ, bA, HR, HS, HT, HU, lU, HV int32
	var lV, HW, lW, HX, ee, HY, HZ, H0, H1, H2, lX, H3, H4, H5, r7, r8 int32
	var r9, H6, H7, H8, H9, Ia, Ib, Ic, hb, Id, Ie, lY, hc, If, Ig, sa int32
	var sb, hd, he, sc, cz, Ih, hf, Ii, Ij, lZ, ef, Ik, sd, Il, Im, hg int32
	var In, Io, hh, l4, Ip, Iq, se, Ir, hi, Is, It, Iu, l5, Iv, hj, Iw int32
	var Ix, sf, sg, Iy, l6, l7, l8, Iz, IA, IB, IC, ID, IE, l9, IF, IG int32
	var IH, sh, II, si, aq, ar, cA, bi, aX, as, IJ, eg, IK, IL, IM, IN int32
	var IO, eh, IP, IQ, IR, IS, IT, ba, ma, mb, ei, sj, IU, IV, IW, IX int32
	var IY, IZ, I0, mc, I1, cB, I2, I3, sk, sl, sm, hk, hl, I4, md, sn int32
	var I5, so, I6, I7, I8, sp, I9, sq, sr, ss, hm, hn, Ja, st, Jb, Jc int32
	var su, sv, sw, Jd, Je, Jf, Jg, Jh, Ji, ej, Jj, Jk, Jl, sx, Jm, sy int32
	var Jn, Jo, cC, Jp, sz, Jq, ho, Jr, Js, Jt, Ju, Jv, me, Jw, Jx, Jy int32
	var aQ, ek, sA, Jz, JA, JB, JC, JD, JE, JF, hp, JG, cD, JH, JI, sB int32
	var sC, el, em, sD, JJ, mf, sE, JK, sF, JL, JM, JN, sG, JO, sH, JP int32
	var hq, JQ, sI, JR, JS, en, hr, hs, JT, JU, JV, mg, mh, mi, mj, JW int32
	var JX, JY, JZ, J0, J1, mk, J2, J3, J4, J5, J6, J7, J8, cE, J9, ht int32
	var Ka, Kb, Kc, Kd, Ke, hu, Kf, Kg, Kh, Ki, ax, sJ, cF, sK, Kj, Kk int32
	var Kl, Km, Kn, Ko, Kp, ml, Kq, cG, bB, Kr, Ks, sL, sM, mm, eo, ep int32
	var Kt, hv, mn, mo, Ku, sN, Kv, Kw, sO, Kx, sP, mp, Ky, sQ, sR, mq int32
	var hw, mr, ms, Kz, eq, hx, hy, hz, KA, sS, KB, KC, sT, sU, sV, sW int32
	var sX, KD, KE, KF, KG, KH, KI, hA, KJ, KK, KL, sY, KM, bb, KN, KO int32
	var mt, KP, KQ, KR, KS, er, bj, KT, hB, sZ, KU, KV, KW, KX, KY, aR int32
	var KZ, K0, K1, K2, K3, K4, K5, K6, K7, K8, hC, s0, cH, s1, hD, cI int32
	var mu, mv, mw, mx, K9, La, Lb, Lc, Ld, Le, Lf, bC, Lg, Lh, s2, Li int32
	var Lj, hE, cJ, Lk, Ll, es, s3, my, aY, Lm, s4, Ln, Lo, Lp, Lq, Lr int32
	var s5, Ls, Lt, hF, mz, Lu, Lv, Lw, Lx, Ly, Lz, LA, LB, s6, s7, LC int32
	var LD, s8, LE, s9, LF, LG, LH, LI, LJ, LK, ta, LL, LM, LN, tb, LO int32
	var mA, LP, mB, mC, LQ, hG, LR, LS, LT, LU, LV, hH, LW, LX, LY, LZ int32
	var ay, tc, cK, td, L0, L2, L6, L9, Ma, Mb, Mc, mD, Md, cL, bD, Me int32
	var Mf, te, tf, mE, et, eu, Mg, hI, mF, mG, Mh, tg, Mi, Mj, th, Mk int32
	var ti, mH, Ml, tj, tk, mI, hJ, mJ, mK, Mm, ev, hK, hL, hM, Mn, tl int32
	var Mo, Mp, tm, tn, to, tp, tq, Mq, Mr, Ms, Mt, Mu, Mv, hN, Mw, Mx int32
	var My, tr, ts, Mz, mL, MA, MB, mM, MC, MD, tt, hO, ME, MF, MG, hP int32
	var MH, MI, MJ, tu, bE, bF, MK, ML, hQ, MM, MN, MO, MP, MQ, hR, MR int32
	var MS, MT, MU, az, tv, cM, tw, MV, MW, MX, MY, MZ, M0, M1, mN, M2 int32
	var cN, bG, M3, M4, tx, ty, mO, ew, ex, M5, hS, mP, mQ, M6, tz, M7 int32
	var M8, tA, M9, tB, mR, Na, tC, tD, mS, hT, mT, mU, Nb, ey, hU, hV int32
	var hW, Nc, tE, Nd, Ne, tF, tG, tH, tI, tJ, Nf, Ng, Nh, Ni, Nj, Nk int32
	var hX, Nl, Nm, Nn, tK, No, mV, Np, Nq, tL, Nr, mW, Ns, Nt, Nu, tM int32
	var Nv, cO, cP, cQ, Nw, Nx, Ny, Nz, NA, NB, aS, NC, ND, NE, tN, NF int32
	var bH, NG, ez, NH, mX, NI, tO, tP, NJ, eA, eB, eC, hY, eD, eE, eF int32
	var NK, hZ, NL, NM, NN, tQ, NO, NP, tR, tS, h0, h1, NQ, tT, h2, NR int32
	var NS, cR, cS, cT, cU, cV, bI, bJ, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, NT, tU, mY, mZ, h3 int32
	var m0, h4, m1, m2, m3, m4, m5, m6, m7, m8, m9, eG, na, nb, nc, nd int32
	var ne, nf, ng, nh, ni, nj, NU, h5, NV, nk, NW, NX, NY, NZ, N0, nl int32
	var N1, N2, N3, an, tV, tW, N4, N5, N6, N7, N8, N9, Oa, nm, Ob, Oc int32
	var Od, Oe, Of, Og, Oh, tX, Oi, tY, Oj, tZ, h6, h7, Ok, Ol, h8, Om int32
	var t0, On, t1, Oo, t2, nn, no, Op, Oq, np, Or, t3, Os, t4, t5, t6 int32
	var t7, Ot, Ou, Ov, Ow, Ox, Oy, nq, Oz, OA, OB, OC, OD, OE, OF, OG int32
	var OH, OI, OJ, OK, nr, OL, OM, ON, OO, OP, OQ, OR, OS, t8, OT, OU int32
	var OV, OW, OX, OY, OZ, t9, O0, O1, O2, O3, O4, O5, O6, e, f, g int32
	var h, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, O7, O8, O9, Pa, Pb, Pc, J, Pd, Pe int32
	var Pf int32
	var Pg, df, ua, h9, dg int64
	_, _, _, _ = Et, Ex, Fe, Of
	K = 0
	ub = m.G1
	if ub == 2 {
		goto aN
	}
	at = l0
	bk = l1
	dh = l2
	W = l3
	ns = K
	nt = K
	ia = K
	eH = K
	aA = K
	ib = K
	aB = K
	eI = K
	aC = K
	aD = K
	aE = K
	aF = K
	aG = K
	aH = K
	eJ = K
	di = K
	aI = K
	aJ = K
	aK = K
	aL = K
	eK = K
aO:
	uF = m.G1
	if uF == 2 {
		goto aP
	}
	d = K
aQ:
	uM = m.G1
	if uM == 0 {
		goto aR
	}
	eL = ns
	c = nt
aS:
	uP = m.G1
	if uP == 0 {
		goto aT
	}
	id = eL
	ie = ia
	F = ib
aU:
	uT = m.G1
	ny = 0
	if base.B2i32(uT == ny)|base.B2i32(d == ny) != 0 {
		goto aV
	}
	G = eK
aW:
	vA = m.G1
	if vA == 0 {
		goto aX
	}
	iz = id
	iA = ie
	aM = eH
	iB = eI
	H = eJ
aY:
	vH = m.G1
	if vH == 0 {
		goto aZ
	}
	dk = bk
	dl = dh
	eT = iz
	dm = iA
	eU = iB
a0:
	vK = m.G1
	if vK == 0 {
		goto a1
	}
	dn = eT
	iC = eU
a2:
	vO = m.G1
	if base.B2i32(vO == 0)|base.B2i32(d == 1) != 0 {
		goto a3
	}
	oa = dl
a4:
	wB = m.G1
	if wB == 0 {
		goto a5
	}
	oe = dk
a6:
	e2 = oe
	iK = oa
	iL = dn
	iM = iC
B:
	wG = m.G1
	if wG == 0 {
		goto a7
	}
a8:
	bm = e2
	aT = iK
	of = iL
	aZ = dm
	a0 = iM
a9:
	wH = m.G1
	if wH == 0 {
		goto ba
	}
	bn = of
	aU = di
bb:
	wI = m.G1
	if wI == 0 {
		goto bc
	}
bd:
	wJ = m.G1
	if base.B2i32(wJ == 0)|base.B2i32(d == 2) != 0 {
		goto be
	}
	e3 = bm
bf:
	wM = m.G1
	if wM == 0 {
		goto bg
	}
bh:
	wN = m.G1
	if base.B2i32(wN == 0)|base.B2i32(d == 3) != 0 {
		goto bi
	}
	bc = bn
bj:
	xj = m.G1
	if xj == 0 {
		goto bk
	}
	e5 = e3
bl:
	xm = m.G1
	if base.B2i32(xm == 0)|base.B2i32(d == 4) != 0 {
		goto bm
	}
	iV = e5
bn:
	x7 = m.G1
	if x7 == 0 {
		i8 = iV
		fm = bc
		L = aU
		goto C
	}
	iW = iV
	iX = bc
bo:
	x8 = m.G1
	if base.B2i32(x8 == 0)|base.B2i32(d == 5) != 0 {
		goto bp
	}
	i7 = iW
bq:
	yU = m.G1
	if yU == 0 {
		goto br
	}
	oJ = aU
bs:
	i8 = i7
	fm = iX
	L = oJ
C:
	yV = m.G1
	if yV != 0 {
		goto bt
	}
	fn = c + 32
bu:
	yW = m.G1
	if base.B2i32(yW == 0)|base.B2i32(d == 6) != 0 {
		goto bv
	}
bw:
	zH = m.G1
	if zH == 0 {
		goto bx
	}
	oU = fn
	P = aJ
by:
	Q = at
	oV = oU
	U = aT
	dA = W
	oW = fm
	fu = aZ
	jh = aM
	bS = aA
	bT = aB
	fv = a0
	bU = aC
	ji = aD
	dB = aE
	bV = aF
	bW = aG
	jj = aH
	jk = aI
	jl = aK
	bX = aL
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zI = m.G1
	if zI == 0 {
		goto bA
	}
	fw = oV
	fx = oW
bB:
	zJ = m.G1
	if zJ == 0 {
		goto bC
	}
	fB = fw
	bZ = dA
	dE = fx
	dF = fu
	dG = jh
	dH = fv
	N = ji
	R = jj
	aV = jk
	O = jl
bD:
	z1 = m.G1
	if base.B2i32(z1 == 0)|base.B2i32(d == 7) != 0 {
		goto bE
	}
	jK = fB
bF:
	Az = m.G1
	if Az|R != 0 {
		goto bG
	}
	S = 0
bH:
	AD = m.G1
	if AD != 0 {
		goto bI
	}
	fF = base.B2i32(2147483646 < uint32(N))
bJ:
	AE = m.G1
	if AE == 0 {
		goto bK
	}
	pm = bZ
	pn = dG
	po = bX
bL:
	pp = fF
	fG = pm
	jL = dE
	fH = dF
	dI = pn
	fI = bS
	dJ = bT
	pq = dH
	jM = bU
	pr = bV
	ps = bW
	dK = po
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AF = m.G1
	if AF == 0 {
		goto bN
	}
	jN = pp
	jO = fG
	bp = pq
	b1 = pr
	bq = ps
bO:
	AJ = m.G1
	if base.B2i32(AJ == 0)|base.B2i32(d == 9) != 0 {
		goto bP
	}
bQ:
	Bj = m.G1
	if Bj == 0 {
		goto bR
	}
	pJ = jN
	pK = jO
	pL = jL
	pM = fH
	pN = dI
	pO = fI
	pP = dJ
	pQ = jM
	pR = dK
bS:
	pS = pJ
	j7 = pK
	j8 = pL
	j9 = pM
	b2 = pN
	b3 = pO
	b4 = pP
	b5 = bp
	b6 = pQ
	b7 = b1
	b8 = bq
	ao = pR
bT:
	BB = m.G1
	if BB == 0 {
		goto bU
	}
	fP = pS
bV:
	BE = m.G1
	if base.B2i32(BE == 0)|base.B2i32(d == 10) != 0 {
		goto bW
	}
bX:
	Ce = m.G1
	if Ce == 0 {
		goto bY
	}
	dS = fP
	fR = j7
	b9 = j8
	dT = j9
bZ:
	Cg = m.G1
	if base.B2i32(Cg == 0)|base.B2i32(d == 11) != 0 {
		goto b0
	}
	dU = fR
b1:
	Cj = m.G1
	if Cj == 0 {
		goto b2
	}
	fS = dS
b3:
	Ck = m.G1
	if Ck == 0 {
		goto b4
	}
	p1 = dU
	p2 = b5
	p3 = b7
b5:
	ke = fS
	fT = p1
	kf = b9
	kg = dT
	fU = b2
	kh = b3
	ki = b4
	ca = p2
	kj = b6
	bt = p3
	bu = b8
	bv = aV
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Cl = m.G1
	if base.B2i32(Cl == 0)|base.B2i32(d == 12) != 0 {
		goto b7
	}
	V = ke
b8:
	Co = m.G1
	if Co == 0 {
		goto b9
	}
	cb = fT
	fV = kf
	kk = kg
	a1 = kh
	cc = ki
	cd = kj
ca:
	Cu = m.G1
	if base.B2i32(Cu == 0)|base.B2i32(d == 13) != 0 {
		goto cb
	}
	dV = kk
cc:
	Cx = m.G1
	if Cx == 0 {
		goto cd
	}
	fW = cb
	fX = fV
	fY = fU
ce:
	CA = m.G1
	if base.B2i32(CA == 0)|base.B2i32(d == 14) != 0 {
		goto cf
	}
cg:
	Dc = m.G1
	if Dc == 0 {
		goto ch
	}
	qA = V
	qB = fW
	qC = fX
	qD = dV
	qE = fY
	qF = ca
	qG = bt
	qH = bu
	qI = bv
ci:
	qJ = qA
	qK = qB
	gc = qC
	kA = qD
	ch = qE
	ci = a1
	cj = cc
	a3 = qF
	a4 = cd
	a5 = qG
	a6 = qH
	a7 = qI
cj:
	Dl = m.G1
	if Dl == 0 {
		goto ck
	}
	gd = qJ
	ge = qK
cl:
	Dn = m.G1
	if base.B2i32(Dn == 0)|base.B2i32(d == 15) != 0 {
		goto cm
	}
	a9 = kA
cn:
	EM = m.G1
	if EM == 0 {
		goto co
	}
	cn = gd
	kN = ge
	gw = gc
cp:
	EU = m.G1
	if base.B2i32(EU == 0)|base.B2i32(d == 16) != 0 {
		goto cq
	}
cr:
	FC = m.G1
	if FC == 0 {
		goto cs
	}
	gA = kN
ct:
	FE = m.G1
	if FE == 0 {
		goto cu
	}
	d2 = cn
	co = U
	cp = gA
	gB = gw
	cq = ch
	cr = ci
	cs = cj
cv:
	FI = m.G1
	if FI == 0 {
		goto cw
	}
cx:
	FJ = m.G1
	if base.B2i32(FJ == 0)|base.B2i32(d == 17) != 0 {
		goto cy
	}
	rl = d2
cz:
	FM = m.G1
	if FM == 0 {
		goto cA
	}
	rm = gB
cB:
	d3 = rl
	d4 = rm
cC:
	FO = m.G1
	if FO == 0 {
		goto cD
	}
	d5 = Q
cE:
	FP = m.G1
	if base.B2i32(FP == 0)|base.B2i32(d == 18) != 0 {
		goto cF
	}
cG:
	FR = m.G1
	if FR == 0 {
		cR = d5
		cS = d3
		cT = co
		cU = cp
		cV = d4
		bI = c
		bJ = a9
		cW = d
		cX = cq
		cY = cr
		cZ = F
		c0 = cs
		c1 = a3
		c2 = a4
		c3 = N
		c4 = S
		c5 = a5
		c6 = a6
		c7 = R
		c8 = H
		c9 = L
		da = a7
		db = P
		dc = O
		dd = ao
		de = G
		goto d
	}
	kW = d5
	kX = d3
	kY = co
	gC = cp
	kZ = d4
	k0 = cq
	k1 = cr
	k2 = cs
cH:
	FS = m.G1
	if base.B2i32(FS == 0)|base.B2i32(d == 19) != 0 {
		goto cI
	}
cJ:
	Gs = m.G1
	if Gs == 0 {
		goto cK
	}
	k6 = kW
	rx = kX
	k7 = kY
	k8 = gC
	k9 = kZ
	la = a9
	lb = k0
	lc = k1
	ld = k2
	le = a3
	lf = a4
	lg = N
	lh = S
	li = a5
	lj = a6
	lk = R
	ll = a7
	lm = O
	ln = ao
cL:
	Gt = m.G1
	if Gt == 0 {
		goto cM
	}
	lo = k6
	gD = rx
	gE = k7
	gF = k8
	gG = k9
	gH = la
	gI = lb
	gJ = lc
	gK = ld
	gL = le
	gM = lf
	gN = lg
	gO = lh
	gP = li
	gQ = lj
	gR = lk
	gS = L
	gT = ll
	gU = P
	gV = lm
	gW = ln
D:
	Gw = m.G1
	if Gw == 0 {
		goto cN
	}
	gX = lo
cO:
	Gy = m.G1
	if base.B2i32(Gy == 0)|base.B2i32(d == 20) != 0 {
		goto cP
	}
cQ:
	GA = m.G1
	if GA == 0 {
		goto cR
	}
	T = gX
	d8 = gD
	gY = gE
	bx = gF
	lp = gG
	lq = gH
	lr = gI
	ls = gJ
	lt = F
	lu = gK
	Y = gL
	Z = gM
	aa = gN
	ab = gO
	ac = gP
	ad = gQ
	ae = gR
	af = H
	ag = gS
	ah = gT
	ai = gU
	aj = gV
	ak = gW
	al = G
cS:
	GB = m.G1
	if base.B2i32(GB == 0)|base.B2i32(d == 21) != 0 {
		goto cT
	}
	av = lr
cU:
	GE = m.G1
	if GE == 0 {
		goto cV
	}
	lF = bx
	aw = lp
	lG = lq
	am = ls
	lH = lt
	bh = lu
cW:
	GO = m.G1
	if GO == 0 {
		goto cX
	}
	lJ = d8
	lK = gY
	d9 = lF
	lL = lG
	lM = lH
cY:
	GV = m.G1
	if base.B2i32(GV == 0)|base.B2i32(d == 22) != 0 {
		goto cZ
	}
	r1 = lK
c0:
	HL = m.G1
	if HL == 0 {
		goto c1
	}
	r5 = lJ
c2:
	bz = r5
	cw = r1
	r6 = d9
	cx = lL
	cy = lM
c3:
	HQ = m.G1
	if HQ != 0 {
		goto c4
	}
	bA = bz - 2
c5:
	HR = m.G1
	if HR == 0 {
		goto c6
	}
c7:
	HS = m.G1
	if base.B2i32(HS == 0)|base.B2i32(d == 23) != 0 {
		goto c8
	}
	lU = bz
c9:
	HV = m.G1
	if HV == 0 {
		aq = lU
		ar = cw
		cA = bA
		bi = cx
		aX = cy
		as = bh
		goto g
	}
	lV = lU
da:
	HW = m.G1
	if HW != 0 {
		goto db
	}
	lW = 0
dc:
	HX = m.G1
	if base.B2i32(HX == 0)|base.B2i32(d == 24) != 0 {
		goto dd
	}
	si = lV
de:
	aq = si
	ar = cw
	cA = bA
	bi = cx
	aX = cy
	as = lW
g:
	IJ = m.G1
	if base.B2i32(IJ == 0)|base.B2i32(d == 25) != 0 {
		goto df
	}
	sy = cA
dg:
	Jn = m.G1
	if Jn == 0 {
		goto dh
	}
	cC = sy
di:
	Jp = m.G1
	if cC != 0 {
		goto dj
	}
	sz = 1
dk:
	if sz != 0 {
		goto dl
	}
dm:
	J6 = m.G1
	if base.B2i32(J6 == 0)|base.B2i32(d == 27) != 0 {
		goto dn
	}
	cE = bi
do:
	J9 = m.G1
	if base.B2i32(J9 == 0)|base.B2i32(d == 28) != 0 {
		goto dp
	}
	bb = cC
dq:
	KN = m.G1
	if KN == 0 {
		goto dr
	}
	er = av
	bj = aX
ds:
	KT = m.G1
	if base.B2i32(KT == 0)|base.B2i32(d == 29) != 0 {
		goto dt
	}
	bH = cE
du:
	NG = m.G1
	if NG == 0 {
		goto dv
	}
	eA = aq
	eB = ar
	eC = bb
	hY = aw
	eD = er
	eE = am
	eF = as
dw:
	NK = m.G1
	if NK == 0 {
		goto dx
	}
	hZ = T
dy:
	NL = m.G1
	if base.B2i32(NL == 0)|base.B2i32(d == 30) != 0 {
		goto dz
	}
	tQ = eA
dA:
	NO = m.G1
	if NO == 0 {
		goto dB
	}
	tR = hY
dC:
	tS = hZ
	h0 = tQ
	h1 = tR
dD:
	NQ = m.G1
	if NQ == 0 {
		goto dE
	}
	h2 = tS
dF:
	NR = m.G1
	if base.B2i32(NR == 0)|base.B2i32(d == 31) != 0 {
		goto dG
	}
dH:
	cR = h2
	cS = h0
	cT = eB
	cU = eC
	cV = h1
	bI = c
	bJ = bH
	cW = d
	cX = eD
	cY = eE
	cZ = bj
	c0 = eF
	c1 = Y
	c2 = Z
	c3 = aa
	c4 = ab
	c5 = ac
	c6 = ad
	c7 = ae
	c8 = af
	c9 = ag
	da = ah
	db = ai
	dc = aj
	dd = ak
	de = al
d:
	NT = m.G1
	if NT == 0 {
		goto dI
	}
	tU = cR
	mY = cS
	mZ = cT
	h3 = cU
	m0 = cV
	h4 = bI
	m1 = bJ
	m2 = cW
	m3 = cX
	m4 = cY
	m5 = cZ
	m6 = c0
	m7 = c1
	m8 = c2
	m9 = c3
	eG = c4
	na = c5
	nb = c6
	nc = c7
	nd = c8
	ne = c9
	nf = da
	ng = db
	nh = dc
	ni = dd
	nj = de
dJ:
	NU = m.G1
	if NU == 0 {
		goto dK
	}
	h5 = tU
dL:
	NV = m.G1
	if base.B2i32(NV == 0)|base.B2i32(m2 == 32) != 0 {
		goto dM
	}
dN:
	OD = m.G1
	if base.B2i32(OD == 0)|base.B2i32(m2 == 33) != 0 {
		goto dO
	}
dP:
	O6 = m.G1
	if O6 == 0 {
		goto dQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	uc = m.G2
	ud = m.G2
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	*(*int32)(unsafe.Add(a, uint32(uc))) = ue - 100
	uf = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(uf)))
	ug = *(*int32)(unsafe.Add(a, uint32(I)))
	uh = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ui = *(*int32)(unsafe.Add(a, uint32(I)+12))
	uj = *(*int32)(unsafe.Add(a, uint32(I)+16))
	uk = *(*int32)(unsafe.Add(a, uint32(I)+20))
	ul = *(*int32)(unsafe.Add(a, uint32(I)+24))
	um = *(*int32)(unsafe.Add(a, uint32(I)+28))
	un = *(*int32)(unsafe.Add(a, uint32(I)+32))
	uo = *(*int32)(unsafe.Add(a, uint32(I)+36))
	up = *(*int32)(unsafe.Add(a, uint32(I)+40))
	uq = *(*int32)(unsafe.Add(a, uint32(I)+44))
	ur = *(*int32)(unsafe.Add(a, uint32(I)+48))
	us = *(*int32)(unsafe.Add(a, uint32(I)+52))
	ut = *(*int32)(unsafe.Add(a, uint32(I)+56))
	uu = *(*int32)(unsafe.Add(a, uint32(I)+60))
	uv = *(*int32)(unsafe.Add(a, uint32(I)+64))
	uw = *(*int32)(unsafe.Add(a, uint32(I)+68))
	ux = *(*int32)(unsafe.Add(a, uint32(I)+72))
	uy = *(*int32)(unsafe.Add(a, uint32(I)+76))
	uz = *(*int32)(unsafe.Add(a, uint32(I)+80))
	uA = *(*int32)(unsafe.Add(a, uint32(I)+84))
	uB = *(*int32)(unsafe.Add(a, uint32(I)+88))
	uC = *(*int32)(unsafe.Add(a, uint32(I)+92))
	uD = *(*int32)(unsafe.Add(a, uint32(I)+96))
	uE = *(*int32)(unsafe.Add(a, uint32(I)+4))
	at = ug
	bk = uE
	dh = uh
	W = ui
	ns = uj
	nt = uk
	ia = ul
	eH = um
	aA = un
	ib = uo
	aB = up
	eI = uq
	aC = ur
	aD = ut
	aE = uu
	aF = uv
	aG = uw
	aH = us
	eJ = ux
	di = uy
	aI = uz
	aJ = uA
	aK = uB
	aL = uC
	eK = uD
	goto aO
a:
	O7 = m.G2
	O8 = *(*int32)(unsafe.Add(a, uint32(O7)))
	*(*int32)(unsafe.Add(a, uint32(O8))) = E
	O9 = m.G2
	Pa = m.G2
	Pb = *(*int32)(unsafe.Add(a, uint32(Pa)))
	*(*int32)(unsafe.Add(a, uint32(O9))) = Pb + 4
	Pc = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(Pc)))
	*(*int32)(unsafe.Add(a, uint32(J))) = e
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(J)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(J)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(J)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(J)+56)) = s
	*(*int32)(unsafe.Add(a, uint32(J)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(J)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(J)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(J)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(J)+76)) = y
	*(*int32)(unsafe.Add(a, uint32(J)+80)) = z
	*(*int32)(unsafe.Add(a, uint32(J)+84)) = A
	*(*int32)(unsafe.Add(a, uint32(J)+88)) = B
	*(*int32)(unsafe.Add(a, uint32(J)+92)) = C
	*(*int32)(unsafe.Add(a, uint32(J)+96)) = D
	Pd = m.G2
	Pe = m.G2
	Pf = *(*int32)(unsafe.Add(a, uint32(Pe)))
	*(*int32)(unsafe.Add(a, uint32(Pd))) = Pf + 100
	m.StepsLeft = b
	return 0
aP:
	uG = m.G2
	uH = m.G2
	uI = *(*int32)(unsafe.Add(a, uint32(uH)))
	*(*int32)(unsafe.Add(a, uint32(uG))) = uI - 4
	uJ = m.G2
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	uL = *(*int32)(unsafe.Add(a, uint32(uK)))
	d = uL
	goto aQ
aR:
	uN = m.G0
	nu = uN - 240
	m.G0 = nu
	uO = *(*int32)(unsafe.Add(a, _consts[73]))
	eL = base.B2i32(uO != 1)
	c = nu
	goto aS
aT:
	if eL != 0 {
		T = at
		d8 = bk
		gY = dh
		bx = W
		lp = eL
		lq = ia
		lr = eH
		ls = aA
		lt = ib
		lu = aB
		Y = eI
		Z = aC
		aa = aD
		ab = aE
		ac = aF
		ad = aG
		ae = aH
		af = eJ
		ag = di
		ah = aI
		ai = aJ
		aj = aK
		ak = aL
		al = eK
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = bk
	dj = W
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	if ic != 3 {
		goto dS
	}
	uR = *(*int32)(unsafe.Add(a, uint32(dj+4)))
	uS = *(*int32)(unsafe.Add(a, uint32(uR+20)))
	dj = uS
	goto dR
E:
	id = nw
	ie = ic
	F = nx
	goto aU
dT:
	nw = dj
	nx = 0
	goto E
dS:
	switch ic - 1 {
	case 0, 1:
		goto dT
	default:
	}
	nv = dj + 12
	uQ = *(*int32)(unsafe.Add(a, uint32(nv)))
	nw = nv
	nx = uQ
	goto E
aV:
	nz = 0
	uU = m.G1
	if uU == 2 {
		goto dU
	}
	eM = 16939629
	bl = 10
	nA = nz
dV:
	u2 = m.G1
	if u2 == 2 {
		goto dW
	}
	eN = nz
dX:
	u9 = m.G1
	if u9 == 0 {
		goto dY
	}
	au = nA
dZ:
	vb = m.G1
	if vb == 0 {
		goto d0
	}
	ii = eM
d1:
	vc = m.G1
	nC = 0
	if base.B2i32(vc == nC)|base.B2i32(eN == nC) != 0 {
		goto d2
	}
d3:
	ve = m.G1
	if ve == 0 {
		goto d4
	}
	eO = ii
F:
	vf = m.G1
	if vf == 0 {
		goto d5
	}
	eP = eO
d6:
	vi = m.G1
	if base.B2i32(vi == 0)|base.B2i32(eN == 1) != 0 {
		goto d7
	}
	ij = eP
d8:
	vl = m.G1
	if vl == 0 {
		goto d9
	}
	eQ = ij
	ik = bl
ea:
	vm = m.G1
	if base.B2i32(vm == 0)|base.B2i32(eN == 2) != 0 {
		goto eb
	}
	nE = eQ
ec:
	vp = m.G1
	if vp == 0 {
		goto ed
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	vz = m.G1
	if vz == 1 {
		e = at
		f = bk
		g = dh
		h = W
		i = id
		j = c
		k = ie
		l = eH
		n = aA
		o = F
		p = aB
		q = eI
		r = aC
		s = aD
		t = aE
		u = aF
		v = aG
		w = aH
		x = eJ
		y = di
		z = aI
		A = aJ
		B = aK
		C = aL
		D = eK
		E = 0
		goto a
	}
	G = nF
	goto aW
dU:
	uV = m.G2
	uW = m.G2
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	*(*int32)(unsafe.Add(a, uint32(uV))) = uX - 12
	uY = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(uY)))
	uZ = *(*int32)(unsafe.Add(a, uint32(ig)))
	u0 = *(*int32)(unsafe.Add(a, uint32(ig)+8))
	u1 = *(*int32)(unsafe.Add(a, uint32(ig)+4))
	eM = uZ
	bl = u1
	nA = u0
	goto dV
k:
	vq = m.G2
	vr = *(*int32)(unsafe.Add(a, uint32(vq)))
	*(*int32)(unsafe.Add(a, uint32(vr))) = in
	vs = m.G2
	vt = m.G2
	vu = *(*int32)(unsafe.Add(a, uint32(vt)))
	*(*int32)(unsafe.Add(a, uint32(vs))) = vu + 4
	vv = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(vv)))
	*(*int32)(unsafe.Add(a, uint32(io))) = il
	*(*int32)(unsafe.Add(a, uint32(io)+4)) = im
	*(*int32)(unsafe.Add(a, uint32(io)+8)) = au
	vw = m.G2
	vx = m.G2
	vy = *(*int32)(unsafe.Add(a, uint32(vx)))
	*(*int32)(unsafe.Add(a, uint32(vw))) = vy + 12
	nF = 0
	goto G
dW:
	u3 = m.G2
	u4 = m.G2
	u5 = *(*int32)(unsafe.Add(a, uint32(u4)))
	*(*int32)(unsafe.Add(a, uint32(u3))) = u5 - 4
	u6 = m.G2
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)))
	u8 = *(*int32)(unsafe.Add(a, uint32(u7)))
	eN = u8
	goto dX
dY:
	va = m.G0
	ih = va - 32
	m.G0 = ih
	*(*int32)(unsafe.Add(a, uint32(ih)+12)) = 1610612736
	au = ih
	goto dZ
d0:
	if eM != 0 {
		eO = eM
		goto F
	}
	nB = 17012021
	if bl == 0 {
		eO = nB
		goto F
	}
	ii = nB
	goto d1
d2:
	m.StepsLeft = b - 1
	Fn3986(m, 16908116, 755, 16820121, 16950392)
	a = m.M
	b = m.StepsLeft
	vd = m.G1
	if vd == 1 {
		il = ii
		im = bl
		in = 0
		goto k
	}
	goto d3
d4:
	base.Wasm_trap_unreachable()
	for {
	}
d5:
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(au)+24)) = bl
	*(*int32)(unsafe.Add(a, uint32(au)+20)) = eO
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = bl
	vg = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = vg
	vh = 0
	*(*uint16)(unsafe.Add(a, uint32(au)+30)) = uint16(vh)
	eP = au + 4
	goto d6
d7:
	m.StepsLeft = b - 1
	vj = Fn7498(m, eP)
	a = m.M
	b = m.StepsLeft
	nD = 1
	vk = m.G1
	if vk == nD {
		il = eP
		im = bl
		in = nD
		goto k
	}
	ij = vj
	goto d8
d9:
	*(*int32)(unsafe.Add(a, uint32(au)+24)) = ij
	eQ = au + 4
	ik = au + 30
	goto ea
eb:
	m.StepsLeft = b - 1
	vn = Fn7482(m, 18732848, eQ, ik)
	a = m.M
	b = m.StepsLeft
	vo = m.G1
	if vo == 1 {
		il = eQ
		im = ik
		in = 2
		goto k
	}
	nE = vn
	goto ec
ed:
	m.G0 = au + 32
	nF = nE
	goto G
aX:
	vB = *(*int32)(unsafe.Add(a, _consts[17]))
	vC = *(*int32)(unsafe.Add(a, uint32(vB+572)))
	vD = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if vD == 3 {
		goto ee
	}
	nH = W
ef:
	nI = 1
	iq = *(*int32)(unsafe.Add(a, uint32(nH+8)))
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = ir & 16
	if is != 0 {
		iv = ir
		iw = iq
		ix = is
		iy = nI
		goto H
	}
	nJ = ir
	it = iq
	nK = is
	nL = nI
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nM = 0
	nN = base.B2i32(nJ&2 == nM)
	if nN == nM {
		goto eh
	}
	nO = nL + 1
	vG = *(*int32)(unsafe.Add(a, uint32(it-4)))
	iu = vG & -4
	eR = *(*int32)(unsafe.Add(a, uint32(iu)))
	nP = base.B2i32(eR&16 == 0)
	if eR&16 == 0 {
		nJ = eR
		it = iu
		nK = nP
		nL = nO
		goto eg
	}
	iv = eR
	iw = iu
	ix = nP
	iy = nO
H:
	iz = iv
	iA = iw
	aM = int32(uint32(vC) >> 4)
	iB = ix
	H = iy
	goto aY
ee:
	nG = W
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vE = *(*int32)(unsafe.Add(a, uint32(nG+4)))
	ip = *(*int32)(unsafe.Add(a, uint32(vE+20)))
	vF = int32(*(*uint8)(unsafe.Add(a, uint32(ip))))
	if vF == 3 {
		nG = ip
		goto ei
	}
	nH = ip
	goto ef
eh:
	iv = nN
	iw = it
	ix = nK
	iy = 0
	goto H
aZ:
	if bk != 0 {
		bm = bk
		aT = dh
		of = iz
		aZ = iA
		a0 = iB
		goto a9
	}
	eS = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = eS
	vI = *(*int32)(unsafe.Add(a, uint32(eS)))
	vJ = *(*int32)(unsafe.Add(a, uint32(eS+4)))
	nQ = 2
	nR = vI + vJ<<(uint(nQ)%32)
	nS = *(*int32)(unsafe.Add(a, uint32(eS+8)))
	dk = nQ
	dl = 0
	eT = nS
	dm = nR
	eU = base.B2i32(uint32(nR) <= uint32(nS))
	goto a0
a1:
	if eU != 0 {
		e2 = dk
		iK = dl
		iL = eT
		iM = eU
		goto B
	}
	eV = eT
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vL = *(*int32)(unsafe.Add(a, uint32(eV+16)))
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(vL))))
	vM = base.B2i32(nT&128 == 0)
	if nT&128 == 0 {
		goto ek
	}
	eW = eV + 28
	vN = base.B2i32(uint32(eW) < uint32(dm))
	if uint32(eW) < uint32(dm) {
		eV = eW
		goto ej
	}
	e2 = dk
	iK = dl
	iL = eW
	iM = vN
	goto B
ek:
	dn = eV
	iC = vM
	goto a2
a3:
	eX = 0
	vP = m.G1
	if vP == 2 {
		goto el
	}
	do = dn
	nU = eX
	nV = eX
em:
	vX = m.G1
	if vX == 2 {
		goto en
	}
	iE = eX
eo:
	v4 = m.G1
	if v4 == 0 {
		goto ep
	}
	eY = nU
	iF = nV
eq:
	v7 = m.G1
	if v7 == 0 {
		goto er
	}
	bK = do
	bL = eY
	dp = iF
	nW = eX
es:
	wb = m.G1
	if wb == 0 {
		goto et
	}
	dq = bL
	nY = nW
eu:
	we = m.G1
	if we == 0 {
		goto ev
	}
	e0 = bK
ew:
	wf = m.G1
	nZ = 0
	if base.B2i32(wf == nZ)|base.B2i32(iE == nZ) != 0 {
		goto ex
	}
	iG = dq
ey:
	wi = m.G1
	if wi == 0 {
		dr = iG
		goto I
	}
	n0 = e0
	iH = iG
ez:
	wj = m.G1
	if base.B2i32(wj == 0)|base.B2i32(iE == 1) != 0 {
		goto eA
	}
	n2 = iH
eB:
	dr = n2
I:
	wm = m.G1
	if wm == 0 {
		goto eC
	}
	n3 = dr
eD:
	iI = n3
eE:
	wo = m.G1
	if wo == 0 {
		goto eF
	}
	n4 = iI
eG:
	e1 = n4
l:
	wq = m.G1
	if wq == 0 {
		goto eH
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	n9 = 1
	wA = m.G1
	if wA == n9 {
		e = at
		f = dk
		g = dl
		h = W
		i = dn
		j = c
		k = dm
		l = aM
		n = aA
		o = F
		p = aB
		q = iC
		r = aC
		s = aD
		t = aE
		u = aF
		v = aG
		w = aH
		x = H
		y = di
		z = aI
		A = aJ
		B = aK
		C = aL
		D = G
		E = n9
		goto a
	}
	oa = n8
	goto a4
el:
	vQ = m.G2
	vR = m.G2
	vS = *(*int32)(unsafe.Add(a, uint32(vR)))
	*(*int32)(unsafe.Add(a, uint32(vQ))) = vS - 12
	vT = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(vT)))
	vU = *(*int32)(unsafe.Add(a, uint32(iD)))
	vV = *(*int32)(unsafe.Add(a, uint32(iD)+4))
	vW = *(*int32)(unsafe.Add(a, uint32(iD)+8))
	do = vU
	nU = vV
	nV = vW
	goto em
K:
	wr = m.G2
	ws = *(*int32)(unsafe.Add(a, uint32(wr)))
	*(*int32)(unsafe.Add(a, uint32(ws))) = n7
	wt = m.G2
	wu = m.G2
	wv = *(*int32)(unsafe.Add(a, uint32(wu)))
	*(*int32)(unsafe.Add(a, uint32(wt))) = wv + 4
	ww = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(ww)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = n5
	*(*int32)(unsafe.Add(a, uint32(iJ)+4)) = n6
	*(*int32)(unsafe.Add(a, uint32(iJ)+8)) = dp
	wx = m.G2
	wy = m.G2
	wz = *(*int32)(unsafe.Add(a, uint32(wy)))
	*(*int32)(unsafe.Add(a, uint32(wx))) = wz + 12
	n8 = 0
	goto J
en:
	vY = m.G2
	vZ = m.G2
	v0 = *(*int32)(unsafe.Add(a, uint32(vZ)))
	*(*int32)(unsafe.Add(a, uint32(vY))) = v0 - 4
	v1 = m.G2
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)))
	v3 = *(*int32)(unsafe.Add(a, uint32(v2)))
	iE = v3
	goto eo
ep:
	v5 = *(*int32)(unsafe.Add(a, uint32(do+16)))
	v6 = int32(*(*uint8)(unsafe.Add(a, uint32(v5))))
	eY = 0
	iF = v6 & 128
	goto eq
er:
	if iF != 0 {
		e1 = eY
		goto l
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(do+8)))
	v8 = base.B2i32(eZ == 0)
	if eZ == 0 {
		e1 = eY
		goto l
	}
	v9 = *(*int32)(unsafe.Add(a, uint32(eZ+4)))
	wa = *(*int32)(unsafe.Add(a, uint32(do)))
	bK = wa
	bL = v9
	dp = eZ
	nW = v8
	goto es
et:
	if bK != 0 {
		nX = *(*int32)(unsafe.Add(a, uint32(bL)))
		dq = nX
		nY = base.B2i32(nX == bK)
		goto eu
	}
	wc = int32(*(*uint8)(unsafe.Add(a, uint32(bL+84))))
	if wc&31 == 0 {
		iI = bL
		goto eE
	}
	wd = *(*int32)(unsafe.Add(a, uint32(bL+36)))
	dr = wd
	goto I
ev:
	if nY != 0 {
		n0 = bK
		iH = dq
		goto ez
	}
	e0 = (bK - dq) >> 2
	goto ew
ex:
	m.StepsLeft = b - 1
	wg = Fn5644(m, dp, e0)
	a = m.M
	b = m.StepsLeft
	wh = m.G1
	if wh == 1 {
		n5 = e0
		n6 = dq
		n7 = 0
		goto K
	}
	iG = wg
	goto ey
eA:
	m.StepsLeft = b - 1
	wk = Fn5643(m, dp, 0)
	a = m.M
	b = m.StepsLeft
	n1 = 1
	wl = m.G1
	if wl == n1 {
		n5 = n0
		n6 = iH
		n7 = n1
		goto K
	}
	n2 = wk
	goto eB
eC:
	if dr != 0 {
		e1 = dr
		goto l
	}
	wn = *(*int32)(unsafe.Add(a, uint32(dp+4)))
	n3 = wn
	goto eD
eF:
	wp = *(*int32)(unsafe.Add(a, uint32(iI+36)))
	n4 = wp
	goto eG
eH:
	n8 = e1
	goto J
a5:
	wC = *(*int32)(unsafe.Add(a, uint32(dn+8)))
	wD = *(*int32)(unsafe.Add(a, uint32(wC+4)))
	bM = *(*int32)(unsafe.Add(a, uint32(wD+28)))
	ob = *(*int32)(unsafe.Add(a, uint32(bM)))
	if bM == 0 {
		goto L
	}
	if bM&3 != 0 {
		goto L
	}
	if ob&31 == 5 {
		od = bM
		goto eI
	}
L:
	if ob&8192 != 0 {
		goto eJ
	}
	wE = *(*int32)(unsafe.Add(a, uint32(bM+20)))
	oc = wE
eK:
	wF = *(*int32)(unsafe.Add(a, uint32(oc)))
	od = wF
eI:
	oe = od
	goto a6
eJ:
	oc = bM + 12
	goto eK
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = e2
	goto a8
ba:
	bn = bm - 2
	aU = aM & 1
	goto bb
bc:
	switch bn {
	case 0:
		i8 = bm
		fm = bn
		L = aU
		goto C
	default:
	case 8:
		iW = bm
		iX = bn
		goto bo
	}
	goto bd
be:
	m.StepsLeft = b - 1
	wK = Fn7495(m, bm)
	a = m.M
	b = m.StepsLeft
	wL = m.G1
	if wL == 1 {
		e = at
		f = bm
		g = aT
		h = W
		i = bn
		j = c
		k = aZ
		l = aM
		n = aA
		o = F
		p = aB
		q = a0
		r = aC
		s = aD
		t = aE
		u = aF
		v = aG
		w = aH
		x = H
		y = aU
		z = aI
		A = aJ
		B = aK
		C = aL
		D = G
		E = 2
		goto a
	}
	e3 = wK
	goto bf
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = e3
	goto bh
bi:
	og = 0
	wO = m.G1
	if wO == 2 {
		goto eL
	}
	e4 = at
	oi = og
eM:
	wV = m.G1
	if wV != 0 {
		goto eN
	}
	iN = 0
eO:
	wW = m.G1
	wX = m.G1
	if wX == 2 {
		goto eP
	}
	oj = og
eQ:
	if base.B2i32(wW == 0)|base.B2i32(oj == 0) != 0 {
		goto eR
	}
	iO = e4
eS:
	w6 = m.G1
	if w6 == 0 {
		goto eT
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	xi = m.G1
	if xi == 1 {
		e = at
		f = e3
		g = aT
		h = W
		i = bn
		j = c
		k = aZ
		l = aM
		n = aA
		o = F
		p = aB
		q = a0
		r = aC
		s = aD
		t = aE
		u = aF
		v = aG
		w = aH
		x = H
		y = aU
		z = aI
		A = aJ
		B = aK
		C = aL
		D = G
		E = 3
		goto a
	}
	bc = om
	goto bj
eU:
	w9 = m.G2
	xa = *(*int32)(unsafe.Add(a, uint32(w9)))
	*(*int32)(unsafe.Add(a, uint32(xa))) = 0
	xb = m.G2
	xc = m.G2
	xd = *(*int32)(unsafe.Add(a, uint32(xc)))
	*(*int32)(unsafe.Add(a, uint32(xb))) = xd + 4
	xe = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(xe)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = e4
	*(*int32)(unsafe.Add(a, uint32(ol)+4)) = iN
	xf = m.G2
	xg = m.G2
	xh = *(*int32)(unsafe.Add(a, uint32(xg)))
	*(*int32)(unsafe.Add(a, uint32(xf))) = xh + 8
	om = 0
	goto M
eL:
	wP = m.G2
	wQ = m.G2
	wR = *(*int32)(unsafe.Add(a, uint32(wQ)))
	*(*int32)(unsafe.Add(a, uint32(wP))) = wR - 8
	wS = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(wS)))
	wT = *(*int32)(unsafe.Add(a, uint32(oh)))
	wU = *(*int32)(unsafe.Add(a, uint32(oh)+4))
	e4 = wT
	oi = wU
	goto eM
eN:
	iN = oi
	goto eO
eP:
	wY = m.G2
	wZ = m.G2
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)))
	*(*int32)(unsafe.Add(a, uint32(wY))) = w0 - 4
	w1 = m.G2
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)))
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)))
	oj = w3
	goto eQ
eR:
	m.StepsLeft = b - 1
	w4 = Fn3537(m, e4)
	a = m.M
	b = m.StepsLeft
	w5 = m.G1
	if w5 == 1 {
		goto eU
	}
	iO = w4
	goto eS
eT:
	if iO < 0 {
		iP = iN
		goto N
	}
	ok = iO & 16777215
	w7 = *(*int32)(unsafe.Add(a, _consts[26]))
	if w7 <= ok {
		iP = 0
		goto N
	}
	w8 = *(*int32)(unsafe.Add(a, uint32(ok<<4)+uint32(_consts[39])))
	iP = w8
N:
	om = iP
	goto M
bk:
	on = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	xk = base.B2i32(on != 1)
	if on != 1 {
		lo = at
		gD = xk
		gE = aT
		gF = W
		gG = bc
		gH = aZ
		gI = aM
		gJ = aA
		gK = aB
		gL = a0
		gM = aC
		gN = aD
		gO = aE
		gP = aF
		gQ = aG
		gR = aH
		gS = aU
		gT = aI
		gU = aJ
		gV = aK
		gW = aL
		goto D
	}
	xl = int32(*(*uint8)(unsafe.Add(a, uint32(bc+71))))
	oo = xl & 1
	if oo != 0 {
		lo = at
		gD = oo
		gE = aT
		gF = W
		gG = bc
		gH = aZ
		gI = aM
		gJ = aA
		gK = aB
		gL = a0
		gM = aC
		gN = aD
		gO = aE
		gP = aF
		gQ = aG
		gR = aH
		gS = aU
		gT = aI
		gU = aJ
		gV = aK
		gW = aL
		goto D
	}
	e5 = c + 192
	goto bl
bm:
	e6 = 0
	xn = m.G1
	if xn == 2 {
		goto eV
	}
	ds = e5
	op = e6
	oq = e6
eW:
	xv = m.G1
	if xv == 2 {
		goto eX
	}
	dt = e6
eY:
	xC = m.G1
	if xC == 0 {
		goto eZ
	}
	bo = op
	ot = e6
	du = oq
e0:
	xE = m.G1
	if xE == 0 {
		goto e1
	}
e2:
	xG = m.G1
	ou = 0
	if base.B2i32(xG == ou)|base.B2i32(dt == ou) != 0 {
		goto e3
	}
	iR = bo
e4:
	xJ = m.G1
	if xJ == 0 {
		goto e5
	}
e6:
	e7 = iR
e7:
	xK = m.G1
	if xK != 0 {
		goto e8
	}
	dv = du + 12
e9:
	xL = m.G1
	if base.B2i32(xL == 0)|base.B2i32(dt == 1) != 0 {
		goto fa
	}
	e8 = e7
fb:
	xO = m.G1
	if xO == 0 {
		goto fc
	}
	e9 = e8
fd:
	xQ = m.G1
	if base.B2i32(xQ == 0)|base.B2i32(dt == 2) != 0 {
		goto fe
	}
ff:
	xS = m.G1
	if xS == 0 {
		goto fg
	}
	iS = e9
fh:
	xT = m.G1
	if xT == 0 {
		goto fi
	}
	iT = iS
fj:
	xU = m.G1
	if base.B2i32(xU == 0)|base.B2i32(dt == 3) != 0 {
		goto fk
	}
fl:
	xW = m.G1
	if xW == 0 {
		goto fm
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	x6 = m.G1
	if x6 == 1 {
		e = at
		f = e5
		g = aT
		h = W
		i = bc
		j = c
		k = aZ
		l = aM
		n = aA
		o = F
		p = aB
		q = a0
		r = aC
		s = aD
		t = aE
		u = aF
		v = aG
		w = aH
		x = H
		y = aU
		z = aI
		A = aJ
		B = aK
		C = aL
		D = G
		E = 4
		goto a
	}
	iV = ox
	goto bn
eV:
	xo = m.G2
	xp = m.G2
	xq = *(*int32)(unsafe.Add(a, uint32(xp)))
	*(*int32)(unsafe.Add(a, uint32(xo))) = xq - 12
	xr = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(xr)))
	xs = *(*int32)(unsafe.Add(a, uint32(iQ)))
	xt = *(*int32)(unsafe.Add(a, uint32(iQ)+4))
	xu = *(*int32)(unsafe.Add(a, uint32(iQ)+8))
	ds = xs
	op = xt
	oq = xu
	goto eW
h:
	xX = m.G2
	xY = *(*int32)(unsafe.Add(a, uint32(xX)))
	*(*int32)(unsafe.Add(a, uint32(xY))) = fc
	xZ = m.G2
	x0 = m.G2
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)))
	*(*int32)(unsafe.Add(a, uint32(xZ))) = x1 + 4
	x2 = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(x2)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = fa
	*(*int32)(unsafe.Add(a, uint32(iU)+4)) = fb
	*(*int32)(unsafe.Add(a, uint32(iU)+8)) = du
	x3 = m.G2
	x4 = m.G2
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)))
	*(*int32)(unsafe.Add(a, uint32(x3))) = x5 + 12
	ox = 0
	goto O
eX:
	xw = m.G2
	xx = m.G2
	xy = *(*int32)(unsafe.Add(a, uint32(xx)))
	*(*int32)(unsafe.Add(a, uint32(xw))) = xy - 4
	xz = m.G2
	xA = *(*int32)(unsafe.Add(a, uint32(xz)))
	xB = *(*int32)(unsafe.Add(a, uint32(xA)))
	dt = xB
	goto eY
eZ:
	xD = m.G0
	or = xD - 16
	m.G0 = or
	os = *(*int32)(unsafe.Add(a, uint32(ds)))
	bo = os
	ot = base.B2i32(os == 0)
	du = or
	goto e0
e1:
	if ot != 0 {
		goto P
	}
	if bo&3 != 0 {
		goto P
	}
	xF = *(*int32)(unsafe.Add(a, uint32(bo)))
	if xF&31 == 5 {
		e7 = bo
		goto e7
	}
P:
	goto e2
e3:
	m.StepsLeft = b - 1
	xH = Fn6063(m, bo, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	xI = m.G1
	if xI == 1 {
		fa = ds
		fb = bo
		fc = 0
		goto h
	}
	iR = xH
	goto e4
e5:
	*(*int32)(unsafe.Add(a, uint32(ds))) = iR
	goto e6
e8:
	dv = ds
	goto e9
fa:
	m.StepsLeft = b - 1
	xM = Fn7583(m, e7, dv)
	a = m.M
	b = m.StepsLeft
	ov = 1
	xN = m.G1
	if xN == ov {
		fa = dv
		fb = e7
		fc = ov
		goto h
	}
	e8 = xM
	goto fb
fc:
	if e8 != 0 {
		iS = e8
		goto fh
	}
	ow = *(*int32)(unsafe.Add(a, _consts[25]))
	xP = *(*int32)(unsafe.Add(a, uint32(du)+12))
	if xP != 0 {
		iT = ow
		goto fj
	}
	e9 = ow
	goto fd
fe:
	m.StepsLeft = b - 1
	Fn3962(m, e9, 16867534, 0)
	a = m.M
	b = m.StepsLeft
	xR = m.G1
	if xR == 1 {
		fa = dv
		fb = e9
		fc = 2
		goto h
	}
	goto ff
fg:
	base.Wasm_trap_unreachable()
	for {
	}
fi:
	m.G0 = du + 16
	ox = iS
	goto O
fk:
	m.StepsLeft = b - 1
	Fn3962(m, iT, 16831703, 0)
	a = m.M
	b = m.StepsLeft
	xV = m.G1
	if xV == 1 {
		fa = dv
		fb = iT
		fc = 3
		goto h
	}
	goto fl
fm:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	dw = 0
	x9 = m.G1
	if x9 == 2 {
		goto fn
	}
	oy = dw
	oz = dw
	oA = dw
fo:
	yh = m.G1
	if yh == 2 {
		goto fp
	}
	fd = dw
fq:
	yo = m.G1
	if yo == 0 {
		goto fr
	}
	ff = oy
	fg = oz
	oD = dw
	bN = oA
fs:
	ys = m.G1
	if ys == 0 {
		goto ft
	}
	dx = ff
fu:
	yv = m.G1
	oE = 0
	if base.B2i32(yv == oE)|base.B2i32(fd == oE) != 0 {
		goto fv
	}
	fi = fg
fw:
	yy = m.G1
	if yy == 0 {
		goto fx
	}
	i1 = dx
fy:
	yA = m.G1
	if base.B2i32(yA == 0)|base.B2i32(fd == 1) != 0 {
		goto fz
	}
	fk = i1
fA:
	yD = m.G1
	if base.B2i32(yD == 0)|base.B2i32(fd == 2) != 0 {
		goto fB
	}
	i2 = fk
fC:
	yG = m.G1
	if yG == 0 {
		oH = i2
		goto fD
	}
	fl = i2
m:
	yH = m.G1
	if yH == 0 {
		goto fE
	}
	oG = fl
fF:
	oH = oG
fD:
	yJ = m.G1
	if yJ == 0 {
		goto fG
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	yT = m.G1
	if yT == 1 {
		e = at
		f = iW
		g = aT
		h = W
		i = iX
		j = c
		k = aZ
		l = aM
		n = aA
		o = F
		p = aB
		q = a0
		r = aC
		s = aD
		t = aE
		u = aF
		v = aG
		w = aH
		x = H
		y = aU
		z = aI
		A = aJ
		B = aK
		C = aL
		D = G
		E = 5
		goto a
	}
	i7 = oI
	goto bq
fn:
	ya = m.G2
	yb = m.G2
	yc = *(*int32)(unsafe.Add(a, uint32(yb)))
	*(*int32)(unsafe.Add(a, uint32(ya))) = yc - 12
	yd = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(yd)))
	ye = *(*int32)(unsafe.Add(a, uint32(iY)))
	yf = *(*int32)(unsafe.Add(a, uint32(iY)+4))
	yg = *(*int32)(unsafe.Add(a, uint32(iY)+8))
	oy = ye
	oz = yg
	oA = yf
	goto fo
n:
	yK = m.G2
	yL = *(*int32)(unsafe.Add(a, uint32(yK)))
	*(*int32)(unsafe.Add(a, uint32(yL))) = i5
	yM = m.G2
	yN = m.G2
	yO = *(*int32)(unsafe.Add(a, uint32(yN)))
	*(*int32)(unsafe.Add(a, uint32(yM))) = yO + 4
	yP = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(yP)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i3
	*(*int32)(unsafe.Add(a, uint32(i6)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(i6)+8)) = i4
	yQ = m.G2
	yR = m.G2
	yS = *(*int32)(unsafe.Add(a, uint32(yR)))
	*(*int32)(unsafe.Add(a, uint32(yQ))) = yS + 12
	oI = 0
	goto Q
fp:
	yi = m.G2
	yj = m.G2
	yk = *(*int32)(unsafe.Add(a, uint32(yj)))
	*(*int32)(unsafe.Add(a, uint32(yi))) = yk - 4
	yl = m.G2
	ym = *(*int32)(unsafe.Add(a, uint32(yl)))
	yn = *(*int32)(unsafe.Add(a, uint32(ym)))
	fd = yn
	goto fq
fr:
	yp = m.G0
	iZ = yp - 16
	m.G0 = iZ
	fe = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(iZ)+12)) = fe
	yq = *(*int32)(unsafe.Add(a, uint32(fe)))
	yr = *(*int32)(unsafe.Add(a, uint32(fe+4)))
	oB = yq + yr<<2
	oC = *(*int32)(unsafe.Add(a, uint32(fe+8)))
	ff = oC
	fg = oB
	oD = base.B2i32(uint32(oB) <= uint32(oC))
	bN = iZ
	goto fs
ft:
	if oD != 0 {
		fl = ff
		goto m
	}
	fh = ff
fH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yt = *(*int32)(unsafe.Add(a, uint32(fh+16)))
	yu = int32(*(*uint8)(unsafe.Add(a, uint32(yt))))
	if yu&128 == 0 {
		goto fI
	}
	i0 = fh + 28
	if uint32(i0) < uint32(fg) {
		fh = i0
		goto fH
	}
	fl = i0
	goto m
fI:
	dx = fh
	goto fu
fv:
	m.StepsLeft = b - 1
	yw = Fn9013(m, dx)
	a = m.M
	b = m.StepsLeft
	yx = m.G1
	if yx == 1 {
		i3 = dx
		i4 = fg
		i5 = 0
		goto n
	}
	fi = yw
	goto fw
fx:
	yz = *(*int32)(unsafe.Add(a, uint32(dx+8)))
	m.StepsLeft = b - 1
	fj = Fn5636(m, yz)
	a = m.M
	b = m.StepsLeft
	if fj == 2 {
		fl = fj
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = fi
	*(*int32)(unsafe.Add(a, uint32(bN))) = fj
	i1 = fj
	goto fy
fz:
	m.StepsLeft = b - 1
	yB = Fn7418(m, 16967240, bN)
	a = m.M
	b = m.StepsLeft
	oF = 1
	yC = m.G1
	if yC == oF {
		i3 = i1
		i4 = fi
		i5 = oF
		goto n
	}
	fk = yB
	goto fA
fB:
	m.StepsLeft = b - 1
	yE = Fn7495(m, fk)
	a = m.M
	b = m.StepsLeft
	yF = m.G1
	if yF == 1 {
		i3 = fk
		i4 = fi
		i5 = 2
		goto n
	}
	i2 = yE
	goto fC
fE:
	yI = *(*int32)(unsafe.Add(a, _consts[74]))
	oG = yI
	goto fF
fG:
	m.G0 = bN + 16
	oI = oH
	goto Q
br:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = i7
	oJ = 0
	goto bs
bt:
	fn = i8
	goto bu
bv:
	bO = 0
	yX = m.G1
	if yX == 2 {
		goto fJ
	}
	bQ = fn
	i9 = bO
	oK = bO
	oL = bO
	fo = bO
	fp = bO
fK:
	y8 = m.G1
	if y8 == 2 {
		goto fL
	}
	fq = bO
fM:
	zf = m.G1
	if zf == 0 {
		goto fN
	}
	fr = oK
	dy = oL
fO:
	zh = m.G1
	oO = 0
	if base.B2i32(zh == oO)|base.B2i32(fq == oO) != 0 {
		goto fP
	}
	fs = i9
fQ:
	zk = m.G1
	if zk == 0 {
		goto fR
	}
	dz = bQ
fS:
	zl = m.G1
	if base.B2i32(zl == 0)|base.B2i32(fq == 1) != 0 {
		goto fT
	}
	ft = fs
fU:
	zo = m.G1
	if zo == 0 {
		goto fV
	}
	ja = fo
	jb = fp
fW:
	zp = m.G1
	if zp == 0 {
		goto fX
	}
fY:
	zq = m.G1
	if base.B2i32(zq == 0)|base.B2i32(fq == 2) != 0 {
		goto fZ
	}
f0:
	zs = m.G1
	if zs == 0 {
		goto f1
	}
f2:
	zt = m.G1
	if zt != 0 {
		goto f3
	}
	oR = 1
f4:
	oS = oR
f5:
	zu = m.G1
	if zu == 0 {
		goto f6
	}
R:
	zv = m.G1
	if zv == 0 {
		goto f7
	}
S:
	zG = m.G1
	if zG == 1 {
		e = at
		f = fn
		g = aT
		h = W
		i = fm
		j = c
		k = aZ
		l = aM
		n = aA
		o = F
		p = aB
		q = a0
		r = aC
		s = aD
		t = aE
		u = aF
		v = aG
		w = aH
		x = H
		y = L
		z = aI
		A = aJ
		B = aK
		C = aL
		D = G
		E = 6
		goto a
	}
	goto bw
fJ:
	yY = m.G2
	yZ = m.G2
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)))
	*(*int32)(unsafe.Add(a, uint32(yY))) = y0 - 24
	y1 = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(y1)))
	y2 = *(*int32)(unsafe.Add(a, uint32(bP)))
	y3 = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	y4 = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	y5 = *(*int32)(unsafe.Add(a, uint32(bP)+16))
	y6 = *(*int32)(unsafe.Add(a, uint32(bP)+20))
	y7 = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	bQ = y2
	i9 = y7
	oK = y3
	oL = y4
	fo = y5
	fp = y6
	goto fK
o:
	zx = m.G2
	zy = *(*int32)(unsafe.Add(a, uint32(zx)))
	*(*int32)(unsafe.Add(a, uint32(zy))) = jg
	zz = m.G2
	zA = m.G2
	zB = *(*int32)(unsafe.Add(a, uint32(zA)))
	*(*int32)(unsafe.Add(a, uint32(zz))) = zB + 4
	zC = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(zC)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = jc
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = fr
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = jd
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = dy
	*(*int32)(unsafe.Add(a, uint32(bR)+16)) = je
	*(*int32)(unsafe.Add(a, uint32(bR)+20)) = jf
	zD = m.G2
	zE = m.G2
	zF = *(*int32)(unsafe.Add(a, uint32(zE)))
	*(*int32)(unsafe.Add(a, uint32(zD))) = zF + 24
	goto S
fL:
	y9 = m.G2
	za = m.G2
	zb = *(*int32)(unsafe.Add(a, uint32(za)))
	*(*int32)(unsafe.Add(a, uint32(y9))) = zb - 4
	zc = m.G2
	zd = *(*int32)(unsafe.Add(a, uint32(zc)))
	ze = *(*int32)(unsafe.Add(a, uint32(zd)))
	fq = ze
	goto fM
fN:
	zg = m.G0
	oM = zg - 16
	m.G0 = oM
	oN = 0
	base.MemoryFill(m, bQ, oN, int32(160))
	fr = oN
	dy = oM
	goto fO
fP:
	m.StepsLeft = b - 1
	zi = Fn9151(m)
	a = m.M
	b = m.StepsLeft
	zj = m.G1
	if zj == 1 {
		jc = bQ
		jd = i9
		je = fo
		jf = fp
		jg = 0
		goto o
	}
	fs = zi
	goto fQ
fR:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fs
	dz = bQ + 8
	goto fS
fT:
	m.StepsLeft = b - 1
	zm = Fn9267(m)
	a = m.M
	b = m.StepsLeft
	oP = 1
	zn = m.G1
	if zn == oP {
		jc = dz
		jd = fs
		je = fo
		jf = fp
		jg = oP
		goto o
	}
	ft = zm
	goto fU
fV:
	*(*int32)(unsafe.Add(a, uint32(dz))) = ft
	m.StepsLeft = b - 1
	oQ = Fn5623(m)
	a = m.M
	b = m.StepsLeft
	ja = oQ + 1
	jb = oQ
	goto fW
fX:
	switch ja {
	case 0:
		goto R
	case 1:
		oS = fr
		goto f5
	case 2:
		goto f2
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = jb
	goto fY
fZ:
	m.StepsLeft = b - 1
	Fn3982(m, 16903678, dy)
	a = m.M
	b = m.StepsLeft
	zr = m.G1
	if zr == 1 {
		jc = dz
		jd = ft
		je = ja
		jf = jb
		jg = 2
		goto o
	}
	goto f0
f1:
	base.Wasm_trap_unreachable()
	for {
	}
f3:
	oR = fr
	goto f4
f6:
	m.StepsLeft = b - 1
	Fn9274(m, ft, oS)
	a = m.M
	b = m.StepsLeft
	goto R
f7:
	zw = *(*int32)(unsafe.Add(a, uint32(dz)))
	m.StepsLeft = b - 1
	Fn9273(m, zw, 1)
	a = m.M
	b = m.StepsLeft
	m.G0 = dy + 16
	goto S
bx:
	oT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(oT+16))) = aT
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = L
	oU = oT
	P = c - -64
	goto by
bA:
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	fw = base.B2i32(oX == 3)
	fx = oX
	goto bB
bC:
	if fw != 0 {
		k6 = Q
		rx = fw
		k7 = U
		k8 = dA
		k9 = fx
		la = fu
		lb = jh
		lc = bS
		ld = bT
		le = fv
		lf = bU
		lg = ji
		lh = dB
		li = bV
		lj = bW
		lk = jj
		ll = jk
		lm = jl
		ln = bX
		goto cL
	}
	if fx != 2 {
		goto f8
	}
	oY = 0
f9:
	oZ = 0
	jm = 1
	o0 = F
	o1 = fu
	dC = oY
	o2 = fv
	jn = oZ
	fy = oZ
ga:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jo = o0 + 4
	zL = *(*int32)(unsafe.Add(a, uint32(jo)))
	jp = *(*int32)(unsafe.Add(a, uint32(zL+8)))
	if 0 < jp {
		goto gb
	}
	pd = jp
	jz = o1
	jA = o2
	jB = jn
gc:
	pe = fy + 1
	zX = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	if zX&2 != 0 {
		jE = pd
		jF = dC
		goto T
	}
	jC = *(*int32)(unsafe.Add(a, uint32(jo)))
	zY = int32(*(*uint8)(unsafe.Add(a, uint32(jC+86))))
	if zY&32 == 0 {
		jE = jC
		jF = dC
		goto T
	}
	zZ = *(*int32)(unsafe.Add(a, uint32(dC-4)))
	pf = zZ & -4
	jD = *(*int32)(unsafe.Add(a, uint32(jC+104)))
	if jD != 0 {
		jm = jm + 1
		o0 = jD
		o1 = jz
		dC = pf
		o2 = jA
		jn = jB
		fy = pe
		goto ga
	}
	jE = jD
	jF = pf
T:
	z0 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fB = z0
	bZ = fy + 2
	dE = jE
	dF = jz
	dG = jF
	dH = jA
	N = fy
	R = jB
	aV = pe
	O = jm
	goto bD
f8:
	zK = *(*int32)(unsafe.Add(a, uint32(dA+8)))
	oY = zK
	goto f9
gb:
	jq = 0
	o3 = jp
	jr = jn
gd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zM = *(*int32)(unsafe.Add(a, uint32(jo)))
	zN = *(*int32)(unsafe.Add(a, uint32(zM+24)))
	bY = *(*int32)(unsafe.Add(a, uint32(zN+jq)))
	o4 = 0
	o5 = base.B2i32(base.B2i32(bY&14 == 0)&base.B2i32(174 < uint32(bY)) == o4)
	if o5 == o4 {
		goto ge
	}
	pc = bY
	jx = jr
gf:
	jy = o3 - 1
	if jy != 0 {
		jq = jq + 4
		o3 = jy
		jr = jx
		goto gd
	}
	pd = jy
	jz = pc
	jA = o5
	jB = jx
	goto gc
ge:
	fz = 0
	zO = m.G0
	js = zO - 16
	if 174 < uint32(bY) {
		goto gg
	}
	dD = bY
gh:
	if dD == 0 {
		jw = fz
		goto U
	}
	zP = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(zP) <= uint32(dD) {
		jw = fz
		goto U
	}
	jt = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(js)+12)) = jt
	o6 = jt + 20
	zQ = int32(*(*uint8)(unsafe.Add(a, uint32(jt+16))))
	if zQ&1 == 0 {
		goto gi
	}
	ju = o6
gj:
	o7 = int32(uint32(dD) >> 9)
	zS = *(*int32)(unsafe.Add(a, uint32(ju)))
	if uint32(zS) <= uint32(o7) {
		fA = fz
		goto V
	}
	zT = *(*int32)(unsafe.Add(a, uint32(ju+4)))
	jv = *(*int32)(unsafe.Add(a, uint32(zT+o7<<2)))
	if jv == 0 {
		fA = fz
		goto V
	}
	o8 = jv + 20
	zU = int32(*(*uint8)(unsafe.Add(a, uint32(jv+16))))
	if zU&1 != 0 {
		goto gk
	}
	zV = *(*int32)(unsafe.Add(a, uint32(o8)))
	o9 = zV
gl:
	fA = o9 + dD&511<<3 + 8
V:
	*(*int32)(unsafe.Add(a, uint32(js)+8)) = js + 12
	if fA == 0 {
		goto gm
	}
	zW = *(*int32)(unsafe.Add(a, uint32(fA+4)))
	jw = zW
U:
	pa = jw
gn:
	pb = *(*int32)(unsafe.Add(a, uint32(pa+12)))
	pc = pb
	jx = jr + pb
	goto gf
gg:
	dD = int32(uint32(bY) >> 4)
	goto gh
gi:
	zR = *(*int32)(unsafe.Add(a, uint32(o6)))
	ju = zR
	goto gj
gk:
	o9 = o8
	goto gl
gm:
	pa = 0
	goto gn
bE:
	jG = 0
	z2 = m.G1
	if z2 == 2 {
		goto gp
	}
	fD = fB
	b0 = bZ
	jH = jG
	pg = jG
gq:
	Ab = m.G1
	if Ab == 2 {
		goto gr
	}
	ph = jG
gs:
	Ai = m.G1
	if Ai != 0 {
		goto gt
	}
	jI = base.B2i32(357913941 < uint32(b0))
gu:
	Aj = m.G1
	if Aj == 0 {
		goto gv
	}
	jJ = jI
gw:
	Ak = m.G1
	pi = 0
	if base.B2i32(Ak == pi)|base.B2i32(ph == pi) != 0 {
		goto gx
	}
	pj = jH
gy:
	An = m.G1
	if An == 0 {
		goto gz
	}
W:
	Ao = m.G1
	if Ao == 0 {
		goto gA
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Ay = m.G1
	if Ay == 1 {
		e = Q
		f = fB
		g = U
		h = bZ
		i = dE
		j = c
		k = dF
		l = dG
		n = bS
		o = F
		p = bT
		q = dH
		r = bU
		s = N
		t = dB
		u = bV
		v = bW
		w = R
		x = H
		y = L
		z = aV
		A = P
		B = O
		C = bX
		D = G
		E = 7
		goto a
	}
	jK = pk
	goto bF
gp:
	z3 = m.G2
	z4 = m.G2
	z5 = *(*int32)(unsafe.Add(a, uint32(z4)))
	*(*int32)(unsafe.Add(a, uint32(z3))) = z5 - 16
	z6 = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(z6)))
	z7 = *(*int32)(unsafe.Add(a, uint32(fC)))
	z8 = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	z9 = *(*int32)(unsafe.Add(a, uint32(fC)+8))
	Aa = *(*int32)(unsafe.Add(a, uint32(fC)+12))
	fD = z7
	b0 = z8
	jH = Aa
	pg = z9
	goto gq
gB:
	Ap = m.G2
	Aq = *(*int32)(unsafe.Add(a, uint32(Ap)))
	*(*int32)(unsafe.Add(a, uint32(Aq))) = 0
	Ar = m.G2
	As = m.G2
	At = *(*int32)(unsafe.Add(a, uint32(As)))
	*(*int32)(unsafe.Add(a, uint32(Ar))) = At + 4
	Au = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(Au)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fD
	*(*int32)(unsafe.Add(a, uint32(fE)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(fE)+8)) = jJ
	*(*int32)(unsafe.Add(a, uint32(fE)+12)) = jH
	Av = m.G2
	Aw = m.G2
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)))
	*(*int32)(unsafe.Add(a, uint32(Av))) = Ax + 16
	pk = 0
	goto X
gr:
	Ac = m.G2
	Ad = m.G2
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad)))
	*(*int32)(unsafe.Add(a, uint32(Ac))) = Ae - 4
	Af = m.G2
	Ag = *(*int32)(unsafe.Add(a, uint32(Af)))
	Ah = *(*int32)(unsafe.Add(a, uint32(Ag)))
	ph = Ah
	goto gs
gt:
	jI = pg
	goto gu
gv:
	if jI != 0 {
		goto W
	}
	jJ = fD + 36
	goto gw
gx:
	m.StepsLeft = b - 1
	Al = Fn4444(m, b0, 12)
	a = m.M
	b = m.StepsLeft
	Am = m.G1
	if Am == 1 {
		goto gB
	}
	pj = Al
	goto gy
gz:
	*(*int32)(unsafe.Add(a, uint32(jJ))) = pj
	*(*int32)(unsafe.Add(a, uint32(fD+32))) = b0
	goto W
gA:
	pk = base.B2i32(uint32(b0) < 357913942)
	goto X
bG:
	AA = m.G1
	if base.B2i32(AA == 0)|base.B2i32(d == 8) != 0 {
		goto gC
	}
	pl = dB
gD:
	S = pl
	goto bH
gC:
	m.StepsLeft = b - 1
	AB = Fn4561(m, R)
	a = m.M
	b = m.StepsLeft
	AC = m.G1
	if AC == 1 {
		e = Q
		f = jK
		g = U
		h = bZ
		i = dE
		j = c
		k = dF
		l = dG
		n = bS
		o = F
		p = bT
		q = dH
		r = bU
		s = N
		t = dB
		u = bV
		v = bW
		w = R
		x = H
		y = L
		z = aV
		A = P
		B = O
		C = bX
		D = G
		E = 8
		goto a
	}
	pl = AB
	goto gD
bI:
	fF = jK
	goto bJ
bK:
	if fF != 0 {
		pS = fF
		j7 = bZ
		j8 = dE
		j9 = dF
		b2 = dG
		b3 = bS
		b4 = bT
		b5 = dH
		b6 = bU
		b7 = bV
		b8 = bW
		ao = bX
		goto bT
	}
	pm = F
	pn = S
	po = 0
	goto bL
bN:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = fG
	pt = fG + 4
	AG = *(*int32)(unsafe.Add(a, uint32(pt)))
	AH = *(*int32)(unsafe.Add(a, uint32(AG+8)))
	pu = *(*int32)(unsafe.Add(a, uint32(c)+40))
	pv = N - dK
	AI = *(*int32)(unsafe.Add(a, uint32(pu+36)))
	jN = pu
	jO = pv
	bp = AI + pv*12
	b1 = pt
	bq = AH
	goto bO
bP:
	pw = 0
	AK = m.G1
	if AK == 2 {
		goto gE
	}
	dL = bp
	dM = bq
	px = pw
gF:
	AS = m.G1
	if AS == 2 {
		goto gG
	}
	jQ = pw
gH:
	AZ = m.G1
	A0 = m.G1
	if A0 != 0 {
		goto gI
	}
	fJ = base.B2i32(uint32(dM) < 536870912)
gJ:
	if fJ != 0 {
		goto gK
	}
	py = 1
gL:
	if py != 0 {
		goto gM
	}
gN:
	A4 = m.G1
	if base.B2i32(A4 == 0)|base.B2i32(jQ == 1) != 0 {
		goto gO
	}
	pB = fJ
gP:
	A7 = m.G1
	if A7 == 0 {
		goto gQ
	}
Y:
	Bi = m.G1
	if Bi == 1 {
		e = Q
		f = jN
		g = U
		h = jO
		i = jL
		j = c
		k = fH
		l = dI
		n = fI
		o = F
		p = dJ
		q = bp
		r = jM
		s = N
		t = S
		u = b1
		v = bq
		w = R
		x = H
		y = L
		z = aV
		A = P
		B = O
		C = dK
		D = G
		E = 9
		goto a
	}
	goto bQ
gE:
	AL = m.G2
	AM = m.G2
	AN = *(*int32)(unsafe.Add(a, uint32(AM)))
	*(*int32)(unsafe.Add(a, uint32(AL))) = AN - 12
	AO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(AO)))
	AP = *(*int32)(unsafe.Add(a, uint32(jP)))
	AQ = *(*int32)(unsafe.Add(a, uint32(jP)+4))
	AR = *(*int32)(unsafe.Add(a, uint32(jP)+8))
	dL = AP
	dM = AQ
	px = AR
	goto gF
Z:
	A9 = m.G2
	Ba = *(*int32)(unsafe.Add(a, uint32(A9)))
	*(*int32)(unsafe.Add(a, uint32(Ba))) = pC
	Bb = m.G2
	Bc = m.G2
	Bd = *(*int32)(unsafe.Add(a, uint32(Bc)))
	*(*int32)(unsafe.Add(a, uint32(Bb))) = Bd + 4
	Be = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(Be)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = dL
	*(*int32)(unsafe.Add(a, uint32(jR)+4)) = dM
	*(*int32)(unsafe.Add(a, uint32(jR)+8)) = fJ
	Bf = m.G2
	Bg = m.G2
	Bh = *(*int32)(unsafe.Add(a, uint32(Bg)))
	*(*int32)(unsafe.Add(a, uint32(Bf))) = Bh + 12
	goto Y
gG:
	AT = m.G2
	AU = m.G2
	AV = *(*int32)(unsafe.Add(a, uint32(AU)))
	*(*int32)(unsafe.Add(a, uint32(AT))) = AV - 4
	AW = m.G2
	AX = *(*int32)(unsafe.Add(a, uint32(AW)))
	AY = *(*int32)(unsafe.Add(a, uint32(AX)))
	jQ = AY
	goto gH
gI:
	fJ = px
	goto gJ
gK:
	py = AZ
	goto gL
gM:
	A1 = m.G1
	pz = 0
	if base.B2i32(A1 == pz)|base.B2i32(jQ == pz) != 0 {
		goto gR
	}
gS:
	A3 = m.G1
	if A3 == 0 {
		goto gT
	}
	goto gN
gR:
	m.StepsLeft = b - 1
	Fn9149(m)
	a = m.M
	b = m.StepsLeft
	A2 = m.G1
	if A2 == 1 {
		pC = 0
		goto Z
	}
	goto gS
gT:
	base.Wasm_trap_unreachable()
	for {
	}
gO:
	m.StepsLeft = b - 1
	A5 = Fn4444(m, dM, 8)
	a = m.M
	b = m.StepsLeft
	pA = 1
	A6 = m.G1
	if A6 == pA {
		pC = pA
		goto Z
	}
	pB = A5
	goto gP
gQ:
	A8 = 0
	*(*uint8)(unsafe.Add(a, uint32(dL+8))) = uint8(A8)
	*(*int32)(unsafe.Add(a, uint32(dL+4))) = pB
	*(*int32)(unsafe.Add(a, uint32(dL))) = dM
	goto Y
bR:
	if bq <= 0 {
		goto gU
	}
	jS = 0
	jT = jS
	jU = jS
	aW = dI
	br = dJ
	bd = jS
gV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bk = *(*int32)(unsafe.Add(a, uint32(bp+4)))
	aN = Bk + jU<<3
	Bl = *(*int32)(unsafe.Add(a, uint32(b1)))
	Bm = *(*int32)(unsafe.Add(a, uint32(Bl+24)))
	bs = *(*int32)(unsafe.Add(a, uint32(jT+Bm)))
	if base.B2i32(bs&14 == 0)&base.B2i32(174 < uint32(bs)) != 0 {
		goto gW
	}
	switch bs - 38 {
	case 0:
		goto gX
	case 1, 2, 3:
		be = aW
		bf = br
		bg = bd
		goto b
	case 4:
		goto gY
	default:
	}
	switch bs - 129 {
	case 0:
		goto gZ
	default:
		be = aW
		bf = br
		bg = bd
	case 5:
		goto g0
	}
b:
	j1 = jU + 1
	if bq != j1 {
		jT = jT + 4
		jU = j1
		aW = be
		br = bf
		bd = bg
		goto gV
	}
	j2 = j1
	j3 = be
	j4 = aN
	j5 = bf
	fM = bg
g1:
	By = fM & 255
	*(*uint8)(unsafe.Add(a, uint32(bp+8))) = uint8(By)
	fN = *(*int32)(unsafe.Add(a, uint32(b1)))
	Bz = int32(*(*uint8)(unsafe.Add(a, uint32(fN+86))))
	if Bz&32 != 0 {
		goto g2
	}
	j6 = 0
g3:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 196
	fO = dK + 1
	pI = base.B2i32(O != fO)
	if O != fO {
		pp = pI
		fG = j6
		jL = fN
		fH = j2
		dI = j3
		fI = j4
		dJ = j5
		pq = bp
		jM = fM
		pr = b1
		ps = bq
		dK = fO
		goto bM
	}
	pJ = pI
	pK = j6
	pL = fN
	pM = j2
	pN = j3
	pO = j4
	pP = j5
	pQ = fM
	pR = fO
	goto bS
gU:
	j2 = fH
	j3 = dI
	j4 = fI
	j5 = dJ
	fM = 0
	goto g1
gW:
	fK = 0
	Bn = m.G0
	jV = Bn - 16
	if 174 < uint32(bs) {
		goto g4
	}
	dN = bs
g5:
	if dN == 0 {
		jZ = fK
		goto aa
	}
	Bo = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Bo) <= uint32(dN) {
		jZ = fK
		goto aa
	}
	jW = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(jV)+12)) = jW
	pD = jW + 20
	Bp = int32(*(*uint8)(unsafe.Add(a, uint32(jW+16))))
	if Bp&1 == 0 {
		goto g6
	}
	jX = pD
g7:
	pE = int32(uint32(dN) >> 9)
	Br = *(*int32)(unsafe.Add(a, uint32(jX)))
	if uint32(Br) <= uint32(pE) {
		fL = fK
		goto ab
	}
	Bs = *(*int32)(unsafe.Add(a, uint32(jX+4)))
	jY = *(*int32)(unsafe.Add(a, uint32(Bs+pE<<2)))
	if jY == 0 {
		fL = fK
		goto ab
	}
	pF = jY + 20
	Bt = int32(*(*uint8)(unsafe.Add(a, uint32(jY+16))))
	if Bt&1 != 0 {
		goto g8
	}
	Bu = *(*int32)(unsafe.Add(a, uint32(pF)))
	pG = Bu
g9:
	fL = pG + dN&511<<3 + 8
ab:
	*(*int32)(unsafe.Add(a, uint32(jV)+8)) = jV + 12
	if fL == 0 {
		goto ha
	}
	Bv = *(*int32)(unsafe.Add(a, uint32(fL+4)))
	jZ = Bv
aa:
	dO = jZ
hb:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dO
	pH = dO + 16
	dP = *(*int32)(unsafe.Add(a, uint32(dO+12)))
	Bw = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+1)))
	if Bw&32 != 0 {
		goto hc
	}
	j0 = pH
hd:
	if dP == 0 {
		goto ac
	}
	if dP == 0 {
		goto ac
	}
	base.MemoryCopy(m, aW, j0, dP)
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = dP
	*(*int32)(unsafe.Add(a, uint32(aN))) = aW
	be = dP + aW
	bf = j0
	bg = bd
	goto b
g4:
	dN = int32(uint32(bs) >> 4)
	goto g5
g6:
	Bq = *(*int32)(unsafe.Add(a, uint32(pD)))
	jX = Bq
	goto g7
g8:
	pG = pF
	goto g9
ha:
	dO = 0
	goto hb
hc:
	Bx = *(*int32)(unsafe.Add(a, uint32(pH)))
	j0 = Bx
	goto hd
gZ:
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = 16956827
	be = aW
	bf = br
	bg = bd | 8
	goto b
gX:
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = 16979032
	be = aW
	bf = br
	bg = bd | 4
	goto b
g0:
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = 16944122
	be = aW
	bf = br
	bg = bd | 2
	goto b
gY:
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = 16957066
	be = aW
	bf = br
	bg = bd | 1
	goto b
g2:
	BA = *(*int32)(unsafe.Add(a, uint32(fN+104)))
	j6 = BA
	goto g3
bU:
	BC = *(*int32)(unsafe.Add(a, uint32(c)+40))
	BD = *(*int32)(unsafe.Add(a, uint32(BC+36)))
	fP = BD + aV*12
	goto bV
bW:
	ka = 0
	BF = m.G1
	if BF == 2 {
		goto he
	}
	dQ = fP
	dR = ka
	pT = ka
hf:
	BN = m.G1
	if BN == 2 {
		goto hg
	}
	kc = ka
hh:
	BU = m.G1
	BV = m.G1
	if BV != 0 {
		goto hi
	}
	fQ = base.B2i32(uint32(dR) < 536870912)
hj:
	if fQ != 0 {
		goto hk
	}
	pU = 1
hl:
	if pU != 0 {
		goto hm
	}
hn:
	BZ = m.G1
	if base.B2i32(BZ == 0)|base.B2i32(kc == 1) != 0 {
		goto ho
	}
	pX = fQ
hp:
	B2 = m.G1
	if B2 == 0 {
		goto hq
	}
ad:
	Cd = m.G1
	if Cd == 1 {
		e = Q
		f = fP
		g = U
		h = j7
		i = j8
		j = c
		k = j9
		l = b2
		n = b3
		o = F
		p = b4
		q = b5
		r = b6
		s = N
		t = S
		u = b7
		v = b8
		w = R
		x = H
		y = L
		z = aV
		A = P
		B = O
		C = ao
		D = G
		E = 10
		goto a
	}
	goto bX
he:
	BG = m.G2
	BH = m.G2
	BI = *(*int32)(unsafe.Add(a, uint32(BH)))
	*(*int32)(unsafe.Add(a, uint32(BG))) = BI - 12
	BJ = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(BJ)))
	BK = *(*int32)(unsafe.Add(a, uint32(kb)))
	BL = *(*int32)(unsafe.Add(a, uint32(kb)+4))
	BM = *(*int32)(unsafe.Add(a, uint32(kb)+8))
	dQ = BK
	dR = BL
	pT = BM
	goto hf
ae:
	B4 = m.G2
	B5 = *(*int32)(unsafe.Add(a, uint32(B4)))
	*(*int32)(unsafe.Add(a, uint32(B5))) = pY
	B6 = m.G2
	B7 = m.G2
	B8 = *(*int32)(unsafe.Add(a, uint32(B7)))
	*(*int32)(unsafe.Add(a, uint32(B6))) = B8 + 4
	B9 = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(B9)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = dQ
	*(*int32)(unsafe.Add(a, uint32(kd)+4)) = dR
	*(*int32)(unsafe.Add(a, uint32(kd)+8)) = fQ
	Ca = m.G2
	Cb = m.G2
	Cc = *(*int32)(unsafe.Add(a, uint32(Cb)))
	*(*int32)(unsafe.Add(a, uint32(Ca))) = Cc + 12
	goto ad
hg:
	BO = m.G2
	BP = m.G2
	BQ = *(*int32)(unsafe.Add(a, uint32(BP)))
	*(*int32)(unsafe.Add(a, uint32(BO))) = BQ - 4
	BR = m.G2
	BS = *(*int32)(unsafe.Add(a, uint32(BR)))
	BT = *(*int32)(unsafe.Add(a, uint32(BS)))
	kc = BT
	goto hh
hi:
	fQ = pT
	goto hj
hk:
	pU = BU
	goto hl
hm:
	BW = m.G1
	pV = 0
	if base.B2i32(BW == pV)|base.B2i32(kc == pV) != 0 {
		goto hr
	}
hs:
	BY = m.G1
	if BY == 0 {
		goto ht
	}
	goto hn
hr:
	m.StepsLeft = b - 1
	Fn9149(m)
	a = m.M
	b = m.StepsLeft
	BX = m.G1
	if BX == 1 {
		pY = 0
		goto ae
	}
	goto hs
ht:
	base.Wasm_trap_unreachable()
	for {
	}
ho:
	m.StepsLeft = b - 1
	B0 = Fn4444(m, dR, 8)
	a = m.M
	b = m.StepsLeft
	pW = 1
	B1 = m.G1
	if B1 == pW {
		pY = pW
		goto ae
	}
	pX = B0
	goto hp
hq:
	B3 = 0
	*(*uint8)(unsafe.Add(a, uint32(dQ+8))) = uint8(B3)
	*(*int32)(unsafe.Add(a, uint32(dQ+4))) = pX
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dR
	goto ad
bY:
	Cf = *(*int32)(unsafe.Add(a, uint32(c)+192))
	pZ = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if pZ != 0 {
		goto hu
	}
	p0 = 0
hv:
	dS = c + 32
	fR = Cf
	b9 = p0
	dT = pZ
	goto bZ
hu:
	p0 = c + 28
	goto hv
b0:
	m.StepsLeft = b - 1
	Ch = Fn5462(m, dS, Q, fR, b9)
	a = m.M
	b = m.StepsLeft
	Ci = m.G1
	if Ci == 1 {
		e = Q
		f = dS
		g = U
		h = fR
		i = b9
		j = c
		k = dT
		l = b2
		n = b3
		o = F
		p = b4
		q = b5
		r = b6
		s = N
		t = S
		u = b7
		v = b8
		w = R
		x = H
		y = L
		z = aV
		A = P
		B = O
		C = ao
		D = G
		E = 11
		goto a
	}
	dU = Ch
	goto b1
b2:
	if dU != 2 {
		tU = Q
		mY = dS
		mZ = U
		h3 = dU
		m0 = b9
		h4 = c
		m1 = dT
		m2 = d
		m3 = b2
		m4 = b3
		m5 = F
		m6 = b4
		m7 = b5
		m8 = b6
		m9 = N
		eG = S
		na = b7
		nb = b8
		nc = R
		nd = H
		ne = L
		nf = aV
		ng = P
		nh = O
		ni = ao
		nj = G
		goto dJ
	}
	fS = base.B2i32(2147483646 < uint32(N))
	goto b3
b4:
	if fS != 0 {
		qJ = fS
		qK = dU
		gc = b9
		kA = dT
		ch = b2
		ci = b3
		cj = b4
		a3 = b5
		a4 = b6
		a5 = b7
		a6 = b8
		a7 = aV
		goto cj
	}
	p1 = F
	p2 = P
	p3 = 0
	goto b5
b7:
	p4 = 1
	m.StepsLeft = b - 1
	Cm = Fn4444(m, p4, 120)
	a = m.M
	b = m.StepsLeft
	Cn = m.G1
	if Cn == p4 {
		e = Q
		f = ke
		g = U
		h = fT
		i = kf
		j = c
		k = kg
		l = fU
		n = kh
		o = F
		p = ki
		q = ca
		r = kj
		s = N
		t = S
		u = bt
		v = bu
		w = R
		x = H
		y = L
		z = bv
		A = P
		B = O
		C = ao
		D = G
		E = 12
		goto a
	}
	V = Cm
	goto b8
b9:
	Cp = *(*int32)(unsafe.Add(a, uint32(c)+40))
	p5 = N - bt
	Cq = *(*int32)(unsafe.Add(a, uint32(Cp+36)))
	*(*int32)(unsafe.Add(a, uint32(V)+100)) = L
	p6 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(V)+40)) = p6
	p7 = fT + 4
	Cr = *(*int32)(unsafe.Add(a, uint32(p7)))
	Cs = *(*int32)(unsafe.Add(a, uint32(Cr+8)))
	Ct = *(*int32)(unsafe.Add(a, uint32(p6+372)))
	p8 = Ct + 4
	cb = p8 << 2
	fV = p8
	kk = p5
	a1 = Cs
	cc = Cq + p5*12
	cd = p7
	goto ca
cb:
	m.StepsLeft = b - 1
	Cv = Fn4561(m, cb)
	a = m.M
	b = m.StepsLeft
	Cw = m.G1
	if Cw == 1 {
		e = Q
		f = V
		g = U
		h = cb
		i = fV
		j = c
		k = kk
		l = fU
		n = a1
		o = F
		p = cc
		q = ca
		r = cd
		s = N
		t = S
		u = bt
		v = bu
		w = R
		x = H
		y = L
		z = bv
		A = P
		B = O
		C = ao
		D = G
		E = 13
		goto a
	}
	dV = Cv
	goto cc
cd:
	*(*int32)(unsafe.Add(a, uint32(V)+88)) = dV
	p9 = 0
	qa = base.B2i32(cb == p9)
	if qa == p9 {
		goto hw
	}
hx:
	Cy = 1
	*(*uint8)(unsafe.Add(a, uint32(V)+96)) = uint8(Cy)
	*(*int32)(unsafe.Add(a, uint32(V)+92)) = fV
	*(*int32)(unsafe.Add(a, uint32(V)+80)) = a1
	Cz = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fW = Cz
	fX = V + 32
	fY = qa
	goto ce
hw:
	base.MemoryFill(m, dV, int32(255), cb)
	goto hx
cf:
	fZ = 0
	CB = m.G1
	if CB == 2 {
		goto hy
	}
	ce = fW
	f1 = fX
	cf = a1
	f2 = fZ
hz:
	CK = m.G1
	if CK == 2 {
		goto hA
	}
	kl = fZ
hB:
	CR = m.G1
	if CR == 0 {
		goto hC
	}
	qc = fZ
	a2 = f2
	dW = fZ
hD:
	CS = m.G1
	if CS == 0 {
		goto hE
	}
hF:
	CU = m.G1
	qf = 0
	if base.B2i32(CU == qf)|base.B2i32(kl == qf) != 0 {
		goto hG
	}
	qg = ce
hH:
	f4 = qg
hI:
	CX = m.G1
	if CX == 0 {
		goto hJ
	}
hK:
	f5 = f4
	kn = a2
af:
	CY = m.G1
	if CY == 0 {
		goto hL
	}
	qh = f5
	qi = kn
hM:
	CZ = m.G1
	if base.B2i32(CZ == 0)|base.B2i32(kl == 1) != 0 {
		goto hN
	}
hO:
	C1 = m.G1
	if C1 == 0 {
		goto hP
	}
ag:
	Db = m.G1
	if Db == 1 {
		e = Q
		f = V
		g = U
		h = fW
		i = fX
		j = c
		k = dV
		l = fY
		n = a1
		o = F
		p = cc
		q = ca
		r = cd
		s = N
		t = S
		u = bt
		v = bu
		w = R
		x = H
		y = L
		z = bv
		A = P
		B = O
		C = ao
		D = G
		E = 14
		goto a
	}
	goto cg
hy:
	CC = m.G2
	CD = m.G2
	CE = *(*int32)(unsafe.Add(a, uint32(CD)))
	*(*int32)(unsafe.Add(a, uint32(CC))) = CE - 16
	CF = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(CF)))
	CG = *(*int32)(unsafe.Add(a, uint32(f0)))
	CH = *(*int32)(unsafe.Add(a, uint32(f0)+4))
	CI = *(*int32)(unsafe.Add(a, uint32(f0)+8))
	CJ = *(*int32)(unsafe.Add(a, uint32(f0)+12))
	ce = CG
	f1 = CH
	cf = CI
	f2 = CJ
	goto hz
ah:
	C2 = m.G2
	C3 = *(*int32)(unsafe.Add(a, uint32(C2)))
	*(*int32)(unsafe.Add(a, uint32(C3))) = qm
	C4 = m.G2
	C5 = m.G2
	C6 = *(*int32)(unsafe.Add(a, uint32(C5)))
	*(*int32)(unsafe.Add(a, uint32(C4))) = C6 + 4
	C7 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(C7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = qk
	*(*int32)(unsafe.Add(a, uint32(f6)+4)) = f1
	*(*int32)(unsafe.Add(a, uint32(f6)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(f6)+12)) = ql
	C8 = m.G2
	C9 = m.G2
	Da = *(*int32)(unsafe.Add(a, uint32(C9)))
	*(*int32)(unsafe.Add(a, uint32(C8))) = Da + 16
	goto ag
hA:
	CL = m.G2
	CM = m.G2
	CN = *(*int32)(unsafe.Add(a, uint32(CM)))
	*(*int32)(unsafe.Add(a, uint32(CL))) = CN - 4
	CO = m.G2
	CP = *(*int32)(unsafe.Add(a, uint32(CO)))
	CQ = *(*int32)(unsafe.Add(a, uint32(CP)))
	kl = CQ
	goto hB
hC:
	if cf == 0 {
		goto hQ
	}
	if 1073741824 <= uint32(cf) {
		qh = ce
		qi = f2
		goto hM
	}
	qb = *(*int32)(unsafe.Add(a, uint32(ce)))
	qc = base.B2i32(qb == 0)
	a2 = cf << 2
	dW = qb
	goto hD
hQ:
	f5 = 0
	kn = f2
	goto af
hE:
	if qc != 0 {
		goto ai
	}
	CT = *(*int32)(unsafe.Add(a, uint32(dW+4)))
	km = *(*int32)(unsafe.Add(a, uint32(dW+8)))
	qd = CT - km
	qe = dW + km
	f3 = (-12 - qe) & 3
	if uint32(qd) < uint32(f3) {
		goto ai
	}
	if !(uint32(qd-f3) < uint32(a2)) {
		*(*int32)(unsafe.Add(a, uint32(dW+8))) = a2 + km + f3
		f4 = f3 + (qe + 12)
		goto hI
	}
ai:
	goto hF
hG:
	m.StepsLeft = b - 1
	CV = Fn9150(m, ce, a2, 4)
	a = m.M
	b = m.StepsLeft
	CW = m.G1
	if CW == 1 {
		qk = ce
		ql = a2
		qm = 0
		goto ah
	}
	qg = CV
	goto hH
hJ:
	if a2 == 0 {
		f5 = f4
		kn = a2
		goto af
	}
	base.MemoryFill(m, f4, int32(0), a2)
	goto hK
hL:
	*(*int32)(unsafe.Add(a, uint32(f1))) = cf
	*(*int32)(unsafe.Add(a, uint32(f1+4))) = f5
	goto ag
hN:
	m.StepsLeft = b - 1
	Fn9149(m)
	a = m.M
	b = m.StepsLeft
	qj = 1
	C0 = m.G1
	if C0 == qj {
		qk = qh
		ql = qi
		qm = qj
		goto ah
	}
	goto hO
hP:
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	if 0 < a1 {
		goto hR
	}
	ku = fY
	kv = bu
	kw = bv
hS:
	*(*int32)(unsafe.Add(a, uint32(ca+16))) = V
	kx = 0
	ga = *(*int32)(unsafe.Add(a, uint32(cd)))
	Dj = int32(*(*uint8)(unsafe.Add(a, uint32(ga+86))))
	ky = base.B2i32(Dj&32 == kx)
	if ky == kx {
		goto hT
	}
	kz = kx
hU:
	gb = bt + 1
	qz = base.B2i32(O != gb)
	if O != gb {
		ke = qz
		fT = kz
		kf = ga
		kg = ky
		fU = ku
		kh = a1
		ki = cc
		ca = V
		kj = cd
		bt = gb
		bu = kv
		bv = kw
		goto b6
	}
	qA = qz
	qB = kz
	qC = ga
	qD = ky
	qE = ku
	qF = V
	qG = gb
	qH = kv
	qI = kw
	goto ci
hR:
	qn = 0
	f7 = qn
	ko = qn
	kp = bu
	qo = bv
hV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Dd = *(*int32)(unsafe.Add(a, uint32(cc+4)))
	qp = Dd + f7<<3
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	kq = *(*int32)(unsafe.Add(a, uint32(qp+4)))
	switch kq {
	case 0:
		qw = kq
		ks = kp
		kt = qo
		goto hW
	case 1:
		goto hX
	default:
		f8 = kp
	}
aj:
	Df = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	f9 = Fn9187(m, Df+364, qq, kq)
	a = m.M
	b = m.StepsLeft
	if f9 < 0 {
		kr = f9
		qr = f8
		goto ak
	}
	qs = f9
	qt = f8
	qu = f9 - 1
hY:
	qv = *(*int32)(unsafe.Add(a, uint32(V)+88))
	*(*int32)(unsafe.Add(a, uint32(qu<<2+qv))) = f7
	qw = qs
	ks = qt
	kt = qv
hW:
	Di = *(*int32)(unsafe.Add(a, uint32(V)+36))
	qx = Di + ko
	*(*int32)(unsafe.Add(a, uint32(qx))) = qw
	qy = f7 + 1
	if a1 != qy {
		f7 = qy
		ko = ko + 4
		kp = ks
		qo = kt
		goto hV
	}
	ku = qx
	kv = ks
	kw = kt
	goto hS
ak:
	Dh = *(*int32)(unsafe.Add(a, uint32(V)+92))
	qs = kr
	qt = qr
	qu = Dh + kr&2147483647 - 4
	goto hY
hZ:
	Dg = *(*int32)(unsafe.Add(a, uint32(cg<<2)+uint32(_consts[76])))
	kr = Dg
	qr = cg
	goto ak
hX:
	De = int32(*(*uint8)(unsafe.Add(a, uint32(qq))))
	cg = base.I32_rotl(De-38, int32(30))
	if 5 < uint32(cg) {
		f8 = cg
		goto aj
	}
	if int32(base.Ui32(int32(39))>>(uint(cg)%32))&1 != 0 {
		goto hZ
	}
	f8 = cg
	goto aj
hT:
	Dk = *(*int32)(unsafe.Add(a, uint32(ga+104)))
	kz = Dk
	goto hU
ck:
	if S != 0 {
		goto h0
	}
h1:
	Dm = *(*int32)(unsafe.Add(a, uint32(c)+192))
	gd = Dm
	ge = c + 24
	goto cl
h0:
	m.StepsLeft = b - 1
	Fn4584(m, S)
	a = m.M
	b = m.StepsLeft
	goto h1
cm:
	gf = 0
	qL = 2
	Do = m.G1
	if Do == qL {
		goto h2
	}
	gg = gf
	kB = F
	qM = gf
	qN = gf
	ck = gd
	bw = P
	kC = H
	gh = ge
	gi = U
	kD = G
	kE = qL
h3:
	DE = m.G1
	if DE == 2 {
		goto h4
	}
	dX = gf
h5:
	DL = m.G1
	if DL == 0 {
		goto h6
	}
	gj = qM
	ap = qN
h7:
	DP = m.G1
	if DP == 0 {
		goto h8
	}
	kF = gg
	a8 = gj
h9:
	DR = m.G1
	qQ = 0
	if base.B2i32(DR == qQ)|base.B2i32(dX == qQ) != 0 {
		goto ia
	}
	gl = kF
ib:
	Ek = m.G1
	if Ek == 0 {
		goto ic
	}
	gm = gl
id:
	Ep = m.G1
	if base.B2i32(Ep == 0)|base.B2i32(dX == 1) != 0 {
		goto ie
	}
	gn = gm
ig:
	Es = m.G1
	if base.B2i32(Es == 0)|base.B2i32(dX == 2) != 0 {
		goto ih
	}
ii:
	cl = gn
	cm = a8
e:
	Ev = m.G1
	if Ev == 0 {
		goto ij
	}
	kI = bw
ik:
	Ew = m.G1
	if base.B2i32(Ew == 0)|base.B2i32(dX == 3) != 0 {
		goto il
	}
im:
	Ez = m.G1
	if Ez == 0 {
		goto in
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	EL = m.G1
	if EL == 1 {
		e = Q
		f = gd
		g = U
		h = ge
		i = gc
		j = c
		k = kA
		l = ch
		n = ci
		o = F
		p = cj
		q = a3
		r = a4
		s = N
		t = S
		u = a5
		v = a6
		w = R
		x = H
		y = L
		z = a7
		A = P
		B = O
		C = ao
		D = G
		E = 15
		goto a
	}
	a9 = q1
	goto cn
h2:
	Dp = m.G2
	Dq = m.G2
	Dr = *(*int32)(unsafe.Add(a, uint32(Dq)))
	*(*int32)(unsafe.Add(a, uint32(Dp))) = Dr - 44
	Ds = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(Ds)))
	Dt = *(*int32)(unsafe.Add(a, uint32(aO)))
	Du = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	Dv = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	Dw = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	Dx = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	Dy = *(*int32)(unsafe.Add(a, uint32(aO)+24))
	Dz = *(*int32)(unsafe.Add(a, uint32(aO)+28))
	DA = *(*int32)(unsafe.Add(a, uint32(aO)+32))
	DB = *(*int32)(unsafe.Add(a, uint32(aO)+40))
	DC = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	DD = *(*int32)(unsafe.Add(a, uint32(aO)+36))
	gg = DD
	kB = Dx
	qM = DB
	qN = DA
	ck = Du
	bw = Dt
	kC = Dy
	gh = Dz
	gi = Dw
	kD = DC
	kE = Dv
	goto h3
i:
	EC = m.G2
	ED = *(*int32)(unsafe.Add(a, uint32(EC)))
	*(*int32)(unsafe.Add(a, uint32(ED))) = gs
	EE = m.G2
	EF = m.G2
	EG = *(*int32)(unsafe.Add(a, uint32(EF)))
	*(*int32)(unsafe.Add(a, uint32(EE))) = EG + 4
	EH = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(EH)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = gr
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = kD
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = kE
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = gi
	*(*int32)(unsafe.Add(a, uint32(aP)+20)) = kB
	*(*int32)(unsafe.Add(a, uint32(aP)+24)) = kC
	*(*int32)(unsafe.Add(a, uint32(aP)+28)) = gh
	*(*int32)(unsafe.Add(a, uint32(aP)+32)) = ap
	*(*int32)(unsafe.Add(a, uint32(aP)+36)) = gp
	*(*int32)(unsafe.Add(a, uint32(aP)+40)) = gq
	EI = m.G2
	EJ = m.G2
	EK = *(*int32)(unsafe.Add(a, uint32(EJ)))
	*(*int32)(unsafe.Add(a, uint32(EI))) = EK + 44
	q1 = 0
	goto al
h4:
	DF = m.G2
	DG = m.G2
	DH = *(*int32)(unsafe.Add(a, uint32(DG)))
	*(*int32)(unsafe.Add(a, uint32(DF))) = DH - 4
	DI = m.G2
	DJ = *(*int32)(unsafe.Add(a, uint32(DI)))
	DK = *(*int32)(unsafe.Add(a, uint32(DJ)))
	dX = DK
	goto h5
h6:
	DM = m.G0
	qO = DM - 48
	m.G0 = qO
	DN = *(*int32)(unsafe.Add(a, _consts[17]))
	DO = *(*int32)(unsafe.Add(a, uint32(DN+572)))
	gj = base.B2i32(DO&16 == 0)
	ap = qO
	goto h7
h8:
	if gj != 0 {
		cl = gg
		cm = gj
		goto e
	}
	DQ = *(*int32)(unsafe.Add(a, _consts[17]))
	dY = *(*int32)(unsafe.Add(a, uint32(DQ+560)))
	if ck&-3 == 0 {
		cl = gg
		cm = dY
		goto e
	}
	qP = base.B2i32(dY&-3 == 0)
	if dY&-3 == 0 {
		cl = qP
		cm = dY
		goto e
	}
	kF = qP
	a8 = dY
	goto h9
ia:
	DS = m.G1
	if DS == 2 {
		goto io
	}
	gk = a8
	kG = ck
ip:
	DZ = m.G1
	D0 = m.G1
	if D0 == 2 {
		goto iq
	}
	qS = 0
ir:
	if base.B2i32(DZ == 0)|base.B2i32(qS == 0) != 0 {
		goto is
	}
	qU = gk
it:
	D9 = m.G1
	if D9 == 0 {
		goto iu
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Ej = m.G1
	if Ej == 1 {
		gp = kF
		gq = a8
		gr = bw
		gs = 0
		goto i
	}
	gl = qX
	goto ib
io:
	DT = m.G2
	DU = m.G2
	DV = *(*int32)(unsafe.Add(a, uint32(DU)))
	*(*int32)(unsafe.Add(a, uint32(DT))) = DV - 8
	DW = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(DW)))
	DX = *(*int32)(unsafe.Add(a, uint32(qR)))
	DY = *(*int32)(unsafe.Add(a, uint32(qR)+4))
	gk = DX
	kG = DY
	goto ip
iv:
	Ea = m.G2
	Eb = *(*int32)(unsafe.Add(a, uint32(Ea)))
	*(*int32)(unsafe.Add(a, uint32(Eb))) = qT
	Ec = m.G2
	Ed = m.G2
	Ee = *(*int32)(unsafe.Add(a, uint32(Ed)))
	*(*int32)(unsafe.Add(a, uint32(Ec))) = Ee + 4
	Ef = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(Ef)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = gk
	*(*int32)(unsafe.Add(a, uint32(qW)+4)) = kG
	Eg = m.G2
	Eh = m.G2
	Ei = *(*int32)(unsafe.Add(a, uint32(Eh)))
	*(*int32)(unsafe.Add(a, uint32(Eg))) = Ei + 8
	qX = 0
	goto am
iq:
	D1 = m.G2
	D2 = m.G2
	D3 = *(*int32)(unsafe.Add(a, uint32(D2)))
	*(*int32)(unsafe.Add(a, uint32(D1))) = D3 - 4
	D4 = m.G2
	D5 = *(*int32)(unsafe.Add(a, uint32(D4)))
	D6 = *(*int32)(unsafe.Add(a, uint32(D5)))
	qS = D6
	goto ir
is:
	qT = 0
	m.StepsLeft = b - 1
	D7 = Fn4728(m, gk, kG, qT)
	a = m.M
	b = m.StepsLeft
	D8 = m.G1
	if D8 == 1 {
		goto iv
	}
	qU = D7
	goto it
iu:
	if qU != 0 {
		goto iw
	}
	qV = 0
ix:
	qX = qV
	goto am
iw:
	qV = 6
	goto ix
ic:
	if gl&-3 != 0 {
		cl = gl
		cm = a8
		goto e
	}
	El = *(*int32)(unsafe.Add(a, uint32(bw+40)))
	Em = *(*int32)(unsafe.Add(a, uint32(El+380)))
	kH = Em + gi - 2
	if kH < 0 {
		cl = kH
		cm = a8
		goto e
	}
	En = *(*int32)(unsafe.Add(a, _consts[17]))
	Eo = *(*int32)(unsafe.Add(a, uint32(En+572)))
	if Eo&8 != 0 {
		goto iy
	}
	qY = kH
iz:
	gm = qY
	goto id
iy:
	qY = 0
	goto iz
ie:
	m.StepsLeft = b - 1
	Eq = Fn8162(m, gm)
	a = m.M
	b = m.StepsLeft
	qZ = 1
	Er = m.G1
	if Er == qZ {
		gp = gm
		gq = a8
		gr = bw
		gs = qZ
		goto i
	}
	gn = Eq
	goto ig
ih:
	m.StepsLeft = b - 1
	Et = Fn4744(m, a8, ck, gn)
	a = m.M
	b = m.StepsLeft
	Eu = m.G1
	if Eu == 1 {
		gp = gn
		gq = a8
		gr = bw
		gs = 2
		goto i
	}
	goto ii
ij:
	*(*int32)(unsafe.Add(a, uint32(ap)+44)) = 18697584
	*(*int32)(unsafe.Add(a, uint32(ap)+40)) = 6
	*(*int32)(unsafe.Add(a, uint32(ap)+36)) = kB
	*(*int32)(unsafe.Add(a, uint32(ap)+32)) = kC
	*(*int32)(unsafe.Add(a, uint32(ap)+28)) = gi
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = kE
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = ck
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = kD
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = 0
	kI = ap + 8
	goto ik
il:
	m.StepsLeft = b - 1
	Ex = Fn4117(m, 3142, kI, gh)
	a = m.M
	b = m.StepsLeft
	Ey = m.G1
	if Ey == 1 {
		gp = cl
		gq = cm
		gr = kI
		gs = 3
		goto i
	}
	goto im
in:
	EA = *(*int32)(unsafe.Add(a, uint32(gh)))
	EB = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	m.G0 = ap + 48
	if EA != 0 {
		goto iA
	}
	q0 = EB
iB:
	q1 = q0
	goto al
iA:
	q0 = 0
	goto iB
co:
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if kJ != 0 {
		goto iC
	}
	q4 = kJ
	q5 = gc
iD:
	cn = c + 32
	kN = q4
	gw = q5
	goto cp
iC:
	dZ = kJ
iE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gt = *(*int32)(unsafe.Add(a, uint32(dZ+16)))
	EN = int32(*(*uint8)(unsafe.Add(a, uint32(dZ+96))))
	if EN == 1 {
		goto iF
	}
iG:
	m.StepsLeft = b - 1
	Fn4584(m, dZ)
	a = m.M
	b = m.StepsLeft
	if gt != 0 {
		dZ = gt
		goto iE
	}
	q4 = gt
	q5 = gt
	goto iD
iF:
	gu = *(*int32)(unsafe.Add(a, uint32(dZ+88)))
	EO = m.G0
	kK = EO - 16
	m.G0 = kK
	if gu == 0 {
		goto p
	}
	EP = *(*int32)(unsafe.Add(a, _consts[17]))
	if EP != 0 {
		goto iH
	}
	m.StepsLeft = b - 1
	Fn9834(m, gu)
	a = m.M
	b = m.StepsLeft
p:
	m.G0 = kK + 16
	goto iG
iH:
	q2 = *(*int32)(unsafe.Add(a, _consts[18]))
	if q2 == 0 {
		goto iI
	}
	d0 = q2
iJ:
	if d0 == 0 {
		gv = d0
		goto j
	}
	ER = *(*int32)(unsafe.Add(a, _consts[19]))
	if ER != 0 {
		gv = d0
		goto j
	}
	ES = *(*int32)(unsafe.Add(a, uint32(d0+328)))
	m.StepsLeft = b - 1
	Fn4507(m, ES, gu)
	a = m.M
	b = m.StepsLeft
	goto p
j:
	m.StepsLeft = b - 1
	ET = Fn4417(m, gv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4507(m, ET, gu)
	a = m.M
	b = m.StepsLeft
	goto p
iI:
	kL = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(kK)+12)) = kL
	kM = 0
	if kL == kM {
		gv = kM
		goto j
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(kL+28)))
	if q3 == 0 {
		gv = kM
		goto j
	}
	EQ = *(*int32)(unsafe.Add(a, uint32(q3+12)))
	d0 = EQ
	goto iJ
cq:
	kO = 0
	EV = m.G1
	if EV == 2 {
		goto iK
	}
	X = cn
	q6 = kO
	q7 = kO
iL:
	E3 = m.G1
	if E3 == 2 {
		goto iM
	}
	kQ = kO
iN:
	Fa = m.G1
	if Fa == 0 {
		goto iO
	}
	gx = q6
	gy = q7
iP:
	Fj = m.G1
	if Fj == 0 {
		goto iQ
	}
	gz = gy
iR:
	Fl = m.G1
	rb = 0
	if base.B2i32(Fl == rb)|base.B2i32(kQ == rb) != 0 {
		goto iS
	}
iT:
	rc = gz
iU:
	Fn = m.G1
	if Fn == 0 {
		goto iV
	}
	kR = gx
	kS = rc
iW:
	Fo = m.G1
	if Fo == 0 {
		goto iX
	}
	kT = X
iY:
	Fq = m.G1
	if base.B2i32(Fq == 0)|base.B2i32(kQ == 1) != 0 {
		goto iZ
	}
q:
	FB = m.G1
	if FB == 1 {
		e = Q
		f = cn
		g = U
		h = kN
		i = gw
		j = c
		k = a9
		l = ch
		n = ci
		o = F
		p = cj
		q = a3
		r = a4
		s = N
		t = S
		u = a5
		v = a6
		w = R
		x = H
		y = L
		z = a7
		A = P
		B = O
		C = ao
		D = G
		E = 16
		goto a
	}
	goto cr
iK:
	EW = m.G2
	EX = m.G2
	EY = *(*int32)(unsafe.Add(a, uint32(EX)))
	*(*int32)(unsafe.Add(a, uint32(EW))) = EY - 12
	EZ = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(EZ)))
	E0 = *(*int32)(unsafe.Add(a, uint32(kP)))
	E1 = *(*int32)(unsafe.Add(a, uint32(kP)+4))
	E2 = *(*int32)(unsafe.Add(a, uint32(kP)+8))
	X = E0
	q6 = E2
	q7 = E1
	goto iL
an:
	Fs = m.G2
	Ft = *(*int32)(unsafe.Add(a, uint32(Fs)))
	*(*int32)(unsafe.Add(a, uint32(Ft))) = ri
	Fu = m.G2
	Fv = m.G2
	Fw = *(*int32)(unsafe.Add(a, uint32(Fv)))
	*(*int32)(unsafe.Add(a, uint32(Fu))) = Fw + 4
	Fx = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(Fx)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = rf
	*(*int32)(unsafe.Add(a, uint32(kU)+4)) = rh
	*(*int32)(unsafe.Add(a, uint32(kU)+8)) = rg
	Fy = m.G2
	Fz = m.G2
	FA = *(*int32)(unsafe.Add(a, uint32(Fz)))
	*(*int32)(unsafe.Add(a, uint32(Fy))) = FA + 12
	goto q
iM:
	E4 = m.G2
	E5 = m.G2
	E6 = *(*int32)(unsafe.Add(a, uint32(E5)))
	*(*int32)(unsafe.Add(a, uint32(E4))) = E6 - 4
	E7 = m.G2
	E8 = *(*int32)(unsafe.Add(a, uint32(E7)))
	E9 = *(*int32)(unsafe.Add(a, uint32(E8)))
	kQ = E9
	goto iN
iO:
	Fb = int32(*(*uint8)(unsafe.Add(a, uint32(X+152))))
	if Fb != 1 {
		goto ao
	}
	Fc = *(*int32)(unsafe.Add(a, uint32(X+116)))
	Fd = *(*int32)(unsafe.Add(a, uint32(X+72)))
	m.StepsLeft = b - 1
	Fe = Fn9308(m, Fd)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4584(m, Fc)
	a = m.M
	b = m.StepsLeft
	Ff = int32(*(*uint8)(unsafe.Add(a, uint32(X+128))))
	if Ff != 1 {
		goto ao
	}
	Fg = *(*int32)(unsafe.Add(a, uint32(X+120)))
	m.StepsLeft = b - 1
	Fn4510(m, Fg)
	a = m.M
	b = m.StepsLeft
ao:
	q8 = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if q8 != 0 {
		goto i0
	}
i1:
	Fh = *(*int32)(unsafe.Add(a, uint32(X)))
	m.StepsLeft = b - 1
	Fn9153(m, Fh)
	a = m.M
	b = m.StepsLeft
	q9 = *(*int32)(unsafe.Add(a, uint32(X+12)))
	if q9 != 0 {
		goto i2
	}
i3:
	Fi = *(*int32)(unsafe.Add(a, uint32(X+8)))
	m.StepsLeft = b - 1
	Fn9268(m, Fi)
	a = m.M
	b = m.StepsLeft
	ra = *(*int32)(unsafe.Add(a, uint32(X+28)))
	gx = ra
	gy = base.B2i32(ra == 0)
	goto iP
i0:
	m.StepsLeft = b - 1
	Fn9337(m, q8)
	a = m.M
	b = m.StepsLeft
	goto i1
i2:
	m.StepsLeft = b - 1
	Fn9547(m, q9)
	a = m.M
	b = m.StepsLeft
	goto i3
iQ:
	if gy != 0 {
		rc = gy
		goto iU
	}
	Fk = *(*int32)(unsafe.Add(a, uint32(X+24)))
	gz = Fk
	goto iR
iS:
	m.StepsLeft = b - 1
	Fn7547(m, gz, gx)
	a = m.M
	b = m.StepsLeft
	Fm = m.G1
	if Fm == 1 {
		rf = X
		rg = gx
		rh = gz
		ri = 0
		goto an
	}
	goto iT
iV:
	rd = *(*int32)(unsafe.Add(a, uint32(X+20)))
	kR = rd
	kS = base.B2i32(rd == 0)
	goto iW
iX:
	if kS != 0 {
		goto q
	}
	Fp = *(*int32)(unsafe.Add(a, uint32(X+16)))
	kT = Fp
	goto iY
iZ:
	m.StepsLeft = b - 1
	Fn7547(m, kT, kR)
	a = m.M
	b = m.StepsLeft
	re = 1
	Fr = m.G1
	if Fr == re {
		rf = kT
		rg = kR
		rh = kS
		ri = re
		goto an
	}
	goto q
cs:
	FD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gA = FD
	goto ct
cu:
	if gA != 0 {
		kW = Q
		kX = cn
		kY = U
		gC = gA
		kZ = gw
		k0 = ch
		k1 = ci
		k2 = cj
		goto cH
	}
	d1 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = d1
	FF = *(*int32)(unsafe.Add(a, uint32(d1+28)))
	kV = *(*int32)(unsafe.Add(a, uint32(FF+12)))
	FG = int32(*(*uint8)(unsafe.Add(a, uint32(kV+22))))
	if FG&16 == 0 {
		cR = Q
		cS = cn
		cT = U
		cU = d1
		cV = kV
		bI = c
		bJ = a9
		cW = d
		cX = ch
		cY = ci
		cZ = F
		c0 = cj
		c1 = a3
		c2 = a4
		c3 = N
		c4 = S
		c5 = a5
		c6 = a6
		c7 = R
		c8 = H
		c9 = L
		da = a7
		db = P
		dc = O
		dd = ao
		de = G
		goto d
	}
	rj = d1 + 8
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	FH = *(*int32)(unsafe.Add(a, uint32(rk+12)))
	d2 = a9
	co = base.B2i32(Q == 2)
	cp = d1
	gB = rk
	cq = kV + 16
	cr = FH
	cs = rj
	goto cv
cw:
	if co != 0 {
		d3 = d2
		d4 = gB
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d2
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	goto cx
cy:
	m.StepsLeft = b - 1
	FK = Fn3034(m, 2, c)
	a = m.M
	b = m.StepsLeft
	FL = m.G1
	if FL == 1 {
		e = Q
		f = d2
		g = co
		h = cp
		i = gB
		j = c
		k = a9
		l = cq
		n = cr
		o = F
		p = cs
		q = a3
		r = a4
		s = N
		t = S
		u = a5
		v = a6
		w = R
		x = H
		y = L
		z = a7
		A = P
		B = O
		C = ao
		D = G
		E = 17
		goto a
	}
	rl = FK
	goto cz
cA:
	FN = *(*int32)(unsafe.Add(a, uint32(cs)))
	rm = FN
	goto cB
cD:
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = d3
	rn = 0
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = rn
	*(*int64)(unsafe.Add(a, uint32(c)+212)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = cr
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d4
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = cp
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 1048576
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = rn
	d5 = c + 196
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn9069(m, d5, cq, 0)
	a = m.M
	b = m.StepsLeft
	FQ = m.G1
	if FQ == 1 {
		e = d5
		f = d3
		g = co
		h = cp
		i = d4
		j = c
		k = a9
		l = cq
		n = cr
		o = F
		p = cs
		q = a3
		r = a4
		s = N
		t = S
		u = a5
		v = a6
		w = R
		x = H
		y = L
		z = a7
		A = P
		B = O
		C = ao
		D = G
		E = 18
		goto a
	}
	goto cG
cI:
	k3 = 0
	FT = m.G1
	if FT == 2 {
		goto i4
	}
	d6 = gC
	rp = k3
i5:
	F0 = m.G1
	if F0 == 2 {
		goto i6
	}
	k4 = k3
i7:
	F7 = m.G1
	if F7 == 0 {
		goto i8
	}
	d7 = rp
	rr = k3
i9:
	F9 = m.G1
	if F9 == 0 {
		goto ja
	}
jb:
	Ga = m.G1
	rs = 0
	if base.B2i32(Ga == rs)|base.B2i32(k4 == rs) != 0 {
		goto jc
	}
jd:
	Gc = m.G1
	if Gc == 0 {
		goto je
	}
jf:
	Gd = m.G1
	if Gd == 0 {
		goto jg
	}
	k5 = d7
jh:
	Gf = m.G1
	if base.B2i32(Gf == 0)|base.B2i32(k4 == 1) != 0 {
		goto ji
	}
jj:
	Gh = m.G1
	if Gh == 0 {
		goto jk
	}
jl:
	Gr = m.G1
	if Gr == 1 {
		e = kW
		f = kX
		g = kY
		h = gC
		i = kZ
		j = c
		k = a9
		l = k0
		n = k1
		o = F
		p = k2
		q = a3
		r = a4
		s = N
		t = S
		u = a5
		v = a6
		w = R
		x = H
		y = L
		z = a7
		A = P
		B = O
		C = ao
		D = G
		E = 19
		goto a
	}
	goto cJ
i4:
	FU = m.G2
	FV = m.G2
	FW = *(*int32)(unsafe.Add(a, uint32(FV)))
	*(*int32)(unsafe.Add(a, uint32(FU))) = FW - 8
	FX = m.G2
	ro = *(*int32)(unsafe.Add(a, uint32(FX)))
	FY = *(*int32)(unsafe.Add(a, uint32(ro)))
	FZ = *(*int32)(unsafe.Add(a, uint32(ro)+4))
	d6 = FY
	rp = FZ
	goto i5
ap:
	Gi = m.G2
	Gj = *(*int32)(unsafe.Add(a, uint32(Gi)))
	*(*int32)(unsafe.Add(a, uint32(Gj))) = rv
	Gk = m.G2
	Gl = m.G2
	Gm = *(*int32)(unsafe.Add(a, uint32(Gl)))
	*(*int32)(unsafe.Add(a, uint32(Gk))) = Gm + 4
	Gn = m.G2
	rw = *(*int32)(unsafe.Add(a, uint32(Gn)))
	*(*int32)(unsafe.Add(a, uint32(rw))) = d6
	*(*int32)(unsafe.Add(a, uint32(rw)+4)) = ru
	Go = m.G2
	Gp = m.G2
	Gq = *(*int32)(unsafe.Add(a, uint32(Gp)))
	*(*int32)(unsafe.Add(a, uint32(Go))) = Gq + 8
	goto jl
i6:
	F1 = m.G2
	F2 = m.G2
	F3 = *(*int32)(unsafe.Add(a, uint32(F2)))
	*(*int32)(unsafe.Add(a, uint32(F1))) = F3 - 4
	F4 = m.G2
	F5 = *(*int32)(unsafe.Add(a, uint32(F4)))
	F6 = *(*int32)(unsafe.Add(a, uint32(F5)))
	k4 = F6
	goto i7
i8:
	F8 = m.G0
	rq = F8 - 16
	m.G0 = rq
	d7 = rq
	rr = base.B2i32(4294967287 < uint32(d6-9))
	goto i9
ja:
	if rr != 0 {
		goto jf
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = d6
	goto jb
jc:
	m.StepsLeft = b - 1
	Fn3982(m, 16904625, d7)
	a = m.M
	b = m.StepsLeft
	Gb = m.G1
	if Gb == 1 {
		ru = d7
		rv = 0
		goto ap
	}
	goto jd
je:
	base.Wasm_trap_unreachable()
	for {
	}
jg:
	m.StepsLeft = b - 1
	Ge = Fn4096(m)
	a = m.M
	b = m.StepsLeft
	k5 = Ge
	goto jh
ji:
	m.StepsLeft = b - 1
	Fn4111(m, k5, d6)
	a = m.M
	b = m.StepsLeft
	rt = 1
	Gg = m.G1
	if Gg == rt {
		ru = k5
		rv = rt
		goto ap
	}
	goto jj
jk:
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	Gu = *(*int32)(unsafe.Add(a, uint32(k8+4)))
	ry = Gu + 20
	Gv = *(*int32)(unsafe.Add(a, uint32(ry)))
	Q = k6
	oV = ry
	U = k7
	dA = Gv
	oW = k9
	fu = la
	jh = lb
	bS = lc
	bT = ld
	fv = le
	bU = lf
	ji = lg
	dB = lh
	bV = li
	bW = lj
	jj = lk
	jk = ll
	jl = lm
	bX = ln
	goto bz
cN:
	Gx = *(*int32)(unsafe.Add(a, _consts[25]))
	gX = Gx
	goto cO
cP:
	m.StepsLeft = b - 1
	Fn3962(m, gX, 16861640, 0)
	a = m.M
	b = m.StepsLeft
	Gz = m.G1
	if Gz == 1 {
		e = gX
		f = gD
		g = gE
		h = gF
		i = gG
		j = c
		k = gH
		l = gI
		n = gJ
		o = F
		p = gK
		q = gL
		r = gM
		s = gN
		t = gO
		u = gP
		v = gQ
		w = gR
		x = H
		y = gS
		z = gT
		A = gU
		B = gV
		C = gW
		D = G
		E = 20
		goto a
	}
	goto cQ
cR:
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	m.StepsLeft = b - 1
	GC = Fn7203(m)
	a = m.M
	b = m.StepsLeft
	GD = m.G1
	if GD == 1 {
		e = T
		f = d8
		g = gY
		h = bx
		i = lp
		j = c
		k = lq
		l = lr
		n = ls
		o = lt
		p = lu
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = ai
		B = aj
		C = ak
		D = al
		E = 21
		goto a
	}
	av = GC
	goto cU
cV:
	gZ = bx
jm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(gZ))))
	if rz != 3 {
		goto jn
	}
	GG = *(*int32)(unsafe.Add(a, uint32(gZ+4)))
	GH = *(*int32)(unsafe.Add(a, uint32(GG+20)))
	gZ = GH
	goto jm
aq:
	GI = *(*int32)(unsafe.Add(a, _consts[17]))
	GJ = *(*int32)(unsafe.Add(a, uint32(GI+572)))
	GK = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if GK == 3 {
		goto jo
	}
	rC = bx
jp:
	rD = 1
	lw = *(*int32)(unsafe.Add(a, uint32(rC+8)))
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	ly = lx & 16
	if ly != 0 {
		lB = lx
		lC = rD
		lD = lw
		lE = ly
		goto ar
	}
	rE = lx
	rF = rD
	lz = lw
	rG = ly
jq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rH = 0
	rI = base.B2i32(rE&2 == rH)
	if rI == rH {
		goto jr
	}
	rJ = rF + 1
	GN = *(*int32)(unsafe.Add(a, uint32(lz-4)))
	lA = GN & -4
	g0 = *(*int32)(unsafe.Add(a, uint32(lA)))
	rK = base.B2i32(g0&16 == 0)
	if g0&16 == 0 {
		rE = g0
		rF = rJ
		lz = lA
		rG = rK
		goto jq
	}
	lB = g0
	lC = rJ
	lD = lA
	lE = rK
ar:
	lF = lB
	aw = lC
	lG = lD
	am = rA
	lH = lE
	bh = int32(uint32(GJ)>>4) & 1
	goto cW
js:
	rA = 0
	goto aq
jn:
	switch rz - 1 {
	case 0, 1:
		goto js
	default:
	}
	GF = *(*int32)(unsafe.Add(a, uint32(gZ+12)))
	rA = GF
	goto aq
jo:
	rB = bx
jt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	GL = *(*int32)(unsafe.Add(a, uint32(rB+4)))
	lv = *(*int32)(unsafe.Add(a, uint32(GL+20)))
	GM = int32(*(*uint8)(unsafe.Add(a, uint32(lv))))
	if GM == 3 {
		rB = lv
		goto jt
	}
	rC = lv
	goto jp
jr:
	lB = rI
	lC = 0
	lD = lz
	lE = rG
	goto ar
cX:
	if d8 != 0 {
		bz = d8
		cw = gY
		r6 = lF
		cx = lG
		cy = lH
		goto c3
	}
	lI = 0
	g1 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g1
	g2 = 2
	GP = *(*int32)(unsafe.Add(a, uint32(g1)))
	GQ = *(*int32)(unsafe.Add(a, uint32(g1+4)))
	by = GP + GQ<<(uint(g2)%32)
	g3 = *(*int32)(unsafe.Add(a, uint32(g1+8)))
	GR = base.B2i32(uint32(by) <= uint32(g3))
	if uint32(by) <= uint32(g3) {
		aq = g2
		ar = lI
		cA = g3
		bi = by
		aX = GR
		as = bh
		goto g
	}
	g4 = g3
ju:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	GS = *(*int32)(unsafe.Add(a, uint32(g4+16)))
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(GS))))
	GT = base.B2i32(rL&128 == 0)
	if rL&128 == 0 {
		goto jv
	}
	g5 = g4 + 28
	GU = base.B2i32(uint32(g5) < uint32(by))
	if uint32(g5) < uint32(by) {
		g4 = g5
		goto ju
	}
	aq = g2
	ar = lI
	cA = g5
	bi = by
	aX = GU
	as = bh
	goto g
jv:
	lJ = g2
	lK = lI
	d9 = g4
	lL = by
	lM = GT
	goto cY
cZ:
	g6 = 0
	GW = m.G1
	if GW == 2 {
		goto jw
	}
	ea = d9
	rM = g6
	rN = g6
jx:
	G7 = m.G1
	if G7 == 2 {
		goto jy
	}
	lO = g6
jz:
	He = m.G1
	if He == 0 {
		goto jA
	}
	g7 = rM
	lP = rN
jB:
	Hh = m.G1
	if Hh == 0 {
		goto jC
	}
	ct = ea
	cu = g7
	eb = lP
	rO = g6
jD:
	Hl = m.G1
	if Hl == 0 {
		goto jE
	}
	ec = cu
	rQ = rO
jF:
	Ho = m.G1
	if Ho == 0 {
		goto jG
	}
	g9 = ct
jH:
	Hp = m.G1
	rR = 0
	if base.B2i32(Hp == rR)|base.B2i32(lO == rR) != 0 {
		goto jI
	}
	lQ = ec
jJ:
	Hs = m.G1
	if Hs == 0 {
		ed = lQ
		goto as
	}
	rS = g9
	lR = lQ
jK:
	Ht = m.G1
	if base.B2i32(Ht == 0)|base.B2i32(lO == 1) != 0 {
		goto jL
	}
	rU = lR
jM:
	ed = rU
as:
	Hw = m.G1
	if Hw == 0 {
		goto jN
	}
	rV = ed
jO:
	lS = rV
jP:
	Hy = m.G1
	if Hy == 0 {
		goto jQ
	}
	rW = lS
jR:
	ha = rW
r:
	HA = m.G1
	if HA == 0 {
		goto jS
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	HK = m.G1
	if HK == 1 {
		e = T
		f = lJ
		g = lK
		h = d9
		i = aw
		j = c
		k = lL
		l = av
		n = am
		o = lM
		p = bh
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = ai
		B = aj
		C = ak
		D = al
		E = 22
		goto a
	}
	r1 = r0
	goto c0
jw:
	GX = m.G2
	GY = m.G2
	GZ = *(*int32)(unsafe.Add(a, uint32(GY)))
	*(*int32)(unsafe.Add(a, uint32(GX))) = GZ - 12
	G3 = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(G3)))
	G4 = *(*int32)(unsafe.Add(a, uint32(lN)))
	G5 = *(*int32)(unsafe.Add(a, uint32(lN)+4))
	G6 = *(*int32)(unsafe.Add(a, uint32(lN)+8))
	ea = G4
	rM = G5
	rN = G6
	goto jx
au:
	HB = m.G2
	HC = *(*int32)(unsafe.Add(a, uint32(HB)))
	*(*int32)(unsafe.Add(a, uint32(HC))) = rZ
	HD = m.G2
	HE = m.G2
	HF = *(*int32)(unsafe.Add(a, uint32(HE)))
	*(*int32)(unsafe.Add(a, uint32(HD))) = HF + 4
	HG = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(HG)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = rX
	*(*int32)(unsafe.Add(a, uint32(lT)+4)) = rY
	*(*int32)(unsafe.Add(a, uint32(lT)+8)) = eb
	HH = m.G2
	HI = m.G2
	HJ = *(*int32)(unsafe.Add(a, uint32(HI)))
	*(*int32)(unsafe.Add(a, uint32(HH))) = HJ + 12
	r0 = 0
	goto at
jy:
	G8 = m.G2
	G9 = m.G2
	Ha = *(*int32)(unsafe.Add(a, uint32(G9)))
	*(*int32)(unsafe.Add(a, uint32(G8))) = Ha - 4
	Hb = m.G2
	Hc = *(*int32)(unsafe.Add(a, uint32(Hb)))
	Hd = *(*int32)(unsafe.Add(a, uint32(Hc)))
	lO = Hd
	goto jz
jA:
	Hf = *(*int32)(unsafe.Add(a, uint32(ea+16)))
	Hg = int32(*(*uint8)(unsafe.Add(a, uint32(Hf))))
	g7 = 0
	lP = Hg & 128
	goto jB
jC:
	if lP != 0 {
		ha = g7
		goto r
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(ea+8)))
	Hi = base.B2i32(g8 == 0)
	if g8 == 0 {
		ha = g7
		goto r
	}
	Hj = *(*int32)(unsafe.Add(a, uint32(g8+4)))
	Hk = *(*int32)(unsafe.Add(a, uint32(ea)))
	ct = Hk
	cu = Hj
	eb = g8
	rO = Hi
	goto jD
jE:
	if ct != 0 {
		rP = *(*int32)(unsafe.Add(a, uint32(cu)))
		ec = rP
		rQ = base.B2i32(rP == ct)
		goto jF
	}
	Hm = int32(*(*uint8)(unsafe.Add(a, uint32(cu+84))))
	if Hm&31 == 0 {
		lS = cu
		goto jP
	}
	Hn = *(*int32)(unsafe.Add(a, uint32(cu+36)))
	ed = Hn
	goto as
jG:
	if rQ != 0 {
		rS = ct
		lR = ec
		goto jK
	}
	g9 = (ct - ec) >> 2
	goto jH
jI:
	m.StepsLeft = b - 1
	Hq = Fn5644(m, eb, g9)
	a = m.M
	b = m.StepsLeft
	Hr = m.G1
	if Hr == 1 {
		rX = g9
		rY = ec
		rZ = 0
		goto au
	}
	lQ = Hq
	goto jJ
jL:
	m.StepsLeft = b - 1
	Hu = Fn5643(m, eb, 0)
	a = m.M
	b = m.StepsLeft
	rT = 1
	Hv = m.G1
	if Hv == rT {
		rX = rS
		rY = lR
		rZ = rT
		goto au
	}
	rU = Hu
	goto jM
jN:
	if ed != 0 {
		ha = ed
		goto r
	}
	Hx = *(*int32)(unsafe.Add(a, uint32(eb+4)))
	rV = Hx
	goto jO
jQ:
	Hz = *(*int32)(unsafe.Add(a, uint32(lS+36)))
	rW = Hz
	goto jR
jS:
	r0 = ha
	goto at
c1:
	HM = *(*int32)(unsafe.Add(a, uint32(d9+8)))
	HN = *(*int32)(unsafe.Add(a, uint32(HM+4)))
	cv = *(*int32)(unsafe.Add(a, uint32(HN+28)))
	r2 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if cv == 0 {
		goto av
	}
	if cv&3 != 0 {
		goto av
	}
	if r2&31 == 5 {
		r4 = cv
		goto jT
	}
av:
	if r2&8192 != 0 {
		goto jU
	}
	HO = *(*int32)(unsafe.Add(a, uint32(cv+20)))
	r3 = HO
jV:
	HP = *(*int32)(unsafe.Add(a, uint32(r3)))
	r4 = HP
jT:
	r5 = r4
	goto c2
jU:
	r3 = cv + 12
	goto jV
c4:
	bA = r6
	goto c5
c6:
	switch bA {
	case 0:
		aq = bz
		ar = cw
		cA = bA
		bi = cx
		aX = cy
		as = bh
		goto g
	default:
	case 8:
		lV = bz
		goto da
	}
	goto c7
c8:
	m.StepsLeft = b - 1
	HT = Fn7495(m, bz)
	a = m.M
	b = m.StepsLeft
	HU = m.G1
	if HU == 1 {
		e = T
		f = bz
		g = cw
		h = bA
		i = aw
		j = c
		k = cx
		l = av
		n = am
		o = cy
		p = bh
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = ai
		B = aj
		C = ak
		D = al
		E = 23
		goto a
	}
	lU = HT
	goto c9
db:
	lW = bh
	goto dc
dd:
	ee = 0
	HY = m.G1
	if HY == 2 {
		goto jW
	}
	r7 = ee
	r8 = ee
	r9 = ee
jX:
	H6 = m.G1
	if H6 == 2 {
		goto jY
	}
	hb = ee
jZ:
	Id = m.G1
	if Id == 0 {
		goto j0
	}
	hd = r7
	he = r8
	sc = ee
	cz = r9
j1:
	Ih = m.G1
	if Ih == 0 {
		goto j2
	}
	ef = hd
j3:
	Ik = m.G1
	sd = 0
	if base.B2i32(Ik == sd)|base.B2i32(hb == sd) != 0 {
		goto j4
	}
	hg = he
j5:
	In = m.G1
	if In == 0 {
		goto j6
	}
	l4 = ef
j7:
	Ip = m.G1
	if base.B2i32(Ip == 0)|base.B2i32(hb == 1) != 0 {
		goto j8
	}
	hi = l4
j9:
	Is = m.G1
	if base.B2i32(Is == 0)|base.B2i32(hb == 2) != 0 {
		goto ka
	}
	l5 = hi
kb:
	Iv = m.G1
	if Iv == 0 {
		sg = l5
		goto kc
	}
	hj = l5
s:
	Iw = m.G1
	if Iw == 0 {
		goto kd
	}
	sf = hj
ke:
	sg = sf
kc:
	Iy = m.G1
	if Iy == 0 {
		goto kf
	}
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	II = m.G1
	if II == 1 {
		e = T
		f = lV
		g = cw
		h = bA
		i = aw
		j = c
		k = cx
		l = av
		n = am
		o = cy
		p = lW
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = ai
		B = aj
		C = ak
		D = al
		E = 24
		goto a
	}
	si = sh
	goto de
jW:
	HZ = m.G2
	H0 = m.G2
	H1 = *(*int32)(unsafe.Add(a, uint32(H0)))
	*(*int32)(unsafe.Add(a, uint32(HZ))) = H1 - 12
	H2 = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(H2)))
	H3 = *(*int32)(unsafe.Add(a, uint32(lX)))
	H4 = *(*int32)(unsafe.Add(a, uint32(lX)+4))
	H5 = *(*int32)(unsafe.Add(a, uint32(lX)+8))
	r7 = H3
	r8 = H5
	r9 = H4
	goto jX
t:
	Iz = m.G2
	IA = *(*int32)(unsafe.Add(a, uint32(Iz)))
	*(*int32)(unsafe.Add(a, uint32(IA))) = l8
	IB = m.G2
	IC = m.G2
	ID = *(*int32)(unsafe.Add(a, uint32(IC)))
	*(*int32)(unsafe.Add(a, uint32(IB))) = ID + 4
	IE = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(IE)))
	*(*int32)(unsafe.Add(a, uint32(l9))) = l6
	*(*int32)(unsafe.Add(a, uint32(l9)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(l9)+8)) = l7
	IF = m.G2
	IG = m.G2
	IH = *(*int32)(unsafe.Add(a, uint32(IG)))
	*(*int32)(unsafe.Add(a, uint32(IF))) = IH + 12
	sh = 0
	goto aw
jY:
	H7 = m.G2
	H8 = m.G2
	H9 = *(*int32)(unsafe.Add(a, uint32(H8)))
	*(*int32)(unsafe.Add(a, uint32(H7))) = H9 - 4
	Ia = m.G2
	Ib = *(*int32)(unsafe.Add(a, uint32(Ia)))
	Ic = *(*int32)(unsafe.Add(a, uint32(Ib)))
	hb = Ic
	goto jZ
j0:
	Ie = m.G0
	lY = Ie - 16
	m.G0 = lY
	hc = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(lY)+12)) = hc
	If = *(*int32)(unsafe.Add(a, uint32(hc)))
	Ig = *(*int32)(unsafe.Add(a, uint32(hc+4)))
	sa = If + Ig<<2
	sb = *(*int32)(unsafe.Add(a, uint32(hc+8)))
	hd = sb
	he = sa
	sc = base.B2i32(uint32(sa) <= uint32(sb))
	cz = lY
	goto j1
j2:
	if sc != 0 {
		hj = hd
		goto s
	}
	hf = hd
kg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ii = *(*int32)(unsafe.Add(a, uint32(hf+16)))
	Ij = int32(*(*uint8)(unsafe.Add(a, uint32(Ii))))
	if Ij&128 == 0 {
		goto kh
	}
	lZ = hf + 28
	if uint32(lZ) < uint32(he) {
		hf = lZ
		goto kg
	}
	hj = lZ
	goto s
kh:
	ef = hf
	goto j3
j4:
	m.StepsLeft = b - 1
	Il = Fn9013(m, ef)
	a = m.M
	b = m.StepsLeft
	Im = m.G1
	if Im == 1 {
		l6 = ef
		l7 = he
		l8 = 0
		goto t
	}
	hg = Il
	goto j5
j6:
	Io = *(*int32)(unsafe.Add(a, uint32(ef+8)))
	m.StepsLeft = b - 1
	hh = Fn5636(m, Io)
	a = m.M
	b = m.StepsLeft
	if hh == 2 {
		hj = hh
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = hg
	*(*int32)(unsafe.Add(a, uint32(cz))) = hh
	l4 = hh
	goto j7
j8:
	m.StepsLeft = b - 1
	Iq = Fn7418(m, 16967240, cz)
	a = m.M
	b = m.StepsLeft
	se = 1
	Ir = m.G1
	if Ir == se {
		l6 = l4
		l7 = hg
		l8 = se
		goto t
	}
	hi = Iq
	goto j9
ka:
	m.StepsLeft = b - 1
	It = Fn7495(m, hi)
	a = m.M
	b = m.StepsLeft
	Iu = m.G1
	if Iu == 1 {
		l6 = hi
		l7 = hg
		l8 = 2
		goto t
	}
	l5 = It
	goto kb
kd:
	Ix = *(*int32)(unsafe.Add(a, _consts[74]))
	sf = Ix
	goto ke
kf:
	m.G0 = cz + 16
	sh = sg
	goto aw
df:
	eg = 0
	IK = m.G1
	if IK == 2 {
		goto ki
	}
	ba = av
	ma = am
	mb = eg
	ei = eg
	sj = eg
kj:
	IU = m.G1
	if IU == 2 {
		goto kk
	}
	mc = eg
kl:
	I1 = m.G1
	if I1 != 0 {
		goto km
	}
	cB = base.B2i32(ba == 0)
kn:
	I2 = m.G1
	if I2 == 0 {
		goto ko
	}
	sm = eg
	hk = ei
	hl = cB
kp:
	I4 = m.G1
	if I4 == 0 {
		goto kq
	}
kr:
	I5 = m.G1
	so = 0
	if base.B2i32(I5 == so)|base.B2i32(mc == so) != 0 {
		goto ks
	}
kt:
	I7 = m.G1
	if I7 == 0 {
		goto ku
	}
kv:
	I8 = m.G1
	if I8 == 0 {
		goto kw
	}
	hm = hk
	hn = hl
u:
	Ja = m.G1
	if base.B2i32(Ja == 0)|base.B2i32(mc == 1) != 0 {
		goto kx
	}
ky:
	Jc = m.G1
	if Jc == 0 {
		goto kz
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Jm = m.G1
	if Jm == 1 {
		e = T
		f = aq
		g = ar
		h = cA
		i = aw
		j = c
		k = bi
		l = av
		n = am
		o = aX
		p = as
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = ai
		B = aj
		C = ak
		D = al
		E = 25
		goto a
	}
	sy = sx
	goto dg
ki:
	IL = m.G2
	IM = m.G2
	IN = *(*int32)(unsafe.Add(a, uint32(IM)))
	*(*int32)(unsafe.Add(a, uint32(IL))) = IN - 20
	IO = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(IO)))
	IP = *(*int32)(unsafe.Add(a, uint32(eh)))
	IQ = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	IR = *(*int32)(unsafe.Add(a, uint32(eh)+8))
	IS = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	IT = *(*int32)(unsafe.Add(a, uint32(eh)+16))
	ba = IP
	ma = IQ
	mb = IR
	ei = IT
	sj = IS
	goto kj
ay:
	Jd = m.G2
	Je = *(*int32)(unsafe.Add(a, uint32(Jd)))
	*(*int32)(unsafe.Add(a, uint32(Je))) = sw
	Jf = m.G2
	Jg = m.G2
	Jh = *(*int32)(unsafe.Add(a, uint32(Jg)))
	*(*int32)(unsafe.Add(a, uint32(Jf))) = Jh + 4
	Ji = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(Ji)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = ba
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = ma
	*(*int32)(unsafe.Add(a, uint32(ej)+8)) = mb
	*(*int32)(unsafe.Add(a, uint32(ej)+12)) = sv
	*(*int32)(unsafe.Add(a, uint32(ej)+16)) = su
	Jj = m.G2
	Jk = m.G2
	Jl = *(*int32)(unsafe.Add(a, uint32(Jk)))
	*(*int32)(unsafe.Add(a, uint32(Jj))) = Jl + 20
	sx = 0
	goto ax
kk:
	IV = m.G2
	IW = m.G2
	IX = *(*int32)(unsafe.Add(a, uint32(IW)))
	*(*int32)(unsafe.Add(a, uint32(IV))) = IX - 4
	IY = m.G2
	IZ = *(*int32)(unsafe.Add(a, uint32(IY)))
	I0 = *(*int32)(unsafe.Add(a, uint32(IZ)))
	mc = I0
	goto kl
km:
	cB = sj
	goto kn
ko:
	if cB != 0 {
		hm = ei
		hn = cB
		goto u
	}
	if ba&3 != 0 {
		hm = ei
		hn = cB
		goto u
	}
	I3 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if I3&31 != 12 {
		hm = ei
		hn = cB
		goto u
	}
	sk = *(*int32)(unsafe.Add(a, uint32(ba+16)))
	sl = sk & -2
	sm = sl
	hk = sk
	hl = sl
	goto kp
kq:
	md = sm
kA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if md == 18074364 {
		goto kv
	}
	sn = *(*int32)(unsafe.Add(a, uint32(md+52)))
	if sn != 0 {
		md = sn
		goto kA
	}
	goto kr
ks:
	m.StepsLeft = b - 1
	Fn3988(m, hl, 18074364)
	a = m.M
	b = m.StepsLeft
	I6 = m.G1
	if I6 == 1 {
		su = hk
		sv = hl
		sw = 0
		goto ay
	}
	goto kt
ku:
	base.Wasm_trap_unreachable()
	for {
	}
kw:
	sp = ba + 20
	if hk&1 != 0 {
		goto kB
	}
	I9 = *(*int32)(unsafe.Add(a, uint32(sp)))
	sq = I9
kC:
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(sr+236))) = ma
	if mb != 0 {
		goto kD
	}
	ss = 2
kE:
	*(*int32)(unsafe.Add(a, uint32(sr+260))) = ss
	sx = ba
	goto ax
kB:
	sq = sp
	goto kC
kD:
	ss = 0
	goto kE
kx:
	m.StepsLeft = b - 1
	Fn3989(m, ba, 16828005)
	a = m.M
	b = m.StepsLeft
	st = 1
	Jb = m.G1
	if Jb == st {
		su = hm
		sv = hn
		sw = st
		goto ay
	}
	goto ky
kz:
	base.Wasm_trap_unreachable()
	for {
	}
dh:
	Jo = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	cC = base.B2i32(Jo != 1)
	goto di
dj:
	sz = Jp
	goto dk
dl:
	Jq = m.G1
	if base.B2i32(Jq == 0)|base.B2i32(d == 26) != 0 {
		goto kF
	}
kG:
	goto dm
kF:
	ho = 0
	Jr = m.G1
	if Jr == 2 {
		goto kH
	}
	aQ = av
	ek = ho
	sA = ho
kI:
	Jz = m.G1
	if Jz == 2 {
		goto kJ
	}
	hp = ho
kK:
	JG = m.G1
	if JG != 0 {
		goto kL
	}
	cD = base.B2i32(aQ == 0)
kM:
	JH = m.G1
	if JH == 0 {
		goto kN
	}
	el = ek
	em = cD
	sD = ho
kO:
	JJ = m.G1
	if JJ == 0 {
		goto kP
	}
kQ:
	JK = m.G1
	sF = 0
	if base.B2i32(JK == sF)|base.B2i32(hp == sF) != 0 {
		goto kR
	}
kS:
	JM = m.G1
	if JM == 0 {
		goto kT
	}
kU:
	JN = m.G1
	if JN == 0 {
		goto kV
	}
	hq = aQ
kW:
	JQ = m.G1
	if base.B2i32(JQ == 0)|base.B2i32(hp == 1) != 0 {
		goto kX
	}
kY:
	JS = m.G1
	if JS == 0 {
		goto az
	}
	en = hq
	hr = el
	hs = em
v:
	JT = m.G1
	if base.B2i32(JT == 0)|base.B2i32(hp == 2) != 0 {
		goto kZ
	}
k0:
	JV = m.G1
	if JV == 0 {
		goto k1
	}
az:
	J5 = m.G1
	if J5 == 1 {
		e = T
		f = aq
		g = ar
		h = cC
		i = aw
		j = c
		k = bi
		l = av
		n = am
		o = aX
		p = as
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = ai
		B = aj
		C = ak
		D = al
		E = 26
		goto a
	}
	goto kG
kH:
	Js = m.G2
	Jt = m.G2
	Ju = *(*int32)(unsafe.Add(a, uint32(Jt)))
	*(*int32)(unsafe.Add(a, uint32(Js))) = Ju - 12
	Jv = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(Jv)))
	Jw = *(*int32)(unsafe.Add(a, uint32(me)))
	Jx = *(*int32)(unsafe.Add(a, uint32(me)+4))
	Jy = *(*int32)(unsafe.Add(a, uint32(me)+8))
	aQ = Jw
	ek = Jy
	sA = Jx
	goto kI
w:
	JW = m.G2
	JX = *(*int32)(unsafe.Add(a, uint32(JW)))
	*(*int32)(unsafe.Add(a, uint32(JX))) = mj
	JY = m.G2
	JZ = m.G2
	J0 = *(*int32)(unsafe.Add(a, uint32(JZ)))
	*(*int32)(unsafe.Add(a, uint32(JY))) = J0 + 4
	J1 = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(J1)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = mg
	*(*int32)(unsafe.Add(a, uint32(mk)+4)) = mi
	*(*int32)(unsafe.Add(a, uint32(mk)+8)) = mh
	J2 = m.G2
	J3 = m.G2
	J4 = *(*int32)(unsafe.Add(a, uint32(J3)))
	*(*int32)(unsafe.Add(a, uint32(J2))) = J4 + 12
	goto az
kJ:
	JA = m.G2
	JB = m.G2
	JC = *(*int32)(unsafe.Add(a, uint32(JB)))
	*(*int32)(unsafe.Add(a, uint32(JA))) = JC - 4
	JD = m.G2
	JE = *(*int32)(unsafe.Add(a, uint32(JD)))
	JF = *(*int32)(unsafe.Add(a, uint32(JE)))
	hp = JF
	goto kK
kL:
	cD = sA
	goto kM
kN:
	if cD != 0 {
		en = aQ
		hr = ek
		hs = cD
		goto v
	}
	if aQ&3 != 0 {
		en = aQ
		hr = ek
		hs = cD
		goto v
	}
	JI = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if JI&31 != 12 {
		en = aQ
		hr = ek
		hs = cD
		goto v
	}
	sB = *(*int32)(unsafe.Add(a, uint32(aQ+16)))
	sC = sB & -2
	el = sB
	em = sC
	sD = sC
	goto kO
kP:
	mf = sD
k2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if mf == 18074364 {
		goto kU
	}
	sE = *(*int32)(unsafe.Add(a, uint32(mf+52)))
	if sE != 0 {
		mf = sE
		goto k2
	}
	goto kQ
kR:
	m.StepsLeft = b - 1
	Fn3988(m, em, 18074364)
	a = m.M
	b = m.StepsLeft
	JL = m.G1
	if JL == 1 {
		mg = aQ
		mh = el
		mi = em
		mj = 0
		goto w
	}
	goto kS
kT:
	base.Wasm_trap_unreachable()
	for {
	}
kV:
	sG = aQ + 20
	if el&1 != 0 {
		goto k3
	}
	JO = *(*int32)(unsafe.Add(a, uint32(sG)))
	sH = JO
k4:
	JP = *(*int32)(unsafe.Add(a, uint32(sH)))
	hq = JP
	goto kW
k3:
	sH = sG
	goto k4
kX:
	m.StepsLeft = b - 1
	Fn6330(m, hq)
	a = m.M
	b = m.StepsLeft
	sI = 1
	JR = m.G1
	if JR == sI {
		mg = hq
		mh = el
		mi = em
		mj = sI
		goto w
	}
	goto kY
kZ:
	m.StepsLeft = b - 1
	Fn3989(m, en, 16828005)
	a = m.M
	b = m.StepsLeft
	JU = m.G1
	if JU == 1 {
		mg = en
		mh = hr
		mi = hs
		mj = 2
		goto w
	}
	goto k0
k1:
	base.Wasm_trap_unreachable()
	for {
	}
dn:
	m.StepsLeft = b - 1
	J7 = Fn7214(m, av, aq, T, ar)
	a = m.M
	b = m.StepsLeft
	J8 = m.G1
	if J8 == 1 {
		e = T
		f = aq
		g = ar
		h = cC
		i = aw
		j = c
		k = bi
		l = av
		n = am
		o = aX
		p = as
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = ai
		B = aj
		C = ak
		D = al
		E = 27
		goto a
	}
	cE = J7
	goto do
dp:
	ht = 0
	Ka = m.G1
	if Ka == 2 {
		goto k5
	}
	ax = cE
	sJ = ht
	cF = ht
	sK = ht
k6:
	Kj = m.G1
	if Kj == 2 {
		goto k7
	}
	ml = ht
k8:
	Kq = m.G1
	if Kq == 0 {
		goto k9
	}
	cG = sJ
	bB = sK
la:
	Kr = m.G1
	if Kr == 0 {
		goto lb
	}
	mm = cG
	eo = cF
	ep = bB
lc:
	Kt = m.G1
	if Kt == 0 {
		goto ld
	}
	mo = mm
le:
	Ku = m.G1
	sN = 0
	if base.B2i32(Ku == sN)|base.B2i32(ml == sN) != 0 {
		goto lf
	}
lg:
	Kw = m.G1
	if Kw == 0 {
		goto lh
	}
	sO = mo
li:
	Kx = m.G1
	if Kx == 0 {
		goto lj
	}
	sQ = ax
	sR = sO
lk:
	mq = sQ
	hw = sR
	mr = eo
	ms = ep
aA:
	Kz = m.G1
	if Kz == 0 {
		goto ll
	}
	eq = mq
	hx = hw
	hy = mr
	hz = ms
x:
	KA = m.G1
	if base.B2i32(KA == 0)|base.B2i32(ml == 1) != 0 {
		goto lm
	}
ln:
	KC = m.G1
	if KC == 0 {
		goto lo
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	KM = m.G1
	if KM == 1 {
		e = T
		f = aq
		g = ar
		h = cC
		i = aw
		j = c
		k = cE
		l = av
		n = am
		o = aX
		p = as
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = ai
		B = aj
		C = ak
		D = al
		E = 28
		goto a
	}
	bb = sY
	goto dq
k5:
	Kb = m.G2
	Kc = m.G2
	Kd = *(*int32)(unsafe.Add(a, uint32(Kc)))
	*(*int32)(unsafe.Add(a, uint32(Kb))) = Kd - 16
	Ke = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(Ke)))
	Kf = *(*int32)(unsafe.Add(a, uint32(hu)))
	Kg = *(*int32)(unsafe.Add(a, uint32(hu)+4))
	Kh = *(*int32)(unsafe.Add(a, uint32(hu)+8))
	Ki = *(*int32)(unsafe.Add(a, uint32(hu)+12))
	ax = Kf
	sJ = Kg
	cF = Ki
	sK = Kh
	goto k6
aC:
	KD = m.G2
	KE = *(*int32)(unsafe.Add(a, uint32(KD)))
	*(*int32)(unsafe.Add(a, uint32(KE))) = sX
	KF = m.G2
	KG = m.G2
	KH = *(*int32)(unsafe.Add(a, uint32(KG)))
	*(*int32)(unsafe.Add(a, uint32(KF))) = KH + 4
	KI = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(KI)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = sT
	*(*int32)(unsafe.Add(a, uint32(hA)+4)) = sU
	*(*int32)(unsafe.Add(a, uint32(hA)+8)) = sW
	*(*int32)(unsafe.Add(a, uint32(hA)+12)) = sV
	KJ = m.G2
	KK = m.G2
	KL = *(*int32)(unsafe.Add(a, uint32(KK)))
	*(*int32)(unsafe.Add(a, uint32(KJ))) = KL + 16
	sY = 0
	goto aB
k7:
	Kk = m.G2
	Kl = m.G2
	Km = *(*int32)(unsafe.Add(a, uint32(Kl)))
	*(*int32)(unsafe.Add(a, uint32(Kk))) = Km - 4
	Kn = m.G2
	Ko = *(*int32)(unsafe.Add(a, uint32(Kn)))
	Kp = *(*int32)(unsafe.Add(a, uint32(Ko)))
	ml = Kp
	goto k8
k9:
	cG = 0
	bB = base.B2i32(ax == 2)
	goto la
lb:
	if bB != 0 {
		mq = ax
		hw = cG
		mr = cF
		ms = bB
		goto aA
	}
	if ax == 0 {
		eq = ax
		hx = cG
		hy = cF
		hz = bB
		goto x
	}
	if ax&3 != 0 {
		eq = ax
		hx = cG
		hy = cF
		hz = bB
		goto x
	}
	Ks = *(*int32)(unsafe.Add(a, uint32(ax)))
	if Ks&31 != 12 {
		eq = ax
		hx = cG
		hy = cF
		hz = bB
		goto x
	}
	sL = *(*int32)(unsafe.Add(a, uint32(ax+16)))
	sM = sL & -2
	mm = sM
	eo = sL
	ep = sM
	goto lc
ld:
	hv = mm
lp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hv == 18074428 {
		sO = hv
		goto li
	}
	mn = *(*int32)(unsafe.Add(a, uint32(hv+52)))
	if mn != 0 {
		hv = mn
		goto lp
	}
	mo = mn
	goto le
lf:
	m.StepsLeft = b - 1
	Fn3988(m, ep, 18074428)
	a = m.M
	b = m.StepsLeft
	Kv = m.G1
	if Kv == 1 {
		sT = ax
		sU = mo
		sV = eo
		sW = ep
		sX = 0
		goto aC
	}
	goto lg
lh:
	base.Wasm_trap_unreachable()
	for {
	}
lj:
	sP = ax + 20
	mp = eo & 1
	if mp != 0 {
		mq = mp
		hw = sP
		mr = eo
		ms = ep
		goto aA
	}
	Ky = *(*int32)(unsafe.Add(a, uint32(sP)))
	sQ = mp
	sR = Ky
	goto lk
ll:
	sY = hw
	goto aB
lm:
	m.StepsLeft = b - 1
	Fn3989(m, eq, 16915162)
	a = m.M
	b = m.StepsLeft
	sS = 1
	KB = m.G1
	if KB == sS {
		sT = eq
		sU = hx
		sV = hy
		sW = hz
		sX = sS
		goto aC
	}
	goto ln
lo:
	base.Wasm_trap_unreachable()
	for {
	}
dr:
	KO = *(*int32)(unsafe.Add(a, uint32(bb+8)))
	if KO != 0 {
		mt = bb + 20
		KP = int32(*(*uint8)(unsafe.Add(a, uint32(mt))))
		KQ = KP&243 | as<<2
		*(*uint8)(unsafe.Add(a, uint32(mt))) = uint8(KQ)
		KR = *(*int32)(unsafe.Add(a, uint32(am+4)))
		KS = *(*int32)(unsafe.Add(a, uint32(KR+32)))
		er = mt
		bj = KS
		goto ds
	}
	m.StepsLeft = b - 1
	Fn5842(m, bb)
	a = m.M
	b = m.StepsLeft
	cR = T
	cS = aq
	cT = ar
	cU = bb
	cV = aw
	bI = c
	bJ = 0
	cW = d
	cX = av
	cY = am
	cZ = aX
	c0 = as
	c1 = Y
	c2 = Z
	c3 = aa
	c4 = ab
	c5 = ac
	c6 = ad
	c7 = ae
	c8 = af
	c9 = ag
	da = ah
	db = ai
	dc = aj
	dd = ak
	de = al
	goto d
dt:
	hB = 0
	sZ = 2
	KU = m.G1
	if KU == sZ {
		goto lq
	}
	hC = hB
	s0 = hB
	cH = aq
	s1 = hB
	hD = ar
	cI = cE
	mu = bj
	mv = am
	mw = aw
	mx = sZ
	df = 0
lr:
	K9 = m.G1
	if K9 == 2 {
		goto ls
	}
	bC = hB
lt:
	Lg = m.G1
	if Lg == 0 {
		goto lu
	}
	hE = s0
	cJ = s1
lv:
	Lk = m.G1
	if Lk == 0 {
		goto lw
	}
	my = hC
	aY = hE
lx:
	Lm = m.G1
	s4 = 0
	if base.B2i32(Lm == s4)|base.B2i32(bC == s4) != 0 {
		goto ly
	}
	mA = my
lz:
	LP = m.G1
	if LP == 0 {
		goto lA
	}
	mC = mA
lB:
	LQ = m.G1
	if base.B2i32(LQ == 0)|base.B2i32(bC == 1) != 0 {
		goto lC
	}
	mL = mC
lD:
	MA = m.G1
	if MA == 0 {
		goto lE
	}
	hO = mL
lF:
	ME = m.G1
	if base.B2i32(ME == 0)|base.B2i32(bC == 2) != 0 {
		goto lG
	}
	hP = hO
lH:
	MH = m.G1
	if base.B2i32(MH == 0)|base.B2i32(bC == 3) != 0 {
		goto lI
	}
	tu = aY
lJ:
	bE = hP
	bF = tu
f:
	MK = m.G1
	if MK == 0 {
		goto lK
	}
	h9 = df
lL:
	ML = m.G1
	if base.B2i32(ML == 0)|base.B2i32(bC == 4) != 0 {
		goto lM
	}
	mV = bF
lN:
	Np = m.G1
	if Np == 0 {
		goto lO
	}
	mW = mV
lP:
	Ns = m.G1
	if base.B2i32(Ns == 0)|base.B2i32(bC == 5) != 0 {
		goto lQ
	}
	tM = cI
lR:
	Nv = m.G1
	if Nv == 0 {
		goto lS
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	NF = m.G1
	if NF == 1 {
		e = T
		f = aq
		g = ar
		h = bb
		i = aw
		j = c
		k = cE
		l = er
		n = am
		o = bj
		p = as
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = ai
		B = aj
		C = ak
		D = al
		E = 29
		goto a
	}
	bH = tN
	goto du
lq:
	KV = m.G2
	KW = m.G2
	KX = *(*int32)(unsafe.Add(a, uint32(KW)))
	*(*int32)(unsafe.Add(a, uint32(KV))) = KX - 48
	KY = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(KY)))
	KZ = *(*int32)(unsafe.Add(a, uint32(aR)))
	K0 = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	K1 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	K2 = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	K3 = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	K4 = *(*int32)(unsafe.Add(a, uint32(aR)+24))
	K5 = *(*int32)(unsafe.Add(a, uint32(aR)+28))
	K6 = *(*int32)(unsafe.Add(a, uint32(aR)+36))
	Pg = *(*int64)(unsafe.Add(a, uint32(aR)+40))
	K7 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	K8 = *(*int32)(unsafe.Add(a, uint32(aR)+32))
	hC = K8
	s0 = K5
	cH = K0
	s1 = K6
	hD = K2
	cI = KZ
	mu = K7
	mv = K3
	mw = K4
	mx = K1
	df = Pg
	goto lr
c:
	Nw = m.G2
	Nx = *(*int32)(unsafe.Add(a, uint32(Nw)))
	*(*int32)(unsafe.Add(a, uint32(Nx))) = cQ
	Ny = m.G2
	Nz = m.G2
	NA = *(*int32)(unsafe.Add(a, uint32(Nz)))
	*(*int32)(unsafe.Add(a, uint32(Ny))) = NA + 4
	NB = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(NB)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = cI
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = mu
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = cH
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = mx
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = hD
	*(*int32)(unsafe.Add(a, uint32(aS)+20)) = mv
	*(*int32)(unsafe.Add(a, uint32(aS)+24)) = mw
	*(*int32)(unsafe.Add(a, uint32(aS)+28)) = cP
	*(*int32)(unsafe.Add(a, uint32(aS)+32)) = cO
	*(*int32)(unsafe.Add(a, uint32(aS)+36)) = cJ
	*(*int64)(unsafe.Add(a, uint32(aS)+40)) = dg
	NC = m.G2
	ND = m.G2
	NE = *(*int32)(unsafe.Add(a, uint32(ND)))
	*(*int32)(unsafe.Add(a, uint32(NC))) = NE + 48
	tN = 0
	goto aD
ls:
	La = m.G2
	Lb = m.G2
	Lc = *(*int32)(unsafe.Add(a, uint32(Lb)))
	*(*int32)(unsafe.Add(a, uint32(La))) = Lc - 4
	Ld = m.G2
	Le = *(*int32)(unsafe.Add(a, uint32(Ld)))
	Lf = *(*int32)(unsafe.Add(a, uint32(Le)))
	bC = Lf
	goto lt
lu:
	Lh = m.G0
	s2 = Lh - 16
	m.G0 = s2
	Li = *(*int32)(unsafe.Add(a, _consts[17]))
	Lj = *(*int32)(unsafe.Add(a, uint32(Li+572)))
	hE = base.B2i32(Lj&16 == 0)
	cJ = s2
	goto lv
lw:
	if hE != 0 {
		bE = hC
		bF = hE
		goto f
	}
	Ll = *(*int32)(unsafe.Add(a, _consts[17]))
	es = *(*int32)(unsafe.Add(a, uint32(Ll+560)))
	if cH&-3 == 0 {
		bE = hC
		bF = es
		goto f
	}
	s3 = base.B2i32(es&-3 == 0)
	if es&-3 == 0 {
		bE = s3
		bF = es
		goto f
	}
	my = s3
	aY = es
	goto lx
ly:
	Ln = m.G1
	if Ln == 2 {
		goto lT
	}
	hF = aY
	mz = cH
lU:
	Lu = m.G1
	Lv = m.G1
	if Lv == 2 {
		goto lV
	}
	s6 = 0
lW:
	if base.B2i32(Lu == 0)|base.B2i32(s6 == 0) != 0 {
		goto lX
	}
	s8 = hF
lY:
	LE = m.G1
	if LE == 0 {
		goto lZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	LO = m.G1
	if LO == 1 {
		cO = my
		cP = aY
		dg = df
		cQ = 0
		goto c
	}
	mA = tb
	goto lz
lT:
	Lo = m.G2
	Lp = m.G2
	Lq = *(*int32)(unsafe.Add(a, uint32(Lp)))
	*(*int32)(unsafe.Add(a, uint32(Lo))) = Lq - 8
	Lr = m.G2
	s5 = *(*int32)(unsafe.Add(a, uint32(Lr)))
	Ls = *(*int32)(unsafe.Add(a, uint32(s5)))
	Lt = *(*int32)(unsafe.Add(a, uint32(s5)+4))
	hF = Ls
	mz = Lt
	goto lU
l0:
	LF = m.G2
	LG = *(*int32)(unsafe.Add(a, uint32(LF)))
	*(*int32)(unsafe.Add(a, uint32(LG))) = s7
	LH = m.G2
	LI = m.G2
	LJ = *(*int32)(unsafe.Add(a, uint32(LI)))
	*(*int32)(unsafe.Add(a, uint32(LH))) = LJ + 4
	LK = m.G2
	ta = *(*int32)(unsafe.Add(a, uint32(LK)))
	*(*int32)(unsafe.Add(a, uint32(ta))) = hF
	*(*int32)(unsafe.Add(a, uint32(ta)+4)) = mz
	LL = m.G2
	LM = m.G2
	LN = *(*int32)(unsafe.Add(a, uint32(LM)))
	*(*int32)(unsafe.Add(a, uint32(LL))) = LN + 8
	tb = 0
	goto aE
lV:
	Lw = m.G2
	Lx = m.G2
	Ly = *(*int32)(unsafe.Add(a, uint32(Lx)))
	*(*int32)(unsafe.Add(a, uint32(Lw))) = Ly - 4
	Lz = m.G2
	LA = *(*int32)(unsafe.Add(a, uint32(Lz)))
	LB = *(*int32)(unsafe.Add(a, uint32(LA)))
	s6 = LB
	goto lW
lX:
	s7 = 0
	m.StepsLeft = b - 1
	LC = Fn4728(m, hF, mz, s7)
	a = m.M
	b = m.StepsLeft
	LD = m.G1
	if LD == 1 {
		goto l0
	}
	s8 = LC
	goto lY
lZ:
	if s8 != 0 {
		goto l1
	}
	s9 = 0
l2:
	tb = s9
	goto aE
l1:
	s9 = 6
	goto l2
lA:
	mB = mA & -3
	if mB != 0 {
		bE = mB
		bF = aY
		goto f
	}
	mC = mB
	goto lB
lC:
	hG = 0
	LR = m.G1
	if LR == 2 {
		goto l3
	}
	ay = cI
	tc = hG
	cK = hG
	td = hG
l4:
	L0 = m.G1
	if L0 == 2 {
		goto l5
	}
	mD = hG
l6:
	Md = m.G1
	if Md == 0 {
		goto l7
	}
	cL = tc
	bD = td
l8:
	Me = m.G1
	if Me == 0 {
		goto l9
	}
	mE = cL
	et = cK
	eu = bD
ma:
	Mg = m.G1
	if Mg == 0 {
		goto mb
	}
	mG = mE
mc:
	Mh = m.G1
	tg = 0
	if base.B2i32(Mh == tg)|base.B2i32(mD == tg) != 0 {
		goto md
	}
me:
	Mj = m.G1
	if Mj == 0 {
		goto mf
	}
	th = mG
mg:
	Mk = m.G1
	if Mk == 0 {
		goto mh
	}
	tj = ay
	tk = th
mi:
	mI = tj
	hJ = tk
	mJ = et
	mK = eu
aF:
	Mm = m.G1
	if Mm == 0 {
		goto mj
	}
	ev = mI
	hK = hJ
	hL = mJ
	hM = mK
y:
	Mn = m.G1
	if base.B2i32(Mn == 0)|base.B2i32(mD == 1) != 0 {
		goto mk
	}
ml:
	Mp = m.G1
	if Mp == 0 {
		goto mm
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	ts = 1
	Mz = m.G1
	if Mz == ts {
		cO = mC
		cP = aY
		dg = df
		cQ = ts
		goto c
	}
	mL = tr
	goto lD
l3:
	LS = m.G2
	LT = m.G2
	LU = *(*int32)(unsafe.Add(a, uint32(LT)))
	*(*int32)(unsafe.Add(a, uint32(LS))) = LU - 16
	LV = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(LV)))
	LW = *(*int32)(unsafe.Add(a, uint32(hH)))
	LX = *(*int32)(unsafe.Add(a, uint32(hH)+4))
	LY = *(*int32)(unsafe.Add(a, uint32(hH)+8))
	LZ = *(*int32)(unsafe.Add(a, uint32(hH)+12))
	ay = LW
	tc = LX
	cK = LZ
	td = LY
	goto l4
aH:
	Mq = m.G2
	Mr = *(*int32)(unsafe.Add(a, uint32(Mq)))
	*(*int32)(unsafe.Add(a, uint32(Mr))) = tq
	Ms = m.G2
	Mt = m.G2
	Mu = *(*int32)(unsafe.Add(a, uint32(Mt)))
	*(*int32)(unsafe.Add(a, uint32(Ms))) = Mu + 4
	Mv = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(Mv)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = tm
	*(*int32)(unsafe.Add(a, uint32(hN)+4)) = tn
	*(*int32)(unsafe.Add(a, uint32(hN)+8)) = tp
	*(*int32)(unsafe.Add(a, uint32(hN)+12)) = to
	Mw = m.G2
	Mx = m.G2
	My = *(*int32)(unsafe.Add(a, uint32(Mx)))
	*(*int32)(unsafe.Add(a, uint32(Mw))) = My + 16
	tr = 0
	goto aG
l5:
	L2 = m.G2
	L6 = m.G2
	L9 = *(*int32)(unsafe.Add(a, uint32(L6)))
	*(*int32)(unsafe.Add(a, uint32(L2))) = L9 - 4
	Ma = m.G2
	Mb = *(*int32)(unsafe.Add(a, uint32(Ma)))
	Mc = *(*int32)(unsafe.Add(a, uint32(Mb)))
	mD = Mc
	goto l6
l7:
	cL = 0
	bD = base.B2i32(ay == 2)
	goto l8
l9:
	if bD != 0 {
		mI = ay
		hJ = cL
		mJ = cK
		mK = bD
		goto aF
	}
	if ay == 0 {
		ev = ay
		hK = cL
		hL = cK
		hM = bD
		goto y
	}
	if ay&3 != 0 {
		ev = ay
		hK = cL
		hL = cK
		hM = bD
		goto y
	}
	Mf = *(*int32)(unsafe.Add(a, uint32(ay)))
	if Mf&31 != 12 {
		ev = ay
		hK = cL
		hL = cK
		hM = bD
		goto y
	}
	te = *(*int32)(unsafe.Add(a, uint32(ay+16)))
	tf = te & -2
	mE = tf
	et = te
	eu = tf
	goto ma
mb:
	hI = mE
mn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hI == 18074428 {
		th = hI
		goto mg
	}
	mF = *(*int32)(unsafe.Add(a, uint32(hI+52)))
	if mF != 0 {
		hI = mF
		goto mn
	}
	mG = mF
	goto mc
md:
	m.StepsLeft = b - 1
	Fn3988(m, eu, 18074428)
	a = m.M
	b = m.StepsLeft
	Mi = m.G1
	if Mi == 1 {
		tm = ay
		tn = mG
		to = et
		tp = eu
		tq = 0
		goto aH
	}
	goto me
mf:
	base.Wasm_trap_unreachable()
	for {
	}
mh:
	ti = ay + 20
	mH = et & 1
	if mH != 0 {
		mI = mH
		hJ = ti
		mJ = et
		mK = eu
		goto aF
	}
	Ml = *(*int32)(unsafe.Add(a, uint32(ti)))
	tj = mH
	tk = Ml
	goto mi
mj:
	tr = hJ
	goto aG
mk:
	m.StepsLeft = b - 1
	Fn3989(m, ev, 16915162)
	a = m.M
	b = m.StepsLeft
	tl = 1
	Mo = m.G1
	if Mo == tl {
		tm = ev
		tn = hK
		to = hL
		tp = hM
		tq = tl
		goto aH
	}
	goto ml
mm:
	base.Wasm_trap_unreachable()
	for {
	}
lE:
	MB = *(*int32)(unsafe.Add(a, uint32(mL+16)))
	mM = MB + hD - 1
	if mM < 0 {
		bE = mM
		bF = aY
		goto f
	}
	MC = *(*int32)(unsafe.Add(a, _consts[17]))
	MD = *(*int32)(unsafe.Add(a, uint32(MC+572)))
	if MD&8 != 0 {
		goto mo
	}
	tt = mM
mp:
	hO = tt
	goto lF
mo:
	tt = 0
	goto mp
lG:
	m.StepsLeft = b - 1
	MF = Fn8162(m, hO)
	a = m.M
	b = m.StepsLeft
	MG = m.G1
	if MG == 1 {
		cO = hO
		cP = aY
		dg = df
		cQ = 2
		goto c
	}
	hP = MF
	goto lH
lI:
	m.StepsLeft = b - 1
	MI = Fn4744(m, aY, cH, hP)
	a = m.M
	b = m.StepsLeft
	MJ = m.G1
	if MJ == 1 {
		cO = hP
		cP = aY
		dg = df
		cQ = 3
		goto c
	}
	tu = MI
	goto lJ
lK:
	ua = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(cJ)+8)) = ua
	h9 = ua
	goto lL
lM:
	hQ = 0
	MM = m.G1
	if MM == 2 {
		goto mq
	}
	az = cI
	tv = hQ
	cM = hQ
	tw = hQ
mr:
	MV = m.G1
	if MV == 2 {
		goto ms
	}
	mN = hQ
mt:
	M2 = m.G1
	if M2 == 0 {
		goto mu
	}
	cN = tv
	bG = tw
mv:
	M3 = m.G1
	if M3 == 0 {
		goto mw
	}
	mO = cN
	ew = cM
	ex = bG
mx:
	M5 = m.G1
	if M5 == 0 {
		goto my
	}
	mQ = mO
mz:
	M6 = m.G1
	tz = 0
	if base.B2i32(M6 == tz)|base.B2i32(mN == tz) != 0 {
		goto mA
	}
mB:
	M8 = m.G1
	if M8 == 0 {
		goto mC
	}
	tA = mQ
mD:
	M9 = m.G1
	if M9 == 0 {
		goto mE
	}
	tC = az
	tD = tA
mF:
	mS = tC
	hT = tD
	mT = ew
	mU = ex
aI:
	Nb = m.G1
	if Nb == 0 {
		goto mG
	}
	ey = mS
	hU = hT
	hV = mT
	hW = mU
z:
	Nc = m.G1
	if base.B2i32(Nc == 0)|base.B2i32(mN == 1) != 0 {
		goto mH
	}
mI:
	Ne = m.G1
	if Ne == 0 {
		goto mJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	No = m.G1
	if No == 1 {
		cO = bE
		cP = bF
		dg = h9
		cQ = 4
		goto c
	}
	mV = tK
	goto lN
mq:
	MN = m.G2
	MO = m.G2
	MP = *(*int32)(unsafe.Add(a, uint32(MO)))
	*(*int32)(unsafe.Add(a, uint32(MN))) = MP - 16
	MQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(MQ)))
	MR = *(*int32)(unsafe.Add(a, uint32(hR)))
	MS = *(*int32)(unsafe.Add(a, uint32(hR)+4))
	MT = *(*int32)(unsafe.Add(a, uint32(hR)+8))
	MU = *(*int32)(unsafe.Add(a, uint32(hR)+12))
	az = MR
	tv = MS
	cM = MU
	tw = MT
	goto mr
aK:
	Nf = m.G2
	Ng = *(*int32)(unsafe.Add(a, uint32(Nf)))
	*(*int32)(unsafe.Add(a, uint32(Ng))) = tJ
	Nh = m.G2
	Ni = m.G2
	Nj = *(*int32)(unsafe.Add(a, uint32(Ni)))
	*(*int32)(unsafe.Add(a, uint32(Nh))) = Nj + 4
	Nk = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(Nk)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = tF
	*(*int32)(unsafe.Add(a, uint32(hX)+4)) = tG
	*(*int32)(unsafe.Add(a, uint32(hX)+8)) = tI
	*(*int32)(unsafe.Add(a, uint32(hX)+12)) = tH
	Nl = m.G2
	Nm = m.G2
	Nn = *(*int32)(unsafe.Add(a, uint32(Nm)))
	*(*int32)(unsafe.Add(a, uint32(Nl))) = Nn + 16
	tK = 0
	goto aJ
ms:
	MW = m.G2
	MX = m.G2
	MY = *(*int32)(unsafe.Add(a, uint32(MX)))
	*(*int32)(unsafe.Add(a, uint32(MW))) = MY - 4
	MZ = m.G2
	M0 = *(*int32)(unsafe.Add(a, uint32(MZ)))
	M1 = *(*int32)(unsafe.Add(a, uint32(M0)))
	mN = M1
	goto mt
mu:
	cN = 0
	bG = base.B2i32(az == 2)
	goto mv
mw:
	if bG != 0 {
		mS = az
		hT = cN
		mT = cM
		mU = bG
		goto aI
	}
	if az == 0 {
		ey = az
		hU = cN
		hV = cM
		hW = bG
		goto z
	}
	if az&3 != 0 {
		ey = az
		hU = cN
		hV = cM
		hW = bG
		goto z
	}
	M4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if M4&31 != 12 {
		ey = az
		hU = cN
		hV = cM
		hW = bG
		goto z
	}
	tx = *(*int32)(unsafe.Add(a, uint32(az+16)))
	ty = tx & -2
	mO = ty
	ew = tx
	ex = ty
	goto mx
my:
	hS = mO
mK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hS == 18074428 {
		tA = hS
		goto mD
	}
	mP = *(*int32)(unsafe.Add(a, uint32(hS+52)))
	if mP != 0 {
		hS = mP
		goto mK
	}
	mQ = mP
	goto mz
mA:
	m.StepsLeft = b - 1
	Fn3988(m, ex, 18074428)
	a = m.M
	b = m.StepsLeft
	M7 = m.G1
	if M7 == 1 {
		tF = az
		tG = mQ
		tH = ew
		tI = ex
		tJ = 0
		goto aK
	}
	goto mB
mC:
	base.Wasm_trap_unreachable()
	for {
	}
mE:
	tB = az + 20
	mR = ew & 1
	if mR != 0 {
		mS = mR
		hT = tB
		mT = ew
		mU = ex
		goto aI
	}
	Na = *(*int32)(unsafe.Add(a, uint32(tB)))
	tC = mR
	tD = Na
	goto mF
mG:
	tK = hT
	goto aJ
mH:
	m.StepsLeft = b - 1
	Fn3989(m, ey, 16915162)
	a = m.M
	b = m.StepsLeft
	tE = 1
	Nd = m.G1
	if Nd == tE {
		tF = ey
		tG = hU
		tH = hV
		tI = hW
		tJ = tE
		goto aK
	}
	goto mI
mJ:
	base.Wasm_trap_unreachable()
	for {
	}
lO:
	Nq = int32(*(*uint8)(unsafe.Add(a, uint32(mV+20))))
	tL = base.I32_extend8_s(Nq<<4) >> 6
	if 0 <= tL {
		goto mL
	}
mM:
	mW = cJ + 8
	goto lP
mL:
	Nr = base.I32_wrap_i64(h9)&65023 | tL<<9
	*(*uint16)(unsafe.Add(a, uint32(cJ)+8)) = uint16(Nr)
	goto mM
lQ:
	m.StepsLeft = b - 1
	Nt = Fn5625(m, cI, mu, cH, mx, hD, mv, mw, 6, mW, 2)
	a = m.M
	b = m.StepsLeft
	Nu = m.G1
	if Nu == 1 {
		cO = bE
		cP = mW
		dg = h9
		cQ = 5
		goto c
	}
	tM = Nt
	goto lR
lS:
	m.G0 = cJ + 16
	tN = tM
	goto aD
dv:
	m.StepsLeft = b - 1
	Fn5842(m, bb)
	a = m.M
	b = m.StepsLeft
	if bH == 0 {
		goto mN
	}
	ez = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ez
	NH = *(*int32)(unsafe.Add(a, uint32(ez+28)))
	mX = *(*int32)(unsafe.Add(a, uint32(NH+12)))
	NI = int32(*(*uint8)(unsafe.Add(a, uint32(mX+22))))
	if NI&16 == 0 {
		cR = T
		cS = aq
		cT = ar
		cU = ez
		cV = mX
		bI = c
		bJ = bH
		cW = d
		cX = er
		cY = am
		cZ = bj
		c0 = as
		c1 = Y
		c2 = Z
		c3 = aa
		c4 = ab
		c5 = ac
		c6 = ad
		c7 = ae
		c8 = af
		c9 = ag
		da = ah
		db = ai
		dc = aj
		dd = ak
		de = al
		goto d
	}
	tO = ez + 8
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	NJ = *(*int32)(unsafe.Add(a, uint32(tP+12)))
	eA = bH
	eB = base.B2i32(T == 2)
	eC = ez
	hY = tP
	eD = mX + 16
	eE = NJ
	eF = tO
	goto dw
mN:
	cR = T
	cS = aq
	cT = ar
	cU = bb
	cV = aw
	bI = c
	bJ = 0
	cW = d
	cX = er
	cY = am
	cZ = bj
	c0 = as
	c1 = Y
	c2 = Z
	c3 = aa
	c4 = ab
	c5 = ac
	c6 = ad
	c7 = ae
	c8 = af
	c9 = ag
	da = ah
	db = ai
	dc = aj
	dd = ak
	de = al
	goto d
dx:
	if eB != 0 {
		tS = T
		h0 = eA
		h1 = hY
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eA
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	hZ = c + 16
	goto dy
dz:
	m.StepsLeft = b - 1
	NM = Fn3034(m, 2, hZ)
	a = m.M
	b = m.StepsLeft
	NN = m.G1
	if NN == 1 {
		e = hZ
		f = eA
		g = eB
		h = eC
		i = hY
		j = c
		k = bH
		l = eD
		n = eE
		o = bj
		p = eF
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = ai
		B = aj
		C = ak
		D = al
		E = 30
		goto a
	}
	tQ = NM
	goto dA
dB:
	NP = *(*int32)(unsafe.Add(a, uint32(eF)))
	tR = NP
	goto dC
dE:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = h0
	tT = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = tT
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = eE
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = eC
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 1048576
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = tT
	h2 = c + 32
	goto dF
dG:
	m.StepsLeft = b - 1
	Fn9069(m, h2, eD, 0)
	a = m.M
	b = m.StepsLeft
	NS = m.G1
	if NS == 1 {
		e = h2
		f = h0
		g = eB
		h = eC
		i = h1
		j = c
		k = bH
		l = eD
		n = eE
		o = bj
		p = eF
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = ai
		B = aj
		C = ak
		D = al
		E = 31
		goto a
	}
	goto dH
dI:
	m.G0 = bI + 240
	m.StepsLeft = b
	return bJ
dK:
	if eG != 0 {
		goto mO
	}
mP:
	h5 = h4 + 32
	goto dL
mO:
	m.StepsLeft = b - 1
	Fn4584(m, eG)
	a = m.M
	b = m.StepsLeft
	goto mP
dM:
	nk = 0
	NW = m.G1
	if NW == 2 {
		goto mQ
	}
	an = h5
	tV = nk
	tW = nk
mR:
	N4 = m.G1
	if N4 == 2 {
		goto mS
	}
	nm = nk
mT:
	Ob = m.G1
	if Ob == 0 {
		goto mU
	}
	h6 = tV
	h7 = tW
mV:
	Ok = m.G1
	if Ok == 0 {
		goto mW
	}
	h8 = h7
mX:
	Om = m.G1
	t0 = 0
	if base.B2i32(Om == t0)|base.B2i32(nm == t0) != 0 {
		goto mY
	}
mZ:
	t1 = h8
m0:
	Oo = m.G1
	if Oo == 0 {
		goto m1
	}
	nn = h6
	no = t1
m2:
	Op = m.G1
	if Op == 0 {
		goto m3
	}
	np = an
m4:
	Or = m.G1
	if base.B2i32(Or == 0)|base.B2i32(nm == 1) != 0 {
		goto m5
	}
A:
	OC = m.G1
	if OC == 1 {
		e = h5
		f = mY
		g = mZ
		h = h3
		i = m0
		j = h4
		k = m1
		l = m3
		n = m4
		o = m5
		p = m6
		q = m7
		r = m8
		s = m9
		t = eG
		u = na
		v = nb
		w = nc
		x = nd
		y = ne
		z = nf
		A = ng
		B = nh
		C = ni
		D = nj
		E = 32
		goto a
	}
	goto dN
mQ:
	NX = m.G2
	NY = m.G2
	NZ = *(*int32)(unsafe.Add(a, uint32(NY)))
	*(*int32)(unsafe.Add(a, uint32(NX))) = NZ - 12
	N0 = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(N0)))
	N1 = *(*int32)(unsafe.Add(a, uint32(nl)))
	N2 = *(*int32)(unsafe.Add(a, uint32(nl)+4))
	N3 = *(*int32)(unsafe.Add(a, uint32(nl)+8))
	an = N1
	tV = N3
	tW = N2
	goto mR
aL:
	Ot = m.G2
	Ou = *(*int32)(unsafe.Add(a, uint32(Ot)))
	*(*int32)(unsafe.Add(a, uint32(Ou))) = t7
	Ov = m.G2
	Ow = m.G2
	Ox = *(*int32)(unsafe.Add(a, uint32(Ow)))
	*(*int32)(unsafe.Add(a, uint32(Ov))) = Ox + 4
	Oy = m.G2
	nq = *(*int32)(unsafe.Add(a, uint32(Oy)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = t4
	*(*int32)(unsafe.Add(a, uint32(nq)+4)) = t6
	*(*int32)(unsafe.Add(a, uint32(nq)+8)) = t5
	Oz = m.G2
	OA = m.G2
	OB = *(*int32)(unsafe.Add(a, uint32(OA)))
	*(*int32)(unsafe.Add(a, uint32(Oz))) = OB + 12
	goto A
mS:
	N5 = m.G2
	N6 = m.G2
	N7 = *(*int32)(unsafe.Add(a, uint32(N6)))
	*(*int32)(unsafe.Add(a, uint32(N5))) = N7 - 4
	N8 = m.G2
	N9 = *(*int32)(unsafe.Add(a, uint32(N8)))
	Oa = *(*int32)(unsafe.Add(a, uint32(N9)))
	nm = Oa
	goto mT
mU:
	Oc = int32(*(*uint8)(unsafe.Add(a, uint32(an+152))))
	if Oc != 1 {
		goto aM
	}
	Od = *(*int32)(unsafe.Add(a, uint32(an+116)))
	Oe = *(*int32)(unsafe.Add(a, uint32(an+72)))
	m.StepsLeft = b - 1
	Of = Fn9308(m, Oe)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4584(m, Od)
	a = m.M
	b = m.StepsLeft
	Og = int32(*(*uint8)(unsafe.Add(a, uint32(an+128))))
	if Og != 1 {
		goto aM
	}
	Oh = *(*int32)(unsafe.Add(a, uint32(an+120)))
	m.StepsLeft = b - 1
	Fn4510(m, Oh)
	a = m.M
	b = m.StepsLeft
aM:
	tX = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if tX != 0 {
		goto m6
	}
m7:
	Oi = *(*int32)(unsafe.Add(a, uint32(an)))
	m.StepsLeft = b - 1
	Fn9153(m, Oi)
	a = m.M
	b = m.StepsLeft
	tY = *(*int32)(unsafe.Add(a, uint32(an+12)))
	if tY != 0 {
		goto m8
	}
m9:
	Oj = *(*int32)(unsafe.Add(a, uint32(an+8)))
	m.StepsLeft = b - 1
	Fn9268(m, Oj)
	a = m.M
	b = m.StepsLeft
	tZ = *(*int32)(unsafe.Add(a, uint32(an+28)))
	h6 = tZ
	h7 = base.B2i32(tZ == 0)
	goto mV
m6:
	m.StepsLeft = b - 1
	Fn9337(m, tX)
	a = m.M
	b = m.StepsLeft
	goto m7
m8:
	m.StepsLeft = b - 1
	Fn9547(m, tY)
	a = m.M
	b = m.StepsLeft
	goto m9
mW:
	if h7 != 0 {
		t1 = h7
		goto m0
	}
	Ol = *(*int32)(unsafe.Add(a, uint32(an+24)))
	h8 = Ol
	goto mX
mY:
	m.StepsLeft = b - 1
	Fn7547(m, h8, h6)
	a = m.M
	b = m.StepsLeft
	On = m.G1
	if On == 1 {
		t4 = an
		t5 = h6
		t6 = h8
		t7 = 0
		goto aL
	}
	goto mZ
m1:
	t2 = *(*int32)(unsafe.Add(a, uint32(an+20)))
	nn = t2
	no = base.B2i32(t2 == 0)
	goto m2
m3:
	if no != 0 {
		goto A
	}
	Oq = *(*int32)(unsafe.Add(a, uint32(an+16)))
	np = Oq
	goto m4
m5:
	m.StepsLeft = b - 1
	Fn7547(m, np, nn)
	a = m.M
	b = m.StepsLeft
	t3 = 1
	Os = m.G1
	if Os == t3 {
		t4 = np
		t5 = nn
		t6 = no
		t7 = t3
		goto aL
	}
	goto A
dO:
	OE = m.G1
	if OE == 2 {
		goto na
	}
	nr = h3
nb:
	OL = m.G1
	OM = m.G1
	if OM == 2 {
		goto nc
	}
	t8 = 0
nd:
	if base.B2i32(OL == 0)|base.B2i32(t8 == 0) != 0 {
		goto ne
	}
nf:
	OU = m.G1
	if OU == 0 {
		goto ng
	}
nh:
	O5 = m.G1
	if O5 == 1 {
		e = h5
		f = mY
		g = mZ
		h = h3
		i = m0
		j = h4
		k = m1
		l = m3
		n = m4
		o = m5
		p = m6
		q = m7
		r = m8
		s = m9
		t = eG
		u = na
		v = nb
		w = nc
		x = nd
		y = ne
		z = nf
		A = ng
		B = nh
		C = ni
		D = nj
		E = 33
		goto a
	}
	goto dP
na:
	OF = m.G2
	OG = m.G2
	OH = *(*int32)(unsafe.Add(a, uint32(OG)))
	*(*int32)(unsafe.Add(a, uint32(OF))) = OH - 4
	OI = m.G2
	OJ = *(*int32)(unsafe.Add(a, uint32(OI)))
	OK = *(*int32)(unsafe.Add(a, uint32(OJ)))
	nr = OK
	goto nb
ni:
	OV = m.G2
	OW = *(*int32)(unsafe.Add(a, uint32(OV)))
	*(*int32)(unsafe.Add(a, uint32(OW))) = 0
	OX = m.G2
	OY = m.G2
	OZ = *(*int32)(unsafe.Add(a, uint32(OY)))
	t9 = 4
	*(*int32)(unsafe.Add(a, uint32(OX))) = OZ + t9
	O0 = m.G2
	O1 = *(*int32)(unsafe.Add(a, uint32(O0)))
	*(*int32)(unsafe.Add(a, uint32(O1))) = nr
	O2 = m.G2
	O3 = m.G2
	O4 = *(*int32)(unsafe.Add(a, uint32(O3)))
	*(*int32)(unsafe.Add(a, uint32(O2))) = O4 + t9
	goto nh
nc:
	ON = m.G2
	OO = m.G2
	OP = *(*int32)(unsafe.Add(a, uint32(OO)))
	*(*int32)(unsafe.Add(a, uint32(ON))) = OP - 4
	OQ = m.G2
	OR = *(*int32)(unsafe.Add(a, uint32(OQ)))
	OS = *(*int32)(unsafe.Add(a, uint32(OR)))
	t8 = OS
	goto nd
ne:
	m.StepsLeft = b - 1
	Fn4103(m, nr, 6, 10)
	a = m.M
	b = m.StepsLeft
	OT = m.G1
	if OT == 1 {
		goto ni
	}
	goto nf
ng:
	base.Wasm_trap_unreachable()
	for {
	}
dQ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9301(m *base.Module, l0 int32) int32 {
	return l0 + 380
}
func Fn9418(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var K, mi, mj, mk, ml, mm, L, mn, mo, mp, mq, mr, ms, mt, mu, mv int32
	var mw, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, H, bH, dd, hH, hI int32
	var hJ, fl, a6, a7, fm, a8, N, O, A, B, C, D, E, F, G, mH int32
	var mI, mJ, mK, mL, mM, mN, e, mO, mP, hK, hL, mQ, mR, b, de, a9 int32
	var mS, hM, mT, mU, hN, hO, bn, bo, bp, mV, hP, hQ, mW, cg, bI, mX int32
	var ch, mY, mZ, hR, m0, fn, m1, df, dg, m2, m3, m4, fo, fp, m5, m6 int32
	var m7, m8, m9, na, bJ, nb, nc, nd, ne, nf, ng, ap, fq, fr, hS, ci int32
	var fs, nh, ni, nj, nk, nl, nm, nn, ft, no, hT, fu, cj, np, hU, fv int32
	var nq, hV, nr, ns, hW, nt, hX, nu, fw, fx, fy, fz, nv, hY, nw, nx int32
	var hZ, h0, h1, h2, h3, ny, nz, nA, nB, nC, nD, bK, nE, nF, nG, nH int32
	var h4, h5, nI, h6, nJ, h7, h8, h9, ia, ib, ic, nK, fA, id, nL, dh int32
	var di, dj, bL, bM, bN, bO, dk, bP, nM, ie, fB, nN, nO, nP, nQ, nR int32
	var ax, nS, nT, nU, nV, nW, nX, nY, nZ, n0, dl, fC, fD, fE, fF, fG int32
	var fH, fI, ig, n1, n2, n3, n4, n5, n6, n7, ih, n8, ii, bq, ij, n9 int32
	var oa, fJ, ik, il, dm, ob, im, oc, od, in, aq, oe, of, og, oh, oi int32
	var oj, ok, ol, ay, om, on, oo, io, op, bQ, oq, or, os, dn, ck, br int32
	var ot, ip, ou, ov, ow, ox, oy, fK, oz, oA, oB, do, cl, dp, oC, oD int32
	var oE, oF, oG, oH, oI, iq, oJ, oK, ir, oL, is, oM, oN, oO, oP, oQ int32
	var oR, oS, oT, oU, fL, oV, oW, oX, oY, oZ, it, o0, iu, iv, iw, o1 int32
	var fM, fN, ix, iy, iz, iA, iB, fO, fP, o2, iC, bs, dq, iD, bR, cm int32
	var cn, co, cp, af, o3, dr, o4, o5, cq, o6, iE, iF, iG, iH, fQ, o7 int32
	var o8, o9, iI, iJ, iK, pa, iL, fR, fS, iM, fT, pb, iN, pc, cr, cs int32
	var ct, ds, cu, cv, cw, dt, du, pd, iO, fU, pe, pf, pg, ph, pi, az int32
	var pj, pk, pl, pm, pn, po, pp, pq, pr, dv, fV, fW, fX, fY, fZ, f0 int32
	var f1, iP, ps, pt, pu, pv, pw, px, py, iQ, pz, iR, bt, iS, pA, pB int32
	var f2, iT, iU, dw, pC, iV, pD, pE, iW, ar, pF, pG, pH, pI, pJ, pK int32
	var pL, pM, aA, pN, pO, pP, iX, pQ, f3, pR, J, ba, f4, iY, f5, cx int32
	var bb, bc, bd, pS, iZ, dx, bS, pT, pU, pV, V, pW, dy, pX, pY, dz int32
	var pZ, bT, i0, i1, i2, i3, i4, i5, i6, dA, dB, f6, dC, p0, i7, p1 int32
	var p2, p3, i8, p4, p5, i9, p6, dD, dE, dF, dG, p7, p8, p9, ja, jb int32
	var jc, jd, dH, je, qa, jf, qb, jg, qc, f7, jh, ji, jj, jk, qd, jl int32
	var jm, dI, dJ, dK, dL, bU, bV, bW, bX, bY, bZ, qe, jn, f8, qf, qg int32
	var qh, qi, qj, aB, qk, ql, qm, qn, qo, qp, qq, qr, qs, dM, f9, ga int32
	var gb, gc, gd, ge, gf, jo, qt, qu, qv, qw, qx, qy, qz, jp, qA, jq int32
	var bu, jr, qB, qC, gg, js, jt, dN, qD, ju, qE, qF, jv, as, qG, qH int32
	var qI, qJ, qK, qL, qM, qN, aC, qO, qP, qQ, jw, qR, cy, qS, qT, qU int32
	var jx, jy, qV, jz, jA, jB, b0, cz, cA, dO, qW, qX, qY, dP, qZ, q0 int32
	var q1, ah, be, gh, bf, ai, gi, bg, gj, bh, bi, bj, bk, q2, jC, q3 int32
	var gk, cB, cC, q4, dQ, q5, q6, q7, gl, q8, q9, dR, jD, ra, jE, jF int32
	var jG, cD, jH, b1, rb, jI, jJ, jK, cE, cF, rc, rd, re, jL, jM, jN int32
	var jO, jP, jQ, jR, jS, jT, jU, jV, jW, rf, I, aD, gm, dS, gn, gp int32
	var gq, gr, R, gs, gt, gu, rg, bv, aE, S, T, U, dT, dU, bw, bl int32
	var rh, bx, ri, jX, gv, gw, rj, rk, rl, ag, rm, rn, ro, cG, rp, jY int32
	var rq, rr, rs, dV, rt, jZ, ru, j0, dW, rv, cH, dX, j1, gx, j2, cI int32
	var dY, dZ, rw, rx, ry, bm, cJ, aj, ak, rz, j3, j4, j5, j6, d0, d1 int32
	var rA, rB, j7, rC, j8, d2, d3, cK, by, b2, rD, rE, rF, b3, b4, rG int32
	var j9, rH, rI, d4, rJ, gy, d5, d6, d7, d8, d9, rK, rL, rM, ka, kb int32
	var kc, kd, gz, rN, ke, rO, ea, eb, ec, ed, rP, rQ, rR, kf, kg, kh int32
	var ki, kj, ee, ef, rS, kk, cL, cM, eg, rT, rU, rV, gA, rW, kl, km int32
	var kn, ko, kp, gB, eh, gC, gD, rX, gE, rY, kq, d, X, kr, ks, gF int32
	var cN, gG, gH, Q, cO, gI, cP, rZ, kt, r0, cQ, ei, r1, ku, kv, r2 int32
	var kw, r3, cR, b5, bz, bA, bB, r4, r5, r6, kx, r7, gJ, r8, ky, kz int32
	var kA, kB, r9, kC, kD, kE, sa, kF, kG, b6, ej, cS, cT, cU, W, Y int32
	var Z, aa, ab, ac, ad, ae, sb, gK, sc, sd, se, sf, sg, aF, sh, si int32
	var sj, sk, sl, sm, sn, so, sp, ek, gL, gM, gN, gO, gP, gQ, gR, kH int32
	var sq, sr, ss, st, su, sv, sw, kI, sx, kJ, bC, kK, sy, sz, gS, kL int32
	var kM, el, sA, kN, sB, sC, kO, at, sD, sE, sF, sG, sH, sI, sJ, sK int32
	var aG, sL, sM, sN, kP, sO, em, sP, sQ, sR, sS, kQ, kR, sT, kS, kT int32
	var sU, kU, kV, sV, kW, kX, en, cV, eo, cW, al, am, an, ao, sW, gT int32
	var sX, sY, sZ, s0, s1, aH, s2, s3, s4, s5, s6, s7, s8, s9, ta, ep int32
	var gU, gV, gW, gX, gY, gZ, g0, kY, tb, tc, td, te, tf, tg, th, kZ int32
	var ti, k0, bD, k1, tj, tk, g1, k2, k3, eq, tl, k4, tm, tn, k5, au int32
	var to, tp, tq, tr, ts, tt, tu, tv, aI, tw, tx, ty, k6, tz, aJ, tA int32
	var g2, k7, g3, cX, aK, tB, k8, k9, er, tC, tD, la, cY, tE, lb, lc int32
	var ld, le, cZ, tF, tG, tH, tI, c0, tJ, lf, tK, tL, tM, tN, lg, tO int32
	var es, et, eu, ev, tP, tQ, tR, lh, li, lj, lk, ll, ew, tS, lm, c1 int32
	var c2, ex, tT, tU, tV, g4, tW, g5, ln, lo, g6, g7, g8, g9, ha, hb int32
	var hc, hd, he, hf, hg, hh, hi, hj, tX, tY, ey, b7, tZ, lp, t0, t1 int32
	var t2, t3, t4, hk, t5, t6, t7, ez, c3, eA, t8, t9, ua, ub, uc, ud int32
	var ue, lq, uf, ug, lr, uh, ls, ui, uj, uk, ul, um, un, uo, up, uq int32
	var hl, ur, us, ut, uu, uv, lt, eB, lu, bE, bF, eC, eD, c4, eE, c5 int32
	var b8, b9, ca, cb, cc, cd, ce, cf, uw, lv, c6, c7, ux, uy, lw, uz int32
	var lx, c8, c9, da, db, eF, uA, uB, uC, eG, eH, eI, eJ, eK, uD, uE int32
	var uF, ly, lz, lA, lB, hm, uG, lC, uH, eL, eM, eN, eO, uI, uJ, uK int32
	var lD, lE, hn, ho, hp, hq, aL, hr, uL, lF, uM, lG, lH, lI, uN, hs int32
	var ht, lJ, lK, lL, lM, lN, eP, hu, eQ, lO, uO, lP, lQ, uP, lR, uQ int32
	var uR, lS, uS, lT, lU, lV, eR, eS, eT, eU, eV, eW, eX, hv, eY, hw int32
	var uT, hx, uU, uV, uW, uX, uY, aM, uZ, u0, u1, u2, u3, u4, u5, u6 int32
	var u7, eZ, hy, hz, hA, hB, hC, hD, hE, lW, u8, u9, va, vb, vc, vd int32
	var ve, lX, vf, lY, bG, lZ, vg, vh, hF, l3, l4, e0, vi, l5, vj, vk int32
	var l6, av, vl, vm, vn, vo, vp, vq, vr, vs, aN, vt, vu, vv, l7, vw int32
	var l8, aO, aP, aQ, aw, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, vx, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb int32
	var fc, fd, fe, ff, fg, fh, fi, fj, vy, l9, vz, vA, vB, vC, vD, vE int32
	var vF, ma, vG, vH, vI, vJ, vK, vL, vM, mb, vN, vO, hG, vP, mc, md int32
	var vQ, vR, vS, vT, vU, vV, vW, vX, me, vY, vZ, v0, v1, v2, v3, v4 int32
	var f, g, h, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, v5, v6, v7, v8, v9, wa, P, wb, wc, wd int32
	var we, mf, wf, wg, wh, wi, wj, wk, wl, wm, wn, wo, wp, wq, wr, ws int64
	var wt, wu, wv, ww, wx, wy, wz, wA, wB, wC, wD, wE, wF, wG, wH, mg int64
	var mh, wI, dc, wJ, wK, wL, wM, wN, wO, wP, wQ, fk, wR, wS, wT, wU int64
	var wV, wW, wX, wY, wZ, w0, w1, w2, w3, w4, w5, w6, w7, w8 int64
	_ = vQ
	K = 0
	mi = m.G1
	if mi == 2 {
		goto B
	}
	H = l0
	bH = l1
	dd = l2
	hH = K
	hI = K
	hJ = K
	fl = K
	a6 = K
	a7 = K
	fm = K
	a8 = K
	N = K
	O = K
	A = K
	B = K
	C = K
	D = K
	E = K
	F = K
	G = K
C:
	mH = m.G1
	if mH == 2 {
		goto D
	}
	e = K
E:
	mO = m.G1
	if mO == 0 {
		goto F
	}
	b = hH
	de = hI
	a9 = hJ
G:
	mS = m.G1
	hM = 0
	if base.B2i32(mS == hM)|base.B2i32(e == hM) != 0 {
		goto H
	}
I:
	mU = m.G1
	if mU == 0 {
		goto J
	}
	bn = de
	bo = fl
	bp = fm
K:
	mV = m.G1
	if mV == 0 {
		goto L
	}
	cg = bH
	bI = dd
M:
	mX = m.G1
	if mX == 0 {
		goto N
	}
	ch = cg
O:
	mY = m.G1
	if base.B2i32(mY == 0)|base.B2i32(e == 1) != 0 {
		goto P
	}
	fn = bn
Q:
	m1 = m.G1
	if m1 == 0 {
		aO = H
		aP = ch
		aQ = bI
		aw = fn
		aR = a9
		aS = bo
		aT = a6
		aU = a7
		aV = bp
		aW = a8
		aX = N
		aY = O
		aZ = A
		a0 = B
		a1 = C
		a2 = D
		a3 = E
		a4 = F
		a5 = G
		goto b
	}
	df = ch
	dg = fn
R:
	m2 = m.G1
	if base.B2i32(m2 == 0)|base.B2i32(e == 2) != 0 {
		goto S
	}
T:
	m4 = m.G1
	if m4 == 0 {
		h4 = df
		h5 = dg
		goto U
	}
	fo = df
	fp = dg
V:
	m5 = m.G1
	if base.B2i32(m5 == 0)|base.B2i32(e == 3) != 0 {
		goto W
	}
X:
	h4 = fo
	h5 = fp
U:
	nI = m.G1
	if nI == 0 {
		goto Y
	}
	dh = h4
	di = bI
	dj = h5
	bL = a9
	bM = bo
	bN = a6
	bO = a7
	dk = bp
	bP = a8
Z:
	nM = m.G1
	if base.B2i32(nM == 0)|base.B2i32(e == 4) != 0 {
		goto aa
	}
	bQ = dj
ab:
	oq = m.G1
	if oq == 0 {
		goto ac
	}
	dn = dh
	ck = di
	br = dk
ad:
	ot = m.G1
	if base.B2i32(ot == 0)|base.B2i32(e == 5) != 0 {
		goto ae
	}
af:
	oZ = m.G1
	if oZ == 0 {
		goto ag
	}
	bs = dn
	dq = ck
	iD = bQ
	bR = bL
	cm = bM
	cn = bN
	co = bO
	cp = br
	af = bP
ah:
	o3 = m.G1
	if o3 != 0 {
		goto ai
	}
	dr = base.B2i32(bR&1 == 0)
aj:
	o4 = m.G1
	if o4 == 0 {
		goto ak
	}
	cq = dr
al:
	o6 = m.G1
	if o6 == 0 {
		goto am
	}
	fQ = dq
an:
	o7 = m.G1
	if base.B2i32(o7 == 0)|base.B2i32(e == 6) != 0 {
		goto ao
	}
ap:
	o9 = m.G1
	if o9 == 0 {
		goto aq
	}
	cr = H
	cs = bs
	ct = fQ
	ds = cq
	cu = bR
	cv = cm
	cw = cn
	dt = co
	du = cp
ar:
	pd = m.G1
	if base.B2i32(pd == 0)|base.B2i32(e == 7) != 0 {
		goto as
	}
	f3 = ds
at:
	pR = m.G1
	if pR == 0 {
		aO = cr
		aP = cs
		aQ = ct
		aw = f3
		aR = cu
		aS = cv
		aT = cw
		aU = dt
		aV = du
		aW = af
		aX = N
		aY = O
		aZ = A
		a0 = B
		a1 = C
		a2 = D
		a3 = E
		a4 = F
		a5 = G
		goto b
	}
	J = cr
	ba = cs
	f4 = ct
	iY = f3
	f5 = cu
	cx = cv
	bb = cw
	bc = dt
	bd = du
au:
	pS = m.G1
	if pS == 0 {
		goto av
	}
	dx = f4
	bS = iY
aw:
	pT = m.G1
	if base.B2i32(pT == 0)|base.B2i32(e == 8) != 0 {
		goto ax
	}
	V = f5
ay:
	pW = m.G1
	if pW != 0 {
		goto az
	}
	dy = base.B2i32(V == 0)
aA:
	pX = m.G1
	if pX == 0 {
		goto aB
	}
	dz = dy
aC:
	pZ = m.G1
	if pZ == 0 {
		goto aD
	}
	dA = ba
	dB = dz
	f6 = bS
	dC = cx
aE:
	p0 = m.G1
	if dA != 0 {
		goto aF
	}
	i7 = 1
aG:
	if i7 != 0 {
		goto aH
	}
aI:
	p5 = m.G1
	if p5 == 0 {
		goto aJ
	}
	dD = dA
	dE = dB
	dF = f6
	dG = dC
aK:
	p7 = m.G1
	if base.B2i32(p7 == 0)|base.B2i32(e == 10) != 0 {
		goto aL
	}
aM:
	p9 = m.G1
	if p9 == 0 {
		goto aN
	}
	jb = dD
aO:
	jc = jb
	jd = dE
	dH = dF
	je = dG
aP:
	qa = m.G1
	if qa == 0 {
		goto aQ
	}
	dI = jc
	dJ = jd
	dK = dH
	dL = je
	bU = bb
	bV = bc
	bW = bd
	bX = af
	bY = N
	bZ = O
aR:
	qe = m.G1
	if base.B2i32(qe == 0)|base.B2i32(e == 11) != 0 {
		goto aS
	}
	cy = dK
aT:
	qS = m.G1
	if qS == 0 {
		goto aU
	}
	b0 = dI
	cz = dJ
	cA = V
	dO = dL
aV:
	qW = m.G1
	if base.B2i32(qW == 0)|base.B2i32(e == 12) != 0 {
		goto aW
	}
	dP = J
aX:
	qZ = m.G1
	if qZ == 0 {
		goto aY
	}
	ah = dP
	be = b0
	gh = cz
	bf = cy
	ai = cA
	gi = dO
	bg = bU
	gj = bV
	bh = bW
	bi = bX
	bj = bY
	bk = bZ
f:
	q2 = m.G1
	if q2 == 0 {
		goto aZ
	}
	gk = gh
	cB = gi
	cC = gj
a0:
	q4 = m.G1
	if q4 == 0 {
		goto a1
	}
	dQ = gk
a2:
	q5 = m.G1
	if base.B2i32(q5 == 0)|base.B2i32(e == 13) != 0 {
		goto a3
	}
	gl = dQ
a4:
	q8 = m.G1
	if q8 == 0 {
		goto a5
	}
	jE = gl
	jF = cB
	jG = cC
a6:
	cD = jE
	jH = jF
	b1 = jG
a7:
	rb = m.G1
	if rb == 0 {
		goto a8
	}
	cE = cD
	cF = jH
a9:
	rc = m.G1
	if base.B2i32(rc == 0)|base.B2i32(e == 14) != 0 {
		goto ba
	}
bb:
	re = m.G1
	if re == 0 {
		I = ah
		aD = be
		gm = cE
		dS = bf
		gn = ai
		gp = cF
		gq = bg
		gr = b1
		R = bh
		gs = bi
		gt = bj
		gu = bk
		goto g
	}
	jL = ah
	jM = be
	jN = cE
	jO = bf
	jP = ai
	jQ = cF
	jR = bg
	jS = b1
	jT = bh
	jU = bi
	jV = bj
	jW = bk
bc:
	rf = m.G1
	if rf == 0 {
		goto bd
	}
be:
	I = jL
	aD = jM
	gm = jN
	dS = jO
	gn = jP
	gp = jQ
	gq = jR
	gr = jS
	R = jT
	gs = jU
	gt = jV
	gu = jW
g:
	rg = m.G1
	if rg == 0 {
		goto bf
	}
	bv = gm
	aE = gp
	S = gr
	T = gs
	U = gt
bg:
	dT = dS
	dU = gn
	bw = gq
	bl = gu
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	rh = m.G1
	if rh == 0 {
		goto bh
	}
	gv = dT
	gw = dU
bi:
	rj = m.G1
	if base.B2i32(rj == 0)|base.B2i32(e == 15) != 0 {
		goto bj
	}
	ag = gv
bk:
	rm = m.G1
	if rm == 0 {
		goto bl
	}
	cG = gw
bm:
	rp = m.G1
	if cG != 0 {
		goto bn
	}
	jY = 1
bo:
	if jY == 0 {
		dW = cG
		goto h
	}
	rq = m.G1
	if base.B2i32(rq == 0)|base.B2i32(e == 16) != 0 {
		goto bp
	}
	dV = cG
bq:
	rt = m.G1
	if rt == 0 {
		goto br
	}
	j0 = dV
bs:
	dW = j0
h:
	rv = m.G1
	if rv == 0 {
		goto bt
	}
	cI = dW
	dY = bw
	dZ = bl
bu:
	rw = m.G1
	if base.B2i32(rw == 0)|base.B2i32(e == 17) != 0 {
		goto bv
	}
bw:
	ry = m.G1
	if ry == 0 {
		dT = ag
		dU = cI
		bw = dY
		bl = dZ
		goto c
	}
	bm = ag
	cJ = cI
	aj = dY
	ak = dZ
i:
	rz = m.G1
	if rz == 0 {
		goto bx
	}
	d0 = aD
	d1 = bv
by:
	rA = m.G1
	if rA == 0 {
		goto bz
	}
	d2 = d0
	d3 = d1
	cK = bm
	by = cJ
	b2 = aE
bA:
	rD = m.G1
	if base.B2i32(rD == 0)|base.B2i32(e == 18) != 0 {
		goto bB
	}
bC:
	rF = m.G1
	if rF == 0 {
		goto bD
	}
	b3 = d2
	b4 = d3
bE:
	rG = m.G1
	if base.B2i32(rG == 0)|base.B2i32(e == 19) != 0 {
		goto bF
	}
	d4 = cK
bG:
	rJ = m.G1
	if rJ == 0 {
		goto bH
	}
	d5 = b3
	d6 = b4
	d7 = d4
	d8 = by
	d9 = b2
bI:
	rK = m.G1
	if base.B2i32(rK == 0)|base.B2i32(e == 20) != 0 {
		goto bJ
	}
bK:
	rM = m.G1
	if rM == 0 {
		kh = d5
		ki = d6
		kj = d7
		ee = d8
		ef = d9
		goto bL
	}
	ka = d5
	kb = d6
	kc = d7
	kd = d8
	gz = d9
bM:
	rN = m.G1
	if rN == 0 {
		goto bN
	}
	ea = ka
	eb = kb
	ec = kc
	ed = kd
bO:
	rP = m.G1
	if base.B2i32(rP == 0)|base.B2i32(e == 21) != 0 {
		goto bP
	}
bQ:
	rR = m.G1
	if rR == 0 {
		goto bR
	}
	kg = ea
bS:
	kh = kg
	ki = eb
	kj = ec
	ee = ed
	ef = gz
bL:
	rS = m.G1
	if rS == 0 {
		goto bT
	}
	cL = kh
	cM = ki
	eg = kj
bU:
	rT = m.G1
	if base.B2i32(rT == 0)|base.B2i32(e == 22) != 0 {
		goto bV
	}
	gA = eg
bW:
	rW = m.G1
	if rW == 0 {
		goto bX
	}
	kn = I
bY:
	ko = kn
	kp = cL
	gB = cM
	eh = gA
	gC = ee
	gD = ef
bZ:
	rX = m.G1
	if rX == 0 {
		goto b0
	}
	d = ko
	X = kp
	kr = gB
	ks = eh
	gF = gC
	cN = gD
	gG = aj
	gH = S
	Q = R
	cO = T
	gI = U
	cP = ak
b1:
	rZ = m.G1
	if rZ == 0 {
		goto b2
	}
	cQ = kr
	ei = ks
b3:
	r1 = m.G1
	if r1 == 0 {
		goto b4
	}
	cR = ei
	b5 = gF
	bz = gG
	bA = gH
	bB = gI
b5:
	r4 = m.G1
	if base.B2i32(r4 == 0)|base.B2i32(e == 23) != 0 {
		goto b6
	}
b7:
	r6 = m.G1
	if r6 == 0 {
		goto b8
	}
	b6 = cQ
	ej = cR
	cS = b5
	cT = cN
	cU = cO
	W = cP
	Y = A
	Z = B
	aa = C
	ab = D
	ac = E
	ad = F
	ae = G
b9:
	sb = m.G1
	if base.B2i32(sb == 0)|base.B2i32(e == 24) != 0 {
		goto ca
	}
	em = ej
cb:
	sP = m.G1
	if base.B2i32(sP == 0)|base.B2i32(e == 25) != 0 {
		goto cc
	}
cd:
	sR = m.G1
	if sR == 0 {
		goto ce
	}
	en = b6
	cV = em
	eo = cS
	cW = cT
	al = bz
	am = bA
	an = cU
	ao = bB
cf:
	sW = m.G1
	if base.B2i32(sW == 0)|base.B2i32(e == 26) != 0 {
		goto cg
	}
	aJ = eo
ch:
	tA = m.G1
	if tA == 0 {
		goto ci
	}
	g3 = en
	cX = cV
	aK = cW
cj:
	tB = m.G1
	if tB == 0 {
		goto ck
	}
	er = g3
cl:
	tC = m.G1
	if base.B2i32(tC == 0)|base.B2i32(e == 27) != 0 {
		goto cm
	}
cn:
	la = er
	cY = cX
co:
	tE = m.G1
	if tE == 0 {
		goto cp
	}
	cZ = la
cq:
	tF = m.G1
	if base.B2i32(tF == 0)|base.B2i32(e == 28) != 0 {
		goto cr
	}
cs:
	tH = m.G1
	if tH == 0 {
		goto ct
	}
	c0 = X
cu:
	tJ = m.G1
	if c0 != 0 {
		goto cv
	}
	lf = 1
cw:
	if lf != 0 {
		goto cx
	}
cy:
	tN = m.G1
	if tN == 0 {
		goto cz
	}
	es = c0
	et = cZ
	eu = cY
	ev = aJ
cA:
	tP = m.G1
	if base.B2i32(tP == 0)|base.B2i32(e == 30) != 0 {
		goto cB
	}
cC:
	tR = m.G1
	if tR == 0 {
		goto cD
	}
	li = es
cE:
	lj = li
	lk = et
	ll = eu
	ew = ev
cF:
	tS = m.G1
	if tS == 0 {
		goto cG
	}
	c1 = lj
	c2 = lk
	ex = ll
cH:
	tT = m.G1
	if base.B2i32(tT == 0)|base.B2i32(e == 31) != 0 {
		goto cI
	}
	g4 = ex
cJ:
	tW = m.G1
	if tW == 0 {
		aO = d
		aP = c1
		aQ = c2
		aw = g4
		aR = ew
		aS = aK
		aT = al
		aU = am
		aV = Q
		aW = an
		aX = ao
		aY = W
		aZ = Y
		a0 = Z
		a1 = aa
		a2 = ab
		a3 = ac
		a4 = ad
		a5 = ae
		goto b
	}
	g5 = c1
	ln = c2
	lo = g4
	g6 = ew
	g7 = aK
	g8 = al
	g9 = am
	ha = an
	hb = ao
	hc = W
	hd = Y
	he = Z
	hf = aa
	hg = ab
	hh = ac
	hi = ad
	hj = ae
cK:
	tX = m.G1
	if tX == 0 {
		goto cL
	}
	ey = ln
	b7 = lo
cM:
	tZ = m.G1
	if base.B2i32(tZ == 0)|base.B2i32(e == 32) != 0 {
		goto cN
	}
cO:
	uv = m.G1
	if uv != 0 {
		goto cP
	}
	lt = b7
cQ:
	eB = g5
	lu = ey
	bE = b7
	bF = lt
	eC = g7
	eD = g8
	c4 = g9
	eE = ha
	c5 = hb
	b8 = hc
	b9 = hd
	ca = he
	cb = hf
	cc = hg
	cd = hh
	ce = hi
	cf = hj
cR:
	uw = m.G1
	if uw == 0 {
		goto cS
	}
	c6 = eB
	c7 = lu
cT:
	ux = m.G1
	if ux == 0 {
		goto cU
	}
	c8 = c6
	c9 = c7
	da = eC
	db = eD
	eF = eE
cV:
	uA = m.G1
	if base.B2i32(uA == 0)|base.B2i32(e == 33) != 0 {
		goto cW
	}
cX:
	uC = m.G1
	if uC == 0 {
		goto cY
	}
	eG = c8
	eH = c9
	eI = da
	eJ = db
	eK = eF
cZ:
	uD = m.G1
	if base.B2i32(uD == 0)|base.B2i32(e == 34) != 0 {
		goto c0
	}
c1:
	uF = m.G1
	if uF == 0 {
		hn = eG
		ho = eH
		hp = eI
		hq = eJ
		aL = Q
		hr = eK
		goto j
	}
	ly = eG
	lz = eH
	lA = eI
	lB = eJ
	hm = eK
c2:
	uG = m.G1
	if uG == 0 {
		goto c3
	}
	eL = ly
	eM = lz
	eN = lA
	eO = lB
c4:
	uI = m.G1
	if base.B2i32(uI == 0)|base.B2i32(e == 35) != 0 {
		goto c5
	}
c6:
	uK = m.G1
	if uK == 0 {
		goto c7
	}
	lE = eM
c8:
	hn = eL
	ho = lE
	hp = eN
	hq = eO
	aL = Q
	hr = hm
j:
	uL = m.G1
	if uL == 0 {
		goto c9
	}
	eR = d
	eS = hn
	eT = ho
	eU = bE
	eV = bF
	eW = hp
	eX = hq
	hv = c4
	eY = hr
	hw = c5
da:
	uT = m.G1
	if base.B2i32(uT == 0)|base.B2i32(e == 36) != 0 {
		goto db
	}
	l8 = eU
dc:
	aO = eR
	aP = eS
	aQ = eT
	aw = l8
	aR = eV
	aS = eW
	aT = eX
	aU = hv
	aV = aL
	aW = eY
	aX = hw
	aY = b8
	aZ = b9
	a0 = ca
	a1 = cb
	a2 = cc
	a3 = cd
	a4 = ce
	a5 = cf
b:
	vx = m.G1
	if vx == 0 {
		goto dd
	}
	e1 = aO
	e2 = aP
	e3 = aQ
	e4 = aw
	e5 = aR
	e6 = aS
	e7 = aT
	e8 = aU
	e9 = aV
	fa = aW
	fb = aX
	fc = aY
	fd = aZ
	fe = a0
	ff = a1
	fg = a2
	fh = a3
	fi = a4
	fj = a5
d:
	vy = m.G1
	if base.B2i32(vy == 0)|base.B2i32(e == 37) != 0 {
		goto de
	}
df:
	v4 = m.G1
	if v4 == 0 {
		goto dg
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml - 80
	mm = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(mm)))
	mn = *(*int32)(unsafe.Add(a, uint32(L)))
	mo = *(*int32)(unsafe.Add(a, uint32(L)+8))
	mp = *(*int32)(unsafe.Add(a, uint32(L)+12))
	mq = *(*int32)(unsafe.Add(a, uint32(L)+16))
	mr = *(*int32)(unsafe.Add(a, uint32(L)+20))
	ms = *(*int32)(unsafe.Add(a, uint32(L)+24))
	mt = *(*int32)(unsafe.Add(a, uint32(L)+28))
	mu = *(*int32)(unsafe.Add(a, uint32(L)+32))
	mv = *(*int32)(unsafe.Add(a, uint32(L)+36))
	mw = *(*int32)(unsafe.Add(a, uint32(L)+40))
	mx = *(*int32)(unsafe.Add(a, uint32(L)+44))
	my = *(*int32)(unsafe.Add(a, uint32(L)+48))
	mz = *(*int32)(unsafe.Add(a, uint32(L)+52))
	mA = *(*int32)(unsafe.Add(a, uint32(L)+56))
	mB = *(*int32)(unsafe.Add(a, uint32(L)+60))
	mC = *(*int32)(unsafe.Add(a, uint32(L)+64))
	mD = *(*int32)(unsafe.Add(a, uint32(L)+68))
	mE = *(*int32)(unsafe.Add(a, uint32(L)+72))
	mF = *(*int32)(unsafe.Add(a, uint32(L)+76))
	mG = *(*int32)(unsafe.Add(a, uint32(L)+4))
	H = mn
	bH = mG
	dd = mo
	hH = mp
	hI = mq
	hJ = mr
	fl = ms
	a6 = mt
	a7 = mu
	fm = mv
	a8 = mw
	N = mx
	O = my
	A = mz
	B = mA
	C = mB
	D = mC
	E = mD
	F = mE
	G = mF
	goto C
a:
	v5 = m.G2
	v6 = *(*int32)(unsafe.Add(a, uint32(v5)))
	*(*int32)(unsafe.Add(a, uint32(v6))) = z
	v7 = m.G2
	v8 = m.G2
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	*(*int32)(unsafe.Add(a, uint32(v7))) = v9 + 4
	wa = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(wa)))
	*(*int32)(unsafe.Add(a, uint32(P))) = f
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(P)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(P)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(P)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(P)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(P)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(P)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(P)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(P)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(P)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(P)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(P)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(P)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(P)+76)) = y
	wb = m.G2
	wc = m.G2
	wd = *(*int32)(unsafe.Add(a, uint32(wc)))
	*(*int32)(unsafe.Add(a, uint32(wb))) = wd + 80
	m.StepsLeft = c
	return 0
D:
	mI = m.G2
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = mK - 4
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	e = mN
	goto E
F:
	mP = m.G0
	hK = mP - 320
	m.G0 = hK
	hL = *(*int32)(unsafe.Add(a, uint32(H+112)))
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(hL)+8)))
	mR = *(*int32)(unsafe.Add(a, uint32(hL)))
	b = hK
	de = mR
	a9 = mQ
	goto G
H:
	m.StepsLeft = c - 1
	Fn9339(m, H)
	a = m.M
	c = m.StepsLeft
	mT = m.G1
	if mT == 1 {
		f = H
		g = bH
		h = dd
		i = de
		j = a9
		k = fl
		l = a6
		n = a7
		o = fm
		p = a8
		q = N
		r = O
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 0
		goto a
	}
	goto I
J:
	hN = *(*int32)(unsafe.Add(a, uint32(H+192)))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = hN
	hO = H + 184
	we = *(*int64)(unsafe.Add(a, uint32(hO)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = we
	bn = base.B2i32(de == 6)
	bo = hN
	bp = hO
	goto K
L:
	if bn != 0 {
		bs = bH
		dq = dd
		iD = bn
		bR = a9
		cm = bo
		cn = a6
		co = a7
		cp = bp
		af = a8
		goto ah
	}
	hP = H + 44
	if bH != 0 {
		goto dh
	}
	hQ = 2
di:
	*(*int32)(unsafe.Add(a, uint32(hP))) = hQ
	mW = *(*int32)(unsafe.Add(a, uint32(H+196)))
	cg = mW - 6
	bI = hP
	goto M
dh:
	hQ = bH
	goto di
N:
	switch cg {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 20, 35, 39, 57, 63, 65, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 87, 88, 89, 90, 91, 92, 94, 95, 96, 97, 98, 99, 100, 102, 104, 106, 107, 108, 109, 118, 122:
		df = cg
		dg = bn
		goto R
	default:
		fo = cg
		fp = bn
		goto V
	case 12, 14, 19, 21, 22, 23, 29, 30, 32, 49, 50, 52, 58, 59, 60, 113, 114, 115, 116, 119, 126, 136, 141, 143, 145, 151, 152, 156, 157, 158, 159, 160:
	}
	ch = b + 272
	goto O
P:
	m.StepsLeft = c - 1
	mZ = Fn9484(m, H, ch, 0)
	a = m.M
	c = m.StepsLeft
	hR = 1
	m0 = m.G1
	if m0 == hR {
		f = H
		g = ch
		h = bI
		i = bn
		j = a9
		k = bo
		l = a6
		n = a7
		o = bp
		p = a8
		q = N
		r = O
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = hR
		goto a
	}
	fn = mZ
	goto Q
S:
	m.StepsLeft = c - 1
	Fn9339(m, H)
	a = m.M
	c = m.StepsLeft
	m3 = m.G1
	if m3 == 1 {
		f = H
		g = df
		h = bI
		i = dg
		j = a9
		k = bo
		l = a6
		n = a7
		o = bp
		p = a8
		q = N
		r = O
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 2
		goto a
	}
	goto T
W:
	m6 = m.G1
	if m6 == 2 {
		goto dj
	}
	ap = H
	fq = K
	fr = 69
	hS = K
	ci = 124
	fs = 275
dk:
	nh = m.G1
	if nh == 2 {
		goto dl
	}
	ft = K
dm:
	no = m.G1
	if no == 0 {
		goto dn
	}
	fu = fr
	cj = hS
do:
	np = m.G1
	if np|fu == 0 {
		goto dp
	}
	fv = fu
dq:
	nq = m.G1
	hV = 0
	if base.B2i32(nq == hV)|base.B2i32(ft == hV) != 0 {
		goto dr
	}
ds:
	ns = m.G1
	if ns == 0 {
		goto e
	}
	hW = fv
dt:
	nt = m.G1
	if nt == 0 {
		goto du
	}
	fw = fq
	fx = hW
	fy = cj
	fz = ci
dv:
	nv = m.G1
	if base.B2i32(nv == 0)|base.B2i32(ft == 1) != 0 {
		goto dw
	}
dx:
	nx = m.G1
	if nx == 0 {
		goto dy
	}
e:
	nH = m.G1
	if nH == 1 {
		f = H
		g = fo
		h = bI
		i = fp
		j = a9
		k = bo
		l = a6
		n = a7
		o = bp
		p = a8
		q = N
		r = O
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 3
		goto a
	}
	goto X
dj:
	m7 = m.G2
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = m9 - 24
	na = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(na)))
	nb = *(*int32)(unsafe.Add(a, uint32(bJ)))
	nc = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	nd = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	ne = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	nf = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	ng = *(*int32)(unsafe.Add(a, uint32(bJ)+20))
	ap = nb
	fq = ng
	fr = nc
	hS = nf
	ci = nd
	fs = ne
	goto dk
k:
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = h3
	nA = m.G2
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = nC + 4
	nD = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ap
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = h0
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = h2
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = fs
	*(*int32)(unsafe.Add(a, uint32(bK)+16)) = h1
	*(*int32)(unsafe.Add(a, uint32(bK)+20)) = hZ
	nE = m.G2
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nE))) = nG + 24
	goto e
dl:
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk - 4
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	ft = nn
	goto dm
dn:
	hT = *(*int32)(unsafe.Add(a, uint32(ap+196)))
	fu = base.B2i32(hT == fr)
	cj = hT
	goto do
dp:
	hU = base.B2i32(cj != ci)
	if cj != ci {
		hW = hU
		goto dt
	}
	fv = hU
	goto dq
dr:
	m.StepsLeft = c - 1
	Fn9339(m, ap)
	a = m.M
	c = m.StepsLeft
	nr = m.G1
	if nr == 1 {
		hZ = fq
		h0 = fv
		h1 = cj
		h2 = ci
		h3 = 0
		goto k
	}
	goto ds
du:
	hX = *(*int32)(unsafe.Add(a, uint32(ap+192)))
	nu = *(*int32)(unsafe.Add(a, uint32(ap+172)))
	fw = hX - nu
	fx = hX
	fy = ap + 276
	fz = ap + 4
	goto dv
dw:
	m.StepsLeft = c - 1
	Fn9195(m, fz, fy, fw, 0, fs)
	a = m.M
	c = m.StepsLeft
	hY = 1
	nw = m.G1
	if nw == hY {
		hZ = fw
		h0 = fx
		h1 = fy
		h2 = fz
		h3 = hY
		goto k
	}
	goto dx
dy:
	*(*int32)(unsafe.Add(a, uint32(ap+184))) = 0
	*(*int32)(unsafe.Add(a, uint32(ap+188))) = fx
	goto e
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 18100168
	h6 = H + 28
	nJ = *(*int32)(unsafe.Add(a, uint32(h6)))
	h7 = nJ + 1
	*(*int32)(unsafe.Add(a, uint32(h6))) = h7
	mf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = mf
	h8 = H + 192
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = H + 188
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = h9 - ib
	ic = *(*int32)(unsafe.Add(a, uint32(H+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ib - ic
	nK = *(*int32)(unsafe.Add(a, uint32(b)+280))
	fA = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = nK - fA
	id = fA - ic
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = id
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = h9 - fA
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = id
	nL = *(*int32)(unsafe.Add(a, uint32(H)))
	wf = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = wf
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = mf
	wg = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = wg
	wh = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = wh
	wi = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = wi
	dh = h7
	di = ia
	dj = nL
	bL = h8
	bM = b + 240
	bN = b + 232
	bO = b + 216
	dk = b + 208
	bP = b + 224
	goto Z
aa:
	ie = 2
	fB = 0
	nN = m.G1
	if nN == ie {
		goto dz
	}
	dl = dj
	fC = dh
	fD = ie
	fE = bM
	fF = bN
	fG = bP
	fH = bO
	fI = dk
	ig = fB
dA:
	n1 = m.G1
	if n1 == 2 {
		goto dB
	}
	ih = fB
dC:
	n8 = m.G1
	if n8 == 0 {
		goto dD
	}
	bq = ig
	ij = fB
dE:
	n9 = m.G1
	if n9 == 0 {
		goto dF
	}
dG:
	ob = m.G1
	im = 0
	if base.B2i32(ob == im)|base.B2i32(ih == im) != 0 {
		goto dH
	}
	in = bq
dI:
	aq = in
dJ:
	oe = m.G1
	if oe == 0 {
		goto dK
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	op = m.G1
	if op == 1 {
		f = H
		g = dh
		h = di
		i = dj
		j = bL
		k = bM
		l = bN
		n = bO
		o = dk
		p = bP
		q = N
		r = O
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 4
		goto a
	}
	bQ = io
	goto ab
dz:
	nO = m.G2
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = nQ - 36
	nR = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(nR)))
	nS = *(*int32)(unsafe.Add(a, uint32(ax)))
	nT = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	nU = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	nV = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	nW = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	nX = *(*int32)(unsafe.Add(a, uint32(ax)+24))
	nY = *(*int32)(unsafe.Add(a, uint32(ax)+28))
	nZ = *(*int32)(unsafe.Add(a, uint32(ax)+32))
	n0 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	dl = nS
	fC = n0
	fD = nT
	fE = nU
	fF = nV
	fG = nW
	fH = nX
	fI = nY
	ig = nZ
	goto dA
dL:
	og = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = 0
	oi = m.G2
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(oi))) = ok + 4
	ol = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = dl
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = fC
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = fD
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = fE
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = fF
	*(*int32)(unsafe.Add(a, uint32(ay)+20)) = fG
	*(*int32)(unsafe.Add(a, uint32(ay)+24)) = fH
	*(*int32)(unsafe.Add(a, uint32(ay)+28)) = fI
	*(*int32)(unsafe.Add(a, uint32(ay)+32)) = bq
	om = m.G2
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(om))) = oo + 36
	io = 0
	goto l
dB:
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 - 4
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	ih = n7
	goto dC
dD:
	ii = *(*int32)(unsafe.Add(a, uint32(dl)))
	bq = ii
	ij = base.B2i32(ii == 0)
	goto dE
dF:
	if ij != 0 {
		goto m
	}
	oa = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	fJ = *(*int32)(unsafe.Add(a, uint32(bq+8)))
	ik = oa - fJ
	il = bq + fJ
	dm = (-12 - il) & 3
	if uint32(ik) < uint32(dm) {
		goto m
	}
	if !(uint32(ik-dm) < 48) {
		*(*int32)(unsafe.Add(a, uint32(bq+8))) = dm + fJ + 48
		aq = dm + (il + 12)
		goto dJ
	}
m:
	goto dG
dH:
	m.StepsLeft = c - 1
	oc = Fn9150(m, dl, 48, 4)
	a = m.M
	c = m.StepsLeft
	od = m.G1
	if od == 1 {
		goto dL
	}
	in = oc
	goto dI
dK:
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = fC
	*(*uint16)(unsafe.Add(a, uint32(aq)+2)) = uint16(fD)
	of = 144
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(of)
	wj = *(*int64)(unsafe.Add(a, uint32(fI)))
	*(*int64)(unsafe.Add(a, uint32(aq)+40)) = wj
	wk = *(*int64)(unsafe.Add(a, uint32(fH)))
	*(*int64)(unsafe.Add(a, uint32(aq)+32)) = wk
	wl = *(*int64)(unsafe.Add(a, uint32(fG)))
	*(*int64)(unsafe.Add(a, uint32(aq)+24)) = wl
	wm = *(*int64)(unsafe.Add(a, uint32(fF)))
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = wm
	wn = *(*int64)(unsafe.Add(a, uint32(fE)))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = wn
	io = aq
	goto l
ac:
	or = *(*int32)(unsafe.Add(a, uint32(di)))
	os = *(*int32)(unsafe.Add(a, uint32(bL)))
	dn = or
	ck = os
	br = bQ + 40
	goto ad
ae:
	ip = 0
	ou = m.G1
	if ou == 2 {
		goto dM
	}
	do = br
	cl = dn
	dp = ck
dN:
	oC = m.G1
	if oC == 2 {
		goto dO
	}
	iq = ip
dP:
	oJ = m.G1
	oK = m.G1
	if oK != 0 {
		goto dQ
	}
	ir = base.B2i32(uint32(cl) <= uint32(dp))
dR:
	if base.B2i32(oJ == 0)&ir == 0 {
		goto dS
	}
dT:
	oO = m.G1
	if oO == 0 {
		goto dU
	}
n:
	oY = m.G1
	if oY == 1 {
		f = H
		g = dn
		h = ck
		i = bQ
		j = bL
		k = bM
		l = bN
		n = bO
		o = br
		p = bP
		q = N
		r = O
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 5
		goto a
	}
	goto af
dM:
	ov = m.G2
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = ox - 12
	oy = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(oy)))
	oz = *(*int32)(unsafe.Add(a, uint32(fK)))
	oA = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	oB = *(*int32)(unsafe.Add(a, uint32(fK)+8))
	do = oz
	cl = oA
	dp = oB
	goto dN
dV:
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = 0
	oR = m.G2
	oS = m.G2
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	*(*int32)(unsafe.Add(a, uint32(oR))) = oT + 4
	oU = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = do
	*(*int32)(unsafe.Add(a, uint32(fL)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(fL)+8)) = dp
	oV = m.G2
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = oX + 12
	goto n
dO:
	oD = m.G2
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = oF - 4
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	iq = oI
	goto dP
dQ:
	ir = ip
	goto dR
dS:
	oL = m.G1
	is = 0
	if base.B2i32(oL == is)|base.B2i32(iq == is) != 0 {
		goto dW
	}
dX:
	oN = m.G1
	if oN == 0 {
		goto dY
	}
	goto dT
dW:
	m.StepsLeft = c - 1
	Fn9721(m, 16892609, 16907773, 10, 16794209)
	a = m.M
	c = m.StepsLeft
	oM = m.G1
	if oM == 1 {
		goto dV
	}
	goto dX
dY:
	base.Wasm_trap_unreachable()
	for {
	}
dU:
	*(*int32)(unsafe.Add(a, uint32(do))) = cl
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = dp - cl
	goto n
ag:
	it = *(*int32)(unsafe.Add(a, uint32(H+456)))
	if it != 0 {
		goto dZ
	}
	iv = 0
	iw = *(*int32)(unsafe.Add(a, uint32(br+4)))
	if iw == iv {
		goto d0
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(br)))
	fM = o1
	fN = iw - 1
d1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ix = int32(*(*int8)(unsafe.Add(a, uint32(fM))))
	iy = 0
	if ix < iy {
		goto d2
	}
	iz = 1
	if fN != 0 {
		fM = fM + iz
		fN = fN - iz
		goto d1
	}
d2:
	iA = base.B2i32(iy <= ix)
d3:
	if iA != 0 {
		goto d4
	}
	iB = iv
d5:
	fO = iB
o:
	fP = bQ + 2
	o2 = int32(*(*uint16)(unsafe.Add(a, uint32(fP))))
	iC = fO | o2
	*(*uint16)(unsafe.Add(a, uint32(fP))) = uint16(iC)
	aO = iC
	aP = fP
	aQ = ck
	aw = bQ
	aR = bL
	aS = bM
	aT = bN
	aU = bO
	aV = br
	aW = bP
	aX = N
	aY = O
	aZ = A
	a0 = B
	a1 = C
	a2 = D
	a3 = E
	a4 = F
	a5 = G
	goto b
dZ:
	if it == 18091984 {
		fO = 4
		goto o
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(H+336)))
	if o0 == 18091996 {
		goto d6
	}
	iu = 0
d7:
	fO = iu
	goto o
d6:
	iu = 8
	goto d7
d0:
	iA = 1
	goto d3
d4:
	iB = 16
	goto d5
ai:
	dr = iD
	goto aj
ak:
	if dr != 0 {
		d = H
		X = bs
		kr = dq
		ks = dr
		gF = bR
		cN = cm
		gG = cn
		gH = co
		Q = cp
		cO = af
		gI = N
		cP = O
		goto b1
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(H+196)))
	cq = base.B2i32(o5 != 155)
	goto al
am:
	if cq != 0 {
		J = H
		ba = bs
		f4 = dq
		iY = cq
		f5 = bR
		cx = cm
		bb = cn
		bc = co
		bd = cp
		goto au
	}
	iE = 0
	iF = base.B2i32(bs == iE)
	if iF == iE {
		goto d8
	}
	iH = iF
d9:
	fQ = iH
	goto an
d8:
	iG = H + 44
	*(*int32)(unsafe.Add(a, uint32(iG))) = bs
	iH = iG
	goto d9
ao:
	m.StepsLeft = c - 1
	Fn9339(m, H)
	a = m.M
	c = m.StepsLeft
	o8 = m.G1
	if o8 == 1 {
		f = H
		g = bs
		h = fQ
		i = cq
		j = bR
		k = cm
		l = cn
		n = co
		o = cp
		p = af
		q = N
		r = O
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 6
		goto a
	}
	goto ap
aq:
	iI = *(*int32)(unsafe.Add(a, uint32(H+188)))
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iJ
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 18100168
	iK = H + 28
	pa = *(*int32)(unsafe.Add(a, uint32(iK)))
	iL = pa + 1
	*(*int32)(unsafe.Add(a, uint32(iK))) = iL
	fR = *(*int32)(unsafe.Add(a, uint32(H+192)))
	fS = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fR - fS
	iM = *(*int32)(unsafe.Add(a, uint32(H+172)))
	fT = fS - iM
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fT
	pb = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = pb - fS
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fT
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = iJ
	iN = iI - iM
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = iN
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fR - iI
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iN
	pc = *(*int32)(unsafe.Add(a, uint32(H)))
	wo = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = wo
	wp = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = wp
	wq = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = wq
	wr = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = wr
	ws = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ws
	cr = pc
	cs = b + 40
	ct = b + 32
	ds = b + 24
	cu = iL
	cv = b + 16
	cw = b + 8
	dt = fT
	du = fR
	goto ar
as:
	iO = 2
	fU = 0
	pe = m.G1
	if pe == iO {
		goto ea
	}
	dv = cr
	fV = cu
	fW = iO
	fX = cs
	fY = ct
	fZ = ds
	f0 = cv
	f1 = cw
	iP = fU
eb:
	ps = m.G1
	if ps == 2 {
		goto ec
	}
	iQ = fU
ed:
	pz = m.G1
	if pz == 0 {
		goto ee
	}
	bt = iP
	iS = fU
ef:
	pA = m.G1
	if pA == 0 {
		goto eg
	}
eh:
	pC = m.G1
	iV = 0
	if base.B2i32(pC == iV)|base.B2i32(iQ == iV) != 0 {
		goto ei
	}
	iW = bt
ej:
	ar = iW
ek:
	pF = m.G1
	if pF == 0 {
		goto el
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	pQ = m.G1
	if pQ == 1 {
		f = cr
		g = cs
		h = ct
		i = ds
		j = cu
		k = cv
		l = cw
		n = dt
		o = du
		p = af
		q = N
		r = O
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 7
		goto a
	}
	f3 = iX
	goto at
ea:
	pf = m.G2
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(pf))) = ph - 36
	pi = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(pi)))
	pj = *(*int32)(unsafe.Add(a, uint32(az)))
	pk = *(*int32)(unsafe.Add(a, uint32(az)+8))
	pl = *(*int32)(unsafe.Add(a, uint32(az)+12))
	pm = *(*int32)(unsafe.Add(a, uint32(az)+16))
	pn = *(*int32)(unsafe.Add(a, uint32(az)+20))
	po = *(*int32)(unsafe.Add(a, uint32(az)+24))
	pp = *(*int32)(unsafe.Add(a, uint32(az)+28))
	pq = *(*int32)(unsafe.Add(a, uint32(az)+32))
	pr = *(*int32)(unsafe.Add(a, uint32(az)+4))
	dv = pj
	fV = pr
	fW = pk
	fX = pl
	fY = pm
	fZ = pn
	f0 = po
	f1 = pp
	iP = pq
	goto eb
em:
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = 0
	pJ = m.G2
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pL + 4
	pM = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = dv
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = fV
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = fW
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = fX
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = fY
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = fZ
	*(*int32)(unsafe.Add(a, uint32(aA)+24)) = f0
	*(*int32)(unsafe.Add(a, uint32(aA)+28)) = f1
	*(*int32)(unsafe.Add(a, uint32(aA)+32)) = bt
	pN = m.G2
	pO = m.G2
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	*(*int32)(unsafe.Add(a, uint32(pN))) = pP + 36
	iX = 0
	goto p
ec:
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv - 4
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	iQ = py
	goto ed
ee:
	iR = *(*int32)(unsafe.Add(a, uint32(dv)))
	bt = iR
	iS = base.B2i32(iR == 0)
	goto ef
eg:
	if iS != 0 {
		goto q
	}
	pB = *(*int32)(unsafe.Add(a, uint32(bt+4)))
	f2 = *(*int32)(unsafe.Add(a, uint32(bt+8)))
	iT = pB - f2
	iU = bt + f2
	dw = (-12 - iU) & 3
	if uint32(iT) < uint32(dw) {
		goto q
	}
	if !(uint32(iT-dw) < 48) {
		*(*int32)(unsafe.Add(a, uint32(bt+8))) = dw + f2 + 48
		ar = dw + (iU + 12)
		goto ek
	}
q:
	goto eh
ei:
	m.StepsLeft = c - 1
	pD = Fn9150(m, dv, 48, 4)
	a = m.M
	c = m.StepsLeft
	pE = m.G1
	if pE == 1 {
		goto em
	}
	iW = pD
	goto ej
el:
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = fV
	*(*uint16)(unsafe.Add(a, uint32(ar)+2)) = uint16(fW)
	pG = 144
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(pG)
	wt = *(*int64)(unsafe.Add(a, uint32(f1)))
	*(*int64)(unsafe.Add(a, uint32(ar)+40)) = wt
	wu = *(*int64)(unsafe.Add(a, uint32(f0)))
	*(*int64)(unsafe.Add(a, uint32(ar)+32)) = wu
	wv = *(*int64)(unsafe.Add(a, uint32(fZ)))
	*(*int64)(unsafe.Add(a, uint32(ar)+24)) = wv
	ww = *(*int64)(unsafe.Add(a, uint32(fY)))
	*(*int64)(unsafe.Add(a, uint32(ar)+16)) = ww
	wx = *(*int64)(unsafe.Add(a, uint32(fX)))
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = wx
	iX = ar
	goto p
av:
	iZ = f4 + 1
	dx = iZ & 65535
	bS = iZ
	goto aw
ax:
	m.StepsLeft = c - 1
	pU = Fn9415(m, J, dx)
	a = m.M
	c = m.StepsLeft
	pV = m.G1
	if pV == 1 {
		f = J
		g = ba
		h = dx
		i = bS
		j = f5
		k = cx
		l = bb
		n = bc
		o = bd
		p = af
		q = N
		r = O
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 8
		goto a
	}
	V = pU
	goto ay
az:
	dy = dx
	goto aA
aB:
	if dy != 0 {
		jL = J
		jM = ba
		jN = dy
		jO = bS
		jP = V
		jQ = cx
		jR = bb
		jS = bc
		jT = bd
		jU = af
		jV = N
		jW = O
		goto bc
	}
	pY = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	dz = base.B2i32(pY != 142)
	goto aC
aD:
	if dz != 0 {
		ah = J
		be = ba
		gh = dz
		bf = bS
		ai = V
		gi = cx
		bg = bb
		gj = bc
		bh = bd
		bi = af
		bj = N
		bk = O
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(J+196)))
	i0 = base.B2i32(bT == 155)
	if i0 == 0 {
		goto en
	}
	i2 = i0
eo:
	i3 = 0
	i4 = base.B2i32(ba == i3)
	if i4 == i3 {
		goto ep
	}
	i6 = i4
eq:
	dA = base.B2i32(bT != 155)
	dB = bT
	f6 = i6
	dC = i2
	goto aE
en:
	i1 = base.B2i32(bT != 1)
	if bT != 1 {
		ah = J
		be = ba
		gh = bT
		bf = bS
		ai = V
		gi = i1
		bg = bb
		gj = bc
		bh = bd
		bi = af
		bj = N
		bk = O
		goto f
	}
	i2 = i1
	goto eo
ep:
	i5 = J + 44
	*(*int32)(unsafe.Add(a, uint32(i5))) = ba
	i6 = i5
	goto eq
aF:
	i7 = p0
	goto aG
aH:
	p1 = m.G1
	if base.B2i32(p1 == 0)|base.B2i32(e == 9) != 0 {
		goto er
	}
es:
	p3 = m.G1
	if p3 == 0 {
		goto et
	}
	goto aI
er:
	m.StepsLeft = c - 1
	Fn9339(m, J)
	a = m.M
	c = m.StepsLeft
	p2 = m.G1
	if p2 == 1 {
		f = J
		g = dA
		h = dB
		i = f6
		j = V
		k = dC
		l = bb
		n = bc
		o = bd
		p = af
		q = N
		r = O
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 9
		goto a
	}
	goto es
et:
	i8 = J + 188
	p4 = *(*int32)(unsafe.Add(a, uint32(i8)))
	jc = i8
	jd = dB
	dH = p4
	je = dC
	goto aP
aJ:
	i9 = *(*int32)(unsafe.Add(a, uint32(J+192)))
	p6 = *(*int32)(unsafe.Add(a, uint32(J+172)))
	dD = J + 4
	dE = J + 276
	dF = i9
	dG = i9 - p6
	goto aK
aL:
	m.StepsLeft = c - 1
	Fn9195(m, dD, dE, dG, 0, 277)
	a = m.M
	c = m.StepsLeft
	p8 = m.G1
	if p8 == 1 {
		f = J
		g = dD
		h = dE
		i = dF
		j = V
		k = dG
		l = bb
		n = bc
		o = bd
		p = af
		q = N
		r = O
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 10
		goto a
	}
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(J+184))) = 0
	ja = J + 188
	*(*int32)(unsafe.Add(a, uint32(ja))) = dF
	jb = ja
	goto aO
aQ:
	jf = J + 28
	qb = *(*int32)(unsafe.Add(a, uint32(jf)))
	jg = qb + 1
	*(*int32)(unsafe.Add(a, uint32(jf))) = jg
	qc = *(*int32)(unsafe.Add(a, uint32(b)+280))
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = qc - f7
	jh = J + 172
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = f7 - ji
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(J+192)))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = jk - f7
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = jj
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = jk - dH
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dH - ji
	qd = *(*int32)(unsafe.Add(a, uint32(J)))
	wy = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = wy
	wz = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = wz
	jl = V + 24
	wA = *(*int64)(unsafe.Add(a, uint32(jl)))
	wB = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = wB
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = wA
	jm = V + 40
	wC = *(*int64)(unsafe.Add(a, uint32(jm)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = wC
	dI = jl
	dJ = jh
	dK = qd
	dL = b + 80
	bU = b + 72
	bV = jm
	bW = jg
	bX = b - -64
	bY = b + 56
	bZ = b + 48
	goto aR
aS:
	jn = 2
	f8 = 0
	qf = m.G1
	if qf == jn {
		goto eu
	}
	dM = dK
	f9 = bW
	ga = jn
	gb = dL
	gc = bU
	gd = bX
	ge = bY
	gf = bZ
	jo = f8
ev:
	qt = m.G1
	if qt == 2 {
		goto ew
	}
	jp = f8
ex:
	qA = m.G1
	if qA == 0 {
		goto ey
	}
	bu = jo
	jr = f8
ez:
	qB = m.G1
	if qB == 0 {
		goto eA
	}
eB:
	qD = m.G1
	ju = 0
	if base.B2i32(qD == ju)|base.B2i32(jp == ju) != 0 {
		goto eC
	}
	jv = bu
eD:
	as = jv
eE:
	qG = m.G1
	if qG == 0 {
		goto eF
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	qR = m.G1
	if qR == 1 {
		f = J
		g = dI
		h = dJ
		i = dK
		j = V
		k = dL
		l = bU
		n = bV
		o = bW
		p = bX
		q = bY
		r = bZ
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 11
		goto a
	}
	cy = jw
	goto aT
eu:
	qg = m.G2
	qh = m.G2
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	*(*int32)(unsafe.Add(a, uint32(qg))) = qi - 36
	qj = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(qj)))
	qk = *(*int32)(unsafe.Add(a, uint32(aB)))
	ql = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	qm = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	qn = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	qo = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	qp = *(*int32)(unsafe.Add(a, uint32(aB)+24))
	qq = *(*int32)(unsafe.Add(a, uint32(aB)+28))
	qr = *(*int32)(unsafe.Add(a, uint32(aB)+32))
	qs = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	dM = qk
	f9 = qs
	ga = ql
	gb = qm
	gc = qn
	gd = qo
	ge = qp
	gf = qq
	jo = qr
	goto ev
eG:
	qI = m.G2
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	*(*int32)(unsafe.Add(a, uint32(qJ))) = 0
	qK = m.G2
	qL = m.G2
	qM = *(*int32)(unsafe.Add(a, uint32(qL)))
	*(*int32)(unsafe.Add(a, uint32(qK))) = qM + 4
	qN = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = dM
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = f9
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = ga
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = gb
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = gc
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = gd
	*(*int32)(unsafe.Add(a, uint32(aC)+24)) = ge
	*(*int32)(unsafe.Add(a, uint32(aC)+28)) = gf
	*(*int32)(unsafe.Add(a, uint32(aC)+32)) = bu
	qO = m.G2
	qP = m.G2
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	*(*int32)(unsafe.Add(a, uint32(qO))) = qQ + 36
	jw = 0
	goto r
ew:
	qu = m.G2
	qv = m.G2
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qu))) = qw - 4
	qx = m.G2
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	jp = qz
	goto ex
ey:
	jq = *(*int32)(unsafe.Add(a, uint32(dM)))
	bu = jq
	jr = base.B2i32(jq == 0)
	goto ez
eA:
	if jr != 0 {
		goto s
	}
	qC = *(*int32)(unsafe.Add(a, uint32(bu+4)))
	gg = *(*int32)(unsafe.Add(a, uint32(bu+8)))
	js = qC - gg
	jt = bu + gg
	dN = (-12 - jt) & 3
	if uint32(js) < uint32(dN) {
		goto s
	}
	if !(uint32(js-dN) < 48) {
		*(*int32)(unsafe.Add(a, uint32(bu+8))) = dN + gg + 48
		as = dN + (jt + 12)
		goto eE
	}
s:
	goto eB
eC:
	m.StepsLeft = c - 1
	qE = Fn9150(m, dM, 48, 4)
	a = m.M
	c = m.StepsLeft
	qF = m.G1
	if qF == 1 {
		goto eG
	}
	jv = qE
	goto eD
eF:
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = f9
	*(*uint16)(unsafe.Add(a, uint32(as)+2)) = uint16(ga)
	qH = 144
	*(*uint16)(unsafe.Add(a, uint32(as))) = uint16(qH)
	wD = *(*int64)(unsafe.Add(a, uint32(gf)))
	*(*int64)(unsafe.Add(a, uint32(as)+40)) = wD
	wE = *(*int64)(unsafe.Add(a, uint32(ge)))
	*(*int64)(unsafe.Add(a, uint32(as)+32)) = wE
	wF = *(*int64)(unsafe.Add(a, uint32(gd)))
	*(*int64)(unsafe.Add(a, uint32(as)+24)) = wF
	wG = *(*int64)(unsafe.Add(a, uint32(gc)))
	*(*int64)(unsafe.Add(a, uint32(as)+16)) = wG
	wH = *(*int64)(unsafe.Add(a, uint32(gb)))
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = wH
	jw = as
	goto r
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 69
	qT = *(*int32)(unsafe.Add(a, uint32(dI)))
	qU = *(*int32)(unsafe.Add(a, uint32(dJ)))
	jx = qT + qU
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = jx
	jy = 28
	qV = *(*int32)(unsafe.Add(a, uint32(V+jy)))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = qV + jx
	jz = 18092008
	jA = int32(*(*uint16)(unsafe.Add(a, uint32(V+2))))
	if jA&4 != 0 {
		goto eH
	}
	jB = jz & (jA << (uint(jy) % 32) >> 31)
eI:
	b0 = cy + 2
	cz = jB
	cA = b + 256
	dO = jz
	goto aV
eH:
	jB = 18091984
	goto eI
aW:
	m.StepsLeft = c - 1
	qX = Fn9463(m, J, cz, cA, bV)
	a = m.M
	c = m.StepsLeft
	qY = m.G1
	if qY == 1 {
		f = J
		g = b0
		h = cz
		i = cy
		j = cA
		k = dO
		l = bU
		n = bV
		o = bW
		p = bX
		q = bY
		r = bZ
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 12
		goto a
	}
	dP = qX
	goto aX
aY:
	q0 = int32(*(*uint16)(unsafe.Add(a, uint32(b0))))
	q1 = q0 | dP
	*(*uint16)(unsafe.Add(a, uint32(b0))) = uint16(q1)
	aO = dP
	aP = b0
	aQ = cz
	aw = cy
	aR = cA
	aS = dO
	aT = bU
	aU = bV
	aV = bW
	aW = bX
	aX = bY
	aY = bZ
	aZ = A
	a0 = B
	a1 = C
	a2 = D
	a3 = E
	a4 = F
	a5 = G
	goto b
aZ:
	mg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = mg
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = mg
	jC = 1
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(ah+486))))
	gk = 0
	cB = base.B2i32(q3 != jC)
	cC = jC
	goto a0
a1:
	if cB != 0 {
		cD = gk
		jH = cB
		b1 = cC
		goto a7
	}
	dQ = b + 264
	goto a2
a3:
	m.StepsLeft = c - 1
	q6 = Fn9461(m, ah, ai, dQ)
	a = m.M
	c = m.StepsLeft
	q7 = m.G1
	if q7 == 1 {
		f = ah
		g = be
		h = dQ
		i = bf
		j = ai
		k = cB
		l = bg
		n = cC
		o = bh
		p = bi
		q = bj
		r = bk
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 13
		goto a
	}
	gl = q6
	goto a4
a5:
	if gl == 2 {
		goto eJ
	}
eK:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+256))
	jD = base.B2i32(dR == -1)
	if dR == -1 {
		e1 = ah
		e2 = be
		e3 = dR
		e4 = bf
		e5 = ai
		e6 = jD
		e7 = bg
		e8 = cC
		e9 = bh
		fa = bi
		fb = bj
		fc = bk
		fd = A
		fe = B
		ff = C
		fg = D
		fh = E
		fi = F
		fj = G
		goto d
	}
	ra = *(*int32)(unsafe.Add(a, uint32(b)+260))
	jE = ra
	jF = jD
	jG = dR + 1
	goto a6
eJ:
	q9 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+268)) = uint8(q9)
	goto eK
a8:
	jI = 0
	jJ = base.B2i32(cD&31 == jI)
	if jJ != jI {
		cE = ah + 156
		cF = b + 256
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b1
	jK = cD + 4
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = jK
	I = ah
	aD = be
	gm = jK
	dS = bf
	gn = ai
	gp = jJ
	gq = bg
	gr = b1
	R = bh
	gs = bi
	gt = bj
	gu = bk
	goto g
ba:
	m.StepsLeft = c - 1
	Fn9224(m, cE, cF, ai)
	a = m.M
	c = m.StepsLeft
	rd = m.G1
	if rd == 1 {
		f = ah
		g = be
		h = cE
		i = bf
		j = ai
		k = cF
		l = bg
		n = b1
		o = bh
		p = bi
		q = bj
		r = bk
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 14
		goto a
	}
	goto bb
bd:
	mh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = mh
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = mh
	goto be
bf:
	bv = I + 196
	aE = b + 264
	S = dS & 65535
	T = I + 156
	U = I + 486
	goto bg
bh:
	bx = *(*int32)(unsafe.Add(a, uint32(bv)))
	ri = base.B2i32(bx == 1)
	if bx == 1 {
		bm = bx
		cJ = ri
		aj = bw
		ak = bl
		goto i
	}
	jX = base.B2i32(bx == 155)
	if bx == 155 {
		bm = bx
		cJ = jX
		aj = bw
		ak = bl
		goto i
	}
	gv = bx
	gw = jX
	goto bi
bj:
	m.StepsLeft = c - 1
	rk = Fn9415(m, I, S)
	a = m.M
	c = m.StepsLeft
	rl = m.G1
	if rl == 1 {
		f = I
		g = aD
		h = bv
		i = gv
		j = gw
		k = aE
		l = bw
		n = S
		o = R
		p = T
		q = U
		r = bl
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 15
		goto a
	}
	ag = rk
	goto bk
bl:
	rn = base.B2i32(ag == 0)
	if ag == 0 {
		dT = ag
		dU = rn
		goto c
	}
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	cG = base.B2i32(ro != 1)
	goto bm
bn:
	jY = rp
	goto bo
bp:
	m.StepsLeft = c - 1
	rr = Fn9461(m, I, ag, aE)
	a = m.M
	c = m.StepsLeft
	rs = m.G1
	if rs == 1 {
		f = I
		g = aD
		h = bv
		i = ag
		j = cG
		k = aE
		l = bw
		n = S
		o = R
		p = T
		q = U
		r = bl
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 16
		goto a
	}
	dV = rr
	goto bq
br:
	jZ = base.B2i32(dV != 2)
	if dV != 2 {
		dW = jZ
		goto h
	}
	ru = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+268)) = uint8(ru)
	j0 = jZ
	goto bs
bt:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cH == -1 {
		e1 = I
		e2 = aD
		e3 = bv
		e4 = ag
		e5 = dW
		e6 = aE
		e7 = cH
		e8 = S
		e9 = R
		fa = T
		fb = U
		fc = bl
		fd = A
		fe = B
		ff = C
		fg = D
		fh = E
		fi = F
		fj = G
		goto d
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+260))
	j1 = 0
	gx = base.B2i32(dX&31 == j1)
	if gx != j1 {
		cI = b + 256
		dY = cH
		dZ = gx
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dX + 4
	j2 = cH + 1
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = j2
	dT = j2
	dU = dX
	bw = cH
	bl = gx
	goto c
bv:
	m.StepsLeft = c - 1
	Fn9224(m, T, cI, ag)
	a = m.M
	c = m.StepsLeft
	rx = m.G1
	if rx == 1 {
		f = I
		g = aD
		h = bv
		i = ag
		j = cI
		k = aE
		l = dY
		n = S
		o = R
		p = T
		q = U
		r = dZ
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 17
		goto a
	}
	goto bw
bx:
	j3 = 0
	j4 = base.B2i32(aD == j3)
	if j4 == j3 {
		goto eL
	}
	j6 = j4
eM:
	d0 = base.B2i32(bm == 155)
	d1 = j6
	goto by
eL:
	j5 = I + 44
	*(*int32)(unsafe.Add(a, uint32(j5))) = aD
	j6 = j5
	goto eM
bz:
	if d0 != 0 {
		d5 = d0
		d6 = d1
		d7 = bm
		d8 = cJ
		d9 = aE
		goto bI
	}
	rB = base.B2i32(bm != 1)
	if bm != 1 {
		ka = rB
		kb = d1
		kc = bm
		kd = cJ
		gz = aE
		goto bM
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	rC = *(*int32)(unsafe.Add(a, uint32(I+172)))
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	d2 = I + 4
	d3 = I + 276
	cK = j8 - j7
	by = j7 - rC
	b2 = j8
	goto bA
bB:
	m.StepsLeft = c - 1
	Fn9195(m, d2, d3, by, cK, 277)
	a = m.M
	c = m.StepsLeft
	rE = m.G1
	if rE == 1 {
		f = I
		g = d2
		h = d3
		i = cK
		j = by
		k = b2
		l = aj
		n = S
		o = R
		p = T
		q = U
		r = ak
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 18
		goto a
	}
	goto bC
bD:
	b3 = b + 272
	b4 = b + 256
	goto bE
bF:
	j9 = 0
	m.StepsLeft = c - 1
	rH = Fn9464(m, I, b3, j9, b4, j9)
	a = m.M
	c = m.StepsLeft
	rI = m.G1
	if rI == 1 {
		f = I
		g = b3
		h = b4
		i = cK
		j = by
		k = b2
		l = aj
		n = S
		o = R
		p = T
		q = U
		r = ak
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 19
		goto a
	}
	d4 = rH
	goto bG
bH:
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+268)))
	if gy != 0 {
		ko = gy
		kp = b3
		gB = b4
		eh = d4
		gC = by
		gD = b2
		goto bZ
	}
	aO = gy
	aP = b3
	aQ = b4
	aw = d4
	aR = by
	aS = b2
	aT = aj
	aU = S
	aV = R
	aW = T
	aX = U
	aY = ak
	aZ = A
	a0 = B
	a1 = C
	a2 = D
	a3 = E
	a4 = F
	a5 = G
	goto b
bJ:
	m.StepsLeft = c - 1
	Fn9339(m, I)
	a = m.M
	c = m.StepsLeft
	rL = m.G1
	if rL == 1 {
		f = I
		g = d5
		h = d6
		i = d7
		j = d8
		k = d9
		l = aj
		n = S
		o = R
		p = T
		q = U
		r = ak
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 20
		goto a
	}
	goto bK
bN:
	ke = *(*int32)(unsafe.Add(a, uint32(I+192)))
	rO = *(*int32)(unsafe.Add(a, uint32(I+172)))
	ea = I + 4
	eb = I + 276
	ec = ke
	ed = ke - rO
	goto bO
bP:
	m.StepsLeft = c - 1
	Fn9195(m, ea, eb, ed, 0, 277)
	a = m.M
	c = m.StepsLeft
	rQ = m.G1
	if rQ == 1 {
		f = I
		g = ea
		h = eb
		i = ec
		j = ed
		k = gz
		l = aj
		n = S
		o = R
		p = T
		q = U
		r = ak
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 21
		goto a
	}
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(I+184))) = 0
	kf = I + 188
	*(*int32)(unsafe.Add(a, uint32(kf))) = ec
	kg = kf
	goto bS
bT:
	kk = b + 272
	cL = kk
	cM = kk
	eg = b + 256
	goto bU
bV:
	m.StepsLeft = c - 1
	rU = Fn9464(m, I, cL, cM, eg, R)
	a = m.M
	c = m.StepsLeft
	rV = m.G1
	if rV == 1 {
		f = I
		g = cL
		h = cM
		i = eg
		j = ee
		k = ef
		l = aj
		n = S
		o = R
		p = T
		q = U
		r = ak
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 22
		goto a
	}
	gA = rU
	goto bW
bX:
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+268)))
	km = base.B2i32(kl != 1)
	if kl != 1 {
		aO = km
		aP = cL
		aQ = cM
		aw = gA
		aR = ee
		aS = ef
		aT = aj
		aU = S
		aV = R
		aW = T
		aX = U
		aY = ak
		aZ = A
		a0 = B
		a1 = C
		a2 = D
		a3 = E
		a4 = F
		a5 = G
		goto b
	}
	kn = km
	goto bY
b0:
	gE = eh + 2
	rY = int32(*(*uint16)(unsafe.Add(a, uint32(gE))))
	kq = rY & 65533
	*(*uint16)(unsafe.Add(a, uint32(gE))) = uint16(kq)
	aO = gE
	aP = kq
	aQ = gB
	aw = eh
	aR = gC
	aS = gD
	aT = aj
	aU = S
	aV = R
	aW = T
	aX = U
	aY = ak
	aZ = A
	a0 = B
	a1 = C
	a2 = D
	a3 = E
	a4 = F
	a5 = G
	goto b
b2:
	kt = d + 196
	r0 = *(*int32)(unsafe.Add(a, uint32(kt)))
	cQ = kt
	ei = base.B2i32(r0 != 154)
	goto b3
b4:
	if ei != 0 {
		g5 = X
		ln = cQ
		lo = ei
		g6 = gF
		g7 = cN
		g8 = gG
		g9 = gH
		ha = cO
		hb = gI
		hc = cP
		hd = A
		he = B
		hf = C
		hg = D
		hh = E
		hi = F
		hj = G
		goto cK
	}
	ku = d + 416
	wI = *(*int64)(unsafe.Add(a, uint32(ku)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = wI
	kv = d + 200
	r2 = *(*int32)(unsafe.Add(a, uint32(kv)))
	kw = d + 204
	r3 = *(*int32)(unsafe.Add(a, uint32(kw)))
	cR = r3
	b5 = r2
	bz = kw
	bA = ku
	bB = kv
	goto b5
b6:
	m.StepsLeft = c - 1
	Fn9339(m, d)
	a = m.M
	c = m.StepsLeft
	r5 = m.G1
	if r5 == 1 {
		f = d
		g = X
		h = cQ
		i = cR
		j = b5
		k = cN
		l = bz
		n = bA
		o = Q
		p = cO
		q = bB
		r = cP
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 23
		goto a
	}
	goto b7
b8:
	kx = *(*int32)(unsafe.Add(a, uint32(cQ)))
	r7 = base.B2i32(kx != 154)
	if kx != 154 {
		eB = X
		lu = r7
		bE = cR
		bF = b5
		eC = cN
		eD = bz
		c4 = bA
		eE = cO
		c5 = bB
		b8 = cP
		b9 = A
		ca = B
		cb = C
		cc = D
		cd = E
		ce = F
		cf = G
		goto cR
	}
	dc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dc
	gJ = d + 28
	r8 = *(*int32)(unsafe.Add(a, uint32(gJ)))
	ky = 1
	kz = r8 + ky
	*(*int32)(unsafe.Add(a, uint32(gJ))) = kz
	kA = cR - b5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = kA
	kB = d + 172
	r9 = *(*int32)(unsafe.Add(a, uint32(kB)))
	kC = b5 - r9
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = kC
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = kA
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = kC
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dc
	kD = d + 477
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(kD))))
	sa = *(*int32)(unsafe.Add(a, uint32(d)))
	wJ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = wJ
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dc
	wK = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = wK
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dc
	wL = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = wL
	if kE == ky {
		goto eN
	}
	kF = 0
eO:
	if kE == 255 {
		goto eP
	}
	kG = kF
eQ:
	b6 = gJ
	ej = kG
	cS = kD
	cT = kz
	cU = kB
	W = d + 156
	Y = sa
	Z = b + 248
	aa = b + 160
	ab = b + 152
	ac = b + 144
	ad = b + 136
	ae = b + 128
	goto b9
eN:
	kF = 18
	goto eO
eP:
	kG = 32
	goto eQ
ca:
	gK = 0
	sc = m.G1
	if sc == 2 {
		goto eR
	}
	ek = Y
	gL = cT
	gM = ej
	gN = aa
	gO = ab
	gP = ac
	gQ = ad
	gR = ae
	kH = gK
eS:
	sq = m.G1
	if sq == 2 {
		goto eT
	}
	kI = gK
eU:
	sx = m.G1
	if sx == 0 {
		goto eV
	}
	bC = kH
	kK = gK
eW:
	sy = m.G1
	if sy == 0 {
		goto eX
	}
eY:
	sA = m.G1
	kN = 0
	if base.B2i32(sA == kN)|base.B2i32(kI == kN) != 0 {
		goto eZ
	}
	kO = bC
e0:
	at = kO
e1:
	sD = m.G1
	if sD == 0 {
		goto e2
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	sO = m.G1
	if sO == 1 {
		f = d
		g = X
		h = b6
		i = ej
		j = cS
		k = cT
		l = bz
		n = bA
		o = Q
		p = cU
		q = bB
		r = W
		s = Y
		t = Z
		u = aa
		v = ab
		w = ac
		x = ad
		y = ae
		z = 24
		goto a
	}
	em = kP
	goto cb
eR:
	sd = m.G2
	se = m.G2
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	*(*int32)(unsafe.Add(a, uint32(sd))) = sf - 36
	sg = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(sg)))
	sh = *(*int32)(unsafe.Add(a, uint32(aF)))
	si = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	sj = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	sk = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	sl = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	sm = *(*int32)(unsafe.Add(a, uint32(aF)+24))
	sn = *(*int32)(unsafe.Add(a, uint32(aF)+28))
	so = *(*int32)(unsafe.Add(a, uint32(aF)+32))
	sp = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	ek = sh
	gL = sp
	gM = si
	gN = sj
	gO = sk
	gP = sl
	gQ = sm
	gR = sn
	kH = so
	goto eS
e3:
	sF = m.G2
	sG = *(*int32)(unsafe.Add(a, uint32(sF)))
	*(*int32)(unsafe.Add(a, uint32(sG))) = 0
	sH = m.G2
	sI = m.G2
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	*(*int32)(unsafe.Add(a, uint32(sH))) = sJ + 4
	sK = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(sK)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = ek
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = gL
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = gM
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = gN
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = gO
	*(*int32)(unsafe.Add(a, uint32(aG)+20)) = gP
	*(*int32)(unsafe.Add(a, uint32(aG)+24)) = gQ
	*(*int32)(unsafe.Add(a, uint32(aG)+28)) = gR
	*(*int32)(unsafe.Add(a, uint32(aG)+32)) = bC
	sL = m.G2
	sM = m.G2
	sN = *(*int32)(unsafe.Add(a, uint32(sM)))
	*(*int32)(unsafe.Add(a, uint32(sL))) = sN + 36
	kP = 0
	goto t
eT:
	sr = m.G2
	ss = m.G2
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	*(*int32)(unsafe.Add(a, uint32(sr))) = st - 4
	su = m.G2
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	kI = sw
	goto eU
eV:
	kJ = *(*int32)(unsafe.Add(a, uint32(ek)))
	bC = kJ
	kK = base.B2i32(kJ == 0)
	goto eW
eX:
	if kK != 0 {
		goto u
	}
	sz = *(*int32)(unsafe.Add(a, uint32(bC+4)))
	gS = *(*int32)(unsafe.Add(a, uint32(bC+8)))
	kL = sz - gS
	kM = bC + gS
	el = (-12 - kM) & 3
	if uint32(kL) < uint32(el) {
		goto u
	}
	if !(uint32(kL-el) < 48) {
		*(*int32)(unsafe.Add(a, uint32(bC+8))) = el + gS + 48
		at = el + (kM + 12)
		goto e1
	}
u:
	goto eY
eZ:
	m.StepsLeft = c - 1
	sB = Fn9150(m, ek, 48, 4)
	a = m.M
	c = m.StepsLeft
	sC = m.G1
	if sC == 1 {
		goto e3
	}
	kO = sB
	goto e0
e2:
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = gL
	*(*uint16)(unsafe.Add(a, uint32(at)+2)) = uint16(gM)
	sE = 142
	*(*uint16)(unsafe.Add(a, uint32(at))) = uint16(sE)
	wM = *(*int64)(unsafe.Add(a, uint32(gR)))
	*(*int64)(unsafe.Add(a, uint32(at)+40)) = wM
	wN = *(*int64)(unsafe.Add(a, uint32(gQ)))
	*(*int64)(unsafe.Add(a, uint32(at)+32)) = wN
	wO = *(*int64)(unsafe.Add(a, uint32(gP)))
	*(*int64)(unsafe.Add(a, uint32(at)+24)) = wO
	wP = *(*int64)(unsafe.Add(a, uint32(gO)))
	*(*int64)(unsafe.Add(a, uint32(at)+16)) = wP
	wQ = *(*int64)(unsafe.Add(a, uint32(gN)))
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = wQ
	kP = at
	goto t
cc:
	m.StepsLeft = c - 1
	Fn9224(m, W, Z, em)
	a = m.M
	c = m.StepsLeft
	sQ = m.G1
	if sQ == 1 {
		f = d
		g = X
		h = b6
		i = em
		j = cS
		k = cT
		l = bz
		n = bA
		o = Q
		p = cU
		q = bB
		r = W
		s = Y
		t = Z
		u = aa
		v = ab
		w = ac
		x = ad
		y = ae
		z = 25
		goto a
	}
	goto cd
ce:
	sS = *(*int32)(unsafe.Add(a, uint32(b6)))
	kQ = 1
	kR = sS + kQ
	*(*int32)(unsafe.Add(a, uint32(b6))) = kR
	sT = *(*int32)(unsafe.Add(a, uint32(bz)))
	kS = *(*int32)(unsafe.Add(a, uint32(bB)))
	kT = sT - kS
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = kT
	sU = *(*int32)(unsafe.Add(a, uint32(cU)))
	kU = kS - sU
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = kU
	fk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = kT
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = kU
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fk
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	sV = *(*int32)(unsafe.Add(a, uint32(d)))
	wR = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = wR
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fk
	wS = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = wS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fk
	wT = *(*int64)(unsafe.Add(a, uint32(bA)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = wT
	if kV == kQ {
		goto e4
	}
	kW = 0
e5:
	if kV == 255 {
		goto e6
	}
	kX = kW
e7:
	en = kX
	cV = b + 120
	eo = sV
	cW = kR
	al = b + 112
	am = b + 96
	an = b + 104
	ao = b + 88
	goto cf
e4:
	kW = 18
	goto e5
e6:
	kX = 32
	goto e7
cg:
	gT = 0
	sX = m.G1
	if sX == 2 {
		goto e8
	}
	ep = eo
	gU = cW
	gV = en
	gW = cV
	gX = al
	gY = an
	gZ = am
	g0 = ao
	kY = gT
e9:
	tb = m.G1
	if tb == 2 {
		goto fa
	}
	kZ = gT
fb:
	ti = m.G1
	if ti == 0 {
		goto fc
	}
	bD = kY
	k1 = gT
fd:
	tj = m.G1
	if tj == 0 {
		goto fe
	}
ff:
	tl = m.G1
	k4 = 0
	if base.B2i32(tl == k4)|base.B2i32(kZ == k4) != 0 {
		goto fg
	}
	k5 = bD
fh:
	au = k5
fi:
	to = m.G1
	if to == 0 {
		goto fj
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	tz = m.G1
	if tz == 1 {
		f = d
		g = X
		h = en
		i = cV
		j = eo
		k = cW
		l = al
		n = am
		o = Q
		p = an
		q = ao
		r = W
		s = Y
		t = Z
		u = aa
		v = ab
		w = ac
		x = ad
		y = ae
		z = 26
		goto a
	}
	aJ = k6
	goto ch
e8:
	sY = m.G2
	sZ = m.G2
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	*(*int32)(unsafe.Add(a, uint32(sY))) = s0 - 36
	s1 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(s1)))
	s2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	s3 = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	s4 = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	s5 = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	s6 = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	s7 = *(*int32)(unsafe.Add(a, uint32(aH)+24))
	s8 = *(*int32)(unsafe.Add(a, uint32(aH)+28))
	s9 = *(*int32)(unsafe.Add(a, uint32(aH)+32))
	ta = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	ep = s2
	gU = ta
	gV = s3
	gW = s4
	gX = s5
	gY = s6
	gZ = s7
	g0 = s8
	kY = s9
	goto e9
fk:
	tq = m.G2
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	*(*int32)(unsafe.Add(a, uint32(tr))) = 0
	ts = m.G2
	tt = m.G2
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	*(*int32)(unsafe.Add(a, uint32(ts))) = tu + 4
	tv = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(tv)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = ep
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = gU
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = gV
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = gW
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = gX
	*(*int32)(unsafe.Add(a, uint32(aI)+20)) = gY
	*(*int32)(unsafe.Add(a, uint32(aI)+24)) = gZ
	*(*int32)(unsafe.Add(a, uint32(aI)+28)) = g0
	*(*int32)(unsafe.Add(a, uint32(aI)+32)) = bD
	tw = m.G2
	tx = m.G2
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	*(*int32)(unsafe.Add(a, uint32(tw))) = ty + 36
	k6 = 0
	goto v
fa:
	tc = m.G2
	td = m.G2
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	*(*int32)(unsafe.Add(a, uint32(tc))) = te - 4
	tf = m.G2
	tg = *(*int32)(unsafe.Add(a, uint32(tf)))
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	kZ = th
	goto fb
fc:
	k0 = *(*int32)(unsafe.Add(a, uint32(ep)))
	bD = k0
	k1 = base.B2i32(k0 == 0)
	goto fd
fe:
	if k1 != 0 {
		goto w
	}
	tk = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	g1 = *(*int32)(unsafe.Add(a, uint32(bD+8)))
	k2 = tk - g1
	k3 = bD + g1
	eq = (-12 - k3) & 3
	if uint32(k2) < uint32(eq) {
		goto w
	}
	if !(uint32(k2-eq) < 48) {
		*(*int32)(unsafe.Add(a, uint32(bD+8))) = eq + g1 + 48
		au = eq + (k3 + 12)
		goto fi
	}
w:
	goto ff
fg:
	m.StepsLeft = c - 1
	tm = Fn9150(m, ep, 48, 4)
	a = m.M
	c = m.StepsLeft
	tn = m.G1
	if tn == 1 {
		goto fk
	}
	k5 = tm
	goto fh
fj:
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = gU
	*(*uint16)(unsafe.Add(a, uint32(au)+2)) = uint16(gV)
	tp = 142
	*(*uint16)(unsafe.Add(a, uint32(au))) = uint16(tp)
	wU = *(*int64)(unsafe.Add(a, uint32(g0)))
	*(*int64)(unsafe.Add(a, uint32(au)+40)) = wU
	wV = *(*int64)(unsafe.Add(a, uint32(gZ)))
	*(*int64)(unsafe.Add(a, uint32(au)+32)) = wV
	wW = *(*int64)(unsafe.Add(a, uint32(gY)))
	*(*int64)(unsafe.Add(a, uint32(au)+24)) = wW
	wX = *(*int64)(unsafe.Add(a, uint32(gX)))
	*(*int64)(unsafe.Add(a, uint32(au)+16)) = wX
	wY = *(*int64)(unsafe.Add(a, uint32(gW)))
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = wY
	k6 = au
	goto v
ci:
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if g2 == -1 {
		e1 = d
		e2 = X
		e3 = g2
		e4 = cV
		e5 = aJ
		e6 = cW
		e7 = al
		e8 = am
		e9 = Q
		fa = an
		fb = ao
		fc = W
		fd = Y
		fe = Z
		ff = aa
		fg = ab
		fh = ac
		fi = ad
		fj = ae
		goto d
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	g3 = g2
	cX = k7
	aK = base.B2i32(k7&31 == 0)
	goto cj
ck:
	if aK != 0 {
		er = b + 248
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = aJ
	k8 = cX + 4
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = k8
	k9 = g3 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = k9
	la = k9
	cY = k8
	goto co
cm:
	m.StepsLeft = c - 1
	Fn9224(m, W, er, aJ)
	a = m.M
	c = m.StepsLeft
	tD = m.G1
	if tD == 1 {
		f = d
		g = X
		h = er
		i = cX
		j = aJ
		k = aK
		l = al
		n = am
		o = Q
		p = an
		q = ao
		r = W
		s = Y
		t = Z
		u = aa
		v = ab
		w = ac
		x = ad
		y = ae
		z = 27
		goto a
	}
	goto cn
cp:
	lb = 0
	lc = base.B2i32(X == lb)
	if lc == lb {
		goto fl
	}
	le = lc
fm:
	cZ = le
	goto cq
fl:
	ld = d + 44
	*(*int32)(unsafe.Add(a, uint32(ld))) = X
	le = ld
	goto fm
cr:
	m.StepsLeft = c - 1
	Fn9339(m, d)
	a = m.M
	c = m.StepsLeft
	tG = m.G1
	if tG == 1 {
		f = d
		g = X
		h = cZ
		i = cY
		j = aJ
		k = aK
		l = al
		n = am
		o = Q
		p = an
		q = ao
		r = W
		s = Y
		t = Z
		u = aa
		v = ab
		w = ac
		x = ad
		y = ae
		z = 28
		goto a
	}
	goto cs
ct:
	tI = *(*int32)(unsafe.Add(a, uint32(d+196)))
	c0 = base.B2i32(tI != 155)
	goto cu
cv:
	lf = tJ
	goto cw
cx:
	tK = m.G1
	if base.B2i32(tK == 0)|base.B2i32(e == 29) != 0 {
		goto fn
	}
fo:
	tM = m.G1
	if tM == 0 {
		lj = c0
		lk = cZ
		ll = cY
		ew = aJ
		goto cF
	}
	goto cy
fn:
	m.StepsLeft = c - 1
	Fn9339(m, d)
	a = m.M
	c = m.StepsLeft
	tL = m.G1
	if tL == 1 {
		f = d
		g = c0
		h = cZ
		i = cY
		j = aJ
		k = aK
		l = al
		n = am
		o = Q
		p = an
		q = ao
		r = W
		s = Y
		t = Z
		u = aa
		v = ab
		w = ac
		x = ad
		y = ae
		z = 29
		goto a
	}
	goto fo
cz:
	lg = *(*int32)(unsafe.Add(a, uint32(d+192)))
	tO = *(*int32)(unsafe.Add(a, uint32(d+172)))
	es = d + 4
	et = d + 276
	eu = lg
	ev = lg - tO
	goto cA
cB:
	m.StepsLeft = c - 1
	Fn9195(m, es, et, ev, 0, 276)
	a = m.M
	c = m.StepsLeft
	tQ = m.G1
	if tQ == 1 {
		f = d
		g = es
		h = et
		i = eu
		j = ev
		k = aK
		l = al
		n = am
		o = Q
		p = an
		q = ao
		r = W
		s = Y
		t = Z
		u = aa
		v = ab
		w = ac
		x = ad
		y = ae
		z = 30
		goto a
	}
	goto cC
cD:
	*(*int32)(unsafe.Add(a, uint32(d+184))) = 0
	lh = d + 188
	*(*int32)(unsafe.Add(a, uint32(lh))) = eu
	li = lh
	goto cE
cG:
	lm = b + 272
	c1 = lm
	c2 = lm
	ex = b + 248
	goto cH
cI:
	m.StepsLeft = c - 1
	tU = Fn9464(m, d, c1, c2, ex, Q)
	a = m.M
	c = m.StepsLeft
	tV = m.G1
	if tV == 1 {
		f = d
		g = c1
		h = c2
		i = ex
		j = ew
		k = aK
		l = al
		n = am
		o = Q
		p = an
		q = ao
		r = W
		s = Y
		t = Z
		u = aa
		v = ab
		w = ac
		x = ad
		y = ae
		z = 31
		goto a
	}
	g4 = tU
	goto cJ
cL:
	tY = *(*int32)(unsafe.Add(a, uint32(d+192)))
	ey = b + 288
	b7 = tY
	goto cM
cN:
	lp = 0
	t0 = m.G1
	if t0 == 2 {
		goto fp
	}
	ez = ey
	c3 = b7
	eA = b7
fq:
	t8 = m.G1
	if t8 == 2 {
		goto fr
	}
	lq = lp
fs:
	uf = m.G1
	ug = m.G1
	if ug != 0 {
		goto ft
	}
	lr = base.B2i32(uint32(c3) <= uint32(eA))
fu:
	if base.B2i32(uf == 0)&lr == 0 {
		goto fv
	}
fw:
	uk = m.G1
	if uk == 0 {
		goto fx
	}
x:
	uu = m.G1
	if uu == 1 {
		f = d
		g = g5
		h = ey
		i = b7
		j = g6
		k = g7
		l = g8
		n = g9
		o = Q
		p = ha
		q = hb
		r = hc
		s = hd
		t = he
		u = hf
		v = hg
		w = hh
		x = hi
		y = hj
		z = 32
		goto a
	}
	goto cO
fp:
	t1 = m.G2
	t2 = m.G2
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)))
	*(*int32)(unsafe.Add(a, uint32(t1))) = t3 - 12
	t4 = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(t4)))
	t5 = *(*int32)(unsafe.Add(a, uint32(hk)))
	t6 = *(*int32)(unsafe.Add(a, uint32(hk)+4))
	t7 = *(*int32)(unsafe.Add(a, uint32(hk)+8))
	ez = t5
	c3 = t6
	eA = t7
	goto fq
fy:
	ul = m.G2
	um = *(*int32)(unsafe.Add(a, uint32(ul)))
	*(*int32)(unsafe.Add(a, uint32(um))) = 0
	un = m.G2
	uo = m.G2
	up = *(*int32)(unsafe.Add(a, uint32(uo)))
	*(*int32)(unsafe.Add(a, uint32(un))) = up + 4
	uq = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(uq)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = ez
	*(*int32)(unsafe.Add(a, uint32(hl)+4)) = c3
	*(*int32)(unsafe.Add(a, uint32(hl)+8)) = eA
	ur = m.G2
	us = m.G2
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	*(*int32)(unsafe.Add(a, uint32(ur))) = ut + 12
	goto x
fr:
	t9 = m.G2
	ua = m.G2
	ub = *(*int32)(unsafe.Add(a, uint32(ua)))
	*(*int32)(unsafe.Add(a, uint32(t9))) = ub - 4
	uc = m.G2
	ud = *(*int32)(unsafe.Add(a, uint32(uc)))
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	lq = ue
	goto fs
ft:
	lr = lp
	goto fu
fv:
	uh = m.G1
	ls = 0
	if base.B2i32(uh == ls)|base.B2i32(lq == ls) != 0 {
		goto fz
	}
fA:
	uj = m.G1
	if uj == 0 {
		goto fB
	}
	goto fw
fz:
	m.StepsLeft = c - 1
	Fn9721(m, 16892609, 16907773, 10, 16794209)
	a = m.M
	c = m.StepsLeft
	ui = m.G1
	if ui == 1 {
		goto fy
	}
	goto fA
fB:
	base.Wasm_trap_unreachable()
	for {
	}
fx:
	*(*int32)(unsafe.Add(a, uint32(ez))) = c3
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = eA - c3
	goto x
cP:
	lt = g6
	goto cQ
cS:
	if eB != 0 {
		goto fC
	}
fD:
	lv = *(*int32)(unsafe.Add(a, uint32(d+196)))
	c6 = lv
	c7 = base.B2i32(lv == 155)
	goto cT
fC:
	*(*int32)(unsafe.Add(a, uint32(d+44))) = eB
	goto fD
cU:
	if c7 != 0 {
		eG = c6
		eH = c7
		eI = eC
		eJ = eD
		eK = eE
		goto cZ
	}
	uy = base.B2i32(c6 != 1)
	if c6 != 1 {
		ly = uy
		lz = c7
		lA = eC
		lB = eD
		hm = eE
		goto c2
	}
	lw = *(*int32)(unsafe.Add(a, uint32(b)+276))
	uz = *(*int32)(unsafe.Add(a, uint32(d+172)))
	lx = *(*int32)(unsafe.Add(a, uint32(b)+280))
	c8 = lx - lw
	c9 = d + 4
	da = d + 276
	db = lw - uz
	eF = lx
	goto cV
cW:
	m.StepsLeft = c - 1
	Fn9195(m, c9, da, db, c8, 276)
	a = m.M
	c = m.StepsLeft
	uB = m.G1
	if uB == 1 {
		f = d
		g = c8
		h = c9
		i = bE
		j = bF
		k = da
		l = db
		n = c4
		o = Q
		p = eF
		q = c5
		r = b8
		s = b9
		t = ca
		u = cb
		v = cc
		w = cd
		x = ce
		y = cf
		z = 33
		goto a
	}
	goto cX
cY:
	hn = c8
	ho = c9
	hp = da
	hq = db
	aL = 0
	hr = eF
	goto j
c0:
	m.StepsLeft = c - 1
	Fn9339(m, d)
	a = m.M
	c = m.StepsLeft
	uE = m.G1
	if uE == 1 {
		f = d
		g = eG
		h = eH
		i = bE
		j = bF
		k = eI
		l = eJ
		n = c4
		o = Q
		p = eK
		q = c5
		r = b8
		s = b9
		t = ca
		u = cb
		v = cc
		w = cd
		x = ce
		y = cf
		z = 34
		goto a
	}
	goto c1
c3:
	lC = *(*int32)(unsafe.Add(a, uint32(d+192)))
	uH = *(*int32)(unsafe.Add(a, uint32(d+172)))
	eL = lC
	eM = d + 4
	eN = d + 276
	eO = lC - uH
	goto c4
c5:
	m.StepsLeft = c - 1
	Fn9195(m, eM, eN, eO, 0, 276)
	a = m.M
	c = m.StepsLeft
	uJ = m.G1
	if uJ == 1 {
		f = d
		g = eL
		h = eM
		i = bE
		j = bF
		k = eN
		l = eO
		n = c4
		o = Q
		p = hm
		q = c5
		r = b8
		s = b9
		t = ca
		u = cb
		v = cc
		w = cd
		x = ce
		y = cf
		z = 35
		goto a
	}
	goto c6
c7:
	*(*int32)(unsafe.Add(a, uint32(d+184))) = 0
	lD = d + 188
	*(*int32)(unsafe.Add(a, uint32(lD))) = eL
	lE = lD
	goto c8
c9:
	lF = *(*int32)(unsafe.Add(a, uint32(d+456)))
	if lF != 0 {
		goto fE
	}
	lH = 0
	lI = *(*int32)(unsafe.Add(a, uint32(b+292)))
	if lI == lH {
		goto fF
	}
	uN = *(*int32)(unsafe.Add(a, uint32(b+288)))
	hs = uN
	ht = lI - 1
fG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	lJ = int32(*(*int8)(unsafe.Add(a, uint32(hs))))
	lK = 0
	if lJ < lK {
		goto fH
	}
	lL = 1
	if ht != 0 {
		hs = hs + lL
		ht = ht - lL
		goto fG
	}
fH:
	lM = base.B2i32(lK <= lJ)
fI:
	if lM != 0 {
		goto fJ
	}
	lN = lH
fK:
	eP = lN
y:
	hu = *(*int32)(unsafe.Add(a, uint32(b)+276))
	eQ = *(*int32)(unsafe.Add(a, uint32(d+172)))
	lO = hu - eQ
	if aL != 0 {
		goto fL
	}
	lP = bE
fM:
	lQ = d + 28
	uP = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lR = uP + 1
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lR
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = lO
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = lO
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = lP - hu
	uQ = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = uQ - hu
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bE - bF
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bF - eQ
	uR = *(*int32)(unsafe.Add(a, uint32(d)))
	if aL == 0 {
		goto fN
	}
	uS = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	lT = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	lU = uS - lT
	lV = lT - eQ
fO:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = lU
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = lV
	wZ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = wZ
	w0 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w0
	w1 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w1
	w2 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w2
	w3 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w3
	eR = uR
	eS = eP | 2
	eT = b + 200
	eU = b + 192
	eV = b + 184
	eW = lR
	eX = b + 176
	hv = eQ
	eY = b + 168
	hw = eP
	goto da
fE:
	if lF == 18091984 {
		eP = 4
		goto y
	}
	uM = *(*int32)(unsafe.Add(a, uint32(d+336)))
	if uM == 18091996 {
		goto fP
	}
	lG = 0
fQ:
	eP = lG
	goto y
fP:
	lG = 8
	goto fQ
fF:
	lM = 1
	goto fI
fJ:
	lN = 16
	goto fK
fL:
	uO = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	lP = uO
	goto fM
fN:
	lS = 0
	lU = lS
	lV = lS
	goto fO
db:
	hx = 0
	uU = m.G1
	if uU == 2 {
		goto fR
	}
	eZ = eR
	hy = eW
	hz = eS
	hA = eT
	hB = eU
	hC = eV
	hD = eX
	hE = eY
	lW = hx
fS:
	u8 = m.G1
	if u8 == 2 {
		goto fT
	}
	lX = hx
fU:
	vf = m.G1
	if vf == 0 {
		goto fV
	}
	bG = lW
	lZ = hx
fW:
	vg = m.G1
	if vg == 0 {
		goto fX
	}
fY:
	vi = m.G1
	l5 = 0
	if base.B2i32(vi == l5)|base.B2i32(lX == l5) != 0 {
		goto fZ
	}
	l6 = bG
f0:
	av = l6
f1:
	vl = m.G1
	if vl == 0 {
		goto f2
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	vw = m.G1
	if vw == 1 {
		f = eR
		g = eS
		h = eT
		i = eU
		j = eV
		k = eW
		l = eX
		n = hv
		o = aL
		p = eY
		q = hw
		r = b8
		s = b9
		t = ca
		u = cb
		v = cc
		w = cd
		x = ce
		y = cf
		z = 36
		goto a
	}
	l8 = l7
	goto dc
fR:
	uV = m.G2
	uW = m.G2
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	*(*int32)(unsafe.Add(a, uint32(uV))) = uX - 36
	uY = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(uY)))
	uZ = *(*int32)(unsafe.Add(a, uint32(aM)))
	u0 = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	u1 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	u2 = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	u3 = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	u4 = *(*int32)(unsafe.Add(a, uint32(aM)+24))
	u5 = *(*int32)(unsafe.Add(a, uint32(aM)+28))
	u6 = *(*int32)(unsafe.Add(a, uint32(aM)+32))
	u7 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	eZ = uZ
	hy = u7
	hz = u0
	hA = u1
	hB = u2
	hC = u3
	hD = u4
	hE = u5
	lW = u6
	goto fS
f3:
	vn = m.G2
	vo = *(*int32)(unsafe.Add(a, uint32(vn)))
	*(*int32)(unsafe.Add(a, uint32(vo))) = 0
	vp = m.G2
	vq = m.G2
	vr = *(*int32)(unsafe.Add(a, uint32(vq)))
	*(*int32)(unsafe.Add(a, uint32(vp))) = vr + 4
	vs = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(vs)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = eZ
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = hy
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = hz
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = hA
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = hB
	*(*int32)(unsafe.Add(a, uint32(aN)+20)) = hC
	*(*int32)(unsafe.Add(a, uint32(aN)+24)) = hD
	*(*int32)(unsafe.Add(a, uint32(aN)+28)) = hE
	*(*int32)(unsafe.Add(a, uint32(aN)+32)) = bG
	vt = m.G2
	vu = m.G2
	vv = *(*int32)(unsafe.Add(a, uint32(vu)))
	*(*int32)(unsafe.Add(a, uint32(vt))) = vv + 36
	l7 = 0
	goto z
fT:
	u9 = m.G2
	va = m.G2
	vb = *(*int32)(unsafe.Add(a, uint32(va)))
	*(*int32)(unsafe.Add(a, uint32(u9))) = vb - 4
	vc = m.G2
	vd = *(*int32)(unsafe.Add(a, uint32(vc)))
	ve = *(*int32)(unsafe.Add(a, uint32(vd)))
	lX = ve
	goto fU
fV:
	lY = *(*int32)(unsafe.Add(a, uint32(eZ)))
	bG = lY
	lZ = base.B2i32(lY == 0)
	goto fW
fX:
	if lZ != 0 {
		goto A
	}
	vh = *(*int32)(unsafe.Add(a, uint32(bG+4)))
	hF = *(*int32)(unsafe.Add(a, uint32(bG+8)))
	l3 = vh - hF
	l4 = bG + hF
	e0 = (-12 - l4) & 3
	if uint32(l3) < uint32(e0) {
		goto A
	}
	if !(uint32(l3-e0) < 48) {
		*(*int32)(unsafe.Add(a, uint32(bG+8))) = e0 + hF + 48
		av = e0 + (l4 + 12)
		goto f1
	}
A:
	goto fY
fZ:
	m.StepsLeft = c - 1
	vj = Fn9150(m, eZ, 48, 4)
	a = m.M
	c = m.StepsLeft
	vk = m.G1
	if vk == 1 {
		goto f3
	}
	l6 = vj
	goto f0
f2:
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = hy
	*(*uint16)(unsafe.Add(a, uint32(av)+2)) = uint16(hz)
	vm = 144
	*(*uint16)(unsafe.Add(a, uint32(av))) = uint16(vm)
	w4 = *(*int64)(unsafe.Add(a, uint32(hE)))
	*(*int64)(unsafe.Add(a, uint32(av)+40)) = w4
	w5 = *(*int64)(unsafe.Add(a, uint32(hD)))
	*(*int64)(unsafe.Add(a, uint32(av)+32)) = w5
	w6 = *(*int64)(unsafe.Add(a, uint32(hC)))
	*(*int64)(unsafe.Add(a, uint32(av)+24)) = w6
	w7 = *(*int64)(unsafe.Add(a, uint32(hB)))
	*(*int64)(unsafe.Add(a, uint32(av)+16)) = w7
	w8 = *(*int64)(unsafe.Add(a, uint32(hA)))
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = w8
	l7 = av
	goto z
dd:
	m.G0 = b + 320
	m.StepsLeft = c
	return aw
de:
	l9 = 0
	vz = m.G1
	if vz == 2 {
		goto f4
	}
	ma = l9
f5:
	vG = m.G1
	if vG == 2 {
		goto f6
	}
	mb = l9
f7:
	vN = m.G1
	if vN == 0 {
		goto f8
	}
	hG = ma
f9:
	vP = m.G1
	mc = 0
	if base.B2i32(vP == mc)|base.B2i32(mb == mc) != 0 {
		goto ga
	}
gb:
	vS = m.G1
	if vS == 0 {
		goto gc
	}
gd:
	v3 = m.G1
	if v3 == 1 {
		f = e1
		g = e2
		h = e3
		i = e4
		j = e5
		k = e6
		l = e7
		n = e8
		o = e9
		p = fa
		q = fb
		r = fc
		s = fd
		t = fe
		u = ff
		v = fg
		w = fh
		x = fi
		y = fj
		z = 37
		goto a
	}
	goto df
f4:
	vA = m.G2
	vB = m.G2
	vC = *(*int32)(unsafe.Add(a, uint32(vB)))
	*(*int32)(unsafe.Add(a, uint32(vA))) = vC - 4
	vD = m.G2
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	vF = *(*int32)(unsafe.Add(a, uint32(vE)))
	ma = vF
	goto f5
ge:
	vT = m.G2
	vU = *(*int32)(unsafe.Add(a, uint32(vT)))
	*(*int32)(unsafe.Add(a, uint32(vU))) = 0
	vV = m.G2
	vW = m.G2
	vX = *(*int32)(unsafe.Add(a, uint32(vW)))
	me = 4
	*(*int32)(unsafe.Add(a, uint32(vV))) = vX + me
	vY = m.G2
	vZ = *(*int32)(unsafe.Add(a, uint32(vY)))
	*(*int32)(unsafe.Add(a, uint32(vZ))) = hG
	v0 = m.G2
	v1 = m.G2
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)))
	*(*int32)(unsafe.Add(a, uint32(v0))) = v2 + me
	goto gd
f6:
	vH = m.G2
	vI = m.G2
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)))
	*(*int32)(unsafe.Add(a, uint32(vH))) = vJ - 4
	vK = m.G2
	vL = *(*int32)(unsafe.Add(a, uint32(vK)))
	vM = *(*int32)(unsafe.Add(a, uint32(vL)))
	mb = vM
	goto f7
f8:
	vO = *(*int32)(unsafe.Add(a, _consts[78]))
	hG = vO
	goto f9
ga:
	md = 1
	m.StepsLeft = c - 1
	vQ = Fn9797(m, 17001210, 33, md, hG)
	a = m.M
	c = m.StepsLeft
	vR = m.G1
	if vR == md {
		goto ge
	}
	goto gb
gc:
	base.Wasm_trap_unreachable()
	for {
	}
dg:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9833(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var aM, eU, au, bS, bT, bU, bV, bW, bX, bY, aN, l, bZ, b0, b1, b2 int32
	var b3, eV, b4, B, Q, p, b5, av, aw, b6, b7, ad, b8, ax, aO, b9 int32
	var eW, C, ca, cb, ae, cc, af, aP, cd, aQ, aR, ce, aS, cf, ay, cg int32
	var eX, aT, aU, aV, eY, aW, v, h, ch, ci, az, eZ, aA, e0, cj, ck int32
	var ag, aB, cl, cm, cn, co, cp, D, ah, aX, ai, cq, cr, cs, q, E int32
	var ct, cu, cv, aj, cw, cx, cy, F, aY, aZ, a0, cz, e1, a1, a2, a3 int32
	var a4, a5, cA, a6, a7, a8, a9, ba, cB, cC, e2, bb, bc, cD, cE, cF int32
	var ak, al, cG, e3, aC, e4, bd, be, cH, e5, bf, k, i, e6, am, aD int32
	var cI, cJ, cK, cL, cM, G, an, bg, ao, cN, cO, e, ap, R, aE, cP int32
	var cQ, e7, cR, cS, cT, bh, cU, cV, cW, e8, e9, bi, cX, bj, cY, cZ int32
	var A, c0, c1, c2, fa, S, c3, fb, c4, T, c5, c6, y, c7, c8, c9 int32
	var da, db, dc, aF, H, dd, de, df, U, fc, fd, V, I, dg, W, dh int32
	var di, dj, bk, dk, aG, dl, dm, fe, ff, fg, dn, do, dp, X, bl, dq int32
	var g, n, fh, fi, bm, fj, d, Y, dr, ds, dt, du, dv, fk, o, dw int32
	var dx, dy, dz, dA, dB, dC, dD, dE, dF, fl, fm, dG, dH, fn, fo, dI int32
	var dJ, fp, fq, J, bn, dK, fr, aH, dL, fs, aI, ft, dM, dN, dO, dP int32
	var dQ, dR, dS, w, fu, fv, fw, bo, dT, fx, z, bp, dU, dV, dW, fy int32
	var bq, dX, dY, Z, br, dZ, d0, d1, fz, bs, K, fA, d2, d3, d4, bt int32
	var bu, bv, bw, d5, fB, bx, d6, d7, fC, d8, d9, by, j, c, aJ, fD int32
	var fE, fF, ea, fG, fH, fI, aK, aq, eb, L, bz, fJ, fK, ar, ec, ed int32
	var ee, ef, eg, bA, as, N, at, eh, ei, r, ej, ek, fL, fM, fN, fO int32
	var bB, bC, el, fP, s, em, en, bD, eo, ep, eq, fQ, bE, er, es, aa int32
	var bF, et, eu, ev, fR, O, bG, fS, ew, ex, ey, t, ez, eA, fT, eB int32
	var fU, bH, bI, ab, eC, eD, fV, f, bJ, eE, eF, eG, fW, bK, eH, eI int32
	var ac, bL, eJ, eK, fX, P, bM, fY, eL, eM, eN, u, eO, eP, fZ, f0 int32
	var bN, bO, eQ, eR, f1, bP, bQ, eS, aL, eT, f2, bR, x int32
	var f3, f4 int64
	_, _, _, _, _, _, _, _, _, _, _, _ = e0, e4, ff, fh, fn, fv, fw, fB, fE, fH, fJ, fM
	aM = 0
	eU = m.G0
	au = eU - 16
	m.G0 = au
	bS = *(*int32)(unsafe.Add(a, _consts[79]))
	if bS == aM {
		goto J
	}
	B = bS
K:
	if uint32(l0) <= 236 {
		goto L
	}
	if 4294967231 < uint32(l0) {
		e = -1
		goto c
	}
	cs = l0 + 19
	q = cs & -16
	E = *(*int32)(unsafe.Add(a, _consts[80]))
	if E == 0 {
		e = q
		goto c
	}
	ct = 0 - q
	if uint32(l0) <= 16777196 {
		goto M
	}
	aj = 31
N:
	cw = *(*int32)(unsafe.Add(a, uint32(aj<<2)+uint32(_consts[81])))
	if cw == 0 {
		goto O
	}
	cx = 0
	if aj != 31 {
		goto P
	}
	cy = cx
Q:
	F = cw
	aY = cx
	aZ = ct
	a0 = q << (uint(cy) % 32)
	cz = aM
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	a1 = e1&-8 - q
	if uint32(aZ) <= uint32(a1) {
		a2 = aZ
		a3 = cz
		goto n
	}
	if a1 != 0 {
		a2 = a1
		a3 = F
		goto n
	}
	cD = F
	cE = 0
	cF = F
S:
	ak = cD
	al = cE
	cG = cF
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	aC = e3&-8 - q
	e4 = base.B2i32(uint32(aC) < uint32(al))
	if uint32(aC) < uint32(al) {
		goto U
	}
	bd = al
V:
	if uint32(aC) < uint32(al) {
		goto W
	}
	be = cG
X:
	cH = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if cH != 0 {
		goto Y
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	bf = e5
Z:
	if bf != 0 {
		ak = bf
		al = bd
		cG = be
		goto T
	}
	k = bd
	i = be
aa:
	if i == 0 {
		e = q
		goto c
	}
	e6 = *(*int32)(unsafe.Add(a, _consts[82]))
	if uint32(e6-q) <= uint32(k) {
		e = q
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if i != aD {
		goto ab
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if cJ != 0 {
		goto ac
	}
	cK = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if cK == 0 {
		goto ad
	}
	cL = cK
	cM = i + 16
ae:
	an = cL
	ao = cM
	G = an
	bg = ao
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if cN != 0 {
		an = cN
		ao = G + 20
		G = an
		bg = ao
		goto o
	}
	cO = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if cO != 0 {
		an = cO
		ao = G + 16
		G = an
		bg = ao
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	t = G
p:
	if am == 0 {
		ab = E
		goto h
	}
	ez = *(*int32)(unsafe.Add(a, uint32(i)+28))
	eA = ez << 2
	fT = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[81])))
	if fT == i {
		goto af
	}
	fU = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if i == fU {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = t
ah:
	if t == 0 {
		ab = E
		goto h
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = am
	bH = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bH != 0 {
		goto aj
	}
ak:
	bI = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if bI == 0 {
		ab = E
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = bI
	*(*int32)(unsafe.Add(a, uint32(bI)+24)) = t
	ab = E
h:
	if uint32(k) <= 15 {
		goto al
	}
	f = q + i
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k | 1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q | 3
	*(*int32)(unsafe.Add(a, uint32(k+f))) = k
	if uint32(k) <= 255 {
		goto am
	}
	if uint32(k) <= 16777215 {
		goto an
	}
	ac = 31
ao:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ac
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	bL = ac << 2
	eJ = int32(1) << (uint(ac) % 32)
	if ab&eJ == 0 {
		goto ap
	}
	if ac != 31 {
		goto aq
	}
	eK = 0
ar:
	fX = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[81])))
	P = fX
	bM = k << (uint(eK) % 32)
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fY = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if fY&-8 == k {
		goto at
	}
	eL = P + int32(uint32(bM)>>29)&4
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+16))
	if eM != 0 {
		P = eM
		bM = bM << 1
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(eL+16))) = f
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f
i:
	x = i + 8
a:
	m.G0 = au + 16
	m.StepsLeft = b
	return x
J:
	bT = *(*int32)(unsafe.Add(a, _consts[83]))
	if bT == 0 {
		goto au
	}
	bX = bT
av:
	bY = 18899616
	*(*int32)(unsafe.Add(a, _consts[84])) = bY
	*(*int32)(unsafe.Add(a, _consts[85])) = bY
	*(*int32)(unsafe.Add(a, _consts[86])) = bX
	*(*int32)(unsafe.Add(a, _consts[87])) = -1
	aN = 40288
	*(*int32)(unsafe.Add(a, _consts[88])) = aN
	*(*int32)(unsafe.Add(a, _consts[89])) = aN
	*(*int32)(unsafe.Add(a, _consts[90])) = aN
	l = -256
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = l + 18899416
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[91]))) = bZ
	b0 = l + 18899408
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[81]))) = b0
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[92]))) = b0
	b1 = l + 18899424
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[93]))) = b1
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[94]))) = bZ
	b2 = l + 18899432
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[95]))) = b2
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[96]))) = b1
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[97]))) = b2
	b3 = l + 32
	if b3 != 0 {
		l = b3
		goto aw
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = 56
	eV = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[100])) = eV
	b4 = 18899624
	*(*int32)(unsafe.Add(a, _consts[79])) = b4
	*(*int32)(unsafe.Add(a, _consts[101])) = 40224
	*(*int32)(unsafe.Add(a, _consts[102])) = 40225
	B = b4
	goto K
au:
	bU = 65536
	*(*int32)(unsafe.Add(a, _consts[103])) = bU
	*(*int64)(unsafe.Add(a, _consts[104])) = -1
	*(*int32)(unsafe.Add(a, _consts[105])) = bU
	bV = (au+8)&-16 ^ 1431655768
	*(*int32)(unsafe.Add(a, _consts[83])) = bV
	bW = 0
	*(*int32)(unsafe.Add(a, _consts[106])) = bW
	*(*int32)(unsafe.Add(a, _consts[107])) = bW
	bX = bV
	goto av
l:
	if ag == 0 {
		goto j
	}
	eO = *(*int32)(unsafe.Add(a, uint32(h)+28))
	eP = eO << 2
	fZ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[81])))
	if fZ == h {
		goto ax
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if h == f0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = u
az:
	if u == 0 {
		goto j
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = ag
	bN = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bN != 0 {
		goto aB
	}
aC:
	bO = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if bO == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = bO
	*(*int32)(unsafe.Add(a, uint32(bO)+24)) = u
j:
	if uint32(v) <= 15 {
		goto aD
	}
	bP = h + p
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = v | 1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p | 3
	*(*int32)(unsafe.Add(a, uint32(bP+v))) = v
	if C != 0 {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, _consts[108])) = bP
	*(*int32)(unsafe.Add(a, _consts[82])) = v
aG:
	x = h + 8
	goto a
aH:
	*(*int32)(unsafe.Add(a, uint32(J))) = g
	fC = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = fC + n
	d8 = -8
	d9 = 15
	by = g + (d8-g)&d9
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = e | 3
	j = bn + (d8-bn)&d9
	c = e + by
	aJ = j - c
	fD = *(*int32)(unsafe.Add(a, _consts[79]))
	if fD == j {
		goto aI
	}
	fG = *(*int32)(unsafe.Add(a, _consts[108]))
	if fG == j {
		goto aJ
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aq&3 == 1 {
		goto aK
	}
	s = aJ
	em = aq
	en = j
aL:
	*(*int32)(unsafe.Add(a, uint32(en)+4)) = em & -2
	*(*int32)(unsafe.Add(a, uint32(c+s))) = s
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s | 1
	if uint32(s) <= 255 {
		goto aM
	}
	if uint32(s) <= 16777215 {
		goto aN
	}
	aa = 31
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aa
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	bF = aa << 2
	et = *(*int32)(unsafe.Add(a, _consts[80]))
	eu = int32(1) << (uint(aa) % 32)
	if et&eu == 0 {
		goto aP
	}
	if aa != 31 {
		goto aQ
	}
	ev = 0
aR:
	fR = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[81])))
	O = fR
	bG = s << (uint(ev) % 32)
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if fS&-8 == s {
		goto aT
	}
	ew = O + int32(uint32(bG)>>29)&4
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+16))
	if ex != 0 {
		O = ex
		bG = bG << 1
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ew+16))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
g:
	x = by + 8
	goto a
d:
	*(*int32)(unsafe.Add(a, _consts[109])) = 48
	x = 0
	goto a
e:
	fh = 18899544
	fi = *(*int32)(unsafe.Add(a, _consts[90]))
	bm = fi + n
	*(*int32)(unsafe.Add(a, _consts[90])) = bm
	fj = *(*int32)(unsafe.Add(a, _consts[89]))
	if uint32(fj) < uint32(bm) {
		goto aU
	}
aV:
	d = *(*int32)(unsafe.Add(a, _consts[79]))
	if d != 0 {
		goto aW
	}
	du = *(*int32)(unsafe.Add(a, _consts[85]))
	if uint32(du) <= uint32(g) {
		goto aX
	}
	dv = 0
aY:
	if dv == 0 {
		goto aZ
	}
a0:
	*(*int32)(unsafe.Add(a, _consts[88])) = n
	*(*int32)(unsafe.Add(a, _consts[84])) = g
	*(*int32)(unsafe.Add(a, _consts[87])) = -1
	fk = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[86])) = fk
	*(*int32)(unsafe.Add(a, _consts[110])) = 0
	o = -256
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = o + 18899416
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[91]))) = dw
	dx = o + 18899408
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[81]))) = dx
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[92]))) = dx
	dy = o + 18899424
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[93]))) = dy
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[94]))) = dw
	dz = o + 18899432
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[95]))) = dz
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[96]))) = dy
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[97]))) = dz
	dA = o + 32
	if dA != 0 {
		o = dA
		goto a1
	}
	dB = (-8 - g) & 15
	dC = g + dB
	dD = 56
	dE = n - dD
	dF = dE - dB
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = dF | 1
	fl = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[100])) = fl
	*(*int32)(unsafe.Add(a, _consts[101])) = dF
	*(*int32)(unsafe.Add(a, _consts[79])) = dC
	*(*int32)(unsafe.Add(a, uint32(dE+g)+4)) = dD
m:
	d5 = *(*int32)(unsafe.Add(a, _consts[101]))
	if uint32(d5) <= uint32(e) {
		goto d
	}
	fB = 18899136
	bx = *(*int32)(unsafe.Add(a, _consts[79]))
	d6 = bx + e
	d7 = d5 - e
	*(*int32)(unsafe.Add(a, uint32(d6)+4)) = d7 | 1
	*(*int32)(unsafe.Add(a, _consts[101])) = d7
	*(*int32)(unsafe.Add(a, _consts[79])) = d6
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = e | 3
	x = bx + 8
	goto a
q:
	if 2147483646 < uint32(A) {
		goto d
	}
	if A == 0 {
		goto a2
	}
	dn = 16
	do = int32(uint32(A) >> (uint(dn) % 32))
	if A-do<<(uint(dn)%32) != 0 {
		goto r
	}
	if A < 0 {
		goto r
	}
	dp = base.MemoryGrow(m, do)
	a = m.M
	if dp == -1 {
		goto a3
	}
	X = dp << 16
s:
	bl = base.MemorySize(m) << 16
	if X == -1 {
		goto d
	}
	if bl == -1 {
		goto d
	}
	if uint32(bl) <= uint32(X) {
		goto d
	}
	dq = bl - X
	if uint32(dq) <= uint32(e+56) {
		goto d
	}
	g = X
	n = dq
	goto e
b:
	ff = 18899556
	fg = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, _consts[107])) = fg | 4
	goto q
a4:
	if U != -1 {
		g = U
		n = H
		goto e
	}
	goto b
ad:
	t = 0
	goto p
a5:
	u = 0
	goto l
c:
	ap = *(*int32)(unsafe.Add(a, _consts[82]))
	if uint32(e) <= uint32(ap) {
		goto a6
	}
	bh = *(*int32)(unsafe.Add(a, _consts[101]))
	if uint32(e) < uint32(bh) {
		goto a7
	}
	cW = e + 71
	e8 = *(*int32)(unsafe.Add(a, _consts[83]))
	if e8 != 0 {
		goto a8
	}
	bi = 65536
	*(*int32)(unsafe.Add(a, _consts[103])) = bi
	*(*int64)(unsafe.Add(a, _consts[104])) = -1
	*(*int32)(unsafe.Add(a, _consts[105])) = bi
	*(*int32)(unsafe.Add(a, _consts[83])) = (au+12)&-16 ^ 1431655768
	cX = 0
	*(*int32)(unsafe.Add(a, _consts[106])) = cX
	*(*int32)(unsafe.Add(a, _consts[107])) = cX
	bj = bi
a9:
	cY = cW + bj
	cZ = 0 - bj
	A = cY & cZ
	if uint32(A) <= uint32(e) {
		goto ba
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[111]))
	if c0 == 0 {
		goto t
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[90]))
	c2 = c1 + A
	if base.B2i32(uint32(c1) < uint32(c2))&base.B2i32(uint32(c2) <= uint32(c0)) != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = 48
	x = 0
	goto a
L:
	Q = *(*int32)(unsafe.Add(a, _consts[112]))
	if uint32(l0) < 11 {
		goto bb
	}
	p = (l0 + 19) & 496
bc:
	b5 = 3
	av = int32(uint32(p) >> (uint(b5) % 32))
	aw = int32(uint32(Q) >> (uint(av) % 32))
	if aw&b5 != 0 {
		goto bd
	}
	C = *(*int32)(unsafe.Add(a, _consts[82]))
	if uint32(p) <= uint32(C) {
		e = p
		goto c
	}
	if aw != 0 {
		goto be
	}
	aU = *(*int32)(unsafe.Add(a, _consts[80]))
	if aU == 0 {
		e = p
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(base.I32_ctz(aU)<<2)+uint32(_consts[81])))
	eY = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	aW = aV
	v = eY&-8 - p
	h = aV
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	if ch == 0 {
		goto bg
	}
	az = ch
bh:
	eZ = *(*int32)(unsafe.Add(a, uint32(az)+4))
	aA = eZ&-8 - p
	e0 = base.B2i32(uint32(aA) < uint32(v))
	if uint32(aA) < uint32(v) {
		goto bi
	}
	cj = v
bj:
	if uint32(aA) < uint32(v) {
		goto bk
	}
	ck = h
bl:
	aW = az
	v = cj
	h = ck
	goto bf
bb:
	p = 16
	goto bc
bd:
	b6 = 1
	b7 = aw&b6 | av ^ b6
	ad = b7 << 3
	b8 = ad + 18899152
	ax = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[113])))
	aO = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if b8 == aO {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[113]))) = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = b8
bn:
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = ad | 3
	b9 = ad + ax
	eW = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = eW | 1
	x = ax + 8
	goto a
bm:
	*(*int32)(unsafe.Add(a, _consts[112])) = Q & base.I32_rotl(int32(-2), b7)
	goto bn
be:
	ca = int32(2) << (uint(av) % 32)
	cb = base.I32_ctz(aw << (uint(av) % 32) & int32(int64(ca)|int64(0-ca)))
	ae = cb << 3
	cc = ae + 18899152
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[113])))
	aP = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if cc == aP {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[113]))) = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = cc
	aQ = Q
bp:
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = p | 3
	aR = ae - p
	*(*int32)(unsafe.Add(a, uint32(af+ae))) = aR
	ce = af + p
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = aR | 1
	if C != 0 {
		goto bq
	}
br:
	*(*int32)(unsafe.Add(a, _consts[108])) = ce
	*(*int32)(unsafe.Add(a, _consts[82])) = aR
	x = af + 8
	goto a
bo:
	cd = Q & base.I32_rotl(int32(-2), cb)
	*(*int32)(unsafe.Add(a, _consts[112])) = cd
	aQ = cd
	goto bp
bq:
	aS = C & -8
	cf = aS + 18899152
	ay = *(*int32)(unsafe.Add(a, _consts[108]))
	cg = int32(1) << (uint(int32(uint32(C)>>3)) % 32)
	if aQ&cg == 0 {
		goto bs
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[113])))
	aT = eX
bt:
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[113]))) = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = cf
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = aT
	goto br
bs:
	*(*int32)(unsafe.Add(a, _consts[112])) = int32(int64(cg) | int64(aQ))
	aT = cf
	goto bt
bu:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if h != aB {
		goto bv
	}
	cm = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if cm != 0 {
		goto bw
	}
	cn = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if cn == 0 {
		goto a5
	}
	co = cn
	cp = h + 16
bx:
	ah = co
	ai = cp
	D = ah
	aX = ai
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if cq != 0 {
		ah = cq
		ai = D + 20
		D = ah
		aX = ai
		goto u
	}
	cr = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if cr != 0 {
		ah = cr
		ai = D + 16
		D = ah
		aX = ai
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	u = D
	goto l
bg:
	ci = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	if ci == 0 {
		goto bu
	}
	az = ci
	goto bh
bi:
	cj = aA
	goto bj
bk:
	ck = az
	goto bl
bv:
	cl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(cl)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = cl
	u = aB
	goto l
bw:
	co = cm
	cp = h + 20
	goto bx
M:
	cu = base.I32_clz(int32(uint32(cs) >> 8))
	cv = 1
	aj = int32(uint32(q)>>(uint(38-cu)%32))&cv - cu<<(uint(cv)%32) + 62
	goto N
v:
	if a7|a9 == 0 {
		goto by
	}
	bb = a7
	bc = a9
bz:
	if bb == 0 {
		k = a8
		i = bc
		goto aa
	}
	cD = bb
	cE = a8
	cF = bc
	goto S
O:
	a7 = 0
	a8 = ct
	a9 = aM
	goto v
P:
	cy = 25 - int32(uint32(aj)>>1)
	goto Q
bA:
	a7 = a6
	a8 = a2
	a9 = a3
	goto v
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(F+int32(uint32(a0)>>29)&4)+16))
	if a4 == a5 {
		goto bB
	}
	cA = a4
bC:
	if a4 != 0 {
		goto bD
	}
	a6 = aY
bE:
	if a5 != 0 {
		F = a5
		aY = a6
		aZ = a2
		a0 = a0 << 1
		cz = a3
		goto R
	}
	goto bA
bB:
	cA = aY
	goto bC
bD:
	a6 = cA
	goto bE
by:
	ba = 0
	cB = int32(2) << (uint(aj) % 32)
	cC = int32(int64(cB)|int64(ba-cB)) & E
	if cC == ba {
		e = q
		goto c
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(base.I32_ctz(cC)<<2)+uint32(_consts[81])))
	bb = e2
	bc = ba
	goto bz
U:
	bd = aC
	goto V
W:
	be = ak
	goto X
Y:
	bf = cH
	goto Z
ab:
	cI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(cI)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = cI
	t = aD
	goto p
ac:
	cL = cJ
	cM = i + 20
	goto ae
a6:
	R = *(*int32)(unsafe.Add(a, _consts[108]))
	aE = ap - e
	if 16 <= uint32(aE) {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ap | 3
	cQ = ap + R
	e7 = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = e7 | 1
	cR = 0
	cS = cR
	cT = cR
bG:
	*(*int32)(unsafe.Add(a, _consts[82])) = cS
	*(*int32)(unsafe.Add(a, _consts[108])) = cT
	x = R + 8
	goto a
bF:
	cP = R + e
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = aE | 1
	*(*int32)(unsafe.Add(a, uint32(ap+R))) = aE
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = e | 3
	cS = aE
	cT = cP
	goto bG
a7:
	cU = e + B
	cV = bh - e
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = cV | 1
	*(*int32)(unsafe.Add(a, _consts[79])) = cU
	*(*int32)(unsafe.Add(a, _consts[101])) = cV
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = e | 3
	x = B + 8
	goto a
a8:
	e9 = *(*int32)(unsafe.Add(a, _consts[103]))
	bj = e9
	goto a9
ba:
	*(*int32)(unsafe.Add(a, _consts[109])) = 48
	x = 0
	goto a
t:
	fa = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if fa&4 != 0 {
		goto q
	}
	if B != 0 {
		goto bH
	}
bI:
	T = base.MemorySize(m) << 16
	if T == -1 {
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[105]))
	c6 = c5 - 1
	if c6&T != 0 {
		goto bJ
	}
	y = A
bK:
	if uint32(y) <= uint32(e) {
		goto b
	}
	if 2147483646 < uint32(y) {
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[111]))
	if c7 != 0 {
		goto bL
	}
bM:
	if y == 0 {
		goto bN
	}
	da = 16
	db = int32(uint32(y) >> (uint(da) % 32))
	if y-db<<(uint(da)%32) != 0 {
		goto w
	}
	if y < 0 {
		goto w
	}
	dc = base.MemoryGrow(m, db)
	a = m.M
	if dc == -1 {
		goto bO
	}
	aF = dc << 16
x:
	if aF != T {
		V = aF
		I = y
		goto y
	}
	g = T
	n = y
	goto e
y:
	if uint32(e+72) <= uint32(I) {
		goto z
	}
	if V == -1 {
		goto z
	}
	dg = *(*int32)(unsafe.Add(a, _consts[103]))
	W = (dg + (cW - I)) & (0 - dg)
	if 2147483646 < uint32(W) {
		goto bP
	}
	if W == 0 {
		goto bQ
	}
	dh = 16
	di = int32(uint32(W) >> (uint(dh) % 32))
	if W-di<<(uint(dh)%32) != 0 {
		goto A
	}
	if W < 0 {
		goto A
	}
	dj = base.MemoryGrow(m, di)
	a = m.M
	if dj == -1 {
		goto bR
	}
	bk = dj << 16
B:
	if bk != -1 {
		goto bS
	}
	dk = 0
	aG = dk - I
	if aG == dk {
		goto C
	}
	dl = 16
	dm = int32(uint32(aG) >> (uint(dl) % 32))
	if aG-dm<<(uint(dl)%32) != 0 {
		goto D
	}
	if aG < 0 {
		goto D
	}
	fe = base.MemoryGrow(m, dm)
	a = m.M
	if fe == -1 {
		goto bT
	}
C:
	goto b
bU:
	H = (cY - bh) & cZ
	if 2147483646 < uint32(H) {
		goto b
	}
	if H == 0 {
		goto bV
	}
	dd = 16
	de = int32(uint32(H) >> (uint(dd) % 32))
	if H-de<<(uint(dd)%32) != 0 {
		goto E
	}
	if H < 0 {
		goto E
	}
	df = base.MemoryGrow(m, de)
	a = m.M
	if df == -1 {
		goto bW
	}
	U = df << 16
F:
	fc = *(*int32)(unsafe.Add(a, uint32(S)))
	fd = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if U == fc+fd {
		goto a4
	}
	V = U
	I = H
	goto y
bH:
	S = 18899560
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(c3) <= uint32(B) {
		goto bY
	}
bZ:
	c4 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if c4 != 0 {
		S = c4
		goto bX
	}
	goto bI
bY:
	fb = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if uint32(B) < uint32(c3+fb) {
		goto bU
	}
	goto bZ
bJ:
	y = A - T + (c6+T)&(0-c5)
	goto bK
bL:
	c8 = *(*int32)(unsafe.Add(a, _consts[90]))
	c9 = c8 + y
	if uint32(c9) <= uint32(c8) {
		goto b
	}
	if uint32(c7) < uint32(c9) {
		goto b
	}
	goto bM
bN:
	aF = base.MemorySize(m) << 16
	goto x
w:
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	*(*int32)(unsafe.Add(a, _consts[109])) = 48
	aF = -1
	goto x
bV:
	U = base.MemorySize(m) << 16
	goto F
E:
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	*(*int32)(unsafe.Add(a, _consts[109])) = 48
	U = -1
	goto F
z:
	if V != -1 {
		g = V
		n = I
		goto e
	}
	goto b
bP:
	g = V
	n = I
	goto e
bQ:
	bk = base.MemorySize(m) << 16
	goto B
A:
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	*(*int32)(unsafe.Add(a, _consts[109])) = 48
	bk = -1
	goto B
bS:
	g = V
	n = W + I
	goto e
D:
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	*(*int32)(unsafe.Add(a, _consts[109])) = 48
	goto C
a2:
	X = base.MemorySize(m) << 16
	goto s
r:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	*(*int32)(unsafe.Add(a, _consts[109])) = 48
	X = -1
	goto s
aU:
	*(*int32)(unsafe.Add(a, _consts[89])) = bm
	goto aV
k:
	fq = *(*int32)(unsafe.Add(a, _consts[85]))
	if uint32(g) < uint32(fq) {
		goto b0
	}
b1:
	J = 18899560
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(J)))
	if g+n != bn {
		goto b3
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(J)+12)))
	if fr&8 == 0 {
		goto aH
	}
b4:
	aH = 18899560
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aH)))
	if uint32(dL) <= uint32(d) {
		goto b6
	}
b7:
	ft = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	aH = ft
	goto b5
b8:
	if uint32(g) <= uint32(d) {
		goto k
	}
	if uint32(d) < uint32(dr) {
		goto k
	}
	fm = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if fm&8 != 0 {
		goto k
	}
	dG = (-8 - d) & 15
	dH = d + dG
	fn = 18899124
	fo = *(*int32)(unsafe.Add(a, _consts[101]))
	dI = fo + n
	dJ = dI - dG
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = dJ | 1
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = ds + n
	fp = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[100])) = fp
	*(*int32)(unsafe.Add(a, _consts[101])) = dJ
	*(*int32)(unsafe.Add(a, _consts[79])) = dH
	*(*int32)(unsafe.Add(a, uint32(d+dI)+4)) = 56
	goto m
aW:
	Y = 18899560
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = *(*int32)(unsafe.Add(a, uint32(Y)))
	ds = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if g == dr+ds {
		goto b8
	}
	dt = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if dt != 0 {
		Y = dt
		goto b9
	}
	goto k
aX:
	dv = du
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, _consts[85])) = g
	goto a0
b0:
	*(*int32)(unsafe.Add(a, _consts[85])) = g
	goto b1
b3:
	dK = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if dK != 0 {
		J = dK
		goto b2
	}
	goto b4
ca:
	dM = 15
	dN = (-8 - g) & dM
	dO = g + dN
	dP = 56
	dQ = n - dP
	dR = dQ - dN
	*(*int32)(unsafe.Add(a, uint32(dO)+4)) = dR | 1
	*(*int32)(unsafe.Add(a, uint32(g+dQ)+4)) = dP
	dS = aI + (55-aI)&dM - 63
	if uint32(dS) < uint32(d+16) {
		goto cb
	}
	w = dS
cc:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 35
	fu = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[100])) = fu
	*(*int32)(unsafe.Add(a, _consts[101])) = dR
	*(*int32)(unsafe.Add(a, _consts[79])) = dO
	fv = 18899568
	f3 = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = f3
	fw = 18899560
	f4 = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = f4
	*(*int32)(unsafe.Add(a, _consts[114])) = w + 8
	*(*int32)(unsafe.Add(a, _consts[88])) = n
	*(*int32)(unsafe.Add(a, _consts[84])) = g
	*(*int32)(unsafe.Add(a, _consts[110])) = 0
	bo = w + 36
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = 7
	dT = bo + 4
	if uint32(dT) < uint32(aI) {
		bo = dT
		goto cd
	}
	if d == w {
		goto m
	}
	fx = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = fx & -2
	z = w - d
	*(*int32)(unsafe.Add(a, uint32(w))) = z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = z | 1
	if uint32(z) <= 255 {
		goto ce
	}
	if uint32(z) <= 16777215 {
		goto cf
	}
	Z = 31
cg:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Z
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	br = Z << 2
	dZ = *(*int32)(unsafe.Add(a, _consts[80]))
	d0 = int32(1) << (uint(Z) % 32)
	if dZ&d0 == 0 {
		goto ch
	}
	if Z != 31 {
		goto ci
	}
	d1 = 0
cj:
	fz = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[81])))
	bs = z << (uint(d1) % 32)
	K = fz
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fA = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if fA&-8 == z {
		goto cl
	}
	d2 = K + int32(uint32(bs)>>29)&4
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+16))
	if d3 != 0 {
		bs = bs << 1
		K = d3
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(d2+16))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = K
cm:
	bt = d
	bu = d
	bv = 8
	bw = 12
G:
	*(*int32)(unsafe.Add(a, uint32(bw+d))) = bt
	*(*int32)(unsafe.Add(a, uint32(d+bv))) = bu
	goto m
b6:
	fs = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	aI = dL + fs
	if uint32(d) < uint32(aI) {
		goto ca
	}
	goto b7
cb:
	w = d
	goto cc
ce:
	bp = z & 248
	dU = bp + 18899152
	dV = *(*int32)(unsafe.Add(a, _consts[112]))
	dW = int32(1) << (uint(int32(uint32(z)>>3)) % 32)
	if dV&dW == 0 {
		goto cn
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[113])))
	bq = fy
co:
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[113]))) = d
	bt = bq
	bu = dU
	bv = 12
	bw = 8
	goto G
cn:
	*(*int32)(unsafe.Add(a, _consts[112])) = int32(int64(dV) | int64(dW))
	bq = dU
	goto co
cf:
	dX = base.I32_clz(int32(uint32(z) >> 8))
	dY = 1
	Z = int32(uint32(z)>>(uint(38-dX)%32))&dY | dX<<(uint(dY)%32) ^ 62
	goto cg
cl:
	d4 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(d4)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d4
	bt = K
	bu = 0
	bv = 24
	bw = 12
	goto G
ch:
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[81]))) = d
	*(*int32)(unsafe.Add(a, _consts[80])) = int32(int64(dZ) | int64(d0))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = br + 18899416
	goto cm
ci:
	d1 = 25 - int32(uint32(Z)>>1)
	goto cj
aI:
	*(*int32)(unsafe.Add(a, _consts[79])) = c
	fE = 18899124
	fF = *(*int32)(unsafe.Add(a, _consts[101]))
	ea = fF + aJ
	*(*int32)(unsafe.Add(a, _consts[101])) = ea
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ea | 1
	goto g
aJ:
	*(*int32)(unsafe.Add(a, _consts[108])) = c
	fH = 18899120
	fI = *(*int32)(unsafe.Add(a, _consts[82]))
	aK = fI + aJ
	*(*int32)(unsafe.Add(a, _consts[82])) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aK | 1
	*(*int32)(unsafe.Add(a, uint32(c+aK))) = aK
	goto g
aK:
	eb = aq & -8
	L = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(aq) <= 255 {
		goto cp
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if L != j {
		goto cq
	}
	ed = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if ed != 0 {
		goto cr
	}
	ee = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ee == 0 {
		goto cs
	}
	ef = ee
	eg = j + 16
ct:
	as = eg
	at = ef
	bA = as
	N = at
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if eh != 0 {
		as = N + 20
		at = eh
		bA = as
		N = at
		goto H
	}
	ei = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if ei != 0 {
		as = N + 16
		at = ei
		bA = as
		N = at
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	r = N
I:
	if ar == 0 {
		goto f
	}
	ej = *(*int32)(unsafe.Add(a, uint32(j)+28))
	ek = ej << 2
	fL = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[81])))
	if fL == j {
		goto cu
	}
	fO = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	if j == fO {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = r
cw:
	if r == 0 {
		goto f
	}
cx:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = ar
	bB = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bB != 0 {
		goto cy
	}
cz:
	bC = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if bC == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = bC
	*(*int32)(unsafe.Add(a, uint32(bC)+24)) = r
f:
	el = j + eb
	fP = *(*int32)(unsafe.Add(a, uint32(el)+4))
	s = aJ + eb
	em = fP
	en = el
	goto aL
cp:
	bz = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bz != L {
		*(*int32)(unsafe.Add(a, uint32(L)+8)) = bz
		*(*int32)(unsafe.Add(a, uint32(bz)+12)) = L
		goto f
	}
	fJ = 18899112
	fK = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, _consts[112])) = fK & base.I32_rotl(int32(-2), int32(uint32(aq)>>3))
	goto f
cq:
	ec = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(ec)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ec
	r = L
	goto I
cs:
	r = 0
	goto I
cr:
	ef = ed
	eg = j + 20
	goto ct
cu:
	*(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[81]))) = r
	if r != 0 {
		goto cx
	}
	fM = 18899116
	fN = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = fN & base.I32_rotl(int32(-2), ej)
	goto f
cv:
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = r
	goto cw
cy:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = bB
	*(*int32)(unsafe.Add(a, uint32(bB)+24)) = r
	goto cz
aM:
	bD = s & 248
	eo = bD + 18899152
	ep = *(*int32)(unsafe.Add(a, _consts[112]))
	eq = int32(1) << (uint(int32(uint32(s)>>3)) % 32)
	if ep&eq == 0 {
		goto cA
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[113])))
	bE = fQ
cB:
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[113]))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eo
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bE
	goto g
cA:
	*(*int32)(unsafe.Add(a, _consts[112])) = int32(int64(eq) | int64(ep))
	bE = eo
	goto cB
aN:
	er = base.I32_clz(int32(uint32(s) >> 8))
	es = 1
	aa = int32(uint32(s)>>(uint(38-er)%32))&es | er<<(uint(es)%32) ^ 62
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[81]))) = c
	*(*int32)(unsafe.Add(a, _consts[80])) = int32(int64(et) | int64(eu))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bF + 18899416
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	goto g
aQ:
	ev = 25 - int32(uint32(aa)>>1)
	goto aR
aT:
	ey = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(ey)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ey
	goto g
af:
	*(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[81]))) = t
	if t != 0 {
		goto ai
	}
	eB = E & base.I32_rotl(int32(-2), ez)
	*(*int32)(unsafe.Add(a, _consts[80])) = eB
	ab = eB
	goto h
ag:
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = t
	goto ah
aj:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bH
	*(*int32)(unsafe.Add(a, uint32(bH)+24)) = t
	goto ak
al:
	eC = k | q
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = eC | 3
	eD = eC + i
	fV = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	*(*int32)(unsafe.Add(a, uint32(eD)+4)) = fV | 1
	goto i
am:
	bJ = k & 248
	eE = bJ + 18899152
	eF = *(*int32)(unsafe.Add(a, _consts[112]))
	eG = int32(1) << (uint(int32(uint32(k)>>3)) % 32)
	if eF&eG == 0 {
		goto cC
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[113])))
	bK = fW
cD:
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[113]))) = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eE
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bK
	goto i
cC:
	*(*int32)(unsafe.Add(a, _consts[112])) = int32(int64(eG) | int64(eF))
	bK = eE
	goto cD
an:
	eH = base.I32_clz(int32(uint32(k) >> 8))
	eI = 1
	ac = int32(uint32(k)>>(uint(38-eH)%32))&eI | eH<<(uint(eI)%32) ^ 62
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[81]))) = f
	*(*int32)(unsafe.Add(a, _consts[80])) = int32(int64(eJ) | int64(ab))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bL + 18899416
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f
	goto i
aq:
	eK = 25 - int32(uint32(ac)>>1)
	goto ar
at:
	eN = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(eN)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = eN
	goto i
ax:
	*(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[81]))) = u
	if u != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = aU & base.I32_rotl(int32(-2), eO)
	goto j
ay:
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = u
	goto az
aB:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = bN
	*(*int32)(unsafe.Add(a, uint32(bN)+24)) = u
	goto aC
aD:
	eQ = v | p
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = eQ | 3
	eR = eQ + h
	f1 = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	*(*int32)(unsafe.Add(a, uint32(eR)+4)) = f1 | 1
	goto aG
aE:
	bQ = C & -8
	eS = bQ + 18899152
	aL = *(*int32)(unsafe.Add(a, _consts[108]))
	eT = int32(1) << (uint(int32(uint32(C)>>3)) % 32)
	if eT&Q == 0 {
		goto cE
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[113])))
	bR = f2
cF:
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[113]))) = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = eS
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = bR
	goto aF
cE:
	*(*int32)(unsafe.Add(a, _consts[112])) = int32(int64(eT) | int64(Q))
	bR = eS
	goto cF
}
