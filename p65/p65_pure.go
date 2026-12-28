package p65

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p55"
	"math"
	"unsafe"
)

func Fn112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ep, eq, er, es, et, ac, eu, ev, ew, ex, a4, a5, a6, a7, ey int32
	var ez, eA, eB, eC, eD, eE, a8, eF, cq, a9, eG, cr, eH, eI, eJ, eK int32
	var eL, D, eM, eN, eO, eP, eQ, eR, ba, cs, E, bb, bc, bd, eS, ad int32
	var eT, eU, eV, eW, eX, eY, eZ, be, e0, ct, ae, e1, e2, e3, e4, e5 int32
	var af, e6, e7, e8, e9, o, cu, bf, N, fa, fb, fc, fd, fe, ff, fg int32
	var ag, fh, ah, fi, fj, cv, ai, aj, fk, cw, fl, fm, r, fn, ak, fo int32
	var fp, cx, al, am, fq, fr, cy, fs, cz, ft, fu, cA, cB, cC, cD, cE int32
	var fv, cF, cG, cH, cI, fw, fx, bg, fy, fz, fA, bh, bi, bj, bk, bl int32
	var fB, fC, fD, fE, fF, fG, an, fH, fI, fJ, cJ, fK, u, fL, cK, cL int32
	var cM, ao, bm, cN, fM, cO, fN, cP, fO, O, ap, fP, fQ, cQ, fR, fS int32
	var cR, fT, bn, fU, bo, cS, cT, cU, fV, l, fW, fX, P, fY, bp, fZ int32
	var f0, cV, aq, f1, bq, cW, f2, f3, br, cX, f4, f5, bs, cY, f6, f7 int32
	var cZ, ar, f8, bt, bu, as, c0, c1, c2, c3, c4, c5, f9, ga, gb, gc int32
	var gd, ge, F, gf, gg, gh, at, gi, bv, gj, G, gk, gl, gm, gn, gp int32
	var v, gq, gr, gs, gt, gu, gv, gw, c6, p, s, c, au, c7, av, gx int32
	var gy, gz, gA, gB, gC, gD, e, gE, c8, c9, bw, w, gF, da, bx, gG int32
	var gH, gI, gJ, gK, by, gL, gM, gN, aw, ax, Q, gO, gP, gQ, gR, gS int32
	var gT, gU, t, gV, db, bz, gW, gX, ay, gY, gZ, dc, g0, n, g1, g2 int32
	var R, g3, dd, g4, g5, g6, de, H, g7, g8, bA, g9, df, dg, az, ha int32
	var hb, hc, aA, hd, S, bB, he, hf, hg, T, hh, hi, bC, hj, hk, hl int32
	var bD, hm, dh, di, dj, hn, ho, hp, dk, aB, hq, x, y, z, A, hr int32
	var hs, ht, hu, hv, hw, bE, hx, hy, hz, dl, hA, bF, hB, U, hC, aC int32
	var hD, hE, hF, hG, hH, V, hI, hJ, hK, hL, hM, bG, aD, dm, bH, dn int32
	var hN, hO, hP, hQ, hR, hS, hT, bI, hU, do, bJ, bK, bL, hV, dp, hW int32
	var hX, I, hY, dq, hZ, h0, dr, bM, h1, ds, h2, h3, dt, du, dv, h4 int32
	var h5, h6, h7, h8, h9, W, ia, ib, ic, dw, dx, id, d, ie, ig, ih int32
	var aE, ii, ij, ik, dy, il, im, aF, in, io, aG, ip, dz, iq, ir, is int32
	var it, iu, bN, iv, iw, ix, bO, bP, dA, iy, iz, iA, iB, iC, iD, iE int32
	var bQ, iF, iG, X, iH, aH, aI, iI, dB, iJ, iK, dC, iL, aJ, iM, bR int32
	var iN, iO, dD, iP, dE, dF, iQ, iR, iS, iT, iU, iV, bS, iW, iX, iY int32
	var dG, iZ, q, i0, i1, aK, i2, i3, i4, i5, i6, i7, bT, i8, i9, ja int32
	var aL, bU, aM, jb, jc, jd, je, jf, jg, jh, bV, ji, dH, jj, jk, jl int32
	var dI, jm, jn, dJ, jo, jp, jq, jr, js, jt, bW, ju, jv, jw, dK, jx int32
	var dL, jy, jz, aN, jA, jB, jC, jD, jE, jF, bX, jG, jH, jI, aO, bY int32
	var aP, jJ, jK, jL, jM, jN, jO, jP, bZ, jQ, dM, jR, jS, jT, dN, jU int32
	var jV, dO, jW, jX, jY, jZ, j0, j1, b0, j2, j3, j4, dP, j5, b1, j6 int32
	var j7, J, j8, j9, ka, aQ, kb, kc, kd, ke, kf, kg, b2, kh, ki, kj int32
	var aR, b3, aS, kk, kl, km, kn, ko, kp, kq, b4, kr, dQ, ks, kt, ku int32
	var dR, kv, kw, dS, kx, ky, kz, kA, kB, kC, b5, kD, kE, kF, dT, kG int32
	var b6, kH, dU, dV, dW, kI, dX, b7, b8, kJ, aT, dY, kK, kL, aU, aV int32
	var K, kM, kN, kO, kP, kQ, kR, b9, kS, kT, kU, aW, ca, cb, kV, kW int32
	var kX, kY, kZ, k0, k1, k2, dZ, d0, k3, k4, d1, k5, k6, k7, k8, k9 int32
	var la, lb, cc, lc, ld, le, d2, lf, aX, lg, d3, d4, d5, d6, cd, lh int32
	var d7, ce, d8, Y, Z, li, d9, lj, lk, ll, lm, ln, aY, lo, lp, lq int32
	var lr, cf, cg, aa, ea, ls, lt, lu, lv, lw, lx, ly, eb, lz, lA, ch int32
	var ci, lB, ec, lC, lD, ed, lE, lF, lG, lH, lI, lJ, lK, aZ, lL, lM int32
	var lN, ee, lO, cj, lP, lQ, lR, ef, eg, a0, L, lS, lT, ab, lU, lV int32
	var lW, a1, lX, lY, lZ, l4, l5, l6, ck, l7, l8, l9, a2, cl, cm, ma int32
	var mb, mc, md, me, mf, mg, cn, mh, eh, mi, mj, mk, ei, ml, mm, ej int32
	var mn, mo, mp, mq, mr, ms, co, mt, mu, mv, mw, mx, my, mz, mA, mB int32
	var mC, mD, mE, cp, mF, mG, mH, mI, mJ, mK, mL, mM, ek, mN, mO, mP int32
	var mQ, mR, mS, mT, el, mU, mV, mW, mX, mY, mZ, m0, f, g, h, i int32
	var j, k, m1, m2, m3, m4, m5, m6, B, m7, m8, m9, em, na, nb, en int32
	var eo, nc, nd, ne, nf, ng, nh, a3, ni, nj, nk int32
	_, _, _, _, _ = fQ, jl, jT, ku, mk
	C = 0
	ep = m.G1
	if ep == 2 {
		goto D
	}
	a4 = l0
	a5 = l1
	a6 = l2
	a7 = l3
E:
	ey = m.G1
	if ey == 2 {
		goto F
	}
	a8 = C
G:
	eF = m.G1
	if eF == 0 {
		goto H
	}
	a9 = a5
I:
	eG = m.G1
	cr = 0
	if base.B2i32(eG == cr)|base.B2i32(a8 == cr) != 0 {
		goto J
	}
	bv = a9
K:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(a8 == 1) != 0 {
		goto L
	}
M:
	nb = m.G1
	if nb == 0 {
		goto N
	}
O:
	m.StepsLeft = b
	return
D:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 16
	et = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(ac)))
	ev = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	a4 = eu
	a5 = ev
	a6 = ew
	a7 = ex
	goto E
h:
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = eo
	ne = m.G2
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = ng + 4
	nh = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = en
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = a7
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk + 16
	m.StepsLeft = b
	return
F:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	a8 = eE
	goto G
H:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+17)))
	if cq != 0 {
		goto O
	}
	a9 = cq
	goto I
J:
	eH = m.G1
	if eH == 2 {
		goto P
	}
	ba = C
	cs = C
	E = a6
	bb = a7
	bc = C
	bd = C
Q:
	eS = m.G1
	if eS != 0 {
		goto R
	}
	ad = int32(uint32(E) >> 1)
S:
	eT = m.G1
	if eT == 2 {
		goto T
	}
	be = C
U:
	e0 = m.G1
	ct = 0
	if base.B2i32(e0 == ct)|base.B2i32(be == ct) != 0 {
		goto V
	}
	u = ba
W:
	fL = m.G1
	if fL == 0 {
		goto X
	}
	cL = bc
Y:
	cM = ad
	ao = bb
	bm = cL
	cN = bd
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = m.G1
	if fM == 0 {
		goto aa
	}
	O = cM
	ap = cN
ab:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(be == 1) != 0 {
		goto ac
	}
ad:
	fS = m.G1
	if fS == 0 {
		goto ae
	}
	cT = O
af:
	cU = 0
	fV = m.G1
	if fV == cU {
		at = cU
		goto c
	}
	l = cT
ag:
	fW = m.G1
	if fW == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	gi = m.G1
	if gi == 1 {
		en = a9
		eo = 0
		goto h
	}
	bv = at
	goto K
P:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 24
	eL = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(D)))
	eN = *(*int32)(unsafe.Add(a, uint32(D)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(D)+16))
	eP = *(*int32)(unsafe.Add(a, uint32(D)+20))
	eQ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ba = eR
	cs = eN
	E = eM
	bb = eQ
	bc = eO
	bd = eP
	goto Q
i:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = c5
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = c2
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = c0
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = c3
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = c4
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 24
	at = 0
	goto c
R:
	ad = cs
	goto S
T:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	be = eZ
	goto U
V:
	ae = 0
	e1 = m.G1
	if e1 == 2 {
		goto ai
	}
	o = ad
	cu = ae
	bf = ae
	N = ae
aj:
	fa = m.G1
	if fa == 2 {
		goto ak
	}
	ag = ae
al:
	fh = m.G1
	if fh != 0 {
		goto am
	}
	ah = base.B2i32(o < 0)
an:
	fi = m.G1
	if fi == 0 {
		goto ao
	}
	ai = ah
	aj = bf
ap:
	fk = m.G1
	cw = 0
	if base.B2i32(fk == cw)|base.B2i32(ag == cw) != 0 {
		goto aq
	}
	r = ai
ar:
	fn = m.G1
	if fn == 0 {
		goto as
	}
	ak = aj
at:
	fo = m.G1
	if fo == 0 {
		goto au
	}
	al = ak
	am = N
av:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(ag == 1) != 0 {
		goto aw
	}
	cz = o
ax:
	ft = m.G1
	if ft == 0 {
		goto ay
	}
	cB = cz
az:
	cC = cB
	cD = al
	cE = am
aA:
	fv = m.G1
	if fv == 0 {
		goto aB
	}
	cF = cC
	cG = r
	cH = cD
	cI = cE
aC:
	fw = m.G1
	if fw == 0 {
		goto aD
	}
	bg = cF
aE:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(ag == 2) != 0 {
		goto aF
	}
aG:
	fA = m.G1
	if fA == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fK = m.G1
	if fK == 1 {
		c0 = ba
		c1 = ad
		c2 = bb
		c3 = bc
		c4 = bd
		c5 = 0
		goto i
	}
	u = cJ
	goto W
ai:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 16
	e5 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(e5)))
	e6 = *(*int32)(unsafe.Add(a, uint32(af)))
	e7 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	o = e6
	cu = e9
	bf = e7
	N = e8
	goto aj
d:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = bl
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 4
	fG = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bh
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = bk
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 16
	cJ = 0
	goto j
ak:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	ag = fg
	goto al
am:
	ah = cu
	goto an
ao:
	if ah != 0 {
		cF = o
		cG = ah
		cH = bf
		cI = N
		goto aC
	}
	fj = *(*int32)(unsafe.Add(a, _consts[0]))
	if 4 < uint32(o) {
		goto k
	}
	if uint32(o) <= 2 {
		goto k
	}
	cv = o<<3 + 20
aI:
	ai = fj
	aj = cv
	goto ap
k:
	cv = 40
	goto aI
aq:
	m.StepsLeft = b - 1
	fl = Fn2815(m, ai, 8, aj)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		bh = o
		bi = ai
		bj = aj
		bk = N
		bl = 0
		goto d
	}
	r = fl
	goto ar
as:
	*(*int64)(unsafe.Add(a, uint32(r+12))) = 2
	ak = base.B2i32(uint32(o) < 5)
	goto at
au:
	if ak != 0 {
		cC = o
		cD = ak
		cE = N
		goto aA
	}
	fp = *(*int32)(unsafe.Add(a, uint32(r)))
	if fp&16777216 != 0 {
		goto aJ
	}
	cx = 17891680
aK:
	al = r + 16
	am = cx
	goto av
aJ:
	cx = 17891568
	goto aK
aw:
	m.StepsLeft = b - 1
	fr = Fn5804(m, al, am, o)
	a = m.M
	b = m.StepsLeft
	cy = 1
	fs = m.G1
	if fs == cy {
		bh = o
		bi = r
		bj = al
		bk = am
		bl = cy
		goto d
	}
	cz = fr
	goto ax
ay:
	fu = *(*int32)(unsafe.Add(a, uint32(r)))
	cA = fu | 32768
	*(*int32)(unsafe.Add(a, uint32(r))) = cA
	cB = cA
	goto az
aB:
	cJ = r
	goto j
aD:
	fx = *(*int32)(unsafe.Add(a, _consts[1]))
	bg = fx
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn2345(m, bg, 16936201, 0)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		bh = bg
		bi = cG
		bj = cH
		bk = cI
		bl = 2
		goto d
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	cK = 0
	if E == cK {
		at = cK
		goto c
	}
	cL = 0
	goto Y
aa:
	cO = *(*int32)(unsafe.Add(a, uint32(u)))
	if cO&32768 == 0 {
		goto aL
	}
	fN = *(*int32)(unsafe.Add(a, uint32(u+28)))
	cP = fN
aM:
	fO = *(*int32)(unsafe.Add(a, uint32(ao)))
	O = fO
	ap = cP
	goto ab
aL:
	cP = int32(uint32(cO)>>16) & 15
	goto aM
ac:
	m.StepsLeft = b - 1
	fQ = Fn3127(m, u, O, 6)
	a = m.M
	b = m.StepsLeft
	cQ = 1
	fR = m.G1
	if fR == cQ {
		c0 = u
		c1 = O
		c2 = ao
		c3 = bm
		c4 = ap
		c5 = cQ
		goto i
	}
	goto ad
ae:
	cR = *(*int32)(unsafe.Add(a, uint32(u)))
	if cR&32768 == 0 {
		goto aN
	}
	fT = *(*int32)(unsafe.Add(a, uint32(u+28)))
	bn = fT
aO:
	fU = base.B2i32(bn == ap)
	if bn == ap {
		l = O
		goto ag
	}
	bo = bm + 2
	cS = base.B2i32(uint32(bo) < uint32(E))
	if uint32(bo) < uint32(E) {
		cM = cS
		ao = ao + 8
		bm = bo
		cN = fU
		goto Z
	}
	cT = cS
	goto af
aN:
	bn = int32(uint32(cR)>>16) & 15
	goto aO
ah:
	if l&255 != 14 {
		goto aP
	}
aQ:
	P = 0
	fY = m.G0
	bp = fY - 16
	if l == P {
		goto e
	}
	if l&3 != 0 {
		goto e
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if fZ&31 != 20 {
		goto e
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(l+16)))
	bu = f0
l:
	as = bu
f:
	at = as
	goto c
aP:
	if l == 0 {
		as = l
		goto f
	}
	if l&3 != 0 {
		as = l
		goto f
	}
	fX = *(*int32)(unsafe.Add(a, uint32(l)))
	if fX&31 != 20 {
		as = l
		goto f
	}
	goto aQ
e:
	if 44799 < uint32(l) {
		goto aR
	}
	cV = 8
aS:
	aq = int32(uint32(l) >> (uint(cV) % 32))
	if aq == 0 {
		bt = P
		goto m
	}
	f1 = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f1) <= uint32(aq) {
		bt = P
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = bq
	cW = bq + 20
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(bq+16))))
	if f2&1 == 0 {
		goto aT
	}
	br = cW
aU:
	cX = int32(uint32(aq) >> 9)
	f4 = *(*int32)(unsafe.Add(a, uint32(br)))
	if uint32(f4) <= uint32(cX) {
		ar = P
		goto n
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(br+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(f5+cX<<2)))
	if bs == 0 {
		ar = P
		goto n
	}
	cY = bs + 20
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(bs+16))))
	if f6&1 != 0 {
		goto aV
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = f7
aW:
	ar = cZ + aq&511<<3 + 8
n:
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = bp + 12
	if ar == 0 {
		goto aX
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	bt = f8
m:
	bu = bt
	goto l
aR:
	cV = 12
	goto aS
aT:
	f3 = *(*int32)(unsafe.Add(a, uint32(cW)))
	br = f3
	goto aU
aV:
	cZ = cY
	goto aW
aX:
	bu = 0
	goto l
L:
	G = 0
	gk = m.G1
	if gk == 2 {
		goto aY
	}
	c6 = G
	p = G
	s = G
	c = a4
	au = G
	c7 = G
	av = bv
aZ:
	gx = m.G1
	if gx == 2 {
		goto a0
	}
	e = G
a1:
	gE = m.G1
	if gE == 0 {
		goto a2
	}
	bw = c6
	w = c7
a3:
	gF = m.G1
	da = 0
	if base.B2i32(gF == da)|base.B2i32(e == da) != 0 {
		goto a4
	}
	bF = bw
a5:
	hB = m.G1
	if hB == 0 {
		goto a6
	}
	U = bF
a7:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(e == 1) != 0 {
		goto a8
	}
	d = au
a9:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(e == 2) != 0 {
		goto ba
	}
	aE = U
bb:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(e == 3) != 0 {
		goto bc
	}
	dy = aE
bd:
	il = m.G1
	if il == 0 {
		goto be
	}
	aF = dy
bf:
	in = m.G1
	if in == 0 {
		goto bg
	}
	aG = aF
bh:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(e == 4) != 0 {
		goto bi
	}
	q = s
bj:
	i0 = m.G1
	if i0 == 0 {
		goto bk
	}
	aK = aG
bl:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(e == 5) != 0 {
		goto bm
	}
	dL = aK
bn:
	jy = m.G1
	if jy == 0 {
		goto bo
	}
	aN = dL
bp:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(e == 6) != 0 {
		goto bq
	}
	b1 = aN
br:
	j6 = m.G1
	if j6 == 0 {
		goto bs
	}
	J = p
bt:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(e == 7) != 0 {
		goto bu
	}
	aQ = b1
bv:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(e == 8) != 0 {
		goto bw
	}
	b6 = aQ
bx:
	kH = m.G1
	if kH == 0 {
		eg = b6
		a0 = J
		L = q
		goto by
	}
	dU = b6
	dV = J
	dW = q
bz:
	kI = m.G1
	if kI == 0 {
		goto bA
	}
	aU = dU
	aV = dV
	K = dW
bB:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(e == 9) != 0 {
		goto bC
	}
	aX = aU
bD:
	lg = m.G1
	if lg == 0 {
		goto bE
	}
	Y = aV
	Z = K
bF:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(e == 10) != 0 {
		goto bG
	}
	cj = aX
bH:
	lP = m.G1
	if base.B2i32(lP == 0)|base.B2i32(e == 11) != 0 {
		goto bI
	}
	ef = Z
bJ:
	eg = cj
	a0 = Y
	L = ef
by:
	lS = m.G1
	if lS == 0 {
		goto bK
	}
	ab = eg
bL:
	lU = m.G1
	if base.B2i32(lU == 0)|base.B2i32(e == 12) != 0 {
		goto bM
	}
	a1 = c
bN:
	lX = m.G1
	if base.B2i32(lX == 0)|base.B2i32(e == 13) != 0 {
		goto bO
	}
bP:
	mx = m.G1
	if base.B2i32(mx == 0)|base.B2i32(e == 14) != 0 {
		goto bQ
	}
bR:
	m0 = m.G1
	if m0 == 0 {
		goto bS
	}
bT:
	em = 1
	na = m.G1
	if na == em {
		en = bv
		eo = em
		goto h
	}
	goto M
aY:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 28
	gp = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(gp)))
	gq = *(*int32)(unsafe.Add(a, uint32(v)))
	gr = *(*int32)(unsafe.Add(a, uint32(v)+12))
	gs = *(*int32)(unsafe.Add(a, uint32(v)+16))
	gt = *(*int32)(unsafe.Add(a, uint32(v)+20))
	gu = *(*int32)(unsafe.Add(a, uint32(v)+24))
	gv = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(v)+8))
	c6 = gw
	p = gs
	s = gr
	c = gq
	au = gu
	c7 = gt
	av = gv
	goto aZ
a:
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = k
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 + 4
	m6 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = j
	m7 = m.G2
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = m9 + 28
	goto bT
a0:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 4
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	e = gD
	goto a1
a2:
	c8 = m.G0
	c9 = c8 - 32
	m.G0 = c9
	bw = c8
	w = c9
	goto a3
a4:
	bx = 0
	gG = m.G1
	if gG == 2 {
		goto bU
	}
	aw = av
	ax = bx
	Q = bx
bV:
	gO = m.G1
	if gO == 2 {
		goto bW
	}
	t = bx
bX:
	gV = m.G1
	db = 0
	if base.B2i32(gV == db)|base.B2i32(t == db) != 0 {
		goto bY
	}
	ay = aw
bZ:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(t == 1) != 0 {
		goto b0
	}
	n = ay
b1:
	g1 = m.G1
	if g1 == 0 {
		goto b2
	}
	R = ax
b3:
	g3 = m.G1
	if R != 0 {
		goto b4
	}
	dd = 1
b5:
	if dd != 0 {
		goto b6
	}
	H = R
b7:
	g7 = m.G1
	if g7 == 0 {
		goto b8
	}
	bA = Q
b9:
	g9 = m.G1
	if g9|bA == 0 {
		goto ca
	}
	az = bA
cb:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(t == 3) != 0 {
		goto cc
	}
	aA = H
cd:
	hd = m.G1
	if hd == 0 {
		goto ce
	}
	S = aA
	bB = az
cf:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(t == 4) != 0 {
		goto cg
	}
	T = bB
ch:
	hh = m.G1
	if hh == 0 {
		goto ci
	}
	bC = S
cj:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(t == 5) != 0 {
		goto ck
	}
	bD = bC
cl:
	hm = m.G1
	if bD != 0 {
		goto cm
	}
	dh = 1
cn:
	if dh == 0 {
		aB = n
		goto g
	}
	di = bD
	dj = T
co:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(t == 6) != 0 {
		goto cp
	}
	dk = n
cq:
	aB = dk
g:
	hq = m.G1
	if hq == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hA = m.G1
	if hA == 1 {
		f = bw
		g = p
		h = s
		i = c
		j = au
		k = 0
		goto a
	}
	bF = dl
	goto a5
bU:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 12
	gK = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = *(*int32)(unsafe.Add(a, uint32(by)))
	gM = *(*int32)(unsafe.Add(a, uint32(by)+8))
	gN = *(*int32)(unsafe.Add(a, uint32(by)+4))
	aw = gL
	ax = gN
	Q = gM
	goto bV
b:
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = A
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 4
	hw = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = x
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = z
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 12
	dl = 0
	goto o
bW:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 4
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	t = gU
	goto bX
bY:
	bz = 0
	m.StepsLeft = b - 1
	gW = Fn7065(m, aw, 2865, bz, bz)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		x = aw
		y = ax
		z = Q
		A = bz
		goto b
	}
	ay = gW
	goto bZ
b0:
	m.StepsLeft = b - 1
	gZ = Fn5940(m, ay)
	a = m.M
	b = m.StepsLeft
	dc = 1
	g0 = m.G1
	if g0 == dc {
		x = ay
		y = ax
		z = Q
		A = dc
		goto b
	}
	n = gZ
	goto b1
b2:
	m.StepsLeft = b - 1
	g2 = Fn1972(m)
	a = m.M
	b = m.StepsLeft
	R = g2
	goto b3
b4:
	dd = g3
	goto b5
b6:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(t == 2) != 0 {
		goto cs
	}
	de = R
ct:
	H = de
	goto b7
cs:
	m.StepsLeft = b - 1
	g5 = Fn1968(m)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		x = n
		y = R
		z = Q
		A = 2
		goto b
	}
	de = g5
	goto ct
b8:
	g8 = *(*int32)(unsafe.Add(a, uint32(H+12)))
	bA = base.B2i32(g8 != 1)
	goto b9
ca:
	m.StepsLeft = b - 1
	df = Fn1916(m, H)
	a = m.M
	b = m.StepsLeft
	dg = base.B2i32(df == 0)
	if df == 0 {
		S = H
		bB = dg
		goto cf
	}
	az = dg
	goto cb
cc:
	m.StepsLeft = b - 1
	hb = Fn5896(m, n)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		x = n
		y = H
		z = az
		A = 3
		goto b
	}
	aA = hb
	goto cd
ce:
	if aA == 0 {
		di = aA
		dj = az
		goto co
	}
	aB = n
	goto g
cg:
	m.StepsLeft = b - 1
	hf = Fn1921(m, n)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		x = n
		y = S
		z = bB
		A = 4
		goto b
	}
	T = hf
	goto ch
ci:
	hi = base.B2i32(S == T)
	if S == T {
		aB = n
		goto g
	}
	bC = hi
	goto cj
ck:
	m.StepsLeft = b - 1
	hk = Fn5896(m, n)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		x = n
		y = bC
		z = T
		A = 5
		goto b
	}
	bD = hk
	goto cl
cm:
	dh = hm
	goto cn
cp:
	m.StepsLeft = b - 1
	ho = Fn6013(m, n)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		x = n
		y = di
		z = dj
		A = 6
		goto b
	}
	dk = ho
	goto cq
cr:
	dl = aB
	goto o
a6:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = bF
	U = w + 16
	goto a7
a8:
	aC = 0
	hD = m.G1
	if hD == 2 {
		goto cu
	}
	bG = 16957816
	aD = U
	dm = aC
	bH = aC
	dn = aC
cv:
	hN = m.G1
	if hN == 2 {
		goto cw
	}
	bI = aC
cx:
	hU = m.G1
	if hU == 0 {
		goto cy
	}
	bK = dm
	bL = dn
cz:
	hV = m.G1
	dp = 0
	if base.B2i32(hV == dp)|base.B2i32(bI == dp) != 0 {
		goto cA
	}
	I = bK
cB:
	hY = m.G1
	if hY == 0 {
		goto cC
	}
	bM = bH
cD:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(bI == 1) != 0 {
		goto cE
	}
cF:
	h3 = m.G1
	if h3 == 0 {
		goto cG
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dx = 1
	id = m.G1
	if id == dx {
		f = U
		g = p
		h = s
		i = c
		j = au
		k = dx
		goto a
	}
	d = dw
	goto a9
cu:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 20
	hH = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(hH)))
	hI = *(*int32)(unsafe.Add(a, uint32(V)))
	hJ = *(*int32)(unsafe.Add(a, uint32(V)+8))
	hK = *(*int32)(unsafe.Add(a, uint32(V)+12))
	hL = *(*int32)(unsafe.Add(a, uint32(V)+16))
	hM = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bG = hI
	aD = hM
	dm = hJ
	bH = hK
	dn = hL
	goto cv
q:
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = dv
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 4
	h9 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(W))) = bG
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = dt
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = du
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = bL
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + 20
	dw = 0
	goto p
cw:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 4
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	bI = hT
	goto cx
cy:
	do = m.G0
	bJ = do - 16
	m.G0 = bJ
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = aD
	bK = do
	bL = bJ
	goto cz
cA:
	m.StepsLeft = b - 1
	hW = Fn5912(m, 120)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		dt = bK
		du = bH
		dv = 0
		goto q
	}
	I = hW
	goto cB
cC:
	dq = I + 16
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if hZ&32 != 0 {
		goto cH
	}
	dr = dq
cI:
	bM = dr
	goto cD
cH:
	h0 = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = h0
	goto cI
cE:
	m.StepsLeft = b - 1
	Fn5799(m, I, bM, bG, aD)
	a = m.M
	b = m.StepsLeft
	ds = 1
	h2 = m.G1
	if h2 == ds {
		dt = I
		du = bM
		dv = ds
		goto q
	}
	goto cF
cG:
	m.G0 = bL + 16
	dw = I
	goto p
ba:
	m.StepsLeft = b - 1
	ig = Fn110(m, 16976656, c)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		f = U
		g = p
		h = s
		i = c
		j = d
		k = 2
		goto a
	}
	aE = ig
	goto bb
bc:
	m.StepsLeft = b - 1
	ij = Fn5990(m, d, aE)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		f = aE
		g = p
		h = s
		i = c
		j = d
		k = 3
		goto a
	}
	dy = ij
	goto bd
be:
	im = *(*int32)(unsafe.Add(a, uint32(c)+292))
	aF = base.B2i32(im == 0)
	goto bf
bg:
	if aF != 0 {
		dU = aF
		dV = p
		dW = s
		goto bz
	}
	io = *(*int32)(unsafe.Add(a, _consts[4]))
	aG = io
	goto bh
bi:
	dz = 0
	iq = m.G1
	if iq == 2 {
		goto cJ
	}
	bO = aG
	bP = d
	dA = dz
cK:
	iy = m.G1
	if iy == 2 {
		goto cL
	}
	bQ = dz
cM:
	iF = m.G1
	if iF == 0 {
		goto cN
	}
	aH = bP
	aI = dA
cO:
	iI = m.G1
	dB = 0
	if base.B2i32(iI == dB)|base.B2i32(bQ == dB) != 0 {
		goto cP
	}
	dC = aH
cQ:
	iL = m.G1
	if iL != 0 {
		goto cR
	}
	aJ = aI + 8
cS:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(bQ == 1) != 0 {
		goto cT
	}
	dD = aJ
cU:
	iP = m.G1
	if iP == 0 {
		goto cV
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	iZ = m.G1
	if iZ == 1 {
		f = aG
		g = p
		h = s
		i = c
		j = d
		k = 4
		goto a
	}
	q = dG
	goto bj
cJ:
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - 12
	iu = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(iu)))
	iv = *(*int32)(unsafe.Add(a, uint32(bN)))
	iw = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	ix = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	bO = iv
	bP = ix
	dA = iw
	goto cK
s:
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = dF
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 4
	iV = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bO
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = dE
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = aI
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 12
	dG = 0
	goto r
cL:
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB - 4
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	bQ = iE
	goto cM
cN:
	iG = m.G0
	X = iG - 16
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bP
	iH = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = iH
	aH = X + 8
	aI = X
	goto cO
cP:
	m.StepsLeft = b - 1
	iJ = Fn5960(m, aH)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		dE = aH
		dF = 0
		goto s
	}
	dC = iJ
	goto cQ
cR:
	aJ = dC
	goto cS
cT:
	bR = 1
	m.StepsLeft = b - 1
	iN = Fn4440(m, bR, aJ, bO)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == bR {
		dE = aJ
		dF = bR
		goto s
	}
	dD = iN
	goto cU
cV:
	m.G0 = aI + 16
	dG = dD
	goto r
bk:
	i1 = *(*int32)(unsafe.Add(a, _consts[6]))
	aK = i1
	goto bl
bm:
	i3 = m.G1
	if i3 == 2 {
		goto cW
	}
	aL = q
	bU = aK
	aM = 1
cX:
	jb = m.G1
	if jb == 2 {
		goto cY
	}
	bV = 0
cZ:
	ji = m.G1
	dH = 0
	if base.B2i32(ji == dH)|base.B2i32(bV == dH) != 0 {
		goto c0
	}
c1:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(bV == 1) != 0 {
		goto c2
	}
c3:
	jn = m.G1
	if jn == 0 {
		goto c4
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jx = m.G1
	if jx == 1 {
		f = aK
		g = p
		h = q
		i = c
		j = d
		k = 5
		goto a
	}
	dL = dK
	goto bn
cW:
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 - 12
	i7 = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(i7)))
	i8 = *(*int32)(unsafe.Add(a, uint32(bT)))
	i9 = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	ja = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	aL = i8
	bU = i9
	aM = ja
	goto cX
u:
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = dJ
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 4
	jt = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = aL
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = aM
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 12
	dK = 0
	goto t
cY:
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je - 4
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	bV = jh
	goto cZ
c0:
	m.StepsLeft = b - 1
	Fn6851(m, aL)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		dJ = 0
		goto u
	}
	goto c1
c2:
	m.StepsLeft = b - 1
	jl = Fn6854(m, aL, bU, aM)
	a = m.M
	b = m.StepsLeft
	dI = 1
	jm = m.G1
	if jm == dI {
		dJ = dI
		goto u
	}
	goto c3
c4:
	dK = aM
	goto t
bo:
	jz = *(*int32)(unsafe.Add(a, _consts[7]))
	aN = jz
	goto bp
bq:
	jB = m.G1
	if jB == 2 {
		goto c5
	}
	aO = q
	bY = aN
	aP = 1
c6:
	jJ = m.G1
	if jJ == 2 {
		goto c7
	}
	bZ = 0
c8:
	jQ = m.G1
	dM = 0
	if base.B2i32(jQ == dM)|base.B2i32(bZ == dM) != 0 {
		goto c9
	}
da:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(bZ == 1) != 0 {
		goto db
	}
dc:
	jV = m.G1
	if jV == 0 {
		goto dd
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	j5 = m.G1
	if j5 == 1 {
		f = aN
		g = p
		h = q
		i = c
		j = d
		k = 6
		goto a
	}
	b1 = dP
	goto br
c5:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 12
	jF = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(jF)))
	jG = *(*int32)(unsafe.Add(a, uint32(bX)))
	jH = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	aO = jG
	bY = jH
	aP = jI
	goto c6
w:
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = dO
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 + 4
	j1 = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aO
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = aP
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 + 12
	dP = 0
	goto v
c7:
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM - 4
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	bZ = jP
	goto c8
c9:
	m.StepsLeft = b - 1
	Fn6851(m, aO)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == 1 {
		dO = 0
		goto w
	}
	goto da
db:
	m.StepsLeft = b - 1
	jT = Fn6854(m, aO, bY, aP)
	a = m.M
	b = m.StepsLeft
	dN = 1
	jU = m.G1
	if jU == dN {
		dO = dN
		goto w
	}
	goto dc
dd:
	dP = aP
	goto v
bs:
	j7 = *(*int32)(unsafe.Add(a, _consts[8]))
	J = j7
	goto bt
bu:
	m.StepsLeft = b - 1
	j9 = Fn114(m, c, 10)
	a = m.M
	b = m.StepsLeft
	ka = m.G1
	if ka == 1 {
		f = b1
		g = J
		h = q
		i = c
		j = d
		k = 7
		goto a
	}
	aQ = j9
	goto bv
bw:
	kc = m.G1
	if kc == 2 {
		goto de
	}
	aR = q
	b3 = J
	aS = aQ
df:
	kk = m.G1
	if kk == 2 {
		goto dg
	}
	b4 = 0
dh:
	kr = m.G1
	dQ = 0
	if base.B2i32(kr == dQ)|base.B2i32(b4 == dQ) != 0 {
		goto di
	}
dj:
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(b4 == 1) != 0 {
		goto dk
	}
dl:
	kw = m.G1
	if kw == 0 {
		goto dm
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	kG = m.G1
	if kG == 1 {
		f = aQ
		g = J
		h = q
		i = c
		j = d
		k = 8
		goto a
	}
	b6 = dT
	goto bx
de:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 12
	kg = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(kg)))
	kh = *(*int32)(unsafe.Add(a, uint32(b2)))
	ki = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	kj = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	aR = kh
	b3 = ki
	aS = kj
	goto df
y:
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = dS
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB + 4
	kC = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = aR
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = aS
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF + 12
	dT = 0
	goto x
dg:
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn - 4
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	b4 = kq
	goto dh
di:
	m.StepsLeft = b - 1
	Fn6851(m, aR)
	a = m.M
	b = m.StepsLeft
	ks = m.G1
	if ks == 1 {
		dS = 0
		goto y
	}
	goto dj
dk:
	m.StepsLeft = b - 1
	ku = Fn6854(m, aR, b3, aS)
	a = m.M
	b = m.StepsLeft
	dR = 1
	kv = m.G1
	if kv == dR {
		dS = dR
		goto y
	}
	goto dl
dm:
	dT = aS
	goto x
bA:
	dX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(b7) < uint32(dX) {
		goto dn
	}
	b8 = dX
do:
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aT = b8
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(kJ) < uint32(aT) {
		goto dq
	}
dr:
	kL = *(*int32)(unsafe.Add(a, _consts[9]))
	aU = b8
	aV = kL
	K = aT
	goto bB
dn:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b7
	b8 = b7
	goto do
dq:
	dY = aT - 1
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	if kK != 10 {
		aT = dY
		goto dp
	}
	goto dr
bC:
	kN = m.G1
	if kN == 2 {
		goto ds
	}
	aW = K
	ca = aU
	cb = aV
dt:
	kV = m.G1
	kW = m.G1
	if kW == 2 {
		goto du
	}
	dZ = 0
dv:
	if base.B2i32(kV == 0)|base.B2i32(dZ == 0) != 0 {
		goto dw
	}
	d1 = aW
dx:
	k5 = m.G1
	if k5 == 0 {
		goto dy
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	lf = m.G1
	if lf == 1 {
		f = aU
		g = aV
		h = K
		i = c
		j = d
		k = 9
		goto a
	}
	aX = d2
	goto bD
ds:
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ - 12
	kR = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(kR)))
	kS = *(*int32)(unsafe.Add(a, uint32(b9)))
	kT = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	kU = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	aW = kS
	ca = kT
	cb = kU
	goto dt
dz:
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = d0
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + 4
	lb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = aW
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(cc)+8)) = cb
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 12
	d2 = 0
	goto z
du:
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ - 4
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	dZ = k2
	goto dv
dw:
	d0 = 0
	m.StepsLeft = b - 1
	k3 = Fn5954(m, aW, ca, cb, d0)
	a = m.M
	b = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		goto dz
	}
	d1 = k3
	goto dx
dy:
	d2 = d1
	goto z
bE:
	d3 = 1
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(d4) < uint32(K) {
		goto dA
	}
	ce = d3
dB:
	*(*int32)(unsafe.Add(a, uint32(w))) = ce
	d8 = aX + 1
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = d8
	Y = ce
	Z = d8
	goto bF
dA:
	d5 = d3
	d6 = K
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = d6 - 1
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	d7 = base.B2i32(lh == 10) + d5
	if uint32(d4) < uint32(cd) {
		d5 = d7
		d6 = cd
		goto dC
	}
	ce = d7
	goto dB
bG:
	d9 = 0
	lj = m.G1
	if lj == 2 {
		goto dD
	}
	cf = d
	cg = 16874855
	aa = w
	ea = d9
dE:
	ls = m.G1
	if ls == 2 {
		goto dF
	}
	eb = d9
dG:
	lz = m.G1
	if lz == 0 {
		goto dH
	}
	ci = ea
dI:
	lB = m.G1
	ec = 0
	if base.B2i32(lB == ec)|base.B2i32(eb == ec) != 0 {
		goto dJ
	}
	ed = aa
dK:
	lE = m.G1
	if lE == 0 {
		goto dL
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	lO = m.G1
	if lO == 1 {
		f = aX
		g = Y
		h = Z
		i = c
		j = d
		k = 10
		goto a
	}
	cj = ee
	goto bH
dD:
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm - 16
	ln = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(ln)))
	lo = *(*int32)(unsafe.Add(a, uint32(aY)))
	lp = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	lq = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	lr = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	cf = lo
	cg = lp
	aa = lq
	ea = lr
	goto dE
dM:
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = 0
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ + 4
	lK = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cf
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = ci
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN + 16
	ee = 0
	goto A
dF:
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv - 4
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	eb = ly
	goto dG
dH:
	lA = m.G0
	ch = lA - 16
	m.G0 = ch
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = aa
	ci = ch
	goto dI
dJ:
	m.StepsLeft = b - 1
	lC = Fn5794(m, cf, cg, aa)
	a = m.M
	b = m.StepsLeft
	lD = m.G1
	if lD == 1 {
		goto dM
	}
	ed = lC
	goto dK
dL:
	m.G0 = ci + 16
	ee = ed
	goto A
bI:
	m.StepsLeft = b - 1
	lQ = Fn111(m, c, d, Y, Z)
	a = m.M
	b = m.StepsLeft
	lR = m.G1
	if lR == 1 {
		f = cj
		g = Y
		h = Z
		i = c
		j = d
		k = 11
		goto a
	}
	ef = lQ
	goto bJ
bK:
	lT = *(*int32)(unsafe.Add(a, _consts[8]))
	ab = lT
	goto bL
bM:
	m.StepsLeft = b - 1
	lV = Fn114(m, c, av)
	a = m.M
	b = m.StepsLeft
	lW = m.G1
	if lW == 1 {
		f = ab
		g = a0
		h = L
		i = c
		j = d
		k = 12
		goto a
	}
	a1 = lV
	goto bN
bO:
	lY = m.G1
	if lY == 2 {
		goto dN
	}
	a2 = L
	cl = ab
	cm = a1
dO:
	ma = m.G1
	if ma == 2 {
		goto dP
	}
	cn = 0
dQ:
	mh = m.G1
	eh = 0
	if base.B2i32(mh == eh)|base.B2i32(cn == eh) != 0 {
		goto dR
	}
dS:
	mj = m.G1
	if base.B2i32(mj == 0)|base.B2i32(cn == 1) != 0 {
		goto dT
	}
dU:
	mm = m.G1
	if mm == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	mw = m.G1
	if mw == 1 {
		f = ab
		g = a0
		h = L
		i = a1
		j = d
		k = 13
		goto a
	}
	goto bP
dN:
	lZ = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l5 - 12
	l6 = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(l6)))
	l7 = *(*int32)(unsafe.Add(a, uint32(ck)))
	l8 = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	l9 = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	a2 = l7
	cl = l8
	cm = l9
	goto dO
C:
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = ej
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr + 4
	ms = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(co))) = a2
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(co)+8)) = cm
	mt = m.G2
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = mv + 12
	goto B
dP:
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md - 4
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	cn = mg
	goto dQ
dR:
	m.StepsLeft = b - 1
	Fn6851(m, a2)
	a = m.M
	b = m.StepsLeft
	mi = m.G1
	if mi == 1 {
		ej = 0
		goto C
	}
	goto dS
dT:
	m.StepsLeft = b - 1
	mk = Fn6854(m, a2, cl, cm)
	a = m.M
	b = m.StepsLeft
	ei = 1
	ml = m.G1
	if ml == ei {
		ej = ei
		goto C
	}
	goto dU
bQ:
	my = m.G1
	if my == 2 {
		goto dV
	}
	cp = L
dW:
	mF = m.G1
	mG = m.G1
	if mG == 2 {
		goto dX
	}
	ek = 0
dY:
	if base.B2i32(mF == 0)|base.B2i32(ek == 0) != 0 {
		goto dZ
	}
d0:
	mO = m.G1
	if mO == 0 {
		goto d1
	}
d2:
	mZ = m.G1
	if mZ == 1 {
		f = ab
		g = a0
		h = L
		i = a1
		j = d
		k = 14
		goto a
	}
	goto bR
dV:
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB - 4
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	cp = mE
	goto dW
d3:
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = 0
	mR = m.G2
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	el = 4
	*(*int32)(unsafe.Add(a, uint32(mR))) = mT + el
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = cp
	mW = m.G2
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = mY + el
	goto d2
dX:
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ - 4
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	ek = mM
	goto dY
dZ:
	m.StepsLeft = b - 1
	Fn2486(m, cp, 6, 10)
	a = m.M
	b = m.StepsLeft
	mN = m.G1
	if mN == 1 {
		goto d3
	}
	goto d0
d1:
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn373(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, cb, cc, cd, ce, cf, A, cg, ch, ci, cj, ck, cl, cm, cn, g int32
	var f, bu, U, V, W, G, bv, co, cp, cq, cr, cs, ct, cu, h, cv int32
	var cw, bw, L, e, cx, cy, bx, by, ax, aV, X, cz, Y, bz, aW, aX int32
	var aY, cA, bA, cB, cC, bB, aZ, cD, bC, cE, a0, cF, bD, Z, ay, cG int32
	var bE, a1, cH, bF, bG, az, aA, d, cI, a2, cJ, cK, cL, cM, cN, aa int32
	var cO, cP, cQ, cR, cS, a3, a4, aB, bH, bI, cT, cU, cV, cW, cX, cY int32
	var cZ, bJ, c0, c1, a5, bK, c2, c3, c4, a6, a7, c5, bL, c6, c7, bM int32
	var c8, c9, da, db, dc, dd, de, ab, df, dg, dh, bN, bO, di, c, dj int32
	var bP, s, aC, N, H, dk, dl, w, dm, bQ, bR, a8, aD, O, dn, aE int32
	var a9, ba, do, dp, dq, bS, dr, ds, bb, bc, t, ac, aF, dt, bd, be int32
	var du, dv, aG, dw, dx, dy, dz, dA, bT, v, bU, ad, P, dB, dC, x int32
	var dD, bV, bW, bf, B, C, dE, aH, bg, bh, dF, dG, dH, bX, dI, dJ int32
	var I, dK, bY, aI, aJ, D, dL, bi, bj, dM, dN, bk, dO, Q, dP, bl int32
	var aK, bm, dQ, dR, aL, J, K, y, z, dS, dT, bZ, b0, aM, ae, bn int32
	var af, dU, aN, bo, bp, dV, dW, dX, bq, dY, b1, dZ, b2, u, d0, d1 int32
	var d2, br, bs, b3, d3, ag, b4, b5, b6, bt, b7, d4, R, ah, ai, aj int32
	var ak, al, d5, d6, d7, am, an, ao, S, ap, aq, d8, d9, ea, ar, as int32
	var at, T, au, av, eb, ec, ed, aw, aO, aP, aQ, aR, aS, aT, aU, ee int32
	var ef, eg, i, j, k, l, n, o, p, q, r, eh, ei, ej, ek, el int32
	var em, E, en, eo, ep int32
	var b8, b9, eq, er, ca, es int64
	var et float32
	F = 0
	cb = m.G1
	if cb == 2 {
		goto l
	}
	g = l0
	f = l1
	bu = F
	U = F
	V = F
	W = F
	G = F
	bv = F
m:
	co = m.G1
	if co == 2 {
		goto n
	}
	h = F
o:
	cv = m.G1
	if cv == 0 {
		goto p
	}
	L = bu
	e = bv
q:
	cx = m.G1
	if cx == 0 {
		goto r
	}
	ax = L
	aV = U
	X = V
s:
	cz = m.G1
	if cz == 0 {
		goto t
	}
	aX = aV
	aY = W
u:
	cA = m.G1
	bA = 0
	if base.B2i32(cA == bA)|base.B2i32(h == bA) != 0 {
		goto v
	}
w:
	cC = m.G1
	if cC == 0 {
		goto x
	}
	bB = aX
	aZ = aY
y:
	cD = m.G1
	if cD == 0 {
		goto z
	}
	az = g
	aA = ax
	d = bB
A:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(h == 1) != 0 {
		goto B
	}
	c = X
C:
	dj = m.G1
	if dj == 0 {
		goto D
	}
	s = az
	aC = aA
	N = aZ
	H = G
E:
	dk = m.G1
	if dk == 0 {
		goto F
	}
	a8 = aC
	aD = N
	O = H
G:
	dn = m.G1
	if dn == 0 {
		goto H
	}
	ba = a8
I:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(h == 2) != 0 {
		goto J
	}
K:
	dq = m.G1
	if dq == 0 {
		goto L
	}
	bS = ba
M:
	dr = m.G1
	if dr == 0 {
		goto N
	}
	t = s
	ac = bS
	aF = aD
O:
	dt = m.G1
	if dt == 0 {
		goto P
	}
	be = aF
Q:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(h == 3) != 0 {
		goto R
	}
S:
	aG = be
h:
	dw = m.G1
	if dw == 0 {
		goto T
	}
	v = t
	bU = ac
	ad = aG
	P = O
U:
	dB = m.G1
	if dB == 0 {
		goto V
	}
	bf = bU
	B = ad
	C = P
W:
	dE = m.G1
	if dE == 0 {
		goto X
	}
	bh = bf
Y:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(h == 4) != 0 {
		goto Z
	}
aa:
	dH = m.G1
	if dH == 0 {
		goto ab
	}
	bX = bh
ac:
	dI = m.G1
	if dI == 0 {
		goto ad
	}
	aI = v
	aJ = bX
	D = d
ae:
	dL = m.G1
	if dL == 0 {
		goto af
	}
	bj = aJ
ag:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(h == 5) != 0 {
		goto ah
	}
ai:
	bk = bj
i:
	dO = m.G1
	if dO == 0 {
		goto aj
	}
	aK = aI
	bm = bk
ak:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(h == 6) != 0 {
		goto al
	}
am:
	aL = aK
	J = bm
	K = D
	y = B
	z = C
c:
	dS = m.G1
	if dS == 0 {
		goto an
	}
	aM = aL
	ae = J
	bn = K
	af = c
ao:
	dU = m.G1
	if dU == 0 {
		goto ap
	}
	bp = bn
aq:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(h == 7) != 0 {
		goto ar
	}
as:
	dX = m.G1
	if dX == 0 {
		goto at
	}
	bq = bp
au:
	dY = m.G1
	if dY == 0 {
		goto av
	}
	u = aM
aw:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(h == 8) != 0 {
		goto ax
	}
ay:
	d2 = m.G1
	if d2 == 0 {
		goto az
	}
	R = u
	ah = ae
	ai = bq
	aj = af
	ak = y
	al = z
d:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(h == 9) != 0 {
		goto aA
	}
aB:
	d7 = m.G1
	if d7 == 0 {
		goto aC
	}
	am = R
	an = ah
	ao = ai
	S = aj
	ap = ak
	aq = al
e:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(h == 10) != 0 {
		goto aD
	}
aE:
	ea = m.G1
	if ea == 0 {
		goto aF
	}
	ar = am
	as = an
	at = ao
	T = S
	au = ap
	av = aq
f:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(h == 11) != 0 {
		goto aG
	}
aH:
	ed = m.G1
	if ed == 0 {
		goto aI
	}
	aw = ar
	aO = f
	aP = as
	aQ = at
	aR = T
	aS = au
	aT = av
	aU = e
g:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(h == 12) != 0 {
		goto aJ
	}
aK:
	eg = m.G1
	if eg == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 32
	cf = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(A)))
	ch = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(A)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(A)+24))
	cm = *(*int32)(unsafe.Add(a, uint32(A)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(A)+4))
	g = cg
	f = cn
	bu = ch
	U = ci
	V = cj
	W = ck
	G = cl
	bv = cm
	goto m
a:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = r
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(E))) = i
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = q
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 32
	m.StepsLeft = b
	return 0
n:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	h = cu
	goto o
p:
	cw = m.G0
	bw = cw - 16
	m.G0 = bw
	L = base.B2i32(g == 0)
	e = bw
	goto q
r:
	if L != 0 {
		R = g
		ah = L
		ai = U
		aj = V
		ak = W
		al = G
		goto d
	}
	if g&3 != 0 {
		R = g
		ah = L
		ai = U
		aj = V
		ak = W
		al = G
		goto d
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g)))
	if cy&31 != 12 {
		R = g
		ah = L
		ai = U
		aj = V
		ak = W
		al = G
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(g)+16))
	by = bx & -2
	ax = by
	aV = by
	X = bx
	goto s
t:
	Y = aV
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = base.B2i32(Y == 17163796)
	if Y == 17163796 {
		bB = Y
		aZ = bz
		goto y
	}
	aW = *(*int32)(unsafe.Add(a, uint32(Y)+52))
	if aW != 0 {
		Y = aW
		goto aM
	}
	aX = aW
	aY = bz
	goto u
v:
	m.StepsLeft = b - 1
	Fn2371(m, ax, 17163796)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		i = g
		j = f
		k = ax
		l = aX
		n = X
		o = aY
		p = G
		q = e
		r = 0
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bC = g + 20
	if X&1 == 0 {
		goto aN
	}
	a0 = bC
aO:
	cF = *(*int32)(unsafe.Add(a, uint32(a0)))
	if g == 0 {
		goto j
	}
	if g&3 != 0 {
		goto j
	}
	Z = g + 4
b:
	ay = *(*int32)(unsafe.Add(a, uint32(Z)))
	if ay == 0 {
		goto aP
	}
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	if cG&8220 != 0 {
		goto aQ
	}
	bF = ay
aR:
	bG = bF
aS:
	az = bG
	aA = cF
	d = a0
	goto A
aN:
	cE = *(*int32)(unsafe.Add(a, uint32(bC)))
	a0 = cE
	goto aO
j:
	switch g {
	case 0:
		Z = 18652948
		goto b
	default:
	case 2:
		goto aT
	case 6:
		goto aU
	}
	if g&1 != 0 {
		goto aV
	}
	bD = 18654428
aW:
	Z = bD
	goto b
aU:
	Z = 18652944
	goto b
aT:
	Z = 18652940
	goto b
aV:
	bD = 18652876
	goto aW
aP:
	bG = 0
	goto aS
aQ:
	bE = ay
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(bE+20)))
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	if cH&8220 != 0 {
		bE = a1
		goto aX
	}
	bF = a1
	goto aR
B:
	a2 = 0
	cJ = m.G1
	if cJ == 2 {
		goto aY
	}
	a3 = az
	a4 = 36
	aB = 17163796
	bH = a2
	bI = a2
aZ:
	cT = m.G1
	if cT == 2 {
		goto a0
	}
	bJ = a2
a1:
	c0 = m.G1
	if c0 == 0 {
		goto a2
	}
	a6 = bH
	a7 = bI
a3:
	c5 = m.G1
	bL = 0
	if base.B2i32(c5 == bL)|base.B2i32(bJ == bL) != 0 {
		goto a4
	}
	bM = aB
a5:
	c8 = m.G1
	if c8 == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bO = 1
	di = m.G1
	if di == bO {
		i = az
		j = f
		k = aA
		l = d
		n = X
		o = aZ
		p = G
		q = e
		r = bO
		goto a
	}
	c = bN
	goto C
aY:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 20
	cN = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(aa)))
	cP = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	a3 = cO
	a4 = cP
	aB = cQ
	bH = cS
	bI = cR
	goto aZ
a7:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = a3
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = a6
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 20
	bN = 0
	goto k
a0:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	bJ = cZ
	goto a1
a2:
	c1 = m.G0
	a5 = c1 - 16
	m.G0 = a5
	bK = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = bK
	c2 = *(*int32)(unsafe.Add(a, uint32(bK+28)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2+12)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3+328)))
	a6 = c4
	a7 = a5
	goto a3
a4:
	m.StepsLeft = b - 1
	c6 = Fn2826(m, a6, a3, a4, aB)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		goto a7
	}
	bM = c6
	goto a5
a6:
	m.G0 = a7 + 16
	bN = bM
	goto k
D:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = c + 20
	aC = aA & 128
	N = bP
	H = bP & 1
	goto E
F:
	if aC != 0 {
		v = s
		bU = aC
		ad = N
		P = H
		goto U
	}
	if H == 0 {
		goto a8
	}
	w = s
a9:
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = 1
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 5335732447000657921
	b8 = 0
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = b8
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = b8
	*(*int64)(unsafe.Add(a, uint32(w))) = 131
	if c == 0 {
		am = s
		an = w
		ao = d
		S = c
		ap = N
		aq = H
		goto e
	}
	if c&3 != 0 {
		am = s
		an = w
		ao = d
		S = c
		ap = N
		aq = H
		goto e
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c)))
	if dm&31 != 12 {
		am = s
		an = w
		ao = d
		S = c
		ap = N
		aq = H
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bR = bQ & -2
	a8 = bR
	aD = bR
	O = bQ
	goto G
a8:
	dl = *(*int32)(unsafe.Add(a, uint32(s)))
	w = dl
	goto a9
H:
	aE = a8
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aE == 17163796 {
		bS = aE
		goto M
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(aE)+52))
	if a9 != 0 {
		aE = a9
		goto ba
	}
	ba = a9
	goto I
J:
	m.StepsLeft = b - 1
	Fn2371(m, aD, 17163796)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		i = s
		j = f
		k = ba
		l = d
		n = c
		o = aD
		p = O
		q = e
		r = 2
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if O&1 == 0 {
		goto bb
	}
	bb = s
bc:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = bc
	t = bb
	ac = bc
	aF = base.B2i32(bc == 0)
	goto O
bb:
	ds = *(*int32)(unsafe.Add(a, uint32(s)))
	bb = ds
	goto bc
P:
	if aF != 0 {
		aG = aF
		goto h
	}
	bd = ac & 3
	if bd != 0 {
		aG = bd
		goto h
	}
	be = bd
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2819(m, c, ac)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		i = t
		j = f
		k = ac
		l = d
		n = c
		o = be
		p = O
		q = e
		r = 3
		goto a
	}
	goto S
T:
	dx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = 1
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = dx
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = 0
	et = *(*float32)(unsafe.Add(a, uint32(d)+12))
	*(*float32)(unsafe.Add(a, uint32(t)+12)) = et
	dy = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = dz & 66977792
	dA = *(*int32)(unsafe.Add(a, uint32(d)))
	bT = dA | 130
	*(*int32)(unsafe.Add(a, uint32(t))) = bT
	aL = t
	J = bT
	K = d
	y = aG
	z = O
	goto c
V:
	if P == 0 {
		goto bd
	}
	x = v
be:
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = 1
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 5335732447000657921
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = b9
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = b9
	*(*int64)(unsafe.Add(a, uint32(x))) = 131
	if c == 0 {
		ar = v
		as = x
		at = d
		T = c
		au = ad
		av = P
		goto f
	}
	if c&3 != 0 {
		ar = v
		as = x
		at = d
		T = c
		au = ad
		av = P
		goto f
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)))
	if dD&31 != 12 {
		ar = v
		as = x
		at = d
		T = c
		au = ad
		av = P
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bW = bV & -2
	bf = bW
	B = bW
	C = bV
	goto W
bd:
	dC = *(*int32)(unsafe.Add(a, uint32(v)))
	x = dC
	goto be
X:
	aH = bf
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aH == 17163796 {
		bX = aH
		goto ac
	}
	bg = *(*int32)(unsafe.Add(a, uint32(aH)+52))
	if bg != 0 {
		aH = bg
		goto bf
	}
	bh = bg
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn2371(m, B, 17163796)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		i = v
		j = f
		k = bh
		l = d
		n = c
		o = B
		p = C
		q = e
		r = 4
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	if C&1 == 0 {
		goto bg
	}
	I = v
bh:
	dK = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = dK
	eq = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = er
	ca = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = ca
	es = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(I))) = es
	bY = base.I32_wrap_i64(ca)
	aI = I
	aJ = base.B2i32(bY == 0)
	D = bY
	goto ae
bg:
	dJ = *(*int32)(unsafe.Add(a, uint32(v)))
	I = dJ
	goto bh
af:
	if aJ != 0 {
		bk = aJ
		goto i
	}
	bi = D & 3
	if bi != 0 {
		bk = bi
		goto i
	}
	bj = bi
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn2819(m, c, D)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		i = aI
		j = f
		k = bj
		l = D
		n = c
		o = B
		p = C
		q = e
		r = 5
		goto a
	}
	goto ai
aj:
	Q = *(*int32)(unsafe.Add(a, uint32(aI)+32))
	dP = base.B2i32(Q == 0)
	if Q == 0 {
		aL = Q
		J = dP
		K = D
		y = B
		z = C
		goto c
	}
	bl = Q & 3
	if bl != 0 {
		aL = Q
		J = bl
		K = D
		y = B
		z = C
		goto c
	}
	aK = Q
	bm = bl
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2819(m, c, aK)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		i = aK
		j = f
		k = bm
		l = D
		n = c
		o = B
		p = C
		q = e
		r = 6
		goto a
	}
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	if c == 0 {
		aw = c
		aO = f
		aP = J
		aQ = K
		aR = c
		aS = y
		aT = z
		aU = e
		goto g
	}
	if c&3 != 0 {
		aw = c
		aO = f
		aP = J
		aQ = K
		aR = c
		aS = y
		aT = z
		aU = e
		goto g
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c)))
	if dT&31 != 12 {
		aw = c
		aO = f
		aP = J
		aQ = K
		aR = c
		aS = y
		aT = z
		aU = e
		goto g
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b0 = bZ & -2
	aM = c
	ae = b0
	bn = b0
	af = bZ
	goto ao
ap:
	aN = bn
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aN == 17163796 {
		bq = aN
		goto au
	}
	bo = *(*int32)(unsafe.Add(a, uint32(aN)+52))
	if bo != 0 {
		aN = bo
		goto bi
	}
	bp = bo
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn2371(m, ae, 17163796)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		i = aM
		j = f
		k = ae
		l = bp
		n = af
		o = y
		p = z
		q = e
		r = 7
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	b1 = aM + 20
	if af&1 != 0 {
		goto bj
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = dZ
bk:
	u = b2
	goto aw
bj:
	b2 = b1
	goto bk
ax:
	m.StepsLeft = b - 1
	Fn365(m, u)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		i = u
		j = f
		k = ae
		l = bq
		n = af
		o = y
		p = z
		q = e
		r = 8
		goto a
	}
	goto ay
az:
	br = *(*int32)(unsafe.Add(a, uint32(u)))
	if br&2 == 0 {
		goto bl
	}
	bt = br
bm:
	if bt&128 != 0 {
		goto bn
	}
	b7 = -133
bo:
	*(*int32)(unsafe.Add(a, uint32(u))) = bt & b7
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = f
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.G0 = e + 16
	m.StepsLeft = b
	return d4
bl:
	bs = *(*int32)(unsafe.Add(a, uint32(u)+20))
	b3 = 63
	d3 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	ag = bs&b3 - d3 + int32(uint32(bs)>>12)&31*3600 + int32(uint32(bs)>>6)&b3*60
	b4 = 86400
	if 86399 < uint32(ag) {
		goto bp
	}
	b5 = ag
bq:
	if ag < 0 {
		goto br
	}
	b6 = b5
bs:
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = b6
	bt = br | 2
	goto bm
bp:
	b5 = ag - b4
	goto bq
br:
	b6 = ag + b4
	goto bs
bn:
	b7 = -13
	goto bo
aA:
	m.StepsLeft = b - 1
	Fn2372(m, R, 16855314)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		i = R
		j = f
		k = ah
		l = ai
		n = aj
		o = ak
		p = al
		q = e
		r = 9
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	m.StepsLeft = b - 1
	Fn2372(m, S, 16855314)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		i = am
		j = f
		k = an
		l = ao
		n = S
		o = ap
		p = aq
		q = e
		r = 10
		goto a
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	m.StepsLeft = b - 1
	Fn2372(m, T, 16855314)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		i = ar
		j = f
		k = as
		l = at
		n = T
		o = au
		p = av
		q = e
		r = 11
		goto a
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	m.StepsLeft = b - 1
	Fn2372(m, aw, 16855314)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		i = aw
		j = aO
		k = aP
		l = aQ
		n = aR
		o = aS
		p = aT
		q = aU
		r = 12
		goto a
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn480(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, hz, hA, hB, hC, hD, Z, hE, hF, hG, hH, hI, hJ, aS, eG, eH int32
	var aa, q, r, hK, hL, hM, hN, hO, hP, hQ, f, hR, hS, cB, aT, c int32
	var hT, eI, eJ, eK, hU, hV, cC, hW, hX, G, p, hY, ao, cD, cE, aU int32
	var hZ, aV, h0, h1, h2, h3, h4, aW, h5, h6, h7, eL, eM, eN, h8, h9 int32
	var ia, ib, ic, id, ie, cF, ig, ih, cG, eO, ii, aX, aY, cH, ij, eP int32
	var ik, il, H, im, cI, in, io, ip, eQ, iq, ir, eR, eS, eT, is, it int32
	var iu, iv, iw, ix, aZ, iy, iz, iA, eU, eV, iB, cJ, iC, cK, a0, iD int32
	var a1, iE, iF, iG, iH, iI, a2, iJ, iK, iL, eW, eX, eY, iM, iN, iO int32
	var iP, iQ, iR, iS, cL, iT, iU, cM, eZ, iV, a3, a4, cN, iW, e0, iX int32
	var iY, I, iZ, cO, i0, i1, i2, e1, i3, i4, e2, e3, e4, i5, i6, i7 int32
	var i8, i9, ja, a5, jb, jc, jd, e5, je, cP, jf, cQ, a6, jg, a7, jh int32
	var ji, jj, jk, jl, a8, jm, jn, jo, e6, e7, e8, jp, jq, jr, js, jt int32
	var ju, jv, cR, jw, jx, cS, e9, jy, a9, ba, cT, jz, fa, jA, jB, J int32
	var jC, cU, jD, jE, jF, fb, jG, jH, fc, fd, fe, jI, jJ, jK, jL, jM int32
	var jN, bb, jO, jP, jQ, ff, jR, cV, jS, fg, fh, jT, bc, ap, jU, bd int32
	var jV, jW, jX, jY, jZ, be, j0, j1, j2, fi, fj, fk, j3, j4, j5, j6 int32
	var j7, j8, j9, cW, ka, kb, cX, fl, kc, bf, bg, cY, kd, fm, ke, kf int32
	var K, kg, cZ, kh, ki, kj, fn, kk, kl, fo, fp, fq, km, kn, ko, kp int32
	var kq, kr, bh, ks, kt, ku, fr, kv, c0, kw, u, c1, kx, fs, aq, d int32
	var e, ky, kz, kA, ft, c2, c3, c4, bi, kB, bj, kC, kD, kE, kF, kG int32
	var bk, kH, kI, kJ, kK, bl, c5, fu, fv, kL, kM, kN, kO, kP, kQ, kR int32
	var fw, kS, kT, kU, c6, c7, kV, fx, kW, kX, fy, kY, kZ, k0, k1, k2 int32
	var k3, k4, bm, k5, k6, k7, fz, k8, ar, k9, fA, la, lb, fB, lc, ld int32
	var A, L, le, fC, lf, lg, lh, c8, li, fD, fE, c9, fF, da, lj, bn int32
	var lk, ll, lm, ln, lo, bo, lp, lq, lr, fG, fH, fI, ls, lt, lu, lv int32
	var lw, lx, ly, db, lz, lA, dc, fJ, lB, bp, bq, dd, lC, fK, lD, lE int32
	var N, lF, de, lG, lH, lI, fL, lJ, lK, fM, fN, fO, lL, lM, lN, lO int32
	var lP, lQ, br, lR, lS, lT, fP, lU, df, lV, dg, dh, s, lW, lX, fQ int32
	var di, fR, lY, lZ, l1, bs, bt, l2, fS, l3, l4, l5, l6, l7, dj, l8 int32
	var l9, ma, bu, bv, fT, mb, mc, md, me, mf, mg, mh, fU, mi, mj, fV int32
	var as, mk, fW, ml, mm, dk, mn, mo, mp, mq, fX, mr, ms, fY, dl, mt int32
	var mu, mv, mw, mx, my, dm, mz, mA, mB, fZ, mC, bw, mD, bx, mE, mF int32
	var f0, dn, f1, mG, mH, mI, by, at, mJ, do, mK, mL, mM, mN, mO, au int32
	var mP, mQ, mR, mS, mT, v, av, O, f2, ae, mU, mV, mW, mX, mY, mZ int32
	var m0, aw, m1, ax, m2, m3, dp, dq, m4, f3, m5, m6, af, m7, f4, m8 int32
	var P, ay, m9, na, nb, f5, nc, nd, f6, ne, dr, nf, ng, bz, nh, ni int32
	var nj, f7, f8, nk, az, bA, bB, nl, nm, nn, bC, bD, bE, bF, no, np int32
	var nq, nr, ns, nt, aA, nu, nv, nw, bG, nx, ds, ny, bH, bI, nz, dt int32
	var nA, nB, nC, nD, nE, du, nF, nG, nH, bJ, f9, ga, nI, nJ, nK, nL int32
	var nM, nN, nO, bK, nP, nQ, dv, Q, bL, nR, gb, nS, nT, ag, nU, nV int32
	var bM, nW, nX, bN, bO, nY, gc, nZ, n0, aB, ah, n1, n2, bP, n3, n4 int32
	var n5, dw, dx, n6, dy, dz, dA, dB, n7, n8, n9, oa, ob, oc, dC, od int32
	var oe, of, gd, og, dD, oh, dE, ge, gf, ai, oi, oj, aC, gg, ok, bQ int32
	var ol, om, on, oo, op, bR, oq, or, os, gh, gi, gj, ot, ou, ov, ow int32
	var ox, oy, oz, dF, oA, oB, dG, gk, oC, bS, bT, dH, oD, gl, oE, oF int32
	var R, oG, dI, oH, oI, oJ, gm, oK, oL, gn, gp, gq, oM, oN, oO, oP int32
	var oQ, oR, bU, oS, oT, oU, gr, oV, dJ, oW, dK, oX, bV, oY, oZ, o0 int32
	var o1, o2, bW, o3, o4, o5, gs, gt, gu, o6, o7, o8, o9, pa, pb, pc int32
	var dL, pd, pe, dM, gv, pf, bX, bY, dN, pg, gw, ph, pi, S, pj, dO int32
	var pk, pl, pm, gx, pn, po, gy, gz, gA, pp, pq, pr, ps, pt, pu, bZ int32
	var pv, pw, px, gB, py, dP, pz, dQ, dR, w, pA, pB, gC, dS, gD, pC int32
	var pD, pE, b0, b1, pF, gE, pG, pH, pI, pJ, pK, dT, pL, pM, pN, b2 int32
	var b3, gF, pO, pP, pQ, pR, pS, pT, pU, gG, pV, pW, gH, aD, pX, gI int32
	var pY, pZ, dU, p0, p1, p2, p3, gJ, p4, p5, gK, dV, p6, p7, p8, p9 int32
	var qa, qb, dW, qc, qd, qe, gL, qf, b4, qg, b5, qh, qi, gM, dX, gN int32
	var qj, qk, ql, b6, aE, qm, dY, qn, qo, qp, qq, qr, aF, qs, qt, qu int32
	var qv, qw, x, aG, T, gO, aj, qx, qy, qz, qA, qB, qC, qD, aH, qE int32
	var aI, qF, qG, dZ, d0, qH, gP, qI, qJ, ak, qK, gQ, qL, U, aJ, qM int32
	var qN, qO, gR, qP, qQ, gS, qR, d1, qS, qT, b7, qU, qV, qW, gT, gU int32
	var qX, aK, b8, b9, qY, qZ, q0, ca, cb, cc, cd, q1, q2, q3, q4, q5 int32
	var q6, aL, q7, q8, q9, ce, ra, d2, rb, cf, cg, rc, d3, rd, re, rf int32
	var rg, rh, d4, ri, rj, rk, ch, gV, gW, rl, rm, rn, ro, rp, rq, rr int32
	var ci, rs, rt, d5, V, cj, ru, gX, rv, rw, al, rx, ry, ck, rz, rA int32
	var cl, cm, rB, gY, rC, rD, aM, am, rE, rF, cn, rG, rH, rI, d6, d7 int32
	var rJ, d8, d9, ea, eb, rK, rL, rM, rN, rO, rP, ec, rQ, rR, rS, gZ int32
	var rT, ed, rU, ee, g0, g1, aN, rV, rW, aO, g2, rX, co, rY, rZ, r0 int32
	var r1, r2, cp, r3, r4, r5, g3, g4, g5, r6, r7, r8, r9, sa, sb, sc int32
	var ef, sd, se, eg, g6, sf, cq, cr, eh, sg, g7, sh, si, W, sj, ei int32
	var sk, sl, sm, g8, sn, so, g9, ha, hb, sp, sq, sr, ss, st, su, cs int32
	var sv, sw, sx, hc, sy, ej, sz, ek, sA, ct, sB, sC, sD, sE, sF, cu int32
	var sG, sH, sI, hd, he, hf, sJ, sK, sL, sM, sN, sO, sP, el, sQ, sR int32
	var em, hg, sS, cv, cw, en, sT, hh, sU, sV, X, sW, eo, sX, sY, sZ int32
	var hi, s0, s1, hj, hk, hl, s2, s3, s4, s5, s6, s7, cx, s8, s9, ta int32
	var hm, tb, hn, y, B, C, D, E, tc, ho, ep, eq, er, es, td, te int32
	var cy, tf, tg, th, hp, hq, hr, hs, ht, ti, tj, et, eu, tk, tl, tm int32
	var g, h, i, j, k, l, n, tn, to, tp, tq, tr, ts, ab, tt, tu int32
	var tv int32
	var tw, ev, Y, hu, tx, hv, aP, ty, ew, cz, tz, ex, cA, tA, ey, hw float64
	var hx, an, tB, ez, ac, aQ, aR, tC, eA, t, tD, eB, tE, eC, z, tF float64
	var eD, tG, eE, F, eF, hy, o float64
	_, _, _ = lh, na, qN
	ad = 0
	hz = m.G1
	if hz == 2 {
		goto Z
	}
	aS = l0
	eG = ad
	eH = ad
	aa = ad
	q = ad
	r = ad
	ev = float64(0)
aa:
	hK = m.G1
	if hK == 2 {
		goto ab
	}
	f = ad
ac:
	hR = m.G1
	if hR == 0 {
		goto ad
	}
	aT = eG
	c = eH
ae:
	hT = m.G1
	eI = 0
	if base.B2i32(hT == eI)|base.B2i32(f == eI) != 0 {
		goto af
	}
ag:
	hV = m.G1
	if hV == 0 {
		goto ah
	}
	G = aS
	p = aT
	Y = ev
ai:
	hY = m.G1
	if hY == 0 {
		goto aj
	}
	cE = G
	aU = aa
	aP = Y
ak:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(f == 1) != 0 {
		goto al
	}
	cJ = cE
am:
	iC = m.G1
	if iC == 0 {
		y = cJ
		B = p
		C = aU
		D = q
		E = r
		F = aP
		goto b
	}
	cK = cJ
	a0 = aU
	cz = aP
an:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(f == 2) != 0 {
		goto ao
	}
	cP = cK
ap:
	jf = m.G1
	if jf == 0 {
		y = cP
		B = p
		C = a0
		D = q
		E = r
		F = cz
		goto b
	}
	cQ = cP
	a6 = a0
	cA = cz
aq:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(f == 3) != 0 {
		goto ar
	}
	cV = cQ
as:
	jS = m.G1
	if jS == 0 {
		y = cV
		B = p
		C = a6
		D = q
		E = r
		F = cA
		goto b
	}
	fg = cV
	fh = a6
	hw = cA
at:
	jT = m.G1
	if jT != 0 {
		goto au
	}
	hx = float64(0)
av:
	bc = fg
	ap = fh
	an = hx
t:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(f == 4) != 0 {
		goto aw
	}
	c0 = bc
ax:
	kw = m.G1
	if kw == 0 {
		y = c0
		B = p
		C = ap
		D = q
		E = r
		F = an
		goto b
	}
	u = c0
	c1 = ap
	ac = an
u:
	kx = m.G1
	if kx == 0 {
		goto ay
	}
	aq = c1
	d = q
	e = r
az:
	ky = m.G1
	if ky == 0 {
		goto aA
	}
	c4 = p
	bi = aq
aB:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(f == 5) != 0 {
		goto aC
	}
	ar = c4
aD:
	k9 = m.G1
	if k9 == 0 {
		goto aE
	}
	A = ar
	L = bi
aF:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(f == 6) != 0 {
		goto aG
	}
aH:
	lg = m.G1
	if lg == 0 {
		goto aI
	}
	da = u
	aR = ac
aJ:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(f == 7) != 0 {
		goto aK
	}
	df = da
aL:
	lV = m.G1
	if lV == 0 {
		y = df
		B = A
		C = L
		D = d
		E = e
		F = aR
		goto b
	}
	dg = df
	dh = A
	s = L
	t = aR
v:
	lW = m.G1
	if lW == 0 {
		goto aM
	}
	bs = dg
	bt = dh
aN:
	l2 = m.G1
	if base.B2i32(l2 == 0)|base.B2i32(f == 8) != 0 {
		goto aO
	}
	bw = bs
aP:
	mD = m.G1
	if mD != 0 {
		goto aQ
	}
	bx = base.B2i32(bw != 2)
aR:
	mE = m.G1
	if mE == 0 {
		goto aS
	}
	by = bw
	at = bx
aT:
	mJ = m.G1
	if base.B2i32(mJ == 0)|base.B2i32(f == 9) != 0 {
		goto aU
	}
	ds = by
aV:
	ny = m.G1
	if ny == 0 {
		gf = ds
		ai = at
		goto aW
	}
	bH = ds
	bI = at
aX:
	nz = m.G1
	if base.B2i32(nz == 0)|base.B2i32(f == 10) != 0 {
		goto aY
	}
	dD = bH
aZ:
	oh = m.G1
	if oh == 0 {
		goto a0
	}
	ge = dD
a1:
	gf = ge
	ai = bI
aW:
	oi = m.G1
	oj = m.G1
	if oj != 0 {
		goto a2
	}
	aC = base.B2i32(0 <= d)
a3:
	if aC != 0 {
		goto a4
	}
	gg = 1
a5:
	if gg != 0 {
		goto a6
	}
	dK = aC
a7:
	oX = m.G1
	if base.B2i32(oX == 0)|base.B2i32(f == 12) != 0 {
		goto a8
	}
	dP = dK
a9:
	pz = m.G1
	if pz == 0 {
		y = dP
		B = ai
		C = s
		D = d
		E = e
		F = t
		goto b
	}
	dQ = dP
	dR = ai
	w = s
	z = t
w:
	pA = m.G1
	if pA == 0 {
		goto ba
	}
	b0 = dQ
	b1 = dR
bb:
	pF = m.G1
	if base.B2i32(pF == 0)|base.B2i32(f == 13) != 0 {
		goto bc
	}
	b4 = b0
bd:
	qg = m.G1
	if qg != 0 {
		goto be
	}
	b5 = base.B2i32(b4 != 2)
bf:
	qh = m.G1
	if qh == 0 {
		goto bg
	}
	b6 = b4
	aE = b5
bh:
	qm = m.G1
	if base.B2i32(qm == 0)|base.B2i32(f == 14) != 0 {
		goto bi
	}
	d2 = b6
bj:
	rb = m.G1
	if rb == 0 {
		g1 = d2
		aN = aE
		goto bk
	}
	cf = d2
	cg = aE
bl:
	rc = m.G1
	if base.B2i32(rc == 0)|base.B2i32(f == 15) != 0 {
		goto bm
	}
	ed = cf
bn:
	rU = m.G1
	if rU == 0 {
		goto bo
	}
	g0 = ed
bp:
	g1 = g0
	aN = cg
bk:
	rV = m.G1
	rW = m.G1
	if rW != 0 {
		goto bq
	}
	aO = base.B2i32(0 <= d)
br:
	if aO != 0 {
		goto bs
	}
	g2 = 1
bt:
	if g2 != 0 {
		goto bu
	}
	ek = aO
bv:
	sA = m.G1
	if base.B2i32(sA == 0)|base.B2i32(f == 17) != 0 {
		goto bw
	}
	hn = ek
bx:
	y = hn
	B = aN
	C = w
	D = d
	E = e
	F = z
b:
	tc = m.G1
	if tc == 0 {
		goto by
	}
	ho = y
	ep = B
	eq = C
	er = D
	es = E
	eF = F
bz:
	td = m.G1
	if td == 0 {
		goto bA
	}
	cy = ho
bB:
	tf = m.G1
	if base.B2i32(tf == 0)|base.B2i32(f == 18) != 0 {
		goto bC
	}
bD:
	th = m.G1
	if th == 0 {
		goto bE
	}
	hp = cy
	hq = ep
	hr = eq
	hs = er
	ht = es
	hy = eF
bF:
	ti = m.G1
	if ti == 0 {
		goto bG
	}
	et = hp
	eu = c
bH:
	tk = m.G1
	if base.B2i32(tk == 0)|base.B2i32(f == 19) != 0 {
		goto bI
	}
bJ:
	tm = m.G1
	if tm == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 32
	hD = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(hD)))
	hE = *(*int32)(unsafe.Add(a, uint32(Z)))
	hF = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	tw = *(*float64)(unsafe.Add(a, uint32(Z)+12))
	hG = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	hH = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	hI = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	hJ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aS = hE
	eG = hJ
	eH = hF
	aa = hG
	q = hH
	r = hI
	ev = tw
	goto aa
a:
	tn = m.G2
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	*(*int32)(unsafe.Add(a, uint32(to))) = n
	tp = m.G2
	tq = m.G2
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	*(*int32)(unsafe.Add(a, uint32(tp))) = tr + 4
	ts = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(ts)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = g
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = i
	*(*float64)(unsafe.Add(a, uint32(ab)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(ab)+28)) = l
	tt = m.G2
	tu = m.G2
	tv = *(*int32)(unsafe.Add(a, uint32(tu)))
	*(*int32)(unsafe.Add(a, uint32(tt))) = tv + 32
	m.StepsLeft = b
	return 0
ab:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 4
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	f = hQ
	goto ac
ad:
	hS = m.G0
	cB = hS - 48
	m.G0 = cB
	aT = cB + 40
	c = cB
	goto ae
af:
	eJ = 0
	eK = 1
	m.StepsLeft = b - 1
	Fn514(m, aT, aS, eJ, eK)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == eK {
		g = aS
		h = aT
		i = c
		j = aa
		k = q
		l = r
		o = ev
		n = eJ
		goto a
	}
	goto ag
ah:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cC
	hW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = hW
	hX = int32(*(*uint16)(unsafe.Add(a, uint32(cC)+12)))
	G = cC
	p = hX
	Y = math.Float64frombits(uint64(0x7ff8000000000000))
	goto ai
aj:
	switch p {
	case 0:
		bc = G
		ap = aa
		an = Y
		goto t
	case 1:
		fg = G
		fh = aa
		hw = Y
		goto at
	case 2:
		u = G
		c1 = aa
		ac = Y
		goto u
	case 3:
		cK = G
		a0 = aa
		cz = Y
		goto an
	default:
	}
	ao = p - 65533
	switch ao {
	case 0:
		cQ = G
		a6 = ao
		cA = Y
		goto aq
	default:
		u = G
		c1 = ao
		ac = Y
		goto u
	case 2:
	}
	hu = *(*float64)(unsafe.Add(a, _consts[11]))
	cD = base.F64_eq(hu, float64(0))
	if cD != 0 {
		bc = cD
		ap = ao
		an = hu
		goto t
	}
	tx = *(*float64)(unsafe.Add(a, _consts[12]))
	hv = base.F64_mul(tx, math.Float64frombits(uint64(0x8000000000000000)))
	*(*float64)(unsafe.Add(a, _consts[11])) = hv
	cE = cD
	aU = ao
	aP = hv
	goto ak
al:
	aV = 0
	h0 = m.G1
	if h0 == 2 {
		goto bL
	}
	ew = aP
	eL = aV
	eM = aV
	eN = aV
bM:
	h8 = m.G1
	if h8 == 2 {
		goto bN
	}
	cF = aV
bO:
	ig = m.G1
	if ig == 0 {
		goto bP
	}
	aX = eL
	aY = eM
	cH = eN
bQ:
	ij = m.G1
	eP = 0
	if base.B2i32(ij == eP)|base.B2i32(cF == eP) != 0 {
		goto bR
	}
	H = aX
bS:
	im = m.G1
	if im == 0 {
		goto bT
	}
	cI = aY
bU:
	in = m.G1
	if in == 0 {
		goto bV
	}
bW:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(cF == 1) != 0 {
		goto bX
	}
c:
	ir = m.G1
	if ir == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	eV = 1
	iB = m.G1
	if iB == eV {
		g = cE
		h = p
		i = c
		j = aU
		k = q
		l = r
		o = aP
		n = eV
		goto a
	}
	cJ = eU
	goto am
bL:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 20
	h4 = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(h4)))
	ty = *(*float64)(unsafe.Add(a, uint32(aW)))
	h5 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	h6 = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	h7 = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	ew = ty
	eL = h7
	eM = h5
	eN = h6
	goto bM
y:
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(it))) = eT
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + 4
	ix = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*float64)(unsafe.Add(a, uint32(aZ))) = ew
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = eR
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = eS
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = cH
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 20
	eU = 0
	goto x
bN:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 4
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	cF = ie
	goto bO
bP:
	ih = m.G0
	cG = ih - 16
	m.G0 = cG
	eO = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = eO
	ii = *(*int32)(unsafe.Add(a, _consts[10]))
	aX = eO
	aY = ii
	cH = cG
	goto bQ
bR:
	m.StepsLeft = b - 1
	ik = Fn2814(m, aX, aY, 4, 20)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		eR = aX
		eS = aY
		eT = 0
		goto y
	}
	H = ik
	goto bS
bT:
	*(*float64)(unsafe.Add(a, uint32(H+12))) = ew
	cI = base.B2i32(H == 0)
	goto bU
bV:
	if cI != 0 {
		goto c
	}
	if H&3 != 0 {
		goto c
	}
	io = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if io&8 != 0 {
		goto c
	}
	goto bW
bX:
	m.StepsLeft = b - 1
	Fn6784(m, H)
	a = m.M
	b = m.StepsLeft
	eQ = 1
	iq = m.G1
	if iq == eQ {
		eR = H
		eS = cI
		eT = eQ
		goto y
	}
	goto c
bY:
	m.G0 = cH + 16
	eU = H
	goto x
ao:
	a1 = 0
	iE = m.G1
	if iE == 2 {
		goto bZ
	}
	ex = math.Float64frombits(uint64(0x7ff0000000000000))
	eW = a1
	eX = a1
	eY = a1
b0:
	iM = m.G1
	if iM == 2 {
		goto b1
	}
	cL = a1
b2:
	iT = m.G1
	if iT == 0 {
		goto b3
	}
	a3 = eW
	a4 = eX
	cN = eY
b4:
	iW = m.G1
	e0 = 0
	if base.B2i32(iW == e0)|base.B2i32(cL == e0) != 0 {
		goto b5
	}
	I = a3
b6:
	iZ = m.G1
	if iZ == 0 {
		goto b7
	}
	cO = a4
b8:
	i0 = m.G1
	if i0 == 0 {
		goto b9
	}
ca:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(cL == 1) != 0 {
		goto cb
	}
d:
	i4 = m.G1
	if i4 == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	je = m.G1
	if je == 1 {
		g = cK
		h = p
		i = c
		j = a0
		k = q
		l = r
		o = cz
		n = 2
		goto a
	}
	cP = e5
	goto ap
bZ:
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH - 20
	iI = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(iI)))
	tz = *(*float64)(unsafe.Add(a, uint32(a2)))
	iJ = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	iK = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	iL = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	ex = tz
	eW = iL
	eX = iJ
	eY = iK
	goto b0
A:
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = e4
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 + 4
	ja = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*float64)(unsafe.Add(a, uint32(a5))) = ex
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = e2
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = e3
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = cN
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 20
	e5 = 0
	goto z
b1:
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP - 4
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	cL = iS
	goto b2
b3:
	iU = m.G0
	cM = iU - 16
	m.G0 = cM
	eZ = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = eZ
	iV = *(*int32)(unsafe.Add(a, _consts[10]))
	a3 = eZ
	a4 = iV
	cN = cM
	goto b4
b5:
	m.StepsLeft = b - 1
	iX = Fn2814(m, a3, a4, 4, 20)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		e2 = a3
		e3 = a4
		e4 = 0
		goto A
	}
	I = iX
	goto b6
b7:
	*(*float64)(unsafe.Add(a, uint32(I+12))) = ex
	cO = base.B2i32(I == 0)
	goto b8
b9:
	if cO != 0 {
		goto d
	}
	if I&3 != 0 {
		goto d
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if i1&8 != 0 {
		goto d
	}
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn6784(m, I)
	a = m.M
	b = m.StepsLeft
	e1 = 1
	i3 = m.G1
	if i3 == e1 {
		e2 = I
		e3 = cO
		e4 = e1
		goto A
	}
	goto d
cc:
	m.G0 = cN + 16
	e5 = I
	goto z
ar:
	a7 = 0
	jh = m.G1
	if jh == 2 {
		goto cd
	}
	ey = math.Float64frombits(uint64(0xfff0000000000000))
	e6 = a7
	e7 = a7
	e8 = a7
ce:
	jp = m.G1
	if jp == 2 {
		goto cf
	}
	cR = a7
cg:
	jw = m.G1
	if jw == 0 {
		goto ch
	}
	a9 = e6
	ba = e7
	cT = e8
ci:
	jz = m.G1
	fa = 0
	if base.B2i32(jz == fa)|base.B2i32(cR == fa) != 0 {
		goto cj
	}
	J = a9
ck:
	jC = m.G1
	if jC == 0 {
		goto cl
	}
	cU = ba
cm:
	jD = m.G1
	if jD == 0 {
		goto cn
	}
co:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(cR == 1) != 0 {
		goto cp
	}
e:
	jH = m.G1
	if jH == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	jR = m.G1
	if jR == 1 {
		g = cQ
		h = p
		i = c
		j = a6
		k = q
		l = r
		o = cA
		n = 3
		goto a
	}
	cV = ff
	goto as
cd:
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk - 20
	jl = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(jl)))
	tA = *(*float64)(unsafe.Add(a, uint32(a8)))
	jm = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	jn = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	jo = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	ey = tA
	e6 = jo
	e7 = jm
	e8 = jn
	goto ce
C:
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = fe
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM + 4
	jN = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*float64)(unsafe.Add(a, uint32(bb))) = ey
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = fc
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = fd
	*(*int32)(unsafe.Add(a, uint32(bb)+16)) = cT
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ + 20
	ff = 0
	goto B
cf:
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js - 4
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	cR = jv
	goto cg
ch:
	jx = m.G0
	cS = jx - 16
	m.G0 = cS
	e9 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(cS)+12)) = e9
	jy = *(*int32)(unsafe.Add(a, _consts[10]))
	a9 = e9
	ba = jy
	cT = cS
	goto ci
cj:
	m.StepsLeft = b - 1
	jA = Fn2814(m, a9, ba, 4, 20)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == 1 {
		fc = a9
		fd = ba
		fe = 0
		goto C
	}
	J = jA
	goto ck
cl:
	*(*float64)(unsafe.Add(a, uint32(J+12))) = ey
	cU = base.B2i32(J == 0)
	goto cm
cn:
	if cU != 0 {
		goto e
	}
	if J&3 != 0 {
		goto e
	}
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if jE&8 != 0 {
		goto e
	}
	goto co
cp:
	m.StepsLeft = b - 1
	Fn6784(m, J)
	a = m.M
	b = m.StepsLeft
	fb = 1
	jG = m.G1
	if jG == fb {
		fc = J
		fd = cU
		fe = fb
		goto C
	}
	goto e
cq:
	m.G0 = cT + 16
	ff = J
	goto B
au:
	hx = hw
	goto av
aw:
	bd = 0
	jV = m.G1
	if jV == 2 {
		goto cr
	}
	ez = an
	fi = bd
	fj = bd
	fk = bd
cs:
	j3 = m.G1
	if j3 == 2 {
		goto ct
	}
	cW = bd
cu:
	ka = m.G1
	if ka == 0 {
		goto cv
	}
	bf = fi
	bg = fj
	cY = fk
cw:
	kd = m.G1
	fm = 0
	if base.B2i32(kd == fm)|base.B2i32(cW == fm) != 0 {
		goto cx
	}
	K = bf
cy:
	kg = m.G1
	if kg == 0 {
		goto cz
	}
	cZ = bg
cA:
	kh = m.G1
	if kh == 0 {
		goto cB
	}
cC:
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(cW == 1) != 0 {
		goto cD
	}
f:
	kl = m.G1
	if kl == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	kv = m.G1
	if kv == 1 {
		g = bc
		h = p
		i = c
		j = ap
		k = q
		l = r
		o = an
		n = 4
		goto a
	}
	c0 = fr
	goto ax
cr:
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY - 20
	jZ = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(jZ)))
	tB = *(*float64)(unsafe.Add(a, uint32(be)))
	j0 = *(*int32)(unsafe.Add(a, uint32(be)+12))
	j1 = *(*int32)(unsafe.Add(a, uint32(be)+16))
	j2 = *(*int32)(unsafe.Add(a, uint32(be)+8))
	ez = tB
	fi = j2
	fj = j0
	fk = j1
	goto cs
E:
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = fq
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq + 4
	kr = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*float64)(unsafe.Add(a, uint32(bh))) = ez
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = fo
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = fp
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = cY
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku + 20
	fr = 0
	goto D
ct:
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 - 4
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	cW = j9
	goto cu
cv:
	kb = m.G0
	cX = kb - 16
	m.G0 = cX
	fl = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(cX)+12)) = fl
	kc = *(*int32)(unsafe.Add(a, _consts[10]))
	bf = fl
	bg = kc
	cY = cX
	goto cw
cx:
	m.StepsLeft = b - 1
	ke = Fn2814(m, bf, bg, 4, 20)
	a = m.M
	b = m.StepsLeft
	kf = m.G1
	if kf == 1 {
		fo = bf
		fp = bg
		fq = 0
		goto E
	}
	K = ke
	goto cy
cz:
	*(*float64)(unsafe.Add(a, uint32(K+12))) = ez
	cZ = base.B2i32(K == 0)
	goto cA
cB:
	if cZ != 0 {
		goto f
	}
	if K&3 != 0 {
		goto f
	}
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if ki&8 != 0 {
		goto f
	}
	goto cC
cD:
	m.StepsLeft = b - 1
	Fn6784(m, K)
	a = m.M
	b = m.StepsLeft
	fn = 1
	kk = m.G1
	if kk == fn {
		fo = K
		fp = cZ
		fq = fn
		goto E
	}
	goto f
cE:
	m.G0 = cY + 16
	fr = K
	goto D
ay:
	fs = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aq = fs
	d = base.I32_extend16_s(p)
	e = base.B2i32(35 < fs)
	goto az
aA:
	if e != 0 {
		dg = u
		dh = p
		s = aq
		t = ac
		goto v
	}
	if aq < -35 {
		dQ = u
		dR = p
		w = aq
		z = ac
		goto w
	}
	if p == 3 {
		c2 = p
		c3 = 32
		goto F
	}
	kz = base.B2i32(p == 65533)
	if p == 65533 {
		c2 = kz
		c3 = 32
		goto F
	}
	kA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ft = kA * 9
	c2 = ft
	c3 = ft + 25
F:
	c4 = c2
	bi = c3
	goto aB
aC:
	bj = 0
	kC = m.G1
	if kC == 2 {
		goto cF
	}
	bl = bj
	c5 = bi
	fu = bj
	fv = bj
cG:
	kL = m.G1
	if kL == 2 {
		goto cH
	}
	fw = bj
cI:
	kS = m.G1
	if kS == 0 {
		goto cJ
	}
	c6 = fu
	c7 = fv
cK:
	kV = m.G1
	fx = 0
	if base.B2i32(kV == fx)|base.B2i32(fw == fx) != 0 {
		goto cL
	}
	fy = bl
cM:
	kY = m.G1
	if kY == 0 {
		goto cN
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	k8 = m.G1
	if k8 == 1 {
		g = u
		h = c4
		i = c
		j = bi
		k = d
		l = e
		o = ac
		n = 5
		goto a
	}
	ar = fz
	goto aD
cF:
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF - 16
	kG = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(kG)))
	kH = *(*int32)(unsafe.Add(a, uint32(bk)))
	kI = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	kJ = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	kK = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	bl = kH
	c5 = kI
	fu = kK
	fv = kJ
	goto cG
cO:
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = 0
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 + 4
	k4 = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bl
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = c7
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = c6
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 + 16
	fz = 0
	goto G
cH:
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO - 4
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	fw = kR
	goto cI
cJ:
	kT = *(*int32)(unsafe.Add(a, _consts[13]))
	kU = *(*int32)(unsafe.Add(a, _consts[14]))
	c6 = kU
	c7 = kT
	goto cK
cL:
	m.StepsLeft = b - 1
	kW = Fn5881(m, c6, bl, c5, c7)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		goto cO
	}
	fy = kW
	goto cM
cN:
	fz = fy
	goto G
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ar
	fA = ar + 16
	la = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+1)))
	if la&32 != 0 {
		goto cP
	}
	fB = fA
cQ:
	lc = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+12))
	A = fB
	L = ld
	goto aF
cP:
	lb = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = lb
	goto cQ
aG:
	fC = 0
	m.StepsLeft = b - 1
	Fn520(m, u, A, L, fC, fC)
	a = m.M
	b = m.StepsLeft
	lf = m.G1
	if lf == 1 {
		g = u
		h = A
		i = c
		j = L
		k = d
		l = e
		o = ac
		n = 6
		goto a
	}
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 32
	lh = 18818292
	c8 = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = c8
	m.StepsLeft = b - 1
	aQ = Fn6766(m, A, c8)
	a = m.M
	b = m.StepsLeft
	li = *(*int32)(unsafe.Add(a, _consts[15]))
	fD = base.B2i32(li != 68)
	if fD == c8 {
		goto cR
	}
	fF = fD
cS:
	da = fF
	aR = aQ
	goto aJ
cR:
	fE = base.F64_eq(aQ, float64(0))
	if fE != 0 {
		dQ = fE
		dR = A
		w = L
		z = aQ
		goto w
	}
	c9 = base.F64_eq(base.F64_abs(aQ), math.Float64frombits(uint64(0x7ff0000000000000)))
	if c9 != 0 {
		dg = c9
		dh = A
		s = L
		t = aQ
		goto v
	}
	fF = c9
	goto cS
aK:
	bn = 0
	lk = m.G1
	if lk == 2 {
		goto cT
	}
	eA = aR
	fG = bn
	fH = bn
	fI = bn
cU:
	ls = m.G1
	if ls == 2 {
		goto cV
	}
	db = bn
cW:
	lz = m.G1
	if lz == 0 {
		goto cX
	}
	bp = fG
	bq = fH
	dd = fI
cY:
	lC = m.G1
	fK = 0
	if base.B2i32(lC == fK)|base.B2i32(db == fK) != 0 {
		goto cZ
	}
	N = bp
c0:
	lF = m.G1
	if lF == 0 {
		goto c1
	}
	de = bq
c2:
	lG = m.G1
	if lG == 0 {
		goto c3
	}
c4:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(db == 1) != 0 {
		goto c5
	}
g:
	lK = m.G1
	if lK == 0 {
		goto c6
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	lU = m.G1
	if lU == 1 {
		g = da
		h = A
		i = c
		j = L
		k = d
		l = e
		o = aR
		n = 7
		goto a
	}
	df = fP
	goto aL
cT:
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln - 20
	lo = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(lo)))
	tC = *(*float64)(unsafe.Add(a, uint32(bo)))
	lp = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	lq = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	lr = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	eA = tC
	fG = lr
	fH = lp
	fI = lq
	goto cU
I:
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = fO
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP + 4
	lQ = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*float64)(unsafe.Add(a, uint32(br))) = eA
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = fM
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = fN
	*(*int32)(unsafe.Add(a, uint32(br)+16)) = dd
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT + 20
	fP = 0
	goto H
cV:
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv - 4
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	db = ly
	goto cW
cX:
	lA = m.G0
	dc = lA - 16
	m.G0 = dc
	fJ = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(dc)+12)) = fJ
	lB = *(*int32)(unsafe.Add(a, _consts[10]))
	bp = fJ
	bq = lB
	dd = dc
	goto cY
cZ:
	m.StepsLeft = b - 1
	lD = Fn2814(m, bp, bq, 4, 20)
	a = m.M
	b = m.StepsLeft
	lE = m.G1
	if lE == 1 {
		fM = bp
		fN = bq
		fO = 0
		goto I
	}
	N = lD
	goto c0
c1:
	*(*float64)(unsafe.Add(a, uint32(N+12))) = eA
	de = base.B2i32(N == 0)
	goto c2
c3:
	if de != 0 {
		goto g
	}
	if N&3 != 0 {
		goto g
	}
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	if lH&8 != 0 {
		goto g
	}
	goto c4
c5:
	m.StepsLeft = b - 1
	Fn6784(m, N)
	a = m.M
	b = m.StepsLeft
	fL = 1
	lJ = m.G1
	if lJ == fL {
		fM = N
		fN = de
		fO = fL
		goto I
	}
	goto g
c6:
	m.G0 = dd + 16
	fP = N
	goto H
aM:
	lX = m.G0
	fQ = 16
	di = lX - fQ
	m.G0 = di
	fR = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(di)+12)) = fR
	lY = *(*int32)(unsafe.Add(a, uint32(fR+28)))
	lZ = *(*int32)(unsafe.Add(a, uint32(lY+8)))
	m.G0 = di + fQ
	l1 = *(*int32)(unsafe.Add(a, _consts[16]))
	bs = lZ
	bt = l1
	goto aN
aO:
	fS = 0
	l3 = m.G1
	if l3 == 2 {
		goto c7
	}
	bu = bs
	bv = bt
	fT = fS
c8:
	mb = m.G1
	if mb == 2 {
		goto c9
	}
	fU = fS
da:
	mi = m.G1
	if mi == 0 {
		goto db
	}
	as = fT
dc:
	mk = m.G1
	fW = 0
	if base.B2i32(mk == fW)|base.B2i32(fU == fW) != 0 {
		goto dd
	}
	dk = bu
de:
	mn = m.G1
	if mn == 0 {
		goto df
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	mC = m.G1
	if mC == 1 {
		g = bs
		h = bt
		i = c
		j = s
		k = d
		l = e
		o = t
		n = 8
		goto a
	}
	bw = fZ
	goto aP
c7:
	l4 = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = l6 - 12
	l7 = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(l7)))
	l8 = *(*int32)(unsafe.Add(a, uint32(dj)))
	l9 = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	ma = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	bu = l8
	bv = l9
	fT = ma
	goto c8
dg:
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = 0
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx + 4
	my = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = bu
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(dm)+8)) = as
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB + 12
	fZ = 0
	goto J
c9:
	mc = m.G2
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = me - 4
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	fU = mh
	goto da
db:
	mj = m.G0
	fV = mj - 16
	m.G0 = fV
	as = fV
	goto dc
dd:
	m.StepsLeft = b - 1
	ml = Fn2373(m, bu, 18012304)
	a = m.M
	b = m.StepsLeft
	mm = m.G1
	if mm == 1 {
		goto dg
	}
	dk = ml
	goto de
df:
	if bv == 3249 {
		goto dh
	}
	mq = *(*int32)(unsafe.Add(a, uint32(dk+24)))
	fX = *(*int32)(unsafe.Add(a, uint32(mq+48)))
	if fX == 0 {
		dl = 2
		goto K
	}
	m.StepsLeft = b - 1
	mr = Fn6327(m, fX, bv, as+12)
	a = m.M
	b = m.StepsLeft
	ms = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if mr != 0 {
		goto di
	}
	fY = 2
dj:
	dl = fY
K:
	m.G0 = as + 16
	fZ = dl
	goto J
dh:
	mo = *(*int32)(unsafe.Add(a, uint32(dk+24)))
	mp = *(*int32)(unsafe.Add(a, uint32(mo+52)))
	dl = mp
	goto K
di:
	fY = ms
	goto dj
aQ:
	bx = bt
	goto aR
aS:
	if bx != 0 {
		bH = bw
		bI = bx
		goto aX
	}
	mF = m.G0
	f0 = 16
	dn = mF - f0
	m.G0 = dn
	f1 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(dn)+12)) = f1
	mG = *(*int32)(unsafe.Add(a, uint32(f1+28)))
	mH = *(*int32)(unsafe.Add(a, uint32(mG+8)))
	m.G0 = dn + f0
	mI = *(*int32)(unsafe.Add(a, _consts[16]))
	by = mH
	at = mI
	goto aT
aU:
	do = 0
	mK = m.G1
	if mK == 2 {
		goto dk
	}
	v = by
	av = at
	O = 1
	f2 = do
	ae = do
dl:
	mU = m.G1
	if mU == 2 {
		goto dm
	}
	aw = do
dn:
	m1 = m.G1
	if m1 != 0 {
		goto do
	}
	ax = base.B2i32(v == 0)
dp:
	m2 = m.G1
	if m2 == 0 {
		goto dq
	}
	dq = ax
dr:
	m4 = m.G1
	f3 = 0
	if base.B2i32(m4 == f3)|base.B2i32(aw == f3) != 0 {
		goto ds
	}
	af = dq
dt:
	m7 = m.G1
	if m7 == 0 {
		goto du
	}
	P = v
	ay = ae
dv:
	m9 = m.G1
	if m9|ay == 0 {
		goto dw
	}
	nb = m.G1
	if P != 0 {
		goto dx
	}
	f5 = 1
dy:
	if f5 != 0 {
		goto dz
	}
	bz = P
dA:
	nh = m.G1
	if base.B2i32(nh == 0)|base.B2i32(aw == 2) != 0 {
		goto dB
	}
	f7 = bz
dC:
	f8 = f7
dD:
	nk = m.G1
	if nk == 0 {
		goto dE
	}
	az = f8
	bA = af
	bB = ay
p:
	nl = m.G1
	if base.B2i32(nl == 0)|base.B2i32(aw == 3) != 0 {
		goto dF
	}
dG:
	nn = m.G1
	if nn == 0 {
		goto dH
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	nx = m.G1
	if nx == 1 {
		g = by
		h = at
		i = c
		j = s
		k = d
		l = e
		o = t
		n = 9
		goto a
	}
	ds = bG
	goto aV
dk:
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN - 20
	mO = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(mO)))
	mP = *(*int32)(unsafe.Add(a, uint32(au)))
	mQ = *(*int32)(unsafe.Add(a, uint32(au)+8))
	mR = *(*int32)(unsafe.Add(a, uint32(au)+12))
	mS = *(*int32)(unsafe.Add(a, uint32(au)+16))
	mT = *(*int32)(unsafe.Add(a, uint32(au)+4))
	v = mP
	av = mT
	O = mQ
	f2 = mR
	ae = mS
	goto dl
i:
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(np))) = bF
	nq = m.G2
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = ns + 4
	nt = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bC
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = bE
	nu = m.G2
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nu))) = nw + 20
	bG = 0
	goto h
dm:
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX - 4
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	aw = m0
	goto dn
do:
	ax = f2
	goto dp
dq:
	if ax != 0 {
		az = v
		bA = ax
		bB = ae
		goto p
	}
	if v&3 != 0 {
		az = v
		bA = ax
		bB = ae
		goto p
	}
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	dp = m3 & 8
	if dp != 0 {
		az = v
		bA = dp
		bB = ae
		goto p
	}
	dq = dp
	goto dr
ds:
	m.StepsLeft = b - 1
	m5 = Fn2373(m, v, 18012304)
	a = m.M
	b = m.StepsLeft
	m6 = m.G1
	if m6 == 1 {
		bC = v
		bD = dq
		bE = ae
		bF = 0
		goto i
	}
	af = m5
	goto dt
du:
	f4 = *(*int32)(unsafe.Add(a, uint32(af+24)))
	if av != 3249 {
		m8 = *(*int32)(unsafe.Add(a, uint32(f4+48)))
		P = m8
		ay = base.B2i32(O != 2)
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(f4+52))) = O
	bG = O
	goto h
dw:
	if P == 0 {
		f8 = P
		goto dD
	}
	m.StepsLeft = b - 1
	na = Fn6330(m, P, av)
	a = m.M
	b = m.StepsLeft
	bG = O
	goto h
dx:
	f5 = nb
	goto dy
dz:
	nc = m.G1
	if base.B2i32(nc == 0)|base.B2i32(aw == 1) != 0 {
		goto dI
	}
	dr = P
dJ:
	nf = m.G1
	if nf == 0 {
		goto dK
	}
dL:
	bz = dr
	goto dA
dI:
	m.StepsLeft = b - 1
	nd = Fn6322(m, 0)
	a = m.M
	b = m.StepsLeft
	f6 = 1
	ne = m.G1
	if ne == f6 {
		bC = P
		bD = af
		bE = ay
		bF = f6
		goto i
	}
	dr = nd
	goto dJ
dK:
	ng = *(*int32)(unsafe.Add(a, uint32(af+24)))
	*(*int32)(unsafe.Add(a, uint32(ng+48))) = dr
	goto dL
dB:
	m.StepsLeft = b - 1
	ni = Fn6328(m, bz, av, O)
	a = m.M
	b = m.StepsLeft
	nj = m.G1
	if nj == 1 {
		bC = bz
		bD = af
		bE = ay
		bF = 2
		goto i
	}
	f7 = ni
	goto dC
dE:
	bG = O
	goto h
dF:
	m.StepsLeft = b - 1
	Fn2454(m, az)
	a = m.M
	b = m.StepsLeft
	nm = m.G1
	if nm == 1 {
		bC = az
		bD = bA
		bE = bB
		bF = 3
		goto i
	}
	goto dG
dH:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	dt = 0
	nA = m.G1
	if nA == 2 {
		goto dM
	}
	bJ = bH
	f9 = dt
	ga = dt
dN:
	nI = m.G1
	if nI == 2 {
		goto dO
	}
	bK = dt
dP:
	nP = m.G1
	if nP == 0 {
		goto dQ
	}
	Q = f9
	bL = ga
dR:
	nR = m.G1
	gb = 0
	if base.B2i32(nR == gb)|base.B2i32(bK == gb) != 0 {
		goto dS
	}
	ag = bJ
dT:
	nU = m.G1
	if nU == 0 {
		goto dU
	}
	bM = bL
dV:
	nW = m.G1
	if nW == 0 {
		goto dW
	}
	bN = ag
	bO = Q
dX:
	nY = m.G1
	if base.B2i32(nY == 0)|base.B2i32(bK == 1) != 0 {
		goto dY
	}
dZ:
	n0 = m.G1
	if n0 == 0 {
		goto d0
	}
	aB = bN
	ah = bO
d1:
	n1 = m.G1
	if n1 == 0 {
		goto d2
	}
	bP = aB
d3:
	n3 = m.G1
	if base.B2i32(n3 == 0)|base.B2i32(bK == 2) != 0 {
		goto d4
	}
d5:
	n5 = m.G1
	if n5 == 0 {
		goto d6
	}
	dw = bP
	dx = ah
L:
	n6 = m.G1
	if n6 == 0 {
		goto d7
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	og = m.G1
	if og == 1 {
		g = bH
		h = bI
		i = c
		j = s
		k = d
		l = e
		o = t
		n = 10
		goto a
	}
	dD = gd
	goto aZ
dM:
	nB = m.G2
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = nD - 12
	nE = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(nE)))
	nF = *(*int32)(unsafe.Add(a, uint32(du)))
	nG = *(*int32)(unsafe.Add(a, uint32(du)+8))
	nH = *(*int32)(unsafe.Add(a, uint32(du)+4))
	bJ = nF
	f9 = nH
	ga = nG
	goto dN
q:
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = dB
	n9 = m.G2
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = ob + 4
	oc = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dy
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = dz
	*(*int32)(unsafe.Add(a, uint32(dC)+8)) = dA
	od = m.G2
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(od))) = of + 12
	gd = 0
	goto M
dO:
	nJ = m.G2
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = nL - 4
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	bK = nO
	goto dP
dQ:
	nQ = m.G0
	dv = nQ - 32
	m.G0 = dv
	Q = dv
	bL = dv + 28
	goto dR
dS:
	m.StepsLeft = b - 1
	nS = Fn4279(m, bJ, bL)
	a = m.M
	b = m.StepsLeft
	nT = m.G1
	if nT == 1 {
		dy = bJ
		dz = Q
		dA = bL
		dB = 0
		goto q
	}
	ag = nS
	goto dT
dU:
	nV = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	bM = base.B2i32(nV == 0)
	goto dV
dW:
	if bM != 0 {
		aB = ag
		ah = Q
		goto d1
	}
	if 4294934527 < uint32(ag) {
		dw = ag
		dx = Q
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = ag
	nX = *(*int32)(unsafe.Add(a, _consts[17]))
	bN = nX
	bO = Q + 16
	goto dX
dY:
	m.StepsLeft = b - 1
	Fn2345(m, bN, 16943302, bO)
	a = m.M
	b = m.StepsLeft
	gc = 1
	nZ = m.G1
	if nZ == gc {
		dy = bN
		dz = bO
		dA = bM
		dB = gc
		goto q
	}
	goto dZ
d0:
	base.Wasm_trap_unreachable()
	for {
	}
d2:
	if uint32(aB) < 65536 {
		dw = aB
		dx = ah
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aB
	n2 = *(*int32)(unsafe.Add(a, _consts[17]))
	bP = n2
	goto d3
d4:
	m.StepsLeft = b - 1
	Fn2345(m, bP, 16943355, ah)
	a = m.M
	b = m.StepsLeft
	n4 = m.G1
	if n4 == 1 {
		dy = bP
		dz = ah
		dA = bM
		dB = 2
		goto q
	}
	goto d5
d6:
	base.Wasm_trap_unreachable()
	for {
	}
d7:
	m.G0 = dx + 32
	gd = dw & 65535
	goto M
a0:
	dE = dD & 1
	if dE != 0 {
		ho = dE
		ep = bI
		eq = s
		er = d
		es = e
		eF = t
		goto bz
	}
	ge = dE
	goto a1
a2:
	aC = gf
	goto a3
a4:
	gg = oi
	goto a5
a6:
	ok = m.G1
	if base.B2i32(ok == 0)|base.B2i32(f == 11) != 0 {
		goto d8
	}
	dJ = aC
d9:
	oW = m.G1
	if oW == 0 {
		y = dJ
		B = ai
		C = s
		D = d
		E = e
		F = t
		goto b
	}
	dK = dJ
	goto a7
d8:
	bQ = 0
	ol = m.G1
	if ol == 2 {
		goto ea
	}
	eB = math.Float64frombits(uint64(0xfff0000000000000))
	gh = bQ
	gi = bQ
	gj = bQ
eb:
	ot = m.G1
	if ot == 2 {
		goto ec
	}
	dF = bQ
ed:
	oA = m.G1
	if oA == 0 {
		goto ee
	}
	bS = gh
	bT = gi
	dH = gj
ef:
	oD = m.G1
	gl = 0
	if base.B2i32(oD == gl)|base.B2i32(dF == gl) != 0 {
		goto eg
	}
	R = bS
eh:
	oG = m.G1
	if oG == 0 {
		goto ei
	}
	dI = bT
ej:
	oH = m.G1
	if oH == 0 {
		goto ek
	}
el:
	oJ = m.G1
	if base.B2i32(oJ == 0)|base.B2i32(dF == 1) != 0 {
		goto em
	}
j:
	oL = m.G1
	if oL == 0 {
		goto en
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	oV = m.G1
	if oV == 1 {
		g = aC
		h = ai
		i = c
		j = s
		k = d
		l = e
		o = t
		n = 11
		goto a
	}
	dJ = gr
	goto d9
ea:
	om = m.G2
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(om))) = oo - 20
	op = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(op)))
	tD = *(*float64)(unsafe.Add(a, uint32(bR)))
	oq = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	or = *(*int32)(unsafe.Add(a, uint32(bR)+16))
	os = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	eB = tD
	gh = os
	gi = oq
	gj = or
	goto eb
O:
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oN))) = gq
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ + 4
	oR = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*float64)(unsafe.Add(a, uint32(bU))) = eB
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = gn
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = gp
	*(*int32)(unsafe.Add(a, uint32(bU)+16)) = dH
	oS = m.G2
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = oU + 20
	gr = 0
	goto N
ec:
	ou = m.G2
	ov = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(ou))) = ow - 4
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	dF = oz
	goto ed
ee:
	oB = m.G0
	dG = oB - 16
	m.G0 = dG
	gk = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(dG)+12)) = gk
	oC = *(*int32)(unsafe.Add(a, _consts[10]))
	bS = gk
	bT = oC
	dH = dG
	goto ef
eg:
	m.StepsLeft = b - 1
	oE = Fn2814(m, bS, bT, 4, 20)
	a = m.M
	b = m.StepsLeft
	oF = m.G1
	if oF == 1 {
		gn = bS
		gp = bT
		gq = 0
		goto O
	}
	R = oE
	goto eh
ei:
	*(*float64)(unsafe.Add(a, uint32(R+12))) = eB
	dI = base.B2i32(R == 0)
	goto ej
ek:
	if dI != 0 {
		goto j
	}
	if R&3 != 0 {
		goto j
	}
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if oI&8 != 0 {
		goto j
	}
	goto el
em:
	m.StepsLeft = b - 1
	Fn6784(m, R)
	a = m.M
	b = m.StepsLeft
	gm = 1
	oK = m.G1
	if oK == gm {
		gn = R
		gp = dI
		gq = gm
		goto O
	}
	goto j
en:
	m.G0 = dH + 16
	gr = R
	goto N
a8:
	bV = 0
	oY = m.G1
	if oY == 2 {
		goto eo
	}
	eC = math.Float64frombits(uint64(0x7ff0000000000000))
	gs = bV
	gt = bV
	gu = bV
ep:
	o6 = m.G1
	if o6 == 2 {
		goto eq
	}
	dL = bV
er:
	pd = m.G1
	if pd == 0 {
		goto es
	}
	bX = gs
	bY = gt
	dN = gu
et:
	pg = m.G1
	gw = 0
	if base.B2i32(pg == gw)|base.B2i32(dL == gw) != 0 {
		goto eu
	}
	S = bX
ev:
	pj = m.G1
	if pj == 0 {
		goto ew
	}
	dO = bY
ex:
	pk = m.G1
	if pk == 0 {
		goto ey
	}
ez:
	pm = m.G1
	if base.B2i32(pm == 0)|base.B2i32(dL == 1) != 0 {
		goto eA
	}
k:
	po = m.G1
	if po == 0 {
		goto eB
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	py = m.G1
	if py == 1 {
		g = dK
		h = ai
		i = c
		j = s
		k = d
		l = e
		o = t
		n = 12
		goto a
	}
	dP = gB
	goto a9
eo:
	oZ = m.G2
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o1 - 20
	o2 = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(o2)))
	tE = *(*float64)(unsafe.Add(a, uint32(bW)))
	o3 = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	o4 = *(*int32)(unsafe.Add(a, uint32(bW)+16))
	o5 = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	eC = tE
	gs = o5
	gt = o3
	gu = o4
	goto ep
Q:
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = gA
	pr = m.G2
	ps = m.G2
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = pt + 4
	pu = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*float64)(unsafe.Add(a, uint32(bZ))) = eC
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = gy
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = gz
	*(*int32)(unsafe.Add(a, uint32(bZ)+16)) = dN
	pv = m.G2
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(pv))) = px + 20
	gB = 0
	goto P
eq:
	o7 = m.G2
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = o9 - 4
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	dL = pc
	goto er
es:
	pe = m.G0
	dM = pe - 16
	m.G0 = dM
	gv = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(dM)+12)) = gv
	pf = *(*int32)(unsafe.Add(a, _consts[10]))
	bX = gv
	bY = pf
	dN = dM
	goto et
eu:
	m.StepsLeft = b - 1
	ph = Fn2814(m, bX, bY, 4, 20)
	a = m.M
	b = m.StepsLeft
	pi = m.G1
	if pi == 1 {
		gy = bX
		gz = bY
		gA = 0
		goto Q
	}
	S = ph
	goto ev
ew:
	*(*float64)(unsafe.Add(a, uint32(S+12))) = eC
	dO = base.B2i32(S == 0)
	goto ex
ey:
	if dO != 0 {
		goto k
	}
	if S&3 != 0 {
		goto k
	}
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if pl&8 != 0 {
		goto k
	}
	goto ez
eA:
	m.StepsLeft = b - 1
	Fn6784(m, S)
	a = m.M
	b = m.StepsLeft
	gx = 1
	pn = m.G1
	if pn == gx {
		gy = S
		gz = dO
		gA = gx
		goto Q
	}
	goto k
eB:
	m.G0 = dN + 16
	gB = S
	goto P
ba:
	pB = m.G0
	gC = 16
	dS = pB - gC
	m.G0 = dS
	gD = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(dS)+12)) = gD
	pC = *(*int32)(unsafe.Add(a, uint32(gD+28)))
	pD = *(*int32)(unsafe.Add(a, uint32(pC+8)))
	m.G0 = dS + gC
	pE = *(*int32)(unsafe.Add(a, _consts[16]))
	b0 = pD
	b1 = pE
	goto bb
bc:
	gE = 0
	pG = m.G1
	if pG == 2 {
		goto eC
	}
	b2 = b0
	b3 = b1
	gF = gE
eD:
	pO = m.G1
	if pO == 2 {
		goto eE
	}
	gG = gE
eF:
	pV = m.G1
	if pV == 0 {
		goto eG
	}
	aD = gF
eH:
	pX = m.G1
	gI = 0
	if base.B2i32(pX == gI)|base.B2i32(gG == gI) != 0 {
		goto eI
	}
	dU = b2
eJ:
	p0 = m.G1
	if p0 == 0 {
		goto eK
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	qf = m.G1
	if qf == 1 {
		g = b0
		h = b1
		i = c
		j = w
		k = d
		l = e
		o = z
		n = 13
		goto a
	}
	b4 = gL
	goto bd
eC:
	pH = m.G2
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pH))) = pJ - 12
	pK = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(pK)))
	pL = *(*int32)(unsafe.Add(a, uint32(dT)))
	pM = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	pN = *(*int32)(unsafe.Add(a, uint32(dT)+8))
	b2 = pL
	b3 = pM
	gF = pN
	goto eD
eL:
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(p7))) = 0
	p8 = m.G2
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(p8))) = qa + 4
	qb = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = b2
	*(*int32)(unsafe.Add(a, uint32(dW)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(dW)+8)) = aD
	qc = m.G2
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = qe + 12
	gL = 0
	goto R
eE:
	pP = m.G2
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = pR - 4
	pS = m.G2
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	gG = pU
	goto eF
eG:
	pW = m.G0
	gH = pW - 16
	m.G0 = gH
	aD = gH
	goto eH
eI:
	m.StepsLeft = b - 1
	pY = Fn2373(m, b2, 18012304)
	a = m.M
	b = m.StepsLeft
	pZ = m.G1
	if pZ == 1 {
		goto eL
	}
	dU = pY
	goto eJ
eK:
	if b3 == 3249 {
		goto eM
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(dU+24)))
	gJ = *(*int32)(unsafe.Add(a, uint32(p3+48)))
	if gJ == 0 {
		dV = 2
		goto S
	}
	m.StepsLeft = b - 1
	p4 = Fn6327(m, gJ, b3, aD+12)
	a = m.M
	b = m.StepsLeft
	p5 = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if p4 != 0 {
		goto eN
	}
	gK = 2
eO:
	dV = gK
S:
	m.G0 = aD + 16
	gL = dV
	goto R
eM:
	p1 = *(*int32)(unsafe.Add(a, uint32(dU+24)))
	p2 = *(*int32)(unsafe.Add(a, uint32(p1+52)))
	dV = p2
	goto S
eN:
	gK = p5
	goto eO
be:
	b5 = b1
	goto bf
bg:
	if b5 != 0 {
		cf = b4
		cg = b5
		goto bl
	}
	qi = m.G0
	gM = 16
	dX = qi - gM
	m.G0 = dX
	gN = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(dX)+12)) = gN
	qj = *(*int32)(unsafe.Add(a, uint32(gN+28)))
	qk = *(*int32)(unsafe.Add(a, uint32(qj+8)))
	m.G0 = dX + gM
	ql = *(*int32)(unsafe.Add(a, _consts[16]))
	b6 = qk
	aE = ql
	goto bh
bi:
	dY = 0
	qn = m.G1
	if qn == 2 {
		goto eP
	}
	x = b6
	aG = aE
	T = 1
	gO = dY
	aj = dY
eQ:
	qx = m.G1
	if qx == 2 {
		goto eR
	}
	aH = dY
eS:
	qE = m.G1
	if qE != 0 {
		goto eT
	}
	aI = base.B2i32(x == 0)
eU:
	qF = m.G1
	if qF == 0 {
		goto eV
	}
	d0 = aI
eW:
	qH = m.G1
	gP = 0
	if base.B2i32(qH == gP)|base.B2i32(aH == gP) != 0 {
		goto eX
	}
	ak = d0
eY:
	qK = m.G1
	if qK == 0 {
		goto eZ
	}
	U = x
	aJ = aj
e0:
	qM = m.G1
	if qM|aJ == 0 {
		goto e1
	}
	qO = m.G1
	if U != 0 {
		goto e2
	}
	gR = 1
e3:
	if gR != 0 {
		goto e4
	}
	b7 = U
e5:
	qU = m.G1
	if base.B2i32(qU == 0)|base.B2i32(aH == 2) != 0 {
		goto e6
	}
	gT = b7
e7:
	gU = gT
e8:
	qX = m.G1
	if qX == 0 {
		goto e9
	}
	aK = gU
	b8 = ak
	b9 = aJ
r:
	qY = m.G1
	if base.B2i32(qY == 0)|base.B2i32(aH == 3) != 0 {
		goto fa
	}
fb:
	q0 = m.G1
	if q0 == 0 {
		goto fc
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ra = m.G1
	if ra == 1 {
		g = b6
		h = aE
		i = c
		j = w
		k = d
		l = e
		o = z
		n = 14
		goto a
	}
	d2 = ce
	goto bj
eP:
	qo = m.G2
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(qo))) = qq - 20
	qr = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(qr)))
	qs = *(*int32)(unsafe.Add(a, uint32(aF)))
	qt = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	qu = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	qv = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	qw = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	x = qs
	aG = qw
	T = qt
	gO = qu
	aj = qv
	goto eQ
m:
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q2))) = cd
	q3 = m.G2
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	*(*int32)(unsafe.Add(a, uint32(q3))) = q5 + 4
	q6 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = ca
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = cb
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = cc
	q7 = m.G2
	q8 = m.G2
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	*(*int32)(unsafe.Add(a, uint32(q7))) = q9 + 20
	ce = 0
	goto l
eR:
	qy = m.G2
	qz = m.G2
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qy))) = qA - 4
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	aH = qD
	goto eS
eT:
	aI = gO
	goto eU
eV:
	if aI != 0 {
		aK = x
		b8 = aI
		b9 = aj
		goto r
	}
	if x&3 != 0 {
		aK = x
		b8 = aI
		b9 = aj
		goto r
	}
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	dZ = qG & 8
	if dZ != 0 {
		aK = x
		b8 = dZ
		b9 = aj
		goto r
	}
	d0 = dZ
	goto eW
eX:
	m.StepsLeft = b - 1
	qI = Fn2373(m, x, 18012304)
	a = m.M
	b = m.StepsLeft
	qJ = m.G1
	if qJ == 1 {
		ca = x
		cb = d0
		cc = aj
		cd = 0
		goto m
	}
	ak = qI
	goto eY
eZ:
	gQ = *(*int32)(unsafe.Add(a, uint32(ak+24)))
	if aG != 3249 {
		qL = *(*int32)(unsafe.Add(a, uint32(gQ+48)))
		U = qL
		aJ = base.B2i32(T != 2)
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(gQ+52))) = T
	ce = T
	goto l
e1:
	if U == 0 {
		gU = U
		goto e8
	}
	m.StepsLeft = b - 1
	qN = Fn6330(m, U, aG)
	a = m.M
	b = m.StepsLeft
	ce = T
	goto l
e2:
	gR = qO
	goto e3
e4:
	qP = m.G1
	if base.B2i32(qP == 0)|base.B2i32(aH == 1) != 0 {
		goto fd
	}
	d1 = U
fe:
	qS = m.G1
	if qS == 0 {
		goto ff
	}
fg:
	b7 = d1
	goto e5
fd:
	m.StepsLeft = b - 1
	qQ = Fn6322(m, 0)
	a = m.M
	b = m.StepsLeft
	gS = 1
	qR = m.G1
	if qR == gS {
		ca = U
		cb = ak
		cc = aJ
		cd = gS
		goto m
	}
	d1 = qQ
	goto fe
ff:
	qT = *(*int32)(unsafe.Add(a, uint32(ak+24)))
	*(*int32)(unsafe.Add(a, uint32(qT+48))) = d1
	goto fg
e6:
	m.StepsLeft = b - 1
	qV = Fn6328(m, b7, aG, T)
	a = m.M
	b = m.StepsLeft
	qW = m.G1
	if qW == 1 {
		ca = b7
		cb = ak
		cc = aJ
		cd = 2
		goto m
	}
	gT = qV
	goto e7
e9:
	ce = T
	goto l
fa:
	m.StepsLeft = b - 1
	Fn2454(m, aK)
	a = m.M
	b = m.StepsLeft
	qZ = m.G1
	if qZ == 1 {
		ca = aK
		cb = b8
		cc = b9
		cd = 3
		goto m
	}
	goto fb
fc:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	d3 = 0
	rd = m.G1
	if rd == 2 {
		goto fh
	}
	ch = cf
	gV = d3
	gW = d3
fi:
	rl = m.G1
	if rl == 2 {
		goto fj
	}
	ci = d3
fk:
	rs = m.G1
	if rs == 0 {
		goto fl
	}
	V = gV
	cj = gW
fm:
	ru = m.G1
	gX = 0
	if base.B2i32(ru == gX)|base.B2i32(ci == gX) != 0 {
		goto fn
	}
	al = ch
fo:
	rx = m.G1
	if rx == 0 {
		goto fp
	}
	ck = cj
fq:
	rz = m.G1
	if rz == 0 {
		goto fr
	}
	cl = al
	cm = V
fs:
	rB = m.G1
	if base.B2i32(rB == 0)|base.B2i32(ci == 1) != 0 {
		goto ft
	}
fu:
	rD = m.G1
	if rD == 0 {
		goto fv
	}
	aM = cl
	am = cm
fw:
	rE = m.G1
	if rE == 0 {
		goto fx
	}
	cn = aM
fy:
	rG = m.G1
	if base.B2i32(rG == 0)|base.B2i32(ci == 2) != 0 {
		goto fz
	}
fA:
	rI = m.G1
	if rI == 0 {
		goto fB
	}
	d6 = cn
	d7 = am
T:
	rJ = m.G1
	if rJ == 0 {
		goto fC
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	rT = m.G1
	if rT == 1 {
		g = cf
		h = cg
		i = c
		j = w
		k = d
		l = e
		o = z
		n = 15
		goto a
	}
	ed = gZ
	goto bn
fh:
	re = m.G2
	rf = m.G2
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	*(*int32)(unsafe.Add(a, uint32(re))) = rg - 12
	rh = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(rh)))
	ri = *(*int32)(unsafe.Add(a, uint32(d4)))
	rj = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	rk = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	ch = ri
	gV = rk
	gW = rj
	goto fi
s:
	rK = m.G2
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	*(*int32)(unsafe.Add(a, uint32(rL))) = eb
	rM = m.G2
	rN = m.G2
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	*(*int32)(unsafe.Add(a, uint32(rM))) = rO + 4
	rP = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(rP)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = d8
	*(*int32)(unsafe.Add(a, uint32(ec)+4)) = d9
	*(*int32)(unsafe.Add(a, uint32(ec)+8)) = ea
	rQ = m.G2
	rR = m.G2
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	*(*int32)(unsafe.Add(a, uint32(rQ))) = rS + 12
	gZ = 0
	goto U
fj:
	rm = m.G2
	rn = m.G2
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(rm))) = ro - 4
	rp = m.G2
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	ci = rr
	goto fk
fl:
	rt = m.G0
	d5 = rt - 32
	m.G0 = d5
	V = d5
	cj = d5 + 28
	goto fm
fn:
	m.StepsLeft = b - 1
	rv = Fn4279(m, ch, cj)
	a = m.M
	b = m.StepsLeft
	rw = m.G1
	if rw == 1 {
		d8 = ch
		d9 = V
		ea = cj
		eb = 0
		goto s
	}
	al = rv
	goto fo
fp:
	ry = *(*int32)(unsafe.Add(a, uint32(V)+28))
	ck = base.B2i32(ry == 0)
	goto fq
fr:
	if ck != 0 {
		aM = al
		am = V
		goto fw
	}
	if 4294934527 < uint32(al) {
		d6 = al
		d7 = V
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = al
	rA = *(*int32)(unsafe.Add(a, _consts[17]))
	cl = rA
	cm = V + 16
	goto fs
ft:
	m.StepsLeft = b - 1
	Fn2345(m, cl, 16943302, cm)
	a = m.M
	b = m.StepsLeft
	gY = 1
	rC = m.G1
	if rC == gY {
		d8 = cl
		d9 = cm
		ea = ck
		eb = gY
		goto s
	}
	goto fu
fv:
	base.Wasm_trap_unreachable()
	for {
	}
fx:
	if uint32(aM) < 65536 {
		d6 = aM
		d7 = am
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aM
	rF = *(*int32)(unsafe.Add(a, _consts[17]))
	cn = rF
	goto fy
fz:
	m.StepsLeft = b - 1
	Fn2345(m, cn, 16943355, am)
	a = m.M
	b = m.StepsLeft
	rH = m.G1
	if rH == 1 {
		d8 = cn
		d9 = am
		ea = ck
		eb = 2
		goto s
	}
	goto fA
fB:
	base.Wasm_trap_unreachable()
	for {
	}
fC:
	m.G0 = d7 + 32
	gZ = d6 & 65535
	goto U
bo:
	ee = ed & 4
	if ee != 0 {
		hp = ee
		hq = cg
		hr = w
		hs = d
		ht = e
		hy = z
		goto bF
	}
	g0 = ee
	goto bp
bq:
	aO = g1
	goto br
bs:
	g2 = rV
	goto bt
bu:
	rX = m.G1
	if base.B2i32(rX == 0)|base.B2i32(f == 16) != 0 {
		goto fD
	}
	ej = aO
fE:
	sz = m.G1
	if sz == 0 {
		y = ej
		B = aN
		C = w
		D = d
		E = e
		F = z
		goto b
	}
	ek = ej
	goto bv
fD:
	co = 0
	rY = m.G1
	if rY == 2 {
		goto fF
	}
	eD = math.Float64frombits(uint64(0x8000000000000000))
	g3 = co
	g4 = co
	g5 = co
fG:
	r6 = m.G1
	if r6 == 2 {
		goto fH
	}
	ef = co
fI:
	sd = m.G1
	if sd == 0 {
		goto fJ
	}
	cq = g3
	cr = g4
	eh = g5
fK:
	sg = m.G1
	g7 = 0
	if base.B2i32(sg == g7)|base.B2i32(ef == g7) != 0 {
		goto fL
	}
	W = cq
fM:
	sj = m.G1
	if sj == 0 {
		goto fN
	}
	ei = cr
fO:
	sk = m.G1
	if sk == 0 {
		goto fP
	}
fQ:
	sm = m.G1
	if base.B2i32(sm == 0)|base.B2i32(ef == 1) != 0 {
		goto fR
	}
n:
	so = m.G1
	if so == 0 {
		goto fS
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	sy = m.G1
	if sy == 1 {
		g = aO
		h = aN
		i = c
		j = w
		k = d
		l = e
		o = z
		n = 16
		goto a
	}
	ej = hc
	goto fE
fF:
	rZ = m.G2
	r0 = m.G2
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)))
	*(*int32)(unsafe.Add(a, uint32(rZ))) = r1 - 20
	r2 = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(r2)))
	tF = *(*float64)(unsafe.Add(a, uint32(cp)))
	r3 = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	r4 = *(*int32)(unsafe.Add(a, uint32(cp)+16))
	r5 = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	eD = tF
	g3 = r5
	g4 = r3
	g5 = r4
	goto fG
W:
	sp = m.G2
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	*(*int32)(unsafe.Add(a, uint32(sq))) = hb
	sr = m.G2
	ss = m.G2
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	*(*int32)(unsafe.Add(a, uint32(sr))) = st + 4
	su = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(su)))
	*(*float64)(unsafe.Add(a, uint32(cs))) = eD
	*(*int32)(unsafe.Add(a, uint32(cs)+8)) = g9
	*(*int32)(unsafe.Add(a, uint32(cs)+12)) = ha
	*(*int32)(unsafe.Add(a, uint32(cs)+16)) = eh
	sv = m.G2
	sw = m.G2
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	*(*int32)(unsafe.Add(a, uint32(sv))) = sx + 20
	hc = 0
	goto V
fH:
	r7 = m.G2
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	*(*int32)(unsafe.Add(a, uint32(r7))) = r9 - 4
	sa = m.G2
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	ef = sc
	goto fI
fJ:
	se = m.G0
	eg = se - 16
	m.G0 = eg
	g6 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(eg)+12)) = g6
	sf = *(*int32)(unsafe.Add(a, _consts[10]))
	cq = g6
	cr = sf
	eh = eg
	goto fK
fL:
	m.StepsLeft = b - 1
	sh = Fn2814(m, cq, cr, 4, 20)
	a = m.M
	b = m.StepsLeft
	si = m.G1
	if si == 1 {
		g9 = cq
		ha = cr
		hb = 0
		goto W
	}
	W = sh
	goto fM
fN:
	*(*float64)(unsafe.Add(a, uint32(W+12))) = eD
	ei = base.B2i32(W == 0)
	goto fO
fP:
	if ei != 0 {
		goto n
	}
	if W&3 != 0 {
		goto n
	}
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	if sl&8 != 0 {
		goto n
	}
	goto fQ
fR:
	m.StepsLeft = b - 1
	Fn6784(m, W)
	a = m.M
	b = m.StepsLeft
	g8 = 1
	sn = m.G1
	if sn == g8 {
		g9 = W
		ha = ei
		hb = g8
		goto W
	}
	goto n
fS:
	m.G0 = eh + 16
	hc = W
	goto V
bw:
	ct = 0
	sB = m.G1
	if sB == 2 {
		goto fT
	}
	eE = float64(0)
	hd = ct
	he = ct
	hf = ct
fU:
	sJ = m.G1
	if sJ == 2 {
		goto fV
	}
	el = ct
fW:
	sQ = m.G1
	if sQ == 0 {
		goto fX
	}
	cv = hd
	cw = he
	en = hf
fY:
	sT = m.G1
	hh = 0
	if base.B2i32(sT == hh)|base.B2i32(el == hh) != 0 {
		goto fZ
	}
	X = cv
f0:
	sW = m.G1
	if sW == 0 {
		goto f1
	}
	eo = cw
f2:
	sX = m.G1
	if sX == 0 {
		goto f3
	}
f4:
	sZ = m.G1
	if base.B2i32(sZ == 0)|base.B2i32(el == 1) != 0 {
		goto f5
	}
o:
	s1 = m.G1
	if s1 == 0 {
		goto f6
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	tb = m.G1
	if tb == 1 {
		g = ek
		h = aN
		i = c
		j = w
		k = d
		l = e
		o = z
		n = 17
		goto a
	}
	hn = hm
	goto bx
fT:
	sC = m.G2
	sD = m.G2
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	*(*int32)(unsafe.Add(a, uint32(sC))) = sE - 20
	sF = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(sF)))
	tG = *(*float64)(unsafe.Add(a, uint32(cu)))
	sG = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	sH = *(*int32)(unsafe.Add(a, uint32(cu)+16))
	sI = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	eE = tG
	hd = sI
	he = sG
	hf = sH
	goto fU
Y:
	s2 = m.G2
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	*(*int32)(unsafe.Add(a, uint32(s3))) = hl
	s4 = m.G2
	s5 = m.G2
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	*(*int32)(unsafe.Add(a, uint32(s4))) = s6 + 4
	s7 = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(s7)))
	*(*float64)(unsafe.Add(a, uint32(cx))) = eE
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = hj
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = hk
	*(*int32)(unsafe.Add(a, uint32(cx)+16)) = en
	s8 = m.G2
	s9 = m.G2
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	*(*int32)(unsafe.Add(a, uint32(s8))) = ta + 20
	hm = 0
	goto X
fV:
	sK = m.G2
	sL = m.G2
	sM = *(*int32)(unsafe.Add(a, uint32(sL)))
	*(*int32)(unsafe.Add(a, uint32(sK))) = sM - 4
	sN = m.G2
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	sP = *(*int32)(unsafe.Add(a, uint32(sO)))
	el = sP
	goto fW
fX:
	sR = m.G0
	em = sR - 16
	m.G0 = em
	hg = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(em)+12)) = hg
	sS = *(*int32)(unsafe.Add(a, _consts[10]))
	cv = hg
	cw = sS
	en = em
	goto fY
fZ:
	m.StepsLeft = b - 1
	sU = Fn2814(m, cv, cw, 4, 20)
	a = m.M
	b = m.StepsLeft
	sV = m.G1
	if sV == 1 {
		hj = cv
		hk = cw
		hl = 0
		goto Y
	}
	X = sU
	goto f0
f1:
	*(*float64)(unsafe.Add(a, uint32(X+12))) = eE
	eo = base.B2i32(X == 0)
	goto f2
f3:
	if eo != 0 {
		goto o
	}
	if X&3 != 0 {
		goto o
	}
	sY = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if sY&8 != 0 {
		goto o
	}
	goto f4
f5:
	m.StepsLeft = b - 1
	Fn6784(m, X)
	a = m.M
	b = m.StepsLeft
	hi = 1
	s0 = m.G1
	if s0 == hi {
		hj = X
		hk = eo
		hl = hi
		goto Y
	}
	goto o
f6:
	m.G0 = en + 16
	hm = X
	goto X
by:
	m.G0 = c + 48
	m.StepsLeft = b
	return y
bA:
	*(*int32)(unsafe.Add(a, uint32(c))) = 16830634
	te = *(*int32)(unsafe.Add(a, _consts[18]))
	cy = te
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn2345(m, cy, 16810140, c)
	a = m.M
	b = m.StepsLeft
	tg = m.G1
	if tg == 1 {
		g = cy
		h = ep
		i = c
		j = eq
		k = er
		l = es
		o = eF
		n = 18
		goto a
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16830634
	tj = *(*int32)(unsafe.Add(a, _consts[18]))
	et = tj
	eu = c + 16
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn2345(m, et, 16810140, eu)
	a = m.M
	b = m.StepsLeft
	tl = m.G1
	if tl == 1 {
		g = et
		h = hq
		i = eu
		j = hr
		k = hs
		l = ht
		o = hy
		n = 19
		goto a
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn484(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, cl, cm, cn, co, cp, t, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var ar, as, bo, K, L, aO, bp, C, d, cz, cA, cB, cC, cD, cE, cF int32
	var D, cG, cH, aP, E, n, cI, bq, br, bs, cJ, cK, aQ, cL, cM, bt int32
	var cN, at, k, cO, ac, cP, cQ, cR, cS, cT, ad, cU, cV, cW, cX, cY int32
	var N, bu, aR, bv, O, cZ, c0, c1, c2, c3, c4, c5, ae, c6, c7, bw int32
	var bx, au, F, c8, by, c9, da, o, db, P, dc, dd, bz, bA, aS, af int32
	var ag, de, av, aT, aU, df, bB, dg, dh, bC, di, dj, aV, dk, bD, dl int32
	var aW, bE, bF, dm, dn, do, aw, ax, ay, dp, dq, dr, az, aA, aB, aC int32
	var aD, ds, dt, du, dv, dw, dx, ah, dy, dz, dA, bG, bH, dB, r, dC int32
	var ai, dD, dE, bI, bJ, aX, aE, Q, dF, aj, bK, aY, aZ, a0, dG, dH int32
	var dI, bL, bM, dJ, bN, dK, G, dL, bO, dM, b, s, l, v, dN, w int32
	var x, dO, dP, dQ, dR, bP, ak, a1, bQ, al, aF, dS, dT, p, aG, dU int32
	var dV, dW, y, z, dX, dY, dZ, bR, am, a2, bS, an, aH, d0, d1, a3 int32
	var bT, a4, A, bU, bV, d2, bW, a5, bX, aI, bY, ao, a6, ap, d3, bZ int32
	var d4, b0, d5, b1, d6, b2, aJ, b3, a7, b4, b5, a8, a9, b6, d7, b7 int32
	var b8, b9, ca, ba, bb, bc, cb, bd, be, H, B, d8, R, aK, d9, cc int32
	var cd, aq, aL, ea, ce, I, bf, J, eb, ec, ed, S, ee, ef, aM, cf int32
	var cg, ch, eg, ci, cj, j, e, f, g, h, i, eh, ck, ei, bg, ej int32
	var ek, el, bh, em, bi, aN, bj, bk, bl, bm, bn, en, eo, ep, T, U int32
	var V, W, X, Y, Z, aa, ab, eq, er, es, et, eu, ev, u, ew, ex int32
	var ey int32
	var ez int64
	q = 0
	cl = m.G1
	if cl == 2 {
		goto l
	}
	ar = l0
	as = q
	bo = q
	K = q
	L = q
	aO = q
	bp = q
	C = q
	d = q
m:
	cz = m.G1
	if cz == 2 {
		goto n
	}
	D = q
o:
	cG = m.G1
	if cG == 0 {
		goto p
	}
	E = bo
	n = bp
q:
	cI = m.G1
	bq = 0
	if base.B2i32(cI == bq)|base.B2i32(D == bq) != 0 {
		goto r
	}
s:
	cK = m.G1
	if cK == 0 {
		goto t
	}
	at = ar
	k = aO
u:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(D == 1) != 0 {
		goto v
	}
	r = as
w:
	dC = m.G1
	if dC != 0 {
		goto x
	}
	ai = r & 3
y:
	dD = m.G1
	if dD == 0 {
		goto z
	}
	aX = ai
	aE = K
	Q = L
A:
	dF = m.G1
	if dF == 0 {
		goto B
	}
	aZ = aX
	a0 = E
C:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(D == 2) != 0 {
		goto D
	}
E:
	dI = m.G1
	if dI == 0 {
		goto F
	}
	bL = aZ
	bM = a0
G:
	dJ = m.G1
	if dJ == 0 {
		goto H
	}
	b = bL
	s = bM
	l = aE
	v = C
I:
	dN = m.G1
	if dN == 0 {
		goto J
	}
	cb = r
	bd = s
	be = l
	H = Q
	B = d
K:
	d8 = m.G1
	if d8 == 0 {
		goto L
	}
	I = cb
	bf = bd
	J = be
M:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(D == 3) != 0 {
		goto N
	}
	S = bf
O:
	ee = m.G1
	if ee == 0 {
		goto P
	}
	cf = I
	cg = S
	ch = J
Q:
	eg = m.G1
	if eg == 0 {
		goto R
	}
S:
	j = b
	e = cf
	f = cg
	g = ch
	h = H
	i = B
a:
	eh = m.G1
	if eh == 0 {
		goto T
	}
	bg = j
U:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(D == 4) != 0 {
		goto V
	}
	bh = bg
W:
	em = m.G1
	if em == 0 {
		goto X
	}
	bi = bh
	aN = e
	bj = f
	bk = g
	bl = h
	bm = v
	bn = i
e:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(D == 5) != 0 {
		goto Y
	}
Z:
	ep = m.G1
	if ep == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 36
	cp = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(t)))
	cr = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(t)+24))
	cv = *(*int32)(unsafe.Add(a, uint32(t)+28))
	cw = *(*int32)(unsafe.Add(a, uint32(t)+32))
	cx = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ar = cq
	as = cx
	bo = cy
	K = cr
	L = cs
	aO = ct
	bp = cu
	C = cv
	d = cw
	goto m
b:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = ab
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(u))) = T
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = aa
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 36
	m.StepsLeft = c
	return 0
n:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	D = cF
	goto o
p:
	cH = m.G0
	aP = cH - 32
	m.G0 = aP
	E = aP + 24
	n = aP
	goto q
r:
	br = 0
	bs = 1
	m.StepsLeft = c - 1
	Fn514(m, E, ar, br, bs)
	a = m.M
	c = m.StepsLeft
	cJ = m.G1
	if cJ == bs {
		T = ar
		U = as
		V = E
		W = K
		X = L
		Y = aO
		Z = C
		aa = d
		ab = br
		goto b
	}
	goto s
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+28))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aQ
	cL = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	bt = 9
	cN = base.I32_div_u_s(cM*bt+17, bt)
	at = cN
	k = aQ
	goto u
v:
	ac = 0
	cP = m.G1
	if cP == 2 {
		goto ab
	}
	N = at
	bu = ac
	aR = ac
	bv = ac
	O = ac
ac:
	cZ = m.G1
	if cZ == 2 {
		goto ad
	}
	ae = ac
ae:
	c6 = m.G1
	if c6 == 0 {
		goto af
	}
	au = bu
	F = bv
ag:
	c8 = m.G1
	by = 0
	if base.B2i32(c8 == by)|base.B2i32(ae == by) != 0 {
		goto ah
	}
	o = aR
ai:
	db = m.G1
	if db != 0 {
		goto aj
	}
	P = base.B2i32(o == 0)
ak:
	dc = m.G1
	if dc == 0 {
		goto al
	}
	aS = P
	af = F
	ag = O
am:
	de = m.G1
	if de == 0 {
		goto an
	}
	aU = aS
ao:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(ae == 1) != 0 {
		goto ap
	}
aq:
	dh = m.G1
	if dh == 0 {
		goto ar
	}
	bC = aU
as:
	di = m.G1
	dj = m.G1
	if dj != 0 {
		goto at
	}
	aV = o + 20
	if ag&1 != 0 {
		goto au
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aV)))
	bD = dk
av:
	*(*int32)(unsafe.Add(a, uint32(bD))) = N
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	aW = aV
	bE = dl & 8
aw:
	if bE != 0 {
		goto ax
	}
	bF = 1
ay:
	if bF != 0 {
		goto az
	}
aA:
	do = m.G1
	if do == 0 {
		goto aB
	}
	aw = aW
	ax = af
	ay = ag
d:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(ae == 3) != 0 {
		goto aC
	}
aD:
	dr = m.G1
	if dr == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bH = 1
	dB = m.G1
	if dB == bH {
		T = at
		U = as
		V = E
		W = K
		X = L
		Y = k
		Z = C
		aa = d
		ab = bH
		goto b
	}
	r = bG
	goto w
ab:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 20
	cT = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(ad)))
	cV = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	N = cU
	bu = cV
	aR = cY
	bv = cW
	O = cX
	goto ac
c:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = aD
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = N
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = aC
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 20
	bG = 0
	goto f
ad:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	ae = c5
	goto ae
af:
	c7 = *(*int32)(unsafe.Add(a, _consts[19]))
	bw = 1
	if uint32(N) <= uint32(bw) {
		goto aF
	}
	bx = N
aG:
	au = c7
	F = bx<<2 + 16
	goto ag
aF:
	bx = bw
	goto aG
ah:
	m.StepsLeft = c - 1
	c9 = Fn2825(m, au, F, 17175504)
	a = m.M
	c = m.StepsLeft
	da = m.G1
	if da == 1 {
		az = au
		aA = aR
		aB = F
		aC = O
		aD = 0
		goto c
	}
	o = c9
	goto ai
aj:
	P = au
	goto ak
al:
	if P != 0 {
		aw = P
		ax = F
		ay = O
		goto d
	}
	if o&3 != 0 {
		aw = P
		ax = F
		ay = O
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(o)))
	if dd&31 != 12 {
		aw = P
		ax = F
		ay = O
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bA = bz & -2
	aS = bA
	af = bA
	ag = bz
	goto am
an:
	av = aS
aH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if av == 17175504 {
		bC = av
		goto as
	}
	aT = *(*int32)(unsafe.Add(a, uint32(av)+52))
	if aT != 0 {
		av = aT
		goto aH
	}
	aU = aT
	goto ao
ap:
	m.StepsLeft = c - 1
	Fn2371(m, af, 17175504)
	a = m.M
	c = m.StepsLeft
	bB = 1
	dg = m.G1
	if dg == bB {
		az = aU
		aA = o
		aB = af
		aC = ag
		aD = bB
		goto c
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	aW = bC
	bE = N
	goto aw
au:
	bD = aV
	goto av
ax:
	bF = di
	goto ay
az:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(ae == 2) != 0 {
		goto aI
	}
aJ:
	goto aA
aI:
	m.StepsLeft = c - 1
	Fn6784(m, o)
	a = m.M
	c = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		az = aW
		aA = o
		aB = af
		aC = ag
		aD = 2
		goto c
	}
	goto aJ
aB:
	bG = o
	goto f
aC:
	m.StepsLeft = c - 1
	Fn2372(m, o, 16837940)
	a = m.M
	c = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		az = aw
		aA = o
		aB = ax
		aC = ay
		aD = 3
		goto c
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ai = at
	goto y
z:
	if ai != 0 {
		bi = ai
		aN = r
		bj = E
		bk = K
		bl = L
		bm = C
		bn = d
		goto e
	}
	dE = *(*int32)(unsafe.Add(a, uint32(r)))
	if dE&31 != 12 {
		bi = ai
		aN = r
		bj = E
		bk = K
		bl = L
		bm = C
		bn = d
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bJ = bI & -2
	aX = bJ
	aE = bI
	Q = bJ
	goto A
B:
	aj = aX
aK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bK = base.B2i32(aj == 17175504)
	if aj == 17175504 {
		bL = aj
		bM = bK
		goto G
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aj)+52))
	if aY != 0 {
		aj = aY
		goto aK
	}
	aZ = aY
	a0 = bK
	goto C
D:
	m.StepsLeft = c - 1
	Fn2371(m, Q, 17175504)
	a = m.M
	c = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		T = aZ
		U = r
		V = a0
		W = aE
		X = Q
		Y = k
		Z = C
		aa = d
		ab = 2
		goto b
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bN = r + 20
	if aE&1 == 0 {
		goto aL
	}
	G = bN
aM:
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = 0
	dL = 1
	*(*uint16)(unsafe.Add(a, uint32(G)+12)) = uint16(dL)
	*(*int64)(unsafe.Add(a, uint32(G)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = r
	bO = 16
	dM = *(*int32)(unsafe.Add(a, uint32(k)+16))
	b = G
	s = dM
	l = k + bO
	v = G + bO
	goto I
aL:
	dK = *(*int32)(unsafe.Add(a, uint32(bN)))
	G = dK
	goto aM
J:
	if s == 0 {
		goto aN
	}
	p = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 0 < p {
		goto aO
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(k)+12)))
	z = base.I32_extend16_s(y)
	switch y {
	case 0:
		goto aP
	case 1:
		goto g
	case 2:
		goto aQ
	case 3:
		goto h
	default:
	}
	switch y - 65533 {
	case 0:
		goto h
	default:
	case 2:
		goto g
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	if 0 < z {
		goto aR
	}
	bR = -2
aS:
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(bR)
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bS = base.B2i32(uint32(a2) < uint32(am))
	if uint32(a2) < uint32(am) {
		goto aT
	}
	an = am
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	aH = an << 2
	if aH == 0 {
		j = aH
		e = an
		f = bS
		g = l
		h = am
		i = d
		goto a
	}
	base.MemoryCopy(m, v, l, aH)
	j = aH
	e = an
	f = bS
	g = l
	h = am
	i = d
	goto a
aN:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(k)+12)))
	x = base.I32_extend16_s(w)
	switch w {
	case 0:
		goto aV
	case 1:
		goto i
	case 2:
		goto aW
	case 3:
		goto j
	default:
	}
	switch w - 65533 {
	case 0:
		goto j
	default:
	case 2:
		goto i
	}
aW:
	dR = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dR
	if 0 < x {
		goto aX
	}
	bP = -2
aY:
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(bP)
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bQ = base.B2i32(uint32(a1) < uint32(ak))
	if uint32(a1) < uint32(ak) {
		goto aZ
	}
	al = ak
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	aF = al << 2
	if aF == 0 {
		j = aF
		e = al
		f = bQ
		g = l
		h = ak
		i = d
		goto a
	}
	base.MemoryCopy(m, v, l, aF)
	j = aF
	e = al
	f = bQ
	g = l
	h = ak
	i = d
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	if 0 < x {
		goto a1
	}
	dT = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(dT)
	j = b
	e = w
	f = s
	g = l
	h = x
	i = d
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	if 0 < x {
		goto a2
	}
	dQ = 65533
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(dQ)
	j = b
	e = w
	f = s
	g = l
	h = x
	i = d
	goto a
aV:
	dO = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(dO)
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	j = b
	e = w
	f = s
	g = l
	h = x
	i = d
	goto a
a2:
	dP = 3
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(dP)
	j = b
	e = w
	f = s
	g = l
	h = x
	i = d
	goto a
aX:
	bP = 2
	goto aY
aZ:
	al = a1
	goto a0
a1:
	dS = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(dS)
	j = b
	e = w
	f = s
	g = l
	h = x
	i = d
	goto a
a3:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a3
	bT = aG - p
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(bT) < uint32(a4) {
		goto a4
	}
	A = a4
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	bU = int32(*(*int16)(unsafe.Add(a, uint32(k)+12)))
	if bU <= 0 {
		goto a6
	}
	bV = 2
a7:
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(bV)
	d2 = base.B2i32(A == 0)
	if A == 0 {
		ba = d2
		bb = a4
		bc = a3
		goto k
	}
	bW = A & 3
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 4 <= uint32(A) {
		goto a8
	}
	b3 = a5
	a7 = a3
a9:
	b4 = 2
	b5 = 16
	a8 = a7<<(uint(b4)%32) + b + b5
	a9 = k + b3<<(uint(b4)%32) + b5
	b6 = bW
ba:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = d7
	b7 = 4
	b8 = a8 + b7
	b9 = a9 + b7
	ca = b6 - 1
	if ca != 0 {
		a8 = b8
		a9 = b9
		b6 = ca
		goto ba
	}
	ba = b8
	bb = b9
	bc = a7
k:
	cb = ba
	bd = A
	be = bb
	H = bc
	B = bU
	goto K
aO:
	aG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(p) < uint32(aG) {
		goto a3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	dU = int32(*(*int16)(unsafe.Add(a, uint32(k)+12)))
	if !(0 < dU) {
		dW = 65535
		*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(dW)
		j = b
		e = p
		f = s
		g = aG
		h = Q
		i = d
		goto a
	}
	dV = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(dV)
	j = b
	e = p
	f = s
	g = aG
	h = Q
	i = d
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	if 0 < z {
		goto bb
	}
	d1 = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(d1)
	j = b
	e = p
	f = z
	g = l
	h = y
	i = d
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	if 0 < z {
		goto bc
	}
	dZ = 65533
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(dZ)
	j = b
	e = p
	f = z
	g = l
	h = y
	i = d
	goto a
aP:
	dX = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(dX)
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	j = b
	e = p
	f = z
	g = l
	h = y
	i = d
	goto a
bc:
	dY = 3
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(dY)
	j = b
	e = p
	f = z
	g = l
	h = y
	i = d
	goto a
aR:
	bR = 2
	goto aS
aT:
	an = a2
	goto aU
bb:
	d0 = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(d0)
	j = b
	e = p
	f = z
	g = l
	h = y
	i = d
	goto a
a4:
	A = bT
	goto a5
a6:
	bV = -2
	goto a7
a8:
	bX = 0
	aI = bX
	bY = q
bd:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ao = b + aI
	a6 = 16
	ap = aI + (k + a5<<2)
	d3 = *(*int32)(unsafe.Add(a, uint32(ap+a6)))
	*(*int32)(unsafe.Add(a, uint32(ao+a6))) = d3
	bZ = 20
	d4 = *(*int32)(unsafe.Add(a, uint32(ap+bZ)))
	*(*int32)(unsafe.Add(a, uint32(ao+bZ))) = d4
	b0 = 24
	d5 = *(*int32)(unsafe.Add(a, uint32(ap+b0)))
	*(*int32)(unsafe.Add(a, uint32(ao+b0))) = d5
	b1 = 28
	d6 = *(*int32)(unsafe.Add(a, uint32(ap+b1)))
	*(*int32)(unsafe.Add(a, uint32(ao+b1))) = d6
	b2 = aI + a6
	aJ = bY - 4
	if bX-A&-4 != aJ {
		aI = b2
		bY = aJ
		goto bd
	}
	if bW == 0 {
		ba = b2
		bb = ao
		bc = ap
		goto k
	}
	b3 = a5 - aJ
	a7 = 0 - aJ
	goto a9
L:
	R = bd
be:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if R == 0 {
		cf = R
		cg = R
		ch = be
		goto Q
	}
	aK = R - 1
	d9 = *(*int32)(unsafe.Add(a, uint32(v+aK<<2)))
	if d9 == 0 {
		R = aK
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	cc = 1
	cd = b + 12
bf:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aq = cc - 1
	aL = cd + 4
	ea = *(*int32)(unsafe.Add(a, uint32(aL)))
	if ea == 0 {
		cc = aq
		cd = aL
		goto bf
	}
	if aq == 0 {
		j = b
		e = aq
		f = aK
		g = aL
		h = H
		i = B
		goto a
	}
	ce = aq + aK + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ce
	I = aq
	bf = ce
	J = aL
	goto M
N:
	m.StepsLeft = c - 1
	ec = Fn525(m, b, I)
	a = m.M
	c = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		T = b
		U = I
		V = bf
		W = J
		X = H
		Y = k
		Z = v
		aa = B
		ab = 3
		goto b
	}
	S = ec
	goto O
P:
	if S == 0 {
		j = b
		e = I
		f = S
		g = J
		h = H
		i = B
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aM = ef << 2
	if aM == 0 {
		j = aM
		e = I
		f = S
		g = J
		h = H
		i = B
		goto a
	}
	base.MemoryCopy(m, v, J, aM)
	j = aM
	e = I
	f = S
	g = J
	h = H
	i = B
	goto a
R:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ci
	if B <= ci {
		goto bg
	}
	cj = 1
bh:
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(cj)
	goto S
bg:
	cj = -1
	goto bh
T:
	ck = n + 16
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ck
	ei = *(*int32)(unsafe.Add(a, uint32(ck)))
	ez = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(n))) = ez
	bg = ei
	goto U
V:
	m.StepsLeft = c - 1
	ek = Fn511(m, n)
	a = m.M
	c = m.StepsLeft
	el = m.G1
	if el == 1 {
		T = bg
		U = e
		V = f
		W = g
		X = h
		Y = k
		Z = v
		aa = i
		ab = 4
		goto b
	}
	bh = ek
	goto W
X:
	m.G0 = n + 32
	m.StepsLeft = c
	return bh
Y:
	m.StepsLeft = c - 1
	Fn2372(m, aN, 16837940)
	a = m.M
	c = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		T = bi
		U = aN
		V = bj
		W = bk
		X = bl
		Y = k
		Z = bm
		aa = bn
		ab = 5
		goto b
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn522(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bR, bS, bT, bU, bV, e, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, c, t, A, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, b9, ca, cb, cc, cd, ce, cf, O, cg, aG, aH, aI, P, aJ, aK int32
	var ch, aL, aM, aN, Q, aO, aP, R, S, i, j, l, n, T, U, ci int32
	var aQ, B, V, W, aR, u, X, aS, aT, aU, Y, aV, aW, aX, aY, aZ int32
	var a0, v, Z, a1, d, a2, cj, a3, a4, aa, a5, ck, cl, a6, w, C int32
	var a7, o, a8, cm, cn, co, f, D, a9, ba, bb, bc, bd, be, ab, ac int32
	var bf, bg, bh, bi, ad, E, ae, F, p, af, q, G, cp, H, cq, cr int32
	var bj, cs, ct, cu, ag, cv, bk, bl, cw, bm, bn, ah, r, ai, cx, bo int32
	var bp, cy, x, I, cz, bq, br, y, aj, cA, bs, ak, z, J, bt, cB int32
	var cC, bu, cD, bv, cE, cF, K, al, bw, cG, bx, by, am, cH, k, cI int32
	var L, bz, bA, bB, cJ, an, ao, bC, bD, ap, bE, aq, bF, cK, ar, bG int32
	var as, bH, cL, N, at, bI, bJ, bK, au, cM, av, bL, s, cN, bM, bN int32
	var bO, bP, bQ, cO, cP, cQ, cR, cS, cT, g, cU, cV, cW int32
	h = 0
	bR = m.G1
	if bR == 2 {
		goto k
	}
	c = l0
	t = l1
	A = l2
	aw = h
	ax = h
	ay = h
	az = h
	aA = h
	aB = h
	aC = h
	aD = h
	aE = h
	aF = h
l:
	b9 = m.G1
	if b9 == 2 {
		goto m
	}
	O = h
n:
	cg = m.G1
	if cg == 0 {
		goto o
	}
	R = aw
	S = ax
	i = ay
	j = az
	l = aA
	n = aB
	T = aE
	U = aF
p:
	ci = m.G1
	if ci == 0 {
		goto q
	}
	F = t
	p = R
	af = S
	q = aC
	G = aD
r:
	cp = m.G1
	if cp == 0 {
		goto s
	}
	H = F
t:
	cq = m.G1
	if cq == 0 {
		goto u
	}
v:
	cr = m.G1
	bj = 0
	if base.B2i32(cr == bj)|base.B2i32(O == bj) != 0 {
		goto w
	}
x:
	ct = m.G1
	if ct == 0 {
		k = p
		goto b
	}
y:
	cu = m.G1
	if cu == 0 {
		goto z
	}
	bl = H
A:
	cw = m.G1
	if cw == 0 {
		goto B
	}
	ah = bl
	r = p
	ai = af
C:
	cx = m.G1
	if cx == 0 {
		goto D
	}
	bp = ah
E:
	cy = m.G1
	if cy == 0 {
		goto F
	}
	ak = bp
	z = r
	J = ai
	bt = n
G:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(O == 1) != 0 {
		goto H
	}
	bv = ak
I:
	cE = m.G1
	if cE == 0 {
		goto J
	}
	al = z
	bw = J
K:
	cG = m.G1
	if cG == 0 {
		goto L
	}
	am = al
d:
	cH = m.G1
	if cH == 0 {
		goto M
	}
N:
	k = am
b:
	cI = m.G1
	if cI == 0 {
		goto O
	}
	bL = k
P:
	s = bL
c:
	cN = m.G1
	if cN == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 52
	bV = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bW
	t = b8
	A = bX
	aw = bY
	ax = bZ
	ay = b0
	az = b1
	aA = b2
	aB = b3
	aC = b4
	aD = b5
	aE = b6
	aF = b7
	goto l
e:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = bQ
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bN
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bO
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bP
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = U
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 52
	m.StepsLeft = b
	return 0
m:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	O = cf
	goto n
o:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aI = aH * 9
	P = aI + A
	if aG <= P {
		goto R
	}
	if int32(1)<<(uint(t)%32)&98 != 0 {
		goto S
	}
	aJ = 0
T:
	if aJ == 0 {
		goto U
	}
	aM = 0
	aN = aM - P
	Q = aM
V:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = base.I32_div_u_s(Q, int32(9))
	R = aG
	S = base.B2i32(uint32(aO) <= uint32(aP))
	i = aP
	j = Q
	l = aN
	n = aO
	T = aH
	U = aI
	goto p
R:
	aN = 0
	Q = P
	goto V
S:
	aJ = base.B2i32(uint32(t) <= 6)
	goto T
U:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aK
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	ch = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if ch <= aK {
		goto W
	}
	aL = 1
X:
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(aL)
	m.StepsLeft = b
	return 0
W:
	aL = -1
	goto X
q:
	if S != 0 {
		s = R
		goto c
	}
	aQ = c + 16
	B = aQ + i<<2
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	W = 1
	aR = j + i*-9
	u = 8 - aR
	if u <= 0 {
		v = W
		goto f
	}
	X = 7
	aS = u & X
	if uint32(X) <= uint32(i*9-j+X) {
		goto Y
	}
	aW = W
Z:
	aX = 0 - aS
	aY = aW
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = aY * 10
	a0 = aX + 1
	if a0 != 0 {
		aX = a0
		aY = aZ
		goto aa
	}
	v = aZ
f:
	Z = base.I32_div_u_s(V, v)
	a1 = 10
	d = base.I32_div_u_s(Z, a1)
	a2 = base.B2i32(v*Z != V)
	cj = base.I32_rem_u_s(V, v*a1)
	a3 = base.B2i32(cj == 0)
	a4 = i + 1
	if uint32(n) <= uint32(a4) {
		w = a3
		C = a2
		goto g
	}
	aa = i<<2 + c + 20
	a5 = n + (i ^ -1)
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aa)))
	cl = base.I32_rem_u_s(ck, int32(1000000000))
	if cl == 0 {
		goto ac
	}
	w = 0
	C = 1
g:
	a7 = (n - a4) << 2
	if a7 != 0 {
		goto ad
	}
ae:
	o = d*-10 + Z
	switch t - 1 {
	case 0:
		goto af
	default:
		f = d
	case 2:
		goto ag
	case 3:
		goto ah
	case 4:
		goto ai
	case 5:
		goto aj
	case 6:
		goto ak
	}
a:
	if u < 0 {
		E = f
		ae = o
		goto h
	}
	D = f
i:
	a9 = 9
	ba = i*a9 - j + a9
	bb = 7
	bc = ba & bb
	if uint32(bb) <= uint32(u) {
		goto al
	}
	bf = D
am:
	bg = bf
	bh = 0 - bc
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = bg * 10
	ad = bh + 1
	if ad != 0 {
		bg = bi
		bh = ad
		goto an
	}
	E = bi
	ae = ad
h:
	F = base.B2i32(uint32(E) < 1000000000)
	p = E
	af = ae
	q = aQ
	G = B
	goto r
Y:
	aT = u & 2147483640
	aU = W
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = aU * 100000000
	aV = aT - 8
	if aV != 0 {
		aT = aV
		aU = Y
		goto ao
	}
	if aS == 0 {
		v = Y
		goto f
	}
	aW = Y
	goto Z
ac:
	a6 = a5 - 1
	if a6 != 0 {
		aa = aa + 4
		a5 = a6
		goto ab
	}
	w = a3
	C = a2
	goto g
ad:
	base.MemoryFill(m, B+4, int32(0), a7)
	goto ae
ak:
	if 6 <= uint32(o) {
		goto ap
	}
	if o != 5 {
		f = d
		goto a
	}
	if C != 0 {
		goto aq
	}
	if aR == 0 {
		goto ar
	}
	f = d + d&1
	goto a
aj:
	if w != 0 {
		f = d
		goto a
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	f = d + int32(uint32(cn)>>15)
	goto a
ai:
	if w != 0 {
		f = d
		goto a
	}
	cm = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	f = d + base.B2i32(0 < cm)
	goto a
ah:
	a8 = 5
	f = d + (C&base.B2i32(o == a8) | base.B2i32(uint32(a8) < uint32(o)))
	goto a
ag:
	f = d + base.B2i32(4 < uint32(o))
	goto a
af:
	f = d + base.B2i32(w == 0)
	goto a
ap:
	f = d + 1
	goto a
aq:
	f = d + 1
	goto a
ar:
	if uint32(j) < 9 {
		D = d
		goto i
	}
	co = *(*int32)(unsafe.Add(a, uint32(B-4)))
	D = d + co&1
	goto i
al:
	bd = D
	be = ba & -8
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = bd * 100000000
	ac = be - 8
	if ac != 0 {
		bd = ab
		be = ac
		goto as
	}
	if bc == 0 {
		E = ab
		ae = ac
		goto h
	}
	bf = ab
	goto am
s:
	if F != 0 {
		bl = F
		goto A
	}
	H = base.B2i32(uint32(j) < 9)
	goto t
u:
	if H != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	goto v
w:
	m.StepsLeft = b - 1
	Fn536(m, c, i)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		bM = H
		bN = p
		bO = af
		bP = n
		bQ = 0
		goto e
	}
	goto x
z:
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T + ag
	cv = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if 0 < cv {
		goto at
	}
	bk = -2
au:
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(bk)
	k = p
	goto b
at:
	bk = 2
	goto au
B:
	*(*int32)(unsafe.Add(a, uint32(G))) = p
	bm = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	bn = bm & 65535
	ah = base.B2i32(3 < uint32(bn))
	r = bn
	ai = bm
	goto C
D:
	if base.B2i32(ah == 0)&base.B2i32(r != 2) != 0 {
		am = r
		goto d
	}
	bo = r - 65533
	switch bo {
	case 0, 2:
		am = r
		goto d
	default:
	}
	bp = bo
	goto E
F:
	x = n
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		al = x
		bw = ai
		goto K
	}
	I = x - 1
	cz = *(*int32)(unsafe.Add(a, uint32(q+I<<2)))
	if cz == 0 {
		x = I
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	bq = 1
	br = c + 12
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = bq - 1
	aj = br + 4
	cA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cA == 0 {
		bq = y
		br = aj
		goto aw
	}
	if y == 0 {
		k = y
		goto b
	}
	bs = y + I + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bs
	ak = bs
	z = y
	J = aj
	bt = I
	goto G
H:
	m.StepsLeft = b - 1
	cC = Fn525(m, c, z)
	a = m.M
	b = m.StepsLeft
	bu = 1
	cD = m.G1
	if cD == bu {
		bM = ak
		bN = z
		bO = J
		bP = bt
		bQ = bu
		goto e
	}
	bv = cC
	goto I
J:
	if bv == 0 {
		k = z
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = cF << 2
	if K == 0 {
		k = K
		goto b
	}
	base.MemoryCopy(m, q, J, K)
	k = K
	goto b
L:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bx
	if bw <= bx {
		goto ax
	}
	by = 1
ay:
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(by)
	k = al
	goto b
ax:
	by = -1
	goto ay
M:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	goto N
O:
	L = 1
	if l <= 0 {
		s = L
		goto c
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	if bz == 1 {
		s = L
		goto c
	}
	if bz == 65535 {
		s = L
		goto c
	}
	bA = 9
	bB = base.I32_div_u_s(l, bA)
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = bB + cJ
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = an
	ao = base.I32_rem_u_s(l, bA)
	if ao == 0 {
		s = L
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if U-(j+(A^-1)) != l-bB*9-l {
		goto az
	}
	bJ = bC
	bK = an
aA:
	au = bJ * 10
	if uint32(au) < 1000000000 {
		av = au
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bK + 1
	cM = base.I32_div_u_s(au, int32(1000000000))
	av = cM
j:
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	bL = 1
	goto P
az:
	bD = bC
	ap = an
	bE = ao & 14
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = bD * 10
	if 1000000000 <= uint32(aq) {
		goto aC
	}
	ar = ap
	bG = aq
aD:
	as = bG * 10
	if 1000000000 <= uint32(as) {
		goto aE
	}
	N = as
	at = ar
aF:
	bI = bE - 2
	if bI != 0 {
		bD = N
		ap = at
		bE = bI
		goto aB
	}
	if ao&1 == 0 {
		av = N
		goto j
	}
	bJ = N
	bK = at
	goto aA
aC:
	bF = ap + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bF
	cK = base.I32_div_u_s(aq, int32(1000000000))
	ar = bF
	bG = cK
	goto aD
aE:
	bH = ar + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bH
	cL = base.I32_div_u_s(as, int32(1000000000))
	N = cL
	at = bH
	goto aF
Q:
	m.StepsLeft = b
	return s
}
func Fn527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, br, bs, bt, bu, bv, A, bw, bx, by, bz, bA, bB, bC, bD, l int32
	var f, G, aH, aI, aJ, al, am, bE, bF, bG, bH, bI, bJ, bK, p, bL int32
	var bM, an, X, r, q, bN, aK, aL, aM, bO, bP, ao, bQ, bR, aN, aO int32
	var aP, Y, Z, o, bS, aQ, bT, bU, bV, c, bW, B, bX, bY, O, bZ int32
	var aR, b0, b1, b2, ap, b3, aa, b4, b5, b6, aq, b7, aS, b8, b9, P int32
	var ca, aT, cb, cc, cd, ar, ce, ab, cf, cg, ch, as, ci, aU, H, ac int32
	var cj, at, ad, ck, cl, cm, Q, cn, co, cp, cq, au, cr, I, ae, aV int32
	var cs, av, af, ct, cu, cv, R, cw, cx, cy, cz, aw, cA, aW, aX, aY int32
	var cB, aZ, J, S, K, cC, cD, cE, ax, cF, a0, d, ay, cG, a1, L int32
	var e, n, C, T, a2, a3, a4, a5, N, a6, ag, a7, ah, ai, aj, a8 int32
	var az, U, ak, V, W, a9, ba, aA, bb, aB, aC, aD, aE, bc, bd, g int32
	var h, i, j, k, be, D, aF, aG, bf, bg, bh, cH, bi, bj, bk, bl int32
	var bm, bn, bo, cI, cJ, cK, bp, cL, bq, s, cM, t, u, v, w, x int32
	var y, z, cN, cO, cP, cQ, cR, cS, E, cT, cU, cV int32
	F = 0
	br = m.G1
	if br == 2 {
		goto g
	}
	l = l0
	f = l1
	G = l2
	aH = F
	aI = F
	aJ = F
	al = F
	am = F
h:
	bE = m.G1
	if bE == 2 {
		goto i
	}
	p = F
j:
	bL = m.G1
	if bL == 0 {
		goto k
	}
	X = aH
	r = aI
	q = aJ
l:
	bN = m.G1
	aK = 0
	if base.B2i32(bN == aK)|base.B2i32(p == aK) != 0 {
		goto m
	}
n:
	bP = m.G1
	if bP == 0 {
		goto o
	}
	Y = X
	Z = al
	o = am
p:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(p == 1) != 0 {
		goto q
	}
r:
	bU = m.G1
	if bU == 0 {
		goto s
	}
	c = Z
t:
	bW = m.G1
	if bW == 0 {
		goto u
	}
	B = Y
v:
	bX = m.G1
	if bX == 0 {
		goto w
	}
	O = B
x:
	bZ = m.G1
	if O != 0 {
		goto y
	}
	aR = 1
z:
	if aR != 0 {
		goto A
	}
	aa = O
B:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(p == 3) != 0 {
		goto C
	}
	aq = aa
D:
	b7 = m.G1
	if b7 == 0 {
		s = aq
		goto c
	}
	aS = aq
E:
	b8 = m.G1
	if b8 == 0 {
		goto F
	}
	P = aS
G:
	ca = m.G1
	if P != 0 {
		goto H
	}
	aT = 1
I:
	if aT != 0 {
		goto J
	}
	ab = P
K:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(p == 5) != 0 {
		goto L
	}
	as = l
M:
	ci = m.G1
	if ci == 0 {
		goto N
	}
	H = as
	ac = ab
O:
	cj = m.G1
	if cj == 0 {
		goto P
	}
	ad = r
Q:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(p == 6) != 0 {
		goto R
	}
	Q = ac
S:
	cn = m.G1
	if cn == 0 {
		goto T
	}
U:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(p == 7) != 0 {
		goto V
	}
	au = Q
W:
	cr = m.G1
	if cr == 0 {
		s = au
		goto c
	}
	I = H
	ae = au
	aV = ad
X:
	cs = m.G1
	if cs == 0 {
		goto Y
	}
	af = aV
Z:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(p == 8) != 0 {
		goto aa
	}
	R = ae
ab:
	cw = m.G1
	if cw == 0 {
		goto ac
	}
ad:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(p == 9) != 0 {
		goto ae
	}
	aw = R
af:
	cA = m.G1
	if cA == 0 {
		s = aw
		goto c
	}
	aW = I
	aX = aw
	aY = af
ag:
	cB = m.G1
	if cB != 0 {
		goto ah
	}
	aZ = G
ai:
	J = aW
	S = aX
	K = aZ
d:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(p == 10) != 0 {
		goto aj
	}
	ax = S
ak:
	cF = m.G1
	if cF == 0 {
		s = ax
		goto c
	}
	a0 = J
	d = ax
	ay = K
al:
	cG = m.G1
	if cG == 0 {
		goto am
	}
	D = a0
	aF = f
	aG = d
	bf = ay
	bg = c
	bh = o
an:
	cH = m.G1
	if cH == 0 {
		goto ao
	}
ap:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(p == 11) != 0 {
		goto aq
	}
ar:
	cK = m.G1
	if cK == 0 {
		goto as
	}
at:
	bp = 1
	cL = m.G1
	if cL != 0 {
		goto au
	}
	bq = D<<(uint(bp)%32) | bp
av:
	s = bq
c:
	cM = m.G1
	if cM == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 32
	bv = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(A)))
	bx = *(*int32)(unsafe.Add(a, uint32(A)+8))
	by = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(A)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(A)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(A)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(A)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(A)+4))
	l = bw
	f = bD
	G = bx
	aH = by
	aI = bz
	aJ = bA
	al = bB
	am = bC
	goto h
b:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = z
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(E))) = t
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = y
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 32
	m.StepsLeft = b
	return 0
i:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	p = bK
	goto j
k:
	bM = m.G0
	an = bM - 32
	m.G0 = an
	X = an + 24
	r = 0
	q = an
	goto l
m:
	aL = 0
	aM = 1
	m.StepsLeft = b - 1
	Fn514(m, X, l, aL, aM)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == aM {
		t = l
		u = f
		v = X
		w = r
		x = al
		y = am
		z = aL
		goto b
	}
	goto n
o:
	ao = *(*int32)(unsafe.Add(a, uint32(q)+28))
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = ao
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+24))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	aN = bR * 9
	aO = 32
	if uint32(aO) < uint32(aN) {
		goto ax
	}
	aP = aO
ay:
	Y = ao
	Z = aP
	o = q + 24
	goto p
ax:
	aP = aN
	goto ay
q:
	m.StepsLeft = b - 1
	Fn514(m, o, f, Z, 0)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	bT = m.G1
	if bT == aQ {
		t = l
		u = f
		v = Y
		w = r
		x = Z
		y = o
		z = aQ
		goto b
	}
	goto r
s:
	bV = *(*int32)(unsafe.Add(a, uint32(q)+28))
	c = bV
	goto t
u:
	if c != 0 {
		a0 = l
		d = Y
		ay = r
		goto al
	}
	B = G - 42
	goto v
w:
	switch B {
	case 0:
	default:
		J = l
		S = B
		K = r
		goto d
	case 18, 20:
		aW = l
		aX = B
		aY = r
		goto ag
	case 19:
		aS = B
		goto E
	case 29:
		H = l
		ac = B
		goto O
	case 34:
		I = l
		ae = B
		aV = r
		goto X
	}
	bY = *(*int32)(unsafe.Add(a, _consts[20]))
	O = bY
	goto x
y:
	aR = bZ
	goto z
A:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(p == 2) != 0 {
		goto az
	}
	ap = O
aA:
	b3 = m.G1
	if b3 == 0 {
		goto aB
	}
aC:
	aa = ap
	goto B
az:
	m.StepsLeft = b - 1
	b1 = Fn6292(m, 16914324, 3)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		t = l
		u = f
		v = O
		w = r
		x = c
		y = o
		z = 2
		goto b
	}
	ap = b1
	goto aA
aB:
	*(*int32)(unsafe.Add(a, _consts[20])) = ap
	goto aC
C:
	m.StepsLeft = b - 1
	b5 = Fn4238(m, l, f, aa)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		t = l
		u = f
		v = aa
		w = r
		x = c
		y = o
		z = 3
		goto b
	}
	aq = b5
	goto D
F:
	b9 = *(*int32)(unsafe.Add(a, _consts[21]))
	P = b9
	goto G
H:
	aT = ca
	goto I
J:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(p == 4) != 0 {
		goto aD
	}
	ar = P
aE:
	ce = m.G1
	if ce == 0 {
		goto aF
	}
aG:
	ab = ar
	goto K
aD:
	m.StepsLeft = b - 1
	cc = Fn6292(m, 16915506, 2)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		t = l
		u = f
		v = P
		w = r
		x = c
		y = o
		z = 4
		goto b
	}
	ar = cc
	goto aE
aF:
	*(*int32)(unsafe.Add(a, _consts[21])) = ar
	goto aG
L:
	m.StepsLeft = b - 1
	cg = Fn4238(m, l, f, ab)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		t = l
		u = f
		v = ab
		w = r
		x = c
		y = o
		z = 5
		goto b
	}
	as = cg
	goto M
N:
	if as&-3 != 0 {
		goto aH
	}
	aU = 0
aI:
	s = aU
	goto c
aH:
	aU = 6
	goto aI
P:
	at = *(*int32)(unsafe.Add(a, _consts[22]))
	if at != 0 {
		J = H
		S = ac
		K = at
		goto d
	}
	ad = at
	goto Q
R:
	m.StepsLeft = b - 1
	cl = Fn6292(m, 16915408, 2)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		t = H
		u = f
		v = ac
		w = ad
		x = c
		y = o
		z = 6
		goto b
	}
	Q = cl
	goto S
T:
	*(*int32)(unsafe.Add(a, _consts[22])) = Q
	goto U
V:
	m.StepsLeft = b - 1
	cp = Fn4239(m, H, f, Q)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		t = H
		u = f
		v = Q
		w = ad
		x = c
		y = o
		z = 7
		goto b
	}
	au = cp
	goto W
Y:
	av = *(*int32)(unsafe.Add(a, _consts[23]))
	if av != 0 {
		J = I
		S = ae
		K = av
		goto d
	}
	af = av
	goto Z
aa:
	m.StepsLeft = b - 1
	cu = Fn6292(m, 16915509, 2)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		t = I
		u = f
		v = ae
		w = af
		x = c
		y = o
		z = 8
		goto b
	}
	R = cu
	goto ab
ac:
	*(*int32)(unsafe.Add(a, _consts[23])) = R
	goto ad
ae:
	m.StepsLeft = b - 1
	cy = Fn4239(m, I, f, R)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		t = I
		u = f
		v = R
		w = af
		x = c
		y = o
		z = 9
		goto b
	}
	aw = cy
	goto af
ah:
	aZ = aY
	goto ai
aj:
	m.StepsLeft = b - 1
	cD = Fn4239(m, J, f, K)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		t = J
		u = f
		v = S
		w = K
		x = c
		y = o
		z = 10
		goto b
	}
	ax = cD
	goto ak
am:
	a1 = 999
	L = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	if L == 0 {
		g = a1
		h = d
		i = ay
		j = c
		k = o
		goto a
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	if e == 0 {
		g = a1
		h = d
		i = e
		j = c
		k = o
		goto a
	}
	n = base.I32_extend16_s(L)
	C = base.I32_extend16_s(e)
	if base.B2i32(L != 65533)&base.B2i32(L != 3) == 0 {
		goto aJ
	}
	if base.B2i32(e != 65533)&base.B2i32(e != 3) == 0 {
		goto aK
	}
	if base.B2i32(L != 65535)&base.B2i32(L != 1) == 0 {
		goto aL
	}
	if 0 < n {
		goto aM
	}
	N = -1
aN:
	if e == 1 {
		g = N
		h = d
		i = e
		j = c
		k = n
		goto a
	}
	if e == 65535 {
		g = N
		h = d
		i = e
		j = c
		k = n
		goto a
	}
	if n <= 0 {
		goto e
	}
	if 0 < C {
		goto e
	}
	g = 1
	h = d
	i = e
	j = c
	k = n
a:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = q + 16
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = q + 24
	if g == 999 {
		goto aO
	}
	D = g
	aF = G - 42
	aG = h
	bf = i
	bg = j
	bh = k
	goto an
aJ:
	if base.B2i32(e != 65533)&base.B2i32(e != 3) != 0 {
		goto aP
	}
	T = n - C
aQ:
	if 0 < T {
		g = 1
		h = d
		i = e
		j = c
		k = T
		goto a
	}
	if T != 0 {
		goto aR
	}
	a2 = 0
aS:
	g = a2
	h = d
	i = e
	j = c
	k = T
	goto a
aP:
	T = n
	goto aQ
aR:
	a2 = -1
	goto aS
aK:
	if C < 0 {
		goto aT
	}
	a3 = -1
aU:
	g = a3
	h = d
	i = e
	j = c
	k = n
	goto a
aT:
	a3 = 1
	goto aU
aL:
	a4 = 0
	if e == 1 {
		g = a4
		h = d
		i = e
		j = c
		k = n
		goto a
	}
	if e == 65535 {
		g = a4
		h = d
		i = e
		j = c
		k = n
		goto a
	}
	if 0 < C {
		goto aV
	}
	a5 = 1
aW:
	g = a5
	h = d
	i = e
	j = c
	k = n
	goto a
aV:
	a5 = -1
	goto aW
aM:
	N = 1
	goto aN
e:
	if 0 < n {
		goto aX
	}
	if !(C <= 0) {
		g = -1
		h = d
		i = e
		j = c
		k = n
		goto a
	}
aX:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ag < a6 {
		g = N
		h = d
		i = ag
		j = c
		k = n
		goto a
	}
	if a6 < ag {
		goto aY
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(ah) < uint32(ai) {
		goto aZ
	}
	aj = ai
a0:
	if aj == 0 {
		aB = d
		aC = aj
		aD = c
		aE = n
		goto f
	}
	a8 = 16
	az = c + a8
	U = d + a8
	ak = aj
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(az)))
	if uint32(W) < uint32(V) {
		g = N
		h = U
		i = ak
		j = V
		k = W
		goto a
	}
	if uint32(W) <= uint32(V) {
		goto a2
	}
	if 0 < C {
		goto a3
	}
	bb = 1
a4:
	g = bb
	h = U
	i = ak
	j = V
	k = W
	goto a
aY:
	if C <= 0 {
		goto a5
	}
	a7 = -1
a6:
	g = a7
	h = d
	i = ag
	j = c
	k = n
	goto a
a5:
	a7 = 1
	goto a6
f:
	if uint32(ai) <= uint32(ah) {
		goto a7
	}
	if 0 < C {
		goto a8
	}
	bd = 1
a9:
	g = bd
	h = aB
	i = aC
	j = aD
	k = aE
	goto a
aZ:
	aj = ah
	goto a0
a2:
	a9 = 4
	ba = U + a9
	aA = ak - 1
	if aA == 0 {
		aB = ba
		aC = aA
		aD = V
		aE = W
		goto f
	}
	az = az + a9
	U = ba
	ak = aA
	goto a1
a3:
	bb = -1
	goto a4
a7:
	if uint32(ai) < uint32(ah) {
		goto ba
	}
	bc = 0
bb:
	g = bc
	h = aB
	i = aC
	j = aD
	k = aE
	goto a
ba:
	bc = N
	goto bb
a8:
	bd = -1
	goto a9
aO:
	if G == 42 {
		goto bc
	}
	be = 0
bd:
	s = be
	goto c
bc:
	be = 2
	goto bd
ao:
	switch aF {
	case 0:
		goto at
	default:
	case 18:
		goto be
	case 19:
		goto bf
	case 20:
		goto bg
	case 29:
		goto bh
	case 34:
		goto bi
	}
	goto ap
be:
	s = D >> 31 & 6
	goto c
bi:
	bn = 0
	if D <= bn {
		goto bj
	}
	bo = bn
bk:
	s = bo
	goto c
bg:
	bl = 0
	if bl < D {
		goto bl
	}
	bm = bl
bm:
	s = bm
	goto c
bh:
	bj = 0
	if bj <= D {
		goto bn
	}
	bk = bj
bo:
	s = bk
	goto c
bf:
	if D != 0 {
		goto bp
	}
	bi = 6
bq:
	s = bi
	goto c
bp:
	bi = 0
	goto bq
bn:
	bk = 6
	goto bo
bl:
	bm = 6
	goto bm
bj:
	bo = 6
	goto bk
aq:
	m.StepsLeft = b - 1
	Fn2365(m, 16941553, 0)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		t = D
		u = aF
		v = aG
		w = bf
		x = bg
		y = bh
		z = 11
		goto b
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	bq = aG
	goto av
aw:
	m.G0 = q + 32
	m.StepsLeft = b
	return s
}
func Fn711(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, bY, bZ, b0, b1, b2, h, b3, b4, b5, b6, b7, b8, b9, b, d int32
	var i, aW, aX, aY, H, ca, cb, cc, cd, ce, cf, cg, j, ch, ci, aZ int32
	var cj, o, z, f, ck, a0, cl, a1, cm, a2, cn, co, A, cp, ab, cq int32
	var cr, a3, a4, I, cs, a5, ct, J, ac, ad, a6, cu, ae, a7, af, a8 int32
	var ag, cv, cw, B, cx, cy, a9, cz, cA, ah, cB, K, ba, cC, bb, bc int32
	var cD, bd, L, ai, cE, be, aj, N, O, cF, cG, bf, cH, P, cI, ak int32
	var al, am, cJ, bg, an, bh, p, k, q, cK, bi, cL, ao, cM, bj, ap int32
	var C, cN, cO, cP, aq, cQ, Q, cR, cS, bk, bl, bm, bn, D, r, cT int32
	var R, cU, ar, cV, bo, as, g, cW, cX, cY, at, cZ, au, bp, av, aw int32
	var S, c0, bq, br, c1, ax, ay, c2, T, U, az, bs, c3, aA, bt, aB int32
	var bu, aC, c4, c5, E, c6, c7, bv, c8, c9, V, da, db, W, bw, aD int32
	var aE, dc, bx, dd, de, aF, df, by, aG, bz, dg, bA, aH, X, dh, di int32
	var aI, bB, bC, bD, bE, aJ, bF, dj, bG, dk, aK, aL, dl, Y, Z, F int32
	var bH, dm, aM, bI, aN, bJ, aO, dn, do, G, dp, dq, bK, dr, ds, aP int32
	var dt, aa, bL, aQ, aR, du, bM, dv, dw, aS, dx, bN, bO, dy, aT, l int32
	var dz, dA, bP, dB, dC, bQ, dD, dE, bR, bS, dF, dG, bT, aU, dH, dI int32
	var aV, dJ, bU, bV, e, dK, s, t, u, v, w, dL, dM, dN, dO, dP int32
	var dQ, n, dR, dS, dT int32
	var dU, dV, bW, bX, x, dW, dX, dY, dZ int64
	y = 0
	bY = m.G1
	if bY == 2 {
		goto i
	}
	b = l0
	d = l1
	i = l2
	aW = y
	aX = y
	aY = y
	H = y
j:
	ca = m.G1
	if ca == 2 {
		goto k
	}
	j = y
l:
	ch = m.G1
	if ch == 0 {
		goto m
	}
	o = aW
	z = aX
	f = aY
n:
	ck = m.G1
	if z != 0 {
		goto o
	}
	a0 = 1
p:
	if a0 != 0 {
		goto q
	}
	L = o
	ai = z
r:
	cE = m.G1
	if L != 0 {
		goto s
	}
	be = 1
t:
	if be == 0 {
		ak = L
		al = ai
		am = H
		goto c
	}
	aj = L
	N = ai
	O = H
u:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
	P = aj
w:
	cI = m.G1
	if cI == 0 {
		goto x
	}
	ak = P
	al = N
	am = O
c:
	cJ = m.G1
	if cJ == 0 {
		goto y
	}
	p = ak
	k = al
	q = am
z:
	cK = m.G1
	if q != 0 {
		goto A
	}
	bi = 1
B:
	if bi == 0 {
		aT = p
		l = k
		goto d
	}
	cL = m.G1
	if cL == 0 {
		goto C
	}
	ap = i
	C = p
D:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(j == 2) != 0 {
		goto E
	}
	aq = ap
F:
	cQ = m.G1
	if cQ == 0 {
		goto G
	}
	bk = aq
	bl = C
	bm = k
H:
	bn = bk
	D = bl
	r = bm
I:
	cT = m.G1
	if cT != 0 {
		goto J
	}
	R = D - 13
K:
	cU = m.G1
	if cU == 0 {
		goto L
	}
	as = R
	g = D
M:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(j == 3) != 0 {
		goto N
	}
	at = as
O:
	cZ = m.G1
	if cZ == 0 {
		goto P
	}
	av = at
	aw = r
	S = q
Q:
	c0 = m.G1
	if c0 == 0 {
		goto R
	}
	ax = av
	ay = aw
S:
	c2 = m.G1
	if c2 == 0 {
		goto T
	}
	aD = ax
	aE = ay
U:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(j == 4) != 0 {
		goto V
	}
	aF = g
W:
	df = m.G1
	if df == 0 {
		e = aF
		goto a
	}
	by = aD
	aG = aF
	bz = aE
X:
	dg = m.G1
	if dg == 0 {
		goto Y
	}
	bA = by
	aH = aG
	X = bz
Z:
	dh = m.G1
	if dh == 0 {
		goto aa
	}
	bD = bA
	bE = aH
	aJ = X
	bF = S
ab:
	dj = m.G1
	if dj == 0 {
		goto ac
	}
	aK = bD
	aL = bE
ad:
	dl = m.G1
	if dl == 0 {
		goto ae
	}
	aQ = aL
	aR = aJ
af:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(j == 5) != 0 {
		goto ag
	}
	aS = aQ
ah:
	dx = m.G1
	if dx == 0 {
		e = aS
		goto a
	}
	bN = aS
	bO = aR
ai:
	dy = m.G1
	if dy == 0 {
		goto aj
	}
	aT = bN
	l = bO
d:
	dz = m.G1
	if dz == 0 {
		goto ak
	}
	bT = aT
	aU = l
al:
	dH = m.G1
	if dH == 0 {
		goto am
	}
	bV = bT
an:
	e = bV
a:
	dK = m.G1
	if dK == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 28
	b2 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(h)))
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = b3
	d = b9
	i = b4
	aW = b5
	aX = b6
	aY = b7
	H = b8
	goto j
b:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = w
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(n))) = b
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = v
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 28
	m.StepsLeft = c
	return 0
k:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	j = cg
	goto l
m:
	ci = m.G0
	aZ = ci - 32
	m.G0 = aZ
	cj = *(*int32)(unsafe.Add(a, uint32(b)+156))
	o = cj
	z = base.B2i32(i == 0)
	f = aZ
	goto n
o:
	a0 = ck
	goto p
q:
	cl = m.G1
	if o != 0 {
		goto ap
	}
	a1 = 1
aq:
	if a1 == 0 {
		ab = o
		goto e
	}
	cm = m.G1
	a2 = 0
	if base.B2i32(cm == a2)|base.B2i32(j == a2) != 0 {
		goto ar
	}
	A = o
as:
	cp = m.G1
	if cp == 0 {
		goto at
	}
	ab = A
e:
	cq = m.G1
	if cq != 0 {
		goto au
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+144))
	a3 = cr
av:
	a4 = ab
	I = a3
aw:
	cs = m.G1
	if cs == 0 {
		goto ax
	}
	L = a4
	ai = I
	goto r
ap:
	a1 = cl
	goto aq
ar:
	m.StepsLeft = c - 1
	cn = Fn968(m, b)
	a = m.M
	c = m.StepsLeft
	co = m.G1
	if co == 1 {
		s = i
		t = o
		u = z
		v = H
		w = 0
		goto b
	}
	A = cn
	goto as
at:
	if A != 0 {
		ab = A
		goto e
	}
	a4 = A
	I = 0
	goto aw
au:
	a3 = z
	goto av
ax:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if a5 == ct {
		goto ay
	}
	K = a5
az:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = K + 12
	ba = *(*int32)(unsafe.Add(a, uint32(I)+24))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ba
	dU = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(K))) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	cC = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cC + 1
	bb = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bc = bb + 40
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bc
	cD = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = base.B2i32(cD == 2)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bd
	aj = bd
	N = bc
	O = ba
	goto u
aA:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	e = 0
	goto a
ay:
	J = b + 208
	ac = b + 216
	ad = b + 212
	a6 = 0
	cu = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	a7 = cu - ae
	if 1073741822 < a7 {
		ah = a6
		goto f
	}
	af = 1
	a8 = a7 << (uint(af) % 32)
	if uint32(a8) <= uint32(af) {
		goto aB
	}
	ag = a8
aC:
	if ae != 0 {
		goto aD
	}
	m.StepsLeft = c - 1
	cw = Fn8209(m, ag)
	a = m.M
	c = m.StepsLeft
	B = cw
aE:
	if B == 0 {
		ah = a6
		goto f
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ac)))
	cy = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = B + (cx - cy)
	a9 = 1
	cz = *(*int32)(unsafe.Add(a, uint32(ad)))
	cA = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = B + (cz-cA)<<(uint(a9)%32)
	*(*int32)(unsafe.Add(a, uint32(J))) = B
	ah = a9
f:
	if ah == 0 {
		goto aA
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ac)))
	K = cB
	goto az
aB:
	ag = af
	goto aC
aD:
	m.StepsLeft = c - 1
	cv = Fn8212(m, ae, ag)
	a = m.M
	c = m.StepsLeft
	B = cv
	goto aE
s:
	be = cE
	goto t
v:
	m.StepsLeft = c - 1
	cG = Fn968(m, b)
	a = m.M
	c = m.StepsLeft
	bf = 1
	cH = m.G1
	if cH == bf {
		s = i
		t = aj
		u = N
		v = O
		w = bf
		goto b
	}
	P = cG
	goto w
x:
	if P != 0 {
		ak = P
		al = N
		am = O
		goto c
	}
	e = 0
	goto a
y:
	bg = 0
	an = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if an == bg {
		e = bg
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(an)))
	p = bh
	k = an
	q = base.B2i32(bh == 13)
	goto z
A:
	bi = cK
	goto B
C:
	if i != 0 {
		bn = i
		D = p
		r = k
		goto I
	}
	if p != 15 {
		bT = p
		aU = k
		goto al
	}
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = k + 40
	cM = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bj = cM + 1
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bj
	ap = bj
	C = ao
	goto D
E:
	m.StepsLeft = c - 1
	cO = Fn968(m, b)
	a = m.M
	c = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		s = ap
		t = C
		u = k
		v = q
		w = 2
		goto b
	}
	aq = cO
	goto F
G:
	if aq == 0 {
		e = C
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cR = base.B2i32(Q == 0)
	if Q == 0 {
		e = C
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(Q)))
	bk = cR
	bl = cS
	bm = Q
	goto H
J:
	R = bn
	goto K
L:
	switch R {
	case 0:
		aT = D
		l = r
		goto d
	default:
		bD = R
		bE = D
		aJ = r
		bF = q
		goto ab
	case 3:
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = r + 40
	cV = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bo = cV + 1
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bo
	as = bo
	g = ar
	goto M
N:
	m.StepsLeft = c - 1
	cX = Fn968(m, b)
	a = m.M
	c = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		s = as
		t = g
		u = r
		v = q
		w = 3
		goto b
	}
	at = cX
	goto O
P:
	if at == 0 {
		e = g
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if au == 0 {
		e = g
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bp
	aw = au
	S = base.B2i32(17 < uint32(bp))
	goto Q
R:
	if S == 0 {
		goto aF
	}
aG:
	br = *(*int32)(unsafe.Add(a, uint32(b)+200))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	ax = base.B2i32(br != c1)
	ay = br
	goto S
aF:
	bq = int32(1) << (uint(av) % 32) & 172032
	if bq != 0 {
		bA = bq
		aH = g
		X = aw
		goto Z
	}
	goto aG
T:
	if ax == 0 {
		goto aH
	}
	W = ay
aI:
	*(*int32)(unsafe.Add(a, uint32(W))) = 21
	bw = W + 4
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bw
	aD = bw
	aE = W
	goto U
aH:
	T = b + 192
	U = b + 200
	az = b + 196
	bs = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(T)))
	bt = c3 - aA
	if 1073741822 < bt {
		V = bs
		goto g
	}
	aB = 1
	bu = bt << (uint(aB) % 32)
	if uint32(bu) <= uint32(aB) {
		goto aJ
	}
	aC = bu
aK:
	if aA != 0 {
		goto aL
	}
	m.StepsLeft = c - 1
	c5 = Fn8209(m, aC)
	a = m.M
	c = m.StepsLeft
	E = c5
aM:
	if E == 0 {
		V = bs
		goto g
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(U)))
	c7 = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U))) = E + (c6 - c7)
	bv = 1
	c8 = *(*int32)(unsafe.Add(a, uint32(az)))
	c9 = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(az))) = E + (c8-c9)<<(uint(bv)%32)
	*(*int32)(unsafe.Add(a, uint32(T))) = E
	V = bv
g:
	da = base.B2i32(V == 0)
	if V == 0 {
		by = da
		aG = g
		bz = U
		goto X
	}
	db = *(*int32)(unsafe.Add(a, uint32(U)))
	W = db
	goto aI
aJ:
	aC = aB
	goto aK
aL:
	m.StepsLeft = c - 1
	c4 = Fn8212(m, aA, aC)
	a = m.M
	c = m.StepsLeft
	E = c4
	goto aM
V:
	bx = 0
	m.StepsLeft = c - 1
	dd = Fn707(m, b, d, bx, bx)
	a = m.M
	c = m.StepsLeft
	de = m.G1
	if de == 1 {
		s = aD
		t = g
		u = aE
		v = S
		w = 4
		goto b
	}
	aF = dd
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	e = aG
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 21
	di = *(*int32)(unsafe.Add(a, uint32(X)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = di
	dV = *(*int64)(unsafe.Add(a, uint32(X)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = dV
	m.StepsLeft = c - 1
	aI = Fn8209(m, 1)
	a = m.M
	c = m.StepsLeft
	if aI != 0 {
		bB = 0
		*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(bB)
		*(*int64)(unsafe.Add(a, uint32(d))) = 6
		bW = *(*int64)(unsafe.Add(a, uint32(f)+16))
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = bW
		bC = *(*int32)(unsafe.Add(a, uint32(f)+24))
		*(*int32)(unsafe.Add(a, uint32(d)+40)) = bC
		*(*int64)(unsafe.Add(a, uint32(d)+44)) = bW
		*(*int32)(unsafe.Add(a, uint32(d)+52)) = bC
		bX = 4294967296
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = bX
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = bX
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = aI
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = bB
		e = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	e = aH
	goto a
ac:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+200))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+196))
	aK = base.B2i32(bG != dk)
	aL = bG
	goto ad
ae:
	if aK == 0 {
		goto aN
	}
	aa = aL
	bL = aJ
aO:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 22
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aa + 4
	aQ = aa
	aR = bL
	goto af
aN:
	Y = b + 192
	Z = b + 200
	F = b + 196
	bH = 0
	dm = *(*int32)(unsafe.Add(a, uint32(F)))
	aM = *(*int32)(unsafe.Add(a, uint32(Y)))
	bI = dm - aM
	if 1073741822 < bI {
		aP = bH
		goto h
	}
	aN = 1
	bJ = bI << (uint(aN) % 32)
	if uint32(bJ) <= uint32(aN) {
		goto aP
	}
	aO = bJ
aQ:
	if aM != 0 {
		goto aR
	}
	m.StepsLeft = c - 1
	do = Fn8209(m, aO)
	a = m.M
	c = m.StepsLeft
	G = do
aS:
	if G == 0 {
		aP = bH
		goto h
	}
	dp = *(*int32)(unsafe.Add(a, uint32(Z)))
	dq = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = G + (dp - dq)
	bK = 1
	dr = *(*int32)(unsafe.Add(a, uint32(F)))
	ds = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(F))) = G + (dr-ds)<<(uint(bK)%32)
	*(*int32)(unsafe.Add(a, uint32(Y))) = G
	aP = bK
h:
	if aP == 0 {
		bN = Z
		bO = F
		goto ai
	}
	dt = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = dt
	bL = F
	goto aO
aP:
	aO = aN
	goto aQ
aR:
	m.StepsLeft = c - 1
	dn = Fn8212(m, aM, aO)
	a = m.M
	c = m.StepsLeft
	G = dn
	goto aS
ag:
	bM = 0
	m.StepsLeft = c - 1
	dv = Fn707(m, b, d, bM, bM)
	a = m.M
	c = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		s = aK
		t = aQ
		u = aR
		v = bF
		w = 5
		goto b
	}
	aS = dv
	goto ah
aj:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	e = 0
	goto a
ak:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+200))
	bP = dA - 4
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bP
	dB = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dB - 12
	dC = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dC
	*(*int32)(unsafe.Add(a, uint32(d))) = 10
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bQ
	x = 0
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = x
	dD = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = dD
	dW = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = dW
	dE = *(*int32)(unsafe.Add(a, uint32(l)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = dE
	dX = *(*int64)(unsafe.Add(a, uint32(l)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bR + 40
	bS = 1
	dF = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dF + bS
	dG = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = base.B2i32(dG == 2)
	e = bS
	goto a
am:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+216))
	aV = dI - 12
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aV
	dJ = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(aU)+24))
	dY = *(*int64)(unsafe.Add(a, uint32(aU)+16))
	dZ = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 16845958
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16943123
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dY
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bU
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bU
	bV = 0
	goto an
ao:
	m.G0 = f + 32
	m.StepsLeft = c
	return e
}
func Fn903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, dJ, dK, dL, dM, dN, q, dO, dP, dQ, dR, dS, dT, dU, dV, dW int32
	var dX, dY, dZ, d0, n, j, s, c, h, T, w, ck, P, cl, x, cm int32
	var cn, d1, d2, d3, d4, d5, d6, d7, v, d8, d9, co, cp, ea, eb, cq int32
	var ae, e, k, U, ec, ed, ee, cr, ef, aE, bi, eg, cs, ct, bj, cu int32
	var eh, cv, cw, cx, o, cy, L, aF, ei, ej, aG, ek, af, el, cz, em int32
	var en, ag, eo, cA, bk, ep, aH, cB, bl, bm, bn, bo, eq, aI, cC, cD int32
	var bp, bq, er, br, cE, aJ, cF, es, aK, et, V, bs, eu, ev, cG, ew int32
	var ah, ex, aL, bt, ai, Q, ey, ez, bu, eA, eB, aM, bv, cH, eC, bw int32
	var cI, bx, cJ, eD, cK, cL, cM, l, cN, N, aN, eE, eF, aO, eG, aj int32
	var eH, eI, eJ, ak, eK, cO, by, eL, aP, cP, bz, bA, bB, bC, eM, W int32
	var cQ, cR, bD, bE, eN, aQ, eO, aR, cS, eP, aS, eQ, X, bF, eR, eS int32
	var eT, al, eU, aT, aU, aV, aW, eV, cT, t, y, z, u, eW, bG, cU int32
	var cV, cW, bH, bI, eX, eY, eZ, cX, d, p, f, g, i, e0, cY, cZ int32
	var Y, R, e1, c0, c1, c2, c3, c4, aX, aY, aZ, Z, aa, e2, c5, e3 int32
	var a0, e4, e5, e6, e7, e8, am, e9, fa, fb, fc, fd, an, a1, ao, c6 int32
	var bJ, fe, ff, fg, fh, fi, fj, fk, a2, fl, fm, bK, ap, fn, c7, fo int32
	var fp, a3, fq, fr, fs, aq, a4, ft, c8, fu, fv, c9, fw, bL, fx, bM int32
	var fy, fz, da, fA, fB, fC, fD, fE, bN, bO, bP, bQ, fF, fG, fH, fI int32
	var fJ, fK, ar, fL, fM, fN, fO, fP, fQ, db, a5, fR, dc, ab, A, fS int32
	var dd, fT, a6, fU, fV, fW, fX, fY, as, fZ, f0, f1, f2, f3, at, a7 int32
	var au, de, bR, f4, f5, f6, f7, f8, f9, ga, a8, gb, gc, bS, av, gd int32
	var df, ge, gf, a9, gg, gh, gi, aw, ba, gj, dg, gk, gl, dh, gm, bT int32
	var gn, bU, gp, gq, di, gr, gs, gt, gu, gv, bV, bW, bX, bY, gw, gx int32
	var gy, gz, gA, gB, ax, gC, gD, gE, gF, gG, gH, gI, dj, bb, ac, S int32
	var gJ, gK, gL, gM, gN, gO, bZ, gP, gQ, gR, bc, b0, b1, gS, gT, gU int32
	var gV, gW, gX, gY, gZ, dk, dl, g0, g1, dm, g2, g3, g4, g5, g6, g7 int32
	var g8, b2, g9, ha, hb, dn, hc, ad, hd, do, dp, bd, dq, dr, ds, dt int32
	var he, du, hf, dv, dw, dx, b3, b4, b5, b6, b7, hg, b8, b9, dy, dz int32
	var dA, dB, ca, hh, dC, hi, dD, hj, cb, hk, hl, hm, hn, ho, ay, hp int32
	var hq, hr, hs, ht, az, be, aA, dE, cc, hu, hv, hw, hx, hy, hz, hA int32
	var bf, hB, hC, cd, aB, hD, dF, hE, hF, bg, hG, hH, hI, aC, bh, hJ int32
	var dG, hK, hL, dH, hM, ce, hN, cf, hO, hP, dI, hQ, hR, hS, hT, hU int32
	var cg, ch, ci, cj, hV, hW, hX, hY, hZ, h0, aD, h1, h2, h3, h4, h5 int32
	var B, C, D, E, F, G, H, I, J, K, h6, h7, h8, h9, ia, ib int32
	var r, ic, id, ie int32
	_, _, _ = fA, gr, hQ
	O = 0
	dJ = m.G1
	if dJ == 2 {
		goto q
	}
	n = l0
	j = l1
	s = l2
	c = l3
	h = l4
	T = l5
	w = l6
	ck = O
	P = O
	cl = O
	x = O
	cm = O
	cn = O
r:
	d1 = m.G1
	if d1 == 2 {
		goto s
	}
	v = O
t:
	d8 = m.G1
	if d8 == 0 {
		goto u
	}
	ae = ck
	e = cl
	k = cm
	U = cn
v:
	ec = m.G1
	if ec == 0 {
		goto w
	}
	cv = T
	cw = ae
	cx = P
	o = x
x:
	cy = cv
	L = cw
	aF = cx
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = m.G1
	if ei == 0 {
		goto z
	}
	aG = cy
A:
	ek = m.G1
	if ek == 0 {
		goto B
	}
	af = aG
C:
	el = m.G1
	cz = 0
	if base.B2i32(el == cz)|base.B2i32(v == cz) != 0 {
		goto D
	}
	ag = aF
E:
	eo = m.G1
	if eo == 0 {
		goto F
	}
	cA = af
	bk = ag
G:
	ep = m.G1
	if ep == 0 {
		goto H
	}
	bm = cA
	bn = L
	bo = bk
I:
	eq = m.G1
	if eq == 0 {
		d = bm
		p = bn
		f = bo
		g = e
		i = o
		goto a
	}
	aI = bm
	cC = bn
	cD = bo
J:
	bp = cC
	bq = cD
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = m.G1
	if er == 0 {
		goto L
	}
	V = bp
	bs = bq
M:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(v == 1) != 0 {
		goto N
	}
	ah = bs
O:
	ex = m.G1
	if ex == 0 {
		goto P
	}
	aL = aI
	bt = V
	ai = ah
	Q = o
Q:
	ey = m.G1
	if ey == 0 {
		goto R
	}
	bu = aL
S:
	eA = m.G1
	if eA == 0 {
		goto T
	}
	cK = bu
	cL = bt
	cM = ai
	l = Q
U:
	cN = cK
	N = cL
	aN = cM
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = m.G1
	if eE == 0 {
		goto W
	}
	aO = cN
X:
	eG = m.G1
	if eG == 0 {
		goto Y
	}
	aj = aO
Z:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(v == 2) != 0 {
		goto aa
	}
	ak = aN
ab:
	eK = m.G1
	if eK == 0 {
		goto ac
	}
	cO = aj
	by = ak
ad:
	eL = m.G1
	if eL == 0 {
		goto ae
	}
	bA = cO
	bB = N
	bC = by
af:
	eM = m.G1
	if eM == 0 {
		t = bA
		y = bB
		z = bC
		u = l
		goto c
	}
	W = bA
	cQ = bB
	cR = bC
ag:
	bD = cQ
	bE = cR
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = m.G1
	if eN == 0 {
		goto ai
	}
	X = bD
	bF = bE
aj:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(v == 3) != 0 {
		goto ak
	}
	al = bF
al:
	eU = m.G1
	if eU == 0 {
		goto am
	}
	aT = W
	aU = X
	aV = al
	aW = l
d:
	eV = m.G1
	if eV != 0 {
		goto an
	}
	cT = 2
ao:
	t = cT
	y = aU
	z = aV
	u = aW
c:
	eW = m.G1
	if eW == 0 {
		goto ap
	}
	bH = y
	bI = z
aq:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(v == 4) != 0 {
		goto ar
	}
	cX = e
as:
	d = t
	p = bH
	f = bI
	g = cX
	i = u
a:
	e0 = m.G1
	if e0 == 0 {
		goto at
	}
	Y = w
	R = p
au:
	e1 = m.G1
	if e1 == 0 {
		goto av
	}
	aZ = h
	Z = g
	aa = k
aw:
	e2 = m.G1
	if aZ != 0 {
		goto ax
	}
	c5 = 1
ay:
	if c5 != 0 {
		goto az
	}
aA:
	fQ = m.G1
	if fQ == 0 {
		goto aB
	}
	a5 = aZ
aC:
	fR = m.G1
	if fR == 0 {
		goto aD
	}
	ab = a5
	A = d
aE:
	fS = m.G1
	if ab != 0 {
		goto aF
	}
	dd = 1
aG:
	if dd != 0 {
		goto aH
	}
aI:
	gH = m.G1
	if gH == 0 {
		goto aJ
	}
	bb = n
	ac = R
	S = f
aK:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(v == 7) != 0 {
		goto aL
	}
	ad = ab
aM:
	hd = m.G1
	if hd == 0 {
		goto aN
	}
	dv = bb
	dw = ad
	dx = A
aO:
	b3 = dv
	b4 = dw
	b5 = dx
	b6 = ac
	b7 = S
j:
	hg = m.G1
	if hg == 0 {
		goto aP
	}
	b8 = b3
	b9 = b4
	dy = b5
	dz = b6
	dA = b7
	dB = Z
	ca = aa
aQ:
	hh = m.G1
	if hh == 0 {
		goto aR
	}
	dD = dy
aS:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(v == 8) != 0 {
		goto aT
	}
e:
	h5 = m.G1
	if h5 == 0 {
		goto aU
	}
aV:
	m.StepsLeft = b
	return
q:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 52
	dN = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(q)))
	dP = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(q)+16))
	dS = *(*int32)(unsafe.Add(a, uint32(q)+20))
	dT = *(*int32)(unsafe.Add(a, uint32(q)+24))
	dU = *(*int32)(unsafe.Add(a, uint32(q)+28))
	dV = *(*int32)(unsafe.Add(a, uint32(q)+32))
	dW = *(*int32)(unsafe.Add(a, uint32(q)+36))
	dX = *(*int32)(unsafe.Add(a, uint32(q)+40))
	dY = *(*int32)(unsafe.Add(a, uint32(q)+44))
	dZ = *(*int32)(unsafe.Add(a, uint32(q)+48))
	d0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	n = dO
	j = d0
	s = dP
	c = dQ
	h = dR
	T = dS
	w = dT
	ck = dU
	P = dV
	cl = dW
	x = dX
	cm = dY
	cn = dZ
	goto r
b:
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = K
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 4
	ib = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(r))) = B
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = I
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = J
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = U
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie + 52
	m.StepsLeft = b
	return
s:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	v = d7
	goto t
u:
	d9 = m.G0
	co = d9 - 16
	m.G0 = co
	cp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ea != 0 {
		goto aW
	}
	cq = 1
aX:
	ae = base.B2i32(h != cp)
	e = cq
	k = cp
	U = co
	goto v
aW:
	eb = *(*int32)(unsafe.Add(a, uint32(j)))
	cq = eb
	goto aX
w:
	if ae != 0 {
		aL = T
		bt = ae
		ai = P
		Q = x
		goto Q
	}
	if T != 0 {
		d = T
		p = ae
		f = P
		g = e
		i = x
		goto a
	}
	ed = base.B2i32(e == 0)
	if e == 0 {
		d = T
		p = ed
		f = P
		g = e
		i = x
		goto a
	}
	ee = *(*int32)(unsafe.Add(a, _consts[13]))
	if h == ee {
		goto aY
	}
	cu = 1
	eh = base.B2i32(c <= 0)
	if c <= 0 {
		d = cu
		p = eh
		f = P
		g = e
		i = x
		goto a
	}
	cv = cu
	cw = s
	cx = c
	o = s + c
	goto x
aY:
	cr = 1
	ef = base.B2i32(c <= 0)
	if c <= 0 {
		d = cr
		p = ef
		f = P
		g = e
		i = x
		goto a
	}
	aE = s
	bi = c
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	if eg < 0 {
		goto a0
	}
	cs = 1
	ct = aE + cs
	bj = bi - cs
	if bj != 0 {
		aE = ct
		bi = bj
		goto aZ
	}
	d = cr
	p = ct
	f = bj
	g = e
	i = x
	goto a
a0:
	d = 2
	p = aE
	f = bi
	g = e
	i = x
	goto a
z:
	ej = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	aG = base.B2i32(0 <= ej)
	goto A
B:
	if aG != 0 {
		cA = aG
		bk = aF
		goto G
	}
	af = 3
	goto C
D:
	m.StepsLeft = b - 1
	em = Fn1960(m, L, o, h)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		B = n
		C = h
		D = af
		E = w
		F = L
		G = aF
		H = e
		I = o
		J = k
		K = 0
		goto b
	}
	ag = em
	goto E
F:
	if ag <= 0 {
		d = af
		p = L
		f = ag
		g = e
		i = o
		goto a
	}
	aI = af
	cC = L
	cD = ag
	goto J
H:
	aH = 1
	cB = L + aH
	bl = bk - aH
	if bl != 0 {
		cy = aH
		L = cB
		aF = bl
		goto y
	}
	bm = aH
	bn = cB
	bo = bl
	goto I
L:
	br = bp + bq
	cE = base.B2i32(uint32(br) < uint32(o))
	if cE == 0 {
		goto a1
	}
	aJ = br
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = int32(*(*int8)(unsafe.Add(a, uint32(aJ))))
	es = base.B2i32(cF < 0)
	if cF < 0 {
		goto a3
	}
	aK = aJ + 1
	et = base.B2i32(o != aK)
	if o != aK {
		aJ = aK
		goto a2
	}
	d = 2
	p = aK
	f = et
	g = e
	i = o
	goto a
a1:
	d = 2
	p = br
	f = cE
	g = e
	i = o
	goto a
a3:
	V = aJ
	bs = es
	goto M
N:
	m.StepsLeft = b - 1
	ev = Fn1960(m, V, o, h)
	a = m.M
	b = m.StepsLeft
	cG = 1
	ew = m.G1
	if ew == cG {
		B = n
		C = h
		D = aI
		E = w
		F = V
		G = bs
		H = e
		I = o
		J = k
		K = cG
		goto b
	}
	ah = ev
	goto O
P:
	if ah <= 0 {
		d = aI
		p = V
		f = ah
		g = e
		i = o
		goto a
	}
	bp = V
	bq = ah
	goto K
R:
	if aL != 0 {
		t = aL
		y = bt
		z = ai
		u = Q
		goto c
	}
	ez = *(*int32)(unsafe.Add(a, _consts[13]))
	bu = base.B2i32(h != ez)
	goto S
T:
	if bu == 0 {
		goto a4
	}
	cJ = 1
	eD = base.B2i32(c <= 0)
	if c <= 0 {
		t = cJ
		y = eD
		z = ai
		u = Q
		goto c
	}
	cK = cJ
	cL = s
	cM = c
	l = s + c
	goto U
a4:
	eB = base.B2i32(c <= 0)
	if c <= 0 {
		t = 1
		y = eB
		z = ai
		u = Q
		goto c
	}
	aM = s
	bv = c
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = int32(*(*int8)(unsafe.Add(a, uint32(aM))))
	eC = base.B2i32(cH < 0)
	if cH < 0 {
		aT = eC
		aU = aM
		aV = bv
		aW = Q
		goto d
	}
	bw = 1
	cI = aM + bw
	bx = bv - bw
	if bx != 0 {
		aM = cI
		bv = bx
		goto a5
	}
	t = bw
	y = cI
	z = bx
	u = Q
	goto c
W:
	eF = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	aO = base.B2i32(0 <= eF)
	goto X
Y:
	if aO != 0 {
		cO = aO
		by = aN
		goto ad
	}
	aj = 3
	goto Z
aa:
	m.StepsLeft = b - 1
	eI = Fn1960(m, N, l, h)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		B = n
		C = h
		D = aj
		E = w
		F = N
		G = aN
		H = e
		I = l
		J = k
		K = 2
		goto b
	}
	ak = eI
	goto ab
ac:
	if ak <= 0 {
		t = aj
		y = N
		z = ak
		u = l
		goto c
	}
	W = aj
	cQ = N
	cR = ak
	goto ag
ae:
	aP = 1
	cP = N + aP
	bz = by - aP
	if bz != 0 {
		cN = aP
		N = cP
		aN = bz
		goto V
	}
	bA = aP
	bB = cP
	bC = bz
	goto af
ai:
	aQ = bD + bE
	eO = base.B2i32(uint32(l) <= uint32(aQ))
	if uint32(l) <= uint32(aQ) {
		aT = W
		aU = aQ
		aV = eO
		aW = l
		goto d
	}
	aR = aQ
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = int32(*(*int8)(unsafe.Add(a, uint32(aR))))
	eP = base.B2i32(cS < 0)
	if cS < 0 {
		goto a7
	}
	aS = aR + 1
	eQ = base.B2i32(l != aS)
	if l != aS {
		aR = aS
		goto a6
	}
	aT = W
	aU = aS
	aV = eQ
	aW = l
	goto d
a7:
	X = aR
	bF = eP
	goto aj
ak:
	m.StepsLeft = b - 1
	eS = Fn1960(m, X, l, h)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		B = n
		C = h
		D = W
		E = w
		F = X
		G = bF
		H = e
		I = l
		J = k
		K = 3
		goto b
	}
	al = eS
	goto al
am:
	if al <= 0 {
		t = W
		y = X
		z = al
		u = l
		goto c
	}
	bD = X
	bE = al
	goto ah
an:
	cT = aT
	goto ao
ap:
	if e != 0 {
		d = t
		p = y
		f = z
		g = e
		i = u
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, _consts[13]))
	cU = base.B2i32(t != 1)
	if t != 1 {
		cW = bG
		goto k
	}
	cV = base.B2i32(bG == k)
	if bG == k {
		cW = cV
		goto k
	}
	d = 1
	p = cV
	f = cU
	g = 0
	i = u
	goto a
k:
	bH = cW
	bI = cU
	goto aq
ar:
	m.StepsLeft = b - 1
	eY = Fn902(m, j)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		B = n
		C = h
		D = t
		E = w
		F = bH
		G = bI
		H = e
		I = u
		J = k
		K = 4
		goto b
	}
	cX = eY
	goto as
at:
	cY = 0
	cZ = base.B2i32(w == cY)
	if cZ == cY {
		goto a8
	}
a9:
	Y = base.B2i32(d == 1)
	R = cZ
	goto au
a8:
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	goto a9
av:
	if Y != 0 {
		goto l
	}
	if h == k {
		goto l
	}
	if g != 1 {
		b8 = n
		b9 = h
		dy = d
		dz = R
		dA = f
		dB = g
		ca = k
		goto aQ
	}
l:
	switch g {
	case 0:
		aX = g
		aY = k
		goto f
	case 1:
		goto ba
	case 2:
		goto bb
	default:
	}
	c3 = 0
	if c <= c3 {
		goto bc
	}
	c4 = c3
bd:
	aX = c4
	aY = k
f:
	aZ = base.B2i32(0 <= c)
	Z = aX
	aa = aY
	goto aw
bb:
	c1 = 2
	if uint32(d-1) < uint32(c1) {
		goto be
	}
	c2 = d
bf:
	aX = c2
	aY = k
	goto f
ba:
	if d == 1 {
		goto bg
	}
	c0 = h
bh:
	aX = d
	aY = c0
	goto f
bg:
	c0 = k
	goto bh
be:
	c2 = c1
	goto bf
bc:
	c4 = g
	goto bd
ax:
	c5 = e2
	goto ay
az:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(v == 5) != 0 {
		goto bi
	}
bj:
	fP = m.G1
	if fP == 0 {
		goto e
	}
	goto aA
bi:
	a0 = 0
	e4 = m.G1
	if e4 == 2 {
		goto bk
	}
	an = n
	a1 = 16936238
	ao = a0
	c6 = a0
	bJ = a0
bl:
	fe = m.G1
	if fe == 2 {
		goto bm
	}
	a2 = a0
bn:
	fl = m.G1
	if fl == 0 {
		goto bo
	}
	ap = c6
bp:
	fn = m.G1
	c7 = 0
	if base.B2i32(fn == c7)|base.B2i32(a2 == c7) != 0 {
		goto bq
	}
	a3 = a1
br:
	fq = m.G1
	if fq == 0 {
		goto bs
	}
	aq = ao
	a4 = bJ
bt:
	ft = m.G1
	if aq != 0 {
		goto bu
	}
	c8 = 1
bv:
	if c8 != 0 {
		goto bw
	}
	bM = aq
bx:
	fy = m.G1
	if fy == 0 {
		goto by
	}
bz:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(a2 == 2) != 0 {
		goto bA
	}
bB:
	fC = m.G1
	if fC == 0 {
		goto bC
	}
m:
	fO = m.G1
	if fO == 1 {
		B = n
		C = aZ
		D = d
		E = Y
		F = R
		G = f
		H = Z
		I = i
		J = aa
		K = 5
		goto b
	}
	goto bj
bk:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 20
	e8 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(am)))
	fa = *(*int32)(unsafe.Add(a, uint32(am)+8))
	fb = *(*int32)(unsafe.Add(a, uint32(am)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(am)+16))
	fd = *(*int32)(unsafe.Add(a, uint32(am)+4))
	an = e9
	a1 = fd
	ao = fa
	c6 = fb
	bJ = fc
	goto bl
g:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = bQ
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = an
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = bP
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 20
	goto m
bm:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 4
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	a2 = fk
	goto bn
bo:
	fm = m.G0
	bK = fm - 16
	m.G0 = bK
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = ao
	ap = bK
	goto bp
bq:
	m.StepsLeft = b - 1
	fo = Fn5802(m, a1, ao)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		bN = a1
		bO = ao
		bP = bJ
		bQ = 0
		goto g
	}
	a3 = fo
	goto br
bs:
	fr = *(*int32)(unsafe.Add(a, uint32(an)+256))
	fs = *(*int32)(unsafe.Add(a, _consts[24]))
	aq = fs
	a4 = fr
	goto bt
bu:
	c8 = ft
	goto bv
bw:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(a2 == 1) != 0 {
		goto bD
	}
	bL = aq
bE:
	fx = m.G1
	if fx == 0 {
		goto bF
	}
bG:
	bM = bL
	goto bx
bD:
	m.StepsLeft = b - 1
	fv = Fn6292(m, 16814462, 13)
	a = m.M
	b = m.StepsLeft
	c9 = 1
	fw = m.G1
	if fw == c9 {
		bN = a3
		bO = aq
		bP = a4
		bQ = c9
		goto g
	}
	bL = fv
	goto bE
bF:
	*(*int32)(unsafe.Add(a, _consts[24])) = bL
	goto bG
by:
	*(*int32)(unsafe.Add(a, uint32(ap))) = a3
	goto bz
bA:
	da = 1
	m.StepsLeft = b - 1
	fA = Fn6978(m, a4, bM, da, ap)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == da {
		bN = a3
		bO = bM
		bP = a4
		bQ = 2
		goto g
	}
	goto bB
bC:
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(an)+240)))
	fE = fD | 4096
	*(*uint16)(unsafe.Add(a, uint32(an)+240)) = uint16(fE)
	m.G0 = ap + 16
	goto m
aB:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = db
	a5 = base.B2i32(c == db)
	goto aC
aD:
	if a5 != 0 {
		b3 = n
		b4 = a5
		b5 = d
		b6 = R
		b7 = f
		goto j
	}
	dc = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ab = base.B2i32(dc <= c^2147483647)
	A = dc
	goto aE
aF:
	dd = fS
	goto aG
aH:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(v == 6) != 0 {
		goto bH
	}
bI:
	gG = m.G1
	if gG == 0 {
		b3 = n
		b4 = ab
		b5 = A
		b6 = R
		b7 = f
		goto j
	}
	goto aI
bH:
	a6 = 0
	fU = m.G1
	if fU == 2 {
		goto bJ
	}
	at = n
	a7 = 16847398
	au = a6
	de = a6
	bR = a6
bK:
	f4 = m.G1
	if f4 == 2 {
		goto bL
	}
	a8 = a6
bM:
	gb = m.G1
	if gb == 0 {
		goto bN
	}
	av = de
bO:
	gd = m.G1
	df = 0
	if base.B2i32(gd == df)|base.B2i32(a8 == df) != 0 {
		goto bP
	}
	a9 = a7
bQ:
	gg = m.G1
	if gg == 0 {
		goto bR
	}
	aw = au
	ba = bR
bS:
	gj = m.G1
	if aw != 0 {
		goto bT
	}
	dg = 1
bU:
	if dg != 0 {
		goto bV
	}
	bU = aw
bW:
	gp = m.G1
	if gp == 0 {
		goto bX
	}
bY:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(a8 == 2) != 0 {
		goto bZ
	}
b0:
	gt = m.G1
	if gt == 0 {
		goto b1
	}
n:
	gF = m.G1
	if gF == 1 {
		B = n
		C = ab
		D = A
		E = Y
		F = R
		G = f
		H = Z
		I = i
		J = aa
		K = 6
		goto b
	}
	goto bI
bJ:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 20
	fY = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(fY)))
	fZ = *(*int32)(unsafe.Add(a, uint32(as)))
	f0 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(as)+16))
	f3 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	at = fZ
	a7 = f3
	au = f0
	de = f1
	bR = f2
	goto bK
h:
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = bY
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 4
	gB = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = at
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = bX
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 20
	goto n
bL:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	a8 = ga
	goto bM
bN:
	gc = m.G0
	bS = gc - 16
	m.G0 = bS
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = au
	av = bS
	goto bO
bP:
	m.StepsLeft = b - 1
	ge = Fn5802(m, a7, au)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		bV = a7
		bW = au
		bX = bR
		bY = 0
		goto h
	}
	a9 = ge
	goto bQ
bR:
	gh = *(*int32)(unsafe.Add(a, uint32(at)+256))
	gi = *(*int32)(unsafe.Add(a, _consts[24]))
	aw = gi
	ba = gh
	goto bS
bT:
	dg = gj
	goto bU
bV:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(a8 == 1) != 0 {
		goto b2
	}
	bT = aw
b3:
	gn = m.G1
	if gn == 0 {
		goto b4
	}
b5:
	bU = bT
	goto bW
b2:
	m.StepsLeft = b - 1
	gl = Fn6292(m, 16814462, 13)
	a = m.M
	b = m.StepsLeft
	dh = 1
	gm = m.G1
	if gm == dh {
		bV = a9
		bW = aw
		bX = ba
		bY = dh
		goto h
	}
	bT = gl
	goto b3
b4:
	*(*int32)(unsafe.Add(a, _consts[24])) = bT
	goto b5
bX:
	*(*int32)(unsafe.Add(a, uint32(av))) = a9
	goto bY
bZ:
	di = 1
	m.StepsLeft = b - 1
	gr = Fn6978(m, ba, bU, di, av)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == di {
		bV = a9
		bW = bU
		bX = ba
		bY = 2
		goto h
	}
	goto b0
b1:
	gu = int32(*(*uint16)(unsafe.Add(a, uint32(at)+240)))
	gv = gu | 4096
	*(*uint16)(unsafe.Add(a, uint32(at)+240)) = uint16(gv)
	m.G0 = av + 16
	goto n
aJ:
	gI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dj = c + A
	bb = dj + 1
	ac = dj
	S = gI
	goto aK
aL:
	gK = m.G1
	if gK == 2 {
		goto b6
	}
	bc = S
	b0 = bb
	b1 = 1
b7:
	gS = m.G1
	gT = m.G1
	if gT == 2 {
		goto b8
	}
	dk = 0
b9:
	if base.B2i32(gS == 0)|base.B2i32(dk == 0) != 0 {
		goto ca
	}
	dm = bc
cb:
	g2 = m.G1
	if g2 == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hc = m.G1
	if hc == 1 {
		B = bb
		C = ab
		D = A
		E = Y
		F = ac
		G = S
		H = Z
		I = i
		J = aa
		K = 7
		goto b
	}
	ad = dn
	goto aM
b6:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 12
	gO = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(bZ)))
	gQ = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	bc = gP
	b0 = gQ
	b1 = gR
	goto b7
cd:
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = dl
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 4
	g8 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = bc
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = b1
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 12
	dn = 0
	goto o
b8:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	dk = gZ
	goto b9
ca:
	dl = 0
	m.StepsLeft = b - 1
	g0 = Fn2965(m, bc, b0, b1, dl)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		goto cd
	}
	dm = g0
	goto cb
cc:
	dn = dm
	goto o
aN:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ad
	if c != 0 {
		goto ce
	}
	ds = ad
	dt = A
cf:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ac
	he = *(*int32)(unsafe.Add(a, uint32(j)+12))
	du = ac + he
	hf = 0
	*(*uint8)(unsafe.Add(a, uint32(du))) = uint8(hf)
	dv = du
	dw = ds
	dx = dt
	goto aO
ce:
	do = -1
	if uint32(A+S) < uint32(s) {
		goto cg
	}
	dp = s - S
ch:
	if uint32(s) < uint32(S) {
		goto ci
	}
	bd = dp
cj:
	dq = bd + ad
	if bd == -1 {
		goto ck
	}
	dr = dq
cl:
	base.MemoryCopy(m, ad+A, dr, c)
	ds = dq
	dt = bd
	goto cf
cg:
	dp = do
	goto ch
ci:
	bd = do
	goto cj
ck:
	dr = s
	goto cl
aP:
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aa
	goto e
aR:
	dC = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = hi
	*(*int32)(unsafe.Add(a, uint32(U))) = dC
	dD = dC
	goto aS
aT:
	cb = 0
	hk = m.G1
	if hk == 2 {
		goto cm
	}
	az = b8
	be = 16807212
	aA = U
	dE = cb
	cc = cb
cn:
	hu = m.G1
	if hu == 2 {
		goto co
	}
	bf = cb
cp:
	hB = m.G1
	if hB == 0 {
		goto cq
	}
	aB = dE
cr:
	hD = m.G1
	dF = 0
	if base.B2i32(hD == dF)|base.B2i32(bf == dF) != 0 {
		goto cs
	}
	bg = be
ct:
	hG = m.G1
	if hG == 0 {
		goto cu
	}
	aC = aA
	bh = cc
cv:
	hJ = m.G1
	if aC != 0 {
		goto cw
	}
	dG = 1
cx:
	if dG != 0 {
		goto cy
	}
	cf = aC
cz:
	hO = m.G1
	if hO == 0 {
		goto cA
	}
cB:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(bf == 2) != 0 {
		goto cC
	}
cD:
	hS = m.G1
	if hS == 0 {
		goto cE
	}
p:
	h4 = m.G1
	if h4 == 1 {
		B = b8
		C = b9
		D = dD
		E = Y
		F = dz
		G = dA
		H = dB
		I = i
		J = ca
		K = 8
		goto b
	}
	goto e
cm:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 20
	ho = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = *(*int32)(unsafe.Add(a, uint32(ay)))
	hq = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	hr = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	hs = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	ht = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	az = hp
	be = ht
	aA = hq
	dE = hr
	cc = hs
	goto cn
i:
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = cj
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 4
	h0 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = az
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = ch
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = ci
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 20
	goto p
co:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 4
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	bf = hA
	goto cp
cq:
	hC = m.G0
	cd = hC - 16
	m.G0 = cd
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = aA
	aB = cd
	goto cr
cs:
	m.StepsLeft = b - 1
	hE = Fn5802(m, be, aA)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		cg = be
		ch = aA
		ci = cc
		cj = 0
		goto i
	}
	bg = hE
	goto ct
cu:
	hH = *(*int32)(unsafe.Add(a, uint32(az)+256))
	hI = *(*int32)(unsafe.Add(a, _consts[24]))
	aC = hI
	bh = hH
	goto cv
cw:
	dG = hJ
	goto cx
cy:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(bf == 1) != 0 {
		goto cF
	}
	ce = aC
cG:
	hN = m.G1
	if hN == 0 {
		goto cH
	}
cI:
	cf = ce
	goto cz
cF:
	m.StepsLeft = b - 1
	hL = Fn6292(m, 16814462, 13)
	a = m.M
	b = m.StepsLeft
	dH = 1
	hM = m.G1
	if hM == dH {
		cg = bg
		ch = aC
		ci = bh
		cj = dH
		goto i
	}
	ce = hL
	goto cG
cH:
	*(*int32)(unsafe.Add(a, _consts[24])) = ce
	goto cI
cA:
	*(*int32)(unsafe.Add(a, uint32(aB))) = bg
	goto cB
cC:
	dI = 1
	m.StepsLeft = b - 1
	hQ = Fn6978(m, bh, cf, dI, aB)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == dI {
		cg = bg
		ch = cf
		ci = bh
		cj = 2
		goto i
	}
	goto cD
cE:
	hT = int32(*(*uint16)(unsafe.Add(a, uint32(az)+240)))
	hU = hT | 4096
	*(*uint16)(unsafe.Add(a, uint32(az)+240)) = uint16(hU)
	m.G0 = aB + 16
	goto p
aU:
	m.G0 = U + 16
	goto aV
}
func Fn1048(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, eG, eH, eI, eJ, eK, x, eL, eM, eN, eO, eP, eQ, eR, eS, E int32
	var F, o, cM, cN, bs, cO, t, eT, eU, eV, eW, eX, eY, eZ, e, e0 int32
	var e1, cP, cQ, at, au, r, e2, cR, e3, bt, bu, cS, e4, cT, T, av int32
	var G, bv, d, e5, e6, cU, e7, e8, cV, p, e9, cW, aw, bw, fa, fb int32
	var fc, cX, fd, cY, c, fe, cZ, bx, H, ff, ax, fg, by, fh, fi, fj int32
	var fk, fl, c0, fm, fn, ay, c1, fo, fp, fq, fr, fs, ft, fu, c2, fv int32
	var c3, I, c4, fw, fx, fy, c5, fz, fA, bz, fB, c6, fC, fD, fE, fF int32
	var fG, fH, fI, c7, fJ, fK, fL, c8, fM, c9, fN, fO, az, fP, fQ, fR int32
	var fS, U, fT, aA, fU, fV, fW, fX, fY, aB, fZ, f0, f1, f2, y, V int32
	var af, da, f3, f4, f5, f6, f7, f8, f9, bA, ga, W, gb, gc, db, dc int32
	var dd, aC, aD, gd, bB, de, ge, df, gf, gg, gh, dg, gi, dh, aE, aF int32
	var gj, gk, bC, gl, di, gm, gn, dj, dk, dl, dm, gp, gq, gr, gs, gt int32
	var gu, aG, gv, gw, gx, dn, gy, X, gz, bD, aH, gA, gB, do, dp, dq int32
	var u, bE, aI, gC, aJ, gD, gE, gF, gG, gH, aK, gI, gJ, gK, gL, z int32
	var Y, ag, dr, gM, gN, gO, gP, gQ, gR, gS, bF, gT, Z, gU, gV, ds int32
	var dt, du, aL, aM, gW, bG, dv, gX, dw, gY, gZ, g0, dx, g1, dy, aN int32
	var aO, g2, g3, bH, g4, dz, g5, g6, dA, dB, dC, dD, g7, g8, g9, ha int32
	var hb, hc, aP, hd, he, hf, dE, hg, q, hh, dF, aQ, hi, hj, dG, aa int32
	var s, hk, ab, hl, dH, hm, bI, hn, ho, hp, hq, hr, bJ, hs, ht, hu int32
	var aR, bK, dI, hv, hw, hx, hy, hz, hA, hB, dJ, hC, hD, bL, hE, dK int32
	var dL, hF, hG, dM, hH, hI, hJ, hK, hL, hM, hN, bM, hO, hP, hQ, dN int32
	var hR, bN, hS, ah, hT, hU, hV, bO, hW, ac, A, hX, bP, bQ, bR, aS int32
	var hY, dO, hZ, bS, h0, bT, h1, ai, J, K, L, ad, h2, dP, h3, aT int32
	var h4, h5, h6, h7, h8, aU, h9, ia, ib, ic, aV, bU, bV, dQ, id, ie int32
	var ig, ih, ii, ij, ik, dR, il, im, in, bW, bX, io, dS, ip, iq, dT int32
	var ir, is, it, iu, iv, iw, ix, aW, iy, iz, iA, dU, iB, bY, iC, aX int32
	var iD, iE, iF, bZ, iG, v, aj, B, ak, dV, iH, b0, dW, aY, w, iI int32
	var iJ, iK, dX, iL, iM, aZ, iN, iO, iP, iQ, iR, iS, dY, iT, iU, al int32
	var am, iV, iW, iX, iY, iZ, i0, i1, b1, i2, dZ, i3, d0, d1, i4, i5 int32
	var d2, i6, b2, i7, i8, b3, i9, ja, d3, jb, jc, d4, d5, d6, jd, je int32
	var jf, jg, jh, ji, d7, jj, jk, jl, jm, jn, d8, jo, jp, an, d9, ea int32
	var jq, eb, a0, jr, ao, ec, ed, ee, C, N, O, P, Q, R, js, ap int32
	var a1, a2, a3, a4, a5, a6, jt, ju, jv, b4, b5, b6, b7, b8, b9, ca int32
	var jw, jx, a7, jy, jz, jA, ef, cb, cc, cd, ce, cf, cg, jB, jC, a8 int32
	var jD, jE, jF, eg, ch, ci, cj, ck, cl, cm, jG, jH, a9, jI, jJ, jK int32
	var eh, cn, co, cp, cq, cr, cs, jL, jM, ba, jN, jO, jP, ct, bb, bc int32
	var bd, be, bf, bg, jQ, jR, bh, jS, jT, jU, ei, bi, bj, bk, bl, aq int32
	var bm, jV, bn, jW, bo, jX, jY, jZ, j0, j1, ar, j2, j3, j4, j5, j6 int32
	var cu, bp, ej, cv, ek, j7, j8, j9, ka, kb, kc, kd, cw, ke, el, cx int32
	var cy, cz, kf, em, kg, kh, ae, ki, en, kj, kk, eo, cA, kl, ep, km int32
	var kn, eq, er, es, ko, kp, kq, kr, ks, kt, as, ku, kv, kw, et, kx int32
	var bq, ky, kz, kA, kB, kC, kD, eu, kE, kF, br, cB, kG, kH, kI, kJ int32
	var kK, kL, kM, cC, kN, ev, kO, kP, cD, kQ, ew, kR, kS, ex, ey, kT int32
	var kU, kV, kW, kX, kY, ez, kZ, k0, k1, k2, k3, cE, cF, cG, cH, cI int32
	var cJ, cK, k4, eA, k5, k6, k7, k8, k9, la, lb, eB, lc, ld, le, lf int32
	var lg, lh, li, eC, lj, lk, cL, ll, eD, eE, lm, ln, lo, lp, lq, lr int32
	var ls, eF, lt, lu, lv, lw, lx, ly, lz, f, g, h, i, j, k, l int32
	var n, lA, lB, lC, lD, lE, lF, D, lG, lH, lI int32
	_ = ja
	S = 0
	eG = m.G1
	if eG == 2 {
		goto u
	}
	E = l0
	F = l1
	o = l2
	cM = S
	cN = S
	bs = S
	cO = S
	t = S
v:
	eT = m.G1
	if eT == 2 {
		goto w
	}
	e = S
x:
	e0 = m.G1
	if e0 == 0 {
		goto y
	}
	at = cM
	au = cN
	r = cO
z:
	e2 = m.G1
	if e2 == 0 {
		goto A
	}
	T = E
	av = F
	G = at
	bv = au
	d = bs
B:
	e5 = m.G1
	if e5|av == 0 {
		p = T >> 1
		goto C
	}
	e6 = m.G1
	cU = 0
	if base.B2i32(e6 == cU)|base.B2i32(e == cU) != 0 {
		goto D
	}
	cV = av
E:
	p = cV
C:
	e9 = m.G1
	if e9 == 0 {
		goto F
	}
	aw = T
	bw = bv
G:
	fa = m.G1
	if fa|aw != 0 {
		goto H
	}
	c = d >> 1
I:
	fe = m.G1
	if fe == 0 {
		goto J
	}
	bx = aw
	H = G
K:
	ff = m.G1
	if ff == 0 {
		goto L
	}
	ax = bx
M:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(e == 2) != 0 {
		goto N
	}
	c9 = ax
O:
	fN = m.G1
	if fN == 0 {
		goto P
	}
	az = c9
Q:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(e == 3) != 0 {
		goto R
	}
S:
	fR = m.G1
	if fR == 0 {
		goto T
	}
	U = az
U:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(e == 4) != 0 {
		goto V
	}
	X = H
W:
	gz = m.G1
	if gz == 0 {
		goto X
	}
	do = U
	dp = X
	dq = t
Y:
	u = do
	bE = dp
	aI = dq
Z:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(e == 5) != 0 {
		goto aa
	}
	q = bE
ab:
	hh = m.G1
	if hh == 0 {
		goto ac
	}
	aa = o
	s = aI
ad:
	hk = m.G1
	if hk == 0 {
		goto ae
	}
	ab = p
af:
	hl = m.G1
	if ab != 0 {
		goto ag
	}
	dH = 1
ah:
	if dH != 0 {
		goto ai
	}
	ah = u
aj:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(e == 7) != 0 {
		goto ak
	}
	bO = ab
al:
	hW = m.G1
	if hW == 0 {
		C = ah
		N = bO
		O = aa
		P = q
		Q = d
		R = s
		goto b
	}
	ac = ah
	A = bO
am:
	hX = m.G1
	if hX == 0 {
		goto an
	}
	bR = aa
	aS = d
ao:
	hY = m.G1
	if hY == 0 {
		goto ap
	}
	ai = ac
	J = A
	K = bR
	L = q
	ad = aS
aq:
	h2 = m.G1
	if J != 0 {
		goto ar
	}
	dP = 1
as:
	if dP != 0 {
		goto at
	}
	aX = ai
au:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(e == 9) != 0 {
		goto av
	}
	bZ = aX
aw:
	iG = m.G1
	if iG == 0 {
		C = bZ
		N = J
		O = K
		P = L
		Q = ad
		R = s
		goto b
	}
	v = bZ
	aj = J
	B = K
	ak = L
	dV = ad
ax:
	iH = m.G1
	if iH == 0 {
		goto ay
	}
	aY = dV
	w = s
az:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(e == 10) != 0 {
		goto aA
	}
	dX = aj
aB:
	iL = m.G1
	if iL == 0 {
		goto aC
	}
	aZ = dX
aD:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(e == 11) != 0 {
		goto aE
	}
aF:
	jn = m.G1
	if jn == 0 {
		goto aG
	}
	ec = aZ
	ed = ak
	ee = aY
aH:
	C = v
	N = ec
	O = B
	P = ed
	Q = ee
	R = w
b:
	js = m.G1
	if js == 0 {
		goto aI
	}
	ap = C
	a1 = N
	a2 = O
	a3 = P
	a4 = c
	a5 = Q
	a6 = R
f:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(e == 12) != 0 {
		goto aJ
	}
aK:
	jv = m.G1
	if jv == 0 {
		goto aL
	}
	b4 = ap
	b5 = a1
	b6 = a2
	b7 = a3
	b8 = a4
	b9 = a5
	ca = a6
aM:
	jw = m.G1
	if jw == 0 {
		goto aN
	}
	a7 = b4
aO:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(e == 13) != 0 {
		goto aP
	}
aQ:
	jA = m.G1
	if jA == 0 {
		goto aR
	}
	ef = a7
	cb = b5
	cc = b6
	cd = b7
	ce = b8
	cf = b9
	cg = ca
aS:
	jB = m.G1
	if jB == 0 {
		goto aT
	}
	a8 = ef
aU:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(e == 14) != 0 {
		goto aV
	}
aW:
	jF = m.G1
	if jF == 0 {
		goto aX
	}
	eg = a8
	ch = cb
	ci = cc
	cj = cd
	ck = ce
	cl = cf
	cm = cg
aY:
	jG = m.G1
	if jG == 0 {
		goto aZ
	}
	a9 = eg
a0:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(e == 15) != 0 {
		goto a1
	}
a2:
	jK = m.G1
	if jK == 0 {
		goto a3
	}
	eh = a9
	cn = ch
	co = ci
	cp = cj
	cq = ck
	cr = cl
	cs = cm
a4:
	jL = m.G1
	if jL == 0 {
		goto a5
	}
	ba = eh
a6:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(e == 16) != 0 {
		goto a7
	}
a8:
	jP = m.G1
	if jP == 0 {
		goto a9
	}
	ct = ba
	bb = cn
	bc = co
	bd = cp
	be = cq
	bf = cr
	bg = cs
g:
	jQ = m.G1
	if jQ == 0 {
		goto ba
	}
	bh = ct
bb:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(e == 17) != 0 {
		goto bc
	}
bd:
	jU = m.G1
	if jU == 0 {
		goto be
	}
	ei = bh
	bi = bb
	bj = bc
	bk = bd
	bl = be
	aq = bf
	bm = bg
bf:
	jV = m.G1
	if jV == 0 {
		goto bg
	}
	bn = ei
bh:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(e == 18) != 0 {
		goto bi
	}
	bq = bn
bj:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(e == 19) != 0 {
		goto bk
	}
bl:
	k3 = m.G1
	if k3 == 0 {
		goto bm
	}
	cE = bq
	cF = bi
	cG = bj
	cH = bk
	cI = bl
	cJ = aq
	cK = bm
h:
	k4 = m.G1
	if base.B2i32(k4 == 0)|base.B2i32(e == 20) != 0 {
		goto bn
	}
bo:
	lz = m.G1
	if lz == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 32
	eK = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(x)))
	eM = *(*int32)(unsafe.Add(a, uint32(x)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(x)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(x)+16))
	eP = *(*int32)(unsafe.Add(a, uint32(x)+20))
	eQ = *(*int32)(unsafe.Add(a, uint32(x)+24))
	eR = *(*int32)(unsafe.Add(a, uint32(x)+28))
	eS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	E = eL
	F = eS
	o = eM
	cM = eN
	cN = eO
	bs = eP
	cO = eQ
	t = eR
	goto v
a:
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = n
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE + 4
	lF = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(D))) = f
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = l
	lG = m.G2
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = lI + 32
	m.StepsLeft = b
	return 0
w:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e = eZ
	goto x
y:
	e1 = m.G0
	cP = e1 - 32
	m.G0 = cP
	cQ = 2
	at = cQ
	au = base.B2i32(E < cQ)
	r = cP
	goto z
A:
	if au != 0 {
		ap = E
		a1 = F
		a2 = o
		a3 = at
		a4 = au
		a5 = bs
		a6 = t
		goto f
	}
	cR = base.B2i32(E == 2)
	if cR == 0 {
		goto bq
	}
	bt = at
	bu = 1
br:
	cS = base.B2i32(bu == 0)
	if bu == 0 {
		ap = E
		a1 = F
		a2 = o
		a3 = bt
		a4 = cS
		a5 = cR
		a6 = t
		goto f
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(F)))
	T = cT
	av = base.B2i32(cT&1 == 0)
	G = bt
	bv = cS
	d = e4
	goto B
bq:
	e3 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bt = e3
	bu = base.B2i32(E == 3)
	goto br
D:
	m.StepsLeft = b - 1
	e7 = Fn4254(m, T)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		f = T
		g = av
		h = o
		i = G
		j = bv
		k = d
		l = t
		n = 0
		goto a
	}
	cV = e7
	goto E
F:
	cW = base.B2i32(p < 0)
	if p < 0 {
		b4 = T
		b5 = p
		b6 = o
		b7 = G
		b8 = cW
		b9 = d
		ca = t
		goto aM
	}
	aw = base.B2i32(d&1 == 0)
	bw = cW
	goto G
H:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(e == 1) != 0 {
		goto bs
	}
	cY = bw
bt:
	c = cY
	goto I
bs:
	m.StepsLeft = b - 1
	fc = Fn4254(m, d)
	a = m.M
	b = m.StepsLeft
	cX = 1
	fd = m.G1
	if fd == cX {
		f = aw
		g = p
		h = o
		i = G
		j = bw
		k = d
		l = t
		n = cX
		goto a
	}
	cY = fc
	goto bt
J:
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = G
	cZ = 2
	bx = cZ
	H = base.B2i32(G == cZ)
	goto K
L:
	if H != 0 {
		u = bx
		bE = H
		aI = t
		goto Z
	}
	ax = r + 28
	goto M
N:
	by = 0
	fh = m.G1
	if fh == 2 {
		goto bu
	}
	ay = ax
	c1 = by
bv:
	fo = m.G1
	if fo == 2 {
		goto bw
	}
	c2 = by
bx:
	fv = m.G1
	if fv == 0 {
		goto by
	}
	I = c1
	c4 = by
bz:
	fw = m.G1
	if fw == 0 {
		goto bA
	}
bB:
	fy = m.G1
	c5 = 0
	if base.B2i32(fy == c5)|base.B2i32(c2 == c5) != 0 {
		goto bC
	}
	bz = I
bD:
	fB = m.G1
	if fB == 0 {
		goto bE
	}
bF:
	c6 = bz
bG:
	fC = m.G1
	if fC == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fM = m.G1
	if fM == 1 {
		f = ax
		g = p
		h = o
		i = H
		j = c
		k = d
		l = t
		n = 2
		goto a
	}
	c9 = c8
	goto O
bu:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 8
	fl = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(c0)))
	fn = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	ay = fm
	c1 = fn
	goto bv
bI:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = 0
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = ay
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = I
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 8
	c8 = 0
	goto i
bw:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	c2 = fu
	goto bx
by:
	c3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	I = c3
	c4 = base.B2i32(c3 == 0)
	goto bz
bA:
	if c4 != 0 {
		goto j
	}
	if I&3 != 0 {
		goto j
	}
	fx = *(*int32)(unsafe.Add(a, uint32(I)))
	if fx&31 == 5 {
		c6 = I
		goto bG
	}
j:
	goto bB
bC:
	m.StepsLeft = b - 1
	fz = Fn4447(m, I, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		goto bI
	}
	bz = fz
	goto bD
bE:
	*(*int32)(unsafe.Add(a, uint32(ay))) = bz
	goto bF
bH:
	c8 = c6
	goto i
P:
	fO = *(*int32)(unsafe.Add(a, uint32(r)+28))
	az = fO
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5918(m, az)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		f = az
		g = p
		h = o
		i = H
		j = c
		k = d
		l = t
		n = 3
		goto a
	}
	goto S
T:
	fS = *(*int32)(unsafe.Add(a, uint32(r)+28))
	U = fS
	goto U
V:
	aA = 0
	fU = m.G1
	if fU == 2 {
		goto bJ
	}
	y = o
	V = 17279996
	af = aA
	da = aA
bK:
	f3 = m.G1
	if f3 == 2 {
		goto bL
	}
	bA = aA
bM:
	ga = m.G1
	if ga != 0 {
		goto bN
	}
	W = base.B2i32(y == 0)
bO:
	gb = m.G1
	if gb == 0 {
		goto bP
	}
	dd = aA
	aC = af
	aD = W
bQ:
	gd = m.G1
	if gd == 0 {
		goto bR
	}
bS:
	ge = m.G1
	df = 0
	if base.B2i32(ge == df)|base.B2i32(bA == df) != 0 {
		goto bT
	}
bU:
	gg = m.G1
	if gg == 0 {
		goto bV
	}
bW:
	gh = m.G1
	if gh == 0 {
		goto bX
	}
	aE = aC
	aF = aD
c:
	gj = m.G1
	if gj == 0 {
		goto bY
	}
	bC = V
bZ:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(bA == 1) != 0 {
		goto b0
	}
b1:
	gn = m.G1
	if gn == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gy = m.G1
	if gy == 1 {
		f = U
		g = p
		h = o
		i = H
		j = c
		k = d
		l = t
		n = 4
		goto a
	}
	X = dn
	goto W
bJ:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 16
	fY = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(fY)))
	fZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	f0 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	y = fZ
	V = f0
	af = f2
	da = f1
	goto bK
l:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = dm
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = y
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = dj
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = dl
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = dk
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 16
	dn = 0
	goto k
bL:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 4
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	bA = f9
	goto bM
bN:
	W = da
	goto bO
bP:
	if W != 0 {
		aE = af
		aF = W
		goto c
	}
	if y&3 != 0 {
		aE = af
		aF = W
		goto c
	}
	gc = *(*int32)(unsafe.Add(a, uint32(y)))
	if gc&31 != 12 {
		aE = af
		aF = W
		goto c
	}
	db = *(*int32)(unsafe.Add(a, uint32(y+16)))
	dc = db & -2
	dd = dc
	aC = db
	aD = dc
	goto bQ
bR:
	bB = dd
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == bB {
		goto bW
	}
	de = *(*int32)(unsafe.Add(a, uint32(bB+52)))
	if de != 0 {
		bB = de
		goto b3
	}
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn2371(m, aD, V)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		dj = V
		dk = aC
		dl = aD
		dm = 0
		goto l
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	dg = y + 20
	if aC&1 != 0 {
		goto b4
	}
	gi = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = gi
b5:
	dn = dh
	goto k
b4:
	dh = dg
	goto b5
bY:
	gk = *(*int32)(unsafe.Add(a, uint32(V)))
	bC = gk
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn2372(m, y, bC)
	a = m.M
	b = m.StepsLeft
	di = 1
	gm = m.G1
	if gm == di {
		dj = bC
		dk = aE
		dl = aF
		dm = di
		goto l
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	bD = base.B2i32(X == 0)
	if X == 0 {
		ef = U
		cb = p
		cc = o
		cd = X
		ce = c
		cf = d
		cg = bD
		goto aS
	}
	aH = *(*int32)(unsafe.Add(a, uint32(X)))
	gA = base.B2i32(aH == U)
	if aH == U {
		eg = gA
		ch = p
		ci = o
		cj = aH
		ck = c
		cl = d
		cm = bD
		goto aY
	}
	gB = *(*int32)(unsafe.Add(a, uint32(r)+28))
	do = gB
	dp = aH
	dq = bD
	goto Y
aa:
	aJ = 0
	gD = m.G1
	if gD == 2 {
		goto b6
	}
	z = o
	Y = 17279996
	ag = aJ
	dr = aJ
b7:
	gM = m.G1
	if gM == 2 {
		goto b8
	}
	bF = aJ
b9:
	gT = m.G1
	if gT != 0 {
		goto ca
	}
	Z = base.B2i32(z == 0)
cb:
	gU = m.G1
	if gU == 0 {
		goto cc
	}
	du = aJ
	aL = ag
	aM = Z
cd:
	gW = m.G1
	if gW == 0 {
		goto ce
	}
cf:
	gX = m.G1
	dw = 0
	if base.B2i32(gX == dw)|base.B2i32(bF == dw) != 0 {
		goto cg
	}
ch:
	gZ = m.G1
	if gZ == 0 {
		goto ci
	}
cj:
	g0 = m.G1
	if g0 == 0 {
		goto ck
	}
	aN = aL
	aO = aM
d:
	g2 = m.G1
	if g2 == 0 {
		goto cl
	}
	bH = Y
cm:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(bF == 1) != 0 {
		goto cn
	}
co:
	g6 = m.G1
	if g6 == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hg = m.G1
	if hg == 1 {
		f = u
		g = p
		h = o
		i = bE
		j = c
		k = d
		l = aI
		n = 5
		goto a
	}
	q = dE
	goto ab
b6:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 16
	gH = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(gH)))
	gI = *(*int32)(unsafe.Add(a, uint32(aK)))
	gJ = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	gL = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	z = gI
	Y = gJ
	ag = gL
	dr = gK
	goto b7
n:
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = dD
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 4
	hc = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = z
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = dA
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = dC
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = dB
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 16
	dE = 0
	goto m
b8:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 4
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	bF = gS
	goto b9
ca:
	Z = dr
	goto cb
cc:
	if Z != 0 {
		aN = ag
		aO = Z
		goto d
	}
	if z&3 != 0 {
		aN = ag
		aO = Z
		goto d
	}
	gV = *(*int32)(unsafe.Add(a, uint32(z)))
	if gV&31 != 12 {
		aN = ag
		aO = Z
		goto d
	}
	ds = *(*int32)(unsafe.Add(a, uint32(z+16)))
	dt = ds & -2
	du = dt
	aL = ds
	aM = dt
	goto cd
ce:
	bG = du
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == bG {
		goto cj
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bG+52)))
	if dv != 0 {
		bG = dv
		goto cq
	}
	goto cf
cg:
	m.StepsLeft = b - 1
	Fn2371(m, aM, Y)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		dA = Y
		dB = aL
		dC = aM
		dD = 0
		goto n
	}
	goto ch
ci:
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	dx = z + 20
	if aL&1 != 0 {
		goto cr
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = g1
cs:
	dE = dy
	goto m
cr:
	dy = dx
	goto cs
cl:
	g3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	bH = g3
	goto cm
cn:
	m.StepsLeft = b - 1
	Fn2372(m, z, bH)
	a = m.M
	b = m.StepsLeft
	dz = 1
	g5 = m.G1
	if g5 == dz {
		dA = bH
		dB = aN
		dC = aO
		dD = dz
		goto n
	}
	goto co
cp:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	if q == 0 {
		eh = u
		cn = p
		co = o
		cp = q
		cq = c
		cr = d
		cs = aI
		goto a4
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	aQ = base.B2i32(dF&1 == 0)
	if dF&1 == 0 {
		ct = u
		bb = p
		bc = o
		bd = q
		be = c
		bf = d
		bg = aQ
		goto g
	}
	hi = *(*int32)(unsafe.Add(a, uint32(o)+20))
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(hi)+16)))
	if hj&1 == 0 {
		ct = u
		bb = p
		bc = o
		bd = q
		be = c
		bf = d
		bg = aQ
		goto g
	}
	dG = base.B2i32(c < 0)
	if c < 0 {
		ei = u
		bi = p
		bj = dG
		bk = q
		bl = c
		aq = d
		bm = aQ
		goto bf
	}
	aa = dG
	s = aQ
	goto ad
ae:
	if p != 0 {
		ac = u
		A = p
		goto am
	}
	ab = base.B2i32(u != 2)
	goto af
ag:
	dH = hl
	goto ah
ai:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(e == 6) != 0 {
		goto ct
	}
	bN = u
cu:
	hS = m.G1
	if hS == 0 {
		C = bN
		N = ab
		O = aa
		P = q
		Q = d
		R = s
		goto b
	}
	ah = bN
	goto aj
ct:
	bI = 0
	hn = m.G1
	if hn == 2 {
		goto cv
	}
	aR = 16976656
	bK = bI
	dI = bI
cw:
	hv = m.G1
	if hv == 2 {
		goto cx
	}
	dJ = bI
cy:
	hC = m.G1
	if hC == 0 {
		goto cz
	}
	bL = dI
cA:
	hE = m.G1
	dK = 0
	if base.B2i32(hE == dK)|base.B2i32(dJ == dK) != 0 {
		goto cB
	}
	dM = aR
cC:
	hH = m.G1
	if hH == 0 {
		goto cD
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hR = m.G1
	if hR == 1 {
		f = u
		g = ab
		h = aa
		i = q
		j = c
		k = d
		l = s
		n = 6
		goto a
	}
	bN = dN
	goto cu
cv:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 12
	hr = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(hr)))
	hs = *(*int32)(unsafe.Add(a, uint32(bJ)))
	ht = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	aR = hs
	bK = ht
	dI = hu
	goto cw
cE:
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = dL
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + 4
	hN = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = aR
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = bL
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 12
	dN = 0
	goto o
cx:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 4
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	dJ = hB
	goto cy
cz:
	hD = *(*int32)(unsafe.Add(a, _consts[14]))
	bL = hD
	goto cA
cB:
	dL = 0
	m.StepsLeft = b - 1
	hF = Fn5906(m, bL, aR, bK, dL)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		goto cE
	}
	dM = hF
	goto cC
cD:
	dN = dM
	goto o
ak:
	m.StepsLeft = b - 1
	hU = Fn5882(m, ah, 0)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		f = ah
		g = ab
		h = aa
		i = q
		j = c
		k = d
		l = s
		n = 7
		goto a
	}
	bO = hU
	goto al
an:
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	if bP == 2 {
		cE = ac
		cF = A
		cG = bP
		cH = q
		cI = c
		cJ = d
		cK = s
		goto h
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	if bQ <= c {
		cE = ac
		cF = A
		cG = bQ
		cH = q
		cI = c
		cJ = d
		cK = s
		goto h
	}
	bR = bQ
	aS = base.B2i32(ac != 2)
	goto ao
ap:
	if aS != 0 {
		v = ac
		aj = A
		B = bR
		ak = q
		dV = aS
		goto ax
	}
	dO = *(*int32)(unsafe.Add(a, uint32(q)))
	hZ = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	bS = hZ - c
	h0 = base.B2i32(A < bS)
	if A < bS {
		goto cF
	}
	bT = bS
cG:
	h1 = *(*int32)(unsafe.Add(a, _consts[13]))
	ai = h1
	J = base.B2i32(0 < bT)
	K = bT
	L = dO
	ad = h0
	goto aq
cF:
	bT = A
	goto cG
ar:
	dP = h2
	goto as
at:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(e == 8) != 0 {
		goto cH
	}
	bY = ai
cI:
	iC = m.G1
	if iC == 0 {
		C = bY
		N = J
		O = K
		P = L
		Q = ad
		R = s
		goto b
	}
	aX = bY
	goto au
cH:
	aT = 0
	h4 = m.G1
	if h4 == 2 {
		goto cJ
	}
	aV = aT
	bU = aT
	bV = ai
	dQ = aT
cK:
	id = m.G1
	if id == 2 {
		goto cL
	}
	dR = aT
cM:
	il = m.G1
	if il == 0 {
		goto cN
	}
	bW = bV
	bX = dQ
cO:
	io = m.G1
	dS = 0
	if base.B2i32(io == dS)|base.B2i32(dR == dS) != 0 {
		goto cP
	}
	dT = aV
cQ:
	ir = m.G1
	if ir == 0 {
		goto cR
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	iB = m.G1
	if iB == 1 {
		f = ai
		g = J
		h = K
		i = L
		j = c
		k = ad
		l = s
		n = 8
		goto a
	}
	bY = dU
	goto cI
cJ:
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 - 16
	h8 = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(h8)))
	h9 = *(*int32)(unsafe.Add(a, uint32(aU)))
	ia = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	ic = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aV = h9
	bU = ia
	bV = ib
	dQ = ic
	goto cK
cS:
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(it))) = 0
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + 4
	ix = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = bX
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 16
	dU = 0
	goto p
cL:
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih - 4
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	dR = ik
	goto cM
cN:
	im = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	in = Fn1915(m, bV)
	a = m.M
	b = m.StepsLeft
	bW = in
	bX = im
	goto cO
cP:
	m.StepsLeft = b - 1
	ip = Fn5906(m, bX, aV, bU, bW)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		goto cS
	}
	dT = ip
	goto cQ
cR:
	dU = dT
	goto p
av:
	m.StepsLeft = b - 1
	iE = Fn1069(m, L, c, K, aX)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		f = aX
		g = J
		h = K
		i = L
		j = c
		k = ad
		l = s
		n = 9
		goto a
	}
	bZ = iE
	goto aw
ay:
	b0 = B - c
	if aj < b0 {
		goto cT
	}
	dW = b0
cU:
	aY = b0
	w = dW
	goto az
cT:
	dW = aj
	goto cU
aA:
	m.StepsLeft = b - 1
	iJ = Fn5882(m, v, w)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		f = v
		g = aj
		h = B
		i = ak
		j = c
		k = aY
		l = w
		n = 10
		goto a
	}
	dX = iJ
	goto aB
aC:
	iM = *(*int32)(unsafe.Add(a, _consts[13]))
	aZ = iM
	goto aD
aE:
	iO = m.G1
	if iO == 2 {
		goto cV
	}
	al = v
	am = aZ
cW:
	iV = m.G1
	if iV == 2 {
		goto cX
	}
	b1 = 0
cY:
	i2 = m.G1
	if am != 0 {
		goto cZ
	}
	dZ = 1
c0:
	if dZ != 0 {
		goto c1
	}
	b2 = al
c2:
	i7 = m.G1
	if i7 == 0 {
		goto c3
	}
	b3 = am
c4:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(b1 == 1) != 0 {
		goto c5
	}
c6:
	jc = m.G1
	if jc == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	jm = m.G1
	if jm == 1 {
		f = v
		g = aZ
		h = B
		i = ak
		j = c
		k = aY
		l = w
		n = 11
		goto a
	}
	goto aF
cV:
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR - 8
	iS = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(iS)))
	iT = *(*int32)(unsafe.Add(a, uint32(dY)))
	iU = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	al = iT
	am = iU
	goto cW
q:
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(je))) = d6
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + 4
	ji = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d4
	*(*int32)(unsafe.Add(a, uint32(d7)+4)) = d5
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl + 8
	goto e
cX:
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY - 4
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	b1 = i1
	goto cY
cZ:
	dZ = i2
	goto c0
c1:
	i3 = m.G1
	d0 = 0
	if base.B2i32(i3 == d0)|base.B2i32(b1 == d0) != 0 {
		goto c7
	}
	d2 = al
c8:
	i6 = m.G1
	if i6 == 0 {
		goto e
	}
	b2 = d2
	goto c2
c7:
	d1 = 0
	m.StepsLeft = b - 1
	i4 = Fn1948(m, al, d1)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		d4 = al
		d5 = am
		d6 = d1
		goto q
	}
	d2 = i4
	goto c8
c3:
	i8 = *(*int32)(unsafe.Add(a, uint32(am+68)))
	b3 = i8 & 16777215
	goto c4
c5:
	m.StepsLeft = b - 1
	ja = Fn1948(m, b2, b3)
	a = m.M
	b = m.StepsLeft
	d3 = 1
	jb = m.G1
	if jb == d3 {
		d4 = b2
		d5 = b3
		d6 = d3
		goto q
	}
	goto c6
aG:
	d8 = v + 16
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if jo&32 != 0 {
		goto c9
	}
	an = d8
da:
	d9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	ea = d9 + 16
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(d9)+1)))
	eb = 0
	a0 = base.B2i32(jq&32 == eb)
	if a0 == eb {
		goto db
	}
	ao = ea
dc:
	if B == c {
		C = v
		N = an
		O = B
		P = ao
		Q = a0
		R = w
		goto b
	}
	if w == 0 {
		C = v
		N = an
		O = B
		P = ao
		Q = a0
		R = w
		goto b
	}
	base.MemoryCopy(m, an, ao+c, w)
	ec = an
	ed = ao
	ee = a0
	goto aH
c9:
	jp = *(*int32)(unsafe.Add(a, uint32(d8)))
	an = jp
	goto da
db:
	jr = *(*int32)(unsafe.Add(a, uint32(ea)))
	ao = jr
	goto dc
aI:
	m.G0 = r + 32
	m.StepsLeft = b
	return C
aJ:
	m.StepsLeft = b - 1
	Fn6954(m, ap, 2, 3)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		f = ap
		g = a1
		h = a2
		i = a3
		j = a4
		k = a5
		l = a6
		n = 12
		goto a
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(r))) = b4
	jx = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = jx
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn2345(m, a7, 16960210, r)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		f = a7
		g = b5
		h = b6
		i = b7
		j = b8
		k = b9
		l = ca
		n = 13
		goto a
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	jC = *(*int32)(unsafe.Add(a, _consts[25]))
	a8 = jC
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn2345(m, a8, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		f = a8
		g = cb
		h = cc
		i = cd
		j = ce
		k = cf
		l = cg
		n = 14
		goto a
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	jH = *(*int32)(unsafe.Add(a, _consts[1]))
	a9 = jH
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn2345(m, a9, 16845026, 0)
	a = m.M
	b = m.StepsLeft
	jJ = m.G1
	if jJ == 1 {
		f = a9
		g = ch
		h = ci
		i = cj
		j = ck
		k = cl
		l = cm
		n = 15
		goto a
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	jM = *(*int32)(unsafe.Add(a, _consts[25]))
	ba = jM
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn2345(m, ba, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	jO = m.G1
	if jO == 1 {
		f = ba
		g = cn
		h = co
		i = cp
		j = cq
		k = cr
		l = cs
		n = 16
		goto a
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	jR = *(*int32)(unsafe.Add(a, _consts[25]))
	bh = jR
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn2345(m, bh, 16847198, 0)
	a = m.M
	b = m.StepsLeft
	jT = m.G1
	if jT == 1 {
		f = bh
		g = bb
		h = bc
		i = bd
		j = be
		k = bf
		l = bg
		n = 17
		goto a
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aq
	bn = r + 16
	goto bh
bi:
	bo = 0
	jX = m.G1
	if jX == 2 {
		goto dd
	}
	cu = 16959265
	bp = bn
	ej = bo
	cv = bo
	ek = bo
de:
	j7 = m.G1
	if j7 == 2 {
		goto df
	}
	cw = bo
dg:
	ke = m.G1
	if ke == 0 {
		goto dh
	}
	cy = ej
	cz = ek
di:
	kf = m.G1
	em = 0
	if base.B2i32(kf == em)|base.B2i32(cw == em) != 0 {
		goto dj
	}
	ae = cy
dk:
	ki = m.G1
	if ki == 0 {
		goto dl
	}
	cA = cv
dm:
	kl = m.G1
	if base.B2i32(kl == 0)|base.B2i32(cw == 1) != 0 {
		goto dn
	}
do:
	kn = m.G1
	if kn == 0 {
		goto dp
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	kx = m.G1
	if kx == 1 {
		f = bn
		g = bi
		h = bj
		i = bk
		j = bl
		k = aq
		l = bm
		n = 18
		goto a
	}
	bq = et
	goto bj
dd:
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 - 20
	j1 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(j1)))
	j2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	j3 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	j4 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	j5 = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	j6 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	cu = j2
	bp = j6
	ej = j3
	cv = j4
	ek = j5
	goto de
s:
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = es
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks + 4
	kt = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(as))) = cu
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = eq
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = er
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = cz
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw + 20
	et = 0
	goto r
df:
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka - 4
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	cw = kd
	goto dg
dh:
	el = m.G0
	cx = el - 16
	m.G0 = cx
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = bp
	cy = el
	cz = cx
	goto di
dj:
	m.StepsLeft = b - 1
	kg = Fn5912(m, 120)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		eq = cy
		er = cv
		es = 0
		goto s
	}
	ae = kg
	goto dk
dl:
	en = ae + 16
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	if kj&32 != 0 {
		goto dq
	}
	eo = en
dr:
	cA = eo
	goto dm
dq:
	kk = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = kk
	goto dr
dn:
	m.StepsLeft = b - 1
	Fn5799(m, ae, cA, cu, bp)
	a = m.M
	b = m.StepsLeft
	ep = 1
	km = m.G1
	if km == ep {
		eq = ae
		er = cA
		es = ep
		goto s
	}
	goto do
dp:
	m.G0 = cz + 16
	et = ae
	goto r
bk:
	kz = m.G1
	if kz == 2 {
		goto ds
	}
	br = 28
	cB = bq
dt:
	kG = m.G1
	if kG == 2 {
		goto du
	}
	cC = 0
dv:
	kN = m.G1
	ev = 0
	if base.B2i32(kN == ev)|base.B2i32(cC == ev) != 0 {
		goto dw
	}
	cD = br
dx:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(cC == 1) != 0 {
		goto dy
	}
dz:
	kS = m.G1
	if kS == 0 {
		goto dA
	}
dB:
	k2 = m.G1
	if k2 == 1 {
		f = bq
		g = bi
		h = bj
		i = bk
		j = bl
		k = aq
		l = bm
		n = 19
		goto a
	}
	goto bl
ds:
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC - 8
	kD = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(kD)))
	kE = *(*int32)(unsafe.Add(a, uint32(eu)))
	kF = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	br = kE
	cB = kF
	goto dt
t:
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = ey
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX + 4
	kY = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = ex
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = cB
	kZ = m.G2
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k1 + 8
	goto dB
du:
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ - 4
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	cC = kM
	goto dv
dw:
	m.StepsLeft = b - 1
	kO = Fn2446(m, br, cB)
	a = m.M
	b = m.StepsLeft
	kP = m.G1
	if kP == 1 {
		ex = br
		ey = 0
		goto t
	}
	cD = kO
	goto dx
dy:
	m.StepsLeft = b - 1
	Fn2474(m, cD)
	a = m.M
	b = m.StepsLeft
	ew = 1
	kR = m.G1
	if kR == ew {
		ex = cD
		ey = ew
		goto t
	}
	goto dz
dA:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	eA = 0
	k5 = m.G1
	if k5 == 2 {
		goto dC
	}
	eB = eA
dD:
	lc = m.G1
	if lc == 2 {
		goto dE
	}
	eC = eA
dF:
	lj = m.G1
	if lj == 0 {
		goto dG
	}
	cL = eB
dH:
	ll = m.G1
	eD = 0
	if base.B2i32(ll == eD)|base.B2i32(eC == eD) != 0 {
		goto dI
	}
dJ:
	ln = m.G1
	if ln == 0 {
		goto dK
	}
dL:
	ly = m.G1
	if ly == 1 {
		f = cE
		g = cF
		h = cG
		i = cH
		j = cI
		k = cJ
		l = cK
		n = 20
		goto a
	}
	goto bo
dC:
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 - 4
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	eB = lb
	goto dD
dM:
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = eE
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	eF = 4
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls + eF
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = cL
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx + eF
	goto dL
dE:
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf - 4
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	eC = li
	goto dF
dG:
	lk = *(*int32)(unsafe.Add(a, _consts[26]))
	cL = lk
	goto dH
dI:
	eE = 0
	m.StepsLeft = b - 1
	Fn2345(m, cL, 16881461, eE)
	a = m.M
	b = m.StepsLeft
	lm = m.G1
	if lm == 1 {
		goto dM
	}
	goto dJ
dK:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1223(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	h := m.StepsLeft
	a := m.M
	var i, z, a5, a6, H, X, Y, Z, a7, I, a8, J, aa, ab, a9, ba int32
	var K, ac, ad, ae, bb, bc, af, s, p, t, L, ag, ah, q, ai, aj int32
	var ak, al, am, bd, A, u, e, be, v, bf, w, bg, x, y, bh, an int32
	var bi, B, bj, bk, bl, bm, ao, bn, C, bo, bp, bq, br, ap, bs, D int32
	var bt, bu, bv, bw, aq, bx, E, by, bz, bA, bB, ar, as, at, au, r int32
	var av, aw, ax, ay, bC, bD, bE, bF, bG, az, b, c, d, bH, aA, bI int32
	var aB, bJ, aC, bK, aD, bL, aE, bM, aF, bN, aG, bO, aH, bP, aI, bQ int32
	var aJ, bR, aK, bS, aL, bT, aM, bU, aN, bV, aO, bW, aP, bX, aQ, bY int32
	var aR, bZ, aS, b0, N, O, F, P, f, aT, b1, k, j, b2, g, aU int32
	var b3, b4, aV, b5, b6, aW, b7, b8, aX, b9, ca, aY, cb, cc, aZ, cd int32
	var ce, a0, a1, cf, cg, a2, a3, Q, G, l, n, ch, ci, R, cj, a4 int32
	var ck, S, cl, cm, T, cn, co, U, cp, cq, V, cr, cs, W, ct, cu int32
	var o int32
	i = 0
	if l1 == i {
		goto f
	}
	z = l0 ^ -1
	if 23 <= uint32(l2) {
		goto g
	}
	N = z
	O = l1
	F = l2
h:
	if 8 <= uint32(F) {
		goto i
	}
	G = N
	l = O
	n = F
j:
	if n == 0 {
		o = G
		goto a
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	ci = *(*int32)(unsafe.Add(a, uint32((ch^G)&255<<2)+uint32(_consts[27])))
	R = ci ^ int32(uint32(G)>>8)
	if n == 1 {
		o = R
		goto a
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	a4 = 2
	ck = *(*int32)(unsafe.Add(a, uint32((cj^R)&255<<(uint(a4)%32))+uint32(_consts[27])))
	S = ck ^ int32(uint32(R)>>8)
	if n == a4 {
		o = S
		goto a
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	cm = *(*int32)(unsafe.Add(a, uint32((cl^S)&255<<2)+uint32(_consts[27])))
	T = cm ^ int32(uint32(S)>>8)
	if n == 3 {
		o = T
		goto a
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	co = *(*int32)(unsafe.Add(a, uint32((cn^T)&255<<2)+uint32(_consts[27])))
	U = co ^ int32(uint32(T)>>8)
	if n == 4 {
		o = U
		goto a
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	cq = *(*int32)(unsafe.Add(a, uint32((cp^U)&255<<2)+uint32(_consts[27])))
	V = cq ^ int32(uint32(U)>>8)
	if n == 5 {
		o = V
		goto a
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	cs = *(*int32)(unsafe.Add(a, uint32((cr^V)&255<<2)+uint32(_consts[27])))
	W = cs ^ int32(uint32(V)>>8)
	if n == 6 {
		o = W
		goto a
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	cu = *(*int32)(unsafe.Add(a, uint32((ct^W)&255<<2)+uint32(_consts[27])))
	o = cu ^ int32(uint32(W)>>8)
a:
	m.StepsLeft = h
	return o ^ -1
f:
	m.StepsLeft = h
	return 0
g:
	if l1&3 == 0 {
		s = z
		p = l1
		t = l2
		goto b
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	a6 = *(*int32)(unsafe.Add(a, uint32((a5^z)&255<<2)+uint32(_consts[27])))
	H = a6 ^ int32(uint32(z)>>8)
	X = 1
	Y = l1 + X
	Z = l2 - X
	if Z == 0 {
		goto c
	}
	if Y&3 == 0 {
		goto c
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	I = 2
	a8 = *(*int32)(unsafe.Add(a, uint32((a7^H)&255<<(uint(I)%32))+uint32(_consts[27])))
	J = a8 ^ int32(uint32(H)>>8)
	aa = l1 + I
	ab = l2 - I
	if ab == 0 {
		goto d
	}
	if aa&3 == 0 {
		goto d
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	ba = *(*int32)(unsafe.Add(a, uint32((a9^J)&255<<2)+uint32(_consts[27])))
	K = ba ^ int32(uint32(J)>>8)
	ac = 3
	ad = l1 + ac
	ae = l2 - ac
	if ae == 0 {
		goto e
	}
	if ad&3 == 0 {
		goto e
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	bc = *(*int32)(unsafe.Add(a, uint32((bb^K)&255<<2)+uint32(_consts[27])))
	af = 4
	s = bc ^ int32(uint32(K)>>8)
	p = l1 + af
	t = l2 - af
b:
	L = base.I32_div_u_s(t, int32(20))
	ag = L - 1
	if ag == 0 {
		goto k
	}
	ah = s
	q = p
	ai = i
	aj = i
	ak = i
	al = i
	am = ag
l:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	A = bd ^ ah
	u = 22
	e = 1020
	be = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(u)%32))&e)+uint32(_consts[28])))
	v = 14
	bf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(v)%32))&e)+uint32(_consts[29])))
	w = 6
	bg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(w)%32))&e)+uint32(_consts[30])))
	x = 255
	y = 2
	bh = *(*int32)(unsafe.Add(a, uint32(A&x<<(uint(y)%32))+uint32(_consts[31])))
	an = be ^ (bf ^ (bg ^ bh))
	bi = *(*int32)(unsafe.Add(a, uint32(q+16)))
	B = bi ^ al
	bj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(u)%32))&e)+uint32(_consts[28])))
	bk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(v)%32))&e)+uint32(_consts[29])))
	bl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(w)%32))&e)+uint32(_consts[30])))
	bm = *(*int32)(unsafe.Add(a, uint32(B&x<<(uint(y)%32))+uint32(_consts[31])))
	ao = bj ^ (bk ^ (bl ^ bm))
	bn = *(*int32)(unsafe.Add(a, uint32(q+12)))
	C = bn ^ ak
	bo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(u)%32))&e)+uint32(_consts[28])))
	bp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(v)%32))&e)+uint32(_consts[29])))
	bq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(w)%32))&e)+uint32(_consts[30])))
	br = *(*int32)(unsafe.Add(a, uint32(C&x<<(uint(y)%32))+uint32(_consts[31])))
	ap = bo ^ (bp ^ (bq ^ br))
	bs = *(*int32)(unsafe.Add(a, uint32(q+8)))
	D = bs ^ ai
	bt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(u)%32))&e)+uint32(_consts[28])))
	bu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(v)%32))&e)+uint32(_consts[29])))
	bv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(w)%32))&e)+uint32(_consts[30])))
	bw = *(*int32)(unsafe.Add(a, uint32(D&x<<(uint(y)%32))+uint32(_consts[31])))
	aq = bt ^ (bu ^ (bv ^ bw))
	bx = *(*int32)(unsafe.Add(a, uint32(q+4)))
	E = bx ^ aj
	by = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(u)%32))&e)+uint32(_consts[28])))
	bz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(v)%32))&e)+uint32(_consts[29])))
	bA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(w)%32))&e)+uint32(_consts[30])))
	bB = *(*int32)(unsafe.Add(a, uint32(E&x<<(uint(y)%32))+uint32(_consts[31])))
	ar = by ^ (bz ^ (bA ^ bB))
	as = am - 1
	if as != 0 {
		ah = an
		q = q + 20
		ai = aq
		aj = ar
		ak = ap
		al = ao
		am = as
		goto l
	}
	at = 20
	au = an
	r = p + L*at - at
	av = aq
	aw = ar
	ax = ap
	ay = ao
m:
	bC = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(r)))
	az = bG ^ au
	b = 8
	c = 255
	d = 2
	bH = *(*int32)(unsafe.Add(a, uint32(az&c<<(uint(d)%32))+uint32(_consts[27])))
	aA = int32(uint32(az)>>(uint(b)%32)) ^ bH
	bI = *(*int32)(unsafe.Add(a, uint32(aA&c<<(uint(d)%32))+uint32(_consts[27])))
	aB = int32(uint32(aA)>>(uint(b)%32)) ^ bI
	bJ = *(*int32)(unsafe.Add(a, uint32(aB&c<<(uint(d)%32))+uint32(_consts[27])))
	aC = int32(uint32(aB)>>(uint(b)%32)) ^ bJ
	bK = *(*int32)(unsafe.Add(a, uint32(aC&c<<(uint(d)%32))+uint32(_consts[27])))
	aD = bF ^ (bK ^ aw) ^ int32(uint32(aC)>>(uint(b)%32))
	bL = *(*int32)(unsafe.Add(a, uint32(aD&c<<(uint(d)%32))+uint32(_consts[27])))
	aE = int32(uint32(aD)>>(uint(b)%32)) ^ bL
	bM = *(*int32)(unsafe.Add(a, uint32(aE&c<<(uint(d)%32))+uint32(_consts[27])))
	aF = int32(uint32(aE)>>(uint(b)%32)) ^ bM
	bN = *(*int32)(unsafe.Add(a, uint32(aF&c<<(uint(d)%32))+uint32(_consts[27])))
	aG = int32(uint32(aF)>>(uint(b)%32)) ^ bN
	bO = *(*int32)(unsafe.Add(a, uint32(aG&c<<(uint(d)%32))+uint32(_consts[27])))
	aH = bE ^ (bO ^ av) ^ int32(uint32(aG)>>(uint(b)%32))
	bP = *(*int32)(unsafe.Add(a, uint32(aH&c<<(uint(d)%32))+uint32(_consts[27])))
	aI = int32(uint32(aH)>>(uint(b)%32)) ^ bP
	bQ = *(*int32)(unsafe.Add(a, uint32(aI&c<<(uint(d)%32))+uint32(_consts[27])))
	aJ = int32(uint32(aI)>>(uint(b)%32)) ^ bQ
	bR = *(*int32)(unsafe.Add(a, uint32(aJ&c<<(uint(d)%32))+uint32(_consts[27])))
	aK = int32(uint32(aJ)>>(uint(b)%32)) ^ bR
	bS = *(*int32)(unsafe.Add(a, uint32(aK&c<<(uint(d)%32))+uint32(_consts[27])))
	aL = bD ^ (bS ^ ax) ^ int32(uint32(aK)>>(uint(b)%32))
	bT = *(*int32)(unsafe.Add(a, uint32(aL&c<<(uint(d)%32))+uint32(_consts[27])))
	aM = int32(uint32(aL)>>(uint(b)%32)) ^ bT
	bU = *(*int32)(unsafe.Add(a, uint32(aM&c<<(uint(d)%32))+uint32(_consts[27])))
	aN = int32(uint32(aM)>>(uint(b)%32)) ^ bU
	bV = *(*int32)(unsafe.Add(a, uint32(aN&c<<(uint(d)%32))+uint32(_consts[27])))
	aO = int32(uint32(aN)>>(uint(b)%32)) ^ bV
	bW = *(*int32)(unsafe.Add(a, uint32(aO&c<<(uint(d)%32))+uint32(_consts[27])))
	aP = bC ^ (bW ^ ay) ^ int32(uint32(aO)>>(uint(b)%32))
	bX = *(*int32)(unsafe.Add(a, uint32(aP&c<<(uint(d)%32))+uint32(_consts[27])))
	aQ = int32(uint32(aP)>>(uint(b)%32)) ^ bX
	bY = *(*int32)(unsafe.Add(a, uint32(aQ&c<<(uint(d)%32))+uint32(_consts[27])))
	aR = int32(uint32(aQ)>>(uint(b)%32)) ^ bY
	bZ = *(*int32)(unsafe.Add(a, uint32(aR&c<<(uint(d)%32))+uint32(_consts[27])))
	aS = int32(uint32(aR)>>(uint(b)%32)) ^ bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(aS&c<<(uint(d)%32))+uint32(_consts[27])))
	N = int32(uint32(aS)>>(uint(b)%32)) ^ b0
	O = r + 20
	F = t + L*-20
	goto h
c:
	s = H
	p = Y
	t = Z
	goto b
d:
	s = J
	p = aa
	t = ab
	goto b
e:
	s = K
	p = ad
	t = ae
	goto b
k:
	au = s
	r = p
	av = i
	aw = i
	ax = i
	ay = i
	goto m
i:
	P = N
	f = O
	aT = F
n:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	k = 255
	j = 2
	b2 = *(*int32)(unsafe.Add(a, uint32((b1^P)&k<<(uint(j)%32))+uint32(_consts[27])))
	g = 8
	aU = b2 ^ int32(uint32(P)>>(uint(g)%32))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	b4 = *(*int32)(unsafe.Add(a, uint32((b3^aU)&k<<(uint(j)%32))+uint32(_consts[27])))
	aV = int32(uint32(aU)>>(uint(g)%32)) ^ b4
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(f+j))))
	b6 = *(*int32)(unsafe.Add(a, uint32((b5^aV)&k<<(uint(j)%32))+uint32(_consts[27])))
	aW = int32(uint32(aV)>>(uint(g)%32)) ^ b6
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	b8 = *(*int32)(unsafe.Add(a, uint32((b7^aW)&k<<(uint(j)%32))+uint32(_consts[27])))
	aX = int32(uint32(aW)>>(uint(g)%32)) ^ b8
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	ca = *(*int32)(unsafe.Add(a, uint32((b9^aX)&k<<(uint(j)%32))+uint32(_consts[27])))
	aY = int32(uint32(aX)>>(uint(g)%32)) ^ ca
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	cc = *(*int32)(unsafe.Add(a, uint32((cb^aY)&k<<(uint(j)%32))+uint32(_consts[27])))
	aZ = int32(uint32(aY)>>(uint(g)%32)) ^ cc
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	ce = *(*int32)(unsafe.Add(a, uint32((cd^aZ)&k<<(uint(j)%32))+uint32(_consts[27])))
	a0 = int32(uint32(aZ)>>(uint(g)%32)) ^ ce
	a1 = 7
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(f+a1))))
	cg = *(*int32)(unsafe.Add(a, uint32((cf^a0)&k<<(uint(j)%32))+uint32(_consts[27])))
	a2 = int32(uint32(a0)>>(uint(g)%32)) ^ cg
	a3 = f + g
	Q = aT - g
	if uint32(a1) < uint32(Q) {
		P = a2
		f = a3
		aT = Q
		goto n
	}
	G = a2
	l = a3
	n = Q
	goto j
}
func Fn1696(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, eb, ec, ed, ee, ef, ac, eg, eh, ei, ej, ek, C, cH, cI, cJ int32
	var aB, el, em, en, eo, ep, eq, er, d, es, cK, et, eu, cL, bP, aC int32
	var N, D, ev, aD, cM, cN, cO, bQ, aE, cP, ew, aF, ad, ex, cQ, bR int32
	var ey, ez, E, eA, cR, eB, cS, c, bS, bT, eC, eD, cT, eE, bU, eF int32
	var cU, cV, cW, y, bV, O, eG, eH, aG, eI, bW, eJ, eK, P, eL, cX int32
	var eM, bX, cY, cZ, c0, aH, bY, aI, eN, eO, eP, Q, eQ, aJ, eR, bZ int32
	var c1, b0, eS, eT, eU, c2, k, eV, c3, aK, ae, eW, b1, af, aL, eX int32
	var eY, eZ, b2, e0, ag, c4, ah, e1, e2, aM, e3, b3, e4, e5, B, e6 int32
	var c5, e7, b4, b5, e8, e9, fa, b6, fb, aN, c6, c7, c8, c9, aO, b7 int32
	var fc, da, db, ai, b8, fd, fe, aP, ff, b9, fg, fh, R, fi, dc, fj int32
	var ca, dd, aQ, F, l, fk, fl, fm, aR, fn, de, fo, fp, fq, fr, fs int32
	var cb, ft, fu, fv, S, aj, df, fw, fx, fy, fz, fA, fB, fC, aS, fD int32
	var dg, fE, aT, dh, fF, di, fG, fH, cc, fI, s, fJ, aU, fK, fL, fM int32
	var fN, dj, fO, cd, fP, T, fQ, fR, fS, dk, fT, ce, cf, cg, fU, fV int32
	var fW, fX, fY, fZ, ch, f0, f1, f2, aV, f3, aW, f4, ci, f5, f6, f7 int32
	var f8, f9, aX, ga, gb, gc, gd, U, G, dl, dm, ge, gf, gg, gh, gi int32
	var gj, gk, ak, gl, gm, dn, n, aY, gn, do, gp, dp, gq, gr, cj, gs int32
	var t, gt, al, gu, gv, gw, gx, dq, gy, ck, gz, am, gA, aZ, a0, gB int32
	var gC, gD, gE, gF, a1, gG, dr, gH, gI, ds, cl, gJ, a2, a3, a4, a5 int32
	var gK, gL, gM, gN, gO, gP, a6, gQ, gR, gS, dt, gT, H, gU, gV, gW int32
	var a7, gX, gY, gZ, cm, g0, g1, cn, du, z, V, co, g2, cp, g3, g4 int32
	var g5, g6, g7, a8, g8, g9, ha, hb, W, I, dv, dw, hc, hd, he, hf int32
	var hg, hh, hi, an, hj, hk, dx, o, a9, hl, dy, hm, dz, hn, ho, cq int32
	var hp, u, hq, ao, hr, hs, ht, hu, dA, hv, cr, hw, ap, hx, ba, bb int32
	var hy, hz, hA, hB, hC, bc, hD, dB, hE, hF, dC, cs, hG, bd, be, bf int32
	var bg, hH, hI, hJ, hK, hL, hM, bh, hN, hO, hP, dD, hQ, bi, hR, ct int32
	var hS, hT, hU, hV, hW, bj, hX, hY, hZ, h0, X, J, dE, dF, h1, h2 int32
	var h3, h4, h5, h6, h7, aq, h8, h9, dG, p, bk, ia, dH, ib, dI, ic int32
	var id, cu, ie, v, ig, ar, ih, ii, ij, ik, dJ, il, cv, im, as, in int32
	var bl, bm, io, ip, iq, ir, is, bn, it, dK, iu, iv, dL, cw, iw, bo int32
	var bp, bq, br, ix, iy, iz, iA, iB, iC, bs, iD, iE, iF, dM, iG, Y int32
	var iH, cx, iI, iJ, iK, iL, iM, bt, iN, iO, iP, iQ, Z, K, dN, dO int32
	var iR, iS, iT, iU, iV, iW, iX, at, iY, iZ, dP, q, bu, i0, dQ, i1 int32
	var dR, i2, i3, cy, i4, w, i5, au, i6, i7, i8, i9, dS, ja, cz, jb int32
	var av, jc, bv, bw, jd, je, jf, jg, jh, bx, ji, dT, jj, jk, dU, cA int32
	var jl, by, bz, bA, bB, jm, jn, jo, jp, jq, jr, bC, js, jt, ju, dV int32
	var jv, aw, jw, cB, jx, jy, jz, jA, jB, bD, jC, jD, jE, jF, aa, L int32
	var dW, dX, jG, jH, jI, jJ, jK, jL, jM, ax, jN, jO, dY, r, bE, jP int32
	var dZ, jQ, d0, jR, jS, cC, jT, x, jU, ay, jV, jW, jX, jY, d1, jZ int32
	var cD, j0, az, j1, bF, bG, j2, j3, j4, j5, j6, bH, j7, d2, j8, j9 int32
	var d3, cE, ka, bI, bJ, bK, bL, kb, kc, kd, ke, kf, kg, bM, kh, ki int32
	var kj, d4, kk, bN, kl, km, kn, cF, ko, d5, d6, kp, e, f, g, h int32
	var i, j, kq, kr, ks, kt, ku, kv, aA, kw, kx, ky int32
	var kz, kA, A, cG, d7, d8, d9, bO, ea int64
	ab = 0
	eb = m.G1
	if eb == 2 {
		goto z
	}
	C = l0
	cH = ab
	cI = ab
	cJ = ab
	aB = ab
A:
	el = m.G1
	if el == 2 {
		goto B
	}
	d = ab
C:
	es = m.G1
	if es == 0 {
		goto D
	}
	aC = cH
	N = cI
	D = cJ
E:
	ev = m.G1
	if ev == 0 {
		goto F
	}
	aF = C
	ad = aC
G:
	ex = m.G1
	cQ = 0
	if base.B2i32(ex == cQ)|base.B2i32(d == cQ) != 0 {
		goto H
	}
	E = N
I:
	eA = m.G1
	if eA == 0 {
		goto J
	}
	c = aF
	bS = ad
	bT = E
K:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(d == 1) != 0 {
		goto L
	}
	bU = bS
M:
	eF = m.G1
	if eF == 0 {
		goto N
	}
	y = bU
	bV = bT
	O = aB
O:
	eG = m.G1
	if eG == 0 {
		goto P
	}
	aG = bV
Q:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(d == 2) != 0 {
		goto R
	}
	P = aG
S:
	eL = m.G1
	if eL == 0 {
		goto T
	}
	cZ = D
	c0 = O
U:
	aH = P
	bY = cZ
	aI = c0
V:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(d == 3) != 0 {
		goto W
	}
	Q = aH
X:
	eQ = m.G1
	if eQ != 0 {
		goto Y
	}
	aJ = base.B2i32(Q&1 == 0)
Z:
	eR = m.G1
	if aJ|eR == 0 {
		goto aa
	}
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(d == 4) != 0 {
		goto ab
	}
	c2 = Q
ac:
	k = c2
ad:
	eV = m.G1
	if eV == 0 {
		goto ae
	}
	aK = aJ
	ae = aI
af:
	eW = m.G1
	if eW == 0 {
		goto ag
	}
	af = y
	aL = aK
ah:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(d == 5) != 0 {
		goto ai
	}
	b2 = ae
aj:
	e0 = m.G1
	if e0 == 0 {
		c9 = af
		aO = aL
		b7 = b2
		goto ak
	}
	ag = af
	c4 = aL
	ah = b2
al:
	e1 = m.G1
	if e1 == 0 {
		goto am
	}
	aM = c4
an:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(d == 6) != 0 {
		goto ao
	}
	B = aM
ap:
	e6 = m.G1
	if e6 == 0 {
		goto aq
	}
	b5 = ah
ar:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(d == 7) != 0 {
		goto as
	}
	b6 = b5
at:
	fb = m.G1
	if fb == 0 {
		goto au
	}
	c7 = ag
	c8 = B
av:
	c9 = c7
	aO = c8
	b7 = b6
ak:
	fc = m.G1
	if fc == 0 {
		goto aw
	}
	db = c9
	ai = aO
	b8 = b7
ax:
	fd = m.G1
	if fd == 0 {
		goto ay
	}
	aP = db
az:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(d == 8) != 0 {
		goto aA
	}
	R = aP
aB:
	fi = m.G1
	if fi == 0 {
		goto aC
	}
	dd = ai
aD:
	aQ = R
	F = dd
	l = b8
aE:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(d == 9) != 0 {
		goto aF
	}
	aR = aQ
aG:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(d == 10) != 0 {
		goto aH
	}
	aW = aR
aI:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(d == 11) != 0 {
		goto aJ
	}
	H = aW
aK:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(d == 12) != 0 {
		goto aL
	}
	a7 = k
aM:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(d == 13) != 0 {
		goto aN
	}
	cm = F
aO:
	g0 = m.G1
	g1 = m.G1
	if g1 != 0 {
		goto aP
	}
	cn = base.B2i32(cm == 0)
aQ:
	if cn != 0 {
		goto aR
	}
	du = 1
aS:
	if du != 0 {
		goto aT
	}
	d6 = H
aU:
	kp = m.G1
	if kp == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 20
	ef = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(ac)))
	eh = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	ek = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	C = eg
	cH = ek
	cI = eh
	cJ = ei
	aB = ej
	goto A
a:
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = j
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku + 4
	kv = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = e
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = i
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky + 20
	m.StepsLeft = b
	return 0
B:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	d = er
	goto C
D:
	cK = *(*int32)(unsafe.Add(a, uint32(C)))
	if cK&16384 == 0 {
		goto aW
	}
	cL = C + 12
	bP = int32(uint32(cK)>>15) & 511
aX:
	aC = bP
	N = cL
	D = base.B2i32(2 < uint32(bP))
	goto E
aW:
	et = *(*int32)(unsafe.Add(a, uint32(C+16)))
	eu = *(*int32)(unsafe.Add(a, uint32(C+12)))
	cL = et
	bP = eu
	goto aX
F:
	if D != 0 {
		c = C
		bS = aC
		bT = N
		goto K
	}
	switch aC - 1 {
	case 0:
		goto aY
	case 1:
		goto aZ
	default:
		A = 0
	}
o:
	if 9007199254740992 <= uint64(A) {
		goto a0
	}
	bQ = base.I32_trunc_sat_f64_u(base.F64_sqrt(base.F64_convert_i64_u(A)))
	aE = bQ - base.B2i32(uint64(A) < uint64(base.I64_extend_i32_u(bQ*bQ)))
a1:
	if uint32(aE) <= 1073741823 {
		goto a2
	}
	ew = *(*int32)(unsafe.Add(a, _consts[32]))
	aF = ew
	ad = aE
	goto G
aY:
	kA = int64(*(*uint32)(unsafe.Add(a, uint32(N))))
	A = kA
	goto o
aZ:
	kz = *(*int64)(unsafe.Add(a, uint32(N)))
	A = kz
	goto o
a0:
	aD = 1
	cM = base.I32_wrap_i64(base.I64_clz(A))
	cN = int32(int64(aD<<(uint(int32(uint32(cM)>>(uint(aD)%32))^31)%32)) | int64(base.I32_wrap_i64(int64(uint64(A)>>(uint(base.I64_extend_i32_u(int32(uint32(64-cM)>>(uint(aD)%32))+aD))%64)))))
	cG = base.I64_extend_i32_u(cN)
	d7 = base.I64_div_u_s(A, cG)
	if uint64(d7) < uint64(cG) {
		goto a3
	}
	cO = cN
a4:
	aE = cO
	goto a1
a3:
	d8 = cG
	d9 = d7
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = int64(uint64(d8+d9) >> 1)
	ea = base.I64_div_u_s(A, bO)
	if uint64(ea) < uint64(bO) {
		d8 = bO
		d9 = ea
		goto a5
	}
	cO = base.I32_wrap_i64(bO)
	goto a4
a2:
	cP = 1
	m.StepsLeft = b
	return aE<<(uint(cP)%32) | cP
H:
	bR = 1
	m.StepsLeft = b - 1
	ey = Fn1604(m, aF, bR, bR)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == bR {
		e = aF
		f = ad
		g = N
		h = D
		i = aB
		j = 0
		goto a
	}
	E = ey
	goto I
J:
	cR = *(*int32)(unsafe.Add(a, uint32(E)))
	if cR&16384 != 0 {
		goto a6
	}
	eB = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = ad
	cS = 1
a7:
	*(*int32)(unsafe.Add(a, uint32(E+12))) = cS
	m.StepsLeft = b
	return E
a6:
	*(*int32)(unsafe.Add(a, uint32(E))) = cR&-16744449 | 32768
	cS = ad
	goto a7
L:
	m.StepsLeft = b - 1
	eD = Fn1692(m, c)
	a = m.M
	b = m.StepsLeft
	cT = 1
	eE = m.G1
	if eE == cT {
		e = c
		f = bS
		g = bT
		h = D
		i = aB
		j = cT
		goto a
	}
	bU = eD
	goto M
N:
	cU = 1
	cV = base.I32_div_s(bU>>(uint(cU)%32), int32(4))
	cW = cV << (uint(cU) % 32)
	y = cV
	bV = base.B2i32(1073741823 < uint32(cW))
	O = cW
	goto O
P:
	if bV != 0 {
		eH = *(*int32)(unsafe.Add(a, _consts[32]))
		aG = eH
		goto Q
	}
	aH = y<<2 | 1
	bY = D
	aI = O
	goto V
R:
	bW = 1
	m.StepsLeft = b - 1
	eJ = Fn1604(m, aG, bW, bW)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == bW {
		e = c
		f = y
		g = aG
		h = D
		i = O
		j = 2
		goto a
	}
	P = eJ
	goto S
T:
	cX = *(*int32)(unsafe.Add(a, uint32(P)))
	if cX&16384 != 0 {
		goto a8
	}
	eM = *(*int32)(unsafe.Add(a, uint32(P+16)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = O
	bX = 1
a9:
	cY = P + 12
	*(*int32)(unsafe.Add(a, uint32(cY))) = bX
	cZ = cY
	c0 = bX
	goto U
a8:
	*(*int32)(unsafe.Add(a, uint32(P))) = cX&-16744449 | 32768
	bX = O
	goto a9
W:
	m.StepsLeft = b - 1
	eO = Fn4316(m, c, aH)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		e = c
		f = y
		g = aH
		h = bY
		i = aI
		j = 3
		goto a
	}
	Q = eO
	goto X
Y:
	aJ = bY
	goto Z
aa:
	bZ = 1
	c1 = Q >> (uint(bZ) % 32)
	b0 = base.I32_trunc_sat_f64_u(base.F64_sqrt(base.F64_convert_i32_u(c1)))
	k = (b0-base.B2i32(uint32(c1) < uint32(b0*b0)))<<(uint(bZ)%32) | bZ
	goto ad
ab:
	m.StepsLeft = b - 1
	eT = Fn1696(m, Q)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		e = c
		f = y
		g = Q
		h = aJ
		i = aI
		j = 4
		goto a
	}
	c2 = eT
	goto ac
ae:
	c3 = y - 1
	aK = base.B2i32(1073741823 < uint32(c3))
	ae = c3
	goto af
ag:
	if aK != 0 {
		ag = y
		c4 = aK
		ah = ae
		goto al
	}
	b1 = 1
	af = ae<<(uint(b1)%32) | b1
	aL = y + b1
	goto ah
ai:
	m.StepsLeft = b - 1
	eY = Fn4315(m, k, af)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		e = c
		f = af
		g = k
		h = aL
		i = ae
		j = 5
		goto a
	}
	b2 = eY
	goto aj
am:
	e2 = *(*int32)(unsafe.Add(a, _consts[32]))
	aM = e2
	goto an
ao:
	b3 = 1
	m.StepsLeft = b - 1
	e4 = Fn1604(m, aM, b3, b3)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == b3 {
		e = c
		f = ag
		g = k
		h = aM
		i = ah
		j = 6
		goto a
	}
	B = e4
	goto ap
aq:
	c5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if c5&16384 != 0 {
		goto ba
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(B+16)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = ah
	b4 = 1
bb:
	*(*int32)(unsafe.Add(a, uint32(B+12))) = b4
	b5 = b4
	goto ar
ba:
	*(*int32)(unsafe.Add(a, uint32(B))) = c5&-16744449 | 32768
	b4 = ah
	goto bb
as:
	m.StepsLeft = b - 1
	e9 = Fn4315(m, k, B)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		e = c
		f = ag
		g = k
		h = B
		i = b5
		j = 7
		goto a
	}
	b6 = e9
	goto at
au:
	aN = ag + 1
	c6 = base.B2i32(1073741823 < uint32(aN))
	if 1073741823 < uint32(aN) {
		db = c6
		ai = aN
		b8 = b6
		goto ax
	}
	c7 = c6
	c8 = aN
	goto av
aw:
	da = 1
	aQ = aO<<(uint(da)%32) | da
	F = aO
	l = b7
	goto aE
ay:
	fe = *(*int32)(unsafe.Add(a, _consts[32]))
	aP = fe
	goto az
aA:
	b9 = 1
	m.StepsLeft = b - 1
	fg = Fn1604(m, aP, b9, b9)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == b9 {
		e = c
		f = aP
		g = k
		h = ai
		i = b8
		j = 8
		goto a
	}
	R = fg
	goto aB
aC:
	dc = *(*int32)(unsafe.Add(a, uint32(R)))
	if dc&16384 != 0 {
		goto bc
	}
	fj = *(*int32)(unsafe.Add(a, uint32(R+16)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = ai
	ca = 1
bd:
	*(*int32)(unsafe.Add(a, uint32(R+12))) = ca
	dd = ca
	goto aD
bc:
	*(*int32)(unsafe.Add(a, uint32(R))) = dc&-16744449 | 32768
	ca = ai
	goto bd
aF:
	m.StepsLeft = b - 1
	fl = Fn4316(m, c, aQ)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		e = c
		f = aQ
		g = k
		h = F
		i = l
		j = 9
		goto a
	}
	aR = fl
	goto aG
aH:
	de = 0
	fo = m.G1
	if fo == 2 {
		goto be
	}
	S = aR
	aj = k
	df = de
bf:
	fw = m.G1
	if fw == 2 {
		goto bg
	}
	aS = de
bh:
	fD = m.G1
	dg = 1
	fE = m.G1
	if fE != 0 {
		goto bi
	}
	aT = base.B2i32(S&dg == 0)
bj:
	if aT != 0 {
		goto bk
	}
	dh = dg
bl:
	if dh != 0 {
		goto bm
	}
	s = S
bn:
	fJ = m.G1
	if fJ != 0 {
		goto bo
	}
	aU = base.B2i32(s == 0)
bp:
	fK = m.G1
	if fK == 0 {
		goto bq
	}
br:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(aS == 1) != 0 {
		goto bs
	}
	cd = s
bt:
	fP = m.G1
	if fP == 0 {
		goto bu
	}
	T = cd
h:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(aS == 2) != 0 {
		goto bv
	}
	dk = T
bw:
	fT = m.G1
	if fT == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f3 = m.G1
	if f3 == 1 {
		e = c
		f = aR
		g = k
		h = F
		i = l
		j = 10
		goto a
	}
	aW = aV
	goto aI
be:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 12
	fs = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(cb)))
	fu = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	S = ft
	aj = fv
	df = fu
	goto bf
i:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = cg
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 4
	fZ = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ce
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = cf
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 12
	aV = 0
	goto b
bg:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	aS = fC
	goto bh
bi:
	aT = df
	goto bj
bk:
	dh = fD
	goto bl
bm:
	fF = m.G1
	di = 0
	if base.B2i32(fF == di)|base.B2i32(aS == di) != 0 {
		goto by
	}
	cc = S
bz:
	fI = m.G1
	if fI == 0 {
		goto bA
	}
	s = cc
	goto bn
by:
	m.StepsLeft = b - 1
	fG = Fn4265(m, S, aj, 3697)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		ce = S
		cf = aT
		cg = 0
		goto i
	}
	cc = fG
	goto bz
bA:
	aV = cc
	goto b
bo:
	aU = aT
	goto bp
bq:
	if aU != 0 {
		T = s
		goto h
	}
	if s&2 != 0 {
		T = s
		goto h
	}
	fL = *(*int32)(unsafe.Add(a, uint32(s)))
	if fL&31 != 10 {
		T = s
		goto h
	}
	goto br
bs:
	m.StepsLeft = b - 1
	fN = Fn1671(m, s, aj)
	a = m.M
	b = m.StepsLeft
	dj = 1
	fO = m.G1
	if fO == dj {
		ce = s
		cf = aU
		cg = dj
		goto i
	}
	cd = fN
	goto bt
bu:
	aV = cd
	goto b
bv:
	m.StepsLeft = b - 1
	fR = Fn4296(m, T, aj)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		ce = T
		cf = aU
		cg = 2
		goto i
	}
	dk = fR
	goto bw
bx:
	aV = dk
	goto b
aJ:
	ci = 0
	f5 = m.G1
	if f5 == 2 {
		goto bB
	}
	U = l
	G = aW
	dl = ci
	dm = ci
bC:
	ge = m.G1
	if ge == 2 {
		goto bD
	}
	ak = ci
bE:
	gl = m.G1
	if gl == 0 {
		goto bF
	}
	n = dl
	aY = dm
bG:
	gn = m.G1
	if aY != 0 {
		goto bH
	}
	do = 1
bI:
	if do != 0 {
		goto bJ
	}
	t = U
bK:
	gt = m.G1
	if gt != 0 {
		goto bL
	}
	al = base.B2i32(t == 0)
bM:
	gu = m.G1
	if gu == 0 {
		goto bN
	}
bO:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(ak == 1) != 0 {
		goto bP
	}
	ck = t
bQ:
	gz = m.G1
	if gz == 0 {
		cl = ck
		goto p
	}
	am = ck
j:
	gA = m.G1
	if gA == 0 {
		goto bR
	}
	aZ = am
	a0 = G
bS:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(ak == 2) != 0 {
		goto bT
	}
bU:
	gD = m.G1
	if gD == 0 {
		goto bV
	}
	a1 = aZ
bW:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(ak == 3) != 0 {
		goto bX
	}
	ds = a1
bY:
	cl = ds
p:
	gJ = m.G1
	if gJ == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gT = m.G1
	if gT == 1 {
		e = c
		f = aW
		g = k
		h = F
		i = l
		j = 11
		goto a
	}
	H = dt
	goto aK
bB:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 16
	f9 = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = *(*int32)(unsafe.Add(a, uint32(aX)))
	gb = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	gd = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	U = ga
	G = gd
	dl = gb
	dm = gc
	goto bC
c:
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = a5
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 4
	gP = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a2
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = a4
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 16
	dt = 0
	goto q
bD:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	ak = gk
	goto bE
bF:
	gm = m.G0
	dn = gm - 16
	m.G0 = dn
	n = dn
	aY = base.B2i32(U&1 == 0)
	goto bG
bH:
	do = gn
	goto bI
bJ:
	gp = m.G1
	dp = 0
	if base.B2i32(gp == dp)|base.B2i32(ak == dp) != 0 {
		goto b0
	}
	cj = U
b1:
	gs = m.G1
	if gs == 0 {
		cl = cj
		goto p
	}
	t = cj
	goto bK
b0:
	m.StepsLeft = b - 1
	gq = Fn4271(m, U, G)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		a2 = U
		a3 = G
		a4 = aY
		a5 = 0
		goto c
	}
	cj = gq
	goto b1
bL:
	al = aY
	goto bM
bN:
	if al != 0 {
		am = t
		goto j
	}
	if t&2 != 0 {
		am = t
		goto j
	}
	gv = *(*int32)(unsafe.Add(a, uint32(t)))
	if gv&31 != 10 {
		am = t
		goto j
	}
	goto bO
bP:
	m.StepsLeft = b - 1
	gx = Fn1659(m, t, G)
	a = m.M
	b = m.StepsLeft
	dq = 1
	gy = m.G1
	if gy == dq {
		a2 = t
		a3 = G
		a4 = al
		a5 = dq
		goto c
	}
	ck = gx
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = G
	aZ = n + 12
	a0 = n + 8
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn4236(m, aZ, a0)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		a2 = aZ
		a3 = a0
		a4 = al
		a5 = 2
		goto c
	}
	goto bU
bV:
	gE = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a1 = gF
	goto bW
bX:
	dr = 1
	m.StepsLeft = b - 1
	gH = Fn6978(m, a1, 43, dr, n)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == dr {
		a2 = a1
		a3 = a0
		a4 = al
		a5 = 3
		goto c
	}
	ds = gH
	goto bY
bZ:
	m.G0 = n + 16
	dt = cl
	goto q
aL:
	m.StepsLeft = b - 1
	gV = Fn4266(m, H, H)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		e = c
		f = H
		g = k
		h = F
		i = l
		j = 12
		goto a
	}
	a7 = gV
	goto aM
aN:
	m.StepsLeft = b - 1
	gY = Fn4308(m, a7, c)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		e = c
		f = H
		g = a7
		h = F
		i = l
		j = 13
		goto a
	}
	cm = gY
	goto aO
aP:
	cn = cm
	goto aQ
aR:
	du = g0
	goto aS
aT:
	z = H
	V = a7
	co = cn
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(d == 14) != 0 {
		goto b3
	}
	bi = co
b4:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(d == 15) != 0 {
		goto b5
	}
	Y = bi
b6:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(d == 16) != 0 {
		goto b7
	}
	aw = V
b8:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(d == 17) != 0 {
		goto b9
	}
	bN = z
ca:
	kl = m.G1
	if base.B2i32(kl == 0)|base.B2i32(d == 18) != 0 {
		goto cb
	}
	cF = Y
cc:
	ko = m.G1
	if cF != 0 {
		goto cd
	}
	d5 = 1
ce:
	if d5 == 0 {
		z = bN
		V = aw
		co = cF
		goto b2
	}
	d6 = bN
	goto aU
b3:
	cp = 0
	g3 = m.G1
	if g3 == 2 {
		goto cf
	}
	W = z
	I = z
	dv = cp
	dw = cp
cg:
	hc = m.G1
	if hc == 2 {
		goto ch
	}
	an = cp
ci:
	hj = m.G1
	if hj == 0 {
		goto cj
	}
	o = dv
	a9 = dw
ck:
	hl = m.G1
	if a9 != 0 {
		goto cl
	}
	dy = 1
cm:
	if dy != 0 {
		goto cn
	}
	u = W
co:
	hq = m.G1
	if hq != 0 {
		goto cp
	}
	ao = base.B2i32(u == 0)
cq:
	hr = m.G1
	if hr == 0 {
		goto cr
	}
cs:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(an == 1) != 0 {
		goto ct
	}
	cr = u
cu:
	hw = m.G1
	if hw == 0 {
		cs = cr
		goto r
	}
	ap = cr
k:
	hx = m.G1
	if hx == 0 {
		goto cv
	}
	ba = ap
	bb = I
cw:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(an == 2) != 0 {
		goto cx
	}
cy:
	hA = m.G1
	if hA == 0 {
		goto cz
	}
	bc = ba
cA:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(an == 3) != 0 {
		goto cB
	}
	dC = bc
cC:
	cs = dC
r:
	hG = m.G1
	if hG == 0 {
		goto cD
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hQ = m.G1
	if hQ == 1 {
		e = c
		f = z
		g = V
		h = co
		i = l
		j = 14
		goto a
	}
	bi = dD
	goto b4
cf:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 16
	g7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g8 = *(*int32)(unsafe.Add(a, uint32(a8)))
	g9 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	ha = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	hb = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	W = g8
	I = hb
	dv = g9
	dw = ha
	goto cg
d:
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = bg
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + 4
	hM = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bd
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = bf
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 16
	dD = 0
	goto s
ch:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 4
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	an = hi
	goto ci
cj:
	hk = m.G0
	dx = hk - 16
	m.G0 = dx
	o = dx
	a9 = base.B2i32(W&1 == 0)
	goto ck
cl:
	dy = hl
	goto cm
cn:
	hm = m.G1
	dz = 0
	if base.B2i32(hm == dz)|base.B2i32(an == dz) != 0 {
		goto cE
	}
	cq = W
cF:
	hp = m.G1
	if hp == 0 {
		cs = cq
		goto r
	}
	u = cq
	goto co
cE:
	m.StepsLeft = b - 1
	hn = Fn4271(m, W, I)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		bd = W
		be = I
		bf = a9
		bg = 0
		goto d
	}
	cq = hn
	goto cF
cp:
	ao = a9
	goto cq
cr:
	if ao != 0 {
		ap = u
		goto k
	}
	if u&2 != 0 {
		ap = u
		goto k
	}
	hs = *(*int32)(unsafe.Add(a, uint32(u)))
	if hs&31 != 10 {
		ap = u
		goto k
	}
	goto cs
ct:
	m.StepsLeft = b - 1
	hu = Fn1659(m, u, I)
	a = m.M
	b = m.StepsLeft
	dA = 1
	hv = m.G1
	if hv == dA {
		bd = u
		be = I
		bf = ao
		bg = dA
		goto d
	}
	cr = hu
	goto cu
cv:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = I
	ba = o + 12
	bb = o + 8
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn4236(m, ba, bb)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		bd = ba
		be = bb
		bf = ao
		bg = 2
		goto d
	}
	goto cy
cz:
	hB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bc = hC
	goto cA
cB:
	dB = 1
	m.StepsLeft = b - 1
	hE = Fn6978(m, bc, 43, dB, o)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == dB {
		bd = bc
		be = bb
		bf = ao
		bg = 3
		goto d
	}
	dC = hE
	goto cC
cD:
	m.G0 = o + 16
	dD = cs
	goto s
b5:
	ct = 0
	hS = m.G1
	if hS == 2 {
		goto cG
	}
	X = bi
	J = 3
	dE = ct
	dF = ct
cH:
	h1 = m.G1
	if h1 == 2 {
		goto cI
	}
	aq = ct
cJ:
	h8 = m.G1
	if h8 == 0 {
		goto cK
	}
	p = dE
	bk = dF
cL:
	ia = m.G1
	if bk != 0 {
		goto cM
	}
	dH = 1
cN:
	if dH != 0 {
		goto cO
	}
	v = X
cP:
	ig = m.G1
	if ig != 0 {
		goto cQ
	}
	ar = base.B2i32(v == 0)
cR:
	ih = m.G1
	if ih == 0 {
		goto cS
	}
cT:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(aq == 1) != 0 {
		goto cU
	}
	cv = v
cV:
	im = m.G1
	if im == 0 {
		cw = cv
		goto t
	}
	as = cv
l:
	in = m.G1
	if in == 0 {
		goto cW
	}
	bl = as
	bm = J
cX:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(aq == 2) != 0 {
		goto cY
	}
cZ:
	iq = m.G1
	if iq == 0 {
		goto c0
	}
	bn = bl
c1:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(aq == 3) != 0 {
		goto c2
	}
	dL = bn
c3:
	cw = dL
t:
	iw = m.G1
	if iw == 0 {
		goto c4
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	iG = m.G1
	if iG == 1 {
		e = c
		f = z
		g = V
		h = bi
		i = l
		j = 15
		goto a
	}
	Y = dM
	goto b6
cG:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 16
	hW = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(hW)))
	hX = *(*int32)(unsafe.Add(a, uint32(bj)))
	hY = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	hZ = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	h0 = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	X = hX
	J = h0
	dE = hY
	dF = hZ
	goto cH
e:
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = br
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 4
	iC = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bo
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = bq
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 16
	dM = 0
	goto u
cI:
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 - 4
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	aq = h7
	goto cJ
cK:
	h9 = m.G0
	dG = h9 - 16
	m.G0 = dG
	p = dG
	bk = base.B2i32(X&1 == 0)
	goto cL
cM:
	dH = ia
	goto cN
cO:
	ib = m.G1
	dI = 0
	if base.B2i32(ib == dI)|base.B2i32(aq == dI) != 0 {
		goto c5
	}
	cu = X
c6:
	ie = m.G1
	if ie == 0 {
		cw = cu
		goto t
	}
	v = cu
	goto cP
c5:
	m.StepsLeft = b - 1
	ic = Fn4272(m, X, J)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		bo = X
		bp = J
		bq = bk
		br = 0
		goto e
	}
	cu = ic
	goto c6
cQ:
	ar = bk
	goto cR
cS:
	if ar != 0 {
		as = v
		goto l
	}
	if v&2 != 0 {
		as = v
		goto l
	}
	ii = *(*int32)(unsafe.Add(a, uint32(v)))
	if ii&31 != 10 {
		as = v
		goto l
	}
	goto cT
cU:
	m.StepsLeft = b - 1
	ik = Fn1664(m, v, J)
	a = m.M
	b = m.StepsLeft
	dJ = 1
	il = m.G1
	if il == dJ {
		bo = v
		bp = J
		bq = ar
		br = dJ
		goto e
	}
	cv = ik
	goto cV
cW:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = J
	bl = p + 12
	bm = p + 8
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn4236(m, bl, bm)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		bo = bl
		bp = bm
		bq = ar
		br = 2
		goto e
	}
	goto cZ
c0:
	ir = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(p))) = ir
	is = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bn = is
	goto c1
c2:
	dK = 1
	m.StepsLeft = b - 1
	iu = Fn6978(m, bn, 45, dK, p)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == dK {
		bo = bn
		bp = bm
		bq = ar
		br = 3
		goto e
	}
	dL = iu
	goto c3
c4:
	m.G0 = p + 16
	dM = cw
	goto u
b7:
	cx = 0
	iI = m.G1
	if iI == 2 {
		goto c7
	}
	Z = V
	K = Y
	dN = cx
	dO = cx
c8:
	iR = m.G1
	if iR == 2 {
		goto c9
	}
	at = cx
da:
	iY = m.G1
	if iY == 0 {
		goto db
	}
	q = dN
	bu = dO
dc:
	i0 = m.G1
	if bu != 0 {
		goto dd
	}
	dQ = 1
de:
	if dQ != 0 {
		goto df
	}
	w = Z
dg:
	i5 = m.G1
	if i5 != 0 {
		goto dh
	}
	au = base.B2i32(w == 0)
di:
	i6 = m.G1
	if i6 == 0 {
		goto dj
	}
dk:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(at == 1) != 0 {
		goto dl
	}
	cz = w
dm:
	jb = m.G1
	if jb == 0 {
		cA = cz
		goto v
	}
	av = cz
m:
	jc = m.G1
	if jc == 0 {
		goto dn
	}
	bv = av
	bw = K
do:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(at == 2) != 0 {
		goto dp
	}
dq:
	jf = m.G1
	if jf == 0 {
		goto dr
	}
	bx = bv
ds:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(at == 3) != 0 {
		goto dt
	}
	dU = bx
du:
	cA = dU
v:
	jl = m.G1
	if jl == 0 {
		goto dv
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	jv = m.G1
	if jv == 1 {
		e = c
		f = z
		g = V
		h = Y
		i = l
		j = 16
		goto a
	}
	aw = dV
	goto b8
c7:
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL - 16
	iM = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(iM)))
	iN = *(*int32)(unsafe.Add(a, uint32(bt)))
	iO = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	iP = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	iQ = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	Z = iN
	K = iQ
	dN = iO
	dO = iP
	goto c8
f:
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = bB
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + 4
	jr = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = by
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = bA
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju + 16
	dV = 0
	goto w
c9:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 4
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	at = iX
	goto da
db:
	iZ = m.G0
	dP = iZ - 16
	m.G0 = dP
	q = dP
	bu = base.B2i32(Z&1 == 0)
	goto dc
dd:
	dQ = i0
	goto de
df:
	i1 = m.G1
	dR = 0
	if base.B2i32(i1 == dR)|base.B2i32(at == dR) != 0 {
		goto dw
	}
	cy = Z
dx:
	i4 = m.G1
	if i4 == 0 {
		cA = cy
		goto v
	}
	w = cy
	goto dg
dw:
	m.StepsLeft = b - 1
	i2 = Fn4272(m, Z, K)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == 1 {
		by = Z
		bz = K
		bA = bu
		bB = 0
		goto f
	}
	cy = i2
	goto dx
dh:
	au = bu
	goto di
dj:
	if au != 0 {
		av = w
		goto m
	}
	if w&2 != 0 {
		av = w
		goto m
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if i7&31 != 10 {
		av = w
		goto m
	}
	goto dk
dl:
	m.StepsLeft = b - 1
	i9 = Fn1664(m, w, K)
	a = m.M
	b = m.StepsLeft
	dS = 1
	ja = m.G1
	if ja == dS {
		by = w
		bz = K
		bA = au
		bB = dS
		goto f
	}
	cz = i9
	goto dm
dn:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = K
	bv = q + 12
	bw = q + 8
	goto do
dp:
	m.StepsLeft = b - 1
	Fn4236(m, bv, bw)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		by = bv
		bz = bw
		bA = au
		bB = 2
		goto f
	}
	goto dq
dr:
	jg = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bx = jh
	goto ds
dt:
	dT = 1
	m.StepsLeft = b - 1
	jj = Fn6978(m, bx, 45, dT, q)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == dT {
		by = bx
		bz = bw
		bA = au
		bB = 3
		goto f
	}
	dU = jj
	goto du
dv:
	m.G0 = q + 16
	dV = cA
	goto w
b9:
	cB = 0
	jx = m.G1
	if jx == 2 {
		goto dy
	}
	aa = z
	L = 3
	dW = cB
	dX = cB
dz:
	jG = m.G1
	if jG == 2 {
		goto dA
	}
	ax = cB
dB:
	jN = m.G1
	if jN == 0 {
		goto dC
	}
	r = dW
	bE = dX
dD:
	jP = m.G1
	if bE != 0 {
		goto dE
	}
	dZ = 1
dF:
	if dZ != 0 {
		goto dG
	}
	x = aa
dH:
	jU = m.G1
	if jU != 0 {
		goto dI
	}
	ay = base.B2i32(x == 0)
dJ:
	jV = m.G1
	if jV == 0 {
		goto dK
	}
dL:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(ax == 1) != 0 {
		goto dM
	}
	cD = x
dN:
	j0 = m.G1
	if j0 == 0 {
		cE = cD
		goto x
	}
	az = cD
n:
	j1 = m.G1
	if j1 == 0 {
		goto dO
	}
	bF = az
	bG = L
dP:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(ax == 2) != 0 {
		goto dQ
	}
dR:
	j4 = m.G1
	if j4 == 0 {
		goto dS
	}
	bH = bF
dT:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(ax == 3) != 0 {
		goto dU
	}
	d3 = bH
dV:
	cE = d3
x:
	ka = m.G1
	if ka == 0 {
		goto dW
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	kk = m.G1
	if kk == 1 {
		e = c
		f = z
		g = aw
		h = Y
		i = l
		j = 17
		goto a
	}
	bN = d4
	goto ca
dy:
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA - 16
	jB = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(jB)))
	jC = *(*int32)(unsafe.Add(a, uint32(bD)))
	jD = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	jE = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	jF = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	aa = jC
	L = jF
	dW = jD
	dX = jE
	goto dz
g:
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = bL
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 4
	kg = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bI
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = bK
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 16
	d4 = 0
	goto y
dA:
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ - 4
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	ax = jM
	goto dB
dC:
	jO = m.G0
	dY = jO - 16
	m.G0 = dY
	r = dY
	bE = base.B2i32(aa&1 == 0)
	goto dD
dE:
	dZ = jP
	goto dF
dG:
	jQ = m.G1
	d0 = 0
	if base.B2i32(jQ == d0)|base.B2i32(ax == d0) != 0 {
		goto dX
	}
	cC = aa
dY:
	jT = m.G1
	if jT == 0 {
		cE = cC
		goto x
	}
	x = cC
	goto dH
dX:
	m.StepsLeft = b - 1
	jR = Fn4272(m, aa, L)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		bI = aa
		bJ = L
		bK = bE
		bL = 0
		goto g
	}
	cC = jR
	goto dY
dI:
	ay = bE
	goto dJ
dK:
	if ay != 0 {
		az = x
		goto n
	}
	if x&2 != 0 {
		az = x
		goto n
	}
	jW = *(*int32)(unsafe.Add(a, uint32(x)))
	if jW&31 != 10 {
		az = x
		goto n
	}
	goto dL
dM:
	m.StepsLeft = b - 1
	jY = Fn1664(m, x, L)
	a = m.M
	b = m.StepsLeft
	d1 = 1
	jZ = m.G1
	if jZ == d1 {
		bI = x
		bJ = L
		bK = ay
		bL = d1
		goto g
	}
	cD = jY
	goto dN
dO:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = L
	bF = r + 12
	bG = r + 8
	goto dP
dQ:
	m.StepsLeft = b - 1
	Fn4236(m, bF, bG)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		bI = bF
		bJ = bG
		bK = ay
		bL = 2
		goto g
	}
	goto dR
dS:
	j5 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bH = j6
	goto dT
dU:
	d2 = 1
	m.StepsLeft = b - 1
	j8 = Fn6978(m, bH, 45, d2, r)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == d2 {
		bI = bH
		bJ = bG
		bK = ay
		bL = 3
		goto g
	}
	d3 = j8
	goto dV
dW:
	m.G0 = r + 16
	d4 = cE
	goto y
cb:
	m.StepsLeft = b - 1
	km = Fn4308(m, aw, c)
	a = m.M
	b = m.StepsLeft
	kn = m.G1
	if kn == 1 {
		e = c
		f = bN
		g = aw
		h = Y
		i = l
		j = 18
		goto a
	}
	cF = km
	goto cc
cd:
	d5 = ko
	goto ce
aV:
	m.StepsLeft = b
	return d6
}
func Fn1769(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, dg, dh, di, dj, dk, x, dl, dm, dn, do, dp, dq, dr, d, bE int32
	var ak, bF, O, P, bG, ds, dt, du, dv, dw, dx, dy, e, dz, dA, bH int32
	var bI, dB, dC, Q, al, y, dD, bJ, bK, dE, dF, c, dG, am, dH, dI int32
	var dJ, dK, dL, a5, dM, dN, dO, z, a6, a7, dP, dQ, dR, dS, dT, dU int32
	var dV, a8, dW, bL, dX, dY, A, dZ, a9, d0, ba, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, an, bU, d1, bb, d2, d3, bV, d4, d5, bW, bX, bY, bZ int32
	var d6, d7, d8, d9, ea, eb, bc, ec, ed, ee, b0, b1, ef, ao, eg, b2 int32
	var bd, eh, ei, ej, b3, be, b4, bf, b5, b6, b7, ap, bg, aq, n, ek int32
	var el, bh, bi, em, en, ar, eo, b8, b9, ca, as, o, t, ep, cb, cc int32
	var cd, bj, eq, er, es, ce, at, et, eu, ev, au, ew, cf, ex, ey, ez int32
	var cg, B, av, eA, ch, ci, eB, cj, ck, aw, bk, eC, eD, eE, cl, q int32
	var R, eF, eG, bl, bm, eH, eI, S, C, u, eJ, eK, ax, eL, bn, cm int32
	var bo, eM, bp, eN, eO, eP, eQ, eR, cn, eS, eT, co, cp, eU, eV, eW int32
	var eX, eY, eZ, e0, cq, e1, e2, cr, e3, ay, az, e4, e5, cs, aA, e6 int32
	var ct, e7, e8, cu, bq, e9, fa, fb, fc, fd, fe, ff, cv, fg, fh, fi int32
	var cw, fj, r, fk, fl, cx, fm, cy, F, aB, fn, aC, fo, fp, aD, T int32
	var U, fq, fr, fs, aE, ft, cz, fu, cA, cB, G, aF, aG, aH, cC, fv int32
	var cD, br, bs, V, W, aI, fw, cE, cF, X, aJ, aK, fx, bt, cG, p int32
	var cH, cI, aL, H, fy, aM, cJ, aN, aO, fz, bu, bv, cK, cL, bw, I int32
	var fA, bx, fB, fC, fD, fE, fF, cM, fG, fH, cN, cO, fI, fJ, fK, fL int32
	var fM, fN, fO, cP, fP, fQ, cQ, fR, aP, aQ, fS, fT, cR, aR, fU, cS int32
	var fV, fW, cT, by, fX, fY, fZ, f0, f1, f2, f3, cU, f4, f5, f6, cV int32
	var f7, s, f8, f9, cW, ga, cX, J, aS, gb, aT, gc, gd, aU, Y, Z int32
	var ge, gf, gg, aV, gh, gi, cY, K, aW, aX, aY, cZ, gj, c0, bz, aZ int32
	var aa, ab, a0, gk, D, bA, c1, c2, c3, c4, ac, L, ad, ae, af, gl int32
	var c5, v, c6, ag, ah, ai, gm, N, gn, gp, bB, gq, gr, gs, bC, gt int32
	var c7, c8, c9, da, db, gu, gv, dc, a1, aj, a2, a3, a4, gw, dd, gx int32
	var gy, de, gz, gA, bD, gB, gC, gD, f, g, h, i, j, k, l, gE int32
	var gF, gG, gH, gI, gJ, E, gK, gL, gM int32
	var df, gN int64
	w = 0
	dg = m.G1
	if dg == 2 {
		goto v
	}
	d = l0
	bE = w
	ak = w
	bF = w
	O = w
	P = w
	bG = w
w:
	ds = m.G1
	if ds == 2 {
		goto x
	}
	e = w
y:
	dz = m.G1
	if dz == 0 {
		goto z
	}
	Q = bE
	al = bF
	y = bG
A:
	dD = m.G1
	bJ = 0
	if base.B2i32(dD == bJ)|base.B2i32(e == bJ) != 0 {
		goto B
	}
	c = al
C:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(e == 1) != 0 {
		goto D
	}
	ao = Q
E:
	eg = m.G1
	if eg == 0 {
		goto F
	}
	bd = ak
G:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(e == 2) != 0 {
		goto H
	}
I:
	ej = m.G1
	if ej == 0 {
		goto J
	}
	ap = ao
	bg = bd
	aq = O
	n = P
K:
	ek = m.G1
	if ek == 0 {
		goto L
	}
	bi = ap
M:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(e == 3) != 0 {
		goto N
	}
O:
	ar = bi
c:
	eo = m.G1
	if eo == 0 {
		goto P
	}
	as = ar
	o = bg
	t = aq
Q:
	ep = m.G1
	if ep == 0 {
		goto R
	}
	bj = as
S:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(e == 4) != 0 {
		goto T
	}
U:
	es = m.G1
	if es == 0 {
		goto V
	}
	at = bj
W:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(e == 5) != 0 {
		goto X
	}
Y:
	ev = m.G1
	if ev == 0 {
		S = at
		C = o
		u = t
		goto b
	}
	au = at
Z:
	ew = m.G1
	if au != 0 {
		goto aa
	}
	cf = 1
ab:
	if cf != 0 {
		goto ac
	}
ad:
	ez = m.G1
	if ez == 0 {
		goto ae
	}
	B = au
	av = t
af:
	eA = m.G1
	if eA == 0 {
		goto ag
	}
	bk = av
ah:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(e == 7) != 0 {
		goto ai
	}
	cl = B
aj:
	q = cl
	R = bk
ak:
	eF = m.G1
	if eF == 0 {
		goto al
	}
	bm = o
am:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(e == 8) != 0 {
		goto an
	}
ao:
	S = q
	C = bm
	u = R
b:
	eJ = m.G1
	if eJ == 0 {
		goto ap
	}
	ax = S
aq:
	eL = m.G1
	if eL == 0 {
		goto ar
	}
	bo = ax
as:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(e == 9) != 0 {
		goto at
	}
	r = C
au:
	fk = m.G1
	if fk == 0 {
		goto av
	}
	F = bo
	aB = u
aw:
	fn = m.G1
	if fn == 0 {
		goto ax
	}
	aD = r
	T = aB
	U = n
ay:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(e == 10) != 0 {
		goto az
	}
	aE = aD
aA:
	ft = m.G1
	if ft == 0 {
		goto aB
	}
	cA = F
	cB = aE
aC:
	G = cA
	aF = cB
	aG = T
	aH = U
d:
	if G != 0 {
		goto aD
	}
	cC = d + 16
aE:
	fv = m.G1
	if fv != 0 {
		goto aF
	}
	cD = cC
aG:
	br = G
	bs = aF
	V = aG
	W = aH
	aI = cD
i:
	fw = m.G1
	if fw == 0 {
		goto aH
	}
	X = aI
	aJ = br
	aK = bs
aI:
	fx = m.G1
	if fx == 0 {
		goto aJ
	}
	cG = aK
aK:
	p = X
	cH = aJ
	cI = cG
	aL = V
	H = W
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = m.G1
	if fy == 0 {
		goto aM
	}
	aN = cH
	aO = cI
aN:
	fz = m.G1
	if fz == 0 {
		goto aO
	}
	bw = aN
	I = aL
aP:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(e == 11) != 0 {
		goto aQ
	}
	s = aO
aR:
	f8 = m.G1
	if f8 == 0 {
		goto aS
	}
	J = bw
	aS = H
aT:
	gb = m.G1
	if gb == 0 {
		goto aU
	}
	aU = s
	Y = I
	Z = aS
aV:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(e == 12) != 0 {
		goto aW
	}
	aV = aU
aX:
	gh = m.G1
	if gh == 0 {
		goto aY
	}
	cY = J
aZ:
	K = cY
	aW = aV
	aX = Y
	aY = Z
e:
	if K != 0 {
		goto a0
	}
	cZ = p + 16
a1:
	gj = m.G1
	if gj != 0 {
		goto a2
	}
	c0 = cZ
a3:
	bz = K
	aZ = aW
	aa = aX
	ab = aY
	a0 = c0
j:
	gk = m.G1
	if gk == 0 {
		goto a4
	}
	c2 = a0
	c3 = bz
	c4 = aZ
a5:
	ac = c2
	L = c3
	ad = c4
	ae = aa
	af = ab
f:
	gl = m.G1
	if L != 0 {
		goto a6
	}
	c5 = 1
a7:
	if c5 == 0 {
		c7 = ac
		c8 = L
		c9 = ad
		da = ae
		db = af
		goto a8
	}
	v = ac
	c6 = L
	ag = ad
	ah = ae
	ai = af
a9:
	gm = m.G1
	if gm == 0 {
		goto ba
	}
	bB = c6
bb:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(e == 13) != 0 {
		goto bc
	}
	bC = bB
bd:
	gt = m.G1
	if gt == 0 {
		a1 = v
		aj = bC
		a2 = ag
		a3 = ah
		a4 = ai
		goto k
	}
	c7 = v
	c8 = bC
	c9 = ag
	da = ah
	db = ai
a8:
	gu = m.G1
	if gu == 0 {
		goto be
	}
	dc = c8
bf:
	a1 = c7
	aj = dc
	a2 = c9
	a3 = da
	a4 = db
k:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(e == 14) != 0 {
		goto bg
	}
	de = a1
bh:
	gz = m.G1
	if gz == 0 {
		goto bi
	}
	bD = de
bj:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(e == 15) != 0 {
		goto bk
	}
bl:
	gD = m.G1
	if gD == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 28
	dk = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(x)))
	dm = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(x)+12))
	do = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(x)+20))
	dq = *(*int32)(unsafe.Add(a, uint32(x)+24))
	dr = *(*int32)(unsafe.Add(a, uint32(x)+8))
	d = dl
	bE = dm
	ak = dr
	bF = dn
	O = do
	P = dp
	bG = dq
	goto w
a:
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = l
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 4
	gJ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(E))) = f
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = y
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 28
	m.StepsLeft = b
	return 0
x:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	e = dy
	goto y
z:
	dA = m.G0
	bH = 16
	bI = dA - bH
	m.G0 = bI
	dB = *(*int32)(unsafe.Add(a, uint32(d)))
	dC = *(*int32)(unsafe.Add(a, _consts[33]))
	Q = dC
	al = int32(uint32(dB&65536) >> (uint(bH) % 32))
	y = bI
	goto A
B:
	bK = 0
	m.StepsLeft = b - 1
	dE = Fn1756(m, 2, Q, al, bK)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		f = d
		g = Q
		h = ak
		i = al
		j = O
		k = P
		l = bK
		goto a
	}
	c = dE
	goto C
D:
	am = 0
	dH = m.G1
	if dH == 2 {
		goto bn
	}
	z = am
	a6 = am
	a7 = am
bo:
	dP = m.G1
	if dP == 2 {
		goto bp
	}
	a8 = am
bq:
	dW = m.G1
	bL = 0
	if base.B2i32(dW == bL)|base.B2i32(a8 == bL) != 0 {
		goto br
	}
	A = a7
bs:
	dZ = m.G1
	if dZ == 0 {
		goto bt
	}
	a9 = a6
bu:
	d0 = m.G1
	if d0 == 0 {
		goto bv
	}
	an = z
	bU = a9
bw:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(a8 == 1) != 0 {
		goto bx
	}
	bV = an
by:
	d4 = m.G1
	if d4 == 0 {
		goto bz
	}
l:
	d5 = m.G1
	if d5 == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	b1 = 1
	ef = m.G1
	if ef == b1 {
		f = d
		g = Q
		h = ak
		i = c
		j = O
		k = P
		l = b1
		goto a
	}
	ao = b0
	goto E
bn:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 12
	dL = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(a5)))
	dN = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	z = dM
	a6 = dN
	a7 = dO
	goto bo
n:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = bZ
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bW
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = bY
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 12
	b0 = 0
	goto m
bp:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	a8 = dV
	goto bq
br:
	m.StepsLeft = b - 1
	dX = Fn2944(m, 16)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		bW = z
		bX = a6
		bY = a7
		bZ = 0
		goto n
	}
	A = dX
	goto bs
bt:
	df = 0
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = df
	*(*int64)(unsafe.Add(a, uint32(A))) = df
	a9 = base.B2i32(z <= 0)
	goto bu
bv:
	if a9 != 0 {
		goto l
	}
	ba = 2
	bM = 3
	bN = int32(uint32(z) >> (uint(bM) % 32))
	bO = bN | int32(uint32(int32(uint32(z)>>(uint(ba)%32))|z|bN)>>(uint(ba)%32))
	bP = 4
	bQ = bO | int32(uint32(bO)>>(uint(bP)%32))
	bR = bQ | int32(uint32(bQ)>>8)
	bS = int32(uint32(bR) >> 16)
	bT = (bR|bS)<<(uint(ba)%32) + bP
	*(*int32)(unsafe.Add(a, uint32(A))) = bT
	an = bT << (uint(bM) % 32)
	bU = bS
	goto bw
bx:
	bb = 1
	m.StepsLeft = b - 1
	d2 = Fn2827(m, bb, an)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == bb {
		bW = an
		bX = bU
		bY = A
		bZ = bb
		goto n
	}
	bV = d2
	goto by
bz:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bV
	goto l
bA:
	b0 = A
	goto m
F:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 10
	b2 = c + 32
	*(*int32)(unsafe.Add(a, uint32(b2))) = ao
	bd = b2
	goto G
H:
	m.StepsLeft = b - 1
	Fn1755(m, c)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		f = d
		g = ao
		h = bd
		i = c
		j = O
		k = P
		l = 2
		goto a
	}
	goto I
J:
	b3 = c & 3
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if c == 0 {
		bf = be
		goto o
	}
	if b3 != 0 {
		bf = be
		goto o
	}
	b4 = be | 8192
	*(*int32)(unsafe.Add(a, uint32(c))) = b4
	bf = b4
o:
	b5 = 80
	b6 = c + b5
	b7 = d + b5
	gN = *(*int64)(unsafe.Add(a, uint32(b7)))
	*(*int64)(unsafe.Add(a, uint32(b6))) = gN
	ap = base.B2i32(bf&8223 != 8194)
	bg = b6
	aq = b3
	n = b7
	goto K
L:
	if ap != 0 {
		ar = ap
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+68))) = d
	el = base.B2i32(d == 0)
	if d == 0 {
		ar = el
		goto c
	}
	bh = d & 3
	if bh != 0 {
		ar = bh
		goto c
	}
	bi = bh
	goto M
N:
	m.StepsLeft = b - 1
	Fn2819(m, c, d)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		f = d
		g = bi
		h = bg
		i = c
		j = aq
		k = n
		l = 3
		goto a
	}
	goto O
P:
	b8 = d + 4
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = c
	ca = 0
	as = base.B2i32(c == ca) | base.B2i32(aq != ca)
	o = b9
	t = base.B2i32(d != b9)
	goto Q
R:
	if t != 0 {
		au = as
		goto Z
	}
	cb = 0
	cc = base.B2i32(as == cb)
	if cc != cb {
		bj = cc
		goto S
	}
	cd = c + 4
	*(*int32)(unsafe.Add(a, uint32(cd))) = c
	S = cd
	C = o
	u = t
	goto b
T:
	m.StepsLeft = b - 1
	Fn2819(m, d, c)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		f = d
		g = bj
		h = o
		i = c
		j = t
		k = n
		l = 4
		goto a
	}
	goto U
V:
	ce = c + 4
	*(*int32)(unsafe.Add(a, uint32(ce))) = c
	at = ce
	goto W
X:
	m.StepsLeft = b - 1
	Fn2819(m, c, c)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		f = d
		g = at
		h = o
		i = c
		j = t
		k = n
		l = 5
		goto a
	}
	goto Y
aa:
	cf = ew
	goto ab
ac:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(e == 6) != 0 {
		goto bB
	}
bC:
	goto ad
bB:
	m.StepsLeft = b - 1
	Fn2819(m, d, c)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		f = d
		g = au
		h = o
		i = c
		j = t
		k = n
		l = 6
		goto a
	}
	goto bC
ae:
	cg = *(*int32)(unsafe.Add(a, uint32(o+4)))
	B = cg
	av = base.B2i32(cg == 0)
	goto af
ag:
	if av != 0 {
		aw = av
		goto g
	}
	ch = B & 3
	if ch != 0 {
		aw = ch
		goto g
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	eB = base.B2i32(ci&32 == 0)
	if ci&32 == 0 {
		aw = eB
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(B+68)))
	ck = base.B2i32(cj == o)
	if cj == o {
		q = B
		R = ck
		goto ak
	}
	aw = ck
g:
	bk = aw
	goto ah
ai:
	m.StepsLeft = b - 1
	eD = Fn1769(m, o)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		f = d
		g = B
		h = o
		i = c
		j = bk
		k = n
		l = 7
		goto a
	}
	cl = eD
	goto aj
al:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = q
	eG = base.B2i32(q == 0)
	if q == 0 {
		S = q
		C = eG
		u = R
		goto b
	}
	bl = q & 3
	if bl != 0 {
		S = q
		C = bl
		u = R
		goto b
	}
	bm = bl
	goto am
an:
	m.StepsLeft = b - 1
	Fn2819(m, c, q)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		f = d
		g = q
		h = bm
		i = c
		j = R
		k = n
		l = 8
		goto a
	}
	goto ao
ap:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ax = base.B2i32(eK&1 == 0)
	goto aq
ar:
	if ax == 0 {
		goto bD
	}
	cm = ax
bE:
	br = cm
	bs = C
	V = u
	W = n
	aI = d + 16
	goto i
bF:
	bo = bn
	goto as
bD:
	bn = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if bn != 0 {
		goto bF
	}
	cm = bn
	goto bE
at:
	bp = 0
	eN = m.G1
	if eN == 2 {
		goto bG
	}
	co = bp
	cp = bp
bH:
	eU = m.G1
	if eU == 2 {
		goto bI
	}
	cq = bp
bJ:
	e1 = m.G1
	if e1 == 0 {
		goto bK
	}
	ay = co
	az = cp
bL:
	e4 = m.G1
	if e4 == 0 {
		goto bM
	}
	aA = ay
bN:
	e6 = m.G1
	ct = 0
	if base.B2i32(e6 == ct)|base.B2i32(cq == ct) != 0 {
		goto bO
	}
	cu = aA
bP:
	bq = cu
p:
	e9 = m.G1
	if e9 == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fj = m.G1
	if fj == 1 {
		f = d
		g = bo
		h = C
		i = c
		j = u
		k = n
		l = 9
		goto a
	}
	r = cw
	goto au
bG:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 8
	eR = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(cn)))
	eT = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	co = eS
	cp = eT
	goto bH
bR:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = 0
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 4
	ff = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = aA
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = az
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 8
	cw = 0
	goto q
bI:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	cq = e0
	goto bJ
bK:
	e2 = m.G0
	cr = e2 - 16
	m.G0 = cr
	e3 = *(*int32)(unsafe.Add(a, _consts[34]))
	ay = e3
	az = cr
	goto bL
bM:
	if ay == 0 {
		goto bS
	}
	e5 = *(*int32)(unsafe.Add(a, _consts[35]))
	if e5 == 0 {
		bq = ay
		goto p
	}
	cs = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = cs
	aA = cs
	goto bN
bS:
	bq = 18637072
	goto p
bO:
	m.StepsLeft = b - 1
	e7 = Fn7216(m, aA)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		goto bR
	}
	cu = e7
	goto bP
bQ:
	m.G0 = az + 16
	cw = bq
	goto q
av:
	if r == 0 {
		goto r
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(r+72))))
	if fl != 0 {
		goto r
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(r+73))))
	if cx == 0 {
		br = cx
		bs = r
		V = u
		W = n
		aI = d + 16
		goto i
	}
r:
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	cy = 0
	F = cy
	aB = base.B2i32(fm&1 == cy)
	goto aw
ax:
	if aB != 0 {
		G = F
		aF = r
		aG = aB
		aH = n
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d+96)))
	fo = base.B2i32(aC == 0)
	if aC == 0 {
		G = F
		aF = r
		aG = aC
		aH = fo
		goto d
	}
	fp = *(*int32)(unsafe.Add(a, uint32(r)))
	aD = fp
	T = aC
	U = y + 8
	goto ay
az:
	m.StepsLeft = b - 1
	fr = Fn5818(m, T, aD, U)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		f = d
		g = F
		h = aD
		i = c
		j = T
		k = U
		l = 10
		goto a
	}
	aE = fr
	goto aA
aB:
	cz = base.B2i32(aE == 0)
	if aE == 0 {
		G = F
		aF = cz
		aG = T
		aH = U
		goto d
	}
	fu = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cA = fu
	cB = cz
	goto aC
aD:
	cC = G
	goto aE
aF:
	cD = d
	goto aG
aH:
	cE = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	cF = base.B2i32(cE == 0)
	X = cE
	aJ = cF
	aK = cF
	goto aI
aJ:
	if aK != 0 {
		ac = X
		L = aJ
		ad = aK
		ae = V
		af = W
		goto f
	}
	bt = X & 3
	if bt != 0 {
		ac = X
		L = aJ
		ad = bt
		ae = V
		af = W
		goto f
	}
	cG = bt
	goto aK
aM:
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	cJ = base.B2i32(aM&31 != 28)
	if aM&31 != 28 {
		v = p
		c6 = aM
		ag = cJ
		ah = aL
		ai = H
		goto a9
	}
	aN = base.B2i32(aM&65536 == 0)
	aO = cJ
	goto aN
aO:
	if aN == 0 {
		goto bT
	}
	cK = aN
	cL = aL
bU:
	bz = cK
	aZ = aO
	aa = cL
	ab = H
	a0 = p + 16
	goto j
bV:
	bw = bv
	I = bu
	goto aP
bT:
	bu = p + 96
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if bv != 0 {
		goto bV
	}
	cK = bv
	cL = bu
	goto bU
aQ:
	bx = 0
	fB = m.G1
	if fB == 2 {
		goto bW
	}
	cN = bx
	cO = bx
bX:
	fI = m.G1
	if fI == 2 {
		goto bY
	}
	cP = bx
bZ:
	fP = m.G1
	if fP == 0 {
		goto b0
	}
	aP = cN
	aQ = cO
b1:
	fS = m.G1
	if fS == 0 {
		goto b2
	}
	aR = aP
b3:
	fU = m.G1
	cS = 0
	if base.B2i32(fU == cS)|base.B2i32(cP == cS) != 0 {
		goto b4
	}
	cT = aR
b5:
	by = cT
s:
	fX = m.G1
	if fX == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	f7 = m.G1
	if f7 == 1 {
		f = p
		g = bw
		h = aO
		i = c
		j = I
		k = H
		l = 11
		goto a
	}
	s = cV
	goto aR
bW:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 8
	fF = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = *(*int32)(unsafe.Add(a, uint32(cM)))
	fH = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	cN = fG
	cO = fH
	goto bX
b7:
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = 0
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 4
	f3 = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = aR
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = aQ
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 8
	cV = 0
	goto t
bY:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	cP = fO
	goto bZ
b0:
	fQ = m.G0
	cQ = fQ - 16
	m.G0 = cQ
	fR = *(*int32)(unsafe.Add(a, _consts[34]))
	aP = fR
	aQ = cQ
	goto b1
b2:
	if aP == 0 {
		goto b8
	}
	fT = *(*int32)(unsafe.Add(a, _consts[35]))
	if fT == 0 {
		by = aP
		goto s
	}
	cR = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = cR
	aR = cR
	goto b3
b8:
	by = 18637072
	goto s
b4:
	m.StepsLeft = b - 1
	fV = Fn7216(m, aR)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		goto b7
	}
	cT = fV
	goto b5
b6:
	m.G0 = aQ + 16
	cV = by
	goto t
aS:
	if s == 0 {
		goto u
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(s+72))))
	if f9 != 0 {
		goto u
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(s+73))))
	if cW == 0 {
		bz = cW
		aZ = s
		aa = I
		ab = H
		a0 = p + 16
		goto j
	}
u:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	cX = 0
	J = cX
	aS = base.B2i32(ga&1 == cX)
	goto aT
aU:
	if aS != 0 {
		K = J
		aW = s
		aX = I
		aY = aS
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(I)))
	gc = base.B2i32(aT == 0)
	if aT == 0 {
		K = J
		aW = s
		aX = aT
		aY = gc
		goto e
	}
	gd = *(*int32)(unsafe.Add(a, uint32(s)))
	aU = gd
	Y = aT
	Z = y + 12
	goto aV
aW:
	m.StepsLeft = b - 1
	gf = Fn5818(m, Y, aU, Z)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		f = p
		g = J
		h = aU
		i = c
		j = Y
		k = Z
		l = 12
		goto a
	}
	aV = gf
	goto aX
aY:
	if aV == 0 {
		K = J
		aW = aV
		aX = Y
		aY = Z
		goto e
	}
	gi = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cY = gi
	goto aZ
a0:
	cZ = K
	goto a1
a2:
	c0 = p
	goto a3
a4:
	D = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	bA = base.B2i32(D == 0)
	if D == 0 {
		ac = D
		L = bA
		ad = aZ
		ae = aa
		af = ab
		goto f
	}
	c1 = base.B2i32(D&3 == 0)
	if D&3 == 0 {
		p = D
		cH = bA
		cI = c1
		aL = aa
		H = ab
		goto aL
	}
	c2 = D
	c3 = bA
	c4 = c1
	goto a5
a6:
	c5 = gl
	goto a7
ba:
	N = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if N == 0 {
		goto h
	}
	if N&3 != 0 {
		goto h
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	if gn&32 == 0 {
		goto h
	}
	gp = *(*int32)(unsafe.Add(a, uint32(N+68)))
	if gp == v {
		a1 = v
		aj = N
		a2 = ag
		a3 = ah
		a4 = ai
		goto k
	}
h:
	bB = N
	goto bb
bc:
	m.StepsLeft = b - 1
	gr = Fn1769(m, v)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		f = v
		g = bB
		h = ag
		i = c
		j = ah
		k = ai
		l = 13
		goto a
	}
	bC = gr
	goto bd
be:
	gv = *(*int32)(unsafe.Add(a, _consts[33]))
	dc = gv
	goto bf
bg:
	dd = 1
	m.StepsLeft = b - 1
	gx = Fn1754(m, c, aj, dd)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == dd {
		f = a1
		g = aj
		h = a2
		i = c
		j = a3
		k = a4
		l = 14
		goto a
	}
	de = gx
	goto bh
bi:
	gA = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bD = gA
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn1755(m, bD)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		f = bD
		g = aj
		h = a2
		i = c
		j = a3
		k = a4
		l = 15
		goto a
	}
	goto bl
bm:
	m.G0 = y + 16
	m.StepsLeft = b
	return c
}
func Fn1774(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, fV, fW, fX, fY, fZ, D, f0, f1, f2, f3, f4, f5, f6, f7, f8 int32
	var t, u, W, ds, aj, dt, P, z, v, f9, ga, gb, gc, gd, ge, gf int32
	var d, gg, du, dv, bM, c, gh, dw, aL, gi, gj, gk, gl, gm, ak, gn int32
	var gp, gq, gr, gs, Q, al, dx, dy, dz, gt, gu, gv, gw, gx, gy, gz int32
	var aM, gA, gB, dA, dB, am, aN, an, gC, dC, gD, dD, gE, gF, aO, gG int32
	var gH, gI, aP, bN, gJ, X, gK, gL, dE, gM, bO, gN, dF, gO, gP, gQ int32
	var dG, gR, bP, gS, dH, aQ, gT, bQ, bR, bS, gU, gV, gW, gX, gY, gZ int32
	var ao, g0, g1, g2, dI, g3, bT, g4, g5, ap, dJ, g6, g7, g8, g9, ha int32
	var hb, dK, hc, hd, aR, bU, he, hf, hg, hh, hi, hj, hk, hl, dL, dM int32
	var bV, hm, hn, dN, ho, hp, hq, hr, hs, ht, hu, dO, hv, hw, hx, dP int32
	var dQ, hy, w, hz, bW, hA, bX, dR, aS, dS, dT, dU, aT, hB, bY, aq int32
	var hC, bZ, dV, hD, hE, b0, dW, hF, hG, b1, dX, hH, hI, dY, aU, hJ int32
	var b2, b3, dZ, ar, aV, hK, d0, b4, hL, d1, b5, aW, b6, aX, b7, b8 int32
	var b9, hM, hN, hO, A, E, y, p, ca, aY, hP, cb, hQ, d2, cc, hR int32
	var cd, hS, hT, hU, hV, hW, d3, hX, hY, d4, d5, hZ, h0, h1, h2, h3 int32
	var h4, h5, d6, h6, h7, d7, h8, aZ, a0, h9, ia, d8, a1, ib, d9, ic int32
	var id, ea, ce, ie, ig, ih, ii, ij, ik, il, eb, im, in, io, ec, ip int32
	var F, iq, ir, is, it, ed, Y, a2, iu, cf, iv, a3, as, at, iw, ix int32
	var iy, a4, iz, ee, iA, ef, eg, Z, a5, a6, a7, iB, eh, ei, ej, ek int32
	var a8, R, S, a9, iC, ba, iD, el, cg, iE, em, ch, iF, en, eo, ep int32
	var bb, iG, ci, au, iH, cj, eq, iI, iJ, ck, er, iK, iL, cl, es, iM int32
	var iN, et, bc, iO, cm, eu, av, aw, bd, iP, aa, iQ, iR, iS, iT, iU int32
	var ab, iV, iW, iX, iY, iZ, i0, B, ev, cn, co, ew, cp, i1, i2, i3 int32
	var i4, i5, i6, i7, cq, i8, i9, ex, ja, cr, ax, jb, ey, cs, jc, ez int32
	var jd, je, ac, jf, jg, jh, eA, ji, ad, ct, jj, eB, jk, be, cu, cv int32
	var jl, jm, eC, jn, eD, jo, jp, eE, ay, eF, jq, eG, cw, jr, eH, eI int32
	var eJ, eK, eL, js, jt, ju, jv, jw, jx, ae, jy, jz, jA, eM, jB, cx int32
	var jC, eN, bf, cy, jD, jE, jF, I, J, bg, cz, af, K, q, r, jG int32
	var eO, eP, eQ, bh, az, jH, bi, jI, jJ, jK, jL, jM, bj, jN, jO, jP int32
	var jQ, bk, eR, eS, eT, jR, jS, jT, jU, jV, jW, jX, cA, jY, jZ, cB int32
	var bl, bm, cC, j0, eU, j1, j2, bn, j3, j4, eV, eW, j5, j6, eX, j7 int32
	var eY, eZ, j8, e0, e1, j9, ka, kb, kc, kd, ke, bo, kf, kg, kh, e2 int32
	var ki, cD, kj, bp, kk, cE, aA, kl, cF, e3, km, kn, cG, e4, ko, kp int32
	var cH, e5, kq, kr, e6, bq, ks, cI, cJ, br, cK, kt, ku, kv, C, s int32
	var x, cL, kw, kx, ky, o, kz, kA, aB, kB, e7, kC, kD, kE, cM, kF int32
	var cN, kG, T, kH, kI, kJ, G, kK, kL, kM, bs, L, kN, bt, kO, cO int32
	var aC, kP, cP, e8, kQ, kR, cQ, e9, kS, kT, cR, fa, kU, kV, fb, bu int32
	var kW, cS, fc, U, kX, kY, kZ, fd, k0, k1, k2, k3, k4, bv, k5, k6 int32
	var k7, k8, bw, V, bx, fe, k9, la, lb, lc, ld, le, lf, cT, lg, lh int32
	var ff, aD, li, fg, lj, lk, ll, lm, cU, ln, lo, fh, cV, lp, lq, fi int32
	var lr, ls, fj, fk, fl, lt, lu, lv, lw, lx, ly, by, lz, lA, lB, lC int32
	var lD, lE, aE, lF, fm, lG, lH, lI, cW, lJ, bz, lK, bA, lL, lM, lN int32
	var fn, fo, fp, fq, cX, fr, fs, ft, fu, lO, fv, aF, bB, N, cY, cZ int32
	var c0, c1, lP, bC, lQ, c2, aG, lR, c3, fw, lS, lT, c4, fx, lU, lV int32
	var c5, fy, lW, lX, fz, bD, c6, c7, fA, lY, lZ, ag, fB, aH, bE, l3 int32
	var fC, c8, l4, fD, c9, bF, da, l5, l6, l7, fE, ah, db, dc, bG, dd int32
	var de, df, l8, bH, l9, dg, aI, ma, dh, fF, mb, mc, di, fG, md, me int32
	var dj, fH, mf, mg, fI, bI, dk, dl, fJ, mh, mi, ai, bJ, mj, mk, ml int32
	var fK, aJ, fL, dm, fM, fN, fO, fP, mm, bK, mn, dn, aK, mo, do, fQ int32
	var mp, mq, dp, fR, mr, ms, dq, fS, mt, mu, fT, bL, mv, dr, fU, mw int32
	var mx, my, e, f, g, h, i, j, k, l, n, mz, mA, mB, mC, mD int32
	var mE, H, mF, mG, mH int32
	_ = lq
	O = 0
	fV = m.G1
	if fV == 2 {
		goto P
	}
	t = l0
	u = l1
	W = l2
	ds = O
	aj = O
	dt = O
	P = O
	z = O
	v = O
Q:
	f9 = m.G1
	if f9 == 2 {
		goto R
	}
	d = O
S:
	gg = m.G1
	if gg == 0 {
		goto T
	}
	bM = ds
	c = dt
U:
	gh = m.G1
	dw = 0
	if base.B2i32(gh == dw)|base.B2i32(d == dw) != 0 {
		goto V
	}
	bT = bM
W:
	g4 = m.G1
	g5 = m.G1
	if g5 != 0 {
		goto X
	}
	ap = base.B2i32(bT == 0)
Y:
	if ap != 0 {
		goto Z
	}
	dJ = 1
aa:
	if dJ != 0 {
		goto ab
	}
	I = t
	J = u
	bg = W
	cz = ap
	af = aj
	K = P
	q = z
	r = v
ac:
	jG = m.G1
	if jG == 0 {
		goto ad
	}
	bh = bg
	az = cz
ae:
	jH = m.G1
	if base.B2i32(jH == 0)|base.B2i32(d == 7) != 0 {
		goto af
	}
	cD = I
ag:
	kj = m.G1
	if kj == 0 {
		goto ah
	}
	br = cD
	cK = J
ai:
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(d == 8) != 0 {
		goto aj
	}
ak:
	kv = m.G1
	if kv == 0 {
		goto al
	}
	C = br
	s = cK
	x = bh
	cL = az
am:
	kw = m.G1
	if base.B2i32(kw == 0)|base.B2i32(d == 9) != 0 {
		goto an
	}
	o = cL
ao:
	kz = m.G1
	if kz == 0 {
		goto ap
	}
	aB = af
aq:
	kB = m.G1
	if aB != 0 {
		goto ar
	}
	e7 = 1
as:
	if e7 != 0 {
		goto at
	}
	cN = aB
au:
	kG = m.G1
	if kG != 0 {
		goto av
	}
	T = o + 4
aw:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(d == 11) != 0 {
		goto ax
	}
	G = cN
ay:
	kK = m.G1
	if kK == 0 {
		goto az
	}
aA:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(d == 12) != 0 {
		goto aB
	}
aC:
	bs = G
	L = T
f:
	kN = m.G1
	if kN == 0 {
		goto aD
	}
	U = bs
aE:
	kX = m.G1
	if base.B2i32(kX == 0)|base.B2i32(d == 13) != 0 {
		goto aF
	}
aG:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(d == 14) != 0 {
		goto aH
	}
aI:
	lD = m.G1
	if lD == 0 {
		goto aJ
	}
	aE = C
aK:
	lF = m.G1
	if aE != 0 {
		goto aL
	}
	fm = 1
aM:
	if fm != 0 {
		goto aN
	}
	bz = aE
aO:
	lK = m.G1
	if lK != 0 {
		goto aP
	}
	bA = c + 108
aQ:
	lL = m.G1
	if base.B2i32(lL == 0)|base.B2i32(d == 16) != 0 {
		goto aR
	}
	fn = bz
aS:
	fo = fn
	fp = bA
	fq = x
	cX = o
	fr = U
	fs = L
	ft = q
	fu = r
aT:
	lO = m.G1
	if lO == 0 {
		goto aU
	}
	fv = fo
	aF = fp
	bB = fq
	N = cX
	cY = fr
	cZ = fs
	c0 = ft
	c1 = fu
aV:
	lP = m.G1
	if lP == 0 {
		goto aW
	}
	bF = fv
	da = aF
aX:
	l5 = m.G1
	if base.B2i32(l5 == 0)|base.B2i32(d == 17) != 0 {
		goto aY
	}
aZ:
	l7 = m.G1
	if l7 == 0 {
		goto a0
	}
	fE = bF
	ah = da
	db = bB
	dc = N
	bG = cY
	dd = cZ
	de = c0
	df = c1
a1:
	l8 = m.G1
	if l8 == 0 {
		goto a2
	}
	bJ = fE
a3:
	mj = m.G1
	if base.B2i32(mj == 0)|base.B2i32(d == 18) != 0 {
		goto a4
	}
a5:
	ml = m.G1
	if ml == 0 {
		goto a6
	}
	fK = bJ
	aJ = ah
	fL = db
	dm = dc
	fM = bG
	fN = dd
	fO = de
	fP = df
a7:
	mm = m.G1
	if mm == 0 {
		goto a8
	}
a9:
	mw = m.G1
	if base.B2i32(mw == 0)|base.B2i32(d == 19) != 0 {
		goto ba
	}
bb:
	my = m.G1
	if my == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 36
	fZ = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f0 = *(*int32)(unsafe.Add(a, uint32(D)))
	f1 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	f3 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	f4 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	f5 = *(*int32)(unsafe.Add(a, uint32(D)+24))
	f6 = *(*int32)(unsafe.Add(a, uint32(D)+28))
	f7 = *(*int32)(unsafe.Add(a, uint32(D)+32))
	f8 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	t = f0
	u = f8
	W = f1
	ds = f2
	aj = f3
	dt = f4
	P = f5
	z = f6
	v = f7
	goto Q
a:
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = n
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD + 4
	mE = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(H))) = e
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = l
	mF = m.G2
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = mH + 36
	m.StepsLeft = b
	return 0
R:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 4
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	d = gf
	goto S
T:
	du = m.G0
	dv = du - 112
	m.G0 = dv
	bM = du
	c = dv
	goto U
V:
	aL = 0
	gi = m.G1
	if gi == 2 {
		goto bd
	}
	Q = t
	al = u
	dx = aL
	dy = aL
	dz = aL
be:
	gt = m.G1
	if gt == 2 {
		goto bf
	}
	aM = aL
bg:
	gA = m.G1
	if gA == 0 {
		goto bh
	}
	am = dx
	aN = dy
	an = dz
bi:
	gC = m.G1
	if aN != 0 {
		goto bj
	}
	dC = 1
bk:
	if dC == 0 {
		aQ = am
		goto g
	}
	gD = m.G1
	dD = 0
	if base.B2i32(gD == dD)|base.B2i32(aM == dD) != 0 {
		goto bl
	}
	aO = aN
bm:
	gG = m.G1
	if gG == 0 {
		goto bn
	}
	aP = am
	bN = aO
bo:
	gJ = m.G1
	if gJ == 0 {
		goto bp
	}
	X = aP
bq:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(aM == 1) != 0 {
		goto br
	}
	bO = bN
bs:
	gN = m.G1
	if bO != 0 {
		goto bt
	}
	dF = 1
bu:
	if dF == 0 {
		bP = X
		goto k
	}
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(aM == 2) != 0 {
		goto bv
	}
	dG = Q
bw:
	gR = m.G1
	if dG|gR == 0 {
		aQ = X
		goto g
	}
	bP = X
k:
	gS = m.G1
	if gS != 0 {
		goto bx
	}
	dH = 6
by:
	aQ = dH
g:
	gT = m.G1
	if gT == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	g3 = m.G1
	if g3 == 1 {
		e = t
		f = u
		g = W
		h = bM
		i = aj
		j = P
		k = z
		l = v
		n = 0
		goto a
	}
	bT = dI
	goto W
bd:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 20
	gm = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(gm)))
	gn = *(*int32)(unsafe.Add(a, uint32(ak)))
	gp = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	gq = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	gs = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	Q = gn
	al = gs
	dx = gp
	dy = gq
	dz = gr
	goto be
h:
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = bS
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 4
	gZ = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = Q
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bR
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = an
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 20
	dI = 0
	goto l
bf:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 4
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	aM = gz
	goto bg
bh:
	gB = m.G0
	dA = gB - 16
	m.G0 = dA
	dB = 0
	am = dB
	aN = base.B2i32(Q == dB)
	an = dA
	goto bi
bj:
	dC = gC
	goto bk
bl:
	m.StepsLeft = b - 1
	gE = Fn6901(m, Q, al, an)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		bQ = am
		bR = aN
		bS = 0
		goto h
	}
	aO = gE
	goto bm
bn:
	gH = base.B2i32(aO == 0)
	if aO == 0 {
		aQ = am
		goto g
	}
	gI = *(*int32)(unsafe.Add(a, uint32(an)+8))
	aP = base.B2i32(gI != 10)
	bN = gH
	goto bo
bp:
	if aP != 0 {
		bP = aP
		goto k
	}
	X = 0
	goto bq
br:
	m.StepsLeft = b - 1
	gL = Fn6882(m, Q, al, 0)
	a = m.M
	b = m.StepsLeft
	dE = 1
	gM = m.G1
	if gM == dE {
		bQ = X
		bR = bN
		bS = dE
		goto h
	}
	bO = gL
	goto bs
bt:
	dF = gN
	goto bu
bv:
	m.StepsLeft = b - 1
	gP = Fn6880(m, Q, al)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		bQ = X
		bR = bO
		bS = 2
		goto h
	}
	dG = gP
	goto bw
bx:
	dH = bP
	goto by
bz:
	m.G0 = an + 16
	dI = aQ
	goto l
X:
	ap = bT
	goto Y
Z:
	dJ = g4
	goto aa
ab:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(d == 1) != 0 {
		goto bA
	}
	w = ap
bB:
	hz = m.G1
	if hz != 0 {
		goto bC
	}
	bW = base.B2i32(w == 0)
bD:
	hA = m.G1
	if hA == 0 {
		goto bE
	}
	aW = t
	b6 = u
	aX = W
	b7 = w
	b8 = bW
	b9 = P
bF:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(d == 2) != 0 {
		goto bG
	}
bH:
	hO = m.G1
	if hO == 0 {
		goto bI
	}
	A = aW
	E = b6
	y = aX
	p = b7
	ca = b8
	aY = b9
bJ:
	hP = m.G1
	if hP != 0 {
		goto bK
	}
	cb = base.B2i32(ca&65536 == 0)
bL:
	hQ = m.G1
	if hQ == 0 {
		goto bM
	}
	cc = cb
bN:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(d == 3) != 0 {
		goto bO
	}
	F = aY
bP:
	iq = m.G1
	if iq == 0 {
		goto bQ
	}
	Y = cc
	a2 = z
bR:
	iu = m.G1
	if iu == 0 {
		goto bS
	}
	a3 = F
	as = a2
	at = v
bT:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(d == 4) != 0 {
		goto bU
	}
	a4 = a3
bV:
	iz = m.G1
	if iz == 0 {
		goto bW
	}
	ef = Y
	eg = a4
bX:
	Z = ef
	a5 = eg
	a6 = as
	a7 = at
i:
	iB = m.G1
	if iB != 0 {
		goto bY
	}
	eh = p + 16
	if Z != 0 {
		goto bZ
	}
	ei = eh
b0:
	ej = eh
	ek = ei
b1:
	a8 = ej
	R = a6
	S = a7
	a9 = ek
m:
	iC = m.G1
	if iC == 0 {
		goto b2
	}
	av = E
	aw = a9
	bd = a8
b3:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(d == 5) != 0 {
		goto b4
	}
	cx = p
b5:
	jC = m.G1
	if jC == 0 {
		goto b6
	}
	bf = A
	cy = cx
b7:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(d == 6) != 0 {
		goto b8
	}
b9:
	jF = m.G1
	if jF == 0 {
		goto ca
	}
	I = bf
	J = av
	bg = y
	cz = cy
	af = aw
	K = bd
	q = R
	r = S
	goto ac
bA:
	g7 = m.G1
	if g7 == 2 {
		goto cb
	}
	aR = t
	bU = u
cc:
	he = m.G1
	hf = m.G1
	if hf == 2 {
		goto cd
	}
	dL = 0
ce:
	if base.B2i32(he == 0)|base.B2i32(dL == 0) != 0 {
		goto cf
	}
	dN = aR
cg:
	ho = m.G1
	if ho == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dQ = 1
	hy = m.G1
	if hy == dQ {
		e = t
		f = u
		g = W
		h = ap
		i = aj
		j = P
		k = z
		l = v
		n = dQ
		goto a
	}
	w = dP
	goto bB
cb:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 8
	hb = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(hb)))
	hc = *(*int32)(unsafe.Add(a, uint32(dK)))
	hd = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	aR = hc
	bU = hd
	goto cc
ci:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = bV
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	hu = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = aR
	*(*int32)(unsafe.Add(a, uint32(dO)+4)) = bU
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 8
	dP = 0
	goto n
cd:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 4
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	dL = hl
	goto ce
cf:
	dM = 1
	bV = 0
	m.StepsLeft = b - 1
	hm = Fn6891(m, aR, bU, dM, bV, bV)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == dM {
		goto ci
	}
	dN = hm
	goto cg
ch:
	dP = dN
	goto n
bC:
	bW = aj
	goto bD
bE:
	if bW != 0 {
		aS = P
		goto o
	}
	if w&3 != 0 {
		aS = P
		goto o
	}
	bX = *(*int32)(unsafe.Add(a, uint32(w)))
	dR = base.B2i32(bX&31 == 2)
	if bX&31 == 2 {
		A = t
		E = u
		y = W
		p = w
		ca = bX
		aY = dR
		goto bJ
	}
	aS = dR
o:
	dS = *(*int32)(unsafe.Add(a, _consts[36]))
	dT = *(*int32)(unsafe.Add(a, _consts[37]))
	dU = base.B2i32(dT == t)
	if dT == t {
		fv = t
		aF = u
		bB = dS
		N = w
		cY = dU
		cZ = aS
		c0 = z
		c1 = v
		goto aV
	}
	aT = 0
	hB = m.G0
	bY = hB - 16
	if 174 < uint32(u) {
		goto cj
	}
	aq = u
ck:
	if aq == 0 {
		b2 = aT
		goto p
	}
	hC = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(hC) <= uint32(aq) {
		b2 = aT
		goto p
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = bZ
	dV = bZ + 20
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+16))))
	if hD&1 == 0 {
		goto cl
	}
	b0 = dV
cm:
	dW = int32(uint32(aq) >> 9)
	hF = *(*int32)(unsafe.Add(a, uint32(b0)))
	if uint32(hF) <= uint32(dW) {
		aU = aT
		goto q
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b0+4)))
	b1 = *(*int32)(unsafe.Add(a, uint32(hG+dW<<2)))
	if b1 == 0 {
		aU = aT
		goto q
	}
	dX = b1 + 20
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(b1+16))))
	if hH&1 != 0 {
		goto cn
	}
	hI = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = hI
co:
	aU = dY + aq&511<<3 + 8
q:
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = bY + 12
	if aU == 0 {
		goto cp
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	b2 = hJ
p:
	b3 = b2
cq:
	if w == 0 {
		goto r
	}
	if w&3 != 0 {
		goto r
	}
	ar = w + 4
d:
	aV = *(*int32)(unsafe.Add(a, uint32(ar)))
	if aV == 0 {
		goto cr
	}
	hK = int32(*(*uint16)(unsafe.Add(a, uint32(aV))))
	if hK&8220 != 0 {
		goto cs
	}
	d1 = aV
ct:
	b5 = d1
cu:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b5
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b3
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = t
	aW = c + 48
	b6 = b3
	aX = dS
	b7 = b5
	b8 = dU
	b9 = aS
	goto bF
cj:
	aq = int32(uint32(u) >> 4)
	goto ck
cl:
	hE = *(*int32)(unsafe.Add(a, uint32(dV)))
	b0 = hE
	goto cm
cn:
	dY = dX
	goto co
cp:
	b3 = 0
	goto cq
r:
	switch w {
	case 0:
		ar = 18652948
		goto d
	default:
	case 2:
		goto cv
	case 6:
		goto cw
	}
	if w&1 != 0 {
		goto cx
	}
	dZ = 18654428
cy:
	ar = dZ
	goto d
cw:
	ar = 18652944
	goto d
cv:
	ar = 18652940
	goto d
cx:
	dZ = 18652876
	goto cy
cr:
	b5 = 0
	goto cu
cs:
	d0 = aV
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d0+20)))
	hL = int32(*(*uint16)(unsafe.Add(a, uint32(b4))))
	if hL&8220 != 0 {
		d0 = b4
		goto cz
	}
	d1 = b4
	goto ct
bG:
	m.StepsLeft = b - 1
	Fn2345(m, aX, 16942204, aW)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		e = aW
		f = b6
		g = aX
		h = b7
		i = b8
		j = b9
		k = z
		l = v
		n = 2
		goto a
	}
	goto bH
bI:
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	cb = ca
	goto bL
bM:
	if cb == 0 {
		goto cA
	}
cB:
	a8 = aY
	R = z
	S = v
	a9 = p + 16
	goto m
cC:
	cc = d2
	goto bN
cA:
	d2 = *(*int32)(unsafe.Add(a, uint32(p+96)))
	if d2 != 0 {
		goto cC
	}
	goto cB
bO:
	cd = 0
	hS = m.G1
	if hS == 2 {
		goto cD
	}
	d4 = cd
	d5 = cd
cE:
	hZ = m.G1
	if hZ == 2 {
		goto cF
	}
	d6 = cd
cG:
	h6 = m.G1
	if h6 == 0 {
		goto cH
	}
	aZ = d4
	a0 = d5
cI:
	h9 = m.G1
	if h9 == 0 {
		goto cJ
	}
	a1 = aZ
cK:
	ib = m.G1
	d9 = 0
	if base.B2i32(ib == d9)|base.B2i32(d6 == d9) != 0 {
		goto cL
	}
	ea = a1
cM:
	ce = ea
s:
	ie = m.G1
	if ie == 0 {
		goto cN
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ip = m.G1
	if ip == 1 {
		e = A
		f = E
		g = y
		h = p
		i = cc
		j = aY
		k = z
		l = v
		n = 3
		goto a
	}
	F = ec
	goto bP
cD:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 8
	hW = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(hW)))
	hX = *(*int32)(unsafe.Add(a, uint32(d3)))
	hY = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	d4 = hX
	d5 = hY
	goto cE
cO:
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = 0
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 4
	il = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = a1
	*(*int32)(unsafe.Add(a, uint32(eb)+4)) = a0
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 8
	ec = 0
	goto t
cF:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 4
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	d6 = h5
	goto cG
cH:
	h7 = m.G0
	d7 = h7 - 16
	m.G0 = d7
	h8 = *(*int32)(unsafe.Add(a, _consts[34]))
	aZ = h8
	a0 = d7
	goto cI
cJ:
	if aZ == 0 {
		goto cP
	}
	ia = *(*int32)(unsafe.Add(a, _consts[35]))
	if ia == 0 {
		ce = aZ
		goto s
	}
	d8 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = d8
	a1 = d8
	goto cK
cP:
	ce = 18637072
	goto s
cL:
	m.StepsLeft = b - 1
	ic = Fn7216(m, a1)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		goto cO
	}
	ea = ic
	goto cM
cN:
	m.G0 = a0 + 16
	ec = ce
	goto t
bQ:
	if F == 0 {
		goto u
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(F+72))))
	if ir != 0 {
		goto u
	}
	is = int32(*(*uint8)(unsafe.Add(a, uint32(F+73))))
	if is == 0 {
		a8 = F
		R = z
		S = v
		a9 = p + 16
		goto m
	}
u:
	it = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	ed = 0
	Y = ed
	a2 = base.B2i32(it&1 == ed)
	goto bR
bS:
	if a2 != 0 {
		Z = Y
		a5 = F
		a6 = a2
		a7 = v
		goto i
	}
	cf = *(*int32)(unsafe.Add(a, uint32(p+96)))
	if cf == 0 {
		Z = Y
		a5 = F
		a6 = cf
		a7 = v
		goto i
	}
	iv = *(*int32)(unsafe.Add(a, uint32(F)))
	a3 = iv
	as = cf
	at = c + 108
	goto bT
bU:
	m.StepsLeft = b - 1
	ix = Fn5818(m, as, a3, at)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		e = A
		f = E
		g = y
		h = p
		i = Y
		j = a3
		k = as
		l = at
		n = 4
		goto a
	}
	a4 = ix
	goto bV
bW:
	ee = base.B2i32(a4 == 0)
	if a4 == 0 {
		Z = Y
		a5 = ee
		a6 = as
		a7 = at
		goto i
	}
	iA = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ef = iA
	eg = ee
	goto bX
bY:
	ej = a5
	ek = Z
	goto b1
bZ:
	ei = Z
	goto b0
b2:
	ba = *(*int32)(unsafe.Add(a, uint32(a9+4)))
	if ba == 0 {
		goto cQ
	}
	iD = int32(*(*uint16)(unsafe.Add(a, uint32(ba))))
	if iD&8220 != 0 {
		goto cR
	}
	em = ba
cS:
	ch = em
cT:
	iF = base.B2i32(ch == y)
	if ch == y {
		fo = A
		fp = E
		fq = y
		cX = p
		fr = iF
		fs = a8
		ft = R
		fu = S
		goto aT
	}
	en = *(*int32)(unsafe.Add(a, _consts[36]))
	eo = *(*int32)(unsafe.Add(a, _consts[37]))
	ep = base.B2i32(eo == A)
	if eo == A {
		fE = A
		ah = E
		db = y
		dc = p
		bG = en
		dd = ep
		de = R
		df = S
		goto a1
	}
	bb = 0
	iG = m.G0
	ci = iG - 16
	if 174 < uint32(E) {
		goto cU
	}
	au = E
cV:
	if au == 0 {
		cm = bb
		goto v
	}
	iH = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(iH) <= uint32(au) {
		cm = bb
		goto v
	}
	cj = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = cj
	eq = cj + 20
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(cj+16))))
	if iI&1 == 0 {
		goto cW
	}
	ck = eq
cX:
	er = int32(uint32(au) >> 9)
	iK = *(*int32)(unsafe.Add(a, uint32(ck)))
	if uint32(iK) <= uint32(er) {
		bc = bb
		goto w
	}
	iL = *(*int32)(unsafe.Add(a, uint32(ck+4)))
	cl = *(*int32)(unsafe.Add(a, uint32(iL+er<<2)))
	if cl == 0 {
		bc = bb
		goto w
	}
	es = cl + 20
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(cl+16))))
	if iM&1 != 0 {
		goto cY
	}
	iN = *(*int32)(unsafe.Add(a, uint32(es)))
	et = iN
cZ:
	bc = et + au&511<<3 + 8
w:
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = ci + 12
	if bc == 0 {
		goto c0
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bc+4)))
	cm = iO
v:
	eu = cm
c1:
	av = eu
	aw = en
	bd = ep
	goto b3
cQ:
	ch = 0
	goto cT
cR:
	el = ba
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = *(*int32)(unsafe.Add(a, uint32(el+20)))
	iE = int32(*(*uint16)(unsafe.Add(a, uint32(cg))))
	if iE&8220 != 0 {
		el = cg
		goto c2
	}
	em = cg
	goto cS
cU:
	au = int32(uint32(E) >> 4)
	goto cV
cW:
	iJ = *(*int32)(unsafe.Add(a, uint32(eq)))
	ck = iJ
	goto cX
cY:
	et = es
	goto cZ
c0:
	eu = 0
	goto c1
b4:
	aa = 0
	iQ = m.G1
	if iQ == 2 {
		goto c3
	}
	B = p
	ev = aa
	cn = aa
	co = aa
	ew = aa
	cp = aa
c4:
	i1 = m.G1
	if i1 == 2 {
		goto c5
	}
	cq = aa
c6:
	i8 = m.G1
	if i8 == 0 {
		goto c7
	}
	cr = ev
	ax = ew
c8:
	jb = m.G1
	if jb == 0 {
		goto c9
	}
	cs = cr
da:
	jc = m.G1
	ez = 0
	if base.B2i32(jc == ez)|base.B2i32(cq == ez) != 0 {
		goto db
	}
	ac = cs
dc:
	jf = m.G1
	if jf == 0 {
		goto dd
	}
	ad = cn
	ct = co
de:
	jj = m.G1
	if jj == 0 {
		goto df
	}
	be = ac
	cu = ct
	cv = cp
dg:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(cq == 1) != 0 {
		goto dh
	}
	eD = be
di:
	jo = m.G1
	if jo == 0 {
		goto dj
	}
	eE = ad
dk:
	ay = eE
j:
	if ay != 0 {
		goto dl
	}
	eF = B + 16
dm:
	jq = m.G1
	if jq != 0 {
		goto dn
	}
	eG = eF
do:
	cw = eG
x:
	jr = m.G1
	if jr == 0 {
		goto dp
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	jB = m.G1
	if jB == 1 {
		e = A
		f = av
		g = y
		h = p
		i = aw
		j = bd
		k = R
		l = S
		n = 5
		goto a
	}
	cx = eM
	goto b5
c3:
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT - 24
	iU = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(iU)))
	iV = *(*int32)(unsafe.Add(a, uint32(ab)))
	iW = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	iX = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	iY = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	iZ = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	i0 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	B = iV
	ev = i0
	cn = iW
	co = iY
	ew = iX
	cp = iZ
	goto c4
z:
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = eL
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 4
	jx = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = B
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = eH
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = eI
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = eJ
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = eK
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA + 24
	eM = 0
	goto y
c5:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 4
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	cq = i7
	goto c6
c7:
	i9 = m.G0
	ex = i9 - 16
	m.G0 = ex
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	cr = base.B2i32(ja&1 == 0)
	ax = ex
	goto c8
c9:
	if cr == 0 {
		goto dq
	}
dr:
	cw = B + 16
	goto x
ds:
	cs = ey
	goto da
dq:
	ey = *(*int32)(unsafe.Add(a, uint32(B+96)))
	if ey != 0 {
		goto ds
	}
	goto dr
db:
	m.StepsLeft = b - 1
	jd = Fn1704(m)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		eH = cs
		eI = cn
		eJ = co
		eK = cp
		eL = 0
		goto z
	}
	ac = jd
	goto dc
dd:
	if ac == 0 {
		goto A
	}
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(ac+72))))
	if jg != 0 {
		goto A
	}
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(ac+73))))
	if jh == 0 {
		cw = B + 16
		goto x
	}
A:
	eA = 0
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	ad = eA
	ct = base.B2i32(ji&1 == eA)
	goto de
df:
	if ct != 0 {
		ay = ad
		goto j
	}
	eB = *(*int32)(unsafe.Add(a, uint32(B+96)))
	if eB == 0 {
		ay = ad
		goto j
	}
	jk = *(*int32)(unsafe.Add(a, uint32(ac)))
	be = jk
	cu = eB
	cv = ax + 12
	goto dg
dh:
	m.StepsLeft = b - 1
	jm = Fn5818(m, cu, be, cv)
	a = m.M
	b = m.StepsLeft
	eC = 1
	jn = m.G1
	if jn == eC {
		eH = be
		eI = ad
		eJ = cu
		eK = cv
		eL = eC
		goto z
	}
	eD = jm
	goto di
dj:
	if eD == 0 {
		ay = ad
		goto j
	}
	jp = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	eE = jp
	goto dk
dl:
	eF = ay
	goto dm
dn:
	eG = B
	goto do
dp:
	m.G0 = ax + 16
	eM = cw
	goto y
b6:
	eN = *(*int32)(unsafe.Add(a, uint32(cx+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = eN
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = A
	bf = c + 80
	cy = eN
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn2345(m, aw, 16942485, bf)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		e = bf
		f = av
		g = y
		h = cy
		i = aw
		j = bd
		k = R
		l = S
		n = 6
		goto a
	}
	goto b9
ca:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	if bg != 0 {
		C = I
		s = J
		x = bg
		cL = cz
		goto am
	}
	eO = *(*int32)(unsafe.Add(a, _consts[1]))
	eP = *(*int32)(unsafe.Add(a, _consts[37]))
	eQ = base.B2i32(eP == I)
	if eP == I {
		fK = I
		aJ = J
		fL = eQ
		dm = eO
		fM = af
		fN = K
		fO = q
		fP = r
		goto a7
	}
	bh = eQ
	az = eO
	goto ae
af:
	bi = 0
	jI = m.G1
	if jI == 2 {
		goto dt
	}
	bk = I
	eR = bi
	eS = bi
	eT = bi
du:
	jR = m.G1
	if jR == 2 {
		goto dv
	}
	cA = bi
dw:
	jY = m.G1
	if jY == 0 {
		goto dx
	}
	bl = eR
	bm = eS
	cC = eT
dy:
	j0 = m.G1
	eU = 0
	if base.B2i32(j0 == eU)|base.B2i32(cA == eU) != 0 {
		goto dz
	}
	bn = bk
dA:
	j3 = m.G1
	j4 = m.G1
	if j4 != 0 {
		goto dB
	}
	eV = base.B2i32(bn == 2)
dC:
	if eV != 0 {
		goto dD
	}
	eW = 1
dE:
	if eW != 0 {
		goto dF
	}
	eZ = bl
dG:
	j8 = m.G1
	if j8 == 0 {
		goto dH
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ki = m.G1
	if ki == 1 {
		e = I
		f = J
		g = bh
		h = az
		i = af
		j = K
		k = q
		l = r
		n = 7
		goto a
	}
	cD = e2
	goto ag
dt:
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL - 16
	jM = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(jM)))
	jN = *(*int32)(unsafe.Add(a, uint32(bj)))
	jO = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	jP = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	jQ = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	bk = jN
	eR = jQ
	eS = jO
	eT = jP
	goto du
C:
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = e1
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 4
	ke = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = e0
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = cC
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = bl
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 16
	e2 = 0
	goto B
dv:
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU - 4
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	cA = jX
	goto dw
dx:
	jZ = m.G0
	cB = jZ - 16
	m.G0 = cB
	bl = 2
	bm = cB + 15
	cC = cB
	goto dy
dz:
	m.StepsLeft = b - 1
	j1 = Fn6783(m, bk, bm, 3956)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		e0 = bk
		e1 = 0
		goto C
	}
	bn = j1
	goto dA
dB:
	eV = bm
	goto dC
dD:
	eW = j3
	goto dE
dF:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(cA == 1) != 0 {
		goto dI
	}
	eY = bl
dJ:
	eZ = eY
	goto dG
dI:
	m.StepsLeft = b - 1
	j6 = Fn5914(m, bn)
	a = m.M
	b = m.StepsLeft
	eX = 1
	j7 = m.G1
	if j7 == eX {
		e0 = bn
		e1 = eX
		goto C
	}
	eY = j6
	goto dJ
dH:
	m.G0 = cC + 16
	e2 = eZ
	goto B
ah:
	bp = 0
	kk = m.G0
	cE = kk - 16
	if 174 < uint32(J) {
		goto dK
	}
	aA = J
dL:
	if aA == 0 {
		cI = bp
		goto D
	}
	kl = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(kl) <= uint32(aA) {
		cI = bp
		goto D
	}
	cF = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(cE)+12)) = cF
	e3 = cF + 20
	km = int32(*(*uint8)(unsafe.Add(a, uint32(cF+16))))
	if km&1 == 0 {
		goto dM
	}
	cG = e3
dN:
	e4 = int32(uint32(aA) >> 9)
	ko = *(*int32)(unsafe.Add(a, uint32(cG)))
	if uint32(ko) <= uint32(e4) {
		bq = bp
		goto E
	}
	kp = *(*int32)(unsafe.Add(a, uint32(cG+4)))
	cH = *(*int32)(unsafe.Add(a, uint32(kp+e4<<2)))
	if cH == 0 {
		bq = bp
		goto E
	}
	e5 = cH + 20
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(cH+16))))
	if kq&1 != 0 {
		goto dO
	}
	kr = *(*int32)(unsafe.Add(a, uint32(e5)))
	e6 = kr
dP:
	bq = e6 + aA&511<<3 + 8
E:
	*(*int32)(unsafe.Add(a, uint32(cE)+8)) = cE + 12
	if bq == 0 {
		goto dQ
	}
	ks = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	cI = ks
D:
	cJ = cI
dR:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cJ
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cD
	br = c + 16
	cK = cJ
	goto ai
dK:
	aA = int32(uint32(J) >> 4)
	goto dL
dM:
	kn = *(*int32)(unsafe.Add(a, uint32(e3)))
	cG = kn
	goto dN
dO:
	e6 = e5
	goto dP
dQ:
	cJ = 0
	goto dR
aj:
	m.StepsLeft = b - 1
	Fn2345(m, az, 16945305, br)
	a = m.M
	b = m.StepsLeft
	ku = m.G1
	if ku == 1 {
		e = br
		f = cK
		g = bh
		h = az
		i = af
		j = K
		k = q
		l = r
		n = 8
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.StepsLeft = b - 1
	kx = Fn1758(m, x, 0)
	a = m.M
	b = m.StepsLeft
	ky = m.G1
	if ky == 1 {
		e = C
		f = s
		g = x
		h = cL
		i = af
		j = K
		k = q
		l = r
		n = 9
		goto a
	}
	o = kx
	goto ao
ap:
	kA = *(*int32)(unsafe.Add(a, uint32(o)))
	aB = base.B2i32(kA&31 != 2)
	goto aq
ar:
	e7 = kB
	goto as
at:
	kC = m.G1
	if base.B2i32(kC == 0)|base.B2i32(d == 10) != 0 {
		goto dS
	}
	cM = aB
dT:
	kF = m.G1
	if kF == 0 {
		bs = cM
		L = K
		goto f
	}
	cN = cM
	goto au
dS:
	m.StepsLeft = b - 1
	kD = Fn1769(m, o)
	a = m.M
	b = m.StepsLeft
	kE = m.G1
	if kE == 1 {
		e = C
		f = s
		g = x
		h = o
		i = aB
		j = K
		k = q
		l = r
		n = 10
		goto a
	}
	cM = kD
	goto dT
av:
	T = K
	goto aw
ax:
	m.StepsLeft = b - 1
	kI = Fn1771(m, o)
	a = m.M
	b = m.StepsLeft
	kJ = m.G1
	if kJ == 1 {
		e = C
		f = s
		g = x
		h = o
		i = cN
		j = T
		k = q
		l = r
		n = 11
		goto a
	}
	G = kI
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(T))) = G
	if G == 0 {
		bs = G
		L = T
		goto f
	}
	if G&3 != 0 {
		bs = G
		L = T
		goto f
	}
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn2819(m, o, G)
	a = m.M
	b = m.StepsLeft
	kM = m.G1
	if kM == 1 {
		e = C
		f = s
		g = x
		h = o
		i = G
		j = T
		k = q
		l = r
		n = 12
		goto a
	}
	goto aC
aD:
	bt = 0
	kO = m.G0
	cO = kO - 16
	if 174 < uint32(s) {
		goto dU
	}
	aC = s
dV:
	if aC == 0 {
		cS = bt
		goto F
	}
	kP = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(kP) <= uint32(aC) {
		cS = bt
		goto F
	}
	cP = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = cP
	e8 = cP + 20
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP+16))))
	if kQ&1 == 0 {
		goto dW
	}
	cQ = e8
dX:
	e9 = int32(uint32(aC) >> 9)
	kS = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if uint32(kS) <= uint32(e9) {
		bu = bt
		goto G
	}
	kT = *(*int32)(unsafe.Add(a, uint32(cQ+4)))
	cR = *(*int32)(unsafe.Add(a, uint32(kT+e9<<2)))
	if cR == 0 {
		bu = bt
		goto G
	}
	fa = cR + 20
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(cR+16))))
	if kU&1 != 0 {
		goto dY
	}
	kV = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = kV
dZ:
	bu = fb + aC&511<<3 + 8
G:
	*(*int32)(unsafe.Add(a, uint32(cO)+8)) = cO + 12
	if bu == 0 {
		goto d0
	}
	kW = *(*int32)(unsafe.Add(a, uint32(bu+4)))
	cS = kW
F:
	fc = cS
d1:
	U = fc
	goto aE
dU:
	aC = int32(uint32(s) >> 4)
	goto dV
dW:
	kR = *(*int32)(unsafe.Add(a, uint32(e8)))
	cQ = kR
	goto dX
dY:
	fb = fa
	goto dZ
d0:
	fc = 0
	goto d1
aF:
	m.StepsLeft = b - 1
	Fn6786(m, o, C, U)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == 1 {
		e = C
		f = s
		g = x
		h = o
		i = U
		j = L
		k = q
		l = r
		n = 13
		goto a
	}
	goto aG
aH:
	fd = 0
	k0 = m.G1
	if k0 == 2 {
		goto d2
	}
	bw = C
	V = s
	bx = o
	fe = fd
d3:
	k9 = m.G1
	if k9 == 2 {
		goto d4
	}
	cT = fd
d5:
	lg = m.G1
	if lg == 0 {
		goto d6
	}
	aD = fe
d7:
	li = m.G1
	fg = 0
	if base.B2i32(li == fg)|base.B2i32(cT == fg) != 0 {
		goto d8
	}
d9:
	lk = m.G1
	if lk == 0 {
		goto ea
	}
	cU = bx
eb:
	ln = m.G1
	if ln == 0 {
		goto ec
	}
	cV = V
ed:
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(cT == 1) != 0 {
		goto ee
	}
H:
	ls = m.G1
	if ls == 0 {
		goto ef
	}
I:
	lC = m.G1
	if lC == 1 {
		e = C
		f = s
		g = x
		h = o
		i = U
		j = L
		k = q
		l = r
		n = 14
		goto a
	}
	goto aI
d2:
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 - 16
	k4 = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(k4)))
	k5 = *(*int32)(unsafe.Add(a, uint32(bv)))
	k6 = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	k7 = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	k8 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bw = k5
	V = k6
	bx = k7
	fe = k8
	goto d3
J:
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = fl
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx + 4
	ly = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bw
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = fj
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = fk
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = aD
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB + 16
	goto I
d4:
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc - 4
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	cT = lf
	goto d5
d6:
	lh = m.G0
	ff = lh - 16
	m.G0 = ff
	aD = ff
	goto d7
d8:
	m.StepsLeft = b - 1
	Fn6876(m, bw, V, bx)
	a = m.M
	b = m.StepsLeft
	lj = m.G1
	if lj == 1 {
		fj = V
		fk = bx
		fl = 0
		goto J
	}
	goto d9
ea:
	ll = *(*int32)(unsafe.Add(a, _consts[38]))
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(ll+200))))
	cU = base.B2i32(lm&1 == 0)
	goto eb
ec:
	if cU != 0 {
		goto H
	}
	if V&1 != 0 {
		goto eg
	}
	m.StepsLeft = b - 1
	lo = Fn6298(m, V)
	a = m.M
	b = m.StepsLeft
	fh = lo
eh:
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = fh
	cV = aD + 12
	goto ed
eg:
	fh = V<<8 | 14
	goto eh
ee:
	m.StepsLeft = b - 1
	lq = Fn7039(m, bw, 2929, cV)
	a = m.M
	b = m.StepsLeft
	fi = 1
	lr = m.G1
	if lr == fi {
		fj = cV
		fk = cU
		fl = fi
		goto J
	}
	goto H
ef:
	m.G0 = aD + 16
	goto I
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = o
	lE = *(*int32)(unsafe.Add(a, _consts[39]))
	aE = lE
	goto aK
aL:
	fm = lF
	goto aM
aN:
	lG = m.G1
	if base.B2i32(lG == 0)|base.B2i32(d == 15) != 0 {
		goto ei
	}
	cW = aE
ej:
	lJ = m.G1
	if lJ == 0 {
		goto ek
	}
el:
	bz = cW
	goto aO
ei:
	m.StepsLeft = b - 1
	lH = Fn6292(m, 16877329, 9)
	a = m.M
	b = m.StepsLeft
	lI = m.G1
	if lI == 1 {
		e = aE
		f = s
		g = x
		h = o
		i = U
		j = L
		k = q
		l = r
		n = 15
		goto a
	}
	cW = lH
	goto ej
ek:
	*(*int32)(unsafe.Add(a, _consts[39])) = cW
	goto el
aP:
	bA = s
	goto aQ
aR:
	m.StepsLeft = b - 1
	lM = Fn7039(m, x, bz, bA)
	a = m.M
	b = m.StepsLeft
	lN = m.G1
	if lN == 1 {
		e = bz
		f = bA
		g = x
		h = o
		i = U
		j = L
		k = q
		l = r
		n = 16
		goto a
	}
	fn = lM
	goto aS
aU:
	m.G0 = c + 112
	m.StepsLeft = b
	return cX
aW:
	bC = 0
	lQ = m.G0
	c2 = lQ - 16
	if 174 < uint32(aF) {
		goto em
	}
	aG = aF
en:
	if aG == 0 {
		ag = bC
		goto b
	}
	lR = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(lR) <= uint32(aG) {
		ag = bC
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(c2)+12)) = c3
	fw = c3 + 20
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(c3+16))))
	if lS&1 == 0 {
		goto eo
	}
	c4 = fw
ep:
	fx = int32(uint32(aG) >> 9)
	lU = *(*int32)(unsafe.Add(a, uint32(c4)))
	if uint32(lU) <= uint32(fx) {
		bD = bC
		goto K
	}
	lV = *(*int32)(unsafe.Add(a, uint32(c4+4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(lV+fx<<2)))
	if c5 == 0 {
		bD = bC
		goto K
	}
	fy = c5 + 20
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(c5+16))))
	if lW&1 != 0 {
		goto eq
	}
	lX = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = lX
er:
	bD = fz + aG&511<<3 + 8
K:
	*(*int32)(unsafe.Add(a, uint32(c2)+8)) = c2 + 12
	c6 = 0
	if bD == c6 {
		ag = c6
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	if c7 == 0 {
		ag = c6
		goto b
	}
	fA = c7 + 16
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+1)))
	if lY&32 == 0 {
		ag = fA
		goto b
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(fA)))
	ag = lZ
b:
	if N == 0 {
		goto L
	}
	if N&3 != 0 {
		goto L
	}
	aH = N + 4
e:
	bE = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bE == 0 {
		goto es
	}
	l3 = int32(*(*uint16)(unsafe.Add(a, uint32(bE))))
	if l3&8220 != 0 {
		goto et
	}
	fD = bE
eu:
	c9 = fD
ev:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c9
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ag
	bF = c + 32
	da = c9
	goto aX
em:
	aG = int32(uint32(aF) >> 4)
	goto en
eo:
	lT = *(*int32)(unsafe.Add(a, uint32(fw)))
	c4 = lT
	goto ep
eq:
	fz = fy
	goto er
L:
	switch N {
	case 0:
		aH = 18652948
		goto e
	default:
	case 2:
		goto ew
	case 6:
		goto ex
	}
	if N&1 != 0 {
		goto ey
	}
	fB = 18654428
ez:
	aH = fB
	goto e
ex:
	aH = 18652944
	goto e
ew:
	aH = 18652940
	goto e
ey:
	fB = 18652876
	goto ez
es:
	c9 = 0
	goto ev
et:
	fC = bE
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(fC+20)))
	l4 = int32(*(*uint16)(unsafe.Add(a, uint32(c8))))
	if l4&8220 != 0 {
		fC = c8
		goto eA
	}
	fD = c8
	goto eu
aY:
	m.StepsLeft = b - 1
	Fn2345(m, bB, 16942179, bF)
	a = m.M
	b = m.StepsLeft
	l6 = m.G1
	if l6 == 1 {
		e = bF
		f = da
		g = bB
		h = N
		i = cY
		j = cZ
		k = c0
		l = c1
		n = 17
		goto a
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	bH = 0
	l9 = m.G0
	dg = l9 - 16
	if 174 < uint32(ah) {
		goto eB
	}
	aI = ah
eC:
	if aI == 0 {
		ai = bH
		goto c
	}
	ma = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ma) <= uint32(aI) {
		ai = bH
		goto c
	}
	dh = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(dg)+12)) = dh
	fF = dh + 20
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(dh+16))))
	if mb&1 == 0 {
		goto eD
	}
	di = fF
eE:
	fG = int32(uint32(aI) >> 9)
	md = *(*int32)(unsafe.Add(a, uint32(di)))
	if uint32(md) <= uint32(fG) {
		bI = bH
		goto M
	}
	me = *(*int32)(unsafe.Add(a, uint32(di+4)))
	dj = *(*int32)(unsafe.Add(a, uint32(me+fG<<2)))
	if dj == 0 {
		bI = bH
		goto M
	}
	fH = dj + 20
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(dj+16))))
	if mf&1 != 0 {
		goto eF
	}
	mg = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = mg
eG:
	bI = fI + aI&511<<3 + 8
M:
	*(*int32)(unsafe.Add(a, uint32(dg)+8)) = dg + 12
	dk = 0
	if bI == dk {
		ai = dk
		goto c
	}
	dl = *(*int32)(unsafe.Add(a, uint32(bI+4)))
	if dl == 0 {
		ai = dk
		goto c
	}
	fJ = dl + 16
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+1)))
	if mh&32 == 0 {
		ai = fJ
		goto c
	}
	mi = *(*int32)(unsafe.Add(a, uint32(fJ)))
	ai = mi
c:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ai
	bJ = c - -64
	goto a3
eB:
	aI = int32(uint32(ah) >> 4)
	goto eC
eD:
	mc = *(*int32)(unsafe.Add(a, uint32(fF)))
	di = mc
	goto eE
eF:
	fI = fH
	goto eG
a4:
	m.StepsLeft = b - 1
	Fn2345(m, bG, 16806120, bJ)
	a = m.M
	b = m.StepsLeft
	mk = m.G1
	if mk == 1 {
		e = bJ
		f = ah
		g = db
		h = dc
		i = bG
		j = dd
		k = de
		l = df
		n = 18
		goto a
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	bK = 0
	mn = m.G0
	dn = mn - 16
	if 174 < uint32(aJ) {
		goto eH
	}
	aK = aJ
eI:
	if aK == 0 {
		dr = bK
		goto N
	}
	mo = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(mo) <= uint32(aK) {
		dr = bK
		goto N
	}
	do = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(dn)+12)) = do
	fQ = do + 20
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(do+16))))
	if mp&1 == 0 {
		goto eJ
	}
	dp = fQ
eK:
	fR = int32(uint32(aK) >> 9)
	mr = *(*int32)(unsafe.Add(a, uint32(dp)))
	if uint32(mr) <= uint32(fR) {
		bL = bK
		goto O
	}
	ms = *(*int32)(unsafe.Add(a, uint32(dp+4)))
	dq = *(*int32)(unsafe.Add(a, uint32(ms+fR<<2)))
	if dq == 0 {
		bL = bK
		goto O
	}
	fS = dq + 20
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(dq+16))))
	if mt&1 != 0 {
		goto eL
	}
	mu = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = mu
eM:
	bL = fT + aK&511<<3 + 8
O:
	*(*int32)(unsafe.Add(a, uint32(dn)+8)) = dn + 12
	if bL == 0 {
		goto eN
	}
	mv = *(*int32)(unsafe.Add(a, uint32(bL+4)))
	dr = mv
N:
	fU = dr
eO:
	*(*int32)(unsafe.Add(a, uint32(c))) = fU
	goto a9
eH:
	aK = int32(uint32(aJ) >> 4)
	goto eI
eJ:
	mq = *(*int32)(unsafe.Add(a, uint32(fQ)))
	dp = mq
	goto eK
eL:
	fT = fS
	goto eM
eN:
	fU = 0
	goto eO
ba:
	m.StepsLeft = b - 1
	Fn2345(m, dm, 16945386, c)
	a = m.M
	b = m.StepsLeft
	mx = m.G1
	if mx == 1 {
		e = fK
		f = aJ
		g = fL
		h = dm
		i = fM
		j = fN
		k = fO
		l = fP
		n = 19
		goto a
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1784(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, c2, c3, c4, c5, c6, A, c7, c8, c9, da, db, dc, dd, de, df int32
	var q, D, x, bO, bP, bQ, r, y, bR, dg, dh, di, dj, dk, dl, dm int32
	var e, dn, do, bS, bT, bU, bV, al, bW, t, G, dp, dq, a1, s, dr int32
	var bX, ds, bY, dt, am, a2, a3, du, bZ, b0, dv, dw, N, a4, O, dx int32
	var b1, a5, T, b2, dy, a6, a7, U, dz, b3, dA, dB, P, an, ao, b4 int32
	var dC, ap, dD, a8, dE, a9, b5, b6, V, W, Q, ba, X, dF, b7, dG int32
	var aq, ar, b8, b9, as, dH, ca, bb, at, au, av, aw, ax, dI, R, ay int32
	var az, cb, Y, dJ, cc, bc, dK, dL, dM, cd, ce, cf, cg, ch, bd, be int32
	var bf, bg, bh, bi, dN, Z, aA, aB, aC, aD, aE, dO, dP, dQ, dR, ci int32
	var bj, bk, bl, bm, bn, dS, dT, aF, dU, dV, dW, B, H, E, bo, I int32
	var J, dX, dY, bp, bq, dZ, d0, d1, d2, d3, d4, d5, d6, aG, d7, d8 int32
	var d9, ea, eb, ec, ed, ee, cj, br, ef, eg, ck, eh, ei, ej, ek, el int32
	var em, cl, en, eo, ep, eq, er, cm, es, bs, et, bt, cn, bu, bv, aH int32
	var bw, bx, by, eu, co, aI, aJ, cp, aK, aL, aM, ev, aa, ew, ab, ex int32
	var ey, ez, eA, eB, aN, eC, eD, eE, eF, aO, cq, cr, cs, eG, eH, eI int32
	var eJ, eK, eL, eM, ct, eN, eO, bz, cu, cv, cw, cx, cy, eP, aP, eQ int32
	var cz, aQ, cA, aR, eR, cB, eS, cC, cD, cE, cF, cG, eT, bA, bB, eU int32
	var cH, eV, eW, eX, eY, eZ, e0, e1, e2, aS, e3, e4, e5, e6, e7, cI int32
	var cJ, bC, cK, cL, cM, e8, cN, cO, d, u, ac, f, p, ad, ae, e9 int32
	var cP, fa, af, bD, fb, cQ, cR, cS, S, ag, fc, fd, cT, bE, aT, fe int32
	var ff, fg, bF, fh, aU, ah, fi, fj, ai, fk, aV, fl, fm, fn, bG, fo int32
	var bH, bI, fp, aW, fq, fr, fs, z, ft, aj, fu, bJ, bK, bL, fv, fw int32
	var c, v, w, fx, fy, fz, cU, cV, fA, fB, fC, aX, fD, fE, K, fF int32
	var cW, cX, aY, bM, fG, fH, fI, cY, aZ, fJ, fK, a0, fL, fM, bN, fN int32
	var cZ, fO, ak, fP, c0, fQ, c1, fR, fS, fT, fU, fV, fW, fX, fY, L int32
	var fZ, g, h, i, j, k, l, n, o, f0, f1, f2, f3, f4, f5, C int32
	var f6, f7, f8 int32
	F = 0
	c2 = m.G1
	if c2 == 2 {
		goto s
	}
	q = l0
	D = l1
	x = l2
	bO = F
	bP = F
	bQ = F
	r = F
	y = F
	bR = F
t:
	dg = m.G1
	if dg == 2 {
		goto u
	}
	e = F
v:
	dn = m.G1
	if dn == 0 {
		goto w
	}
	al = bO
	bW = bP
	t = bQ
	G = bR
x:
	dp = m.G1
	if dp == 0 {
		goto y
	}
	am = q
	a2 = al
	a3 = bW
z:
	du = m.G1
	bZ = 0
	if base.B2i32(du == bZ)|base.B2i32(e == bZ) != 0 {
		goto A
	}
B:
	dw = m.G1
	if dw == 0 {
		goto C
	}
	N = am
	a4 = a2
	O = a3
h:
	dx = m.G1
	if dx == 0 {
		goto D
	}
	a6 = N
	a7 = D
	U = a4
E:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(e == 1) != 0 {
		goto F
	}
G:
	dB = m.G1
	if dB == 0 {
		L = U
		goto b
	}
	P = a6
	an = a7
	ao = U
	b4 = O
H:
	dC = m.G1
	if dC == 0 {
		goto I
	}
	b5 = b4
	b6 = y
J:
	V = P
	W = an
	Q = ao
	ba = b5
	X = b6
i:
	dF = m.G1
	if dF == 0 {
		goto K
	}
	aq = V
	ar = W
	b8 = Q
	b9 = ba
	as = X
L:
	dH = m.G1
	if dH == 0 {
		goto M
	}
	at = aq
	au = ar
	av = b8
	aw = b9
	ax = as
N:
	dI = m.G1
	if dI == 0 {
		goto O
	}
	R = at
	ay = au
	az = av
	cb = aw
	Y = ax
P:
	dJ = m.G1
	if dJ == 0 {
		goto Q
	}
	bc = cb
R:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(e == 2) != 0 {
		goto S
	}
T:
	dM = m.G1
	if dM == 0 {
		goto U
	}
	cg = bc
	ch = r
V:
	bd = R
	be = ay
	bf = az
	bg = cg
	bh = ch
	bi = Y
W:
	dN = m.G1
	if dN == 0 {
		goto X
	}
	Z = bd
	aA = be
	aB = bf
	aC = bg
	aD = bh
	aE = bi
j:
	dO = m.G1
	if dO == 0 {
		goto Y
	}
Z:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(e == 3) != 0 {
		goto aa
	}
ab:
	dR = m.G1
	if dR == 0 {
		goto ac
	}
	ci = Z
	bj = aA
	bk = aB
	bl = aC
	bm = aD
	bn = aE
ad:
	dS = m.G1
	if dS == 0 {
		goto ae
	}
	aF = ci
af:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(e == 4) != 0 {
		goto ag
	}
ah:
	dW = m.G1
	if dW == 0 {
		goto ai
	}
	B = aF
	H = bj
	E = bk
	bo = bl
	I = bm
	J = bn
k:
	dX = m.G1
	if dX == 0 {
		goto aj
	}
	bq = bo
ak:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(e == 5) != 0 {
		goto al
	}
	bs = bq
am:
	et = m.G1
	if et == 0 {
		goto an
	}
	cn = bs
ao:
	bu = B
	bv = H
	aH = E
	bw = cn
	bx = I
	by = J
l:
	eu = m.G1
	if eu != 0 {
		goto ap
	}
	co = aH
aq:
	aI = bu
	aJ = bv
	cp = aH
	aK = co
	aL = bx
	aM = by
ar:
	ev = m.G1
	if ev != 0 {
		goto as
	}
	aa = G + 12
at:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(e == 6) != 0 {
		goto au
	}
av:
	e7 = m.G1
	if e7 == 0 {
		goto aw
	}
	cI = aI
	cJ = aJ
	bC = aa
	cK = aK
	cL = aL
	cM = aM
ax:
	e8 = m.G1
	if e8 == 0 {
		goto ay
	}
	cN = cK
	cO = t
az:
	d = cI
	u = cJ
	ac = bC
	f = cN
	p = cO
	ad = cL
	ae = cM
d:
	e9 = m.G1
	if e9 == 0 {
		goto aA
	}
	af = ac
	bD = ad
aB:
	fb = m.G1
	if fb|bD == 0 {
		goto aC
	}
	S = bD
	ag = ae
aD:
	fc = m.G1
	if fc == 0 {
		goto aE
	}
	bE = af
	aT = ag
aF:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(e == 7) != 0 {
		goto aG
	}
	bF = bE
aH:
	fh = m.G1
	if fh == 0 {
		c = bF
		v = S
		w = aT
		goto c
	}
	aU = bF
	ah = aT
e:
	fi = m.G1
	if fi == 0 {
		goto aI
	}
	ai = aU
aJ:
	fk = m.G1
	if fk == 0 {
		goto aK
	}
	aV = ah
aL:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(e == 8) != 0 {
		goto aM
	}
	bG = ai
aN:
	fo = m.G1
	if fo == 0 {
		c = bG
		v = S
		w = aV
		goto c
	}
	bH = bG
	bI = aV
aO:
	fp = m.G1
	if fp != 0 {
		goto aP
	}
	aW = d + 4
aQ:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(e == 9) != 0 {
		goto aR
	}
	z = bH
aS:
	ft = m.G1
	if ft == 0 {
		goto aT
	}
	bK = aW
	bL = bI
aU:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(e == 10) != 0 {
		goto aV
	}
aW:
	c = z
	v = bK
	w = bL
c:
	fx = m.G1
	fy = m.G1
	if fy != 0 {
		goto aX
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	cU = base.B2i32(fz&8 == 0)
aY:
	if cU != 0 {
		goto aZ
	}
	cV = 1
a0:
	if cV != 0 {
		goto a1
	}
a2:
	fC = m.G1
	if fC != 0 {
		goto a3
	}
	aX = base.B2i32(u == 0)
a4:
	fD = m.G1
	if fD == 0 {
		goto a5
	}
	bM = aX
a6:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(e == 12) != 0 {
		goto a7
	}
	cY = bM
a8:
	aZ = cY
f:
	fJ = m.G1
	if fJ == 0 {
		goto a9
	}
	ak = aZ
ba:
	fP = m.G1
	if ak != 0 {
		goto bb
	}
	c0 = 1
bc:
	if c0 != 0 {
		goto bd
	}
be:
	fW = m.G1
	if base.B2i32(fW == 0)&base.B2i32(x == 10) != 0 {
		L = c
		goto b
	}
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(e == 15) != 0 {
		goto bf
	}
bg:
	L = c
b:
	fZ = m.G1
	if fZ == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 36
	c6 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(A)))
	c8 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	da = *(*int32)(unsafe.Add(a, uint32(A)+16))
	db = *(*int32)(unsafe.Add(a, uint32(A)+20))
	dc = *(*int32)(unsafe.Add(a, uint32(A)+24))
	dd = *(*int32)(unsafe.Add(a, uint32(A)+28))
	de = *(*int32)(unsafe.Add(a, uint32(A)+32))
	df = *(*int32)(unsafe.Add(a, uint32(A)+4))
	q = c7
	D = df
	x = c8
	bO = c9
	bP = da
	bQ = db
	r = dc
	y = dd
	bR = de
	goto t
a:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = o
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = G
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 36
	m.StepsLeft = b
	return 0
u:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	e = dm
	goto v
w:
	do = m.G0
	bS = do - 16
	m.G0 = bS
	bT = 0
	bU = base.B2i32(q&3 != bT)
	bV = base.B2i32(q == bT)
	al = bV
	bW = bU
	t = bU | bV
	G = bS
	goto x
y:
	if t == 0 {
		goto bi
	}
	a1 = base.I32_rotl(q, int32(31))
	switch a1 {
	case 0, 1, 3:
		N = q
		a4 = al
		O = a1
		goto h
	default:
	case 5:
		aq = q
		ar = D
		b8 = al
		b9 = a1
		as = y
		goto L
	}
	s = q&1 | 20
bj:
	dr = base.B2i32(21 < uint32(s))
	if 21 < uint32(s) {
		V = q
		W = D
		Q = s
		ba = dr
		X = y
		goto i
	}
	bX = int32(1) << (uint(s) % 32) & 917504
	if bX != 0 {
		N = q
		a4 = s
		O = bX
		goto h
	}
	ds = base.B2i32(s == 5)
	if s == 5 {
		P = q
		an = D
		ao = s
		b4 = ds
		goto H
	}
	bY = base.B2i32(int32(1)<<(uint(s)%32)&3146768 == 0)
	if int32(1)<<(uint(s)%32)&3146768 == 0 {
		V = q
		W = D
		Q = s
		ba = bY
		X = y
		goto i
	}
	dt = *(*int32)(unsafe.Add(a, _consts[36]))
	am = dt
	a2 = s
	a3 = bY
	goto z
bi:
	dq = *(*int32)(unsafe.Add(a, uint32(q)))
	s = dq & 31
	goto bj
A:
	b0 = 0
	m.StepsLeft = b - 1
	Fn2345(m, am, 16826400, b0)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		g = am
		h = D
		i = a2
		j = a3
		k = t
		l = r
		n = y
		o = b0
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	b1 = 18652940
	switch N {
	case 0:
		goto bk
	default:
		Z = N
		aA = D
		aB = b1
		aC = O
		aD = r
		aE = y
		goto j
	case 2:
		a5 = b1
	case 6:
		goto bl
	}
m:
	T = *(*int32)(unsafe.Add(a, uint32(a5)))
	b2 = base.B2i32(T == 2)
	if T == 2 {
		Z = N
		aA = b2
		aB = T
		aC = O
		aD = r
		aE = y
		goto j
	}
	dy = base.B2i32(x == 10)
	if x == 10 {
		L = T
		goto b
	}
	a6 = dy
	a7 = b2
	U = T
	goto E
bl:
	a5 = 18652944
	goto m
bk:
	a5 = 18652948
	goto m
F:
	m.StepsLeft = b - 1
	Fn1781(m, U, x, 0)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	dA = m.G1
	if dA == b3 {
		g = a6
		h = a7
		i = U
		j = O
		k = t
		l = r
		n = y
		o = b3
		goto a
	}
	goto G
I:
	if t == 0 {
		goto bm
	}
	a8 = y
bn:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(P)+3)))
	a9 = dE & 32
	if a9 != 0 {
		ci = P
		bj = an
		bk = ao
		bl = a9
		bm = r
		bn = a8
		goto ad
	}
	b5 = a9
	b6 = a8
	goto J
bm:
	ap = *(*int32)(unsafe.Add(a, uint32(P)))
	dD = base.B2i32(ap&16415 == 16389)
	if ap&16415 == 16389 {
		R = P
		ay = an
		az = ao
		cb = dD
		Y = ap
		goto P
	}
	a8 = ap
	goto bn
K:
	b7 = *(*int32)(unsafe.Add(a, _consts[40]))
	dG = base.B2i32(b7 == 0)
	if b7 == 0 {
		at = V
		au = W
		av = Q
		aw = dG
		ax = X
		goto N
	}
	d = V
	u = W
	ac = Q
	f = Q
	p = 0
	ad = r
	ae = X
	goto d
M:
	ca = 22
	bb = *(*int32)(unsafe.Add(a, _consts[40]))
	if bb != 0 {
		bd = aq
		be = ar
		bf = bb
		bg = ca
		bh = r
		bi = as
		goto W
	}
	aI = aq
	aJ = ar
	cp = bb
	aK = ca
	aL = r
	aM = as
	goto ar
O:
	if t != 0 {
		bu = at
		bv = au
		aH = av
		bw = aw
		bx = r
		by = ax
		goto l
	}
	B = at
	H = au
	E = av
	bo = aw
	I = r
	J = ax
	goto k
Q:
	cc = Y & -16411
	*(*int32)(unsafe.Add(a, uint32(R))) = cc
	bc = cc
	goto R
S:
	m.StepsLeft = b - 1
	Fn2457(m, R)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		g = R
		h = ay
		i = az
		j = bc
		k = t
		l = r
		n = Y
		o = 2
		goto a
	}
	goto T
U:
	cd = 5
	ce = *(*int32)(unsafe.Add(a, _consts[40]))
	cf = base.B2i32(ce == 0)
	if ce == 0 {
		B = R
		H = ay
		E = az
		bo = cd
		I = cf
		J = Y
		goto k
	}
	cg = cd
	ch = cf
	goto V
X:
	d = bd
	u = be
	ac = bf
	f = bg
	p = 0
	ad = bh
	ae = bi
	goto d
Y:
	*(*int32)(unsafe.Add(a, uint32(G))) = Z
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2365(m, 16823984, G)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		g = Z
		h = aA
		i = aB
		j = aC
		k = t
		l = aD
		n = aE
		o = 3
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	dT = *(*int32)(unsafe.Add(a, _consts[36]))
	aF = dT
	goto af
ag:
	m.StepsLeft = b - 1
	Fn2345(m, aF, 16826400, 0)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		g = aF
		h = bj
		i = bk
		j = bl
		k = t
		l = bm
		n = bn
		o = 4
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	bp = dY & 1
	if bp != 0 {
		bu = B
		bv = H
		aH = E
		bw = bp
		bx = I
		by = J
		goto l
	}
	bq = bp
	goto ak
al:
	d0 = m.G1
	if d0 == 2 {
		goto bo
	}
	aG = B
bp:
	d7 = m.G1
	d8 = m.G1
	if d8 == 2 {
		goto bq
	}
	cj = 0
br:
	if base.B2i32(d7 == 0)|base.B2i32(cj == 0) != 0 {
		goto bs
	}
	ck = aG
bt:
	eh = m.G1
	if eh == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	es = m.G1
	if es == 1 {
		g = B
		h = H
		i = E
		j = bq
		k = t
		l = I
		n = J
		o = 5
		goto a
	}
	bs = cm
	goto am
bo:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	aG = d6
	goto bp
bv:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = br
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	cl = 4
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + cl
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = aG
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + cl
	cm = 0
	goto n
bq:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	cj = ee
	goto br
bs:
	br = 0
	m.StepsLeft = b - 1
	ef = Fn5014(m, aG, 3028, br, br)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		goto bv
	}
	ck = ef
	goto bt
bu:
	cm = base.B2i32(ck == 0)
	goto n
an:
	if bs == 0 {
		goto bw
	}
	bt = *(*int32)(unsafe.Add(a, _consts[40]))
	if bt != 0 {
		cI = B
		cJ = H
		bC = E
		cK = bt
		cL = I
		cM = J
		goto ax
	}
	cn = bt
	goto ao
bw:
	d = B
	u = H
	ac = E
	f = E
	p = 0
	ad = I
	ae = J
	goto d
ap:
	co = bw
	goto aq
as:
	aa = cp
	goto at
au:
	ab = 0
	ex = m.G1
	if ex == 2 {
		goto bx
	}
	aO = aa
	cq = ab
	cr = ab
	cs = ab
by:
	eG = m.G1
	if eG == 2 {
		goto bz
	}
	ct = ab
bA:
	eN = m.G1
	if eN == 0 {
		goto bB
	}
	cz = ab
	aQ = cq
	cA = cr
	aR = cs
bC:
	eR = m.G1
	if eR == 0 {
		goto bD
	}
	bB = cA
bE:
	eU = m.G1
	cH = 0
	if base.B2i32(eU == cH)|base.B2i32(ct == cH) != 0 {
		goto bF
	}
o:
	eW = m.G1
	if eW == 0 {
		goto bG
	}
p:
	e6 = m.G1
	if e6 == 1 {
		g = aI
		h = aJ
		i = aa
		j = aK
		k = t
		l = aL
		n = aM
		o = 6
		goto a
	}
	goto av
bx:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 16
	eB = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(aN)))
	eD = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	aO = eC
	cq = eF
	cr = eD
	cs = eE
	goto by
bH:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = 0
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aO
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = aQ
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 16
	goto p
bz:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	ct = eM
	goto bA
bB:
	eO = m.G0
	bz = eO - 16
	m.G0 = bz
	cu = *(*int32)(unsafe.Add(a, _consts[38]))
	cv = *(*int32)(unsafe.Add(a, _consts[40]))
	if cv != 0 {
		aP = cv
		goto q
	}
	cw = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = cw
	cx = 0
	cy = *(*int32)(unsafe.Add(a, uint32(cw+28)))
	if cy == cx {
		aP = cx
		goto q
	}
	eP = *(*int32)(unsafe.Add(a, uint32(cy+12)))
	aP = eP
q:
	eQ = *(*int32)(unsafe.Add(a, uint32(cu+44)))
	cz = base.B2i32(aP != eQ)
	aQ = bz
	cA = aP
	aR = cu
	goto bC
bD:
	if cz == 0 {
		goto bI
	}
	cD = *(*int32)(unsafe.Add(a, _consts[40]))
	if cD != 0 {
		bA = cD
		goto r
	}
	cE = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = cE
	cF = 0
	cG = *(*int32)(unsafe.Add(a, uint32(cE+28)))
	if cG == cF {
		bA = cF
		goto r
	}
	eT = *(*int32)(unsafe.Add(a, uint32(cG+12)))
	bA = eT
r:
	bB = bA
	goto bE
bI:
	cB = aR + 48
	eS = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = eS + 1
	*(*int32)(unsafe.Add(a, uint32(cB))) = cC
	*(*int32)(unsafe.Add(a, uint32(aO))) = cC
	goto o
bF:
	m.StepsLeft = b - 1
	Fn7437(m, bB, aR, aO)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		goto bH
	}
	goto o
bG:
	m.G0 = aQ + 16
	goto p
aw:
	d = aI
	u = aJ
	ac = aa
	f = aK
	p = 1
	ad = aL
	ae = aM
	goto d
ay:
	cN = bC
	cO = 1
	goto az
aA:
	cP = *(*int32)(unsafe.Add(a, uint32(d+4)))
	fa = *(*int32)(unsafe.Add(a, uint32(cP)))
	af = cP
	bD = base.B2i32(fa&8223 != 8194)
	goto aB
aC:
	cQ = 0
	cR = *(*int32)(unsafe.Add(a, uint32(af+68)))
	cS = base.B2i32(cR == d)
	if cR == d {
		c = af
		v = cS
		w = cQ
		goto c
	}
	S = cS
	ag = cQ
	goto aD
aE:
	if p != 0 {
		aU = af
		ah = ag
		goto e
	}
	fd = base.B2i32(x == 10)
	if x == 10 {
		aU = fd
		ah = ag
		goto e
	}
	cT = base.B2i32(f == 2)
	if f == 2 {
		aU = cT
		ah = ag
		goto e
	}
	bE = cT
	aT = 1
	goto aF
aG:
	m.StepsLeft = b - 1
	ff = Fn1771(m, d)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		g = d
		h = u
		i = bE
		j = f
		k = p
		l = S
		n = aT
		o = 7
		goto a
	}
	bF = ff
	goto aH
aI:
	fj = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = base.B2i32(fj&31 != 2)
	goto aJ
aK:
	if ai != 0 {
		bH = ai
		bI = ah
		goto aO
	}
	aV = 0
	goto aL
aM:
	m.StepsLeft = b - 1
	fm = Fn1769(m, d)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		g = d
		h = u
		i = ai
		j = f
		k = p
		l = S
		n = aV
		o = 8
		goto a
	}
	bG = fm
	goto aN
aP:
	aW = S
	goto aQ
aR:
	m.StepsLeft = b - 1
	fr = Fn1771(m, d)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		g = d
		h = u
		i = bH
		j = f
		k = p
		l = aW
		n = bI
		o = 9
		goto a
	}
	z = fr
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(aW))) = z
	aj = 0
	fu = base.B2i32(z == aj)
	if z == aj {
		c = z
		v = fu
		w = aj
		goto c
	}
	bJ = z & 3
	if bJ != 0 {
		c = z
		v = bJ
		w = aj
		goto c
	}
	bK = bJ
	bL = aj
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn2819(m, d, z)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		g = d
		h = u
		i = z
		j = f
		k = p
		l = bK
		n = bL
		o = 10
		goto a
	}
	goto aW
aX:
	cU = v
	goto aY
aZ:
	cV = fx
	goto a0
a1:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(e == 11) != 0 {
		goto bJ
	}
bK:
	goto a2
bJ:
	m.StepsLeft = b - 1
	Fn6784(m, c)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		g = d
		h = u
		i = c
		j = f
		k = p
		l = v
		n = w
		o = 11
		goto a
	}
	goto bK
a3:
	aX = u
	goto a4
a5:
	if aX != 0 {
		aZ = aX
		goto f
	}
	fE = base.B2i32(f != 2)
	if f != 2 {
		aZ = fE
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if K == 0 {
		aY = K
		goto g
	}
	if K&3 != 0 {
		aY = K
		goto g
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if fF&32 == 0 {
		aY = K
		goto g
	}
	cW = *(*int32)(unsafe.Add(a, uint32(K+68)))
	cX = base.B2i32(c == cW)
	if c == cW {
		aZ = cX
		goto f
	}
	aY = cX
g:
	bM = aY
	goto a6
a7:
	m.StepsLeft = b - 1
	fH = Fn1769(m, c)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		g = d
		h = bM
		i = c
		j = f
		k = p
		l = v
		n = w
		o = 12
		goto a
	}
	cY = fH
	goto a8
a9:
	fK = *(*int32)(unsafe.Add(a, _consts[40]))
	if base.B2i32(fK == 0)&p != 0 {
		goto bL
	}
bM:
	ak = base.B2i32(w == 0)
	goto ba
bL:
	a0 = *(*int32)(unsafe.Add(a, _consts[38]))
	fL = *(*int32)(unsafe.Add(a, uint32(a0+184)))
	fM = *(*int32)(unsafe.Add(a, uint32(a0+44)))
	if fL == fM {
	}
	bN = a0 + 48
	fN = *(*int32)(unsafe.Add(a, uint32(bN)))
	cZ = fN - 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = cZ
	*(*int32)(unsafe.Add(a, uint32(G+12))) = cZ
	fO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if fO == 0 {
		goto bN
	}
bO:
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(a0+44))) = 0
	goto bO
bb:
	c0 = fP
	goto bc
bd:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(e == 13) != 0 {
		goto bP
	}
bQ:
	fS = m.G1
	if fS == 0 {
		goto bR
	}
bS:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(e == 14) != 0 {
		goto bT
	}
bU:
	fV = m.G1
	if fV == 0 {
		L = c
		goto b
	}
	goto be
bP:
	c1 = 1
	m.StepsLeft = b - 1
	Fn1781(m, c, x, c1)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == c1 {
		g = d
		h = ak
		i = c
		j = f
		k = p
		l = v
		n = w
		o = 13
		goto a
	}
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = c
	if c == 0 {
		L = c
		goto b
	}
	if c&3 != 0 {
		L = c
		goto b
	}
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn2819(m, d, c)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		g = d
		h = ak
		i = c
		j = f
		k = p
		l = v
		n = w
		o = 14
		goto a
	}
	goto bU
bf:
	m.StepsLeft = b - 1
	Fn1781(m, c, x, 0)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		g = d
		h = ak
		i = c
		j = f
		k = p
		l = v
		n = w
		o = 15
		goto a
	}
	goto bg
bh:
	m.G0 = G + 16
	m.StepsLeft = b
	return L
}
func Fn2051(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, fw, fx, fy, fz, fA, P, fB, fC, fD, fE, fF, fG, fH, ab, aM int32
	var q, dg, dh, aN, b4, fI, fJ, fK, fL, fM, fN, fO, e, fP, fQ, di int32
	var c, aO, fR, fS, D, fT, dj, b5, dk, fU, fV, aP, dl, dm, fW, dn int32
	var fX, b6, b7, b8, fY, do, fZ, dp, dq, dr, f0, f1, b9, ca, cb, cc int32
	var f2, u, ac, ds, dt, f3, aQ, f, g, f4, f5, du, f6, cd, f7, Q int32
	var f8, f9, dv, ga, dw, gb, t, gc, dx, dy, gd, E, ge, dz, dA, aR int32
	var aS, aT, gf, gg, gh, ce, gi, s, d, r, gj, aU, gk, dB, dC, gl int32
	var gm, aV, gn, dD, gp, gq, gr, gs, gt, cf, gu, gv, gw, ap, cg, dE int32
	var gx, gy, gz, gA, gB, gC, gD, dF, gE, aq, gF, dG, dH, gG, gH, aW int32
	var gI, dI, gJ, gK, aX, gL, gM, gN, gO, gP, gQ, ch, gR, gS, gT, ci int32
	var gU, aY, gV, gW, ar, gX, gY, gZ, U, g0, cj, g1, g2, g3, g4, g5 int32
	var ck, g6, g7, g8, F, cl, dJ, g9, ha, hb, hc, hd, he, hf, dK, hg int32
	var hh, dL, ad, hi, dM, dN, hj, hk, N, hl, hm, hn, cm, dO, cn, dP int32
	var dQ, dR, dS, dT, ae, dU, dV, dW, dX, ho, hp, hq, hr, hs, ht, co int32
	var hu, hv, hw, dY, hx, w, hy, hz, hA, hB, dZ, d0, cp, hC, cq, d1 int32
	var cr, d2, hD, aZ, hE, cs, hF, hG, d3, hH, d4, hI, V, R, ct, hJ int32
	var a0, hK, hL, hM, hN, hO, af, hP, hQ, hR, hS, hT, hU, cu, a1, cv int32
	var as, cw, d5, hV, hW, hX, hY, hZ, h0, h1, cx, h2, h3, W, cy, a2 int32
	var cz, at, h4, d6, cA, h5, d7, d8, h6, h7, cB, h8, d9, cC, cD, h9 int32
	var ia, ea, ib, eb, ic, ec, ed, ee, ef, id, ie, ig, ih, ii, ij, ag int32
	var ik, il, im, eg, in, eh, io, ei, ip, ej, ek, cE, au, iq, ir, av int32
	var is, it, a3, iu, iv, iw, ix, iy, a4, iz, iA, iB, el, em, en, iC int32
	var iD, iE, iF, iG, iH, iI, cF, iJ, iK, cG, eo, iL, a5, a6, cH, iM int32
	var ep, iN, iO, S, iP, cI, iQ, iR, iS, eq, iT, iU, er, es, et, iV int32
	var iW, iX, iY, iZ, i0, a7, i1, i2, i3, eu, i4, cJ, i5, ev, i6, ew int32
	var i7, aw, a8, a9, i8, ex, ba, i9, ja, jb, jc, jd, je, ey, jf, jg int32
	var bb, cK, jh, ji, jj, jk, jl, jm, jn, jo, ez, jp, jq, eA, jr, js int32
	var jt, ju, jv, jw, jx, eB, jy, jz, jA, eC, jB, cL, jC, ax, eD, jD int32
	var cM, jE, cN, bc, jF, jG, jH, cO, jI, eE, bd, eF, eG, jJ, eH, jK int32
	var eI, eJ, eK, x, G, be, y, jL, jM, jN, bf, jO, jP, cP, jQ, cQ int32
	var jR, jS, jT, jU, jV, bg, jW, jX, jY, jZ, ah, X, eL, eM, j0, j1 int32
	var j2, j3, j4, j5, j6, ay, j7, j8, eN, z, bh, j9, eO, ka, eP, kb int32
	var kc, cR, kd, H, ke, az, kf, kg, kh, ki, eQ, kj, cS, kk, aA, kl int32
	var bi, bj, km, kn, ko, kp, kq, bk, kr, eR, ks, kt, eS, cT, ku, bl int32
	var bm, bn, bo, kv, kw, kx, ky, kz, kA, bp, kB, kC, kD, eT, kE, bq int32
	var kF, cU, kG, kH, kI, kJ, kK, br, kL, kM, kN, kO, ai, Y, eU, eV int32
	var kP, kQ, kR, kS, kT, kU, kV, aB, kW, kX, eW, A, bs, kY, eX, kZ int32
	var eY, k0, k1, cV, k2, I, k3, aC, k4, k5, k6, k7, eZ, k8, cW, k9 int32
	var aD, la, bt, bu, lb, lc, ld, le, lf, bv, lg, e0, lh, li, e1, cX int32
	var lj, bw, bx, by, bz, lk, ll, lm, ln, lo, lp, bA, lq, lr, ls, e2 int32
	var lt, aj, lu, cY, lv, lw, lx, ly, lz, bB, lA, lB, lC, lD, ak, Z int32
	var e3, e4, lE, lF, lG, lH, lI, lJ, lK, aE, lL, lM, e5, B, bC, lN int32
	var e6, lO, e7, lP, lQ, cZ, lR, J, lS, aF, lT, lU, lV, lW, e8, lX int32
	var c0, lY, aG, lZ, bD, bE, l3, l4, l5, l6, l7, bF, l8, e9, l9, ma int32
	var fa, c1, mb, bG, bH, bI, bJ, mc, md, me, mf, mg, mh, bK, mi, mj int32
	var mk, fb, ml, bL, mm, mn, mo, bM, mp, fc, mq, mr, ms, mt, mu, c2 int32
	var mv, mw, mx, al, aH, fd, my, mz, mA, mB, mC, mD, mE, bN, mF, fe int32
	var mG, bO, ff, mH, fg, mI, mJ, c3, mK, K, mL, bP, mM, mN, mO, mP int32
	var fh, mQ, c4, mR, am, mS, mT, mU, fi, mV, c5, c6, c7, mW, mX, mY int32
	var mZ, m0, m1, c8, m2, m3, m4, bQ, m5, c9, m6, da, m7, m8, m9, na int32
	var nb, bR, nc, nd, ne, nf, an, aa, fj, fk, ng, nh, ni, nj, nk, nl int32
	var nm, aI, nn, no, fl, C, bS, np, fm, nq, fn, nr, ns, db, nt, L int32
	var nu, aJ, nv, nw, nx, ny, fo, nz, dc, nA, aK, nB, bT, bU, nC, nD int32
	var nE, nF, nG, bV, nH, fp, nI, nJ, fq, dd, nK, bW, bX, bY, bZ, nL int32
	var nM, nN, nO, nP, nQ, b0, nR, nS, nT, fr, nU, fs, aL, nV, h, i int32
	var j, k, l, n, o, nW, nX, nY, nZ, n0, n1, T, n2, n3, n4 int32
	var n5, de, ft, v, n6, n7, b1, n8, df, b2, fu, O, p float64
	var fv, b3, n9, oa, ob, oc, od, oe, of, og, oh, oi int64
	ao = 0
	fw = m.G1
	if fw == 2 {
		goto L
	}
	ab = l0
	aM = l1
	q = l2
	dg = ao
	dh = ao
	aN = ao
	b4 = ao
	de = float64(0)
M:
	fI = m.G1
	if fI == 2 {
		goto N
	}
	e = ao
O:
	fP = m.G1
	if fP == 0 {
		goto P
	}
	c = dg
	aO = dh
Q:
	fR = m.G1
	if fR|aO == 0 {
		goto R
	}
	fZ = m.G1
	dp = 0
	if base.B2i32(fZ == dp)|base.B2i32(e == dp) != 0 {
		goto S
	}
T:
	f1 = m.G1
	if f1 == 0 {
		goto U
	}
	b9 = ab
	ca = aM
	cb = aO
	cc = aN
s:
	f2 = m.G1
	if f2 == 0 {
		goto V
	}
W:
	u = b9
	ac = ca
	ds = cb
	dt = cc
	v = de
X:
	f3 = m.G1
	if f3 == 0 {
		goto Y
	}
	aQ = ds
	f = dt
	g = b4
Z:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(e == 1) != 0 {
		goto aa
	}
	cd = aQ
ab:
	f7 = m.G1
	if f7 != 0 {
		goto ac
	}
	Q = base.B2i32(cd&-3 == 0)
ad:
	f8 = m.G1
	if f8 == 0 {
		goto ae
	}
	aR = ac
	aS = q
	aT = Q
af:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(e == 2) != 0 {
		goto ag
	}
	ce = aR
ah:
	gi = m.G1
	if gi == 0 {
		x = u
		G = ce
		be = aS
		y = aT
		O = v
		goto t
	}
	s = ce
	d = aS
	r = aT
b:
	gj = m.G1
	if gj != 0 {
		goto ai
	}
	aU = base.B2i32(d == 0)
aj:
	gk = m.G1
	if gk == 0 {
		goto ak
	}
	aV = aU
al:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(e == 3) != 0 {
		goto am
	}
	aY = aV
an:
	gV = m.G1
	if gV == 0 {
		goto ao
	}
	ar = aY
ap:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(e == 4) != 0 {
		goto aq
	}
ar:
	gZ = m.G1
	if gZ == 0 {
		ek = ar
		cE = s
		au = r
		goto as
	}
	U = ar
c:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(e == 5) != 0 {
		goto at
	}
	w = s
au:
	hy = m.G1
	if hy == 0 {
		goto av
	}
aw:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(e == 6) != 0 {
		goto ax
	}
ay:
	hB = m.G1
	if hB == 0 {
		goto az
	}
	R = U
	ct = r
aA:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(e == 7) != 0 {
		goto aB
	}
	eh = w
aC:
	io = m.G1
	if io == 0 {
		goto aD
	}
	ej = R
aE:
	ek = ej
	cE = eh
	au = ct
as:
	iq = m.G1
	if iq == 0 {
		goto aF
	}
	av = ek
aG:
	is = m.G1
	if is == 0 {
		goto aH
	}
	b1 = v
aI:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(e == 8) != 0 {
		goto aJ
	}
	cJ = av
aK:
	i5 = m.G1
	if i5 == 0 {
		aL = cJ
		goto d
	}
	ev = cJ
	b2 = b1
aL:
	i6 = m.G1
	if i6 == 0 {
		goto aM
	}
	aw = ev
	a8 = cE
	a9 = d
aN:
	i8 = m.G1
	if i8 == 0 {
		goto aO
	}
	ba = a8
aP:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(e == 9) != 0 {
		goto aQ
	}
	cL = aw
aR:
	jC = m.G1
	if jC == 0 {
		goto aS
	}
aT:
	ax = cL
	eD = ba
aU:
	jD = m.G1
	if jD == 0 {
		goto aV
	}
	cN = eD
	bc = a9
aW:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(e == 10) != 0 {
		goto aX
	}
	cO = ax
aY:
	jI = m.G1
	if jI == 0 {
		aL = cO
		goto d
	}
	eE = cO
	bd = cN
	eF = bc
	eG = au
	fu = b2
aZ:
	jJ = m.G1
	if jJ == 0 {
		goto a0
	}
	eJ = bd
	eK = eF
a1:
	x = eE
	G = eJ
	be = eK
	y = eG
	O = fu
t:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(e == 11) != 0 {
		goto a2
	}
	bf = be
a3:
	jO = m.G1
	if jO == 0 {
		goto a4
	}
	cP = bf
a5:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(e == 12) != 0 {
		goto a6
	}
	bq = cP
a7:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(e == 13) != 0 {
		goto a8
	}
	aj = bq
a9:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(e == 14) != 0 {
		goto ba
	}
	bL = G
bb:
	mm = m.G1
	if base.B2i32(mm == 0)|base.B2i32(e == 15) != 0 {
		goto bc
	}
	bM = bL
bd:
	mp = m.G1
	if base.B2i32(mp == 0)|base.B2i32(e == 16) != 0 {
		goto be
	}
	c9 = bM
bf:
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(e == 17) != 0 {
		goto bg
	}
	fs = x
bh:
	aL = fs
d:
	nV = m.G1
	if nV == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 36
	fA = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = *(*int32)(unsafe.Add(a, uint32(P)))
	fC = *(*int32)(unsafe.Add(a, uint32(P)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(P)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(P)+16))
	n5 = *(*float64)(unsafe.Add(a, uint32(P)+20))
	fF = *(*int32)(unsafe.Add(a, uint32(P)+28))
	fG = *(*int32)(unsafe.Add(a, uint32(P)+32))
	fH = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ab = fB
	aM = fH
	q = fC
	dg = fD
	dh = fE
	aN = fF
	b4 = fG
	de = n5
	goto M
a:
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = o
	nY = m.G2
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(nY))) = n0 + 4
	n1 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(T))) = h
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = k
	*(*float64)(unsafe.Add(a, uint32(T)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(T)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(T)+32)) = n
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 + 36
	m.StepsLeft = b
	return 0
N:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	e = fO
	goto O
P:
	fQ = m.G0
	di = fQ + -64
	m.G0 = di
	c = di
	aO = base.B2i32(2 <= uint32(ab))
	goto Q
R:
	if ab != 0 {
		goto bj
	}
	D = 1
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	fT = m.G0
	dj = 16
	b5 = fT - dj
	m.G0 = b5
	dk = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = dk
	fU = *(*int32)(unsafe.Add(a, uint32(dk+8)))
	m.StepsLeft = b - 1
	fV = Fn6941(m, fU)
	a = m.M
	b = m.StepsLeft
	m.G0 = b5 + dj
	aP = base.B2i32(fV != 0)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aP
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 10
	dl = 0
	dm = base.B2i32(D == dl)
	if dm == dl {
		goto bl
	}
	dn = dm
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	b9 = D
	ca = aP
	cb = dn
	cc = aN
	goto s
bj:
	fS = *(*int32)(unsafe.Add(a, uint32(aM)))
	D = fS
	goto bk
bn:
	fX = *(*int32)(unsafe.Add(a, uint32(D)))
	b6 = fX & 31
	b7 = 4
	b8 = base.B2i32(b6 == b7)
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = b8
	fY = base.B2i32(b6 != b7)
	if b6 != b7 {
		b9 = D
		ca = aP
		cb = fY
		cc = b8
		goto s
	}
	do = D + 12
	ft = *(*float64)(unsafe.Add(a, uint32(do)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = ft
	u = D
	ac = aP
	ds = do
	dt = b8
	v = ft
	goto X
bl:
	fW = base.B2i32(D&3 == 0)
	if D&3 == 0 {
		goto bn
	}
	dn = fW
	goto bm
S:
	dq = 0
	dr = 1
	m.StepsLeft = b - 1
	Fn6954(m, ab, dq, dr)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == dr {
		h = ab
		i = aM
		j = q
		k = aO
		l = aN
		n = b4
		p = de
		o = dq
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	fv = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = fv
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = fv
	goto W
Y:
	aQ = c + 20
	f = c + 16
	g = c + 12
	goto Z
aa:
	m.StepsLeft = b - 1
	f5 = Fn5171(m, q, aQ, f, g)
	a = m.M
	b = m.StepsLeft
	du = 1
	f6 = m.G1
	if f6 == du {
		h = u
		i = ac
		j = q
		k = aQ
		l = f
		n = g
		p = v
		o = du
		goto a
	}
	cd = f5
	goto ab
ac:
	Q = cd
	goto ad
ae:
	if Q != 0 {
		s = ac
		d = q
		r = Q
		goto b
	}
	if ac != 0 {
		s = ac
		d = q
		r = Q
		goto b
	}
	if u&1 != 0 {
		goto u
	}
	f9 = base.B2i32(u == 0)
	if u == 0 {
		s = f9
		d = q
		r = Q
		goto b
	}
	dv = u & 2
	if dv != 0 {
		s = dv
		d = q
		r = Q
		goto b
	}
	ga = *(*int32)(unsafe.Add(a, uint32(u)))
	if ga&31 == 10 {
		goto u
	}
	dw = *(*int32)(unsafe.Add(a, uint32(u)))
	gb = base.B2i32(dw&31 != 15)
	if dw&31 != 15 {
		s = gb
		d = q
		r = Q
		goto b
	}
u:
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if t&1 == 0 {
		goto bo
	}
bp:
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if E&1 != 0 {
		eE = u
		bd = E
		eF = q
		eG = t
		fu = v
		goto aZ
	}
	if E == 0 {
		s = E
		d = q
		r = t
		goto b
	}
	if E&2 != 0 {
		s = E
		d = q
		r = t
		goto b
	}
	ge = *(*int32)(unsafe.Add(a, uint32(E)))
	if ge&31 != 10 {
		s = E
		d = q
		r = t
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dA = base.B2i32(dz == 0)
	if dz == 0 {
		x = u
		G = E
		be = dA
		y = t
		O = v
		goto t
	}
	aR = E
	aS = dA
	aT = t
	goto af
bo:
	gc = base.B2i32(t == 0)
	if t == 0 {
		s = gc
		d = q
		r = t
		goto b
	}
	dx = t & 2
	if dx != 0 {
		s = dx
		d = q
		r = t
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(t)))
	gd = base.B2i32(dy&31 != 10)
	if dy&31 != 10 {
		s = gd
		d = q
		r = t
		goto b
	}
	goto bp
ag:
	m.StepsLeft = b - 1
	gg = Fn1664(m, aR, 3)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		h = u
		i = aR
		j = aS
		k = aT
		l = f
		n = g
		p = v
		o = 2
		goto a
	}
	ce = gg
	goto ah
ai:
	aU = u
	goto aj
ak:
	if aU != 0 {
		U = aU
		goto c
	}
	dB = d & 3
	if dB != 0 {
		U = dB
		goto c
	}
	dC = *(*int32)(unsafe.Add(a, uint32(d)))
	gl = base.B2i32(dC&31 != 8)
	if dC&31 != 8 {
		U = gl
		goto c
	}
	gm = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aV = gm
	goto al
am:
	dD = 0
	gp = m.G1
	if gp == 2 {
		goto bq
	}
	ap = aV
	cg = 3169
	dE = dD
br:
	gx = m.G1
	if gx == 2 {
		goto bs
	}
	dF = dD
bt:
	gE = m.G1
	if gE == 0 {
		goto bu
	}
	aq = dE
bv:
	gF = m.G1
	dG = 0
	if base.B2i32(gF == dG)|base.B2i32(dF == dG) != 0 {
		goto bw
	}
	aW = ap
bx:
	gI = m.G1
	if gI == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gU = m.G1
	if gU == 1 {
		h = aV
		i = s
		j = d
		k = r
		l = f
		n = g
		p = v
		o = 3
		goto a
	}
	aY = ci
	goto an
bq:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 12
	gt = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(gt)))
	gu = *(*int32)(unsafe.Add(a, uint32(cf)))
	gv = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	ap = gu
	cg = gv
	dE = gw
	goto br
bz:
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = dH
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 4
	gQ = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ap
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = aq
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 12
	ci = 0
	goto k
bs:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 4
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	dF = gD
	goto bt
bu:
	if ap != 0 {
		aq = 0
		goto bv
	}
	ci = 1
	goto k
bw:
	dH = 0
	m.StepsLeft = b - 1
	gG = Fn6971(m, ap, cg, dH)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		goto bz
	}
	aW = gG
	goto bx
by:
	if aW == 0 {
		aX = aq
		goto l
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aW+8)))
	if dI == 0 {
		aX = aq
		goto l
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	if gJ&15 == 7 {
		aX = aq
		goto l
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = int32(uint32(gK)>>20) & 1
l:
	ci = aX
	goto k
ao:
	gW = base.B2i32(aY == 0)
	if aY == 0 {
		U = gW
		goto c
	}
	ar = c + 24
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn3086(m, d, 1351, ar)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		h = ar
		i = s
		j = d
		k = r
		l = f
		n = g
		p = v
		o = 4
		goto a
	}
	goto ar
at:
	cj = 0
	g1 = m.G1
	if g1 == 2 {
		goto bA
	}
	F = 10
	cl = cj
	dJ = cj
bB:
	g9 = m.G1
	if g9 == 2 {
		goto bC
	}
	dK = cj
bD:
	hg = m.G1
	if hg == 0 {
		goto bE
	}
	ad = dJ
bF:
	hi = m.G1
	dM = 0
	if base.B2i32(hi == dM)|base.B2i32(dK == dM) != 0 {
		goto bG
	}
	N = cl
bH:
	hl = m.G1
	if hl == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	hx = m.G1
	if hx == 1 {
		h = U
		i = s
		j = d
		k = r
		l = f
		n = g
		p = v
		o = 5
		goto a
	}
	w = dY
	goto au
bA:
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 - 12
	g5 = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(g5)))
	g6 = *(*int32)(unsafe.Add(a, uint32(ck)))
	g7 = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	g8 = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	F = g6
	cl = g8
	dJ = g7
	goto bB
bJ:
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = dN
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 4
	ht = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(co))) = F
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(co)+8)) = ad
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + 12
	dY = 0
	goto v
bC:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 4
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	dK = hf
	goto bD
bE:
	hh = m.G0
	dL = hh - 16
	m.G0 = dL
	ad = dL
	goto bF
bG:
	dN = 0
	m.StepsLeft = b - 1
	hj = Fn1414(m, dN, F)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		goto bJ
	}
	N = hj
	goto bH
bI:
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = N
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	if hm&32 != 0 {
		goto bK
	}
	hn = *(*int32)(unsafe.Add(a, uint32(N+20)))
	cm = hn
bL:
	if F == 0 {
		goto w
	}
	dO = F & 7
	if dO == 0 {
		goto bM
	}
	cn = cm
	dP = dO
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = 2
	dQ = cn + 4
	dR = dP - 1
	if dR != 0 {
		cn = dQ
		dP = dR
		goto bN
	}
	dS = dQ
	dT = F & -8
bO:
	if uint32(F) < 8 {
		goto w
	}
	ae = dS
	dU = dT
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = 8589934594
	*(*int64)(unsafe.Add(a, uint32(ae))) = b3
	*(*int64)(unsafe.Add(a, uint32(ae+24))) = b3
	*(*int64)(unsafe.Add(a, uint32(ae+16))) = b3
	dV = 8
	*(*int64)(unsafe.Add(a, uint32(ae+dV))) = b3
	dW = dU - dV
	if dW != 0 {
		ae = ae + 32
		dU = dW
		goto bP
	}
w:
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ad + 12
	dX = *(*int32)(unsafe.Add(a, uint32(N)))
	if dX&8192 != 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(N+12))) = F
bR:
	m.G0 = ad + 16
	dY = N
	goto v
bK:
	cm = N + 12
	goto bL
bM:
	dS = cm
	dT = F
	goto bO
bQ:
	*(*int32)(unsafe.Add(a, uint32(N))) = dX&-4161537 | F<<15
	goto bR
av:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn1446(m, w, 2)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		h = U
		i = w
		j = d
		k = r
		l = f
		n = g
		p = v
		o = 6
		goto a
	}
	goto ay
az:
	dZ = *(*int32)(unsafe.Add(a, uint32(w)))
	d0 = dZ & 2048
	if d0 != 0 {
		goto bS
	}
	cp = 0
	hC = m.G0
	cq = hC - 16
	m.G0 = cq
	d1 = *(*int32)(unsafe.Add(a, _consts[40]))
	if d1 == cp {
		goto bT
	}
	aZ = d1
bU:
	if aZ != 0 {
		goto bV
	}
bW:
	cs = aZ
x:
	m.StepsLeft = b - 1
	hF = Fn2800(m, cs)
	a = m.M
	b = m.StepsLeft
	d3 = hF
bX:
	m.StepsLeft = b - 1
	Fn2895(m, d3, w)
	a = m.M
	b = m.StepsLeft
	m.G0 = cq + 16
	hH = *(*int32)(unsafe.Add(a, uint32(w)))
	d4 = hH
bY:
	if d4&8192 != 0 {
		goto bZ
	}
	hI = *(*int32)(unsafe.Add(a, uint32(w+20)))
	V = hI
b0:
	n9 = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(V)+32)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(V))) = od
	R = V
	ct = d0
	goto aA
bS:
	d4 = dZ
	goto bY
b1:
	hG = *(*int32)(unsafe.Add(a, uint32(aZ+328)))
	d3 = hG
	goto bX
bT:
	cr = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(cq)+12)) = cr
	if cr == 0 {
		cs = cp
		goto x
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(cr+28)))
	if d2 == 0 {
		cs = cp
		goto x
	}
	hD = *(*int32)(unsafe.Add(a, uint32(d2+12)))
	aZ = hD
	goto bU
bV:
	hE = *(*int32)(unsafe.Add(a, _consts[41]))
	if hE == 0 {
		goto b1
	}
	goto bW
bZ:
	V = w + 12
	goto b0
aB:
	a0 = 0
	hK = m.G1
	if hK == 2 {
		goto b2
	}
	cu = d
	a1 = 3169
	cv = a0
	as = 1352
	cw = w
	d5 = a0
b3:
	hV = m.G1
	if hV == 2 {
		goto b4
	}
	cx = a0
b5:
	h2 = m.G1
	if h2 == 0 {
		goto b6
	}
	a2 = cu
	cz = cv
	at = d5
b7:
	h4 = m.G1
	if a2 != 0 {
		goto b8
	}
	d6 = 1
b9:
	cA = 0
	h5 = m.G1
	if base.B2i32(h5 == cA)|base.B2i32(cx == cA) != 0 {
		goto ca
	}
	d7 = cA
cb:
	if d7 != 0 {
		goto cc
	}
	cB = cz
cd:
	h8 = m.G1
	if h8 == 0 {
		goto ce
	}
	cC = a2
	cD = a1
cf:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(cx == 1) != 0 {
		goto cg
	}
	eb = as
ch:
	ic = m.G1
	if ic == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	in = m.G1
	if in == 1 {
		h = R
		i = w
		j = d
		k = ct
		l = f
		n = g
		p = v
		o = 7
		goto a
	}
	eh = eg
	goto aC
b2:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 24
	hO = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(hO)))
	hP = *(*int32)(unsafe.Add(a, uint32(af)))
	hQ = *(*int32)(unsafe.Add(a, uint32(af)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(af)+8))
	hS = *(*int32)(unsafe.Add(a, uint32(af)+12))
	hT = *(*int32)(unsafe.Add(a, uint32(af)+16))
	hU = *(*int32)(unsafe.Add(a, uint32(af)+20))
	cu = hP
	a1 = hQ
	cv = hR
	as = hS
	cw = hT
	d5 = hU
	goto b3
z:
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ef
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 4
	ij = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ec
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ed
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ee
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = cw
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = at
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 24
	eg = 0
	goto y
b4:
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY - 4
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	cx = h1
	goto b5
b6:
	h3 = m.G0
	W = h3 - 32
	m.G0 = W
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = cy
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = cv
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = a0
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = cu
	a2 = base.B2i32(as == cy)
	cz = cy
	at = W
	goto b7
b8:
	d6 = h4
	goto b9
ca:
	d7 = d6
	goto cb
cc:
	d8 = 0
	m.StepsLeft = b - 1
	h6 = Fn4766(m, as, cw, d8, -1)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		ec = a2
		ed = a1
		ee = cz
		ef = d8
		goto z
	}
	cB = h6
	goto cd
ce:
	d9 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(at)+28)) = d9
	cC = at + 8
	cD = d9
	goto cf
cg:
	m.StepsLeft = b - 1
	ia = Fn7136(m, 4055, cC, cB, cD)
	a = m.M
	b = m.StepsLeft
	ea = 1
	ib = m.G1
	if ib == ea {
		ec = cC
		ed = cD
		ee = cB
		ef = ea
		goto z
	}
	eb = ia
	goto ch
ci:
	m.G0 = at + 32
	eg = eb
	goto y
aD:
	oe = *(*int64)(unsafe.Add(a, uint32(R)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(R)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = of
	og = *(*int64)(unsafe.Add(a, uint32(R)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = oi
	ei = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ei
	ip = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = ip
	goto aE
aF:
	ir = *(*int32)(unsafe.Add(a, uint32(c)+60))
	av = base.B2i32(ir == 0)
	goto aG
aH:
	if av != 0 {
		ev = av
		b2 = v
		goto aL
	}
	n6 = *(*float64)(unsafe.Add(a, uint32(c)+40))
	n7 = *(*float64)(unsafe.Add(a, uint32(c)+48))
	b1 = base.F64_add(n6, n7)
	goto aI
aJ:
	a3 = 0
	iu = m.G1
	if iu == 2 {
		goto cj
	}
	df = b1
	el = a3
	em = a3
	en = a3
ck:
	iC = m.G1
	if iC == 2 {
		goto cl
	}
	cF = a3
cm:
	iJ = m.G1
	if iJ == 0 {
		goto cn
	}
	a5 = el
	a6 = em
	cH = en
co:
	iM = m.G1
	ep = 0
	if base.B2i32(iM == ep)|base.B2i32(cF == ep) != 0 {
		goto cp
	}
	S = a5
cq:
	iP = m.G1
	if iP == 0 {
		goto cr
	}
	cI = a6
cs:
	iQ = m.G1
	if iQ == 0 {
		goto ct
	}
cu:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(cF == 1) != 0 {
		goto cv
	}
e:
	iU = m.G1
	if iU == 0 {
		goto cw
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	i4 = m.G1
	if i4 == 1 {
		h = av
		i = cE
		j = d
		k = au
		l = f
		n = g
		p = b1
		o = 8
		goto a
	}
	cJ = eu
	goto aK
cj:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 20
	iy = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(iy)))
	n8 = *(*float64)(unsafe.Add(a, uint32(a4)))
	iz = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	iA = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	iB = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	df = n8
	el = iB
	em = iz
	en = iA
	goto ck
B:
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = et
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 4
	i0 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*float64)(unsafe.Add(a, uint32(a7))) = df
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = er
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = es
	*(*int32)(unsafe.Add(a, uint32(a7)+16)) = cH
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + 20
	eu = 0
	goto A
cl:
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF - 4
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	cF = iI
	goto cm
cn:
	iK = m.G0
	cG = iK - 16
	m.G0 = cG
	eo = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = eo
	iL = *(*int32)(unsafe.Add(a, _consts[10]))
	a5 = eo
	a6 = iL
	cH = cG
	goto co
cp:
	m.StepsLeft = b - 1
	iN = Fn2814(m, a5, a6, 4, 20)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == 1 {
		er = a5
		es = a6
		et = 0
		goto B
	}
	S = iN
	goto cq
cr:
	*(*float64)(unsafe.Add(a, uint32(S+12))) = df
	cI = base.B2i32(S == 0)
	goto cs
ct:
	if cI != 0 {
		goto e
	}
	if S&3 != 0 {
		goto e
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if iR&8 != 0 {
		goto e
	}
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn6784(m, S)
	a = m.M
	b = m.StepsLeft
	eq = 1
	iT = m.G1
	if iT == eq {
		er = S
		es = cI
		et = eq
		goto B
	}
	goto e
cw:
	m.G0 = cH + 16
	eu = S
	goto A
aM:
	ew = *(*int32)(unsafe.Add(a, uint32(c)+32))
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aw = i7
	a8 = base.B2i32(ew == 0)
	a9 = ew
	goto aN
aO:
	if a8 != 0 {
		ax = aw
		eD = a8
		goto aU
	}
	ex = 1
	ba = a9<<(uint(ex)%32) | ex
	goto aP
aQ:
	ja = m.G1
	if ja == 2 {
		goto cx
	}
	bb = ba
	cK = aw
cy:
	jh = m.G1
	ji = m.G1
	if ji == 2 {
		goto cz
	}
	ez = 0
cA:
	if base.B2i32(jh == 0)|base.B2i32(ez == 0) != 0 {
		goto cB
	}
	eA = bb
cC:
	jr = m.G1
	if jr == 0 {
		goto cD
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	jB = m.G1
	if jB == 1 {
		h = aw
		i = ba
		j = a9
		k = au
		l = f
		n = g
		p = b2
		o = 9
		goto a
	}
	cL = eC
	goto aR
cx:
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd - 8
	je = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(je)))
	jf = *(*int32)(unsafe.Add(a, uint32(ey)))
	jg = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	bb = jf
	cK = jg
	goto cy
cE:
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = 0
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 4
	jx = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = bb
	*(*int32)(unsafe.Add(a, uint32(eB)+4)) = cK
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA + 8
	eC = 0
	goto C
cz:
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl - 4
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	ez = jo
	goto cA
cB:
	m.StepsLeft = b - 1
	jp = Fn4271(m, bb, cK)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		goto cE
	}
	eA = jp
	goto cC
cD:
	eC = eA
	goto C
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cL
	goto aT
aV:
	cM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jE = base.B2i32(cM == 10)
	if cM == 10 {
		aL = ax
		goto d
	}
	cN = jE
	bc = cM
	goto aW
aX:
	m.StepsLeft = b - 1
	jG = Fn5225(m, bc, ax)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		h = ax
		i = cN
		j = bc
		k = au
		l = f
		n = g
		p = b2
		o = 10
		goto a
	}
	cO = jG
	goto aY
a0:
	eH = bd - 2
	jK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if jK != 0 {
		goto cF
	}
	eI = bd
cG:
	eJ = eI
	eK = eH
	goto a1
cF:
	eI = eH
	goto cG
a2:
	m.StepsLeft = b - 1
	jM = Fn4309(m, G, y)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == 1 {
		h = x
		i = G
		j = be
		k = y
		l = f
		n = g
		p = O
		o = 11
		goto a
	}
	bf = jM
	goto a3
a4:
	jP = base.B2i32(bf == 0)
	if bf == 0 {
		aL = x
		goto d
	}
	cP = jP
	goto a5
a6:
	cQ = 0
	jR = m.G1
	if jR == 2 {
		goto cH
	}
	ah = G
	X = y
	eL = cQ
	eM = cQ
cI:
	j0 = m.G1
	if j0 == 2 {
		goto cJ
	}
	ay = cQ
cK:
	j7 = m.G1
	if j7 == 0 {
		goto cL
	}
	z = eL
	bh = eM
cM:
	j9 = m.G1
	if bh != 0 {
		goto cN
	}
	eO = 1
cO:
	if eO != 0 {
		goto cP
	}
	H = ah
cQ:
	ke = m.G1
	if ke != 0 {
		goto cR
	}
	az = base.B2i32(H == 0)
cS:
	kf = m.G1
	if kf == 0 {
		goto cT
	}
cU:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(ay == 1) != 0 {
		goto cV
	}
	cS = H
cW:
	kk = m.G1
	if kk == 0 {
		cT = cS
		goto D
	}
	aA = cS
m:
	kl = m.G1
	if kl == 0 {
		goto cX
	}
	bi = aA
	bj = X
cY:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(ay == 2) != 0 {
		goto cZ
	}
c0:
	ko = m.G1
	if ko == 0 {
		goto c1
	}
	bk = bi
c2:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(ay == 3) != 0 {
		goto c3
	}
	eS = bk
c4:
	cT = eS
D:
	ku = m.G1
	if ku == 0 {
		goto c5
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	kE = m.G1
	if kE == 1 {
		h = x
		i = G
		j = cP
		k = y
		l = f
		n = g
		p = O
		o = 12
		goto a
	}
	bq = eT
	goto a7
cH:
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU - 16
	jV = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(jV)))
	jW = *(*int32)(unsafe.Add(a, uint32(bg)))
	jX = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	jY = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	jZ = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	ah = jW
	X = jZ
	eL = jX
	eM = jY
	goto cI
f:
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = bo
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz + 4
	kA = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bl
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = bn
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD + 16
	eT = 0
	goto E
cJ:
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 - 4
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	ay = j6
	goto cK
cL:
	j8 = m.G0
	eN = j8 - 16
	m.G0 = eN
	z = eN
	bh = base.B2i32(ah&1 == 0)
	goto cM
cN:
	eO = j9
	goto cO
cP:
	ka = m.G1
	eP = 0
	if base.B2i32(ka == eP)|base.B2i32(ay == eP) != 0 {
		goto c6
	}
	cR = ah
c7:
	kd = m.G1
	if kd == 0 {
		cT = cR
		goto D
	}
	H = cR
	goto cQ
c6:
	m.StepsLeft = b - 1
	kb = Fn4272(m, ah, X)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		bl = ah
		bm = X
		bn = bh
		bo = 0
		goto f
	}
	cR = kb
	goto c7
cR:
	az = bh
	goto cS
cT:
	if az != 0 {
		aA = H
		goto m
	}
	if H&2 != 0 {
		aA = H
		goto m
	}
	kg = *(*int32)(unsafe.Add(a, uint32(H)))
	if kg&31 != 10 {
		aA = H
		goto m
	}
	goto cU
cV:
	m.StepsLeft = b - 1
	ki = Fn1664(m, H, X)
	a = m.M
	b = m.StepsLeft
	eQ = 1
	kj = m.G1
	if kj == eQ {
		bl = H
		bm = X
		bn = az
		bo = eQ
		goto f
	}
	cS = ki
	goto cW
cX:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = X
	bi = z + 12
	bj = z + 8
	goto cY
cZ:
	m.StepsLeft = b - 1
	Fn4236(m, bi, bj)
	a = m.M
	b = m.StepsLeft
	kn = m.G1
	if kn == 1 {
		bl = bi
		bm = bj
		bn = az
		bo = 2
		goto f
	}
	goto c0
c1:
	kp = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(z))) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bk = kq
	goto c2
c3:
	eR = 1
	m.StepsLeft = b - 1
	ks = Fn6978(m, bk, 45, eR, z)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == eR {
		bl = bk
		bm = bj
		bn = az
		bo = 3
		goto f
	}
	eS = ks
	goto c4
c5:
	m.G0 = z + 16
	eT = cT
	goto E
a8:
	cU = 0
	kG = m.G1
	if kG == 2 {
		goto c8
	}
	ai = bq
	Y = 3
	eU = cU
	eV = cU
c9:
	kP = m.G1
	if kP == 2 {
		goto da
	}
	aB = cU
db:
	kW = m.G1
	if kW == 0 {
		goto dc
	}
	A = eU
	bs = eV
dd:
	kY = m.G1
	if bs != 0 {
		goto de
	}
	eX = 1
df:
	if eX != 0 {
		goto dg
	}
	I = ai
dh:
	k3 = m.G1
	if k3 != 0 {
		goto di
	}
	aC = base.B2i32(I == 0)
dj:
	k4 = m.G1
	if k4 == 0 {
		goto dk
	}
dl:
	k6 = m.G1
	if base.B2i32(k6 == 0)|base.B2i32(aB == 1) != 0 {
		goto dm
	}
	cW = I
dn:
	k9 = m.G1
	if k9 == 0 {
		cX = cW
		goto F
	}
	aD = cW
n:
	la = m.G1
	if la == 0 {
		goto do
	}
	bt = aD
	bu = Y
dp:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(aB == 2) != 0 {
		goto dq
	}
dr:
	ld = m.G1
	if ld == 0 {
		goto ds
	}
	bv = bt
dt:
	lg = m.G1
	if base.B2i32(lg == 0)|base.B2i32(aB == 3) != 0 {
		goto du
	}
	e1 = bv
dv:
	cX = e1
F:
	lj = m.G1
	if lj == 0 {
		goto dw
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	lt = m.G1
	if lt == 1 {
		h = x
		i = G
		j = bq
		k = y
		l = f
		n = g
		p = O
		o = 13
		goto a
	}
	aj = e2
	goto a9
c8:
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ - 16
	kK = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(kK)))
	kL = *(*int32)(unsafe.Add(a, uint32(br)))
	kM = *(*int32)(unsafe.Add(a, uint32(br)+8))
	kN = *(*int32)(unsafe.Add(a, uint32(br)+12))
	kO = *(*int32)(unsafe.Add(a, uint32(br)+4))
	ai = kL
	Y = kO
	eU = kM
	eV = kN
	goto c9
g:
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = bz
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo + 4
	lp = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bw
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = by
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls + 16
	e2 = 0
	goto G
da:
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS - 4
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	aB = kV
	goto db
dc:
	kX = m.G0
	eW = kX - 16
	m.G0 = eW
	A = eW
	bs = base.B2i32(ai&1 == 0)
	goto dd
de:
	eX = kY
	goto df
dg:
	kZ = m.G1
	eY = 0
	if base.B2i32(kZ == eY)|base.B2i32(aB == eY) != 0 {
		goto dx
	}
	cV = ai
dy:
	k2 = m.G1
	if k2 == 0 {
		cX = cV
		goto F
	}
	I = cV
	goto dh
dx:
	m.StepsLeft = b - 1
	k0 = Fn4271(m, ai, Y)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == 1 {
		bw = ai
		bx = Y
		by = bs
		bz = 0
		goto g
	}
	cV = k0
	goto dy
di:
	aC = bs
	goto dj
dk:
	if aC != 0 {
		aD = I
		goto n
	}
	if I&2 != 0 {
		aD = I
		goto n
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if k5&31 != 10 {
		aD = I
		goto n
	}
	goto dl
dm:
	m.StepsLeft = b - 1
	k7 = Fn1659(m, I, Y)
	a = m.M
	b = m.StepsLeft
	eZ = 1
	k8 = m.G1
	if k8 == eZ {
		bw = I
		bx = Y
		by = aC
		bz = eZ
		goto g
	}
	cW = k7
	goto dn
do:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = Y
	bt = A + 12
	bu = A + 8
	goto dp
dq:
	m.StepsLeft = b - 1
	Fn4236(m, bt, bu)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		bw = bt
		bx = bu
		by = aC
		bz = 2
		goto g
	}
	goto dr
ds:
	le = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(A))) = le
	lf = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bv = lf
	goto dt
du:
	e0 = 1
	m.StepsLeft = b - 1
	lh = Fn6978(m, bv, 43, e0, A)
	a = m.M
	b = m.StepsLeft
	li = m.G1
	if li == e0 {
		bw = bv
		bx = bu
		by = aC
		bz = 3
		goto g
	}
	e1 = lh
	goto dv
dw:
	m.G0 = A + 16
	e2 = cX
	goto G
ba:
	cY = 0
	lv = m.G1
	if lv == 2 {
		goto dz
	}
	ak = G
	Z = y
	e3 = cY
	e4 = cY
dA:
	lE = m.G1
	if lE == 2 {
		goto dB
	}
	aE = cY
dC:
	lL = m.G1
	if lL == 0 {
		goto dD
	}
	B = e3
	bC = e4
dE:
	lN = m.G1
	if bC != 0 {
		goto dF
	}
	e6 = 1
dG:
	if e6 != 0 {
		goto dH
	}
	J = ak
dI:
	lS = m.G1
	if lS != 0 {
		goto dJ
	}
	aF = base.B2i32(J == 0)
dK:
	lT = m.G1
	if lT == 0 {
		goto dL
	}
dM:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(aE == 1) != 0 {
		goto dN
	}
	c0 = J
dO:
	lY = m.G1
	if lY == 0 {
		c1 = c0
		goto H
	}
	aG = c0
o:
	lZ = m.G1
	if lZ == 0 {
		goto dP
	}
	bD = aG
	bE = Z
dQ:
	l3 = m.G1
	if base.B2i32(l3 == 0)|base.B2i32(aE == 2) != 0 {
		goto dR
	}
dS:
	l5 = m.G1
	if l5 == 0 {
		goto dT
	}
	bF = bD
dU:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(aE == 3) != 0 {
		goto dV
	}
	fa = bF
dW:
	c1 = fa
H:
	mb = m.G1
	if mb == 0 {
		goto dX
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	ml = m.G1
	if ml == 1 {
		h = x
		i = G
		j = aj
		k = y
		l = f
		n = g
		p = O
		o = 14
		goto a
	}
	bL = fb
	goto bb
dz:
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly - 16
	lz = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(lz)))
	lA = *(*int32)(unsafe.Add(a, uint32(bB)))
	lB = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	lC = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	lD = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	ak = lA
	Z = lD
	e3 = lB
	e4 = lC
	goto dA
h:
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(md))) = bJ
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg + 4
	mh = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bG
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = bI
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk + 16
	fb = 0
	goto I
dB:
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH - 4
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	aE = lK
	goto dC
dD:
	lM = m.G0
	e5 = lM - 16
	m.G0 = e5
	B = e5
	bC = base.B2i32(ak&1 == 0)
	goto dE
dF:
	e6 = lN
	goto dG
dH:
	lO = m.G1
	e7 = 0
	if base.B2i32(lO == e7)|base.B2i32(aE == e7) != 0 {
		goto dY
	}
	cZ = ak
dZ:
	lR = m.G1
	if lR == 0 {
		c1 = cZ
		goto H
	}
	J = cZ
	goto dI
dY:
	m.StepsLeft = b - 1
	lP = Fn4271(m, ak, Z)
	a = m.M
	b = m.StepsLeft
	lQ = m.G1
	if lQ == 1 {
		bG = ak
		bH = Z
		bI = bC
		bJ = 0
		goto h
	}
	cZ = lP
	goto dZ
dJ:
	aF = bC
	goto dK
dL:
	if aF != 0 {
		aG = J
		goto o
	}
	if J&2 != 0 {
		aG = J
		goto o
	}
	lU = *(*int32)(unsafe.Add(a, uint32(J)))
	if lU&31 != 10 {
		aG = J
		goto o
	}
	goto dM
dN:
	m.StepsLeft = b - 1
	lW = Fn1659(m, J, Z)
	a = m.M
	b = m.StepsLeft
	e8 = 1
	lX = m.G1
	if lX == e8 {
		bG = J
		bH = Z
		bI = aF
		bJ = e8
		goto h
	}
	c0 = lW
	goto dO
dP:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = Z
	bD = B + 12
	bE = B + 8
	goto dQ
dR:
	m.StepsLeft = b - 1
	Fn4236(m, bD, bE)
	a = m.M
	b = m.StepsLeft
	l4 = m.G1
	if l4 == 1 {
		bG = bD
		bH = bE
		bI = aF
		bJ = 2
		goto h
	}
	goto dS
dT:
	l6 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(B))) = l6
	l7 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bF = l7
	goto dU
dV:
	e9 = 1
	m.StepsLeft = b - 1
	l9 = Fn6978(m, bF, 43, e9, B)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == e9 {
		bG = bF
		bH = bE
		bI = aF
		bJ = 3
		goto h
	}
	fa = l9
	goto dW
dX:
	m.G0 = B + 16
	fb = c1
	goto I
bc:
	m.StepsLeft = b - 1
	mn = Fn4266(m, aj, bL)
	a = m.M
	b = m.StepsLeft
	mo = m.G1
	if mo == 1 {
		h = x
		i = bL
		j = aj
		k = y
		l = f
		n = g
		p = O
		o = 15
		goto a
	}
	bM = mn
	goto bd
be:
	fc = 0
	mq = m.G1
	if mq == 2 {
		goto d0
	}
	al = bM
	aH = 5
	fd = fc
d1:
	my = m.G1
	if my == 2 {
		goto d2
	}
	bN = fc
d3:
	mF = m.G1
	fe = 1
	mG = m.G1
	if mG != 0 {
		goto d4
	}
	bO = base.B2i32(al&fe == 0)
d5:
	if bO != 0 {
		goto d6
	}
	ff = fe
d7:
	if ff != 0 {
		goto d8
	}
	K = al
d9:
	mL = m.G1
	if mL != 0 {
		goto ea
	}
	bP = base.B2i32(K == 0)
eb:
	mM = m.G1
	if mM == 0 {
		goto ec
	}
ed:
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(bN == 1) != 0 {
		goto ee
	}
	c4 = K
ef:
	mR = m.G1
	if mR == 0 {
		goto eg
	}
	am = c4
p:
	mS = m.G1
	if base.B2i32(mS == 0)|base.B2i32(bN == 2) != 0 {
		goto eh
	}
	fi = am
ei:
	mV = m.G1
	if mV == 0 {
		goto ej
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m5 = m.G1
	if m5 == 1 {
		h = x
		i = bM
		j = aj
		k = y
		l = f
		n = g
		p = O
		o = 16
		goto a
	}
	c9 = bQ
	goto bf
d0:
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt - 12
	mu = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(mu)))
	mv = *(*int32)(unsafe.Add(a, uint32(c2)))
	mw = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	mx = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	al = mv
	aH = mx
	fd = mw
	goto d1
q:
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = c7
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 + 4
	m1 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = c5
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(c8)+8)) = c6
	m2 = m.G2
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = m4 + 12
	bQ = 0
	goto i
d2:
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB - 4
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	bN = mE
	goto d3
d4:
	bO = fd
	goto d5
d6:
	ff = mF
	goto d7
d8:
	mH = m.G1
	fg = 0
	if base.B2i32(mH == fg)|base.B2i32(bN == fg) != 0 {
		goto ek
	}
	c3 = al
el:
	mK = m.G1
	if mK == 0 {
		goto em
	}
	K = c3
	goto d9
ek:
	m.StepsLeft = b - 1
	mI = Fn4265(m, al, aH, 3697)
	a = m.M
	b = m.StepsLeft
	mJ = m.G1
	if mJ == 1 {
		c5 = al
		c6 = bO
		c7 = 0
		goto q
	}
	c3 = mI
	goto el
em:
	bQ = c3
	goto i
ea:
	bP = bO
	goto eb
ec:
	if bP != 0 {
		am = K
		goto p
	}
	if K&2 != 0 {
		am = K
		goto p
	}
	mN = *(*int32)(unsafe.Add(a, uint32(K)))
	if mN&31 != 10 {
		am = K
		goto p
	}
	goto ed
ee:
	m.StepsLeft = b - 1
	mP = Fn1671(m, K, aH)
	a = m.M
	b = m.StepsLeft
	fh = 1
	mQ = m.G1
	if mQ == fh {
		c5 = K
		c6 = bP
		c7 = fh
		goto q
	}
	c4 = mP
	goto ef
eg:
	bQ = c4
	goto i
eh:
	m.StepsLeft = b - 1
	mT = Fn4296(m, am, aH)
	a = m.M
	b = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		c5 = am
		c6 = bP
		c7 = 2
		goto q
	}
	fi = mT
	goto ei
ej:
	bQ = fi
	goto i
bg:
	da = 0
	m7 = m.G1
	if m7 == 2 {
		goto en
	}
	an = c9
	aa = x
	fj = da
	fk = da
eo:
	ng = m.G1
	if ng == 2 {
		goto ep
	}
	aI = da
eq:
	nn = m.G1
	if nn == 0 {
		goto er
	}
	C = fj
	bS = fk
es:
	np = m.G1
	if bS != 0 {
		goto et
	}
	fm = 1
eu:
	if fm != 0 {
		goto ev
	}
	L = an
ew:
	nu = m.G1
	if nu != 0 {
		goto ex
	}
	aJ = base.B2i32(L == 0)
ey:
	nv = m.G1
	if nv == 0 {
		goto ez
	}
eA:
	nx = m.G1
	if base.B2i32(nx == 0)|base.B2i32(aI == 1) != 0 {
		goto eB
	}
	dc = L
eC:
	nA = m.G1
	if nA == 0 {
		dd = dc
		goto J
	}
	aK = dc
r:
	nB = m.G1
	if nB == 0 {
		goto eD
	}
	bT = aK
	bU = aa
eE:
	nC = m.G1
	if base.B2i32(nC == 0)|base.B2i32(aI == 2) != 0 {
		goto eF
	}
eG:
	nE = m.G1
	if nE == 0 {
		goto eH
	}
	bV = bT
eI:
	nH = m.G1
	if base.B2i32(nH == 0)|base.B2i32(aI == 3) != 0 {
		goto eJ
	}
	fq = bV
eK:
	dd = fq
J:
	nK = m.G1
	if nK == 0 {
		goto eL
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	nU = m.G1
	if nU == 1 {
		h = x
		i = c9
		j = aj
		k = y
		l = f
		n = g
		p = O
		o = 17
		goto a
	}
	fs = fr
	goto bh
en:
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na - 16
	nb = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(nb)))
	nc = *(*int32)(unsafe.Add(a, uint32(bR)))
	nd = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	ne = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	nf = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	an = nc
	aa = nf
	fj = nd
	fk = ne
	goto eo
j:
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = bZ
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP + 4
	nQ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = bW
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = bY
	nR = m.G2
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = nT + 16
	fr = 0
	goto K
ep:
	nh = m.G2
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = nj - 4
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	aI = nm
	goto eq
er:
	no = m.G0
	fl = no - 16
	m.G0 = fl
	C = fl
	bS = base.B2i32(an&1 == 0)
	goto es
et:
	fm = np
	goto eu
ev:
	nq = m.G1
	fn = 0
	if base.B2i32(nq == fn)|base.B2i32(aI == fn) != 0 {
		goto eM
	}
	db = an
eN:
	nt = m.G1
	if nt == 0 {
		dd = db
		goto J
	}
	L = db
	goto ew
eM:
	m.StepsLeft = b - 1
	nr = Fn4271(m, an, aa)
	a = m.M
	b = m.StepsLeft
	ns = m.G1
	if ns == 1 {
		bW = an
		bX = aa
		bY = bS
		bZ = 0
		goto j
	}
	db = nr
	goto eN
ex:
	aJ = bS
	goto ey
ez:
	if aJ != 0 {
		aK = L
		goto r
	}
	if L&2 != 0 {
		aK = L
		goto r
	}
	nw = *(*int32)(unsafe.Add(a, uint32(L)))
	if nw&31 != 10 {
		aK = L
		goto r
	}
	goto eA
eB:
	m.StepsLeft = b - 1
	ny = Fn1659(m, L, aa)
	a = m.M
	b = m.StepsLeft
	fo = 1
	nz = m.G1
	if nz == fo {
		bW = L
		bX = aa
		bY = aJ
		bZ = fo
		goto j
	}
	dc = ny
	goto eC
eD:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aa
	bT = C + 12
	bU = C + 8
	goto eE
eF:
	m.StepsLeft = b - 1
	Fn4236(m, bT, bU)
	a = m.M
	b = m.StepsLeft
	nD = m.G1
	if nD == 1 {
		bW = bT
		bX = bU
		bY = aJ
		bZ = 2
		goto j
	}
	goto eG
eH:
	nF = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(C))) = nF
	nG = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bV = nG
	goto eI
eJ:
	fp = 1
	m.StepsLeft = b - 1
	nI = Fn6978(m, bV, 43, fp, C)
	a = m.M
	b = m.StepsLeft
	nJ = m.G1
	if nJ == fp {
		bW = bV
		bX = bU
		bY = aJ
		bZ = 3
		goto j
	}
	fq = nI
	goto eK
eL:
	m.G0 = C + 16
	fr = dd
	goto K
bi:
	m.G0 = c - -64
	m.StepsLeft = b
	return aL
}
func Fn2369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ce, cf, cg, ch, ci, D, cj, ck, cl, cm, ab, ac, ad, ae, cn int32
	var co, cp, cq, cr, cs, ct, cu, aV, cv, cw, cx, cy, cz, l, cA, cB int32
	var cC, cD, cE, cF, cG, cH, r, s, aW, af, E, t, ag, ah, cI, cJ int32
	var cK, cL, cM, cN, cO, d, cP, cQ, ai, k, cR, aX, cS, cT, cU, cV int32
	var cW, aj, cX, cY, cZ, aY, aZ, a0, c0, c1, c2, c3, c4, c5, c6, a1 int32
	var c7, c8, ak, a2, a3, c9, al, a4, F, G, o, am, da, db, a5, a6 int32
	var an, dc, H, dd, a7, de, df, dg, dh, di, ao, dj, dk, dl, ap, I int32
	var a8, dm, a9, dn, do, dp, dq, dr, ds, dt, du, ba, dv, dw, aq, dx int32
	var dy, dz, dA, dB, dC, dD, ar, dE, dF, dG, dH, dI, bb, as, dJ, dK int32
	var dL, dM, dN, dO, dP, at, dQ, dR, dS, bc, dT, au, dU, av, dV, e int32
	var dW, dX, bd, dY, c, dZ, d0, aw, d1, be, d2, d3, d4, d5, d6, ax int32
	var d7, d8, d9, u, ay, bf, ea, eb, ec, ed, ee, ef, eg, bg, eh, ei int32
	var J, ej, bh, bi, ek, el, bj, em, bk, en, eo, ep, eq, er, es, az int32
	var et, eu, ev, bl, ew, bm, ex, K, ey, L, ez, bn, eA, eB, eC, eD int32
	var eE, N, eF, eG, eH, eI, aA, aB, v, bo, eJ, eK, eL, eM, eN, eO int32
	var eP, bp, eQ, eR, aC, aD, eS, bq, eT, eU, br, eV, eW, eX, eY, eZ int32
	var e0, e1, O, e2, e3, e4, bs, e5, bt, aE, e6, bu, e7, e8, e9, fa int32
	var fb, aF, fc, fd, fe, w, aG, bv, ff, fg, fh, fi, fj, fk, fl, bw int32
	var fm, fn, P, fo, bx, by, fp, fq, bz, fr, bA, fs, ft, fu, fv, fw int32
	var fx, aH, fy, fz, fA, bB, fB, bC, fC, Q, fD, bD, bE, aI, fE, bF int32
	var fF, fG, fH, fI, fJ, aJ, fK, fL, fM, x, aK, bG, fN, fO, fP, fQ int32
	var fR, fS, fT, bH, fU, fV, R, fW, bI, bJ, fX, fY, bK, fZ, bL, f0 int32
	var f1, f2, f3, f4, f5, aL, f6, f7, f8, bM, f9, bN, ga, gb, S, gc int32
	var gd, ge, y, gf, gg, gh, bO, gi, gj, gk, gl, gm, T, gn, gp, gq int32
	var gr, aM, aN, U, bP, gs, gt, gu, gv, gw, gx, gy, bQ, gz, gA, aO int32
	var aP, gB, bR, gC, gD, gE, gF, gG, gH, gI, gJ, gK, V, gL, gM, gN int32
	var gO, gP, gQ, gR, gS, z, gT, gU, gV, gW, gX, A, gY, gZ, g0, g1 int32
	var g2, p, bS, aQ, aR, aS, g3, g4, g5, g6, g7, g8, g9, aT, ha, hb int32
	var W, hc, bT, bU, q, bV, bW, X, hd, he, hf, B, Y, hg, bX, hh int32
	var hi, bY, Z, bZ, b0, b1, b2, b3, b4, b5, b6, b7, hj, hk, aU, hl int32
	var hm, hn, ho, b8, hp, b9, ca, cb, cc, cd, hq, hr, hs, ht, hu, hv int32
	var C, hw, hx, hy, hz, hA, hB, f, g, h, i, hC, hD, hE, hF, hG int32
	var hH, n, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, aa, hT, hU int32
	var hV int32
	var hW, hX int64
	_, _, _, _, _, _ = c9, gd, gC, gQ, ho, hB
	j = 0
	ce = m.G1
	if ce == 2 {
		goto n
	}
	ab = l0
	ac = l1
	ad = l2
	ae = l3
o:
	cn = m.G1
	co = m.G1
	if co == 2 {
		goto p
	}
	aV = 0
q:
	if base.B2i32(cn == 0)|base.B2i32(aV == 0) != 0 {
		goto r
	}
s:
	hM = m.G1
	if hM == 0 {
		goto t
	}
	m.StepsLeft = b
	return
n:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 16
	ci = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(D)))
	ck = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ab = cj
	ac = ck
	ad = cl
	ae = cm
	goto o
u:
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = 0
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 4
	hS = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = ae
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 16
	m.StepsLeft = b
	return
p:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aV = cu
	goto q
r:
	cv = m.G1
	if cv == 2 {
		goto v
	}
	r = ab
	s = ac
	aW = j
	af = j
	E = ad
	t = j
	ag = ae
	ah = j
w:
	cI = m.G1
	if cI == 2 {
		goto x
	}
	d = j
y:
	cP = m.G1
	if cP == 0 {
		goto z
	}
	k = aW
A:
	cR = m.G1
	aX = 0
	if base.B2i32(cR == aX)|base.B2i32(d == aX) != 0 {
		goto B
	}
	au = af
C:
	dU = m.G1
	if dU != 0 {
		goto D
	}
	av = base.B2i32(au == 0)
E:
	dV = m.G1
	if dV == 0 {
		goto F
	}
	e = av
G:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(d == 1) != 0 {
		goto H
	}
	c = s
I:
	dZ = m.G1
	if dZ == 0 {
		goto J
	}
	aw = r
K:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(d == 2) != 0 {
		goto L
	}
	bm = aw
M:
	ex = m.G1
	if ex != 0 {
		goto N
	}
	K = base.B2i32(E == 0)
O:
	ey = m.G1
	if ey == 0 {
		goto P
	}
	L = K
Q:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(d == 3) != 0 {
		goto R
	}
	bt = L
S:
	aE = bt
T:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(d == 4) != 0 {
		goto U
	}
	bC = aE
V:
	fC = m.G1
	if fC != 0 {
		goto W
	}
	Q = base.B2i32(t == 0)
X:
	fD = m.G1
	if fD == 0 {
		goto Y
	}
	aI = Q
Z:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(d == 5) != 0 {
		goto aa
	}
	bN = aI
ab:
	ga = m.G1
	if ga == 0 {
		goto ac
	}
	S = bN
ad:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(d == 6) != 0 {
		goto ae
	}
af:
	y = S
d:
	gf = m.G1
	if gf == 0 {
		goto ag
	}
ah:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(d == 7) != 0 {
		goto ai
	}
aj:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(d == 8) != 0 {
		goto ak
	}
al:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(d == 9) != 0 {
		goto am
	}
c:
	hA = m.G1
	if hA == 0 {
		goto an
	}
ao:
	hL = m.G1
	if hL == 1 {
		goto u
	}
	goto s
v:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 32
	cz = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(l)))
	cB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cF = *(*int32)(unsafe.Add(a, uint32(l)+24))
	cG = *(*int32)(unsafe.Add(a, uint32(l)+28))
	cH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	r = cA
	s = cH
	aW = cF
	af = cG
	E = cB
	t = cD
	ag = cC
	ah = cE
	goto w
a:
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = i
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 4
	hH = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(n))) = f
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = h
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 32
	goto ao
x:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	d = cO
	goto y
z:
	cQ = m.G0
	ai = cQ - 32
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+28)) = -1
	k = ai
	goto A
B:
	cS = m.G1
	if cS == 2 {
		goto ap
	}
	aY = j
	aZ = j
	a0 = j
aq:
	c0 = m.G1
	if c0 == 2 {
		goto ar
	}
	a1 = j
as:
	c7 = m.G1
	if c7 == 0 {
		goto at
	}
	F = 0
	G = aY
	o = aZ
	am = a0
au:
	da = m.G1
	if da == 0 {
		goto av
	}
	a5 = am
aw:
	a6 = G
	an = a5
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = m.G1
	if dc == 0 {
		goto ay
	}
	H = a6
az:
	dd = m.G1
	a7 = 0
	if base.B2i32(dd == a7)|base.B2i32(a1 == a7) != 0 {
		goto aA
	}
aB:
	dI = m.G1
	if dI == 0 {
		goto aC
	}
aD:
	as = H
e:
	dJ = m.G1
	if dJ == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dT = m.G1
	if dT == 1 {
		f = r
		g = s
		h = af
		i = 0
		goto a
	}
	au = bc
	goto C
ap:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 12
	cW = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(aj)))
	cY = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	aY = cZ
	aZ = cX
	a0 = cY
	goto aq
aF:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = 0
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(at))) = o
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = H
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 12
	bc = 0
	goto f
ar:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	a1 = c6
	goto as
at:
	c8 = m.G0
	ak = c8 - 16
	m.G0 = ak
	a2 = *(*int32)(unsafe.Add(a, _consts[5]))
	a3 = 1
	c9 = 18648076
	al = *(*int32)(unsafe.Add(a, _consts[42]))
	if al != 0 {
		goto aG
	}
	a4 = a3
aH:
	*(*int32)(unsafe.Add(a, _consts[42])) = a4
	*(*int32)(unsafe.Add(a, uint32(ak))) = a2
	F = a2
	G = a3
	o = ak
	am = al
	goto au
aG:
	a4 = al
	goto aH
av:
	if am == 0 {
		goto aI
	}
	if F != 0 {
		goto aJ
	}
aK:
	a5 = 100
	goto aw
aI:
	*(*int32)(unsafe.Add(a, _consts[43])) = F
	as = G
	goto e
aJ:
	db = *(*int32)(unsafe.Add(a, _consts[43]))
	if F == db {
		as = G
		goto e
	}
	goto aK
ay:
	hW = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = hW
	hX = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(o))) = hX
	H = 0
	goto az
aA:
	de = m.G1
	if de == 2 {
		goto aL
	}
	ap = o
	I = 0
	a8 = 0
aM:
	dm = m.G1
	if dm != 0 {
		goto aN
	}
	a9 = 0
aO:
	dn = m.G1
	do = m.G1
	if do == 2 {
		goto aP
	}
	ba = 0
aQ:
	if base.B2i32(dn == 0)|base.B2i32(ba == 0) != 0 {
		goto aR
	}
	aq = I
aS:
	dx = m.G1
	if dx == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dH = m.G1
	if dH == 1 {
		goto aF
	}
	goto aB
aU:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = 0
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = ap
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = a9
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 12
	goto g
aL:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 12
	di = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(ao)))
	dk = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	ap = dj
	I = dk
	a8 = dl
	goto aM
aN:
	a9 = a8
	goto aO
aP:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	ba = du
	goto aQ
aR:
	m.StepsLeft = b - 1
	dv = Fn8046(m, ap, I)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		goto aU
	}
	aq = dv
	goto aS
aT:
	if aq != 0 {
		goto aV
	}
aW:
	goto g
aV:
	*(*int32)(unsafe.Add(a, _consts[15])) = aq
	goto aW
aC:
	bb = an - 1
	if bb != 0 {
		a6 = H
		an = bb
		goto ax
	}
	goto aD
aE:
	m.G0 = o + 16
	bc = as
	goto f
D:
	av = au
	goto E
F:
	if av != 0 {
		goto c
	}
	e = k + 28
	goto G
H:
	m.StepsLeft = b - 1
	dX = Fn2364(m, r, s, e)
	a = m.M
	b = m.StepsLeft
	bd = 1
	dY = m.G1
	if dY == bd {
		f = r
		g = s
		h = e
		i = bd
		goto a
	}
	c = dX
	goto I
J:
	d0 = base.B2i32(c == 0)
	if c == 0 {
		goto c
	}
	aw = d0
	goto K
L:
	be = 0
	d2 = m.G1
	if d2 == 2 {
		goto aX
	}
	u = 16956700
	ay = c
	bf = be
aY:
	ea = m.G1
	if ea == 2 {
		goto aZ
	}
	bg = be
a0:
	eh = m.G1
	if eh == 0 {
		goto a1
	}
	J = bf
a2:
	ej = m.G1
	bh = 0
	if base.B2i32(ej == bh)|base.B2i32(bg == bh) != 0 {
		goto a3
	}
	bj = u
a4:
	em = m.G1
	if em == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ew = m.G1
	if ew == 1 {
		f = aw
		g = c
		h = e
		i = 2
		goto a
	}
	bm = bl
	goto M
aX:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 12
	d6 = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(ax)))
	d8 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	u = d7
	ay = d8
	bf = d9
	goto aY
a6:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = 0
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(az))) = u
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = J
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 12
	bl = 0
	goto h
aZ:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	bg = eg
	goto a0
a1:
	m.StepsLeft = b - 1
	ei = Fn8202(m, u)
	a = m.M
	b = m.StepsLeft
	J = ei
	goto a2
a3:
	bi = 1
	m.StepsLeft = b - 1
	ek = Fn8174(m, u, bi, J, ay)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == bi {
		goto a6
	}
	bj = ek
	goto a4
a5:
	if bj != J {
		goto a7
	}
	bk = 0
a8:
	bl = bk
	goto h
a7:
	bk = -1
	goto a8
N:
	K = bm
	goto O
P:
	if K != 0 {
		aE = K
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = E
	L = k + 16
	goto Q
R:
	bn = 0
	eA = m.G1
	if eA == 2 {
		goto a9
	}
	aA = c
	aB = 16916534
	v = L
	bo = bn
ba:
	eJ = m.G1
	if eJ == 2 {
		goto bb
	}
	bp = bn
bc:
	eQ = m.G1
	if eQ == 0 {
		goto bd
	}
	aD = bo
be:
	eS = m.G1
	bq = 0
	if base.B2i32(eS == bq)|base.B2i32(bp == bq) != 0 {
		goto bf
	}
	br = v
bg:
	eV = m.G1
	if eV == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e5 = m.G1
	if e5 == 1 {
		f = L
		g = c
		h = e
		i = 3
		goto a
	}
	bt = bs
	goto S
a9:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 16
	eE = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(N)))
	eG = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(N)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(N)+12))
	aA = eF
	aB = eG
	v = eH
	bo = eI
	goto ba
bi:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = 0
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aA
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aD
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 16
	bs = 0
	goto i
bb:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	bp = eP
	goto bc
bd:
	eR = m.G0
	aC = eR - 16
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = v
	aD = aC
	goto be
bf:
	m.StepsLeft = b - 1
	eT = Fn8028(m, aA, aB, v)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		goto bi
	}
	br = eT
	goto bg
bh:
	m.G0 = aD + 16
	bs = br
	goto i
U:
	bu = 0
	e7 = m.G1
	if e7 == 2 {
		goto bj
	}
	w = ag
	aG = c
	bv = bu
bk:
	ff = m.G1
	if ff == 2 {
		goto bl
	}
	bw = bu
bm:
	fm = m.G1
	if fm == 0 {
		goto bn
	}
	P = bv
bo:
	fo = m.G1
	bx = 0
	if base.B2i32(fo == bx)|base.B2i32(bw == bx) != 0 {
		goto bp
	}
	bz = w
bq:
	fr = m.G1
	if fr == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fB = m.G1
	if fB == 1 {
		f = aE
		g = c
		h = e
		i = 4
		goto a
	}
	bC = bB
	goto V
bj:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 12
	fb = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(aF)))
	fd = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	w = fc
	aG = fd
	bv = fe
	goto bk
bs:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = 0
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = w
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = P
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 12
	bB = 0
	goto j
bl:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	bw = fl
	goto bm
bn:
	m.StepsLeft = b - 1
	fn = Fn8202(m, w)
	a = m.M
	b = m.StepsLeft
	P = fn
	goto bo
bp:
	by = 1
	m.StepsLeft = b - 1
	fp = Fn8174(m, w, by, P, aG)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == by {
		goto bs
	}
	bz = fp
	goto bq
br:
	if bz != P {
		goto bt
	}
	bA = 0
bu:
	bB = bA
	goto j
bt:
	bA = -1
	goto bu
W:
	Q = bC
	goto X
Y:
	if Q != 0 {
		y = Q
		goto d
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	bE = base.B2i32(bD == 0)
	if bD == 0 {
		y = bE
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ah
	aI = bE
	goto Z
aa:
	bF = 0
	fF = m.G1
	if fF == 2 {
		goto bv
	}
	x = 16956812
	aK = c
	bG = bF
bw:
	fN = m.G1
	if fN == 2 {
		goto bx
	}
	bH = bF
by:
	fU = m.G1
	if fU == 0 {
		goto bz
	}
	R = bG
bA:
	fW = m.G1
	bI = 0
	if base.B2i32(fW == bI)|base.B2i32(bH == bI) != 0 {
		goto bB
	}
	bK = x
bC:
	fZ = m.G1
	if fZ == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	f9 = m.G1
	if f9 == 1 {
		f = aI
		g = c
		h = e
		i = 5
		goto a
	}
	bN = bM
	goto ab
bv:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 12
	fJ = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	fL = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	x = fK
	aK = fL
	bG = fM
	goto bw
bE:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = 0
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = x
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = R
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 12
	bM = 0
	goto k
bx:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	bH = fT
	goto by
bz:
	m.StepsLeft = b - 1
	fV = Fn8202(m, x)
	a = m.M
	b = m.StepsLeft
	R = fV
	goto bA
bB:
	bJ = 1
	m.StepsLeft = b - 1
	fX = Fn8174(m, x, bJ, R, aK)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == bJ {
		goto bE
	}
	bK = fX
	goto bC
bD:
	if bK != R {
		goto bF
	}
	bL = 0
bG:
	bM = bL
	goto k
bF:
	bL = -1
	goto bG
ac:
	gb = *(*int32)(unsafe.Add(a, uint32(k)+24))
	S = gb
	goto ad
ae:
	m.StepsLeft = b - 1
	gd = Fn8028(m, c, t, S)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		f = S
		g = c
		h = e
		i = 6
		goto a
	}
	goto af
ag:
	gg = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(k))) = gg
	goto ah
ai:
	bO = 0
	gi = m.G1
	if gi == 2 {
		goto bH
	}
	aM = c
	aN = 16976307
	U = k
	bP = bO
bI:
	gs = m.G1
	if gs == 2 {
		goto bJ
	}
	bQ = bO
bK:
	gz = m.G1
	if gz == 0 {
		goto bL
	}
	aP = bP
bM:
	gB = m.G1
	bR = 0
	if base.B2i32(gB == bR)|base.B2i32(bQ == bR) != 0 {
		goto bN
	}
bO:
	gE = m.G1
	if gE == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gO = m.G1
	if gO == 1 {
		f = y
		g = c
		h = e
		i = 7
		goto a
	}
	goto aj
bH:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 16
	gm = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(gm)))
	gn = *(*int32)(unsafe.Add(a, uint32(T)))
	gp = *(*int32)(unsafe.Add(a, uint32(T)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(T)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(T)+12))
	aM = gn
	aN = gp
	U = gq
	bP = gr
	goto bI
bQ:
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = 0
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 4
	gK = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aM
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aP
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 16
	goto l
bJ:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 4
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	bQ = gy
	goto bK
bL:
	gA = m.G0
	aO = gA - 16
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = U
	aP = aO
	goto bM
bN:
	m.StepsLeft = b - 1
	gC = Fn8028(m, aM, aN, U)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		goto bQ
	}
	goto bO
bP:
	m.G0 = aP + 16
	goto l
ak:
	m.StepsLeft = b - 1
	gQ = Fn7434(m, 0, c)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		f = y
		g = c
		h = e
		i = 8
		goto a
	}
	goto al
am:
	z = 0
	gT = m.G1
	if gT == 2 {
		goto bR
	}
	p = c
	bS = z
	aQ = z
	aR = z
	aS = z
bS:
	g3 = m.G1
	if g3 == 2 {
		goto bT
	}
	aT = z
bU:
	ha = m.G1
	if ha == 0 {
		goto bV
	}
	W = bS
bW:
	hc = m.G1
	if hc == 0 {
		goto bX
	}
	bT = W
	bU = aS
bY:
	q = bT
	bV = aQ
	bW = aR
	X = bU
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hd = m.G1
	if hd == 0 {
		goto b0
	}
	B = bV
	Y = bW
b1:
	hg = m.G1
	bX = 0
	if base.B2i32(hg == bX)|base.B2i32(aT == bX) != 0 {
		goto b2
	}
b3:
	hi = m.G1
	if hi == 0 {
		goto b4
	}
	b1 = q
	b2 = Y
	b3 = X
b5:
	b4 = b1
	b5 = B
	b6 = b2
	b7 = b3
b6:
	hj = m.G1
	if hj == 0 {
		goto b7
	}
	aU = b4
b8:
	hl = m.G1
	if hl == 0 {
		goto b9
	}
ca:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(aT == 1) != 0 {
		goto cb
	}
b:
	hz = m.G1
	if hz == 1 {
		f = y
		g = c
		h = e
		i = 9
		goto a
	}
	goto c
bR:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 20
	gX = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(gX)))
	gY = *(*int32)(unsafe.Add(a, uint32(A)))
	gZ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	g1 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	p = gY
	bS = gZ
	aQ = g2
	aR = g0
	aS = g1
	goto bS
m:
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = cd
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 4
	hv = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(C))) = p
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = ca
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 20
	goto b
bT:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 4
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	aT = g9
	goto bU
bV:
	hb = *(*int32)(unsafe.Add(a, _consts[47]))
	W = base.B2i32(hb <= 0)
	goto bW
bX:
	if W != 0 {
		b4 = W
		b5 = aQ
		b6 = aR
		b7 = aS
		goto b6
	}
	bT = 18645792
	bU = 0
	goto bY
b0:
	he = *(*int32)(unsafe.Add(a, uint32(q+4)))
	hf = *(*int32)(unsafe.Add(a, uint32(q)))
	B = hf
	Y = he
	goto b1
b2:
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32, int32))(m, p, Y)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		b9 = q
		ca = B
		cb = Y
		cc = X
		cd = 0
		goto m
	}
	goto b3
b4:
	bY = q + 8
	Z = X + 1
	bZ = *(*int32)(unsafe.Add(a, _consts[47]))
	b0 = base.B2i32(Z < bZ)
	if Z < bZ {
		q = bY
		bV = B
		bW = b0
		X = Z
		goto bZ
	}
	b1 = bY
	b2 = b0
	b3 = Z
	goto b5
b7:
	hk = *(*int32)(unsafe.Add(a, _consts[48]))
	aU = base.B2i32(hk == p)
	goto b8
b9:
	if aU != 0 {
		goto b
	}
	hm = *(*int32)(unsafe.Add(a, _consts[49]))
	if hm == p {
		goto b
	}
	goto ca
cb:
	m.StepsLeft = b - 1
	ho = Fn8164(m, p)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	hp = m.G1
	if hp == b8 {
		b9 = aU
		ca = b5
		cb = b6
		cc = b7
		cd = b8
		goto m
	}
	goto b
an:
	m.StepsLeft = b - 1
	hB = Fn8020(m, 6, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2381(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, dm, dn, do, dp, dq, aT, dr, ds, dt, du, F, C, G, H, dv int32
	var dw, dx, dy, dz, dA, dB, D, dC, cd, dD, dE, dF, dG, dH, k, dI int32
	var dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, ce, E, aU, Q int32
	var cf, d, o, e, cg, f, g, h, i, dV, dW, dX, dY, dZ, d0, d1 int32
	var R, d2, d3, ch, ci, ac, p, ad, d4, B, K, d5, d6, cj, S, d7 int32
	var d8, aC, ck, br, d9, cl, cm, ea, T, ae, U, af, eb, cn, bs, ec int32
	var ed, ee, ef, eg, aD, eh, ei, ej, ek, el, bt, bu, aV, co, cp, em int32
	var en, eo, ep, eq, er, es, cq, et, eu, bv, cr, ev, ew, ex, bw, bx int32
	var ey, cs, ez, eA, ct, eB, eC, eD, eE, eF, eG, eH, aE, eI, eJ, eK int32
	var cu, eL, c, eM, eN, cv, cw, aW, by, aX, eO, aF, cx, bz, bA, bB int32
	var eP, cy, eQ, eR, cz, cA, eS, cB, cC, eT, bC, cD, cE, cF, I, J int32
	var L, N, aY, V, cG, q, W, X, eU, aZ, eV, eW, cH, bD, ag, O int32
	var eX, eY, cI, cJ, cK, cL, cM, a0, ah, aG, cN, aH, eZ, a1, e0, bE int32
	var e1, aI, cO, bF, bG, bH, e2, e3, e4, cP, cQ, e5, cR, e6, bI, cS int32
	var cT, bJ, aJ, Y, ai, a2, aK, e7, bK, bL, e8, e9, fa, fb, cU, Z int32
	var bM, fc, cV, bN, a3, aj, fd, bO, bP, fe, ff, fg, fh, cW, a4, a5 int32
	var fi, cX, cY, fj, fk, cZ, c0, fl, bQ, bR, bS, bT, bU, fm, bV, c1 int32
	var a6, a7, a8, a9, ba, fn, c2, r, s, t, u, l, v, w, x, y int32
	var z, A, fo, bb, bc, bd, be, aL, bf, bg, bh, bi, bj, bk, fp, fq int32
	var fr, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, aA, fs, ft, fu, fv, fw, fx, n, fy, fz, fA, bW, bX, c3, c4 int32
	var bY, c5, fB, aa, ab, P, aM, aB, fC, fD, c6, c7, fE, fF, fG, fH int32
	var fI, fJ, bZ, fK, fL, fM, bl, b0, b1, fN, fO, fP, fQ, fR, fS, fT int32
	var b2, fU, c8, fV, fW, fX, c9, fY, fZ, da, f0, f1, f2, f3, f4, f5 int32
	var b3, f6, f7, f8, db, f9, ga, gb, gc, gd, ge, gf, b4, gg, gh, gi int32
	var bm, b5, bn, gj, gk, gl, gm, gn, gp, gq, b6, gr, dc, gs, gt, gu int32
	var dd, gv, gw, de, gx, gy, gz, gA, gB, gC, b7, gD, gE, gF, df, gG int32
	var dg, gH, aN, gI, gJ, gK, b8, gL, gM, gN, gO, gP, gQ, b9, gR, gS int32
	var gT, bo, ca, bp, gU, gV, gW, gX, gY, gZ, g0, cb, g1, dh, g2, g3 int32
	var g4, di, g5, g6, dj, g7, g8, g9, ha, hb, hc, cc, hd, he, hf, dk int32
	var hg, dl, hh, aO, aP, aQ, aR, aS, hi, hj, hk, hl, hm, hn, bq, ho int32
	var hp, hq int32
	_, _, _ = fX, gu, g4
	j = 0
	dm = m.G1
	if dm == 2 {
		goto p
	}
	F = l0
	C = l1
	G = j
	H = j
q:
	dv = m.G1
	if dv == 2 {
		goto r
	}
	D = j
s:
	dC = m.G1
	cd = 0
	if base.B2i32(dC == cd)|base.B2i32(D == cd) != 0 {
		goto t
	}
	aa = F
	ab = C
	P = G
	aM = D
	aB = H
u:
	fC = m.G1
	fD = m.G1
	if fD != 0 {
		goto v
	}
	c6 = base.B2i32(P&-3 == 0)
w:
	if c6 != 0 {
		goto x
	}
	c7 = 1
y:
	if c7 != 0 {
		goto z
	}
	aN = aa
A:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(aM == 3) != 0 {
		goto B
	}
	b8 = ab
C:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(aM == 4) != 0 {
		goto D
	}
	dl = aN
E:
	hh = m.G1
	if hh == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 16
	dq = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(aT)))
	ds = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	du = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	F = dr
	C = du
	G = ds
	H = dt
	goto q
c:
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = aS
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 4
	hn = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = aO
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = aR
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 16
	m.StepsLeft = b
	return 0
r:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	D = dB
	goto s
t:
	dD = m.G1
	if dD == 2 {
		goto G
	}
	ce = j
	E = 0
	aU = j
	Q = j
	cf = j
	d = j
	o = C
	e = j
	cg = j
	f = j
	g = j
	h = j
	i = j
H:
	dV = m.G1
	if dV == 2 {
		goto I
	}
	R = j
J:
	d2 = m.G1
	if d2 == 0 {
		goto K
	}
	ac = ce
	p = cf
	ad = cg
L:
	d4 = m.G1
	if d4 == 0 {
		goto M
	}
	T = ac
	ae = E
	U = aU
	af = Q
N:
	eb = m.G1
	cn = 0
	if base.B2i32(eb == cn)|base.B2i32(R == cn) != 0 {
		goto O
	}
	c = p
P:
	eM = m.G1
	if eM == 0 {
		goto Q
	}
	aW = T
	by = U
	aX = af
R:
	eO = m.G1
	if eO == 0 {
		goto S
	}
	bA = ae
	bB = by
T:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(R == 1) != 0 {
		goto U
	}
V:
	eR = m.G1
	if eR == 0 {
		goto W
	}
	cz = bA
	cA = bB
X:
	eS = m.G1
	if eS == 0 {
		goto Y
	}
	cE = aW
	cF = aX
	I = f
	J = g
	L = h
	N = i
Z:
	aY = cE
	V = cz
	cG = cA
	q = cF
	W = d
	X = e
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = m.G1
	if eU == 0 {
		goto ab
	}
	ag = aY
	O = cG
ac:
	eX = m.G1
	if eX == 0 {
		goto ad
	}
	cK = ag
	cL = V
	cM = X
ae:
	a0 = cK
	ah = cL
	aG = O
	cN = W
	aH = cM
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eZ = m.G1
	if eZ != 0 {
		goto ag
	}
	a1 = base.B2i32(a0 != 18013944)
ah:
	e0 = m.G1
	if e0 == 0 {
		goto ai
	}
	bE = a0
aj:
	e1 = m.G1
	if e1 == 0 {
		goto ak
	}
	bG = bE
	bH = a1
al:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(R == 2) != 0 {
		goto am
	}
an:
	e4 = m.G1
	if e4 == 0 {
		goto ao
	}
	cP = bG
	cQ = bH
ap:
	e5 = m.G1
	if e5 == 0 {
		goto aq
	}
	aJ = cP
	Y = ah
	ai = aG
	a2 = cQ
	aK = aH
ar:
	e7 = m.G1
	if e7 == 0 {
		goto as
	}
	bL = a2
at:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(R == 3) != 0 {
		goto au
	}
av:
	fa = m.G1
	if fa == 0 {
		goto aw
	}
	cU = aJ
ax:
	Z = cU
	bM = bL
f:
	fc = m.G1
	if fc == 0 {
		goto ay
	}
	a3 = bM
	aj = aK
az:
	fd = m.G1
	if fd == 0 {
		goto aA
	}
	bP = a3
aB:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(R == 4) != 0 {
		goto aC
	}
aD:
	fg = m.G1
	if fg == 0 {
		goto aE
	}
	cW = Z
aF:
	a4 = cW
	a5 = bP
g:
	fi = m.G1
	if fi == 0 {
		goto aG
	}
	bQ = a4
	bR = Y
	bS = ai
	bT = a5
	bU = aj
aH:
	fm = m.G1
	if fm == 0 {
		goto aI
	}
	c1 = bQ
aJ:
	a6 = c1
	a7 = bR
	a8 = bS
	a9 = bT
	ba = bU
d:
	fn = m.G1
	if fn != 0 {
		goto aK
	}
	c2 = 0
aL:
	r = a6
	s = a7
	t = a8
	u = q
	l = c2
	v = a9
	w = ba
	x = I
	y = J
	z = L
	A = N
a:
	fo = m.G1
	if fo == 0 {
		goto aM
	}
	bb = r
	bc = s
	bd = t
	be = u
	aL = l
	bf = v
	bg = w
	bh = x
	bi = y
	bj = z
	bk = A
e:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(R == 5) != 0 {
		goto aN
	}
aO:
	fr = m.G1
	if fr == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fB = m.G1
	if fB == 1 {
		aO = bW
		aP = bX
		aQ = c3
		aR = bY
		aS = 0
		goto c
	}
	aa = bW
	ab = bX
	P = c5
	aM = c4
	aB = bY
	goto u
G:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 52
	dH = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(k)))
	dJ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(k)+20))
	dN = *(*int32)(unsafe.Add(a, uint32(k)+24))
	dO = *(*int32)(unsafe.Add(a, uint32(k)+32))
	dP = *(*int32)(unsafe.Add(a, uint32(k)+36))
	dQ = *(*int32)(unsafe.Add(a, uint32(k)+40))
	dR = *(*int32)(unsafe.Add(a, uint32(k)+44))
	dS = *(*int32)(unsafe.Add(a, uint32(k)+48))
	dT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(k)+28))
	ce = dT
	E = dU
	aU = dJ
	Q = dK
	cf = dL
	d = dM
	o = dI
	e = dN
	cg = dO
	f = dP
	g = dQ
	h = dS
	i = dR
	goto H
b:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = aA
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ar
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = an
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = ad
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = at
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = aw
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = ay
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = ax
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 52
	bW = ak
	bX = al
	c3 = au
	c4 = av
	bY = az
	c5 = 0
	goto h
I:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	R = d1
	goto J
K:
	d3 = m.G0
	ch = d3 - 16
	m.G0 = ch
	ci = 0
	ac = base.B2i32(o == ci)
	p = ci
	ad = ch
	goto L
M:
	if ac != 0 {
		r = ac
		s = E
		t = aU
		u = Q
		l = p
		v = d
		w = e
		x = f
		y = g
		z = h
		A = i
		goto a
	}
	if o&3 != 0 {
		r = ac
		s = E
		t = aU
		u = Q
		l = p
		v = d
		w = e
		x = f
		y = g
		z = h
		A = i
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if B&31 != 7 {
		r = ac
		s = E
		t = B
		u = Q
		l = p
		v = d
		w = e
		x = f
		y = g
		z = h
		A = i
		goto a
	}
	K = B & 8192
	if K == 0 {
		goto aQ
	}
	if B&4161536 == 0 {
		r = K
		s = E
		t = B
		u = Q
		l = p
		v = d
		w = e
		x = f
		y = g
		z = h
		A = i
		goto a
	}
	cj = o + 12
aR:
	S = *(*int32)(unsafe.Add(a, uint32(cj)))
	if S == 0 {
		r = K
		s = E
		t = B
		u = S
		l = p
		v = d
		w = e
		x = f
		y = g
		z = h
		A = i
		goto a
	}
	if S&3 != 0 {
		r = K
		s = E
		t = B
		u = S
		l = p
		v = d
		w = e
		x = f
		y = g
		z = h
		A = i
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if d7&31 != 12 {
		r = K
		s = E
		t = B
		u = S
		l = p
		v = d
		w = e
		x = f
		y = g
		z = h
		A = i
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(S+16)))
	aC = d8 & -2
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = base.B2i32(aC == 18013944)
	if aC == 18013944 {
		goto aT
	}
	br = *(*int32)(unsafe.Add(a, uint32(aC+52)))
	if br != 0 {
		aC = br
		goto aS
	}
	r = K
	s = ck
	t = B
	u = br
	l = p
	v = d
	w = e
	x = f
	y = g
	z = h
	A = i
	goto a
aQ:
	d5 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if d5 == 0 {
		r = K
		s = E
		t = B
		u = Q
		l = p
		v = d
		w = e
		x = f
		y = g
		z = h
		A = i
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(o+20)))
	cj = d6
	goto aR
aT:
	if K != 0 {
		goto aU
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	cl = d9
aV:
	cm = 12
	ea = *(*int32)(unsafe.Add(a, _consts[50]))
	T = ea
	ae = ck
	U = cl*cm + cm
	af = aC
	goto N
aU:
	cl = int32(uint32(B)>>15) & 127
	goto aV
O:
	bs = 0
	ec = m.G1
	if ec == 2 {
		goto aW
	}
	bt = T
	bu = U
	aV = 18014008
	co = bs
	cp = bs
aX:
	em = m.G1
	if em == 2 {
		goto aY
	}
	cq = bs
aZ:
	et = m.G1
	if et == 0 {
		goto a0
	}
	bw = co
	bx = cp
a1:
	ey = m.G1
	cs = 0
	if base.B2i32(ey == cs)|base.B2i32(cq == cs) != 0 {
		goto a2
	}
	ct = aV
a3:
	eB = m.G1
	if eB == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eL = m.G1
	if eL == 1 {
		ak = F
		al = C
		am = T
		an = ae
		ao = U
		ap = af
		aq = p
		ar = d
		as = e
		at = f
		au = G
		av = D
		aw = g
		ax = h
		ay = i
		az = H
		aA = 0
		goto b
	}
	c = cu
	goto P
aW:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 20
	eg = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(aD)))
	ei = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	el = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	bt = eh
	bu = ei
	aV = ej
	co = el
	cp = ek
	goto aX
a5:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = 0
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bt
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = bw
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 20
	cu = 0
	goto i
aY:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	cq = es
	goto aZ
a0:
	eu = m.G0
	bv = eu - 16
	m.G0 = bv
	cr = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = cr
	ev = *(*int32)(unsafe.Add(a, uint32(cr+28)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev+12)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew+328)))
	bw = ex
	bx = bv
	goto a1
a2:
	m.StepsLeft = b - 1
	ez = Fn2826(m, bw, bt, bu, aV)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		goto a5
	}
	ct = ez
	goto a3
a4:
	m.G0 = bx + 16
	cu = ct
	goto i
Q:
	if c == 0 {
		bb = T
		bc = ae
		bd = U
		be = af
		aL = c
		bf = d
		bg = e
		bh = f
		bi = g
		bj = h
		bk = i
		goto e
	}
	if c&3 != 0 {
		bb = T
		bc = ae
		bd = U
		be = af
		aL = c
		bf = d
		bg = e
		bh = f
		bi = g
		bj = h
		bk = i
		goto e
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c)))
	if eN&31 != 12 {
		bb = T
		bc = ae
		bd = U
		be = af
		aL = c
		bf = d
		bg = e
		bh = f
		bi = g
		bj = h
		bk = i
		goto e
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cw = cv & -2
	aW = cw
	by = cw
	aX = cv
	goto R
S:
	aF = by
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = base.B2i32(aF == 18014008)
	if aF == 18014008 {
		cz = cx
		cA = aF
		goto X
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aF+52)))
	if bz != 0 {
		aF = bz
		goto a6
	}
	bA = cx
	bB = bz
	goto T
U:
	m.StepsLeft = b - 1
	Fn2371(m, aW, 18014008)
	a = m.M
	b = m.StepsLeft
	cy = 1
	eQ = m.G1
	if eQ == cy {
		ak = F
		al = C
		am = aW
		an = bA
		ao = bB
		ap = aX
		aq = c
		ar = d
		as = e
		at = f
		au = G
		av = D
		aw = g
		ax = h
		ay = i
		az = H
		aA = cy
		goto b
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	cB = c + 20
	cC = aX & 1
	if cC == 0 {
		goto a7
	}
	bC = cB
a8:
	cD = 12
	cE = cC
	cF = 0
	I = bC
	J = o + cD
	L = o + 20
	N = bC + cD
	goto Z
a7:
	eT = *(*int32)(unsafe.Add(a, uint32(cB)))
	bC = eT
	goto a8
ab:
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if aZ&8192 == 0 {
		goto a9
	}
	if int32(uint32(aZ)>>15)&127 <= q {
		r = aY
		s = V
		t = aZ
		u = q
		l = c
		v = W
		w = X
		x = I
		y = J
		z = L
		A = N
		goto a
	}
	cH = J
ba:
	bD = *(*int32)(unsafe.Add(a, uint32(cH+q<<2)))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bD
	ag = base.B2i32(bD == 0)
	O = bD
	goto ac
a9:
	eV = *(*int32)(unsafe.Add(a, uint32(J)))
	if eV <= q {
		r = aY
		s = V
		t = aZ
		u = q
		l = c
		v = W
		w = X
		x = I
		y = J
		z = L
		A = N
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(L)))
	cH = eW
	goto ba
ad:
	if ag != 0 {
		a6 = ag
		a7 = V
		a8 = O
		a9 = W
		ba = X
		goto d
	}
	if O&3 != 0 {
		a6 = ag
		a7 = V
		a8 = O
		a9 = W
		ba = X
		goto d
	}
	eY = *(*int32)(unsafe.Add(a, uint32(O)))
	if eY&31 != 12 {
		a6 = ag
		a7 = V
		a8 = O
		a9 = W
		ba = X
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(O+16)))
	cJ = cI & -2
	cK = cJ
	cL = cJ
	cM = cI
	goto ae
ag:
	a1 = cN
	goto ah
ai:
	if a1 != 0 {
		bQ = a0
		bR = ah
		bS = aG
		bT = a1
		bU = aH
		goto aH
	}
	bE = ah
	goto aj
ak:
	aI = bE
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = base.B2i32(aI == 18013944)
	if aI == 18013944 {
		cP = aI
		cQ = cO
		goto ap
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aI+52)))
	if bF != 0 {
		aI = bF
		goto bb
	}
	bG = bF
	bH = cO
	goto al
am:
	m.StepsLeft = b - 1
	Fn2371(m, ah, 18013944)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		ak = F
		al = C
		am = bG
		an = ah
		ao = aG
		ap = q
		aq = c
		ar = bH
		as = aH
		at = I
		au = G
		av = D
		aw = J
		ax = L
		ay = N
		az = H
		aA = 2
		goto b
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	cR = aG + 20
	if aH&1 == 0 {
		goto bc
	}
	bI = cR
bd:
	cS = N + q*12
	cT = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = bJ
	aJ = cT
	Y = cS
	ai = bI
	a2 = base.B2i32(bJ == 0)
	aK = bJ
	goto ar
bc:
	e6 = *(*int32)(unsafe.Add(a, uint32(cR)))
	bI = e6
	goto bd
as:
	if a2 != 0 {
		Z = aJ
		bM = a2
		goto f
	}
	bK = aK & 3
	if bK != 0 {
		Z = aJ
		bM = bK
		goto f
	}
	bL = bK
	goto at
au:
	m.StepsLeft = b - 1
	Fn2819(m, c, aK)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		ak = F
		al = C
		am = aJ
		an = Y
		ao = ai
		ap = q
		aq = c
		ar = bL
		as = aK
		at = I
		au = G
		av = D
		aw = J
		ax = L
		ay = N
		az = H
		aA = 3
		goto b
	}
	goto av
aw:
	fb = *(*int32)(unsafe.Add(a, uint32(ai)))
	cU = fb
	goto ax
ay:
	cV = 4
	bN = *(*int32)(unsafe.Add(a, uint32(Z+cV)))
	*(*int32)(unsafe.Add(a, uint32(Y+cV))) = bN
	a3 = base.B2i32(bN == 0)
	aj = bN
	goto az
aA:
	if a3 != 0 {
		a4 = Z
		a5 = a3
		goto g
	}
	bO = aj & 3
	if bO != 0 {
		a4 = Z
		a5 = bO
		goto g
	}
	bP = bO
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn2819(m, c, aj)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		ak = F
		al = C
		am = Z
		an = Y
		ao = ai
		ap = q
		aq = c
		ar = bP
		as = aj
		at = I
		au = G
		av = D
		aw = J
		ax = L
		ay = N
		az = H
		aA = 4
		goto b
	}
	goto aD
aE:
	fh = *(*int32)(unsafe.Add(a, uint32(ai)))
	cW = fh
	goto aF
aG:
	cX = 8
	cY = Y + cX
	fj = *(*int32)(unsafe.Add(a, uint32(a4+cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(I)))
	cZ = 1
	*(*int32)(unsafe.Add(a, uint32(I))) = fk + cZ
	c0 = ad + 12
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = c0
	fl = *(*int32)(unsafe.Add(a, uint32(c0)))
	aY = fl
	V = Y
	cG = cY
	q = q + cZ
	W = a5
	X = aj
	goto aa
aI:
	bV = *(*int32)(unsafe.Add(a, uint32(bQ+52)))
	if bV != 0 {
		a0 = bV
		ah = bR
		aG = bS
		cN = bT
		aH = bU
		goto af
	}
	c1 = bV
	goto aJ
aK:
	c2 = c
	goto aL
aM:
	m.G0 = ad + 16
	bW = F
	bX = C
	c3 = G
	c4 = D
	bY = H
	c5 = l
	goto h
aN:
	m.StepsLeft = b - 1
	Fn2372(m, aL, 16871413)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		ak = F
		al = C
		am = bb
		an = bc
		ao = bd
		ap = be
		aq = aL
		ar = bf
		as = bg
		at = bh
		au = G
		av = D
		aw = bi
		ax = bj
		ay = bk
		az = H
		aA = 5
		goto b
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	c6 = aB
	goto w
x:
	c7 = fC
	goto y
z:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(aM == 1) != 0 {
		goto be
	}
bf:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(aM == 2) != 0 {
		goto bg
	}
	dg = aa
bh:
	gH = m.G1
	if gH == 0 {
		goto bi
	}
	aN = dg
	goto A
be:
	fF = m.G1
	if fF == 2 {
		goto bj
	}
	bl = aa
	b0 = 3537
	b1 = P
bk:
	fN = m.G1
	if fN == 2 {
		goto bl
	}
	b2 = 0
bm:
	fU = m.G1
	c8 = 0
	if base.B2i32(fU == c8)|base.B2i32(b2 == c8) != 0 {
		goto bn
	}
bo:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(b2 == 1) != 0 {
		goto bp
	}
bq:
	fZ = m.G1
	if fZ == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	db = 1
	f9 = m.G1
	if f9 == db {
		aO = aa
		aP = ab
		aQ = P
		aR = aB
		aS = db
		goto c
	}
	goto bf
bj:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 12
	fJ = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(bZ)))
	fL = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	bl = fK
	b0 = fL
	b1 = fM
	goto bk
k:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = da
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = bl
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = b1
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 12
	goto j
bl:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	b2 = fT
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn6851(m, bl)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		da = 0
		goto k
	}
	goto bo
bp:
	m.StepsLeft = b - 1
	fX = Fn6854(m, bl, b0, b1)
	a = m.M
	b = m.StepsLeft
	c9 = 1
	fY = m.G1
	if fY == c9 {
		da = c9
		goto k
	}
	goto bq
bg:
	gb = m.G1
	if gb == 2 {
		goto br
	}
	bm = aa
	b5 = 3553
	bn = P
bs:
	gj = m.G1
	if gj == 2 {
		goto bt
	}
	b6 = 0
bu:
	gr = m.G1
	dc = 0
	if base.B2i32(gr == dc)|base.B2i32(b6 == dc) != 0 {
		goto bv
	}
bw:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(b6 == 1) != 0 {
		goto bx
	}
by:
	gw = m.G1
	if gw == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gG = m.G1
	if gG == 1 {
		aO = aa
		aP = ab
		aQ = P
		aR = aB
		aS = 2
		goto c
	}
	dg = df
	goto bh
br:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 12
	gf = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = *(*int32)(unsafe.Add(a, uint32(b4)))
	gh = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	bm = gg
	b5 = gh
	bn = gi
	goto bs
m:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = de
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = bm
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = bn
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 12
	df = 0
	goto l
bt:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 4
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	b6 = gq
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn6851(m, bm)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		de = 0
		goto m
	}
	goto bw
bx:
	m.StepsLeft = b - 1
	gu = Fn6854(m, bm, b5, bn)
	a = m.M
	b = m.StepsLeft
	dd = 1
	gv = m.G1
	if gv == dd {
		de = dd
		goto m
	}
	goto by
bz:
	df = bn
	goto l
bi:
	m.StepsLeft = b
	return ab
B:
	m.StepsLeft = b - 1
	gJ = Fn2379(m, ab)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		aO = aN
		aP = ab
		aQ = P
		aR = aB
		aS = 3
		goto c
	}
	b8 = gJ
	goto C
D:
	gM = m.G1
	if gM == 2 {
		goto bA
	}
	bo = aN
	ca = 3537
	bp = b8
bB:
	gU = m.G1
	if gU == 2 {
		goto bC
	}
	cb = 0
bD:
	g1 = m.G1
	dh = 0
	if base.B2i32(g1 == dh)|base.B2i32(cb == dh) != 0 {
		goto bE
	}
bF:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(cb == 1) != 0 {
		goto bG
	}
bH:
	g6 = m.G1
	if g6 == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hg = m.G1
	if hg == 1 {
		aO = aN
		aP = b8
		aQ = P
		aR = aB
		aS = 4
		goto c
	}
	dl = dk
	goto E
bA:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 12
	gQ = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gR = *(*int32)(unsafe.Add(a, uint32(b9)))
	gS = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	bo = gR
	ca = gS
	bp = gT
	goto bB
o:
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = dj
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 4
	hc = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = bo
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(cc)+8)) = bp
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 12
	dk = 0
	goto n
bC:
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX - 4
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	cb = g0
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn6851(m, bo)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		dj = 0
		goto o
	}
	goto bF
bG:
	m.StepsLeft = b - 1
	g4 = Fn6854(m, bo, ca, bp)
	a = m.M
	b = m.StepsLeft
	di = 1
	g5 = m.G1
	if g5 == di {
		dj = di
		goto o
	}
	goto bH
bI:
	dk = bp
	goto n
F:
	m.StepsLeft = b
	return dl
}
func Fn2849(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bA, bB, bC, bD, bE, t, bF, bG, bH, bI, c, aE, aF, aG, bJ int32
	var bK, bL, bM, bN, bO, bP, d, bQ, bR, aH, aI, bS, z, al, i, bT int32
	var bU, A, bV, aJ, bW, bX, q, bY, bZ, B, b0, b1, C, b2, aK, b3 int32
	var D, b4, aL, b5, b6, am, b7, b8, E, b9, F, ca, cb, cc, cd, ce int32
	var cf, aM, cg, k, ch, ci, cj, ck, cl, cm, cn, aN, co, aO, cp, cq int32
	var aP, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, aQ, cC, cD, cE int32
	var G, cF, H, cG, cH, aR, an, aS, aT, aU, aV, cI, aW, u, aX, cJ int32
	var I, n, cK, aY, ao, cL, cM, cN, J, cO, aZ, ap, cP, aq, cQ, cR int32
	var v, cS, cT, cU, cV, cW, cX, a0, r, cY, cZ, K, c0, c1, L, c2 int32
	var a1, a2, ar, c3, c4, c5, a3, a4, as, c6, c7, N, c8, O, c9, da int32
	var db, dc, dd, de, a5, df, l, dg, dh, di, dj, dk, dl, dm, a6, dn int32
	var a7, do, dp, a8, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, a9 int32
	var dB, dC, dD, P, dE, Q, dF, dG, ba, at, bb, bc, bd, be, dH, bf int32
	var bg, dI, R, S, dJ, T, dK, dL, dM, dN, dO, bh, dP, bi, dQ, U int32
	var V, dR, W, dS, dT, dU, dV, dW, bj, dX, bk, dY, X, Y, dZ, Z int32
	var d0, d1, d2, d3, d4, bl, d5, bm, d6, aa, ab, d7, ac, d8, d9, ea int32
	var eb, ec, bn, ed, bo, ee, ad, ae, ef, af, eg, eh, ei, ej, ek, ag int32
	var el, em, ah, en, au, av, eo, ep, ai, eq, er, bp, bq, es, aw, et int32
	var eu, ev, e, f, g, ew, ex, ey, ez, eA, eB, w, eC, eD, eE int32
	var eF, o, eG, ax, x, eH, ay, eI, az, br, bs, bt, aj, eJ, aA, bu int64
	var p, s, eK, aB, j, eL, aC, eM, aD, bv, bw, bx, ak, eN, by, bz int64
	var h int64
	_, _, _, _, _ = dL, dT, d1, d9, eh
	y = 0
	bA = m.G1
	if bA == 2 {
		goto m
	}
	c = l0
	aE = y
	aF = y
	aG = y
	o = 0
n:
	bJ = m.G1
	if bJ == 2 {
		goto o
	}
	d = y
p:
	bQ = m.G1
	if bQ == 0 {
		goto q
	}
	z = aE
	al = aF
	i = aG
r:
	bT = m.G1
	if bT == 0 {
		goto s
	}
	A = al
t:
	bV = m.G1
	aJ = 0
	if base.B2i32(bV == aJ)|base.B2i32(d == aJ) != 0 {
		goto u
	}
	q = A
v:
	bY = m.G1
	if bY == 0 {
		goto w
	}
	B = z
x:
	b0 = m.G1
	if b0 == 0 {
		goto y
	}
	C = B
z:
	b2 = m.G1
	if b2 == 0 {
		goto A
	}
	D = C
B:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(d == 1) != 0 {
		goto C
	}
	ax = o
D:
	b6 = m.G1
	if b6 == 0 {
		goto E
	}
F:
	am = D
	x = ax
d:
	b7 = m.G1
	if b7 == 0 {
		goto G
	}
	E = am
H:
	b9 = m.G1
	if b9 == 0 {
		goto I
	}
	F = E
J:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(d == 2) != 0 {
		goto K
	}
	H = F
L:
	cG = m.G1
	if cG == 0 {
		goto M
	}
	aS = H
	aT = q
	bu = x
N:
	aU = aS
	aV = aT
	p = bu
O:
	cI = m.G1
	if cI == 0 {
		goto P
	}
	I = aU
	n = aV
Q:
	cK = m.G1
	if I != 0 {
		goto R
	}
	aY = 1
S:
	if aY != 0 {
		goto T
	}
	aq = I
U:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(d == 4) != 0 {
		goto V
	}
W:
	v = aq
X:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(d == 5) != 0 {
		goto Y
	}
Z:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(d == 6) != 0 {
		goto aa
	}
ab:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(d == 7) != 0 {
		goto ac
	}
ad:
	a0 = v
	r = n
	s = p
ae:
	cY = m.G1
	if cY == 0 {
		goto af
	}
	K = a0
ag:
	c0 = m.G1
	if c0 == 0 {
		goto ah
	}
	L = K
ai:
	c2 = m.G1
	if c2 == 0 {
		goto aj
	}
	ar = L
ak:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(d == 8) != 0 {
		goto al
	}
	aB = s
am:
	c5 = m.G1
	if c5 == 0 {
		goto an
	}
	a4 = ar
ao:
	as = a4
	j = aB
e:
	c6 = m.G1
	if c6 == 0 {
		goto ap
	}
	N = as
aq:
	c8 = m.G1
	if c8 == 0 {
		goto ar
	}
	O = N
as:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(d == 9) != 0 {
		goto at
	}
	Q = O
au:
	dF = m.G1
	if dF == 0 {
		goto av
	}
	bb = Q
	bc = r
aw:
	bd = bb
	be = bc
ax:
	dH = m.G1
	if dH == 0 {
		goto ay
	}
	R = bd
	S = be
az:
	dJ = m.G1
	if dJ == 0 {
		goto aA
	}
	T = S
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(d == 10) != 0 {
		goto aB
	}
aC:
	dN = m.G1
	if dN == 0 {
		goto aD
	}
aE:
	bh = T
aF:
	dP = m.G1
	if dP == 0 {
		goto aG
	}
	U = R
	V = bh
aH:
	dR = m.G1
	if dR == 0 {
		goto aI
	}
	W = V
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(d == 11) != 0 {
		goto aJ
	}
aK:
	dV = m.G1
	if dV == 0 {
		goto aL
	}
aM:
	bj = W
aN:
	dX = m.G1
	if dX == 0 {
		goto aO
	}
	X = U
	Y = bj
aP:
	dZ = m.G1
	if dZ == 0 {
		goto aQ
	}
	Z = Y
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(d == 12) != 0 {
		goto aR
	}
aS:
	d3 = m.G1
	if d3 == 0 {
		goto aT
	}
aU:
	bl = Z
aV:
	d5 = m.G1
	if d5 == 0 {
		goto aW
	}
	aa = X
	ab = bl
aX:
	d7 = m.G1
	if d7 == 0 {
		goto aY
	}
	ac = ab
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(d == 13) != 0 {
		goto aZ
	}
a0:
	eb = m.G1
	if eb == 0 {
		goto a1
	}
a2:
	bn = ac
a3:
	ed = m.G1
	if ed == 0 {
		goto a4
	}
	ad = aa
	ae = bn
a5:
	ef = m.G1
	if ef == 0 {
		goto a6
	}
	af = ae
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(d == 14) != 0 {
		goto a7
	}
a8:
	ej = m.G1
	if ej == 0 {
		goto a9
	}
ba:
	ag = af
bb:
	el = m.G1
	if el == 0 {
		goto bc
	}
	ah = ad
bd:
	en = m.G1
	if en == 0 {
		goto be
	}
	av = ah
bf:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(d == 15) != 0 {
		goto bg
	}
bh:
	ai = av
k:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(d == 16) != 0 {
		goto bi
	}
bj:
	bp = ai
	bq = ag
	bz = j
bk:
	es = m.G1
	if es != 0 {
		goto bl
	}
	aw = i + 12
bm:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(d == 17) != 0 {
		goto bn
	}
l:
	ev = m.G1
	if ev == 0 {
		goto bo
	}
bp:
	m.StepsLeft = b
	return
m:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 24
	bE = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(t)))
	bG = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(t)+12))
	eF = *(*int64)(unsafe.Add(a, uint32(t)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = bF
	aE = bI
	aF = bG
	aG = bH
	o = eF
	goto n
a:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = g
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = h
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 24
	m.StepsLeft = b
	return
o:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	d = bP
	goto p
q:
	bR = m.G0
	aH = bR - 48
	m.G0 = aH
	aI = c + 1400
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	z = aI
	al = bS
	i = aH
	goto r
s:
	if al == 0 {
		goto bq
	}
br:
	A = i + 12
	goto t
bq:
	bU = *(*int32)(unsafe.Add(a, uint32(c+1340)))
	if bU == 0 {
		goto l
	}
	goto br
u:
	m.StepsLeft = b - 1
	bW = Fn3018(m, c, 2, A)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		e = z
		f = A
		h = o
		g = 0
		goto a
	}
	q = bW
	goto v
w:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	B = base.B2i32(bZ != 1)
	goto x
y:
	if B != 0 {
		a0 = B
		r = q
		s = o
		goto ae
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c+560)))
	C = base.B2i32(b1 == 0)
	goto z
A:
	if C != 0 {
		am = C
		x = o
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+572)))
	b3 = base.B2i32(aK == 0)
	if aK == 0 {
		am = b3
		x = o
		goto d
	}
	D = c + 696
	goto B
C:
	m.StepsLeft = b - 1
	eG = Fn6406(m)
	a = m.M
	b = m.StepsLeft
	aL = 1
	b5 = m.G1
	if b5 == aL {
		e = D
		f = q
		h = o
		g = aL
		goto a
	}
	ax = eG
	goto D
E:
	*(*int64)(unsafe.Add(a, uint32(D))) = ax
	goto F
G:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c+17))))
	E = base.B2i32(b8&64 == 0)
	goto H
I:
	if E != 0 {
		aU = E
		aV = q
		p = x
		goto O
	}
	F = i + 16
	goto J
K:
	cb = m.G1
	if cb == 2 {
		goto bs
	}
	k = F
	ay = 0
bt:
	ch = m.G1
	if ch == 2 {
		goto bu
	}
	aN = 0
bv:
	co = m.G1
	if co != 0 {
		goto bw
	}
	aO = 0
bx:
	cp = m.G1
	if cp == 0 {
		goto by
	}
bz:
	cq = m.G1
	aP = 0
	if base.B2i32(cq == aP)|base.B2i32(aN == aP) != 0 {
		goto bA
	}
	az = ay
bB:
	cs = m.G1
	if cs == 0 {
		goto bC
	}
bD:
	cu = m.G1
	if cu == 0 {
		goto bE
	}
bF:
	cv = m.G1
	if cv == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cF = m.G1
	if cF == 1 {
		e = F
		f = q
		h = x
		g = 2
		goto a
	}
	H = G
	goto L
bs:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 12
	cf = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(aM)))
	eH = *(*int64)(unsafe.Add(a, uint32(aM)+4))
	k = cg
	ay = eH
	goto bt
bH:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = 0
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = k
	*(*int64)(unsafe.Add(a, uint32(aQ)+4)) = ay
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 12
	G = 0
	goto b
bu:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aN = cn
	goto bv
bw:
	aO = 1
	goto bx
by:
	switch aO {
	case 0:
	case 1:
		goto bD
	default:
		goto bF
	}
	goto bz
bA:
	m.StepsLeft = b - 1
	eI = Fn8025(m)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		goto bH
	}
	az = eI
	goto bB
bC:
	br = 0
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = br
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = br
	bs = 1000000000
	bt = base.I64_div_u_s(az, bs)
	*(*int64)(unsafe.Add(a, uint32(k))) = bt
	ct = base.I32_div_u_s(base.I32_wrap_i64(az-bt*bs), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(ct)
	G = 0
	goto b
bE:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aj
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = aj
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(k))) = aj
	G = 0
	goto b
bG:
	*(*int32)(unsafe.Add(a, _consts[15])) = 28
	G = -1
	goto b
M:
	cH = *(*int32)(unsafe.Add(a, uint32(i)+24))
	eJ = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if H != 0 {
		goto bI
	}
	aA = eJ
bJ:
	*(*int64)(unsafe.Add(a, uint32(c+728))) = aA
	aR = cH * 1000
	if H != 0 {
		goto bK
	}
	an = aR
bL:
	*(*int32)(unsafe.Add(a, uint32(c+736))) = an
	aS = an
	aT = aR
	bu = aA
	goto N
bI:
	aA = 0
	goto bJ
bK:
	an = 0
	goto bL
P:
	aW = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aW
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c+452))) = u
	*(*int32)(unsafe.Add(a, uint32(c+364))) = u
	*(*int32)(unsafe.Add(a, uint32(c+276))) = u
	*(*int32)(unsafe.Add(a, uint32(c+188))) = u
	*(*int32)(unsafe.Add(a, uint32(c+100))) = u
	aX = c + 1348
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+1400))))
	I = base.B2i32(cJ != 1)
	n = aX
	goto Q
R:
	aY = cK
	goto S
T:
	ao = I
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(d == 3) != 0 {
		goto bN
	}
	J = ao
bO:
	cO = m.G1
	if cO == 0 {
		goto bP
	}
	ap = J
bQ:
	cP = m.G1
	if cP == 0 {
		v = ap
		goto X
	}
	aq = ap
	goto U
bN:
	m.StepsLeft = b - 1
	cM = Fn3019(m, c, 2147483647)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		e = ao
		f = n
		h = p
		g = 3
		goto a
	}
	J = cM
	goto bO
bP:
	aZ = base.B2i32(J == 0)
	if J == 0 {
		ao = aZ
		goto bM
	}
	ap = aZ
	goto bQ
V:
	m.StepsLeft = b - 1
	Fn3021(m, c)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		e = aq
		f = n
		h = p
		g = 4
		goto a
	}
	goto W
Y:
	m.StepsLeft = b - 1
	Fn3022(m, c)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		e = v
		f = n
		h = p
		g = 5
		goto a
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn3020(m, c)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		e = v
		f = n
		h = p
		g = 6
		goto a
	}
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn3023(m, c)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		e = v
		f = n
		h = p
		g = 7
		goto a
	}
	goto ad
af:
	cZ = *(*int32)(unsafe.Add(a, uint32(c+1340)))
	K = base.B2i32(cZ == 0)
	goto ag
ah:
	if K != 0 {
		bp = K
		bq = r
		bz = s
		goto bk
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c+560)))
	L = base.B2i32(c1 == 0)
	goto ai
aj:
	if L != 0 {
		as = L
		j = s
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+572)))
	a2 = base.B2i32(a1 == 0)
	if a1 == 0 {
		as = a2
		j = s
		goto e
	}
	ar = a2
	goto ak
al:
	m.StepsLeft = b - 1
	eK = Fn6406(m)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		e = ar
		f = r
		h = s
		g = 8
		goto a
	}
	aB = eK
	goto am
an:
	*(*int64)(unsafe.Add(a, uint32(c+664))) = 0
	a3 = c + 704
	*(*int64)(unsafe.Add(a, uint32(a3))) = aB
	a4 = a3
	goto ao
ap:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c+17))))
	N = base.B2i32(c7&64 == 0)
	goto aq
ar:
	if N != 0 {
		bd = N
		be = r
		goto ax
	}
	O = i + 16
	goto as
at:
	da = m.G1
	if da == 2 {
		goto bR
	}
	l = O
	aC = 0
bS:
	dg = m.G1
	if dg == 2 {
		goto bT
	}
	a6 = 0
bU:
	dn = m.G1
	if dn != 0 {
		goto bV
	}
	a7 = 0
bW:
	do = m.G1
	if do == 0 {
		goto bX
	}
bY:
	dp = m.G1
	a8 = 0
	if base.B2i32(dp == a8)|base.B2i32(a6 == a8) != 0 {
		goto bZ
	}
	aD = aC
b0:
	dr = m.G1
	if dr == 0 {
		goto b1
	}
b2:
	dt = m.G1
	if dt == 0 {
		goto b3
	}
b4:
	du = m.G1
	if du == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dE = m.G1
	if dE == 1 {
		e = O
		f = r
		h = j
		g = 9
		goto a
	}
	Q = P
	goto au
bR:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 12
	de = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(a5)))
	eL = *(*int64)(unsafe.Add(a, uint32(a5)+4))
	l = df
	aC = eL
	goto bS
b6:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = 0
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = l
	*(*int64)(unsafe.Add(a, uint32(a9)+4)) = aC
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 12
	P = 0
	goto c
bT:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	a6 = dm
	goto bU
bV:
	a7 = 1
	goto bW
bX:
	switch a7 {
	case 0:
	case 1:
		goto b2
	default:
		goto b4
	}
	goto bY
bZ:
	m.StepsLeft = b - 1
	eM = Fn8025(m)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		goto b6
	}
	aD = eM
	goto b0
b1:
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bv
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = bv
	bw = 1000000000
	bx = base.I64_div_u_s(aD, bw)
	*(*int64)(unsafe.Add(a, uint32(l))) = bx
	ds = base.I32_div_u_s(base.I32_wrap_i64(aD-bx*bw), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(ds)
	P = 0
	goto c
b3:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = ak
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = ak
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(l))) = ak
	P = 0
	goto c
b5:
	*(*int32)(unsafe.Add(a, _consts[15])) = 28
	P = -1
	goto c
av:
	dG = *(*int32)(unsafe.Add(a, uint32(i)+24))
	eN = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if Q != 0 {
		goto b7
	}
	by = eN
b8:
	*(*int64)(unsafe.Add(a, uint32(c+752))) = by
	ba = dG * 1000
	if Q != 0 {
		goto b9
	}
	at = ba
ca:
	*(*int32)(unsafe.Add(a, uint32(c+760))) = at
	bb = at
	bc = ba
	goto aw
b7:
	by = 0
	goto b8
b9:
	at = 0
	goto ca
ay:
	bf = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bf
	*(*int32)(unsafe.Add(a, uint32(c+1348))) = bf
	bg = c + 88
	dI = *(*int32)(unsafe.Add(a, uint32(bg)))
	R = bg
	S = base.B2i32(dI == 0)
	goto az
aA:
	if S != 0 {
		bh = S
		goto aF
	}
	T = c + 24
	goto f
aB:
	m.StepsLeft = b - 1
	dL = Fn3024(m, c, T)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		e = R
		f = T
		h = j
		g = 10
		goto a
	}
	goto aC
aD:
	dO = *(*int32)(unsafe.Add(a, uint32(R)))
	if dO != 0 {
		goto f
	}
	goto aE
aG:
	bi = c + 176
	dQ = *(*int32)(unsafe.Add(a, uint32(bi)))
	U = bi
	V = base.B2i32(dQ == 0)
	goto aH
aI:
	if V != 0 {
		bj = V
		goto aN
	}
	W = c + 112
	goto g
aJ:
	m.StepsLeft = b - 1
	dT = Fn3024(m, c, W)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		e = U
		f = W
		h = j
		g = 11
		goto a
	}
	goto aK
aL:
	dW = *(*int32)(unsafe.Add(a, uint32(U)))
	if dW != 0 {
		goto g
	}
	goto aM
aO:
	bk = c + 264
	dY = *(*int32)(unsafe.Add(a, uint32(bk)))
	X = bk
	Y = base.B2i32(dY == 0)
	goto aP
aQ:
	if Y != 0 {
		bl = Y
		goto aV
	}
	Z = c + 200
	goto h
aR:
	m.StepsLeft = b - 1
	d1 = Fn3024(m, c, Z)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		e = X
		f = Z
		h = j
		g = 12
		goto a
	}
	goto aS
aT:
	d4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if d4 != 0 {
		goto h
	}
	goto aU
aW:
	bm = c + 352
	d6 = *(*int32)(unsafe.Add(a, uint32(bm)))
	aa = bm
	ab = base.B2i32(d6 == 0)
	goto aX
aY:
	if ab != 0 {
		bn = ab
		goto a3
	}
	ac = c + 288
	goto i
aZ:
	m.StepsLeft = b - 1
	d9 = Fn3024(m, c, ac)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		e = aa
		f = ac
		h = j
		g = 13
		goto a
	}
	goto a0
a1:
	ec = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ec != 0 {
		goto i
	}
	goto a2
a4:
	bo = c + 440
	ee = *(*int32)(unsafe.Add(a, uint32(bo)))
	ad = bo
	ae = base.B2i32(ee == 0)
	goto a5
a6:
	if ae != 0 {
		ag = ae
		goto bb
	}
	af = c + 376
	goto j
a7:
	m.StepsLeft = b - 1
	eh = Fn3024(m, c, af)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		e = ad
		f = af
		h = j
		g = 14
		goto a
	}
	goto a8
a9:
	ek = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ek != 0 {
		goto j
	}
	goto ba
bc:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	ah = base.B2i32(em&3 == 0)
	goto bd
be:
	if ah != 0 {
		ai = ah
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+1340)))
	if au != 0 {
		ai = au
		goto k
	}
	av = au
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn3025(m, c)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		e = av
		f = ag
		h = j
		g = 15
		goto a
	}
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn3026(m, c)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		e = ai
		f = ag
		h = j
		g = 16
		goto a
	}
	goto bj
bl:
	aw = bp
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn2841(m, c, 2, aw)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		e = aw
		f = bq
		h = bz
		g = 17
		goto a
	}
	goto l
bo:
	m.G0 = i + 48
	goto bp
}
func Fn3044(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, cn, co, cp, cq, cr, t, cs, ct, cu, cv, cw, cx, cy, i, a5 int32
	var a6, j, e, f, g, cz, cA, cB, cC, cD, cE, cF, h, cG, cH, u int32
	var cI, k, c, cJ, D, E, cK, a7, cL, cM, cN, cO, cP, F, cQ, cR int32
	var cS, cT, G, ai, aj, ak, cU, cV, cW, cX, cY, cZ, c0, c1, a8, a9 int32
	var c2, c3, ba, c4, c5, c6, c7, c8, c9, da, H, db, dc, dd, bb, de int32
	var bc, df, bd, al, dg, I, dh, J, di, dj, dk, dl, dm, am, dn, do int32
	var dp, be, an, bf, dq, dr, ds, dt, du, dv, dw, bg, dx, dy, bh, bi int32
	var ao, w, bj, dz, ap, dA, bk, dB, dC, dD, dE, dF, dG, dH, dI, aq int32
	var dJ, dK, dL, bl, dM, dN, bm, bn, dO, bo, y, K, dP, L, bp, dQ int32
	var x, N, dR, ar, dS, z, O, P, dT, dU, bq, dV, dW, dX, dY, br int32
	var dZ, bs, bt, bu, bv, d0, Q, R, A, d1, B, d2, d3, d4, d5, d6 int32
	var d7, as, d8, d9, ea, at, bw, au, eb, ec, ed, ee, ef, eg, eh, bx int32
	var ei, by, av, ej, bz, ek, el, em, en, eo, ep, eq, aw, er, es, et int32
	var eu, ev, bA, ew, S, ex, bB, ey, ez, eA, eB, eC, ax, eD, eE, eF int32
	var ay, bC, az, eG, eH, eI, eJ, eK, eL, eM, bD, eN, bE, aA, bF, eO int32
	var T, eP, eQ, eR, eS, eT, eU, eV, eW, eX, aB, eY, eZ, e0, e1, bG int32
	var e2, e3, aC, bH, U, e4, aD, bI, e5, V, aE, bJ, e6, C, aF, e7 int32
	var e8, bK, e9, fa, fb, fc, bL, fd, bM, bN, aG, aH, fe, W, ff, bO int32
	var fg, fh, fi, fj, fk, aI, fl, fm, fn, aJ, bP, aK, fo, fp, fq, fr int32
	var fs, ft, fu, bQ, fv, bR, aL, fw, bS, fx, fy, fz, fA, fB, fC, fD int32
	var aM, fE, fF, fG, fH, fI, X, aN, aO, fJ, fK, fL, fM, bT, aP, aQ int32
	var fN, Y, Z, fO, fP, fQ, fR, fS, fT, aa, fU, fV, fW, fX, ab, aR int32
	var aS, aT, fY, fZ, f0, f1, f2, f3, f4, f5, bU, bV, f6, f7, bW, f8 int32
	var f9, ga, gb, gc, gd, ge, ac, gf, gg, gh, bX, gi, bY, gj, aU, bZ int32
	var b0, gk, gl, b1, b2, b3, aV, gm, aW, b4, b5, b6, gn, aX, b7, b8 int32
	var aY, gp, b9, ca, ad, aZ, cb, cc, cd, gq, gr, gs, ce, gt, gu, a0 int32
	var ae, af, gv, gw, gx, gy, a1, cf, gz, gA, a2, cg, a3, ch, gB, ag int32
	var gC, ah, gD, gE, ci, gF, gG, gH, gI, cj, gJ, ck, gK, cl, cm, gL int32
	var gM, gN, gO, l, n, o, p, q, r, s, gP, gQ, gR, gS, gT, gU int32
	var v, gV, gW, gX int32
	var a4 int64
	_ = gw
	d = 0
	cn = m.G1
	if cn == 2 {
		goto m
	}
	i = 3
	a5 = d
	a6 = d
	j = d
	e = d
	f = d
	g = d
n:
	cz = m.G1
	if cz == 2 {
		goto o
	}
	h = d
p:
	cG = m.G1
	if cG == 0 {
		goto q
	}
	k = a5
	c = a6
r:
	cJ = m.G1
	if cJ == 0 {
		goto s
	}
	D = i
	E = k
t:
	cK = m.G1
	a7 = 0
	if base.B2i32(cK == a7)|base.B2i32(h == a7) != 0 {
		goto u
	}
	bc = D
v:
	df = m.G1
	if df == 0 {
		goto b
	}
	bd = bc
	al = E
w:
	dg = m.G1
	if dg != 0 {
		goto x
	}
	I = c + 12
y:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(h == 1) != 0 {
		goto z
	}
A:
	dN = m.G1
	if dN == 0 {
		goto b
	}
	bm = I
	bn = al
B:
	dO = m.G1
	if dO == 0 {
		goto C
	}
	Q = bm
	R = bn
	A = j
D:
	d1 = m.G1
	if d1 == 0 {
		goto E
	}
	B = Q
F:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(h == 2) != 0 {
		goto G
	}
H:
	ev = m.G1
	if ev == 0 {
		bG = B
		goto I
	}
	bA = B
J:
	ew = m.G1
	if ew != 0 {
		goto K
	}
	S = c + 12
L:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(h == 3) != 0 {
		goto M
	}
N:
	bG = S
I:
	e2 = m.G1
	if e2 == 0 {
		goto O
	}
	bN = bG
	aG = R
	aH = A
P:
	fe = m.G1
	if fe != 0 {
		goto Q
	}
	W = c + 12
R:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(h == 4) != 0 {
		goto S
	}
T:
	fI = m.G1
	if fI == 0 {
		goto b
	}
	X = W
	aN = aG
	aO = aH
U:
	fJ = m.G1
	if fJ == 0 {
		goto V
	}
W:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(h == 5) != 0 {
		goto X
	}
Y:
	fM = m.G1
	if fM == 0 {
		goto Z
	}
	bT = X
	aP = aN
	aQ = aO
aa:
	fN = m.G1
	if fN == 0 {
		goto ab
	}
	Y = bT
	Z = aP
ac:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(h == 6) != 0 {
		goto ad
	}
	bY = Y
ae:
	gj = m.G1
	if gj == 0 {
		goto b
	}
	aU = bY
	bZ = Z
	b0 = aQ
af:
	gk = m.G1
	if gk != 0 {
		goto ag
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aU+328)))
	b1 = gl
ah:
	b2 = bZ
	b3 = b0
	aV = b1
ai:
	gm = m.G1
	if gm == 0 {
		goto aj
	}
	aX = aV
	b7 = b2
	b8 = b3
	aY = e
ak:
	gp = m.G1
	if gp == 0 {
		goto al
	}
	b9 = aX
	ca = b7
am:
	ad = b9
	aZ = ca
	cb = b8
	cc = f
	cd = g
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gq = m.G1
	if gq == 0 {
		goto ao
	}
	a0 = cb
	ae = cc
	af = cd
ap:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(h == 7) != 0 {
		goto aq
	}
ar:
	gy = m.G1
	if gy == 0 {
		goto as
	}
f:
	gA = m.G1
	if gA == 0 {
		goto at
	}
b:
	gO = m.G1
	if gO == 0 {
		goto au
	}
av:
	m.StepsLeft = b
	return
m:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 28
	cr = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(t)))
	ct = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(t)+24))
	cy = *(*int32)(unsafe.Add(a, uint32(t)+4))
	i = cs
	a5 = cy
	a6 = ct
	j = cu
	e = cv
	f = cw
	g = cx
	goto n
a:
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = s
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 4
	gU = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = r
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 28
	m.StepsLeft = b
	return
o:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	h = cF
	goto p
q:
	cH = m.G0
	u = cH - 48
	m.G0 = u
	cI = *(*int32)(unsafe.Add(a, _consts[38]))
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(u)+20)) = a4
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 1861
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 1862
	*(*int64)(unsafe.Add(a, uint32(u)+28)) = a4
	*(*int64)(unsafe.Add(a, uint32(u)+36)) = a4
	k = cI
	c = u
	goto r
s:
	switch i {
	case 0:
		bT = i
		aP = k
		aQ = j
		goto aa
	case 1:
	case 2:
		bd = i
		al = k
		goto w
	case 3:
		bm = i
		bn = k
		goto B
	case 4:
		bN = i
		aG = k
		aH = j
		goto P
	default:
		X = i
		aN = k
		aO = j
		goto U
	}
	D = k + 668
	E = c + 12
	goto t
u:
	cL = m.G1
	if cL == 2 {
		goto aw
	}
	G = D
	ai = 1863
	aj = 1864
	ak = E
ax:
	cU = m.G1
	cV = m.G1
	if cV == 2 {
		goto ay
	}
	a8 = 0
az:
	if base.B2i32(cU == 0)|base.B2i32(a8 == 0) != 0 {
		goto aA
	}
	ba = G
aB:
	c4 = m.G1
	if c4 == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	de = m.G1
	if de == 1 {
		l = D
		n = E
		o = j
		p = e
		q = f
		r = g
		s = 0
		goto a
	}
	bc = bb
	goto v
aw:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 16
	cP = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(F)))
	cR = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = cQ
	ai = cR
	aj = cS
	ak = cT
	goto ax
aD:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = 0
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ak
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 16
	bb = 0
	goto g
ay:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	a8 = c1
	goto az
aA:
	a9 = 1
	m.StepsLeft = b - 1
	c2 = Fn5833(m, G, ai, aj, ak, a9)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == a9 {
		goto aD
	}
	ba = c2
	goto aB
aC:
	bb = ba
	goto g
x:
	I = bd
	goto y
z:
	J = 0
	di = m.G1
	if di == 2 {
		goto aE
	}
	be = J
	an = 1865
	bf = J
aF:
	dq = m.G1
	if dq == 2 {
		goto aG
	}
	bg = J
aH:
	dx = m.G1
	if dx == 0 {
		goto aI
	}
	ao = be
	w = bf
	bj = J
aJ:
	dz = m.G1
	if dz == 0 {
		goto aK
	}
	ap = an
aL:
	dA = m.G1
	bk = 0
	if base.B2i32(dA == bk)|base.B2i32(bg == bk) != 0 {
		goto aM
	}
h:
	dC = m.G1
	if dC == 0 {
		goto aN
	}
i:
	bl = 1
	dM = m.G1
	if dM == bl {
		l = I
		n = al
		o = j
		p = e
		q = f
		r = g
		s = bl
		goto a
	}
	goto A
aE:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 12
	dm = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(am)))
	do = *(*int32)(unsafe.Add(a, uint32(am)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(am)+8))
	be = dp
	an = dn
	bf = do
	goto aF
aO:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = 0
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ao
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 12
	goto i
aG:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	bg = dw
	goto aH
aI:
	dy = m.G0
	bh = dy - 16
	m.G0 = bh
	bi = *(*int32)(unsafe.Add(a, _consts[51]))
	ao = bi
	w = bh
	bj = base.B2i32(bi == 0)
	goto aJ
aK:
	if bj != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = an
	ap = w + 8
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn5869(m, ao, 3692, ap)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		goto aO
	}
	goto h
aN:
	m.G0 = w + 16
	goto i
C:
	bo = *(*int32)(unsafe.Add(a, _consts[40]))
	if bo == 0 {
		goto aP
	}
	x = bo
	N = j
aQ:
	dR = base.B2i32(x == 0)
	if x == 0 {
		z = x
		O = dR
		P = N
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, _consts[41]))
	if ar != 0 {
		z = x
		O = ar
		P = N
		goto c
	}
	dS = *(*int32)(unsafe.Add(a, uint32(x+328)))
	bt = ar
	bu = N
	bv = dS
aR:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(bv+16))))
	Q = base.B2i32(d0&128 == 0)
	R = bt
	A = bu
	goto D
c:
	dT = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if dT == 1 {
		goto aS
	}
aT:
	if z == 0 {
		goto aU
	}
	br = z + 328
aV:
	dZ = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = dZ
aW:
	bt = O
	bu = P
	bv = bs
	goto aR
aP:
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = y
	K = 0
	dP = base.B2i32(y == K)
	if y == K {
		z = K
		O = y
		P = dP
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(y+28)))
	bp = base.B2i32(L == 0)
	if L == 0 {
		z = K
		O = L
		P = bp
		goto c
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(L+12)))
	x = dQ
	N = bp
	goto aQ
aS:
	dU = *(*int32)(unsafe.Add(a, _consts[38]))
	bq = dU + 616
	dV = *(*int32)(unsafe.Add(a, uint32(bq)))
	if dV != 0 {
		br = bq
		goto aV
	}
	goto aT
aU:
	dW = *(*int32)(unsafe.Add(a, _consts[38]))
	dX = *(*int32)(unsafe.Add(a, uint32(dW+32)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX+328)))
	bs = dY
	goto aW
E:
	if Q != 0 {
		bA = Q
		goto J
	}
	B = c + 12
	goto F
G:
	d3 = m.G1
	if d3 == 2 {
		goto aX
	}
	at = B
	bw = d
	au = 1899
aY:
	eb = m.G1
	if eb == 2 {
		goto aZ
	}
	bx = d
a0:
	ei = m.G1
	if ei == 0 {
		goto a1
	}
	av = bw
a2:
	ej = m.G1
	bz = 0
	if base.B2i32(ej == bz)|base.B2i32(bx == bz) != 0 {
		goto a3
	}
d:
	eu = m.G1
	if eu == 1 {
		l = B
		n = R
		o = A
		p = e
		q = f
		r = g
		s = 2
		goto a
	}
	goto H
aX:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 12
	d7 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(as)))
	d9 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(as)+8))
	at = d9
	bw = ea
	au = d8
	goto aY
a4:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = 0
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = au
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = av
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 12
	goto d
aZ:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	bx = eh
	goto a0
a1:
	by = *(*int32)(unsafe.Add(a, _consts[53]))
	if by == 0 {
		goto d
	}
	av = by
	goto a2
a3:
	m.StepsLeft = b - 1
	m.T0[au].(func(*base.Module, int32, int32))(m, av, at)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		goto a4
	}
	goto d
K:
	S = bA
	goto L
M:
	bB = 0
	ey = m.G1
	if ey == 2 {
		goto a5
	}
	ay = S
	bC = bB
	az = 1899
a6:
	eG = m.G1
	if eG == 2 {
		goto a7
	}
	bD = bB
a8:
	eN = m.G1
	if eN != 0 {
		goto a9
	}
	bE = *(*int32)(unsafe.Add(a, _consts[53]))
	aA = bE
	bF = base.B2i32(bE == 0)
ba:
	eO = m.G1
	T = 0
	eP = m.G1
	if base.B2i32(bF&base.B2i32(eO == T) == T)&(base.B2i32(eP == T)|base.B2i32(bD == T)) != 0 {
		goto bb
	}
bc:
	eR = m.G1
	if eR != 0 {
	}
bd:
	e1 = m.G1
	if e1 == 1 {
		l = S
		n = R
		o = A
		p = e
		q = f
		r = g
		s = 3
		goto a
	}
	goto N
a5:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 12
	eC = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(ax)))
	eE = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	ay = eE
	bC = eF
	az = eD
	goto a6
be:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = 0
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = az
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = aA
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 12
	goto bd
a7:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	bD = eM
	goto a8
a9:
	aA = bC
	bF = d
	goto ba
bb:
	m.StepsLeft = b - 1
	m.T0[az].(func(*base.Module, int32, int32))(m, aA, ay)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		goto be
	}
	goto bc
O:
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if e3 == 0 {
		goto b
	}
	aC = 0
	bH = *(*int32)(unsafe.Add(a, _consts[40]))
	if bH == aC {
		goto bf
	}
	V = bH
	aE = A
bg:
	if V != 0 {
		goto bh
	}
bi:
	C = V
	aF = aE
j:
	e7 = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if e7 == 1 {
		goto bj
	}
bk:
	if C == 0 {
		goto bl
	}
	bL = C + 328
bm:
	fd = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = fd
bn:
	b2 = C
	b3 = aF
	aV = bM
	goto ai
bf:
	U = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = U
	e4 = base.B2i32(U == 0)
	if U == 0 {
		C = aC
		aF = e4
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(U+28)))
	bI = base.B2i32(aD == 0)
	if aD == 0 {
		C = aC
		aF = bI
		goto j
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	V = e5
	aE = bI
	goto bg
bh:
	bJ = *(*int32)(unsafe.Add(a, _consts[41]))
	e6 = base.B2i32(bJ == 0)
	if bJ == 0 {
		aU = V
		bZ = e6
		b0 = aE
		goto af
	}
	goto bi
bj:
	e8 = *(*int32)(unsafe.Add(a, _consts[38]))
	bK = e8 + 616
	e9 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if e9 != 0 {
		bL = bK
		goto bm
	}
	goto bk
bl:
	fa = *(*int32)(unsafe.Add(a, _consts[38]))
	fb = *(*int32)(unsafe.Add(a, uint32(fa+32)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb+328)))
	bM = fc
	goto bn
Q:
	W = bN
	goto R
S:
	bO = 0
	fg = m.G1
	if fg == 2 {
		goto bo
	}
	aJ = W
	bP = bO
	aK = 1866
bp:
	fo = m.G1
	if fo == 2 {
		goto bq
	}
	bQ = bO
br:
	fv = m.G1
	if fv == 0 {
		goto bs
	}
	aL = bP
bt:
	fw = m.G1
	bS = 0
	if base.B2i32(fw == bS)|base.B2i32(bQ == bS) != 0 {
		goto bu
	}
e:
	fH = m.G1
	if fH == 1 {
		l = W
		n = aG
		o = aH
		p = e
		q = f
		r = g
		s = 4
		goto a
	}
	goto T
bo:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 12
	fk = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(aI)))
	fm = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	aJ = fm
	bP = fn
	aK = fl
	goto bp
bv:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = 0
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aK
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = aL
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 12
	goto e
bq:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	bQ = fu
	goto br
bs:
	bR = *(*int32)(unsafe.Add(a, _consts[54]))
	if bR == 0 {
		goto e
	}
	aL = bR
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn5869(m, aL, aK, aJ)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		goto bv
	}
	goto e
V:
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	goto W
X:
	m.StepsLeft = b - 1
	Fn2365(m, 16883786, c)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		l = X
		n = aN
		o = aO
		p = e
		q = f
		r = g
		s = 5
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Y = aP + 628
	Z = c + 12
	goto ac
ad:
	fP = m.G1
	if fP == 2 {
		goto bw
	}
	ab = Y
	aR = 1863
	aS = 1864
	aT = Z
bx:
	fY = m.G1
	fZ = m.G1
	if fZ == 2 {
		goto by
	}
	bU = 0
bz:
	if base.B2i32(fY == 0)|base.B2i32(bU == 0) != 0 {
		goto bA
	}
	bW = ab
bB:
	f8 = m.G1
	if f8 == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gi = m.G1
	if gi == 1 {
		l = Y
		n = Z
		o = aQ
		p = e
		q = f
		r = g
		s = 6
		goto a
	}
	bY = bX
	goto ae
bw:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 16
	fT = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(aa)))
	fV = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = fU
	aR = fV
	aS = fW
	aT = fX
	goto bx
bD:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = 0
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aT
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 16
	bX = 0
	goto k
by:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	bU = f5
	goto bz
bA:
	bV = 1
	m.StepsLeft = b - 1
	f6 = Fn5833(m, ab, aR, aS, aT, bV)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == bV {
		goto bD
	}
	bW = f6
	goto bB
bC:
	bX = bW
	goto k
ag:
	b1 = aU
	goto ah
aj:
	aW = aV + 16
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	b5 = 8
	b6 = b4 | b5
	*(*uint16)(unsafe.Add(a, uint32(aW))) = uint16(b6)
	gn = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aX = base.B2i32(gn == 0)
	b7 = aW
	b8 = b6
	aY = b4 & b5
	goto ak
al:
	if aX != 0 {
		goto f
	}
	b9 = 4
	ca = 0
	goto am
ao:
	gr = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ce = gs + ad
	gt = *(*int32)(unsafe.Add(a, uint32(ce-4)))
	gu = *(*int32)(unsafe.Add(a, uint32(ce)))
	a0 = gu
	ae = gr
	af = gt
	goto ap
aq:
	m.StepsLeft = b - 1
	gw = Fn5821(m, ae, af, a0)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		l = ad
		n = aZ
		o = a0
		p = aY
		q = ae
		r = af
		s = 7
		goto a
	}
	goto ar
as:
	a1 = aZ + 1
	cf = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gz = base.B2i32(uint32(a1) < uint32(cf))
	if uint32(a1) < uint32(cf) {
		ad = ad + 8
		aZ = a1
		cb = gz
		cc = ae
		cd = af
		goto an
	}
	goto f
at:
	if aY == 0 {
		goto bE
	}
bF:
	gN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn8210(m, gN)
	a = m.M
	b = m.StepsLeft
	goto b
bE:
	a2 = 0
	cg = *(*int32)(unsafe.Add(a, _consts[40]))
	if cg == a2 {
		goto bG
	}
	ag = cg
bH:
	if ag != 0 {
		goto bI
	}
bJ:
	ah = ag
l:
	gD = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if gD == 1 {
		goto bK
	}
bL:
	if ah == 0 {
		goto bM
	}
	cj = ah + 328
bN:
	gJ = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = gJ
bO:
	cl = ck
bP:
	cm = cl + 16
	gL = int32(*(*uint16)(unsafe.Add(a, uint32(cm))))
	gM = gL & 65527
	*(*uint16)(unsafe.Add(a, uint32(cm))) = uint16(gM)
	goto bF
bQ:
	gK = *(*int32)(unsafe.Add(a, uint32(ag+328)))
	cl = gK
	goto bP
bG:
	a3 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a3
	if a3 == 0 {
		ah = a2
		goto l
	}
	ch = *(*int32)(unsafe.Add(a, uint32(a3+28)))
	if ch == 0 {
		ah = a2
		goto l
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ch+12)))
	ag = gB
	goto bH
bI:
	gC = *(*int32)(unsafe.Add(a, _consts[41]))
	if gC == 0 {
		goto bQ
	}
	goto bJ
bK:
	gE = *(*int32)(unsafe.Add(a, _consts[38]))
	ci = gE + 616
	gF = *(*int32)(unsafe.Add(a, uint32(ci)))
	if gF != 0 {
		cj = ci
		goto bN
	}
	goto bL
bM:
	gG = *(*int32)(unsafe.Add(a, _consts[38]))
	gH = *(*int32)(unsafe.Add(a, uint32(gG+32)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH+328)))
	ck = gI
	goto bO
au:
	m.G0 = c + 48
	goto av
}
func Fn3809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bP, bQ, bR, bS, bT, e, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, f, A, ac, F, L, d, a6, a7, a8, a9, ba, bb, b6 int32
	var b7, b8, b9, ca, cb, cc, h, cd, ce, bc, ad, D, bd, i, ae, aB int32
	var y, be, cf, aC, af, cg, bf, ag, ah, N, aD, bg, bh, bi, bj, ai int32
	var aE, aF, aG, ch, aH, aj, ci, bk, ak, aI, al, am, cj, an, aJ, bl int32
	var ck, bm, O, P, cl, cm, B, Q, ao, n, c, R, cn, bn, co, ap int32
	var cp, bo, aq, ar, aK, S, cq, bp, bq, cr, cs, G, ct, aL, aM, br int32
	var aN, aO, T, cu, aP, cv, cw, U, cx, bs, as, o, V, j, bt, at int32
	var bu, cy, cz, cA, aQ, bv, bw, bx, cB, by, bz, bA, cC, au, z, W int32
	var k, cD, bB, cE, bC, cF, cG, H, cH, aR, aS, cI, av, aT, l, cJ int32
	var bD, cK, cL, I, cM, aU, aw, aV, cN, bE, cO, cP, J, cQ, aW, ax int32
	var aX, cR, bF, cS, cT, X, cU, bG, aY, Y, E, Z, ay, cV, cW, cX int32
	var az, cY, bH, bI, cZ, c0, K, c1, aZ, a0, aA, a1, aa, c2, bJ, c3 int32
	var c4, ab, c5, bK, a2, a3, a4, a5, bL, bM, bN, bO, c6, c7, c8, p int32
	var q, r, s, t, u, v, w, x, c9, da, db, dc, dd, de, g, df int32
	var dg, dh int32
	_ = cj
	C = 0
	bP = m.G1
	if bP == 2 {
		goto e
	}
	f = l0
	A = l1
	ac = l2
	F = l3
	L = l4
	d = l5
	a6 = C
	a7 = C
	a8 = C
	a9 = C
	ba = C
	bb = C
f:
	b6 = m.G1
	if b6 == 2 {
		goto g
	}
	h = C
h:
	cd = m.G1
	if cd == 0 {
		goto i
	}
	B = a6
	Q = a7
	ao = a8
	n = a9
	c = ba
	R = bb
j:
	cn = m.G1
	if cn == 0 {
		goto k
	}
	aq = A
	ar = ac
	aK = Q
	S = ao
l:
	cq = m.G1
	bp = 0
	if base.B2i32(cq == bp)|base.B2i32(h == bp) != 0 {
		goto m
	}
	G = R
n:
	ct = m.G1
	if ct == 0 {
		goto o
	}
	aN = aq
	aO = d
	T = aK
p:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(h == 1) != 0 {
		goto q
	}
	U = B
r:
	cx = m.G1
	if cx == 0 {
		goto s
	}
	as = aN
	o = ar
	V = aO
	j = U
	bt = T
	at = S
	bu = G
t:
	cy = m.G1
	if cy == 0 {
		goto u
	}
	au = as
	z = L
	W = bt
	k = bu
v:
	cD = m.G1
	if W != 0 {
		goto w
	}
	bB = 1
x:
	if bB != 0 {
		goto y
	}
	aY = au
	Y = V
	E = j
	Z = W
	ay = at
z:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(h == 6) != 0 {
		goto A
	}
B:
	cX = m.G1
	if cX == 0 {
		goto C
	}
	az = aY
D:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(h == 7) != 0 {
		goto E
	}
	K = ay
F:
	c1 = m.G1
	if c1 == 0 {
		goto G
	}
	aA = az
	a1 = Y
	aa = Z
H:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(h == 8) != 0 {
		goto I
	}
	ab = E
J:
	c5 = m.G1
	if c5 == 0 {
		goto K
	}
	a2 = aA
	a3 = o
	a4 = z
	a5 = a1
	bL = ab
	bM = aa
	bN = K
	bO = k
L:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(h == 9) != 0 {
		goto M
	}
b:
	c8 = m.G1
	if c8 == 0 {
		goto N
	}
O:
	m.StepsLeft = b
	return
e:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 48
	bT = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = bU
	A = b5
	ac = bV
	F = bW
	L = bX
	d = bY
	a6 = bZ
	a7 = b0
	a8 = b2
	a9 = b1
	ba = b3
	bb = b4
	goto f
a:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = x
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = w
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 48
	m.StepsLeft = b
	return
g:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	h = cc
	goto h
i:
	ce = m.G0
	bc = 112
	ad = ce - bc
	m.G0 = ad
	D = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	bd = 8
	i = *(*int32)(unsafe.Add(a, uint32(A+bd)))
	ae = *(*int32)(unsafe.Add(a, uint32(d+60)))
	aB = *(*int32)(unsafe.Add(a, uint32(ae+bd)))
	y = *(*int32)(unsafe.Add(a, uint32(d+bc)))
	be = aB + y<<2
	cf = *(*int32)(unsafe.Add(a, uint32(be)))
	if uint32(cf) <= uint32(i) {
		goto P
	}
	bj = y - 8
	if uint32(y) < uint32(bj) {
		goto Q
	}
	ai = bj
R:
	aE = y
	aF = be - 4
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aE) <= uint32(ai) {
		aH = ai
		goto d
	}
	aG = aE - 1
	ch = *(*int32)(unsafe.Add(a, uint32(aF)))
	if uint32(i) < uint32(ch) {
		aE = aG
		aF = aF - 4
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d+112))) = aG
	O = D + aG
	P = ai
c:
	cl = *(*int32)(unsafe.Add(a, uint32(A+4)))
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	B = O
	Q = cm - 37
	ao = P
	n = cl
	c = ad
	R = i
	goto j
d:
	aj = ad + 104
	ci = *(*int32)(unsafe.Add(a, uint32(ae)))
	bk = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	ak = 0
	aI = ci - 1
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(uint32(aI-ak)>>1) + ak
	am = *(*int32)(unsafe.Add(a, uint32(bk+al<<2)))
	if i == am {
		goto U
	}
	cj = base.B2i32(uint32(am) < uint32(i))
	if uint32(am) < uint32(i) {
		goto V
	}
	an = ak
W:
	if uint32(am) < uint32(i) {
		goto X
	}
	aJ = al - 1
Y:
	if uint32(an) <= uint32(aJ) {
		ak = an
		aI = aJ
		goto T
	}
	bl = an - 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bl + D
	ck = *(*int32)(unsafe.Add(a, uint32(bk+bl<<2)))
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = i - ck
Z:
	bm = *(*int32)(unsafe.Add(a, uint32(ad)+104))
	*(*int32)(unsafe.Add(a, uint32(d+112))) = bm - D
	O = bm
	P = aH
	goto c
P:
	aC = y + 1
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(aC) < uint32(af) {
		goto aa
	}
ab:
	O = D + y
	P = af
	goto c
ac:
	bf = y + 9
	if uint32(bf) < uint32(af) {
		goto ad
	}
	ag = af
ae:
	if uint32(ag) <= uint32(aC) {
		aH = ag
		goto d
	}
	ah = ag - 1
	N = y
	aD = y<<2 + aB + 4
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(aD)))
	if uint32(i) < uint32(bg) {
		goto ag
	}
	if bg == i {
		goto ah
	}
	bi = N + 1
	if ah != bi {
		N = bi
		aD = aD + 4
		goto af
	}
	aH = ah
	goto d
aa:
	cg = *(*int32)(unsafe.Add(a, uint32(aC<<2+aB)))
	if uint32(cg) <= uint32(i) {
		goto ac
	}
	goto ab
ad:
	ag = bf
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(d+112))) = N
	O = D + N
	P = ah
	goto c
ah:
	bh = N + 1
	*(*int32)(unsafe.Add(a, uint32(d+112))) = bh
	O = D + bh
	P = ah
	goto c
Q:
	ai = 0
	goto R
U:
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aj))) = D + al
	goto Z
V:
	an = al + 1
	goto W
X:
	aJ = aI
	goto Y
k:
	switch Q {
	case 0:
		as = A
		o = ac
		V = d
		j = B
		bt = Q
		at = ao
		bu = R
		goto t
	default:
		a2 = A
		a3 = ac
		a4 = L
		a5 = d
		bL = B
		bM = Q
		bN = ao
		bO = R
		goto L
	case 5:
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d+84)))
	co = *(*int32)(unsafe.Add(a, uint32(A+16)))
	ap = *(*int32)(unsafe.Add(a, uint32(bn+co<<2-4)))
	if ap&1 != 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	cp = Fn6298(m, ap)
	a = m.M
	b = m.StepsLeft
	bo = cp
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 6
	aq = c + 16
	ar = bn
	aK = ap
	S = bo
	goto l
ai:
	bo = ap<<8 | 14
	goto aj
m:
	bq = 1
	m.StepsLeft = b - 1
	cr = Fn3770(m, f, B, n, 7, bq, aq)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == bq {
		p = aq
		q = ar
		r = L
		s = d
		t = B
		u = aK
		v = S
		w = R
		x = 0
		goto a
	}
	G = cr
	goto n
o:
	aL = F + 12
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(G+8))) = aM
	*(*int32)(unsafe.Add(a, uint32(aL))) = G
	br = aM + 4
	*(*int32)(unsafe.Add(a, uint32(br))) = G
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	aN = br
	aO = aM
	T = aL
	goto p
q:
	aP = 1
	m.StepsLeft = b - 1
	cv = Fn3770(m, f, B, n, 37, aP, c)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == aP {
		p = aN
		q = ar
		r = L
		s = aO
		t = B
		u = T
		v = S
		w = G
		x = aP
		goto a
	}
	U = cv
	goto r
s:
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U+8))) = bs
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	*(*int32)(unsafe.Add(a, uint32(bs+4))) = U
	goto b
u:
	cz = *(*int32)(unsafe.Add(a, uint32(V+84)))
	cA = *(*int32)(unsafe.Add(a, uint32(as+20)))
	aQ = *(*int32)(unsafe.Add(a, uint32(cz+cA<<2-4)))
	bv = 0
	bw = base.B2i32(aQ&1 == bv)
	if bw == bv {
		goto ak
	}
	m.StepsLeft = b - 1
	cB = Fn6298(m, aQ)
	a = m.M
	b = m.StepsLeft
	by = bw
	bz = cB
al:
	bA = as + 16
	cC = *(*int32)(unsafe.Add(a, uint32(bA)))
	au = bA
	z = by
	W = cC
	k = bz
	goto v
ak:
	bx = aQ << 8
	by = bx
	bz = bx | 14
	goto al
w:
	bB = cD
	goto x
y:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(h == 2) != 0 {
		goto am
	}
	H = at
an:
	cH = m.G1
	if cH == 0 {
		goto ao
	}
	av = au
	aT = V
	l = W
ap:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(h == 3) != 0 {
		goto aq
	}
	I = H
ar:
	cM = m.G1
	if cM == 0 {
		goto as
	}
	aw = av
	aV = aT
at:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(h == 4) != 0 {
		goto au
	}
	J = I
av:
	cQ = m.G1
	if cQ == 0 {
		goto aw
	}
	ax = aw
	aX = aV
ax:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(h == 5) != 0 {
		goto ay
	}
	X = j
az:
	cU = m.G1
	if cU == 0 {
		goto aA
	}
	aY = ax
	Y = aX
	E = X
	Z = l
	ay = J
	goto z
am:
	bC = 0
	m.StepsLeft = b - 1
	cF = Fn3767(m, f, j, n, 9, bC, bC)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		p = au
		q = o
		r = z
		s = V
		t = j
		u = W
		v = at
		w = k
		x = 2
		goto a
	}
	H = cF
	goto an
ao:
	aR = F + 12
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(H+8))) = aS
	*(*int32)(unsafe.Add(a, uint32(aR))) = H
	*(*int32)(unsafe.Add(a, uint32(aS+4))) = H
	cI = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cI
	av = c - -64
	aT = aS
	l = aR
	goto ap
aq:
	bD = 1
	m.StepsLeft = b - 1
	cK = Fn3770(m, f, j, n, 7, bD, av)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == bD {
		p = av
		q = o
		r = z
		s = aT
		t = j
		u = l
		v = H
		w = k
		x = 3
		goto a
	}
	I = cK
	goto ar
as:
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(I+8))) = aU
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	*(*int32)(unsafe.Add(a, uint32(aU+4))) = I
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 6
	aw = c + 48
	aV = aU
	goto at
au:
	bE = 1
	m.StepsLeft = b - 1
	cO = Fn3770(m, f, j, n, 7, bE, aw)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == bE {
		p = aw
		q = o
		r = z
		s = aV
		t = j
		u = l
		v = I
		w = k
		x = 4
		goto a
	}
	J = cO
	goto av
aw:
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(J+8))) = aW
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	*(*int32)(unsafe.Add(a, uint32(aW+4))) = J
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	ax = c + 32
	aX = aW
	goto ax
ay:
	bF = 1
	m.StepsLeft = b - 1
	cS = Fn3770(m, f, j, n, 37, bF, ax)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == bF {
		p = ax
		q = o
		r = z
		s = aX
		t = j
		u = l
		v = J
		w = k
		x = 5
		goto a
	}
	X = cS
	goto az
aA:
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(X+8))) = bG
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	*(*int32)(unsafe.Add(a, uint32(bG+4))) = X
	goto b
A:
	m.StepsLeft = b - 1
	Fn3809(m, f, Z, o, F, 0, Y)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		p = aY
		q = o
		r = z
		s = Y
		t = E
		u = Z
		v = ay
		w = k
		x = 6
		goto a
	}
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 0
	az = c + 96
	goto D
E:
	bH = 7
	bI = 1
	m.StepsLeft = b - 1
	cZ = Fn3770(m, f, E, n, bH, bI, az)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == bI {
		p = az
		q = o
		r = z
		s = Y
		t = E
		u = Z
		v = ay
		w = k
		x = bH
		goto a
	}
	K = cZ
	goto F
G:
	aZ = F + 12
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(K+8))) = a0
	*(*int32)(unsafe.Add(a, uint32(aZ))) = K
	*(*int32)(unsafe.Add(a, uint32(a0+4))) = K
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = k
	aA = c + 80
	a1 = a0
	aa = aZ
	goto H
I:
	bJ = 1
	m.StepsLeft = b - 1
	c3 = Fn3770(m, f, E, n, 37, bJ, aA)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == bJ {
		p = aA
		q = o
		r = z
		s = a1
		t = E
		u = aa
		v = K
		w = k
		x = 8
		goto a
	}
	ab = c3
	goto J
K:
	bK = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab+8))) = bK
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	*(*int32)(unsafe.Add(a, uint32(bK+4))) = ab
	goto b
M:
	m.StepsLeft = b - 1
	Fn3797(m, f, a2, a3, a4, a5)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		p = a2
		q = a3
		r = a4
		s = a5
		t = bL
		u = bM
		v = bN
		w = bO
		x = 9
		goto a
	}
	goto b
N:
	m.G0 = c + 112
	goto O
}
func Fn3905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, bf, bg, bh, bi, bj, u, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, g, D, d, z, x, aA, aB, aC, ap, aq, O, bv, bw, bx int32
	var by, bz, bA, bB, i, bC, bD, aD, ar, aE, bE, bF, aF, as, P, h int32
	var bG, aG, bH, bI, e, bJ, bK, aH, aI, aJ, bL, bM, bN, aK, aL, bO int32
	var Q, R, f, bP, aM, bQ, aN, bR, E, bS, at, aO, bT, bU, S, T int32
	var b, U, bV, aP, bW, bX, F, bY, aQ, aR, bZ, b0, b1, V, W, v int32
	var b2, aS, b3, b4, G, b5, aT, b6, b7, X, Y, Z, b8, aU, b9, ca int32
	var H, cb, aV, cc, cd, aa, ab, ac, ce, aW, cf, cg, A, ch, aX, ci int32
	var cj, ad, ae, ck, aY, aZ, cl, cm, I, cn, a0, co, cp, a1, af, ag int32
	var B, ah, cq, a2, cr, cs, J, ct, a3, cu, cv, ai, aj, ak, cw, a4 int32
	var cx, cy, K, cz, a5, cA, a6, al, au, am, cB, a7, cC, cD, C, cE int32
	var av, cF, cG, an, ao, aw, cH, a8, cI, cJ, L, cK, ax, cL, cM, ay int32
	var az, a9, cN, ba, cO, cP, N, cQ, bb, bc, bd, j, k, l, n, o int32
	var p, q, r, s, t, cR, cS, cT, cU, cV, cW, w, cX, cY, cZ int32
	var be int64
	y = 0
	bf = m.G1
	if bf == 2 {
		goto b
	}
	g = l0
	D = l1
	d = l2
	z = l3
	x = l4
	aA = y
	aB = y
	aC = y
	ap = y
	aq = y
	O = y
c:
	bv = m.G1
	if bv == 2 {
		goto d
	}
	i = y
e:
	bC = m.G1
	if bC == 0 {
		goto f
	}
	as = aA
	P = aB
	h = aC
g:
	bG = m.G1
	aG = 0
	if base.B2i32(bG == aG)|base.B2i32(i == aG) != 0 {
		goto h
	}
	e = aq
i:
	bJ = m.G1
	if bJ == 0 {
		goto j
	}
	Q = as
	R = P
	f = ap
k:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(i == 1) != 0 {
		goto l
	}
	E = Q
m:
	bS = m.G1
	if bS == 0 {
		goto n
	}
	S = D
	T = E
	b = R
	U = O
o:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(i == 2) != 0 {
		goto p
	}
	F = T
q:
	bY = m.G1
	if bY == 0 {
		goto r
	}
	V = S
	W = F
	v = U
s:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(i == 3) != 0 {
		goto t
	}
	G = W
u:
	b5 = m.G1
	if b5 == 0 {
		goto v
	}
	X = V
	Y = z
	Z = G
w:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(i == 4) != 0 {
		goto x
	}
	H = Z
y:
	cb = m.G1
	if cb == 0 {
		goto z
	}
	aa = X
	ab = Y
	ac = H
A:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(i == 5) != 0 {
		goto B
	}
	A = ac
C:
	ch = m.G1
	if ch == 0 {
		goto D
	}
	ad = aa
	ae = ab
E:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(i == 6) != 0 {
		goto F
	}
	I = A
G:
	cn = m.G1
	if cn == 0 {
		goto H
	}
	af = ad
	ag = ae
	B = x
	ah = I
I:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(i == 7) != 0 {
		goto J
	}
	J = ah
K:
	ct = m.G1
	if ct == 0 {
		goto L
	}
	ai = af
	aj = ag
	ak = J
M:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(i == 8) != 0 {
		goto N
	}
	K = ak
O:
	cz = m.G1
	if cz == 0 {
		goto P
	}
	al = ai
	au = aj
	am = K
Q:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(i == 9) != 0 {
		goto R
	}
	C = am
S:
	cE = m.G1
	if cE == 0 {
		goto T
	}
	an = al
	ao = au
	aw = B
U:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(i == 10) != 0 {
		goto V
	}
	L = C
W:
	cK = m.G1
	if cK == 0 {
		goto X
	}
	ay = an
	az = d
	a9 = aw
Y:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(i == 11) != 0 {
		goto Z
	}
	N = g
aa:
	cQ = m.G1
	if cQ == 0 {
		goto ab
	}
ac:
	m.StepsLeft = c
	return
b:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 44
	bj = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	bl = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(u)+24))
	bq = *(*int32)(unsafe.Add(a, uint32(u)+28))
	br = *(*int32)(unsafe.Add(a, uint32(u)+32))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+36))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+40))
	bu = *(*int32)(unsafe.Add(a, uint32(u)+4))
	g = bk
	D = bu
	d = bl
	z = bm
	x = bn
	aA = bo
	aB = bp
	aC = bq
	ap = br
	aq = bs
	O = bt
	goto c
a:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = t
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = s
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 44
	m.StepsLeft = c
	return
d:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	i = bB
	goto e
f:
	bD = m.G0
	aD = bD - 112
	m.G0 = aD
	ar = 0
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	bE = base.B2i32(aE&16 == ar)
	if aE&16 == ar {
		goto ad
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aF = bF
ae:
	as = bE
	P = aF + 44
	h = aD
	goto g
ad:
	aF = ar
	goto ae
h:
	m.StepsLeft = c - 1
	bH = Fn3771(m, P, 36)
	a = m.M
	c = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		j = D
		k = d
		l = z
		n = x
		o = as
		p = P
		q = ap
		r = aq
		s = O
		t = 0
		goto a
	}
	e = bH
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(e))) = 1
	bK = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aH = bK + 68
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI + 1
	be = 4294967295
	*(*int64)(unsafe.Add(a, uint32(e+24))) = be
	*(*int64)(unsafe.Add(a, uint32(e+16))) = be
	*(*int32)(unsafe.Add(a, uint32(e+12))) = aI
	aJ = e + 32
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	bM = bL & 192
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(bM)
	if d != 0 {
		goto af
	}
	aK = -1
ag:
	aL = d + 20
	bO = *(*int32)(unsafe.Add(a, uint32(aL)))
	Q = bO
	R = aK
	f = aL
	goto k
af:
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = bN >> 15
	goto ag
l:
	aM = 0
	m.StepsLeft = c - 1
	bQ = Fn3767(m, g, R, Q, 18, aM, aM)
	a = m.M
	c = m.StepsLeft
	aN = 1
	bR = m.G1
	if bR == aN {
		j = D
		k = d
		l = z
		n = x
		o = Q
		p = R
		q = f
		r = e
		s = O
		t = aN
		goto a
	}
	E = bQ
	goto m
n:
	at = D + 12
	aO = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(E+8))) = aO
	*(*int32)(unsafe.Add(a, uint32(at))) = E
	*(*int32)(unsafe.Add(a, uint32(aO+4))) = E
	bT = *(*int32)(unsafe.Add(a, uint32(f)))
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h)+96)) = e
	S = bU >> 15
	T = bT
	b = at
	U = h + 96
	goto o
p:
	aP = 1
	m.StepsLeft = c - 1
	bW = Fn3770(m, g, S, T, 21, aP, U)
	a = m.M
	c = m.StepsLeft
	bX = m.G1
	if bX == aP {
		j = S
		k = d
		l = z
		n = x
		o = T
		p = b
		q = f
		r = e
		s = U
		t = 2
		goto a
	}
	F = bW
	goto q
r:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(F+8))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	*(*int32)(unsafe.Add(a, uint32(aQ+4))) = F
	aR = e + 28
	bZ = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = bZ + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = 3
	V = b1 >> 15
	W = b0
	v = h + 80
	goto s
t:
	aS = 1
	m.StepsLeft = c - 1
	b3 = Fn3770(m, g, V, W, 16, aS, v)
	a = m.M
	c = m.StepsLeft
	b4 = m.G1
	if b4 == aS {
		j = V
		k = d
		l = z
		n = x
		o = W
		p = b
		q = f
		r = e
		s = v
		t = 3
		goto a
	}
	G = b3
	goto u
v:
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(G+8))) = aT
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	*(*int32)(unsafe.Add(a, uint32(aT+4))) = G
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = z
	X = b7 >> 15
	Y = h - -64
	Z = b6
	goto w
x:
	aU = 1
	m.StepsLeft = c - 1
	b9 = Fn3770(m, g, X, Z, 7, aU, Y)
	a = m.M
	c = m.StepsLeft
	ca = m.G1
	if ca == aU {
		j = X
		k = d
		l = Y
		n = x
		o = Z
		p = b
		q = f
		r = e
		s = v
		t = 4
		goto a
	}
	H = b9
	goto y
z:
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(H+8))) = aV
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	*(*int32)(unsafe.Add(a, uint32(aV+4))) = H
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = 7
	aa = cd >> 15
	ab = h + 48
	ac = cc
	goto A
B:
	aW = 1
	m.StepsLeft = c - 1
	cf = Fn3770(m, g, aa, ac, 59, aW, ab)
	a = m.M
	c = m.StepsLeft
	cg = m.G1
	if cg == aW {
		j = aa
		k = d
		l = ab
		n = x
		o = ac
		p = b
		q = f
		r = e
		s = v
		t = 5
		goto a
	}
	A = cf
	goto C
D:
	aX = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(A+8))) = aX
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	*(*int32)(unsafe.Add(a, uint32(aX+4))) = A
	ci = *(*int32)(unsafe.Add(a, uint32(f)))
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = cj >> 15
	ae = ci
	goto E
F:
	aY = 0
	aZ = 1
	m.StepsLeft = c - 1
	cl = Fn3808(m, g, ad, ae, 173, 5, aY, aZ, aY)
	a = m.M
	c = m.StepsLeft
	cm = m.G1
	if cm == aZ {
		j = ad
		k = d
		l = ae
		n = x
		o = A
		p = b
		q = f
		r = e
		s = v
		t = 6
		goto a
	}
	I = cl
	goto G
H:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(I+8))) = a0
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	*(*int32)(unsafe.Add(a, uint32(a0+4))) = I
	co = *(*int32)(unsafe.Add(a, uint32(f)))
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	a1 = x << 1
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = a1 + 5
	af = cp >> 15
	ag = h + 32
	B = a1
	ah = co
	goto I
J:
	a2 = 1
	m.StepsLeft = c - 1
	cr = Fn3770(m, g, af, ah, 60, a2, ag)
	a = m.M
	c = m.StepsLeft
	cs = m.G1
	if cs == a2 {
		j = af
		k = d
		l = ag
		n = B
		o = ah
		p = b
		q = f
		r = e
		s = v
		t = 7
		goto a
	}
	J = cr
	goto K
L:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(J+8))) = a3
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	*(*int32)(unsafe.Add(a, uint32(a3+4))) = J
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	ai = cv >> 15
	aj = h + 16
	ak = cu
	goto M
N:
	a4 = 1
	m.StepsLeft = c - 1
	cx = Fn3770(m, g, ai, ak, 7, a4, aj)
	a = m.M
	c = m.StepsLeft
	cy = m.G1
	if cy == a4 {
		j = ai
		k = d
		l = aj
		n = B
		o = ak
		p = b
		q = f
		r = e
		s = v
		t = 8
		goto a
	}
	K = cx
	goto O
P:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(K+8))) = a5
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	*(*int32)(unsafe.Add(a, uint32(a5+4))) = K
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h))) = B + 9
	al = a6 >> 15
	au = a6
	am = cA
	goto Q
R:
	a7 = 1
	m.StepsLeft = c - 1
	cC = Fn3770(m, g, al, am, 60, a7, h)
	a = m.M
	c = m.StepsLeft
	cD = m.G1
	if cD == a7 {
		j = al
		k = d
		l = au
		n = B
		o = am
		p = b
		q = f
		r = e
		s = v
		t = 9
		goto a
	}
	C = cC
	goto S
T:
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(C+8))) = av
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	*(*int32)(unsafe.Add(a, uint32(av+4))) = C
	cF = *(*int32)(unsafe.Add(a, uint32(f)))
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	an = cG >> 15
	ao = cF
	aw = av
	goto U
V:
	a8 = 0
	m.StepsLeft = c - 1
	cI = Fn3767(m, g, an, ao, 9, a8, a8)
	a = m.M
	c = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		j = an
		k = d
		l = ao
		n = aw
		o = C
		p = b
		q = f
		r = e
		s = v
		t = 10
		goto a
	}
	L = cI
	goto W
X:
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(L+8))) = ax
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	*(*int32)(unsafe.Add(a, uint32(ax+4))) = L
	cL = *(*int32)(unsafe.Add(a, uint32(d)))
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	ay = cL >> 15
	az = cM
	a9 = ax
	goto Y
Z:
	ba = 0
	m.StepsLeft = c - 1
	cO = Fn3767(m, g, ay, az, 9, ba, ba)
	a = m.M
	c = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		j = ay
		k = az
		l = ao
		n = a9
		o = L
		p = b
		q = f
		r = e
		s = v
		t = 11
		goto a
	}
	N = cO
	goto aa
ab:
	bb = 8
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(N+bb))) = bc
	bd = 4
	*(*int32)(unsafe.Add(a, uint32(bc+bd))) = N
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(e+bb))) = N
	*(*int32)(unsafe.Add(a, uint32(N+bd))) = e
	m.G0 = h + 112
	goto ac
}
func Fn4060(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, ge, gf, gg, gh, gi, B, gj, gk, gl, gm, gn, gp, gq, t, v int32
	var ds, dt, bG, bH, bI, gr, gs, gt, gu, gv, gw, gx, d, gy, gz, du int32
	var aA, c, gA, bJ, dv, gB, dw, bK, dx, gC, dy, dz, bL, bM, Z, aB int32
	var gD, dA, bN, gE, gF, gG, gH, gI, dB, gJ, gK, I, dC, gL, gM, gN int32
	var gO, gP, gQ, gR, bO, gS, dD, aC, dE, gT, aD, gU, dF, gV, gW, bP int32
	var gX, aa, dG, gY, gZ, bQ, g0, g1, dH, g2, dI, g3, dJ, dK, dL, g4 int32
	var g5, g6, g7, g8, g9, dM, ha, hb, hc, bR, hd, bS, he, bT, dN, dO int32
	var aE, bU, bV, bW, bX, hf, bY, hg, hh, ab, q, C, bZ, b0, hi, dP int32
	var w, e, hj, dQ, dR, hk, dS, hl, b1, b2, b3, x, hm, b4, hn, ho int32
	var hp, hq, hr, b5, hs, ht, hu, u, dT, dU, hv, hw, hx, hy, hz, hA int32
	var hB, ac, hC, hD, dV, aF, J, hE, hF, hG, ad, hH, dW, hI, dX, hJ int32
	var hK, b6, hL, ae, hM, dY, hN, dZ, hO, b7, hP, aG, hQ, hR, hS, d0 int32
	var hT, hU, d1, aH, d2, hV, hW, hX, d3, hY, aI, aJ, aK, hZ, h0, h1 int32
	var h2, h3, h4, b8, h5, h6, h7, d4, h8, b9, h9, ca, ia, aL, cb, ib int32
	var ic, id, af, ie, d5, f, ig, ag, ih, ii, ij, ik, il, K, im, in int32
	var io, ip, iq, ir, aM, aN, cc, cd, ce, cf, is, it, iu, iv, iw, ix int32
	var iy, cg, iz, d6, iA, iB, aO, iC, iD, d7, ch, d8, d9, ea, y, ah int32
	var aP, ci, eb, ec, iE, ed, iF, iG, iH, ee, cj, iI, ef, eg, eh, ei int32
	var ej, ek, el, iJ, iK, iL, iM, iN, iO, L, iP, iQ, iR, em, iS, ck int32
	var iT, aQ, iU, iV, iW, aR, iX, N, iY, iZ, i0, i1, i2, O, i3, i4 int32
	var i5, i6, i7, i8, P, cl, en, eo, aS, aT, i9, ja, jb, jc, jd, je int32
	var jf, aU, jg, jh, ep, eq, aV, ai, ji, er, jj, jk, aW, jl, aj, jm int32
	var jn, es, jo, aX, jp, et, cm, cn, jq, jr, js, jt, ju, eu, ev, jv int32
	var jw, jx, co, cp, cq, cr, cs, jy, jz, jA, jB, jC, jD, Q, jE, jF int32
	var jG, jH, jI, ct, ew, R, aY, D, aZ, jJ, ex, cu, jK, jL, jM, ey int32
	var jN, ez, cv, jO, eA, eB, eC, eD, eE, jP, jQ, jR, eF, a0, a1, S int32
	var jS, cw, jT, jU, jV, jW, jX, ak, jY, jZ, j0, j1, j2, a2, a3, cx int32
	var cy, cz, j3, j4, j5, j6, j7, j8, j9, cA, ka, eG, eH, kb, kc, al int32
	var kd, ke, eI, eJ, kf, kg, eK, kh, eL, eM, ki, eN, eO, kj, kk, kl int32
	var km, kn, ko, am, kp, kq, kr, eP, ks, a4, kt, an, ku, a5, E, kv int32
	var cB, kw, kx, ky, a6, a7, kz, kA, eQ, ao, a8, ap, kB, kC, kD, a9 int32
	var kE, kF, kG, eR, aq, ar, T, kH, eS, kI, kJ, kK, kL, kM, cC, kN int32
	var kO, kP, ba, F, eT, kQ, kR, kS, kT, kU, kV, kW, bb, kX, kY, cD int32
	var r, kZ, eU, cE, k0, eV, k1, k2, bc, k3, k4, k5, bd, k6, k7, eW int32
	var k8, cF, k9, be, cG, la, lb, lc, eX, ld, cH, cI, cJ, le, lf, lg int32
	var lh, li, lj, cK, lk, ll, lm, eY, ln, bf, lo, lp, U, lq, eZ, e0 int32
	var lr, ls, lt, lu, lv, bg, lw, lx, ly, lz, bh, bi, bj, cL, lA, lB int32
	var lC, lD, lE, lF, lG, cM, lH, e1, lI, lJ, cN, e2, lK, cO, lL, lM int32
	var e3, lN, e4, lO, e5, e6, e7, lP, lQ, lR, lS, lT, lU, bk, lV, lW int32
	var lX, e8, lY, z, lZ, bl, bm, l3, l4, l5, e9, l6, l7, l8, as, G int32
	var bn, l9, cP, ma, mb, mc, md, me, cQ, mf, mg, mh, o, fa, fb, mi int32
	var mj, mk, ml, mm, mn, mo, cR, mp, mq, mr, ms, mt, mu, mv, fc, mw int32
	var fd, mx, fe, bo, bp, my, mz, bq, mA, ff, mB, fg, mC, fh, cS, cT int32
	var mD, mE, cU, mF, fi, mG, fj, fk, fl, fm, mH, mI, mJ, mK, mL, mM int32
	var cV, mN, mO, mP, mQ, mR, cW, fn, br, bs, mS, cX, mT, mU, mV, mW int32
	var mX, cY, mY, mZ, m0, A, fo, cZ, m1, m2, m3, m4, m5, m6, m7, at int32
	var m8, m9, bt, na, fp, nb, nc, s, nd, fq, ne, nf, fr, au, ng, nh int32
	var fs, ni, nj, bu, nk, nl, nm, nn, no, np, nq, nr, bv, bw, bx, by int32
	var ns, nt, nu, nv, nw, nx, c0, ny, nz, nA, ft, nB, bz, nC, bA, nD int32
	var nE, nF, nG, nH, c1, nI, nJ, nK, V, fu, fv, nL, nM, nN, nO, nP int32
	var nQ, nR, fw, nS, nT, nU, fx, nV, c2, c3, fy, nW, nX, c4, nY, fz int32
	var fA, nZ, n0, n1, n2, n3, n4, n5, n6, n7, c5, n8, n9, oa, ob, oc int32
	var fB, W, av, aw, od, ax, oe, c6, of, og, oh, oi, oj, c7, ok, ol int32
	var om, p, fC, fD, on, oo, op, oq, or, os, ot, c8, ou, ov, ow, ox int32
	var oy, oz, oA, fE, oB, fF, oC, fG, bB, bC, oD, oE, bD, oF, fH, oG int32
	var fI, oH, fJ, c9, da, oI, oJ, db, oK, fK, oL, fL, fM, fN, fO, oM int32
	var oN, oO, oP, oQ, oR, dc, oS, oT, oU, oV, oW, bE, oX, oY, oZ, o0 int32
	var o1, dd, o2, o3, o4, X, fP, fQ, o5, o6, o7, o8, o9, pa, pb, fR int32
	var pc, pd, pe, fS, pf, de, df, fT, pg, ph, dg, pi, fU, fV, pj, pk int32
	var pl, pm, pn, po, pp, pq, pr, dh, ps, pt, pu, pv, pw, fW, px, di int32
	var py, pz, pA, pB, pC, pD, pE, pF, dj, pG, pH, pI, pJ, pK, pL, pM int32
	var pN, fX, pO, pP, pQ, pR, pS, pT, pU, fY, pV, pW, pX, pY, pZ, p0 int32
	var p1, bF, dk, dl, dm, dn, p2, fZ, p3, p4, f0, f1, f2, do, f3, p5 int32
	var dp, p6, p7, p8, p9, qa, f4, qb, qc, ay, f5, qd, qe, qf, qg, qh int32
	var qi, qj, dq, qk, ql, f6, az, f7, qm, qn, f8, qo, qp, qq, qr, dr int32
	var qs, f9, qt, qu, ga, gb, qv, qw, qx, qy, qz, qA, gc, qB, qC, qD int32
	var qE, qF, g, h, i, j, k, l, n, qG, qH, qI, qJ, qK, qL, H int32
	var qM, qN, qO int32
	var gd int64
	_, _, _, _, _ = mt, np, nZ, oy, pj
	Y = 0
	ge = m.G1
	if ge == 2 {
		goto K
	}
	t = l0
	v = l1
	ds = l2
	dt = Y
	bG = Y
	bH = Y
	bI = Y
L:
	gr = m.G1
	if gr == 2 {
		goto M
	}
	d = Y
N:
	gy = m.G1
	if gy == 0 {
		goto O
	}
	aA = ds
	c = dt
P:
	gA = m.G1
	if gA == 0 {
		goto Q
	}
	bL = aA
	bM = bG
	Z = bH
	aB = bI
R:
	gD = m.G1
	dA = 0
	if base.B2i32(gD == dA)|base.B2i32(d == dA) != 0 {
		goto S
	}
	bS = bM
T:
	he = m.G1
	if he == 0 {
		goto U
	}
	dN = t
	dO = bL
V:
	aE = dN
	bU = dO
	bV = bS
	bW = Z
	bX = aB
W:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(d == 1) != 0 {
		goto X
	}
Y:
	hh = m.G1
	if hh == 0 {
		goto Z
	}
	ab = aE
	q = bU
	C = bV
	bZ = bW
	b0 = bX
l:
	hi = m.G1
	if hi == 0 {
		goto aa
	}
	w = bZ
	e = b0
ab:
	hj = m.G1
	if hj == 0 {
		goto ac
	}
	b3 = ab
	x = C
ad:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(d == 2) != 0 {
		goto ae
	}
	b9 = b3
af:
	h9 = m.G1
	if h9 == 0 {
		goto ag
	}
	aL = b9
	cb = v
ah:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(d == 3) != 0 {
		goto ai
	}
	af = aL
aj:
	ie = m.G1
	if ie == 0 {
		goto ak
	}
	f = cb
al:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(d == 4) != 0 {
		goto am
	}
	ck = af
an:
	iT = m.G1
	if iT == 0 {
		goto ao
	}
	aQ = ck
ap:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(d == 5) != 0 {
		goto aq
	}
ar:
	iW = m.G1
	if iW != 0 {
		goto as
	}
	aR = c + 24
at:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(d == 6) != 0 {
		goto au
	}
av:
	jI = m.G1
	if jI == 0 {
		goto aw
	}
	R = aR
	aY = q
	D = x
	aZ = w
ax:
	jJ = m.G1
	if jJ == 0 {
		goto ay
	}
	cu = aY
az:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(d == 7) != 0 {
		goto aA
	}
aB:
	jM = m.G1
	if jM == 0 {
		goto aC
	}
	ey = cu
aD:
	jN = m.G1
	if jN != 0 {
		goto aE
	}
	ez = 1
aF:
	cv = ez
aG:
	jO = m.G1
	if jO == 0 {
		goto aH
	}
	eC = D
aI:
	eD = cv
	eE = eC
aJ:
	jP = m.G1
	if jP == 0 {
		goto aK
	}
	a0 = eD
	a1 = eE
	S = aZ
aL:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(d == 8) != 0 {
		goto aM
	}
	a4 = a0
aN:
	kt = m.G1
	if kt != 0 {
		goto aO
	}
	an = base.B2i32(a4 != 2)
aP:
	ku = m.G1
	if ku == 0 {
		goto aQ
	}
	a5 = R
	E = a4
aR:
	kv = m.G1
	if kv == 0 {
		goto aS
	}
	ao = a5
	a8 = an
	ap = S
aT:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(d == 9) != 0 {
		goto aU
	}
	a9 = a8
aV:
	kE = m.G1
	if base.B2i32(kE == 0)|base.B2i32(d == 10) != 0 {
		goto aW
	}
	eR = ao
aX:
	aq = eR
	ar = a9
	T = ap
e:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(d == 11) != 0 {
		goto aY
	}
	bf = aq
aZ:
	lo = m.G1
	if lo == 0 {
		goto a0
	}
	U = ar
a1:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(d == 12) != 0 {
		goto a2
	}
	z = T
a3:
	lZ = m.G1
	if lZ == 0 {
		goto a4
	}
	bl = bf
	bm = E
a5:
	l3 = m.G1
	if base.B2i32(l3 == 0)|base.B2i32(d == 13) != 0 {
		goto a6
	}
	e9 = bl
a7:
	l6 = m.G1
	if l6 == 0 {
		goto a8
	}
	as = e9
	G = bm
	bn = U
a9:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(d == 14) != 0 {
		goto ba
	}
bb:
	mR = m.G1
	if mR == 0 {
		goto bc
	}
	br = as
	bs = bn
bd:
	mS = m.G1
	if base.B2i32(mS == 0)|base.B2i32(d == 15) != 0 {
		goto be
	}
	bz = br
bf:
	nC = m.G1
	if base.B2i32(nC == 0)|base.B2i32(d == 16) != 0 {
		goto bg
	}
bh:
	oc = m.G1
	if oc == 0 {
		goto bi
	}
	fB = bz
	W = G
	av = bs
	aw = z
bj:
	od = m.G1
	if od != 0 {
		goto bk
	}
	ax = c + 24
bl:
	oe = m.G1
	if base.B2i32(oe == 0)|base.B2i32(d == 17) != 0 {
		goto bm
	}
bn:
	oW = m.G1
	if base.B2i32(oW == 0)|base.B2i32(d == 18) != 0 {
		goto bo
	}
bp:
	pw = m.G1
	if pw == 0 {
		goto bq
	}
	di = ax
br:
	py = m.G1
	if base.B2i32(py == 0)|base.B2i32(d == 19) != 0 {
		goto bs
	}
bt:
	p1 = m.G1
	if p1 == 0 {
		goto bu
	}
	bF = di
	dk = f
	dl = W
	dm = av
	dn = aw
bv:
	p2 = m.G1
	if base.B2i32(p2 == 0)|base.B2i32(d == 20) != 0 {
		goto bw
	}
bx:
	p4 = m.G1
	if p4 == 0 {
		goto by
	}
	f0 = bF
	f1 = dk
	f2 = dl
	do = dm
	f3 = dn
bz:
	p5 = m.G1
	if base.B2i32(p5 == 0)|base.B2i32(d == 21) != 0 {
		goto bA
	}
bB:
	qF = m.G1
	if qF == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 28
	gi = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(gi)))
	gj = *(*int32)(unsafe.Add(a, uint32(B)))
	gk = *(*int32)(unsafe.Add(a, uint32(B)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(B)+12))
	gm = *(*int32)(unsafe.Add(a, uint32(B)+16))
	gn = *(*int32)(unsafe.Add(a, uint32(B)+20))
	gp = *(*int32)(unsafe.Add(a, uint32(B)+24))
	gq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	t = gj
	v = gq
	ds = gk
	dt = gl
	bG = gm
	bH = gn
	bI = gp
	goto L
a:
	qG = m.G2
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	*(*int32)(unsafe.Add(a, uint32(qH))) = n
	qI = m.G2
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	*(*int32)(unsafe.Add(a, uint32(qI))) = qK + 4
	qL = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(qL)))
	*(*int32)(unsafe.Add(a, uint32(H))) = g
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = l
	qM = m.G2
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(qM))) = qO + 28
	m.StepsLeft = b
	return 0
M:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	d = gx
	goto N
O:
	gz = m.G0
	du = gz - 240
	m.G0 = du
	aA = base.B2i32(t <= 0)
	c = du
	goto P
Q:
	if aA != 0 {
		aE = t
		bU = aA
		bV = bG
		bW = bH
		bX = bI
		goto W
	}
	bJ = 2
	dv = *(*int32)(unsafe.Add(a, uint32(t<<(uint(bJ)%32)+v-4)))
	gB = m.G0
	dw = 16
	bK = gB - dw
	m.G0 = bK
	dx = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = dx
	gC = *(*int32)(unsafe.Add(a, uint32(dx+8)))
	m.StepsLeft = b - 1
	dy = Fn6940(m, gC)
	a = m.M
	b = m.StepsLeft
	m.G0 = bK + dw
	dz = base.B2i32(dy == 0)
	if dy == 0 {
		ab = t
		q = t
		C = bJ
		bZ = dv
		b0 = dz
		goto l
	}
	bL = t
	bM = bJ
	Z = dv
	aB = dz
	goto R
S:
	bN = 0
	gE = m.G1
	if gE == 2 {
		goto bD
	}
	I = Z
	dC = bN
bE:
	gL = m.G1
	if gL == 2 {
		goto bF
	}
	bO = bN
bG:
	gS = m.G1
	if gS == 0 {
		goto bH
	}
	aC = dC
	dE = bN
bI:
	gT = m.G1
	if gT == 0 {
		goto bJ
	}
	aD = aC
bK:
	gU = m.G1
	dF = 0
	if base.B2i32(gU == dF)|base.B2i32(bO == dF) != 0 {
		goto bL
	}
	bP = I
bM:
	gX = m.G1
	if gX == 0 {
		goto bN
	}
	aa = bP
	dG = aD
bO:
	gY = m.G1
	if gY == 0 {
		goto bP
	}
	bQ = dG
bQ:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(bO == 1) != 0 {
		goto bR
	}
	dI = aa
bS:
	g3 = m.G1
	if g3 == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	hd = m.G1
	if hd == 1 {
		g = t
		h = v
		i = bL
		j = bM
		k = Z
		l = aB
		n = 0
		goto a
	}
	bS = bR
	goto T
bD:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 8
	gI = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(gI)))
	gJ = *(*int32)(unsafe.Add(a, uint32(dB)))
	gK = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	I = gJ
	dC = gK
	goto bE
m:
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = dL
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 4
	g9 = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dJ
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = dK
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 8
	bR = 0
	goto f
bF:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 4
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	bO = gR
	goto bG
bH:
	dD = *(*int32)(unsafe.Add(a, uint32(I)))
	aC = dD
	dE = dD & 32768
	goto bI
bJ:
	if dE != 0 {
		aa = I
		dG = aC
		goto bO
	}
	aD = int32(uint32(aC)>>16) & 15
	goto bK
bL:
	m.StepsLeft = b - 1
	gV = Fn3097(m, I, aD)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		dJ = I
		dK = aD
		dL = 0
		goto m
	}
	bP = gV
	goto bM
bN:
	bR = bP
	goto f
bP:
	gZ = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	bQ = gZ
	goto bQ
bR:
	m.StepsLeft = b - 1
	g1 = Fn3097(m, aa, bQ)
	a = m.M
	b = m.StepsLeft
	dH = 1
	g2 = m.G1
	if g2 == dH {
		dJ = aa
		dK = bQ
		dL = dH
		goto m
	}
	dI = g1
	goto bS
bT:
	bR = dI
	goto f
U:
	bT = t - 1
	if bT != 0 {
		ab = t
		q = bT
		C = bS
		bZ = Z
		b0 = aB
		goto l
	}
	dN = 0
	dO = bT
	goto V
X:
	bY = 1
	m.StepsLeft = b - 1
	Fn6954(m, aE, bY, -1)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == bY {
		g = aE
		h = v
		i = bU
		j = bV
		k = bW
		l = bX
		n = bY
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	dP = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = dP
	w = dP
	e = base.B2i32(uint32(q) <= 1)
	goto ab
ac:
	if e != 0 {
		b1 = ab
		b2 = C
		goto n
	}
	dQ = 2
	if C == dQ {
		goto bU
	}
	dR = 1
bV:
	if uint32(dR) < uint32(q) {
		bF = ab
		dk = v
		dl = q
		dm = C
		dn = w
		goto bv
	}
	hk = base.B2i32(q != 2)
	if q != 2 {
		b1 = hk
		b2 = C
		goto n
	}
	dS = v + 4
	hl = *(*int32)(unsafe.Add(a, uint32(dS)))
	b1 = dS
	b2 = hl
n:
	b3 = b1
	x = b2
	goto ad
bU:
	dR = dQ
	goto bV
ae:
	b4 = 0
	hn = m.G1
	if hn == 2 {
		goto bW
	}
	u = w
	dT = b4
	dU = b4
bX:
	hv = m.G1
	if hv == 2 {
		goto bY
	}
	ac = b4
bZ:
	hC = m.G1
	if hC == 0 {
		goto b0
	}
	aF = dT
	J = dU
b1:
	hE = m.G1
	if hE == 0 {
		goto b2
	}
	ad = aF
b3:
	hH = m.G1
	if ad != 0 {
		goto b4
	}
	dW = 1
b5:
	if dW != 0 {
		goto b6
	}
	ae = ad
b7:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(ac == 1) != 0 {
		goto b8
	}
	b7 = u
b9:
	hP = m.G1
	if hP == 0 {
		goto ca
	}
	aG = b7
cb:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(ac == 2) != 0 {
		goto cc
	}
	d0 = aG
cd:
	hT = m.G1
	if hT == 0 {
		goto ce
	}
	d1 = d0
cf:
	aH = d1
	d2 = ae
cg:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(ac == 3) != 0 {
		goto ch
	}
	d3 = aH
ci:
	hY = m.G1
	if hY == 0 {
		goto cj
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	h8 = m.G1
	if h8 == 1 {
		g = b3
		h = v
		i = q
		j = x
		k = w
		l = e
		n = 2
		goto a
	}
	b9 = d4
	goto af
bW:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 12
	hr = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(hr)))
	hs = *(*int32)(unsafe.Add(a, uint32(b5)))
	ht = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	hu = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	u = hs
	dT = hu
	dU = ht
	goto bX
b:
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = aK
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 4
	h4 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = aI
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = J
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 12
	d4 = 0
	goto o
bY:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 4
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	ac = hB
	goto bZ
b0:
	hD = m.G0
	dV = hD - 16
	m.G0 = dV
	aF = base.B2i32(u == 0)
	J = dV
	goto b1
b2:
	if aF != 0 {
		goto p
	}
	if u&3 != 0 {
		goto p
	}
	hF = *(*int32)(unsafe.Add(a, uint32(u)))
	if hF&31 == 5 {
		aH = u
		d2 = aF
		goto cg
	}
p:
	hG = *(*int32)(unsafe.Add(a, _consts[55]))
	ad = hG
	goto b3
b4:
	dW = hH
	goto b5
b6:
	hI = m.G1
	dX = 0
	if base.B2i32(hI == dX)|base.B2i32(ac == dX) != 0 {
		goto ck
	}
	b6 = ad
cl:
	hL = m.G1
	if hL == 0 {
		goto cm
	}
cn:
	ae = b6
	goto b7
ck:
	m.StepsLeft = b - 1
	hJ = Fn6292(m, 16842056, 7)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		aI = u
		aJ = ad
		aK = 0
		goto b
	}
	b6 = hJ
	goto cl
cm:
	*(*int32)(unsafe.Add(a, _consts[55])) = b6
	goto cn
b8:
	dY = 0
	m.StepsLeft = b - 1
	hN = Fn7116(m, u, ae, dY, dY, u)
	a = m.M
	b = m.StepsLeft
	dZ = 1
	hO = m.G1
	if hO == dZ {
		aI = u
		aJ = ae
		aK = dZ
		goto b
	}
	b7 = hN
	goto b9
ca:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = b7
	aG = J + 12
	goto cb
cc:
	m.StepsLeft = b - 1
	hR = Fn5960(m, aG)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		aI = aG
		aJ = ae
		aK = 2
		goto b
	}
	d0 = hR
	goto cd
ce:
	hU = *(*int32)(unsafe.Add(a, uint32(J)+12))
	d1 = hU
	goto cf
ch:
	m.StepsLeft = b - 1
	hW = Fn2635(m, aH)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		aI = aH
		aJ = d2
		aK = 3
		goto b
	}
	d3 = hW
	goto ci
cj:
	m.G0 = J + 16
	d4 = d3
	goto o
ag:
	ca = c + 196
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ca
	*(*int32)(unsafe.Add(a, uint32(ca))) = b9
	ia = *(*int32)(unsafe.Add(a, uint32(c)+196))
	aL = ia
	cb = ca
	goto ah
ai:
	m.StepsLeft = b - 1
	ic = Fn5880(m, aL)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		g = aL
		h = cb
		i = q
		j = x
		k = w
		l = e
		n = 3
		goto a
	}
	af = ic
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = af
	d5 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d5
	f = d5
	goto al
am:
	ag = 0
	ih = m.G1
	if ih == 2 {
		goto co
	}
	aM = f
	aN = af
	cc = ag
	cd = ag
	ce = ag
	cf = ag
cp:
	is = m.G1
	if is == 2 {
		goto cq
	}
	cg = ag
cr:
	iz = m.G1
	d6 = 0
	if base.B2i32(iz == d6)|base.B2i32(cg == d6) != 0 {
		goto cs
	}
	aO = cd
ct:
	iC = m.G1
	iD = m.G1
	if iD != 0 {
		goto cu
	}
	d7 = aM + 8
	ch = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = 28
	d9 = ch - d8
	ea = *(*int32)(unsafe.Add(a, uint32(ch+4)))
	y = ch
	ah = ea
	aP = d9
	ci = d7
	eb = base.B2i32(uint32(ea+d8) < uint32(d9))
cv:
	if eb != 0 {
		goto cw
	}
	ec = 1
cx:
	if ec != 0 {
		goto cy
	}
cz:
	iH = m.G1
	if iH == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	iS = m.G1
	if iS == 1 {
		g = af
		h = f
		i = q
		j = x
		k = w
		l = e
		n = 4
		goto a
	}
	ck = em
	goto an
co:
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik - 24
	il = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(il)))
	im = *(*int32)(unsafe.Add(a, uint32(K)))
	in = *(*int32)(unsafe.Add(a, uint32(K)+8))
	io = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ip = *(*int32)(unsafe.Add(a, uint32(K)+16))
	iq = *(*int32)(unsafe.Add(a, uint32(K)+20))
	ir = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aM = im
	aN = ir
	cc = in
	cd = io
	ce = ip
	cf = iq
	goto cp
r:
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = el
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 4
	iO = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(L))) = eg
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = eh
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ei
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ej
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = ce
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = ek
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + 24
	em = 0
	goto q
cq:
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv - 4
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	cg = iy
	goto cr
cs:
	m.StepsLeft = b - 1
	iA = Fn4003(m, aN)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		eg = aM
		eh = aN
		ei = cc
		ej = cd
		ek = cf
		el = 0
		goto r
	}
	aO = iA
	goto ct
cu:
	y = aM
	ah = aN
	aP = cc
	ci = cf
	eb = ce
	goto cv
cw:
	ec = iC
	goto cx
cy:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(cg == 1) != 0 {
		goto cB
	}
cC:
	iG = m.G1
	if iG == 0 {
		goto cD
	}
	goto cz
cB:
	m.StepsLeft = b - 1
	Fn6952(m)
	a = m.M
	b = m.StepsLeft
	ed = 1
	iF = m.G1
	if iF == ed {
		eg = y
		eh = ah
		ei = aP
		ej = aO
		ek = ci
		el = ed
		goto r
	}
	goto cC
cD:
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	ee = 8
	gd = 0
	*(*int64)(unsafe.Add(a, uint32(y-ee))) = gd
	cj = 12
	iI = *(*int32)(unsafe.Add(a, uint32(y+cj)))
	ef = ah + ee
	*(*int32)(unsafe.Add(a, uint32(ef))) = 2040070179
	*(*int64)(unsafe.Add(a, uint32(ah))) = gd
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	*(*int32)(unsafe.Add(a, uint32(y-cj))) = ef
	*(*int32)(unsafe.Add(a, uint32(y-20))) = aO
	*(*int32)(unsafe.Add(a, uint32(y-24))) = ah + cj
	*(*int32)(unsafe.Add(a, uint32(ci))) = aP
	*(*int32)(unsafe.Add(a, uint32(y-16))) = iI
	em = aO
	goto q
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = ck
	aQ = c + 188
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4019(m, aQ, x)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		g = aQ
		h = f
		i = q
		j = x
		k = w
		l = e
		n = 5
		goto a
	}
	goto ar
as:
	aR = aQ
	goto at
au:
	N = 0
	iY = m.G1
	if iY == 2 {
		goto cE
	}
	P = aR
	cl = N
	en = N
	eo = N
	aS = N
	aT = N
cF:
	i9 = m.G1
	if i9 == 2 {
		goto cG
	}
	aU = N
cH:
	jg = m.G1
	if jg == 0 {
		goto cI
	}
	aV = en
	ai = eo
cJ:
	ji = m.G1
	er = 0
	if base.B2i32(ji == er)|base.B2i32(aU == er) != 0 {
		goto cK
	}
	aW = cl
cL:
	jl = m.G1
	if jl == 0 {
		goto cM
	}
	aj = P
cN:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(aU == 1) != 0 {
		goto cO
	}
	aX = aW
cP:
	jp = m.G1
	if jp == 0 {
		goto cQ
	}
	cm = aS
	cn = aT
cR:
	jq = m.G1
	if jq == 0 {
		goto cS
	}
cT:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(aU == 2) != 0 {
		goto cU
	}
cV:
	jt = m.G1
	if jt == 0 {
		goto cW
	}
cX:
	ju = m.G1
	if ju != 0 {
		goto cY
	}
	eu = 1
cZ:
	ev = eu
c0:
	jv = m.G1
	if jv == 0 {
		goto c1
	}
s:
	jw = m.G1
	if jw == 0 {
		goto c2
	}
t:
	jH = m.G1
	if jH == 1 {
		g = aR
		h = f
		i = q
		j = x
		k = w
		l = e
		n = 6
		goto a
	}
	goto av
cE:
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 - 24
	i2 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(i2)))
	i3 = *(*int32)(unsafe.Add(a, uint32(O)))
	i4 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	i6 = *(*int32)(unsafe.Add(a, uint32(O)+16))
	i7 = *(*int32)(unsafe.Add(a, uint32(O)+20))
	i8 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = i3
	cl = i8
	en = i4
	eo = i5
	aS = i6
	aT = i7
	goto cF
g:
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = cs
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC + 4
	jD = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = co
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = cq
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = cr
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + 24
	goto t
cG:
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc - 4
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	aU = jf
	goto cH
cI:
	jh = m.G0
	ep = jh - 16
	m.G0 = ep
	eq = 0
	base.MemoryFill(m, P, eq, int32(160))
	aV = eq
	ai = ep
	goto cJ
cK:
	m.StepsLeft = b - 1
	jj = Fn7534(m)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		co = P
		cp = cl
		cq = aS
		cr = aT
		cs = 0
		goto g
	}
	aW = jj
	goto cL
cM:
	*(*int32)(unsafe.Add(a, uint32(P))) = aW
	aj = P + 8
	goto cN
cO:
	m.StepsLeft = b - 1
	jn = Fn7650(m)
	a = m.M
	b = m.StepsLeft
	es = 1
	jo = m.G1
	if jo == es {
		co = aj
		cp = aW
		cq = aS
		cr = aT
		cs = es
		goto g
	}
	aX = jn
	goto cP
cQ:
	*(*int32)(unsafe.Add(a, uint32(aj))) = aX
	m.StepsLeft = b - 1
	et = Fn4007(m)
	a = m.M
	b = m.StepsLeft
	cm = et + 1
	cn = et
	goto cR
cS:
	switch cm {
	case 0:
		goto s
	case 1:
		ev = aV
		goto c0
	case 2:
		goto cX
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cn
	goto cT
cU:
	m.StepsLeft = b - 1
	Fn2365(m, 16882950, ai)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		co = aj
		cp = aX
		cq = cm
		cr = cn
		cs = 2
		goto g
	}
	goto cV
cW:
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	eu = aV
	goto cZ
c1:
	m.StepsLeft = b - 1
	Fn7657(m, aX, ev)
	a = m.M
	b = m.StepsLeft
	goto s
c2:
	jx = *(*int32)(unsafe.Add(a, uint32(aj)))
	m.StepsLeft = b - 1
	Fn7656(m, jx, 1)
	a = m.M
	b = m.StepsLeft
	m.G0 = ai + 16
	goto t
aw:
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(c)+188)))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = int32(uint32(ct)>>9) & 1
	ew = base.I32_extend16_s(ct<<8) >> 14
	R = ct
	aY = 0
	D = ew & 65535
	aZ = ew
	goto ax
ay:
	switch D {
	case 0:
		cv = aY
		goto aG
	case 1:
		ey = aY
		goto aD
	default:
	}
	ex = base.B2i32(D == 65535)
	if D == 65535 {
		eD = ex
		eE = D
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	cu = ex
	goto az
aA:
	m.StepsLeft = b - 1
	Fn2365(m, 16883084, c)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		g = R
		h = f
		i = cu
		j = D
		k = aZ
		l = e
		n = 7
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	ez = ey
	goto aF
aH:
	eA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if cv != 0 {
		goto c3
	}
	eB = -1
c4:
	*(*uint8)(unsafe.Add(a, uint32(eA+45))) = uint8(eB)
	eC = eA
	goto aI
c3:
	eB = 1
	goto c4
aK:
	jQ = *(*int32)(unsafe.Add(a, uint32(c)+196))
	jR = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if jR != 0 {
		goto c5
	}
	eF = 0
c6:
	a0 = c + 24
	a1 = jQ
	S = eF
	goto aL
c5:
	eF = c + 20
	goto c6
aM:
	cw = 0
	jT = m.G1
	if jT == 2 {
		goto c7
	}
	a2 = a0
	a3 = a1
	cx = S
	cy = cw
	cz = cw
c8:
	j3 = m.G1
	if j3 == 2 {
		goto c9
	}
	cA = cw
da:
	ka = m.G1
	eG = 0
	if base.B2i32(ka == eG)|base.B2i32(cA == eG) != 0 {
		goto db
	}
	al = cy
dc:
	kd = m.G1
	ke = m.G1
	if ke != 0 {
		goto dd
	}
	eI = base.B2i32(al != 2)
de:
	if eI != 0 {
		goto df
	}
	eJ = 1
dg:
	if eJ != 0 {
		goto dh
	}
	eM = al
di:
	ki = m.G1
	if ki == 0 {
		goto dj
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ks = m.G1
	if ks == 1 {
		g = R
		h = f
		i = a0
		j = a1
		k = S
		l = e
		n = 8
		goto a
	}
	a4 = eP
	goto aN
c7:
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW - 20
	jX = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(jX)))
	jY = *(*int32)(unsafe.Add(a, uint32(ak)))
	jZ = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	j0 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	j1 = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	j2 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	a2 = jY
	a3 = j2
	cx = jZ
	cy = j0
	cz = j1
	goto c8
v:
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = eO
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + 4
	ko = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(am))) = a2
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = cx
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = eN
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = cz
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr + 20
	eP = 0
	goto u
c9:
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 - 4
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	cA = j9
	goto da
db:
	eH = 0
	m.StepsLeft = b - 1
	kb = Fn3840(m, a2, a3, eH)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		eN = cy
		eO = eH
		goto v
	}
	al = kb
	goto dc
dd:
	eI = cz
	goto de
df:
	eJ = kd
	goto dg
dh:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(cA == 1) != 0 {
		goto dk
	}
	eL = al
dl:
	eM = eL
	goto di
dk:
	m.StepsLeft = b - 1
	kg = Fn3843(m, a2, a3, cx)
	a = m.M
	b = m.StepsLeft
	eK = 1
	kh = m.G1
	if kh == eK {
		eN = al
		eO = eK
		goto v
	}
	eL = kg
	goto dl
dj:
	eP = eM
	goto u
aO:
	an = a1
	goto aP
aQ:
	if an != 0 {
		fB = R
		W = a4
		av = an
		aw = S
		goto bj
	}
	a5 = base.B2i32(R&512 == 0)
	E = c + 56
	goto aR
aS:
	if a5 != 0 {
		aq = a5
		ar = an
		T = S
		goto e
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+196))
	kw = *(*int32)(unsafe.Add(a, uint32(c)+96))
	kx = *(*int32)(unsafe.Add(a, uint32(kw+380)))
	ky = *(*int32)(unsafe.Add(a, _consts[38]))
	a6 = *(*int32)(unsafe.Add(a, uint32(ky+560)))
	a7 = kx - 1
	if a7 < 0 {
		aq = a6
		ar = a7
		T = cB
		goto e
	}
	if a6&-3 == 0 {
		aq = a6
		ar = a7
		T = cB
		goto e
	}
	kz = *(*int32)(unsafe.Add(a, _consts[38]))
	kA = *(*int32)(unsafe.Add(a, uint32(kz+572)))
	if kA&8 != 0 {
		goto dm
	}
	eQ = a7
dn:
	ao = a6
	a8 = eQ
	ap = cB
	goto aT
dm:
	eQ = 0
	goto dn
aU:
	m.StepsLeft = b - 1
	kC = Fn6546(m, a8)
	a = m.M
	b = m.StepsLeft
	kD = m.G1
	if kD == 1 {
		g = ao
		h = f
		i = E
		j = a8
		k = ap
		l = e
		n = 9
		goto a
	}
	a9 = kC
	goto aV
aW:
	m.StepsLeft = b - 1
	kF = Fn3127(m, ao, ap, a9)
	a = m.M
	b = m.StepsLeft
	kG = m.G1
	if kG == 1 {
		g = ao
		h = f
		i = E
		j = a9
		k = ap
		l = e
		n = 10
		goto a
	}
	eR = kF
	goto aX
aY:
	eS = 0
	kI = m.G1
	if kI == 2 {
		goto do
	}
	ba = 16913848
	F = 6
	eT = eS
dp:
	kQ = m.G1
	if kQ == 2 {
		goto dq
	}
	bb = eS
dr:
	kX = m.G1
	if kX == 0 {
		goto ds
	}
	r = eT
dt:
	kZ = m.G1
	if kZ == 0 {
		goto du
	}
	cE = ba
dv:
	k0 = m.G1
	eV = 0
	if base.B2i32(k0 == eV)|base.B2i32(bb == eV) != 0 {
		goto dw
	}
dx:
	k2 = m.G1
	if k2 == 0 {
		goto dy
	}
	bc = cE
w:
	k3 = m.G1
	if k3 == 0 {
		goto dz
	}
	bd = bc
dA:
	k6 = m.G1
	if base.B2i32(k6 == 0)|base.B2i32(bb == 1) != 0 {
		goto dB
	}
	cF = bd
dC:
	k9 = m.G1
	if k9 == 0 {
		goto dD
	}
	be = cF
	cG = F
dE:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(bb == 2) != 0 {
		goto dF
	}
	eX = be
dG:
	ld = m.G1
	if ld == 0 {
		goto dH
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ln = m.G1
	if ln == 1 {
		g = aq
		h = f
		i = E
		j = ar
		k = T
		l = e
		n = 11
		goto a
	}
	bf = eY
	goto aZ
do:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 12
	kM = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(kM)))
	kN = *(*int32)(unsafe.Add(a, uint32(cC)))
	kO = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	kP = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	ba = kN
	F = kP
	eT = kO
	goto dp
h:
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = cJ
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 4
	lj = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cH
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = r
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm + 12
	eY = 0
	goto x
dq:
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT - 4
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	bb = kW
	goto dr
ds:
	kY = m.G0
	cD = kY - 32
	m.G0 = cD
	*(*int32)(unsafe.Add(a, uint32(cD)+12)) = 1610612736
	r = cD
	goto dt
du:
	if ba != 0 {
		bc = ba
		goto w
	}
	eU = 16976656
	if F == 0 {
		bc = eU
		goto w
	}
	cE = eU
	goto dv
dw:
	m.StepsLeft = b - 1
	Fn2369(m, 16886476, 755, 16810795, 16922430)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == 1 {
		cH = cE
		cI = F
		cJ = 0
		goto h
	}
	goto dx
dy:
	base.Wasm_trap_unreachable()
	for {
	}
dz:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = bc
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = F
	k4 = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = k4
	k5 = 0
	*(*uint16)(unsafe.Add(a, uint32(r)+30)) = uint16(k5)
	bd = r + 4
	goto dA
dB:
	m.StepsLeft = b - 1
	k7 = Fn5883(m, bd)
	a = m.M
	b = m.StepsLeft
	eW = 1
	k8 = m.G1
	if k8 == eW {
		cH = bd
		cI = F
		cJ = eW
		goto h
	}
	cF = k7
	goto dC
dD:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = cF
	be = r + 4
	cG = r + 30
	goto dE
dF:
	m.StepsLeft = b - 1
	lb = Fn5867(m, 18654384, be, cG)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		cH = be
		cI = cG
		cJ = 2
		goto h
	}
	eX = lb
	goto dG
dH:
	m.G0 = r + 32
	eY = eX
	goto x
a0:
	lp = *(*int32)(unsafe.Add(a, uint32(c)+196))
	U = lp
	goto a1
a2:
	eZ = 0
	e0 = 2
	lr = m.G1
	if lr == e0 {
		goto dI
	}
	bh = U
	bi = 1
	bj = e0
	cL = eZ
dJ:
	lA = m.G1
	if lA == 2 {
		goto dK
	}
	cM = eZ
dL:
	lH = m.G1
	e1 = 0
	if base.B2i32(lH == e1)|base.B2i32(cM == e1) != 0 {
		goto dM
	}
	cN = cL
dN:
	if bi != 0 {
		goto dO
	}
	e2 = 1
dP:
	lK = m.G1
	if lK != 0 {
		goto dQ
	}
	cO = e2
dR:
	lL = m.G1
	if base.B2i32(lL == 0)|base.B2i32(cM == 1) != 0 {
		goto dS
	}
	e4 = bj
dT:
	lO = m.G1
	if lO == 0 {
		goto dU
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	lY = m.G1
	if lY == 1 {
		g = bf
		h = f
		i = E
		j = U
		k = T
		l = e
		n = 12
		goto a
	}
	z = e8
	goto a3
dI:
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu - 16
	lv = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(lv)))
	lw = *(*int32)(unsafe.Add(a, uint32(bg)))
	lx = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	ly = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	lz = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	bh = lz
	bi = lx
	bj = lw
	cL = ly
	goto dJ
z:
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = e7
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT + 4
	lU = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bj
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = e5
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = e6
	lV = m.G2
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = lX + 16
	e8 = 0
	goto y
dK:
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD - 4
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	cM = lG
	goto dL
dM:
	m.StepsLeft = b - 1
	lI = Fn1921(m, bh)
	a = m.M
	b = m.StepsLeft
	lJ = m.G1
	if lJ == 1 {
		e5 = bi
		e6 = cL
		e7 = 0
		goto z
	}
	cN = lI
	goto dN
dO:
	e2 = 2
	goto dP
dQ:
	cO = bi
	goto dR
dS:
	m.StepsLeft = b - 1
	lM = Fn2659(m, bj, bh, cN, cO)
	a = m.M
	b = m.StepsLeft
	e3 = 1
	lN = m.G1
	if lN == e3 {
		e5 = cO
		e6 = cN
		e7 = e3
		goto z
	}
	e4 = lM
	goto dT
dU:
	e8 = e4
	goto y
a4:
	*(*int64)(unsafe.Add(a, uint32(c)+228)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+220)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = bf
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = c + 188
	bl = c + 200
	bm = c + 16
	goto a5
a6:
	m.StepsLeft = b - 1
	l4 = Fn2500(m, 2477, bl, bm)
	a = m.M
	b = m.StepsLeft
	l5 = m.G1
	if l5 == 1 {
		g = bl
		h = f
		i = bm
		j = U
		k = z
		l = e
		n = 13
		goto a
	}
	e9 = l4
	goto a7
a8:
	l7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l8 = *(*int32)(unsafe.Add(a, uint32(c)+200))
	as = l8
	G = l7
	bn = c + 24
	goto a9
ba:
	cP = 0
	ma = m.G1
	if ma == 2 {
		goto dV
	}
	o = bn
	fa = cP
	fb = cP
dW:
	mi = m.G1
	if mi == 2 {
		goto dX
	}
	cR = cP
dY:
	mp = m.G1
	if mp == 0 {
		goto dZ
	}
	bo = fa
	bp = fb
d0:
	my = m.G1
	if my == 0 {
		goto d1
	}
	bq = bp
d2:
	mA = m.G1
	ff = 0
	if base.B2i32(mA == ff)|base.B2i32(cR == ff) != 0 {
		goto d3
	}
d4:
	fg = bq
d5:
	mC = m.G1
	if mC == 0 {
		goto d6
	}
	cS = bo
	cT = fg
d7:
	mD = m.G1
	if mD == 0 {
		goto d8
	}
	cU = o
d9:
	mF = m.G1
	if base.B2i32(mF == 0)|base.B2i32(cR == 1) != 0 {
		goto ea
	}
i:
	mQ = m.G1
	if mQ == 1 {
		g = as
		h = f
		i = G
		j = bn
		k = z
		l = e
		n = 14
		goto a
	}
	goto bb
dV:
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md - 12
	me = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(me)))
	mf = *(*int32)(unsafe.Add(a, uint32(cQ)))
	mg = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	mh = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	o = mf
	fa = mh
	fb = mg
	goto dW
A:
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = fm
	mJ = m.G2
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = mL + 4
	mM = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = fj
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = fl
	*(*int32)(unsafe.Add(a, uint32(cV)+8)) = fk
	mN = m.G2
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = mP + 12
	goto i
dX:
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml - 4
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	cR = mo
	goto dY
dZ:
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(o+152))))
	if mq != 1 {
		goto B
	}
	mr = *(*int32)(unsafe.Add(a, uint32(o+116)))
	ms = *(*int32)(unsafe.Add(a, uint32(o+72)))
	m.StepsLeft = b - 1
	mt = Fn7691(m, ms)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, mr)
	a = m.M
	b = m.StepsLeft
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(o+128))))
	if mu != 1 {
		goto B
	}
	mv = *(*int32)(unsafe.Add(a, uint32(o+120)))
	m.StepsLeft = b - 1
	Fn2893(m, mv)
	a = m.M
	b = m.StepsLeft
B:
	fc = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if fc != 0 {
		goto eb
	}
ec:
	mw = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn7536(m, mw)
	a = m.M
	b = m.StepsLeft
	fd = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if fd != 0 {
		goto ed
	}
ee:
	mx = *(*int32)(unsafe.Add(a, uint32(o+8)))
	m.StepsLeft = b - 1
	Fn7651(m, mx)
	a = m.M
	b = m.StepsLeft
	fe = *(*int32)(unsafe.Add(a, uint32(o+28)))
	bo = fe
	bp = base.B2i32(fe == 0)
	goto d0
eb:
	m.StepsLeft = b - 1
	Fn7720(m, fc)
	a = m.M
	b = m.StepsLeft
	goto ec
ed:
	m.StepsLeft = b - 1
	Fn7930(m, fd)
	a = m.M
	b = m.StepsLeft
	goto ee
d1:
	if bp != 0 {
		fg = bp
		goto d5
	}
	mz = *(*int32)(unsafe.Add(a, uint32(o+24)))
	bq = mz
	goto d2
d3:
	m.StepsLeft = b - 1
	Fn5932(m, bq, bo)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == 1 {
		fj = o
		fk = bo
		fl = bq
		fm = 0
		goto A
	}
	goto d4
d6:
	fh = *(*int32)(unsafe.Add(a, uint32(o+20)))
	cS = fh
	cT = base.B2i32(fh == 0)
	goto d7
d8:
	if cT != 0 {
		goto i
	}
	mE = *(*int32)(unsafe.Add(a, uint32(o+16)))
	cU = mE
	goto d9
ea:
	m.StepsLeft = b - 1
	Fn5932(m, cU, cS)
	a = m.M
	b = m.StepsLeft
	fi = 1
	mG = m.G1
	if mG == fi {
		fj = cU
		fk = cS
		fl = cT
		fm = fi
		goto A
	}
	goto i
bc:
	cW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cW != 0 {
		f0 = as
		f1 = f
		f2 = G
		do = cW
		f3 = z
		goto bz
	}
	if G != 0 {
		goto ef
	}
	fn = as
eg:
	br = fn
	bs = cW
	goto bd
ef:
	fn = 0
	goto eg
be:
	cX = 0
	mT = m.G1
	if mT == 2 {
		goto eh
	}
	A = br
	fo = cX
	cZ = cX
ei:
	m1 = m.G1
	if m1 == 2 {
		goto ej
	}
	at = cX
ek:
	m8 = m.G1
	if m8 == 0 {
		goto el
	}
	bt = fo
em:
	na = m.G1
	fp = 0
	if base.B2i32(na == fp)|base.B2i32(at == fp) != 0 {
		goto en
	}
	s = bt
eo:
	nd = m.G1
	if nd == 0 {
		goto ep
	}
	au = cZ
eq:
	ng = m.G1
	if ng == 0 {
		goto er
	}
es:
	nh = m.G1
	if base.B2i32(nh == 0)|base.B2i32(at == 1) != 0 {
		goto et
	}
j:
	nj = m.G1
	if nj != 0 {
		goto eu
	}
	bu = base.B2i32(s == 0)
ev:
	nk = m.G1
	if nk == 0 {
		goto ew
	}
ex:
	nm = m.G1
	if base.B2i32(nm == 0)|base.B2i32(at == 2) != 0 {
		goto ey
	}
c:
	no = m.G1
	if base.B2i32(no == 0)|base.B2i32(at == 3) != 0 {
		goto ez
	}
eA:
	nr = m.G1
	if nr == 0 {
		goto eB
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	nB = m.G1
	if nB == 1 {
		g = br
		h = f
		i = G
		j = bs
		k = z
		l = e
		n = 15
		goto a
	}
	bz = ft
	goto bf
eh:
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW - 12
	mX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(mX)))
	mY = *(*int32)(unsafe.Add(a, uint32(cY)))
	mZ = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	m0 = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	A = mY
	fo = m0
	cZ = mZ
	goto ei
d:
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = by
	nu = m.G2
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nu))) = nw + 4
	nx = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = bv
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(c0)+8)) = bx
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA + 12
	ft = 0
	goto C
ej:
	m2 = m.G2
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = m4 - 4
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	at = m7
	goto ek
el:
	m9 = *(*int32)(unsafe.Add(a, _consts[57]))
	bt = m9
	goto em
en:
	m.StepsLeft = b - 1
	nb = Fn2825(m, bt, 4, 17898740)
	a = m.M
	b = m.StepsLeft
	nc = m.G1
	if nc == 1 {
		bv = A
		bw = bt
		bx = cZ
		by = 0
		goto d
	}
	s = nb
	goto eo
ep:
	fq = s + 20
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(s+16))))
	if ne&1 != 0 {
		goto eC
	}
	nf = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = nf
eD:
	*(*int32)(unsafe.Add(a, uint32(fr))) = A
	au = base.B2i32(A == 0)
	goto eq
eC:
	fr = fq
	goto eD
er:
	if au != 0 {
		goto j
	}
	if A&3 != 0 {
		goto j
	}
	goto es
et:
	m.StepsLeft = b - 1
	Fn2819(m, s, A)
	a = m.M
	b = m.StepsLeft
	fs = 1
	ni = m.G1
	if ni == fs {
		bv = A
		bw = s
		bx = au
		by = fs
		goto d
	}
	goto j
eu:
	bu = A
	goto ev
ew:
	if bu != 0 {
		goto c
	}
	if s&3 != 0 {
		goto c
	}
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if nl&8 != 0 {
		goto c
	}
	goto ex
ey:
	m.StepsLeft = b - 1
	Fn6784(m, s)
	a = m.M
	b = m.StepsLeft
	nn = m.G1
	if nn == 1 {
		bv = bu
		bw = s
		bx = au
		by = 2
		goto d
	}
	goto c
ez:
	m.StepsLeft = b - 1
	np = Fn4985(m, s)
	a = m.M
	b = m.StepsLeft
	nq = m.G1
	if nq == 1 {
		bv = bu
		bw = s
		bx = au
		by = 3
		goto d
	}
	goto eA
eB:
	ft = s
	goto C
bg:
	bA = 0
	nD = m.G1
	if nD == 2 {
		goto eE
	}
	V = f
	fu = bA
	fv = bA
eF:
	nL = m.G1
	if nL == 2 {
		goto eG
	}
	fw = bA
eH:
	nS = m.G1
	if nS == 0 {
		goto eI
	}
	c2 = fu
	c3 = fv
	fy = bA
eJ:
	nW = m.G1
	if nW == 0 {
		goto eK
	}
	c4 = V
eL:
	nY = m.G1
	fz = 0
	if base.B2i32(nY == fz)|base.B2i32(fw == fz) != 0 {
		goto eM
	}
D:
	n1 = m.G1
	if n1 == 0 {
		goto eN
	}
E:
	ob = m.G1
	if ob == 1 {
		g = bz
		h = f
		i = G
		j = bs
		k = z
		l = e
		n = 16
		goto a
	}
	goto bh
eE:
	nE = m.G2
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nE))) = nG - 12
	nH = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(nH)))
	nI = *(*int32)(unsafe.Add(a, uint32(c1)))
	nJ = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	nK = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	V = nI
	fu = nK
	fv = nJ
	goto eF
eO:
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = fA
	n4 = m.G2
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = n6 + 4
	n7 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c4
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = c3
	*(*int32)(unsafe.Add(a, uint32(c5)+8)) = c2
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa + 12
	goto E
eG:
	nM = m.G2
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = nO - 4
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	fw = nR
	goto eH
eI:
	nT = *(*int32)(unsafe.Add(a, uint32(V+16)))
	nU = *(*int32)(unsafe.Add(a, uint32(V+20)))
	fx = V + 8
	nV = *(*int32)(unsafe.Add(a, uint32(fx)))
	c2 = nV
	c3 = fx
	fy = base.B2i32(nT&(nU^-1) == 0)
	goto eJ
eK:
	if fy != 0 {
		goto D
	}
	nX = *(*int32)(unsafe.Add(a, uint32(V+28)))
	c4 = nX
	goto eL
eM:
	fA = 0
	m.StepsLeft = b - 1
	nZ = Fn6366(m, c4, fA)
	a = m.M
	b = m.StepsLeft
	n0 = m.G1
	if n0 == 1 {
		goto eO
	}
	goto D
eN:
	*(*int32)(unsafe.Add(a, uint32(c3))) = c2 + 28
	goto E
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = c + 184
	m.G0 = c + 240
	m.StepsLeft = b
	return bz
bk:
	ax = fB
	goto bl
bm:
	c6 = 0
	of = m.G1
	if of == 2 {
		goto eP
	}
	p = ax
	fC = c6
	fD = c6
eQ:
	on = m.G1
	if on == 2 {
		goto eR
	}
	c8 = c6
eS:
	ou = m.G1
	if ou == 0 {
		goto eT
	}
	bB = fC
	bC = fD
eU:
	oD = m.G1
	if oD == 0 {
		goto eV
	}
	bD = bC
eW:
	oF = m.G1
	fH = 0
	if base.B2i32(oF == fH)|base.B2i32(c8 == fH) != 0 {
		goto eX
	}
eY:
	fI = bD
eZ:
	oH = m.G1
	if oH == 0 {
		goto e0
	}
	c9 = bB
	da = fI
e1:
	oI = m.G1
	if oI == 0 {
		goto e2
	}
	db = p
e3:
	oK = m.G1
	if base.B2i32(oK == 0)|base.B2i32(c8 == 1) != 0 {
		goto e4
	}
k:
	oV = m.G1
	if oV == 1 {
		g = ax
		h = f
		i = W
		j = av
		k = aw
		l = e
		n = 17
		goto a
	}
	goto bn
eP:
	og = m.G2
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(og))) = oi - 12
	oj = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(oj)))
	ok = *(*int32)(unsafe.Add(a, uint32(c7)))
	ol = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	om = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	p = ok
	fC = om
	fD = ol
	goto eQ
F:
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oN))) = fO
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ + 4
	oR = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = fL
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = fN
	*(*int32)(unsafe.Add(a, uint32(dc)+8)) = fM
	oS = m.G2
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = oU + 12
	goto k
eR:
	oo = m.G2
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = oq - 4
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	c8 = ot
	goto eS
eT:
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(p+152))))
	if ov != 1 {
		goto G
	}
	ow = *(*int32)(unsafe.Add(a, uint32(p+116)))
	ox = *(*int32)(unsafe.Add(a, uint32(p+72)))
	m.StepsLeft = b - 1
	oy = Fn7691(m, ox)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, ow)
	a = m.M
	b = m.StepsLeft
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(p+128))))
	if oz != 1 {
		goto G
	}
	oA = *(*int32)(unsafe.Add(a, uint32(p+120)))
	m.StepsLeft = b - 1
	Fn2893(m, oA)
	a = m.M
	b = m.StepsLeft
G:
	fE = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if fE != 0 {
		goto e5
	}
e6:
	oB = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn7536(m, oB)
	a = m.M
	b = m.StepsLeft
	fF = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if fF != 0 {
		goto e7
	}
e8:
	oC = *(*int32)(unsafe.Add(a, uint32(p+8)))
	m.StepsLeft = b - 1
	Fn7651(m, oC)
	a = m.M
	b = m.StepsLeft
	fG = *(*int32)(unsafe.Add(a, uint32(p+28)))
	bB = fG
	bC = base.B2i32(fG == 0)
	goto eU
e5:
	m.StepsLeft = b - 1
	Fn7720(m, fE)
	a = m.M
	b = m.StepsLeft
	goto e6
e7:
	m.StepsLeft = b - 1
	Fn7930(m, fF)
	a = m.M
	b = m.StepsLeft
	goto e8
eV:
	if bC != 0 {
		fI = bC
		goto eZ
	}
	oE = *(*int32)(unsafe.Add(a, uint32(p+24)))
	bD = oE
	goto eW
eX:
	m.StepsLeft = b - 1
	Fn5932(m, bD, bB)
	a = m.M
	b = m.StepsLeft
	oG = m.G1
	if oG == 1 {
		fL = p
		fM = bB
		fN = bD
		fO = 0
		goto F
	}
	goto eY
e0:
	fJ = *(*int32)(unsafe.Add(a, uint32(p+20)))
	c9 = fJ
	da = base.B2i32(fJ == 0)
	goto e1
e2:
	if da != 0 {
		goto k
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(p+16)))
	db = oJ
	goto e3
e4:
	m.StepsLeft = b - 1
	Fn5932(m, db, c9)
	a = m.M
	b = m.StepsLeft
	fK = 1
	oL = m.G1
	if oL == fK {
		fL = db
		fM = c9
		fN = da
		fO = fK
		goto F
	}
	goto k
bo:
	bE = 0
	oX = m.G1
	if oX == 2 {
		goto e9
	}
	X = f
	fP = bE
	fQ = bE
fa:
	o5 = m.G1
	if o5 == 2 {
		goto fb
	}
	fR = bE
fc:
	pc = m.G1
	if pc == 0 {
		goto fd
	}
	de = fP
	df = fQ
	fT = bE
fe:
	pg = m.G1
	if pg == 0 {
		goto ff
	}
	dg = X
fg:
	pi = m.G1
	fU = 0
	if base.B2i32(pi == fU)|base.B2i32(fR == fU) != 0 {
		goto fh
	}
H:
	pl = m.G1
	if pl == 0 {
		goto fi
	}
I:
	pv = m.G1
	if pv == 1 {
		g = ax
		h = f
		i = W
		j = av
		k = aw
		l = e
		n = 18
		goto a
	}
	goto bp
e9:
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 - 12
	o1 = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(o1)))
	o2 = *(*int32)(unsafe.Add(a, uint32(dd)))
	o3 = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	o4 = *(*int32)(unsafe.Add(a, uint32(dd)+8))
	X = o2
	fP = o4
	fQ = o3
	goto fa
fj:
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = fV
	po = m.G2
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(po))) = pq + 4
	pr = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dg
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = df
	*(*int32)(unsafe.Add(a, uint32(dh)+8)) = de
	ps = m.G2
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(ps))) = pu + 12
	goto I
fb:
	o6 = m.G2
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = o8 - 4
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	fR = pb
	goto fc
fd:
	pd = *(*int32)(unsafe.Add(a, uint32(X+16)))
	pe = *(*int32)(unsafe.Add(a, uint32(X+20)))
	fS = X + 8
	pf = *(*int32)(unsafe.Add(a, uint32(fS)))
	de = pf
	df = fS
	fT = base.B2i32(pd&(pe^-1) == 0)
	goto fe
ff:
	if fT != 0 {
		goto H
	}
	ph = *(*int32)(unsafe.Add(a, uint32(X+28)))
	dg = ph
	goto fg
fh:
	fV = 0
	m.StepsLeft = b - 1
	pj = Fn6366(m, dg, fV)
	a = m.M
	b = m.StepsLeft
	pk = m.G1
	if pk == 1 {
		goto fj
	}
	goto H
fi:
	*(*int32)(unsafe.Add(a, uint32(df))) = de + 28
	goto I
bq:
	fW = c + 184
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = fW
	px = *(*int32)(unsafe.Add(a, uint32(fW)))
	di = px
	goto br
bs:
	pz = m.G1
	if pz == 2 {
		goto fk
	}
	dj = W
fl:
	pG = m.G1
	pH = m.G1
	if pH == 2 {
		goto fm
	}
	fX = 0
fn:
	if base.B2i32(pG == 0)|base.B2i32(fX == 0) != 0 {
		goto fo
	}
fp:
	pP = m.G1
	if pP == 0 {
		goto fq
	}
fr:
	p0 = m.G1
	if p0 == 1 {
		g = di
		h = f
		i = W
		j = av
		k = aw
		l = e
		n = 19
		goto a
	}
	goto bt
fk:
	pA = m.G2
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = pC - 4
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	dj = pF
	goto fl
fs:
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pR))) = 0
	pS = m.G2
	pT = m.G2
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	fY = 4
	*(*int32)(unsafe.Add(a, uint32(pS))) = pU + fY
	pV = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = dj
	pX = m.G2
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = pZ + fY
	goto fr
fm:
	pI = m.G2
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = pK - 4
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	fX = pN
	goto fn
fo:
	m.StepsLeft = b - 1
	Fn2486(m, dj, 6, 10)
	a = m.M
	b = m.StepsLeft
	pO = m.G1
	if pO == 1 {
		goto fs
	}
	goto fp
fq:
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	fZ = 1
	m.StepsLeft = b - 1
	Fn6954(m, bF, fZ, 2)
	a = m.M
	b = m.StepsLeft
	p3 = m.G1
	if p3 == fZ {
		g = bF
		h = dk
		i = dl
		j = dm
		k = dn
		l = e
		n = 20
		goto a
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	dp = 0
	p6 = m.G1
	if p6 == 2 {
		goto ft
	}
	ay = do
	f5 = dp
fu:
	qd = m.G1
	if qd == 2 {
		goto fv
	}
	dq = dp
fw:
	qk = m.G1
	if qk == 0 {
		goto fx
	}
	az = f5
	f7 = dp
fy:
	qm = m.G1
	if qm == 0 {
		goto fz
	}
fA:
	qn = m.G1
	f8 = 0
	if base.B2i32(qn == f8)|base.B2i32(dq == f8) != 0 {
		goto fB
	}
fC:
	qp = m.G1
	if qp == 0 {
		goto fD
	}
fE:
	qq = m.G1
	if qq == 0 {
		goto fF
	}
	dr = az
fG:
	qs = m.G1
	if base.B2i32(qs == 0)|base.B2i32(dq == 1) != 0 {
		goto fH
	}
fI:
	qu = m.G1
	if qu == 0 {
		goto fJ
	}
fK:
	qE = m.G1
	if qE == 1 {
		g = f0
		h = f1
		i = f2
		j = do
		k = f3
		l = e
		n = 21
		goto a
	}
	goto bB
ft:
	p7 = m.G2
	p8 = m.G2
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	*(*int32)(unsafe.Add(a, uint32(p7))) = p9 - 8
	qa = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(qa)))
	qb = *(*int32)(unsafe.Add(a, uint32(f4)))
	qc = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	ay = qb
	f5 = qc
	goto fu
J:
	qv = m.G2
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qw))) = gb
	qx = m.G2
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = qz + 4
	qA = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ay
	*(*int32)(unsafe.Add(a, uint32(gc)+4)) = ga
	qB = m.G2
	qC = m.G2
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	*(*int32)(unsafe.Add(a, uint32(qB))) = qD + 8
	goto fK
fv:
	qe = m.G2
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(qe))) = qg - 4
	qh = m.G2
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	dq = qj
	goto fw
fx:
	ql = m.G0
	f6 = ql - 16
	m.G0 = f6
	az = f6
	f7 = base.B2i32(4294967287 < uint32(ay-9))
	goto fy
fz:
	if f7 != 0 {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ay
	goto fA
fB:
	m.StepsLeft = b - 1
	Fn2365(m, 16883477, az)
	a = m.M
	b = m.StepsLeft
	qo = m.G1
	if qo == 1 {
		ga = az
		gb = 0
		goto J
	}
	goto fC
fD:
	base.Wasm_trap_unreachable()
	for {
	}
fF:
	m.StepsLeft = b - 1
	qr = Fn2479(m)
	a = m.M
	b = m.StepsLeft
	dr = qr
	goto fG
fH:
	m.StepsLeft = b - 1
	Fn2494(m, dr, ay)
	a = m.M
	b = m.StepsLeft
	f9 = 1
	qt = m.G1
	if qt == f9 {
		ga = dr
		gb = f9
		goto J
	}
	goto fI
fJ:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4953(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, cI, cJ, cK, cL, cM, bd, cN, cO, be, ag, cP, cQ, cR, cS, cT int32
	var cU, cV, F, cW, cX, bf, u, cY, bg, cZ, c0, c1, c2, c3, G, c4 int32
	var c5, c6, c7, ah, ai, bh, bi, c8, c9, da, db, dc, dd, de, e, df int32
	var dg, aj, bj, dh, ak, bk, di, n, al, dj, bl, am, dk, dl, dm, dn int32
	var do, an, dp, dq, dr, v, bm, bn, ds, dt, du, dv, dw, dx, dy, bo int32
	var dz, dA, dB, ao, ap, dC, bp, bq, dD, dE, br, dF, dG, dH, dI, dJ int32
	var dK, dL, aq, dM, dN, dO, bs, dP, H, dQ, w, dR, dS, bt, dT, ar int32
	var dU, as, dV, dW, dX, dY, dZ, at, d0, d1, d2, x, bu, bv, d3, d4 int32
	var d5, d6, d7, d8, d9, bw, ea, eb, ec, au, av, ed, bx, by, ee, ef int32
	var bz, eg, eh, ei, ej, ek, el, em, aw, en, eo, ep, bA, eq, I, er int32
	var y, es, et, eu, ax, ev, ay, ew, ex, ey, ez, eA, az, eB, eC, eD int32
	var z, bB, bC, eE, eF, eG, eH, eI, eJ, eK, bD, eL, eM, eN, aA, aB int32
	var eO, bE, bF, eP, eQ, bG, eR, eS, eT, eU, eV, eW, eX, aC, eY, eZ int32
	var e0, bH, e1, J, e2, K, e3, e4, e5, e6, aD, e7, e8, e9, fa, fb int32
	var aE, fc, fd, fe, h, bI, bJ, ff, fg, fh, fi, fj, fk, fl, aF, fm int32
	var fn, bK, aG, L, fo, fp, N, fq, bL, fr, fs, aH, ft, fu, O, fv int32
	var bM, fw, fx, aI, fy, bN, bO, bP, bQ, fz, fA, fB, fC, fD, fE, aJ int32
	var fF, fG, fH, fI, fJ, i, j, k, fK, fL, fM, fN, fO, fP, P, fQ int32
	var fR, fS, fT, fU, fV, Q, fW, R, fX, A, fY, fZ, f0, f1, f2, S int32
	var f3, f4, f5, f6, T, bR, bS, bT, f7, f8, f9, ga, gb, gc, gd, bU int32
	var ge, gf, aK, bV, bW, bX, bY, bZ, gg, U, gh, b0, V, b1, W, gi int32
	var b2, gj, b3, b4, b5, b6, b7, gk, aL, aM, gl, b8, gm, gn, gp, gq int32
	var gr, gs, gt, gu, X, gv, gw, gx, b9, gy, ca, gz, o, gA, gB, gC int32
	var gD, gE, p, gF, gG, gH, gI, gJ, cb, cc, cd, ce, cf, gK, gL, gM int32
	var gN, gO, gP, gQ, Y, gR, gS, f, aN, cg, aO, ch, gT, Z, gU, aa int32
	var gV, gW, ci, gX, gY, gZ, g0, cj, g1, ck, g2, B, cl, cm, g3, C int32
	var ab, c, d, aP, g4, cn, g5, g6, g7, co, g8, cp, ac, ad, g9, aQ int32
	var ha, hb, hc, hd, he, q, hf, hg, hh, hi, hj, hk, aR, aS, aT, aU int32
	var cq, cr, hl, hm, hn, ho, hp, hq, hr, cs, hs, ht, aV, ct, aW, aX int32
	var hu, cu, hv, hw, hx, hy, hz, hA, hB, hC, hD, r, hE, hF, hG, cv int32
	var hH, hI, hJ, hK, s, hL, hM, aY, hN, cw, hO, cx, aZ, a0, a1, l int32
	var hP, hQ, hR, D, hS, cy, cz, a2, hT, cA, cB, a3, a4, a5, hU, hV int32
	var hW, hX, hY, hZ, t, h0, h1, h2, h3, h4, h5, h6, ae, h7, h8, a6 int32
	var h9, cC, ia, a7, a8, ib, ic, id, ie, ig, ih, cD, ii, ij, ik int32
	var il, af, im, a9, cE, ba, cF, cG, bb, cH, bc float64
	var E int64
	_, _, _ = e4, hv, hJ
	g = 0
	cI = m.G1
	if cI == 2 {
		goto s
	}
	be = l0
	ag = g
t:
	cP = m.G1
	if cP == 2 {
		goto u
	}
	F = g
v:
	cW = m.G1
	if cW == 0 {
		goto w
	}
	u = be
x:
	cY = m.G1
	bg = 0
	if base.B2i32(cY == bg)|base.B2i32(F == bg) != 0 {
		goto y
	}
z:
	fU = m.G1
	if fU == 0 {
		goto A
	}
	Q = ag
B:
	fW = m.G1
	if fW == 0 {
		goto C
	}
	R = Q
D:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(F == 1) != 0 {
		goto E
	}
F:
	ca = R
G:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(F == 2) != 0 {
		goto H
	}
I:
	h4 = m.G1
	if h4 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 8
	cM = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(bd)))
	cO = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	be = cN
	ag = cO
	goto t
b:
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = a8
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 4
	ih = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = u
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = a7
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 8
	m.StepsLeft = b
	return 0
u:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	F = cV
	goto v
w:
	cX = m.G0
	bf = cX - 16
	m.G0 = bf
	u = bf
	goto x
y:
	cZ = m.G1
	if cZ == 2 {
		goto K
	}
	ah = g
	ai = g
	bh = g
	bi = g
L:
	c8 = m.G1
	if c8 == 2 {
		goto M
	}
	e = g
N:
	df = m.G1
	if df == 0 {
		goto O
	}
	n = bh
	al = bi
P:
	dj = m.G1
	bl = 0
	if base.B2i32(dj == bl)|base.B2i32(e == bl) != 0 {
		goto Q
	}
	H = ah
R:
	dQ = m.G1
	if dQ != 0 {
		goto S
	}
	w = n + 12
T:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(e == 1) != 0 {
		goto U
	}
	ar = H
V:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(e == 2) != 0 {
		goto W
	}
	I = ar
X:
	er = m.G1
	if er != 0 {
		goto Y
	}
	y = n + 12
Z:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(e == 3) != 0 {
		goto aa
	}
	ax = I
ab:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(e == 4) != 0 {
		goto ac
	}
	J = ax
ad:
	e2 = m.G1
	if e2 != 0 {
		goto ae
	}
	K = n + 12
af:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(e == 5) != 0 {
		goto ag
	}
ah:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(e == 6) != 0 {
		goto ai
	}
aj:
	fJ = m.G1
	if fJ == 0 {
		goto ak
	}
d:
	fT = m.G1
	if fT == 1 {
		a7 = ag
		a8 = 0
		goto b
	}
	goto z
K:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 16
	c3 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(G)))
	c5 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ah = c7
	ai = c4
	bh = c5
	bi = c6
	goto L
a:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = k
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(P))) = j
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = al
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 16
	goto d
M:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	e = de
	goto N
O:
	dg = m.G0
	aj = 16
	bj = dg - aj
	m.G0 = bj
	dh = m.G0
	ak = dh - aj
	m.G0 = ak
	bk = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = bk
	di = *(*int32)(unsafe.Add(a, uint32(bk+76)))
	m.G0 = ak + aj
	n = bj
	al = di
	goto P
Q:
	am = 0
	dk = m.G1
	if dk == 2 {
		goto al
	}
	v = 16792341
	bm = am
	bn = am
am:
	ds = m.G1
	if ds == 2 {
		goto an
	}
	bo = am
ao:
	dz = m.G1
	if dz == 0 {
		goto ap
	}
	ao = bm
	ap = bn
aq:
	dC = m.G1
	bp = 0
	if base.B2i32(dC == bp)|base.B2i32(bo == bp) != 0 {
		goto ar
	}
	br = v
as:
	dF = m.G1
	if dF == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dP = m.G1
	if dP == 1 {
		i = ah
		j = ai
		k = 0
		goto a
	}
	H = bs
	goto R
al:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 12
	do = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(an)))
	dq = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(an)+8))
	v = dp
	bm = dr
	bn = dq
	goto am
au:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = bq
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = v
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ao
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 12
	bs = 0
	goto e
an:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	bo = dy
	goto ao
ap:
	m.StepsLeft = b - 1
	dA = Fn8202(m, v)
	a = m.M
	b = m.StepsLeft
	dB = *(*int32)(unsafe.Add(a, _consts[58]))
	ao = dA
	ap = dB
	goto aq
ar:
	bq = 0
	m.StepsLeft = b - 1
	dD = Fn6291(m, v, ao, ap, bq)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		goto au
	}
	br = dD
	goto as
at:
	bs = br
	goto e
S:
	w = ai
	goto T
U:
	m.StepsLeft = b - 1
	dS = Fn2500(m, 1540, H, w)
	a = m.M
	b = m.StepsLeft
	bt = 1
	dT = m.G1
	if dT == bt {
		i = H
		j = w
		k = bt
		goto a
	}
	ar = dS
	goto V
W:
	as = 0
	dV = m.G1
	if dV == 2 {
		goto av
	}
	x = 16833395
	bu = as
	bv = as
aw:
	d3 = m.G1
	if d3 == 2 {
		goto ax
	}
	bw = as
ay:
	ea = m.G1
	if ea == 0 {
		goto az
	}
	au = bu
	av = bv
aA:
	ed = m.G1
	bx = 0
	if base.B2i32(ed == bx)|base.B2i32(bw == bx) != 0 {
		goto aB
	}
	bz = x
aC:
	eg = m.G1
	if eg == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eq = m.G1
	if eq == 1 {
		i = ar
		j = w
		k = 2
		goto a
	}
	I = bA
	goto X
av:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 12
	dZ = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(at)))
	d1 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	x = d0
	bu = d2
	bv = d1
	goto aw
aE:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = by
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = x
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = au
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 12
	bA = 0
	goto f
ax:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	bw = d9
	goto ay
az:
	m.StepsLeft = b - 1
	eb = Fn8202(m, x)
	a = m.M
	b = m.StepsLeft
	ec = *(*int32)(unsafe.Add(a, _consts[58]))
	au = eb
	av = ec
	goto aA
aB:
	by = 0
	m.StepsLeft = b - 1
	ee = Fn6291(m, x, au, av, by)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		goto aE
	}
	bz = ee
	goto aC
aD:
	bA = bz
	goto f
Y:
	y = w
	goto Z
aa:
	m.StepsLeft = b - 1
	et = Fn2500(m, 1540, I, y)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		i = I
		j = y
		k = 3
		goto a
	}
	ax = et
	goto ab
ac:
	ay = 0
	ew = m.G1
	if ew == 2 {
		goto aF
	}
	z = 16785810
	bB = ay
	bC = ay
aG:
	eE = m.G1
	if eE == 2 {
		goto aH
	}
	bD = ay
aI:
	eL = m.G1
	if eL == 0 {
		goto aJ
	}
	aA = bB
	aB = bC
aK:
	eO = m.G1
	bE = 0
	if base.B2i32(eO == bE)|base.B2i32(bD == bE) != 0 {
		goto aL
	}
	bG = z
aM:
	eR = m.G1
	if eR == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e1 = m.G1
	if e1 == 1 {
		i = ax
		j = y
		k = 4
		goto a
	}
	J = bH
	goto ad
aF:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 12
	eA = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(az)))
	eC = *(*int32)(unsafe.Add(a, uint32(az)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(az)+8))
	z = eB
	bB = eD
	bC = eC
	goto aG
aO:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = bF
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = z
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = aA
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 12
	bH = 0
	goto g
aH:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	bD = eK
	goto aI
aJ:
	m.StepsLeft = b - 1
	eM = Fn8202(m, z)
	a = m.M
	b = m.StepsLeft
	eN = *(*int32)(unsafe.Add(a, _consts[58]))
	aA = eM
	aB = eN
	goto aK
aL:
	bF = 0
	m.StepsLeft = b - 1
	eP = Fn6291(m, z, aA, aB, bF)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		goto aO
	}
	bG = eP
	goto aM
aN:
	bH = bG
	goto g
ae:
	K = y
	goto af
ag:
	m.StepsLeft = b - 1
	e4 = Fn2500(m, 1540, J, K)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		i = J
		j = K
		k = 5
		goto a
	}
	goto ah
ai:
	aD = 0
	e7 = m.G1
	if e7 == 2 {
		goto aP
	}
	h = al
	bI = aD
	bJ = aD
aQ:
	ff = m.G1
	if ff == 2 {
		goto aR
	}
	aF = aD
aS:
	fm = m.G1
	if fm == 0 {
		goto aT
	}
	aG = bI
	L = bJ
aU:
	fo = m.G1
	if fo == 0 {
		goto aV
	}
	N = aG
aW:
	fq = m.G1
	bL = 0
	if base.B2i32(fq == bL)|base.B2i32(aF == bL) != 0 {
		goto aX
	}
	aH = N
aY:
	ft = m.G1
	if ft == 0 {
		goto aZ
	}
	O = h
a0:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(aF == 1) != 0 {
		goto a1
	}
a2:
	fx = m.G1
	if fx == 0 {
		goto a3
	}
	aI = O
h:
	fy = m.G1
	if fy == 0 {
		goto a4
	}
i:
	fI = m.G1
	if fI == 1 {
		i = J
		j = K
		k = 6
		goto a
	}
	goto aj
aP:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 12
	fb = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(aE)))
	fd = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	h = fc
	bI = fe
	bJ = fd
	goto aQ
j:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = bQ
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bO
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = L
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 12
	goto i
aR:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	aF = fl
	goto aS
aT:
	fn = m.G0
	bK = fn - 16
	m.G0 = bK
	aG = base.B2i32(h == 2)
	L = bK
	goto aU
aV:
	if aG != 0 {
		aI = h
		goto h
	}
	fp = *(*int32)(unsafe.Add(a, _consts[59]))
	N = fp
	goto aW
aX:
	m.StepsLeft = b - 1
	fr = Fn4428(m, h, N)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		bO = h
		bP = N
		bQ = 0
		goto j
	}
	aH = fr
	goto aY
aZ:
	if aH != 0 {
		aI = h
		goto h
	}
	fu = *(*int32)(unsafe.Add(a, _consts[36]))
	O = fu
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn2345(m, O, 16950620, 0)
	a = m.M
	b = m.StepsLeft
	bM = 1
	fw = m.G1
	if fw == bM {
		bO = O
		bP = aH
		bQ = bM
		goto j
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	bN = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bN
	*(*int32)(unsafe.Add(a, uint32(bN+76))) = aI
	m.G0 = L + 16
	goto i
ak:
	m.G0 = n + 16
	goto d
A:
	fV = *(*int32)(unsafe.Add(a, _consts[40]))
	Q = fV
	goto B
C:
	if Q != 0 {
		ca = Q
		goto G
	}
	R = u + 12
	goto D
E:
	A = 0
	fY = m.G1
	if fY == 2 {
		goto a5
	}
	T = R
	bR = A
	bS = A
	bT = A
a6:
	f7 = m.G1
	if f7 == 2 {
		goto a7
	}
	bU = A
a8:
	ge = m.G1
	if ge == 0 {
		goto a9
	}
	b0 = A
	V = bR
	b1 = bS
	W = bT
ba:
	gi = m.G1
	if gi == 0 {
		goto bb
	}
	aM = b1
bc:
	gl = m.G1
	b8 = 0
	if base.B2i32(gl == b8)|base.B2i32(bU == b8) != 0 {
		goto bd
	}
k:
	gn = m.G1
	if gn == 0 {
		goto be
	}
l:
	b9 = 1
	gy = m.G1
	if gy == b9 {
		a7 = R
		a8 = b9
		goto b
	}
	goto F
a5:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 16
	f2 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(S)))
	f4 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	T = f3
	bR = f6
	bS = f4
	bT = f5
	goto a6
bf:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = 0
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(X))) = T
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = V
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 16
	goto l
a7:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	bU = gd
	goto a8
a9:
	gf = m.G0
	aK = gf - 16
	m.G0 = aK
	bV = *(*int32)(unsafe.Add(a, _consts[38]))
	bW = *(*int32)(unsafe.Add(a, _consts[40]))
	if bW != 0 {
		U = bW
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = bX
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(bX+28)))
	if bZ == bY {
		U = bY
		goto m
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bZ+12)))
	U = gg
m:
	gh = *(*int32)(unsafe.Add(a, uint32(bV+44)))
	b0 = base.B2i32(U != gh)
	V = aK
	b1 = U
	W = bV
	goto ba
bb:
	if b0 == 0 {
		goto bg
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[40]))
	if b4 != 0 {
		aL = b4
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = b5
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(b5+28)))
	if b7 == b6 {
		aL = b6
		goto n
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b7+12)))
	aL = gk
n:
	aM = aL
	goto bc
bg:
	b2 = W + 48
	gj = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = gj + 1
	*(*int32)(unsafe.Add(a, uint32(b2))) = b3
	*(*int32)(unsafe.Add(a, uint32(T))) = b3
	goto k
bd:
	m.StepsLeft = b - 1
	Fn7437(m, aM, W, T)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		goto bf
	}
	goto k
be:
	m.G0 = V + 16
	goto l
H:
	o = 0
	gA = m.G1
	if gA == 2 {
		goto bh
	}
	cb = o
	cc = o
	cd = o
	ce = o
	cf = o
	af = float64(0)
bi:
	gK = m.G1
	if gK == 2 {
		goto bj
	}
	Y = o
bk:
	gR = m.G1
	if gR == 0 {
		goto bl
	}
	C = cb
	ab = cc
	c = cd
	d = ce
	aP = cf
bm:
	g4 = m.G1
	cn = 0
	if base.B2i32(g4 == cn)|base.B2i32(Y == cn) != 0 {
		goto bn
	}
bo:
	g6 = m.G1
	if g6 == 0 {
		goto bp
	}
	ac = C
	ad = ab
bq:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(Y == 1) != 0 {
		goto br
	}
bs:
	hI = m.G1
	if hI == 0 {
		goto bt
	}
	a9 = af
bu:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(Y == 2) != 0 {
		goto bv
	}
bw:
	hM = m.G1
	if hM == 0 {
		goto bx
	}
o:
	h3 = m.G1
	if h3 == 1 {
		a7 = ca
		a8 = 2
		goto b
	}
	goto I
bh:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 28
	gE = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = *(*int32)(unsafe.Add(a, uint32(p)))
	gG = *(*int32)(unsafe.Add(a, uint32(p)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(p)+12))
	il = *(*float64)(unsafe.Add(a, uint32(p)+16))
	gI = *(*int32)(unsafe.Add(a, uint32(p)+24))
	gJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cb = gF
	cc = gJ
	cd = gG
	ce = gH
	cf = gI
	af = il
	goto bi
c:
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = a5
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 4
	hZ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(t))) = a3
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = d
	*(*float64)(unsafe.Add(a, uint32(t)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = aP
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 28
	goto o
bj:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	Y = gQ
	goto bk
bl:
	gS = m.G0
	f = gS + -64
	m.G0 = f
	aN = 0
	cg = *(*int32)(unsafe.Add(a, _consts[40]))
	if cg == aN {
		goto by
	}
	Z = cg
bz:
	if Z != 0 {
		goto bA
	}
bB:
	aa = Z
p:
	gV = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if gV == 1 {
		goto bC
	}
bD:
	if aa == 0 {
		goto bE
	}
	cj = aa + 328
bF:
	g1 = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = g1
bG:
	B = ck
bH:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cl
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1858
	cm = B + 16
	g3 = int32(*(*uint16)(unsafe.Add(a, uint32(cm))))
	C = cm
	ab = g3
	c = f
	d = B
	aP = cl
	goto bm
bI:
	g2 = *(*int32)(unsafe.Add(a, uint32(Z+328)))
	B = g2
	goto bH
by:
	aO = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aO
	if aO == 0 {
		aa = aN
		goto p
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aO+28)))
	if ch == 0 {
		aa = aN
		goto p
	}
	gT = *(*int32)(unsafe.Add(a, uint32(ch+12)))
	Z = gT
	goto bz
bA:
	gU = *(*int32)(unsafe.Add(a, _consts[41]))
	if gU == 0 {
		goto bI
	}
	goto bB
bC:
	gW = *(*int32)(unsafe.Add(a, _consts[38]))
	ci = gW + 616
	gX = *(*int32)(unsafe.Add(a, uint32(ci)))
	if gX != 0 {
		cj = ci
		goto bF
	}
	goto bD
bE:
	gY = *(*int32)(unsafe.Add(a, _consts[38]))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY+32)))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ+328)))
	ck = g0
	goto bG
bn:
	m.StepsLeft = b - 1
	Fn2849(m, d)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		a3 = C
		a4 = ab
		bc = af
		a5 = 0
		goto c
	}
	goto bo
bp:
	g7 = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	co = 32
	g8 = g7 | co
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(g8)
	E = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = E
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(base.B2i32(ab&co == 0))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = E
	cp = c + 4
	ac = cp
	ad = cp
	goto bq
br:
	aQ = 0
	ha = m.G1
	if ha == 2 {
		goto bJ
	}
	aR = 1842
	aS = ac
	aT = 1843
	aU = ad
	cq = aQ
	cr = aQ
bK:
	hl = m.G1
	if hl == 2 {
		goto bL
	}
	cs = aQ
bM:
	hs = m.G1
	if hs == 0 {
		goto bN
	}
	aW = cq
	aX = cr
bO:
	hu = m.G1
	cu = 0
	if base.B2i32(hu == cu)|base.B2i32(cs == cu) != 0 {
		goto bP
	}
bQ:
	hx = m.G1
	if hx == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cv = 1
	hH = m.G1
	if hH == cv {
		a3 = ac
		a4 = ad
		bc = af
		a5 = cv
		goto c
	}
	goto bs
bJ:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 24
	he = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(he)))
	hf = *(*int32)(unsafe.Add(a, uint32(q)))
	hg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(q)+8))
	hi = *(*int32)(unsafe.Add(a, uint32(q)+12))
	hj = *(*int32)(unsafe.Add(a, uint32(q)+16))
	hk = *(*int32)(unsafe.Add(a, uint32(q)+20))
	aR = hf
	aS = hg
	aT = hh
	aU = hi
	cq = hk
	cr = hj
	goto bK
bS:
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = 0
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 4
	hD = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aR
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aX
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = aW
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 24
	goto q
bL:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 4
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	cs = hr
	goto bM
bN:
	ht = m.G0
	aV = ht - 16
	m.G0 = aV
	ct = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = ct
	aW = ct
	aX = aV
	goto bO
bP:
	m.StepsLeft = b - 1
	hv = Fn2501(m, aW, aR, aS, aT, aU)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		goto bS
	}
	goto bQ
bR:
	m.G0 = aX + 16
	goto q
bt:
	hJ = 18620096
	im = *(*float64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, _consts[60])) = 0
	a9 = im
	goto bu
bv:
	s = 1
	m.StepsLeft = b - 1
	Fn2929(m, d, s, s, s, s, s)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == s {
		a3 = ac
		a4 = ad
		bc = a9
		a5 = 2
		goto c
	}
	goto bw
bx:
	aY = d + 548
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = a9
	hN = *(*int32)(unsafe.Add(a, uint32(d+464)))
	*(*int32)(unsafe.Add(a, uint32(d+544))) = hN
	m.StepsLeft = b - 1
	Fn2911(m, d)
	a = m.M
	b = m.StepsLeft
	cE = *(*float64)(unsafe.Add(a, _consts[61]))
	ba = *(*float64)(unsafe.Add(a, _consts[62]))
	cw = *(*int32)(unsafe.Add(a, _consts[63]))
	hO = *(*int32)(unsafe.Add(a, _consts[64]))
	if d == hO {
		goto bT
	}
	cx = 18620052
bU:
	aZ = aP
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = d + aZ
	a1 = int32(*(*int16)(unsafe.Add(a, uint32(a0+24))))
	l = *(*int32)(unsafe.Add(a, uint32(a0+108)))
	if base.F64_eq(cE, float64(0)) != 0 {
		D = base.I32_trunc_sat_f64_u(base.F64_mul(ba, base.F64_convert_i32_u(l)))
		goto r
	}
	if l == 0 {
		goto bW
	}
	hR = *(*int32)(unsafe.Add(a, uint32(a0+56)))
	cF = base.F64_convert_i32_u(l)
	cG = base.F64_div(base.F64_convert_i32_u(l-hR), base.F64_mul(base.F64_sub(float64(1), cE), cF))
	if base.F64_lt(ba, cG) != 0 {
		goto bX
	}
	bb = cG
bY:
	if base.F64_lt(bb, float64(1)) != 0 {
		goto bZ
	}
	cH = bb
b0:
	D = base.I32_trunc_sat_f64_u(base.F64_mul(cH, cF))
r:
	if cw != 0 {
		goto b1
	}
	a2 = D
b2:
	hT = *(*int32)(unsafe.Add(a, uint32(aY)))
	if l == a2 {
		goto b3
	}
	cA = a2 - l
b4:
	*(*int32)(unsafe.Add(a, uint32(aY))) = hT + a1*cA
	cB = aZ + 88
	if cB != 440 {
		aZ = cB
		goto bV
	}
	m.G0 = c - -64
	goto o
bT:
	cx = 18620048
	goto bU
bW:
	hP = *(*int32)(unsafe.Add(a, uint32(cx)))
	hQ = base.I32_div_u_s(hP, a1)
	D = hQ
	goto r
bX:
	bb = ba
	goto bY
bZ:
	cH = float64(1.1)
	goto b0
b1:
	hS = base.I32_div_u_s(cw, a1)
	cy = hS + l
	if uint32(D) < uint32(cy) {
		goto b5
	}
	cz = cy
b6:
	a2 = cz
	goto b2
b5:
	cz = D
	goto b6
b3:
	cA = 1
	goto b4
J:
	h5 = 1
	*(*uint8)(unsafe.Add(a, _consts[65])) = uint8(h5)
	h6 = *(*int32)(unsafe.Add(a, _consts[40]))
	if h6 == 0 {
		goto b7
	}
b8:
	m.G0 = u + 16
	m.StepsLeft = b
	return 6
b7:
	ae = *(*int32)(unsafe.Add(a, _consts[38]))
	h7 = *(*int32)(unsafe.Add(a, uint32(ae+184)))
	h8 = *(*int32)(unsafe.Add(a, uint32(ae+44)))
	if h7 == h8 {
	}
	a6 = ae + 48
	h9 = *(*int32)(unsafe.Add(a, uint32(a6)))
	cC = h9 - 1
	*(*int32)(unsafe.Add(a, uint32(a6))) = cC
	*(*int32)(unsafe.Add(a, uint32(u+12))) = cC
	ia = *(*int32)(unsafe.Add(a, uint32(a6)))
	if ia == 0 {
		goto b9
	}
ca:
	goto b8
b9:
	*(*int32)(unsafe.Add(a, uint32(ae+44))) = 0
	goto ca
}
func Fn4984(m *base.Module, l0 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var o, cv, cw, cx, cy, cz, F, cA, cB, cC, cD, b, a0, a1, G, cE int32
	var cF, cG, cH, cI, cJ, cK, w, cL, a2, ao, a3, t, a4, h, cM, cN int32
	var a5, cO, cP, cQ, cR, cS, ap, cT, cU, cV, i, a6, a7, cW, cX, cY int32
	var cZ, c0, c1, c2, H, c3, c4, a8, a9, aq, p, j, c5, I, ar, f int32
	var ba, u, c6, c7, c8, x, c9, bb, as, da, db, dc, dd, de, J, df int32
	var dg, dh, di, k, y, K, bc, dj, dk, dl, dm, dn, do, dp, at, dq int32
	var dr, bd, q, be, ds, dt, du, dv, dw, dx, bf, bg, dy, dz, dA, au int32
	var dB, av, dC, dD, bh, bi, dE, dF, dG, dH, dI, dJ, L, dK, dL, dM int32
	var dN, dO, dP, N, dQ, dR, O, aw, ax, dS, dT, dU, dV, dW, dX, dY int32
	var dZ, P, d0, d1, d2, d3, d4, d5, d6, d7, bj, d8, d9, ea, eb, ec int32
	var ed, ee, bk, ef, eg, eh, ei, ej, bl, bm, ek, bn, r, s, el, l int32
	var bo, em, en, ay, bp, eo, bq, br, ep, bs, c, eq, er, es, az, aA int32
	var aB, et, eu, ev, ew, ex, ey, aC, ez, eA, eB, eC, eD, eE, z, eF int32
	var bt, eG, Q, eH, eI, eJ, eK, eL, R, eM, eN, eO, eP, n, bu, bv int32
	var aD, eQ, eR, eS, eT, eU, eV, eW, aE, eX, eY, bw, bx, S, aF, eZ int32
	var by, aG, e0, bz, e1, e2, aH, e3, bA, e4, e5, e6, e7, bB, T, aI int32
	var aJ, e8, e9, bC, fa, aK, fb, fc, bD, bE, bF, bG, fd, fe, ff, fg int32
	var fh, fi, U, fj, fk, fl, bH, bI, fm, bJ, bK, fn, bL, bM, fo, bN int32
	var V, fp, fq, aL, fr, fs, A, ft, bO, W, bP, bQ, bR, bS, fu, fv int32
	var bT, aM, fw, bU, bV, bW, aN, bX, aO, bY, aP, bZ, fx, b0, b1, X int32
	var b2, fy, aQ, fz, b3, b4, B, g, C, b5, fA, aR, fB, aS, b6, Y int32
	var fC, aT, aU, fD, b7, Z, b8, fE, aa, ab, aV, ac, fF, fG, fH, fI int32
	var fJ, fK, fL, fM, ad, fN, fO, fP, fQ, fR, fS, fT, fU, b9, fV, fW int32
	var ca, fX, fY, fZ, f0, f1, f2, cb, f3, f4, f5, f6, f7, cc, f8, e int32
	var f9, cd, ga, aW, gb, gc, D, gd, ce, ae, cf, cg, ch, ci, ge, gf int32
	var cj, aX, gg, ck, cl, cm, aY, cn, gh, E, v, aZ, gi, co, af, ag int32
	var cp, cq, gj, gk, gl, gm, gn, gp, gq, gr, ah, gs, gt, gu, gv, gw int32
	var gx, gy, gz, cr, cs, gA, gB, gC, gD, gE, gF, ct, gG, gH, gI, gJ int32
	var gK, gL, ai, aj, ak, al, am, gM, gN, gO, gP, gQ, gR, an, gS, gT int32
	var gU int32
	var cu, gV, gW int64
	o = 0
	cv = m.G1
	if cv == 2 {
		goto J
	}
	b = l0
	a0 = o
	a1 = o
	G = o
K:
	cE = m.G1
	if cE == 2 {
		goto L
	}
	w = o
M:
	cL = m.G1
	if cL == 0 {
		goto N
	}
	t = a0
	a4 = o
	h = a1
O:
	cM = m.G1
	if cM == 0 {
		goto P
	}
Q:
	cN = m.G1
	a5 = 0
	if base.B2i32(cN == a5)|base.B2i32(w == a5) != 0 {
		goto R
	}
S:
	eD = m.G1
	if eD == 0 {
		goto T
	}
	z = t
U:
	eF = m.G1
	if z != 0 {
		goto V
	}
	bt = 1
W:
	if bt != 0 {
		goto X
	}
	bK = z
Y:
	fn = m.G1
	if fn == 0 {
		goto Z
	}
	bN = bK
aa:
	V = bN
t:
	fp = m.G1
	if fp == 0 {
		goto ab
	}
	aV = V
	ac = G
ac:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(w == 2) != 0 {
		goto ad
	}
	e = aV
ae:
	f9 = m.G1
	if f9 == 0 {
		goto af
	}
	cp = b
	cq = h
ag:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(w == 3) != 0 {
		goto ah
	}
b:
	m.StepsLeft = d
	return
J:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 16
	cz = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(F)))
	cB = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b = cA
	a0 = cD
	a1 = cB
	G = cC
	goto K
e:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = am
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 4
	gR = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ai
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = al
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 16
	m.StepsLeft = d
	return
L:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	w = cK
	goto M
N:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a2&256 != 0 {
		goto b
	}
	ao = 0
	a3 = base.B2i32(b&3 == ao) & base.B2i32(b != ao)
	t = a2
	a4 = base.B2i32(a3 == ao)
	h = a3
	goto O
P:
	if a4 != 0 {
		V = t
		goto t
	}
	if t&31 != 5 {
		V = t
		goto t
	}
	goto Q
R:
	cO = m.G1
	if cO == 2 {
		goto ai
	}
	i = b
	a6 = o
	a7 = o
aj:
	cW = m.G1
	if cW == 2 {
		goto ak
	}
	H = o
al:
	c3 = m.G1
	if c3 == 0 {
		goto am
	}
	aq = 0
	p = a6
	j = a7
an:
	c5 = m.G1
	if c5 == 0 {
		goto ao
	}
	f = i
	ba = aq
	u = j
ap:
	c6 = m.G1
	if c6 == 0 {
		goto aq
	}
	x = u
ar:
	c9 = m.G1
	bb = 0
	if base.B2i32(c9 == bb)|base.B2i32(H == bb) != 0 {
		goto as
	}
at:
	dO = m.G1
	if dO == 0 {
		goto au
	}
av:
	N = x
u:
	dQ = m.G1
	if dQ == 0 {
		goto aw
	}
	ax = N
ax:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(H == 1) != 0 {
		goto ay
	}
	bn = f
az:
	r = bn
	s = ax
c:
	el = m.G1
	if el == 0 {
		goto aA
	}
	l = r
	bo = s
aB:
	em = m.G1
	if em == 0 {
		goto aC
	}
aD:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(H == 2) != 0 {
		goto aE
	}
aF:
	es = m.G1
	if es == 0 {
		goto aG
	}
v:
	eC = m.G1
	if eC == 1 {
		ai = b
		aj = t
		ak = h
		al = G
		am = 0
		goto e
	}
	goto S
ai:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 12
	cS = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(ap)))
	cU = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	i = cT
	a6 = cV
	a7 = cU
	goto aj
j:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = aB
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = az
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = p
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 12
	goto v
ak:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	H = c2
	goto al
am:
	c4 = m.G0
	a8 = c4 - 16
	m.G0 = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	aq = base.B2i32(a9&8192 == 0)
	p = a8
	j = a9
	goto an
ao:
	if aq != 0 {
		r = i
		s = j
		goto c
	}
	if j&143360 != 12288 {
		r = i
		s = j
		goto c
	}
	if i == 0 {
		r = i
		s = j
		goto c
	}
	if i&3 != 0 {
		r = i
		s = j
		goto c
	}
	if j&1073745920 == 0 {
		r = i
		s = j
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(i+20)))
	ar = *(*int32)(unsafe.Add(a, uint32(I)))
	if ar&256 != 0 {
		r = I
		s = ar
		goto c
	}
	f = I
	ba = base.B2i32(I == 0)
	u = ar
	goto ap
aq:
	if ba != 0 {
		goto k
	}
	if f&3 != 0 {
		goto k
	}
	if u&31 != 26 {
		goto k
	}
	if u&127002 != 53274 {
		N = u
		goto u
	}
k:
	c7 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if c7&67633150 == 0 {
		N = u
		goto u
	}
	c8 = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+15)) = uint8(c8)
	x = p + 15
	goto ar
as:
	as = 0
	da = m.G1
	if da == 2 {
		goto aH
	}
	k = f
	y = 3480
	K = x
	bc = as
aI:
	dj = m.G1
	if dj == 2 {
		goto aJ
	}
	at = as
aK:
	dq = m.G1
	if dq == 0 {
		goto aL
	}
	q = bc
	be = as
aM:
	ds = m.G1
	if ds == 0 {
		goto aN
	}
aO:
	dx = m.G1
	bf = 0
	if base.B2i32(dx == bf)|base.B2i32(at == bf) != 0 {
		goto aP
	}
aQ:
	dz = m.G1
	if dz == 0 {
		goto w
	}
x:
	dA = m.G1
	if dA == 0 {
		goto aR
	}
	au = y
aS:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(at == 1) != 0 {
		goto aT
	}
w:
	dD = m.G1
	if dD == 0 {
		goto aU
	}
y:
	dN = m.G1
	if dN == 1 {
		az = f
		aA = x
		aB = 0
		goto j
	}
	goto at
aH:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 16
	de = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(J)))
	dg = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(J)+8))
	di = *(*int32)(unsafe.Add(a, uint32(J)+12))
	k = df
	y = dg
	K = dh
	bc = di
	goto aI
z:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = bi
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(L))) = k
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = q
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 16
	goto y
aJ:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	at = dp
	goto aK
aL:
	dr = m.G0
	bd = dr - 16
	m.G0 = bd
	q = bd
	be = base.B2i32(k == 0)
	goto aM
aN:
	if be != 0 {
		goto d
	}
	if k&3 != 0 {
		goto d
	}
	dt = *(*int32)(unsafe.Add(a, uint32(k)))
	if dt&30 != 2 {
		goto d
	}
	cu = *(*int64)(unsafe.Add(a, uint32(k+80)))
	if cu == 0 {
		goto aV
	}
	m.StepsLeft = d - 1
	dw = Fn1751(m, cu)
	a = m.M
	d = m.StepsLeft
	if dw == 0 {
		goto x
	}
d:
	goto aO
aV:
	du = *(*int32)(unsafe.Add(a, _consts[40]))
	if du != 0 {
		goto d
	}
	m.StepsLeft = d - 1
	dv = Fn4992(m)
	a = m.M
	d = m.StepsLeft
	if dv != 0 {
		goto d
	}
	goto x
aP:
	bg = 1
	m.StepsLeft = d - 1
	Fn6846(m, k, y, K, bg)
	a = m.M
	d = m.StepsLeft
	dy = m.G1
	if dy == bg {
		bh = y
		bi = 0
		goto z
	}
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = k
	au = q + 4
	goto aS
aT:
	av = 1
	m.StepsLeft = d - 1
	Fn6846(m, k, 3984, au, av)
	a = m.M
	d = m.StepsLeft
	dC = m.G1
	if dC == av {
		bh = au
		bi = av
		goto z
	}
	goto w
aU:
	m.G0 = q + 16
	goto y
au:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(p)+15)))
	if dP == 1 {
		l = f
		bo = x
		goto aB
	}
	goto av
aw:
	dR = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if dR != 0 {
		aw = N
		goto A
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if O&262144 != 0 {
		aw = O
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = O | 262144
	aw = O
A:
	ax = aw
	goto ax
ay:
	dT = m.G1
	if dT == 2 {
		goto aW
	}
	P = f
aX:
	d0 = m.G1
	d1 = m.G1
	if d1 == 2 {
		goto aY
	}
	bj = 0
aZ:
	if base.B2i32(d0 == 0)|base.B2i32(bj == 0) != 0 {
		goto a0
	}
a1:
	d9 = m.G1
	if d9 == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bm = 1
	ek = m.G1
	if ek == bm {
		az = f
		aA = ax
		aB = bm
		goto j
	}
	bn = bl
	goto az
aW:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	P = dZ
	goto aX
a3:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = 0
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	bk = 4
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + bk
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = P
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + bk
	bl = 0
	goto B
aY:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	bj = d7
	goto aZ
a0:
	m.StepsLeft = d - 1
	Fn4984(m, P)
	a = m.M
	d = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		goto a3
	}
	goto a1
a2:
	bl = P
	goto B
aA:
	m.G0 = p + 16
	goto v
aC:
	if l == 0 {
		goto C
	}
	if l&3 != 0 {
		goto C
	}
	en = *(*int32)(unsafe.Add(a, uint32(l)))
	bp = en & 31
a4:
	switch bp {
	case 0:
		bs = 16903930
		goto D
	case 1:
		goto a5
	case 2:
		goto a6
	case 3:
		goto a7
	case 4:
		goto a8
	case 5:
		goto a9
	case 6:
		goto ba
	case 7:
		goto bb
	case 8:
		goto bc
	case 9:
		goto bd
	case 10:
		goto be
	case 11:
		goto bf
	case 12:
		goto bg
	case 13:
		goto bh
	case 14:
		goto bi
	case 15:
		goto bj
	default:
	case 17:
		goto bk
	case 18:
		goto bl
	case 19:
		goto bm
	case 20:
		goto bn
	case 21:
		goto bo
	case 22:
		goto bp
	case 26:
		goto bq
	case 28:
		goto br
	case 29:
		goto bs
	case 30:
		goto bt
	}
	c = 16825688
a:
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	goto aD
D:
	c = bs
	goto a
bu:
	ep = *(*int32)(unsafe.Add(a, uint32(ay<<2)+uint32(_consts[66])))
	bs = ep
	goto D
C:
	ay = base.I32_rotl(l, int32(31))
	if base.B2i32(uint32(ay) <= 5)&(int32(base.Ui32(int32(43))>>(uint(ay)%32))&1) != 0 {
		goto bu
	}
	bp = l&1 | 20
	goto a4
bg:
	if l == 0 {
		goto bv
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l+16)))
	bq = *(*int32)(unsafe.Add(a, uint32(eo&-2)))
	if bq != 0 {
		goto bw
	}
	br = 16911187
bx:
	c = br
	goto a
bs:
	c = 16904763
	goto a
bt:
	c = 16910090
	goto a
br:
	c = 16894462
	goto a
bq:
	c = 16897944
	goto a
bp:
	c = 16902827
	goto a
bo:
	c = 16899945
	goto a
bn:
	c = 16900127
	goto a
bm:
	c = 16903633
	goto a
bl:
	c = 16903338
	goto a
bk:
	c = 16900328
	goto a
bj:
	c = 16900966
	goto a
bi:
	c = 16891335
	goto a
bh:
	c = 16901692
	goto a
bf:
	c = 16904471
	goto a
be:
	c = 16899954
	goto a
bd:
	c = 16893795
	goto a
bc:
	c = 16901660
	goto a
bb:
	c = 16891077
	goto a
ba:
	c = 16897654
	goto a
a9:
	c = 16902059
	goto a
a8:
	c = 16893873
	goto a
a7:
	c = 16904394
	goto a
a6:
	c = 16894406
	goto a
a5:
	c = 16893857
	goto a
bv:
	c = 16911187
	goto a
bw:
	br = bq
	goto bx
aE:
	m.StepsLeft = d - 1
	Fn2365(m, 16807597, p)
	a = m.M
	d = m.StepsLeft
	er = m.G1
	if er == 1 {
		az = l
		aA = bo
		aB = 2
		goto j
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	z = eE & 48
	goto U
V:
	bt = eF
	goto W
X:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(w == 1) != 0 {
		goto by
	}
	bJ = z
bz:
	bK = bJ
	goto Y
by:
	Q = 0
	eH = m.G1
	if eH == 2 {
		goto bA
	}
	n = b
	bu = Q
	bv = Q
	aD = Q
bB:
	eQ = m.G1
	if eQ == 2 {
		goto bC
	}
	aE = Q
bD:
	eX = m.G1
	if eX == 0 {
		goto bE
	}
	S = bu
	aF = bv
bF:
	eZ = m.G1
	if S != 0 {
		goto bG
	}
	by = 1
bH:
	aG = 0
	e0 = m.G1
	if base.B2i32(e0 == aG)|base.B2i32(aE == aG) != 0 {
		goto bI
	}
	bz = aG
bJ:
	if bz != 0 {
		goto bK
	}
	aH = aF
bL:
	e3 = m.G1
	if e3 == 0 {
		goto bM
	}
	T = S
	aI = aH
	aJ = aD
bN:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(aE == 1) != 0 {
		goto bO
	}
	aK = T
bP:
	fb = m.G1
	if fb == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bI = 1
	fm = m.G1
	if fm == bI {
		ai = b
		aj = z
		ak = h
		al = G
		am = bI
		goto e
	}
	bJ = bH
	goto bz
bA:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 16
	eL = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(R)))
	eN = *(*int32)(unsafe.Add(a, uint32(R)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(R)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(R)+4))
	n = eM
	bu = eP
	bv = eN
	aD = eO
	goto bB
F:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = bG
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(U))) = n
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bF
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 16
	bH = 0
	goto E
bC:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	aE = eW
	goto bD
bE:
	eY = *(*int32)(unsafe.Add(a, uint32(n)))
	bw = 127
	bx = int32(uint32(eY)>>22) & bw
	S = base.B2i32(bx != bw)
	aF = bx
	goto bF
bG:
	by = eZ
	goto bH
bI:
	bz = by
	goto bJ
bK:
	m.StepsLeft = d - 1
	e1 = Fn1919(m, n)
	a = m.M
	d = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		bD = S
		bE = aF
		bF = aD
		bG = 0
		goto F
	}
	aH = e1
	goto bL
bM:
	bA = n + 16
	m.StepsLeft = d - 1
	e4 = Fn1926(m, aH)
	a = m.M
	d = m.StepsLeft
	e5 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if e6&32 != 0 {
		goto bR
	}
	bB = bA
bS:
	T = bB
	aI = e4
	aJ = e5
	goto bN
bR:
	e7 = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = e7
	goto bS
bO:
	m.StepsLeft = d - 1
	e9 = Fn5894(m, T, aJ, aI)
	a = m.M
	d = m.StepsLeft
	bC = 1
	fa = m.G1
	if fa == bC {
		bD = T
		bE = aI
		bF = aJ
		bG = bC
		goto F
	}
	aK = e9
	goto bP
bQ:
	fc = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = fc&-3145729 | aK
	bH = aK
	goto E
Z:
	bL = *(*int32)(unsafe.Add(a, uint32(b)))
	bM = 12288
	if bL&bM != bM {
		goto bT
	}
bU:
	fo = *(*int32)(unsafe.Add(a, uint32(b)))
	bN = fo
	goto aa
bT:
	*(*int32)(unsafe.Add(a, uint32(b))) = bL | 131072
	goto bU
ab:
	*(*int32)(unsafe.Add(a, uint32(b))) = V | 256
	fq = m.G0
	aL = fq - 16
	m.G0 = aL
	fr = *(*int32)(unsafe.Add(a, _consts[40]))
	if fr == 0 {
		goto bV
	}
bW:
	A = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	gV = *(*int64)(unsafe.Add(a, uint32(A+8)))
	ft = *(*int32)(unsafe.Add(a, uint32(A+4)))
	bO = base.I32_wrap_i64(int64(uint64(gV*base.I64_extend_i32_u(b-ft)) >> 48))
	W = int32(1) << (uint(bO) % 32)
	bP = A + int32(uint32(bO)>>5)<<2
	bQ = bP + 1340
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if W&bR != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = int32(int64(W) | int64(bR))
	bS = A + 28
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	fv = fu | 16
	*(*uint8)(unsafe.Add(a, uint32(bS))) = uint8(fv)
	bT = *(*int32)(unsafe.Add(a, uint32(A+36)))
	aM = bT + 512
	fw = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = fw + 1
	bU = bP + 1596
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if bV&W == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = bV & int32(int64(W)^int64(int32(-1)))
	bW = *(*int32)(unsafe.Add(a, uint32(aM)))
	if bW == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(bT+512))) = bW - 1
l:
	m.G0 = aL + 16
	aN = *(*int32)(unsafe.Add(a, uint32(b)))
	bX = aN & 2048
	if bX == 0 {
		goto bX
	}
bY:
	aQ = base.B2i32(bX == 0)
	if h != 0 {
		goto bZ
	}
	b3 = base.I32_rotl(b, int32(31))
	if int32(1)<<(uint(b3)%32)&43 != 0 {
		goto b0
	}
	b4 = 0
b1:
	if b4 != 0 {
		Y = aQ
		goto f
	}
	B = b&1 | 20
	g = aQ
m:
	if uint32(B) < 4 {
		Z = g
		goto g
	}
	if B == 26 {
		goto b2
	}
	if h == 0 {
		Y = g
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if aS&31 != 26 {
		Y = g
		goto f
	}
	if aS&127002 == 53274 {
		Y = g
		goto f
	}
	if aS&131072 != 0 {
		goto b3
	}
	b6 = 1610612736
b4:
	aT = g
	aU = b6
b5:
	fD = base.B2i32(aU&67633151 == 0)
	if aU&67633151 == 0 {
		Z = aT
		goto g
	}
	aa = fD
	ab = aT
n:
	aV = aa
	ac = ab
	goto ac
bV:
	fs = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = fs
	goto bW
g:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)))
	fE = base.B2i32(b8&31 != 1)
	if b8&31 != 1 {
		goto b
	}
	aa = fE
	ab = Z
	goto n
b6:
	b7 = C & 131072
	if b7 != 0 {
		aa = b7
		ab = g
		goto n
	}
	Z = g
	goto g
f:
	fC = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aT = Y
	aU = fC
	goto b5
bX:
	if h == 0 {
		goto b7
	}
	aO = aN & 31
	bY = 0
	if aN&30 == 2 {
		B = aO
		g = bY
		goto m
	}
	switch aO - 26 {
	case 0, 2:
		B = aO
		g = bY
		goto m
	default:
	}
b7:
	if b == 0 {
		goto h
	}
	if b&3 != 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	if aP&31 != 26 {
		goto h
	}
	if aP&127002 == 53274 {
		goto h
	}
	if aP&131072 != 0 {
		goto b8
	}
	bZ = 1610612736
b9:
	b0 = bZ
ca:
	b1 = b0 | 134217728
	if b == 0 {
		goto i
	}
	if b&3 != 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if X&31 != 26 {
		goto i
	}
	if X&127002 == 53274 {
		goto i
	}
	if b1&268435456 != 0 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = X & -131078
G:
	goto bY
h:
	fx = *(*int32)(unsafe.Add(a, uint32(b+8)))
	b0 = fx
	goto ca
b8:
	bZ = 1879048193
	goto b9
i:
	b2 = b + 8
	fy = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = fy&1677197312 | b1&-1677197313
	goto G
cb:
	*(*int32)(unsafe.Add(a, uint32(b))) = X | 131072
	goto G
bZ:
	fz = *(*int32)(unsafe.Add(a, uint32(b)))
	B = fz & 31
	g = aQ
	goto m
b0:
	b4 = base.B2i32(uint32(b3) <= 5)
	goto b1
b2:
	if h == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if C&127007 == 53274 {
		goto b6
	}
	if C&31 != 26 {
		goto o
	}
	if C&127002 == 53274 {
		goto o
	}
	if C&131072 != 0 {
		goto cc
	}
	b5 = 1610612736
cd:
	aR = b5
ce:
	fB = base.B2i32(aR&67633151 == 0)
	if aR&67633151 == 0 {
		Z = g
		goto g
	}
	aa = fB
	ab = g
	goto n
o:
	fA = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aR = fA
	goto ce
cc:
	b5 = 1879048193
	goto cd
b3:
	b6 = 1879048193
	goto b4
ad:
	fG = m.G1
	if fG == 2 {
		goto cf
	}
	ad = b
cg:
	fN = m.G1
	fO = m.G1
	if fO == 2 {
		goto ch
	}
	b9 = 0
ci:
	if base.B2i32(fN == 0)|base.B2i32(b9 == 0) != 0 {
		goto cj
	}
	ca = ad
ck:
	fX = m.G1
	if fX == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	f8 = m.G1
	if f8 == 1 {
		ai = b
		aj = aV
		ak = h
		al = ac
		am = 2
		goto e
	}
	e = cc
	goto ae
cf:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	ad = fM
	goto cg
cm:
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = 0
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	cb = 4
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + cb
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = ad
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + cb
	cc = 0
	goto H
ch:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	b9 = fU
	goto ci
cj:
	m.StepsLeft = d - 1
	fV = Fn6831(m, ad)
	a = m.M
	d = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		goto cm
	}
	ca = fV
	goto ck
cl:
	cc = ca
	goto H
af:
	if e == 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if cd&127007 != 53274 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cd | 256
	ga = m.G0
	aW = ga - 16
	m.G0 = aW
	gb = *(*int32)(unsafe.Add(a, _consts[40]))
	if gb == 0 {
		goto cn
	}
co:
	D = *(*int32)(unsafe.Add(a, uint32(e&-65536)))
	gW = *(*int64)(unsafe.Add(a, uint32(D+8)))
	gd = *(*int32)(unsafe.Add(a, uint32(D+4)))
	ce = base.I32_wrap_i64(int64(uint64(gW*base.I64_extend_i32_u(e-gd)) >> 48))
	ae = int32(1) << (uint(ce) % 32)
	cf = D + int32(uint32(ce)>>5)<<2
	cg = cf + 1340
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	if ae&ch != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = int32(int64(ae) | int64(ch))
	ci = D + 28
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	gf = ge | 16
	*(*uint8)(unsafe.Add(a, uint32(ci))) = uint8(gf)
	cj = *(*int32)(unsafe.Add(a, uint32(D+36)))
	aX = cj + 512
	gg = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = gg + 1
	ck = cf + 1596
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	if cl&ae == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = cl & int32(int64(ae)^int64(int32(-1)))
	cm = *(*int32)(unsafe.Add(a, uint32(aX)))
	if cm == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(cj+512))) = cm - 1
p:
	m.G0 = aW + 16
	if ac == 0 {
		af = b
		ag = h
		goto q
	}
	if h == 0 {
		goto r
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	if aY&31 != 26 {
		goto r
	}
	if aY&127002 == 53274 {
		goto r
	}
	if aY&131072 != 0 {
		goto cp
	}
	cn = 1610612736
cq:
	E = cn
cr:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if v&31 != 26 {
		goto I
	}
	if v&127002 == 53274 {
		goto I
	}
	if E&268435456 != 0 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v & -131078
	af = E
	ag = v
q:
	cp = af
	cq = ag
	goto ag
cn:
	gc = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = gc
	goto co
r:
	gh = *(*int32)(unsafe.Add(a, uint32(b+8)))
	E = gh
	goto cr
cp:
	cn = 1879048193
	goto cq
I:
	aZ = e + 8
	gi = *(*int32)(unsafe.Add(a, uint32(aZ)))
	co = E&-1677197313 | gi&1677197312
	*(*int32)(unsafe.Add(a, uint32(aZ))) = co
	af = co
	ag = aZ
	goto q
cs:
	*(*int32)(unsafe.Add(a, uint32(e))) = v | 131072
	af = E
	ag = v
	goto q
ah:
	gk = m.G1
	if gk == 2 {
		goto ct
	}
	ah = e
cu:
	gs = m.G1
	gt = m.G1
	if gt == 2 {
		goto cv
	}
	cr = 0
cw:
	if base.B2i32(gs == 0)|base.B2i32(cr == 0) != 0 {
		goto cx
	}
s:
	gL = m.G1
	if gL == 1 {
		ai = cp
		aj = e
		ak = cq
		al = ac
		am = 3
		goto e
	}
	goto b
ct:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 4
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	ah = gr
	goto cu
cy:
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = cs
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	ct = 4
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + ct
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = ah
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + ct
	goto s
cv:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 4
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	cr = gz
	goto cw
cx:
	cs = 0
	m.StepsLeft = d - 1
	Fn6846(m, ah, 3981, ah, cs)
	a = m.M
	d = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		goto cy
	}
	goto s
	goto s
}
func Fn5038(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, dn, do, dp, dq, dr, C, ds, dt, du, dv, dw, dx, dy, dz, dA int32
	var c, o, b2, U, at, r, s, b3, t, dB, dC, dD, dE, dF, dG, dH int32
	var d, dI, dJ, b4, au, ab, dK, b5, dL, b6, dM, av, dN, b7, bq, dO int32
	var dP, aw, dQ, b8, ax, ay, dR, b9, dS, V, br, dT, dU, ca, dV, az int32
	var dW, D, dX, dY, dZ, cb, d0, cc, d1, cd, ce, E, J, d2, cf, K int32
	var W, L, X, O, bs, d3, d4, d5, bt, d6, aA, aB, d7, d8, d9, ea int32
	var cg, aC, bu, aD, aE, aF, eb, ec, ac, ed, ee, ef, aG, aH, aI, aJ int32
	var aK, aL, eg, eh, ch, ad, aM, ei, ci, bv, ej, cj, ck, aN, ae, ek int32
	var aO, el, em, en, eo, ep, aP, eq, er, es, et, bw, cl, cm, cn, eu int32
	var ev, ew, ex, ey, ez, eA, bx, eB, eC, by, eD, aQ, aR, bz, aS, eE int32
	var co, eF, eG, aT, eH, eI, cp, cq, eJ, eK, cr, eL, cs, ct, eM, cu int32
	var cv, eN, eO, eP, eQ, eR, eS, aU, eT, eU, eV, cw, eW, aV, eX, eY int32
	var eZ, e0, v, q, cx, w, cy, x, y, z, e1, cz, aW, p, e2, e3 int32
	var cA, e4, cB, e5, aX, e6, e7, e8, e9, aY, fa, fb, fc, fd, aZ, fe int32
	var ff, fg, fh, af, fi, fj, fk, bA, fl, fm, a0, fn, fo, fp, cC, bB int32
	var fq, fr, a1, fs, ft, fu, cD, bC, fv, fw, a2, fx, fy, fz, A, F int32
	var cE, cF, cG, cH, cI, N, fA, cJ, cK, B, bD, u, bE, ag, fB, fC int32
	var fD, fE, fF, fG, fH, fI, a3, fJ, fK, fL, fM, fN, fO, fP, cL, fQ int32
	var cM, fR, a4, cN, a5, fS, cO, fT, fU, cP, fV, fW, fX, fY, fZ, f0 int32
	var cQ, f1, f2, f3, f4, f5, bF, f6, Y, cR, f7, a6, f8, f9, ga, gb int32
	var cS, a7, gc, bG, a8, P, Q, gd, cT, ge, bH, gf, gg, gh, gi, gj int32
	var bI, gk, gl, gm, ah, cU, cV, gn, gp, gq, gr, gs, gt, gu, cW, gv int32
	var cX, gw, a9, ba, gx, cY, bJ, gy, gz, R, gA, bK, cZ, gB, c0, c1 int32
	var gC, gD, gE, gF, gG, gH, bL, gI, gJ, gK, c2, gL, c3, bb, gM, c4 int32
	var gN, gO, gP, gQ, gR, bM, gS, gT, gU, S, bN, c5, gV, gW, gX, gY int32
	var gZ, g0, g1, bO, g2, g3, bc, bd, be, g4, c6, c7, g5, g6, bf, g7 int32
	var g8, g9, c8, ha, hb, bP, hc, c9, hd, he, da, db, hf, hg, hh, hi int32
	var hj, hk, bQ, hl, hm, hn, dc, ho, ai, hp, hq, hr, aj, bg, bR, bS int32
	var bT, bU, bV, bW, hs, ht, hu, dd, hv, de, bh, ak, bX, bi, bj, bk int32
	var bl, al, hw, hx, bm, hy, hz, Z, aa, am, an, ao, ap, aq, ar, hA int32
	var bY, hB, hC, hD, hE, hF, bn, hG, hH, hI, hJ, G, as, bo, df, hK int32
	var hL, hM, hN, hO, hP, hQ, bZ, hR, hS, dg, T, dh, hT, hU, hV, hW int32
	var hX, hY, di, dj, hZ, h0, h1, b0, h2, b1, h3, h4, dk, dl, h5, h6 int32
	var h7, h8, h9, ia, bp, ib, ic, id, ie, ig, e, f, g, h, i, j int32
	var k, l, n, ih, ii, ij, ik, il, im, H, in, io, ip int32
	var dm int64
	I = 0
	dn = m.G1
	if dn == 2 {
		goto s
	}
	c = l0
	o = l1
	b2 = I
	U = I
	at = I
	r = I
	s = I
	b3 = I
	t = I
t:
	dB = m.G1
	if dB == 2 {
		goto u
	}
	d = I
v:
	dI = m.G1
	if dI == 0 {
		goto w
	}
	au = b2
	ab = b3
x:
	dK = m.G1
	if dK == 0 {
		goto y
	}
	av = au
z:
	dN = m.G1
	b7 = 0
	if base.B2i32(dN == b7)|base.B2i32(d == b7) != 0 {
		goto A
	}
	aw = U
B:
	dQ = m.G1
	if aw != 0 {
		goto C
	}
	b8 = 1
D:
	if b8 == 0 {
		V = av
		br = aw
		goto E
	}
	ax = av
	ay = aw
e:
	dR = m.G1
	if dR == 0 {
		goto F
	}
	V = ax
	br = ay
E:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(d == 1) != 0 {
		goto G
	}
	az = br
H:
	dW = m.G1
	if dW == 0 {
		goto I
	}
	D = at
J:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(d == 2) != 0 {
		goto K
	}
	cb = V
L:
	d0 = m.G1
	if d0 == 0 {
		goto M
	}
	E = cb
	J = az
N:
	d2 = m.G1
	if d2 == 0 {
		goto O
	}
	cf = E
	K = s
	W = t
P:
	L = cf
	X = J
	O = D
	bs = r
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = m.G1
	if d3 == 0 {
		goto R
	}
	aA = X
	aB = bs
S:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(d == 3) != 0 {
		goto T
	}
U:
	d9 = m.G1
	if d9 == 0 {
		goto V
	}
	cg = L
	aC = aA
	bu = O
	aD = aB
	aE = K
	aF = W
W:
	eb = m.G1
	if eb == 0 {
		goto X
	}
	ac = cg
Y:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(d == 4) != 0 {
		goto Z
	}
aa:
	ef = m.G1
	if ef == 0 {
		bh = c
		ak = o
		bX = ac
		bi = aC
		bj = aD
		bk = aE
		bl = aF
		al = c + 12
		goto h
	}
	aG = ac
	aH = aC
	aI = bu
	aJ = aD
	aK = aE
	aL = aF
ab:
	eg = m.G1
	if eg == 0 {
		goto ac
	}
	aN = c
	ae = o
ad:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(d == 5) != 0 {
		goto ae
	}
	aV = aN
af:
	eX = m.G1
	if eX == 0 {
		goto ag
	}
ah:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(d == 6) != 0 {
		goto ai
	}
aj:
	e0 = m.G1
	if e0 == 0 {
		goto ak
	}
	v = aV
	q = ae
	cx = aG
	w = aH
	cy = aI
	x = aJ
	y = aK
	z = aL
al:
	e1 = m.G1
	if e1 == 0 {
		goto am
	}
	aW = cx
	p = cy
an:
	e2 = m.G1
	if e2 == 0 {
		goto ao
	}
	aX = aW
ap:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(d == 7) != 0 {
		goto aq
	}
ar:
	e8 = m.G1
	if e8 == 0 {
		goto as
	}
	aY = aX
at:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(d == 8) != 0 {
		goto au
	}
av:
	fc = m.G1
	if fc == 0 {
		goto aw
	}
	aZ = aY
ax:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(d == 9) != 0 {
		goto ay
	}
az:
	fg = m.G1
	if fg == 0 {
		goto aA
	}
	af = aZ
aB:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(d == 10) != 0 {
		goto aC
	}
aD:
	fk = m.G1
	if fk == 0 {
		bh = v
		ak = q
		bX = af
		bi = w
		bj = x
		bk = y
		bl = z
		al = p + 128
		goto h
	}
	bA = af
aE:
	fl = m.G1
	if fl == 0 {
		goto aF
	}
	a0 = v
aG:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(d == 11) != 0 {
		goto aH
	}
aI:
	fp = m.G1
	if fp == 0 {
		goto aJ
	}
	cC = a0
	bB = bA
aK:
	fq = m.G1
	if fq == 0 {
		goto aL
	}
	a1 = cC
aM:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(d == 12) != 0 {
		goto aN
	}
aO:
	fu = m.G1
	if fu == 0 {
		goto aP
	}
	cD = a1
	bC = bB
aQ:
	fv = m.G1
	if fv == 0 {
		goto aR
	}
	a2 = cD
aS:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(d == 13) != 0 {
		goto aT
	}
aU:
	fz = m.G1
	if fz == 0 {
		goto aV
	}
	A = a2
	F = q
	cE = bC
	cF = w
	cG = p
	cH = x
	cI = y
	N = z
aW:
	fA = m.G1
	if fA == 0 {
		goto aX
	}
	cJ = cE
	cK = cG
aY:
	B = cJ
	bD = cF
	u = cK
	bE = cH
	ag = cI
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(d == 14) != 0 {
		goto a0
	}
	Y = bD
a1:
	cR = 1
	f7 = m.G1
	if f7 != 0 {
		goto a2
	}
	a6 = base.B2i32(Y&cR == 0)
a3:
	f8 = m.G1
	if a6|f8 == 0 {
		a7 = Y >> (uint(cR) % 32)
		goto a4
	}
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(d == 15) != 0 {
		goto a5
	}
	cS = Y
a6:
	a7 = cS
a4:
	gc = m.G1
	if gc == 0 {
		goto a7
	}
	a8 = a7
	P = a6
	Q = ag
a8:
	gd = m.G1
	if Q != 0 {
		goto a9
	}
	cT = 1
ba:
	if cT != 0 {
		goto bb
	}
	bb = a8
bc:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(d == 17) != 0 {
		goto bd
	}
	ai = bb
be:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(d == 18) != 0 {
		goto bf
	}
bg:
	hr = m.G1
	if hr == 0 {
		goto bh
	}
	aj = A
	bg = F
	bR = B
	bS = ai
	bT = u
	bU = P
	bV = Q
	bW = N
bi:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(d == 19) != 0 {
		goto bj
	}
	dd = bR
bk:
	hv = m.G1
	if hv != 0 {
		goto bl
	}
	de = aj + 12
bm:
	bh = aj
	ak = bg
	bX = dd
	bi = bS
	bj = bU
	bk = bV
	bl = bW
	al = de
h:
	hw = m.G1
	if hw == 0 {
		goto bn
	}
	bm = bX
bo:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(d == 20) != 0 {
		goto bp
	}
bq:
	Z = bh
	aa = ak
	am = bm
	an = bi
	ao = al
	ap = bj
	aq = bk
	ar = bl
c:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(d == 21) != 0 {
		goto br
	}
f:
	ig = m.G1
	if ig == 0 {
		goto bs
	}
bt:
	m.StepsLeft = b
	return
s:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 36
	dr = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(C)))
	dt = *(*int32)(unsafe.Add(a, uint32(C)+8))
	du = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(C)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(C)+20))
	dx = *(*int32)(unsafe.Add(a, uint32(C)+24))
	dy = *(*int32)(unsafe.Add(a, uint32(C)+28))
	dz = *(*int32)(unsafe.Add(a, uint32(C)+32))
	dA = *(*int32)(unsafe.Add(a, uint32(C)+4))
	c = ds
	o = dA
	b2 = dt
	U = du
	at = dv
	r = dw
	s = dx
	b3 = dy
	t = dz
	goto t
a:
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = n
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 4
	im = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(H))) = e
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = l
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 36
	m.StepsLeft = b
	return
u:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	d = dH
	goto v
w:
	dJ = m.G0
	b4 = dJ - 16
	m.G0 = b4
	au = base.B2i32(c == 0)
	ab = b4
	goto x
y:
	if au != 0 {
		ax = au
		ay = U
		goto e
	}
	b5 = c & 3
	if b5 != 0 {
		ax = b5
		ay = U
		goto e
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	b6 = dL & 1
	if b6 != 0 {
		ax = b6
		ay = U
		goto e
	}
	dM = *(*int32)(unsafe.Add(a, uint32(o)))
	av = dM
	goto z
A:
	bq = 0
	m.StepsLeft = b - 1
	dO = Fn5014(m, c, 3028, bq, bq)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		e = c
		f = o
		g = av
		h = U
		i = at
		j = r
		k = s
		l = t
		n = bq
		goto a
	}
	aw = dO
	goto B
C:
	b8 = dQ
	goto D
F:
	b9 = o + 8
	dS = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = dS + 1
	goto f
G:
	m.StepsLeft = b - 1
	dU = Fn5818(m, V, c, 0)
	a = m.M
	b = m.StepsLeft
	ca = 1
	dV = m.G1
	if dV == ca {
		e = c
		f = o
		g = V
		h = br
		i = at
		j = r
		k = s
		l = t
		n = ca
		goto a
	}
	az = dU
	goto H
I:
	if az != 0 {
		goto f
	}
	D = 0
	goto J
K:
	m.StepsLeft = b - 1
	dY = Fn5821(m, V, c, 0)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		e = c
		f = o
		g = V
		h = az
		i = D
		j = r
		k = s
		l = t
		n = 2
		goto a
	}
	cb = dY
	goto L
M:
	cc = o + 4
	d1 = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = 1
	*(*int32)(unsafe.Add(a, uint32(cc))) = d1 + cd
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	E = ce&31 - cd
	J = ce
	goto N
O:
	switch E {
	case 0, 4:
		Z = c
		aa = o
		am = E
		an = J
		ao = D
		ap = r
		aq = s
		ar = t
		goto c
	default:
		aG = E
		aH = J
		aI = D
		aJ = r
		aK = s
		aL = t
		goto ab
	case 6:
	case 7:
		aj = c
		bg = o
		bR = E
		bS = J
		bT = D
		bU = r
		bV = s
		bW = t
		goto bi
	case 8:
		A = c
		F = o
		cE = E
		cF = J
		cG = D
		cH = r
		cI = s
		N = t
		goto aW
	case 10:
		v = c
		q = o
		cx = E
		w = J
		cy = D
		x = r
		y = s
		z = t
		goto al
	case 12:
		cg = E
		aC = J
		bu = D
		aD = r
		aE = s
		aF = t
		goto W
	}
	cf = 0
	K = c + 12
	W = c + 20
	goto P
R:
	if X&8192 == 0 {
		goto bu
	}
	if uint32(int32(uint32(X)>>15)&127) <= uint32(L) {
		Z = c
		aa = o
		am = L
		an = X
		ao = O
		ap = K
		aq = K
		ar = W
		goto c
	}
	bt = K
bv:
	d6 = *(*int32)(unsafe.Add(a, uint32(O+bt)))
	aA = d6
	aB = bt
	goto S
bu:
	d4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if d4 <= L {
		Z = c
		aa = o
		am = L
		an = X
		ao = O
		ap = bs
		aq = K
		ar = W
		goto c
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(W)))
	bt = d5
	goto bv
T:
	m.StepsLeft = b - 1
	Fn5038(m, aA, o)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		e = c
		f = o
		g = L
		h = aA
		i = O
		j = aB
		k = K
		l = W
		n = 3
		goto a
	}
	goto U
V:
	ea = *(*int32)(unsafe.Add(a, uint32(c)))
	L = L + 1
	X = ea
	O = O + 4
	bs = aB
	goto Q
X:
	ec = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ac = ec
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5038(m, ac, o)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		e = c
		f = o
		g = ac
		h = aC
		i = bu
		j = aD
		k = aE
		l = aF
		n = 4
		goto a
	}
	goto aa
ac:
	eh = *(*int32)(unsafe.Add(a, _consts[67]))
	if c == 0 {
		goto i
	}
	if c&3 != 0 {
		goto i
	}
	ad = c + 4
d:
	aM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aM == 0 {
		goto bw
	}
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	if ei&8220 != 0 {
		goto bx
	}
	cj = aM
by:
	ck = cj
bz:
	aN = ck
	ae = eh
	goto ad
i:
	switch c {
	case 0:
		ad = 18652948
		goto d
	default:
	case 2:
		goto bA
	case 6:
		goto bB
	}
	if c&1 != 0 {
		goto bC
	}
	ch = 18654428
bD:
	ad = ch
	goto d
bB:
	ad = 18652944
	goto d
bA:
	ad = 18652940
	goto d
bC:
	ch = 18652876
	goto bD
bw:
	ck = 0
	goto bz
bx:
	ci = aM
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ci+20)))
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(bv))))
	if ej&8220 != 0 {
		ci = bv
		goto bE
	}
	cj = bv
	goto by
ae:
	aO = 0
	el = m.G1
	if el == 2 {
		goto bF
	}
	bw = aN
	cl = aO
	cm = aO
	cn = aO
bG:
	eu = m.G1
	if eu == 2 {
		goto bH
	}
	bx = aO
bI:
	eB = m.G1
	if eB == 0 {
		goto bJ
	}
	aQ = bw
	aR = cl
	bz = cm
	aS = cn
bK:
	eE = m.G1
	co = 0
	if base.B2i32(eE == co)|base.B2i32(bx == co) != 0 {
		goto bL
	}
	aT = aQ
bM:
	eH = m.G1
	eI = m.G1
	if eI != 0 {
		goto bN
	}
	cp = base.B2i32(aT == 2)
bO:
	if cp != 0 {
		goto bP
	}
	cq = 1
bQ:
	if cq != 0 {
		goto bR
	}
	ct = aR
bS:
	eM = m.G1
	if eM == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eW = m.G1
	if eW == 1 {
		e = aN
		f = ae
		g = aG
		h = aH
		i = aI
		j = aJ
		k = aK
		l = aL
		n = 5
		goto a
	}
	aV = cw
	goto af
bF:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 16
	ep = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(aP)))
	er = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	es = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	et = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	bw = eq
	cl = et
	cm = er
	cn = es
	goto bG
k:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = cv
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = cu
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = aS
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 16
	cw = 0
	goto j
bH:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	bx = eA
	goto bI
bJ:
	eC = m.G0
	by = eC - 16
	m.G0 = by
	m.StepsLeft = b - 1
	eD = Fn4409(m, bw)
	a = m.M
	b = m.StepsLeft
	aQ = eD
	aR = 2
	bz = by
	aS = by + 15
	goto bK
bL:
	m.StepsLeft = b - 1
	eF = Fn6783(m, aQ, aS, 3956)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		cu = aQ
		cv = 0
		goto k
	}
	aT = eF
	goto bM
bN:
	cp = aS
	goto bO
bP:
	cq = eH
	goto bQ
bR:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(bx == 1) != 0 {
		goto bU
	}
	cs = aR
bV:
	ct = cs
	goto bS
bU:
	m.StepsLeft = b - 1
	eK = Fn5914(m, aT)
	a = m.M
	b = m.StepsLeft
	cr = 1
	eL = m.G1
	if eL == cr {
		cu = aT
		cv = cr
		goto k
	}
	cs = eK
	goto bV
bT:
	m.G0 = bz + 16
	cw = ct
	goto j
ag:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aV
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn2345(m, ae, 16795288, ab)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		e = aV
		f = ae
		g = aG
		h = aH
		i = aI
		j = aJ
		k = aK
		l = aL
		n = 6
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	cz = *(*int32)(unsafe.Add(a, uint32(v+12)))
	aW = base.B2i32(cz == 0)
	p = cz
	goto an
ao:
	if aW != 0 {
		bA = aW
		goto aE
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(p - -64)))
	cA = e3 & -3
	if cA != 0 {
		cC = v
		bB = cA
		goto aK
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(p+144)))
	cB = e4 & -3
	if cB != 0 {
		cD = v
		bC = cB
		goto aQ
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(p+24)))
	aX = e5
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5038(m, aX, q)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		e = v
		f = q
		g = aX
		h = w
		i = p
		j = x
		k = y
		l = z
		n = 7
		goto a
	}
	goto ar
as:
	e9 = *(*int32)(unsafe.Add(a, uint32(p+80)))
	aY = e9
	goto at
au:
	m.StepsLeft = b - 1
	Fn5038(m, aY, q)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		e = v
		f = q
		g = aY
		h = w
		i = p
		j = x
		k = y
		l = z
		n = 8
		goto a
	}
	goto av
aw:
	fd = *(*int32)(unsafe.Add(a, uint32(p+120)))
	aZ = fd
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn5038(m, aZ, q)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		e = v
		f = q
		g = aZ
		h = w
		i = p
		j = x
		k = y
		l = z
		n = 9
		goto a
	}
	goto az
aA:
	fh = *(*int32)(unsafe.Add(a, uint32(p+108)))
	af = fh
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn5038(m, af, q)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		e = v
		f = q
		g = af
		h = w
		i = p
		j = x
		k = y
		l = z
		n = 10
		goto a
	}
	goto aD
aF:
	fm = *(*int32)(unsafe.Add(a, _consts[67]))
	a0 = fm
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn2345(m, a0, 16898305, 0)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		e = a0
		f = q
		g = bA
		h = w
		i = p
		j = x
		k = y
		l = z
		n = 11
		goto a
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	fr = *(*int32)(unsafe.Add(a, _consts[67]))
	a1 = fr
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn2345(m, a1, 16898266, 0)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		e = a1
		f = q
		g = bB
		h = w
		i = p
		j = x
		k = y
		l = z
		n = 12
		goto a
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	fw = *(*int32)(unsafe.Add(a, _consts[67]))
	a2 = fw
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn2345(m, a2, 16878670, 0)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		e = a2
		f = q
		g = bC
		h = w
		i = p
		j = x
		k = y
		l = z
		n = 13
		goto a
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	cJ = 1
	cK = 1073741824
	goto aY
a0:
	fC = m.G1
	if fC == 2 {
		goto bW
	}
	a3 = A
bX:
	fJ = m.G1
	if fJ == 2 {
		goto bY
	}
	cL = 0
bZ:
	fQ = m.G1
	if fQ == 0 {
		goto b0
	}
	a5 = a3
b1:
	fS = m.G1
	cO = 0
	if base.B2i32(fS == cO)|base.B2i32(cL == cO) != 0 {
		goto b2
	}
	cP = a5
b3:
	fV = m.G1
	if fV == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	f6 = m.G1
	if f6 == 1 {
		e = A
		f = F
		g = B
		h = bD
		i = u
		j = bE
		k = ag
		l = N
		n = 14
		goto a
	}
	Y = bF
	goto a1
bW:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	a3 = fI
	goto bX
b5:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = 0
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	cQ = 4
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + cQ
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = a5
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + cQ
	bF = 0
	goto g
bY:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 4
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	cL = fP
	goto bZ
b0:
	cM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if cM&1040384 != 0 {
		goto b6
	}
	fR = *(*int32)(unsafe.Add(a, uint32(a3+16)))
	a4 = fR
b7:
	if 0 <= a4+1073741824 {
		goto b8
	}
	a5 = a4
	goto b1
b6:
	a4 = int32(uint32(cM)>>13) & 127
	goto b7
b8:
	cN = 1
	bF = a4<<(uint(cN)%32) | cN
	goto g
b2:
	m.StepsLeft = b - 1
	fT = Fn1621(m, a5)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		goto b5
	}
	cP = fT
	goto b3
b4:
	bF = cP
	goto g
a2:
	a6 = bE
	goto a3
a5:
	m.StepsLeft = b - 1
	ga = Fn4254(m, Y)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		e = A
		f = F
		g = B
		h = Y
		i = u
		j = a6
		k = ag
		l = N
		n = 15
		goto a
	}
	cS = ga
	goto a6
a7:
	bG = u - 1073741824
	if a7 <= bG {
		Z = A
		aa = F
		am = B
		an = a7
		ao = u
		ap = bG
		aq = ag
		ar = N
		goto c
	}
	a8 = B
	P = bG
	Q = base.B2i32(0 <= u)
	goto a8
a9:
	cT = gd
	goto ba
bb:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(d == 16) != 0 {
		goto b9
	}
	c3 = a8
ca:
	bb = c3
	goto bc
b9:
	bH = 0
	gf = m.G1
	if gf == 2 {
		goto cb
	}
	ah = P
	cU = bH
	cV = bH
cc:
	gn = m.G1
	if gn == 2 {
		goto cd
	}
	cW = bH
ce:
	gv = m.G1
	if gv == 0 {
		goto cf
	}
	a9 = cU
	ba = cV
cg:
	gx = m.G1
	cY = 0
	if base.B2i32(gx == cY)|base.B2i32(cW == cY) != 0 {
		goto ch
	}
	R = a9
ci:
	gA = m.G1
	if gA == 0 {
		goto cj
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gL = m.G1
	if gL == 1 {
		e = A
		f = F
		g = B
		h = a8
		i = u
		j = P
		k = Q
		l = N
		n = 16
		goto a
	}
	c3 = c2
	goto ca
cb:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 12
	gj = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(gj)))
	gk = *(*int32)(unsafe.Add(a, uint32(bI)))
	gl = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	ah = gk
	cU = gl
	cV = gm
	goto cc
ck:
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = 0
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 4
	gH = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ah
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = ba
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 12
	c2 = 0
	goto l
cd:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	cW = gu
	goto ce
cf:
	cX = ah >> 31
	gw = *(*int32)(unsafe.Add(a, _consts[32]))
	a9 = gw
	ba = cX ^ ah - cX
	goto cg
ch:
	bJ = 1
	m.StepsLeft = b - 1
	gy = Fn1604(m, a9, bJ, bJ)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == bJ {
		goto ck
	}
	R = gy
	goto ci
cj:
	bK = *(*int32)(unsafe.Add(a, uint32(R)))
	if bK&16384 != 0 {
		goto cl
	}
	gB = *(*int32)(unsafe.Add(a, uint32(R+16)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = ba
	c0 = bK
	c1 = 1
cm:
	*(*int32)(unsafe.Add(a, uint32(R+12))) = c1
	if ah < 0 {
		goto cn
	}
co:
	c2 = R
	goto l
cl:
	cZ = bK&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(R))) = cZ
	c0 = cZ
	c1 = ba
	goto cm
cn:
	*(*int32)(unsafe.Add(a, uint32(R))) = c0 & -8193
	goto co
bd:
	c4 = 0
	gN = m.G1
	if gN == 2 {
		goto cp
	}
	S = A
	bN = bb
	c5 = c4
cq:
	gV = m.G1
	if gV == 2 {
		goto cr
	}
	bO = c4
cs:
	g2 = m.G1
	if g2 == 0 {
		goto ct
	}
	bd = bN
	be = c5
cu:
	g4 = m.G1
	c6 = 0
	if base.B2i32(g4 == c6)|base.B2i32(bO == c6) != 0 {
		goto cv
	}
	bf = bd
cw:
	g7 = m.G1
	if g7 == 0 {
		goto cx
	}
	bP = bf
cy:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(bO == 1) != 0 {
		goto cz
	}
cA:
	he = m.G1
	if he == 0 {
		goto cB
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ho = m.G1
	if ho == 1 {
		e = A
		f = F
		g = B
		h = bb
		i = u
		j = P
		k = Q
		l = N
		n = 17
		goto a
	}
	ai = dc
	goto be
cp:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 12
	gR = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(bM)))
	gT = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	S = gS
	bN = gU
	c5 = gT
	goto cq
n:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = db
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 4
	hk = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = S
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = da
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = be
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 12
	dc = 0
	goto m
cr:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	bO = g1
	goto cs
ct:
	g3 = m.G0
	bc = g3 - 16
	m.G0 = bc
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = bN
	bd = bc + 12
	be = bc
	goto cu
cv:
	c7 = 0
	m.StepsLeft = b - 1
	g5 = Fn6245(m, S, bd, c7)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		da = bd
		db = c7
		goto n
	}
	bf = g5
	goto cw
cx:
	if !(0 <= bf) {
		hb = *(*int32)(unsafe.Add(a, uint32(be)+12))
		bP = hb
		goto cy
	}
	g8 = int32(*(*uint16)(unsafe.Add(a, uint32(S)+1)))
	if g8&4064 != 0 {
		goto cC
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(S+20)))
	c8 = g9
cD:
	ha = *(*int32)(unsafe.Add(a, uint32(c8+bf<<2)))
	m.G0 = be + 16
	dc = ha
	goto m
cC:
	c8 = S + 16
	goto cD
cz:
	m.StepsLeft = b - 1
	Fn6246(m, S, bP)
	a = m.M
	b = m.StepsLeft
	c9 = 1
	hd = m.G1
	if hd == c9 {
		da = bP
		db = c9
		goto n
	}
	goto cA
cB:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	m.StepsLeft = b - 1
	Fn5038(m, ai, F)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		e = A
		f = F
		g = B
		h = ai
		i = u
		j = P
		k = Q
		l = N
		n = 18
		goto a
	}
	goto bg
bh:
	B = B + 2
	bD = ai
	u = u + 1
	bE = P
	ag = Q
	goto aZ
bj:
	m.StepsLeft = b - 1
	ht = Fn3085(m, aj, 3040, bg)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		e = aj
		f = bg
		g = bR
		h = bS
		i = bT
		j = bU
		k = bV
		l = bW
		n = 19
		goto a
	}
	dd = ht
	goto bk
bl:
	de = bT
	goto bm
bn:
	hx = *(*int32)(unsafe.Add(a, uint32(al)))
	bm = hx
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn5038(m, bm, ak)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		e = bh
		f = ak
		g = bm
		h = bi
		i = al
		j = bj
		k = bk
		l = bl
		n = 20
		goto a
	}
	goto bq
br:
	bY = 0
	hB = m.G1
	if hB == 2 {
		goto cE
	}
	G = Z
	as = 3041
	bo = aa
	df = bY
cF:
	hK = m.G1
	if hK == 2 {
		goto cG
	}
	bZ = bY
cH:
	hR = m.G1
	if hR == 0 {
		goto cI
	}
	T = df
	dh = bY
cJ:
	hT = m.G1
	if hT == 0 {
		goto cK
	}
cL:
	hY = m.G1
	di = 0
	if base.B2i32(hY == di)|base.B2i32(bZ == di) != 0 {
		goto cM
	}
cN:
	h0 = m.G1
	if h0 == 0 {
		goto o
	}
p:
	h1 = m.G1
	if h1 == 0 {
		goto cO
	}
	b0 = as
cP:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(bZ == 1) != 0 {
		goto cQ
	}
o:
	h4 = m.G1
	if h4 == 0 {
		goto cR
	}
q:
	ie = m.G1
	if ie == 1 {
		e = Z
		f = aa
		g = am
		h = an
		i = ao
		j = ap
		k = aq
		l = ar
		n = 21
		goto a
	}
	goto f
cE:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 16
	hF = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(hF)))
	hG = *(*int32)(unsafe.Add(a, uint32(bn)))
	hH = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	hJ = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	G = hG
	as = hH
	bo = hI
	df = hJ
	goto cF
r:
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = dl
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 4
	ia = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = G
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = T
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 16
	goto q
cG:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 4
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	bZ = hQ
	goto cH
cI:
	hS = m.G0
	dg = hS - 16
	m.G0 = dg
	T = dg
	dh = base.B2i32(G == 0)
	goto cJ
cK:
	if dh != 0 {
		goto b
	}
	if G&3 != 0 {
		goto b
	}
	hU = *(*int32)(unsafe.Add(a, uint32(G)))
	if hU&30 != 2 {
		goto b
	}
	dm = *(*int64)(unsafe.Add(a, uint32(G+80)))
	if dm == 0 {
		goto cS
	}
	m.StepsLeft = b - 1
	hX = Fn1751(m, dm)
	a = m.M
	b = m.StepsLeft
	if hX == 0 {
		goto p
	}
b:
	goto cL
cS:
	hV = *(*int32)(unsafe.Add(a, _consts[40]))
	if hV != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	hW = Fn4992(m)
	a = m.M
	b = m.StepsLeft
	if hW != 0 {
		goto b
	}
	goto p
cM:
	dj = 1
	m.StepsLeft = b - 1
	Fn6846(m, G, as, bo, dj)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == dj {
		dk = as
		dl = 0
		goto r
	}
	goto cN
cO:
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = G
	b0 = T + 4
	goto cP
cQ:
	b1 = 1
	m.StepsLeft = b - 1
	Fn6846(m, G, 3984, b0, b1)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == b1 {
		dk = b0
		dl = b1
		goto r
	}
	goto o
cR:
	m.G0 = T + 16
	goto q
bs:
	m.G0 = ab + 16
	goto bt
}
func Fn5409(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	p := m.StepsLeft
	a := m.M
	var q, aW, x, t, aX, ah, C, e, ai, aj, aY, u, J, K, D, ak int32
	var f, aZ, al, r, am, g, an, a0, ao, ap, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, a1, L, N, h, d, a2, a3, v, O, P, Q, i int32
	var a4, a5, a6, a7, a8, a9, s, E, F, aA, R, aB, aC, aD, S, y int32
	var A, ba, T, U, V, aE, W, X, aF, bb, aG, aH, aI, w, G, H int32
	var I, Y, aJ, aK, aL, Z, z, B, bc, aa, ab, ac, aM, ad, ae, aN int32
	var aO, bd, af, aP, aQ, aR, be, j, l, n, o, aS, aT, aU, ag, aV int32
	var b, c, bf, k int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int64
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int64
	q = 0
	aW = m.G0
	x = aW - 16
	m.G0 = x
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t == l1 {
		goto l
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aX != 92 {
		goto l
	}
	ah = 1
	C = t + ah
	if C == l1 {
		goto f
	}
	e = t + 2
	ai = 9
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	switch aj - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7:
		s = C
		E = q
		F = q
		goto g
	default:
	case 19:
		goto D
	case 29:
		al = e
		r = C
		am = ah
		g = q
		goto m
	case 44:
		aw = e
		ax = aj
		goto n
	case 49:
		as = e
		at = 7
		goto o
	case 51:
		u = e
		goto p
	case 53:
		au = e
		av = 27
		goto q
	case 54:
		ao = e
		ap = 12
		goto r
	case 62:
		ay = e
		az = 10
		goto s
	case 66:
		goto E
	case 68:
		b = ai
		c = e
		goto a
	case 70:
		aq = e
		ar = 11
		goto t
	case 72:
		w = e
		G = C
		H = q
		I = q
		goto h
	}
j:
	a9 = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(l2)+23)) = a9
	bx = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = bx
	by = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = by
	bz = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bz
	k = -1
b:
	m.G0 = x + 16
	m.StepsLeft = p
	return k
f:
	bf = int32(*(*uint16)(unsafe.Add(a, _consts[72])))
	*(*uint16)(unsafe.Add(a, uint32(l2)+24)) = uint16(bf)
	bH = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = bH
	bI = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bJ
	k = -1
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	k = b
	goto b
u:
	if aU != 0 {
		goto F
	}
	aV = ag
G:
	b = aV
	c = aT
	goto a
c:
	if o != 0 {
		goto H
	}
	aS = j
I:
	aT = l
	aU = n
	ag = aS
	goto u
J:
	j = 13
	l = h
	n = d
	o = g
	goto c
K:
	j = 12
	l = h
	n = d
	o = g
	goto c
L:
	j = 11
	l = h
	n = d
	o = g
	goto c
M:
	j = 7
	l = h
	n = d
	o = g
	goto c
N:
	j = 27
	l = h
	n = d
	o = g
	goto c
v:
	if uint32(af) < 256 {
		j = af
		l = aR
		n = aP
		o = aQ
		goto c
	}
	be = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = be
	bF = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bF
	bG = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bG
	k = -1
	goto b
h:
	if uint32(G+3) <= uint32(l1) {
		goto O
	}
	Y = l1 - w
P:
	aJ = x + 12
	aK = 0
	if Y == aK {
		goto Q
	}
	Z = Y
	z = w
	B = aK
w:
	p--
	if p < 0 {
		p = base.StepsOut(m, p)
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(bc)+uint32(_consts[79]))))
	if aa == -1 {
		ad = z
		ae = B
		goto x
	}
	if 15 < aa {
		ad = z
		ae = B
		goto x
	}
	ab = z + 1
	ac = B<<4 + aa
	if Z < 0 {
		z = ab
		B = ac
		goto w
	}
	aM = Z - 1
	if aM != 0 {
		Z = aM
		z = ab
		B = ac
		goto w
	}
	ad = ab
	ae = ac
x:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ad - w
	aN = ae
R:
	aO = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if aO == 0 {
		goto S
	}
	af = aN
	aP = H
	aQ = I
	aR = aO + w
	goto v
y:
	bA = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(l2)+14)) = bA
	bB = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bB
	bC = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bC
	k = -1
	goto b
z:
	aT = aH + 1
	aU = aI
	ag = aG & 31
	goto u
T:
	j = 10
	l = h
	n = d
	o = g
	goto c
U:
	j = 92
	l = h
	n = d
	o = g
	goto c
g:
	aA = 3
	if uint32(s+aA) <= uint32(l1) {
		goto V
	}
	R = l1 - s
W:
	aB = x + 12
	aC = 0
	if R == aC {
		goto X
	}
	S = R
	y = s
	A = aC
A:
	p--
	if p < 0 {
		p = base.StepsOut(m, p)
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	T = int32(*(*int8)(unsafe.Add(a, uint32(ba)+uint32(_consts[79]))))
	if T == -1 {
		W = y
		X = A
		goto B
	}
	if 7 < T {
		W = y
		X = A
		goto B
	}
	U = y + 1
	V = A<<3 + T
	if S < 0 {
		y = U
		A = V
		goto A
	}
	aE = S - 1
	if aE != 0 {
		S = aE
		y = U
		A = V
		goto A
	}
	W = U
	X = V
B:
	*(*int32)(unsafe.Add(a, uint32(aB))) = W - s
	aF = X
Y:
	bb = *(*int32)(unsafe.Add(a, uint32(x)+12))
	af = aF
	aP = E
	aQ = F
	aR = s + bb
	goto v
i:
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	*(*uint8)(unsafe.Add(a, uint32(l2)+24)) = uint8(a8)
	bu = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bw
	k = -1
	goto b
d:
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	*(*uint8)(unsafe.Add(a, uint32(l2)+24)) = uint8(a7)
	br = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = br
	bs = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bt
	k = -1
	goto b
k:
	bo = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(l2)+14)) = bo
	bp = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bq
	k = -1
	goto b
Z:
	j = L
	l = r + 3
	n = 1
	o = g
	goto c
e:
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	*(*uint8)(unsafe.Add(a, uint32(l2)+24)) = uint8(a6)
	bl = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = bl
	bm = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bn
	k = -1
	goto b
aa:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if a1 != 45 {
		goto k
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(an))))
	if L < 0 {
		goto k
	}
	if L != 92 {
		goto Z
	}
	N = r + 3
	if N == l1 {
		goto f
	}
	h = r + 4
	d = 1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(r+3))))
	switch a2 - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7:
		s = N
		E = d
		F = g
		goto g
	default:
		goto j
	case 19:
		goto ab
	case 29:
		goto y
	case 44:
		goto U
	case 49:
		goto M
	case 51:
		v = h
		goto C
	case 53:
		goto N
	case 54:
		goto K
	case 62:
		goto T
	case 66:
		goto J
	case 68:
		j = 9
		l = h
		n = d
		o = g
		goto c
	case 70:
		goto L
	case 72:
		w = h
		G = N
		H = d
		I = g
		goto h
	}
s:
	b = az
	c = ay
	goto a
n:
	b = ax
	c = aw
	goto a
q:
	b = av
	c = au
	goto a
o:
	b = at
	c = as
	goto a
t:
	b = ar
	c = aq
	goto a
r:
	b = ap
	c = ao
	goto a
E:
	b = 13
	c = e
	goto a
ac:
	if l1 == f {
		goto d
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if a0 == 45 {
		goto e
	}
	goto d
m:
	an = r + 2
	if uint32(an) < uint32(l1) {
		goto aa
	}
	goto k
p:
	if uint32(l1) <= uint32(u) {
		goto i
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if J < 0 {
		goto i
	}
	if J != 92 {
		aG = J
		aH = u
		aI = q
		goto z
	}
	K = 1
	D = u + K
	if D == l1 {
		goto f
	}
	ak = 1
	f = u + 2
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(u+ak))))
	switch aZ - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7:
		s = D
		E = q
		F = K
		goto g
	default:
		goto j
	case 19:
		goto ac
	case 29:
		al = f
		r = D
		am = 0
		g = ak
		goto m
	case 44:
		ay = f
		az = 28
		goto s
	case 49:
		au = f
		av = 7
		goto q
	case 51:
		goto e
	case 53:
		aw = f
		ax = 27
		goto n
	case 54:
		aq = f
		ar = 12
		goto t
	case 62:
		goto ad
	case 66:
		ao = f
		ap = 13
		goto r
	case 68:
		b = ai
		c = f
		goto a
	case 70:
		as = f
		at = 11
		goto o
	case 72:
		w = f
		G = D
		H = q
		I = K
		goto h
	}
D:
	if l1 == e {
		goto d
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(t+2))))
	if aY != 45 {
		goto d
	}
	u = t + 3
	goto p
l:
	bg = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(l2)+30)) = bg
	bh = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bk
	k = -1
	goto b
ad:
	b = 10
	c = f
	goto a
C:
	if am == 0 {
		goto e
	}
	if uint32(l1) <= uint32(v) {
		goto i
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if O < 0 {
		goto i
	}
	if O != 92 {
		aG = O
		aH = v
		aI = d
		goto z
	}
	P = v + 1
	if P == l1 {
		goto f
	}
	Q = 1
	i = v + 2
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(v+Q))))
	switch a4 - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7:
		s = P
		E = d
		F = Q
		goto g
	default:
		goto j
	case 19:
		goto ae
	case 29:
		goto y
	case 44:
		goto af
	case 49:
		goto ag
	case 51:
		goto e
	case 53:
		goto ah
	case 54:
		goto ai
	case 62:
		goto aj
	case 66:
		goto ak
	case 68:
		b = 137
		c = i
		goto a
	case 70:
		goto al
	case 72:
		w = i
		G = P
		H = d
		I = Q
		goto h
	}
ab:
	if l1 == h {
		goto d
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(r+4))))
	if a3 != 45 {
		goto d
	}
	v = r + 5
	goto C
ae:
	if l1 == i {
		goto d
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if a5 != 45 {
		goto d
	}
	goto e
ak:
	b = 141
	c = i
	goto a
ai:
	b = 140
	c = i
	goto a
al:
	b = 139
	c = i
	goto a
ag:
	b = 135
	c = i
	goto a
ah:
	b = 155
	c = i
	goto a
af:
	b = 156
	c = i
	goto a
aj:
	b = 138
	c = i
	goto a
V:
	R = aA
	goto W
X:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD
	aF = aD
	goto Y
O:
	Y = 2
	goto P
Q:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL
	aN = aL
	goto R
S:
	bd = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(l2)+15)) = bd
	bD = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bD
	bE = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bE
	k = -1
	goto b
H:
	aS = j & 31
	goto I
F:
	aV = ag | 128
	goto G
}
func Fn5569(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, cS, cT, cU, cV, cW, d, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, c8, c9, da, db, dc, dd, de, df, dg, aJ, c, k, bw, bx int32
	var by, bz, bA, aK, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, dh int32
	var di, dj, dk, dl, dm, dn, l, do, dp, aL, dq, dr, ds, dt, du, dv int32
	var dw, dx, dy, aM, Y, F, dz, dA, h, aN, bM, v, j, Z, aa, ab int32
	var ac, ad, ae, af, ag, aO, aP, dB, ah, dC, ai, dD, aj, dE, bN, ak int32
	var dF, aQ, A, bO, bP, bQ, bR, aR, bS, bT, bU, aS, bV, bW, dG, G int32
	var aT, bX, bY, al, H, aU, aV, dH, bZ, b0, dI, dJ, dK, dL, dM, b1 int32
	var dN, dO, am, b2, dP, dQ, dR, dS, dT, dU, dV, b3, dW, dX, aW, dY int32
	var b4, aX, dZ, d0, b5, d1, d2, d3, d4, d5, d6, d7, b6, d8, d9, ea int32
	var b7, eb, i, ec, I, ed, aY, ee, ef, eg, eh, ei, b8, ej, ek, an int32
	var b9, el, em, en, eo, ep, eq, er, ca, es, et, aZ, eu, cb, a0, ev int32
	var ew, cc, ex, ey, ez, eA, eB, eC, eD, cd, eE, eF, eG, ce, cf, eH int32
	var g, eI, eJ, eK, ao, eL, ap, aq, J, ar, eM, eN, eO, cg, eP, eQ int32
	var as, eR, ch, ci, K, a1, eS, at, eT, eU, eV, cj, eW, B, L, eX int32
	var eY, a2, N, C, ck, cl, cm, cn, a3, a4, O, eZ, co, e0, w, au int32
	var e1, cp, e2, e3, cq, e4, a5, e5, cr, av, aw, e6, P, e7, e8, e9 int32
	var fa, fb, x, fc, fd, fe, ff, fg, fh, fi, a6, Q, a7, cs, ct, ax int32
	var ay, fj, fk, fl, fm, fn, fo, fp, az, fq, fr, cu, aA, aB, fs, ft int32
	var aC, fu, cv, cw, fv, fw, R, fx, cx, aD, fy, cy, fz, cz, fA, D int32
	var fB, cA, fC, cB, a8, a9, fD, fE, fF, ba, fG, bb, bc, bd, be, bf int32
	var fH, fI, fJ, fK, fL, fM, y, fN, fO, fP, cC, fQ, cD, z, cE, fR int32
	var cF, fS, fT, bg, bh, bi, E, aE, fU, fV, fW, S, fX, aF, fY, T int32
	var aG, bj, fZ, bk, bl, bm, f0, bn, f1, cG, cH, cI, bo, bp, U, V int32
	var f2, cJ, f3, f4, aH, f5, aI, W, X, f6, cK, f7, cL, f8, cM, cN int32
	var bq, br, cO, bs, f9, cP, cQ, cR, ga, bt, bu, bv, gb, gc, gd, ge int32
	var gf, gg, gh, n, o, p, q, r, s, t, u, gi, gj, gk, gl, gm int32
	var gn, e, gp, gq, gr int32
	_, _ = gc, gf
	f = 0
	cS = m.G1
	if cS == 2 {
		goto p
	}
	aJ = l0
	c = l1
	k = l2
	bw = f
	bx = f
	by = f
	bz = f
	bA = f
	aK = f
	bB = f
	bC = f
	bD = f
	bE = f
	bF = f
	bG = f
	bH = f
	bI = f
	bJ = f
	bK = f
	bL = f
q:
	dh = m.G1
	if dh == 2 {
		goto r
	}
	l = f
s:
	do = m.G1
	if do == 0 {
		goto t
	}
	h = aJ
	aN = bw
	bM = bx
	v = by
	j = bz
	Z = bA
	aa = bB
	ab = bC
	ac = bD
	ad = bE
	ae = bF
	af = bG
	ag = bH
	aO = bI
	aP = bJ
u:
	dB = m.G1
	if dB == 0 {
		goto v
	}
	al = aN
	H = bM
	aU = bK
	aV = bL
w:
	dH = m.G1
	bZ = 0
	if base.B2i32(dH == bZ)|base.B2i32(l == bZ) != 0 {
		goto x
	}
	i = aK
y:
	ec = m.G1
	if ec != 0 {
		goto z
	}
	I = i + 16
A:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(l == 1) != 0 {
		goto B
	}
	g = Z
C:
	eI = m.G1
	if eI == 0 {
		goto D
	}
	aq = h
	J = I
	ar = H
E:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(l == 2) != 0 {
		goto F
	}
	cg = aq
G:
	eP = m.G1
	if eP == 0 {
		goto H
	}
	as = cg
I:
	eR = m.G1
	if as != 0 {
		goto J
	}
	ch = 1
K:
	if ch == 0 {
		a3 = as
		a4 = J
		O = ar
		goto f
	}
	ci = as
	K = J
	a1 = ar
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = m.G1
	if eS == 0 {
		goto M
	}
	at = ci
N:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(l == 3) != 0 {
		goto O
	}
	cj = at
P:
	eW = m.G1
	if eW == 0 {
		goto Q
	}
	cl = cj
	cm = K
	cn = a1
R:
	a3 = cl
	a4 = cm
	O = cn
f:
	eZ = m.G1
	if eZ == 0 {
		goto S
	}
	w = a3
	au = a4
T:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(l == 4) != 0 {
		goto U
	}
	cq = au
V:
	e4 = m.G1
	if e4 != 0 {
		goto W
	}
	a5 = base.B2i32(1023 < uint32(w))
X:
	e5 = m.G1
	if e5 == 0 {
		goto Y
	}
	av = a5
	aw = v
Z:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(l == 5) != 0 {
		goto aa
	}
	cD = av
ab:
	z = cD
	cE = aw
ac:
	fR = m.G1
	if fR == 0 {
		goto ad
	}
	bi = w
	E = O
	aE = cE
ae:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(l == 6) != 0 {
		goto af
	}
	S = bi
ag:
	fX = m.G1
	if fX != 0 {
		goto ah
	}
	aF = base.B2i32(k == 0)
ai:
	fY = m.G1
	if fY == 0 {
		goto aj
	}
ak:
	T = S
	aG = z
	bj = E
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fZ = m.G1
	if fZ == 0 {
		goto am
	}
	bp = T
	U = aG
	V = bj
an:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(l == 7) != 0 {
		goto ao
	}
	aH = bp
ap:
	f5 = m.G1
	if base.B2i32(f5 == 0)&base.B2i32(1 < aH) != 0 {
		T = aH
		aG = U
		bj = V
		goto al
	}
	aI = aH
	W = U
	X = V
d:
	f6 = m.G1
	if f6 == 0 {
		goto aq
	}
	bt = aI
	bu = aF
	bv = aE
ar:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(l == 8) != 0 {
		goto as
	}
at:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(l == 9) != 0 {
		goto au
	}
g:
	gh = m.G1
	if gh == 0 {
		goto av
	}
aw:
	m.StepsLeft = b
	return
p:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 80
	cW = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(d)))
	cY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	da = *(*int32)(unsafe.Add(a, uint32(d)+56))
	db = *(*int32)(unsafe.Add(a, uint32(d)+60))
	dc = *(*int32)(unsafe.Add(a, uint32(d)+64))
	dd = *(*int32)(unsafe.Add(a, uint32(d)+68))
	de = *(*int32)(unsafe.Add(a, uint32(d)+72))
	df = *(*int32)(unsafe.Add(a, uint32(d)+76))
	dg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = cX
	c = dg
	k = cY
	bw = cZ
	bx = c0
	by = c1
	bz = c2
	bA = c3
	aK = c4
	bB = c5
	bC = c6
	bD = c7
	bE = c8
	bF = c9
	bG = da
	bH = db
	bI = dc
	bJ = dd
	bK = de
	bL = df
	goto q
a:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = u
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 4
	gn = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = aO
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = aP
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = aU
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = aV
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 80
	m.StepsLeft = b
	return
r:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	l = dn
	goto s
t:
	dp = m.G0
	aL = dp - 16
	m.G0 = aL
	dq = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	dr = *(*int32)(unsafe.Add(a, uint32(c+60)))
	ds = *(*int32)(unsafe.Add(a, uint32(c+52)))
	dt = *(*int32)(unsafe.Add(a, uint32(c+48)))
	du = *(*int32)(unsafe.Add(a, uint32(c+44)))
	dv = *(*int32)(unsafe.Add(a, uint32(c+40)))
	dw = *(*int32)(unsafe.Add(a, uint32(c+28)))
	dx = *(*int32)(unsafe.Add(a, uint32(c+20)))
	dy = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aM = aJ - 1
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = aM + 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	dz = base.B2i32(F == 32)
	if F == 32 {
		aM = Y
		goto h
	}
	dA = base.B2i32(4294967290 < uint32(base.I32_extend8_s(F)-14))
	if 4294967290 < uint32(base.I32_extend8_s(F)-14) {
		aM = Y
		goto h
	}
	h = Y
	aN = base.B2i32(F == 0)
	bM = dA
	v = aL
	j = aL
	Z = dz
	aa = dq
	ab = dr
	ac = dt
	ad = dv
	ae = dw
	af = dx
	ag = dy
	aO = ds
	aP = du
	goto u
v:
	if aN != 0 {
		goto g
	}
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(c+20))) = ah
	*(*int32)(unsafe.Add(a, uint32(c+28))) = ah
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ah
	if h&3 == ah {
		A = h
		goto b
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if dC == 0 {
		goto ax
	}
	ai = h + 1
	if ai&3 == 0 {
		A = ai
		goto b
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if dD == 0 {
		G = ai
		goto c
	}
	aj = h + 2
	if aj&3 == 0 {
		A = aj
		goto b
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if dE == 0 {
		G = aj
		goto c
	}
	bN = 3
	ak = h + bN
	if ak&bN == 0 {
		A = ak
		goto b
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if dF == 0 {
		G = ak
		goto c
	}
	aQ = h + 4
	if aQ&3 != 0 {
		G = aQ
		goto c
	}
	A = aQ
b:
	bO = A - 5
	bP = A - 4
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = 4
	bR = bO + bQ
	aR = bP + bQ
	bS = *(*int32)(unsafe.Add(a, uint32(aR)))
	bT = -2139062144
	if (16843008-bS|bS)&bT == bT {
		bO = bR
		bP = aR
		goto ay
	}
	bU = bR
	aS = aR
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = 1
	bW = bU + bV
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if dG != 0 {
		bU = bW
		aS = aS + bV
		goto az
	}
	G = bW
c:
	aT = G - h
aA:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bY = base.B2i32(bX != 45)
	al = aT + bY
	H = aT
	aU = bX
	aV = bY
	goto w
ax:
	aT = 0
	goto aA
x:
	b0 = 0
	dI = m.G1
	if dI == 2 {
		goto aB
	}
	am = al
	b2 = b0
aC:
	dP = m.G1
	if dP == 2 {
		goto aD
	}
	b3 = b0
aE:
	dW = m.G1
	if dW == 0 {
		goto aF
	}
	aW = b2
aG:
	dY = m.G1
	b4 = 0
	if base.B2i32(dY == b4)|base.B2i32(b3 == b4) != 0 {
		goto aH
	}
	b5 = am
aI:
	d1 = m.G1
	if d1 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eb = m.G1
	if eb == 1 {
		n = h
		o = k
		p = al
		q = H
		r = v
		s = Z
		t = aK
		u = 0
		goto a
	}
	i = b7
	goto y
aB:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 8
	dM = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(b1)))
	dO = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	am = dN
	b2 = dO
	goto aC
aK:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = aX
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = am
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = aW
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 8
	b7 = 0
	goto i
aD:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	b3 = dV
	goto aE
aF:
	dX = *(*int32)(unsafe.Add(a, _consts[13]))
	aW = dX
	goto aG
aH:
	aX = 0
	m.StepsLeft = b - 1
	dZ = Fn5881(m, aX, aX, am, aW)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		goto aK
	}
	b5 = dZ
	goto aI
aJ:
	b7 = b5
	goto i
z:
	I = al
	goto A
B:
	aY = 0
	ee = m.G1
	if ee == 2 {
		goto aL
	}
	an = aY
	b9 = aY
aM:
	el = m.G1
	if el == 2 {
		goto aN
	}
	ca = aY
aO:
	es = m.G1
	if es == 0 {
		goto aP
	}
	aZ = b9
aQ:
	eu = m.G1
	cb = 0
	if base.B2i32(eu == cb)|base.B2i32(ca == cb) != 0 {
		goto aR
	}
	cc = an
aS:
	ex = m.G1
	if ex == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cf = 1
	eH = m.G1
	if eH == cf {
		n = h
		o = k
		p = I
		q = H
		r = v
		s = Z
		t = i
		u = cf
		goto a
	}
	g = ce
	goto C
aL:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 8
	ei = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(b8)))
	ek = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	an = ej
	b9 = ek
	goto aM
aU:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = a0
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = an
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = aZ
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 8
	ce = 0
	goto j
aN:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	ca = er
	goto aO
aP:
	et = *(*int32)(unsafe.Add(a, _consts[13]))
	aZ = et
	goto aQ
aR:
	a0 = 0
	m.StepsLeft = b - 1
	ev = Fn5881(m, a0, a0, an, aZ)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		goto aU
	}
	cc = ev
	goto aS
aT:
	ce = cc
	goto j
D:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if eJ&32 != 0 {
		goto aV
	}
	ao = I
aW:
	if aU != 45 {
		goto aX
	}
aY:
	ap = H + 1
	if ap == 0 {
		goto k
	}
	if ap == 0 {
		goto k
	}
	base.MemoryCopy(m, ao+aV, h, ap)
k:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	aq = j + 12
	J = ao
	ar = ap
	goto E
aV:
	eK = *(*int32)(unsafe.Add(a, uint32(I)))
	ao = eK
	goto aW
aX:
	eL = 45
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(eL)
	goto aY
F:
	m.StepsLeft = b - 1
	eN = Fn5919(m, g, aq, 4)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		n = aq
		o = k
		p = J
		q = ar
		r = v
		s = g
		t = i
		u = 2
		goto a
	}
	cg = eN
	goto G
H:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	as = base.B2i32(eQ == 0)
	goto I
J:
	ch = eR
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = K
	at = j + 12
	goto N
O:
	m.StepsLeft = b - 1
	eU = Fn5919(m, g, at, 4)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		n = at
		o = k
		p = K
		q = a1
		r = v
		s = g
		t = i
		u = 3
		goto a
	}
	cj = eU
	goto P
Q:
	B = K
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	eX = base.B2i32(L == 0)
	if L == 0 {
		a3 = L
		a4 = B
		O = eX
		goto f
	}
	if L&255 == 32 {
		goto l
	}
	if 4294967290 < uint32(base.I32_extend8_s(L)-14) {
		goto l
	}
	B = B + 1
	goto aZ
a0:
	eY = 0
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(eY)
	a2 = B
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = a2 + 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if C == 32 {
		a2 = N
		goto m
	}
	ck = base.B2i32(4294967291 <= uint32(base.I32_extend8_s(C)-14))
	if 4294967291 <= uint32(base.I32_extend8_s(C)-14) {
		a2 = N
		goto m
	}
	if C != 0 {
		ci = C
		K = N
		a1 = ck
		goto L
	}
	cl = C
	cm = N
	cn = ck
	goto R
l:
	goto a0
S:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	co = 12
	e0 = *(*int32)(unsafe.Add(a, uint32(g+co)))
	w = e0
	au = j + co
	goto T
U:
	cp = 4
	m.StepsLeft = b - 1
	e2 = Fn5919(m, g, au, cp)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		n = w
		o = k
		p = au
		q = O
		r = v
		s = g
		t = i
		u = cp
		goto a
	}
	cq = e2
	goto V
W:
	a5 = cq
	goto X
Y:
	if a5 != 0 {
		av = w & -4
		aw = j + 8
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	cr = v - (w&1020+15)&2032
	m.G0 = cr
	z = cr
	cE = v
	goto ac
aa:
	P = 0
	e7 = m.G1
	if e7 == 2 {
		goto a1
	}
	a6 = aw
	Q = av
	a7 = 1
	cs = P
	ct = P
	ax = P
	ay = P
a2:
	fj = m.G1
	if fj == 2 {
		goto a3
	}
	az = P
a4:
	fq = m.G1
	if fq == 0 {
		goto a5
	}
	aA = cs
	aB = ct
a6:
	fs = m.G1
	if fs == 0 {
		goto a7
	}
	aC = a6
a8:
	fu = m.G1
	cv = 0
	if base.B2i32(fu == cv)|base.B2i32(az == cv) != 0 {
		goto a9
	}
ba:
	fw = m.G1
	if fw == 0 {
		goto bb
	}
	R = aC
bc:
	fx = m.G1
	if fx == 0 {
		goto bd
	}
	aD = aA
be:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(az == 1) != 0 {
		goto bf
	}
	D = aD
bg:
	fB = m.G1
	if fB == 0 {
		goto bh
	}
	a8 = ax
	a9 = ay
bi:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(az == 2) != 0 {
		goto bj
	}
	ba = R
bk:
	fG = m.G1
	if fG == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fQ = m.G1
	if fQ == 1 {
		n = w
		o = k
		p = av
		q = O
		r = aw
		s = g
		t = i
		u = 5
		goto a
	}
	cD = cC
	goto ab
a1:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 28
	fb = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(x)))
	fd = *(*int32)(unsafe.Add(a, uint32(x)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(x)+16))
	fg = *(*int32)(unsafe.Add(a, uint32(x)+20))
	fh = *(*int32)(unsafe.Add(a, uint32(x)+24))
	fi = *(*int32)(unsafe.Add(a, uint32(x)+4))
	a6 = fc
	Q = fi
	a7 = fd
	cs = fe
	ct = ff
	ax = fg
	ay = fh
	goto a2
e:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = bf
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bb
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = bd
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = be
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 28
	cC = 0
	goto n
a3:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	az = fp
	goto a4
a5:
	fr = m.G0
	cu = fr - 16
	m.G0 = cu
	aA = base.B2i32(0 <= Q)
	aB = cu
	goto a6
a7:
	if aA != 0 {
		R = a6
		goto bc
	}
	ft = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = ft
	goto a8
a9:
	cw = 0
	m.StepsLeft = b - 1
	Fn2345(m, aC, 16936162, cw)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		bb = aC
		bc = aA
		bd = ax
		be = ay
		bf = cw
		goto e
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	cx = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = cx
	aD = cx
	goto be
bf:
	cy = 0
	m.StepsLeft = b - 1
	fz = Fn2811(m, aD, cy, 32794, 1610612736, cy, 16)
	a = m.M
	b = m.StepsLeft
	cz = 1
	fA = m.G1
	if fA == cz {
		bb = R
		bc = aD
		bd = ax
		be = ay
		bf = cz
		goto e
	}
	D = fz
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn2821(m)
	a = m.M
	b = m.StepsLeft
	cA = D + 12
	fC = 0
	*(*uint8)(unsafe.Add(a, uint32(cA))) = uint8(fC)
	cB = D + 4
	*(*int64)(unsafe.Add(a, uint32(cB))) = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = D
	a8 = cA
	a9 = cB
	goto bi
bj:
	m.StepsLeft = b - 1
	fE = Fn2944(m, Q)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		bb = R
		bc = D
		bd = a8
		be = a9
		bf = 2
		goto e
	}
	ba = fE
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(D+8))) = Q
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(a7)
	m.G0 = aB + 16
	cC = ba
	goto n
ad:
	cF = g + 16
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if fS&32 != 0 {
		goto bm
	}
	bg = cF
bn:
	bh = w & -4
	if bh != 0 {
		goto bo
	}
bp:
	bi = bh
	E = int32(uint32(w) >> 2)
	aE = bg
	goto ae
bm:
	fT = *(*int32)(unsafe.Add(a, uint32(cF)))
	bg = fT
	goto bn
bo:
	base.MemoryCopy(m, z, bg, bh)
	goto bp
af:
	m.StepsLeft = b - 1
	fV = Fn5567(m, E, z, c, k)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		n = bi
		o = k
		p = z
		q = E
		r = aE
		s = g
		t = i
		u = 6
		goto a
	}
	S = fV
	goto ag
ah:
	aF = k
	goto ai
aj:
	if aF != 0 {
		aI = S
		W = z
		X = E
		goto d
	}
	if S < 2 {
		aI = S
		W = z
		X = E
		goto d
	}
	goto ak
am:
	bk = bj - T
	if bk <= 0 {
		aI = T
		W = aG
		X = bk
		goto d
	}
	bl = aG + T<<2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if f0 != 45 {
		goto bq
	}
	cG = bm
br:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(cG+1))))
	cI = 0
	if cH != 0 {
		goto bs
	}
	bo = cI
bt:
	bp = bo
	U = bl + bo
	V = bk + base.B2i32(cH != cI)
	goto an
bq:
	bn = bm - 1
	f1 = 45
	*(*uint8)(unsafe.Add(a, uint32(bn))) = uint8(f1)
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn
	cG = bn
	goto br
bs:
	bo = -4
	goto bt
ao:
	cJ = 1
	m.StepsLeft = b - 1
	f3 = Fn5567(m, V, U, c, cJ)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == cJ {
		n = bp
		o = aF
		p = U
		q = V
		r = aE
		s = g
		t = i
		u = 7
		goto a
	}
	aH = f3
	goto ap
aq:
	if ag != 0 {
		goto bu
	}
bv:
	if af != 0 {
		goto bw
	}
bx:
	if ae != 0 {
		goto by
	}
bz:
	cK = c + 40
	f7 = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = ad | f7
	cL = c + 48
	f8 = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = ac | f8
	cM = c + 44
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cN ^ ad&(aP^cN)
	bq = c + 52
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	cO = ac & (aO ^ br)
	*(*int32)(unsafe.Add(a, uint32(bq))) = br ^ cO
	if -1 <= ab {
		goto bA
	}
bB:
	if aa != 0 {
		goto bC
	}
bD:
	bs = j + 8
	f9 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if f9 == 0 {
		goto o
	}
	cP = *(*int32)(unsafe.Add(a, uint32(bs)))
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(bs))) = cQ
	if cP == cQ {
		goto o
	}
	cR = cP + 4
	ga = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int64)(unsafe.Add(a, uint32(cR))) = 0
	m.StepsLeft = b - 1
	Fn2967(m, ga)
	a = m.M
	b = m.StepsLeft
o:
	bt = br
	bu = bq
	bv = cO
	goto ar
bu:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ag
	goto bv
bw:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = af
	goto bx
by:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = ae
	goto bz
bA:
	*(*int32)(unsafe.Add(a, uint32(c+60))) = ab
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = aa
	goto bD
as:
	m.StepsLeft = b - 1
	gc = Fn5882(m, g, 0)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		n = bt
		o = bu
		p = W
		q = X
		r = bv
		s = g
		t = i
		u = 8
		goto a
	}
	goto at
au:
	m.StepsLeft = b - 1
	gf = Fn5882(m, i, 0)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		n = bt
		o = bu
		p = W
		q = X
		r = bv
		s = g
		t = i
		u = 9
		goto a
	}
	goto g
av:
	m.G0 = j + 16
	goto aw
}
func Fn5879(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, H, I, J, K, L, g, N, O, P, c, p, q, Q, R, S int32
	var T, U, V, W, h, X, Y, r, Z, d, i, aa, s, t, ab, ac int32
	var ad, ae, af, u, ag, ah, e, j, ai, aj, ak, al, am, an, ao, v int32
	var ap, aq, ar, w, x, k, y, z, l, as, A, at, au, B, av, aw int32
	var ax, ay, az, aA, aB, aC, C, aD, aE, aF, D, aG, n, aH, aI, aJ int32
	var E, aK, aL, F, G, aM, aN, aO, aP, aQ, aR, o, aS, aT, aU int32
	f = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	c = l0
	p = f
	q = f
d:
	Q = m.G1
	if Q == 2 {
		goto e
	}
	h = f
f:
	X = m.G1
	if X == 0 {
		goto g
	}
	d = p
	i = q
h:
	aa = m.G1
	s = 0
	if base.B2i32(aa == s)|base.B2i32(h == s) != 0 {
		goto i
	}
	n = c
j:
	aH = m.G1
	if aH == 0 {
		goto k
	}
l:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(h == 1) != 0 {
		goto m
	}
n:
	aL = m.G1
	if aL == 0 {
		goto o
	}
	m.StepsLeft = b
	return
c:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 12
	L = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = N
	p = P
	q = O
	goto d
a:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = G
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(o))) = F
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = i
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 12
	m.StepsLeft = b
	return
e:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	h = W
	goto f
g:
	Y = m.G0
	r = Y - 16
	m.G0 = r
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	d = r
	i = Z
	goto h
i:
	t = 0
	ab = m.G1
	if ab == 2 {
		goto p
	}
	e = c
	j = t
q:
	ai = m.G1
	if ai == 2 {
		goto r
	}
	v = t
s:
	ap = m.G1
	aq = m.G1
	if aq != 0 {
		goto t
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	w = 127
	x = int32(uint32(ar)>>22) & w
	k = x
	y = base.B2i32(x != w)
u:
	if y != 0 {
		goto v
	}
	z = 1
w:
	l = 0
	as = m.G1
	if base.B2i32(as == l)|base.B2i32(v == l) != 0 {
		goto x
	}
	A = l
y:
	if A != 0 {
		goto z
	}
	B = k
A:
	av = m.G1
	if av == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aG = m.G1
	if aG == 1 {
		F = c
		G = 0
		goto a
	}
	n = D
	goto j
p:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 8
	af = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	ah = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = ag
	j = ah
	goto q
C:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(C))) = e
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = k
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 8
	D = 0
	goto b
r:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	v = ao
	goto s
t:
	k = j
	y = j
	goto u
v:
	z = ap
	goto w
x:
	A = z
	goto y
z:
	m.StepsLeft = b - 1
	at = Fn1919(m, e)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		goto C
	}
	B = at
	goto A
B:
	m.StepsLeft = b - 1
	aw = Fn1926(m, B)
	a = m.M
	b = m.StepsLeft
	D = aw
	goto b
k:
	aI = *(*int32)(unsafe.Add(a, uint32(n+4)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	goto l
m:
	m.StepsLeft = b - 1
	Fn2345(m, i, 16808497, d)
	a = m.M
	b = m.StepsLeft
	E = 1
	aK = m.G1
	if aK == E {
		F = n
		G = E
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5930(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, c1, c2, c3, c4, c5, j, c6, c7, c8, c9, da, db, dc, dd, de int32
	var b, bn, bo, aK, W, K, o, L, bp, df, dg, dh, di, dj, dk, dl int32
	var k, dm, dn, bq, br, X, f, Y, do, z, bs, dp, dq, bt, dr, ds int32
	var Z, dt, C, D, bu, aa, ab, ac, du, dv, bv, dw, dx, aL, aM, bw int32
	var aN, bx, aO, aP, dy, by, aQ, dz, dA, aR, dB, N, ad, dC, bz, ae int32
	var dD, af, dE, dF, dG, dH, dI, E, dJ, dK, dL, dM, dN, dO, aS, ag int32
	var ah, ai, bA, bB, dP, dQ, dR, dS, dT, dU, dV, aT, dW, dX, aU, bC int32
	var dY, dZ, d0, aj, ak, aV, d1, bD, bE, d2, d3, p, d4, d5, bF, al int32
	var am, aW, d6, bG, bH, bI, d7, bJ, bK, bL, bM, d8, bN, d9, ea, bO int32
	var bP, bQ, bR, eb, ec, ed, ee, ef, eg, F, eh, ei, ej, bS, bT, ek int32
	var c, el, aX, bU, bV, aY, aZ, G, em, bW, an, ao, en, bX, eo, ep int32
	var eq, er, bY, a0, es, bZ, b0, b1, b2, et, eu, b3, ap, aq, ar, g int32
	var ev, b4, b5, as, at, ew, b6, ex, ey, ez, b7, au, eA, b8, b9, eB int32
	var eC, a1, eD, eE, ca, cb, h, cc, e, eF, cd, eG, a2, ce, cf, eH int32
	var eI, eJ, cg, ch, eK, eL, a3, a4, a5, O, A, H, eM, av, eN, aw int32
	var eO, eP, eQ, eR, eS, ax, eT, eU, eV, eW, B, ci, cj, ck, eX, eY int32
	var eZ, e0, e1, e2, e3, ay, e4, e5, cl, e6, a6, l, e7, cm, az, e8 int32
	var cn, a7, e9, co, fa, fb, aA, fc, fd, cp, fe, a8, ff, cq, cr, fg int32
	var fh, fi, a9, ba, bb, fj, fk, fl, fm, fn, fo, aB, fp, fq, fr, cs int32
	var fs, P, ft, ct, fu, fv, Q, R, fw, fx, cu, cv, I, fy, cw, fz int32
	var fA, fB, cx, cy, bc, J, fC, fD, cz, bd, fE, cA, fF, fG, fH, fI int32
	var fJ, be, fK, fL, aC, cB, cC, cD, aD, cE, cF, fM, cG, cH, cI, cJ int32
	var aE, aF, bf, fN, bg, cK, cL, bh, bi, fO, fP, fQ, fR, fS, fT, fU int32
	var fV, aG, fW, fX, fY, fZ, f0, f1, f2, f3, cM, f4, f5, f6, f7, f8 int32
	var f9, ga, cN, gb, gc, gd, ge, gf, cO, gg, cP, S, T, U, V, gh int32
	var cQ, bj, aH, bk, gi, gj, cR, cS, aI, cT, cU, gk, gl, gm, cV, aJ int32
	var gn, cW, cX, gp, gq, bl, gr, cY, cZ, gs, bm, gt, q, r, s, t int32
	var u, v, w, x, y, gu, gv, gw, gx, gy, gz, n, gA, gB, gC int32
	var c0 int64
	i = 0
	c1 = m.G1
	if c1 == 2 {
		goto s
	}
	b = l0
	bn = i
	bo = i
	aK = i
	W = i
	K = i
	o = i
	L = i
	bp = i
t:
	df = m.G1
	if df == 2 {
		goto u
	}
	k = i
v:
	dm = m.G1
	if dm == 0 {
		goto w
	}
	X = bn
	f = bo
	Y = bp
x:
	do = m.G1
	if do == 0 {
		goto y
	}
	aa = X
	ab = f
	ac = aK
z:
	du = m.G1
	if du == 0 {
		goto A
	}
	aO = aa
	aP = ab
B:
	dy = m.G1
	by = 0
	if base.B2i32(dy == by)|base.B2i32(k == by) != 0 {
		goto C
	}
	aR = aP
D:
	dB = m.G1
	if dB == 0 {
		bm = aR
		goto i
	}
	N = aO
	ad = aR
e:
	dC = m.G1
	if dC == 0 {
		goto E
	}
	ae = ad
F:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(k == 1) != 0 {
		goto G
	}
	c = ae
H:
	el = m.G1
	if el == 0 {
		goto I
	}
	aY = N
	aZ = ac
	G = W
J:
	em = m.G1
	if em == 0 {
		goto K
	}
	an = aY
	ao = aZ
L:
	en = m.G1
	if ao != 0 {
		goto M
	}
	bX = 1
N:
	if bX != 0 {
		goto O
	}
	a0 = an
P:
	es = m.G1
	if es == 0 {
		goto Q
	}
	b0 = a0
R:
	b1 = b0
	b2 = ao
S:
	et = m.G1
	if et == 0 {
		goto T
	}
	ap = b1
	aq = b2
	ar = K
	g = L
U:
	ev = m.G1
	if ev == 0 {
		goto V
	}
	as = ap
	at = aq
W:
	ew = m.G1
	if at != 0 {
		goto X
	}
	b6 = 1
Y:
	if b6 != 0 {
		goto Z
	}
	au = as
aa:
	eA = m.G1
	if eA == 0 {
		goto ab
	}
	ca = au
	cb = ar
ac:
	h = ca
	cc = at
	e = cb
ad:
	eF = m.G1
	if eF == 0 {
		goto ae
	}
	O = h
	A = cc
	H = o
af:
	eM = m.G1
	if eM == 0 {
		goto ag
	}
	av = G
ah:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(k == 4) != 0 {
		goto ai
	}
	P = O
aj:
	ft = m.G1
	if ft == 0 {
		goto ak
	}
	cv = P
	I = av
al:
	fy = m.G1
	if fy == 0 {
		goto am
	}
	bc = cv
	J = H
an:
	fC = m.G1
	if fC == 0 {
		goto ao
	}
	bd = bc
ap:
	fE = m.G1
	if I != 0 {
		goto aq
	}
	cA = 1
ar:
	if cA != 0 {
		goto as
	}
at:
	fH = m.G1
	if fH != 0 {
		goto au
	}
	if J == 0 {
		goto av
	}
aw:
	fJ = m.G0
	be = fJ - 16
	m.G0 = be
	fK = *(*int32)(unsafe.Add(a, _consts[40]))
	if fK == 0 {
		goto ax
	}
ay:
	m.G0 = be + 16
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	cB = 131072
	cC = aC | cB
	if int32(uint32(aC&cB)>>17) != 0 {
		goto az
	}
	cD = cC
aA:
	if I != 0 {
		goto aB
	}
	aD = cD
aC:
	cE = 262144
	cF = aD | cE
	fM = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if fM|aD&cE != 0 {
		goto aD
	}
	cG = cF
aE:
	cH = cF
	cI = cC
	cJ = cG
aF:
	aE = cH
	aF = cI
	bf = cJ
aG:
	fN = m.G1
	if fN == 0 {
		goto aH
	}
	bh = b
	bi = bf
aI:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(k == 6) != 0 {
		goto aJ
	}
	cP = bh
aK:
	S = cP
	T = bi
	U = aE
	V = aF
c:
	gh = m.G1
	if gh == 0 {
		goto aL
	}
	bj = S
	aH = T
	bk = U
aM:
	gi = m.G1
	gj = m.G1
	if gj != 0 {
		goto aN
	}
	if bk != 0 {
		cZ = bj
		goto aO
	}
	cR = 127
	cS = int32(uint32(aH)>>22) & cR
	aI = cS
	cT = base.B2i32(cS != cR)
aP:
	if cT != 0 {
		goto aQ
	}
	cU = 1
aR:
	if cU != 0 {
		goto aS
	}
	aJ = aI
aT:
	gn = m.G1
	if gn == 0 {
		goto aU
	}
	cY = aJ
aV:
	cZ = cY
aO:
	gs = m.G1
	if gs == 0 {
		goto aW
	}
aX:
	bm = c
i:
	gt = m.G1
	if gt == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 36
	c5 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(j)))
	c7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	da = *(*int32)(unsafe.Add(a, uint32(j)+20))
	db = *(*int32)(unsafe.Add(a, uint32(j)+24))
	dc = *(*int32)(unsafe.Add(a, uint32(j)+28))
	dd = *(*int32)(unsafe.Add(a, uint32(j)+32))
	de = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b = c6
	bn = c7
	bo = de
	aK = c8
	W = c9
	K = da
	o = db
	L = dc
	bp = dd
	goto t
a:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = y
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(n))) = q
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = Y
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 36
	m.StepsLeft = d
	return 0
u:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	k = dl
	goto v
w:
	dn = m.G0
	bq = dn - 16
	m.G0 = bq
	br = *(*int32)(unsafe.Add(a, uint32(b)))
	X = base.B2i32(br&2048 == 0)
	f = br
	Y = bq
	goto x
y:
	if X != 0 {
		C = X
		D = aK
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[14]))
	bs = *(*int32)(unsafe.Add(a, uint32(b+4)))
	dp = base.B2i32(z != bs)
	if z != bs {
		C = dp
		D = z
		goto b
	}
	if b == 0 {
		goto f
	}
	if b&3 != 0 {
		goto f
	}
	if f&31 != 26 {
		goto f
	}
	if f&127002 != 53274 {
		goto aZ
	}
f:
	dq = base.B2i32(f&8192 == 0)
	if f&8192 == 0 {
		C = dq
		D = z
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b+8)))
	dr = base.B2i32(bt&67633150 == 0)
	if bt&67633150 == 0 {
		goto j
	}
	C = dr
	D = z
b:
	bu = 12288
	aa = C
	ab = base.B2i32(f&bu != bu)
	ac = D
	goto z
j:
	Z = 12288
	dt = base.B2i32(f&Z == Z)
	if f&Z == Z {
		C = dt
		D = z
		goto b
	}
	bm = b
	goto i
aZ:
	ds = base.B2i32(f&8192 == 0)
	if f&8192 == 0 {
		C = ds
		D = z
		goto b
	}
	goto j
A:
	if ab != 0 {
		N = aa
		ad = ab
		goto e
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b+20)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(dv)+1)))
	dw = base.B2i32(bv&32 == 0)
	if bv&32 == 0 {
		N = aa
		ad = dw
		goto e
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aL = dx + 17
	aM = 24
	bw = base.B2i32(uint32(aM) < uint32(aL))
	if uint32(aM) < uint32(aL) {
		goto a0
	}
	aN = aM
a1:
	bx = base.B2i32(uint32(aN) < 513)
	if uint32(aN) < 513 {
		N = bw
		ad = bx
		goto e
	}
	aO = bw
	aP = bx
	goto B
a0:
	aN = aL
	goto a1
C:
	aQ = 0
	m.StepsLeft = d - 1
	dz = Fn5886(m, aQ, b, aQ)
	a = m.M
	d = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		q = b
		r = aO
		s = aP
		t = ac
		u = W
		v = K
		w = o
		x = L
		y = aQ
		goto a
	}
	aR = dz
	goto D
E:
	bz = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bz
	ae = bz
	goto F
G:
	af = 0
	dE = m.G1
	if dE == 2 {
		goto a2
	}
	aS = ae
	ag = af
	ah = 8197
	ai = 24
	bA = af
	bB = af
a3:
	dP = m.G1
	if dP == 2 {
		goto a4
	}
	aT = af
a5:
	dW = m.G1
	if dW == 0 {
		goto a6
	}
	aj = aS
	ak = bA
	aV = bB
a7:
	d1 = m.G1
	bD = 0
	if base.B2i32(d1 == bD)|base.B2i32(aT == bD) != 0 {
		goto a8
	}
	p = aj
a9:
	d4 = m.G1
	d5 = m.G1
	if d5 != 0 {
		goto ba
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if p&3 != 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if al&31 != 26 {
		goto g
	}
	if al&127002 == 53274 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = al & -131078
	bH = al
	bI = bF
bb:
	d7 = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	bJ = bH
	bK = bI
	bL = base.B2i32(d7&64 == 0)
bc:
	if bL != 0 {
		goto bd
	}
	bM = 1
be:
	if bM != 0 {
		goto bf
	}
bg:
	ea = m.G1
	if ea == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bT = 1
	ek = m.G1
	if ek == bT {
		q = b
		r = N
		s = ae
		t = ac
		u = W
		v = K
		w = o
		x = L
		y = bT
		goto a
	}
	c = bS
	goto H
a2:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 24
	dI = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(E)))
	dK = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(E)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(E)+16))
	dN = *(*int32)(unsafe.Add(a, uint32(E)+20))
	dO = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aS = dJ
	ag = dO
	ah = dK
	ai = dL
	bA = dM
	bB = dN
	goto a3
l:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = bR
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bO
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = aV
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 24
	bS = 0
	goto k
a4:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	aT = dV
	goto a5
a6:
	dX = m.G0
	aU = dX - 16
	m.G0 = aU
	bC = 12
	dY = *(*int32)(unsafe.Add(a, uint32(aS+28)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+bC)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ+328)))
	aj = d0
	ak = aU
	aV = aU + bC
	goto a7
a8:
	bE = 1
	m.StepsLeft = d - 1
	d2 = Fn2812(m, aj, ag, ah, bE, ai, aV)
	a = m.M
	d = m.StepsLeft
	d3 = m.G1
	if d3 == bE {
		bO = aj
		bP = ah
		bQ = ai
		bR = 0
		goto l
	}
	p = d2
	goto a9
ba:
	bJ = ah
	bK = ai
	bL = ag
	goto bc
g:
	am = int32(uint32(bF-12) >> 2)
	aW = 127
	d6 = base.B2i32(uint32(am) < uint32(aW))
	if uint32(am) < uint32(aW) {
		goto bi
	}
	bG = aW
bj:
	*(*int32)(unsafe.Add(a, uint32(p+8))) = bG<<19 | 1610612736
	bH = d6
	bI = am
	goto bb
bi:
	bG = am
	goto bj
bd:
	bM = d4
	goto be
bf:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(aT == 1) != 0 {
		goto bk
	}
bl:
	goto bg
bk:
	m.StepsLeft = d - 1
	Fn2813(m, p)
	a = m.M
	d = m.StepsLeft
	bN = 1
	d9 = m.G1
	if d9 == bN {
		bO = p
		bP = bJ
		bQ = bK
		bR = bN
		goto l
	}
	goto bl
bh:
	m.G0 = ak + 16
	bS = p
	goto k
I:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(c+20))) = aX
	*(*int64)(unsafe.Add(a, uint32(c+12))) = 0
	bU = base.B2i32(c == aX)
	bV = base.B2i32(c&3 != aX)
	aY = bU
	aZ = bV
	G = bU | bV
	goto J
K:
	if G != 0 {
		b1 = aY
		b2 = aZ
		goto S
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	an = bW
	ao = bW & 2048
	goto L
M:
	bX = en
	goto N
O:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(k == 2) != 0 {
		goto bm
	}
bn:
	eq = m.G1
	if eq != 0 {
		goto bo
	}
	er = *(*int32)(unsafe.Add(a, uint32(c)))
	bY = er
bp:
	a0 = bY
	goto P
bm:
	m.StepsLeft = d - 1
	Fn6784(m, c)
	a = m.M
	d = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		q = b
		r = an
		s = c
		t = ao
		u = G
		v = K
		w = o
		x = L
		y = 2
		goto a
	}
	goto bn
bo:
	bY = an
	goto bp
Q:
	bZ = a0 | 131072
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	b0 = bZ
	goto R
T:
	eu = *(*int32)(unsafe.Add(a, uint32(b+12)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = b3
	aq = base.B2i32(uint32(b3&532676608) < 12582912)
	ar = 1
	g = eu
	goto U
V:
	if aq != 0 {
		h = ap
		cc = aq
		e = ar
		goto ad
	}
	b4 = 127
	b5 = int32(uint32(ap)>>22) & b4
	as = b5
	at = base.B2i32(b5 != b4)
	goto W
X:
	b6 = ew
	goto Y
Z:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(k == 3) != 0 {
		goto bq
	}
	b7 = as
br:
	au = b7
	goto aa
bq:
	m.StepsLeft = d - 1
	ey = Fn1919(m, b)
	a = m.M
	d = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		q = b
		r = as
		s = c
		t = at
		u = G
		v = ar
		w = o
		x = g
		y = 3
		goto a
	}
	b7 = ey
	goto br
ab:
	b8 = 0
	if au < b8 {
		a1 = b8
		goto m
	}
	b9 = au & 16777215
	eB = *(*int32)(unsafe.Add(a, _consts[103]))
	if eB <= b9 {
		a1 = 0
		goto m
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b9<<4)+uint32(_consts[104])))
	a1 = eC
m:
	eD = *(*int32)(unsafe.Add(a, uint32(a1+12)))
	eE = *(*int32)(unsafe.Add(a, uint32(b)))
	ca = eE
	cb = eD
	goto ac
ae:
	if h&8192 == 0 {
		goto bs
	}
	if h&1073745920 != 0 {
		goto bt
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b+20)))
	a3 = h
	a4 = o
	a5 = eL
n:
	O = base.B2i32(a3&537014272 == 8192)
	A = a5
	H = a4
	goto af
bs:
	if b == 0 {
		goto d
	}
	if b&3 != 0 {
		goto d
	}
	if h&31 != 26 {
		goto d
	}
	if h&118810 == 53274 {
		goto d
	}
	if h&131072 != 0 {
		goto bu
	}
	cd = 1610612736
bv:
	a2 = cd
bw:
	ce = 66584576
	cf = base.B2i32(a2&ce == ce)
	if cf == 0 {
		goto bx
	}
	eH = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(eH+16))))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)))
	cg = eJ
	ch = eI
by:
	a3 = cg
	a4 = cf
	a5 = ch - e - 16
	goto n
d:
	eG = *(*int32)(unsafe.Add(a, uint32(b+8)))
	a2 = eG
	goto bw
bu:
	cd = 1879048193
	goto bv
bx:
	cg = h
	ch = int32(uint32(a2)>>17)&508 + 12
	goto by
bt:
	eK = *(*int32)(unsafe.Add(a, uint32(b+12)))
	a3 = h
	a4 = o
	a5 = eK
	goto n
ag:
	if O != 0 {
		cv = O
		I = G
		goto al
	}
	av = c + 16
	goto ah
ai:
	aw = 0
	eO = m.G1
	if eO == 2 {
		goto bz
	}
	B = A
	ci = aw
	cj = aw
	ck = aw
bA:
	eX = m.G1
	if eX == 2 {
		goto bB
	}
	ay = aw
bC:
	e4 = m.G1
	if e4 == 0 {
		goto bD
	}
	a6 = ci
	l = cj
	c0 = 0
bE:
	e7 = m.G1
	if e7 == 0 {
		goto bF
	}
	a7 = ck
bG:
	e9 = m.G1
	co = 0
	if base.B2i32(e9 == co)|base.B2i32(ay == co) != 0 {
		goto bH
	}
bI:
	fb = m.G1
	if fb == 0 {
		goto bJ
	}
	aA = a7
bK:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(ay == 1) != 0 {
		goto bL
	}
	a8 = B
bM:
	ff = m.G1
	if ff == 0 {
		goto bN
	}
	cq = a8
	cr = aA
bO:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(ay == 2) != 0 {
		goto bP
	}
bQ:
	fi = m.G1
	if fi == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fs = m.G1
	if fs == 1 {
		q = b
		r = O
		s = c
		t = A
		u = av
		v = e
		w = H
		x = g
		y = 4
		goto a
	}
	P = cs
	goto aj
bz:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 16
	eS = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(ax)))
	eU = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	B = eT
	ci = eW
	cj = eU
	ck = eV
	goto bA
h:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = bb
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 4
	fo = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = a9
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = a6
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 16
	cs = 0
	goto o
bB:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	ay = e3
	goto bC
bD:
	e5 = m.G0
	cl = e5 - 32
	m.G0 = cl
	e6 = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = e6
	l = cl
	c0 = base.I64_extend_i32_u(B)
	goto bE
bF:
	cm = base.I32_wrap_i64(c0)
	az = e + cm
	if uint32(cm) <= uint32(az) {
		aA = az
		goto bK
	}
	m.StepsLeft = d - 1
	e8 = Fn2802(m)
	a = m.M
	d = m.StepsLeft
	if e8 != 0 {
		cq = B
		cr = az
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(l+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	cn = 1
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l))) = cn
	a7 = az
	goto bG
bH:
	m.StepsLeft = d - 1
	Fn2803(m, a6, 16871853, l)
	a = m.M
	d = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		a9 = B
		ba = a7
		bb = 0
		goto h
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	m.StepsLeft = d - 1
	fd = Fn2944(m, aA)
	a = m.M
	d = m.StepsLeft
	cp = 1
	fe = m.G1
	if fe == cp {
		a9 = B
		ba = aA
		bb = cp
		goto h
	}
	a8 = fd
	goto bM
bN:
	m.G0 = l + 32
	cs = a8
	goto o
bP:
	m.StepsLeft = d - 1
	Fn2804(m)
	a = m.M
	d = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		a9 = cq
		ba = cr
		bb = 2
		goto h
	}
	goto bQ
bR:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(av))) = P
	ct = b + 16
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if fu&32 != 0 {
		goto bS
	}
	Q = ct
bT:
	if g == 0 {
		goto p
	}
	if g == 0 {
		goto p
	}
	base.MemoryCopy(m, P, Q, g)
p:
	R = P + g
	fw = 0
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(fw)
	fx = base.B2i32(e < 2)
	if e < 2 {
		S = R
		T = fx
		U = Q
		V = H
		goto c
	}
	cu = base.B2i32(e == 0)
	if e == 0 {
		S = R
		T = cu
		U = Q
		V = H
		goto c
	}
	base.MemoryFill(m, R, int32(0), e)
	S = R
	T = cu
	U = Q
	V = H
	goto c
bS:
	fv = *(*int32)(unsafe.Add(a, uint32(ct)))
	Q = fv
	goto bT
am:
	cw = 16
	fz = *(*int32)(unsafe.Add(a, uint32(b+cw)))
	*(*int32)(unsafe.Add(a, uint32(c+cw))) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(c)))
	fB = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c))) = fA | fB&1073741824
	cx = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cx & -1073741825
	cy = 0
	bc = cx
	J = base.B2i32(b == cy) | base.B2i32(b&3 != cy)
	goto an
ao:
	if J != 0 {
		goto bU
	}
	if !(0 <= bc) {
		fD = *(*int32)(unsafe.Add(a, uint32(c)))
		aE = I
		aF = J
		bf = fD
		goto aG
	}
bU:
	cz = b + 20
	*(*int32)(unsafe.Add(a, uint32(cz))) = c
	bd = cz
	goto ap
aq:
	cA = fE
	goto ar
as:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(k == 5) != 0 {
		goto bV
	}
bW:
	goto at
bV:
	m.StepsLeft = d - 1
	Fn2819(m, b, c)
	a = m.M
	d = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		q = b
		r = bd
		s = c
		t = A
		u = I
		v = e
		w = J
		x = g
		y = 5
		goto a
	}
	goto bW
au:
	cH = I
	cI = J
	cJ = bd
	goto aF
av:
	fI = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = fI | 4096
	goto aw
ax:
	fL = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = fL
	goto ay
az:
	cD = aC
	goto aA
aB:
	aD = aC
	goto aC
aD:
	cG = aD
	goto aE
aH:
	bg = bf & -262145
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	cL = base.B2i32(cK&1 == 0)
	if cK&1 == 0 {
		S = cL
		T = bg
		U = aE
		V = aF
		goto c
	}
	bh = cL
	bi = bg
	goto aI
aJ:
	fP = m.G1
	if fP == 2 {
		goto bX
	}
	aG = c
bY:
	fW = m.G1
	fX = m.G1
	if fX == 2 {
		goto bZ
	}
	cM = 0
b0:
	if base.B2i32(fW == 0)|base.B2i32(cM == 0) != 0 {
		goto b1
	}
b2:
	f5 = m.G1
	if f5 == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gg = m.G1
	if gg == 1 {
		q = bh
		r = bi
		s = c
		t = A
		u = aE
		v = e
		w = aF
		x = g
		y = 6
		goto a
	}
	cP = cO
	goto aK
bX:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	aG = fV
	goto bY
b4:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = 0
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	cN = 4
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + cN
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = aG
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + cN
	cO = 0
	goto q
bZ:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	cM = f3
	goto b0
b1:
	m.StepsLeft = d - 1
	Fn4984(m, aG)
	a = m.M
	d = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		goto b4
	}
	goto b2
b3:
	cO = aG
	goto q
aL:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = g
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	bj = 1
	aH = cQ
	bk = base.B2i32(uint32(cQ&532676608) < 12582912)
	goto aM
aN:
	aI = bj
	cT = aH
	goto aP
aQ:
	cU = gi
	goto aR
aS:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(k == 7) != 0 {
		goto b5
	}
	cV = aI
b6:
	aJ = cV
	goto aT
b5:
	m.StepsLeft = d - 1
	gl = Fn1919(m, c)
	a = m.M
	d = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		q = aI
		r = aH
		s = c
		t = A
		u = bk
		v = e
		w = V
		x = g
		y = 7
		goto a
	}
	cV = gl
	goto b6
aU:
	cW = 0
	if aJ < cW {
		bl = cW
		goto r
	}
	cX = aJ & 16777215
	gp = *(*int32)(unsafe.Add(a, _consts[103]))
	if gp <= cX {
		bl = 0
		goto r
	}
	gq = *(*int32)(unsafe.Add(a, uint32(cX<<4)+uint32(_consts[104])))
	bl = gq
r:
	gr = *(*int32)(unsafe.Add(a, uint32(bl+12)))
	cY = gr
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = A + e - cZ
	goto aX
aY:
	m.G0 = Y + 16
	m.StepsLeft = d
	return bm
}
func Fn5954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, cs, ct, cu, cv, cw, h, cx, cy, cz, cA, cB, cC, cD, cE, cF int32
	var d, c, g, n, aY, aZ, a0, C, D, cG, cH, cI, cJ, cK, cL, cM int32
	var R, cN, a1, S, a2, a3, ag, E, w, cO, cP, T, a4, a5, x, a6 int32
	var a7, y, a8, a9, cQ, U, cR, cS, cT, ah, ba, bb, bc, bd, be, ai int32
	var bf, bg, cU, bh, bi, bj, V, aj, bk, bl, bm, bn, bo, bp, ak, o int32
	var F, bq, al, br, bs, bt, bu, cV, bv, bw, bx, am, z, by, cW, W int32
	var cX, cY, cZ, bz, bA, c0, bB, G, c1, c2, bC, an, ao, c3, c4, c5 int32
	var bD, bE, p, H, I, e, bF, bG, X, c6, c7, bH, bI, ap, q, bJ int32
	var c8, bK, c9, bL, da, Y, J, db, bM, aq, ar, bN, dc, bO, dd, bP int32
	var de, r, j, bQ, as, bR, at, au, A, K, df, bS, dg, dh, di, dj int32
	var dk, av, dl, dm, dn, Z, aw, ax, do, dp, dq, dr, ds, dt, du, dv int32
	var bT, dw, dx, bU, dy, dz, dA, dB, dC, dD, dE, ay, dF, dG, dH, bV int32
	var dI, az, dJ, aa, bW, bX, bY, dK, bZ, b0, b1, b2, b3, b4, b5, dL int32
	var b6, s, L, N, f, b7, b8, ab, dM, dN, b9, ca, aA, t, cb, dO int32
	var cc, dP, cd, dQ, ac, O, dR, ce, aB, aC, cf, dS, cg, dT, ch, dU int32
	var u, k, ci, aD, cj, aE, aF, B, P, dV, dW, ck, dX, aG, dY, ad int32
	var cl, cm, cn, dZ, Q, aH, aI, aJ, aK, aL, aM, d0, co, d1, cp, cq int32
	var ae, aN, aO, d2, af, d3, d4, d5, cr, d6, aP, d7, l, d8, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, d9, ea, eb, ec, ed, ee, i, ef, eg, eh int32
	v = 0
	cs = m.G1
	if cs == 2 {
		goto s
	}
	d = l0
	c = l1
	g = l2
	n = l3
	aY = v
	aZ = v
	a0 = v
	C = v
	D = v
t:
	cG = m.G1
	if cG == 2 {
		goto u
	}
	R = v
v:
	cN = m.G1
	if cN == 0 {
		goto w
	}
	ag = aY
	E = aZ
	w = a0
x:
	cO = m.G1
	if cO == 0 {
		goto y
	}
	G = ag
z:
	c1 = m.G1
	if c1 == 0 {
		goto A
	}
	an = n
	ao = G
B:
	c3 = m.G1
	if c3 == 0 {
		goto C
	}
	bD = an
	bE = E
	p = w
	H = C
	I = D
D:
	e = d
	bF = bD
	bG = ao
	X = bE
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = m.G1
	if c6 == 0 {
		goto F
	}
	at = e
	au = bF
	A = bG
	K = X
G:
	df = m.G1
	bS = 0
	if base.B2i32(df == bS)|base.B2i32(R == bS) != 0 {
		goto H
	}
	az = at
I:
	dJ = m.G1
	if dJ == 0 {
		goto J
	}
	bX = az
	bY = au
K:
	dK = m.G1
	if dK == 0 {
		l = K
		goto a
	}
	bZ = bX
	b0 = bY
	b1 = A
	b2 = K
	b3 = p
	b4 = H
	b5 = I
L:
	dL = m.G1
	if dL == 0 {
		goto M
	}
	b6 = b2
	s = b3
	L = b4
	N = b5
N:
	f = bZ
	b7 = b0
	b8 = b1
	ab = b6
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = m.G1
	if dM == 0 {
		goto P
	}
	aE = f
	aF = b7
	B = b8
	P = ab
Q:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(R == 1) != 0 {
		goto R
	}
	aG = aE
S:
	dY = m.G1
	if dY == 0 {
		goto T
	}
	cm = aG
	cn = aF
U:
	dZ = m.G1
	if dZ == 0 {
		l = P
		goto a
	}
	Q = cm
	aH = cn
	aI = B
	aJ = P
	aK = s
	aL = L
	aM = N
e:
	d0 = m.G1
	if d0 == 0 {
		goto V
	}
	cp = aH
	cq = aJ
W:
	ae = Q
	aN = cp
	aO = cq
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = m.G1
	if d2 != 0 {
		goto Y
	}
	af = aO + 1
Z:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(R == 2) != 0 {
		goto aa
	}
	cr = aN
ab:
	d6 = m.G1
	if d6 == 0 {
		goto ac
	}
ad:
	l = af
a:
	d8 = m.G1
	if d8 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 36
	cw = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(h)))
	cy = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cD = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cE = *(*int32)(unsafe.Add(a, uint32(h)+32))
	cF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = cx
	c = cF
	g = cy
	n = cz
	aY = cA
	aZ = cB
	a0 = cC
	C = cD
	D = cE
	goto t
d:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = aX
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aS
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aT
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aU
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = aV
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = aW
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 36
	m.StepsLeft = b
	return 0
u:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	R = cM
	goto v
w:
	a1 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	S = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if a1 != S {
		ag = a1
		E = S
		w = base.B2i32(n != 2097152)
		goto x
	}
	a2 = c - d
	a3 = base.I32_div_s(a2, S)
	m.StepsLeft = b
	return a3 + base.B2i32(a2 != S*a3)
y:
	if w != 0 {
		goto af
	}
	cP = *(*int32)(unsafe.Add(a, _consts[105]))
	if g == cP {
		goto ag
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bB = c0
ah:
	G = base.B2i32(bB != 1)
	goto z
af:
	bB = ag
	goto ah
ag:
	T = 0
	if c-d < 9 {
		goto ai
	}
	a4 = -4
	a5 = c & a4
	x = (d + 3) & a4
	if uint32(x) <= uint32(d) {
		V = T
		goto f
	}
	a6 = x - d
	a7 = a6 & 3
	if uint32(d-x) <= 4294967292 {
		goto aj
	}
	bd = d
	be = T
ak:
	ai = bd
	bf = a7
	bg = be
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = int32(*(*int8)(unsafe.Add(a, uint32(ai))))
	bh = base.B2i32(-65 < cU) + bg
	bi = 1
	bj = bf - bi
	if bj != 0 {
		ai = ai + bi
		bf = bj
		bg = bh
		goto al
	}
	V = bh
f:
	if uint32(a5) <= uint32(x) {
		o = x
		F = V
		goto g
	}
	aj = x
	bk = V
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(aj)))
	bm = 7
	bn = (int32(uint32(bl)>>6) | int32(uint32(bl^-1)>>(uint(bm)%32))) & 16843009
	bo = bn + int32(uint32(bn)>>8)
	bp = bk + (bo+int32(uint32(bo)>>16))&bm
	ak = aj + 4
	if uint32(ak) < uint32(a5) {
		aj = ak
		bk = bp
		goto am
	}
	o = ak
	F = bp
g:
	if uint32(c) <= uint32(o) {
		l = F
		goto a
	}
	bq = (c - o) & 3
	if bq == 0 {
		goto an
	}
	al = o
	br = bq
	bs = F
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = 1
	bu = al + bt
	cV = int32(*(*int8)(unsafe.Add(a, uint32(al))))
	bv = bs + base.B2i32(-65 < cV)
	bw = br - bt
	if bw != 0 {
		al = bu
		br = bw
		bs = bv
		goto ao
	}
	bx = bu
	am = bv
ap:
	if 4294967292 < uint32(o-c) {
		l = am
		goto a
	}
	z = bx
	by = am
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	W = -65
	cX = int32(*(*int8)(unsafe.Add(a, uint32(z+1))))
	cY = int32(*(*int8)(unsafe.Add(a, uint32(z+2))))
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(z+3))))
	bz = by + base.B2i32(W < cW) + base.B2i32(W < cX) + base.B2i32(W < cY) + base.B2i32(W < cZ)
	bA = z + 4
	if c != bA {
		z = bA
		by = bz
		goto aq
	}
	l = bz
	goto a
ai:
	o = d
	F = T
	goto g
aj:
	y = d
	a8 = T
	a9 = a6 & -4
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	U = -65
	cR = int32(*(*int8)(unsafe.Add(a, uint32(y+1))))
	cS = int32(*(*int8)(unsafe.Add(a, uint32(y+2))))
	cT = int32(*(*int8)(unsafe.Add(a, uint32(y+3))))
	ah = base.B2i32(U < cQ) + a8 + base.B2i32(U < cR) + base.B2i32(U < cS) + base.B2i32(U < cT)
	ba = 4
	bb = y + ba
	bc = a9 - ba
	if bc != 0 {
		y = bb
		a8 = ah
		a9 = bc
		goto ar
	}
	if a7 == 0 {
		V = ah
		goto f
	}
	bd = bb
	be = ah
	goto ak
an:
	bx = o
	am = F
	goto ap
A:
	if G != 0 {
		Q = d
		aH = n
		aI = G
		aJ = E
		aK = w
		aL = C
		aM = D
		goto e
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(g+71))))
	if c2&1 != 0 {
		Q = d
		aH = n
		aI = G
		aJ = E
		aK = w
		aL = C
		aM = D
		goto e
	}
	bC = int32(uint32(n) >> 1)
	an = base.B2i32((bC^n)&1048576 == 0)
	ao = bC
	goto B
C:
	if an == 0 {
		goto as
	}
	c5 = base.B2i32(uint32(d) < uint32(c))
	if uint32(d) < uint32(c) {
		bZ = d
		b0 = c5
		b1 = ao
		b2 = E
		b3 = w
		b4 = C
		b5 = D
		goto L
	}
	m.StepsLeft = b
	return 0
at:
	bD = c4
	bE = 0
	p = c - 3
	H = c - 1
	I = c - 2
	goto D
as:
	c4 = base.B2i32(uint32(d) < uint32(c))
	if uint32(d) < uint32(c) {
		goto at
	}
	m.StepsLeft = b
	return 0
F:
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	bH = 0
	bI = base.B2i32(bH <= c7)
	if bI == bH {
		goto au
	}
	if c-e < 4 {
		ar = e
		goto h
	}
	ap = e & 3
	if ap != 0 {
		goto av
	}
	Y = e
aw:
	if uint32(p) <= uint32(Y) {
		ar = Y
		goto h
	}
	J = Y
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = *(*int32)(unsafe.Add(a, uint32(J)))
	bM = db & -2139062144
	if bM != 0 {
		goto ay
	}
	aq = J + 4
	if uint32(aq) < uint32(p) {
		J = aq
		goto ax
	}
	ar = aq
h:
	switch c - ar - 1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto az
	default:
	}
k:
	m.StepsLeft = b
	return c + X - e
l:
	bR = as + (X - e)
	at = bR
	au = bQ
	A = as
	K = bR + 1
	goto G
au:
	bQ = bI
	as = e
	goto l
b:
	if j != 0 {
		bQ = r
		as = j
		goto l
	}
	goto k
av:
	q = e - ap + 4
	switch ap - 2 {
	case 0:
		goto aA
	case 1:
		goto aB
	default:
	}
	bJ = q - 3
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(bJ))))
	if c8 < 0 {
		r = q
		j = bJ
		goto b
	}
aA:
	bK = q - 2
	c9 = int32(*(*int8)(unsafe.Add(a, uint32(bK))))
	if c9 < 0 {
		r = q
		j = bK
		goto b
	}
aB:
	bL = q - 1
	da = int32(*(*int8)(unsafe.Add(a, uint32(bL))))
	if da < 0 {
		r = q
		j = bL
		goto b
	}
	Y = q
	goto aw
ay:
	r = J
	j = int32(uint32(base.I32_ctz(bM))>>3) + J
	goto b
i:
	bP = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	de = base.B2i32(0 <= bP)
	if 0 <= bP {
		goto k
	}
	r = de
	j = H
	goto b
j:
	bO = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	dd = base.B2i32(bO < 0)
	if bO < 0 {
		r = dd
		j = I
		goto b
	}
	goto i
az:
	bN = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	dc = base.B2i32(bN < 0)
	if bN < 0 {
		r = dc
		j = p
		goto b
	}
	goto j
H:
	dg = m.G1
	if dg == 2 {
		goto aC
	}
	Z = A
	aw = c
	ax = g
aD:
	do = m.G1
	dp = m.G1
	if dp == 2 {
		goto aE
	}
	bT = 0
aF:
	if base.B2i32(do == 0)|base.B2i32(bT == 0) != 0 {
		goto aG
	}
	bU = Z
aH:
	dy = m.G1
	if dy == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dI = m.G1
	if dI == 1 {
		aQ = at
		aR = au
		aS = A
		aT = K
		aU = p
		aV = H
		aW = I
		aX = 0
		goto d
	}
	az = bV
	goto I
aC:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 12
	dk = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(av)))
	dm = *(*int32)(unsafe.Add(a, uint32(av)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(av)+8))
	Z = dl
	aw = dm
	ax = dn
	goto aD
aJ:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = 0
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = Z
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = ax
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 12
	bV = 0
	goto m
aE:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	bT = dv
	goto aF
aG:
	m.StepsLeft = b - 1
	dw = Fn5456(m, Z, aw, ax)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		goto aJ
	}
	bU = dw
	goto aH
aI:
	bV = bU
	goto m
J:
	aa = az + A
	bW = base.B2i32(uint32(aa) < uint32(c))
	if uint32(aa) < uint32(c) {
		e = aa
		bF = bW
		bG = A
		X = K
		goto E
	}
	bX = aa
	bY = bW
	goto K
M:
	b6 = 0
	s = c - 3
	L = c - 1
	N = c - 2
	goto N
P:
	dN = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	b9 = 0
	ca = base.B2i32(b9 <= dN)
	if ca == b9 {
		goto aK
	}
	if c-f < 4 {
		aC = f
		goto n
	}
	aA = f & 3
	if aA != 0 {
		goto aL
	}
	ac = f
aM:
	if uint32(s) <= uint32(ac) {
		aC = ac
		goto n
	}
	O = ac
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = *(*int32)(unsafe.Add(a, uint32(O)))
	ce = dR & -2139062144
	if ce != 0 {
		goto aO
	}
	aB = O + 4
	if uint32(aB) < uint32(s) {
		O = aB
		goto aN
	}
	aC = aB
n:
	switch c - aC - 1 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto aP
	default:
	}
q:
	l = c + ab - f
	goto a
r:
	cj = aD + (ab - f)
	aE = cj
	aF = ci
	B = aD
	P = cj + 1
	goto Q
aK:
	ci = ca
	aD = f
	goto r
c:
	if k != 0 {
		ci = u
		aD = k
		goto r
	}
	goto q
aL:
	t = f - aA + 4
	switch aA - 2 {
	case 0:
		goto aQ
	case 1:
		goto aR
	default:
	}
	cb = t - 3
	dO = int32(*(*int8)(unsafe.Add(a, uint32(cb))))
	if dO < 0 {
		u = t
		k = cb
		goto c
	}
aQ:
	cc = t - 2
	dP = int32(*(*int8)(unsafe.Add(a, uint32(cc))))
	if dP < 0 {
		u = t
		k = cc
		goto c
	}
aR:
	cd = t - 1
	dQ = int32(*(*int8)(unsafe.Add(a, uint32(cd))))
	if dQ < 0 {
		u = t
		k = cd
		goto c
	}
	ac = t
	goto aM
aO:
	u = O
	k = int32(uint32(base.I32_ctz(ce))>>3) + O
	goto c
o:
	ch = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	dU = base.B2i32(0 <= ch)
	if 0 <= ch {
		goto q
	}
	u = dU
	k = L
	goto c
p:
	cg = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	dT = base.B2i32(cg < 0)
	if cg < 0 {
		u = dT
		k = N
		goto c
	}
	goto o
aP:
	cf = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	dS = base.B2i32(cf < 0)
	if cf < 0 {
		u = dS
		k = s
		goto c
	}
	goto p
R:
	m.StepsLeft = b - 1
	dW = Fn1959(m, B, c, g)
	a = m.M
	b = m.StepsLeft
	ck = 1
	dX = m.G1
	if dX == ck {
		aQ = aE
		aR = aF
		aS = B
		aT = P
		aU = s
		aV = L
		aW = N
		aX = ck
		goto d
	}
	aG = dW
	goto S
T:
	ad = aG + B
	cl = base.B2i32(uint32(ad) < uint32(c))
	if uint32(ad) < uint32(c) {
		f = ad
		b7 = cl
		b8 = B
		ab = P
		goto O
	}
	cm = ad
	cn = cl
	goto U
V:
	co = 0
	d1 = base.B2i32(uint32(c) <= uint32(Q))
	if uint32(c) <= uint32(Q) {
		l = co
		goto a
	}
	cp = d1
	cq = co
	goto W
Y:
	af = aO
	goto Z
aa:
	m.StepsLeft = b - 1
	d4 = Fn1959(m, ae, c, g)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		aQ = ae
		aR = aN
		aS = aI
		aT = af
		aU = aK
		aV = aL
		aW = aM
		aX = 2
		goto d
	}
	cr = d4
	goto ab
ac:
	aP = ae + cr
	d7 = base.B2i32(uint32(aP) < uint32(c))
	if uint32(aP) < uint32(c) {
		ae = aP
		aN = d7
		aO = af
		goto X
	}
	goto ad
ae:
	m.StepsLeft = b
	return l
}
func Fn5955(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c3, c4, c5, c6, c7, t, c8, c9, da, db, dc, dd, de, c, C int32
	var bn, ag, ah, bo, h, df, dg, dh, di, dj, dk, dl, g, dm, bp, bq int32
	var aK, e, dn, br, do, dp, aL, dq, ai, dr, ds, dt, du, bs, bt, aj int32
	var ak, dv, bu, dw, dx, bv, dy, bw, al, dz, bx, by, dA, dB, aM, bz int32
	var i, bA, dC, bB, bC, dD, aN, bD, dE, am, j, k, dF, n, dG, dH int32
	var dI, dJ, dK, dL, o, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW int32
	var bE, bF, u, d, D, bG, p, E, r, F, G, dX, dY, dZ, d0, d1 int32
	var d2, d3, aO, d4, aP, an, bH, bI, ao, H, I, d5, d6, bJ, ap, d7 int32
	var bK, bL, J, bM, v, K, bN, bO, l, bP, L, aq, d8, d9, aQ, bQ int32
	var bR, ar, bS, bT, ea, bU, bV, eb, bW, bX, bY, as, bZ, at, ec, b0 int32
	var b1, aR, aS, aT, N, ed, ee, ef, s, w, b2, b3, A, au, aU, eg int32
	var b4, eh, ei, O, ej, ek, av, b5, b6, aw, b7, b8, b9, ca, aV, el int32
	var cb, cc, cd, ce, aW, cf, cg, ch, em, aX, aY, ax, aZ, ay, a0, a1 int32
	var a2, en, a3, eo, a4, ci, a5, P, az, ep, eq, cj, er, a6, es, ck int32
	var et, eu, cl, cm, aA, ev, a7, ew, cn, ex, co, cp, cq, cr, cs, ct int32
	var cu, cv, cw, ey, cx, a8, a9, ba, bb, bc, bd, be, bf, bg, ez, cy int32
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var eA, eB, eC, eD, eE, eF, q, eG, eH, eI, Q, R, S, aB, T, U int32
	var aC, V, aD, eJ, x, aE, cP, B, cQ, y, bh, aF, eK, eL, cR, eM int32
	var cS, cT, aG, aH, cU, cV, eN, eO, eP, cW, aI, eQ, cX, cY, eR, eS int32
	var bi, eT, cZ, bj, bk, aJ, bl, bm, c0, c1, eU, eV, eW, c2, W, X int32
	var eX, Y, Z, aa, ab, ac, ad, ae, af, eY, eZ, e0, e1, e2, e3, z int32
	var e4, e5, e6 int32
	f = 0
	c3 = m.G1
	if c3 == 2 {
		goto o
	}
	c = l0
	C = l1
	bn = f
	ag = f
	ah = f
	bo = f
	h = f
p:
	df = m.G1
	if df == 2 {
		goto q
	}
	g = f
r:
	dm = m.G1
	if dm == 0 {
		goto s
	}
	aK = bn
	e = bo
t:
	dn = m.G1
	br = 0
	if base.B2i32(dn == br)|base.B2i32(g == br) != 0 {
		goto u
	}
	aL = aK
v:
	dq = m.G1
	if dq != 0 {
		goto w
	}
	ai = base.B2i32(aL == 0)
x:
	dr = m.G1
	if ai|dr == 0 {
		goto y
	}
	dt = m.G1
	if dt == 0 {
		goto z
	}
	aj = C
	ak = ai
A:
	dv = m.G1
	if ak != 0 {
		goto B
	}
	bu = 1
C:
	if bu != 0 {
		goto D
	}
	al = aj
E:
	dz = m.G1
	if dz == 0 {
		goto F
	}
	bz = al
G:
	i = bz
	bA = ak
H:
	dC = m.G1
	if dC == 0 {
		goto I
	}
	am = bA
	j = ag
	k = ah
J:
	dF = m.G1
	if dF == 0 {
		goto K
	}
	n = am
L:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(g == 2) != 0 {
		goto M
	}
	x = c
	aE = i
	cP = n
	B = j
	cQ = k
	y = e
	bh = g
	aF = h
N:
	eK = m.G1
	eL = m.G1
	if eL != 0 {
		goto O
	}
	cR = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if cR == 0 {
		W = B
		X = y
		goto c
	}
	eM = *(*int32)(unsafe.Add(a, uint32(x)))
	cS = 127
	cT = int32(uint32(eM)>>22) & cS
	aG = cT
	aH = cR
	cU = base.B2i32(cT != cS)
P:
	if cU != 0 {
		goto Q
	}
	cV = 1
R:
	if cV != 0 {
		goto S
	}
	aI = aG
T:
	eQ = m.G1
	if eQ == 0 {
		goto U
	}
	cZ = x
	bj = aE
	bk = aI
	aJ = B
	bl = aH
	bm = y
	c0 = bh
	c1 = aF
V:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(c0 == 4) != 0 {
		goto W
	}
	c2 = aJ
X:
	W = c2
	X = bm
c:
	eX = m.G1
	if eX == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 28
	c7 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(t)))
	c9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	da = *(*int32)(unsafe.Add(a, uint32(t)+12))
	db = *(*int32)(unsafe.Add(a, uint32(t)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(t)+20))
	dd = *(*int32)(unsafe.Add(a, uint32(t)+24))
	de = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = c8
	C = de
	bn = c9
	ag = da
	ah = db
	bo = dc
	h = dd
	goto p
b:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = af
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(z))) = Y
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = ae
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 28
	m.StepsLeft = b
	return 0
q:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	g = dl
	goto r
s:
	bp = m.G0
	bq = bp - 16
	m.G0 = bq
	aK = bp
	e = bq
	goto t
u:
	m.StepsLeft = b - 1
	do = Fn5956(m, c)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		Y = c
		Z = C
		aa = aK
		ab = ag
		ac = ah
		ad = e
		ae = h
		af = 0
		goto b
	}
	aL = do
	goto v
w:
	ai = aL
	goto x
y:
	ds = *(*int32)(unsafe.Add(a, uint32(c+12)))
	W = ds
	X = e
	goto c
z:
	if C != 0 {
		i = C
		bA = ai
		goto H
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	bs = 127
	bt = int32(uint32(du)>>22) & bs
	aj = bt
	ak = base.B2i32(bt != bs)
	goto A
B:
	bu = dv
	goto C
D:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(g == 1) != 0 {
		goto Z
	}
	bw = aj
aa:
	al = bw
	goto E
Z:
	m.StepsLeft = b - 1
	dx = Fn1919(m, c)
	a = m.M
	b = m.StepsLeft
	bv = 1
	dy = m.G1
	if dy == bv {
		Y = c
		Z = aj
		aa = ak
		ab = ag
		ac = ah
		ad = e
		ae = h
		af = bv
		goto b
	}
	bw = dx
	goto aa
F:
	bx = 0
	if al < bx {
		aM = bx
		goto e
	}
	by = al & 16777215
	dA = *(*int32)(unsafe.Add(a, _consts[103]))
	if dA <= by {
		aM = 0
		goto e
	}
	dB = *(*int32)(unsafe.Add(a, uint32(by<<4)+uint32(_consts[104])))
	aM = dB
e:
	bz = aM
	goto G
I:
	bB = c + 16
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if bC&8192 != 0 {
		goto ab
	}
	aN = bB
ac:
	bD = bC & 3145728
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bD
	dE = *(*int32)(unsafe.Add(a, uint32(c+12)))
	am = bD
	j = aN
	k = aN + dE
	goto J
ab:
	dD = *(*int32)(unsafe.Add(a, uint32(bB)))
	aN = dD
	goto ac
K:
	if am != 0 {
		cZ = c
		bj = i
		bk = am
		aJ = j
		bl = k
		bm = e
		c0 = g
		c1 = h
		goto V
	}
	n = e + 12
	goto L
M:
	dH = m.G1
	if dH == 2 {
		goto ad
	}
	bE = 0
	bF = f
	u = j
	d = k
	D = f
	bG = f
	p = n
	E = f
	r = i
	F = f
	G = f
ae:
	dX = m.G1
	if dX == 2 {
		goto af
	}
	aO = f
ag:
	d4 = m.G1
	if d4 == 0 {
		goto ah
	}
	ao = bE
	H = bF
	I = bG
ai:
	d5 = m.G1
	if d5 == 0 {
		goto aj
	}
	ap = ao
ak:
	d7 = m.G1
	if d7 == 0 {
		goto al
	}
	bL = f
	J = D
	bM = I
	v = F
	K = G
am:
	bN = ap
	bO = H
	l = u
	bP = bL
	L = bM
	aq = E
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = m.G1
	if d8 == 0 {
		goto ao
	}
	A = bN
	au = bO
	aU = aq
ap:
	eg = m.G1
	b4 = 0
	if base.B2i32(eg == b4)|base.B2i32(aO == b4) != 0 {
		goto aq
	}
	O = aU
ar:
	ej = m.G1
	if ej == 0 {
		goto as
	}
	b8 = A
	b9 = au
	ca = l
	aV = L
at:
	el = m.G1
	if el == 0 {
		a8 = c
		a9 = i
		ba = n
		bb = aV
		bc = j
		bd = k
		be = e
		bf = g
		bg = h
		goto f
	}
	cb = b8
	cc = b9
	cd = ca
	ce = J
	aW = aV
	cf = O
	cg = v
	ch = K
au:
	em = m.G1
	if em == 0 {
		goto av
	}
	aX = cb
	aY = cc
	ax = cd
	aZ = ce
	ay = aW
	a0 = cf
	a1 = cg
	a2 = ch
g:
	en = m.G1
	if en != 0 {
		goto aw
	}
	a3 = base.B2i32(uint32(d) <= uint32(ax))
ax:
	eo = m.G1
	if eo == 0 {
		goto ay
	}
	a4 = a3
	ci = ay
az:
	a5 = aY
	P = ax
	az = ci
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(aO == 1) != 0 {
		goto aB
	}
	a6 = a5
aC:
	es = m.G1
	if es == 0 {
		goto aD
	}
	a7 = az
aE:
	ew = m.G1
	if ew == 0 {
		a8 = c
		a9 = i
		ba = n
		bb = a7
		bc = j
		bd = k
		be = e
		bf = g
		bg = h
		goto f
	}
	cn = a7
aF:
	ex = m.G1
	if ex == 0 {
		goto aG
	}
aH:
	co = c
	cp = i
	cq = n
	cr = cn
	cs = j
	ct = k
	cu = e
	cv = g
	cw = h
aI:
	ey = m.G1
	if ey != 0 {
		goto aJ
	}
	cx = 0
aK:
	a8 = co
	a9 = cp
	ba = cq
	bb = cx
	bc = cs
	bd = ct
	be = cu
	bf = cv
	bg = cw
f:
	ez = m.G1
	if ez == 0 {
		Q = a8
		R = a9
		S = ba
		aB = bc
		T = bd
		U = be
		aC = bf
		V = bg
		aD = bb
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eJ = m.G1
	if eJ == 1 {
		Y = Q
		Z = R
		aa = S
		ab = aB
		ac = T
		ad = U
		ae = V
		af = 2
		goto b
	}
	x = Q
	aE = R
	cP = S
	B = aD
	cQ = T
	y = U
	bh = aC
	aF = V
	goto N
ad:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 44
	dL = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(o)))
	dN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(o)+20))
	dS = *(*int32)(unsafe.Add(a, uint32(o)+24))
	dT = *(*int32)(unsafe.Add(a, uint32(o)+28))
	dU = *(*int32)(unsafe.Add(a, uint32(o)+32))
	dV = *(*int32)(unsafe.Add(a, uint32(o)+36))
	dW = *(*int32)(unsafe.Add(a, uint32(o)+40))
	bE = dQ
	bF = dR
	u = dM
	d = dN
	D = dW
	bG = dS
	p = dP
	E = dT
	r = dO
	F = dU
	G = dV
	goto ae
h:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = cO
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(q))) = cC
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = cA
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = cB
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = cF
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = cH
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = cL
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = cM
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = cE
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 44
	Q = cy
	R = cz
	S = cD
	aB = cG
	T = cI
	U = cJ
	aC = cK
	V = cN
	aD = 0
	goto d
af:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	aO = d3
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(r+12)))
	an = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if aP != an {
		ao = base.B2i32(aP != 1)
		H = aP
		I = an
		goto ai
	}
	bH = d - u
	bI = base.I32_div_s(bH, an)
	Q = c
	R = i
	S = n
	aB = j
	T = k
	U = e
	aC = g
	V = h
	aD = bI + base.B2i32(bH != an*bI)
	goto d
aj:
	if ao != 0 {
		aX = ao
		aY = H
		ax = u
		aZ = D
		ay = I
		a0 = E
		a1 = F
		a2 = G
		goto g
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(r+71))))
	bJ = d6 & 1
	if bJ != 0 {
		aX = bJ
		aY = H
		ax = u
		aZ = D
		ay = I
		a0 = E
		a1 = F
		a2 = G
		goto g
	}
	ap = base.B2i32(uint32(d) <= uint32(u))
	goto ak
al:
	if ap != 0 {
		cb = ap
		cc = H
		cd = u
		ce = D
		aW = I
		cf = E
		cg = F
		ch = G
		goto au
	}
	bK = 1
	bL = bK
	J = d - 2
	bM = 0
	v = d - 3
	K = d - bK
	goto am
ao:
	d9 = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if d9 < 0 {
		goto aL
	}
	if d-l < 4 {
		aT = l
		N = aq
		goto i
	}
	aQ = l & 3
	bQ = 0
	bR = base.B2i32(aQ == bQ)
	if bR == bQ {
		goto aM
	}
	as = l
	bZ = bR
aN:
	if uint32(v) <= uint32(as) {
		aT = as
		N = bZ
		goto i
	}
	at = as
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = *(*int32)(unsafe.Add(a, uint32(at)))
	b0 = ec & -2139062144
	b1 = 0
	aR = base.B2i32(b0 == b1)
	if aR == b1 {
		goto aP
	}
	aS = at + 4
	if uint32(aS) < uint32(v) {
		at = aS
		goto aO
	}
	aT = aS
	N = aR
i:
	switch d - aT - 1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto aQ
	default:
	}
l:
	if bP != 0 {
		goto aR
	}
aS:
	Q = c
	R = i
	S = n
	aB = j
	T = k
	U = e
	aC = g
	V = h
	aD = d + L - l
	goto d
m:
	A = b2
	au = 1
	aU = b3
	goto ap
aL:
	b2 = l
	b3 = aq
	goto m
a:
	if s != 0 {
		b2 = s
		b3 = w
		goto m
	}
	goto l
aM:
	ar = l - aQ + 4
	switch aQ - 2 {
	case 0:
		goto aT
	case 1:
		goto aU
	default:
	}
	bS = ar - 3
	bT = int32(*(*int8)(unsafe.Add(a, uint32(bS))))
	ea = base.B2i32(bT < 0)
	if bT < 0 {
		s = bS
		w = ea
		goto a
	}
aT:
	bU = ar - 2
	bV = int32(*(*int8)(unsafe.Add(a, uint32(bU))))
	eb = base.B2i32(bV < 0)
	if bV < 0 {
		s = bU
		w = eb
		goto a
	}
aU:
	bW = ar - 1
	bX = int32(*(*int8)(unsafe.Add(a, uint32(bW))))
	bY = base.B2i32(bX < 0)
	if bX < 0 {
		s = bW
		w = bY
		goto a
	}
	as = ar
	bZ = bY
	goto aN
aP:
	s = at + int32(uint32(base.I32_ctz(b0))>>3)
	w = aR
	goto a
j:
	ef = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	if 0 <= ef {
		goto l
	}
	s = K
	w = N
	goto a
k:
	ee = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	if ee < 0 {
		s = J
		w = N
		goto a
	}
	goto j
aQ:
	ed = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if ed < 0 {
		s = v
		w = N
		goto a
	}
	goto k
aR:
	*(*int32)(unsafe.Add(a, uint32(p))) = 1048576
	goto aS
aq:
	m.StepsLeft = b - 1
	eh = Fn1960(m, A, d, r)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		cy = c
		cz = i
		cA = A
		cB = au
		cC = l
		cD = n
		cE = J
		cF = L
		cG = j
		cH = aU
		cI = k
		cJ = e
		cK = g
		cL = v
		cM = K
		cN = h
		cO = 0
		goto h
	}
	O = eh
	goto ar
as:
	if O <= 0 {
		goto aV
	}
	ek = *(*int32)(unsafe.Add(a, uint32(p)))
	av = O
	b5 = ek | 2097152
aW:
	*(*int32)(unsafe.Add(a, uint32(p))) = b5
	b6 = A + (L - l) + 1
	aw = A + av
	b7 = base.B2i32(uint32(aw) < uint32(d))
	if uint32(aw) < uint32(d) {
		bN = b7
		bO = av
		l = aw
		bP = 0
		L = b6
		aq = O
		goto an
	}
	b8 = b7
	b9 = av
	ca = aw
	aV = b6
	goto at
aV:
	av = au
	b5 = 3145728
	goto aW
av:
	*(*int32)(unsafe.Add(a, uint32(p))) = 1048576
	co = c
	cp = i
	cq = n
	cr = aW
	cs = j
	ct = k
	cu = e
	cv = g
	cw = h
	goto aI
aw:
	a3 = aX
	goto ax
ay:
	if a3 != 0 {
		cn = ay
		goto aF
	}
	a4 = r + 12
	ci = 0
	goto az
aB:
	m.StepsLeft = b - 1
	eq = Fn1960(m, P, d, r)
	a = m.M
	b = m.StepsLeft
	cj = 1
	er = m.G1
	if er == cj {
		cy = c
		cz = i
		cA = a4
		cB = a5
		cC = P
		cD = n
		cE = aZ
		cF = az
		cG = j
		cH = a0
		cI = k
		cJ = e
		cK = g
		cL = a1
		cM = a2
		cN = h
		cO = cj
		goto h
	}
	a6 = eq
	goto aC
aD:
	ck = az + 1
	if 0 < a6 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 3145728
	eu = *(*int32)(unsafe.Add(a, uint32(a4)))
	cl = eu + P
	if uint32(d) < uint32(cl) {
		goto aY
	}
	cm = cl
aZ:
	aA = cm
a0:
	ev = base.B2i32(uint32(aA) < uint32(d))
	if uint32(aA) < uint32(d) {
		a5 = ev
		P = aA
		az = ck
		goto aA
	}
	a7 = ck
	goto aE
aX:
	et = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = et | 2097152
	aA = a6 + P
	goto a0
aY:
	cm = d
	goto aZ
aG:
	*(*int32)(unsafe.Add(a, uint32(p))) = 2097152
	goto aH
aJ:
	cx = cr
	goto aK
O:
	aG = cP
	aH = cQ
	cU = aF
	goto P
Q:
	cV = eK
	goto R
S:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(bh == 3) != 0 {
		goto a1
	}
	cW = aG
a2:
	aI = cW
	goto T
a1:
	m.StepsLeft = b - 1
	eO = Fn1919(m, x)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		Y = x
		Z = aE
		aa = aG
		ab = B
		ac = aH
		ad = y
		ae = aF
		af = 3
		goto b
	}
	cW = eO
	goto a2
U:
	cX = 0
	if aI < cX {
		bi = cX
		goto n
	}
	cY = aI & 16777215
	eR = *(*int32)(unsafe.Add(a, _consts[103]))
	if eR <= cY {
		bi = 0
		goto n
	}
	eS = *(*int32)(unsafe.Add(a, uint32(cY<<4)+uint32(_consts[104])))
	bi = eS
n:
	if bi != aE {
		W = B
		X = y
		goto c
	}
	eT = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aH | eT&-3145729
	W = B
	X = y
	goto c
W:
	m.StepsLeft = b - 1
	eV = Fn5954(m, aJ, bl, bj, bk)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		Y = cZ
		Z = bj
		aa = bk
		ab = aJ
		ac = bl
		ad = bm
		ae = c1
		af = 4
		goto b
	}
	c2 = eV
	goto X
Y:
	m.G0 = X + 16
	m.StepsLeft = b
	return W
}
func Fn6003(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, dl, dm, dn, do, dp, s, dq, dr, ds, dt, du, dv, dw, dx, dy int32
	var dz, dA, o, K, L, b1, a9, b2, V, b3, D, t, r, dB, dC, dD int32
	var dE, dF, dG, dH, e, dI, b4, b5, dJ, ba, c, W, dK, b6, dL, b7 int32
	var dM, dN, bb, dO, d, dP, b8, ag, ah, dQ, b9, ca, ai, aj, dR, cb int32
	var dS, dT, cc, dU, cd, ak, dV, ce, cf, cg, dW, dX, bc, dY, dZ, d0 int32
	var ch, al, am, an, d1, d2, d3, bd, d4, d5, ci, cj, ao, be, X, d6 int32
	var ap, d7, aq, ck, d8, bf, cl, d9, bg, bh, cm, cn, bi, bj, ar, co int32
	var ea, cp, cq, bk, cr, cs, ct, eb, ec, as, bl, N, Y, ed, ee, ef int32
	var bm, eg, Z, aa, eh, ei, ej, p, ek, el, q, em, ab, en, eo, ep int32
	var eq, er, O, es, et, eu, ev, ew, ex, bn, P, at, cu, au, av, ey int32
	var ez, eA, eB, eC, eD, eE, ac, eF, eG, aw, ax, E, eH, cv, eI, eJ int32
	var cw, eK, eL, ay, eM, cx, eN, eO, bo, cy, eP, eQ, cz, cA, eR, az int32
	var aA, aB, eS, eT, eU, ad, eV, bp, eW, eX, aC, eY, eZ, e0, aD, e1 int32
	var cB, aE, aF, aG, aH, aI, e2, e3, e4, e5, e6, e7, Q, e8, e9, fa int32
	var cC, fb, R, fc, aJ, fd, cD, fe, cE, cF, F, G, S, bq, ff, fg int32
	var cG, fh, fi, fj, fk, fl, aK, fm, fn, fo, fp, br, bs, ae, cH, fq int32
	var fr, fs, ft, fu, fv, fw, cI, fx, fy, bt, bu, fz, cJ, fA, fB, cK int32
	var fC, fD, fE, fF, fG, fH, fI, aL, fJ, fK, fL, cL, fM, aM, fN, fO int32
	var fP, aN, fQ, cM, aO, cN, bv, bw, bx, fR, by, fS, fT, fU, fV, fW int32
	var bz, fX, fY, fZ, af, cO, cP, f0, f1, f2, f3, f4, f5, f6, cQ, f7 int32
	var cR, f8, aP, aQ, f9, cS, bA, ga, gb, H, gc, bB, cT, gd, cU, cV int32
	var ge, gf, gg, gh, gi, gj, bC, gk, gl, gm, cW, gn, cX, bD, I, x int32
	var y, gp, cY, aR, gq, cZ, gr, gs, gt, gu, gv, bE, gw, gx, gy, aS int32
	var bF, bG, gz, gA, gB, gC, gD, gE, gF, gG, c0, c1, gH, gI, c2, gJ int32
	var gK, gL, gM, gN, gO, gP, bH, gQ, gR, gS, c3, gT, aT, gU, gV, gW int32
	var aU, gX, c4, bI, aV, gY, bJ, gZ, g0, g1, g2, g3, aW, g4, g5, g6 int32
	var g7, aX, bK, bL, bM, g8, g9, ha, hb, hc, hd, he, hf, c5, c6, hg int32
	var hh, c7, hi, hj, hk, hl, hm, hn, ho, aY, hp, hq, hr, c8, hs, T int32
	var ht, aZ, hu, c9, hv, hw, hx, hy, hz, bN, hA, hB, hC, a0, bO, bP int32
	var hD, hE, hF, hG, hH, hI, hJ, hK, da, db, hL, hM, dc, hN, hO, hP int32
	var hQ, hR, hS, hT, bQ, hU, hV, hW, dd, hX, a1, hY, hZ, h0, a2, h1 int32
	var de, df, U, J, z, A, B, C, h2, h3, a3, h4, h5, h6, bR, h7 int32
	var bS, a4, h8, bT, h9, ia, ib, ic, id, a5, ie, ig, ih, ii, a6, bU int32
	var bV, bW, ij, ik, il, im, in, io, ip, iq, dg, dh, ir, is, di, it int32
	var iu, iv, iw, ix, iy, iz, a7, iA, iB, iC, dj, iD, v, iE, iF, a8 int32
	var iG, iH, iI, bX, iJ, bY, iK, iL, iM, iN, iO, bZ, iP, b0, iQ, dk int32
	var iR, f, g, h, i, j, k, l, n, iS, iT, iU, iV, iW, iX, u int32
	var iY, iZ, i0 int32
	w = 0
	dl = m.G1
	if dl == 2 {
		goto p
	}
	o = l0
	K = l1
	L = l2
	b1 = w
	a9 = w
	b2 = w
	V = w
	b3 = w
	D = w
	t = w
	r = w
q:
	dB = m.G1
	if dB == 2 {
		goto r
	}
	e = w
s:
	dI = m.G1
	if dI == 0 {
		goto t
	}
	ba = b1
	c = b2
	W = b3
u:
	dK = m.G1
	if W != 0 {
		goto v
	}
	b6 = 1
w:
	if b6 != 0 {
		goto x
	}
	d = W
y:
	dP = m.G1
	if dP == 0 {
		goto z
	}
	ag = ba
	ah = a9
A:
	dQ = m.G1
	if dQ == 0 {
		goto B
	}
	ai = ag
	aj = ah
C:
	dR = m.G1
	if aj != 0 {
		goto D
	}
	cb = 1
E:
	if cb != 0 {
		goto F
	}
	ak = ai
G:
	dV = m.G1
	if dV == 0 {
		goto H
	}
	al = ak
	am = aj
	an = V
I:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(e == 2) != 0 {
		goto J
	}
	bd = am
K:
	d4 = m.G1
	if d4 == 0 {
		goto L
	}
	cj = al
M:
	ao = cj
	be = bd
	X = an
N:
	d6 = m.G1
	if d6 != 0 {
		goto O
	}
	ap = base.B2i32(be != 1048576)
P:
	d7 = m.G1
	if d7 == 0 {
		goto Q
	}
	as = ao
	bl = ap
	N = X
	Y = D
R:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(e == 3) != 0 {
		goto S
	}
	bm = as
T:
	eg = m.G1
	if eg == 0 {
		goto U
	}
	Z = bm
	aa = bl
V:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(e == 4) != 0 {
		goto W
	}
	p = t
X:
	ek = m.G1
	if ek == 0 {
		goto Y
	}
	q = Y
Z:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(e == 5) != 0 {
		goto aa
	}
	R = aa
ab:
	fc = m.G1
	if fc != 0 {
		goto ac
	}
	aJ = base.B2i32(R&1 == 0)
ad:
	fd = m.G1
	if fd == 0 {
		goto ae
	}
	cE = aJ
	cF = R
	F = r
af:
	G = cE
	S = cF
	bq = N
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = m.G1
	if ff == 0 {
		goto ah
	}
ai:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(e == 6) != 0 {
		goto aj
	}
	aM = bq
ak:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(e == 7) != 0 {
		goto al
	}
	aN = aM
am:
	fQ = m.G1
	if fQ == 0 {
		goto an
	}
	bv = G
	bw = S
	bx = aN
ao:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(e == 8) != 0 {
		goto ap
	}
	cX = bw
aq:
	bD = bv
	I = cX
	x = bx
	y = F
d:
	gp = m.G1
	if gp == 0 {
		goto ar
	}
	aR = bD
as:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(e == 9) != 0 {
		goto at
	}
	aT = aR
au:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(e == 10) != 0 {
		goto av
	}
	aU = aT
aw:
	gX = m.G1
	if aU != 0 {
		goto ax
	}
	c4 = 1
ay:
	if c4 == 0 {
		U = aU
		J = I
		z = x
		A = q
		B = p
		C = y
		goto b
	}
	bI = aU
	aV = I
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(e == 11) != 0 {
		goto aA
	}
	T = aV
aB:
	ht = m.G1
	if ht == 0 {
		goto aC
	}
	aZ = bI
aD:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(e == 12) != 0 {
		goto aE
	}
	a1 = aZ
aF:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(e == 13) != 0 {
		goto aG
	}
	a2 = a1
aH:
	h1 = m.G1
	if h1 == 0 {
		goto aI
	}
	df = a2
aJ:
	U = df
	J = T
	z = x
	A = q
	B = p
	C = y
b:
	h2 = m.G1
	if h2 == 0 {
		goto aK
	}
	a3 = U
aL:
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(e == 14) != 0 {
		goto aM
	}
	bR = J
aN:
	h7 = m.G1
	if h7 == 0 {
		goto aO
	}
aP:
	bS = a3
	a4 = bR
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(e == 15) != 0 {
		goto aR
	}
	v = a4
aS:
	iE = m.G1
	if iE == 0 {
		goto aT
	}
	a8 = bS
aU:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(e == 16) != 0 {
		goto aV
	}
	bX = a8
aW:
	iJ = m.G1
	if iJ == 0 {
		goto aX
	}
	bY = bX
aY:
	iK = m.G1
	if iK == 0 {
		goto aZ
	}
a0:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(e == 17) != 0 {
		goto a1
	}
	bZ = v
a2:
	iP = m.G1
	if iP == 0 {
		goto a3
	}
a4:
	b0 = bZ
a5:
	iQ = m.G1
	if iQ == 0 {
		goto a6
	}
e:
	iR = m.G1
	if iR == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 44
	dp = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(s)))
	dr = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(s)+16))
	du = *(*int32)(unsafe.Add(a, uint32(s)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(s)+24))
	dw = *(*int32)(unsafe.Add(a, uint32(s)+28))
	dx = *(*int32)(unsafe.Add(a, uint32(s)+32))
	dy = *(*int32)(unsafe.Add(a, uint32(s)+36))
	dz = *(*int32)(unsafe.Add(a, uint32(s)+40))
	dA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	o = dq
	K = dA
	L = dr
	b1 = ds
	a9 = dt
	b2 = du
	V = dv
	b3 = dw
	D = dx
	t = dy
	r = dz
	goto q
a:
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = n
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW + 4
	iX = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(u))) = o
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = l
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 44
	m.StepsLeft = b
	return 0
r:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	e = dH
	goto s
t:
	b4 = m.G0
	b5 = b4 - 48
	m.G0 = b5
	dJ = *(*int32)(unsafe.Add(a, _consts[106]))
	ba = b4
	c = b5
	W = dJ
	goto u
v:
	b6 = dK
	goto w
x:
	dL = m.G1
	b7 = 0
	if base.B2i32(dL == b7)|base.B2i32(e == b7) != 0 {
		goto a8
	}
	bb = W
a9:
	dO = m.G1
	if dO == 0 {
		goto ba
	}
bb:
	d = bb
	goto y
a8:
	m.StepsLeft = b - 1
	dM = Fn6292(m, 16886056, 4)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		f = ba
		g = a9
		h = V
		i = W
		j = D
		k = t
		l = r
		n = 0
		goto a
	}
	bb = dM
	goto a9
ba:
	*(*int32)(unsafe.Add(a, _consts[106])) = bb
	goto bb
z:
	b8 = *(*int32)(unsafe.Add(a, uint32(o)))
	ag = b8
	ah = b8 & 3145728
	goto A
B:
	if ah != 0 {
		ao = ag
		be = ah
		X = V
		goto N
	}
	b9 = 127
	ca = int32(uint32(ag)>>22) & b9
	ai = ca
	aj = base.B2i32(ca != b9)
	goto C
D:
	cb = dR
	goto E
F:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(e == 1) != 0 {
		goto bc
	}
	cd = ai
bd:
	ak = cd
	goto G
bc:
	m.StepsLeft = b - 1
	dT = Fn1919(m, o)
	a = m.M
	b = m.StepsLeft
	cc = 1
	dU = m.G1
	if dU == cc {
		f = ai
		g = aj
		h = V
		i = d
		j = D
		k = t
		l = r
		n = cc
		goto a
	}
	cd = dT
	goto bd
H:
	ce = o + 16
	cf = 0
	if ak < cf {
		bc = cf
		goto f
	}
	cg = ak & 16777215
	dW = *(*int32)(unsafe.Add(a, _consts[103]))
	if dW <= cg {
		bc = 0
		goto f
	}
	dX = *(*int32)(unsafe.Add(a, uint32(cg<<4)+uint32(_consts[104])))
	bc = dX
f:
	dY = *(*int32)(unsafe.Add(a, uint32(o+12)))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if dZ&32 != 0 {
		goto be
	}
	ch = ce
bf:
	al = bc
	am = ch
	an = dY
	goto I
be:
	d0 = *(*int32)(unsafe.Add(a, uint32(ce)))
	ch = d0
	goto bf
J:
	m.StepsLeft = b - 1
	d2 = Fn5894(m, am, an, al)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		f = al
		g = am
		h = an
		i = d
		j = D
		k = t
		l = r
		n = 2
		goto a
	}
	bd = d2
	goto K
L:
	d5 = *(*int32)(unsafe.Add(a, uint32(o)))
	ci = bd | d5&-3145729
	*(*int32)(unsafe.Add(a, uint32(o))) = ci
	cj = ci
	goto M
O:
	ap = be
	goto P
Q:
	if ap != 0 {
		U = ao
		J = ap
		z = X
		A = D
		B = t
		C = r
		goto b
	}
	aq = o + 16
	if ao&8192 == 0 {
		goto bg
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aq)))
	cl = int32(*(*int8)(unsafe.Add(a, uint32(bf))))
	d9 = base.B2i32(uint32(cl-58) < 4294967286)
	if uint32(cl-58) < 4294967286 {
		U = d9
		J = bf
		z = X
		A = D
		B = t
		C = r
		goto b
	}
	bg = bf
bh:
	bh = o + 12
	cm = *(*int32)(unsafe.Add(a, uint32(bh)))
	cn = 0
	bi = base.B2i32(cm <= cn)
	if bi == cn {
		goto bi
	}
	cs = bg
	ct = bi
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = -1065345019
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 18790481920
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 16882888
	eb = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eb
	ec = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+46)) = uint16(ec)
	as = c + 20
	bl = cs
	N = ct
	Y = bh
	goto R
bg:
	ck = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	d8 = base.B2i32(4294967286 <= uint32(ck-58))
	if 4294967286 <= uint32(ck-58) {
		bg = aq
		goto bh
	}
	U = d8
	J = aq
	z = X
	A = D
	B = t
	C = r
	goto b
bi:
	bj = cm + 1
	ar = bg
	co = bi
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = int32(*(*int8)(unsafe.Add(a, uint32(ar))))
	if uint32(ea-58) < 4294967286 {
		U = bj
		J = ar
		z = co
		A = bh
		B = t
		C = r
		goto b
	}
	cp = 1
	cq = ar + cp
	bk = bj - cp
	cr = base.B2i32(2 <= bk)
	if 2 <= bk {
		bj = bk
		ar = cq
		co = cr
		goto bk
	}
	cs = cq
	ct = cr
	goto bj
S:
	m.StepsLeft = b - 1
	ee = Fn5883(m, as)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		f = as
		g = bl
		h = N
		i = d
		j = Y
		k = t
		l = r
		n = 3
		goto a
	}
	bm = ee
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bm
	Z = c + 46
	aa = c + 20
	goto V
W:
	m.StepsLeft = b - 1
	ei = Fn5867(m, 18654384, aa, Z)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		f = Z
		g = aa
		h = N
		i = d
		j = Y
		k = t
		l = r
		n = 4
		goto a
	}
	p = ei
	goto X
Y:
	el = *(*int32)(unsafe.Add(a, uint32(Y)))
	q = el
	goto Z
aa:
	ab = 0
	en = m.G1
	if en == 2 {
		goto bl
	}
	bn = o
	P = 10
	at = ab
	cu = ab
	au = ab
	av = ab
bm:
	ey = m.G1
	if ey == 2 {
		goto bn
	}
	ac = ab
bo:
	eF = m.G1
	if eF == 0 {
		goto bp
	}
	ax = bn
	E = cu
bq:
	eH = m.G1
	cv = 0
	if base.B2i32(eH == cv)|base.B2i32(ac == cv) != 0 {
		goto br
	}
	cw = ax
bs:
	eK = m.G1
	if eK == 0 {
		goto bt
	}
	ay = cw
bu:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(ac == 1) != 0 {
		goto bv
	}
bw:
	eO = m.G1
	if eO == 0 {
		goto bx
	}
	az = ay
	aA = au
	aB = av
by:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(ac == 2) != 0 {
		goto bz
	}
	ad = az
bA:
	eV = m.G1
	if eV != 0 {
		goto bB
	}
	bp = base.B2i32(at == 0)
bC:
	eW = m.G1
	if eW == 0 {
		goto bD
	}
	aC = ad
bE:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(ac == 3) != 0 {
		goto bF
	}
bG:
	e0 = m.G1
	if e0 == 0 {
		goto bH
	}
	aD = aC
g:
	e1 = m.G1
	if e1 == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fb = m.G1
	if fb == 1 {
		f = Z
		g = aa
		h = N
		i = d
		j = q
		k = p
		l = r
		n = 5
		goto a
	}
	R = cC
	goto ab
bl:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 24
	er = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(O)))
	et = *(*int32)(unsafe.Add(a, uint32(O)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(O)+16))
	ew = *(*int32)(unsafe.Add(a, uint32(O)+20))
	ex = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bn = es
	P = ex
	at = et
	cu = eu
	au = ev
	av = ew
	goto bm
c:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = aI
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aE
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = aH
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 24
	cC = 0
	goto h
bn:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	ac = eE
	goto bo
bp:
	eG = m.G0
	aw = eG - 16
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = bn
	ax = aw + 12
	E = aw
	goto bq
br:
	m.StepsLeft = b - 1
	eI = Fn5960(m, ax)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		aE = ax
		aF = P
		aG = au
		aH = av
		aI = 0
		goto c
	}
	cw = eI
	goto bs
bt:
	eL = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ay = eL
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn5964(m, ay)
	a = m.M
	b = m.StepsLeft
	cx = 1
	eN = m.G1
	if eN == cx {
		aE = ay
		aF = P
		aG = au
		aH = av
		aI = cx
		goto c
	}
	goto bw
bx:
	bo = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cy = bo + 16
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+1)))
	if eP&32 != 0 {
		goto bJ
	}
	cz = cy
bK:
	if at != 0 {
		goto bL
	}
	cA = E + 8
bM:
	eR = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	az = eR
	aA = cz
	aB = cA
	goto by
bJ:
	eQ = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = eQ
	goto bK
bL:
	cA = 0
	goto bM
bz:
	m.StepsLeft = b - 1
	eT = Fn1633(m, aA, az, aB, 0, P, 7)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		aE = az
		aF = P
		aG = aA
		aH = aB
		aI = 2
		goto c
	}
	ad = eT
	goto bA
bB:
	bp = P
	goto bC
bD:
	if bp != 0 {
		aD = ad
		goto g
	}
	if ad != 2 {
		aD = ad
		goto g
	}
	eX = *(*int32)(unsafe.Add(a, uint32(E)+12))
	aC = eX
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn1638(m, aC)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		aE = aC
		aF = bp
		aG = aA
		aH = aB
		aI = 3
		goto c
	}
	goto bG
bH:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	m.G0 = E + 16
	if aD == 2 {
		goto bN
	}
	cB = aD
bO:
	cC = cB
	goto h
bN:
	cB = 1
	goto bO
ac:
	aJ = Z
	goto ad
ae:
	if aJ != 0 {
		bD = aJ
		I = R
		x = N
		y = r
		goto d
	}
	cD = 1
	fe = *(*int32)(unsafe.Add(a, _consts[58]))
	cE = R | cD
	cF = R >> (uint(cD) % 32)
	F = fe
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	goto ai
aj:
	cG = 0
	fh = m.G1
	if fh == 2 {
		goto bP
	}
	br = F
	bs = 16874501
	ae = c
	cH = cG
bQ:
	fq = m.G1
	if fq == 2 {
		goto bR
	}
	cI = cG
bS:
	fx = m.G1
	if fx == 0 {
		goto bT
	}
	bu = cH
bU:
	fz = m.G1
	cJ = 0
	if base.B2i32(fz == cJ)|base.B2i32(cI == cJ) != 0 {
		goto bV
	}
	cK = ae
bW:
	fC = m.G1
	if fC == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fM = m.G1
	if fM == 1 {
		f = G
		g = S
		h = bq
		i = d
		j = q
		k = p
		l = F
		n = 6
		goto a
	}
	aM = cL
	goto ak
bP:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 16
	fl = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(aK)))
	fn = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	br = fm
	bs = fn
	ae = fo
	cH = fp
	goto bQ
bY:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = 0
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = br
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = bu
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 16
	cL = 0
	goto i
bR:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	cI = fw
	goto bS
bT:
	fy = m.G0
	bt = fy - 16
	m.G0 = bt
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = ae
	bu = bt
	goto bU
bV:
	m.StepsLeft = b - 1
	fA = Fn5793(m, br, bs, ae)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		goto bY
	}
	cK = fA
	goto bW
bX:
	m.G0 = bu + 16
	cL = cK
	goto i
al:
	m.StepsLeft = b - 1
	fO = m.T0[K].(func(*base.Module, int32, int32) int32)(m, aM, L)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		f = G
		g = S
		h = aM
		i = d
		j = q
		k = p
		l = F
		n = 7
		goto a
	}
	aN = fO
	goto am
an:
	if aN != 0 {
		goto bZ
	}
	cM = G + 2
	aO = S + 1
	cN = base.B2i32(aO != 1073741824)
	if aO != 1073741824 {
		G = cM
		S = aO
		bq = cN
		goto ag
	}
	bv = cM
	bw = aO
	bx = cN
	goto ao
bZ:
	bD = G
	I = G
	x = aN
	y = F
	goto d
ap:
	by = 0
	fS = m.G1
	if fS == 2 {
		goto b0
	}
	af = 1073741824
	cO = by
	cP = by
b1:
	f0 = m.G1
	if f0 == 2 {
		goto b2
	}
	cQ = by
b3:
	f7 = m.G1
	if f7 == 0 {
		goto b4
	}
	aP = cO
	aQ = cP
b5:
	f9 = m.G1
	cS = 0
	if base.B2i32(f9 == cS)|base.B2i32(cQ == cS) != 0 {
		goto b6
	}
	H = aP
b7:
	gc = m.G1
	if gc == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gn = m.G1
	if gn == 1 {
		f = bv
		g = bw
		h = bx
		i = d
		j = q
		k = p
		l = F
		n = 8
		goto a
	}
	cX = cW
	goto aq
b0:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 12
	fW = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(fW)))
	fX = *(*int32)(unsafe.Add(a, uint32(bz)))
	fY = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	af = fX
	cO = fY
	cP = fZ
	goto b1
b9:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = 0
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 4
	gj = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = af
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = aQ
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 12
	cW = 0
	goto j
b2:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	cQ = f6
	goto b3
b4:
	cR = af >> 31
	f8 = *(*int32)(unsafe.Add(a, _consts[32]))
	aP = f8
	aQ = cR ^ af - cR
	goto b5
b6:
	bA = 1
	m.StepsLeft = b - 1
	ga = Fn1604(m, aP, bA, bA)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == bA {
		goto b9
	}
	H = ga
	goto b7
b8:
	bB = *(*int32)(unsafe.Add(a, uint32(H)))
	if bB&16384 != 0 {
		goto ca
	}
	gd = *(*int32)(unsafe.Add(a, uint32(H+16)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = aQ
	cU = bB
	cV = 1
cb:
	*(*int32)(unsafe.Add(a, uint32(H+12))) = cV
	if af < 0 {
		goto cc
	}
cd:
	cW = H
	goto j
ca:
	cT = bB&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(H))) = cT
	cU = cT
	cV = aQ
	goto cb
cc:
	*(*int32)(unsafe.Add(a, uint32(H))) = cU & -8193
	goto cd
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I
	cY = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q<<(uint(cY)%32) | cY
	aR = c + 20
	goto as
at:
	cZ = 2
	gr = m.G1
	if gr == cZ {
		goto ce
	}
	aS = cZ
	bF = aR
	bG = p
cf:
	gz = m.G1
	gA = m.G1
	if gA == 2 {
		goto cg
	}
	c0 = 0
ch:
	if base.B2i32(gz == 0)|base.B2i32(c0 == 0) != 0 {
		goto ci
	}
	c2 = aS
cj:
	gJ = m.G1
	if gJ == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gT = m.G1
	if gT == 1 {
		f = aR
		g = I
		h = x
		i = d
		j = q
		k = p
		l = y
		n = 9
		goto a
	}
	aT = c3
	goto au
ce:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 12
	gv = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = *(*int32)(unsafe.Add(a, uint32(bE)))
	gx = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	aS = gw
	bF = gx
	bG = gy
	goto cf
cl:
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = c1
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 4
	gP = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = aS
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = bG
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 12
	c3 = 0
	goto k
cg:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 4
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	c0 = gG
	goto ch
ci:
	c1 = 0
	m.StepsLeft = b - 1
	gH = Fn5789(m, aS, bF, bG, c1)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		goto cl
	}
	c2 = gH
	goto cj
ck:
	c3 = c2
	goto k
av:
	m.StepsLeft = b - 1
	gV = m.T0[K].(func(*base.Module, int32, int32) int32)(m, aT, L)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		f = aT
		g = I
		h = x
		i = d
		j = q
		k = p
		l = y
		n = 10
		goto a
	}
	aU = gV
	goto aw
ax:
	c4 = gX
	goto ay
aA:
	bJ = 0
	gZ = m.G1
	if gZ == 2 {
		goto cm
	}
	aX = aV
	bK = d
	bL = bJ
	bM = bJ
cn:
	g8 = m.G1
	g9 = m.G1
	if g9 == 2 {
		goto co
	}
	c5 = bJ
cp:
	if base.B2i32(g8 == 0)|base.B2i32(c5 == 0) != 0 {
		goto cq
	}
	c7 = aX
cr:
	hi = m.G1
	if hi == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hs = m.G1
	if hs == 1 {
		f = bI
		g = aV
		h = x
		i = d
		j = q
		k = p
		l = y
		n = 11
		goto a
	}
	T = c8
	goto aB
cm:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 16
	g3 = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(g3)))
	g4 = *(*int32)(unsafe.Add(a, uint32(aW)))
	g5 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	aX = g4
	bK = g5
	bL = g6
	bM = g7
	goto cn
ct:
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = 0
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 4
	ho = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = bM
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 16
	c8 = 0
	goto l
co:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 4
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	c5 = hf
	goto cp
cq:
	c6 = 1
	m.StepsLeft = b - 1
	hg = Fn7002(m, aX, bK, bL, bM, c6)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == c6 {
		goto ct
	}
	c7 = hg
	goto cr
cs:
	c8 = c7
	goto l
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = T
	aZ = c + 20
	goto aD
aE:
	c9 = 2
	hv = m.G1
	if hv == c9 {
		goto cu
	}
	a0 = c9
	bO = aZ
	bP = p
cv:
	hD = m.G1
	hE = m.G1
	if hE == 2 {
		goto cw
	}
	da = 0
cx:
	if base.B2i32(hD == 0)|base.B2i32(da == 0) != 0 {
		goto cy
	}
	dc = a0
cz:
	hN = m.G1
	if hN == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hX = m.G1
	if hX == 1 {
		f = aZ
		g = T
		h = x
		i = d
		j = q
		k = p
		l = y
		n = 12
		goto a
	}
	a1 = dd
	goto aF
cu:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 12
	hz = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(hz)))
	hA = *(*int32)(unsafe.Add(a, uint32(bN)))
	hB = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	a0 = hA
	bO = hB
	bP = hC
	goto cv
cB:
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = db
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 4
	hT = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = a0
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = bP
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 12
	dd = 0
	goto m
cw:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 4
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	da = hK
	goto cx
cy:
	db = 0
	m.StepsLeft = b - 1
	hL = Fn5789(m, a0, bO, bP, db)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		goto cB
	}
	dc = hL
	goto cz
cA:
	dd = dc
	goto m
aG:
	m.StepsLeft = b - 1
	hZ = m.T0[K].(func(*base.Module, int32, int32) int32)(m, a1, L)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		f = a1
		g = T
		h = x
		i = d
		j = q
		k = p
		l = y
		n = 13
		goto a
	}
	a2 = hZ
	goto aH
aI:
	de = base.B2i32(a2 == 0)
	if a2 == 0 {
		bI = de
		aV = T
		goto az
	}
	df = de
	goto aJ
aK:
	h3 = *(*int32)(unsafe.Add(a, _consts[14]))
	a3 = h3
	goto aL
aM:
	m.StepsLeft = b - 1
	h5 = Fn5911(m, a3, o)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == 1 {
		f = a3
		g = J
		h = z
		i = d
		j = A
		k = B
		l = C
		n = 14
		goto a
	}
	bR = h5
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bR
	goto aP
aR:
	bT = 0
	h9 = m.G1
	if h9 == 2 {
		goto cC
	}
	a6 = a4
	bU = d
	bV = bT
	bW = bT
cD:
	ij = m.G1
	ik = m.G1
	if ik == 2 {
		goto cE
	}
	dg = bT
cF:
	if base.B2i32(ij == 0)|base.B2i32(dg == 0) != 0 {
		goto cG
	}
	di = a6
cH:
	it = m.G1
	if it == 0 {
		goto cI
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	iD = m.G1
	if iD == 1 {
		f = bS
		g = a4
		h = z
		i = d
		j = A
		k = B
		l = C
		n = 15
		goto a
	}
	v = dj
	goto aS
cC:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 16
	id = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(id)))
	ie = *(*int32)(unsafe.Add(a, uint32(a5)))
	ig = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	ii = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	a6 = ie
	bU = ig
	bV = ih
	bW = ii
	goto cD
cJ:
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = 0
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 4
	iz = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a6
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = bW
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 16
	dj = 0
	goto n
cE:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	dg = iq
	goto cF
cG:
	dh = 1
	m.StepsLeft = b - 1
	ir = Fn7002(m, a6, bU, bV, bW, dh)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == dh {
		goto cJ
	}
	di = ir
	goto cH
cI:
	dj = di
	goto n
aT:
	iF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a8 = iF
	goto aU
aV:
	m.StepsLeft = b - 1
	iH = m.T0[K].(func(*base.Module, int32, int32) int32)(m, a8, L)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		f = a8
		g = v
		h = z
		i = d
		j = A
		k = B
		l = C
		n = 16
		goto a
	}
	bX = iH
	goto aW
aX:
	if bX != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	bY = base.B2i32(v == 0)
	goto aY
aZ:
	if bY != 0 {
		goto o
	}
	if v&3 != 0 {
		goto o
	}
	iL = *(*int32)(unsafe.Add(a, uint32(v)))
	if iL&31 == 5 {
		b0 = v
		goto a5
	}
o:
	goto a0
a1:
	m.StepsLeft = b - 1
	iN = Fn4447(m, v, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == 1 {
		f = bY
		g = v
		h = z
		i = d
		j = A
		k = B
		l = C
		n = 17
		goto a
	}
	bZ = iN
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bZ
	goto a4
a6:
	dk = *(*int32)(unsafe.Add(a, uint32(b0+12)))
	if dk != 0 {
		bS = dk
		a4 = b0
		goto aQ
	}
	goto e
a7:
	m.G0 = c + 48
	m.StepsLeft = b
	return o
}
func Fn6013(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, eq, er, es, et, eu, G, ev, ew, ex, ey, ez, eA, eB, eC, eD int32
	var eE, eF, eG, eH, Q, cp, cq, bt, al, aE, cr, bu, bv, bw, aF, am int32
	var an, eI, eJ, eK, eL, eM, eN, eO, k, eP, eQ, cs, eR, ct, cu, aG int32
	var bx, e, eS, cv, by, eT, cw, eU, eV, X, eW, cx, cy, cz, eX, eY int32
	var bz, eZ, cA, cB, e0, bA, cC, bB, Y, aH, d, f, aI, e1, Z, e2 int32
	var e3, e4, e5, e6, ao, e7, e8, e9, fa, fb, aJ, cD, cE, cF, cG, fc int32
	var fd, fe, ff, fg, fh, fi, aK, fj, fk, cH, cI, cJ, bC, fl, fm, ap int32
	var aq, ar, aL, fn, cK, aM, fo, cL, fp, fq, as, fr, cM, aa, cN, fs int32
	var cO, aN, ft, fu, cP, fv, ab, fw, bD, fx, cQ, fy, fz, bE, fA, fB int32
	var cR, fC, bF, bG, bH, bI, fD, fE, fF, fG, fH, fI, at, fJ, fK, fL int32
	var cS, cT, fM, c, fN, fO, fP, fQ, cU, aO, p, q, fR, cV, l, n int32
	var P, aP, bJ, cW, au, fS, r, fT, fU, fV, av, fW, aQ, fX, aR, fY int32
	var aS, fZ, f0, f1, cX, cY, f2, cZ, aT, bK, bL, c0, c1, c2, c3, aw int32
	var ac, c4, ax, c5, f3, f4, aU, aV, f5, bM, f6, f7, f8, f9, ga, ad int32
	var gb, gc, gd, ge, gf, gg, S, aW, bN, aX, c6, c7, gh, gi, gj, gk int32
	var gl, gm, gn, c8, gp, gq, c9, aY, H, gr, da, db, gs, dc, bO, bP int32
	var bQ, gt, dd, gu, gv, bR, gw, gx, gy, bS, gz, gA, gB, gC, gD, gE int32
	var gF, ae, gG, gH, gI, de, gJ, df, gK, aZ, gL, a0, gM, a1, gN, a2 int32
	var gO, bT, af, dg, dh, di, dj, bU, dk, dl, dm, bV, dn, do, gP, ay int32
	var dp, a3, ag, gQ, gR, gS, dq, gT, dr, a4, bW, bX, bY, bZ, gU, h int32
	var ds, b0, i, dt, gV, gW, L, a5, a6, gX, gY, gZ, j, g0, g1, du int32
	var T, g2, a7, g3, g4, g5, dv, dw, dx, g6, dy, a8, a9, ba, g7, b1 int32
	var g8, g9, ha, hb, hc, ah, hd, he, hf, hg, hh, hi, U, bb, b2, bc int32
	var dz, dA, hj, hk, hl, hm, hn, ho, hp, dB, hq, hr, dC, bd, I, hs int32
	var dD, dE, ht, dF, b3, b4, b5, hu, dG, hv, hw, b6, hx, hy, hz, b7 int32
	var hA, hB, hC, hD, hE, hF, hG, ai, hH, hI, hJ, dH, hK, dI, hL, be int32
	var hM, bf, hN, bg, hO, bh, hP, b8, aj, dJ, dK, dL, dM, b9, dN, dO int32
	var dP, ca, dQ, dR, hQ, az, dS, bi, aA, hR, hS, hT, cb, hU, dT, dU int32
	var dV, hV, dW, o, g, J, hW, aB, hX, bj, hY, hZ, h0, dX, dY, cc int32
	var h1, h2, bk, h3, bl, h4, dZ, bm, h5, cd, ak, d0, d1, d2, d3, ce int32
	var d4, d5, d6, cf, d7, d8, h6, aC, d9, bn, h7, h8, h9, ea, eb, ec int32
	var ed, ee, ia, ef, N, O, V, bo, W, ib, eg, bp, ic, bq, id, ie int32
	var ig, cg, ch, ci, cj, ck, cl, cm, ih, eh, ei, ii, ij, ik, il, im int32
	var ej, in, io, R, br, ip, iq, ir, is, it, iu, iv, aD, iw, cn, ix int32
	var iy, ek, el, em, co, iz, en, iA, iB, iC, eo, iD, iE, iF, iG, iH int32
	var iI, iJ, bs, iK, iL, iM, iN, iO, iP, ep, iQ, iR, iS, iT, iU, iV int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, iW, iX, iY int32
	var iZ, i0, i1, K, i2, i3, i4 int32
	_, _ = ie, iC
	F = 0
	eq = m.G1
	if eq == 2 {
		goto v
	}
	Q = l0
	cp = F
	cq = F
	bt = F
	al = F
	aE = F
	cr = F
	bu = F
	bv = F
	bw = F
	aF = F
	am = F
	an = F
w:
	eI = m.G1
	if eI == 2 {
		goto x
	}
	k = F
y:
	eP = m.G1
	if eP == 0 {
		goto z
	}
	aG = cp
	bx = cq
	e = cr
A:
	eS = m.G1
	if aG != 0 {
		goto B
	}
	cv = 1
C:
	by = 0
	eT = m.G1
	if base.B2i32(eT == by)|base.B2i32(k == by) != 0 {
		goto D
	}
	cw = by
E:
	if cw != 0 {
		goto F
	}
	X = bx
G:
	eW = m.G1
	if eW == 0 {
		goto H
	}
	bB = Q
	Y = aG
	aH = bt
	d = bu
	f = bv
	aI = bw
I:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(k == 1) != 0 {
		goto J
	}
	c = aE
K:
	fN = m.G1
	if fN == 0 {
		goto L
	}
	aO = bB
	p = aI
	q = aF
M:
	fR = m.G1
	if fR == 0 {
		goto N
	}
	cV = aO
	l = am
	n = an
O:
	P = cV
	aP = Y
	bJ = X
	cW = aH
	au = al
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = m.G1
	if fS != 0 {
		goto Q
	}
	r = aP
R:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(k == 2) != 0 {
		goto S
	}
	av = bJ
T:
	fW = m.G1
	if fW != 0 {
		goto U
	}
	aQ = base.B2i32(0 < av)
V:
	fX = m.G1
	if fX == 0 {
		goto W
	}
	aR = aQ
X:
	fY = m.G1
	if fY == 0 {
		goto Y
	}
	aS = aR
Z:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(k == 3) != 0 {
		goto aa
	}
	cX = aS
ab:
	cY = cX
ac:
	f2 = m.G1
	if f2 == 0 {
		goto ad
	}
	c1 = P
	c2 = cY
	c3 = av
	aw = au
ae:
	ac = c1
	c4 = c2
	ax = c3
	c5 = r
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f3 = m.G1
	if f3 == 0 {
		goto ag
	}
	aU = c4
	aV = c5
ah:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(k == 4) != 0 {
		goto ai
	}
	df = aU
aj:
	gK = m.G1
	if gK == 0 {
		goto ak
	}
	a3 = df
	ag = aV
al:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(k == 5) != 0 {
		goto am
	}
	dq = a3
an:
	gT = m.G1
	if gT == 0 {
		goto ao
	}
	bX = ac
	bY = dq
	bZ = ax
ap:
	gU = m.G1
	if gU == 0 {
		N = bX
		O = bY
		V = bZ
		bo = ag
		W = aw
		goto j
	}
	h = bX
	ds = bY
	b0 = bZ
	i = ag
	dt = aw
aq:
	gV = m.G1
	if gV == 0 {
		goto ar
	}
	L = ds
	a5 = b0
	a6 = dt
as:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(k == 6) != 0 {
		goto at
	}
	j = a6
au:
	g0 = m.G1
	if g0 == 0 {
		goto av
	}
	T = a5
aw:
	g2 = m.G1
	if g2 == 0 {
		goto ax
	}
	a7 = i
ay:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(k == 7) != 0 {
		goto az
	}
	dv = h
aA:
	dw = dv
	dx = a7
aB:
	g6 = m.G1
	if g6 == 0 {
		goto aC
	}
	a9 = dw
	ba = dx
aD:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(k == 8) != 0 {
		goto aE
	}
	dI = a9
aF:
	hL = m.G1
	if hL == 0 {
		goto aG
	}
	bi = dI
	aA = ba
aH:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(k == 9) != 0 {
		goto aI
	}
	cb = bi
aJ:
	hU = m.G1
	if hU == 0 {
		eb = cb
		ec = T
		ed = aA
		ee = j
		goto aK
	}
	dT = cb
	dU = T
	dV = aA
aL:
	hV = m.G1
	if hV != 0 {
		goto aM
	}
	dW = 16913526
aN:
	o = dT
	g = dW
	J = dV
b:
	hW = m.G1
	if hW != 0 {
		goto aO
	}
	aB = base.B2i32(uint32(J) <= uint32(o))
aP:
	hX = m.G1
	if hX == 0 {
		goto aQ
	}
	bj = J
aR:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(k == 10) != 0 {
		goto aS
	}
	dX = o
aT:
	dY = dX
	cc = bj
aU:
	h1 = m.G1
	if h1 == 0 {
		goto aV
	}
	bn = dY
aW:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(k == 11) != 0 {
		goto aX
	}
	ea = bn
aY:
	eb = ea
	ec = g
	ed = cc
	ee = aB
aK:
	ia = m.G1
	if ia != 0 {
		goto aZ
	}
	ef = L
a0:
	N = ef
	O = L
	V = ec
	bo = ed
	W = ee
j:
	ib = m.G1
	if ib == 0 {
		goto a1
	}
	bp = bo
a2:
	ic = m.G1
	if ic == 0 {
		goto a3
	}
	bq = O
a4:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(k == 12) != 0 {
		goto a5
	}
a6:
	cg = N
	ch = bq
	ci = V
	cj = bp
	ck = W
	cl = l
	cm = n
n:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(k == 13) != 0 {
		goto a7
	}
a8:
	iU = m.G1
	if iU == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 52
	eu = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(G)))
	ew = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(G)+16))
	ez = *(*int32)(unsafe.Add(a, uint32(G)+20))
	eA = *(*int32)(unsafe.Add(a, uint32(G)+24))
	eB = *(*int32)(unsafe.Add(a, uint32(G)+28))
	eC = *(*int32)(unsafe.Add(a, uint32(G)+32))
	eD = *(*int32)(unsafe.Add(a, uint32(G)+36))
	eE = *(*int32)(unsafe.Add(a, uint32(G)+40))
	eF = *(*int32)(unsafe.Add(a, uint32(G)+44))
	eG = *(*int32)(unsafe.Add(a, uint32(G)+48))
	eH = *(*int32)(unsafe.Add(a, uint32(G)+4))
	Q = ev
	cp = eH
	cq = ew
	bt = ex
	al = ey
	aE = eA
	cr = ez
	bu = eB
	bv = eC
	bw = eD
	aF = eE
	am = eF
	an = eG
	goto w
a:
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = E
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 4
	i1 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(K))) = s
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(K)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(K)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(K)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(K)+48)) = D
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 + 52
	m.StepsLeft = b
	return 0
x:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 4
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	k = eO
	goto y
z:
	eQ = m.G0
	cs = eQ - 48
	m.G0 = cs
	eR = *(*int32)(unsafe.Add(a, uint32(Q)))
	ct = 127
	cu = int32(uint32(eR)>>22) & ct
	aG = base.B2i32(cu != ct)
	bx = cu
	e = cs
	goto A
B:
	cv = eS
	goto C
D:
	cw = cv
	goto E
F:
	m.StepsLeft = b - 1
	eU = Fn1919(m, Q)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		s = Q
		t = aG
		u = bx
		v = bt
		w = al
		x = aE
		y = bu
		z = bv
		A = bw
		B = aF
		C = am
		D = an
		E = 0
		goto a
	}
	X = eU
	goto G
H:
	cx = Q + 16
	cy = 0
	if X < cy {
		bz = cy
		goto o
	}
	cz = X & 16777215
	eX = *(*int32)(unsafe.Add(a, _consts[103]))
	if eX <= cz {
		bz = 0
		goto o
	}
	eY = *(*int32)(unsafe.Add(a, uint32(cz<<4)+uint32(_consts[104])))
	bz = eY
o:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	cA = 0
	cB = base.B2i32(eZ&32 == cA)
	if cB == cA {
		goto ba
	}
	bA = cx
bb:
	cC = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	bB = cC
	Y = bA
	aH = cB
	d = bA + cC
	f = bz
	aI = 0
	goto I
ba:
	e0 = *(*int32)(unsafe.Add(a, uint32(cx)))
	bA = e0
	goto bb
J:
	Z = 0
	e2 = m.G1
	if e2 == 2 {
		goto bc
	}
	aJ = Z
	cD = Z
	cE = Z
	cF = Z
	cG = Z
bd:
	fc = m.G1
	if fc == 2 {
		goto be
	}
	aK = Z
bf:
	fj = m.G1
	if fj == 0 {
		goto bg
	}
	ap = cD
	aq = cE
	ar = cF
	aL = cG
bh:
	fn = m.G1
	if fn == 0 {
		goto bi
	}
	aM = aJ
bj:
	fo = m.G1
	cL = 0
	if base.B2i32(fo == cL)|base.B2i32(aK == cL) != 0 {
		goto bk
	}
	as = ap
bl:
	fr = m.G1
	if fr == 0 {
		goto bm
	}
	aa = aM
	cN = as
bn:
	fs = m.G1
	if fs == 0 {
		goto bo
	}
	aN = cN
bp:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(aK == 1) != 0 {
		goto bq
	}
	ab = aN
br:
	fw = m.G1
	if fw == 0 {
		goto bs
	}
	bD = aq
bt:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(aK == 2) != 0 {
		goto bu
	}
	bE = aa
bv:
	fA = m.G1
	if fA == 0 {
		goto bw
	}
bx:
	cR = ab
by:
	fC = m.G1
	if fC == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cT = 1
	fM = m.G1
	if fM == cT {
		s = bB
		t = Y
		u = X
		v = aH
		w = al
		x = aE
		y = d
		z = f
		A = aI
		B = aF
		C = am
		D = an
		E = cT
		goto a
	}
	c = cS
	goto K
bc:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 20
	e6 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	e8 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	fb = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	aJ = e7
	cD = fb
	cE = e8
	cF = e9
	cG = fa
	goto bd
k:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = bI
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bF
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = aL
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 20
	cS = 0
	goto p
be:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	aK = fi
	goto bf
bg:
	fk = m.G0
	cH = fk - 16
	m.G0 = cH
	cI = aJ + 17
	cJ = 24
	if uint32(cJ) < uint32(cI) {
		goto bA
	}
	bC = cJ
bB:
	m.StepsLeft = b - 1
	fl = Fn2931(m, bC)
	a = m.M
	b = m.StepsLeft
	fm = *(*int32)(unsafe.Add(a, _consts[14]))
	ap = base.B2i32(fl == 0)
	aq = bC
	ar = cH
	aL = fm
	goto bh
bA:
	bC = cI
	goto bB
bi:
	if ap != 0 {
		aa = aJ
		cN = ap
		goto bn
	}
	cK = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = cK
	aM = cK
	goto bj
bk:
	m.StepsLeft = b - 1
	fp = Fn2814(m, aM, aL, 5, aq)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		bF = aM
		bG = ap
		bH = aq
		bI = 0
		goto k
	}
	as = fp
	goto bl
bm:
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(as+16))) = uint8(cM)
	*(*int32)(unsafe.Add(a, uint32(as+12))) = cM
	cR = as
	goto by
bo:
	cO = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = cO
	aN = cO
	goto bp
bq:
	m.StepsLeft = b - 1
	fu = Fn2814(m, aN, aL, 8197, 24)
	a = m.M
	b = m.StepsLeft
	cP = 1
	fv = m.G1
	if fv == cP {
		bF = aa
		bG = aN
		bH = aq
		bI = cP
		goto k
	}
	ab = fu
	goto br
bs:
	*(*int32)(unsafe.Add(a, uint32(ab+20))) = aa
	*(*int64)(unsafe.Add(a, uint32(ab+12))) = 0
	bD = ab + 16
	goto bt
bu:
	cQ = 1
	m.StepsLeft = b - 1
	fy = Fn2969(m, aa, cQ)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == cQ {
		bF = aa
		bG = ab
		bH = bD
		bI = 2
		goto k
	}
	bE = fy
	goto bv
bw:
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE
	fB = 0
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(fB)
	goto bx
bz:
	m.G0 = ar + 16
	cS = cR
	goto p
L:
	fO = *(*int32)(unsafe.Add(a, uint32(f+72)))
	fP = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if fP == 1 {
		goto bC
	}
	cU = aI
bD:
	aO = base.B2i32(uint32(d) <= uint32(Y))
	p = cU
	q = fO & 1
	goto M
bC:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(f+71))))
	cU = base.B2i32(fQ&1 == 0)
	goto bD
N:
	if aO != 0 {
		cg = aO
		ch = Y
		ci = X
		cj = aH
		ck = al
		cl = am
		cm = an
		goto n
	}
	cV = Y
	l = f + 20
	n = f + 12
	goto O
Q:
	r = cW
	goto R
S:
	m.StepsLeft = b - 1
	fU = Fn1960(m, r, d, f)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		s = P
		t = aP
		u = bJ
		v = r
		w = au
		x = c
		y = d
		z = f
		A = p
		B = q
		C = l
		D = n
		E = 2
		goto a
	}
	av = fU
	goto T
U:
	aQ = aP
	goto V
W:
	if aQ != 0 {
		h = P
		ds = aQ
		b0 = av
		i = r
		dt = au
		goto aq
	}
	aR = base.B2i32(uint32(r) <= uint32(P))
	goto X
Y:
	if aR != 0 {
		cY = aR
		goto ac
	}
	aS = r - P
	goto Z
aa:
	m.StepsLeft = b - 1
	f0 = Fn5917(m, c, P, aS, 0)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		s = P
		t = aS
		u = av
		v = r
		w = au
		x = c
		y = d
		z = f
		A = p
		B = q
		C = l
		D = n
		E = 3
		goto a
	}
	cX = f0
	goto ab
ad:
	cZ = *(*int32)(unsafe.Add(a, uint32(n)))
	aT = r + cZ
	bK = d - r
	if uint32(d) < uint32(aT) {
		goto bE
	}
	bL = cZ
bF:
	if bL == 0 {
		goto bG
	}
	if uint32(aT) < uint32(d) {
		goto bH
	}
	c0 = d
bI:
	c1 = r
	c2 = bL
	c3 = r - c0
	aw = bK
	goto ae
bE:
	bL = bK
	goto bF
bG:
	N = P
	O = r
	V = aT
	bo = r
	W = bK
	goto j
bH:
	c0 = aT
	goto bI
ag:
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f4
	aU = e + 20
	aV = e + 16
	goto ah
ai:
	bM = 0
	f6 = m.G1
	if f6 == 2 {
		goto bJ
	}
	S = aU
	aW = 13
	bN = 16892120
	aX = aV
	c6 = bM
	c7 = bM
bK:
	gh = m.G1
	if gh == 2 {
		goto bL
	}
	c8 = bM
bM:
	gp = m.G1
	if gp == 0 {
		goto bN
	}
	aY = c6
	H = c7
bO:
	gr = m.G1
	if gr == 0 {
		goto bP
	}
	bP = aW
	bQ = aY
bQ:
	gt = m.G1
	dd = 0
	if base.B2i32(gt == dd)|base.B2i32(c8 == dd) != 0 {
		goto bR
	}
	bR = bQ
bS:
	gw = m.G1
	if gw == 0 {
		goto bT
	}
bU:
	bS = bR
q:
	gz = m.G1
	if gz == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gJ = m.G1
	if gJ == 1 {
		s = ac
		t = aU
		u = ax
		v = aV
		w = aw
		x = c
		y = d
		z = f
		A = p
		B = q
		C = l
		D = n
		E = 4
		goto a
	}
	df = de
	goto aj
bJ:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 24
	ga = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = *(*int32)(unsafe.Add(a, uint32(ad)))
	gc = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	gf = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	gg = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	S = gb
	aW = gc
	bN = gd
	aX = ge
	c6 = gg
	c7 = gf
	goto bK
bW:
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = 0
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 4
	gF = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = S
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = bQ
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 24
	de = 0
	goto r
bL:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	c8 = gn
	goto bM
bN:
	gq = m.G0
	c9 = gq - 32
	m.G0 = c9
	aY = base.B2i32(S == 0)
	H = c9
	goto bO
bP:
	if aY == 0 {
		goto bX
	}
	db = aY
bY:
	*(*int32)(unsafe.Add(a, uint32(H))) = aX
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = S
	gs = 520
	*(*uint16)(unsafe.Add(a, uint32(H)+12)) = uint16(gs)
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = 3467
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = dc
	if S != 0 {
		goto bZ
	}
	bO = dc
b0:
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = bO
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = bO
	bP = H + 4
	bQ = db
	goto bQ
bX:
	da = -1
	if aW <= 0 {
		bS = da
		goto q
	}
	db = da
	goto bY
bZ:
	bO = aW - 1
	goto b0
bR:
	m.StepsLeft = b - 1
	gu = Fn5797(m, bP, bN, aX)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		goto bW
	}
	bR = gu
	goto bS
bT:
	if S == 0 {
		bS = bR
		goto q
	}
	gx = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gy = 0
	*(*uint8)(unsafe.Add(a, uint32(gx))) = uint8(gy)
	goto bU
bV:
	m.G0 = H + 32
	de = bS
	goto r
ak:
	aZ = e + 20
	if aZ&3 == 0 {
		af = aZ
		goto c
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if gL == 0 {
		goto b1
	}
	a0 = e + 21
	if a0&3 == 0 {
		af = a0
		goto c
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if gM == 0 {
		ay = a0
		goto d
	}
	a1 = e + 22
	if a1&3 == 0 {
		af = a1
		goto c
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if gN == 0 {
		ay = a1
		goto d
	}
	a2 = e + 23
	if a2&3 == 0 {
		af = a2
		goto c
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if gO == 0 {
		ay = a2
		goto d
	}
	bT = e + 24
	if bT&3 != 0 {
		ay = bT
		goto d
	}
	af = bT
c:
	dg = af - 5
	dh = af - 4
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = 4
	dj = dg + di
	bU = dh + di
	dk = *(*int32)(unsafe.Add(a, uint32(bU)))
	dl = -2139062144
	if (16843008-dk|dk)&dl == dl {
		dg = dj
		dh = bU
		goto b2
	}
	dm = dj
	bV = bU
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = 1
	do = dm + dn
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if gP != 0 {
		dm = do
		bV = bV + dn
		goto b3
	}
	ay = do
d:
	dp = ay - aZ
b4:
	a3 = e + 20
	ag = dp
	goto al
b1:
	dp = 0
	goto b4
am:
	m.StepsLeft = b - 1
	gR = Fn5917(m, c, a3, ag, 0)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		s = ac
		t = a3
		u = ax
		v = ag
		w = aw
		x = c
		y = d
		z = f
		A = p
		B = q
		C = l
		D = n
		E = 5
		goto a
	}
	dq = gR
	goto an
ao:
	dr = 1
	a4 = ac + dr
	bW = ax + dr
	if bW != 0 {
		ac = a4
		c4 = a4
		ax = bW
		c5 = ag
		goto af
	}
	bX = a4
	bY = a4
	bZ = bW
	goto ap
ar:
	gW = *(*int32)(unsafe.Add(a, uint32(l)))
	L = b0 + i
	a5 = 16921599
	a6 = gW
	goto as
at:
	m.StepsLeft = b - 1
	gY = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, i, d, f)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		s = h
		t = L
		u = a5
		v = i
		w = a6
		x = c
		y = d
		z = f
		A = p
		B = q
		C = l
		D = n
		E = 6
		goto a
	}
	j = gY
	goto au
av:
	switch j {
	case 0:
		o = h
		g = a5
		J = i
		goto b
	case 1, 2, 3, 4, 5, 6, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26:
		goto b5
	case 7:
		goto b6
	case 8:
		goto b7
	case 9:
		goto b8
	case 10:
		goto b9
	case 11:
		goto ca
	case 12:
		goto cb
	case 13:
		goto cc
	case 27:
		goto cd
	default:
	}
	g1 = base.B2i32(j == 127)
	if j == 127 {
		dT = h
		dU = g1
		dV = i
		goto aL
	}
b5:
	du = p & base.B2i32(uint32(j-32) < 95)
	if du != 0 {
		N = h
		O = L
		V = du
		bo = i
		W = j
		goto j
	}
	T = base.B2i32(uint32(i) <= uint32(h))
	goto aw
cd:
	o = h
	g = 16871774
	J = i
	goto b
b6:
	o = h
	g = 16888201
	J = i
	goto b
b7:
	o = h
	g = 16887353
	J = i
	goto b
ca:
	o = h
	g = 16783083
	J = i
	goto b
cb:
	o = h
	g = 16848572
	J = i
	goto b
b8:
	o = h
	g = 16796315
	J = i
	goto b
cc:
	o = h
	g = 16821344
	J = i
	goto b
b9:
	o = h
	g = 16833421
	J = i
	goto b
ax:
	if T != 0 {
		dw = h
		dx = i
		goto aB
	}
	a7 = i - h
	goto ay
az:
	m.StepsLeft = b - 1
	g4 = Fn5917(m, c, h, a7, 0)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		s = h
		t = L
		u = T
		v = a7
		w = j
		x = c
		y = d
		z = f
		A = p
		B = q
		C = l
		D = n
		E = 7
		goto a
	}
	dv = g4
	goto aA
aC:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if q != 0 {
		goto ce
	}
	if uint32(j) < 256 {
		goto cf
	}
	dy = 16777316
cg:
	a8 = dy
l:
	a9 = a8
	ba = e + 34
	goto aD
ce:
	if uint32(j) <= 126 {
		goto ch
	}
	if !(uint32(j) <= 65535) {
		a8 = 16777323
		goto l
	}
ci:
	a8 = 16892106
	goto l
ch:
	if uint32(j) < 32 {
		goto ci
	}
	a8 = 16886972
	goto l
cf:
	dy = 16892120
	goto cg
aE:
	b1 = 0
	g8 = m.G1
	if g8 == 2 {
		goto cj
	}
	U = ba
	bb = 13
	b2 = a9
	bc = e
	dz = b1
	dA = b1
ck:
	hj = m.G1
	if hj == 2 {
		goto cl
	}
	dB = b1
cm:
	hq = m.G1
	if hq == 0 {
		goto cn
	}
	bd = dz
	I = dA
co:
	hs = m.G1
	if hs == 0 {
		goto cp
	}
	b4 = bb
	b5 = bd
cq:
	hu = m.G1
	dG = 0
	if base.B2i32(hu == dG)|base.B2i32(dB == dG) != 0 {
		goto cr
	}
	b6 = b5
cs:
	hx = m.G1
	if hx == 0 {
		goto ct
	}
cu:
	b7 = b6
s:
	hA = m.G1
	if hA == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hK = m.G1
	if hK == 1 {
		s = a9
		t = L
		u = T
		v = ba
		w = j
		x = c
		y = d
		z = f
		A = p
		B = q
		C = l
		D = n
		E = 8
		goto a
	}
	dI = dH
	goto aF
cj:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 24
	hc = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(hc)))
	hd = *(*int32)(unsafe.Add(a, uint32(ah)))
	he = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	hg = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	hh = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	hi = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	U = hd
	bb = he
	b2 = hf
	bc = hg
	dz = hi
	dA = hh
	goto ck
cw:
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = 0
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 4
	hG = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = U
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = b5
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 24
	dH = 0
	goto t
cl:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 4
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	dB = hp
	goto cm
cn:
	hr = m.G0
	dC = hr - 32
	m.G0 = dC
	bd = base.B2i32(U == 0)
	I = dC
	goto co
cp:
	if bd == 0 {
		goto cx
	}
	dE = bd
cy:
	*(*int32)(unsafe.Add(a, uint32(I))) = bc
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = U
	ht = 520
	*(*uint16)(unsafe.Add(a, uint32(I)+12)) = uint16(ht)
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = 3467
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = dF
	if U != 0 {
		goto cz
	}
	b3 = dF
cA:
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = b3
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = b3
	b4 = I + 4
	b5 = dE
	goto cq
cx:
	dD = -1
	if bb <= 0 {
		b7 = dD
		goto s
	}
	dE = dD
	goto cy
cz:
	b3 = bb - 1
	goto cA
cr:
	m.StepsLeft = b - 1
	hv = Fn5797(m, b4, b2, bc)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		goto cw
	}
	b6 = hv
	goto cs
ct:
	if U == 0 {
		b7 = b6
		goto s
	}
	hy = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hz = 0
	*(*uint8)(unsafe.Add(a, uint32(hy))) = uint8(hz)
	goto cu
cv:
	m.G0 = I + 32
	dH = b7
	goto t
aG:
	be = e + 34
	if be&3 == 0 {
		aj = be
		goto e
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if hM == 0 {
		goto cB
	}
	bf = e + 35
	if bf&3 == 0 {
		aj = bf
		goto e
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if hN == 0 {
		az = bf
		goto f
	}
	bg = e + 36
	if bg&3 == 0 {
		aj = bg
		goto e
	}
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if hO == 0 {
		az = bg
		goto f
	}
	bh = e + 37
	if bh&3 == 0 {
		aj = bh
		goto e
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if hP == 0 {
		az = bh
		goto f
	}
	b8 = e + 38
	if b8&3 != 0 {
		az = b8
		goto f
	}
	aj = b8
e:
	dJ = aj - 5
	dK = aj - 4
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = 4
	dM = dJ + dL
	b9 = dK + dL
	dN = *(*int32)(unsafe.Add(a, uint32(b9)))
	dO = -2139062144
	if (16843008-dN|dN)&dO == dO {
		dJ = dM
		dK = b9
		goto cC
	}
	dP = dM
	ca = b9
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = 1
	dR = dP + dQ
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if hQ != 0 {
		dP = dR
		ca = ca + dQ
		goto cD
	}
	az = dR
f:
	dS = az - be
cE:
	bi = e + 34
	aA = dS
	goto aH
cB:
	dS = 0
	goto cE
aI:
	m.StepsLeft = b - 1
	hS = Fn5919(m, c, bi, aA)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		s = bi
		t = L
		u = T
		v = aA
		w = j
		x = c
		y = d
		z = f
		A = p
		B = q
		C = l
		D = n
		E = 9
		goto a
	}
	cb = hS
	goto aJ
aM:
	dW = dU
	goto aN
aO:
	aB = j
	goto aP
aQ:
	if aB != 0 {
		dY = o
		cc = J
		goto aU
	}
	bj = J - o
	goto aR
aS:
	m.StepsLeft = b - 1
	hZ = Fn5917(m, c, o, bj, 0)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		s = o
		t = L
		u = g
		v = bj
		w = aB
		x = c
		y = d
		z = f
		A = p
		B = q
		C = l
		D = n
		E = 10
		goto a
	}
	dX = hZ
	goto aT
aV:
	if g&3 == 0 {
		ak = g
		goto g
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if h2 == 0 {
		goto cF
	}
	bk = g + 1
	if bk&3 == 0 {
		ak = bk
		goto g
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if h3 == 0 {
		aC = bk
		goto h
	}
	bl = g + 2
	if bl&3 == 0 {
		ak = bl
		goto g
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if h4 == 0 {
		aC = bl
		goto h
	}
	dZ = 3
	bm = g + dZ
	if bm&dZ == 0 {
		ak = bm
		goto g
	}
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if h5 == 0 {
		aC = bm
		goto h
	}
	cd = g + 4
	if cd&3 != 0 {
		aC = cd
		goto h
	}
	ak = cd
g:
	d0 = ak - 5
	d1 = ak - 4
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = 4
	d3 = d0 + d2
	ce = d1 + d2
	d4 = *(*int32)(unsafe.Add(a, uint32(ce)))
	d5 = -2139062144
	if (16843008-d4|d4)&d5 == d5 {
		d0 = d3
		d1 = ce
		goto cG
	}
	d6 = d3
	cf = ce
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = 1
	d8 = d6 + d7
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if h6 != 0 {
		d6 = d8
		cf = cf + d7
		goto cH
	}
	aC = d8
h:
	d9 = aC - g
cI:
	bn = d9
	goto aW
cF:
	d9 = 0
	goto cI
aX:
	m.StepsLeft = b - 1
	h8 = Fn5917(m, c, g, bn, 0)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		s = bn
		t = L
		u = g
		v = cc
		w = aB
		x = c
		y = d
		z = f
		A = p
		B = q
		C = l
		D = n
		E = 11
		goto a
	}
	ea = h8
	goto aY
aZ:
	ef = eb
	goto a0
a1:
	eg = base.B2i32(uint32(O) < uint32(d))
	if uint32(O) < uint32(d) {
		P = N
		aP = O
		bJ = V
		cW = eg
		au = W
		goto P
	}
	bp = eg
	goto a2
a3:
	if uint32(O) <= uint32(N) {
		cg = N
		ch = O
		ci = V
		cj = bp
		ck = W
		cl = l
		cm = n
		goto n
	}
	bq = O - N
	goto a4
a5:
	m.StepsLeft = b - 1
	ie = Fn5917(m, c, N, bq, 0)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		s = N
		t = bq
		u = V
		v = bp
		w = W
		x = c
		y = d
		z = f
		A = p
		B = q
		C = l
		D = n
		E = 12
		goto a
	}
	goto a6
a7:
	eh = 2
	ei = 0
	ii = m.G1
	if ii == eh {
		goto cJ
	}
	R = c
	br = eh
cK:
	ip = m.G1
	if ip == 2 {
		goto cL
	}
	aD = ei
cM:
	iw = m.G1
	if iw != 0 {
		goto cN
	}
	cn = base.B2i32(R == 0)
cO:
	ix = m.G1
	iy = m.G1
	if iy != 0 {
		goto cP
	}
	if cn != 0 {
		goto m
	}
	if R&3 != 0 {
		goto m
	}
	ek = *(*int32)(unsafe.Add(a, uint32(R)))
	if ek&2048 != 0 {
		goto m
	}
	el = base.B2i32(ek&16415 != 16389)
cQ:
	if el != 0 {
		goto cR
	}
	em = 1
cS:
	co = 0
	iz = m.G1
	if base.B2i32(iz == co)|base.B2i32(aD == co) != 0 {
		goto cT
	}
	en = co
cU:
	if en != 0 {
		goto cV
	}
cW:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(aD == 1) != 0 {
		goto cX
	}
cY:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(aD == 2) != 0 {
		goto cZ
	}
c0:
	iG = m.G1
	if iG == 0 {
		goto u
	}
m:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(aD == 3) != 0 {
		goto c1
	}
c2:
	iJ = m.G1
	if iJ == 0 {
		goto c3
	}
u:
	iT = m.G1
	if iT == 1 {
		s = cg
		t = ch
		u = ci
		v = cj
		w = ck
		x = c
		y = d
		z = f
		A = p
		B = q
		C = cl
		D = cm
		E = 13
		goto a
	}
	goto a8
cJ:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 8
	im = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(im)))
	in = *(*int32)(unsafe.Add(a, uint32(ej)))
	io = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	R = in
	br = io
	goto cK
i:
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = bs
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 4
	iP = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = R
	*(*int32)(unsafe.Add(a, uint32(ep)+4)) = br
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 8
	goto u
cL:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 4
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	aD = iv
	goto cM
cN:
	cn = ei
	goto cO
cP:
	el = cn
	goto cQ
cR:
	em = ix
	goto cS
cT:
	en = em
	goto cU
cV:
	m.StepsLeft = b - 1
	Fn5918(m, R)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		bs = 0
		goto i
	}
	goto cW
cX:
	m.StepsLeft = b - 1
	iC = Fn1941(m, br)
	a = m.M
	b = m.StepsLeft
	eo = 1
	iD = m.G1
	if iD == eo {
		bs = eo
		goto i
	}
	goto cY
cZ:
	m.StepsLeft = b - 1
	Fn1947(m, R, br)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		bs = 2
		goto i
	}
	goto c0
c1:
	m.StepsLeft = b - 1
	Fn2455(m, R)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		bs = 3
		goto i
	}
	goto c2
c3:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	iV = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = iV&-3145729 | 1048576
	m.G0 = e + 48
	m.StepsLeft = b
	return c
}
func Fn6251(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, el, em, en, eo, ep, C, eq, er, es, et, eu, ev, ew, ex, D int32
	var t, Q, cj, ck, bb, cl, v, ey, ez, eA, eB, eC, eD, eE, c, eF int32
	var eG, bc, cm, W, an, u, eH, eI, eJ, cn, bd, co, eK, eL, X, ao int32
	var eM, cp, eN, cq, be, eO, eP, eQ, eR, eS, cr, eT, eU, R, cs, eV int32
	var eW, eX, eY, eZ, e0, e1, bf, e2, ct, ap, cu, e3, aq, e4, cv, e5 int32
	var e6, bg, e7, Y, cw, e8, e9, bh, fa, fb, cx, fc, cy, fd, cz, cA int32
	var cB, fe, ff, fg, fh, fi, fj, cC, fk, fl, fm, bi, fn, ar, fo, cD int32
	var E, F, fp, G, cE, fq, cF, cG, cH, S, Z, as, at, fr, cI, au int32
	var fs, bj, ft, fu, fv, fw, fx, cJ, fy, fz, cK, bk, fA, fB, fC, fD int32
	var fE, fF, fG, bl, fH, fI, av, fJ, cL, fK, fL, y, fM, fN, bm, fO int32
	var fP, cM, fQ, fR, fS, cN, cO, cP, fT, fU, fV, fW, fX, fY, cQ, fZ int32
	var f0, f1, cR, cS, f2, aw, f3, cT, aa, ab, ax, ay, az, f4, cU, cV int32
	var w, H, z, aA, l, f5, aB, f6, f7, aC, f8, f9, ac, ga, cW, gb int32
	var gc, gd, bn, ge, bo, gf, cX, gg, aD, gh, cY, gi, gj, cZ, gk, aE int32
	var c0, gl, bp, c1, c2, aF, aG, gm, bq, gn, gp, gq, gr, gs, c3, gt int32
	var gu, c4, br, gv, gw, gx, gy, gz, gA, gB, bs, gC, gD, aH, gE, c5 int32
	var gF, gG, A, gH, gI, bt, gJ, gK, c6, gL, gM, gN, c7, c8, c9, gO int32
	var gP, gQ, gR, gS, gT, da, gU, gV, gW, db, gX, q, gY, bu, dc, dd int32
	var L, I, de, bv, gZ, g0, aI, g1, bw, g2, g3, g4, g5, g6, bx, g7 int32
	var g8, g9, n, df, dg, ha, hb, hc, hd, he, hf, hg, aJ, hh, hi, dh int32
	var aK, ad, hj, aL, hk, by, hl, di, hm, bz, bA, hn, dj, ho, hp, aM int32
	var hq, aN, hr, hs, dk, ht, dl, aO, bB, hu, bC, dm, hv, hw, bD, hx int32
	var hy, hz, bE, bF, bG, hA, hB, hC, hD, hE, hF, bH, hG, hH, hI, dn int32
	var hJ, r, hK, hL, do, aP, bI, hM, hN, hO, hP, hQ, hR, dp, hS, hT int32
	var aQ, bJ, hU, hV, hW, hX, hY, hZ, h0, h1, dq, dr, h2, h3, ds, h4 int32
	var dt, h5, h6, h7, h8, h9, ia, du, ib, ic, id, dv, ie, bK, ig, bL int32
	var ae, ih, ii, ij, dw, ik, dx, aR, dy, aS, bM, il, im, aT, aU, in int32
	var io, ip, dz, bN, aV, bO, iq, ir, aW, is, it, iu, af, ag, N, x int32
	var k, o, iv, iw, ix, s, iy, dA, aX, iz, dB, iA, bP, bQ, iB, iC int32
	var ah, iD, iE, iF, iG, iH, iI, iJ, iK, aY, iL, iM, iN, iO, iP, iQ int32
	var iR, iS, dC, dD, iT, iU, dE, iV, iW, iX, iY, iZ, i0, dF, i1, i2 int32
	var i3, i4, i5, dG, i6, T, i7, i8, aZ, i9, dH, ja, jb, jc, jd, je int32
	var bR, jf, jg, jh, U, dI, bS, ji, jj, jk, jl, jm, jn, jo, a0, jp int32
	var jq, ai, jr, dJ, js, dK, jt, ju, bT, jv, V, jw, a1, jx, jy, dL int32
	var jz, O, jA, bU, jB, jC, jD, jE, bV, bW, bX, bY, jF, jG, jH, jI int32
	var jJ, jK, bZ, jL, jM, jN, b0, jO, b1, jP, jQ, jR, p, jS, jT, dM int32
	var b2, dN, jU, jV, dO, b3, a2, B, J, jW, jX, jY, jZ, j0, aj, dP int32
	var j1, j2, j3, j4, j5, j6, j7, j8, a3, j9, ka, kb, kc, kd, ke, kf int32
	var kg, dQ, kh, ki, dR, kj, kk, kl, km, kn, ko, dS, kp, kq, kr, ks int32
	var kt, dT, ku, a4, kv, kw, b4, kx, b5, ky, kz, kA, kB, kC, a5, kD int32
	var kE, kF, kG, ak, b6, dU, dV, kH, kI, kJ, kK, kL, kM, kN, b7, kO int32
	var kP, b8, kQ, kR, al, a6, a7, kS, dW, kT, dX, kU, kV, b9, kW, ca int32
	var kX, dY, a8, cb, kY, kZ, dZ, k0, d0, k1, d1, d2, d3, d4, k2, k3 int32
	var k4, k5, k6, k7, a9, k8, k9, la, d5, lb, d6, lc, ld, d7, cc, d8 int32
	var le, lf, am, lg, d9, lh, ea, li, lj, lk, ll, lm, cd, ln, lo, lp int32
	var ce, ba, cf, lq, lr, ls, lt, lu, lv, lw, lx, eb, cg, ly, lz, ec int32
	var lA, lB, lC, lD, lE, lF, lG, ch, lH, lI, lJ, ed, lK, ee, ef, lL int32
	var ci, eg, eh, ei, ej, ek, lM, lN, lO, d, e, f, g, h, i, j int32
	var lP, lQ, lR, lS, lT, lU, K, lV, lW, lX int32
	_, _ = fP, gK
	P = 0
	el = m.G1
	if el == 2 {
		goto B
	}
	D = l0
	t = l1
	Q = l2
	cj = P
	ck = P
	bb = P
	cl = P
	v = P
C:
	ey = m.G1
	if ey == 2 {
		goto D
	}
	c = P
E:
	eF = m.G1
	if eF == 0 {
		goto F
	}
	W = cj
	an = ck
	u = cl
G:
	eH = m.G1
	if eH == 0 {
		goto H
	}
	X = an
	ao = bb
I:
	eM = m.G1
	if ao != 0 {
		goto J
	}
	cp = 1
K:
	if cp == 0 {
		E = D
		F = W
		goto m
	}
	eN = m.G1
	cq = 0
	if base.B2i32(eN == cq)|base.B2i32(c == cq) != 0 {
		goto L
	}
	ar = W
M:
	fo = m.G1
	if fo == 0 {
		goto N
	}
	E = D
	F = ar
m:
	fp = m.G1
	if fp == 0 {
		goto O
	}
	S = E
	Z = F
	as = X
	at = ao
P:
	fr = m.G1
	if fr == 0 {
		goto Q
	}
	au = t
R:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(c == 1) != 0 {
		goto S
	}
	aw = as
T:
	f3 = m.G1
	if f3 == 0 {
		goto U
	}
	aa = S
	ab = au
	ax = Z
	ay = aw
	az = at
b:
	f4 = m.G1
	if f4 == 0 {
		goto V
	}
	cU = aa
	cV = ab
W:
	w = cU
	H = cV
	z = ax
	aA = ay
	l = az
c:
	f5 = m.G1
	if f5 != 0 {
		goto X
	}
	aB = base.B2i32(z == 2)
Y:
	f6 = m.G1
	if f6 == 0 {
		goto Z
	}
	aC = aB
aa:
	f8 = m.G1
	if f8 == 0 {
		goto ab
	}
	ac = aC
ac:
	ga = m.G1
	if ac != 0 {
		goto ad
	}
	cW = 1
ae:
	if cW != 0 {
		goto af
	}
	bo = ac
ag:
	gf = m.G1
	if gf == 0 {
		goto ah
	}
ai:
	cX = bo
aj:
	gg = m.G1
	if gg != 0 {
		goto ak
	}
	aD = u + 28
al:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(c == 3) != 0 {
		goto am
	}
	cZ = z
an:
	gk = m.G1
	if gk == 0 {
		goto ao
	}
	c1 = cZ
	c2 = aD
ap:
	aF = c1
	aG = c2
n:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(c == 4) != 0 {
		goto aq
	}
	q = aG
ar:
	gY = m.G1
	if gY == 0 {
		goto as
	}
	dd = aF
at:
	L = w
	I = H
	de = dd
	bv = v
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gZ = m.G1
	if gZ == 0 {
		goto av
	}
	aI = de
aw:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(c == 5) != 0 {
		goto ax
	}
	r = aI
ay:
	hK = m.G1
	if hK == 0 {
		goto az
	}
	bI = bv
aA:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(c == 6) != 0 {
		goto aB
	}
	bK = bI
aC:
	ig = m.G1
	if ig == 0 {
		goto aD
	}
	ae = bK
aE:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(c == 7) != 0 {
		goto aF
	}
	dw = r
aG:
	ik = m.G1
	if ik == 0 {
		goto aH
	}
	aS = dw
	bM = ae
aI:
	il = m.G1
	if il == 0 {
		goto aJ
	}
	aT = L
	aU = I
aK:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(c == 8) != 0 {
		goto aL
	}
aM:
	ip = m.G1
	if ip == 0 {
		goto aN
	}
	dz = aT
	bN = aU
	aV = aS
	bO = bM
aO:
	iq = m.G1
	if iq == 0 {
		goto aP
	}
	aW = dz
aQ:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(c == 9) != 0 {
		goto aR
	}
aS:
	iu = m.G1
	if iu == 0 {
		goto aT
	}
	af = aW
	ag = bN
	N = aV
	x = q
	k = l
	o = bO
d:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(c == 10) != 0 {
		goto aU
	}
	s = ag
aV:
	iy = m.G1
	if iy == 0 {
		goto aW
	}
	aX = af
aX:
	iz = m.G1
	if iz == 0 {
		goto aY
	}
	bQ = aX
aZ:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(c == 11) != 0 {
		goto a0
	}
a1:
	ah = bQ
e:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(c == 12) != 0 {
		goto a2
	}
	T = N
a3:
	i7 = m.G1
	if i7 == 0 {
		goto a4
	}
	aZ = ah
a5:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(c == 13) != 0 {
		goto a6
	}
	b1 = aZ
a7:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(c == 14) != 0 {
		goto a8
	}
	p = s
a9:
	jS = m.G1
	if jS == 0 {
		goto ba
	}
	a2 = b1
	B = T
	J = x
bb:
	jW = m.G1
	if jW == 0 {
		goto bc
	}
bd:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(c == 15) != 0 {
		goto be
	}
f:
	jZ = m.G1
	j0 = m.G1
	if j0 != 0 {
		goto bf
	}
	aj = base.B2i32(k == 2)
bg:
	if aj != 0 {
		goto bh
	}
	dP = 1
bi:
	if dP != 0 {
		goto bj
	}
	b4 = aj
bk:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(c == 18) != 0 {
		goto bl
	}
	d6 = b4
bm:
	lc = m.G1
	if lc == 0 {
		goto bn
	}
	am = d6
bo:
	lg = m.G1
	if am != 0 {
		goto bp
	}
	d9 = 1
bq:
	if d9 != 0 {
		goto br
	}
	ef = am
bs:
	lL = m.G1
	if lL == 0 {
		goto bt
	}
	ci = ef
	eg = p
	eh = B
	ei = J
	ej = k
	ek = o
bu:
	lM = m.G1
	if base.B2i32(lM == 0)|base.B2i32(c == 20) != 0 {
		goto bv
	}
bw:
	lO = m.G1
	if lO == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 32
	ep = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(C)))
	er = *(*int32)(unsafe.Add(a, uint32(C)+8))
	es = *(*int32)(unsafe.Add(a, uint32(C)+12))
	et = *(*int32)(unsafe.Add(a, uint32(C)+16))
	eu = *(*int32)(unsafe.Add(a, uint32(C)+20))
	ev = *(*int32)(unsafe.Add(a, uint32(C)+24))
	ew = *(*int32)(unsafe.Add(a, uint32(C)+28))
	ex = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = eq
	t = ex
	Q = er
	cj = et
	ck = es
	bb = eu
	cl = ev
	v = ew
	goto C
a:
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = j
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT + 4
	lU = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(K))) = d
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = i
	lV = m.G2
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = lX + 32
	m.StepsLeft = b
	return 0
D:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	c = eE
	goto E
F:
	eG = m.G0
	bc = eG - 32
	m.G0 = bc
	cm = 2
	*(*int32)(unsafe.Add(a, uint32(bc)+28)) = cm
	W = cm
	an = base.B2i32(D <= 0)
	u = bc
	goto G
H:
	if an != 0 {
		S = D
		Z = W
		as = an
		at = bb
		goto P
	}
	eI = *(*int32)(unsafe.Add(a, uint32(D<<2+t-4)))
	eJ = m.G0
	cn = 16
	bd = eJ - cn
	m.G0 = bd
	co = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = co
	eK = *(*int32)(unsafe.Add(a, uint32(co+8)))
	m.StepsLeft = b - 1
	eL = Fn6940(m, eK)
	a = m.M
	b = m.StepsLeft
	m.G0 = bd + cn
	X = eI
	ao = base.B2i32(eL == 0)
	goto I
J:
	cp = eM
	goto K
L:
	be = 0
	eO = m.G1
	if eO == 2 {
		goto by
	}
	R = X
	cs = be
bz:
	eV = m.G1
	if eV == 2 {
		goto bA
	}
	bf = be
bB:
	e2 = m.G1
	if e2 == 0 {
		goto bC
	}
	ap = cs
	cu = be
bD:
	e3 = m.G1
	if e3 == 0 {
		goto bE
	}
	aq = ap
bF:
	e4 = m.G1
	cv = 0
	if base.B2i32(e4 == cv)|base.B2i32(bf == cv) != 0 {
		goto bG
	}
	bg = R
bH:
	e7 = m.G1
	if e7 == 0 {
		goto bI
	}
	Y = bg
	cw = aq
bJ:
	e8 = m.G1
	if e8 == 0 {
		goto bK
	}
	bh = cw
bL:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(bf == 1) != 0 {
		goto bM
	}
	cy = Y
bN:
	fd = m.G1
	if fd == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fn = m.G1
	if fn == 1 {
		d = D
		e = t
		f = W
		g = X
		h = ao
		i = v
		j = 0
		goto a
	}
	ar = bi
	goto M
by:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 8
	eS = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(cr)))
	eU = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	R = eT
	cs = eU
	goto bz
o:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = cB
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cz
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = cA
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 8
	bi = 0
	goto g
bA:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	bf = e1
	goto bB
bC:
	ct = *(*int32)(unsafe.Add(a, uint32(R)))
	ap = ct
	cu = ct & 32768
	goto bD
bE:
	if cu != 0 {
		Y = R
		cw = ap
		goto bJ
	}
	aq = int32(uint32(ap)>>16) & 15
	goto bF
bG:
	m.StepsLeft = b - 1
	e5 = Fn3097(m, R, aq)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		cz = R
		cA = aq
		cB = 0
		goto o
	}
	bg = e5
	goto bH
bI:
	bi = bg
	goto g
bK:
	e9 = *(*int32)(unsafe.Add(a, uint32(Y+28)))
	bh = e9
	goto bL
bM:
	m.StepsLeft = b - 1
	fb = Fn3097(m, Y, bh)
	a = m.M
	b = m.StepsLeft
	cx = 1
	fc = m.G1
	if fc == cx {
		cz = Y
		cA = bh
		cB = cx
		goto o
	}
	cy = fb
	goto bN
bO:
	bi = cy
	goto g
N:
	cD = D - 1
	if cD != 0 {
		E = cD
		F = ar
		goto m
	}
	w = 0
	H = t
	z = ar
	aA = X
	l = 2
	goto c
O:
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	cE = base.B2i32(G&255 != 14)
	if cE == 0 {
		goto bP
	}
	fq = base.B2i32(G == 0)
	if G == 0 {
		aa = E
		ab = t
		ax = F
		ay = fq
		az = G
		goto b
	}
	cF = G & 3
	if cF != 0 {
		aa = E
		ab = t
		ax = F
		ay = cF
		az = G
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(G)))
	cH = base.B2i32(cG&31 != 20)
	if cG&31 != 20 {
		aa = E
		ab = t
		ax = F
		ay = cH
		az = G
		goto b
	}
	w = E
	H = t
	z = F
	aA = cH
	l = 2
	goto c
bP:
	w = E
	H = t
	z = F
	aA = cE
	l = 2
	goto c
Q:
	cI = base.B2i32(S < 0)
	if S < 0 {
		ci = S
		eg = cI
		eh = Z
		ei = as
		ej = at
		ek = v
		goto bu
	}
	au = cI
	goto R
S:
	bj = 0
	ft = m.G1
	if ft == 2 {
		goto bQ
	}
	cK = bj
	bk = bj
bR:
	fA = m.G1
	if fA == 2 {
		goto bS
	}
	bl = bj
bT:
	fH = m.G1
	if fH == 0 {
		goto bU
	}
	av = cK
bV:
	fJ = m.G1
	cL = 0
	if base.B2i32(fJ == cL)|base.B2i32(bl == cL) != 0 {
		goto bW
	}
	y = av
bX:
	fM = m.G1
	if fM == 0 {
		goto bY
	}
	bm = bk
bZ:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(bl == 1) != 0 {
		goto b0
	}
b1:
	fR = m.G1
	if fR == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cS = 1
	f2 = m.G1
	if f2 == cS {
		d = S
		e = au
		f = Z
		g = as
		h = at
		i = v
		j = cS
		goto a
	}
	aw = cR
	goto T
bQ:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 8
	fx = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(cJ)))
	fz = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	cK = fy
	bk = fz
	goto bR
q:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = cP
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cN
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = cO
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 8
	cR = 0
	goto p
bS:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	bl = fG
	goto bT
bU:
	fI = *(*int32)(unsafe.Add(a, _consts[0]))
	av = fI
	goto bV
bW:
	m.StepsLeft = b - 1
	fK = Fn2815(m, av, 8, 40)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		cN = av
		cO = bk
		cP = 0
		goto q
	}
	y = fK
	goto bX
bY:
	*(*int64)(unsafe.Add(a, uint32(y+12))) = 2
	fN = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = fN | 16777216
	bm = y + 16
	goto bZ
b0:
	m.StepsLeft = b - 1
	fP = Fn5804(m, bm, 17891568, 0)
	a = m.M
	b = m.StepsLeft
	cM = 1
	fQ = m.G1
	if fQ == cM {
		cN = y
		cO = bm
		cP = cM
		goto q
	}
	goto b1
b2:
	fS = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = fS | 32768
	m.StepsLeft = b - 1
	Fn2821(m)
	a = m.M
	b = m.StepsLeft
	cR = y
	goto p
U:
	cT = aw + 4
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	af = cT
	ag = au
	N = Z
	x = aw
	k = 2
	o = v
	goto d
V:
	cU = aa - 1
	cV = ab + 4
	goto W
X:
	aB = aA
	goto Y
Z:
	if aB != 0 {
		aF = z
		aG = aB
		goto n
	}
	f7 = *(*int32)(unsafe.Add(a, _consts[107]))
	aC = f7
	goto aa
ab:
	if aC != 0 {
		cX = aC
		goto aj
	}
	f9 = *(*int32)(unsafe.Add(a, _consts[108]))
	ac = f9
	goto ac
ad:
	cW = ga
	goto ae
af:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(c == 2) != 0 {
		goto b3
	}
	bn = ac
b4:
	ge = m.G1
	if ge == 0 {
		goto b5
	}
b6:
	bo = bn
	goto ag
b3:
	m.StepsLeft = b - 1
	gc = Fn6292(m, 16791746, 12)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		d = w
		e = H
		f = z
		g = ac
		h = l
		i = v
		j = 2
		goto a
	}
	bn = gc
	goto b4
b5:
	*(*int32)(unsafe.Add(a, _consts[108])) = bn
	goto b6
ah:
	*(*int32)(unsafe.Add(a, _consts[107])) = bo
	goto ai
ak:
	aD = cX
	goto al
am:
	cY = 1
	m.StepsLeft = b - 1
	gi = Fn1828(m, z, 18654464, cY, aD)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == cY {
		d = w
		e = H
		f = z
		g = aD
		h = l
		i = v
		j = 3
		goto a
	}
	cZ = gi
	goto an
ao:
	aE = *(*int32)(unsafe.Add(a, uint32(u)+28))
	c0 = base.B2i32(aE != 10)
	if aE != 10 {
		goto b7
	}
	bp = 2
b8:
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = bp
	c1 = bp
	c2 = c0
	goto ap
b7:
	gl = base.B2i32(aE&-3 == 0)
	if aE&-3 == 0 {
		aF = gl
		aG = c0
		goto n
	}
	bp = 6
	goto b8
aq:
	bq = 0
	gn = m.G1
	if gn == 2 {
		goto b9
	}
	c4 = bq
	br = bq
ca:
	gv = m.G1
	if gv == 2 {
		goto cb
	}
	bs = bq
cc:
	gC = m.G1
	if gC == 0 {
		goto cd
	}
	aH = c4
ce:
	gE = m.G1
	c5 = 0
	if base.B2i32(gE == c5)|base.B2i32(bs == c5) != 0 {
		goto cf
	}
	A = aH
cg:
	gH = m.G1
	if gH == 0 {
		goto ch
	}
	bt = br
ci:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(bs == 1) != 0 {
		goto cj
	}
ck:
	gM = m.G1
	if gM == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gX = m.G1
	if gX == 1 {
		d = w
		e = H
		f = aF
		g = aG
		h = l
		i = v
		j = 4
		goto a
	}
	q = db
	goto ar
b9:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 8
	gs = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(gs)))
	gt = *(*int32)(unsafe.Add(a, uint32(c3)))
	gu = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	c4 = gt
	br = gu
	goto ca
s:
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = c9
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 4
	gT = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(da))) = c7
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = c8
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 8
	db = 0
	goto r
cb:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 4
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	bs = gB
	goto cc
cd:
	gD = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = gD
	goto ce
cf:
	m.StepsLeft = b - 1
	gF = Fn2815(m, aH, 8, 40)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		c7 = aH
		c8 = br
		c9 = 0
		goto s
	}
	A = gF
	goto cg
ch:
	*(*int64)(unsafe.Add(a, uint32(A+12))) = 2
	gI = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = gI | 16777216
	bt = A + 16
	goto ci
cj:
	m.StepsLeft = b - 1
	gK = Fn5804(m, bt, 17891568, 0)
	a = m.M
	b = m.StepsLeft
	c6 = 1
	gL = m.G1
	if gL == c6 {
		c7 = A
		c8 = bt
		c9 = c6
		goto s
	}
	goto ck
cl:
	gN = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = gN | 32768
	m.StepsLeft = b - 1
	Fn2821(m)
	a = m.M
	b = m.StepsLeft
	db = A
	goto r
as:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(q+4))) = bu
	dc = base.B2i32(w <= bu)
	if w <= bu {
		af = w
		ag = H
		N = dc
		x = q
		k = l
		o = v
		goto d
	}
	dd = dc
	goto at
av:
	g0 = *(*int32)(unsafe.Add(a, uint32(I)))
	aI = g0
	goto aw
ax:
	bw = 0
	g2 = m.G1
	if g2 == 2 {
		goto cm
	}
	n = aI
	df = bw
	dg = bw
cn:
	ha = m.G1
	if ha == 2 {
		goto co
	}
	aJ = bw
cp:
	hh = m.G1
	if hh == 0 {
		goto cq
	}
	aK = df
	ad = dg
cr:
	hj = m.G1
	if hj == 0 {
		goto cs
	}
	aL = aK
ct:
	hk = m.G1
	if hk == 0 {
		goto cu
	}
	bA = aL
cv:
	hn = m.G1
	dj = 0
	if base.B2i32(hn == dj)|base.B2i32(aJ == dj) != 0 {
		goto cw
	}
	aM = bA
cx:
	hq = m.G1
	if base.B2i32(hq == 0)&base.B2i32(aM == 2) != 0 {
		bC = n
		dm = aM
		goto cy
	}
	aN = aM
cz:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(aJ == 1) != 0 {
		goto cA
	}
	dl = n
cB:
	aO = dl
	bB = aN
t:
	hu = m.G1
	if hu == 0 {
		goto cC
	}
	bC = aO
	dm = bB
cy:
	hv = m.G1
	if hv == 0 {
		goto cD
	}
	bD = bC
cE:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(aJ == 2) != 0 {
		goto cF
	}
cG:
	hz = m.G1
	if hz == 0 {
		goto cH
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	hJ = m.G1
	if hJ == 1 {
		d = L
		e = I
		f = aI
		g = q
		h = l
		i = bv
		j = 5
		goto a
	}
	r = dn
	goto ay
cm:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 12
	g6 = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(g6)))
	g7 = *(*int32)(unsafe.Add(a, uint32(bx)))
	g8 = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	g9 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	n = g7
	df = g9
	dg = g8
	goto cn
h:
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = bG
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 4
	hF = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bE
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = ad
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 12
	dn = 0
	goto u
co:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 4
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	aJ = hg
	goto cp
cq:
	hi = m.G0
	dh = hi - 16
	m.G0 = dh
	aK = base.B2i32(n&255 == 14)
	ad = dh
	goto cr
cs:
	if aK != 0 {
		aO = n
		bB = aK
		goto t
	}
	aL = base.B2i32(n == 0)
	goto ct
cu:
	if aL != 0 {
		bz = aL
		goto i
	}
	by = n & 3
	if by != 0 {
		bz = by
		goto i
	}
	hl = *(*int32)(unsafe.Add(a, uint32(n)))
	if hl&31 == 20 {
		aO = n
		bB = by
		goto t
	}
	di = *(*int32)(unsafe.Add(a, uint32(n)))
	hm = base.B2i32(di&31 != 5)
	if di&31 != 5 {
		bz = hm
		goto i
	}
	aN = n
	goto cz
i:
	bA = bz
	goto cv
cw:
	m.StepsLeft = b - 1
	ho = Fn4449(m, n, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		bE = n
		bF = bA
		bG = 0
		goto h
	}
	aM = ho
	goto cx
cA:
	m.StepsLeft = b - 1
	hs = Fn6297(m, aN)
	a = m.M
	b = m.StepsLeft
	dk = 1
	ht = m.G1
	if ht == dk {
		bE = n
		bF = aN
		bG = dk
		goto h
	}
	dl = hs
	goto cB
cC:
	m.G0 = ad + 16
	dn = aO
	goto u
cD:
	*(*int32)(unsafe.Add(a, uint32(ad))) = bC
	hw = *(*int32)(unsafe.Add(a, _consts[36]))
	bD = hw
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn2345(m, bD, 16845794, ad)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		bE = bD
		bF = dm
		bG = 2
		goto h
	}
	goto cG
cH:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	if r&255 == 14 {
		goto cI
	}
	hL = *(*int32)(unsafe.Add(a, uint32(r+20)))
	do = hL
cJ:
	aP = base.B2i32(do&14 == 8)
cK:
	if aP != 0 {
		aS = r
		bM = aP
		goto aI
	}
	bI = aP
	goto aA
cI:
	if uint32(r) < 44800 {
		aP = 0
		goto cK
	}
	do = int32(uint32(r) >> 8)
	goto cJ
aB:
	hN = m.G1
	if hN == 2 {
		goto cL
	}
	aQ = q
	bJ = r
cM:
	hU = m.G1
	hV = m.G1
	if hV == 2 {
		goto cN
	}
	dq = 0
cO:
	if base.B2i32(hU == 0)|base.B2i32(dq == 0) != 0 {
		goto cP
	}
	ds = aQ
cQ:
	h4 = m.G1
	if h4 == 0 {
		goto cR
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ie = m.G1
	if ie == 1 {
		d = L
		e = I
		f = r
		g = q
		h = l
		i = bI
		j = 6
		goto a
	}
	bK = dv
	goto aC
cL:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 8
	hR = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(hR)))
	hS = *(*int32)(unsafe.Add(a, uint32(dp)))
	hT = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	aQ = hS
	bJ = hT
	goto cM
cS:
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = dr
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 4
	ia = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(du))) = aQ
	*(*int32)(unsafe.Add(a, uint32(du)+4)) = bJ
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 8
	dv = 0
	goto v
cN:
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY - 4
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	dq = h1
	goto cO
cP:
	dr = 0
	m.StepsLeft = b - 1
	h2 = Fn3111(m, aQ, bJ, dr)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		goto cS
	}
	ds = h2
	goto cQ
cR:
	if ds != 0 {
		goto cT
	}
	dt = 0
cU:
	dv = dt
	goto v
cT:
	dt = 6
	goto cU
aD:
	bL = bK & -3
	if bL != 0 {
		dz = L
		bN = I
		aV = r
		bO = bL
		goto aO
	}
	ae = bL
	goto aE
aF:
	m.StepsLeft = b - 1
	ii = Fn3127(m, q, r, 6)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		d = L
		e = I
		f = r
		g = q
		h = l
		i = ae
		j = 7
		goto a
	}
	dw = ii
	goto aG
aH:
	dx = I + 4
	aR = L - 1
	dy = base.B2i32(aR == 0)
	if aR == 0 {
		af = aR
		ag = dx
		N = dy
		x = q
		k = l
		o = ae
		goto d
	}
	L = aR
	I = dx
	de = dy
	bv = ae
	goto au
aJ:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aS
	im = *(*int32)(unsafe.Add(a, _consts[1]))
	aT = im
	aU = u + 16
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn2345(m, aT, 16959454, aU)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		d = aT
		e = aU
		f = aS
		g = q
		h = l
		i = bM
		j = 8
		goto a
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(u))) = aV
	ir = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = ir
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn2345(m, aW, 16959482, u)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		d = aW
		e = bN
		f = aV
		g = q
		h = l
		i = bO
		j = 9
		goto a
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	m.StepsLeft = b - 1
	iw = Fn3137(m, x)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		d = af
		e = ag
		f = N
		g = x
		h = k
		i = o
		j = 10
		goto a
	}
	s = iw
	goto aV
aW:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(s+4))) = dA
	aX = base.B2i32(s == dA)
	goto aX
aY:
	if aX != 0 {
		ah = aX
		goto e
	}
	dB = s & 3
	if dB != 0 {
		ah = dB
		goto e
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	bP = iA & 8
	if bP != 0 {
		ah = bP
		goto e
	}
	bQ = bP
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn6784(m, s)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		d = bQ
		e = s
		f = N
		g = x
		h = k
		i = o
		j = 11
		goto a
	}
	goto a1
a2:
	iE = m.G1
	if iE == 2 {
		goto cV
	}
	aY = Q
cW:
	iL = m.G1
	iM = m.G1
	if iM == 2 {
		goto cX
	}
	dC = 0
cY:
	if base.B2i32(iL == 0)|base.B2i32(dC == 0) != 0 {
		goto cZ
	}
	dE = aY
c0:
	iV = m.G1
	if iV == 0 {
		goto c1
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	i6 = m.G1
	if i6 == 1 {
		d = ah
		e = s
		f = N
		g = x
		h = k
		i = o
		j = 12
		goto a
	}
	T = dG
	goto a3
cV:
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH - 4
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	aY = iK
	goto cW
c2:
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = 0
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	dF = 4
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + dF
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = aY
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 + dF
	dG = 0
	goto w
cX:
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP - 4
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	dC = iS
	goto cY
cZ:
	dD = 1
	m.StepsLeft = b - 1
	iT = Fn1758(m, aY, dD)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == dD {
		goto c2
	}
	dE = iT
	goto c0
c1:
	dG = dE
	goto w
a4:
	i8 = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	aZ = i8
	goto a5
a6:
	dH = 0
	ja = m.G1
	if ja == 2 {
		goto c3
	}
	U = T
	dI = aZ
	bS = dH
c4:
	ji = m.G1
	if ji == 2 {
		goto c5
	}
	a0 = dH
c6:
	jp = m.G1
	if jp == 0 {
		goto c7
	}
	ai = dI
c8:
	jr = m.G1
	if ai != 0 {
		goto c9
	}
	dJ = 1
da:
	if dJ != 0 {
		goto db
	}
	V = U
dc:
	jw = m.G1
	if jw != 0 {
		goto dd
	}
	a1 = V + 4
de:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(a0 == 1) != 0 {
		goto df
	}
	O = ai
dg:
	jA = m.G1
	if jA == 0 {
		goto dh
	}
	bU = a1
di:
	jB = m.G1
	if jB == 0 {
		goto dj
	}
dk:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(a0 == 2) != 0 {
		goto dl
	}
j:
	jE = m.G1
	if jE == 0 {
		goto dm
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	jO = m.G1
	if jO == 1 {
		d = aZ
		e = s
		f = T
		g = x
		h = k
		i = o
		j = 13
		goto a
	}
	b1 = b0
	goto a7
c3:
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd - 12
	je = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(je)))
	jf = *(*int32)(unsafe.Add(a, uint32(bR)))
	jg = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	jh = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	U = jf
	dI = jh
	bS = jg
	goto c4
l:
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = bY
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ + 4
	jK = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = bV
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = bW
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = bX
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + 12
	b0 = 0
	goto k
c5:
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl - 4
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	a0 = jo
	goto c6
c7:
	jq = *(*int32)(unsafe.Add(a, uint32(U)))
	ai = base.B2i32(jq&31 != 2)
	goto c8
c9:
	dJ = jr
	goto da
db:
	js = m.G1
	dK = 0
	if base.B2i32(js == dK)|base.B2i32(a0 == dK) != 0 {
		goto dn
	}
	bT = U
do:
	jv = m.G1
	if jv == 0 {
		goto dp
	}
	V = bT
	goto dc
dn:
	m.StepsLeft = b - 1
	jt = Fn1769(m, U)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		bV = U
		bW = ai
		bX = bS
		bY = 0
		goto l
	}
	bT = jt
	goto do
dp:
	b0 = bT
	goto k
dd:
	a1 = bS
	goto de
df:
	m.StepsLeft = b - 1
	jy = Fn1771(m, V)
	a = m.M
	b = m.StepsLeft
	dL = 1
	jz = m.G1
	if jz == dL {
		bV = V
		bW = ai
		bX = a1
		bY = dL
		goto l
	}
	O = jy
	goto dg
dh:
	*(*int32)(unsafe.Add(a, uint32(a1))) = O
	bU = base.B2i32(O == 0)
	goto di
dj:
	if bU != 0 {
		goto j
	}
	if O&3 != 0 {
		goto j
	}
	goto dk
dl:
	m.StepsLeft = b - 1
	Fn2819(m, V, O)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		bV = V
		bW = O
		bX = bU
		bY = 2
		goto l
	}
	goto j
dm:
	b0 = O
	goto k
a8:
	m.StepsLeft = b - 1
	jQ = Fn6237(m, T, s)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == 1 {
		d = b1
		e = s
		f = T
		g = x
		h = k
		i = o
		j = 14
		goto a
	}
	p = jQ
	goto a9
ba:
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if jT&1 != 0 {
		goto dq
	}
	dM = 96
dr:
	b2 = *(*int32)(unsafe.Add(a, uint32(p+dM)))
	dN = b2 + 20
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(b2+16))))
	if jU&1 != 0 {
		goto ds
	}
	jV = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = jV
dt:
	b3 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	*(*int32)(unsafe.Add(a, uint32(dO+8))) = b3
	a2 = b2
	B = b3
	J = base.B2i32(b3 == 0)
	goto bb
dq:
	dM = 104
	goto dr
ds:
	dO = dN
	goto dt
bc:
	if J != 0 {
		goto f
	}
	if B&3 != 0 {
		goto f
	}
	goto bd
be:
	m.StepsLeft = b - 1
	Fn2819(m, a2, B)
	a = m.M
	b = m.StepsLeft
	jY = m.G1
	if jY == 1 {
		d = a2
		e = p
		f = B
		g = J
		h = k
		i = o
		j = 15
		goto a
	}
	goto f
bf:
	aj = a2
	goto bg
bh:
	dP = jZ
	goto bi
bj:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(c == 16) != 0 {
		goto du
	}
	a4 = aj
dv:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(c == 17) != 0 {
		goto dw
	}
dx:
	b4 = a4
	goto bk
du:
	j2 = m.G1
	if j2 == 2 {
		goto dy
	}
	a3 = k
dz:
	j9 = m.G1
	ka = m.G1
	if ka == 2 {
		goto dA
	}
	dQ = 0
dB:
	if base.B2i32(j9 == 0)|base.B2i32(dQ == 0) != 0 {
		goto dC
	}
	dR = a3
dD:
	kj = m.G1
	if kj == 0 {
		goto dE
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ku = m.G1
	if ku == 1 {
		d = aj
		e = p
		f = B
		g = J
		h = k
		i = o
		j = 16
		goto a
	}
	a4 = dT
	goto dv
dy:
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 - 4
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	a3 = j8
	goto dz
dF:
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = 0
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	dS = 4
	*(*int32)(unsafe.Add(a, uint32(km))) = ko + dS
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = a3
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt + dS
	dT = 0
	goto x
dA:
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd - 4
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	dQ = kg
	goto dB
dC:
	m.StepsLeft = b - 1
	kh = Fn4447(m, a3, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	ki = m.G1
	if ki == 1 {
		goto dF
	}
	dR = kh
	goto dD
dE:
	dT = dR
	goto x
dw:
	m.StepsLeft = b - 1
	Fn6236(m, Q, a4, p)
	a = m.M
	b = m.StepsLeft
	kw = m.G1
	if kw == 1 {
		d = a4
		e = p
		f = B
		g = J
		h = k
		i = o
		j = 17
		goto a
	}
	goto dx
bl:
	b5 = 0
	ky = m.G1
	if ky == 2 {
		goto dG
	}
	ak = Q
	b6 = p
	dU = b5
	dV = b5
dH:
	kH = m.G1
	if kH == 2 {
		goto dI
	}
	b7 = b5
dJ:
	kO = m.G1
	if kO == 0 {
		goto dK
	}
	al = b6
	a6 = dU
	a7 = dV
dL:
	kS = m.G1
	if al != 0 {
		goto dM
	}
	dW = 1
dN:
	if dW != 0 {
		goto dO
	}
	ca = al
dP:
	kX = m.G1
	if kX == 0 {
		goto dQ
	}
	a8 = ak
	cb = a6
dR:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(b7 == 1) != 0 {
		goto dS
	}
	d0 = a8
dT:
	k1 = m.G1
	if k1 == 0 {
		goto dU
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	lb = m.G1
	if lb == 1 {
		d = b4
		e = p
		f = B
		g = J
		h = k
		i = o
		j = 18
		goto a
	}
	d6 = d5
	goto bm
dG:
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB - 16
	kC = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(kC)))
	kD = *(*int32)(unsafe.Add(a, uint32(a5)))
	kE = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	kF = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	kG = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	ak = kD
	b6 = kG
	dU = kE
	dV = kF
	goto dH
z:
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = d4
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 + 4
	k7 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = d1
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = d2
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = d3
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = a7
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + 16
	d5 = 0
	goto y
dI:
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK - 4
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	b7 = kN
	goto dJ
dK:
	kP = m.G0
	b8 = kP - 16
	m.G0 = b8
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = b6
	kQ = *(*int32)(unsafe.Add(a, _consts[37]))
	kR = *(*int32)(unsafe.Add(a, _consts[39]))
	al = kR
	a6 = kQ
	a7 = b8
	goto dL
dM:
	dW = kS
	goto dN
dO:
	kT = m.G1
	dX = 0
	if base.B2i32(kT == dX)|base.B2i32(b7 == dX) != 0 {
		goto dV
	}
	b9 = al
dW:
	kW = m.G1
	if kW == 0 {
		goto dX
	}
dY:
	ca = b9
	goto dP
dV:
	m.StepsLeft = b - 1
	kU = Fn6292(m, 16877329, 9)
	a = m.M
	b = m.StepsLeft
	kV = m.G1
	if kV == 1 {
		d1 = ak
		d2 = al
		d3 = a6
		d4 = 0
		goto z
	}
	b9 = kU
	goto dW
dX:
	*(*int32)(unsafe.Add(a, _consts[39])) = b9
	goto dY
dQ:
	if ak != 0 {
		goto dZ
	}
	dY = a6
d0:
	a8 = dY
	cb = a7 + 12
	goto dR
dZ:
	dY = ak
	goto d0
dS:
	m.StepsLeft = b - 1
	kZ = Fn7039(m, a8, ca, cb)
	a = m.M
	b = m.StepsLeft
	dZ = 1
	k0 = m.G1
	if k0 == dZ {
		d1 = a8
		d2 = ca
		d3 = cb
		d4 = dZ
		goto z
	}
	d0 = kZ
	goto dT
dU:
	m.G0 = a7 + 16
	d5 = d0
	goto y
bn:
	ld = m.G0
	d7 = 16
	cc = ld - d7
	m.G0 = cc
	d8 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = d8
	le = *(*int32)(unsafe.Add(a, uint32(d8+8)))
	m.StepsLeft = b - 1
	lf = Fn6941(m, le)
	a = m.M
	b = m.StepsLeft
	m.G0 = cc + d7
	am = base.B2i32(base.B2i32(lf != 0) == 0)
	goto bo
bp:
	d9 = lg
	goto bq
br:
	lh = m.G1
	if base.B2i32(lh == 0)|base.B2i32(c == 19) != 0 {
		goto d1
	}
	ee = am
d2:
	ef = ee
	goto bs
d1:
	ea = 0
	li = m.G1
	if li == 2 {
		goto d3
	}
	ce = p
	ba = ea
	cf = ea
d4:
	lq = m.G1
	lr = m.G1
	if lr == 2 {
		goto d5
	}
	eb = 0
d6:
	if base.B2i32(lq == 0)|base.B2i32(eb == 0) != 0 {
		goto d7
	}
	ec = ba
d8:
	lA = m.G1
	if lA == 0 {
		goto d9
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	lK = m.G1
	if lK == 1 {
		d = am
		e = p
		f = B
		g = J
		h = k
		i = o
		j = 19
		goto a
	}
	ee = ed
	goto d2
d3:
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll - 12
	lm = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(lm)))
	ln = *(*int32)(unsafe.Add(a, uint32(cd)))
	lo = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	lp = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	ce = lp
	ba = ln
	cf = lo
	goto d4
ea:
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = cg
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF + 4
	lG = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ba
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = ce
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ + 12
	ed = 0
	goto A
d5:
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu - 4
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	eb = lx
	goto d6
d7:
	cg = 0
	m.StepsLeft = b - 1
	ly = Fn7148(m, ba, cf, ce, cg, cg)
	a = m.M
	b = m.StepsLeft
	lz = m.G1
	if lz == 1 {
		goto ea
	}
	ec = ly
	goto d8
d9:
	ed = ec
	goto A
bt:
	m.G0 = u + 32
	m.StepsLeft = b
	return p
bv:
	m.StepsLeft = b - 1
	Fn6954(m, ci, 0, -1)
	a = m.M
	b = m.StepsLeft
	lN = m.G1
	if lN == 1 {
		d = ci
		e = eg
		f = eh
		g = ei
		h = ej
		i = ek
		j = 20
		goto a
	}
	goto bw
bx:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6874(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, cW, cX, cY, cZ, c0, A, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var da, c, d, r, bO, B, aT, v, t, bP, x, db, dc, dd, de, df int32
	var dg, dh, f, di, bQ, bR, aU, L, dj, bS, aV, dk, dl, dm, dn, do int32
	var bT, dp, dq, bU, bV, dr, ds, dt, du, dv, dw, dx, bW, dy, dz, bX int32
	var dA, an, ao, dB, dC, bY, ap, dD, bZ, dE, dF, b0, aW, dG, dH, dI int32
	var dJ, dK, dL, dM, b1, dN, dO, dP, b2, dQ, aX, dR, dS, G, e, dT int32
	var b3, dU, b4, dV, dW, dX, b5, b6, aY, dY, dZ, d0, aq, d1, H, d2 int32
	var b7, b8, R, d3, d4, d5, d6, d7, u, d8, d9, ea, y, eb, ec, ar int32
	var ed, ee, ef, S, eg, eh, T, b9, ei, as, ej, ek, el, em, en, U int32
	var eo, ep, eq, er, es, aZ, a0, at, ca, cb, et, eu, ev, ew, ex, ey int32
	var ez, cc, eA, eB, a1, cd, eC, eD, eE, a2, a3, eF, ce, eG, eH, cf int32
	var eI, eJ, eK, eL, eM, eN, eO, V, eP, eQ, eR, cg, eS, D, eT, ch int32
	var eU, eV, a4, au, I, eW, a5, a6, eX, eY, a7, eZ, ci, a8, e0, W int32
	var av, e1, e2, e3, a9, e4, ba, bb, aw, bc, bd, e5, ax, e6, e7, e8 int32
	var e9, fa, ay, fb, fc, fd, fe, J, O, X, cj, ff, fg, fh, fi, fj int32
	var fk, fl, be, fm, P, fn, fo, ck, cl, cm, az, aA, fp, bf, cn, fq int32
	var co, fr, fs, ft, cp, fu, cq, aB, aC, fv, fw, bg, fx, cr, fy, fz int32
	var cs, ct, cu, cv, fA, fB, fC, fD, fE, fF, aD, fG, fH, fI, cw, fJ int32
	var cx, bh, bi, z, E, bj, fK, aE, fL, fM, fN, fO, fP, Y, fQ, fR int32
	var fS, fT, fU, bk, bl, aF, cy, cz, fV, fW, fX, fY, fZ, f0, f1, cA int32
	var f2, f3, bm, cB, f4, f5, f6, bn, bo, f7, cC, f8, f9, cD, ga, gb int32
	var gc, gd, ge, gf, gg, Z, gh, gi, gj, cE, gk, s, gl, cF, gm, gn int32
	var bp, w, aG, gp, bq, br, gq, gr, aH, gs, aI, gt, bs, bt, gu, gv int32
	var bu, gw, bv, aa, K, gx, gy, gz, gA, N, gB, gC, gD, gE, bw, bx int32
	var aJ, ab, ac, gF, by, bz, gG, gH, bA, gI, gJ, cG, gK, gL, bB, aK int32
	var bC, gM, gN, gO, cH, bD, bE, bF, bG, bH, bI, bJ, bK, bL, gP, bM int32
	var ad, cI, aL, aM, aN, aO, aP, aQ, gQ, gR, ae, gS, gT, gU, gV, gW int32
	var gX, gY, gZ, aR, g0, g1, g2, g3, g4, g5, g6, g7, cJ, g8, g9, cK int32
	var ha, hb, hc, hd, he, hf, cL, hg, hh, hi, hj, hk, cM, hl, aS, hm int32
	var hn, ho, hp, af, ag, Q, ah, ai, aj, ak, al, am, hq, hr, hs, cN int32
	var cO, cP, cQ, cR, cS, cT, cU, cV, ht, hu, bN, hv, hw, hx, g, h int32
	var i, j, k, l, n, o, p, q, hy, hz, hA, hB, hC, hD, C, hE int32
	var hF, hG int32
	F = 0
	cW = m.G1
	if cW == 2 {
		goto r
	}
	c = l0
	d = l1
	r = l2
	bO = F
	B = F
	aT = F
	v = F
	t = F
	bP = F
	x = F
s:
	db = m.G1
	if db == 2 {
		goto t
	}
	f = F
u:
	di = m.G1
	if di == 0 {
		goto v
	}
	aU = bO
	L = bP
w:
	dj = m.G1
	bS = 0
	if base.B2i32(dj == bS)|base.B2i32(f == bS) != 0 {
		goto x
	}
	aX = aU
y:
	dR = m.G1
	if dR == 0 {
		goto z
	}
	G = aX
	e = aT
A:
	dT = m.G1
	if G != 0 {
		goto B
	}
	b3 = 1
C:
	if b3 != 0 {
		goto D
	}
	bM = c
	ad = d
	cI = r
	aL = G
	aM = B
	aN = e
	aO = v
	aP = t
	aQ = x
E:
	gQ = m.G1
	if gQ == 0 {
		goto F
	}
	ae = cI
G:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(f == 18) != 0 {
		goto H
	}
	aS = bM
I:
	hm = m.G1
	if hm == 0 {
		goto J
	}
K:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(f == 19) != 0 {
		goto L
	}
M:
	hp = m.G1
	if hp == 0 {
		goto N
	}
	af = aS
	ag = ad
	Q = ae
	ah = aL
	ai = aM
	aj = aN
	ak = aO
	al = aP
	am = aQ
b:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(f == 20) != 0 {
		goto O
	}
P:
	hs = m.G1
	if hs == 0 {
		goto Q
	}
	cN = af
	cO = ag
	cP = Q
	cQ = ah
	cR = ai
	cS = aj
	cT = ak
	cU = al
	cV = am
R:
	ht = m.G1
	if ht == 0 {
		goto S
	}
	bN = cN
T:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(f == 21) != 0 {
		goto U
	}
V:
	hx = m.G1
	if hx == 0 {
		goto W
	}
	m.StepsLeft = b
	return
r:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 40
	c0 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(A)))
	c2 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(A)+24))
	c7 = *(*int32)(unsafe.Add(a, uint32(A)+28))
	c8 = *(*int32)(unsafe.Add(a, uint32(A)+32))
	c9 = *(*int32)(unsafe.Add(a, uint32(A)+36))
	da = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c = c1
	d = da
	r = c2
	bO = c3
	B = c5
	aT = c4
	v = c6
	t = c7
	bP = c8
	x = c9
	goto s
a:
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = q
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 4
	hD = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = p
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 40
	m.StepsLeft = b
	return
t:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	f = dh
	goto u
v:
	bQ = m.G0
	bR = bQ - 16
	m.G0 = bR
	aU = bQ
	L = bR
	goto w
x:
	aV = 0
	dk = m.G1
	if dk == 2 {
		goto X
	}
	bU = aV
	bV = aV
Y:
	dr = m.G1
	if dr == 2 {
		goto Z
	}
	bW = aV
aa:
	dy = m.G1
	if dy == 0 {
		goto ab
	}
	an = bU
	ao = bV
ac:
	dB = m.G1
	if dB == 0 {
		goto ad
	}
	ap = an
ae:
	dD = m.G1
	bZ = 0
	if base.B2i32(dD == bZ)|base.B2i32(bW == bZ) != 0 {
		goto af
	}
	b0 = ap
ag:
	aW = b0
f:
	dG = m.G1
	if dG == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dQ = m.G1
	if dQ == 1 {
		g = c
		h = d
		i = r
		j = aU
		k = B
		l = aT
		n = v
		o = t
		p = x
		q = 0
		goto a
	}
	aX = b2
	goto y
X:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 8
	do = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(bT)))
	dq = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	bU = dp
	bV = dq
	goto Y
ai:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = 0
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = ap
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = ao
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 8
	b2 = 0
	goto g
Z:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	bW = dx
	goto aa
ab:
	dz = m.G0
	bX = dz - 16
	m.G0 = bX
	dA = *(*int32)(unsafe.Add(a, _consts[34]))
	an = dA
	ao = bX
	goto ac
ad:
	if an == 0 {
		goto aj
	}
	dC = *(*int32)(unsafe.Add(a, _consts[35]))
	if dC == 0 {
		aW = an
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bY
	ap = bY
	goto ae
aj:
	aW = 18637072
	goto f
af:
	m.StepsLeft = b - 1
	dE = Fn7216(m, ap)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		goto ai
	}
	b0 = dE
	goto ag
ah:
	m.G0 = ao + 16
	b2 = aW
	goto g
z:
	dS = *(*int32)(unsafe.Add(a, uint32(aX)))
	G = base.B2i32(base.B2i32(d&14 == 10)&base.B2i32(174 < uint32(d)) == 0)
	e = dS
	goto A
B:
	b3 = dT
	goto C
D:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(f == 1) != 0 {
		goto ak
	}
al:
	dW = m.G1
	if dW == 0 {
		goto am
	}
	aY = G
an:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(f == 2) != 0 {
		goto ao
	}
	aq = aY
ap:
	d1 = m.G1
	if d1 != 0 {
		goto aq
	}
	H = base.B2i32(aq == 0)
ar:
	d2 = m.G1
	if H|d2 == 0 {
		goto as
	}
	R = aq
at:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(f == 3) != 0 {
		goto au
	}
av:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(f == 4) != 0 {
		goto aw
	}
	u = x
ax:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(f == 5) != 0 {
		goto ay
	}
	y = r
az:
	eb = m.G1
	if eb == 0 {
		goto aA
	}
	ar = R
aB:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(f == 6) != 0 {
		goto aC
	}
	S = H
aD:
	eg = m.G1
	eh = m.G1
	if eh != 0 {
		goto aE
	}
	T = base.B2i32(S != 2)
aF:
	if T != 0 {
		goto aG
	}
	b9 = 1
aH:
	if b9 != 0 {
		goto aI
	}
	ba = y
	bb = T
	aw = S
	bc = v
	bd = t
aJ:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(f == 10) != 0 {
		goto aK
	}
	cx = bc
aL:
	bh = ba
	bi = bb
	z = aw
	E = cx
	bj = bd
aM:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(f == 11) != 0 {
		goto aN
	}
	s = bi
aO:
	gl = m.G1
	if gl == 0 {
		goto aP
	}
	w = bh
	aG = bj
aQ:
	gp = m.G1
	if gp == 0 {
		goto aR
	}
	br = aG
aS:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(f == 12) != 0 {
		goto aT
	}
aU:
	aH = br
h:
	gs = m.G1
	if gs == 0 {
		goto aV
	}
	aI = e
aW:
	gt = m.G1
	if gt == 0 {
		goto aX
	}
	bt = aI
aY:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(f == 13) != 0 {
		goto aZ
	}
a0:
	bu = bt
i:
	gw = m.G1
	if gw == 0 {
		goto a1
	}
	aa = bu
	K = aH
a2:
	gx = m.G1
	if gx == 0 {
		goto a3
	}
a4:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(f == 14) != 0 {
		goto a5
	}
c:
	gA = m.G1
	if gA == 0 {
		goto a6
	}
	N = aa
a7:
	gB = m.G1
	if gB == 0 {
		goto a8
	}
a9:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(f == 15) != 0 {
		goto ba
	}
d:
	gE = m.G1
	if gE == 0 {
		goto bb
	}
	aJ = w
	ab = z
	ac = E
bc:
	gF = m.G1
	if gF == 0 {
		goto bd
	}
	bz = aJ
be:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(f == 16) != 0 {
		goto bf
	}
bg:
	bA = bz
j:
	gI = m.G1
	if gI == 0 {
		goto bh
	}
	aK = d
	bC = bA
bi:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(f == 17) != 0 {
		goto bj
	}
	cH = c
bk:
	bD = cH
	bE = aK
	bF = bC
	bG = s
	bH = ab
	bI = N
	bJ = ac
	bK = K
	bL = u
k:
	gP = m.G1
	if gP == 0 {
		goto bl
	}
	bM = bD
	ad = bE
	cI = bF
	aL = bG
	aM = bH
	aN = bI
	aO = bJ
	aP = bK
	aQ = bL
	goto E
ak:
	m.StepsLeft = b - 1
	Fn1752(m, c)
	a = m.M
	b = m.StepsLeft
	b4 = 1
	dV = m.G1
	if dV == b4 {
		g = c
		h = d
		i = r
		j = G
		k = B
		l = e
		n = v
		o = t
		p = x
		q = b4
		goto a
	}
	goto al
am:
	if r == 0 {
		af = c
		ag = d
		Q = r
		ah = G
		ai = B
		aj = e
		ak = v
		al = t
		am = x
		goto b
	}
	if r&3 != 0 {
		af = c
		ag = d
		Q = r
		ah = G
		ai = B
		aj = e
		ak = v
		al = t
		am = x
		goto b
	}
	dX = *(*int32)(unsafe.Add(a, uint32(r)))
	if dX&31 != 5 {
		af = c
		ag = d
		Q = r
		ah = G
		ai = B
		aj = e
		ak = v
		al = t
		am = x
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	b6 = base.B2i32(b5 == 0)
	if b5 == 0 {
		cN = c
		cO = d
		cP = r
		cQ = b6
		cR = B
		cS = e
		cT = v
		cU = t
		cV = x
		goto R
	}
	aY = b6
	goto an
ao:
	m.StepsLeft = b - 1
	dZ = Fn6875(m, c, d)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		g = c
		h = d
		i = r
		j = aY
		k = B
		l = e
		n = v
		o = t
		p = x
		q = 2
		goto a
	}
	aq = dZ
	goto ap
aq:
	H = B
	goto ar
as:
	b7 = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	b8 = base.B2i32(b7 != 10)
	if b7 != 10 {
		bD = c
		bE = d
		bF = r
		bG = b8
		bH = H
		bI = e
		bJ = v
		bK = t
		bL = x
		goto k
	}
	R = b8
	goto at
au:
	m.StepsLeft = b - 1
	Fn6876(m, c, d, 10)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		g = c
		h = d
		i = r
		j = R
		k = H
		l = e
		n = v
		o = t
		p = x
		q = 3
		goto a
	}
	goto av
aw:
	m.StepsLeft = b - 1
	d6 = Fn6875(m, c, d)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		g = c
		h = d
		i = r
		j = R
		k = H
		l = e
		n = v
		o = t
		p = x
		q = 4
		goto a
	}
	u = d6
	goto ax
ay:
	m.StepsLeft = b - 1
	d9 = Fn5880(m, r)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		g = c
		h = d
		i = r
		j = R
		k = H
		l = e
		n = v
		o = t
		p = u
		q = 5
		goto a
	}
	y = d9
	goto az
aA:
	ec = *(*int32)(unsafe.Add(a, _consts[109]))
	ar = ec
	goto aB
aC:
	m.StepsLeft = b - 1
	ee = Fn3112(m, ar, y)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		g = c
		h = d
		i = y
		j = ar
		k = H
		l = e
		n = v
		o = t
		p = u
		q = 6
		goto a
	}
	S = ee
	goto aD
aE:
	T = ar
	goto aF
aG:
	b9 = eg
	goto aH
aI:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(f == 7) != 0 {
		goto bm
	}
	D = S
bn:
	eT = m.G1
	if eT == 0 {
		goto bo
	}
	au = T
	I = v
bp:
	eW = m.G1
	if eW == 0 {
		goto bq
	}
	a6 = au
br:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(f == 8) != 0 {
		goto bs
	}
bt:
	a7 = a6
l:
	eZ = m.G1
	if eZ == 0 {
		goto bu
	}
	W = a7
	av = t
bv:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(f == 9) != 0 {
		goto bw
	}
	a9 = y
bx:
	e4 = m.G1
	if e4 == 0 {
		bh = a9
		bi = W
		z = D
		E = I
		bj = av
		goto aM
	}
	ba = a9
	bb = W
	aw = D
	bc = I
	bd = av
	goto aJ
bm:
	as = 0
	ej = m.G1
	if ej == 2 {
		goto by
	}
	aZ = as
	a0 = 24
	at = 18011688
	ca = as
	cb = as
bz:
	et = m.G1
	if et == 2 {
		goto bA
	}
	cc = as
bB:
	eA = m.G1
	if eA == 0 {
		goto bC
	}
	a2 = ca
	a3 = cb
bD:
	eF = m.G1
	ce = 0
	if base.B2i32(eF == ce)|base.B2i32(cc == ce) != 0 {
		goto bE
	}
	cf = at
bF:
	eI = m.G1
	if eI == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eS = m.G1
	if eS == 1 {
		g = c
		h = d
		i = y
		j = T
		k = S
		l = e
		n = v
		o = t
		p = u
		q = 7
		goto a
	}
	D = cg
	goto bn
by:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 20
	en = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(U)))
	ep = *(*int32)(unsafe.Add(a, uint32(U)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(U)+8))
	er = *(*int32)(unsafe.Add(a, uint32(U)+12))
	es = *(*int32)(unsafe.Add(a, uint32(U)+16))
	aZ = eo
	a0 = ep
	at = eq
	ca = es
	cb = er
	goto bz
bH:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = 0
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aZ
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = a2
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 20
	cg = 0
	goto m
bA:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	cc = ez
	goto bB
bC:
	eB = m.G0
	a1 = eB - 16
	m.G0 = a1
	cd = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = cd
	eC = *(*int32)(unsafe.Add(a, uint32(cd+28)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC+12)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD+328)))
	a2 = eE
	a3 = a1
	goto bD
bE:
	m.StepsLeft = b - 1
	eG = Fn2826(m, a2, aZ, a0, at)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		goto bH
	}
	cf = eG
	goto bF
bG:
	m.G0 = a3 + 16
	cg = cf
	goto m
bo:
	ch = D + 20
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(D+16))))
	if eU&1 == 0 {
		goto bI
	}
	a4 = ch
bJ:
	*(*int32)(unsafe.Add(a, uint32(a4))) = y
	au = base.B2i32(y == 0)
	I = a4
	goto bp
bI:
	eV = *(*int32)(unsafe.Add(a, uint32(ch)))
	a4 = eV
	goto bJ
bq:
	if au != 0 {
		a7 = au
		goto l
	}
	a5 = y & 3
	if a5 != 0 {
		a7 = a5
		goto l
	}
	a6 = a5
	goto br
bs:
	m.StepsLeft = b - 1
	Fn2819(m, D, y)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		g = c
		h = d
		i = y
		j = a6
		k = D
		l = e
		n = I
		o = t
		p = u
		q = 8
		goto a
	}
	goto bt
bu:
	*(*int32)(unsafe.Add(a, uint32(I+4))) = 2
	ci = I + 20
	a8 = I + 16
	*(*int32)(unsafe.Add(a, uint32(ci))) = a8
	*(*int32)(unsafe.Add(a, uint32(a8))) = a8
	e0 = *(*int32)(unsafe.Add(a, _consts[109]))
	W = e0
	av = ci
	goto bv
bw:
	m.StepsLeft = b - 1
	e2 = Fn3127(m, W, y, D)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		g = c
		h = d
		i = y
		j = W
		k = D
		l = e
		n = I
		o = av
		p = u
		q = 9
		goto a
	}
	a9 = e2
	goto bx
aK:
	ax = 0
	e6 = m.G1
	if e6 == 2 {
		goto bK
	}
	J = aw
	O = 18011688
	X = ax
	cj = ax
bL:
	ff = m.G1
	if ff == 2 {
		goto bM
	}
	be = ax
bN:
	fm = m.G1
	if fm != 0 {
		goto bO
	}
	P = base.B2i32(J == 0)
bP:
	fn = m.G1
	if fn == 0 {
		goto bQ
	}
	cm = ax
	az = X
	aA = P
bR:
	fp = m.G1
	if fp == 0 {
		goto bS
	}
bT:
	fq = m.G1
	co = 0
	if base.B2i32(fq == co)|base.B2i32(be == co) != 0 {
		goto bU
	}
bV:
	fs = m.G1
	if fs == 0 {
		goto bW
	}
bX:
	ft = m.G1
	if ft == 0 {
		goto bY
	}
	aB = az
	aC = aA
e:
	fv = m.G1
	if fv == 0 {
		goto bZ
	}
	bg = O
b0:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(be == 1) != 0 {
		goto b1
	}
b2:
	fz = m.G1
	if fz == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fJ = m.G1
	if fJ == 1 {
		g = c
		h = d
		i = ba
		j = bb
		k = aw
		l = e
		n = bc
		o = bd
		p = u
		q = 10
		goto a
	}
	cx = cw
	goto aL
bK:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 16
	fa = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = *(*int32)(unsafe.Add(a, uint32(ay)))
	fc = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	J = fb
	O = fc
	X = fe
	cj = fd
	goto bL
o:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = cv
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = J
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = cs
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = cu
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = ct
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 16
	cw = 0
	goto n
bM:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	be = fl
	goto bN
bO:
	P = cj
	goto bP
bQ:
	if P != 0 {
		aB = X
		aC = P
		goto e
	}
	if J&3 != 0 {
		aB = X
		aC = P
		goto e
	}
	fo = *(*int32)(unsafe.Add(a, uint32(J)))
	if fo&31 != 12 {
		aB = X
		aC = P
		goto e
	}
	ck = *(*int32)(unsafe.Add(a, uint32(J+16)))
	cl = ck & -2
	cm = cl
	az = ck
	aA = cl
	goto bR
bS:
	bf = cm
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == bf {
		goto bX
	}
	cn = *(*int32)(unsafe.Add(a, uint32(bf+52)))
	if cn != 0 {
		bf = cn
		goto b4
	}
	goto bT
bU:
	m.StepsLeft = b - 1
	Fn2371(m, aA, O)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		cs = O
		ct = az
		cu = aA
		cv = 0
		goto o
	}
	goto bV
bW:
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	cp = J + 20
	if az&1 != 0 {
		goto b5
	}
	fu = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = fu
b6:
	cw = cq
	goto n
b5:
	cq = cp
	goto b6
bZ:
	fw = *(*int32)(unsafe.Add(a, uint32(O)))
	bg = fw
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn2372(m, J, bg)
	a = m.M
	b = m.StepsLeft
	cr = 1
	fy = m.G1
	if fy == cr {
		cs = bg
		ct = aB
		cu = aC
		cv = cr
		goto o
	}
	goto b2
b3:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	aE = 0
	fL = m.G1
	if fL == 2 {
		goto b7
	}
	bk = aE
	bl = 44
	aF = 18011624
	cy = aE
	cz = aE
b8:
	fV = m.G1
	if fV == 2 {
		goto b9
	}
	cA = aE
ca:
	f2 = m.G1
	if f2 == 0 {
		goto cb
	}
	bn = cy
	bo = cz
cc:
	f7 = m.G1
	cC = 0
	if base.B2i32(f7 == cC)|base.B2i32(cA == cC) != 0 {
		goto cd
	}
	cD = aF
ce:
	ga = m.G1
	if ga == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gk = m.G1
	if gk == 1 {
		g = c
		h = d
		i = bh
		j = bi
		k = z
		l = e
		n = E
		o = bj
		p = u
		q = 11
		goto a
	}
	s = cE
	goto aO
b7:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 20
	fP = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(fP)))
	fQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	fR = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	fT = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	bk = fQ
	bl = fR
	aF = fS
	cy = fU
	cz = fT
	goto b8
cg:
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = 0
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 4
	gg = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = bk
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = bn
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 20
	cE = 0
	goto p
b9:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 4
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	cA = f1
	goto ca
cb:
	f3 = m.G0
	bm = f3 - 16
	m.G0 = bm
	cB = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = cB
	f4 = *(*int32)(unsafe.Add(a, uint32(cB+28)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4+12)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5+328)))
	bn = f6
	bo = bm
	goto cc
cd:
	m.StepsLeft = b - 1
	f8 = Fn2826(m, bn, bk, bl, aF)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		goto cg
	}
	cD = f8
	goto ce
cf:
	m.G0 = bo + 16
	cE = cD
	goto p
aP:
	cF = s + 20
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(s+16))))
	if gm&1 == 0 {
		goto ch
	}
	bp = cF
ci:
	*(*int32)(unsafe.Add(a, uint32(bp+12))) = e
	w = bp
	aG = base.B2i32(e == 0)
	goto aQ
ch:
	gn = *(*int32)(unsafe.Add(a, uint32(cF)))
	bp = gn
	goto ci
aR:
	if aG != 0 {
		aH = aG
		goto h
	}
	bq = e & 3
	if bq != 0 {
		aH = bq
		goto h
	}
	br = bq
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn2819(m, s, e)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		g = c
		h = d
		i = w
		j = s
		k = z
		l = e
		n = E
		o = br
		p = u
		q = 12
		goto a
	}
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(w+16))) = c
	aI = base.B2i32(c == 0)
	goto aW
aX:
	if aI != 0 {
		bu = aI
		goto i
	}
	bs = c & 3
	if bs != 0 {
		bu = bs
		goto i
	}
	bt = bs
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn2819(m, s, c)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		g = c
		h = d
		i = w
		j = s
		k = z
		l = bt
		n = E
		o = aH
		p = u
		q = 13
		goto a
	}
	goto a0
a1:
	bv = *(*int32)(unsafe.Add(a, uint32(u+12)))
	*(*int32)(unsafe.Add(a, uint32(w+20))) = bv
	aa = bv
	K = base.B2i32(bv == 0)
	goto a2
a3:
	if K != 0 {
		goto c
	}
	if aa&3 != 0 {
		goto c
	}
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn2819(m, s, aa)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		g = c
		h = d
		i = w
		j = s
		k = z
		l = aa
		n = E
		o = K
		p = u
		q = 14
		goto a
	}
	goto c
a6:
	*(*int64)(unsafe.Add(a, uint32(w+28))) = 10
	*(*int32)(unsafe.Add(a, uint32(w+24))) = d
	*(*int32)(unsafe.Add(a, uint32(w+8))) = z
	N = base.B2i32(z == 0)
	goto a7
a8:
	if N != 0 {
		goto d
	}
	if z&3 != 0 {
		goto d
	}
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn2819(m, s, z)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		g = c
		h = d
		i = w
		j = s
		k = z
		l = N
		n = E
		o = K
		p = u
		q = 15
		goto a
	}
	goto d
bb:
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 16
	bw = E + 20
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(w+4))) = bx
	*(*int32)(unsafe.Add(a, uint32(u+12))) = s
	*(*int32)(unsafe.Add(a, uint32(bx))) = w
	*(*int32)(unsafe.Add(a, uint32(bw))) = w
	aJ = base.B2i32(s == 0)
	ab = bw
	ac = bx
	goto bc
bd:
	if aJ != 0 {
		bA = aJ
		goto j
	}
	by = s & 3
	if by != 0 {
		bA = by
		goto j
	}
	bz = by
	goto be
bf:
	m.StepsLeft = b - 1
	Fn2819(m, c, s)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		g = c
		h = d
		i = bz
		j = s
		k = ab
		l = N
		n = ac
		o = K
		p = u
		q = 16
		goto a
	}
	goto bg
bh:
	gJ = *(*int32)(unsafe.Add(a, _consts[38]))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(gJ+200))))
	gK = base.B2i32(cG&1 == 0)
	if cG&1 == 0 {
		bD = c
		bE = d
		bF = gK
		bG = s
		bH = ab
		bI = N
		bJ = ac
		bK = K
		bL = u
		goto k
	}
	if d&1 != 0 {
		goto cj
	}
	m.StepsLeft = b - 1
	gL = Fn6298(m, d)
	a = m.M
	b = m.StepsLeft
	bB = gL
ck:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bB
	aK = L + 12
	bC = bB
	goto bi
cj:
	bB = d<<8 | 14
	goto ck
bj:
	m.StepsLeft = b - 1
	gN = Fn7039(m, c, 2929, aK)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		g = c
		h = aK
		i = bC
		j = s
		k = ab
		l = N
		n = ac
		o = K
		p = u
		q = 17
		goto a
	}
	cH = gN
	goto bk
bl:
	m.G0 = L + 16
	m.StepsLeft = b
	return
F:
	gR = *(*int32)(unsafe.Add(a, _consts[110]))
	ae = gR
	goto G
H:
	gT = m.G1
	if gT == 2 {
		goto cl
	}
	aR = ad
cm:
	g0 = m.G1
	g1 = m.G1
	if g1 == 2 {
		goto cn
	}
	cJ = 0
co:
	if base.B2i32(g0 == 0)|base.B2i32(cJ == 0) != 0 {
		goto cp
	}
	cK = aR
cq:
	ha = m.G1
	if ha == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hl = m.G1
	if hl == 1 {
		g = bM
		h = ad
		i = ae
		j = aL
		k = aM
		l = aN
		n = aO
		o = aP
		p = aQ
		q = 18
		goto a
	}
	aS = cM
	goto I
cl:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	aR = gZ
	goto cm
cs:
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = 0
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	cL = 4
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + cL
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = aR
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + cL
	cM = 0
	goto q
cn:
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 - 4
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	cJ = g7
	goto co
cp:
	m.StepsLeft = b - 1
	g8 = Fn6028(m, aR)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		goto cs
	}
	cK = g8
	goto cq
cr:
	cM = cK
	goto q
J:
	*(*int32)(unsafe.Add(a, uint32(L))) = aS
	goto K
L:
	m.StepsLeft = b - 1
	Fn2345(m, ae, 16959996, L)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		g = aS
		h = ad
		i = ae
		j = aL
		k = aM
		l = aN
		n = aO
		o = aP
		p = aQ
		q = 19
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	Fn2348(m, Q, 5)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		g = af
		h = ag
		i = Q
		j = ah
		k = ai
		l = aj
		n = ak
		o = al
		p = am
		q = 20
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	hu = *(*int32)(unsafe.Add(a, _consts[1]))
	bN = hu
	goto T
U:
	m.StepsLeft = b - 1
	Fn2345(m, bN, 16860253, 0)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		g = bN
		h = cO
		i = cP
		j = cQ
		k = cR
		l = cS
		n = cT
		o = cU
		p = cV
		q = 21
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, du, dv, dw, dx, dy, h, dz, dA, dB, dC, dD, dE, dF, dG, dH int32
	var dI, d, c, o, g, bZ, S, b0, ao, b1, b2, dJ, dK, dL, dM, dN int32
	var dO, dP, i, dQ, dR, T, b3, b4, ap, e, j, p, dS, dT, U, dU int32
	var b5, dV, dW, y, dX, b6, V, aq, b7, a3, ar, dY, dZ, b8, d0, I int32
	var d1, J, d2, d3, b9, as, ca, a4, z, at, d4, d5, d6, d7, a5, d8 int32
	var cb, cc, cd, d9, au, k, a6, ea, a7, eb, ec, ed, ee, ef, a8, eg int32
	var eh, ei, a9, ce, ba, ej, ek, el, em, en, eo, ep, av, eq, er, W int32
	var aw, bb, es, cf, cg, et, eu, X, ev, ax, ew, bc, bd, ex, ch, ey int32
	var ez, A, eA, eB, eC, eD, eE, be, eF, bf, bg, bh, eG, eH, eI, eJ int32
	var eK, eL, bi, eM, eN, eO, ci, eP, l, eQ, bj, eR, bk, ay, eS, eT int32
	var eU, eV, eW, eX, cj, eY, eZ, az, K, e0, e1, e2, e3, e4, e5, e6 int32
	var bl, e7, e8, ck, cl, e9, cm, cn, fa, fb, fc, fd, fe, co, ff, fg int32
	var bm, cp, fh, fi, fj, fk, fl, fm, fn, cq, fo, fp, aA, fq, bn, bo int32
	var fr, cr, fs, ft, fu, fv, fw, fx, fy, fz, cs, fA, fB, fC, fD, fE int32
	var fF, bp, fG, Y, fH, fI, fJ, fK, fL, B, fM, fN, fO, fP, fQ, fR int32
	var fS, bq, Z, br, ct, cu, aB, aC, fT, fU, fV, fW, fX, fY, fZ, aD int32
	var f0, f1, cv, aE, aF, f2, f3, aG, f4, cw, cx, f5, f6, aa, f7, cy int32
	var aH, f8, cz, f9, cA, ga, L, gb, cB, gc, cC, bs, bt, gd, ge, gf int32
	var bu, gg, bv, bw, bx, by, bz, gh, gi, gj, gk, gl, gm, C, gn, gp int32
	var gq, cD, cE, gr, cF, gs, cG, cH, gt, gu, gv, gw, gx, gy, cI, gz int32
	var gA, gB, cJ, gC, aI, gD, gE, cK, cL, aJ, bA, gF, aK, cM, cN, cO int32
	var cP, N, D, E, F, O, gG, cQ, gH, bB, cR, cS, cT, cU, gI, cV int32
	var cW, aL, cX, aM, cY, cZ, aN, gJ, gK, P, c0, ab, c1, gL, bC, c2 int32
	var c3, ac, c4, gM, ad, ae, gN, c5, bD, bE, bF, gO, gP, gQ, bG, gR int32
	var bH, gS, c6, c7, c8, gT, c9, bI, bJ, bK, bL, bM, gU, gV, aO, gW int32
	var gX, gY, af, Q, bN, ag, ah, ai, gZ, g0, aj, ak, g1, bO, g2, g3 int32
	var g4, g5, g6, G, g7, g8, g9, ha, hb, hc, hd, aP, aQ, al, aR, bP int32
	var aS, da, he, hf, hg, hh, hi, hj, hk, am, hl, hm, aT, hn, db, bQ int32
	var ho, dc, hp, hq, R, hr, hs, aU, ht, aV, an, hu, hv, dd, hw, aW int32
	var hx, hy, hz, bR, hA, bS, de, hB, hC, hD, df, hE, aX, aY, aZ, a0 int32
	var hF, hG, hH, hI, hJ, hK, H, hL, hM, hN, bT, hO, a1, hP, hQ, hR int32
	var hS, hT, hU, hV, hW, bU, hX, hY, hZ, h0, h1, h2, h3, h4, dg, h5 int32
	var h6, h7, h8, h9, ia, ib, dh, ic, id, ie, ig, ih, ii, ij, di, dj int32
	var dk, dl, dm, bV, dn, ik, do, il, im, in, io, ip, dp, iq, ir, bW int32
	var dq, is, it, iu, iv, iw, ix, iy, dr, iz, iA, a2, iB, bX, bY, iC int32
	var ds, iD, iE, iF, iG, iH, iI, iJ, iK, dt, iL, iM, iN, iO, iP, q int32
	var r, s, t, u, v, w, x, iQ, iR, iS, iT, iU, iV, n, iW, iX int32
	var iY int32
	f = 0
	du = m.G1
	if du == 2 {
		goto t
	}
	d = l0
	c = l1
	o = l2
	g = l3
	bZ = f
	S = f
	b0 = f
	ao = f
	b1 = f
	b2 = f
u:
	dJ = m.G1
	if dJ == 2 {
		goto v
	}
	i = f
w:
	dQ = m.G1
	if dQ == 0 {
		goto x
	}
	ap = bZ
	e = b0
	j = b1
	p = b2
y:
	dS = m.G1
	if dS == 0 {
		goto z
	}
	U = ap
A:
	dU = m.G1
	b5 = 0
	if base.B2i32(dU == b5)|base.B2i32(i == b5) != 0 {
		goto B
	}
	y = ao
C:
	dX = m.G1
	if dX == 0 {
		goto D
	}
	a3 = U
	ar = S
E:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(i == 1) != 0 {
		goto F
	}
	I = ar
G:
	d1 = m.G1
	if d1 == 0 {
		goto H
	}
	a4 = a3
	z = I
	at = y
I:
	d4 = m.G1
	if d4 == 0 {
		goto J
	}
	au = a4
	k = z
	a6 = at
K:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(i == 2) != 0 {
		goto L
	}
	l = a6
M:
	eQ = m.G1
	if eQ == 0 {
		goto N
	}
	bj = au
O:
	eR = m.G1
	if eR == 0 {
		goto P
	}
	ay = bj
Q:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(i == 3) != 0 {
		goto R
	}
	aI = ay
S:
	gD = m.G1
	if gD == 0 {
		goto T
	}
	cL = e
U:
	aJ = aI
	bA = cL
V:
	gF = m.G1
	if gF == 0 {
		goto W
	}
	cO = c
	cP = bA
X:
	N = cO
	D = aJ
	E = k
	F = cP
	O = l
b:
	gG = m.G1
	if gG == 0 {
		goto Y
	}
	bB = N
	cR = D
	cS = E
	cT = F
	cU = O
Z:
	gI = m.G1
	if gI == 0 {
		goto aa
	}
	cV = d
	cW = cR
ab:
	aL = cV
	cX = bB
	aM = cW
	cY = cS
	cZ = cT
	aN = cU
ac:
	gJ = m.G1
	if gJ == 0 {
		goto ad
	}
	bD = cX
	bE = cY
	bF = cZ
ae:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(i == 4) != 0 {
		goto af
	}
	bG = bD
ag:
	gR = m.G1
	if gR == 0 {
		goto ah
	}
	c9 = aL
	bI = bG
	bJ = aM
	bK = bE
	bL = bF
	bM = aN
ai:
	gU = m.G1
	if gU == 0 {
		goto aj
	}
	aO = c9
ak:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(i == 5) != 0 {
		goto al
	}
am:
	gY = m.G1
	if gY == 0 {
		goto an
	}
	af = aO
	Q = bI
	bN = bJ
	ag = bK
	ah = bL
	ai = bM
k:
	gZ = m.G1
	if gZ == 0 {
		goto ao
	}
	aj = g
	ak = bN
ap:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(i == 6) != 0 {
		goto aq
	}
	a1 = af
ar:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(i == 7) != 0 {
		goto as
	}
at:
	ij = m.G1
	if ij == 0 {
		goto au
	}
	di = a1
	dj = Q
	dk = aj
	dl = ak
	dm = ag
	bV = ah
	dn = ai
av:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(i == 8) != 0 {
		goto aw
	}
ax:
	iP = m.G1
	if iP == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 40
	dy = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(h)))
	dA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dE = *(*int32)(unsafe.Add(a, uint32(h)+24))
	dF = *(*int32)(unsafe.Add(a, uint32(h)+28))
	dG = *(*int32)(unsafe.Add(a, uint32(h)+32))
	dH = *(*int32)(unsafe.Add(a, uint32(h)+36))
	dI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = dz
	c = dI
	o = dA
	g = dB
	bZ = dC
	S = dD
	b0 = dE
	ao = dF
	b1 = dG
	b2 = dH
	goto u
a:
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = x
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 4
	iV = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(n))) = q
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = p
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 40
	m.StepsLeft = b
	return 0
v:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	i = dP
	goto w
x:
	dR = m.G0
	T = dR - 16
	m.G0 = T
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = b3
	b4 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = b4
	ap = base.B2i32(d == b3)
	e = T
	j = T
	p = b4
	goto y
z:
	if ap != 0 {
		c9 = d
		bI = c
		bJ = ap
		bK = S
		bL = e
		bM = ao
		goto ai
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dT
	U = e + 8
	goto A
B:
	m.StepsLeft = b - 1
	dV = Fn6310(m, U)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		q = d
		r = c
		s = g
		t = U
		u = S
		v = e
		w = ao
		x = 0
		goto a
	}
	y = dV
	goto C
D:
	if y != 0 {
		bB = c
		cR = U
		cS = S
		cT = e
		cU = y
		goto Z
	}
	if o == 0 {
		goto l
	}
	if o&3 != 0 {
		goto l
	}
	V = o + 4
c:
	aq = *(*int32)(unsafe.Add(a, uint32(V)))
	b7 = base.B2i32(aq == 0)
	if aq == 0 {
		af = d
		Q = c
		bN = b7
		ag = aq
		ah = e
		ai = y
		goto k
	}
	a3 = b7
	ar = aq
	goto E
l:
	switch o {
	case 0:
		V = 18652948
		goto c
	default:
	case 2:
		goto az
	case 6:
		goto aA
	}
	if o&1 != 0 {
		goto aB
	}
	b6 = 18654428
aC:
	V = b6
	goto c
aA:
	V = 18652944
	goto c
az:
	V = 18652940
	goto c
aB:
	b6 = 18652876
	goto aC
F:
	m.StepsLeft = b - 1
	dZ = Fn6971(m, ar, 2961, 0)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	d0 = m.G1
	if d0 == b8 {
		q = d
		r = c
		s = g
		t = a3
		u = ar
		v = e
		w = y
		x = b8
		goto a
	}
	I = dZ
	goto G
H:
	if I == 0 {
		as = y
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if J == 0 {
		as = J
		goto f
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if d2&15 == 7 {
		as = J
		goto f
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	b9 = d3 & 16
	if b9 != 0 {
		af = d
		Q = c
		bN = b9
		ag = I
		ah = e
		ai = J
		goto k
	}
	as = J
f:
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	a4 = base.B2i32(ca&255 != 14)
	z = ca
	at = as
	goto I
J:
	if a4 == 0 {
		goto aD
	}
	if z == 0 {
		goto g
	}
	if z&3 != 0 {
		goto g
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if d5&31 != 20 {
		goto g
	}
	N = c
	D = c
	E = z
	F = e
	O = at
	goto b
aD:
	N = c
	D = c
	E = z
	F = e
	O = at
	goto b
g:
	d6 = *(*int32)(unsafe.Add(a, uint32(p)))
	d7 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if uint32(a5+28) < uint32(d6+d7<<2) {
		goto aE
	}
	cd = 0
aF:
	d9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	au = d9
	k = cd
	a6 = a5
	goto K
aE:
	d8 = *(*int32)(unsafe.Add(a, uint32(a5+32)))
	cb = d8 + 4
	if cb == c {
		goto aG
	}
	cc = 0
aH:
	cd = cc
	goto aF
aG:
	cc = cb
	goto aH
L:
	a7 = 0
	eb = m.G1
	if eb == 2 {
		goto aI
	}
	a9 = au
	ce = a7
	ba = a7
aJ:
	ej = m.G1
	if ej == 2 {
		goto aK
	}
	av = a7
aL:
	eq = m.G1
	if eq == 0 {
		goto aM
	}
	aw = a9
	bb = ce
aN:
	es = m.G1
	cf = 0
	if base.B2i32(es == cf)|base.B2i32(av == cf) != 0 {
		goto aO
	}
	X = aw
aP:
	ev = m.G1
	if ev != 0 {
		goto aQ
	}
	ax = base.B2i32(X&1 == 0)
aR:
	ew = m.G1
	if ew == 0 {
		goto aS
	}
	bd = X
aT:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(av == 1) != 0 {
		goto aU
	}
aV:
	ez = m.G1
	if ez == 0 {
		goto aW
	}
	A = bd
aX:
	eA = m.G1
	if eA == 0 {
		goto aY
	}
aZ:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(av == 2) != 0 {
		goto a0
	}
a1:
	eE = m.G1
	if eE == 0 {
		goto a2
	}
	be = A
m:
	eF = m.G1
	if eF == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eP = m.G1
	if eP == 1 {
		q = d
		r = c
		s = g
		t = au
		u = k
		v = e
		w = a6
		x = 2
		goto a
	}
	l = ci
	goto M
aI:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 12
	ef = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(a8)))
	eh = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	a9 = eg
	ce = ei
	ba = eh
	goto aJ
h:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = bh
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bf
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = bg
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 12
	ci = 0
	goto n
aK:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	av = ep
	goto aL
aM:
	er = m.G0
	W = er - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 0
	aw = W + 8 | 1
	bb = W
	goto aN
aO:
	cg = 1
	m.StepsLeft = b - 1
	et = Fn5867(m, 18620560, aw, cg)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == cg {
		bf = aw
		bg = ba
		bh = 0
		goto h
	}
	X = et
	goto aP
aQ:
	ax = ba
	goto aR
aS:
	if ax != 0 {
		A = X
		goto aX
	}
	bc = *(*int32)(unsafe.Add(a, uint32(X&-2)))
	if bc&255 == 14 {
		be = bc
		goto m
	}
	bd = bc
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn2365(m, 16833444, 0)
	a = m.M
	b = m.StepsLeft
	ch = 1
	ey = m.G1
	if ey == ch {
		bf = bd
		bg = ax
		bh = ch
		goto h
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	if A == 0 {
		goto o
	}
	if A&2 != 0 {
		goto o
	}
	eB = *(*int32)(unsafe.Add(a, uint32(A)))
	if eB&31 == 20 {
		be = A
		goto m
	}
o:
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn2365(m, 16833444, 0)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		bf = A
		bg = ax
		bh = 2
		goto h
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	m.G0 = bb + 16
	ci = be
	goto n
N:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l
	if k != 0 {
		goto a4
	}
	if d < 2 {
		N = c
		D = j + 8
		E = k
		F = e
		O = l
		goto b
	}
	bj = base.B2i32(255 < uint32(d))
	goto O
a4:
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	N = c
	D = c
	E = k
	F = e
	O = l
	goto b
P:
	if bj != 0 {
		ay = j + 4
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	bk = e - (d<<2+15)&-16
	m.G0 = bk
	*(*int32)(unsafe.Add(a, uint32(bk))) = l
	aJ = bk
	bA = d - 1
	goto V
R:
	eT = m.G1
	if eT == 2 {
		goto a5
	}
	az = ay
	K = d
a6:
	e0 = m.G1
	if e0 == 2 {
		goto a7
	}
	bl = f
a8:
	e7 = m.G1
	e8 = m.G1
	if e8 != 0 {
		goto a9
	}
	ck = base.B2i32(uint32(K) < 1073741824)
ba:
	if ck != 0 {
		goto bb
	}
	cl = 1
bc:
	if cl != 0 {
		goto bd
	}
be:
	fF = m.G1
	if fF != 0 {
		goto bf
	}
	bp = K << 2
bg:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(bl == 1) != 0 {
		goto bh
	}
	cF = az
bi:
	gs = m.G1
	if gs == 0 {
		cJ = cF
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gC = m.G1
	if gC == 1 {
		q = d
		r = c
		s = g
		t = ay
		u = k
		v = e
		w = l
		x = 3
		goto a
	}
	aI = cJ
	goto S
a5:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 8
	eX = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = *(*int32)(unsafe.Add(a, uint32(cj)))
	eZ = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	az = eY
	K = eZ
	goto a6
q:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = cH
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 4
	gy = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = az
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = cG
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 8
	cJ = 0
	goto p
a7:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	bl = e6
	goto a8
a9:
	ck = 0
	goto ba
bb:
	cl = e7
	goto bc
bd:
	e9 = m.G1
	cm = 0
	if base.B2i32(e9 == cm)|base.B2i32(bl == cm) != 0 {
		goto bj
	}
bk:
	fE = m.G1
	if fE == 0 {
		goto bl
	}
	goto be
bj:
	cn = 0
	fa = m.G1
	if fa == 2 {
		goto bm
	}
	bm = K
	cp = cn
bn:
	fh = m.G1
	if fh == 2 {
		goto bo
	}
	cq = cn
bp:
	fo = m.G1
	if fo == 0 {
		goto bq
	}
	bn = bm
	bo = cp
br:
	fr = m.G1
	cr = 0
	if base.B2i32(fr == cr)|base.B2i32(cq == cr) != 0 {
		goto bs
	}
bt:
	ft = m.G1
	if ft == 0 {
		goto bu
	}
bv:
	fD = m.G1
	if fD == 1 {
		cG = K
		cH = 0
		goto q
	}
	goto bk
bm:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 8
	fe = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(co)))
	fg = *(*int32)(unsafe.Add(a, uint32(co)+4))
	bm = ff
	cp = fg
	goto bn
bw:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = 0
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = bn
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = bo
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 8
	goto bv
bo:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	cq = fn
	goto bp
bq:
	fp = m.G0
	aA = fp - 16
	m.G0 = aA
	*(*int32)(unsafe.Add(a, uint32(aA))) = bm
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = 4
	fq = *(*int32)(unsafe.Add(a, _consts[1]))
	bn = fq
	bo = aA
	goto br
bs:
	m.StepsLeft = b - 1
	Fn2345(m, bn, 16929902, bo)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		goto bw
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	bp = K
	goto bg
bh:
	Y = 0
	fH = m.G1
	if fH == 2 {
		goto bx
	}
	bq = az
	Z = bp
	br = 1
	ct = Y
	cu = Y
	aB = Y
	aC = Y
by:
	fT = m.G1
	if fT == 2 {
		goto bz
	}
	aD = Y
bA:
	f0 = m.G1
	if f0 == 0 {
		goto bB
	}
	aE = ct
	aF = cu
bC:
	f2 = m.G1
	if f2 == 0 {
		goto bD
	}
	aG = bq
bE:
	f4 = m.G1
	cw = 0
	if base.B2i32(f4 == cw)|base.B2i32(aD == cw) != 0 {
		goto bF
	}
bG:
	f6 = m.G1
	if f6 == 0 {
		goto bH
	}
	aa = aG
bI:
	f7 = m.G1
	if f7 == 0 {
		goto bJ
	}
	aH = aE
bK:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(aD == 1) != 0 {
		goto bL
	}
	L = aH
bM:
	gb = m.G1
	if gb == 0 {
		goto bN
	}
	bs = aB
	bt = aC
bO:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(aD == 2) != 0 {
		goto bP
	}
	bu = aa
bQ:
	gg = m.G1
	if gg == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cE = 1
	gr = m.G1
	if gr == cE {
		cG = bp
		cH = cE
		goto q
	}
	cF = cD
	goto bi
bx:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 28
	fL = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(B)))
	fN = *(*int32)(unsafe.Add(a, uint32(B)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fP = *(*int32)(unsafe.Add(a, uint32(B)+16))
	fQ = *(*int32)(unsafe.Add(a, uint32(B)+20))
	fR = *(*int32)(unsafe.Add(a, uint32(B)+24))
	fS = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bq = fM
	Z = fS
	br = fN
	ct = fO
	cu = fP
	aB = fQ
	aC = fR
	goto by
i:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = bz
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 4
	gm = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(C))) = bv
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = bx
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = by
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 28
	cD = 0
	goto r
bz:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 4
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	aD = fZ
	goto bA
bB:
	f1 = m.G0
	cv = f1 - 16
	m.G0 = cv
	aE = base.B2i32(0 <= Z)
	aF = cv
	goto bC
bD:
	if aE != 0 {
		aa = bq
		goto bI
	}
	f3 = *(*int32)(unsafe.Add(a, _consts[1]))
	aG = f3
	goto bE
bF:
	cx = 0
	m.StepsLeft = b - 1
	Fn2345(m, aG, 16936162, cx)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		bv = aG
		bw = aE
		bx = aB
		by = aC
		bz = cx
		goto i
	}
	goto bG
bH:
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	cy = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = cy
	aH = cy
	goto bK
bL:
	cz = 0
	m.StepsLeft = b - 1
	f9 = Fn2811(m, aH, cz, 32794, 1610612736, cz, 16)
	a = m.M
	b = m.StepsLeft
	cA = 1
	ga = m.G1
	if ga == cA {
		bv = aa
		bw = aH
		bx = aB
		by = aC
		bz = cA
		goto i
	}
	L = f9
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn2821(m)
	a = m.M
	b = m.StepsLeft
	cB = L + 12
	gc = 0
	*(*uint8)(unsafe.Add(a, uint32(cB))) = uint8(gc)
	cC = L + 4
	*(*int64)(unsafe.Add(a, uint32(cC))) = 0
	*(*int32)(unsafe.Add(a, uint32(aa))) = L
	bs = cB
	bt = cC
	goto bO
bP:
	m.StepsLeft = b - 1
	ge = Fn2944(m, Z)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		bv = aa
		bw = L
		bx = bs
		by = bt
		bz = 2
		goto i
	}
	bu = ge
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(L+8))) = Z
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(br)
	m.G0 = aF + 16
	cD = bu
	goto r
T:
	gE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(aI))) = gE
	cK = d - 1
	if 1073741825 <= d {
		di = d
		dj = c
		dk = g
		dl = aI
		dm = k
		bV = cK
		dn = l
		goto av
	}
	cL = cK
	goto U
W:
	aK = bA << 2
	if aK == 0 {
		N = c
		D = aJ
		E = k
		F = aK
		O = l
		goto b
	}
	cM = 4
	cN = c + cM
	base.MemoryCopy(m, aJ+cM, cN, aK)
	cO = cN
	cP = aK
	goto X
Y:
	cQ = p + 85
	gH = 0
	*(*uint8)(unsafe.Add(a, uint32(cQ))) = uint8(gH)
	aL = d
	cX = cQ
	aM = D
	cY = E
	cZ = F
	aN = 2961
	goto ac
aa:
	cV = d - 1
	cW = bB + 4
	goto ab
ad:
	gK = *(*int32)(unsafe.Add(a, uint32(p+8)))
	P = *(*int32)(unsafe.Add(a, uint32(gK+16)))
	c0 = *(*int32)(unsafe.Add(a, uint32(P)))
	ab = c0 & 2147418113
	if ab == 858980353 {
		ad = ab
		ae = f
		goto d
	}
	if ab == 1145307137 {
		ad = ab
		ae = f
		goto d
	}
	if c0&2 == 0 {
		goto bS
	}
	c3 = P
	ac = ab
bT:
	if ac == 858980353 {
		ad = ac
		ae = f
		goto d
	}
	c4 = base.B2i32(ac == 1145307137)
	if ac == 1145307137 {
		ad = c4
		ae = f
		goto d
	}
	gM = *(*int32)(unsafe.Add(a, uint32(c3-4)))
	ad = c4
	ae = gM
d:
	*(*int32)(unsafe.Add(a, uint32(p+80))) = ae
	gN = *(*int32)(unsafe.Add(a, uint32(P)))
	c5 = gN | 2048
	*(*int32)(unsafe.Add(a, uint32(P))) = c5
	bD = c5
	bE = P
	bF = ad
	goto ae
bS:
	c1 = P
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = *(*int32)(unsafe.Add(a, uint32(c1-4)))
	bC = gL & -4
	c2 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if c2&2 == 0 {
		c1 = bC
		goto bU
	}
	c3 = bC
	ac = c2 & 2147418113
	goto bT
af:
	m.StepsLeft = b - 1
	gP = Fn7121(m, p, o, aN, aL, aM, g, 10)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		q = aL
		r = bD
		s = g
		t = aM
		u = bE
		v = bF
		w = aN
		x = 4
		goto a
	}
	bG = gP
	goto ag
ah:
	bH = j + 4
	gS = *(*int32)(unsafe.Add(a, uint32(bH)))
	if gS == 0 {
		goto s
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(bH)))
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(bH))) = c7
	if c6 == c7 {
		goto s
	}
	c8 = c6 + 4
	gT = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int64)(unsafe.Add(a, uint32(c8))) = 0
	m.StepsLeft = b - 1
	Fn2967(m, gT)
	a = m.M
	b = m.StepsLeft
s:
	m.G0 = j + 16
	m.StepsLeft = b
	return bG
aj:
	gV = *(*int32)(unsafe.Add(a, _consts[1]))
	aO = gV
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2345(m, aO, 16832197, 0)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		q = aO
		r = bI
		s = g
		t = bJ
		u = bK
		v = bL
		w = bM
		x = 5
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	g0 = *(*int32)(unsafe.Add(a, _consts[111]))
	aj = base.B2i32(g != 3) & base.B2i32(g != 0)
	ak = g0
	goto ap
aq:
	bO = 0
	g2 = m.G1
	if g2 == 2 {
		goto bV
	}
	aP = ak
	aQ = o
	al = af
	aR = Q
	bP = aj
	aS = bO
	da = bO
bW:
	he = m.G1
	if he == 2 {
		goto bX
	}
	am = bO
bY:
	hl = m.G1
	if hl == 0 {
		goto bZ
	}
	aT = da
b0:
	hn = m.G1
	if aS != 0 {
		goto b1
	}
	db = 1
b2:
	bQ = 0
	ho = m.G1
	if base.B2i32(ho == bQ)|base.B2i32(am == bQ) != 0 {
		goto b3
	}
	dc = bQ
b4:
	if dc != 0 {
		goto b5
	}
	R = aS
b6:
	hr = m.G1
	if hr == 0 {
		goto b7
	}
	aU = aP
b8:
	ht = m.G1
	if ht == 0 {
		goto b9
	}
	aV = aU
	an = al
ca:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(am == 1) != 0 {
		goto cb
	}
	aW = aV
cc:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(am == 2) != 0 {
		goto cd
	}
	bR = aW
ce:
	hA = m.G1
	if hA == 0 {
		goto cf
	}
	bS = bR
	de = an
cg:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(am == 3) != 0 {
		goto ch
	}
	df = bS
ci:
	hE = m.G1
	if hE == 0 {
		goto cj
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hO = m.G1
	if hO == 1 {
		q = af
		r = Q
		s = aj
		t = ak
		u = ag
		v = ah
		w = ai
		x = 6
		goto a
	}
	a1 = bT
	goto ar
bV:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 28
	g6 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(g6)))
	g7 = *(*int32)(unsafe.Add(a, uint32(G)))
	g8 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	g9 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	ha = *(*int32)(unsafe.Add(a, uint32(G)+20))
	hb = *(*int32)(unsafe.Add(a, uint32(G)+24))
	hc = *(*int32)(unsafe.Add(a, uint32(G)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aP = g7
	aQ = hd
	al = g8
	aR = g9
	bP = ha
	aS = hc
	da = hb
	goto bW
e:
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = a0
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 4
	hK = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aX
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = bP
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = aT
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 28
	bT = 0
	goto j
bX:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 4
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	am = hk
	goto bY
bZ:
	hm = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = hm
	goto b0
b1:
	db = hn
	goto b2
b3:
	dc = db
	goto b4
b5:
	m.StepsLeft = b - 1
	hp = Fn5890(m, 16810332, 36)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		aX = aP
		aY = al
		aZ = aS
		a0 = 0
		goto e
	}
	R = hp
	goto b6
b7:
	hs = *(*int32)(unsafe.Add(a, _consts[111]))
	aU = base.B2i32(hs != aP)
	goto b8
b9:
	if aU != 0 {
		bS = aU
		de = al
		goto cg
	}
	aV = al - 1
	an = aR + 4
	goto ca
cb:
	m.StepsLeft = b - 1
	hv = Fn1419(m, aV, an)
	a = m.M
	b = m.StepsLeft
	dd = 1
	hw = m.G1
	if hw == dd {
		aX = aV
		aY = an
		aZ = R
		a0 = dd
		goto e
	}
	aW = hv
	goto cc
cd:
	m.StepsLeft = b - 1
	hy = Fn2387(m, R, aQ, aT, aW, bP)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		aX = aW
		aY = an
		aZ = R
		a0 = 2
		goto e
	}
	bR = hy
	goto ce
cf:
	bT = bR
	goto j
ch:
	m.StepsLeft = b - 1
	hC = Fn2384(m, R, aQ, aT)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		aX = bS
		aY = de
		aZ = R
		a0 = 3
		goto e
	}
	df = hC
	goto ci
cj:
	bT = df
	goto j
as:
	hQ = m.G1
	if hQ == 2 {
		goto ck
	}
	bU = a1
cl:
	hX = m.G1
	hY = m.G1
	if hY == 2 {
		goto cm
	}
	dg = 0
cn:
	if base.B2i32(hX == 0)|base.B2i32(dg == 0) != 0 {
		goto co
	}
cp:
	h6 = m.G1
	if h6 == 0 {
		goto cq
	}
cr:
	ii = m.G1
	if ii == 1 {
		q = a1
		r = Q
		s = aj
		t = ak
		u = ag
		v = ah
		w = ai
		x = 7
		goto a
	}
	goto at
ck:
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT - 4
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	bU = hW
	goto cl
cs:
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = 0
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	dh = 4
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + dh
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(id))) = bU
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + dh
	goto cr
cm:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 4
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	dg = h4
	goto cn
co:
	m.StepsLeft = b - 1
	Fn2486(m, bU, 6, 10)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		goto cs
	}
	goto cp
cq:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	do = 0
	il = m.G1
	if il == 2 {
		goto ct
	}
	bW = 4
	dq = do
cu:
	is = m.G1
	if is == 2 {
		goto cv
	}
	dr = do
cw:
	iz = m.G1
	if iz == 0 {
		goto cx
	}
	bX = bW
	bY = dq
cy:
	iC = m.G1
	ds = 0
	if base.B2i32(iC == ds)|base.B2i32(dr == ds) != 0 {
		goto cz
	}
cA:
	iE = m.G1
	if iE == 0 {
		goto cB
	}
cC:
	iO = m.G1
	if iO == 1 {
		q = di
		r = dj
		s = dk
		t = dl
		u = dm
		v = bV
		w = dn
		x = 8
		goto a
	}
	goto ax
ct:
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io - 8
	ip = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(ip)))
	iq = *(*int32)(unsafe.Add(a, uint32(dp)))
	ir = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	bW = iq
	dq = ir
	goto cu
cD:
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = 0
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 4
	iK = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = bX
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = bY
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 8
	goto cC
cv:
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv - 4
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	dr = iy
	goto cw
cx:
	iA = m.G0
	a2 = iA - 16
	m.G0 = a2
	*(*int32)(unsafe.Add(a, uint32(a2))) = bW
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = bV
	iB = *(*int32)(unsafe.Add(a, _consts[1]))
	bX = iB
	bY = a2
	goto cy
cz:
	m.StepsLeft = b - 1
	Fn2345(m, bX, 16929902, bY)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		goto cD
	}
	goto cA
cB:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7287(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, cs, ct, cu, cv, cw, d, cx, cy, cz, cA, cB, cC, cD, cE, cF int32
	var cG, cH, cI, cJ, cK, cL, cM, cN, w, h, i, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, Q, bk, cO, cP, cQ, cR, cS, cT, cU int32
	var C, cV, bl, R, bm, S, bn, T, cW, cX, bo, bp, bq, br, bs, bt int32
	var bu, l, cY, U, V, cZ, c0, W, c1, X, bv, bw, bx, by, bz, g int32
	var Y, D, j, f, x, E, n, Z, aa, k, bA, o, q, ab, c2, bB int32
	var ac, ad, ae, F, bC, bD, c3, bE, c4, G, H, y, z, r, c5, bF int32
	var c6, c7, I, bG, c8, c9, da, af, ag, ah, bH, bI, bJ, bK, s, bL int32
	var bM, ai, bN, aj, ak, bO, bP, bQ, bR, db, bS, bT, dc, dd, al, bU int32
	var bV, de, t, A, bW, bX, bY, bZ, am, an, ao, b0, ap, aq, J, p int32
	var b1, K, ar, u, df, dg, dh, di, as, b2, b3, v, b4, b5, at, b6 int32
	var b7, au, b8, b9, av, ca, cb, aw, ax, ay, az, aA, dj, cc, dk, dl int32
	var dm, dn, do, cd, dp, dq, aB, ce, dr, ds, dt, du, dv, dw, dx, cf int32
	var dy, dz, L, dA, aC, aD, dB, cg, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var ch, dK, dL, dM, ci, dN, dO, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, dP, cj, dQ, dR, dS, dT, dU, dV, dW, ck, dX, dY int32
	var dZ, d0, d1, d2, d3, cl, d4, d5, cm, cn, aR, d6, co, cp, d7, d8 int32
	var d9, ea, eb, ec, ed, cq, ee, ef, eg, eh, ei, ej, ek, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, el, em, en, eo, ep int32
	var eq, e, er, es, et int32
	var a6, B, cr, N, eu, O, a7, P int64
	c = 0
	cs = m.G1
	if cs == 2 {
		goto f
	}
	w = l0
	h = l1
	i = l2
	a8 = c
	a9 = c
	ba = c
	bb = c
	bc = c
	bd = c
	be = c
	bf = c
	bg = c
	bh = c
	bi = c
	bj = c
	Q = c
	bk = c
g:
	cO = m.G1
	if cO == 2 {
		goto h
	}
	C = c
i:
	cV = m.G1
	if cV == 0 {
		goto j
	}
	g = a8
	Y = c
	D = a9
	j = ba
	f = bb
	x = bc
	E = bd
	n = be
	Z = bf
	aa = bg
	k = bh
	bA = c
	o = bi
	q = bj
	ab = bk
k:
	c2 = m.G1
	if c2 == 0 {
		goto l
	}
	G = D
	H = x
	y = E
	z = aa
	r = Q
m:
	c5 = m.G1
	bF = 0
	if base.B2i32(c5 == bF)|base.B2i32(C == bF) != 0 {
		goto n
	}
o:
	c7 = m.G1
	if c7 == 0 {
		goto p
	}
	aw = G
	ax = H
	ay = y
	az = z
	aA = r
q:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(C == 1) != 0 {
		goto r
	}
s:
	dO = m.G1
	if dO == 0 {
		goto t
	}
	aE = h
	aF = g
	aG = aw
	aH = j
	aI = f
	aJ = ax
	aK = ay
	aL = n
	aM = az
	aN = k
	aO = o
	aP = q
	aQ = aA
b:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(C == 2) != 0 {
		goto u
	}
v:
	ek = m.G1
	if ek == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 68
	cw = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cE = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cF = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cG = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cH = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cI = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+56))
	cL = *(*int32)(unsafe.Add(a, uint32(d)+60))
	cM = *(*int32)(unsafe.Add(a, uint32(d)+64))
	cN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = cx
	h = cN
	i = cy
	a8 = cz
	a9 = cA
	ba = cB
	bb = cC
	bc = cD
	bd = cE
	be = cF
	bf = cG
	bg = cH
	bh = cI
	bi = cJ
	bj = cK
	Q = cL
	bk = cM
	goto g
a:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = a5
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aV
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aW
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aX
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aY
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aZ
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = a0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = a1
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = a2
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = a3
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = a4
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = ab
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 68
	m.StepsLeft = b
	return 0
h:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	C = cU
	goto i
j:
	bl = m.G0
	R = 4
	bm = *(*int32)(unsafe.Add(a, uint32(h+R)))
	S = 16
	bn = *(*int32)(unsafe.Add(a, uint32(i+S)))
	T = bm - bn<<2
	cW = *(*int32)(unsafe.Add(a, uint32(i)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	bo = *(*int32)(unsafe.Add(a, uint32(cX+R)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(i+R)))
	br = 8
	bs = *(*int32)(unsafe.Add(a, uint32(bq+br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+br)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+S)))
	a6 = *(*int64)(unsafe.Add(a, uint32(bu+S)))
	l = base.I32_wrap_i64(a6)
	if l&1 == 0 {
		goto x
	}
	X = 2
	bv = base.I32_wrap_i64(int64(uint64(a6)>>32)) & 255 << (uint(X) % 32)
	bw = int32(uint32(l) >> 24)
	bx = bw
	by = bv + (bw<<(uint(X)%32) + T + base.I32_wrap_i64(int64(uint64(a6)>>56))<<(uint(X)%32)) + int32(uint32(l)>>8)&4
	bz = bv
y:
	g = bp
	Y = T
	D = base.B2i32(1073741824 <= uint32(bp))
	j = bx
	f = bu
	x = bl
	E = bt
	n = bn
	Z = by
	aa = bz
	k = bs
	bA = bo
	o = bm
	q = bq
	ab = bl
	goto k
x:
	cY = *(*int32)(unsafe.Add(a, uint32(l+32)))
	U = 0
	V = l + 24
	if V == U {
		W = U
		goto c
	}
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if cZ&48 == 0 {
		W = U
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(V)))
	W = c0
c:
	c1 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	bx = c1
	by = cY<<2 + T - W<<2
	bz = V
	goto y
l:
	if D != 0 {
		aw = D
		ax = x
		ay = E
		az = aa
		aA = Q
		goto q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(E+8)))
	ac = g + j
	ad = n - ac
	ae = g << 2
	F = x - (ae+15)&-16
	m.G0 = F
	if g == 0 {
		goto d
	}
	if ae == 0 {
		goto d
	}
	bC = 2
	base.MemoryCopy(m, F, Y+j<<(uint(bC)%32)+ad<<(uint(bC)%32), ae)
d:
	bD = 28
	c3 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bE = 2
	c4 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if uint32(h-bD) <= uint32(c3<<(uint(bE)%32)+Y+c4<<(uint(bE)%32)+bD) {
		aE = h
		aF = g
		aG = F
		aH = j
		aI = f
		aJ = x
		aK = ad
		aL = n
		aM = bB
		aN = k
		aO = o
		aP = q
		aQ = ac
		goto b
	}
	G = F
	H = bA + 8
	y = ad
	z = bB
	r = ac
	goto m
n:
	m.StepsLeft = b - 1
	Fn7286(m, w, z, k, G, g, H, Z)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		aS = h
		aT = g
		aU = G
		aV = j
		aW = f
		aX = H
		aY = y
		aZ = n
		a0 = z
		a1 = k
		a2 = o
		a3 = q
		a4 = r
		a5 = 0
		goto a
	}
	goto o
p:
	B = *(*int64)(unsafe.Add(a, uint32(f+16)))
	I = base.I32_wrap_i64(B)
	cr = B & 1
	if cr == 0 {
		goto z
	}
	bG = f + 17
A:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if c8&2 != 0 {
		goto B
	}
	al = 0
	bU = k
	a7 = B
C:
	bV = base.I32_wrap_i64(a7)
	if bV&1 == 0 {
		goto D
	}
	t = base.I32_wrap_i64(int64(uint64(a7)>>40)) & 255
E:
	A = 8
	bW = *(*int32)(unsafe.Add(a, uint32(q+A)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+A)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+A)))
	bZ = 16
	am = *(*int32)(unsafe.Add(a, uint32(bX+bZ)))
	an = 4
	ao = h + an
	b0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(i+bZ)))
	aq = 2
	J = b0 - ap<<(uint(aq)%32)
	*(*int32)(unsafe.Add(a, uint32(ao))) = J - an
	p = *(*int32)(unsafe.Add(a, uint32(w+A)))
	b1 = 28
	K = p - b1
	ar = *(*int32)(unsafe.Add(a, uint32(f+A)))
	u = J + ar<<(uint(aq)%32)
	df = *(*int32)(unsafe.Add(a, uint32(am+an)))
	if uint32(K) <= uint32(u+df<<(uint(aq)%32)+b1) {
		aE = K
		aF = am
		aG = ao
		aH = p
		aI = u
		aJ = al
		aK = J
		aL = t
		aM = z
		aN = bU
		aO = ap
		aP = bY
		aQ = r
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(i+8)))
	dh = *(*int32)(unsafe.Add(a, uint32(i+12)))
	di = *(*int32)(unsafe.Add(a, uint32(am)))
	as = ar - t
	if as <= 0 {
		goto e
	}
	b2 = as & 7
	if uint32(t-ar) <= 4294967288 {
		goto F
	}
	b6 = 0
G:
	b7 = 2
	au = b0 + (t<<2 + b6<<(uint(b7)%32) - ap<<(uint(b7)%32))
	b8 = b2
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = 2
	b9 = b8 - 1
	if b9 != 0 {
		au = au + 4
		b8 = b9
		goto H
	}
e:
	*(*int32)(unsafe.Add(a, uint32(u))) = bW
	av = 8
	ca = u + av
	*(*int32)(unsafe.Add(a, uint32(ca))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(u+4))) = dg
	*(*int64)(unsafe.Add(a, uint32(p-av))) = 0
	cb = 12
	*(*int32)(unsafe.Add(a, uint32(p-cb))) = ca
	*(*int32)(unsafe.Add(a, uint32(p-20))) = bY
	*(*int32)(unsafe.Add(a, uint32(p-24))) = u + cb
	*(*int32)(unsafe.Add(a, uint32(K))) = di + al<<2
	*(*int32)(unsafe.Add(a, uint32(p-16))) = dh
	*(*int32)(unsafe.Add(a, uint32(w+av))) = K
	m.G0 = ab
	m.StepsLeft = b
	return 10
z:
	bG = I
	goto A
B:
	if cr == 0 {
		goto I
	}
	af = int32(uint32(I) >> 24)
	ag = base.I32_wrap_i64(int64(uint64(B) >> 56))
J:
	ah = ag - y
	if 0 < ah {
		goto K
	}
	bQ = k
	O = B
L:
	bR = base.I32_wrap_i64(O)
	if bR&1 == 0 {
		goto M
	}
	bS = base.I32_wrap_i64(int64(uint64(O) >> 56))
N:
	bT = 2
	dc = *(*int32)(unsafe.Add(a, uint32(f)))
	dd = *(*int32)(unsafe.Add(a, uint32((bS^-1)<<(uint(bT)%32)+dc+y<<(uint(bT)%32))))
	al = dd
	bU = bQ
	a7 = O
	goto C
I:
	c9 = *(*int32)(unsafe.Add(a, uint32(I+8)))
	da = *(*int32)(unsafe.Add(a, uint32(I+12)))
	af = c9
	ag = da
	goto J
K:
	bH = ah & 7
	bI = 0
	if uint32(n-(ag+j+g)) <= 4294967288 {
		goto O
	}
	bN = bI
P:
	aj = 2
	ak = o + (bN<<(uint(aj)%32) + af<<(uint(aj)%32) - r<<(uint(aj)%32))
	bO = bH
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = 2
	bP = bO - 1
	if bP != 0 {
		ak = ak + 4
		bO = bP
		goto Q
	}
R:
	eu = *(*int64)(unsafe.Add(a, uint32(f+16)))
	bQ = bI
	O = eu
	goto L
O:
	bJ = 2
	bK = 0
	s = o + (af<<(uint(bJ)%32) - r<<(uint(bJ)%32))
	bL = bK
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 8589934594
	*(*int64)(unsafe.Add(a, uint32(s))) = N
	*(*int64)(unsafe.Add(a, uint32(s+24))) = N
	*(*int64)(unsafe.Add(a, uint32(s+16))) = N
	bM = 8
	*(*int64)(unsafe.Add(a, uint32(s+bM))) = N
	ai = bL - bM
	if bK-ah&2147483640 != ai {
		s = s + 32
		bL = ai
		goto S
	}
	if bH == 0 {
		goto R
	}
	bN = 0 - ai
	goto P
M:
	db = *(*int32)(unsafe.Add(a, uint32(bR+12)))
	bS = db
	goto N
D:
	de = *(*int32)(unsafe.Add(a, uint32(bV+4)))
	t = de
	goto E
F:
	b3 = 0
	v = J + t<<2
	b4 = b3
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = 8589934594
	*(*int64)(unsafe.Add(a, uint32(v))) = P
	*(*int64)(unsafe.Add(a, uint32(v+24))) = P
	*(*int64)(unsafe.Add(a, uint32(v+16))) = P
	b5 = 8
	*(*int64)(unsafe.Add(a, uint32(v+b5))) = P
	at = b4 - b5
	if at != b3-as&2147483640 {
		v = v + 32
		b4 = at
		goto T
	}
	if b2 == 0 {
		goto e
	}
	b6 = 0 - at
	goto G
r:
	cc = 0
	dk = m.G1
	if dk == 2 {
		goto U
	}
	aB = 4
	ce = cc
V:
	dr = m.G1
	if dr == 2 {
		goto W
	}
	cf = cc
X:
	dy = m.G1
	if dy == 0 {
		goto Y
	}
	aC = aB
	aD = ce
Z:
	dB = m.G1
	cg = 0
	if base.B2i32(dB == cg)|base.B2i32(cf == cg) != 0 {
		goto aa
	}
ab:
	dD = m.G1
	if dD == 0 {
		goto ac
	}
ad:
	ci = 1
	dN = m.G1
	if dN == ci {
		aS = h
		aT = g
		aU = aw
		aV = j
		aW = f
		aX = ax
		aY = ay
		aZ = n
		a0 = az
		a1 = k
		a2 = o
		a3 = q
		a4 = aA
		a5 = ci
		goto a
	}
	goto s
U:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 8
	do = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(cd)))
	dq = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	aB = dp
	ce = dq
	goto V
ae:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = 0
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = aC
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = aD
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 8
	goto ad
W:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	cf = dx
	goto X
Y:
	dz = m.G0
	L = dz - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L))) = aB
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = g
	dA = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = dA
	aD = L
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2345(m, aC, 16929902, aD)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		goto ae
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cj = 0
	dQ = m.G1
	if dQ == 2 {
		goto af
	}
	ck = cj
ag:
	dX = m.G1
	if dX == 2 {
		goto ah
	}
	cl = cj
ai:
	d4 = m.G1
	if d4 == 0 {
		goto aj
	}
	aR = ck
ak:
	d6 = m.G1
	co = 0
	if base.B2i32(d6 == co)|base.B2i32(cl == co) != 0 {
		goto al
	}
am:
	d8 = m.G1
	if d8 == 0 {
		goto an
	}
ao:
	ej = m.G1
	if ej == 1 {
		aS = aE
		aT = aF
		aU = aG
		aV = aH
		aW = aI
		aX = aJ
		aY = aK
		aZ = aL
		a0 = aM
		a1 = aN
		a2 = aO
		a3 = aP
		a4 = aQ
		a5 = 2
		goto a
	}
	goto v
af:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	ck = dW
	goto ag
ap:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = 0
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	cq = 4
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + cq
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = aR
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + cq
	goto ao
ah:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	cl = d3
	goto ai
aj:
	d5 = m.G0
	cm = d5 - 16
	m.G0 = cm
	cn = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = cn
	aR = cn
	goto ak
al:
	cp = 1
	m.StepsLeft = b - 1
	Fn6950(m, aR, cp)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == cp {
		goto ap
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, dy, dz, dA, dB, dC, h, dD, dE, dF, dG, dH, dI, dJ, dK, dL int32
	var dM, dN, dO, e, f, Q, g, c, b3, aI, b4, b5, af, X, K, dP int32
	var dQ, dR, dS, dT, dU, dV, l, dW, dX, b6, aJ, d, dY, ag, L, dZ int32
	var aK, b7, d0, o, N, d1, Y, b8, O, ah, b9, ca, cb, cc, ai, aL int32
	var aj, cd, ce, cf, aM, aN, cg, ak, Z, aa, ch, aO, d2, ci, ab, R int32
	var p, k, q, n, r, d3, cj, d4, d5, aP, d6, d7, al, S, d8, ac int32
	var d9, ea, eb, ec, ed, t, ee, ef, eg, eh, ei, ej, ek, el, ad, am int32
	var an, aQ, ck, cl, cm, cn, em, en, eo, ep, eq, er, es, co, et, aR int32
	var cp, eu, ev, ew, ex, ey, ao, ap, aS, aT, aU, aV, ez, cq, eA, eB int32
	var aW, eC, aX, aY, eD, cr, eE, eF, eG, eH, eI, eJ, u, eK, eL, eM int32
	var cs, eN, eO, ct, aq, eP, aZ, eQ, eR, eS, a0, ar, cu, eT, a1, v int32
	var a2, cv, cw, as, ae, at, cx, cy, eU, cz, cA, a3, cB, a4, cC, cD int32
	var cE, cF, eV, au, av, a5, cG, a6, cH, cI, a7, a8, a9, ba, bb, aw int32
	var bc, bd, be, eW, bf, bg, bh, bi, bj, bk, bl, bm, bn, eX, cJ, eY int32
	var eZ, e0, e1, e2, e3, e4, cK, e5, e6, e7, e8, e9, fa, fb, cL, fc int32
	var fd, T, bo, fe, cM, ff, fg, fh, fi, fj, fk, fl, fm, cN, fn, fo int32
	var fp, fq, fr, fs, ft, ax, ay, az, aA, aB, aC, aD, aE, aF, fu, cO int32
	var fv, fw, fx, fy, fz, fA, fB, cP, fC, fD, fE, fF, fG, fH, fI, cQ int32
	var fJ, fK, bp, fL, cR, cS, fM, fN, fO, fP, fQ, fR, fS, fT, cT, fU int32
	var fV, fW, fX, fY, fZ, f0, bq, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var bA, bB, bC, f1, cU, f2, f3, f4, f5, f6, f7, f8, cV, f9, ga, gb int32
	var gc, gd, ge, gf, cW, gg, gh, U, bD, gi, cX, gj, gk, gl, gm, gn int32
	var gp, gq, gr, cY, gs, gt, gu, gv, gw, gx, gy, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, gz, cZ, gA, gB, gC, gD, gE, gF int32
	var gG, c0, gH, gI, gJ, gK, gL, gM, gN, c1, gO, gP, V, bR, gQ, c2 int32
	var gR, gS, gT, gU, gV, gW, gX, gY, c3, gZ, g0, g1, g2, g3, g4, g5 int32
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, g6, dh, g7 int32
	var g8, g9, ha, hb, hc, hd, di, he, hf, hg, hh, hi, hj, hk, dj, hl int32
	var hm, W, bS, hn, dk, ho, hp, hq, hr, hs, ht, hu, hv, dl, hw, hx int32
	var hy, hz, hA, hB, hC, w, x, y, z, A, B, C, D, E, F, G int32
	var H, I, hD, hE, hF, hG, hH, hI, i, hJ, hK, hL int32
	var hM, bT, dm, bU, P, dn, do, dp, dq, hN, dr, ds, bV, dt, s, hO int64
	var hP, bW, du, hQ, hR, hS, bX, dv, hT, hU, hV, bY, dw, hW, hX, aG int64
	var bZ, b0, aH, b1, b2, dx, J int64
	_, _, _, _, _ = ff, fM, gj, gR, ho
	j = 0
	dy = m.G1
	if dy == 2 {
		goto g
	}
	e = l0
	f = l1
	Q = l2
	g = l3
	c = l4
	b3 = j
	aI = j
	b4 = j
	b5 = j
	af = j
	X = j
	K = j
	bT = 0
h:
	dP = m.G1
	if dP == 2 {
		goto i
	}
	l = j
j:
	dW = m.G1
	if dW == 0 {
		goto k
	}
	aJ = b3
	d = b5
l:
	dY = m.G1
	if dY == 0 {
		goto m
	}
	ab = Q
	R = aJ
	p = aI
	k = b4
	q = af
	n = X
	r = K
	s = bT
n:
	d3 = m.G1
	cj = 0
	if base.B2i32(d3 == cj)|base.B2i32(l == cj) != 0 {
		goto o
	}
p:
	d5 = m.G1
	if d5 == 0 {
		goto q
	}
	al = ab
	S = R
r:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
t:
	eO = m.G1
	if eO == 0 {
		goto u
	}
	aZ = al
v:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
x:
	eS = m.G1
	if eS == 0 {
		goto y
	}
z:
	a7 = f
	a8 = aZ
	a9 = g
	ba = S
	bb = p
	aw = k
	bc = q
	bd = n
	be = r
	bZ = s
c:
	eW = m.G1
	if eW == 0 {
		goto A
	}
	bf = a7
	bg = a8
	bh = a9
	bi = ba
	bj = bb
	bk = aw
	bl = bc
	bm = bd
	bn = be
	b0 = bZ
B:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(l == 3) != 0 {
		goto C
	}
D:
	ft = m.G1
	if ft == 0 {
		goto E
	}
	ax = bf
	ay = bg
	az = bh
	aA = bi
	aB = bj
	aC = bk
	aD = bl
	aE = bm
	aF = bn
	aH = b0
d:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(l == 4) != 0 {
		goto F
	}
G:
	f0 = m.G1
	if f0 == 0 {
		goto H
	}
	bq = e
	br = ax
	bs = ay
	bt = az
	bu = c
	bv = aA
	bw = aB
	bx = aC
	by = d
	bz = l
	bA = aD
	bB = aE
	bC = aF
	b1 = aH
I:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(bz == 5) != 0 {
		goto J
	}
K:
	gy = m.G1
	if gy == 0 {
		goto L
	}
	bE = bq
	bF = br
	bG = bs
	bH = bt
	bI = bu
	bJ = bv
	bK = bw
	bL = bx
	bM = by
	bN = bz
	bO = bA
	bP = bB
	bQ = bC
	b2 = b1
M:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(bN == 6) != 0 {
		goto N
	}
O:
	g5 = m.G1
	if g5 == 0 {
		goto P
	}
	c4 = bE
	c5 = bF
	c6 = bG
	c7 = bH
	c8 = bI
	c9 = bJ
	da = bK
	db = bL
	dc = bM
	dd = bN
	de = bO
	df = bP
	dg = bQ
	dx = b2
Q:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(dd == 7) != 0 {
		goto R
	}
S:
	hC = m.G1
	if hC == 0 {
		goto T
	}
	m.StepsLeft = b
	return
g:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 56
	dC = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(h)))
	dE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dI = *(*int32)(unsafe.Add(a, uint32(h)+24))
	dJ = *(*int32)(unsafe.Add(a, uint32(h)+28))
	dK = *(*int32)(unsafe.Add(a, uint32(h)+32))
	hM = *(*int64)(unsafe.Add(a, uint32(h)+36))
	dL = *(*int32)(unsafe.Add(a, uint32(h)+44))
	dM = *(*int32)(unsafe.Add(a, uint32(h)+48))
	dN = *(*int32)(unsafe.Add(a, uint32(h)+52))
	dO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = dD
	f = dO
	Q = dE
	g = dF
	c = dG
	b3 = dH
	aI = dI
	b4 = dJ
	b5 = dK
	af = dL
	X = dM
	K = dN
	bT = hM
	goto h
a:
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = I
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 4
	hI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(i)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = H
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + 56
	m.StepsLeft = b
	return
i:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	l = dV
	goto j
k:
	dX = m.G0
	b6 = dX - 16
	m.G0 = b6
	aJ = base.B2i32(Q == 0)
	d = b6
	goto l
m:
	if aJ == 0 {
		goto U
	}
	b7 = aI
	do = bT
V:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = 0
	b8 = b7
	O = d0
	dp = do
W:
	ah = Y << 2
	*(*int32)(unsafe.Add(a, uint32(c))) = O + ah
	if ah != 0 {
		goto X
	}
Y:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = b9
	if Y == b9 {
		a7 = f
		a8 = ah
		a9 = g
		ba = Y
		bb = b8
		aw = O
		bc = af
		bd = X
		be = K
		bZ = dp
		goto c
	}
	ca = 4
	cb = O - ca
	cc = *(*int32)(unsafe.Add(a, uint32(e+ca)))
	ai = Y
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = ai << 2
	aj = cb + aL
	cd = ai
	dq = 0
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hN = int64(*(*uint32)(unsafe.Add(a, uint32(aj))))
	dr = hN | dq<<32
	ds = 1000000000
	bV = base.I64_div_u_s(dr, ds)
	*(*uint32)(unsafe.Add(a, uint32(aj))) = uint32(bV)
	dt = dr - bV*ds
	ce = cd - 1
	if ce != 0 {
		aj = aj - 4
		cd = ce
		dq = dt
		goto aa
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aL+O-4)))
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aM + 1
	*(*uint32)(unsafe.Add(a, uint32(cc+aM<<2))) = uint32(dt)
	aN = ai - base.B2i32(cf == 0)
	if aN != 0 {
		ai = aN
		goto Z
	}
	a7 = aL
	a8 = cf
	a9 = cb
	ba = aN
	bb = aM
	aw = O
	bc = cc
	bd = X
	be = K
	bZ = bV
	goto c
ab:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cg
	ak = 63 - base.I32_wrap_i64(base.I64_clz(bU))
	Z = int32(1) << (uint(ak) % 32)
	aa = cg - int32(int64(Z)+int64(L))
	if 4009158167 <= uint32(aa) {
		ax = f
		ay = aa
		az = g
		aA = N
		aB = L
		aC = o
		aD = Z
		aE = ak
		aF = K
		aH = P
		goto d
	}
	ch = 2
	aO = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(aa)*1097)>>10)) + ch
	d2 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32((d2-o)>>(uint(ch)%32)) < uint32(aO) {
		bq = e
		br = f
		bs = aa
		bt = g
		bu = c
		bv = N
		bw = aO
		bx = o
		by = d
		bz = l
		bA = Z
		bB = ak
		bC = K
		b1 = P
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	ci = 2
	*(*int32)(unsafe.Add(a, uint32(c))) = o + aO<<(uint(ci)%32)
	ab = aa
	R = N
	p = Z<<(uint(ci)%32) + f
	k = o
	q = Z
	n = ak
	r = d + 8
	s = P
	goto n
ac:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	N = 0 - L
	if 8 < uint32(N) {
		goto ab
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32((d1-o)>>2) < uint32(N) {
		bf = f
		bg = ag
		bh = g
		bi = N
		bj = L
		bk = o
		bl = af
		bm = X
		bn = K
		b0 = P
		goto B
	}
	Y = N
	b8 = L
	O = o
	dp = P
	goto W
U:
	dm = base.I64_extend_i32_u(Q)
	ag = Q<<2 + f - 4
	L = 0 - Q
	bU = dm - 1
	P = dm * 1097
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if dZ != 0 {
		goto ac
	}
	dn = P - 1097
	aK = L + 1
	if aK != 0 {
		ag = ag - 4
		L = aK
		bU = bU - 1
		P = dn
		goto ad
	}
	b7 = aK
	do = dn
	goto V
X:
	base.MemoryCopy(m, O, f, ah)
	goto Y
o:
	m.StepsLeft = b - 1
	Fn7707(m, r, p, ab, g, c)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		w = e
		x = f
		y = ab
		z = g
		A = c
		B = R
		C = p
		D = k
		E = d
		F = q
		G = n
		H = r
		J = s
		I = 0
		goto a
	}
	goto p
q:
	if 4009158167 <= uint32(R) {
		ax = f
		ay = ab
		az = g
		aA = R
		aB = p
		aC = k
		aD = q
		aE = n
		aF = r
		aH = s
		goto d
	}
	aP = g + n<<3
	d6 = *(*int32)(unsafe.Add(a, uint32(aP)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(base.I32_wrap_i64(int64(uint64(s)>>10))+2) < uint32(d6+d7) {
		bE = e
		bF = f
		bG = aP
		bH = g
		bI = c
		bJ = R
		bK = p
		bL = k
		bM = d
		bN = l
		bO = q
		bP = n
		bQ = r
		b2 = s
		goto M
	}
	al = aP
	S = d + 8
	goto r
s:
	ac = 0
	d9 = m.G1
	if d9 == 2 {
		goto ae
	}
	ad = e
	am = S
	an = al
	aQ = c
	ck = ac
	cl = ac
	cm = ac
	cn = ac
af:
	em = m.G1
	if em == 2 {
		goto ag
	}
	co = ac
ah:
	et = m.G1
	if et == 0 {
		goto ai
	}
	ao = am
	ap = an
	aS = ck
	aT = cl
	aU = cm
	aV = cn
aj:
	ez = m.G1
	cq = 0
	if base.B2i32(ez == cq)|base.B2i32(co == cq) != 0 {
		goto ak
	}
al:
	eB = m.G1
	if eB == 0 {
		goto am
	}
b:
	cs = 1
	eN = m.G1
	if eN == cs {
		w = e
		x = f
		y = al
		z = g
		A = c
		B = S
		C = p
		D = k
		E = d
		F = q
		G = n
		H = r
		J = s
		I = cs
		goto a
	}
	goto t
ae:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 32
	ed = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(t)))
	ef = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(t)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(t)+20))
	ek = *(*int32)(unsafe.Add(a, uint32(t)+24))
	el = *(*int32)(unsafe.Add(a, uint32(t)+28))
	ad = ee
	am = ef
	an = eg
	aQ = eh
	ck = el
	cl = ei
	cm = ej
	cn = ek
	goto af
an:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = 0
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ad
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aT
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = aV
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = aS
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 32
	goto b
ag:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	co = es
	goto ah
ai:
	aR = 4
	cp = ad + aR
	eu = *(*int32)(unsafe.Add(a, uint32(cp)))
	ev = *(*int32)(unsafe.Add(a, uint32(am+aR)))
	ew = *(*int32)(unsafe.Add(a, uint32(an+aR)))
	ex = *(*int32)(unsafe.Add(a, uint32(an)))
	ey = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = ey
	ap = ex
	aS = ew
	aT = cp
	aU = eu
	aV = ev
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn7699(m, aU, aV, ao, aS, ap, aQ)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		goto an
	}
	goto al
am:
	aW = ao + ap
	if aW != 0 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	goto b
ao:
	eC = *(*int32)(unsafe.Add(a, uint32(aT)))
	aX = aW
	aY = eC + aW<<2 - 4
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aY)))
	if eD != 0 {
		goto ar
	}
	cr = aX - 1
	if cr != 0 {
		aX = cr
		aY = aY - 4
		goto aq
	}
	goto ap
ar:
	*(*int32)(unsafe.Add(a, uint32(ad))) = aX
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	ct = 2
	aq = base.I32_wrap_i64(int64(uint64(int64(1097)<<(uint(base.I64_extend_i32_u(n))%64))>>10)) + ct
	eP = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32((eP-k)>>(uint(ct)%32)) < uint32(aq) {
		c4 = e
		c5 = f
		c6 = aq
		c7 = g
		c8 = c
		c9 = S
		da = p
		db = k
		dc = d
		dd = l
		de = q
		df = n
		dg = r
		dx = s
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = k + aq<<2
	aZ = aq
	goto v
w:
	m.StepsLeft = b - 1
	Fn7707(m, d, f, q, g, c)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		w = e
		x = f
		y = aZ
		z = g
		A = c
		B = S
		C = p
		D = k
		E = d
		F = q
		G = n
		H = r
		J = s
		I = 2
		goto a
	}
	goto x
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(ar) < uint32(a0) {
		goto as
	}
	v = a0
	a2 = ar
at:
	if v == 0 {
		goto e
	}
	cv = 4
	cw = *(*int32)(unsafe.Add(a, uint32(d+cv)))
	as = *(*int32)(unsafe.Add(a, uint32(e+cv)))
	if v != 1 {
		goto au
	}
	cC = j
	cD = j
av:
	cE = cD << 2
	cF = as + cE
	hU = int64(*(*uint32)(unsafe.Add(a, uint32(cE+cw))))
	hV = int64(*(*uint32)(unsafe.Add(a, uint32(cF))))
	bY = hU + (hV + base.I64_extend_i32_u(cC))
	eV = base.B2i32(999999999 < uint64(bY))
	if 999999999 < uint64(bY) {
		goto aw
	}
	dw = 0
ax:
	hW = dw + bY
	*(*uint32)(unsafe.Add(a, uint32(cF))) = uint32(hW)
	au = eV
ay:
	if uint32(a2) <= uint32(v) {
		a6 = au
		goto f
	}
	if au == 0 {
		a6 = au
		goto f
	}
	av = as + v<<2
	a5 = v + 1
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hX = int64(*(*uint32)(unsafe.Add(a, uint32(av))))
	aG = hX + 1
	if aG != 1000000000 {
		goto aA
	}
	cG = 0
aB:
	*(*int32)(unsafe.Add(a, uint32(av))) = cG
	if aG != 1000000000 {
		goto aC
	}
	if uint32(a5) < uint32(a2) {
		av = av + 4
		a5 = a5 + 1
		goto az
	}
aC:
	a6 = base.B2i32(aG == 1000000000)
f:
	if a6 == 0 {
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(e)))
	cI = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cH + cI
	*(*int32)(unsafe.Add(a, uint32(as+cH<<2))) = cI
e:
	goto z
as:
	cu = (a0 - ar) << 2
	if cu != 0 {
		goto aD
	}
aE:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	v = a1
	a2 = a1
	goto at
aD:
	eT = *(*int32)(unsafe.Add(a, uint32(e+4)))
	base.MemoryFill(m, eT+ar<<2, int32(0), cu)
	goto aE
au:
	ae = as
	at = cw
	cx = j
	cy = j
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hO = int64(*(*uint32)(unsafe.Add(a, uint32(at))))
	hP = int64(*(*uint32)(unsafe.Add(a, uint32(ae))))
	bW = hO + (hP + base.I64_extend_i32_u(cx))
	eU = base.B2i32(999999999 < uint64(bW))
	if 999999999 < uint64(bW) {
		goto aG
	}
	du = 0
aH:
	hQ = du + bW
	*(*uint32)(unsafe.Add(a, uint32(ae))) = uint32(hQ)
	cz = 4
	cA = ae + cz
	hR = int64(*(*uint32)(unsafe.Add(a, uint32(at+cz))))
	hS = int64(*(*uint32)(unsafe.Add(a, uint32(cA))))
	bX = hR + (hS + base.I64_extend_i32_u(eU))
	a3 = base.B2i32(999999999 < uint64(bX))
	if 999999999 < uint64(bX) {
		goto aI
	}
	dv = 0
aJ:
	hT = dv + bX
	*(*uint32)(unsafe.Add(a, uint32(cA))) = uint32(hT)
	cB = 8
	a4 = cy + 2
	if v&-2 != a4 {
		ae = ae + cB
		at = at + cB
		cx = a3
		cy = a4
		goto aF
	}
	if v&1 == 0 {
		au = a3
		goto ay
	}
	cC = a3
	cD = a4
	goto av
aG:
	du = 3294967296
	goto aH
aI:
	dv = 3294967296
	goto aJ
aw:
	dw = 3294967296
	goto ax
aA:
	cG = base.I32_wrap_i64(aG)
	goto aB
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	m.G0 = d + 16
	m.StepsLeft = b
	return
C:
	cJ = 0
	eY = m.G1
	if eY == 2 {
		goto aK
	}
	cK = cJ
aL:
	e5 = m.G1
	if e5 == 2 {
		goto aM
	}
	cL = cJ
aN:
	fc = m.G1
	if fc == 0 {
		goto aO
	}
	bo = cK
aP:
	fe = m.G1
	cM = 0
	if base.B2i32(fe == cM)|base.B2i32(cL == cM) != 0 {
		goto aQ
	}
aR:
	fh = m.G1
	if fh == 0 {
		goto aS
	}
aT:
	fs = m.G1
	if fs == 1 {
		w = e
		x = bf
		y = bg
		z = bh
		A = c
		B = bi
		C = bj
		D = bk
		E = d
		F = bl
		G = bm
		H = bn
		J = b0
		I = 3
		goto a
	}
	goto D
aK:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	cK = e4
	goto aL
aU:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = 0
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	cN = 4
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + cN
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = bo
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + cN
	goto aT
aM:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	cL = fb
	goto aN
aO:
	fd = m.G0
	T = fd - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = 220
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = 16864512
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 16843492
	*(*int32)(unsafe.Add(a, uint32(T))) = 16787091
	bo = T
	goto aP
aQ:
	m.StepsLeft = b - 1
	ff = Fn8169(m, 18622928, 16974679, bo)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		goto aU
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	cO = 0
	fv = m.G1
	if fv == 2 {
		goto aV
	}
	cP = cO
aW:
	fC = m.G1
	if fC == 2 {
		goto aX
	}
	cQ = cO
aY:
	fJ = m.G1
	if fJ == 0 {
		goto aZ
	}
	bp = cP
a0:
	fL = m.G1
	cR = 0
	if base.B2i32(fL == cR)|base.B2i32(cQ == cR) != 0 {
		goto a1
	}
a2:
	fO = m.G1
	if fO == 0 {
		goto a3
	}
a4:
	fZ = m.G1
	if fZ == 1 {
		w = e
		x = ax
		y = ay
		z = az
		A = c
		B = aA
		C = aB
		D = aC
		E = d
		F = aD
		G = aE
		H = aF
		J = aH
		I = 4
		goto a
	}
	goto G
aV:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	cP = fB
	goto aW
a5:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = 0
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	cT = 4
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + cT
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = bp
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + cT
	goto a4
aX:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	cQ = fI
	goto aY
aZ:
	fK = *(*int32)(unsafe.Add(a, _consts[49]))
	bp = fK
	goto a0
a1:
	cS = 1
	m.StepsLeft = b - 1
	fM = Fn8174(m, 16965872, 33, cS, bp)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == cS {
		goto a5
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cU = 0
	f2 = m.G1
	if f2 == 2 {
		goto a6
	}
	cV = cU
a7:
	f9 = m.G1
	if f9 == 2 {
		goto a8
	}
	cW = cU
a9:
	gg = m.G1
	if gg == 0 {
		goto ba
	}
	bD = cV
bb:
	gi = m.G1
	cX = 0
	if base.B2i32(gi == cX)|base.B2i32(cW == cX) != 0 {
		goto bc
	}
bd:
	gl = m.G1
	if gl == 0 {
		goto be
	}
bf:
	gx = m.G1
	if gx == 1 {
		w = bq
		x = br
		y = bs
		z = bt
		A = bu
		B = bv
		C = bw
		D = bx
		E = by
		F = bA
		G = bB
		H = bC
		J = b1
		I = 5
		goto a
	}
	goto K
a6:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 4
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	cV = f8
	goto a7
bg:
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = 0
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	cY = 4
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + cY
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = bD
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + cY
	goto bf
a8:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 4
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	cW = gf
	goto a9
ba:
	gh = m.G0
	U = gh - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = 220
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = 16864512
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 16843492
	*(*int32)(unsafe.Add(a, uint32(U))) = 16787091
	bD = U
	goto bb
bc:
	m.StepsLeft = b - 1
	gj = Fn8169(m, 18622928, 16974679, bD)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		goto bg
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	cZ = 0
	gA = m.G1
	if gA == 2 {
		goto bh
	}
	c0 = cZ
bi:
	gH = m.G1
	if gH == 2 {
		goto bj
	}
	c1 = cZ
bk:
	gO = m.G1
	if gO == 0 {
		goto bl
	}
	bR = c0
bm:
	gQ = m.G1
	c2 = 0
	if base.B2i32(gQ == c2)|base.B2i32(c1 == c2) != 0 {
		goto bn
	}
bo:
	gT = m.G1
	if gT == 0 {
		goto bp
	}
bq:
	g4 = m.G1
	if g4 == 1 {
		w = bE
		x = bF
		y = bG
		z = bH
		A = bI
		B = bJ
		C = bK
		D = bL
		E = bM
		F = bO
		G = bP
		H = bQ
		J = b2
		I = 6
		goto a
	}
	goto O
bh:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 4
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	c0 = gG
	goto bi
br:
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = 0
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	c3 = 4
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + c3
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = bR
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + c3
	goto bq
bj:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 4
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	c1 = gN
	goto bk
bl:
	gP = m.G0
	V = gP - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = 542
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = 16786165
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = 16886305
	*(*int32)(unsafe.Add(a, uint32(V))) = 16935463
	bR = V
	goto bm
bn:
	m.StepsLeft = b - 1
	gR = Fn8169(m, 18622928, 16974679, bR)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		goto br
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	dh = 0
	g7 = m.G1
	if g7 == 2 {
		goto bs
	}
	di = dh
bt:
	he = m.G1
	if he == 2 {
		goto bu
	}
	dj = dh
bv:
	hl = m.G1
	if hl == 0 {
		goto bw
	}
	bS = di
bx:
	hn = m.G1
	dk = 0
	if base.B2i32(hn == dk)|base.B2i32(dj == dk) != 0 {
		goto by
	}
bz:
	hq = m.G1
	if hq == 0 {
		goto bA
	}
bB:
	hB = m.G1
	if hB == 1 {
		w = c4
		x = c5
		y = c6
		z = c7
		A = c8
		B = c9
		C = da
		D = db
		E = dc
		F = de
		G = df
		H = dg
		J = dx
		I = 7
		goto a
	}
	goto S
bs:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 4
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	di = hd
	goto bt
bC:
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = 0
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	dl = 4
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + dl
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = bS
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + dl
	goto bB
bu:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 4
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	dj = hk
	goto bv
bw:
	hm = m.G0
	W = hm - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = 220
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 16864512
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 16843492
	*(*int32)(unsafe.Add(a, uint32(W))) = 16787091
	bS = W
	goto bx
by:
	m.StepsLeft = b - 1
	ho = Fn8169(m, 18622928, 16974679, bS)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		goto bC
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, cJ, cK, cL, cM, cN, ac, cO, cP, cQ, cR, aO, aP, aQ, aR, cS int32
	var cT, cU, cV, cW, cX, cY, cZ, bu, c0, c1, c2, c3, c4, e, c5, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, bv, aS, bw int32
	var bx, by, aT, bz, bA, ad, d, aU, aV, q, r, aW, dk, dl, dm, dn int32
	var do, dp, dq, t, dr, bB, aX, bC, bD, aY, b, x, ds, ae, bE, dt int32
	var bF, bG, aZ, du, bH, bI, a0, a1, a2, af, dv, dw, bJ, dx, bK, bL int32
	var bM, bN, bO, u, a3, g, l, v, ag, n, w, p, ah, bP, bQ, dy int32
	var U, dz, ai, dA, bR, dB, dC, a4, bS, bT, V, dD, bU, bV, dE, a5 int32
	var aj, o, dF, W, X, dG, bW, dH, dI, a6, bX, dJ, ak, dK, dL, a7 int32
	var bY, dM, a8, bZ, b0, dN, b1, al, a9, b2, b3, b4, b5, b6, b7, b8 int32
	var b9, y, am, ba, an, bb, ao, bc, ap, dO, Y, ca, aq, cb, cc, cd int32
	var ce, cf, cg, ch, Z, z, ci, cj, ar, bd, be, aa, as, at, bf, dP int32
	var au, av, dQ, dR, dS, bg, dT, dU, dV, bh, ck, cl, cm, cn, aw, h int32
	var j, k, ax, ay, az, s, dW, bi, dX, A, bj, co, cp, cq, bk, dY int32
	var bl, cr, cs, bm, ct, cu, dZ, aA, B, aB, aC, C, D, d0, cv, d1 int32
	var d2, cw, cx, cy, aD, bn, aE, d3, cz, d4, d5, d6, d7, aF, bo, bp int32
	var bq, aG, br, d8, cA, cB, cC, bs, aH, aI, aJ, E, aK, d9, cD, cE int32
	var cF, cG, cH, ab, F, G, aL, aM, ea, bt, eb, cI, ec, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, ed, ee, ef, eg, eh, ei, f int32
	var ej, ek, el, em, en, eo, ep, eq, er, es, aN, et, eu, ev int32
	i = 0
	cJ = m.G1
	if cJ == 2 {
		goto i
	}
	aO = l0
	aP = l1
	aQ = l2
	aR = l3
j:
	cS = m.G1
	cT = m.G1
	if cT == 2 {
		goto k
	}
	bu = 0
l:
	if base.B2i32(cS == 0)|base.B2i32(bu == 0) != 0 {
		goto m
	}
n:
	m.StepsLeft = c
	return
i:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 16
	cN = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(ac)))
	cP = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	aO = cO
	aP = cP
	aQ = cQ
	aR = cR
	goto j
o:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = 0
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = aR
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 16
	m.StepsLeft = c
	return
k:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	bu = cZ
	goto l
m:
	c0 = m.G1
	if c0 == 2 {
		goto p
	}
	bv = i
	aS = aP
	bw = i
	bx = i
	by = i
	aT = i
	bz = i
	bA = i
	ad = aO
	d = aQ
	aU = i
	aV = i
	q = aR
	r = 4379
	aW = i
q:
	dk = m.G1
	if dk == 2 {
		goto r
	}
	t = i
s:
	dr = m.G1
	if dr == 0 {
		goto t
	}
	bD = bv
	aY = aS
	b = bw
	x = bx
u:
	ds = m.G1
	if ds == 0 {
		goto v
	}
	bI = bD
	a0 = aY
	a1 = by
	a2 = bz
	af = bA
w:
	dv = m.G1
	if dv == 0 {
		goto x
	}
	bK = bI
	bL = a0
	bM = x
	bN = a1
	bO = a2
	u = aW
y:
	a3 = bK
	g = bL
	l = bM
	v = bN
	ag = aT
	n = bO
	w = af
	p = ad
	ah = aU
	bP = aV
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bQ = 3
	dy = m.G1
	if dy != 0 {
		goto A
	}
	U = base.B2i32(l&bQ != bQ)
B:
	dz = m.G1
	if dz == 0 {
		goto C
	}
	ai = a3
D:
	dA = m.G1
	bR = 0
	if base.B2i32(dA == bR)|base.B2i32(t == bR) != 0 {
		goto E
	}
F:
	dC = m.G1
	if dC == 0 {
		goto G
	}
	V = ai
H:
	dD = m.G1
	if dD == 0 {
		goto I
	}
	a5 = ag
	aj = ah
	o = U
J:
	dF = m.G1
	if dF == 0 {
		goto K
	}
	W = a5
	X = aj
L:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(t == 1) != 0 {
		goto M
	}
N:
	dI = m.G1
	if dI == 0 {
		a7 = W
		bY = X
		goto O
	}
	a6 = W
	bX = X
P:
	dJ = m.G1
	if dJ != 0 {
		goto Q
	}
	ak = b + 16
R:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(t == 2) != 0 {
		goto S
	}
T:
	a7 = a6
	bY = ak
O:
	dM = m.G1
	if dM != 0 {
		goto U
	}
	a8 = base.B2i32(g != 1)
	if a8 == 0 {
		goto V
	}
	dN = base.B2i32(31 < uint32(o))
	if 31 < uint32(o) {
		goto W
	}
	b1 = V
X:
	if 31 < uint32(o) {
		goto Y
	}
	al = o
Z:
	if 31 < uint32(o) {
		goto aa
	}
	a9 = l
ab:
	b2 = int32(uint32(a9) >> (uint(32-al) % 32))
	b3 = int32(int64(b1<<(uint(al)%32)) | int64(b2))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b3
	b4 = b3
	b5 = a9 << (uint(al) % 32)
	b6 = b2
	b7 = dN
	b8 = a8
	b9 = 1
ac:
	y = b4
	am = b5
	ba = b6
	an = a7
	bb = b7
	ao = b8
	bc = o
	ap = b9
d:
	dO = m.G1
	if dO == 0 {
		goto ad
	}
	cc = am
	cd = ba
	ce = bb
	cf = w
	cg = p
	ch = bc
ae:
	Z = y
	z = ap
	ci = cc
	cj = cd
	ar = an
	bd = ce
	be = cf
	aa = cg
	as = ao
	at = ch
	bf = u
af:
	dP = m.G1
	if dP == 0 {
		goto ag
	}
	au = ci
	av = cj
ah:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(t == 3) != 0 {
		goto ai
	}
aj:
	dS = m.G1
	if dS == 0 {
		goto ak
	}
	cl = au
	cm = av
	cn = aa
	aw = bf
al:
	h = Z
	j = z
	k = cl
	ax = cm
	ay = bd
	az = be
	s = cn
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dW = m.G1
	if dW != 0 {
		goto am
	}
	bi = base.B2i32(1 < j)
an:
	dX = m.G1
	if dX == 0 {
		goto ao
	}
	aA = h
	B = j
	aB = k
	aC = bi
	C = ay
	D = az
ap:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(t == 4) != 0 {
		goto aq
	}
ar:
	d2 = m.G1
	if d2 == 0 {
		goto as
	}
	aD = aA
	bn = aB
	aE = aC
at:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(t == 5) != 0 {
		goto au
	}
av:
	d5 = m.G1
	if d5 == 0 {
		goto aw
	}
	aF = aD
	bo = B
	bp = bn
	bq = aE
	aG = C
	br = D
e:
	d8 = m.G1
	if d8 != 0 {
		goto ax
	}
	cA = aF
	cB = aG - 32
	cC = 0
ay:
	bs = aF
	aH = bo
	aI = cA
	aJ = aG
	E = cB
	aK = cC
f:
	d9 = m.G1
	if d9 == 0 {
		goto az
	}
	cF = bs
	cG = aH
	cH = aI
aA:
	ab = cF
	F = cG
	G = cH
	aL = aJ
	aM = E
aB:
	ea = m.G1
	if ea == 0 {
		goto aC
	}
c:
	ec = m.G1
	if ec == 0 {
		goto aD
	}
g:
	em = m.G1
	if em == 1 {
		goto o
	}
	goto n
p:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 60
	c4 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(e)))
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	da = *(*int32)(unsafe.Add(a, uint32(e)+20))
	db = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dc = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dd = *(*int32)(unsafe.Add(a, uint32(e)+32))
	de = *(*int32)(unsafe.Add(a, uint32(e)+36))
	df = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dg = *(*int32)(unsafe.Add(a, uint32(e)+44))
	dh = *(*int32)(unsafe.Add(a, uint32(e)+48))
	di = *(*int32)(unsafe.Add(a, uint32(e)+52))
	dj = *(*int32)(unsafe.Add(a, uint32(e)+56))
	bv = da
	aS = c6
	bw = db
	bx = dc
	by = dd
	aT = dj
	bz = de
	bA = df
	ad = c5
	d = c7
	aU = dg
	aV = dh
	q = c9
	r = c8
	aW = di
	goto q
a:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = T
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = L
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 60
	goto g
r:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	t = dq
	goto s
t:
	bB = m.G0
	aX = bB - 208
	m.G0 = aX
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = 1
	bC = aS * d
	bD = bB
	aY = base.B2i32(bC == 0)
	b = aX
	x = bC
	goto u
v:
	if aY != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	ae = b + 16
aE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bE = ae + 8
	dt = *(*int32)(unsafe.Add(a, uint32(ae)))
	bF = ae + 4
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	aZ = dt + d + bG
	*(*int32)(unsafe.Add(a, uint32(bE))) = aZ
	du = base.B2i32(uint32(aZ) < uint32(x))
	if uint32(aZ) < uint32(x) {
		ae = bF
		goto aE
	}
	bH = x - d
	bI = du
	a0 = base.B2i32(0 < bH)
	a1 = bE
	a2 = bG
	af = bH
	goto w
x:
	if a0 != 0 {
		dw = *(*int32)(unsafe.Add(a, uint32(b)+8))
		bJ = 1
		dx = *(*int32)(unsafe.Add(a, uint32(b)+12))
		bK = dx
		bL = bJ
		bM = bJ
		bN = dw
		bO = 0
		u = af + ad
		goto y
	}
	Z = 0
	z = 1
	ci = x
	cj = a1
	ar = aT
	bd = a2
	be = af
	aa = ad
	as = aU
	at = aV
	bf = aW
	goto af
A:
	U = bP
	goto B
C:
	if U != 0 {
		V = a3
		goto H
	}
	ai = b + 16
	goto D
E:
	m.StepsLeft = c - 1
	Fn8184(m, p, d, r, q, g, ai)
	a = m.M
	c = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		H = ai
		I = g
		J = l
		K = v
		L = ag
		N = n
		O = w
		P = p
		Q = ah
		R = U
		S = u
		T = 0
		goto a
	}
	goto F
G:
	a4 = 2
	bS = int32(uint32(n) >> (uint(a4) % 32))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bS
	bT = n << 30
	y = bS
	am = bT | int32(uint32(l)>>(uint(a4)%32))
	ba = bT
	an = ag
	bb = n
	ao = ah
	bc = U
	ap = g + a4
	goto d
I:
	bU = g - 1
	bV = bU << 2
	dE = *(*int32)(unsafe.Add(a, uint32(bV+(b+16))))
	a5 = bV
	aj = base.B2i32(uint32(dE) < uint32(w))
	o = bU
	goto J
K:
	if aj != 0 {
		a6 = a5
		bX = aj
		goto P
	}
	W = b + 16
	X = b + 8
	goto L
M:
	m.StepsLeft = c - 1
	Fn8185(m, p, d, r, q, X, g, 0, W)
	a = m.M
	c = m.StepsLeft
	bW = 1
	dH = m.G1
	if dH == bW {
		H = V
		I = g
		J = l
		K = v
		L = W
		N = n
		O = w
		P = p
		Q = X
		R = o
		S = u
		T = bW
		goto a
	}
	goto N
Q:
	ak = bX
	goto R
S:
	m.StepsLeft = c - 1
	Fn8184(m, p, d, r, q, g, ak)
	a = m.M
	c = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		H = V
		I = g
		J = l
		K = v
		L = a6
		N = n
		O = w
		P = p
		Q = ak
		R = o
		S = u
		T = 2
		goto a
	}
	goto T
U:
	b4 = V
	b5 = l
	b6 = v
	b7 = n
	b8 = bY
	b9 = g
	goto ac
V:
	bZ = 1
	b0 = n<<(uint(bZ)%32) | int32(uint32(l)>>31)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b0
	y = b0
	am = l << (uint(bZ) % 32)
	ba = v
	an = a7
	bb = n
	ao = a8
	bc = o
	ap = 0
	goto d
W:
	b1 = v
	goto X
Y:
	al = g - 33
	goto Z
aa:
	a9 = 0
	goto ab
ad:
	Y = am | 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	ca = w - d
	aq = p + d
	cb = base.B2i32(uint32(aq) < uint32(u))
	if uint32(aq) < uint32(u) {
		a3 = y
		g = ap
		l = Y
		v = Y
		ag = an
		n = y
		w = ca
		p = aq
		ah = ao
		bP = cb
		goto z
	}
	cc = Y
	cd = Y
	ce = y
	cf = ca
	cg = aq
	ch = cb
	goto ae
ag:
	au = b + 16
	av = b + 8
	goto ah
ai:
	m.StepsLeft = c - 1
	Fn8185(m, aa, d, r, q, av, z, 0, au)
	a = m.M
	c = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		H = Z
		I = z
		J = au
		K = av
		L = ar
		N = bd
		O = be
		P = aa
		Q = as
		R = at
		S = bf
		T = 3
		goto a
	}
	goto aj
ak:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dT = base.B2i32(z != 1)
	if z != 1 {
		bh = dT
		goto h
	}
	dU = base.B2i32(bg != 1)
	if bg != 1 {
		bh = dU
		goto h
	}
	dV = base.B2i32(Z == 0)
	if Z == 0 {
		goto c
	}
	bh = dV
h:
	ck = 0 - d
	cl = bg
	cm = bh
	cn = ck + aa
	aw = ck
	goto al
am:
	bi = ax
	goto an
ao:
	if bi != 0 {
		bl = 2
		cr = int32(uint32(k) >> 30)
		cs = h<<(uint(bl)%32) | cr
		bm = 1
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(uint32(cs) >> (uint(bm) % 32))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = k<<(uint(bm)%32)&2147483646 | cr<<31 ^ 3
		ct = b + 16
		cu = j - bl
		dZ = *(*int32)(unsafe.Add(a, uint32(ct+cu<<(uint(bl)%32))))
		aA = j - bm
		B = cu
		aB = b + 8
		aC = s - dZ
		C = ct
		D = cs
		goto ap
	}
	A = base.I32_ctz(k - 1)
	if A == 0 {
		goto aF
	}
	bk = 32
	dY = base.B2i32(uint32(bk) <= uint32(A))
	if uint32(bk) <= uint32(A) {
		aF = h
		bo = j
		bp = k
		bq = dY
		aG = bk
		br = A
		goto e
	}
	bs = h
	aH = j
	aI = k
	aJ = A
	E = A
	aK = h
	goto f
aF:
	bj = base.I32_ctz(h)
	co = 0
	cp = base.B2i32(bj == co)
	if cp != co {
		cq = 0
		bs = h
		aH = j
		aI = k
		aJ = cq
		E = cq
		aK = h
		goto f
	}
	aF = h
	bo = j
	bp = k
	bq = cp
	aG = bj + 32
	br = bj
	goto e
aq:
	cv = 1
	m.StepsLeft = c - 1
	Fn8185(m, aC, d, r, q, aB, aA, cv, C)
	a = m.M
	c = m.StepsLeft
	d1 = m.G1
	if d1 == cv {
		H = aA
		I = B
		J = aB
		K = aC
		L = ar
		N = C
		O = D
		P = s
		Q = as
		R = at
		S = aw
		T = 4
		goto a
	}
	goto ar
as:
	cw = D & -2
	cx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cw | int32(uint32(cx)>>31)
	cy = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cx<<(uint(cy)%32) | cy
	aD = b + 8
	bn = cw
	aE = b + 16
	goto at
au:
	cz = 1
	m.StepsLeft = c - 1
	Fn8185(m, s, d, r, q, aD, B, cz, aE)
	a = m.M
	c = m.StepsLeft
	d4 = m.G1
	if d4 == cz {
		H = aD
		I = B
		J = bn
		K = aE
		L = ar
		N = C
		O = D
		P = s
		Q = as
		R = at
		S = aw
		T = 5
		goto a
	}
	goto av
aw:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ab = d6
	F = B
	G = d7
	aL = C
	aM = D
	goto aB
ax:
	cA = bp
	cB = br
	cC = bq
	goto ay
az:
	cD = int32(uint32(aK) >> (uint(E) % 32))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cD
	cE = int32(int64(aK<<(uint(32-E)%32)) | int64(int32(uint32(aI)>>(uint(E)%32))))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cE
	cF = cD
	cG = aH + aJ
	cH = cE
	goto aA
aC:
	bt = s + aw
	eb = base.B2i32(F != 1)
	if F != 1 {
		h = ab
		j = F
		k = G
		ax = eb
		ay = aL
		az = aM
		s = bt
		goto b
	}
	cI = base.B2i32(G != 1)
	if G != 1 {
		h = ab
		j = F
		k = G
		ax = cI
		ay = aL
		az = aM
		s = bt
		goto b
	}
	if ab != 0 {
		h = ab
		j = F
		k = G
		ax = cI
		ay = aL
		az = aM
		s = bt
		goto b
	}
	goto c
aD:
	m.G0 = b + 208
	goto g
}
