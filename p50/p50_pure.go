package p50

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p40"
	"unsafe"
)

func Fn1452(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, am, an, ao, ap, aq, e, ar, as, at, au, av, b, f, G, H int32
	var x, aw, ax, ay, az, aA, aB, aC, g, aD, I, aE, y, k, d, aF int32
	var J, aG, l, n, aH, K, aI, L, N, z, aJ, aK, aL, O, h, aM int32
	var P, Q, R, aN, aO, aP, o, p, aQ, S, q, r, aR, T, aS, A int32
	var aT, aU, U, aV, V, W, aW, B, X, aX, Y, s, C, aY, Z, aZ int32
	var aa, a0, a1, ab, a2, ac, ad, ae, af, D, a3, a4, ag, ah, ai, aj int32
	var a5, ak, t, al, a6, a7, E, a8, a9, ba, F, bb, u, v, w, bc int32
	var bd, be, bf, bg, bh, i, bi, bj, bk int32
	j = 0
	am = m.G1
	if am == 2 {
		goto c
	}
	b = l0
	f = l1
	G = j
	H = j
	x = j
d:
	aw = m.G1
	if aw == 2 {
		goto e
	}
	g = j
f:
	aD = m.G1
	if aD == 0 {
		goto g
	}
	k = G
	d = H
h:
	aF = m.G1
	if aF == 0 {
		goto i
	}
	l = k
	n = x
j:
	aH = m.G1
	if n != 0 {
		goto k
	}
	K = 1
l:
	if K != 0 {
		goto m
	}
	h = l
n:
	aM = m.G1
	if aM == 0 {
		goto o
	}
	Q = h
	R = n
p:
	aN = m.G1
	if aN == 0 {
		goto q
	}
	o = Q
	p = R
r:
	aQ = m.G1
	if aQ == 0 {
		goto s
	}
	q = o
	r = p
t:
	aR = m.G1
	if q != 0 {
		goto u
	}
	T = 1
v:
	if T != 0 {
		goto w
	}
x:
	aU = m.G1
	if aU == 0 {
		goto y
	}
	B = q
	X = r
z:
	aX = m.G1
	if aX == 0 {
		goto A
	}
	s = B
	C = X
B:
	aY = m.G1
	if s != 0 {
		goto C
	}
	Z = 1
D:
	if Z != 0 {
		goto E
	}
F:
	a1 = m.G1
	if a1 == 0 {
		goto G
	}
	ae = s
H:
	af = ae
	D = C
I:
	a3 = m.G1
	if a3 == 0 {
		goto J
	}
	ah = af
K:
	ai = ah
	aj = D
L:
	a5 = m.G1
	if a5 != 0 {
		goto M
	}
	ak = 0
N:
	t = ak
	al = aj
O:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a6 = m.G1
	if a6 == 0 {
		goto P
	}
	E = al
Q:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(g == 3) != 0 {
		goto R
	}
S:
	ba = m.G1
	if ba == 0 {
		goto T
	}
b:
	m.StepsLeft = c
	return
c:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 20
	aq = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	au = *(*int32)(unsafe.Add(a, uint32(e)+12))
	av = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b = ar
	f = as
	G = at
	H = av
	x = au
	goto d
a:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = w
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = d
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 20
	m.StepsLeft = c
	return
e:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	g = aC
	goto f
g:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if I&8192 != 0 {
		goto U
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	y = aE
V:
	k = base.B2i32(15 < uint32(y))
	d = y
	goto h
U:
	y = int32(uint32(I)>>15) & 127
	goto V
i:
	if k != 0 {
		Q = k
		R = x
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = J
	n = base.B2i32(J != aG)
	goto j
k:
	K = aH
	goto l
m:
	aI = m.G1
	L = 0
	if base.B2i32(aI == L)|base.B2i32(g == L) != 0 {
		goto W
	}
X:
	aK = m.G1
	if aK != 0 {
		goto Y
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = aL
Z:
	h = O
	goto n
W:
	N = 0
	z = 1
	m.StepsLeft = c - 1
	Fn1422(m, b, N, z, z)
	a = m.M
	c = m.StepsLeft
	aJ = m.G1
	if aJ == z {
		u = l
		v = n
		w = N
		goto a
	}
	goto X
Y:
	O = l
	goto Z
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 1
	P = d | 144
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(P)
	if d != 0 {
		ai = h
		aj = P
		goto L
	}
	goto b
q:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = aO - aP
	p = base.B2i32(65535 < uint32(d))
	goto r
s:
	if p != 0 {
		B = o
		X = p
		goto z
	}
	S = 2
	q = base.B2i32(uint32(S) < uint32(o))
	r = S
	goto t
u:
	T = aR
	goto v
w:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(g == 1) != 0 {
		goto aa
	}
ab:
	goto x
aa:
	A = 1
	m.StepsLeft = c - 1
	Fn1422(m, b, 0, 3, A)
	a = m.M
	c = m.StepsLeft
	aT = m.G1
	if aT == A {
		u = q
		v = r
		w = A
		goto a
	}
	goto ab
y:
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 1
	aV = 220
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aV)
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	W = 8
	aW = (d<<(uint(W)%32) | int32(uint32(d)>>(uint(W)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(aW)
	af = V
	D = r
	goto I
A:
	Y = 4
	s = base.B2i32(uint32(Y) < uint32(B))
	C = Y
	goto B
C:
	Z = aY
	goto D
E:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(g == 2) != 0 {
		goto ac
	}
ad:
	goto F
ac:
	aa = 1
	m.StepsLeft = c - 1
	Fn1422(m, b, 0, 5, aa)
	a = m.M
	c = m.StepsLeft
	a0 = m.G1
	if a0 == aa {
		u = s
		v = C
		w = 2
		goto a
	}
	goto ad
G:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab + 1
	a2 = 221
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(a2)
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = 16711935
	*(*int32)(unsafe.Add(a, uint32(ac))) = base.I32_rotr(d, int32(24))&ad | base.I32_rotr(d&ad, int32(8))
	ae = ac
	goto H
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ag = D + a4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag
	ah = ag
	goto K
M:
	ak = ai
	goto N
P:
	m.StepsLeft = c - 1
	a7 = Fn3081(m, f, t)
	a = m.M
	c = m.StepsLeft
	E = a7
	goto Q
R:
	m.StepsLeft = c - 1
	Fn1453(m, b, E)
	a = m.M
	c = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		u = t
		v = E
		w = 3
		goto a
	}
	goto S
T:
	F = t + 1
	bb = base.B2i32(d != F)
	if d != F {
		t = F
		al = bb
		goto O
	}
	goto b
	goto b
}
func Fn1453(m *base.Module, l0 int32, l1 int32) {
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
	Fn1422(m, d, d2, cw, cw)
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
	Fn1422(m, d, 0, aO, aO)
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
	Fn1422(m, d, 0, cB, cB)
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
	Fn1422(m, d, 0, 5, ee)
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
	Fn1422(m, d, 0, 3, el)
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
	Fn1422(m, d, 0, 2, es)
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
	Fn1422(m, d, 0, cG, cG)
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
	Fn1422(m, d, 0, 2, eD)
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
	Fn1422(m, d, 0, 3, eK)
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
	Fn1422(m, d, 0, 5, eR)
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
	jW = Fn1454(m, d, z)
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
	j2 = Fn8619(m, z, be, eW, bd)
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
	Fn1455(m, bf, bi)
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
		an = 18723844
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
	e4 = 18725340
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
	an = 18723840
	goto e
fw:
	an = 18723836
	goto e
fy:
	e4 = 18723772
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
	ko = Fn1454(m, S, D)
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
	Fn1455(m, S, D)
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
		ap = 18723844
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
	e9 = 18725340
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
	ap = 18723840
	goto f
fF:
	ap = 18723836
	goto f
fH:
	e9 = 18723772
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
	ky = Fn1454(m, T, E)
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
	Fn1452(m, T, E)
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
		ar = 18723844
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
	fe = 18725340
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
	ar = 18723840
	goto g
fO:
	ar = 18723836
	goto g
fQ:
	fe = 18723772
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
	kI = Fn1454(m, U, F)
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
	Fn1456(m, U, F)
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
	k8 = Fn6092(m, bq)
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
	lu = Fn1454(m, b, B)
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
	qj = Fn3290(m, av, 16858775)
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
	Fn3987(m, dd, 16858752, 0)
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
	Fn1422(m, b, 0, de, de)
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
	Fn1422(m, b, 0, 2, fI)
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
	Fn1422(m, b, 0, 3, fP)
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
	Fn1422(m, b, 0, 5, fX)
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
	Fn1422(m, b, 0, 9, f4)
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
	mY = Fn1454(m, b, Z)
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
	ql = Fn3290(m, aA, 16858784)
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
	Fn3987(m, dr, 16977465, 0)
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
	Fn1422(m, b, 0, 9, gj)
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
	Fn1422(m, b, 0, 5, gq)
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
	Fn1422(m, b, 0, 3, gy)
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
	Fn1422(m, b, 0, 2, gE)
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
	Fn1422(m, b, 0, dx, dx)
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
	Fn1422(m, b, 0, 2, gP)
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
	Fn1422(m, b, 0, 3, gV)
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
	Fn1422(m, b, 0, 5, g2)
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
	Fn1422(m, b, 0, 9, g9)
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
	Fn4030(m, w, 16798879)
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
	qp = Fn3294(m, w)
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
	qq = Fn6109(m, w)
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
	Fn4030(m, w, 16798879)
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
	pA = Fn6088(m, w, hi, 16798879, 3505)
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
	Fn1422(m, A, 0, 9, hm)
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
	pZ = Fn1454(m, P, ac)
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
	p5 = Fn8619(m, ac, dJ, ho, C)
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
func Fn2601(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	lT = Fn1671(m, aO, hq)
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
	l3 = Fn1671(m, aF, fi)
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
	hw = 17012733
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
	mi = Fn1662(m)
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
	fn = 16909519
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
	mn = Fn1849(m, a1, 17947228, c, c1, 0, 256)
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
	ms = Fn1902(m, c, al)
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
	Fn1778(m, c4)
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
	Fn1654(m, b2, aG)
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
	Fn1778(m, al)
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
	a3 = 17012733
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
	nv = Fn1678(m, c, 48)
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
	nB = Fn1678(m, c, af)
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
	nJ = Fn1679(m, c, ai, af)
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
	nT = Fn1901(m, dn, x, aI, aJ, aK, aa)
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
	Fn1719(m, dp, 16779118, 0)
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
	n8 = Fn1723(m, dr, az, -1, iF, -1)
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
	oi = 18698088
	oj = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[13])) = oj - fN
	ok = 18698124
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
	ow = Fn1849(m, dw, ch, c, dx, 0, dv)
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
	oG = Fn1678(m, c, aY)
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
	fX = 16902233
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
	o6 = Fn1734(m, fW, fX, cl)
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
	f5 = 16904884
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
	pH = Fn1734(m, f4, f5, cm)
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
	ga = 16872005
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
	qg = Fn1734(m, f9, ga, co)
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
	qw = Fn1902(m, ad, dY)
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
	gv = 16873326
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
	qV = Fn1734(m, gu, gv, ct)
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
	ry = 18698088
	jQ = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[13])) = jQ - gF
	rz = 18698124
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
	rV = Fn1845(m, e, ka, cz, ka)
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
	r6 = Fn1845(m, e, eu, cB, 0)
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
	Fn1778(m, ab)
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
	Fn1745(m, e)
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
	Fn1719(m, eA, 16779118, 0)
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
	Fn1657(m, e, P)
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
	sS = 18698088
	sT = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[13])) = sT - gX
	sU = 18698124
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
	g0 = 16779118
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
	tk = Fn1734(m, gZ, g0, cK)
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
	g5 = 16817127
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
	tT = Fn1734(m, g4, g5, cL)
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
	ud = Fn1723(m, cO, e0, -1, k7, -1)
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
	Fn1657(m, J, K)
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
	ux = 18698088
	uy = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[13])) = uy - ha
	uz = 18698124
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
		bM = 16926084
		bN = W
		goto e
	}
	le = 16824111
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
	bM = 16881269
	bN = W
	goto e
g4:
	bM = 16881247
	bN = W
	goto e
d9:
	lg = 1
	m.StepsLeft = b - 1
	Fn1794(m, aC, hc, -1, lg, 0)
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
func Fn4482(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4007(m, 16797979, lI)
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
	Fn3387(m, c, 2519, c5)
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
	Fn4609(m, tk)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4609(m, bs)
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
	Fn4609(m, to)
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
	Fn7454(m, c+16)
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
	Fn9843(m, tI)
	a = m.M
	b = m.StepsLeft
	tJ = *(*int32)(unsafe.Add(a, uint32(av+100)))
	m.StepsLeft = b - 1
	Fn9843(m, tJ)
	a = m.M
	b = m.StepsLeft
	tK = *(*int32)(unsafe.Add(a, uint32(av+56)))
	m.StepsLeft = b - 1
	Fn9843(m, tK)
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
	Fn7053(m, c7)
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
	Fn9843(m, c7)
	a = m.M
	b = m.StepsLeft
	goto bE
bA:
	m.StepsLeft = b - 1
	Fn7143(m, av)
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
	Fn9843(m, ul)
	a = m.M
	b = m.StepsLeft
	um = *(*int32)(unsafe.Add(a, uint32(aw+100)))
	m.StepsLeft = b - 1
	Fn9843(m, um)
	a = m.M
	b = m.StepsLeft
	un = *(*int32)(unsafe.Add(a, uint32(aw+56)))
	m.StepsLeft = b - 1
	Fn9843(m, un)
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
	Fn7053(m, c9)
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
	Fn9843(m, c9)
	a = m.M
	b = m.StepsLeft
	goto bR
bN:
	m.StepsLeft = b - 1
	Fn7143(m, aw)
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
	Fn4609(m, bt)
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
		Fn9843(m, ax)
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
	da = Fn9847(m, ax)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9843(m, ax)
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
	dh = Fn9847(m, ax)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9843(m, ax)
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
		Fn9843(m, Z)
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
	dr = Fn9847(m, Z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9843(m, Z)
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
	dy = Fn9847(m, Z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9843(m, Z)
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
	Fn4609(m, vA)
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
	Fn9843(m, vy)
	a = m.M
	b = m.StepsLeft
	vz = *(*int32)(unsafe.Add(a, uint32(c+48)))
	m.StepsLeft = b - 1
	Fn9843(m, vz)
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
	Fn5048(m, ao)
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
	Fn9843(m, ao)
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
	Fn4532(m, v2, ao)
	a = m.M
	b = m.StepsLeft
	goto x
i:
	m.StepsLeft = b - 1
	v3 = Fn4442(m, dK)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4532(m, v3, ao)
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
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 2520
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
	Fn3387(m, c, 2521, dO)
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
	Fn4609(m, wr)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4609(m, bD)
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
	Fn4609(m, dQ)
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
	Fn4007(m, 16782036, dS)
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
	Fn4609(m, dU)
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
	xc = Fn4444(m)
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
	Fn4445(m, gX, 16784132, ay)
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
	Fn4446(m)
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
	Fn4609(m, dX)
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
	yq = Fn7496(m, ac, ed)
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
	Fn4609(m, yy)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4609(m, ac)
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
	Fn4609(m, bp)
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
	Fn4609(m, yO)
	a = m.M
	b = m.StepsLeft
	yT = *(*int32)(unsafe.Add(a, uint32(h+76)))
	yU = int32(*(*uint8)(unsafe.Add(a, uint32(h+86))))
	if yU&128 != 0 {
	}
	m.StepsLeft = b - 1
	Fn4609(m, yT)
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
	Fn4609(m, qH)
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
	Fn4609(m, qJ)
	a = m.M
	b = m.StepsLeft
	qL = qK
g6:
	h2 = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if h2 != 17968412 {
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
	Fn4609(m, h)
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
	Fn4609(m, qt+qA<<2)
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
	Fn4609(m, hU)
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
	Fn4609(m, ej)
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
	Fn4609(m, h2)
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
	Fn4609(m, h3)
	a = m.M
	b = m.StepsLeft
	qR = base.B2i32(h3 == -24)
	goto hb
hc:
	y2 = *(*int32)(unsafe.Add(a, uint32(h - -64)))
	m.StepsLeft = b - 1
	Fn4609(m, y2)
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
	Fn4609(m, bZ)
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
	Fn4609(m, h4)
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
	Fn4609(m, h5)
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
	Fn4535(m, y5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4535(m, h6)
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
	Fn3987(m, iU, 16958565, iV)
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
	Fn3987(m, js, 16958565, jt)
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
	Fn3987(m, jZ, 16958521, j0)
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
	Fn4085(m, 16906848, eK)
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
	Fn4011(m, 16908672, 1026, 16872750, 16951407)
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
	Fn4609(m, ky)
	a = m.M
	b = m.StepsLeft
	goto l
e0:
	Bs = *(*int32)(unsafe.Add(a, uint32(kD+4)))
	m.StepsLeft = b - 1
	Fn4609(m, Bs)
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
	Fn4609(m, Bv)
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
	Fn4609(m, By)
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
	Fn4609(m, BA)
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
	Fn4007(m, 16882478, 0)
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
	Fn4609(m, BG)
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
	Fn4007(m, 16781755, br)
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
	Ck = Fn3562(m, aP)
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
	Fn4609(m, lp)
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
func Fn5478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, fz, fA, fB, fC, fD, z, fE, fF, fG, fH, fI, fJ, fK, fL, fM int32
	var fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, c, aJ int32
	var P, aK, B, ad, aL, I, bw, Z, bx, cV, cW, ar, cX, cY, cZ, ae int32
	var c0, c1, c2, c3, c4, f1, f2, f3, f4, f5, f6, f7, g, f8, f9, c5 int32
	var ga, aM, by, bz, bA, bB, gb, gc, gd, ge, gf, aN, bC, bD, f, aO int32
	var bE, Q, R, bF, bG, bH, gg, c6, gh, gi, u, gj, bI, gk, c7, c8 int32
	var c9, da, db, bJ, gl, gm, gn, dc, gp, dd, gq, de, df, aP, bK, bL int32
	var bM, gr, gs, dg, gt, d, gu, bN, gv, dh, di, dj, dk, dl, dm, gw int32
	var dn, gx, gy, gz, bO, bP, aQ, bQ, bR, gA, gB, gC, e, gD, bS, gE int32
	var do, dp, dq, dr, bT, gF, gG, gH, ds, gI, dt, gJ, du, dv, bU, aR int32
	var bV, bW, gK, gL, gM, w, gN, bX, gO, dw, dx, bY, dy, gP, gQ, aS int32
	var dz, gR, gS, dA, aT, aU, bZ, aV, gT, gU, gV, x, gW, gX, dB, dC int32
	var b0, dD, gY, dE, dF, gZ, g0, dG, aW, b1, b2, g1, g2, g3, v, g4 int32
	var b3, g5, dH, dI, dJ, g6, g7, aX, g8, dK, g9, aY, aZ, af, ha, hb int32
	var a0, hc, hd, he, J, hf, hg, dL, dM, b4, hh, hi, a1, b5, hj, dN int32
	var hk, hl, as, hm, dO, dP, b6, hn, dQ, dR, b7, b8, ho, a2, hp, dS int32
	var hq, hr, at, hs, dT, dU, b9, ht, dV, dW, dX, dY, S, dZ, hu, d0 int32
	var hv, hw, ca, d1, d2, cb, F, hx, d3, hy, hz, ag, hA, d4, d5, d6 int32
	var d7, cc, hB, d8, hC, hD, au, hE, d9, a3, hF, ea, hG, hH, aa, hI int32
	var eb, ec, hJ, cd, ed, hK, ee, a4, a5, hL, ah, hM, hN, hO, ce, ef int32
	var hP, hQ, eg, a6, a7, a8, hR, hS, hT, a9, hU, hV, ba, bb, hW, hX int32
	var bc, y, av, hY, hZ, bd, eh, h0, ei, h1, h2, cf, cg, aw, ab, W int32
	var h3, h4, h5, h6, h7, h8, h9, ej, ia, ib, ch, be, ci, ic, id, ie int32
	var T, ig, ek, el, ih, em, ii, en, ij, cj, ck, eo, cl, cm, X, ik int32
	var ep, il, im, Y, in, eq, cn, er, ax, bf, io, es, ip, et, iq, ir int32
	var ay, is, co, eu, ev, ew, ex, ey, cp, it, ez, cq, eA, eB, bg, C int32
	var D, az, iu, iv, iw, G, ix, eC, eD, iy, eE, iz, iA, cr, iB, iC int32
	var cs, aA, iD, eF, iE, ct, eG, iF, cu, bh, cv, iG, iH, iI, iJ, iK int32
	var iL, iM, iN, bi, iO, iP, iQ, iR, iS, iT, iU, iV, eH, eI, iW, iX int32
	var eJ, iY, iZ, i0, i1, i2, i3, eK, i4, i5, i6, i7, i8, eL, i9, L int32
	var ja, jb, cw, cx, jc, jd, aB, aC, je, jf, jg, bj, ai, jh, eM, ji int32
	var cy, cz, jj, jk, bk, jl, eN, eO, cA, aj, jm, jn, jo, eP, jp, bl int32
	var jq, jr, js, H, jt, cB, eQ, ju, cC, eR, jv, jw, cD, jx, cE, jy int32
	var jz, cF, aD, bm, jA, eS, jB, cG, eT, jC, cH, bn, ak, jD, jE, jF int32
	var jG, jH, jI, jJ, jK, bo, jL, jM, jN, jO, jP, jQ, jR, jS, eU, eV int32
	var jT, jU, eW, jV, jW, jX, jY, jZ, j0, eX, j1, j2, j3, j4, j5, eY int32
	var j6, N, j7, j8, cI, cJ, j9, ka, aE, al, aF, kb, eZ, kc, kd, bp int32
	var U, V, ke, e0, kf, cK, cL, kg, kh, bq, ki, e1, e2, cM, am, kj int32
	var kk, kl, e3, km, e4, kn, ko, cN, kp, kq, kr, K, ks, e5, cO, kt int32
	var e6, e7, ku, kv, e8, kw, e9, kx, cP, fa, aG, ky, kz, fb, kA, fc int32
	var fd, fe, ff, kB, kC, br, kD, fg, cQ, fh, fi, fj, cR, fk, cS, bs int32
	var an, ao, kE, kF, kG, kH, kI, kJ, kK, kL, bt, kM, kN, kO, kP, kQ int32
	var kR, kS, kT, fl, fm, kU, kV, fn, kW, kX, kY, kZ, k0, k1, fo, k2 int32
	var k3, k4, k5, k6, fp, k7, O, k8, k9, cT, cU, la, lb, aH, aI, ap int32
	var aq, lc, fq, ld, le, ac, bu, bv, lf, lg, lh, li, lj, lk, ll, lm int32
	var ln, lo, lp, lq, lr, fr, ls, lt, h, i, j, k, l, n, o, p int32
	var q, r, s, t, lu, lv, lw, lx, ly, lz, A, lA, lB, lC int32
	var fs, ft, fu, fv, fw, fx, fy, lD, lE int64
	_ = ll
	E = 0
	fz = m.G1
	if fz == 2 {
		goto m
	}
	c = l0
	aJ = l1
	P = l2
	aK = l3
	B = l4
	ad = l5
	aL = l6
	I = l7
	bw = l8
	Z = l9
	bx = E
	cV = E
	cW = E
	ar = E
	cX = E
	cY = E
	cZ = E
	ae = E
	c0 = E
	c1 = E
	c2 = E
	c3 = E
	c4 = E
n:
	f1 = m.G1
	if f1 == 2 {
		goto o
	}
	g = E
p:
	f8 = m.G1
	if f8 == 0 {
		goto q
	}
	aN = aJ
	bC = cV
	bD = cW
	f = cX
	aO = cY
	bE = cZ
	Q = c0
	R = c1
	bF = c2
	bG = c3
	bH = c4
r:
	gg = m.G1
	c6 = 0
	if base.B2i32(gg == c6)|base.B2i32(g == c6) != 0 {
		goto s
	}
	u = bC
t:
	gj = m.G1
	if gj == 0 {
		goto u
	}
	aP = aN
	bK = bx
	bL = bD
	bM = bE
v:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
	d = aP
x:
	gu = m.G1
	if gu == 0 {
		goto y
	}
	bP = bK
	aQ = bL
	bQ = aO
	bR = bM
z:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	e = bR
B:
	gD = m.G1
	if gD == 0 {
		goto C
	}
	bU = bP
	aR = aQ
	bV = ar
	bW = bQ
D:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
	w = ae
F:
	gN = m.G1
	if gN == 0 {
		goto G
	}
	aT = bU
	aU = aR
	bZ = bV
	aV = bW
H:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
	x = aU
J:
	gW = m.G1
	if gW == 0 {
		goto K
	}
	aW = aT
	b1 = bZ
	b2 = aV
L:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(g == 5) != 0 {
		goto M
	}
	v = b2
N:
	g4 = m.G1
	if g4 == 0 {
		goto O
	}
	aY = P
	aZ = aW
	af = b1
P:
	ha = m.G1
	if ha == 0 {
		goto Q
	}
	a0 = aY
R:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(g == 6) != 0 {
		goto S
	}
	J = aZ
T:
	hf = m.G1
	if hf == 0 {
		goto U
	}
	a1 = a0
	b5 = af
V:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(g == 7) != 0 {
		goto W
	}
	as = b5
X:
	hm = m.G1
	if hm == 0 {
		goto Y
	}
	dR = a1
	b7 = J
	b8 = as
Z:
	ho = m.G1
	if ho == 0 {
		goto aa
	}
	a2 = dR
ab:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(g == 8) != 0 {
		goto ac
	}
	at = b8
ad:
	hs = m.G1
	if hs == 0 {
		goto ae
	}
	dW = a2
	dX = at
af:
	dY = dW
	S = b7
	dZ = dX
ag:
	hu = m.G1
	if hu == 0 {
		goto ah
	}
	cb = dY
	F = dZ
ai:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(g == 9) != 0 {
		goto aj
	}
	ag = cb
ak:
	hA = m.G1
	if hA == 0 {
		goto al
	}
	cc = ag
am:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(g == 10) != 0 {
		goto an
	}
	au = cc
ao:
	hE = m.G1
	if hE == 0 {
		goto ap
	}
	a3 = au
aq:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(g == 11) != 0 {
		goto ar
	}
	aa = a3
as:
	hI = m.G1
	if hI == 0 {
		goto at
	}
	a4 = aa
	a5 = S
au:
	hL = m.G1
	if hL == 0 {
		goto av
	}
	a6 = a4
	a7 = B
	a8 = a5
aw:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(g == 12) != 0 {
		goto ax
	}
	a9 = a8
ay:
	hU = m.G1
	if hU == 0 {
		goto az
	}
	ba = a6
	bb = a7
aA:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(g == 13) != 0 {
		goto aB
	}
aC:
	bc = ba
	y = bb
	av = a9
f:
	hY = m.G1
	hZ = m.G1
	if hZ != 0 {
		goto aD
	}
	bd = base.B2i32(ad == 0)
aE:
	if bd != 0 {
		goto aF
	}
	eh = 1
aG:
	if eh != 0 {
		goto aH
	}
aI:
	h2 = m.G1
	if h2 == 0 {
		goto aJ
	}
	aw = bd
	ab = av
	W = F
aK:
	h3 = m.G1
	if h3 == 0 {
		goto aL
	}
aM:
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(g == 15) != 0 {
		goto aN
	}
aO:
	h6 = m.G1
	if h6 == 0 {
		goto g
	}
aP:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(g == 16) != 0 {
		goto aQ
	}
g:
	h9 = m.G1
	if h9 == 0 {
		goto aR
	}
	be = aw
	ci = u
aS:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(g == 17) != 0 {
		goto aT
	}
	T = ci
aU:
	ig = m.G1
	if ig == 0 {
		goto aV
	}
	cl = be
	cm = ab
	X = x
aW:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(g == 18) != 0 {
		goto aX
	}
	Y = T
aY:
	in = m.G1
	if in == 0 {
		goto aZ
	}
	ax = cl
	bf = cm
a0:
	io = m.G1
	if ax != 0 {
		goto a1
	}
	es = 1
a2:
	if es != 0 {
		goto a3
	}
	ex = ax
	ey = bf
	cp = Y
a4:
	it = m.G1
	if it == 0 {
		goto a5
	}
	bg = ex
	C = ey
	D = X
	az = w
a6:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(g == 20) != 0 {
		goto a7
	}
	G = cp
a8:
	ix = m.G1
	if ix == 0 {
		goto a9
	}
	cs = bg
	aA = W
ba:
	iD = m.G1
	if iD == 0 {
		goto bb
	}
	bh = cs
	cv = az
bc:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(g == 21) != 0 {
		goto bd
	}
	L = cv
be:
	ja = m.G1
	if ja == 0 {
		goto bf
	}
	cx = bh
bg:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(g == 22) != 0 {
		goto bh
	}
bi:
	aB = cx
	aC = L
b:
	je = m.G1
	if je == 0 {
		goto bj
	}
	bj = aB
	ai = aC
bk:
	jh = m.G1
	if jh == 0 {
		goto bl
	}
	cz = bj
bm:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(g == 23) != 0 {
		goto bn
	}
bo:
	bk = cz
h:
	jl = m.G1
	if jl == 0 {
		goto bp
	}
	cA = bk
	aj = aA
bq:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(g == 24) != 0 {
		goto br
	}
	eP = cA
bs:
	jp = m.G1
	if jp == 0 {
		goto bt
	}
	bl = eP
bu:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(g == 25) != 0 {
		goto bv
	}
	H = G
bw:
	jt = m.G1
	if jt == 0 {
		goto bx
	}
	cF = bl
	aD = v
	bm = ai
by:
	jA = m.G1
	if jA == 0 {
		goto bz
	}
	bn = cF
	ak = aj
bA:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(g == 26) != 0 {
		goto bB
	}
	N = aD
bC:
	j7 = m.G1
	if j7 == 0 {
		goto bD
	}
	cJ = bn
bE:
	j9 = m.G1
	if base.B2i32(j9 == 0)|base.B2i32(g == 27) != 0 {
		goto bF
	}
bG:
	aE = cJ
	al = ak
	aF = N
c:
	kb = m.G1
	if kb == 0 {
		goto bH
	}
	bp = aE
	U = aF
	V = bm
bI:
	ke = m.G1
	if ke == 0 {
		goto bJ
	}
	cL = bp
bK:
	kg = m.G1
	if base.B2i32(kg == 0)|base.B2i32(g == 28) != 0 {
		goto bL
	}
bM:
	bq = cL
i:
	ki = m.G1
	if ki == 0 {
		goto bN
	}
	cM = bq
	am = al
bO:
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(g == 29) != 0 {
		goto bP
	}
	e3 = cM
bQ:
	km = m.G1
	if km == 0 {
		goto bR
	}
	cN = e3
bS:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(g == 30) != 0 {
		goto bT
	}
	K = H
bU:
	ks = m.G1
	if ks == 0 {
		goto bV
	}
	cP = d
	fa = cN
	aG = D
bW:
	ky = m.G1
	if ky == 0 {
		goto bX
	}
	cS = cP
	bs = fa
	an = am
	ao = e
bY:
	kE = m.G1
	if base.B2i32(kE == 0)|base.B2i32(g == 31) != 0 {
		goto bZ
	}
	O = cS
b0:
	k8 = m.G1
	if k8 == 0 {
		goto b1
	}
	cU = bs
b2:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(g == 32) != 0 {
		goto b3
	}
b4:
	aH = O
	aI = cU
	ap = an
	aq = ao
d:
	lc = m.G1
	if lc == 0 {
		goto b5
	}
	ac = c
	bu = aH
	bv = aI
b6:
	lf = m.G1
	if lf == 0 {
		goto b7
	}
b8:
	lh = m.G1
	if base.B2i32(lh == 0)|base.B2i32(g == 33) != 0 {
		goto b9
	}
e:
	lj = m.G1
	if lj == 0 {
		goto ca
	}
cb:
	lk = m.G1
	if base.B2i32(lk == 0)|base.B2i32(g == 34) != 0 {
		goto cc
	}
cd:
	ln = m.G1
	if ln == 0 {
		goto ce
	}
cf:
	m.StepsLeft = b
	return
m:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 92
	fD = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(fD)))
	fE = *(*int32)(unsafe.Add(a, uint32(z)))
	fF = *(*int32)(unsafe.Add(a, uint32(z)+8))
	fG = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(z)+16))
	fI = *(*int32)(unsafe.Add(a, uint32(z)+20))
	fJ = *(*int32)(unsafe.Add(a, uint32(z)+24))
	fK = *(*int32)(unsafe.Add(a, uint32(z)+28))
	fL = *(*int32)(unsafe.Add(a, uint32(z)+32))
	fM = *(*int32)(unsafe.Add(a, uint32(z)+36))
	fN = *(*int32)(unsafe.Add(a, uint32(z)+40))
	fO = *(*int32)(unsafe.Add(a, uint32(z)+44))
	fP = *(*int32)(unsafe.Add(a, uint32(z)+48))
	fQ = *(*int32)(unsafe.Add(a, uint32(z)+52))
	fR = *(*int32)(unsafe.Add(a, uint32(z)+56))
	fS = *(*int32)(unsafe.Add(a, uint32(z)+60))
	fT = *(*int32)(unsafe.Add(a, uint32(z)+64))
	fU = *(*int32)(unsafe.Add(a, uint32(z)+68))
	fV = *(*int32)(unsafe.Add(a, uint32(z)+72))
	fW = *(*int32)(unsafe.Add(a, uint32(z)+76))
	fX = *(*int32)(unsafe.Add(a, uint32(z)+80))
	fY = *(*int32)(unsafe.Add(a, uint32(z)+84))
	fZ = *(*int32)(unsafe.Add(a, uint32(z)+88))
	f0 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c = fE
	aJ = f0
	P = fF
	aK = fG
	B = fH
	ad = fI
	aL = fJ
	I = fK
	bw = fL
	Z = fM
	bx = fN
	cV = fO
	cW = fP
	ar = fQ
	cX = fR
	cY = fS
	cZ = fT
	ae = fU
	c0 = fV
	c1 = fW
	c2 = fX
	c3 = fY
	c4 = fZ
	goto n
a:
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = t
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly + 4
	lz = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = aL
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = bw
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = Z
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+52)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(A)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+64)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+72)) = Q
	*(*int32)(unsafe.Add(a, uint32(A)+76)) = R
	*(*int32)(unsafe.Add(a, uint32(A)+80)) = bF
	*(*int32)(unsafe.Add(a, uint32(A)+84)) = bG
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = bH
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC + 92
	m.StepsLeft = b
	return
o:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	g = f7
	goto p
q:
	f9 = m.G0
	c5 = f9 - 192
	m.G0 = c5
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if ga&16 == 0 {
		goto cg
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+8)))
	by = aM + 24
	bz = aM + 16
	bA = aM
	bB = aM + 20
ch:
	gb = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	gd = *(*int32)(unsafe.Add(a, uint32(by)))
	ge = *(*int32)(unsafe.Add(a, uint32(bz)))
	gf = *(*int32)(unsafe.Add(a, uint32(bB)))
	aN = bA + 44
	bC = bB
	bD = by
	f = c5
	aO = bz
	bE = bA
	Q = gb
	R = gc
	bF = gd
	bG = ge
	bH = gf
	goto r
cg:
	by = 24
	bz = 16
	bA = 0
	bB = 20
	goto ch
s:
	m.StepsLeft = b - 1
	gh = Fn5412(m, aN, 36)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		h = c
		i = aN
		j = P
		k = B
		l = bx
		n = bC
		o = bD
		p = ar
		q = aO
		r = bE
		s = ae
		t = 0
		goto a
	}
	u = gh
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(u))) = 1
	bI = c + 8
	gk = *(*int32)(unsafe.Add(a, uint32(bI)))
	c7 = gk + 68
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = c8 + 1
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9
	fs = 4294967295
	*(*int64)(unsafe.Add(a, uint32(u+24))) = fs
	da = 16
	*(*int64)(unsafe.Add(a, uint32(u+da))) = fs
	*(*int32)(unsafe.Add(a, uint32(u+12))) = c8
	db = 32
	bJ = u + db
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	gm = gl&192 | db
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(gm)
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	dc = gn & da
	if dc == 0 {
		goto ci
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bI)))
	dd = gp + 16
	*(*int32)(unsafe.Add(a, uint32(dd))) = u
	gq = *(*int32)(unsafe.Add(a, uint32(bI)))
	de = dd
	df = gq
cj:
	aP = df + 44
	bK = c9
	bL = de
	bM = bJ
	goto v
ci:
	*(*int32)(unsafe.Add(a, 16)) = u
	de = dc
	df = 0
	goto cj
w:
	m.StepsLeft = b - 1
	gs = Fn5412(m, aP, 36)
	a = m.M
	b = m.StepsLeft
	dg = 1
	gt = m.G1
	if gt == dg {
		h = c
		i = aP
		j = P
		k = B
		l = bK
		n = u
		o = bL
		p = ar
		q = aO
		r = bM
		s = ae
		t = dg
		goto a
	}
	d = gs
	goto x
y:
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	bN = c + 8
	gv = *(*int32)(unsafe.Add(a, uint32(bN)))
	dh = gv + 68
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = di + 1
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj
	ft = 4294967295
	*(*int64)(unsafe.Add(a, uint32(d+24))) = ft
	dk = 16
	*(*int64)(unsafe.Add(a, uint32(d+dk))) = ft
	*(*int32)(unsafe.Add(a, uint32(d+12))) = di
	dl = 32
	dm = d + dl
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	dn = gw&192 | dl
	*(*uint8)(unsafe.Add(a, uint32(dm))) = uint8(dn)
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if gx&dk == 0 {
		goto ck
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(gy+24))) = d
	gz = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = gz
cl:
	bP = dn
	aQ = bO + 44
	bQ = dj
	bR = bO
	goto z
ck:
	*(*int32)(unsafe.Add(a, 24)) = d
	bO = 0
	goto cl
A:
	m.StepsLeft = b - 1
	gB = Fn5412(m, aQ, 36)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		h = c
		i = d
		j = P
		k = B
		l = bP
		n = u
		o = aQ
		p = ar
		q = bQ
		r = bR
		s = ae
		t = 2
		goto a
	}
	e = gB
	goto B
C:
	*(*int64)(unsafe.Add(a, uint32(e))) = 1
	bS = c + 8
	gE = *(*int32)(unsafe.Add(a, uint32(bS)))
	do = gE + 68
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = dp + 1
	*(*int32)(unsafe.Add(a, uint32(do))) = dq
	fu = 4294967295
	*(*int64)(unsafe.Add(a, uint32(e+24))) = fu
	dr = 16
	*(*int64)(unsafe.Add(a, uint32(e+dr))) = fu
	*(*int32)(unsafe.Add(a, uint32(e+12))) = dp
	bT = e + 32
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	gG = gF & 192
	*(*uint8)(unsafe.Add(a, uint32(bT))) = uint8(gG)
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ds = gH & dr
	if ds == 0 {
		goto cm
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bS)))
	dt = gI + 20
	*(*int32)(unsafe.Add(a, uint32(dt))) = e
	gJ = *(*int32)(unsafe.Add(a, uint32(bS)))
	du = dt
	dv = gJ
cn:
	bU = du
	aR = dv + 44
	bV = dq
	bW = bT
	goto D
cm:
	*(*int32)(unsafe.Add(a, 20)) = e
	du = ds
	dv = 0
	goto cn
E:
	m.StepsLeft = b - 1
	gL = Fn5412(m, aR, 36)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		h = c
		i = d
		j = P
		k = B
		l = bU
		n = u
		o = aR
		p = bV
		q = bW
		r = e
		s = ae
		t = 3
		goto a
	}
	w = gL
	goto F
G:
	*(*int64)(unsafe.Add(a, uint32(w))) = 1
	bX = c + 8
	gO = *(*int32)(unsafe.Add(a, uint32(bX)))
	dw = gO + 68
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dx + 1
	fv = 4294967295
	*(*int64)(unsafe.Add(a, uint32(w+24))) = fv
	bY = 16
	*(*int64)(unsafe.Add(a, uint32(w+bY))) = fv
	*(*int32)(unsafe.Add(a, uint32(w+12))) = dx
	dy = w + 32
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	gQ = gP & 192
	*(*uint8)(unsafe.Add(a, uint32(dy))) = uint8(gQ)
	aS = 0
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	gR = base.B2i32(dz&bY == aS)
	if dz&bY == aS {
		goto co
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bX)))
	dA = gS
cp:
	aT = aS
	aU = dA + 44
	bZ = gR
	aV = bX
	goto H
co:
	dA = aS
	goto cp
I:
	m.StepsLeft = b - 1
	gU = Fn5412(m, aU, 36)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		h = c
		i = d
		j = P
		k = B
		l = aT
		n = u
		o = aU
		p = bZ
		q = aV
		r = e
		s = w
		t = 4
		goto a
	}
	x = gU
	goto J
K:
	*(*int64)(unsafe.Add(a, uint32(x))) = 1
	gX = *(*int32)(unsafe.Add(a, uint32(aV)))
	dB = gX + 68
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dC + 1
	fw = 4294967295
	*(*int64)(unsafe.Add(a, uint32(x+24))) = fw
	b0 = 16
	*(*int64)(unsafe.Add(a, uint32(x+b0))) = fw
	*(*int32)(unsafe.Add(a, uint32(x+12))) = dC
	dD = x + 32
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	dE = gY & 192
	*(*uint8)(unsafe.Add(a, uint32(dD))) = uint8(dE)
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	gZ = base.B2i32(dF&b0 == 0)
	if dF&b0 == 0 {
		goto cq
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	dG = g0
cr:
	aW = dG + 44
	b1 = dE
	b2 = gZ
	goto L
cq:
	dG = aT
	goto cr
M:
	m.StepsLeft = b - 1
	g2 = Fn5412(m, aW, 36)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		h = c
		i = d
		j = P
		k = B
		l = aW
		n = u
		o = x
		p = b1
		q = b2
		r = e
		s = w
		t = 5
		goto a
	}
	v = g2
	goto N
O:
	*(*int64)(unsafe.Add(a, uint32(v))) = 1
	b3 = c + 8
	g5 = *(*int32)(unsafe.Add(a, uint32(b3)))
	dH = g5 + 68
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dI + 1
	fx = 4294967295
	*(*int64)(unsafe.Add(a, uint32(v+24))) = fx
	*(*int64)(unsafe.Add(a, uint32(v+16))) = fx
	*(*int32)(unsafe.Add(a, uint32(v+12))) = dI
	dJ = v + 32
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(dJ))))
	g7 = g6 & 192
	*(*uint8)(unsafe.Add(a, uint32(dJ))) = uint8(g7)
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = aX
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = aX
	g8 = *(*int32)(unsafe.Add(a, uint32(b3)))
	dK = g8 + 36
	g9 = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = f + 180
	*(*int32)(unsafe.Add(a, uint32(f)+184)) = g9
	aY = base.B2i32(P&4 == aX)
	aZ = aX
	af = b3
	goto P
Q:
	if aY != 0 {
		dR = aY
		b7 = aZ
		b8 = af
		goto Z
	}
	hb = *(*int32)(unsafe.Add(a, uint32(af)))
	a0 = hb + 44
	goto R
S:
	m.StepsLeft = b - 1
	hd = Fn5412(m, a0, 36)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		h = c
		i = d
		j = a0
		k = B
		l = aZ
		n = u
		o = x
		p = af
		q = v
		r = e
		s = w
		t = 6
		goto a
	}
	J = hd
	goto T
U:
	*(*int64)(unsafe.Add(a, uint32(J))) = 1
	hg = *(*int32)(unsafe.Add(a, uint32(af)))
	dL = hg + 68
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dM + 1
	fy = 4294967295
	*(*int64)(unsafe.Add(a, uint32(J+24))) = fy
	*(*int64)(unsafe.Add(a, uint32(J+16))) = fy
	*(*int32)(unsafe.Add(a, uint32(J+12))) = dM
	b4 = J + 32
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	hi = hh & 192
	*(*uint8)(unsafe.Add(a, uint32(b4))) = uint8(hi)
	*(*int32)(unsafe.Add(a, uint32(f)+128)) = J
	a1 = f + 128
	b5 = b4
	goto V
W:
	dN = 1
	m.StepsLeft = b - 1
	hk = Fn5411(m, c, R, Q, 23, dN, a1)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == dN {
		h = c
		i = d
		j = a1
		k = B
		l = J
		n = u
		o = x
		p = b5
		q = v
		r = e
		s = w
		t = 7
		goto a
	}
	as = hk
	goto X
Y:
	dO = I + 12
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(as+8))) = dP
	*(*int32)(unsafe.Add(a, uint32(dO))) = as
	*(*int32)(unsafe.Add(a, uint32(dP+4))) = as
	b6 = J + 28
	hn = *(*int32)(unsafe.Add(a, uint32(b6)))
	dQ = hn + 1
	*(*int32)(unsafe.Add(a, uint32(b6))) = dQ
	dY = dQ
	S = J
	dZ = b6
	goto ag
aa:
	*(*int32)(unsafe.Add(a, uint32(f)+112)) = u
	a2 = f + 112
	goto ab
ac:
	dS = 1
	m.StepsLeft = b - 1
	hq = Fn5411(m, c, R, Q, 23, dS, a2)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == dS {
		h = c
		i = d
		j = a2
		k = B
		l = b7
		n = u
		o = x
		p = b8
		q = v
		r = e
		s = w
		t = 8
		goto a
	}
	at = hq
	goto ad
ae:
	dT = I + 12
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(at+8))) = dU
	*(*int32)(unsafe.Add(a, uint32(dT))) = at
	*(*int32)(unsafe.Add(a, uint32(dU+4))) = at
	b9 = u + 28
	ht = *(*int32)(unsafe.Add(a, uint32(b9)))
	dV = ht + 1
	*(*int32)(unsafe.Add(a, uint32(b9))) = dV
	dW = dV
	dX = b9
	goto af
ah:
	d0 = x + 32
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	hw = hv | 16
	*(*uint8)(unsafe.Add(a, uint32(d0))) = uint8(hw)
	ca = I + 12
	d1 = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(x+8))) = d1
	*(*int32)(unsafe.Add(a, uint32(ca))) = x
	d2 = d1 + 4
	*(*int32)(unsafe.Add(a, uint32(d2))) = x
	cb = d2
	F = ca
	goto ai
aj:
	d3 = 0
	m.StepsLeft = b - 1
	hy = Fn5408(m, c, R, Q, 14, d3, d3)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		h = c
		i = d
		j = cb
		k = B
		l = S
		n = u
		o = x
		p = F
		q = v
		r = e
		s = w
		t = 9
		goto a
	}
	ag = hy
	goto ak
al:
	d4 = 8
	d5 = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(ag+d4))) = d5
	d6 = 4
	*(*int32)(unsafe.Add(a, uint32(d5+d6))) = ag
	*(*int32)(unsafe.Add(a, uint32(F))) = v
	*(*int32)(unsafe.Add(a, uint32(v+d4))) = ag
	d7 = ag + d6
	*(*int32)(unsafe.Add(a, uint32(d7))) = v
	cc = d7
	goto am
an:
	d8 = 0
	m.StepsLeft = b - 1
	hC = Fn5408(m, c, R, Q, 9, d8, d8)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		h = c
		i = d
		j = cc
		k = B
		l = S
		n = u
		o = x
		p = F
		q = v
		r = e
		s = w
		t = 10
		goto a
	}
	au = hC
	goto ao
ap:
	d9 = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(au+8))) = d9
	*(*int32)(unsafe.Add(a, uint32(F))) = au
	*(*int32)(unsafe.Add(a, uint32(d9+4))) = au
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = u
	a3 = f + 96
	goto aq
ar:
	ea = 1
	m.StepsLeft = b - 1
	hG = Fn5411(m, c, R, Q, 23, ea, a3)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == ea {
		h = c
		i = d
		j = a3
		k = B
		l = S
		n = u
		o = x
		p = F
		q = v
		r = e
		s = w
		t = 11
		goto a
	}
	aa = hG
	goto as
at:
	eb = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(aa+8))) = eb
	*(*int32)(unsafe.Add(a, uint32(eb+4))) = aa
	ec = u + 28
	hJ = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = hJ + 1
	if S == 0 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(aa+4))) = S
	*(*int32)(unsafe.Add(a, uint32(S+8))) = aa
	cd = S
ct:
	ed = 4
	*(*int32)(unsafe.Add(a, uint32(cd+ed))) = d
	*(*int32)(unsafe.Add(a, uint32(d+8))) = cd
	*(*int32)(unsafe.Add(a, uint32(F))) = d
	hK = *(*int32)(unsafe.Add(a, uint32(c+ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(hK+80)))
	a4 = base.B2i32(ee == 0)
	a5 = ee
	goto au
cs:
	cd = aa
	goto ct
av:
	if a4 != 0 {
		bc = a4
		y = B
		av = a5
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	hM = base.B2i32(ah == 0)
	if ah == 0 {
		bc = hM
		y = B
		av = ah
		goto f
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	if hN&32 != 0 {
		goto cu
	}
	hO = *(*int32)(unsafe.Add(a, uint32(ah+20)))
	ce = hO
cv:
	ef = *(*int32)(unsafe.Add(a, uint32(ce+4)))
	hP = base.B2i32(ef == 0)
	if ef == 0 {
		bc = hP
		y = B
		av = ce
		goto f
	}
	m.StepsLeft = b - 1
	Fn5490(m, f+164, Z, B)
	a = m.M
	b = m.StepsLeft
	hQ = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if aK == 150 {
		goto cw
	}
	eg = 16849723
cx:
	a6 = hQ
	a7 = f + 164
	a8 = eg
	goto aw
cu:
	ce = ah + 12
	goto cv
cw:
	eg = 16879080
	goto cx
ax:
	m.StepsLeft = b - 1
	hS = Fn5518(m, c, a6, a7, a8)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		h = c
		i = d
		j = a6
		k = a7
		l = a8
		n = u
		o = x
		p = F
		q = v
		r = e
		s = w
		t = 12
		goto a
	}
	a9 = hS
	goto ay
az:
	if ad != 0 {
		goto cy
	}
	lD = *(*int64)(unsafe.Add(a, uint32(f)+172))
	*(*int64)(unsafe.Add(a, uint32(f)+152)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(f)+164))
	*(*int64)(unsafe.Add(a, uint32(f)+144)) = lE
cz:
	hV = *(*int32)(unsafe.Add(a, uint32(f)+148))
	ba = f + 144
	bb = hV
	goto aA
cy:
	m.StepsLeft = b - 1
	Fn5490(m, f+144, Z, ad)
	a = m.M
	b = m.StepsLeft
	goto cz
aB:
	m.StepsLeft = b - 1
	Fn5519(m, c, I, ba, bb, 0, 16780881, a9)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		h = c
		i = d
		j = ba
		k = bb
		l = a9
		n = u
		o = x
		p = F
		q = v
		r = e
		s = w
		t = 13
		goto a
	}
	goto aC
aD:
	bd = bc
	goto aE
aF:
	eh = hY
	goto aG
aH:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(g == 14) != 0 {
		goto cA
	}
cB:
	goto aI
cA:
	ei = 1
	m.StepsLeft = b - 1
	Fn5438(m, c, ad, I, ei, Z)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == ei {
		h = c
		i = d
		j = bd
		k = y
		l = av
		n = u
		o = x
		p = F
		q = v
		r = e
		s = w
		t = 14
		goto a
	}
	goto cB
aJ:
	cf = I + 12
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(u+8))) = cg
	*(*int32)(unsafe.Add(a, uint32(cf))) = u
	*(*int32)(unsafe.Add(a, uint32(cg+4))) = u
	aw = aK - 148
	ab = cf
	W = cg
	goto aK
aL:
	switch aw {
	case 0:
		goto aP
	default:
		goto g
	case 2:
	}
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn5595(m, c, I, aL, d, w, Z)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		h = c
		i = d
		j = aw
		k = y
		l = ab
		n = u
		o = x
		p = W
		q = v
		r = e
		s = w
		t = 15
		goto a
	}
	goto aO
aQ:
	m.StepsLeft = b - 1
	Fn5595(m, c, I, aL, w, d, Z)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		h = c
		i = d
		j = aw
		k = y
		l = ab
		n = u
		o = x
		p = W
		q = v
		r = e
		s = w
		t = 16
		goto a
	}
	goto g
aR:
	ej = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(w+8))) = ej
	*(*int32)(unsafe.Add(a, uint32(ab))) = w
	*(*int32)(unsafe.Add(a, uint32(ej+4))) = w
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if ia&16 != 0 {
		goto cC
	}
	ch = 0
cD:
	be = ch + 44
	ci = ch
	goto aS
cC:
	ib = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ch = ib
	goto cD
aT:
	m.StepsLeft = b - 1
	id = Fn5412(m, be, 20)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		h = c
		i = d
		j = be
		k = y
		l = ab
		n = ci
		o = x
		p = W
		q = v
		r = e
		s = w
		t = 17
		goto a
	}
	T = id
	goto aU
aV:
	*(*int64)(unsafe.Add(a, uint32(T))) = 3
	*(*int32)(unsafe.Add(a, uint32(T+16))) = -1
	ek = 12
	*(*int32)(unsafe.Add(a, uint32(T+ek))) = x
	el = x + 32
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	em = 8
	ii = ih | em
	*(*uint8)(unsafe.Add(a, uint32(el))) = uint8(ii)
	en = x + 28
	ij = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ij + 1
	cj = I + ek
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(T+em))) = ck
	*(*int32)(unsafe.Add(a, uint32(cj))) = T
	eo = ck + 4
	*(*int32)(unsafe.Add(a, uint32(eo))) = T
	cl = eo
	cm = ck
	X = cj
	goto aW
aX:
	ep = 0
	m.StepsLeft = b - 1
	il = Fn5408(m, c, R, Q, 14, ep, ep)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == 1 {
		h = c
		i = d
		j = cl
		k = y
		l = cm
		n = T
		o = X
		p = W
		q = v
		r = e
		s = w
		t = 18
		goto a
	}
	Y = il
	goto aY
aZ:
	eq = 8
	cn = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y+eq))) = cn
	er = 4
	*(*int32)(unsafe.Add(a, uint32(cn+er))) = Y
	*(*int32)(unsafe.Add(a, uint32(X))) = e
	*(*int32)(unsafe.Add(a, uint32(e+eq))) = Y
	*(*int32)(unsafe.Add(a, uint32(Y+er))) = e
	ax = base.B2i32(bw == 0)
	bf = cn
	goto a0
a1:
	es = io
	goto a2
a3:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(g == 19) != 0 {
		goto cE
	}
	ay = Y
cF:
	is = m.G1
	if is == 0 {
		goto cG
	}
	ev = ax
	ew = bf
cH:
	ex = ev
	ey = ew
	cp = ay
	goto a4
cE:
	et = 0
	m.StepsLeft = b - 1
	iq = Fn5408(m, c, R, Q, 9, et, et)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		h = c
		i = d
		j = ax
		k = y
		l = bf
		n = Y
		o = X
		p = W
		q = v
		r = e
		s = w
		t = 19
		goto a
	}
	ay = iq
	goto cF
cG:
	co = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(ay+8))) = co
	*(*int32)(unsafe.Add(a, uint32(X))) = ay
	eu = co + 4
	*(*int32)(unsafe.Add(a, uint32(eu))) = ay
	ev = eu
	ew = co
	goto cH
a5:
	ez = 1
	cq = e | ez
	*(*int32)(unsafe.Add(a, uint32(f+80))) = cq
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = eA
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = 9
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = cq
	eB = d | ez
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = eB
	bg = f - -64
	C = eB
	D = cq
	az = eA
	goto a6
a7:
	m.StepsLeft = b - 1
	iv = Fn3059(m, 5, bg)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		h = c
		i = d
		j = bg
		k = y
		l = C
		n = cp
		o = D
		p = W
		q = v
		r = e
		s = az
		t = 20
		goto a
	}
	G = iv
	goto a8
a9:
	eC = 28
	eD = d + eC
	iy = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = iy + 1
	eE = d + 32
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	iA = iz | 8
	*(*uint8)(unsafe.Add(a, uint32(eE))) = uint8(iA)
	cr = e + eC
	iB = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = iB + 2
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cs = iC & 16
	aA = cr
	goto ba
bb:
	if cs == 0 {
		goto cI
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c+8)))
	eG = *(*int32)(unsafe.Add(a, uint32(ct+4)))
	iF = base.B2i32(eG != 2)
	if eG != 2 {
		aB = iF
		aC = ct
		goto b
	}
	cu = ct
cJ:
	bh = cu + 4
	cv = cu
	goto bc
cI:
	eF = *(*int32)(unsafe.Add(a, 4))
	iE = base.B2i32(eF == 2)
	if eF == 2 {
		cu = az
		goto cJ
	}
	aB = iE
	aC = az
	goto b
bd:
	iH = m.G1
	if iH == 2 {
		goto cK
	}
	bi = 3
cL:
	iO = m.G1
	iP = m.G1
	if iP == 2 {
		goto cM
	}
	eH = 0
cN:
	if base.B2i32(iO == 0)|base.B2i32(eH == 0) != 0 {
		goto cO
	}
	eJ = bi
cP:
	iY = m.G1
	if iY == 0 {
		goto cQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	i9 = m.G1
	if i9 == 1 {
		h = c
		i = d
		j = bh
		k = y
		l = C
		n = G
		o = D
		p = aA
		q = v
		r = e
		s = cv
		t = 21
		goto a
	}
	L = eL
	goto be
cK:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 4
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	bi = iN
	goto cL
cR:
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = eI
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	eK = 4
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + eK
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = bi
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 + eK
	eL = 0
	goto j
cM:
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS - 4
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	eH = iV
	goto cN
cO:
	eI = 0
	m.StepsLeft = b - 1
	iW = Fn3057(m, eI, bi)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == 1 {
		goto cR
	}
	eJ = iW
	goto cP
cQ:
	eL = eJ
	goto j
bf:
	*(*int32)(unsafe.Add(a, uint32(bh))) = L
	jb = base.B2i32(L == 0)
	if L == 0 {
		aB = jb
		aC = L
		goto b
	}
	cw = L & 3
	if cw != 0 {
		aB = cw
		aC = L
		goto b
	}
	cx = cw
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn4461(m, c, L)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		h = c
		i = d
		j = cx
		k = y
		l = C
		n = G
		o = D
		p = aA
		q = v
		r = e
		s = L
		t = 22
		goto a
	}
	goto bi
bj:
	jf = *(*int32)(unsafe.Add(a, uint32(c+8)))
	jg = *(*int32)(unsafe.Add(a, uint32(jf+4)))
	bj = base.B2i32(G == 0)
	ai = jg
	goto bk
bl:
	if bj != 0 {
		bk = bj
		goto h
	}
	eM = G & 3
	if eM != 0 {
		bk = eM
		goto h
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	cy = ji & 8
	if cy != 0 {
		bk = cy
		goto h
	}
	cz = cy
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn8425(m, G)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		h = c
		i = d
		j = cz
		k = y
		l = C
		n = G
		o = D
		p = aA
		q = v
		r = e
		s = ai
		t = 23
		goto a
	}
	goto bo
bp:
	eN = G + 4
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(eN))) = eO
	cA = eN
	aj = eO
	goto bq
br:
	m.StepsLeft = b - 1
	jn = Fn3071(m, ai, G)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		h = c
		i = d
		j = cA
		k = y
		l = C
		n = G
		o = D
		p = aj
		q = v
		r = e
		s = ai
		t = 24
		goto a
	}
	eP = jn
	goto bs
bt:
	*(*int32)(unsafe.Add(a, uint32(f+48))) = v | 1
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 13
	bl = f + 32
	goto bu
bv:
	m.StepsLeft = b - 1
	jr = Fn3059(m, 5, bl)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		h = c
		i = d
		j = bl
		k = y
		l = C
		n = G
		o = D
		p = aj
		q = v
		r = e
		s = ai
		t = 25
		goto a
	}
	H = jr
	goto bw
bx:
	cB = 28
	eQ = d + cB
	ju = *(*int32)(unsafe.Add(a, uint32(eQ)))
	cC = 1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = ju + cC
	eR = d + 32
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(eR))))
	jw = jv | 8
	*(*uint8)(unsafe.Add(a, uint32(eR))) = uint8(jw)
	cD = e + cB
	jx = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = jx + cC
	cE = v + cB
	jy = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = jy + cC
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cF = jz & 16
	aD = cE
	bm = cD
	goto by
bz:
	if cF == 0 {
		goto cS
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c+8)))
	eT = *(*int32)(unsafe.Add(a, uint32(cG+4)))
	jC = base.B2i32(eT != 2)
	if eT != 2 {
		aE = jC
		al = cG
		aF = aD
		goto c
	}
	cH = cG
cT:
	bn = cH + 4
	ak = cH
	goto bA
cS:
	eS = *(*int32)(unsafe.Add(a, 4))
	jB = base.B2i32(eS == 2)
	if eS == 2 {
		cH = aj
		goto cT
	}
	aE = jB
	al = aj
	aF = aD
	goto c
bB:
	jE = m.G1
	if jE == 2 {
		goto cU
	}
	bo = 3
cV:
	jL = m.G1
	jM = m.G1
	if jM == 2 {
		goto cW
	}
	eU = 0
cX:
	if base.B2i32(jL == 0)|base.B2i32(eU == 0) != 0 {
		goto cY
	}
	eW = bo
cZ:
	jV = m.G1
	if jV == 0 {
		goto c0
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	j6 = m.G1
	if j6 == 1 {
		h = c
		i = d
		j = bn
		k = y
		l = C
		n = H
		o = D
		p = ak
		q = aD
		r = e
		s = bm
		t = 26
		goto a
	}
	N = eY
	goto bC
cU:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 4
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	bo = jK
	goto cV
c1:
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = eV
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	eX = 4
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 + eX
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = bo
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 + eX
	eY = 0
	goto k
cW:
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP - 4
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	eU = jS
	goto cX
cY:
	eV = 0
	m.StepsLeft = b - 1
	jT = Fn3057(m, eV, bo)
	a = m.M
	b = m.StepsLeft
	jU = m.G1
	if jU == 1 {
		goto c1
	}
	eW = jT
	goto cZ
c0:
	eY = eW
	goto k
bD:
	*(*int32)(unsafe.Add(a, uint32(bn))) = N
	j8 = base.B2i32(N == 0)
	if N == 0 {
		aE = j8
		al = ak
		aF = N
		goto c
	}
	cI = N & 3
	if cI != 0 {
		aE = cI
		al = ak
		aF = N
		goto c
	}
	cJ = cI
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn4461(m, c, N)
	a = m.M
	b = m.StepsLeft
	ka = m.G1
	if ka == 1 {
		h = c
		i = d
		j = cJ
		k = y
		l = C
		n = H
		o = D
		p = ak
		q = N
		r = e
		s = bm
		t = 27
		goto a
	}
	goto bG
bH:
	eZ = c + 8
	kc = *(*int32)(unsafe.Add(a, uint32(eZ)))
	kd = *(*int32)(unsafe.Add(a, uint32(kc+4)))
	bp = base.B2i32(H == 0)
	U = eZ
	V = kd
	goto bI
bJ:
	if bp != 0 {
		bq = bp
		goto i
	}
	e0 = H & 3
	if e0 != 0 {
		bq = e0
		goto i
	}
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	cK = kf & 8
	if cK != 0 {
		bq = cK
		goto i
	}
	cL = cK
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn8425(m, H)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		h = c
		i = d
		j = cL
		k = y
		l = C
		n = H
		o = D
		p = al
		q = U
		r = e
		s = V
		t = 28
		goto a
	}
	goto bM
bN:
	e1 = H + 4
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(e1))) = e2
	cM = e1
	am = e2
	goto bO
bP:
	m.StepsLeft = b - 1
	kk = Fn3071(m, V, H)
	a = m.M
	b = m.StepsLeft
	kl = m.G1
	if kl == 1 {
		h = c
		i = d
		j = cM
		k = y
		l = C
		n = H
		o = D
		p = am
		q = U
		r = e
		s = V
		t = 29
		goto a
	}
	e3 = kk
	goto bQ
bR:
	e4 = f + 16
	kn = *(*int32)(unsafe.Add(a, uint32(U)))
	ko = *(*int32)(unsafe.Add(a, uint32(kn+24)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = ko | 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(f))) = 11
	cN = e4
	goto bS
bT:
	m.StepsLeft = b - 1
	kq = Fn3059(m, 5, f)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		h = c
		i = d
		j = cN
		k = y
		l = C
		n = H
		o = D
		p = am
		q = U
		r = e
		s = V
		t = 30
		goto a
	}
	K = kq
	goto bU
bV:
	e5 = 28
	cO = d + e5
	kt = *(*int32)(unsafe.Add(a, uint32(cO)))
	e6 = 1
	*(*int32)(unsafe.Add(a, uint32(cO))) = kt + e6
	e7 = d + 32
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(e7))))
	kv = ku | 8
	*(*uint8)(unsafe.Add(a, uint32(e7))) = uint8(kv)
	e8 = e + e5
	kw = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = kw + e6
	*(*int32)(unsafe.Add(a, uint32(e8))) = e9
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cP = kx & 16
	fa = e9
	aG = cO
	goto bW
bX:
	if cP == 0 {
		goto c2
	}
	ff = c + 8
	kB = *(*int32)(unsafe.Add(a, uint32(ff)))
	kC = *(*int32)(unsafe.Add(a, uint32(kB+24)))
	br = kC + 28
	kD = *(*int32)(unsafe.Add(a, uint32(br)))
	fg = kD + 1
	*(*int32)(unsafe.Add(a, uint32(br))) = fg
	cQ = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(cQ+4)))
	fi = base.B2i32(fh != 2)
	if fh != 2 {
		aH = fi
		aI = fg
		ap = cQ
		aq = br
		goto d
	}
	fj = fi
	cR = cQ
	fk = br
c3:
	cS = fj
	bs = cR + 4
	an = cR
	ao = fk
	goto bY
c2:
	kz = *(*int32)(unsafe.Add(a, 24))
	fb = kz + 28
	kA = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = kA + 1
	*(*int32)(unsafe.Add(a, uint32(fb))) = fc
	fd = *(*int32)(unsafe.Add(a, 4))
	fe = base.B2i32(fd == 2)
	if fd == 2 {
		fj = fe
		cR = am
		fk = e
		goto c3
	}
	aH = fe
	aI = fc
	ap = am
	aq = e
	goto d
bZ:
	kF = m.G1
	if kF == 2 {
		goto c4
	}
	bt = 3
c5:
	kM = m.G1
	kN = m.G1
	if kN == 2 {
		goto c6
	}
	fl = 0
c7:
	if base.B2i32(kM == 0)|base.B2i32(fl == 0) != 0 {
		goto c8
	}
	fn = bt
c9:
	kW = m.G1
	if kW == 0 {
		goto da
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	k7 = m.G1
	if k7 == 1 {
		h = c
		i = cS
		j = bs
		k = y
		l = C
		n = K
		o = aG
		p = an
		q = U
		r = ao
		s = V
		t = 31
		goto a
	}
	O = fp
	goto b0
c4:
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI - 4
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	bt = kL
	goto c5
db:
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = fm
	kZ = m.G2
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	fo = 4
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k1 + fo
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = bt
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 + fo
	fp = 0
	goto l
c6:
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ - 4
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	fl = kT
	goto c7
c8:
	fm = 0
	m.StepsLeft = b - 1
	kU = Fn3057(m, fm, bt)
	a = m.M
	b = m.StepsLeft
	kV = m.G1
	if kV == 1 {
		goto db
	}
	fn = kU
	goto c9
da:
	fp = fn
	goto l
b1:
	*(*int32)(unsafe.Add(a, uint32(bs))) = O
	k9 = base.B2i32(O == 0)
	if O == 0 {
		aH = O
		aI = k9
		ap = an
		aq = ao
		goto d
	}
	cT = O & 3
	if cT != 0 {
		aH = O
		aI = cT
		ap = an
		aq = ao
		goto d
	}
	cU = cT
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn4461(m, c, O)
	a = m.M
	b = m.StepsLeft
	lb = m.G1
	if lb == 1 {
		h = c
		i = O
		j = cU
		k = y
		l = C
		n = K
		o = aG
		p = an
		q = U
		r = ao
		s = V
		t = 32
		goto a
	}
	goto b4
b5:
	fq = c + 8
	ld = *(*int32)(unsafe.Add(a, uint32(fq)))
	le = *(*int32)(unsafe.Add(a, uint32(ld+4)))
	ac = fq
	bu = le
	bv = base.B2i32(K == 0)
	goto b6
b7:
	if bv != 0 {
		goto e
	}
	if K&3 != 0 {
		goto e
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if lg&8 != 0 {
		goto e
	}
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn8425(m, K)
	a = m.M
	b = m.StepsLeft
	li = m.G1
	if li == 1 {
		h = ac
		i = bu
		j = bv
		k = y
		l = C
		n = K
		o = aG
		p = ap
		q = U
		r = aq
		s = V
		t = 33
		goto a
	}
	goto e
ca:
	*(*int32)(unsafe.Add(a, uint32(K+4))) = 0
	goto cb
cc:
	m.StepsLeft = b - 1
	ll = Fn3071(m, bu, K)
	a = m.M
	b = m.StepsLeft
	lm = m.G1
	if lm == 1 {
		h = ac
		i = bu
		j = bv
		k = y
		l = C
		n = K
		o = aG
		p = ap
		q = U
		r = aq
		s = V
		t = 34
		goto a
	}
	goto cd
ce:
	lo = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(lo+16))) = bG
	lp = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(lp+20))) = bH
	lq = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(lq+24))) = bF
	lr = *(*int32)(unsafe.Add(a, uint32(ac)))
	fr = lr + 36
	ls = *(*int32)(unsafe.Add(a, uint32(fr)))
	lt = *(*int32)(unsafe.Add(a, uint32(ls+4)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = lt
	m.G0 = f + 192
	goto cf
}
func Fn5506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	lS = Fn5411(m, ax, b8, ca, 26, gp, c)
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
	Fn4007(m, 16906799, a4)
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
	eu = 16812357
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
	mX = Fn5661(m, a5)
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
	mZ = Fn3986(m, ez, eA, ci, -1, gK, eu, a6)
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
	Fn4461(m, a5, Y)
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
	Fn4155(m, Y)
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
	ns = Fn5415(m, d, h, ba, a7)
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
	n6 = Fn3057(m, he, cv)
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
	op = Fn5512(m, cy, d)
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
	Fn8425(m, K)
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
	Fn6624(m, cA)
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
	o4 = Fn5512(m, cC, d)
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
	Fn8425(m, L)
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
	Fn6624(m, cE)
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
	p2 = Fn3072(m, N, bf)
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
	Fn3061(m, N, cG, bf, e2, e5)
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
	qI = Fn4457(m, cL, 8, cM)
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
	h1 = 17967488
gq:
	fd = h1
	fe = Z + 16
	goto gh
gp:
	h1 = 17967376
	goto gq
gi:
	m.StepsLeft = b - 1
	qO = Fn7444(m, fe, fd, aE)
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
	Fn4794(m, cQ, cR, D)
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
	Fn8425(m, D)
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
	Fn6624(m, cS)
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
	rO = Fn5411(m, d, cU, bk, 26, ik, bl)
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
	rV = Fn5411(m, d, cX, cW, 16, io, cY)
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
	r1 = Fn5408(m, d, cZ, c0, 57, ir, ir)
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
	r9 = Fn5449(m, d, c1, c3, 169, c2, iy, iz, iy)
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
	sh = Fn5411(m, d, br, c4, 48, iG, bs)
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
	so = Fn5415(m, d, bv, bu, 0)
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
	sy = Fn5408(m, d, c7, -1, 14, iX, iX)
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
	sD = Fn5415(m, d, c9, c8, 0)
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
	sM = Fn5411(m, d, bw, de, 26, i9, bx)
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
	sT = Fn5411(m, d, dg, dh, 16, jd, di)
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
	sZ = Fn5408(m, d, dj, dk, 57, jg, jg)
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
	s7 = Fn5449(m, d, dl, dm, 169, dn, jn, jo, jn)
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
	ti = Fn5411(m, d, bC, bD, 26, jB, dq)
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
	tp = Fn5411(m, d, ds, dt, 16, jF, du)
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
	tv = Fn5408(m, d, dv, dw, 57, jI, jI)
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
	tD = Fn5449(m, d, dx, dy, 169, dz, jP, jQ, jP)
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
	tQ = Fn5415(m, d, h, X, 0)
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
	tY = Fn5411(m, d, dG, dI, 26, kd, dJ)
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
	t5 = Fn5415(m, d, h, O, 0)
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
	uc = Fn5411(m, d, dM, dL, 16, kh, dN)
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
	uj = Fn5411(m, d, bP, aO, 26, kk, bQ)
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
	un = Fn5408(m, d, dP, aO, 57, kl, kl)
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
	ur = Fn5415(m, d, h, O, 0)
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
	ux = Fn5449(m, d, dS, dT, 171, 5, ks, kt, ks)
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
	uJ = Fn5411(m, d, bU, dX, 26, kL, bV)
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
	uP = Fn5411(m, d, dZ, d1, 16, kS, d0)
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
	uV = Fn5408(m, d, d2, bW, 57, kT, kT)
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
	u3 = Fn5449(m, d, d3, d4, 169, d5, kV, kW, kV)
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
	va = Fn5411(m, d, d6, d7, 16, k6, d8)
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
	vg = Fn5408(m, d, ea, d9, 57, k9, k9)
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
	vm = Fn5411(m, d, eb, ec, 7, lb, ed)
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
	vs = Fn5449(m, d, ef, ee, 171, 5, le, lf, le)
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
	Fn4461(m, d, b3)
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
func Fn7138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bg, lV, lW, lX, lY, lZ, cx, l6, l7, l8, l9, ma, mb, mc, h, j int32
	var k, i, l, n, o, md, me, mf, mg, mh, mi, mj, mk, ia, ml, mm int32
	var mn, mo, mp, aw, mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB int32
	var mC, mD, mE, mF, mG, an, ib, dj, ic, T, q, id, f, er, U, r int32
	var es, et, Y, p, eu, dk, mH, mI, mJ, mK, mL, mM, mN, s, mO, mP int32
	var ie, gw, c, mQ, mR, gx, ig, dl, ih, ii, ij, ik, il, mS, im, in int32
	var io, mT, ip, iq, mU, mV, gy, ev, gz, ew, ex, ir, gA, ey, is, ez int32
	var cb, cO, gB, it, iu, eA, iv, gC, iw, ix, gD, gE, iy, iz, iA, gF int32
	var eB, eC, eD, eE, eF, eG, gG, eH, gH, X, cy, bo, bp, ax, V, mW int32
	var bq, mX, iB, iC, gI, iD, mY, gJ, gK, eI, gL, mZ, iE, m0, cz, cP int32
	var eJ, m1, iF, iG, m2, m3, ay, m4, iH, m5, eK, cc, m6, m7, iI, m8 int32
	var eL, m9, iJ, na, eM, dm, nb, iK, nc, nd, a2, ne, nf, iL, iM, ng int32
	var eN, dn, do, nh, ni, nj, gM, nk, eO, nl, iN, nm, dp, eP, dq, eQ int32
	var nn, no, iO, np, nq, nr, iP, ns, nt, iQ, eR, gN, gO, nu, eS, nv int32
	var nw, nx, gP, iR, ny, iS, cA, cB, cC, bh, nz, nA, iT, eT, iU, dr int32
	var ds, dt, du, nB, gQ, gR, gS, cd, ce, cf, cg, ch, nC, iV, nD, gT int32
	var iW, cQ, cD, dv, nE, gU, nF, nG, bi, nH, nI, eU, nJ, eV, ci, aW int32
	var az, eW, bj, eX, eY, cj, nK, iX, iY, nL, dw, br, eZ, cE, nM, dx int32
	var nN, e0, iZ, nO, e1, gV, e2, nP, nQ, nR, i0, nS, nT, i1, cR, gW int32
	var cF, nU, i2, i3, e3, nV, dy, e4, e5, i4, nW, i5, i6, e6, cS, e7 int32
	var nX, i7, nY, e8, e9, fa, nZ, n0, n1, i8, i9, gX, dz, n2, n3, gY int32
	var fb, dA, bQ, dB, dC, cG, dD, dE, dF, dG, n4, ja, jb, jc, n5, jd int32
	var je, jf, a3, ao, aF, W, d, ap, e, g, aA, aq, ar, n6, gZ, fc int32
	var dH, n7, fd, n8, n9, fe, oa, ob, oc, jg, jh, cH, od, ji, oe, jj int32
	var dI, bk, of, ff, jk, og, jl, g0, jm, jn, jo, jp, jq, bR, bS, bT int32
	var jr, js, dJ, jt, fg, bU, ju, fh, oh, fi, dK, bs, oi, oj, ok, fj int32
	var ol, om, dL, on, jv, g1, oo, fk, g2, fl, g3, cI, op, jw, jx, fm int32
	var fn, cT, oq, dM, aR, or, os, ot, ck, ou, ov, g4, jy, ow, fo, fp int32
	var fq, ox, oy, jz, oz, oA, oB, jA, jB, fr, oC, fs, jC, jD, jE, jF int32
	var jG, jH, ft, fu, fv, cU, oD, jI, g5, oE, jJ, g6, g7, g8, dN, g9 int32
	var jK, ha, jL, hb, oF, fw, jM, jN, jO, jP, jQ, dO, dP, dQ, cV, dR int32
	var cW, dS, jR, fx, oG, fy, aE, oH, oI, oJ, fz, oK, hc, jS, jT, jU int32
	var aG, aX, aY, aZ, jV, dT, jW, hd, cX, cY, oL, dU, a4, oM, oN, oO int32
	var cl, oP, oQ, he, jX, oR, fA, dV, fB, oS, oT, jY, oU, oV, oW, jZ int32
	var j0, fC, oX, oY, fD, hf, oZ, j1, j2, j3, at, j4, cZ, hg, o0, o1 int32
	var o2, fE, aB, aa, o3, j5, o4, fF, a5, o5, o6, o7, fG, o8, o9, j6 int32
	var pa, fH, fI, pb, pc, j7, pd, pe, pf, j8, j9, hh, pg, fJ, ph, pi int32
	var fK, cJ, pj, pk, pl, fL, pm, pn, po, fM, pp, pq, pr, fN, ps, ka int32
	var kb, fO, cm, bV, pt, pu, fP, pv, pw, px, fQ, py, pz, hi, kc, pA int32
	var dW, fR, dX, pB, kd, pC, pD, pE, fS, pF, ke, pG, hj, kf, kg, hk int32
	var hl, pH, dY, dZ, d0, d1, d2, pI, kh, ki, kj, c0, fT, c1, fU, pJ int32
	var kk, hm, hn, pK, kl, fV, c2, fW, c3, c4, fX, ho, fY, c5, aC, pL int32
	var pM, fZ, pN, f0, f1, pO, km, pP, f2, f3, pQ, pR, pS, kn, ko, kp int32
	var aS, pT, hp, hq, pU, kq, pV, pW, f4, c6, c7, aT, f5, pX, kr, ks int32
	var bW, bX, bY, kt, ku, kv, cn, kw, pY, hr, kx, f6, d3, f7, bt, pZ int32
	var p0, p1, f8, p2, hs, ht, p3, f9, ga, hu, p4, ky, co, gb, hv, p5 int32
	var p6, gc, p7, p8, p9, bu, qa, d4, qb, qc, qd, bZ, qe, qf, kz, kA int32
	var kB, kC, kD, gd, ge, c8, qg, kE, hw, qh, hx, c9, d5, da, d6, d7 int32
	var hy, d8, qi, gf, d9, qj, qk, ql, gg, qm, kF, kG, kH, kI, kJ, kK int32
	var kL, kM, db, dc, dd, de, qn, cK, cL, kN, hz, gh, cp, qo, qp, gi int32
	var qq, qr, qs, bl, qt, ea, qu, qv, qw, bv, qx, qy, kO, hA, hB, qz int32
	var hC, hD, hE, hF, hG, hH, bw, hI, bx, by, bz, qA, bA, bB, kP, eb int32
	var kQ, hJ, df, qB, ec, au, qC, qD, qE, cq, qF, qG, hK, kR, qH, gj int32
	var gk, gl, qI, qJ, kS, qK, qL, qM, kT, kU, dg, qN, gm, kV, hL, cM int32
	var cr, qO, dh, qP, qQ, qR, b0, qS, qT, ab, ac, ad, av, ae, af, ag int32
	var ah, Z, ai, aj, ak, al, am, qU, hM, qV, qW, qX, a6, a7, a8, a9 int32
	var ba, bb, bC, bc, bd, a0, bm, be, as, bD, bn, bE, bF, aU, bG, aH int32
	var bH, bf, bI, qY, qZ, q0, q1, cs, kW, hN, hO, kX, kY, q2, hP, q3 int32
	var q4, q5, gn, kZ, hQ, k0, k1, k2, k3, q6, hR, gp, ed, gq, hS, hT int32
	var q7, ee, hU, gr, k4, k5, hV, gs, k6, ef, ct, di, hW, k7, k8, k9 int32
	var gt, la, hX, lb, lc, hY, hZ, ld, le, lf, lg, lh, h0, eg, eh, ei int32
	var ej, ek, el, em, q8, li, lj, lk, ll, h1, lm, h2, ln, q9, h3, ra int32
	var rb, rc, rd, re, lo, rf, rg, en, lp, rh, ri, rj, rk, rl, rm, rn int32
	var h4, ro, rp, lq, eo, lr, rq, rr, ls, rs, rt, ru, rv, h5, rw, lt int32
	var rx, ry, lu, lv, rz, rA, rB, rC, rD, rE, lw, rF, rG, rH, rI, rJ int32
	var bJ, bK, bL, bM, bN, bO, cu, aV, cv, cw, bP, rK, rL, rM, rN, lx int32
	var ep, ly, lz, h6, lA, lB, rO, lC, rP, rQ, rR, h7, lD, rS, b1, b2 int32
	var b3, b4, b5, b6, b7, a1, b8, b9, ca, rT, rU, rV, rW, eq, lE, lF int32
	var lG, lH, h8, rX, lI, rY, rZ, r0, h9, lJ, r1, lK, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, r2, t, u, v, w, x, y, z, A, B, C int32
	var D, E, F, G, H, I, J, K, L, N, O, P, Q, R, S, r3 int32
	var r4, r5, r6, r7, r8, aD, r9, sa, sb, lL, lM, lN, lO, lP, lQ, lR int32
	var lS, sc, lT, sd, se, sf, sg, sh, si, sj, cN, sk, sl, sm int32
	var lU, gu, gv int64
	bg = 0
	lV = m.G1
	if lV == 2 {
		goto u
	}
	h = l0
	j = l1
	k = l2
	i = l3
	l = l4
	n = l5
	o = bg
v:
	md = m.G1
	me = m.G1
	if me == 2 {
		goto w
	}
	ia = 0
x:
	if base.B2i32(md == 0)|base.B2i32(ia == 0) != 0 {
		goto y
	}
	lT = h
z:
	sd = m.G1
	if sd == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY - 28
	lZ = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l6 = *(*int32)(unsafe.Add(a, uint32(cx)))
	l7 = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	l8 = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	l9 = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	ma = *(*int32)(unsafe.Add(a, uint32(cx)+16))
	mb = *(*int32)(unsafe.Add(a, uint32(cx)+20))
	mc = *(*int32)(unsafe.Add(a, uint32(cx)+24))
	h = l6
	j = l7
	k = l8
	i = l9
	l = ma
	n = mb
	o = mc
	goto v
B:
	se = m.G2
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	*(*int32)(unsafe.Add(a, uint32(sf))) = 0
	sg = m.G2
	sh = m.G2
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	*(*int32)(unsafe.Add(a, uint32(sg))) = si + 4
	sj = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(sj)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = lL
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = lM
	*(*int32)(unsafe.Add(a, uint32(cN)+8)) = lN
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = lO
	*(*int32)(unsafe.Add(a, uint32(cN)+16)) = lP
	*(*int32)(unsafe.Add(a, uint32(cN)+20)) = lQ
	*(*int32)(unsafe.Add(a, uint32(cN)+24)) = lR
	sk = m.G2
	sl = m.G2
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	*(*int32)(unsafe.Add(a, uint32(sk))) = sm + 28
	m.StepsLeft = b
	return 0
w:
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh - 4
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ia = mk
	goto x
y:
	ml = m.G1
	if ml == 2 {
		goto C
	}
	an = i
	ib = bg
	dj = bg
	ic = bg
	T = i
	q = k
	id = bg
	f = h
	er = bg
	U = l
	r = j
	es = bg
	et = bg
	Y = o
	p = n
	eu = bg
	dk = bg
D:
	mH = m.G1
	if mH == 2 {
		goto E
	}
	s = bg
F:
	mO = m.G1
	if mO == 0 {
		goto G
	}
	gw = ib
	c = id
H:
	mQ = m.G1
	if mQ == 0 {
		goto I
	}
	eH = gw
	gH = dj
	X = ic
	cy = er
	bo = es
	bp = et
	ax = eu
	V = dk
J:
	mW = m.G1
	if mW == 0 {
		goto K
	}
	gK = eH
	eI = gH
	gL = cy
L:
	mZ = m.G1
	if mZ == 0 {
		goto M
	}
	cz = gK
	cP = eI
	eJ = gL
N:
	m1 = m.G1
	iF = 0
	if base.B2i32(m1 == iF)|base.B2i32(s == iF) != 0 {
		goto O
	}
	ay = eJ
P:
	m4 = m.G1
	if m4 == 0 {
		goto Q
	}
	eK = bo
	cc = bp
R:
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(s == 1) != 0 {
		goto S
	}
	eL = eK
T:
	m9 = m.G1
	if m9 == 0 {
		goto U
	}
	eM = cz
	dm = eL
V:
	nb = m.G1
	if base.B2i32(nb == 0)|base.B2i32(s == 2) != 0 {
		goto W
	}
	a2 = eM
X:
	ne = m.G1
	if ne == 0 {
		goto Y
	}
	eN = cP
	dn = dm
	do = cc
Z:
	nh = m.G1
	if base.B2i32(nh == 0)|base.B2i32(s == 3) != 0 {
		goto aa
	}
	gM = eN
ab:
	nk = m.G1
	if nk == 0 {
		goto ac
	}
	dp = gM
	eP = dn
	dq = do
	eQ = ax
ad:
	nn = m.G1
	if nn|eQ == 0 {
		goto ae
	}
	np = m.G1
	if base.B2i32(np == 0)|base.B2i32(s == 4) != 0 {
		goto af
	}
	iP = eP
ag:
	ns = m.G1
	if ns == 0 {
		goto ah
	}
	iQ = dp
ai:
	eR = iQ
	gN = iP
	gO = eQ
aj:
	nu = m.G1
	if nu != 0 {
		goto ak
	}
	eS = a2 + gN
al:
	nv = m.G1
	if base.B2i32(nv == 0)|base.B2i32(s == 5) != 0 {
		goto am
	}
	gP = eR
an:
	if gP == 10 {
		goto ao
	}
	iR = ay
ap:
	ny = m.G1
	if ny != 0 {
		goto aq
	}
	iS = iR
ar:
	cA = eS
	cB = dq
	cC = gO
	bh = iS
k:
	nz = m.G1
	if nz == 0 {
		goto as
	}
	eT = a2
	iU = bh
	dr = ay
	ds = cA
	dt = cB
	du = cC
at:
	nB = m.G1
	if nB == 0 {
		goto au
	}
	gS = eT
	cd = iU
	ce = dr
	cf = ds
	cg = dt
	ch = du
o:
	nC = m.G1
	if nC == 0 {
		goto av
	}
	cQ = gS
	cD = q
	dv = r
aw:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(s == 6) != 0 {
		goto ax
	}
	bi = X
ay:
	nH = m.G1
	if nH == 0 {
		goto az
	}
	eV = cQ
	ci = cd
	aW = bi
	az = cD
	eW = ce
	bj = dv
	eX = cf
	eY = cg
	cj = ch
l:
	nK = m.G1
	if nK == 0 {
		goto aA
	}
	dw = eV
	br = eW
	eZ = eX
	cE = eY
aB:
	nM = m.G1
	if nM == 0 {
		goto aC
	}
	dx = eZ
aD:
	nN = m.G1
	if nN == 0 {
		goto aE
	}
	e1 = dw
	gV = ci
	e2 = T
aF:
	nP = m.G1
	if base.B2i32(nP == 0)|base.B2i32(s == 7) != 0 {
		goto aG
	}
	i0 = e2
aH:
	nS = m.G1
	if nS == 0 {
		goto aI
	}
	i1 = e1
aJ:
	cR = i1
	gW = gV
	cF = i0
p:
	nU = m.G1
	if nU == 0 {
		goto aK
	}
	dy = cR
	e4 = gW
	e5 = cF
	i4 = dx
aL:
	nW = m.G1
	if nW == 0 {
		goto aM
	}
	e6 = e4
	cS = U
	e7 = i4
aN:
	nX = m.G1
	if nX == 0 {
		goto aO
	}
	e8 = dy
	e9 = e6
	fa = e5
aP:
	nZ = m.G1
	if base.B2i32(nZ == 0)|base.B2i32(s == 8) != 0 {
		goto aQ
	}
	i8 = fa
aR:
	i9 = e8
	gX = e9
	dz = i8
aS:
	n2 = m.G1
	if n2 == 0 {
		goto aT
	}
	gY = i9
	fb = gX
	dA = aW
	bQ = dz
	dB = az
	dC = br
	cG = cS
	dD = bj
	dE = e7
	dF = cE
	dG = cj
q:
	n4 = m.G1
	if n4 == 0 {
		goto aU
	}
	je = gY
	jf = cG
aV:
	a3 = je
	ao = fb
	aF = dA
	W = bQ
	d = dB
	ap = dC
	e = jf
	g = dD
	aA = dE
	aq = dF
	ar = dG
d:
	n6 = m.G1
	if n6 == 0 {
		goto aW
	}
	fc = an
	dH = a3
aX:
	n7 = m.G1
	if n7 == 0 {
		goto aY
	}
	fd = fc
aZ:
	n8 = m.G1
	if n8 == 0 {
		goto a0
	}
	fe = fd
a1:
	oa = m.G1
	if base.B2i32(oa == 0)|base.B2i32(s == 9) != 0 {
		goto a2
	}
	jg = dH
a3:
	jh = fe
	cH = jg
a4:
	od = m.G1
	if od == 0 {
		goto a5
	}
	dI = jh
	bk = aF
a6:
	of = m.G1
	if of == 0 {
		goto a7
	}
	jq = dI
	bR = ap
	bS = aA
	bT = aq
	jr = Y
a8:
	js = jq
	dJ = cH
	jt = ao
	fg = bk
	bU = W
	ju = jr
	fh = ar
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oh = m.G1
	if oh == 0 {
		goto ba
	}
	fi = js
	dK = jt
	bs = ju
bb:
	oi = m.G1
	if base.B2i32(oi == 0)|base.B2i32(s == 10) != 0 {
		goto bc
	}
	fj = fi
bd:
	ol = m.G1
	if ol == 0 {
		goto be
	}
	fk = fj
	g2 = dK
	fl = fg
	g3 = bU
	cI = fh
bf:
	op = m.G1
	if op|fk == 0 {
		goto bg
	}
	jw = fk
	jx = dJ
	fm = g2
	fn = fl
	cT = g3
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oq = m.G1
	if oq == 0 {
		goto bi
	}
	dM = jw
	aR = jx
bj:
	or = m.G1
	if base.B2i32(or == 0)|base.B2i32(s == 11) != 0 {
		goto bk
	}
	ck = fn
bl:
	ou = m.G1
	if ou == 0 {
		goto bm
	}
	fo = dM
	fp = fm
	fq = ck
bn:
	ox = m.G1
	if ox|fo == 0 {
		goto bo
	}
	oz = m.G1
	if base.B2i32(oz == 0)|base.B2i32(s == 12) != 0 {
		goto bp
	}
	jA = fp
bq:
	jB = fo
	fr = jA
br:
	oC = m.G1
	if oC == 0 {
		goto bs
	}
	jE = jB
	jF = fq
	jG = cT
bt:
	jH = jE
	ft = aR
	fu = fr
	fv = jF
	cU = jG
bu:
	oD = m.G1
	if oD == 0 {
		goto bv
	}
	g5 = jH
bw:
	oE = m.G1
	if oE == 0 {
		ab = g5
		ac = ft
		ad = fu
		av = fv
		ae = cU
		af = d
		ag = bR
		ah = e
		Z = g
		ai = bS
		aj = bT
		ak = bs
		al = cI
		am = V
		goto b
	}
	jJ = g5
	g6 = ft
	g7 = fu
	g8 = fv
	dN = cU
	g9 = bR
	jK = bS
	ha = bT
	jL = bs
	hb = cI
bx:
	oF = m.G1
	if oF == 0 {
		goto by
	}
	jN = jJ
	jO = jK
	jP = jL
bz:
	jQ = jN
	dO = g6
	dP = g7
	dQ = g8
	cV = dN
	dR = g9
	cW = jO
	dS = ha
	jR = jP
	fx = hb
bA:
	oG = m.G1
	if oG == 0 {
		goto bB
	}
	fy = jQ
	aE = jR
bC:
	oH = m.G1
	if base.B2i32(oH == 0)|base.B2i32(s == 13) != 0 {
		goto bD
	}
	fz = fy
bE:
	oK = m.G1
	if oK == 0 {
		goto bF
	}
	jU = fz
	aG = dR
	aX = dS
	aY = fx
	aZ = V
bG:
	jV = jU
	dT = dO
	jW = dP
	hd = dQ
	cX = cV
	cY = cW
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oL = m.G1
	if oL == 0 {
		goto bI
	}
	dU = jV
	a4 = jW
bJ:
	oM = m.G1
	if base.B2i32(oM == 0)|base.B2i32(s == 14) != 0 {
		goto bK
	}
	cl = hd
bL:
	oP = m.G1
	if oP == 0 {
		goto bM
	}
	fA = dU
	dV = dT
	fB = cl
bN:
	oS = m.G1
	if oS|fA == 0 {
		goto bO
	}
	oU = m.G1
	if base.B2i32(oU == 0)|base.B2i32(s == 15) != 0 {
		goto bP
	}
	jZ = fB
bQ:
	j0 = fA
	fC = jZ
bR:
	oX = m.G1
	if oX == 0 {
		goto bS
	}
	fD = j0
	hf = cX
bT:
	oZ = m.G1
	if fD != 0 {
		goto bU
	}
	j1 = 1
bV:
	if j1 != 0 {
		goto bW
	}
	ki = fD
	kj = dV
	c0 = a4
	fT = fC
	c1 = hf
	fU = cY
bX:
	pJ = m.G1
	if pJ == 0 {
		goto bY
	}
	hm = ki
	hn = kj
bZ:
	pK = m.G1
	if pK == 0 {
		ab = hm
		ac = hn
		ad = c0
		av = fT
		ae = c1
		af = d
		ag = aG
		ah = e
		Z = g
		ai = fU
		aj = aX
		ak = aE
		al = aY
		am = aZ
		goto b
	}
	kl = hm
	fV = hn
	c2 = c0
	fW = fT
	c3 = c1
	c4 = aG
	fX = fU
	ho = aX
	fY = aE
	c5 = aY
	aC = aZ
b0:
	pL = m.G1
	if pL == 0 {
		goto b1
	}
	fZ = kl
b2:
	pN = m.G1
	if pN == 0 {
		goto b3
	}
	f0 = fZ
	f1 = ho
b4:
	pO = m.G1
	if pO == 0 {
		goto b5
	}
	f2 = f0
	f3 = fW
b6:
	pQ = m.G1
	if base.B2i32(pQ == 0)|base.B2i32(s == 22) != 0 {
		goto b7
	}
	kn = f1
b8:
	ko = f2
	kp = f3
	aS = kn
b9:
	pT = m.G1
	if pT == 0 {
		goto ca
	}
	f4 = ko
	c6 = fV
	c7 = kp
	aT = fX
	f5 = fY
cb:
	pX = m.G1
	if pX == 0 {
		goto cc
	}
	ks = f4
	bW = c2
	bX = c4
	bY = c5
cd:
	kt = ks
	ku = c6
	kv = c7
	cn = c3
	kw = f5
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pY = m.G1
	if pY == 0 {
		goto cf
	}
	f6 = kt
	d3 = ku
	f7 = kv
	bt = kw
cg:
	pZ = m.G1
	if base.B2i32(pZ == 0)|base.B2i32(s == 23) != 0 {
		goto ch
	}
	f8 = f6
ci:
	p2 = m.G1
	if p2 == 0 {
		goto cj
	}
	f9 = f8
	ga = d3
	hu = f7
ck:
	p4 = m.G1
	if p4|f9 == 0 {
		goto cl
	}
	ky = f9
	co = ga
	gb = hu
	hv = cn
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p5 = m.G1
	if p5 == 0 {
		goto cn
	}
	gc = ky
co:
	p7 = m.G1
	if base.B2i32(p7 == 0)|base.B2i32(s == 24) != 0 {
		goto cp
	}
	bu = hv
cq:
	qa = m.G1
	if qa != 0 {
		goto cr
	}
	d4 = c + 16
cs:
	qb = m.G1
	if base.B2i32(qb == 0)|base.B2i32(s == 25) != 0 {
		goto ct
	}
	bZ = gb
cu:
	qe = m.G1
	if qe == 0 {
		goto cv
	}
	kB = d4
	kC = co
cw:
	kD = kB
	gd = kC
	ge = bZ
	c8 = bu
cx:
	qg = m.G1
	if qg == 0 {
		goto cy
	}
	hw = kD
cz:
	qh = m.G1
	if qh == 0 {
		ab = hw
		ac = gd
		ad = bW
		av = ge
		ae = c8
		af = d
		ag = bX
		ah = e
		Z = g
		ai = aT
		aj = aS
		ak = bt
		al = bY
		am = aC
		goto b
	}
	hx = hw
	c9 = gd
	d5 = bW
	da = ge
	d6 = c8
	d7 = bX
	hy = bt
	d8 = bY
cA:
	qi = m.G1
	if qi == 0 {
		goto cB
	}
	gf = hx
	d9 = hy
cC:
	qj = m.G1
	if base.B2i32(qj == 0)|base.B2i32(s == 26) != 0 {
		goto cD
	}
	gg = gf
cE:
	qm = m.G1
	if qm == 0 {
		goto cF
	}
	kG = gg
cG:
	kH = kG
	kI = c9
	kJ = d5
	kK = da
	kL = d6
	kM = d7
	db = aT
	dc = aS
	dd = d9
	de = d8
cH:
	qn = m.G1
	if qn == 0 {
		goto cI
	}
	cK = kJ
	cL = kM
cJ:
	kN = kH
	hz = kI
	gh = kK
	cp = kL
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qo = m.G1
	if qo == 0 {
		goto cL
	}
	gi = kN
cM:
	qq = m.G1
	if base.B2i32(qq == 0)|base.B2i32(s == 27) != 0 {
		goto cN
	}
	bl = hz
cO:
	qt = m.G1
	if qt != 0 {
		goto cP
	}
	ea = c + 16
cQ:
	qu = m.G1
	if base.B2i32(qu == 0)|base.B2i32(s == 28) != 0 {
		goto cR
	}
	bv = gh
cS:
	qx = m.G1
	if qx == 0 {
		goto cT
	}
	hA = ea
	hB = cp
cU:
	qz = m.G1
	if qz == 0 {
		ab = hA
		ac = bl
		ad = cK
		av = bv
		ae = hB
		af = d
		ag = cL
		ah = e
		Z = g
		ai = db
		aj = dc
		ak = dd
		al = de
		am = aC
		goto b
	}
	hC = hA
	hD = bl
	hE = cK
	hF = bv
	hG = hB
	hH = cL
	bw = db
	hI = dc
	bx = dd
	by = de
	bz = aC
r:
	qA = m.G1
	if qA == 0 {
		goto cV
	}
	bA = hH
	bB = hI
cW:
	kP = hC
	eb = hD
	kQ = hE
	hJ = hF
	df = hG
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qB = m.G1
	if qB == 0 {
		goto cY
	}
	ec = kP
	au = kQ
cZ:
	qC = m.G1
	if base.B2i32(qC == 0)|base.B2i32(s == 29) != 0 {
		goto c0
	}
	cq = hJ
c1:
	qF = m.G1
	if qF == 0 {
		goto c2
	}
	gj = ec
	gk = eb
	gl = cq
c3:
	qI = m.G1
	if qI|gj == 0 {
		goto c4
	}
	qK = m.G1
	if base.B2i32(qK == 0)|base.B2i32(s == 30) != 0 {
		goto c5
	}
	kT = gl
c6:
	kU = gj
	dg = kT
c7:
	qN = m.G1
	if qN == 0 {
		goto c8
	}
	hL = kU
	cM = gk
	cr = df
c9:
	qO = m.G1
	if qO == 0 {
		goto da
	}
	dh = hL
db:
	qP = m.G1
	if base.B2i32(qP == 0)|base.B2i32(s == 31) != 0 {
		goto dc
	}
	b0 = dg
dd:
	qS = m.G1
	if qS == 0 {
		goto de
	}
df:
	ab = dh
	ac = cM
	ad = au
	av = b0
	ae = cr
	af = d
	ag = bA
	ah = e
	Z = g
	ai = bw
	aj = bB
	ak = bx
	al = by
	am = bz
b:
	qU = m.G1
	if qU == 0 {
		goto dg
	}
	a6 = h
	a7 = j
	a8 = k
	a9 = i
	ba = l
	bb = n
	bC = ab
	bc = ac
	bd = ad
	a0 = av
	bm = ae
	be = af
	as = c
	bD = ag
	bn = ah
	bE = Z
	bF = ai
	aU = aj
	bG = ak
	aH = p
	bH = al
	bf = o
	bI = am
e:
	qY = m.G1
	if qY == 0 {
		goto dh
	}
	li = bc
	lj = bd
	lk = bm
	ll = be
	h1 = f
	lm = bD
	h2 = bE
	ln = aU
di:
	q9 = m.G1
	if base.B2i32(q9 == 0)|base.B2i32(s == 32) != 0 {
		goto dj
	}
dk:
	rJ = m.G1
	if rJ == 0 {
		goto dl
	}
	bJ = a6
	bK = a7
	bL = a8
	bM = a9
	bN = ba
	bO = bb
	cu = a0
	aV = as
	cv = bn
	cw = h2
	bP = bf
g:
	rK = m.G1
	if rK == 0 {
		goto dm
	}
	b1 = bJ
	b2 = bK
	b3 = bL
	b4 = bM
	b5 = bN
	b6 = bO
	b7 = cu
	a1 = aV
	b8 = cv
	b9 = cw
	ca = bP
f:
	rT = m.G1
	if rT == 0 {
		goto dn
	}
	lK = b7
do:
	aI = b1
	aJ = b2
	aK = b3
	aL = b4
	aM = b5
	aN = b6
	aO = lK
	aP = a1
	aQ = ca
c:
	r2 = m.G1
	if r2 == 0 {
		goto dp
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	sc = m.G1
	if sc == 1 {
		goto B
	}
	lT = lS
	goto z
C:
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo - 68
	mp = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(mp)))
	mq = *(*int32)(unsafe.Add(a, uint32(aw)))
	mr = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	ms = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	mt = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	mu = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	mv = *(*int32)(unsafe.Add(a, uint32(aw)+24))
	mw = *(*int32)(unsafe.Add(a, uint32(aw)+28))
	mx = *(*int32)(unsafe.Add(a, uint32(aw)+36))
	my = *(*int32)(unsafe.Add(a, uint32(aw)+40))
	mz = *(*int32)(unsafe.Add(a, uint32(aw)+44))
	mA = *(*int32)(unsafe.Add(a, uint32(aw)+48))
	mB = *(*int32)(unsafe.Add(a, uint32(aw)+52))
	mC = *(*int32)(unsafe.Add(a, uint32(aw)+56))
	mD = *(*int32)(unsafe.Add(a, uint32(aw)+60))
	mE = *(*int32)(unsafe.Add(a, uint32(aw)+64))
	mF = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	mG = *(*int32)(unsafe.Add(a, uint32(aw)+32))
	an = ms
	ib = mG
	dj = mx
	ic = my
	T = mt
	q = mr
	id = mz
	f = mq
	er = mA
	U = mu
	r = mF
	es = mB
	et = mC
	Y = mw
	p = mv
	eu = mD
	dk = mE
	goto D
a:
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	*(*int32)(unsafe.Add(a, uint32(r4))) = S
	r5 = m.G2
	r6 = m.G2
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	*(*int32)(unsafe.Add(a, uint32(r5))) = r7 + 4
	r8 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(r8)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = G
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(aD)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(aD)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(aD)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(aD)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(aD)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(aD)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(aD)+48)) = H
	*(*int32)(unsafe.Add(a, uint32(aD)+52)) = K
	*(*int32)(unsafe.Add(a, uint32(aD)+56)) = L
	*(*int32)(unsafe.Add(a, uint32(aD)+60)) = P
	*(*int32)(unsafe.Add(a, uint32(aD)+64)) = R
	r9 = m.G2
	sa = m.G2
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	*(*int32)(unsafe.Add(a, uint32(r9))) = sb + 68
	lL = t
	lM = u
	lN = v
	lO = w
	lP = x
	lQ = y
	lR = Q
	lS = 0
	goto s
E:
	mI = m.G2
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = mK - 4
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	s = mN
	goto F
G:
	mP = m.G0
	ie = mP - 96
	m.G0 = ie
	gw = base.B2i32(p == 0)
	c = ie
	goto H
I:
	if gw != 0 {
		eB = dj
		eC = er
		eD = es
		eE = et
		eF = eu
		eG = dk
		goto m
	}
	mR = *(*int32)(unsafe.Add(a, uint32(f+12)))
	gx = mR + 1
	ig = 4
	if gx <= ig {
		goto dq
	}
	dl = gx
dr:
	ih = *(*int32)(unsafe.Add(a, uint32(p)))
	if ih == 0 {
		goto ds
	}
	if dl <= ih {
		goto dt
	}
	il = p + 8
	mS = *(*int32)(unsafe.Add(a, uint32(il)))
	im = dl << 2
	m.StepsLeft = b - 1
	in = Fn9845(m, mS, im)
	a = m.M
	b = m.StepsLeft
	if in == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(il))) = in
	io = p + 12
	mT = *(*int32)(unsafe.Add(a, uint32(io)))
	m.StepsLeft = b - 1
	ip = Fn9845(m, mT, im)
	a = m.M
	b = m.StepsLeft
	if ip == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(io))) = ip
du:
	*(*int32)(unsafe.Add(a, uint32(p))) = dl
dt:
	*(*int32)(unsafe.Add(a, uint32(p+4))) = gx
	gy = 0
dv:
	if gy != 0 {
		aI = h
		aJ = j
		aK = k
		aL = i
		aM = l
		aN = n
		aO = gy
		aP = c
		aQ = o
		goto c
	}
	ev = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if ev <= 0 {
		eB = dj
		eC = er
		eD = es
		eE = et
		eF = eu
		eG = dk
		goto m
	}
	gz = ev & 3
	ew = *(*int32)(unsafe.Add(a, uint32(p+8)))
	ex = *(*int32)(unsafe.Add(a, uint32(p+12)))
	ir = 0
	if 4 <= uint32(ev) {
		goto dw
	}
	iv = dj
	gC = ir
	iw = dk
dx:
	ix = gC << 2
	gD = ix + ew
	gE = ex + ix
	iy = gz
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iz = -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = iz
	*(*int32)(unsafe.Add(a, uint32(gD))) = iz
	iA = 4
	gF = iy - 1
	if gF != 0 {
		gD = gD + iA
		gE = gE + iA
		iy = gF
		goto dy
	}
	eB = iv
	eC = gF
	eD = ew
	eE = gC
	eF = ex
	eG = iw
m:
	gG = -1
	if uint32(q) < uint32(T) {
		aI = h
		aJ = j
		aK = k
		aL = i
		aM = l
		aN = n
		aO = gG
		aP = c
		aQ = o
		goto c
	}
	if uint32(T) < uint32(r) {
		aI = h
		aJ = j
		aK = k
		aL = i
		aM = l
		aN = n
		aO = gG
		aP = c
		aQ = o
		goto c
	}
	eH = base.B2i32(uint32(q) <= uint32(r))
	gH = eB
	X = gG
	cy = eC
	bo = eD
	bp = eE
	ax = eF
	V = eG
	goto J
dq:
	dl = ig
	goto dr
h:
	iq = p + 8
	mU = *(*int32)(unsafe.Add(a, uint32(iq)))
	m.StepsLeft = b - 1
	Fn9843(m, mU)
	a = m.M
	b = m.StepsLeft
	mV = *(*int32)(unsafe.Add(a, uint32(p+12)))
	m.StepsLeft = b - 1
	Fn9843(m, mV)
	a = m.M
	b = m.StepsLeft
	lU = 0
	*(*int64)(unsafe.Add(a, uint32(iq))) = lU
	*(*int64)(unsafe.Add(a, uint32(p))) = lU
	gy = -5
	goto dv
ds:
	ii = dl << 2
	m.StepsLeft = b - 1
	ij = Fn9842(m, ii)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p+8))) = ij
	m.StepsLeft = b - 1
	ik = Fn9842(m, ii)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p+12))) = ik
	if ij == 0 {
		goto h
	}
	if ik != 0 {
		goto du
	}
	goto h
dw:
	gA = ev & 2147483644
	ey = 0
	is = ir
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ez = ey + ex
	cb = -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = cb
	cO = ey + ew
	*(*int32)(unsafe.Add(a, uint32(cO))) = cb
	gB = 4
	*(*int32)(unsafe.Add(a, uint32(ez+gB))) = cb
	*(*int32)(unsafe.Add(a, uint32(cO+gB))) = cb
	it = 8
	*(*int32)(unsafe.Add(a, uint32(ez+it))) = cb
	*(*int32)(unsafe.Add(a, uint32(cO+it))) = cb
	iu = 12
	*(*int32)(unsafe.Add(a, uint32(ez+iu))) = cb
	*(*int32)(unsafe.Add(a, uint32(cO+iu))) = cb
	eA = is + gB
	if gA != eA {
		ey = ey + 16
		is = eA
		goto dz
	}
	if gz == 0 {
		eB = cO
		eC = gz
		eD = ew
		eE = eA
		eF = ex
		eG = gA
		goto m
	}
	iv = cO
	gC = eA
	iw = gA
	goto dx
K:
	if eH != 0 {
		gS = eH
		cd = gH
		ce = cy
		cf = bo
		cg = bp
		ch = ax
		goto o
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f+84)))
	mX = base.B2i32(bq == 0)
	if bq == 0 {
		gS = bq
		cd = mX
		ce = cy
		cf = bo
		cg = bp
		ch = ax
		goto o
	}
	iB = bq & 4
	if iB != 0 {
		gY = bq
		fb = iB
		dA = X
		bQ = T
		dB = q
		dC = cy
		cG = U
		dD = r
		dE = bo
		dF = bp
		dG = ax
		goto q
	}
	iC = 0
	gI = base.B2i32(bq&1 == iC)
	if gI == iC {
		goto dA
	}
	gJ = bq & 8
	if gJ != 0 {
		eV = bq
		ci = q
		aW = X
		az = q
		eW = gJ
		bj = r
		eX = bo
		eY = bp
		cj = ax
		goto l
	}
	gK = bq
	eI = base.B2i32(bq&16 == 0)
	gL = gJ
	goto L
dA:
	iD = base.B2i32(uint32(U) <= uint32(T))
	if iD == 0 {
		goto dB
	}
	mY = base.B2i32(base.B2i32(uint32(r) < uint32(U)) == 0)
	if base.B2i32(uint32(r) < uint32(U)) == 0 {
		a3 = mY
		ao = gI
		aF = X
		W = r
		d = q
		ap = cy
		e = r
		g = r
		aA = bo
		aq = bp
		ar = ax
		goto d
	}
	aI = h
	aJ = j
	aK = k
	aL = i
	aM = l
	aN = n
	aO = X
	aP = c
	aQ = o
	goto c
dB:
	if T != r {
		aI = h
		aJ = j
		aK = k
		aL = i
		aM = l
		aN = n
		aO = X
		aP = c
		aQ = o
		goto c
	}
	a3 = iD
	ao = gI
	aF = X
	W = T
	d = q
	ap = cy
	e = r + 1
	g = r
	aA = bo
	aq = bp
	ar = ax
	goto d
M:
	if eI != 0 {
		eT = gK
		iU = eI
		dr = gL
		ds = bo
		dt = bp
		du = ax
		goto at
	}
	iE = f + 60
	m0 = *(*int32)(unsafe.Add(a, uint32(iE)))
	cz = iE
	cP = q
	eJ = m0
	goto N
O:
	iG = 1
	m.StepsLeft = b - 1
	m2 = Fn7100(m, eJ, r, q, q, iG)
	a = m.M
	b = m.StepsLeft
	m3 = m.G1
	if m3 == iG {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = an
		A = cz
		B = cP
		C = X
		D = T
		E = q
		F = c
		G = f
		H = eJ
		I = U
		J = r
		K = bo
		L = bp
		N = Y
		O = p
		P = ax
		Q = o
		R = V
		S = 0
		goto a
	}
	ay = m2
	goto P
Q:
	iH = *(*int32)(unsafe.Add(a, uint32(cz)))
	m5 = *(*int32)(unsafe.Add(a, uint32(iH+16)))
	eK = m5
	cc = iH
	goto R
S:
	m.StepsLeft = b - 1
	m7 = m.T0[eK].(func(*base.Module, int32, int32, int32) int32)(m, ay, q, cc)
	a = m.M
	b = m.StepsLeft
	iI = 1
	m8 = m.G1
	if m8 == iI {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = an
		A = cz
		B = cP
		C = X
		D = T
		E = q
		F = c
		G = f
		H = ay
		I = U
		J = r
		K = eK
		L = cc
		N = Y
		O = p
		P = ax
		Q = o
		R = V
		S = iI
		goto a
	}
	eL = m7
	goto T
U:
	iJ = base.B2i32(eL == 0)
	if eL == 0 {
		eV = cz
		ci = cP
		aW = X
		az = q
		eW = ay
		bj = r
		eX = iJ
		eY = cc
		cj = ax
		goto l
	}
	na = *(*int32)(unsafe.Add(a, uint32(cz)))
	eM = na
	dm = iJ
	goto V
W:
	iK = 1
	m.StepsLeft = b - 1
	nc = Fn7100(m, eM, r, ay, q, iK)
	a = m.M
	b = m.StepsLeft
	nd = m.G1
	if nd == iK {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = an
		A = eM
		B = cP
		C = X
		D = T
		E = q
		F = c
		G = f
		H = ay
		I = U
		J = r
		K = dm
		L = cc
		N = Y
		O = p
		P = ax
		Q = o
		R = V
		S = 2
		goto a
	}
	a2 = nc
	goto X
Y:
	if a2 == 0 {
		cA = dm
		cB = cc
		cC = ax
		bh = ay
		goto k
	}
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(f+54))))
	if nf&1 == 0 {
		cA = dm
		cB = cc
		cC = ax
		bh = ay
		goto k
	}
	iL = f + 60
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	ng = *(*int32)(unsafe.Add(a, uint32(iM+20)))
	eN = iM
	dn = ng
	do = iL
	goto Z
aa:
	m.StepsLeft = b - 1
	ni = m.T0[dn].(func(*base.Module, int32, int32, int32) int32)(m, a2, q, eN)
	a = m.M
	b = m.StepsLeft
	nj = m.G1
	if nj == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = an
		A = a2
		B = eN
		C = X
		D = T
		E = q
		F = c
		G = f
		H = ay
		I = U
		J = r
		K = dn
		L = do
		N = Y
		O = p
		P = ax
		Q = o
		R = V
		S = 3
		goto a
	}
	gM = ni
	goto ab
ac:
	if gM != 13 {
		cA = dn
		cB = do
		cC = ax
		bh = ay
		goto k
	}
	eO = *(*int32)(unsafe.Add(a, uint32(do)))
	nl = *(*int32)(unsafe.Add(a, uint32(eO+20)))
	iN = *(*int32)(unsafe.Add(a, uint32(eO+8)))
	nm = *(*int32)(unsafe.Add(a, uint32(eO+12)))
	dp = eO
	eP = iN
	dq = nl
	eQ = base.B2i32(iN != nm)
	goto ad
ae:
	no = base.B2i32(uint32(a2) < uint32(q))
	if uint32(a2) < uint32(q) {
		goto dC
	}
	iO = 0
dD:
	eR = dp
	gN = iO
	gO = no
	goto aj
dC:
	iO = eP
	goto dD
af:
	m.StepsLeft = b - 1
	nq = Fn7096(m, a2, q, dp)
	a = m.M
	b = m.StepsLeft
	nr = m.G1
	if nr == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = an
		A = a2
		B = dp
		C = X
		D = T
		E = q
		F = c
		G = f
		H = ay
		I = U
		J = r
		K = eP
		L = dq
		N = Y
		O = p
		P = eQ
		Q = o
		R = V
		S = 4
		goto a
	}
	iP = nq
	goto ag
ah:
	nt = *(*int32)(unsafe.Add(a, uint32(f+60)))
	iQ = nt
	goto ai
ak:
	eS = gN
	goto al
am:
	m.StepsLeft = b - 1
	nw = m.T0[dq].(func(*base.Module, int32, int32, int32) int32)(m, eS, q, eR)
	a = m.M
	b = m.StepsLeft
	nx = m.G1
	if nx == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = an
		A = a2
		B = eR
		C = X
		D = T
		E = q
		F = c
		G = f
		H = ay
		I = U
		J = r
		K = eS
		L = dq
		N = Y
		O = p
		P = gO
		Q = o
		R = V
		S = 5
		goto a
	}
	gP = nw
	goto an
ao:
	iR = a2
	goto ap
aq:
	iS = gP
	goto ar
as:
	nA = base.B2i32(uint32(bh) <= uint32(r))
	if uint32(bh) <= uint32(r) {
		a3 = nA
		ao = bh
		aF = X
		W = T
		d = q
		ap = ay
		e = U
		g = r
		aA = cA
		aq = cB
		ar = cC
		goto d
	}
	iT = base.B2i32(uint32(T) <= uint32(bh))
	if uint32(T) <= uint32(bh) {
		eV = iT
		ci = bh
		aW = X
		az = q
		eW = ay
		bj = r
		eX = cA
		eY = cB
		cj = cC
		goto l
	}
	a3 = iT
	ao = bh
	aF = X
	W = T
	d = q
	ap = ay
	e = U
	g = r
	aA = cA
	aq = cB
	ar = cC
	goto d
au:
	gQ = base.B2i32(uint32(U) <= uint32(T))
	if uint32(U) <= uint32(T) {
		a3 = eT
		ao = gQ
		aF = X
		W = T
		d = q
		ap = dr
		e = U
		g = r
		aA = ds
		aq = dt
		ar = du
		goto d
	}
	gR = eT & 32768
	if gR != 0 {
		gY = gR
		fb = gQ
		dA = X
		bQ = T
		dB = q
		dC = dr
		cG = U
		dD = r
		dE = ds
		dF = dt
		dG = du
		goto q
	}
	a3 = gR
	ao = gQ
	aF = X
	W = T
	d = q
	ap = dr
	e = U
	g = r
	aA = ds
	aq = dt
	ar = du
	goto d
av:
	iV = base.B2i32(q != r)
	if q != r {
		a3 = iV
		ao = cd
		aF = X
		W = T
		d = q
		ap = ce
		e = U
		g = r
		aA = cf
		aq = cg
		ar = ch
		goto d
	}
	nD = *(*int32)(unsafe.Add(a, uint32(f+80)))
	if nD != 0 {
		aI = h
		aJ = j
		aK = k
		aL = i
		aM = l
		aN = n
		aO = X
		aP = c
		aQ = o
		goto c
	}
	gu = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = gu
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = -1
	gT = 18077384
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = gT
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gT
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Y
	iW = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = iW
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = gu
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = gu
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = gu
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = iW
	cQ = iV
	cD = c + 16
	dv = gT
	goto aw
ax:
	gU = 18077384
	m.StepsLeft = b - 1
	nF = Fn7130(m, f, gU, gU, gU, 0, cD)
	a = m.M
	b = m.StepsLeft
	nG = m.G1
	if nG == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = an
		A = cQ
		B = cd
		C = X
		D = T
		E = cD
		F = c
		G = f
		H = ce
		I = U
		J = dv
		K = cf
		L = cg
		N = Y
		O = p
		P = ch
		Q = o
		R = V
		S = 6
		goto a
	}
	bi = nF
	goto ay
az:
	if bi == -23 {
		bJ = h
		bK = j
		bL = k
		bM = i
		bN = l
		bO = n
		cu = bi
		aV = c
		cv = U
		cw = dv
		bP = o
		goto g
	}
	if bi == -1 {
		ab = an
		ac = cQ
		ad = cd
		av = bi
		ae = T
		af = cD
		ag = ce
		ah = U
		Z = dv
		ai = cf
		aj = cg
		ak = Y
		al = ch
		am = V
		goto b
	}
	nI = base.B2i32(bi < 0)
	if bi < 0 {
		a6 = h
		a7 = j
		a8 = k
		a9 = i
		ba = l
		bb = n
		bC = an
		bc = cQ
		bd = cd
		a0 = bi
		bm = T
		be = cD
		as = c
		bD = ce
		bn = U
		bE = nI
		bF = cf
		aU = cg
		bG = Y
		aH = p
		bH = ch
		bf = o
		bI = V
		goto e
	}
	eU = 18077384
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(f+52))))
	if nJ&16 != 0 {
		ab = an
		ac = cQ
		ad = cd
		av = bi
		ae = T
		af = cD
		ag = ce
		ah = eU
		Z = eU
		ai = cf
		aj = cg
		ak = Y
		al = ch
		am = V
		goto b
	}
	b1 = h
	b2 = j
	b3 = k
	b4 = i
	b5 = l
	b6 = n
	b7 = bi
	a1 = c
	b8 = eU
	b9 = eU
	ca = o
	goto f
aA:
	iX = *(*int32)(unsafe.Add(a, uint32(f+88)))
	iY = az - bj
	if uint32(iY) < uint32(iX) {
		aI = h
		aJ = j
		aK = k
		aL = i
		aM = l
		aN = n
		aO = aW
		aP = c
		aQ = o
		goto c
	}
	nL = *(*int32)(unsafe.Add(a, uint32(f+92)))
	dw = iX
	br = nL
	eZ = base.B2i32(uint32(U) <= uint32(T))
	cE = iY
	goto aB
aC:
	if eZ != 0 {
		dy = dw
		e4 = ci
		e5 = T
		i4 = eZ
		goto aL
	}
	dx = base.B2i32(uint32(ci-T) <= uint32(br))
	goto aD
aE:
	if dx != 0 {
		cR = dw
		gW = ci
		cF = T
		goto p
	}
	e0 = ci - br
	iZ = base.B2i32(uint32(az) <= uint32(e0))
	if uint32(az) <= uint32(e0) {
		cR = dw
		gW = iZ
		cF = e0
		goto p
	}
	nO = *(*int32)(unsafe.Add(a, uint32(f+60)))
	e1 = nO
	gV = iZ
	e2 = e0
	goto aF
aG:
	m.StepsLeft = b - 1
	nQ = Fn7098(m, e1, bj, e2, az)
	a = m.M
	b = m.StepsLeft
	nR = m.G1
	if nR == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = an
		A = e1
		B = gV
		C = aW
		D = e2
		E = az
		F = c
		G = f
		H = br
		I = U
		J = bj
		K = dx
		L = cE
		N = Y
		O = p
		P = cj
		Q = o
		R = V
		S = 7
		goto a
	}
	i0 = nQ
	goto aH
aI:
	nT = *(*int32)(unsafe.Add(a, uint32(f+88)))
	i1 = nT
	goto aJ
aK:
	i2 = base.B2i32(uint32(cR) <= uint32(az-U+1))
	if i2 == 0 {
		goto dE
	}
	e3 = U
dF:
	nV = base.B2i32(uint32(cF) <= uint32(e3))
	if uint32(cF) <= uint32(e3) {
		a3 = nV
		ao = i2
		aF = aW
		W = cF
		d = az
		ap = br
		e = e3
		g = bj
		aA = dx
		aq = cE
		ar = cj
		goto d
	}
	aI = h
	aJ = j
	aK = k
	aL = i
	aM = l
	aN = n
	aO = aW
	aP = c
	aQ = o
	goto c
dE:
	if uint32(cE+1) < uint32(cR) {
		aI = h
		aJ = j
		aK = k
		aL = i
		aM = l
		aN = n
		aO = aW
		aP = c
		aQ = o
		goto c
	}
	i3 = az - cR + 1
	if uint32(i3) <= uint32(cF) {
		aI = h
		aJ = j
		aK = k
		aL = i
		aM = l
		aN = n
		aO = aW
		aP = c
		aQ = o
		goto c
	}
	e3 = i3
	goto dF
aM:
	i5 = e4 - br
	if uint32(br) < uint32(e4-U) {
		goto dG
	}
	i6 = U
dH:
	e6 = base.B2i32(uint32(dy) <= uint32(az-e5))
	cS = i6
	e7 = i5
	goto aN
dG:
	i6 = i5
	goto dH
aO:
	if e6 != 0 {
		i9 = dy
		gX = e6
		dz = e5
		goto aS
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(f+60)))
	nY = *(*int32)(unsafe.Add(a, uint32(i7+56)))
	e8 = i7
	e9 = nY
	fa = az - dy
	goto aP
aQ:
	m.StepsLeft = b - 1
	n0 = m.T0[e9].(func(*base.Module, int32, int32, int32, int32) int32)(m, bj, fa, az, e8)
	a = m.M
	b = m.StepsLeft
	n1 = m.G1
	if n1 == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = an
		A = e8
		B = e9
		C = aW
		D = fa
		E = az
		F = c
		G = f
		H = br
		I = cS
		J = bj
		K = e7
		L = cE
		N = Y
		O = p
		P = cj
		Q = o
		R = V
		S = 8
		goto a
	}
	i8 = n0
	goto aR
aT:
	n3 = base.B2i32(uint32(cS) <= uint32(dz))
	if uint32(cS) <= uint32(dz) {
		a3 = n3
		ao = gX
		aF = aW
		W = dz
		d = az
		ap = br
		e = cS
		g = bj
		aA = e7
		aq = cE
		ar = cj
		goto d
	}
	aI = h
	aJ = j
	aK = k
	aL = i
	aM = l
	aN = n
	aO = aW
	aP = c
	aQ = o
	goto c
aU:
	ja = base.B2i32(uint32(bQ) < uint32(cG))
	if ja == 0 {
		goto dI
	}
	jb = base.B2i32(uint32(an) <= uint32(bQ))
	if jb == 0 {
		goto dJ
	}
	je = jb
	jf = bQ + 1
	goto aV
dI:
	a3 = ja
	ao = fb
	aF = dA
	W = bQ
	d = dB
	ap = dC
	e = bQ
	g = dD
	aA = dE
	aq = dF
	ar = dG
	goto d
dJ:
	jc = an + 1
	n5 = base.B2i32(uint32(an) < uint32(cG))
	if uint32(an) < uint32(cG) {
		goto dK
	}
	jd = cG
dL:
	a3 = jc
	ao = n5
	aF = dA
	W = bQ
	d = dB
	ap = dC
	e = jd
	g = dD
	aA = dE
	aq = dF
	ar = dG
	goto d
dK:
	jd = jc
	goto dL
aW:
	gv = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = gv
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Y
	gZ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gZ
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = gv
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = gv
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = gv
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = gZ
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = W
	fc = base.B2i32(uint32(e) <= uint32(W))
	dH = gZ
	goto aX
aY:
	if fc != 0 {
		kl = fc
		fV = dH
		c2 = ao
		fW = aF
		c3 = W
		c4 = ap
		fX = aA
		ho = aq
		fY = Y
		c5 = ar
		aC = V
		goto b0
	}
	fd = base.B2i32(uint32(W) <= uint32(g))
	goto aZ
a0:
	if fd != 0 {
		jh = fd
		cH = dH
		goto a4
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(f+60)))
	fe = n9
	goto a1
a2:
	m.StepsLeft = b - 1
	ob = Fn7099(m, fe, g, W, d)
	a = m.M
	b = m.StepsLeft
	oc = m.G1
	if oc == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = fe
		A = dH
		B = ao
		C = aF
		D = W
		E = d
		F = c
		G = f
		H = ap
		I = e
		J = g
		K = aA
		L = aq
		N = Y
		O = p
		P = ar
		Q = o
		R = V
		S = 9
		goto a
	}
	jg = ob
	goto a3
a5:
	ji = *(*int32)(unsafe.Add(a, uint32(f+76)))
	oe = base.B2i32(ji == 0)
	if ji == 0 {
		hC = oe
		hD = cH
		hE = ao
		hF = aF
		hG = W
		hH = ap
		bw = aA
		hI = aq
		bx = Y
		by = ar
		bz = V
		goto r
	}
	jj = *(*int32)(unsafe.Add(a, uint32(f+376)))
	dI = jj + 1
	bk = jj
	goto a6
a7:
	switch dI {
	case 0:
		jJ = dI
		g6 = cH
		g7 = ao
		g8 = bk
		dN = W
		g9 = ap
		jK = aA
		ha = aq
		jL = Y
		hb = ar
		goto bx
	case 1:
		goto dM
	default:
	}
	og = *(*int32)(unsafe.Add(a, uint32(f+80)))
	if d-W < og {
		ab = dI
		ac = cH
		ad = ao
		av = bk
		ae = W
		af = d
		ag = ap
		ah = e
		Z = g
		ai = aA
		aj = aq
		ak = Y
		al = ar
		am = V
		goto b
	}
	jl = base.B2i32(uint32(d-e) < uint32(bk))
	if uint32(d-e) < uint32(bk) {
		goto dN
	}
	g0 = bk + e
dO:
	jm = base.B2i32(bk == -1)
	if bk == -1 {
		jQ = jm
		dO = cH
		dP = ao
		dQ = bk
		cV = W
		dR = ap
		cW = g0
		dS = aq
		jR = jl
		fx = ar
		goto bA
	}
	jn = jm
	jo = g0
	jp = jl
dP:
	jq = jn
	bR = f + 60
	bS = jo
	bT = f + 52
	jr = jp
	goto a8
dM:
	ff = *(*int32)(unsafe.Add(a, uint32(f+80)))
	jk = base.B2i32(ff <= d-W)
	if ff <= d-W {
		jn = jk
		jo = e
		jp = ff
		goto dP
	}
	ab = jk
	ac = cH
	ad = ao
	av = bk
	ae = W
	af = d
	ag = ap
	ah = e
	Z = g
	ai = e
	aj = aq
	ak = ff
	al = ar
	am = V
	goto b
dN:
	g0 = d
	goto dO
ba:
	fi = c + 12
	dK = c + 4
	bs = c + 8
	goto bb
bc:
	m.StepsLeft = b - 1
	oj = Fn7139(m, f, g, d, bU, bS, fi, bs, dK)
	a = m.M
	b = m.StepsLeft
	ok = m.G1
	if ok == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = fi
		A = dJ
		B = dK
		C = fg
		D = bU
		E = d
		F = c
		G = f
		H = bR
		I = e
		J = g
		K = bS
		L = bT
		N = bs
		O = p
		P = fh
		Q = o
		R = V
		S = 10
		goto a
	}
	fj = oj
	goto bd
be:
	if fj == 0 {
		ab = fj
		ac = dJ
		ad = dK
		av = fg
		ae = bU
		af = d
		ag = bR
		ah = e
		Z = g
		ai = bS
		aj = bT
		ak = bs
		al = fh
		am = V
		goto b
	}
	om = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	on = base.B2i32(uint32(bU) < uint32(dL))
	if uint32(bU) < uint32(dL) {
		goto dQ
	}
	jv = dJ
dR:
	if uint32(bU) < uint32(dL) {
		goto dS
	}
	g1 = bU
dT:
	oo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fk = base.B2i32(uint32(g1) <= uint32(oo))
	g2 = dL
	fl = jv
	g3 = g1
	cI = on
	goto bf
dQ:
	jv = om
	goto dR
dS:
	g1 = dL
	goto dT
bg:
	jH = fk
	ft = fl
	fu = g2
	fv = fl
	cU = g3
	goto bu
bi:
	dM = c + 16
	aR = cT
	goto bj
bk:
	m.StepsLeft = b - 1
	os = Fn7130(m, f, g, d, aR, fn, dM)
	a = m.M
	b = m.StepsLeft
	ot = m.G1
	if ot == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = dM
		A = aR
		B = fm
		C = fn
		D = cT
		E = d
		F = c
		G = f
		H = bR
		I = e
		J = g
		K = bS
		L = bT
		N = bs
		O = p
		P = cI
		Q = o
		R = V
		S = 11
		goto a
	}
	ck = os
	goto bl
bm:
	if ck == -1 {
		goto dU
	}
	if ck == -23 {
		bJ = h
		bK = j
		bL = k
		bM = i
		bN = l
		bO = n
		cu = ck
		aV = c
		cv = e
		cw = g
		bP = o
		goto g
	}
	if ck < 0 {
		a6 = h
		a7 = j
		a8 = k
		a9 = i
		ba = l
		bb = n
		bC = dM
		bc = aR
		bd = fm
		a0 = ck
		bm = cT
		be = d
		as = c
		bD = bR
		bn = e
		bE = g
		bF = bS
		aU = bT
		bG = bs
		aH = p
		bH = cI
		bf = o
		bI = V
		goto e
	}
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if ov&16 == 0 {
		b1 = h
		b2 = j
		b3 = k
		b4 = i
		b5 = l
		b6 = n
		b7 = ck
		a1 = c
		b8 = aR
		b9 = g
		ca = o
		goto f
	}
dU:
	g4 = *(*int32)(unsafe.Add(a, uint32(bR)))
	jy = *(*int32)(unsafe.Add(a, uint32(g4+8)))
	ow = *(*int32)(unsafe.Add(a, uint32(g4+12)))
	fo = base.B2i32(jy != ow)
	fp = jy
	fq = g4
	goto bn
bo:
	oy = base.B2i32(uint32(aR) < uint32(d))
	if uint32(aR) < uint32(d) {
		goto dV
	}
	jz = 0
dW:
	jB = oy
	fr = jz
	goto br
dV:
	jz = fp
	goto dW
bp:
	m.StepsLeft = b - 1
	oA = Fn7096(m, aR, d, fq)
	a = m.M
	b = m.StepsLeft
	oB = m.G1
	if oB == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = fo
		A = aR
		B = fp
		C = fq
		D = cT
		E = d
		F = c
		G = f
		H = bR
		I = e
		J = g
		K = bS
		L = bT
		N = bs
		O = p
		P = cI
		Q = o
		R = V
		S = 12
		goto a
	}
	jA = oA
	goto bq
bs:
	fs = aR + fr
	jC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jD = base.B2i32(uint32(fs) <= uint32(jC))
	if uint32(fs) <= uint32(jC) {
		jw = jD
		jx = aR
		fm = fr
		fn = aR
		cT = fs
		goto bh
	}
	jE = jD
	jF = aR
	jG = fs
	goto bt
bv:
	jI = base.B2i32(uint32(cU) < uint32(e))
	if uint32(cU) < uint32(e) {
		js = jI
		dJ = ft
		jt = fu
		fg = fv
		bU = cU
		ju = bs
		fh = cI
		goto a9
	}
	g5 = jI
	goto bw
by:
	fw = *(*int32)(unsafe.Add(a, uint32(f+80)))
	jM = base.B2i32(d-dN < fw)
	if d-dN < fw {
		ab = jM
		ac = g6
		ad = g7
		av = g8
		ae = dN
		af = d
		ag = g9
		ah = e
		Z = g
		ai = d
		aj = ha
		ak = fw
		al = hb
		am = V
		goto b
	}
	jN = jM
	jO = d
	jP = fw
	goto bz
bB:
	fy = c + 12
	aE = c + 8
	goto bC
bD:
	m.StepsLeft = b - 1
	oI = Fn7139(m, f, g, d, cV, cW, fy, aE, 0)
	a = m.M
	b = m.StepsLeft
	oJ = m.G1
	if oJ == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = fy
		A = dO
		B = dP
		C = dQ
		D = cV
		E = d
		F = c
		G = f
		H = dR
		I = e
		J = g
		K = cW
		L = dS
		N = aE
		O = p
		P = fx
		Q = o
		R = V
		S = 13
		goto a
	}
	fz = oI
	goto bE
bF:
	if fz == 0 {
		ab = fz
		ac = dO
		ad = dP
		av = dQ
		ae = cV
		af = d
		ag = dR
		ah = e
		Z = g
		ai = cW
		aj = dS
		ak = aE
		al = fx
		am = V
		goto b
	}
	hc = f + 85
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(hc))))
	jT = base.B2i32(jS&64 == 0)
	if jS&64 == 0 {
		hC = jT
		hD = dO
		hE = dP
		hF = dQ
		hG = cV
		hH = dR
		bw = cW
		hI = dS
		bx = aE
		by = hc
		bz = V
		goto r
	}
	jU = jT
	aG = f + 60
	aX = f + 54
	aY = hc
	aZ = f + 52
	goto bG
bI:
	dU = c + 16
	a4 = cX
	goto bJ
bK:
	m.StepsLeft = b - 1
	oN = Fn7130(m, f, g, d, a4, dT, dU)
	a = m.M
	b = m.StepsLeft
	oO = m.G1
	if oO == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = dU
		A = dT
		B = a4
		C = hd
		D = cX
		E = d
		F = c
		G = f
		H = aG
		I = e
		J = g
		K = cY
		L = aX
		N = aE
		O = p
		P = aY
		Q = o
		R = aZ
		S = 14
		goto a
	}
	cl = oN
	goto bL
bM:
	if cl == -1 {
		goto dX
	}
	if cl == -23 {
		bJ = h
		bK = j
		bL = k
		bM = i
		bN = l
		bO = n
		cu = cl
		aV = c
		cv = e
		cw = g
		bP = o
		goto g
	}
	if cl < 0 {
		a6 = h
		a7 = j
		a8 = k
		a9 = i
		ba = l
		bb = n
		bC = dU
		bc = dT
		bd = a4
		a0 = cl
		bm = cX
		be = d
		as = c
		bD = aG
		bn = e
		bE = g
		bF = cY
		aU = aX
		bG = aE
		aH = p
		bH = aY
		bf = o
		bI = aZ
		goto e
	}
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if oQ&16 == 0 {
		b1 = h
		b2 = j
		b3 = k
		b4 = i
		b5 = l
		b6 = n
		b7 = cl
		a1 = c
		b8 = a4
		b9 = g
		ca = o
		goto f
	}
dX:
	he = *(*int32)(unsafe.Add(a, uint32(aG)))
	jX = *(*int32)(unsafe.Add(a, uint32(he+8)))
	oR = *(*int32)(unsafe.Add(a, uint32(he+12)))
	fA = base.B2i32(jX != oR)
	dV = jX
	fB = he
	goto bN
bO:
	oT = base.B2i32(uint32(a4) < uint32(d))
	if uint32(a4) < uint32(d) {
		goto dY
	}
	jY = 0
dZ:
	j0 = oT
	fC = jY
	goto bR
dY:
	jY = dV
	goto dZ
bP:
	m.StepsLeft = b - 1
	oV = Fn7096(m, a4, d, fB)
	a = m.M
	b = m.StepsLeft
	oW = m.G1
	if oW == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = fA
		A = dV
		B = a4
		C = fB
		D = cX
		E = d
		F = c
		G = f
		H = aG
		I = e
		J = g
		K = cY
		L = aX
		N = aE
		O = p
		P = aY
		Q = o
		R = aZ
		S = 15
		goto a
	}
	jZ = oV
	goto bQ
bS:
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	fD = oY & 24
	hf = a4 + fC
	goto bT
bU:
	j1 = oZ
	goto bV
bW:
	j2 = fD
	j3 = dV
	at = a4
	j4 = fC
	cZ = hf
	hg = cY
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o0 = m.G1
	if o0 == 0 {
		goto d1
	}
	fE = j2
	aB = j3
	aa = j4
d2:
	o3 = m.G1
	if o3 == 0 {
		goto d3
	}
	fF = fE
	a5 = hg
d4:
	o5 = m.G1
	if base.B2i32(o5 == 0)|base.B2i32(s == 16) != 0 {
		goto d5
	}
	fG = fF
d6:
	o8 = m.G1
	if o8 == 0 {
		goto d7
	}
	fH = fG
	fI = cZ
d8:
	pb = m.G1
	if pb|fH == 0 {
		goto d9
	}
	pd = m.G1
	if base.B2i32(pd == 0)|base.B2i32(s == 17) != 0 {
		goto ea
	}
	j8 = fI
eb:
	j9 = fH
	hh = j8
ec:
	pg = m.G1
	if pg == 0 {
		goto ed
	}
	fK = j9
	cJ = hh
ee:
	pj = m.G1
	if base.B2i32(pj == 0)|base.B2i32(s == 18) != 0 {
		goto ef
	}
	fL = fK
eg:
	pm = m.G1
	if pm == 0 {
		goto eh
	}
	fM = fL
ei:
	pp = m.G1
	if base.B2i32(pp == 0)|base.B2i32(s == 19) != 0 {
		goto ej
	}
	fN = fM
ek:
	ps = m.G1
	if ps == 0 {
		goto el
	}
	kb = fN
em:
	fO = kb
	cm = cJ
	bV = a5
n:
	pt = m.G1
	if pt == 0 {
		goto en
	}
	fP = fO
eo:
	pv = m.G1
	if base.B2i32(pv == 0)|base.B2i32(s == 20) != 0 {
		goto ep
	}
	fQ = fP
eq:
	py = m.G1
	if py == 0 {
		goto er
	}
	dW = fQ
	fR = at
	dX = aa
es:
	pB = m.G1
	if dW != 0 {
		goto et
	}
	kd = 1
eu:
	if kd != 0 {
		goto ev
	}
	ke = dW
ew:
	pG = m.G1
	if pG != 0 {
		goto ex
	}
	if uint32(aB) < uint32(d) {
		goto ey
	}
	hj = 0
ez:
	kf = hj
	kg = aB + hj
eA:
	hk = kf
	hl = kg
eB:
	pH = m.G1
	if pH == 0 {
		goto eC
	}
	dY = hk
	dZ = fR
	d0 = dX
	d1 = hl
	d2 = bV
i:
	pI = m.G1
	if pI != 0 {
		goto eD
	}
	kh = aB
eE:
	ki = dY
	kj = aB
	c0 = dZ
	fT = d0
	c1 = kh
	fU = d2
	goto bX
d1:
	o1 = *(*int32)(unsafe.Add(a, uint32(aG)))
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	fE = base.B2i32(o2&1 == 0)
	aB = cZ
	aa = o1
	goto d2
d3:
	if fE != 0 {
		fO = fE
		cm = cZ
		bV = hg
		goto n
	}
	j5 = aa + 20
	o4 = *(*int32)(unsafe.Add(a, uint32(j5)))
	fF = o4
	a5 = j5
	goto d4
d5:
	m.StepsLeft = b - 1
	o6 = m.T0[fF].(func(*base.Module, int32, int32, int32) int32)(m, at, d, aa)
	a = m.M
	b = m.StepsLeft
	o7 = m.G1
	if o7 == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = fF
		A = aB
		B = at
		C = aa
		D = cZ
		E = d
		F = c
		G = f
		H = aG
		I = e
		J = g
		K = a5
		L = aX
		N = aE
		O = p
		P = aY
		Q = o
		R = aZ
		S = 16
		goto a
	}
	fG = o6
	goto d6
d7:
	o9 = base.B2i32(fG == 10)
	if fG == 10 {
		dY = o9
		dZ = at
		d0 = aa
		d1 = cZ
		d2 = a5
		goto i
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	pa = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	fH = base.B2i32(j6 != pa)
	fI = j6
	goto d8
d9:
	pc = base.B2i32(uint32(at) < uint32(d))
	if uint32(at) < uint32(d) {
		goto eF
	}
	j7 = 0
eG:
	j9 = pc
	hh = j7
	goto ec
eF:
	j7 = fI
	goto eG
ea:
	m.StepsLeft = b - 1
	pe = Fn7096(m, at, d, aa)
	a = m.M
	b = m.StepsLeft
	pf = m.G1
	if pf == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = fH
		A = aB
		B = at
		C = aa
		D = fI
		E = d
		F = c
		G = f
		H = aG
		I = e
		J = g
		K = a5
		L = aX
		N = aE
		O = p
		P = aY
		Q = o
		R = aZ
		S = 17
		goto a
	}
	j8 = pe
	goto eb
ed:
	fJ = at + hh
	ph = base.B2i32(uint32(d) <= uint32(fJ))
	if uint32(d) <= uint32(fJ) {
		fO = ph
		cm = fJ
		bV = a5
		goto n
	}
	pi = *(*int32)(unsafe.Add(a, uint32(a5)))
	fK = pi
	cJ = fJ
	goto ee
ef:
	m.StepsLeft = b - 1
	pk = m.T0[fK].(func(*base.Module, int32, int32, int32) int32)(m, at, d, aa)
	a = m.M
	b = m.StepsLeft
	pl = m.G1
	if pl == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = fK
		A = aB
		B = at
		C = aa
		D = cJ
		E = d
		F = c
		G = f
		H = aG
		I = e
		J = g
		K = a5
		L = aX
		N = aE
		O = p
		P = aY
		Q = o
		R = aZ
		S = 18
		goto a
	}
	fL = pk
	goto eg
eh:
	pn = base.B2i32(fL != 13)
	if fL != 13 {
		fO = pn
		cm = cJ
		bV = a5
		goto n
	}
	po = *(*int32)(unsafe.Add(a, uint32(a5)))
	fM = po
	goto ei
ej:
	m.StepsLeft = b - 1
	pq = m.T0[fM].(func(*base.Module, int32, int32, int32) int32)(m, cJ, d, aa)
	a = m.M
	b = m.StepsLeft
	pr = m.G1
	if pr == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = fM
		A = aB
		B = at
		C = aa
		D = cJ
		E = d
		F = c
		G = f
		H = aG
		I = e
		J = g
		K = a5
		L = aX
		N = aE
		O = p
		P = aY
		Q = o
		R = aZ
		S = 19
		goto a
	}
	fN = pq
	goto ek
el:
	ka = base.B2i32(fN == 10)
	if fN == 10 {
		dY = ka
		dZ = at
		d0 = aa
		d1 = cJ
		d2 = a5
		goto i
	}
	kb = ka
	goto em
en:
	pu = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	fP = pu
	goto eo
ep:
	m.StepsLeft = b - 1
	pw = m.T0[fP].(func(*base.Module, int32, int32, int32) int32)(m, at, d, aa)
	a = m.M
	b = m.StepsLeft
	px = m.G1
	if px == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = fP
		A = aB
		B = at
		C = aa
		D = cm
		E = d
		F = c
		G = f
		H = aG
		I = e
		J = g
		K = bV
		L = aX
		N = aE
		O = p
		P = aY
		Q = o
		R = aZ
		S = 20
		goto a
	}
	fQ = pw
	goto eq
er:
	if fQ != 0 {
		dY = fQ
		dZ = at
		d0 = aa
		d1 = cm
		d2 = bV
		goto i
	}
	pz = base.B2i32(uint32(e) <= uint32(aB))
	if uint32(e) <= uint32(aB) {
		dY = pz
		dZ = at
		d0 = aa
		d1 = cm
		d2 = bV
		goto i
	}
	hi = *(*int32)(unsafe.Add(a, uint32(aG)))
	kc = *(*int32)(unsafe.Add(a, uint32(hi+8)))
	pA = *(*int32)(unsafe.Add(a, uint32(hi+12)))
	dW = base.B2i32(kc == pA)
	fR = kc
	dX = hi
	goto es
et:
	kd = pB
	goto eu
ev:
	pC = m.G1
	if base.B2i32(pC == 0)|base.B2i32(s == 21) != 0 {
		goto eH
	}
	fS = dW
eI:
	pF = m.G1
	if pF == 0 {
		hk = fS
		hl = fS + aB
		goto eB
	}
	ke = fS
	goto ew
eH:
	m.StepsLeft = b - 1
	pD = Fn7096(m, aB, d, dX)
	a = m.M
	b = m.StepsLeft
	pE = m.G1
	if pE == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = dW
		A = aB
		B = fR
		C = dX
		D = cm
		E = d
		F = c
		G = f
		H = aG
		I = e
		J = g
		K = bV
		L = aX
		N = aE
		O = p
		P = aY
		Q = o
		R = aZ
		S = 21
		goto a
	}
	fS = pD
	goto eI
ex:
	kf = ke
	kg = cm
	goto eA
ey:
	hj = fR
	goto ez
eC:
	j2 = hk
	j3 = aB
	at = aB
	j4 = dX
	cZ = hl
	hg = bV
	goto d0
eD:
	kh = d1
	goto eE
bY:
	kk = base.B2i32(uint32(c1) < uint32(e))
	if uint32(c1) < uint32(e) {
		jV = kk
		dT = c0
		jW = c0
		hd = fT
		cX = c1
		cY = fU
		goto bH
	}
	hm = kk
	hn = c0
	goto bZ
b1:
	pM = *(*int32)(unsafe.Add(a, uint32(f+76)))
	fZ = base.B2i32(pM == 0)
	goto b2
b3:
	if fZ != 0 {
		kH = fZ
		kI = fV
		kJ = c2
		kK = fW
		kL = c3
		kM = c4
		db = fX
		dc = ho
		dd = fY
		de = c5
		goto cH
	}
	f0 = base.B2i32(uint32(d) <= uint32(e))
	f1 = d
	goto b4
b5:
	if f0 != 0 {
		ko = f0
		kp = fW
		aS = f1
		goto b9
	}
	km = *(*int32)(unsafe.Add(a, uint32(f+60)))
	pP = *(*int32)(unsafe.Add(a, uint32(km+56)))
	f2 = pP
	f3 = km
	goto b6
b7:
	m.StepsLeft = b - 1
	pR = m.T0[f2].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, e, d, f3)
	a = m.M
	b = m.StepsLeft
	pS = m.G1
	if pS == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = f2
		A = fV
		B = c2
		C = f3
		D = c3
		E = d
		F = c
		G = f
		H = c4
		I = e
		J = g
		K = fX
		L = f1
		N = fY
		O = p
		P = c5
		Q = o
		R = aC
		S = 22
		goto a
	}
	kn = pR
	goto b8
ca:
	hp = *(*int32)(unsafe.Add(a, uint32(f+372)))
	hq = d - e
	pU = base.B2i32(uint32(hp) < uint32(hq))
	if uint32(hp) < uint32(hq) {
		goto eJ
	}
	kq = d
eK:
	pV = *(*int32)(unsafe.Add(a, uint32(f+80)))
	pW = *(*int32)(unsafe.Add(a, uint32(f+376)))
	f4 = base.B2i32(pW == -1)
	c6 = hq
	c7 = pV
	aT = kq
	f5 = pU
	goto cb
eJ:
	kq = hp + e
	goto eK
cc:
	if f4 != 0 {
		hx = f4
		c9 = c6
		d5 = c2
		da = c7
		d6 = c3
		d7 = c4
		hy = f5
		d8 = c5
		goto cA
	}
	kr = base.B2i32(c6 < c7)
	if c6 < c7 {
		ab = kr
		ac = c6
		ad = c2
		av = c7
		ae = c3
		af = d
		ag = c4
		ah = e
		Z = g
		ai = aT
		aj = aS
		ak = f5
		al = c5
		am = aC
		goto b
	}
	ks = kr
	bW = f + 60
	bX = f + 52
	bY = f + 376
	goto cd
cf:
	hr = *(*int32)(unsafe.Add(a, uint32(bY)))
	if uint32(hr) < uint32(d-cn) {
		goto eL
	}
	kx = d
eM:
	f6 = kx
	d3 = c + 8
	f7 = hr
	bt = c + 12
	goto cg
eL:
	kx = hr + cn
	goto eM
ch:
	m.StepsLeft = b - 1
	p0 = Fn7140(m, f, g, d, f6, aT, aS, bt, d3)
	a = m.M
	b = m.StepsLeft
	p1 = m.G1
	if p1 == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = f6
		A = d3
		B = bW
		C = f7
		D = cn
		E = d
		F = c
		G = f
		H = bX
		I = e
		J = g
		K = aT
		L = aS
		N = bt
		O = p
		P = bY
		Q = o
		R = aC
		S = 23
		goto a
	}
	f8 = p0
	goto ci
cj:
	if f8 == 0 {
		ab = f8
		ac = d3
		ad = bW
		av = f7
		ae = cn
		af = d
		ag = bX
		ah = e
		Z = g
		ai = aT
		aj = aS
		ak = bt
		al = bY
		am = aC
		goto b
	}
	hs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(hs) < uint32(cn) {
		goto eN
	}
	ht = cn
eO:
	p3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f9 = base.B2i32(uint32(p3) <= uint32(ht))
	ga = ht
	hu = hs
	goto ck
eN:
	ht = hs
	goto eO
cl:
	kD = f9
	gd = ga
	ge = hu
	c8 = ga
	goto cx
cn:
	p6 = *(*int32)(unsafe.Add(a, uint32(bW)))
	gc = p6
	goto co
cp:
	m.StepsLeft = b - 1
	p8 = Fn7099(m, gc, g, co, d)
	a = m.M
	b = m.StepsLeft
	p9 = m.G1
	if p9 == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = gc
		A = co
		B = bW
		C = gb
		D = hv
		E = d
		F = c
		G = f
		H = bX
		I = e
		J = g
		K = aT
		L = aS
		N = bt
		O = p
		P = bY
		Q = o
		R = aC
		S = 24
		goto a
	}
	bu = p8
	goto cq
cr:
	d4 = gc
	goto cs
ct:
	m.StepsLeft = b - 1
	qc = Fn7130(m, f, g, d, co, bu, d4)
	a = m.M
	b = m.StepsLeft
	qd = m.G1
	if qd == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = d4
		A = co
		B = bW
		C = gb
		D = bu
		E = d
		F = c
		G = f
		H = bX
		I = e
		J = g
		K = aT
		L = aS
		N = bt
		O = p
		P = bY
		Q = o
		R = aC
		S = 25
		goto a
	}
	bZ = qc
	goto cu
cv:
	if bZ == -1 {
		goto eP
	}
	if bZ == -23 {
		bJ = h
		bK = j
		bL = k
		bM = i
		bN = l
		bO = n
		cu = bZ
		aV = c
		cv = e
		cw = g
		bP = o
		goto g
	}
	if bZ < 0 {
		a6 = h
		a7 = j
		a8 = k
		a9 = i
		ba = l
		bb = n
		bC = d4
		bc = co
		bd = bW
		a0 = bZ
		bm = bu
		be = d
		as = c
		bD = bX
		bn = e
		bE = g
		bF = aT
		aU = aS
		bG = bt
		aH = p
		bH = bY
		bf = o
		bI = aC
		goto e
	}
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if qf&16 == 0 {
		b1 = h
		b2 = j
		b3 = k
		b4 = i
		b5 = l
		b6 = n
		b7 = bZ
		a1 = c
		b8 = co
		b9 = g
		ca = o
		goto f
	}
eP:
	kz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	kA = base.B2i32(uint32(kz) <= uint32(bu))
	if uint32(kz) <= uint32(bu) {
		ky = kA
		co = bu
		gb = bZ
		hv = bu
		goto cm
	}
	kB = kA
	kC = bu
	goto cw
cy:
	kE = base.B2i32(uint32(e) <= uint32(c8))
	if uint32(e) <= uint32(c8) {
		kt = kE
		ku = gd
		kv = ge
		cn = c8
		kw = bt
		goto ce
	}
	hw = kE
	goto cz
cB:
	if c9 < da {
		ab = hx
		ac = c9
		ad = d5
		av = da
		ae = d6
		af = d
		ag = d7
		ah = e
		Z = g
		ai = aT
		aj = aS
		ak = hy
		al = d8
		am = aC
		goto b
	}
	gf = c + 12
	d9 = c + 8
	goto cC
cD:
	m.StepsLeft = b - 1
	qk = Fn7140(m, f, g, d, d, aT, aS, gf, d9)
	a = m.M
	b = m.StepsLeft
	ql = m.G1
	if ql == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = gf
		A = c9
		B = d5
		C = da
		D = d6
		E = d
		F = c
		G = f
		H = d7
		I = e
		J = g
		K = aT
		L = aS
		N = d9
		O = p
		P = d8
		Q = o
		R = aC
		S = 26
		goto a
	}
	gg = qk
	goto cE
cF:
	kF = base.B2i32(gg == 0)
	if gg == 0 {
		ab = kF
		ac = c9
		ad = d5
		av = da
		ae = d6
		af = d
		ag = d7
		ah = e
		Z = g
		ai = aT
		aj = aS
		ak = d9
		al = d8
		am = aC
		goto b
	}
	kG = kF
	goto cG
cI:
	cK = f + 60
	cL = f + 52
	goto cJ
cL:
	qp = *(*int32)(unsafe.Add(a, uint32(cK)))
	gi = qp
	goto cM
cN:
	m.StepsLeft = b - 1
	qr = Fn7099(m, gi, g, cp, d)
	a = m.M
	b = m.StepsLeft
	qs = m.G1
	if qs == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = gi
		A = hz
		B = cK
		C = gh
		D = cp
		E = d
		F = c
		G = f
		H = cL
		I = e
		J = g
		K = db
		L = dc
		N = dd
		O = p
		P = de
		Q = o
		R = aC
		S = 27
		goto a
	}
	bl = qr
	goto cO
cP:
	ea = gi
	goto cQ
cR:
	m.StepsLeft = b - 1
	qv = Fn7130(m, f, g, d, cp, bl, ea)
	a = m.M
	b = m.StepsLeft
	qw = m.G1
	if qw == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = ea
		A = bl
		B = cK
		C = gh
		D = cp
		E = d
		F = c
		G = f
		H = cL
		I = e
		J = g
		K = db
		L = dc
		N = dd
		O = p
		P = de
		Q = o
		R = aC
		S = 28
		goto a
	}
	bv = qv
	goto cS
cT:
	if bv == -1 {
		goto eQ
	}
	if bv == -23 {
		bJ = h
		bK = j
		bL = k
		bM = i
		bN = l
		bO = n
		cu = bv
		aV = c
		cv = e
		cw = g
		bP = o
		goto g
	}
	if bv < 0 {
		a6 = h
		a7 = j
		a8 = k
		a9 = i
		ba = l
		bb = n
		bC = ea
		bc = bl
		bd = cK
		a0 = bv
		bm = cp
		be = d
		as = c
		bD = cL
		bn = e
		bE = g
		bF = db
		aU = dc
		bG = dd
		aH = p
		bH = de
		bf = o
		bI = aC
		goto e
	}
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	if qy&16 == 0 {
		b1 = h
		b2 = j
		b3 = k
		b4 = i
		b5 = l
		b6 = n
		b7 = bv
		a1 = c
		b8 = cp
		b9 = g
		ca = o
		goto f
	}
eQ:
	kO = base.B2i32(uint32(e) <= uint32(bl))
	if uint32(e) <= uint32(bl) {
		kN = kO
		hz = bl
		gh = bv
		cp = bl
		goto cK
	}
	hA = kO
	hB = bl
	goto cU
cV:
	bA = f + 60
	bB = f + 52
	goto cW
cY:
	ec = c + 16
	au = df
	goto cZ
c0:
	m.StepsLeft = b - 1
	qD = Fn7130(m, f, g, d, au, eb, ec)
	a = m.M
	b = m.StepsLeft
	qE = m.G1
	if qE == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = ec
		A = eb
		B = au
		C = hJ
		D = df
		E = d
		F = c
		G = f
		H = bA
		I = e
		J = g
		K = bw
		L = bB
		N = bx
		O = p
		P = by
		Q = o
		R = bz
		S = 29
		goto a
	}
	cq = qD
	goto c1
c2:
	if cq == -1 {
		goto eR
	}
	if cq == -23 {
		bJ = h
		bK = j
		bL = k
		bM = i
		bN = l
		bO = n
		cu = cq
		aV = c
		cv = e
		cw = g
		bP = o
		goto g
	}
	if cq < 0 {
		a6 = h
		a7 = j
		a8 = k
		a9 = i
		ba = l
		bb = n
		bC = ec
		bc = eb
		bd = au
		a0 = cq
		bm = df
		be = d
		as = c
		bD = bA
		bn = e
		bE = g
		bF = bw
		aU = bB
		bG = bx
		aH = p
		bH = by
		bf = o
		bI = bz
		goto e
	}
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if qG&16 == 0 {
		b1 = h
		b2 = j
		b3 = k
		b4 = i
		b5 = l
		b6 = n
		b7 = cq
		a1 = c
		b8 = au
		b9 = g
		ca = o
		goto f
	}
eR:
	hK = *(*int32)(unsafe.Add(a, uint32(bA)))
	kR = *(*int32)(unsafe.Add(a, uint32(hK+8)))
	qH = *(*int32)(unsafe.Add(a, uint32(hK+12)))
	gj = base.B2i32(kR != qH)
	gk = kR
	gl = hK
	goto c3
c4:
	qJ = base.B2i32(uint32(au) < uint32(d))
	if uint32(au) < uint32(d) {
		goto eS
	}
	kS = 0
eT:
	kU = qJ
	dg = kS
	goto c7
eS:
	kS = gk
	goto eT
c5:
	m.StepsLeft = b - 1
	qL = Fn7096(m, au, d, gl)
	a = m.M
	b = m.StepsLeft
	qM = m.G1
	if qM == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = gj
		A = gk
		B = au
		C = gl
		D = df
		E = d
		F = c
		G = f
		H = bA
		I = e
		J = g
		K = bw
		L = bB
		N = bx
		O = p
		P = by
		Q = o
		R = bz
		S = 30
		goto a
	}
	kT = qL
	goto c6
c8:
	gm = dg + au
	kV = base.B2i32(uint32(gm) < uint32(e))
	if uint32(gm) < uint32(e) {
		kP = kV
		eb = au
		kQ = au
		hJ = dg
		df = gm
		goto cX
	}
	hL = kV
	cM = au
	cr = gm
	goto c9
da:
	if cr != e {
		ab = hL
		ac = cM
		ad = au
		av = dg
		ae = cr
		af = d
		ag = bA
		ah = e
		Z = g
		ai = bw
		aj = bB
		ak = bx
		al = by
		am = bz
		goto b
	}
	dh = c + 16
	goto db
dc:
	m.StepsLeft = b - 1
	qQ = Fn7130(m, f, g, d, cr, cM, dh)
	a = m.M
	b = m.StepsLeft
	qR = m.G1
	if qR == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = dh
		A = cM
		B = au
		C = dg
		D = cr
		E = d
		F = c
		G = f
		H = bA
		I = e
		J = g
		K = bw
		L = bB
		N = bx
		O = p
		P = by
		Q = o
		R = bz
		S = 31
		goto a
	}
	b0 = qQ
	goto dd
de:
	if b0 == -23 {
		bJ = h
		bK = j
		bL = k
		bM = i
		bN = l
		bO = n
		cu = b0
		aV = c
		cv = e
		cw = g
		bP = o
		goto g
	}
	if b0 == -1 {
		ab = dh
		ac = cM
		ad = au
		av = b0
		ae = cr
		af = d
		ag = bA
		ah = e
		Z = g
		ai = bw
		aj = bB
		ak = bx
		al = by
		am = bz
		goto b
	}
	if b0 < 0 {
		a6 = h
		a7 = j
		a8 = k
		a9 = i
		ba = l
		bb = n
		bC = dh
		bc = cM
		bd = au
		a0 = b0
		bm = cr
		be = d
		as = c
		bD = bA
		bn = e
		bE = g
		bF = bw
		aU = bB
		bG = bx
		aH = p
		bH = by
		bf = o
		bI = bz
		goto e
	}
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(f+52))))
	if qT&16 == 0 {
		b1 = h
		b2 = j
		b3 = k
		b4 = i
		b5 = l
		b6 = n
		b7 = b0
		a1 = c
		b8 = e
		b9 = g
		ca = o
		goto f
	}
	goto df
dg:
	hM = -1
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(f+52))))
	if qV&16 == 0 {
		a6 = h
		a7 = j
		a8 = k
		a9 = i
		ba = l
		bb = n
		bC = ab
		bc = ac
		bd = ad
		a0 = hM
		bm = ae
		be = af
		as = c
		bD = ag
		bn = ah
		bE = Z
		bF = ai
		aU = aj
		bG = ak
		aH = p
		bH = al
		bf = o
		bI = am
		goto e
	}
	qW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if qW < 0 {
		a6 = h
		a7 = j
		a8 = k
		a9 = i
		ba = l
		bb = n
		bC = ab
		bc = ac
		bd = ad
		a0 = hM
		bm = ae
		be = af
		as = c
		bD = ag
		bn = ah
		bE = Z
		bF = ai
		aU = aj
		bG = ak
		aH = p
		bH = al
		bf = o
		bI = am
		goto e
	}
	qX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	b1 = h
	b2 = j
	b3 = k
	b4 = i
	b5 = l
	b6 = n
	b7 = hM
	a1 = c
	b8 = qX
	b9 = Z
	ca = o
	goto f
dh:
	qZ = *(*int32)(unsafe.Add(a, uint32(as)+16))
	m.StepsLeft = b - 1
	Fn9843(m, qZ)
	a = m.M
	b = m.StepsLeft
	q0 = *(*int32)(unsafe.Add(a, uint32(as)+76))
	m.StepsLeft = b - 1
	Fn9843(m, q0)
	a = m.M
	b = m.StepsLeft
	q1 = *(*int32)(unsafe.Add(a, uint32(as)+84))
	m.StepsLeft = b - 1
	Fn9843(m, q1)
	a = m.M
	b = m.StepsLeft
	cs = *(*int32)(unsafe.Add(a, uint32(as)+88))
	if cs != 0 {
		goto eU
	}
	hR = bc
	gp = bd
	ed = bm
	gq = be
eV:
	*(*int64)(unsafe.Add(a, uint32(as)+84)) = 0
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(as)+76)) = hS
	hT = base.B2i32(aH == hS)
	if aH == hS {
		eg = hR
		eh = gp
		ei = ed
		ej = gq
		ek = cs
		el = hT
		em = aU
		goto j
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(f+52)))
	if q7&32 == 0 {
		eg = hR
		eh = gp
		ei = ed
		ej = gq
		ek = cs
		el = hT
		em = aU
		goto j
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	if ee <= 0 {
		eg = ee
		eh = gp
		ei = ed
		ej = gq
		ek = cs
		el = hT
		em = aU
		goto j
	}
	hU = ee & 3
	gr = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	k4 = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	k5 = 0
	if 4 <= uint32(ee) {
		goto eW
	}
	la = ed
	hX = k5
	lb = aU
eX:
	lc = hX << 2
	hY = lc + k4
	hZ = lc + gr
	ld = hU
eY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	le = -1
	*(*int32)(unsafe.Add(a, uint32(hY))) = le
	*(*int32)(unsafe.Add(a, uint32(hZ))) = le
	lf = 4
	lg = hY + lf
	lh = hZ + lf
	h0 = ld - 1
	if h0 != 0 {
		hY = lg
		hZ = lh
		ld = h0
		goto eY
	}
	eg = lg
	eh = lh
	ei = la
	ej = h0
	ek = hX
	el = gr
	em = lb
j:
	if a0 != -1100 {
		aI = a6
		aJ = a7
		aK = a8
		aL = a9
		aM = ba
		aN = bb
		aO = a0
		aP = as
		aQ = bf
		goto c
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(as)+52))
	li = eg
	lj = eh
	lk = ei
	ll = ej
	h1 = q8
	lm = ek
	h2 = el
	ln = em
	goto di
eU:
	kW = cs + 4
	hN = *(*int32)(unsafe.Add(a, uint32(kW)))
	if hN != 0 {
		goto eZ
	}
	k0 = bc
	k1 = bd
	k2 = hN
	k3 = be
e0:
	q6 = *(*int32)(unsafe.Add(a, uint32(cs)))
	m.StepsLeft = b - 1
	Fn9843(m, q6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9843(m, cs)
	a = m.M
	b = m.StepsLeft
	hR = k0
	gp = k1
	ed = k2
	gq = k3
	goto eV
eZ:
	hO = 12
	kX = 0
	kY = hN
e1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(cs)))
	hP = hO + q2
	q3 = *(*int32)(unsafe.Add(a, uint32(hP-12)))
	if 0 <= q3 {
		goto e2
	}
	gn = kY
e3:
	kZ = hO + 16
	hQ = kX + 1
	if uint32(hQ) < uint32(gn) {
		hO = kZ
		kX = hQ
		kY = gn
		goto e1
	}
	k0 = kZ
	k1 = hQ
	k2 = gn
	k3 = hP
	goto e0
e2:
	q4 = *(*int32)(unsafe.Add(a, uint32(hP)))
	m.StepsLeft = b - 1
	Fn9843(m, q4)
	a = m.M
	b = m.StepsLeft
	q5 = *(*int32)(unsafe.Add(a, uint32(kW)))
	gn = q5
	goto e3
eW:
	hV = ee & 2147483644
	gs = 0
	k6 = k5
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = gs + k4
	ct = -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = ct
	di = gs + gr
	*(*int32)(unsafe.Add(a, uint32(di))) = ct
	hW = 4
	*(*int32)(unsafe.Add(a, uint32(ef+hW))) = ct
	*(*int32)(unsafe.Add(a, uint32(di+hW))) = ct
	k7 = 8
	*(*int32)(unsafe.Add(a, uint32(ef+k7))) = ct
	*(*int32)(unsafe.Add(a, uint32(di+k7))) = ct
	k8 = 12
	*(*int32)(unsafe.Add(a, uint32(ef+k8))) = ct
	*(*int32)(unsafe.Add(a, uint32(di+k8))) = ct
	k9 = gs + 16
	gt = k6 + hW
	if hV != gt {
		gs = k9
		k6 = gt
		goto e4
	}
	if hU == 0 {
		eg = k9
		eh = ef
		ei = di
		ej = hU
		ek = gt
		el = gr
		em = hV
		goto j
	}
	la = di
	hX = gt
	lb = hV
	goto eX
dj:
	h3 = 0
	ra = m.G1
	if ra == 2 {
		goto e5
	}
	en = h1
	lp = h3
e6:
	rh = m.G1
	if rh == 2 {
		goto e7
	}
	h4 = h3
e8:
	ro = m.G1
	if ro == 0 {
		goto e9
	}
	eo = lp
	lr = h3
fa:
	rq = m.G1
	if rq == 0 {
		goto fb
	}
fc:
	rr = m.G1
	ls = 0
	if base.B2i32(rr == ls)|base.B2i32(h4 == ls) != 0 {
		goto fd
	}
fe:
	rt = m.G1
	if rt == 0 {
		goto ff
	}
fg:
	ru = m.G1
	if ru == 0 {
		goto fh
	}
	h5 = eo
fi:
	rw = m.G1
	if base.B2i32(rw == 0)|base.B2i32(h4 == 1) != 0 {
		goto fj
	}
fk:
	ry = m.G1
	if ry == 0 {
		goto fl
	}
fm:
	rI = m.G1
	if rI == 1 {
		t = a6
		u = a7
		v = a8
		w = a9
		x = ba
		y = bb
		z = bC
		A = li
		B = lj
		C = a0
		D = lk
		E = ll
		F = as
		G = h1
		H = lm
		I = bn
		J = h2
		K = bF
		L = ln
		N = bG
		O = aH
		P = bH
		Q = bf
		R = bI
		S = 32
		goto a
	}
	goto dk
e5:
	rb = m.G2
	rc = m.G2
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	*(*int32)(unsafe.Add(a, uint32(rb))) = rd - 8
	re = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(re)))
	rf = *(*int32)(unsafe.Add(a, uint32(lo)))
	rg = *(*int32)(unsafe.Add(a, uint32(lo)+4))
	en = rf
	lp = rg
	goto e6
t:
	rz = m.G2
	rA = *(*int32)(unsafe.Add(a, uint32(rz)))
	*(*int32)(unsafe.Add(a, uint32(rA))) = lv
	rB = m.G2
	rC = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = rD + 4
	rE = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(rE)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = en
	*(*int32)(unsafe.Add(a, uint32(lw)+4)) = lu
	rF = m.G2
	rG = m.G2
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	*(*int32)(unsafe.Add(a, uint32(rF))) = rH + 8
	goto fm
e7:
	ri = m.G2
	rj = m.G2
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	*(*int32)(unsafe.Add(a, uint32(ri))) = rk - 4
	rl = m.G2
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	h4 = rn
	goto e8
e9:
	rp = m.G0
	lq = rp - 16
	m.G0 = lq
	eo = lq
	lr = base.B2i32(4294967287 < uint32(en-9))
	goto fa
fb:
	if lr != 0 {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = en
	goto fc
fd:
	m.StepsLeft = b - 1
	Fn4007(m, 16905097, eo)
	a = m.M
	b = m.StepsLeft
	rs = m.G1
	if rs == 1 {
		lu = eo
		lv = 0
		goto t
	}
	goto fe
ff:
	base.Wasm_trap_unreachable()
	for {
	}
fh:
	m.StepsLeft = b - 1
	rv = Fn4121(m)
	a = m.M
	b = m.StepsLeft
	h5 = rv
	goto fi
fj:
	m.StepsLeft = b - 1
	Fn4136(m, h5, en)
	a = m.M
	b = m.StepsLeft
	lt = 1
	rx = m.G1
	if rx == lt {
		lu = h5
		lv = lt
		goto t
	}
	goto fk
fl:
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	base.Wasm_trap_unreachable()
	for {
	}
dm:
	rL = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	m.StepsLeft = b - 1
	Fn9843(m, rL)
	a = m.M
	b = m.StepsLeft
	rM = *(*int32)(unsafe.Add(a, uint32(aV)+76))
	m.StepsLeft = b - 1
	Fn9843(m, rM)
	a = m.M
	b = m.StepsLeft
	rN = *(*int32)(unsafe.Add(a, uint32(aV)+84))
	m.StepsLeft = b - 1
	Fn9843(m, rN)
	a = m.M
	b = m.StepsLeft
	lx = -23
	ep = *(*int32)(unsafe.Add(a, uint32(aV)+88))
	if ep == 0 {
		aI = bJ
		aJ = bK
		aK = bL
		aL = bM
		aM = bN
		aN = bO
		aO = lx
		aP = aV
		aQ = bP
		goto c
	}
	ly = ep + 4
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	if lz != 0 {
		goto fn
	}
fo:
	rS = *(*int32)(unsafe.Add(a, uint32(ep)))
	m.StepsLeft = b - 1
	Fn9843(m, rS)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9843(m, ep)
	a = m.M
	b = m.StepsLeft
	aI = bJ
	aJ = bK
	aK = bL
	aL = bM
	aM = bN
	aN = bO
	aO = lx
	aP = aV
	aQ = bP
	goto c
fn:
	h6 = 12
	lA = 0
	lB = lz
fp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rO = *(*int32)(unsafe.Add(a, uint32(ep)))
	lC = h6 + rO
	rP = *(*int32)(unsafe.Add(a, uint32(lC-12)))
	if 0 <= rP {
		goto fq
	}
	h7 = lB
fr:
	lD = lA + 1
	if uint32(lD) < uint32(h7) {
		h6 = h6 + 16
		lA = lD
		lB = h7
		goto fp
	}
	goto fo
fq:
	rQ = *(*int32)(unsafe.Add(a, uint32(lC)))
	m.StepsLeft = b - 1
	Fn9843(m, rQ)
	a = m.M
	b = m.StepsLeft
	rR = *(*int32)(unsafe.Add(a, uint32(ly)))
	h7 = rR
	goto fr
dn:
	rU = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	m.StepsLeft = b - 1
	Fn9843(m, rU)
	a = m.M
	b = m.StepsLeft
	rV = *(*int32)(unsafe.Add(a, uint32(a1)+76))
	m.StepsLeft = b - 1
	Fn9843(m, rV)
	a = m.M
	b = m.StepsLeft
	rW = *(*int32)(unsafe.Add(a, uint32(a1)+84))
	m.StepsLeft = b - 1
	Fn9843(m, rW)
	a = m.M
	b = m.StepsLeft
	eq = *(*int32)(unsafe.Add(a, uint32(a1)+88))
	if eq != 0 {
		goto fs
	}
ft:
	lK = b8 - b9
	goto do
fs:
	lE = eq + 4
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	if lF != 0 {
		goto fu
	}
fv:
	r1 = *(*int32)(unsafe.Add(a, uint32(eq)))
	m.StepsLeft = b - 1
	Fn9843(m, r1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9843(m, eq)
	a = m.M
	b = m.StepsLeft
	goto ft
fu:
	lG = 0
	lH = lF
	h8 = 12
fw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rX = *(*int32)(unsafe.Add(a, uint32(eq)))
	lI = h8 + rX
	rY = *(*int32)(unsafe.Add(a, uint32(lI-12)))
	if 0 <= rY {
		goto fx
	}
	h9 = lH
fy:
	lJ = lG + 1
	if uint32(lJ) < uint32(h9) {
		lG = lJ
		lH = h9
		h8 = h8 + 16
		goto fw
	}
	goto fv
fx:
	rZ = *(*int32)(unsafe.Add(a, uint32(lI)))
	m.StepsLeft = b - 1
	Fn9843(m, rZ)
	a = m.M
	b = m.StepsLeft
	r0 = *(*int32)(unsafe.Add(a, uint32(lE)))
	h9 = r0
	goto fy
dp:
	m.G0 = aP + 96
	lL = aI
	lM = aJ
	lN = aK
	lO = aL
	lP = aM
	lQ = aN
	lR = aQ
	lS = aO
	goto s
A:
	m.StepsLeft = b
	return lT
}
func Fn7846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	qX = Fn6088(m, bt, 5, 16860564, 3377)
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
	q3 = Fn6088(m, bu, 5, 16860564, 3377)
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
	re = Fn7779(m, kt, eG, K)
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
	ri = Fn7596(m, K)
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
	rn = Fn3596(m, K, ao)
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
	rr = Fn3596(m, K, aL)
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
	rw = Fn3596(m, ao, aL)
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
	rD = Fn3604(m, bv, bS, eL, P)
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
	rN = Fn7861(m, eQ, P)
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
	sc = Fn4457(m, eW, 8, 40)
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
	sI = *(*int32)(unsafe.Add(a, _consts[28]))
	eZ = sI
	goto fH
fI:
	hC = 1
	m.StepsLeft = b - 1
	sK = Fn3246(m, eZ, hC, hC)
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
	sZ = Fn4769(m, c8, e0, 6)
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
	s3 = Fn7861(m, e3, P)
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
	s8 = Fn7861(m, e6, P)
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
	te = Fn3606(m, a8, P)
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
	to = Fn7861(m, fa, P)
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
	tt = Fn7861(m, fc, P)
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
	tA = Fn3606(m, bW, P)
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
	tX = Fn4457(m, fh, 8, 40)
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
	ut = *(*int32)(unsafe.Add(a, _consts[28]))
	fk = ut
	goto gk
gl:
	hR = 1
	m.StepsLeft = b - 1
	uv = Fn3246(m, fk, hR, hR)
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
	u1 = *(*int32)(unsafe.Add(a, _consts[28]))
	fm = u1
	goto gz
gA:
	hS = 1
	m.StepsLeft = b - 1
	u3 = Fn3246(m, fm, hS, hS)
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
	vi = Fn4769(m, bY, de, fn)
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
	vm = Fn7861(m, fs, P)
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
	Fn7525(m, aU)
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
	vV = Fn3562(m, aU)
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
	vY = Fn3569(m, h1)
	a = m.M
	b = m.StepsLeft
	mr = vY + 12
	vZ = *(*int32)(unsafe.Add(a, uint32(mr)))
	ms = mr
	mt = vZ
	goto g1
g3:
	m.StepsLeft = b - 1
	Fn7515(m, aU, fz, 0, h3)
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
	wF = Fn4444(m)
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
	Fn4445(m, ia, 16890878, bb)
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
	wK = Fn4586(m, fJ)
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
	Fn4446(m)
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
	w3 = Fn3603(m, bc, L, d)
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
	xe = Fn3606(m, as, ah)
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
	xB = *(*int32)(unsafe.Add(a, _consts[28]))
	fR = xB
	goto hF
hG:
	ik = 1
	m.StepsLeft = b - 1
	xD = Fn3246(m, fR, ik, ik)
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
	yb = Fn4753(m, im, fU, io)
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
	ys = Fn5895(m, bo)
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
	yy = Fn3606(m, aX, ah)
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
	Fn4609(m, al)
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
	Fn3987(m, f3, 16813651, f4)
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
	yM = Fn4604(m, al, f8, f7)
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
	y6 = Fn3562(m, aF)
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
	za = *(*int32)(unsafe.Add(a, uint32(nG<<4)+uint32(_consts[29])))
	iN = za
C:
	nH = iN + 12
	zb = *(*int32)(unsafe.Add(a, uint32(nH)))
	nI = nH
	nJ = zb
	goto di
dk:
	m.StepsLeft = b - 1
	Fn4609(m, gr)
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
	Fn4609(m, gw)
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
	Fn3987(m, gx, 16813627, gy)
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
	zI = Fn4444(m)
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
	Fn4445(m, jg, 16890878, bg)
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
	zN = Fn4586(m, gK)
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
	Fn4446(m)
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
	z6 = Fn3603(m, am, L, d)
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
	Ag = Fn3606(m, av, ad)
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
	AC = *(*int32)(unsafe.Add(a, _consts[28]))
	gU = AC
	goto je
jf:
	jo = 1
	m.StepsLeft = b - 1
	AE = Fn3246(m, gU, jo, jo)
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
	Bc = Fn4753(m, jq, gX, js)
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
	Bt = Fn5895(m, bq)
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
	Bx = Fn3606(m, a5, ad)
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
	BD = Fn4604(m, az, g3, g2)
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
	Ce = Fn3562(m, cv)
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
	Fn4609(m, jF)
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
	CR = Fn3591(m, ew, pG)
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
	CX = Fn3591(m, hc, jM)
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
	Fn4609(m, hd)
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
	Fn3987(m, hf, 16813651, hg)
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
	Fn4609(m, kb)
	a = m.M
	b = m.StepsLeft
	Dj = *(*int32)(unsafe.Add(a, uint32(ka+4)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = Dj
	Dk = *(*int32)(unsafe.Add(a, _consts[25]))
	kc = Dk
	goto eQ
eR:
	m.StepsLeft = b - 1
	Fn3987(m, kc, 16813627, hh)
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
func Fn8007(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn9080(m, f0, c9, c6)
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
	re = 18732228
	rf = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = 0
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
	rn = Fn4586(m, 24600)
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
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[31]))) = 0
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
	rI = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[31])))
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
	Fn9747(m, 16981797, 16908525, 108, 16851499)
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
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[32]))) = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = ab
	*(*int32)(unsafe.Add(a, uint32(ab+4))) = ab + 24584
	*(*int32)(unsafe.Add(a, uint32(ab))) = ab + 8
	*(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[34]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[35])) = ab
	m.StepsLeft = b - 1
	Fn9856(m, ab)
	a = m.M
	b = m.StepsLeft
	f7 = -1
	goto r
d9:
	m.StepsLeft = b - 1
	Fn9857(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[31]))) = 2
	*(*int32)(unsafe.Add(a, _consts[33])) = 0
	rJ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[34])))
	f7 = rJ
	goto r
d8:
	m.StepsLeft = b - 1
	Fn9857(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[31]))) = 2
	kg = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = kg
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
	Fn9086(m, gb, gc)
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
	sD = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[36])))
	sE = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[37])))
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
	Fn9843(m, dk)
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
	Fn4532(m, sQ, dk)
	a = m.M
	b = m.StepsLeft
	goto s
f:
	m.StepsLeft = b - 1
	sR = Fn4442(m, dl)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4532(m, sR, dk)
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
	th = *(*int32)(unsafe.Add(a, _consts[38]))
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
	tn = 18725260
	to = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = to - k4
	b7 = dt
	goto ez
eA:
	dt = b5 + 1
	b6 = aN + 18725008
	goto g
eB:
	dt = b5 + 2
	b6 = aN + 18725012
	goto g
eC:
	dt = gl
	b6 = aN + 18725016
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
	ti = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[39])))
	if ti != 0 {
		dt = b5
		b6 = aN + 18725004
		goto g
	}
	tj = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[40])))
	if tj != 0 {
		goto eA
	}
	tk = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[41])))
	if tk != 0 {
		goto eB
	}
	tl = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[42])))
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
	t8 = *(*int32)(unsafe.Add(a, _consts[43]))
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
	ut = Fn7537(m, dD, dE)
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
	ux = Fn6081(m, gu, gt, gq)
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
	vd = *(*int32)(unsafe.Add(a, _consts[44]))
	gB = vd
	gC = gA
	goto fF
fR:
	lx = 2
	goto fS
fG:
	m.StepsLeft = b - 1
	vf = Fn8494(m, dH, gB, gC)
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
	vu = Fn3071(m, dL, bH)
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
	v8 = *(*int32)(unsafe.Add(a, _consts[45]))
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
	Fn8103(m, gJ, gK)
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
	lR = *(*int32)(unsafe.Add(a, _consts[46]))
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
	dT = 16794171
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
	w0 = Fn7546(m, gW, dT, gV, lX)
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
	Fn8103(m, g0, gZ)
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
	xv = Fn7415(m, g3, g2)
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
	Fn4609(m, aQ)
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
		bw = 18723844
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
	mG = 18725340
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
	bw = 18723840
	goto k
gx:
	bw = 18723836
	goto k
gz:
	mG = 18723772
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
	mW = *(*int32)(unsafe.Add(a, _consts[28]))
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
	mX = *(*int32)(unsafe.Add(a, _consts[47]))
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
	mY = *(*int32)(unsafe.Add(a, _consts[48]))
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
	mZ = *(*int32)(unsafe.Add(a, _consts[49]))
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
	yd = *(*int32)(unsafe.Add(a, _consts[50]))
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
	Fn3987(m, eb, 16873744, 0)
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
	yD = *(*int32)(unsafe.Add(a, _consts[51]))
	ef = yD
	eg = nd
	goto gL
gM:
	if ef == 0 {
		goto gS
	}
	yF = *(*int32)(unsafe.Add(a, _consts[52]))
	if yF == 0 {
		hj = ef
		goto Z
	}
	ne = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(eg)+12)) = ne
	eh = ne
	goto gN
gS:
	hj = 18707968
	goto Z
gO:
	m.StepsLeft = b - 1
	yH = Fn8859(m, eh)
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
	y1 = Fn7458(m, cz, ek, cA)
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
	y8 = Fn4754(m, p, es)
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
	nu = *(*int32)(unsafe.Add(a, _consts[47]))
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
	nv = *(*int32)(unsafe.Add(a, _consts[48]))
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
	nw = *(*int32)(unsafe.Add(a, _consts[49]))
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
	zd = *(*int32)(unsafe.Add(a, _consts[50]))
	et = zd
	hm = nx
	hn = cB
	goto bT
bU:
	m.StepsLeft = b - 1
	Fn3987(m, et, 16873744, 0)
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
	zB = *(*int32)(unsafe.Add(a, _consts[51]))
	ew = zB
	ex = nE
	goto g1
g2:
	if ew == 0 {
		goto g8
	}
	zD = *(*int32)(unsafe.Add(a, _consts[52]))
	if zD == 0 {
		ht = ew
		goto ac
	}
	nF = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(ex)+12)) = nF
	ey = nF
	goto g3
g8:
	ht = 18707968
	goto ac
g4:
	m.StepsLeft = b - 1
	zF = Fn8859(m, ey)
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
	zZ = Fn7458(m, cD, eB, cE)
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
	Ab = *(*int32)(unsafe.Add(a, _consts[53]))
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
	AA = Fn4470(m, fa, e6)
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
	AD = Fn4015(m, by, 18088112)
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
	Fn8875(m, bz, by, fb)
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
	Fn3797(m, bz, fa)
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
	Fn8077(m, fg, fh)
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
	A7 = Fn3118(m, fE, ai)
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
	Bu = Fn6050(m, Bt)
	a = m.M
	b = m.StepsLeft
	fH = Bu
	goto hB
hC:
	m.StepsLeft = b - 1
	Bw = Fn6062(m, fH)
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
	Fn6052(m, fI, fG)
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
	Fn4128(m, hQ, 6, 10)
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
	Ci = *(*int32)(unsafe.Add(a, _consts[54]))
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
	Fn9095(m, fM, fN, 0)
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
	CL = Fn6633(m, h5)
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
	*(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[55]))) = 0
	cX = o5
	ia = h9
	ib = o4
	ic = o6 + 112
	goto h3
h4:
	m.StepsLeft = b - 1
	CP = Fn9656(m, ic)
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
	Fn8085(m, CS+104)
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
	DH = Fn3120(m, iH)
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
	Fn4136(m, iI, 8)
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
func Fn8785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	uO = *(*int32)(unsafe.Add(a, _consts[56]))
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
	eM = 16940200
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
	nB = 17012733
	if bl == 0 {
		eO = nB
		goto F
	}
	ii = nB
	goto d1
d2:
	m.StepsLeft = b - 1
	Fn4011(m, 16908631, 755, 16820208, 16950989)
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
	vj = Fn7523(m, eP)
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
	vn = Fn7507(m, 18725296, eQ, ik)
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
	wg = Fn5669(m, dp, e0)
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
	wk = Fn5668(m, dp, 0)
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
	wK = Fn7520(m, bm)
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
	w4 = Fn3562(m, e4)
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
	w8 = *(*int32)(unsafe.Add(a, uint32(ok<<4)+uint32(_consts[29])))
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
	xH = Fn6088(m, bo, 5, 16860564, 3377)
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
	xM = Fn7608(m, e7, dv)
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
	Fn3987(m, e9, 16867822, 0)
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
	Fn3987(m, iT, 16831799, 0)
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
	yw = Fn9039(m, dx)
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
	fj = Fn5661(m, yz)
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
	yB = Fn7443(m, 16967837, bN)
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
	yE = Fn7520(m, fk)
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
	yI = *(*int32)(unsafe.Add(a, _consts[57]))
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
	zi = Fn9177(m)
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
	zm = Fn9293(m)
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
	oQ = Fn5648(m)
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
	Fn4007(m, 16904150, dy)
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
	Fn9300(m, ft, oS)
	a = m.M
	b = m.StepsLeft
	goto R
f7:
	zw = *(*int32)(unsafe.Add(a, uint32(dz)))
	m.StepsLeft = b - 1
	Fn9299(m, zw, 1)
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
	Al = Fn4469(m, b0, 12)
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
	AB = Fn4586(m, R)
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
	Fn9175(m)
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
	A5 = Fn4469(m, dM, 8)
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
	*(*int32)(unsafe.Add(a, uint32(aN))) = 16957424
	be = aW
	bf = br
	bg = bd | 8
	goto b
gX:
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = 16979701
	be = aW
	bf = br
	bg = bd | 4
	goto b
g0:
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = 16944685
	be = aW
	bf = br
	bg = bd | 2
	goto b
gY:
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = 16957663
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
	Fn9175(m)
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
	B0 = Fn4469(m, dR, 8)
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
	pZ = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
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
	Ch = Fn5487(m, dS, Q, fR, b9)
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
	Cm = Fn4469(m, p4, 120)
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
	Cv = Fn4586(m, cb)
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
	CV = Fn9176(m, ce, a2, 4)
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
	Fn9175(m)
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
	f9 = Fn9213(m, Df+364, qq, kq)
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
	Dg = *(*int32)(unsafe.Add(a, uint32(cg<<2)+uint32(_consts[59])))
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
	Fn4609(m, S)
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
	D7 = Fn4753(m, gk, kG, qT)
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
	Eq = Fn8187(m, gm)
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
	Et = Fn4769(m, a8, ck, gn)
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
	*(*int32)(unsafe.Add(a, uint32(ap)+44)) = 18690080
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
	Ex = Fn4142(m, 3159, kI, gh)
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
	Fn4609(m, dZ)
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
	Fn9843(m, gu)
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
	Fn4532(m, ES, gu)
	a = m.M
	b = m.StepsLeft
	goto p
j:
	m.StepsLeft = b - 1
	ET = Fn4442(m, gv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4532(m, ET, gu)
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
	Fe = Fn9334(m, Fd)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4609(m, Fc)
	a = m.M
	b = m.StepsLeft
	Ff = int32(*(*uint8)(unsafe.Add(a, uint32(X+128))))
	if Ff != 1 {
		goto ao
	}
	Fg = *(*int32)(unsafe.Add(a, uint32(X+120)))
	m.StepsLeft = b - 1
	Fn4535(m, Fg)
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
	Fn9179(m, Fh)
	a = m.M
	b = m.StepsLeft
	q9 = *(*int32)(unsafe.Add(a, uint32(X+12)))
	if q9 != 0 {
		goto i2
	}
i3:
	Fi = *(*int32)(unsafe.Add(a, uint32(X+8)))
	m.StepsLeft = b - 1
	Fn9294(m, Fi)
	a = m.M
	b = m.StepsLeft
	ra = *(*int32)(unsafe.Add(a, uint32(X+28)))
	gx = ra
	gy = base.B2i32(ra == 0)
	goto iP
i0:
	m.StepsLeft = b - 1
	Fn9363(m, q8)
	a = m.M
	b = m.StepsLeft
	goto i1
i2:
	m.StepsLeft = b - 1
	Fn9573(m, q9)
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
	Fn7572(m, gz, gx)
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
	Fn7572(m, kT, kR)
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
	FK = Fn3059(m, 2, c)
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
	Fn9095(m, d5, cq, 0)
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
	Fn4007(m, 16905097, d7)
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
	Ge = Fn4121(m)
	a = m.M
	b = m.StepsLeft
	k5 = Ge
	goto jh
ji:
	m.StepsLeft = b - 1
	Fn4136(m, k5, d6)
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
	Fn3987(m, gX, 16861928, 0)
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
	GC = Fn7228(m)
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
	Hq = Fn5669(m, eb, g9)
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
	Hu = Fn5668(m, eb, 0)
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
	HT = Fn7520(m, bz)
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
	Il = Fn9039(m, ef)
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
	hh = Fn5661(m, Io)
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
	Iq = Fn7443(m, 16967837, cz)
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
	It = Fn7520(m, hi)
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
	Ix = *(*int32)(unsafe.Add(a, _consts[57]))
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
	if md == 18079708 {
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
	Fn4013(m, hl, 18079708)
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
	Fn4014(m, ba, 16828101)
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
	Jo = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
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
	if mf == 18079708 {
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
	Fn4013(m, em, 18079708)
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
	Fn6355(m, hq)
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
	Fn4014(m, en, 16828101)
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
	J7 = Fn7239(m, av, aq, T, ar)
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
	if hv == 18079772 {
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
	Fn4013(m, ep, 18079772)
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
	Fn4014(m, eq, 16915656)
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
	Fn5867(m, bb)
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
	LC = Fn4753(m, hF, mz, s7)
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
	if hI == 18079772 {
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
	Fn4013(m, eu, 18079772)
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
	Fn4014(m, ev, 16915656)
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
	MF = Fn8187(m, hO)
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
	MI = Fn4769(m, aY, cH, hP)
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
	ua = *(*int64)(unsafe.Add(a, _consts[60]))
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
	if hS == 18079772 {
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
	Fn4013(m, ex, 18079772)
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
	Fn4014(m, ey, 16915656)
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
	Nt = Fn5650(m, cI, mu, cH, mx, hD, mv, mw, 6, mW, 2)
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
	Fn5867(m, bb)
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
	NM = Fn3059(m, 2, hZ)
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
	Fn9095(m, h2, eD, 0)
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
	Fn4609(m, eG)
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
	Of = Fn9334(m, Oe)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4609(m, Od)
	a = m.M
	b = m.StepsLeft
	Og = int32(*(*uint8)(unsafe.Add(a, uint32(an+128))))
	if Og != 1 {
		goto aM
	}
	Oh = *(*int32)(unsafe.Add(a, uint32(an+120)))
	m.StepsLeft = b - 1
	Fn4535(m, Oh)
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
	Fn9179(m, Oi)
	a = m.M
	b = m.StepsLeft
	tY = *(*int32)(unsafe.Add(a, uint32(an+12)))
	if tY != 0 {
		goto m8
	}
m9:
	Oj = *(*int32)(unsafe.Add(a, uint32(an+8)))
	m.StepsLeft = b - 1
	Fn9294(m, Oj)
	a = m.M
	b = m.StepsLeft
	tZ = *(*int32)(unsafe.Add(a, uint32(an+28)))
	h6 = tZ
	h7 = base.B2i32(tZ == 0)
	goto mV
m6:
	m.StepsLeft = b - 1
	Fn9363(m, tX)
	a = m.M
	b = m.StepsLeft
	goto m7
m8:
	m.StepsLeft = b - 1
	Fn9573(m, tY)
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
	Fn7572(m, h8, h6)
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
	Fn7572(m, np, nn)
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
	Fn4128(m, nr, 6, 10)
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
func Fn9357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var L, ob, oc, od, oe, of, O, og, oh, oi, oj, ok, ol, om, on, oo int32
	var op, oq, or, os, ot, ou, ov, ow, ox, oy, oz, oA, am, b, d, Q int32
	var e, bE, i5, bF, a6, i6, bG, a7, a8, bH, an, bI, aL, aM, Z, aa int32
	var ac, oB, oC, oD, oE, oF, oG, oH, k, oI, oJ, i7, cs, f, oK, oL int32
	var oM, i8, i9, a9, ba, ja, es, jb, jc, jd, et, je, aN, ct, as, h int32
	var j, i, oN, oO, bJ, bK, jf, at, eu, jg, jh, ev, ew, ex, ey, ez int32
	var eA, eB, eC, oP, ji, oQ, oR, jj, jk, cu, bL, ao, bM, oS, cv, oT int32
	var cw, oU, eD, oV, oW, oX, oY, oZ, cx, o0, o1, o2, o3, ag, ae, bb int32
	var jl, o4, o5, o6, o7, o8, o9, pa, eE, pb, cy, pc, aO, pd, pe, pf int32
	var cz, cA, pg, jm, ph, pi, bc, pj, jn, eF, pk, jo, jp, jq, eG, eH int32
	var eI, eJ, pl, eK, eL, eM, eN, pm, jr, pn, po, js, jt, ju, jv, jw int32
	var pp, pq, pr, ps, pt, pu, cB, pv, pw, px, jx, py, jy, pz, aP, pA int32
	var cC, eO, bN, bO, pB, jz, jA, jB, jC, jD, jE, jF, bP, eP, pC, jG int32
	var jH, jI, jJ, jK, jL, eQ, ah, eR, eS, eT, J, K, pD, pE, pF, pG int32
	var pH, pI, pJ, pK, jM, pL, jN, jO, jP, jQ, jR, jS, jT, jU, eU, jV int32
	var jW, jX, jY, jZ, j0, pM, j1, j2, pN, pO, pP, pQ, pR, pS, pT, j3 int32
	var pU, pV, pW, pX, pY, pZ, p0, j4, p1, p2, eV, p3, j5, j6, p4, p5 int32
	var p6, p7, p8, p9, qa, qb, j7, qc, qd, qe, qf, qg, qh, qi, qj, qk int32
	var ql, qm, qn, j8, qo, bQ, qp, j9, ka, eW, kb, bd, aB, cD, qq, bR int32
	var bS, qr, cE, eX, eY, qs, eZ, qt, qu, qv, qw, qx, cF, qy, qz, qA int32
	var qB, ai, af, be, kc, qC, qD, qE, qF, qG, qH, qI, e0, qJ, cG, qK int32
	var aQ, qL, qM, qN, cH, cI, qO, kd, qP, qQ, bf, qR, ke, e1, qS, kf int32
	var kg, kh, e2, e3, e4, e5, qT, e6, e7, e8, e9, qU, ki, qV, qW, kj int32
	var kk, kl, km, kn, qX, qY, qZ, q0, q1, q2, cJ, q3, q4, q5, q6, bg int32
	var aC, aD, q7, R, q8, q9, ra, rb, rc, rd, bh, re, rf, rg, rh, ri int32
	var rj, bi, ko, aj, cK, cL, bj, rk, rl, rm, rn, ro, rp, rq, cM, rr int32
	var cN, rs, kp, kq, kr, ks, kt, ku, kv, fa, fb, kw, aE, aF, cO, aR int32
	var rt, ru, fc, kx, ky, aS, fd, fe, rv, kz, rw, rx, kA, ff, bT, ry int32
	var fg, kB, aT, cP, bk, rz, rA, fh, kC, kD, aU, fi, fj, rB, rC, kE int32
	var rD, kF, kG, fk, rE, cQ, cR, cS, cT, cU, rF, kH, rG, rH, rI, rJ int32
	var rK, rL, rM, kI, rN, rO, rP, rQ, rR, rS, rT, kJ, rU, rV, fl, rW int32
	var kK, kL, rX, rY, rZ, r0, r1, r2, r3, r4, kM, r5, r6, r7, r8, r9 int32
	var sa, sb, fm, fn, fo, fp, fq, fr, sc, sd, se, sf, sg, sh, bl, si int32
	var sj, sk, sl, sm, l, sn, cV, so, sp, sq, sr, ss, bU, st, su, sv int32
	var sw, sx, bV, kN, bW, fs, cW, sy, sz, sA, sB, sC, sD, sE, ft, sF int32
	var cX, sG, kO, aV, kP, bm, sH, sI, fu, kQ, kR, cY, sJ, kS, sK, sL int32
	var kT, cZ, sM, kU, kV, sN, kW, sO, sP, sQ, sR, sS, sT, sU, kX, sV int32
	var sW, sX, sY, sZ, s0, s1, kY, s2, s3, fv, s4, kZ, k0, s5, s6, s7 int32
	var s8, s9, ta, tb, tc, k1, td, te, tf, tg, th, k2, ti, tj, k3, k4 int32
	var k5, tk, tl, tm, tn, to, tp, bX, tq, tr, ts, tt, tu, c0, tv, tw int32
	var tx, k6, c1, c2, bn, ty, k7, bY, tz, tA, bZ, c3, tB, c4, k8, fw int32
	var c5, tC, tD, fx, fy, tE, k9, la, lb, lc, fz, fA, c6, tF, tG, tH int32
	var tI, tJ, tK, tL, fB, fC, fD, fE, fF, ld, le, lf, lg, lh, li, aG int32
	var aH, aW, lj, lk, ll, c7, c8, lm, ap, tM, tN, tO, ln, c9, fG, au int32
	var ak, tP, lo, bo, tQ, tR, da, bp, db, lp, aX, tS, lq, lr, fH, fI int32
	var fJ, fK, fL, fM, fN, fO, tT, tU, tV, ls, ab, fP, fQ, fR, tW, dc int32
	var tX, tY, lt, tZ, lu, fS, lv, fT, t0, lw, t1, dd, fU, fV, fW, t2 int32
	var lx, ly, lz, aY, lA, lB, t3, t4, lC, t5, t6, lD, ad, de, aZ, bq int32
	var t7, t8, lE, df, lF, lG, fX, t9, lH, ua, ub, lI, lJ, a0, uc, ud int32
	var lK, fY, fZ, ue, uf, ug, uh, ui, uj, dg, uk, ul, um, un, dh, f0 int32
	var f1, f2, uo, up, uq, ur, us, ut, uu, uv, lL, lM, uw, ux, lN, uy int32
	var uz, uA, uB, uC, uD, uE, di, uF, uG, uH, lO, uI, b0, uJ, uK, b1 int32
	var lP, uL, lQ, lR, uM, uN, dj, lS, lT, lU, lV, lW, f3, f4, f5, f6 int32
	var uO, dk, lX, lY, lZ, l5, f7, f8, f9, av, ga, b2, V, W, X, Y int32
	var uP, uQ, l6, l7, br, dl, bs, bt, uR, gb, gc, uS, uT, uU, l8, uV int32
	var l9, ma, gd, b3, uW, uX, dm, uY, aw, mb, dn, b4, mc, ge, md, uZ int32
	var me, do, u0, mf, ax, dp, gf, u1, u2, u3, mg, u4, gg, mh, gh, dq int32
	var gi, u5, u6, mi, mj, gj, mk, ml, mm, mn, b5, u7, mo, b6, gk, mp int32
	var b7, u8, gl, u9, va, dr, vb, ds, dt, aq, a1, vc, vd, mq, ve, du int32
	var mr, dv, gm, vf, vg, dw, bu, vh, aI, ms, vi, vj, gn, mt, vk, vl int32
	var mu, gp, dx, gq, gr, vm, bv, aJ, a2, mv, gs, mw, mx, vn, gt, dy int32
	var b8, vo, my, vp, vq, T, b9, ca, dz, vr, mz, mA, vs, vt, mB, gu int32
	var vu, vv, dA, vw, a3, mC, dB, cb, mD, gv, mE, vx, mF, bw, vy, mG int32
	var a4, dC, gw, vz, gx, mH, gy, dD, gz, vA, vB, mI, mJ, gA, mK, mL int32
	var mM, mN, cc, vC, mO, mP, cd, vD, gB, vE, vF, dE, gC, dF, ce, gD int32
	var vG, mQ, mR, mS, dG, mT, dH, dI, gE, dJ, dK, vH, cf, vI, mU, vJ int32
	var vK, vL, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS int32
	var gT, gU, gV, vM, mV, vN, vO, vP, vQ, vR, vS, vT, mW, vU, vV, vW int32
	var vX, vY, vZ, v0, mX, v1, v2, bx, gW, v3, mY, v4, v5, v6, v7, v8 int32
	var v9, wa, wb, mZ, wc, wd, we, wf, wg, wh, wi, gX, gY, gZ, g0, g1 int32
	var g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, wj, m0, wk, wl int32
	var wm, wn, wo, wp, wq, m1, wr, ws, wt, wu, wv, ww, wx, m2, wy, wz int32
	var by, he, wA, m3, wB, wC, wD, wE, wF, wG, wH, wI, m4, wJ, wK, wL int32
	var wM, wN, wO, wP, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq int32
	var hr, hs, ht, hu, hv, wQ, m5, wR, wS, wT, wU, wV, wW, wX, m6, wY int32
	var wZ, w0, w1, w2, w3, w4, m7, w5, w6, hw, w7, m8, m9, w8, w9, xa int32
	var xb, xc, xd, xe, xf, na, xg, xh, xi, xj, xk, xl, xm, hx, hy, hz int32
	var hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, xn, nb int32
	var xo, xp, xq, xr, xs, xt, xu, nc, xv, xw, xx, xy, xz, xA, xB, nd int32
	var xC, xD, bz, hO, xE, ne, xF, xG, xH, xI, xJ, xK, xL, xM, nf, xN int32
	var xO, xP, xQ, xR, xS, xT, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY int32
	var hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, xU, ng, xV, xW int32
	var xX, xY, xZ, x0, x1, nh, x2, x3, x4, x5, x6, x7, x8, ni, x9, ya int32
	var bA, ib, yb, nj, yc, yd, ye, yf, yg, yh, yi, yj, nk, yk, yl, ym int32
	var yn, yo, yp, yq, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io int32
	var ip, iq, ir, is, it, iu, iv, iw, ix, iy, yr, nl, ys, yt, yu, yv int32
	var yw, yx, yy, nm, yz, yA, yB, yC, yD, yE, yF, nn, yG, yH, bB, iz int32
	var yI, no, yJ, yK, yL, yM, yN, yO, yP, yQ, np, yR, yS, yT, yU, yV int32
	var yW, yX, cg, a5, iA, nq, iB, bC, nr, iC, iD, iE, iF, iG, iH, iI int32
	var iJ, iK, iL, ch, ci, iM, iN, iO, yY, ns, nt, nu, dL, dM, cj, dN int32
	var dO, ck, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var d3, d4, yZ, nv, nw, nx, iP, ny, nz, nA, nB, nC, d5, nD, nE, iQ int32
	var nF, nG, nH, nI, nJ, iR, nK, nL, nM, nN, nO, y0, y1, nP, ay, S int32
	var iS, nQ, U, d6, cl, d7, aK, d8, N, cm, d9, ea, eb, ec, az, ed int32
	var ee, ef, eg, eh, y2, y3, y4, ei, bD, y5, y6, cn, nR, y7, nS, y8 int32
	var nT, ej, ek, iT, iU, y9, za, co, cp, cq, cr, zb, nU, nV, zc, zd int32
	var ze, el, em, en, eo, ep, zf, zg, zh, nW, iV, iW, iX, zi, nX, iY int32
	var zj, eq, iZ, zk, nY, i0, zl, zm, zn, zo, zp, al, ar, aA, zq, zr int32
	var nZ, i1, n0, zs, n1, i2, i3, er, zt, zu, n2, i4, n3, zv, n, o int32
	var p, q, r, s, t, u, v, w, x, y, z, A, B, C, D, E int32
	var F, G, H, I, zw, zx, zy, zz, zA, zB, P, zC, zD, zE int32
	var g, zF, n4, zG, zH, n5, n6, n7, zI, n8, n9, oa, zJ, zK, zL, zM int64
	var zN, zO, zP int64
	_, _, _, _, _, _, _, _, _, _ = pB, p4, rX, s5, v4, wB, w8, xF, yc, yJ
	L = 0
	ob = m.G1
	if ob == 2 {
		goto ab
	}
	am = l0
	b = l1
	d = l2
	Q = l3
	e = l4
	bE = L
	i5 = L
	bF = L
	a6 = L
	i6 = L
	bG = L
	a7 = L
	a8 = L
	bH = L
	an = L
	bI = L
	aL = L
	aM = L
	Z = L
	aa = L
	ac = L
ac:
	oB = m.G1
	if oB == 2 {
		goto ad
	}
	k = L
ae:
	oI = m.G1
	if oI == 0 {
		goto af
	}
	cs = i5
	f = i6
ag:
	oK = m.G1
	if oK == 0 {
		goto ah
	}
	aN = bE
	ct = cs
	as = bF
	h = bG
	j = bH
	i = bI
ai:
	oN = m.G1
	if oN == 0 {
		goto aj
	}
	ez = ct
	eA = a6
	eB = a7
	eC = a8
ak:
	oP = m.G1
	ji = 0
	if base.B2i32(oP == ji)|base.B2i32(k == ji) != 0 {
		goto al
	}
	jj = aN
am:
	jk = ez
	cu = eA
	bL = eB
	ao = eC
	bM = jj
an:
	oS = m.G1
	if oS == 0 {
		goto ao
	}
	cv = jk
ap:
	oT = m.G1
	if oT == 0 {
		goto aq
	}
	cw = cv
ar:
	oU = m.G1
	if base.B2i32(oU == 0)|base.B2i32(k == 1) != 0 {
		goto as
	}
at:
	jy = cw
au:
	pz = m.G1
	if pz == 0 {
		goto av
	}
	eQ = am
	ah = bM
	eR = jy
	eS = as
	eT = cu
	J = aL
	K = aM
aw:
	pD = m.G1
	if base.B2i32(pD == 0)|base.B2i32(k == 2) != 0 {
		goto ax
	}
	bQ = eS
ay:
	qp = m.G1
	if qp == 0 {
		goto az
	}
	bd = eQ
	aB = eR
	cD = eT
aA:
	qq = m.G1
	if qq == 0 {
		goto aB
	}
	cE = Q
	eX = bQ
	eY = cD
aC:
	qs = m.G1
	if base.B2i32(qs == 0)|base.B2i32(k == 3) != 0 {
		goto aD
	}
aE:
	bg = cE
	aC = eX
	aD = eY
u:
	q7 = m.G1
	if q7 != 0 {
		goto aF
	}
	R = b + 364
aG:
	q8 = m.G1
	if base.B2i32(q8 == 0)|base.B2i32(k == 4) != 0 {
		goto aH
	}
aI:
	sm = m.G1
	if sm != 0 {
		goto aJ
	}
	l = b + 380
aK:
	sn = m.G1
	if base.B2i32(sn == 0)|base.B2i32(k == 5) != 0 {
		goto aL
	}
aM:
	tu = m.G1
	if tu != 0 {
		goto aN
	}
	c0 = base.B2i32(e == 0)
aO:
	tv = m.G1
	if tv == 0 {
		goto aP
	}
	c1 = c0
	c2 = bg
	bn = ah
aQ:
	ty = m.G1
	if ty == 0 {
		goto aR
	}
	bZ = c1
	c3 = c2
aS:
	tB = m.G1
	if tB == 0 {
		goto aT
	}
	fw = c3
	c5 = bn
aU:
	tC = m.G1
	if base.B2i32(tC == 0)|base.B2i32(k == 6) != 0 {
		goto aV
	}
aW:
	fx = fw
	fy = c5
v:
	tE = m.G1
	if tE == 0 {
		goto aX
	}
	lb = bZ
	lc = fx
aY:
	fz = lb
	fA = lc
	c6 = fy
w:
	tF = m.G1
	if tF == 0 {
		goto aZ
	}
	lf = fz
	lg = fA
	lh = aB
	li = ao
	aG = Z
	aH = aa
	aW = ac
a0:
	lj = lf
	lk = lg
	ll = c6
	c7 = lh
	c8 = aC
	lm = aD
	ap = li
a1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	tM = m.G1
	if tM == 0 {
		goto a2
	}
	c9 = lj
	fG = lk
	au = ll
	ak = lm
a3:
	tP = m.G1
	if tP == 0 {
		goto a4
	}
	fL = c9
	fM = fG
	fN = c7
	fO = c8
a5:
	tT = m.G1
	if base.B2i32(tT == 0)|base.B2i32(k == 7) != 0 {
		goto a6
	}
	ls = fL
a7:
	ab = ls
	fP = fM
	fQ = fN
	fR = fO
x:
	tW = m.G1
	if tW == 0 {
		goto a8
	}
	dd = ab
	fU = fP
	fV = fQ
	fW = fR
a9:
	t2 = m.G1
	if t2 == 0 {
		goto ba
	}
	lx = au
bb:
	ly = dd
	lz = fU
	aY = lx
	lA = fV
	lB = fW
bc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	t3 = m.G1
	if t3 == 0 {
		goto bd
	}
	ad = ly
	de = lz
	aZ = lA
	bq = lB
be:
	t7 = m.G1
	if t7 == 0 {
		goto bf
	}
	fX = de
bg:
	t9 = m.G1
	if base.B2i32(t9 == 0)|base.B2i32(k == 8) != 0 {
		goto bh
	}
	lI = bq
bi:
	lJ = fX
	a0 = lI
bj:
	uc = m.G1
	if uc == 0 {
		goto bk
	}
	fZ = lJ
bl:
	ue = m.G1
	if base.B2i32(ue == 0)|base.B2i32(k == 9) != 0 {
		goto bm
	}
	b0 = ad
bn:
	uJ = m.G1
	uK = m.G1
	if uK != 0 {
		goto bo
	}
	b1 = base.B2i32(b0 == 0)
bp:
	if b1 != 0 {
		goto bq
	}
	lP = 1
br:
	if lP != 0 {
		goto bs
	}
bt:
	uN = m.G1
	if uN == 0 {
		goto bu
	}
	lU = b0
	lV = aY
bv:
	lW = lU
	f3 = b1
	f4 = lV
	f5 = aZ
	f6 = a0
bw:
	uO = m.G1
	if uO == 0 {
		goto bx
	}
	lZ = lW
	l5 = ap
by:
	f7 = lZ
	f8 = f3
	f9 = f4
	av = f5
	ga = f6
	b2 = ak
	V = l5
	W = aG
	X = aH
	Y = aW
y:
	uP = m.G1
	if uP == 0 {
		goto bz
	}
	br = f7
	dl = f8
	bs = f9
	bt = ga
bA:
	uR = m.G1
	if uR == 0 {
		goto bB
	}
	gc = dl
bC:
	uS = m.G1
	if base.B2i32(uS == 0)|base.B2i32(k == 11) != 0 {
		goto bD
	}
bE:
	uU = m.G1
	if uU == 0 {
		goto bF
	}
	l9 = gc
	ma = bs
bG:
	gd = l9
	b3 = ma
z:
	uW = m.G1
	if uW == 0 {
		goto bH
	}
	ds = br
	dt = gd
	aq = b3
	a1 = b2
bI:
	vc = m.G1
	if vc == 0 {
		goto bJ
	}
	dv = ds
	gm = dt
bK:
	vf = m.G1
	if base.B2i32(vf == 0)|base.B2i32(k == 12) != 0 {
		goto bL
	}
bM:
	dw = dv
	bu = gm
e:
	vh = m.G1
	if vh == 0 {
		goto bN
	}
	gp = dw
	dx = bu
	gq = av
	gr = bt
bO:
	vm = m.G1
	if vm == 0 {
		goto bP
	}
	bv = dx
	aJ = gq
	a2 = R
bQ:
	mv = gp
	gs = aq
	mw = gr
	mx = a1
bR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	vn = m.G1
	if vn == 0 {
		goto bS
	}
	T = mv
	b9 = gs
	ca = mw
	dz = mx
bT:
	vr = m.G1
	if vr|dz == 0 {
		goto bU
	}
	vs = m.G1
	if base.B2i32(vs == 0)|base.B2i32(k == 13) != 0 {
		goto bV
	}
bW:
	mB = b9
	gu = dz
bX:
	vu = m.G1
	if vu == 0 {
		goto bY
	}
	dF = mB
	ce = ca
	gD = gu
bZ:
	vG = m.G1
	if vG == 0 {
		goto b0
	}
	mR = bv
	mS = aJ
b1:
	dG = T
	mT = mR
	dH = dF
	dI = mS
	gE = ce
	dJ = gD
	dK = a2
b2:
	vH = m.G1
	if vH != 0 {
		goto b3
	}
	cf = b + 276
b4:
	vI = m.G1
	if base.B2i32(vI == 0)|base.B2i32(k == 14) != 0 {
		goto b5
	}
b6:
	vK = m.G1
	if vK == 0 {
		goto b7
	}
	gF = dG
	gG = cf
	gH = dH
	gI = dI
	gJ = gE
	gK = dJ
	gL = h
	gM = dK
	gN = V
	gO = j
	gP = l
	gQ = i
	gR = J
	gS = K
	gT = W
	gU = X
	gV = Y
b8:
	vM = m.G1
	if base.B2i32(vM == 0)|base.B2i32(k == 15) != 0 {
		goto b9
	}
ca:
	wi = m.G1
	if wi == 0 {
		goto cb
	}
	gX = gF
	gY = gG
	gZ = gH
	g0 = gI
	g1 = gJ
	g2 = gK
	g3 = gL
	g4 = gM
	g5 = gN
	g6 = gO
	g7 = gP
	g8 = gQ
	g9 = gR
	ha = gS
	hb = gT
	hc = gU
	hd = gV
cc:
	wj = m.G1
	if base.B2i32(wj == 0)|base.B2i32(k == 16) != 0 {
		goto cd
	}
ce:
	wP = m.G1
	if wP == 0 {
		goto cf
	}
	hf = gX
	hg = gY
	hh = gZ
	hi = g0
	hj = g1
	hk = g2
	hl = g3
	hm = g4
	hn = g5
	ho = g6
	hp = g7
	hq = g8
	hr = g9
	hs = ha
	ht = hb
	hu = hc
	hv = hd
cg:
	wQ = m.G1
	if base.B2i32(wQ == 0)|base.B2i32(k == 17) != 0 {
		goto ch
	}
ci:
	xm = m.G1
	if xm == 0 {
		goto cj
	}
	hx = hf
	hy = hg
	hz = hh
	hA = hi
	hB = hj
	hC = hk
	hD = hl
	hE = hm
	hF = hn
	hG = ho
	hH = hp
	hI = hq
	hJ = hr
	hK = hs
	hL = ht
	hM = hu
	hN = hv
ck:
	xn = m.G1
	if base.B2i32(xn == 0)|base.B2i32(k == 18) != 0 {
		goto cl
	}
cm:
	xT = m.G1
	if xT == 0 {
		goto cn
	}
	hP = hx
	hQ = b
	hR = d
	hS = hy
	hT = e
	hU = hz
	hV = hA
	hW = hB
	hX = hC
	hY = k
	hZ = f
	h0 = hD
	h1 = hE
	h2 = hF
	h3 = hG
	h4 = hH
	h5 = hI
	h6 = hJ
	h7 = hK
	h8 = hL
	h9 = hM
	ia = hN
co:
	xU = m.G1
	if base.B2i32(xU == 0)|base.B2i32(hY == 19) != 0 {
		goto cp
	}
cq:
	yq = m.G1
	if yq == 0 {
		goto cr
	}
	ic = hP
	id = hQ
	ie = hR
	ig = hS
	ih = hT
	ii = hU
	ij = hV
	ik = hW
	il = hX
	im = hY
	in = hZ
	io = h0
	ip = h1
	iq = h2
	ir = h3
	is = h4
	it = h5
	iu = h6
	iv = h7
	iw = h8
	ix = h9
	iy = ia
cs:
	yr = m.G1
	if base.B2i32(yr == 0)|base.B2i32(im == 20) != 0 {
		goto ct
	}
cu:
	yX = m.G1
	if yX == 0 {
		goto cv
	}
	cg = ic
	a5 = id
	iA = ie
	nq = ig
	iB = ih
	bC = ii
	nr = ij
	iC = ik
	iD = il
	iE = im
	iF = in
	iG = io
	iH = ip
	iI = iq
	iJ = ir
	iK = is
	iL = it
	ch = iu
	ci = iv
	iM = iw
	iN = ix
	iO = iy
cw:
	yY = m.G1
	if yY == 0 {
		goto cx
	}
	dL = cg
	dM = a5
	cj = iA
	dN = nq
	dO = iB
	ck = bC
	dP = nr
	dQ = iC
	dR = iD
	dS = iE
	dT = iF
	dU = iG
	dV = iH
	dW = iI
	dX = iJ
	dY = iK
	dZ = iL
	d0 = ch
	d1 = ci
	d2 = iM
	d3 = iN
	d4 = iO
f:
	yZ = m.G1
	if yZ == 0 {
		goto cy
	}
	nv = dL
	nw = dP
cz:
	nx = nv
	iP = dM
	ny = cj
	nz = dN
	nA = dO
	nB = ck
	nC = nw
	d5 = dQ
	nD = dR
	nE = dS
	iQ = dT
	nF = dU
	nG = dV
	nH = dW
	nI = dX
	nJ = dY
	iR = dZ
	nK = d0
	nL = d1
	nM = d2
	nN = d3
	nO = d4
cA:
	y0 = m.G1
	if y0 == 0 {
		goto cB
	}
	nP = nz
cC:
	ay = nx
	S = iP
	iS = ny
	nQ = nP
	U = nA
	d6 = nB
	cl = nC
	d7 = d5
	aK = nD
	d8 = nE
	N = iQ
	cm = nF
	d9 = nG
	ea = nH
	eb = nI
	ec = nJ
	az = iR
	ed = nK
	ee = nL
	ef = nM
	eg = nN
	eh = nO
cD:
	y2 = m.G1
	if y2 == 0 {
		goto cE
	}
	ei = iS
	bD = nQ
cF:
	y5 = m.G1
	if y5 == 0 {
		goto cG
	}
	ej = ay
	ek = ei
	iT = bD
	iU = d6
cH:
	y9 = m.G1
	if base.B2i32(y9 == 0)|base.B2i32(d8 == 21) != 0 {
		goto cI
	}
cJ:
	co = ej
	cp = ek
	cq = iT
	cr = iU
c:
	zb = m.G1
	if zb == 0 {
		goto cK
	}
	el = co
	em = cp
	en = cq
	eo = U
	ep = cr
cL:
	zf = m.G1
	if base.B2i32(zf == 0)|base.B2i32(d8 == 22) != 0 {
		goto cM
	}
cN:
	zh = m.G1
	if zh == 0 {
		goto cO
	}
	iV = el
	iW = em
	iX = ep
cP:
	zi = m.G1
	if zi == 0 {
		goto cQ
	}
	eq = iV
	iZ = iW
cR:
	zk = m.G1
	if zk == 0 {
		goto cS
	}
	i0 = iX
cT:
	zl = m.G1
	if base.B2i32(zl == 0)|base.B2i32(d8 == 23) != 0 {
		goto cU
	}
g:
	zn = m.G1
	if zn == 0 {
		goto cV
	}
h:
	zo = m.G1
	if zo == 0 {
		goto cW
	}
cX:
	al = S
	ar = N
	aA = az
b:
	zq = m.G1
	if zq == 0 {
		goto cY
	}
cZ:
	m.StepsLeft = c
	return
ab:
	oc = m.G2
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = oe - 84
	of = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(of)))
	og = *(*int32)(unsafe.Add(a, uint32(O)))
	oh = *(*int32)(unsafe.Add(a, uint32(O)+8))
	oi = *(*int32)(unsafe.Add(a, uint32(O)+12))
	oj = *(*int32)(unsafe.Add(a, uint32(O)+16))
	ok = *(*int32)(unsafe.Add(a, uint32(O)+20))
	ol = *(*int32)(unsafe.Add(a, uint32(O)+24))
	om = *(*int32)(unsafe.Add(a, uint32(O)+28))
	on = *(*int32)(unsafe.Add(a, uint32(O)+32))
	oo = *(*int32)(unsafe.Add(a, uint32(O)+36))
	op = *(*int32)(unsafe.Add(a, uint32(O)+40))
	oq = *(*int32)(unsafe.Add(a, uint32(O)+44))
	or = *(*int32)(unsafe.Add(a, uint32(O)+48))
	os = *(*int32)(unsafe.Add(a, uint32(O)+52))
	ot = *(*int32)(unsafe.Add(a, uint32(O)+56))
	ou = *(*int32)(unsafe.Add(a, uint32(O)+60))
	ov = *(*int32)(unsafe.Add(a, uint32(O)+64))
	ow = *(*int32)(unsafe.Add(a, uint32(O)+68))
	ox = *(*int32)(unsafe.Add(a, uint32(O)+72))
	oy = *(*int32)(unsafe.Add(a, uint32(O)+76))
	oz = *(*int32)(unsafe.Add(a, uint32(O)+80))
	oA = *(*int32)(unsafe.Add(a, uint32(O)+4))
	am = og
	b = oA
	d = oh
	Q = oi
	e = oj
	bE = ok
	i5 = ol
	bF = om
	a6 = on
	i6 = oo
	bG = op
	a7 = oq
	a8 = or
	bH = os
	an = ot
	bI = ou
	aL = ov
	aM = ow
	Z = ox
	aa = oy
	ac = oz
	goto ac
a:
	zw = m.G2
	zx = *(*int32)(unsafe.Add(a, uint32(zw)))
	*(*int32)(unsafe.Add(a, uint32(zx))) = I
	zy = m.G2
	zz = m.G2
	zA = *(*int32)(unsafe.Add(a, uint32(zz)))
	*(*int32)(unsafe.Add(a, uint32(zy))) = zA + 4
	zB = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(zB)))
	*(*int32)(unsafe.Add(a, uint32(P))) = n
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(P)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(P)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(P)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(P)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(P)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(P)+48)) = z
	*(*int32)(unsafe.Add(a, uint32(P)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(P)+56)) = B
	*(*int32)(unsafe.Add(a, uint32(P)+60)) = C
	*(*int32)(unsafe.Add(a, uint32(P)+64)) = D
	*(*int32)(unsafe.Add(a, uint32(P)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(P)+72)) = F
	*(*int32)(unsafe.Add(a, uint32(P)+76)) = G
	*(*int32)(unsafe.Add(a, uint32(P)+80)) = H
	zC = m.G2
	zD = m.G2
	zE = *(*int32)(unsafe.Add(a, uint32(zD)))
	*(*int32)(unsafe.Add(a, uint32(zC))) = zE + 84
	m.StepsLeft = c
	return
ad:
	oC = m.G2
	oD = m.G2
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	*(*int32)(unsafe.Add(a, uint32(oC))) = oE - 4
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	k = oH
	goto ae
af:
	oJ = m.G0
	i7 = oJ - 80
	m.G0 = i7
	cs = base.B2i32(am == 0)
	f = i7
	goto ag
ah:
	if cs != 0 {
		gF = am
		gG = Q
		gH = bE
		gI = cs
		gJ = bF
		gK = a6
		gL = bG
		gM = a7
		gN = a8
		gO = bH
		gP = an
		gQ = bI
		gR = aL
		gS = aM
		gT = Z
		gU = aa
		gV = ac
		goto b8
	}
	oL = base.B2i32(d == 0)
	if d == 0 {
		gX = am
		gY = Q
		gZ = bE
		g0 = oL
		g1 = bF
		g2 = a6
		g3 = bG
		g4 = a7
		g5 = a8
		g6 = bH
		g7 = an
		g8 = bI
		g9 = aL
		ha = aM
		hb = Z
		hc = aa
		hd = ac
		goto cc
	}
	oM = base.B2i32(Q < 0)
	if Q < 0 {
		hf = am
		hg = Q
		hh = bE
		hi = oM
		hj = bF
		hk = a6
		hl = bG
		hm = a7
		hn = a8
		ho = bH
		hp = an
		hq = bI
		hr = aL
		hs = aM
		ht = Z
		hu = aa
		hv = ac
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	i8 = b + 4
	*(*int64)(unsafe.Add(a, uint32(i8))) = g
	*(*int64)(unsafe.Add(a, uint32(b+12))) = g
	*(*int64)(unsafe.Add(a, uint32(b+20))) = g
	*(*int64)(unsafe.Add(a, uint32(b+28))) = g
	*(*int64)(unsafe.Add(a, uint32(b+36))) = g
	i9 = b + 116
	*(*int32)(unsafe.Add(a, uint32(b+112))) = i9
	*(*int64)(unsafe.Add(a, uint32(i9))) = g
	*(*int64)(unsafe.Add(a, uint32(b+124))) = g
	*(*int64)(unsafe.Add(a, uint32(b+132))) = g
	*(*int64)(unsafe.Add(a, uint32(b+140))) = g
	*(*int64)(unsafe.Add(a, uint32(b+148))) = g
	*(*int64)(unsafe.Add(a, uint32(b+156))) = g
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b+164))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	ba = 1
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ba
	ja = d + Q
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ja
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ja
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	es = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = es
	base.MemoryFill(m, b+208, a9, int32(88))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+308)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+316)) = g
	jb = b + 324
	*(*int64)(unsafe.Add(a, uint32(jb))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g
	jc = 18105512
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = jc
	*(*int64)(unsafe.Add(a, uint32(b)+348)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 18097328
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = jc
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = ba
	jd = b + 472
	*(*int64)(unsafe.Add(a, uint32(jd))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b+480))) = 256
	*(*int32)(unsafe.Add(a, uint32(b+485))) = a9
	*(*uint8)(unsafe.Add(a, uint32(b)+489)) = uint8(ba)
	*(*uint8)(unsafe.Add(a, uint32(b)+484)) = uint8(ba)
	base.MemoryFill(m, b+490, a9, int32(86))
	if uint32(Q) < 1024 {
		goto c0
	}
	et = 10
c1:
	*(*int32)(unsafe.Add(a, uint32(jb))) = et
	je = *(*int32)(unsafe.Add(a, uint32(es)))
	aN = je
	ct = base.B2i32(je == 0)
	as = et << 3
	h = i8
	j = es
	i = jd
	goto ai
c0:
	et = 8
	goto c1
aj:
	if ct != 0 {
		ev = ct
		ew = a6
		ex = a7
		ey = a8
		goto i
	}
	oO = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	bK = oO - bJ
	jf = aN + bJ
	at = (-12 - jf) & 3
	eu = base.B2i32(uint32(bK) < uint32(at))
	if uint32(bK) < uint32(at) {
		ev = bJ
		ew = at
		ex = bK
		ey = eu
		goto i
	}
	jg = base.B2i32(uint32(bK-at) < uint32(as))
	if uint32(bK-at) < uint32(as) {
		ev = bJ
		ew = at
		ex = jg
		ey = eu
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(aN+8))) = at + (bJ + as)
	jh = jf + 12
	jk = jh
	cu = at
	bL = jg
	ao = eu
	bM = at + jh
	goto an
i:
	ez = ev
	eA = ew
	eB = ex
	eC = ey
	goto ak
al:
	m.StepsLeft = c - 1
	oQ = Fn9176(m, j, as, 4)
	a = m.M
	c = m.StepsLeft
	oR = m.G1
	if oR == 1 {
		n = am
		o = b
		p = d
		q = Q
		r = e
		s = aN
		t = ez
		u = as
		v = eA
		w = f
		x = h
		y = eB
		z = eC
		A = j
		B = an
		C = i
		D = aL
		E = aM
		F = Z
		G = aa
		H = ac
		I = 0
		goto a
	}
	jj = oQ
	goto am
ao:
	*(*int32)(unsafe.Add(a, uint32(b+316))) = bM
	*(*int64)(unsafe.Add(a, uint32(bM))) = 0
	cv = base.B2i32(1073741823 < uint32(Q))
	goto ap
aq:
	if cv != 0 {
		jy = cv
		goto au
	}
	cw = Q << 2
	goto ar
as:
	eD = 0
	oV = m.G1
	if oV == 2 {
		goto c2
	}
	ag = am
	ae = cw
	bb = eD
	jl = eD
c3:
	o4 = m.G1
	if o4 == 2 {
		goto c4
	}
	eE = eD
c5:
	pb = m.G1
	if pb != 0 {
		goto c6
	}
	cy = base.B2i32(uint32(ae) < 8193)
c7:
	pc = m.G1
	if pc == 0 {
		goto c8
	}
	cz = bb
	cA = cy
c9:
	pg = m.G1
	jm = 0
	if base.B2i32(pg == jm)|base.B2i32(eE == jm) != 0 {
		goto da
	}
	bc = cz
db:
	pj = m.G1
	if pj == 0 {
		goto dc
	}
	jp = ag
	jq = ae
dd:
	eG = jp
	eH = jq
	eI = bc
	eJ = cA
A:
	pl = m.G1
	if pl == 0 {
		goto B
	}
	eK = eG
	eL = eH
	eM = eI
	eN = eJ
C:
	pm = m.G1
	if base.B2i32(pm == 0)|base.B2i32(eE == 1) != 0 {
		goto de
	}
df:
	po = m.G1
	if po == 0 {
		goto dg
	}
B:
	jx = 1
	py = m.G1
	if py == jx {
		n = am
		o = b
		p = d
		q = Q
		r = e
		s = bM
		t = cw
		u = as
		v = cu
		w = f
		x = h
		y = bL
		z = ao
		A = j
		B = an
		C = i
		D = aL
		E = aM
		F = Z
		G = aa
		H = ac
		I = jx
		goto a
	}
	goto at
c2:
	oW = m.G2
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = oY - 16
	oZ = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(oZ)))
	o0 = *(*int32)(unsafe.Add(a, uint32(cx)))
	o1 = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	o2 = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	o3 = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	ag = o0
	ae = o3
	bb = o1
	jl = o2
	goto c3
D:
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = jw
	pr = m.G2
	ps = m.G2
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = pt + 4
	pu = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = js
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = jt
	*(*int32)(unsafe.Add(a, uint32(cB)+8)) = ju
	*(*int32)(unsafe.Add(a, uint32(cB)+12)) = jv
	pv = m.G2
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(pv))) = px + 16
	goto B
c4:
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 - 4
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	eE = pa
	goto c5
c6:
	cy = jl
	goto c7
c8:
	if cy != 0 {
		eG = ag
		eH = ae
		eI = bb
		eJ = cy
		goto A
	}
	aO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if aO != 0 {
		goto dh
	}
di:
	pf = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	if pf == -1 {
		eK = ag
		eL = ae
		eM = bb
		eN = aO
		goto C
	}
	if 4294967284 <= uint32(ae) {
		eK = ag
		eL = ae
		eM = bb
		eN = aO
		goto C
	}
	cz = ae + 12
	cA = aO
	goto c9
dh:
	pd = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	pe = *(*int32)(unsafe.Add(a, uint32(aO+8)))
	if uint32(ae) <= uint32(pd-pe) {
		eG = ag
		eH = ae
		eI = bb
		eJ = aO
		goto A
	}
	goto di
da:
	m.StepsLeft = c - 1
	ph = Fn4586(m, cz)
	a = m.M
	c = m.StepsLeft
	pi = m.G1
	if pi == 1 {
		js = ag
		jt = ae
		ju = cz
		jv = cA
		jw = 0
		goto D
	}
	bc = ph
	goto db
dc:
	*(*int32)(unsafe.Add(a, uint32(bc))) = cA
	*(*int32)(unsafe.Add(a, uint32(ag))) = bc
	jn = 8
	*(*int32)(unsafe.Add(a, uint32(bc+jn))) = 0
	*(*int32)(unsafe.Add(a, uint32(bc+4))) = ae
	eF = ag + jn
	pk = *(*int32)(unsafe.Add(a, uint32(eF)))
	jo = pk + 1
	*(*int32)(unsafe.Add(a, uint32(eF))) = jo
	jp = jo
	jq = eF
	goto dd
de:
	m.StepsLeft = c - 1
	Fn9175(m)
	a = m.M
	c = m.StepsLeft
	jr = 1
	pn = m.G1
	if pn == jr {
		js = eK
		jt = eL
		ju = eM
		jv = eN
		jw = jr
		goto D
	}
	goto df
dg:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	aP = 1073741824
dj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(Q) < uint32(aP) {
		aP = int32(uint32(aP) >> 2)
		goto dj
	}
	pA = base.B2i32(aP == 0)
	if aP == 0 {
		goto dk
	}
	cC = aP
	eO = 0
	bN = Q
dl:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bO = cC + eO
	pB = base.B2i32(uint32(bN) < uint32(bO))
	if uint32(bN) < uint32(bO) {
		goto dm
	}
	jz = cC
dn:
	jA = int32(uint32(eO)>>1) + jz
	if uint32(bN) < uint32(bO) {
		goto do
	}
	jB = bO
dp:
	jC = bN - jB
	jD = int32(uint32(cC) >> 2)
	if jD != 0 {
		cC = jD
		eO = jA
		bN = jC
		goto dl
	}
	jE = jA << 1
	jF = 4
	if uint32(jF) < uint32(jE) {
		goto dq
	}
	bP = jF
dr:
	eP = 1073741824
	pC = base.B2i32(uint32(bP) < uint32(eP))
	if uint32(bP) < uint32(eP) {
		goto ds
	}
	jG = eP
dt:
	jH = bP
	jI = pC
	jJ = jC
	jK = bO
	jL = jG
du:
	eQ = jH
	ah = jL
	eR = jI
	eS = jJ
	eT = jK
	J = b + 196
	K = b + 184
	goto aw
dk:
	jH = aP
	jI = pA
	jJ = as
	jK = cu
	jL = 4
	goto du
dm:
	jz = 0
	goto dn
do:
	jB = 0
	goto dp
dq:
	bP = jE
	goto dr
ds:
	jG = bP
	goto dt
ax:
	pE = m.G1
	if pE == 2 {
		goto dv
	}
	jM = L
dw:
	pL = m.G1
	if pL == 0 {
		goto dx
	}
dy:
	pM = m.G1
	j1 = 0
	if base.B2i32(pM == j1)|base.B2i32(jM == j1) != 0 {
		goto dz
	}
dA:
	qi = m.G1
	if qi == 0 {
		goto dB
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	qo = m.G1
	if qo == 1 {
		n = eQ
		o = b
		p = d
		q = Q
		r = e
		s = ah
		t = eR
		u = eS
		v = eT
		w = f
		x = h
		y = bL
		z = ao
		A = j
		B = an
		C = i
		D = J
		E = K
		F = Z
		G = aa
		H = ac
		I = 2
		goto a
	}
	bQ = j8
	goto ay
dC:
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(qk))) = 0
	ql = m.G2
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = qn + 4
	j8 = 0
	goto E
dv:
	pF = m.G2
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = pH - 4
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	jM = pK
	goto dw
dx:
	if 1073741825 <= uint32(ah) {
		goto j
	}
	if ah == 0 {
		goto dD
	}
	jO = 1
	jP = ah - jO
	jQ = jP | int32(uint32(jP)>>(uint(jO)%32))
	jR = jQ | int32(uint32(jQ)>>2)
	jS = jR | int32(uint32(jR)>>4)
	jT = jS | int32(uint32(jS)>>8)
	jU = jT | int32(uint32(jT)>>16)
	if 536870911 <= uint32(jU) {
		goto j
	}
	eU = jU + 1
	jV = eU - int32(uint32(eU)>>2)
	if 536870912 <= uint32(jV) {
		goto j
	}
	jW = eU
	jX = jV
dE:
	jY = 3
	jZ = jW << (uint(jY) % 32)
	j0 = jX << (uint(jY) % 32)
	if !(uint32(j0^-1) < uint32(jZ)) {
		j8 = jZ + j0
		goto E
	}
j:
	goto dy
dD:
	jN = 1
	jW = jN
	jX = jN
	goto dE
dz:
	j2 = 0
	pN = m.G1
	if pN == 2 {
		goto dF
	}
	j3 = j2
dG:
	pU = m.G1
	if pU == 2 {
		goto dH
	}
	j4 = j2
dI:
	p1 = m.G1
	if p1 == 0 {
		goto dJ
	}
	eV = j3
dK:
	p3 = m.G1
	j5 = 0
	if base.B2i32(p3 == j5)|base.B2i32(j4 == j5) != 0 {
		goto dL
	}
dM:
	p6 = m.G1
	if p6 == 0 {
		goto dN
	}
dO:
	qh = m.G1
	if qh == 1 {
		goto dC
	}
	goto dA
dF:
	pO = m.G2
	pP = m.G2
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(pO))) = pQ - 4
	pR = m.G2
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	j3 = pT
	goto dG
dP:
	p7 = m.G2
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	*(*int32)(unsafe.Add(a, uint32(p8))) = 0
	p9 = m.G2
	qa = m.G2
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	j7 = 4
	*(*int32)(unsafe.Add(a, uint32(p9))) = qb + j7
	qc = m.G2
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	*(*int32)(unsafe.Add(a, uint32(qd))) = eV
	qe = m.G2
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(qe))) = qg + j7
	goto dO
dH:
	pV = m.G2
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = pX - 4
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	j4 = p0
	goto dI
dJ:
	p2 = *(*int32)(unsafe.Add(a, _consts[61]))
	eV = p2
	goto dK
dL:
	j6 = 1
	m.StepsLeft = c - 1
	p4 = Fn9808(m, 17001922, 33, j6, eV)
	a = m.M
	c = m.StepsLeft
	p5 = m.G1
	if p5 == j6 {
		goto dP
	}
	goto dM
dN:
	base.Wasm_trap_unreachable()
	for {
	}
dB:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	j9 = base.I32_div_u_s(Q, int32(22))
	ka = 4
	if uint32(ka) < uint32(j9) {
		goto dQ
	}
	eW = ka
dR:
	kb = eW << 2
	bd = eW
	aB = base.B2i32(uint32(kb^-1) < uint32(bQ))
	cD = kb
	goto aA
dQ:
	eW = j9
	goto dR
aB:
	if aB != 0 {
		bg = Q
		aC = bQ
		aD = cD
		goto u
	}
	bR = bQ + cD
	bS = int32(uint32(Q) >> 1)
	qr = base.B2i32(uint32(bS^-1) < uint32(bR))
	if uint32(bS^-1) < uint32(bR) {
		bg = qr
		aC = bR
		aD = bS
		goto u
	}
	cE = bR + bS
	eX = bR
	eY = bS
	goto aC
aD:
	eZ = 0
	qt = m.G1
	if qt == 2 {
		goto dS
	}
	ai = h
	af = cE
	be = eZ
	kc = eZ
dT:
	qC = m.G1
	if qC == 2 {
		goto dU
	}
	e0 = eZ
dV:
	qJ = m.G1
	if qJ != 0 {
		goto dW
	}
	cG = base.B2i32(uint32(af) < 8193)
dX:
	qK = m.G1
	if qK == 0 {
		goto dY
	}
	cH = be
	cI = cG
dZ:
	qO = m.G1
	kd = 0
	if base.B2i32(qO == kd)|base.B2i32(e0 == kd) != 0 {
		goto d0
	}
	bf = cH
d1:
	qR = m.G1
	if qR == 0 {
		goto d2
	}
	kg = ai
	kh = af
d3:
	e2 = kg
	e3 = kh
	e4 = bf
	e5 = cI
F:
	qT = m.G1
	if qT == 0 {
		goto G
	}
	e6 = e2
	e7 = e3
	e8 = e4
	e9 = e5
H:
	qU = m.G1
	if base.B2i32(qU == 0)|base.B2i32(e0 == 1) != 0 {
		goto d4
	}
d5:
	qW = m.G1
	if qW == 0 {
		goto d6
	}
G:
	q6 = m.G1
	if q6 == 1 {
		n = bd
		o = b
		p = d
		q = cE
		r = e
		s = ah
		t = aB
		u = eX
		v = eY
		w = f
		x = h
		y = bL
		z = ao
		A = j
		B = an
		C = i
		D = J
		E = K
		F = Z
		G = aa
		H = ac
		I = 3
		goto a
	}
	goto aE
dS:
	qu = m.G2
	qv = m.G2
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qu))) = qw - 16
	qx = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(qx)))
	qy = *(*int32)(unsafe.Add(a, uint32(cF)))
	qz = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	qA = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	qB = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	ai = qy
	af = qB
	be = qz
	kc = qA
	goto dT
I:
	qX = m.G2
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(qY))) = kn
	qZ = m.G2
	q0 = m.G2
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	*(*int32)(unsafe.Add(a, uint32(qZ))) = q1 + 4
	q2 = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(q2)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = kj
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = kk
	*(*int32)(unsafe.Add(a, uint32(cJ)+8)) = kl
	*(*int32)(unsafe.Add(a, uint32(cJ)+12)) = km
	q3 = m.G2
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	*(*int32)(unsafe.Add(a, uint32(q3))) = q5 + 16
	goto G
dU:
	qD = m.G2
	qE = m.G2
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	*(*int32)(unsafe.Add(a, uint32(qD))) = qF - 4
	qG = m.G2
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	qI = *(*int32)(unsafe.Add(a, uint32(qH)))
	e0 = qI
	goto dV
dW:
	cG = kc
	goto dX
dY:
	if cG != 0 {
		e2 = ai
		e3 = af
		e4 = be
		e5 = cG
		goto F
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aQ != 0 {
		goto d7
	}
d8:
	qN = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	if qN == -1 {
		e6 = ai
		e7 = af
		e8 = be
		e9 = aQ
		goto H
	}
	if 4294967284 <= uint32(af) {
		e6 = ai
		e7 = af
		e8 = be
		e9 = aQ
		goto H
	}
	cH = af + 12
	cI = aQ
	goto dZ
d7:
	qL = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	qM = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	if uint32(af) <= uint32(qL-qM) {
		e2 = ai
		e3 = af
		e4 = be
		e5 = aQ
		goto F
	}
	goto d8
d0:
	m.StepsLeft = c - 1
	qP = Fn4586(m, cH)
	a = m.M
	c = m.StepsLeft
	qQ = m.G1
	if qQ == 1 {
		kj = ai
		kk = af
		kl = cH
		km = cI
		kn = 0
		goto I
	}
	bf = qP
	goto d1
d2:
	*(*int32)(unsafe.Add(a, uint32(bf))) = cI
	*(*int32)(unsafe.Add(a, uint32(ai))) = bf
	ke = 8
	*(*int32)(unsafe.Add(a, uint32(bf+ke))) = 0
	*(*int32)(unsafe.Add(a, uint32(bf+4))) = af
	e1 = ai + ke
	qS = *(*int32)(unsafe.Add(a, uint32(e1)))
	kf = qS + 1
	*(*int32)(unsafe.Add(a, uint32(e1))) = kf
	kg = kf
	kh = e1
	goto d3
d4:
	m.StepsLeft = c - 1
	Fn9175(m)
	a = m.M
	c = m.StepsLeft
	ki = 1
	qV = m.G1
	if qV == ki {
		kj = e6
		kk = e7
		kl = e8
		km = e9
		kn = ki
		goto I
	}
	goto d5
d6:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	R = bL
	goto aG
aH:
	q9 = m.G1
	if q9 == 2 {
		goto d9
	}
	bi = ah
	ko = L
	aj = h
	cK = L
	cL = L
	bj = R
ea:
	rk = m.G1
	if rk == 2 {
		goto eb
	}
	cM = L
ec:
	rr = m.G1
	if rr != 0 {
		goto ed
	}
	cN = base.B2i32(1073741825 <= uint32(bi))
ee:
	rs = m.G1
	if rs == 0 {
		goto ef
	}
	aE = bi
	aF = cN
	cO = cK
	aR = cL
eg:
	rt = m.G1
	if rt == 0 {
		goto eh
	}
	fe = cO
ei:
	rv = m.G1
	kz = 0
	if base.B2i32(rv == kz)|base.B2i32(cM == kz) != 0 {
		goto ej
	}
	kA = aR
ek:
	ff = fe
	bT = kA
el:
	ry = m.G1
	if ry == 0 {
		goto em
	}
	aT = aF
	cP = ff
	bk = bT
en:
	rz = m.G1
	if rz == 0 {
		goto eo
	}
	fj = cP
ep:
	rB = m.G1
	if base.B2i32(rB == 0)|base.B2i32(cM == 1) != 0 {
		goto eq
	}
	kF = aj
er:
	kG = fj
	fk = kF
es:
	rE = m.G1
	if rE == 0 {
		goto et
	}
	cQ = aE
	cR = aT
	cS = fk
	cT = kG
	cU = bk
k:
	rF = m.G1
	if base.B2i32(rF == 0)|base.B2i32(cM == 2) != 0 {
		goto eu
	}
ev:
	sb = m.G1
	if sb == 0 {
		goto ew
	}
J:
	sl = m.G1
	if sl == 1 {
		n = bd
		o = b
		p = d
		q = bg
		r = e
		s = ah
		t = aB
		u = aC
		v = aD
		w = f
		x = h
		y = R
		z = ao
		A = j
		B = an
		C = i
		D = J
		E = K
		F = Z
		G = aa
		H = ac
		I = 4
		goto a
	}
	goto aI
d9:
	ra = m.G2
	rb = m.G2
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	*(*int32)(unsafe.Add(a, uint32(ra))) = rc - 24
	rd = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(rd)))
	re = *(*int32)(unsafe.Add(a, uint32(bh)))
	rf = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	rg = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	rh = *(*int32)(unsafe.Add(a, uint32(bh)+20))
	ri = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	rj = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	bi = rj
	ko = rf
	aj = re
	cK = rg
	cL = rh
	bj = ri
	goto ea
l:
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	*(*int32)(unsafe.Add(a, uint32(sd))) = fr
	se = m.G2
	sf = m.G2
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	*(*int32)(unsafe.Add(a, uint32(se))) = sg + 4
	sh = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(sh)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = fo
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = fm
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = fn
	*(*int32)(unsafe.Add(a, uint32(bl)+16)) = fp
	*(*int32)(unsafe.Add(a, uint32(bl)+20)) = fq
	si = m.G2
	sj = m.G2
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	*(*int32)(unsafe.Add(a, uint32(si))) = sk + 24
	goto J
eb:
	rl = m.G2
	rm = m.G2
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	*(*int32)(unsafe.Add(a, uint32(rl))) = rn - 4
	ro = m.G2
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	cM = rq
	goto ec
ed:
	cN = ko
	goto ee
ef:
	if cN != 0 {
		cQ = bi
		cR = cN
		cS = aj
		cT = cK
		cU = cL
		goto k
	}
	if bi != 0 {
		goto ex
	}
	fb = 1
ey:
	kw = *(*int32)(unsafe.Add(a, uint32(aj)))
	aE = fb
	aF = fb << 3
	cO = base.B2i32(kw == 0)
	aR = kw
	goto eg
ex:
	kp = 1
	kq = bi - kp
	kr = kq | int32(uint32(kq)>>(uint(kp)%32))
	ks = kr | int32(uint32(kr)>>2)
	kt = ks | int32(uint32(ks)>>4)
	ku = kt | int32(uint32(kt)>>8)
	kv = int32(uint32(ku) >> 16)
	fa = ku | kv
	if 536870911 <= uint32(fa) {
		cQ = fa
		cR = kv
		cS = aj
		cT = cK
		cU = cL
		goto k
	}
	fb = fa + 1
	goto ey
eh:
	if cO != 0 {
		fd = cO
		goto m
	}
	ru = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	fc = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	kx = ru - fc
	ky = fc + aR
	aS = (-12 - ky) & 3
	if uint32(kx) < uint32(aS) {
		fd = aS
		goto m
	}
	if uint32(kx-aS) < uint32(aF) {
		fd = aS
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(aR+8))) = aF + fc + aS
	ff = aS
	bT = ky + 12 + aS
	goto el
m:
	fe = fd
	goto ei
ej:
	m.StepsLeft = c - 1
	rw = Fn9176(m, aj, aF, 4)
	a = m.M
	c = m.StepsLeft
	rx = m.G1
	if rx == 1 {
		fm = aE
		fn = aF
		fo = aj
		fp = fe
		fq = aR
		fr = 0
		goto l
	}
	kA = rw
	goto ek
em:
	if aF != 0 {
		goto ez
	}
eA:
	*(*int32)(unsafe.Add(a, uint32(bj))) = bT
	fg = aE - int32(uint32(aE)>>2)
	if 536870912 <= uint32(fg) {
		cQ = aE
		cR = fg
		cS = aj
		cT = ff
		cU = bT
		goto k
	}
	kB = *(*int32)(unsafe.Add(a, uint32(aj)))
	aT = kB
	cP = base.B2i32(kB == 0)
	bk = fg << 3
	goto en
ez:
	base.MemoryFill(m, bT, int32(0), aF)
	goto eA
eo:
	if cP != 0 {
		fi = cP
		goto n
	}
	rA = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	fh = *(*int32)(unsafe.Add(a, uint32(aT+8)))
	kC = rA - fh
	kD = aT + fh
	aU = (-12 - kD) & 3
	if uint32(kC) < uint32(aU) {
		fi = aU
		goto n
	}
	if uint32(kC-aU) < uint32(bk) {
		fi = aU
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(aT+8))) = aU + (fh + bk)
	kG = aU
	fk = aU + (kD + 12)
	goto es
n:
	fj = fi
	goto ep
eq:
	m.StepsLeft = c - 1
	rC = Fn9176(m, aj, bk, 4)
	a = m.M
	c = m.StepsLeft
	kE = 1
	rD = m.G1
	if rD == kE {
		fm = aE
		fn = aT
		fo = aj
		fp = fj
		fq = bk
		fr = kE
		goto l
	}
	kF = rC
	goto er
et:
	*(*int32)(unsafe.Add(a, uint32(bj+12))) = aE
	*(*int32)(unsafe.Add(a, uint32(bj+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(bj+4))) = fk
	goto J
eu:
	kH = 0
	rG = m.G1
	if rG == 2 {
		goto eB
	}
	kI = kH
eC:
	rN = m.G1
	if rN == 2 {
		goto eD
	}
	kJ = kH
eE:
	rU = m.G1
	if rU == 0 {
		goto eF
	}
	fl = kI
eG:
	rW = m.G1
	kK = 0
	if base.B2i32(rW == kK)|base.B2i32(kJ == kK) != 0 {
		goto eH
	}
eI:
	rZ = m.G1
	if rZ == 0 {
		goto eJ
	}
eK:
	sa = m.G1
	if sa == 1 {
		fm = cQ
		fn = cR
		fo = cS
		fp = cT
		fq = cU
		fr = 2
		goto l
	}
	goto ev
eB:
	rH = m.G2
	rI = m.G2
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(rH))) = rJ - 4
	rK = m.G2
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	kI = rM
	goto eC
eL:
	r0 = m.G2
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)))
	*(*int32)(unsafe.Add(a, uint32(r1))) = 0
	r2 = m.G2
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	kM = 4
	*(*int32)(unsafe.Add(a, uint32(r2))) = r4 + kM
	r5 = m.G2
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	*(*int32)(unsafe.Add(a, uint32(r6))) = fl
	r7 = m.G2
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	*(*int32)(unsafe.Add(a, uint32(r7))) = r9 + kM
	goto eK
eD:
	rO = m.G2
	rP = m.G2
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	*(*int32)(unsafe.Add(a, uint32(rO))) = rQ - 4
	rR = m.G2
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	kJ = rT
	goto eE
eF:
	rV = *(*int32)(unsafe.Add(a, _consts[61]))
	fl = rV
	goto eG
eH:
	kL = 1
	m.StepsLeft = c - 1
	rX = Fn9808(m, 17001922, 33, kL, fl)
	a = m.M
	c = m.StepsLeft
	rY = m.G1
	if rY == kL {
		goto eL
	}
	goto eI
eJ:
	base.Wasm_trap_unreachable()
	for {
	}
ew:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	l = an
	goto aK
aL:
	cV = 0
	so = m.G1
	if so == 2 {
		goto eM
	}
	bV = l
	kN = cV
	bW = bd
	fs = cV
	cW = h
eN:
	sy = m.G1
	if sy == 2 {
		goto eO
	}
	ft = cV
eP:
	sF = m.G1
	if sF != 0 {
		goto eQ
	}
	cX = base.B2i32(1073741824 <= uint32(bW))
eR:
	sG = m.G1
	if sG == 0 {
		goto eS
	}
	aV = cX
	kP = cV
	bm = fs
eT:
	sH = m.G1
	if sH == 0 {
		goto eU
	}
eV:
	sJ = m.G1
	kS = 0
	if base.B2i32(sJ == kS)|base.B2i32(ft == kS) != 0 {
		goto eW
	}
	kT = aV
eX:
	cZ = kT
eY:
	sM = m.G1
	if sM == 0 {
		goto eZ
	}
	kU = cZ
	kV = bm
e0:
	sN = m.G1
	if base.B2i32(sN == 0)|base.B2i32(ft == 1) != 0 {
		goto e1
	}
e2:
	tj = m.G1
	if tj == 0 {
		goto e3
	}
K:
	tt = m.G1
	if tt == 1 {
		n = bd
		o = b
		p = d
		q = bg
		r = e
		s = ah
		t = aB
		u = aC
		v = aD
		w = f
		x = h
		y = R
		z = ao
		A = j
		B = l
		C = i
		D = J
		E = K
		F = Z
		G = aa
		H = ac
		I = 5
		goto a
	}
	goto aM
eM:
	sp = m.G2
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(sp))) = sr - 20
	ss = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(ss)))
	st = *(*int32)(unsafe.Add(a, uint32(bU)))
	su = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	sv = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	sw = *(*int32)(unsafe.Add(a, uint32(bU)+16))
	sx = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	bV = sx
	kN = sv
	bW = su
	fs = sw
	cW = st
	goto eN
L:
	tk = m.G2
	tl = *(*int32)(unsafe.Add(a, uint32(tk)))
	*(*int32)(unsafe.Add(a, uint32(tl))) = k5
	tm = m.G2
	tn = m.G2
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	*(*int32)(unsafe.Add(a, uint32(tm))) = to + 4
	tp = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(tp)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = cW
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = k3
	*(*int32)(unsafe.Add(a, uint32(bX)+16)) = k4
	tq = m.G2
	tr = m.G2
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	*(*int32)(unsafe.Add(a, uint32(tq))) = ts + 20
	goto K
eO:
	sz = m.G2
	sA = m.G2
	sB = *(*int32)(unsafe.Add(a, uint32(sA)))
	*(*int32)(unsafe.Add(a, uint32(sz))) = sB - 4
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	ft = sE
	goto eP
eQ:
	cX = kN
	goto eR
eS:
	if cX != 0 {
		kU = cX
		kV = fs
		goto e0
	}
	kO = *(*int32)(unsafe.Add(a, uint32(cW)))
	aV = kO
	kP = base.B2i32(kO == 0)
	bm = bW << 2
	goto eT
eU:
	if kP != 0 {
		goto M
	}
	sI = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	fu = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	kQ = sI - fu
	kR = aV + fu
	cY = (-12 - kR) & 3
	if uint32(kQ) < uint32(cY) {
		goto M
	}
	if !(uint32(kQ-cY) < uint32(bm)) {
		*(*int32)(unsafe.Add(a, uint32(aV+8))) = cY + (bm + fu)
		cZ = cY + (kR + 12)
		goto eY
	}
M:
	goto eV
eW:
	m.StepsLeft = c - 1
	sK = Fn9176(m, cW, bm, 4)
	a = m.M
	c = m.StepsLeft
	sL = m.G1
	if sL == 1 {
		k3 = aV
		k4 = bm
		k5 = 0
		goto L
	}
	kT = sK
	goto eX
eZ:
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	*(*int32)(unsafe.Add(a, uint32(bV))) = 1
	*(*int32)(unsafe.Add(a, uint32(bV+8))) = cZ
	*(*int32)(unsafe.Add(a, uint32(bV+4))) = bW
	goto K
e1:
	kW = 0
	sO = m.G1
	if sO == 2 {
		goto e4
	}
	kX = kW
e5:
	sV = m.G1
	if sV == 2 {
		goto e6
	}
	kY = kW
e7:
	s2 = m.G1
	if s2 == 0 {
		goto e8
	}
	fv = kX
e9:
	s4 = m.G1
	kZ = 0
	if base.B2i32(s4 == kZ)|base.B2i32(kY == kZ) != 0 {
		goto fa
	}
fb:
	s7 = m.G1
	if s7 == 0 {
		goto fc
	}
fd:
	k2 = 1
	ti = m.G1
	if ti == k2 {
		k3 = kU
		k4 = kV
		k5 = k2
		goto L
	}
	goto e2
e4:
	sP = m.G2
	sQ = m.G2
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)))
	*(*int32)(unsafe.Add(a, uint32(sP))) = sR - 4
	sS = m.G2
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	kX = sU
	goto e5
fe:
	s8 = m.G2
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	*(*int32)(unsafe.Add(a, uint32(s9))) = 0
	ta = m.G2
	tb = m.G2
	tc = *(*int32)(unsafe.Add(a, uint32(tb)))
	k1 = 4
	*(*int32)(unsafe.Add(a, uint32(ta))) = tc + k1
	td = m.G2
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	*(*int32)(unsafe.Add(a, uint32(te))) = fv
	tf = m.G2
	tg = m.G2
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	*(*int32)(unsafe.Add(a, uint32(tf))) = th + k1
	goto fd
e6:
	sW = m.G2
	sX = m.G2
	sY = *(*int32)(unsafe.Add(a, uint32(sX)))
	*(*int32)(unsafe.Add(a, uint32(sW))) = sY - 4
	sZ = m.G2
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)))
	kY = s1
	goto e7
e8:
	s3 = *(*int32)(unsafe.Add(a, _consts[61]))
	fv = s3
	goto e9
fa:
	k0 = 1
	m.StepsLeft = c - 1
	s5 = Fn9808(m, 17001922, 33, k0, fv)
	a = m.M
	c = m.StepsLeft
	s6 = m.G1
	if s6 == k0 {
		goto fe
	}
	goto fb
fc:
	base.Wasm_trap_unreachable()
	for {
	}
e3:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	c0 = bd
	goto aO
aP:
	if c0 != 0 {
		f7 = c0
		f8 = bg
		f9 = ah
		av = aB
		ga = aC
		b2 = aD
		V = ao
		W = Z
		X = aa
		Y = ac
		goto y
	}
	tw = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if tw != 0 {
		goto ff
	}
fg:
	tx = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = tx
	k6 = *(*int32)(unsafe.Add(a, uint32(e+24)))
	c1 = e + 20
	c2 = base.B2i32(k6 == 0)
	bn = k6
	goto aQ
ff:
	zF = *(*int64)(unsafe.Add(a, uint32(e+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+356)) = zF
	goto fg
aR:
	if c2 != 0 {
		fz = c1
		fA = c2
		c6 = bn
		goto w
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(c1)))
	m.StepsLeft = c - 1
	bY = Fn9235(m, k7, bn+k7)
	a = m.M
	c = m.StepsLeft
	tz = base.B2i32(bY == 0)
	if bY == 0 {
		fz = bY
		fA = tz
		c6 = bn
		goto w
	}
	tA = *(*int32)(unsafe.Add(a, uint32(b)+336))
	bZ = bY
	c3 = base.B2i32(tA == bY)
	goto aS
aT:
	if c3 != 0 {
		fx = c3
		fy = bn
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = bZ
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+340))
	k8 = base.B2i32(c4 == 0)
	if c4 == 0 {
		fx = k8
		fy = c4
		goto v
	}
	fw = k8
	c5 = c4
	goto aU
aV:
	m.StepsLeft = c - 1
	m.T0[c5].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	tD = m.G1
	if tD == 1 {
		n = bZ
		o = b
		p = d
		q = fw
		r = e
		s = c5
		t = aB
		u = aC
		v = aD
		w = f
		x = h
		y = R
		z = ao
		A = j
		B = l
		C = i
		D = J
		E = K
		F = Z
		G = aa
		H = ac
		I = 6
		goto a
	}
	goto aW
aX:
	k9 = b + 486
	la = base.B2i32(bZ != 18097328)
	*(*uint8)(unsafe.Add(a, uint32(k9))) = uint8(la)
	lb = la
	lc = k9
	goto aY
aZ:
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(e+47))))
	*(*uint8)(unsafe.Add(a, uint32(b+485))) = uint8(tG)
	tH = int32(*(*uint16)(unsafe.Add(a, uint32(e+44))))
	*(*uint16)(unsafe.Add(a, uint32(b+476))) = uint16(tH)
	tI = *(*int32)(unsafe.Add(a, uint32(e+40)))
	*(*int32)(unsafe.Add(a, uint32(b+472))) = tI
	tJ = int32(*(*uint8)(unsafe.Add(a, uint32(e+49))))
	*(*uint8)(unsafe.Add(a, uint32(b+479))) = uint8(tJ)
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(e+51))))
	*(*uint8)(unsafe.Add(a, uint32(b+480))) = uint8(tK)
	tL = *(*int32)(unsafe.Add(a, uint32(e+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = tL
	fB = b + 478
	fC = e + 32
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = 0
	fF = base.B2i32(fD != fE)
	*(*uint8)(unsafe.Add(a, uint32(fB))) = uint8(fF)
	ld = base.B2i32(fD == fE)
	if fD == fE {
		f7 = ld
		f8 = fB
		f9 = c6
		av = fF
		ga = aC
		b2 = aD
		V = ao
		W = Z
		X = aa
		Y = fC
		goto y
	}
	le = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+489)) = uint8(le)
	lf = ld
	lg = fB
	lh = fF
	li = le
	aG = b + 312
	aH = b + 288
	aW = fC
	goto a0
a2:
	tN = *(*int32)(unsafe.Add(a, uint32(e+36)))
	tO = *(*int32)(unsafe.Add(a, uint32(aH)))
	ln = *(*int32)(unsafe.Add(a, uint32(aG)))
	c9 = ln
	fG = base.B2i32(ln == 0)
	au = tO
	ak = tN + ap*12
	goto a3
a4:
	if fG == 0 {
		goto fh
	}
	bo = *(*int32)(unsafe.Add(a, uint32(j)))
	tQ = base.B2i32(bo == 0)
	if bo == 0 {
		fH = bo
		fI = tQ
		fJ = c7
		fK = c8
		goto o
	}
	tR = *(*int32)(unsafe.Add(a, uint32(bo+4)))
	da = bo + 8
	bp = *(*int32)(unsafe.Add(a, uint32(da)))
	db = tR - bp
	lp = bo + bp
	aX = (-12 - lp) & 3
	if uint32(db) < uint32(aX) {
		fH = aX
		fI = da
		fJ = db
		fK = bp
		goto o
	}
	tS = base.B2i32(uint32(db-aX) < 32)
	if uint32(db-aX) < 32 {
		fH = aX
		fI = da
		fJ = tS
		fK = bp
		goto o
	}
	lq = aX + bp + 32
	*(*int32)(unsafe.Add(a, uint32(da))) = lq
	lr = lp + 12
	ab = lr + aX
	fP = lr
	fQ = lq
	fR = bp
	goto x
fh:
	lo = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = lo
	ab = c9
	fP = lo
	fQ = c7
	fR = c8
	goto x
o:
	fL = fH
	fM = fI
	fN = fJ
	fO = fK
	goto a5
a6:
	m.StepsLeft = c - 1
	tU = Fn9176(m, j, 32, 4)
	a = m.M
	c = m.StepsLeft
	tV = m.G1
	if tV == 1 {
		n = fL
		o = b
		p = d
		q = fM
		r = e
		s = au
		t = fN
		u = fO
		v = ak
		w = f
		x = h
		y = R
		z = ap
		A = j
		B = l
		C = i
		D = J
		E = K
		F = aG
		G = aH
		H = aW
		I = 7
		goto a
	}
	ls = tU
	goto a7
a8:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if au == 0 {
		goto fi
	}
	tX = *(*int32)(unsafe.Add(a, uint32(au+8)))
	if ap != 0 {
		goto fj
	}
	lt = dc
fk:
	tZ = int32(*(*uint8)(unsafe.Add(a, uint32(au+29))))
	lu = tX + 1
	fS = lt
	lv = tZ
fl:
	n4 = 0
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = n4
	*(*int64)(unsafe.Add(a, uint32(ab)+21)) = n4
	*(*int32)(unsafe.Add(a, uint32(ab))) = au
	fT = 0
	*(*uint8)(unsafe.Add(a, uint32(ab)+31)) = uint8(fT)
	*(*uint8)(unsafe.Add(a, uint32(ab)+29)) = uint8(lv)
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = fS
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = lu
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = dc
	*(*int32)(unsafe.Add(a, uint32(aH))) = ab
	*(*uint8)(unsafe.Add(a, uint32(ab)+30)) = uint8(base.B2i32(ap == fT))
	t0 = int32(*(*uint8)(unsafe.Add(a, uint32(ak+8))))
	lw = t0 | 16
	*(*uint8)(unsafe.Add(a, uint32(ab+28))) = uint8(lw)
	t1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	dd = base.B2i32(t1 == fT)
	fU = lw
	fV = fS
	fW = dc
	goto a9
fi:
	lu = 1
	fS = dc
	lv = 0
	goto fl
fj:
	tY = *(*int32)(unsafe.Add(a, uint32(au+12)))
	lt = tY
	goto fk
ba:
	if dd != 0 {
		lW = dd
		f3 = fU
		f4 = au
		f5 = fV
		f6 = fW
		goto bw
	}
	lx = 0
	goto bb
bd:
	t4 = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	lC = t4 + aY<<3
	t5 = *(*int32)(unsafe.Add(a, uint32(lC)))
	t6 = *(*int32)(unsafe.Add(a, uint32(lC+4)))
	lD = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = t6
	de = base.B2i32(lD == 0)
	aZ = t5
	bq = lD
	goto be
bf:
	if de != 0 {
		lG = de
		goto N
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	lE = bq + 8
	df = *(*int32)(unsafe.Add(a, uint32(lE)))
	if uint32(t8-df) < uint32(ad) {
		lG = df
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(lE))) = ad + df
	lF = df + bq
	lJ = lF
	a0 = lF + 12
	goto bj
N:
	fX = lG
	goto bg
bh:
	lH = 1
	m.StepsLeft = c - 1
	ua = Fn9176(m, h, ad, lH)
	a = m.M
	c = m.StepsLeft
	ub = m.G1
	if ub == lH {
		n = ad
		o = b
		p = d
		q = fX
		r = e
		s = aY
		t = aZ
		u = bq
		v = ak
		w = f
		x = h
		y = R
		z = ap
		A = j
		B = l
		C = i
		D = J
		E = K
		F = aG
		G = aH
		H = aW
		I = 8
		goto a
	}
	lI = ua
	goto bi
bk:
	ud = base.B2i32(ad == 0)
	if ad == 0 {
		fY = ud
		goto O
	}
	lK = base.B2i32(ad == 0)
	if ad == 0 {
		fY = lK
		goto O
	}
	base.MemoryCopy(m, a0, aZ, ad)
	fY = lK
O:
	fZ = fY
	goto bl
bm:
	uf = m.G1
	if uf == 2 {
		goto fm
	}
	dh = h
	f0 = R
	f1 = a0
	f2 = ad
fn:
	uo = m.G1
	up = m.G1
	if up == 2 {
		goto fo
	}
	lL = 0
fp:
	if base.B2i32(uo == 0)|base.B2i32(lL == 0) != 0 {
		goto fq
	}
	lN = dh
fr:
	uy = m.G1
	if uy == 0 {
		goto fs
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	uI = m.G1
	if uI == 1 {
		n = ad
		o = b
		p = d
		q = fZ
		r = e
		s = aY
		t = aZ
		u = a0
		v = ak
		w = f
		x = h
		y = R
		z = ap
		A = j
		B = l
		C = i
		D = J
		E = K
		F = aG
		G = aH
		H = aW
		I = 9
		goto a
	}
	b0 = lO
	goto bn
fm:
	ug = m.G2
	uh = m.G2
	ui = *(*int32)(unsafe.Add(a, uint32(uh)))
	*(*int32)(unsafe.Add(a, uint32(ug))) = ui - 16
	uj = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(uj)))
	uk = *(*int32)(unsafe.Add(a, uint32(dg)))
	ul = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	um = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	un = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	dh = uk
	f0 = ul
	f1 = um
	f2 = un
	goto fn
ft:
	uz = m.G2
	uA = *(*int32)(unsafe.Add(a, uint32(uz)))
	*(*int32)(unsafe.Add(a, uint32(uA))) = 0
	uB = m.G2
	uC = m.G2
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	*(*int32)(unsafe.Add(a, uint32(uB))) = uD + 4
	uE = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(uE)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dh
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = f0
	*(*int32)(unsafe.Add(a, uint32(di)+8)) = f1
	*(*int32)(unsafe.Add(a, uint32(di)+12)) = f2
	uF = m.G2
	uG = m.G2
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	*(*int32)(unsafe.Add(a, uint32(uF))) = uH + 16
	lO = 0
	goto P
fo:
	uq = m.G2
	ur = m.G2
	us = *(*int32)(unsafe.Add(a, uint32(ur)))
	*(*int32)(unsafe.Add(a, uint32(uq))) = us - 4
	ut = m.G2
	uu = *(*int32)(unsafe.Add(a, uint32(ut)))
	uv = *(*int32)(unsafe.Add(a, uint32(uu)))
	lL = uv
	goto fp
fq:
	lM = 1
	m.StepsLeft = c - 1
	uw = Fn9215(m, dh, f0, f1, f2, lM)
	a = m.M
	c = m.StepsLeft
	ux = m.G1
	if ux == lM {
		goto ft
	}
	lN = uw
	goto fr
fs:
	lO = lN
	goto P
bo:
	b1 = fZ
	goto bp
bq:
	lP = uJ
	goto br
bs:
	uL = m.G1
	if base.B2i32(uL == 0)|base.B2i32(k == 10) != 0 {
		goto fu
	}
fv:
	goto bt
fu:
	lQ = 0
	lR = 1
	m.StepsLeft = c - 1
	Fn9358(m, b, b0, lQ, lQ, lR)
	a = m.M
	c = m.StepsLeft
	uM = m.G1
	if uM == lR {
		n = b0
		o = b
		p = d
		q = b1
		r = e
		s = aY
		t = aZ
		u = a0
		v = ak
		w = f
		x = h
		y = R
		z = ap
		A = j
		B = l
		C = i
		D = J
		E = K
		F = aG
		G = aH
		H = aW
		I = 10
		goto a
	}
	goto fv
bu:
	dj = aY + 1
	lS = *(*int32)(unsafe.Add(a, uint32(ak)))
	lT = base.B2i32(uint32(dj) < uint32(lS))
	if uint32(dj) < uint32(lS) {
		ly = lT
		lz = b1
		aY = dj
		lA = aZ
		lB = a0
		goto bc
	}
	lU = lT
	lV = dj
	goto bv
bx:
	dk = ap + 1
	lX = *(*int32)(unsafe.Add(a, uint32(aW)))
	lY = base.B2i32(uint32(dk) < uint32(lX))
	if uint32(dk) < uint32(lX) {
		lj = lY
		lk = f3
		ll = f4
		c7 = f5
		c8 = f6
		lm = ak
		ap = dk
		goto a1
	}
	lZ = lY
	l5 = dk
	goto by
bz:
	uQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if uQ == 0 {
		goto fw
	}
fx:
	l6 = b + 96
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	br = b + 88
	dl = base.B2i32(l7 == 0)
	bs = l7
	bt = l6
	goto bA
fw:
	*(*int32)(unsafe.Add(a, uint32(i))) = 4
	goto fx
bB:
	if dl != 0 {
		gd = dl
		b3 = bs
		goto z
	}
	gb = bs & 63
	if gb != 0 {
		gd = gb
		b3 = bs
		goto z
	}
	gc = gb
	goto bC
bD:
	m.StepsLeft = c - 1
	Fn9359(m, j, br)
	a = m.M
	c = m.StepsLeft
	uT = m.G1
	if uT == 1 {
		n = br
		o = b
		p = d
		q = gc
		r = e
		s = bs
		t = av
		u = bt
		v = b2
		w = f
		x = h
		y = R
		z = V
		A = j
		B = l
		C = i
		D = J
		E = K
		F = W
		G = X
		H = Y
		I = 11
		goto a
	}
	goto bE
bF:
	l8 = b + 96
	uV = *(*int32)(unsafe.Add(a, uint32(l8)))
	l9 = l8
	ma = uV
	goto bG
bH:
	*(*int32)(unsafe.Add(a, uint32(bt))) = b3 + 1
	zG = *(*int64)(unsafe.Add(a, uint32(br)))
	*(*int64)(unsafe.Add(a, uint32(br))) = zG << 1
	uX = *(*int32)(unsafe.Add(a, uint32(b)+176))
	dm = uX - d
	uY = base.B2i32(dm < 0)
	if dm < 0 {
		hx = dm
		hy = uY
		hz = b3
		hA = av
		hB = bt
		hC = b2
		hD = h
		hE = R
		hF = V
		hG = j
		hH = l
		hI = i
		hJ = J
		hK = K
		hL = W
		hM = X
		hN = Y
		goto ck
	}
	aw = f + 8
	mb = 10
	dn = d
	b4 = dm
fy:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(b4) < 8 {
		goto fz
	}
	mc = 8
	zH = *(*int64)(unsafe.Add(a, uint32(dn)))
	n5 = zH ^ base.I64_extend_i32_u(mb)*72340172838076673
	n6 = -9187201950435737472
	if (72340172838076672-n5|n5)&n6 == n6 {
		dn = dn + mc
		b4 = b4 - mc
		goto fy
	}
fA:
	ge = 0
fB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	md = ge + dn
	uZ = int32(*(*uint8)(unsafe.Add(a, uint32(md))))
	if uZ == mb {
		do = md
		goto fC
	}
	me = ge + 1
	if b4 != me {
		ge = me
		goto fB
	}
fD:
	do = 0
fC:
	if do != 0 {
		goto fE
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	mf = u0
fF:
	ax = mf - d
	dp = 0
	n7 = 0
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = n7
	*(*int64)(unsafe.Add(a, uint32(aw))) = n7
	if ax == dp {
		dr = dp
		goto p
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(d+ax-1))))
	if uint32(ax) < 3 {
		goto q
	}
	u1 = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if u1 != 48111 {
		goto q
	}
	u2 = int32(*(*uint16)(unsafe.Add(a, uint32(d+1))))
	if u2 != 49083 {
		goto q
	}
	u3 = 1
	*(*uint8)(unsafe.Add(a, uint32(aw)+12)) = uint8(u3)
	mg = 3
	b6 = d + mg
	gk = ax - mg
Q:
	mp = 10
	b7 = gk - base.B2i32(gf == mp)
	if gf != mp {
		gl = b7
		goto R
	}
	if b7 == 0 {
		gl = b7
		goto R
	}
	u8 = int32(*(*uint8)(unsafe.Add(a, uint32(b6+b7-1))))
	gl = b7 - base.B2i32(u8 == 13)
R:
	if gl != 7 {
		dr = dp
		goto p
	}
	u9 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if u9 != 1313169247 {
		dr = dp
		goto p
	}
	va = *(*int32)(unsafe.Add(a, uint32(b6+3)))
	dr = base.B2i32(va == 1600078926)
p:
	*(*uint8)(unsafe.Add(a, uint32(aw)+13)) = uint8(dr)
S:
	vb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	ds = base.B2i32(vb != 1)
	dt = aw
	aq = do
	a1 = ax
	goto bI
fz:
	if b4 == 0 {
		goto fD
	}
	goto fA
fE:
	mf = do + 1
	goto fF
q:
	if uint32(ax) < 3 {
		b6 = d
		gk = ax
		goto Q
	}
	u4 = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if u4 != 8483 {
		b6 = d
		gk = ax
		goto Q
	}
	gg = ax - base.B2i32(gf == 10)
	if uint32(gg) < 4 {
		goto T
	}
	m.StepsLeft = c - 1
	mh = Fn9316(m, d, 114, gg-3)
	a = m.M
	c = m.StepsLeft
	if mh == 0 {
		goto T
	}
	gh = d + gg
	dq = mh
fG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gi = dq + 1
	u5 = int32(*(*uint16)(unsafe.Add(a, uint32(gi))))
	if u5 == 25205 {
		goto fH
	}
fI:
	m.StepsLeft = c - 1
	mi = Fn9316(m, gi, 114, gh-3-gi)
	a = m.M
	c = m.StepsLeft
	if mi != 0 {
		dq = mi
		goto fG
	}
T:
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = 1
	goto S
fJ:
	mj = 2
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = mj
	gj = dq + 4
	mk = gh - gj
	if uint32(mk) < uint32(mj) {
		goto r
	}
	ml = mk - 1
	m.StepsLeft = c - 1
	mm = Fn9316(m, gj, 32, ml)
	a = m.M
	c = m.StepsLeft
	if mm == 0 {
		goto r
	}
	mn = mm
fK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b5 = mn + 1
	u7 = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if u7 != 45 {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = b5
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = gh - b5
r:
	goto S
fH:
	u6 = int32(*(*uint16)(unsafe.Add(a, uint32(dq+2))))
	if u6 == 31074 {
		goto fJ
	}
	goto fI
fL:
	m.StepsLeft = c - 1
	mo = Fn9316(m, b5, 32, gj+ml-b5)
	a = m.M
	c = m.StepsLeft
	if mo != 0 {
		mn = mo
		goto fK
	}
	goto r
bJ:
	if ds != 0 {
		dw = ds
		bu = dt
		goto e
	}
	vd = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = vd + 3
	mq = *(*int32)(unsafe.Add(a, uint32(b)+336))
	ve = base.B2i32(mq == 18097328)
	if mq == 18097328 {
		dw = ve
		bu = dt
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 18097328
	du = *(*int32)(unsafe.Add(a, uint32(b)+340))
	mr = base.B2i32(du == 0)
	if du == 0 {
		dw = du
		bu = mr
		goto e
	}
	dv = du
	gm = mr
	goto bK
bL:
	m.StepsLeft = c - 1
	m.T0[dv].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	vg = m.G1
	if vg == 1 {
		n = dv
		o = b
		p = d
		q = gm
		r = e
		s = aq
		t = av
		u = bt
		v = a1
		w = f
		x = h
		y = R
		z = V
		A = j
		B = l
		C = i
		D = J
		E = K
		F = W
		G = X
		H = Y
		I = 12
		goto a
	}
	goto bM
bN:
	aI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aI != 0 {
		goto fM
	}
fN:
	vi = base.B2i32(e == 0)
	if e == 0 {
		dL = vi
		dM = b
		cj = d
		dN = bu
		dO = e
		ck = aq
		dP = av
		dQ = aI
		dR = a1
		dS = k
		dT = f
		dU = h
		dV = R
		dW = V
		dX = j
		dY = l
		dZ = i
		d0 = J
		d1 = K
		d2 = W
		d3 = X
		d4 = Y
		goto f
	}
	vj = base.B2i32(aI == 2)
	if aI == 2 {
		dL = vj
		dM = b
		cj = d
		dN = bu
		dO = e
		ck = aq
		dP = av
		dQ = aI
		dR = a1
		dS = k
		dT = f
		dU = h
		dV = R
		dW = V
		dX = j
		dY = l
		dZ = i
		d0 = J
		d1 = K
		d2 = W
		d3 = X
		d4 = Y
		goto f
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(e+44))))
	mt = gn & 2
	if mt != 0 {
		dL = gn
		dM = b
		cj = d
		dN = mt
		dO = e
		ck = aq
		dP = av
		dQ = aI
		dR = a1
		dS = k
		dT = f
		dU = h
		dV = R
		dW = V
		dX = j
		dY = l
		dZ = i
		d0 = J
		d1 = K
		d2 = W
		d3 = X
		d4 = Y
		goto f
	}
	if gn&32 == 0 {
		goto fO
	}
fP:
	mu = 0
	gp = d
	dx = base.B2i32(aq == mu)
	gq = mu
	gr = aI
	goto bO
fM:
	if aq != 0 {
		goto fQ
	}
	ms = 0
fR:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = ms
	goto fN
fQ:
	ms = aq + 1
	goto fR
fO:
	if aI != 1 {
		al = b
		ar = f
		aA = i
		goto b
	}
	vk = int32(*(*uint8)(unsafe.Add(a, uint32(e+48))))
	if vk != 1 {
		al = b
		ar = f
		aA = i
		goto b
	}
	vl = *(*int32)(unsafe.Add(a, uint32(e+32)))
	if vl != 0 {
		al = b
		ar = f
		aA = i
		goto b
	}
	goto fP
bP:
	if dx != 0 {
		dG = gp
		mT = dx
		dH = aq
		dI = gq
		gE = gr
		dJ = a1
		dK = R
		goto b2
	}
	bv = b + 384
	aJ = b + 388
	a2 = b + 380
	goto bQ
bS:
	gt = gs + 1
	dy = gt - d
	b8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if b8 != 0 {
		goto fS
	}
fT:
	vq = *(*int32)(unsafe.Add(a, uint32(bv)))
	T = gt
	b9 = b8
	ca = dy
	dz = base.B2i32(uint32(vq) <= uint32(b8))
	goto bT
fS:
	vo = *(*int32)(unsafe.Add(a, uint32(aJ)))
	my = *(*int32)(unsafe.Add(a, uint32(vo+b8<<2-4)))
	vp = base.B2i32(uint32(dy) <= uint32(my))
	if uint32(dy) <= uint32(my) {
		hP = gt
		hQ = b
		hR = d
		hS = bv
		hT = e
		hU = b8
		hV = aJ
		hW = dy
		hX = vp
		hY = k
		hZ = f
		h0 = h
		h1 = a2
		h2 = V
		h3 = j
		h4 = l
		h5 = i
		h6 = J
		h7 = K
		h8 = W
		h9 = X
		ia = Y
		goto co
	}
	goto fT
bU:
	*(*int32)(unsafe.Add(a, uint32(a2))) = b9 + 1
	mz = *(*int32)(unsafe.Add(a, uint32(aJ)))
	mA = mz + b9<<2
	*(*int32)(unsafe.Add(a, uint32(mA))) = ca
	mB = mA
	gu = mz
	goto bX
bV:
	m.StepsLeft = c - 1
	Fn9240(m, h, l, ca)
	a = m.M
	c = m.StepsLeft
	vt = m.G1
	if vt == 1 {
		n = T
		o = b
		p = d
		q = bv
		r = e
		s = b9
		t = aJ
		u = ca
		v = dz
		w = f
		x = h
		y = a2
		z = V
		A = j
		B = l
		C = i
		D = J
		E = K
		F = W
		G = X
		H = Y
		I = 13
		goto a
	}
	goto bW
bY:
	vv = *(*int32)(unsafe.Add(a, uint32(b)+176))
	dA = vv - T
	vw = base.B2i32(dA < 0)
	if dA < 0 {
		ic = T
		id = b
		ie = d
		ig = bv
		ih = e
		ii = dA
		ij = aJ
		ik = vw
		il = gu
		im = k
		in = f
		io = h
		ip = a2
		iq = V
		ir = j
		is = l
		it = i
		iu = J
		iv = K
		iw = W
		ix = X
		iy = Y
		goto cs
	}
	a3 = f + 8
	mC = 10
	dB = T
	cb = dA
fU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(cb) < 8 {
		goto fV
	}
	mD = 8
	zI = *(*int64)(unsafe.Add(a, uint32(dB)))
	n8 = zI ^ base.I64_extend_i32_u(mC)*72340172838076673
	n9 = -9187201950435737472
	if (72340172838076672-n8|n8)&n9 == n9 {
		dB = dB + mD
		cb = cb - mD
		goto fU
	}
fW:
	gv = 0
fX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	mE = gv + dB
	vx = int32(*(*uint8)(unsafe.Add(a, uint32(mE))))
	if vx == mC {
		bw = mE
		goto fY
	}
	mF = gv + 1
	if cb != mF {
		gv = mF
		goto fX
	}
fZ:
	bw = 0
fY:
	if bw != 0 {
		goto f0
	}
	vy = *(*int32)(unsafe.Add(a, uint32(b)+176))
	mG = vy
f1:
	a4 = mG - T
	dC = 0
	oa = 0
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = oa
	*(*int64)(unsafe.Add(a, uint32(a3))) = oa
	if a4 == dC {
		dE = dC
		goto d
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(T+a4-1))))
	if uint32(a4) < 3 {
		goto U
	}
	vz = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if vz != 8483 {
		goto U
	}
	gx = a4 - base.B2i32(gw == 10)
	if uint32(gx) < 4 {
		goto V
	}
	m.StepsLeft = c - 1
	mH = Fn9316(m, T, 114, gx-3)
	a = m.M
	c = m.StepsLeft
	if mH == 0 {
		goto V
	}
	gy = T + gx
	dD = mH
f2:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gz = dD + 1
	vA = int32(*(*uint16)(unsafe.Add(a, uint32(gz))))
	if vA == 25205 {
		goto f3
	}
f4:
	m.StepsLeft = c - 1
	mI = Fn9316(m, gz, 114, gy-3-gz)
	a = m.M
	c = m.StepsLeft
	if mI != 0 {
		dD = mI
		goto f2
	}
V:
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = 1
W:
	gC = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if base.B2i32(bw != 0)&base.B2i32(gC != 2) != 0 {
		mv = T
		gs = bw
		mw = gC
		mx = a4
		goto bR
	}
	dF = bw
	ce = gC
	gD = a4
	goto bZ
fV:
	if cb == 0 {
		goto fZ
	}
	goto fW
f0:
	mG = bw + 1
	goto f1
d:
	*(*uint8)(unsafe.Add(a, uint32(a3)+13)) = uint8(dE)
	goto W
U:
	mP = 10
	cd = a4 - base.B2i32(gw == mP)
	if gw != mP {
		gB = cd
		goto X
	}
	if cd == 0 {
		gB = cd
		goto X
	}
	vD = int32(*(*uint8)(unsafe.Add(a, uint32(T+cd-1))))
	gB = cd - base.B2i32(vD == 13)
X:
	if gB != 7 {
		dE = dC
		goto d
	}
	vE = *(*int32)(unsafe.Add(a, uint32(T)))
	if vE != 1313169247 {
		dE = dC
		goto d
	}
	vF = *(*int32)(unsafe.Add(a, uint32(T+3)))
	dE = base.B2i32(vF == 1600078926)
	goto d
f5:
	mJ = 2
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = mJ
	gA = dD + 4
	mK = gy - gA
	if uint32(mK) < uint32(mJ) {
		goto s
	}
	mL = mK - 1
	m.StepsLeft = c - 1
	mM = Fn9316(m, gA, 32, mL)
	a = m.M
	c = m.StepsLeft
	if mM == 0 {
		goto s
	}
	mN = mM
f6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cc = mN + 1
	vC = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if vC != 45 {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cc
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = gy - cc
s:
	goto W
f3:
	vB = int32(*(*uint16)(unsafe.Add(a, uint32(dD+2))))
	if vB == 31074 {
		goto f5
	}
	goto f4
f7:
	m.StepsLeft = c - 1
	mO = Fn9316(m, cc, 32, gA+mL-cc)
	a = m.M
	c = m.StepsLeft
	if mO != 0 {
		mN = mO
		goto f6
	}
	goto s
b0:
	mQ = base.B2i32(ce == 2)
	if ce == 2 {
		cg = T
		a5 = b
		iA = d
		nq = mQ
		iB = e
		bC = dF
		nr = aJ
		iC = ce
		iD = gD
		iE = k
		iF = f
		iG = h
		iH = a2
		iI = V
		iJ = j
		iK = l
		iL = i
		ch = J
		ci = K
		iM = W
		iN = X
		iO = Y
		goto cw
	}
	mR = mQ
	mS = dF
	goto b1
b3:
	cf = mT
	goto b4
b5:
	mU = 0
	m.StepsLeft = c - 1
	Fn9221(m, h, cf, mU, mU, 263)
	a = m.M
	c = m.StepsLeft
	vJ = m.G1
	if vJ == 1 {
		n = dG
		o = b
		p = d
		q = cf
		r = e
		s = dH
		t = dI
		u = gE
		v = dJ
		w = f
		x = h
		y = dK
		z = V
		A = j
		B = l
		C = i
		D = J
		E = K
		F = W
		G = X
		H = Y
		I = 14
		goto a
	}
	goto b6
b7:
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	vL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	nx = dG
	iP = b
	ny = d
	nz = cf
	nA = e
	nB = dH
	nC = dI
	d5 = vL
	nD = dJ
	nE = k
	iQ = f
	nF = h
	nG = dK
	nH = V
	nI = j
	nJ = l
	iR = i
	nK = J
	nL = K
	nM = W
	nN = X
	nO = Y
	goto cA
b9:
	mV = 0
	vN = m.G1
	if vN == 2 {
		goto f8
	}
	mW = mV
f9:
	vU = m.G1
	if vU == 2 {
		goto ga
	}
	mX = mV
gb:
	v1 = m.G1
	if v1 == 0 {
		goto gc
	}
	gW = mW
gd:
	v3 = m.G1
	mY = 0
	if base.B2i32(v3 == mY)|base.B2i32(mX == mY) != 0 {
		goto ge
	}
gf:
	v6 = m.G1
	if v6 == 0 {
		goto gg
	}
gh:
	wh = m.G1
	if wh == 1 {
		n = gF
		o = b
		p = d
		q = gG
		r = e
		s = gH
		t = gI
		u = gJ
		v = gK
		w = f
		x = gL
		y = gM
		z = gN
		A = gO
		B = gP
		C = gQ
		D = gR
		E = gS
		F = gT
		G = gU
		H = gV
		I = 15
		goto a
	}
	goto ca
f8:
	vO = m.G2
	vP = m.G2
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)))
	*(*int32)(unsafe.Add(a, uint32(vO))) = vQ - 4
	vR = m.G2
	vS = *(*int32)(unsafe.Add(a, uint32(vR)))
	vT = *(*int32)(unsafe.Add(a, uint32(vS)))
	mW = vT
	goto f9
gi:
	v7 = m.G2
	v8 = *(*int32)(unsafe.Add(a, uint32(v7)))
	*(*int32)(unsafe.Add(a, uint32(v8))) = 0
	v9 = m.G2
	wa = m.G2
	wb = *(*int32)(unsafe.Add(a, uint32(wa)))
	mZ = 4
	*(*int32)(unsafe.Add(a, uint32(v9))) = wb + mZ
	wc = m.G2
	wd = *(*int32)(unsafe.Add(a, uint32(wc)))
	*(*int32)(unsafe.Add(a, uint32(wd))) = gW
	we = m.G2
	wf = m.G2
	wg = *(*int32)(unsafe.Add(a, uint32(wf)))
	*(*int32)(unsafe.Add(a, uint32(we))) = wg + mZ
	goto gh
ga:
	vV = m.G2
	vW = m.G2
	vX = *(*int32)(unsafe.Add(a, uint32(vW)))
	*(*int32)(unsafe.Add(a, uint32(vV))) = vX - 4
	vY = m.G2
	vZ = *(*int32)(unsafe.Add(a, uint32(vY)))
	v0 = *(*int32)(unsafe.Add(a, uint32(vZ)))
	mX = v0
	goto gb
gc:
	v2 = m.G0
	bx = v2 - 16
	m.G0 = bx
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = 22940
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = 16794212
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = 16908559
	*(*int32)(unsafe.Add(a, uint32(bx))) = 16971370
	gW = bx
	goto gd
ge:
	m.StepsLeft = c - 1
	v4 = Fn9803(m, 18692832, 17010756, gW)
	a = m.M
	c = m.StepsLeft
	v5 = m.G1
	if v5 == 1 {
		goto gi
	}
	goto gf
gg:
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	m0 = 0
	wk = m.G1
	if wk == 2 {
		goto gj
	}
	m1 = m0
gk:
	wr = m.G1
	if wr == 2 {
		goto gl
	}
	m2 = m0
gm:
	wy = m.G1
	if wy == 0 {
		goto gn
	}
	he = m1
gp:
	wA = m.G1
	m3 = 0
	if base.B2i32(wA == m3)|base.B2i32(m2 == m3) != 0 {
		goto gq
	}
gr:
	wD = m.G1
	if wD == 0 {
		goto gs
	}
gt:
	wO = m.G1
	if wO == 1 {
		n = gX
		o = b
		p = d
		q = gY
		r = e
		s = gZ
		t = g0
		u = g1
		v = g2
		w = f
		x = g3
		y = g4
		z = g5
		A = g6
		B = g7
		C = g8
		D = g9
		E = ha
		F = hb
		G = hc
		H = hd
		I = 16
		goto a
	}
	goto ce
gj:
	wl = m.G2
	wm = m.G2
	wn = *(*int32)(unsafe.Add(a, uint32(wm)))
	*(*int32)(unsafe.Add(a, uint32(wl))) = wn - 4
	wo = m.G2
	wp = *(*int32)(unsafe.Add(a, uint32(wo)))
	wq = *(*int32)(unsafe.Add(a, uint32(wp)))
	m1 = wq
	goto gk
gu:
	wE = m.G2
	wF = *(*int32)(unsafe.Add(a, uint32(wE)))
	*(*int32)(unsafe.Add(a, uint32(wF))) = 0
	wG = m.G2
	wH = m.G2
	wI = *(*int32)(unsafe.Add(a, uint32(wH)))
	m4 = 4
	*(*int32)(unsafe.Add(a, uint32(wG))) = wI + m4
	wJ = m.G2
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	*(*int32)(unsafe.Add(a, uint32(wK))) = he
	wL = m.G2
	wM = m.G2
	wN = *(*int32)(unsafe.Add(a, uint32(wM)))
	*(*int32)(unsafe.Add(a, uint32(wL))) = wN + m4
	goto gt
gl:
	ws = m.G2
	wt = m.G2
	wu = *(*int32)(unsafe.Add(a, uint32(wt)))
	*(*int32)(unsafe.Add(a, uint32(ws))) = wu - 4
	wv = m.G2
	ww = *(*int32)(unsafe.Add(a, uint32(wv)))
	wx = *(*int32)(unsafe.Add(a, uint32(ww)))
	m2 = wx
	goto gm
gn:
	wz = m.G0
	by = wz - 16
	m.G0 = by
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = 22941
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = 16794212
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = 16908559
	*(*int32)(unsafe.Add(a, uint32(by))) = 16971349
	he = by
	goto gp
gq:
	m.StepsLeft = c - 1
	wB = Fn9803(m, 18692832, 17010756, he)
	a = m.M
	c = m.StepsLeft
	wC = m.G1
	if wC == 1 {
		goto gu
	}
	goto gr
gs:
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	m5 = 0
	wR = m.G1
	if wR == 2 {
		goto gv
	}
	m6 = m5
gw:
	wY = m.G1
	if wY == 2 {
		goto gx
	}
	m7 = m5
gy:
	w5 = m.G1
	if w5 == 0 {
		goto gz
	}
	hw = m6
gA:
	w7 = m.G1
	m8 = 0
	if base.B2i32(w7 == m8)|base.B2i32(m7 == m8) != 0 {
		goto gB
	}
gC:
	xa = m.G1
	if xa == 0 {
		goto gD
	}
gE:
	xl = m.G1
	if xl == 1 {
		n = hf
		o = b
		p = d
		q = hg
		r = e
		s = hh
		t = hi
		u = hj
		v = hk
		w = f
		x = hl
		y = hm
		z = hn
		A = ho
		B = hp
		C = hq
		D = hr
		E = hs
		F = ht
		G = hu
		H = hv
		I = 17
		goto a
	}
	goto ci
gv:
	wS = m.G2
	wT = m.G2
	wU = *(*int32)(unsafe.Add(a, uint32(wT)))
	*(*int32)(unsafe.Add(a, uint32(wS))) = wU - 4
	wV = m.G2
	wW = *(*int32)(unsafe.Add(a, uint32(wV)))
	wX = *(*int32)(unsafe.Add(a, uint32(wW)))
	m6 = wX
	goto gw
gF:
	xb = m.G2
	xc = *(*int32)(unsafe.Add(a, uint32(xb)))
	*(*int32)(unsafe.Add(a, uint32(xc))) = 0
	xd = m.G2
	xe = m.G2
	xf = *(*int32)(unsafe.Add(a, uint32(xe)))
	na = 4
	*(*int32)(unsafe.Add(a, uint32(xd))) = xf + na
	xg = m.G2
	xh = *(*int32)(unsafe.Add(a, uint32(xg)))
	*(*int32)(unsafe.Add(a, uint32(xh))) = hw
	xi = m.G2
	xj = m.G2
	xk = *(*int32)(unsafe.Add(a, uint32(xj)))
	*(*int32)(unsafe.Add(a, uint32(xi))) = xk + na
	goto gE
gx:
	wZ = m.G2
	w0 = m.G2
	w1 = *(*int32)(unsafe.Add(a, uint32(w0)))
	*(*int32)(unsafe.Add(a, uint32(wZ))) = w1 - 4
	w2 = m.G2
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)))
	w4 = *(*int32)(unsafe.Add(a, uint32(w3)))
	m7 = w4
	goto gy
gz:
	w6 = *(*int32)(unsafe.Add(a, _consts[61]))
	hw = w6
	goto gA
gB:
	m9 = 1
	m.StepsLeft = c - 1
	w8 = Fn9808(m, 17001922, 33, m9, hw)
	a = m.M
	c = m.StepsLeft
	w9 = m.G1
	if w9 == m9 {
		goto gF
	}
	goto gC
gD:
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	nb = 0
	xo = m.G1
	if xo == 2 {
		goto gG
	}
	nc = nb
gH:
	xv = m.G1
	if xv == 2 {
		goto gI
	}
	nd = nb
gJ:
	xC = m.G1
	if xC == 0 {
		goto gK
	}
	hO = nc
gL:
	xE = m.G1
	ne = 0
	if base.B2i32(xE == ne)|base.B2i32(nd == ne) != 0 {
		goto gM
	}
gN:
	xH = m.G1
	if xH == 0 {
		goto gO
	}
gP:
	xS = m.G1
	if xS == 1 {
		n = hx
		o = b
		p = d
		q = hy
		r = e
		s = hz
		t = hA
		u = hB
		v = hC
		w = f
		x = hD
		y = hE
		z = hF
		A = hG
		B = hH
		C = hI
		D = hJ
		E = hK
		F = hL
		G = hM
		H = hN
		I = 18
		goto a
	}
	goto cm
gG:
	xp = m.G2
	xq = m.G2
	xr = *(*int32)(unsafe.Add(a, uint32(xq)))
	*(*int32)(unsafe.Add(a, uint32(xp))) = xr - 4
	xs = m.G2
	xt = *(*int32)(unsafe.Add(a, uint32(xs)))
	xu = *(*int32)(unsafe.Add(a, uint32(xt)))
	nc = xu
	goto gH
gQ:
	xI = m.G2
	xJ = *(*int32)(unsafe.Add(a, uint32(xI)))
	*(*int32)(unsafe.Add(a, uint32(xJ))) = 0
	xK = m.G2
	xL = m.G2
	xM = *(*int32)(unsafe.Add(a, uint32(xL)))
	nf = 4
	*(*int32)(unsafe.Add(a, uint32(xK))) = xM + nf
	xN = m.G2
	xO = *(*int32)(unsafe.Add(a, uint32(xN)))
	*(*int32)(unsafe.Add(a, uint32(xO))) = hO
	xP = m.G2
	xQ = m.G2
	xR = *(*int32)(unsafe.Add(a, uint32(xQ)))
	*(*int32)(unsafe.Add(a, uint32(xP))) = xR + nf
	goto gP
gI:
	xw = m.G2
	xx = m.G2
	xy = *(*int32)(unsafe.Add(a, uint32(xx)))
	*(*int32)(unsafe.Add(a, uint32(xw))) = xy - 4
	xz = m.G2
	xA = *(*int32)(unsafe.Add(a, uint32(xz)))
	xB = *(*int32)(unsafe.Add(a, uint32(xA)))
	nd = xB
	goto gJ
gK:
	xD = m.G0
	bz = xD - 16
	m.G0 = bz
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = 7609
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = 16876077
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = 16908559
	*(*int32)(unsafe.Add(a, uint32(bz))) = 16950859
	hO = bz
	goto gL
gM:
	m.StepsLeft = c - 1
	xF = Fn9803(m, 18692832, 17010756, hO)
	a = m.M
	c = m.StepsLeft
	xG = m.G1
	if xG == 1 {
		goto gQ
	}
	goto gN
gO:
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	ng = 0
	xV = m.G1
	if xV == 2 {
		goto gR
	}
	nh = ng
gS:
	x2 = m.G1
	if x2 == 2 {
		goto gT
	}
	ni = ng
gU:
	x9 = m.G1
	if x9 == 0 {
		goto gV
	}
	ib = nh
gW:
	yb = m.G1
	nj = 0
	if base.B2i32(yb == nj)|base.B2i32(ni == nj) != 0 {
		goto gX
	}
gY:
	ye = m.G1
	if ye == 0 {
		goto gZ
	}
g0:
	yp = m.G1
	if yp == 1 {
		n = hP
		o = hQ
		p = hR
		q = hS
		r = hT
		s = hU
		t = hV
		u = hW
		v = hX
		w = hZ
		x = h0
		y = h1
		z = h2
		A = h3
		B = h4
		C = h5
		D = h6
		E = h7
		F = h8
		G = h9
		H = ia
		I = 19
		goto a
	}
	goto cq
gR:
	xW = m.G2
	xX = m.G2
	xY = *(*int32)(unsafe.Add(a, uint32(xX)))
	*(*int32)(unsafe.Add(a, uint32(xW))) = xY - 4
	xZ = m.G2
	x0 = *(*int32)(unsafe.Add(a, uint32(xZ)))
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)))
	nh = x1
	goto gS
g1:
	yf = m.G2
	yg = *(*int32)(unsafe.Add(a, uint32(yf)))
	*(*int32)(unsafe.Add(a, uint32(yg))) = 0
	yh = m.G2
	yi = m.G2
	yj = *(*int32)(unsafe.Add(a, uint32(yi)))
	nk = 4
	*(*int32)(unsafe.Add(a, uint32(yh))) = yj + nk
	yk = m.G2
	yl = *(*int32)(unsafe.Add(a, uint32(yk)))
	*(*int32)(unsafe.Add(a, uint32(yl))) = ib
	ym = m.G2
	yn = m.G2
	yo = *(*int32)(unsafe.Add(a, uint32(yn)))
	*(*int32)(unsafe.Add(a, uint32(ym))) = yo + nk
	goto g0
gT:
	x3 = m.G2
	x4 = m.G2
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)))
	*(*int32)(unsafe.Add(a, uint32(x3))) = x5 - 4
	x6 = m.G2
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)))
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)))
	ni = x8
	goto gU
gV:
	ya = m.G0
	bA = ya - 16
	m.G0 = bA
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = 35
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = 16892531
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = 16858024
	*(*int32)(unsafe.Add(a, uint32(bA))) = 16912985
	ib = bA
	goto gW
gX:
	m.StepsLeft = c - 1
	yc = Fn9803(m, 18692832, 17010756, ib)
	a = m.M
	c = m.StepsLeft
	yd = m.G1
	if yd == 1 {
		goto g1
	}
	goto gY
gZ:
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	nl = 0
	ys = m.G1
	if ys == 2 {
		goto g2
	}
	nm = nl
g3:
	yz = m.G1
	if yz == 2 {
		goto g4
	}
	nn = nl
g5:
	yG = m.G1
	if yG == 0 {
		goto g6
	}
	iz = nm
g7:
	yI = m.G1
	no = 0
	if base.B2i32(yI == no)|base.B2i32(nn == no) != 0 {
		goto g8
	}
g9:
	yL = m.G1
	if yL == 0 {
		goto ha
	}
hb:
	yW = m.G1
	if yW == 1 {
		n = ic
		o = id
		p = ie
		q = ig
		r = ih
		s = ii
		t = ij
		u = ik
		v = il
		w = in
		x = io
		y = ip
		z = iq
		A = ir
		B = is
		C = it
		D = iu
		E = iv
		F = iw
		G = ix
		H = iy
		I = 20
		goto a
	}
	goto cu
g2:
	yt = m.G2
	yu = m.G2
	yv = *(*int32)(unsafe.Add(a, uint32(yu)))
	*(*int32)(unsafe.Add(a, uint32(yt))) = yv - 4
	yw = m.G2
	yx = *(*int32)(unsafe.Add(a, uint32(yw)))
	yy = *(*int32)(unsafe.Add(a, uint32(yx)))
	nm = yy
	goto g3
hc:
	yM = m.G2
	yN = *(*int32)(unsafe.Add(a, uint32(yM)))
	*(*int32)(unsafe.Add(a, uint32(yN))) = 0
	yO = m.G2
	yP = m.G2
	yQ = *(*int32)(unsafe.Add(a, uint32(yP)))
	np = 4
	*(*int32)(unsafe.Add(a, uint32(yO))) = yQ + np
	yR = m.G2
	yS = *(*int32)(unsafe.Add(a, uint32(yR)))
	*(*int32)(unsafe.Add(a, uint32(yS))) = iz
	yT = m.G2
	yU = m.G2
	yV = *(*int32)(unsafe.Add(a, uint32(yU)))
	*(*int32)(unsafe.Add(a, uint32(yT))) = yV + np
	goto hb
g4:
	yA = m.G2
	yB = m.G2
	yC = *(*int32)(unsafe.Add(a, uint32(yB)))
	*(*int32)(unsafe.Add(a, uint32(yA))) = yC - 4
	yD = m.G2
	yE = *(*int32)(unsafe.Add(a, uint32(yD)))
	yF = *(*int32)(unsafe.Add(a, uint32(yE)))
	nn = yF
	goto g5
g6:
	yH = m.G0
	bB = yH - 16
	m.G0 = bB
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = 7609
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = 16876077
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = 16908559
	*(*int32)(unsafe.Add(a, uint32(bB))) = 16950859
	iz = bB
	goto g7
g8:
	m.StepsLeft = c - 1
	yJ = Fn9803(m, 18692832, 17010756, iz)
	a = m.M
	c = m.StepsLeft
	yK = m.G1
	if yK == 1 {
		goto hc
	}
	goto g9
ha:
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	*(*int32)(unsafe.Add(a, uint32(a5)+200)) = cg
	ns = 1
	*(*int32)(unsafe.Add(a, uint32(a5)+196)) = ns
	*(*int32)(unsafe.Add(a, uint32(a5)+204)) = cg
	if bC != 0 {
		goto hd
	}
	nt = 0
he:
	*(*int32)(unsafe.Add(a, uint32(a5)+344)) = nt
	zJ = *(*int64)(unsafe.Add(a, uint32(ch)))
	*(*int64)(unsafe.Add(a, uint32(ci))) = zJ
	nu = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = nu
	ay = cg
	S = a5
	iS = iA
	nQ = nu
	U = iB
	d6 = bC
	cl = bC
	d7 = iC
	aK = iD
	d8 = iE
	N = iF
	cm = iG
	d9 = iH
	ea = iI
	eb = iJ
	ec = iK
	az = iL
	ed = ch
	ee = ci
	ef = iM
	eg = iN
	eh = iO
	goto cD
hd:
	nt = bC + ns
	goto he
cy:
	nv = cj
	nw = ck
	goto cz
cB:
	y1 = base.B2i32(d5 != 2)
	if d5 != 2 {
		al = iP
		ar = iQ
		aA = iR
		goto b
	}
	nP = y1
	goto cC
cE:
	y3 = base.B2i32(U == 0)
	if U == 0 {
		goto Y
	}
	if ay != iS {
		goto Y
	}
	y4 = int32(*(*uint8)(unsafe.Add(a, uint32(U+48))))
	if y4 != 1 {
		al = S
		ar = N
		aA = az
		goto b
	}
Y:
	ei = base.B2i32(cl == 0)
	bD = y3
	goto cF
cG:
	if ei != 0 {
		co = ay
		cp = ei
		cq = bD
		cr = d6
		goto c
	}
	y6 = base.B2i32(uint32(aK) < 3)
	if uint32(aK) < 3 {
		co = ay
		cp = y6
		cq = bD
		cr = d6
		goto c
	}
	cn = ay + aK
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(cn-2))))
	y7 = base.B2i32(nR != 13)
	if nR != 13 {
		co = ay
		cp = y7
		cq = bD
		cr = cn
		goto c
	}
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(cn-1))))
	y8 = base.B2i32(nS != 10)
	if nS != 10 {
		co = ay
		cp = y8
		cq = bD
		cr = cn
		goto c
	}
	nT = *(*int32)(unsafe.Add(a, uint32(S)+172))
	ej = ay - nT
	ek = S + 264
	iT = nT
	iU = cn
	goto cH
cI:
	m.StepsLeft = c - 1
	Fn9221(m, cm, ek, ej, aK, 326)
	a = m.M
	c = m.StepsLeft
	za = m.G1
	if za == 1 {
		n = ej
		o = S
		p = ek
		q = iT
		r = U
		s = iU
		t = cl
		u = d7
		v = aK
		w = N
		x = cm
		y = d9
		z = ea
		A = eb
		B = ec
		C = az
		D = ed
		E = ee
		F = ef
		G = eg
		H = eh
		I = 21
		goto a
	}
	goto cJ
cK:
	if U == 0 {
		al = S
		ar = N
		aA = az
		goto b
	}
	nU = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if nU == 0 {
		al = S
		ar = N
		aA = az
		goto b
	}
	nV = *(*int32)(unsafe.Add(a, uint32(U)))
	if nV == 0 {
		al = S
		ar = N
		aA = az
		goto b
	}
	zc = *(*int32)(unsafe.Add(a, uint32(U)+48))
	*(*int32)(unsafe.Add(a, uint32(N)+72)) = zc
	zK = *(*int64)(unsafe.Add(a, uint32(U)+40))
	*(*int64)(unsafe.Add(a, uint32(N)+64)) = zK
	zL = *(*int64)(unsafe.Add(a, uint32(U)+32))
	*(*int64)(unsafe.Add(a, uint32(N)+56)) = zL
	zM = *(*int64)(unsafe.Add(a, uint32(U)+24))
	*(*int64)(unsafe.Add(a, uint32(N)+48)) = zM
	zN = *(*int64)(unsafe.Add(a, uint32(U)+16))
	*(*int64)(unsafe.Add(a, uint32(N)+40)) = zN
	zO = *(*int64)(unsafe.Add(a, uint32(U)+8))
	*(*int64)(unsafe.Add(a, uint32(N)+32)) = zO
	zP = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = zP
	zd = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ze = *(*int32)(unsafe.Add(a, uint32(U+4)))
	el = nU
	em = N + 24
	en = zd
	eo = ze
	ep = nV
	goto cL
cM:
	m.StepsLeft = c - 1
	m.T0[ep].(func(*base.Module, int32, int32, int32, int32))(m, em, en, el, eo)
	a = m.M
	c = m.StepsLeft
	zg = m.G1
	if zg == 1 {
		n = el
		o = S
		p = em
		q = en
		r = eo
		s = ep
		t = cl
		u = d7
		v = aK
		w = N
		x = cm
		y = d9
		z = ea
		A = eb
		B = ec
		C = az
		D = ed
		E = ee
		F = ef
		G = eg
		H = eh
		I = 22
		goto a
	}
	goto cN
cO:
	nW = *(*int32)(unsafe.Add(a, uint32(N+48)))
	iV = N + 44
	iW = base.B2i32(nW == 0)
	iX = nW
	goto cP
cQ:
	if iW != 0 {
		goto h
	}
	nX = *(*int32)(unsafe.Add(a, uint32(iV)))
	m.StepsLeft = c - 1
	iY = Fn9235(m, nX, iX+nX)
	a = m.M
	c = m.StepsLeft
	if iY == 0 {
		goto h
	}
	zj = *(*int32)(unsafe.Add(a, uint32(S)+336))
	eq = iY
	iZ = base.B2i32(zj == iY)
	goto cR
cS:
	if iZ != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(S)+336)) = eq
	nY = *(*int32)(unsafe.Add(a, uint32(S)+340))
	if nY == 0 {
		goto g
	}
	i0 = nY
	goto cT
cU:
	m.StepsLeft = c - 1
	m.T0[i0].(func(*base.Module, int32))(m, S)
	a = m.M
	c = m.StepsLeft
	zm = m.G1
	if zm == 1 {
		n = eq
		o = S
		p = iZ
		q = en
		r = eo
		s = i0
		t = cl
		u = d7
		v = aK
		w = N
		x = cm
		y = d9
		z = ea
		A = eb
		B = ec
		C = az
		D = ed
		E = ee
		F = ef
		G = eg
		H = eh
		I = 23
		goto a
	}
	goto g
cV:
	*(*uint8)(unsafe.Add(a, uint32(S+486))) = uint8(base.B2i32(eq != 18097328))
	goto h
cW:
	zp = int32(*(*uint16)(unsafe.Add(a, uint32(N)+68)))
	*(*uint16)(unsafe.Add(a, uint32(S+476))) = uint16(zp)
	goto cX
cY:
	zr = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1 < uint32(zr) {
		goto t
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(al)+344))
	if nZ == 0 {
		goto t
	}
	i1 = 0
	n0 = *(*int32)(unsafe.Add(a, uint32(al)+176))
	zs = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+20)))
	if zs != 0 {
		goto hf
	}
	n1 = i1
hg:
	i2 = nZ + n1
	i3 = n0 - i2
	if i3 <= 0 {
		i4 = i1
		goto Z
	}
	er = i1
hh:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	zt = int32(*(*uint8)(unsafe.Add(a, uint32(er+i2))))
	zu = int32(*(*uint8)(unsafe.Add(a, uint32(zt)+uint32(_consts[62]))))
	if zu&2 == 0 {
		i4 = er
		goto Z
	}
	n2 = er + 1
	if i3 != n2 {
		er = n2
		goto hh
	}
	i4 = i3
Z:
	n3 = i4 + i2
	if n3 != n0 {
		goto hi
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(al)+344)) = 0
t:
	m.G0 = ar + 80
	goto cZ
hf:
	n1 = 3
	goto hg
hi:
	zv = int32(*(*uint8)(unsafe.Add(a, uint32(n3))))
	if zv == 35 {
		goto t
	}
	goto aa
	goto aa
}
func Fn9444(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn9365(m, H)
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
	mZ = Fn9510(m, H, ch, 0)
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
	Fn9365(m, H)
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
	Fn9365(m, ap)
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
	Fn9221(m, fz, fy, fw, 0, fs)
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
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 18105512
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
	oc = Fn9176(m, dl, 48, 4)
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
	Fn9747(m, 16892972, 16908288, 10, 16794253)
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
	if it == 18097328 {
		fO = 4
		goto o
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(H+336)))
	if o0 == 18097340 {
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
	Fn9365(m, H)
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
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 18105512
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
	pD = Fn9176(m, dv, 48, 4)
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
	pU = Fn9441(m, J, dx)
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
	Fn9365(m, J)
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
	Fn9221(m, dD, dE, dG, 0, 277)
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
	qE = Fn9176(m, dM, 48, 4)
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
	jz = 18097352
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
	jB = 18097328
	goto eI
aW:
	m.StepsLeft = c - 1
	qX = Fn9489(m, J, cz, cA, bV)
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
	q6 = Fn9487(m, ah, ai, dQ)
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
	Fn9250(m, cE, cF, ai)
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
	rk = Fn9441(m, I, S)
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
	rr = Fn9487(m, I, ag, aE)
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
	Fn9250(m, T, cI, ag)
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
	Fn9221(m, d2, d3, by, cK, 277)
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
	rH = Fn9490(m, I, b3, j9, b4, j9)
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
	Fn9365(m, I)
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
	Fn9221(m, ea, eb, ed, 0, 277)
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
	rU = Fn9490(m, I, cL, cM, eg, R)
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
	Fn9365(m, d)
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
	sB = Fn9176(m, ek, 48, 4)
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
	Fn9250(m, W, Z, em)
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
	tm = Fn9176(m, ep, 48, 4)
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
	Fn9250(m, W, er, aJ)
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
	Fn9365(m, d)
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
	Fn9365(m, d)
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
	Fn9221(m, es, et, ev, 0, 276)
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
	tU = Fn9490(m, d, c1, c2, ex, Q)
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
	Fn9747(m, 16892972, 16908288, 10, 16794253)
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
	Fn9221(m, c9, da, db, c8, 276)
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
	Fn9365(m, d)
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
	Fn9221(m, eM, eN, eO, 0, 276)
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
	if lF == 18097328 {
		eP = 4
		goto y
	}
	uM = *(*int32)(unsafe.Add(a, uint32(d+336)))
	if uM == 18097340 {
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
	vj = Fn9176(m, eZ, 48, 4)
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
	vO = *(*int32)(unsafe.Add(a, _consts[61]))
	hG = vO
	goto f9
ga:
	md = 1
	m.StepsLeft = c - 1
	vQ = Fn9808(m, 17001922, 33, md, hG)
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
