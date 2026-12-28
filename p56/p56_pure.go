package p56

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p46"
	"math"
	"unsafe"
)

func Fn532(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, lv, lw, lx, ly, lz, k, lA, lB, lC, lD, lE, lF, lG, lH, lI int32
	var lJ, lK, d, l, j, e6, ct, cu, e7, z, A, cv, B, lL, lM, lN int32
	var lO, lP, lQ, lR, C, lS, e8, e9, cw, D, lT, fa, lU, lV, cx, lW int32
	var cy, lX, cz, fb, cA, cB, lY, lZ, l3, fc, bl, ad, bm, t, l4, fd int32
	var l5, fe, ff, fg, bn, cC, l6, fh, l7, l8, x, bo, l9, fi, bp, G int32
	var ma, fj, mb, fk, fl, fm, bq, cD, mc, md, me, H, br, mf, mg, bs int32
	var mh, mi, fn, bt, mj, fo, mk, bu, u, cE, v, cF, ml, mm, mn, cG int32
	var mo, fp, mp, ae, bv, I, mq, cH, af, ag, ah, mr, ms, mt, mu, mv int32
	var mw, n, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, mH, cI, fq, cJ int32
	var fr, cK, bw, cL, cM, cN, J, cO, mI, mJ, mK, mL, mM, mN, mO, cP int32
	var mP, cQ, cR, bx, cS, K, cT, cU, cV, fs, by, cW, bz, ft, ai, aj int32
	var cX, mQ, fu, fv, bA, c, ak, mR, fw, mS, mT, i, mU, fx, h, cY int32
	var fy, L, al, fz, am, an, cZ, c0, fA, fB, fC, c1, N, ao, ap, c2 int32
	var c3, c4, fD, fE, fF, g, e, c5, fG, fH, fI, bB, fJ, fK, fL, fM int32
	var bC, fN, bD, fO, bE, fP, fQ, fR, fS, aq, ar, c6, c7, fT, fU, fV int32
	var fW, as, at, c8, c9, da, fX, fY, db, dc, fZ, f0, f1, bF, f2, f3 int32
	var f4, f5, bG, f6, bH, f7, bI, f8, f9, ga, gb, au, av, dd, de, gc int32
	var gd, ge, gf, aw, ax, df, dg, dh, gg, gh, gi, di, dj, gj, gk, gl int32
	var bJ, gm, gn, gp, gq, bK, gr, bL, gs, bM, gt, gu, gv, dk, gw, gx int32
	var gy, gz, E, ay, az, aA, w, dl, dm, bN, gA, dn, do, gB, gC, aB int32
	var aC, dp, dq, gD, gE, gF, gG, aD, aE, dr, ds, dt, gH, gI, du, gJ int32
	var gK, gL, bO, gM, gN, gO, gP, bP, gQ, bQ, gR, bR, gS, gT, gU, aF int32
	var gV, dv, gW, gX, gY, gZ, g0, aG, aH, dw, dx, g1, g2, g3, dy, aI int32
	var aJ, dz, dA, g4, g5, g6, dB, g7, g8, aK, aL, dC, dD, g9, ha, hb int32
	var dE, dF, aM, dG, aN, aO, hc, hd, he, hf, hg, hh, aP, aQ, dH, dI int32
	var hi, hj, hk, hl, aR, aS, dJ, dK, dL, hm, hn, dM, ho, hp, hq, bS int32
	var hr, hs, ht, hu, bT, hv, bU, hw, bV, hx, hy, hz, aT, hA, bW, hB int32
	var hC, hD, hE, hF, hG, aU, aV, dN, dO, hH, hI, hJ, dP, aW, aX, dQ int32
	var dR, hK, hL, hM, dS, hN, hO, aY, aZ, dT, dU, hP, hQ, hR, dV, dW int32
	var a0, dX, a1, a2, hS, hT, hU, hV, hW, hX, a3, a4, dY, dZ, hY, hZ int32
	var h0, h1, a5, a6, d0, d1, d2, h2, h3, d3, h4, h5, h6, bX, h7, h8 int32
	var h9, ia, bY, ib, bZ, ic, b0, id, ie, ig, a7, ih, b1, ii, ij, ik int32
	var il, im, in, a8, a9, d4, d5, io, ip, iq, d6, ba, bb, d7, d8, ir int32
	var is, it, d9, iu, iv, bc, bd, ea, eb, iw, ix, iy, ec, ed, be, ee int32
	var bf, bg, iz, iA, iB, iC, iD, O, ef, eg, eh, iE, iF, iG, iH, mV int32
	var iI, iJ, mW, iK, mX, b2, iL, iM, iN, iO, ei, iP, mY, mZ, ej, m0 int32
	var iQ, m1, m2, P, Q, m3, ek, b3, bh, iR, iS, iT, iU, m4, iV, b4 int32
	var iW, m5, iX, el, iY, iZ, i0, i1, i2, i3, m6, m7, m8, em, m9, i4 int32
	var en, eo, i5, na, bi, nb, nc, b5, nd, i6, i7, i8, i9, ja, jb, ne int32
	var nf, ng, nh, ni, nj, o, nk, nl, nm, nn, no, jc, jd, je, jf, jg int32
	var np, ep, jh, ji, nq, b6, jj, jk, b7, nr, jl, eq, jm, er, jn, jo int32
	var F, es, b8, R, et, eu, S, jp, jq, jr, js, ev, b9, jt, ca, bj int32
	var ju, jv, jw, jx, ew, ex, jy, jz, jA, jB, jC, ey, cb, jD, ez, jE int32
	var ns, jF, jG, jH, nt, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS int32
	var jT, jU, jV, jW, eA, jX, jY, nu, jZ, eB, bk, nv, eC, cc, nw, cd int32
	var ce, nx, j0, j1, cf, eD, ny, cg, ch, j2, nz, nA, nB, j3, nC, nD int32
	var j4, j5, nE, j6, j7, nF, nG, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, nH, nI, nJ, nK, nL, nM, p, nN, nO, nP int32
	var j8, nQ, eE, nR, j9, nS, eF, nT, ka, nU, kb, ci, kc, kd, ke, kf int64
	var kg, nV, nW, nX, nY, kh, nZ, eG, n0, ki, n1, eH, n2, kj, n3, kk int64
	var cj, kl, km, kn, ko, kp, n4, n5, n6, n7, kq, n8, eI, n9, kr, oa int64
	var eJ, ob, ks, oc, kt, ck, ku, kv, kw, kx, ky, od, oe, of, og, kz int64
	var oh, eK, oi, kA, oj, eL, ok, kB, ol, kC, cl, kD, kE, kF, kG, kH int64
	var om, on, oo, op, oq, or, kI, os, ot, ou, ov, q, kJ, ow, eM, ox int64
	var kK, oy, eN, oz, kL, oA, eO, oB, kM, cm, oC, oD, oE, oF, oG, oH int64
	var eP, oI, kN, oJ, eQ, oK, kO, oL, eR, oM, kP, oN, kQ, cn, kR, kS int64
	var kT, kU, kV, oO, oP, oQ, oR, oS, oT, kW, oU, oV, oW, oX, r, kX int64
	var oY, eS, oZ, kY, o0, eT, o1, kZ, o2, eU, o3, k0, co, o4, o5, o6 int64
	var o7, o8, o9, eV, pa, k1, pb, eW, pc, k2, pd, eX, pe, k3, pf, k4 int64
	var cp, k5, k6, k7, k8, k9, pg, ph, pi, pj, pk, pl, la, pm, pn, po int64
	var pp, s, lb, pq, eY, pr, lc, ps, eZ, pt, ld, pu, e0, pv, le, cq int64
	var pw, px, py, pz, pA, pB, e1, pC, lf, cr, pD, e2, pE, pF, pG, lg int64
	var cs, lh, pH, li, y, lj, e3, lk, ll, lm, ln, lo, lp, lq, lr, e4 int64
	var pI, pJ, pK, pL, pM, pN, ls, pO, pP, lt, lu, e5, pQ int64
	f = 0
	lv = m.G1
	if lv == 2 {
		goto p
	}
	d = l0
	l = l1
	j = l2
	e6 = f
	ct = f
	cu = f
	e7 = f
	z = f
	A = f
	cv = f
	B = f
q:
	lL = m.G1
	if lL == 2 {
		goto r
	}
	C = f
s:
	lS = m.G1
	if lS == 0 {
		goto t
	}
	cw = e6
	D = e7
u:
	lT = m.G1
	fa = 0
	if base.B2i32(lT == fa)|base.B2i32(C == fa) != 0 {
		goto v
	}
	cx = cw
w:
	lW = m.G1
	if lW != 0 {
		goto x
	}
	cy = base.B2i32(cx == 0)
y:
	lX = m.G1
	if lX == 0 {
		goto z
	}
	bl = cy
	ad = ct
	bm = cu
	t = cv
A:
	l4 = m.G1
	if l4 == 0 {
		goto B
	}
	bn = l
	cC = bl
C:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(C == 1) != 0 {
		goto D
	}
E:
	l8 = m.G1
	if l8 == 0 {
		goto a
	}
	x = bn
	bo = cC
d:
	l9 = m.G1
	if l9 == 0 {
		goto F
	}
	bp = bo
	G = bm
G:
	ma = m.G1
	if ma == 0 {
		goto H
	}
	bq = j
	cD = bp
I:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(C == 2) != 0 {
		goto J
	}
K:
	me = m.G1
	if me == 0 {
		goto a
	}
	H = bq
	br = cD
e:
	mf = m.G1
	if mf == 0 {
		goto L
	}
	bu = x
	u = H
	cE = br
	v = ad
	cF = G
M:
	ml = m.G1
	if base.B2i32(ml == 0)|base.B2i32(C == 3) != 0 {
		goto N
	}
	cG = bu
O:
	mo = m.G1
	if mo == 0 {
		goto P
	}
	ae = cG
	bv = cE
	I = cF
Q:
	mq = m.G1
	if mq == 0 {
		goto R
	}
	af = bv
	ag = z
	ah = B
S:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(C == 4) != 0 {
		goto T
	}
U:
	no = m.G1
	if no == 0 {
		goto V
	}
	je = af
	jf = ag
	jg = ah
W:
	np = m.G1
	if np == 0 {
		goto X
	}
	jI = ae
	jJ = u
	jK = je
	jL = v
	jM = I
	jN = jf
	jO = A
	jP = t
	jQ = jg
Y:
	jR = jI
	jS = jJ
	jT = jK
	jU = jL
	jV = jM
	jW = jN
	eA = jO
	jX = jP
	jY = jQ
Z:
	nu = m.G1
	if nu == 0 {
		goto aa
	}
	eB = jR
	bk = jS
ab:
	nv = m.G1
	if nv == 0 {
		goto ac
	}
	eC = eB
	cc = jU
ad:
	nw = m.G1
	if nw == 0 {
		goto ae
	}
	cg = eC
	ch = bk
	j2 = eA
af:
	nz = m.G1
	if base.B2i32(nz == 0)|base.B2i32(C == 5) != 0 {
		goto ag
	}
	j3 = ch
ah:
	nC = m.G1
	if nC == 0 {
		goto ai
	}
	j5 = cg
aj:
	nE = m.G1
	if nE == 0 {
		goto ak
	}
h:
	nF = m.G1
	if nF == 0 {
		goto al
	}
a:
	nG = m.G1
	if nG == 0 {
		goto am
	}
an:
	m.StepsLeft = a
	return
p:
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(b, uint32(lx)))
	*(*int32)(unsafe.Add(b, uint32(lw))) = ly - 44
	lz = m.G2
	k = *(*int32)(unsafe.Add(b, uint32(lz)))
	lA = *(*int32)(unsafe.Add(b, uint32(k)))
	lB = *(*int32)(unsafe.Add(b, uint32(k)+8))
	lC = *(*int32)(unsafe.Add(b, uint32(k)+12))
	lD = *(*int32)(unsafe.Add(b, uint32(k)+16))
	lE = *(*int32)(unsafe.Add(b, uint32(k)+20))
	lF = *(*int32)(unsafe.Add(b, uint32(k)+24))
	lG = *(*int32)(unsafe.Add(b, uint32(k)+28))
	lH = *(*int32)(unsafe.Add(b, uint32(k)+32))
	lI = *(*int32)(unsafe.Add(b, uint32(k)+36))
	lJ = *(*int32)(unsafe.Add(b, uint32(k)+40))
	lK = *(*int32)(unsafe.Add(b, uint32(k)+4))
	d = lA
	l = lK
	j = lB
	e6 = lC
	ct = lD
	cu = lE
	e7 = lF
	z = lG
	A = lH
	cv = lI
	B = lJ
	goto q
b:
	nH = m.G2
	nI = *(*int32)(unsafe.Add(b, uint32(nH)))
	*(*int32)(unsafe.Add(b, uint32(nI))) = ac
	nJ = m.G2
	nK = m.G2
	nL = *(*int32)(unsafe.Add(b, uint32(nK)))
	*(*int32)(unsafe.Add(b, uint32(nJ))) = nL + 4
	nM = m.G2
	p = *(*int32)(unsafe.Add(b, uint32(nM)))
	*(*int32)(unsafe.Add(b, uint32(p))) = d
	*(*int32)(unsafe.Add(b, uint32(p)+4)) = T
	*(*int32)(unsafe.Add(b, uint32(p)+8)) = U
	*(*int32)(unsafe.Add(b, uint32(p)+12)) = V
	*(*int32)(unsafe.Add(b, uint32(p)+16)) = W
	*(*int32)(unsafe.Add(b, uint32(p)+20)) = X
	*(*int32)(unsafe.Add(b, uint32(p)+24)) = D
	*(*int32)(unsafe.Add(b, uint32(p)+28)) = Y
	*(*int32)(unsafe.Add(b, uint32(p)+32)) = Z
	*(*int32)(unsafe.Add(b, uint32(p)+36)) = aa
	*(*int32)(unsafe.Add(b, uint32(p)+40)) = ab
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(b, uint32(nO)))
	*(*int32)(unsafe.Add(b, uint32(nN))) = nP + 44
	m.StepsLeft = a
	return
r:
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(b, uint32(lN)))
	*(*int32)(unsafe.Add(b, uint32(lM))) = lO - 4
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(b, uint32(lP)))
	lR = *(*int32)(unsafe.Add(b, uint32(lQ)))
	C = lR
	goto s
t:
	e8 = m.G0
	e9 = e8 - 256
	m.G0 = e9
	cw = e8
	D = e9
	goto u
v:
	m.StepsLeft = a - 1
	lU = Fn535(m, d, l, j, 3)
	b = m.M
	a = m.StepsLeft
	lV = m.G1
	if lV == 1 {
		T = l
		U = j
		V = cw
		W = ct
		X = cu
		Y = z
		Z = A
		aa = cv
		ab = B
		ac = 0
		goto b
	}
	cx = lU
	goto w
x:
	cy = cx
	goto y
z:
	if cy != 0 {
		goto a
	}
	cz = int32(*(*uint16)(unsafe.Add(b, uint32(l)+12)))
	fb = base.I32_extend16_s(cz)
	if cz == 1 {
		goto f
	}
	if cz == 65535 {
		goto f
	}
	cA = int32(*(*uint16)(unsafe.Add(b, uint32(j)+12)))
	if cA == 65535 {
		goto f
	}
	if cA != 1 {
		goto ao
	}
f:
	cB = 0
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = cB
	*(*int64)(unsafe.Add(b, uint32(d)+4)) = 1
	lY = int32(*(*int16)(unsafe.Add(b, uint32(j)+12)))
	if base.B2i32(fb <= cB) != base.B2i32(cB < lY) {
		goto ap
	}
	l3 = 65535
	*(*uint16)(unsafe.Add(b, uint32(d)+12)) = uint16(l3)
	goto a
ao:
	fc = *(*int32)(unsafe.Add(b, uint32(l)+4))
	bl = base.B2i32(fc != 1)
	ad = cA
	bm = fb
	t = fc
	goto A
ap:
	lZ = 1
	*(*uint16)(unsafe.Add(b, uint32(d)+12)) = uint16(lZ)
	goto a
B:
	if bl != 0 {
		x = l
		bo = bl
		goto d
	}
	fd = *(*int32)(unsafe.Add(b, uint32(l)+16))
	l5 = base.B2i32(fd != 1)
	if fd != 1 {
		x = l
		bo = l5
		goto d
	}
	fe = *(*int32)(unsafe.Add(b, uint32(l)+8))
	ff = base.B2i32(fe != 1)
	if fe != 1 {
		x = l
		bo = ff
		goto d
	}
	if 0 < bm {
		goto aq
	}
	fg = -10
ar:
	bn = fg
	cC = ff
	goto C
aq:
	fg = 10
	goto ar
D:
	m.StepsLeft = a - 1
	Fn537(m, d, j, bn)
	b = m.M
	a = m.StepsLeft
	fh = 1
	l7 = m.G1
	if l7 == fh {
		T = bn
		U = j
		V = cC
		W = ad
		X = bm
		Y = z
		Z = A
		aa = t
		ab = B
		ac = fh
		goto b
	}
	goto E
F:
	fi = *(*int32)(unsafe.Add(b, uint32(j)+4))
	bp = base.B2i32(fi != 1)
	G = fi
	goto G
H:
	if bp != 0 {
		H = j
		br = bp
		goto e
	}
	fj = *(*int32)(unsafe.Add(b, uint32(j)+16))
	mb = base.B2i32(fj != 1)
	if fj != 1 {
		H = j
		br = mb
		goto e
	}
	fk = *(*int32)(unsafe.Add(b, uint32(j)+8))
	fl = base.B2i32(fk != 1)
	if fk != 1 {
		H = j
		br = fl
		goto e
	}
	if 0 < base.I32_extend16_s(ad) {
		goto as
	}
	fm = -10
at:
	bq = fm
	cD = fl
	goto I
as:
	fm = 10
	goto at
J:
	m.StepsLeft = a - 1
	Fn537(m, d, x, bq)
	b = m.M
	a = m.StepsLeft
	md = m.G1
	if md == 1 {
		T = x
		U = bq
		V = cD
		W = ad
		X = G
		Y = z
		Z = A
		aa = t
		ab = B
		ac = 2
		goto b
	}
	goto K
L:
	mg = base.B2i32(uint32(t) < uint32(G))
	if uint32(t) < uint32(G) {
		goto au
	}
	bs = x
av:
	mh = *(*int32)(unsafe.Add(b, uint32(bs)+8))
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = mh
	mi = int32(*(*int16)(unsafe.Add(b, uint32(bs)+12)))
	fn = base.B2i32(mi <= 0)
	if uint32(t) < uint32(G) {
		goto aw
	}
	bt = H
ax:
	mj = int32(*(*int16)(unsafe.Add(b, uint32(bt)+12)))
	if fn^base.B2i32(0 < mj) != 0 {
		goto ay
	}
	fo = -2
az:
	*(*uint16)(unsafe.Add(b, uint32(d)+12)) = uint16(fo)
	mk = *(*int32)(unsafe.Add(b, uint32(bt)+8))
	bu = mk
	u = bt
	cE = fn
	v = bs
	cF = mg
	goto M
au:
	bs = H
	goto av
aw:
	bt = x
	goto ax
ay:
	fo = 2
	goto az
N:
	m.StepsLeft = a - 1
	mm = Fn525(m, d, bu)
	b = m.M
	a = m.StepsLeft
	mn = m.G1
	if mn == 1 {
		T = bu
		U = u
		V = cE
		W = v
		X = cF
		Y = z
		Z = A
		aa = t
		ab = B
		ac = 3
		goto b
	}
	cG = mm
	goto O
P:
	if cG == 0 {
		goto a
	}
	fp = *(*int32)(unsafe.Add(b, uint32(u)+4))
	mp = *(*int32)(unsafe.Add(b, uint32(v)+4))
	ae = mp
	bv = base.B2i32(uint32(fp) < 450)
	I = fp
	goto Q
R:
	if bv != 0 {
		je = bv
		jf = z
		jg = B
		goto W
	}
	cH = 16
	af = d + cH
	ag = u + cH
	ah = v + cH
	goto S
T:
	ms = m.G1
	if ms == 2 {
		goto aA
	}
	cI = ah
	fq = 0
	cJ = ae
	fr = f
	cK = f
	bw = f
	cL = I
	cM = f
	cN = ag
	J = af
	cO = f
aB:
	mI = m.G1
	if mI == 2 {
		goto aC
	}
	cP = f
aD:
	mP = m.G1
	if mP == 0 {
		goto aE
	}
	by = cI
	cW = fq
	bz = cJ
	ft = f
	ai = fr
	aj = cL
	cX = cN
aF:
	mQ = m.G1
	if mQ == 0 {
		goto aG
	}
	bA = by
	c = cK
	ak = cM
aH:
	mR = m.G1
	fw = 0
	if base.B2i32(mR == fw)|base.B2i32(cP == fw) != 0 {
		goto aI
	}
	i = bw
aJ:
	mU = m.G1
	if mU == 0 {
		goto aK
	}
	iN = bA
	iO = c
	ei = i
	iP = ak
aL:
	mY = m.G1
	if mY == 0 {
		goto aM
	}
	ej = bz
aN:
	m0 = m.G1
	if base.B2i32(m0 == 0)|base.B2i32(cP == 1) != 0 {
		goto aO
	}
aP:
	m2 = m.G1
	if m2 == 0 {
		goto aQ
	}
	P = ei
	Q = cO
i:
	m3 = m.G1
	if m3 == 0 {
		goto aR
	}
j:
	nn = m.G1
	if nn == 1 {
		T = ae
		U = u
		V = af
		W = v
		X = I
		Y = ag
		Z = A
		aa = t
		ab = ah
		ac = 4
		goto b
	}
	goto U
aA:
	mt = m.G2
	mu = m.G2
	mv = *(*int32)(unsafe.Add(b, uint32(mu)))
	*(*int32)(unsafe.Add(b, uint32(mt))) = mv - 44
	mw = m.G2
	n = *(*int32)(unsafe.Add(b, uint32(mw)))
	mx = *(*int32)(unsafe.Add(b, uint32(n)))
	my = *(*int32)(unsafe.Add(b, uint32(n)+8))
	mz = *(*int32)(unsafe.Add(b, uint32(n)+12))
	mA = *(*int32)(unsafe.Add(b, uint32(n)+16))
	mB = *(*int32)(unsafe.Add(b, uint32(n)+24))
	mC = *(*int32)(unsafe.Add(b, uint32(n)+28))
	mD = *(*int32)(unsafe.Add(b, uint32(n)+32))
	mE = *(*int32)(unsafe.Add(b, uint32(n)+36))
	mF = *(*int32)(unsafe.Add(b, uint32(n)+40))
	mG = *(*int32)(unsafe.Add(b, uint32(n)+4))
	mH = *(*int32)(unsafe.Add(b, uint32(n)+20))
	cI = my
	fq = mH
	cJ = mx
	fr = mC
	cK = mB
	bw = mD
	cL = mG
	cM = mE
	cN = mz
	J = mA
	cO = mF
	goto aB
k:
	ne = m.G2
	nf = *(*int32)(unsafe.Add(b, uint32(ne)))
	*(*int32)(unsafe.Add(b, uint32(nf))) = jb
	ng = m.G2
	nh = m.G2
	ni = *(*int32)(unsafe.Add(b, uint32(nh)))
	*(*int32)(unsafe.Add(b, uint32(ng))) = ni + 4
	nj = m.G2
	o = *(*int32)(unsafe.Add(b, uint32(nj)))
	*(*int32)(unsafe.Add(b, uint32(o))) = i7
	*(*int32)(unsafe.Add(b, uint32(o)+4)) = aj
	*(*int32)(unsafe.Add(b, uint32(o)+8)) = i6
	*(*int32)(unsafe.Add(b, uint32(o)+12)) = cX
	*(*int32)(unsafe.Add(b, uint32(o)+16)) = J
	*(*int32)(unsafe.Add(b, uint32(o)+20)) = cW
	*(*int32)(unsafe.Add(b, uint32(o)+24)) = i8
	*(*int32)(unsafe.Add(b, uint32(o)+28)) = ai
	*(*int32)(unsafe.Add(b, uint32(o)+32)) = i9
	*(*int32)(unsafe.Add(b, uint32(o)+36)) = ja
	*(*int32)(unsafe.Add(b, uint32(o)+40)) = cO
	nk = m.G2
	nl = m.G2
	nm = *(*int32)(unsafe.Add(b, uint32(nl)))
	*(*int32)(unsafe.Add(b, uint32(nk))) = nm + 44
	goto j
aC:
	mJ = m.G2
	mK = m.G2
	mL = *(*int32)(unsafe.Add(b, uint32(mK)))
	*(*int32)(unsafe.Add(b, uint32(mJ))) = mL - 4
	mM = m.G2
	mN = *(*int32)(unsafe.Add(b, uint32(mM)))
	mO = *(*int32)(unsafe.Add(b, uint32(mN)))
	cP = mO
	goto aD
aE:
	cR = cI
	cS = cJ
	cT = cL
	cV = cN
	cQ = cR
	bx = cS
	K = cT
	cU = cV
aS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bx) < uint32(K) {
		cR = cU
		cS = K
		cT = bx
		cV = cQ
		cQ = cR
		bx = cS
		K = cT
		cU = cV
		goto aS
	}
	fs = K - 1
	by = fs
	cW = cU
	bz = K
	ft = base.B2i32(67108864 <= uint32(fs))
	ai = K
	aj = bx
	cX = cQ
	goto aF
aG:
	if ft != 0 {
		iN = by
		iO = cK
		ei = bw
		iP = cM
		goto aL
	}
	fu = base.I32_clz(by)
	fv = 33 - fu
	bA = int32(9) << (uint(fv) % 32)
	c = fv
	ak = fu
	goto aH
aI:
	m.StepsLeft = a - 1
	mS = Fn4444(m, bA, 4)
	b = m.M
	a = m.StepsLeft
	mT = m.G1
	if mT == 1 {
		i6 = bA
		i7 = bz
		i8 = c
		i9 = bw
		ja = ak
		jb = 0
		goto k
	}
	i = mS
	goto aJ
aK:
	fx = 2
	h = i + int32(3)<<(uint(c)%32)<<(uint(fx)%32)
	cY = bz << (uint(fx) % 32)
	if cY != 0 {
		goto aT
	}
aU:
	fy = 1
	L = fy << (uint(c) % 32)
	al = L - ai
	fz = al << 2
	if fz != 0 {
		goto aV
	}
aW:
	am = 1
	an = 24
	cZ = fy
	c0 = 17
aX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if am&an == 0 {
		goto aY
	}
	j8 = base.I64_extend_i32_u(c0)
	nQ = base.I64_rem_u_s(j8*base.I64_extend_i32_u(cZ), int64(3221225473))
	fA = base.I32_wrap_i64(nQ)
	if am == an {
		goto aZ
	}
	fB = am ^ an
	fC = fA
	eE = j8
a0:
	nR = base.I64_rem_u_s(eE*eE, int64(3221225473))
	am = am << 1
	an = fB
	cZ = fC
	c0 = base.I32_wrap_i64(nR)
	goto aX
aT:
	base.MemoryCopy(m, h, cW, cY)
	goto aU
aV:
	base.MemoryFill(m, cY+h, int32(0), fz)
	goto aW
aZ:
	c1 = 1
	N = c1 << (uint(ak-6) % 32)
	ao = c1
	ap = N
	c2 = fA
	c3 = c1
a1:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ao&ap == 0 {
		goto a2
	}
	j9 = base.I64_extend_i32_u(c2)
	nS = base.I64_rem_u_s(j9*base.I64_extend_i32_u(c3), int64(3221225473))
	c4 = base.I32_wrap_i64(nS)
	if ao == ap {
		goto a3
	}
	fD = ao ^ ap
	fE = c4
	eF = j9
a4:
	nT = base.I64_rem_u_s(eF*eF, int64(3221225473))
	ao = ao << 1
	ap = fD
	c2 = base.I32_wrap_i64(nT)
	c3 = fE
	goto a1
aY:
	fB = an
	fC = cZ
	eE = base.I64_extend_i32_u(c0)
	goto a0
a3:
	fF = int32(4) << (uint(c) % 32)
	g = i + fF<<2
	e = 32 - ak
	c5 = -1073741823
	if e <= 0 {
		goto a5
	}
	ka = base.I64_extend_i32_u(c4)
	nU = base.I64_rem_u_s(ka*ka, base.I64_extend_i32_u(c5))
	m.StepsLeft = a - 1
	Fn541(m, c, h, g, i, e-1, base.I32_wrap_i64(nU), c5)
	b = m.M
	a = m.StepsLeft
	fG = g
a6:
	fH = 1
	fI = fH << (uint(c-fH) % 32)
	bB = c + (e ^ -1)
	fJ = int32(uint32(fI) >> (uint(bB) % 32))
	if fJ != 0 {
		goto a7
	}
a8:
	fS = 1
	aq = fS
	ar = 26
	c6 = fS
	c7 = 17
a9:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aq&ar == 0 {
		goto ba
	}
	kh = base.I64_extend_i32_u(c7)
	nZ = base.I64_rem_u_s(kh*base.I64_extend_i32_u(c6), int64(3489660929))
	fT = base.I32_wrap_i64(nZ)
	if aq == ar {
		goto bb
	}
	fU = aq ^ ar
	fV = fT
	eG = kh
bc:
	n0 = base.I64_rem_u_s(eG*eG, int64(3489660929))
	aq = aq << 1
	ar = fU
	c6 = fV
	c7 = base.I32_wrap_i64(n0)
	goto a9
a2:
	fD = ap
	fE = c3
	eF = base.I64_extend_i32_u(c2)
	goto a4
a5:
	fG = h
	goto a6
a7:
	fK = int32(1) << (uint(bB) % 32)
	fL = 2
	kb = base.I64_extend_i32_u(c4)
	ci = base.I64_extend_i32_u(c5)
	fM = -1073741824
	bC = 0
	kc = 1
bd:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	kd = kc & 4294967295
	fN = 2
	ke = base.I64_extend_i32_u(fM)
	bD = fG + bC<<1<<(uint(bB)%32)<<(uint(fN)%32)
	fO = fK
	bE = i + bC<<(uint(bB)%32)<<(uint(fN)%32)
be:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	kf = int64(*(*uint32)(unsafe.Add(b, uint32(bD))))
	kg = int64(*(*uint32)(unsafe.Add(b, uint32(bD+fK<<(uint(fL)%32)))))
	nV = base.I64_rem_u_s(kf+kg*ke, ci)
	*(*uint32)(unsafe.Add(b, uint32(bE+fI<<(uint(fL)%32)))) = uint32(nV)
	nW = base.I64_rem_u_s(kf+kg*kd, ci)
	*(*uint32)(unsafe.Add(b, uint32(bE))) = uint32(nW)
	fP = 4
	fQ = fO - 1
	if fQ != 0 {
		bD = bD + fP
		fO = fQ
		bE = bE + fP
		goto be
	}
	nX = base.I64_rem_u_s(kb*kd, ci)
	nY = base.I64_rem_u_s(kb*ke, ci)
	fR = bC + 1
	if fR != fJ {
		fM = base.I32_wrap_i64(nY)
		bC = fR
		kc = nX
		goto bd
	}
	goto a8
bb:
	fW = 1
	as = fW
	at = N
	c8 = fT
	c9 = fW
bf:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if as&at == 0 {
		goto bg
	}
	ki = base.I64_extend_i32_u(c8)
	n1 = base.I64_rem_u_s(ki*base.I64_extend_i32_u(c9), int64(3489660929))
	da = base.I32_wrap_i64(n1)
	if as == at {
		goto bh
	}
	fX = as ^ at
	fY = da
	eH = ki
bi:
	n2 = base.I64_rem_u_s(eH*eH, int64(3489660929))
	as = as << 1
	at = fX
	c8 = base.I32_wrap_i64(n2)
	c9 = fY
	goto bf
ba:
	fU = ar
	fV = c6
	eG = base.I64_extend_i32_u(c7)
	goto bc
bh:
	db = i + L<<2
	dc = -805306367
	if e <= 0 {
		goto bj
	}
	kj = base.I64_extend_i32_u(da)
	n3 = base.I64_rem_u_s(kj*kj, base.I64_extend_i32_u(dc))
	m.StepsLeft = a - 1
	Fn541(m, c, h, g, db, e-1, base.I32_wrap_i64(n3), dc)
	b = m.M
	a = m.StepsLeft
	fZ = g
bk:
	f0 = 1
	f1 = f0 << (uint(c-f0) % 32)
	bF = c + (e ^ -1)
	f2 = int32(uint32(f1) >> (uint(bF) % 32))
	if f2 != 0 {
		goto bl
	}
bm:
	gb = 1
	au = gb
	av = 29
	dd = gb
	de = 17
bn:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if au&av == 0 {
		goto bo
	}
	kq = base.I64_extend_i32_u(de)
	n8 = base.I64_rem_u_s(kq*base.I64_extend_i32_u(dd), int64(3892314113))
	gc = base.I32_wrap_i64(n8)
	if au == av {
		goto bp
	}
	gd = au ^ av
	ge = gc
	eI = kq
bq:
	n9 = base.I64_rem_u_s(eI*eI, int64(3892314113))
	au = au << 1
	av = gd
	dd = ge
	de = base.I32_wrap_i64(n9)
	goto bn
bg:
	fX = at
	fY = c9
	eH = base.I64_extend_i32_u(c8)
	goto bi
bj:
	fZ = h
	goto bk
bl:
	f3 = int32(1) << (uint(bF) % 32)
	f4 = 2
	kk = base.I64_extend_i32_u(da)
	cj = base.I64_extend_i32_u(dc)
	f5 = -805306368
	bG = 0
	kl = 1
br:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	km = kl & 4294967295
	f6 = 2
	kn = base.I64_extend_i32_u(f5)
	bH = fZ + bG<<1<<(uint(bF)%32)<<(uint(f6)%32)
	f7 = f3
	bI = db + bG<<(uint(bF)%32)<<(uint(f6)%32)
bs:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ko = int64(*(*uint32)(unsafe.Add(b, uint32(bH))))
	kp = int64(*(*uint32)(unsafe.Add(b, uint32(bH+f3<<(uint(f4)%32)))))
	n4 = base.I64_rem_u_s(ko+kp*kn, cj)
	*(*uint32)(unsafe.Add(b, uint32(bI+f1<<(uint(f4)%32)))) = uint32(n4)
	n5 = base.I64_rem_u_s(ko+kp*km, cj)
	*(*uint32)(unsafe.Add(b, uint32(bI))) = uint32(n5)
	f8 = 4
	f9 = f7 - 1
	if f9 != 0 {
		bH = bH + f8
		f7 = f9
		bI = bI + f8
		goto bs
	}
	n6 = base.I64_rem_u_s(kk*km, cj)
	n7 = base.I64_rem_u_s(kk*kn, cj)
	ga = bG + 1
	if ga != f2 {
		f5 = base.I32_wrap_i64(n7)
		bG = ga
		kl = n6
		goto br
	}
	goto bm
bp:
	gf = 1
	aw = gf
	ax = N
	df = gc
	dg = gf
bt:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aw&ax == 0 {
		goto bu
	}
	kr = base.I64_extend_i32_u(df)
	oa = base.I64_rem_u_s(kr*base.I64_extend_i32_u(dg), int64(3892314113))
	dh = base.I32_wrap_i64(oa)
	if aw == ax {
		goto bv
	}
	gg = aw ^ ax
	gh = dh
	eJ = kr
bw:
	ob = base.I64_rem_u_s(eJ*eJ, int64(3892314113))
	aw = aw << 1
	ax = gg
	df = base.I32_wrap_i64(ob)
	dg = gh
	goto bt
bo:
	gd = av
	ge = dd
	eI = base.I64_extend_i32_u(de)
	goto bq
bv:
	gi = 2
	di = i + gi<<(uint(c)%32)<<(uint(gi)%32)
	dj = -402653183
	if e <= 0 {
		goto bx
	}
	ks = base.I64_extend_i32_u(dh)
	oc = base.I64_rem_u_s(ks*ks, base.I64_extend_i32_u(dj))
	m.StepsLeft = a - 1
	Fn541(m, c, h, g, di, e-1, base.I32_wrap_i64(oc), dj)
	b = m.M
	a = m.StepsLeft
	gj = g
by:
	gk = 1
	gl = gk << (uint(c-gk) % 32)
	bJ = c + (e ^ -1)
	gm = int32(uint32(gl) >> (uint(bJ) % 32))
	if gm != 0 {
		goto bz
	}
bA:
	dk = ai + aj
	gw = dk << 2
	if gw != 0 {
		goto bB
	}
bC:
	gx = aj - 1
	gy = al + gx
	gz = base.I32_div_u_s(gy, al)
	if uint32(gy) < uint32(gx) {
		P = i
		Q = dk
		goto i
	}
	E = 2
	ay = i + int32(8)<<(uint(c)%32)<<(uint(E)%32)
	az = i + int32(7)<<(uint(c)%32)<<(uint(E)%32)
	aA = i + int32(6)<<(uint(c)%32)<<(uint(E)%32)
	w = i + int32(5)<<(uint(c)%32)<<(uint(E)%32)
	dl = L & 2147483646
	dm = J + 4
	bN = f
bD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gA = bN * al
	if bN == gz-1 {
		goto bE
	}
	dn = al
bF:
	do = dn << 2
	if do != 0 {
		goto bG
	}
bH:
	gB = (L - dn) << 2
	if gB != 0 {
		goto bI
	}
bJ:
	gC = 1
	aB = gC
	aC = 24
	dp = gC
	dq = 17
bK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aB&aC == 0 {
		goto bL
	}
	kz = base.I64_extend_i32_u(dq)
	oh = base.I64_rem_u_s(kz*base.I64_extend_i32_u(dp), int64(3221225473))
	gD = base.I32_wrap_i64(oh)
	if aB == aC {
		goto bM
	}
	gE = aB ^ aC
	gF = gD
	eK = kz
bN:
	oi = base.I64_rem_u_s(eK*eK, int64(3221225473))
	aB = aB << 1
	aC = gE
	dp = gF
	dq = base.I32_wrap_i64(oi)
	goto bK
bu:
	gg = ax
	gh = dg
	eJ = base.I64_extend_i32_u(df)
	goto bw
bx:
	gj = h
	goto by
bz:
	gn = int32(1) << (uint(bJ) % 32)
	gp = 2
	kt = base.I64_extend_i32_u(dh)
	ck = base.I64_extend_i32_u(dj)
	gq = -402653184
	bK = 0
	ku = 1
bO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	kv = ku & 4294967295
	gr = 2
	kw = base.I64_extend_i32_u(gq)
	bL = gj + bK<<1<<(uint(bJ)%32)<<(uint(gr)%32)
	gs = gn
	bM = di + bK<<(uint(bJ)%32)<<(uint(gr)%32)
bP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	kx = int64(*(*uint32)(unsafe.Add(b, uint32(bL))))
	ky = int64(*(*uint32)(unsafe.Add(b, uint32(bL+gn<<(uint(gp)%32)))))
	od = base.I64_rem_u_s(kx+ky*kw, ck)
	*(*uint32)(unsafe.Add(b, uint32(bM+gl<<(uint(gp)%32)))) = uint32(od)
	oe = base.I64_rem_u_s(kx+ky*kv, ck)
	*(*uint32)(unsafe.Add(b, uint32(bM))) = uint32(oe)
	gt = 4
	gu = gs - 1
	if gu != 0 {
		bL = bL + gt
		gs = gu
		bM = bM + gt
		goto bP
	}
	of = base.I64_rem_u_s(kt*kv, ck)
	og = base.I64_rem_u_s(kt*kw, ck)
	gv = bK + 1
	if gv != gm {
		gq = base.I32_wrap_i64(og)
		bK = gv
		ku = of
		goto bO
	}
	goto bA
bB:
	base.MemoryFill(m, J, int32(0), gw)
	goto bC
bQ:
	P = i
	Q = dk
	goto i
bE:
	dn = aj - gA
	goto bF
bG:
	base.MemoryCopy(m, h, gA<<2+cX, do)
	goto bH
bI:
	base.MemoryFill(m, do+h, int32(0), gB)
	goto bJ
bM:
	gG = 1
	aD = gG
	aE = N
	dr = gD
	ds = gG
bR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aD&aE == 0 {
		goto bS
	}
	kA = base.I64_extend_i32_u(dr)
	oj = base.I64_rem_u_s(kA*base.I64_extend_i32_u(ds), int64(3221225473))
	dt = base.I32_wrap_i64(oj)
	if aD == aE {
		goto bT
	}
	gH = aD ^ aE
	gI = dt
	eL = kA
bU:
	ok = base.I64_rem_u_s(eL*eL, int64(3221225473))
	aD = aD << 1
	aE = gH
	dr = base.I32_wrap_i64(ok)
	ds = gI
	goto bR
bL:
	gE = aC
	gF = dp
	eK = base.I64_extend_i32_u(dq)
	goto bN
bT:
	du = -1073741823
	if e <= 0 {
		goto bV
	}
	kB = base.I64_extend_i32_u(dt)
	ol = base.I64_rem_u_s(kB*kB, base.I64_extend_i32_u(du))
	m.StepsLeft = a - 1
	Fn541(m, c, h, w, g, e-1, base.I32_wrap_i64(ol), du)
	b = m.M
	a = m.StepsLeft
	gJ = w
bW:
	gK = 1
	gL = gK << (uint(c-gK) % 32)
	bO = c + (e ^ -1)
	gM = int32(uint32(gL) >> (uint(bO) % 32))
	if gM != 0 {
		goto bX
	}
bY:
	aF = i
	gV = dl
bZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	oq = int64(*(*uint32)(unsafe.Add(b, uint32(aF))))
	dv = aF + fF<<(uint(E)%32)
	or = int64(*(*uint32)(unsafe.Add(b, uint32(dv))))
	kI = 3221225473
	os = base.I64_rem_u_s(oq*or, kI)
	*(*uint32)(unsafe.Add(b, uint32(dv))) = uint32(os)
	gW = 4
	ot = int64(*(*uint32)(unsafe.Add(b, uint32(aF+gW))))
	gX = dv + gW
	ou = int64(*(*uint32)(unsafe.Add(b, uint32(gX))))
	ov = base.I64_rem_u_s(ot*ou, kI)
	*(*uint32)(unsafe.Add(b, uint32(gX))) = uint32(ov)
	gY = gV - 2
	if gY != 0 {
		aF = aF + 8
		gV = gY
		goto bZ
	}
	gZ = 1
	g0 = -1073741823
	q = base.I64_extend_i32_u(g0)
	aG = 24
	aH = gZ
	dw = 17
	dx = gZ
b0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aG&aH == 0 {
		goto b1
	}
	kJ = base.I64_extend_i32_u(dw)
	ow = base.I64_rem_u_s(kJ*base.I64_extend_i32_u(dx), q)
	g1 = base.I32_wrap_i64(ow)
	if aG == aH {
		goto b2
	}
	g2 = aG ^ aH
	g3 = g1
	eM = kJ
b3:
	ox = base.I64_rem_u_s(eM*eM, q)
	aG = g2
	aH = aH << 1
	dw = base.I32_wrap_i64(ox)
	dx = g3
	goto b0
bS:
	gH = aE
	gI = ds
	eL = base.I64_extend_i32_u(dr)
	goto bU
bV:
	gJ = h
	goto bW
bX:
	gN = int32(1) << (uint(bO) % 32)
	gO = 2
	kC = base.I64_extend_i32_u(dt)
	cl = base.I64_extend_i32_u(du)
	gP = -1073741824
	bP = 0
	kD = 1
b4:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	kE = kD & 4294967295
	gQ = 2
	kF = base.I64_extend_i32_u(gP)
	bQ = gJ + bP<<1<<(uint(bO)%32)<<(uint(gQ)%32)
	gR = gN
	bR = g + bP<<(uint(bO)%32)<<(uint(gQ)%32)
b5:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	kG = int64(*(*uint32)(unsafe.Add(b, uint32(bQ))))
	kH = int64(*(*uint32)(unsafe.Add(b, uint32(bQ+gN<<(uint(gO)%32)))))
	om = base.I64_rem_u_s(kG+kH*kF, cl)
	*(*uint32)(unsafe.Add(b, uint32(bR+gL<<(uint(gO)%32)))) = uint32(om)
	on = base.I64_rem_u_s(kG+kH*kE, cl)
	*(*uint32)(unsafe.Add(b, uint32(bR))) = uint32(on)
	gS = 4
	gT = gR - 1
	if gT != 0 {
		bQ = bQ + gS
		gR = gT
		bR = bR + gS
		goto b5
	}
	oo = base.I64_rem_u_s(kC*kE, cl)
	op = base.I64_rem_u_s(kC*kF, cl)
	gU = bP + 1
	if gU != gM {
		gP = base.I32_wrap_i64(op)
		bP = gU
		kD = oo
		goto b4
	}
	goto bY
b6:
	hh = 1
	aP = hh
	aQ = 26
	dH = hh
	dI = 17
b7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aP&aQ == 0 {
		goto b8
	}
	kN = base.I64_extend_i32_u(dI)
	oJ = base.I64_rem_u_s(kN*base.I64_extend_i32_u(dH), int64(3489660929))
	hi = base.I32_wrap_i64(oJ)
	if aP == aQ {
		goto b9
	}
	hj = aP ^ aQ
	hk = hi
	eQ = kN
ca:
	oK = base.I64_rem_u_s(eQ*eQ, int64(3489660929))
	aP = aP << 1
	aQ = hj
	dH = hk
	dI = base.I32_wrap_i64(oK)
	goto b7
b2:
	dy = 1
	aI = dy << (uint(27-c) % 32)
	aJ = dy
	dz = dy
	dA = g1
cb:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aI&aJ == 0 {
		goto cc
	}
	kK = base.I64_extend_i32_u(dA)
	oy = base.I64_rem_u_s(kK*base.I64_extend_i32_u(dz), q)
	g4 = base.I32_wrap_i64(oy)
	if aI == aJ {
		goto cd
	}
	g5 = aI ^ aJ
	g6 = g4
	eN = kK
ce:
	oz = base.I64_rem_u_s(eN*eN, q)
	aI = g5
	aJ = aJ << 1
	dz = g6
	dA = base.I32_wrap_i64(oz)
	goto cb
b1:
	g2 = aG
	g3 = dx
	eM = base.I64_extend_i32_u(dw)
	goto b3
cd:
	dB = 1
	g7 = dB << (uint(c) % 32)
	g8 = -1073741825
	aK = g8
	aL = dB
	dC = g4
	dD = dB
cf:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aK&aL == 0 {
		goto cg
	}
	kL = base.I64_extend_i32_u(dC)
	oA = base.I64_rem_u_s(kL*base.I64_extend_i32_u(dD), q)
	g9 = base.I32_wrap_i64(oA)
	if aK == aL {
		goto ch
	}
	ha = aK ^ aL
	hb = g9
	eO = kL
ci:
	oB = base.I64_rem_u_s(eO*eO, q)
	aK = ha
	aL = aL << 1
	dC = base.I32_wrap_i64(oB)
	dD = hb
	goto cf
cc:
	g5 = aI
	g6 = dz
	eN = base.I64_extend_i32_u(dA)
	goto ce
ch:
	dE = 1
	m.StepsLeft = a - 1
	Fn541(m, c, g, aA, w, c-dE, g9, g0)
	b = m.M
	a = m.StepsLeft
	dF = g7
	aM = dE
	dG = dE
	aN = g8
cj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aM&aN == 0 {
		goto ck
	}
	kM = base.I64_extend_i32_u(dF)
	cm = base.I64_rem_u_s(kM*base.I64_extend_i32_u(dG), q)
	if aM != aN {
		goto cl
	}
	if c != 0 {
		goto cm
	}
	oG = int64(*(*uint32)(unsafe.Add(b, uint32(aA))))
	oH = base.I64_rem_u_s(cm*oG, q)
	*(*uint32)(unsafe.Add(b, uint32(aA))) = uint32(oH)
cn:
	goto b6
cg:
	ha = aK
	hb = dD
	eO = base.I64_extend_i32_u(dC)
	goto ci
l:
	oI = base.I64_rem_u_s(eP*eP, q)
	dF = base.I32_wrap_i64(oI)
	aM = aM << 1
	dG = hf
	aN = hg
	goto cj
ck:
	hf = dG
	hg = aN
	eP = base.I64_extend_i32_u(dF)
	goto l
cl:
	hf = base.I32_wrap_i64(cm)
	hg = aM ^ aN
	eP = kM
	goto l
cm:
	aO = aA
	hc = g7 & 2147483646
co:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	oC = int64(*(*uint32)(unsafe.Add(b, uint32(aO))))
	oD = base.I64_rem_u_s(cm*oC, q)
	*(*uint32)(unsafe.Add(b, uint32(aO))) = uint32(oD)
	hd = aO + 4
	oE = int64(*(*uint32)(unsafe.Add(b, uint32(hd))))
	oF = base.I64_rem_u_s(cm*oE, q)
	*(*uint32)(unsafe.Add(b, uint32(hd))) = uint32(oF)
	he = hc - 2
	if he != 0 {
		aO = aO + 8
		hc = he
		goto co
	}
	goto cn
b9:
	hl = 1
	aR = hl
	aS = N
	dJ = hi
	dK = hl
cp:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aR&aS == 0 {
		goto cq
	}
	kO = base.I64_extend_i32_u(dJ)
	oL = base.I64_rem_u_s(kO*base.I64_extend_i32_u(dK), int64(3489660929))
	dL = base.I32_wrap_i64(oL)
	if aR == aS {
		goto cr
	}
	hm = aR ^ aS
	hn = dL
	eR = kO
cs:
	oM = base.I64_rem_u_s(eR*eR, int64(3489660929))
	aR = aR << 1
	aS = hm
	dJ = base.I32_wrap_i64(oM)
	dK = hn
	goto cp
b8:
	hj = aQ
	hk = dH
	eQ = base.I64_extend_i32_u(dI)
	goto ca
cr:
	dM = -805306367
	if e <= 0 {
		goto ct
	}
	kP = base.I64_extend_i32_u(dL)
	oN = base.I64_rem_u_s(kP*kP, base.I64_extend_i32_u(dM))
	m.StepsLeft = a - 1
	Fn541(m, c, h, w, g, e-1, base.I32_wrap_i64(oN), dM)
	b = m.M
	a = m.StepsLeft
	ho = w
cu:
	hp = 1
	hq = hp << (uint(c-hp) % 32)
	bS = c + (e ^ -1)
	hr = int32(uint32(hq) >> (uint(bS) % 32))
	if hr != 0 {
		goto cv
	}
cw:
	aT = g
	hA = dl
	bW = db
cx:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	oS = int64(*(*uint32)(unsafe.Add(b, uint32(bW))))
	oT = int64(*(*uint32)(unsafe.Add(b, uint32(aT))))
	kW = 3489660929
	oU = base.I64_rem_u_s(oS*oT, kW)
	*(*uint32)(unsafe.Add(b, uint32(aT))) = uint32(oU)
	hB = 4
	oV = int64(*(*uint32)(unsafe.Add(b, uint32(bW+hB))))
	hC = aT + hB
	oW = int64(*(*uint32)(unsafe.Add(b, uint32(hC))))
	oX = base.I64_rem_u_s(oV*oW, kW)
	*(*uint32)(unsafe.Add(b, uint32(hC))) = uint32(oX)
	hD = 8
	hE = hA - 2
	if hE != 0 {
		aT = aT + hD
		hA = hE
		bW = bW + hD
		goto cx
	}
	hF = 1
	hG = -805306367
	r = base.I64_extend_i32_u(hG)
	aU = 26
	aV = hF
	dN = 17
	dO = hF
cy:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aU&aV == 0 {
		goto cz
	}
	kX = base.I64_extend_i32_u(dN)
	oY = base.I64_rem_u_s(kX*base.I64_extend_i32_u(dO), r)
	hH = base.I32_wrap_i64(oY)
	if aU == aV {
		goto cA
	}
	hI = aU ^ aV
	hJ = hH
	eS = kX
cB:
	oZ = base.I64_rem_u_s(eS*eS, r)
	aU = hI
	aV = aV << 1
	dN = base.I32_wrap_i64(oZ)
	dO = hJ
	goto cy
cq:
	hm = aS
	hn = dK
	eR = base.I64_extend_i32_u(dJ)
	goto cs
ct:
	ho = h
	goto cu
cv:
	hs = int32(1) << (uint(bS) % 32)
	ht = 2
	kQ = base.I64_extend_i32_u(dL)
	cn = base.I64_extend_i32_u(dM)
	hu = -805306368
	bT = 0
	kR = 1
cC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	kS = kR & 4294967295
	hv = 2
	kT = base.I64_extend_i32_u(hu)
	bU = ho + bT<<1<<(uint(bS)%32)<<(uint(hv)%32)
	hw = hs
	bV = g + bT<<(uint(bS)%32)<<(uint(hv)%32)
cD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	kU = int64(*(*uint32)(unsafe.Add(b, uint32(bU))))
	kV = int64(*(*uint32)(unsafe.Add(b, uint32(bU+hs<<(uint(ht)%32)))))
	oO = base.I64_rem_u_s(kU+kV*kT, cn)
	*(*uint32)(unsafe.Add(b, uint32(bV+hq<<(uint(ht)%32)))) = uint32(oO)
	oP = base.I64_rem_u_s(kU+kV*kS, cn)
	*(*uint32)(unsafe.Add(b, uint32(bV))) = uint32(oP)
	hx = 4
	hy = hw - 1
	if hy != 0 {
		bU = bU + hx
		hw = hy
		bV = bV + hx
		goto cD
	}
	oQ = base.I64_rem_u_s(kQ*kS, cn)
	oR = base.I64_rem_u_s(kQ*kT, cn)
	hz = bT + 1
	if hz != hr {
		hu = base.I32_wrap_i64(oR)
		bT = hz
		kR = oQ
		goto cC
	}
	goto cw
cE:
	hX = 1
	a3 = hX
	a4 = 29
	dY = hX
	dZ = 17
cF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a3&a4 == 0 {
		goto cG
	}
	k1 = base.I64_extend_i32_u(dZ)
	pb = base.I64_rem_u_s(k1*base.I64_extend_i32_u(dY), int64(3892314113))
	hY = base.I32_wrap_i64(pb)
	if a3 == a4 {
		goto cH
	}
	hZ = a3 ^ a4
	h0 = hY
	eW = k1
cI:
	pc = base.I64_rem_u_s(eW*eW, int64(3892314113))
	a3 = a3 << 1
	a4 = hZ
	dY = h0
	dZ = base.I32_wrap_i64(pc)
	goto cF
cA:
	dP = 1
	aW = dP << (uint(27-c) % 32)
	aX = dP
	dQ = dP
	dR = hH
cJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aW&aX == 0 {
		goto cK
	}
	kY = base.I64_extend_i32_u(dR)
	o0 = base.I64_rem_u_s(kY*base.I64_extend_i32_u(dQ), r)
	hK = base.I32_wrap_i64(o0)
	if aW == aX {
		goto cL
	}
	hL = aW ^ aX
	hM = hK
	eT = kY
cM:
	o1 = base.I64_rem_u_s(eT*eT, r)
	aW = hL
	aX = aX << 1
	dQ = hM
	dR = base.I32_wrap_i64(o1)
	goto cJ
cz:
	hI = aU
	hJ = dO
	eS = base.I64_extend_i32_u(dN)
	goto cB
cL:
	dS = 1
	hN = dS << (uint(c) % 32)
	hO = -805306369
	aY = hO
	aZ = dS
	dT = hK
	dU = dS
cN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aY&aZ == 0 {
		goto cO
	}
	kZ = base.I64_extend_i32_u(dT)
	o2 = base.I64_rem_u_s(kZ*base.I64_extend_i32_u(dU), r)
	hP = base.I32_wrap_i64(o2)
	if aY == aZ {
		goto cP
	}
	hQ = aY ^ aZ
	hR = hP
	eU = kZ
cQ:
	o3 = base.I64_rem_u_s(eU*eU, r)
	aY = hQ
	aZ = aZ << 1
	dT = base.I32_wrap_i64(o3)
	dU = hR
	goto cN
cK:
	hL = aW
	hM = dQ
	eT = base.I64_extend_i32_u(dR)
	goto cM
cP:
	dV = 1
	m.StepsLeft = a - 1
	Fn541(m, c, g, az, w, c-dV, hP, hG)
	b = m.M
	a = m.StepsLeft
	dW = hN
	a0 = dV
	dX = dV
	a1 = hO
cR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a0&a1 == 0 {
		goto cS
	}
	k0 = base.I64_extend_i32_u(dW)
	co = base.I64_rem_u_s(k0*base.I64_extend_i32_u(dX), r)
	if a0 != a1 {
		goto cT
	}
	if c != 0 {
		goto cU
	}
	o8 = int64(*(*uint32)(unsafe.Add(b, uint32(az))))
	o9 = base.I64_rem_u_s(co*o8, r)
	*(*uint32)(unsafe.Add(b, uint32(az))) = uint32(o9)
cV:
	goto cE
cO:
	hQ = aY
	hR = dU
	eU = base.I64_extend_i32_u(dT)
	goto cQ
m:
	pa = base.I64_rem_u_s(eV*eV, r)
	dW = base.I32_wrap_i64(pa)
	a0 = a0 << 1
	dX = hV
	a1 = hW
	goto cR
cS:
	hV = dX
	hW = a1
	eV = base.I64_extend_i32_u(dW)
	goto m
cT:
	hV = base.I32_wrap_i64(co)
	hW = a0 ^ a1
	eV = k0
	goto m
cU:
	a2 = az
	hS = hN & 2147483646
cW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o4 = int64(*(*uint32)(unsafe.Add(b, uint32(a2))))
	o5 = base.I64_rem_u_s(co*o4, r)
	*(*uint32)(unsafe.Add(b, uint32(a2))) = uint32(o5)
	hT = a2 + 4
	o6 = int64(*(*uint32)(unsafe.Add(b, uint32(hT))))
	o7 = base.I64_rem_u_s(co*o6, r)
	*(*uint32)(unsafe.Add(b, uint32(hT))) = uint32(o7)
	hU = hS - 2
	if hU != 0 {
		a2 = a2 + 8
		hS = hU
		goto cW
	}
	goto cV
cH:
	h1 = 1
	a5 = h1
	a6 = N
	d0 = hY
	d1 = h1
cX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a5&a6 == 0 {
		goto cY
	}
	k2 = base.I64_extend_i32_u(d0)
	pd = base.I64_rem_u_s(k2*base.I64_extend_i32_u(d1), int64(3892314113))
	d2 = base.I32_wrap_i64(pd)
	if a5 == a6 {
		goto cZ
	}
	h2 = a5 ^ a6
	h3 = d2
	eX = k2
c0:
	pe = base.I64_rem_u_s(eX*eX, int64(3892314113))
	a5 = a5 << 1
	a6 = h2
	d0 = base.I32_wrap_i64(pe)
	d1 = h3
	goto cX
cG:
	hZ = a4
	h0 = dY
	eW = base.I64_extend_i32_u(dZ)
	goto cI
cZ:
	d3 = -402653183
	if e <= 0 {
		goto c1
	}
	k3 = base.I64_extend_i32_u(d2)
	pf = base.I64_rem_u_s(k3*k3, base.I64_extend_i32_u(d3))
	m.StepsLeft = a - 1
	Fn541(m, c, h, w, g, e-1, base.I32_wrap_i64(pf), d3)
	b = m.M
	a = m.StepsLeft
	h4 = w
c2:
	h5 = 1
	h6 = h5 << (uint(c-h5) % 32)
	bX = c + (e ^ -1)
	h7 = int32(uint32(h6) >> (uint(bX) % 32))
	if h7 != 0 {
		goto c3
	}
c4:
	a7 = g
	ih = dl
	b1 = di
c5:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	pk = int64(*(*uint32)(unsafe.Add(b, uint32(b1))))
	pl = int64(*(*uint32)(unsafe.Add(b, uint32(a7))))
	la = 3892314113
	pm = base.I64_rem_u_s(pk*pl, la)
	*(*uint32)(unsafe.Add(b, uint32(a7))) = uint32(pm)
	ii = 4
	pn = int64(*(*uint32)(unsafe.Add(b, uint32(b1+ii))))
	ij = a7 + ii
	po = int64(*(*uint32)(unsafe.Add(b, uint32(ij))))
	pp = base.I64_rem_u_s(pn*po, la)
	*(*uint32)(unsafe.Add(b, uint32(ij))) = uint32(pp)
	ik = 8
	il = ih - 2
	if il != 0 {
		a7 = a7 + ik
		ih = il
		b1 = b1 + ik
		goto c5
	}
	im = 1
	in = -402653183
	s = base.I64_extend_i32_u(in)
	a8 = 29
	a9 = im
	d4 = 17
	d5 = im
c6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a8&a9 == 0 {
		goto c7
	}
	lb = base.I64_extend_i32_u(d4)
	pq = base.I64_rem_u_s(lb*base.I64_extend_i32_u(d5), s)
	io = base.I32_wrap_i64(pq)
	if a8 == a9 {
		goto c8
	}
	ip = a8 ^ a9
	iq = io
	eY = lb
c9:
	pr = base.I64_rem_u_s(eY*eY, s)
	a8 = ip
	a9 = a9 << 1
	d4 = base.I32_wrap_i64(pr)
	d5 = iq
	goto c6
cY:
	h2 = a6
	h3 = d1
	eX = base.I64_extend_i32_u(d0)
	goto c0
c1:
	h4 = h
	goto c2
c3:
	h8 = int32(1) << (uint(bX) % 32)
	h9 = 2
	k4 = base.I64_extend_i32_u(d2)
	cp = base.I64_extend_i32_u(d3)
	ia = -402653184
	bY = 0
	k5 = 1
da:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k6 = k5 & 4294967295
	ib = 2
	k7 = base.I64_extend_i32_u(ia)
	bZ = h4 + bY<<1<<(uint(bX)%32)<<(uint(ib)%32)
	ic = h8
	b0 = g + bY<<(uint(bX)%32)<<(uint(ib)%32)
db:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k8 = int64(*(*uint32)(unsafe.Add(b, uint32(bZ))))
	k9 = int64(*(*uint32)(unsafe.Add(b, uint32(bZ+h8<<(uint(h9)%32)))))
	pg = base.I64_rem_u_s(k8+k9*k7, cp)
	*(*uint32)(unsafe.Add(b, uint32(b0+h6<<(uint(h9)%32)))) = uint32(pg)
	ph = base.I64_rem_u_s(k8+k9*k6, cp)
	*(*uint32)(unsafe.Add(b, uint32(b0))) = uint32(ph)
	id = 4
	ie = ic - 1
	if ie != 0 {
		bZ = bZ + id
		ic = ie
		b0 = b0 + id
		goto db
	}
	pi = base.I64_rem_u_s(k4*k6, cp)
	pj = base.I64_rem_u_s(k4*k7, cp)
	ig = bY + 1
	if ig != h7 {
		ia = base.I32_wrap_i64(pj)
		bY = ig
		k5 = pi
		goto da
	}
	goto c4
dc:
	O = dm
	ef = az
	eg = aA
	eh = ay
	iE = L
dd:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	lf = int64(*(*uint32)(unsafe.Add(b, uint32(ef))))
	cr = 3892314113
	pD = base.I64_rem_u_s(lf*1297437912, cr)
	e2 = int64(*(*uint32)(unsafe.Add(b, uint32(eg))))
	pE = base.I64_rem_u_s(e2*3113851359, cr)
	pF = int64(*(*uint32)(unsafe.Add(b, uint32(eh))))
	pG = base.I64_rem_u_s(pF*3373338954, cr)
	lg = lf*13 + e2*3489660916
	cs = 3489660929
	lh = base.I64_div_u_s(lg, cs)
	pH = base.I64_rem_u_s(pD+pE+pG+lh, cr)
	iF = base.I32_wrap_i64(pH)
	iG = 1000000000
	iH = base.I32_div_u_s(iF, iG)
	li = lg - lh*cs + base.I64_extend_i32_u(iF-iH*iG)*cs
	y = 1000000000
	lj = base.I64_div_u_s(li, y)
	e3 = 3221225473
	lk = (li-lj*y)*e3 + e2
	ll = base.I64_div_u_s(lk, y)
	lm = base.I64_extend_i32_u(iH)*cs + lj
	ln = base.I64_div_u_s(lm, y)
	lo = ll + (lm-ln*y)*e3
	lp = base.I64_div_u_s(lo, y)
	lq = lo - lp*y
	lr = lk - ll*y
	if lr != 0 {
		goto de
	}
df:
	iI = base.I32_wrap_i64(lp + ln*e3)
	if lq != 0 {
		goto dg
	}
dh:
	if iI != 0 {
		goto di
	}
dj:
	b2 = 4
	iL = iE - 1
	if iL != 0 {
		O = O + b2
		ef = ef + b2
		eg = eg + b2
		eh = eh + b2
		iE = iL
		goto dd
	}
	iM = bN + 1
	if uint32(iM) < uint32(gz) {
		dm = dm + (L<<(uint(E)%32) - ai<<(uint(E)%32))
		bN = iM
		goto bD
	}
	goto bQ
c8:
	d6 = 1
	ba = d6 << (uint(27-c) % 32)
	bb = d6
	d7 = d6
	d8 = io
dk:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ba&bb == 0 {
		goto dl
	}
	lc = base.I64_extend_i32_u(d8)
	ps = base.I64_rem_u_s(lc*base.I64_extend_i32_u(d7), s)
	ir = base.I32_wrap_i64(ps)
	if ba == bb {
		goto dm
	}
	is = ba ^ bb
	it = ir
	eZ = lc
dn:
	pt = base.I64_rem_u_s(eZ*eZ, s)
	ba = is
	bb = bb << 1
	d7 = it
	d8 = base.I32_wrap_i64(pt)
	goto dk
c7:
	ip = a8
	iq = d5
	eY = base.I64_extend_i32_u(d4)
	goto c9
dm:
	d9 = 1
	iu = d9 << (uint(c) % 32)
	iv = -402653185
	bc = iv
	bd = d9
	ea = ir
	eb = d9
do:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bc&bd == 0 {
		goto dp
	}
	ld = base.I64_extend_i32_u(ea)
	pu = base.I64_rem_u_s(ld*base.I64_extend_i32_u(eb), s)
	iw = base.I32_wrap_i64(pu)
	if bc == bd {
		goto dq
	}
	ix = bc ^ bd
	iy = iw
	e0 = ld
dr:
	pv = base.I64_rem_u_s(e0*e0, s)
	bc = ix
	bd = bd << 1
	ea = base.I32_wrap_i64(pv)
	eb = iy
	goto do
dl:
	is = ba
	it = d7
	eZ = base.I64_extend_i32_u(d8)
	goto dn
dq:
	ec = 1
	m.StepsLeft = a - 1
	Fn541(m, c, g, ay, w, c-ec, iw, in)
	b = m.M
	a = m.StepsLeft
	ed = iu
	be = ec
	ee = ec
	bf = iv
ds:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if be&bf == 0 {
		goto dt
	}
	le = base.I64_extend_i32_u(ed)
	cq = base.I64_rem_u_s(le*base.I64_extend_i32_u(ee), s)
	if be != bf {
		goto du
	}
	if c != 0 {
		goto dv
	}
	pA = int64(*(*uint32)(unsafe.Add(b, uint32(ay))))
	pB = base.I64_rem_u_s(cq*pA, s)
	*(*uint32)(unsafe.Add(b, uint32(ay))) = uint32(pB)
dw:
	goto dc
dp:
	ix = bc
	iy = eb
	e0 = base.I64_extend_i32_u(ea)
	goto dr
n:
	pC = base.I64_rem_u_s(e1*e1, s)
	ed = base.I32_wrap_i64(pC)
	be = be << 1
	ee = iC
	bf = iD
	goto ds
dt:
	iC = ee
	iD = bf
	e1 = base.I64_extend_i32_u(ed)
	goto n
du:
	iC = base.I32_wrap_i64(cq)
	iD = be ^ bf
	e1 = le
	goto n
dv:
	bg = ay
	iz = iu & 2147483646
dx:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	pw = int64(*(*uint32)(unsafe.Add(b, uint32(bg))))
	px = base.I64_rem_u_s(cq*pw, s)
	*(*uint32)(unsafe.Add(b, uint32(bg))) = uint32(px)
	iA = bg + 4
	py = int64(*(*uint32)(unsafe.Add(b, uint32(iA))))
	pz = base.I64_rem_u_s(cq*py, s)
	*(*uint32)(unsafe.Add(b, uint32(iA))) = uint32(pz)
	iB = iz - 2
	if iB != 0 {
		bg = bg + 8
		iz = iB
		goto dx
	}
	goto dw
de:
	mV = *(*int32)(unsafe.Add(b, uint32(O)))
	*(*int32)(unsafe.Add(b, uint32(O))) = mV + base.I32_wrap_i64(lr)
	goto df
dg:
	iJ = O - 4
	mW = *(*int32)(unsafe.Add(b, uint32(iJ)))
	*(*int32)(unsafe.Add(b, uint32(iJ))) = mW + base.I32_wrap_i64(lq)
	goto dh
di:
	iK = O - 8
	mX = *(*int32)(unsafe.Add(b, uint32(iK)))
	*(*int32)(unsafe.Add(b, uint32(iK))) = mX + iI
	goto dj
aM:
	mZ = *(*int32)(unsafe.Add(b, _consts[0]))
	ej = mZ
	goto aN
aO:
	m.StepsLeft = a - 1
	Fn3962(m, ej, 16882791, 0)
	b = m.M
	a = m.StepsLeft
	iQ = 1
	m1 = m.G1
	if m1 == iQ {
		i6 = iN
		i7 = ej
		i8 = iO
		i9 = ei
		ja = iP
		jb = iQ
		goto k
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	ek = 0
	b3 = Q - 1
	if b3 < ek {
		goto o
	}
	if b3 != 0 {
		goto dy
	}
	i1 = ek
	i2 = b3
dz:
	i3 = J + i2<<2
	m6 = *(*int32)(unsafe.Add(b, uint32(i3)))
	m7 = base.I32_rem_u_s(i1+m6, int32(1000000000))
	*(*int32)(unsafe.Add(b, uint32(i3))) = m7
o:
	m8 = m.G0
	em = m8 - 16
	m.G0 = em
	if P == 0 {
		goto g
	}
	m9 = *(*int32)(unsafe.Add(b, _consts[1]))
	if m9 != 0 {
		goto dA
	}
	m.StepsLeft = a - 1
	Fn9834(m, P)
	b = m.M
	a = m.StepsLeft
g:
	m.G0 = em + 16
	goto j
dy:
	bh = J + Q<<2 - 8
	iR = ek
	iS = b3
	iT = Q & -2
dB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	iU = bh + 4
	m4 = *(*int32)(unsafe.Add(b, uint32(iU)))
	iV = iR + m4
	b4 = 1000000000
	iW = base.I32_div_u_s(iV, b4)
	*(*int32)(unsafe.Add(b, uint32(iU))) = iV - iW*b4
	m5 = *(*int32)(unsafe.Add(b, uint32(bh)))
	iX = iW + m5
	el = base.I32_div_u_s(iX, b4)
	*(*int32)(unsafe.Add(b, uint32(bh))) = iX - el*b4
	iY = 2
	iZ = iS - iY
	i0 = iT - iY
	if i0 != 0 {
		bh = bh - 8
		iR = el
		iS = iZ
		iT = i0
		goto dB
	}
	if Q&1 == 0 {
		goto o
	}
	i1 = el
	i2 = iZ
	goto dz
dA:
	i4 = *(*int32)(unsafe.Add(b, _consts[2]))
	if i4 == 0 {
		goto dC
	}
	bi = i4
dD:
	if bi == 0 {
		b5 = bi
		goto c
	}
	nb = *(*int32)(unsafe.Add(b, _consts[3]))
	if nb != 0 {
		b5 = bi
		goto c
	}
	nc = *(*int32)(unsafe.Add(b, uint32(bi+328)))
	m.StepsLeft = a - 1
	Fn4507(m, nc, P)
	b = m.M
	a = m.StepsLeft
	goto g
c:
	m.StepsLeft = a - 1
	nd = Fn4417(m, b5)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn4507(m, nd, P)
	b = m.M
	a = m.StepsLeft
	goto g
dC:
	en = *(*int32)(unsafe.Add(b, _consts[4]))
	*(*int32)(unsafe.Add(b, uint32(em)+12)) = en
	eo = 0
	if en == eo {
		b5 = eo
		goto c
	}
	i5 = *(*int32)(unsafe.Add(b, uint32(en+28)))
	if i5 == 0 {
		b5 = eo
		goto c
	}
	na = *(*int32)(unsafe.Add(b, uint32(i5+12)))
	bi = na
	goto dD
V:
	jc = *(*int32)(unsafe.Add(b, uint32(v)+4))
	jd = *(*int32)(unsafe.Add(b, uint32(u)+4))
	jR = jc
	jS = jd
	jT = af
	jU = v
	jV = I
	jW = ag
	eA = jc + jd
	jX = t
	jY = ah
	goto Z
X:
	ep = ae + I
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = ep
	jh = d + 16
	ji = ep << 2
	if ji != 0 {
		goto dE
	}
dF:
	nq = *(*int32)(unsafe.Add(b, uint32(u)+4))
	b6 = 1
	jj = nq - b6
	jk = 4
	b7 = int32(uint32(jj) >> (uint(jk) % 32))
	nr = *(*int32)(unsafe.Add(b, uint32(v)+4))
	jl = nr - b6
	eq = int32(uint32(jl) >> (uint(jk) % 32))
	jm = 6
	er = 16
	jn = 15
	jo = u + b7<<(uint(jm)%32)
	F = eq
	es = (b7+eq)<<(uint(jm)%32) + d + 12
dG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if F != eq {
		goto dH
	}
	b8 = jl&jn + b6
dI:
	R = b7
	et = es
	eu = jo
dJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if R != b7 {
		goto dK
	}
	S = jj&jn + b6
dL:
	jp = b8 + S
	jq = jp << 3
	jr = jq - 8
	if jr != 0 {
		goto dM
	}
dN:
	js = S & 30
	ev = D
	b9 = 0
dO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e4 = int64(*(*uint32)(unsafe.Add(b, uint32(v+er+F<<6+b9<<2))))
	jt = 0
	if S != 1 {
		goto dP
	}
	ex = jt
dQ:
	jy = 3
	jz = D + b9<<(uint(jy)%32) + ex<<(uint(jy)%32)
	pM = *(*int64)(unsafe.Add(b, uint32(jz)))
	pN = int64(*(*uint32)(unsafe.Add(b, uint32(u+er+R<<6+ex<<2))))
	*(*int64)(unsafe.Add(b, uint32(jz))) = pM + e4*pN
dR:
	jA = ev + 8
	jB = b9 + 1
	if b8 != jB {
		ev = jA
		b9 = jB
		goto dO
	}
	jC = (R + F) << 6
	ey = D - er + jq
	cb = et + jp<<2
	jD = S + (b8 - 1)
	ls = 0
dS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	pO = *(*int64)(unsafe.Add(b, uint32(ey)))
	pP = int64(*(*uint32)(unsafe.Add(b, uint32(cb))))
	lt = pO + (ls + pP)
	lu = 1000000000
	e5 = base.I64_div_u_s(lt, lu)
	pQ = lt - e5*lu
	*(*uint32)(unsafe.Add(b, uint32(cb))) = uint32(pQ)
	ez = jD - 1
	if 0 < ez {
		ey = ey - 8
		cb = cb - 4
		jD = ez
		ls = e5
		goto dS
	}
	jE = jh + jC
	ns = *(*int32)(unsafe.Add(b, uint32(jE)))
	jF = ns + base.I32_wrap_i64(e5)
	*(*int32)(unsafe.Add(b, uint32(jE))) = jF
	jG = -64
	jH = eu + jG
	if 0 < R {
		R = R - 1
		et = et + jG
		eu = jH
		goto dJ
	}
	nt = base.B2i32(0 < F)
	if 0 < F {
		F = F - 1
		es = es + -64
		goto dG
	}
	jI = jF
	jJ = nt
	jK = jA
	jL = ez
	jM = jC
	jN = jH
	jO = ep
	jP = js
	jQ = jo
	goto Y
dE:
	base.MemoryFill(m, jh, int32(0), ji)
	goto dF
dH:
	b8 = 16
	goto dI
dK:
	S = 16
	goto dL
dM:
	base.MemoryFill(m, D, int32(0), jr)
	goto dN
dP:
	ca = eu
	bj = ev
	ju = jt
dT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	pI = *(*int64)(unsafe.Add(b, uint32(bj)))
	jv = 16
	pJ = int64(*(*uint32)(unsafe.Add(b, uint32(ca+jv))))
	*(*int64)(unsafe.Add(b, uint32(bj))) = pI + e4*pJ
	jw = 8
	jx = bj + jw
	pK = *(*int64)(unsafe.Add(b, uint32(jx)))
	pL = int64(*(*uint32)(unsafe.Add(b, uint32(ca+20))))
	*(*int64)(unsafe.Add(b, uint32(jx))) = pK + e4*pL
	ew = ju + 2
	if js != ew {
		ca = ca + jw
		bj = bj + jv
		ju = ew
		goto dT
	}
	if S&1 == 0 {
		goto dR
	}
	ex = ew
	goto dQ
aa:
	jZ = int32(*(*uint16)(unsafe.Add(b, uint32(d)+12)))
	eB = base.B2i32(3 < uint32(jZ))
	bk = jZ
	goto ab
ac:
	if base.B2i32(eB == 0)&base.B2i32(bk != 2) != 0 {
		goto h
	}
	switch bk - 65533 {
	case 0, 2:
		goto h
	default:
	}
	eC = base.I32_extend16_s(bk)
	cc = d + 16
	goto ad
ae:
	cd = eA
dU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cd == 0 {
		j5 = eC
		goto aj
	}
	ce = cd - 1
	nx = *(*int32)(unsafe.Add(b, uint32(cc+ce<<2)))
	if nx == 0 {
		cd = ce
		goto dU
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = cd
	j0 = d + 12
	j1 = 1
dV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cf = j1 - 1
	eD = j0 + 4
	ny = *(*int32)(unsafe.Add(b, uint32(eD)))
	if ny == 0 {
		j0 = eD
		j1 = cf
		goto dV
	}
	if cf == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = cf + ce + 1
	cg = eD
	ch = cf
	j2 = ce
	goto af
ag:
	m.StepsLeft = a - 1
	nA = Fn525(m, d, ch)
	b = m.M
	a = m.StepsLeft
	nB = m.G1
	if nB == 1 {
		T = cg
		U = ch
		V = jT
		W = cc
		X = jV
		Y = jW
		Z = j2
		aa = jX
		ab = jY
		ac = 5
		goto b
	}
	j3 = nA
	goto ah
ai:
	if j3 == 0 {
		goto a
	}
	nD = *(*int32)(unsafe.Add(b, uint32(d)+4))
	j4 = nD << 2
	if j4 == 0 {
		goto a
	}
	base.MemoryCopy(m, cc, cg, j4)
	goto a
ak:
	*(*int64)(unsafe.Add(b, uint32(d)+4)) = 1
	j6 = 0
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = j6
	if j5 <= j6 {
		goto dW
	}
	j7 = 1
dX:
	*(*uint16)(unsafe.Add(b, uint32(d)+12)) = uint16(j7)
	goto a
dW:
	j7 = -1
	goto dX
al:
	*(*int64)(unsafe.Add(b, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = 0
	goto a
am:
	m.G0 = D + 256
	goto an
}
func Fn704(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, jL, jM, jN, jO, jP, J, jQ, jR, jS, jT, jU, jV, jW, jX, jY int32
	var s, c, f8, dm, a5, dn, a6, B, f9, jZ, j0, j1, j2, j3, j4, j5 int32
	var q, j6, j7, ga, j8, bL, e, j9, gb, gc, do, dp, Z, ka, gd, bM int32
	var a7, kb, ao, kc, ge, gf, kd, ke, a8, kf, dq, gg, gh, gi, kg, bN int32
	var gj, bO, kh, bP, bQ, a9, bR, ki, kj, gk, kk, dr, kl, ds, bS, gl int32
	var bT, km, ap, gm, gn, gp, dt, bU, gq, gr, gs, gt, gu, aq, ar, ba int32
	var bb, kn, gv, gw, ko, gx, kp, gy, gz, gA, du, dv, kq, gB, dw, gC int32
	var kr, dx, ks, bV, bW, dy, d, u, kt, ku, kv, gD, gE, dz, dA, K int32
	var kw, gF, bX, bc, kx, gG, ky, gH, kz, kA, bd, kB, dB, gI, gJ, kC int32
	var dC, gK, dD, bY, bZ, be, kD, kE, kF, dE, kG, dF, b0, gL, dG, kH int32
	var as, b1, gM, gN, gO, gP, ag, at, au, C, kI, b2, b3, kJ, kK, kL int32
	var gQ, kM, kN, b4, dH, kO, gR, gS, dI, dJ, L, kP, gT, b5, bf, kQ int32
	var gU, kR, gV, kS, kT, bg, kU, dK, gW, gX, kV, dL, gY, dM, b6, b7 int32
	var bh, kW, kX, kY, dN, kZ, dO, b8, gZ, dP, k0, av, b9, g0, g1, g2 int32
	var g3, aw, ah, bi, ax, k1, g4, g5, k2, k3, ca, dQ, k4, k5, g6, g7 int32
	var g8, ay, k6, g9, ha, dR, dS, N, k7, hb, cb, bj, k8, hc, k9, hd int32
	var la, lb, bk, lc, dT, he, hf, ld, dU, hg, dV, cc, cd, bl, le, lf int32
	var lg, dW, lh, dX, ce, hh, dY, li, az, cf, hi, hj, hk, hl, aA, aB int32
	var aC, y, lj, dZ, lk, ll, hm, hn, ho, hp, hq, cg, aD, lm, ln, lo int32
	var hr, lp, lq, aE, O, lr, hs, ht, d0, d1, P, ls, hu, ch, bm, lt int32
	var hv, lu, hw, lv, lw, bn, lx, d2, hx, hy, ly, ci, hz, cj, hA, ck int32
	var cl, bo, cm, lz, lA, lB, d3, lC, d4, cn, d5, hB, d6, lD, aF, co int32
	var hC, hD, hE, hF, ai, aG, aH, aI, aJ, lE, cp, hG, hH, hI, z, F int32
	var lF, hJ, hK, aK, d7, cq, lG, hL, bp, bq, lH, hM, lI, hN, lJ, lK int32
	var aj, lL, cr, lM, aL, cs, hO, lN, ct, d8, d9, ea, lO, lP, lQ, cu int32
	var br, hP, hQ, lR, cv, hR, cw, eb, lS, lT, lU, hS, cx, ec, ed, cy int32
	var lV, Q, cz, D, cA, lW, ee, hT, bs, cB, lX, hU, lY, hV, lZ, l2 int32
	var bt, l3, ef, hW, hX, l4, hY, cC, bu, bv, l5, hZ, l6, l7, l8, h0 int32
	var eg, l9, cD, eh, h1, cE, ma, aM, cF, h2, mb, cG, ei, ej, ek, mc int32
	var md, me, aN, h3, h4, aO, h5, aP, mf, h6, h7, el, em, R, mg, h8 int32
	var cH, bw, mh, h9, mi, ia, mj, mk, bx, ml, en, ib, ic, mm, eo, id int32
	var ep, cI, cJ, by, mn, mo, mp, eq, mq, er, cK, es, ie, mr, aQ, cL int32
	var ig, ih, ii, ij, ak, aR, aS, aT, ms, cM, ik, et, eu, ev, ew, ex int32
	var ey, mt, mu, cN, mv, mw, mx, il, ez, eA, eB, eC, eD, eE, my, mz int32
	var cO, mA, mB, mC, im, eF, eG, eH, eI, eJ, eK, mD, mE, cP, mF, mG int32
	var mH, in, eL, eM, eN, eO, eP, eQ, mI, mJ, cQ, mK, mL, mM, io, eR int32
	var eS, eT, eU, eV, eW, mN, mO, cR, mP, mQ, mR, ip, eX, eY, eZ, e0 int32
	var e1, e2, e3, e4, e5, mS, mT, cS, mU, mV, mW, aa, G, al, am, ab int32
	var S, an, ac, ad, ae, mX, e6, iq, mY, mZ, cT, cU, cV, m0, e7, m1 int32
	var m2, m3, m4, m5, e8, m6, m7, m8, E, ir, is, m9, na, nb, nc, nd int32
	var ne, nf, it, ng, nh, iu, e9, aU, ni, nj, fa, nk, fb, iv, nl, nm int32
	var fc, iw, ix, nn, no, fd, iy, np, nq, iz, cW, iA, fe, nr, iB, ns int32
	var nt, ff, nu, bz, nv, iC, fg, nw, nx, ny, nz, nA, nB, nC, fh, nD int32
	var nE, nF, iD, nG, cX, nH, nI, A, r, cY, cZ, af, t, c0, v, w int32
	var x, nJ, iE, iF, fi, fj, T, nK, iG, c1, bA, nL, iH, nM, iI, nN int32
	var nO, bB, nP, fk, iJ, iK, nQ, fl, iL, fm, c2, c3, bC, nR, nS, nT int32
	var fn, nU, fo, c4, fp, iM, nV, aV, c5, iN, iO, iP, iQ, aW, aX, H int32
	var aY, nW, fq, nX, iR, nY, c6, iS, iT, nZ, n0, iU, n1, fr, c7, fs int32
	var n2, n3, n4, iV, iW, ft, fu, U, n5, iX, c8, bD, n6, iY, n7, iZ int32
	var n8, n9, bE, oa, fv, i0, i1, ob, fw, i2, fx, c9, da, bF, oc, od int32
	var oe, fy, of, fz, db, fA, i3, og, aZ, dc, i4, i5, i6, i7, a0, a1 int32
	var V, I, oh, fB, i8, fC, oi, dd, i9, oj, ok, ja, ol, fD, de, fE int32
	var fF, om, on, oo, jb, jc, W, fG, fH, op, jd, df, bG, oq, je, or int32
	var jf, os, ot, bH, ou, fI, jg, jh, ov, fJ, ji, fK, dg, dh, bI, ow int32
	var ox, oy, fL, oz, jj, fM, di, fN, oA, a2, dj, jk, jl, jm, jn, bJ int32
	var a3, a4, bK, oB, jo, oC, jp, jq, jr, js, jt, ju, jv, jw, jx, jy int32
	var fO, oD, jz, fP, fQ, fR, fS, fT, fU, fV, fW, fX, oE, oF, dk, oG int32
	var oH, oI, jA, fY, fZ, f0, f1, f2, f3, f4, f5, f6, oJ, oK, dl, oL int32
	var oM, oN, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, oO, oP, f7, oQ int32
	var oR, oS, f, g, h, i, j, k, l, n, o, p, oT, oU, oV, oW int32
	var oX, oY, X, oZ, o0, o1 int32
	var o2, o3, o4, o5, o6, o7, o8, o9, pa, pb, pc, pd, pe, pf, pg, ph int64
	var pi, pj, pk, pl, pm, pn, po int64
	Y = 0
	jL = m.G1
	if jL == 2 {
		goto u
	}
	s = l0
	c = l1
	f8 = Y
	dm = Y
	a5 = Y
	dn = Y
	a6 = Y
	B = Y
	f9 = Y
v:
	jZ = m.G1
	if jZ == 2 {
		goto w
	}
	q = Y
x:
	j6 = m.G1
	if j6 == 0 {
		goto y
	}
	bL = f8
	e = f9
z:
	j9 = m.G1
	if j9 == 0 {
		goto A
	}
	do = bL
	dp = dm
	Z = dn
B:
	ka = m.G1
	if ka == 0 {
		goto C
	}
	bM = do
	a7 = dp
D:
	kb = m.G1
	if kb == 0 {
		goto E
	}
	ao = a6
F:
	kc = m.G1
	ge = 0
	if base.B2i32(kc == ge)|base.B2i32(q == ge) != 0 {
		goto G
	}
	a8 = a7
H:
	kf = m.G1
	if kf == 0 {
		goto I
	}
	gh = a8
	gi = ao
J:
	kg = m.G1
	if kg == 0 {
		goto K
	}
	bP = bM
	bQ = gh
	a9 = a5
	bR = gi
L:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(q == 1) != 0 {
		goto M
	}
	dr = bR
N:
	kl = m.G1
	if kl == 0 {
		aq = bP
		ar = bQ
		ba = a9
		bb = dr
		goto c
	}
	ds = bP
	bS = bQ
	gl = a9
	bT = dr
O:
	km = m.G1
	if km == 0 {
		goto P
	}
	gr = ds
	gs = bS
	gt = gl
	gu = bT
Q:
	aq = gr
	ar = gs
	ba = gt
	bb = gu
c:
	kn = m.G1
	if kn == 0 {
		goto R
	}
	bV = aq
	bW = ar
	dy = ba
	d = Z
	u = bb
S:
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(q == 2) != 0 {
		goto T
	}
U:
	kv = m.G1
	if kv == 0 {
		goto V
	}
	dz = bV
	dA = bW
	K = dy
W:
	kw = m.G1
	if kw == 0 {
		goto X
	}
	bX = dz
	bc = dA
Y:
	kx = m.G1
	if bX != 0 {
		goto Z
	}
	gG = 1
aa:
	if gG != 0 {
		goto ab
	}
	gJ = bc
ac:
	kC = m.G1
	if kC == 0 {
		goto ad
	}
	bY = bX
	bZ = gJ
	be = B
ae:
	kD = m.G1
	if base.B2i32(kD == 0)|base.B2i32(q == 4) != 0 {
		goto af
	}
	dE = K
ag:
	kG = m.G1
	if kG == 0 {
		ag = bY
		at = bZ
		au = dE
		C = be
		goto d
	}
	dF = bY
	b0 = bZ
	gL = dE
	dG = be
ah:
	kH = m.G1
	if kH == 0 {
		goto ai
	}
	gN = dF
	gO = b0
	gP = gL
aj:
	ag = gN
	at = gO
	au = gP
	C = dG
d:
	kI = m.G1
	if kI == 0 {
		goto ak
	}
	b3 = at
al:
	kJ = m.G1
	if base.B2i32(kJ == 0)|base.B2i32(q == 5) != 0 {
		goto am
	}
an:
	kL = m.G1
	if kL == 0 {
		goto ao
	}
	b4 = ag
	dH = au
ap:
	kO = m.G1
	if kO == 0 {
		goto aq
	}
	dI = b4
	dJ = b3
	L = dH
ar:
	kP = m.G1
	if kP == 0 {
		goto as
	}
	b5 = dI
	bf = dJ
at:
	kQ = m.G1
	if b5 != 0 {
		goto au
	}
	gU = 1
av:
	if gU != 0 {
		goto aw
	}
	gX = bf
ax:
	kV = m.G1
	if kV == 0 {
		goto ay
	}
	b6 = b5
	b7 = gX
	bh = C
az:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(q == 7) != 0 {
		goto aA
	}
	dN = L
aB:
	kZ = m.G1
	if kZ == 0 {
		aw = b6
		ah = b7
		bi = dN
		ax = bh
		goto e
	}
	dO = b6
	b8 = b7
	gZ = dN
	dP = bh
aC:
	k0 = m.G1
	if k0 == 0 {
		goto aD
	}
	g1 = dO
	g2 = b8
	g3 = gZ
aE:
	aw = g1
	ah = g2
	bi = g3
	ax = dP
e:
	k1 = m.G1
	if k1 == 0 {
		goto aF
	}
	ca = aw
	dQ = bi
aG:
	k4 = m.G1
	if base.B2i32(k4 == 0)|base.B2i32(q == 8) != 0 {
		goto aH
	}
aI:
	g6 = ca
	g7 = ah
	g8 = dQ
	ay = ax
aJ:
	k6 = m.G1
	if k6 == 0 {
		goto aK
	}
	dR = g6
	dS = g7
	N = g8
aL:
	k7 = m.G1
	if k7 == 0 {
		goto aM
	}
	cb = dR
	bj = dS
aN:
	k8 = m.G1
	if cb != 0 {
		goto aO
	}
	hc = 1
aP:
	if hc != 0 {
		goto aQ
	}
	hf = bj
aR:
	ld = m.G1
	if ld == 0 {
		goto aS
	}
	cc = cb
	cd = hf
	bl = ay
aT:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(q == 10) != 0 {
		goto aU
	}
	dW = N
aV:
	lh = m.G1
	if lh == 0 {
		aA = cc
		aB = cd
		aC = dW
		y = bl
		goto f
	}
	dX = cc
	ce = cd
	hh = dW
	dY = bl
aW:
	li = m.G1
	if li == 0 {
		goto aX
	}
	hj = dX
	hk = ce
	hl = hh
aY:
	aA = hj
	aB = hk
	aC = hl
	y = dY
f:
	lj = m.G1
	if lj == 0 {
		goto aZ
	}
	cg = aA
	aD = aB
a0:
	lm = m.G1
	if base.B2i32(lm == 0)|base.B2i32(q == 11) != 0 {
		goto a1
	}
a2:
	lo = m.G1
	if lo == 0 {
		goto a3
	}
	aE = cg
	O = aC
a4:
	lr = m.G1
	if lr == 0 {
		goto a5
	}
	d0 = aE
	d1 = aD
	P = u
a6:
	ls = m.G1
	if ls == 0 {
		goto a7
	}
	ch = d0
	bm = d1
a8:
	lt = m.G1
	if ch != 0 {
		goto a9
	}
	hv = 1
ba:
	if hv != 0 {
		goto bb
	}
	hy = bm
bc:
	ly = m.G1
	if ly == 0 {
		goto bd
	}
	ck = ch
	cl = hy
	bo = O
	cm = y
be:
	lz = m.G1
	if base.B2i32(lz == 0)|base.B2i32(q == 13) != 0 {
		goto bf
	}
	d3 = P
bg:
	lC = m.G1
	if lC == 0 {
		ai = ck
		aG = cl
		aH = bo
		aI = d3
		aJ = cm
		goto g
	}
	d4 = ck
	cn = cl
	d5 = bo
	hB = d3
	d6 = cm
bh:
	lD = m.G1
	if lD == 0 {
		goto bi
	}
	hD = d4
	hE = cn
	hF = hB
bj:
	ai = hD
	aG = hE
	aH = d5
	aI = hF
	aJ = d6
g:
	lE = m.G1
	if lE == 0 {
		goto bk
	}
	hG = ai
	hH = aG
	hI = aH
	z = aI
	F = aJ
bl:
	lF = m.G1
	if lF == 0 {
		goto bm
	}
	aK = hG
	d7 = hH
	cq = hI
bn:
	lG = m.G1
	if lG == 0 {
		goto bo
	}
	bp = d7
	bq = cq
bp:
	lH = m.G1
	if bq != 0 {
		goto bq
	}
	hM = 1
br:
	if hM != 0 {
		goto bs
	}
	cu = s
	br = aK
	hP = bp
	hQ = bq
bt:
	lR = m.G1
	if lR == 0 {
		goto bu
	}
	cw = hP
	eb = hQ
bv:
	lS = m.G1
	if base.B2i32(lS == 0)|base.B2i32(q == 16) != 0 {
		goto bw
	}
	hS = br
bx:
	cx = cu
	ec = hS
	ed = cw
	cy = eb
n:
	lV = m.G1
	if lV == 0 {
		goto by
	}
	Q = cx
	cz = ec
	D = ed
	cA = cy
o:
	lW = m.G1
	if lW == 0 {
		goto bz
	}
	bs = cz
	cB = cA
bA:
	lX = m.G1
	if cB != 0 {
		goto bB
	}
	hU = 1
bC:
	if hU != 0 {
		goto bD
	}
	hX = bs
bE:
	l4 = m.G1
	if l4 == 0 {
		goto bF
	}
	cC = hX
	bu = cB
	bv = F
bG:
	l5 = m.G1
	if bv != 0 {
		goto bH
	}
	hZ = 1
bI:
	if hZ != 0 {
		goto bJ
	}
	eg = bu
bK:
	l9 = m.G1
	if l9 == 0 {
		goto bL
	}
	cD = cC
	eh = D
	h1 = eg
	cE = bv
bM:
	ma = m.G1
	if ma == 0 {
		goto bN
	}
	cG = Q
	ei = cD
	ej = eh
	ek = h1
bO:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(q == 19) != 0 {
		goto bP
	}
bQ:
	me = m.G1
	if me == 0 {
		goto bR
	}
	aN = cG
	h3 = ei
	h4 = ej
	aO = ek
	h5 = z
	aP = cE
bS:
	mf = m.G1
	if mf == 0 {
		goto bT
	}
	el = h3
	em = h4
	R = h5
bU:
	mg = m.G1
	if mg == 0 {
		goto bV
	}
	cH = el
	bw = em
bW:
	mh = m.G1
	if cH != 0 {
		goto bX
	}
	h9 = 1
bY:
	if h9 != 0 {
		goto bZ
	}
	ic = bw
b0:
	mm = m.G1
	if mm == 0 {
		goto b1
	}
	cI = cH
	cJ = ic
	by = aO
b2:
	mn = m.G1
	if base.B2i32(mn == 0)|base.B2i32(q == 21) != 0 {
		goto b3
	}
	eq = R
b4:
	mq = m.G1
	if mq == 0 {
		ak = cI
		aR = cJ
		aS = by
		aT = eq
		goto h
	}
	er = cI
	cK = cJ
	es = by
	ie = eq
b5:
	mr = m.G1
	if mr == 0 {
		goto b6
	}
	ih = er
	ii = cK
	ij = ie
b7:
	ak = ih
	aR = ii
	aS = es
	aT = ij
h:
	ms = m.G1
	if ms == 0 {
		goto b8
	}
	ik = aN
	et = ak
	eu = aR
	ev = aS
	ew = d
	ex = aT
	ey = aP
b9:
	mt = m.G1
	if mt == 0 {
		goto ca
	}
	cN = ik
cb:
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(q == 22) != 0 {
		goto cc
	}
cd:
	mx = m.G1
	if mx == 0 {
		goto ce
	}
	il = cN
	ez = et
	eA = eu
	eB = ev
	eC = ew
	eD = ex
	eE = ey
cf:
	my = m.G1
	if my == 0 {
		goto cg
	}
	cO = il
ch:
	mA = m.G1
	if base.B2i32(mA == 0)|base.B2i32(q == 23) != 0 {
		goto ci
	}
cj:
	mC = m.G1
	if mC == 0 {
		goto ck
	}
	im = cO
	eF = ez
	eG = eA
	eH = eB
	eI = eC
	eJ = eD
	eK = eE
cl:
	mD = m.G1
	if mD == 0 {
		goto cm
	}
	cP = im
cn:
	mF = m.G1
	if base.B2i32(mF == 0)|base.B2i32(q == 24) != 0 {
		goto co
	}
cp:
	mH = m.G1
	if mH == 0 {
		goto cq
	}
	in = cP
	eL = eF
	eM = eG
	eN = eH
	eO = eI
	eP = eJ
	eQ = eK
cr:
	mI = m.G1
	if mI == 0 {
		goto cs
	}
	cQ = in
ct:
	mK = m.G1
	if base.B2i32(mK == 0)|base.B2i32(q == 25) != 0 {
		goto cu
	}
cv:
	mM = m.G1
	if mM == 0 {
		goto cw
	}
	io = cQ
	eR = eL
	eS = eM
	eT = eN
	eU = eO
	eV = eP
	eW = eQ
cx:
	mN = m.G1
	if mN == 0 {
		goto cy
	}
	cR = io
cz:
	mP = m.G1
	if base.B2i32(mP == 0)|base.B2i32(q == 26) != 0 {
		goto cA
	}
cB:
	mR = m.G1
	if mR == 0 {
		goto cC
	}
	ip = cR
	eX = c
	eY = eR
	eZ = eS
	e0 = eT
	e1 = eU
	e2 = eV
	e3 = q
	e4 = eW
	e5 = e
cD:
	mS = m.G1
	if mS == 0 {
		goto cE
	}
	cS = ip
cF:
	mU = m.G1
	if base.B2i32(mU == 0)|base.B2i32(e3 == 27) != 0 {
		goto cG
	}
cH:
	mW = m.G1
	if mW == 0 {
		goto cI
	}
	aa = cS
	G = eX
	al = eY
	am = eZ
	ab = e0
	S = e1
	an = e2
	ac = e3
	ad = e4
	ae = e5
b:
	mX = m.G1
	if mX == 0 {
		goto cJ
	}
	cT = al
	cU = am
	cV = an
cK:
	m0 = m.G1
	if base.B2i32(m0 == 0)|base.B2i32(ac == 28) != 0 {
		goto cL
	}
	cX = cT
cM:
	nH = m.G1
	if base.B2i32(nH == 0)|base.B2i32(ac == 29) != 0 {
		goto cN
	}
cO:
	A = aa
	r = G
	cY = cX
	cZ = cU
	af = ab
	t = S
	c0 = cV
	v = ac
	w = ad
	x = ae
l:
	nJ = m.G1
	if nJ == 0 {
		goto cP
	}
	fi = cY
	fj = cZ
	T = c0
cQ:
	nK = m.G1
	if nK == 0 {
		goto cR
	}
	c1 = fi
	bA = fj
cS:
	nL = m.G1
	if c1 != 0 {
		goto cT
	}
	iH = 1
cU:
	if iH != 0 {
		goto cV
	}
	iK = bA
cW:
	nQ = m.G1
	if nQ == 0 {
		goto cX
	}
	c2 = c1
	c3 = iK
	bC = af
cY:
	nR = m.G1
	if base.B2i32(nR == 0)|base.B2i32(v == 31) != 0 {
		goto cZ
	}
	fn = T
c0:
	nU = m.G1
	if nU == 0 {
		aW = c2
		aX = c3
		H = bC
		aY = fn
		goto i
	}
	fo = c2
	c4 = c3
	fp = bC
	iM = fn
c1:
	nV = m.G1
	if nV == 0 {
		goto c2
	}
	iO = fo
	iP = c4
	iQ = iM
c3:
	aW = iO
	aX = iP
	H = fp
	aY = iQ
i:
	nW = m.G1
	if nW == 0 {
		goto c4
	}
	c7 = aW
	fs = aX
c5:
	n2 = m.G1
	if base.B2i32(n2 == 0)|base.B2i32(v == 32) != 0 {
		goto c6
	}
c7:
	n4 = m.G1
	if n4 == 0 {
		goto c8
	}
	ft = c7
	fu = fs
	U = aY
c9:
	n5 = m.G1
	if n5 == 0 {
		goto da
	}
	c8 = ft
	bD = fu
db:
	n6 = m.G1
	if c8 != 0 {
		goto dc
	}
	iY = 1
dd:
	if iY != 0 {
		goto de
	}
	i1 = bD
df:
	ob = m.G1
	if ob == 0 {
		goto dg
	}
	c9 = c8
	da = i1
	bF = H
dh:
	oc = m.G1
	if base.B2i32(oc == 0)|base.B2i32(v == 34) != 0 {
		goto di
	}
	fy = U
dj:
	of = m.G1
	if of == 0 {
		a0 = c9
		a1 = da
		V = bF
		I = fy
		goto j
	}
	fz = c9
	db = da
	fA = bF
	i3 = fy
dk:
	og = m.G1
	if og == 0 {
		goto dl
	}
	i5 = fz
	i6 = db
	i7 = i3
dm:
	a0 = i5
	a1 = i6
	V = fA
	I = i7
j:
	oh = m.G1
	if oh == 0 {
		goto dn
	}
	de = A
	fE = a0
	fF = a1
do:
	om = m.G1
	if base.B2i32(om == 0)|base.B2i32(v == 35) != 0 {
		goto dp
	}
dq:
	oo = m.G1
	if oo == 0 {
		goto dr
	}
	W = de
	fG = fE
	fH = fF
ds:
	op = m.G1
	if op == 0 {
		goto dt
	}
	df = fG
	bG = fH
du:
	oq = m.G1
	if df != 0 {
		goto dv
	}
	je = 1
dw:
	if je != 0 {
		goto dx
	}
	jh = bG
dy:
	ov = m.G1
	if ov == 0 {
		goto dz
	}
	dg = df
	dh = jh
	bI = I
dA:
	ow = m.G1
	if base.B2i32(ow == 0)|base.B2i32(v == 37) != 0 {
		goto dB
	}
	fL = W
dC:
	oz = m.G1
	if oz == 0 {
		bJ = fL
		a3 = dg
		a4 = dh
		bK = bI
		goto k
	}
	jj = fL
	fM = dg
	di = dh
	fN = bI
dD:
	oA = m.G1
	if oA == 0 {
		goto dE
	}
	jl = jj
	jm = fM
	jn = di
dF:
	bJ = jl
	a3 = jm
	a4 = jn
	bK = fN
k:
	oB = m.G1
	if oB == 0 {
		goto dG
	}
	jp = bJ
dH:
	jq = jp
	jr = r
	js = a3
	jt = a4
	ju = V
	jv = t
	jw = bK
	jx = v
	jy = w
	fO = x
dI:
	oD = m.G1
	if oD == 0 {
		goto dJ
	}
	jz = jq
	fP = jr
	fQ = js
	fR = jt
	fS = ju
	fT = jv
	fU = jw
	fV = jx
	fW = jy
	fX = fO
dK:
	oE = m.G1
	if oE == 0 {
		goto dL
	}
	dk = jz
dM:
	oG = m.G1
	if base.B2i32(oG == 0)|base.B2i32(fV == 38) != 0 {
		goto dN
	}
dO:
	oI = m.G1
	if oI == 0 {
		goto dP
	}
	jA = dk
	fY = fP
	fZ = fQ
	f0 = fR
	f1 = fS
	f2 = fT
	f3 = fU
	f4 = fV
	f5 = fW
	f6 = fX
dQ:
	oJ = m.G1
	if oJ == 0 {
		goto dR
	}
	dl = jA
dS:
	oL = m.G1
	if base.B2i32(oL == 0)|base.B2i32(f4 == 39) != 0 {
		goto dT
	}
dU:
	oN = m.G1
	if oN == 0 {
		goto dV
	}
	jB = dl
	jC = fY
	jD = fZ
	jE = f0
	jF = f1
	jG = f2
	jH = f3
	jI = f4
	jJ = f5
	jK = f6
dW:
	oO = m.G1
	if oO == 0 {
		goto dX
	}
	f7 = jB
dY:
	oQ = m.G1
	if base.B2i32(oQ == 0)|base.B2i32(jI == 40) != 0 {
		goto dZ
	}
d0:
	oS = m.G1
	if oS == 0 {
		goto d1
	}
	m.StepsLeft = b
	return
u:
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO - 36
	jP = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(jP)))
	jQ = *(*int32)(unsafe.Add(a, uint32(J)))
	jR = *(*int32)(unsafe.Add(a, uint32(J)+8))
	jS = *(*int32)(unsafe.Add(a, uint32(J)+12))
	jT = *(*int32)(unsafe.Add(a, uint32(J)+16))
	jU = *(*int32)(unsafe.Add(a, uint32(J)+20))
	jV = *(*int32)(unsafe.Add(a, uint32(J)+24))
	jW = *(*int32)(unsafe.Add(a, uint32(J)+28))
	jX = *(*int32)(unsafe.Add(a, uint32(J)+32))
	jY = *(*int32)(unsafe.Add(a, uint32(J)+4))
	s = jQ
	c = jY
	f8 = jR
	dm = jS
	a5 = jU
	dn = jT
	a6 = jV
	B = jW
	f9 = jX
	goto v
a:
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = p
	oV = m.G2
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = oX + 4
	oY = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(X))) = f
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(X)+32)) = o
	oZ = m.G2
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o1 + 36
	m.StepsLeft = b
	return
w:
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 - 4
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	q = j5
	goto x
y:
	j7 = m.G0
	ga = j7 - 16
	m.G0 = ga
	j8 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bL = base.B2i32(uint32(s) < uint32(j8))
	e = ga
	goto z
A:
	if bL != 0 {
		jq = s
		jr = c
		js = bL
		jt = dm
		ju = a5
		jv = dn
		jw = a6
		jx = q
		jy = B
		fO = e
		goto dI
	}
	gb = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gc = gb + 11
	do = base.B2i32(4096 <= uint32(gc))
	dp = gc
	Z = gb
	goto B
C:
	if do != 0 {
		gd = *(*int32)(unsafe.Add(a, uint32(c)+12))
		bM = base.B2i32(gd == 0)
		a7 = gd
		goto D
	}
	aq = Z
	ar = dp
	ba = a5
	bb = a6
	goto c
E:
	if bM != 0 {
		gh = a7
		gi = a6
		goto J
	}
	ao = c + 56
	goto F
G:
	gf = 1
	m.StepsLeft = b - 1
	kd = Fn9797(m, ao, gf, Z, a7)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == gf {
		f = s
		g = c
		h = bM
		i = a7
		j = a5
		k = Z
		l = ao
		n = B
		o = e
		p = 0
		goto a
	}
	a8 = kd
	goto H
I:
	dq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gg = base.B2i32(uint32(a8) < uint32(dq))
	if uint32(a8) < uint32(dq) {
		ds = dq
		bS = a8
		gl = gg
		bT = ao
		goto O
	}
	aq = 0
	ar = 11
	ba = gg
	bb = ao
	goto c
K:
	bN = 0
	gj = 11
	bO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	kh = base.B2i32(bO == bN)
	if bO == bN {
		aq = bN
		ar = gj
		ba = kh
		bb = bO
		goto c
	}
	bP = bN
	bQ = gj
	a9 = c + 56
	bR = bO
	goto L
M:
	m.StepsLeft = b - 1
	kj = Fn7534(m, bR, a9, Z)
	a = m.M
	b = m.StepsLeft
	gk = 1
	kk = m.G1
	if kk == gk {
		f = s
		g = c
		h = bP
		i = bQ
		j = a9
		k = Z
		l = bR
		n = B
		o = e
		p = gk
		goto a
	}
	dr = kj
	goto N
P:
	ap = ds - bS
	gm = 0
	gn = base.B2i32(ap == gm)
	if gn == gm {
		goto d2
	}
	dt = gn
d3:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ap
	bU = ap + 11
	gq = base.B2i32(4096 <= uint32(bU))
	if 4096 <= uint32(bU) {
		ik = s
		et = ap
		eu = bU
		ev = dt
		ew = Z
		ex = gq
		ey = B
		goto b9
	}
	gr = ap
	gs = bU
	gt = dt
	gu = gq
	goto Q
d2:
	gp = bS + bT
	base.MemoryCopy(m, bT, gp, ap)
	dt = gp
	goto d3
R:
	gv = c + 56
	gw = gv + aq
	ko = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(gw)+7)) = ko
	o2 = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(gw))) = o2
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ar
	gx = *(*int32)(unsafe.Add(a, _consts[8]))
	kp = 34
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(kp)
	gy = s & 524287
	gz = e + 15
	if gx != 0 {
		goto d4
	}
	dw = gz
d5:
	gC = dw - 1
	kr = 120
	*(*uint8)(unsafe.Add(a, uint32(gC))) = uint8(kr)
	dx = dw - 3
	ks = 12322
	*(*uint16)(unsafe.Add(a, uint32(dx))) = uint16(ks)
	bV = e - dx + 16
	bW = dx
	dy = gC
	d = gv
	u = gy
	goto S
d4:
	gA = gz
	du = gy*20 + gx
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = gA - 1
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(du&15)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(dv))) = uint8(kq)
	gB = int32(uint32(du) >> 4)
	if gB != 0 {
		gA = dv
		du = gB
		goto d6
	}
	dw = dv
	goto d5
T:
	m.StepsLeft = b - 1
	Fn694(m, c, bW, bV)
	a = m.M
	b = m.StepsLeft
	ku = m.G1
	if ku == 1 {
		f = s
		g = c
		h = bV
		i = bW
		j = dy
		k = d
		l = u
		n = B
		o = e
		p = 2
		goto a
	}
	goto U
V:
	gD = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gE = gD + 23
	dz = base.B2i32(4096 <= uint32(gE))
	dA = gE
	K = gD
	goto W
X:
	if dz != 0 {
		gF = *(*int32)(unsafe.Add(a, uint32(c)+12))
		bX = base.B2i32(gF == 0)
		bc = gF
		goto Y
	}
	ag = K
	at = dA
	au = K
	C = B
	goto d
Z:
	gG = kx
	goto aa
ab:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(q == 3) != 0 {
		goto d7
	}
	bd = bc
d8:
	kB = m.G1
	if kB == 0 {
		goto d9
	}
	gJ = bd
	goto ac
d7:
	gH = 1
	m.StepsLeft = b - 1
	kz = Fn9797(m, d, gH, K, bc)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == gH {
		f = s
		g = c
		h = bX
		i = bc
		j = K
		k = d
		l = u
		n = B
		o = e
		p = 3
		goto a
	}
	bd = kz
	goto d8
d9:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gI = base.B2i32(uint32(bd) < uint32(dB))
	if uint32(bd) < uint32(dB) {
		dF = dB
		b0 = bd
		gL = gI
		dG = B
		goto ah
	}
	ag = 0
	at = 23
	au = gI
	C = B
	goto d
ad:
	dC = 0
	gK = 23
	dD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dD == dC {
		ag = dC
		at = gK
		au = K
		C = dD
		goto d
	}
	bY = dC
	bZ = gK
	be = dD
	goto ae
af:
	m.StepsLeft = b - 1
	kE = Fn7534(m, be, d, K)
	a = m.M
	b = m.StepsLeft
	kF = m.G1
	if kF == 1 {
		f = s
		g = c
		h = bY
		i = bZ
		j = K
		k = d
		l = u
		n = be
		o = e
		p = 4
		goto a
	}
	dE = kE
	goto ag
ai:
	as = dF - b0
	if as != 0 {
		goto ea
	}
eb:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = as
	b1 = as + 23
	gM = base.B2i32(4096 <= uint32(b1))
	if 4096 <= uint32(b1) {
		il = s
		ez = as
		eA = b1
		eB = gM
		eC = d
		eD = u
		eE = dG
		goto cf
	}
	gN = as
	gO = b1
	gP = gM
	goto aj
ea:
	base.MemoryCopy(m, d, b0+d, as)
	goto eb
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = at
	b2 = ag + d
	o3 = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b2)+15)) = o3
	o4 = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b2)+8)) = o4
	o5 = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b2))) = o5
	b3 = b2
	goto al
am:
	m.StepsLeft = b - 1
	Fn695(m, c, s)
	a = m.M
	b = m.StepsLeft
	kK = m.G1
	if kK == 1 {
		f = s
		g = c
		h = ag
		i = b3
		j = au
		k = d
		l = u
		n = C
		o = e
		p = 5
		goto a
	}
	goto an
ao:
	gQ = u * 20
	kM = *(*int32)(unsafe.Add(a, _consts[8]))
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(gQ+kM)+18)))
	b4 = base.B2i32(kN == 0)
	dH = gQ
	goto ap
aq:
	if b4 != 0 {
		g6 = b4
		g7 = b3
		g8 = dH
		ay = C
		goto aJ
	}
	gR = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gS = gR + 14
	dI = base.B2i32(4096 <= uint32(gS))
	dJ = gS
	L = gR
	goto ar
as:
	if dI != 0 {
		gT = *(*int32)(unsafe.Add(a, uint32(c)+12))
		b5 = base.B2i32(gT == 0)
		bf = gT
		goto at
	}
	aw = L
	ah = dJ
	bi = L
	ax = C
	goto e
au:
	gU = kQ
	goto av
aw:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(q == 6) != 0 {
		goto ec
	}
	bg = bf
ed:
	kU = m.G1
	if kU == 0 {
		goto ee
	}
	gX = bg
	goto ax
ec:
	gV = 1
	m.StepsLeft = b - 1
	kS = Fn9797(m, d, gV, L, bf)
	a = m.M
	b = m.StepsLeft
	kT = m.G1
	if kT == gV {
		f = s
		g = c
		h = b5
		i = bf
		j = L
		k = d
		l = u
		n = C
		o = e
		p = 6
		goto a
	}
	bg = kS
	goto ed
ee:
	dK = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gW = base.B2i32(uint32(bg) < uint32(dK))
	if uint32(bg) < uint32(dK) {
		dO = dK
		b8 = bg
		gZ = gW
		dP = C
		goto aC
	}
	aw = 0
	ah = 14
	bi = gW
	ax = C
	goto e
ay:
	dL = 0
	gY = 14
	dM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dM == dL {
		aw = dL
		ah = gY
		bi = L
		ax = dM
		goto e
	}
	b6 = dL
	b7 = gY
	bh = dM
	goto az
aA:
	m.StepsLeft = b - 1
	kX = Fn7534(m, bh, d, L)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == 1 {
		f = s
		g = c
		h = b6
		i = b7
		j = L
		k = d
		l = u
		n = bh
		o = e
		p = 7
		goto a
	}
	dN = kX
	goto aB
aD:
	av = dO - b8
	if av != 0 {
		goto ef
	}
eg:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = av
	b9 = av + 14
	g0 = base.B2i32(4096 <= uint32(b9))
	if 4096 <= uint32(b9) {
		im = s
		eF = av
		eG = b9
		eH = g0
		eI = d
		eJ = u
		eK = dP
		goto cl
	}
	g1 = av
	g2 = b9
	g3 = g0
	goto aE
ef:
	base.MemoryCopy(m, d, b8+d, av)
	goto eg
aF:
	g4 = aw + d
	o6 = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(g4)+6)) = o6
	o7 = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(g4))) = o7
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ah
	g5 = u * 20
	k2 = *(*int32)(unsafe.Add(a, _consts[8]))
	k3 = *(*int32)(unsafe.Add(a, uint32(g5+k2)+12))
	ca = k3
	dQ = g5
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn701(m, c, ca)
	a = m.M
	b = m.StepsLeft
	k5 = m.G1
	if k5 == 1 {
		f = s
		g = c
		h = ca
		i = ah
		j = dQ
		k = d
		l = u
		n = ax
		o = e
		p = 8
		goto a
	}
	goto aI
aK:
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ha = g9 + 10
	dR = base.B2i32(4096 <= uint32(ha))
	dS = ha
	N = g9
	goto aL
aM:
	if dR != 0 {
		hb = *(*int32)(unsafe.Add(a, uint32(c)+12))
		cb = base.B2i32(hb == 0)
		bj = hb
		goto aN
	}
	aA = N
	aB = dS
	aC = N
	y = ay
	goto f
aO:
	hc = k8
	goto aP
aQ:
	k9 = m.G1
	if base.B2i32(k9 == 0)|base.B2i32(q == 9) != 0 {
		goto eh
	}
	bk = bj
ei:
	lc = m.G1
	if lc == 0 {
		goto ej
	}
	hf = bk
	goto aR
eh:
	hd = 1
	m.StepsLeft = b - 1
	la = Fn9797(m, d, hd, N, bj)
	a = m.M
	b = m.StepsLeft
	lb = m.G1
	if lb == hd {
		f = s
		g = c
		h = cb
		i = bj
		j = N
		k = d
		l = u
		n = ay
		o = e
		p = 9
		goto a
	}
	bk = la
	goto ei
ej:
	dT = *(*int32)(unsafe.Add(a, uint32(c)+52))
	he = base.B2i32(uint32(bk) < uint32(dT))
	if uint32(bk) < uint32(dT) {
		dX = dT
		ce = bk
		hh = he
		dY = ay
		goto aW
	}
	aA = 0
	aB = 10
	aC = he
	y = ay
	goto f
aS:
	dU = 0
	hg = 10
	dV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dV == dU {
		aA = dU
		aB = hg
		aC = N
		y = dV
		goto f
	}
	cc = dU
	cd = hg
	bl = dV
	goto aT
aU:
	m.StepsLeft = b - 1
	lf = Fn7534(m, bl, d, N)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == 1 {
		f = s
		g = c
		h = cc
		i = cd
		j = N
		k = d
		l = u
		n = bl
		o = e
		p = 10
		goto a
	}
	dW = lf
	goto aV
aX:
	az = dX - ce
	if az != 0 {
		goto ek
	}
el:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = az
	cf = az + 10
	hi = base.B2i32(4096 <= uint32(cf))
	if 4096 <= uint32(cf) {
		in = s
		eL = az
		eM = cf
		eN = hi
		eO = d
		eP = u
		eQ = dY
		goto cr
	}
	hj = az
	hk = cf
	hl = hi
	goto aY
ek:
	base.MemoryCopy(m, d, ce+d, az)
	goto el
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aB
	dZ = aA + d
	lk = int32(*(*uint16)(unsafe.Add(a, _consts[15])))
	*(*uint16)(unsafe.Add(a, uint32(dZ)+8)) = uint16(lk)
	o8 = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(dZ))) = o8
	ll = *(*int32)(unsafe.Add(a, _consts[8]))
	hm = 0
	hn = s
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ho = hm + 1
	hp = 524287
	hq = *(*int32)(unsafe.Add(a, uint32(ll+hn&hp*20+12)))
	if hq != hp {
		hm = ho
		hn = hq
		goto em
	}
	cg = ho
	aD = dZ
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn695(m, c, cg)
	a = m.M
	b = m.StepsLeft
	ln = m.G1
	if ln == 1 {
		f = s
		g = c
		h = cg
		i = aD
		j = aC
		k = d
		l = u
		n = y
		o = e
		p = 11
		goto a
	}
	goto a2
a3:
	hr = u * 20
	lp = *(*int32)(unsafe.Add(a, _consts[8]))
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(hr+lp)+18)))
	aE = lq
	O = hr
	goto a4
a5:
	switch aE {
	case 0:
	case 1:
		hG = aE
		hH = aD
		hI = O
		z = u
		F = y
		goto bl
	case 2:
		aN = s
		h3 = aE
		h4 = aD
		aO = O
		h5 = u
		aP = y
		goto bS
	default:
		A = s
		r = c
		cY = aE
		cZ = aD
		af = O
		t = d
		c0 = u
		v = q
		w = y
		x = e
		goto l
	}
	hs = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ht = hs + 21
	d0 = base.B2i32(4096 <= uint32(ht))
	d1 = ht
	P = hs
	goto a6
a7:
	if d0 != 0 {
		hu = *(*int32)(unsafe.Add(a, uint32(c)+12))
		ch = base.B2i32(hu == 0)
		bm = hu
		goto a8
	}
	ai = P
	aG = d1
	aH = O
	aI = P
	aJ = y
	goto g
a9:
	hv = lt
	goto ba
bb:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(q == 12) != 0 {
		goto en
	}
	bn = bm
eo:
	lx = m.G1
	if lx == 0 {
		goto ep
	}
	hy = bn
	goto bc
en:
	hw = 1
	m.StepsLeft = b - 1
	lv = Fn9797(m, d, hw, P, bm)
	a = m.M
	b = m.StepsLeft
	lw = m.G1
	if lw == hw {
		f = s
		g = c
		h = ch
		i = bm
		j = O
		k = d
		l = P
		n = y
		o = e
		p = 12
		goto a
	}
	bn = lv
	goto eo
ep:
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	hx = base.B2i32(uint32(bn) < uint32(d2))
	if uint32(bn) < uint32(d2) {
		d4 = d2
		cn = bn
		d5 = O
		hB = hx
		d6 = y
		goto bh
	}
	ai = 0
	aG = 21
	aH = O
	aI = hx
	aJ = y
	goto g
bd:
	ci = 0
	hz = 21
	cj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hA = base.B2i32(cj == ci)
	if cj == ci {
		ai = ci
		aG = hz
		aH = cj
		aI = P
		aJ = hA
		goto g
	}
	ck = ci
	cl = hz
	bo = cj
	cm = hA
	goto be
bf:
	m.StepsLeft = b - 1
	lA = Fn7534(m, bo, d, P)
	a = m.M
	b = m.StepsLeft
	lB = m.G1
	if lB == 1 {
		f = s
		g = c
		h = ck
		i = cl
		j = bo
		k = d
		l = P
		n = cm
		o = e
		p = 13
		goto a
	}
	d3 = lA
	goto bg
bi:
	aF = d4 - cn
	if aF != 0 {
		goto eq
	}
er:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aF
	co = aF + 21
	hC = base.B2i32(4096 <= uint32(co))
	if 4096 <= uint32(co) {
		io = s
		eR = aF
		eS = co
		eT = d5
		eU = d
		eV = hC
		eW = d6
		goto cx
	}
	hD = aF
	hE = co
	hF = hC
	goto bj
eq:
	base.MemoryCopy(m, d, cn+d, aF)
	goto er
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aG
	cp = ai + d
	o9 = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(cp)+13)) = o9
	pa = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(cp)+8)) = pa
	pb = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(cp))) = pb
	A = s
	r = c
	cY = ai
	cZ = cp
	af = aH
	t = d
	c0 = aI
	v = q
	w = aJ
	x = e
	goto l
bm:
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	hK = hJ + 21
	aK = hJ
	d7 = hK
	cq = base.B2i32(uint32(hK) < 4096)
	goto bn
bo:
	if cq != 0 {
		Q = s
		cz = aK
		D = d7
		cA = cq
		goto o
	}
	hL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bp = hL
	bq = base.B2i32(hL == 0)
	goto bp
bq:
	hM = lH
	goto br
bs:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(q == 14) != 0 {
		goto es
	}
	aj = bp
et:
	lL = m.G1
	if lL == 0 {
		goto eu
	}
	ct = s
	d8 = aK
	d9 = aj
	ea = bq
ev:
	lO = m.G1
	if base.B2i32(lO == 0)|base.B2i32(q == 15) != 0 {
		goto ew
	}
ex:
	lQ = m.G1
	if lQ == 0 {
		goto ey
	}
	cu = ct
	br = d8
	hP = d9
	hQ = ea
	goto bt
es:
	hN = 1
	m.StepsLeft = b - 1
	lJ = Fn9797(m, d, hN, aK, bp)
	a = m.M
	b = m.StepsLeft
	lK = m.G1
	if lK == hN {
		f = s
		g = c
		h = aK
		i = bp
		j = bq
		k = d
		l = z
		n = F
		o = e
		p = 14
		goto a
	}
	aj = lJ
	goto et
eu:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+52))
	lM = base.B2i32(uint32(cr) <= uint32(aj))
	if uint32(cr) <= uint32(aj) {
		cx = s
		ec = cr
		ed = aj
		cy = lM
		goto n
	}
	aL = cr - aj
	if aL != 0 {
		goto ez
	}
eA:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aL
	cs = aL + 21
	hO = base.B2i32(uint32(cs) < 4096)
	if uint32(cs) < 4096 {
		Q = s
		cz = aL
		D = cs
		cA = hO
		goto o
	}
	lN = *(*int32)(unsafe.Add(a, _consts[5]))
	ct = lN
	d8 = aL
	d9 = cs
	ea = hO
	goto ev
ez:
	base.MemoryCopy(m, d, aj+d, aL)
	goto eA
ew:
	m.StepsLeft = b - 1
	Fn3962(m, ct, 16829612, 0)
	a = m.M
	b = m.StepsLeft
	lP = m.G1
	if lP == 1 {
		f = ct
		g = c
		h = d8
		i = d9
		j = ea
		k = d
		l = z
		n = F
		o = e
		p = 15
		goto a
	}
	goto ex
ey:
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hR = base.B2i32(cv == 0)
	if cv == 0 {
		cx = cu
		ec = br
		ed = cv
		cy = hR
		goto n
	}
	cw = cv
	eb = hR
	goto bv
bw:
	m.StepsLeft = b - 1
	lT = Fn7534(m, cw, d, br)
	a = m.M
	b = m.StepsLeft
	lU = m.G1
	if lU == 1 {
		f = cu
		g = c
		h = br
		i = cw
		j = eb
		k = d
		l = z
		n = F
		o = e
		p = 16
		goto a
	}
	hS = lT
	goto bx
by:
	pc = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(d)+13)) = pc
	pd = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = pd
	pe = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(d))) = pe
	aa = cx
	G = c
	al = 34
	am = 21
	ab = cy
	S = d
	an = z
	ac = q
	ad = F
	ae = e
	goto b
bz:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = D
	ee = cz + d
	pf = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(ee)+13)) = pf
	pg = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(ee)+8)) = pg
	ph = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(ee))) = ph
	if !(uint32(D) < 4083) {
		hT = *(*int32)(unsafe.Add(a, uint32(c)+12))
		bs = hT
		cB = base.B2i32(hT == 0)
		goto bA
	}
	aa = Q
	G = c
	al = D + 13
	am = D
	ab = cA
	S = d
	an = z
	ac = q
	ad = F
	ae = e
	goto b
bB:
	hU = lX
	goto bC
bD:
	lY = m.G1
	if base.B2i32(lY == 0)|base.B2i32(q == 17) != 0 {
		goto eB
	}
	bt = bs
eC:
	l3 = m.G1
	if l3 == 0 {
		goto eD
	}
	hX = bt
	goto bE
eB:
	hV = 1
	m.StepsLeft = b - 1
	lZ = Fn9797(m, d, hV, D, bs)
	a = m.M
	b = m.StepsLeft
	l2 = m.G1
	if l2 == hV {
		f = Q
		g = c
		h = bs
		i = D
		j = cB
		k = d
		l = z
		n = F
		o = e
		p = 17
		goto a
	}
	bt = lZ
	goto eC
eD:
	ef = *(*int32)(unsafe.Add(a, uint32(c)+52))
	hW = base.B2i32(uint32(bt) < uint32(ef))
	if uint32(bt) < uint32(ef) {
		cD = bt
		eh = ef
		h1 = hW
		cE = F
		goto bM
	}
	aa = Q
	G = c
	al = 13
	am = 0
	ab = hW
	S = d
	an = z
	ac = q
	ad = F
	ae = e
	goto b
bF:
	hY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cC = 13
	bu = hY
	bv = base.B2i32(hY == 0)
	goto bG
bH:
	hZ = l5
	goto bI
bJ:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(q == 18) != 0 {
		goto eE
	}
	h0 = bu
eF:
	eg = h0
	goto bK
eE:
	m.StepsLeft = b - 1
	l7 = Fn7534(m, bu, d, D)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == 1 {
		f = Q
		g = c
		h = cC
		i = D
		j = bu
		k = d
		l = z
		n = bv
		o = e
		p = 18
		goto a
	}
	h0 = l7
	goto eF
bL:
	aa = Q
	G = c
	al = cC
	am = 0
	ab = eg
	S = d
	an = z
	ac = q
	ad = bv
	ae = e
	goto b
bN:
	aM = eh - cD
	if aM != 0 {
		goto eG
	}
eH:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aM
	cF = aM + 13
	h2 = base.B2i32(uint32(cF) < 4096)
	if uint32(cF) < 4096 {
		aa = Q
		G = c
		al = cF
		am = aM
		ab = h2
		S = d
		an = z
		ac = q
		ad = cE
		ae = e
		goto b
	}
	mb = *(*int32)(unsafe.Add(a, _consts[5]))
	cG = mb
	ei = cF
	ej = aM
	ek = h2
	goto bO
eG:
	base.MemoryCopy(m, d, cD+d, aM)
	goto eH
bP:
	m.StepsLeft = b - 1
	Fn3962(m, cG, 16829612, 0)
	a = m.M
	b = m.StepsLeft
	md = m.G1
	if md == 1 {
		f = cG
		g = c
		h = ei
		i = ej
		j = ek
		k = d
		l = z
		n = cE
		o = e
		p = 19
		goto a
	}
	goto bQ
bR:
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	h7 = h6 + 23
	el = base.B2i32(4096 <= uint32(h7))
	em = h7
	R = h6
	goto bU
bV:
	if el != 0 {
		h8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
		cH = base.B2i32(h8 == 0)
		bw = h8
		goto bW
	}
	ak = R
	aR = em
	aS = aO
	aT = R
	goto h
bX:
	h9 = mh
	goto bY
bZ:
	mi = m.G1
	if base.B2i32(mi == 0)|base.B2i32(q == 20) != 0 {
		goto eI
	}
	bx = bw
eJ:
	ml = m.G1
	if ml == 0 {
		goto eK
	}
	ic = bx
	goto b0
eI:
	ia = 1
	m.StepsLeft = b - 1
	mj = Fn9797(m, d, ia, R, bw)
	a = m.M
	b = m.StepsLeft
	mk = m.G1
	if mk == ia {
		f = aN
		g = c
		h = cH
		i = bw
		j = aO
		k = d
		l = R
		n = aP
		o = e
		p = 20
		goto a
	}
	bx = mj
	goto eJ
eK:
	en = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ib = base.B2i32(uint32(bx) < uint32(en))
	if uint32(bx) < uint32(en) {
		er = en
		cK = bx
		es = aO
		ie = ib
		goto b5
	}
	ak = 0
	aR = 23
	aS = aO
	aT = ib
	goto h
b1:
	eo = 0
	id = 23
	ep = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ep == eo {
		ak = eo
		aR = id
		aS = ep
		aT = R
		goto h
	}
	cI = eo
	cJ = id
	by = ep
	goto b2
b3:
	m.StepsLeft = b - 1
	mo = Fn7534(m, by, d, R)
	a = m.M
	b = m.StepsLeft
	mp = m.G1
	if mp == 1 {
		f = aN
		g = c
		h = cI
		i = cJ
		j = by
		k = d
		l = R
		n = aP
		o = e
		p = 21
		goto a
	}
	eq = mo
	goto b4
b6:
	aQ = er - cK
	if aQ != 0 {
		goto eL
	}
eM:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aQ
	cL = aQ + 23
	ig = base.B2i32(4096 <= uint32(cL))
	if 4096 <= uint32(cL) {
		ip = aN
		eX = c
		eY = aQ
		eZ = cL
		e0 = es
		e1 = d
		e2 = ig
		e3 = q
		e4 = aP
		e5 = e
		goto cD
	}
	ih = aQ
	ii = cL
	ij = ig
	goto b7
eL:
	base.MemoryCopy(m, d, cK+d, aQ)
	goto eM
b8:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aR
	cM = ak + d
	pi = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(cM)+15)) = pi
	pj = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(cM)+8)) = pj
	pk = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(cM))) = pk
	A = aN
	r = c
	cY = ak
	cZ = cM
	af = aS
	t = d
	c0 = aT
	v = q
	w = aP
	x = e
	goto l
ca:
	mu = *(*int32)(unsafe.Add(a, _consts[5]))
	cN = mu
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn3962(m, cN, 16829612, 0)
	a = m.M
	b = m.StepsLeft
	mw = m.G1
	if mw == 1 {
		f = cN
		g = c
		h = et
		i = eu
		j = ev
		k = ew
		l = ex
		n = ey
		o = e
		p = 22
		goto a
	}
	goto cd
ce:
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	mz = *(*int32)(unsafe.Add(a, _consts[5]))
	cO = mz
	goto ch
ci:
	m.StepsLeft = b - 1
	Fn3962(m, cO, 16829612, 0)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == 1 {
		f = cO
		g = c
		h = ez
		i = eA
		j = eB
		k = eC
		l = eD
		n = eE
		o = e
		p = 23
		goto a
	}
	goto cj
ck:
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	mE = *(*int32)(unsafe.Add(a, _consts[5]))
	cP = mE
	goto cn
co:
	m.StepsLeft = b - 1
	Fn3962(m, cP, 16829612, 0)
	a = m.M
	b = m.StepsLeft
	mG = m.G1
	if mG == 1 {
		f = cP
		g = c
		h = eF
		i = eG
		j = eH
		k = eI
		l = eJ
		n = eK
		o = e
		p = 24
		goto a
	}
	goto cp
cq:
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	mJ = *(*int32)(unsafe.Add(a, _consts[5]))
	cQ = mJ
	goto ct
cu:
	m.StepsLeft = b - 1
	Fn3962(m, cQ, 16829612, 0)
	a = m.M
	b = m.StepsLeft
	mL = m.G1
	if mL == 1 {
		f = cQ
		g = c
		h = eL
		i = eM
		j = eN
		k = eO
		l = eP
		n = eQ
		o = e
		p = 25
		goto a
	}
	goto cv
cw:
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	mO = *(*int32)(unsafe.Add(a, _consts[5]))
	cR = mO
	goto cz
cA:
	m.StepsLeft = b - 1
	Fn3962(m, cR, 16829612, 0)
	a = m.M
	b = m.StepsLeft
	mQ = m.G1
	if mQ == 1 {
		f = cR
		g = c
		h = eR
		i = eS
		j = eT
		k = eU
		l = eV
		n = eW
		o = e
		p = 26
		goto a
	}
	goto cB
cC:
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	mT = *(*int32)(unsafe.Add(a, _consts[5]))
	cS = mT
	goto cF
cG:
	m.StepsLeft = b - 1
	Fn3962(m, cS, 16829612, 0)
	a = m.M
	b = m.StepsLeft
	mV = m.G1
	if mV == 1 {
		f = cS
		g = eX
		h = eY
		i = eZ
		j = e0
		k = e1
		l = e2
		n = e4
		o = e5
		p = 27
		goto a
	}
	goto cH
cI:
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	e6 = am + S
	pl = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(e6)+5)) = pl
	pm = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(e6))) = pm
	*(*int32)(unsafe.Add(a, uint32(G)+52)) = al
	iq = an * 20
	mY = *(*int32)(unsafe.Add(a, _consts[8]))
	mZ = *(*int32)(unsafe.Add(a, uint32(iq+mY)+4))
	cT = mZ
	cU = e6
	cV = iq
	goto cK
cL:
	e7 = 0
	m1 = m.G1
	if m1 == 2 {
		goto eN
	}
	E = cT
	ir = e7
	is = e7
eO:
	m9 = m.G1
	if m9 == 2 {
		goto eP
	}
	it = e7
eQ:
	ng = m.G1
	if ng == 0 {
		goto eR
	}
	e9 = ir
	aU = is
eS:
	ni = m.G1
	if ni == 0 {
		goto eT
	}
	fa = e9
eU:
	nk = m.G1
	if nk == 0 {
		goto eV
	}
	fe = fa
eW:
	nr = m.G1
	iB = 0
	if base.B2i32(nr == iB)|base.B2i32(it == iB) != 0 {
		goto eX
	}
	ff = E
eY:
	nu = m.G1
	if nu == 0 {
		fg = ff
		goto p
	}
	bz = ff
m:
	nv = m.G1
	if nv != 0 {
		goto eZ
	}
	iC = bz<<4 | 15
e0:
	fg = iC
p:
	nw = m.G1
	if nw == 0 {
		goto e1
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	nG = m.G1
	if nG == 1 {
		f = aa
		g = G
		h = cT
		i = cU
		j = ab
		k = S
		l = cV
		n = ad
		o = ae
		p = 28
		goto a
	}
	cX = iD
	goto cM
eN:
	m2 = m.G2
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = m4 - 12
	m5 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m6 = *(*int32)(unsafe.Add(a, uint32(e8)))
	m7 = *(*int32)(unsafe.Add(a, uint32(e8)+8))
	m8 = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	E = m6
	ir = m8
	is = m7
	goto eO
e2:
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = 0
	nz = m.G2
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = nB + 4
	nC = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = E
	*(*int32)(unsafe.Add(a, uint32(fh)+4)) = fe
	*(*int32)(unsafe.Add(a, uint32(fh)+8)) = aU
	nD = m.G2
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nD))) = nF + 12
	iD = 0
	goto q
eP:
	na = m.G2
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(na))) = nc - 4
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	it = nf
	goto eQ
eR:
	nh = m.G0
	iu = nh - 16
	m.G0 = iu
	e9 = base.B2i32(uint32(E) < 175)
	aU = iu
	goto eS
eT:
	if e9 != 0 {
		fg = E
		goto p
	}
	nj = *(*int32)(unsafe.Add(a, _consts[28]))
	fa = base.B2i32(uint32(nj) <= uint32(E))
	goto eU
eV:
	if fa != 0 {
		bz = E
		goto m
	}
	fb = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = fb
	iv = fb + 20
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(fb+16))))
	if nl&1 == 0 {
		goto e3
	}
	fc = iv
e4:
	iw = 0
	ix = int32(uint32(E) >> 9)
	nn = *(*int32)(unsafe.Add(a, uint32(fc)))
	if uint32(nn) <= uint32(ix) {
		cW = iw
		goto r
	}
	no = *(*int32)(unsafe.Add(a, uint32(fc+4)))
	fd = *(*int32)(unsafe.Add(a, uint32(no+ix<<2)))
	if fd == 0 {
		cW = iw
		goto r
	}
	iy = fd + 20
	np = int32(*(*uint8)(unsafe.Add(a, uint32(fd+16))))
	if np&1 != 0 {
		goto e5
	}
	nq = *(*int32)(unsafe.Add(a, uint32(iy)))
	iz = nq
e6:
	cW = iz + E&511<<3 + 8
r:
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = aU + 12
	if cW == 0 {
		bz = E
		goto m
	}
	iA = *(*int32)(unsafe.Add(a, uint32(cW)))
	if iA == 0 {
		bz = E
		goto m
	}
	fe = iA
	goto eW
e3:
	nm = *(*int32)(unsafe.Add(a, uint32(iv)))
	fc = nm
	goto e4
e5:
	iz = iy
	goto e6
eX:
	m.StepsLeft = b - 1
	ns = Fn7901(m, fe)
	a = m.M
	b = m.StepsLeft
	nt = m.G1
	if nt == 1 {
		goto e2
	}
	ff = ns
	goto eY
eZ:
	iC = bz
	goto e0
e1:
	m.G0 = aU + 16
	iD = fg
	goto q
cN:
	m.StepsLeft = b - 1
	Fn696(m, G, cX)
	a = m.M
	b = m.StepsLeft
	nI = m.G1
	if nI == 1 {
		f = aa
		g = G
		h = cX
		i = cU
		j = ab
		k = S
		l = cV
		n = ad
		o = ae
		p = 29
		goto a
	}
	goto cO
cP:
	iE = *(*int32)(unsafe.Add(a, uint32(r)+52))
	iF = iE + 10
	fi = base.B2i32(4096 <= uint32(iF))
	fj = iF
	T = iE
	goto cQ
cR:
	if fi != 0 {
		iG = *(*int32)(unsafe.Add(a, uint32(r)+12))
		c1 = base.B2i32(iG == 0)
		bA = iG
		goto cS
	}
	aW = T
	aX = fj
	H = af
	aY = T
	goto i
cT:
	iH = nL
	goto cU
cV:
	nM = m.G1
	if base.B2i32(nM == 0)|base.B2i32(v == 30) != 0 {
		goto e7
	}
	bB = bA
e8:
	nP = m.G1
	if nP == 0 {
		goto e9
	}
	iK = bB
	goto cW
e7:
	iI = 1
	m.StepsLeft = b - 1
	nN = Fn9797(m, t, iI, T, bA)
	a = m.M
	b = m.StepsLeft
	nO = m.G1
	if nO == iI {
		f = A
		g = r
		h = c1
		i = bA
		j = af
		k = t
		l = T
		n = w
		o = x
		p = 30
		goto a
	}
	bB = nN
	goto e8
e9:
	fk = *(*int32)(unsafe.Add(a, uint32(r)+52))
	iJ = base.B2i32(uint32(bB) < uint32(fk))
	if uint32(bB) < uint32(fk) {
		fo = fk
		c4 = bB
		fp = af
		iM = iJ
		goto c1
	}
	aW = 0
	aX = 10
	H = af
	aY = iJ
	goto i
cX:
	fl = 0
	iL = 10
	fm = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if fm == fl {
		aW = fl
		aX = iL
		H = fm
		aY = T
		goto i
	}
	c2 = fl
	c3 = iL
	bC = fm
	goto cY
cZ:
	m.StepsLeft = b - 1
	nS = Fn7534(m, bC, t, T)
	a = m.M
	b = m.StepsLeft
	nT = m.G1
	if nT == 1 {
		f = A
		g = r
		h = c2
		i = c3
		j = bC
		k = t
		l = T
		n = w
		o = x
		p = 31
		goto a
	}
	fn = nS
	goto c0
c2:
	aV = fo - c4
	if aV != 0 {
		goto fa
	}
fb:
	*(*int32)(unsafe.Add(a, uint32(r)+52)) = aV
	c5 = aV + 10
	iN = base.B2i32(4096 <= uint32(c5))
	if 4096 <= uint32(c5) {
		jz = A
		fP = r
		fQ = aV
		fR = c5
		fS = fp
		fT = t
		fU = iN
		fV = v
		fW = w
		fX = x
		goto dK
	}
	iO = aV
	iP = c5
	iQ = iN
	goto c3
fa:
	base.MemoryCopy(m, t, c4+t, aV)
	goto fb
c4:
	*(*int32)(unsafe.Add(a, uint32(r)+52)) = aX
	fq = aW + t
	nX = int32(*(*uint16)(unsafe.Add(a, _consts[30])))
	*(*uint16)(unsafe.Add(a, uint32(fq)+8)) = uint16(nX)
	pn = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(fq))) = pn
	iR = 0
	nY = *(*int32)(unsafe.Add(a, _consts[8]))
	c6 = *(*int32)(unsafe.Add(a, uint32(nY+A&524287*20)))
	if c6 == iR {
		fr = iR
		goto s
	}
	iS = 1
	if c6&iS != 0 {
		fr = iS
		goto s
	}
	iT = c6 + 20
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(c6+16))))
	if nZ&1 != 0 {
		goto fc
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(iT)))
	iU = n0
fd:
	n1 = *(*int32)(unsafe.Add(a, uint32(iU+4)))
	fr = n1
s:
	c7 = fr
	fs = fq
	goto c5
fc:
	iU = iT
	goto fd
c6:
	m.StepsLeft = b - 1
	Fn695(m, r, c7)
	a = m.M
	b = m.StepsLeft
	n3 = m.G1
	if n3 == 1 {
		f = A
		g = r
		h = c7
		i = fs
		j = H
		k = t
		l = aY
		n = w
		o = x
		p = 32
		goto a
	}
	goto c7
c8:
	iV = *(*int32)(unsafe.Add(a, uint32(r)+52))
	iW = iV + 12
	ft = base.B2i32(4096 <= uint32(iW))
	fu = iW
	U = iV
	goto c9
da:
	if ft != 0 {
		iX = *(*int32)(unsafe.Add(a, uint32(r)+12))
		c8 = base.B2i32(iX == 0)
		bD = iX
		goto db
	}
	a0 = U
	a1 = fu
	V = H
	I = U
	goto j
dc:
	iY = n6
	goto dd
de:
	n7 = m.G1
	if base.B2i32(n7 == 0)|base.B2i32(v == 33) != 0 {
		goto fe
	}
	bE = bD
ff:
	oa = m.G1
	if oa == 0 {
		goto fg
	}
	i1 = bE
	goto df
fe:
	iZ = 1
	m.StepsLeft = b - 1
	n8 = Fn9797(m, t, iZ, U, bD)
	a = m.M
	b = m.StepsLeft
	n9 = m.G1
	if n9 == iZ {
		f = A
		g = r
		h = c8
		i = bD
		j = H
		k = t
		l = U
		n = w
		o = x
		p = 33
		goto a
	}
	bE = n8
	goto ff
fg:
	fv = *(*int32)(unsafe.Add(a, uint32(r)+52))
	i0 = base.B2i32(uint32(bE) < uint32(fv))
	if uint32(bE) < uint32(fv) {
		fz = fv
		db = bE
		fA = H
		i3 = i0
		goto dk
	}
	a0 = 0
	a1 = 12
	V = H
	I = i0
	goto j
dg:
	fw = 0
	i2 = 12
	fx = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if fx == fw {
		a0 = fw
		a1 = i2
		V = fx
		I = U
		goto j
	}
	c9 = fw
	da = i2
	bF = fx
	goto dh
di:
	m.StepsLeft = b - 1
	od = Fn7534(m, bF, t, U)
	a = m.M
	b = m.StepsLeft
	oe = m.G1
	if oe == 1 {
		f = A
		g = r
		h = c9
		i = da
		j = bF
		k = t
		l = U
		n = w
		o = x
		p = 34
		goto a
	}
	fy = od
	goto dj
dl:
	aZ = fz - db
	if aZ != 0 {
		goto fh
	}
fi:
	*(*int32)(unsafe.Add(a, uint32(r)+52)) = aZ
	dc = aZ + 12
	i4 = base.B2i32(4096 <= uint32(dc))
	if 4096 <= uint32(dc) {
		jA = A
		fY = r
		fZ = aZ
		f0 = dc
		f1 = fA
		f2 = t
		f3 = i4
		f4 = v
		f5 = w
		f6 = x
		goto dQ
	}
	i5 = aZ
	i6 = dc
	i7 = i4
	goto dm
fh:
	base.MemoryCopy(m, t, db+t, aZ)
	goto fi
dn:
	*(*int32)(unsafe.Add(a, uint32(r)+52)) = a1
	fB = a0 + t
	i8 = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(fB)+8)) = i8
	po = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(fB))) = po
	fC = 20
	oi = *(*int32)(unsafe.Add(a, _consts[8]))
	dd = *(*int32)(unsafe.Add(a, uint32(oi+A&524287*fC)))
	if dd == 0 {
		fD = fC
		goto t
	}
	if dd&1 != 0 {
		fD = fC
		goto t
	}
	i9 = dd + 20
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(dd+16))))
	if oj&1 != 0 {
		goto fj
	}
	ok = *(*int32)(unsafe.Add(a, uint32(i9)))
	ja = ok
fk:
	ol = *(*int32)(unsafe.Add(a, uint32(ja+4)))
	fD = ol + 20
t:
	de = fD
	fE = i8
	fF = fB
	goto do
fj:
	ja = i9
	goto fk
dp:
	m.StepsLeft = b - 1
	Fn695(m, r, de)
	a = m.M
	b = m.StepsLeft
	on = m.G1
	if on == 1 {
		f = de
		g = r
		h = fE
		i = fF
		j = V
		k = t
		l = I
		n = w
		o = x
		p = 35
		goto a
	}
	goto dq
dr:
	jb = *(*int32)(unsafe.Add(a, uint32(r)+52))
	jc = jb + 2
	W = jb
	fG = base.B2i32(4096 <= uint32(jc))
	fH = jc
	goto ds
dt:
	if fG != 0 {
		jd = *(*int32)(unsafe.Add(a, uint32(r)+12))
		df = base.B2i32(jd == 0)
		bG = jd
		goto du
	}
	bJ = W
	a3 = W
	a4 = fH
	bK = I
	goto k
dv:
	je = oq
	goto dw
dx:
	or = m.G1
	if base.B2i32(or == 0)|base.B2i32(v == 36) != 0 {
		goto fl
	}
	bH = bG
fm:
	ou = m.G1
	if ou == 0 {
		goto fn
	}
	jh = bH
	goto dy
fl:
	jf = 1
	m.StepsLeft = b - 1
	os = Fn9797(m, t, jf, W, bG)
	a = m.M
	b = m.StepsLeft
	ot = m.G1
	if ot == jf {
		f = W
		g = r
		h = df
		i = bG
		j = V
		k = t
		l = I
		n = w
		o = x
		p = 36
		goto a
	}
	bH = os
	goto fm
fn:
	fI = *(*int32)(unsafe.Add(a, uint32(r)+52))
	jg = base.B2i32(uint32(bH) < uint32(fI))
	if uint32(bH) < uint32(fI) {
		jj = jg
		fM = fI
		di = bH
		fN = I
		goto dD
	}
	bJ = jg
	a3 = 0
	a4 = 2
	bK = I
	goto k
dz:
	fJ = 0
	ji = 2
	fK = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if fK == fJ {
		bJ = W
		a3 = fJ
		a4 = ji
		bK = fK
		goto k
	}
	dg = fJ
	dh = ji
	bI = fK
	goto dA
dB:
	m.StepsLeft = b - 1
	ox = Fn7534(m, bI, t, W)
	a = m.M
	b = m.StepsLeft
	oy = m.G1
	if oy == 1 {
		f = W
		g = r
		h = dg
		i = dh
		j = V
		k = t
		l = bI
		n = w
		o = x
		p = 37
		goto a
	}
	fL = ox
	goto dC
dE:
	a2 = fM - di
	if a2 != 0 {
		goto fo
	}
fp:
	*(*int32)(unsafe.Add(a, uint32(r)+52)) = a2
	dj = a2 + 2
	jk = base.B2i32(4096 <= uint32(dj))
	if 4096 <= uint32(dj) {
		jB = jk
		jC = r
		jD = a2
		jE = dj
		jF = V
		jG = t
		jH = fN
		jI = v
		jJ = w
		jK = x
		goto dW
	}
	jl = jk
	jm = a2
	jn = dj
	goto dF
fo:
	base.MemoryCopy(m, t, di+t, a2)
	goto fp
dG:
	*(*int32)(unsafe.Add(a, uint32(r)+52)) = a4
	jo = a3 + t
	oC = 2685
	*(*uint16)(unsafe.Add(a, uint32(jo))) = uint16(oC)
	jp = jo
	goto dH
dJ:
	m.G0 = fO + 16
	m.StepsLeft = b
	return
dL:
	oF = *(*int32)(unsafe.Add(a, _consts[5]))
	dk = oF
	goto dM
dN:
	m.StepsLeft = b - 1
	Fn3962(m, dk, 16829612, 0)
	a = m.M
	b = m.StepsLeft
	oH = m.G1
	if oH == 1 {
		f = dk
		g = fP
		h = fQ
		i = fR
		j = fS
		k = fT
		l = fU
		n = fW
		o = fX
		p = 38
		goto a
	}
	goto dO
dP:
	base.Wasm_trap_unreachable()
	for {
	}
dR:
	oK = *(*int32)(unsafe.Add(a, _consts[5]))
	dl = oK
	goto dS
dT:
	m.StepsLeft = b - 1
	Fn3962(m, dl, 16829612, 0)
	a = m.M
	b = m.StepsLeft
	oM = m.G1
	if oM == 1 {
		f = dl
		g = fY
		h = fZ
		i = f0
		j = f1
		k = f2
		l = f3
		n = f5
		o = f6
		p = 39
		goto a
	}
	goto dU
dV:
	base.Wasm_trap_unreachable()
	for {
	}
dX:
	oP = *(*int32)(unsafe.Add(a, _consts[5]))
	f7 = oP
	goto dY
dZ:
	m.StepsLeft = b - 1
	Fn3962(m, f7, 16829612, 0)
	a = m.M
	b = m.StepsLeft
	oR = m.G1
	if oR == 1 {
		f = f7
		g = jC
		h = jD
		i = jE
		j = jF
		k = jG
		l = jH
		n = jJ
		o = jK
		p = 40
		goto a
	}
	goto d0
d1:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1738(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, jk, jl, jm, jn, jo, J, jp, jq, jr, js, jt, ju, jv, jw, jx int32
	var jy, jz, jA, jB, jC, jD, Q, aC, cr, fJ, fK, fL, fM, cs, fN, ct int32
	var cu, cv, fO, cw, cx, jE, jF, jG, jH, jI, jJ, jK, cy, jL, jM, fP int32
	var d2, fQ, jN, fR, aj, bI, F, bJ, bK, aD, jO, fS, bL, jP, jQ, jR int32
	var jS, aN, jT, d3, jU, cz, d4, fT, d5, fU, fV, fW, jV, bM, bN, jW int32
	var fX, jX, cA, jY, bO, fY, jZ, fZ, j0, f0, j1, d6, d7, d8, d9, j2 int32
	var j3, j4, f1, f2, f3, f4, f5, f, g, i, ea, eb, c, f6, ec, d int32
	var j, ed, ee, ef, e, eg, h, j5, j6, cB, j7, f7, cC, f8, cD, aO int32
	var a4, a5, a6, aE, j8, j9, cE, ka, f9, kb, kc, cF, kd, ga, ke, bP int32
	var cG, bQ, kf, eh, kg, kh, cH, ki, ei, aF, kj, kk, kl, gb, bR, gc int32
	var gd, ge, gf, gg, ej, km, gh, gi, gj, kn, ko, k, cI, G, ek, E int32
	var ak, D, kp, gk, kq, el, kr, ks, kt, ku, cJ, gl, R, cK, ae, kv int32
	var kw, gm, cL, kx, em, ky, kz, kA, kB, kC, en, kD, kE, kF, cM, gn int32
	var Z, kG, kH, kI, kJ, kK, kL, kM, eo, kN, kO, ep, kP, kQ, eq, kR int32
	var kS, kT, gp, kU, kV, gq, gr, bS, gs, cN, kW, kX, cO, kY, gt, kZ int32
	var k0, k1, gu, k2, k3, gv, k4, cP, k5, gw, k6, cQ, k7, gx, bT, k8 int32
	var gy, gz, k9, la, lb, lc, ld, le, er, lf, lg, lh, es, li, cR, lj int32
	var et, cS, lk, gA, ll, lm, ln, lo, lp, gB, lq, lr, eu, gC, ls, lt int32
	var lu, lv, lw, lx, ly, ev, lz, gD, lA, cT, cU, lB, gE, lC, lD, lE int32
	var lF, gF, gG, lG, gH, lH, gI, lI, lJ, lK, lL, lM, lN, gJ, lO, lP int32
	var lQ, lR, lS, cV, lT, lU, gK, lV, gL, lW, lX, S, gM, lY, lZ, gN int32
	var gO, l3, a7, aG, a8, l4, l5, gP, cW, cX, cY, l6, l7, l8, cZ, c0 int32
	var ew, l9, ma, mb, mc, md, me, mf, mg, gQ, gR, mh, mi, mj, gS, gT int32
	var gU, gV, c1, ex, a9, ey, ez, mk, ml, gW, mm, gX, gY, mn, gZ, eA int32
	var g0, eB, g1, g2, eC, g3, g4, g5, mo, g6, U, af, al, V, W, X int32
	var mp, g7, mq, aP, ba, mr, ms, mt, mu, bU, mv, g8, mw, mx, my, bb int32
	var eD, bc, aQ, aR, bd, aS, mz, g9, mA, mB, mC, mD, mE, ha, mF, mG int32
	var eE, hb, mH, mI, mJ, mK, mL, mM, mN, eF, mO, hc, mP, c2, c3, mQ int32
	var hd, mR, mS, mT, mU, he, hf, mV, hg, mW, hh, mX, mY, mZ, m0, m1 int32
	var m2, hi, m3, m4, m5, m6, m7, m8, hj, eG, m9, eH, na, nb, nc, nd int32
	var ne, eI, nf, ng, nh, hk, hl, bV, ni, nj, nk, nl, nm, nn, no, c4 int32
	var np, hm, eJ, nq, eK, aH, nr, ns, nt, nu, nv, nw, hn, nx, ny, ho int32
	var nz, nA, c5, nB, hp, nC, nD, eL, nE, nF, nG, nH, c6, nI, nJ, c7 int32
	var nK, nL, hq, nM, eM, nN, nO, nP, nQ, nR, hr, hs, ht, nS, nT, eN int32
	var nU, nV, nW, eO, eP, nX, nY, nZ, n0, n1, n2, eQ, n3, n4, n5, n6 int32
	var n7, n8, c8, n9, oa, ob, c9, oc, hu, eR, hv, eS, eT, eU, eV, eW int32
	var od, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, oe, hG, bW, bX, hH int32
	var aT, ag, H, T, I, of, bY, og, hI, oh, eX, oi, aI, am, eY, oj int32
	var eZ, hJ, ok, hK, da, aa, ol, om, db, on, hL, hM, dc, e0, aU, oo int32
	var op, oq, hN, hO, or, hP, os, ot, dd, bZ, ou, ov, ow, de, ox, oy int32
	var df, hQ, e1, hR, hS, hT, dg, e2, be, oz, hU, oA, oB, oC, dh, di int32
	var dj, oD, hV, oE, oF, hW, oG, oH, hX, e3, hY, hZ, h0, h1, oI, oJ int32
	var b0, e4, l, an, ao, oK, e5, oL, dk, aV, oM, h2, oN, oO, dl, b1 int32
	var oP, h3, oQ, oR, dm, oS, h4, h5, h6, oT, oU, oV, aJ, oW, oX, e6 int32
	var dn, oY, h7, oZ, o0, do, dp, o1, h8, o2, o3, h9, e7, e8, o4, o5 int32
	var ia, ib, b2, ab, ac, b3, o6, ic, aW, dq, o7, o8, o9, dr, pa, id int32
	var pb, pc, ds, b4, pd, pe, pf, dt, pg, ph, ie, b5, ig, pi, ih, pj int32
	var ii, b6, du, pk, ij, ik, il, im, bf, bg, pl, b7, pm, pn, e9, dv int32
	var po, in, pp, pq, dw, dx, pr, ps, pt, aX, pu, fa, io, fb, fc, pv int32
	var pw, b8, ip, px, py, pz, b9, dy, bh, pA, pB, pC, ca, pD, iq, pE int32
	var L, bi, ap, aq, ar, as, pF, pG, cb, cc, cd, ce, cf, cg, pH, pI int32
	var dz, ir, dA, dB, dC, dD, dE, dF, pJ, pK, pL, is, ch, aY, dG, ci int32
	var cj, ck, pM, it, iu, aK, at, au, av, aw, ax, ay, az, pN, pO, iv int32
	var iw, fd, fe, bj, bk, ff, bl, pP, pQ, pR, pS, pT, pU, cl, pV, pW int32
	var pX, ix, pY, dH, pZ, dI, iy, fg, dJ, iz, p0, p1, fh, dK, dL, cm int32
	var dM, p2, fi, p3, p4, p5, p6, p7, fj, p8, p9, qa, aA, iA, iB, qb int32
	var qc, qd, qe, qf, qg, qh, dN, qi, qj, qk, dO, bm, ql, iC, iD, iE int32
	var iF, fk, fl, qm, iG, qn, qo, fm, qp, bn, fn, aL, qq, qr, dP, qs int32
	var qt, iH, qu, dQ, iI, iJ, qv, qw, iK, qx, fo, qy, fp, qz, qA, qB int32
	var iL, iM, qC, fq, fr, fs, ft, qD, qE, qF, qG, qH, qI, fu, qJ, qK int32
	var qL, cn, qM, dR, qN, iN, fv, iO, fw, fx, fy, fz, fA, fB, fC, fD int32
	var qO, iP, iQ, iR, iS, bo, bp, bq, dS, Y, ah, iT, dT, br, bs, dU int32
	var bt, bu, ad, bv, bw, qP, dV, qQ, dW, iU, iV, qR, aZ, fE, bx, qS int32
	var qT, qU, qV, iW, fF, qW, qX, dX, dY, dZ, qY, qZ, d0, iX, iY, q0 int32
	var a0, d1, co, cp, q1, q2, q3, fG, q4, q5, iZ, a1, a2, aM, by, bz int32
	var a3, bA, bB, aB, bC, bD, bE, bF, ai, bG, bH, q6, q7, q8, i0, i1 int32
	var cq, q9, i2, ra, rb, fH, fI, rc, rd, re, i3, N, O, rf, n, o int32
	var p, q, r, s, t, u, v, w, x, y, z, A, B, C, rg, rh int32
	var ri, rj, rk, rl, K, rm, rn, ro int32
	var i4, i5, rp, i6, rq, rr, i7, i8, i9, ja, jb, jc, jd, je, jf, jg int64
	var jh, ji, jj int64
	_, _, _, _, _, _, _ = kZ, nt, nv, nx, nF, nO, nQ
	P = 0
	jk = m.G1
	if jk == 2 {
		goto L
	}
	Q = l0
	aC = l1
	cr = l2
	fJ = P
	fK = P
	fL = P
	fM = P
	cs = P
	fN = P
	ct = P
	cu = P
	cv = P
	fO = P
	cw = P
	cx = P
M:
	jE = m.G1
	if jE == 2 {
		goto N
	}
	cy = P
O:
	jL = m.G1
	if jL == 0 {
		goto P
	}
	aj = fJ
	bI = fK
	F = fL
	bJ = fM
	bK = fN
	aD = fO
Q:
	jO = m.G1
	if jO == 0 {
		goto R
	}
	f1 = aj
	f2 = bI
	f3 = bJ
	f4 = cs
	f5 = cx
S:
	f = Q
	g = aC
	i = cr
	ea = f1
	eb = f2
	c = F
	f6 = f3
	ec = f4
	d = bK
	j = cy
	ed = ct
	ee = cu
	ef = cv
	e = aD
	eg = cw
	h = f5
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j5 = m.G1
	if j5 == 0 {
		goto U
	}
	cB = f6
V:
	j7 = m.G1
	if cB != 0 {
		goto W
	}
	f7 = 1
X:
	if f7 != 0 {
		goto Y
	}
	bW = ea
	bX = eb
	hH = cB
	aT = ec
	ag = ed
	H = ee
	T = ef
	I = eg
Z:
	of = m.G1
	if of != 0 {
		goto aa
	}
	bY = base.B2i32(g == 0)
ab:
	og = m.G1
	if og == 0 {
		goto ac
	}
	aI = bW
	am = bX
	eY = bY
ad:
	oj = m.G1
	if oj == 0 {
		goto ae
	}
	da = eY
	aa = aT
af:
	ol = m.G1
	if ol == 0 {
		goto ag
	}
	db = da
ah:
	on = m.G1
	if on == 0 {
		goto ai
	}
	dc = aI
	e0 = db
	aU = ag
aj:
	oo = m.G1
	if oo == 0 {
		goto ak
	}
	dd = dc
	bZ = e0
al:
	ou = m.G1
	if base.B2i32(ou == 0)|base.B2i32(j == 10) != 0 {
		goto am
	}
	de = dd
an:
	ox = m.G1
	if ox == 0 {
		goto ao
	}
	hR = de
	hS = bZ
	hT = aa
ap:
	dg = hR
	e2 = hS
	be = hT
s:
	oz = m.G1
	if oz == 0 {
		goto aq
	}
	dh = e2
	di = aU
	dj = T
ar:
	oD = m.G1
	if base.B2i32(oD == 0)|base.B2i32(j == 11) != 0 {
		goto as
	}
	hW = dh
at:
	oG = m.G1
	if oG == 0 {
		goto au
	}
	hX = be
av:
	e3 = dg
	hY = hW
	hZ = hX
	h0 = di
	h1 = dj
aw:
	oI = m.G1
	if oI == 0 {
		goto ax
	}
ay:
	b0 = e3
	e4 = hY
	l = hZ
	an = h0
	ao = h1
t:
	oK = m.G1
	if oK == 0 {
		goto az
	}
	dk = am
	aV = e4
aA:
	oM = m.G1
	if oM == 0 {
		goto aB
	}
	dl = b0
	b1 = dk
aC:
	oP = m.G1
	if base.B2i32(oP == 0)|base.B2i32(j == 12) != 0 {
		goto aD
	}
	dm = dl
aE:
	oS = m.G1
	if dm != 0 {
		goto aF
	}
	h4 = 1
aG:
	if h4 == 0 {
		L = dm
		bi = b1
		ap = aV
		aq = l
		ar = an
		as = ao
		goto e
	}
	h5 = dm
	h6 = b1
aH:
	oT = m.G1
	if oT == 0 {
		goto aI
	}
	e6 = h5
	dn = h6
aJ:
	oY = m.G1
	if oY == 0 {
		goto aK
	}
	do = e6
	dp = dn
aL:
	o1 = m.G1
	if base.B2i32(o1 == 0)|base.B2i32(j == 13) != 0 {
		goto aM
	}
	h9 = dp
aN:
	e7 = do
	e8 = h9
aO:
	o4 = m.G1
	if o4 == 0 {
		goto aP
	}
	ia = e7
	ib = e8
	b2 = aV
	ab = l
	ac = an
	b3 = ao
aQ:
	o6 = m.G1
	if o6 == 0 {
		goto aR
	}
	aW = ia
	dq = ib
aS:
	o7 = m.G1
	if o7 == 0 {
		goto aT
	}
	dr = dq
aU:
	pa = m.G1
	if pa == 0 {
		goto aV
	}
	ds = aW
	b4 = dr
aW:
	pd = m.G1
	if base.B2i32(pd == 0)|base.B2i32(j == 14) != 0 {
		goto aX
	}
	dt = ds
aY:
	pg = m.G1
	if pg == 0 {
		goto aZ
	}
	ie = dt
a0:
	b5 = ie
	ig = b4
a1:
	pi = m.G1
	if pi == 0 {
		goto a2
	}
	ii = ig
a3:
	b6 = b5
	du = ii
k:
	pk = m.G1
	if pk == 0 {
		goto a4
	}
	ik = du
a5:
	il = b6
	im = ik
	bf = b2
	bg = b3
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pl = m.G1
	if pl == 0 {
		goto a7
	}
	e9 = il
	dv = im
a8:
	po = m.G1
	if po == 0 {
		goto a9
	}
	dw = e9
	dx = dv
ba:
	pr = m.G1
	if base.B2i32(pr == 0)|base.B2i32(j == 15) != 0 {
		goto bb
	}
	aX = dw
bc:
	pu = m.G1
	if pu == 0 {
		goto bd
	}
	io = dx
be:
	fb = aX
	fc = io
bf:
	pv = m.G1
	if pv == 0 {
		goto bg
	}
	b8 = fb
	ip = fc
bh:
	px = m.G1
	if px == 0 {
		goto bi
	}
	b9 = ip
	dy = bf
	bh = bg
bj:
	pA = m.G1
	if base.B2i32(pA == 0)|base.B2i32(j == 16) != 0 {
		goto bk
	}
	ca = dy
bl:
	pD = m.G1
	if ca != 0 {
		goto bm
	}
	iq = 1
bn:
	if iq == 0 {
		il = b8
		im = b9
		bf = ca
		bg = bh
		goto a6
	}
	pE = m.G1
	if pE == 0 {
		aK = b8
		at = b9
		au = ca
		av = ab
		aw = ac
		ax = H
		ay = bh
		az = I
		goto d
	}
	L = b8
	bi = b9
	ap = ca
	aq = ab
	ar = ac
	as = bh
e:
	pF = m.G1
	if pF == 0 {
		goto bo
	}
	cb = L
	cc = bi
	cd = ap
	ce = aq
	cf = ar
	cg = as
i:
	pH = m.G1
	if pH == 0 {
		goto bp
	}
	ir = cb
bq:
	dA = ir
	dB = cc
	dC = cd
	dD = ce
	dE = cf
	dF = cg
u:
	pJ = m.G1
	if base.B2i32(pJ == 0)|base.B2i32(j == 17) != 0 {
		goto br
	}
	is = dB
bs:
	ch = dA
	aY = is
	dG = dC
	ci = dD
	cj = dE
	ck = dF
l:
	pM = m.G1
	if pM == 0 {
		goto bt
	}
	iu = dG
bu:
	aK = ch
	at = aY
	au = iu
	av = ci
	aw = cj
	ax = H
	ay = ck
	az = I
d:
	pN = m.G1
	if pN == 0 {
		goto bv
	}
	iv = aK
	iw = at
	fd = au
	fe = av
	bj = aw
	bk = ax
	ff = ay
	bl = az
bw:
	pP = m.G1
	if pP == 0 {
		goto bx
	}
	fh = iv
	dK = iw
	dL = fd
	cm = fe
	dM = ff
by:
	p2 = m.G1
	if base.B2i32(p2 == 0)|base.B2i32(j == 18) != 0 {
		goto bz
	}
	dR = dK
bA:
	qN = m.G1
	if qN == 0 {
		goto bB
	}
	fw = fh
	fx = dR
	fy = dL
	fz = cm
	fA = bj
	fB = bk
	fC = dM
	fD = bl
v:
	qO = m.G1
	if qO == 0 {
		goto bC
	}
	iR = fw
	iS = fx
bD:
	bo = f
	bp = g
	bq = i
	dS = iR
	Y = iS
	ah = c
	iT = fy
	dT = fz
	br = d
	bs = j
	dU = fA
	bt = fB
	bu = fC
	ad = e
	bv = fD
	bw = h
bE:
	qP = m.G1
	if qP != 0 {
		goto bF
	}
	dV = dS & 255
bG:
	qQ = m.G1
	if qQ == 0 {
		goto bH
	}
	aZ = dS
	fE = dV
	bx = dT
bI:
	qS = m.G1
	if base.B2i32(qS == 0)|base.B2i32(bs == 19) != 0 {
		goto bJ
	}
bK:
	qU = m.G1
	if qU == 0 {
		goto bL
	}
	fF = fE
bM:
	qW = m.G1
	if base.B2i32(qW == 0)|base.B2i32(bs == 20) != 0 {
		goto bN
	}
bO:
	dX = aZ
	dY = fF
	dZ = bx
m:
	qY = m.G1
	if qY == 0 {
		goto bP
	}
	a0 = dX
	d1 = dY
	co = dZ
	cp = dU
bQ:
	q1 = m.G1
	if base.B2i32(q1 == 0)|base.B2i32(bs == 21) != 0 {
		goto bR
	}
	fG = d1
bS:
	q4 = m.G1
	if q4 == 0 {
		goto bT
	}
	a1 = bo
	a2 = bp
	aM = bq
	by = a0
	bz = Y
	a3 = ah
	bA = fG
	bB = co
	aB = br
	bC = bs
	bD = cp
	bE = bt
	bF = bu
	ai = ad
	bG = bv
	bH = bw
f:
	q6 = m.G1
	if q6 == 0 {
		goto bU
	}
	fH = bz
	fI = a3
bV:
	rc = m.G1
	if base.B2i32(rc == 0)|base.B2i32(bC == 22) != 0 {
		goto bW
	}
	i3 = fH
bX:
	N = i3
	O = ai
b:
	rf = m.G1
	if rf == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn - 60
	jo = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(jo)))
	jp = *(*int32)(unsafe.Add(a, uint32(J)))
	jq = *(*int32)(unsafe.Add(a, uint32(J)+8))
	jr = *(*int32)(unsafe.Add(a, uint32(J)+12))
	js = *(*int32)(unsafe.Add(a, uint32(J)+16))
	jt = *(*int32)(unsafe.Add(a, uint32(J)+20))
	ju = *(*int32)(unsafe.Add(a, uint32(J)+24))
	jv = *(*int32)(unsafe.Add(a, uint32(J)+28))
	jw = *(*int32)(unsafe.Add(a, uint32(J)+32))
	jx = *(*int32)(unsafe.Add(a, uint32(J)+36))
	jy = *(*int32)(unsafe.Add(a, uint32(J)+40))
	jz = *(*int32)(unsafe.Add(a, uint32(J)+44))
	jA = *(*int32)(unsafe.Add(a, uint32(J)+48))
	jB = *(*int32)(unsafe.Add(a, uint32(J)+52))
	jC = *(*int32)(unsafe.Add(a, uint32(J)+56))
	jD = *(*int32)(unsafe.Add(a, uint32(J)+4))
	Q = jp
	aC = jD
	cr = jq
	fJ = jr
	fK = js
	fL = jt
	fM = ju
	cs = jv
	fN = jw
	ct = jx
	cu = jy
	cv = jz
	fO = jA
	cw = jB
	cx = jC
	goto M
a:
	rg = m.G2
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	*(*int32)(unsafe.Add(a, uint32(rh))) = C
	ri = m.G2
	rj = m.G2
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	*(*int32)(unsafe.Add(a, uint32(ri))) = rk + 4
	rl = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(rl)))
	*(*int32)(unsafe.Add(a, uint32(K))) = n
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(K)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(K)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(K)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(K)+48)) = z
	*(*int32)(unsafe.Add(a, uint32(K)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(K)+56)) = B
	rm = m.G2
	rn = m.G2
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(rm))) = ro + 60
	m.StepsLeft = b
	return 0
N:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 4
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	cy = jK
	goto O
P:
	jM = m.G0
	fP = jM - 16
	m.G0 = fP
	d2 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(d2)+4)) = fQ
	jN = *(*int32)(unsafe.Add(a, uint32(d2)))
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	aj = fR
	bI = fQ
	F = d2
	bJ = base.B2i32(fR == 2)
	bK = jN
	aD = fP
	goto Q
R:
	if bJ != 0 {
		a1 = Q
		a2 = aC
		aM = cr
		by = aj
		bz = bI
		a3 = F
		bA = bJ
		bB = cs
		aB = bK
		bC = cy
		bD = ct
		bE = cu
		bF = cv
		ai = aD
		bG = cw
		bH = cx
		goto f
	}
	if aC == 0 {
		goto bZ
	}
	bL = bJ
b0:
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+35)))
	if jP&2 == 0 {
		goto w
	}
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+14)))
	if jQ != 0 {
		goto w
	}
	jR = int32(*(*uint16)(unsafe.Add(a, uint32(F)+24)))
	jS = jR & 65534
	*(*uint16)(unsafe.Add(a, uint32(F)+24)) = uint16(jS)
w:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(F)+24)))
	if aC == 0 {
		goto x
	}
	if aN&1 == 0 {
		goto x
	}
	N = 8
	O = aD
	goto b
bZ:
	fS = base.B2i32(aj == 1)
	if aj == 1 {
		a1 = Q
		a2 = aC
		aM = cr
		by = aj
		bz = bI
		a3 = F
		bA = fS
		bB = cs
		aB = bK
		bC = cy
		bD = ct
		bE = cu
		bF = cv
		ai = aD
		bG = cw
		bH = cx
		goto f
	}
	bL = fS
	goto b0
x:
	if aC != 0 {
		goto b1
	}
	if aN&128 == 0 {
		bM = aj
		bN = bL
		goto g
	}
y:
	jU = *(*int32)(unsafe.Add(a, uint32(F)+80))
	fU = aj
	fV = jU
	fW = bL
b2:
	jV = *(*int32)(unsafe.Add(a, uint32(fV)))
	if jV == 0 {
		bM = fU
		bN = fW
		goto g
	}
	N = 262
	O = aD
	goto b
g:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+9)))
	if jW == 0 {
		d8 = bM
		d9 = bN
		goto z
	}
	fX = 262
	if aN&64 != 0 {
		goto b3
	}
b4:
	cA = *(*int32)(unsafe.Add(a, uint32(F)+76))
	jY = base.B2i32(cA == 0)
	if cA == 0 {
		d8 = cA
		d9 = jY
		goto z
	}
	bO = cA
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bO)))
	jZ = base.B2i32(fY == Q)
	if fY == Q {
		d6 = jZ
		goto A
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	j0 = base.B2i32(fZ != 1)
	if fZ != 1 {
		d6 = j0
		goto A
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+8)))
	j1 = base.B2i32(f0 != 1)
	if f0 != 1 {
		N = fX
		O = aD
		goto b
	}
	d6 = j1
A:
	d7 = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	if d7 != 0 {
		bO = d7
		goto b5
	}
	d8 = d7
	d9 = d6
z:
	j2 = aN & 65519
	*(*uint16)(unsafe.Add(a, uint32(F)+24)) = uint16(j2)
	j3 = *(*int32)(unsafe.Add(a, uint32(F)+48))
	if j3 == 0 {
		goto b6
	}
b7:
	f1 = d8
	f2 = 0
	f3 = d9
	f4 = aN
	f5 = F + 36
	goto S
b8:
	cz = d3
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(cz)))
	fT = base.B2i32(d4 != Q)
	if d4 != Q {
		fU = cz
		fV = d4
		fW = fT
		goto b2
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	if d5 != 0 {
		cz = d5
		goto b9
	}
	bM = d5
	bN = fT
	goto g
b1:
	if aN&128 != 0 {
		goto y
	}
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(F)+20)))
	if jT == 2 {
		goto y
	}
	if aC < 2 {
		bM = aj
		bN = bL
		goto g
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(F)+76))
	if d3 != 0 {
		goto b8
	}
	bM = d3
	bN = bL
	goto g
b3:
	jX = *(*int32)(unsafe.Add(a, uint32(F)+80))
	if jX != Q {
		N = fX
		O = aD
		goto b
	}
	goto b4
b6:
	j4 = aN | 16
	*(*uint16)(unsafe.Add(a, uint32(F)+24)) = uint16(j4)
	goto b7
U:
	j6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cB = j6
	goto V
W:
	f7 = j7
	goto X
Y:
	cC = ea
	f8 = eb
	cD = cB
	aO = ec
	a4 = ed
	a5 = ee
	a6 = ef
	aE = eg
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j8 = m.G1
	if j8 == 0 {
		goto cb
	}
	cE = f8
cc:
	ka = m.G1
	f9 = 0
	if base.B2i32(ka == f9)|base.B2i32(j == f9) != 0 {
		goto cd
	}
	cF = cE
ce:
	kd = m.G1
	if kd == 0 {
		goto cf
	}
	bP = cC
	cG = cF
	bQ = cD
cg:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(j == 1) != 0 {
		goto ch
	}
	cH = cG
ci:
	ki = m.G1
	if ki == 0 {
		goto cj
	}
	k = bP
	cI = cH
	G = bQ
	ek = aO
	E = a4
	ak = a5
	D = a6
ck:
	kp = m.G1
	if kp == 0 {
		goto cl
	}
	R = cI
	cK = ek
	ae = aE
cm:
	kv = m.G1
	if kv == 0 {
		goto cn
	}
	cL = cK
co:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(j == 2) != 0 {
		goto cp
	}
	cR = cL
cq:
	lj = m.G1
	if lj == 0 {
		goto cr
	}
	cS = cR
cs:
	lk = m.G1
	if base.B2i32(lk == 0)|base.B2i32(j == 3) != 0 {
		goto ct
	}
cu:
	lS = m.G1
	if lS == 0 {
		eR = k
		hv = R
		eS = G
		eT = cS
		eU = ak
		eV = D
		eW = ae
		goto cv
	}
	cV = cS
n:
	lT = m.G1
	if lT == 0 {
		goto cw
	}
	a7 = cV
	aG = ak
	a8 = ae
cx:
	l4 = m.G1
	if l4 == 0 {
		goto cy
	}
	cW = R
	cX = G
	cY = D
cz:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(j == 4) != 0 {
		goto cA
	}
cB:
	l8 = m.G1
	if l8 == 0 {
		U = cW
		af = cX
		al = a7
		V = aG
		W = cY
		X = a8
		goto c
	}
	cZ = cW
	c0 = cX
	ew = cY
B:
	l9 = m.G1
	if l9 == 0 {
		goto cC
	}
	gT = cZ
	gU = ew
cD:
	gV = gT
	c1 = c0
	ex = a7
	a9 = aG
	ey = gU
	ez = a8
cE:
	mk = m.G1
	if mk == 0 {
		goto cF
	}
	g1 = gV
	g2 = c1
	eC = ex
	g3 = a9
	g4 = ey
	g5 = ez
cG:
	mo = m.G1
	if mo != 0 {
		goto cH
	}
	g6 = eC
cI:
	U = g6
	af = g2
	al = eC
	V = g3
	W = g4
	X = g5
c:
	mp = m.G1
	if mp == 0 {
		goto cJ
	}
	aP = k
	ba = al
cK:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(j == 5) != 0 {
		goto cL
	}
cM:
	mt = m.G1
	if mt == 0 {
		goto cN
	}
	bU = af
cO:
	mv = m.G1
	if bU != 0 {
		goto cP
	}
	g8 = 1
cQ:
	if g8 != 0 {
		goto cR
	}
cS:
	my = m.G1
	if my == 0 {
		goto cT
	}
	bb = aP
	eD = U
	bc = bU
	aQ = ba
	aR = V
	bd = W
	aS = X
cU:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(j == 7) != 0 {
		goto cV
	}
cW:
	m7 = m.G1
	if m7 == 0 {
		goto cX
	}
	eG = eD
cY:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(j == 8) != 0 {
		goto cZ
	}
c0:
	n7 = m.G1
	if n7 == 0 {
		goto c1
	}
	c8 = eG
c2:
	n9 = m.G1
	if base.B2i32(n9 == 0)|base.B2i32(j == 9) != 0 {
		goto c3
	}
	c9 = c8
c4:
	oc = m.G1
	if c9 != 0 {
		goto c5
	}
	hu = 1
c6:
	if hu == 0 {
		aK = bb
		at = c9
		au = bc
		av = aQ
		aw = E
		ax = aR
		ay = bd
		az = aS
		goto d
	}
	eR = bb
	hv = c9
	eS = bc
	eT = aQ
	eU = aR
	eV = bd
	eW = aS
cv:
	od = m.G1
	if od == 0 {
		goto c7
	}
	hy = hv
c8:
	hz = eR
	hA = hy
	hB = eS
	hC = eT
	hD = eU
	hE = eV
	hF = eW
c9:
	oe = m.G1
	if oe != 0 {
		goto da
	}
	hG = 0
db:
	bW = hz
	bX = hG
	hH = hB
	aT = hC
	ag = E
	H = hD
	T = hE
	I = hF
	goto Z
cb:
	j9 = *(*int32)(unsafe.Add(a, uint32(c)))
	cE = j9
	goto cc
cd:
	m.StepsLeft = b - 1
	kb = Fn1955(m, cE)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		n = f
		o = g
		p = i
		q = cC
		r = cE
		s = c
		t = cD
		u = aO
		v = d
		w = a4
		x = a5
		y = a6
		z = e
		A = aE
		B = h
		C = 0
		goto a
	}
	cF = kb
	goto ce
cf:
	if cF != 0 {
		aK = cC
		at = cF
		au = cD
		av = aO
		aw = a4
		ax = a5
		ay = a6
		az = aE
		goto d
	}
	ga = *(*int32)(unsafe.Add(a, uint32(c)))
	ke = *(*int32)(unsafe.Add(a, uint32(ga)+220))
	bP = ga
	cG = e + 12
	bQ = ke
	goto cg
ch:
	eh = 1
	m.StepsLeft = b - 1
	kg = m.T0[bQ].(func(*base.Module, int32, int32, int32, int32) int32)(m, bP, eh, cG, 0)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == eh {
		n = f
		o = g
		p = i
		q = bP
		r = cG
		s = c
		t = bQ
		u = aO
		v = d
		w = a4
		x = a5
		y = a6
		z = e
		A = aE
		B = h
		C = eh
		goto a
	}
	cH = kg
	goto ci
cj:
	if cH != 0 {
		aK = bP
		at = cH
		au = bQ
		av = aO
		aw = a4
		ax = a5
		ay = a6
		az = aE
		goto d
	}
	ei = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(ei)+8))
	kj = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if kj == 1 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+72)) = ei
	*(*int32)(unsafe.Add(a, uint32(aF)+52)) = c
	kl = 100
	*(*uint8)(unsafe.Add(a, uint32(aF)+9)) = uint8(kl)
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = 1
	gb = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	*(*int32)(unsafe.Add(a, uint32(aF)+56)) = gb
	bR = gb
dd:
	gc = *(*int32)(unsafe.Add(a, uint32(c)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+28))
	ge = *(*int32)(unsafe.Add(a, uint32(bR)+28))
	gf = 16711935
	gg = base.I32_rotr(ge&gf, int32(8)) | base.I32_rotr(ge, int32(24))&gf
	if gg != 0 {
		goto de
	}
	gh = aO
df:
	gi = gd
	gj = gh
dg:
	kn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(kn)+35)))
	k = bR
	cI = ko & 2
	G = gi
	ek = gj
	E = aF
	ak = gc
	D = gd
	goto ck
dc:
	kk = *(*int32)(unsafe.Add(a, uint32(aF)+56))
	bR = kk
	goto dd
de:
	ej = *(*int32)(unsafe.Add(a, uint32(bR)+92))
	km = *(*int32)(unsafe.Add(a, uint32(bR)+24))
	if ej == km {
		gi = gg
		gj = ej
		goto dg
	}
	gh = ej
	goto df
cl:
	if G != 0 {
		goto dh
	}
	gk = 1
di:
	if gk != 0 {
		goto dj
	}
	el = 26
	i4 = *(*int64)(unsafe.Add(a, uint32(k)))
	i5 = *(*int64)(unsafe.Add(a, uint32(k+8)))
	kr = base.B2i32(i4^7358993341780611411|(i5^14390908035101295) != 0)
	if i4^7358993341780611411|(i5^14390908035101295) != 0 {
		U = el
		af = G
		al = kr
		V = ak
		W = D
		X = aE
		goto c
	}
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	if 3 <= uint32(ks) {
		goto dk
	}
dl:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+19)))
	gl = base.B2i32(2 < uint32(cJ))
	if 2 < uint32(cJ) {
		U = el
		af = G
		al = cJ
		V = ak
		W = D
		X = gl
		goto c
	}
	R = el
	cK = base.B2i32(cJ != 2)
	ae = gl
	goto cm
dh:
	gk = cI
	goto di
dj:
	kq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gV = cI
	c1 = 0
	ex = ek
	a9 = kq
	ey = D
	ez = aE
	goto cE
dk:
	kt = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	ku = kt | 1
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(ku)
	goto dl
cn:
	if cK != 0 {
		cV = cK
		goto n
	}
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	gm = kw & 32
	if gm != 0 {
		cV = gm
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	cL = e + 12
	goto co
cp:
	em = 0
	ky = m.G1
	if ky == 2 {
		goto dm
	}
	cM = cL
	gn = em
	Z = ak
dn:
	kG = m.G1
	if kG == 2 {
		goto do
	}
	eo = em
dp:
	kN = m.G1
	if kN == 0 {
		goto dq
	}
	ep = gn
dr:
	kP = m.G1
	if kP == 0 {
		goto ds
	}
	bS = cM
	gs = em
	cN = ep
dt:
	kW = m.G1
	if kW == 0 {
		goto du
	}
	cO = cN
dv:
	kY = m.G1
	gt = 0
	if base.B2i32(kY == gt)|base.B2i32(eo == gt) != 0 {
		goto dw
	}
dx:
	k1 = m.G1
	if k1 == 0 {
		goto dy
	}
dz:
	gu = cO
dA:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(eo == 1) != 0 {
		goto dB
	}
	cP = bS
dC:
	k5 = m.G1
	if k5 == 0 {
		goto dD
	}
	cQ = cP
C:
	k7 = m.G1
	if k7 == 0 {
		goto dE
	}
	gx = cQ
dF:
	bT = gx
j:
	k8 = m.G1
	if k8 == 0 {
		es = bT
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	li = m.G1
	if li == 1 {
		n = f
		o = g
		p = i
		q = k
		r = R
		s = c
		t = G
		u = cL
		v = d
		w = E
		x = ak
		y = D
		z = e
		A = ae
		B = h
		C = 2
		goto a
	}
	cR = es
	goto cq
dm:
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB - 12
	kC = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(kC)))
	kD = *(*int32)(unsafe.Add(a, uint32(en)))
	kE = *(*int32)(unsafe.Add(a, uint32(en)+4))
	kF = *(*int32)(unsafe.Add(a, uint32(en)+8))
	cM = kE
	gn = kF
	Z = kD
	goto dn
D:
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(la))) = gz
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld + 4
	le = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(er))) = Z
	*(*int32)(unsafe.Add(a, uint32(er)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(er)+8)) = gy
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh + 12
	es = 0
	goto o
do:
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ - 4
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	eo = kM
	goto dp
dq:
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+12)))
	ep = kO
	goto dr
ds:
	if ep != 0 {
		cQ = cM
		goto C
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(Z)+232))
	if kQ != 0 {
		cQ = cM
		goto C
	}
	eq = 14
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+13)))
	if kR != 0 {
		bT = eq
		goto j
	}
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if kS == 0 {
		goto dG
	}
dH:
	gq = *(*int32)(unsafe.Add(a, uint32(Z)+68))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	bS = gq
	gs = base.B2i32(gr == 0)
	cN = gr
	goto dt
dG:
	kT = *(*int32)(unsafe.Add(a, uint32(Z)+64))
	gp = *(*int32)(unsafe.Add(a, uint32(kT)))
	kU = *(*int32)(unsafe.Add(a, uint32(gp)))
	if kU < 2 {
		bT = eq
		goto j
	}
	kV = *(*int32)(unsafe.Add(a, uint32(gp)+52))
	if kV == 0 {
		bT = eq
		goto j
	}
	goto dH
du:
	if gs != 0 {
		gu = cN
		goto dA
	}
	kX = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	cO = kX
	goto dv
dw:
	m.StepsLeft = b - 1
	kZ = m.T0[cO].(func(*base.Module, int32) int32)(m, bS)
	a = m.M
	b = m.StepsLeft
	k0 = m.G1
	if k0 == 1 {
		gy = cO
		gz = 0
		goto D
	}
	goto dx
dy:
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	goto dz
dB:
	m.StepsLeft = b - 1
	k3 = Fn1965(m, Z)
	a = m.M
	b = m.StepsLeft
	gv = 1
	k4 = m.G1
	if k4 == gv {
		gy = gu
		gz = gv
		goto D
	}
	cP = k3
	goto dC
dD:
	if cP != 0 {
		bT = cP
		goto j
	}
	gw = 0
	*(*uint8)(unsafe.Add(a, uint32(Z)+17)) = uint8(gw)
	k6 = 5
	*(*uint8)(unsafe.Add(a, uint32(Z)+5)) = uint8(k6)
	es = gw
	goto o
dE:
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 1
	gx = 0
	goto dF
cr:
	if cR != 0 {
		g1 = R
		g2 = G
		eC = cR
		g3 = ak
		g4 = D
		g5 = ae
		goto cG
	}
	et = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if et != 0 {
		cV = et
		goto n
	}
	cS = et
	goto cs
ct:
	gA = 0
	ll = m.G1
	if ll == 2 {
		goto dI
	}
	eu = E
	gC = gA
dJ:
	ls = m.G1
	if ls == 2 {
		goto dK
	}
	ev = gA
dL:
	lz = m.G1
	if lz == 0 {
		goto dM
	}
	cT = eu
	cU = gC
dN:
	lB = m.G1
	gE = 0
	if base.B2i32(lB == gE)|base.B2i32(ev == gE) != 0 {
		goto dO
	}
dP:
	lD = m.G1
	lE = m.G1
	if lE != 0 {
		goto dQ
	}
	lF = *(*int32)(unsafe.Add(a, uint32(cT)+228))
	rp = *(*int64)(unsafe.Add(a, uint32(lF)+16))
	gF = base.B2i32(rp != 0)
dR:
	if gF != 0 {
		goto dS
	}
	gG = 1
dT:
	if gG != 0 {
		goto dU
	}
E:
	lR = m.G1
	if lR == 1 {
		n = f
		o = g
		p = i
		q = k
		r = R
		s = c
		t = G
		u = cS
		v = d
		w = E
		x = ak
		y = D
		z = e
		A = ae
		B = h
		C = 3
		goto a
	}
	goto cu
dI:
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo - 8
	lp = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(lp)))
	lq = *(*int32)(unsafe.Add(a, uint32(gB)))
	lr = *(*int32)(unsafe.Add(a, uint32(gB)+4))
	eu = lq
	gC = lr
	goto dJ
F:
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = gI
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM + 4
	lN = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = cT
	*(*int32)(unsafe.Add(a, uint32(gJ)+4)) = cU
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ + 8
	goto E
dK:
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv - 4
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	ev = ly
	goto dL
dM:
	gD = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	lA = *(*int32)(unsafe.Add(a, uint32(gD)+20))
	cT = lA
	cU = gD
	goto dN
dO:
	m.StepsLeft = b - 1
	Fn1712(m, cU)
	a = m.M
	b = m.StepsLeft
	lC = m.G1
	if lC == 1 {
		gI = 0
		goto F
	}
	goto dP
dQ:
	gF = cU
	goto dR
dS:
	gG = lD
	goto dT
dU:
	lG = m.G1
	if base.B2i32(lG == 0)|base.B2i32(ev == 1) != 0 {
		goto dV
	}
dW:
	goto E
dV:
	m.StepsLeft = b - 1
	Fn1774(m, cT)
	a = m.M
	b = m.StepsLeft
	gH = 1
	lH = m.G1
	if lH == gH {
		gI = gH
		goto F
	}
	goto dW
cw:
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(k+23))))
	gK = lU ^ 32
	lV = int32(*(*uint16)(unsafe.Add(a, uint32(k)+21)))
	gL = gK | (lV ^ 8256)
	if gL != 0 {
		U = R
		af = G
		al = gL
		V = gK
		W = D
		X = ae
		goto c
	}
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	S = lW<<16 | lX<<8
	gM = S & (S - 1)
	if gM != 0 {
		U = R
		af = G
		al = S
		V = gM
		W = D
		X = ae
		goto c
	}
	lY = base.B2i32(65536 < uint32(S))
	if 65536 < uint32(S) {
		U = R
		af = G
		al = S
		V = lY
		W = D
		X = ae
		goto c
	}
	lZ = base.B2i32(uint32(S) < 257)
	if uint32(S) < 257 {
		U = R
		af = G
		al = S
		V = lZ
		W = D
		X = ae
		goto c
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(k)+20)))
	gO = S - gN
	l3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if l3 != S {
		bb = k
		eD = R
		bc = G
		aQ = S
		aR = gO
		bd = D
		aS = gN
		goto cU
	}
	a7 = S
	aG = gO
	a8 = base.B2i32(uint32(G) <= uint32(D))
	goto cx
cy:
	if a8 != 0 {
		cZ = R
		c0 = G
		ew = D
		goto B
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i6 = *(*int64)(unsafe.Add(a, uint32(l5)+32))
	gP = base.B2i32(i6&268435457 == 1)
	if i6&268435457 == 1 {
		cZ = R
		c0 = D
		ew = gP
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16945594
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 77570
	*(*int32)(unsafe.Add(a, uint32(e))) = 16837834
	cW = 11
	cX = D
	cY = gP
	goto cz
cA:
	m.StepsLeft = b - 1
	Fn1651(m, 11, 16912267, e)
	a = m.M
	b = m.StepsLeft
	l7 = m.G1
	if l7 == 1 {
		n = f
		o = g
		p = i
		q = k
		r = cW
		s = c
		t = cX
		u = a7
		v = d
		w = E
		x = aG
		y = cY
		z = e
		A = a8
		B = h
		C = 4
		goto a
	}
	goto cB
cC:
	ma = base.B2i32(uint32(aG) < 480)
	if uint32(aG) < 480 {
		U = cZ
		af = c0
		al = a7
		V = aG
		W = ma
		X = a8
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = a7
	mb = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	mc = mb | 2
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(mc)
	md = int32(*(*uint8)(unsafe.Add(a, uint32(k)+55)))
	me = int32(*(*uint8)(unsafe.Add(a, uint32(k)+54)))
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(k)+53)))
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(k)+52)))
	gQ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(base.B2i32(md|(me|(mf|mg)) != gQ))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(k)+67)))
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(k)+66)))
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(k)+65)))
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(k)+64)))
	gS = base.B2i32(gR|(mh|(mi|mj)) != gQ)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(gS)
	gT = gS
	gU = gR
	goto cD
cF:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	ml = a9 - 35
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(ml)
	gW = 255
	mm = base.I32_div_u_s(a9<<5-384, gW)
	gX = 23
	gY = mm - gX
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(gY)
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(gY)
	mn = base.I32_div_u_s(a9<<6-768, gW)
	gZ = mn - gX
	*(*uint16)(unsafe.Add(a, uint32(c)+26)) = uint16(gZ)
	eA = gZ & 65535
	g0 = 127
	if uint32(eA) < uint32(g0) {
		goto dX
	}
	eB = g0
dY:
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(eB)
	hz = eA
	hA = eB
	hB = c1
	hC = ex
	hD = a9
	hE = ey
	hF = ez
	goto c9
dX:
	eB = eA
	goto dY
cH:
	g6 = g1
	goto cI
cJ:
	g7 = *(*int32)(unsafe.Add(a, uint32(E)+72))
	mq = *(*int32)(unsafe.Add(a, uint32(g7)+20))
	aP = mq
	ba = g7
	goto cK
cL:
	m.StepsLeft = b - 1
	Fn1712(m, ba)
	a = m.M
	b = m.StepsLeft
	ms = m.G1
	if ms == 1 {
		n = f
		o = g
		p = i
		q = aP
		r = U
		s = c
		t = af
		u = ba
		v = d
		w = E
		x = V
		y = W
		z = e
		A = X
		B = h
		C = 5
		goto a
	}
	goto cM
cN:
	mu = *(*int32)(unsafe.Add(a, uint32(aP)+228))
	rq = *(*int64)(unsafe.Add(a, uint32(mu)+16))
	bU = base.B2i32(rq != 0)
	goto cO
cP:
	g8 = mv
	goto cQ
cR:
	mw = m.G1
	if base.B2i32(mw == 0)|base.B2i32(j == 6) != 0 {
		goto dZ
	}
d0:
	goto cS
dZ:
	m.StepsLeft = b - 1
	Fn1774(m, aP)
	a = m.M
	b = m.StepsLeft
	mx = m.G1
	if mx == 1 {
		n = f
		o = g
		p = i
		q = aP
		r = U
		s = c
		t = bU
		u = ba
		v = d
		w = E
		x = V
		y = W
		z = e
		A = X
		B = h
		C = 6
		goto a
	}
	goto d0
cT:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	aK = aP
	at = U
	au = bU
	av = ba
	aw = E
	ax = V
	ay = W
	az = X
	goto d
cV:
	g9 = 0
	mA = m.G1
	if mA == 2 {
		goto d1
	}
	eE = E
	hb = g9
d2:
	mH = m.G1
	if mH == 2 {
		goto d3
	}
	eF = g9
d4:
	mO = m.G1
	if mO == 0 {
		goto d5
	}
	c2 = eE
	c3 = hb
d6:
	mQ = m.G1
	hd = 0
	if base.B2i32(mQ == hd)|base.B2i32(eF == hd) != 0 {
		goto d7
	}
d8:
	mS = m.G1
	mT = m.G1
	if mT != 0 {
		goto d9
	}
	mU = *(*int32)(unsafe.Add(a, uint32(c2)+228))
	rr = *(*int64)(unsafe.Add(a, uint32(mU)+16))
	he = base.B2i32(rr != 0)
ea:
	if he != 0 {
		goto eb
	}
	hf = 1
ec:
	if hf != 0 {
		goto ed
	}
G:
	m6 = m.G1
	if m6 == 1 {
		n = f
		o = g
		p = i
		q = bb
		r = eD
		s = c
		t = bc
		u = aQ
		v = d
		w = E
		x = aR
		y = bd
		z = e
		A = aS
		B = h
		C = 7
		goto a
	}
	goto cW
d1:
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD - 8
	mE = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(mE)))
	mF = *(*int32)(unsafe.Add(a, uint32(ha)))
	mG = *(*int32)(unsafe.Add(a, uint32(ha)+4))
	eE = mF
	hb = mG
	goto d2
H:
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = hh
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 + 4
	m2 = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = c2
	*(*int32)(unsafe.Add(a, uint32(hi)+4)) = c3
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 + 8
	goto G
d3:
	mI = m.G2
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = mK - 4
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	eF = mN
	goto d4
d5:
	hc = *(*int32)(unsafe.Add(a, uint32(eE)+72))
	mP = *(*int32)(unsafe.Add(a, uint32(hc)+20))
	c2 = mP
	c3 = hc
	goto d6
d7:
	m.StepsLeft = b - 1
	Fn1712(m, c3)
	a = m.M
	b = m.StepsLeft
	mR = m.G1
	if mR == 1 {
		hh = 0
		goto H
	}
	goto d8
d9:
	he = c3
	goto ea
eb:
	hf = mS
	goto ec
ed:
	mV = m.G1
	if base.B2i32(mV == 0)|base.B2i32(eF == 1) != 0 {
		goto ee
	}
ef:
	goto G
ee:
	m.StepsLeft = b - 1
	Fn1774(m, c2)
	a = m.M
	b = m.StepsLeft
	hg = 1
	mW = m.G1
	if mW == hg {
		hh = hg
		goto H
	}
	goto ef
cX:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aQ
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aR
	m8 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	hj = m8 | 2
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(hj)
	eG = hj
	goto cY
cZ:
	eH = 0
	na = m.G1
	if na == 2 {
		goto eg
	}
	hk = eH
	hl = eH
	bV = c
eh:
	ni = m.G1
	if ni == 2 {
		goto ei
	}
	c4 = eH
ej:
	np = m.G1
	if np == 0 {
		goto ek
	}
	eK = hk
	aH = hl
el:
	nr = m.G1
	if nr == 0 {
		goto em
	}
	c5 = eK
en:
	nB = m.G1
	hp = 0
	if base.B2i32(nB == hp)|base.B2i32(c4 == hp) != 0 {
		goto eo
	}
	eL = c5
ep:
	nE = m.G1
	if nE == 0 {
		goto eq
	}
	c6 = eL
er:
	nI = m.G1
	if nI == 0 {
		goto es
	}
	c7 = c6
et:
	nK = m.G1
	if base.B2i32(nK == 0)|base.B2i32(c4 == 1) != 0 {
		goto eu
	}
	eM = c7
ev:
	nN = m.G1
	if nN == 0 {
		goto ew
	}
	hs = eM
ex:
	ht = hs
ey:
	nS = m.G1
	if nS == 0 {
		goto ez
	}
	eN = ht
eA:
	nU = m.G1
	if base.B2i32(nU == 0)|base.B2i32(c4 == 2) != 0 {
		goto eB
	}
I:
	nW = m.G1
	if nW == 0 {
		goto eC
	}
p:
	n6 = m.G1
	if n6 == 1 {
		n = f
		o = g
		p = i
		q = bb
		r = eG
		s = c
		t = bc
		u = aQ
		v = d
		w = E
		x = aR
		y = bd
		z = e
		A = aS
		B = h
		C = 8
		goto a
	}
	goto c0
eg:
	nb = m.G2
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nb))) = nd - 12
	ne = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(ne)))
	nf = *(*int32)(unsafe.Add(a, uint32(eI)))
	ng = *(*int32)(unsafe.Add(a, uint32(eI)+8))
	nh = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	hk = nh
	hl = ng
	bV = nf
	goto eh
q:
	nX = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(nY))) = eP
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 + 4
	n2 = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = bV
	*(*int32)(unsafe.Add(a, uint32(eQ)+4)) = eO
	*(*int32)(unsafe.Add(a, uint32(eQ)+8)) = aH
	n3 = m.G2
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n5 + 12
	goto p
ei:
	nj = m.G2
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = nl - 4
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	c4 = no
	goto ej
ek:
	hm = *(*int32)(unsafe.Add(a, uint32(bV)+84))
	if hm == 0 {
		goto p
	}
	eJ = hm - 4
	*(*int32)(unsafe.Add(a, uint32(bV)+84)) = eJ
	nq = *(*int32)(unsafe.Add(a, _consts[34]))
	eK = base.B2i32(uint32(eJ) < uint32(nq))
	aH = eJ
	goto el
em:
	if eK != 0 {
		goto eD
	}
	ns = *(*int32)(unsafe.Add(a, _consts[35]))
	if !(uint32(ns) <= uint32(aH)) {
		nt = 18706008
		nu = *(*int32)(unsafe.Add(a, _consts[36]))
		*(*int32)(unsafe.Add(a, uint32(aH))) = nu
		*(*int32)(unsafe.Add(a, _consts[36])) = aH
		nv = 18705644
		nw = *(*int32)(unsafe.Add(a, _consts[37]))
		hn = 1
		*(*int32)(unsafe.Add(a, _consts[37])) = nw - hn
		nx = 18706012
		ny = *(*int32)(unsafe.Add(a, _consts[38]))
		ho = ny + hn
		*(*int32)(unsafe.Add(a, _consts[38])) = ho
		nz = *(*int32)(unsafe.Add(a, _consts[39]))
		*(*int32)(unsafe.Add(a, _consts[40])) = base.B2i32(ho < nz)
		goto I
	}
eD:
	nA = *(*int32)(unsafe.Add(a, _consts[41]))
	c5 = nA
	goto en
eo:
	m.StepsLeft = b - 1
	nC = m.T0[c5].(func(*base.Module, int32) int32)(m, aH)
	a = m.M
	b = m.StepsLeft
	nD = m.G1
	if nD == 1 {
		eO = c5
		eP = 0
		goto q
	}
	eL = nC
	goto ep
eq:
	nF = 18705648
	nG = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, _consts[42])) = nG - eL
	nH = *(*int32)(unsafe.Add(a, _consts[43]))
	c6 = base.B2i32(nH == 0)
	goto er
es:
	if c6 != 0 {
		ht = c6
		goto ey
	}
	nJ = *(*int32)(unsafe.Add(a, _consts[41]))
	c7 = nJ
	goto et
eu:
	m.StepsLeft = b - 1
	nL = m.T0[c7].(func(*base.Module, int32) int32)(m, aH)
	a = m.M
	b = m.StepsLeft
	hq = 1
	nM = m.G1
	if nM == hq {
		eO = c7
		eP = hq
		goto q
	}
	eM = nL
	goto ev
ew:
	nO = 18705640
	nP = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = nP - eM
	nQ = 18705676
	nR = *(*int32)(unsafe.Add(a, _consts[45]))
	hr = nR - 1
	*(*int32)(unsafe.Add(a, _consts[45])) = hr
	hs = hr
	goto ex
ez:
	nT = *(*int32)(unsafe.Add(a, _consts[46]))
	eN = nT
	goto eA
eB:
	m.StepsLeft = b - 1
	m.T0[eN].(func(*base.Module, int32))(m, aH)
	a = m.M
	b = m.StepsLeft
	nV = m.G1
	if nV == 1 {
		eO = eN
		eP = 2
		goto q
	}
	goto I
eC:
	*(*int32)(unsafe.Add(a, uint32(bV)+84)) = 0
	goto p
c1:
	n8 = *(*int32)(unsafe.Add(a, uint32(c)))
	c8 = n8
	goto c2
c3:
	m.StepsLeft = b - 1
	oa = Fn1908(m, c8, h, aS)
	a = m.M
	b = m.StepsLeft
	ob = m.G1
	if ob == 1 {
		n = f
		o = g
		p = i
		q = bb
		r = c8
		s = c
		t = bc
		u = aQ
		v = d
		w = E
		x = aR
		y = bd
		z = e
		A = aS
		B = h
		C = 9
		goto a
	}
	c9 = oa
	goto c4
c5:
	hu = oc
	goto c6
c7:
	hw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hx = base.B2i32(hw == 0)
	if hw == 0 {
		cC = eR
		f8 = hx
		cD = eS
		aO = eT
		a4 = E
		a5 = eU
		a6 = eV
		aE = eW
		goto ca
	}
	hy = hx
	goto c8
da:
	hG = hA
	goto db
aa:
	bY = hH
	goto ab
ac:
	if bY != 0 {
		ch = bW
		aY = bX
		dG = bY
		ci = aT
		cj = ag
		ck = T
		goto l
	}
	if bX != 0 {
		ch = bW
		aY = bX
		dG = bY
		ci = aT
		cj = ag
		ck = T
		goto l
	}
	hI = 8
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	eX = oh & 1
	if eX != 0 {
		aK = bW
		at = hI
		au = eX
		av = aT
		aw = ag
		ax = H
		ay = T
		az = I
		goto d
	}
	oi = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aI = oi
	am = hI
	eY = eX
	goto ad
ae:
	if aI != 0 {
		L = aI
		bi = am
		ap = eY
		aq = aT
		ar = ag
		as = T
		goto e
	}
	eZ = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(eZ)
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	ok = base.B2i32(hJ != eZ)
	if hJ != eZ {
		dA = aI
		dB = am
		dC = ok
		dD = aT
		dE = ag
		dF = T
		goto u
	}
	hK = *(*int32)(unsafe.Add(a, uint32(d)+232))
	da = base.B2i32(hK == 0)
	aa = hK
	goto af
ag:
	if da != 0 {
		ia = aI
		ib = am
		b2 = da
		ab = aa
		ac = ag
		b3 = T
		goto aQ
	}
	om = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	db = base.B2i32(om == 0)
	goto ah
ai:
	if db != 0 {
		b0 = aI
		e4 = db
		l = aa
		an = ag
		ao = T
		goto t
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+43)))
	if hL != 0 {
		b0 = aI
		e4 = hL
		l = aa
		an = ag
		ao = T
		goto t
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	dc = aa + 43
	e0 = base.B2i32(uint32(hM) < 4)
	aU = hM
	goto aj
ak:
	if e0 == 0 {
		goto eE
	}
eF:
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	hN = 0
	hO = base.B2i32(oq == hN)
	if hO == hN {
		goto eG
	}
	hP = *(*int32)(unsafe.Add(a, uint32(d)+64))
	os = *(*int32)(unsafe.Add(a, uint32(hP)))
	ot = *(*int32)(unsafe.Add(a, uint32(os)+28))
	dd = hP
	bZ = ot
	goto al
eE:
	op = base.B2i32(aU != 5)
	if aU != 5 {
		dg = dc
		e2 = op
		be = aa
		goto s
	}
	goto eF
eG:
	or = 4
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(or)
	dg = dc
	e2 = hO
	be = aa
	goto s
am:
	m.StepsLeft = b - 1
	ov = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, dd, 4)
	a = m.M
	b = m.StepsLeft
	ow = m.G1
	if ow == 1 {
		n = f
		o = g
		p = i
		q = dd
		r = am
		s = c
		t = bZ
		u = aa
		v = d
		w = aU
		x = H
		y = T
		z = e
		A = I
		B = h
		C = 10
		goto a
	}
	de = ov
	goto an
ao:
	if de != 0 {
		L = de
		bi = am
		ap = bZ
		aq = aa
		ar = aU
		as = T
		goto e
	}
	oy = 4
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(oy)
	df = *(*int32)(unsafe.Add(a, uint32(d)+232))
	hQ = df + 43
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(df)+43)))
	if e1 != 0 {
		e3 = hQ
		hY = e1
		hZ = df
		h0 = aU
		h1 = T
		goto aw
	}
	hR = hQ
	hS = e1
	hT = df
	goto ap
aq:
	hU = *(*int32)(unsafe.Add(a, uint32(be)+4))
	oA = *(*int32)(unsafe.Add(a, uint32(hU)))
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+56))
	oC = int32(*(*int16)(unsafe.Add(a, uint32(be)+40)))
	dh = oC + 3
	di = hU
	dj = oB
	goto ar
as:
	hV = 1
	m.StepsLeft = b - 1
	oE = m.T0[dj].(func(*base.Module, int32, int32, int32, int32) int32)(m, di, dh, hV, 5)
	a = m.M
	b = m.StepsLeft
	oF = m.G1
	if oF == hV {
		n = f
		o = g
		p = i
		q = dg
		r = am
		s = c
		t = dh
		u = be
		v = d
		w = di
		x = H
		y = dj
		z = e
		A = I
		B = h
		C = 11
		goto a
	}
	hW = oE
	goto at
au:
	oH = *(*int32)(unsafe.Add(a, uint32(d)+232))
	hX = oH
	goto av
ax:
	oJ = 1
	*(*uint8)(unsafe.Add(a, uint32(e3))) = uint8(oJ)
	goto ay
az:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+46)))
	if e5 != 0 {
		aK = b0
		at = am
		au = e5
		av = l
		aw = an
		ax = H
		ay = ao
		az = I
		goto d
	}
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(l)+43)))
	dk = oL
	aV = e5
	goto aA
aB:
	if dk != 0 {
		h5 = b0
		h6 = dk
		goto aH
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	oN = *(*int32)(unsafe.Add(a, uint32(h2)))
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+56))
	dl = h2
	b1 = oO
	goto aC
aD:
	h3 = 1
	m.StepsLeft = b - 1
	oQ = m.T0[b1].(func(*base.Module, int32, int32, int32, int32) int32)(m, dl, 0, h3, 10)
	a = m.M
	b = m.StepsLeft
	oR = m.G1
	if oR == h3 {
		n = f
		o = g
		p = i
		q = dl
		r = b1
		s = c
		t = aV
		u = l
		v = d
		w = an
		x = H
		y = ao
		z = e
		A = I
		B = h
		C = 12
		goto a
	}
	dm = oQ
	goto aE
aF:
	h4 = oS
	goto aG
aI:
	oU = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+44)) = uint8(oU)
	i7 = *(*int64)(unsafe.Add(a, uint32(l)+52))
	oV = *(*int32)(unsafe.Add(a, uint32(l)+32))
	aJ = *(*int32)(unsafe.Add(a, uint32(oV)))
	i8 = *(*int64)(unsafe.Add(a, uint32(aJ)))
	i9 = *(*int64)(unsafe.Add(a, uint32(l+60)))
	ja = *(*int64)(unsafe.Add(a, uint32(aJ+8)))
	jb = *(*int64)(unsafe.Add(a, uint32(l+68)))
	jc = *(*int64)(unsafe.Add(a, uint32(aJ+16)))
	jd = *(*int64)(unsafe.Add(a, uint32(l+76)))
	je = *(*int64)(unsafe.Add(a, uint32(aJ+24)))
	jf = *(*int64)(unsafe.Add(a, uint32(l+84)))
	jg = *(*int64)(unsafe.Add(a, uint32(aJ+32)))
	jh = *(*int64)(unsafe.Add(a, uint32(l+92)))
	ji = *(*int64)(unsafe.Add(a, uint32(aJ+40)))
	oW = base.B2i32(i7^i8|(i9^ja)|(jb^jc|(jd^je))|(jf^jg|(jh^ji)) == 0)
	if i7^i8|(i9^ja)|(jb^jc|(jd^je))|(jf^jg|(jh^ji)) == 0 {
		cb = aJ
		cc = oW
		cd = aV
		ce = l
		cf = an
		cg = ao
		goto i
	}
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(l)+43)))
	e6 = aJ
	dn = oX
	goto aJ
aK:
	if dn != 0 {
		e7 = e6
		e8 = dn
		goto aO
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	oZ = *(*int32)(unsafe.Add(a, uint32(h7)))
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+56))
	do = h7
	dp = o0
	goto aL
aM:
	h8 = 1
	m.StepsLeft = b - 1
	o2 = m.T0[dp].(func(*base.Module, int32, int32, int32, int32) int32)(m, do, 0, h8, 9)
	a = m.M
	b = m.StepsLeft
	o3 = m.G1
	if o3 == h8 {
		n = f
		o = g
		p = i
		q = do
		r = dp
		s = c
		t = aV
		u = l
		v = d
		w = an
		x = H
		y = ao
		z = e
		A = I
		B = h
		C = 13
		goto a
	}
	h9 = o2
	goto aN
aP:
	o5 = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+44)) = uint8(o5)
	fw = e7
	fx = e8
	fy = aV
	fz = l
	fA = an
	fB = H
	fC = ao
	fD = I
	goto v
aR:
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	aW = ic
	dq = base.B2i32(5 < uint32(ic))
	goto aS
aT:
	if dq != 0 {
		b6 = aW
		du = dq
		goto k
	}
	o8 = base.B2i32(int32(1)<<(uint(aW)%32)&35 == 0)
	if int32(1)<<(uint(aW)%32)&35 == 0 {
		b6 = aW
		du = o8
		goto k
	}
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	dr = o9
	goto aU
aV:
	if dr != 0 {
		b5 = aW
		ig = dr
		goto a1
	}
	id = *(*int32)(unsafe.Add(a, uint32(d)+64))
	pb = *(*int32)(unsafe.Add(a, uint32(id)))
	pc = *(*int32)(unsafe.Add(a, uint32(pb)+28))
	ds = id
	b4 = pc
	goto aW
aX:
	m.StepsLeft = b - 1
	pe = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, ds, 2)
	a = m.M
	b = m.StepsLeft
	pf = m.G1
	if pf == 1 {
		n = f
		o = g
		p = i
		q = ds
		r = b4
		s = c
		t = b2
		u = ab
		v = d
		w = ac
		x = H
		y = b3
		z = e
		A = I
		B = h
		C = 14
		goto a
	}
	dt = pe
	goto aY
aZ:
	if dt != 0 {
		L = dt
		bi = b4
		ap = b2
		aq = ab
		ar = ac
		as = b3
		goto e
	}
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	ie = ph
	goto a0
a2:
	ih = base.B2i32(b5&255 == 5)
	if b5&255 == 5 {
		b6 = b5
		du = ih
		goto k
	}
	pj = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(pj)
	ii = ih
	goto a3
a4:
	ij = base.B2i32(g < 2)
	if g < 2 {
		cb = b6
		cc = ij
		cd = b2
		ce = ab
		cf = ac
		cg = b3
		goto i
	}
	ik = ij
	goto a5
a7:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if 4 <= uint32(b7) {
		goto eH
	}
eI:
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	e9 = b7
	dv = pn
	goto a8
eH:
	pm = base.B2i32(b7 != 5)
	if b7 != 5 {
		cb = b7
		cc = pm
		cd = bf
		ce = ab
		cf = ac
		cg = bg
		goto i
	}
	goto eI
a9:
	if dv != 0 {
		fb = e9
		fc = dv
		goto bf
	}
	in = *(*int32)(unsafe.Add(a, uint32(d)+64))
	pp = *(*int32)(unsafe.Add(a, uint32(in)))
	pq = *(*int32)(unsafe.Add(a, uint32(pp)+28))
	dw = in
	dx = pq
	goto ba
bb:
	m.StepsLeft = b - 1
	ps = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, dw, 4)
	a = m.M
	b = m.StepsLeft
	pt = m.G1
	if pt == 1 {
		n = f
		o = g
		p = i
		q = dw
		r = dx
		s = c
		t = bf
		u = ab
		v = d
		w = ac
		x = H
		y = bg
		z = e
		A = I
		B = h
		C = 15
		goto a
	}
	aX = ps
	goto bc
bd:
	fa = base.B2i32(aX == 5)
	if aX == 5 {
		b8 = aX
		ip = fa
		goto bh
	}
	if aX != 0 {
		L = aX
		bi = fa
		ap = bf
		aq = ab
		ar = ac
		as = bg
		goto e
	}
	io = fa
	goto be
bg:
	pw = 4
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(pw)
	cb = fb
	cc = fc
	cd = bf
	ce = ab
	cf = ac
	cg = bg
	goto i
bi:
	py = *(*int32)(unsafe.Add(a, uint32(d)+196))
	pz = *(*int32)(unsafe.Add(a, uint32(d)+192))
	b9 = 5
	dy = py
	bh = pz
	goto bj
bk:
	m.StepsLeft = b - 1
	pB = m.T0[bh].(func(*base.Module, int32) int32)(m, dy)
	a = m.M
	b = m.StepsLeft
	pC = m.G1
	if pC == 1 {
		n = f
		o = g
		p = i
		q = b8
		r = b9
		s = c
		t = dy
		u = ab
		v = d
		w = ac
		x = H
		y = bh
		z = e
		A = I
		B = h
		C = 16
		goto a
	}
	ca = pB
	goto bl
bm:
	iq = pD
	goto bn
bo:
	pG = base.B2i32(L == 517)
	if L == 517 {
		fw = L
		fx = pG
		fy = ap
		fz = aq
		fA = ar
		fB = H
		fC = as
		fD = I
		goto v
	}
	if L != 0 {
		ch = L
		aY = L
		dG = ap
		ci = aq
		cj = ar
		ck = as
		goto l
	}
	dA = L
	dB = L
	dC = ap
	dD = aq
	dE = ar
	dF = as
	goto u
bp:
	pI = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(pI)
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = dz
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = dz
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = dz
	ir = dz
	goto bq
br:
	m.StepsLeft = b - 1
	pK = Fn1742(m, c)
	a = m.M
	b = m.StepsLeft
	pL = m.G1
	if pL == 1 {
		n = f
		o = g
		p = i
		q = dA
		r = dB
		s = c
		t = dC
		u = dD
		v = d
		w = dE
		x = H
		y = dF
		z = e
		A = I
		B = h
		C = 17
		goto a
	}
	is = pK
	goto bs
bt:
	it = base.B2i32(aY == 0)
	if aY == 0 {
		iv = ch
		iw = aY
		fd = it
		fe = ci
		bj = cj
		bk = H
		ff = ck
		bl = I
		goto bw
	}
	iu = it
	goto bu
bv:
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	bo = f
	bp = g
	bq = i
	dS = pO
	Y = at
	ah = c
	iT = au
	dT = av
	br = d
	bs = j
	dU = aw
	bt = ax
	bu = ay
	ad = e
	bv = az
	bw = h
	goto bE
bx:
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if pQ != 0 {
		goto J
	}
	pR = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = pR + 1
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if pS == 0 {
		goto J
	}
	pT = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+40)) = uint8(pT)
	pU = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = f + 32
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = pU
J:
	if g != 0 {
		goto eJ
	}
	cl = 1
eK:
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(cl)
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if uint32(pV) < uint32(cl) {
		goto eL
	}
eM:
	pW = base.B2i32(g == 0)
	if g == 0 {
		a1 = f
		a2 = g
		aM = i
		by = cl
		bz = pW
		a3 = c
		bA = fd
		bB = fe
		aB = d
		bC = j
		bD = bj
		bE = bk
		bF = ff
		ai = e
		bG = bl
		bH = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = f
	pX = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if 1 < g {
		goto eN
	}
	ix = 0
eO:
	pY = pX&65471 | ix
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(pY)
	dH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	pZ = *(*int32)(unsafe.Add(a, uint32(dH)+56))
	dI = *(*int32)(unsafe.Add(a, uint32(pZ)+28))
	iy = 16711935
	fg = base.I32_rotr(dI, int32(24)) & iy
	dJ = base.I32_rotr(dI&iy, int32(8)) | fg
	iz = *(*int32)(unsafe.Add(a, uint32(c)+48))
	p0 = base.B2i32(dJ == iz)
	if dJ == iz {
		a1 = f
		a2 = g
		aM = i
		by = dI
		bz = p0
		a3 = c
		bA = dJ
		bB = dH
		aB = d
		bC = j
		bD = bj
		bE = bk
		bF = fg
		ai = e
		bG = bl
		bH = h
		goto f
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	fh = dI
	dK = p1
	dL = dJ
	cm = dH
	dM = fg
	goto by
eJ:
	cl = 2
	goto eK
eL:
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(cl)
	goto eM
eN:
	ix = 64
	goto eO
bz:
	fi = 0
	p3 = m.G1
	if p3 == 2 {
		goto eP
	}
	aA = dK
	iA = fi
	iB = fi
eQ:
	qb = m.G1
	if qb == 2 {
		goto eR
	}
	dN = fi
eS:
	qi = m.G1
	if qi == 0 {
		goto eT
	}
	dO = iA
	bm = iB
eU:
	ql = m.G1
	if ql == 0 {
		goto eV
	}
	fk = dO
	fl = bm
eW:
	qm = m.G1
	iG = 0
	if base.B2i32(qm == iG)|base.B2i32(dN == iG) != 0 {
		goto eX
	}
	fm = aA
eY:
	qp = m.G1
	if qp == 0 {
		goto eZ
	}
	bn = fm
	fn = fk
	aL = fl
K:
	qq = m.G1
	if qq == 0 {
		goto e0
	}
	dP = fn
e1:
	qs = m.G1
	qt = m.G1
	if qt != 0 {
		goto e2
	}
	if dP != 0 {
		iM = dP
		goto e3
	}
	iH = *(*int32)(unsafe.Add(a, uint32(aL)+156))
	qu = *(*int32)(unsafe.Add(a, uint32(aL)+168))
	dQ = iH
	iI = base.B2i32(uint32(iH) <= uint32(qu))
e4:
	if iI != 0 {
		goto e5
	}
	iJ = 1
e6:
	if iJ != 0 {
		goto e7
	}
	fp = bn
e8:
	qz = m.G1
	if base.B2i32(qz == 0)|base.B2i32(dN == 2) != 0 {
		goto e9
	}
	iL = dQ
fa:
	iM = iL
e3:
	qC = m.G1
	if qC == 0 {
		goto fb
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	qM = m.G1
	if qM == 1 {
		n = f
		o = g
		p = i
		q = fh
		r = dK
		s = c
		t = dL
		u = cm
		v = d
		w = bj
		x = bk
		y = dM
		z = e
		A = bl
		B = h
		C = 18
		goto a
	}
	dR = cn
	goto bA
eP:
	p4 = m.G2
	p5 = m.G2
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = p6 - 12
	p7 = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(p7)))
	p8 = *(*int32)(unsafe.Add(a, uint32(fj)))
	p9 = *(*int32)(unsafe.Add(a, uint32(fj)+8))
	qa = *(*int32)(unsafe.Add(a, uint32(fj)+4))
	aA = p8
	iA = qa
	iB = p9
	goto eQ
r:
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qE))) = ft
	qF = m.G2
	qG = m.G2
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	*(*int32)(unsafe.Add(a, uint32(qF))) = qH + 4
	qI = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(qI)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fq
	*(*int32)(unsafe.Add(a, uint32(fu)+4)) = fr
	*(*int32)(unsafe.Add(a, uint32(fu)+8)) = fs
	qJ = m.G2
	qK = m.G2
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(qJ))) = qL + 12
	cn = 0
	goto h
eR:
	qc = m.G2
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = qe - 4
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	dN = qh
	goto eS
eT:
	qj = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+28)))
	dO = base.B2i32(qk&4 == 0)
	bm = qj
	goto eU
eV:
	if dO != 0 {
		bn = aA
		fn = dO
		aL = bm
		goto K
	}
	iC = *(*int32)(unsafe.Add(a, uint32(bm)+28))
	iD = *(*int32)(unsafe.Add(a, uint32(aA)+24))
	iE = base.B2i32(uint32(iC) < uint32(iD))
	if uint32(iC) < uint32(iD) {
		bn = aA
		fn = iE
		aL = bm
		goto K
	}
	iF = *(*int32)(unsafe.Add(a, uint32(bm)+104))
	if iF != 0 {
		fk = iE
		fl = iF
		goto eW
	}
	cn = 0
	goto h
eX:
	m.StepsLeft = b - 1
	qn = Fn1746(m, aA)
	a = m.M
	b = m.StepsLeft
	qo = m.G1
	if qo == 1 {
		fq = aA
		fr = fk
		fs = fl
		ft = 0
		goto r
	}
	fm = qn
	goto eY
eZ:
	cn = fm
	goto h
e0:
	qr = *(*int32)(unsafe.Add(a, uint32(aL)+44))
	dP = qr
	goto e1
e2:
	dQ = dP
	iI = aL
	goto e4
e5:
	iJ = qs
	goto e6
e7:
	qv = m.G1
	if base.B2i32(qv == 0)|base.B2i32(dN == 1) != 0 {
		goto fc
	}
	fo = bn
fd:
	qy = m.G1
	if qy == 0 {
		goto fe
	}
	fp = fo
	goto e8
fc:
	m.StepsLeft = b - 1
	qw = Fn1747(m, bn)
	a = m.M
	b = m.StepsLeft
	iK = 1
	qx = m.G1
	if qx == iK {
		fq = bn
		fr = dQ
		fs = aL
		ft = iK
		goto r
	}
	fo = qw
	goto fd
fe:
	cn = fo
	goto h
e9:
	m.StepsLeft = b - 1
	qA = Fn1748(m, fp)
	a = m.M
	b = m.StepsLeft
	qB = m.G1
	if qB == 1 {
		fq = fp
		fr = dQ
		fs = aL
		ft = 2
		goto r
	}
	iL = qA
	goto fa
fb:
	cn = iM
	goto h
bB:
	if dR != 0 {
		N = dR
		O = e
		goto b
	}
	iN = *(*int32)(unsafe.Add(a, uint32(cm)+56))
	fv = *(*int32)(unsafe.Add(a, uint32(c)+48))
	iO = 16711935
	*(*int32)(unsafe.Add(a, uint32(iN)+28)) = base.I32_rotr(fv&iO, int32(8)) | base.I32_rotr(fv, int32(24))&iO
	a1 = f
	a2 = g
	aM = i
	by = fv
	bz = iN
	a3 = c
	bA = dL
	bB = cm
	aB = d
	bC = j
	bD = bj
	bE = bk
	bF = dM
	ai = e
	bG = bl
	bH = h
	goto f
bC:
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if iP != 0 {
		goto ff
	}
	iQ = 5
fg:
	iR = iP
	iS = iQ
	goto bD
ff:
	iQ = 517
	goto fg
bF:
	dV = iT
	goto bG
bH:
	if dV != 0 {
		dX = dS
		dY = dV
		dZ = dT
		goto m
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	iU = base.B2i32(dW == 0)
	if dW == 0 {
		dX = dW
		dY = iU
		dZ = dT
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = 0
	iV = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	qR = *(*int32)(unsafe.Add(a, uint32(iV)+20))
	aZ = qR
	fE = iU
	bx = iV
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn1712(m, bx)
	a = m.M
	b = m.StepsLeft
	qT = m.G1
	if qT == 1 {
		n = bo
		o = bp
		p = bq
		q = aZ
		r = Y
		s = ah
		t = fE
		u = bx
		v = br
		w = dU
		x = bt
		y = bu
		z = ad
		A = bv
		B = bw
		C = 19
		goto a
	}
	goto bK
bL:
	qV = *(*int32)(unsafe.Add(a, uint32(aZ)+228))
	jj = *(*int64)(unsafe.Add(a, uint32(qV)+16))
	iW = base.B2i32(jj != 0)
	if jj != 0 {
		dX = aZ
		dY = iW
		dZ = bx
		goto m
	}
	fF = iW
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn1774(m, aZ)
	a = m.M
	b = m.StepsLeft
	qX = m.G1
	if qX == 1 {
		n = bo
		o = bp
		p = bq
		q = aZ
		r = Y
		s = ah
		t = fF
		u = bx
		v = br
		w = dU
		x = bt
		y = bu
		z = ad
		A = bv
		B = bw
		C = 20
		goto a
	}
	goto bO
bP:
	if Y&255 != 5 {
		N = Y
		O = ad
		goto b
	}
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+20)))
	if qZ != 0 {
		N = Y
		O = ad
		goto b
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	iX = *(*int32)(unsafe.Add(a, uint32(d0)+472))
	if iX == 0 {
		N = Y
		O = ad
		goto b
	}
	iY = *(*int32)(unsafe.Add(a, uint32(d0)+480))
	if iY < 0 {
		N = Y
		O = ad
		goto b
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(d0)+476))
	a0 = d0
	d1 = q0
	co = iX
	cp = iY
	goto bQ
bR:
	m.StepsLeft = b - 1
	q2 = m.T0[co].(func(*base.Module, int32, int32) int32)(m, d1, cp)
	a = m.M
	b = m.StepsLeft
	q3 = m.G1
	if q3 == 1 {
		n = bo
		o = bp
		p = bq
		q = a0
		r = Y
		s = ah
		t = d1
		u = co
		v = br
		w = cp
		x = bt
		y = bu
		z = ad
		A = bv
		B = bw
		C = 21
		goto a
	}
	fG = q2
	goto bS
bT:
	if fG != 0 {
		q5 = *(*int32)(unsafe.Add(a, uint32(a0)+480))
		iZ = q5 + 1
		*(*int32)(unsafe.Add(a, uint32(a0)+480)) = iZ
		f = bo
		g = bp
		i = bq
		ea = a0
		eb = Y
		c = ah
		f6 = iZ
		ec = co
		d = br
		j = bs
		ed = cp
		ee = bt
		ef = bu
		e = ad
		eg = bv
		h = bw
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+480)) = -1
	N = Y
	O = ad
	goto b
bU:
	if aM != 0 {
		goto fh
	}
fi:
	cq = 0
	if a2 == cq {
		N = cq
		O = ai
		goto b
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(a1)))
	i2 = *(*int32)(unsafe.Add(a, uint32(q9)+528))
	ra = *(*int32)(unsafe.Add(a, uint32(aB)+104))
	if i2 <= ra {
		N = cq
		O = ai
		goto b
	}
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+6)))
	if rb == 0 {
		N = cq
		O = ai
		goto b
	}
	fH = cq
	fI = i2
	goto bV
fh:
	q7 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+56))
	i0 = *(*int32)(unsafe.Add(a, uint32(q8)+40))
	i1 = 16711935
	*(*int32)(unsafe.Add(a, uint32(aM))) = base.I32_rotr(i0&i1, int32(8)) | base.I32_rotr(i0, int32(24))&i1
	goto fi
bW:
	m.StepsLeft = b - 1
	rd = Fn1740(m, aB, fI)
	a = m.M
	b = m.StepsLeft
	re = m.G1
	if re == 1 {
		n = a1
		o = a2
		p = aM
		q = by
		r = fH
		s = fI
		t = bA
		u = bB
		v = aB
		w = bD
		x = bE
		y = bF
		z = ai
		A = bG
		B = bH
		C = 22
		goto a
	}
	i3 = rd
	goto bX
bY:
	m.G0 = O + 16
	m.StepsLeft = b
	return N
}
func Fn1806(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, cT, cU, cV, cW, cX, bc, cY, cZ, e, bd, c0, c1, c2, c3, c4 int32
	var c5, c6, aI, c7, c8, c9, da, db, aJ, dc, be, bf, aK, dd, aL, de int32
	var bg, df, dg, dh, di, dj, v, dk, dl, dm, dn, do, dp, dq, dr, bh int32
	var bi, c, A, bj, p, q, r, ds, dt, du, dv, dw, dx, dy, f, dz int32
	var dA, bk, bl, W, x, s, dB, X, dC, dD, dE, bm, Y, I, dF, Z int32
	var dG, bn, dH, dI, aM, dJ, bo, bp, bq, dK, dL, aa, ab, dM, dN, br int32
	var dO, ac, dP, bs, B, ad, dQ, dR, ae, dS, dT, af, dU, dV, dW, aN int32
	var dX, dY, bt, dZ, d0, bu, bv, bw, bx, aO, d1, d2, ag, d3, d4, by int32
	var ah, d5, bz, d6, bA, bB, d7, aP, aQ, bC, bD, bE, ai, J, C, d8 int32
	var bF, bG, K, bH, d9, bI, bJ, bK, ea, aR, bL, aj, ak, al, eb, ec int32
	var bM, bN, ed, D, L, N, O, ee, bO, ef, eg, eh, am, ei, bP, ej int32
	var aS, ek, aT, bQ, aU, el, an, em, en, eo, E, bR, ep, bS, eq, P int32
	var ao, Q, er, bT, bU, R, S, bV, bW, bX, bY, es, aV, et, bZ, b0 int32
	var b1, eu, ev, b2, ew, b3, b4, ex, z, ap, aq, ar, ey, T, ez, eA int32
	var b5, eB, eC, eD, eE, eF, b6, b7, b8, F, as, at, eG, au, b9, ca int32
	var aW, eH, cb, aX, eI, eJ, eK, aY, eL, cc, aZ, cd, a0, a1, a2, eM int32
	var ce, cf, cg, ch, ci, cj, eN, av, eO, eP, eQ, ck, eR, cl, cm, eS int32
	var eT, eU, cn, co, cp, aw, ax, ay, eV, eW, eX, U, eY, eZ, az, cq int32
	var a3, a4, a5, a6, e0, e1, e2, cr, cs, ct, aA, a7, e3, e4, e5, aB int32
	var e6, cu, cv, cw, cx, e7, aC, e8, e9, fa, cy, fb, cz, cA, fc, fd int32
	var fe, cB, cC, cD, aD, a8, a9, ff, fg, fh, aE, fi, d, fj, g, h int32
	var i, j, k, l, n, fk, fl, fm, fn, fo, fp, w, fq, fr, fs, cE int32
	var ft, ba, fu, V, bb, fv, fw, cF, cG, cH, cI, fx, aF, fy, fz, fA int32
	var cJ, fB, cK, fC, fD, fE, cL, cM, aG, fF, fG, cN, fH, aH, fI, fJ int32
	var cO, cP, cQ, fK, fL, fM, fN, fO, fP, cR, fQ, fR, fS int32
	var fT, G, fU, y, H, cS, t, o int64
	_, _ = dY, dZ
	u = 0
	cT = m.G1
	if cT == 2 {
		goto h
	}
	e = l0
	bd = u
i:
	c0 = m.G1
	if c0 == 2 {
		goto j
	}
	aI = u
k:
	c7 = m.G1
	if c7 == 0 {
		goto l
	}
	aJ = bd
m:
	dc = m.G1
	if dc|aJ == 0 {
		goto n
	}
	aL = aJ
o:
	de = m.G1
	bg = 0
	if base.B2i32(de == bg)|base.B2i32(aI == bg) != 0 {
		goto p
	}
	ba = e
q:
	fu = m.G1
	if fu == 0 {
		goto r
	}
	V = ba
	bb = aL
s:
	fv = m.G1
	if fv == 0 {
		goto t
	}
	cH = bb
u:
	cI = cH
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = m.G1
	if fx == 0 {
		goto w
	}
	aG = cI
x:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(aI == 1) != 0 {
		goto y
	}
	aH = aG
z:
	fI = m.G1
	if fI|aH == 0 {
		cI = aH
		goto v
	}
	fJ = m.G1
	if fJ == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 8
	cX = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(bc)))
	cZ = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	e = cY
	bd = cZ
	goto i
e:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = cQ
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cO
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = cP
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 8
	m.StepsLeft = b
	return 0
j:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	aI = c6
	goto k
l:
	c8 = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+50)) = uint16(c8)
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	da = c9 & 249
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(da)
	db = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aJ = db
	goto m
n:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(e)+70)))
	bf = be + 1
	*(*uint16)(unsafe.Add(a, uint32(e)+70)) = uint16(bf)
	aK = *(*int32)(unsafe.Add(a, uint32(e)+116))
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(aK)+24)))
	if uint32(bf&65535) < uint32(dd) {
		V = e
		bb = aK
		goto s
	}
	*(*uint16)(unsafe.Add(a, uint32(e)+70)) = uint16(be)
	aL = aK
	goto o
p:
	df = m.G1
	if df == 2 {
		goto B
	}
	bh = 0
	bi = u
	c = e
	A = u
	bj = u
	p = u
	q = u
	r = u
	G = 0
C:
	ds = m.G1
	if ds == 2 {
		goto D
	}
	f = u
E:
	dz = m.G1
	if dz == 0 {
		goto F
	}
	W = bh
	x = bi
	s = bj
G:
	dB = m.G1
	if dB == 0 {
		goto H
	}
	X = W
I:
	dC = m.G1
	if dC == 0 {
		goto J
	}
	Y = X
	I = x
K:
	dF = m.G1
	if dF == 0 {
		goto L
	}
	Z = Y
M:
	dG = m.G1
	bn = 0
	if base.B2i32(dG == bn)|base.B2i32(f == bn) != 0 {
		goto N
	}
	aM = I
O:
	dJ = m.G1
	if aM != 0 {
		goto P
	}
	bo = 1
Q:
	if bo == 0 {
		d = Z
		goto a
	}
	bp = Z
	bq = aM
R:
	dK = m.G1
	if dK == 0 {
		goto S
	}
	aa = bp
	ab = bq
	y = G
T:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(f == 1) != 0 {
		goto U
	}
	ac = aa
V:
	dP = m.G1
	if dP == 0 {
		goto W
	}
	B = ac
	ad = ab
X:
	dQ = m.G1
	if dQ == 0 {
		goto Y
	}
	ae = ad
Z:
	dS = m.G1
	if dS == 0 {
		goto aa
	}
	af = ae
ab:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(f == 2) != 0 {
		goto ac
	}
	aN = af
ad:
	dX = m.G1
	if dX == 0 {
		goto ae
	}
	bv = aN
	bw = p
af:
	bx = bv
	aO = bw
ag:
	d1 = m.G1
	if d1 == 0 {
		goto ah
	}
	ag = bx
ai:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(f == 3) != 0 {
		goto aj
	}
ak:
	by = ag
	ah = aO
al:
	d5 = m.G1
	if d5 == 0 {
		goto am
	}
	bD = B
	bE = by
an:
	ai = bD
	J = bE
	C = ah
	H = y
c:
	d8 = m.G1
	if d8 == 0 {
		goto ao
	}
	bI = ai
	bJ = J
	bK = C
	cS = H
ap:
	ea = m.G1
	if ea == 0 {
		goto aq
	}
	bL = bI
ar:
	aj = bL
	ak = bJ
	al = bK
	t = cS
d:
	eb = m.G1
	if eb == 0 {
		goto as
	}
	D = aj
	L = ak
	N = A
	O = al
at:
	ee = m.G1
	if N != 0 {
		goto au
	}
	bO = 1
av:
	if bO == 0 {
		aS = L
		goto f
	}
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(f == 4) != 0 {
		goto aw
	}
	am = L
ax:
	ei = m.G1
	if ei == 0 {
		goto ay
	}
	aS = am
f:
	ek = m.G1
	if ek == 0 {
		goto az
	}
	bQ = aS
aA:
	aU = bQ
aB:
	el = m.G1
	if el == 0 {
		goto aC
	}
	an = D
aD:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(f == 5) != 0 {
		goto aE
	}
aF:
	eo = m.G1
	if eo == 0 {
		d = an
		goto a
	}
	E = an
	bR = aU
aG:
	ep = m.G1
	if ep == 0 {
		goto aH
	}
	P = bR
	ao = N
	Q = O
aI:
	er = m.G1
	if er == 0 {
		goto aJ
	}
	bU = P
	R = q
	S = r
aK:
	bV = E
	bW = bU
	bX = ao
	bY = Q
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = m.G1
	if es == 0 {
		goto aM
	}
	z = bV
	ap = bW
	aq = bX
	ar = bY
aN:
	ey = m.G1
	if ey|aq == 0 {
		goto aO
	}
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(f == 6) != 0 {
		goto aP
	}
aQ:
	eD = m.G1
	if eD == 0 {
		goto aR
	}
	b6 = ap
	b7 = ar
aS:
	b8 = z
	F = b6
	as = aq
	at = b7
aT:
	eG = m.G1
	if eG == 0 {
		goto aU
	}
	ca = b8
	aW = at
aV:
	eH = m.G1
	if eH == 0 {
		goto aW
	}
	aX = ca
aX:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(f == 7) != 0 {
		goto aY
	}
	aY = aX
aZ:
	eL = m.G1
	if eL == 0 {
		d = aY
		goto a
	}
	cc = aY
	aZ = F
	cd = as
	a0 = aW
	a1 = R
	a2 = S
a0:
	eM = m.G1
	if eM == 0 {
		goto a1
	}
	cg = cc
a2:
	ch = cg
	ci = aZ
	cj = cd
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = m.G1
	if eN == 0 {
		goto a4
	}
	aw = ch
	ax = ci
	ay = cj
a5:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(f == 8) != 0 {
		goto a6
	}
	U = aw
a7:
	eY = m.G1
	if eY|U == 0 {
		ch = U
		ci = ax
		cj = ay
		goto a3
	}
	eZ = m.G1
	if eZ == 0 {
		d = U
		goto a
	}
	az = U
	cq = ax
	a3 = ay
	a4 = a0
	a5 = a1
	a6 = a2
a8:
	e0 = m.G1
	if e0 == 0 {
		goto a9
	}
	aA = az
	a7 = cq
ba:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(f == 9) != 0 {
		goto bb
	}
	aB = aA
bc:
	e6 = m.G1
	if aB != 0 {
		goto bd
	}
	cu = 1
be:
	if cu == 0 {
		d = aB
		goto a
	}
	cv = aB
	cw = a7
	cx = a3
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = m.G1
	if e7 == 0 {
		goto bg
	}
	aD = cv
	a8 = cw
	a9 = cx
bh:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(f == 10) != 0 {
		goto bi
	}
	aE = aD
bj:
	fi = m.G1
	if fi|aE == 0 {
		cv = aE
		cw = a8
		cx = a9
		goto bf
	}
	d = aE
a:
	fj = m.G1
	if fj == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ft = m.G1
	if ft == 1 {
		cO = e
		cP = aL
		cQ = 0
		goto e
	}
	ba = cE
	goto q
B:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 40
	dj = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(v)))
	dl = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(v)+16))
	do = *(*int32)(unsafe.Add(a, uint32(v)+20))
	dp = *(*int32)(unsafe.Add(a, uint32(v)+24))
	fT = *(*int64)(unsafe.Add(a, uint32(v)+28))
	dq = *(*int32)(unsafe.Add(a, uint32(v)+36))
	dr = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bh = dr
	bi = dl
	c = dk
	A = dm
	bj = dn
	p = do
	q = dp
	r = dq
	G = fT
	goto C
b:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = n
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(w)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = l
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 40
	cE = 0
	goto g
D:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	f = dy
	goto E
F:
	dA = m.G0
	bk = dA - 16
	m.G0 = bk
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	W = base.B2i32(bl == 0)
	x = bl
	s = bk
	goto G
H:
	if W != 0 {
		aj = W
		ak = x
		al = p
		t = G
		goto d
	}
	X = base.B2i32(uint32(x) < 3)
	goto I
J:
	if X != 0 {
		ai = X
		J = x
		C = p
		H = G
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	dD = base.B2i32(x == 4)
	if x == 4 {
		bI = dD
		bJ = x
		bK = p
		cS = G
		goto ap
	}
	dE = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dE)
	bm = *(*int32)(unsafe.Add(a, _consts[47]))
	Y = base.B2i32(bm == 0)
	I = bm
	goto K
L:
	if Y != 0 {
		bp = Y
		bq = I
		goto R
	}
	Z = 10
	goto M
N:
	m.StepsLeft = b - 1
	dH = m.T0[I].(func(*base.Module, int32) int32)(m, 410)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		g = Z
		h = I
		i = A
		j = p
		k = q
		l = r
		o = G
		n = 0
		goto b
	}
	aM = dH
	goto O
P:
	bo = dJ
	goto Q
S:
	fU = *(*int64)(unsafe.Add(a, uint32(c)+56))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = dL
	ab = s + 12
	y = fU
	goto T
U:
	m.StepsLeft = b - 1
	dN = Fn2090(m, c, aa, y, 0, ab)
	a = m.M
	b = m.StepsLeft
	br = 1
	dO = m.G1
	if dO == br {
		g = aa
		h = ab
		i = A
		j = p
		k = q
		l = r
		o = y
		n = br
		goto b
	}
	ac = dN
	goto V
W:
	if ac != 0 {
		d = ac
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = bs
	ad = base.B2i32(bs == 0)
	goto X
Y:
	if ad != 0 {
		by = ad
		ah = p
		goto al
	}
	dR = *(*int32)(unsafe.Add(a, _consts[43]))
	ae = base.B2i32(dR == 0)
	goto Z
aa:
	if ae != 0 {
		bx = ae
		aO = p
		goto ag
	}
	dT = *(*int32)(unsafe.Add(a, _consts[41]))
	af = dT
	goto ab
ac:
	m.StepsLeft = b - 1
	dV = m.T0[af].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		g = B
		h = af
		i = A
		j = p
		k = q
		l = r
		o = y
		n = 2
		goto b
	}
	aN = dV
	goto ad
ae:
	dY = 18705640
	bt = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = bt - aN
	dZ = 18705676
	d0 = *(*int32)(unsafe.Add(a, _consts[45]))
	bu = d0 - 1
	*(*int32)(unsafe.Add(a, _consts[45])) = bu
	bv = bu
	bw = bt
	goto af
ah:
	d2 = *(*int32)(unsafe.Add(a, _consts[46]))
	ag = d2
	goto ai
aj:
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32))(m, B)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		g = B
		h = ag
		i = A
		j = aO
		k = q
		l = r
		o = y
		n = 3
		goto b
	}
	goto ak
am:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	bz = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if bz != 0 {
		goto bl
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d7 = base.B2i32(bB == 0)
	if bB == 0 {
		ai = d7
		J = bA
		C = ah
		H = y
		goto c
	}
	aP = bA
bm:
	aQ = aP & 255
	if aQ != 0 {
		ai = aQ
		J = aP
		C = ah
		H = y
		goto c
	}
	bC = 2
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bC)
	bD = aQ
	bE = bC
	goto an
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bz
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aP = d6
	goto bm
ao:
	bF = 101
	bG = J&255 - 1
	switch bG {
	case 0:
		d = bF
		goto a
	case 1:
	default:
		aj = bF
		ak = bG
		al = C
		t = H
		goto d
	}
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(K)
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d9 = base.B2i32(K < bH)
	if K < bH {
		d = K
		goto a
	}
	aj = K
	ak = d9
	al = C
	t = H
	goto d
aq:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aR != 0 {
		d = aR
		goto a
	}
	bL = aR
	goto ar
as:
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(c)+70)))
	bM = ec + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+70)) = uint16(bM)
	bN = *(*int32)(unsafe.Add(a, _consts[47]))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+116))
	D = ed
	L = bN
	N = base.B2i32(bN == 0)
	O = bM
	goto at
au:
	bO = ee
	goto av
aw:
	m.StepsLeft = b - 1
	eg = m.T0[L].(func(*base.Module, int32) int32)(m, 412)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		g = D
		h = L
		i = N
		j = O
		k = q
		l = r
		o = t
		n = 4
		goto b
	}
	am = eg
	goto ax
ay:
	bP = base.B2i32(am == 0)
	if am == 0 {
		aS = bP
		goto f
	}
	ej = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(ej)
	aU = bP
	goto aB
az:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aT != 0 {
		E = D
		bR = aT
		goto aG
	}
	bQ = aT
	goto aA
aC:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 16945594
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 80526
	*(*int32)(unsafe.Add(a, uint32(s))) = 16837834
	an = 11
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn1651(m, 11, 16912267, s)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		g = an
		h = aU
		i = N
		j = O
		k = q
		l = r
		o = t
		n = 5
		goto b
	}
	goto aF
aH:
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(E)+24)))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	P = eq
	ao = bS
	Q = base.B2i32(uint32(O&65535) < uint32(bS))
	goto aI
aJ:
	if Q != 0 {
		cc = E
		aZ = P
		cd = ao
		a0 = Q
		a1 = q
		a2 = r
		goto a0
	}
	bT = base.B2i32(P&255 == 0)
	if P&255 == 0 {
		az = E
		cq = bT
		a3 = ao
		a4 = Q
		a5 = q
		a6 = r
		goto a8
	}
	bU = bT
	R = c + 70
	S = c + 120
	goto aK
aM:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if aV != 0 {
		bZ = 0
		*(*uint16)(unsafe.Add(a, uint32(c)+50)) = uint16(bZ)
		b0 = 1
		b1 = aV - b0
		*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(b1)
		eu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
		ev = eu & 249
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(ev)
		b2 = int32(*(*uint16)(unsafe.Add(a, uint32(R+base.I32_extend8_s(aV)<<(uint(b0)%32)))))
		*(*uint16)(unsafe.Add(a, uint32(c)+70)) = uint16(b2)
		ew = *(*int32)(unsafe.Add(a, uint32(c)+116))
		b3 = *(*int32)(unsafe.Add(a, uint32(S+base.I32_extend8_s(b1)<<2)))
		*(*int32)(unsafe.Add(a, uint32(c)+116)) = b3
		b4 = *(*int32)(unsafe.Add(a, uint32(ew)+72))
		ex = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+28)))
		z = b4
		ap = b3
		aq = base.B2i32(ex&32 == bZ)
		ar = b2
		goto aN
	}
	et = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(et)
	d = 101
	goto a
aO:
	T = *(*int32)(unsafe.Add(a, uint32(z)+20))
	ez = *(*int32)(unsafe.Add(a, uint32(T)+144))
	*(*int32)(unsafe.Add(a, uint32(T)+144)) = z
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(T)+128))
	b5 = eA - 1
	*(*int32)(unsafe.Add(a, uint32(T)+128)) = b5
	b8 = b5
	F = ap
	as = T
	at = ar
	goto aT
aP:
	m.StepsLeft = b - 1
	Fn1712(m, z)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		g = z
		h = ap
		i = aq
		j = ar
		k = R
		l = S
		o = t
		n = 6
		goto b
	}
	goto aQ
aR:
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(c)+70)))
	eF = *(*int32)(unsafe.Add(a, uint32(c)+116))
	b6 = eF
	b7 = eE
	goto aS
aU:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(F)+24)))
	b9 = base.B2i32(uint32(au) <= uint32(at&65535))
	if uint32(au) <= uint32(at&65535) {
		bV = b9
		bW = F
		bX = as
		bY = au
		goto aL
	}
	ca = b9
	aW = au
	goto aV
aW:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if cb != 0 {
		aX = cb
		goto aX
	}
	d = 0
	goto a
aY:
	m.StepsLeft = b - 1
	eJ = Fn1806(m, c)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		g = aX
		h = F
		i = as
		j = aW
		k = R
		l = S
		o = t
		n = 7
		goto b
	}
	aY = eJ
	goto aZ
a1:
	ce = 0
	cf = base.B2i32(aZ&255 == ce)
	if cf != ce {
		cg = cf
		goto a2
	}
	d = 0
	goto a
a4:
	av = *(*int32)(unsafe.Add(a, uint32(c)+116))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(av)+8)))
	if eO == 0 {
		eP = *(*int32)(unsafe.Add(a, uint32(av)+64))
		eQ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+70)))
		ck = eP + eQ<<1
		eR = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
		cl = 8
		cm = eR << (uint(cl) % 32)
		eS = *(*int32)(unsafe.Add(a, uint32(av)+56))
		eT = int32(*(*uint16)(unsafe.Add(a, uint32(av)+26)))
		eU = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+1)))
		cn = *(*int32)(unsafe.Add(a, uint32(eS+eT&(cm|eU))))
		co = 16711935
		cp = base.I32_rotr(cn&co, cl)
		aw = cp | base.I32_rotr(cn, int32(24))&co
		ax = cp
		ay = cm
		goto a5
	}
	d = 0
	goto a
a6:
	m.StepsLeft = b - 1
	eW = Fn2081(m, c, aw)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		g = aw
		h = ax
		i = ay
		j = a0
		k = a1
		l = a2
		o = t
		n = 8
		goto b
	}
	U = eW
	goto a7
a9:
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(az)+9)))
	e2 = *(*int32)(unsafe.Add(a, uint32(az)+56))
	cr = *(*int32)(unsafe.Add(a, uint32(e1+e2)+8))
	cs = 16711935
	ct = base.I32_rotr(cr&cs, int32(8))
	aA = ct | base.I32_rotr(cr, int32(24))&cs
	a7 = ct
	goto ba
bb:
	m.StepsLeft = b - 1
	e4 = Fn2081(m, c, aA)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		g = aA
		h = a7
		i = a3
		j = a4
		k = a5
		l = a6
		o = t
		n = 9
		goto b
	}
	aB = e4
	goto bc
bd:
	cu = e6
	goto be
bg:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+116))
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+8)))
	if e8 == 0 {
		e9 = *(*int32)(unsafe.Add(a, uint32(aC)+64))
		fa = int32(*(*uint16)(unsafe.Add(a, uint32(c)+70)))
		cy = e9 + fa<<1
		fb = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
		cz = 8
		cA = fb << (uint(cz) % 32)
		fc = *(*int32)(unsafe.Add(a, uint32(aC)+56))
		fd = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+26)))
		fe = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+1)))
		cB = *(*int32)(unsafe.Add(a, uint32(fc+fd&(cA|fe))))
		cC = 16711935
		cD = base.I32_rotr(cB&cC, cz)
		aD = cD | base.I32_rotr(cB, int32(24))&cC
		a8 = cD
		a9 = cA
		goto bh
	}
	d = 0
	goto a
bi:
	m.StepsLeft = b - 1
	fg = Fn2081(m, c, aD)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		g = aD
		h = a8
		i = a9
		j = a4
		k = a5
		l = a6
		o = t
		n = 10
		goto b
	}
	aE = fg
	goto bj
bk:
	m.G0 = s + 16
	cE = d
	goto g
r:
	m.StepsLeft = b
	return ba
t:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+8)))
	cF = 0
	cG = base.B2i32(fw == cF)
	if cG != cF {
		cH = cG
		goto u
	}
	m.StepsLeft = b
	return 0
w:
	aF = *(*int32)(unsafe.Add(a, uint32(V)+116))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+8)))
	if fy == 0 {
		fz = *(*int32)(unsafe.Add(a, uint32(aF)+64))
		fA = int32(*(*uint16)(unsafe.Add(a, uint32(V)+70)))
		cJ = fz + fA<<1
		fB = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
		cK = 8
		fC = *(*int32)(unsafe.Add(a, uint32(aF)+56))
		fD = int32(*(*uint16)(unsafe.Add(a, uint32(aF)+26)))
		fE = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+1)))
		cL = *(*int32)(unsafe.Add(a, uint32(fC+fD&(fB<<(uint(cK)%32)|fE))))
		cM = 16711935
		aG = base.I32_rotr(cL&cM, cK) | base.I32_rotr(cL, int32(24))&cM
		goto x
	}
	m.StepsLeft = b
	return 0
y:
	m.StepsLeft = b - 1
	fG = Fn2081(m, V, aG)
	a = m.M
	b = m.StepsLeft
	cN = 1
	fH = m.G1
	if fH == cN {
		cO = V
		cP = aG
		cQ = cN
		goto e
	}
	aH = fG
	goto z
A:
	m.StepsLeft = b
	return aH
}
func Fn2075(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ca, cb, cc, cd, ce, d, cf, cg, ch, ci, cj, ck, cl, cm, cn int32
	var co, cp, cq, cr, cs, ct, c, x, n, aw, D, aX, E, aY, F, G int32
	var H, I, J, K, L, cu, cv, cw, cx, cy, cz, cA, y, cB, cC, aZ int32
	var cD, ah, q, cE, r, cF, a0, cG, a1, ax, ay, cH, a2, cI, cJ, o int32
	var cK, a3, az, cL, a4, cM, cN, a5, cO, a6, a7, s, t, cP, cQ, cR int32
	var ai, cS, aj, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, cT, z int32
	var bj, bk, cU, cV, cW, bl, p, bm, bn, bo, bp, A, B, N, O, P int32
	var bq, br, g, C, u, cX, bs, cY, cZ, ak, al, c0, bt, c1, am, bu int32
	var c2, aA, bv, c3, an, aB, c4, c5, c6, aC, bw, c7, bx, k, by, c8 int32
	var aD, c9, bz, bA, bB, bC, bD, bE, aE, da, aF, db, aG, dc, aH, dd int32
	var aI, bF, i, bG, de, df, bH, bI, aJ, aK, aL, aM, dg, bJ, dh, aN int32
	var di, dj, bK, bL, dk, bM, bN, aO, ao, dl, bO, dm, aP, ap, aQ, v int32
	var dn, bP, do, aq, dp, dq, dr, bQ, bR, ds, bS, dt, ar, du, dv, dw int32
	var bT, bU, bV, bW, bX, aR, aS, aT, dx, dy, dz, Q, dA, dB, bY, dC int32
	var dD, l, dE, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var dF, dG, dH, dI, dJ, dK, e, dL, dM, dN int32
	var dO, dP, j, as, ae, at, af, aU, bZ, w, b0, aV, b1, b2, b3, b4 int64
	var b5, b6, b7, b8, dQ, f, au, b9, aW, av, ag int64
	h = 0
	ca = m.G1
	if ca == 2 {
		goto f
	}
	c = l0
	j = l1
	x = l2
	n = l3
	aw = h
	D = h
	aX = h
	E = h
	aY = h
	F = h
	G = h
	H = h
	I = h
	J = h
	K = h
	L = h
	as = 0
g:
	cu = m.G1
	if cu == 2 {
		goto h
	}
	y = h
i:
	cB = m.G1
	if cB == 0 {
		goto j
	}
	ah = aX
	q = aY
k:
	cE = m.G1
	if cE == 0 {
		goto l
	}
	ax = aw
	ay = ah
	af = as
m:
	cH = m.G1
	a2 = 0
	if base.B2i32(cH == a2)|base.B2i32(y == a2) != 0 {
		goto n
	}
	o = ax
o:
	cK = m.G1
	if cK == 0 {
		goto p
	}
	az = ay
q:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(y == 1) != 0 {
		goto r
	}
s:
	cN = m.G1
	if cN == 0 {
		goto t
	}
	a6 = o
	a7 = az
	bZ = af
u:
	s = a6
	t = a7
	w = bZ
c:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(y == 2) != 0 {
		goto v
	}
	ai = s
w:
	cS = m.G1
	if cS == 0 {
		goto x
	}
	aj = G
y:
	a8 = x
	a9 = ai
	ba = D
	bb = t
	bc = E
	bd = F
	be = H
	bf = I
	bg = J
	bh = K
	bi = L
	b0 = w
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = m.G1
	if cT == 0 {
		goto A
	}
	p = a8
	bm = a9
	bn = bb
	bo = bc
	bp = bd
	A = be
	B = bf
	N = bg
	O = bh
	P = bi
B:
	bq = bm
	br = ba
	g = bn
	C = bo
	u = bp
	aV = b0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = m.G1
	if cX == 0 {
		goto D
	}
	ak = bq
	al = br
E:
	c0 = m.G1
	if al != 0 {
		goto F
	}
	bt = 1
G:
	if bt != 0 {
		goto H
	}
	k = ak
	by = al
I:
	c8 = m.G1
	if c8 == 0 {
		goto J
	}
	aL = k
	aM = by
	au = aV
K:
	dg = m.G1
	if dg == 0 {
		goto L
	}
	bK = aL
	bL = aM
	b9 = au
M:
	dk = m.G1
	if dk != 0 {
		goto N
	}
	bM = 1
O:
	bN = bL
	aO = C
	aW = b9
	ao = bM
P:
	dl = m.G1
	if dl == 0 {
		goto Q
	}
	aP = ao
	ap = bN
	aQ = g
	v = aO
	av = aW
e:
	dn = m.G1
	if dn == 0 {
		goto R
	}
	aR = p
	aS = aP
	aT = aQ
S:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(y == 4) != 0 {
		goto T
	}
	Q = aS
U:
	dA = m.G1
	if dA == 0 {
		goto V
	}
W:
	bY = Q
X:
	dC = m.G1
	if dC == 0 {
		goto Y
	}
Z:
	l = bY
a:
	dE = m.G1
	if dE == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 76
	ce = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dO = *(*int64)(unsafe.Add(a, uint32(d)+28))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+48))
	co = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+56))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+60))
	cr = *(*int32)(unsafe.Add(a, uint32(d)+64))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+68))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+72))
	dP = *(*int64)(unsafe.Add(a, uint32(d)+4))
	c = cf
	j = dP
	x = cg
	n = ch
	aw = ci
	D = cj
	aX = ck
	E = cl
	aY = cm
	F = cn
	G = co
	H = cp
	I = cq
	J = cr
	K = cs
	L = ct
	as = dO
	goto g
d:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = ad
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = ac
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 76
	m.StepsLeft = b
	return 0
h:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	y = cA
	goto i
j:
	cC = m.G0
	aZ = cC - 16
	m.G0 = aZ
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ah = cD
	q = aZ
	goto k
l:
	if ah != 0 {
		s = aw
		t = ah
		w = as
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	cF = base.B2i32(r&2 == 0)
	if r&2 == 0 {
		s = r
		t = cF
		w = as
		goto c
	}
	ae = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if j == ae {
		goto ab
	}
	cG = base.B2i32(j <= ae)
	if j <= ae {
		s = r
		t = cG
		w = ae
		goto c
	}
	if r&8 != 0 {
		goto ac
	}
	at = ae + 1
	a1 = base.B2i32(at != j)
	if at != j {
		s = r
		t = a1
		w = at
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	ax = r
	ay = a1
	af = at
	goto m
ab:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = a0
	l = a0
	goto a
ac:
	*(*int32)(unsafe.Add(a, uint32(n))) = -1
	l = 0
	goto a
n:
	m.StepsLeft = b - 1
	cI = Fn1806(m, c)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		R = x
		S = ax
		T = D
		U = ay
		V = E
		W = F
		X = G
		Y = H
		Z = I
		aa = J
		ab = K
		ac = L
		ag = af
		ad = 0
		goto d
	}
	o = cI
	goto o
p:
	a3 = base.B2i32(o == 101)
	if o == 101 {
		s = o
		t = a3
		w = af
		goto c
	}
	if o != 0 {
		l = o
		goto a
	}
	az = a3
	goto q
r:
	m.StepsLeft = b - 1
	Fn1808(m, c)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	cM = m.G1
	if cM == a4 {
		R = x
		S = o
		T = D
		U = az
		V = E
		W = F
		X = G
		Y = H
		Z = I
		aa = J
		ab = K
		ac = L
		ag = af
		ad = a4
		goto d
	}
	goto s
t:
	a5 = 0
	aU = *(*int64)(unsafe.Add(a, uint32(c)+32))
	cO = base.B2i32(aU == j)
	if aU == j {
		l = a5
		goto a
	}
	a6 = a5
	a7 = cO
	bZ = aU
	goto u
v:
	m.StepsLeft = b - 1
	cQ = Fn2065(m, c)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		R = x
		S = s
		T = D
		U = t
		V = E
		W = F
		X = G
		Y = H
		Z = I
		aa = J
		ab = K
		ac = L
		ag = w
		ad = 2
		goto d
	}
	ai = cQ
	goto w
x:
	switch ai {
	case 0:
	default:
		l = ai
		goto a
	case 16:
		goto ad
	}
	aj = x ^ 1
	goto y
ad:
	*(*int32)(unsafe.Add(a, uint32(n))) = -1
	l = 0
	goto a
A:
	z = *(*int32)(unsafe.Add(a, uint32(c)+116))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(z)+24)))
	bk = bj - 1
	cU = *(*int32)(unsafe.Add(a, uint32(z)+64))
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(z)+26)))
	cW = *(*int32)(unsafe.Add(a, uint32(z)+68))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	p = z
	bm = bl
	bn = bk >> (uint(aj) % 32)
	bo = 0
	bp = bk
	A = cU
	B = cV
	N = bj
	O = cW
	P = bl
	goto B
D:
	bs = A + g<<1
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+1)))
	ak = O + B&(cY<<8|cZ)
	al = base.B2i32(P == 0)
	goto E
F:
	bt = c0
	goto G
H:
	c1 = m.G1
	if c1 == 0 {
		goto ae
	}
	an = ak
	aB = al
af:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(y == 3) != 0 {
		goto ag
	}
ah:
	c6 = m.G1
	if c6 == 0 {
		l = an
		goto a
	}
	aC = an
	bw = aB
ai:
	c7 = m.G1
	if c7 != 0 {
		goto aj
	}
	bx = aC + 1
ak:
	k = bx
	by = bw
	goto I
ae:
	am = ak
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = int32(*(*int8)(unsafe.Add(a, uint32(am))))
	c2 = base.B2i32(0 <= bu)
	if 0 <= bu {
		aC = am
		bw = c2
		goto ai
	}
	aA = am + 1
	bv = *(*int32)(unsafe.Add(a, uint32(p)+60))
	c3 = base.B2i32(uint32(aA) < uint32(bv))
	if uint32(aA) < uint32(bv) {
		am = aA
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 16945594
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 80066
	*(*int32)(unsafe.Add(a, uint32(q))) = 16837834
	an = 11
	aB = c3
	goto af
ag:
	m.StepsLeft = b - 1
	Fn1651(m, 11, 16912267, q)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		R = p
		S = an
		T = aB
		U = g
		V = C
		W = u
		X = aj
		Y = A
		Z = B
		aa = N
		ab = O
		ac = P
		ag = aV
		ad = 3
		goto d
	}
	goto ah
aj:
	bx = aC
	goto ak
J:
	aD = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	b1 = base.I64_extend_i32_u(aD) & 255
	c9 = base.B2i32(0 <= aD)
	if 0 <= aD {
		i = c9
		f = b1
		goto b
	}
	bz = int32(*(*int8)(unsafe.Add(a, uint32(k)+1)))
	b2 = base.I64_extend_i32_u(bz)&255 ^ b1<<7
	bA = 0
	bB = base.B2i32(bA <= bz)
	if bB == bA {
		goto am
	}
	i = bB
	f = b2 & 16383
b:
	if f < j {
		goto an
	}
	df = base.B2i32(f <= j)
	if f <= j {
		goto ao
	}
	bH = base.B2i32(g <= C)
	if g <= C {
		bK = bH
		bL = i
		b9 = f
		goto M
	}
	bI = bH
	aJ = C
	aK = g - 1
ap:
	bq = bI
	br = i
	g = (aJ + aK) >> 1
	C = aJ
	u = aK
	aV = f
	goto C
am:
	bC = int32(*(*int8)(unsafe.Add(a, uint32(k)+2)))
	b3 = base.I64_extend_i32_u(bC)&255 ^ b2<<7
	bD = 0
	bE = base.B2i32(bD <= bC)
	if bE != bD {
		i = bE
		f = b3 ^ 2113536
		goto b
	}
	aE = int32(*(*int8)(unsafe.Add(a, uint32(k)+3)))
	b4 = base.I64_extend_i32_u(aE)&255 ^ b3<<7 ^ 270548992
	da = base.B2i32(0 <= aE)
	if 0 <= aE {
		i = da
		f = b4
		goto b
	}
	aF = int32(*(*int8)(unsafe.Add(a, uint32(k)+4)))
	b5 = base.I64_extend_i32_u(aF)&255 ^ b4<<7 ^ 16384
	db = base.B2i32(0 <= aF)
	if 0 <= aF {
		i = db
		f = b5
		goto b
	}
	aG = int32(*(*int8)(unsafe.Add(a, uint32(k)+5)))
	b6 = base.I64_extend_i32_u(aG)&255 ^ b5<<7 ^ 16384
	dc = base.B2i32(0 <= aG)
	if 0 <= aG {
		i = dc
		f = b6
		goto b
	}
	aH = int32(*(*int8)(unsafe.Add(a, uint32(k)+6)))
	b7 = base.I64_extend_i32_u(aH)&255 ^ b6<<7 ^ 16384
	dd = base.B2i32(0 <= aH)
	if 0 <= aH {
		i = dd
		f = b7
		goto b
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(k)+7)))
	b8 = base.I64_extend_i32_u(aI)&255 ^ b7<<7 ^ 16384
	bF = base.B2i32(0 <= aI)
	if 0 <= aI {
		i = bF
		f = b8
		goto b
	}
	dQ = int64(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	i = bF
	f = dQ | b8<<8 ^ 32768
	goto b
ao:
	aL = df
	aM = i
	au = f
	goto K
an:
	bG = g + 1
	de = base.B2i32(g < u)
	if g < u {
		bI = de
		aJ = bG
		aK = u
		goto ap
	}
	bN = i
	aO = bG
	aW = f
	ao = -1
	goto P
L:
	*(*uint16)(unsafe.Add(a, uint32(c)+70)) = uint16(g)
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	dh = base.B2i32(bJ == 0)
	if bJ == 0 {
		aP = aL
		ap = aM
		aQ = dh
		v = g
		av = au
		goto e
	}
	aN = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+50)) = uint16(aN)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = au
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	di = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	dj = di | 2
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(dj)
	l = aN
	goto a
N:
	bM = bK
	goto O
Q:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	dm = base.B2i32(bO == 0)
	if bO == 0 {
		aP = ao
		ap = dm
		aQ = g
		v = aO
		av = aW
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	*(*uint16)(unsafe.Add(a, uint32(c)+70)) = uint16(g)
	bY = 0
	goto X
R:
	bP = *(*int32)(unsafe.Add(a, uint32(p)+56))
	if N <= v {
		goto aq
	}
	bR = A + v<<1
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	bS = 8
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+1)))
	ar = bP + B&(ds<<(uint(bS)%32)|dt)
	du = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+1)))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+2)))
	bT = dw << (uint(bS) % 32)
	bU = du<<16 | dv<<24 | bT
	bV = bT
	bW = ar + 3
ar:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	*(*uint16)(unsafe.Add(a, uint32(c)+70)) = uint16(v)
	aR = bU | bX
	aS = bX
	aT = bV
	goto S
aq:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	aq = bP + do
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+9)))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+8)))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+10)))
	bQ = dr << 8
	bU = dp<<16 | dq<<24 | bQ
	bV = bQ
	bW = aq + 11
	goto ar
T:
	m.StepsLeft = b - 1
	dy = Fn2081(m, c, aR)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		R = aR
		S = aS
		T = ap
		U = aT
		V = v
		W = u
		X = aj
		Y = A
		Z = B
		aa = N
		ab = O
		ac = P
		ag = av
		ad = 4
		goto d
	}
	Q = dy
	goto U
V:
	dB = base.B2i32(Q == 0)
	if Q == 0 {
		a8 = dB
		a9 = Q
		ba = ap
		bb = aT
		bc = v
		bd = u
		be = A
		bf = B
		bg = N
		bh = O
		bi = P
		b0 = av
		goto z
	}
	goto W
Y:
	dD = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+50)) = uint16(dD)
	goto Z
aa:
	m.G0 = q + 16
	m.StepsLeft = b
	return l
}
func Fn2090(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, ay, az, aA, aB, aC, i, aD, aE, aF, aG, aH, aI, aJ, g, v int32
	var N, j, ab, O, ac, aK, aL, aM, aN, aO, aP, aQ, h, aR, aS, ad int32
	var D, x, aT, P, ae, z, d, A, aU, af, aV, ag, aW, aX, Q, aY int32
	var R, aZ, a0, ah, a1, ai, b, a2, a3, a4, E, a5, a6, a7, aj, F int32
	var w, a8, ak, a9, G, ba, bb, bc, S, bd, be, bf, al, k, bg, bh int32
	var am, e, H, bi, bj, bk, bl, bm, bn, an, ao, T, bo, bp, bq, B int32
	var br, bs, I, bt, bu, J, bv, bw, bx, U, by, bz, ap, bA, bB, aq int32
	var ar, as, at, V, bC, bD, K, bE, bF, bG, W, X, Y, Z, au, av int32
	var bH, bI, bJ, aw, y, bK, l, n, o, p, q, r, s, bL, bM, bN int32
	var bO, bP, bQ, t, bR, bS, bT int32
	var bU, bV, L, aa, bW, f, ax, u int64
	_, _ = bz, bA
	C = 0
	ay = m.G1
	if ay == 2 {
		goto d
	}
	g = l0
	v = l1
	L = l2
	N = l3
	j = l4
	ab = C
	O = C
	ac = C
	aa = 0
e:
	aK = m.G1
	if aK == 2 {
		goto f
	}
	h = C
g:
	aR = m.G1
	if aR == 0 {
		goto h
	}
	D = ab
	x = ac
i:
	aT = m.G1
	if aT == 0 {
		goto j
	}
	z = N
	d = D
	A = O
	f = aa
k:
	aU = m.G1
	if A != 0 {
		goto l
	}
	af = 1
m:
	if af != 0 {
		goto n
	}
	R = z
o:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
	ai = R
q:
	b = ai
r:
	a2 = m.G1
	if a2 == 0 {
		goto s
	}
	E = A
t:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(h == 2) != 0 {
		goto u
	}
v:
	a7 = m.G1
	if a7 == 0 {
		goto w
	}
	F = v
	w = E
x:
	a8 = m.G1
	if a8 == 0 {
		goto y
	}
	G = F
z:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(h == 3) != 0 {
		goto A
	}
B:
	bc = m.G1
	if bc == 0 {
		k = G
		goto C
	}
	S = G
D:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(h == 4) != 0 {
		goto E
	}
	al = S
F:
	k = al
C:
	bg = m.G1
	if bg == 0 {
		goto G
	}
	e = g
	H = j
H:
	bi = m.G1
	if bi == 0 {
		goto I
	}
	T = H
J:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(h == 5) != 0 {
		goto K
	}
L:
	bq = m.G1
	if bq == 0 {
		y = k
		goto b
	}
	B = T
c:
	br = m.G1
	if br == 0 {
		goto M
	}
	I = e
N:
	bt = m.G1
	if bt == 0 {
		goto O
	}
	J = I
P:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(h == 6) != 0 {
		goto Q
	}
	U = J
R:
	by = m.G1
	if by == 0 {
		goto S
	}
	ar = U
	as = B
T:
	at = ar
	V = as
U:
	bC = m.G1
	if bC == 0 {
		goto V
	}
	K = at
W:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(h == 7) != 0 {
		goto X
	}
Y:
	bG = m.G1
	if bG == 0 {
		y = k
		goto b
	}
	W = K
	X = k
	Y = b
	Z = V
	au = d
	av = w
	ax = f
Z:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(h == 8) != 0 {
		goto aa
	}
	aw = X
ab:
	y = aw
b:
	bK = m.G1
	if bK == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 44
	aC = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	bU = *(*int64)(unsafe.Add(a, uint32(i)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+32))
	bV = *(*int64)(unsafe.Add(a, uint32(i)+36))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g = aD
	v = aJ
	L = bU
	N = aE
	j = aF
	ab = aG
	O = aH
	ac = aI
	aa = bV
	goto e
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = s
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(t))) = l
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = n
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(t)+36)) = u
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 44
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
	h = aQ
	goto g
h:
	aS = m.G0
	ad = aS - 16
	m.G0 = ad
	D = base.B2i32(v == 0)
	x = ad
	goto i
j:
	if D != 0 {
		W = g
		X = v
		Y = N
		Z = j
		au = D
		av = O
		ax = aa
		goto Z
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+112))
	bW = int64(*(*uint16)(unsafe.Add(a, uint32(P)+6)))
	ae = *(*int32)(unsafe.Add(a, uint32(P)+12))
	z = ae
	d = P
	A = base.B2i32(ae == 0)
	f = bW*40 + 72
	goto k
l:
	af = aU
	goto m
n:
	aV = m.G1
	ag = 0
	if base.B2i32(aV == ag)|base.B2i32(h == ag) != 0 {
		goto ad
	}
	Q = z
ae:
	aY = m.G1
	if aY == 0 {
		b = Q
		goto r
	}
	R = Q
	goto o
ad:
	m.StepsLeft = c - 1
	aW = Fn1677(m, z, f)
	a = m.M
	c = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		l = g
		n = v
		o = z
		p = j
		q = d
		r = A
		u = f
		s = 0
		goto a
	}
	Q = aW
	goto ae
p:
	m.StepsLeft = c - 1
	a0 = Fn1662(m, f)
	a = m.M
	c = m.StepsLeft
	ah = 1
	a1 = m.G1
	if a1 == ah {
		l = g
		n = v
		o = R
		p = j
		q = d
		r = A
		u = f
		s = ah
		goto a
	}
	ai = a0
	goto q
s:
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 32
		a3 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
		a4 = a3 + 1
		*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(a4)
		E = base.I32_wrap_i64(L)
		goto t
	}
	y = 7
	goto b
u:
	m.StepsLeft = c - 1
	Fn2072(m, E, v, b)
	a = m.M
	c = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		l = g
		n = v
		o = b
		p = j
		q = d
		r = E
		u = f
		s = 2
		goto a
	}
	goto v
w:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	F = aj
	w = base.B2i32(aj == 0)
	goto x
y:
	if w == 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 16945594
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 75017
	*(*int32)(unsafe.Add(a, uint32(x))) = 16837834
	G = 11
	goto z
af:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(d)+8)))
	a9 = base.B2i32(uint32(F) <= uint32(ak))
	if uint32(F) <= uint32(ak) {
		S = a9
		goto D
	}
	goto ag
A:
	m.StepsLeft = c - 1
	Fn1651(m, 11, 16912267, x)
	a = m.M
	c = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		l = g
		n = G
		o = b
		p = j
		q = d
		r = w
		u = f
		s = 3
		goto a
	}
	goto B
E:
	m.StepsLeft = c - 1
	be = Fn2059(m, g, b, j)
	a = m.M
	c = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		l = g
		n = S
		o = b
		p = j
		q = d
		r = w
		u = f
		s = 4
		goto a
	}
	al = be
	goto F
G:
	bh = *(*int32)(unsafe.Add(a, uint32(g)+112))
	am = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	e = am
	H = base.B2i32(am == 0)
	goto H
I:
	if H != 0 {
		B = H
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)+380))
	if uint32(bj) <= uint32(b) {
		goto ah
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)+372))
	if uint32(bk) <= uint32(b) {
		goto ai
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)+376))
	if !(uint32(b) < uint32(bm)) {
		bn = *(*int32)(unsafe.Add(a, uint32(e)+360))
		*(*int32)(unsafe.Add(a, uint32(b))) = bn
		*(*int32)(unsafe.Add(a, uint32(e)+360)) = b
		y = k
		goto b
	}
ah:
	an = *(*int32)(unsafe.Add(a, uint32(e)+552))
	ao = base.B2i32(an == 0)
	if an == 0 {
		B = ao
		goto c
	}
	T = ao
	goto J
ai:
	bl = *(*int32)(unsafe.Add(a, uint32(e)+368))
	*(*int32)(unsafe.Add(a, uint32(b))) = bl
	*(*int32)(unsafe.Add(a, uint32(e)+368)) = b
	y = k
	goto b
K:
	m.StepsLeft = c - 1
	Fn1656(m, e, b)
	a = m.M
	c = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		l = e
		n = k
		o = b
		p = T
		q = d
		r = w
		u = f
		s = 5
		goto a
	}
	goto L
M:
	bs = *(*int32)(unsafe.Add(a, _consts[43]))
	I = base.B2i32(bs == 0)
	goto N
O:
	if I != 0 {
		at = I
		V = B
		goto U
	}
	bu = *(*int32)(unsafe.Add(a, _consts[41]))
	J = bu
	goto P
Q:
	m.StepsLeft = c - 1
	bw = m.T0[J].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		l = J
		n = k
		o = b
		p = B
		q = d
		r = w
		u = f
		s = 6
		goto a
	}
	U = bw
	goto R
S:
	bz = 18705640
	ap = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = ap - U
	bA = 18705676
	bB = *(*int32)(unsafe.Add(a, _consts[45]))
	aq = bB - 1
	*(*int32)(unsafe.Add(a, _consts[45])) = aq
	ar = aq
	as = ap
	goto T
V:
	bD = *(*int32)(unsafe.Add(a, _consts[46]))
	K = bD
	goto W
X:
	m.StepsLeft = c - 1
	m.T0[K].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		l = K
		n = k
		o = b
		p = V
		q = d
		r = w
		u = f
		s = 7
		goto a
	}
	goto Y
aa:
	m.StepsLeft = c - 1
	bI = Fn2075(m, W, L, Y, Z)
	a = m.M
	c = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		l = W
		n = X
		o = Y
		p = Z
		q = au
		r = av
		u = ax
		s = 8
		goto a
	}
	aw = bI
	goto ab
ac:
	m.G0 = x + 16
	m.StepsLeft = c
	return y
}
func Fn2408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, k1, k2, k3, k4, k5, h, k6, k7, k8, k9, la, lb, lc, ld, le int32
	var lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu int32
	var lv, lw, lx, c7, c8, eK, g0, g1, g2, g3, eL, g4, g5, g6, g7, g8 int32
	var g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ly int32
	var lz, lA, lB, lC, lD, lE, ho, lF, lG, hp, hq, lH, eM, eN, c9, lI int32
	var lJ, hr, eO, eP, eQ, hs, ht, lK, hu, hv, eR, eS, hw, hx, lL, hy int32
	var hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, eT, da, eU, eV, eW int32
	var eX, hK, eY, eZ, hL, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa int32
	var fb, fc, fd, fe, ff, fg, fh, fi, fj, lM, hM, db, fk, lN, hN, d int32
	var j, k, l, n, p, hO, fl, ce, c, bP, e, a3, bh, f, a4, a5 int32
	var v, bJ, bQ, g, as, w, q, o, r, a6, a7, s, t, lO, hP, lP int32
	var dc, lQ, cf, hQ, fm, dd, fn, cg, de, hR, fo, lR, hS, hT, fp, fq int32
	var bX, bY, df, lS, hU, fr, bZ, hV, lT, hW, lU, hX, fs, hY, hZ, ch int32
	var ci, cj, ck, lV, lW, dg, bi, dh, ft, bK, bL, lX, lY, lZ, h0, h1 int32
	var l6, l7, h2, be, l8, di, l9, dj, cl, ma, mb, h3, mc, dk, md, h4 int32
	var h5, h6, dl, me, fu, mf, fv, cm, mg, h7, mh, h8, h9, fw, mi, mj int32
	var mk, ia, ib, an, ml, ic, mm, dm, dn, do, mn, id, ie, ig, cn, dp int32
	var ih, ii, ij, co, cp, cq, fx, ik, cr, mo, dq, b0, b1, mp, fy, il int32
	var dr, ds, im, in, b2, io, mq, dt, du, dv, mr, ms, mt, fz, dw, ip int32
	var fA, iq, fB, ir, mu, is, it, iu, fC, dx, dy, dz, dA, mv, mw, dB int32
	var dC, dD, cs, dE, iv, mx, ct, b3, cu, dF, dG, dH, dI, dJ, my, iw int32
	var mz, mA, mB, fD, mC, fE, mD, ix, iy, b4, iz, iA, iB, iC, iD, fF int32
	var fG, fH, mE, dK, iE, iF, iG, iH, mF, mG, iI, iJ, bR, iK, cv, cw int32
	var cx, cy, cz, cA, cB, cC, mH, iL, iM, iN, dL, dM, mI, mJ, mK, fI int32
	var mL, iO, fJ, iP, A, iQ, fK, iR, fL, fM, fN, aq, ar, mM, fO, mN int32
	var iS, mO, dN, aj, u, mP, mQ, fP, iT, iU, iV, cD, dO, iW, cE, b5 int32
	var fQ, iX, dP, mR, mS, mT, mU, dQ, mV, mW, mX, mY, iY, mZ, m0, dR int32
	var dS, m1, m2, m3, fR, m4, iZ, fS, i0, m5, i1, i2, dT, i3, i4, i5 int32
	var i6, i7, i8, i9, cF, ao, at, au, dU, av, m6, dV, m7, m8, m9, na int32
	var ja, nb, nc, nd, dW, dX, ne, nf, fT, aw, ng, nh, dY, ni, nj, dZ int32
	var nk, nl, jb, nm, d0, nn, b6, no, jc, np, nq, jd, nr, ns, d1, fU int32
	var nt, je, nu, d2, a8, nv, nw, nx, ny, jf, nz, jg, nA, cG, nB, jh int32
	var nC, nD, nE, nF, nG, d3, nH, nI, d4, nJ, nK, nL, fV, nM, nN, nO int32
	var nP, nQ, ji, jj, jk, d5, nR, nS, cH, nT, nU, nV, jl, jm, jn, jo int32
	var jp, jq, fW, d6, jr, js, jt, ju, jv, d7, jw, jx, jy, jz, jA, jB int32
	var jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, nW, jM, jN, cI, jO, jP int32
	var jQ, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, nX int32
	var fX, jR, fY, cJ, fZ, f0, d8, f1, f2, jS, f3, f4, f5, f6, f7, f8 int32
	var d9, f9, ga, gb, gc, gd, ge, ea, cK, gf, gg, jT, gh, gi, gj, gk int32
	var nY, jU, jV, jW, jX, jY, nZ, eb, gl, jZ, gm, j0, j1, j2, j3, gn int32
	var j4, n0, n1, j5, j6, j7, j8, j9, ka, ec, n2, n3, gp, gq, gr, kb int32
	var n4, n5, n6, kc, kd, n7, ed, n8, ke, kf, kg, ai, ap, a9, ba, bb int32
	var bf, kh, cL, gs, B, cM, z, cN, cO, C, ee, bc, bj, ef, cP, bk int32
	var bl, bg, bm, bn, bo, bp, bq, br, n9, gt, gu, oa, bM, ob, cQ, gv int32
	var gw, ki, kj, cR, gx, cS, gy, cT, bS, cU, oc, od, oe, eg, of, gz int32
	var cV, eh, ei, kk, kl, og, km, oh, cW, cX, cY, gA, gB, gC, gD, gE int32
	var gF, ej, oi, ek, gG, el, em, en, eo, ep, eq, oj, ok, ol, kn, om int32
	var er, cZ, bT, b7, b8, al, am, bN, b9, on, oo, op, gH, oq, ko, or int32
	var os, es, ot, ou, ov, ak, ow, et, ox, kp, gI, gJ, gK, eu, oy, kq int32
	var oz, kr, ev, gL, bU, ca, cb, oA, oB, oC, ew, ex, oD, oE, ks, gM int32
	var oF, ey, oG, oH, oI, oJ, bV, ez, bW, oK, kt, oL, oM, ku, c0, oN int32
	var kv, gN, oO, kw, oP, oQ, oR, oS, oT, eA, oU, oV, oW, oX, eB, cc int32
	var gO, kx, oY, oZ, o0, o1, o2, o3, o4, ky, o5, o6, kz, kA, kB, o7 int32
	var gP, gQ, gR, o8, gS, o9, pa, kC, pb, kD, pc, gT, pd, kE, gU, pe int32
	var pf, kF, pg, kG, eC, ph, pi, pj, pk, pl, pm, pn, eD, po, pp, pq int32
	var kH, pr, eE, ps, kI, kJ, gV, pt, kK, eF, pu, kL, kM, kN, c1, c2 int32
	var c3, pv, pw, px, kO, bs, bt, bu, bv, bw, py, ax, pz, pA, pB, kP int32
	var pC, kQ, pD, c4, bx, pE, kR, pF, pG, pH, pI, pJ, eG, pK, pL, eH int32
	var pM, pN, pO, gW, pP, pQ, kS, pR, pS, kT, kU, kV, kW, gX, pT, pU int32
	var eI, pV, pW, by, bz, bA, bB, bC, bD, bE, bF, bG, pX, kX, bO, pY int32
	var D, E, F, G, H, I, J, K, L, N, O, P, Q, R, S, T int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, pZ, p0, p1 int32
	var p2, p3, p4, i, p5, p6, p7 int32
	var p8, kY, gY, x, kZ, a2, gZ, bd, cd, p9, c5, k0, eJ, c6, bH, bI int64
	var ah int64
	_, _, _, _ = nN, nP, pQ, pR
	y = 0
	k1 = m.G1
	if k1 == 2 {
		goto t
	}
	c7 = l0
	c8 = l1
	eK = l2
	g0 = l3
	g1 = l4
	g2 = l5
	g3 = y
	eL = y
	g4 = y
	g5 = y
	g6 = y
	g7 = y
	g8 = y
	g9 = y
	ha = y
	hb = y
	hc = y
	hd = y
	he = y
	hf = y
	hg = y
	hh = y
	hi = y
	hj = y
	hk = y
	hl = y
	hm = y
	hn = y
	kY = 0
u:
	ly = m.G1
	if ly == 2 {
		goto v
	}
	ho = y
w:
	lF = m.G1
	if lF == 0 {
		goto x
	}
	eM = g3
	eN = g7
	c9 = ha
y:
	lI = m.G1
	if lI == 0 {
		goto z
	}
	hy = eM
	hz = eL
	hA = g6
	hB = g8
	hC = he
	hD = hf
	hE = hg
	hF = hh
	hG = hi
	hH = hj
	hI = hm
	hJ = hn
A:
	eT = c7
	da = c8
	eU = eK
	eV = g0
	eW = g1
	eX = g2
	hK = hy
	eY = hz
	eZ = g4
	hL = g5
	e0 = hA
	e1 = eN
	e2 = hB
	e3 = g9
	e4 = c9
	e5 = hb
	e6 = hc
	e7 = ho
	e8 = hd
	e9 = hC
	fa = hD
	fb = y
	fc = hE
	fd = hF
	fe = hG
	ff = hH
	fg = hk
	fh = hl
	fi = hI
	fj = hJ
	gY = kY
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lM = m.G1
	if lM == 0 {
		goto C
	}
	db = hK
	fk = hL
D:
	lN = m.G1
	if db != 0 {
		goto E
	}
	hN = 1
F:
	if hN != 0 {
		goto G
	}
	fY = eT
	cJ = da
	fZ = eU
	f0 = eV
	d8 = eW
	f1 = eX
	f2 = db
	jS = eY
	f3 = eZ
	f4 = fk
	f5 = e0
	f6 = e1
	f7 = e2
	f8 = e3
	d9 = e4
	f9 = e5
	ga = e6
	gb = e7
	gc = e8
	gd = e9
	ge = fa
	ea = fb
	cK = fc
	gf = fd
	gg = fe
	jT = ff
	gh = fg
	gi = fh
	gj = fi
	gk = fj
	gZ = gY
H:
	nY = m.G1
	if nY == 0 {
		goto I
	}
	jW = jS
	jX = cK
	jY = jT
J:
	nZ = m.G1
	if nZ == 0 {
		goto K
	}
	ke = f2
	kf = f4
	kg = ga
L:
	ai = fY
	ap = cJ
	a9 = fZ
	ba = f0
	bb = d8
	bf = f1
	kh = ke
	cL = jW
	gs = f3
	B = kf
	cM = f5
	z = f6
	cN = f7
	cO = f8
	C = d9
	ee = f9
	bc = kg
	bj = gb
	ef = gc
	cP = gd
	bk = ge
	bl = jX
	bg = gf
	bm = gg
	bn = jY
	bo = gh
	bp = gi
	bq = gj
	br = gk
	bd = gZ
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n9 = m.G1
	if n9 == 0 {
		goto N
	}
	gu = kh
O:
	oa = m.G1
	if oa == 0 {
		goto P
	}
	er = gu
	cZ = cL
	bT = gs
	b7 = cM
	b8 = cN
	al = cO
	am = ee
	bN = ef
	b9 = cP
Q:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(bj == 12) != 0 {
		goto R
	}
	gH = er
S:
	oq = m.G1
	if oq == 0 {
		goto T
	}
	es = gH
U:
	ot = m.G1
	if base.B2i32(ot == 0)|base.B2i32(bj == 13) != 0 {
		goto V
	}
	ak = cZ
W:
	ow = m.G1
	if ow != 0 {
		goto X
	}
	et = base.B2i32(ak == 0)
Y:
	ox = m.G1
	if ox == 0 {
		goto Z
	}
	ev = et
	gL = bT
	bU = b7
	ca = b8
	cb = b9
aa:
	oA = m.G1
	if oA == 0 {
		goto ab
	}
	ew = ev
	ex = gL
ac:
	oD = m.G1
	if base.B2i32(oD == 0)|base.B2i32(bj == 14) != 0 {
		goto ad
	}
ae:
	ks = ew
	gM = ex
af:
	oF = m.G1
	if oF != 0 {
		goto ag
	}
	ey = base.B2i32(a9 == 0)
ah:
	oG = m.G1
	if oG == 0 {
		goto ai
	}
	bV = ey
	ez = gM
	bW = bN
	c5 = bd
aj:
	oK = m.G1
	if base.B2i32(oK == 0)|base.B2i32(bj == 15) != 0 {
		goto ak
	}
al:
	oM = m.G1
	if oM == 0 {
		goto am
	}
	c0 = ez
	eJ = c5
an:
	oN = m.G1
	if oN == 0 {
		goto ao
	}
	gN = bV
ap:
	oO = m.G1
	if base.B2i32(oO == 0)|base.B2i32(bj == 16) != 0 {
		goto aq
	}
	eE = gN
ar:
	ps = m.G1
	if ps == 0 {
		goto as
	}
	kJ = eE
at:
	gV = kJ
n:
	pt = m.G1
	if pt == 0 {
		goto au
	}
	kM = gV
	kN = c0
av:
	c1 = kM
	c2 = kN
	c3 = bW
	c6 = eJ
f:
	pv = m.G1
	if pv == 0 {
		goto aw
	}
ax:
	pw = m.G1
	if base.B2i32(pw == 0)|base.B2i32(bj == 17) != 0 {
		goto ay
	}
az:
	kO = c1
	bs = c2
	bt = bU
	bu = ca
	bv = c3
	bw = cb
	bH = c6
aA:
	py = m.G1
	if py == 0 {
		goto aB
	}
	c4 = kO
	bx = ak
aC:
	pE = m.G1
	if c4 != 0 {
		goto aD
	}
	kR = 1
aE:
	if kR != 0 {
		goto aF
	}
aG:
	pI = m.G1
	if pI == 0 {
		goto aH
	}
	eG = c4
aI:
	pK = m.G1
	if pK == 0 {
		goto aJ
	}
	eH = eG
aK:
	pM = m.G1
	if base.B2i32(pM == 0)|base.B2i32(bj == 19) != 0 {
		goto aL
	}
	gW = eH
aM:
	pP = m.G1
	if pP == 0 {
		goto aN
	}
	kU = gW
	kV = bs
aO:
	kW = kU
	gX = kV
aP:
	pT = m.G1
	if pT == 0 {
		goto aQ
	}
	eI = kW
aR:
	pV = m.G1
	if base.B2i32(pV == 0)|base.B2i32(bj == 20) != 0 {
		goto aS
	}
aT:
	by = eI
	bz = bx
	bA = gX
	bB = bt
	bC = bu
	bD = al
	bE = am
	bF = bv
	bG = bw
	bI = bH
c:
	pX = m.G1
	if pX == 0 {
		goto aU
	}
aV:
	bO = C
d:
	pY = m.G1
	if pY == 0 {
		goto aW
	}
aX:
	m.StepsLeft = b
	return
t:
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 - 120
	k5 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(k5)))
	k6 = *(*int32)(unsafe.Add(a, uint32(h)))
	k7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	k8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	k9 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	la = *(*int32)(unsafe.Add(a, uint32(h)+20))
	lb = *(*int32)(unsafe.Add(a, uint32(h)+24))
	lc = *(*int32)(unsafe.Add(a, uint32(h)+28))
	ld = *(*int32)(unsafe.Add(a, uint32(h)+32))
	le = *(*int32)(unsafe.Add(a, uint32(h)+36))
	lf = *(*int32)(unsafe.Add(a, uint32(h)+40))
	lg = *(*int32)(unsafe.Add(a, uint32(h)+44))
	lh = *(*int32)(unsafe.Add(a, uint32(h)+48))
	li = *(*int32)(unsafe.Add(a, uint32(h)+52))
	lj = *(*int32)(unsafe.Add(a, uint32(h)+56))
	lk = *(*int32)(unsafe.Add(a, uint32(h)+60))
	ll = *(*int32)(unsafe.Add(a, uint32(h)+64))
	lm = *(*int32)(unsafe.Add(a, uint32(h)+68))
	ln = *(*int32)(unsafe.Add(a, uint32(h)+72))
	lo = *(*int32)(unsafe.Add(a, uint32(h)+76))
	lp = *(*int32)(unsafe.Add(a, uint32(h)+80))
	lq = *(*int32)(unsafe.Add(a, uint32(h)+84))
	lr = *(*int32)(unsafe.Add(a, uint32(h)+88))
	ls = *(*int32)(unsafe.Add(a, uint32(h)+92))
	lt = *(*int32)(unsafe.Add(a, uint32(h)+96))
	lu = *(*int32)(unsafe.Add(a, uint32(h)+100))
	p8 = *(*int64)(unsafe.Add(a, uint32(h)+104))
	lv = *(*int32)(unsafe.Add(a, uint32(h)+112))
	lw = *(*int32)(unsafe.Add(a, uint32(h)+116))
	lx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c7 = k6
	c8 = lx
	eK = k7
	g0 = k8
	g1 = k9
	g2 = la
	g3 = lb
	eL = lc
	g4 = ld
	g5 = le
	g6 = lf
	g7 = lg
	g8 = lh
	g9 = lk
	ha = lj
	hb = ll
	hc = ln
	hd = li
	he = lm
	hf = lo
	hg = lp
	hh = lq
	hi = lr
	hj = ls
	hk = lt
	hl = lu
	hm = lv
	hn = lw
	kY = p8
	goto u
a:
	pZ = m.G2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = ag
	p1 = m.G2
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = p3 + 4
	p4 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = R
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = W
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+76)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+80)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+84)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+92)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+96)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+100)) = ad
	*(*int64)(unsafe.Add(a, uint32(i)+104)) = ah
	*(*int32)(unsafe.Add(a, uint32(i)+112)) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+116)) = af
	p5 = m.G2
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(p5))) = p7 + 120
	m.StepsLeft = b
	return
v:
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB - 4
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	ho = lE
	goto w
x:
	lG = m.G0
	hp = lG - 16
	m.G0 = hp
	hq = *(*int32)(unsafe.Add(a, uint32(c7)))
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(hq)+33)))
	eM = base.B2i32(lH&64 == 0)
	eN = hq
	c9 = hp
	goto y
z:
	if eM != 0 {
		bO = c9
		goto d
	}
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+43)))
	if lJ != 0 {
		bO = c9
		goto d
	}
	hr = int32(*(*uint16)(unsafe.Add(a, uint32(c7)+27)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+16))
	eP = *(*int32)(unsafe.Add(a, uint32(c8)+60))
	if eP == 0 {
		goto aY
	}
	eQ = eO + 12
	hs = -1
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ht = hs + 1
	lK = *(*int32)(unsafe.Add(a, uint32(eQ)))
	hu = eQ + 16
	if lK != eP {
		eQ = hu
		hs = ht
		goto aZ
	}
	hv = hu
	eR = ht
a0:
	eS = 1
	hw = eR << 4
	hx = hw + eO
	lL = *(*int32)(unsafe.Add(a, uint32(hx)))
	hy = hx
	hz = hv
	hA = eP
	hB = hr
	hC = eO
	hD = eR
	hE = eS
	hF = hr & eS
	hG = lL
	hH = 0
	hI = eK + eS
	hJ = hw
	goto A
aY:
	hv = eL
	eR = -32768
	goto a0
C:
	hM = *(*int32)(unsafe.Add(a, uint32(da)+48))
	db = base.B2i32(hM == 0)
	fk = hM
	goto D
E:
	hN = lN
	goto F
G:
	d = eT
	j = da
	k = eU
	l = eV
	n = eW
	p = eX
	hO = db
	fl = eY
	ce = eZ
	c = fk
	bP = e0
	e = e1
	a3 = e2
	bh = e3
	f = e4
	a4 = e5
	a5 = e6
	v = e7
	bJ = e8
	bQ = e9
	g = fa
	as = fb
	w = fc
	q = fd
	o = fe
	r = ff
	a6 = fg
	a7 = fh
	s = fi
	t = fj
	x = gY
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lO = m.G1
	if lO == 0 {
		goto a2
	}
	dc = hO
a3:
	lQ = m.G1
	if lQ == 0 {
		goto a4
	}
	dg = dc
	bi = fl
	dh = ce
	ft = bP
	bK = bJ
	bL = bQ
a5:
	lX = m.G1
	if lX|dg == 0 {
		goto a6
	}
	lZ = m.G1
	h0 = 0
	if base.B2i32(lZ == h0)|base.B2i32(v == h0) != 0 {
		goto a7
	}
	h2 = ft
a8:
	be = h2
a9:
	l8 = m.G1
	if l8 != 0 {
		goto ba
	}
	di = base.B2i32(be == 0)
bb:
	l9 = m.G1
	if l9 == 0 {
		goto bc
	}
	dj = di
	cl = dh
bd:
	ma = m.G1
	if base.B2i32(ma == 0)|base.B2i32(v == 1) != 0 {
		goto be
	}
	dk = dj
bf:
	md = m.G1
	if md == 0 {
		goto bg
	}
	h5 = dk
bh:
	h6 = h5
	dl = cl
bi:
	me = m.G1
	if me == 0 {
		goto bj
	}
	fv = h6
	cm = bh
bk:
	mg = m.G1
	if mg == 0 {
		goto bl
	}
	fw = fv
bm:
	mi = m.G1
	if base.B2i32(mi == 0)|base.B2i32(v == 2) != 0 {
		goto bn
	}
	ia = cm
bo:
	ib = fw
	an = ia
bp:
	ml = m.G1
	if ml == 0 {
		goto bq
	}
	dm = ib
	dn = bi
	do = dl
br:
	mn = m.G1
	if mn == 0 {
		goto bs
	}
	ie = dm
	ig = a4
	cn = a6
	dp = a7
bt:
	ih = ie
	ii = dn
	ij = do
	co = be
	cp = a3
	cq = ig
	fx = a5
	ik = bK
	cr = bL
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mo = m.G1
	if mo == 0 {
		goto bv
	}
	ct = ih
	b3 = ii
	cu = ij
	dF = co
	dG = cp
	dH = fx
	dI = ik
	dJ = cr
bw:
	my = m.G1
	if cu != 0 {
		goto bx
	}
	iw = 1
by:
	if iw != 0 {
		goto bz
	}
	fE = ct
bA:
	mD = m.G1
	if mD == 0 {
		goto bB
	}
	iA = b3
	iB = cu
	iC = dI
bC:
	iD = fE
	fF = iA
	fG = iB
	fH = iC
bD:
	mE = m.G1
	if mE == 0 {
		goto bE
	}
	iG = iD
	iH = cq
bF:
	mF = m.G1
	if mF == 0 {
		goto bG
	}
	iI = fF
bH:
	iJ = iG
	bR = iI
	iK = fG
	cv = dF
	cw = dG
	cx = iH
	cy = dH
	cz = fH
	cA = dJ
	cB = cn
	cC = dp
bI:
	mH = m.G1
	if mH == 0 {
		goto bJ
	}
	dL = iJ
	dM = iK
bK:
	mI = m.G1
	if base.B2i32(mI == 0)|base.B2i32(v == 4) != 0 {
		goto bL
	}
	fI = dL
bM:
	mL = m.G1
	if mL == 0 {
		ay = d
		az = j
		aA = k
		aB = l
		aC = n
		aD = p
		aE = fI
		aF = bR
		aG = dM
		aH = c
		aI = cv
		aJ = e
		aK = cw
		aL = an
		aM = f
		aN = cx
		aO = cy
		aP = v
		aQ = cz
		aR = cA
		aS = g
		aT = as
		aU = w
		aV = q
		aW = o
		aX = r
		aY = cB
		aZ = cC
		a0 = s
		a1 = t
		a2 = x
		goto b
	}
	iO = fI
	fJ = bR
	iP = dM
	A = cv
	iQ = cw
	fK = an
	iR = cx
	fL = cy
	fM = cz
	fN = cA
	aq = cB
	ar = cC
bN:
	mM = m.G1
	if mM == 0 {
		goto bO
	}
	dN = iO
	aj = iP
	u = iR
bP:
	mP = m.G1
	if mP == 0 {
		goto bQ
	}
	iT = dN
	iU = fJ
	iV = iQ
	cD = fK
	dO = fM
	iW = fN
bR:
	cE = iT
	b5 = iU
	fQ = iV
	iX = fL
	dP = iW
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mR = m.G1
	if mR == 0 {
		goto bT
	}
	dQ = iX
bU:
	mV = m.G1
	if mV == 0 {
		goto bV
	}
	dR = fQ
	dS = dQ
bW:
	m1 = m.G1
	if base.B2i32(m1 == 0)|base.B2i32(v == 5) != 0 {
		goto bX
	}
	fR = dR
bY:
	m4 = m.G1
	if m4 != 0 {
		goto bZ
	}
	iZ = base.B2i32(fR == 2)
b0:
	fS = iZ
	i0 = dS
b1:
	m5 = m.G1
	if m5 == 0 {
		goto b2
	}
	i5 = cE
	i6 = b5
	i7 = i0
	i8 = dP
b3:
	i9 = i5
	cF = i6
	ao = fS
	at = cD
	au = i7
	dU = dO
	av = i8
b4:
	m6 = m.G1
	if m6 != 0 {
		goto b5
	}
	dV = base.B2i32(g == 1)
b6:
	m7 = m.G1
	if m7 == 0 {
		goto b7
	}
	dW = dV
	dX = dU
b8:
	ne = m.G1
	if base.B2i32(ne == 0)|base.B2i32(v == 6) != 0 {
		goto b9
	}
ca:
	fT = dW
	aw = dX
o:
	ng = m.G1
	if ng == 0 {
		goto cb
	}
	dY = fT
cc:
	ni = m.G1
	if ni == 0 {
		goto cd
	}
	dZ = dY
ce:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(v == 7) != 0 {
		goto cf
	}
cg:
	jb = dZ
ch:
	nm = m.G1
	if nm != 0 {
		goto ci
	}
	d0 = base.B2i32(l == 0)
cj:
	nn = m.G1
	if nn == 0 {
		goto ck
	}
	d1 = d0
	fU = cF
cl:
	nt = m.G1
	if base.B2i32(nt == 0)|base.B2i32(v == 8) != 0 {
		goto cm
	}
cn:
	d2 = d1
	a8 = fU
g:
	nv = m.G1
	if nv == 0 {
		goto co
	}
	cG = d2
cp:
	nB = m.G1
	if cG != 0 {
		goto cq
	}
	jh = 1
cr:
	if jh != 0 {
		goto cs
	}
ct:
	nF = m.G1
	if nF == 0 {
		goto cu
	}
	d3 = cG
cv:
	nH = m.G1
	if nH == 0 {
		goto cw
	}
	d4 = d3
cx:
	nJ = m.G1
	if base.B2i32(nJ == 0)|base.B2i32(v == 10) != 0 {
		goto cy
	}
	fV = a8
cz:
	nM = m.G1
	if nM == 0 {
		goto cA
	}
	jj = d4
cB:
	jk = jj
	d5 = fV
cC:
	nR = m.G1
	if nR == 0 {
		goto cD
	}
	cH = jk
cE:
	nT = m.G1
	if base.B2i32(nT == 0)|base.B2i32(v == 11) != 0 {
		goto cF
	}
cG:
	nV = m.G1
	if nV == 0 {
		ay = d
		az = j
		aA = k
		aB = l
		aC = n
		aD = p
		aE = cH
		aF = d5
		aG = aj
		aH = c
		aI = A
		aJ = e
		aK = ao
		aL = at
		aM = f
		aN = u
		aO = au
		aP = v
		aQ = aw
		aR = av
		aS = g
		aT = as
		aU = w
		aV = q
		aW = o
		aX = r
		aY = aq
		aZ = ar
		a0 = s
		a1 = t
		a2 = x
		goto b
	}
	jl = d
	jm = j
	jn = k
	jo = l
	jp = n
	jq = p
	fW = cH
	d6 = d5
	jr = aj
	js = c
	jt = A
	ju = e
	jv = ao
	d7 = at
	jw = f
	jx = u
	jy = au
	jz = v
	jA = aw
	jB = av
	jC = g
	jD = as
	jE = w
	jF = q
	jG = o
	jH = r
	jI = aq
	jJ = ar
	jK = s
	jL = t
	kZ = x
cH:
	nW = m.G1
	if nW == 0 {
		goto cI
	}
	jO = d6
	jP = jr
	jQ = jA
cJ:
	ay = jl
	az = jm
	aA = jn
	aB = jo
	aC = jp
	aD = jq
	aE = fW
	aF = jO
	aG = jP
	aH = js
	aI = jt
	aJ = ju
	aK = jv
	aL = d7
	aM = jw
	aN = jx
	aO = jy
	aP = jz
	aQ = jQ
	aR = jB
	aS = jC
	aT = jD
	aU = jE
	aV = jF
	aW = jG
	aX = jH
	aY = jI
	aZ = jJ
	a0 = jK
	a1 = jL
	a2 = kZ
b:
	nX = m.G1
	if nX == 0 {
		goto cK
	}
	jR = aH
cL:
	fY = ay
	cJ = az
	fZ = aA
	f0 = aB
	d8 = aC
	f1 = aD
	f2 = aE
	jS = aF
	f3 = aG
	f4 = jR
	f5 = aI
	f6 = aJ
	f7 = aK
	f8 = aL
	d9 = aM
	f9 = aN
	ga = aO
	gb = aP
	gc = aQ
	gd = aR
	ge = aS
	ea = aT
	cK = aU
	gf = aV
	gg = aW
	jT = aX
	gh = aY
	gi = aZ
	gj = a0
	gk = a1
	gZ = a2
	goto H
a2:
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = hP
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = hP
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	dc = base.B2i32(r != lP)
	goto a3
a4:
	if dc != 0 {
		ay = d
		az = j
		aA = k
		aB = l
		aC = n
		aD = p
		aE = dc
		aF = fl
		aG = ce
		aH = c
		aI = bP
		aJ = e
		aK = a3
		aL = bh
		aM = f
		aN = a4
		aO = a5
		aP = v
		aQ = bJ
		aR = bQ
		aS = g
		aT = as
		aU = w
		aV = q
		aW = o
		aX = r
		aY = a6
		aZ = a7
		a0 = s
		a1 = t
		a2 = x
		goto b
	}
	if n == 0 {
		ch = ce
		ci = bP
		cj = bJ
		ck = bQ
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if hQ == 0 {
		goto cM
	}
	if cf == 0 {
		fp = cf
		fq = bP
		bX = bJ
		bY = bQ
		goto h
	}
	fm = hQ
	dd = cf
	fn = bJ
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(fm))))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	hR = base.B2i32(cg != de)
	if hR == 0 {
		goto cO
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(de)+uint32(_consts[48]))))
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+uint32(_consts[48]))))
	if fo != lR {
		fp = dd
		fq = cg
		bX = fo
		bY = de
		goto h
	}
	hS = fo
cP:
	hT = 1
	fm = fm + hT
	dd = dd + hT
	fn = hS
	goto cN
e:
	lV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+27)))
	dg = base.B2i32(lW&1 == 0)
	bi = lV
	dh = ch
	ft = ci
	bK = cj
	bL = ck
	goto a5
h:
	df = *(*int32)(unsafe.Add(a, uint32(c)+20))
	lS = base.B2i32(df <= 0)
	if df <= 0 {
		ay = d
		az = j
		aA = k
		aB = l
		aC = n
		aD = p
		aE = df
		aF = fp
		aG = lS
		aH = c
		aI = fq
		aJ = e
		aK = a3
		aL = bh
		aM = f
		aN = a4
		aO = a5
		aP = v
		aQ = bX
		aR = bY
		aS = g
		aT = as
		aU = w
		aV = q
		aW = o
		aX = r
		aY = a6
		aZ = a7
		a0 = s
		a1 = t
		a2 = x
		goto b
	}
	hU = df
	fr = c + 36
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(fr)))
	hV = *(*int32)(unsafe.Add(a, uint32(bZ<<2+n)))
	lT = base.B2i32(0 <= hV)
	if 0 <= hV {
		ch = lT
		ci = bZ
		cj = bX
		ck = bY
		goto e
	}
	if p != 0 {
		goto cR
	}
cS:
	hX = fr + 8
	fs = hU - 1
	hY = 0
	hZ = base.B2i32(fs == hY)
	if hZ == hY {
		hU = fs
		fr = hX
		goto cQ
	}
	ay = d
	az = j
	aA = k
	aB = l
	aC = n
	aD = p
	aE = fs
	aF = hX
	aG = hZ
	aH = c
	aI = bZ
	aJ = e
	aK = a3
	aL = bh
	aM = f
	aN = a4
	aO = a5
	aP = v
	aQ = bX
	aR = bY
	aS = g
	aT = as
	aU = w
	aV = q
	aW = o
	aX = r
	aY = a6
	aZ = a7
	a0 = s
	a1 = t
	a2 = x
	goto b
cM:
	if cf == 0 {
		ch = ce
		ci = bP
		cj = bJ
		ck = bQ
		goto e
	}
	fp = cf
	fq = bP
	bX = bJ
	bY = bQ
	goto h
cO:
	if cg != 0 {
		hS = fn
		goto cP
	}
	ch = hR
	ci = cg
	cj = fn
	ck = de
	goto e
cR:
	hW = int32(*(*int16)(unsafe.Add(a, uint32(j)+32)))
	lU = base.B2i32(bZ == hW)
	if bZ == hW {
		ch = lU
		ci = bZ
		cj = bX
		ck = bY
		goto e
	}
	goto cS
a6:
	m.StepsLeft = b - 1
	lY = Fn1845(m, e, bi, o)
	a = m.M
	b = m.StepsLeft
	be = lY
	goto a9
a7:
	h1 = 0
	m.StepsLeft = b - 1
	l6 = Fn1833(m, d, h1, bi, o)
	a = m.M
	b = m.StepsLeft
	l7 = m.G1
	if l7 == 1 {
		D = d
		E = j
		F = k
		G = l
		H = n
		I = p
		J = dg
		K = bi
		L = dh
		N = c
		O = ft
		P = e
		Q = a3
		R = bh
		S = f
		T = a4
		U = a5
		V = bK
		W = bL
		X = g
		Y = w
		Z = q
		aa = o
		ab = r
		ac = a6
		ad = a7
		ae = s
		af = t
		ah = x
		ag = h1
		goto a
	}
	h2 = l6
	goto a8
ba:
	di = dg
	goto bb
bc:
	if di != 0 {
		h6 = di
		dl = dh
		goto bi
	}
	dj = f + 12
	cl = f + 8
	goto bd
be:
	m.StepsLeft = b - 1
	mb = Fn2433(m, d, be, c, dj, cl)
	a = m.M
	b = m.StepsLeft
	h3 = 1
	mc = m.G1
	if mc == h3 {
		D = d
		E = j
		F = k
		G = l
		H = n
		I = p
		J = dj
		K = bi
		L = cl
		N = c
		O = be
		P = e
		Q = a3
		R = bh
		S = f
		T = a4
		U = a5
		V = bK
		W = bL
		X = g
		Y = w
		Z = q
		aa = o
		ab = r
		ac = a6
		ad = a7
		ae = s
		af = t
		ah = x
		ag = h3
		goto a
	}
	dk = mb
	goto bf
bg:
	h4 = base.B2i32(dk == 0)
	if dk == 0 {
		iO = h4
		fJ = bi
		iP = cl
		A = be
		iQ = a3
		fK = bh
		iR = a4
		fL = a5
		fM = bK
		fN = bL
		aq = a6
		ar = a7
		goto bN
	}
	h5 = h4
	goto bh
bj:
	if q == 0 {
		bO = f
		goto d
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	if fu != 0 {
		bO = f
		goto d
	}
	if be != 0 {
		ay = d
		az = j
		aA = k
		aB = l
		aC = n
		aD = p
		aE = fu
		aF = bi
		aG = dl
		aH = c
		aI = be
		aJ = e
		aK = a3
		aL = bh
		aM = f
		aN = a4
		aO = a5
		aP = v
		aQ = bK
		aR = bL
		aS = g
		aT = as
		aU = w
		aV = q
		aW = o
		aX = r
		aY = a6
		aZ = a7
		a0 = s
		a1 = t
		a2 = x
		goto b
	}
	mf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fv = fu
	cm = mf
	goto bk
bl:
	if cm != 0 {
		ib = fv
		an = cm
		goto bp
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if h7 == 0 {
		goto cT
	}
	h9 = h7
cU:
	fw = h9
	goto bm
cT:
	mh = int32(*(*uint16)(unsafe.Add(a, uint32(d)+27)))
	h8 = mh | 128
	*(*uint16)(unsafe.Add(a, uint32(d)+27)) = uint16(h8)
	h9 = h8
	goto cU
bn:
	m.StepsLeft = b - 1
	mj = Fn1838(m, d)
	a = m.M
	b = m.StepsLeft
	mk = m.G1
	if mk == 1 {
		D = d
		E = j
		F = k
		G = l
		H = n
		I = p
		J = fw
		K = bi
		L = dl
		N = c
		O = be
		P = e
		Q = a3
		R = cm
		S = f
		T = a4
		U = a5
		V = bK
		W = bL
		X = g
		Y = w
		Z = q
		aa = o
		ab = r
		ac = a6
		ad = a7
		ae = s
		af = t
		ah = x
		ag = 2
		goto a
	}
	ia = mj
	goto bo
bq:
	ic = *(*int32)(unsafe.Add(a, uint32(c)+20))
	mm = *(*int32)(unsafe.Add(a, uint32(an)+108))
	dm = ic
	dn = mm
	do = base.B2i32(ic <= 0)
	goto br
bs:
	if do != 0 {
		iJ = dm
		bR = dn
		iK = do
		cv = be
		cw = a3
		cx = a4
		cy = a5
		cz = bK
		cA = bL
		cB = a6
		cC = a7
		goto bI
	}
	id = dm + dn
	ie = id
	ig = 0
	cn = id + 1
	dp = c + 36
	goto bt
bv:
	dq = *(*int32)(unsafe.Add(a, uint32(dp+cq<<3)))
	b0 = base.I32_extend16_s(dq)
	if b0 < 0 {
		dB = co
		dC = cp
		dD = fx
		cs = b0
		dE = cr
		goto i
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	mp = *(*int32)(unsafe.Add(a, uint32(b1)+28))
	if mp&32 == 0 {
		dB = co
		dC = cp
		dD = b1
		cs = b0
		dE = cr
		goto i
	}
	fy = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if dq&65535 == 0 {
		goto cV
	}
	il = 3
	dr = dq & il
	ds = 0
	if uint32(il) <= uint32(b0-1) {
		goto cW
	}
	ip = ds
	fA = ds
cX:
	iq = ip
	fB = fy + fA*12 + 10
	ir = dr
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mu = int32(*(*uint16)(unsafe.Add(a, uint32(fB))))
	is = 1
	it = int32(uint32(mu^-1)>>5) & is
	iu = it + iq
	fC = ir - is
	if fC != 0 {
		iq = iu
		fB = fB + 12
		ir = fC
		goto cY
	}
	dx = iu
	dy = fC
	dz = it
	dA = fA
p:
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(fy+b0*12)+10)))
	if mv&32 == 0 {
		goto cZ
	}
	mw = int32(*(*uint16)(unsafe.Add(a, uint32(b1)+36)))
	dB = dy
	dC = dz
	dD = b1
	cs = mw + (dq - dx)
	dE = dA
i:
	iv = *(*int32)(unsafe.Add(a, uint32(an)+108))
	mx = *(*int32)(unsafe.Add(a, uint32(an)+112))
	ct = s + base.I32_extend16_s(cs)
	b3 = iv
	cu = base.B2i32(iv < mx)
	dF = dB
	dG = dC
	dH = dD
	dI = cs
	dJ = dE
	goto bw
cV:
	dx = 0
	dy = co
	dz = cp
	dA = cr
	goto p
cW:
	im = b0 - dr
	in = ds
	b2 = fy + 46
	io = ds
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mq = int32(*(*uint16)(unsafe.Add(a, uint32(b2-36))))
	dt = -1
	du = 5
	dv = 1
	mr = int32(*(*uint16)(unsafe.Add(a, uint32(b2-24))))
	ms = int32(*(*uint16)(unsafe.Add(a, uint32(b2-12))))
	mt = int32(*(*uint16)(unsafe.Add(a, uint32(b2))))
	fz = int32(uint32(mq^dt)>>(uint(du)%32))&dv + in + int32(uint32(mr^dt)>>(uint(du)%32))&dv + int32(uint32(ms^dt)>>(uint(du)%32))&dv + int32(uint32(mt^dt)>>(uint(du)%32))&dv
	dw = io + 4
	if dw != im {
		in = fz
		b2 = b2 + 48
		io = dw
		goto c0
	}
	if dr == 0 {
		dx = fz
		dy = dr
		dz = im
		dA = dw
		goto p
	}
	ip = fz
	fA = dw
	goto cX
cZ:
	dB = dy
	dC = dz
	dD = b1
	cs = dx
	dE = dA
	goto i
bx:
	iw = my
	goto by
bz:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(v == 3) != 0 {
		goto c1
	}
	fD = ct
c2:
	mC = m.G1
	if mC == 0 {
		iD = fD
		fF = b3
		fG = cu
		fH = dI
		goto bD
	}
	fE = fD
	goto bA
c1:
	m.StepsLeft = b - 1
	mA = Fn1851(m, an, 51, ct, cn, 0)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == 1 {
		D = d
		E = j
		F = k
		G = l
		H = n
		I = p
		J = ct
		K = b3
		L = cu
		N = c
		O = dF
		P = e
		Q = dG
		R = an
		S = f
		T = cq
		U = dH
		V = dI
		W = dJ
		X = g
		Y = w
		Z = q
		aa = o
		ab = r
		ac = cn
		ad = dp
		ae = s
		af = t
		ah = x
		ag = 3
		goto a
	}
	fD = mA
	goto c2
bB:
	*(*int32)(unsafe.Add(a, uint32(an)+108)) = b3 + 1
	ix = *(*int32)(unsafe.Add(a, uint32(an)+104))
	iy = b3 * 20
	b4 = ix + iy
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(b4)+16)) = iz
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = iz
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = fE
	*(*int32)(unsafe.Add(a, uint32(b4))) = 51
	iA = b4
	iB = ix
	iC = iy
	goto bC
bE:
	dK = cq + 1
	iE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	iF = base.B2i32(dK < iE)
	if dK < iE {
		ih = iF
		ii = fF
		ij = fG
		co = dF
		cp = dG
		cq = dK
		fx = dH
		ik = fH
		cr = dJ
		goto bu
	}
	iG = iF
	iH = dK
	goto bF
bG:
	mG = *(*int32)(unsafe.Add(a, uint32(an)+108))
	iI = mG
	goto bH
bJ:
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	iM = *(*int32)(unsafe.Add(a, uint32(an)+112))
	iN = base.B2i32(bR < iM)
	if bR < iM {
		jl = d
		jm = j
		jn = k
		jo = l
		jp = n
		jq = p
		fW = iL
		d6 = bR
		jr = iN
		js = c
		jt = cv
		ju = e
		jv = cw
		d7 = an
		jw = f
		jx = cx
		jy = cy
		jz = v
		jA = cz
		jB = cA
		jC = g
		jD = as
		jE = w
		jF = q
		jG = o
		jH = r
		jI = cB
		jJ = cC
		jK = s
		jL = t
		kZ = x
		goto cH
	}
	dL = iL
	dM = iN
	goto bK
bL:
	m.StepsLeft = b - 1
	mJ = Fn1851(m, an, 162, dL, -1, 0)
	a = m.M
	b = m.StepsLeft
	mK = m.G1
	if mK == 1 {
		D = d
		E = j
		F = k
		G = l
		H = n
		I = p
		J = dL
		K = bR
		L = dM
		N = c
		O = cv
		P = e
		Q = cw
		R = an
		S = f
		T = cx
		U = cy
		V = cz
		W = cA
		X = g
		Y = w
		Z = q
		aa = o
		ab = r
		ac = cB
		ad = cC
		ae = s
		af = t
		ah = x
		ag = 4
		goto a
	}
	fI = mJ
	goto bM
bO:
	fO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fO == 0 {
		goto c3
	}
	iS = fO
c4:
	mO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dN = base.B2i32(0 < mO)
	aj = iS
	u = fO
	goto bP
c3:
	mN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = mN
	iS = f + 4
	goto c4
bQ:
	if dN != 0 {
		mQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
		fP = 0
		iT = fP
		iU = aj
		iV = fP
		cD = mQ
		dO = A + 32
		iW = fP
		goto bR
	}
	i9 = dN
	cF = fJ
	ao = 0
	at = fK
	au = fL
	dU = fM
	av = fN
	goto b4
bT:
	mS = *(*int32)(unsafe.Add(a, uint32(b5)))
	mT = int32(*(*int16)(unsafe.Add(a, uint32(j)+32)))
	if mS == mT {
		goto c5
	}
c6:
	mU = *(*int32)(unsafe.Add(a, uint32(e)+388))
	dQ = base.B2i32(mU == 0)
	goto bU
c5:
	*(*int32)(unsafe.Add(a, uint32(b5))) = -1
	goto c6
bV:
	if dQ != 0 {
		fS = fQ
		i0 = dQ
		goto b1
	}
	mW = *(*int32)(unsafe.Add(a, uint32(A)))
	mX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if cD != 0 {
		goto c7
	}
	iY = dO
c8:
	mZ = int32(*(*int16)(unsafe.Add(a, uint32(iY))))
	m0 = *(*int32)(unsafe.Add(a, uint32(mX+mZ*12)))
	dR = m0
	dS = mW
	goto bW
c7:
	mY = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	iY = mY + cE
	goto c8
bX:
	m.StepsLeft = b - 1
	m2 = Fn2496(m, d, dS, dR, g)
	a = m.M
	b = m.StepsLeft
	m3 = m.G1
	if m3 == 1 {
		D = d
		E = j
		F = k
		G = l
		H = n
		I = p
		J = cE
		K = b5
		L = aj
		N = c
		O = A
		P = e
		Q = dR
		R = cD
		S = f
		T = u
		U = dS
		V = dO
		W = dP
		X = g
		Y = w
		Z = q
		aa = o
		ab = r
		ac = aq
		ad = ar
		ae = s
		af = t
		ah = x
		ag = 5
		goto a
	}
	fR = m2
	goto bY
bZ:
	iZ = fR
	goto b0
b2:
	i1 = b5 + 4
	i2 = cE + 2
	dT = dP + 1
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i4 = base.B2i32(dT < i3)
	if dT < i3 {
		cE = i2
		b5 = i1
		fQ = fS
		iX = i4
		dP = dT
		goto bS
	}
	i5 = i2
	i6 = i1
	i7 = i4
	i8 = dT
	goto b3
b5:
	dV = i9
	goto b6
b7:
	if dV != 0 {
		fT = dV
		aw = dU
		goto o
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(d)))
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+16))
	na = *(*int32)(unsafe.Add(a, uint32(t+m9)+4))
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(na)+9)))
	nb = base.B2i32(ja == 0)
	if ja == 0 {
		fT = nb
		aw = dU
		goto o
	}
	nc = *(*int32)(unsafe.Add(a, uint32(A)))
	nd = *(*int32)(unsafe.Add(a, uint32(A)+20))
	dW = nd
	dX = nc
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn2451(m, d, g, dW, 0, dX)
	a = m.M
	b = m.StepsLeft
	nf = m.G1
	if nf == 1 {
		D = d
		E = j
		F = k
		G = l
		H = n
		I = p
		J = dW
		K = cF
		L = aj
		N = c
		O = A
		P = e
		Q = ao
		R = at
		S = f
		T = u
		U = au
		V = dX
		W = av
		X = g
		Y = w
		Z = q
		aa = o
		ab = r
		ac = aq
		ad = ar
		ae = s
		af = t
		ah = x
		ag = 6
		goto a
	}
	goto ca
cb:
	nh = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = nh + 1
	dY = base.B2i32(k == 0)
	goto cc
cd:
	if dY != 0 {
		jb = dY
		goto ch
	}
	nj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dZ = nj
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn2586(m, d, g, A, dZ, c, aj, k, -1, ao)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		D = d
		E = j
		F = k
		G = l
		H = n
		I = p
		J = dZ
		K = cF
		L = aj
		N = c
		O = A
		P = e
		Q = ao
		R = at
		S = f
		T = u
		U = au
		V = aw
		W = av
		X = g
		Y = w
		Z = q
		aa = o
		ab = r
		ac = aq
		ad = ar
		ae = s
		af = t
		ah = x
		ag = 7
		goto a
	}
	goto cg
ci:
	d0 = jb
	goto cj
ck:
	if d0 != 0 {
		d2 = d0
		a8 = cF
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if b6 == 0 {
		goto q
	}
	no = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if no == b6 {
		goto c9
	}
da:
	nq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if b6 != nq {
		goto q
	}
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	nr = base.B2i32(jd == 8)
	if jd == 8 {
		d2 = nr
		a8 = b6
		goto g
	}
q:
	ns = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d1 = ns
	fU = b6
	goto cl
c9:
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	np = base.B2i32(jc == 8)
	if jc == 8 {
		d2 = np
		a8 = b6
		goto g
	}
	goto da
cm:
	je = 1
	m.StepsLeft = b - 1
	Fn2586(m, d, g, A, d1, c, aj, l, je, ao)
	a = m.M
	b = m.StepsLeft
	nu = m.G1
	if nu == je {
		D = d
		E = j
		F = k
		G = l
		H = n
		I = p
		J = d1
		K = fU
		L = aj
		N = c
		O = A
		P = e
		Q = ao
		R = at
		S = f
		T = u
		U = au
		V = aw
		W = av
		X = g
		Y = w
		Z = q
		aa = o
		ab = r
		ac = aq
		ad = ar
		ae = s
		af = t
		ah = x
		ag = 8
		goto a
	}
	goto cn
co:
	nw = base.B2i32(u == 0)
	if u == 0 {
		ay = d
		az = j
		aA = k
		aB = l
		aC = n
		aD = p
		aE = nw
		aF = a8
		aG = aj
		aH = c
		aI = A
		aJ = e
		aK = ao
		aL = at
		aM = f
		aN = u
		aO = au
		aP = v
		aQ = aw
		aR = av
		aS = g
		aT = as
		aU = w
		aV = q
		aW = o
		aX = r
		aY = aq
		aZ = ar
		a0 = s
		a1 = t
		a2 = x
		goto b
	}
	nx = *(*int32)(unsafe.Add(a, uint32(e)+380))
	if uint32(nx) <= uint32(u) {
		goto db
	}
	ny = *(*int32)(unsafe.Add(a, uint32(e)+372))
	if uint32(ny) <= uint32(u) {
		goto dc
	}
	nz = *(*int32)(unsafe.Add(a, uint32(e)+376))
	if !(uint32(u) < uint32(nz)) {
		jg = *(*int32)(unsafe.Add(a, uint32(e)+360))
		*(*int32)(unsafe.Add(a, uint32(u))) = jg
		*(*int32)(unsafe.Add(a, uint32(e)+360)) = u
		ay = d
		az = j
		aA = k
		aB = l
		aC = n
		aD = p
		aE = jg
		aF = a8
		aG = aj
		aH = c
		aI = A
		aJ = e
		aK = ao
		aL = at
		aM = f
		aN = u
		aO = au
		aP = v
		aQ = aw
		aR = av
		aS = g
		aT = as
		aU = w
		aV = q
		aW = o
		aX = r
		aY = aq
		aZ = ar
		a0 = s
		a1 = t
		a2 = x
		goto b
	}
db:
	nA = *(*int32)(unsafe.Add(a, uint32(e)+552))
	cG = base.B2i32(nA == 0)
	goto cp
dc:
	jf = *(*int32)(unsafe.Add(a, uint32(e)+368))
	*(*int32)(unsafe.Add(a, uint32(u))) = jf
	*(*int32)(unsafe.Add(a, uint32(e)+368)) = u
	ay = d
	az = j
	aA = k
	aB = l
	aC = n
	aD = p
	aE = jf
	aF = a8
	aG = aj
	aH = c
	aI = A
	aJ = e
	aK = ao
	aL = at
	aM = f
	aN = u
	aO = au
	aP = v
	aQ = aw
	aR = av
	aS = g
	aT = as
	aU = w
	aV = q
	aW = o
	aX = r
	aY = aq
	aZ = ar
	a0 = s
	a1 = t
	a2 = x
	goto b
cq:
	jh = nB
	goto cr
cs:
	nC = m.G1
	if base.B2i32(nC == 0)|base.B2i32(v == 9) != 0 {
		goto dd
	}
de:
	nE = m.G1
	if nE == 0 {
		ay = d
		az = j
		aA = k
		aB = l
		aC = n
		aD = p
		aE = cG
		aF = a8
		aG = aj
		aH = c
		aI = A
		aJ = e
		aK = ao
		aL = at
		aM = f
		aN = u
		aO = au
		aP = v
		aQ = aw
		aR = av
		aS = g
		aT = as
		aU = w
		aV = q
		aW = o
		aX = r
		aY = aq
		aZ = ar
		a0 = s
		a1 = t
		a2 = x
		goto b
	}
	goto ct
dd:
	m.StepsLeft = b - 1
	Fn1656(m, e, u)
	a = m.M
	b = m.StepsLeft
	nD = m.G1
	if nD == 1 {
		D = d
		E = j
		F = k
		G = l
		H = n
		I = p
		J = cG
		K = a8
		L = aj
		N = c
		O = A
		P = e
		Q = ao
		R = at
		S = f
		T = u
		U = au
		V = aw
		W = av
		X = g
		Y = w
		Z = q
		aa = o
		ab = r
		ac = aq
		ad = ar
		ae = s
		af = t
		ah = x
		ag = 9
		goto a
	}
	goto de
cu:
	nG = *(*int32)(unsafe.Add(a, _consts[43]))
	d3 = base.B2i32(nG == 0)
	goto cv
cw:
	if d3 != 0 {
		jk = d3
		d5 = a8
		goto cC
	}
	nI = *(*int32)(unsafe.Add(a, _consts[41]))
	d4 = nI
	goto cx
cy:
	m.StepsLeft = b - 1
	nK = m.T0[d4].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	nL = m.G1
	if nL == 1 {
		D = d
		E = j
		F = k
		G = l
		H = n
		I = p
		J = d4
		K = a8
		L = aj
		N = c
		O = A
		P = e
		Q = ao
		R = at
		S = f
		T = u
		U = au
		V = aw
		W = av
		X = g
		Y = w
		Z = q
		aa = o
		ab = r
		ac = aq
		ad = ar
		ae = s
		af = t
		ah = x
		ag = 10
		goto a
	}
	fV = nK
	goto cz
cA:
	nN = 18705640
	nO = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = nO - fV
	nP = 18705676
	nQ = *(*int32)(unsafe.Add(a, _consts[45]))
	ji = nQ - 1
	*(*int32)(unsafe.Add(a, _consts[45])) = ji
	jj = ji
	goto cB
cD:
	nS = *(*int32)(unsafe.Add(a, _consts[46]))
	cH = nS
	goto cE
cF:
	m.StepsLeft = b - 1
	m.T0[cH].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	nU = m.G1
	if nU == 1 {
		D = d
		E = j
		F = k
		G = l
		H = n
		I = p
		J = cH
		K = d5
		L = aj
		N = c
		O = A
		P = e
		Q = ao
		R = at
		S = f
		T = u
		U = au
		V = aw
		W = av
		X = g
		Y = w
		Z = q
		aa = o
		ab = r
		ac = aq
		ad = ar
		ae = s
		af = t
		ah = x
		ag = 11
		goto a
	}
	goto cG
cI:
	*(*int32)(unsafe.Add(a, uint32(d7)+108)) = d6 + 1
	jM = *(*int32)(unsafe.Add(a, uint32(d7)+104))
	jN = d6 * 20
	cI = jM + jN
	*(*int32)(unsafe.Add(a, uint32(cI)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(cI)+8)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = fW
	*(*int32)(unsafe.Add(a, uint32(cI))) = 162
	jO = cI
	jP = jM
	jQ = jN
	goto cJ
cK:
	fX = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if fX != 0 {
		d = ay
		j = az
		k = aA
		l = aB
		n = aC
		p = aD
		hO = aE
		fl = aF
		ce = aG
		c = fX
		bP = aI
		e = aJ
		a3 = aK
		bh = aL
		f = aM
		a4 = aN
		a5 = aO
		v = aP
		bJ = aQ
		bQ = aR
		g = aS
		as = aT
		w = aU
		q = aV
		o = aW
		r = aX
		a6 = aY
		a7 = aZ
		s = a0
		t = a1
		x = a2
		goto a1
	}
	jR = fX
	goto cL
I:
	jU = 1
	jV = 0
	if cK != 0 {
		eT = fY
		da = cJ
		eU = fZ
		eV = f0
		eW = d8
		eX = f1
		hK = f2
		eY = cK
		eZ = f3
		hL = f4
		e0 = f5
		e1 = f6
		e2 = f7
		e3 = f8
		e4 = d9
		e5 = f9
		e6 = ga
		e7 = gb
		e8 = gc
		e9 = gd
		fa = ge
		fb = ea
		fc = jV
		fd = gf
		fe = gg
		ff = jU
		fg = gh
		fh = gi
		fi = gj
		fj = gk
		gY = gZ
		goto B
	}
	jW = cK
	jX = jV
	jY = jU
	goto J
K:
	eb = *(*int32)(unsafe.Add(a, uint32(cJ)+60))
	gl = *(*int32)(unsafe.Add(a, uint32(cJ)))
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(gl))))
	if jZ != 0 {
		goto df
	}
	gn = ea
dg:
	j4 = *(*int32)(unsafe.Add(a, uint32(eb)+68))
	if j4 != 0 {
		goto dh
	}
	j6 = eb + 60
	j7 = eb - -64
di:
	j8 = *(*int32)(unsafe.Add(a, uint32(j6)))
	if j8 != 0 {
		goto dj
	}
dk:
	n7 = *(*int32)(unsafe.Add(a, _consts[49]))
	ed = n7
dl:
	n8 = base.B2i32(ed == 0)
	if ed == 0 {
		bO = d9
		goto d
	}
	ke = n8
	kf = ed
	kg = base.B2i32(d8 != 0)
	goto L
df:
	gm = gl + 1
	j0 = jZ
	j1 = ea
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j2 = (j1 + j0&223) * -1640531535
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(gm))))
	if j3 != 0 {
		gm = gm + 1
		j0 = j3
		j1 = j2
		goto dm
	}
	gn = j2
	goto dg
dh:
	n0 = *(*int32)(unsafe.Add(a, uint32(eb)+56))
	n1 = base.I32_rem_u_s(gn, n0)
	j5 = j4 + n1<<3
	j6 = j5
	j7 = j5 + 4
	goto di
dj:
	j9 = j8
	ka = j7
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ka)))
	n2 = *(*int32)(unsafe.Add(a, uint32(ec)+16))
	if gn != n2 {
		goto r
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	gp = gl
	gq = n3
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(gq))))
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(gp))))
	if gr == kb {
		goto dp
	}
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(gr)+uint32(_consts[48]))))
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(kb)+uint32(_consts[48]))))
	if n5 != n6 {
		goto r
	}
dq:
	kc = 1
	gp = gp + kc
	gq = gq + kc
	goto do
r:
	kd = j9 - 1
	if kd != 0 {
		j9 = kd
		ka = ec
		goto dn
	}
	goto dk
dp:
	if gr != 0 {
		goto dq
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(ec)+8))
	ed = n4
	goto dl
N:
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = gt
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = gt
	gu = base.B2i32(bb == gt)
	goto O
P:
	if gu != 0 {
		ek = cL
		gG = gs
		el = cM
		em = cN
		en = cO
		eo = ee
		ep = ef
		eq = cP
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(B)+20))
	ob = base.B2i32(bM <= 0)
	if bM <= 0 {
		by = ob
		bz = cL
		bA = bM
		bB = cM
		bC = cN
		bD = cO
		bE = ee
		bF = ef
		bG = cP
		bI = bd
		goto c
	}
	cQ = int32(*(*int16)(unsafe.Add(a, uint32(ap)+34)))
	gv = cL
	gw = cM
	ki = cN
	kj = cO
	cR = 0
	gx = cP
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < cQ {
		goto ds
	}
	gB = gv
	gC = gw
	gD = ki
	gE = kj
	gF = gx
dt:
	ej = cR + 1
	oi = base.B2i32(ej != bM)
	if ej != bM {
		gv = gB
		gw = gC
		ki = gD
		kj = gE
		cR = ej
		gx = gF
		goto dr
	}
	by = oi
	bz = gB
	bA = bM
	bB = gC
	bC = gD
	bD = gE
	bE = ej
	bF = cQ
	bG = gF
	bI = bd
	goto c
j:
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(B)+24)))
	if oj != 0 {
		goto k
	}
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(z)+34)))
	if ok&8 != 0 {
		goto k
	}
	ol = *(*int32)(unsafe.Add(a, uint32(ai)+112))
	if ol != 0 {
		goto k
	}
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+20)))
	om = base.B2i32(kn == 0)
	if kn == 0 {
		by = om
		bz = ek
		bA = gG
		bB = el
		bC = em
		bD = en
		bE = eo
		bF = ep
		bG = eq
		bI = bd
		goto c
	}
k:
	er = C + 12
	cZ = ek
	bT = C + 8
	b7 = el
	b8 = em
	al = en
	am = eo
	bN = ep
	b9 = eq
	goto Q
ds:
	cS = *(*int32)(unsafe.Add(a, uint32(B+cR<<3)+40))
	gy = gv
	cT = gw
	bS = 0
	cU = gx
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oc = *(*int32)(unsafe.Add(a, uint32(bS<<2+bb)))
	if oc < 0 {
		goto dv
	}
dw:
	oe = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	eg = oe + bS*12
	if cS != 0 {
		goto dx
	}
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+10)))
	if oh&1 != 0 {
		ek = eg
		gG = bM
		el = cT
		em = bS
		en = cS
		eo = cR
		ep = cQ
		eq = cU
		goto j
	}
	cW = eg
	cX = cT
	cY = cU
l:
	gA = bS + 1
	if cQ != gA {
		gy = cW
		cT = cX
		bS = gA
		cU = cY
		goto du
	}
	gB = cW
	gC = cX
	gD = gA
	gE = cS
	gF = cY
	goto dt
dv:
	if bf == 0 {
		cW = gy
		cX = cT
		cY = cU
		goto l
	}
	od = int32(*(*int16)(unsafe.Add(a, uint32(ap)+32)))
	if bS != od {
		cW = gy
		cX = cT
		cY = cU
		goto l
	}
	goto dw
dx:
	of = *(*int32)(unsafe.Add(a, uint32(eg)))
	gz = cS
	cV = of
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(gz))))
	if eh == ei {
		goto dz
	}
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(eh)+uint32(_consts[48]))))
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(ei)+uint32(_consts[48]))))
	og = base.B2i32(kk != kl)
	if kk != kl {
		cW = cV
		cX = og
		cY = ei
		goto l
	}
dA:
	km = 1
	gz = gz + km
	cV = cV + km
	goto dy
dz:
	if eh != 0 {
		goto dA
	}
	ek = cV
	gG = bM
	el = eh
	em = bS
	en = cS
	eo = cR
	ep = cQ
	eq = ei
	goto j
R:
	m.StepsLeft = b - 1
	oo = Fn2433(m, ai, ap, B, er, bT)
	a = m.M
	b = m.StepsLeft
	op = m.G1
	if op == 1 {
		D = ai
		E = ap
		F = a9
		G = ba
		H = bb
		I = bf
		J = er
		K = cZ
		L = bT
		N = B
		O = b7
		P = z
		Q = b8
		R = al
		S = C
		T = am
		U = bc
		V = bN
		W = b9
		X = bk
		Y = bl
		Z = bg
		aa = bm
		ab = bn
		ac = bo
		ad = bp
		ae = bq
		af = br
		ah = bd
		ag = 12
		goto a
	}
	gH = oo
	goto S
T:
	if gH == 0 {
		os = *(*int32)(unsafe.Add(a, uint32(ai)))
		es = os
		goto U
	}
	if bg == 0 {
		bO = C
		goto d
	}
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(z)+83)))
	or = base.B2i32(ko == 0)
	if ko == 0 {
		by = or
		bz = cZ
		bA = bT
		bB = b7
		bC = b8
		bD = al
		bE = am
		bF = bN
		bG = b9
		bI = bd
		goto c
	}
	bO = C
	goto d
V:
	m.StepsLeft = b - 1
	ou = Fn1677(m, es, 56)
	a = m.M
	b = m.StepsLeft
	ov = m.G1
	if ov == 1 {
		D = ai
		E = ap
		F = a9
		G = ba
		H = bb
		I = bf
		J = es
		K = cZ
		L = bT
		N = B
		O = b7
		P = z
		Q = b8
		R = al
		S = C
		T = am
		U = bc
		V = bN
		W = b9
		X = bk
		Y = bl
		Z = bg
		aa = bm
		ab = bn
		ac = bo
		ad = bp
		ae = bq
		af = br
		ah = bd
		ag = 13
		goto a
	}
	ak = ou
	goto W
X:
	et = es
	goto Y
Z:
	if et != 0 {
		kO = et
		bs = bT
		bt = b7
		bu = b8
		bv = bN
		bw = b9
		bH = bd
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(ak))) = 4294967297
	cd = 0
	*(*int64)(unsafe.Add(a, uint32(ak+32))) = cd
	*(*int64)(unsafe.Add(a, uint32(ak+40))) = cd
	*(*int64)(unsafe.Add(a, uint32(ak+48))) = cd
	kp = ak + 24
	*(*int64)(unsafe.Add(a, uint32(kp))) = cd
	gI = ak + 16
	*(*int64)(unsafe.Add(a, uint32(gI))) = cd
	gJ = ak + 8
	*(*int64)(unsafe.Add(a, uint32(gJ))) = cd
	gK = *(*int32)(unsafe.Add(a, uint32(ai)+44))
	*(*int32)(unsafe.Add(a, uint32(kp))) = gK
	eu = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = eu
	oy = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = oy
	kq = 1
	*(*int32)(unsafe.Add(a, uint32(ai)+44)) = gK + kq
	oz = *(*int32)(unsafe.Add(a, uint32(eu)+24))
	kr = oz + kq
	*(*int32)(unsafe.Add(a, uint32(eu)+24)) = kr
	ev = base.B2i32(ba == 0)
	gL = kr
	bU = gJ
	ca = gK
	cb = gI
	goto aa
ab:
	if ev != 0 {
		ks = ev
		gM = gL
		goto af
	}
	oB = *(*int32)(unsafe.Add(a, uint32(C)+8))
	oC = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ew = oC
	ex = oB
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn2587(m, ai, ak, ap, ew, B, ex, ba, -1)
	a = m.M
	b = m.StepsLeft
	oE = m.G1
	if oE == 1 {
		D = ai
		E = ap
		F = a9
		G = ba
		H = bb
		I = bf
		J = ew
		K = ak
		L = ex
		N = B
		O = bU
		P = z
		Q = ca
		R = al
		S = C
		T = am
		U = bc
		V = bN
		W = cb
		X = bk
		Y = bl
		Z = bg
		aa = bm
		ab = bn
		ac = bo
		ad = bp
		ae = bq
		af = br
		ah = bd
		ag = 14
		goto a
	}
	goto ae
ag:
	ey = ks
	goto ah
ai:
	if ey != 0 {
		c1 = ey
		c2 = gM
		c3 = bN
		c6 = bd
		goto f
	}
	p9 = *(*int64)(unsafe.Add(a, uint32(z)+32))
	oH = *(*int32)(unsafe.Add(a, uint32(C)+12))
	oI = *(*int32)(unsafe.Add(a, uint32(C)+8))
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(B+bc)+25)))
	bV = oJ
	ez = oH
	bW = oI
	c5 = p9
	goto aj
ak:
	kt = 1
	m.StepsLeft = b - 1
	Fn2587(m, ai, ak, ap, ez, B, bW, a9, kt)
	a = m.M
	b = m.StepsLeft
	oL = m.G1
	if oL == kt {
		D = ai
		E = ap
		F = a9
		G = ba
		H = bb
		I = bf
		J = bV
		K = ak
		L = ez
		N = B
		O = bU
		P = z
		Q = ca
		R = al
		S = C
		T = am
		U = bc
		V = bW
		W = cb
		X = bk
		Y = bl
		Z = bg
		aa = bm
		ab = bn
		ac = bo
		ad = bp
		ae = bq
		af = br
		ah = c5
		ag = 15
		goto a
	}
	goto al
am:
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(B)+24)))
	if ku != 0 {
		c1 = bV
		c2 = ku
		c3 = bW
		c6 = c5
		goto f
	}
	k0 = c5 & 34359738368
	c0 = base.B2i32(k0 != 0)
	eJ = k0
	goto an
ao:
	if c0 != 0 {
		gV = bV
		goto n
	}
	kv = base.B2i32(bV&253 != 8)
	if bV&253 != 8 {
		gV = kv
		goto n
	}
	gN = kv
	goto ap
aq:
	kw = 0
	oP = m.G1
	if oP == 2 {
		goto dB
	}
	eB = B
	cc = ai
	gO = bc
	kx = kw
dC:
	oY = m.G1
	if oY == 2 {
		goto dD
	}
	ky = kw
dE:
	o5 = m.G1
	if o5 == 0 {
		goto dF
	}
	gP = eB
	gQ = gO
	gR = kx
dG:
	o8 = m.G1
	if o8 == 0 {
		goto dH
	}
	gT = gP
dI:
	pd = m.G1
	kE = 0
	if base.B2i32(pd == kE)|base.B2i32(ky == kE) != 0 {
		goto dJ
	}
	kF = cc
dK:
	pg = m.G1
	if pg != 0 {
		goto dL
	}
	kG = base.B2i32(kF != 0)
dM:
	eC = kG
m:
	ph = m.G1
	if ph == 0 {
		kH = eC
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	pr = m.G1
	if pr == 1 {
		D = ai
		E = ap
		F = a9
		G = ba
		H = bb
		I = bf
		J = gN
		K = ak
		L = c0
		N = B
		O = bU
		P = z
		Q = ca
		R = al
		S = C
		T = am
		U = bc
		V = bW
		W = cb
		X = bk
		Y = bl
		Z = bg
		aa = bm
		ab = bn
		ac = bo
		ad = bp
		ae = bq
		af = br
		ah = eJ
		ag = 16
		goto a
	}
	eE = kH
	goto ar
dB:
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS - 16
	oT = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(oT)))
	oU = *(*int32)(unsafe.Add(a, uint32(eA)))
	oV = *(*int32)(unsafe.Add(a, uint32(eA)+8))
	oW = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	oX = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	eB = oX
	cc = oU
	gO = oV
	kx = oW
	goto dC
dN:
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(pj))) = gU
	pk = m.G2
	pl = m.G2
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(pk))) = pm + 4
	pn = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = cc
	*(*int32)(unsafe.Add(a, uint32(eD)+4)) = gT
	*(*int32)(unsafe.Add(a, uint32(eD)+8)) = gQ
	*(*int32)(unsafe.Add(a, uint32(eD)+12)) = gR
	po = m.G2
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(po))) = pq + 16
	kH = 0
	goto s
dD:
	oZ = m.G2
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o1 - 4
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	ky = o4
	goto dE
dF:
	if gO == 0 {
		goto dO
	}
	kA = 130
dP:
	kB = *(*int32)(unsafe.Add(a, uint32(eB)))
	o7 = *(*int32)(unsafe.Add(a, uint32(kB)+56))
	gP = o7
	gQ = kB
	gR = kA
	goto dG
dO:
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+25)))
	if o6 == 10 {
		goto dQ
	}
	kz = 130
dR:
	kA = kz
	goto dP
dQ:
	kz = 129
	goto dR
dH:
	if gP == 0 {
		goto dS
	}
dT:
	kD = 0
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+27)))
	if pc&1 != 0 {
		eC = kD
		goto m
	}
	gT = kD
	goto dI
dS:
	gS = 0
	o9 = *(*int32)(unsafe.Add(a, uint32(cc)))
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+16))
	kC = *(*int32)(unsafe.Add(a, uint32(pa)+28))
	if kC == gS {
		eC = gS
		goto m
	}
	pb = *(*int32)(unsafe.Add(a, uint32(kC)+48))
	if pb == 0 {
		eC = gS
		goto m
	}
	goto dT
dJ:
	gU = 0
	m.StepsLeft = b - 1
	pe = Fn2387(m, cc, gQ, gR, gU, gU)
	a = m.M
	b = m.StepsLeft
	pf = m.G1
	if pf == 1 {
		goto dN
	}
	kF = pe
	goto dK
dL:
	kG = gT
	goto dM
as:
	kI = base.B2i32(eE == 0)
	if eE == 0 {
		c1 = kI
		c2 = c0
		c3 = bW
		c6 = eJ
		goto f
	}
	kJ = kI
	goto at
au:
	kK = *(*int32)(unsafe.Add(a, uint32(ai)+112))
	if kK != 0 {
		goto dU
	}
	eF = ai
dV:
	pu = int32(*(*uint16)(unsafe.Add(a, uint32(eF)+27)))
	kL = pu | 2
	*(*uint16)(unsafe.Add(a, uint32(eF)+27)) = uint16(kL)
	kM = eF
	kN = kL
	goto av
dU:
	eF = kK
	goto dV
aw:
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn2112(m, z, ak)
	a = m.M
	b = m.StepsLeft
	px = m.G1
	if px == 1 {
		D = ai
		E = ap
		F = a9
		G = ba
		H = bb
		I = bf
		J = c1
		K = ak
		L = c2
		N = B
		O = bU
		P = z
		Q = ca
		R = al
		S = C
		T = am
		U = bc
		V = c3
		W = cb
		X = bk
		Y = bl
		Z = bg
		aa = bm
		ab = bn
		ac = bo
		ad = bp
		ae = bq
		af = br
		ah = c6
		ag = 17
		goto a
	}
	goto az
aB:
	ax = *(*int32)(unsafe.Add(a, uint32(C)+8))
	pz = base.B2i32(ax == 0)
	if ax == 0 {
		by = pz
		bz = ax
		bA = bs
		bB = bt
		bC = bu
		bD = al
		bE = am
		bF = bv
		bG = bw
		bI = bH
		goto c
	}
	pA = *(*int32)(unsafe.Add(a, uint32(z)+380))
	if uint32(pA) <= uint32(ax) {
		goto dW
	}
	pB = *(*int32)(unsafe.Add(a, uint32(z)+372))
	if uint32(pB) <= uint32(ax) {
		goto dX
	}
	pC = *(*int32)(unsafe.Add(a, uint32(z)+376))
	if !(uint32(ax) < uint32(pC)) {
		kQ = *(*int32)(unsafe.Add(a, uint32(z)+360))
		*(*int32)(unsafe.Add(a, uint32(ax))) = kQ
		*(*int32)(unsafe.Add(a, uint32(z)+360)) = ax
		by = kQ
		bz = ax
		bA = bs
		bB = bt
		bC = bu
		bD = al
		bE = am
		bF = bv
		bG = bw
		bI = bH
		goto c
	}
dW:
	pD = *(*int32)(unsafe.Add(a, uint32(z)+552))
	c4 = base.B2i32(pD == 0)
	bx = ax
	goto aC
dX:
	kP = *(*int32)(unsafe.Add(a, uint32(z)+368))
	*(*int32)(unsafe.Add(a, uint32(ax))) = kP
	*(*int32)(unsafe.Add(a, uint32(z)+368)) = ax
	by = kP
	bz = ax
	bA = bs
	bB = bt
	bC = bu
	bD = al
	bE = am
	bF = bv
	bG = bw
	bI = bH
	goto c
aD:
	kR = pE
	goto aE
aF:
	pF = m.G1
	if base.B2i32(pF == 0)|base.B2i32(bj == 18) != 0 {
		goto dY
	}
dZ:
	pH = m.G1
	if pH == 0 {
		by = c4
		bz = bx
		bA = bs
		bB = bt
		bC = bu
		bD = al
		bE = am
		bF = bv
		bG = bw
		bI = bH
		goto c
	}
	goto aG
dY:
	m.StepsLeft = b - 1
	Fn1656(m, z, bx)
	a = m.M
	b = m.StepsLeft
	pG = m.G1
	if pG == 1 {
		D = ai
		E = ap
		F = a9
		G = ba
		H = bb
		I = bf
		J = c4
		K = bx
		L = bs
		N = B
		O = bt
		P = z
		Q = bu
		R = al
		S = C
		T = am
		U = bc
		V = bv
		W = bw
		X = bk
		Y = bl
		Z = bg
		aa = bm
		ab = bn
		ac = bo
		ad = bp
		ae = bq
		af = br
		ah = bH
		ag = 18
		goto a
	}
	goto dZ
aH:
	pJ = *(*int32)(unsafe.Add(a, _consts[43]))
	eG = base.B2i32(pJ == 0)
	goto aI
aJ:
	if eG != 0 {
		kW = eG
		gX = bs
		goto aP
	}
	pL = *(*int32)(unsafe.Add(a, _consts[41]))
	eH = pL
	goto aK
aL:
	m.StepsLeft = b - 1
	pN = m.T0[eH].(func(*base.Module, int32) int32)(m, bx)
	a = m.M
	b = m.StepsLeft
	pO = m.G1
	if pO == 1 {
		D = ai
		E = ap
		F = a9
		G = ba
		H = bb
		I = bf
		J = eH
		K = bx
		L = bs
		N = B
		O = bt
		P = z
		Q = bu
		R = al
		S = C
		T = am
		U = bc
		V = bv
		W = bw
		X = bk
		Y = bl
		Z = bg
		aa = bm
		ab = bn
		ac = bo
		ad = bp
		ae = bq
		af = br
		ah = bH
		ag = 19
		goto a
	}
	gW = pN
	goto aM
aN:
	pQ = 18705640
	kS = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = kS - gW
	pR = 18705676
	pS = *(*int32)(unsafe.Add(a, _consts[45]))
	kT = pS - 1
	*(*int32)(unsafe.Add(a, _consts[45])) = kT
	kU = kT
	kV = kS
	goto aO
aQ:
	pU = *(*int32)(unsafe.Add(a, _consts[46]))
	eI = pU
	goto aR
aS:
	m.StepsLeft = b - 1
	m.T0[eI].(func(*base.Module, int32))(m, bx)
	a = m.M
	b = m.StepsLeft
	pW = m.G1
	if pW == 1 {
		D = ai
		E = ap
		F = a9
		G = ba
		H = bb
		I = bf
		J = eI
		K = bx
		L = gX
		N = B
		O = bt
		P = z
		Q = bu
		R = al
		S = C
		T = am
		U = bc
		V = bv
		W = bw
		X = bk
		Y = bl
		Z = bg
		aa = bm
		ab = bn
		ac = bo
		ad = bp
		ae = bq
		af = br
		ah = bH
		ag = 20
		goto a
	}
	goto aT
aU:
	kX = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if kX != 0 {
		kh = by
		cL = bz
		gs = bA
		B = kX
		cM = bB
		cN = bC
		cO = bD
		ee = bE
		ef = bF
		cP = bG
		bd = bI
		goto M
	}
	goto aV
aW:
	m.G0 = bO + 16
	goto aX
}
func Fn2579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var N, iX, iY, iZ, i0, i1, h, i2, i3, i4, i5, i6, i7, i8, i9, ja int32
	var jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq int32
	var bv, at, au, aC, ac, dl, dm, eH, dn, eI, do, dp, dq, dr, ds, dt int32
	var du, dv, dw, dx, dy, dz, dA, dB, dC, jr, js, jt, ju, jv, jw, jx int32
	var l, jy, eJ, jz, bw, f, jA, eK, jB, eL, eM, dD, jC, eN, jD, jE int32
	var eO, eP, b, jF, dE, jG, eQ, dF, eR, eS, eT, g, j, k, n, o int32
	var eU, bx, dG, by, d, bz, bA, eV, P, eW, Q, bB, R, T, jH, jI int32
	var jJ, cj, e, dH, jK, dI, jL, ck, dJ, cl, jM, eX, eY, a2, aD, eZ int32
	var e0, dK, a3, dL, jN, dM, jO, jP, e1, e2, jQ, dN, jR, jS, a4, bC int32
	var aK, aL, jT, e3, jU, jV, e4, jW, dO, jX, e5, jY, e6, e7, a5, aM int32
	var e8, e9, fa, jZ, j0, j1, j2, bD, a6, a7, j3, fb, j4, j5, j6, dP int32
	var j7, fc, j8, fd, fe, a8, ff, fg, fh, bE, cm, bF, bG, bH, j9, cn int32
	var fi, fj, fk, co, bI, bJ, bK, aN, Z, S, ka, kb, cp, kc, fl, kd int32
	var fm, fn, ke, fo, kf, fp, kg, aa, a9, bL, aE, kh, fq, ki, kj, kk int32
	var dQ, kl, fr, km, fs, ft, ba, fu, fv, fw, cq, fx, cr, kn, fy, ko int32
	var bM, cs, kp, fz, kq, fA, kr, ks, dR, kt, ct, ku, fB, fC, bN, fD int32
	var fE, fF, dS, fG, cu, cv, kv, kw, bb, kx, ky, fH, fI, fJ, cw, av int32
	var aO, aw, ax, p, kz, kA, cx, kB, fK, kC, fL, kD, fM, kE, cy, bO int32
	var kF, fN, kG, fO, kH, kI, dT, kJ, cz, kK, fP, fQ, bP, fR, fS, fT int32
	var ay, dU, dV, bQ, kL, kM, fU, kN, bR, bS, bc, kO, fV, kP, fW, kQ int32
	var kR, dW, kS, fX, kT, fY, fZ, bT, f0, f1, f2, f3, f4, cA, kU, kV int32
	var f5, kW, bd, bU, bV, kX, f6, kY, kZ, k0, dX, k1, f7, k2, f8, f9 int32
	var be, ga, gb, gc, gd, ge, gf, cB, k3, gg, gh, k4, bf, bW, bX, bY int32
	var k5, gi, k6, k7, k8, dY, k9, gj, la, gk, gl, bg, gm, gn, gp, gq int32
	var gr, cC, lb, lc, ld, gs, le, bh, bZ, aP, aQ, lf, gt, lg, lh, li int32
	var dZ, lj, gu, lk, gv, gw, bi, gx, gy, gz, gA, cD, cE, ll, lm, gB int32
	var ln, bj, b0, b1, lo, gC, lp, cF, lq, lr, ls, lt, lu, aR, lv, lw int32
	var lx, ly, lz, lA, lB, az, cG, cH, cI, cJ, d0, gD, lC, lD, lE, lF int32
	var lG, lH, lI, gE, lJ, lK, gF, lL, cK, gG, gH, lM, gI, lN, lO, d1 int32
	var lP, cL, lQ, lR, aS, d2, d3, lS, lT, lU, lV, gJ, lW, lX, lY, lZ int32
	var l5, l6, l7, aT, l8, l9, ma, gK, mb, d4, mc, gL, md, gM, gN, gO int32
	var bk, gP, gQ, gR, gS, gT, cM, me, mf, gU, mg, b2, b3, bl, mh, gV int32
	var mi, gW, mj, mk, d5, ml, gX, mm, gY, gZ, b4, g0, g1, g2, g3, g4 int32
	var d6, mn, d7, mo, g5, g6, g7, g8, d8, g9, ha, hb, hc, hd, d9, ea int32
	var eb, cN, cO, mp, he, mq, hf, hg, ec, hh, cP, b5, cQ, af, aU, ag int32
	var mr, hi, cR, cS, ms, hj, mt, b6, bm, b7, mu, hk, mv, hl, mw, mx int32
	var hm, my, ed, mz, hn, ho, b8, hp, cT, cU, mA, mB, mC, cV, ee, mD int32
	var hq, hr, mE, aV, hs, mF, ht, hu, mG, hv, hw, hx, b9, cW, cX, mH int32
	var mI, hy, hz, ad, hA, aW, ae, bn, aF, hB, bo, bp, hC, cY, ef, mJ int32
	var mK, aA, cZ, mL, mM, mN, aG, mO, c0, mP, hD, mQ, ca, bq, mR, hE int32
	var mS, mT, mU, eg, mV, eh, mW, hF, mX, br, hG, hH, hI, ei, cb, bs int32
	var mY, hJ, c1, hK, hL, hM, c2, mZ, aH, m0, hN, ej, m1, c3, hO, hP int32
	var hQ, hR, cc, hS, m2, ek, m3, el, c4, hT, em, m4, c5, hU, hV, en int32
	var m5, c6, m6, eo, m7, ep, m8, cd, hW, m9, c7, hX, hY, eq, c8, hZ int32
	var er, h0, h1, h2, h3, h4, h5, h6, ce, aX, aY, ah, q, U, ai, O int32
	var V, W, X, na, nb, c9, nc, nd, ne, nf, da, ng, nh, ni, es, nj int32
	var nk, nl, db, nm, et, nn, no, h7, h8, np, h9, eu, nq, ia, nr, bt int32
	var ev, ns, ib, nt, dc, cf, nu, ic, nv, id, nw, nx, ew, ny, dd, nz int32
	var ie, ig, cg, ih, ii, ij, Y, ex, ey, aI, nA, nB, ik, nC, de, ch int32
	var aB, nD, il, nE, nF, nG, ez, nH, df, nI, im, aJ, eA, in, io, ip int32
	var iq, nJ, ir, nK, ab, dg, nL, is, nM, nN, nO, it, nP, iu, nQ, aZ int32
	var nR, iv, nS, nT, nU, nV, nW, dh, nX, nY, di, nZ, n0, n1, eB, n2 int32
	var n3, iw, n4, n5, ix, iy, iz, iA, dj, n6, n7, eC, n8, n9, oa, iB int32
	var ob, oc, od, iC, iD, oe, iE, bu, of, eD, iF, eE, iG, iH, og, iI int32
	var iJ, iK, iL, eF, iM, ci, a0, a1, oh, dk, oi, iN, oj, iO, iP, iQ int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, ok, iR, iS, ol, om, on int32
	var eG, iT, iU, iV, iW, r, s, t, u, v, w, x, y, z, A, B int32
	var C, D, E, F, G, H, I, J, K, L, oo, op, oq, or, os, ot int32
	var i, ou, ov, ow int32
	_, _ = n3, n4
	N = 0
	iX = m.G1
	if iX == 2 {
		goto r
	}
	bv = l0
	at = l1
	au = l2
	aC = l3
	ac = l4
	dl = N
	dm = N
	eH = N
	dn = N
	eI = N
	do = N
	dp = N
	dq = N
	dr = N
	ds = N
	dt = N
	du = N
	dv = N
	dw = N
	dx = N
	dy = N
	dz = N
	dA = N
	dB = N
	dC = N
s:
	jr = m.G1
	if jr == 2 {
		goto t
	}
	l = N
u:
	jy = m.G1
	if jy == 0 {
		goto v
	}
	bw = eH
	f = eI
w:
	jA = m.G1
	if jA == 0 {
		goto x
	}
	dD = dm
y:
	jC = m.G1
	eN = 0
	if base.B2i32(jC == eN)|base.B2i32(l == eN) != 0 {
		goto z
	}
	eO = bw
A:
	eP = dD
	b = eO
B:
	jF = m.G1
	if jF != 0 {
		goto C
	}
	dE = base.B2i32(at == 0)
D:
	jG = m.G1
	if jG == 0 {
		goto E
	}
	eS = dE
	eT = do
	g = dx
	j = dy
	k = dz
	n = dA
	o = dB
F:
	eU = bv
	bx = dl
	dG = eS
	by = dn
	d = eT
	bz = dp
	bA = dq
	eV = dr
	P = ds
	eW = dt
	Q = du
	bB = dv
	R = dw
	T = dC
G:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jH = m.G1
	if jH == 0 {
		goto H
	}
	cj = eU
	e = eV
	dH = eW
I:
	jK = m.G1
	if jK == 0 {
		goto J
	}
	eX = cj
	eY = dG
	a2 = dH
K:
	aD = eX
	eZ = bx
	e0 = eY
	dK = by
	a3 = bz
	dL = bA
L:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jN = m.G1
	if jN != 0 {
		goto M
	}
	dM = base.B2i32(aD == 1)
N:
	jO = m.G1
	if jO == 0 {
		goto O
	}
	a4 = eZ
	bC = dM
	aK = dK
	aL = dL
P:
	jT = m.G1
	if bC != 0 {
		goto Q
	}
	e3 = 1
R:
	if e3 != 0 {
		goto S
	}
	e5 = bC
T:
	jY = m.G1
	if jY == 0 {
		goto U
	}
	aM = a4
	e8 = e5
	e9 = aK
	fa = aL
V:
	jZ = m.G1
	if jZ == 0 {
		goto W
	}
	bD = e8
	a6 = e9
	a7 = fa
X:
	j3 = m.G1
	if bD != 0 {
		goto Y
	}
	fb = 1
Z:
	if fb != 0 {
		goto aa
	}
	fc = bD
ab:
	j8 = m.G1
	if j8 == 0 {
		goto ac
	}
	ff = aM
	fg = fc
	fh = a3
ad:
	bE = ff
	cm = fg
	bF = a6
	bG = fh
	bH = a7
e:
	j9 = m.G1
	if j9 == 0 {
		goto ae
	}
	fj = aD
	fk = cm
af:
	co = fj
	bI = bE
	bJ = fk
	bK = bF
	aN = bG
	Z = bH
	S = a2
f:
	ka = m.G1
	if ka == 0 {
		goto ag
	}
	cp = co
ah:
	kc = m.G1
	if kc == 0 {
		goto ai
	}
	aa = cp
	a9 = bI
	bL = bJ
	aE = bK
aj:
	kh = m.G1
	if bL != 0 {
		goto ak
	}
	fq = 1
al:
	if fq != 0 {
		goto am
	}
	fr = bL
an:
	km = m.G1
	if km == 0 {
		goto ao
	}
	fu = a9
	fv = fr
	fw = aN
ap:
	cq = fu
	fx = fv
	cr = fw
aq:
	kn = m.G1
	if kn == 0 {
		goto ar
	}
	bM = fx
	cs = bB
as:
	kp = m.G1
	if bM != 0 {
		goto at
	}
	fz = 1
au:
	if fz != 0 {
		goto av
	}
	ct = cs
aw:
	ku = m.G1
	if ku == 0 {
		goto ax
	}
	fD = cq
	fE = bM
	fF = cr
ay:
	dS = fD
	fG = fE
	cu = fF
	cv = ct
az:
	kv = m.G1
	if kv == 0 {
		goto aA
	}
	fI = dS
	fJ = fG
aB:
	cw = aa
	av = fI
	aO = fJ
	aw = aE
	ax = cu
	p = cv
g:
	kz = m.G1
	if kz == 0 {
		goto aC
	}
	cx = cw
aD:
	kB = m.G1
	if kB == 0 {
		goto aE
	}
	cy = cx
	bO = aO
aF:
	kF = m.G1
	if bO != 0 {
		goto aG
	}
	fN = 1
aH:
	if fN != 0 {
		goto aI
	}
	cz = cy
aJ:
	kK = m.G1
	if kK == 0 {
		goto aK
	}
	fR = av
	fS = bO
	fT = ax
aL:
	ay = cz
	dU = fR
	dV = fS
	bQ = fT
aM:
	kL = m.G1
	if kL == 0 {
		goto aN
	}
	bR = dU
	bS = dV
	bc = aw
aO:
	kO = m.G1
	if bS != 0 {
		goto aP
	}
	fV = 1
aQ:
	if fV != 0 {
		goto aR
	}
	fX = bS
aS:
	kT = m.G1
	if kT == 0 {
		goto aT
	}
	f0 = fX
	f1 = bc
	f2 = bQ
aU:
	f3 = f0
	f4 = f1
	cA = f2
aV:
	kU = m.G1
	if kU == 0 {
		goto aW
	}
	bd = bR
	bU = f3
	bV = f4
aX:
	kX = m.G1
	if bU != 0 {
		goto aY
	}
	f6 = 1
aZ:
	if f6 != 0 {
		goto a0
	}
	f7 = bU
a1:
	k2 = m.G1
	if k2 == 0 {
		goto a2
	}
	gb = bd
	gc = f7
	gd = cA
a3:
	ge = gb
	gf = gc
	cB = gd
a4:
	k3 = m.G1
	if k3 == 0 {
		goto a5
	}
	bf = ge
	bW = gf
	bX = bV
	bY = Z
a6:
	k5 = m.G1
	if bW != 0 {
		goto a7
	}
	gi = 1
a8:
	if gi != 0 {
		goto a9
	}
	gj = bW
ba:
	la = m.G1
	if la == 0 {
		goto bb
	}
	gm = bf
	gn = gj
	gp = cB
bc:
	gq = gm
	gr = gn
	cC = gp
bd:
	lb = m.G1
	if lb == 0 {
		goto be
	}
	bh = gq
	bZ = gr
	aP = bX
	aQ = bY
bf:
	lf = m.G1
	if bZ != 0 {
		goto bg
	}
	gt = 1
bh:
	if gt != 0 {
		goto bi
	}
	gu = bZ
bj:
	lk = m.G1
	if lk == 0 {
		goto bk
	}
	gy = bh
	gz = gu
	gA = aP
	cD = cC
	cE = aQ
bl:
	ll = m.G1
	if ll == 0 {
		goto bm
	}
	bj = gy
	b0 = gz
	b1 = gA
bn:
	lo = m.G1
	if b0 != 0 {
		goto bo
	}
	gC = 1
bp:
	if gC != 0 {
		goto bq
	}
	gL = b0
br:
	md = m.G1
	if md == 0 {
		goto bs
	}
	gP = bj
	gQ = gL
	gR = cD
bt:
	gS = gP
	gT = gQ
	cM = gR
bu:
	me = m.G1
	if me == 0 {
		goto bv
	}
	b2 = gS
	b3 = gT
	bl = b1
bw:
	mh = m.G1
	if b3 != 0 {
		goto bx
	}
	gV = 1
by:
	if gV != 0 {
		goto bz
	}
	gX = b3
bA:
	mm = m.G1
	if mm == 0 {
		goto bB
	}
	g0 = gX
	g1 = bl
	g2 = cM
bC:
	g3 = g0
	g4 = g1
	d6 = g2
bD:
	mn = m.G1
	if mn == 0 {
		goto bE
	}
	ha = b2
	hb = g3
	hc = g4
	hd = d6
bF:
	d9 = ha
	ea = hb
	eb = hc
	cN = hd
	cO = cE
j:
	mp = m.G1
	if mp == 0 {
		goto bG
	}
	cP = ay
	b5 = d9
	cQ = ea
	af = eb
	aU = cN
	ag = cO
h:
	mr = m.G1
	if mr == 0 {
		goto bH
	}
	cR = cP
	cS = cQ
bI:
	ms = m.G1
	if ms == 0 {
		goto bJ
	}
	b6 = cR
	bm = b5
	b7 = cS
bK:
	mu = m.G1
	if b7 != 0 {
		goto bL
	}
	hk = 1
bM:
	if hk != 0 {
		goto bN
	}
	ed = b6
bO:
	mz = m.G1
	if mz == 0 {
		goto bP
	}
	hp = ed
	cT = bm
	cU = b7
bQ:
	mA = m.G1
	if mA == 0 {
		goto bR
	}
	cV = hp
	ee = aU
bS:
	mD = m.G1
	if mD == 0 {
		goto bT
	}
	hy = cV
	hz = cT
	ad = cU
	hA = af
	aW = ee
	ae = ag
	bn = S
	aF = T
bU:
	hB = hy
	bo = hz
	bp = hA
	hC = P
	cY = Q
	ef = R
bV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	mJ = m.G1
	if mJ == 0 {
		goto bW
	}
	aA = hB
	cZ = hC
bX:
	mL = m.G1
	if base.B2i32(mL == 0)|base.B2i32(l == 13) != 0 {
		goto bY
	}
	aG = ef
bZ:
	mO = m.G1
	if mO != 0 {
		goto b0
	}
	c0 = base.B2i32(aA == aG)
b1:
	mP = m.G1
	if mP == 0 {
		goto b2
	}
	ca = c0
	bq = cY
b3:
	mR = m.G1
	if ca != 0 {
		goto b4
	}
	hE = 1
b5:
	if hE != 0 {
		goto b6
	}
	eh = aA
b7:
	mW = m.G1
	if mW == 0 {
		goto b8
	}
	hH = ca
	hI = bq
b9:
	ei = eh
	cb = hH
	bs = hI
k:
	mY = m.G1
	if mY == 0 {
		goto ca
	}
	hL = ei
	hM = bo
	c2 = bp
cb:
	mZ = m.G1
	if mZ == 0 {
		goto cc
	}
	h0 = hL
	h1 = hM
	h2 = ad
	h3 = c2
	h4 = ae
	h5 = cb
	h6 = aG
cd:
	ce = h0
	aX = h1
	aY = h2
	ah = h3
	q = aW
	U = h4
	ai = h5
	O = bn
	V = bs
	W = h6
	X = aF
d:
	na = m.G1
	if na == 0 {
		goto ce
	}
	c9 = ce
cf:
	nc = m.G1
	if nc == 0 {
		goto cg
	}
	da = c9
ch:
	ng = m.G1
	if base.B2i32(ng == 0)|base.B2i32(l == 15) != 0 {
		goto ci
	}
	es = da
cj:
	nj = m.G1
	if nj|es == 0 {
		goto ck
	}
	db = es
cl:
	nm = m.G1
	if base.B2i32(nm == 0)|base.B2i32(l == 16) != 0 {
		goto cm
	}
	h7 = db
cn:
	h8 = h7
co:
	np = m.G1
	if np == 0 {
		goto cp
	}
	bt = h8
	ev = aY
cq:
	ns = m.G1
	if ns == 0 {
		goto cr
	}
	dc = aX
	cf = ev
cs:
	nu = m.G1
	if cf != 0 {
		goto ct
	}
	ic = 1
cu:
	if ic != 0 {
		goto cv
	}
	dd = dc
cw:
	nz = m.G1
	if nz == 0 {
		goto cx
	}
	ih = cf
	ii = ah
	ij = ai
cy:
	Y = dd
	ex = ih
	ey = ii
	aI = ij
l:
	nA = m.G1
	if nA == 0 {
		goto cz
	}
	de = bt
	ch = ex
	aB = ey
cA:
	nD = m.G1
	if ch != 0 {
		goto cB
	}
	il = 1
cC:
	if il != 0 {
		goto cD
	}
	df = de
cE:
	nI = m.G1
	if nI == 0 {
		goto cF
	}
	in = df
	io = ch
cG:
	ip = in
	iq = io
cH:
	nJ = m.G1
	if nJ == 0 {
		goto cI
	}
	ab = ip
	dg = iq
cJ:
	nL = m.G1
	if nL == 0 {
		goto cK
	}
	aZ = dg
cL:
	nR = m.G1
	if aZ != 0 {
		goto cM
	}
	iv = 1
cN:
	if iv != 0 {
		goto cO
	}
cP:
	nV = m.G1
	if nV == 0 {
		goto cQ
	}
	dh = ab
cR:
	nX = m.G1
	if nX == 0 {
		goto cS
	}
	di = dh
cT:
	nZ = m.G1
	if base.B2i32(nZ == 0)|base.B2i32(l == 20) != 0 {
		goto cU
	}
	eB = di
cV:
	n2 = m.G1
	if n2 == 0 {
		goto cW
	}
	iy = eB
	iz = aZ
cX:
	iA = iy
	dj = iz
cY:
	n6 = m.G1
	if n6 == 0 {
		goto cZ
	}
	eC = iA
c0:
	n8 = m.G1
	if base.B2i32(n8 == 0)|base.B2i32(l == 21) != 0 {
		goto c1
	}
c2:
	oa = m.G1
	if oa == 0 {
		bu = dj
		goto c
	}
	iB = dj
c3:
	ob = m.G1
	if ob == 0 {
		goto c4
	}
	iE = iB
c5:
	bu = iE
c:
	of = m.G1
	if of == 0 {
		goto c6
	}
	iO = bu
	iP = aB
	iQ = aI
c7:
	aj = Y
	ak = iO
	al = iP
	am = q
	an = U
	ao = iQ
	ap = O
	aq = V
	ar = W
	as = X
b:
	ok = m.G1
	if ok == 0 {
		goto c8
	}
m:
	m.StepsLeft = c
	return
r:
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 - 100
	i1 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(i1)))
	i2 = *(*int32)(unsafe.Add(a, uint32(h)))
	i3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i5 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	i6 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	i7 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	i8 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	i9 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	ja = *(*int32)(unsafe.Add(a, uint32(h)+36))
	jb = *(*int32)(unsafe.Add(a, uint32(h)+40))
	jc = *(*int32)(unsafe.Add(a, uint32(h)+44))
	jd = *(*int32)(unsafe.Add(a, uint32(h)+48))
	je = *(*int32)(unsafe.Add(a, uint32(h)+52))
	jf = *(*int32)(unsafe.Add(a, uint32(h)+56))
	jg = *(*int32)(unsafe.Add(a, uint32(h)+60))
	jh = *(*int32)(unsafe.Add(a, uint32(h)+64))
	ji = *(*int32)(unsafe.Add(a, uint32(h)+68))
	jj = *(*int32)(unsafe.Add(a, uint32(h)+72))
	jk = *(*int32)(unsafe.Add(a, uint32(h)+76))
	jl = *(*int32)(unsafe.Add(a, uint32(h)+80))
	jm = *(*int32)(unsafe.Add(a, uint32(h)+84))
	jn = *(*int32)(unsafe.Add(a, uint32(h)+88))
	jo = *(*int32)(unsafe.Add(a, uint32(h)+92))
	jp = *(*int32)(unsafe.Add(a, uint32(h)+96))
	jq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bv = i2
	at = jq
	au = i3
	aC = i4
	ac = i5
	dl = i6
	dm = i7
	eH = i8
	dn = i9
	eI = ja
	do = jb
	dp = jc
	dq = jd
	dr = je
	ds = jf
	dt = jg
	du = jh
	dv = ji
	dw = jj
	dx = jk
	dy = jl
	dz = jm
	dA = jn
	dB = jo
	dC = jp
	goto s
a:
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	*(*int32)(unsafe.Add(a, uint32(op))) = L
	oq = m.G2
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = os + 4
	ot = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+76)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+80)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+84)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+96)) = K
	ou = m.G2
	ov = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(ou))) = ow + 100
	m.StepsLeft = c
	return
t:
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju - 4
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	l = jx
	goto u
v:
	eJ = *(*int32)(unsafe.Add(a, uint32(bv)))
	jz = *(*int32)(unsafe.Add(a, uint32(eJ)+8))
	bw = jz
	f = eJ
	goto w
x:
	if bw != 0 {
		eP = dm
		b = bw
		goto B
	}
	eK = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if eK == 0 {
		goto c9
	}
	eM = eK
da:
	dD = eM
	goto y
c9:
	jB = int32(*(*uint16)(unsafe.Add(a, uint32(f)+27)))
	eL = jB | 128
	*(*uint16)(unsafe.Add(a, uint32(f)+27)) = uint16(eL)
	eM = eL
	goto da
z:
	m.StepsLeft = c - 1
	jD = Fn1838(m, f)
	a = m.M
	c = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		r = bv
		s = dl
		t = dD
		u = bw
		v = dn
		w = do
		x = dp
		y = dq
		z = dr
		A = ds
		B = dt
		C = du
		D = dv
		E = dw
		F = dx
		G = dy
		H = dz
		I = dA
		J = dB
		K = dC
		L = 0
		goto a
	}
	eO = jD
	goto A
C:
	dE = eP
	goto D
E:
	if dE != 0 {
		goto m
	}
	if aC != 0 {
		goto db
	}
	eQ = 166
dc:
	if aC != 0 {
		goto dd
	}
	dF = 32
de:
	eR = 1
	eS = dF
	eT = at
	g = f + 132
	j = eQ
	k = ac + eR
	n = dF + bv
	o = aC ^ eR
	goto F
db:
	eQ = 165
	goto dc
dd:
	dF = 36
	goto de
H:
	jI = *(*int32)(unsafe.Add(a, uint32(d)+44))
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	cj = jJ
	e = jI
	dH = 0
	goto I
J:
	if cj != 0 {
		co = cj
		bI = bx
		bJ = dG
		bK = by
		aN = bz
		Z = bA
		S = dH
		goto f
	}
	dI = 0
	jL = *(*int32)(unsafe.Add(a, uint32(d)+72))
	ck = *(*int32)(unsafe.Add(a, uint32(jL)+20))
	dJ = base.B2i32(ck == dI)
	if ck == dI {
		co = ck
		bI = bx
		bJ = dJ
		bK = by
		aN = bz
		Z = bA
		S = dI
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	jM = base.B2i32(cl <= 0)
	if cl <= 0 {
		co = jM
		bI = bx
		bJ = dJ
		bK = by
		aN = bz
		Z = bA
		S = cl
		goto f
	}
	eX = 0
	eY = dJ
	a2 = cl
	goto K
M:
	dM = e0
	goto N
O:
	if dM == 0 {
		goto df
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	jQ = base.B2i32(e2 == 17945936)
	if e2 == 17945936 {
		aM = e1
		e8 = jQ
		e9 = dK
		fa = dL
		goto V
	}
	dN = e1
dg:
	jR = *(*int32)(unsafe.Add(a, uint32(d)+80))
	jS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a4 = dN
	bC = base.B2i32(dN < jS)
	aK = aD + ac
	aL = jR + aD
	goto P
df:
	jP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dN = jP
	goto dg
Q:
	e3 = jT
	goto R
S:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(l == 1) != 0 {
		goto dh
	}
	dO = bC
di:
	jX = m.G1
	if jX == 0 {
		bE = a4
		cm = dO
		bF = aK
		bG = a3
		bH = aL
		goto e
	}
	e5 = dO
	goto T
dh:
	m.StepsLeft = c - 1
	jV = Fn1851(m, b, 95, au, aL, aK)
	a = m.M
	c = m.StepsLeft
	e4 = 1
	jW = m.G1
	if jW == e4 {
		r = aD
		s = a4
		t = bC
		u = b
		v = aK
		w = d
		x = a3
		y = aL
		z = e
		A = P
		B = a2
		C = Q
		D = bB
		E = R
		F = g
		G = j
		H = k
		I = n
		J = o
		K = T
		L = e4
		goto a
	}
	dO = jV
	goto di
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a4 + 1
	e6 = a4 * 20
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a5 = e6 + e7
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(a5))) = 95
	bE = a5
	cm = e6
	bF = aK
	bG = e7
	bH = aL
	goto e
W:
	j0 = *(*int32)(unsafe.Add(a, uint32(d)+80))
	j1 = *(*int32)(unsafe.Add(a, uint32(at)+48))
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bD = base.B2i32(aM < j2)
	a6 = j0 + 1
	a7 = j1
	goto X
Y:
	fb = j3
	goto Z
aa:
	j4 = m.G1
	if base.B2i32(j4 == 0)|base.B2i32(l == 2) != 0 {
		goto dj
	}
	dP = bD
dk:
	j7 = m.G1
	if j7 == 0 {
		bE = aM
		cm = dP
		bF = a6
		bG = a3
		bH = a7
		goto e
	}
	fc = dP
	goto ab
dj:
	m.StepsLeft = c - 1
	j5 = Fn1851(m, b, 95, a7, a6, k)
	a = m.M
	c = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		r = aD
		s = aM
		t = bD
		u = b
		v = a6
		w = d
		x = a3
		y = a7
		z = e
		A = P
		B = a2
		C = Q
		D = bB
		E = R
		F = g
		G = j
		H = k
		I = n
		J = o
		K = T
		L = 2
		goto a
	}
	dP = j5
	goto dk
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM + 1
	fd = aM * 20
	fe = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a8 = fd + fe
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(a8))) = 95
	ff = a8
	fg = fd
	fh = fe
	goto ad
ae:
	cn = aD + 1
	fi = base.B2i32(a2 != cn)
	if a2 != cn {
		aD = cn
		eZ = bE
		e0 = fi
		dK = bF
		a3 = bG
		dL = bH
		goto L
	}
	fj = cn
	fk = fi
	goto af
ag:
	kb = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cp = kb
	goto ah
ai:
	if cp == 0 {
		goto dl
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	if fl == 0 {
		goto dm
	}
	fn = fl - 1
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(fn)
	ke = *(*int32)(unsafe.Add(a, uint32(g+fn&255<<2)))
	fo = ke
dn:
	kf = *(*int32)(unsafe.Add(a, uint32(d)+80))
	fp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aa = fo
	a9 = fp
	bL = base.B2i32(fp < kg)
	aE = S + kf
	goto aj
dl:
	cw = cp
	av = bI
	aO = bJ
	aw = bK
	ax = aN
	p = 0
	goto g
dm:
	kd = *(*int32)(unsafe.Add(a, uint32(f)+48))
	fm = kd + 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = fm
	fo = fm
	goto dn
ak:
	fq = kh
	goto al
am:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(l == 3) != 0 {
		goto do
	}
	dQ = bL
dp:
	kl = m.G1
	if kl == 0 {
		cq = a9
		fx = dQ
		cr = aN
		goto aq
	}
	fr = dQ
	goto an
do:
	m.StepsLeft = c - 1
	kj = Fn1851(m, b, 95, au, aE, aa)
	a = m.M
	c = m.StepsLeft
	kk = m.G1
	if kk == 1 {
		r = aa
		s = a9
		t = bL
		u = b
		v = aE
		w = d
		x = aN
		y = Z
		z = e
		A = P
		B = S
		C = Q
		D = bB
		E = R
		F = g
		G = j
		H = k
		I = n
		J = o
		K = T
		L = 3
		goto a
	}
	dQ = kj
	goto dp
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a9 + 1
	fs = a9 * 20
	ft = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ba = fs + ft
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(ba))) = 95
	fu = ba
	fv = fs
	fw = ft
	goto ap
ar:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ko = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bM = base.B2i32(fy < ko)
	cs = fy
	goto as
at:
	fz = kp
	goto au
av:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(l == 4) != 0 {
		goto dq
	}
	dR = cs
dr:
	kt = m.G1
	if kt == 0 {
		dS = cq
		fG = bM
		cu = cr
		cv = dR
		goto az
	}
	ct = dR
	goto aw
dq:
	fA = 1
	m.StepsLeft = c - 1
	kr = Fn1851(m, b, 17, aa, 0, fA)
	a = m.M
	c = m.StepsLeft
	ks = m.G1
	if ks == fA {
		r = aa
		s = cq
		t = bM
		u = b
		v = aE
		w = d
		x = cr
		y = Z
		z = e
		A = P
		B = S
		C = Q
		D = cs
		E = R
		F = g
		G = j
		H = k
		I = n
		J = o
		K = T
		L = 4
		goto a
	}
	dR = kr
	goto dr
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ct + 1
	fB = ct * 20
	fC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bN = fB + fC
	*(*int32)(unsafe.Add(a, uint32(bN)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(bN)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(bN))) = 17
	fD = bN
	fE = fB
	fF = fC
	goto ay
aA:
	kw = base.B2i32(aa == 0)
	if aa == 0 {
		cw = aa
		av = dS
		aO = kw
		aw = aE
		ax = cu
		p = cv
		goto g
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	kx = base.B2i32(7 < uint32(bb))
	if 7 < uint32(bb) {
		cw = aa
		av = bb
		aO = kx
		aw = aE
		ax = cu
		p = cv
		goto g
	}
	ky = bb + 1
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(ky)
	fH = g + bb<<2
	*(*int32)(unsafe.Add(a, uint32(fH))) = aa
	fI = bb
	fJ = fH
	goto aB
aC:
	kA = *(*int32)(unsafe.Add(a, uint32(at)+88))
	cx = kA
	goto aD
aE:
	if cx != 0 {
		cP = cx
		b5 = av
		cQ = aO
		af = aw
		aU = ax
		ag = Z
		goto h
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	kC = base.B2i32(fK&16 == 0)
	if fK&16 == 0 {
		cP = kC
		b5 = av
		cQ = aO
		af = aw
		aU = ax
		ag = Z
		goto h
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	kD = base.B2i32(fL == 91)
	if fL == 91 {
		cP = kD
		b5 = av
		cQ = aO
		af = aw
		aU = ax
		ag = Z
		goto h
	}
	fM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cy = fM
	bO = base.B2i32(fM < kE)
	goto aF
aG:
	fN = kF
	goto aH
aI:
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(l == 5) != 0 {
		goto ds
	}
	dT = cy
dt:
	kJ = m.G1
	if kJ == 0 {
		ay = dT
		dU = av
		dV = bO
		bQ = ax
		goto aM
	}
	cz = dT
	goto aJ
ds:
	fO = 0
	m.StepsLeft = c - 1
	kH = Fn1851(m, b, 51, ac, fO, fO)
	a = m.M
	c = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		r = cy
		s = av
		t = bO
		u = b
		v = aw
		w = d
		x = ax
		y = Z
		z = e
		A = P
		B = S
		C = Q
		D = p
		E = R
		F = g
		G = j
		H = k
		I = n
		J = o
		K = T
		L = 5
		goto a
	}
	dT = kH
	goto dt
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cz + 1
	fP = cz * 20
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bP = fP + fQ
	*(*int32)(unsafe.Add(a, uint32(bP)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(bP)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(bP))) = 51
	fR = bP
	fS = fP
	fT = fQ
	goto aL
aN:
	if aC != 0 {
		gy = dU
		gz = dV
		gA = aw
		cD = bQ
		cE = Z
		goto bl
	}
	kM = *(*int32)(unsafe.Add(a, uint32(d)+64))
	fU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bR = kM + 1
	bS = base.B2i32(fU < kN)
	bc = fU
	goto aO
aP:
	fV = kO
	goto aQ
aR:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(l == 6) != 0 {
		goto du
	}
	dW = bS
dv:
	kS = m.G1
	if kS == 0 {
		f3 = dW
		f4 = bc
		cA = bQ
		goto aV
	}
	fX = dW
	goto aS
du:
	fW = 1
	m.StepsLeft = c - 1
	kQ = Fn1851(m, b, 87, bR, fW, 0)
	a = m.M
	c = m.StepsLeft
	kR = m.G1
	if kR == fW {
		r = ay
		s = bR
		t = bS
		u = b
		v = bc
		w = d
		x = bQ
		y = Z
		z = e
		A = P
		B = S
		C = Q
		D = p
		E = R
		F = g
		G = j
		H = k
		I = n
		J = o
		K = T
		L = 6
		goto a
	}
	dW = kQ
	goto dv
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bc + 1
	fY = bc * 20
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bT = fY + fZ
	*(*int32)(unsafe.Add(a, uint32(bT)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(bT)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(bT))) = 87
	f0 = fY
	f1 = bT
	f2 = fZ
	goto aU
aW:
	kV = *(*int32)(unsafe.Add(a, uint32(d)+64))
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bd = f5
	bU = base.B2i32(f5 < kW)
	bV = kV
	goto aX
aY:
	f6 = kX
	goto aZ
a0:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(l == 7) != 0 {
		goto dw
	}
	dX = bU
dx:
	k1 = m.G1
	if k1 == 0 {
		ge = bd
		gf = dX
		cB = cA
		goto a4
	}
	f7 = dX
	goto a1
dw:
	m.StepsLeft = c - 1
	kZ = Fn1851(m, b, 82, ac, bV, 0)
	a = m.M
	c = m.StepsLeft
	k0 = m.G1
	if k0 == 1 {
		r = ay
		s = bd
		t = bU
		u = b
		v = bV
		w = d
		x = cA
		y = Z
		z = e
		A = P
		B = S
		C = Q
		D = p
		E = R
		F = g
		G = j
		H = k
		I = n
		J = o
		K = T
		L = 7
		goto a
	}
	dX = kZ
	goto dx
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bd + 1
	f8 = bd * 20
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	be = f8 + f9
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(be)+16)) = ga
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = ga
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(be))) = 82
	gb = be
	gc = f8
	gd = f9
	goto a3
a5:
	gg = *(*int32)(unsafe.Add(a, uint32(d)+64))
	gh = *(*int32)(unsafe.Add(a, uint32(b)+108))
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bf = gh
	bW = base.B2i32(gh < k4)
	bX = gg
	bY = gg + 2
	goto a6
a7:
	gi = k5
	goto a8
a9:
	k6 = m.G1
	if base.B2i32(k6 == 0)|base.B2i32(l == 8) != 0 {
		goto dy
	}
	dY = bW
dz:
	k9 = m.G1
	if k9 == 0 {
		gq = bf
		gr = dY
		cC = cB
		goto bd
	}
	gj = dY
	goto ba
dy:
	m.StepsLeft = c - 1
	k7 = Fn1851(m, b, 98, bX, 2, bY)
	a = m.M
	c = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		r = ay
		s = bf
		t = bW
		u = b
		v = bX
		w = d
		x = cB
		y = bY
		z = e
		A = P
		B = S
		C = Q
		D = p
		E = R
		F = g
		G = j
		H = k
		I = n
		J = o
		K = T
		L = 8
		goto a
	}
	dY = k7
	goto dz
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bf + 1
	gk = bf * 20
	gl = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bg = gk + gl
	*(*int32)(unsafe.Add(a, uint32(bg)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = bY
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(bg))) = 98
	gm = bg
	gn = gk
	gp = gl
	goto bc
be:
	lc = *(*int32)(unsafe.Add(a, uint32(d)+64))
	ld = *(*int32)(unsafe.Add(a, uint32(d)+60))
	gs = *(*int32)(unsafe.Add(a, uint32(b)+108))
	le = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bh = gs
	bZ = base.B2i32(gs < le)
	aP = lc + 2
	aQ = ld
	goto bf
bg:
	gt = lf
	goto bh
bi:
	lg = m.G1
	if base.B2i32(lg == 0)|base.B2i32(l == 9) != 0 {
		goto dA
	}
	dZ = bZ
dB:
	lj = m.G1
	if lj == 0 {
		d9 = bh
		ea = dZ
		eb = aP
		cN = cC
		cO = aQ
		goto j
	}
	gu = dZ
	goto bj
dA:
	m.StepsLeft = c - 1
	lh = Fn1851(m, b, 140, aQ, aP, 0)
	a = m.M
	c = m.StepsLeft
	li = m.G1
	if li == 1 {
		r = ay
		s = bh
		t = bZ
		u = b
		v = aP
		w = d
		x = cC
		y = aQ
		z = e
		A = P
		B = S
		C = Q
		D = p
		E = R
		F = g
		G = j
		H = k
		I = n
		J = o
		K = T
		L = 9
		goto a
	}
	dZ = lh
	goto dB
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bh + 1
	gv = bh * 20
	gw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bi = gv + gw
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(bi)+16)) = gx
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = gx
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(bi))) = 140
	d9 = bi
	ea = gv
	eb = aP
	cN = gw
	cO = aQ
	goto j
bm:
	lm = *(*int32)(unsafe.Add(a, uint32(d)+60))
	gB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ln = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bj = gB
	b0 = base.B2i32(gB < ln)
	b1 = lm
	goto bn
bo:
	gC = lo
	goto bp
bq:
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(l == 10) != 0 {
		goto dC
	}
	d4 = b0
dD:
	mc = m.G1
	if mc == 0 {
		gS = bj
		gT = d4
		cM = cD
		goto bu
	}
	gL = d4
	goto br
dC:
	cF = 0
	lq = m.G1
	if lq == 2 {
		goto dE
	}
	az = b
	cG = 23
	cH = b1
	cI = cF
	cJ = ac
	d0 = 1
	gD = cF
dF:
	lC = m.G1
	if lC == 2 {
		goto dG
	}
	gE = cF
dH:
	lJ = m.G1
	lK = m.G1
	if lK != 0 {
		goto dI
	}
	gF = *(*int32)(unsafe.Add(a, uint32(az)+108))
	lL = *(*int32)(unsafe.Add(a, uint32(az)+112))
	cK = gF
	gG = base.B2i32(gF < lL)
dJ:
	if gG != 0 {
		goto dK
	}
	gH = 1
dL:
	if gH != 0 {
		goto dM
	}
	cL = cK
dN:
	lQ = m.G1
	if lQ == 0 {
		goto dO
	}
dP:
	d3 = cL
dQ:
	lS = m.G1
	if lS == 0 {
		goto dR
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	mb = m.G1
	if mb == 1 {
		r = ay
		s = bj
		t = b0
		u = b
		v = b1
		w = d
		x = cD
		y = cE
		z = e
		A = P
		B = S
		C = Q
		D = p
		E = R
		F = g
		G = j
		H = k
		I = n
		J = o
		K = T
		L = 10
		goto a
	}
	d4 = gK
	goto dD
dE:
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt - 28
	lu = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(lu)))
	lv = *(*int32)(unsafe.Add(a, uint32(aR)))
	lw = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	lx = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	ly = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	lz = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	lA = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	lB = *(*int32)(unsafe.Add(a, uint32(aR)+24))
	az = lv
	cG = lw
	cH = lx
	cI = ly
	cJ = lz
	d0 = lA
	gD = lB
	goto dF
dS:
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = 0
	lZ = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l6 + 4
	l7 = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = az
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = cH
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = cI
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = cJ
	*(*int32)(unsafe.Add(a, uint32(aT)+20)) = d0
	*(*int32)(unsafe.Add(a, uint32(aT)+24)) = cK
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma + 28
	gK = 0
	goto n
dG:
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF - 4
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	gE = lI
	goto dH
dI:
	cK = gD
	gG = cF
	goto dJ
dK:
	gH = lJ
	goto dL
dM:
	lM = m.G1
	gI = 0
	if base.B2i32(lM == gI)|base.B2i32(gE == gI) != 0 {
		goto dT
	}
	d1 = cK
dU:
	lP = m.G1
	if lP == 0 {
		d3 = d1
		goto dQ
	}
	cL = d1
	goto dN
dT:
	m.StepsLeft = c - 1
	lN = Fn1851(m, az, cG, cH, cI, cJ)
	a = m.M
	c = m.StepsLeft
	lO = m.G1
	if lO == 1 {
		goto dS
	}
	d1 = lN
	goto dU
dO:
	*(*int32)(unsafe.Add(a, uint32(az)+108)) = cL + 1
	lR = *(*int32)(unsafe.Add(a, uint32(az)+104))
	aS = lR + cL*20
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = d2
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = cJ
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = cH
	*(*uint16)(unsafe.Add(a, uint32(aS)+2)) = uint16(d2)
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(cG)
	*(*uint8)(unsafe.Add(a, uint32(aS)+1)) = uint8(d2)
	goto dP
dR:
	lT = *(*int32)(unsafe.Add(a, uint32(az)))
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(lT)+83)))
	if lU == 0 {
		goto dV
	}
dW:
	gK = d3
	goto n
dV:
	lV = *(*int32)(unsafe.Add(a, uint32(az)+104))
	gJ = lV + d3*20
	*(*int32)(unsafe.Add(a, uint32(gJ)+16)) = d0
	lW = 253
	*(*uint8)(unsafe.Add(a, uint32(gJ)+1)) = uint8(lW)
	goto dW
bs:
	gM = 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bj + gM
	gN = bj * 20
	gO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bk = gN + gO
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = gM
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(bk))) = 64791
	gP = bk
	gQ = gN
	gR = gO
	goto bt
bv:
	mf = *(*int32)(unsafe.Add(a, uint32(d)+60))
	gU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	b2 = mf
	b3 = base.B2i32(gU < mg)
	bl = gU
	goto bw
bx:
	gV = mh
	goto by
bz:
	mi = m.G1
	if base.B2i32(mi == 0)|base.B2i32(l == 11) != 0 {
		goto dX
	}
	d5 = b3
dY:
	ml = m.G1
	if ml == 0 {
		g3 = d5
		g4 = bl
		d6 = cM
		goto bD
	}
	gX = d5
	goto bA
dX:
	gW = 0
	m.StepsLeft = c - 1
	mj = Fn1851(m, b, 131, b2, gW, gW)
	a = m.M
	c = m.StepsLeft
	mk = m.G1
	if mk == 1 {
		r = ay
		s = b2
		t = b3
		u = b
		v = bl
		w = d
		x = cM
		y = cE
		z = e
		A = P
		B = S
		C = Q
		D = p
		E = R
		F = g
		G = j
		H = k
		I = n
		J = o
		K = T
		L = 11
		goto a
	}
	d5 = mj
	goto dY
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl + 1
	gY = bl * 20
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b4 = gY + gZ
	*(*int32)(unsafe.Add(a, uint32(b4)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b4)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(b4))) = 131
	g0 = gY
	g1 = b4
	g2 = gZ
	goto bC
bE:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mo = *(*int32)(unsafe.Add(a, uint32(b)))
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(mo)+83)))
	if g5 == 0 {
		goto dZ
	}
	g8 = g5
	d8 = 18706056
	g9 = d6
d0:
	*(*int32)(unsafe.Add(a, uint32(d8)+8)) = d7
	ha = d7
	hb = g8
	hc = d8
	hd = g9
	goto bF
dZ:
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	g7 = g6 + d7*20
	g8 = g7
	d8 = g7 - 40
	g9 = g6
	goto d0
bG:
	he = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mq = *(*int32)(unsafe.Add(a, uint32(b)))
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(mq)+83)))
	if hf == 0 {
		goto d1
	}
	ec = 18706056
	hh = hf
d2:
	*(*int32)(unsafe.Add(a, uint32(ec)+8)) = he
	aj = ec
	ak = hh
	al = he
	am = cN
	an = cO
	ao = P
	ap = S
	aq = Q
	ar = R
	as = T
	goto b
d1:
	hg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ec = hg + ay*20
	hh = hg
	goto d2
bH:
	hi = *(*int32)(unsafe.Add(a, uint32(d)+64))
	cR = hi
	cS = base.B2i32(hi == 0)
	goto bI
bJ:
	if cS != 0 {
		hp = cR
		cT = b5
		cU = cS
		goto bQ
	}
	hj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mt = *(*int32)(unsafe.Add(a, uint32(b)+112))
	b6 = cR + o
	bm = hj
	b7 = base.B2i32(hj < mt)
	goto bK
bL:
	hk = mu
	goto bM
bN:
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(l == 12) != 0 {
		goto d3
	}
	hm = b6
d4:
	my = m.G1
	if my == 0 {
		aj = bm
		ak = b7
		al = af
		am = aU
		an = ag
		ao = P
		ap = S
		aq = Q
		ar = R
		as = T
		goto b
	}
	ed = hm
	goto bO
d3:
	hl = 1
	m.StepsLeft = c - 1
	mw = Fn1851(m, b, 87, b6, hl, 0)
	a = m.M
	c = m.StepsLeft
	mx = m.G1
	if mx == hl {
		r = b6
		s = bm
		t = b7
		u = b
		v = af
		w = d
		x = aU
		y = ag
		z = e
		A = P
		B = S
		C = Q
		D = p
		E = R
		F = g
		G = j
		H = k
		I = n
		J = o
		K = T
		L = 12
		goto a
	}
	hm = mw
	goto d4
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bm + 1
	hn = bm * 20
	ho = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b8 = hn + ho
	*(*int32)(unsafe.Add(a, uint32(b8)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b8)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = ed
	*(*int32)(unsafe.Add(a, uint32(b8))) = 87
	aj = b8
	ak = hn
	al = af
	am = ho
	an = ag
	ao = P
	ap = S
	aq = Q
	ar = R
	as = T
	goto b
bR:
	mB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if mB == 1235 {
		aj = cT
		ak = cU
		al = af
		am = aU
		an = ag
		ao = P
		ap = S
		aq = Q
		ar = R
		as = T
		goto b
	}
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	cV = base.B2i32(mC == 0)
	ee = ac
	goto bS
bT:
	if cV != 0 {
		ce = cV
		aX = cT
		aY = cU
		ah = af
		q = ee
		U = ag
		ai = P
		O = S
		V = Q
		W = R
		X = T
		goto d
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hr = *(*int32)(unsafe.Add(a, uint32(d)+72))
	mE = *(*int32)(unsafe.Add(a, uint32(hr)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(mE)))
	if aV == 1 {
		goto d5
	}
	hv = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if aV <= hv {
		goto d6
	}
	hx = *(*int32)(unsafe.Add(a, uint32(f)+48))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = aV + hx
	b9 = hx + 1
i:
	cW = *(*int32)(unsafe.Add(a, uint32(hr)+20))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	mH = base.B2i32(cX <= 0)
	if cX <= 0 {
		ce = cW
		aX = mH
		aY = hq
		ah = af
		q = b9
		U = ag
		ai = P
		O = aV
		V = Q
		W = R
		X = cX
		goto d
	}
	mI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	hy = cW
	hz = cW + 8
	ad = hq
	hA = 0
	aW = b9
	ae = mI
	bn = aV
	aF = cX
	goto bU
d5:
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	if hs != 0 {
		hu = hs - 1
		*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(hu)
		mG = *(*int32)(unsafe.Add(a, uint32(g+hu&255<<2)))
		b9 = mG
		goto i
	}
	mF = *(*int32)(unsafe.Add(a, uint32(f)+48))
	ht = mF + 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ht
	b9 = ht
	goto i
d6:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = hv - aV
	hw = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aV + hw
	b9 = hw
	goto i
bW:
	mK = *(*int32)(unsafe.Add(a, uint32(bo)))
	aA = bp + aW
	cZ = mK
	goto bX
bY:
	m.StepsLeft = c - 1
	mM = Fn2415(m, f, cZ, aA)
	a = m.M
	c = m.StepsLeft
	mN = m.G1
	if mN == 1 {
		r = aA
		s = bo
		t = ad
		u = b
		v = bp
		w = d
		x = aW
		y = ae
		z = e
		A = cZ
		B = bn
		C = cY
		D = p
		E = ef
		F = g
		G = j
		H = k
		I = n
		J = o
		K = aF
		L = 13
		goto a
	}
	aG = mM
	goto bZ
b0:
	c0 = cZ
	goto b1
b2:
	if c0 != 0 {
		ei = aA
		cb = c0
		bs = cY
		goto k
	}
	hD = *(*int32)(unsafe.Add(a, uint32(ae)+108))
	mQ = *(*int32)(unsafe.Add(a, uint32(ae)+112))
	ca = base.B2i32(hD < mQ)
	bq = hD
	goto b3
b4:
	hE = mR
	goto b5
b6:
	mS = m.G1
	if base.B2i32(mS == 0)|base.B2i32(l == 14) != 0 {
		goto d7
	}
	eg = aA
d8:
	mV = m.G1
	if mV == 0 {
		ei = eg
		cb = ca
		bs = bq
		goto k
	}
	eh = eg
	goto b7
d7:
	m.StepsLeft = c - 1
	mT = Fn1851(m, ae, 82, aG, aA, 0)
	a = m.M
	c = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		r = aA
		s = bo
		t = ad
		u = b
		v = bp
		w = d
		x = aW
		y = ae
		z = e
		A = ca
		B = bn
		C = bq
		D = p
		E = aG
		F = g
		G = j
		H = k
		I = n
		J = o
		K = aF
		L = 14
		goto a
	}
	eg = mT
	goto d8
b8:
	*(*int32)(unsafe.Add(a, uint32(ae)+108)) = bq + 1
	hF = bq * 20
	mX = *(*int32)(unsafe.Add(a, uint32(ae)+104))
	br = hF + mX
	hG = 0
	*(*int32)(unsafe.Add(a, uint32(br)+16)) = hG
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = hG
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = eh
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(br))) = 82
	hH = hF
	hI = br
	goto b9
ca:
	hJ = bo + 16
	c1 = bp + 1
	hK = base.B2i32(aF != c1)
	if aF != c1 {
		hB = hK
		bo = hJ
		bp = c1
		hC = cb
		cY = bs
		ef = aG
		goto bV
	}
	hL = hK
	hM = hJ
	c2 = c1
	goto cb
cc:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	m0 = base.B2i32(aH <= ad)
	if aH <= ad {
		ce = aH
		aX = m0
		aY = ad
		ah = c2
		q = aW
		U = ae
		ai = cb
		O = bn
		V = bs
		W = aG
		X = aF
		goto d
	}
	hN = 1
	ej = ad + hN
	m1 = *(*int32)(unsafe.Add(a, uint32(b)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(m1)+83)))
	hO = 0
	hP = base.B2i32((aH-ad)&hN == hO)
	if hP == hO {
		goto d9
	}
	c4 = ad
	hT = c2
	em = hP
ea:
	m4 = base.B2i32(aH == ej)
	if aH == ej {
		ce = aH
		aX = m4
		aY = c4
		ah = hT
		q = aW
		U = ae
		ai = em
		O = bn
		V = bs
		W = c3
		X = aF
		goto d
	}
	c5 = c4 * 20
	hU = aH - c4
	hV = em
eb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	en = c3 & 255
	if en == 0 {
		goto ec
	}
	c6 = 18706056
ed:
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	if m6 != 95 {
		ep = hV
		goto o
	}
	eo = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	m7 = *(*int32)(unsafe.Add(a, uint32(at)+48))
	if eo != m7 {
		ep = eo
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = au
	ep = eo
o:
	if en == 0 {
		goto ee
	}
	cd = 18706056
ef:
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	m9 = base.B2i32(hW != 95)
	if hW != 95 {
		eq = m9
		c8 = ep
		goto p
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(at)+48))
	hY = base.B2i32(c7 != hX)
	if c7 != hX {
		eq = hY
		c8 = c7
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = au
	eq = hY
	c8 = c7
p:
	hZ = c5 + 40
	er = hU - 2
	if er != 0 {
		c5 = hZ
		hU = er
		hV = c8
		goto eb
	}
	h0 = cd
	h1 = hZ
	h2 = eq
	h3 = er
	h4 = en
	h5 = c8
	h6 = c3
	goto cd
d9:
	hQ = c3 & 255
	if hQ == 0 {
		goto eg
	}
	cc = 18706056
	hS = hQ
eh:
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if m2 != 95 {
		el = hS
		goto q
	}
	ek = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	m3 = *(*int32)(unsafe.Add(a, uint32(at)+48))
	if ek != m3 {
		el = ek
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = au
	el = ek
q:
	c4 = ej
	hT = cc
	em = el
	goto ea
eg:
	hR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cc = hR + ad*20
	hS = hR
	goto eh
ec:
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c6 = c5 + m5
	goto ed
ee:
	m8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cd = c5 + m8 + 20
	goto ef
ce:
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	c9 = base.B2i32(nb&32 == 0)
	goto cf
cg:
	if c9 != 0 {
		h8 = c9
		goto co
	}
	nd = *(*int32)(unsafe.Add(a, uint32(d)+72))
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+20))
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+8))
	da = nf
	goto ch
ci:
	m.StepsLeft = c - 1
	nh = Fn1875(m, f, da)
	a = m.M
	c = m.StepsLeft
	ni = m.G1
	if ni == 1 {
		r = da
		s = aX
		t = aY
		u = b
		v = ah
		w = d
		x = q
		y = U
		z = e
		A = ai
		B = O
		C = V
		D = p
		E = W
		F = g
		G = j
		H = k
		I = n
		J = o
		K = X
		L = 15
		goto a
	}
	es = nh
	goto cj
ck:
	nk = *(*int32)(unsafe.Add(a, uint32(f)))
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+8))
	db = nl
	goto cl
cm:
	et = 0
	m.StepsLeft = c - 1
	nn = Fn2282(m, b, 86, et, et, et, db, -2)
	a = m.M
	c = m.StepsLeft
	no = m.G1
	if no == 1 {
		r = db
		s = aX
		t = aY
		u = b
		v = ah
		w = d
		x = q
		y = U
		z = e
		A = ai
		B = O
		C = V
		D = p
		E = W
		F = g
		G = j
		H = k
		I = n
		J = o
		K = X
		L = 16
		goto a
	}
	h7 = nn
	goto cn
cp:
	h9 = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if h9 != 0 {
		goto ei
	}
	eu = f
ej:
	nq = int32(*(*uint16)(unsafe.Add(a, uint32(eu)+27)))
	ia = nq | 2
	*(*uint16)(unsafe.Add(a, uint32(eu)+27)) = uint16(ia)
	nr = *(*int32)(unsafe.Add(a, uint32(n)))
	bt = nr
	ev = ia
	goto cq
ei:
	eu = h9
	goto ej
cr:
	if bt != 0 {
		ib = *(*int32)(unsafe.Add(a, uint32(b)+108))
		nt = *(*int32)(unsafe.Add(a, uint32(b)+112))
		dc = ib
		cf = base.B2i32(ib < nt)
		goto cs
	}
	Y = 0
	ex = ev
	ey = ah
	aI = ai
	goto l
ct:
	ic = nu
	goto cu
cv:
	nv = m.G1
	if base.B2i32(nv == 0)|base.B2i32(l == 17) != 0 {
		goto ek
	}
	ew = dc
el:
	ny = m.G1
	if ny == 0 {
		Y = ew
		ex = cf
		ey = ah
		aI = ai
		goto l
	}
	dd = ew
	goto cw
ek:
	id = 1
	m.StepsLeft = c - 1
	nw = Fn1851(m, b, 60, bt, 0, id)
	a = m.M
	c = m.StepsLeft
	nx = m.G1
	if nx == id {
		r = bt
		s = dc
		t = cf
		u = b
		v = ah
		w = d
		x = q
		y = U
		z = e
		A = ai
		B = O
		C = V
		D = p
		E = W
		F = g
		G = j
		H = k
		I = n
		J = o
		K = X
		L = 17
		goto a
	}
	ew = nw
	goto el
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dd + 1
	ie = dd * 20
	ig = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cg = ie + ig
	*(*int32)(unsafe.Add(a, uint32(cg)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(cg)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(cg))) = 60
	ih = ie
	ii = cg
	ij = ig
	goto cy
cz:
	nB = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ik = *(*int32)(unsafe.Add(a, uint32(b)+108))
	nC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	de = ik
	ch = base.B2i32(ik < nC)
	aB = nB
	goto cA
cB:
	il = nD
	goto cC
cD:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(l == 18) != 0 {
		goto em
	}
	ez = de
en:
	nH = m.G1
	if nH == 0 {
		ip = ez
		iq = ch
		goto cH
	}
	df = ez
	goto cE
em:
	m.StepsLeft = c - 1
	nF = Fn1851(m, b, j, aC, q, aB)
	a = m.M
	c = m.StepsLeft
	nG = m.G1
	if nG == 1 {
		r = de
		s = Y
		t = ch
		u = b
		v = aB
		w = d
		x = q
		y = U
		z = e
		A = aI
		B = O
		C = V
		D = p
		E = W
		F = g
		G = j
		H = k
		I = n
		J = o
		K = X
		L = 18
		goto a
	}
	ez = nF
	goto en
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = df + 1
	im = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aJ = im + df*20
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = eA
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = aC
	*(*uint16)(unsafe.Add(a, uint32(aJ)+2)) = uint16(eA)
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(aJ)+1)) = uint8(eA)
	in = aJ
	io = im
	goto cG
cI:
	ir = *(*int32)(unsafe.Add(a, uint32(b)))
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(ir)+83)))
	ab = ir
	dg = base.B2i32(nK == 0)
	goto cJ
cK:
	if dg != 0 {
		iB = dg
		goto c3
	}
	is = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	nM = base.B2i32(is&16 == 0)
	if is&16 == 0 {
		bu = nM
		goto c
	}
	nN = *(*int32)(unsafe.Add(a, uint32(ab)+380))
	if uint32(nN) <= uint32(e) {
		goto eo
	}
	nO = *(*int32)(unsafe.Add(a, uint32(ab)+372))
	if uint32(nO) <= uint32(e) {
		goto ep
	}
	nP = *(*int32)(unsafe.Add(a, uint32(ab)+376))
	if !(uint32(e) < uint32(nP)) {
		iu = *(*int32)(unsafe.Add(a, uint32(ab)+360))
		*(*int32)(unsafe.Add(a, uint32(e))) = iu
		*(*int32)(unsafe.Add(a, uint32(ab)+360)) = e
		bu = iu
		goto c
	}
eo:
	nQ = *(*int32)(unsafe.Add(a, uint32(ab)+552))
	aZ = base.B2i32(nQ == 0)
	goto cL
ep:
	it = *(*int32)(unsafe.Add(a, uint32(ab)+368))
	*(*int32)(unsafe.Add(a, uint32(e))) = it
	*(*int32)(unsafe.Add(a, uint32(ab)+368)) = e
	bu = it
	goto c
cM:
	iv = nR
	goto cN
cO:
	nS = m.G1
	if base.B2i32(nS == 0)|base.B2i32(l == 19) != 0 {
		goto eq
	}
er:
	nU = m.G1
	if nU == 0 {
		bu = aZ
		goto c
	}
	goto cP
eq:
	m.StepsLeft = c - 1
	Fn1656(m, ab, e)
	a = m.M
	c = m.StepsLeft
	nT = m.G1
	if nT == 1 {
		r = ab
		s = Y
		t = aZ
		u = b
		v = aB
		w = d
		x = q
		y = U
		z = e
		A = aI
		B = O
		C = V
		D = p
		E = W
		F = g
		G = j
		H = k
		I = n
		J = o
		K = X
		L = 19
		goto a
	}
	goto er
cQ:
	nW = *(*int32)(unsafe.Add(a, _consts[43]))
	dh = base.B2i32(nW == 0)
	goto cR
cS:
	if dh != 0 {
		iA = dh
		dj = aZ
		goto cY
	}
	nY = *(*int32)(unsafe.Add(a, _consts[41]))
	di = nY
	goto cT
cU:
	m.StepsLeft = c - 1
	n0 = m.T0[di].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	n1 = m.G1
	if n1 == 1 {
		r = di
		s = Y
		t = aZ
		u = b
		v = aB
		w = d
		x = q
		y = U
		z = e
		A = aI
		B = O
		C = V
		D = p
		E = W
		F = g
		G = j
		H = k
		I = n
		J = o
		K = X
		L = 20
		goto a
	}
	eB = n0
	goto cV
cW:
	n3 = 18705640
	iw = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = iw - eB
	n4 = 18705676
	n5 = *(*int32)(unsafe.Add(a, _consts[45]))
	ix = n5 - 1
	*(*int32)(unsafe.Add(a, _consts[45])) = ix
	iy = ix
	iz = iw
	goto cX
cZ:
	n7 = *(*int32)(unsafe.Add(a, _consts[46]))
	eC = n7
	goto c0
c1:
	m.StepsLeft = c - 1
	m.T0[eC].(func(*base.Module, int32))(m, e)
	a = m.M
	c = m.StepsLeft
	n9 = m.G1
	if n9 == 1 {
		r = eC
		s = Y
		t = dj
		u = b
		v = aB
		w = d
		x = q
		y = U
		z = e
		A = aI
		B = O
		C = V
		D = p
		E = W
		F = g
		G = j
		H = k
		I = n
		J = o
		K = X
		L = 21
		goto a
	}
	goto c2
c4:
	oc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	od = *(*int32)(unsafe.Add(a, uint32(b)+108))
	iC = oc + od*20
	iD = iC - 4
	*(*int32)(unsafe.Add(a, uint32(iD))) = e
	oe = 248
	*(*uint8)(unsafe.Add(a, uint32(iC-19))) = uint8(oe)
	iE = iD
	goto c5
c6:
	eD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < eD {
		goto es
	}
	eE = aI
et:
	iG = 0
	iH = base.B2i32(Y == iG)
	if iH == iG {
		goto eu
	}
	ci = iH
	a0 = aB
	a1 = eE
ev:
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	if oh == 0 {
		aj = Y
		ak = ci
		al = a0
		am = q
		an = U
		ao = a1
		ap = O
		aq = V
		ar = W
		as = X
		goto b
	}
	if O == 1 {
		goto ew
	}
	oj = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if O <= oj {
		aj = Y
		ak = ci
		al = a0
		am = q
		an = U
		ao = a1
		ap = O
		aq = V
		ar = W
		as = X
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = O
	iO = ci
	iP = a0
	iQ = a1
	goto c7
es:
	iF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*uint16)(unsafe.Add(a, uint32(iF+eD*20-18))) = uint16(O)
	eE = iF
	goto et
eu:
	og = *(*int32)(unsafe.Add(a, uint32(b)))
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(og)+83)))
	if iI == 0 {
		goto ex
	}
	iL = iI
	eF = 18706056
	iM = eE
ey:
	*(*int32)(unsafe.Add(a, uint32(eF)+8)) = eD
	ci = iL
	a0 = eF
	a1 = iM
	goto ev
ex:
	iJ = Y * 20
	iK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	iL = iJ
	eF = iJ + iK
	iM = iK
	goto ey
ew:
	if q == 0 {
		aj = Y
		ak = ci
		al = a0
		am = q
		an = U
		ao = a1
		ap = O
		aq = V
		ar = W
		as = X
		goto b
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	oi = base.B2i32(7 < uint32(dk))
	if 7 < uint32(dk) {
		aj = Y
		ak = oi
		al = a0
		am = q
		an = U
		ao = a1
		ap = O
		aq = V
		ar = W
		as = X
		goto b
	}
	iN = dk + 1
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(iN)
	*(*int32)(unsafe.Add(a, uint32(g+dk<<2))) = q
	aj = Y
	ak = iN
	al = a0
	am = q
	an = U
	ao = a1
	ap = O
	aq = V
	ar = W
	as = X
	goto b
c8:
	iR = 0
	iS = base.B2i32(p == iR)
	if iS == iR {
		goto ez
	}
	iU = iS
	iV = ak
eA:
	iW = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if iW != 0 {
		eU = iU
		bx = aj
		dG = iV
		by = al
		d = iW
		bz = am
		bA = an
		eV = e
		P = ao
		eW = ap
		Q = aq
		bB = p
		R = ar
		T = as
		goto G
	}
	goto m
ez:
	ol = *(*int32)(unsafe.Add(a, uint32(b)))
	om = int32(*(*uint8)(unsafe.Add(a, uint32(ol)+83)))
	if om == 0 {
		goto eB
	}
	eG = 18706056
eC:
	iT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(eG)+8)) = iT
	iU = eG
	iV = iT
	goto eA
eB:
	on = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eG = on + p*20
	goto eC
}
func Fn2813(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, no, np, nq, nr, ns, F, nt, nu, nv, nw, nx, ny, nz, nA, nB int32
	var nC, nD, nE, nF, nG, bj, dl, ch, fS, iO, iP, ae, iQ, iR, af, ag int32
	var iS, iT, w, nH, nI, nJ, nK, nL, nM, nN, v, nO, nP, iU, iV, iW int32
	var nQ, iX, aS, dm, c, N, aT, ah, nR, iY, nS, iZ, nT, bk, dn, fT int32
	var ci, nU, i0, nV, i1, i2, nW, nX, nY, nZ, n0, i3, n1, bl, n2, n3 int32
	var n4, n5, n6, n7, n8, i4, n9, oa, ob, i5, i6, fU, oc, i7, od, oe int32
	var of, og, oh, oi, oj, ok, ol, i8, om, on, oo, op, oq, or, os, do int32
	var dp, bm, dq, ot, dr, ou, i9, ov, bn, ds, ow, ja, ox, jb, oy, oz int32
	var oA, oB, oC, jc, oD, bo, oE, oF, oG, oH, oI, oJ, oK, jd, oL, oM int32
	var oN, je, jf, fV, oO, jg, oP, oQ, oR, oS, oT, oU, oV, oW, oX, jh int32
	var oY, oZ, o0, ji, o1, o2, o3, o4, d, x, o5, cj, o6, dt, du, o7 int32
	var dv, dw, o8, au, dx, ck, fW, o9, jj, jk, jl, jm, jn, av, jo, bp int32
	var aU, jp, jq, jr, aw, js, jt, ju, pa, jv, pb, jw, jx, pc, jy, fX int32
	var fY, dy, aV, ax, ai, pd, cl, pe, pf, jz, pg, jA, dz, fZ, dA, ph int32
	var jB, dB, cm, cn, co, pi, pj, pk, f0, pl, pm, jC, jD, jE, f1, pn int32
	var jF, po, jG, jH, jI, aW, bq, cp, aj, ak, pp, cq, aX, pq, pr, ps int32
	var dC, jJ, jK, jL, f2, f3, f4, f5, pt, f6, f7, aY, f8, dD, al, C int32
	var D, jM, z, pu, f9, jN, pv, jO, dE, br, A, G, pw, dF, cr, px int32
	var py, pz, Y, pA, pB, pC, dG, O, pD, jP, pE, pF, ay, pG, pH, dH int32
	var pI, pJ, dI, pK, pL, pM, ga, pN, pO, pP, pQ, pR, jQ, jR, jS, am int32
	var pS, pT, bs, pU, pV, pW, pX, y, pY, pZ, p0, gb, p1, dJ, p2, p3 int32
	var gc, p4, aZ, cs, p5, jT, p6, p7, p8, dK, p9, jU, jV, qa, jW, dL int32
	var qb, qc, qd, dM, qe, jX, dN, gd, qf, bt, dO, qg, jY, jZ, ge, dP int32
	var ct, qh, qi, dQ, qj, gf, j0, j1, j2, j3, a0, j4, bu, gg, dR, bv int32
	var dS, qk, dT, dU, ql, dV, qm, j5, j6, j7, j8, gh, dW, qn, qo, az int32
	var gi, gj, qp, gk, qq, dX, gl, qr, qs, qt, cu, cv, qu, dY, j9, ka int32
	var gm, gn, qv, gp, qw, qx, qy, qz, qA, kb, qB, qC, P, dZ, qD, qE int32
	var qF, qG, qH, qI, qJ, kc, qK, qL, d0, kd, qM, qN, ke, d1, qO, kf int32
	var qP, gq, gr, gs, qQ, kg, qR, qS, kh, qT, qU, qV, qW, qX, qY, qZ int32
	var q0, ki, q1, q2, q3, gt, q4, kj, kk, gu, q5, kl, gv, gw, gx, q6 int32
	var q7, km, kn, d2, ko, kp, kq, kr, ks, kt, ku, gy, gz, gA, gB, gC int32
	var gD, gE, q8, gF, gG, gH, gI, gJ, gK, gL, gM, q9, ra, rb, kv, bw int32
	var a1, bx, by, bz, bA, bB, bC, bD, rc, kw, kx, gN, d3, d4, d5, d6 int32
	var d7, ky, d8, rd, re, gO, kz, kA, d9, ea, eb, cw, aA, kB, rf, cx int32
	var cy, gP, cz, kC, gQ, kD, rg, kE, kF, kG, kH, kI, kJ, gR, gS, ec int32
	var ed, ee, gT, kK, kL, kM, kN, kO, kP, gU, gV, gW, gX, gY, gZ, rh int32
	var ri, rj, g0, rk, kQ, kR, kS, g1, kT, kU, kV, kW, kX, kY, kZ, rl int32
	var Z, Q, k0, E, k1, ef, aB, aC, aD, aE, an, aF, rm, g2, rn, ro int32
	var k2, rp, k3, g3, eg, rq, k4, rr, rs, cA, rt, ru, eh, aG, rv, rw int32
	var rx, ry, rz, rA, cB, rB, rC, rD, rE, rF, ac, bE, g4, k5, k6, rG int32
	var rH, rI, rJ, rK, rL, rM, g5, rN, ei, ej, rO, cC, rP, k7, k8, k9 int32
	var la, lb, ek, g6, g7, rQ, lc, rR, g8, g9, ha, bF, rS, ld, le, lf int32
	var rT, hb, lg, rU, rV, rW, el, em, rX, hc, rY, hd, rZ, he, r0, r1 int32
	var r2, r3, r4, lh, r5, r6, R, en, r7, r8, r9, sa, sb, sc, sd, li int32
	var se, sf, eo, lj, sg, sh, lk, ep, si, ll, sj, hf, hg, hh, sk, lm int32
	var sl, sm, ln, sn, so, sp, sq, sr, ss, st, su, lo, sv, sw, sx, hi int32
	var lp, sy, lq, lr, sz, sA, ls, lt, lu, lv, lw, sB, sC, sD, sE, sF int32
	var sG, cD, sH, sI, sJ, lx, sK, aH, sL, sM, eq, sN, ly, lz, hj, sO int32
	var cE, sP, sQ, sR, sS, sT, bG, sU, sV, sW, sX, sY, sZ, hk, ad, lA int32
	var lB, hl, hm, s0, s1, s2, s3, s4, s5, s6, hn, s7, er, bH, s8, lC int32
	var s9, lD, ta, tb, es, tc, lE, ho, cF, td, te, tf, lF, tg, lG, hp int32
	var th, hq, ti, tj, lH, et, tk, lI, lJ, eu, tl, lK, lL, lM, lN, tm int32
	var tn, to, tp, tq, tr, bI, ts, tt, tu, lO, tv, ev, tw, tx, lP, ty int32
	var cG, bJ, bK, tz, tA, tB, cH, tC, tD, tE, ew, ex, tF, lQ, tG, hr int32
	var hs, tH, cI, cJ, bL, cK, cL, tI, tJ, tK, lR, ht, hu, ey, hv, hw int32
	var tL, ao, cM, hx, ez, hy, hz, eA, eB, eC, eD, bM, eE, eF, tM, tN int32
	var tO, tP, eG, eH, eI, tQ, tR, tS, lS, hA, hB, hC, hD, hE, hF, hG int32
	var eJ, hH, hI, hJ, hK, hL, hM, hN, tT, tU, lT, ap, aI, hO, cN, eK int32
	var eL, S, eM, aJ, eN, eO, V, eP, eQ, eR, tV, tW, tX, tY, lU, lV int32
	var lW, aq, lX, lY, W, lZ, l3, I, bN, ar, bO, tZ, l4, t0, l5, l6 int32
	var t1, as, eS, bP, a2, t2, t3, t4, l7, t5, l8, eT, eU, t6, l9, ma int32
	var mb, eV, cO, eW, eX, cP, cQ, t7, t8, t9, hP, ua, hQ, mc, md, me int32
	var mf, mg, ub, mh, mi, mj, mk, bQ, ml, eY, hR, hS, a3, uc, cR, ud int32
	var ue, mm, aK, hT, at, a4, uf, mn, ug, cS, uh, mo, ui, uj, uk, eZ int32
	var ul, mp, hU, um, un, uo, cT, up, uq, mq, cU, e0, ur, us, mr, e1 int32
	var e2, ut, hV, cV, e3, uu, e4, e5, e6, e7, e8, e9, fa, fb, uv, ms int32
	var bR, fc, cW, cX, cY, cZ, c0, c1, c2, uw, fd, mt, mu, mv, fe, ff int32
	var fg, fh, fi, fj, fk, fl, c3, fm, ux, aL, bS, mw, mx, hW, my, fn int32
	var T, hX, bT, fo, fp, X, hY, bU, uy, mz, fq, hZ, h0, uz, mA, mB int32
	var fr, c4, mC, mD, mE, mF, uA, h1, uB, h2, mG, uC, uD, c5, c6, fs int32
	var ft, uE, uF, uG, mH, h3, mI, mJ, uH, uI, uJ, mK, mL, mM, h4, h5 int32
	var h6, h7, h8, uK, uL, uM, uN, mN, mO, mP, bV, a5, mQ, aa, U, mR int32
	var ab, mS, mT, uO, mU, uP, mV, mW, uQ, bW, c7, bX, a6, uR, uS, fu int32
	var uT, mX, aM, aN, fv, a7, uU, mY, uV, c8, uW, mZ, uX, uY, uZ, fw int32
	var u0, m0, fx, u1, u2, u3, c9, u4, m1, m2, h9, m3, m4, u5, m5, m6 int32
	var m7, m8, a8, bY, a9, ba, bb, aO, bc, bd, u6, fy, m9, na, nb, u7 int32
	var bZ, b0, b1, be, b2, b3, b4, bf, b5, b6, b7, b8, b9, ca, cb, u8 int32
	var u9, nc, ia, fz, fA, nd, ib, fB, ic, fC, id, ie, ig, ih, ii, ij int32
	var ik, va, fD, vb, vc, vd, ne, il, im, da, in, cc, io, db, ip, iq int32
	var ir, is, it, iu, iv, ve, vf, fE, vg, vh, fF, vi, vj, vk, iw, vl int32
	var vm, vn, vo, vp, nf, ng, nh, vq, vr, ix, vs, vt, J, K, vu, e int32
	var f, g, h, i, j, k, l, n, o, p, q, r, s, t, vv, vw int32
	var vx, vy, vz, vA, H, vB, vC, vD int32
	var vE, iy, vF, dc, vG, iz, iA, vH, dd, vI, iB, bg, iC, de, ni, df int64
	var dg, bh, L, dh, fG, iD, cd, iE, ce, fH, nj, aP, vJ, vK, vL, vM int64
	var vN, fI, iF, fJ, iG, di, nk, cf, fK, aQ, fL, fM, fN, fO, dj, fP int64
	var iH, nl, nm, vO, vP, vQ, iI, dk, iJ, iK, fQ, vR, iL, fR, aR, nn int64
	var bi, cg, iM, iN, u int64
	_, _, _, _ = pO, pQ, vm, vo
	B = 0
	no = m.G1
	if no == 2 {
		goto L
	}
	bj = l0
	dl = l1
	ch = l2
	fS = B
	iO = B
	iP = B
	ae = B
	iQ = B
	iR = B
	af = B
	ag = B
	iS = B
	iT = B
	w = B
	iy = 0
M:
	nH = m.G1
	if nH == 2 {
		goto N
	}
	v = B
O:
	nO = m.G1
	if nO == 0 {
		goto P
	}
	aS = iO
	dm = iP
	c = iQ
	N = iR
	aT = iS
	ah = iT
Q:
	nR = m.G1
	if nR == 0 {
		goto R
	}
	bk = bj
	dn = dl
	fT = ch
	ci = fS
	dc = iy
S:
	nU = m.G1
	if dn != 0 {
		goto T
	}
	i0 = 1
U:
	if i0 != 0 {
		goto V
	}
W:
	or = m.G1
	if or == 0 {
		goto X
	}
	do = bk
	dp = dn
	bm = fT
	dq = ci
	iA = dc
Y:
	ot = m.G1
	if ot != 0 {
		goto Z
	}
	dr = base.B2i32(bm != N)
aa:
	ou = m.G1
	if ou == 0 {
		goto ab
	}
	bn = do
	ds = dp
	dd = iA
ac:
	ow = m.G1
	if ds != 0 {
		goto ad
	}
	ja = 1
ae:
	if ja != 0 {
		goto af
	}
ag:
	o3 = m.G1
	if o3 == 0 {
		goto ah
	}
	d = bn
	x = ds
	bg = dd
ai:
	o5 = m.G1
	if o5 != 0 {
		goto aj
	}
	cj = base.B2i32(N+1 != bm)
ak:
	o6 = m.G1
	if o6 == 0 {
		goto al
	}
	dt = bm
	du = dq
am:
	o7 = m.G1
	if o7 == 0 {
		goto an
	}
	jk = dt
	jl = du
	jm = aS
	jn = cj
	av = ae
	jo = N
	bp = aT
ao:
	aU = jk
	jp = jl
	jq = jm
	jr = jn
	aw = jo
	js = af
	jt = ag
	ju = ah
	iC = bg
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pa = m.G1
	if pa == 0 {
		goto aq
	}
	fX = jp
	fY = jq
	dy = jr
	aV = js
	ax = jt
	ai = ju
ar:
	pd = m.G1
	if pd == 0 {
		goto as
	}
	dz = fX
	fZ = fY
	dA = dy
	df = iC
at:
	ph = m.G1
	if ph == 0 {
		goto au
	}
	dB = fZ
	cm = dA
	cn = aV
	co = ai
av:
	pi = m.G1
	if base.B2i32(pi == 0)|base.B2i32(v == 2) != 0 {
		goto aw
	}
	f0 = dB
ax:
	pl = m.G1
	if pl == 0 {
		goto ay
	}
	jC = f0
	jD = cm
	jE = cn
	f1 = co
az:
	pn = m.G1
	if pn == 0 {
		goto aA
	}
	jG = dz
	jH = jC
	jI = jD
aB:
	aW = jG
	bq = jH
	cp = jI
	aj = jE
	ak = f1
	dg = df
d:
	pp = m.G1
	if pp == 0 {
		goto aC
	}
	cq = bq
	aX = cp
	bh = dg
aD:
	pq = m.G1
	if base.B2i32(pq == 0)|base.B2i32(v == 3) != 0 {
		goto aE
	}
aF:
	ps = m.G1
	if ps == 0 {
		goto aG
	}
	f2 = aU
	f3 = aW
	f4 = cq
	f5 = aw
aH:
	pt = m.G1
	if pt == 0 {
		hA = d
		hB = x
		hC = f2
		hD = f3
		hE = f4
		hF = aX
		hG = av
		eJ = c
		hH = f5
		hI = v
		hJ = aj
		hK = ax
		hL = bp
		hM = ak
		hN = w
		iF = bh
		goto n
	}
	f6 = f2
	f7 = f3
	aY = f4
	f8 = aX
	dD = av
	al = f5
	C = aj
	D = ax
	jM = bp
	z = ak
	L = bh
aI:
	pu = m.G1
	if pu == 0 {
		goto aJ
	}
	dE = f6
	br = f7
	A = f8
	G = jM
aK:
	pw = m.G1
	if pw == 0 {
		goto aL
	}
	dF = dE
	cr = dD
aM:
	px = m.G1
	if base.B2i32(px == 0)|base.B2i32(v == 4) != 0 {
		goto aN
	}
	Y = dF
aO:
	pA = m.G1
	if pA == 0 {
		goto aP
	}
	dG = aY
	O = cr
aQ:
	pD = m.G1
	if base.B2i32(pD == 0)|base.B2i32(v == 5) != 0 {
		goto aR
	}
	ay = br
aS:
	pG = m.G1
	if pG == 0 {
		goto aT
	}
	dH = dG
aU:
	pI = m.G1
	if pI == 0 {
		goto aV
	}
	dI = dH
aW:
	pK = m.G1
	if base.B2i32(pK == 0)|base.B2i32(v == 6) != 0 {
		goto aX
	}
	ga = al
aY:
	pN = m.G1
	if pN == 0 {
		goto aZ
	}
	jR = dI
a0:
	jS = jR
	am = ga
a1:
	pS = m.G1
	if pS == 0 {
		goto a2
	}
	bs = jS
a3:
	pU = m.G1
	if base.B2i32(pU == 0)|base.B2i32(v == 7) != 0 {
		goto a4
	}
a5:
	pW = m.G1
	if pW == 0 {
		goto a6
	}
	y = Y
a7:
	pY = m.G1
	if base.B2i32(pY == 0)|base.B2i32(v == 8) != 0 {
		goto a8
	}
	gb = bs
a9:
	p1 = m.G1
	if p1 != 0 {
		goto ba
	}
	dJ = base.B2i32(gb != 100)
bb:
	p2 = m.G1
	if p2 == 0 {
		goto bc
	}
	aZ = ay
	cs = dJ
bd:
	p5 = m.G1
	if cs != 0 {
		goto be
	}
	jT = 1
bf:
	if jT != 0 {
		goto bg
	}
	jV = cs
bh:
	qa = m.G1
	if qa == 0 {
		goto bi
	}
	dL = jV
	dh = L
bj:
	qb = m.G1
	if base.B2i32(qb == 0)|base.B2i32(v == 10) != 0 {
		goto bk
	}
	dM = am
bl:
	qe = m.G1
	if dM != 0 {
		goto bm
	}
	jX = 1
bn:
	if jX == 0 {
		bt = dL
		dO = dM
		iD = dh
		goto bo
	}
	dN = dL
	gd = dM
	fG = dh
bp:
	qf = m.G1
	if qf == 0 {
		goto bq
	}
	bt = dN
	dO = gd
	iD = fG
bo:
	qg = m.G1
	if qg == 0 {
		goto br
	}
	jZ = O
bs:
	ge = bt
	dP = jZ
	ct = dO
	cd = iD
o:
	qh = m.G1
	if qh == 0 {
		goto bt
	}
	dQ = ge
bu:
	qj = m.G1
	if qj == 0 {
		goto bv
	}
	j0 = dQ
	j1 = ct
	j2 = G
bw:
	j3 = aZ
	a0 = j0
	j4 = dP
	bu = j1
	gg = C
	dR = D
	bv = j2
	dS = w
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qk = m.G1
	if qk == 0 {
		goto by
	}
	dT = j3
	dU = j4
bz:
	ql = m.G1
	if ql == 0 {
		goto bA
	}
	gh = dU
	dW = gg
bB:
	qn = m.G1
	if base.B2i32(qn == 0)|base.B2i32(v == 11) != 0 {
		goto bC
	}
bD:
	az = dT
	gi = gh
	gj = dW
p:
	qp = m.G1
	if qp == 0 {
		goto bE
	}
	dX = gi
	gl = gj
bF:
	qr = m.G1
	if qr == 0 {
		goto bG
	}
	cu = dX
	cv = dR
bH:
	qu = m.G1
	if qu|cv == 0 {
		goto bI
	}
	gm = gl
	gn = dS
bJ:
	qv = m.G1
	if base.B2i32(qv == 0)|base.B2i32(v == 12) != 0 {
		goto bK
	}
	kj = gm
bL:
	kk = gn
	gu = kj
bM:
	q5 = m.G1
	if q5 == 0 {
		goto bN
	}
bO:
	kl = cu
	gv = gu
	gw = cv
	gx = kk
bP:
	q6 = m.G1
	if q6 == 0 {
		goto bQ
	}
	kq = a0
	kr = kl
	ks = bu
	kt = bv
bR:
	ku = az
	gy = kq
	gz = kr
	gA = ks
	gB = gv
	gC = gw
	gD = kt
	gE = gx
bS:
	q8 = m.G1
	if q8 == 0 {
		goto bT
	}
	gF = ku
	gG = gy
	gH = gz
	gI = gA
	gJ = gB
	gK = gC
	gL = gD
	gM = gE
	iE = cd
bU:
	q9 = m.G1
	if base.B2i32(q9 == 0)|base.B2i32(v == 13) != 0 {
		goto bV
	}
	kv = gF
bW:
	bw = y
	a1 = kv
	bx = gG
	by = gH
	bz = gI
	bA = gJ
	bB = gK
	bC = gL
	bD = gM
	ce = iE
e:
	rc = m.G1
	if a1 != 0 {
		goto bX
	}
	kw = 1
bY:
	if kw == 0 {
		kR = x
		kS = bw
		g1 = a1
		kT = bx
		kU = by
		kV = bz
		kW = bA
		kX = bB
		kY = bC
		kZ = bD
		nj = ce
		goto bZ
	}
	kx = bw
	gN = a1
	d3 = bx
	d4 = by
	d5 = bz
	d6 = bA
	d7 = bB
	ky = bC
	d8 = bD
	fH = ce
b0:
	rd = m.G1
	if rd == 0 {
		goto b1
	}
	gU = kx
	gV = gN
	gW = d3
	gX = d4
	gY = d5
	gZ = ky
b2:
	rh = m.G1
	if base.B2i32(rh == 0)|base.B2i32(v == 14) != 0 {
		goto b3
	}
	g0 = x
b4:
	rk = m.G1
	if rk == 0 {
		goto b5
	}
	kQ = gV
b6:
	kR = g0
	kS = gU
	g1 = kQ
	kT = gW
	kU = gX
	kV = gY
	kW = d6
	kX = d7
	kY = gZ
	kZ = d8
	nj = fH
bZ:
	rl = m.G1
	if rl == 0 {
		goto b7
	}
	Z = kR
	Q = kS
	k0 = g1
	E = kT
	k1 = A
	ef = kU
	aB = kV
	aC = kW
	aD = kX
	aE = kY
	an = z
	aF = kZ
	aP = nj
b8:
	rm = m.G1
	if rm == 0 {
		goto b9
	}
	g3 = k0
	eg = k1
ca:
	rq = m.G1
	if base.B2i32(rq == 0)|base.B2i32(v == 15) != 0 {
		goto cb
	}
	cA = g3
cc:
	rt = m.G1
	if rt == 0 {
		goto cd
	}
	eh = eg
	aG = ef
ce:
	rv = m.G1
	if base.B2i32(rv == 0)|base.B2i32(v == 16) != 0 {
		goto cf
	}
	aH = cA
cg:
	sL = m.G1
	if sL == 0 {
		goto ch
	}
	eq = eh
ci:
	sN = m.G1
	if sN == 0 {
		goto cj
	}
	hj = eq
ck:
	sO = m.G1
	if base.B2i32(sO == 0)|base.B2i32(v == 17) != 0 {
		goto cl
	}
	ev = hj
cm:
	tw = m.G1
	if tw == 0 {
		goto cn
	}
	cG = d
	bJ = ev
	bK = aG
co:
	tz = m.G1
	if base.B2i32(tz == 0)|base.B2i32(v == 18) != 0 {
		goto cp
	}
	cH = aH
cq:
	tC = m.G1
	if tC == 0 {
		goto cr
	}
	ew = cG
	ex = Q
cs:
	tF = m.G1
	if base.B2i32(tF == 0)|base.B2i32(v == 19) != 0 {
		goto ct
	}
cu:
	hr = ew
	hs = ex
cv:
	tH = m.G1
	if tH == 0 {
		goto cw
	}
	cI = hr
	cJ = hs
	bL = cH
	cK = bJ
	cL = bK
g:
	tI = m.G1
	if base.B2i32(tI == 0)|base.B2i32(v == 20) != 0 {
		goto cx
	}
cy:
	tK = m.G1
	if tK != 0 {
		goto cz
	}
	lR = 0
cA:
	ht = cI
	hu = cJ
	ey = lR
	hv = cK
	hw = cL
q:
	tL = m.G1
	if tL == 0 {
		goto cB
	}
	ao = ht
	cM = Z
	hx = hu
	ez = ey
	hy = E
	hz = hv
	eA = hw
	eB = aB
	eC = aC
	eD = aD
	bM = aE
	eE = an
	eF = aF
	fI = aP
r:
	tM = m.G1
	if tM == 0 {
		goto cC
	}
	eG = hx
	eH = hy
	eI = hz
cD:
	tQ = m.G1
	if base.B2i32(tQ == 0)|base.B2i32(v == 21) != 0 {
		goto cE
	}
cF:
	tS = m.G1
	if tS == 0 {
		goto cG
	}
	hA = ao
	hB = cM
	hC = eG
	hD = ez
	hE = eH
	hF = eI
	hG = eA
	eJ = c
	hH = eB
	hI = v
	hJ = eC
	hK = eD
	hL = bM
	hM = eE
	hN = eF
	iF = fI
n:
	tT = m.G1
	if tT != 0 {
		goto cH
	}
	tU = *(*int32)(unsafe.Add(a, uint32(eJ)+32))
	lT = tU
cI:
	ap = hA
	aI = hB
	hO = hC
	cN = hD
	eK = hE
	eL = hG
	S = eJ
	eM = hH
	aJ = hI
	eN = hJ
	eO = hK
	V = hL
	eP = hM
	eQ = hN
	fJ = iF
	eR = lT
cJ:
	tV = m.G1
	if tV == 0 {
		goto cK
	}
	lU = hO
	lV = eN
	lW = eP
cL:
	aq = lU
	lX = cN
	lY = eK
	W = eR
	lZ = eL
	l3 = eM
	I = lV
	bN = eO
	ar = lW
	bO = eQ
	iG = fJ
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tZ = m.G1
	if tZ == 0 {
		goto cN
	}
	as = lX
	eS = lY
	bP = lZ
	a2 = l3
cO:
	t2 = m.G1
	if t2 == 0 {
		goto cP
	}
	eT = eS
	eU = bP
	cf = iG
cQ:
	t6 = m.G1
	if t6 == 0 {
		goto cR
	}
	eV = as
	cO = eT
	eW = eU
	eX = a2
	cP = bN
	cQ = bO
cS:
	t7 = m.G1
	if base.B2i32(t7 == 0)|base.B2i32(aJ == 22) != 0 {
		goto cT
	}
	hP = eV
cU:
	ua = m.G1
	if ua == 0 {
		bQ = hP
		ml = cO
		eY = eW
		hR = eX
		hS = cP
		a3 = cQ
		goto cV
	}
	hQ = hP
	mc = cO
	md = eW
	me = eX
	mf = cP
	mg = cQ
cW:
	ub = m.G1
	if ub == 0 {
		goto cX
	}
	mi = hQ
	mj = md
	mk = me
cY:
	bQ = mi
	ml = mc
	eY = mj
	hR = mk
	hS = mf
	a3 = mg
cV:
	uc = m.G1
	if uc == 0 {
		goto cZ
	}
	aK = ml
	hT = eY
	at = hR
	a4 = hS
c0:
	uf = m.G1
	if uf == 0 {
		goto c1
	}
	cS = hT
	aQ = cf
c2:
	uh = m.G1
	if cS != 0 {
		goto c3
	}
	mo = 1
c4:
	if mo != 0 {
		goto c5
	}
	hU = cS
c6:
	um = m.G1
	if base.B2i32(um == 0)|base.B2i32(aJ == 24) != 0 {
		goto c7
	}
	cT = hU
c8:
	up = m.G1
	if up == 0 {
		goto c9
	}
	mq = I
da:
	cU = cT
	e0 = mq
	fL = aQ
db:
	ur = m.G1
	if ur == 0 {
		goto dc
	}
	e1 = cU
	e2 = e0
	fM = fL
s:
	ut = m.G1
	if ut == 0 {
		goto dd
	}
	hV = W
	cV = e1
	e3 = e2
	fN = fM
t:
	uu = m.G1
	if uu == 0 {
		goto de
	}
	e4 = bQ
	e5 = aK
	e6 = hV
	e7 = cV
	e8 = at
	e9 = e3
	fa = a4
	fb = a3
	fO = fN
h:
	uv = m.G1
	if uv != 0 {
		goto df
	}
	ms = 0
dg:
	bR = ms
	fc = e5
	cW = e6
	cX = e7
	cY = e8
	cZ = e9
	c0 = fa
	c1 = ar
	c2 = fb
	dj = fO
u:
	uw = m.G1
	if uw == 0 {
		goto dh
	}
	mu = aq
	mv = fc
di:
	fe = mu
	ff = bR
	fg = mv
	fh = cW
	fi = cX
	fj = cY
	fk = cZ
	fl = c0
	c3 = c1
	fm = c2
	fP = dj
v:
	ux = m.G1
	if ux == 0 {
		goto dj
	}
	aL = ap
	bS = aI
	mw = fe
	mx = ff
	hW = fg
	my = fh
	fn = fi
	T = S
	hX = fj
	bT = aJ
	fo = fk
	fp = fl
	X = V
	hY = c3
	bU = fm
	iH = fP
dk:
	uy = m.G1
	if uy == 0 {
		goto dl
	}
	fq = mw
	hZ = mx
	h0 = my
dm:
	uz = m.G1
	if uz == 0 {
		goto dn
	}
	mA = fq
	mB = hZ
do:
	fr = mA
	c4 = mB
	mC = hW
	mD = h0
	mE = hX
	mF = hY
	nl = iH
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uA = m.G1
	if uA == 0 {
		goto dq
	}
	c5 = mC
	c6 = mD
	fs = mE
	ft = mF
	dk = nl
dr:
	uE = m.G1
	if base.B2i32(uE == 0)|base.B2i32(bT == 25) != 0 {
		goto ds
	}
dt:
	uG = m.G1
	if uG == 0 {
		goto du
	}
	mI = fr
	mJ = c4
dv:
	uH = m.G1
	if uH == 0 {
		goto dw
	}
	mK = mJ
	mL = c6
dx:
	mM = mI
	h4 = mK
	h5 = c5
	h6 = mL
	h7 = fs
	h8 = ft
	iJ = dk
dy:
	uK = m.G1
	if uK == 0 {
		goto dz
	}
	mN = mM
	mO = fn
	mP = fo
dA:
	bV = mN
	a5 = h4
	mQ = h5
	aa = h6
	U = mO
	mR = h7
	ab = mP
	mS = fp
	mT = h8
	iK = iJ
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uO = m.G1
	if uO == 0 {
		goto dC
	}
	bW = mQ
	c7 = mR
	bX = mS
	a6 = mT
dD:
	uR = m.G1
	if uR == 0 {
		goto dE
	}
	aM = bW
	aN = c7
	fv = bX
	a7 = a6
	iL = iK
dF:
	uU = m.G1
	if uU == 0 {
		goto dG
	}
	c8 = fv
	aR = iL
dH:
	uW = m.G1
	if c8 != 0 {
		goto dI
	}
	mZ = 1
dJ:
	if mZ == 0 {
		fx = c8
		goto w
	}
	uX = m.G1
	if base.B2i32(uX == 0)|base.B2i32(bT == 26) != 0 {
		goto dK
	}
	fw = c8
dL:
	u0 = m.G1
	if u0 == 0 {
		goto dM
	}
	fx = fw
w:
	u1 = m.G1
	if base.B2i32(u1 == 0)|base.B2i32(bT == 27) != 0 {
		goto dN
	}
	c9 = fx
dO:
	u4 = m.G1
	if u4 == 0 {
		goto dP
	}
	m1 = aa
	m2 = U
dQ:
	h9 = m1
	m3 = m2
	m4 = c9
	nn = aR
dR:
	u5 = m.G1
	if u5 == 0 {
		goto dS
	}
	m7 = ab
	m8 = m4
dT:
	a8 = a5
	bY = aM
	a9 = h9
	ba = m3
	bb = aN
	aO = m7
	bc = m8
	bd = a7
	bi = nn
c:
	u6 = m.G1
	if u6 == 0 {
		goto dU
	}
	na = bV
	nb = bY
dV:
	u7 = m.G1
	if u7 == 0 {
		goto dW
	}
dX:
	bZ = aL
	b0 = bS
	b1 = na
	be = a8
	b2 = nb
	b3 = a9
	b4 = ba
	bf = T
	b5 = bb
	b6 = bT
	b7 = aO
	b8 = bc
	b9 = X
	ca = bd
	cb = bU
	cg = bi
f:
	u8 = m.G1
	if u8 == 0 {
		goto dY
	}
	nc = b1
dZ:
	ia = bZ
	fz = b0
	fA = nc
	nd = be
	ib = b2
	fB = b3
	ic = b4
	fC = bf
	id = b5
	ie = b6
	ig = b7
	ih = b8
	ii = b9
	ij = ca
	ik = cb
	iM = cg
d0:
	va = m.G1
	if va != 0 {
		goto d1
	}
	fD = 0
d2:
	vb = m.G1
	if base.B2i32(vb == 0)|base.B2i32(ie == 28) != 0 {
		goto d3
	}
d4:
	vd = m.G1
	if vd == 0 {
		J = fD
		K = fC
		goto b
	}
	ne = ia
	il = fz
	im = fA
	da = fD
	in = ib
	cc = fB
	io = ic
	db = fC
	ip = id
	iq = ie
	ir = ig
	is = ih
	it = ii
	iu = ij
	iv = ik
	iN = iM
d5:
	ve = m.G1
	if ve == 0 {
		goto d6
	}
	fE = ne
d7:
	vg = m.G1
	if vg == 0 {
		goto d8
	}
	fF = fE
d9:
	vi = m.G1
	if base.B2i32(vi == 0)|base.B2i32(iq == 29) != 0 {
		goto ea
	}
	iw = fF
eb:
	vl = m.G1
	if vl == 0 {
		goto ec
	}
	ng = iw
ed:
	nh = ng
ee:
	vq = m.G1
	if vq == 0 {
		goto ef
	}
	ix = nh
eg:
	vs = m.G1
	if base.B2i32(vs == 0)|base.B2i32(iq == 30) != 0 {
		goto eh
	}
ei:
	J = da
	K = db
b:
	vu = m.G1
	if vu == 0 {
		goto ej
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr + -64
	ns = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ns)))
	nt = *(*int32)(unsafe.Add(a, uint32(F)))
	nu = *(*int32)(unsafe.Add(a, uint32(F)+8))
	nv = *(*int32)(unsafe.Add(a, uint32(F)+12))
	nw = *(*int32)(unsafe.Add(a, uint32(F)+16))
	nx = *(*int32)(unsafe.Add(a, uint32(F)+20))
	ny = *(*int32)(unsafe.Add(a, uint32(F)+24))
	nz = *(*int32)(unsafe.Add(a, uint32(F)+28))
	nA = *(*int32)(unsafe.Add(a, uint32(F)+32))
	vE = *(*int64)(unsafe.Add(a, uint32(F)+36))
	nB = *(*int32)(unsafe.Add(a, uint32(F)+44))
	nC = *(*int32)(unsafe.Add(a, uint32(F)+48))
	nD = *(*int32)(unsafe.Add(a, uint32(F)+52))
	nE = *(*int32)(unsafe.Add(a, uint32(F)+56))
	nF = *(*int32)(unsafe.Add(a, uint32(F)+60))
	nG = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bj = nt
	dl = nG
	ch = nu
	fS = nw
	iO = nv
	iP = nx
	ae = ny
	iQ = nz
	iR = nA
	af = nB
	ag = nE
	iS = nC
	iT = nD
	w = nF
	iy = vE
	goto M
a:
	vv = m.G2
	vw = *(*int32)(unsafe.Add(a, uint32(vv)))
	*(*int32)(unsafe.Add(a, uint32(vw))) = t
	vx = m.G2
	vy = m.G2
	vz = *(*int32)(unsafe.Add(a, uint32(vy)))
	*(*int32)(unsafe.Add(a, uint32(vx))) = vz + 4
	vA = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(vA)))
	*(*int32)(unsafe.Add(a, uint32(H))) = e
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(H)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(H)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(H)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(H)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(H)+56)) = p
	*(*int32)(unsafe.Add(a, uint32(H)+60)) = s
	vB = m.G2
	vC = m.G2
	vD = *(*int32)(unsafe.Add(a, uint32(vC)))
	*(*int32)(unsafe.Add(a, uint32(vB))) = vD - -64
	m.StepsLeft = b
	return 0
N:
	nI = m.G2
	nJ = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(nI))) = nK - 4
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	v = nN
	goto O
P:
	nP = m.G0
	iU = nP - 48
	m.G0 = iU
	iV = *(*int32)(unsafe.Add(a, uint32(bj)))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+12))
	nQ = *(*int32)(unsafe.Add(a, uint32(iW)+16))
	iX = *(*int32)(unsafe.Add(a, uint32(bj)+24))
	aS = iW
	dm = base.B2i32(iX != 3)
	c = iU
	N = nQ
	aT = iX
	ah = iV
	goto Q
R:
	if dm != 0 {
		do = bj
		dp = dl
		bm = ch
		dq = fS
		iA = iy
		goto Y
	}
	iY = 0
	nS = base.B2i32(ch != N)
	if ch != N {
		J = iY
		K = c
		goto b
	}
	vF = *(*int64)(unsafe.Add(a, uint32(bj)+64))
	iZ = *(*int32)(unsafe.Add(a, uint32(dl)))
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(iZ)+17)))
	bk = iZ
	dn = base.B2i32(nT&144 == 0)
	fT = nS
	ci = iY
	dc = vF
	goto S
T:
	i0 = nU
	goto U
V:
	nV = m.G1
	i1 = 0
	if base.B2i32(nV == i1)|base.B2i32(v == i1) != 0 {
		goto ek
	}
el:
	oq = m.G1
	if oq == 0 {
		J = ci
		K = c
		goto b
	}
	goto W
ek:
	i2 = 0
	nW = m.G1
	if nW == 2 {
		goto em
	}
	bl = bk
	iz = dc
en:
	n2 = m.G1
	if n2 == 2 {
		goto eo
	}
	i4 = i2
ep:
	n9 = m.G1
	oa = m.G1
	if oa != 0 {
		goto eq
	}
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+17)))
	i5 = base.B2i32(ob&144 == 0)
er:
	if i5 != 0 {
		goto es
	}
	i6 = 1
et:
	fU = 0
	oc = m.G1
	if base.B2i32(oc == fU)|base.B2i32(i4 == fU) != 0 {
		goto eu
	}
	i7 = fU
ev:
	if i7 != 0 {
		goto ew
	}
ex:
	oe = m.G1
	if oe == 0 {
		goto ey
	}
x:
	op = m.G1
	if op == 1 {
		e = bk
		f = dn
		g = fT
		h = ci
		i = aS
		j = dm
		k = ae
		l = c
		n = N
		o = af
		p = ag
		q = aT
		r = ah
		s = w
		u = dc
		t = 0
		goto a
	}
	goto el
em:
	nX = m.G2
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = nZ - 12
	n0 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(n0)))
	n1 = *(*int32)(unsafe.Add(a, uint32(i3)))
	vG = *(*int64)(unsafe.Add(a, uint32(i3)+4))
	bl = n1
	iz = vG
	goto en
ez:
	og = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = 0
	oi = m.G2
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(oi))) = ok + 4
	ol = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = bl
	*(*int64)(unsafe.Add(a, uint32(i8)+4)) = iz
	om = m.G2
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(om))) = oo + 12
	goto x
eo:
	n3 = m.G2
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n5 - 4
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	i4 = n8
	goto ep
eq:
	i5 = i2
	goto er
es:
	i6 = n9
	goto et
eu:
	i7 = i6
	goto ev
ew:
	m.StepsLeft = b - 1
	Fn1723(m, bl)
	a = m.M
	b = m.StepsLeft
	od = m.G1
	if od == 1 {
		goto ez
	}
	goto ex
ey:
	of = 4
	*(*uint16)(unsafe.Add(a, uint32(bl)+16)) = uint16(of)
	*(*int64)(unsafe.Add(a, uint32(bl))) = iz
	goto x
X:
	os = 4
	*(*uint16)(unsafe.Add(a, uint32(bk)+16)) = uint16(os)
	*(*int64)(unsafe.Add(a, uint32(bk))) = dc
	J = ci
	K = c
	goto b
Z:
	dr = dm
	goto aa
ab:
	if dr != 0 {
		d = do
		x = dp
		bg = iA
		goto ai
	}
	vH = *(*int64)(unsafe.Add(a, uint32(do)+16))
	i9 = *(*int32)(unsafe.Add(a, uint32(dp)))
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(i9)+17)))
	bn = i9
	ds = base.B2i32(ov&144 == 0)
	dd = vH
	goto ac
ad:
	ja = ow
	goto ae
af:
	ox = m.G1
	if base.B2i32(ox == 0)|base.B2i32(v == 1) != 0 {
		goto eA
	}
eB:
	o2 = m.G1
	if o2 == 0 {
		goto eC
	}
	goto ag
eA:
	jb = 0
	oy = m.G1
	if oy == 2 {
		goto eD
	}
	bo = bn
	iB = dd
eE:
	oE = m.G1
	if oE == 2 {
		goto eF
	}
	jd = jb
eG:
	oL = m.G1
	oM = m.G1
	if oM != 0 {
		goto eH
	}
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+17)))
	je = base.B2i32(oN&144 == 0)
eI:
	if je != 0 {
		goto eJ
	}
	jf = 1
eK:
	fV = 0
	oO = m.G1
	if base.B2i32(oO == fV)|base.B2i32(jd == fV) != 0 {
		goto eL
	}
	jg = fV
eM:
	if jg != 0 {
		goto eN
	}
eO:
	oQ = m.G1
	if oQ == 0 {
		goto eP
	}
y:
	ji = 1
	o1 = m.G1
	if o1 == ji {
		e = bn
		f = ds
		g = bm
		h = dq
		i = aS
		j = dr
		k = ae
		l = c
		n = N
		o = af
		p = ag
		q = aT
		r = ah
		s = w
		u = dd
		t = ji
		goto a
	}
	goto eB
eD:
	oz = m.G2
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(oz))) = oB - 12
	oC = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(oC)))
	oD = *(*int32)(unsafe.Add(a, uint32(jc)))
	vI = *(*int64)(unsafe.Add(a, uint32(jc)+4))
	bo = oD
	iB = vI
	goto eE
eQ:
	oS = m.G2
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = 0
	oU = m.G2
	oV = m.G2
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = oW + 4
	oX = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = bo
	*(*int64)(unsafe.Add(a, uint32(jh)+4)) = iB
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 + 12
	goto y
eF:
	oF = m.G2
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = oH - 4
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	jd = oK
	goto eG
eH:
	je = jb
	goto eI
eJ:
	jf = oL
	goto eK
eL:
	jg = jf
	goto eM
eN:
	m.StepsLeft = b - 1
	Fn1723(m, bo)
	a = m.M
	b = m.StepsLeft
	oP = m.G1
	if oP == 1 {
		goto eQ
	}
	goto eO
eP:
	oR = 4
	*(*uint16)(unsafe.Add(a, uint32(bo)+16)) = uint16(oR)
	*(*int64)(unsafe.Add(a, uint32(bo))) = iB
	goto y
eC:
	J = 0
	K = c
	goto b
ah:
	o4 = 4
	*(*uint16)(unsafe.Add(a, uint32(bn)+16)) = uint16(o4)
	*(*int64)(unsafe.Add(a, uint32(bn))) = dd
	J = 0
	K = c
	goto b
aj:
	cj = dr
	goto ak
al:
	if cj != 0 {
		Z = x
		Q = bm
		k0 = dq
		E = aS
		k1 = cj
		ef = ae
		aB = N
		aC = af
		aD = ag
		aE = aT
		an = ah
		aF = w
		aP = bg
		goto b8
	}
	dt = aT - 1
	du = 0
	goto am
an:
	switch dt {
	case 0, 3:
		f6 = dt
		f7 = du
		aY = aS
		f8 = cj
		dD = ae
		al = N
		C = af
		D = ag
		jM = aT
		z = ah
		L = bg
		goto aI
	case 1:
	default:
		J = du
		K = c
		goto b
	}
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if dw != 0 {
		goto eR
	}
	au = dv
eS:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dx
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	ck = *(*int32)(unsafe.Add(a, uint32(aS)+68))
	switch ck {
	case 0:
		aL = d
		bS = x
		mw = dv
		mx = dw
		hW = ck
		my = dx
		fn = ae
		T = c
		hX = N
		bT = v
		fo = af
		fp = ag
		X = au
		hY = ah
		bU = w
		iH = bg
		goto dk
	default:
		ia = d
		fz = x
		fA = dv
		nd = dw
		ib = ck
		fB = dx
		ic = ae
		fC = c
		id = N
		ie = v
		ig = af
		ih = ag
		ii = au
		ij = ah
		ik = w
		iM = bg
		goto d0
	case 2:
		goto eT
	}
eR:
	o8 = *(*int32)(unsafe.Add(a, uint32(dw)+16))
	au = o8
	goto eS
eT:
	fW = 0
	o9 = base.B2i32(au < 2)
	if au < 2 {
		ap = d
		aI = x
		hO = o9
		cN = fW
		eK = ck
		eL = ae
		S = c
		eM = N
		aJ = v
		eN = af
		eO = ag
		V = au
		eP = ah
		eQ = w
		fJ = bg
		eR = fW
		goto cJ
	}
	jj = 1
	jk = 0
	jl = fW
	jm = ck
	jn = dx
	av = au - jj
	jo = jj
	bp = au
	goto ao
aq:
	jv = *(*int32)(unsafe.Add(a, uint32(d)+52))
	pb = *(*int32)(unsafe.Add(a, uint32(jv)+20))
	jw = *(*int32)(unsafe.Add(a, uint32(pb+aU)))
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	pc = *(*int32)(unsafe.Add(a, uint32(jx)+4))
	jy = 0
	fX = jy
	fY = jy
	dy = jv
	aV = jx
	ax = pc
	ai = jw
	goto ar
as:
	if ax != 0 {
		aW = fX
		bq = fY
		cp = dy
		aj = aV
		ak = ai
		dg = iC
		goto d
	}
	cl = 0
	de = *(*int64)(unsafe.Add(a, uint32(aV)+24))
	pe = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	ni = *(*int64)(unsafe.Add(a, uint32(pe)+24))
	pf = base.B2i32(de != ni)
	if de != ni {
		aW = cl
		bq = cl
		cp = pf
		aj = aV
		ak = ai
		dg = de
		goto d
	}
	jz = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	pg = base.B2i32(jz <= 0)
	if jz <= 0 {
		aW = cl
		bq = cl
		cp = pg
		aj = aV
		ak = ai
		dg = de
		goto d
	}
	jA = *(*int32)(unsafe.Add(a, uint32(ai)+40))
	dz = jA
	fZ = cl
	dA = base.B2i32(jA == 0)
	df = de
	goto at
au:
	if dA != 0 {
		jC = fZ
		jD = dA
		jE = aV
		f1 = ai
		goto az
	}
	jB = 24
	dB = dz + jB
	cm = ai + 20
	cn = c + jB
	co = c + 28
	goto av
aw:
	m.StepsLeft = b - 1
	pj = Fn2814(m, cm, df, dB, co, cn)
	a = m.M
	b = m.StepsLeft
	pk = m.G1
	if pk == 1 {
		e = d
		f = x
		g = aU
		h = dz
		i = dB
		j = cm
		k = av
		l = c
		n = aw
		o = cn
		p = ax
		q = bp
		r = co
		s = w
		u = df
		t = 2
		goto a
	}
	f0 = pj
	goto ax
ay:
	pm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aW = pm
	bq = f0
	cp = cm
	aj = cn
	ak = co
	dg = df
	goto d
aA:
	jF = *(*int32)(unsafe.Add(a, uint32(f1)+36))
	po = *(*int32)(unsafe.Add(a, uint32(jF)+12))
	jG = po
	jH = 0
	jI = jF
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bq
	cq = c + 32
	aX = c + 44
	bh = base.I64_extend_i32_s(aW)
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn2815(m, aX, cq, bh)
	a = m.M
	b = m.StepsLeft
	pr = m.G1
	if pr == 1 {
		e = d
		f = x
		g = aU
		h = aW
		i = cq
		j = aX
		k = av
		l = c
		n = aw
		o = aj
		p = ax
		q = bp
		r = ak
		s = w
		u = bh
		t = 3
		goto a
	}
	goto aF
aG:
	dC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if dC != 0 {
		hA = d
		hB = x
		hC = aU
		hD = dC
		hE = cq
		hF = aX
		hG = av
		eJ = c
		hH = aw
		hI = v
		hJ = aj
		hK = ax
		hL = bp
		hM = ak
		hN = w
		iF = bh
		goto n
	}
	jJ = aU + 4
	jK = base.B2i32(aw < av)
	jL = aw + 1
	if aw < av {
		aU = jJ
		jp = dC
		jq = jK
		jr = aX
		aw = jL
		js = aj
		jt = ax
		ju = ak
		iC = bh
		goto ap
	}
	f2 = jJ
	f3 = dC
	f4 = jK
	f5 = jL
	goto aH
aJ:
	f9 = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if f9 != 0 {
		ao = d
		cM = x
		hx = f6
		ez = f7
		hy = aY
		hz = f8
		eA = dD
		eB = al
		eC = C
		eD = D
		bM = f9
		eE = z
		eF = w
		fI = L
		goto r
	}
	jN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = jN
	pv = *(*int32)(unsafe.Add(a, uint32(d)+72))
	jO = *(*int32)(unsafe.Add(a, uint32(d)+76))
	dE = base.B2i32(jO == jN)
	br = jO
	A = pv
	G = f9
	goto aK
aL:
	if dE != 0 {
		kx = dE
		gN = br
		d3 = aY
		d4 = dD
		d5 = al
		d6 = C
		d7 = D
		ky = G
		d8 = w
		fH = L
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = br
	dF = c + 32
	cr = c + 16
	goto aM
aN:
	m.StepsLeft = b - 1
	py = Fn2801(m, dF, 16814765, cr)
	a = m.M
	b = m.StepsLeft
	pz = m.G1
	if pz == 1 {
		e = d
		f = x
		g = dF
		h = br
		i = aY
		j = A
		k = cr
		l = c
		n = al
		o = C
		p = D
		q = G
		r = z
		s = w
		u = L
		t = 4
		goto a
	}
	Y = py
	goto aO
aP:
	if Y != 0 {
		pC = *(*int32)(unsafe.Add(a, uint32(aY)))
		dG = pC
		O = c + 44
		goto aQ
	}
	pB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bw = Y
	a1 = pB
	bx = aY
	by = cr
	bz = al
	bA = C
	bB = D
	bC = G
	bD = w
	ce = L
	goto e
aR:
	jP = 0
	m.StepsLeft = b - 1
	pE = Fn1706(m, dG, Y, -1, 161, jP, O, jP)
	a = m.M
	b = m.StepsLeft
	pF = m.G1
	if pF == 1 {
		e = d
		f = x
		g = Y
		h = br
		i = dG
		j = A
		k = O
		l = c
		n = al
		o = C
		p = D
		q = G
		r = z
		s = w
		u = L
		t = 5
		goto a
	}
	ay = pE
	goto aS
aT:
	pH = *(*int32)(unsafe.Add(a, _consts[43]))
	dH = base.B2i32(pH == 0)
	goto aU
aV:
	if dH != 0 {
		jS = dH
		am = al
		goto a1
	}
	pJ = *(*int32)(unsafe.Add(a, _consts[41]))
	dI = pJ
	goto aW
aX:
	m.StepsLeft = b - 1
	pL = m.T0[dI].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	b = m.StepsLeft
	pM = m.G1
	if pM == 1 {
		e = d
		f = x
		g = Y
		h = ay
		i = dI
		j = A
		k = O
		l = c
		n = al
		o = C
		p = D
		q = G
		r = z
		s = w
		u = L
		t = 6
		goto a
	}
	ga = pL
	goto aY
aZ:
	pO = 18705640
	pP = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = pP - ga
	pQ = 18705676
	pR = *(*int32)(unsafe.Add(a, _consts[45]))
	jQ = pR - 1
	*(*int32)(unsafe.Add(a, _consts[45])) = jQ
	jR = jQ
	goto a0
a2:
	pT = *(*int32)(unsafe.Add(a, _consts[46]))
	bs = pT
	goto a3
a4:
	m.StepsLeft = b - 1
	m.T0[bs].(func(*base.Module, int32))(m, Y)
	a = m.M
	b = m.StepsLeft
	pV = m.G1
	if pV == 1 {
		e = d
		f = x
		g = Y
		h = ay
		i = bs
		j = A
		k = O
		l = c
		n = am
		o = C
		p = D
		q = G
		r = z
		s = w
		u = L
		t = 7
		goto a
	}
	goto a5
a6:
	if ay != 0 {
		bw = Y
		a1 = ay
		bx = bs
		by = O
		bz = am
		bA = C
		bB = D
		bC = G
		bD = w
		ce = L
		goto e
	}
	pX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	y = pX
	goto a7
a8:
	m.StepsLeft = b - 1
	pZ = Fn1707(m, y)
	a = m.M
	b = m.StepsLeft
	p0 = m.G1
	if p0 == 1 {
		e = d
		f = x
		g = y
		h = ay
		i = bs
		j = A
		k = O
		l = c
		n = am
		o = C
		p = D
		q = G
		r = z
		s = w
		u = L
		t = 8
		goto a
	}
	gb = pZ
	goto a9
ba:
	dJ = gb
	goto bb
bc:
	if dJ != 0 {
		gF = ay
		gG = dJ
		gH = O
		gI = am
		gJ = C
		gK = D
		gL = G
		gM = w
		iE = L
		goto bU
	}
	if y != 0 {
		goto eU
	}
	gc = 0
eV:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = gc
	p4 = *(*int32)(unsafe.Add(a, _consts[50]))
	aZ = gc
	cs = p4
	goto bd
eU:
	p3 = int32(*(*uint16)(unsafe.Add(a, uint32(y)+144)))
	gc = p3
	goto eV
be:
	jT = p5
	goto bf
bg:
	p6 = m.G1
	if base.B2i32(p6 == 0)|base.B2i32(v == 9) != 0 {
		goto eW
	}
	dK = cs
eX:
	p9 = m.G1
	if dK != 0 {
		goto eY
	}
	jU = 1
eZ:
	if jU == 0 {
		dN = dK
		gd = am
		fG = L
		goto bp
	}
	jV = dK
	goto bh
eW:
	m.StepsLeft = b - 1
	p7 = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	p8 = m.G1
	if p8 == 1 {
		e = d
		f = x
		g = y
		h = aZ
		i = cs
		j = A
		k = O
		l = c
		n = am
		o = C
		p = D
		q = G
		r = z
		s = w
		u = L
		t = 9
		goto a
	}
	dK = p7
	goto eX
eY:
	jU = p9
	goto eZ
bi:
	jW = aZ << 2
	dL = jW
	dh = base.I64_extend_i32_u(jW)
	goto bj
bk:
	m.StepsLeft = b - 1
	qc = Fn1662(m, dh)
	a = m.M
	b = m.StepsLeft
	qd = m.G1
	if qd == 1 {
		e = d
		f = x
		g = y
		h = aZ
		i = dL
		j = A
		k = O
		l = c
		n = am
		o = C
		p = D
		q = G
		r = z
		s = w
		u = dh
		t = 10
		goto a
	}
	dM = qc
	goto bl
bm:
	jX = qe
	goto bn
bq:
	if aZ != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+88)) = 0
		*(*int32)(unsafe.Add(a, uint32(d)+92)) = y
		bw = y
		a1 = 7
		bx = dN
		by = O
		bz = gd
		bA = C
		bB = D
		bC = G
		bD = w
		ce = fG
		goto e
	}
	ge = dN
	dP = O
	ct = 0
	cd = fG
	goto o
br:
	jY = base.B2i32(bt == 0)
	if bt == 0 {
		ge = bt
		dP = jY
		ct = dO
		cd = iD
		goto o
	}
	base.MemoryFill(m, dO, int32(0), bt)
	jZ = jY
	goto bs
bt:
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = ct
	qi = *(*int32)(unsafe.Add(a, uint32(d)+84))
	dQ = base.B2i32(qi <= 0)
	goto bu
bv:
	if dQ != 0 {
		ku = aZ
		gy = dQ
		gz = dP
		gA = ct
		gB = C
		gC = D
		gD = G
		gE = w
		goto bS
	}
	gf = 0
	j0 = gf
	j1 = gf
	j2 = gf
	goto bw
by:
	dT = 17928280
	dU = base.B2i32(y == 0)
	goto bz
bA:
	if dU != 0 {
		az = dT
		gi = dU
		gj = gg
		goto p
	}
	dV = *(*int32)(unsafe.Add(a, uint32(y)+120))
	qm = base.B2i32(dV == 0)
	if dV == 0 {
		j7 = qm
		goto z
	}
	j5 = int32(*(*uint16)(unsafe.Add(a, uint32(y)+144)))
	j6 = base.B2i32(uint32(j5) <= uint32(a0))
	if uint32(j5) <= uint32(a0) {
		j7 = j6
		goto z
	}
	az = dV + bv
	gi = j6
	gj = dV
	goto p
z:
	j8 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(j8)+64)) = 25
	gh = j7
	dW = j8
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn1725(m, dW, 25)
	a = m.M
	b = m.StepsLeft
	qo = m.G1
	if qo == 1 {
		e = d
		f = x
		g = y
		h = dT
		i = a0
		j = A
		k = gh
		l = c
		n = bu
		o = dW
		p = dR
		q = bv
		r = z
		s = dS
		u = cd
		t = 11
		goto a
	}
	goto bD
bE:
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(az)+16)))
	if gk&8192 != 0 {
		goto e0
	}
e1:
	dX = base.B2i32(y == 0)
	gl = gk
	goto bF
e0:
	qq = gk&40959 | 16384
	*(*uint16)(unsafe.Add(a, uint32(az)+16)) = uint16(qq)
	goto e1
bG:
	if dX != 0 {
		kl = dX
		gv = gl
		gw = dR
		gx = dS
		goto bP
	}
	qs = *(*int32)(unsafe.Add(a, uint32(y)+36))
	qt = *(*int32)(unsafe.Add(a, uint32(y)))
	cu = qt
	cv = qs
	goto bH
bI:
	dY = 0
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+83)))
	ka = base.B2i32(j9 == dY)
	if j9 == dY {
		kk = ka
		gu = dY
		goto bM
	}
	gm = dY
	gn = ka
	goto bJ
bK:
	gp = 0
	qw = m.G1
	if qw == 2 {
		goto e2
	}
	P = cu
	dZ = cv
e3:
	qD = m.G1
	if qD == 2 {
		goto e4
	}
	kc = gp
e5:
	qK = m.G1
	if qK == 0 {
		goto e6
	}
	d0 = gp
	kd = gp
e7:
	qM = m.G1
	if qM == 0 {
		goto e8
	}
	gs = dZ
e9:
	qQ = m.G1
	kg = 0
	if base.B2i32(qQ == kg)|base.B2i32(kc == kg) != 0 {
		goto fa
	}
fb:
	qS = m.G1
	if qS == 0 {
		goto fc
	}
	kh = gs
fd:
	qT = m.G1
	if qT == 0 {
		goto fe
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	q4 = m.G1
	if q4 == 1 {
		e = d
		f = x
		g = y
		h = az
		i = a0
		j = A
		k = cu
		l = c
		n = bu
		o = gm
		p = cv
		q = bv
		r = z
		s = gn
		u = cd
		t = 12
		goto a
	}
	kj = gt
	goto bL
e2:
	qx = m.G2
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = qz - 8
	qA = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(qA)))
	qB = *(*int32)(unsafe.Add(a, uint32(kb)))
	qC = *(*int32)(unsafe.Add(a, uint32(kb)+4))
	P = qB
	dZ = qC
	goto e3
ff:
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = 0
	qX = m.G2
	qY = m.G2
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	*(*int32)(unsafe.Add(a, uint32(qX))) = qZ + 4
	q0 = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(q0)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = P
	*(*int32)(unsafe.Add(a, uint32(ki)+4)) = gs
	q1 = m.G2
	q2 = m.G2
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	*(*int32)(unsafe.Add(a, uint32(q1))) = q3 + 8
	gt = 0
	goto i
e4:
	qE = m.G2
	qF = m.G2
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	*(*int32)(unsafe.Add(a, uint32(qE))) = qG - 4
	qH = m.G2
	qI = *(*int32)(unsafe.Add(a, uint32(qH)))
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	kc = qJ
	goto e5
e6:
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(P)+83)))
	d0 = qL
	kd = base.B2i32(dZ == 3082)
	goto e7
e8:
	if kd|d0&255 == 0 {
		kh = dZ
		goto fd
	}
	qN = base.B2i32(d0&255 == 0)
	if d0&255 == 0 {
		gr = qN
		goto A
	}
	ke = *(*int32)(unsafe.Add(a, uint32(P)+220))
	if ke != 0 {
		gr = ke
		goto A
	}
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(P)+320)) = d1
	*(*uint8)(unsafe.Add(a, uint32(P)+83)) = uint8(d1)
	qO = *(*int32)(unsafe.Add(a, uint32(P)+328))
	kf = qO - 1
	*(*int32)(unsafe.Add(a, uint32(P)+328)) = kf
	if kf == d1 {
		goto fg
	}
	gq = d1
fh:
	*(*uint16)(unsafe.Add(a, uint32(P)+332)) = uint16(gq)
	gr = gq
A:
	*(*int32)(unsafe.Add(a, uint32(P)+64)) = 7
	gs = gr
	goto e9
fg:
	qP = int32(*(*uint16)(unsafe.Add(a, uint32(P)+334)))
	gq = qP
	goto fh
fa:
	m.StepsLeft = b - 1
	Fn1725(m, P, 7)
	a = m.M
	b = m.StepsLeft
	qR = m.G1
	if qR == 1 {
		goto ff
	}
	goto fb
fc:
	gt = 7
	goto i
fe:
	qU = *(*int32)(unsafe.Add(a, uint32(P)+72))
	gt = kh & qU
	goto i
bN:
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = gu
	goto bO
bQ:
	q7 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(bu+q7))) = az
	km = bu + 4
	kn = bv + 40
	d2 = a0 + 1
	ko = *(*int32)(unsafe.Add(a, uint32(d)+84))
	kp = base.B2i32(d2 < ko)
	if d2 < ko {
		j3 = az
		a0 = d2
		j4 = kp
		bu = km
		gg = gv
		dR = gw
		bv = kn
		dS = gx
		goto bx
	}
	kq = d2
	kr = kp
	ks = km
	kt = kn
	goto bR
bT:
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = y
	bw = y
	a1 = 0
	bx = gy
	by = gz
	bz = gA
	bA = gB
	bB = gC
	bC = gD
	bD = gE
	ce = cd
	goto e
bV:
	m.StepsLeft = b - 1
	ra = Fn1713(m, y)
	a = m.M
	b = m.StepsLeft
	rb = m.G1
	if rb == 1 {
		e = d
		f = x
		g = y
		h = gF
		i = gG
		j = A
		k = gH
		l = c
		n = gI
		o = gJ
		p = gK
		q = gL
		r = z
		s = gM
		u = iE
		t = 13
		goto a
	}
	kv = ra
	goto bW
bX:
	kw = rc
	goto bY
b1:
	re = *(*int32)(unsafe.Add(a, uint32(z)+24))
	gO = *(*int32)(unsafe.Add(a, uint32(re)+40))
	kz = 0
	kA = base.B2i32(gO == kz)
	if kA == kz {
		goto fi
	}
	kK = kA
	kL = gN
	kM = d3
	kN = d4
	kO = d5
	kP = gO
fj:
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	gU = kK
	gV = kL
	gW = kM
	gX = kN
	gY = kO
	gZ = kP
	goto b2
fi:
	d9 = d3
	ea = d4
	eb = d5
	cw = gO
fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	if A == 0 {
		goto fl
	}
	rf = base.B2i32(aA == 0)
	if aA == 0 {
		gR = rf
		gS = aA
		ec = d9
		ed = ea
		ee = eb
		goto j
	}
	cx = A
	cy = aA
fm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	kC = base.B2i32(gP != cz)
	if kC == 0 {
		goto fn
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+uint32(_consts[48]))))
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(gP)+uint32(_consts[48]))))
	rg = base.B2i32(gQ != kD)
	if gQ != kD {
		gR = cx
		gS = cy
		ec = rg
		ed = gQ
		ee = cz
		goto j
	}
fo:
	kE = 1
	cx = cx + kE
	cy = cy + kE
	goto fm
fp:
	kK = gR
	kL = gS
	kM = ec
	kN = ed
	kO = ee
	kP = gT
	goto fj
j:
	gT = *(*int32)(unsafe.Add(a, uint32(cw)+20))
	if gT != 0 {
		d9 = ec
		ea = ed
		eb = ee
		cw = gT
		goto fk
	}
	goto fp
B:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = cw
	ao = d
	cM = x
	hx = kF
	ez = kG
	hy = kH
	hz = A
	eA = kI
	eB = kJ
	eC = d6
	eD = d7
	bM = cw
	eE = z
	eF = d8
	fI = fH
	goto r
fl:
	kB = base.B2i32(aA == 0)
	if aA == 0 {
		kF = kB
		kG = aA
		kH = d9
		kI = ea
		kJ = eb
		goto B
	}
	gR = kB
	gS = aA
	ec = d9
	ed = ea
	ee = eb
	goto j
fn:
	if cz != 0 {
		goto fo
	}
	kF = cx
	kG = cy
	kH = gP
	kI = kC
	kJ = cz
	goto B
b3:
	m.StepsLeft = b - 1
	ri = Fn1682(m, 16816058, c)
	a = m.M
	b = m.StepsLeft
	rj = m.G1
	if rj == 1 {
		e = d
		f = x
		g = gU
		h = gV
		i = gW
		j = A
		k = gX
		l = c
		n = gY
		o = d6
		p = d7
		q = gZ
		r = z
		s = d8
		u = fH
		t = 14
		goto a
	}
	g0 = ri
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = g0
	kQ = 1
	goto b6
b7:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 0
	J = g1
	K = c
	goto b
b9:
	g2 = 0
	rn = *(*int32)(unsafe.Add(a, uint32(Z)))
	ro = int32(*(*uint16)(unsafe.Add(a, uint32(rn)+16)))
	k2 = 1025
	if ro&k2 == k2 {
		J = g2
		K = c
		goto b
	}
	rp = *(*int32)(unsafe.Add(a, uint32(E)+36))
	if rp == 1 {
		J = g2
		K = c
		goto b
	}
	k3 = an + 8
	*(*int32)(unsafe.Add(a, uint32(E)+164)) = k3
	g3 = g2
	eg = k3
	goto ca
cb:
	k4 = 1
	m.StepsLeft = b - 1
	rr = Fn2816(m, d, k4)
	a = m.M
	b = m.StepsLeft
	rs = m.G1
	if rs == k4 {
		e = d
		f = Z
		g = Q
		h = g3
		i = E
		j = eg
		k = ef
		l = c
		n = aB
		o = aC
		p = aD
		q = aE
		r = an
		s = aF
		u = aP
		t = 15
		goto a
	}
	cA = rr
	goto cc
cd:
	if cA != 0 {
		ht = d
		hu = Q
		ey = cA
		hv = eg
		hw = ef
		goto q
	}
	ru = *(*int32)(unsafe.Add(a, uint32(d)+48))
	eh = ru
	aG = Q + 1
	goto ce
cf:
	rw = m.G1
	if rw == 2 {
		goto fq
	}
	ac = eh
	bE = aG
	g4 = B
	k5 = B
	k6 = B
fr:
	rG = m.G1
	if rG == 2 {
		goto fs
	}
	g5 = B
ft:
	rN = m.G1
	if rN == 0 {
		goto fu
	}
	ei = k5
	ej = k6
fv:
	rO = m.G1
	if rO == 0 {
		goto fw
	}
	ek = bE
	g6 = g4
	g7 = ei
fx:
	rQ = m.G1
	lc = 0
	if base.B2i32(rQ == lc)|base.B2i32(g5 == lc) != 0 {
		goto fy
	}
fz:
	g8 = ek
	g9 = g6
	ha = g7
	bF = ej
C:
	rS = m.G1
	if rS == 0 {
		goto fA
	}
	hb = g8
	lg = ha
fB:
	rU = m.G1
	if rU == 0 {
		goto fC
	}
	el = hb
	em = g9
fD:
	rX = m.G1
	if rX|em == 0 {
		goto fE
	}
	hd = lg
fF:
	rZ = m.G1
	if base.B2i32(rZ == 0)|base.B2i32(g5 == 1) != 0 {
		goto fG
	}
	lq = hd
fH:
	lr = lq
fI:
	sz = m.G1
	if sz == 0 {
		goto fJ
	}
D:
	sA = m.G1
	if sA == 0 {
		lx = bF
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	sK = m.G1
	if sK == 1 {
		e = d
		f = Z
		g = Q
		h = cA
		i = E
		j = eh
		k = aG
		l = c
		n = aB
		o = aC
		p = aD
		q = aE
		r = an
		s = aF
		u = aP
		t = 16
		goto a
	}
	aH = lx
	goto cg
fq:
	rx = m.G2
	ry = m.G2
	rz = *(*int32)(unsafe.Add(a, uint32(ry)))
	*(*int32)(unsafe.Add(a, uint32(rx))) = rz - 20
	rA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(rA)))
	rB = *(*int32)(unsafe.Add(a, uint32(cB)))
	rC = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	rD = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	rE = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	rF = *(*int32)(unsafe.Add(a, uint32(cB)+16))
	ac = rB
	bE = rC
	g4 = rF
	k5 = rD
	k6 = rE
	goto fr
F:
	sB = m.G2
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	*(*int32)(unsafe.Add(a, uint32(sC))) = lw
	sD = m.G2
	sE = m.G2
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	*(*int32)(unsafe.Add(a, uint32(sD))) = sF + 4
	sG = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(sG)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = ac
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = ls
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = lu
	*(*int32)(unsafe.Add(a, uint32(cD)+12)) = lv
	*(*int32)(unsafe.Add(a, uint32(cD)+16)) = lt
	sH = m.G2
	sI = m.G2
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	*(*int32)(unsafe.Add(a, uint32(sH))) = sJ + 20
	lx = 0
	goto E
fs:
	rH = m.G2
	rI = m.G2
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(rH))) = rJ - 4
	rK = m.G2
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	g5 = rM
	goto ft
fu:
	ei = base.B2i32(ac == 0)
	ej = 17928280
	goto fv
fw:
	if ei != 0 {
		g8 = bE
		g9 = g4
		ha = ei
		bF = ej
		goto C
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ac)+120))
	rP = base.B2i32(cC == 0)
	if cC == 0 {
		la = rP
		goto G
	}
	k7 = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+144)))
	k8 = base.B2i32(uint32(k7) <= uint32(bE))
	if uint32(k7) <= uint32(bE) {
		la = k8
		goto G
	}
	k9 = bE * 40
	g8 = k9
	g9 = k8
	ha = cC
	bF = cC + k9
	goto C
G:
	lb = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(lb)+64)) = 25
	ek = lb
	g6 = la
	g7 = cC
	goto fx
fy:
	m.StepsLeft = b - 1
	Fn1725(m, ek, 25)
	a = m.M
	b = m.StepsLeft
	rR = m.G1
	if rR == 1 {
		ls = ek
		lt = g6
		lu = g7
		lv = ej
		lw = 0
		goto F
	}
	goto fz
fA:
	ld = int32(*(*uint16)(unsafe.Add(a, uint32(bF)+16)))
	le = 0
	lf = base.B2i32(ld&8192 == le)
	if lf == le {
		goto fK
	}
fL:
	hb = base.B2i32(ac == 0)
	lg = lf
	goto fB
fK:
	rT = ld&40959 | 16384
	*(*uint16)(unsafe.Add(a, uint32(bF)+16)) = uint16(rT)
	goto fL
fC:
	if hb != 0 {
		goto D
	}
	rV = *(*int32)(unsafe.Add(a, uint32(ac)+36))
	rW = *(*int32)(unsafe.Add(a, uint32(ac)))
	el = rW
	em = rV
	goto fD
fE:
	hc = 0
	rY = int32(*(*uint8)(unsafe.Add(a, uint32(el)+83)))
	if rY == hc {
		lr = hc
		goto fI
	}
	hd = hc
	goto fF
fG:
	he = 0
	r0 = m.G1
	if r0 == 2 {
		goto fM
	}
	R = el
	en = em
fN:
	r7 = m.G1
	if r7 == 2 {
		goto fO
	}
	li = he
fP:
	se = m.G1
	if se == 0 {
		goto fQ
	}
	eo = he
	lj = he
fR:
	sg = m.G1
	if sg == 0 {
		goto fS
	}
	hh = en
fT:
	sk = m.G1
	lm = 0
	if base.B2i32(sk == lm)|base.B2i32(li == lm) != 0 {
		goto fU
	}
fV:
	sm = m.G1
	if sm == 0 {
		goto fW
	}
	ln = hh
fX:
	sn = m.G1
	if sn == 0 {
		goto fY
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	lp = 1
	sy = m.G1
	if sy == lp {
		ls = el
		lt = em
		lu = hd
		lv = bF
		lw = lp
		goto F
	}
	lq = hi
	goto fH
fM:
	r1 = m.G2
	r2 = m.G2
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	*(*int32)(unsafe.Add(a, uint32(r1))) = r3 - 8
	r4 = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(r4)))
	r5 = *(*int32)(unsafe.Add(a, uint32(lh)))
	r6 = *(*int32)(unsafe.Add(a, uint32(lh)+4))
	R = r5
	en = r6
	goto fN
fZ:
	sp = m.G2
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	*(*int32)(unsafe.Add(a, uint32(sq))) = 0
	sr = m.G2
	ss = m.G2
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	*(*int32)(unsafe.Add(a, uint32(sr))) = st + 4
	su = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(su)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = R
	*(*int32)(unsafe.Add(a, uint32(lo)+4)) = hh
	sv = m.G2
	sw = m.G2
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	*(*int32)(unsafe.Add(a, uint32(sv))) = sx + 8
	hi = 0
	goto k
fO:
	r8 = m.G2
	r9 = m.G2
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	*(*int32)(unsafe.Add(a, uint32(r8))) = sa - 4
	sb = m.G2
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	li = sd
	goto fP
fQ:
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(R)+83)))
	eo = sf
	lj = base.B2i32(en == 3082)
	goto fR
fS:
	if lj|eo&255 == 0 {
		ln = en
		goto fX
	}
	sh = base.B2i32(eo&255 == 0)
	if eo&255 == 0 {
		hg = sh
		goto H
	}
	lk = *(*int32)(unsafe.Add(a, uint32(R)+220))
	if lk != 0 {
		hg = lk
		goto H
	}
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(R)+320)) = ep
	*(*uint8)(unsafe.Add(a, uint32(R)+83)) = uint8(ep)
	si = *(*int32)(unsafe.Add(a, uint32(R)+328))
	ll = si - 1
	*(*int32)(unsafe.Add(a, uint32(R)+328)) = ll
	if ll == ep {
		goto f0
	}
	hf = ep
f1:
	*(*uint16)(unsafe.Add(a, uint32(R)+332)) = uint16(hf)
	hg = hf
H:
	*(*int32)(unsafe.Add(a, uint32(R)+64)) = 7
	hh = hg
	goto fT
f0:
	sj = int32(*(*uint16)(unsafe.Add(a, uint32(R)+334)))
	hf = sj
	goto f1
fU:
	m.StepsLeft = b - 1
	Fn1725(m, R, 7)
	a = m.M
	b = m.StepsLeft
	sl = m.G1
	if sl == 1 {
		goto fZ
	}
	goto fV
fW:
	hi = 7
	goto k
fY:
	so = *(*int32)(unsafe.Add(a, uint32(R)+72))
	hi = ln & so
	goto k
fJ:
	*(*int32)(unsafe.Add(a, uint32(ac)+36)) = lr
	goto D
ch:
	sM = *(*int32)(unsafe.Add(a, uint32(E)+64))
	eq = base.B2i32(sM == 0)
	goto ci
cj:
	if eq != 0 {
		cI = d
		cJ = Q
		bL = aH
		cK = eq
		cL = aG
		goto g
	}
	ly = *(*int32)(unsafe.Add(a, uint32(E)+36))
	lz = base.B2i32(ly != 2)
	if ly != 2 {
		cI = d
		cJ = Q
		bL = aH
		cK = lz
		cL = aG
		goto g
	}
	hj = lz
	goto ck
cl:
	cE = 0
	sP = m.G1
	if sP == 2 {
		goto f2
	}
	hk = E
	ad = aH
	lA = cE
	lB = cE
	hl = cE
	hm = cE
f3:
	s0 = m.G1
	if s0 == 2 {
		goto f4
	}
	hn = cE
f5:
	s7 = m.G1
	if s7 == 0 {
		goto f6
	}
	er = lA
	bH = lB
f7:
	s8 = m.G1
	if er != 0 {
		goto f8
	}
	lC = 1
f9:
	if lC == 0 {
		eu = bH
		goto l
	}
	s9 = m.G1
	lD = 0
	if base.B2i32(s9 == lD)|base.B2i32(hn == lD) != 0 {
		goto ga
	}
	es = hm
gb:
	tc = m.G1
	if tc == 0 {
		goto gc
	}
	ho = er
	cF = hl
gd:
	td = m.G1
	if td == 0 {
		goto ge
	}
	hp = ho
gf:
	th = m.G1
	if base.B2i32(th == 0)|base.B2i32(hn == 1) != 0 {
		goto gg
	}
	lH = hp
gh:
	et = lH
m:
	tk = m.G1
	if tk == 0 {
		goto gi
	}
	lJ = bH
gj:
	eu = lJ
l:
	tl = m.G1
	if tl == 0 {
		goto gk
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	tv = m.G1
	if tv == 1 {
		e = d
		f = Z
		g = Q
		h = aH
		i = E
		j = hj
		k = aG
		l = c
		n = aB
		o = aC
		p = aD
		q = aE
		r = an
		s = aF
		u = aP
		t = 17
		goto a
	}
	ev = lO
	goto cm
f2:
	sQ = m.G2
	sR = m.G2
	sS = *(*int32)(unsafe.Add(a, uint32(sR)))
	*(*int32)(unsafe.Add(a, uint32(sQ))) = sS - 24
	sT = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(sT)))
	sU = *(*int32)(unsafe.Add(a, uint32(bG)))
	sV = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	sW = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	sX = *(*int32)(unsafe.Add(a, uint32(bG)+16))
	sY = *(*int32)(unsafe.Add(a, uint32(bG)+20))
	sZ = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	hk = sU
	ad = sZ
	lA = sV
	lB = sW
	hl = sX
	hm = sY
	goto f3
J:
	tm = m.G2
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	*(*int32)(unsafe.Add(a, uint32(tn))) = lN
	to = m.G2
	tp = m.G2
	tq = *(*int32)(unsafe.Add(a, uint32(tp)))
	*(*int32)(unsafe.Add(a, uint32(to))) = tq + 4
	tr = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(tr)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = hk
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = lK
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = bH
	*(*int32)(unsafe.Add(a, uint32(bI)+16)) = lL
	*(*int32)(unsafe.Add(a, uint32(bI)+20)) = lM
	ts = m.G2
	tt = m.G2
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	*(*int32)(unsafe.Add(a, uint32(ts))) = tu + 24
	lO = 0
	goto I
f4:
	s1 = m.G2
	s2 = m.G2
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	*(*int32)(unsafe.Add(a, uint32(s1))) = s3 - 4
	s4 = m.G2
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	hn = s6
	goto f5
f6:
	vJ = int64(*(*uint16)(unsafe.Add(a, uint32(ad)+16)))
	er = base.B2i32(int64(1)<<(uint(vJ)%64)&281474976776193 == 0)
	bH = 0
	goto f7
f8:
	lC = s8
	goto f9
ga:
	m.StepsLeft = b - 1
	ta = Fn1783(m, ad)
	a = m.M
	b = m.StepsLeft
	tb = m.G1
	if tb == 1 {
		lK = er
		lL = hl
		lM = hm
		lN = 0
		goto J
	}
	es = ta
	goto gb
gc:
	lE = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+16)))
	ho = base.B2i32(lE&2 == 0)
	cF = lE
	goto gd
ge:
	if ho != 0 {
		goto gl
	}
	te = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+18)))
	if te == 1 {
		tf = *(*int32)(unsafe.Add(a, uint32(ad)+12))
		et = tf
		goto m
	}
gl:
	if cF&16 != 0 {
		goto gm
	}
	lG = cF & 1
	if lG != 0 {
		eu = bH
		goto l
	}
	hp = lG
	goto gf
gm:
	lF = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if cF&1024 == 0 {
		et = lF
		goto m
	}
	tg = *(*int32)(unsafe.Add(a, uint32(ad)))
	et = lF + tg
	goto m
gg:
	hq = 1
	m.StepsLeft = b - 1
	ti = Fn1787(m, ad, hq)
	a = m.M
	b = m.StepsLeft
	tj = m.G1
	if tj == hq {
		lK = hp
		lL = cF
		lM = es
		lN = hq
		goto J
	}
	lH = ti
	goto gh
gi:
	if et < 17 {
		eu = bH
		goto l
	}
	vK = *(*int64)(unsafe.Add(a, uint32(es)))
	lI = *(*int32)(unsafe.Add(a, uint32(hk)+4))
	vL = *(*int64)(unsafe.Add(a, uint32(lI)+56))
	vM = *(*int64)(unsafe.Add(a, uint32(es+8)))
	vN = *(*int64)(unsafe.Add(a, uint32(lI - -64)))
	lJ = base.B2i32(vK^vL|(vM^vN) == 0)
	goto gj
gk:
	lO = eu
	goto I
cn:
	tx = base.B2i32(ev == 0)
	if ev == 0 {
		cI = d
		cJ = Q
		bL = aH
		cK = tx
		cL = aG
		goto g
	}
	lP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = lP
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = lP
	ty = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cG = ty
	bJ = c + 32
	bK = c + 44
	goto co
cp:
	m.StepsLeft = b - 1
	tA = Fn2817(m, E, cG, Q, bJ, bK)
	a = m.M
	b = m.StepsLeft
	tB = m.G1
	if tB == 1 {
		e = cG
		f = Z
		g = Q
		h = aH
		i = E
		j = bJ
		k = bK
		l = c
		n = aB
		o = aC
		p = aD
		q = aE
		r = an
		s = aF
		u = aP
		t = 18
		goto a
	}
	cH = tA
	goto cq
cr:
	if cH != 0 {
		hr = cG
		hs = Q
		goto cv
	}
	tD = *(*int32)(unsafe.Add(a, uint32(c)+44))
	tE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ew = tE
	ex = tD
	goto cs
ct:
	lQ = 1
	m.StepsLeft = b - 1
	Fn1793(m, Z, ew, ex, lQ, -1)
	a = m.M
	b = m.StepsLeft
	tG = m.G1
	if tG == lQ {
		e = ew
		f = Z
		g = ex
		h = cH
		i = E
		j = bJ
		k = bK
		l = c
		n = aB
		o = aC
		p = aD
		q = aE
		r = an
		s = aF
		u = aP
		t = 19
		goto a
	}
	goto cu
cw:
	*(*int64)(unsafe.Add(a, uint32(E)+100)) = 0
	ht = hr
	hu = hs
	ey = cH
	hv = bJ
	hw = bK
	goto q
cx:
	m.StepsLeft = b - 1
	Fn1801(m, Z, bL)
	a = m.M
	b = m.StepsLeft
	tJ = m.G1
	if tJ == 1 {
		e = cI
		f = Z
		g = cJ
		h = bL
		i = E
		j = cK
		k = cL
		l = c
		n = aB
		o = aC
		p = aD
		q = aE
		r = an
		s = aF
		u = aP
		t = 20
		goto a
	}
	goto cy
cz:
	lR = bL
	goto cA
cB:
	*(*int32)(unsafe.Add(a, uint32(E)+164)) = 0
	J = ey
	K = c
	goto b
cC:
	*(*int32)(unsafe.Add(a, uint32(ao)+96)) = bM
	tN = *(*int32)(unsafe.Add(a, uint32(ao)+88))
	tO = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	tP = *(*int32)(unsafe.Add(a, uint32(ao)+84))
	eG = tP
	eH = tO
	eI = tN
	goto cD
cE:
	m.StepsLeft = b - 1
	m.T0[eH].(func(*base.Module, int32, int32, int32, int32, int32))(m, 17948836, ao, cM, eG, eI)
	a = m.M
	b = m.StepsLeft
	tR = m.G1
	if tR == 1 {
		e = ao
		f = cM
		g = eG
		h = ez
		i = eH
		j = eI
		k = eA
		l = c
		n = eB
		o = eC
		p = eD
		q = bM
		r = eE
		s = eF
		u = fI
		t = 21
		goto a
	}
	goto cF
cG:
	lS = 0
	*(*int32)(unsafe.Add(a, uint32(ao)+96)) = lS
	J = lS
	K = c
	goto b
cH:
	lT = hF
	goto cI
cK:
	if cN != 0 {
		bZ = ap
		b0 = aI
		b1 = hO
		be = cN
		b2 = eK
		b3 = eR
		b4 = eL
		bf = S
		b5 = eM
		b6 = aJ
		b7 = eN
		b8 = eO
		b9 = V
		ca = eP
		cb = eQ
		cg = fJ
		goto f
	}
	tW = base.B2i32(V <= 0)
	if V <= 0 {
		bZ = ap
		b0 = aI
		b1 = tW
		be = cN
		b2 = eK
		b3 = eR
		b4 = eL
		bf = S
		b5 = eM
		b6 = aJ
		b7 = eN
		b8 = eO
		b9 = V
		ca = eP
		cb = eQ
		cg = fJ
		goto f
	}
	tX = *(*int32)(unsafe.Add(a, uint32(S)+40))
	tY = *(*int32)(unsafe.Add(a, uint32(S)+36))
	lU = 0
	lV = tX
	lW = tY
	goto cL
cN:
	l4 = *(*int32)(unsafe.Add(a, uint32(ap)+52))
	t0 = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	l5 = *(*int32)(unsafe.Add(a, uint32(t0+aq<<2)))
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	t1 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	as = l5
	eS = l6
	bP = t1
	a2 = l4
	goto cO
cP:
	if bP != 0 {
		e4 = as
		e5 = eS
		e6 = W
		e7 = bP
		e8 = a2
		e9 = I
		fa = bN
		fb = bO
		fO = iG
		goto h
	}
	di = *(*int64)(unsafe.Add(a, uint32(eS)+24))
	t3 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	nk = *(*int64)(unsafe.Add(a, uint32(t3)+24))
	t4 = base.B2i32(di != nk)
	if di != nk {
		e4 = as
		e5 = t4
		e6 = W
		e7 = bP
		e8 = a2
		e9 = I
		fa = bN
		fb = bO
		fO = di
		goto h
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	t5 = base.B2i32(l7 <= 0)
	if l7 <= 0 {
		e4 = as
		e5 = t5
		e6 = W
		e7 = bP
		e8 = a2
		e9 = I
		fa = bN
		fb = bO
		fO = di
		goto h
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(as)+40))
	eT = l8
	eU = base.B2i32(l8 == 0)
	cf = di
	goto cQ
cR:
	if eU != 0 {
		hQ = as
		mc = eT
		md = eU
		me = a2
		mf = bN
		mg = bO
		goto cW
	}
	l9 = 24
	ma = S + l9
	mb = S + 28
	eV = mb
	cO = eT + l9
	eW = mb
	eX = ma
	cP = as + 20
	cQ = ma
	goto cS
cT:
	m.StepsLeft = b - 1
	t8 = Fn2814(m, cP, cf, cO, eV, cQ)
	a = m.M
	b = m.StepsLeft
	t9 = m.G1
	if t9 == 1 {
		e = ap
		f = aI
		g = aq
		h = eV
		i = cO
		j = W
		k = eW
		l = S
		n = eX
		o = I
		p = cP
		q = V
		r = ar
		s = cQ
		u = cf
		t = 22
		goto a
	}
	hP = t8
	goto cU
cX:
	mh = *(*int32)(unsafe.Add(a, uint32(hQ)+36))
	mi = 0
	mj = mh + 8
	mk = mh + 12
	goto cY
cZ:
	cR = *(*int32)(unsafe.Add(a, uint32(hR)))
	ud = base.B2i32(cR == 0)
	if cR == 0 {
		bR = bQ
		fc = ud
		cW = W
		cX = eY
		cY = cR
		cZ = I
		c0 = hS
		c1 = ar
		c2 = a3
		dj = cf
		goto u
	}
	ue = *(*int32)(unsafe.Add(a, uint32(eY)))
	mm = cR + ar
	aK = mm
	hT = base.B2i32(uint32(I) < uint32(mm))
	at = cR
	a4 = ue
	goto c0
c1:
	if hT == 0 {
		goto gn
	}
	if I != 0 {
		goto gp
	}
	mn = 64
gq:
	fK = base.I64_extend_i32_s(mn)
gr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(fK) < uint64(base.I64_extend_i32_u(aK)) {
		fK = fK << 1
		goto gr
	}
	ug = *(*int32)(unsafe.Add(a, _consts[50]))
	cS = ug
	aQ = fK
	goto c2
gn:
	cU = W
	e0 = I
	fL = cf
	goto db
gp:
	mn = I
	goto gq
c3:
	mo = uh
	goto c4
c5:
	ui = m.G1
	if base.B2i32(ui == 0)|base.B2i32(aJ == 23) != 0 {
		goto gs
	}
	eZ = cS
gt:
	ul = m.G1
	if eZ != 0 {
		goto gu
	}
	mp = 1
gv:
	if mp == 0 {
		e1 = eZ
		e2 = I
		fM = aQ
		goto s
	}
	hU = eZ
	goto c6
gs:
	m.StepsLeft = b - 1
	uj = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	uk = m.G1
	if uk == 1 {
		e = ap
		f = aI
		g = aq
		h = bQ
		i = aK
		j = W
		k = cS
		l = S
		n = at
		o = I
		p = a4
		q = V
		r = ar
		s = a3
		u = aQ
		t = 23
		goto a
	}
	eZ = uj
	goto gt
gu:
	mp = ul
	goto gv
c7:
	m.StepsLeft = b - 1
	un = Fn1665(m, W, aQ)
	a = m.M
	b = m.StepsLeft
	uo = m.G1
	if uo == 1 {
		e = ap
		f = aI
		g = aq
		h = bQ
		i = aK
		j = W
		k = hU
		l = S
		n = at
		o = I
		p = a4
		q = V
		r = ar
		s = a3
		u = aQ
		t = 24
		goto a
	}
	cT = un
	goto c8
c9:
	uq = base.B2i32(cT == 0)
	if cT == 0 {
		e1 = cT
		e2 = uq
		fM = aQ
		goto s
	}
	mq = base.I32_wrap_i64(aQ)
	goto da
dc:
	us = base.B2i32(at == 0)
	if at == 0 {
		hV = us
		cV = cU
		e3 = e0
		fN = fL
		goto t
	}
	mr = cU + ar
	base.MemoryCopy(m, mr, a4, at)
	hV = mr
	cV = cU
	e3 = e0
	fN = fL
	goto t
dd:
	fe = aq
	ff = 7
	fg = aK
	fh = W
	fi = e1
	fj = at
	fk = e2
	fl = a4
	c3 = ar
	fm = a3
	fP = fM
	goto v
de:
	bR = bQ
	fc = aK
	cW = cV
	cX = cV
	cY = at
	cZ = e3
	c0 = a4
	c1 = aK
	c2 = a3
	dj = fN
	goto u
df:
	ms = e4
	goto dg
dh:
	if bR != 0 {
		fe = aq
		ff = bR
		fg = fc
		fh = cW
		fi = cX
		fj = cY
		fk = cZ
		fl = c0
		c3 = c1
		fm = c2
		fP = dj
		goto v
	}
	fd = aq + 1
	mt = base.B2i32(fd < V)
	if fd < V {
		aq = fd
		lX = bR
		lY = mt
		W = cW
		lZ = cX
		l3 = cY
		I = cZ
		bN = c0
		ar = c1
		bO = c2
		iG = dj
		goto cM
	}
	mu = fd
	mv = mt
	goto di
dj:
	*(*int32)(unsafe.Add(a, uint32(S)+36)) = c3
	bZ = ap
	b0 = aI
	b1 = fe
	be = ff
	b2 = fg
	b3 = fh
	b4 = fi
	bf = S
	b5 = fj
	b6 = aJ
	b7 = fk
	b8 = fl
	b9 = V
	ca = c3
	cb = fm
	cg = fP
	goto f
dl:
	mz = 0
	fq = base.B2i32(X < 2)
	hZ = mz
	h0 = mz
	goto dm
dn:
	if fq != 0 {
		mM = fq
		h4 = hZ
		h5 = hW
		h6 = h0
		h7 = hX
		h8 = hY
		iJ = iH
		goto dy
	}
	mA = X - 1
	mB = 0
	goto do
dq:
	nm = 0
	h1 = *(*int32)(unsafe.Add(a, uint32(aL)+52))
	uB = *(*int32)(unsafe.Add(a, uint32(h1)+20))
	h2 = *(*int32)(unsafe.Add(a, uint32(c4+uB)))
	mG = *(*int32)(unsafe.Add(a, uint32(h2)))
	uC = *(*int32)(unsafe.Add(a, uint32(mG)+4))
	if uC != 0 {
		iI = nm
		goto K
	}
	vO = *(*int64)(unsafe.Add(a, uint32(mG)+24))
	uD = *(*int32)(unsafe.Add(a, uint32(h1)+8))
	vP = *(*int64)(unsafe.Add(a, uint32(uD)+24))
	if vO != vP {
		iI = nm
		goto K
	}
	vQ = int64(*(*int32)(unsafe.Add(a, uint32(h2)+8)))
	iI = vQ
K:
	c5 = T + 32
	c6 = T + 44
	fs = h1
	ft = h2
	dk = iI
	goto dr
ds:
	m.StepsLeft = b - 1
	Fn2815(m, c6, c5, dk)
	a = m.M
	b = m.StepsLeft
	uF = m.G1
	if uF == 1 {
		e = aL
		f = bS
		g = fr
		h = c4
		i = c5
		j = c6
		k = fn
		l = T
		n = fs
		o = fo
		p = fp
		q = X
		r = ft
		s = bU
		u = dk
		t = 25
		goto a
	}
	goto dt
du:
	mH = c4 + 4
	h3 = fr - 1
	if h3 != 0 {
		fr = h3
		c4 = mH
		mC = c5
		mD = c6
		mE = fs
		mF = ft
		nl = dk
		goto dp
	}
	mI = h3
	mJ = mH
	goto dv
dw:
	uI = *(*int32)(unsafe.Add(a, uint32(T)+44))
	uJ = *(*int32)(unsafe.Add(a, uint32(T)+32))
	mK = uI
	mL = uJ
	goto dx
dz:
	uL = base.B2i32(X <= 0)
	if X <= 0 {
		bZ = aL
		b0 = bS
		b1 = uL
		be = h4
		b2 = h5
		b3 = h6
		b4 = fn
		bf = T
		b5 = h7
		b6 = bT
		b7 = fo
		b8 = fp
		b9 = X
		ca = h8
		cb = bU
		cg = iJ
		goto f
	}
	uM = *(*int32)(unsafe.Add(a, uint32(T)+40))
	uN = *(*int32)(unsafe.Add(a, uint32(T)+36))
	mN = 0
	mO = uM
	mP = uN
	goto dA
dC:
	mU = *(*int32)(unsafe.Add(a, uint32(aL)+52))
	uP = *(*int32)(unsafe.Add(a, uint32(mU)+20))
	mV = *(*int32)(unsafe.Add(a, uint32(uP+bV<<2)))
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	uQ = *(*int32)(unsafe.Add(a, uint32(mW)+4))
	bW = mW
	c7 = mU
	bX = uQ
	a6 = mV
	goto dD
dE:
	if bX != 0 {
		a8 = a5
		bY = bW
		a9 = aa
		ba = U
		bb = c7
		aO = ab
		bc = bX
		bd = a6
		bi = iK
		goto c
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(bW)+24))
	uS = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	vR = *(*int64)(unsafe.Add(a, uint32(uS)+24))
	if fQ != vR {
		a8 = a5
		bY = bW
		a9 = aa
		ba = U
		bb = c7
		aO = ab
		bc = bX
		bd = a6
		bi = fQ
		goto c
	}
	fu = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if fu == 0 {
		a8 = a5
		bY = bW
		a9 = aa
		ba = U
		bb = fu
		aO = ab
		bc = bX
		bd = a6
		bi = fQ
		goto c
	}
	uT = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	mX = fu + ab
	aM = mX
	aN = fu
	fv = base.B2i32(uint32(mX) <= uint32(U))
	a7 = uT
	iL = fQ
	goto dF
dG:
	if fv != 0 {
		h9 = aa
		m3 = U
		m4 = fv
		nn = iL
		goto dR
	}
	if U != 0 {
		goto gw
	}
	mY = 64
gx:
	fR = base.I64_extend_i32_s(mY)
gy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(fR) < uint64(base.I64_extend_i32_u(aM)) {
		fR = fR << 1
		goto gy
	}
	uV = *(*int32)(unsafe.Add(a, _consts[50]))
	c8 = uV
	aR = fR
	goto dH
gw:
	mY = U
	goto gx
dI:
	mZ = uW
	goto dJ
dK:
	m.StepsLeft = b - 1
	uY = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	uZ = m.G1
	if uZ == 1 {
		e = aL
		f = bS
		g = bV
		h = a5
		i = aM
		j = aa
		k = U
		l = T
		n = aN
		o = ab
		p = c8
		q = X
		r = a7
		s = bU
		u = aR
		t = 26
		goto a
	}
	fw = uY
	goto dL
dM:
	m0 = base.B2i32(fw == 0)
	if fw == 0 {
		fx = m0
		goto w
	}
	a8 = 7
	bY = aM
	a9 = aa
	ba = U
	bb = aN
	aO = ab
	bc = m0
	bd = a7
	bi = aR
	goto c
dN:
	m.StepsLeft = b - 1
	u2 = Fn1665(m, aa, aR)
	a = m.M
	b = m.StepsLeft
	u3 = m.G1
	if u3 == 1 {
		e = aL
		f = bS
		g = bV
		h = a5
		i = aM
		j = aa
		k = U
		l = T
		n = aN
		o = ab
		p = fx
		q = X
		r = a7
		s = bU
		u = aR
		t = 27
		goto a
	}
	c9 = u2
	goto dO
dP:
	if c9 != 0 {
		m1 = c9
		m2 = base.I32_wrap_i64(aR)
		goto dQ
	}
	a8 = 7
	bY = aM
	a9 = aa
	ba = U
	bb = aN
	aO = ab
	bc = c9
	bd = a7
	bi = aR
	goto c
dS:
	m5 = 0
	m6 = base.B2i32(aN == m5)
	if m6 == m5 {
		goto gz
	}
gA:
	m7 = aM
	m8 = m6
	goto dT
gz:
	base.MemoryCopy(m, h9+ab, a7, aN)
	goto gA
dU:
	fy = bV + 1
	m9 = base.B2i32(X != fy)
	if X != fy {
		bV = fy
		a5 = a8
		mQ = m9
		aa = a9
		U = ba
		mR = bb
		ab = aO
		mS = bc
		mT = bd
		iK = bi
		goto dB
	}
	na = fy
	nb = m9
	goto dV
dW:
	*(*int32)(unsafe.Add(a, uint32(T)+36)) = aO
	goto dX
dY:
	if be != 0 {
		ne = bZ
		il = b0
		im = b1
		da = be
		in = b2
		cc = b3
		io = b4
		db = bf
		ip = b5
		iq = b6
		ir = b7
		is = b8
		it = b9
		iu = ca
		iv = cb
		iN = cg
		goto d5
	}
	u9 = *(*int32)(unsafe.Add(a, uint32(bf)+36))
	nc = u9
	goto dZ
d1:
	fD = nd
	goto d2
d3:
	m.StepsLeft = b - 1
	Fn1793(m, fz, fB, fA, 0, 1138)
	a = m.M
	b = m.StepsLeft
	vc = m.G1
	if vc == 1 {
		e = ia
		f = fz
		g = fA
		h = fD
		i = ib
		j = fB
		k = ic
		l = fC
		n = id
		o = ig
		p = ih
		q = ii
		r = ij
		s = ik
		u = iM
		t = 28
		goto a
	}
	goto d4
d6:
	if cc == 0 {
		J = da
		K = db
		goto b
	}
	vf = *(*int32)(unsafe.Add(a, _consts[43]))
	fE = base.B2i32(vf == 0)
	goto d7
d8:
	if fE != 0 {
		nh = fE
		goto ee
	}
	vh = *(*int32)(unsafe.Add(a, _consts[41]))
	fF = vh
	goto d9
ea:
	m.StepsLeft = b - 1
	vj = m.T0[fF].(func(*base.Module, int32) int32)(m, cc)
	a = m.M
	b = m.StepsLeft
	vk = m.G1
	if vk == 1 {
		e = fF
		f = il
		g = im
		h = da
		i = in
		j = cc
		k = io
		l = db
		n = ip
		o = ir
		p = is
		q = it
		r = iu
		s = iv
		u = iN
		t = 29
		goto a
	}
	iw = vj
	goto eb
ec:
	vm = 18705640
	vn = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = vn - iw
	vo = 18705676
	vp = *(*int32)(unsafe.Add(a, _consts[45]))
	nf = vp - 1
	*(*int32)(unsafe.Add(a, _consts[45])) = nf
	ng = nf
	goto ed
ef:
	vr = *(*int32)(unsafe.Add(a, _consts[46]))
	ix = vr
	goto eg
eh:
	m.StepsLeft = b - 1
	m.T0[ix].(func(*base.Module, int32))(m, cc)
	a = m.M
	b = m.StepsLeft
	vt = m.G1
	if vt == 1 {
		e = ix
		f = il
		g = im
		h = da
		i = in
		j = cc
		k = io
		l = db
		n = ip
		o = ir
		p = is
		q = it
		r = iu
		s = iv
		u = iN
		t = 30
		goto a
	}
	goto ei
ej:
	m.G0 = K + 48
	m.StepsLeft = b
	return J
}
func Fn4536(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ib, ic, id, ie, ig, i, ih, ii, ij, ik, il, im, in, io, ip int32
	var iq, ir, is, it, iu, iv, Z, f, ei, ej, aa, ab, ay, ac, az, aA int32
	var ek, aB, aC, aD, aE, iw, ix, iy, iz, iA, iB, iC, k, iD, iE, iF int32
	var iG, el, em, iH, iI, en, bk, bl, aF, iJ, eo, iK, iL, iM, bm, ep int32
	var iN, bn, eq, er, bo, aG, es, et, iO, iP, iQ, bp, bq, eu, ev, ew int32
	var iR, ex, iS, iT, ey, ez, eA, br, bs, U, bt, ad, bu, bv, eB, bw int32
	var iU, bx, l, by, iV, bz, eC, bA, eD, eE, iW, eF, eG, eH, iX, eI int32
	var aH, eJ, iY, eK, eL, eM, iZ, ae, bB, aI, eN, eO, i0, af, V, eP int32
	var eQ, bC, eR, i1, bD, bE, bF, bG, bH, ag, eS, eT, i2, i3, eU, eV int32
	var eW, eX, eY, eZ, e0, bI, i4, e1, h, c, bJ, bK, bL, bM, bN, bO int32
	var ah, ai, n, bP, bQ, aJ, aj, i5, e2, i6, i7, e3, bR, bS, bT, ak int32
	var e4, bU, e5, bV, e6, bW, bX, bY, al, e7, bZ, e8, b0, e9, b1, b2 int32
	var b3, am, fa, b4, fb, b5, fc, b6, b7, b8, an, fd, b9, fe, ca, ff int32
	var cb, cc, cd, ao, fg, ce, fh, cf, fi, cg, fj, fk, ch, fl, ci, fm int32
	var fn, cj, fo, ck, fp, fq, cl, fr, cm, fs, ft, cn, fu, co, fv, fw int32
	var cp, fx, cq, fy, fz, cr, aK, fA, fB, aL, cs, ct, i8, i9, fC, ja int32
	var cu, fD, cv, fE, fF, fG, p, aM, fH, fI, fJ, jb, aN, fK, fL, fM int32
	var jc, jd, fN, je, jf, fO, fP, fQ, fR, jg, cw, fS, o, q, v, fT int32
	var aO, fU, fV, fW, fX, fY, cx, fZ, cy, f0, cz, f1, f2, f3, jh, ji int32
	var f4, f5, jj, jk, f6, f7, jl, jm, f8, f9, jn, jo, ga, gb, jp, jq int32
	var gc, gd, jr, js, cA, ge, gf, gg, cB, W, X, aP, ap, aq, r, s int32
	var jt, aQ, gh, gi, gj, cC, t, u, w, x, ju, aR, y, aS, gk, gl int32
	var jv, Y, jw, gm, gn, cD, cE, cF, cG, gp, cH, jx, cI, jy, aT, cJ int32
	var cK, gq, gr, jz, jA, gs, gt, jB, jC, ar, cL, cM, z, aU, gu, cN int32
	var cO, cP, jD, cQ, jE, aV, cR, as, at, aW, cS, aX, jF, au, av, aY int32
	var A, cT, gv, B, jG, gw, gx, aZ, cU, gy, a0, gz, aw, gA, gB, a1 int32
	var gC, gD, a2, cV, jH, gE, jI, jJ, cW, a3, a4, a5, cX, gF, cY, cZ int32
	var c0, c1, c2, a6, jK, gG, jL, jM, jN, jO, jP, gH, jQ, jR, c3, gI int32
	var jS, jT, jU, jV, jW, jX, jY, gJ, jZ, j0, a7, j1, c4, c5, j2, gK int32
	var j3, j4, j5, j6, j7, j8, j9, ka, gL, kb, kc, kd, ke, kf, c6, a8 int32
	var c7, c8, c9, da, kg, gM, kh, ki, kj, kk, kl, gN, km, kn, db, gO int32
	var ko, kp, kq, kr, ks, kt, ku, gP, kv, kw, a9, kx, dc, dd, ky, gQ int32
	var kz, kA, kB, kC, kD, kE, kF, kG, gR, kH, kI, kJ, kK, kL, de, df int32
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, kM, kN int32
	var kO, du, dv, dw, dx, dy, dz, ba, dA, dB, dC, dD, dE, dF, dG, dH int32
	var dI, kP, gS, kQ, kR, kS, kT, kU, gT, kV, kW, dJ, gU, kX, kY, kZ int32
	var k0, k1, k2, k3, gV, k4, k5, bb, k6, dK, dL, k7, gW, k8, k9, la int32
	var lb, lc, ld, le, lf, gX, lg, lh, li, lj, lk, gY, dM, gZ, g0, g1 int32
	var g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, ll, lm, hd, e, d int32
	var bc, dN, dO, dP, dQ, dR, dS, dT, dU, bd, be, bf, dV, dW, ln, he int32
	var hf, lo, lp, hg, hh, lq, lr, hi, dX, hj, hk, C, dY, hl, ls, lt int32
	var lu, hm, lv, lw, lx, ly, lz, bg, lA, lB, lC, lD, dZ, d0, d1, hn int32
	var lE, lF, lG, lH, lI, lJ, lK, ho, lL, lM, ax, d2, d3, lN, hp, d4 int32
	var lO, lP, lQ, lR, lS, lT, lU, lV, lW, bh, lX, lY, lZ, l2, l3, l4 int32
	var l5, l6, hq, d5, d6, hr, d7, d8, d9, hs, l7, l8, ea, l9, ma, ht int32
	var eb, mb, hu, mc, md, hv, hw, hx, hy, me, hz, ec, mf, bi, mg, hA int32
	var bj, hB, mh, hC, mi, mj, mk, ml, ed, hD, mm, hE, hF, hG, hH, hI int32
	var mn, mo, ee, mp, mq, hJ, ef, mr, hK, ms, mt, hL, hM, hN, hO, mu int32
	var hP, hQ, mv, mw, hR, hS, mx, my, hT, hU, mz, mA, hV, hW, mB, mC int32
	var hX, mD, hY, hZ, mE, h0, mF, mG, mH, mI, mJ, mK, mL, h1, eg, h2 int32
	var h3, eh, h4, mM, h5, mN, mO, mP, mQ, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, mR, mS, mT, mU, mV, mW, j int32
	var mX, mY, mZ int32
	var m0, h6, h7, h8, h9, ia, m1, m2, m3, m4, m5, m6, m7, m8, m9, na int64
	_, _, _, _, _, _, _, _, _, _, _, _ = iE, iH, jy, jz, lO, l9, mp, mG, mH, mI, mJ, mK
	g = 0
	ib = m.G1
	if ib == 2 {
		goto o
	}
	Z = l0
	f = l1
	ei = g
	ej = g
	aa = g
	ab = g
	ay = g
	ac = g
	az = g
	aA = g
	ek = g
	aB = g
	aC = g
	aD = g
	aE = g
p:
	iw = m.G1
	if iw == 2 {
		goto q
	}
	k = g
r:
	iD = m.G1
	if iD == 0 {
		goto s
	}
	bk = ei
	bl = ej
	aF = ek
t:
	iJ = m.G1
	eo = 0
	if base.B2i32(iJ == eo)|base.B2i32(k == eo) != 0 {
		goto u
	}
v:
	iL = m.G1
	if iL == 0 {
		goto w
	}
	h = Z
	c = f
	bJ = bk
	bK = bl
	bL = aa
	bM = ab
	bN = ay
	bO = ac
	ah = az
	ai = aA
	n = aF
	bP = aB
	bQ = aC
	aJ = aD
	aj = aE
x:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(k == 1) != 0 {
		goto y
	}
z:
	i7 = m.G1
	if i7 == 0 {
		goto A
	}
	cB = bJ
	W = bK
	X = bL
	aP = bM
	ap = bN
	aq = bO
	r = bP
	s = bQ
B:
	jt = m.G1
	if jt == 0 {
		goto C
	}
	gi = cB
	gj = W
	cC = aP
	t = ah
	u = ai
	w = aJ
	x = aj
D:
	ju = m.G1
	if ju == 0 {
		goto E
	}
	cY = gi
	cZ = gj
	c0 = X
	c1 = cC
	c2 = ap
	a6 = aq
F:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(k == 2) != 0 {
		goto G
	}
H:
	kf = m.G1
	if kf == 0 {
		goto I
	}
	c6 = cY
	a8 = cZ
	c7 = c0
	c8 = c1
	c9 = c2
	da = a6
J:
	kg = m.G1
	if base.B2i32(kg == 0)|base.B2i32(k == 3) != 0 {
		goto K
	}
L:
	kL = m.G1
	if kL == 0 {
		goto M
	}
	de = h
	df = c
	dg = c6
	dh = a8
	di = c7
	dj = c8
	dk = c9
	dl = da
	dm = k
	dn = t
	do = u
	dp = n
	dq = r
	dr = s
	ds = w
	dt = x
N:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(dm == 4) != 0 {
		goto O
	}
P:
	kO = m.G1
	if kO == 0 {
		goto Q
	}
	du = de
	dv = df
	dw = dg
	dx = dh
	dy = di
	dz = dj
	ba = dk
	dA = dl
	dB = dm
	dC = dn
	dD = do
	dE = dp
	dF = dq
	dG = dr
	dH = ds
	dI = dt
R:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(dB == 5) != 0 {
		goto S
	}
T:
	lk = m.G1
	if lk == 0 {
		goto U
	}
	gY = du
	dM = dv
	gZ = dw
	g0 = dx
	g1 = dy
	g2 = dz
	g3 = ba
	g4 = dA
	g5 = dB
	g6 = dC
	g7 = dD
	g8 = dE
	g9 = dF
	ha = dG
	hb = dH
	hc = dI
V:
	ll = m.G1
	if ll == 0 {
		goto W
	}
	hd = gZ
X:
	e = gY
	d = dM
	bc = hd
	dN = g0
	dO = g1
	dP = g2
	dQ = g3
	dR = g4
	dS = g5
	dT = g6
	dU = g7
	bd = g8
	be = g9
	bf = ha
	dV = hb
	dW = hc
i:
	ln = m.G1
	if ln == 0 {
		goto Y
	}
	C = bc
	dY = dN
	hl = dO
Z:
	ls = m.G1
	if ls == 0 {
		goto aa
	}
ab:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(dS == 6) != 0 {
		goto ac
	}
ad:
	l3 = m.G1
	if l3 == 0 {
		goto ae
	}
c:
	l6 = m.G1
	if l6 == 0 {
		goto af
	}
ag:
	m.StepsLeft = b
	return
o:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 60
	ig = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ig)))
	ih = *(*int32)(unsafe.Add(a, uint32(i)))
	ii = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ij = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ik = *(*int32)(unsafe.Add(a, uint32(i)+16))
	il = *(*int32)(unsafe.Add(a, uint32(i)+20))
	im = *(*int32)(unsafe.Add(a, uint32(i)+24))
	in = *(*int32)(unsafe.Add(a, uint32(i)+28))
	io = *(*int32)(unsafe.Add(a, uint32(i)+32))
	ip = *(*int32)(unsafe.Add(a, uint32(i)+36))
	iq = *(*int32)(unsafe.Add(a, uint32(i)+40))
	ir = *(*int32)(unsafe.Add(a, uint32(i)+44))
	is = *(*int32)(unsafe.Add(a, uint32(i)+48))
	it = *(*int32)(unsafe.Add(a, uint32(i)+52))
	iu = *(*int32)(unsafe.Add(a, uint32(i)+56))
	iv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Z = ih
	f = iv
	ei = ii
	ej = ij
	aa = ik
	ab = il
	ay = im
	ac = in
	az = io
	aA = ip
	ek = iq
	aB = ir
	aC = is
	aD = it
	aE = iu
	goto p
a:
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = T
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV + 4
	mW = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = O
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = P
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = S
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ + 60
	m.StepsLeft = b
	return
q:
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 4
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	k = iC
	goto r
s:
	iE = 18726824
	iF = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	iG = 1
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(iG)
	el = f + 472
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(el))) = 0
	iH = 18726816
	iI = *(*int32)(unsafe.Add(a, _consts[52]))
	en = iI - em
	*(*int32)(unsafe.Add(a, _consts[52])) = en
	bk = en
	bl = em
	aF = iF
	goto t
u:
	m.StepsLeft = b - 1
	Fn4466(m, Z)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		D = Z
		E = f
		F = bk
		G = bl
		H = aa
		I = ab
		J = ay
		K = ac
		L = az
		N = aA
		O = aF
		P = aB
		Q = aC
		R = aD
		S = aE
		T = 0
		goto a
	}
	goto v
w:
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(f+1400))))
	if iM == 1 {
		goto ah
	}
	eX = aa
	eY = ab
	eZ = ay
	e0 = ac
ai:
	bI = f + 16
	i4 = int32(*(*uint16)(unsafe.Add(a, uint32(bI))))
	e1 = i4 | 8192
	*(*uint16)(unsafe.Add(a, uint32(bI))) = uint16(e1)
	h = Z
	c = f
	bJ = bI
	bK = e1
	bL = eX
	bM = eY
	bN = eZ
	bO = e0
	ah = az
	ai = aA
	n = aF
	bP = aB
	bQ = aC
	aJ = aD
	aj = aE
	goto x
ah:
	bm = f + 480
	ep = *(*int32)(unsafe.Add(a, uint32(bm)))
	if ep != 0 {
		goto aj
	}
	eu = aa
	ev = ab
ak:
	ew = *(*int32)(unsafe.Add(a, uint32(f+1328)))
	if ew != 0 {
		goto al
	}
am:
	iR = 0
	*(*uint8)(unsafe.Add(a, uint32(f+1400))) = uint8(iR)
	ex = f + 16
	iS = int32(*(*uint16)(unsafe.Add(a, uint32(ex))))
	iT = iS & 65532
	*(*uint16)(unsafe.Add(a, uint32(ex))) = uint16(iT)
	ey = eu
	ez = ev
	eA = bm
	br = ac
	bs = g
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = bs*88 + f + 80
	bt = *(*int32)(unsafe.Add(a, uint32(U)))
	if bt != U {
		goto ao
	}
	bD = ey
	bE = bt
	bF = ez
	bG = eA
	bH = br
ap:
	if bE != U {
		goto aq
	}
ar:
	eV = bs + 1
	if eV != 5 {
		ey = bD
		ez = bF
		eA = bG
		br = bH
		bs = eV
		goto an
	}
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(f+792))) = eW
	*(*int64)(unsafe.Add(a, uint32(f+800))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+504))) = eW
	eX = bD
	eY = bF
	eZ = bG
	e0 = bH
	goto ai
aj:
	iN = *(*int32)(unsafe.Add(a, uint32(f+488)))
	bn = f + 484
	eq = f + 496
	er = f + 492
	bo = iN
	aG = ep
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bo == 1 {
		goto at
	}
	bp = aG
	bq = bo - 1
au:
	if bp != 0 {
		bo = bq
		aG = bp
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(f+488))) = bq
	eu = bn
	ev = er
	goto ak
at:
	es = aG + 2000
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	iO = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(es))) = iO
	*(*int32)(unsafe.Add(a, uint32(bn))) = aG
	*(*int32)(unsafe.Add(a, uint32(bm))) = et
	iP = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = iP + 1
	iQ = *(*int32)(unsafe.Add(a, uint32(er)))
	bp = et
	bq = iQ
	goto au
al:
	*(*int32)(unsafe.Add(a, uint32(ew))) = 0
	goto am
ao:
	ad = bt
	bu = br
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ad-48)))
	eB = ad - 36
	bw = int32(*(*int16)(unsafe.Add(a, uint32(eB))))
	iU = int32(*(*uint16)(unsafe.Add(a, uint32(ad-34))))
	bx = bv + bw*iU
	if uint32(bv) < uint32(bx) {
		goto aw
	}
	eQ = eB
	bC = bu
ax:
	eR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if U != eR {
		ad = eR
		bu = bC
		goto av
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(U)))
	bD = eQ
	bE = i1
	bF = bx
	bG = bw
	bH = bC
	goto ap
aw:
	l = bv
	by = bu
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iV = *(*int32)(unsafe.Add(a, uint32(l)))
	bz = iV & 31
	eC = base.B2i32(bz == 0)
	if bz == 0 {
		af = eC
		V = by
		goto b
	}
	if bz == 29 {
		af = eC
		V = by
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l&-65536)))
	eD = bA + 2108
	m0 = *(*int64)(unsafe.Add(a, uint32(bA+8)))
	eE = 4
	iW = *(*int32)(unsafe.Add(a, uint32(bA+eE)))
	eF = base.I32_wrap_i64(int64(uint64(m0*base.I64_extend_i32_u(l-iW)) >> 48))
	eG = int32(uint32(eF) >> 2)
	eH = eD + eG&16376
	iX = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = base.I32_rotl(int32(-2), eF)
	aH = iX & eI
	*(*int32)(unsafe.Add(a, uint32(eH))) = aH
	eJ = eD + (eG|eE)&16380
	iY = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = iY & eI
	eK = *(*int32)(unsafe.Add(a, uint32(l)))
	eL = 0
	eM = base.B2i32(eK&256 == eL)
	if eM == eL {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eK & -289
	af = eM
	V = aH
b:
	eP = l + bw
	if uint32(eP) < uint32(bx) {
		l = eP
		by = V
		goto ay
	}
	eQ = af
	bC = V
	goto ax
az:
	iZ = *(*int32)(unsafe.Add(a, uint32(l)))
	ae = iZ
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = ae & -33
	if bB == ae {
		af = bB
		V = aH
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	eN = base.B2i32(aI == ae)
	if aI == ae {
		goto aB
	}
	eO = aI
aC:
	*(*int32)(unsafe.Add(a, uint32(l))) = eO
	i0 = base.B2i32(eN == 0)
	if eN == 0 {
		ae = aI
		goto aA
	}
	af = i0
	V = aH
	goto b
aB:
	eO = bB
	goto aC
aq:
	ag = bE
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = 0
	base.MemoryFill(m, ag+1800, eS, int32(256))
	base.MemoryFill(m, ag+264, eS, int32(1024))
	eT = ag - 24
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	i3 = i2 & 249
	*(*uint8)(unsafe.Add(a, uint32(eT))) = uint8(i3)
	eU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if U != eU {
		ag = eU
		goto aD
	}
	goto ar
y:
	m.StepsLeft = b - 1
	Fn4466(m, c)
	a = m.M
	b = m.StepsLeft
	e2 = 1
	i6 = m.G1
	if i6 == e2 {
		D = h
		E = c
		F = bJ
		G = bK
		H = bL
		I = bM
		J = bN
		K = bO
		L = ah
		N = ai
		O = n
		P = bP
		Q = bQ
		R = aJ
		S = aj
		T = e2
		goto a
	}
	goto z
A:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(c+508))) = e3
	bR = c + 60
	bS = *(*int32)(unsafe.Add(a, uint32(c+72)))
	if bS == e3 {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c+68)))
	ak = *(*int32)(unsafe.Add(a, uint32(bR)))
	e4 = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	if uint32(ak) < uint32(e4) {
		goto aE
	}
	if bT == 0 {
		goto d
	}
	bU = bT
aF:
	e5 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if e5 != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU
d:
	h6 = 0
	*(*int64)(unsafe.Add(a, uint32(bR)+8)) = h6
	*(*int64)(unsafe.Add(a, uint32(bR))) = h6
	bW = c + 148
	bX = *(*int32)(unsafe.Add(a, uint32(c+160)))
	if bX == 0 {
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c+156)))
	al = *(*int32)(unsafe.Add(a, uint32(bW)))
	e7 = *(*int32)(unsafe.Add(a, uint32(c+152)))
	if uint32(e7) <= uint32(al) {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	*(*int32)(unsafe.Add(a, uint32(al+8))) = bY
	*(*int32)(unsafe.Add(a, uint32(al+4))) = e7
	bZ = al
aI:
	e8 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if e8 != 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ
e:
	h7 = 0
	*(*int64)(unsafe.Add(a, uint32(bW)+8)) = h7
	*(*int64)(unsafe.Add(a, uint32(bW))) = h7
	b1 = c + 236
	b2 = *(*int32)(unsafe.Add(a, uint32(c+248)))
	if b2 == 0 {
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c+244)))
	am = *(*int32)(unsafe.Add(a, uint32(b1)))
	fa = *(*int32)(unsafe.Add(a, uint32(c+240)))
	if uint32(fa) <= uint32(am) {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	*(*int32)(unsafe.Add(a, uint32(am+8))) = b3
	*(*int32)(unsafe.Add(a, uint32(am+4))) = fa
	b4 = am
aL:
	fb = *(*int32)(unsafe.Add(a, uint32(b2)))
	if fb != 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4
f:
	h8 = 0
	*(*int64)(unsafe.Add(a, uint32(b1)+8)) = h8
	*(*int64)(unsafe.Add(a, uint32(b1))) = h8
	b6 = c + 324
	b7 = *(*int32)(unsafe.Add(a, uint32(c+336)))
	if b7 == 0 {
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c+332)))
	an = *(*int32)(unsafe.Add(a, uint32(b6)))
	fd = *(*int32)(unsafe.Add(a, uint32(c+328)))
	if uint32(fd) <= uint32(an) {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	*(*int32)(unsafe.Add(a, uint32(an+8))) = b8
	*(*int32)(unsafe.Add(a, uint32(an+4))) = fd
	b9 = an
aO:
	fe = *(*int32)(unsafe.Add(a, uint32(b7)))
	if fe != 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9
g:
	h9 = 0
	*(*int64)(unsafe.Add(a, uint32(b6)+8)) = h9
	*(*int64)(unsafe.Add(a, uint32(b6))) = h9
	cb = c + 412
	cc = *(*int32)(unsafe.Add(a, uint32(c+424)))
	if cc == 0 {
		goto h
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c+420)))
	ao = *(*int32)(unsafe.Add(a, uint32(cb)))
	fg = *(*int32)(unsafe.Add(a, uint32(c+416)))
	if uint32(fg) <= uint32(ao) {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	*(*int32)(unsafe.Add(a, uint32(ao+8))) = cd
	*(*int32)(unsafe.Add(a, uint32(ao+4))) = fg
	ce = ao
aR:
	fh = *(*int32)(unsafe.Add(a, uint32(cc)))
	if fh != 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce
h:
	ia = 0
	*(*int64)(unsafe.Add(a, uint32(cb)+8)) = ia
	*(*int64)(unsafe.Add(a, uint32(cb))) = ia
	cg = *(*int32)(unsafe.Add(a, uint32(c+100)))
	if cg != 0 {
		goto aT
	}
aU:
	ci = *(*int32)(unsafe.Add(a, uint32(c+188)))
	if ci != 0 {
		goto aV
	}
aW:
	ck = *(*int32)(unsafe.Add(a, uint32(c+276)))
	if ck != 0 {
		goto aX
	}
aY:
	cm = *(*int32)(unsafe.Add(a, uint32(c+364)))
	if cm != 0 {
		goto aZ
	}
a0:
	co = *(*int32)(unsafe.Add(a, uint32(c+452)))
	if co != 0 {
		goto a1
	}
a2:
	cq = c + 24
	fy = c + 468
	fz = c + 464
	cr = g
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = cq + cr*88
	fA = aK + 52
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	if fB != 0 {
		goto a4
	}
a5:
	cv = aK + 56
	fE = *(*int32)(unsafe.Add(a, uint32(cv)))
	if fE != cv {
		goto a6
	}
a7:
	fO = cr + 1
	if fO != 5 {
		cr = fO
		goto a3
	}
	fP = h + 16
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(fP))))
	fR = fQ & 8
	if fR == 0 {
		goto a8
	}
a9:
	cw = 0
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = cw * 88
	o = h + 24 + fS
	q = fS + cq
	v = q + 56
	fT = *(*int32)(unsafe.Add(a, uint32(v)))
	if fT != v {
		goto bb
	}
bc:
	fV = 60
	fW = q + fV
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = o + 56
	fY = o + fV
	cx = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = v
	*(*int32)(unsafe.Add(a, uint32(fY))) = fX
	fZ = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(fZ+4))) = cx
	*(*int32)(unsafe.Add(a, uint32(cx))) = fZ
	*(*int32)(unsafe.Add(a, uint32(fW))) = v
	*(*int32)(unsafe.Add(a, uint32(v))) = v
	cy = q + 52
	f0 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if f0 != 0 {
		goto bd
	}
be:
	f2 = 80
	f3 = o + f2
	jh = *(*int32)(unsafe.Add(a, uint32(f3)))
	ji = *(*int32)(unsafe.Add(a, uint32(q+f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = jh + ji
	f4 = 84
	f5 = o + f4
	jj = *(*int32)(unsafe.Add(a, uint32(f5)))
	jk = *(*int32)(unsafe.Add(a, uint32(q+f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = jj + jk
	f6 = 4
	f7 = o + f6
	jl = *(*int32)(unsafe.Add(a, uint32(f7)))
	jm = *(*int32)(unsafe.Add(a, uint32(q+f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = jl + jm
	f8 = 16
	f9 = o + f8
	jn = *(*int32)(unsafe.Add(a, uint32(f9)))
	jo = *(*int32)(unsafe.Add(a, uint32(q+f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = jn + jo
	ga = 20
	gb = o + ga
	jp = *(*int32)(unsafe.Add(a, uint32(gb)))
	jq = *(*int32)(unsafe.Add(a, uint32(q+ga)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = jp + jq
	gc = 24
	gd = o + gc
	jr = *(*int32)(unsafe.Add(a, uint32(gd)))
	js = *(*int32)(unsafe.Add(a, uint32(q+gc)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = jr + js
	cA = cw + 1
	if cA != 5 {
		cw = cA
		goto ba
	}
	ge = c + 524
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = 0
	cB = gg
	W = gf
	X = base.B2i32(gf == gg)
	aP = cy
	ap = cA
	aq = cq
	r = fR
	s = ge
	goto B
aE:
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	*(*int32)(unsafe.Add(a, uint32(ak+8))) = bT
	*(*int32)(unsafe.Add(a, uint32(ak+4))) = e4
	bU = ak
	goto aF
aG:
	bV = e5
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bV+8)))
	if e6 != 0 {
		bV = e6
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bV+8))) = bU
	goto d
aH:
	if bY != 0 {
		bZ = bY
		goto aI
	}
	goto e
aJ:
	b0 = e8
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(b0+8)))
	if e9 != 0 {
		b0 = e9
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b0+8))) = bZ
	goto e
aK:
	if b3 != 0 {
		b4 = b3
		goto aL
	}
	goto f
aM:
	b5 = fb
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = *(*int32)(unsafe.Add(a, uint32(b5+8)))
	if fc != 0 {
		b5 = fc
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b5+8))) = b4
	goto f
aN:
	if b8 != 0 {
		b9 = b8
		goto aO
	}
	goto g
aP:
	ca = fe
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ca+8)))
	if ff != 0 {
		ca = ff
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(ca+8))) = b9
	goto g
aQ:
	if cd != 0 {
		ce = cd
		goto aR
	}
	goto h
aS:
	cf = fh
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = *(*int32)(unsafe.Add(a, uint32(cf+8)))
	if fi != 0 {
		cf = fi
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(cf+8))) = ce
	goto h
aT:
	fj = c + 76
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	if fk != 0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = cg
bl:
	*(*int32)(unsafe.Add(a, uint32(c+100))) = 0
	goto aU
bk:
	ch = fk
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = *(*int32)(unsafe.Add(a, uint32(ch+40)))
	if fl != 0 {
		ch = fl
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ch+40))) = cg
	goto bl
aV:
	fm = c + 164
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	if fn != 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = ci
bo:
	*(*int32)(unsafe.Add(a, uint32(c+188))) = 0
	goto aW
bn:
	cj = fn
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = *(*int32)(unsafe.Add(a, uint32(cj+40)))
	if fo != 0 {
		cj = fo
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(cj+40))) = ci
	goto bo
aX:
	fp = c + 252
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	if fq != 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = ck
br:
	*(*int32)(unsafe.Add(a, uint32(c+276))) = 0
	goto aY
bq:
	cl = fq
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = *(*int32)(unsafe.Add(a, uint32(cl+40)))
	if fr != 0 {
		cl = fr
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(cl+40))) = ck
	goto br
aZ:
	fs = c + 340
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	if ft != 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(fs))) = cm
bu:
	*(*int32)(unsafe.Add(a, uint32(c+364))) = 0
	goto a0
bt:
	cn = ft
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fu = *(*int32)(unsafe.Add(a, uint32(cn+40)))
	if fu != 0 {
		cn = fu
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(cn+40))) = cm
	goto bu
a1:
	fv = c + 428
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	if fw != 0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = co
bx:
	*(*int32)(unsafe.Add(a, uint32(c+452))) = 0
	goto a2
bw:
	cp = fw
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = *(*int32)(unsafe.Add(a, uint32(cp+40)))
	if fx != 0 {
		cp = fx
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(cp+40))) = co
	goto bx
a4:
	aL = fB
	cs = fA
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = aL + 40
	i8 = int32(*(*uint16)(unsafe.Add(a, uint32(aL+18))))
	i9 = int32(*(*uint16)(unsafe.Add(a, uint32(aL+20))))
	if i8 == i9 {
		goto bA
	}
	ja = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = ja
	fD = ct
bB:
	if cu != 0 {
		aL = cu
		cs = fD
		goto bz
	}
	goto a5
bA:
	fC = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = fC
	cu = fC
	fD = cs
	goto bB
a6:
	fF = aK + 80
	fG = aK + 84
	p = fE
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	fH = p - 32
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(fH))))
	fJ = p - 34
	jb = int32(*(*uint16)(unsafe.Add(a, uint32(fJ))))
	if fI == jb {
		goto bD
	}
bE:
	if cv != aM {
		p = aM
		goto bC
	}
	goto a7
bD:
	aN = 0
	*(*uint16)(unsafe.Add(a, uint32(fJ))) = uint16(aN)
	*(*uint16)(unsafe.Add(a, uint32(fH))) = uint16(aN)
	*(*int32)(unsafe.Add(a, uint32(p-20))) = aN
	*(*uint16)(unsafe.Add(a, uint32(p-36))) = uint16(aN)
	fK = p - 52
	*(*int64)(unsafe.Add(a, uint32(fK))) = 0
	fL = 4
	fM = *(*int32)(unsafe.Add(a, uint32(p+fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = aM
	*(*int32)(unsafe.Add(a, uint32(aM+fL))) = fM
	jc = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fK
	*(*int32)(unsafe.Add(a, uint32(p-12))) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(fF)))
	fN = 1
	*(*int32)(unsafe.Add(a, uint32(fF))) = jd - fN
	je = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = je - fI
	jf = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = jf + fN
	goto bE
a8:
	jg = fQ | 8
	*(*uint16)(unsafe.Add(a, uint32(fP))) = uint16(jg)
	goto a9
bb:
	aO = fT
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aO-20))) = o
	*(*int32)(unsafe.Add(a, uint32(aO-16))) = h
	fU = *(*int32)(unsafe.Add(a, uint32(aO)))
	if v != fU {
		aO = fU
		goto bF
	}
	goto bc
bd:
	cz = o + 52
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if f1 != 0 {
		cz = f1 + 40
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = f0
	*(*int32)(unsafe.Add(a, uint32(cy))) = 0
	goto be
C:
	if X != 0 {
		e = h
		d = c
		bc = cB
		dN = W
		dO = X
		dP = aP
		dQ = ap
		dR = aq
		dS = k
		dT = ah
		dU = ai
		bd = n
		be = r
		bf = s
		dV = aJ
		dW = aj
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(W)))
	gh = base.B2i32(aQ == 0)
	if aQ == 0 {
		e = h
		d = c
		bc = W
		dN = gh
		dO = X
		dP = aP
		dQ = ap
		dR = aq
		dS = k
		dT = ah
		dU = ai
		bd = n
		be = r
		bf = s
		dV = aQ
		dW = aj
		goto i
	}
	gi = W
	gj = gh
	cC = 0
	t = h + 536
	u = h + 540
	w = aQ
	x = c + 524
	goto D
E:
	aR = X
	y = cC
	aS = ap
	gk = aq
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = y << 2
	jv = *(*int32)(unsafe.Add(a, uint32(x)))
	Y = *(*int32)(unsafe.Add(a, uint32(gl+jv+8)))
	jw = int32(*(*uint16)(unsafe.Add(a, uint32(Y+18))))
	if jw == 0 {
		goto bI
	}
	ar = *(*int32)(unsafe.Add(a, uint32(Y+44)))
	cL = 1
	cM = h + 524
	z = *(*int32)(unsafe.Add(a, uint32(cM)))
	if z == 0 {
		goto bJ
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if aU == 0 {
		goto bK
	}
	gu = z + 8
	cN = aU
	cO = 0
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = int32(uint32(cN+cO) >> 1)
	jD = *(*int32)(unsafe.Add(a, uint32(gu+cP<<2)))
	cQ = *(*int32)(unsafe.Add(a, uint32(jD+44)))
	jE = base.B2i32(uint32(cQ) < uint32(ar))
	if uint32(cQ) < uint32(ar) {
		goto bM
	}
	aV = cP
bN:
	if uint32(cQ) < uint32(ar) {
		goto bO
	}
	cR = cO
bP:
	if uint32(cR) < uint32(aV) {
		cN = aV
		cO = cR
		goto bL
	}
	as = aV
	at = jE
	aW = gu
bQ:
	cS = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if uint32(aU) < uint32(cS) {
		goto bR
	}
	if cS == 0 {
		au = as
		av = at
		aY = aW
		A = cL
		goto j
	}
	aX = cS << 1
	jF = base.B2i32(1073741824 <= uint32(aX))
	if 1073741824 <= uint32(aX) {
		goto bS
	}
	au = as
	av = at
	aY = aW
	A = aX
j:
	cT = A << 2
	gv = cT + 8
	if uint32(gv) < uint32(cT) {
		c6 = au
		a8 = cT
		c7 = av
		c8 = y
		c9 = aY
		da = A
		goto J
	}
	m.StepsLeft = b - 1
	B = Fn9836(m, z, gv)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		de = h
		df = c
		dg = au
		dh = B
		di = av
		dj = y
		dk = aY
		dl = A
		dm = k
		dn = t
		do = u
		dp = n
		dq = r
		dr = s
		ds = w
		dt = x
		goto N
	}
	if z != 0 {
		goto bT
	}
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = gw
	gx = gw
bU:
	*(*int32)(unsafe.Add(a, uint32(cM))) = B
	*(*int32)(unsafe.Add(a, uint32(B+4))) = A
	aZ = au
	cU = B
	gy = av
	a0 = A
	gz = gx
bV:
	aw = gz - aZ
	if 1073741824 <= uint32(aw) {
		du = h
		dv = c
		dw = aZ
		dx = cU
		dy = gy
		dz = y
		ba = aw
		dA = a0
		dB = k
		dC = t
		dD = u
		dE = n
		dF = r
		dG = s
		dH = w
		dI = x
		goto R
	}
	gA = ar + 4
	gB = 2
	a1 = aZ << (uint(gB) % 32)
	gC = aw << (uint(gB) % 32)
	if gC != 0 {
		goto bW
	}
bX:
	a2 = ar + 65536
	cV = *(*int32)(unsafe.Add(a, uint32(cM)))
	jH = *(*int32)(unsafe.Add(a, uint32(cV)))
	gE = 1
	*(*int32)(unsafe.Add(a, uint32(cV))) = jH + gE
	*(*int32)(unsafe.Add(a, uint32(cV+a1+8))) = Y
	jI = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(gA) <= uint32(jI-gE) {
		goto bY
	}
bZ:
	jJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(a2) <= uint32(jJ) {
		cW = a2
		a3 = a1
		a4 = aw
		a5 = a0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a2
	cW = a2
	a3 = a1
	a4 = aw
	a5 = a0
k:
	cX = y + 1
	gF = base.B2i32(w == cX)
	if gF == 0 {
		aR = a3
		y = cX
		aS = a4
		gk = a5
		goto bH
	}
	gY = h
	dM = c
	gZ = gF
	g0 = cW
	g1 = a3
	g2 = cX
	g3 = a4
	g4 = a5
	g5 = k
	g6 = t
	g7 = u
	g8 = n
	g9 = r
	ha = s
	hb = w
	hc = x
	goto V
bS:
	cY = as
	cZ = jF
	c0 = at
	c1 = y
	c2 = aW
	a6 = aX
	goto F
bI:
	gm = 0
	gn = *(*int32)(unsafe.Add(a, _consts[53]))
	cD = *(*int32)(unsafe.Add(a, _consts[54]))
	if cD != 0 {
		goto b0
	}
	cK = gm
b1:
	gq = (cD + (cK ^ -1)) << 2
	if gq != 0 {
		goto b2
	}
b3:
	jz = 18726864
	jA = *(*int32)(unsafe.Add(a, _consts[54]))
	gs = 1
	*(*int32)(unsafe.Add(a, _consts[54])) = jA - gs
	gt = c + 532
	jB = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = jB + gs
	jC = *(*int32)(unsafe.Add(a, uint32(Y+44)))
	m.StepsLeft = b - 1
	Fn9834(m, jC)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9834(m, Y)
	a = m.M
	b = m.StepsLeft
	cW = gl
	a3 = aR
	a4 = aS
	a5 = gk
	goto k
b0:
	cE = *(*int32)(unsafe.Add(a, uint32(Y+44)))
	cF = gm
	cG = cD
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gp = 1
	cH = int32(uint32(cF+cG) >> (uint(gp) % 32))
	jx = *(*int32)(unsafe.Add(a, uint32(gn+cH<<2)))
	cI = *(*int32)(unsafe.Add(a, uint32(jx+44)))
	jy = base.B2i32(uint32(cI) < uint32(cE))
	if uint32(cI) < uint32(cE) {
		goto b5
	}
	aT = cF
b6:
	if uint32(cI) < uint32(cE) {
		goto b7
	}
	cJ = cH
b8:
	if uint32(aT) < uint32(cJ) {
		cF = aT
		cG = cJ
		goto b4
	}
	cK = aT
	goto b1
b5:
	aT = cH + gp
	goto b6
b7:
	cJ = cG
	goto b8
b2:
	gr = gn + cK<<2
	base.MemoryCopy(m, gr, gr+4, gq)
	goto b3
bJ:
	au = 0
	av = aR
	aY = aS
	A = cL
	goto j
bK:
	as = 0
	at = aR
	aW = aS
	goto bQ
bM:
	aV = cN
	goto bN
bO:
	cR = cP + 1
	goto bP
bR:
	aZ = as
	cU = z
	gy = at
	a0 = cL
	gz = aU
	goto bV
bT:
	jG = *(*int32)(unsafe.Add(a, uint32(B)))
	gx = jG
	goto bU
bW:
	gD = cU + a1
	base.MemoryCopy(m, gD+12, gD+8, gC)
	goto bX
bY:
	*(*int32)(unsafe.Add(a, uint32(t))) = gA
	goto bZ
G:
	gG = 0
	jL = m.G1
	if jL == 2 {
		goto b9
	}
	c3 = a6
	gI = gG
ca:
	jS = m.G1
	if jS == 2 {
		goto cb
	}
	gJ = gG
cc:
	jZ = m.G1
	if jZ == 0 {
		goto cd
	}
	c4 = c3
	c5 = gI
ce:
	j2 = m.G1
	gK = 0
	if base.B2i32(j2 == gK)|base.B2i32(gJ == gK) != 0 {
		goto cf
	}
cg:
	j4 = m.G1
	if j4 == 0 {
		goto ch
	}
ci:
	ke = m.G1
	if ke == 1 {
		D = h
		E = c
		F = cY
		G = cZ
		H = c0
		I = c1
		J = c2
		K = a6
		L = t
		N = u
		O = n
		P = r
		Q = s
		R = w
		S = x
		T = 2
		goto a
	}
	goto H
b9:
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO - 8
	jP = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(jP)))
	jQ = *(*int32)(unsafe.Add(a, uint32(gH)))
	jR = *(*int32)(unsafe.Add(a, uint32(gH)+4))
	c3 = jQ
	gI = jR
	goto ca
cj:
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = 0
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + 4
	ka = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = c4
	*(*int32)(unsafe.Add(a, uint32(gL)+4)) = c5
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 8
	goto ci
cb:
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV - 4
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	gJ = jY
	goto cc
cd:
	j0 = m.G0
	a7 = j0 - 16
	m.G0 = a7
	*(*int32)(unsafe.Add(a, uint32(a7))) = c3
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = 4
	j1 = *(*int32)(unsafe.Add(a, _consts[0]))
	c4 = j1
	c5 = a7
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn3962(m, c4, 16957968, c5)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		goto cj
	}
	goto cg
ch:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	gM = 0
	kh = m.G1
	if kh == 2 {
		goto ck
	}
	db = a8
	gO = gM
cl:
	ko = m.G1
	if ko == 2 {
		goto cm
	}
	gP = gM
cn:
	kv = m.G1
	if kv == 0 {
		goto co
	}
	dc = db
	dd = gO
cp:
	ky = m.G1
	gQ = 0
	if base.B2i32(ky == gQ)|base.B2i32(gP == gQ) != 0 {
		goto cq
	}
cr:
	kA = m.G1
	if kA == 0 {
		goto cs
	}
ct:
	kK = m.G1
	if kK == 1 {
		D = h
		E = c
		F = c6
		G = a8
		H = c7
		I = c8
		J = c9
		K = da
		L = t
		N = u
		O = n
		P = r
		Q = s
		R = w
		S = x
		T = 3
		goto a
	}
	goto L
ck:
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk - 8
	kl = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(kl)))
	km = *(*int32)(unsafe.Add(a, uint32(gN)))
	kn = *(*int32)(unsafe.Add(a, uint32(gN)+4))
	db = km
	gO = kn
	goto cl
cu:
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = 0
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF + 4
	kG = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = dc
	*(*int32)(unsafe.Add(a, uint32(gR)+4)) = dd
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ + 8
	goto ct
cm:
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr - 4
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	gP = ku
	goto cn
co:
	kw = m.G0
	a9 = kw - 16
	m.G0 = a9
	*(*int32)(unsafe.Add(a, uint32(a9))) = db
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = 8
	kx = *(*int32)(unsafe.Add(a, _consts[0]))
	dc = kx
	dd = a9
	goto cp
cq:
	m.StepsLeft = b - 1
	Fn3962(m, dc, 16957924, dd)
	a = m.M
	b = m.StepsLeft
	kz = m.G1
	if kz == 1 {
		goto cu
	}
	goto cr
cs:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	Fn3982(m, 16900569, 0)
	a = m.M
	b = m.StepsLeft
	kN = m.G1
	if kN == 1 {
		D = de
		E = df
		F = dg
		G = dh
		H = di
		I = dj
		J = dk
		K = dl
		L = dn
		N = do
		O = dp
		P = dq
		Q = dr
		R = ds
		S = dt
		T = 4
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	gS = 0
	kQ = m.G1
	if kQ == 2 {
		goto cv
	}
	dJ = 4
	gU = gS
cw:
	kX = m.G1
	if kX == 2 {
		goto cx
	}
	gV = gS
cy:
	k4 = m.G1
	if k4 == 0 {
		goto cz
	}
	dK = dJ
	dL = gU
cA:
	k7 = m.G1
	gW = 0
	if base.B2i32(k7 == gW)|base.B2i32(gV == gW) != 0 {
		goto cB
	}
cC:
	k9 = m.G1
	if k9 == 0 {
		goto cD
	}
cE:
	lj = m.G1
	if lj == 1 {
		D = du
		E = dv
		F = dw
		G = dx
		H = dy
		I = dz
		J = ba
		K = dA
		L = dC
		N = dD
		O = dE
		P = dF
		Q = dG
		R = dH
		S = dI
		T = 5
		goto a
	}
	goto T
cv:
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT - 8
	kU = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(kU)))
	kV = *(*int32)(unsafe.Add(a, uint32(gT)))
	kW = *(*int32)(unsafe.Add(a, uint32(gT)+4))
	dJ = kV
	gU = kW
	goto cw
cF:
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = 0
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 4
	lf = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = dK
	*(*int32)(unsafe.Add(a, uint32(gX)+4)) = dL
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 8
	goto cE
cx:
	kY = m.G2
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = k0 - 4
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	gV = k3
	goto cy
cz:
	k5 = m.G0
	bb = k5 - 16
	m.G0 = bb
	*(*int32)(unsafe.Add(a, uint32(bb))) = dJ
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = ba
	k6 = *(*int32)(unsafe.Add(a, _consts[0]))
	dK = k6
	dL = bb
	goto cA
cB:
	m.StepsLeft = b - 1
	Fn3962(m, dK, 16957968, dL)
	a = m.M
	b = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		goto cF
	}
	goto cC
cD:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	lm = *(*int32)(unsafe.Add(a, uint32(dM+524)))
	hd = lm
	goto X
Y:
	he = 528
	hf = e + he
	lo = *(*int32)(unsafe.Add(a, uint32(hf)))
	lp = *(*int32)(unsafe.Add(a, uint32(d+he)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = lo + lp
	hg = 532
	hh = e + hg
	lq = *(*int32)(unsafe.Add(a, uint32(hh)))
	lr = *(*int32)(unsafe.Add(a, uint32(d+hg)))
	hi = lq + lr
	*(*int32)(unsafe.Add(a, uint32(hh))) = hi
	m.StepsLeft = b - 1
	Fn9834(m, bc)
	a = m.M
	b = m.StepsLeft
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(bf))) = dX
	*(*int64)(unsafe.Add(a, uint32(d+464))) = 0
	hj = d + 556
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = dX
	C = hk
	dY = base.B2i32(hk == dX)
	hl = hi
	goto Z
aa:
	if dY != 0 {
		goto c
	}
	lt = *(*int32)(unsafe.Add(a, uint32(e+556)))
	if lt != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e+556))) = C
	goto c
ac:
	hm = 0
	lv = m.G1
	if lv == 2 {
		goto cG
	}
	dZ = C
	d0 = 2518
	d1 = e
	hn = hm
cH:
	lE = m.G1
	if lE == 2 {
		goto cI
	}
	ho = hm
cJ:
	lL = m.G1
	if lL == 0 {
		goto cK
	}
	d2 = d0
	d3 = hn
cL:
	lN = m.G1
	hp = 0
	if base.B2i32(lN == hp)|base.B2i32(ho == hp) != 0 {
		goto cM
	}
cN:
	lQ = m.G1
	if lQ == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	l2 = m.G1
	if l2 == 1 {
		D = e
		E = d
		F = C
		G = dY
		H = hl
		I = dP
		J = dQ
		K = dR
		L = dT
		N = dU
		O = bd
		P = be
		Q = bf
		R = dV
		S = dW
		T = 6
		goto a
	}
	goto ad
cG:
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly - 16
	lz = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(lz)))
	lA = *(*int32)(unsafe.Add(a, uint32(bg)))
	lB = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	lD = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	dZ = lA
	d0 = lB
	d1 = lC
	hn = lD
	goto cH
cP:
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = d4
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV + 4
	lW = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = dZ
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = d2
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = d1
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = d3
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ + 16
	goto l
cI:
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH - 4
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	ho = lK
	goto cJ
cK:
	lM = m.G0
	ax = lM - 16
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = d1
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = d0
	d2 = ax + 8
	d3 = ax
	goto cL
cM:
	d4 = 0
	m.StepsLeft = b - 1
	lO = Fn7448(m, dZ, 4135, d4, d2, d4)
	a = m.M
	b = m.StepsLeft
	lP = m.G1
	if lP == 1 {
		goto cP
	}
	goto cN
cO:
	m.G0 = d3 + 16
	goto l
ae:
	l4 = *(*int32)(unsafe.Add(a, uint32(C+20)))
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if !(5 <= uint32(l5)) {
	}
	m.StepsLeft = b - 1
	Fn4584(m, l4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4584(m, C)
	a = m.M
	b = m.StepsLeft
	goto c
af:
	hq = d + 552
	d5 = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = 0
	if d5 != 0 {
		goto cQ
	}
cR:
	hz = d + 1336
	ec = *(*int32)(unsafe.Add(a, uint32(hz)))
	if ec != 0 {
		goto cS
	}
cT:
	mh = *(*int32)(unsafe.Add(a, _consts[55]))
	if uint32(mh) < 32768 {
		goto m
	}
	hC = *(*int32)(unsafe.Add(a, _consts[56]))
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(e+17))))
	if mi&16 != 0 {
		goto cU
	}
	mo = m.G0
	ee = mo - 16
	m.G0 = ee
	mp = 18739780
	mq = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = int32(int64(mq) | int64(int32(1)<<(uint(hC)%32)))
	hJ = *(*int32)(unsafe.Add(a, _consts[1]))
	ef = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ee)+12)) = ef
	if ef != 0 {
		goto cV
	}
	mr = *(*int32)(unsafe.Add(a, uint32(hJ+32)))
	hK = *(*int32)(unsafe.Add(a, uint32(mr+228)))
	if hK != 0 {
		goto cW
	}
	ms = *(*int32)(unsafe.Add(a, uint32(hJ+36)))
	mt = *(*int32)(unsafe.Add(a, uint32(ms+24)))
	hL = mt
cX:
	hM = hL
cY:
	hN = 16
	hO = hM + hN
	mu = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = mu | 4
	m.G0 = ee + hN
m:
	hP = 804
	hQ = e + hP
	mv = *(*int32)(unsafe.Add(a, uint32(hQ)))
	mw = *(*int32)(unsafe.Add(a, uint32(d+hP)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = mv + mw
	hR = 792
	hS = e + hR
	mx = *(*int32)(unsafe.Add(a, uint32(hS)))
	my = *(*int32)(unsafe.Add(a, uint32(d+hR)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = mx + my
	hT = 800
	hU = e + hT
	mz = *(*int32)(unsafe.Add(a, uint32(hU)))
	mA = *(*int32)(unsafe.Add(a, uint32(d+hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = mz + mA
	hV = 512
	hW = e + hV
	mB = *(*int32)(unsafe.Add(a, uint32(hW)))
	mC = *(*int32)(unsafe.Add(a, uint32(d+hV)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = mB + mC
	hX = e + 784
	mD = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = mD | 8
	hY = *(*int32)(unsafe.Add(a, uint32(d+4)))
	hZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if hZ != 0 {
		goto cZ
	}
c0:
	if hY != 0 {
		goto c1
	}
c2:
	mG = 18726904
	m1 = *(*int64)(unsafe.Add(a, _consts[58]))
	m2 = int64(*(*uint32)(unsafe.Add(a, uint32(d+616))))
	*(*int64)(unsafe.Add(a, _consts[58])) = m1 + m2
	mH = 18726912
	m3 = *(*int64)(unsafe.Add(a, _consts[59]))
	m4 = int64(*(*uint32)(unsafe.Add(a, uint32(d+620))))
	*(*int64)(unsafe.Add(a, _consts[59])) = m3 + m4
	mI = 18726920
	m5 = *(*int64)(unsafe.Add(a, _consts[60]))
	m6 = int64(*(*uint32)(unsafe.Add(a, uint32(d+628))))
	*(*int64)(unsafe.Add(a, _consts[60])) = m5 + m6
	mJ = 18726928
	m7 = *(*int64)(unsafe.Add(a, _consts[61]))
	m8 = *(*int64)(unsafe.Add(a, uint32(d+720)))
	*(*int64)(unsafe.Add(a, _consts[61])) = m7 + m8
	mK = 18726936
	m9 = *(*int64)(unsafe.Add(a, _consts[62]))
	na = *(*int64)(unsafe.Add(a, uint32(d+744)))
	*(*int64)(unsafe.Add(a, _consts[62])) = m9 + na
	mL = *(*int32)(unsafe.Add(a, uint32(d+568)))
	m.StepsLeft = b - 1
	Fn9834(m, mL)
	a = m.M
	b = m.StepsLeft
	h1 = *(*int32)(unsafe.Add(a, uint32(d+480)))
	if h1 != 0 {
		goto c3
	}
c4:
	h3 = *(*int32)(unsafe.Add(a, uint32(d+484)))
	if h3 != 0 {
		goto c5
	}
c6:
	*(*int64)(unsafe.Add(a, uint32(d+496))) = 0
	mM = *(*int32)(unsafe.Add(a, uint32(d+1328)))
	m.StepsLeft = b - 1
	Fn9834(m, mM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9834(m, d)
	a = m.M
	b = m.StepsLeft
	if be == 0 {
		goto c7
	}
c8:
	mP = *(*int32)(unsafe.Add(a, uint32(e+464)))
	*(*int32)(unsafe.Add(a, uint32(e+544))) = mP
	m.StepsLeft = b - 1
	Fn4528(m, e)
	a = m.M
	b = m.StepsLeft
	mQ = 1
	*(*uint8)(unsafe.Add(a, _consts[63])) = uint8(mQ)
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(bd)
	goto ag
cQ:
	d6 = d5
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hr = *(*int32)(unsafe.Add(a, uint32(d6+4)))
	if hr != 0 {
		d6 = hr
		goto c9
	}
	d7 = e + 552
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6+4))) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if d9 == d8 {
		goto db
	}
	hs = d9
dc:
	*(*int32)(unsafe.Add(a, uint32(d7))) = hs
	if d8 != d9 {
		goto da
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(e+1332)))
	l8 = m.G0
	ea = l8 - 16
	m.G0 = ea
	l9 = 18739780
	ma = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = int32(int64(ma) | int64(int32(1)<<(uint(l7)%32)))
	ht = *(*int32)(unsafe.Add(a, _consts[1]))
	eb = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ea)+12)) = eb
	if eb != 0 {
		goto dd
	}
	mb = *(*int32)(unsafe.Add(a, uint32(ht+32)))
	hu = *(*int32)(unsafe.Add(a, uint32(mb+228)))
	if hu != 0 {
		goto de
	}
	mc = *(*int32)(unsafe.Add(a, uint32(ht+36)))
	md = *(*int32)(unsafe.Add(a, uint32(mc+24)))
	hv = md
df:
	hw = hv
dg:
	hx = 16
	hy = hw + hx
	me = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = me | 4
	m.G0 = ea + hx
	goto cR
db:
	hs = d5
	goto dc
dd:
	hw = eb
	goto dg
de:
	hv = hu
	goto df
cS:
	*(*int32)(unsafe.Add(a, uint32(hz))) = 0
	mf = *(*int32)(unsafe.Add(a, _consts[64]))
	bi = mf
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = bi
	mg = *(*int32)(unsafe.Add(a, _consts[65]))
	hA = mg + 120
	bj = *(*int32)(unsafe.Add(a, uint32(hA)))
	if bj == bi {
		goto di
	}
	hB = bj
dj:
	*(*int32)(unsafe.Add(a, uint32(hA))) = hB
	if bi != bj {
		bi = bj
		goto dh
	}
	goto cT
di:
	hB = ec
	goto dj
cU:
	mj = *(*int32)(unsafe.Add(a, _consts[1]))
	mk = *(*int32)(unsafe.Add(a, uint32(mj+32)))
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	ed = *(*int32)(unsafe.Add(a, uint32(ml+20)))
	hD = ed + 244
	mm = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = int32(int64(mm) | int64(int32(1)<<(uint(hC)%32)))
	hE = *(*int32)(unsafe.Add(a, uint32(ed+228)))
	if hE == 0 {
		goto dk
	}
	hH = hE
dl:
	hI = hH + 16
	mn = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = mn | 4
n:
	goto m
dk:
	hF = *(*int32)(unsafe.Add(a, uint32(ed+232)))
	if hF == 0 {
		goto n
	}
	hG = *(*int32)(unsafe.Add(a, uint32(hF+24)))
	if hG == 0 {
		goto n
	}
	hH = hG
	goto dl
cV:
	hM = ef
	goto cY
cW:
	hL = hK
	goto cX
cZ:
	mE = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = mE + hZ
	goto c0
c1:
	h0 = e + 4
	mF = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = mF + hY
	goto c2
c3:
	eg = h1
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(eg+2000)))
	m.StepsLeft = b - 1
	Fn9834(m, eg)
	a = m.M
	b = m.StepsLeft
	if h2 != 0 {
		eg = h2
		goto dm
	}
	goto c4
c5:
	eh = h3
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(eh+2000)))
	m.StepsLeft = b - 1
	Fn9834(m, eh)
	a = m.M
	b = m.StepsLeft
	if h4 != 0 {
		eh = h4
		goto dn
	}
	goto c6
c7:
	h5 = e + 16
	mN = int32(*(*uint16)(unsafe.Add(a, uint32(h5))))
	mO = mN & 65527
	*(*uint16)(unsafe.Add(a, uint32(h5))) = uint16(mO)
	goto c8
}
func Fn4684(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, nP, nQ, nR, nS, nT, n, nU, nV, nW, nX, nY, nZ, n0, n1, n2 int32
	var n3, n4, n5, n6, n7, n8, n9, oa, ob, oc, od, oe, of, og, oh, oi int32
	var S, eL, eM, jI, eN, jJ, eO, eP, eQ, eR, eS, eT, eU, eV, eW, jK int32
	var eX, eY, eZ, e0, e1, e2, ac, ad, ae, oj, ok, ol, om, on, oo, op int32
	var o, oq, or, aA, jL, jM, e3, c, co, Z, os, ot, jN, U, bd, jO int32
	var e4, V, e5, cp, cq, cr, cs, ct, cu, cv, cw, e6, e7, cx, cy, cz int32
	var ou, jP, ov, e8, ow, jQ, jR, jS, cA, cB, e9, af, aa, ox, jT, oy int32
	var fa, jU, ag, jV, X, ak, al, jW, jX, jY, jZ, ah, j0, j1, j2, j3 int32
	var j4, j5, oz, cC, j6, cD, oA, j7, fb, fc, oB, oC, j8, j9, d, bC int32
	var bD, aB, aw, fd, ab, T, W, ai, oD, ka, oE, oF, kb, oG, kc, cE int32
	var oH, kd, oI, cF, oJ, ke, fe, cG, cH, aq, oK, oL, ff, kf, oM, kg int32
	var kh, oN, ki, f, cI, fg, oO, kj, kk, oP, oQ, oR, oS, oT, cJ, oU int32
	var oV, oW, oX, fh, fi, bE, kl, oY, oZ, o0, o1, o2, o3, o4, km, o5 int32
	var o6, fj, fk, o7, kn, o8, o9, ko, pa, pb, pc, pd, pe, pf, pg, cK int32
	var ph, pi, pj, kp, pk, kq, pl, pm, kr, ks, kt, fl, pn, cL, po, pp int32
	var pq, fm, ku, pr, kv, kw, ps, kx, g, cM, pt, ky, pu, pv, pw, px int32
	var py, cN, pz, pA, pB, pC, fn, fo, bF, kz, pD, pE, pF, pG, pH, pI int32
	var pJ, kA, pK, pL, fp, fq, pM, kB, pN, pO, kC, pP, pQ, pR, pS, pT int32
	var pU, pV, cO, pW, pX, pY, kD, kE, pZ, kF, p0, p1, kG, kH, fr, p2 int32
	var kI, fs, cP, p3, cQ, p4, p5, p6, p7, kJ, ft, p8, kK, p9, fu, qa int32
	var kL, fv, kM, qb, qc, qd, kN, qe, be, cR, bf, ax, qf, kO, cS, fw int32
	var qg, qh, qi, qj, kP, cT, bG, qk, cU, ql, kQ, kR, fx, qm, cV, qn int32
	var qo, qp, qq, qr, cW, qs, qt, qu, qv, bg, kS, kT, kU, qw, qx, qy int32
	var qz, qA, qB, qC, fy, qD, qE, cX, kV, an, fz, qF, kW, fA, fB, kX int32
	var qG, cY, fC, qH, fD, qI, qJ, qK, fE, fF, qL, kY, qM, qN, qO, qP int32
	var kZ, qQ, qR, qS, k0, qT, qU, qV, qW, qX, qY, cZ, qZ, q0, q1, q2 int32
	var fG, q3, k1, q4, fH, q5, k2, bh, fI, k3, fJ, q6, k4, bH, c0, c1 int32
	var q7, q8, q9, c2, bi, bj, at, au, ra, rb, k5, c3, rc, k6, rd, re int32
	var rf, rg, rh, c4, ri, rj, rk, rl, fK, fL, bI, k7, rm, rn, ro, rp int32
	var rq, rr, rs, k8, rt, ru, fM, fN, rv, k9, rw, rx, la, ry, rz, rA int32
	var rB, rC, rD, rE, c5, rF, rG, rH, lb, rI, lc, rJ, rK, ld, rL, le int32
	var lf, fO, aC, rM, rN, lg, rO, c6, a4, rP, rQ, fP, lh, rR, li, lj int32
	var rS, lk, h, c7, rT, ll, rU, rV, rW, rX, rY, c8, rZ, r0, r1, r2 int32
	var fQ, fR, bJ, lm, r3, r4, r5, r6, r7, r8, r9, ln, sa, sb, fS, fT int32
	var sc, lo, sd, se, lp, sf, sg, sh, si, sj, sk, sl, c9, sm, sn, so int32
	var lq, sp, lr, sq, sr, ls, lt, lu, ss, st, su, lv, da, db, sv, sw int32
	var sx, fU, sy, fV, lw, sz, lx, sA, bK, dc, dd, sB, sC, sD, de, sE int32
	var sF, fW, ly, sG, lz, lA, sH, lB, i, lC, df, sI, lD, sJ, sK, sL int32
	var sM, sN, dg, sO, sP, sQ, sR, fX, fY, bL, lE, sS, sT, sU, sV, sW int32
	var sX, sY, lF, sZ, s0, fZ, f0, s1, lG, s2, s3, lH, s4, s5, s6, s7 int32
	var s8, s9, ta, dh, tb, tc, td, lI, te, lJ, tf, tg, lK, lL, a5, aD int32
	var aE, aF, aG, aH, th, di, lM, lN, lO, ti, tj, lP, dj, f1, f2, f3 int32
	var f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, tk, lQ, lR, gf, gg int32
	var bM, gh, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, tl, tm, tn, a6, aI, to, tp, tq, tr, ts, bk, tt, lS, tu, dk int32
	var b2, dl, tv, b3, tw, tx, bl, dm, ty, gi, tz, b4, dn, do, tA, tB int32
	var lT, tC, tD, tE, tF, lU, tG, lV, dp, dq, gj, tH, tI, lW, dr, gk int32
	var gl, tJ, tK, b5, bm, bn, tL, tM, ds, tN, tO, lX, am, ao, dt, lY int32
	var gm, gn, gp, gq, lZ, gr, gs, ay, gt, gu, gv, gw, gx, gy, gz, gA int32
	var gB, gC, gD, l2, tP, gE, l3, du, gF, aj, tQ, l4, a7, l5, dv, dw int32
	var l6, b6, Y, b7, b8, gG, b9, ca, cb, cc, dx, dy, cd, ce, cf, l7 int32
	var tR, l8, l9, gH, dz, az, tS, ma, ar, mb, tT, tU, dA, tV, tW, gI int32
	var mc, tX, md, me, tY, mf, j, dB, tZ, mg, t0, t1, t2, t3, t4, dC int32
	var t5, t6, t7, t8, gJ, gK, cg, mh, t9, ua, ub, uc, ud, ue, uf, mi int32
	var ug, uh, gL, gM, ui, mj, uj, uk, mk, ul, um, un, uo, up, uq, ur int32
	var dD, us, ut, uu, ml, uv, mm, gN, uw, gO, mn, mo, gP, ux, mp, dE int32
	var aJ, uy, gQ, mq, mr, uz, ms, dF, gR, gS, bo, aK, av, uA, mt, mu int32
	var mv, dG, ch, mw, mx, my, gT, mz, uB, mA, gU, dH, uC, gV, mB, uD int32
	var mC, uE, mD, mE, mF, gW, mG, gX, mH, gY, uF, uG, dI, bp, bq, aL int32
	var br, a8, bs, aM, bt, bu, a9, bv, bw, uH, mI, mJ, mK, mL, ap, uI int32
	var mM, uJ, gZ, uK, dJ, ci, uL, uM, g0, mN, uN, mO, mP, uO, mQ, k int32
	var dK, uP, mR, uQ, uR, uS, uT, uU, dL, uV, uW, uX, uY, g1, g2, cj int32
	var mS, uZ, u0, u1, u2, u3, u4, u5, mT, u6, u7, g3, g4, u8, mU, u9 int32
	var va, mV, vb, vc, vd, ve, vf, vg, vh, dM, vi, vj, vk, mW, vl, mX int32
	var mY, vm, dN, mZ, m0, g5, vn, dO, vo, vp, vq, ck, g6, cl, vr, m1 int32
	var m2, m3, dP, g7, dQ, bx, g8, dR, dS, dT, dU, dV, dW, dX, dY, dZ int32
	var d0, vs, d1, m4, m5, m6, g9, m7, ha, hb, hc, hd, he, hf, hg, hh int32
	var hi, hj, hk, hl, hm, hn, ho, vt, d2, m8, m9, na, e, nb, hp, aN int32
	var aO, aP, aQ, by, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var vu, d3, nc, nd, ba, vv, vw, vx, vy, ne, nf, ng, nh, ni, nj, hq int32
	var nk, nl, nm, nn, no, np, nq, nr, ns, vz, vA, nt, nu, nv, nw, vB int32
	var nx, ny, nz, nA, nB, d4, vC, vD, vE, vF, vG, d5, hr, hs, ht, hu int32
	var hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK int32
	var hL, hM, hN, hO, hP, vH, vI, vJ, nC, hQ, hR, bz, hS, hT, hU, hV int32
	var hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, d6 int32
	var ib, ic, vK, d7, vL, vM, vN, nD, d8, id, bb, d9, ie, ig, ih, ii int32
	var ij, ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ea, ix int32
	var iy, vO, eb, vP, vQ, vR, l, nE, ec, as, ed, ee, ef, eg, eh, ei int32
	var ej, ek, el, em, en, eo, cm, ep, eq, er, es, et, eu, ev, ew, ex int32
	var vS, vT, vU, vV, vW, vX, vY, vZ, v0, v1, v2, ey, v3, nF, v4, v5 int32
	var v6, v7, v8, ez, v9, wa, wb, wc, iz, iA, cn, nG, wd, we, wf, wg int32
	var wh, wi, wj, nH, wk, wl, iB, iC, wm, nI, wn, wo, nJ, wp, wq, wr int32
	var ws, wt, wu, wv, eA, ww, wx, wy, nK, wz, iD, wA, wB, wC, wD, wE int32
	var wF, wG, wH, wI, wJ, wK, wL, wM, wN, wO, wP, wQ, eB, wR, wS, wT int32
	var nL, eC, eD, bA, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP int32
	var iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, wU, eE, wV, wW, wX, nM int32
	var eF, eG, bB, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc int32
	var jd, je, jf, jg, jh, ji, jj, jk, jl, wY, eH, wZ, w0, w1, a3, eI int32
	var jm, bc, jn, jo, jp, jq, jr, eJ, js, jt, ju, jv, jw, jx, jy, jz int32
	var jA, jB, jC, jD, jE, jF, jG, jH, w2, w3, w4, w5, w6, w7, nN, nO int32
	var w8, w9, xa, r, s, t, u, v, w, x, y, z, A, B, C, D int32
	var E, F, G, H, I, J, K, L, N, O, P, Q, R, xb, xc, xd int32
	var xe, xf, xg, p, xh, xi, xj int32
	var eK, xk, xl, xm, xn, xo int64
	q = 0
	nP = m.G1
	if nP == 2 {
		goto W
	}
	S = l0
	eL = l1
	eM = q
	jI = q
	eN = q
	jJ = q
	eO = q
	eP = q
	eQ = q
	eR = q
	eS = q
	eT = q
	eU = q
	eV = q
	eW = q
	jK = q
	eX = q
	eY = q
	eZ = q
	e0 = q
	e1 = q
	e2 = q
	ac = q
	ad = q
	ae = q
X:
	oj = m.G1
	if oj == 2 {
		goto Y
	}
	o = q
Z:
	oq = m.G1
	if oq == 0 {
		goto aa
	}
	e3 = eL
	c = jI
	co = jJ
	Z = jK
ab:
	os = m.G1
	if os == 0 {
		goto ac
	}
	jN = co
	U = eT
ad:
	bd = e3
	jO = eM
	e4 = eN
	V = jN
	e5 = eO
	cp = eP
	cq = eQ
	cr = eR
	cs = eS
	ct = eU
	cu = eV
	cv = eW
	cw = eX
	e6 = eY
	e7 = eZ
	cx = e0
	cy = e1
	cz = e2
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ou = m.G1
	if ou == 0 {
		goto af
	}
	cA = jO
	cB = e4
	e9 = e5
	af = e6
	aa = e7
ag:
	ox = m.G1
	if ox == 0 {
		goto ah
	}
	jU = bd
	ag = cp
	jV = cq
	X = ct
	ak = cx
	al = cz
ai:
	jW = jU
	jX = cA
	jY = cB
	jZ = e9
	ah = jV
	j0 = cr
	j1 = cs
	j2 = cu
	j3 = cv
	j4 = cw
	j5 = cy
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oz = m.G1
	if oz == 0 {
		goto ak
	}
	d = jW
	bC = jX
	bD = jY
	aB = jZ
	aw = j0
	fd = j1
	ab = j2
	T = j3
	W = j4
	ai = j5
al:
	oD = m.G1
	if oD == 0 {
		goto am
	}
	cG = bC
	cH = bD
	aq = fd
an:
	oK = m.G1
	if oK == 0 {
		goto ao
	}
	cI = cG
	fg = cH
ap:
	oO = m.G1
	kj = 0
	if base.B2i32(oO == kj)|base.B2i32(o == kj) != 0 {
		goto aq
	}
	kq = cI
ar:
	pl = m.G1
	if pl == 0 {
		goto as
	}
	ks = kq
at:
	kt = ks
	fl = fg
au:
	pn = m.G1
	if pn != 0 {
		goto av
	}
	cL = base.B2i32(W == 0)
aw:
	po = m.G1
	if po == 0 {
		goto ax
	}
	cM = cL
ay:
	pt = m.G1
	if base.B2i32(pt == 0)|base.B2i32(o == 1) != 0 {
		goto az
	}
	kF = cM
aA:
	p0 = m.G1
	if p0 == 0 {
		goto aB
	}
	kH = kF
aC:
	fr = kH
p:
	p2 = m.G1
	if p2 == 0 {
		goto aD
	}
	fs = fr
	cP = fl
aE:
	p3 = m.G1
	if p3 == 0 {
		goto aF
	}
	cQ = fs
aG:
	p4 = m.G1
	if base.B2i32(p4 == 0)|base.B2i32(o == 2) != 0 {
		goto aH
	}
aI:
	p6 = m.G1
	if p6 == 0 {
		goto aJ
	}
	kJ = cQ
aK:
	ft = kJ
aL:
	p8 = m.G1
	if p8 == 0 {
		goto aM
	}
	be = ft
	cR = cP
	bf = aB
	ax = aw
aN:
	qf = m.G1
	if qf == 0 {
		goto aO
	}
	cS = be
	fw = cR
aP:
	qg = m.G1
	if base.B2i32(qg == 0)|base.B2i32(o == 3) != 0 {
		goto aQ
	}
aR:
	qi = m.G1
	if qi == 0 {
		goto aS
	}
	kP = cS
aT:
	cT = kP
	bG = fw
q:
	qk = m.G1
	if qk != 0 {
		goto aU
	}
	cU = base.B2i32(cT == 1)
aV:
	ql = m.G1
	if ql == 0 {
		goto aW
	}
	fx = cU
aX:
	qm = m.G1
	if base.B2i32(qm == 0)|base.B2i32(o == 4) != 0 {
		goto aY
	}
aZ:
	fG = fx
r:
	q3 = m.G1
	if q3 == 0 {
		goto a0
	}
	bH = fG
	c0 = bG
	c1 = bf
a1:
	q7 = m.G1
	if base.B2i32(q7 == 0)|base.B2i32(o == 5) != 0 {
		goto a2
	}
a3:
	q9 = m.G1
	if q9 == 0 {
		a5 = d
		aD = bH
		aE = c0
		aF = c1
		aG = ax
		aH = aq
		goto h
	}
	c2 = bH
	bi = c0
	bj = c1
	at = ax
	au = aq
s:
	ra = m.G1
	if ra == 0 {
		goto a4
	}
	c3 = c2
a5:
	rc = m.G1
	if base.B2i32(rc == 0)|base.B2i32(o == 6) != 0 {
		goto a6
	}
	lc = c3
a7:
	rJ = m.G1
	if rJ == 0 {
		goto a8
	}
	le = lc
	lf = bj
a9:
	fO = le
	aC = lf
t:
	rM = m.G1
	if rM == 0 {
		goto ba
	}
	c6 = fO
	a4 = bi
bb:
	rP = m.G1
	if rP == 0 {
		goto bc
	}
	c7 = c6
bd:
	rT = m.G1
	if base.B2i32(rT == 0)|base.B2i32(o == 7) != 0 {
		goto be
	}
	lr = c7
bf:
	sq = m.G1
	if sq == 0 {
		goto bg
	}
	lt = lr
bh:
	lu = lt
bi:
	ss = m.G1
	if ss == 0 {
		goto bj
	}
	da = lu
	db = aC
bk:
	sv = m.G1
	if base.B2i32(sv == 0)|base.B2i32(o == 8) != 0 {
		goto bl
	}
	fU = db
bm:
	sy = m.G1
	if sy == 0 {
		goto bn
	}
	bK = da
	dc = a4
	dd = fU
bo:
	sB = m.G1
	if base.B2i32(sB == 0)|base.B2i32(o == 9) != 0 {
		goto bp
	}
	de = dc
bq:
	sE = m.G1
	if sE == 0 {
		goto br
	}
	df = d
bs:
	sI = m.G1
	if base.B2i32(sI == 0)|base.B2i32(o == 10) != 0 {
		goto bt
	}
	lJ = df
bu:
	tf = m.G1
	if tf == 0 {
		goto bv
	}
	lL = lJ
bw:
	a5 = lL
	aD = bK
	aE = de
	aF = dd
	aG = at
	aH = au
h:
	th = m.G1
	if th == 0 {
		goto bx
	}
	lN = a5
	lO = ah
by:
	ti = m.G1
	if ti == 0 {
		goto bz
	}
	lP = lN
bA:
	dj = lP
	f1 = aD
	f2 = aE
	f3 = aF
	f4 = ag
	f5 = lO
	f6 = aG
	f7 = aH
	f8 = X
	f9 = ab
	ga = T
	gb = W
	gc = ak
	gd = ai
	ge = al
bB:
	tk = m.G1
	if tk == 0 {
		goto bC
	}
	lR = V
bD:
	gf = dj
	gg = f1
	bM = f2
	gh = lR
	bN = f3
	bO = f4
	bP = f5
	bQ = f6
	bR = f7
	bS = U
	bT = f8
	bU = f9
	bV = ga
	bW = gb
	bX = af
	bY = aa
	bZ = gc
	b0 = gd
	b1 = ge
u:
	tl = m.G1
	if tl == 0 {
		goto bE
	}
	a6 = gf
	aI = gg
bF:
	to = m.G1
	if to == 0 {
		goto bG
	}
	dr = a6
	gk = aI
	gl = gh
bH:
	tJ = m.G1
	if base.B2i32(tJ == 0)|base.B2i32(o == 11) != 0 {
		goto bI
	}
bJ:
	b5 = dr
	bm = gk
	bn = gl
i:
	tL = m.G1
	if tL == 0 {
		goto bK
	}
	ds = b5
bL:
	tN = m.G1
	if tN == 0 {
		goto bM
	}
	lX = bR
	am = Z
	ao = ae
bN:
	dt = S
	lY = ds
	gm = bm
	gn = bM
	gp = bn
	gq = bN
	lZ = bO
	gr = bP
	gs = bQ
	ay = lX
	gt = bS
	gu = bT
	gv = bU
	gw = bV
	gx = bW
	gy = bX
	gz = bY
	gA = bZ
	gB = b0
	gC = b1
	gD = ac
	l2 = ad
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tP = m.G1
	if tP == 0 {
		goto bP
	}
	du = lY
	gF = lZ
	aj = l2
bQ:
	tQ = m.G1
	if du != 0 {
		goto bR
	}
	l4 = 1
bS:
	if l4 != 0 {
		goto bT
	}
	e = dt
	nb = du
	hp = gm
	aN = gn
	aO = gp
	aP = gq
	aQ = gF
	by = gr
	aR = gs
	aS = gt
	aT = gu
	aU = gv
	aV = gw
	aW = gx
	aX = gy
	aY = gz
	aZ = gA
	a0 = gB
	a1 = gC
	a2 = gD
bU:
	vu = m.G1
	if vu == 0 {
		goto bV
	}
	nd = nb
	ba = ay
bW:
	vv = m.G1
	if vv == 0 {
		goto bX
	}
	hs = e
	ht = nd
	hu = hp
	hv = aN
	hw = aO
	hx = aP
	hy = aQ
	hz = by
	hA = aR
	hB = ba
	hC = aS
	hD = aT
	hE = aU
	hF = aV
	hG = am
	hH = aW
	hI = aX
	hJ = aY
	hK = aZ
	hL = a0
	hM = a1
	hN = a2
	hO = aj
	hP = ao
bY:
	vH = m.G1
	if base.B2i32(vH == 0)|base.B2i32(o == 15) != 0 {
		goto bZ
	}
b0:
	vJ = m.G1
	if vJ == 0 {
		goto b1
	}
	nC = hs
	hQ = ht
	hR = hu
	bz = c
	hS = hv
	hT = hw
	hU = hx
	hV = o
	hW = hy
	hX = hz
	hY = hA
	hZ = hB
	h0 = hC
	h1 = hD
	h2 = hE
	h3 = hF
	h4 = hG
	h5 = hH
	h6 = hI
	h7 = hJ
	h8 = hK
	h9 = hL
	ia = hM
	d6 = hN
	ib = hO
	ic = hP
b2:
	vK = m.G1
	if vK == 0 {
		goto b3
	}
	d7 = nC
b4:
	vL = m.G1
	if base.B2i32(vL == 0)|base.B2i32(hV == 16) != 0 {
		goto b5
	}
b6:
	vN = m.G1
	if vN == 0 {
		goto b7
	}
	nD = d7
	d8 = hQ
	id = hR
	bb = bz
	d9 = hS
	ie = hT
	ig = hU
	ih = hV
	ii = hW
	ij = hX
	ik = hY
	il = hZ
	im = h0
	in = h1
	io = h2
	ip = h3
	iq = h4
	ir = h5
	is = h6
	it = h7
	iu = h8
	iv = h9
	iw = ia
	ea = d6
	ix = ib
	iy = ic
b8:
	vO = m.G1
	if vO == 0 {
		goto b9
	}
	eb = nD
ca:
	vP = m.G1
	if base.B2i32(vP == 0)|base.B2i32(ih == 17) != 0 {
		goto cb
	}
cc:
	vR = m.G1
	if vR == 0 {
		goto cd
	}
	l = eb
	nE = d8
	ec = id
	as = bb
	ed = d9
	ee = ie
	ef = ig
	eg = ih
	eh = ii
	ei = ij
	ej = ik
	ek = il
	el = im
	em = in
	en = io
	eo = ip
	cm = iq
	ep = ir
	eq = is
	er = it
	es = iu
	et = iv
	eu = iw
	ev = ea
	ew = ix
	ex = iy
ce:
	vS = m.G1
	if vS == 0 {
		goto cf
	}
	ey = nE
cg:
	v3 = m.G1
	if base.B2i32(v3 == 0)|base.B2i32(eg == 18) != 0 {
		goto ch
	}
	iD = ey
ci:
	wA = m.G1
	if wA == 0 {
		goto cj
	}
	eB = l
ck:
	wR = m.G1
	if base.B2i32(wR == 0)|base.B2i32(eg == 19) != 0 {
		goto cl
	}
cm:
	wT = m.G1
	if wT == 0 {
		goto cn
	}
	nL = eB
	eC = iD
	eD = ec
	bA = as
	iE = ed
	iF = ee
	iG = ef
	iH = eg
	iI = eh
	iJ = ei
	iK = ej
	iL = ek
	iM = el
	iN = em
	iO = en
	iP = eo
	iQ = cm
	iR = ep
	iS = eq
	iT = er
	iU = es
	iV = et
	iW = eu
	iX = ev
	iY = ew
	iZ = ex
co:
	wU = m.G1
	if wU == 0 {
		goto cp
	}
	eE = nL
cq:
	wV = m.G1
	if base.B2i32(wV == 0)|base.B2i32(iH == 20) != 0 {
		goto cr
	}
cs:
	wX = m.G1
	if wX == 0 {
		goto ct
	}
	nM = eE
	eF = eC
	eG = eD
	bB = bA
	i0 = iE
	i1 = iF
	i2 = iG
	i3 = iH
	i4 = iI
	i5 = iJ
	i6 = iK
	i7 = iL
	i8 = iM
	i9 = iN
	ja = iO
	jb = iP
	jc = iQ
	jd = iR
	je = iS
	jf = iT
	jg = iU
	jh = iV
	ji = iW
	jj = iX
	jk = iY
	jl = iZ
cu:
	wY = m.G1
	if wY == 0 {
		goto cv
	}
	eH = nM
cw:
	wZ = m.G1
	if base.B2i32(wZ == 0)|base.B2i32(i3 == 21) != 0 {
		goto cx
	}
cy:
	w1 = m.G1
	if w1 == 0 {
		goto cz
	}
	a3 = eH
	eI = eF
	jm = eG
	bc = bB
	jn = i0
	jo = i1
	jp = i2
	jq = i3
	jr = i4
	eJ = i5
	js = i6
	jt = i7
	ju = i8
	jv = i9
	jw = ja
	jx = jb
	jy = jc
	jz = jd
	jA = je
	jB = jf
	jC = jg
	jD = jh
	jE = ji
	jF = jj
	jG = jk
	jH = jl
v:
	w2 = m.G1
	if w2 == 0 {
		goto cA
	}
	nO = jm
cB:
	w8 = m.G1
	if base.B2i32(w8 == 0)|base.B2i32(jq == 22) != 0 {
		goto cC
	}
cD:
	xa = m.G1
	if xa == 0 {
		goto cE
	}
	m.StepsLeft = b
	return
W:
	nQ = m.G2
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nS - 100
	nT = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(nT)))
	nU = *(*int32)(unsafe.Add(a, uint32(n)))
	nV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	nW = *(*int32)(unsafe.Add(a, uint32(n)+12))
	nX = *(*int32)(unsafe.Add(a, uint32(n)+16))
	nY = *(*int32)(unsafe.Add(a, uint32(n)+20))
	nZ = *(*int32)(unsafe.Add(a, uint32(n)+24))
	n0 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	n1 = *(*int32)(unsafe.Add(a, uint32(n)+32))
	n2 = *(*int32)(unsafe.Add(a, uint32(n)+36))
	n3 = *(*int32)(unsafe.Add(a, uint32(n)+40))
	n4 = *(*int32)(unsafe.Add(a, uint32(n)+44))
	n5 = *(*int32)(unsafe.Add(a, uint32(n)+48))
	n6 = *(*int32)(unsafe.Add(a, uint32(n)+52))
	n7 = *(*int32)(unsafe.Add(a, uint32(n)+56))
	n8 = *(*int32)(unsafe.Add(a, uint32(n)+60))
	n9 = *(*int32)(unsafe.Add(a, uint32(n)+64))
	oa = *(*int32)(unsafe.Add(a, uint32(n)+68))
	ob = *(*int32)(unsafe.Add(a, uint32(n)+72))
	oc = *(*int32)(unsafe.Add(a, uint32(n)+76))
	od = *(*int32)(unsafe.Add(a, uint32(n)+80))
	oe = *(*int32)(unsafe.Add(a, uint32(n)+84))
	of = *(*int32)(unsafe.Add(a, uint32(n)+88))
	og = *(*int32)(unsafe.Add(a, uint32(n)+92))
	oh = *(*int32)(unsafe.Add(a, uint32(n)+96))
	oi = *(*int32)(unsafe.Add(a, uint32(n)+4))
	S = nU
	eL = oi
	eM = nV
	jI = nW
	eN = nX
	jJ = nY
	eO = nZ
	eP = n0
	eQ = n1
	eR = n2
	eS = n3
	eT = n4
	eU = n5
	eV = n6
	eW = n7
	jK = n8
	eX = n9
	eY = oa
	eZ = ob
	e0 = oc
	e1 = od
	e2 = oe
	ac = of
	ad = og
	ae = oh
	goto X
g:
	xb = m.G2
	xc = *(*int32)(unsafe.Add(a, uint32(xb)))
	*(*int32)(unsafe.Add(a, uint32(xc))) = R
	xd = m.G2
	xe = m.G2
	xf = *(*int32)(unsafe.Add(a, uint32(xe)))
	*(*int32)(unsafe.Add(a, uint32(xd))) = xf + 4
	xg = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(xg)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = D
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = E
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = F
	*(*int32)(unsafe.Add(a, uint32(p)+60)) = G
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = H
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(p)+72)) = J
	*(*int32)(unsafe.Add(a, uint32(p)+76)) = K
	*(*int32)(unsafe.Add(a, uint32(p)+80)) = L
	*(*int32)(unsafe.Add(a, uint32(p)+84)) = N
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = O
	*(*int32)(unsafe.Add(a, uint32(p)+92)) = P
	*(*int32)(unsafe.Add(a, uint32(p)+96)) = Q
	xh = m.G2
	xi = m.G2
	xj = *(*int32)(unsafe.Add(a, uint32(xi)))
	*(*int32)(unsafe.Add(a, uint32(xh))) = xj + 100
	m.StepsLeft = b
	return
Y:
	ok = m.G2
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = om - 4
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	o = op
	goto Z
aa:
	or = m.G0
	aA = or - 272
	m.G0 = aA
	eK = 0
	*(*int64)(unsafe.Add(a, uint32(aA)+236)) = eK
	*(*int64)(unsafe.Add(a, uint32(aA)+260)) = eK
	*(*int64)(unsafe.Add(a, uint32(aA)+252)) = eK
	*(*int64)(unsafe.Add(a, uint32(aA)+244)) = eK
	*(*int32)(unsafe.Add(a, uint32(aA)+232)) = S
	*(*uint8)(unsafe.Add(a, uint32(aA)+236)) = uint8(eL)
	jL = S + 524
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	e3 = jM
	c = aA
	co = base.B2i32(jM == 0)
	Z = jL
	goto ab
ac:
	if co != 0 {
		gf = e3
		gg = eM
		bM = eN
		gh = co
		bN = eO
		bO = eP
		bP = eQ
		bQ = eR
		bR = eS
		bS = eT
		bT = eU
		bU = eV
		bV = eW
		bW = eX
		bX = eY
		bY = eZ
		bZ = e0
		b0 = e1
		b1 = e2
		goto u
	}
	ot = *(*int32)(unsafe.Add(a, _consts[66]))
	jN = 0
	U = ot
	goto ad
af:
	jP = *(*int32)(unsafe.Add(a, uint32(bd)))
	ov = base.B2i32(uint32(jP) <= uint32(V))
	if uint32(jP) <= uint32(V) {
		gf = bd
		gg = ov
		bM = e4
		gh = V
		bN = e5
		bO = cp
		bP = cq
		bQ = cr
		bR = cs
		bS = U
		bT = ct
		bU = cu
		bV = cv
		bW = cw
		bX = e6
		bY = e7
		bZ = cx
		b0 = cy
		b1 = cz
		goto u
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(V<<2+bd+8)))
	ow = int32(*(*uint16)(unsafe.Add(a, uint32(e8+18))))
	jQ = e8 + 16
	jR = int32(*(*int16)(unsafe.Add(a, uint32(jQ))))
	jS = ow * jR
	cA = e8
	cB = base.B2i32(jS == 0)
	e9 = jQ
	af = jR
	aa = jS
	goto ag
ah:
	if cB != 0 {
		dj = bd
		f1 = cA
		f2 = cB
		f3 = e9
		f4 = cp
		f5 = cq
		f6 = cr
		f7 = cs
		f8 = ct
		f9 = cu
		ga = cv
		gb = cw
		gc = cx
		gd = cy
		ge = cz
		goto bB
	}
	jT = cA + 4
	oy = *(*int32)(unsafe.Add(a, uint32(jT)))
	fa = *(*int32)(unsafe.Add(a, uint32(c)+232))
	jU = jT
	ag = fa + 556
	jV = 0
	X = fa
	ak = oy
	al = fa + 1400
	goto ai
ak:
	cC = ah + ak
	j6 = cC & -65536
	cD = *(*int32)(unsafe.Add(a, uint32(j6)))
	xk = *(*int64)(unsafe.Add(a, uint32(cD+8)))
	oA = *(*int32)(unsafe.Add(a, uint32(cD+4)))
	j7 = base.I32_wrap_i64(int64(uint64(xk*base.I64_extend_i32_u(cC-oA)) >> 48))
	fb = int32(1) << (uint(j7) % 32)
	fc = int32(uint32(j7)>>5)<<2 + cD
	oB = *(*int32)(unsafe.Add(a, uint32(fc+1596)))
	oC = *(*int32)(unsafe.Add(a, uint32(fc+1340)))
	j8 = *(*int32)(unsafe.Add(a, uint32(cC)))
	j9 = j8 & 31
	d = cC
	bC = cD
	bD = j9
	aB = j8
	aw = fb
	fd = base.B2i32(30 < uint32(j9))
	ab = j6
	T = fb & oC
	W = fb & oB
	ai = fc
	goto al
am:
	if fd == 0 {
		goto cF
	}
cG:
	oE = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if oE == 0 {
		goto w
	}
	oF = *(*int32)(unsafe.Add(a, uint32(bC+36)))
	if X == oF {
		goto w
	}
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(X+16))))
	oG = base.B2i32(kb&128 == 0)
	if kb&128 == 0 {
		cF = oG
		goto k
	}
w:
	kc = *(*int32)(unsafe.Add(a, uint32(X+1340)))
	cE = base.B2i32(kc == 0)
	if kc == 0 {
		cF = cE
		goto k
	}
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(bC+28))))
	if oH&1 == 0 {
		cF = cE
		goto k
	}
	kd = *(*int32)(unsafe.Add(a, uint32(ai+316)))
	oI = base.B2i32(aw&kd == 0)
	if aw&kd == 0 {
		c2 = oI
		bi = bD
		bj = aB
		at = aw
		au = cE
		goto s
	}
	cF = cE
k:
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = d
	oJ = *(*int32)(unsafe.Add(a, uint32(c)+244))
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = oJ + 1
	ke = 0
	fe = base.B2i32(T != ke)
	*(*uint8)(unsafe.Add(a, uint32(c)+256)) = uint8(fe)
	cG = fe
	cH = base.B2i32(aB&256 == ke) ^ fe
	aq = cF
	goto an
cF:
	ka = int32(1) << (uint(bD) % 32) & 1610612737
	if ka != 0 {
		c2 = bC
		bi = bD
		bj = aB
		at = aw
		au = ka
		goto s
	}
	goto cG
ao:
	if cH != 0 {
		kt = cG
		fl = cH
		goto au
	}
	if d == 0 {
		goto x
	}
	if d&3 != 0 {
		goto x
	}
	oL = *(*int32)(unsafe.Add(a, uint32(d)))
	kf = oL & 31
cH:
	switch kf {
	case 0:
		ki = 16928396
		goto y
	case 1:
		goto cI
	case 2:
		goto cJ
	case 3:
		goto cK
	case 4:
		goto cL
	case 5:
		goto cM
	case 6:
		goto cN
	case 7:
		goto cO
	case 8:
		goto cP
	case 9:
		goto cQ
	case 10:
		goto cR
	case 11:
		goto cS
	case 12:
		goto cT
	case 13:
		goto cU
	case 14:
		goto cV
	case 15:
		goto cW
	default:
	case 17:
		goto cX
	case 18:
		goto cY
	case 19:
		goto cZ
	case 20:
		goto c0
	case 21:
		goto c1
	case 22:
		goto c2
	case 26:
		goto c3
	case 28:
		goto c4
	case 29:
		goto c5
	case 30:
		goto c6
	}
	f = 16836811
a:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = cG
	cI = c + 176
	fg = f
	goto ap
y:
	f = ki
	goto a
c7:
	oN = *(*int32)(unsafe.Add(a, uint32(ff<<2)+uint32(_consts[68])))
	ki = oN
	goto y
x:
	ff = base.I32_rotl(d, int32(31))
	if base.B2i32(uint32(ff) <= 5)&(int32(base.Ui32(int32(43))>>(uint(ff)%32))&1) != 0 {
		goto c7
	}
	kf = d&1 | 20
	goto cH
cT:
	if d == 0 {
		goto c8
	}
	oM = *(*int32)(unsafe.Add(a, uint32(d+16)))
	kg = *(*int32)(unsafe.Add(a, uint32(oM&-2)))
	if kg != 0 {
		goto c9
	}
	kh = 16936236
da:
	f = kh
	goto a
c5:
	f = 16929242
	goto a
c6:
	f = 16934859
	goto a
c4:
	f = 16917376
	goto a
c3:
	f = 16921745
	goto a
c2:
	f = 16927110
	goto a
c1:
	f = 16923937
	goto a
c0:
	f = 16924130
	goto a
cZ:
	f = 16928000
	goto a
cY:
	f = 16927631
	goto a
cX:
	f = 16924494
	goto a
cW:
	f = 16925202
	goto a
cV:
	f = 16913688
	goto a
cU:
	f = 16925962
	goto a
cS:
	f = 16928950
	goto a
cR:
	f = 16923946
	goto a
cQ:
	f = 16916356
	goto a
cP:
	f = 16925930
	goto a
cO:
	f = 16913402
	goto a
cN:
	f = 16921428
	goto a
cM:
	f = 16926342
	goto a
cL:
	f = 16916496
	goto a
cK:
	f = 16928873
	goto a
cJ:
	f = 16917320
	goto a
cI:
	f = 16916480
	goto a
c8:
	f = 16936236
	goto a
c9:
	kh = kg
	goto da
aq:
	kk = 0
	oP = m.G1
	if oP == 2 {
		goto db
	}
	fh = U
	fi = 16998355
	bE = cI
	kl = kk
dc:
	oY = m.G1
	if oY == 2 {
		goto dd
	}
	km = kk
de:
	o5 = m.G1
	if o5 == 0 {
		goto df
	}
	fk = kl
dg:
	o7 = m.G1
	kn = 0
	if base.B2i32(o7 == kn)|base.B2i32(km == kn) != 0 {
		goto dh
	}
	ko = bE
di:
	pa = m.G1
	if pa == 0 {
		goto dj
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	pk = m.G1
	if pk == 1 {
		r = S
		s = d
		t = cI
		u = c
		v = fg
		w = V
		x = aB
		y = ag
		z = ah
		A = aw
		B = aq
		C = U
		D = X
		E = ab
		F = T
		G = Z
		H = W
		I = af
		J = aa
		K = ak
		L = ai
		N = al
		O = ac
		P = ad
		Q = ae
		R = 0
		goto g
	}
	kq = kp
	goto ar
db:
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS - 16
	oT = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(oT)))
	oU = *(*int32)(unsafe.Add(a, uint32(cJ)))
	oV = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	oW = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	oX = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	fh = oU
	fi = oV
	bE = oW
	kl = oX
	goto dc
dk:
	pb = m.G2
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	*(*int32)(unsafe.Add(a, uint32(pc))) = 0
	pd = m.G2
	pe = m.G2
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	*(*int32)(unsafe.Add(a, uint32(pd))) = pf + 4
	pg = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = fh
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = fi
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(cK)+12)) = fk
	ph = m.G2
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = pj + 16
	kp = 0
	goto z
dd:
	oZ = m.G2
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o1 - 4
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	km = o4
	goto de
df:
	o6 = m.G0
	fj = o6 - 16
	m.G0 = fj
	*(*int32)(unsafe.Add(a, uint32(fj)+12)) = bE
	fk = fj
	goto dg
dh:
	m.StepsLeft = b - 1
	o8 = Fn9645(m, fh, fi, bE)
	a = m.M
	b = m.StepsLeft
	o9 = m.G1
	if o9 == 1 {
		goto dk
	}
	ko = o8
	goto di
dj:
	m.G0 = fk + 16
	kp = ko
	goto z
as:
	pm = *(*int32)(unsafe.Add(a, uint32(c)+240))
	kr = pm + 1
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = kr
	ks = kr
	goto at
av:
	cL = kt
	goto aw
ax:
	if cL != 0 {
		fr = cL
		goto p
	}
	pp = base.B2i32(T == 0)
	if T == 0 {
		fr = pp
		goto p
	}
	if d == 0 {
		goto A
	}
	if d&3 != 0 {
		goto A
	}
	pq = *(*int32)(unsafe.Add(a, uint32(d)))
	ku = pq & 31
dl:
	switch ku {
	case 0:
		kx = 16928396
		goto B
	case 1:
		goto dm
	case 2:
		goto dn
	case 3:
		goto do
	case 4:
		goto dp
	case 5:
		goto dq
	case 6:
		goto dr
	case 7:
		goto ds
	case 8:
		goto dt
	case 9:
		goto du
	case 10:
		goto dv
	case 11:
		goto dw
	case 12:
		goto dx
	case 13:
		goto dy
	case 14:
		goto dz
	case 15:
		goto dA
	default:
	case 17:
		goto dB
	case 18:
		goto dC
	case 19:
		goto dD
	case 20:
		goto dE
	case 21:
		goto dF
	case 22:
		goto dG
	case 26:
		goto dH
	case 28:
		goto dI
	case 29:
		goto dJ
	case 30:
		goto dK
	}
	g = 16836811
b:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = g
	cM = c + 160
	goto ay
B:
	g = kx
	goto b
dL:
	ps = *(*int32)(unsafe.Add(a, uint32(fm<<2)+uint32(_consts[68])))
	kx = ps
	goto B
A:
	fm = base.I32_rotl(d, int32(31))
	if base.B2i32(uint32(fm) <= 5)&(int32(base.Ui32(int32(43))>>(uint(fm)%32))&1) != 0 {
		goto dL
	}
	ku = d&1 | 20
	goto dl
dx:
	if d == 0 {
		goto dM
	}
	pr = *(*int32)(unsafe.Add(a, uint32(d+16)))
	kv = *(*int32)(unsafe.Add(a, uint32(pr&-2)))
	if kv != 0 {
		goto dN
	}
	kw = 16936236
dO:
	g = kw
	goto b
dJ:
	g = 16929242
	goto b
dK:
	g = 16934859
	goto b
dI:
	g = 16917376
	goto b
dH:
	g = 16921745
	goto b
dG:
	g = 16927110
	goto b
dF:
	g = 16923937
	goto b
dE:
	g = 16924130
	goto b
dD:
	g = 16928000
	goto b
dC:
	g = 16927631
	goto b
dB:
	g = 16924494
	goto b
dA:
	g = 16925202
	goto b
dz:
	g = 16913688
	goto b
dy:
	g = 16925962
	goto b
dw:
	g = 16928950
	goto b
dv:
	g = 16923946
	goto b
du:
	g = 16916356
	goto b
dt:
	g = 16925930
	goto b
ds:
	g = 16913402
	goto b
dr:
	g = 16921428
	goto b
dq:
	g = 16926342
	goto b
dp:
	g = 16916496
	goto b
do:
	g = 16928873
	goto b
dn:
	g = 16917320
	goto b
dm:
	g = 16916480
	goto b
dM:
	g = 16936236
	goto b
dN:
	kw = kv
	goto dO
az:
	ky = 0
	pu = m.G1
	if pu == 2 {
		goto dP
	}
	fn = U
	fo = 16999091
	bF = cM
	kz = ky
dQ:
	pD = m.G1
	if pD == 2 {
		goto dR
	}
	kA = ky
dS:
	pK = m.G1
	if pK == 0 {
		goto dT
	}
	fq = kz
dU:
	pM = m.G1
	kB = 0
	if base.B2i32(pM == kB)|base.B2i32(kA == kB) != 0 {
		goto dV
	}
	kC = bF
dW:
	pP = m.G1
	if pP == 0 {
		goto dX
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	kE = 1
	pZ = m.G1
	if pZ == kE {
		r = S
		s = d
		t = cM
		u = c
		v = fl
		w = V
		x = aB
		y = ag
		z = ah
		A = aw
		B = aq
		C = U
		D = X
		E = ab
		F = T
		G = Z
		H = W
		I = af
		J = aa
		K = ak
		L = ai
		N = al
		O = ac
		P = ad
		Q = ae
		R = kE
		goto g
	}
	kF = kD
	goto aA
dP:
	pv = m.G2
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(pv))) = px - 16
	py = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(py)))
	pz = *(*int32)(unsafe.Add(a, uint32(cN)))
	pA = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	pB = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	pC = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	fn = pz
	fo = pA
	bF = pB
	kz = pC
	goto dQ
dY:
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pR))) = 0
	pS = m.G2
	pT = m.G2
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	*(*int32)(unsafe.Add(a, uint32(pS))) = pU + 4
	pV = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = fn
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = fo
	*(*int32)(unsafe.Add(a, uint32(cO)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = fq
	pW = m.G2
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = pY + 16
	kD = 0
	goto C
dR:
	pE = m.G2
	pF = m.G2
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	*(*int32)(unsafe.Add(a, uint32(pE))) = pG - 4
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	kA = pJ
	goto dS
dT:
	pL = m.G0
	fp = pL - 16
	m.G0 = fp
	*(*int32)(unsafe.Add(a, uint32(fp)+12)) = bF
	fq = fp
	goto dU
dV:
	m.StepsLeft = b - 1
	pN = Fn9645(m, fn, fo, bF)
	a = m.M
	b = m.StepsLeft
	pO = m.G1
	if pO == 1 {
		goto dY
	}
	kC = pN
	goto dW
dX:
	m.G0 = fq + 16
	kD = kC
	goto C
aB:
	p1 = *(*int32)(unsafe.Add(a, uint32(c)+240))
	kG = p1 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = kG
	kH = kG
	goto aC
aD:
	kI = *(*int32)(unsafe.Add(a, uint32(d)))
	fs = kI
	cP = base.B2i32(kI&31 == 30)
	goto aE
aF:
	if cP != 0 {
		ft = fs
		goto aL
	}
	cQ = c + 232
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn4560(m, d, 2569, cQ, 0)
	a = m.M
	b = m.StepsLeft
	p5 = m.G1
	if p5 == 1 {
		r = S
		s = d
		t = cQ
		u = c
		v = cP
		w = V
		x = aB
		y = ag
		z = ah
		A = aw
		B = aq
		C = U
		D = X
		E = ab
		F = T
		G = Z
		H = W
		I = af
		J = aa
		K = ak
		L = ai
		N = al
		O = ac
		P = ad
		Q = ae
		R = 2
		goto g
	}
	goto aI
aJ:
	p7 = *(*int32)(unsafe.Add(a, uint32(d)))
	kJ = p7
	goto aK
aM:
	kK = ft & 32
	if kK != 0 {
		goto dZ
	}
d0:
	fu = *(*int32)(unsafe.Add(a, uint32(ab)))
	xl = *(*int64)(unsafe.Add(a, uint32(fu+8)))
	qa = *(*int32)(unsafe.Add(a, uint32(fu+4)))
	kL = base.I32_wrap_i64(int64(uint64(xl*base.I64_extend_i32_u(d-qa)) >> 48))
	fv = int32(1) << (uint(kL) % 32)
	kM = int32(uint32(kL)>>5)<<2 + fu
	qb = *(*int32)(unsafe.Add(a, uint32(kM+60)))
	if fv&qb == 0 {
		goto D
	}
	qc = *(*int32)(unsafe.Add(a, uint32(kM+572)))
	if fv&qc == 0 {
		goto D
	}
	qd = *(*int32)(unsafe.Add(a, uint32(c)+264))
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = qd + 1
D:
	kN = X + 16
	qe = int32(*(*uint16)(unsafe.Add(a, uint32(kN))))
	be = qe & 3
	cR = base.B2i32(kK == 0)
	bf = kN
	ax = fv
	goto aN
dZ:
	p9 = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = p9 + 1
	goto d0
aO:
	if cR != 0 {
		cT = be
		bG = cR
		goto q
	}
	kO = base.B2i32(be == 1)
	if be == 1 {
		cT = be
		bG = kO
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = d
	cS = c + 232
	fw = kO
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn4560(m, d, 2570, cS, 0)
	a = m.M
	b = m.StepsLeft
	qh = m.G1
	if qh == 1 {
		r = S
		s = d
		t = cS
		u = c
		v = fw
		w = V
		x = bf
		y = ag
		z = ah
		A = ax
		B = aq
		C = U
		D = X
		E = ab
		F = T
		G = Z
		H = W
		I = af
		J = aa
		K = ak
		L = ai
		N = al
		O = ac
		P = ad
		Q = ae
		R = 3
		goto g
	}
	goto aR
aS:
	qj = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	kP = qj & 3
	goto aT
aU:
	cU = cT
	goto aV
aW:
	if cU != 0 {
		fG = cU
		goto r
	}
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	kR = base.B2i32(kQ&1 == 0)
	if kQ&1 == 0 {
		fG = kR
		goto r
	}
	fx = kR
	goto aX
aY:
	cV = 0
	qn = m.G1
	if qn == 2 {
		goto d1
	}
	bg = d
	kS = cV
	kT = cV
	kU = cV
d2:
	qw = m.G1
	if qw == 2 {
		goto d3
	}
	fy = cV
d4:
	qD = m.G1
	if qD == 0 {
		goto d5
	}
	an = kS
	fz = kU
d6:
	qF = m.G1
	if qF == 0 {
		goto d7
	}
	fE = kT
	fF = fz
d8:
	qL = m.G1
	kY = 0
	if base.B2i32(qL == kY)|base.B2i32(fy == kY) != 0 {
		goto d9
	}
ea:
	qN = m.G1
	if qN == 0 {
		goto eb
	}
ec:
	qP = m.G1
	if base.B2i32(qP == 0)|base.B2i32(fy == 1) != 0 {
		goto ed
	}
ee:
	qR = m.G1
	if qR == 0 {
		goto ef
	}
l:
	qS = m.G1
	if qS == 0 {
		goto eg
	}
E:
	q2 = m.G1
	if q2 == 1 {
		r = S
		s = d
		t = fx
		u = c
		v = bG
		w = V
		x = bf
		y = ag
		z = ah
		A = ax
		B = aq
		C = U
		D = X
		E = ab
		F = T
		G = Z
		H = W
		I = af
		J = aa
		K = ak
		L = ai
		N = al
		O = ac
		P = ad
		Q = ae
		R = 4
		goto g
	}
	goto aZ
d1:
	qo = m.G2
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(qo))) = qq - 16
	qr = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(qr)))
	qs = *(*int32)(unsafe.Add(a, uint32(cW)))
	qt = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	qu = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	qv = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	bg = qs
	kS = qt
	kT = qv
	kU = qu
	goto d2
F:
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(qU))) = k0
	qV = m.G2
	qW = m.G2
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	*(*int32)(unsafe.Add(a, uint32(qV))) = qX + 4
	qY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = bg
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(cZ)+8)) = fF
	*(*int32)(unsafe.Add(a, uint32(cZ)+12)) = fE
	qZ = m.G2
	q0 = m.G2
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	*(*int32)(unsafe.Add(a, uint32(qZ))) = q1 + 16
	goto E
d3:
	qx = m.G2
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = qz - 4
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	fy = qC
	goto d4
d5:
	qE = m.G0
	cX = qE - 32
	m.G0 = cX
	kV = 0
	*(*int32)(unsafe.Add(a, uint32(cX)+24)) = kV
	*(*int32)(unsafe.Add(a, uint32(cX)+20)) = bg
	an = cX
	fz = base.B2i32(bg == kV)
	goto d6
d7:
	if fz != 0 {
		goto l
	}
	if bg&3 != 0 {
		goto l
	}
	kW = *(*int32)(unsafe.Add(a, _consts[2]))
	if kW != 0 {
		cY = kW
		goto m
	}
	fA = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = fA
	fB = 0
	if fA == fB {
		cY = fB
		goto m
	}
	kX = *(*int32)(unsafe.Add(a, uint32(fA+28)))
	if kX == 0 {
		cY = fB
		goto m
	}
	qG = *(*int32)(unsafe.Add(a, uint32(kX+12)))
	cY = qG
m:
	fC = cY + 156
	qH = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = 0
	*(*uint16)(unsafe.Add(a, uint32(an)+17)) = uint16(fD)
	*(*uint8)(unsafe.Add(a, uint32(an)+19)) = uint8(fD)
	qI = 1
	*(*uint8)(unsafe.Add(a, uint32(an)+16)) = uint8(qI)
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = 2537
	*(*int32)(unsafe.Add(a, uint32(fC))) = an + 8
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = an + 20
	qJ = *(*int32)(unsafe.Add(a, _consts[2]))
	if qJ == fD {
		goto eh
	}
ei:
	fE = qH
	fF = fC
	goto d8
eh:
	qK = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(an)+28)) = qK
	goto ei
d9:
	m.StepsLeft = b - 1
	Fn4562(m, bg)
	a = m.M
	b = m.StepsLeft
	qM = m.G1
	if qM == 1 {
		k0 = 0
		goto F
	}
	goto ea
eb:
	*(*int32)(unsafe.Add(a, uint32(fF))) = fE
	qO = *(*int32)(unsafe.Add(a, uint32(an)+24))
	if qO <= 0 {
		goto l
	}
	goto ec
ed:
	m.StepsLeft = b - 1
	Fn3982(m, 16882166, 0)
	a = m.M
	b = m.StepsLeft
	kZ = 1
	qQ = m.G1
	if qQ == kZ {
		k0 = kZ
		goto F
	}
	goto ee
ef:
	base.Wasm_trap_unreachable()
	for {
	}
eg:
	m.G0 = an + 32
	goto E
a0:
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	q4 = base.B2i32(k1 != 1)
	if k1 != 1 {
		a5 = d
		aD = q4
		aE = bG
		aF = bf
		aG = ax
		aH = aq
		goto h
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ab)))
	xm = *(*int64)(unsafe.Add(a, uint32(fH+8)))
	q5 = *(*int32)(unsafe.Add(a, uint32(fH+4)))
	k2 = base.I32_wrap_i64(int64(uint64(xm*base.I64_extend_i32_u(d-q5)) >> 48))
	bh = int32(1) << (uint(k2) % 32)
	fI = int32(uint32(k2)>>5)<<2 + fH
	k3 = *(*int32)(unsafe.Add(a, uint32(fI+316)))
	fJ = base.B2i32(bh&k3 == 0)
	if bh&k3 == 0 {
		a5 = d
		aD = fI
		aE = fJ
		aF = bh
		aG = ax
		aH = aq
		goto h
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(fI+828)))
	k4 = bh & q6
	if k4 != 0 {
		a5 = d
		aD = k4
		aE = fJ
		aF = bh
		aG = ax
		aH = aq
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = d
	bH = c + 232
	c0 = fJ
	c1 = bh
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn4560(m, d, 2571, bH, 0)
	a = m.M
	b = m.StepsLeft
	q8 = m.G1
	if q8 == 1 {
		r = S
		s = d
		t = bH
		u = c
		v = c0
		w = V
		x = c1
		y = ag
		z = ah
		A = ax
		B = aq
		C = U
		D = X
		E = ab
		F = T
		G = Z
		H = W
		I = af
		J = aa
		K = ak
		L = ai
		N = al
		O = ac
		P = ad
		Q = ae
		R = 5
		goto g
	}
	goto a3
a4:
	if bi != 0 {
		fO = c2
		aC = bj
		goto t
	}
	rb = base.B2i32(T|W == 0)
	if T|W == 0 {
		fO = rb
		aC = bj
		goto t
	}
	k5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = base.B2i32(W != k5)
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = base.B2i32(T != k5)
	c3 = c + 224
	goto a5
a6:
	k6 = 0
	rd = m.G1
	if rd == 2 {
		goto ej
	}
	fK = U
	fL = 16997852
	bI = c3
	k7 = k6
ek:
	rm = m.G1
	if rm == 2 {
		goto el
	}
	k8 = k6
em:
	rt = m.G1
	if rt == 0 {
		goto en
	}
	fN = k7
eo:
	rv = m.G1
	k9 = 0
	if base.B2i32(rv == k9)|base.B2i32(k8 == k9) != 0 {
		goto ep
	}
	la = bI
eq:
	ry = m.G1
	if ry == 0 {
		goto er
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	rI = m.G1
	if rI == 1 {
		r = S
		s = d
		t = c3
		u = c
		v = bi
		w = V
		x = bj
		y = ag
		z = ah
		A = at
		B = au
		C = U
		D = X
		E = ab
		F = T
		G = Z
		H = W
		I = af
		J = aa
		K = ak
		L = ai
		N = al
		O = ac
		P = ad
		Q = ae
		R = 6
		goto g
	}
	lc = lb
	goto a7
ej:
	re = m.G2
	rf = m.G2
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	*(*int32)(unsafe.Add(a, uint32(re))) = rg - 16
	rh = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(rh)))
	ri = *(*int32)(unsafe.Add(a, uint32(c4)))
	rj = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	rk = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	rl = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	fK = ri
	fL = rj
	bI = rk
	k7 = rl
	goto ek
es:
	rz = m.G2
	rA = *(*int32)(unsafe.Add(a, uint32(rz)))
	*(*int32)(unsafe.Add(a, uint32(rA))) = 0
	rB = m.G2
	rC = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = rD + 4
	rE = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(rE)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = fK
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = fL
	*(*int32)(unsafe.Add(a, uint32(c5)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(c5)+12)) = fN
	rF = m.G2
	rG = m.G2
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	*(*int32)(unsafe.Add(a, uint32(rF))) = rH + 16
	lb = 0
	goto G
el:
	rn = m.G2
	ro = m.G2
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(rn))) = rp - 4
	rq = m.G2
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	k8 = rs
	goto em
en:
	ru = m.G0
	fM = ru - 16
	m.G0 = fM
	*(*int32)(unsafe.Add(a, uint32(fM)+12)) = bI
	fN = fM
	goto eo
ep:
	m.StepsLeft = b - 1
	rw = Fn9645(m, fK, fL, bI)
	a = m.M
	b = m.StepsLeft
	rx = m.G1
	if rx == 1 {
		goto es
	}
	la = rw
	goto eq
er:
	m.G0 = fN + 16
	lb = la
	goto G
a8:
	rK = *(*int32)(unsafe.Add(a, uint32(c)+240))
	ld = rK + 1
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = ld
	rL = *(*int32)(unsafe.Add(a, uint32(d)))
	le = ld
	lf = rL
	goto a9
ba:
	rN = base.B2i32(aC&31 != 29)
	if aC&31 != 29 {
		a5 = d
		aD = rN
		aE = bi
		aF = aC
		aG = at
		aH = au
		goto h
	}
	lg = 0
	rO = *(*int32)(unsafe.Add(a, uint32(c)+248))
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = rO + 1
	c6 = base.B2i32(aC&-131 == 29)
	a4 = base.B2i32(d&3 == lg) & base.B2i32(d != lg)
	goto bb
bc:
	if c6 != 0 {
		lu = c6
		goto bi
	}
	if d == 0 {
		goto H
	}
	if d&3 != 0 {
		goto H
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(d)))
	lh = rQ & 31
et:
	switch lh {
	case 0:
		lk = 16928396
		goto I
	case 1:
		goto eu
	case 2:
		goto ev
	case 3:
		goto ew
	case 4:
		goto ex
	case 5:
		goto ey
	case 6:
		goto ez
	case 7:
		goto eA
	case 8:
		goto eB
	case 9:
		goto eC
	case 10:
		goto eD
	case 11:
		goto eE
	case 12:
		goto eF
	case 13:
		goto eG
	case 14:
		goto eH
	case 15:
		goto eI
	default:
	case 17:
		goto eJ
	case 18:
		goto eK
	case 19:
		goto eL
	case 20:
		goto eM
	case 21:
		goto eN
	case 22:
		goto eO
	case 26:
		goto eP
	case 28:
		goto eQ
	case 29:
		goto eR
	case 30:
		goto eS
	}
	h = 16836811
c:
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = h
	c7 = c + 208
	goto bd
I:
	h = lk
	goto c
eT:
	rS = *(*int32)(unsafe.Add(a, uint32(fP<<2)+uint32(_consts[68])))
	lk = rS
	goto I
H:
	fP = base.I32_rotl(d, int32(31))
	if base.B2i32(uint32(fP) <= 5)&(int32(base.Ui32(int32(43))>>(uint(fP)%32))&1) != 0 {
		goto eT
	}
	lh = d&1 | 20
	goto et
eF:
	if d == 0 {
		goto eU
	}
	rR = *(*int32)(unsafe.Add(a, uint32(d+16)))
	li = *(*int32)(unsafe.Add(a, uint32(rR&-2)))
	if li != 0 {
		goto eV
	}
	lj = 16936236
eW:
	h = lj
	goto c
eR:
	h = 16929242
	goto c
eS:
	h = 16934859
	goto c
eQ:
	h = 16917376
	goto c
eP:
	h = 16921745
	goto c
eO:
	h = 16927110
	goto c
eN:
	h = 16923937
	goto c
eM:
	h = 16924130
	goto c
eL:
	h = 16928000
	goto c
eK:
	h = 16927631
	goto c
eJ:
	h = 16924494
	goto c
eI:
	h = 16925202
	goto c
eH:
	h = 16913688
	goto c
eG:
	h = 16925962
	goto c
eE:
	h = 16928950
	goto c
eD:
	h = 16923946
	goto c
eC:
	h = 16916356
	goto c
eB:
	h = 16925930
	goto c
eA:
	h = 16913402
	goto c
ez:
	h = 16921428
	goto c
ey:
	h = 16926342
	goto c
ex:
	h = 16916496
	goto c
ew:
	h = 16928873
	goto c
ev:
	h = 16917320
	goto c
eu:
	h = 16916480
	goto c
eU:
	h = 16936236
	goto c
eV:
	lj = li
	goto eW
be:
	ll = 0
	rU = m.G1
	if rU == 2 {
		goto eX
	}
	fQ = U
	fR = 16998611
	bJ = c7
	lm = ll
eY:
	r3 = m.G1
	if r3 == 2 {
		goto eZ
	}
	ln = ll
e0:
	sa = m.G1
	if sa == 0 {
		goto e1
	}
	fT = lm
e2:
	sc = m.G1
	lo = 0
	if base.B2i32(sc == lo)|base.B2i32(ln == lo) != 0 {
		goto e3
	}
	lp = bJ
e4:
	sf = m.G1
	if sf == 0 {
		goto e5
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	sp = m.G1
	if sp == 1 {
		r = S
		s = d
		t = c7
		u = c
		v = a4
		w = V
		x = aC
		y = ag
		z = ah
		A = at
		B = au
		C = U
		D = X
		E = ab
		F = T
		G = Z
		H = W
		I = af
		J = aa
		K = ak
		L = ai
		N = al
		O = ac
		P = ad
		Q = ae
		R = 7
		goto g
	}
	lr = lq
	goto bf
eX:
	rV = m.G2
	rW = m.G2
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	*(*int32)(unsafe.Add(a, uint32(rV))) = rX - 16
	rY = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(rY)))
	rZ = *(*int32)(unsafe.Add(a, uint32(c8)))
	r0 = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	r1 = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	r2 = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	fQ = rZ
	fR = r0
	bJ = r1
	lm = r2
	goto eY
e6:
	sg = m.G2
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	*(*int32)(unsafe.Add(a, uint32(sh))) = 0
	si = m.G2
	sj = m.G2
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	*(*int32)(unsafe.Add(a, uint32(si))) = sk + 4
	sl = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(sl)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = fQ
	*(*int32)(unsafe.Add(a, uint32(c9)+4)) = fR
	*(*int32)(unsafe.Add(a, uint32(c9)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(c9)+12)) = fT
	sm = m.G2
	sn = m.G2
	so = *(*int32)(unsafe.Add(a, uint32(sn)))
	*(*int32)(unsafe.Add(a, uint32(sm))) = so + 16
	lq = 0
	goto J
eZ:
	r4 = m.G2
	r5 = m.G2
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	*(*int32)(unsafe.Add(a, uint32(r4))) = r6 - 4
	r7 = m.G2
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	ln = r9
	goto e0
e1:
	sb = m.G0
	fS = sb - 16
	m.G0 = fS
	*(*int32)(unsafe.Add(a, uint32(fS)+12)) = bJ
	fT = fS
	goto e2
e3:
	m.StepsLeft = b - 1
	sd = Fn9645(m, fQ, fR, bJ)
	a = m.M
	b = m.StepsLeft
	se = m.G1
	if se == 1 {
		goto e6
	}
	lp = sd
	goto e4
e5:
	m.G0 = fT + 16
	lq = lp
	goto J
bg:
	sr = *(*int32)(unsafe.Add(a, uint32(c)+240))
	ls = sr + 1
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = ls
	lt = ls
	goto bh
bj:
	st = *(*int32)(unsafe.Add(a, uint32(ag)))
	if a4 != 0 {
		goto e7
	}
	lv = 0
e8:
	da = lv
	db = st
	goto bk
e7:
	su = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	lv = int32(uint32(su) >> 7)
	goto e8
bl:
	m.StepsLeft = b - 1
	sw = Fn7433(m, db, d, 0)
	a = m.M
	b = m.StepsLeft
	sx = m.G1
	if sx == 1 {
		r = S
		s = d
		t = da
		u = c
		v = a4
		w = V
		x = db
		y = ag
		z = ah
		A = at
		B = au
		C = U
		D = X
		E = ab
		F = T
		G = Z
		H = W
		I = af
		J = aa
		K = ak
		L = ai
		N = al
		O = ac
		P = ad
		Q = ae
		R = 8
		goto g
	}
	fU = sw
	goto bm
bn:
	fV = base.B2i32(fU == 0)
	lw = fV ^ da
	if lw != 0 {
		a5 = d
		aD = lw
		aE = a4
		aF = fV
		aG = at
		aH = au
		goto h
	}
	if a4 != 0 {
		goto e9
	}
fa:
	lx = 16795932
fb:
	sA = *(*int32)(unsafe.Add(a, uint32(ag)))
	bK = lx
	dc = sA
	dd = fV
	goto bo
e9:
	sz = *(*int32)(unsafe.Add(a, uint32(d)))
	if sz&128 != 0 {
		lx = 16796333
		goto fb
	}
	goto fa
bp:
	m.StepsLeft = b - 1
	sC = Fn7433(m, dc, d, 0)
	a = m.M
	b = m.StepsLeft
	sD = m.G1
	if sD == 1 {
		r = S
		s = d
		t = bK
		u = c
		v = dc
		w = V
		x = dd
		y = ag
		z = ah
		A = at
		B = au
		C = U
		D = X
		E = ab
		F = T
		G = Z
		H = W
		I = af
		J = aa
		K = ak
		L = ai
		N = al
		O = ac
		P = ad
		Q = ae
		R = 9
		goto g
	}
	de = sC
	goto bq
br:
	if d == 0 {
		goto K
	}
	if d&3 != 0 {
		goto K
	}
	sF = *(*int32)(unsafe.Add(a, uint32(d)))
	ly = sF & 31
fc:
	switch ly {
	case 0:
		lB = 16928396
		goto L
	case 1:
		goto fd
	case 2:
		goto fe
	case 3:
		goto ff
	case 4:
		goto fg
	case 5:
		goto fh
	case 6:
		goto fi
	case 7:
		goto fj
	case 8:
		goto fk
	case 9:
		goto fl
	case 10:
		goto fm
	case 11:
		goto fn
	case 12:
		goto fo
	case 13:
		goto fp
	case 14:
		goto fq
	case 15:
		goto fr
	default:
	case 17:
		goto fs
	case 18:
		goto ft
	case 19:
		goto fu
	case 20:
		goto fv
	case 21:
		goto fw
	case 22:
		goto fx
	case 26:
		goto fy
	case 28:
		goto fz
	case 29:
		goto fA
	case 30:
		goto fB
	}
	i = 16836811
d:
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = i
	if de != 0 {
		goto fC
	}
	lC = 16844736
fD:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = lC
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = bK
	df = c + 192
	goto bs
L:
	i = lB
	goto d
fE:
	sH = *(*int32)(unsafe.Add(a, uint32(fW<<2)+uint32(_consts[68])))
	lB = sH
	goto L
K:
	fW = base.I32_rotl(d, int32(31))
	if base.B2i32(uint32(fW) <= 5)&(int32(base.Ui32(int32(43))>>(uint(fW)%32))&1) != 0 {
		goto fE
	}
	ly = d&1 | 20
	goto fc
fo:
	if d == 0 {
		goto fF
	}
	sG = *(*int32)(unsafe.Add(a, uint32(d+16)))
	lz = *(*int32)(unsafe.Add(a, uint32(sG&-2)))
	if lz != 0 {
		goto fG
	}
	lA = 16936236
fH:
	i = lA
	goto d
fA:
	i = 16929242
	goto d
fB:
	i = 16934859
	goto d
fz:
	i = 16917376
	goto d
fy:
	i = 16921745
	goto d
fx:
	i = 16927110
	goto d
fw:
	i = 16923937
	goto d
fv:
	i = 16924130
	goto d
fu:
	i = 16928000
	goto d
ft:
	i = 16927631
	goto d
fs:
	i = 16924494
	goto d
fr:
	i = 16925202
	goto d
fq:
	i = 16913688
	goto d
fp:
	i = 16925962
	goto d
fn:
	i = 16928950
	goto d
fm:
	i = 16923946
	goto d
fl:
	i = 16916356
	goto d
fk:
	i = 16925930
	goto d
fj:
	i = 16913402
	goto d
fi:
	i = 16921428
	goto d
fh:
	i = 16926342
	goto d
fg:
	i = 16916496
	goto d
ff:
	i = 16928873
	goto d
fe:
	i = 16917320
	goto d
fd:
	i = 16916480
	goto d
fF:
	i = 16936236
	goto d
fG:
	lA = lz
	goto fH
fC:
	lC = 16844740
	goto fD
bt:
	lD = 0
	sJ = m.G1
	if sJ == 2 {
		goto fI
	}
	fX = U
	fY = 16999017
	bL = df
	lE = lD
fJ:
	sS = m.G1
	if sS == 2 {
		goto fK
	}
	lF = lD
fL:
	sZ = m.G1
	if sZ == 0 {
		goto fM
	}
	f0 = lE
fN:
	s1 = m.G1
	lG = 0
	if base.B2i32(s1 == lG)|base.B2i32(lF == lG) != 0 {
		goto fO
	}
	lH = bL
fP:
	s4 = m.G1
	if s4 == 0 {
		goto fQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	te = m.G1
	if te == 1 {
		r = S
		s = df
		t = bK
		u = c
		v = de
		w = V
		x = dd
		y = ag
		z = ah
		A = at
		B = au
		C = U
		D = X
		E = ab
		F = T
		G = Z
		H = W
		I = af
		J = aa
		K = ak
		L = ai
		N = al
		O = ac
		P = ad
		Q = ae
		R = 10
		goto g
	}
	lJ = lI
	goto bu
fI:
	sK = m.G2
	sL = m.G2
	sM = *(*int32)(unsafe.Add(a, uint32(sL)))
	*(*int32)(unsafe.Add(a, uint32(sK))) = sM - 16
	sN = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(sN)))
	sO = *(*int32)(unsafe.Add(a, uint32(dg)))
	sP = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	sQ = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	sR = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	fX = sO
	fY = sP
	bL = sQ
	lE = sR
	goto fJ
fR:
	s5 = m.G2
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	*(*int32)(unsafe.Add(a, uint32(s6))) = 0
	s7 = m.G2
	s8 = m.G2
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	*(*int32)(unsafe.Add(a, uint32(s7))) = s9 + 4
	ta = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(ta)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = fX
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = fY
	*(*int32)(unsafe.Add(a, uint32(dh)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(dh)+12)) = f0
	tb = m.G2
	tc = m.G2
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	*(*int32)(unsafe.Add(a, uint32(tb))) = td + 16
	lI = 0
	goto M
fK:
	sT = m.G2
	sU = m.G2
	sV = *(*int32)(unsafe.Add(a, uint32(sU)))
	*(*int32)(unsafe.Add(a, uint32(sT))) = sV - 4
	sW = m.G2
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	sY = *(*int32)(unsafe.Add(a, uint32(sX)))
	lF = sY
	goto fL
fM:
	s0 = m.G0
	fZ = s0 - 16
	m.G0 = fZ
	*(*int32)(unsafe.Add(a, uint32(fZ)+12)) = bL
	f0 = fZ
	goto fN
fO:
	m.StepsLeft = b - 1
	s2 = Fn9645(m, fX, fY, bL)
	a = m.M
	b = m.StepsLeft
	s3 = m.G1
	if s3 == 1 {
		goto fR
	}
	lH = s2
	goto fP
fQ:
	m.G0 = f0 + 16
	lI = lH
	goto M
bv:
	tg = *(*int32)(unsafe.Add(a, uint32(c)+240))
	lK = tg + 1
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = lK
	lL = lK
	goto bw
bx:
	di = ah + af
	lM = base.B2i32(aa != di)
	if aa != di {
		jW = lM
		jX = aD
		jY = aE
		jZ = aF
		ah = di
		j0 = aG
		j1 = aH
		j2 = ab
		j3 = T
		j4 = W
		j5 = ai
		goto aj
	}
	lN = lM
	lO = di
	goto by
bz:
	tj = *(*int32)(unsafe.Add(a, uint32(Z)))
	lP = tj
	goto bA
bC:
	lQ = V + 1
	if dj != 0 {
		bd = dj
		jO = f1
		e4 = f2
		V = lQ
		e5 = f3
		cp = f4
		cq = f5
		cr = f6
		cs = f7
		ct = f8
		cu = f9
		cv = ga
		cw = gb
		e6 = af
		e7 = aa
		cx = gc
		cy = gd
		cz = ge
		goto ae
	}
	lR = lQ
	goto bD
bE:
	tm = *(*int32)(unsafe.Add(a, _consts[1]))
	tn = *(*int32)(unsafe.Add(a, _consts[2]))
	a6 = tn
	aI = tm
	goto bF
bG:
	if a6 == 0 {
		goto fS
	}
fT:
	tq = *(*int32)(unsafe.Add(a, uint32(aI+584)))
	if tq != 0 {
		dk = aI
		goto n
	}
	tr = *(*int32)(unsafe.Add(a, _consts[69]))
	if tr != 0 {
		dk = aI
		goto n
	}
	ts = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if ts&1 != 0 {
		dk = aI
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aI+32)))
	tt = base.B2i32(bk == 0)
	if bk == 0 {
		b5 = a6
		bm = bk
		bn = tt
		goto i
	}
	lS = *(*int32)(unsafe.Add(a, uint32(bk+332)))
	tu = base.B2i32(lS == 0)
	if lS == 0 {
		b5 = a6
		bm = bk
		bn = tu
		goto i
	}
	dk = bk
n:
	if a6 != 0 {
		bl = a6
		dm = dk
		goto fU
	}
fV:
	b2 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = b2
	dl = 0
	tv = base.B2i32(b2 == dl)
	if b2 == dl {
		b4 = dl
		dn = b2
		do = tv
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+28)))
	tw = base.B2i32(b3 == 0)
	if b3 == 0 {
		b4 = dl
		dn = b3
		do = tw
		goto j
	}
	tx = *(*int32)(unsafe.Add(a, uint32(b3+12)))
	bl = tx
	dm = b3
fU:
	ty = base.B2i32(bl == 0)
	if bl == 0 {
		b4 = bl
		dn = dm
		do = ty
		goto j
	}
	gi = *(*int32)(unsafe.Add(a, _consts[3]))
	if gi != 0 {
		b4 = bl
		dn = dm
		do = gi
		goto j
	}
	tz = *(*int32)(unsafe.Add(a, uint32(bl+328)))
	dp = dm
	dq = gi
	gj = tz
fW:
	tH = base.B2i32(gj != S)
	if gj != S {
		b5 = tH
		bm = dp
		bn = dq
		goto i
	}
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(S+16))))
	lW = tI & 128
	if lW != 0 {
		b5 = lW
		bm = dp
		bn = dq
		goto i
	}
	dr = c + 232
	gk = dp
	gl = dq
	goto bH
j:
	tA = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if tA == 1 {
		goto fX
	}
fY:
	if b4 == 0 {
		goto fZ
	}
	lU = b4 + 328
f0:
	tG = *(*int32)(unsafe.Add(a, uint32(lU)))
	lV = tG
f1:
	dp = dn
	dq = do
	gj = lV
	goto fW
fS:
	tp = *(*int32)(unsafe.Add(a, uint32(aI+24)))
	if tp != 1 {
		goto fV
	}
	goto fT
fX:
	tB = *(*int32)(unsafe.Add(a, _consts[1]))
	lT = tB + 616
	tC = *(*int32)(unsafe.Add(a, uint32(lT)))
	if tC != 0 {
		lU = lT
		goto f0
	}
	goto fY
fZ:
	tD = *(*int32)(unsafe.Add(a, _consts[1]))
	tE = *(*int32)(unsafe.Add(a, uint32(tD+32)))
	tF = *(*int32)(unsafe.Add(a, uint32(tE+328)))
	lV = tF
	goto f1
bI:
	m.StepsLeft = b - 1
	Fn4567(m, 2572, dr)
	a = m.M
	b = m.StepsLeft
	tK = m.G1
	if tK == 1 {
		r = S
		s = dr
		t = gk
		u = c
		v = bM
		w = gl
		x = bN
		y = bO
		z = bP
		A = bQ
		B = bR
		C = bS
		D = bT
		E = bU
		F = bV
		G = Z
		H = bW
		I = bX
		J = bY
		K = bZ
		L = b0
		N = b1
		O = ac
		P = ad
		Q = ae
		R = 11
		goto g
	}
	goto bJ
bK:
	tM = *(*int32)(unsafe.Add(a, uint32(c)+240))
	ds = tM
	goto bL
bM:
	if ds != 0 {
		hs = S
		ht = ds
		hu = bm
		hv = bM
		hw = bn
		hx = bN
		hy = bO
		hz = bP
		hA = bQ
		hB = bR
		hC = bS
		hD = bT
		hE = bU
		hF = bV
		hG = Z
		hH = bW
		hI = bX
		hJ = bY
		hK = bZ
		hL = b0
		hM = b1
		hN = ac
		hO = ad
		hP = ae
		goto bY
	}
	tO = *(*int32)(unsafe.Add(a, _consts[66]))
	lX = 0
	am = tO
	ao = S + 1400
	goto bN
bP:
	gE = ay*88 + dt + 80
	l3 = *(*int32)(unsafe.Add(a, uint32(gE)))
	du = base.B2i32(l3 == gE)
	gF = l3
	aj = gE
	goto bQ
bR:
	l4 = tQ
	goto bS
bT:
	a7 = dt
	l5 = du
	dv = gm
	dw = gn
	l6 = gp
	b6 = gq
	Y = gF
	b7 = gr
	b8 = gs
	gG = gt
	b9 = gu
	ca = gv
	cb = gw
	cc = gx
	dx = gy
	dy = gz
	cd = gA
	ce = gB
	cf = gC
	l7 = gD
f2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tR = m.G1
	if tR == 0 {
		goto f3
	}
	gH = l5
	dz = l6
	az = l7
f4:
	tS = m.G1
	if dz != 0 {
		goto f5
	}
	ma = 1
f6:
	if ma != 0 {
		goto f7
	}
	mo = gH
	gP = dz
f8:
	ux = m.G1
	if ux == 0 {
		goto f9
	}
	dE = mo
	aJ = gG
ga:
	uy = m.G1
	if uy == 0 {
		goto gb
	}
	dF = dE
	gR = dv
	gS = dw
	bo = gP
	aK = dx
	av = dy
gc:
	uA = m.G1
	if uA == 0 {
		goto gd
	}
	dI = dF
	bp = gR
	bq = gS
	aL = b6
	br = b7
	a8 = b8
	bs = b9
	aM = ca
	bt = cb
	bu = cc
	a9 = cd
	bv = ce
	bw = cf
ge:
	uH = m.G1
	if uH == 0 {
		goto gf
	}
	mJ = dI
gg:
	mK = a7
	mL = mJ
	ap = bo
gh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uI = m.G1
	if uI == 0 {
		goto gi
	}
	dJ = mK
	ci = mL
gj:
	uL = m.G1
	if uL == 0 {
		goto gk
	}
	dK = dJ
gl:
	uP = m.G1
	if base.B2i32(uP == 0)|base.B2i32(o == 13) != 0 {
		goto gm
	}
	mX = dK
gn:
	mY = mX
gp:
	vm = m.G1
	if vm == 0 {
		goto gq
	}
	m0 = mY
	g5 = ap
gr:
	vn = m.G1
	if vn == 0 {
		goto gs
	}
	dO = m0
gt:
	vo = m.G1
	if base.B2i32(vo == 0)|base.B2i32(o == 14) != 0 {
		goto gu
	}
gv:
	vq = m.G1
	if vq == 0 {
		goto gw
	}
	ck = dO
	g6 = ci
	cl = g5
N:
	vr = m.G1
	if vr == 0 {
		goto gx
	}
	m3 = g6
gy:
	dP = ck
	g7 = m3
	dQ = bp
	bx = bq
	g8 = cl
	dR = aL
	dS = br
	dT = a8
	dU = bs
	dV = aM
	dW = bt
	dX = bu
	dY = a9
	dZ = bv
	d0 = bw
O:
	vs = m.G1
	if vs == 0 {
		goto gz
	}
	m5 = g7
	m6 = g8
gA:
	g9 = dP
	m7 = m5
	ha = dQ
	hb = bx
	hc = m6
	hd = dR
	he = dS
	hf = dT
	hg = dU
	hh = dV
	hi = dW
	hj = dX
	hk = aK
	hl = av
	hm = dY
	hn = dZ
	ho = d0
gB:
	vt = m.G1
	if vt == 0 {
		goto gC
	}
	m9 = m7
	na = Y
gD:
	e = g9
	nb = m9
	hp = ha
	aN = hb
	aO = hc
	aP = hd
	aQ = na
	by = he
	aR = hf
	aS = aJ
	aT = hg
	aU = hh
	aV = hi
	aW = hj
	aX = hk
	aY = hl
	aZ = hm
	a0 = hn
	a1 = ho
	a2 = az
	goto bU
f3:
	l8 = Y - 52
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	gH = l9
	dz = base.B2i32(l9 == 0)
	az = l8
	goto f4
f5:
	ma = tS
	goto f6
f7:
	ar = gH
	mb = dz
gE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tT = m.G1
	if tT == 0 {
		goto gF
	}
	dA = mb
gG:
	tV = m.G1
	if tV == 0 {
		goto gH
	}
	dB = dA
gI:
	tZ = m.G1
	if base.B2i32(tZ == 0)|base.B2i32(o == 12) != 0 {
		goto gJ
	}
	mm = dB
gK:
	gN = mm
gL:
	uw = m.G1
	if uw == 0 {
		goto gM
	}
	mn = ar
gN:
	mo = mn
	gP = gN
	goto f8
gF:
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	dA = base.B2i32(tU&31 == 0)
	goto gG
gH:
	if dA != 0 {
		gN = dA
		goto gL
	}
	if ar == 0 {
		goto P
	}
	if ar&3 != 0 {
		goto P
	}
	tW = *(*int32)(unsafe.Add(a, uint32(ar)))
	mc = tW & 31
gO:
	switch mc {
	case 0:
		mf = 16928396
		goto Q
	case 1:
		goto gP
	case 2:
		goto gQ
	case 3:
		goto gR
	case 4:
		goto gS
	case 5:
		goto gT
	case 6:
		goto gU
	case 7:
		goto gV
	case 8:
		goto gW
	case 9:
		goto gX
	case 10:
		goto gY
	case 11:
		goto gZ
	case 12:
		goto g0
	case 13:
		goto g1
	case 14:
		goto g2
	case 15:
		goto g3
	default:
	case 17:
		goto g4
	case 18:
		goto g5
	case 19:
		goto g6
	case 20:
		goto g7
	case 21:
		goto g8
	case 22:
		goto g9
	case 26:
		goto ha
	case 28:
		goto hb
	case 29:
		goto hc
	case 30:
		goto hd
	}
	j = 16836811
e:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = j
	dB = c + 144
	goto gI
Q:
	j = mf
	goto e
he:
	tY = *(*int32)(unsafe.Add(a, uint32(gI<<2)+uint32(_consts[68])))
	mf = tY
	goto Q
P:
	gI = base.I32_rotl(ar, int32(31))
	if base.B2i32(uint32(gI) <= 5)&(int32(base.Ui32(int32(43))>>(uint(gI)%32))&1) != 0 {
		goto he
	}
	mc = ar&1 | 20
	goto gO
g0:
	if ar == 0 {
		goto hf
	}
	tX = *(*int32)(unsafe.Add(a, uint32(ar+16)))
	md = *(*int32)(unsafe.Add(a, uint32(tX&-2)))
	if md != 0 {
		goto hg
	}
	me = 16936236
hh:
	j = me
	goto e
hc:
	j = 16929242
	goto e
hd:
	j = 16934859
	goto e
hb:
	j = 16917376
	goto e
ha:
	j = 16921745
	goto e
g9:
	j = 16927110
	goto e
g8:
	j = 16923937
	goto e
g7:
	j = 16924130
	goto e
g6:
	j = 16928000
	goto e
g5:
	j = 16927631
	goto e
g4:
	j = 16924494
	goto e
g3:
	j = 16925202
	goto e
g2:
	j = 16913688
	goto e
g1:
	j = 16925962
	goto e
gZ:
	j = 16928950
	goto e
gY:
	j = 16923946
	goto e
gX:
	j = 16916356
	goto e
gW:
	j = 16925930
	goto e
gV:
	j = 16913402
	goto e
gU:
	j = 16921428
	goto e
gT:
	j = 16926342
	goto e
gS:
	j = 16916496
	goto e
gR:
	j = 16928873
	goto e
gQ:
	j = 16917320
	goto e
gP:
	j = 16916480
	goto e
hf:
	j = 16936236
	goto e
hg:
	me = md
	goto hh
gJ:
	mg = 0
	t0 = m.G1
	if t0 == 2 {
		goto hi
	}
	gJ = am
	gK = 16998720
	cg = dB
	mh = mg
hj:
	t9 = m.G1
	if t9 == 2 {
		goto hk
	}
	mi = mg
hl:
	ug = m.G1
	if ug == 0 {
		goto hm
	}
	gM = mh
hn:
	ui = m.G1
	mj = 0
	if base.B2i32(ui == mj)|base.B2i32(mi == mj) != 0 {
		goto ho
	}
	mk = cg
hp:
	ul = m.G1
	if ul == 0 {
		goto hq
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	uv = m.G1
	if uv == 1 {
		r = a7
		s = ar
		t = dv
		u = c
		v = dw
		w = dB
		x = b6
		y = Y
		z = b7
		A = b8
		B = ay
		C = gG
		D = b9
		E = ca
		F = cb
		G = am
		H = cc
		I = dx
		J = dy
		K = cd
		L = ce
		N = cf
		O = az
		P = aj
		Q = ao
		R = 12
		goto g
	}
	mm = ml
	goto gK
hi:
	t1 = m.G2
	t2 = m.G2
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)))
	*(*int32)(unsafe.Add(a, uint32(t1))) = t3 - 16
	t4 = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(t4)))
	t5 = *(*int32)(unsafe.Add(a, uint32(dC)))
	t6 = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	t7 = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	t8 = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	gJ = t5
	gK = t6
	cg = t7
	mh = t8
	goto hj
hr:
	um = m.G2
	un = *(*int32)(unsafe.Add(a, uint32(um)))
	*(*int32)(unsafe.Add(a, uint32(un))) = 0
	uo = m.G2
	up = m.G2
	uq = *(*int32)(unsafe.Add(a, uint32(up)))
	*(*int32)(unsafe.Add(a, uint32(uo))) = uq + 4
	ur = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(ur)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = gJ
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = gK
	*(*int32)(unsafe.Add(a, uint32(dD)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(dD)+12)) = gM
	us = m.G2
	ut = m.G2
	uu = *(*int32)(unsafe.Add(a, uint32(ut)))
	*(*int32)(unsafe.Add(a, uint32(us))) = uu + 16
	ml = 0
	goto R
hk:
	ua = m.G2
	ub = m.G2
	uc = *(*int32)(unsafe.Add(a, uint32(ub)))
	*(*int32)(unsafe.Add(a, uint32(ua))) = uc - 4
	ud = m.G2
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	uf = *(*int32)(unsafe.Add(a, uint32(ue)))
	mi = uf
	goto hl
hm:
	uh = m.G0
	gL = uh - 16
	m.G0 = gL
	*(*int32)(unsafe.Add(a, uint32(gL)+12)) = cg
	gM = gL
	goto hn
ho:
	m.StepsLeft = b - 1
	uj = Fn9645(m, gJ, gK, cg)
	a = m.M
	b = m.StepsLeft
	uk = m.G1
	if uk == 1 {
		goto hr
	}
	mk = uj
	goto hp
hq:
	m.G0 = gM + 16
	ml = mk
	goto R
gM:
	gO = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	if gO != 0 {
		ar = gO
		mb = gN
		goto gE
	}
	mn = gO
	goto gN
f9:
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(Y-24))))
	dE = mp & 2
	aJ = mp
	goto ga
gb:
	if dE != 0 {
		g9 = a7
		m7 = dE
		ha = dv
		hb = dw
		hc = gP
		hd = b6
		he = b7
		hf = b8
		hg = b9
		hh = ca
		hi = cb
		hj = cc
		hk = dx
		hl = dy
		hm = cd
		hn = ce
		ho = cf
		goto gB
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(Y-48)))
	mq = Y - 36
	mr = int32(*(*int16)(unsafe.Add(a, uint32(mq))))
	uz = int32(*(*uint16)(unsafe.Add(a, uint32(Y-34))))
	ms = gQ + mr*uz
	dF = base.B2i32(uint32(ms) <= uint32(gQ))
	gR = mq
	gS = 0
	bo = gQ
	aK = mr
	av = ms
	goto gc
gd:
	if dF != 0 {
		dP = a7
		g7 = dF
		dQ = gR
		bx = gS
		g8 = bo
		dR = b6
		dS = b7
		dT = b8
		dU = b9
		dV = ca
		dW = cb
		dX = cc
		dY = cd
		dZ = ce
		d0 = cf
		goto O
	}
	mt = Y + 776
	mu = Y + 8
	mv = Y + 520
	dG = 0
	ch = bo
	mw = dG
	mx = dG
	my = dG
	gT = dG
hs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mz = *(*int32)(unsafe.Add(a, uint32(ch&-65536)))
	xn = *(*int64)(unsafe.Add(a, uint32(mz+8)))
	uB = *(*int32)(unsafe.Add(a, uint32(mz+4)))
	mA = base.I32_wrap_i64(int64(uint64(xn*base.I64_extend_i32_u(ch-uB)) >> 48))
	gU = int32(1) << (uint(mA) % 32)
	dH = int32(uint32(mA)>>5) << 2
	uC = *(*int32)(unsafe.Add(a, uint32(mt+dH)))
	gV = gU & uC
	mB = base.B2i32(gV != 0)
	uD = *(*int32)(unsafe.Add(a, uint32(ch)))
	mC = base.B2i32(uD&31 == 29)
	uE = *(*int32)(unsafe.Add(a, uint32(dH+mv)))
	if uE&gU != 0 {
		goto ht
	}
	mF = dH
	gW = gT
hu:
	mG = mw + mC
	if gV != 0 {
		goto hv
	}
	gX = mx
hw:
	mH = my + mB
	gY = ch + aK
	uF = base.B2i32(uint32(gY) < uint32(av))
	if uint32(gY) < uint32(av) {
		ch = gY
		mw = mG
		mx = gX
		my = mH
		gT = gW
		goto hs
	}
	uG = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	dI = uG
	bp = uF
	bq = mG
	aL = gX
	br = mF
	a8 = mH
	bs = mv
	aM = gW
	bt = mB
	bu = mC
	a9 = mt
	bv = gV
	bw = mu
	goto ge
ht:
	mD = *(*int32)(unsafe.Add(a, uint32(dH+mu)))
	if mD&gU != 0 {
		goto hx
	}
	mE = gT
hy:
	mF = mD
	gW = mE
	goto hu
hx:
	mE = 1
	goto hy
hv:
	gX = 1
	goto hw
gf:
	if dI != 0 {
		ck = a7
		g6 = dI
		cl = bo
		goto N
	}
	mI = base.B2i32(aL == 0)
	if aL == 0 {
		ck = a7
		g6 = mI
		cl = bo
		goto N
	}
	mJ = mI
	goto gg
gi:
	mM = *(*int32)(unsafe.Add(a, uint32(ap&-65536)))
	xo = *(*int64)(unsafe.Add(a, uint32(mM+8)))
	uJ = *(*int32)(unsafe.Add(a, uint32(mM+4)))
	gZ = base.I32_wrap_i64(int64(uint64(xo*base.I64_extend_i32_u(ap-uJ)) >> 48))
	uK = *(*int32)(unsafe.Add(a, uint32(a9+int32(uint32(gZ)>>3)&8188)))
	dJ = base.B2i32(int32(uint32(uK)>>(uint(gZ)%32))&1 == 0)
	ci = gZ
	goto gj
gk:
	if dJ != 0 {
		mY = dJ
		goto gp
	}
	if ap == 0 {
		goto S
	}
	if ap&3 != 0 {
		goto S
	}
	uM = *(*int32)(unsafe.Add(a, uint32(ap)))
	mN = uM & 31
hz:
	switch mN {
	case 0:
		mQ = 16928396
		goto T
	case 1:
		goto hA
	case 2:
		goto hB
	case 3:
		goto hC
	case 4:
		goto hD
	case 5:
		goto hE
	case 6:
		goto hF
	case 7:
		goto hG
	case 8:
		goto hH
	case 9:
		goto hI
	case 10:
		goto hJ
	case 11:
		goto hK
	case 12:
		goto hL
	case 13:
		goto hM
	case 14:
		goto hN
	case 15:
		goto hO
	default:
	case 17:
		goto hP
	case 18:
		goto hQ
	case 19:
		goto hR
	case 20:
		goto hS
	case 21:
		goto hT
	case 22:
		goto hU
	case 26:
		goto hV
	case 28:
		goto hW
	case 29:
		goto hX
	case 30:
		goto hY
	}
	k = 16836811
f:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = k
	dK = c + 128
	goto gl
T:
	k = mQ
	goto f
hZ:
	uO = *(*int32)(unsafe.Add(a, uint32(g0<<2)+uint32(_consts[68])))
	mQ = uO
	goto T
S:
	g0 = base.I32_rotl(ap, int32(31))
	if base.B2i32(uint32(g0) <= 5)&(int32(base.Ui32(int32(43))>>(uint(g0)%32))&1) != 0 {
		goto hZ
	}
	mN = ap&1 | 20
	goto hz
hL:
	if ap == 0 {
		goto h0
	}
	uN = *(*int32)(unsafe.Add(a, uint32(ap+16)))
	mO = *(*int32)(unsafe.Add(a, uint32(uN&-2)))
	if mO != 0 {
		goto h1
	}
	mP = 16936236
h2:
	k = mP
	goto f
hX:
	k = 16929242
	goto f
hY:
	k = 16934859
	goto f
hW:
	k = 16917376
	goto f
hV:
	k = 16921745
	goto f
hU:
	k = 16927110
	goto f
hT:
	k = 16923937
	goto f
hS:
	k = 16924130
	goto f
hR:
	k = 16928000
	goto f
hQ:
	k = 16927631
	goto f
hP:
	k = 16924494
	goto f
hO:
	k = 16925202
	goto f
hN:
	k = 16913688
	goto f
hM:
	k = 16925962
	goto f
hK:
	k = 16928950
	goto f
hJ:
	k = 16923946
	goto f
hI:
	k = 16916356
	goto f
hH:
	k = 16925930
	goto f
hG:
	k = 16913402
	goto f
hF:
	k = 16921428
	goto f
hE:
	k = 16926342
	goto f
hD:
	k = 16916496
	goto f
hC:
	k = 16928873
	goto f
hB:
	k = 16917320
	goto f
hA:
	k = 16916480
	goto f
h0:
	k = 16936236
	goto f
h1:
	mP = mO
	goto h2
gm:
	mR = 0
	uQ = m.G1
	if uQ == 2 {
		goto h3
	}
	g1 = am
	g2 = 16998596
	cj = dK
	mS = mR
h4:
	uZ = m.G1
	if uZ == 2 {
		goto h5
	}
	mT = mR
h6:
	u6 = m.G1
	if u6 == 0 {
		goto h7
	}
	g4 = mS
h8:
	u8 = m.G1
	mU = 0
	if base.B2i32(u8 == mU)|base.B2i32(mT == mU) != 0 {
		goto h9
	}
	mV = cj
ia:
	vb = m.G1
	if vb == 0 {
		goto ib
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	vl = m.G1
	if vl == 1 {
		r = dK
		s = ci
		t = bp
		u = c
		v = bq
		w = ap
		x = aL
		y = Y
		z = br
		A = a8
		B = ay
		C = aJ
		D = bs
		E = aM
		F = bt
		G = am
		H = bu
		I = aK
		J = av
		K = a9
		L = bv
		N = bw
		O = az
		P = aj
		Q = ao
		R = 13
		goto g
	}
	mX = mW
	goto gn
h3:
	uR = m.G2
	uS = m.G2
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	*(*int32)(unsafe.Add(a, uint32(uR))) = uT - 16
	uU = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(uU)))
	uV = *(*int32)(unsafe.Add(a, uint32(dL)))
	uW = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	uX = *(*int32)(unsafe.Add(a, uint32(dL)+8))
	uY = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	g1 = uV
	g2 = uW
	cj = uX
	mS = uY
	goto h4
ic:
	vc = m.G2
	vd = *(*int32)(unsafe.Add(a, uint32(vc)))
	*(*int32)(unsafe.Add(a, uint32(vd))) = 0
	ve = m.G2
	vf = m.G2
	vg = *(*int32)(unsafe.Add(a, uint32(vf)))
	*(*int32)(unsafe.Add(a, uint32(ve))) = vg + 4
	vh = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(vh)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = g1
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = g2
	*(*int32)(unsafe.Add(a, uint32(dM)+8)) = cj
	*(*int32)(unsafe.Add(a, uint32(dM)+12)) = g4
	vi = m.G2
	vj = m.G2
	vk = *(*int32)(unsafe.Add(a, uint32(vj)))
	*(*int32)(unsafe.Add(a, uint32(vi))) = vk + 16
	mW = 0
	goto U
h5:
	u0 = m.G2
	u1 = m.G2
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)))
	*(*int32)(unsafe.Add(a, uint32(u0))) = u2 - 4
	u3 = m.G2
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)))
	u5 = *(*int32)(unsafe.Add(a, uint32(u4)))
	mT = u5
	goto h6
h7:
	u7 = m.G0
	g3 = u7 - 16
	m.G0 = g3
	*(*int32)(unsafe.Add(a, uint32(g3)+12)) = cj
	g4 = g3
	goto h8
h9:
	m.StepsLeft = b - 1
	u9 = Fn9645(m, g1, g2, cj)
	a = m.M
	b = m.StepsLeft
	va = m.G1
	if va == 1 {
		goto ic
	}
	mV = u9
	goto ia
ib:
	m.G0 = g4 + 16
	mW = mV
	goto U
gq:
	dN = ap + aK
	mZ = base.B2i32(uint32(dN) < uint32(av))
	if uint32(dN) < uint32(av) {
		mK = mZ
		mL = ci
		ap = dN
		goto gh
	}
	m0 = mZ
	g5 = dN
	goto gr
gs:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 17012021
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = a8
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = az
	dO = c + 112
	goto gt
gu:
	m.StepsLeft = b - 1
	Fn3982(m, 16819040, dO)
	a = m.M
	b = m.StepsLeft
	vp = m.G1
	if vp == 1 {
		r = dO
		s = ci
		t = bp
		u = c
		v = bq
		w = g5
		x = aL
		y = Y
		z = br
		A = a8
		B = ay
		C = aJ
		D = bs
		E = aM
		F = bt
		G = am
		H = bu
		I = aK
		J = av
		K = a9
		L = bv
		N = bw
		O = az
		P = aj
		Q = ao
		R = 14
		goto g
	}
	goto gv
gw:
	base.Wasm_trap_unreachable()
	for {
	}
gx:
	m1 = aJ & 4
	if m1 != 0 {
		dP = ck
		g7 = m1
		dQ = bp
		bx = bq
		g8 = cl
		dR = aL
		dS = br
		dT = a8
		dU = bs
		dV = aM
		dW = bt
		dX = bu
		dY = a9
		dZ = bv
		d0 = bw
		goto O
	}
	m2 = base.B2i32(aM == 1)
	if aM == 1 {
		nC = ck
		hQ = m2
		hR = bp
		bz = c
		hS = bq
		hT = cl
		hU = aL
		hV = o
		hW = Y
		hX = br
		hY = a8
		hZ = ay
		h0 = aJ
		h1 = bs
		h2 = aM
		h3 = bt
		h4 = am
		h5 = bu
		h6 = aK
		h7 = av
		h8 = a9
		h9 = bv
		ia = bw
		d6 = az
		ib = aj
		ic = ao
		goto b2
	}
	m3 = m2
	goto gy
gz:
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(Y-30))))
	m4 = base.B2i32(bx != d1)
	if bx != d1 {
		nD = dP
		d8 = d1
		id = dQ
		bb = c
		d9 = bx
		ie = m4
		ig = dR
		ih = o
		ii = Y
		ij = dS
		ik = dT
		il = ay
		im = aJ
		in = dU
		io = dV
		ip = dW
		iq = am
		ir = dX
		is = aK
		it = av
		iu = dY
		iv = dZ
		iw = d0
		ea = az
		ix = aj
		iy = ao
		goto b8
	}
	m5 = d1
	m6 = m4
	goto gA
gC:
	d2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	m8 = base.B2i32(aj != d2)
	if aj != d2 {
		a7 = g9
		l5 = m8
		dv = ha
		dw = hb
		l6 = hc
		b6 = hd
		Y = d2
		b7 = he
		b8 = hf
		gG = aJ
		b9 = hg
		ca = hh
		cb = hi
		cc = hj
		dx = hk
		dy = hl
		cd = hm
		ce = hn
		cf = ho
		l7 = az
		goto f2
	}
	m9 = m8
	na = d2
	goto gD
bV:
	d3 = ay + 1
	nc = base.B2i32(d3 != 5)
	if d3 != 5 {
		dt = e
		lY = nc
		gm = hp
		gn = aN
		gp = aO
		gq = aP
		lZ = aQ
		gr = by
		gs = aR
		ay = d3
		gt = aS
		gu = aT
		gv = aU
		gw = aV
		gx = aW
		gy = aX
		gz = aY
		gA = aZ
		gB = a0
		gC = a1
		gD = a2
		l2 = aj
		goto bO
	}
	nd = nc
	ba = d3
	goto bW
bX:
	vw = *(*int32)(unsafe.Add(a, uint32(e+1340)))
	if vw != 0 {
		goto o
	}
	vx = *(*int32)(unsafe.Add(a, uint32(e+476)))
	if vx != 0 {
		goto o
	}
	vy = *(*int32)(unsafe.Add(a, _consts[2]))
	if vy == 0 {
		goto o
	}
	ne = *(*int32)(unsafe.Add(a, uint32(c)+244))
	nf = *(*int32)(unsafe.Add(a, uint32(e+392)))
	ng = *(*int32)(unsafe.Add(a, uint32(e+304)))
	nh = *(*int32)(unsafe.Add(a, uint32(e+216)))
	ni = *(*int32)(unsafe.Add(a, uint32(e+128)))
	nj = *(*int32)(unsafe.Add(a, uint32(e+40)))
	hq = *(*int32)(unsafe.Add(a, uint32(e+400)))
	nk = *(*int32)(unsafe.Add(a, uint32(e+312)))
	nl = *(*int32)(unsafe.Add(a, uint32(e+224)))
	nm = *(*int32)(unsafe.Add(a, uint32(e+136)))
	nn = *(*int32)(unsafe.Add(a, uint32(e+48)))
	no = *(*int32)(unsafe.Add(a, uint32(e+396)))
	np = *(*int32)(unsafe.Add(a, uint32(e+308)))
	nq = *(*int32)(unsafe.Add(a, uint32(e+220)))
	nr = *(*int32)(unsafe.Add(a, uint32(e+132)))
	ns = *(*int32)(unsafe.Add(a, uint32(e+44)))
	vz = base.B2i32(ne != nf+(ng+(nh+(ni+nj)))-(hq+(nk+(nl+(nm+(nn+(no+(np+(nq+(nr+ns))))))))))
	if ne != nf+(ng+(nh+(ni+nj)))-(hq+(nk+(nl+(nm+(nn+(no+(np+(nq+(nr+ns))))))))) {
		l = e
		nE = vz
		ec = hq
		as = c
		ed = aN
		ee = aO
		ef = aP
		eg = o
		eh = aQ
		ei = by
		ej = aR
		ek = ba
		el = aS
		em = aT
		en = aU
		eo = aV
		cm = am
		ep = aW
		eq = aX
		er = aY
		es = aZ
		et = a0
		eu = a1
		ev = a2
		ew = aj
		ex = ao
		goto ce
	}
o:
	vA = int32(*(*uint16)(unsafe.Add(a, uint32(e+16))))
	if vA&3 != 1 {
		goto id
	}
ie:
	vB = *(*int32)(unsafe.Add(a, uint32(e+476)))
	if vB == 0 {
		goto ig
	}
ih:
	m.G0 = c + 272
	m.StepsLeft = b
	return
id:
	nt = *(*int32)(unsafe.Add(a, uint32(e+804)))
	nu = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if nt != nu {
		nL = e
		eC = nt
		eD = nu
		bA = c
		iE = aN
		iF = aO
		iG = aP
		iH = o
		iI = aQ
		iJ = by
		iK = aR
		iL = ba
		iM = aS
		iN = aT
		iO = aU
		iP = aV
		iQ = am
		iR = aW
		iS = aX
		iT = aY
		iU = aZ
		iV = a0
		iW = a1
		iX = a2
		iY = aj
		iZ = ao
		goto co
	}
	nv = *(*int32)(unsafe.Add(a, uint32(e+792)))
	nw = *(*int32)(unsafe.Add(a, uint32(c)+264))
	if nv != nw {
		nM = e
		eF = nv
		eG = nw
		bB = c
		i0 = aN
		i1 = aO
		i2 = aP
		i3 = o
		i4 = aQ
		i5 = by
		i6 = aR
		i7 = ba
		i8 = aS
		i9 = aT
		ja = aU
		jb = aV
		jc = am
		jd = aW
		je = aX
		jf = aY
		jg = aZ
		jh = a0
		ji = a1
		jj = a2
		jk = aj
		jl = ao
		goto cu
	}
	goto ie
ig:
	nx = *(*int32)(unsafe.Add(a, uint32(e+552)))
	if nx == 0 {
		goto ii
	}
	ny = 0
	nz = nx
ij:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nA = ny + 1
	nB = *(*int32)(unsafe.Add(a, uint32(nz+4)))
	if nB != 0 {
		ny = nA
		nz = nB
		goto ij
	}
	d4 = nA
ik:
	vC = *(*int32)(unsafe.Add(a, uint32(e+400)))
	vD = *(*int32)(unsafe.Add(a, uint32(e+312)))
	vE = *(*int32)(unsafe.Add(a, uint32(e+224)))
	vF = *(*int32)(unsafe.Add(a, uint32(e+48)))
	vG = *(*int32)(unsafe.Add(a, uint32(e+136)))
	d5 = vC + (vD + (vE + (vF + vG)))
	hr = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if d5 != hr {
		a3 = e
		eI = d4
		jm = d5
		bc = c
		jn = aN
		jo = aO
		jp = aP
		jq = o
		jr = aQ
		eJ = hr
		js = aR
		jt = ba
		ju = aS
		jv = aT
		jw = aU
		jx = aV
		jy = am
		jz = aW
		jA = aX
		jB = aY
		jC = aZ
		jD = a0
		jE = a1
		jF = a2
		jG = aj
		jH = ao
		goto v
	}
	if d4 != d5 {
		a3 = e
		eI = d4
		jm = d5
		bc = c
		jn = aN
		jo = aO
		jp = aP
		jq = o
		jr = aQ
		eJ = hr
		js = aR
		jt = ba
		ju = aS
		jv = aT
		jw = aU
		jx = aV
		jy = am
		jz = aW
		jA = aX
		jB = aY
		jC = aZ
		jD = a0
		jE = a1
		jF = a2
		jG = aj
		jH = ao
		goto v
	}
	goto ih
ii:
	d4 = 0
	goto ik
bZ:
	m.StepsLeft = b - 1
	Fn3982(m, 16951543, 0)
	a = m.M
	b = m.StepsLeft
	vI = m.G1
	if vI == 1 {
		r = hs
		s = ht
		t = hu
		u = c
		v = hv
		w = hw
		x = hx
		y = hy
		z = hz
		A = hA
		B = hB
		C = hC
		D = hD
		E = hE
		F = hF
		G = hG
		H = hH
		I = hI
		J = hJ
		K = hK
		L = hL
		N = hM
		O = hN
		P = hO
		Q = hP
		R = 15
		goto g
	}
	goto b0
b1:
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	*(*int32)(unsafe.Add(a, uint32(bz)+84)) = 17012021
	*(*int32)(unsafe.Add(a, uint32(bz)+80)) = d6
	d7 = bz + 80
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn3982(m, 16818949, d7)
	a = m.M
	b = m.StepsLeft
	vM = m.G1
	if vM == 1 {
		r = d7
		s = hQ
		t = hR
		u = bz
		v = hS
		w = hT
		x = hU
		y = hW
		z = hX
		A = hY
		B = hZ
		C = h0
		D = h1
		E = h2
		F = h3
		G = h4
		H = h5
		I = h6
		J = h7
		K = h8
		L = h9
		N = ia
		O = d6
		P = ib
		Q = ic
		R = 16
		goto g
	}
	goto b6
b7:
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	*(*int32)(unsafe.Add(a, uint32(bb)+104)) = d9
	*(*int32)(unsafe.Add(a, uint32(bb)+100)) = d8
	*(*int32)(unsafe.Add(a, uint32(bb)+96)) = ea
	eb = bb + 96
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn3982(m, 16904485, eb)
	a = m.M
	b = m.StepsLeft
	vQ = m.G1
	if vQ == 1 {
		r = eb
		s = d8
		t = id
		u = bb
		v = d9
		w = ie
		x = ig
		y = ii
		z = ij
		A = ik
		B = il
		C = im
		D = in
		E = io
		F = ip
		G = iq
		H = ir
		I = is
		J = it
		K = iu
		L = iv
		N = iw
		O = ea
		P = ix
		Q = iy
		R = 17
		goto g
	}
	goto cc
cd:
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	vT = *(*int32)(unsafe.Add(a, uint32(l+400)))
	vU = *(*int32)(unsafe.Add(a, uint32(l+312)))
	vV = *(*int32)(unsafe.Add(a, uint32(l+224)))
	vW = *(*int32)(unsafe.Add(a, uint32(l+136)))
	vX = *(*int32)(unsafe.Add(a, uint32(l+48)))
	vY = *(*int32)(unsafe.Add(a, uint32(l+396)))
	vZ = *(*int32)(unsafe.Add(a, uint32(l+308)))
	v0 = *(*int32)(unsafe.Add(a, uint32(l+220)))
	v1 = *(*int32)(unsafe.Add(a, uint32(l+132)))
	v2 = *(*int32)(unsafe.Add(a, uint32(l+44)))
	*(*int32)(unsafe.Add(a, uint32(as)+68)) = vY + (vZ + (v0 + (v1 + v2)))
	*(*int32)(unsafe.Add(a, uint32(as)+64)) = vT + (vU + (vV + (vW + vX)))
	ey = as - -64
	goto cg
ch:
	nF = 0
	v4 = m.G1
	if v4 == 2 {
		goto il
	}
	iz = cm
	iA = 17002030
	cn = ey
	nG = nF
im:
	wd = m.G1
	if wd == 2 {
		goto in
	}
	nH = nF
io:
	wk = m.G1
	if wk == 0 {
		goto ip
	}
	iC = nG
iq:
	wm = m.G1
	nI = 0
	if base.B2i32(wm == nI)|base.B2i32(nH == nI) != 0 {
		goto ir
	}
	nJ = cn
is:
	wp = m.G1
	if wp == 0 {
		goto it
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	wz = m.G1
	if wz == 1 {
		r = l
		s = ey
		t = ec
		u = as
		v = ed
		w = ee
		x = ef
		y = eh
		z = ei
		A = ej
		B = ek
		C = el
		D = em
		E = en
		F = eo
		G = cm
		H = ep
		I = eq
		J = er
		K = es
		L = et
		N = eu
		O = ev
		P = ew
		Q = ex
		R = 18
		goto g
	}
	iD = nK
	goto ci
il:
	v5 = m.G2
	v6 = m.G2
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)))
	*(*int32)(unsafe.Add(a, uint32(v5))) = v7 - 16
	v8 = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(v8)))
	v9 = *(*int32)(unsafe.Add(a, uint32(ez)))
	wa = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	wb = *(*int32)(unsafe.Add(a, uint32(ez)+8))
	wc = *(*int32)(unsafe.Add(a, uint32(ez)+12))
	iz = v9
	iA = wa
	cn = wb
	nG = wc
	goto im
iu:
	wq = m.G2
	wr = *(*int32)(unsafe.Add(a, uint32(wq)))
	*(*int32)(unsafe.Add(a, uint32(wr))) = 0
	ws = m.G2
	wt = m.G2
	wu = *(*int32)(unsafe.Add(a, uint32(wt)))
	*(*int32)(unsafe.Add(a, uint32(ws))) = wu + 4
	wv = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(wv)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = iz
	*(*int32)(unsafe.Add(a, uint32(eA)+4)) = iA
	*(*int32)(unsafe.Add(a, uint32(eA)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(eA)+12)) = iC
	ww = m.G2
	wx = m.G2
	wy = *(*int32)(unsafe.Add(a, uint32(wx)))
	*(*int32)(unsafe.Add(a, uint32(ww))) = wy + 16
	nK = 0
	goto V
in:
	we = m.G2
	wf = m.G2
	wg = *(*int32)(unsafe.Add(a, uint32(wf)))
	*(*int32)(unsafe.Add(a, uint32(we))) = wg - 4
	wh = m.G2
	wi = *(*int32)(unsafe.Add(a, uint32(wh)))
	wj = *(*int32)(unsafe.Add(a, uint32(wi)))
	nH = wj
	goto io
ip:
	wl = m.G0
	iB = wl - 16
	m.G0 = iB
	*(*int32)(unsafe.Add(a, uint32(iB)+12)) = cn
	iC = iB
	goto iq
ir:
	m.StepsLeft = b - 1
	wn = Fn9645(m, iz, iA, cn)
	a = m.M
	b = m.StepsLeft
	wo = m.G1
	if wo == 1 {
		goto iu
	}
	nJ = wn
	goto is
it:
	m.G0 = iC + 16
	nK = nJ
	goto V
cj:
	wB = *(*int32)(unsafe.Add(a, uint32(l+392)))
	wC = *(*int32)(unsafe.Add(a, uint32(l+304)))
	wD = *(*int32)(unsafe.Add(a, uint32(l+216)))
	wE = *(*int32)(unsafe.Add(a, uint32(l+128)))
	wF = *(*int32)(unsafe.Add(a, uint32(l+40)))
	wG = *(*int32)(unsafe.Add(a, uint32(l+400)))
	wH = *(*int32)(unsafe.Add(a, uint32(l+312)))
	wI = *(*int32)(unsafe.Add(a, uint32(l+224)))
	wJ = *(*int32)(unsafe.Add(a, uint32(l+136)))
	wK = *(*int32)(unsafe.Add(a, uint32(l+48)))
	wL = *(*int32)(unsafe.Add(a, uint32(l+396)))
	wM = *(*int32)(unsafe.Add(a, uint32(l+308)))
	wN = *(*int32)(unsafe.Add(a, uint32(l+220)))
	wO = *(*int32)(unsafe.Add(a, uint32(l+44)))
	wP = *(*int32)(unsafe.Add(a, uint32(l+132)))
	*(*int32)(unsafe.Add(a, uint32(as)+48)) = wB + (wC + (wD + (wE + wF))) - (wG + (wH + (wI + (wJ + (wK + (wL + (wM + (wN + (wO + wP)))))))))
	wQ = *(*int32)(unsafe.Add(a, uint32(as)+244))
	*(*int32)(unsafe.Add(a, uint32(as)+52)) = wQ
	eB = as + 48
	goto ck
cl:
	m.StepsLeft = b - 1
	Fn3982(m, 16951897, eB)
	a = m.M
	b = m.StepsLeft
	wS = m.G1
	if wS == 1 {
		r = eB
		s = iD
		t = ec
		u = as
		v = ed
		w = ee
		x = ef
		y = eh
		z = ei
		A = ej
		B = ek
		C = el
		D = em
		E = en
		F = eo
		G = cm
		H = ep
		I = eq
		J = er
		K = es
		L = et
		N = eu
		O = ev
		P = ew
		Q = ex
		R = 19
		goto g
	}
	goto cm
cn:
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	*(*int32)(unsafe.Add(a, uint32(bA)+36)) = eD
	*(*int32)(unsafe.Add(a, uint32(bA)+32)) = eC
	eE = bA + 32
	goto cq
cr:
	m.StepsLeft = b - 1
	Fn3982(m, 16951949, eE)
	a = m.M
	b = m.StepsLeft
	wW = m.G1
	if wW == 1 {
		r = eE
		s = eC
		t = eD
		u = bA
		v = iE
		w = iF
		x = iG
		y = iI
		z = iJ
		A = iK
		B = iL
		C = iM
		D = iN
		E = iO
		F = iP
		G = iQ
		H = iR
		I = iS
		J = iT
		K = iU
		L = iV
		N = iW
		O = iX
		P = iY
		Q = iZ
		R = 20
		goto g
	}
	goto cs
ct:
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	*(*int32)(unsafe.Add(a, uint32(bB)+20)) = eG
	*(*int32)(unsafe.Add(a, uint32(bB)+16)) = eF
	eH = bB + 16
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn3982(m, 16951829, eH)
	a = m.M
	b = m.StepsLeft
	w0 = m.G1
	if w0 == 1 {
		r = eH
		s = eF
		t = eG
		u = bB
		v = i0
		w = i1
		x = i2
		y = i4
		z = i5
		A = i6
		B = i7
		C = i8
		D = i9
		E = ja
		F = jb
		G = jc
		H = jd
		I = je
		J = jf
		K = jg
		L = jh
		N = ji
		O = jj
		P = jk
		Q = jl
		R = 21
		goto g
	}
	goto cy
cz:
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	w3 = *(*int32)(unsafe.Add(a, uint32(a3+400)))
	w4 = *(*int32)(unsafe.Add(a, uint32(a3+312)))
	w5 = *(*int32)(unsafe.Add(a, uint32(a3+224)))
	w6 = *(*int32)(unsafe.Add(a, uint32(a3+136)))
	w7 = *(*int32)(unsafe.Add(a, uint32(a3+48)))
	nN = w3 + (w4 + (w5 + (w6 + w7)))
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = eI
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = eJ
	*(*int32)(unsafe.Add(a, uint32(bc))) = nN
	nO = nN
	goto cB
cC:
	m.StepsLeft = b - 1
	Fn3982(m, 16952180, bc)
	a = m.M
	b = m.StepsLeft
	w9 = m.G1
	if w9 == 1 {
		r = a3
		s = eI
		t = nO
		u = bc
		v = jn
		w = jo
		x = jp
		y = jr
		z = eJ
		A = js
		B = jt
		C = ju
		D = jv
		E = jw
		F = jx
		G = jy
		H = jz
		I = jA
		J = jB
		K = jC
		L = jD
		N = jE
		O = jF
		P = jG
		Q = jH
		R = 22
		goto g
	}
	goto cD
cE:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6031(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, ka, kb, kc, kd, ke, dQ, kf, kg, kh, u, C, fy, ki, kj, kk int32
	var kl, km, kn, ko, F, kp, kq, fz, dR, au, kr, fA, fB, fC, ks, fD int32
	var kt, ku, fE, fF, kv, kw, kx, ky, kz, kA, kB, kC, H, kD, kE, kF int32
	var kG, kH, kI, kJ, kK, fG, fH, c, w, fI, z, s, fJ, kL, kM, kN int32
	var kO, kP, kQ, kR, h, kS, kT, fK, fL, fM, fN, fO, aP, v, e, kU int32
	var kV, fP, kW, fQ, kX, fR, dS, kY, fS, kZ, k0, fT, k1, bU, k2, fU int32
	var k3, dT, dU, fV, fW, fX, k4, fY, fZ, dV, k5, k6, bV, k7, f0, k8 int32
	var k9, dW, f1, la, lb, bW, lc, ld, le, dX, f2, dY, lf, lg, dZ, f3 int32
	var f4, lh, li, f5, f6, f7, av, d0, d, lj, f8, d1, lk, ll, d2, d3 int32
	var f9, ga, lm, ln, lo, lp, d4, gb, gc, lq, lr, gd, ge, bg, ls, lt int32
	var bh, d5, lu, bX, lv, lw, lx, I, ly, bY, lz, d6, d7, lA, lB, lC int32
	var lD, gf, J, d8, lE, gg, lF, d9, ea, lG, lH, bZ, b0, lI, gh, aQ int32
	var b1, lJ, gi, aR, gj, gk, lK, gl, lL, gm, aw, lM, eb, b2, ec, ed int32
	var lN, lO, aS, ac, K, lP, lQ, lR, lS, ee, lT, gn, ef, lU, eg, lV int32
	var lW, lX, lY, lZ, gp, l2, l3, gq, gr, l4, l5, l6, l7, l8, l9, ma int32
	var gs, mb, mc, gt, md, b3, b4, me, mf, gu, b5, mg, gv, mh, mi, gw int32
	var eh, mj, mk, ml, mm, mn, mo, mp, gx, mq, mr, ms, gy, mt, L, mu int32
	var mv, mw, mx, gz, aT, b6, my, b7, mz, mA, b8, bi, bj, mB, mC, mD int32
	var b9, mE, gA, mF, gB, gC, aU, ca, cb, cc, mG, gD, gE, gF, gG, bk int32
	var ad, N, cd, mH, mI, ce, mJ, cf, mK, cg, mL, mM, mN, mO, mP, ei int32
	var mQ, mR, mS, ax, ej, ek, mT, mU, mV, mW, mX, mY, mZ, el, m0, gH int32
	var m1, m2, ay, m3, em, m4, en, gI, gJ, gK, gL, gM, gN, gO, gP, ch int32
	var gQ, m5, eo, m6, m7, gR, m8, m9, gS, gT, gU, gV, na, nb, nc, nd int32
	var ne, nf, ep, ng, nh, ni, gW, nj, bl, nk, nl, eq, nm, gX, er, nn int32
	var es, no, np, nq, nr, ns, gY, nt, nu, gZ, g0, nv, nw, nx, ny, nz int32
	var nA, nB, g1, nC, nD, g2, nE, ci, cj, nF, nG, g3, ck, nH, g4, nI int32
	var nJ, g5, et, nK, nL, nM, nN, nO, nP, nQ, g6, nR, nS, nT, g7, nU int32
	var O, nV, nW, nX, nY, g8, aV, cl, nZ, cm, n0, n1, cn, bm, bn, n2 int32
	var n3, n4, co, n5, g9, n6, ha, hb, aW, cp, cq, cr, n7, hc, hd, he int32
	var hf, eu, cs, ct, cu, n8, n9, cv, cw, oa, ob, hg, cx, bo, aX, oc int32
	var od, ev, oe, hh, ew, of, ex, og, oh, oi, oj, ok, hi, ol, om, hj int32
	var hk, on, oo, op, oq, or, os, ot, hl, ou, ov, hm, ow, cy, cz, ox int32
	var oy, hn, cA, oz, ho, oA, oB, hp, ey, oC, oD, oE, oF, oG, oH, oI int32
	var hq, oJ, oK, oL, hr, oM, P, oN, oO, oP, oQ, hs, aY, cB, oR, cC int32
	var oS, oT, cD, bp, bq, oU, oV, oW, cE, oX, ht, oY, hu, hv, aZ, cF int32
	var cG, cH, oZ, hw, hx, hy, hz, a0, az, Q, cI, o0, o1, cJ, o2, o3 int32
	var cK, o4, ez, hA, eA, o5, eB, o6, o7, o8, o9, pa, hB, pb, pc, hC int32
	var hD, pd, pe, pf, pg, ph, pi, pj, hE, pk, pl, hF, pm, cL, cM, pn int32
	var po, hG, cN, pp, hH, pq, pr, hI, eC, ps, pt, pu, pv, pw, px, py int32
	var hJ, pz, pA, pB, hK, pC, R, pD, pE, hL, pF, hM, a1, cO, pG, eD int32
	var pH, cP, br, bs, pI, pJ, pK, cQ, pL, hN, pM, hO, hP, a2, cR, cS int32
	var cT, hQ, pN, hR, bt, bu, bv, bw, cU, pO, pP, cV, pQ, pR, pS, eE int32
	var pT, eF, eG, cW, eH, eI, pU, pV, eJ, S, eK, T, E, pW, cX, hS int32
	var bx, eL, pX, hT, eM, pY, eN, pZ, p0, p1, p2, p3, hU, p4, p5, hV int32
	var hW, p6, p7, p8, p9, qa, qb, qc, hX, qd, qe, hY, qf, cY, cZ, qg int32
	var qh, hZ, c0, qi, h0, qj, qk, h1, eO, ql, qm, qn, qo, qp, qq, qr int32
	var h2, qs, qt, qu, h3, qv, ae, qw, qx, qy, h4, qz, c1, a3, qA, eP int32
	var qB, c2, by, bz, qC, qD, qE, c3, qF, qG, h5, c4, c5, a4, c6, h6 int32
	var qH, h7, af, ag, ah, ai, c7, qI, bA, h8, qJ, h9, qK, ia, qL, qM int32
	var bB, c8, qN, qO, aj, ak, al, am, an, ao, ap, qP, eQ, eR, c9, ib int32
	var eS, eT, eU, qQ, qR, da, qS, qT, qU, bC, bD, bE, bF, bG, bH, bI int32
	var qV, qW, eV, qX, qY, qZ, i, j, k, l, n, o, p, q, q0, q1 int32
	var q2, q3, q4, q5, U, q6, q7, q8, ic, q9, ra, rb, rc, rd, re, rf int32
	var rg, db, rh, ri, rj, rk, rl, dc, rm, rn, ro, rp, id, bJ, t, ie int32
	var rq, rr, rs, rt, ru, rv, rw, ig, rx, ry, eW, eX, ih, eY, ii, rz int32
	var dd, rA, de, rB, rC, ij, rD, rE, rF, rG, ik, rH, il, rI, eZ, e0 int32
	var rJ, im, rK, df, V, in, dg, a5, dh, rL, rM, rN, io, ip, iq, ir int32
	var rO, e1, is, it, iu, rP, iv, rQ, iw, rR, bK, ix, di, rS, iy, e2 int32
	var iz, iA, iB, iC, iD, iE, rT, iF, rU, iG, rV, bL, iH, dj, rW, iI int32
	var iJ, aA, iK, iL, iM, iN, rX, rY, iO, rZ, iP, e3, iQ, iR, iS, iT int32
	var r0, iU, r1, iV, r2, e4, r3, iW, iX, r4, iY, r5, iZ, r6, bM, r7 int32
	var i0, i1, r8, e5, e6, r9, i2, sa, sb, sc, sd, se, aB, sf, sg, sh int32
	var si, sj, sk, sl, A, i3, i4, aq, x, aC, a6, sm, sn, so, sp, sq int32
	var sr, ss, ar, st, su, i5, aD, y, sv, sw, sx, sy, i6, sz, dk, dl int32
	var sA, dm, sB, i7, bN, sC, sD, sE, sF, sG, dn, sH, sI, sJ, sK, do int32
	var i8, i9, ja, sL, sM, sN, sO, sP, sQ, sR, jb, sS, sT, e7, jc, jd int32
	var je, jf, jg, sU, dp, sV, jh, dq, ji, dr, sW, jj, sX, jk, jl, jm int32
	var jn, jo, sY, e8, e9, sZ, jp, s0, s1, s2, s3, s4, s5, s6, s7, ds int32
	var s8, s9, ta, tb, tc, td, jq, jr, G, te, tf, dt, aE, tg, th, js int32
	var ti, du, tj, jt, tk, dv, dw, tl, fa, tm, tn, to, tp, tq, fb, tr int32
	var ts, tt, as, ju, jv, tu, tv, tw, tx, ty, tz, tA, fc, tB, jw, tC int32
	var jx, tD, dx, a7, tE, jy, tF, tG, W, tH, tI, tJ, jz, fd, tK, jA int32
	var tL, tM, jB, jC, jD, jE, tN, tO, tP, tQ, tR, tS, fe, tT, tU, tV int32
	var ff, tW, D, tX, tY, tZ, X, t0, t1, t2, jF, a8, t3, t4, t5, t6 int32
	var t7, bO, t8, t9, ua, ub, uc, ud, dy, ue, uf, fg, ug, jG, uh, a9 int32
	var ba, bb, bc, bd, ui, Y, jH, jI, jJ, jK, uj, uk, fh, jL, ul, jM int32
	var jN, um, jO, g, un, uo, up, aF, aG, aH, aI, aJ, aK, uq, ur, us int32
	var ut, uu, uv, aL, uw, ux, uy, uz, uA, uB, uC, uD, uE, uF, uG, dz int32
	var uH, uI, uJ, uK, uL, uM, uN, bP, uO, dA, uP, uQ, uR, uS, uT, dB int32
	var uU, uV, uW, uX, aM, jP, jQ, jR, uY, uZ, u0, u1, u2, u3, u4, jS int32
	var u5, u6, fi, jT, bQ, u7, u8, fj, dC, fk, fl, u9, jU, va, vb, dD int32
	var vc, jV, vd, ve, fm, vf, vg, vh, vi, vj, vk, dE, vl, vm, vn, jW int32
	var vo, fn, vp, dF, vq, vr, vs, jX, dG, vt, vu, dH, vv, dI, vw, vx int32
	var vy, vz, vA, dJ, vB, vC, vD, vE, aN, jY, jZ, j0, vF, vG, vH, vI int32
	var vJ, vK, vL, j1, vM, vN, fo, j2, bR, vO, vP, fp, dK, fq, fr, vQ int32
	var j3, vR, vS, dL, vT, j4, vU, vV, fs, vW, vX, vY, vZ, v0, v1, dM int32
	var v2, v3, v4, j5, v5, ft, v6, v7, v8, v9, Z, aa, ab, wa, wb, wc int32
	var wd, we, wf, fu, wg, wh, wi int32
	var wj, be, bf, bS, j6, dN, aO, wk, dO, f, j7, at, fv, bT, r, wl int64
	var fw, j8, wm, fx, j9, dP int64
	_ = t9
	B = 0
	ka = m.G1
	if ka == 2 {
		goto as
	}
	u = l0
	C = l1
	fy = B
at:
	ki = m.G1
	if ki == 2 {
		goto au
	}
	F = B
av:
	kp = m.G1
	if kp == 0 {
		goto aw
	}
	dR = B
	au = fy
ax:
	kr = m.G1
	if kr == 0 {
		goto ay
	}
	fD = dR
az:
	kt = m.G1
	if kt == 0 {
		goto aA
	}
aB:
	ku = m.G1
	fE = 0
	if base.B2i32(ku == fE)|base.B2i32(F == fE) != 0 {
		goto aC
	}
aD:
	kw = m.G1
	if kw == 0 {
		goto aE
	}
aF:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(F == 1) != 0 {
		goto aG
	}
aH:
	ra = m.G1
	if ra == 0 {
		goto l
	}
aI:
	rb = m.G1
	if base.B2i32(rb == 0)|base.B2i32(F == 2) != 0 {
		goto aJ
	}
aK:
	rd = m.G1
	if rd == 0 {
		goto l
	}
aL:
	re = m.G1
	if base.B2i32(re == 0)|base.B2i32(F == 3) != 0 {
		goto aM
	}
l:
	rg = m.G1
	if base.B2i32(rg == 0)|base.B2i32(F == 4) != 0 {
		goto aN
	}
aO:
	uL = m.G1
	if uL == 0 {
		goto aP
	}
m:
	uM = m.G1
	if uM == 0 {
		goto aQ
	}
	bP = C
aR:
	uO = m.G1
	if base.B2i32(uO == 0)|base.B2i32(F == 5) != 0 {
		goto aS
	}
	fn = u
aT:
	vp = m.G1
	if vp == 0 {
		goto aU
	}
	dF = fn
aV:
	vq = m.G1
	if base.B2i32(vq == 0)|base.B2i32(F == 6) != 0 {
		goto aW
	}
aX:
	vs = m.G1
	if vs == 0 {
		goto aY
	}
	jX = dF
	dG = bP
aZ:
	vt = m.G1
	if vt == 0 {
		goto a0
	}
	dH = jX
a1:
	vv = m.G1
	if base.B2i32(vv == 0)|base.B2i32(F == 7) != 0 {
		goto a2
	}
	ft = dG
a3:
	v6 = m.G1
	if v6 == 0 {
		goto a4
	}
a5:
	v7 = m.G1
	if base.B2i32(v7 == 0)|base.B2i32(F == 8) != 0 {
		goto a6
	}
a7:
	v9 = m.G1
	if v9 == 0 {
		goto a8
	}
	m.StepsLeft = b
	return
as:
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd - 12
	ke = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(ke)))
	kf = *(*int32)(unsafe.Add(a, uint32(dQ)))
	kg = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	kh = *(*int32)(unsafe.Add(a, uint32(dQ)+8))
	u = kf
	C = kg
	fy = kh
	goto at
c:
	wa = m.G2
	wb = *(*int32)(unsafe.Add(a, uint32(wa)))
	*(*int32)(unsafe.Add(a, uint32(wb))) = ab
	wc = m.G2
	wd = m.G2
	we = *(*int32)(unsafe.Add(a, uint32(wd)))
	*(*int32)(unsafe.Add(a, uint32(wc))) = we + 4
	wf = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(wf)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = Z
	*(*int32)(unsafe.Add(a, uint32(fu)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(fu)+8)) = au
	wg = m.G2
	wh = m.G2
	wi = *(*int32)(unsafe.Add(a, uint32(wh)))
	*(*int32)(unsafe.Add(a, uint32(wg))) = wi + 12
	m.StepsLeft = b
	return
au:
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl - 4
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	F = ko
	goto av
aw:
	kq = m.G0
	fz = kq - 32
	m.G0 = fz
	dR = base.B2i32(u == 0)
	au = fz
	goto ax
ay:
	if dR != 0 {
		goto m
	}
	if u&3 != 0 {
		goto m
	}
	fA = *(*int32)(unsafe.Add(a, uint32(u)))
	if fA&2048 != 0 {
		goto m
	}
	fB = 31
	fC = fA & fB
	ks = *(*int32)(unsafe.Add(a, uint32(C)))
	if fC != ks&fB {
		jX = u
		dG = C
		goto aZ
	}
	fD = fC - 1
	goto az
aA:
	switch fD {
	case 0:
		goto aI
	case 1, 2:
		goto aF
	default:
		goto aL
	case 25:
	}
	goto aB
aC:
	fF = 0
	m.StepsLeft = b - 1
	Fn3982(m, 16882154, fF)
	a = m.M
	b = m.StepsLeft
	kv = m.G1
	if kv == 1 {
		Z = u
		aa = C
		ab = fF
		goto c
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	ky = m.G1
	if ky == 2 {
		goto a9
	}
	fG = B
	fH = B
	c = C
	w = u
	fI = B
	z = B
	s = B
	fJ = B
	be = 0
ba:
	kL = m.G1
	if kL == 2 {
		goto bb
	}
	h = B
bc:
	kS = m.G1
	if kS == 0 {
		goto bd
	}
	fO = fG
	aP = fH
	v = fI
	e = fJ
be:
	kU = m.G1
	if kU == 0 {
		goto bf
	}
	dS = fO
bg:
	kY = m.G1
	fS = 0
	if base.B2i32(kY == fS)|base.B2i32(h == fS) != 0 {
		goto bh
	}
	fT = dS
bi:
	k1 = m.G1
	if k1 == 0 {
		goto bj
	}
	dV = fT
bk:
	k5 = m.G1
	if k5 == 0 {
		goto bl
	}
	bV = w
bm:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(h == 1) != 0 {
		goto bn
	}
bo:
	k9 = m.G1
	if k9 == 0 {
		goto bp
	}
	dW = dV
	f1 = bV
bq:
	la = m.G1
	if la == 0 {
		goto br
	}
	bW = f1
bs:
	lc = m.G1
	if base.B2i32(lc == 0)|base.B2i32(h == 2) != 0 {
		goto bt
	}
bu:
	le = m.G1
	if le == 0 {
		goto bv
	}
	dX = dW
	f2 = aP
	dY = bW
	bS = be
bw:
	lf = m.G1
	if lf == 0 {
		goto bx
	}
	f7 = f2
by:
	av = dX
	d0 = f7
	d = dY
	dN = bS
x:
	lj = m.G1
	if lj == 0 {
		goto bz
	}
	bh = av
	d5 = d0
	f = dN
bA:
	lu = m.G1
	if lu == 0 {
		goto bB
	}
	bX = d5
bC:
	lv = m.G1
	if base.B2i32(lv == 0)|base.B2i32(h == 3) != 0 {
		goto bD
	}
	I = bh
bE:
	ly = m.G1
	if ly == 0 {
		goto bF
	}
	bY = bX
bG:
	lz = m.G1
	if lz == 0 {
		goto bH
	}
	d7 = bY
bI:
	lA = m.G1
	if base.B2i32(lA == 0)|base.B2i32(h == 4) != 0 {
		goto bJ
	}
bK:
	lC = m.G1
	if lC == 0 {
		goto bL
	}
	gf = I
bM:
	J = gf
	d8 = d7
y:
	lE = m.G1
	if lE == 0 {
		goto bN
	}
	ea = d8
bO:
	lG = m.G1
	if base.B2i32(lG == 0)|base.B2i32(h == 5) != 0 {
		goto bP
	}
bQ:
	bZ = J
	b0 = ea
n:
	lI = m.G1
	if lI == 0 {
		goto bR
	}
	aQ = bZ
	b1 = b0
bS:
	lJ = m.G1
	if lJ == 0 {
		goto bT
	}
	b2 = aQ
	ec = b1
	ed = z
bU:
	lN = m.G1
	if base.B2i32(lN == 0)|base.B2i32(h == 6) != 0 {
		goto bV
	}
bW:
	aS = b2
	ac = ec
	K = ed
g:
	lP = m.G1
	if base.B2i32(lP == 0)|base.B2i32(h == 7) != 0 {
		goto bX
	}
bY:
	lR = m.G1
	if lR == 0 {
		goto bZ
	}
	ee = aS
b0:
	lT = m.G1
	if lT == 0 {
		goto b1
	}
	ef = ee
b2:
	lU = m.G1
	if base.B2i32(lU == 0)|base.B2i32(h == 8) != 0 {
		goto b3
	}
	L = ac
b4:
	mu = m.G1
	if mu == 0 {
		goto b5
	}
	aT = ef
	b6 = K
b6:
	my = m.G1
	if my == 0 {
		goto b7
	}
	b8 = L
	bi = b6
	bj = s
b8:
	mB = m.G1
	if base.B2i32(mB == 0)|base.B2i32(h == 9) != 0 {
		goto b9
	}
	b9 = b8
ca:
	mE = m.G1
	if mE == 0 {
		goto cb
	}
	gB = aT
	gC = b9
cc:
	aU = gB
	ca = gC
	cb = bi
	cc = bj
o:
	mG = m.G1
	if mG != 0 {
		goto cd
	}
	gD = c + 16
	if aU != 0 {
		goto ce
	}
	gE = gD
cf:
	gF = gD
	gG = gE
cg:
	bk = gF
	ad = cb
	N = cc
	cd = gG
z:
	mH = m.G1
	if mH == 0 {
		goto ch
	}
	ce = cd
ci:
	mJ = m.G1
	if mJ == 0 {
		goto cj
	}
	cf = ce
ck:
	mK = m.G1
	if base.B2i32(mK == 0)|base.B2i32(h == 10) != 0 {
		goto cl
	}
	bl = bk
cm:
	nk = m.G1
	if nk == 0 {
		goto cn
	}
	eq = cf
co:
	nm = m.G1
	if nm == 0 {
		goto cp
	}
	er = eq
cq:
	nn = m.G1
	if base.B2i32(nn == 0)|base.B2i32(h == 11) != 0 {
		goto cr
	}
	O = bl
cs:
	nV = m.G1
	if nV == 0 {
		goto ct
	}
	aV = er
	cl = ad
cu:
	nZ = m.G1
	if nZ == 0 {
		goto cv
	}
	cn = O
	bm = cl
	bn = N
cw:
	n2 = m.G1
	if base.B2i32(n2 == 0)|base.B2i32(h == 12) != 0 {
		goto cx
	}
	co = cn
cy:
	n5 = m.G1
	if n5 == 0 {
		goto cz
	}
	ha = aV
	hb = co
cA:
	aW = ha
	cp = hb
	cq = bm
	cr = bn
p:
	n7 = m.G1
	if n7 != 0 {
		goto cB
	}
	hc = c + 16
	if aW != 0 {
		goto cC
	}
	hd = hc
cD:
	he = hc
	hf = hd
cE:
	eu = he
	cs = cq
	ct = cr
	cu = hf
A:
	n8 = m.G1
	if n8 == 0 {
		goto cF
	}
	cv = cu
	cw = eu
cG:
	oa = m.G1
	if base.B2i32(oa == 0)|base.B2i32(h == 13) != 0 {
		goto cH
	}
cI:
	hg = cv
	cx = cw
	bo = cs
	aX = ct
cJ:
	oc = m.G1
	if oc == 0 {
		goto cK
	}
	ev = hg
cL:
	oe = m.G1
	if oe == 0 {
		goto cM
	}
	ew = ev
cN:
	of = m.G1
	if base.B2i32(of == 0)|base.B2i32(h == 14) != 0 {
		goto cO
	}
	P = cx
cP:
	oN = m.G1
	if oN == 0 {
		goto cQ
	}
	aY = ew
	cB = bo
cR:
	oR = m.G1
	if oR == 0 {
		goto cS
	}
	cD = P
	bp = cB
	bq = aX
cT:
	oU = m.G1
	if base.B2i32(oU == 0)|base.B2i32(h == 15) != 0 {
		goto cU
	}
	cE = cD
cV:
	oX = m.G1
	if oX == 0 {
		goto cW
	}
	hu = aY
	hv = cE
cX:
	aZ = hu
	cF = hv
	cG = bp
	cH = bq
q:
	oZ = m.G1
	if oZ != 0 {
		goto cY
	}
	hw = c + 16
	if aZ != 0 {
		goto cZ
	}
	hx = hw
c0:
	hy = hw
	hz = hx
c1:
	a0 = hy
	az = cG
	Q = cH
	cI = hz
B:
	o0 = m.G1
	if o0 == 0 {
		goto c2
	}
	cJ = cI
c3:
	o2 = m.G1
	if o2 == 0 {
		goto c4
	}
	cK = cJ
c5:
	o4 = m.G1
	if o4 == 0 {
		goto c6
	}
	eA = cK
c7:
	o5 = m.G1
	if base.B2i32(o5 == 0)|base.B2i32(h == 16) != 0 {
		goto c8
	}
	R = a0
c9:
	pD = m.G1
	if pD == 0 {
		goto da
	}
	a1 = eA
	cO = az
db:
	pG = m.G1
	if pG == 0 {
		goto dc
	}
	cP = R
	br = cO
	bs = Q
dd:
	pI = m.G1
	if base.B2i32(pI == 0)|base.B2i32(h == 17) != 0 {
		goto de
	}
	cQ = cP
df:
	pL = m.G1
	if pL == 0 {
		goto dg
	}
	hO = a1
	hP = cQ
dh:
	a2 = hO
	cR = hP
	cS = br
	cT = bs
r:
	if a2 != 0 {
		goto di
	}
	hQ = c + 16
dj:
	pN = m.G1
	if pN != 0 {
		goto dk
	}
	hR = hQ
dl:
	bt = a2
	bu = cR
	bv = cS
	bw = cT
	cU = hR
C:
	pO = m.G1
	if pO == 0 {
		goto dm
	}
	cV = cU
dn:
	pQ = m.G1
	if base.B2i32(pQ == 0)|base.B2i32(h == 18) != 0 {
		goto do
	}
	eE = cV
dp:
	pT = m.G1
	if pT == 0 {
		eJ = bt
		S = bu
		eK = eE
		T = bv
		E = bw
		goto dq
	}
	eF = bt
	eG = bu
	cW = eE
	eH = bv
	eI = bw
dr:
	pU = m.G1
	if base.B2i32(pU == 0)|base.B2i32(h == 19) != 0 {
		goto ds
	}
dt:
	eJ = eF
	S = eG
	eK = cW
	T = eH
	E = eI
dq:
	pW = m.G1
	if pW == 0 {
		goto du
	}
	bx = eJ
	eL = eK
dv:
	pX = m.G1
	if pX == 0 {
		goto dw
	}
	eM = eL
dx:
	pY = m.G1
	if base.B2i32(pY == 0)|base.B2i32(h == 20) != 0 {
		goto dy
	}
	ae = e
dz:
	qw = m.G1
	if qw == 0 {
		goto dA
	}
	c1 = bx
	a3 = eM
dB:
	qA = m.G1
	if qA == 0 {
		goto dC
	}
	c2 = c1
	by = S
	bz = T
dD:
	qC = m.G1
	if base.B2i32(qC == 0)|base.B2i32(h == 21) != 0 {
		goto dE
	}
	c3 = c2
dF:
	qF = m.G1
	if qF == 0 {
		goto dG
	}
	h5 = a3
dH:
	c4 = c3
	c5 = by
	a4 = h5
	c6 = bz
s:
	if a4 != 0 {
		goto dI
	}
	h6 = d + 16
dJ:
	qH = m.G1
	if qH != 0 {
		goto dK
	}
	h7 = h6
dL:
	af = c4
	ag = c5
	ah = c6
	ai = ae
	c7 = h7
D:
	qI = m.G1
	if qI == 0 {
		goto dM
	}
	c8 = c7
dN:
	qN = m.G1
	if base.B2i32(qN == 0)|base.B2i32(h == 22) != 0 {
		goto dO
	}
dP:
	aj = af
	ak = ag
	al = c8
	am = d
	an = ah
	ao = E
	ap = ai
	at = f
d:
	qP = m.G1
	if qP == 0 {
		goto dQ
	}
	eQ = aj
	eR = ak
	c9 = al
	ib = am
	eS = an
	eT = ao
	eU = ap
	fv = at
dR:
	qQ = m.G1
	if qQ == 0 {
		goto dS
	}
	da = ib
dT:
	qS = m.G1
	if base.B2i32(qS == 0)|base.B2i32(h == 23) != 0 {
		goto dU
	}
dV:
	qU = m.G1
	if qU == 0 {
		goto dW
	}
	bC = eQ
	bD = eR
	bE = c9
	bF = da
	bG = eS
	bH = eT
	bI = eU
	bT = fv
h:
	qV = m.G1
	if qV == 0 {
		goto dX
	}
	eV = bF
dY:
	qX = m.G1
	if base.B2i32(qX == 0)|base.B2i32(h == 24) != 0 {
		goto dZ
	}
d0:
	qZ = m.G1
	if qZ == 0 {
		goto d1
	}
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB - 40
	kC = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(kC)))
	kD = *(*int32)(unsafe.Add(a, uint32(H)))
	kE = *(*int32)(unsafe.Add(a, uint32(H)+8))
	kF = *(*int32)(unsafe.Add(a, uint32(H)+16))
	kG = *(*int32)(unsafe.Add(a, uint32(H)+20))
	kH = *(*int32)(unsafe.Add(a, uint32(H)+24))
	kI = *(*int32)(unsafe.Add(a, uint32(H)+28))
	wj = *(*int64)(unsafe.Add(a, uint32(H)+32))
	kJ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	kK = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fG = kE
	fH = kK
	c = kJ
	w = kD
	fI = kG
	z = kF
	s = kI
	fJ = kH
	be = wj
	goto ba
E:
	ic = 1
	q9 = m.G1
	if q9 == ic {
		Z = u
		aa = C
		ab = ic
		goto c
	}
	goto aH
b:
	q0 = m.G2
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	*(*int32)(unsafe.Add(a, uint32(q1))) = q
	q2 = m.G2
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	*(*int32)(unsafe.Add(a, uint32(q2))) = q4 + 4
	q5 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(q5)))
	*(*int32)(unsafe.Add(a, uint32(U))) = l
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(U)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(U)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(U)+32)) = r
	q6 = m.G2
	q7 = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	*(*int32)(unsafe.Add(a, uint32(q6))) = q8 + 40
	goto E
bb:
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO - 4
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	h = kR
	goto bc
bd:
	kT = m.G0
	fK = kT - 16
	m.G0 = fK
	fL = 0
	fM = base.B2i32(w == fL)
	fN = base.B2i32(w&3 != fL)
	fO = fM
	aP = fN
	v = fK
	e = fM | fN
	goto be
bf:
	if e != 0 {
		goto F
	}
	kV = *(*int32)(unsafe.Add(a, uint32(w)))
	if kV&31 != 2 {
		goto F
	}
	fP = *(*int32)(unsafe.Add(a, _consts[71]))
	kW = base.B2i32(fP == c)
	if fP == c {
		dV = kW
		goto bk
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(c)))
	kX = base.B2i32(fQ&8223 == 8194)
	if fQ&8223 == 8194 {
		dW = kX
		f1 = w
		goto bq
	}
F:
	fR = base.B2i32(c == w)
	if c == w {
		aj = fR
		ak = aP
		al = c
		am = w
		an = z
		ao = s
		ap = e
		at = be
		goto d
	}
	dS = fR
	goto bg
bh:
	m.StepsLeft = b - 1
	kZ = Fn6039(m, w, c)
	a = m.M
	b = m.StepsLeft
	k0 = m.G1
	if k0 == 1 {
		i = dS
		j = aP
		k = c
		l = w
		n = z
		o = s
		p = e
		r = be
		q = 0
		goto b
	}
	fT = kZ
	goto bi
bj:
	bU = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bf = *(*int64)(unsafe.Add(a, uint32(c+80)))
	k2 = base.B2i32(bf != 0)
	if bf != 0 {
		dX = bU
		f2 = k2
		dY = w
		bS = bf
		goto bw
	}
	fU = *(*int32)(unsafe.Add(a, _consts[2]))
	if fU != 0 {
		av = bU
		d0 = fU
		d = w
		dN = bf
		goto x
	}
	k3 = m.G0
	dT = 16
	dU = k3 - dT
	m.G0 = dU
	fV = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(dU)+12)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(fV+28)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW+12)))
	k4 = *(*int32)(unsafe.Add(a, uint32(fW+dT)))
	fY = *(*int32)(unsafe.Add(a, uint32(k4+32)))
	m.G0 = dU + dT
	fZ = base.B2i32(base.B2i32(fY == fX) == 0)
	if base.B2i32(fY == fX) == 0 {
		bC = bU
		bD = fZ
		bE = c
		bF = w
		bG = z
		bH = s
		bI = e
		bT = bf
		goto h
	}
	av = bU
	d0 = fZ
	d = w
	dN = bf
	goto x
bl:
	k6 = *(*int32)(unsafe.Add(a, _consts[72]))
	bV = k6
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn3962(m, bV, 16803170, 0)
	a = m.M
	b = m.StepsLeft
	f0 = 1
	k8 = m.G1
	if k8 == f0 {
		i = dV
		j = aP
		k = c
		l = bV
		n = z
		o = s
		p = e
		r = be
		q = f0
		goto b
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	lb = *(*int32)(unsafe.Add(a, _consts[72]))
	bW = lb
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn3962(m, bW, 16803394, 0)
	a = m.M
	b = m.StepsLeft
	ld = m.G1
	if ld == 1 {
		i = dW
		j = aP
		k = c
		l = bW
		n = z
		o = s
		p = e
		r = be
		q = 2
		goto b
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	lg = m.G0
	dZ = lg - 16
	m.G0 = dZ
	f3 = *(*int32)(unsafe.Add(a, _consts[2]))
	if f3 != 0 {
		goto d2
	}
	f4 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(dZ)+12)) = f4
	lh = *(*int32)(unsafe.Add(a, uint32(f4+28)))
	li = *(*int32)(unsafe.Add(a, uint32(lh+12)))
	f5 = li
d3:
	j6 = *(*int64)(unsafe.Add(a, uint32(f5+8)))
	m.G0 = dZ + 16
	f6 = base.B2i32(base.B2i32(bS == j6) == 0)
	if base.B2i32(bS == j6) == 0 {
		bC = dX
		bD = f6
		bE = c
		bF = dY
		bG = z
		bH = s
		bI = e
		bT = bS
		goto h
	}
	f7 = f6
	goto by
d2:
	f5 = f3
	goto d3
bz:
	f8 = *(*int32)(unsafe.Add(a, uint32(av)))
	d1 = base.B2i32(f8&8223 != 8194)
	if f8&8223 != 8194 {
		dO = dN
		goto t
	}
	aO = *(*int64)(unsafe.Add(a, uint32(av+80)))
	if aO == 0 {
		goto d4
	}
	lp = m.G0
	d4 = lp - 16
	m.G0 = d4
	gb = *(*int32)(unsafe.Add(a, _consts[2]))
	if gb != 0 {
		goto d5
	}
	gc = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(d4)+12)) = gc
	lq = *(*int32)(unsafe.Add(a, uint32(gc+28)))
	lr = *(*int32)(unsafe.Add(a, uint32(lq+12)))
	gd = lr
d6:
	wk = *(*int64)(unsafe.Add(a, uint32(gd+8)))
	m.G0 = d4 + 16
	if base.B2i32(aO == wk) == 0 {
		bC = av
		bD = d1
		bE = c
		bF = d
		bG = z
		bH = s
		bI = e
		bT = aO
		goto h
	}
	dO = aO
t:
	if e == 0 {
		goto d7
	}
	switch d {
	case 0:
		bg = 18731348
		goto i
	default:
	case 2:
		goto d8
	case 6:
		goto d9
	}
	if d&1 != 0 {
		goto ea
	}
	ge = 18732892
eb:
	bg = ge
i:
	ls = *(*int32)(unsafe.Add(a, uint32(bg)))
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	bh = base.B2i32(lt&8223 == 8194)
	d5 = d1
	f = dO
	goto bA
d4:
	lk = *(*int32)(unsafe.Add(a, _consts[2]))
	if lk != 0 {
		dO = aO
		goto t
	}
	ll = m.G0
	d2 = 16
	d3 = ll - d2
	m.G0 = d3
	f9 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(d3)+12)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(f9+28)))
	lm = *(*int32)(unsafe.Add(a, uint32(ga+12)))
	ln = *(*int32)(unsafe.Add(a, uint32(ga+d2)))
	lo = *(*int32)(unsafe.Add(a, uint32(ln+32)))
	m.G0 = d3 + d2
	if lo == lm {
		dO = aO
		goto t
	}
	bC = av
	bD = d1
	bE = c
	bF = d
	bG = z
	bH = s
	bI = e
	bT = aO
	goto h
d5:
	gd = gb
	goto d6
d7:
	bg = d + 4
	goto i
d9:
	bg = 18731344
	goto i
d8:
	bg = 18731340
	goto i
ea:
	ge = 18731276
	goto eb
bB:
	if bh != 0 {
		bZ = bh
		b0 = d5
		goto n
	}
	bX = d + 4
	goto bC
bD:
	m.StepsLeft = b - 1
	lw = Fn3379(m, c, 10)
	a = m.M
	b = m.StepsLeft
	lx = m.G1
	if lx == 1 {
		i = bh
		j = bX
		k = c
		l = d
		n = z
		o = s
		p = e
		r = f
		q = 3
		goto b
	}
	I = lw
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(bX))) = I
	bY = base.B2i32(I == 0)
	goto bG
bH:
	if bY != 0 {
		J = I
		d8 = bY
		goto y
	}
	d6 = I & 3
	if d6 != 0 {
		J = I
		d8 = d6
		goto y
	}
	d7 = d6
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn4436(m, d, I)
	a = m.M
	b = m.StepsLeft
	lB = m.G1
	if lB == 1 {
		i = I
		j = d7
		k = c
		l = d
		n = z
		o = s
		p = e
		r = f
		q = 4
		goto b
	}
	goto bK
bL:
	lD = *(*int32)(unsafe.Add(a, uint32(d+4)))
	gf = lD
	goto bM
bN:
	gg = *(*int32)(unsafe.Add(a, uint32(J)))
	lF = base.B2i32(gg&8223 != 8194)
	if gg&8223 != 8194 {
		bZ = J
		b0 = lF
		goto n
	}
	d9 = J + 68
	*(*int32)(unsafe.Add(a, uint32(d9))) = d
	if e != 0 {
		bZ = J
		b0 = d9
		goto n
	}
	ea = d9
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn4436(m, J, d)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		i = J
		j = ea
		k = c
		l = d
		n = z
		o = s
		p = e
		r = f
		q = 5
		goto b
	}
	goto bQ
bR:
	gh = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = gh
	b1 = base.B2i32(gh&31 != 2)
	goto bS
bT:
	if b1 != 0 {
		aS = aQ
		ac = b1
		K = z
		goto g
	}
	gi = 68
	aR = *(*int32)(unsafe.Add(a, uint32(c+gi)))
	*(*int32)(unsafe.Add(a, uint32(d+gi))) = aR
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(c+94))))
	gk = base.B2i32(gj&32 == 0)
	if gj&32 == 0 {
		aS = aQ
		ac = gk
		K = aR
		goto g
	}
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(d+94))))
	if lK&32 == 0 {
		eQ = aQ
		eR = gk
		c9 = c
		ib = d
		eS = aR
		eT = s
		eU = e
		fv = f
		goto dR
	}
	if aQ&65536 != 0 {
		goto ec
	}
	gl = 96
ed:
	lL = *(*int32)(unsafe.Add(a, uint32(c)))
	if lL&65536 != 0 {
		goto ee
	}
	gm = 96
ef:
	aw = *(*int32)(unsafe.Add(a, uint32(gm+c)))
	*(*int32)(unsafe.Add(a, uint32(gl+d))) = aw
	lM = base.B2i32(aw == 0)
	if aw == 0 {
		aS = aw
		ac = lM
		K = aR
		goto g
	}
	eb = aw & 3
	if eb != 0 {
		aS = aw
		ac = eb
		K = aR
		goto g
	}
	b2 = aw
	ec = eb
	ed = aR
	goto bU
ec:
	gl = 104
	goto ed
ee:
	gm = 104
	goto ef
bV:
	m.StepsLeft = b - 1
	Fn4436(m, d, b2)
	a = m.M
	b = m.StepsLeft
	lO = m.G1
	if lO == 1 {
		i = b2
		j = ec
		k = c
		l = d
		n = ed
		o = s
		p = e
		r = f
		q = 6
		goto b
	}
	goto bW
bX:
	m.StepsLeft = b - 1
	Fn3380(m, d, c)
	a = m.M
	b = m.StepsLeft
	lQ = m.G1
	if lQ == 1 {
		i = aS
		j = ac
		k = c
		l = d
		n = K
		o = s
		p = e
		r = f
		q = 7
		goto b
	}
	goto bY
bZ:
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ee = base.B2i32(lS&1 == 0)
	goto b0
b1:
	if ee == 0 {
		goto eg
	}
eh:
	bk = ac
	ad = K
	N = s
	cd = c + 16
	goto z
ei:
	ef = gn
	goto b2
eg:
	gn = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if gn != 0 {
		goto ei
	}
	goto eh
b3:
	eg = 0
	lV = m.G1
	if lV == 2 {
		goto ej
	}
	gq = eg
	gr = eg
ek:
	l4 = m.G1
	if l4 == 2 {
		goto el
	}
	gs = eg
em:
	mb = m.G1
	if mb == 0 {
		goto en
	}
	b3 = gq
	b4 = gr
eo:
	me = m.G1
	if me == 0 {
		goto ep
	}
	b5 = b3
eq:
	mg = m.G1
	gv = 0
	if base.B2i32(mg == gv)|base.B2i32(gs == gv) != 0 {
		goto er
	}
	gw = b5
es:
	eh = gw
G:
	mj = m.G1
	if mj == 0 {
		goto et
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	mt = m.G1
	if mt == 1 {
		i = ef
		j = ac
		k = c
		l = d
		n = K
		o = s
		p = e
		r = f
		q = 8
		goto b
	}
	L = gy
	goto b4
ej:
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY - 8
	lZ = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l2 = *(*int32)(unsafe.Add(a, uint32(gp)))
	l3 = *(*int32)(unsafe.Add(a, uint32(gp)+4))
	gq = l2
	gr = l3
	goto ek
eu:
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = 0
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo + 4
	mp = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = b5
	*(*int32)(unsafe.Add(a, uint32(gx)+4)) = b4
	mq = m.G2
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ms + 8
	gy = 0
	goto H
el:
	l5 = m.G2
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = l7 - 4
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	gs = ma
	goto em
en:
	mc = m.G0
	gt = mc - 16
	m.G0 = gt
	md = *(*int32)(unsafe.Add(a, _consts[73]))
	b3 = md
	b4 = gt
	goto eo
ep:
	if b3 == 0 {
		goto ev
	}
	mf = *(*int32)(unsafe.Add(a, _consts[74]))
	if mf == 0 {
		eh = b3
		goto G
	}
	gu = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = gu
	b5 = gu
	goto eq
ev:
	eh = 18715472
	goto G
er:
	m.StepsLeft = b - 1
	mh = Fn8833(m, b5)
	a = m.M
	b = m.StepsLeft
	mi = m.G1
	if mi == 1 {
		goto eu
	}
	gw = mh
	goto es
et:
	m.G0 = b4 + 16
	gy = eh
	goto H
b5:
	if L == 0 {
		goto I
	}
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(L+72))))
	if mv != 0 {
		goto I
	}
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(L+73))))
	if mw == 0 {
		bk = L
		ad = K
		N = s
		cd = c + 16
		goto z
	}
I:
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	gz = 0
	aT = gz
	b6 = base.B2i32(mx&1 == gz)
	goto b6
b7:
	if b6 != 0 {
		aU = aT
		ca = L
		cb = b6
		cc = s
		goto o
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c+96)))
	mz = base.B2i32(b7 == 0)
	if b7 == 0 {
		aU = aT
		ca = L
		cb = b7
		cc = mz
		goto o
	}
	mA = *(*int32)(unsafe.Add(a, uint32(L)))
	b8 = mA
	bi = b7
	bj = v + 12
	goto b8
b9:
	m.StepsLeft = b - 1
	mC = Fn7433(m, bi, b8, bj)
	a = m.M
	b = m.StepsLeft
	mD = m.G1
	if mD == 1 {
		i = aT
		j = b8
		k = c
		l = d
		n = bi
		o = bj
		p = e
		r = f
		q = 9
		goto b
	}
	b9 = mC
	goto ca
cb:
	gA = base.B2i32(b9 == 0)
	if b9 == 0 {
		aU = aT
		ca = gA
		cb = bi
		cc = bj
		goto o
	}
	mF = *(*int32)(unsafe.Add(a, uint32(v)+12))
	gB = mF
	gC = gA
	goto cc
cd:
	gF = ca
	gG = aU
	goto cg
ce:
	gE = aU
	goto cf
ch:
	mI = *(*int32)(unsafe.Add(a, uint32(cd+16)))
	ce = base.B2i32(mI == 0)
	goto ci
cj:
	if ce != 0 {
		hg = ce
		cx = bk
		bo = ad
		aX = N
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = d
	cf = d + 32
	goto ck
cl:
	cg = 0
	mL = m.G1
	if mL == 2 {
		goto ew
	}
	ax = cg
	ej = cg
	ek = cg
ex:
	mT = m.G1
	if mT == 2 {
		goto ey
	}
	el = cg
ez:
	m0 = m.G1
	gH = 0
	if base.B2i32(m0 == gH)|base.B2i32(el == gH) != 0 {
		goto eA
	}
	ay = ek
eB:
	m3 = m.G1
	if m3 == 0 {
		goto eC
	}
	em = ej
eD:
	m4 = m.G1
	if m4 == 0 {
		goto eE
	}
	ch = ax
	gQ = em
eF:
	m5 = m.G1
	if base.B2i32(m5 == 0)|base.B2i32(el == 1) != 0 {
		goto eG
	}
	gR = ch
eH:
	m8 = m.G1
	if m8 == 0 {
		goto eI
	}
J:
	m9 = m.G1
	if m9 == 0 {
		goto eJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	nj = m.G1
	if nj == 1 {
		i = cf
		j = bk
		k = c
		l = d
		n = ad
		o = N
		p = e
		r = f
		q = 10
		goto b
	}
	bl = gW
	goto cm
ew:
	mM = m.G2
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = mO - 12
	mP = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(mP)))
	mQ = *(*int32)(unsafe.Add(a, uint32(ei)))
	mR = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	mS = *(*int32)(unsafe.Add(a, uint32(ei)+8))
	ax = mQ
	ej = mR
	ek = mS
	goto ex
L:
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(nb))) = gV
	nc = m.G2
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = ne + 4
	nf = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = gS
	*(*int32)(unsafe.Add(a, uint32(ep)+4)) = gT
	*(*int32)(unsafe.Add(a, uint32(ep)+8)) = gU
	ng = m.G2
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ng))) = ni + 12
	gW = 0
	goto K
ey:
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW - 4
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	el = mZ
	goto ez
eA:
	m.StepsLeft = b - 1
	m1 = Fn4561(m, 16)
	a = m.M
	b = m.StepsLeft
	m2 = m.G1
	if m2 == 1 {
		gS = ax
		gT = ej
		gU = ek
		gV = 0
		goto L
	}
	ay = m1
	goto eB
eC:
	j7 = 0
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = j7
	*(*int64)(unsafe.Add(a, uint32(ay))) = j7
	em = base.B2i32(ax <= 0)
	goto eD
eE:
	if em != 0 {
		goto J
	}
	en = 2
	gI = 3
	gJ = int32(uint32(ax) >> (uint(gI) % 32))
	gK = gJ | int32(uint32(int32(uint32(ax)>>(uint(en)%32))|ax|gJ)>>(uint(en)%32))
	gL = 4
	gM = gK | int32(uint32(gK)>>(uint(gL)%32))
	gN = gM | int32(uint32(gM)>>8)
	gO = int32(uint32(gN) >> 16)
	gP = (gN|gO)<<(uint(en)%32) + gL
	*(*int32)(unsafe.Add(a, uint32(ay))) = gP
	ch = gP << (uint(gI) % 32)
	gQ = gO
	goto eF
eG:
	eo = 1
	m.StepsLeft = b - 1
	m6 = Fn4444(m, eo, ch)
	a = m.M
	b = m.StepsLeft
	m7 = m.G1
	if m7 == eo {
		gS = ch
		gT = gQ
		gU = ay
		gV = eo
		goto L
	}
	gR = m6
	goto eH
eI:
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = gR
	goto J
eJ:
	gW = ay
	goto K
cn:
	*(*int32)(unsafe.Add(a, uint32(cf))) = bl
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	eq = base.B2i32(nl&1 == 0)
	goto co
cp:
	if eq == 0 {
		goto eK
	}
eL:
	eu = bl
	cs = ad
	ct = N
	cu = c + 16
	goto A
eM:
	er = gX
	goto cq
eK:
	gX = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if gX != 0 {
		goto eM
	}
	goto eL
cr:
	es = 0
	no = m.G1
	if no == 2 {
		goto eN
	}
	gZ = es
	g0 = es
eO:
	nv = m.G1
	if nv == 2 {
		goto eP
	}
	g1 = es
eQ:
	nC = m.G1
	if nC == 0 {
		goto eR
	}
	ci = gZ
	cj = g0
eS:
	nF = m.G1
	if nF == 0 {
		goto eT
	}
	ck = ci
eU:
	nH = m.G1
	g4 = 0
	if base.B2i32(nH == g4)|base.B2i32(g1 == g4) != 0 {
		goto eV
	}
	g5 = ck
eW:
	et = g5
M:
	nK = m.G1
	if nK == 0 {
		goto eX
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	nU = m.G1
	if nU == 1 {
		i = er
		j = bl
		k = c
		l = d
		n = ad
		o = N
		p = e
		r = f
		q = 11
		goto b
	}
	O = g7
	goto cs
eN:
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr - 8
	ns = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(ns)))
	nt = *(*int32)(unsafe.Add(a, uint32(gY)))
	nu = *(*int32)(unsafe.Add(a, uint32(gY)+4))
	gZ = nt
	g0 = nu
	goto eO
eY:
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = 0
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP + 4
	nQ = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = ck
	*(*int32)(unsafe.Add(a, uint32(g6)+4)) = cj
	nR = m.G2
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = nT + 8
	g7 = 0
	goto N
eP:
	nw = m.G2
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = ny - 4
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	g1 = nB
	goto eQ
eR:
	nD = m.G0
	g2 = nD - 16
	m.G0 = g2
	nE = *(*int32)(unsafe.Add(a, _consts[73]))
	ci = nE
	cj = g2
	goto eS
eT:
	if ci == 0 {
		goto eZ
	}
	nG = *(*int32)(unsafe.Add(a, _consts[74]))
	if nG == 0 {
		et = ci
		goto M
	}
	g3 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = g3
	ck = g3
	goto eU
eZ:
	et = 18715472
	goto M
eV:
	m.StepsLeft = b - 1
	nI = Fn8833(m, ck)
	a = m.M
	b = m.StepsLeft
	nJ = m.G1
	if nJ == 1 {
		goto eY
	}
	g5 = nI
	goto eW
eX:
	m.G0 = cj + 16
	g7 = et
	goto N
ct:
	if O == 0 {
		goto O
	}
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(O+72))))
	if nW != 0 {
		goto O
	}
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(O+73))))
	if nX == 0 {
		eu = O
		cs = ad
		ct = N
		cu = c + 16
		goto A
	}
O:
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	g8 = 0
	aV = g8
	cl = base.B2i32(nY&1 == g8)
	goto cu
cv:
	if cl != 0 {
		aW = aV
		cp = O
		cq = cl
		cr = N
		goto p
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c+96)))
	n0 = base.B2i32(cm == 0)
	if cm == 0 {
		aW = aV
		cp = O
		cq = cm
		cr = n0
		goto p
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(O)))
	cn = n1
	bm = cm
	bn = v + 12
	goto cw
cx:
	m.StepsLeft = b - 1
	n3 = Fn7433(m, bm, cn, bn)
	a = m.M
	b = m.StepsLeft
	n4 = m.G1
	if n4 == 1 {
		i = aV
		j = cn
		k = c
		l = d
		n = bm
		o = bn
		p = e
		r = f
		q = 12
		goto b
	}
	co = n3
	goto cy
cz:
	g9 = base.B2i32(co == 0)
	if co == 0 {
		aW = aV
		cp = g9
		cq = bm
		cr = bn
		goto p
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ha = n6
	hb = g9
	goto cA
cB:
	he = cp
	hf = aW
	goto cE
cC:
	hd = aW
	goto cD
cF:
	n9 = *(*int32)(unsafe.Add(a, uint32(cu+16)))
	cv = n9
	cw = v + 8
	goto cG
cH:
	m.StepsLeft = b - 1
	Fn7947(m, cv, 1796, cw)
	a = m.M
	b = m.StepsLeft
	ob = m.G1
	if ob == 1 {
		i = cv
		j = cw
		k = c
		l = d
		n = cs
		o = ct
		p = e
		r = f
		q = 13
		goto b
	}
	goto cI
cK:
	od = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ev = base.B2i32(od&1 == 0)
	goto cL
cM:
	if ev == 0 {
		goto e0
	}
e1:
	a0 = cx
	az = bo
	Q = aX
	cI = c + 16
	goto B
e2:
	ew = hh
	goto cN
e0:
	hh = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if hh != 0 {
		goto e2
	}
	goto e1
cO:
	ex = 0
	og = m.G1
	if og == 2 {
		goto e3
	}
	hj = ex
	hk = ex
e4:
	on = m.G1
	if on == 2 {
		goto e5
	}
	hl = ex
e6:
	ou = m.G1
	if ou == 0 {
		goto e7
	}
	cy = hj
	cz = hk
e8:
	ox = m.G1
	if ox == 0 {
		goto e9
	}
	cA = cy
fa:
	oz = m.G1
	ho = 0
	if base.B2i32(oz == ho)|base.B2i32(hl == ho) != 0 {
		goto fb
	}
	hp = cA
fc:
	ey = hp
P:
	oC = m.G1
	if oC == 0 {
		goto fd
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	oM = m.G1
	if oM == 1 {
		i = ew
		j = cx
		k = c
		l = d
		n = bo
		o = aX
		p = e
		r = f
		q = 14
		goto b
	}
	P = hr
	goto cP
e3:
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj - 8
	ok = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(ok)))
	ol = *(*int32)(unsafe.Add(a, uint32(hi)))
	om = *(*int32)(unsafe.Add(a, uint32(hi)+4))
	hj = ol
	hk = om
	goto e4
fe:
	oD = m.G2
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = 0
	oF = m.G2
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = oH + 4
	oI = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = cA
	*(*int32)(unsafe.Add(a, uint32(hq)+4)) = cz
	oJ = m.G2
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = oL + 8
	hr = 0
	goto Q
e5:
	oo = m.G2
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = oq - 4
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	hl = ot
	goto e6
e7:
	ov = m.G0
	hm = ov - 16
	m.G0 = hm
	ow = *(*int32)(unsafe.Add(a, _consts[73]))
	cy = ow
	cz = hm
	goto e8
e9:
	if cy == 0 {
		goto ff
	}
	oy = *(*int32)(unsafe.Add(a, _consts[74]))
	if oy == 0 {
		ey = cy
		goto P
	}
	hn = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(cz)+12)) = hn
	cA = hn
	goto fa
ff:
	ey = 18715472
	goto P
fb:
	m.StepsLeft = b - 1
	oA = Fn8833(m, cA)
	a = m.M
	b = m.StepsLeft
	oB = m.G1
	if oB == 1 {
		goto fe
	}
	hp = oA
	goto fc
fd:
	m.G0 = cz + 16
	hr = ey
	goto Q
cQ:
	if P == 0 {
		goto R
	}
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(P+72))))
	if oO != 0 {
		goto R
	}
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(P+73))))
	if oP == 0 {
		a0 = P
		az = bo
		Q = aX
		cI = c + 16
		goto B
	}
R:
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	hs = 0
	aY = hs
	cB = base.B2i32(oQ&1 == hs)
	goto cR
cS:
	if cB != 0 {
		aZ = aY
		cF = P
		cG = cB
		cH = aX
		goto q
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c+96)))
	oS = base.B2i32(cC == 0)
	if cC == 0 {
		aZ = aY
		cF = P
		cG = cC
		cH = oS
		goto q
	}
	oT = *(*int32)(unsafe.Add(a, uint32(P)))
	cD = oT
	bp = cC
	bq = v + 12
	goto cT
cU:
	m.StepsLeft = b - 1
	oV = Fn7433(m, bp, cD, bq)
	a = m.M
	b = m.StepsLeft
	oW = m.G1
	if oW == 1 {
		i = aY
		j = cD
		k = c
		l = d
		n = bp
		o = bq
		p = e
		r = f
		q = 15
		goto b
	}
	cE = oV
	goto cV
cW:
	ht = base.B2i32(cE == 0)
	if cE == 0 {
		aZ = aY
		cF = ht
		cG = bp
		cH = bq
		goto q
	}
	oY = *(*int32)(unsafe.Add(a, uint32(v)+12))
	hu = oY
	hv = ht
	goto cX
cY:
	hy = cF
	hz = aZ
	goto c1
cZ:
	hx = aZ
	goto c0
c2:
	o1 = *(*int32)(unsafe.Add(a, uint32(cI+44)))
	cJ = base.B2i32(o1 != c)
	goto c3
c4:
	if cJ != 0 {
		eF = cJ
		eG = a0
		cW = c
		eH = az
		eI = Q
		goto dr
	}
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cK = base.B2i32(o3&1 == 0)
	goto c5
c6:
	if cK == 0 {
		goto fg
	}
	hA = cK
fh:
	bt = hA
	bu = a0
	bv = az
	bw = Q
	cU = c + 16
	goto C
fi:
	eA = ez
	goto c7
fg:
	ez = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if ez != 0 {
		goto fi
	}
	hA = ez
	goto fh
c8:
	eB = 0
	o6 = m.G1
	if o6 == 2 {
		goto fj
	}
	hC = eB
	hD = eB
fk:
	pd = m.G1
	if pd == 2 {
		goto fl
	}
	hE = eB
fm:
	pk = m.G1
	if pk == 0 {
		goto fn
	}
	cL = hC
	cM = hD
fo:
	pn = m.G1
	if pn == 0 {
		goto fp
	}
	cN = cL
fq:
	pp = m.G1
	hH = 0
	if base.B2i32(pp == hH)|base.B2i32(hE == hH) != 0 {
		goto fr
	}
	hI = cN
fs:
	eC = hI
S:
	ps = m.G1
	if ps == 0 {
		goto ft
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	pC = m.G1
	if pC == 1 {
		i = eA
		j = a0
		k = c
		l = d
		n = az
		o = Q
		p = e
		r = f
		q = 16
		goto b
	}
	R = hK
	goto c9
fj:
	o7 = m.G2
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = o9 - 8
	pa = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(pa)))
	pb = *(*int32)(unsafe.Add(a, uint32(hB)))
	pc = *(*int32)(unsafe.Add(a, uint32(hB)+4))
	hC = pb
	hD = pc
	goto fk
fu:
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = 0
	pv = m.G2
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(pv))) = px + 4
	py = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = cN
	*(*int32)(unsafe.Add(a, uint32(hJ)+4)) = cM
	pz = m.G2
	pA = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	*(*int32)(unsafe.Add(a, uint32(pz))) = pB + 8
	hK = 0
	goto T
fl:
	pe = m.G2
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(pe))) = pg - 4
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	hE = pj
	goto fm
fn:
	pl = m.G0
	hF = pl - 16
	m.G0 = hF
	pm = *(*int32)(unsafe.Add(a, _consts[73]))
	cL = pm
	cM = hF
	goto fo
fp:
	if cL == 0 {
		goto fv
	}
	po = *(*int32)(unsafe.Add(a, _consts[74]))
	if po == 0 {
		eC = cL
		goto S
	}
	hG = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = hG
	cN = hG
	goto fq
fv:
	eC = 18715472
	goto S
fr:
	m.StepsLeft = b - 1
	pq = Fn8833(m, cN)
	a = m.M
	b = m.StepsLeft
	pr = m.G1
	if pr == 1 {
		goto fu
	}
	hI = pq
	goto fs
ft:
	m.G0 = cM + 16
	hK = eC
	goto T
da:
	if R == 0 {
		goto U
	}
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(R+72))))
	if pE != 0 {
		goto U
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(R+73))))
	if hL == 0 {
		bt = hL
		bu = R
		bv = az
		bw = Q
		cU = c + 16
		goto C
	}
U:
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	hM = 0
	a1 = hM
	cO = base.B2i32(pF&1 == hM)
	goto db
dc:
	if cO != 0 {
		a2 = a1
		cR = R
		cS = cO
		cT = Q
		goto r
	}
	eD = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if eD == 0 {
		a2 = a1
		cR = R
		cS = eD
		cT = Q
		goto r
	}
	pH = *(*int32)(unsafe.Add(a, uint32(R)))
	cP = pH
	br = eD
	bs = v + 12
	goto dd
de:
	m.StepsLeft = b - 1
	pJ = Fn7433(m, br, cP, bs)
	a = m.M
	b = m.StepsLeft
	pK = m.G1
	if pK == 1 {
		i = a1
		j = cP
		k = c
		l = d
		n = br
		o = bs
		p = e
		r = f
		q = 17
		goto b
	}
	cQ = pJ
	goto df
dg:
	hN = base.B2i32(cQ == 0)
	if cQ == 0 {
		a2 = a1
		cR = hN
		cS = br
		cT = bs
		goto r
	}
	pM = *(*int32)(unsafe.Add(a, uint32(v)+12))
	hO = pM
	hP = hN
	goto dh
di:
	hQ = a2
	goto dj
dk:
	hR = c
	goto dl
dm:
	pP = *(*int32)(unsafe.Add(a, uint32(cU+4)))
	cV = pP
	goto dn
do:
	m.StepsLeft = b - 1
	pR = Fn3372(m, d, cV, 0)
	a = m.M
	b = m.StepsLeft
	pS = m.G1
	if pS == 1 {
		i = bt
		j = bu
		k = cV
		l = d
		n = bv
		o = bw
		p = e
		r = f
		q = 18
		goto b
	}
	eE = pR
	goto dp
ds:
	m.StepsLeft = b - 1
	Fn3382(m, d, cW)
	a = m.M
	b = m.StepsLeft
	pV = m.G1
	if pV == 1 {
		i = eF
		j = eG
		k = cW
		l = d
		n = eH
		o = eI
		p = e
		r = f
		q = 19
		goto b
	}
	goto dt
du:
	if e != 0 {
		aj = eJ
		ak = S
		al = eK
		am = d
		an = T
		ao = E
		ap = e
		at = f
		goto d
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)))
	hS = base.B2i32(cX&31 != 2)
	if cX&31 != 2 {
		aj = hS
		ak = S
		al = cX
		am = d
		an = T
		ao = E
		ap = e
		at = f
		goto d
	}
	bx = hS
	eL = base.B2i32(cX&65536 == 0)
	goto dv
dw:
	if eL == 0 {
		goto fw
	}
fx:
	af = bx
	ag = S
	ah = T
	ai = e
	c7 = d + 16
	goto D
fy:
	eM = hT
	goto dx
fw:
	hT = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if hT != 0 {
		goto fy
	}
	goto fx
dy:
	eN = 0
	pZ = m.G1
	if pZ == 2 {
		goto fz
	}
	hV = eN
	hW = eN
fA:
	p6 = m.G1
	if p6 == 2 {
		goto fB
	}
	hX = eN
fC:
	qd = m.G1
	if qd == 0 {
		goto fD
	}
	cY = hV
	cZ = hW
fE:
	qg = m.G1
	if qg == 0 {
		goto fF
	}
	c0 = cY
fG:
	qi = m.G1
	h0 = 0
	if base.B2i32(qi == h0)|base.B2i32(hX == h0) != 0 {
		goto fH
	}
	h1 = c0
fI:
	eO = h1
V:
	ql = m.G1
	if ql == 0 {
		goto fJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	qv = m.G1
	if qv == 1 {
		i = bx
		j = S
		k = eM
		l = d
		n = T
		o = E
		p = e
		r = f
		q = 20
		goto b
	}
	ae = h3
	goto dz
fz:
	p0 = m.G2
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = p2 - 8
	p3 = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(p3)))
	p4 = *(*int32)(unsafe.Add(a, uint32(hU)))
	p5 = *(*int32)(unsafe.Add(a, uint32(hU)+4))
	hV = p4
	hW = p5
	goto fA
fK:
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(qn))) = 0
	qo = m.G2
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(qo))) = qq + 4
	qr = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(qr)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = c0
	*(*int32)(unsafe.Add(a, uint32(h2)+4)) = cZ
	qs = m.G2
	qt = m.G2
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	*(*int32)(unsafe.Add(a, uint32(qs))) = qu + 8
	h3 = 0
	goto W
fB:
	p7 = m.G2
	p8 = m.G2
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	*(*int32)(unsafe.Add(a, uint32(p7))) = p9 - 4
	qa = m.G2
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	hX = qc
	goto fC
fD:
	qe = m.G0
	hY = qe - 16
	m.G0 = hY
	qf = *(*int32)(unsafe.Add(a, _consts[73]))
	cY = qf
	cZ = hY
	goto fE
fF:
	if cY == 0 {
		goto fL
	}
	qh = *(*int32)(unsafe.Add(a, _consts[74]))
	if qh == 0 {
		eO = cY
		goto V
	}
	hZ = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(cZ)+12)) = hZ
	c0 = hZ
	goto fG
fL:
	eO = 18715472
	goto V
fH:
	m.StepsLeft = b - 1
	qj = Fn8833(m, c0)
	a = m.M
	b = m.StepsLeft
	qk = m.G1
	if qk == 1 {
		goto fK
	}
	h1 = qj
	goto fI
fJ:
	m.G0 = cZ + 16
	h3 = eO
	goto W
dA:
	if ae == 0 {
		goto X
	}
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(ae+72))))
	if qx != 0 {
		goto X
	}
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(ae+73))))
	if qy == 0 {
		af = bx
		ag = S
		ah = T
		ai = ae
		c7 = d + 16
		goto D
	}
X:
	h4 = 0
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	c1 = base.B2i32(qz&1 == h4)
	a3 = h4
	goto dB
dC:
	if c1 != 0 {
		c4 = c1
		c5 = S
		a4 = a3
		c6 = T
		goto s
	}
	eP = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if eP == 0 {
		c4 = eP
		c5 = S
		a4 = a3
		c6 = T
		goto s
	}
	qB = *(*int32)(unsafe.Add(a, uint32(ae)))
	c2 = eP
	by = qB
	bz = v + 12
	goto dD
dE:
	m.StepsLeft = b - 1
	qD = Fn7433(m, c2, by, bz)
	a = m.M
	b = m.StepsLeft
	qE = m.G1
	if qE == 1 {
		i = c2
		j = by
		k = a3
		l = d
		n = bz
		o = E
		p = ae
		r = f
		q = 21
		goto b
	}
	c3 = qD
	goto dF
dG:
	if c3 == 0 {
		c4 = c3
		c5 = by
		a4 = a3
		c6 = bz
		goto s
	}
	qG = *(*int32)(unsafe.Add(a, uint32(v)+12))
	h5 = qG
	goto dH
dI:
	h6 = a4
	goto dJ
dK:
	h7 = a4
	goto dL
dM:
	bA = *(*int32)(unsafe.Add(a, uint32(c7+4)))
	if bA == 0 {
		aj = af
		ak = ag
		al = bA
		am = d
		an = ah
		ao = E
		ap = ai
		at = f
		goto d
	}
	if bA&3 != 0 {
		aj = af
		ak = ag
		al = bA
		am = d
		an = ah
		ao = E
		ap = ai
		at = f
		goto d
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(bA)))
	qJ = base.B2i32(h8&31 != 28)
	if h8&31 != 28 {
		aj = af
		ak = ag
		al = qJ
		am = d
		an = ah
		ao = E
		ap = ai
		at = f
		goto d
	}
	h9 = 2
	qK = *(*int32)(unsafe.Add(a, _consts[71]))
	if d == qK {
		bB = h9
		goto Y
	}
	ia = int32(*(*uint16)(unsafe.Add(a, uint32(d+88))))
	if ia == 0 {
		bB = h9
		goto Y
	}
	qL = *(*int32)(unsafe.Add(a, uint32(d+52)))
	qM = *(*int32)(unsafe.Add(a, uint32(qL+ia<<2-4)))
	bB = qM
Y:
	switch bB {
	case 0, 10:
		aj = af
		ak = ag
		al = bB
		am = d
		an = ah
		ao = E
		ap = ai
		at = f
		goto d
	default:
	}
	c8 = bB
	goto dN
dO:
	m.StepsLeft = b - 1
	Fn3367(m, c8, d)
	a = m.M
	b = m.StepsLeft
	qO = m.G1
	if qO == 1 {
		i = af
		j = ag
		k = c8
		l = d
		n = ah
		o = E
		p = ai
		r = f
		q = 22
		goto b
	}
	goto dP
dQ:
	m.G0 = v + 16
	goto E
dS:
	*(*int32)(unsafe.Add(a, uint32(v))) = c9
	qR = *(*int32)(unsafe.Add(a, _consts[72]))
	da = qR
	goto dT
dU:
	m.StepsLeft = b - 1
	Fn3962(m, da, 16803706, v)
	a = m.M
	b = m.StepsLeft
	qT = m.G1
	if qT == 1 {
		i = eQ
		j = eR
		k = c9
		l = da
		n = eS
		o = eT
		p = eU
		r = fv
		q = 23
		goto b
	}
	goto dV
dW:
	base.Wasm_trap_unreachable()
	for {
	}
dX:
	qW = *(*int32)(unsafe.Add(a, _consts[75]))
	eV = qW
	goto dY
dZ:
	m.StepsLeft = b - 1
	Fn3962(m, eV, 16820937, 0)
	a = m.M
	b = m.StepsLeft
	qY = m.G1
	if qY == 1 {
		i = bC
		j = bD
		k = bE
		l = eV
		n = bG
		o = bH
		p = bI
		r = bT
		q = 24
		goto b
	}
	goto d0
d1:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	m.StepsLeft = b - 1
	Fn6027(m, u, C)
	a = m.M
	b = m.StepsLeft
	rc = m.G1
	if rc == 1 {
		Z = u
		aa = C
		ab = 2
		goto c
	}
	goto aK
aM:
	m.StepsLeft = b - 1
	Fn8478(m, u, C)
	a = m.M
	b = m.StepsLeft
	rf = m.G1
	if rf == 1 {
		Z = u
		aa = C
		ab = 3
		goto c
	}
	goto l
aN:
	db = 0
	rh = m.G1
	if rh == 2 {
		goto fM
	}
	id = db
	bJ = C
	t = u
	ie = B
fN:
	rq = m.G1
	if rq == 2 {
		goto fO
	}
	ig = db
fP:
	rx = m.G1
	if rx == 0 {
		goto fQ
	}
	e5 = id
	e6 = ie
fR:
	r9 = m.G1
	i2 = 0
	if base.B2i32(r9 == i2)|base.B2i32(ig == i2) != 0 {
		goto fS
	}
fT:
	uA = m.G1
	if uA == 0 {
		goto fU
	}
Z:
	uK = m.G1
	if uK == 1 {
		Z = u
		aa = C
		ab = 4
		goto c
	}
	goto aO
fM:
	ri = m.G2
	rj = m.G2
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	*(*int32)(unsafe.Add(a, uint32(ri))) = rk - 16
	rl = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(rl)))
	rm = *(*int32)(unsafe.Add(a, uint32(dc)))
	rn = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	ro = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	rp = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	id = rp
	bJ = ro
	t = rm
	ie = rn
	goto fN
fV:
	uB = m.G2
	uC = *(*int32)(unsafe.Add(a, uint32(uB)))
	*(*int32)(unsafe.Add(a, uint32(uC))) = 0
	uD = m.G2
	uE = m.G2
	uF = *(*int32)(unsafe.Add(a, uint32(uE)))
	*(*int32)(unsafe.Add(a, uint32(uD))) = uF + 4
	uG = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(uG)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = t
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(dz)+8)) = e5
	*(*int32)(unsafe.Add(a, uint32(dz)+12)) = e6
	uH = m.G2
	uI = m.G2
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)))
	*(*int32)(unsafe.Add(a, uint32(uH))) = uJ + 16
	goto Z
fO:
	rr = m.G2
	rs = m.G2
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(rr))) = rt - 4
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	ig = rw
	goto fP
fQ:
	ry = m.G0
	eW = ry - 16
	m.G0 = eW
	eX = 0
	ih = *(*int32)(unsafe.Add(a, _consts[2]))
	if ih == eX {
		goto fW
	}
	dd = ih
fX:
	if dd != 0 {
		goto fY
	}
fZ:
	de = dd
aa:
	rB = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if rB == 1 {
		goto f0
	}
f1:
	if de == 0 {
		goto f2
	}
	ik = de + 328
f3:
	rH = *(*int32)(unsafe.Add(a, uint32(ik)))
	il = rH
f4:
	eZ = il
f5:
	e0 = *(*int32)(unsafe.Add(a, uint32(bJ&-65536)))
	wl = *(*int64)(unsafe.Add(a, uint32(e0+8)))
	rJ = *(*int32)(unsafe.Add(a, uint32(e0+4)))
	im = base.I32_wrap_i64(int64(uint64(wl*base.I64_extend_i32_u(bJ-rJ)) >> 48))
	rK = *(*int32)(unsafe.Add(a, uint32(e0+int32(uint32(im)>>3)&8188+60)))
	if int32(uint32(rK)>>(uint(im)%32))&1 != 0 {
		goto f6
	}
f7:
	e5 = eZ
	e6 = eW
	goto fR
f8:
	rI = *(*int32)(unsafe.Add(a, uint32(dd+328)))
	eZ = rI
	goto f5
fW:
	eY = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(eW)+12)) = eY
	if eY == 0 {
		de = eX
		goto aa
	}
	ii = *(*int32)(unsafe.Add(a, uint32(eY+28)))
	if ii == 0 {
		de = eX
		goto aa
	}
	rz = *(*int32)(unsafe.Add(a, uint32(ii+12)))
	dd = rz
	goto fX
fY:
	rA = *(*int32)(unsafe.Add(a, _consts[3]))
	if rA == 0 {
		goto f8
	}
	goto fZ
f0:
	rC = *(*int32)(unsafe.Add(a, _consts[1]))
	ij = rC + 616
	rD = *(*int32)(unsafe.Add(a, uint32(ij)))
	if rD != 0 {
		ik = ij
		goto f3
	}
	goto f1
f2:
	rE = *(*int32)(unsafe.Add(a, _consts[1]))
	rF = *(*int32)(unsafe.Add(a, uint32(rE+32)))
	rG = *(*int32)(unsafe.Add(a, uint32(rF+328)))
	il = rG
	goto f4
f6:
	df = t & -65536
	V = *(*int32)(unsafe.Add(a, uint32(df)))
	fw = *(*int64)(unsafe.Add(a, uint32(V+8)))
	in = *(*int32)(unsafe.Add(a, uint32(V+4)))
	dg = base.I32_wrap_i64(int64(uint64(fw*base.I64_extend_i32_u(t-in)) >> 48))
	a5 = int32(1) << (uint(dg) % 32)
	dh = int32(uint32(dg) >> 5)
	rL = *(*int32)(unsafe.Add(a, uint32(V+dh<<2+60)))
	if a5&rL == 0 {
		goto f9
	}
ga:
	goto f7
f9:
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if rM&32 != 0 {
		goto gb
	}
	iB = V + 2108
	iC = int32(uint32(dg) >> 2)
	iD = iB + iC&16376
	iE = int32(int64(a5) ^ int64(int32(-1)))
	rT = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iE & rT
	iF = iB + (iC|4)&16380
	rU = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = rU & iE
	iG = *(*int32)(unsafe.Add(a, uint32(t)))
	if iG&256 == 0 {
		goto gc
	}
	rV = *(*int32)(unsafe.Add(a, uint32(t)))
	bL = rV
gd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iH = bL & -33
	if bL != iH {
		goto ge
	}
gf:
	iJ = *(*int32)(unsafe.Add(a, uint32(df)))
	wm = *(*int64)(unsafe.Add(a, uint32(iJ+8)))
	bM = iJ
	dP = wm
u:
	r7 = *(*int32)(unsafe.Add(a, uint32(bM+4)))
	i0 = base.I32_wrap_i64(int64(uint64(dP*base.I64_extend_i32_u(t-r7)) >> 48))
	i1 = bM + int32(uint32(i0)>>3)&8188 + 60
	r8 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = int32(int64(r8) | int64(int32(1)<<(uint(i0)%32)))
	goto ga
ab:
	iN = aA + 316
	rX = *(*int32)(unsafe.Add(a, uint32(iN+iL<<2)))
	if rX&iK != 0 {
		goto gg
	}
gh:
	iP = base.I32_wrap_i64(int64(uint64(fx*base.I64_extend_i32_u(t-iM)) >> 48))
	e3 = int32(1) << (uint(iP) % 32)
	iQ = int32(uint32(iP) >> 5)
	iR = iN + iQ<<2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	if e3&iS == 0 {
		goto gi
	}
gj:
	iT = aA + 572
	r0 = *(*int32)(unsafe.Add(a, uint32(iT+iQ<<2)))
	if e3&r0 != 0 {
		goto gk
	}
	iU = aA + 28
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(iU))))
	iV = 4
	r2 = r1 | iV
	*(*uint8)(unsafe.Add(a, uint32(iU))) = uint8(r2)
	e4 = *(*int32)(unsafe.Add(a, uint32(df)))
	j9 = *(*int64)(unsafe.Add(a, uint32(e4+8)))
	r3 = *(*int32)(unsafe.Add(a, uint32(e4+iV)))
	iW = base.I32_wrap_i64(int64(uint64(j9*base.I64_extend_i32_u(t-r3)) >> 48))
	iX = iT + int32(uint32(iW)>>3)&8188
	r4 = *(*int32)(unsafe.Add(a, uint32(iX)))
	iY = 1
	*(*int32)(unsafe.Add(a, uint32(iX))) = int32(int64(r4) | int64(iY<<(uint(iW)%32)))
	r5 = *(*int32)(unsafe.Add(a, uint32(aA+36)))
	iZ = r5 + 792
	r6 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = r6 + iY
	bM = e4
	dP = j9
	goto u
gc:
	*(*int32)(unsafe.Add(a, uint32(t))) = iG & -289
	bM = V
	dP = fw
	goto u
gl:
	*(*int32)(unsafe.Add(a, uint32(t))) = iw & -289
	aA = V
	iK = a5
	iL = dh
	iM = in
	fx = fw
	goto ab
gb:
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(eZ+1400))))
	if rN != 0 {
		goto ac
	}
	io = V + dh<<2 + 1084
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	if ip&a5 == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(io))) = ip & int32(int64(a5)^int64(int32(-1)))
ac:
	iq = 2
	ir = V + dh<<(uint(iq)%32) + 572
	rO = *(*int32)(unsafe.Add(a, uint32(ir)))
	e1 = int32(int64(a5) ^ int64(int32(-1)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = rO & e1
	is = V + 2108
	it = int32(uint32(dg) >> (uint(iq) % 32))
	iu = is + it&16376
	rP = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = rP & e1
	iv = is + (it|4)&16380
	rQ = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = rQ & e1
	iw = *(*int32)(unsafe.Add(a, uint32(t)))
	if iw&256 == 0 {
		goto gl
	}
	rR = *(*int32)(unsafe.Add(a, uint32(t)))
	bK = rR
gm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ix = bK & -33
	if bK != ix {
		goto gn
	}
gp:
	e2 = *(*int32)(unsafe.Add(a, uint32(df)))
	j8 = *(*int64)(unsafe.Add(a, uint32(e2+8)))
	iz = *(*int32)(unsafe.Add(a, uint32(e2+4)))
	iA = base.I32_wrap_i64(int64(uint64(j8*base.I64_extend_i32_u(t-iz)) >> 48))
	aA = e2
	iK = int32(1) << (uint(iA) % 32)
	iL = int32(uint32(iA) >> 5)
	iM = iz
	fx = j8
	goto ab
gn:
	di = *(*int32)(unsafe.Add(a, uint32(t)))
	rS = base.B2i32(di == bK)
	if di == bK {
		goto gq
	}
	iy = di
gr:
	*(*int32)(unsafe.Add(a, uint32(t))) = iy
	if rS == 0 {
		bK = di
		goto gm
	}
	goto gp
gq:
	iy = ix
	goto gr
ge:
	dj = *(*int32)(unsafe.Add(a, uint32(t)))
	rW = base.B2i32(dj == bL)
	if dj == bL {
		goto gs
	}
	iI = dj
gt:
	*(*int32)(unsafe.Add(a, uint32(t))) = iI
	if rW == 0 {
		bL = dj
		goto gd
	}
	goto gf
gs:
	iI = iH
	goto gt
gg:
	rY = *(*int32)(unsafe.Add(a, uint32(aA+36)))
	iO = rY + 804
	rZ = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = rZ - 1
	goto gh
gi:
	*(*int32)(unsafe.Add(a, uint32(iR))) = int32(int64(e3) | int64(iS))
	goto gj
gk:
	bM = aA
	dP = fx
	goto u
fS:
	sa = m.G1
	if sa == 2 {
		goto gu
	}
	A = bJ
	i3 = 0
	i4 = db
	aq = t
	x = e5
	aC = B
	a6 = B
gv:
	sm = m.G1
	if sm == 2 {
		goto gw
	}
	ar = db
gx:
	st = m.G1
	if st == 0 {
		goto gy
	}
	aD = i3
	y = i4
gz:
	sv = m.G1
	if sv == 0 {
		goto gA
	}
	dk = aD
	dl = a6
gB:
	sA = m.G1
	if sA == 0 {
		goto gC
	}
	dm = dk
gD:
	sB = m.G1
	i7 = 0
	if base.B2i32(sB == i7)|base.B2i32(ar == i7) != 0 {
		goto gE
	}
gF:
	tc = m.G1
	if tc == 0 {
		goto gG
	}
	jq = dl
gH:
	jr = dm
	G = jq
gI:
	te = m.G1
	if te == 0 {
		goto gJ
	}
	dt = jr
	aE = aC
gK:
	tg = m.G1
	if base.B2i32(tg == 0)|base.B2i32(ar == 1) != 0 {
		goto gL
	}
	du = dt
gM:
	tj = m.G1
	if tj == 0 {
		goto gN
	}
	dv = A
	dw = du
gO:
	tl = m.G1
	if base.B2i32(tl == 0)|base.B2i32(ar == 2) != 0 {
		goto gP
	}
	D = dv
gQ:
	tX = m.G1
	if base.B2i32(tX == 0)|base.B2i32(ar == 3) != 0 {
		goto gR
	}
	X = dw
gS:
	t0 = m.G1
	if t0 == 0 {
		goto gT
	}
	a8 = aE
gU:
	t3 = m.G1
	if t3 == 0 {
		goto gV
	}
gW:
	t4 = m.G1
	if base.B2i32(t4 == 0)|base.B2i32(ar == 4) != 0 {
		goto gX
	}
v:
	t6 = m.G1
	if t6 == 0 {
		goto gY
	}
	bO = x
gZ:
	t8 = m.G1
	if base.B2i32(t8 == 0)|base.B2i32(ar == 5) != 0 {
		goto g0
	}
g1:
	ub = m.G1
	if ub == 0 {
		goto g2
	}
g3:
	a9 = D
	ba = X
	bb = bO
	bc = a8
	bd = G
f:
	ui = m.G1
	if ui == 0 {
		goto g4
	}
	Y = a9
	jH = ba
	jI = bb
	jJ = bc
	jK = bd
g5:
	uj = m.G1
	if uj == 0 {
		goto g6
	}
g7:
	un = m.G1
	if base.B2i32(un == 0)|base.B2i32(ar == 6) != 0 {
		goto g8
	}
g9:
	up = m.G1
	if up == 0 {
		goto ha
	}
ad:
	uz = m.G1
	if uz == 1 {
		goto fV
	}
	goto fT
gu:
	sb = m.G2
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	*(*int32)(unsafe.Add(a, uint32(sb))) = sd - 28
	se = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(se)))
	sf = *(*int32)(unsafe.Add(a, uint32(aB)))
	sg = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	sh = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	si = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	sj = *(*int32)(unsafe.Add(a, uint32(aB)+24))
	sk = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	sl = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	A = sg
	i3 = sl
	i4 = sh
	aq = sk
	x = sf
	aC = si
	a6 = sj
	goto gv
e:
	uq = m.G2
	ur = *(*int32)(unsafe.Add(a, uint32(uq)))
	*(*int32)(unsafe.Add(a, uint32(ur))) = aK
	us = m.G2
	ut = m.G2
	uu = *(*int32)(unsafe.Add(a, uint32(ut)))
	*(*int32)(unsafe.Add(a, uint32(us))) = uu + 4
	uv = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(uv)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aH
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(aL)+20)) = aI
	*(*int32)(unsafe.Add(a, uint32(aL)+24)) = aJ
	uw = m.G2
	ux = m.G2
	uy = *(*int32)(unsafe.Add(a, uint32(ux)))
	*(*int32)(unsafe.Add(a, uint32(uw))) = uy + 28
	goto ad
gw:
	sn = m.G2
	so = m.G2
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	*(*int32)(unsafe.Add(a, uint32(sn))) = sp - 4
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	ar = ss
	goto gx
gy:
	su = m.G0
	i5 = su - 16
	m.G0 = i5
	aD = base.B2i32(A == 0)
	y = i5
	goto gz
gA:
	if aD != 0 {
		a9 = A
		ba = aD
		bb = x
		bc = aC
		bd = a6
		goto f
	}
	if A&3 != 0 {
		a9 = A
		ba = aD
		bb = x
		bc = aC
		bd = a6
		goto f
	}
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if sw&128 == 0 {
		a9 = A
		ba = aD
		bb = x
		bc = aC
		bd = a6
		goto f
	}
	sx = *(*int32)(unsafe.Add(a, uint32(A&-65536)))
	sy = *(*int32)(unsafe.Add(a, uint32(sx+36)))
	if sy != x {
		a9 = A
		ba = aD
		bb = x
		bc = aC
		bd = a6
		goto f
	}
	i6 = 0
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = i6
	sz = *(*int32)(unsafe.Add(a, _consts[2]))
	dk = sz
	dl = i6
	goto gB
gC:
	if dk != 0 {
		jr = dk
		G = dl
		goto gI
	}
	dm = y + 12
	goto gD
gE:
	bN = 0
	sC = m.G1
	if sC == 2 {
		goto hb
	}
	do = dm
	i8 = bN
	i9 = bN
	ja = bN
hc:
	sL = m.G1
	if sL == 2 {
		goto hd
	}
	jb = bN
he:
	sS = m.G1
	if sS == 0 {
		goto hf
	}
	jh = bN
	dq = i8
	ji = i9
	dr = ja
hg:
	sW = m.G1
	if sW == 0 {
		goto hh
	}
	e9 = ji
hi:
	sZ = m.G1
	jp = 0
	if base.B2i32(sZ == jp)|base.B2i32(jb == jp) != 0 {
		goto hj
	}
ae:
	s1 = m.G1
	if s1 == 0 {
		goto hk
	}
af:
	tb = m.G1
	if tb == 1 {
		aF = A
		aG = dm
		aH = x
		aI = aC
		aJ = dl
		aK = 0
		goto e
	}
	goto gF
hb:
	sD = m.G2
	sE = m.G2
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	*(*int32)(unsafe.Add(a, uint32(sD))) = sF - 16
	sG = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(sG)))
	sH = *(*int32)(unsafe.Add(a, uint32(dn)))
	sI = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	sJ = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	sK = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	do = sH
	i8 = sK
	i9 = sI
	ja = sJ
	goto hc
hl:
	s2 = m.G2
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	*(*int32)(unsafe.Add(a, uint32(s3))) = 0
	s4 = m.G2
	s5 = m.G2
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	*(*int32)(unsafe.Add(a, uint32(s4))) = s6 + 4
	s7 = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(s7)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = do
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = e9
	*(*int32)(unsafe.Add(a, uint32(ds)+8)) = dr
	*(*int32)(unsafe.Add(a, uint32(ds)+12)) = dq
	s8 = m.G2
	s9 = m.G2
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	*(*int32)(unsafe.Add(a, uint32(s8))) = ta + 16
	goto af
hd:
	sM = m.G2
	sN = m.G2
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	*(*int32)(unsafe.Add(a, uint32(sM))) = sO - 4
	sP = m.G2
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)))
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)))
	jb = sR
	goto he
hf:
	sT = m.G0
	e7 = sT - 16
	m.G0 = e7
	jc = *(*int32)(unsafe.Add(a, _consts[1]))
	jd = *(*int32)(unsafe.Add(a, _consts[2]))
	if jd != 0 {
		dp = jd
		goto ag
	}
	je = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(e7)+8)) = je
	jf = 0
	jg = *(*int32)(unsafe.Add(a, uint32(je+28)))
	if jg == jf {
		dp = jf
		goto ag
	}
	sU = *(*int32)(unsafe.Add(a, uint32(jg+12)))
	dp = sU
ag:
	sV = *(*int32)(unsafe.Add(a, uint32(jc+44)))
	jh = base.B2i32(dp != sV)
	dq = e7
	ji = dp
	dr = jc
	goto hg
hh:
	if jh == 0 {
		goto hm
	}
	jl = *(*int32)(unsafe.Add(a, _consts[2]))
	if jl != 0 {
		e8 = jl
		goto ah
	}
	jm = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(dq)+12)) = jm
	jn = 0
	jo = *(*int32)(unsafe.Add(a, uint32(jm+28)))
	if jo == jn {
		e8 = jn
		goto ah
	}
	sY = *(*int32)(unsafe.Add(a, uint32(jo+12)))
	e8 = sY
ah:
	e9 = e8
	goto hi
hm:
	jj = dr + 48
	sX = *(*int32)(unsafe.Add(a, uint32(jj)))
	jk = sX + 1
	*(*int32)(unsafe.Add(a, uint32(jj))) = jk
	*(*int32)(unsafe.Add(a, uint32(do))) = jk
	goto ae
hj:
	m.StepsLeft = b - 1
	Fn9054(m, e9, dr, do)
	a = m.M
	b = m.StepsLeft
	s0 = m.G1
	if s0 == 1 {
		goto hl
	}
	goto ae
hk:
	m.G0 = dq + 16
	goto af
gG:
	td = *(*int32)(unsafe.Add(a, uint32(y)+12))
	jq = td
	goto gH
gJ:
	tf = *(*int32)(unsafe.Add(a, uint32(x+556)))
	dt = tf
	aE = y + 4
	goto gK
gL:
	m.StepsLeft = b - 1
	th = Fn7433(m, dt, A, aE)
	a = m.M
	b = m.StepsLeft
	js = 1
	ti = m.G1
	if ti == js {
		aF = A
		aG = dt
		aH = x
		aI = aE
		aJ = G
		aK = js
		goto e
	}
	du = th
	goto gM
gN:
	jt = base.B2i32(du == 0)
	if du == 0 {
		Y = A
		jH = jt
		jI = x
		jJ = aE
		jK = G
		goto g5
	}
	tk = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dv = tk
	dw = jt
	goto gO
gP:
	fa = 0
	tm = m.G1
	if tm == 2 {
		goto hn
	}
	as = dv
	ju = fa
	jv = fa
ho:
	tu = m.G1
	if tu == 2 {
		goto hp
	}
	fc = fa
hq:
	tB = m.G1
	if tB == 0 {
		goto hr
	}
	dx = ju
	a7 = jv
hs:
	tE = m.G1
	jy = 0
	if base.B2i32(tE == jy)|base.B2i32(fc == jy) != 0 {
		goto ht
	}
	W = dx
hu:
	tH = m.G1
	if tH == 0 {
		goto hv
	}
	fd = as
hw:
	tK = m.G1
	if base.B2i32(tK == 0)|base.B2i32(fc == 1) != 0 {
		goto hx
	}
hy:
	tM = m.G1
	if tM == 0 {
		goto hz
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	tW = m.G1
	if tW == 1 {
		aF = dv
		aG = dw
		aH = x
		aI = aE
		aJ = G
		aK = 2
		goto e
	}
	D = ff
	goto gQ
hn:
	tn = m.G2
	to = m.G2
	tp = *(*int32)(unsafe.Add(a, uint32(to)))
	*(*int32)(unsafe.Add(a, uint32(tn))) = tp - 12
	tq = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(tq)))
	tr = *(*int32)(unsafe.Add(a, uint32(fb)))
	ts = *(*int32)(unsafe.Add(a, uint32(fb)+8))
	tt = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	as = tr
	ju = tt
	jv = ts
	goto ho
ai:
	tN = m.G2
	tO = *(*int32)(unsafe.Add(a, uint32(tN)))
	*(*int32)(unsafe.Add(a, uint32(tO))) = jE
	tP = m.G2
	tQ = m.G2
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	*(*int32)(unsafe.Add(a, uint32(tP))) = tR + 4
	tS = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(tS)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = jC
	*(*int32)(unsafe.Add(a, uint32(fe)+4)) = jD
	*(*int32)(unsafe.Add(a, uint32(fe)+8)) = a7
	tT = m.G2
	tU = m.G2
	tV = *(*int32)(unsafe.Add(a, uint32(tU)))
	*(*int32)(unsafe.Add(a, uint32(tT))) = tV + 12
	ff = 0
	goto w
hp:
	tv = m.G2
	tw = m.G2
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	*(*int32)(unsafe.Add(a, uint32(tv))) = tx - 4
	ty = m.G2
	tz = *(*int32)(unsafe.Add(a, uint32(ty)))
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	fc = tA
	goto hq
hr:
	jw = *(*int32)(unsafe.Add(a, uint32(as)))
	if jw&8192 != 0 {
		goto hA
	}
	tC = *(*int32)(unsafe.Add(a, uint32(as+12)))
	jx = tC
hB:
	tD = *(*int32)(unsafe.Add(a, _consts[76]))
	dx = tD
	a7 = jx
	goto hs
hA:
	jx = int32(uint32(jw)>>15) & 127
	goto hB
ht:
	m.StepsLeft = b - 1
	tF = Fn3032(m, dx, a7)
	a = m.M
	b = m.StepsLeft
	tG = m.G1
	if tG == 1 {
		jC = as
		jD = dx
		jE = 0
		goto ai
	}
	W = tF
	goto hu
hv:
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	if tI&32 != 0 {
		goto hC
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(as+20)))
	jz = tJ
hD:
	fd = jz
	goto hw
hC:
	jz = as + 12
	goto hD
hx:
	m.StepsLeft = b - 1
	Fn3036(m, W, 0, a7, fd, W)
	a = m.M
	b = m.StepsLeft
	jA = 1
	tL = m.G1
	if tL == jA {
		jC = fd
		jD = W
		jE = jA
		goto ai
	}
	goto hy
hz:
	jB = *(*int32)(unsafe.Add(a, uint32(W)))
	if jB&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(W+12))) = a7
		ff = W
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = jB&-4161537 | a7<<15
	ff = W
	goto w
gR:
	m.StepsLeft = b - 1
	tY = Fn4450(m, aq)
	a = m.M
	b = m.StepsLeft
	tZ = m.G1
	if tZ == 1 {
		aF = D
		aG = dw
		aH = x
		aI = aE
		aJ = G
		aK = 3
		goto e
	}
	X = tY
	goto gS
gT:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = D
	t1 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if t1&32 != 0 {
		goto hE
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(D+20)))
	jF = t2
hF:
	*(*int32)(unsafe.Add(a, uint32(jF))) = X
	a8 = base.B2i32(X == 0)
	goto gU
hE:
	jF = D + 12
	goto hF
gV:
	if a8 != 0 {
		goto v
	}
	if X&3 != 0 {
		goto v
	}
	goto gW
gX:
	m.StepsLeft = b - 1
	Fn4436(m, D, X)
	a = m.M
	b = m.StepsLeft
	t5 = m.G1
	if t5 == 1 {
		aF = D
		aG = X
		aH = x
		aI = a8
		aJ = G
		aK = 4
		goto e
	}
	goto v
gY:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = y + 12
	t7 = *(*int32)(unsafe.Add(a, uint32(x+556)))
	bO = t7
	goto gZ
g0:
	m.StepsLeft = b - 1
	t9 = Fn7436(m, bO, aq, D)
	a = m.M
	b = m.StepsLeft
	ua = m.G1
	if ua == 1 {
		aF = D
		aG = X
		aH = bO
		aI = a8
		aJ = G
		aK = 5
		goto e
	}
	goto g1
g2:
	if aq == 0 {
		goto aj
	}
	if aq&3 != 0 {
		goto aj
	}
	uc = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = uc | 128
aj:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = G
	ud = *(*int32)(unsafe.Add(a, _consts[2]))
	if ud != 0 {
		a9 = D
		ba = X
		bb = bO
		bc = a8
		bd = G
		goto f
	}
	dy = *(*int32)(unsafe.Add(a, _consts[1]))
	ue = *(*int32)(unsafe.Add(a, uint32(dy+184)))
	uf = *(*int32)(unsafe.Add(a, uint32(dy+44)))
	if ue == uf {
	}
	fg = dy + 48
	ug = *(*int32)(unsafe.Add(a, uint32(fg)))
	jG = ug - 1
	*(*int32)(unsafe.Add(a, uint32(fg))) = jG
	*(*int32)(unsafe.Add(a, uint32(y+12))) = jG
	uh = *(*int32)(unsafe.Add(a, uint32(fg)))
	if uh == 0 {
		goto hG
	}
hH:
	goto g3
hG:
	*(*int32)(unsafe.Add(a, uint32(dy+44))) = 0
	goto hH
g4:
	m.G0 = y + 16
	goto ad
g6:
	if Y == 0 {
		goto ak
	}
	if Y&3 != 0 {
		goto ak
	}
	uk = *(*int32)(unsafe.Add(a, uint32(Y)))
	jL = uk & 31
hI:
	switch jL {
	case 0:
		jO = 16928396
		goto al
	case 1:
		goto hJ
	case 2:
		goto hK
	case 3:
		goto hL
	case 4:
		goto hM
	case 5:
		goto hN
	case 6:
		goto hO
	case 7:
		goto hP
	case 8:
		goto hQ
	case 9:
		goto hR
	case 10:
		goto hS
	case 11:
		goto hT
	case 12:
		goto hU
	case 13:
		goto hV
	case 14:
		goto hW
	case 15:
		goto hX
	default:
	case 17:
		goto hY
	case 18:
		goto hZ
	case 19:
		goto h0
	case 20:
		goto h1
	case 21:
		goto h2
	case 22:
		goto h3
	case 26:
		goto h4
	case 28:
		goto h5
	case 29:
		goto h6
	case 30:
		goto h7
	}
	g = 16836811
a:
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	goto g7
al:
	g = jO
	goto a
h8:
	um = *(*int32)(unsafe.Add(a, uint32(fh<<2)+uint32(_consts[68])))
	jO = um
	goto al
ak:
	fh = base.I32_rotl(Y, int32(31))
	if base.B2i32(uint32(fh) <= 5)&(int32(base.Ui32(int32(43))>>(uint(fh)%32))&1) != 0 {
		goto h8
	}
	jL = Y&1 | 20
	goto hI
hU:
	if Y == 0 {
		goto h9
	}
	ul = *(*int32)(unsafe.Add(a, uint32(Y+16)))
	jM = *(*int32)(unsafe.Add(a, uint32(ul&-2)))
	if jM != 0 {
		goto ia
	}
	jN = 16936236
ib:
	g = jN
	goto a
h6:
	g = 16929242
	goto a
h7:
	g = 16934859
	goto a
h5:
	g = 16917376
	goto a
h4:
	g = 16921745
	goto a
h3:
	g = 16927110
	goto a
h2:
	g = 16923937
	goto a
h1:
	g = 16924130
	goto a
h0:
	g = 16928000
	goto a
hZ:
	g = 16927631
	goto a
hY:
	g = 16924494
	goto a
hX:
	g = 16925202
	goto a
hW:
	g = 16913688
	goto a
hV:
	g = 16925962
	goto a
hT:
	g = 16928950
	goto a
hS:
	g = 16923946
	goto a
hR:
	g = 16916356
	goto a
hQ:
	g = 16925930
	goto a
hP:
	g = 16913402
	goto a
hO:
	g = 16921428
	goto a
hN:
	g = 16926342
	goto a
hM:
	g = 16916496
	goto a
hL:
	g = 16928873
	goto a
hK:
	g = 16917320
	goto a
hJ:
	g = 16916480
	goto a
h9:
	g = 16936236
	goto a
ia:
	jN = jM
	goto ib
g8:
	m.StepsLeft = b - 1
	Fn3982(m, 16817427, y)
	a = m.M
	b = m.StepsLeft
	uo = m.G1
	if uo == 1 {
		aF = Y
		aG = jH
		aH = jI
		aI = jJ
		aJ = jK
		aK = 6
		goto e
	}
	goto g9
ha:
	base.Wasm_trap_unreachable()
	for {
	}
fU:
	m.G0 = e6 + 16
	goto Z
aP:
	m.G0 = au + 32
	m.StepsLeft = b
	return
aQ:
	uN = *(*int32)(unsafe.Add(a, _consts[72]))
	bP = uN
	goto aR
aS:
	dA = 0
	uP = m.G1
	if uP == 2 {
		goto ic
	}
	aM = u
	jP = dA
	jQ = dA
	jR = dA
id:
	uY = m.G1
	if uY == 2 {
		goto ie
	}
	jS = dA
ig:
	u5 = m.G1
	if u5 == 0 {
		goto ih
	}
	fj = aM
	dC = jP
	fk = jQ
	fl = jR
ii:
	u9 = m.G1
	jU = 0
	if base.B2i32(u9 == jU)|base.B2i32(jS == jU) != 0 {
		goto ij
	}
	dD = dC
ik:
	vc = m.G1
	if vc == 0 {
		goto il
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	vo = m.G1
	if vo == 1 {
		Z = u
		aa = bP
		ab = 5
		goto c
	}
	fn = jW
	goto aT
ic:
	uQ = m.G2
	uR = m.G2
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	*(*int32)(unsafe.Add(a, uint32(uQ))) = uS - 16
	uT = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(uT)))
	uU = *(*int32)(unsafe.Add(a, uint32(dB)))
	uV = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	uW = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	uX = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	aM = uU
	jP = uV
	jQ = uX
	jR = uW
	goto id
im:
	vf = m.G2
	vg = *(*int32)(unsafe.Add(a, uint32(vf)))
	*(*int32)(unsafe.Add(a, uint32(vg))) = 0
	vh = m.G2
	vi = m.G2
	vj = *(*int32)(unsafe.Add(a, uint32(vi)))
	*(*int32)(unsafe.Add(a, uint32(vh))) = vj + 4
	vk = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(vk)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = fj
	*(*int32)(unsafe.Add(a, uint32(dE)+4)) = dC
	*(*int32)(unsafe.Add(a, uint32(dE)+8)) = fl
	*(*int32)(unsafe.Add(a, uint32(dE)+12)) = fk
	vl = m.G2
	vm = m.G2
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	*(*int32)(unsafe.Add(a, uint32(vl))) = vn + 16
	jW = 0
	goto am
ie:
	uZ = m.G2
	u0 = m.G2
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)))
	*(*int32)(unsafe.Add(a, uint32(uZ))) = u1 - 4
	u2 = m.G2
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)))
	jS = u4
	goto ig
ih:
	u6 = m.G0
	fi = u6 - 16
	m.G0 = fi
	if aM == 0 {
		goto an
	}
	if aM&3 != 0 {
		goto an
	}
	bQ = aM + 4
j:
	u7 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	m.StepsLeft = b - 1
	u8 = Fn6025(m, u7)
	a = m.M
	b = m.StepsLeft
	fj = 0
	dC = u8
	fk = fi + 15
	fl = fi
	goto ii
an:
	switch aM {
	case 0:
		bQ = 18731348
		goto j
	default:
	case 2:
		goto in
	case 6:
		goto io
	}
	if aM&1 != 0 {
		goto ip
	}
	jT = 18732892
iq:
	bQ = jT
	goto j
io:
	bQ = 18731344
	goto j
in:
	bQ = 18731340
	goto j
ip:
	jT = 18731276
	goto iq
ij:
	m.StepsLeft = b - 1
	va = Fn8399(m, dC, fk, 4621)
	a = m.M
	b = m.StepsLeft
	vb = m.G1
	if vb == 1 {
		goto im
	}
	dD = va
	goto ik
il:
	if dD == 2 {
		fm = fj
		goto ao
	}
	jV = dD + 16
	vd = int32(*(*uint8)(unsafe.Add(a, uint32(dD)+1)))
	if vd&32 == 0 {
		fm = jV
		goto ao
	}
	ve = *(*int32)(unsafe.Add(a, uint32(jV)))
	fm = ve
ao:
	m.G0 = fl + 16
	jW = fm
	goto am
aU:
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = fn
	dF = au + 16
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn3962(m, bP, 16897691, dF)
	a = m.M
	b = m.StepsLeft
	vr = m.G1
	if vr == 1 {
		Z = dF
		aa = bP
		ab = 6
		goto c
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	vu = *(*int32)(unsafe.Add(a, _consts[72]))
	dH = vu
	goto a1
a2:
	dI = 0
	vw = m.G1
	if vw == 2 {
		goto ir
	}
	aN = dG
	jY = dI
	jZ = dI
	j0 = dI
is:
	vF = m.G1
	if vF == 2 {
		goto it
	}
	j1 = dI
iu:
	vM = m.G1
	if vM == 0 {
		goto iv
	}
	fp = aN
	dK = jY
	fq = jZ
	fr = j0
iw:
	vQ = m.G1
	j3 = 0
	if base.B2i32(vQ == j3)|base.B2i32(j1 == j3) != 0 {
		goto ix
	}
	dL = dK
iy:
	vT = m.G1
	if vT == 0 {
		goto iz
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	v5 = m.G1
	if v5 == 1 {
		Z = dH
		aa = dG
		ab = 7
		goto c
	}
	ft = j5
	goto a3
ir:
	vx = m.G2
	vy = m.G2
	vz = *(*int32)(unsafe.Add(a, uint32(vy)))
	*(*int32)(unsafe.Add(a, uint32(vx))) = vz - 16
	vA = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(vA)))
	vB = *(*int32)(unsafe.Add(a, uint32(dJ)))
	vC = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	vD = *(*int32)(unsafe.Add(a, uint32(dJ)+8))
	vE = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	aN = vB
	jY = vC
	jZ = vE
	j0 = vD
	goto is
iA:
	vW = m.G2
	vX = *(*int32)(unsafe.Add(a, uint32(vW)))
	*(*int32)(unsafe.Add(a, uint32(vX))) = 0
	vY = m.G2
	vZ = m.G2
	v0 = *(*int32)(unsafe.Add(a, uint32(vZ)))
	*(*int32)(unsafe.Add(a, uint32(vY))) = v0 + 4
	v1 = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(v1)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = fp
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = dK
	*(*int32)(unsafe.Add(a, uint32(dM)+8)) = fr
	*(*int32)(unsafe.Add(a, uint32(dM)+12)) = fq
	v2 = m.G2
	v3 = m.G2
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	*(*int32)(unsafe.Add(a, uint32(v2))) = v4 + 16
	j5 = 0
	goto ap
it:
	vG = m.G2
	vH = m.G2
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	*(*int32)(unsafe.Add(a, uint32(vG))) = vI - 4
	vJ = m.G2
	vK = *(*int32)(unsafe.Add(a, uint32(vJ)))
	vL = *(*int32)(unsafe.Add(a, uint32(vK)))
	j1 = vL
	goto iu
iv:
	vN = m.G0
	fo = vN - 16
	m.G0 = fo
	if aN == 0 {
		goto aq
	}
	if aN&3 != 0 {
		goto aq
	}
	bR = aN + 4
k:
	vO = *(*int32)(unsafe.Add(a, uint32(bR)))
	m.StepsLeft = b - 1
	vP = Fn6025(m, vO)
	a = m.M
	b = m.StepsLeft
	fp = 0
	dK = vP
	fq = fo + 15
	fr = fo
	goto iw
aq:
	switch aN {
	case 0:
		bR = 18731348
		goto k
	default:
	case 2:
		goto iB
	case 6:
		goto iC
	}
	if aN&1 != 0 {
		goto iD
	}
	j2 = 18732892
iE:
	bR = j2
	goto k
iC:
	bR = 18731344
	goto k
iB:
	bR = 18731340
	goto k
iD:
	j2 = 18731276
	goto iE
ix:
	m.StepsLeft = b - 1
	vR = Fn8399(m, dK, fq, 4621)
	a = m.M
	b = m.StepsLeft
	vS = m.G1
	if vS == 1 {
		goto iA
	}
	dL = vR
	goto iy
iz:
	if dL == 2 {
		fs = fp
		goto ar
	}
	j4 = dL + 16
	vU = int32(*(*uint8)(unsafe.Add(a, uint32(dL)+1)))
	if vU&32 == 0 {
		fs = j4
		goto ar
	}
	vV = *(*int32)(unsafe.Add(a, uint32(j4)))
	fs = vV
ar:
	m.G0 = fr + 16
	j5 = fs
	goto ap
a4:
	*(*int32)(unsafe.Add(a, uint32(au))) = ft
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn3962(m, dH, 16812147, au)
	a = m.M
	b = m.StepsLeft
	v8 = m.G1
	if v8 == 1 {
		Z = dH
		aa = ft
		ab = 8
		goto c
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, fB, fC, fD, fE, fF, J, fG, fH, fI, fJ, fK, fL, fM, fN, an int32
	var E, q, r, c9, da, db, dc, fO, fP, fQ, fR, fS, fT, fU, u, fV int32
	var fW, T, aJ, dd, de, ab, df, dg, b9, aK, c, ac, v, K, fX, dh int32
	var fY, fZ, aL, f0, f1, di, aM, aN, f2, ca, f3, f4, f5, f6, f7, ad int32
	var f8, f9, ga, gb, gc, gd, cb, aO, aP, aQ, dj, dk, ge, gf, gg, gh int32
	var gi, gj, gk, cc, gl, gm, cd, dl, gn, gp, gq, aR, aS, ce, gr, dm int32
	var dn, gs, gt, L, gu, gv, do, aT, aU, cf, gw, dp, dq, dr, gx, ds int32
	var dt, du, dv, gy, dw, gz, gA, dx, dy, dz, dA, gB, gC, gD, gE, gF int32
	var gG, ae, gH, gI, gJ, dB, dC, gK, A, gL, gM, dD, cg, gN, gO, gP int32
	var dE, p, gQ, dF, af, ao, gR, gS, aV, U, F, gT, gU, gV, ch, gW int32
	var gX, aW, gY, aX, ap, gZ, ci, g0, cj, ck, cl, dG, dH, g1, aY, aZ int32
	var ag, g2, g3, dI, g4, g5, g6, g7, g8, g9, ha, dJ, hb, hc, hd, he int32
	var hf, hg, hh, dK, hi, hj, cm, hk, dL, dM, hl, hm, hn, ho, hp, hq int32
	var hr, dN, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, a0, a1, hC, cn int32
	var hD, hE, hF, hG, hH, a2, hI, hJ, hK, hL, ah, V, dO, dP, hM, hN int32
	var hO, hP, hQ, hR, hS, aq, hT, hU, dQ, B, a3, hV, dR, hW, dS, hX int32
	var hY, co, hZ, C, h0, ar, h1, h2, h3, h4, dT, h5, cp, h6, as, h7 int32
	var a4, a5, h8, h9, ia, ib, ic, a6, id, dU, ie, ig, dV, cq, ih, a7 int32
	var a8, a9, ba, ii, ij, ik, il, im, in, bb, io, ip, iq, dW, ir, bc int32
	var is, at, au, it, iu, iv, bd, be, av, bf, bg, iw, bh, W, bi, cr int32
	var bj, ix, iy, bk, aw, iz, cs, iA, dX, dY, dZ, ax, ai, bl, bm, bn int32
	var iB, iC, d0, d1, d2, d3, d4, iD, bo, bp, bq, br, ay, bs, bt, bu int32
	var bv, iE, iF, d5, G, d6, X, w, d, x, y, o, z, iG, az, iH int32
	var bw, iI, d7, bx, aA, d8, iJ, iK, ct, iL, iM, iN, iO, iP, cu, iQ int32
	var iR, iS, aB, d9, ea, iT, iU, iV, iW, iX, iY, iZ, eb, i0, ec, i1 int32
	var by, bz, i2, ed, cv, i3, i4, Y, i5, cw, ee, i6, ef, eg, i7, i8 int32
	var i9, ja, jb, jc, cx, jd, je, jf, eh, jg, ei, bA, jh, Z, ji, jj int32
	var jk, D, jl, jm, ej, ek, el, bB, em, jn, aj, jo, jp, jq, H, jr int32
	var js, en, eo, ep, eq, N, I, ak, jt, ju, aC, jv, jw, jx, cy, jy int32
	var bC, bD, jz, jA, er, es, aD, jB, jC, aa, bE, jD, aE, jE, et, jF int32
	var eu, jG, jH, jI, jJ, jK, ev, jL, jM, aF, ew, jN, jO, jP, jQ, jR int32
	var jS, jT, cz, jU, bF, jV, ex, ey, ez, eA, eB, cA, bG, jW, eC, jX int32
	var jY, cB, jZ, bH, eD, j0, j1, eE, j2, eF, j3, eG, eH, eI, j4, j5 int32
	var j6, j7, j8, j9, eJ, ka, kb, kc, bI, kd, cC, ke, al, kf, kg, eK int32
	var cD, kh, ki, kj, kk, kl, km, kn, ko, bJ, kp, kq, kr, ks, kt, ku int32
	var kv, kw, eL, kx, ky, eM, kz, kA, kB, kC, kD, kE, eN, kF, kG, kH int32
	var kI, kJ, eO, kK, eP, aG, cE, kL, kM, bK, kN, kO, kP, cF, kQ, cG int32
	var cH, cI, kR, eQ, eR, eS, eT, bL, bM, kS, kT, aH, eU, kU, bN, kV int32
	var kW, kX, kY, kZ, bO, k0, k1, k2, eV, eW, eX, k3, k4, k5, k6, k7 int32
	var k8, k9, cJ, la, lb, cK, eY, lc, bP, bQ, cL, ld, eZ, le, lf, O int32
	var lg, cM, lh, li, lj, e0, lk, ll, e1, e2, e3, lm, ln, lo, lp, lq int32
	var lr, bR, ls, lt, lu, e4, lv, cN, lw, cO, lx, bS, ly, lz, lA, lB int32
	var lC, bT, lD, lE, lF, e5, e6, e7, lG, lH, lI, lJ, lK, lL, lM, cP int32
	var lN, lO, cQ, e8, lP, bU, bV, cR, lQ, e9, lR, lS, P, lT, cS, lU int32
	var lV, lW, fa, lX, lY, fb, fc, fd, lZ, l4, l5, l6, l7, l8, bW, l9 int32
	var ma, mb, fe, mc, cT, md, cU, bX, bY, me, mf, aI, ff, mg, bZ, mh int32
	var mi, mj, mk, ml, b0, mm, mn, mo, fg, fh, fi, mp, mq, mr, ms, mt int32
	var mu, mv, cV, mw, mx, cW, fj, my, b1, b2, cX, mz, fk, mA, mB, Q int32
	var mC, cY, mD, mE, mF, fl, mG, mH, fm, fn, fo, mI, mJ, mK, mL, mM int32
	var mN, b3, mO, mP, mQ, fp, mR, cZ, mS, c0, mT, b4, mU, mV, mW, mX int32
	var mY, b5, mZ, m0, m1, fq, fr, fs, m2, m3, m4, m5, m6, m7, m8, c1 int32
	var m9, na, c2, ft, nb, b6, b7, c3, nc, fu, nd, ne, R, nf, c4, ng int32
	var nh, ni, fv, nj, nk, fw, fx, fy, nl, nm, nn, no, np, nq, b8, nr int32
	var ns, nt, fz, nu, fA, s, t, nv, e, f, g, h, i, j, k, l int32
	var n, nw, nx, ny, nz, nA, nB, S, nC, nD, nE int32
	var nF, c5, nG, c6, nH, c7, nI, c8 float64
	am = 0
	fB = m.G1
	if fB == 2 {
		goto I
	}
	an = l0
	E = l1
	q = l2
	r = l3
	c9 = am
	da = am
	db = am
	dc = am
J:
	fO = m.G1
	if fO == 2 {
		goto K
	}
	u = am
L:
	fV = m.G1
	if fV == 0 {
		goto M
	}
	aK = an
	c = c9
	ac = da
	v = db
	K = dc
N:
	fX = m.G1
	dh = 0
	if base.B2i32(fX == dh)|base.B2i32(u == dh) != 0 {
		goto O
	}
	aL = aK
P:
	f0 = m.G1
	if f0 == 0 {
		goto Q
	}
	aM = aL
	aN = E
R:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(u == 1) != 0 {
		goto S
	}
	A = aM
T:
	gL = m.G1
	if gL == 0 {
		goto U
	}
	cg = aN
V:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(u == 2) != 0 {
		goto W
	}
X:
	gP = m.G1
	if gP == 0 {
		s = A
		t = c
		goto b
	}
	dE = A
	p = cg
Y:
	gQ = m.G1
	if gQ == 0 {
		goto Z
	}
	af = dE
	ao = ac
aa:
	gR = m.G1
	if gR == 0 {
		goto ab
	}
	aV = af
	U = ao
	F = K
ac:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(u == 3) != 0 {
		goto ad
	}
	ch = aV
ae:
	gW = m.G1
	if gW == 0 {
		goto af
	}
	aY = ch
	aZ = q
	ag = U
ag:
	g2 = m.G1
	if g2 == 0 {
		goto ah
	}
ai:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(u == 4) != 0 {
		goto aj
	}
ak:
	hy = m.G1
	if hy == 0 {
		goto al
	}
am:
	hz = m.G1
	if hz == 0 {
		goto an
	}
	a0 = aY
	a1 = p
ao:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(u == 5) != 0 {
		goto ap
	}
	bc = a0
aq:
	is = m.G1
	if is == 0 {
		goto ar
	}
	at = a1
	au = aZ
as:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(u == 6) != 0 {
		goto at
	}
au:
	iv = m.G1
	if iv == 0 {
		G = bc
		d6 = at
		X = au
		w = r
		d = c
		x = u
		y = ag
		o = v
		z = F
		goto av
	}
	bd = bc
	be = at
	av = au
	bf = ag
	bg = F
aw:
	iw = m.G1
	if iw == 0 {
		goto ax
	}
	bh = bd
	W = be
	bi = av
	cr = bf
	bj = bg
ay:
	ix = m.G1
	if ix == 0 {
		goto az
	}
	dX = bh
	dY = bi
	dZ = cr
aA:
	ax = dX
	ai = W
	bl = dY
	bm = dZ
	bn = bj
m:
	iB = m.G1
	if iB == 0 {
		goto aB
	}
	d0 = ax
	d1 = ai
	d2 = bl
	d3 = bm
	d4 = bn
aC:
	iD = m.G1
	if iD == 0 {
		goto aD
	}
aE:
	bo = d0
	bp = d1
	bq = d2
	br = r
	ay = c
	bs = u
	bt = d3
	bu = v
	bv = d4
j:
	iE = m.G1
	if iE == 0 {
		goto aF
	}
	d5 = bo
aG:
	G = d5
	d6 = bp
	X = bq
	w = br
	d = ay
	x = bs
	y = bt
	o = bu
	z = bv
av:
	iG = m.G1
	if iG != 0 {
		goto aH
	}
	az = base.B2i32(G == 1)
aI:
	iH = m.G1
	if iH == 0 {
		goto aJ
	}
	bw = az
aK:
	iI = m.G1
	if iI == 0 {
		goto aL
	}
	bx = G
	aA = bw
aM:
	d8 = 1
	iJ = m.G1
	if iJ|bx == 0 {
		bA = aA<<(uint(d8)%32) | d8
		goto aN
	}
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(x == 7) != 0 {
		goto aO
	}
	ei = bx
aP:
	bA = ei
aN:
	jh = m.G1
	if jh != 0 {
		goto aQ
	}
	Z = d + 20
aR:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(x == 8) != 0 {
		goto aS
	}
	D = bA
aT:
	jl = m.G1
	if jl == 0 {
		goto aU
	}
	bB = D
	em = Z
aV:
	jn = m.G1
	if jn != 0 {
		goto aW
	}
	aj = d + 28
aX:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(x == 9) != 0 {
		goto aY
	}
	H = bB
aZ:
	jr = m.G1
	if jr == 0 {
		goto a0
	}
	eq = X
a1:
	N = H
	I = aj
	ak = eq
c:
	jt = m.G1
	if jt == 0 {
		goto a2
	}
	aC = ak
a3:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(x == 10) != 0 {
		goto a4
	}
	cy = N
a5:
	jy = m.G1
	if jy == 0 {
		goto a6
	}
	bC = cy
	bD = I
a7:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(x == 11) != 0 {
		goto a8
	}
a9:
	er = bC
	es = bD
	aD = aC
ba:
	jB = m.G1
	if jB == 0 {
		goto bb
	}
	aa = er
	bE = es
bc:
	jD = m.G1
	if jD == 0 {
		goto bd
	}
	aE = bE
be:
	jE = m.G1
	if aE != 0 {
		goto bf
	}
	et = 1
bg:
	if et != 0 {
		goto bh
	}
	al = aa
bi:
	kf = m.G1
	if kf == 0 {
		goto bj
	}
	cD = aE
bk:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(x == 13) != 0 {
		goto bl
	}
	eP = al
bm:
	aG = eP
	cE = cD
n:
	kL = m.G1
	if kL == 0 {
		goto bn
	}
	bK = cE
bo:
	kN = m.G1
	if base.B2i32(kN == 0)|base.B2i32(x == 14) != 0 {
		goto bp
	}
	cF = aG
bq:
	kQ = m.G1
	if kQ == 0 {
		s = cF
		t = d
		goto b
	}
	cG = cF
	cH = bK
	cI = aD
br:
	kR = m.G1
	if kR == 0 {
		goto bs
	}
	eS = cG
bt:
	eT = eS
	bL = cH
	bM = cI
bu:
	kS = m.G1
	kT = m.G1
	if kT != 0 {
		goto bv
	}
	aH = base.B2i32(o == 0)
bw:
	if aH != 0 {
		goto bx
	}
	eU = 1
by:
	if eU != 0 {
		goto bz
	}
	cO = aH
bA:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(x == 16) != 0 {
		goto bB
	}
	cT = cO
bC:
	md = m.G1
	if md == 0 {
		s = cT
		t = d
		goto b
	}
	cU = cT
	bX = bL
	bY = bM
o:
	me = m.G1
	mf = m.G1
	if mf != 0 {
		goto bD
	}
	aI = base.B2i32(o == 0)
bE:
	if aI != 0 {
		goto bF
	}
	ff = 1
bG:
	if ff != 0 {
		goto bH
	}
	c0 = aI
bI:
	mT = m.G1
	if base.B2i32(mT == 0)|base.B2i32(x == 18) != 0 {
		goto bJ
	}
	fA = c0
bK:
	s = fA
	t = d
b:
	nv = m.G1
	if nv == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 32
	fF = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = *(*int32)(unsafe.Add(a, uint32(J)))
	fH = *(*int32)(unsafe.Add(a, uint32(J)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(J)+16))
	fK = *(*int32)(unsafe.Add(a, uint32(J)+20))
	fL = *(*int32)(unsafe.Add(a, uint32(J)+24))
	fM = *(*int32)(unsafe.Add(a, uint32(J)+28))
	fN = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = fG
	E = fN
	q = fH
	r = fI
	c9 = fJ
	da = fK
	db = fL
	dc = fM
	goto J
a:
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = n
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA + 4
	nB = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(S))) = e
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(S)+28)) = l
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE + 32
	m.StepsLeft = b
	return 0
K:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	u = fU
	goto L
M:
	fW = m.G0
	T = fW - 32
	m.G0 = T
	if uint32(E) <= uint32(an) {
		ab = an
		goto p
	}
	aJ = an
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if base.B2i32(5 <= uint32(dd-9))&base.B2i32(dd != 32) != 0 {
		ab = aJ
		goto p
	}
	de = aJ + 1
	if E != de {
		aJ = de
		goto bM
	}
	ab = E
p:
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = ab
	df = 0
	if uint32(E) <= uint32(ab) {
		b9 = df
		goto q
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	switch dg - 43 {
	case 0, 2:
		goto bN
	default:
		b9 = df
	}
q:
	aK = T + 24
	c = T
	ac = T + 20
	v = b9
	K = T + 16
	goto N
bN:
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = ab + 1
	b9 = base.B2i32(dg == 45)
	goto q
O:
	m.StepsLeft = b - 1
	fY = Fn6882(m, aK, E, ac, K)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		e = aK
		f = E
		g = q
		h = r
		i = c
		j = ac
		k = v
		l = K
		n = 0
		goto a
	}
	aL = fY
	goto P
Q:
	if aL != 0 {
		dE = aL
		p = E
		goto Y
	}
	if q == 0 {
		f1 = *(*int32)(unsafe.Add(a, _consts[77]))
		di = *(*int32)(unsafe.Add(a, _consts[4]))
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = di
		aM = f1
		aN = di
		goto R
	}
	s = 2
	t = c
	goto b
S:
	ca = 0
	f3 = m.G1
	if f3 == 2 {
		goto bO
	}
	cb = aN
	aO = aM
	aP = 15
	aQ = 20
	dj = ca
	dk = ca
bP:
	ge = m.G1
	if ge == 2 {
		goto bQ
	}
	cc = ca
bR:
	gl = m.G1
	if gl == 0 {
		goto bS
	}
	aR = cb
	aS = dj
	ce = dk
bT:
	gr = m.G1
	dm = 0
	if base.B2i32(gr == dm)|base.B2i32(cc == dm) != 0 {
		goto bU
	}
	L = aR
bV:
	gu = m.G1
	gv = m.G1
	if gv != 0 {
		goto bW
	}
	do = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	if L&3 != 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(L)))
	if aT&31 != 26 {
		goto k
	}
	if aT&127002 == 53274 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aT & -131078
	dq = aT
	dr = do
bX:
	gx = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	ds = dq
	dt = dr
	du = base.B2i32(gx&64 == 0)
bY:
	if du != 0 {
		goto bZ
	}
	dv = 1
b0:
	if dv != 0 {
		goto b1
	}
b2:
	gA = m.G1
	if gA == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dC = 1
	gK = m.G1
	if gK == dC {
		e = aM
		f = aN
		g = q
		h = r
		i = c
		j = ac
		k = v
		l = K
		n = dC
		goto a
	}
	A = dB
	goto T
bO:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 24
	f7 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(f7)))
	f8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	f9 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	gb = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	gc = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	gd = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cb = f8
	aO = gd
	aP = f9
	aQ = ga
	dj = gb
	dk = gc
	goto bP
s:
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = dA
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 4
	gG = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = dx
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = dy
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = dz
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = aS
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = ce
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 24
	dB = 0
	goto r
bQ:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	cc = gk
	goto bR
bS:
	gm = m.G0
	cd = gm - 16
	m.G0 = cd
	dl = 12
	gn = *(*int32)(unsafe.Add(a, uint32(cb+28)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn+dl)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp+328)))
	aR = gq
	aS = cd
	ce = cd + dl
	goto bT
bU:
	dn = 1
	m.StepsLeft = b - 1
	gs = Fn4429(m, aR, aO, aP, dn, aQ, ce)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == dn {
		dx = aR
		dy = aP
		dz = aQ
		dA = 0
		goto s
	}
	L = gs
	goto bV
bW:
	ds = aP
	dt = aQ
	du = aO
	goto bY
k:
	aU = int32(uint32(do-12) >> 2)
	cf = 127
	gw = base.B2i32(uint32(aU) < uint32(cf))
	if uint32(aU) < uint32(cf) {
		goto b4
	}
	dp = cf
b5:
	*(*int32)(unsafe.Add(a, uint32(L+8))) = dp<<19 | 1610612736
	dq = gw
	dr = aU
	goto bX
b4:
	dp = aU
	goto b5
bZ:
	dv = gu
	goto b0
b1:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(cc == 1) != 0 {
		goto b6
	}
b7:
	goto b2
b6:
	m.StepsLeft = b - 1
	Fn4430(m, L)
	a = m.M
	b = m.StepsLeft
	dw = 1
	gz = m.G1
	if gz == dw {
		dx = L
		dy = ds
		dz = dt
		dA = dw
		goto s
	}
	goto b7
b3:
	m.G0 = aS + 16
	dB = L
	goto r
U:
	*(*int64)(unsafe.Add(a, uint32(A+12))) = 12884901889
	if A == 0 {
		s = A
		t = c
		goto b
	}
	if A&3 != 0 {
		s = A
		t = c
		goto b
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	dD = gM & 8
	if dD != 0 {
		s = A
		t = c
		goto b
	}
	cg = dD
	goto V
W:
	m.StepsLeft = b - 1
	Fn8400(m, A)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		e = A
		f = cg
		g = q
		h = r
		i = c
		j = ac
		k = v
		l = K
		n = 2
		goto a
	}
	goto X
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 3
	dF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	af = dF
	ao = base.B2i32(uint32(p) <= uint32(dF))
	goto aa
ab:
	if ao != 0 {
		bd = af
		be = p
		av = q
		bf = ao
		bg = K
		goto aw
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if gS != 47 {
		bh = af
		W = p
		bi = q
		cr = ao
		bj = K
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = af + 1
	aV = c + 24
	U = c + 28
	F = c + 12
	goto ac
ad:
	m.StepsLeft = b - 1
	gU = Fn6882(m, aV, p, U, F)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		e = aV
		f = p
		g = q
		h = r
		i = c
		j = U
		k = v
		l = F
		n = 3
		goto a
	}
	ch = gU
	goto ae
af:
	if ch == 0 {
		goto b8
	}
	if q == 0 {
		dG = q
		dH = U
		goto t
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gY = base.B2i32(uint32(p) <= uint32(aW))
	if uint32(p) <= uint32(aW) {
		cj = aW
		ck = gY
		cl = U
		goto u
	}
	aX = aW
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if 5 <= uint32(ap-9) {
		goto ca
	}
cb:
	ci = aX + 1
	g0 = base.B2i32(p != ci)
	if p != ci {
		aX = ci
		goto b9
	}
	cj = p
	ck = g0
	cl = ap
u:
	if cj == p {
		dG = ck
		dH = cl
		goto t
	}
	s = 2
	t = c
	goto b
b8:
	gX = base.B2i32(q == 0)
	if q == 0 {
		d0 = gX
		d1 = p
		d2 = q
		d3 = U
		d4 = F
		goto aC
	}
	s = 2
	t = c
	goto b
t:
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aY = base.B2i32(g1 != 1)
	aZ = dG
	ag = dH
	goto ag
ca:
	gZ = base.B2i32(ap != 32)
	if ap != 32 {
		cj = aX
		ck = gZ
		cl = ap
		goto u
	}
	goto cb
ah:
	if aY != 0 {
		goto am
	}
	if r != 0 {
		goto ai
	}
	s = 2
	t = c
	goto b
aj:
	dI = 0
	g4 = m.G1
	if g4 == 2 {
		goto cc
	}
	dJ = dI
cd:
	hb = m.G1
	if hb == 2 {
		goto ce
	}
	dK = dI
cf:
	hi = m.G1
	if hi == 0 {
		goto cg
	}
	cm = dJ
ch:
	hk = m.G1
	dL = 0
	if base.B2i32(hk == dL)|base.B2i32(dK == dL) != 0 {
		goto ci
	}
cj:
	hm = m.G1
	if hm == 0 {
		goto ck
	}
cl:
	hx = m.G1
	if hx == 1 {
		e = aY
		f = p
		g = aZ
		h = r
		i = c
		j = ag
		k = v
		l = F
		n = 4
		goto a
	}
	goto ak
cc:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 4
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	dJ = ha
	goto cd
cm:
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = dM
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	dN = 4
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + dN
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = cm
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + dN
	goto cl
ce:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 4
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	dK = hh
	goto cf
cg:
	hj = *(*int32)(unsafe.Add(a, _consts[79]))
	cm = hj
	goto ch
ci:
	dM = 0
	m.StepsLeft = b - 1
	Fn3962(m, cm, 16949946, dM)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		goto cm
	}
	goto cj
ck:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	hA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a0 = hB
	a1 = hA
	goto ao
ap:
	cn = 0
	hD = m.G1
	if hD == 2 {
		goto cn
	}
	ah = a0
	V = a1
	dO = cn
	dP = cn
co:
	hM = m.G1
	if hM == 2 {
		goto cp
	}
	aq = cn
cq:
	hT = m.G1
	if hT == 0 {
		goto cr
	}
	B = dO
	a3 = dP
cs:
	hV = m.G1
	if a3 != 0 {
		goto ct
	}
	dR = 1
cu:
	if dR != 0 {
		goto cv
	}
	C = ah
cw:
	h0 = m.G1
	if h0 != 0 {
		goto cx
	}
	ar = base.B2i32(C == 0)
cy:
	h1 = m.G1
	if h1 == 0 {
		goto cz
	}
cA:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(aq == 1) != 0 {
		goto cB
	}
	cp = C
cC:
	h6 = m.G1
	if h6 == 0 {
		cq = cp
		goto v
	}
	as = cp
l:
	h7 = m.G1
	if h7 == 0 {
		goto cD
	}
	a4 = as
	a5 = V
cE:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(aq == 2) != 0 {
		goto cF
	}
cG:
	ia = m.G1
	if ia == 0 {
		goto cH
	}
	a6 = a4
cI:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(aq == 3) != 0 {
		goto cJ
	}
	dV = a6
cK:
	cq = dV
v:
	ih = m.G1
	if ih == 0 {
		goto cL
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ir = m.G1
	if ir == 1 {
		e = a0
		f = a1
		g = aZ
		h = r
		i = c
		j = ag
		k = v
		l = F
		n = 5
		goto a
	}
	bc = dW
	goto aq
cn:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 16
	hH = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(hH)))
	hI = *(*int32)(unsafe.Add(a, uint32(a2)))
	hJ = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	hK = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	hL = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	ah = hI
	V = hL
	dO = hJ
	dP = hK
	goto co
d:
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = ba
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 4
	in = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = a7
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = a9
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 16
	dW = 0
	goto w
cp:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 4
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	aq = hS
	goto cq
cr:
	hU = m.G0
	dQ = hU - 16
	m.G0 = dQ
	B = dQ
	a3 = base.B2i32(ah&1 == 0)
	goto cs
ct:
	dR = hV
	goto cu
cv:
	hW = m.G1
	dS = 0
	if base.B2i32(hW == dS)|base.B2i32(aq == dS) != 0 {
		goto cM
	}
	co = ah
cN:
	hZ = m.G1
	if hZ == 0 {
		cq = co
		goto v
	}
	C = co
	goto cw
cM:
	m.StepsLeft = b - 1
	hX = Fn5888(m, ah, V)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		a7 = ah
		a8 = V
		a9 = a3
		ba = 0
		goto d
	}
	co = hX
	goto cN
cx:
	ar = a3
	goto cy
cz:
	if ar != 0 {
		as = C
		goto l
	}
	if C&2 != 0 {
		as = C
		goto l
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if h2&31 != 10 {
		as = C
		goto l
	}
	goto cA
cB:
	m.StepsLeft = b - 1
	h4 = Fn3283(m, C, V)
	a = m.M
	b = m.StepsLeft
	dT = 1
	h5 = m.G1
	if h5 == dT {
		a7 = C
		a8 = V
		a9 = ar
		ba = dT
		goto d
	}
	cp = h4
	goto cC
cD:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = V
	a4 = B + 12
	a5 = B + 8
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn5852(m, a4, a5)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		a7 = a4
		a8 = a5
		a9 = ar
		ba = 2
		goto d
	}
	goto cG
cH:
	ib = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(B))) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(B)+12))
	a6 = ic
	goto cI
cJ:
	dU = 1
	m.StepsLeft = b - 1
	ie = Fn8594(m, a6, 45, dU, B)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == dU {
		a7 = a6
		a8 = a5
		a9 = ar
		ba = 3
		goto d
	}
	dV = ie
	goto cK
cL:
	m.G0 = B + 16
	dW = cq
	goto w
ar:
	at = c + 20
	au = c + 28
	goto as
at:
	m.StepsLeft = b - 1
	Fn6873(m, at, au)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		e = bc
		f = at
		g = au
		h = r
		i = c
		j = ag
		k = v
		l = F
		n = 6
		goto a
	}
	goto au
ax:
	if av != 0 {
		ax = bd
		ai = be
		bl = av
		bm = bf
		bn = bg
		goto m
	}
	bo = bd
	bp = be
	bq = av
	br = r
	ay = c
	bs = u
	bt = bf
	bu = v
	bv = bg
	goto j
az:
	iy = base.B2i32(bi == 0)
	if bi == 0 {
		bo = bh
		bp = W
		bq = iy
		br = r
		ay = c
		bs = u
		bt = cr
		bu = v
		bv = bj
		goto j
	}
	bk = bh
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if 5 <= uint32(aw-9) {
		goto cP
	}
cQ:
	cs = bk + 1
	iA = base.B2i32(W != cs)
	if W != cs {
		bk = cs
		goto cO
	}
	dX = W
	dY = iA
	dZ = aw
	goto aA
cP:
	iz = base.B2i32(aw != 32)
	if aw != 32 {
		ax = bk
		ai = W
		bl = iz
		bm = aw
		bn = bj
		goto m
	}
	goto cQ
aB:
	iC = base.B2i32(ax == ai)
	if ax == ai {
		bo = iC
		bp = ai
		bq = bl
		br = r
		ay = c
		bs = u
		bt = bm
		bu = v
		bv = bn
		goto j
	}
	s = 2
	t = c
	goto b
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 3
	goto aE
aF:
	iF = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	d5 = iF
	goto aG
aH:
	az = d6
	goto aI
aJ:
	if az != 0 {
		er = G
		es = az
		aD = X
		goto ba
	}
	if G&1 == 0 {
		cG = G
		cH = az
		cI = X
		goto br
	}
	bw = base.B2i32(0 <= G)
	goto aK
aL:
	if bw != 0 {
		bB = G
		em = bw
		goto aV
	}
	d7 = G >> 1
	bx = base.B2i32(uint32(d7) < 3221225473)
	aA = 0 - d7
	goto aM
aO:
	ct = 0
	iL = m.G1
	if iL == 2 {
		goto cR
	}
	aB = aA
	d9 = ct
	ea = ct
cS:
	iT = m.G1
	if iT == 2 {
		goto cT
	}
	eb = ct
cU:
	i0 = m.G1
	if i0 == 0 {
		goto cV
	}
	by = d9
	bz = ea
cW:
	i2 = m.G1
	ed = 0
	if base.B2i32(i2 == ed)|base.B2i32(eb == ed) != 0 {
		goto cX
	}
	Y = by
cY:
	i5 = m.G1
	if i5 == 0 {
		goto cZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	jg = m.G1
	if jg == 1 {
		e = bx
		f = aA
		g = X
		h = w
		i = d
		j = y
		k = o
		l = z
		n = 7
		goto a
	}
	ei = eh
	goto aP
cR:
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO - 12
	iP = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(iP)))
	iQ = *(*int32)(unsafe.Add(a, uint32(cu)))
	iR = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	aB = iQ
	d9 = iR
	ea = iS
	goto cS
c0:
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = 0
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb + 4
	jc = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = aB
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = bz
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf + 12
	eh = 0
	goto x
cT:
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW - 4
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	eb = iZ
	goto cU
cV:
	ec = aB >> 31
	i1 = *(*int32)(unsafe.Add(a, _consts[80]))
	by = i1
	bz = ec ^ aB - ec
	goto cW
cX:
	cv = 1
	m.StepsLeft = b - 1
	i3 = Fn3221(m, by, cv, cv)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == cv {
		goto c0
	}
	Y = i3
	goto cY
cZ:
	cw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if cw&16384 != 0 {
		goto c1
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(Y+16)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = bz
	ef = cw
	eg = 1
c2:
	*(*int32)(unsafe.Add(a, uint32(Y+12))) = eg
	if aB < 0 {
		goto c3
	}
c4:
	eh = Y
	goto x
c1:
	ee = cw&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(Y))) = ee
	ef = ee
	eg = bz
	goto c2
c3:
	*(*int32)(unsafe.Add(a, uint32(Y))) = ef & -8193
	goto c4
aQ:
	Z = aA
	goto aR
aS:
	m.StepsLeft = b - 1
	jj = Fn5919(m, 21, bA)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		e = bA
		f = Z
		g = X
		h = w
		i = d
		j = y
		k = o
		l = z
		n = 8
		goto a
	}
	D = jj
	goto aT
aU:
	jm = base.B2i32(D == 0)
	if D == 0 {
		N = D
		I = Z
		ak = jm
		goto c
	}
	ej = D & 3
	if ej != 0 {
		N = D
		I = Z
		ak = ej
		goto c
	}
	ek = *(*int32)(unsafe.Add(a, uint32(D)))
	el = base.B2i32(ek&31 != 4)
	if ek&31 != 4 {
		N = D
		I = Z
		ak = el
		goto c
	}
	cU = D
	bX = Z
	bY = el
	goto o
aW:
	aj = em
	goto aX
aY:
	m.StepsLeft = b - 1
	jp = Fn5919(m, 21, bB)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		e = bB
		f = aj
		g = X
		h = w
		i = d
		j = y
		k = o
		l = z
		n = 9
		goto a
	}
	H = jp
	goto aZ
a0:
	js = base.B2i32(H == 0)
	if H == 0 {
		N = H
		I = aj
		ak = js
		goto c
	}
	en = H & 3
	if en != 0 {
		N = H
		I = aj
		ak = en
		goto c
	}
	eo = *(*int32)(unsafe.Add(a, uint32(H)))
	ep = base.B2i32(eo&31 == 4)
	if eo&31 == 4 {
		eT = H
		bL = aj
		bM = ep
		goto bu
	}
	eq = ep
	goto a1
a2:
	ju = *(*int32)(unsafe.Add(a, uint32(I)))
	aC = ju
	goto a3
a4:
	m.StepsLeft = b - 1
	jw = Fn5882(m, aC, N)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		e = N
		f = I
		g = aC
		h = w
		i = d
		j = y
		k = o
		l = z
		n = 10
		goto a
	}
	cy = jw
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(I))) = cy
	bC = d + 20
	bD = d + 28
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn6873(m, bC, bD)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		e = bC
		f = bD
		g = aC
		h = w
		i = d
		j = y
		k = o
		l = z
		n = 11
		goto a
	}
	goto a9
bb:
	jC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aa = jC
	bE = base.B2i32(o == 0)
	goto bc
bd:
	if bE != 0 {
		aG = aa
		cE = bE
		goto n
	}
	aE = base.B2i32(aa&1 == 0)
	goto be
bf:
	et = jE
	goto bg
bh:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(x == 12) != 0 {
		goto c5
	}
	cC = aa
c6:
	ke = m.G1
	if ke == 0 {
		aG = cC
		cE = aE
		goto n
	}
	al = cC
	goto bi
c5:
	eu = 0
	jG = m.G1
	if jG == 2 {
		goto c7
	}
	aF = aa
	ew = eu
c8:
	jN = m.G1
	if jN == 2 {
		goto c9
	}
	cz = eu
da:
	jU = m.G1
	if jU != 0 {
		goto db
	}
	bF = base.B2i32(aF&1 == 0)
dc:
	jV = m.G1
	if jV == 0 {
		goto dd
	}
	cA = aF
	bG = bF
de:
	jW = m.G1
	eC = 0
	if base.B2i32(jW == eC)|base.B2i32(cz == eC) != 0 {
		goto df
	}
	cB = cA
dg:
	jZ = m.G1
	if jZ == 0 {
		goto dh
	}
	bH = cB
	eD = bG
di:
	j0 = m.G1
	if base.B2i32(j0 == 0)|base.B2i32(cz == 1) != 0 {
		goto dj
	}
	eF = bH
dk:
	j3 = m.G1
	if j3 == 0 {
		goto dl
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	kd = m.G1
	if kd == 1 {
		e = aa
		f = aE
		g = aD
		h = w
		i = d
		j = y
		k = o
		l = z
		n = 12
		goto a
	}
	cC = bI
	goto c6
c7:
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ - 8
	jK = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(jK)))
	jL = *(*int32)(unsafe.Add(a, uint32(ev)))
	jM = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	aF = jL
	ew = jM
	goto c8
y:
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = eI
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 + 4
	j9 = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eG
	*(*int32)(unsafe.Add(a, uint32(eJ)+4)) = eH
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc + 8
	bI = 0
	goto e
c9:
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ - 4
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	cz = jT
	goto da
db:
	bF = ew
	goto dc
dd:
	if bF != 0 {
		bH = aF
		eD = bF
		goto di
	}
	ex = 0
	ey = aF >> 1
	ez = ex - ey
	eA = base.B2i32(ey == -1073741824)
	if eA != ex {
		cA = eA
		bG = ez
		goto de
	}
	eB = 1
	bI = ez<<(uint(eB)%32) | eB
	goto e
df:
	m.StepsLeft = b - 1
	jX = Fn3238(m, bG)
	a = m.M
	b = m.StepsLeft
	jY = m.G1
	if jY == 1 {
		eG = cA
		eH = bG
		eI = 0
		goto y
	}
	cB = jX
	goto dg
dh:
	bI = cB
	goto e
dj:
	m.StepsLeft = b - 1
	j1 = Fn3277(m, bH)
	a = m.M
	b = m.StepsLeft
	eE = 1
	j2 = m.G1
	if j2 == eE {
		eG = bH
		eH = eD
		eI = eE
		goto y
	}
	eF = j1
	goto dk
dl:
	bI = eF
	goto e
bj:
	kg = *(*int32)(unsafe.Add(a, uint32(al)))
	eK = kg ^ 8192
	*(*int32)(unsafe.Add(a, uint32(al))) = eK
	cD = eK
	goto bk
bl:
	ki = m.G1
	if ki == 2 {
		goto dm
	}
	bJ = al
dn:
	kp = m.G1
	kq = m.G1
	if kq == 2 {
		goto do
	}
	eL = 0
dp:
	if base.B2i32(kp == 0)|base.B2i32(eL == 0) != 0 {
		goto dq
	}
	eM = bJ
dr:
	kz = m.G1
	if kz == 0 {
		goto ds
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	kK = m.G1
	if kK == 1 {
		e = al
		f = cD
		g = aD
		h = w
		i = d
		j = y
		k = o
		l = z
		n = 13
		goto a
	}
	eP = eO
	goto bm
dm:
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl - 4
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	bJ = ko
	goto dn
dt:
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = 0
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	eN = 4
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE + eN
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = bJ
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ + eN
	eO = 0
	goto z
do:
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt - 4
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	eL = kw
	goto dp
dq:
	m.StepsLeft = b - 1
	kx = Fn3236(m, bJ)
	a = m.M
	b = m.StepsLeft
	ky = m.G1
	if ky == 1 {
		goto dt
	}
	eM = kx
	goto dr
ds:
	eO = eM
	goto z
bn:
	kM = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bK = kM
	goto bo
bp:
	m.StepsLeft = b - 1
	kO = Fn6871(m, aG, bK)
	a = m.M
	b = m.StepsLeft
	kP = m.G1
	if kP == 1 {
		e = aG
		f = bK
		g = aD
		h = w
		i = d
		j = y
		k = o
		l = z
		n = 14
		goto a
	}
	cF = kO
	goto bq
bs:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+1)))
	eR = base.B2i32(eQ&32 == 0)
	if eQ&32 == 0 {
		cU = eR
		bX = cH
		bY = cI
		goto o
	}
	eS = eR
	goto bt
bv:
	aH = eT
	goto bw
bx:
	eU = kS
	goto by
bz:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(x == 15) != 0 {
		goto du
	}
	cN = aH
dv:
	lw = m.G1
	if lw == 0 {
		s = cN
		t = d
		goto b
	}
	cO = cN
	goto bA
du:
	bN = 0
	kV = m.G1
	if kV == 2 {
		goto dw
	}
	c5 = math.Float64frombits(uint64(0x8000000000000000))
	eV = bN
	eW = bN
	eX = bN
dx:
	k3 = m.G1
	if k3 == 2 {
		goto dy
	}
	cJ = bN
dz:
	la = m.G1
	if la == 0 {
		goto dA
	}
	bP = eV
	bQ = eW
	cL = eX
dB:
	ld = m.G1
	eZ = 0
	if base.B2i32(ld == eZ)|base.B2i32(cJ == eZ) != 0 {
		goto dC
	}
	O = bP
dD:
	lg = m.G1
	if lg == 0 {
		goto dE
	}
	cM = bQ
dF:
	lh = m.G1
	if lh == 0 {
		goto dG
	}
dH:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(cJ == 1) != 0 {
		goto dI
	}
f:
	ll = m.G1
	if ll == 0 {
		goto dJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	lv = m.G1
	if lv == 1 {
		e = aH
		f = bL
		g = bM
		h = w
		i = d
		j = y
		k = o
		l = z
		n = 15
		goto a
	}
	cN = e4
	goto dv
dw:
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY - 20
	kZ = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(kZ)))
	nF = *(*float64)(unsafe.Add(a, uint32(bO)))
	k0 = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	k1 = *(*int32)(unsafe.Add(a, uint32(bO)+16))
	k2 = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	c5 = nF
	eV = k2
	eW = k0
	eX = k1
	goto dx
B:
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = e3
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq + 4
	lr = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*float64)(unsafe.Add(a, uint32(bR))) = c5
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = e1
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = e2
	*(*int32)(unsafe.Add(a, uint32(bR)+16)) = cL
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu + 20
	e4 = 0
	goto A
dy:
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 - 4
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	cJ = k9
	goto dz
dA:
	lb = m.G0
	cK = lb - 16
	m.G0 = cK
	eY = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(cK)+12)) = eY
	lc = *(*int32)(unsafe.Add(a, _consts[81]))
	bP = eY
	bQ = lc
	cL = cK
	goto dB
dC:
	m.StepsLeft = b - 1
	le = Fn4431(m, bP, bQ, 4, 20)
	a = m.M
	b = m.StepsLeft
	lf = m.G1
	if lf == 1 {
		e1 = bP
		e2 = bQ
		e3 = 0
		goto B
	}
	O = le
	goto dD
dE:
	*(*float64)(unsafe.Add(a, uint32(O+12))) = c5
	cM = base.B2i32(O == 0)
	goto dF
dG:
	if cM != 0 {
		goto f
	}
	if O&3 != 0 {
		goto f
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if li&8 != 0 {
		goto f
	}
	goto dH
dI:
	m.StepsLeft = b - 1
	Fn8400(m, O)
	a = m.M
	b = m.StepsLeft
	e0 = 1
	lk = m.G1
	if lk == e0 {
		e1 = O
		e2 = cM
		e3 = e0
		goto B
	}
	goto f
dJ:
	m.G0 = cL + 16
	e4 = O
	goto A
bB:
	bS = 0
	ly = m.G1
	if ly == 2 {
		goto dK
	}
	c6 = float64(0)
	e5 = bS
	e6 = bS
	e7 = bS
dL:
	lG = m.G1
	if lG == 2 {
		goto dM
	}
	cP = bS
dN:
	lN = m.G1
	if lN == 0 {
		goto dO
	}
	bU = e5
	bV = e6
	cR = e7
dP:
	lQ = m.G1
	e9 = 0
	if base.B2i32(lQ == e9)|base.B2i32(cP == e9) != 0 {
		goto dQ
	}
	P = bU
dR:
	lT = m.G1
	if lT == 0 {
		goto dS
	}
	cS = bV
dT:
	lU = m.G1
	if lU == 0 {
		goto dU
	}
dV:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(cP == 1) != 0 {
		goto dW
	}
g:
	lY = m.G1
	if lY == 0 {
		goto dX
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	mc = m.G1
	if mc == 1 {
		e = cO
		f = bL
		g = bM
		h = w
		i = d
		j = y
		k = o
		l = z
		n = 16
		goto a
	}
	cT = fe
	goto bC
dK:
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB - 20
	lC = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(lC)))
	nG = *(*float64)(unsafe.Add(a, uint32(bT)))
	lD = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	lE = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	lF = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	c6 = nG
	e5 = lF
	e6 = lD
	e7 = lE
	goto dL
D:
	lZ = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = fd
	l5 = m.G2
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = l7 + 4
	l8 = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*float64)(unsafe.Add(a, uint32(bW))) = c6
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = fb
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = fc
	*(*int32)(unsafe.Add(a, uint32(bW)+16)) = cR
	l9 = m.G2
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(l9))) = mb + 20
	fe = 0
	goto C
dM:
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ - 4
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	cP = lM
	goto dN
dO:
	lO = m.G0
	cQ = lO - 16
	m.G0 = cQ
	e8 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(cQ)+12)) = e8
	lP = *(*int32)(unsafe.Add(a, _consts[81]))
	bU = e8
	bV = lP
	cR = cQ
	goto dP
dQ:
	m.StepsLeft = b - 1
	lR = Fn4431(m, bU, bV, 4, 20)
	a = m.M
	b = m.StepsLeft
	lS = m.G1
	if lS == 1 {
		fb = bU
		fc = bV
		fd = 0
		goto D
	}
	P = lR
	goto dR
dS:
	*(*float64)(unsafe.Add(a, uint32(P+12))) = c6
	cS = base.B2i32(P == 0)
	goto dT
dU:
	if cS != 0 {
		goto g
	}
	if P&3 != 0 {
		goto g
	}
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	if lV&8 != 0 {
		goto g
	}
	goto dV
dW:
	m.StepsLeft = b - 1
	Fn8400(m, P)
	a = m.M
	b = m.StepsLeft
	fa = 1
	lX = m.G1
	if lX == fa {
		fb = P
		fc = cS
		fd = fa
		goto D
	}
	goto g
dX:
	m.G0 = cR + 16
	fe = P
	goto C
bD:
	aI = cU
	goto bE
bF:
	ff = me
	goto bG
bH:
	mg = m.G1
	if base.B2i32(mg == 0)|base.B2i32(x == 17) != 0 {
		goto dY
	}
	cZ = aI
dZ:
	mS = m.G1
	if mS == 0 {
		s = cZ
		t = d
		goto b
	}
	c0 = cZ
	goto bI
dY:
	bZ = 0
	mh = m.G1
	if mh == 2 {
		goto d0
	}
	c7 = math.Float64frombits(uint64(0xfff0000000000000))
	fg = bZ
	fh = bZ
	fi = bZ
d1:
	mp = m.G1
	if mp == 2 {
		goto d2
	}
	cV = bZ
d3:
	mw = m.G1
	if mw == 0 {
		goto d4
	}
	b1 = fg
	b2 = fh
	cX = fi
d5:
	mz = m.G1
	fk = 0
	if base.B2i32(mz == fk)|base.B2i32(cV == fk) != 0 {
		goto d6
	}
	Q = b1
d7:
	mC = m.G1
	if mC == 0 {
		goto d8
	}
	cY = b2
d9:
	mD = m.G1
	if mD == 0 {
		goto ea
	}
eb:
	mF = m.G1
	if base.B2i32(mF == 0)|base.B2i32(cV == 1) != 0 {
		goto ec
	}
h:
	mH = m.G1
	if mH == 0 {
		goto ed
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	mR = m.G1
	if mR == 1 {
		e = aI
		f = bX
		g = bY
		h = w
		i = d
		j = y
		k = o
		l = z
		n = 17
		goto a
	}
	cZ = fp
	goto dZ
d0:
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk - 20
	ml = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(ml)))
	nH = *(*float64)(unsafe.Add(a, uint32(b0)))
	mm = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	mn = *(*int32)(unsafe.Add(a, uint32(b0)+16))
	mo = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	c7 = nH
	fg = mo
	fh = mm
	fi = mn
	goto d1
F:
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = fo
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM + 4
	mN = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*float64)(unsafe.Add(a, uint32(b3))) = c7
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = fm
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = fn
	*(*int32)(unsafe.Add(a, uint32(b3)+16)) = cX
	mO = m.G2
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mQ + 20
	fp = 0
	goto E
d2:
	mq = m.G2
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ms - 4
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	cV = mv
	goto d3
d4:
	mx = m.G0
	cW = mx - 16
	m.G0 = cW
	fj = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(cW)+12)) = fj
	my = *(*int32)(unsafe.Add(a, _consts[81]))
	b1 = fj
	b2 = my
	cX = cW
	goto d5
d6:
	m.StepsLeft = b - 1
	mA = Fn4431(m, b1, b2, 4, 20)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == 1 {
		fm = b1
		fn = b2
		fo = 0
		goto F
	}
	Q = mA
	goto d7
d8:
	*(*float64)(unsafe.Add(a, uint32(Q+12))) = c7
	cY = base.B2i32(Q == 0)
	goto d9
ea:
	if cY != 0 {
		goto h
	}
	if Q&3 != 0 {
		goto h
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if mE&8 != 0 {
		goto h
	}
	goto eb
ec:
	m.StepsLeft = b - 1
	Fn8400(m, Q)
	a = m.M
	b = m.StepsLeft
	fl = 1
	mG = m.G1
	if mG == fl {
		fm = Q
		fn = cY
		fo = fl
		goto F
	}
	goto h
ed:
	m.G0 = cX + 16
	fp = Q
	goto E
bJ:
	b4 = 0
	mU = m.G1
	if mU == 2 {
		goto ee
	}
	c8 = math.Float64frombits(uint64(0x7ff0000000000000))
	fq = b4
	fr = b4
	fs = b4
ef:
	m2 = m.G1
	if m2 == 2 {
		goto eg
	}
	c1 = b4
eh:
	m9 = m.G1
	if m9 == 0 {
		goto ei
	}
	b6 = fq
	b7 = fr
	c3 = fs
ej:
	nc = m.G1
	fu = 0
	if base.B2i32(nc == fu)|base.B2i32(c1 == fu) != 0 {
		goto ek
	}
	R = b6
el:
	nf = m.G1
	if nf == 0 {
		goto em
	}
	c4 = b7
en:
	ng = m.G1
	if ng == 0 {
		goto eo
	}
ep:
	ni = m.G1
	if base.B2i32(ni == 0)|base.B2i32(c1 == 1) != 0 {
		goto eq
	}
i:
	nk = m.G1
	if nk == 0 {
		goto er
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	nu = m.G1
	if nu == 1 {
		e = c0
		f = bX
		g = bY
		h = w
		i = d
		j = y
		k = o
		l = z
		n = 18
		goto a
	}
	fA = fz
	goto bK
ee:
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX - 20
	mY = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(mY)))
	nI = *(*float64)(unsafe.Add(a, uint32(b5)))
	mZ = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	m0 = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	m1 = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	c8 = nI
	fq = m1
	fr = mZ
	fs = m0
	goto ef
H:
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = fy
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np + 4
	nq = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*float64)(unsafe.Add(a, uint32(b8))) = c8
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = fw
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = fx
	*(*int32)(unsafe.Add(a, uint32(b8)+16)) = c3
	nr = m.G2
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = nt + 20
	fz = 0
	goto G
eg:
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 - 4
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	c1 = m8
	goto eh
ei:
	na = m.G0
	c2 = na - 16
	m.G0 = c2
	ft = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(c2)+12)) = ft
	nb = *(*int32)(unsafe.Add(a, _consts[81]))
	b6 = ft
	b7 = nb
	c3 = c2
	goto ej
ek:
	m.StepsLeft = b - 1
	nd = Fn4431(m, b6, b7, 4, 20)
	a = m.M
	b = m.StepsLeft
	ne = m.G1
	if ne == 1 {
		fw = b6
		fx = b7
		fy = 0
		goto H
	}
	R = nd
	goto el
em:
	*(*float64)(unsafe.Add(a, uint32(R+12))) = c8
	c4 = base.B2i32(R == 0)
	goto en
eo:
	if c4 != 0 {
		goto i
	}
	if R&3 != 0 {
		goto i
	}
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if nh&8 != 0 {
		goto i
	}
	goto ep
eq:
	m.StepsLeft = b - 1
	Fn8400(m, R)
	a = m.M
	b = m.StepsLeft
	fv = 1
	nj = m.G1
	if nj == fv {
		fw = R
		fx = c4
		fy = fv
		goto H
	}
	goto i
er:
	m.G0 = c3 + 16
	fz = R
	goto G
bL:
	m.G0 = t + 32
	m.StepsLeft = b
	return s
}
func Fn7033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, iD, iE, iF, iG, iH, v, iI, iJ, iK, iL, iM, iN, iO, iP, iQ int32
	var iR, d, aN, ar, f, cO, cP, bk, eW, eX, o, iS, iT, iU, iV, iW int32
	var iX, iY, p, iZ, i0, as, cQ, eY, eZ, e0, i1, cR, c, ah, i2, e1 int32
	var cS, cT, e2, bl, e3, w, x, L, i3, e4, i4, i5, i6, i7, i8, V int32
	var i9, ja, jb, jc, jd, je, jf, jg, e, aO, e5, aP, N, e6, at, e7 int32
	var jh, ji, jj, jk, jl, jm, jn, bm, jo, jp, e8, e9, bn, W, bo, jq int32
	var fa, cU, jr, fb, cV, js, jt, ju, jv, jw, bp, jx, jy, jz, jA, cW int32
	var cX, bq, fc, jB, jC, jD, jE, jF, jG, jH, fd, jI, jJ, aQ, cY, cZ int32
	var jK, fe, c0, jL, jM, ff, jN, jO, jP, jQ, jR, jS, jT, br, jU, jV int32
	var jW, fg, jX, fh, jY, fi, fj, fk, jZ, fl, j0, fm, j1, j2, bs, bt int32
	var bu, j3, j4, fn, j5, bv, j6, c1, j7, bw, c2, j8, j9, ka, bx, kb int32
	var kc, kd, q, c3, ke, kf, g, fo, kg, c4, kh, fp, c5, ki, kj, kk int32
	var kl, km, fq, fr, fs, au, kn, ko, c6, c7, c8, c9, kp, kq, kr, ks int32
	var kt, ku, X, kv, kw, kx, ft, ky, by, kz, fu, bz, av, kA, kB, fv int32
	var kC, kD, fw, fx, ai, bA, kE, y, fy, fz, fA, fB, aR, bB, l, fC int32
	var da, fD, db, kF, dc, kG, kH, kI, kJ, fE, fF, kK, kL, kM, fG, kN int32
	var fH, kO, fI, dd, j, bC, kP, de, kQ, fJ, fK, fL, fM, kR, fN, fO int32
	var kS, df, kT, kU, fP, fQ, dg, bD, dh, fR, fS, fT, di, fU, fV, fW int32
	var dj, aw, dk, bE, O, kV, fX, fY, ax, dl, fZ, f0, dm, f1, dn, bF int32
	var bG, do, bH, kW, kX, bI, kY, kZ, dp, f2, f3, f4, dq, dr, k0, f5 int32
	var k1, bJ, ds, dt, bK, bL, f6, du, f7, aj, bM, f8, f9, ga, dv, gb int32
	var dw, dx, gc, dy, dz, dA, dB, dC, dD, dE, k2, k3, k4, k5, k6, k7 int32
	var gd, k8, k9, dF, dG, la, lb, lc, ld, le, lf, lg, ge, lh, li, gf int32
	var dH, gg, gh, dI, lj, gi, gj, lk, ll, lm, ln, lo, bN, lp, lq, lr int32
	var ls, dJ, dK, dL, gk, lt, lu, lv, lw, lx, ly, lz, gl, lA, lB, aS int32
	var dM, dN, lC, gm, dO, lD, lE, lF, lG, lH, lI, lJ, lK, lL, bO, lM int32
	var lN, lO, lP, gn, lQ, lR, lS, lT, lU, lV, lW, gp, lX, lY, lZ, gq int32
	var gr, l7, gs, dP, dQ, dR, dS, dT, dU, l8, gt, gu, gv, gw, gx, gy int32
	var gz, l9, gA, gB, ak, ma, dV, mb, gC, gD, gE, mc, md, gF, gG, dW int32
	var dX, gH, gI, dY, aT, dZ, d0, d1, d2, d3, me, gJ, bP, bQ, bR, al int32
	var am, n, r, mf, gK, gL, d4, aU, ay, mg, gM, mh, bS, bT, mi, mj int32
	var mk, bU, ml, mm, bV, k, gN, d5, gO, gP, mn, d6, d7, gQ, mo, d8 int32
	var mp, gR, gS, mq, bW, gT, mr, ms, gU, gV, gW, mt, mu, mv, Y, d9 int32
	var mw, bX, bY, mx, my, mz, bZ, mA, mB, gX, ea, gY, mC, mD, b0, b1 int32
	var mE, mF, mG, b2, mH, eb, mI, gZ, mJ, g0, mK, g1, g2, g3, mL, mM int32
	var mN, mO, mP, b3, b4, b5, ec, aV, mQ, mR, mS, b6, mT, ed, g4, ee int32
	var g5, mU, ef, eg, b7, eh, mV, mW, az, P, Q, aW, aX, g6, g7, g8 int32
	var mX, mY, b8, g9, ha, mZ, m0, b9, hb, hc, ei, ej, m1, hd, ek, m2 int32
	var he, el, hf, hg, m3, hh, m4, ca, hi, m5, hj, m6, cb, m7, m8, cc int32
	var aY, aA, m9, em, cd, na, nb, en, aZ, nc, hk, hl, nd, hm, ne, z int32
	var eo, nf, hn, ep, ng, an, aB, ho, nh, ce, hp, hq, cf, cg, ch, ci int32
	var eq, ao, cj, A, ck, Z, aa, ni, aC, hr, nj, cl, cm, ap, nk, nl int32
	var nm, B, nn, no, np, cn, aD, nq, hs, nr, ns, ht, nt, hu, nu, co int32
	var aE, cp, aF, aG, aH, nv, hv, nw, nx, aI, ny, nz, hw, hx, a0, cq int32
	var a1, a2, a3, nA, hy, nB, nC, nD, nE, cr, cs, ct, nF, nG, nH, hz int32
	var hA, nI, hB, ab, aq, ac, ad, ae, af, nJ, a4, nK, hC, hD, nL, nM int32
	var cu, cv, a5, nN, hE, hF, er, hG, hH, hI, hJ, hK, hL, cw, aJ, cx int32
	var a6, aK, a7, a8, nO, es, nP, nQ, hM, nR, et, eu, ev, ew, ex, ey int32
	var ez, nS, nT, cy, cz, a9, ba, bb, bc, bd, nU, cA, nV, hN, hO, eA int32
	var nW, nX, nY, hP, cB, eB, eC, eD, hQ, eE, eF, nZ, be, n0, cC, n1 int32
	var hR, hS, hT, hU, cD, cE, cF, cG, bf, cH, cI, n2, eG, n3, eH, bg int32
	var n4, n5, n6, cJ, n7, n8, aL, eI, n9, hV, hW, hX, cK, oa, eJ, ob int32
	var hY, hZ, h0, oc, bh, od, h1, oe, eK, of, h2, h3, og, h4, h5, bi int32
	var oh, h6, eL, oi, h7, h8, h9, cL, oj, ia, eM, eN, ib, ic, ok, id int32
	var ol, eO, cM, om, cN, on, oo, op, oq, or, bj, ie, h, ig, os, eP int32
	var ot, ih, eQ, ou, ov, ow, ox, oy, ii, ij, ik, il, im, in, io, ip int32
	var iq, eR, oz, ag, ir, eS, oA, is, it, oB, oC, iu, oD, iv, iw, R int32
	var S, s, oE, oF, oG, aM, T, t, oH, ix, oI, oJ, iy, i, iz, oK int32
	var eT, oL, iA, eU, oM, oN, oO, oP, oQ, oR, iB, iC, oS, C, D, E int32
	var F, G, H, I, J, oT, oU, oV, oW, oX, oY, K, oZ, o0, o1 int32
	var u, eV, o2, o3, o4, o5, o6, o7, o8, o9 int64
	_ = lD
	U = 0
	iD = m.G1
	if iD == 2 {
		goto ac
	}
	d = l0
	aN = l1
	ar = l2
	f = l3
	cO = l4
	cP = l5
	bk = l6
	eW = U
	eX = U
	o = U
ad:
	iS = m.G1
	if iS == 2 {
		goto ae
	}
	p = U
af:
	iZ = m.G1
	if iZ == 0 {
		goto ag
	}
	cR = cO
	c = eW
	ah = eX
ah:
	i2 = m.G1
	if i2 == 0 {
		goto ai
	}
	w = cR
	x = cP
	L = bk
aj:
	i3 = m.G1
	e4 = 0
	if base.B2i32(i3 == e4)|base.B2i32(p == e4) != 0 {
		goto ak
	}
	by = ar
al:
	kz = m.G1
	if kz == 0 {
		goto am
	}
	bz = aN
	av = by
an:
	kA = m.G1
	if kA == 0 {
		goto ao
	}
	ai = bz
	bA = av
ap:
	kE = m.G1
	if kE == 0 {
		goto aq
	}
	dk = ai
	bE = bA
	O = ah
ar:
	kV = m.G1
	if kV == 0 {
		goto as
	}
	dz = dk
	dA = bE
	dB = w
	dC = x
	dD = L
	dE = o
at:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(p == 1) != 0 {
		goto au
	}
	gs = dA
av:
	dP = dz
	dQ = gs
	dR = dB
	dS = dC
	dT = dD
	dU = dE
aw:
	l8 = m.G1
	if l8 == 0 {
		goto ax
	}
	gt = dP
	gu = dQ
	gv = dR
	gw = dS
	gx = dT
	gy = O
	gz = dU
ay:
	l9 = m.G1
	if l9 == 0 {
		goto az
	}
	gH = gt
	gI = gu
aA:
	dY = gH
	aT = gI
	dZ = gv
	d0 = gw
	d1 = gx
	d2 = gy
	d3 = gz
y:
	me = m.G1
	if aT != 0 {
		goto aB
	}
	gJ = 1
aC:
	if gJ == 0 {
		aM = aT
		T = f
		t = c
		goto h
	}
	bP = dY
	bQ = aT
	bR = dZ
	al = d0
	am = d1
	n = d2
	r = d3
n:
	mf = m.G1
	if mf == 0 {
		goto aD
	}
	d4 = bP
	aU = bQ
	ay = bR
aE:
	mg = m.G1
	if mg == 0 {
		goto aF
	}
	bS = d4
	bT = aU
aG:
	mi = m.G1
	if base.B2i32(mi == 0)|base.B2i32(p == 2) != 0 {
		goto aH
	}
	bU = bT
aI:
	ml = m.G1
	if ml == 0 {
		goto aJ
	}
	bX = bS
	bY = bU
aK:
	mx = m.G1
	if base.B2i32(mx == 0)|base.B2i32(p == 3) != 0 {
		goto aL
	}
	bZ = bY
aM:
	mA = m.G1
	if mA == 0 {
		goto aN
	}
	gX = bX
aO:
	ea = gX
	gY = bZ
aP:
	mC = m.G1
	if mC == 0 {
		goto aQ
	}
	b0 = ea
	b1 = gY
aR:
	mE = m.G1
	if base.B2i32(mE == 0)|base.B2i32(p == 4) != 0 {
		goto aS
	}
	b2 = b1
aT:
	mH = m.G1
	if mH == 0 {
		goto aU
	}
	b3 = b0
	b4 = b2
	b5 = ay
	ec = al
	aV = am
aV:
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(p == 5) != 0 {
		goto aW
	}
	b6 = b4
aX:
	mT = m.G1
	if mT == 0 {
		goto aY
	}
	ef = b3
	eg = b6
	b7 = b5
	eh = ec
aZ:
	mV = m.G1
	if mV == 0 {
		goto a0
	}
	eq = ef
	ao = eg
	cj = b7
	A = eh
	ck = aV
	Z = n
	aa = r
a1:
	ni = m.G1
	if ni == 0 {
		goto a2
	}
	cl = eq
	cm = ao
	ap = cj
a3:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(p == 6) != 0 {
		goto a4
	}
	B = ck
a5:
	nn = m.G1
	if nn == 0 {
		goto a6
	}
	cn = cl
	aD = cm
a7:
	nq = m.G1
	if nq == 0 {
		goto a8
	}
	co = cn
	aE = aD
	cp = ap
	aF = A
	aG = Z
	aH = aa
a9:
	nv = m.G1
	if base.B2i32(nv == 0)|base.B2i32(p == 7) != 0 {
		goto ba
	}
	aI = cp
bb:
	ny = m.G1
	if ny == 0 {
		goto bc
	}
	hx = co
	a0 = aE
	cq = aI
	a1 = aF
	a2 = aG
	a3 = aH
bd:
	nA = m.G1
	if nA == 0 {
		goto be
	}
	cr = hx
	cs = a0
	ct = cq
bf:
	nF = m.G1
	if base.B2i32(nF == 0)|base.B2i32(p == 8) != 0 {
		goto bg
	}
	hz = cr
bh:
	if B != 0 {
		goto bi
	}
	hA = 3
bj:
	nI = m.G1
	if nI != 0 {
		goto bk
	}
	hB = hA
bl:
	ab = hB
	aq = cs
	ac = ct
	ad = a1
	ae = a2
	af = a3
g:
	nJ = m.G1
	if nJ == 0 {
		goto bm
	}
	hG = ab
	hH = aq
	hI = ac
	hJ = ad
	hK = B
	hL = af
bn:
	cw = hG
	aJ = hH
	cx = hI
	a6 = hJ
	aK = hK
	a7 = ae
	a8 = hL
o:
	nO = m.G1
	if nO == 0 {
		goto bo
	}
	et = cw
	eu = aJ
	ev = cx
	ew = a6
	ex = aK
	ey = a7
	ez = a8
bp:
	nS = m.G1
	if nS == 0 {
		goto bq
	}
br:
	cy = et
	cz = eu
	a9 = ev
	ba = ew
	bb = ex
	bc = ey
	bd = ez
p:
	nU = m.G1
	if nU == 0 {
		goto bs
	}
	cB = cy
	eB = cz
	eC = a9
	eD = ba
	hQ = bb
	eE = bc
	eF = bd
bt:
	nZ = m.G1
	if nZ == 0 {
		goto bu
	}
	hS = cB
	hT = eB
	hU = hQ
bv:
	cD = hS
	cE = hT
	cF = eC
	cG = eD
	bf = hU
	cH = eE
	cI = eF
q:
	n2 = m.G1
	if n2 == 0 {
		goto bw
	}
	eH = cD
	bg = cE
bx:
	n4 = m.G1
	if base.B2i32(n4 == 0)|base.B2i32(p == 9) != 0 {
		goto by
	}
	cJ = bf
bz:
	n7 = m.G1
	if n7 == 0 {
		goto bA
	}
	ii = d
	ij = bg
	ik = f
	il = cJ
	im = c
bB:
	in = ii
	io = ij
	ip = ik
	iq = il
	eR = im
bC:
	oz = m.G1
	if oz == 0 {
		goto bD
	}
	R = io
	S = ip
	s = eR
f:
	oE = m.G1
	if oE == 0 {
		goto bE
	}
bF:
	aM = R
	T = S
	t = s
h:
	oH = m.G1
	if oH == 0 {
		goto bG
	}
bH:
	iB = aM
	iC = t
bI:
	oS = m.G1
	if oS == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG - 40
	iH = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(iH)))
	iI = *(*int32)(unsafe.Add(a, uint32(v)))
	iJ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	iK = *(*int32)(unsafe.Add(a, uint32(v)+12))
	iL = *(*int32)(unsafe.Add(a, uint32(v)+16))
	iM = *(*int32)(unsafe.Add(a, uint32(v)+20))
	iN = *(*int32)(unsafe.Add(a, uint32(v)+24))
	iO = *(*int32)(unsafe.Add(a, uint32(v)+28))
	iP = *(*int32)(unsafe.Add(a, uint32(v)+32))
	iQ = *(*int32)(unsafe.Add(a, uint32(v)+36))
	iR = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d = iI
	aN = iR
	ar = iJ
	f = iK
	cO = iL
	cP = iM
	bk = iN
	eW = iO
	eX = iP
	o = iQ
	goto ad
d:
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = J
	oV = m.G2
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = oX + 4
	oY = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(K))) = d
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(K)+36)) = I
	oZ = m.G2
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o1 + 40
	m.StepsLeft = b
	return 0
ae:
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV - 4
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	p = iY
	goto af
ag:
	i0 = m.G0
	as = i0 - 640
	m.G0 = as
	cQ = 0
	base.MemoryFill(m, as+12, cQ, int32(120))
	eY = base.B2i32(f == cQ)
	if eY == cQ {
		goto bK
	}
	e0 = eY
bL:
	*(*int32)(unsafe.Add(a, uint32(as)+140)) = bk
	*(*int32)(unsafe.Add(a, uint32(as)+136)) = cP
	*(*int32)(unsafe.Add(a, uint32(as)+132)) = cO
	i1 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cR = i1
	c = as
	ah = e0
	goto ah
bK:
	*(*int64)(unsafe.Add(a, uint32(f+4))) = 0
	eZ = *(*int32)(unsafe.Add(a, uint32(d+60)))
	*(*int32)(unsafe.Add(a, uint32(f))) = eZ
	e0 = eZ
	goto bL
ai:
	if cR == 0 {
		goto bM
	}
	e2 = bk
bN:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(d+56))) = bl
	*(*int32)(unsafe.Add(a, uint32(d+48))) = bl
	*(*int32)(unsafe.Add(a, uint32(d+20))) = bl
	e3 = 12
	*(*int64)(unsafe.Add(a, uint32(d+e3))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+4))) = bl
	w = c + 144
	x = c + e3
	L = e2
	goto aj
bM:
	e1 = (ar - aN) << 1
	if e1 != 0 {
		goto bO
	}
	cS = 20
bP:
	m.StepsLeft = b - 1
	cT = Fn9833(m, cS)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = cT
	if cT == 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(d+8))) = cS
	e2 = cT
	goto bN
bO:
	cS = e1
	goto bP
bQ:
	in = d
	io = ar
	ip = f
	iq = -5
	eR = c
	goto bC
ak:
	i4 = m.G1
	if i4 == 2 {
		goto bR
	}
	e = x
	aO = aN
	e5 = U
	aP = ar
	N = d
	e6 = U
	at = w
	e7 = U
bS:
	jh = m.G1
	if jh == 2 {
		goto bT
	}
	bm = U
bU:
	jo = m.G1
	if jo == 0 {
		goto bV
	}
	bn = e5
	W = e6
	bo = e7
bW:
	jq = m.G1
	if bo != 0 {
		goto bX
	}
	fa = 1
bY:
	cU = 0
	jr = m.G1
	if base.B2i32(jr == cU)|base.B2i32(bm == cU) != 0 {
		goto bZ
	}
	fb = cU
b0:
	if fb != 0 {
		goto b1
	}
	fh = bn
b2:
	jY = m.G1
	if jY == 0 {
		goto b3
	}
	bs = aO
	bt = fh
	bu = bo
b4:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(bm == 1) != 0 {
		goto b5
	}
	bv = bs
b6:
	j6 = m.G1
	if j6 != 0 {
		goto b7
	}
	c1 = base.B2i32(bv < 0)
b8:
	j7 = m.G1
	if j7 == 0 {
		goto b9
	}
	bw = bv
	c2 = c1
ca:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(bm == 2) != 0 {
		goto cb
	}
	bx = bw
cc:
	kb = m.G1
	if kb == 0 {
		goto cd
	}
	fs = bx
ce:
	au = fs
i:
	kn = m.G1
	if kn == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ky = m.G1
	if ky == 1 {
		C = aN
		D = ar
		E = w
		F = x
		G = L
		H = ah
		I = o
		J = 0
		goto d
	}
	by = ft
	goto al
bR:
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 32
	i8 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(i8)))
	i9 = *(*int32)(unsafe.Add(a, uint32(V)))
	ja = *(*int32)(unsafe.Add(a, uint32(V)+8))
	jb = *(*int32)(unsafe.Add(a, uint32(V)+12))
	jc = *(*int32)(unsafe.Add(a, uint32(V)+16))
	jd = *(*int32)(unsafe.Add(a, uint32(V)+20))
	je = *(*int32)(unsafe.Add(a, uint32(V)+24))
	jf = *(*int32)(unsafe.Add(a, uint32(V)+28))
	jg = *(*int32)(unsafe.Add(a, uint32(V)+4))
	e = jc
	aO = jg
	e5 = jd
	aP = ja
	N = jb
	e6 = je
	at = i9
	e7 = jf
	goto bS
r:
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = c9
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt + 4
	ku = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(X))) = at
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = c6
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = c7
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = c8
	kv = m.G2
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx + 32
	ft = 0
	goto z
bT:
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk - 4
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	bm = jn
	goto bU
bV:
	jp = m.G0
	e8 = jp - 48
	m.G0 = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(N+68)))
	bn = e9
	W = e8
	bo = base.B2i32(e9 == 0)
	goto bW
bX:
	fa = jq
	goto bY
bZ:
	fb = fa
	goto b0
b1:
	cV = 0
	js = m.G1
	if js == 2 {
		goto cg
	}
	cW = bn
	cX = 3972
	bq = cV
	fc = cV
ch:
	jB = m.G1
	if jB == 2 {
		goto ci
	}
	fd = cV
cj:
	jI = m.G1
	if jI == 0 {
		goto ck
	}
	cY = cX
	cZ = fc
cl:
	jK = m.G1
	fe = 0
	if base.B2i32(jK == fe)|base.B2i32(fd == fe) != 0 {
		goto cm
	}
	ff = bq
cn:
	jN = m.G1
	if jN == 0 {
		goto co
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	jX = m.G1
	if jX == 1 {
		c6 = aO
		c7 = bn
		c8 = bo
		c9 = 0
		goto r
	}
	fh = fg
	goto b2
cg:
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv - 16
	jw = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(jw)))
	jx = *(*int32)(unsafe.Add(a, uint32(bp)))
	jy = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	jz = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	jA = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	cW = jx
	cX = jy
	bq = jz
	fc = jA
	goto ch
cp:
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = c0
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS + 4
	jT = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(br))) = cW
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = cZ
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW + 16
	fg = 0
	goto A
ci:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 4
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	fd = jH
	goto cj
ck:
	jJ = m.G0
	aQ = jJ - 16
	m.G0 = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = bq
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = cX
	cY = aQ + 8
	cZ = aQ
	goto cl
cm:
	c0 = 0
	m.StepsLeft = b - 1
	jL = Fn7448(m, cW, 4135, c0, cY, c0)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		goto cp
	}
	ff = jL
	goto cn
co:
	m.G0 = cZ + 16
	fg = ff
	goto A
b3:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(e+16))) = u
	*(*int64)(unsafe.Add(a, uint32(e+24))) = u
	fi = e + 56
	*(*int64)(unsafe.Add(a, uint32(fi))) = u
	fj = -64
	*(*int64)(unsafe.Add(a, uint32(e-fj))) = u
	fk = 72
	*(*int64)(unsafe.Add(a, uint32(e+fk))) = u
	*(*int64)(unsafe.Add(a, uint32(e+80))) = u
	*(*int64)(unsafe.Add(a, uint32(e+88))) = u
	*(*int64)(unsafe.Add(a, uint32(e+96))) = u
	*(*int64)(unsafe.Add(a, uint32(e+104))) = u
	*(*int64)(unsafe.Add(a, uint32(e+112))) = u
	*(*int64)(unsafe.Add(a, uint32(e+40))) = u
	jZ = *(*int32)(unsafe.Add(a, uint32(N+52)))
	*(*int32)(unsafe.Add(a, uint32(e))) = jZ
	fl = 4
	j0 = *(*int32)(unsafe.Add(a, uint32(N+fk)))
	*(*int32)(unsafe.Add(a, uint32(e+fl))) = j0
	fm = 8
	j1 = *(*int32)(unsafe.Add(a, uint32(N+60)))
	*(*int32)(unsafe.Add(a, uint32(e+fm))) = j1
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	j2 = *(*int32)(unsafe.Add(a, uint32(N-fj)))
	*(*int32)(unsafe.Add(a, uint32(e+48))) = N
	*(*int32)(unsafe.Add(a, uint32(e+36))) = aP
	*(*int32)(unsafe.Add(a, uint32(e+32))) = aO
	*(*int32)(unsafe.Add(a, uint32(e+12))) = j2
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aO
	bs = W + fm
	bt = W + fl
	bu = fi
	goto b4
b5:
	m.StepsLeft = b - 1
	j4 = Fn7137(m, bs, bt, aP, e)
	a = m.M
	b = m.StepsLeft
	fn = 1
	j5 = m.G1
	if j5 == fn {
		c6 = bs
		c7 = bt
		c8 = bu
		c9 = fn
		goto r
	}
	bv = j4
	goto b6
b7:
	c1 = bt
	goto b8
b9:
	if c1 != 0 {
		au = bv
		goto i
	}
	bw = W + 8
	c2 = W + 4
	goto ca
cb:
	m.StepsLeft = b - 1
	j9 = Fn7138(m, at, bw, 0, c2, aP, e)
	a = m.M
	b = m.StepsLeft
	ka = m.G1
	if ka == 1 {
		c6 = bw
		c7 = c2
		c8 = bu
		c9 = 2
		goto r
	}
	bx = j9
	goto cc
cd:
	if bx < 0 {
		au = bx
		goto i
	}
	kc = *(*int32)(unsafe.Add(a, uint32(bu)))
	if kc <= 0 {
		goto cq
	}
	kd = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	q = Fn9833(m, 44)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto cr
	}
	*(*int64)(unsafe.Add(a, uint32(q))) = 6
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(q+40))) = c3
	*(*int32)(unsafe.Add(a, uint32(q+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(q+16))) = kd
	*(*int64)(unsafe.Add(a, uint32(q+8))) = 1
	ke = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(q+24))) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(e+60)))
	if kf < c3 {
		goto cs
	}
	fq = *(*int32)(unsafe.Add(a, uint32(e+104)))
	if fq != 0 {
		goto ct
	}
	fr = e + 72
cu:
	*(*int32)(unsafe.Add(a, uint32(fr))) = q
	*(*int32)(unsafe.Add(a, uint32(at))) = q
	fs = c3
	goto ce
cq:
	au = 0
	goto i
cr:
	au = -5
	goto i
cs:
	if q == 0 {
		goto B
	}
	g = q
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 2 <= uint32(fo-8) {
		goto cw
	}
	kh = *(*int32)(unsafe.Add(a, uint32(g+4)))
	m.StepsLeft = b - 1
	Fn7127(m, kh)
	a = m.M
	b = m.StepsLeft
	fp = *(*int32)(unsafe.Add(a, uint32(g+8)))
	m.StepsLeft = b - 1
	Fn9834(m, g)
	a = m.M
	b = m.StepsLeft
	if fp != 0 {
		g = fp
		goto cv
	}
B:
	au = -11
	goto i
a:
	m.StepsLeft = b - 1
	Fn9834(m, g)
	a = m.M
	b = m.StepsLeft
	goto B
cx:
	km = *(*int32)(unsafe.Add(a, uint32(g+8)))
	m.StepsLeft = b - 1
	Fn7127(m, km)
	a = m.M
	b = m.StepsLeft
	goto a
cy:
	kl = *(*int32)(unsafe.Add(a, uint32(g+36)))
	m.StepsLeft = b - 1
	Fn9834(m, kl)
	a = m.M
	b = m.StepsLeft
	goto a
cz:
	kk = *(*int32)(unsafe.Add(a, uint32(g+24)))
	m.StepsLeft = b - 1
	Fn7127(m, kk)
	a = m.M
	b = m.StepsLeft
	goto a
cA:
	kj = *(*int32)(unsafe.Add(a, uint32(g+8)))
	m.StepsLeft = b - 1
	Fn7127(m, kj)
	a = m.M
	b = m.StepsLeft
	goto a
cB:
	c5 = *(*int32)(unsafe.Add(a, uint32(g+40)))
	if c5 == 0 {
		goto a
	}
	ki = *(*int32)(unsafe.Add(a, uint32(c5)))
	m.StepsLeft = b - 1
	Fn9834(m, ki)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9834(m, c5)
	a = m.M
	b = m.StepsLeft
	goto a
cw:
	switch fo {
	case 0:
	case 1:
		goto cB
	default:
		goto a
	case 4:
		goto cy
	case 5:
		goto cA
	case 6:
		goto cz
	case 7:
		goto cx
	}
	kg = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if kg == 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if c4 == 0 {
		goto a
	}
	if c4 == g+20 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9834(m, c4)
	a = m.M
	b = m.StepsLeft
	goto a
ct:
	fr = fq
	goto cu
cf:
	ko = *(*int32)(unsafe.Add(a, uint32(e+60)))
	*(*int32)(unsafe.Add(a, uint32(N+12))) = ko
	m.G0 = W + 48
	ft = au
	goto z
am:
	if by != 0 {
		aM = by
		T = f
		t = c
		goto h
	}
	fu = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bz = base.B2i32(fu <= 0)
	av = fu
	goto an
ao:
	if bz != 0 {
		bP = bz
		bQ = av
		bR = w
		al = x
		am = L
		n = ah
		r = o
		goto n
	}
	kB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(kB+8))))
	kC = base.B2i32(fv&128 == 0)
	if fv&128 == 0 {
		bP = kC
		bQ = av
		bR = w
		al = x
		am = L
		n = ah
		r = o
		goto n
	}
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(d+53))))
	fw = kD & 1
	if fw != 0 {
		bP = fw
		bQ = av
		bR = w
		al = x
		am = L
		n = ah
		r = o
		goto n
	}
	fx = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ai = fx
	bA = base.B2i32(av == fx)
	goto ap
aq:
	if bA != 0 {
		gt = ai
		gu = bA
		gv = w
		gw = x
		gx = L
		gy = ah
		gz = o
		goto ay
	}
	m.StepsLeft = b - 1
	y = Fn9833(m, ai<<2+4)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto cC
	}
	if ai <= 0 {
		goto C
	}
	fy = ai + 1
	fz = 2
	if fz < fy {
		goto cD
	}
	fA = fz
cE:
	fB = fA<<2 - 4
	if fB == 0 {
		goto C
	}
	base.MemoryFill(m, y+4, int32(0), fB)
C:
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = 0
	aR = c + 172
	bB = c + 144
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(bB)))
	fC = *(*int32)(unsafe.Add(a, uint32(l)))
	if fC != 6 {
		goto cF
	}
	kH = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if kH != 1 {
		goto t
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	if kI&4 != 0 {
		goto cG
	}
	kM = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if kM == 0 {
		goto t
	}
	fG = l + 24
	kN = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = kN
	*(*int32)(unsafe.Add(a, uint32(fG))) = 0
	m.StepsLeft = b - 1
	Fn7127(m, l)
	a = m.M
	b = m.StepsLeft
	goto s
cC:
	dY = ai
	aT = -5
	dZ = w
	d0 = x
	d1 = L
	d2 = y
	d3 = o
	goto y
cD:
	fA = fy
	goto cE
D:
	fI = *(*int32)(unsafe.Add(a, uint32(c)+144))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+72))
	j = fI
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = 0
	kP = *(*int32)(unsafe.Add(a, uint32(j)))
	switch kP - 4 {
	case 0:
		goto cH
	case 1:
		df = 8
		goto u
	case 2:
		goto cI
	case 3:
		goto cJ
	case 4, 5:
		goto cK
	default:
		dj = bC
	}
F:
	aw = dj
j:
	dk = fI
	bE = aw
	O = y
	goto ar
t:
	bB = l + 24
	goto s
k:
	goto D
cL:
	fH = l + 8
	kO = *(*int32)(unsafe.Add(a, uint32(fH)))
	if kO != 0 {
		bB = fH
		goto s
	}
	goto k
cF:
	switch fC - 5 {
	case 0:
	default:
		goto k
	case 2:
		goto cL
	case 3, 4:
		goto cM
	}
	db = l + 8
	kF = *(*int32)(unsafe.Add(a, uint32(db)))
	m.StepsLeft = b - 1
	Fn7034(m, db, y, aR)
	a = m.M
	b = m.StepsLeft
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	if kF == dc {
		goto k
	}
	kG = *(*int32)(unsafe.Add(a, uint32(dc)))
	if kG != 5 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn7136(m, l, dc)
	a = m.M
	b = m.StepsLeft
	goto D
cM:
	da = l
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn7034(m, da+4, y, aR)
	a = m.M
	b = m.StepsLeft
	fD = *(*int32)(unsafe.Add(a, uint32(da+8)))
	if fD != 0 {
		da = fD
		goto cN
	}
	goto k
cG:
	kJ = *(*int32)(unsafe.Add(a, uint32(aR)))
	fE = kJ + 1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fE
	fF = l + 12
	kK = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(y+kK<<2))) = fE
	kL = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = kL
	goto t
cJ:
	fW = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if fW != 0 {
		j = fW
		goto E
	}
	dj = bC
	goto F
cH:
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(j+5))))
	if kU&8 == 0 {
		goto cO
	}
	fP = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if 0 < fP {
		goto cP
	}
	fV = bC
cQ:
	*(*int32)(unsafe.Add(a, uint32(j+8))) = fV
	aw = 0
	goto j
u:
	kT = *(*int32)(unsafe.Add(a, uint32(j+df)))
	j = kT
	goto E
cI:
	fL = 24
	fM = 8
	kR = *(*int32)(unsafe.Add(a, uint32(j+fM)))
	if kR != fM {
		df = fL
		goto u
	}
	fN = j + 12
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	if dd < fO {
		goto cR
	}
	kS = *(*int32)(unsafe.Add(a, uint32(y+fO<<2)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = kS
	df = fL
	goto u
cK:
	de = j
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(de+4)))
	m.StepsLeft = b - 1
	fJ = Fn7035(m, kQ, y, dd)
	a = m.M
	b = m.StepsLeft
	if fJ != 0 {
		dj = fJ
		goto F
	}
	fK = *(*int32)(unsafe.Add(a, uint32(de+8)))
	if fK != 0 {
		de = fK
		goto cS
	}
	aw = 0
	goto j
cR:
	aw = -208
	goto j
cO:
	aw = -209
	goto j
cP:
	fQ = *(*int32)(unsafe.Add(a, uint32(j+36)))
	if fQ != 0 {
		goto cT
	}
	dg = j + 12
cU:
	bD = bC
	dh = dg
	fR = fP
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = *(*int32)(unsafe.Add(a, uint32(dh)))
	if dd < fS {
		goto cW
	}
	fT = *(*int32)(unsafe.Add(a, uint32(y+fS<<2)))
	if 0 < fT {
		goto cX
	}
	di = bD
cY:
	fU = fR - 1
	if fU != 0 {
		bD = di
		dh = dh + 4
		fR = fU
		goto cV
	}
	fV = di
	goto cQ
cT:
	dg = fQ
	goto cU
cW:
	aw = -208
	goto j
cX:
	*(*int32)(unsafe.Add(a, uint32(dg+bD<<2))) = fT
	di = bD + 1
	goto cY
as:
	if bE != 0 {
		dP = dk
		dQ = bE
		dR = w
		dS = x
		dT = L
		dU = o
		goto aw
	}
	fX = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if fX <= 0 {
		bJ = o
		goto v
	}
	fY = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if fY != 0 {
		goto cZ
	}
	ax = c + 84
c0:
	dl = fX + 1
	if dl < 3 {
		goto c1
	}
	fZ = 2
	if dl <= fZ {
		goto c2
	}
	f0 = dl
c3:
	dm = 1
	f1 = f0 - dm
	dn = f1 & -2
	bF = dm
	bG = O + 8
	do = 0
	bH = ax + 4
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kW = *(*int32)(unsafe.Add(a, uint32(bG-4)))
	if 0 < kW {
		goto c5
	}
	bI = bF
c6:
	kY = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 0 < kY {
		goto c7
	}
	dp = bI
c8:
	f2 = 8
	f3 = do + 2
	if dn != f3 {
		bF = dp
		bG = bG + f2
		do = f3
		bH = bH + f2
		goto c4
	}
	if f1&dm == 0 {
		bJ = dn
		goto v
	}
	f4 = dp
	dq = dn
	dr = do + 3
c9:
	k0 = *(*int32)(unsafe.Add(a, uint32(O+dr<<2)))
	if k0 <= 0 {
		bJ = dq
		goto v
	}
	f5 = 2
	k1 = *(*int32)(unsafe.Add(a, uint32(ax+dr<<(uint(f5)%32))))
	*(*int32)(unsafe.Add(a, uint32(ax+f4<<(uint(f5)%32)))) = k1
	bJ = dq
v:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dt = 1
	bK = O + 8
	bL = 0
	f6 = bJ
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if int32(uint32(ds)>>(uint(dt)%32))&1 == 0 {
		aj = bL
		bM = f6
		goto G
	}
	du = *(*int32)(unsafe.Add(a, uint32(bK-4)))
	f7 = base.B2i32(31 < du)
	if 31 < du {
		aj = bL
		bM = f7
		goto G
	}
	aj = int32(int64(bL) | int64(int32(1)<<(uint(du)%32)))
	bM = f7
G:
	f8 = dt + 1
	f9 = base.B2i32(f8 == 32)
	if f9 == 0 {
		goto db
	}
	gc = d + 12
	dy = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(gc))) = dy
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dy
	dz = gc
	dA = dy
	dB = f9
	dC = aj
	dD = ds
	dE = bM
	goto at
cZ:
	ax = fY
	goto c0
c1:
	f4 = 1
	dq = o
	dr = 1
	goto c9
c2:
	f0 = fZ
	goto c3
c5:
	kX = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bF<<2+ax))) = kX
	bI = bF + 1
	goto c6
c7:
	kZ = *(*int32)(unsafe.Add(a, uint32(bH+4)))
	*(*int32)(unsafe.Add(a, uint32(bI<<2+ax))) = kZ
	dp = bI + 1
	goto c8
db:
	ga = f8 - 1
	if int32(uint32(ds)>>(uint(ga)%32))&2 == 0 {
		dw = aj
		dx = bM
		goto H
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bK)))
	gb = base.B2i32(31 < dv)
	if 31 < dv {
		dw = aj
		dx = gb
		goto H
	}
	dw = int32(int64(aj) | int64(int32(1)<<(uint(dv)%32)))
	dx = gb
H:
	dt = ga + 2
	bK = bK + 8
	bL = dw
	f6 = dx
	goto da
au:
	k3 = m.G1
	if k3 == 2 {
		goto dc
	}
	dF = d
	dG = O
dd:
	la = m.G1
	if la == 2 {
		goto de
	}
	ge = 0
df:
	lh = m.G1
	li = m.G1
	if li != 0 {
		goto dg
	}
	gf = *(*int32)(unsafe.Add(a, uint32(dF+68)))
	dH = gf
	gg = gf
dh:
	if gg != 0 {
		goto di
	}
	gh = lh
dj:
	dI = 0
	lj = m.G1
	if base.B2i32(lj == dI)|base.B2i32(ge == dI) != 0 {
		goto dk
	}
	gi = dI
dl:
	if gi != 0 {
		goto dm
	}
dn:
	gn = 0
	lQ = m.G1
	if lQ == gn {
		gq = gn
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	gr = 1
	l7 = m.G1
	if l7 == gr {
		C = dz
		D = dA
		E = dB
		F = dC
		G = dD
		H = O
		I = dE
		J = gr
		goto d
	}
	gs = gq
	goto av
dc:
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 - 8
	k7 = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(k7)))
	k8 = *(*int32)(unsafe.Add(a, uint32(gd)))
	k9 = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	dF = k8
	dG = k9
	goto dd
do:
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = 0
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV + 4
	lW = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = dH
	*(*int32)(unsafe.Add(a, uint32(gp)+4)) = dG
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ + 8
	gq = 0
	goto I
de:
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld - 4
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	ge = lg
	goto df
dg:
	dH = dF
	gg = 1
	goto dh
di:
	gh = 1
	goto dj
dk:
	gi = gh
	goto dl
dm:
	gj = 0
	lk = m.G1
	if lk == 2 {
		goto dp
	}
	dJ = dH
	dK = 3975
	dL = dG
	gk = gj
dq:
	lt = m.G1
	if lt == 2 {
		goto dr
	}
	gl = gj
ds:
	lA = m.G1
	if lA == 0 {
		goto dt
	}
	dM = dK
	dN = gk
du:
	lC = m.G1
	gm = 0
	if base.B2i32(lC == gm)|base.B2i32(gl == gm) != 0 {
		goto dv
	}
dw:
	lF = m.G1
	if lF == 0 {
		goto dx
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	lP = m.G1
	if lP == 1 {
		goto do
	}
	goto dn
dp:
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln - 16
	lo = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(lo)))
	lp = *(*int32)(unsafe.Add(a, uint32(bN)))
	lq = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	lr = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	ls = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	dJ = lp
	dK = lq
	dL = lr
	gk = ls
	goto dq
dy:
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = dO
	lI = m.G2
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = lK + 4
	lL = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = dJ
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = dM
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = dL
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = dN
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO + 16
	goto J
dr:
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw - 4
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	gl = lz
	goto ds
dt:
	lB = m.G0
	aS = lB - 16
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = dL
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = dK
	dM = aS + 8
	dN = aS
	goto du
dv:
	dO = 0
	m.StepsLeft = b - 1
	lD = Fn7448(m, dJ, 4135, dO, dM, dO)
	a = m.M
	b = m.StepsLeft
	lE = m.G1
	if lE == 1 {
		goto dy
	}
	goto dw
dx:
	m.G0 = dN + 16
	goto J
ax:
	m.StepsLeft = b - 1
	Fn9834(m, O)
	a = m.M
	b = m.StepsLeft
	dY = dP
	aT = dQ
	dZ = dR
	d0 = dS
	d1 = dT
	d2 = O
	d3 = dU
	goto y
az:
	gA = *(*int32)(unsafe.Add(a, uint32(c)+144))
	gB = 0
	ak = gA
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ma = *(*int32)(unsafe.Add(a, uint32(ak)))
	switch ma - 4 {
	case 0:
		goto dz
	case 1:
		goto dA
	case 2:
		gE = 24
		goto L
	case 3:
		goto dB
	case 4, 5:
		goto dC
	default:
		dW = gB
	}
M:
	dX = dW
N:
	gH = gA
	gI = dX
	goto aA
dB:
	gG = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	if gG != 0 {
		ak = gG
		goto K
	}
	dW = gB
	goto M
dz:
	md = int32(*(*uint8)(unsafe.Add(a, uint32(ak+5))))
	if md&8 != 0 {
		goto dD
	}
	gF = -209
dE:
	dX = gF
	goto N
L:
	mc = *(*int32)(unsafe.Add(a, uint32(ak+gE)))
	ak = mc
	goto K
dA:
	gE = 8
	goto L
dC:
	dV = ak
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mb = *(*int32)(unsafe.Add(a, uint32(dV+4)))
	m.StepsLeft = b - 1
	gC = Fn7036(m, mb)
	a = m.M
	b = m.StepsLeft
	if gC != 0 {
		dW = gC
		goto M
	}
	gD = *(*int32)(unsafe.Add(a, uint32(dV+8)))
	if gD != 0 {
		dV = gD
		goto dF
	}
	dX = 0
	goto N
dD:
	gF = 0
	goto dE
aB:
	gJ = me
	goto aC
aD:
	gK = *(*int32)(unsafe.Add(a, uint32(c)+68))
	gL = 0
	d4 = gL
	aU = gK
	ay = base.B2i32(gK <= gL)
	goto aE
aF:
	if ay != 0 {
		ea = d4
		gY = aU
		goto aP
	}
	m.StepsLeft = b - 1
	gM = Fn9833(m, aU<<3)
	a = m.M
	b = m.StepsLeft
	if gM != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = gM
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = aU
		*(*int32)(unsafe.Add(a, uint32(c))) = 0
		*(*int32)(unsafe.Add(a, uint32(c)+64)) = c
		mh = *(*int32)(unsafe.Add(a, uint32(c)+144))
		bS = mh
		bT = c + 12
		goto aG
	}
	aM = -5
	T = f
	t = c
	goto h
aH:
	m.StepsLeft = b - 1
	mj = Fn7037(m, bS, bT)
	a = m.M
	b = m.StepsLeft
	mk = m.G1
	if mk == 1 {
		C = bS
		D = bT
		E = ay
		F = al
		G = am
		H = n
		I = r
		J = 2
		goto d
	}
	bU = mj
	goto aI
aJ:
	if bU != 0 {
		R = bU
		S = f
		s = c
		goto f
	}
	mm = *(*int32)(unsafe.Add(a, uint32(c)+144))
	bV = 0
	k = mm
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gN = *(*int32)(unsafe.Add(a, uint32(k)))
	if gN != 7 {
		goto dH
	}
	gS = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if base.I32_popcnt(gS) != 1 {
		Y = bV
		goto e
	}
	if 3 < uint32(base.I32_ctz(gS)-10) {
		Y = bV
		goto e
	}
	mq = *(*int32)(unsafe.Add(a, uint32(k+8)))
	k = mq
	goto dG
O:
	if d9 < 0 {
		R = d9
		S = f
		s = c
		goto f
	}
	mw = *(*int32)(unsafe.Add(a, uint32(c)+144))
	bX = mw
	bY = c + 12
	goto aK
e:
	d9 = Y
	goto O
dI:
	bW = k + 4
	gT = *(*int32)(unsafe.Add(a, uint32(bW)))
	if gT&384 == 256 {
		goto dJ
	}
dK:
	mt = *(*int32)(unsafe.Add(a, uint32(k+24)))
	m.StepsLeft = b - 1
	mu = Fn7038(m, mt)
	a = m.M
	b = m.StepsLeft
	mv = *(*int32)(unsafe.Add(a, uint32(bW)))
	Y = mu | int32(uint32(mv)>>8)&1
	goto e
dH:
	switch gN - 5 {
	case 0:
	case 1:
		goto dI
	default:
		Y = bV
		goto e
	case 3, 4:
		goto dL
	}
	mo = *(*int32)(unsafe.Add(a, uint32(k+8)))
	m.StepsLeft = b - 1
	d8 = Fn7038(m, mo)
	a = m.M
	b = m.StepsLeft
	mp = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if mp != 0 {
		Y = d8
		goto e
	}
	if d8 != 1 {
		Y = d8
		goto e
	}
	gR = 1
	*(*int32)(unsafe.Add(a, uint32(k+36))) = gR
	d9 = gR
	goto O
dL:
	d5 = k
	gO = bV
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gP = 1
	mn = *(*int32)(unsafe.Add(a, uint32(d5+4)))
	m.StepsLeft = b - 1
	d6 = Fn7038(m, mn)
	a = m.M
	b = m.StepsLeft
	if d6 != gP {
		goto dN
	}
	d7 = gP
dO:
	gQ = *(*int32)(unsafe.Add(a, uint32(d5+8)))
	if gQ != 0 {
		d5 = gQ
		gO = d7
		goto dM
	}
	Y = d7
	goto e
dN:
	if d6 < 0 {
		Y = d6
		goto e
	}
	d7 = gO
	goto dO
dJ:
	*(*int32)(unsafe.Add(a, uint32(bW))) = gT | 8
	mr = *(*int32)(unsafe.Add(a, uint32(k+24)))
	m.StepsLeft = b - 1
	ms = Fn7046(m, mr)
	a = m.M
	b = m.StepsLeft
	gU = *(*int32)(unsafe.Add(a, uint32(bW)))
	if ms != 0 {
		goto dP
	}
	gW = gU
dQ:
	*(*int32)(unsafe.Add(a, uint32(k+4))) = gW & -9
	goto dK
dP:
	gV = gU | 128
	*(*int32)(unsafe.Add(a, uint32(k+4))) = gV
	gW = gV
	goto dQ
aL:
	m.StepsLeft = b - 1
	my = Fn7039(m, bX, bY)
	a = m.M
	b = m.StepsLeft
	mz = m.G1
	if mz == 1 {
		C = bX
		D = bY
		E = ay
		F = al
		G = am
		H = n
		I = r
		J = 3
		goto d
	}
	bZ = my
	goto aM
aN:
	if bZ != 0 {
		R = bZ
		S = f
		s = c
		goto f
	}
	mB = *(*int32)(unsafe.Add(a, uint32(c)+68))
	gX = mB
	goto aO
aQ:
	*(*int32)(unsafe.Add(a, uint32(d+28))) = ea
	mD = *(*int32)(unsafe.Add(a, uint32(c)+144))
	b0 = mD
	b1 = c + 12
	goto aR
aS:
	m.StepsLeft = b - 1
	mF = Fn7040(m, b0, d, 0, b1)
	a = m.M
	b = m.StepsLeft
	mG = m.G1
	if mG == 1 {
		C = b0
		D = b1
		E = ay
		F = al
		G = am
		H = n
		I = r
		J = 4
		goto d
	}
	b2 = mF
	goto aT
aU:
	if b2 != 0 {
		R = b2
		S = f
		s = c
		goto f
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(d+32))) = eb
	mI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(d+36))) = mI | eb
	*(*int32)(unsafe.Add(a, uint32(d+104))) = 0
	eV = 0
	*(*int64)(unsafe.Add(a, uint32(d+76))) = eV
	gZ = d + 84
	*(*int64)(unsafe.Add(a, uint32(gZ))) = eV
	*(*int64)(unsafe.Add(a, uint32(d+92))) = eV
	mJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	g0 = d + 52
	mK = *(*int32)(unsafe.Add(a, uint32(g0)))
	g1 = mK & 48
	if g1 != 0 {
		goto dR
	}
	g2 = mJ | eb
dS:
	*(*int32)(unsafe.Add(a, uint32(d+40))) = g2
	g3 = d + 100
	mL = *(*int32)(unsafe.Add(a, uint32(g3)))
	m.StepsLeft = b - 1
	Fn9834(m, mL)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g3))) = 0
	mM = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(c)+148)) = 0
	mN = *(*int32)(unsafe.Add(a, uint32(d+60)))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = mN
	mO = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = mO
	mP = *(*int32)(unsafe.Add(a, uint32(d+72)))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = mP
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = c + 12
	b3 = mM
	b4 = c + 172
	b5 = c + 148
	ec = g1
	aV = gZ
	goto aV
dR:
	g2 = -1
	goto dS
aW:
	m.StepsLeft = b - 1
	mR = Fn7041(m, b3, b4, b5)
	a = m.M
	b = m.StepsLeft
	mS = m.G1
	if mS == 1 {
		C = b3
		D = b4
		E = b5
		F = ec
		G = aV
		H = n
		I = r
		J = 5
		goto d
	}
	b6 = mR
	goto aX
aY:
	if b6 != 0 {
		R = b6
		S = f
		s = c
		goto f
	}
	ed = *(*int32)(unsafe.Add(a, uint32(c)+184))
	g4 = ed & 2072
	ee = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if ee&6144 != 0 {
		goto dT
	}
	g5 = 53253
dU:
	*(*int32)(unsafe.Add(a, uint32(aV))) = g4 | g5&ee
	if ed&24 != 0 {
		goto dV
	}
dW:
	mU = *(*int32)(unsafe.Add(a, uint32(c)+220))
	ef = ed
	eg = ee
	b7 = base.B2i32(0 < mU)
	eh = g4
	goto aZ
dT:
	g5 = 20485
	goto dU
dV:
	o2 = *(*int64)(unsafe.Add(a, uint32(c)+172))
	*(*int64)(unsafe.Add(a, uint32(d+88))) = o2
	goto dW
a0:
	if b7 == 0 {
		goto dX
	}
dY:
	az = *(*int32)(unsafe.Add(a, uint32(d+60)))
	P = c + 192
	Q = c + 248
	aW = *(*int32)(unsafe.Add(a, uint32(c+276)))
	if aW == 0 {
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+220)))
	if aX == 0 {
		goto w
	}
	if 2 < aX {
		ei = aX
		ej = aW
		goto P
	}
	if 2 < aW {
		ei = aX
		ej = aW
		goto P
	}
	g6 = 4
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(c+224))))
	g8 = base.I32_extend8_s(g7)
	if g8 < 0 {
		b8 = g6
		goto Q
	}
	if g8 == 0 {
		goto dZ
	}
d0:
	mY = int32(*(*int16)(unsafe.Add(a, uint32(g7<<1)+uint32(_consts[82]))))
	b8 = mY
Q:
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(c+280))))
	ha = base.I32_extend8_s(g9)
	if ha < 0 {
		b9 = g6
		goto R
	}
	if ha == 0 {
		goto d1
	}
d2:
	m0 = int32(*(*int16)(unsafe.Add(a, uint32(g9<<1)+uint32(_consts[82]))))
	b9 = m0
R:
	if 1 < aW {
		goto d3
	}
	hb = b8
d4:
	if 1 < aX {
		goto d5
	}
	hc = b9
d6:
	ei = hc
	ej = hb
P:
	m1 = *(*int32)(unsafe.Add(a, uint32(c+272)))
	hd = 0
	ek = ej << (uint(base.B2i32(m1 <= hd)) % 32)
	if ek <= hd {
		goto l
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(c+216)))
	he = 0
	el = ei << (uint(base.B2i32(m2 <= he)) % 32)
	if el <= he {
		goto w
	}
	hf = 0
	hg = *(*int32)(unsafe.Add(a, uint32(c+196)))
	if hg == -1 {
		ca = hf
		goto S
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(P)))
	hh = hg - m3
	if 99 < uint32(hh) {
		ca = el
		goto S
	}
	m4 = int32(*(*int16)(unsafe.Add(a, uint32(hh<<1)+uint32(_consts[83]))))
	ca = el * m4
S:
	hi = *(*int32)(unsafe.Add(a, uint32(c+252)))
	if hi == -1 {
		cb = hf
		goto T
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	hj = hi - m5
	if 99 < uint32(hj) {
		goto d7
	}
	m6 = int32(*(*int16)(unsafe.Add(a, uint32(hj<<1)+uint32(_consts[83]))))
	cb = ek * m6
T:
	if ca < cb {
		goto w
	}
	if cb < ca {
		goto l
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	m8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(m8) <= uint32(m7) {
		goto l
	}
w:
	o3 = *(*int64)(unsafe.Add(a, uint32(Q)+48))
	*(*int64)(unsafe.Add(a, uint32(P)+48)) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(Q)+40))
	*(*int64)(unsafe.Add(a, uint32(P)+40)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(Q)+32))
	*(*int64)(unsafe.Add(a, uint32(P)+32)) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(P))) = o9
l:
	cc = 1
	aY = *(*int32)(unsafe.Add(a, uint32(c)+220))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+380))
	m9 = base.B2i32(aA <= 0)
	if aA <= 0 {
		cf = aA
		cg = m9
		ch = n
		ci = r
		goto x
	}
	em = 200
	cd = base.I32_div_u_s(em, aA)
	na = base.B2i32(uint32(em) < uint32(aA))
	if uint32(em) < uint32(aA) {
		cf = na
		cg = cd
		ch = n
		ci = r
		goto x
	}
	nb = *(*int32)(unsafe.Add(a, uint32(c)+216))
	en = 0
	aZ = aY * 20 << (uint(base.B2i32(nb <= en)) % 32)
	nc = base.B2i32(aZ <= en)
	if aZ <= en {
		cy = nc
		cz = aY
		a9 = cd
		ba = az
		bb = cc
		bc = n
		bd = aZ
		goto p
	}
	hk = 0
	hl = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if hl == -1 {
		z = hk
		goto U
	}
	nd = *(*int32)(unsafe.Add(a, uint32(c)+192))
	hm = hl - nd
	if 99 < uint32(hm) {
		z = aZ
		goto U
	}
	ne = int32(*(*int16)(unsafe.Add(a, uint32(hm<<1)+uint32(_consts[83]))))
	z = aZ * ne
U:
	eo = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if eo == -1 {
		an = hk
		aB = eo
		goto V
	}
	nf = *(*int32)(unsafe.Add(a, uint32(c)+360))
	hn = eo - nf
	ep = base.B2i32(uint32(hn) <= 99)
	if ep == 0 {
		goto d8
	}
	ng = int32(*(*int16)(unsafe.Add(a, uint32(hn<<1)+uint32(_consts[83]))))
	an = cd * ng
	aB = ep
V:
	ho = base.B2i32(z < an)
	if z < an {
		cy = an
		cz = aY
		a9 = ho
		ba = az
		bb = cc
		bc = z
		bd = aB
		goto p
	}
	nh = base.B2i32(an < z)
	if an < z {
		cf = nh
		cg = ho
		ch = z
		ci = aB
		goto x
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+192))
	hp = *(*int32)(unsafe.Add(a, uint32(c)+360))
	hq = base.B2i32(uint32(hp) < uint32(ce))
	if uint32(hp) < uint32(ce) {
		cy = hq
		cz = aY
		a9 = ce
		ba = az
		bb = cc
		bc = z
		bd = aB
		goto p
	}
	cf = hq
	cg = ce
	ch = z
	ci = aB
x:
	eq = cf
	ao = aY
	cj = cg
	A = az
	ck = cc
	Z = ch
	aa = ci
	goto a1
dX:
	mW = *(*int32)(unsafe.Add(a, uint32(c)+276))
	if mW <= 0 {
		et = ef
		eu = eg
		ev = b7
		ew = eh
		ex = aV
		ey = n
		ez = r
		goto bp
	}
	goto dY
dZ:
	mX = *(*int32)(unsafe.Add(a, uint32(az+12)))
	if 1 < mX {
		b8 = 20
		goto Q
	}
	goto d0
d1:
	mZ = *(*int32)(unsafe.Add(a, uint32(az+12)))
	if 1 < mZ {
		b9 = 20
		goto R
	}
	goto d2
d3:
	hb = b8 + 5
	goto d4
d5:
	hc = b9 + 5
	goto d6
d7:
	cb = ek
	goto T
d8:
	an = cd
	aB = ep
	goto V
a2:
	if ao == 0 {
		goto d9
	}
	m.StepsLeft = b - 1
	aC = Fn9833(m, ao)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d+100))) = aC
	if aC == 0 {
		goto ea
	}
	if ao != 0 {
		goto eb
	}
ec:
	hr = aC + ao
	*(*int32)(unsafe.Add(a, uint32(d+104))) = hr
	nj = *(*int32)(unsafe.Add(a, uint32(A+60)))
	cl = aC
	cm = hr
	ap = nj
	goto a3
d9:
	cw = eq
	aJ = 0
	cx = cj
	a6 = A
	aK = ck
	a7 = Z
	a8 = aa
	goto o
ea:
	cw = aC
	aJ = -5
	cx = cj
	a6 = A
	aK = 0
	a7 = Z
	a8 = aa
	goto o
eb:
	base.MemoryCopy(m, aC, c+224, ao)
	goto ec
a4:
	m.StepsLeft = b - 1
	nl = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, cl, cm, A)
	a = m.M
	b = m.StepsLeft
	nm = m.G1
	if nm == 1 {
		C = cl
		D = cm
		E = ap
		F = A
		G = ck
		H = Z
		I = aa
		J = 6
		goto d
	}
	B = nl
	goto a5
a6:
	no = *(*int32)(unsafe.Add(a, uint32(c)+220))
	np = *(*int32)(unsafe.Add(a, uint32(c)+216))
	cn = base.B2i32(np <= 0)
	aD = no
	goto a7
a8:
	if cn != 0 {
		hx = cn
		a0 = aD
		cq = ap
		a1 = A
		a2 = Z
		a3 = aa
		goto bd
	}
	if aD <= 2 {
		goto ed
	}
ee:
	ht = d + 100
	nt = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = d + 104
	nu = *(*int32)(unsafe.Add(a, uint32(hu)))
	co = 4
	aE = ht
	cp = nt
	aF = hu
	aG = nu
	aH = d + 108
	goto a9
ed:
	hs = 4
	nr = base.B2i32(aD != 2)
	if aD != 2 {
		ab = hs
		aq = nr
		ac = ap
		ad = A
		ae = Z
		af = aa
		goto g
	}
	ns = base.B2i32(B == 0)
	if B == 0 {
		ab = hs
		aq = ns
		ac = ap
		ad = A
		ae = Z
		af = aa
		goto g
	}
	goto ee
ba:
	hv = 1
	m.StepsLeft = b - 1
	nw = Fn7043(m, cp, aG, d, aH, hv)
	a = m.M
	b = m.StepsLeft
	nx = m.G1
	if nx == hv {
		C = co
		D = aE
		E = cp
		F = aF
		G = B
		H = aG
		I = aH
		J = 7
		goto d
	}
	aI = nw
	goto bb
bc:
	if aI < 3 {
		ab = co
		aq = aE
		ac = aI
		ad = aF
		ae = aG
		af = aH
		goto g
	}
	nz = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aI + nz
	if B != 0 {
		goto ef
	}
	hw = 7
eg:
	ab = hw
	aq = aE
	ac = aI
	ad = aF
	ae = aG
	af = aH
	goto g
ef:
	hw = 6
	goto eg
be:
	if a0 <= 2 {
		goto eh
	}
ei:
	nD = *(*int32)(unsafe.Add(a, uint32(d+104)))
	nE = *(*int32)(unsafe.Add(a, uint32(d+100)))
	cr = nE
	cs = nD
	ct = d + 108
	goto bf
eh:
	hy = 1
	nB = base.B2i32(a0 != 2)
	if a0 != 2 {
		ab = hy
		aq = nB
		ac = cq
		ad = a1
		ae = a2
		af = a3
		goto g
	}
	nC = base.B2i32(B == 0)
	if B == 0 {
		ab = hy
		aq = nC
		ac = cq
		ad = a1
		ae = a2
		af = a3
		goto g
	}
	goto ei
bg:
	m.StepsLeft = b - 1
	nG = Fn7043(m, cr, cs, d, ct, 0)
	a = m.M
	b = m.StepsLeft
	nH = m.G1
	if nH == 1 {
		C = cr
		D = cs
		E = ct
		F = a1
		G = B
		H = a2
		I = a3
		J = 8
		goto d
	}
	hz = nG
	goto bh
bi:
	hA = 2
	goto bj
bk:
	hB = hz
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(d+76))) = ab
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+192))
	*(*int32)(unsafe.Add(a, uint32(d+372))) = a4
	nK = *(*int32)(unsafe.Add(a, uint32(c)+196))
	*(*int32)(unsafe.Add(a, uint32(d+376))) = nK
	hC = 0
	hD = 1
	if a4 == -1 {
		cw = a4
		aJ = hC
		cx = ac
		a6 = ad
		aK = hD
		a7 = ae
		a8 = af
		goto o
	}
	nL = *(*int32)(unsafe.Add(a, uint32(d+104)))
	nM = *(*int32)(unsafe.Add(a, uint32(d+100)))
	cu = nL - nM
	cv = cu + a4
	a5 = 2147483647
	nN = base.B2i32(uint32(cv) < uint32(a5))
	if uint32(cv) < uint32(a5) {
		goto ej
	}
	hE = a5
ek:
	if cu == -1 {
		goto el
	}
	hF = hE
em:
	if uint32(cu^-1) < uint32(a4) {
		goto en
	}
	er = hF
eo:
	*(*int32)(unsafe.Add(a, uint32(d+80))) = er
	hG = er
	hH = hC
	hI = cv
	hJ = cu
	hK = hD
	hL = nN
	goto bn
ej:
	hE = cv
	goto ek
el:
	hF = a5
	goto em
en:
	er = a5
	goto eo
bo:
	es = d + 96
	nP = *(*int32)(unsafe.Add(a, uint32(es)))
	nQ = *(*int32)(unsafe.Add(a, uint32(c)+200))
	hM = nP | nQ&2
	nR = *(*int32)(unsafe.Add(a, uint32(c)+204))
	*(*int32)(unsafe.Add(a, uint32(es))) = nR&32 | hM
	if aK != 0 {
		cD = es
		cE = aJ
		cF = hM
		cG = a6
		bf = aK
		cH = a7
		cI = a8
		goto q
	}
	R = aJ
	S = f
	s = c
	goto f
bq:
	nT = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if nT <= 0 {
		cB = et
		eB = eu
		eC = ev
		eD = ew
		hQ = ex
		eE = ey
		eF = ez
		goto bt
	}
	goto br
bs:
	base.MemoryCopy(m, d+108, c+384, int32(256))
	*(*int32)(unsafe.Add(a, uint32(d+76))) = 5
	cA = *(*int32)(unsafe.Add(a, uint32(c)+360))
	*(*int32)(unsafe.Add(a, uint32(d+372))) = cA
	nV = *(*int32)(unsafe.Add(a, uint32(c)+364))
	*(*int32)(unsafe.Add(a, uint32(d+376))) = nV
	if cA != -1 {
		goto ep
	}
eq:
	eA = d + 96
	nW = *(*int32)(unsafe.Add(a, uint32(eA)))
	nX = *(*int32)(unsafe.Add(a, uint32(c)+368))
	nY = *(*int32)(unsafe.Add(a, uint32(c)+372))
	hP = nY&32 | (nW | nX&2)
	*(*int32)(unsafe.Add(a, uint32(eA))) = hP
	cD = hP
	cE = eA
	cF = a9
	cG = ba
	bf = bb
	cH = bc
	cI = bd
	goto q
ep:
	hN = 2147483646
	if uint32(hN) <= uint32(cA) {
		goto er
	}
	hO = cA
es:
	*(*int32)(unsafe.Add(a, uint32(d+80))) = hO + 1
	goto eq
er:
	hO = hN
	goto es
bu:
	be = d + 96
	n0 = *(*int32)(unsafe.Add(a, uint32(be)))
	cC = n0 | eB&2
	*(*int32)(unsafe.Add(a, uint32(be))) = cC
	n1 = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if n1 != 0 {
		cD = cB
		cE = cC
		cF = eC
		cG = eD
		bf = be
		cH = eE
		cI = eF
		goto q
	}
	hR = cC | cB&32
	*(*int32)(unsafe.Add(a, uint32(be))) = hR
	hS = hR
	hT = cC
	hU = be
	goto bv
bw:
	eG = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if eG != 0 {
		goto et
	}
eu:
	n3 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	eH = n3
	bg = eG
	goto bx
et:
	m.StepsLeft = b - 1
	Fn9834(m, eG)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 0
	goto eu
by:
	m.StepsLeft = b - 1
	n5 = Fn7044(m, eH, d)
	a = m.M
	b = m.StepsLeft
	n6 = m.G1
	if n6 == 1 {
		C = eH
		D = bg
		E = cF
		F = cG
		G = bf
		H = cH
		I = cI
		J = 9
		goto d
	}
	cJ = n5
	goto bz
bA:
	if cJ == 0 {
		goto ev
	}
	oq = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if oq <= 0 {
		bj = bg
		goto m
	}
	or = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn9834(m, or)
	a = m.M
	b = m.StepsLeft
	bj = bg
m:
	ie = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if ie == 0 {
		goto W
	}
	h = ie
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ig = *(*int32)(unsafe.Add(a, uint32(h)))
	if 2 <= uint32(ig-8) {
		goto ex
	}
	ot = *(*int32)(unsafe.Add(a, uint32(h+4)))
	m.StepsLeft = b - 1
	Fn7127(m, ot)
	a = m.M
	b = m.StepsLeft
	ih = *(*int32)(unsafe.Add(a, uint32(h+8)))
	m.StepsLeft = b - 1
	Fn9834(m, h)
	a = m.M
	b = m.StepsLeft
	if ih != 0 {
		h = ih
		goto ew
	}
W:
	ii = d
	ij = bj
	ik = f
	il = cJ
	im = c
	goto bB
ev:
	n8 = 1
	aL = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if 536870910 < uint32(aL) {
		goto ey
	}
	eI = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if uint32(aL) < uint32(eI) {
		goto ez
	}
	hV = 1
	if uint32(eI) <= uint32(hV) {
		goto eA
	}
	hW = eI
eB:
	hX = hW
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = hX << 1
	if uint32(cK) <= uint32(aL) {
		hX = cK
		goto eC
	}
	oa = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	eJ = Fn9836(m, oa, cK)
	a = m.M
	b = m.StepsLeft
	if eJ == 0 {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eJ
	*(*int32)(unsafe.Add(a, uint32(d+8))) = cK
	ob = *(*int32)(unsafe.Add(a, uint32(d+4)))
	hY = eJ
	hZ = ob
eE:
	*(*uint8)(unsafe.Add(a, uint32(hZ+hY))) = uint8(n8)
	h0 = d + 4
	oc = *(*int32)(unsafe.Add(a, uint32(h0)))
	if uint32(oc) <= uint32(aL) {
		goto eF
	}
eG:
	bh = 0
X:
	if bh != 0 {
		R = bh
		S = f
		s = c
		goto f
	}
	od = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if 0 < od {
		goto eH
	}
	cN = bh
eI:
	on = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if on == 0 {
		goto eJ
	}
eK:
	*(*int32)(unsafe.Add(a, uint32(d+44))) = 2
	bj = cN
	goto m
ey:
	bh = -226
	goto X
ez:
	n9 = *(*int32)(unsafe.Add(a, uint32(d)))
	hY = n9
	hZ = aL
	goto eE
eA:
	hW = hV
	goto eB
eD:
	bh = -5
	goto X
eF:
	*(*int32)(unsafe.Add(a, uint32(h0))) = aL + 1
	goto eG
eH:
	h1 = 0
	oe = *(*int32)(unsafe.Add(a, uint32(c)))
	if h1 < oe {
		goto eL
	}
eM:
	eO = 0
Y:
	cM = eO
eN:
	om = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn9834(m, om)
	a = m.M
	b = m.StepsLeft
	if cM != 0 {
		aM = cM
		T = f
		t = c
		goto h
	}
	cN = cM
	goto eI
eL:
	eK = h1
eO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	of = *(*int32)(unsafe.Add(a, uint32(c+8)))
	h2 = of + eK<<3
	h3 = *(*int32)(unsafe.Add(a, uint32(h2+4)))
	og = int32(*(*uint8)(unsafe.Add(a, uint32(h3+5))))
	if og&2 == 0 {
		cM = -11
		goto eN
	}
	h4 = -5
	h5 = *(*int32)(unsafe.Add(a, uint32(h2)))
	bi = h5 + 4
	if bi < 0 {
		eO = h4
		goto Y
	}
	oh = *(*int32)(unsafe.Add(a, uint32(h3+20)))
	h6 = d + 8
	eL = *(*int32)(unsafe.Add(a, uint32(h6)))
	if uint32(bi) <= uint32(eL) {
		goto eP
	}
	h7 = 1
	if uint32(eL) <= uint32(h7) {
		goto eQ
	}
	h8 = eL
eR:
	h9 = h8
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = h9 << 1
	if uint32(cL) < uint32(bi) {
		h9 = cL
		goto eS
	}
	oj = *(*int32)(unsafe.Add(a, uint32(d)))
	ia = 2147483647
	if uint32(ia) <= uint32(cL) {
		goto eT
	}
	eM = cL
eU:
	m.StepsLeft = b - 1
	eN = Fn9836(m, oj, eM)
	a = m.M
	b = m.StepsLeft
	if eN == 0 {
		eO = h4
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eN
	*(*int32)(unsafe.Add(a, uint32(h6))) = eM
	ib = eN
eV:
	*(*int32)(unsafe.Add(a, uint32(ib+h5))) = oh
	ic = d + 4
	ok = *(*int32)(unsafe.Add(a, uint32(ic)))
	if uint32(ok) < uint32(bi) {
		goto eW
	}
eX:
	id = eK + 1
	ol = *(*int32)(unsafe.Add(a, uint32(c)))
	if id < ol {
		eK = id
		goto eO
	}
	goto eM
eP:
	oi = *(*int32)(unsafe.Add(a, uint32(d)))
	ib = oi
	goto eV
eQ:
	h8 = h7
	goto eR
eT:
	eM = ia
	goto eU
eW:
	*(*int32)(unsafe.Add(a, uint32(ic))) = bi
	goto eX
eY:
	op = *(*int32)(unsafe.Add(a, uint32(d+36)))
	if op != 0 {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(d+44))) = 0
	bj = cN
	goto m
eJ:
	oo = *(*int32)(unsafe.Add(a, uint32(d+40)))
	if oo == 0 {
		goto eY
	}
	goto eK
eZ:
	*(*int32)(unsafe.Add(a, uint32(d+44))) = 1
	bj = cN
	goto m
b:
	m.StepsLeft = b - 1
	Fn9834(m, h)
	a = m.M
	b = m.StepsLeft
	goto W
e0:
	oy = *(*int32)(unsafe.Add(a, uint32(h+8)))
	m.StepsLeft = b - 1
	Fn7127(m, oy)
	a = m.M
	b = m.StepsLeft
	goto b
e1:
	ox = *(*int32)(unsafe.Add(a, uint32(h+36)))
	m.StepsLeft = b - 1
	Fn9834(m, ox)
	a = m.M
	b = m.StepsLeft
	goto b
e2:
	ow = *(*int32)(unsafe.Add(a, uint32(h+24)))
	m.StepsLeft = b - 1
	Fn7127(m, ow)
	a = m.M
	b = m.StepsLeft
	goto b
e3:
	ov = *(*int32)(unsafe.Add(a, uint32(h+8)))
	m.StepsLeft = b - 1
	Fn7127(m, ov)
	a = m.M
	b = m.StepsLeft
	goto b
e4:
	eQ = *(*int32)(unsafe.Add(a, uint32(h+40)))
	if eQ == 0 {
		goto b
	}
	ou = *(*int32)(unsafe.Add(a, uint32(eQ)))
	m.StepsLeft = b - 1
	Fn9834(m, ou)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9834(m, eQ)
	a = m.M
	b = m.StepsLeft
	goto b
ex:
	switch ig {
	case 0:
	case 1:
		goto e4
	default:
		goto b
	case 4:
		goto e1
	case 5:
		goto e3
	case 6:
		goto e2
	case 7:
		goto e0
	}
	os = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if os == 0 {
		goto b
	}
	eP = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if eP == 0 {
		goto b
	}
	if eP == h+20 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn9834(m, eP)
	a = m.M
	b = m.StepsLeft
	goto b
bD:
	ag = in
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ir = ag + 4
	eS = *(*int32)(unsafe.Add(a, uint32(ir)))
	if eS == 0 {
		goto e6
	}
	it = ag + 8
	oB = *(*int32)(unsafe.Add(a, uint32(it)))
	if uint32(oB) <= uint32(eS) {
		goto Z
	}
	oC = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.StepsLeft = b - 1
	iu = Fn9836(m, oC, eS)
	a = m.M
	b = m.StepsLeft
	if iu == 0 {
		goto Z
	}
	oD = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(it))) = oD
	iv = iu
e7:
	*(*int32)(unsafe.Add(a, uint32(ag))) = iv
Z:
	iw = *(*int32)(unsafe.Add(a, uint32(ag+392)))
	if iw != 0 {
		ag = iw
		goto e5
	}
	iB = iq
	iC = eR
	goto bI
e6:
	oA = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.StepsLeft = b - 1
	Fn9834(m, oA)
	a = m.M
	b = m.StepsLeft
	is = 0
	*(*int32)(unsafe.Add(a, uint32(ag+8))) = is
	iv = is
	goto e7
bE:
	oF = *(*int32)(unsafe.Add(a, uint32(s)+68))
	if oF <= 0 {
		aM = R
		T = S
		t = s
		goto h
	}
	oG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	m.StepsLeft = b - 1
	Fn9834(m, oG)
	a = m.M
	b = m.StepsLeft
	goto bF
bG:
	if T == 0 {
		goto aa
	}
	ix = *(*int32)(unsafe.Add(a, uint32(t)+52))
	if ix == 0 {
		goto aa
	}
	oI = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*int32)(unsafe.Add(a, uint32(T))) = oI
	*(*int32)(unsafe.Add(a, uint32(T+4))) = ix
	oJ = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(T+8))) = oJ
aa:
	iy = *(*int32)(unsafe.Add(a, uint32(t)+144))
	if iy == 0 {
		goto ab
	}
	i = iy
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 2 <= uint32(iz-8) {
		goto e9
	}
	oL = *(*int32)(unsafe.Add(a, uint32(i+4)))
	m.StepsLeft = b - 1
	Fn7127(m, oL)
	a = m.M
	b = m.StepsLeft
	iA = *(*int32)(unsafe.Add(a, uint32(i+8)))
	m.StepsLeft = b - 1
	Fn9834(m, i)
	a = m.M
	b = m.StepsLeft
	if iA != 0 {
		i = iA
		goto e8
	}
ab:
	oR = *(*int32)(unsafe.Add(a, uint32(t)+116))
	m.StepsLeft = b - 1
	Fn9834(m, oR)
	a = m.M
	b = m.StepsLeft
	goto bH
c:
	m.StepsLeft = b - 1
	Fn9834(m, i)
	a = m.M
	b = m.StepsLeft
	goto ab
fa:
	oQ = *(*int32)(unsafe.Add(a, uint32(i+8)))
	m.StepsLeft = b - 1
	Fn7127(m, oQ)
	a = m.M
	b = m.StepsLeft
	goto c
fb:
	oP = *(*int32)(unsafe.Add(a, uint32(i+36)))
	m.StepsLeft = b - 1
	Fn9834(m, oP)
	a = m.M
	b = m.StepsLeft
	goto c
fc:
	oO = *(*int32)(unsafe.Add(a, uint32(i+24)))
	m.StepsLeft = b - 1
	Fn7127(m, oO)
	a = m.M
	b = m.StepsLeft
	goto c
fd:
	oN = *(*int32)(unsafe.Add(a, uint32(i+8)))
	m.StepsLeft = b - 1
	Fn7127(m, oN)
	a = m.M
	b = m.StepsLeft
	goto c
fe:
	eU = *(*int32)(unsafe.Add(a, uint32(i+40)))
	if eU == 0 {
		goto c
	}
	oM = *(*int32)(unsafe.Add(a, uint32(eU)))
	m.StepsLeft = b - 1
	Fn9834(m, oM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9834(m, eU)
	a = m.M
	b = m.StepsLeft
	goto c
e9:
	switch iz {
	case 0:
	case 1:
		goto fe
	default:
		goto c
	case 4:
		goto fb
	case 5:
		goto fd
	case 6:
		goto fc
	case 7:
		goto fa
	}
	oK = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if oK == 0 {
		goto c
	}
	eT = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if eT == 0 {
		goto c
	}
	if eT == i+20 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn9834(m, eT)
	a = m.M
	b = m.StepsLeft
	goto c
bJ:
	m.G0 = iC + 640
	m.StepsLeft = b
	return iB
}
func Fn7171(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, nz, nA, nB, nC, nD, L, nE, nF, nG, nH, nI, nJ, nK, nL, nM int32
	var nN, nO, nP, nQ, nR, nS, nT, j, h6, aK, V, cg, h7, h8, h9, K int32
	var ia, ib, ic, id, ch, ci, cj, nU, nV, nW, nX, nY, nZ, n0, i, n1 int32
	var n2, ie, n3, n4, ig, n5, n6, n7, n8, ck, c, k, g, d, be, e int32
	var f, n9, ih, oa, ii, ob, oc, ef, od, h, oe, of, og, oh, oi, cl int32
	var D, E, F, oj, ij, ok, ol, om, on, oo, ik, op, oq, cm, il, or int32
	var os, ot, ou, ov, ow, ox, im, oy, oz, in, bf, oA, oB, eg, io, oC int32
	var eh, ip, ei, oD, iq, oE, oF, ej, oG, oH, oI, oJ, oK, oL, oM, ir int32
	var oN, oO, oP, is, it, oQ, ek, oR, cn, ar, oS, iu, oT, oU, iv, oV int32
	var oW, co, bg, oX, iw, oY, ix, oZ, o0, o1, o2, o3, o4, o5, aa, o6 int32
	var o7, o8, o9, pa, pb, pc, as, pd, el, pe, pf, iy, iz, iA, em, pg int32
	var iB, ph, pi, bh, pj, cp, pk, pl, iC, pm, en, pn, aL, po, pp, pq int32
	var iD, pr, ps, cq, pt, pu, pv, eo, pw, px, py, pz, ep, pA, pB, pC int32
	var aM, aN, pD, pE, pF, pG, pH, iE, pI, pJ, pK, pL, pM, iF, pN, ah int32
	var pO, pP, bi, pQ, at, pR, iG, pS, pT, pU, pV, pW, pX, pY, ab, pZ int32
	var p0, p1, p2, p3, p4, p5, au, p6, eq, p7, p8, iH, iI, iJ, er, p9 int32
	var iK, qa, qb, bj, qc, cr, qd, qe, iL, qf, es, qg, aO, qh, qi, qj int32
	var iM, qk, ql, cs, qm, qn, qo, et, qp, qq, qr, qs, eu, qt, qu, qv int32
	var aP, aQ, qw, qx, qy, qz, qA, iN, qB, qC, qD, qE, qF, iO, qG, av int32
	var qH, iP, bk, qI, iQ, qJ, iR, qK, qL, qM, qN, qO, iS, qP, qQ, ct int32
	var iT, qR, qS, qT, qU, qV, qW, qX, iU, qY, qZ, ev, q0, iV, iW, q1 int32
	var q2, iX, q3, q4, q5, q6, q7, q8, q9, iY, ra, rb, rc, iZ, rd, ae int32
	var re, i0, i1, rf, rg, i2, i3, cu, aR, ew, aw, rh, ex, i4, ey, i5 int32
	var i6, ez, eA, ri, bl, rj, rk, rl, rm, rn, bm, ro, rp, rq, rr, rs int32
	var bn, aS, i7, i8, eB, rt, ru, rv, rw, rx, ry, rz, cv, rA, rB, i9 int32
	var rC, rD, eC, ai, rE, cw, rF, ja, rG, rH, cx, rI, rJ, cy, rK, rL int32
	var jb, rM, eD, rN, rO, rP, eE, eF, eG, rQ, jc, rR, rS, rT, eH, eI int32
	var eJ, eK, eL, rU, rV, rW, rX, rY, rZ, bo, r0, r1, r2, r3, cz, cA int32
	var r4, jd, cB, je, cC, aT, bp, bq, r5, r6, r7, eM, r8, eN, br, cD int32
	var eO, r9, sa, sb, eP, sc, aU, cE, bs, cF, bt, sd, jf, se, sf, sg int32
	var sh, si, jg, sj, sk, cG, jh, sl, sm, sn, so, sp, sq, sr, ji, ss int32
	var st, eQ, su, jj, jk, sv, sw, jl, sx, sy, sz, sA, sB, sC, sD, jm int32
	var sE, sF, sG, jn, sH, bu, sI, cH, sJ, jo, ax, bv, jp, jq, aV, sK int32
	var jr, sL, sM, js, jt, aW, cI, af, sN, ju, sO, jv, sP, cJ, sQ, eR int32
	var jw, eS, jx, jy, eT, eU, sR, bw, sS, sT, sU, sV, sW, bx, sX, sY int32
	var sZ, s0, s1, by, aX, jz, jA, eV, s2, s3, s4, s5, s6, s7, s8, cK int32
	var s9, ta, jB, tb, tc, eW, aj, td, cL, te, jC, tf, tg, cM, th, ti int32
	var cN, tj, tk, jD, tl, eX, tm, tn, to, eY, eZ, e0, tp, jE, tq, tr int32
	var ts, e1, e2, e3, e4, e5, tt, tu, tv, tw, tx, ty, bz, tz, tA, tB int32
	var tC, cO, bA, tD, e6, jF, aY, aZ, tE, jG, tF, tG, tH, tI, tJ, jH int32
	var tK, tL, cP, jI, tM, tN, tO, tP, tQ, tR, tS, jJ, tT, tU, e7, tV int32
	var jK, jL, tW, tX, jM, tY, tZ, t0, t1, t2, t3, t4, jN, t5, t6, t7 int32
	var jO, t8, a0, t9, jP, jQ, jR, jS, e8, e9, fa, fb, fc, ua, fd, ub int32
	var uc, ud, ue, uf, fe, ug, uh, ui, bB, cQ, jT, uj, uk, ul, um, un int32
	var uo, up, cR, uq, ur, ff, cS, us, jU, ut, uu, cT, uv, uw, cU, ux int32
	var uy, jV, uz, fg, uA, jW, uB, uC, fh, fi, fj, fk, uD, uE, uF, uG int32
	var uH, uI, fl, uJ, uK, uL, uM, uN, ay, cV, bC, cW, fm, uO, fn, fo int32
	var jX, uP, jY, uQ, jZ, j0, uR, j1, a1, cX, bD, uS, j2, uT, j3, fp int32
	var cY, uU, uV, cZ, j4, uW, j5, uX, fq, uY, j6, j7, uZ, u0, u1, u2 int32
	var u3, fr, u4, u5, u6, c0, fs, j8, u7, u8, u9, va, vb, vc, vd, j9 int32
	var ve, vf, ft, vg, ka, kb, vh, vi, kc, vj, vk, vl, vm, vn, vo, vp int32
	var fu, vq, vr, vs, kd, vt, c1, vu, vv, vw, ke, vx, kf, kg, c2, bE int32
	var W, ak, N, vy, vz, vA, fv, vB, bF, vC, kh, ki, vD, vE, kj, fw int32
	var a2, vF, vG, vH, ag, vI, kk, kl, vJ, vK, fx, vL, fy, vM, km, kn int32
	var ko, c3, c4, az, vN, bG, vO, kp, kq, vP, vQ, kr, fz, a3, vR, vS int32
	var vT, al, vU, ks, kt, vV, vW, fA, vX, fB, ku, kv, kw, c5, c6, aA int32
	var vY, bH, vZ, kx, ky, v0, v1, kz, fC, a4, v2, v3, v4, am, v5, kA int32
	var kB, v6, v7, fD, v8, fE, kC, kD, kE, fF, c7, c8, v9, kF, kG, kH int32
	var kI, kJ, kK, kL, wa, kM, kN, kO, kP, c9, da, db, dc, dd, de, wb int32
	var wc, wd, kQ, we, kR, wf, wg, wh, wi, kS, kT, fG, J, G, fH, O int32
	var P, Q, wj, kU, fI, bI, wk, kV, kW, wl, wm, fJ, wn, bJ, wo, kX int32
	var wp, fK, wq, wr, ws, wt, wu, kY, wv, ww, fL, kZ, wx, fM, wy, wz int32
	var wA, wB, wC, wD, wE, wF, k0, wG, wH, fN, wI, k1, wJ, wK, fO, wL int32
	var wM, wN, wO, wP, wQ, k2, wR, wS, wT, k3, wU, fP, wV, k4, wW, wX int32
	var k5, X, wY, df, dg, bK, R, S, T, wZ, dh, w0, w1, w2, w3, w4 int32
	var aB, w5, w6, w7, w8, w9, xa, xb, an, fQ, fR, fS, fT, bL, k6, xc int32
	var xd, xe, xf, xg, xh, xi, fU, xj, a5, xk, xl, k7, k8, di, dj, k9 int32
	var xm, fV, la, xn, lb, xo, xp, xq, lc, xr, ld, xs, le, xt, lf, lg int32
	var xu, dk, dl, xv, lh, xw, xx, li, lj, lk, xy, xz, xA, xB, xC, xD int32
	var aC, xE, xF, xG, xH, xI, xJ, xK, xL, xM, xN, dm, xO, xP, xQ, xR int32
	var ll, fW, I, ac, xS, xT, xU, xV, xW, xX, xY, ao, xZ, x0, bM, x1 int32
	var lm, x2, ln, x3, x4, fX, x5, aD, x6, x7, dn, x8, do, x9, ya, yb int32
	var yc, yd, bN, ye, yf, yg, yh, yi, aE, bO, lo, lp, lq, yj, yk, yl int32
	var ym, yn, yo, yp, dp, yq, yr, lr, ls, bP, dq, bQ, ys, lt, yt, lu int32
	var yu, yv, dr, yw, yx, yy, ds, fY, yz, a6, yA, yB, lv, yC, fZ, yD int32
	var lw, yE, yF, yG, lx, yH, f0, yI, ly, dt, yJ, f1, f2, f3, yK, yL int32
	var yM, yN, yO, yP, bR, yQ, yR, yS, lz, lA, yT, f4, yU, du, yV, yW int32
	var a7, yX, yY, yZ, y0, y1, y2, lB, y3, y4, dv, f5, y5, y6, y7, y8 int32
	var y9, za, zb, zc, lC, lD, f6, zd, ze, lE, zf, zg, zh, zi, zj, zk int32
	var zl, lF, zm, zn, zo, lG, zp, Y, zq, lH, lI, a8, zr, zs, zt, bS int32
	var zu, zv, lJ, lK, f7, bT, bU, zw, dw, f8, f9, zx, zy, zz, lL, zA int32
	var ga, zB, lM, zC, gb, dx, zD, gc, zE, zF, zG, zH, zI, gd, zJ, zK int32
	var zL, ge, gf, gg, zM, zN, zO, zP, zQ, zR, zS, gh, zT, lN, lO, zU int32
	var zV, a9, zW, zX, zY, lP, zZ, lQ, z0, lR, lS, z1, z2, z3, z4, z5 int32
	var z6, gi, z7, z8, z9, Aa, bV, bW, bX, bY, Ab, dy, dz, bZ, dA, Ac int32
	var Ad, Ae, aF, aG, aH, aI, aJ, Af, Ag, Ah, Ai, Aj, Ak, dB, Al, Am int32
	var An, Ao, Ap, Aq, b0, lT, Ar, dC, As, At, Au, Av, Aw, gj, Ax, Ay int32
	var Az, dD, gk, lU, AA, AB, AC, AD, AE, AF, AG, lV, AH, AI, gl, AJ int32
	var lW, lX, AK, AL, lY, AM, AN, AO, AP, AQ, AR, AS, gm, AT, AU, AV int32
	var lZ, AW, ba, AX, AY, AZ, A0, A1, A2, l1, A3, A4, b1, b2, A5, A6 int32
	var A7, A8, A9, Ba, Bb, gn, Bc, l2, Bd, l3, l4, Be, Bf, gp, Bg, dE int32
	var Bh, Bi, gq, Bj, Bk, l5, Bl, l6, Bm, l7, l8, l9, Bn, Bo, Bp, Bq int32
	var Br, Bs, ma, Bt, Bu, Bv, gr, Bw, dF, Bx, By, Bz, gs, BA, Z, gt int32
	var BB, mb, BC, BD, BE, BF, BG, mc, BH, BI, dG, md, BJ, BK, BL, BM int32
	var BN, BO, BP, me, BQ, BR, mf, b3, BS, BT, gu, mg, BU, gv, mh, gw int32
	var BV, mi, BW, BX, gx, BY, BZ, B0, B1, B2, B3, B4, mj, B5, B6, B7 int32
	var mk, B8, bb, B9, ml, Ca, Cb, Cc, Cd, Ce, gy, Cf, Cg, Ch, dH, gz int32
	var mm, Ci, Cj, Ck, Cl, Cm, Cn, Co, mn, Cp, Cq, gA, Cr, mo, mp, Cs int32
	var Ct, mq, Cu, Cv, Cw, Cx, Cy, Cz, CA, gB, CB, CC, CD, mr, CE, gC int32
	var CF, dI, CG, CH, CI, dJ, CJ, CK, CL, ap, CM, dK, CN, CO, CP, CQ int32
	var CR, gD, CS, CT, CU, ad, b4, ms, CV, CW, CX, CY, CZ, C0, C1, dL int32
	var C2, bc, C3, C4, mt, mu, b5, b6, mv, C5, gE, mw, C6, mx, C7, C8 int32
	var C9, my, Da, mz, Db, Dc, dM, Dd, mA, De, Df, Dg, Dh, Di, mB, Dj int32
	var Dk, dN, mC, Dl, Dm, Dn, Do, Dp, Dq, Dr, mD, Ds, Dt, mE, b7, Du int32
	var Dv, gF, mF, Dw, gG, mG, gH, Dx, mH, Dy, Dz, gI, DA, DB, DC, DD int32
	var DE, DF, DG, mI, DH, DI, DJ, mJ, mK, DK, gJ, DL, b8, dO, dP, DM int32
	var DN, DO, gK, gL, gM, gN, DP, DQ, DR, DS, DT, DU, gO, DV, DW, DX int32
	var mL, DY, dQ, DZ, D0, mM, D1, D2, mN, D3, mO, gP, D4, dR, D5, D6 int32
	var D7, D8, D9, gQ, Ea, Eb, Ec, aq, mP, b9, Ed, Ee, Ef, Eg, Eh, Ei int32
	var Ej, gR, Ek, bd, El, Em, mQ, mR, dS, mS, dT, En, gS, mT, Eo, mU int32
	var Ep, Eq, Er, mV, Es, mW, Et, Eu, mX, dU, dV, Ev, mY, Ew, Ex, mZ int32
	var m0, m1, Ey, Ez, EA, EB, EC, ED, gT, EE, EF, EG, m2, EH, dW, EI int32
	var m3, gU, EJ, m4, EK, EL, EM, EN, EO, gV, EP, EQ, ER, gW, gX, m5 int32
	var ES, ET, EU, EV, EW, EX, EY, m6, EZ, E0, gY, E1, m7, E2, E3, E4 int32
	var E5, E6, E7, E8, gZ, E9, Fa, Fb, Fc, Fd, m8, m9, dX, dY, ca, Fe int32
	var na, nb, g0, dZ, g1, g2, cb, g3, g4, g5, g6, g7, g8, g9, ha, hb int32
	var hc, Ff, Fg, d0, d1, Fh, Fi, Fj, nc, nd, hd, d2, he, hf, cc, hg int32
	var hh, hi, hj, hk, hl, hm, hn, ho, hp, Fk, Fl, d3, d4, Fm, Fn, Fo int32
	var ne, nf, hq, d5, hr, hs, cd, ht, hu, hv, hw, hx, hy, hz, hA, hB int32
	var hC, Fp, Fq, d6, d7, Fr, Fs, Ft, ng, nh, hD, d8, hE, hF, ce, hG int32
	var hH, hI, hJ, hK, hL, hM, hN, hO, hP, Fu, Fv, d9, ea, Fw, Fx, Fy int32
	var ni, nj, hQ, eb, hR, hS, cf, hT, hU, hV, hW, hX, hY, hZ, h0, h1 int32
	var h2, Fz, FA, ec, ed, FB, FC, FD, nk, nl, nm, h3, nn, no, ee, np int32
	var nq, nr, ns, nt, nu, nv, nw, nx, ny, FE, FF, h4, h5, FG, FH, FI int32
	var l, n, o, p, q, r, s, t, u, v, w, x, y, z, A, B int32
	var C, FJ, FK, FL, FM, FN, FO, U, FP, FQ, FR int32
	_, _, _ = rR, tq, wc
	H = 0
	nz = m.G1
	if nz == 2 {
		goto aq
	}
	j = l0
	h6 = H
	aK = H
	V = H
	cg = H
	h7 = H
	h8 = H
	h9 = H
	K = H
	ia = H
	ib = H
	ic = H
	id = H
	ch = H
	ci = H
	cj = H
ar:
	nU = m.G1
	if nU == 2 {
		goto as
	}
	i = H
at:
	n1 = m.G1
	if n1 == 0 {
		goto au
	}
	ck = h6
	c = h7
	k = h8
	g = h9
	d = ia
	be = ib
	e = ic
	f = id
av:
	n9 = m.G1
	if be != 0 {
		goto aw
	}
	ih = 1
ax:
	if ih != 0 {
		goto ay
	}
	h = be
az:
	oe = m.G1
	if oe == 0 {
		goto aA
	}
	cl = ck
	D = ch
	E = ci
	F = cj
aB:
	oj = m.G1
	if base.B2i32(oj == 0)|base.B2i32(i == 1) != 0 {
		goto aC
	}
	ek = cl
aD:
	oR = m.G1
	if oR == 0 {
		goto aE
	}
	cn = ek
	ar = cg
aF:
	oS = m.G1
	if base.B2i32(oS == 0)|base.B2i32(i == 2) != 0 {
		goto aG
	}
	iv = cn
aH:
	oV = m.G1
	if oV == 0 {
		goto aI
	}
	co = iv
	bg = aK
aJ:
	oX = m.G1
	if bg != 0 {
		goto aK
	}
	iw = 1
aL:
	if iw == 0 {
		aU = co
		cE = bg
		bs = V
		cF = ar
		bt = K
		goto w
	}
	oY = m.G1
	if base.B2i32(oY == 0)|base.B2i32(i == 3) != 0 {
		goto aM
	}
	ah = bg
aN:
	pO = m.G1
	if pO == 0 {
		goto aO
	}
	bi = co
aP:
	pQ = m.G1
	if pQ == 0 {
		goto aQ
	}
	at = ar
aR:
	pR = m.G1
	if base.B2i32(pR == 0)|base.B2i32(i == 4) != 0 {
		goto aS
	}
	av = ah
aT:
	qH = m.G1
	if qH == 0 {
		goto aU
	}
	bk = bi
aV:
	qI = m.G1
	if bk != 0 {
		goto aW
	}
	iQ = 1
aX:
	if iQ == 0 {
		cC = bk
		aT = av
		bp = V
		bq = at
		goto x
	}
	qJ = m.G1
	if base.B2i32(qJ == 0)|base.B2i32(i == 5) != 0 {
		goto aY
	}
	ae = bk
aZ:
	re = m.G1
	if re == 0 {
		goto a0
	}
	cu = ae
	aR = av
	ew = V
	aw = at
a1:
	rh = m.G1
	if rh == 0 {
		goto a2
	}
	ez = cu
	eA = ew
a3:
	ri = m.G1
	if base.B2i32(ri == 0)|base.B2i32(i == 6) != 0 {
		goto a4
	}
a5:
	cz = ez
	cA = eA
f:
	r4 = m.G1
	if r4 == 0 {
		goto a6
	}
	cC = cz
	aT = aR
	bp = cA
	bq = aw
x:
	r5 = m.G1
	if base.B2i32(r5 == 0)|base.B2i32(i == 7) != 0 {
		goto a7
	}
	eM = cC
a8:
	r8 = m.G1
	if r8 == 0 {
		c2 = eM
		bE = bp
		W = bq
		ak = K
		N = base.B2i32(aT == 2)
		goto y
	}
	eN = eM
	br = aT
	cD = bp
	eO = bq
a9:
	r9 = m.G1
	if base.B2i32(r9 == 0)|base.B2i32(i == 8) != 0 {
		goto ba
	}
	eP = eN
bb:
	sc = m.G1
	if sc == 0 {
		goto bc
	}
	aU = eP
	cE = br
	bs = cD
	cF = eO
	bt = K
w:
	sd = m.G1
	if base.B2i32(sd == 0)|base.B2i32(i == 9) != 0 {
		goto bd
	}
	bu = cE
be:
	sI = m.G1
	if sI == 0 {
		goto bf
	}
	cH = cF
bg:
	sJ = m.G1
	if sJ == 0 {
		goto bh
	}
	jo = aU
bi:
	ax = jo
	bv = bu
	jp = bs
	jq = cH
	aV = bt
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sK = m.G1
	if sK == 0 {
		goto bk
	}
	aW = bv
	cI = jp
	af = jq
bl:
	sN = m.G1
	if sN == 0 {
		goto bm
	}
	cJ = cI
bn:
	sQ = m.G1
	if sQ == 0 {
		goto bo
	}
	eT = cJ
	eU = aV
bp:
	sR = m.G1
	if base.B2i32(sR == 0)|base.B2i32(i == 10) != 0 {
		goto bq
	}
br:
	cO = eT
	bA = eU
g:
	tD = m.G1
	if tD == 0 {
		goto bs
	}
	jF = cO
bt:
	aY = jF
	aZ = bA
h:
	tE = m.G1
	if base.B2i32(tE == 0)|base.B2i32(i == 11) != 0 {
		goto bu
	}
	a0 = aW
bv:
	t9 = m.G1
	if t9 == 0 {
		goto bw
	}
	jR = ax
	jS = af
bx:
	e8 = jR
	e9 = a0
	fa = aY
	fb = jS
	fc = aZ
by:
	ua = m.G1
	if base.B2i32(ua == 0)|base.B2i32(i == 12) != 0 {
		goto bz
	}
bA:
	uN = m.G1
	if uN == 0 {
		goto bB
	}
	ay = e8
	cV = e9
	bC = fa
	cW = fb
	fm = fc
z:
	uO = m.G1
	if uO == 0 {
		goto bC
	}
	a1 = cV
	cX = cW
	bD = fm
bD:
	uS = m.G1
	if uS == 0 {
		goto bE
	}
	fp = bC
	cY = cX
bF:
	uU = m.G1
	if base.B2i32(uU == 0)|base.B2i32(i == 13) != 0 {
		goto bG
	}
bH:
	cZ = fp
	j4 = cY
bI:
	uW = m.G1
	if uW == 0 {
		goto bJ
	}
	fq = j4
bK:
	uY = m.G1
	if base.B2i32(uY == 0)|base.B2i32(i == 14) != 0 {
		goto bL
	}
	c1 = fq
bM:
	vu = m.G1
	if base.B2i32(vu == 0)|base.B2i32(i == 15) != 0 {
		goto bN
	}
	ke = c1
bO:
	vx = m.G1
	if vx != 0 {
		goto bP
	}
	kf = ay
	kg = 0
bQ:
	c2 = ay
	bE = cZ
	W = kf
	ak = bD
	N = kg
y:
	vy = m.G1
	if base.B2i32(vy == 0)|base.B2i32(i == 16) != 0 {
		goto bR
	}
	fv = c2
bS:
	vB = m.G1
	if vB == 0 {
		goto bT
	}
	fw = fv
	a2 = bE
bU:
	vF = m.G1
	if base.B2i32(vF == 0)|base.B2i32(i == 17) != 0 {
		goto bV
	}
	ag = fw
bW:
	vI = m.G1
	if vI == 0 {
		goto bX
	}
	kn = a2
	ko = ak
bY:
	c3 = ag
	c4 = kn
	az = ko
A:
	vN = m.G1
	if vN == 0 {
		goto bZ
	}
	fz = c3
	a3 = c4
b0:
	vR = m.G1
	if base.B2i32(vR == 0)|base.B2i32(i == 18) != 0 {
		goto b1
	}
	al = fz
b2:
	vU = m.G1
	if vU == 0 {
		goto b3
	}
	kv = a3
	kw = az
b4:
	c5 = al
	c6 = kv
	aA = kw
B:
	vY = m.G1
	if vY == 0 {
		goto b5
	}
	fC = c5
	a4 = c6
b6:
	v2 = m.G1
	if base.B2i32(v2 == 0)|base.B2i32(i == 19) != 0 {
		goto b7
	}
	am = fC
b8:
	v5 = m.G1
	if v5 == 0 {
		goto b9
	}
	kD = a4
	kE = aA
ca:
	fF = am
	c7 = kD
	c8 = kE
C:
	v9 = m.G1
	if v9 == 0 {
		goto cb
	}
	kG = fF
cc:
	kH = kG
	kI = N
	kJ = c7
	kK = W
	kL = c8
cd:
	wa = m.G1
	if wa == 0 {
		goto ce
	}
	kO = kH
	kP = k
cf:
	c9 = kO
	da = kI
	db = kJ
	dc = kK
	dd = kP
	de = kL
D:
	wb = m.G1
	if wb == 0 {
		goto cg
	}
ch:
	wh = m.G1
	if base.B2i32(wh == 0)|base.B2i32(i == 20) != 0 {
		goto ci
	}
cj:
	kS = c9
	kT = da
	fG = db
	J = dc
	G = dd
	fH = de
	O = D
	P = E
	Q = F
ck:
	wj = m.G1
	if wj == 0 {
		goto cl
	}
	fI = kS
	bI = kT
cm:
	wk = m.G1
	if wk == 0 {
		goto cn
	}
	bJ = fI
co:
	wo = m.G1
	if bJ != 0 {
		goto cp
	}
	kX = 1
cq:
	if kX != 0 {
		goto cr
	}
	k4 = bJ
cs:
	wW = m.G1
	if wW == 0 {
		goto ct
	}
	k5 = k4
cu:
	X = k5
E:
	wY = m.G1
	if wY == 0 {
		goto cv
	}
	bK = bI
	R = fG
	S = g
	T = fH
cw:
	wZ = m.G1
	if base.B2i32(wZ == 0)|base.B2i32(i == 22) != 0 {
		goto cx
	}
cy:
	xI = m.G1
	if base.B2i32(xI == 0)|base.B2i32(i == 23) != 0 {
		goto cz
	}
cA:
	Ap = m.G1
	Aq = m.G1
	if Aq != 0 {
		goto cB
	}
	b0 = base.B2i32(G != 2)
cC:
	if b0 != 0 {
		goto cD
	}
	lT = 1
cE:
	if lT != 0 {
		goto cF
	}
	Z = j
	gt = b0
cG:
	BB = m.G1
	if base.B2i32(BB == 0)|base.B2i32(i == 27) != 0 {
		goto cH
	}
	bb = gt
cI:
	B9 = m.G1
	if base.B2i32(B9 == 0)|base.B2i32(i == 28) != 0 {
		goto cJ
	}
	gC = X
cK:
	CF = m.G1
	if CF == 0 {
		goto cL
	}
	dI = gC
cM:
	CG = m.G1
	if base.B2i32(CG == 0)|base.B2i32(i == 29) != 0 {
		goto cN
	}
	dJ = dI
cO:
	CJ = m.G1
	if base.B2i32(CJ == 0)|base.B2i32(i == 30) != 0 {
		goto cP
	}
	ap = bb
cQ:
	CM = m.G1
	if base.B2i32(CM == 0)|base.B2i32(i == 31) != 0 {
		goto cR
	}
	dQ = dJ
cS:
	DZ = m.G1
	if DZ == 0 {
		goto cT
	}
cU:
	D0 = m.G1
	if base.B2i32(D0 == 0)|base.B2i32(i == 32) != 0 {
		goto cV
	}
	mN = dQ
cW:
	D3 = m.G1
	if D3 == 0 {
		goto cX
	}
	gP = mN
cY:
	D4 = m.G1
	if base.B2i32(D4 == 0)|base.B2i32(i == 33) != 0 {
		goto cZ
	}
	dW = gP
c0:
	EI = m.G1
	if EI == 0 {
		goto c1
	}
	gU = dW
c2:
	EJ = m.G1
	if base.B2i32(EJ == 0)|base.B2i32(i == 34) != 0 {
		goto c3
	}
c4:
	Fd = m.G1
	if Fd == 0 {
		goto c5
	}
	m9 = Z
c6:
	dX = m9
	dY = gU
	ca = ap
i:
	Fe = m.G1
	if Fe == 0 {
		goto c7
	}
	na = dX
	nb = dY
	g0 = ca
	dZ = R
	g1 = J
	g2 = i
	cb = c
	g3 = G
	g4 = S
	g5 = T
	g6 = d
	g7 = h
	g8 = e
	g9 = f
	ha = O
	hb = P
	hc = Q
c8:
	Ff = m.G1
	if Ff == 0 {
		goto c9
	}
	d0 = na
	d1 = nb
da:
	Fh = m.G1
	if base.B2i32(Fh == 0)|base.B2i32(g2 == 35) != 0 {
		goto db
	}
dc:
	Fj = m.G1
	if Fj == 0 {
		goto dd
	}
	nc = d0
	nd = d1
	hd = g0
	d2 = dZ
	he = g1
	hf = g2
	cc = cb
	hg = g3
	hh = g4
	hi = g5
	hj = g6
	hk = g7
	hl = g8
	hm = g9
	hn = ha
	ho = hb
	hp = hc
de:
	Fk = m.G1
	if Fk == 0 {
		goto df
	}
	d3 = nc
	d4 = nd
dg:
	Fm = m.G1
	if base.B2i32(Fm == 0)|base.B2i32(hf == 36) != 0 {
		goto dh
	}
di:
	Fo = m.G1
	if Fo == 0 {
		goto dj
	}
	ne = d3
	nf = d4
	hq = hd
	d5 = d2
	hr = he
	hs = hf
	cd = cc
	ht = hg
	hu = hh
	hv = hi
	hw = hj
	hx = hk
	hy = hl
	hz = hm
	hA = hn
	hB = ho
	hC = hp
dk:
	Fp = m.G1
	if Fp == 0 {
		goto dl
	}
	d6 = ne
	d7 = nf
dm:
	Fr = m.G1
	if base.B2i32(Fr == 0)|base.B2i32(hs == 37) != 0 {
		goto dn
	}
do:
	Ft = m.G1
	if Ft == 0 {
		goto dp
	}
	ng = d6
	nh = d7
	hD = hq
	d8 = d5
	hE = hr
	hF = hs
	ce = cd
	hG = ht
	hH = hu
	hI = hv
	hJ = hw
	hK = hx
	hL = hy
	hM = hz
	hN = hA
	hO = hB
	hP = hC
dq:
	Fu = m.G1
	if Fu == 0 {
		goto dr
	}
	d9 = ng
	ea = nh
ds:
	Fw = m.G1
	if base.B2i32(Fw == 0)|base.B2i32(hF == 38) != 0 {
		goto dt
	}
du:
	Fy = m.G1
	if Fy == 0 {
		goto dv
	}
	ni = d9
	nj = ea
	hQ = hD
	eb = d8
	hR = hE
	hS = hF
	cf = ce
	hT = hG
	hU = hH
	hV = hI
	hW = hJ
	hX = hK
	hY = hL
	hZ = hM
	h0 = hN
	h1 = hO
	h2 = hP
dw:
	Fz = m.G1
	if Fz == 0 {
		goto dx
	}
	ec = ni
	ed = nj
dy:
	FB = m.G1
	if base.B2i32(FB == 0)|base.B2i32(hS == 39) != 0 {
		goto dz
	}
dA:
	FD = m.G1
	if FD == 0 {
		goto dB
	}
	nk = ec
	nl = ed
	nm = hQ
	h3 = eb
	nn = hR
	no = hS
	ee = cf
	np = hT
	nq = hU
	nr = hV
	ns = hW
	nt = hX
	nu = hY
	nv = hZ
	nw = h0
	nx = h1
	ny = h2
dC:
	FE = m.G1
	if FE == 0 {
		goto dD
	}
	h4 = nk
	h5 = nl
dE:
	FG = m.G1
	if base.B2i32(FG == 0)|base.B2i32(no == 40) != 0 {
		goto dF
	}
dG:
	FI = m.G1
	if FI == 0 {
		goto dH
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	nA = m.G2
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = nC + -64
	nD = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(nD)))
	nE = *(*int32)(unsafe.Add(a, uint32(L)))
	nF = *(*int32)(unsafe.Add(a, uint32(L)+8))
	nG = *(*int32)(unsafe.Add(a, uint32(L)+12))
	nH = *(*int32)(unsafe.Add(a, uint32(L)+16))
	nI = *(*int32)(unsafe.Add(a, uint32(L)+20))
	nJ = *(*int32)(unsafe.Add(a, uint32(L)+24))
	nK = *(*int32)(unsafe.Add(a, uint32(L)+28))
	nL = *(*int32)(unsafe.Add(a, uint32(L)+32))
	nM = *(*int32)(unsafe.Add(a, uint32(L)+36))
	nN = *(*int32)(unsafe.Add(a, uint32(L)+40))
	nO = *(*int32)(unsafe.Add(a, uint32(L)+44))
	nP = *(*int32)(unsafe.Add(a, uint32(L)+48))
	nQ = *(*int32)(unsafe.Add(a, uint32(L)+52))
	nR = *(*int32)(unsafe.Add(a, uint32(L)+56))
	nS = *(*int32)(unsafe.Add(a, uint32(L)+60))
	nT = *(*int32)(unsafe.Add(a, uint32(L)+4))
	j = nE
	h6 = nT
	aK = nF
	V = nG
	cg = nH
	h7 = nI
	h8 = nJ
	h9 = nK
	K = nL
	ia = nM
	ib = nN
	ic = nO
	id = nP
	ch = nQ
	ci = nR
	cj = nS
	goto ar
a:
	FJ = m.G2
	FK = *(*int32)(unsafe.Add(a, uint32(FJ)))
	*(*int32)(unsafe.Add(a, uint32(FK))) = C
	FL = m.G2
	FM = m.G2
	FN = *(*int32)(unsafe.Add(a, uint32(FM)))
	*(*int32)(unsafe.Add(a, uint32(FL))) = FN + 4
	FO = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(FO)))
	*(*int32)(unsafe.Add(a, uint32(U))) = l
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(U)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(U)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(U)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(U)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(U)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(U)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(U)+48)) = y
	*(*int32)(unsafe.Add(a, uint32(U)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(U)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(U)+60)) = B
	FP = m.G2
	FQ = m.G2
	FR = *(*int32)(unsafe.Add(a, uint32(FQ)))
	*(*int32)(unsafe.Add(a, uint32(FP))) = FR - -64
	m.StepsLeft = b
	return 0
as:
	nV = m.G2
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = nX - 4
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	i = n0
	goto at
au:
	n2 = m.G0
	ie = n2 - 144
	m.G0 = ie
	n3 = *(*int32)(unsafe.Add(a, uint32(j+16)))
	n4 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	ig = j + 4
	n5 = *(*int32)(unsafe.Add(a, uint32(ig)))
	n6 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	n7 = *(*int32)(unsafe.Add(a, _consts[84]))
	n8 = *(*int32)(unsafe.Add(a, uint32(j)))
	ck = ig
	c = ie
	k = n3
	g = n4
	d = n8
	be = n7
	e = n5
	f = n6
	goto av
aw:
	ih = n9
	goto ax
ay:
	oa = m.G1
	ii = 0
	if base.B2i32(oa == ii)|base.B2i32(i == ii) != 0 {
		goto dI
	}
	ef = be
dJ:
	od = m.G1
	if od == 0 {
		goto dK
	}
dL:
	h = ef
	goto az
dI:
	m.StepsLeft = b - 1
	ob = Fn7908(m, 16860839, 12)
	a = m.M
	b = m.StepsLeft
	oc = m.G1
	if oc == 1 {
		l = j
		n = ck
		o = aK
		p = V
		q = cg
		r = c
		s = k
		t = g
		u = K
		v = d
		w = be
		x = e
		y = f
		z = ch
		A = ci
		B = cj
		C = 0
		goto a
	}
	ef = ob
	goto dJ
dK:
	*(*int32)(unsafe.Add(a, _consts[84])) = ef
	goto dL
aA:
	if f != 0 {
		of = *(*int32)(unsafe.Add(a, uint32(g+28)))
		og = *(*int32)(unsafe.Add(a, uint32(g+20)))
		oh = *(*int32)(unsafe.Add(a, uint32(g+12)))
		oi = *(*int32)(unsafe.Add(a, _consts[85]))
		cl = oi
		D = of
		E = og
		F = oh
		goto aB
	}
	kS = ck
	kT = aK
	fG = V
	J = 1
	G = k
	fH = K
	O = ch
	P = ci
	Q = cj
	goto ck
aC:
	ij = 0
	ok = m.G1
	if ok == 2 {
		goto dM
	}
	cm = cl
	il = ij
dN:
	or = m.G1
	if or == 2 {
		goto dO
	}
	im = ij
dP:
	oy = m.G1
	if oy == 0 {
		goto dQ
	}
	bf = il
dR:
	oA = m.G1
	if oA == 0 {
		goto dS
	}
	ei = cm
dT:
	oD = m.G1
	iq = 0
	if base.B2i32(oD == iq)|base.B2i32(im == iq) != 0 {
		goto dU
	}
dV:
	oF = m.G1
	if oF == 0 {
		goto dW
	}
	ej = ei
F:
	oG = m.G1
	if oG == 0 {
		goto dX
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	it = 1
	oQ = m.G1
	if oQ == it {
		l = j
		n = cl
		o = aK
		p = V
		q = cg
		r = c
		s = k
		t = g
		u = K
		v = d
		w = h
		x = e
		y = f
		z = D
		A = E
		B = F
		C = it
		goto a
	}
	ek = is
	goto aD
dM:
	ol = m.G2
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = on - 8
	oo = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(oo)))
	op = *(*int32)(unsafe.Add(a, uint32(ik)))
	oq = *(*int32)(unsafe.Add(a, uint32(ik)+4))
	cm = op
	il = oq
	goto dN
dY:
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = 0
	oJ = m.G2
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = oL + 4
	oM = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = ei
	*(*int32)(unsafe.Add(a, uint32(ir)+4)) = bf
	oN = m.G2
	oO = m.G2
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	*(*int32)(unsafe.Add(a, uint32(oN))) = oP + 8
	is = 0
	goto G
dO:
	os = m.G2
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(os))) = ou - 4
	ov = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	im = ox
	goto dP
dQ:
	oz = m.G0
	in = oz - 16
	m.G0 = in
	bf = in
	goto dR
dS:
	if cm == 0 {
		goto dZ
	}
	oB = *(*int32)(unsafe.Add(a, uint32(cm+68)))
	eg = oB & 16777215
	io = base.B2i32(255 < uint32(eg))
	if io == 0 {
		goto d0
	}
	ip = io
d1:
	*(*int32)(unsafe.Add(a, uint32(bf))) = eg
	ei = ip
	goto dT
dZ:
	ej = 2
	goto F
d0:
	oC = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	eh = Fn3056(m, oC, eg)
	a = m.M
	b = m.StepsLeft
	if eh != 2 {
		ej = eh
		goto F
	}
	ip = eh
	goto d1
dU:
	m.StepsLeft = b - 1
	Fn3982(m, 16795082, bf)
	a = m.M
	b = m.StepsLeft
	oE = m.G1
	if oE == 1 {
		goto dY
	}
	goto dV
dW:
	base.Wasm_trap_unreachable()
	for {
	}
dX:
	m.G0 = bf + 16
	is = ej
	goto G
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = ek
	cn = c + 128
	ar = 1
	goto aF
aG:
	iu = 1
	m.StepsLeft = b - 1
	oT = Fn8594(m, k, h, iu, cn)
	a = m.M
	b = m.StepsLeft
	oU = m.G1
	if oU == iu {
		l = j
		n = cn
		o = aK
		p = V
		q = ar
		r = c
		s = k
		t = g
		u = K
		v = d
		w = h
		x = e
		y = f
		z = D
		A = E
		B = F
		C = 2
		goto a
	}
	iv = oT
	goto aH
aI:
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(g+68))))
	co = 0
	bg = oW & 4
	goto aJ
aK:
	iw = oX
	goto aL
aM:
	ix = 0
	oZ = m.G1
	if oZ == 2 {
		goto d2
	}
	aa = k
d3:
	o6 = m.G1
	if o6 == 2 {
		goto d4
	}
	as = ix
d5:
	pd = m.G1
	if pd != 0 {
		goto d6
	}
	el = base.B2i32(aa == 0)
d7:
	pe = m.G1
	pf = m.G1
	if pf != 0 {
		goto d8
	}
	if el != 0 {
		aL = aa
		goto j
	}
	if aa&3 != 0 {
		aL = aa
		goto j
	}
	iy = *(*int32)(unsafe.Add(a, uint32(aa)))
	if iy&2048 != 0 {
		aL = aa
		goto j
	}
	iz = base.B2i32(iy&16415 != 16389)
d9:
	if iz != 0 {
		goto ea
	}
	iA = 1
eb:
	em = 0
	pg = m.G1
	if base.B2i32(pg == em)|base.B2i32(as == em) != 0 {
		goto ec
	}
	iB = em
ed:
	if iB != 0 {
		goto ee
	}
ef:
	pi = m.G1
	if pi == 0 {
		goto eg
	}
	cp = aa
eh:
	pk = m.G1
	if base.B2i32(pk == 0)|base.B2i32(as == 1) != 0 {
		goto ei
	}
	en = cp
ej:
	pn = m.G1
	if pn == 0 {
		goto ek
	}
	aL = en
j:
	po = m.G1
	if base.B2i32(po == 0)|base.B2i32(as == 2) != 0 {
		goto el
	}
em:
	pq = m.G1
	if pq == 0 {
		goto en
	}
	iD = aL
eo:
	pr = m.G1
	if pr == 0 {
		goto ep
	}
	cq = iD
eq:
	pt = m.G1
	if base.B2i32(pt == 0)|base.B2i32(as == 3) != 0 {
		goto er
	}
es:
	pv = m.G1
	if pv == 0 {
		goto et
	}
	eo = cq
eu:
	pw = m.G1
	if base.B2i32(pw == 0)|base.B2i32(as == 4) != 0 {
		goto ev
	}
ew:
	py = m.G1
	if py == 0 {
		goto ex
	}
	ep = eo
ey:
	pA = m.G1
	if base.B2i32(pA == 0)|base.B2i32(as == 5) != 0 {
		goto ez
	}
eA:
	pC = m.G1
	if pC == 0 {
		goto eB
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	pN = m.G1
	if pN == 1 {
		l = j
		n = co
		o = bg
		p = V
		q = ar
		r = c
		s = k
		t = g
		u = K
		v = d
		w = h
		x = e
		y = f
		z = D
		A = E
		B = F
		C = 3
		goto a
	}
	ah = iF
	goto aN
d2:
	o0 = m.G2
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = o2 - 4
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	aa = o5
	goto d3
c:
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(pE))) = aN
	pF = m.G2
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	iE = 4
	*(*int32)(unsafe.Add(a, uint32(pF))) = pH + iE
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = aM
	pK = m.G2
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = pM + iE
	iF = 0
	goto H
d4:
	o7 = m.G2
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = o9 - 4
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	as = pc
	goto d5
d6:
	el = ix
	goto d7
d8:
	iz = el
	goto d9
ea:
	iA = pe
	goto eb
ec:
	iB = iA
	goto ed
ee:
	m.StepsLeft = b - 1
	Fn7533(m, aa)
	a = m.M
	b = m.StepsLeft
	ph = m.G1
	if ph == 1 {
		aM = aa
		aN = 0
		goto c
	}
	goto ef
eg:
	bh = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	if bh == 0 {
		iD = bh
		goto eo
	}
	pj = *(*int32)(unsafe.Add(a, uint32(bh+8)))
	if pj < 0 {
		eo = bh
		goto eu
	}
	cp = bh
	goto eh
ei:
	m.StepsLeft = b - 1
	pl = Fn5018(m, cp)
	a = m.M
	b = m.StepsLeft
	iC = 1
	pm = m.G1
	if pm == iC {
		aM = cp
		aN = iC
		goto c
	}
	en = pl
	goto ej
ek:
	iF = en
	goto H
el:
	m.StepsLeft = b - 1
	Fn4072(m, aL)
	a = m.M
	b = m.StepsLeft
	pp = m.G1
	if pp == 1 {
		aM = aL
		aN = 2
		goto c
	}
	goto em
en:
	base.Wasm_trap_unreachable()
	for {
	}
ep:
	ps = *(*int32)(unsafe.Add(a, _consts[5]))
	cq = ps
	goto eq
er:
	m.StepsLeft = b - 1
	Fn3962(m, cq, 16848051, 0)
	a = m.M
	b = m.StepsLeft
	pu = m.G1
	if pu == 1 {
		aM = cq
		aN = 3
		goto c
	}
	goto es
et:
	base.Wasm_trap_unreachable()
	for {
	}
ev:
	m.StepsLeft = b - 1
	Fn8057(m)
	a = m.M
	b = m.StepsLeft
	px = m.G1
	if px == 1 {
		aM = eo
		aN = 4
		goto c
	}
	goto ew
ex:
	pz = *(*int32)(unsafe.Add(a, _consts[5]))
	ep = pz
	goto ey
ez:
	m.StepsLeft = b - 1
	Fn3962(m, ep, 17962768, 0)
	a = m.M
	b = m.StepsLeft
	pB = m.G1
	if pB == 1 {
		aM = ep
		aN = 5
		goto c
	}
	goto eA
eB:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	pP = base.B2i32(ah == 2)
	if ah == 2 {
		kH = pP
		kI = ah
		kJ = V
		kK = ar
		kL = K
		goto cd
	}
	bi = base.B2i32(ah != 71)
	goto aP
aQ:
	if bi != 0 {
		eN = bi
		br = ah
		cD = V
		eO = ar
		goto a9
	}
	at = 1
	goto aR
aS:
	iG = 0
	pS = m.G1
	if pS == 2 {
		goto eC
	}
	ab = k
eD:
	pZ = m.G1
	if pZ == 2 {
		goto eE
	}
	au = iG
eF:
	p6 = m.G1
	if p6 != 0 {
		goto eG
	}
	eq = base.B2i32(ab == 0)
eH:
	p7 = m.G1
	p8 = m.G1
	if p8 != 0 {
		goto eI
	}
	if eq != 0 {
		aO = ab
		goto k
	}
	if ab&3 != 0 {
		aO = ab
		goto k
	}
	iH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if iH&2048 != 0 {
		aO = ab
		goto k
	}
	iI = base.B2i32(iH&16415 != 16389)
eJ:
	if iI != 0 {
		goto eK
	}
	iJ = 1
eL:
	er = 0
	p9 = m.G1
	if base.B2i32(p9 == er)|base.B2i32(au == er) != 0 {
		goto eM
	}
	iK = er
eN:
	if iK != 0 {
		goto eO
	}
eP:
	qb = m.G1
	if qb == 0 {
		goto eQ
	}
	cr = ab
eR:
	qd = m.G1
	if base.B2i32(qd == 0)|base.B2i32(au == 1) != 0 {
		goto eS
	}
	es = cr
eT:
	qg = m.G1
	if qg == 0 {
		goto eU
	}
	aO = es
k:
	qh = m.G1
	if base.B2i32(qh == 0)|base.B2i32(au == 2) != 0 {
		goto eV
	}
eW:
	qj = m.G1
	if qj == 0 {
		goto eX
	}
	iM = aO
eY:
	qk = m.G1
	if qk == 0 {
		goto eZ
	}
	cs = iM
e0:
	qm = m.G1
	if base.B2i32(qm == 0)|base.B2i32(au == 3) != 0 {
		goto e1
	}
e2:
	qo = m.G1
	if qo == 0 {
		goto e3
	}
	et = cs
e4:
	qp = m.G1
	if base.B2i32(qp == 0)|base.B2i32(au == 4) != 0 {
		goto e5
	}
e6:
	qr = m.G1
	if qr == 0 {
		goto e7
	}
	eu = et
e8:
	qt = m.G1
	if base.B2i32(qt == 0)|base.B2i32(au == 5) != 0 {
		goto e9
	}
fa:
	qv = m.G1
	if qv == 0 {
		goto fb
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	qG = m.G1
	if qG == 1 {
		l = j
		n = bi
		o = ah
		p = V
		q = at
		r = c
		s = k
		t = g
		u = K
		v = d
		w = h
		x = e
		y = f
		z = D
		A = E
		B = F
		C = 4
		goto a
	}
	av = iO
	goto aT
eC:
	pT = m.G2
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pT))) = pV - 4
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	ab = pY
	goto eD
d:
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = aQ
	qy = m.G2
	qz = m.G2
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	iN = 4
	*(*int32)(unsafe.Add(a, uint32(qy))) = qA + iN
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = aP
	qD = m.G2
	qE = m.G2
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	*(*int32)(unsafe.Add(a, uint32(qD))) = qF + iN
	iO = 0
	goto I
eE:
	p0 = m.G2
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = p2 - 4
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	au = p5
	goto eF
eG:
	eq = iG
	goto eH
eI:
	iI = eq
	goto eJ
eK:
	iJ = p7
	goto eL
eM:
	iK = iJ
	goto eN
eO:
	m.StepsLeft = b - 1
	Fn7533(m, ab)
	a = m.M
	b = m.StepsLeft
	qa = m.G1
	if qa == 1 {
		aP = ab
		aQ = 0
		goto d
	}
	goto eP
eQ:
	bj = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	if bj == 0 {
		iM = bj
		goto eY
	}
	qc = *(*int32)(unsafe.Add(a, uint32(bj+8)))
	if qc < 0 {
		et = bj
		goto e4
	}
	cr = bj
	goto eR
eS:
	m.StepsLeft = b - 1
	qe = Fn5018(m, cr)
	a = m.M
	b = m.StepsLeft
	iL = 1
	qf = m.G1
	if qf == iL {
		aP = cr
		aQ = iL
		goto d
	}
	es = qe
	goto eT
eU:
	iO = es
	goto I
eV:
	m.StepsLeft = b - 1
	Fn4072(m, aO)
	a = m.M
	b = m.StepsLeft
	qi = m.G1
	if qi == 1 {
		aP = aO
		aQ = 2
		goto d
	}
	goto eW
eX:
	base.Wasm_trap_unreachable()
	for {
	}
eZ:
	ql = *(*int32)(unsafe.Add(a, _consts[5]))
	cs = ql
	goto e0
e1:
	m.StepsLeft = b - 1
	Fn3962(m, cs, 16848051, 0)
	a = m.M
	b = m.StepsLeft
	qn = m.G1
	if qn == 1 {
		aP = cs
		aQ = 3
		goto d
	}
	goto e2
e3:
	base.Wasm_trap_unreachable()
	for {
	}
e5:
	m.StepsLeft = b - 1
	Fn8057(m)
	a = m.M
	b = m.StepsLeft
	qq = m.G1
	if qq == 1 {
		aP = et
		aQ = 4
		goto d
	}
	goto e6
e7:
	qs = *(*int32)(unsafe.Add(a, _consts[5]))
	eu = qs
	goto e8
e9:
	m.StepsLeft = b - 1
	Fn3962(m, eu, 17962768, 0)
	a = m.M
	b = m.StepsLeft
	qu = m.G1
	if qu == 1 {
		aP = eu
		aQ = 5
		goto d
	}
	goto fa
fb:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	iP = base.B2i32(av != 2)
	if iP == 0 {
		c2 = iP
		bE = V
		W = at
		ak = K
		N = 1
		goto y
	}
	bk = base.B2i32(av != 67)
	goto aV
aW:
	iQ = qI
	goto aX
aY:
	iR = 0
	qK = m.G1
	if qK == 2 {
		goto fc
	}
	ct = k
	iT = iR
fd:
	qR = m.G1
	if qR == 2 {
		goto fe
	}
	iU = iR
ff:
	qY = m.G1
	if qY == 0 {
		goto fg
	}
	ev = iT
fh:
	q0 = m.G1
	iV = 0
	if base.B2i32(q0 == iV)|base.B2i32(iU == iV) != 0 {
		goto fi
	}
	iX = ct
fj:
	q3 = m.G1
	if q3 == 0 {
		goto fk
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	rd = m.G1
	if rd == 1 {
		l = j
		n = bk
		o = av
		p = V
		q = at
		r = c
		s = k
		t = g
		u = K
		v = d
		w = h
		x = e
		y = f
		z = D
		A = E
		B = F
		C = 5
		goto a
	}
	ae = iZ
	goto aZ
fc:
	qL = m.G2
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = qN - 8
	qO = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(qO)))
	qP = *(*int32)(unsafe.Add(a, uint32(iS)))
	qQ = *(*int32)(unsafe.Add(a, uint32(iS)+4))
	ct = qP
	iT = qQ
	goto fd
fl:
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	*(*int32)(unsafe.Add(a, uint32(q5))) = iW
	q6 = m.G2
	q7 = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	*(*int32)(unsafe.Add(a, uint32(q6))) = q8 + 4
	q9 = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(q9)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = ct
	*(*int32)(unsafe.Add(a, uint32(iY)+4)) = ev
	ra = m.G2
	rb = m.G2
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	*(*int32)(unsafe.Add(a, uint32(ra))) = rc + 8
	iZ = 0
	goto J
fe:
	qS = m.G2
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(qS))) = qU - 4
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	iU = qX
	goto ff
fg:
	qZ = *(*int32)(unsafe.Add(a, _consts[87]))
	ev = qZ
	goto fh
fi:
	iW = 0
	m.StepsLeft = b - 1
	q1 = Fn5010(m, ev, -1, iW, ct)
	a = m.M
	b = m.StepsLeft
	q2 = m.G1
	if q2 == 1 {
		goto fl
	}
	iX = q1
	goto fj
fk:
	iZ = iX
	goto J
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = ae
	i0 = base.B2i32(ae == 2)
	if ae == 2 {
		cC = ae
		aT = av
		bp = i0
		bq = at
		goto x
	}
	i1 = ae + 16
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	if rf&32 != 0 {
		goto fm
	}
	i2 = i1
fn:
	i3 = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	cu = base.B2i32(i3 < 2)
	aR = i3
	ew = i0
	aw = i2
	goto a1
fm:
	rg = *(*int32)(unsafe.Add(a, uint32(i1)))
	i2 = rg
	goto fn
a2:
	if cu != 0 {
		cz = cu
		cA = ew
		goto f
	}
	ex = aR + aw
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(ex-1))))
	ey = base.B2i32(i4 != 10)
	if i4 != 10 {
		cz = ex
		cA = ey
		goto f
	}
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(ex-2))))
	i6 = base.B2i32(i5 != 13)
	if i5 != 13 {
		cz = i6
		cA = ey
		goto f
	}
	ez = i6
	eA = ey
	goto a3
a4:
	bl = 0
	rj = m.G1
	if rj == 2 {
		goto fo
	}
	bn = 16806914
	aS = bl
	i7 = bl
	i8 = bl
	eB = bl
fp:
	rt = m.G1
	if rt == 2 {
		goto fq
	}
	cv = bl
fr:
	rA = m.G1
	if rA == 0 {
		goto fs
	}
	eC = i7
	ai = i8
ft:
	rE = m.G1
	if rE == 0 {
		goto fu
	}
	cw = eC
fv:
	rF = m.G1
	ja = 0
	if base.B2i32(rF == ja)|base.B2i32(cv == ja) != 0 {
		goto fw
	}
	cx = cw
fx:
	rI = m.G1
	if rI == 0 {
		goto fy
	}
	cy = eB
fz:
	rK = m.G1
	if base.B2i32(rK == 0)|base.B2i32(cv == 1) != 0 {
		goto fA
	}
	eD = aS
fB:
	rN = m.G1
	if rN == 0 {
		goto fC
	}
	eE = bn
	eF = eD
	eG = cx
fD:
	rQ = m.G1
	if base.B2i32(rQ == 0)|base.B2i32(cv == 2) != 0 {
		goto fE
	}
K:
	rT = m.G1
	if rT == 0 {
		goto fF
	}
L:
	r3 = m.G1
	if r3 == 1 {
		l = j
		n = ez
		o = aR
		p = eA
		q = aw
		r = c
		s = k
		t = g
		u = K
		v = d
		w = h
		x = e
		y = f
		z = D
		A = E
		B = F
		C = 6
		goto a
	}
	goto a5
fo:
	rk = m.G2
	rl = m.G2
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	*(*int32)(unsafe.Add(a, uint32(rk))) = rm - 20
	rn = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(rn)))
	ro = *(*int32)(unsafe.Add(a, uint32(bm)))
	rp = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	rq = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	rr = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	rs = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	bn = ro
	aS = rs
	i7 = rp
	i8 = rq
	eB = rr
	goto fp
l:
	rU = m.G2
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	*(*int32)(unsafe.Add(a, uint32(rV))) = eL
	rW = m.G2
	rX = m.G2
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	*(*int32)(unsafe.Add(a, uint32(rW))) = rY + 4
	rZ = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(rZ)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = eH
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = eI
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = eJ
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(bo)+16)) = eK
	r0 = m.G2
	r1 = m.G2
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	*(*int32)(unsafe.Add(a, uint32(r0))) = r2 + 20
	goto L
fq:
	ru = m.G2
	rv = m.G2
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	*(*int32)(unsafe.Add(a, uint32(ru))) = rw - 4
	rx = m.G2
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	rz = *(*int32)(unsafe.Add(a, uint32(ry)))
	cv = rz
	goto fr
fs:
	rB = m.G0
	i9 = rB - 16
	m.G0 = i9
	m.StepsLeft = b - 1
	rC = Fn8697(m)
	a = m.M
	b = m.StepsLeft
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	eC = base.B2i32(rD == 2)
	ai = i9
	goto ft
fu:
	if eC != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aS
	cw = ai + 8
	goto fv
fw:
	m.StepsLeft = b - 1
	rG = Fn8798(m, cw)
	a = m.M
	b = m.StepsLeft
	rH = m.G1
	if rH == 1 {
		eH = bn
		eI = aS
		eJ = cw
		eK = eB
		eL = 0
		goto l
	}
	cx = rG
	goto fx
fy:
	rJ = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	cy = rJ
	goto fz
fA:
	m.StepsLeft = b - 1
	rL = Fn3969(m, 0, cx, cy, bn, aS)
	a = m.M
	b = m.StepsLeft
	jb = 1
	rM = m.G1
	if rM == jb {
		eH = bn
		eI = aS
		eJ = cx
		eK = cy
		eL = jb
		goto l
	}
	eD = rL
	goto fB
fC:
	rO = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = eD
	rP = *(*int32)(unsafe.Add(a, _consts[89]))
	eE = rO
	eF = rP
	eG = ai + 12
	goto fD
fE:
	jc = 1
	m.StepsLeft = b - 1
	rR = Fn8681(m, eE, eF, jc, eG)
	a = m.M
	b = m.StepsLeft
	rS = m.G1
	if rS == jc {
		eH = eE
		eI = eF
		eJ = eG
		eK = cy
		eL = 2
		goto l
	}
	goto K
fF:
	m.G0 = ai + 16
	goto L
a6:
	jd = 1
	m.StepsLeft = b - 1
	cB = Fn9831(m, aw, 18082434)
	a = m.M
	b = m.StepsLeft
	je = base.B2i32(cB == 0)
	if cB == 0 {
		aU = jd
		cE = aR
		bs = cB
		cF = aw
		bt = je
		goto w
	}
	ay = jd
	cV = aR
	bC = cB
	cW = aw
	fm = je
	goto z
a7:
	m.StepsLeft = b - 1
	r6 = Fn5019(m, k, aT)
	a = m.M
	b = m.StepsLeft
	r7 = m.G1
	if r7 == 1 {
		l = j
		n = cC
		o = aT
		p = bp
		q = bq
		r = c
		s = k
		t = g
		u = K
		v = d
		w = h
		x = e
		y = f
		z = D
		A = E
		B = F
		C = 7
		goto a
	}
	eM = r6
	goto a8
ba:
	m.StepsLeft = b - 1
	sa = Fn5019(m, k, br)
	a = m.M
	b = m.StepsLeft
	sb = m.G1
	if sb == 1 {
		l = j
		n = eN
		o = br
		p = cD
		q = eO
		r = c
		s = k
		t = g
		u = K
		v = d
		w = h
		x = e
		y = f
		z = D
		A = E
		B = F
		C = 8
		goto a
	}
	eP = sa
	goto bb
bc:
	c9 = eP
	da = br
	db = cD
	dc = 1
	dd = k
	de = K
	goto D
bd:
	jf = 0
	se = m.G1
	if se == 2 {
		goto fG
	}
	cG = k
	jh = jf
fH:
	sl = m.G1
	if sl == 2 {
		goto fI
	}
	ji = jf
fJ:
	ss = m.G1
	if ss == 0 {
		goto fK
	}
	eQ = jh
fL:
	su = m.G1
	jj = 0
	if base.B2i32(su == jj)|base.B2i32(ji == jj) != 0 {
		goto fM
	}
	jl = cG
fN:
	sx = m.G1
	if sx == 0 {
		goto fO
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	sH = m.G1
	if sH == 1 {
		l = j
		n = aU
		o = cE
		p = bs
		q = cF
		r = c
		s = k
		t = g
		u = bt
		v = d
		w = h
		x = e
		y = f
		z = D
		A = E
		B = F
		C = 9
		goto a
	}
	bu = jn
	goto be
fG:
	sf = m.G2
	sg = m.G2
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	*(*int32)(unsafe.Add(a, uint32(sf))) = sh - 8
	si = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(si)))
	sj = *(*int32)(unsafe.Add(a, uint32(jg)))
	sk = *(*int32)(unsafe.Add(a, uint32(jg)+4))
	cG = sj
	jh = sk
	goto fH
fP:
	sy = m.G2
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	*(*int32)(unsafe.Add(a, uint32(sz))) = jk
	sA = m.G2
	sB = m.G2
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	*(*int32)(unsafe.Add(a, uint32(sA))) = sC + 4
	sD = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(sD)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = cG
	*(*int32)(unsafe.Add(a, uint32(jm)+4)) = eQ
	sE = m.G2
	sF = m.G2
	sG = *(*int32)(unsafe.Add(a, uint32(sF)))
	*(*int32)(unsafe.Add(a, uint32(sE))) = sG + 8
	jn = 0
	goto M
fI:
	sm = m.G2
	sn = m.G2
	so = *(*int32)(unsafe.Add(a, uint32(sn)))
	*(*int32)(unsafe.Add(a, uint32(sm))) = so - 4
	sp = m.G2
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	ji = sr
	goto fJ
fK:
	st = *(*int32)(unsafe.Add(a, _consts[87]))
	eQ = st
	goto fL
fM:
	jk = 0
	m.StepsLeft = b - 1
	sv = Fn5010(m, eQ, -1, jk, cG)
	a = m.M
	b = m.StepsLeft
	sw = m.G1
	if sw == 1 {
		goto fP
	}
	jl = sv
	goto fN
fO:
	jn = jl
	goto M
bf:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = bu
	cH = base.B2i32(bu == 2)
	goto bg
bh:
	if cH != 0 {
		e8 = aU
		e9 = bu
		fa = bs
		fb = cH
		fc = bt
		goto by
	}
	jo = aU + 1
	goto bi
bk:
	jr = bv + 16
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+1)))
	if sL&32 != 0 {
		goto fQ
	}
	js = jr
fR:
	jt = *(*int32)(unsafe.Add(a, uint32(bv+12)))
	aW = jt
	cI = base.B2i32(jt < 3)
	af = js
	goto bl
fQ:
	sM = *(*int32)(unsafe.Add(a, uint32(jr)))
	js = sM
	goto fR
bm:
	if cI != 0 {
		aY = cI
		aZ = aV
		goto h
	}
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	sO = base.B2i32(ju != 35)
	if ju != 35 {
		aY = sO
		aZ = aV
		goto h
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(af+1))))
	sP = base.B2i32(jv != 33)
	if jv != 33 {
		aY = sP
		aZ = aV
		goto h
	}
	cJ = base.B2i32(ax != 1)
	goto bn
bo:
	if cJ != 0 {
		cO = cJ
		bA = aV
		goto g
	}
	eR = aW + af
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(eR-1))))
	eS = base.B2i32(jw != 10)
	if jw != 10 {
		cO = eR
		bA = eS
		goto g
	}
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(eR-2))))
	jy = base.B2i32(jx != 13)
	if jx != 13 {
		cO = jy
		bA = eS
		goto g
	}
	eT = jy
	eU = eS
	goto bp
bq:
	bw = 0
	sS = m.G1
	if sS == 2 {
		goto fS
	}
	by = 16806914
	aX = bw
	jz = bw
	jA = bw
	eV = bw
fT:
	s2 = m.G1
	if s2 == 2 {
		goto fU
	}
	cK = bw
fV:
	s9 = m.G1
	if s9 == 0 {
		goto fW
	}
	eW = jz
	aj = jA
fX:
	td = m.G1
	if td == 0 {
		goto fY
	}
	cL = eW
fZ:
	te = m.G1
	jC = 0
	if base.B2i32(te == jC)|base.B2i32(cK == jC) != 0 {
		goto f0
	}
	cM = cL
f1:
	th = m.G1
	if th == 0 {
		goto f2
	}
	cN = eV
f3:
	tj = m.G1
	if base.B2i32(tj == 0)|base.B2i32(cK == 1) != 0 {
		goto f4
	}
	eX = aX
f5:
	tm = m.G1
	if tm == 0 {
		goto f6
	}
	eY = by
	eZ = eX
	e0 = cM
f7:
	tp = m.G1
	if base.B2i32(tp == 0)|base.B2i32(cK == 2) != 0 {
		goto f8
	}
N:
	ts = m.G1
	if ts == 0 {
		goto f9
	}
O:
	tC = m.G1
	if tC == 1 {
		l = j
		n = ax
		o = aW
		p = eT
		q = af
		r = c
		s = k
		t = g
		u = eU
		v = d
		w = h
		x = e
		y = f
		z = D
		A = E
		B = F
		C = 10
		goto a
	}
	goto br
fS:
	sT = m.G2
	sU = m.G2
	sV = *(*int32)(unsafe.Add(a, uint32(sU)))
	*(*int32)(unsafe.Add(a, uint32(sT))) = sV - 20
	sW = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(sW)))
	sX = *(*int32)(unsafe.Add(a, uint32(bx)))
	sY = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	sZ = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	s0 = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	s1 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	by = sX
	aX = s1
	jz = sY
	jA = sZ
	eV = s0
	goto fT
m:
	tt = m.G2
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	*(*int32)(unsafe.Add(a, uint32(tu))) = e5
	tv = m.G2
	tw = m.G2
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	*(*int32)(unsafe.Add(a, uint32(tv))) = tx + 4
	ty = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(ty)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = e1
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = e2
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = e3
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(bz)+16)) = e4
	tz = m.G2
	tA = m.G2
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	*(*int32)(unsafe.Add(a, uint32(tz))) = tB + 20
	goto O
fU:
	s3 = m.G2
	s4 = m.G2
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	*(*int32)(unsafe.Add(a, uint32(s3))) = s5 - 4
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)))
	cK = s8
	goto fV
fW:
	ta = m.G0
	jB = ta - 16
	m.G0 = jB
	m.StepsLeft = b - 1
	tb = Fn8697(m)
	a = m.M
	b = m.StepsLeft
	tc = *(*int32)(unsafe.Add(a, uint32(tb)))
	eW = base.B2i32(tc == 2)
	aj = jB
	goto fX
fY:
	if eW != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aX
	cL = aj + 8
	goto fZ
f0:
	m.StepsLeft = b - 1
	tf = Fn8798(m, cL)
	a = m.M
	b = m.StepsLeft
	tg = m.G1
	if tg == 1 {
		e1 = by
		e2 = aX
		e3 = cL
		e4 = eV
		e5 = 0
		goto m
	}
	cM = tf
	goto f1
f2:
	ti = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	cN = ti
	goto f3
f4:
	m.StepsLeft = b - 1
	tk = Fn3969(m, 0, cM, cN, by, aX)
	a = m.M
	b = m.StepsLeft
	jD = 1
	tl = m.G1
	if tl == jD {
		e1 = by
		e2 = aX
		e3 = cM
		e4 = cN
		e5 = jD
		goto m
	}
	eX = tk
	goto f5
f6:
	tn = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = eX
	to = *(*int32)(unsafe.Add(a, _consts[89]))
	eY = tn
	eZ = to
	e0 = aj + 12
	goto f7
f8:
	jE = 1
	m.StepsLeft = b - 1
	tq = Fn8681(m, eY, eZ, jE, e0)
	a = m.M
	b = m.StepsLeft
	tr = m.G1
	if tr == jE {
		e1 = eY
		e2 = eZ
		e3 = e0
		e4 = cN
		e5 = 2
		goto m
	}
	goto N
f9:
	m.G0 = aj + 16
	goto O
bs:
	m.StepsLeft = b - 1
	e6 = Fn9831(m, af+2, 18082434)
	a = m.M
	b = m.StepsLeft
	if e6 != 0 {
		ay = ax
		cV = aW
		bC = e6
		cW = af
		fm = bA
		goto z
	}
	jF = e6
	goto bt
bu:
	jG = 0
	tF = m.G1
	if tF == 2 {
		goto ga
	}
	cP = k
	jI = jG
gb:
	tM = m.G1
	if tM == 2 {
		goto gc
	}
	jJ = jG
gd:
	tT = m.G1
	if tT == 0 {
		goto ge
	}
	e7 = jI
gf:
	tV = m.G1
	jK = 0
	if base.B2i32(tV == jK)|base.B2i32(jJ == jK) != 0 {
		goto gg
	}
	jM = cP
gh:
	tY = m.G1
	if tY == 0 {
		goto gi
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	t8 = m.G1
	if t8 == 1 {
		l = j
		n = ax
		o = aW
		p = aY
		q = af
		r = c
		s = k
		t = g
		u = aZ
		v = d
		w = h
		x = e
		y = f
		z = D
		A = E
		B = F
		C = 11
		goto a
	}
	a0 = jO
	goto bv
ga:
	tG = m.G2
	tH = m.G2
	tI = *(*int32)(unsafe.Add(a, uint32(tH)))
	*(*int32)(unsafe.Add(a, uint32(tG))) = tI - 8
	tJ = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(tJ)))
	tK = *(*int32)(unsafe.Add(a, uint32(jH)))
	tL = *(*int32)(unsafe.Add(a, uint32(jH)+4))
	cP = tK
	jI = tL
	goto gb
gj:
	tZ = m.G2
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	*(*int32)(unsafe.Add(a, uint32(t0))) = jL
	t1 = m.G2
	t2 = m.G2
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)))
	*(*int32)(unsafe.Add(a, uint32(t1))) = t3 + 4
	t4 = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(t4)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = cP
	*(*int32)(unsafe.Add(a, uint32(jN)+4)) = e7
	t5 = m.G2
	t6 = m.G2
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)))
	*(*int32)(unsafe.Add(a, uint32(t5))) = t7 + 8
	jO = 0
	goto P
gc:
	tN = m.G2
	tO = m.G2
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	*(*int32)(unsafe.Add(a, uint32(tN))) = tP - 4
	tQ = m.G2
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	jJ = tS
	goto gd
ge:
	tU = *(*int32)(unsafe.Add(a, _consts[87]))
	e7 = tU
	goto gf
gg:
	jL = 0
	m.StepsLeft = b - 1
	tW = Fn5010(m, e7, -1, jL, cP)
	a = m.M
	b = m.StepsLeft
	tX = m.G1
	if tX == 1 {
		goto gj
	}
	jM = tW
	goto gh
gi:
	jO = jM
	goto P
bw:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = a0
	jP = ax + 1
	jQ = base.B2i32(a0 != 2)
	if a0 != 2 {
		ax = jP
		bv = a0
		jp = aY
		jq = jQ
		aV = aZ
		goto bj
	}
	jR = jP
	jS = jQ
	goto bx
bz:
	fd = 0
	ub = m.G1
	if ub == 2 {
		goto gk
	}
	bB = 16785862
	cQ = fd
	jT = fd
gl:
	uj = m.G1
	if uj == 2 {
		goto gm
	}
	cR = fd
gn:
	uq = m.G1
	if uq == 0 {
		goto gp
	}
	cS = jT
gq:
	us = m.G1
	jU = 0
	if base.B2i32(us == jU)|base.B2i32(cR == jU) != 0 {
		goto gr
	}
	cT = cQ
gs:
	uv = m.G1
	if uv == 0 {
		goto gt
	}
	cU = cS
gu:
	ux = m.G1
	if base.B2i32(ux == 0)|base.B2i32(cR == 1) != 0 {
		goto gv
	}
	fg = bB
gw:
	uA = m.G1
	if base.B2i32(uA == 0)|base.B2i32(cR == 2) != 0 {
		goto gx
	}
gy:
	uC = m.G1
	if uC == 0 {
		goto gz
	}
gA:
	uM = m.G1
	if uM == 1 {
		l = j
		n = e8
		o = e9
		p = fa
		q = fb
		r = c
		s = k
		t = g
		u = fc
		v = d
		w = h
		x = e
		y = f
		z = D
		A = E
		B = F
		C = 12
		goto a
	}
	goto bA
gk:
	uc = m.G2
	ud = m.G2
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	*(*int32)(unsafe.Add(a, uint32(uc))) = ue - 12
	uf = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(uf)))
	ug = *(*int32)(unsafe.Add(a, uint32(fe)))
	uh = *(*int32)(unsafe.Add(a, uint32(fe)+8))
	ui = *(*int32)(unsafe.Add(a, uint32(fe)+4))
	bB = ug
	cQ = ui
	jT = uh
	goto gl
n:
	uD = m.G2
	uE = *(*int32)(unsafe.Add(a, uint32(uD)))
	*(*int32)(unsafe.Add(a, uint32(uE))) = fk
	uF = m.G2
	uG = m.G2
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	*(*int32)(unsafe.Add(a, uint32(uF))) = uH + 4
	uI = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(uI)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fh
	*(*int32)(unsafe.Add(a, uint32(fl)+4)) = fi
	*(*int32)(unsafe.Add(a, uint32(fl)+8)) = fj
	uJ = m.G2
	uK = m.G2
	uL = *(*int32)(unsafe.Add(a, uint32(uK)))
	*(*int32)(unsafe.Add(a, uint32(uJ))) = uL + 12
	goto gA
gm:
	uk = m.G2
	ul = m.G2
	um = *(*int32)(unsafe.Add(a, uint32(ul)))
	*(*int32)(unsafe.Add(a, uint32(uk))) = um - 4
	un = m.G2
	uo = *(*int32)(unsafe.Add(a, uint32(un)))
	up = *(*int32)(unsafe.Add(a, uint32(uo)))
	cR = up
	goto gn
gp:
	ur = m.G0
	ff = ur - 16
	m.G0 = ff
	*(*int32)(unsafe.Add(a, uint32(ff)+12)) = cQ
	cS = ff
	goto gq
gr:
	m.StepsLeft = b - 1
	ut = Fn3584(m)
	a = m.M
	b = m.StepsLeft
	uu = m.G1
	if uu == 1 {
		fh = bB
		fi = cQ
		fj = cS
		fk = 0
		goto n
	}
	cT = ut
	goto gs
gt:
	uw = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	cU = uw
	goto gu
gv:
	m.StepsLeft = b - 1
	uy = Fn7408(m, cT, bB, cU)
	a = m.M
	b = m.StepsLeft
	jV = 1
	uz = m.G1
	if uz == jV {
		fh = bB
		fi = cT
		fj = cU
		fk = jV
		goto n
	}
	fg = uy
	goto gw
gx:
	jW = 2
	m.StepsLeft = b - 1
	Fn4058(m, jW, fg)
	a = m.M
	b = m.StepsLeft
	uB = m.G1
	if uB == 1 {
		fh = fg
		fi = cT
		fj = cU
		fk = jW
		goto n
	}
	goto gy
gz:
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	fn = cV + cW
	fo = fn - 1
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(fo))))
	if jX == 10 {
		goto gB
	}
	jZ = fo
	j0 = jX
gC:
	if j0&255 == 13 {
		goto gD
	}
gE:
	m.StepsLeft = b - 1
	j1 = Fn9831(m, bC, 16956941)
	a = m.M
	b = m.StepsLeft
	a1 = j1
	cX = base.B2i32(j1 == 0)
	bD = fn
	goto bD
gB:
	uP = 0
	*(*uint8)(unsafe.Add(a, uint32(fo))) = uint8(uP)
	jY = fn - 2
	uQ = int32(*(*uint8)(unsafe.Add(a, uint32(jY))))
	jZ = jY
	j0 = uQ
	goto gC
gD:
	uR = 0
	*(*uint8)(unsafe.Add(a, uint32(jZ))) = uint8(uR)
	goto gE
bE:
	if cX != 0 {
		cZ = bC
		j4 = cX
		goto bI
	}
	j2 = g + 68
	uT = int32(*(*uint16)(unsafe.Add(a, uint32(j2))))
	j3 = uT & 65527
	*(*uint16)(unsafe.Add(a, uint32(j2))) = uint16(j3)
	fp = j3
	cY = a1 + 1
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn7184(m, cY, g, 0)
	a = m.M
	b = m.StepsLeft
	uV = m.G1
	if uV == 1 {
		l = j
		n = ay
		o = a1
		p = fp
		q = cY
		r = c
		s = k
		t = g
		u = bD
		v = d
		w = h
		x = e
		y = f
		z = D
		A = E
		B = F
		C = 13
		goto a
	}
	goto bH
bJ:
	j5 = c + 140
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = j5
	uX = *(*int32)(unsafe.Add(a, uint32(j5)))
	fq = uX
	goto bK
bL:
	j6 = 2
	j7 = 0
	uZ = m.G1
	if uZ == j6 {
		goto gF
	}
	c0 = 17011461
	fs = j6
	j8 = j7
gG:
	u7 = m.G1
	if u7 == 2 {
		goto gH
	}
	j9 = j7
gI:
	ve = m.G1
	if ve == 0 {
		goto gJ
	}
	ft = j8
gK:
	vg = m.G1
	ka = 0
	if base.B2i32(vg == ka)|base.B2i32(j9 == ka) != 0 {
		goto gL
	}
	kc = c0
gM:
	vj = m.G1
	if vj == 0 {
		goto gN
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	vt = m.G1
	if vt == 1 {
		l = j
		n = ay
		o = a1
		p = cZ
		q = fq
		r = c
		s = k
		t = g
		u = bD
		v = d
		w = h
		x = e
		y = f
		z = D
		A = E
		B = F
		C = 14
		goto a
	}
	c1 = kd
	goto bM
gF:
	u0 = m.G2
	u1 = m.G2
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)))
	*(*int32)(unsafe.Add(a, uint32(u0))) = u2 - 12
	u3 = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(u3)))
	u4 = *(*int32)(unsafe.Add(a, uint32(fr)))
	u5 = *(*int32)(unsafe.Add(a, uint32(fr)+4))
	u6 = *(*int32)(unsafe.Add(a, uint32(fr)+8))
	c0 = u4
	fs = u5
	j8 = u6
	goto gG
gO:
	vk = m.G2
	vl = *(*int32)(unsafe.Add(a, uint32(vk)))
	*(*int32)(unsafe.Add(a, uint32(vl))) = kb
	vm = m.G2
	vn = m.G2
	vo = *(*int32)(unsafe.Add(a, uint32(vn)))
	*(*int32)(unsafe.Add(a, uint32(vm))) = vo + 4
	vp = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(vp)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = c0
	*(*int32)(unsafe.Add(a, uint32(fu)+4)) = fs
	*(*int32)(unsafe.Add(a, uint32(fu)+8)) = ft
	vq = m.G2
	vr = m.G2
	vs = *(*int32)(unsafe.Add(a, uint32(vr)))
	*(*int32)(unsafe.Add(a, uint32(vq))) = vs + 12
	kd = 0
	goto Q
gH:
	u8 = m.G2
	u9 = m.G2
	va = *(*int32)(unsafe.Add(a, uint32(u9)))
	*(*int32)(unsafe.Add(a, uint32(u8))) = va - 4
	vb = m.G2
	vc = *(*int32)(unsafe.Add(a, uint32(vb)))
	vd = *(*int32)(unsafe.Add(a, uint32(vc)))
	j9 = vd
	goto gI
gJ:
	vf = *(*int32)(unsafe.Add(a, _consts[90]))
	ft = vf
	goto gK
gL:
	kb = 0
	m.StepsLeft = b - 1
	vh = Fn7521(m, ft, c0, fs, kb)
	a = m.M
	b = m.StepsLeft
	vi = m.G1
	if vi == 1 {
		goto gO
	}
	kc = vh
	goto gM
gN:
	kd = kc
	goto Q
bN:
	m.StepsLeft = b - 1
	vv = Fn5019(m, k, c1)
	a = m.M
	b = m.StepsLeft
	vw = m.G1
	if vw == 1 {
		l = j
		n = ay
		o = a1
		p = cZ
		q = c1
		r = c
		s = k
		t = g
		u = bD
		v = d
		w = h
		x = e
		y = f
		z = D
		A = E
		B = F
		C = 15
		goto a
	}
	ke = vv
	goto bO
bP:
	kf = ke
	kg = a1
	goto bQ
bR:
	m.StepsLeft = b - 1
	vz = Fn5019(m, k, 71)
	a = m.M
	b = m.StepsLeft
	vA = m.G1
	if vA == 1 {
		l = j
		n = c2
		o = N
		p = bE
		q = W
		r = c
		s = k
		t = g
		u = ak
		v = d
		w = h
		x = e
		y = f
		z = D
		A = E
		B = F
		C = 16
		goto a
	}
	fv = vz
	goto bS
bT:
	if F != 0 {
		c3 = fv
		c4 = bE
		az = ak
		goto A
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g+12)))
	vC = base.B2i32(bF == 0)
	if bF == 0 {
		c3 = bF
		c4 = vC
		az = ak
		goto A
	}
	kh = bF + 16
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+1)))
	vD = base.B2i32(ki&32 == 0)
	if ki&32 == 0 {
		goto gP
	}
	vE = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = vE
gQ:
	fw = vD
	a2 = kj
	goto bU
gP:
	kj = kh
	goto gQ
bV:
	m.StepsLeft = b - 1
	vG = Fn3538(m, a2)
	a = m.M
	b = m.StepsLeft
	vH = m.G1
	if vH == 1 {
		l = j
		n = fw
		o = N
		p = a2
		q = W
		r = c
		s = k
		t = g
		u = ak
		v = d
		w = h
		x = e
		y = f
		z = D
		A = E
		B = F
		C = 17
		goto a
	}
	ag = vG
	goto bW
bX:
	if ag < 0 {
		na = j
		nb = ag
		g0 = N
		dZ = a2
		g1 = W
		g2 = i
		cb = c
		g3 = k
		g4 = g
		g5 = ak
		g6 = d
		g7 = h
		g8 = e
		g9 = f
		ha = D
		hb = E
		hc = F
		goto c8
	}
	kk = 0
	if ag < kk {
		fx = kk
		goto R
	}
	kl = ag & 16777215
	vJ = *(*int32)(unsafe.Add(a, _consts[91]))
	if vJ <= kl {
		fx = 0
		goto R
	}
	vK = *(*int32)(unsafe.Add(a, uint32(kl<<4)+uint32(_consts[92])))
	fx = vK
R:
	vL = int32(*(*uint8)(unsafe.Add(a, uint32(fx+71))))
	fy = vL & 1
	if fy != 0 {
		nc = j
		nd = ag
		hd = N
		d2 = a2
		he = W
		hf = i
		cc = c
		hg = k
		hh = g
		hi = fy
		hj = d
		hk = h
		hl = e
		hm = f
		hn = D
		ho = E
		hp = F
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(g+16))) = ag
	vM = *(*int32)(unsafe.Add(a, _consts[1]))
	km = vM + 540
	*(*int32)(unsafe.Add(a, uint32(km))) = ag
	kn = km
	ko = fy
	goto bY
bZ:
	if E != 0 {
		c5 = c3
		c6 = c4
		aA = az
		goto B
	}
	bG = *(*int32)(unsafe.Add(a, uint32(g+20)))
	vO = base.B2i32(bG == 0)
	if bG == 0 {
		c5 = bG
		c6 = vO
		aA = az
		goto B
	}
	kp = bG + 16
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+1)))
	vP = base.B2i32(kq&32 == 0)
	if kq&32 == 0 {
		goto gR
	}
	vQ = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = vQ
gS:
	fz = vP
	a3 = kr
	goto b0
gR:
	kr = kp
	goto gS
b1:
	m.StepsLeft = b - 1
	vS = Fn3538(m, a3)
	a = m.M
	b = m.StepsLeft
	vT = m.G1
	if vT == 1 {
		l = j
		n = fz
		o = N
		p = a3
		q = W
		r = c
		s = k
		t = g
		u = az
		v = d
		w = h
		x = e
		y = f
		z = D
		A = E
		B = F
		C = 18
		goto a
	}
	al = vS
	goto b2
b3:
	if al < 0 {
		ne = j
		nf = al
		hq = N
		d5 = a3
		hr = W
		hs = i
		cd = c
		ht = k
		hu = g
		hv = az
		hw = d
		hx = h
		hy = e
		hz = f
		hA = D
		hB = E
		hC = F
		goto dk
	}
	ks = 0
	if al < ks {
		fA = ks
		goto S
	}
	kt = al & 16777215
	vV = *(*int32)(unsafe.Add(a, _consts[91]))
	if vV <= kt {
		fA = 0
		goto S
	}
	vW = *(*int32)(unsafe.Add(a, uint32(kt<<4)+uint32(_consts[92])))
	fA = vW
S:
	vX = int32(*(*uint8)(unsafe.Add(a, uint32(fA+71))))
	fB = vX & 1
	if fB != 0 {
		ng = j
		nh = al
		hD = N
		d8 = a3
		hE = W
		hF = i
		ce = c
		hG = k
		hH = g
		hI = fB
		hJ = d
		hK = h
		hL = e
		hM = f
		hN = D
		hO = E
		hP = F
		goto dq
	}
	ku = g + 24
	*(*int32)(unsafe.Add(a, uint32(ku))) = al
	kv = ku
	kw = fB
	goto b4
b5:
	if D != 0 {
		fF = c5
		c7 = c6
		c8 = aA
		goto C
	}
	bH = *(*int32)(unsafe.Add(a, uint32(g+28)))
	vZ = base.B2i32(bH == 0)
	if bH == 0 {
		fF = bH
		c7 = vZ
		c8 = aA
		goto C
	}
	kx = bH + 16
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+1)))
	v0 = base.B2i32(ky&32 == 0)
	if ky&32 == 0 {
		goto gT
	}
	v1 = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = v1
gU:
	fC = v0
	a4 = kz
	goto b6
gT:
	kz = kx
	goto gU
b7:
	m.StepsLeft = b - 1
	v3 = Fn3538(m, a4)
	a = m.M
	b = m.StepsLeft
	v4 = m.G1
	if v4 == 1 {
		l = j
		n = fC
		o = N
		p = a4
		q = W
		r = c
		s = k
		t = g
		u = aA
		v = d
		w = h
		x = e
		y = f
		z = D
		A = E
		B = F
		C = 19
		goto a
	}
	am = v3
	goto b8
b9:
	if am < 0 {
		ni = j
		nj = am
		hQ = N
		eb = a4
		hR = W
		hS = i
		cf = c
		hT = k
		hU = g
		hV = aA
		hW = d
		hX = h
		hY = e
		hZ = f
		h0 = D
		h1 = E
		h2 = F
		goto dw
	}
	kA = 0
	if am < kA {
		fD = kA
		goto T
	}
	kB = am & 16777215
	v6 = *(*int32)(unsafe.Add(a, _consts[91]))
	if v6 <= kB {
		fD = 0
		goto T
	}
	v7 = *(*int32)(unsafe.Add(a, uint32(kB<<4)+uint32(_consts[92])))
	fD = v7
T:
	v8 = int32(*(*uint8)(unsafe.Add(a, uint32(fD+71))))
	fE = v8 & 1
	if fE != 0 {
		nk = j
		nl = am
		nm = N
		h3 = a4
		nn = W
		no = i
		ee = c
		np = k
		nq = g
		nr = fE
		ns = d
		nt = h
		nu = e
		nv = f
		nw = D
		nx = E
		ny = F
		goto dC
	}
	kC = g + 32
	*(*int32)(unsafe.Add(a, uint32(kC))) = am
	kD = kC
	kE = fE
	goto ca
cb:
	kF = base.B2i32(N == 0)
	if N == 0 {
		c9 = kF
		da = N
		db = c7
		dc = W
		dd = k
		de = c8
		goto D
	}
	kG = kF
	goto cc
ce:
	kM = j + 16
	kN = 2
	*(*int32)(unsafe.Add(a, uint32(kM))) = kN
	kO = kM
	kP = kN
	goto cf
cg:
	wc = 18727876
	wd = *(*int32)(unsafe.Add(a, _consts[93]))
	kQ = 20
	we = *(*int32)(unsafe.Add(a, uint32(wd+kQ)))
	kR = 0
	*(*int32)(unsafe.Add(a, uint32(we+12))) = kR
	wf = *(*int32)(unsafe.Add(a, _consts[93]))
	wg = *(*int32)(unsafe.Add(a, uint32(wf+kQ)))
	*(*int32)(unsafe.Add(a, uint32(wg+8))) = kR
	goto ch
ci:
	m.StepsLeft = b - 1
	Fn7186(m, g)
	a = m.M
	b = m.StepsLeft
	wi = m.G1
	if wi == 1 {
		l = j
		n = c9
		o = da
		p = db
		q = dc
		r = c
		s = dd
		t = g
		u = de
		v = d
		w = h
		x = e
		y = f
		z = D
		A = E
		B = F
		C = 20
		goto a
	}
	goto cj
cl:
	kU = *(*int32)(unsafe.Add(a, uint32(g+16)))
	fI = base.B2i32(kU < 0)
	bI = kU
	goto cm
cn:
	if fI != 0 {
		wn = *(*int32)(unsafe.Add(a, _consts[94]))
		bJ = base.B2i32(G != wn)
		goto co
	}
	kV = 0
	if bI < kV {
		fJ = kV
		goto U
	}
	kW = bI & 16777215
	wl = *(*int32)(unsafe.Add(a, _consts[91]))
	if wl <= kW {
		fJ = 0
		goto U
	}
	wm = *(*int32)(unsafe.Add(a, uint32(kW<<4)+uint32(_consts[92])))
	fJ = wm
U:
	X = fJ
	goto E
cp:
	kX = wo
	goto cq
cr:
	wp = m.G1
	if base.B2i32(wp == 0)|base.B2i32(i == 21) != 0 {
		goto gV
	}
	fP = bJ
gW:
	wV = m.G1
	if wV == 0 {
		X = fP
		goto E
	}
	k4 = fP
	goto cs
gV:
	fK = 0
	wq = m.G1
	if wq == 2 {
		goto gX
	}
	fL = fK
	kZ = fK
gY:
	wx = m.G1
	if wx != 0 {
		goto gZ
	}
	fM = 0
g0:
	wy = m.G1
	wz = m.G1
	if wz == 2 {
		goto g1
	}
	k0 = fK
g2:
	if base.B2i32(wy == 0)|base.B2i32(k0 == 0) != 0 {
		goto g3
	}
	fN = fL
g4:
	wI = m.G1
	if wI == 0 {
		goto g5
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	wU = m.G1
	if wU == 1 {
		l = j
		n = bJ
		o = bI
		p = fG
		q = J
		r = c
		s = G
		t = g
		u = fH
		v = d
		w = h
		x = e
		y = f
		z = O
		A = P
		B = Q
		C = 21
		goto a
	}
	fP = k3
	goto gW
gX:
	wr = m.G2
	ws = m.G2
	wt = *(*int32)(unsafe.Add(a, uint32(ws)))
	*(*int32)(unsafe.Add(a, uint32(wr))) = wt - 8
	wu = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(wu)))
	wv = *(*int32)(unsafe.Add(a, uint32(kY)))
	ww = *(*int32)(unsafe.Add(a, uint32(kY)+4))
	fL = ww
	kZ = wv
	goto gY
g6:
	wL = m.G2
	wM = *(*int32)(unsafe.Add(a, uint32(wL)))
	*(*int32)(unsafe.Add(a, uint32(wM))) = 0
	wN = m.G2
	wO = m.G2
	wP = *(*int32)(unsafe.Add(a, uint32(wO)))
	*(*int32)(unsafe.Add(a, uint32(wN))) = wP + 4
	wQ = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(wQ)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = fM
	*(*int32)(unsafe.Add(a, uint32(k2)+4)) = fL
	wR = m.G2
	wS = m.G2
	wT = *(*int32)(unsafe.Add(a, uint32(wS)))
	*(*int32)(unsafe.Add(a, uint32(wR))) = wT + 8
	k3 = 0
	goto V
gZ:
	fM = kZ
	goto g0
g1:
	wA = m.G2
	wB = m.G2
	wC = *(*int32)(unsafe.Add(a, uint32(wB)))
	*(*int32)(unsafe.Add(a, uint32(wA))) = wC - 4
	wD = m.G2
	wE = *(*int32)(unsafe.Add(a, uint32(wD)))
	wF = *(*int32)(unsafe.Add(a, uint32(wE)))
	k0 = wF
	goto g2
g3:
	m.StepsLeft = b - 1
	wG = Fn3583(m)
	a = m.M
	b = m.StepsLeft
	wH = m.G1
	if wH == 1 {
		goto g6
	}
	fN = wG
	goto g4
g5:
	if fN < 0 {
		fO = fM
		goto W
	}
	k1 = fN & 16777215
	wJ = *(*int32)(unsafe.Add(a, _consts[91]))
	if wJ <= k1 {
		fO = 0
		goto W
	}
	wK = *(*int32)(unsafe.Add(a, uint32(k1<<4)+uint32(_consts[92])))
	fO = wK
W:
	k3 = fO
	goto V
ct:
	wX = *(*int32)(unsafe.Add(a, _consts[95]))
	k5 = wX
	goto cu
cv:
	df = int32(*(*uint16)(unsafe.Add(a, uint32(g+68))))
	dg = 1
	bK = int32(uint32(df)>>8) & dg
	R = int32(uint32(df)>>6) & dg
	S = int32(uint32(df)>>5) & dg
	T = int32(uint32(df)>>7) & dg
	goto cw
cx:
	dh = 0
	w0 = m.G1
	if w0 == 2 {
		goto g7
	}
	an = d
	fQ = R
	fR = S
	fS = T
	fT = bK
	bL = dh
	k6 = dh
g8:
	xc = m.G1
	if xc == 2 {
		goto g9
	}
	fU = dh
ha:
	xj = m.G1
	if xj != 0 {
		goto hb
	}
	a5 = base.B2i32(an == 0)
hc:
	xk = m.G1
	if xk == 0 {
		goto hd
	}
	di = bL
	dj = a5
	k9 = dh
he:
	xm = m.G1
	if xm == 0 {
		goto hf
	}
hg:
	xn = m.G1
	lb = 0
	if base.B2i32(xn == lb)|base.B2i32(fU == lb) != 0 {
		goto hh
	}
hi:
	xp = m.G1
	if xp == 0 {
		goto hj
	}
hk:
	xq = m.G1
	if xq == 0 {
		goto hl
	}
	dk = di
	dl = dj
o:
	xv = m.G1
	if base.B2i32(xv == 0)|base.B2i32(fU == 1) != 0 {
		goto hm
	}
hn:
	xx = m.G1
	if xx == 0 {
		goto ho
	}
X:
	xH = m.G1
	if xH == 1 {
		l = j
		n = X
		o = bK
		p = R
		q = J
		r = c
		s = G
		t = S
		u = T
		v = d
		w = h
		x = e
		y = f
		z = O
		A = P
		B = Q
		C = 22
		goto a
	}
	goto cy
g7:
	w1 = m.G2
	w2 = m.G2
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)))
	*(*int32)(unsafe.Add(a, uint32(w1))) = w3 - 28
	w4 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(w4)))
	w5 = *(*int32)(unsafe.Add(a, uint32(aB)))
	w6 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	w7 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	w8 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	w9 = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	xa = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	xb = *(*int32)(unsafe.Add(a, uint32(aB)+24))
	an = w5
	fQ = w6
	fR = w7
	fS = w8
	fT = w9
	bL = xb
	k6 = xa
	goto g8
Y:
	xy = m.G2
	xz = *(*int32)(unsafe.Add(a, uint32(xy)))
	*(*int32)(unsafe.Add(a, uint32(xz))) = lk
	xA = m.G2
	xB = m.G2
	xC = *(*int32)(unsafe.Add(a, uint32(xB)))
	*(*int32)(unsafe.Add(a, uint32(xA))) = xC + 4
	xD = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(xD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = an
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = fQ
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = fR
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = fS
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = fT
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = lj
	*(*int32)(unsafe.Add(a, uint32(aC)+24)) = li
	xE = m.G2
	xF = m.G2
	xG = *(*int32)(unsafe.Add(a, uint32(xF)))
	*(*int32)(unsafe.Add(a, uint32(xE))) = xG + 28
	goto X
g9:
	xd = m.G2
	xe = m.G2
	xf = *(*int32)(unsafe.Add(a, uint32(xe)))
	*(*int32)(unsafe.Add(a, uint32(xd))) = xf - 4
	xg = m.G2
	xh = *(*int32)(unsafe.Add(a, uint32(xg)))
	xi = *(*int32)(unsafe.Add(a, uint32(xh)))
	fU = xi
	goto ha
hb:
	a5 = k6
	goto hc
hd:
	if a5 != 0 {
		dk = bL
		dl = a5
		goto o
	}
	if an&3 != 0 {
		dk = bL
		dl = a5
		goto o
	}
	xl = *(*int32)(unsafe.Add(a, uint32(an)))
	if xl&31 != 12 {
		dk = bL
		dl = a5
		goto o
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(an+16)))
	k8 = k7 & -2
	di = k7
	dj = k8
	k9 = k8
	goto he
hf:
	fV = k9
hp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fV == 18074364 {
		goto hk
	}
	la = *(*int32)(unsafe.Add(a, uint32(fV+52)))
	if la != 0 {
		fV = la
		goto hp
	}
	goto hg
hh:
	m.StepsLeft = b - 1
	Fn3988(m, dj, 18074364)
	a = m.M
	b = m.StepsLeft
	xo = m.G1
	if xo == 1 {
		li = di
		lj = dj
		lk = 0
		goto Y
	}
	goto hi
hj:
	base.Wasm_trap_unreachable()
	for {
	}
hl:
	lc = an + 20
	if di&1 != 0 {
		goto hq
	}
	xr = *(*int32)(unsafe.Add(a, uint32(lc)))
	ld = xr
hr:
	xs = *(*int32)(unsafe.Add(a, uint32(ld)))
	le = xs + 256
	xt = int32(*(*uint8)(unsafe.Add(a, uint32(le))))
	lf = 2
	lg = 1
	xu = xt&240 | (fT<<3&8 | (fS<<(uint(lf)%32)&4 | (fR<<(uint(lg)%32)&lf | fQ&lg)))
	*(*uint8)(unsafe.Add(a, uint32(le))) = uint8(xu)
	goto X
hq:
	ld = lc
	goto hr
hm:
	m.StepsLeft = b - 1
	Fn3989(m, an, 16828005)
	a = m.M
	b = m.StepsLeft
	lh = 1
	xw = m.G1
	if xw == lh {
		li = dk
		lj = dl
		lk = lh
		goto Y
	}
	goto hn
ho:
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	xJ = m.G1
	if xJ == 2 {
		goto hs
	}
	ll = H
	fW = H
	I = d
	ac = e
ht:
	xS = m.G1
	if xS == 2 {
		goto hu
	}
	ao = H
hv:
	xZ = m.G1
	if xZ == 0 {
		goto hw
	}
	bM = ll
hx:
	x1 = m.G1
	if bM != 0 {
		goto hy
	}
	lm = 1
hz:
	if lm != 0 {
		goto hA
	}
	aD = bM
hB:
	x6 = m.G1
	if x6 == 0 {
		goto hC
	}
	dn = fW
hD:
	x8 = m.G1
	if base.B2i32(x8 == 0)|base.B2i32(ao == 1) != 0 {
		goto hE
	}
	f4 = dn
hF:
	yU = m.G1
	if yU != 0 {
		goto hG
	}
	du = base.B2i32(f4 == 0)
hH:
	yV = m.G1
	if yV == 0 {
		goto hI
	}
	a7 = du
hJ:
	yX = m.G1
	if base.B2i32(yX == 0)|base.B2i32(ao == 2) != 0 {
		goto hK
	}
	Y = aD
hL:
	zq = m.G1
	if zq == 0 {
		goto hM
	}
	a8 = a7
hN:
	zr = m.G1
	if base.B2i32(zr == 0)|base.B2i32(ao == 3) != 0 {
		goto hO
	}
	bS = ac
hP:
	zu = m.G1
	if zu == 0 {
		goto hQ
	}
	f7 = Y
	bT = a8
	bU = bS
hR:
	zw = m.G1
	if zw == 0 {
		goto hS
	}
	f9 = f7
hT:
	zx = m.G1
	if base.B2i32(zx == 0)|base.B2i32(ao == 4) != 0 {
		goto hU
	}
hV:
	zz = m.G1
	if zz == 0 {
		goto hW
	}
	lL = f9
hX:
	zA = m.G1
	if zA == 0 {
		goto hY
	}
	gb = lL
	dx = I
hZ:
	zD = m.G1
	if base.B2i32(zD == 0)|base.B2i32(ao == 5) != 0 {
		goto h0
	}
h1:
	bV = gb
	bW = bT
	bX = dx
	bY = bU
e:
	Ab = m.G1
	if Ab == 0 {
		goto Z
	}
	dy = bV
	dz = bW
	bZ = bX
	dA = bY
p:
	Ac = m.G1
	if base.B2i32(Ac == 0)|base.B2i32(ao == 6) != 0 {
		goto h2
	}
h3:
	Ae = m.G1
	if Ae == 0 {
		goto h4
	}
Z:
	Ao = m.G1
	if Ao == 1 {
		l = j
		n = X
		o = bK
		p = R
		q = J
		r = c
		s = G
		t = S
		u = T
		v = d
		w = h
		x = e
		y = f
		z = O
		A = P
		B = Q
		C = 23
		goto a
	}
	goto cA
hs:
	xK = m.G2
	xL = m.G2
	xM = *(*int32)(unsafe.Add(a, uint32(xL)))
	*(*int32)(unsafe.Add(a, uint32(xK))) = xM - 16
	xN = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(xN)))
	xO = *(*int32)(unsafe.Add(a, uint32(dm)))
	xP = *(*int32)(unsafe.Add(a, uint32(dm)+8))
	xQ = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	xR = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	ll = xP
	fW = xQ
	I = xO
	ac = xR
	goto ht
b:
	Af = m.G2
	Ag = *(*int32)(unsafe.Add(a, uint32(Af)))
	*(*int32)(unsafe.Add(a, uint32(Ag))) = aJ
	Ah = m.G2
	Ai = m.G2
	Aj = *(*int32)(unsafe.Add(a, uint32(Ai)))
	*(*int32)(unsafe.Add(a, uint32(Ah))) = Aj + 4
	Ak = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(Ak)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = aH
	*(*int32)(unsafe.Add(a, uint32(dB)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(dB)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(dB)+12)) = aG
	Al = m.G2
	Am = m.G2
	An = *(*int32)(unsafe.Add(a, uint32(Am)))
	*(*int32)(unsafe.Add(a, uint32(Al))) = An + 16
	goto Z
hu:
	xT = m.G2
	xU = m.G2
	xV = *(*int32)(unsafe.Add(a, uint32(xU)))
	*(*int32)(unsafe.Add(a, uint32(xT))) = xV - 4
	xW = m.G2
	xX = *(*int32)(unsafe.Add(a, uint32(xW)))
	xY = *(*int32)(unsafe.Add(a, uint32(xX)))
	ao = xY
	goto hv
hw:
	x0 = *(*int32)(unsafe.Add(a, _consts[96]))
	bM = x0
	goto hx
hy:
	lm = x1
	goto hz
hA:
	x2 = m.G1
	ln = 0
	if base.B2i32(x2 == ln)|base.B2i32(ao == ln) != 0 {
		goto h5
	}
	fX = bM
h6:
	x5 = m.G1
	if x5 == 0 {
		goto h7
	}
h8:
	aD = fX
	goto hB
h5:
	m.StepsLeft = b - 1
	x3 = Fn7908(m, 16911911, 14)
	a = m.M
	b = m.StepsLeft
	x4 = m.G1
	if x4 == 1 {
		aF = bM
		aG = fW
		aH = I
		aI = ac
		aJ = 0
		goto b
	}
	fX = x3
	goto h6
h7:
	*(*int32)(unsafe.Add(a, _consts[96])) = fX
	goto h8
hC:
	x7 = *(*int32)(unsafe.Add(a, _consts[97]))
	dn = x7
	goto hD
hE:
	do = 0
	x9 = m.G1
	if x9 == 2 {
		goto h9
	}
	aE = dn
	bO = aD
	lo = do
	lp = do
	lq = do
ia:
	yj = m.G1
	if yj == 2 {
		goto ib
	}
	dp = do
ic:
	yq = m.G1
	if yq == 0 {
		goto id
	}
	bP = lo
	dq = lp
	bQ = lq
ie:
	ys = m.G1
	if dq != 0 {
		goto ig
	}
	lt = 1
ih:
	if lt == 0 {
		dt = bP
		goto q
	}
	yt = m.G1
	lu = 0
	if base.B2i32(yt == lu)|base.B2i32(dp == lu) != 0 {
		goto ii
	}
	dr = dq
ij:
	yw = m.G1
	if yw == 0 {
		goto ik
	}
	ds = bP
	fY = dr
il:
	yz = m.G1
	if yz == 0 {
		goto im
	}
	a6 = ds
in:
	yA = m.G1
	if base.B2i32(yA == 0)|base.B2i32(dp == 1) != 0 {
		goto io
	}
	fZ = fY
ip:
	yD = m.G1
	if fZ != 0 {
		goto iq
	}
	lw = 1
ir:
	if lw == 0 {
		f0 = a6
		goto aa
	}
	yE = m.G1
	if base.B2i32(yE == 0)|base.B2i32(dp == 2) != 0 {
		goto is
	}
	lx = aE
it:
	yH = m.G1
	if lx|yH == 0 {
		dt = a6
		goto q
	}
	f0 = a6
aa:
	yI = m.G1
	if yI != 0 {
		goto iu
	}
	ly = 6
iv:
	dt = ly
q:
	yJ = m.G1
	if yJ == 0 {
		goto iw
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	lA = 1
	yT = m.G1
	if yT == lA {
		aF = aD
		aG = dn
		aH = I
		aI = ac
		aJ = lA
		goto b
	}
	f4 = lz
	goto hF
h9:
	ya = m.G2
	yb = m.G2
	yc = *(*int32)(unsafe.Add(a, uint32(yb)))
	*(*int32)(unsafe.Add(a, uint32(ya))) = yc - 20
	yd = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(yd)))
	ye = *(*int32)(unsafe.Add(a, uint32(bN)))
	yf = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	yg = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	yh = *(*int32)(unsafe.Add(a, uint32(bN)+16))
	yi = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	aE = ye
	bO = yi
	lo = yf
	lp = yg
	lq = yh
	goto ia
r:
	yK = m.G2
	yL = *(*int32)(unsafe.Add(a, uint32(yK)))
	*(*int32)(unsafe.Add(a, uint32(yL))) = f3
	yM = m.G2
	yN = m.G2
	yO = *(*int32)(unsafe.Add(a, uint32(yN)))
	*(*int32)(unsafe.Add(a, uint32(yM))) = yO + 4
	yP = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(yP)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = aE
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = f1
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = f2
	*(*int32)(unsafe.Add(a, uint32(bR)+16)) = bQ
	yQ = m.G2
	yR = m.G2
	yS = *(*int32)(unsafe.Add(a, uint32(yR)))
	*(*int32)(unsafe.Add(a, uint32(yQ))) = yS + 20
	lz = 0
	goto ab
ib:
	yk = m.G2
	yl = m.G2
	ym = *(*int32)(unsafe.Add(a, uint32(yl)))
	*(*int32)(unsafe.Add(a, uint32(yk))) = ym - 4
	yn = m.G2
	yo = *(*int32)(unsafe.Add(a, uint32(yn)))
	yp = *(*int32)(unsafe.Add(a, uint32(yo)))
	dp = yp
	goto ic
id:
	yr = m.G0
	lr = yr - 16
	m.G0 = lr
	ls = 0
	bP = ls
	dq = base.B2i32(aE == ls)
	bQ = lr
	goto ie
ig:
	lt = ys
	goto ih
ii:
	m.StepsLeft = b - 1
	yu = Fn8517(m, aE, bO, bQ)
	a = m.M
	b = m.StepsLeft
	yv = m.G1
	if yv == 1 {
		f1 = bP
		f2 = dq
		f3 = 0
		goto r
	}
	dr = yu
	goto ij
ik:
	yx = base.B2i32(dr == 0)
	if dr == 0 {
		dt = bP
		goto q
	}
	yy = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	ds = base.B2i32(yy != 10)
	fY = yx
	goto il
im:
	if ds != 0 {
		f0 = ds
		goto aa
	}
	a6 = 0
	goto in
io:
	m.StepsLeft = b - 1
	yB = Fn8498(m, aE, bO, 0)
	a = m.M
	b = m.StepsLeft
	lv = 1
	yC = m.G1
	if yC == lv {
		f1 = a6
		f2 = fY
		f3 = lv
		goto r
	}
	fZ = yB
	goto ip
iq:
	lw = yD
	goto ir
is:
	m.StepsLeft = b - 1
	yF = Fn8496(m, aE, bO)
	a = m.M
	b = m.StepsLeft
	yG = m.G1
	if yG == 1 {
		f1 = a6
		f2 = fZ
		f3 = 2
		goto r
	}
	lx = yF
	goto it
iu:
	ly = f0
	goto iv
iw:
	m.G0 = bQ + 16
	lz = dt
	goto ab
hG:
	du = f4
	goto hH
hI:
	if du != 0 {
		bV = aD
		bW = du
		bX = I
		bY = ac
		goto e
	}
	yW = *(*int32)(unsafe.Add(a, _consts[97]))
	a7 = yW
	goto hJ
hK:
	yY = m.G1
	if yY == 2 {
		goto ix
	}
	dv = a7
	f5 = aD
iy:
	y5 = m.G1
	y6 = m.G1
	if y6 == 2 {
		goto iz
	}
	lC = 0
iA:
	if base.B2i32(y5 == 0)|base.B2i32(lC == 0) != 0 {
		goto iB
	}
	lE = dv
iC:
	zf = m.G1
	if zf == 0 {
		goto iD
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	zp = m.G1
	if zp == 1 {
		aF = aD
		aG = a7
		aH = I
		aI = ac
		aJ = 2
		goto b
	}
	Y = lG
	goto hL
ix:
	yZ = m.G2
	y0 = m.G2
	y1 = *(*int32)(unsafe.Add(a, uint32(y0)))
	*(*int32)(unsafe.Add(a, uint32(yZ))) = y1 - 8
	y2 = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(y2)))
	y3 = *(*int32)(unsafe.Add(a, uint32(lB)))
	y4 = *(*int32)(unsafe.Add(a, uint32(lB)+4))
	dv = y3
	f5 = y4
	goto iy
iE:
	zg = m.G2
	zh = *(*int32)(unsafe.Add(a, uint32(zg)))
	*(*int32)(unsafe.Add(a, uint32(zh))) = f6
	zi = m.G2
	zj = m.G2
	zk = *(*int32)(unsafe.Add(a, uint32(zj)))
	*(*int32)(unsafe.Add(a, uint32(zi))) = zk + 4
	zl = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(zl)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = dv
	*(*int32)(unsafe.Add(a, uint32(lF)+4)) = f5
	zm = m.G2
	zn = m.G2
	zo = *(*int32)(unsafe.Add(a, uint32(zn)))
	*(*int32)(unsafe.Add(a, uint32(zm))) = zo + 8
	lG = 0
	goto ac
iz:
	y7 = m.G2
	y8 = m.G2
	y9 = *(*int32)(unsafe.Add(a, uint32(y8)))
	*(*int32)(unsafe.Add(a, uint32(y7))) = y9 - 4
	za = m.G2
	zb = *(*int32)(unsafe.Add(a, uint32(za)))
	zc = *(*int32)(unsafe.Add(a, uint32(zb)))
	lC = zc
	goto iA
iB:
	lD = 1
	f6 = 0
	m.StepsLeft = b - 1
	zd = Fn8507(m, dv, f5, lD, f6, f6)
	a = m.M
	b = m.StepsLeft
	ze = m.G1
	if ze == lD {
		goto iE
	}
	lE = zd
	goto iC
iD:
	lG = lE
	goto ac
hM:
	if Y == 0 {
		bV = Y
		bW = a7
		bX = I
		bY = ac
		goto e
	}
	if Y&3 != 0 {
		bV = Y
		bW = a7
		bX = I
		bY = ac
		goto e
	}
	lH = *(*int32)(unsafe.Add(a, uint32(Y)))
	lI = base.B2i32(lH&31 != 8)
	if lH&31 != 8 {
		bV = Y
		bW = lI
		bX = I
		bY = ac
		goto e
	}
	a8 = lI
	goto hN
hO:
	m.StepsLeft = b - 1
	zs = Fn4744(m, Y, ac, 6)
	a = m.M
	b = m.StepsLeft
	zt = m.G1
	if zt == 1 {
		aF = Y
		aG = a8
		aH = I
		aI = ac
		aJ = 3
		goto b
	}
	bS = zs
	goto hP
hQ:
	if I == 0 {
		dy = Y
		dz = a8
		bZ = I
		dA = bS
		goto p
	}
	if I&3 != 0 {
		dy = Y
		dz = a8
		bZ = I
		dA = bS
		goto p
	}
	zv = *(*int32)(unsafe.Add(a, uint32(I)))
	if zv&31 != 12 {
		dy = Y
		dz = a8
		bZ = I
		dA = bS
		goto p
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(I+16)))
	lK = lJ & -2
	f7 = lK
	bT = lK
	bU = lJ
	goto hR
hS:
	dw = f7
iF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dw == 18074364 {
		lL = dw
		goto hX
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(dw+52)))
	if f8 != 0 {
		dw = f8
		goto iF
	}
	f9 = f8
	goto hT
hU:
	m.StepsLeft = b - 1
	Fn3988(m, bT, 18074364)
	a = m.M
	b = m.StepsLeft
	zy = m.G1
	if zy == 1 {
		aF = f9
		aG = bT
		aH = I
		aI = bU
		aJ = 4
		goto b
	}
	goto hV
hW:
	base.Wasm_trap_unreachable()
	for {
	}
hY:
	ga = I + 20
	if bU&1 != 0 {
		goto iG
	}
	zB = *(*int32)(unsafe.Add(a, uint32(ga)))
	lM = zB
iH:
	zC = *(*int32)(unsafe.Add(a, uint32(lM)))
	gb = ga
	dx = zC
	goto hZ
iG:
	lM = ga
	goto iH
h0:
	gc = 0
	zE = m.G1
	if zE == 2 {
		goto iI
	}
	ge = dx
	gf = gc
	gg = gc
iJ:
	zM = m.G1
	if zM == 2 {
		goto iK
	}
	gh = gc
iL:
	zT = m.G1
	lN = 0
	if base.B2i32(zT == lN)|base.B2i32(gh == lN) != 0 {
		goto iM
	}
	a9 = gf
iN:
	zW = m.G1
	if zW == 0 {
		goto iO
	}
iP:
	zX = m.G1
	if base.B2i32(zX == 0)|base.B2i32(gh == 1) != 0 {
		goto iQ
	}
	lQ = gg
iR:
	z0 = m.G1
	if z0 == 0 {
		goto iS
	}
ad:
	Aa = m.G1
	if Aa == 1 {
		aF = gb
		aG = bT
		aH = dx
		aI = bU
		aJ = 5
		goto b
	}
	goto h1
iI:
	zF = m.G2
	zG = m.G2
	zH = *(*int32)(unsafe.Add(a, uint32(zG)))
	*(*int32)(unsafe.Add(a, uint32(zF))) = zH - 12
	zI = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(zI)))
	zJ = *(*int32)(unsafe.Add(a, uint32(gd)))
	zK = *(*int32)(unsafe.Add(a, uint32(gd)+8))
	zL = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	ge = zJ
	gf = zL
	gg = zK
	goto iJ
ae:
	z1 = m.G2
	z2 = *(*int32)(unsafe.Add(a, uint32(z1)))
	*(*int32)(unsafe.Add(a, uint32(z2))) = lS
	z3 = m.G2
	z4 = m.G2
	z5 = *(*int32)(unsafe.Add(a, uint32(z4)))
	*(*int32)(unsafe.Add(a, uint32(z3))) = z5 + 4
	z6 = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(z6)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = ge
	*(*int32)(unsafe.Add(a, uint32(gi)+4)) = lR
	*(*int32)(unsafe.Add(a, uint32(gi)+8)) = gg
	z7 = m.G2
	z8 = m.G2
	z9 = *(*int32)(unsafe.Add(a, uint32(z8)))
	*(*int32)(unsafe.Add(a, uint32(z7))) = z9 + 12
	goto ad
iK:
	zN = m.G2
	zO = m.G2
	zP = *(*int32)(unsafe.Add(a, uint32(zO)))
	*(*int32)(unsafe.Add(a, uint32(zN))) = zP - 4
	zQ = m.G2
	zR = *(*int32)(unsafe.Add(a, uint32(zQ)))
	zS = *(*int32)(unsafe.Add(a, uint32(zR)))
	gh = zS
	goto iL
iM:
	lO = 1
	m.StepsLeft = b - 1
	zU = Fn4444(m, lO, 16)
	a = m.M
	b = m.StepsLeft
	zV = m.G1
	if zV == lO {
		lR = gf
		lS = 0
		goto ae
	}
	a9 = zU
	goto iN
iO:
	*(*int64)(unsafe.Add(a, uint32(a9)+8)) = 42949672960
	goto iP
iQ:
	m.StepsLeft = b - 1
	zY = Fn4444(m, 10, 4)
	a = m.M
	b = m.StepsLeft
	lP = 1
	zZ = m.G1
	if zZ == lP {
		lR = a9
		lS = lP
		goto ae
	}
	lQ = zY
	goto iR
iS:
	*(*int32)(unsafe.Add(a, uint32(a9))) = 2
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = lQ
	*(*int32)(unsafe.Add(a, uint32(ge+264))) = a9
	goto ad
h2:
	m.StepsLeft = b - 1
	Fn3989(m, bZ, 16828005)
	a = m.M
	b = m.StepsLeft
	Ad = m.G1
	if Ad == 1 {
		aF = dy
		aG = dz
		aH = bZ
		aI = dA
		aJ = 6
		goto b
	}
	goto h3
h4:
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	b0 = bK
	goto cC
cD:
	lT = Ap
	goto cE
cF:
	Ar = m.G1
	if base.B2i32(Ar == 0)|base.B2i32(i == 24) != 0 {
		goto iT
	}
	ba = b0
iU:
	AX = m.G1
	if base.B2i32(AX == 0)|base.B2i32(i == 25) != 0 {
		goto iV
	}
	dF = j
iW:
	Bx = m.G1
	if base.B2i32(Bx == 0)|base.B2i32(i == 26) != 0 {
		goto iX
	}
	gs = ba
iY:
	BA = m.G1
	if BA == 0 {
		dX = dF
		dY = X
		ca = gs
		goto i
	}
	Z = dF
	gt = gs
	goto cG
iT:
	dC = 0
	As = m.G1
	if As == 2 {
		goto iZ
	}
	dD = dC
	gk = dC
	lU = dC
i0:
	AA = m.G1
	if AA == 2 {
		goto i1
	}
	lV = dC
i2:
	AH = m.G1
	if AH == 0 {
		goto i3
	}
	gl = lU
i4:
	AJ = m.G1
	lW = 0
	if base.B2i32(AJ == lW)|base.B2i32(lV == lW) != 0 {
		goto i5
	}
	lY = dD
i6:
	AM = m.G1
	if AM == 0 {
		goto i7
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	AW = m.G1
	if AW == 1 {
		l = j
		n = X
		o = b0
		p = R
		q = J
		r = c
		s = G
		t = S
		u = T
		v = d
		w = h
		x = e
		y = f
		z = O
		A = P
		B = Q
		C = 24
		goto a
	}
	ba = lZ
	goto iU
iZ:
	At = m.G2
	Au = m.G2
	Av = *(*int32)(unsafe.Add(a, uint32(Au)))
	*(*int32)(unsafe.Add(a, uint32(At))) = Av - 12
	Aw = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(Aw)))
	Ax = *(*int32)(unsafe.Add(a, uint32(gj)))
	Ay = *(*int32)(unsafe.Add(a, uint32(gj)+4))
	Az = *(*int32)(unsafe.Add(a, uint32(gj)+8))
	dD = Ax
	gk = Ay
	lU = Az
	goto i0
i8:
	AN = m.G2
	AO = *(*int32)(unsafe.Add(a, uint32(AN)))
	*(*int32)(unsafe.Add(a, uint32(AO))) = lX
	AP = m.G2
	AQ = m.G2
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)))
	*(*int32)(unsafe.Add(a, uint32(AP))) = AR + 4
	AS = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(AS)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = dD
	*(*int32)(unsafe.Add(a, uint32(gm)+4)) = gk
	*(*int32)(unsafe.Add(a, uint32(gm)+8)) = gl
	AT = m.G2
	AU = m.G2
	AV = *(*int32)(unsafe.Add(a, uint32(AU)))
	*(*int32)(unsafe.Add(a, uint32(AT))) = AV + 12
	lZ = 0
	goto af
i1:
	AB = m.G2
	AC = m.G2
	AD = *(*int32)(unsafe.Add(a, uint32(AC)))
	*(*int32)(unsafe.Add(a, uint32(AB))) = AD - 4
	AE = m.G2
	AF = *(*int32)(unsafe.Add(a, uint32(AE)))
	AG = *(*int32)(unsafe.Add(a, uint32(AF)))
	lV = AG
	goto i2
i3:
	AI = *(*int32)(unsafe.Add(a, _consts[90]))
	gl = AI
	goto i4
i5:
	lX = 0
	m.StepsLeft = b - 1
	AK = Fn7521(m, gl, dD, gk, lX)
	a = m.M
	b = m.StepsLeft
	AL = m.G1
	if AL == 1 {
		goto i8
	}
	lY = AK
	goto i6
i7:
	lZ = lY
	goto af
iV:
	AY = m.G1
	if AY == 2 {
		goto i9
	}
	b1 = ba
	b2 = X
ja:
	A5 = m.G1
	if A5 == 2 {
		goto jb
	}
	gn = 0
jc:
	Bc = m.G1
	if b2 != 0 {
		goto jd
	}
	l2 = 1
je:
	if l2 != 0 {
		goto jf
	}
	dE = b1
jg:
	Bh = m.G1
	if Bh == 0 {
		goto jh
	}
	gq = b2
ji:
	Bj = m.G1
	if base.B2i32(Bj == 0)|base.B2i32(gn == 1) != 0 {
		goto jj
	}
	l6 = dE
jk:
	Bm = m.G1
	if Bm == 0 {
		goto jl
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Bw = m.G1
	if Bw == 1 {
		l = j
		n = X
		o = ba
		p = R
		q = J
		r = c
		s = G
		t = S
		u = T
		v = d
		w = h
		x = e
		y = f
		z = O
		A = P
		B = Q
		C = 25
		goto a
	}
	dF = gr
	goto iW
i9:
	AZ = m.G2
	A0 = m.G2
	A1 = *(*int32)(unsafe.Add(a, uint32(A0)))
	*(*int32)(unsafe.Add(a, uint32(AZ))) = A1 - 8
	A2 = m.G2
	l1 = *(*int32)(unsafe.Add(a, uint32(A2)))
	A3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	A4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b1 = A3
	b2 = A4
	goto ja
ag:
	Bn = m.G2
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)))
	*(*int32)(unsafe.Add(a, uint32(Bo))) = l9
	Bp = m.G2
	Bq = m.G2
	Br = *(*int32)(unsafe.Add(a, uint32(Bq)))
	*(*int32)(unsafe.Add(a, uint32(Bp))) = Br + 4
	Bs = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(Bs)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = l7
	*(*int32)(unsafe.Add(a, uint32(ma)+4)) = l8
	Bt = m.G2
	Bu = m.G2
	Bv = *(*int32)(unsafe.Add(a, uint32(Bu)))
	*(*int32)(unsafe.Add(a, uint32(Bt))) = Bv + 8
	gr = 0
	goto s
jb:
	A6 = m.G2
	A7 = m.G2
	A8 = *(*int32)(unsafe.Add(a, uint32(A7)))
	*(*int32)(unsafe.Add(a, uint32(A6))) = A8 - 4
	A9 = m.G2
	Ba = *(*int32)(unsafe.Add(a, uint32(A9)))
	Bb = *(*int32)(unsafe.Add(a, uint32(Ba)))
	gn = Bb
	goto jc
jd:
	l2 = Bc
	goto je
jf:
	Bd = m.G1
	l3 = 0
	if base.B2i32(Bd == l3)|base.B2i32(gn == l3) != 0 {
		goto jm
	}
	gp = b1
jn:
	Bg = m.G1
	if Bg == 0 {
		goto jo
	}
	dE = gp
	goto jg
jm:
	l4 = 0
	m.StepsLeft = b - 1
	Be = Fn3566(m, b1, l4)
	a = m.M
	b = m.StepsLeft
	Bf = m.G1
	if Bf == 1 {
		l7 = b1
		l8 = b2
		l9 = l4
		goto ag
	}
	gp = Be
	goto jn
jo:
	gr = gp
	goto s
jh:
	Bi = *(*int32)(unsafe.Add(a, uint32(b2+68)))
	gq = Bi & 16777215
	goto ji
jj:
	m.StepsLeft = b - 1
	Bk = Fn3566(m, dE, gq)
	a = m.M
	b = m.StepsLeft
	l5 = 1
	Bl = m.G1
	if Bl == l5 {
		l7 = dE
		l8 = gq
		l9 = l5
		goto ag
	}
	l6 = Bk
	goto jk
jl:
	gr = l6
	goto s
iX:
	m.StepsLeft = b - 1
	By = Fn7214(m, d, e, ba, J)
	a = m.M
	b = m.StepsLeft
	Bz = m.G1
	if Bz == 1 {
		l = dF
		n = X
		o = ba
		p = R
		q = J
		r = c
		s = G
		t = S
		u = T
		v = d
		w = h
		x = e
		y = f
		z = O
		A = P
		B = Q
		C = 26
		goto a
	}
	gs = By
	goto iY
cH:
	mb = 0
	BC = m.G1
	if BC == 2 {
		goto jp
	}
	dG = X
	md = mb
jq:
	BJ = m.G1
	if BJ == 2 {
		goto jr
	}
	me = mb
js:
	BQ = m.G1
	if BQ == 0 {
		goto jt
	}
	b3 = md
ju:
	BS = m.G1
	if BS == 0 {
		goto jv
	}
	gw = dG
jw:
	BV = m.G1
	mi = 0
	if base.B2i32(BV == mi)|base.B2i32(me == mi) != 0 {
		goto jx
	}
jy:
	BX = m.G1
	if BX == 0 {
		goto jz
	}
	gx = gw
ah:
	BY = m.G1
	if BY == 0 {
		goto jA
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	B8 = m.G1
	if B8 == 1 {
		l = Z
		n = X
		o = gt
		p = R
		q = J
		r = c
		s = G
		t = S
		u = T
		v = d
		w = h
		x = e
		y = f
		z = O
		A = P
		B = Q
		C = 27
		goto a
	}
	bb = mk
	goto cI
jp:
	BD = m.G2
	BE = m.G2
	BF = *(*int32)(unsafe.Add(a, uint32(BE)))
	*(*int32)(unsafe.Add(a, uint32(BD))) = BF - 8
	BG = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(BG)))
	BH = *(*int32)(unsafe.Add(a, uint32(mc)))
	BI = *(*int32)(unsafe.Add(a, uint32(mc)+4))
	dG = BH
	md = BI
	goto jq
jB:
	BZ = m.G2
	B0 = *(*int32)(unsafe.Add(a, uint32(BZ)))
	*(*int32)(unsafe.Add(a, uint32(B0))) = 0
	B1 = m.G2
	B2 = m.G2
	B3 = *(*int32)(unsafe.Add(a, uint32(B2)))
	*(*int32)(unsafe.Add(a, uint32(B1))) = B3 + 4
	B4 = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(B4)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = gw
	*(*int32)(unsafe.Add(a, uint32(mj)+4)) = b3
	B5 = m.G2
	B6 = m.G2
	B7 = *(*int32)(unsafe.Add(a, uint32(B6)))
	*(*int32)(unsafe.Add(a, uint32(B5))) = B7 + 8
	mk = 0
	goto ai
jr:
	BK = m.G2
	BL = m.G2
	BM = *(*int32)(unsafe.Add(a, uint32(BL)))
	*(*int32)(unsafe.Add(a, uint32(BK))) = BM - 4
	BN = m.G2
	BO = *(*int32)(unsafe.Add(a, uint32(BN)))
	BP = *(*int32)(unsafe.Add(a, uint32(BO)))
	me = BP
	goto js
jt:
	BR = m.G0
	mf = BR - 16
	m.G0 = mf
	b3 = mf
	goto ju
jv:
	if dG == 0 {
		goto jC
	}
	BT = *(*int32)(unsafe.Add(a, uint32(dG+68)))
	gu = BT & 16777215
	mg = base.B2i32(255 < uint32(gu))
	if mg == 0 {
		goto jD
	}
	mh = mg
jE:
	*(*int32)(unsafe.Add(a, uint32(b3))) = gu
	gw = mh
	goto jw
jC:
	gx = 2
	goto ah
jD:
	BU = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	gv = Fn3056(m, BU, gu)
	a = m.M
	b = m.StepsLeft
	if gv != 2 {
		gx = gv
		goto ah
	}
	mh = gv
	goto jE
jx:
	m.StepsLeft = b - 1
	Fn3982(m, 16795082, b3)
	a = m.M
	b = m.StepsLeft
	BW = m.G1
	if BW == 1 {
		goto jB
	}
	goto jy
jz:
	base.Wasm_trap_unreachable()
	for {
	}
jA:
	m.G0 = b3 + 16
	mk = gx
	goto ai
cJ:
	ml = 0
	Ca = m.G1
	if Ca == 2 {
		goto jF
	}
	dH = 16956942
	gz = 1
	mm = ml
jG:
	Ci = m.G1
	if Ci == 2 {
		goto jH
	}
	mn = ml
jI:
	Cp = m.G1
	if Cp == 0 {
		goto jJ
	}
	gA = mm
jK:
	Cr = m.G1
	mo = 0
	if base.B2i32(Cr == mo)|base.B2i32(mn == mo) != 0 {
		goto jL
	}
	mq = dH
jM:
	Cu = m.G1
	if Cu == 0 {
		goto jN
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	CE = m.G1
	if CE == 1 {
		l = Z
		n = X
		o = bb
		p = R
		q = J
		r = c
		s = G
		t = S
		u = T
		v = d
		w = h
		x = e
		y = f
		z = O
		A = P
		B = Q
		C = 28
		goto a
	}
	gC = mr
	goto cK
jF:
	Cb = m.G2
	Cc = m.G2
	Cd = *(*int32)(unsafe.Add(a, uint32(Cc)))
	*(*int32)(unsafe.Add(a, uint32(Cb))) = Cd - 12
	Ce = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(Ce)))
	Cf = *(*int32)(unsafe.Add(a, uint32(gy)))
	Cg = *(*int32)(unsafe.Add(a, uint32(gy)+4))
	Ch = *(*int32)(unsafe.Add(a, uint32(gy)+8))
	dH = Cf
	gz = Cg
	mm = Ch
	goto jG
jO:
	Cv = m.G2
	Cw = *(*int32)(unsafe.Add(a, uint32(Cv)))
	*(*int32)(unsafe.Add(a, uint32(Cw))) = mp
	Cx = m.G2
	Cy = m.G2
	Cz = *(*int32)(unsafe.Add(a, uint32(Cy)))
	*(*int32)(unsafe.Add(a, uint32(Cx))) = Cz + 4
	CA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(CA)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = dH
	*(*int32)(unsafe.Add(a, uint32(gB)+4)) = gz
	*(*int32)(unsafe.Add(a, uint32(gB)+8)) = gA
	CB = m.G2
	CC = m.G2
	CD = *(*int32)(unsafe.Add(a, uint32(CC)))
	*(*int32)(unsafe.Add(a, uint32(CB))) = CD + 12
	mr = 0
	goto aj
jH:
	Cj = m.G2
	Ck = m.G2
	Cl = *(*int32)(unsafe.Add(a, uint32(Ck)))
	*(*int32)(unsafe.Add(a, uint32(Cj))) = Cl - 4
	Cm = m.G2
	Cn = *(*int32)(unsafe.Add(a, uint32(Cm)))
	Co = *(*int32)(unsafe.Add(a, uint32(Cn)))
	mn = Co
	goto jI
jJ:
	Cq = *(*int32)(unsafe.Add(a, _consts[90]))
	gA = Cq
	goto jK
jL:
	mp = 0
	m.StepsLeft = b - 1
	Cs = Fn7521(m, gA, dH, gz, mp)
	a = m.M
	b = m.StepsLeft
	Ct = m.G1
	if Ct == 1 {
		goto jO
	}
	mq = Cs
	goto jM
jN:
	mr = mq
	goto aj
cL:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gC
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bb
	dI = c + 16
	goto cM
cN:
	m.StepsLeft = b - 1
	CH = Fn8594(m, G, h, 2, dI)
	a = m.M
	b = m.StepsLeft
	CI = m.G1
	if CI == 1 {
		l = Z
		n = dI
		o = bb
		p = R
		q = J
		r = c
		s = G
		t = S
		u = T
		v = d
		w = h
		x = e
		y = f
		z = O
		A = P
		B = Q
		C = 29
		goto a
	}
	dJ = CH
	goto cO
cP:
	m.StepsLeft = b - 1
	CK = Fn7209(m, d, e, G, J)
	a = m.M
	b = m.StepsLeft
	CL = m.G1
	if CL == 1 {
		l = Z
		n = dJ
		o = bb
		p = R
		q = J
		r = c
		s = G
		t = S
		u = T
		v = d
		w = h
		x = e
		y = f
		z = O
		A = P
		B = Q
		C = 30
		goto a
	}
	ap = CK
	goto cQ
cR:
	dK = 0
	CN = m.G1
	if CN == 2 {
		goto jP
	}
	ad = d
	b4 = dK
	ms = dK
jQ:
	CV = m.G1
	if CV == 2 {
		goto jR
	}
	dL = dK
jS:
	C2 = m.G1
	if C2 != 0 {
		goto jT
	}
	bc = base.B2i32(ad == 0)
jU:
	C3 = m.G1
	if C3 == 0 {
		goto jV
	}
	b5 = b4
	b6 = bc
	mv = dK
jW:
	C5 = m.G1
	if C5 == 0 {
		goto jX
	}
jY:
	C6 = m.G1
	mx = 0
	if base.B2i32(C6 == mx)|base.B2i32(dL == mx) != 0 {
		goto jZ
	}
j0:
	C8 = m.G1
	if C8 == 0 {
		goto j1
	}
j2:
	C9 = m.G1
	if C9 == 0 {
		goto j3
	}
	dM = ad
j4:
	Dd = m.G1
	if base.B2i32(Dd == 0)|base.B2i32(dL == 1) != 0 {
		goto j5
	}
	gJ = dM
j6:
	DL = m.G1
	if DL == 0 {
		mL = gJ
		goto ak
	}
	b8 = gJ
	dO = b5
	dP = b6
t:
	DM = m.G1
	if base.B2i32(DM == 0)|base.B2i32(dL == 2) != 0 {
		goto j7
	}
j8:
	DO = m.G1
	if DO == 0 {
		goto j9
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	DY = m.G1
	if DY == 1 {
		l = Z
		n = dJ
		o = ap
		p = R
		q = J
		r = c
		s = G
		t = S
		u = T
		v = d
		w = h
		x = e
		y = f
		z = O
		A = P
		B = Q
		C = 31
		goto a
	}
	dQ = mL
	goto cS
jP:
	CO = m.G2
	CP = m.G2
	CQ = *(*int32)(unsafe.Add(a, uint32(CP)))
	*(*int32)(unsafe.Add(a, uint32(CO))) = CQ - 12
	CR = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(CR)))
	CS = *(*int32)(unsafe.Add(a, uint32(gD)))
	CT = *(*int32)(unsafe.Add(a, uint32(gD)+4))
	CU = *(*int32)(unsafe.Add(a, uint32(gD)+8))
	ad = CS
	b4 = CU
	ms = CT
	goto jQ
u:
	DP = m.G2
	DQ = *(*int32)(unsafe.Add(a, uint32(DP)))
	*(*int32)(unsafe.Add(a, uint32(DQ))) = gN
	DR = m.G2
	DS = m.G2
	DT = *(*int32)(unsafe.Add(a, uint32(DS)))
	*(*int32)(unsafe.Add(a, uint32(DR))) = DT + 4
	DU = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(DU)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gK
	*(*int32)(unsafe.Add(a, uint32(gO)+4)) = gM
	*(*int32)(unsafe.Add(a, uint32(gO)+8)) = gL
	DV = m.G2
	DW = m.G2
	DX = *(*int32)(unsafe.Add(a, uint32(DW)))
	*(*int32)(unsafe.Add(a, uint32(DV))) = DX + 12
	mL = 0
	goto ak
jR:
	CW = m.G2
	CX = m.G2
	CY = *(*int32)(unsafe.Add(a, uint32(CX)))
	*(*int32)(unsafe.Add(a, uint32(CW))) = CY - 4
	CZ = m.G2
	C0 = *(*int32)(unsafe.Add(a, uint32(CZ)))
	C1 = *(*int32)(unsafe.Add(a, uint32(C0)))
	dL = C1
	goto jS
jT:
	bc = ms
	goto jU
jV:
	if bc != 0 {
		b8 = ad
		dO = b4
		dP = bc
		goto t
	}
	if ad&3 != 0 {
		b8 = ad
		dO = b4
		dP = bc
		goto t
	}
	C4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if C4&31 != 12 {
		b8 = ad
		dO = b4
		dP = bc
		goto t
	}
	mt = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	mu = mt & -2
	b5 = mt
	b6 = mu
	mv = mu
	goto jW
jX:
	gE = mv
ka:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gE == 18074364 {
		goto j2
	}
	mw = *(*int32)(unsafe.Add(a, uint32(gE+52)))
	if mw != 0 {
		gE = mw
		goto ka
	}
	goto jY
jZ:
	m.StepsLeft = b - 1
	Fn3988(m, b6, 18074364)
	a = m.M
	b = m.StepsLeft
	C7 = m.G1
	if C7 == 1 {
		gK = ad
		gL = b5
		gM = b6
		gN = 0
		goto u
	}
	goto j0
j1:
	base.Wasm_trap_unreachable()
	for {
	}
j3:
	my = ad + 20
	if b5&1 != 0 {
		goto kb
	}
	Da = *(*int32)(unsafe.Add(a, uint32(my)))
	mz = Da
kc:
	Db = *(*int32)(unsafe.Add(a, uint32(mz)))
	Dc = *(*int32)(unsafe.Add(a, uint32(Db+156)))
	dM = Dc
	goto j4
kb:
	mz = my
	goto kc
j5:
	mA = 0
	De = m.G1
	if De == 2 {
		goto kd
	}
	dN = dM
	mC = mA
ke:
	Dl = m.G1
	if Dl == 2 {
		goto kf
	}
	mD = mA
kg:
	Ds = m.G1
	if Ds == 0 {
		goto kh
	}
	b7 = mC
ki:
	Du = m.G1
	if Du == 0 {
		goto kj
	}
	gH = dN
kk:
	Dx = m.G1
	mH = 0
	if base.B2i32(Dx == mH)|base.B2i32(mD == mH) != 0 {
		goto kl
	}
km:
	Dz = m.G1
	if Dz == 0 {
		goto kn
	}
	gI = gH
al:
	DA = m.G1
	if DA == 0 {
		goto ko
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	mK = 1
	DK = m.G1
	if DK == mK {
		gK = dM
		gL = b5
		gM = b6
		gN = mK
		goto u
	}
	gJ = mJ
	goto j6
kd:
	Df = m.G2
	Dg = m.G2
	Dh = *(*int32)(unsafe.Add(a, uint32(Dg)))
	*(*int32)(unsafe.Add(a, uint32(Df))) = Dh - 8
	Di = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(Di)))
	Dj = *(*int32)(unsafe.Add(a, uint32(mB)))
	Dk = *(*int32)(unsafe.Add(a, uint32(mB)+4))
	dN = Dj
	mC = Dk
	goto ke
kp:
	DB = m.G2
	DC = *(*int32)(unsafe.Add(a, uint32(DB)))
	*(*int32)(unsafe.Add(a, uint32(DC))) = 0
	DD = m.G2
	DE = m.G2
	DF = *(*int32)(unsafe.Add(a, uint32(DE)))
	*(*int32)(unsafe.Add(a, uint32(DD))) = DF + 4
	DG = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(DG)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = gH
	*(*int32)(unsafe.Add(a, uint32(mI)+4)) = b7
	DH = m.G2
	DI = m.G2
	DJ = *(*int32)(unsafe.Add(a, uint32(DI)))
	*(*int32)(unsafe.Add(a, uint32(DH))) = DJ + 8
	mJ = 0
	goto am
kf:
	Dm = m.G2
	Dn = m.G2
	Do = *(*int32)(unsafe.Add(a, uint32(Dn)))
	*(*int32)(unsafe.Add(a, uint32(Dm))) = Do - 4
	Dp = m.G2
	Dq = *(*int32)(unsafe.Add(a, uint32(Dp)))
	Dr = *(*int32)(unsafe.Add(a, uint32(Dq)))
	mD = Dr
	goto kg
kh:
	Dt = m.G0
	mE = Dt - 16
	m.G0 = mE
	b7 = mE
	goto ki
kj:
	if dN == 0 {
		goto kq
	}
	Dv = *(*int32)(unsafe.Add(a, uint32(dN+68)))
	gF = Dv & 16777215
	mF = base.B2i32(255 < uint32(gF))
	if mF == 0 {
		goto kr
	}
	mG = mF
ks:
	*(*int32)(unsafe.Add(a, uint32(b7))) = gF
	gH = mG
	goto kk
kq:
	gI = 2
	goto al
kr:
	Dw = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	gG = Fn3056(m, Dw, gF)
	a = m.M
	b = m.StepsLeft
	if gG != 2 {
		gI = gG
		goto al
	}
	mG = gG
	goto ks
kl:
	m.StepsLeft = b - 1
	Fn3982(m, 16795082, b7)
	a = m.M
	b = m.StepsLeft
	Dy = m.G1
	if Dy == 1 {
		goto kp
	}
	goto km
kn:
	base.Wasm_trap_unreachable()
	for {
	}
ko:
	m.G0 = b7 + 16
	mJ = gI
	goto am
j7:
	m.StepsLeft = b - 1
	Fn3989(m, b8, 16828005)
	a = m.M
	b = m.StepsLeft
	DN = m.G1
	if DN == 1 {
		gK = b8
		gL = dO
		gM = dP
		gN = 2
		goto u
	}
	goto j8
j9:
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	*(*int32)(unsafe.Add(a, uint32(c))) = dQ
	goto cU
cV:
	mM = 1
	m.StepsLeft = b - 1
	D1 = Fn8594(m, G, h, mM, c)
	a = m.M
	b = m.StepsLeft
	D2 = m.G1
	if D2 == mM {
		l = Z
		n = dQ
		o = ap
		p = R
		q = J
		r = c
		s = G
		t = S
		u = T
		v = d
		w = h
		x = e
		y = f
		z = O
		A = P
		B = Q
		C = 32
		goto a
	}
	mN = D1
	goto cW
cX:
	mO = base.B2i32(f == 0)
	if f == 0 {
		dX = Z
		dY = mO
		ca = ap
		goto i
	}
	gP = mO
	goto cY
cZ:
	dR = 0
	D5 = m.G1
	if D5 == 2 {
		goto kt
	}
	aq = d
	mP = dR
	b9 = dR
ku:
	Ed = m.G1
	if Ed == 2 {
		goto kv
	}
	gR = dR
kw:
	Ek = m.G1
	if Ek != 0 {
		goto kx
	}
	bd = base.B2i32(aq == 0)
ky:
	El = m.G1
	if El == 0 {
		goto kz
	}
	dS = bd
	mS = dR
	dT = b9
kA:
	En = m.G1
	if En == 0 {
		goto kB
	}
kC:
	Eo = m.G1
	mU = 0
	if base.B2i32(Eo == mU)|base.B2i32(gR == mU) != 0 {
		goto kD
	}
kE:
	Eq = m.G1
	if Eq == 0 {
		goto kF
	}
kG:
	Er = m.G1
	if Er == 0 {
		goto kH
	}
	dU = dS
	dV = dT
v:
	Ev = m.G1
	if base.B2i32(Ev == 0)|base.B2i32(gR == 1) != 0 {
		goto kI
	}
kJ:
	Ex = m.G1
	if Ex == 0 {
		goto kK
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	EH = m.G1
	if EH == 1 {
		l = Z
		n = gP
		o = ap
		p = R
		q = J
		r = c
		s = G
		t = S
		u = T
		v = d
		w = h
		x = e
		y = f
		z = O
		A = P
		B = Q
		C = 33
		goto a
	}
	dW = m2
	goto c0
kt:
	D6 = m.G2
	D7 = m.G2
	D8 = *(*int32)(unsafe.Add(a, uint32(D7)))
	*(*int32)(unsafe.Add(a, uint32(D6))) = D8 - 12
	D9 = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(D9)))
	Ea = *(*int32)(unsafe.Add(a, uint32(gQ)))
	Eb = *(*int32)(unsafe.Add(a, uint32(gQ)+4))
	Ec = *(*int32)(unsafe.Add(a, uint32(gQ)+8))
	aq = Ea
	mP = Eb
	b9 = Ec
	goto ku
ao:
	Ey = m.G2
	Ez = *(*int32)(unsafe.Add(a, uint32(Ey)))
	*(*int32)(unsafe.Add(a, uint32(Ez))) = m1
	EA = m.G2
	EB = m.G2
	EC = *(*int32)(unsafe.Add(a, uint32(EB)))
	*(*int32)(unsafe.Add(a, uint32(EA))) = EC + 4
	ED = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(ED)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = aq
	*(*int32)(unsafe.Add(a, uint32(gT)+4)) = mZ
	*(*int32)(unsafe.Add(a, uint32(gT)+8)) = m0
	EE = m.G2
	EF = m.G2
	EG = *(*int32)(unsafe.Add(a, uint32(EF)))
	*(*int32)(unsafe.Add(a, uint32(EE))) = EG + 12
	m2 = 0
	goto an
kv:
	Ee = m.G2
	Ef = m.G2
	Eg = *(*int32)(unsafe.Add(a, uint32(Ef)))
	*(*int32)(unsafe.Add(a, uint32(Ee))) = Eg - 4
	Eh = m.G2
	Ei = *(*int32)(unsafe.Add(a, uint32(Eh)))
	Ej = *(*int32)(unsafe.Add(a, uint32(Ei)))
	gR = Ej
	goto kw
kx:
	bd = mP
	goto ky
kz:
	if bd != 0 {
		dU = bd
		dV = b9
		goto v
	}
	if aq&3 != 0 {
		dU = bd
		dV = b9
		goto v
	}
	Em = *(*int32)(unsafe.Add(a, uint32(aq)))
	if Em&31 != 12 {
		dU = bd
		dV = b9
		goto v
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(aq+16)))
	mR = mQ & -2
	dS = mR
	mS = mR
	dT = mQ
	goto kA
kB:
	gS = mS
kL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gS == 18074364 {
		goto kG
	}
	mT = *(*int32)(unsafe.Add(a, uint32(gS+52)))
	if mT != 0 {
		gS = mT
		goto kL
	}
	goto kC
kD:
	m.StepsLeft = b - 1
	Fn3988(m, dS, 18074364)
	a = m.M
	b = m.StepsLeft
	Ep = m.G1
	if Ep == 1 {
		mZ = dS
		m0 = dT
		m1 = 0
		goto ao
	}
	goto kE
kF:
	base.Wasm_trap_unreachable()
	for {
	}
kH:
	mV = aq + 20
	if dT&1 != 0 {
		goto kM
	}
	Es = *(*int32)(unsafe.Add(a, uint32(mV)))
	mW = Es
kN:
	Et = *(*int32)(unsafe.Add(a, uint32(mW)))
	Eu = int32(*(*uint16)(unsafe.Add(a, uint32(Et+240))))
	if int32(uint32(Eu)>>7)&1 != 0 {
		goto kO
	}
	mX = 0
kP:
	m2 = mX
	goto an
kM:
	mW = mV
	goto kN
kO:
	mX = 6
	goto kP
kI:
	m.StepsLeft = b - 1
	Fn3989(m, aq, 16828005)
	a = m.M
	b = m.StepsLeft
	mY = 1
	Ew = m.G1
	if Ew == mY {
		mZ = dU
		m0 = dV
		m1 = mY
		goto ao
	}
	goto kJ
kK:
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	m3 = base.B2i32(dW == 0)
	if dW == 0 {
		dX = Z
		dY = m3
		ca = ap
		goto i
	}
	gU = m3
	goto c2
c3:
	m4 = 0
	EK = m.G1
	if EK == 2 {
		goto kQ
	}
	gW = 16936269
	gX = G
	m5 = m4
kR:
	ES = m.G1
	if ES == 2 {
		goto kS
	}
	m6 = m4
kT:
	EZ = m.G1
	if EZ == 0 {
		goto kU
	}
	gY = m5
kV:
	E1 = m.G1
	m7 = 0
	if base.B2i32(E1 == m7)|base.B2i32(m6 == m7) != 0 {
		goto kW
	}
ap:
	Fc = m.G1
	if Fc == 1 {
		l = Z
		n = gU
		o = ap
		p = R
		q = J
		r = c
		s = G
		t = S
		u = T
		v = d
		w = h
		x = e
		y = f
		z = O
		A = P
		B = Q
		C = 34
		goto a
	}
	goto c4
kQ:
	EL = m.G2
	EM = m.G2
	EN = *(*int32)(unsafe.Add(a, uint32(EM)))
	*(*int32)(unsafe.Add(a, uint32(EL))) = EN - 12
	EO = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(EO)))
	EP = *(*int32)(unsafe.Add(a, uint32(gV)))
	EQ = *(*int32)(unsafe.Add(a, uint32(gV)+4))
	ER = *(*int32)(unsafe.Add(a, uint32(gV)+8))
	gW = EP
	gX = EQ
	m5 = ER
	goto kR
kX:
	E3 = m.G2
	E4 = *(*int32)(unsafe.Add(a, uint32(E3)))
	*(*int32)(unsafe.Add(a, uint32(E4))) = 0
	E5 = m.G2
	E6 = m.G2
	E7 = *(*int32)(unsafe.Add(a, uint32(E6)))
	*(*int32)(unsafe.Add(a, uint32(E5))) = E7 + 4
	E8 = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(E8)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = gW
	*(*int32)(unsafe.Add(a, uint32(gZ)+4)) = gX
	*(*int32)(unsafe.Add(a, uint32(gZ)+8)) = gY
	E9 = m.G2
	Fa = m.G2
	Fb = *(*int32)(unsafe.Add(a, uint32(Fa)))
	*(*int32)(unsafe.Add(a, uint32(E9))) = Fb + 12
	goto ap
kS:
	ET = m.G2
	EU = m.G2
	EV = *(*int32)(unsafe.Add(a, uint32(EU)))
	*(*int32)(unsafe.Add(a, uint32(ET))) = EV - 4
	EW = m.G2
	EX = *(*int32)(unsafe.Add(a, uint32(EW)))
	EY = *(*int32)(unsafe.Add(a, uint32(EX)))
	m6 = EY
	goto kT
kU:
	E0 = *(*int32)(unsafe.Add(a, _consts[97]))
	gY = E0
	goto kV
kW:
	m.StepsLeft = b - 1
	Fn8527(m, gY, gW, gX)
	a = m.M
	b = m.StepsLeft
	E2 = m.G1
	if E2 == 1 {
		goto kX
	}
	goto ap
c5:
	m8 = Z + 16
	*(*int32)(unsafe.Add(a, uint32(m8))) = 2
	m9 = m8
	goto c6
c7:
	m.G0 = c + 144
	m.StepsLeft = b
	return ca
c9:
	*(*int32)(unsafe.Add(a, uint32(cb)+96)) = dZ
	Fg = *(*int32)(unsafe.Add(a, _consts[98]))
	d0 = Fg
	d1 = cb + 96
	goto da
db:
	m.StepsLeft = b - 1
	Fn3962(m, d0, 16819220, d1)
	a = m.M
	b = m.StepsLeft
	Fi = m.G1
	if Fi == 1 {
		l = d0
		n = d1
		o = g0
		p = dZ
		q = g1
		r = cb
		s = g3
		t = g4
		u = g5
		v = g6
		w = g7
		x = g8
		y = g9
		z = ha
		A = hb
		B = hc
		C = 35
		goto a
	}
	goto dc
dd:
	base.Wasm_trap_unreachable()
	for {
	}
df:
	*(*int32)(unsafe.Add(a, uint32(cc)+112)) = d2
	Fl = *(*int32)(unsafe.Add(a, _consts[98]))
	d3 = Fl
	d4 = cc + 112
	goto dg
dh:
	m.StepsLeft = b - 1
	Fn3962(m, d3, 16985656, d4)
	a = m.M
	b = m.StepsLeft
	Fn = m.G1
	if Fn == 1 {
		l = d3
		n = d4
		o = hd
		p = d2
		q = he
		r = cc
		s = hg
		t = hh
		u = hi
		v = hj
		w = hk
		x = hl
		y = hm
		z = hn
		A = ho
		B = hp
		C = 36
		goto a
	}
	goto di
dj:
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	*(*int32)(unsafe.Add(a, uint32(cd)+64)) = d5
	Fq = *(*int32)(unsafe.Add(a, _consts[98]))
	d6 = Fq
	d7 = cd - -64
	goto dm
dn:
	m.StepsLeft = b - 1
	Fn3962(m, d6, 16819220, d7)
	a = m.M
	b = m.StepsLeft
	Fs = m.G1
	if Fs == 1 {
		l = d6
		n = d7
		o = hq
		p = d5
		q = hr
		r = cd
		s = ht
		t = hu
		u = hv
		v = hw
		w = hx
		x = hy
		y = hz
		z = hA
		A = hB
		B = hC
		C = 37
		goto a
	}
	goto do
dp:
	base.Wasm_trap_unreachable()
	for {
	}
dr:
	*(*int32)(unsafe.Add(a, uint32(ce)+80)) = d8
	Fv = *(*int32)(unsafe.Add(a, _consts[98]))
	d9 = Fv
	ea = ce + 80
	goto ds
dt:
	m.StepsLeft = b - 1
	Fn3962(m, d9, 16985656, ea)
	a = m.M
	b = m.StepsLeft
	Fx = m.G1
	if Fx == 1 {
		l = d9
		n = ea
		o = hD
		p = d8
		q = hE
		r = ce
		s = hG
		t = hH
		u = hI
		v = hJ
		w = hK
		x = hL
		y = hM
		z = hN
		A = hO
		B = hP
		C = 38
		goto a
	}
	goto du
dv:
	base.Wasm_trap_unreachable()
	for {
	}
dx:
	*(*int32)(unsafe.Add(a, uint32(cf)+32)) = eb
	FA = *(*int32)(unsafe.Add(a, _consts[98]))
	ec = FA
	ed = cf + 32
	goto dy
dz:
	m.StepsLeft = b - 1
	Fn3962(m, ec, 16819220, ed)
	a = m.M
	b = m.StepsLeft
	FC = m.G1
	if FC == 1 {
		l = ec
		n = ed
		o = hQ
		p = eb
		q = hR
		r = cf
		s = hT
		t = hU
		u = hV
		v = hW
		w = hX
		x = hY
		y = hZ
		z = h0
		A = h1
		B = h2
		C = 39
		goto a
	}
	goto dA
dB:
	base.Wasm_trap_unreachable()
	for {
	}
dD:
	*(*int32)(unsafe.Add(a, uint32(ee)+48)) = h3
	FF = *(*int32)(unsafe.Add(a, _consts[98]))
	h4 = FF
	h5 = ee + 48
	goto dE
dF:
	m.StepsLeft = b - 1
	Fn3962(m, h4, 16985656, h5)
	a = m.M
	b = m.StepsLeft
	FH = m.G1
	if FH == 1 {
		l = h4
		n = h5
		o = nm
		p = h3
		q = nn
		r = ee
		s = np
		t = nq
		u = nr
		v = ns
		w = nt
		x = nu
		y = nv
		z = nw
		A = nx
		B = ny
		C = 40
		goto a
	}
	goto dG
dH:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var O, e8, b, e9, fa, fb, P, aI, aJ, aK, H, aL, aM, aN, Q, aO int32
	var aP, aQ, aR, aS, aT, aU, l, fc, fd, fe, n, ff, fg, R, aV, aW int32
	var aX, aY, S, fh, aZ, fi, fj, a0, fk, fl, a1, a2, fm, fn, a3, a4 int32
	var a5, a6, fo, fp, T, a7, fq, o, a8, y, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, fr, fs, U, bq, ft int32
	var p, br, z, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, bH, bI, A, fu, fv, bJ, V, bK, fw, q, bL, i, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, fx int32
	var fy, b3, W, b4, fz, r, b5, j, b6, X, b7, b8, b9, ca, cb, cc int32
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, fA, fB, fC, s, fD int32
	var fE, Y, co, cp, cq, cr, Z, fF, cs, fG, fH, ct, fI, fJ, cu, cv int32
	var fK, fL, cw, cx, cy, cz, cA, fM, fN, fO, t, fP, fQ, aa, cB, cC int32
	var cD, cE, ab, fR, cF, fS, fT, cG, fU, fV, cH, cI, fW, fX, cJ, cK int32
	var cL, cM, cN, ac, ad, cO, fY, fZ, cP, ae, cQ, f0, u, cR, e, cS int32
	var af, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var k, f1, f2, f3, f4, ag, c8, c9, da, db, ah, dc, f5, B, dd, f6 int32
	var f7, de, df, dg, f8, f9, dh, di, dj, ai, dk, dl, ga, gb, gc, gd int32
	var dm, ge, gf, dn, do, dp, gg, gh, dq, gi, gj, dr, ds, gk, gl, aj int32
	var dt, gm, f, du, dv, dw, gn, dx, gp, gq, gr, gs, ak, al, dy, I int32
	var dz, am, an, ao, ap, dA, gt, gu, gv, gw, aq, dB, gx, g, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, dY, dZ, C, gy, gz, ar, d0, gA, h, d1, d2, d3 int32
	var gB, d4, gC, gD, gE, gF, as, at, d5, J, d6, au, av, aw, ax, d7 int32
	var gG, gH, ay, d8, gI, v, gJ, gK, d9, gL, w, ea, x, eb, ec, ed int32
	var ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et int32
	var eu, ev, ew, ex, ey, D, d int32
	var gM, gN, gO, ez, gP, gQ, F, eA, gR, gS, gT, gU, gV, gW, gX, gY int64
	var gZ, g0, g1, az, g2, aA, g3, eB, eC, K, eD, g4, g5, g6, g7, g8 int64
	var g9, ha, hb, hc, hd, he, hf, eE, hg, hh, hi, hj, hk, hl, hm, hn int64
	var ho, hp, hq, hr, hs, ht, hu, hv, hw, eF, hx, hy, hz, hA, hB, hC int64
	var hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, aB, eG, eH, G int64
	var E, eI, eJ, eK, L, eL, hP, hQ, aC, aD, eM, hR, hS, hT, hU, hV int64
	var hW, hX, hY, hZ, h0, h1, eN, h2, h3, h4, h5, h6, h7, h8, eO, h9 int64
	var ia, ib, ic, id, ie, ig, N, aE, eP, eQ, eR, eS, ih, ii, ij, ik int64
	var il, im, in, io, eT, ip, iq, aF, eU, eV, ir, eW, is, it, iu, iv int64
	var iw, ix, iy, iz, aG, iA, iB, eX, eY, eZ, iC, iD, iE, iF, iG, iH int64
	var iI, iJ, e0, iK, iL, aH, e1, e2, iM, e3, iN, iO, iP, iQ, iR, iS int64
	var iT, iU, iV, iW, iX, e4, e5, e6, e7, iY int64
	O = 0
	e8 = m.G0
	b = e8 - 272
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 9223372036854775807
	e9 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	fa = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if fa == O {
		goto E
	}
F:
	gM = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gO
	ez = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ez
	gP = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gQ
	P = base.I32_wrap_i64(ez)
	if P < 0 {
		goto G
	}
	if 12 <= uint32(P) {
		goto H
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aI <= 0 {
		goto I
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aK = aJ + 1900
	if aK < 0 {
		goto J
	}
	H = aK
K:
	if H&3 == 0 {
		goto L
	}
M:
	Q = 18080964
r:
	aO = int32(*(*int8)(unsafe.Add(a, uint32(P+Q))))
	if aO < aI {
		goto N
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aP < 0 {
		goto O
	}
	if 24 <= uint32(aP) {
		goto P
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aQ < 0 {
		goto Q
	}
	aS = 60
	if uint32(aS) <= uint32(aQ) {
		goto R
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aU < aT {
		l = aT
		goto c
	}
	if uint32(aU) < 61 {
		goto S
	}
	l = 60
c:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l
S:
	fc = *(*int32)(unsafe.Add(a, uint32(b+164)))
	fd = *(*int32)(unsafe.Add(a, uint32(b+160)))
	fe = *(*int32)(unsafe.Add(a, uint32(b+156)))
	n = *(*int32)(unsafe.Add(a, uint32(b+172)))
	if n < 0 {
		goto T
	}
	fg = base.I32_rem_u_s(n, int32(400))
	R = fg
U:
	if R&3 != 0 {
		S = 18080928
		goto s
	}
	aV = R + 1900
	aW = 100
	aX = base.I32_div_u_s(aV, aW)
	if aV != aX*aW {
		S = 18080896
		goto s
	}
	if aX&3 != 0 {
		goto V
	}
	aY = 18080896
W:
	S = aY
s:
	fh = *(*int32)(unsafe.Add(a, uint32(b+168)))
	aZ = 1
	fi = int32(*(*int16)(unsafe.Add(a, uint32(S+fh<<(uint(aZ)%32)))))
	fj = *(*int32)(unsafe.Add(a, uint32(b+152)))
	a0 = n - aZ
	if a0 < 0 {
		goto X
	}
	fl = base.I32_div_u_s(a0, int32(100))
	a1 = fl
Y:
	a2 = n + 299
	if a2 < 0 {
		goto Z
	}
	fn = base.I32_div_u_s(a2, int32(400))
	a3 = fn
aa:
	a4 = 2
	a5 = n - 69
	if a5 < 0 {
		goto ab
	}
	a6 = int32(uint32(a5) >> (uint(a4) % 32))
ac:
	F = base.I64_extend_i32_s(fe*60+fj+fd*3600) + base.I64_extend_i32_s(a3+(n*365+fc+a6+fi-a1)-25550)*86400
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	if l1 == 0 {
		goto ad
	}
	m.StepsLeft = c - 1
	a8 = Fn8286(m, b+216, b+8)
	a = m.M
	c = m.StepsLeft
	if a8 == 0 {
		goto p
	}
	y = a8
ae:
	a9 = 20
	ba = *(*int32)(unsafe.Add(a, uint32(l0+a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(y+a9)))
	if ba != bb {
		goto af
	}
	bc = 16
	bd = *(*int32)(unsafe.Add(a, uint32(l0+bc)))
	be = *(*int32)(unsafe.Add(a, uint32(y+bc)))
	if bd != be {
		goto ag
	}
	bf = 12
	bg = *(*int32)(unsafe.Add(a, uint32(l0+bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(y+bf)))
	if bg != bh {
		goto ah
	}
	bi = 8
	bj = *(*int32)(unsafe.Add(a, uint32(l0+bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(y+bi)))
	if bj != bk {
		goto ai
	}
	bl = 4
	bm = *(*int32)(unsafe.Add(a, uint32(l0+bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(y+bl)))
	if bm != bn {
		goto aj
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	bp = *(*int32)(unsafe.Add(a, uint32(y)))
	if bo == bp {
		goto n
	}
	if bp <= bo {
		goto d
	}
j:
	az = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = az
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	eB = g2
	eC = az
	K = az - 86400
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	if K <= eB {
		goto t
	}
	if eC <= K {
		goto t
	}
	if l1 == 0 {
		goto al
	}
	m.StepsLeft = c - 1
	br = Fn8286(m, b+216, b+8)
	a = m.M
	c = m.StepsLeft
	if br == 0 {
		goto p
	}
	z = br
am:
	bs = 20
	bt = *(*int32)(unsafe.Add(a, uint32(l0+bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(z+bs)))
	if bt != bu {
		goto an
	}
	bv = 16
	bw = *(*int32)(unsafe.Add(a, uint32(l0+bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(z+bv)))
	if bw != bx {
		goto ao
	}
	by = 12
	bz = *(*int32)(unsafe.Add(a, uint32(l0+by)))
	bA = *(*int32)(unsafe.Add(a, uint32(z+by)))
	if bz != bA {
		goto ap
	}
	bB = 8
	bC = *(*int32)(unsafe.Add(a, uint32(l0+bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(z+bB)))
	if bC != bD {
		goto aq
	}
	bE = 4
	bF = *(*int32)(unsafe.Add(a, uint32(l0+bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(z+bE)))
	if bF != bG {
		goto ar
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	bI = *(*int32)(unsafe.Add(a, uint32(z)))
	if bH == bI {
		goto n
	}
	if bI <= bH {
		goto e
	}
	A = b + 200
f:
	hf = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(A))) = hf
t:
	if l1 != 0 {
		goto p
	}
o:
	fu = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if fu == 0 {
		goto as
	}
at:
	bJ = 16824120
	V = b + 8
	eE = *(*int64)(unsafe.Add(a, uint32(b+208)))
	if 18310926899920143615 <= uint64(eE-67908586878892801) {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, _consts[100])) = 61
	q = 0
aw:
	if q == 0 {
		d = bJ
		goto a
	}
	hh = *(*int64)(unsafe.Add(a, uint32(q)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(q)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hm
	m.StepsLeft = c - 1
	hn = Fn9730(m, b+224)
	a = m.M
	c = m.StepsLeft
	ho = *(*int64)(unsafe.Add(a, uint32(b)+208))
	hp = int64(*(*int32)(unsafe.Add(a, uint32(q+36))))
	hq = int64(*(*int32)(unsafe.Add(a, uint32(b)+260)))
	if ho+hp != hn+hq {
		d = bJ
		goto a
	}
	i = q
ax:
	bM = 20
	bN = *(*int32)(unsafe.Add(a, uint32(l0+bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(i+bM)))
	if bN != bO {
		goto ay
	}
	bP = 16
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(i+bP)))
	if bQ != bR {
		goto az
	}
	bS = 12
	bT = *(*int32)(unsafe.Add(a, uint32(l0+bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(i+bS)))
	if bT != bU {
		goto aA
	}
	bV = 8
	bW = *(*int32)(unsafe.Add(a, uint32(l0+bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(i+bV)))
	if bW != bX {
		goto aB
	}
	bY = 4
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(i+bY)))
	if bZ != b0 {
		goto aC
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b1 == b2 {
		cm = b + 208
		goto u
	}
	if b2 <= b1 {
		goto g
	}
	d = 16883648
a:
	m.G0 = b + 272
	m.StepsLeft = c
	return d
E:
	fb = 1
	*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(fb)
	goto F
G:
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = 0
	l = O
	goto c
H:
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = 47244640287
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = 98784247867
	l = 60
	goto c
I:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = 0
	l = O
	goto c
J:
	H = -1900 - aJ
	goto K
L:
	aL = 18080952
	aM = 100
	aN = base.I32_div_u_s(H, aM)
	if H != aN*aM {
		Q = aL
		goto r
	}
	if aN&3 == 0 {
		Q = aL
		goto r
	}
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = 98784247867
	l = 60
	goto c
O:
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = 0
	l = 0
	goto c
P:
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = 98784247867
	l = 60
	goto c
Q:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aR
	l = aR
	goto c
R:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 59
	l = aS
	goto c
T:
	ff = base.I32_rem_u_s(n^-1, int32(400))
	R = 399 - ff
	goto U
V:
	aY = 18080928
	goto W
X:
	fk = base.I32_div_u_s(0-n, int32(100))
	a1 = fk ^ -1
	goto Y
Z:
	fm = base.I32_div_u_s(-300-n, int32(400))
	a3 = fm ^ -1
	goto aa
ab:
	a6 = int32(uint32(68-n)>>(uint(a4)%32)) ^ -1
	goto ac
q:
	d = 0
	goto a
n:
	if l1 != 0 {
		goto b
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 0 < e9 {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = eR + 7200
	gy = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if gy == 0 {
		goto aE
	}
aF:
	ar = b + 8
	eZ = *(*int64)(unsafe.Add(a, uint32(b)))
	if 18310926899920143615 <= uint64(eZ-67908586878892801) {
		goto aG
	}
aH:
	*(*int32)(unsafe.Add(a, _consts[100])) = 61
	h = 0
aI:
	if h == 0 {
		goto b
	}
	iD = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iI
	m.StepsLeft = c - 1
	iJ = Fn9730(m, b+224)
	a = m.M
	c = m.StepsLeft
	e0 = *(*int64)(unsafe.Add(a, uint32(b)))
	iK = int64(*(*int32)(unsafe.Add(a, uint32(h+36))))
	iL = int64(*(*int32)(unsafe.Add(a, uint32(b)+260)))
	if e0+iK != iJ+iL {
		goto b
	}
	d1 = 8
	d2 = *(*int32)(unsafe.Add(a, uint32(h+d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(l0+d1)))
	gB = base.I32_rem_s(d3+2, int32(24))
	if d2 != gB {
		goto aJ
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	d5 = 4
	J = *(*int32)(unsafe.Add(a, uint32(l0+d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(h+d5)))
	if J != d6 {
		au = J
		av = d6
		aw = as
		ax = at
		goto v
	}
	if as == at {
		goto b
	}
	au = J
	av = J
	aw = as
	ax = at
v:
	aH = e0 - base.I64_extend_i32_s(ax+(d2-d3)*3600+(av-au)*60-aw)
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	d7 = 12
	gG = *(*int32)(unsafe.Add(a, uint32(l0+d7)))
	gH = *(*int32)(unsafe.Add(a, uint32(h+d7)))
	if gG != gH {
		goto aK
	}
	e2 = aH
aL:
	iM = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if iM == e2 {
		goto b
	}
	ay = b + 8
	d8 = 0
	gI = m.G0
	v = gI - 48
	m.G0 = v
	gJ = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if gJ == d8 {
		goto aM
	}
aN:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)))
	if 18310926899920143615 <= uint64(e3-67908586878892801) {
		goto aO
	}
aP:
	*(*int32)(unsafe.Add(a, _consts[100])) = 61
	w = 0
aQ:
	if w != 0 {
		goto aR
	}
	x = d8
aS:
	m.G0 = v + 48
	if x == 0 {
		goto b
	}
	eb = 20
	ec = *(*int32)(unsafe.Add(a, uint32(l0+eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(x+eb)))
	if ec != ed {
		goto aT
	}
	ef = 16
	eg = *(*int32)(unsafe.Add(a, uint32(l0+ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(x+ef)))
	if eg != eh {
		goto aU
	}
	ej = 12
	ek = *(*int32)(unsafe.Add(a, uint32(l0+ej)))
	el = *(*int32)(unsafe.Add(a, uint32(x+ej)))
	if ek != el {
		goto aV
	}
	en = 8
	eo = *(*int32)(unsafe.Add(a, uint32(l0+en)))
	ep = *(*int32)(unsafe.Add(a, uint32(x+en)))
	if eo != ep {
		goto aW
	}
	er = 4
	es = *(*int32)(unsafe.Add(a, uint32(l0+er)))
	et = *(*int32)(unsafe.Add(a, uint32(x+er)))
	if es != et {
		goto aX
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l0)))
	ew = *(*int32)(unsafe.Add(a, uint32(x)))
	if ev != ew {
		goto aY
	}
	ey = 0
aZ:
	D = ey
k:
	if D != 0 {
		goto b
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	e5 = *(*int64)(unsafe.Add(a, uint32(b)))
	if e5 < e4 {
		goto a0
	}
	e6 = e5
a1:
	e7 = e6
a2:
	*(*int64)(unsafe.Add(a, uint32(l2))) = e7
	goto q
p:
	m.StepsLeft = c - 1
	bL = Fn8286(m, b+208, b+8)
	a = m.M
	c = m.StepsLeft
	if bL != 0 {
		i = bL
		goto ax
	}
	d = 16824120
	goto a
ad:
	fo = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if fo == 0 {
		goto a3
	}
a4:
	T = b + 8
	eA = *(*int64)(unsafe.Add(a, uint32(b+216)))
	if 18310926899920143615 <= uint64(eA-67908586878892801) {
		goto a5
	}
a6:
	*(*int32)(unsafe.Add(a, _consts[100])) = 61
	o = 0
a7:
	if o == 0 {
		goto o
	}
	gS = *(*int64)(unsafe.Add(a, uint32(o)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(o)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gX
	m.StepsLeft = c - 1
	gY = Fn9730(m, b+224)
	a = m.M
	c = m.StepsLeft
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+216))
	g0 = int64(*(*int32)(unsafe.Add(a, uint32(o+36))))
	g1 = int64(*(*int32)(unsafe.Add(a, uint32(b)+260)))
	if gZ+g0 == gY+g1 {
		y = o
		goto ae
	}
	goto o
a3:
	fp = 1
	*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(fp)
	goto a4
a5:
	a7 = 0
	m.StepsLeft = c - 1
	Fn9728(m, b+40, b+44, a7, b+48)
	a = m.M
	c = m.StepsLeft
	gR = int64(*(*int32)(unsafe.Add(a, uint32(T)+36)))
	m.StepsLeft = c - 1
	fq = Fn9727(m, eA+gR, T)
	a = m.M
	c = m.StepsLeft
	if a7 <= fq {
		o = T
		goto a7
	}
	goto a6
d:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aA
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	eB = aA
	eC = g3
	K = aA + 86400
	goto ak
af:
	if ba < bb {
		goto j
	}
	goto d
ag:
	if be <= bd {
		goto d
	}
	goto j
ah:
	if bh <= bg {
		goto d
	}
	goto j
ai:
	if bk <= bj {
		goto d
	}
	goto j
aj:
	if bn <= bm {
		goto d
	}
	goto j
al:
	fr = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if fr == 0 {
		goto a8
	}
a9:
	U = b + 8
	eD = *(*int64)(unsafe.Add(a, uint32(b+216)))
	if 18310926899920143615 <= uint64(eD-67908586878892801) {
		goto ba
	}
bb:
	*(*int32)(unsafe.Add(a, _consts[100])) = 61
	p = 0
bc:
	if p == 0 {
		goto o
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(p)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(p)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ha
	m.StepsLeft = c - 1
	hb = Fn9730(m, b+224)
	a = m.M
	c = m.StepsLeft
	hc = *(*int64)(unsafe.Add(a, uint32(b)+216))
	hd = int64(*(*int32)(unsafe.Add(a, uint32(p+36))))
	he = int64(*(*int32)(unsafe.Add(a, uint32(b)+260)))
	if hc+hd == hb+he {
		z = p
		goto am
	}
	goto o
a8:
	fs = 1
	*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(fs)
	goto a9
ba:
	bq = 0
	m.StepsLeft = c - 1
	Fn9728(m, b+40, b+44, bq, b+48)
	a = m.M
	c = m.StepsLeft
	g4 = int64(*(*int32)(unsafe.Add(a, uint32(U)+36)))
	m.StepsLeft = c - 1
	ft = Fn9727(m, eD+g4, U)
	a = m.M
	c = m.StepsLeft
	if bq <= ft {
		p = U
		goto bc
	}
	goto bb
e:
	A = b + 208
	goto f
an:
	if bu <= bt {
		goto e
	}
	A = b + 200
	goto f
ao:
	if bx <= bw {
		goto e
	}
	A = b + 200
	goto f
ap:
	if bA <= bz {
		goto e
	}
	A = b + 200
	goto f
aq:
	if bD <= bC {
		goto e
	}
	A = b + 200
	goto f
ar:
	if bG <= bF {
		goto e
	}
	A = b + 200
	goto f
as:
	fv = 1
	*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(fv)
	goto at
au:
	bK = 0
	m.StepsLeft = c - 1
	Fn9728(m, b+40, b+44, bK, b+48)
	a = m.M
	c = m.StepsLeft
	hg = int64(*(*int32)(unsafe.Add(a, uint32(V)+36)))
	m.StepsLeft = c - 1
	fw = Fn9727(m, eE+hg, V)
	a = m.M
	c = m.StepsLeft
	if bK <= fw {
		q = V
		goto aw
	}
	goto av
h:
	hJ = *(*int64)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hO
	aB = *(*int64)(unsafe.Add(a, uint32(b)+208))
	eG = aB + 1
	eH = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if eG < eH {
		goto bd
	}
	k = X
	eQ = aB
be:
	f1 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	f2 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if k < 0 {
		goto bf
	}
	f4 = base.I32_rem_u_s(k, int32(400))
	ag = f4
bg:
	if ag&3 != 0 {
		ah = 18080928
		goto w
	}
	c8 = ag + 1900
	c9 = 100
	da = base.I32_div_u_s(c8, c9)
	if c8 != da*c9 {
		ah = 18080896
		goto w
	}
	if da&3 != 0 {
		goto bh
	}
	db = 18080896
bi:
	ah = db
w:
	dc = 1
	f5 = int32(*(*int16)(unsafe.Add(a, uint32(ah+f1<<(uint(dc)%32)))))
	B = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dd = k - dc
	if dd < 0 {
		goto bj
	}
	f7 = base.I32_div_u_s(dd, int32(100))
	de = f7
bk:
	df = k - 69
	dg = k + 299
	if dg < 0 {
		goto bl
	}
	f9 = base.I32_div_u_s(dg, int32(400))
	dh = f9
bm:
	di = B - 69
	dj = 0
	ai = 2
	dk = -1
	if df < dj {
		goto bn
	}
	dl = int32(uint32(df) >> (uint(ai) % 32))
bo:
	ga = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	gb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gc = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	gd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dm = B - 1
	if dm < 0 {
		goto bp
	}
	gf = base.I32_div_u_s(dm, int32(100))
	dn = gf
bq:
	if di < dj {
		goto br
	}
	do = int32(uint32(di) >> (uint(ai) % 32))
bs:
	dp = B + 299
	if dp < 0 {
		goto bt
	}
	gh = base.I32_div_u_s(dp, int32(400))
	dq = gh
bu:
	gi = *(*int32)(unsafe.Add(a, uint32(b)+132))
	gj = *(*int32)(unsafe.Add(a, uint32(l0)))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dr == 60 {
		goto bv
	}
	ds = dr
bw:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_s((ga-gb)*60) + (base.I64_extend_i32_s((gc-gd)*3600) + (eQ + base.I64_extend_i32_s((dn+(dl+(f2+f5)+(k-B)*365-(de+do)+dh)-(dq+gi))*86400))) + base.I64_extend_i32_s(gj-ds)
	goto q
bx:
	if ck < cl {
		goto h
	}
	d = 16883648
	goto a
u:
	hI = *(*int64)(unsafe.Add(a, uint32(cm)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hI
	goto n
g:
	hr = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hw
	if l1 == 0 {
		goto by
	}
	m.StepsLeft = c - 1
	b5 = Fn8286(m, b+200, b+8)
	a = m.M
	c = m.StepsLeft
	if b5 != 0 {
		j = b5
		goto x
	}
	d = 16824120
	goto a
ay:
	if bO <= bN {
		goto g
	}
	d = 16883648
	goto a
az:
	if bR <= bQ {
		goto g
	}
	d = 16883648
	goto a
aA:
	if bU <= bT {
		goto g
	}
	d = 16883648
	goto a
aB:
	if bX <= bW {
		goto g
	}
	d = 16883648
	goto a
aC:
	if b0 <= bZ {
		goto g
	}
	d = 16883648
	goto a
x:
	b6 = 20
	X = *(*int32)(unsafe.Add(a, uint32(l0+b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(j+b6)))
	if X != b7 {
		goto bz
	}
	b8 = 16
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(j+b8)))
	if b9 != ca {
		goto bA
	}
	cb = 12
	cc = *(*int32)(unsafe.Add(a, uint32(l0+cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(j+cb)))
	if cc != cd {
		goto bB
	}
	ce = 8
	cf = *(*int32)(unsafe.Add(a, uint32(l0+ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(j+ce)))
	if cf != cg {
		goto bC
	}
	ch = 4
	ci = *(*int32)(unsafe.Add(a, uint32(l0+ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(j+ch)))
	if ci != cj {
		goto bD
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)))
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	if ck != cl {
		goto bx
	}
	cm = b + 200
	goto u
by:
	fx = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if fx == 0 {
		goto bE
	}
bF:
	b3 = 16824120
	W = b + 8
	eF = *(*int64)(unsafe.Add(a, uint32(b+200)))
	if 18310926899920143615 <= uint64(eF-67908586878892801) {
		goto bG
	}
bH:
	*(*int32)(unsafe.Add(a, _consts[100])) = 61
	r = 0
bI:
	if r == 0 {
		d = b3
		goto a
	}
	hy = *(*int64)(unsafe.Add(a, uint32(r)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(r)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hD
	m.StepsLeft = c - 1
	hE = Fn9730(m, b+224)
	a = m.M
	c = m.StepsLeft
	hF = *(*int64)(unsafe.Add(a, uint32(b)+200))
	hG = int64(*(*int32)(unsafe.Add(a, uint32(r+36))))
	hH = int64(*(*int32)(unsafe.Add(a, uint32(b)+260)))
	if hF+hG != hE+hH {
		d = b3
		goto a
	}
	j = r
	goto x
bE:
	fy = 1
	*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(fy)
	goto bF
bG:
	b4 = 0
	m.StepsLeft = c - 1
	Fn9728(m, b+40, b+44, b4, b+48)
	a = m.M
	c = m.StepsLeft
	hx = int64(*(*int32)(unsafe.Add(a, uint32(W)+36)))
	m.StepsLeft = c - 1
	fz = Fn9727(m, eF+hx, W)
	a = m.M
	c = m.StepsLeft
	if b4 <= fz {
		r = W
		goto bI
	}
	goto bH
bz:
	if X < b7 {
		goto h
	}
	d = 16883648
	goto a
bA:
	if b9 < ca {
		goto h
	}
	d = 16883648
	goto a
bB:
	if cc < cd {
		goto h
	}
	d = 16883648
	goto a
bC:
	if cf < cg {
		goto h
	}
	d = 16883648
	goto a
bD:
	if ci < cj {
		goto h
	}
	d = 16883648
	goto a
bd:
	cn = 1
	G = aB
	E = eH
	eI = eG
bJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch cn {
	case 0:
		goto y
	case 1:
		goto bK
	default:
	}
	cA = 0
	fM = *(*int32)(unsafe.Add(a, uint32(b+116)))
	fN = *(*int32)(unsafe.Add(a, uint32(b+112)))
	fO = *(*int32)(unsafe.Add(a, uint32(b+108)))
	t = *(*int32)(unsafe.Add(a, uint32(b+124)))
	if t < cA {
		goto bL
	}
	fQ = base.I32_rem_u_s(t, int32(400))
	aa = fQ
bM:
	if aa&3 != 0 {
		ab = 18080928
		goto z
	}
	cB = aa + 1900
	cC = 100
	cD = base.I32_div_u_s(cB, cC)
	if cB != cD*cC {
		ab = 18080896
		goto z
	}
	if cD&3 != 0 {
		goto bN
	}
	cE = 18080896
bO:
	ab = cE
z:
	fR = *(*int32)(unsafe.Add(a, uint32(b+120)))
	cF = 1
	fS = int32(*(*int16)(unsafe.Add(a, uint32(ab+fR<<(uint(cF)%32)))))
	fT = *(*int32)(unsafe.Add(a, uint32(b+104)))
	cG = t - cF
	if cG < 0 {
		goto bP
	}
	fV = base.I32_div_u_s(cG, int32(100))
	cH = fV
bQ:
	cI = t + 299
	if cI < 0 {
		goto bR
	}
	fX = base.I32_div_u_s(cI, int32(400))
	cJ = fX
bS:
	cK = 2
	cL = t - 69
	if cL < 0 {
		goto bT
	}
	cM = int32(uint32(cL) >> (uint(cK) % 32))
bU:
	eK = base.I64_extend_i32_s(fO*60+fT+fN*3600) + base.I64_extend_i32_s(cJ+(t*365+fM+cM+fS-cH)-25550)*86400
	cN = cA
	L = G + F - eK + base.I64_extend_i32_u(base.B2i32(eK == F))
bV:
	if L <= G {
		goto y
	}
	if L < E {
		ad = cN
		aD = L
		goto A
	}
y:
	eL = 2
	hP = base.I64_div_s(E, eL)
	hQ = base.I64_div_s(G, eL)
	aC = hP + hQ
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aC
	ac = 1
	if aC <= G {
		ad = ac
		aD = eI
		goto A
	}
	if aC < E {
		cO = ac
		goto bW
	}
	ad = ac
	aD = E - 1
A:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aD
	cO = ad
bW:
	if l1 == 0 {
		goto bX
	}
	m.StepsLeft = c - 1
	cR = Fn8286(m, b+216, b+8)
	a = m.M
	c = m.StepsLeft
	if cR != 0 {
		e = cR
		goto B
	}
	d = 16824120
	goto a
bY:
	k = af
	eQ = N
	goto be
bK:
	fA = *(*int32)(unsafe.Add(a, uint32(b+68)))
	fB = *(*int32)(unsafe.Add(a, uint32(b+64)))
	fC = *(*int32)(unsafe.Add(a, uint32(b+60)))
	s = *(*int32)(unsafe.Add(a, uint32(b+76)))
	if s < 0 {
		goto bZ
	}
	fE = base.I32_rem_u_s(s, int32(400))
	Y = fE
b0:
	if Y&3 != 0 {
		Z = 18080928
		goto C
	}
	co = Y + 1900
	cp = 100
	cq = base.I32_div_u_s(co, cp)
	if co != cq*cp {
		Z = 18080896
		goto C
	}
	if cq&3 != 0 {
		goto b1
	}
	cr = 18080896
b2:
	Z = cr
C:
	fF = *(*int32)(unsafe.Add(a, uint32(b+72)))
	cs = 1
	fG = int32(*(*int16)(unsafe.Add(a, uint32(Z+fF<<(uint(cs)%32)))))
	fH = *(*int32)(unsafe.Add(a, uint32(b+56)))
	ct = s - cs
	if ct < 0 {
		goto b3
	}
	fJ = base.I32_div_u_s(ct, int32(100))
	cu = fJ
b4:
	cv = s + 299
	if cv < 0 {
		goto b5
	}
	fL = base.I32_div_u_s(cv, int32(400))
	cw = fL
b6:
	cx = 2
	cy = s - 69
	if cy < 0 {
		goto b7
	}
	cz = int32(uint32(cy) >> (uint(cx) % 32))
b8:
	eJ = base.I64_extend_i32_s(fC*60+fH+fB*3600) + base.I64_extend_i32_s(cw+(s*365+fA+cz+fG-cu)-25550)*86400
	cN = 2
	L = E + F - eJ - base.I64_extend_i32_u(base.B2i32(eJ == F))
	goto bV
bZ:
	fD = base.I32_rem_u_s(s^-1, int32(400))
	Y = 399 - fD
	goto b0
b1:
	cr = 18080928
	goto b2
b3:
	fI = base.I32_div_u_s(0-s, int32(100))
	cu = fI ^ -1
	goto b4
b5:
	fK = base.I32_div_u_s(-300-s, int32(400))
	cw = fK ^ -1
	goto b6
b7:
	cz = int32(uint32(68-s)>>(uint(cx)%32)) ^ -1
	goto b8
bL:
	fP = base.I32_rem_u_s(t^-1, int32(400))
	aa = 399 - fP
	goto bM
bN:
	cE = 18080928
	goto bO
bP:
	fU = base.I32_div_u_s(0-t, int32(100))
	cH = fU ^ -1
	goto bQ
bR:
	fW = base.I32_div_u_s(-300-t, int32(400))
	cJ = fW ^ -1
	goto bS
bT:
	cM = int32(uint32(68-t)>>(uint(cK)%32)) ^ -1
	goto bU
B:
	cS = 20
	af = *(*int32)(unsafe.Add(a, uint32(l0+cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(e+cS)))
	if af != cT {
		goto b9
	}
	cU = 16
	cV = *(*int32)(unsafe.Add(a, uint32(l0+cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(e+cU)))
	if cV != cW {
		goto ca
	}
	cX = 12
	cY = *(*int32)(unsafe.Add(a, uint32(l0+cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(e+cX)))
	if cY != cZ {
		goto cb
	}
	c0 = 8
	c1 = *(*int32)(unsafe.Add(a, uint32(l0+c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(e+c0)))
	if c1 != c2 {
		goto cc
	}
	c3 = 4
	c4 = *(*int32)(unsafe.Add(a, uint32(l0+c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(e+c3)))
	if c4 != c5 {
		goto cd
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if c6 == c7 {
		goto n
	}
	if c7 <= c6 {
		goto i
	}
l:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eN
	h2 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	N = h8
	aE = eN
ce:
	eP = N + 1
	if eP < aE {
		cn = cO
		G = N
		E = aE
		eI = eP
		goto bJ
	}
	goto bY
bX:
	fY = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if fY == 0 {
		goto cf
	}
cg:
	cP = 16824120
	ae = b + 8
	eM = *(*int64)(unsafe.Add(a, uint32(b+216)))
	if 18310926899920143615 <= uint64(eM-67908586878892801) {
		goto ch
	}
ci:
	*(*int32)(unsafe.Add(a, _consts[100])) = 61
	u = 0
cj:
	if u == 0 {
		d = cP
		goto a
	}
	hS = *(*int64)(unsafe.Add(a, uint32(u)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hX
	m.StepsLeft = c - 1
	hY = Fn9730(m, b+224)
	a = m.M
	c = m.StepsLeft
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+216))
	h0 = int64(*(*int32)(unsafe.Add(a, uint32(u+36))))
	h1 = int64(*(*int32)(unsafe.Add(a, uint32(b)+260)))
	if hZ+h0 != hY+h1 {
		d = cP
		goto a
	}
	e = u
	goto B
cf:
	fZ = 1
	*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(fZ)
	goto cg
ch:
	cQ = 0
	m.StepsLeft = c - 1
	Fn9728(m, b+40, b+44, cQ, b+48)
	a = m.M
	c = m.StepsLeft
	hR = int64(*(*int32)(unsafe.Add(a, uint32(ae)+36)))
	m.StepsLeft = c - 1
	f0 = Fn9727(m, eM+hR, ae)
	a = m.M
	c = m.StepsLeft
	if cQ <= f0 {
		u = ae
		goto cj
	}
	goto ci
i:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eO
	h9 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+200))
	N = eO
	aE = ig
	goto ce
b9:
	if af < cT {
		goto l
	}
	goto i
ca:
	if cW <= cV {
		goto i
	}
	goto l
cb:
	if cZ <= cY {
		goto i
	}
	goto l
cc:
	if c2 <= c1 {
		goto i
	}
	goto l
cd:
	if c5 <= c4 {
		goto i
	}
	goto l
bf:
	f3 = base.I32_rem_u_s(k^-1, int32(400))
	ag = 399 - f3
	goto bg
bh:
	db = 18080928
	goto bi
bj:
	f6 = base.I32_div_u_s(0-k, int32(100))
	de = f6 ^ -1
	goto bk
bl:
	f8 = base.I32_div_u_s(-300-k, int32(400))
	dh = f8 ^ -1
	goto bm
bn:
	dl = int32(uint32(68-k)>>2) ^ dk
	goto bo
bp:
	ge = base.I32_div_u_s(0-B, int32(100))
	dn = ge ^ -1
	goto bq
br:
	do = int32(uint32(68-B)>>(uint(ai)%32)) ^ dk
	goto bs
bt:
	gg = base.I32_div_u_s(-300-B, int32(400))
	dq = gg ^ -1
	goto bu
bv:
	ds = 59
	goto bw
b:
	iY = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l2))) = iY
	goto q
aD:
	*(*int64)(unsafe.Add(a, uint32(b))) = eR - 7200
	gk = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if gk == 0 {
		goto ck
	}
cl:
	aj = b + 8
	eS = *(*int64)(unsafe.Add(a, uint32(b)))
	if 18310926899920143615 <= uint64(eS-67908586878892801) {
		goto cm
	}
cn:
	*(*int32)(unsafe.Add(a, _consts[100])) = 61
	f = 0
co:
	if f == 0 {
		goto b
	}
	ii = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = il
	im = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = im
	in = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = in
	m.StepsLeft = c - 1
	io = Fn9730(m, b+224)
	a = m.M
	c = m.StepsLeft
	eT = *(*int64)(unsafe.Add(a, uint32(b)))
	ip = int64(*(*int32)(unsafe.Add(a, uint32(f+36))))
	iq = int64(*(*int32)(unsafe.Add(a, uint32(b)+260)))
	if eT+ip != io+iq {
		goto b
	}
	du = 8
	dv = *(*int32)(unsafe.Add(a, uint32(l0+du)))
	dw = *(*int32)(unsafe.Add(a, uint32(f+du)))
	gn = base.I32_rem_s(dw+2, int32(24))
	if dv != gn {
		goto cp
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	dy = 4
	I = *(*int32)(unsafe.Add(a, uint32(l0+dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(f+dy)))
	if I != dz {
		am = I
		an = dz
		ao = ak
		ap = al
		goto D
	}
	if ak == al {
		goto b
	}
	am = I
	an = I
	ao = ak
	ap = al
D:
	aF = eT - base.I64_extend_i32_s(ap+(dw-dv)*3600+(an-am)*60-ao)
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	dA = 12
	gt = *(*int32)(unsafe.Add(a, uint32(l0+dA)))
	gu = *(*int32)(unsafe.Add(a, uint32(f+dA)))
	if gt != gu {
		goto cq
	}
	eV = aF
cr:
	ir = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if ir == eV {
		goto b
	}
	gv = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if gv == 0 {
		goto cs
	}
ct:
	aq = b + 8
	eW = *(*int64)(unsafe.Add(a, uint32(b)))
	if 18310926899920143615 <= uint64(eW-67908586878892801) {
		goto cu
	}
cv:
	*(*int32)(unsafe.Add(a, _consts[100])) = 61
	g = 0
cw:
	if g == 0 {
		goto b
	}
	it = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iy
	m.StepsLeft = c - 1
	iz = Fn9730(m, b+224)
	a = m.M
	c = m.StepsLeft
	aG = *(*int64)(unsafe.Add(a, uint32(b)))
	iA = int64(*(*int32)(unsafe.Add(a, uint32(g+36))))
	iB = int64(*(*int32)(unsafe.Add(a, uint32(b)+260)))
	if aG+iA != iz+iB {
		goto b
	}
	dC = 20
	dD = *(*int32)(unsafe.Add(a, uint32(l0+dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(g+dC)))
	if dD != dE {
		goto cx
	}
	dG = 16
	dH = *(*int32)(unsafe.Add(a, uint32(l0+dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(g+dG)))
	if dH != dI {
		goto cy
	}
	dK = 12
	dL = *(*int32)(unsafe.Add(a, uint32(l0+dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(g+dK)))
	if dL != dM {
		goto cz
	}
	dO = 8
	dP = *(*int32)(unsafe.Add(a, uint32(l0+dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(g+dO)))
	if dP != dQ {
		goto cA
	}
	dS = 4
	dT = *(*int32)(unsafe.Add(a, uint32(l0+dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(g+dS)))
	if dT != dU {
		goto cB
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l0)))
	dX = *(*int32)(unsafe.Add(a, uint32(g)))
	if dW != dX {
		goto cC
	}
	dZ = 0
cD:
	C = dZ
m:
	if C != 0 {
		goto b
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if eX < aG {
		goto cE
	}
	eY = aG
cF:
	e7 = eY
	goto a2
ck:
	gl = 1
	*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(gl)
	goto cl
cm:
	dt = 0
	m.StepsLeft = c - 1
	Fn9728(m, b+40, b+44, dt, b+48)
	a = m.M
	c = m.StepsLeft
	ih = int64(*(*int32)(unsafe.Add(a, uint32(aj)+36)))
	m.StepsLeft = c - 1
	gm = Fn9727(m, eS+ih, aj)
	a = m.M
	c = m.StepsLeft
	if dt <= gm {
		f = aj
		goto co
	}
	goto cn
cp:
	dx = 4
	gp = *(*int32)(unsafe.Add(a, uint32(l0+dx)))
	gq = *(*int32)(unsafe.Add(a, uint32(f+dx)))
	gr = *(*int32)(unsafe.Add(a, uint32(l0)))
	gs = *(*int32)(unsafe.Add(a, uint32(f)))
	am = gp
	an = gq
	ao = gr
	ap = gs
	goto D
cq:
	eU = aF + 86400
	*(*int64)(unsafe.Add(a, uint32(b))) = eU
	eV = eU
	goto cr
cs:
	gw = 1
	*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(gw)
	goto ct
cu:
	dB = 0
	m.StepsLeft = c - 1
	Fn9728(m, b+40, b+44, dB, b+48)
	a = m.M
	c = m.StepsLeft
	is = int64(*(*int32)(unsafe.Add(a, uint32(aq)+36)))
	m.StepsLeft = c - 1
	gx = Fn9727(m, eW+is, aq)
	a = m.M
	c = m.StepsLeft
	if dB <= gx {
		g = aq
		goto cw
	}
	goto cv
cx:
	if dD < dE {
		goto cG
	}
	dF = 1
cH:
	C = dF
	goto m
cG:
	dF = -1
	goto cH
cy:
	if dH < dI {
		goto cI
	}
	dJ = 1
cJ:
	C = dJ
	goto m
cI:
	dJ = -1
	goto cJ
cz:
	if dL < dM {
		goto cK
	}
	dN = 1
cL:
	C = dN
	goto m
cK:
	dN = -1
	goto cL
cA:
	if dP < dQ {
		goto cM
	}
	dR = 1
cN:
	C = dR
	goto m
cM:
	dR = -1
	goto cN
cB:
	if dT < dU {
		goto cO
	}
	dV = 1
cP:
	C = dV
	goto m
cO:
	dV = -1
	goto cP
cC:
	if dW < dX {
		goto cQ
	}
	dY = 1
cR:
	dZ = dY
	goto cD
cQ:
	dY = -1
	goto cR
cE:
	eY = eX
	goto cF
aE:
	gz = 1
	*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(gz)
	goto aF
aG:
	d0 = 0
	m.StepsLeft = c - 1
	Fn9728(m, b+40, b+44, d0, b+48)
	a = m.M
	c = m.StepsLeft
	iC = int64(*(*int32)(unsafe.Add(a, uint32(ar)+36)))
	m.StepsLeft = c - 1
	gA = Fn9727(m, eZ+iC, ar)
	a = m.M
	c = m.StepsLeft
	if d0 <= gA {
		h = ar
		goto aI
	}
	goto aH
aJ:
	d4 = 4
	gC = *(*int32)(unsafe.Add(a, uint32(l0+d4)))
	gD = *(*int32)(unsafe.Add(a, uint32(h+d4)))
	gE = *(*int32)(unsafe.Add(a, uint32(l0)))
	gF = *(*int32)(unsafe.Add(a, uint32(h)))
	au = gC
	av = gD
	aw = gE
	ax = gF
	goto v
aK:
	e1 = aH - 86400
	*(*int64)(unsafe.Add(a, uint32(b))) = e1
	e2 = e1
	goto aL
aM:
	gK = 1
	*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(gK)
	goto aN
aO:
	d9 = 0
	m.StepsLeft = c - 1
	Fn9728(m, b+40, b+44, d9, b+48)
	a = m.M
	c = m.StepsLeft
	iN = int64(*(*int32)(unsafe.Add(a, uint32(ay)+36)))
	m.StepsLeft = c - 1
	gL = Fn9727(m, e3+iN, ay)
	a = m.M
	c = m.StepsLeft
	if d9 <= gL {
		w = ay
		goto aQ
	}
	goto aP
aR:
	iO = *(*int64)(unsafe.Add(a, uint32(w)+40))
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(v))) = iT
	m.StepsLeft = c - 1
	iU = Fn9730(m, v)
	a = m.M
	c = m.StepsLeft
	iV = *(*int64)(unsafe.Add(a, uint32(b)))
	iW = int64(*(*int32)(unsafe.Add(a, uint32(w+36))))
	iX = int64(*(*int32)(unsafe.Add(a, uint32(v)+36)))
	if iV+iW == iU+iX {
		goto cS
	}
	ea = 0
cT:
	x = ea
	goto aS
cS:
	ea = w
	goto cT
aT:
	if ec < ed {
		goto cU
	}
	ee = 1
cV:
	D = ee
	goto k
cU:
	ee = -1
	goto cV
aU:
	if eg < eh {
		goto cW
	}
	ei = 1
cX:
	D = ei
	goto k
cW:
	ei = -1
	goto cX
aV:
	if ek < el {
		goto cY
	}
	em = 1
cZ:
	D = em
	goto k
cY:
	em = -1
	goto cZ
aW:
	if eo < ep {
		goto c0
	}
	eq = 1
c1:
	D = eq
	goto k
c0:
	eq = -1
	goto c1
aX:
	if es < et {
		goto c2
	}
	eu = 1
c3:
	D = eu
	goto k
c2:
	eu = -1
	goto c3
aY:
	if ev < ew {
		goto c4
	}
	ex = 1
c5:
	ey = ex
	goto aZ
c4:
	ex = -1
	goto c5
a0:
	e6 = e4
	goto a1
}
