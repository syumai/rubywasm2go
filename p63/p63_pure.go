package p63

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p53"
	"math"
	"unsafe"
)

func Fn1290(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var T, fU, fV, fW, fX, fY, C, fZ, f0, f1, f2, f3, f4, f5, f6, f7 int32
	var f8, b, aI, t, cn, co, cp, cq, dy, cr, dz, f9, ga, gb, gc, gd int32
	var ge, gf, d, gg, gh, U, cs, gi, dA, gj, gk, ct, gl, cu, gm, dB int32
	var dC, a2, dD, af, a3, a4, gn, dE, gp, cv, a5, gq, gr, dF, gs, a6 int32
	var gt, gu, dG, gv, a7, gw, gx, dH, dI, V, gy, ao, cw, gz, dJ, dK int32
	var cx, dL, dM, dN, dO, dP, x, ap, aJ, aq, gA, gB, a8, gC, dQ, gD int32
	var gE, dR, gF, aK, a9, ag, ah, gG, gH, gI, cy, gJ, ba, cz, gK, cA int32
	var dS, bb, bc, bd, gL, gM, gN, be, gO, gP, w, cB, cC, G, ar, W int32
	var gQ, bf, as, at, gR, gS, gT, dT, gU, bg, bh, gV, dU, dV, cD, dW int32
	var gW, dX, dY, bi, dZ, gX, d0, gY, bj, aL, bk, bl, bm, gZ, g0, g1 int32
	var g2, g3, g4, cE, g5, g6, g7, bn, cF, cG, g8, g9, ha, hb, hc, hd int32
	var he, hf, d1, d2, hg, hh, d3, hi, hj, hk, hl, hm, hn, ho, cH, hp int32
	var hq, hr, d4, hs, bo, ht, bp, bq, br, bs, bt, hu, d5, d6, d7, d8 int32
	var d9, ea, hv, hw, eb, ec, u, H, cI, I, hx, ed, hy, au, hz, av int32
	var aw, hA, ee, ef, eg, eh, ei, ai, y, z, aj, A, hB, aM, hC, hD int32
	var ej, bu, ek, hE, bv, el, em, bw, bx, by, ax, bz, hF, en, hG, hH int32
	var eo, ep, bA, eq, hI, er, hJ, bB, bC, cJ, cK, hK, hL, hM, hN, hO int32
	var hP, cL, hQ, hR, hS, bD, cM, cN, hT, hU, hV, hW, hX, hY, hZ, h0 int32
	var es, et, h1, h2, eu, h3, h4, h5, h6, h7, h8, h9, cO, ia, ib, ic int32
	var ev, id, cP, ie, J, K, v, D, o, ig, ih, ii, ij, ew, L, cQ int32
	var ik, ex, ey, ak, ay, il, bE, im, in, az, bF, bG, bH, aN, io, ez int32
	var ip, iq, ir, eA, is, it, iu, eB, eC, aA, bI, aO, iv, bJ, iw, ix int32
	var eD, eE, eF, cR, cS, iy, iz, iA, bK, iB, iC, eG, eH, X, iD, aB int32
	var eI, iE, eJ, cT, eK, iF, eL, eM, eN, aP, aQ, aC, iG, iH, iI, iJ int32
	var bL, bM, bN, iK, iL, iM, iN, iO, iP, cU, iQ, iR, iS, bO, cV, cW int32
	var iT, iU, iV, iW, iX, iY, iZ, i0, eO, eP, i1, i2, eQ, i3, i4, i5 int32
	var i6, i7, i8, i9, cX, ja, jb, jc, eR, jd, aD, je, jf, jg, eS, al int32
	var am, aR, Y, q, r, jh, eT, bP, cY, ji, bQ, bR, jj, jk, eU, jl int32
	var jm, eV, jn, cZ, eW, eX, jo, jp, aE, c0, eY, aS, bS, aF, s, jq int32
	var jr, bT, bU, js, eZ, jt, ju, jv, e0, aT, jw, jx, jy, bV, bW, jz int32
	var jA, jB, c1, jC, jD, jE, jF, bX, bY, jG, jH, jI, aU, jJ, jK, e1 int32
	var jL, Z, e2, e3, jM, jN, jO, bZ, aV, jP, e4, jQ, jR, jS, e5, aW int32
	var jT, jU, jV, e6, b0, aG, jW, e7, jX, jY, b1, b2, jZ, j0, b3, j1 int32
	var j2, e8, j3, e9, j4, j5, b4, c2, j6, j7, b5, j8, j9, fa, ka, fb int32
	var kb, fc, fd, fe, b6, ff, kc, c3, fg, kd, b7, b8, b9, c4, ke, fh int32
	var kf, kg, kh, fi, ki, kj, fj, c5, c6, kk, aa, aX, c7, N, ca, O int32
	var kl, cb, km, fk, P, ab, E, kn, ko, kp, kq, c8, kr, cc, ks, kt int32
	var ku, kv, c9, kw, aY, fl, an, fm, kx, ky, ac, Q, kz, kA, kB, kC int32
	var da, kD, cd, kE, kF, kG, kH, fn, R, ad, ae, S, kI, kJ, kK, kL int32
	var ce, cf, cg, kM, kN, kO, kP, kQ, kR, db, kS, kT, kU, ch, dc, dd int32
	var kV, kW, kX, kY, kZ, k0, k1, k2, fo, fp, k3, k4, fq, k5, k6, k7 int32
	var k8, k9, la, lb, de, lc, ld, le, fr, lf, p, lg, lh, li, fs, ft int32
	var fu, fv, aH, lj, df, lk, fw, dg, ll, ci, aZ, fx, lm, dh, fy, ln int32
	var fz, fA, lo, di, fB, lp, fC, dj, lq, fD, fE, lr, ls, dk, dl, dm int32
	var dn, lt, fF, fG, do, dp, dq, cj, fH, lu, fI, lv, lw, a0, a1, fJ int32
	var lx, dr, fK, ly, fL, fM, fN, lz, ds, fO, lA, fP, dt, ck, cl, du int32
	var lB, dv, dw, fQ, dx, lC, lD, cm, lE, lF, lG, fR, fS, lH, fT, B int32
	var lI, e, f, g, h, i, j, k, l, n, lJ, lK, lL, lM, lN, lO int32
	var F, lP, lQ, lR int32
	T = 0
	fU = m.G1
	if fU == 2 {
		goto F
	}
	b = l0
	aI = l1
	t = l2
	cn = T
	co = T
	cp = T
	cq = T
	dy = T
	cr = T
	dz = T
G:
	f9 = m.G1
	if f9 == 2 {
		goto H
	}
	d = T
I:
	gg = m.G1
	if gg == 0 {
		goto J
	}
	U = dy
	cs = dz
K:
	gi = m.G1
	dA = 0
	if base.B2i32(gi == dA)|base.B2i32(d == dA) != 0 {
		goto L
	}
	ct = co
M:
	gl = m.G1
	if gl != 0 {
		goto N
	}
	cu = base.B2i32(ct == -1)
O:
	gm = m.G1
	if gm == 0 {
		goto P
	}
	dB = cp
Q:
	dC = aI
	a2 = cn
	dD = cu
	af = dB
	a3 = cq
	a4 = cr
R:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gn = m.G1
	if gn == 0 {
		goto S
	}
	cv = dC
	a5 = dD
T:
	gq = m.G1
	if gq == 0 {
		goto U
	}
	a6 = cv
V:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(d == 1) != 0 {
		goto W
	}
	a7 = a5
X:
	gw = m.G1
	if gw == 0 {
		goto Y
	}
	dH = a7
Z:
	dI = a6
	V = dH
aa:
	gy = m.G1
	if gy == 0 {
		goto ab
	}
	dN = dI
	dO = a2
	dP = a3
ac:
	x = dN
	ap = dO
	aJ = V
	aq = dP
f:
	gA = m.G1
	if gA == 0 {
		goto ad
	}
	a8 = aJ
ae:
	gC = m.G1
	if gC == 0 {
		goto af
	}
	aK = ap
	a9 = a8
	ag = aq
	ah = a4
ag:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(d == 2) != 0 {
		goto ah
	}
	cy = a9
ai:
	gJ = m.G1
	if gJ == 0 {
		goto aj
	}
	bb = aK
	bc = cy
	bd = af
ak:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(d == 3) != 0 {
		goto al
	}
	be = x
am:
	gO = m.G1
	if gO == 0 {
		goto an
	}
	w = be
	cB = bb
	cC = bc
	G = bd
	ar = ag
	W = ah
o:
	gQ = m.G1
	if gQ == 0 {
		goto ao
	}
	bf = cB
	as = cC
	at = U
ap:
	gR = m.G1
	if gR == 0 {
		goto aq
	}
	bg = bf
	bh = ar
ar:
	gV = m.G1
	if gV == 0 {
		goto as
	}
	bj = w
	aL = bg
	bk = as
	bl = bh
	bm = at
at:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(d == 4) != 0 {
		goto au
	}
	bo = bj
av:
	ht = m.G1
	if ht == 0 {
		goto aw
	}
	bp = bo
	bq = aL
	br = bk
	bs = bl
	bt = bm
ax:
	hu = m.G1
	if hu == 0 {
		goto ay
	}
	d6 = bp
	d7 = bq
	d8 = br
	d9 = bs
	ea = bt
az:
	hv = m.G1
	if hv == 0 {
		goto aA
	}
	eb = d7
aB:
	ec = d6
	u = eb
	H = d8
	cI = d9
	I = ea
aC:
	hx = m.G1
	if hx == 0 {
		goto aD
	}
	eh = ec
	ei = cI
aE:
	ai = eh
	y = u
	z = H
	aj = ei
	A = I
e:
	hB = m.G1
	if hB == 0 {
		goto aF
	}
	bw = ai
	bx = y
	by = z
	ax = aj
	bz = A
i:
	hF = m.G1
	if hF == 0 {
		goto aG
	}
	bB = bw
	bC = bx
	cJ = by
	cK = bz
aH:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(d == 5) != 0 {
		goto aI
	}
	cP = bB
aJ:
	ie = m.G1
	if ie == 0 {
		goto aK
	}
aL:
	J = cP
	K = bC
	v = cJ
	D = ax
	o = cK
c:
	ig = m.G1
	if ig == 0 {
		goto aM
	}
	L = J
	cQ = K
aN:
	ik = m.G1
	if ik == 0 {
		goto aO
	}
	az = t
	bF = cQ
	bG = v
	bH = D
	aN = W
aP:
	io = m.G1
	if az != 0 {
		goto aQ
	}
	ez = 1
aR:
	if ez != 0 {
		goto aS
	}
	aA = bF
	bI = bG
	aO = bH
aT:
	iv = m.G1
	if iv == 0 {
		goto aU
	}
	bJ = L
aV:
	iw = m.G1
	if iw == 0 {
		goto aW
	}
	cS = bJ
aX:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(d == 7) != 0 {
		goto aY
	}
	bK = cS
aZ:
	iB = m.G1
	if iB == 0 {
		goto a0
	}
	eG = aA
a1:
	eH = bK
	X = eG
a2:
	iD = m.G1
	if iD == 0 {
		goto a3
	}
	eM = eH
	eN = az
a4:
	aP = eM
	aQ = eN
	aC = X
g:
	iG = m.G1
	if iG == 0 {
		goto a5
	}
	bL = aP
	bM = aQ
	bN = bI
a6:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(d == 8) != 0 {
		goto a7
	}
	aD = bL
a8:
	je = m.G1
	if je == 0 {
		goto a9
	}
	al = aD
	am = bM
	aR = aC
	Y = bN
	q = aO
	r = aN
h:
	jh = m.G1
	if jh == 0 {
		goto ba
	}
	bP = aR
	cY = G
bb:
	ji = m.G1
	if ji == 0 {
		goto bc
	}
	aS = al
	bS = am
	aF = bP
	s = cY
bd:
	jq = m.G1
	if jq == 0 {
		goto be
	}
	bT = bS
	bU = Y
bf:
	js = m.G1
	if bT != 0 {
		goto bg
	}
	eZ = 1
bh:
	if eZ != 0 {
		goto bi
	}
	aT = bU
bj:
	jw = m.G1
	if jw == 0 {
		goto bk
	}
	bV = aS
	bW = bT
bl:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(d == 10) != 0 {
		goto bm
	}
	c1 = bV
bn:
	jC = m.G1
	if jC == 0 {
		goto bo
	}
	bX = c1
	bY = bW
bp:
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(d == 11) != 0 {
		goto bq
	}
	aU = bX
br:
	jJ = m.G1
	if jJ == 0 {
		goto bs
	}
	Z = aU
	e2 = bY
	e3 = aT
bt:
	jM = m.G1
	if jM == 0 {
		goto bu
	}
	bZ = e2
	aV = e3
bv:
	jP = m.G1
	if bZ != 0 {
		goto bw
	}
	e4 = 1
bx:
	if e4 != 0 {
		goto by
	}
	aW = aV
bz:
	jT = m.G1
	if jT == 0 {
		goto bA
	}
	b0 = bZ
	aG = aF
bB:
	jW = m.G1
	if jW == 0 {
		goto bC
	}
	b1 = b0
	b2 = aW
bD:
	jZ = m.G1
	if jZ == 0 {
		goto bE
	}
	b3 = b1
bF:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(d == 13) != 0 {
		goto bG
	}
bH:
	e8 = b3
bI:
	j3 = m.G1
	if j3 == 0 {
		goto bJ
	}
	b4 = e8
	c2 = o
bK:
	j6 = m.G1
	if j6 == 0 {
		goto bL
	}
	b5 = b4
bM:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(d == 14) != 0 {
		goto bN
	}
bO:
	fa = b5
bP:
	ka = m.G1
	if ka == 0 {
		goto bQ
	}
	fe = fa
	b6 = b2
	ff = c2
bR:
	kc = m.G1
	if kc == 0 {
		goto bS
	}
	b7 = Z
	b8 = fe
	b9 = aG
	c4 = ff
bT:
	ke = m.G1
	if b8 != 0 {
		goto bU
	}
	fh = 1
bV:
	if fh != 0 {
		goto bW
	}
	c5 = b7
	c6 = b9
bX:
	kk = m.G1
	if kk == 0 {
		goto bY
	}
	aa = c5
	aX = b8
	c7 = c6
	N = b6
	ca = s
	O = c4
p:
	kl = m.G1
	if kl != 0 {
		goto bZ
	}
	cb = base.B2i32(aa&881 == 0)
b0:
	km = m.G1
	if km == 0 {
		goto b1
	}
	P = aX
	ab = cb
	E = ca
b2:
	kn = m.G1
	if kn == 0 {
		goto b3
	}
b4:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(d == 16) != 0 {
		goto b5
	}
	c8 = aa
b6:
	kr = m.G1
	if kr == 0 {
		R = c8
		ad = P
		ae = ab
		S = E
		goto d
	}
	cc = c8
b7:
	ks = m.G1
	if ks|E == 0 {
		goto b8
	}
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(d == 17) != 0 {
		goto b9
	}
	c9 = cc
ca:
	kw = m.G1
	if kw == 0 {
		R = c9
		ad = P
		ae = ab
		S = E
		goto d
	}
	aY = c9
	fl = P
	an = ab
	fm = E
cb:
	kx = m.G1
	if kx == 0 {
		goto cc
	}
	ac = fl
	Q = fm
cd:
	kz = m.G1
	if kz == 0 {
		goto ce
	}
cf:
	kA = m.G1
	if base.B2i32(kA == 0)|base.B2i32(d == 18) != 0 {
		goto cg
	}
	da = aY
ch:
	kD = m.G1
	if kD == 0 {
		R = da
		ad = ac
		ae = an
		S = Q
		goto d
	}
	cd = da
ci:
	kE = m.G1
	if kE|Q == 0 {
		goto cj
	}
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(d == 19) != 0 {
		goto ck
	}
	fn = cd
cl:
	R = fn
	ad = ac
	ae = an
	S = Q
d:
	kI = m.G1
	if kI == 0 {
		goto cm
	}
	ce = R
	cf = ad
	cg = ae
cn:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(d == 20) != 0 {
		goto co
	}
	p = ce
cp:
	lg = m.G1
	if lg == 0 {
		goto cq
	}
	dv = p
	dw = cf
	fQ = N
	dx = O
cr:
	lC = m.G1
	if lC == 0 {
		goto cs
	}
	cm = dv
ct:
	lE = m.G1
	if base.B2i32(lE == 0)|base.B2i32(d == 21) != 0 {
		goto cu
	}
	fR = cm
cv:
	fS = fR
cw:
	lH = m.G1
	if lH == 0 {
		goto cx
	}
	fT = dx
cy:
	B = fT
b:
	lI = m.G1
	if lI == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 40
	fY = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fY)))
	fZ = *(*int32)(unsafe.Add(a, uint32(C)))
	f0 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	f3 = *(*int32)(unsafe.Add(a, uint32(C)+20))
	f4 = *(*int32)(unsafe.Add(a, uint32(C)+24))
	f5 = *(*int32)(unsafe.Add(a, uint32(C)+28))
	f6 = *(*int32)(unsafe.Add(a, uint32(C)+32))
	f7 = *(*int32)(unsafe.Add(a, uint32(C)+36))
	f8 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	b = fZ
	aI = f8
	t = f0
	cn = f1
	co = f2
	cp = f3
	cq = f4
	dy = f5
	cr = f6
	dz = f7
	goto G
a:
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = n
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN + 4
	lO = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(F))) = b
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = cs
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR + 40
	m.StepsLeft = c
	return 0
H:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 4
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	d = gf
	goto I
J:
	gh = *(*int32)(unsafe.Add(a, uint32(b)+64))
	U = 0
	cs = gh
	goto K
L:
	m.StepsLeft = c - 1
	gj = Fn1295(m, b, aI)
	a = m.M
	c = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		e = aI
		f = t
		g = cn
		h = co
		i = cp
		j = cq
		k = U
		l = cr
		n = 0
		goto a
	}
	ct = gj
	goto M
N:
	cu = ct
	goto O
P:
	if cu != 0 {
		B = U
		goto b
	}
	dB = base.B2i32(uint32(aI) < 128)
	goto Q
S:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cv = base.B2i32(uint32(gp) <= uint32(dE))
	a5 = dE
	goto T
U:
	if cv != 0 {
		goto q
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+240)))
	if gr&64 != 0 {
		goto q
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	gs = base.B2i32(uint32(dF) < 2)
	if uint32(dF) < 2 {
		dI = gs
		V = a5
		goto aa
	}
q:
	a6 = -1
	goto V
W:
	m.StepsLeft = c - 1
	gu = Fn1258(m, b)
	a = m.M
	c = m.StepsLeft
	dG = 1
	gv = m.G1
	if gv == dG {
		e = a6
		f = t
		g = a2
		h = a5
		i = af
		j = a3
		k = U
		l = a4
		n = dG
		goto a
	}
	a7 = gu
	goto X
Y:
	if a7 != 0 {
		x = a6
		ap = a2
		aJ = a7
		aq = a3
		goto f
	}
	gx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dH = gx
	goto Z
ab:
	ao = V + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ao
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	gz = base.B2i32(cw != 13)
	if cw != 13 {
		x = cw
		ap = ao
		aJ = V
		aq = gz
		goto f
	}
	dJ = 13
	dK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cx = base.B2i32(uint32(dK) <= uint32(ao))
	if uint32(dK) <= uint32(ao) {
		x = dJ
		ap = ao
		aJ = V
		aq = cx
		goto f
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	dM = base.B2i32(dL != 10)
	if dL != 10 {
		x = dJ
		ap = dM
		aJ = V
		aq = cx
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V + 2
	dN = 10
	dO = dM
	dP = cx
	goto ac
ad:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+240)))
	a8 = gB & 64
	goto ae
af:
	if a8 != 0 {
		w = x
		cB = ap
		cC = a8
		G = af
		ar = aq
		W = a4
		goto o
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gD = *(*int32)(unsafe.Add(a, uint32(dQ)+48))
	gE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dR = gE - 1
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	aK = dR
	a9 = dQ
	ag = gF
	ah = gD
	goto ag
ah:
	m.StepsLeft = c - 1
	gH = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, ag, 13, a9)
	a = m.M
	c = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		e = x
		f = t
		g = aK
		h = a9
		i = af
		j = ag
		k = U
		l = ah
		n = 2
		goto a
	}
	cy = gH
	goto ai
aj:
	if cy != 0 {
		cA = aK
		goto r
	}
	ba = int32(*(*int8)(unsafe.Add(a, uint32(aK))))
	cz = base.B2i32(ba == 95)
	if ba == 95 {
		cA = cz
		goto r
	}
	gK = base.B2i32(0 <= ba)
	if 0 <= ba {
		w = x
		cB = cz
		cC = gK
		G = af
		ar = ag
		W = ah
		goto o
	}
	cA = cz
r:
	dS = base.B2i32(uint32(x) < 128)
	bb = cA
	bc = dS
	bd = af & dS
	goto ak
al:
	m.StepsLeft = c - 1
	gM = Fn1295(m, b, x)
	a = m.M
	c = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		e = x
		f = t
		g = bb
		h = bc
		i = bd
		j = ag
		k = U
		l = ah
		n = 3
		goto a
	}
	be = gM
	goto am
an:
	gP = base.B2i32(be != -1)
	if be != -1 {
		dC = gP
		a2 = bb
		dD = bc
		af = bd
		a3 = ag
		a4 = ah
		goto R
	}
	B = U
	goto b
ao:
	bf = w - 61
	as = 1
	at = 311
	goto ap
aq:
	switch bf {
	case 0:
		d6 = w
		d7 = bf
		d8 = as
		d9 = ar
		ea = at
		goto az
	case 1:
		goto cA
	case 2:
		goto s
	default:
	}
	gS = base.B2i32(w == -1)
	if w == -1 {
		J = w
		K = gS
		v = as
		D = ar
		o = at
		goto c
	}
	if w == 33 {
		goto s
	}
cA:
	gT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ai = w
	y = gT
	z = as
	aj = ar
	A = at
	goto e
s:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bg = dT
	bh = base.B2i32(uint32(gU) <= uint32(dT))
	goto ar
as:
	if bh == 0 {
		goto cB
	}
	cD = bh
cC:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dW + 1
	gW = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*uint8)(unsafe.Add(a, uint32(dW+gW))) = uint8(w)
	dX = 308
	dY = 0
	bi = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gX = base.B2i32(dZ < bi)
	if dZ < bi {
		J = bi
		K = gX
		v = dY
		D = cD
		o = dX
		goto c
	}
	d0 = bi << 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d0
	gY = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bj = d0
	aL = gY
	bk = dY
	bl = cD
	bm = dX
	goto at
cB:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	dV = base.B2i32(dU == 61)
	if dU == 61 {
		bp = w
		bq = bg
		br = as
		bs = dV
		bt = at
		goto ax
	}
	cD = dV
	goto cC
au:
	g0 = m.G1
	if g0 == 2 {
		goto cD
	}
	bn = aL
	cF = bj
	cG = 1
cE:
	g8 = m.G1
	g9 = m.G1
	if g9 == 2 {
		goto cF
	}
	d1 = 0
cG:
	if base.B2i32(g8 == 0)|base.B2i32(d1 == 0) != 0 {
		goto cH
	}
	d3 = bn
cI:
	hi = m.G1
	if hi == 0 {
		goto cJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hs = m.G1
	if hs == 1 {
		e = bj
		f = t
		g = aL
		h = bk
		i = G
		j = bl
		k = bm
		l = W
		n = 4
		goto a
	}
	bo = d4
	goto av
cD:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 12
	g4 = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(g4)))
	g5 = *(*int32)(unsafe.Add(a, uint32(cE)))
	g6 = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	bn = g5
	cF = g6
	cG = g7
	goto cE
cK:
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = d2
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 4
	ho = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = bn
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(cH)+8)) = cG
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 12
	d4 = 0
	goto t
cF:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 4
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	d1 = hf
	goto cG
cH:
	d2 = 0
	m.StepsLeft = c - 1
	hg = Fn5718(m, bn, cF, cG, d2)
	a = m.M
	c = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		goto cK
	}
	d3 = hg
	goto cI
cJ:
	d4 = d3
	goto t
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bo
	J = bo
	K = aL
	v = bk
	D = bl
	o = bm
	goto c
ay:
	d5 = base.B2i32(bp != 61)
	if bp != 61 {
		ai = d5
		y = bq
		z = br
		aj = bs
		A = bt
		goto e
	}
	ec = d5
	u = bq
	H = br
	cI = bs
	I = bt
	goto aC
aA:
	hw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eb = hw
	goto aB
aD:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	hy = base.B2i32(ed&128 == 0)
	if ed&128 == 0 {
		ai = hy
		y = u
		z = H
		aj = cI
		A = I
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hz = base.B2i32(uint32(au) <= uint32(u))
	if uint32(au) <= uint32(u) {
		bw = au
		bx = u
		by = H
		ax = hz
		bz = I
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	switch av - 61 {
	case 0:
		goto cL
	case 1:
		ai = au
		y = u
		z = H
		aj = av
		A = I
		goto e
	default:
	}
	eg = base.B2i32(av != 126)
	if av != 126 {
		bw = eg
		bx = u
		by = H
		ax = av
		bz = I
		goto i
	}
	eh = eg
	ei = av
	goto aE
cL:
	aw = u + 1
	hA = base.B2i32(uint32(au) <= uint32(aw))
	if uint32(au) <= uint32(aw) {
		ai = hA
		y = u
		z = H
		aj = aw
		A = I
		goto e
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	ef = base.B2i32(ee != 62)
	if ee != 62 {
		ai = ef
		y = u
		z = H
		aj = aw
		A = I
		goto e
	}
	bw = ef
	bx = u
	by = H
	ax = aw
	bz = I
	goto i
aF:
	aM = y - 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aM
	hC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	hD = hC & 65471
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(hD)
	ej = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bu = base.B2i32(uint32(aM) <= uint32(ej))
	if uint32(aM) <= uint32(ej) {
		J = aM
		K = y
		v = z
		D = bu
		o = A
		goto c
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	hE = base.B2i32(ek != 10)
	if ek != 10 {
		J = hE
		K = y
		v = z
		D = bu
		o = A
		goto c
	}
	bv = y - 2
	el = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	em = base.B2i32(el != 13)
	if el != 13 {
		J = bv
		K = em
		v = z
		D = bu
		o = A
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bv
	J = bv
	K = em
	v = z
	D = bu
	o = A
	goto c
aG:
	en = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = en + 1
	hG = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hH = 61
	*(*uint8)(unsafe.Add(a, uint32(hG+en))) = uint8(hH)
	eo = 307
	ep = 0
	bA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hI = base.B2i32(eq < bA)
	if eq < bA {
		J = bA
		K = hI
		v = ep
		D = ax
		o = eo
		goto c
	}
	er = bA << 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = er
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bB = er
	bC = hJ
	cJ = ep
	cK = eo
	goto aH
aI:
	hL = m.G1
	if hL == 2 {
		goto cM
	}
	bD = bC
	cM = bB
	cN = 1
cN:
	hT = m.G1
	hU = m.G1
	if hU == 2 {
		goto cO
	}
	es = 0
cP:
	if base.B2i32(hT == 0)|base.B2i32(es == 0) != 0 {
		goto cQ
	}
	eu = bD
cR:
	h3 = m.G1
	if h3 == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	id = m.G1
	if id == 1 {
		e = bB
		f = t
		g = bC
		h = cJ
		i = G
		j = ax
		k = cK
		l = W
		n = 5
		goto a
	}
	cP = ev
	goto aJ
cM:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 12
	hP = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(hP)))
	hQ = *(*int32)(unsafe.Add(a, uint32(cL)))
	hR = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	bD = hQ
	cM = hR
	cN = hS
	goto cN
cT:
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = et
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 4
	h9 = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = bD
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = cM
	*(*int32)(unsafe.Add(a, uint32(cO)+8)) = cN
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + 12
	ev = 0
	goto u
cO:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 4
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	es = h0
	goto cP
cQ:
	et = 0
	m.StepsLeft = c - 1
	h1 = Fn5718(m, bD, cM, cN, et)
	a = m.M
	c = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		goto cT
	}
	eu = h1
	goto cR
cS:
	ev = eu
	goto u
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cP
	goto aL
aM:
	ih = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ii = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ij = 0
	*(*uint8)(unsafe.Add(a, uint32(ih+ii))) = uint8(ij)
	ew = *(*int32)(unsafe.Add(a, uint32(b)+64))
	L = ew
	cQ = ew & 48
	goto aN
aO:
	if cQ == 0 {
		goto cU
	}
cV:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(ay) <= uint32(ak) {
		al = L
		am = t
		aR = ak
		Y = v
		q = ay
		r = W
		goto h
	}
	il = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if il != 58 {
		al = L
		am = t
		aR = ak
		Y = v
		q = ay
		r = W
		goto h
	}
	bE = ak + 1
	if uint32(bE) < uint32(ay) {
		goto cW
	}
cX:
	in = int32(*(*uint8)(unsafe.Add(a, uint32(b)+241)))
	az = base.B2i32(in&1 == 0)
	bF = ak
	bG = 2064
	bH = ay
	aN = bE
	goto aP
cU:
	ex = 0
	ey = base.B2i32(L&1032 == ex) | base.B2i32(t != ex)
	if ey != 0 {
		al = L
		am = t
		aR = ey
		Y = v
		q = D
		r = W
		goto h
	}
	goto cV
cW:
	im = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if im == 58 {
		al = L
		am = t
		aR = ak
		Y = v
		q = ay
		r = bE
		goto h
	}
	goto cX
aQ:
	ez = io
	goto aR
aS:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(d == 6) != 0 {
		goto cY
	}
	eA = bG
cZ:
	is = m.G1
	if is != 0 {
		goto c0
	}
	it = *(*int32)(unsafe.Add(a, uint32(b)+44))
	iu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eB = it
	eC = iu
c1:
	aA = eC
	bI = eA
	aO = eB
	goto aT
cY:
	m.StepsLeft = c - 1
	iq = Fn7679(m, b, L, 2064, 10719)
	a = m.M
	c = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		e = L
		f = az
		g = bF
		h = bG
		i = G
		j = bH
		k = o
		l = aN
		n = 6
		goto a
	}
	eA = iq
	goto cZ
c0:
	eB = bH
	eC = bF
	goto c1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bI
	bJ = base.B2i32(uint32(aO) <= uint32(aA))
	goto aV
aW:
	if bJ != 0 {
		cR = bJ
		goto v
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(b)+240)))
	eD = ix & 64
	if eD != 0 {
		cR = eD
		goto v
	}
	eE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eF = base.B2i32(uint32(eE) < 2)
	if uint32(eE) < 2 {
		eH = eF
		X = aA
		goto a2
	}
	cR = eF
v:
	cS = cR
	goto aX
aY:
	m.StepsLeft = c - 1
	iz = Fn1258(m, b)
	a = m.M
	c = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		e = cS
		f = az
		g = aA
		h = bI
		i = G
		j = aO
		k = o
		l = aN
		n = 7
		goto a
	}
	bK = iz
	goto aZ
a0:
	if bK != 0 {
		aP = bK
		aQ = az
		aC = aA
		goto g
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eG = iC
	goto a1
a3:
	aB = X + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aB
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	iE = base.B2i32(eI != 13)
	if eI != 13 {
		aP = aB
		aQ = iE
		aC = X
		goto g
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cT = base.B2i32(uint32(eJ) <= uint32(aB))
	if uint32(eJ) <= uint32(aB) {
		aP = aB
		aQ = cT
		aC = X
		goto g
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	iF = base.B2i32(eK != 10)
	if eK != 10 {
		aP = iF
		aQ = cT
		aC = X
		goto g
	}
	eL = X + 2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eL
	eM = eL
	eN = cT
	goto a4
a5:
	iH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	iI = *(*int32)(unsafe.Add(a, uint32(b)+156))
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bL = iJ
	bM = iH
	bN = iI
	goto a6
a7:
	iL = m.G1
	if iL == 2 {
		goto c2
	}
	bO = bL
	cV = bM
	cW = bN
c3:
	iT = m.G1
	iU = m.G1
	if iU == 2 {
		goto c4
	}
	eO = 0
c5:
	if base.B2i32(iT == 0)|base.B2i32(eO == 0) != 0 {
		goto c6
	}
	eQ = bO
c7:
	i3 = m.G1
	if i3 == 0 {
		goto c8
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	jd = m.G1
	if jd == 1 {
		e = bL
		f = bM
		g = aC
		h = bN
		i = G
		j = aO
		k = o
		l = aN
		n = 8
		goto a
	}
	aD = eR
	goto a8
c2:
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO - 12
	iP = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(iP)))
	iQ = *(*int32)(unsafe.Add(a, uint32(cU)))
	iR = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	bO = iQ
	cV = iR
	cW = iS
	goto c3
c9:
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = eP
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 + 4
	i9 = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = bO
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = cV
	*(*int32)(unsafe.Add(a, uint32(cX)+8)) = cW
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + 12
	eR = 0
	goto w
c4:
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX - 4
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	eO = i0
	goto c5
c6:
	eP = 0
	m.StepsLeft = c - 1
	i1 = Fn9859(m, bO, cV, cW, eP)
	a = m.M
	c = m.StepsLeft
	i2 = m.G1
	if i2 == 1 {
		goto c9
	}
	eQ = i1
	goto c7
c8:
	eR = eQ
	goto w
a9:
	jf = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = aD
	if aD&1 != 0 {
		goto da
	}
	m.StepsLeft = c - 1
	jg = Fn9868(m, aD)
	a = m.M
	c = m.StepsLeft
	eS = jg
db:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = eS
	m.StepsLeft = c
	return 313
da:
	eS = aD<<8 | 14
	goto db
ba:
	eT = int32(uint32(al) >> 8)
	bP = (G ^ -1 | eT) & 1
	cY = eT
	goto bb
bc:
	if bP != 0 {
		aa = al
		aX = am
		c7 = bP
		N = Y
		ca = cY
		O = o
		goto p
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if 10 < uint32(bR-2) {
		aE = 0
		goto x
	}
	if 3 <= uint32(bR) {
		goto dc
	}
	eU = 2
dd:
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+bR-1))))
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(jl)+uint32(_consts[0]))))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(eV)+uint32(_consts[0]))))
	cZ = jm + (eU + jn)
	if 50 < uint32(cZ) {
		goto j
	}
	if int64(1)<<(uint(base.I64_extend_i32_u(cZ))%64)&1407374883553024 == 0 {
		goto j
	}
	eW = cZ << 3
	eX = int32(*(*int16)(unsafe.Add(a, uint32(eW)+uint32(_consts[1]))))
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(eX)+uint32(_consts[2]))))
	if eV != jo {
		goto j
	}
	m.StepsLeft = c - 1
	jp = Fn12569(m, bQ+1, eX+19465193)
	a = m.M
	c = m.StepsLeft
	if jp == 0 {
		aE = eW + 19464784
		goto x
	}
j:
	aE = 0
x:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eY = base.B2i32(aE == 0)
	if aE == 0 {
		aa = c0
		aX = am
		c7 = eY
		N = Y
		ca = aE
		O = o
		goto p
	}
	aS = c0
	bS = base.B2i32(c0&128 == 0)
	aF = eY
	s = aE
	goto bd
dc:
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+2))))
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(jj)+uint32(_consts[0]))))
	eU = bR + jk
	goto dd
be:
	if bS != 0 {
		Z = aS
		e2 = bS
		e3 = Y
		goto bt
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+241)))
	bT = base.B2i32(jr&1 == 0)
	bU = 8
	goto bf
bg:
	eZ = js
	goto bh
bi:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(d == 9) != 0 {
		goto de
	}
	e0 = bU
df:
	aT = e0
	goto bj
de:
	m.StepsLeft = c - 1
	ju = Fn7679(m, b, aS, 8, 10760)
	a = m.M
	c = m.StepsLeft
	jv = m.G1
	if jv == 1 {
		e = aS
		f = bT
		g = aF
		h = bU
		i = s
		j = q
		k = o
		l = r
		n = 9
		goto a
	}
	e0 = ju
	goto df
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	jx = *(*int32)(unsafe.Add(a, uint32(b)+104))
	jy = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bV = jy
	bW = jx
	goto bl
bm:
	m.StepsLeft = c - 1
	jA = Fn9860(m, bV, bW)
	a = m.M
	c = m.StepsLeft
	jB = m.G1
	if jB == 1 {
		e = bV
		f = bW
		g = aF
		h = aT
		i = s
		j = q
		k = o
		l = r
		n = 10
		goto a
	}
	c1 = jA
	goto bn
bo:
	jD = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = c1
	jE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	jF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bX = jF
	bY = jE
	goto bp
bq:
	m.StepsLeft = c - 1
	jH = Fn9860(m, bX, bY)
	a = m.M
	c = m.StepsLeft
	jI = m.G1
	if jI == 1 {
		e = bX
		f = bY
		g = aF
		h = aT
		i = s
		j = q
		k = o
		l = r
		n = 11
		goto a
	}
	aU = jH
	goto br
bs:
	if aU&1 != 0 {
		goto dg
	}
	m.StepsLeft = c - 1
	jK = Fn9868(m, aU)
	a = m.M
	c = m.StepsLeft
	e1 = jK
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = e1
	jL = int32(*(*int16)(unsafe.Add(a, uint32(s)+2)))
	m.StepsLeft = c
	return jL
dg:
	e1 = aU<<8 | 14
	goto dh
bu:
	jN = int32(*(*int16)(unsafe.Add(a, uint32(s)+6)))
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+241)))
	bZ = base.B2i32(jO&1 == 0)
	aV = jN
	goto bv
bw:
	e4 = jP
	goto bx
by:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(d == 12) != 0 {
		goto di
	}
	e5 = aV
dj:
	aW = e5
	goto bz
di:
	m.StepsLeft = c - 1
	jR = Fn7679(m, b, Z, aV, 10764)
	a = m.M
	c = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		e = Z
		f = bZ
		g = aF
		h = aV
		i = s
		j = q
		k = o
		l = r
		n = 12
		goto a
	}
	e5 = jR
	goto dj
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	if aW&1 != 0 {
		goto dk
	}
dl:
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
	b0 = base.B2i32(e6 != 281)
	aG = e6
	goto bB
dk:
	jU = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	jV = jU | 32
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(jV)
	goto dl
bC:
	if b0 != 0 {
		fe = b0
		b6 = aW
		ff = o
		goto bR
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if e7 != jX {
		jY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+241)))
		b1 = base.B2i32(jY&1 == 0)
		b2 = e7
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	m.StepsLeft = c
	return 284
bE:
	if b1 != 0 {
		e8 = b1
		goto bI
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	b3 = j0
	goto bF
bG:
	m.StepsLeft = c - 1
	Fn7672(m, b, b3, 16855861, 10773)
	a = m.M
	c = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		e = Z
		f = b3
		g = aG
		h = b2
		i = s
		j = q
		k = o
		l = r
		n = 13
		goto a
	}
	goto bH
bJ:
	e9 = 282
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if j4&1 != 0 {
		B = e9
		goto b
	}
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+241)))
	b4 = base.B2i32(j5&1 == 0)
	c2 = e9
	goto bK
bL:
	if b4 != 0 {
		fa = b4
		goto bP
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	b5 = j7
	goto bM
bN:
	m.StepsLeft = c - 1
	Fn7672(m, b, b5, 16855787, 10774)
	a = m.M
	c = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		e = Z
		f = b5
		g = aG
		h = b2
		i = s
		j = q
		k = c2
		l = r
		n = 14
		goto a
	}
	goto bO
bQ:
	fb = 281
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	if kb&1 != 0 {
		goto dm
	}
	fc = fb
dn:
	if Z&32 != 0 {
		goto do
	}
	fd = fc
dp:
	m.StepsLeft = c
	return fd
dm:
	fc = 283
	goto dn
do:
	fd = fb
	goto dp
bS:
	c3 = base.I32_extend16_s(aG)
	if Z&2561 != 0 {
		B = c3
		goto b
	}
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	if aG == fg {
		B = c3
		goto b
	}
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+241)))
	b7 = fg
	b8 = base.B2i32(kd&1 == 0)
	b9 = 1025
	c4 = c3
	goto bT
bU:
	fh = ke
	goto bV
bW:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(d == 15) != 0 {
		goto dq
	}
	fi = b9
dr:
	ki = m.G1
	if ki != 0 {
		goto ds
	}
	kj = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	fj = kj
dt:
	c5 = fj
	c6 = fi
	goto bX
dq:
	m.StepsLeft = c - 1
	kg = Fn7679(m, b, b6, 1025, 10782)
	a = m.M
	c = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		e = b7
		f = b8
		g = b9
		h = b6
		i = s
		j = q
		k = c4
		l = r
		n = 15
		goto a
	}
	fi = kg
	goto dr
ds:
	fj = b7
	goto dt
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c6
	m.StepsLeft = c
	return base.I32_extend16_s(c5)
bZ:
	cb = c7
	goto b0
b1:
	if cb != 0 {
		aY = aa
		fl = aX
		an = cb
		fm = ca
		goto cb
	}
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	P = base.B2i32(aX == 0)
	ab = fk
	E = fk & 256
	goto b2
b3:
	if P != 0 {
		cc = aa
		goto b7
	}
	if E != 0 {
		goto b4
	}
	R = 32
	ad = P
	ae = ab
	S = E
	goto d
b5:
	m.StepsLeft = c - 1
	kp = Fn7679(m, b, aa, 32, 10790)
	a = m.M
	c = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		e = aa
		f = P
		g = ab
		h = N
		i = E
		j = q
		k = O
		l = r
		n = 16
		goto a
	}
	c8 = kp
	goto b6
b8:
	R = 16
	ad = P
	ae = ab
	S = E
	goto d
b9:
	m.StepsLeft = c - 1
	ku = Fn7679(m, b, cc, 16, 10793)
	a = m.M
	c = m.StepsLeft
	kv = m.G1
	if kv == 1 {
		e = cc
		f = P
		g = ab
		h = N
		i = E
		j = q
		k = O
		l = r
		n = 17
		goto a
	}
	c9 = ku
	goto ca
cc:
	ky = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	ac = base.B2i32(aY != 128)
	Q = ky & 256
	goto cd
ce:
	if ac != 0 {
		cd = aY
		goto ci
	}
	if Q != 0 {
		goto cf
	}
	R = 8
	ad = ac
	ae = an
	S = Q
	goto d
cg:
	m.StepsLeft = c - 1
	kB = Fn7679(m, b, 128, 8, 10797)
	a = m.M
	c = m.StepsLeft
	kC = m.G1
	if kC == 1 {
		e = aY
		f = ac
		g = an
		h = N
		i = Q
		j = q
		k = O
		l = r
		n = 18
		goto a
	}
	da = kB
	goto ch
cj:
	R = 2
	ad = ac
	ae = an
	S = Q
	goto d
ck:
	m.StepsLeft = c - 1
	kG = Fn7679(m, b, cd, 2, 10800)
	a = m.M
	c = m.StepsLeft
	kH = m.G1
	if kH == 1 {
		e = cd
		f = ac
		g = an
		h = N
		i = Q
		j = q
		k = O
		l = r
		n = 19
		goto a
	}
	fn = kG
	goto cl
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	kK = *(*int32)(unsafe.Add(a, uint32(b)+156))
	kL = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ce = kL
	cf = kJ
	cg = kK
	goto cn
co:
	kN = m.G1
	if kN == 2 {
		goto du
	}
	ch = ce
	dc = cf
	dd = cg
dv:
	kV = m.G1
	kW = m.G1
	if kW == 2 {
		goto dw
	}
	fo = 0
dx:
	if base.B2i32(kV == 0)|base.B2i32(fo == 0) != 0 {
		goto dy
	}
	fq = ch
dz:
	k5 = m.G1
	if k5 == 0 {
		goto dA
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	lf = m.G1
	if lf == 1 {
		e = ce
		f = cf
		g = cg
		h = N
		i = S
		j = q
		k = O
		l = r
		n = 20
		goto a
	}
	p = fr
	goto cp
du:
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ - 12
	kR = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(kR)))
	kS = *(*int32)(unsafe.Add(a, uint32(db)))
	kT = *(*int32)(unsafe.Add(a, uint32(db)+4))
	kU = *(*int32)(unsafe.Add(a, uint32(db)+8))
	ch = kS
	dc = kT
	dd = kU
	goto dv
dB:
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = fp
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + 4
	lb = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(de))) = ch
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = dc
	*(*int32)(unsafe.Add(a, uint32(de)+8)) = dd
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 12
	fr = 0
	goto y
dw:
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ - 4
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	fo = k2
	goto dx
dy:
	fp = 0
	m.StepsLeft = c - 1
	k3 = Fn9859(m, ch, dc, dd, fp)
	a = m.M
	c = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		goto dB
	}
	fq = k3
	goto dz
dA:
	fr = fq
	goto y
cq:
	lh = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = p
	if p&1 != 0 {
		goto dC
	}
	m.StepsLeft = c - 1
	li = Fn9868(m, p)
	a = m.M
	c = m.StepsLeft
	fs = li
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fs
	if N != 0 {
		goto dE
	}
	aH = O
dF:
	if cs&384 != 0 {
		B = aH
		goto b
	}
	if aH != 307 {
		B = aH
		goto b
	}
	lj = *(*int32)(unsafe.Add(a, uint32(b)+128))
	df = *(*int32)(unsafe.Add(a, uint32(lj)+4))
	if uint32(df) < 2 {
		goto z
	}
	lk = *(*int32)(unsafe.Add(a, uint32(df)+12))
	if lk == 0 {
		goto z
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b+128)))
	dg = *(*int32)(unsafe.Add(a, uint32(fw+4)))
	if 2 <= uint32(dg) {
		goto dG
	}
	fD = dg
dH:
	fE = 0
	if fD != 1 {
		dk = fE
		goto k
	}
	if uint32(p) < 3904 {
		goto A
	}
	if p&14 != 0 {
		goto A
	}
	if 4294967285 < uint32(int32(uint32(p)>>4)-253) {
		dk = fE
		goto k
	}
A:
	lr = *(*int32)(unsafe.Add(a, uint32(b+236)))
	m.StepsLeft = c - 1
	ls = Fn6675(m, p, lr)
	a = m.M
	c = m.StepsLeft
	dl = ls
B:
	if dl != 0 {
		du = aH
		goto C
	}
z:
	dm = 0
	dn = *(*int32)(unsafe.Add(a, uint32(b)+128))
	lt = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(dn)))
	fG = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	if fG == dm {
		goto dI
	}
	do = fF
	dp = lt
	dq = fG
dJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cj = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	if 2 <= uint32(cj) {
		goto dK
	}
	if cj != 1 {
		a0 = do
		a1 = dq
		goto l
	}
	lv = *(*int32)(unsafe.Add(a, uint32(b)+236))
	m.StepsLeft = c - 1
	lw = Fn7879(m, b, p, lv)
	a = m.M
	c = m.StepsLeft
	ck = lw
m:
	if ck != 0 {
		du = aH
		goto C
	}
	cl = 307
	if uint32(p) < 3904 {
		B = cl
		goto b
	}
	if p&14 != 0 {
		B = cl
		goto b
	}
	if uint32(int32(uint32(p)>>4)-253) < 4294967286 {
		B = cl
		goto b
	}
	du = cl
C:
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+241)))
	dv = 1026
	dw = base.B2i32(lB&1 == 0)
	fQ = df
	dx = du
	goto cr
dC:
	fs = p<<8 | 14
	goto dD
dE:
	ft = 311
	if p&14 != 0 {
		goto dL
	}
	fu = 307
dM:
	if uint32(p) <= 174 {
		goto dN
	}
	fv = fu
dO:
	aH = fv
	goto dF
dL:
	fu = ft
	goto dM
dN:
	fv = ft
	goto dO
k:
	dl = dk
	goto B
dP:
	dk = 1
	goto k
dG:
	ll = *(*int32)(unsafe.Add(a, uint32(fw)))
	ci = dg
	aZ = ll
dQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(aZ) < 2 {
		goto D
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	if fx <= 0 {
		goto D
	}
	lm = *(*int32)(unsafe.Add(a, uint32(aZ)))
	dh = lm
	fy = fx
dR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ln = *(*int32)(unsafe.Add(a, uint32(dh)))
	if p == ln {
		goto dS
	}
	fz = fy - 1
	if fz != 0 {
		dh = dh + 4
		fy = fz
		goto dR
	}
D:
	fA = *(*int32)(unsafe.Add(a, uint32(ci+4)))
	if 0 < fA {
		goto dT
	}
dU:
	dj = *(*int32)(unsafe.Add(a, uint32(ci+12)))
	lq = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	if 1 < uint32(dj) {
		ci = dj
		aZ = lq
		goto dQ
	}
	fD = dj
	goto dH
dS:
	dl = 1
	goto B
dT:
	lo = *(*int32)(unsafe.Add(a, uint32(ci)))
	di = 0
	fB = fA
dV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	lp = *(*int32)(unsafe.Add(a, uint32(di+lo)))
	if lp == p {
		goto dP
	}
	fC = fB - 1
	if fC != 0 {
		di = di + 4
		fB = fC
		goto dV
	}
	goto dU
l:
	if uint32(a0) < 2 {
		goto E
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if fJ <= 0 {
		goto E
	}
	lx = *(*int32)(unsafe.Add(a, uint32(a0)))
	dr = lx
	fK = fJ
dW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ly = *(*int32)(unsafe.Add(a, uint32(dr)))
	if p == ly {
		goto dX
	}
	fL = fK - 1
	if fL != 0 {
		dr = dr + 4
		fK = fL
		goto dW
	}
E:
	fM = 0
	if uint32(a1) < 2 {
		dt = fM
		goto n
	}
	fN = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if fN <= 0 {
		dt = fM
		goto n
	}
	lz = *(*int32)(unsafe.Add(a, uint32(a1)))
	ds = 0
	fO = fN
dY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	lA = *(*int32)(unsafe.Add(a, uint32(ds+lz)))
	if lA == p {
		goto dZ
	}
	fP = fO - 1
	if fP != 0 {
		ds = ds + 4
		fO = fP
		goto dY
	}
	ck = 0
	goto m
dI:
	a0 = fF
	a1 = dm
	goto l
dK:
	fH = *(*int32)(unsafe.Add(a, uint32(do)+12))
	if dp != 0 {
		goto d0
	}
	fI = 0
d1:
	if cj != 0 {
		do = fH
		dp = fI
		dq = cj
		goto dJ
	}
	a0 = fH
	a1 = dm
	goto l
d0:
	lu = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	fI = lu
	goto d1
dX:
	ck = 1
	goto m
n:
	ck = dt
	goto m
dZ:
	dt = 1
	goto n
cs:
	if dw != 0 {
		fS = dv
		goto cw
	}
	lD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cm = lD
	goto ct
cu:
	m.StepsLeft = c - 1
	lF = Fn7679(m, b, cm, 1026, 10808)
	a = m.M
	c = m.StepsLeft
	lG = m.G1
	if lG == 1 {
		e = cm
		f = dw
		g = cg
		h = fQ
		i = S
		j = q
		k = dx
		l = r
		n = 21
		goto a
	}
	fR = lF
	goto cv
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fS
	fT = 307
	goto cy
cz:
	m.StepsLeft = c
	return B
}
func Fn2416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, f6, f7, f8, f9, ga, D, gb, gc, gd, ge, gf, gg, gh, gi, gj int32
	var gk, gl, gm, gn, gp, gq, gr, gs, gt, bm, dj, aa, at, aC, ea, bQ int32
	var eb, ec, ed, bR, aD, S, a1, dk, T, U, V, gu, gv, gw, gx, gy int32
	var gz, gA, h, gB, gC, ee, ef, eg, gD, bn, c, am, bS, gE, bT, bU int32
	var gF, eh, gG, gH, f, bV, gI, gJ, d, gK, ei, gL, gM, gN, ej, ek int32
	var el, gO, aE, bW, af, bX, gP, bY, gQ, gR, gS, aF, gT, bZ, gU, em int32
	var en, eo, b0, W, a2, b1, au, gV, dl, gW, gX, b2, X, Z, gY, bo int32
	var ep, gZ, eq, er, dm, b3, g0, g1, g2, dn, g3, do, b4, g4, es, et int32
	var g5, bp, bq, g6, eu, g7, g8, g9, dp, ha, dq, hb, hc, hd, ev, br int32
	var b5, he, ew, ex, b6, hf, ey, ez, dr, ds, dt, hg, eA, eB, b7, b8 int32
	var b9, ca, hh, eC, cb, du, dv, cc, hi, dw, dx, eD, eE, eF, eG, eH int32
	var hj, eI, eJ, eK, bs, an, cd, aG, ag, av, ce, cf, hk, hl, eL, eM int32
	var eN, eO, eP, eQ, hm, cg, aw, dy, e, aH, hn, eR, bt, ch, ho, hp int32
	var a3, hq, hr, hs, ci, ht, hu, hv, dz, dA, hw, eS, bu, bv, hx, eT int32
	var hy, hz, hA, cj, hB, hC, dB, hD, hE, ck, hF, hG, hH, cl, hI, dC int32
	var eU, hJ, dD, eV, eW, hK, eX, eY, eZ, hL, hM, cm, a4, e0, dE, cn int32
	var dF, hN, co, e1, e2, e3, dG, e4, e5, e6, e7, hO, e8, e9, L, dH int32
	var fa, C, E, dI, F, H, g, ax, aI, ay, ah, hP, hQ, cp, hR, cq int32
	var cr, hS, hT, hU, N, fb, hV, hW, fc, cs, ct, hX, fd, fe, dJ, cu int32
	var bw, hY, hZ, h0, bx, h1, ff, fg, h2, h3, fh, cv, dK, i, h4, a5 int32
	var cw, by, h5, h6, fi, fj, bz, dL, bA, ai, aj, h7, cx, h8, h9, ia int32
	var fk, ib, fl, fm, ic, fn, fo, bB, a6, id, ie, cy, ig, ih, ii, cz int32
	var ij, ik, bC, il, im, in, fp, io, ip, cA, bD, aJ, cB, cC, iq, ir int32
	var is, dM, it, fq, iu, iv, iw, aK, ak, aL, P, aM, I, J, ix, fr int32
	var iy, cD, aN, ao, iz, iA, iB, cE, iC, iD, cF, az, iE, iF, iG, fs int32
	var iH, ft, bE, aA, iI, fu, iJ, iK, iL, bF, iM, bG, fv, fw, fx, fy int32
	var dN, aB, iN, fz, iO, bH, iP, iQ, fA, ab, cG, Y, cH, iR, fB, fC int32
	var fD, fE, cI, aO, cJ, iS, iT, iU, cK, ac, iV, bI, fF, iW, fG, fH int32
	var dO, cL, iX, iY, iZ, dP, i0, dQ, aP, i1, fI, i2, fJ, bJ, bK, i3 int32
	var fK, i4, i5, i6, dR, i7, dS, i8, i9, ja, fL, bL, cM, cN, jb, fM int32
	var fN, cO, cP, jc, fO, fP, dT, dU, jd, fQ, fR, cQ, cR, cS, je, fS int32
	var aQ, dV, a7, jf, bM, ap, jg, jh, fT, fU, bN, fV, ji, bO, cT, cU int32
	var jj, jk, jl, dW, dX, cV, dY, dZ, d0, jm, jn, d1, d2, cW, cX, cY int32
	var cZ, jo, c0, c1, jp, jq, jr, aR, aq, aS, aT, aU, aV, aW, aX, js int32
	var d3, fW, fX, c2, c3, c4, d4, c5, c6, c7, c8, c9, da, db, jt, fY int32
	var d5, fZ, f0, ju, f1, a8, ar, aY, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, jv, d6, d7, jw, jx, al, jy, j, k, l, n, o, p int32
	var q, r, s, t, u, v, w, x, y, z, jz, jA, jB, jC, jD, jE int32
	var G, jF, jG, jH int32
	var f2, jI, jJ, ad, ae, jK, f3, f4, jL, as, d8, aZ, dc, dd, d9, de int64
	var df, dg, dh, f5, O, Q, jM, bP, K, a0, di, bk, bl, A, B int64
	R = 0
	f2 = 0
	f6 = m.G1
	if f6 == 2 {
		goto t
	}
	bm = l0
	dj = l1
	aa = l2
	at = l3
	aC = l4
	ea = R
	bQ = R
	eb = R
	ec = R
	ed = R
	bR = R
	aD = R
	S = R
	a1 = R
	dk = R
	ad = f2
	ae = f2
	T = R
	U = R
	V = R
u:
	gu = m.G1
	if gu == 2 {
		goto v
	}
	h = R
w:
	gB = m.G1
	if gB == 0 {
		goto x
	}
	bn = ea
	c = eb
	am = ec
	bS = ed
y:
	gE = m.G1
	if gE == 0 {
		goto z
	}
	bT = bm
	bU = dj
A:
	gF = m.G1
	eh = 0
	if base.B2i32(gF == eh)|base.B2i32(h == eh) != 0 {
		goto B
	}
C:
	gH = m.G1
	if gH == 0 {
		al = bU
		goto b
	}
	f = bT
	bV = bU
D:
	gI = m.G1
	if gI == 0 {
		goto E
	}
	d = dk
F:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(h == 1) != 0 {
		goto G
	}
H:
	gM = m.G1
	if gM == 0 {
		goto I
	}
	aE = bn
	bW = bQ
	af = bS
	bX = bR
J:
	gP = m.G1
	if gP == 0 {
		goto K
	}
	bY = bV
L:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(h == 2) != 0 {
		goto M
	}
N:
	gS = m.G1
	if gS == 0 {
		al = bY
		goto b
	}
	aF = bY
O:
	gT = m.G1
	if gT != 0 {
		goto P
	}
	bZ = base.B2i32(uint32(aE) <= uint32(aF))
Q:
	gU = m.G1
	if gU == 0 {
		goto R
	}
	b0 = aF
	W = aE
	a2 = bW
	b1 = bZ
	au = a1
S:
	gV = m.G1
	if gV == 0 {
		goto T
	}
	b2 = b0
	X = am
	Z = aD
U:
	gY = m.G1
	if gY == 0 {
		goto V
	}
	dm = b2
	b3 = b1
W:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(h == 3) != 0 {
		goto X
	}
	dn = dm
Y:
	g3 = m.G1
	if g3 == 0 {
		br = dn
		b5 = b3
		goto i
	}
	do = dn
	b4 = b3
j:
	g4 = m.G1
	if g4 == 0 {
		goto Z
	}
	bp = do
	bq = b4
aa:
	g6 = m.G1
	if bp != 0 {
		goto ab
	}
	eu = 1
ac:
	if eu != 0 {
		goto ad
	}
	dq = bp
ae:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(h == 5) != 0 {
		goto af
	}
	ev = dq
ag:
	br = ev
	b5 = bq
i:
	he = m.G1
	if br != 0 {
		goto ah
	}
	ew = 1
ai:
	if ew == 0 {
		cb = br
		du = X
		dv = b5
		cc = Z
		goto k
	}
	ex = br
	b6 = b5
aj:
	hf = m.G1
	if hf == 0 {
		goto ak
	}
	ez = ex
	dr = X
	ds = b6
	dt = Z
al:
	hg = m.G1
	if hg == 0 {
		goto am
	}
	eB = ez
an:
	b7 = eB
	b8 = dr
	b9 = ds
	ca = dt
f:
	hh = m.G1
	if hh != 0 {
		goto ao
	}
	eC = 0
ap:
	cb = eC
	du = b8
	dv = b9
	cc = ca
k:
	hi = m.G1
	if hi == 0 {
		goto aq
	}
	dw = cb
	dx = W
	eD = a2
	eE = du
	eF = dv
	eG = cc
	eH = au
ar:
	hj = m.G1
	if hj == 0 {
		goto as
	}
	eI = dw
	eJ = eE
	eK = eF
at:
	bs = eI
	an = aa
	cd = dx
	aG = eD
	ag = eJ
	av = eK
	ce = eG
	cf = eH
au:
	hk = m.G1
	if hk == 0 {
		goto av
	}
	cg = bs
	aw = cd
	dy = af
	e = ce
	aH = cf
aw:
	hn = m.G1
	if hn == 0 {
		goto ax
	}
	bt = cg
	ch = dy
	as = ad
	d8 = ae
ay:
	ho = m.G1
	if ho == 0 {
		goto az
	}
	a3 = ch
	aZ = d8
aA:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(h == 6) != 0 {
		goto aB
	}
	ci = bt
aC:
	ht = m.G1
	if ht == 0 {
		goto aD
	}
	dz = ci
	dA = a3
	dc = aZ
l:
	hw = m.G1
	if hw == 0 {
		goto aE
	}
	bu = dz
	bv = dA
aF:
	hx = m.G1
	if bv != 0 {
		goto aG
	}
	eT = 1
aH:
	if eT == 0 {
		dB = bu
		goto m
	}
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(h == 7) != 0 {
		goto aI
	}
	cj = bu
aJ:
	hB = m.G1
	if hB == 0 {
		goto aK
	}
	dB = cj
m:
	hD = m.G1
	if hD == 0 {
		goto aL
	}
	ck = dB
	dd = dc
aM:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(h == 8) != 0 {
		goto aN
	}
	cl = ck
aO:
	hI = m.G1
	if hI == 0 {
		goto aP
	}
aQ:
	dC = cl
	eU = bv
	d9 = dd
aR:
	hJ = m.G1
	if hJ == 0 {
		goto aS
	}
	eY = dC
	eZ = eU
	de = as
	df = d9
aT:
	hL = m.G1
	if hL == 0 {
		goto aU
	}
	dE = eY
	cn = aG
	dF = eZ
	dg = de
	dh = df
n:
	hN = m.G1
	if hN == 0 {
		goto aV
	}
	e2 = dE
	e3 = dF
aW:
	dG = e2
	e4 = aw
	e5 = cn
	e6 = ag
	e7 = e3
	f5 = dg
	O = dh
aX:
	hO = m.G1
	if hO == 0 {
		goto aY
	}
	e9 = e7
	L = V
aZ:
	dH = f
	fa = dG
	C = an
	E = e4
	dI = e5
	F = e6
	H = e9
	g = av
	ax = S
	aI = aH
	Q = f5
	ay = T
	ah = U
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hP = m.G1
	if hP == 0 {
		goto a1
	}
	cp = fa
a2:
	hR = m.G1
	if hR == 0 {
		goto a3
	}
	cq = dH
	cr = cp
a4:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(h == 9) != 0 {
		goto a5
	}
a6:
	hU = m.G1
	if hU == 0 {
		al = cr
		goto b
	}
	N = cq
	fb = cr
a7:
	hV = m.G1
	if hV == 0 {
		goto a8
	}
	cs = fb
	ct = dI
a9:
	hX = m.G1
	if hX == 0 {
		goto ba
	}
	cu = cs
	bw = ct
bb:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(h == 10) != 0 {
		goto bc
	}
	bx = cu
bd:
	h1 = m.G1
	if h1 == 0 {
		goto be
	}
	ff = bx
	fg = bw
bf:
	h2 = m.G1
	if h2 == 0 {
		goto bg
	}
	cv = ff
	dK = fg
	i = aI
bh:
	h4 = m.G1
	if h4 == 0 {
		goto bi
	}
	bz = cv
	dL = dK
	bA = ax
	ai = ay
	aj = ah
bj:
	h7 = m.G1
	if h7 == 0 {
		goto bk
	}
	cx = dL
bl:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(h == 11) != 0 {
		goto bm
	}
	fk = cx
bn:
	ib = m.G1
	if ib == 0 {
		goto bo
	}
	fn = fk
	fo = bA
bp:
	bB = fn
	a6 = fo
bq:
	id = m.G1
	if id == 0 {
		goto br
	}
	cy = bz
bs:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(h == 12) != 0 {
		goto bt
	}
	cz = cy
bu:
	ij = m.G1
	if ij == 0 {
		goto bv
	}
	cA = cz
	bD = E
	aJ = bB
	cB = F
	cC = a6
	bP = Q
bw:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(h == 13) != 0 {
		goto bx
	}
	dM = cA
by:
	it = m.G1
	if it == 0 {
		goto bz
	}
	aK = dM
	ak = bD
	aL = aJ
	P = cB
	aM = cC
	K = bP
	I = ai
	J = aj
c:
	ix = m.G1
	if ix == 0 {
		goto bA
	}
	cD = aK
	aN = aL
	ao = aM
bB:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(h == 14) != 0 {
		goto bC
	}
	cE = cD
bD:
	iC = m.G1
	if iC == 0 {
		goto bE
	}
	cF = cE
	az = ak
bF:
	iE = m.G1
	if iE == 0 {
		goto bG
	}
	bE = cF
	aA = aN
bH:
	iI = m.G1
	if aA != 0 {
		goto bI
	}
	fu = 1
bJ:
	if fu != 0 {
		goto bK
	}
	fy = N
	dN = bE
	aB = az
bL:
	iN = m.G1
	if iN == 0 {
		goto bM
	}
	ab = fy
	cG = dN
	Y = aB
	cH = aA
g:
	iR = m.G1
	if iR == 0 {
		goto bN
	}
	cI = cG
	aO = cH
	cJ = ao
bO:
	iS = m.G1
	if iS == 0 {
		goto bP
	}
	cK = cI
	ac = P
bQ:
	iV = m.G1
	if iV == 0 {
		goto bR
	}
	dO = cK
	cL = cJ
bS:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(h == 16) != 0 {
		goto bT
	}
	dP = dO
bU:
	i0 = m.G1
	if i0 == 0 {
		bL = dP
		cM = ac
		cN = cL
		goto o
	}
	dQ = dP
	aP = cL
p:
	i1 = m.G1
	if i1 == 0 {
		goto bV
	}
	bJ = dQ
	bK = ac
bW:
	i3 = m.G1
	if bJ != 0 {
		goto bX
	}
	fK = 1
bY:
	if fK != 0 {
		goto bZ
	}
	dS = bJ
b0:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(h == 18) != 0 {
		goto b1
	}
	fL = dS
b2:
	bL = fL
	cM = bK
	cN = aP
o:
	jb = m.G1
	if bL != 0 {
		goto b3
	}
	fM = 1
b4:
	if fM == 0 {
		aQ = bL
		dV = cM
		a7 = cN
		goto q
	}
	fN = bL
	cO = cM
	cP = cN
b5:
	jc = m.G1
	if jc == 0 {
		goto b6
	}
	fP = fN
	dT = cO
	dU = cP
b7:
	jd = m.G1
	if jd == 0 {
		goto b8
	}
	fR = fP
b9:
	cQ = fR
	cR = dT
	cS = dU
h:
	je = m.G1
	if je != 0 {
		goto ca
	}
	fS = 0
cb:
	aQ = fS
	dV = cR
	a7 = cS
q:
	jf = m.G1
	if jf == 0 {
		goto cc
	}
	bO = Y
	cT = aO
	cU = dV
cd:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(h == 19) != 0 {
		goto ce
	}
cf:
	jl = m.G1
	if jl == 0 {
		aR = ab
		aq = aQ
		aS = bO
		aT = cT
		aU = cU
		aV = a7
		a0 = K
		aW = I
		aX = J
		goto d
	}
	dW = ab
	dX = aQ
	cV = bO
	dY = cT
	dZ = cU
	d0 = a7
cg:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(h == 20) != 0 {
		goto ch
	}
ci:
	d1 = dW
	d2 = dX
	cW = cV
	cX = dY
	cY = dZ
	cZ = d0
r:
	jo = m.G1
	if jo == 0 {
		goto cj
	}
	c0 = d1
	c1 = d2
ck:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(h == 21) != 0 {
		goto cl
	}
cm:
	jr = m.G1
	if jr == 0 {
		al = c1
		goto b
	}
	aR = c0
	aq = c1
	aS = cW
	aT = cX
	aU = cY
	aV = cZ
	a0 = K
	aW = I
	aX = J
d:
	js = m.G1
	if js == 0 {
		goto cn
	}
	fW = C
	fX = g
co:
	c2 = aR
	c3 = aq
	c4 = fW
	d4 = aS
	c5 = aT
	c6 = aU
	c7 = fX
	c8 = aV
	c9 = i
	di = a0
	da = aW
	db = aX
s:
	jt = m.G1
	if jt == 0 {
		goto cp
	}
	fZ = d4
	f0 = H
cq:
	ju = m.G1
	if ju != 0 {
		goto cr
	}
	f1 = 0
cs:
	a8 = c2
	ar = f1
	aY = c4
	a9 = fZ
	ba = c5
	bb = c6
	bc = f0
	bd = c7
	be = e
	bf = c8
	bg = c9
	bk = di
	bl = O
	bh = da
	bi = db
	bj = L
e:
	jv = m.G1
	if jv == 0 {
		goto ct
	}
	d6 = a8
	d7 = ar
cu:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(h == 22) != 0 {
		goto cv
	}
cw:
	al = d7
b:
	jy = m.G1
	if jy == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 88
	ga = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = *(*int32)(unsafe.Add(a, uint32(D)))
	gc = *(*int32)(unsafe.Add(a, uint32(D)+8))
	gd = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ge = *(*int32)(unsafe.Add(a, uint32(D)+16))
	gf = *(*int32)(unsafe.Add(a, uint32(D)+20))
	gg = *(*int32)(unsafe.Add(a, uint32(D)+24))
	gh = *(*int32)(unsafe.Add(a, uint32(D)+28))
	gi = *(*int32)(unsafe.Add(a, uint32(D)+32))
	gj = *(*int32)(unsafe.Add(a, uint32(D)+36))
	gk = *(*int32)(unsafe.Add(a, uint32(D)+40))
	gl = *(*int32)(unsafe.Add(a, uint32(D)+44))
	gm = *(*int32)(unsafe.Add(a, uint32(D)+48))
	gn = *(*int32)(unsafe.Add(a, uint32(D)+52))
	gp = *(*int32)(unsafe.Add(a, uint32(D)+56))
	jI = *(*int64)(unsafe.Add(a, uint32(D)+60))
	jJ = *(*int64)(unsafe.Add(a, uint32(D)+68))
	gq = *(*int32)(unsafe.Add(a, uint32(D)+76))
	gr = *(*int32)(unsafe.Add(a, uint32(D)+80))
	gs = *(*int32)(unsafe.Add(a, uint32(D)+84))
	gt = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bm = gb
	dj = gt
	aa = gc
	at = gd
	aC = ge
	ea = gf
	bQ = gg
	eb = gh
	ec = gi
	ed = gj
	bR = gk
	aD = gl
	S = gm
	a1 = gn
	dk = gp
	ad = jI
	ae = jJ
	T = gq
	U = gr
	V = gs
	goto u
a:
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = z
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD + 4
	jE = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(G))) = j
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(G)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(G)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(G)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(G)+56)) = v
	*(*int64)(unsafe.Add(a, uint32(G)+60)) = A
	*(*int64)(unsafe.Add(a, uint32(G)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(G)+76)) = w
	*(*int32)(unsafe.Add(a, uint32(G)+80)) = x
	*(*int32)(unsafe.Add(a, uint32(G)+84)) = y
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH + 88
	m.StepsLeft = b
	return 0
v:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 4
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	h = gA
	goto w
x:
	gC = m.G0
	ee = gC - 96
	m.G0 = ee
	ef = *(*int32)(unsafe.Add(a, uint32(bm)+116))
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(ef)+24)))
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(bm)+70)))
	bn = base.B2i32(uint32(gD) < uint32(eg))
	c = ee
	am = ef
	bS = eg
	goto y
z:
	if bn != 0 {
		f = bm
		bV = dj
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 16947982
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 79308
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 16838833
	bT = c - -64
	bU = 11
	goto A
B:
	m.StepsLeft = b - 1
	Fn2159(m, 11, 16913728, bT)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		j = bT
		k = bU
		l = aa
		n = bn
		o = bQ
		p = am
		q = bS
		r = bR
		s = aD
		t = S
		u = a1
		v = dk
		A = ad
		B = ae
		w = T
		x = U
		y = V
		z = 0
		goto a
	}
	goto C
E:
	gJ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	d = gJ
	goto F
G:
	m.StepsLeft = b - 1
	Fn2343(m, f)
	a = m.M
	b = m.StepsLeft
	ei = 1
	gL = m.G1
	if gL == ei {
		j = f
		k = bV
		l = aa
		n = bn
		o = bQ
		p = am
		q = bS
		r = bR
		s = aD
		t = S
		u = a1
		v = d
		A = ad
		B = ae
		w = T
		x = U
		y = V
		z = ei
		goto a
	}
	goto H
I:
	gN = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(f)+48)))
	ek = gN - ej
	el = *(*int32)(unsafe.Add(a, uint32(f)+40))
	gO = *(*int32)(unsafe.Add(a, uint32(am)+56))
	aE = ej
	bW = ek
	af = el
	bX = base.B2i32(uint32(el-gO) <= uint32(ek))
	goto J
K:
	if bX != 0 {
		aF = bV
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16947982
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 79323
	*(*int32)(unsafe.Add(a, uint32(c))) = 16838833
	bY = 11
	goto L
M:
	m.StepsLeft = b - 1
	Fn2159(m, 11, 16913728, c)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		j = f
		k = bY
		l = aa
		n = aE
		o = bW
		p = am
		q = af
		r = bX
		s = aD
		t = S
		u = a1
		v = d
		A = ad
		B = ae
		w = T
		x = U
		y = V
		z = 2
		goto a
	}
	goto N
P:
	bZ = bX
	goto Q
R:
	if bZ != 0 {
		dw = aF
		dx = aE
		eD = bW
		eE = am
		eF = bZ
		eG = aD
		eH = a1
		goto ar
	}
	em = aE - aF
	en = aF + aa
	if uint32(aE) < uint32(en) {
		goto cy
	}
	eo = aa
cz:
	b0 = base.B2i32(aC == 0)
	W = eo
	a2 = en
	b1 = em
	au = aF + af
	goto S
cy:
	eo = em
	goto cz
T:
	if b0 != 0 {
		ez = b0
		dr = am
		ds = b1
		dt = aD
		goto al
	}
	dl = *(*int32)(unsafe.Add(a, uint32(am)+72))
	gW = *(*int32)(unsafe.Add(a, uint32(dl)+20))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+28)))
	b2 = base.B2i32(gX&4 == 0)
	X = gW
	Z = dl
	goto U
V:
	if b2 != 0 {
		do = b2
		b4 = b1
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	ep = *(*int32)(unsafe.Add(a, uint32(X)+28))
	gZ = base.B2i32(uint32(ep) < uint32(bo))
	if uint32(ep) < uint32(bo) {
		do = gZ
		b4 = bo
		goto j
	}
	eq = *(*int32)(unsafe.Add(a, uint32(X)+104))
	er = base.B2i32(eq == 0)
	if eq == 0 {
		ex = er
		b6 = bo
		goto aj
	}
	dm = er
	b3 = bo
	goto W
X:
	m.StepsLeft = b - 1
	g1 = Fn2265(m, Z)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		j = f
		k = dm
		l = aa
		n = W
		o = a2
		p = X
		q = af
		r = b3
		s = Z
		t = S
		u = au
		v = d
		A = ad
		B = ae
		w = T
		x = U
		y = V
		z = 3
		goto a
	}
	dn = g1
	goto Y
Z:
	es = *(*int32)(unsafe.Add(a, uint32(X)+44))
	if es != 0 {
		cb = es
		du = X
		dv = b4
		cc = Z
		goto k
	}
	et = *(*int32)(unsafe.Add(a, uint32(X)+168))
	g5 = *(*int32)(unsafe.Add(a, uint32(X)+156))
	bp = base.B2i32(uint32(g5) <= uint32(et))
	bq = et
	goto aa
ab:
	eu = g6
	goto ac
ad:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(h == 4) != 0 {
		goto cA
	}
	dp = bp
cB:
	ha = m.G1
	if ha == 0 {
		br = dp
		b5 = bq
		goto i
	}
	dq = dp
	goto ae
cA:
	m.StepsLeft = b - 1
	g8 = Fn2266(m, Z)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		j = f
		k = bp
		l = aa
		n = W
		o = a2
		p = X
		q = af
		r = bq
		s = Z
		t = S
		u = au
		v = d
		A = ad
		B = ae
		w = T
		x = U
		y = V
		z = 4
		goto a
	}
	dp = g8
	goto cB
af:
	m.StepsLeft = b - 1
	hc = Fn2267(m, Z)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		j = f
		k = dq
		l = aa
		n = W
		o = a2
		p = X
		q = af
		r = bq
		s = Z
		t = S
		u = au
		v = d
		A = ad
		B = ae
		w = T
		x = U
		y = V
		z = 5
		goto a
	}
	ev = hc
	goto ag
ah:
	ew = he
	goto ai
ak:
	ey = base.B2i32(W == 0)
	if W == 0 {
		b7 = ey
		b8 = X
		b9 = b6
		ca = Z
		goto f
	}
	base.MemoryCopy(m, au, at, W)
	b7 = ey
	b8 = X
	b9 = b6
	ca = Z
	goto f
am:
	eA = base.B2i32(W == 0)
	if W == 0 {
		b7 = eA
		b8 = dr
		b9 = ds
		ca = dt
		goto f
	}
	base.MemoryCopy(m, at, au, W)
	eB = eA
	goto an
ao:
	eC = b7
	goto ap
aq:
	bs = cb
	an = aa - W
	cd = W
	aG = a2
	ag = 0
	av = at + W
	ce = cc
	cf = au
	goto au
as:
	eI = 0
	eJ = dw - dx
	eK = at
	goto at
av:
	if bs != 0 {
		a8 = f
		ar = bs
		aY = an
		a9 = cd
		ba = aG
		bb = ag
		bc = af
		bd = av
		be = ce
		bf = S
		bg = cf
		bk = ad
		bl = ae
		bh = T
		bi = U
		bj = V
		goto e
	}
	if an == 0 {
		a8 = f
		ar = bs
		aY = an
		a9 = cd
		ba = aG
		bb = ag
		bc = af
		bd = av
		be = ce
		bf = S
		bg = cf
		bk = ad
		bl = ae
		bh = T
		bi = U
		bj = V
		goto e
	}
	hl = *(*int32)(unsafe.Add(a, uint32(d)+40))
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(f)+48)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL+af)))
	eN = 16711935
	eO = base.I32_rotr(eM&eN, int32(8))
	eP = eO | base.I32_rotr(eM, int32(24))&eN
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = eP
	eQ = 4
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	cg = hm & eQ
	aw = eP
	dy = eO
	e = hl - eQ
	aH = eL
	goto aw
ax:
	if cg != 0 {
		eY = cg
		eZ = dy
		de = ad
		df = ae
		goto aT
	}
	jK = int64(*(*uint32)(unsafe.Add(a, uint32(f)+44)))
	f3 = base.I64_extend_i32_u(e)
	f4 = jK + (f3 + (base.I64_extend_i32_u(aH) ^ -1))
	jL = base.I64_div_s(f4, f3)
	eR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bt = eR
	ch = base.B2i32(eR == 0)
	as = jL
	d8 = f4
	goto ay
az:
	if ch != 0 {
		dz = bt
		dA = ch
		dc = d8
		goto l
	}
	hp = *(*int32)(unsafe.Add(a, _consts[3]))
	a3 = hp
	aZ = as << 2
	goto aA
aB:
	m.StepsLeft = b - 1
	hr = m.T0[a3].(func(*base.Module, int32) int32)(m, bt)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		j = f
		k = bt
		l = an
		n = aw
		o = aG
		p = ag
		q = a3
		r = av
		s = e
		t = S
		u = aH
		v = d
		A = as
		B = aZ
		w = T
		x = U
		y = V
		z = 6
		goto a
	}
	ci = hr
	goto aC
aD:
	hu = base.B2i32(base.I64_extend_i32_s(ci) < aZ)
	if base.I64_extend_i32_s(ci) < aZ {
		dz = hu
		dA = a3
		dc = aZ
		goto l
	}
	hv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dC = hv
	eU = a3
	d9 = aZ
	goto aR
aE:
	eS = *(*int32)(unsafe.Add(a, _consts[4]))
	bu = eS
	bv = base.B2i32(eS == 0)
	goto aF
aG:
	eT = hx
	goto aH
aI:
	m.StepsLeft = b - 1
	hz = m.T0[bu].(func(*base.Module, int32) int32)(m, 413)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		j = f
		k = bu
		l = an
		n = aw
		o = aG
		p = ag
		q = bv
		r = av
		s = e
		t = S
		u = aH
		v = d
		A = as
		B = dc
		w = T
		x = U
		y = V
		z = 7
		goto a
	}
	cj = hz
	goto aJ
aK:
	hC = base.B2i32(cj == 0)
	if cj == 0 {
		dB = hC
		goto m
	}
	al = 7
	goto b
aL:
	hE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ck = hE
	dd = as << 3
	goto aM
aN:
	m.StepsLeft = b - 1
	hG = Fn2177(m, ck, dd)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		j = f
		k = ck
		l = an
		n = aw
		o = aG
		p = ag
		q = bv
		r = av
		s = e
		t = S
		u = aH
		v = d
		A = as
		B = dd
		w = T
		x = U
		y = V
		z = 8
		goto a
	}
	cl = hG
	goto aO
aP:
	if cl != 0 {
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = cl
		goto aQ
	}
	al = 7
	goto b
aS:
	dD = base.I32_wrap_i64(as) << 2
	eV = 0
	eW = base.B2i32(dD == eV)
	if eW == eV {
		goto cC
	}
cD:
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	eX = hK | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(eX)
	dE = eX
	cn = eW
	dF = dD
	dg = as
	dh = d9
	goto n
cC:
	base.MemoryFill(m, dC, int32(0), dD)
	goto cD
aU:
	hM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cm = base.I32_div_u_s(ag, e)
	a4 = *(*int32)(unsafe.Add(a, uint32(hM+cm<<2)))
	e0 = base.B2i32(a4 == 0)
	if a4 == 0 {
		dE = cm
		cn = e0
		dF = a4
		dg = de
		dh = df
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = a4
	dG = cm
	e4 = a4
	e5 = e0
	e6 = ag - cm*e
	e7 = a4
	f5 = de
	O = df
	goto aX
aV:
	co = 0
	e1 = base.B2i32(aw == co)
	if aw == co {
		a8 = f
		ar = co
		aY = an
		a9 = aw
		ba = cn
		bb = ag
		bc = e1
		bd = av
		be = e
		bf = S
		bg = aH
		bk = dg
		bl = dh
		bh = T
		bi = U
		bj = V
		goto e
	}
	e2 = co
	e3 = e1
	goto aW
aY:
	if aC != 0 {
		goto cE
	}
	e8 = 2
cF:
	e9 = dG << 2
	L = e8
	goto aZ
cE:
	e8 = 0
	goto cF
a1:
	hQ = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cp = base.B2i32(uint32(E) <= uint32(hQ))
	goto a2
a3:
	if cp != 0 {
		N = dH
		fb = cp
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 16947982
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 79396
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 16838833
	cq = c + 32
	cr = 11
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn2159(m, 11, 16913728, cq)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		j = cq
		k = cr
		l = C
		n = E
		o = dI
		p = F
		q = H
		r = g
		s = e
		t = ax
		u = aI
		v = d
		A = Q
		B = O
		w = ay
		x = ah
		y = L
		z = 9
		goto a
	}
	goto a6
a8:
	hW = *(*int32)(unsafe.Add(a, uint32(N)+12))
	fc = H + hW
	*(*int32)(unsafe.Add(a, uint32(fc))) = E
	cs = fc
	ct = base.B2i32(uint32(F) < uint32(e))
	goto a9
ba:
	if ct != 0 {
		ff = cs
		fg = ct
		goto bf
	}
	fd = *(*int32)(unsafe.Add(a, uint32(cs+4)))
	fe = 0
	dJ = base.B2i32(fd == fe)
	if dJ != fe {
		cu = c + 88
		bw = dJ
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = fd
	c2 = N
	c3 = 0
	c4 = C
	d4 = E
	c5 = dJ
	c6 = F - e
	c7 = g
	c8 = ax
	c9 = aI
	di = Q
	da = ay
	db = ah
	goto s
bc:
	m.StepsLeft = b - 1
	hZ = Fn2613(m, d, E, 0, cu)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		j = N
		k = cu
		l = C
		n = E
		o = bw
		p = F
		q = H
		r = g
		s = e
		t = ax
		u = aI
		v = d
		A = Q
		B = O
		w = ay
		x = ah
		y = L
		z = 10
		goto a
	}
	bx = hZ
	goto bd
be:
	if bx != 0 {
		a8 = N
		ar = bx
		aY = C
		a9 = E
		ba = bw
		bb = F
		bc = H
		bd = g
		be = e
		bf = ax
		bg = aI
		bk = Q
		bl = O
		bh = ay
		bi = ah
		bj = L
		goto e
	}
	c2 = N
	c3 = bx
	c4 = C
	d4 = E
	c5 = bw
	c6 = F - e
	c7 = g
	c8 = ax
	c9 = aI
	di = Q
	da = ay
	db = ah
	goto s
bg:
	h3 = base.B2i32(uint32(e) < uint32(C+F))
	if uint32(e) < uint32(C+F) {
		goto cG
	}
	fh = C
cH:
	cv = aC | F
	dK = h3
	i = fh
	goto bh
cG:
	fh = e - F
	goto cH
bi:
	if cv != 0 {
		aK = cv
		ak = E
		aL = dK
		P = F
		aM = ax
		K = Q
		I = ay
		J = ah
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	cw = *(*int32)(unsafe.Add(a, uint32(a5)+64))
	by = *(*int32)(unsafe.Add(a, uint32(cw)))
	h5 = base.B2i32(by == 0)
	if by == 0 {
		aK = a5
		ak = E
		aL = cw
		P = F
		aM = by
		K = Q
		I = h5
		J = ah
		goto c
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(a5)+228))
	fi = *(*int32)(unsafe.Add(a, uint32(h6)))
	if fi != 0 {
		aK = a5
		ak = E
		aL = cw
		P = F
		aM = by
		K = Q
		I = fi
		J = ah
		goto c
	}
	fj = *(*int32)(unsafe.Add(a, uint32(a5)+232))
	bz = a5
	dL = cw
	bA = by
	ai = fj
	aj = base.B2i32(fj == 0)
	goto bj
bk:
	if aj != 0 {
		bB = dL
		a6 = bA
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 0
	cx = c + 92
	goto bl
bm:
	m.StepsLeft = b - 1
	h9 = Fn2583(m, ai, E, cx)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		j = N
		k = bz
		l = C
		n = E
		o = cx
		p = F
		q = H
		r = g
		s = e
		t = bA
		u = i
		v = d
		A = Q
		B = O
		w = ai
		x = aj
		y = L
		z = 11
		goto a
	}
	fk = h9
	goto bn
bo:
	fl = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if fl != 0 {
		aK = bz
		ak = E
		aL = fl
		P = F
		aM = bA
		K = Q
		I = ai
		J = aj
		goto c
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bz)+64))
	ic = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = fm
	fo = ic
	goto bp
br:
	ie = *(*int32)(unsafe.Add(a, uint32(a6)+48))
	cy = ie
	goto bs
bt:
	m.StepsLeft = b - 1
	ih = m.T0[cy].(func(*base.Module, int32) int32)(m, bB)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		j = N
		k = cy
		l = C
		n = E
		o = bB
		p = F
		q = H
		r = g
		s = e
		t = a6
		u = i
		v = d
		A = Q
		B = O
		w = ai
		x = aj
		y = L
		z = 12
		goto a
	}
	cz = ih
	goto bu
bv:
	ik = base.B2i32(cz&32768 == 0)
	if cz&32768 == 0 {
		aK = ik
		ak = E
		aL = bB
		P = F
		aM = a6
		K = Q
		I = ai
		J = aj
		goto c
	}
	bC = g - 4
	il = base.B2i32(uint32(bC) < uint32(at))
	if uint32(bC) < uint32(at) {
		aK = il
		ak = E
		aL = bC
		P = F
		aM = a6
		K = Q
		I = ai
		J = aj
		goto c
	}
	im = *(*int32)(unsafe.Add(a, uint32(bC)))
	jM = int64(*(*uint32)(unsafe.Add(a, uint32(d)+36)))
	in = *(*int32)(unsafe.Add(a, uint32(d)))
	fp = *(*int32)(unsafe.Add(a, uint32(in)+64))
	io = *(*int32)(unsafe.Add(a, uint32(fp)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)+8))
	cA = fp
	bD = ip
	aJ = bC
	cB = im
	cC = i + 4
	bP = jM * base.I64_extend_i32_u(E-1)
	goto bw
bx:
	m.StepsLeft = b - 1
	ir = m.T0[bD].(func(*base.Module, int32, int32, int32, int64) int32)(m, cA, aJ, cC, bP)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		j = N
		k = cA
		l = C
		n = bD
		o = aJ
		p = cB
		q = H
		r = g
		s = e
		t = cC
		u = i
		v = d
		A = bP
		B = O
		w = ai
		x = aj
		y = L
		z = 13
		goto a
	}
	dM = ir
	goto by
bz:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(g-1))))
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(g-3))))
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(g-2))))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = fq | (iu<<16 | iv<<24 | iw<<8)
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cB
	aR = N
	aq = dM
	aS = bD
	aT = aJ
	aU = 0
	aV = fq
	a0 = bP
	aW = ai
	aX = aj
	goto d
bA:
	fr = *(*int32)(unsafe.Add(a, uint32(d)))
	iy = *(*int32)(unsafe.Add(a, uint32(fr)+220))
	cD = fr
	aN = c + 92
	ao = iy
	goto bB
bC:
	m.StepsLeft = b - 1
	iA = m.T0[ao].(func(*base.Module, int32, int32, int32, int32) int32)(m, cD, ak, aN, L)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		j = N
		k = cD
		l = C
		n = ak
		o = aN
		p = P
		q = H
		r = g
		s = e
		t = ao
		u = i
		v = d
		A = K
		B = O
		w = I
		x = J
		y = L
		z = 14
		goto a
	}
	cE = iA
	goto bD
bE:
	if cE != 0 {
		aR = N
		aq = cE
		aS = ak
		aT = aN
		aU = P
		aV = ao
		a0 = K
		aW = I
		aX = J
		goto d
	}
	iD = *(*int32)(unsafe.Add(a, uint32(c)+92))
	cF = base.B2i32(aC == 0)
	az = iD
	goto bF
bG:
	if cF != 0 {
		ab = N
		cG = cF
		Y = az
		cH = aN
		goto g
	}
	iF = *(*int32)(unsafe.Add(a, uint32(az)+32))
	if iF == 1 {
		goto cI
	}
cJ:
	ft = *(*int32)(unsafe.Add(a, _consts[4]))
	bE = ft
	aA = base.B2i32(ft == 0)
	goto bH
cI:
	iG = *(*int32)(unsafe.Add(a, uint32(az)+8))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(iG))))
	iH = base.B2i32(fs == 0)
	if fs == 0 {
		ab = N
		cG = iH
		Y = az
		cH = aN
		goto g
	}
	goto cJ
bI:
	fu = iI
	goto bJ
bK:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(h == 15) != 0 {
		goto cK
	}
	bF = bE
cL:
	iM = m.G1
	if iM == 0 {
		goto cM
	}
	fw = N
	fx = az
cN:
	fy = fw
	dN = bF
	aB = fx
	goto bL
cK:
	m.StepsLeft = b - 1
	iK = m.T0[bE].(func(*base.Module, int32) int32)(m, 411)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		j = N
		k = bE
		l = C
		n = az
		o = aA
		p = P
		q = H
		r = g
		s = e
		t = ao
		u = i
		v = d
		A = K
		B = O
		w = I
		x = J
		y = L
		z = 15
		goto a
	}
	bF = iK
	goto cL
cM:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if bF != 0 {
		ab = N
		cG = bF
		Y = bG
		cH = aA
		goto g
	}
	fv = base.B2i32(bG == 0)
	if bG == 0 {
		d1 = fv
		d2 = bF
		cW = bG
		cX = aA
		cY = P
		cZ = ao
		goto r
	}
	fw = fv
	fx = bG
	goto cN
bM:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+28)))
	iO = base.B2i32(fz&32 == 0)
	if fz&32 == 0 {
		dW = iO
		dX = dN
		cV = aB
		dY = aA
		dZ = P
		d0 = ao
		goto cg
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	iP = *(*int32)(unsafe.Add(a, uint32(bH)+144))
	*(*int32)(unsafe.Add(a, uint32(bH)+144)) = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(bH)+128))
	fA = iQ - 1
	*(*int32)(unsafe.Add(a, uint32(bH)+128)) = fA
	d1 = bH
	d2 = fA
	cW = aB
	cX = aA
	cY = P
	cZ = ao
	goto r
bN:
	fB = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = 16711935
	fE = base.I32_rotr(fC&fD, int32(8))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = fE | base.I32_rotr(fC, int32(24))&fD
	cI = base.B2i32(aC == 0)
	aO = fB + P + 4
	cJ = fE
	goto bO
bP:
	if cI != 0 {
		fP = cI
		dT = P
		dU = cJ
		goto b7
	}
	iT = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+28)))
	cK = base.B2i32(iU&4 == 0)
	ac = iT
	goto bQ
bR:
	if cK != 0 {
		dQ = cK
		aP = cJ
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	fF = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	iW = base.B2i32(uint32(fF) < uint32(bI))
	if uint32(fF) < uint32(bI) {
		dQ = iW
		aP = bI
		goto p
	}
	fG = *(*int32)(unsafe.Add(a, uint32(ac)+104))
	fH = base.B2i32(fG == 0)
	if fG == 0 {
		fN = fH
		cO = ac
		cP = bI
		goto b5
	}
	dO = fH
	cL = bI
	goto bS
bT:
	m.StepsLeft = b - 1
	iY = Fn2265(m, Y)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		j = ab
		k = dO
		l = C
		n = Y
		o = aO
		p = ac
		q = H
		r = g
		s = e
		t = cL
		u = i
		v = d
		A = K
		B = O
		w = I
		x = J
		y = L
		z = 16
		goto a
	}
	dP = iY
	goto bU
bV:
	fI = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	if fI != 0 {
		aQ = fI
		dV = ac
		a7 = aP
		goto q
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(ac)+156))
	fJ = *(*int32)(unsafe.Add(a, uint32(ac)+168))
	bJ = base.B2i32(uint32(i2) <= uint32(fJ))
	bK = fJ
	goto bW
bX:
	fK = i3
	goto bY
bZ:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(h == 17) != 0 {
		goto cO
	}
	dR = bJ
cP:
	i7 = m.G1
	if i7 == 0 {
		bL = dR
		cM = bK
		cN = aP
		goto o
	}
	dS = dR
	goto b0
cO:
	m.StepsLeft = b - 1
	i5 = Fn2266(m, Y)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		j = ab
		k = bJ
		l = C
		n = Y
		o = aO
		p = bK
		q = H
		r = g
		s = e
		t = aP
		u = i
		v = d
		A = K
		B = O
		w = I
		x = J
		y = L
		z = 17
		goto a
	}
	dR = i5
	goto cP
b1:
	m.StepsLeft = b - 1
	i9 = Fn2267(m, Y)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		j = ab
		k = dS
		l = C
		n = Y
		o = aO
		p = bK
		q = H
		r = g
		s = e
		t = aP
		u = i
		v = d
		A = K
		B = O
		w = I
		x = J
		y = L
		z = 18
		goto a
	}
	fL = i9
	goto b2
b3:
	fM = jb
	goto b4
b6:
	fO = base.B2i32(i == 0)
	if i == 0 {
		cQ = fO
		cR = cO
		cS = cP
		goto h
	}
	base.MemoryCopy(m, aO, g, i)
	cQ = fO
	cR = cO
	cS = cP
	goto h
b8:
	fQ = base.B2i32(i == 0)
	if i == 0 {
		cQ = fQ
		cR = dT
		cS = dU
		goto h
	}
	base.MemoryCopy(m, g, aO, i)
	fR = fQ
	goto b9
ca:
	fS = cQ
	goto cb
cc:
	bM = 0
	ap = *(*int32)(unsafe.Add(a, uint32(c)+92))
	jg = base.B2i32(ap == bM)
	if ap == bM {
		aR = ab
		aq = aQ
		aS = ap
		aT = jg
		aU = bM
		aV = a7
		a0 = K
		aW = I
		aX = J
		goto d
	}
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+28)))
	fT = 0
	fU = base.B2i32(jh&32 == fT)
	if fU != fT {
		bO = ap
		cT = fU
		cU = bM
		goto cd
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	fV = *(*int32)(unsafe.Add(a, uint32(bN)+144))
	*(*int32)(unsafe.Add(a, uint32(bN)+144)) = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = fV
	ji = *(*int32)(unsafe.Add(a, uint32(bN)+128))
	*(*int32)(unsafe.Add(a, uint32(bN)+128)) = ji - 1
	aR = ab
	aq = aQ
	aS = ap
	aT = bN
	aU = bM
	aV = fV
	a0 = K
	aW = I
	aX = J
	goto d
ce:
	m.StepsLeft = b - 1
	Fn2227(m, bO)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		j = ab
		k = aQ
		l = C
		n = bO
		o = cT
		p = cU
		q = H
		r = g
		s = e
		t = a7
		u = i
		v = d
		A = K
		B = O
		w = I
		x = J
		y = L
		z = 19
		goto a
	}
	goto cf
ch:
	m.StepsLeft = b - 1
	Fn2227(m, cV)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		j = dW
		k = dX
		l = C
		n = cV
		o = dY
		p = dZ
		q = H
		r = g
		s = e
		t = d0
		u = i
		v = d
		A = K
		B = O
		w = I
		x = J
		y = L
		z = 20
		goto a
	}
	goto ci
cj:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 16947982
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 79468
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 16838833
	c0 = c + 48
	c1 = 11
	goto ck
cl:
	m.StepsLeft = b - 1
	Fn2159(m, 11, 16913728, c0)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		j = c0
		k = c1
		l = C
		n = cW
		o = cX
		p = cY
		q = H
		r = g
		s = e
		t = cZ
		u = i
		v = d
		A = K
		B = O
		w = I
		x = J
		y = L
		z = 21
		goto a
	}
	goto cm
cn:
	d3 = C - i
	if d3 == 0 {
		al = aq
		goto b
	}
	if aq != 0 {
		a8 = aR
		ar = aq
		aY = d3
		a9 = aS
		ba = aT
		bb = aU
		bc = H
		bd = g
		be = e
		bf = aV
		bg = i
		bk = a0
		bl = O
		bh = aW
		bi = aX
		bj = L
		goto e
	}
	fW = d3
	fX = g + i
	goto co
cp:
	fY = H + 4
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if d5 != 0 {
		dH = c2
		fa = c3
		C = c4
		E = d5
		dI = c5
		F = c6
		H = fY
		g = c7
		ax = c8
		aI = c9
		Q = di
		ay = da
		ah = db
		goto a0
	}
	fZ = d5
	f0 = fY
	goto cq
cr:
	f1 = c3
	goto cs
ct:
	if ar != 0 {
		al = ar
		goto b
	}
	if aY == 0 {
		al = ar
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 16947982
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 79488
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16838833
	d6 = c + 16
	d7 = 11
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn2159(m, 11, 16913728, d6)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		j = d6
		k = d7
		l = aY
		n = a9
		o = ba
		p = bb
		q = bc
		r = bd
		s = be
		t = bf
		u = bg
		v = d
		A = bk
		B = bl
		w = bh
		x = bi
		y = bj
		z = 22
		goto a
	}
	goto cw
cx:
	m.G0 = c + 96
	m.StepsLeft = b
	return al
}
func Fn3041(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bX, bY, bZ, b0, b1, e, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var c, an, ao, aE, aF, aG, aH, aI, aJ, cb, cc, cd, ce, cf, cg, ch int32
	var i, ci, cj, aK, aL, d, aM, O, aN, P, j, k, ck, aO, Q, w int32
	var cl, aP, aQ, aR, aS, aT, aU, x, R, cm, cn, S, co, aV, cp, cq int32
	var ap, cr, aW, T, aX, aY, aZ, a0, a1, aq, E, F, cs, a2, U, y int32
	var ct, a3, a4, a5, a6, a7, a8, z, V, cu, cv, W, cw, cx, a9, cy int32
	var ar, cz, ba, X, bb, bc, bd, be, bf, as, G, H, cA, bg, Y, f int32
	var cB, bh, bi, bj, bk, bl, bm, A, Z, cC, cD, aa, cE, cF, cG, at int32
	var cH, bn, ab, bo, bp, bq, br, bs, au, I, J, cI, cJ, ac, cK, cL int32
	var cM, av, cN, cO, ad, cP, cQ, cR, aw, cS, bt, bu, ax, ay, ae, cT int32
	var bv, bw, az, af, B, bx, g, cU, by, C, aA, n, cV, cW, cX, ag int32
	var cY, bz, cZ, c0, c1, bA, aB, c2, ah, c3, o, c4, bB, c5, bC, ai int32
	var bD, D, aj, bE, c6, c7, ak, c8, c9, da, aC, db, bF, al, bG, bH int32
	var bI, bJ, bK, am, K, L, N, dc, bL, aD, bM, dd, bN, bO, bP, bQ int32
	var bR, bS, bT, de, bU, bV, bW, df, dg, p, q, r, s, t, u, v int32
	var dh, di, dj, dk, dl, dm, h, dn, do, dp int32
	l = 0
	bX = m.G1
	if bX == 2 {
		goto g
	}
	c = l0
	an = l1
	ao = l2
	aE = l
	aF = l
	aG = l
	aH = l
	aI = l
	aJ = l
h:
	cb = m.G1
	if cb == 2 {
		goto i
	}
	i = l
j:
	ci = m.G1
	if ci == 0 {
		goto k
	}
	aL = aE
l:
	d = an
	aM = aL
	O = aF
	aN = aG
	P = aH
	j = aI
	k = aJ
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = m.G1
	if ck == 0 {
		goto n
	}
	Q = aM
	w = aN
o:
	cl = m.G1
	if cl == 0 {
		goto p
	}
	aR = Q
	aS = O
	aT = P
q:
	aU = aR
	x = aS
	R = aT
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = m.G1
	if cm == 0 {
		goto s
	}
	S = aU
t:
	co = m.G1
	aV = 0
	if base.B2i32(co == aV)|base.B2i32(i == aV) != 0 {
		goto u
	}
	ap = S
v:
	cr = m.G1
	if cr == 0 {
		goto w
	}
	aZ = ap
	a0 = x
	a1 = R
x:
	aq = aZ
	E = a0
	F = a1
c:
	cs = m.G1
	if cs == 0 {
		goto y
	}
	U = aq
	y = w
z:
	ct = m.G1
	if ct == 0 {
		goto A
	}
	a5 = U
	a6 = E
	a7 = F
B:
	a8 = a5
	z = a6
	V = a7
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = m.G1
	if cu == 0 {
		goto D
	}
	W = a8
E:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(i == 1) != 0 {
		goto F
	}
	ar = W
G:
	cz = m.G1
	if cz == 0 {
		goto H
	}
	bd = ar
	be = z
	bf = V
I:
	as = bd
	G = be
	H = bf
d:
	cA = m.G1
	if cA == 0 {
		goto J
	}
	Y = as
	f = y
K:
	cB = m.G1
	if cB == 0 {
		goto L
	}
	bj = Y
	bk = G
	bl = H
M:
	bm = bj
	A = bk
	Z = bl
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = m.G1
	if cC == 0 {
		goto O
	}
	aa = bm
P:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(i == 2) != 0 {
		goto Q
	}
	at = aa
R:
	cH = m.G1
	if cH == 0 {
		goto S
	}
	bq = at
	br = A
	bs = Z
T:
	au = bq
	I = br
	J = bs
e:
	cI = m.G1
	if cI == 0 {
		goto U
	}
	ac = au
V:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(i == 3) != 0 {
		goto W
	}
	av = ac
X:
	cN = m.G1
	if cN == 0 {
		goto Y
	}
	ad = av
Z:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(i == 4) != 0 {
		goto aa
	}
	aw = ad
ab:
	cS = m.G1
	if cS == 0 {
		goto ac
	}
	ax = aw
	ay = I
	ae = J
ad:
	cT = m.G1
	if cT == 0 {
		goto ae
	}
	bv = k
af:
	bw = ax
	az = ay
	af = f
	B = ae
	bx = j
	g = bv
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = m.G1
	if cU == 0 {
		goto ah
	}
	C = bw
	aA = az
	n = bx
ai:
	cV = m.G1
	if cV == 0 {
		goto aj
	}
	ag = aA
ak:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(i == 5) != 0 {
		goto al
	}
am:
	c0 = m.G1
	if c0 == 0 {
		goto an
	}
	bA = ag
ao:
	aB = bA
ap:
	c2 = m.G1
	if c2 != 0 {
		goto aq
	}
	ah = base.B2i32(aB&8 == 0)
ar:
	c3 = m.G1
	if c3 == 0 {
		goto as
	}
	bC = ah
	ai = af
	bD = B
at:
	D = bC
	aj = bD
	bE = n
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = m.G1
	if c6 == 0 {
		goto av
	}
	ak = bE
aw:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(i == 6) != 0 {
		goto ax
	}
	aC = ak
ay:
	db = m.G1
	if db == 0 {
		goto az
	}
	bI = D
	bJ = aj
	bK = aC
aA:
	am = bI
	K = ai
	L = bJ
	N = bK
b:
	dc = m.G1
	if dc == 0 {
		goto aB
	}
	bN = am
	bO = g
aC:
	bP = bN
	bQ = K
	bR = L
	bS = N
	bT = bO
aD:
	de = m.G1
	if de == 0 {
		goto aE
	}
aF:
	df = m.G1
	if df == 0 {
		goto aG
	}
f:
	m.StepsLeft = b
	return
g:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 36
	b1 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ca = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = b2
	an = ca
	ao = b3
	aE = b4
	aF = b5
	aG = b6
	aH = b7
	aI = b8
	aJ = b9
	goto h
a:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = v
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = u
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 36
	m.StepsLeft = b
	return
i:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	i = ch
	goto j
k:
	if an == 0 {
		goto f
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aK = cj + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aK
	aL = aK
	goto l
n:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Q = base.B2i32(aO == 0)
	w = aO
	goto o
p:
	if Q != 0 {
		aq = Q
		E = O
		F = P
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	aQ = base.B2i32(aP <= 0)
	if aP <= 0 {
		aq = aQ
		E = O
		F = P
		goto c
	}
	aR = aQ
	aS = w + 8
	aT = 0
	goto q
s:
	cn = *(*int32)(unsafe.Add(a, uint32(x)))
	S = cn
	goto t
u:
	m.StepsLeft = b - 1
	cp = Fn3269(m, c, S)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		p = S
		q = x
		r = w
		s = R
		t = j
		u = k
		v = 0
		goto a
	}
	ap = cp
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(x))) = ap
	aW = x + 16
	T = R + 1
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	aY = base.B2i32(T < aX)
	if T < aX {
		aU = aY
		x = aW
		R = T
		goto r
	}
	aZ = aY
	a0 = aW
	a1 = T
	goto x
y:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	U = base.B2i32(a2 == 0)
	y = a2
	goto z
A:
	if U != 0 {
		as = U
		G = E
		H = F
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	a4 = base.B2i32(a3 <= 0)
	if a3 <= 0 {
		as = a4
		G = E
		H = F
		goto d
	}
	a5 = a4
	a6 = y + 8
	a7 = 0
	goto B
D:
	cv = *(*int32)(unsafe.Add(a, uint32(z)))
	W = cv
	goto E
F:
	m.StepsLeft = b - 1
	cx = Fn3269(m, c, W)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	cy = m.G1
	if cy == a9 {
		p = W
		q = z
		r = y
		s = V
		t = j
		u = k
		v = a9
		goto a
	}
	ar = cx
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(z))) = ar
	ba = z + 16
	X = V + 1
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	bc = base.B2i32(X < bb)
	if X < bb {
		a8 = bc
		z = ba
		V = X
		goto C
	}
	bd = bc
	be = ba
	bf = X
	goto I
J:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+40))
	Y = base.B2i32(bg == 0)
	f = bg
	goto K
L:
	if Y != 0 {
		au = Y
		I = G
		J = H
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	bi = base.B2i32(bh <= 0)
	if bh <= 0 {
		au = bi
		I = G
		J = H
		goto e
	}
	bj = bi
	bk = f + 8
	bl = 0
	goto M
O:
	cD = *(*int32)(unsafe.Add(a, uint32(A)))
	aa = cD
	goto P
Q:
	m.StepsLeft = b - 1
	cF = Fn3269(m, c, aa)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		p = aa
		q = A
		r = f
		s = Z
		t = j
		u = k
		v = 2
		goto a
	}
	at = cF
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(A))) = at
	bn = A + 16
	ab = Z + 1
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	bp = base.B2i32(ab < bo)
	if ab < bo {
		bm = bp
		A = bn
		Z = ab
		goto N
	}
	bq = bp
	br = bn
	bs = ab
	goto T
U:
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ac = cJ
	goto V
W:
	m.StepsLeft = b - 1
	cL = Fn3269(m, c, ac)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		p = ac
		q = I
		r = f
		s = J
		t = j
		u = k
		v = 3
		goto a
	}
	av = cL
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = av
	cO = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ad = cO
	goto Z
aa:
	m.StepsLeft = b - 1
	cQ = Fn3269(m, c, ad)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		p = ad
		q = I
		r = f
		s = J
		t = j
		u = k
		v = 4
		goto a
	}
	aw = cQ
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aw
	bt = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	ax = base.B2i32(bu <= 0)
	ay = bu
	ae = bt
	goto ad
ae:
	if ax != 0 {
		bP = ay
		bQ = f
		bR = ae
		bS = j
		bT = k
		goto aD
	}
	bv = ae + 8
	goto af
ah:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(g)+13)))
	C = az
	aA = by
	n = base.B2i32(by&4 == 0)
	goto ai
aj:
	if n != 0 {
		aB = aA
		goto ap
	}
	cW = *(*int32)(unsafe.Add(a, uint32(g)+44))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	ag = cX
	goto ak
al:
	bz = 1
	m.StepsLeft = b - 1
	Fn3041(m, c, ag, bz)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == bz {
		p = C
		q = ag
		r = af
		s = B
		t = n
		u = g
		v = 5
		goto a
	}
	goto am
an:
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+13)))
	bA = c1
	goto ao
aq:
	ah = aB
	goto ar
as:
	if ah != 0 {
		am = ah
		K = af
		L = B
		N = n
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+32))
	c4 = base.B2i32(o == 0)
	if o == 0 {
		am = c4
		K = o
		L = B
		N = n
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	c5 = base.B2i32(bB <= 0)
	if bB <= 0 {
		am = c5
		K = o
		L = B
		N = n
		goto b
	}
	bC = o + 8
	ai = o
	bD = 0
	goto at
av:
	c7 = *(*int32)(unsafe.Add(a, uint32(D)))
	ak = c7
	goto aw
ax:
	m.StepsLeft = b - 1
	c9 = Fn3269(m, c, ak)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		p = C
		q = D
		r = ai
		s = aj
		t = ak
		u = g
		v = 6
		goto a
	}
	aC = c9
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(D))) = aC
	bF = D + 16
	al = aj + 1
	bG = *(*int32)(unsafe.Add(a, uint32(ai)))
	bH = base.B2i32(al < bG)
	if al < bG {
		D = bF
		aj = al
		bE = bH
		goto au
	}
	bI = bF
	bJ = al
	bK = bH
	goto aA
aB:
	bL = g + 48
	aD = 1
	bM = C - aD
	dd = base.B2i32(aD < C)
	if aD < C {
		bw = dd
		az = bM
		af = K
		B = L
		bx = N
		g = bL
		goto ag
	}
	bN = bM
	bO = bL
	goto aC
aE:
	bU = 0
	bV = base.B2i32(ao == bU)
	if bV == bU {
		goto aH
	}
aI:
	goto aF
aH:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if bW != 0 {
		d = bW
		aM = bV
		O = bP
		aN = bQ
		P = bR
		j = bS
		k = bT
		goto m
	}
	goto aI
aG:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dg - 1
	goto f
}
func Fn3269(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, dy, dz, dA, dB, dC, B, dD, dE, dF, dG, dH, dI, dJ, dK, dL int32
	var dM, bZ, bh, b0, b1, b2, b3, b4, b5, b6, b7, dN, dO, dP, dQ, dR int32
	var dS, dT, g, dU, b8, b9, ca, f, dV, r, c, cb, cc, I, cd, ak int32
	var J, K, dW, ce, dX, dY, dZ, cf, S, aE, Z, d0, bi, aF, al, cg int32
	var ch, ci, aG, d1, cj, aH, bj, d2, ck, cl, aI, L, aa, aJ, y, N int32
	var O, d3, d4, d5, aK, d6, cm, d7, d8, d9, T, aL, aM, ea, cn, eb int32
	var co, cp, aN, bk, ec, cq, ed, ee, aO, bl, ef, cr, eg, eh, P, bm int32
	var U, bn, ei, ej, ek, cs, el, am, ct, cu, cv, cw, em, en, bo, bp int32
	var bq, br, aP, an, x, eo, cx, ep, eq, d, er, es, aQ, et, eu, bs int32
	var ev, ew, ex, z, ey, ez, eA, eB, cy, ao, cz, eC, eD, cA, bt, cB int32
	var bu, eE, eF, eG, eH, eI, aR, eJ, eK, eL, aS, eM, cC, eN, eO, aT int32
	var ap, aq, eP, eQ, eR, ab, eS, bv, eT, ar, bw, eU, cD, eV, eW, cE int32
	var aU, aV, bx, eX, eY, eZ, cF, by, G, aW, aX, e0, e1, e2, as, cG int32
	var cH, aY, Q, cI, bz, e3, bA, cJ, cK, e4, cL, cM, e5, e6, cN, cO int32
	var bB, bC, e7, e8, e9, C, cP, cQ, ac, aZ, at, ad, ae, fa, a0, cR int32
	var fb, fc, a1, bD, fd, fe, cS, ff, fg, au, af, av, fh, fi, fj, cT int32
	var bE, bF, fk, cU, V, cV, bG, aw, ax, cW, ay, az, fl, bH, cX, fm int32
	var aA, cY, fn, cZ, bI, bJ, bK, bL, bM, bN, bO, bP, fo, c0, e, R int32
	var s, t, D, w, u, v, fp, fq, a2, fr, fs, ft, bQ, fu, fv, a3 int32
	var fw, fx, fy, bR, fz, fA, fB, aB, A, fC, c1, fD, c2, fE, fF, fG int32
	var fH, c3, fI, c4, c5, a4, ag, c6, fJ, fK, a5, fL, fM, fN, bS, fO int32
	var c7, a6, c8, c9, da, db, dc, a7, W, X, fP, dd, fQ, de, fR, a8 int32
	var Y, fS, fT, fU, bT, fV, df, a9, ah, fW, dg, fX, dh, di, ba, ai int32
	var dj, fY, fZ, bb, f0, f1, f2, bU, f3, dk, bc, dl, dm, dn, do, dp int32
	var bV, bW, bX, f4, aC, f5, dq, f6, dr, ds, bY, bd, aD, dt, f7, f8 int32
	var be, f9, ga, gb, du, gc, bf, dv, gd, dw, H, ge, dx, bg, gf, h int32
	var i, j, k, l, n, o, p, q, gg, gh, gi, gj, gk, gl, E, gm int32
	var gn, gp int32
	var aj int64
	F = 0
	dy = m.G1
	if dy == 2 {
		goto n
	}
	bZ = l0
	bh = l1
	b0 = F
	b1 = F
	b2 = F
	b3 = F
	b4 = F
	b5 = F
	b6 = F
	b7 = F
o:
	dN = m.G1
	if dN == 2 {
		goto p
	}
	g = F
q:
	dU = m.G1
	if dU == 0 {
		goto r
	}
	ca = b0
	f = b4
s:
	dV = m.G1
	if dV|bh == 0 {
		goto t
	}
	r = bZ
	c = bh
	cb = ca
	cc = b1
	I = b2
	cd = b3
	ak = b5
	J = b6
	K = b7
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = m.G1
	if dW == 0 {
		goto v
	}
	S = cb
	aE = cc
	Z = cd
w:
	d0 = m.G1
	if d0 == 0 {
		goto x
	}
	aI = S
	L = aE
	aa = I
	aJ = Z
	y = ak
	N = J
	O = K
y:
	d3 = m.G1
	if d3 == 0 {
		goto z
	}
	T = r
	aL = aI
	aM = aJ
A:
	ea = m.G1
	if ea == 0 {
		goto B
	}
	aN = aL
	bk = L
C:
	ec = m.G1
	cq = 0
	if base.B2i32(ec == cq)|base.B2i32(g == cq) != 0 {
		goto D
	}
E:
	ee = m.G1
	if ee == 0 {
		H = aN
		goto b
	}
	aO = aN
	bl = bk
F:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(g == 1) != 0 {
		goto G
	}
H:
	eh = m.G1
	if eh == 0 {
		H = aO
		goto b
	}
	P = T
	bm = aO
	U = bl
	bn = aM
g:
	ei = m.G1
	if ei == 0 {
		goto I
	}
	br = bm
	aP = U
	an = aa
	x = bn
J:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(g == 2) != 0 {
		goto K
	}
	d = br
L:
	er = m.G1
	if er == 0 {
		goto M
	}
	aQ = aP
N:
	et = m.G1
	if et == 0 {
		goto O
	}
	bs = P
P:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(g == 3) != 0 {
		goto Q
	}
R:
	ex = m.G1
	if ex == 0 {
		H = d
		goto b
	}
	z = bs
S:
	ey = m.G1
	if ey == 0 {
		goto T
	}
	aR = aQ
U:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(g == 4) != 0 {
		goto V
	}
	aS = an
W:
	eM = m.G1
	if eM == 0 {
		goto X
	}
	aT = aR
	ap = N
	aq = O
Y:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(g == 5) != 0 {
		goto Z
	}
	ab = aT
aa:
	eS = m.G1
	if eS != 0 {
		goto ab
	}
	bv = base.B2i32(ab != aS)
ac:
	eT = m.G1
	if eT == 0 {
		goto ad
	}
	aU = z
	aV = bv
	bx = ap
ae:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(g == 6) != 0 {
		goto af
	}
	cF = d
ag:
	by = aU
	G = cF
	aW = aV
	aX = bx
h:
	e0 = m.G1
	if e0 == 0 {
		goto ah
	}
	bB = by
	bC = ab
ai:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(g == 7) != 0 {
		goto aj
	}
ak:
	e9 = m.G1
	if e9 == 0 {
		bg = G
		goto d
	}
	C = bB
	cP = G
	cQ = bC
	ac = aW
	aZ = x
	at = y
	ad = aX
	ae = aq
al:
	fa = m.G1
	if fa == 0 {
		goto am
	}
	a1 = cP
	bD = cQ
an:
	fd = m.G1
	if fd == 0 {
		goto ao
	}
	au = a1
	af = bD
	av = aZ
ap:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(g == 8) != 0 {
		goto aq
	}
ar:
	fj = m.G1
	if fj == 0 {
		goto as
	}
	cT = au
	bE = af
	bF = av
at:
	fk = m.G1
	if fk == 0 {
		goto au
	}
	V = C
	cV = cT
	bG = bE
	aw = ac
	ax = bF
	cW = at
	ay = ad
	az = ae
av:
	fl = m.G1
	if fl == 0 {
		goto aw
	}
	bI = V
	bJ = cV
	bK = bG
	bL = aw
	bM = ax
	bN = cW
	bO = ay
	bP = az
i:
	fo = m.G1
	if fo != 0 {
		goto ax
	}
	c0 = c + 4
ay:
	e = bI
	R = bJ
	s = bK
	t = bL
	D = bM
	w = c0
	u = bO
	v = bP
c:
	fp = m.G1
	if fp == 0 {
		goto az
	}
	a2 = R
aA:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(g == 9) != 0 {
		goto aB
	}
	bQ = a2
aC:
	fu = m.G1
	if fu == 0 {
		goto aD
	}
	a3 = bQ
aE:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(g == 10) != 0 {
		goto aF
	}
	bR = a3
aG:
	fz = m.G1
	if fz == 0 {
		goto aH
	}
	aB = bR
	A = D
aI:
	fC = m.G1
	if aB != 0 {
		goto aJ
	}
	c1 = 1
aK:
	if c1 != 0 {
		goto aL
	}
aM:
	fG = m.G1
	if fG == 0 {
		goto aN
	}
	c4 = aB
	c5 = s
aO:
	a4 = c4
	ag = c5
	c6 = t
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fJ = m.G1
	if fJ == 0 {
		goto aQ
	}
	a5 = c6
aR:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(g == 12) != 0 {
		goto aS
	}
	bS = a5
aT:
	fO = m.G1
	if fO == 0 {
		goto aU
	}
	da = a4
	db = ag
	dc = bS
aV:
	a7 = da
	W = db
	X = dc
e:
	fP = m.G1
	if fP == 0 {
		goto aW
	}
	a8 = a7
	Y = w
aX:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(g == 13) != 0 {
		goto aY
	}
	bT = a8
aZ:
	fV = m.G1
	if fV == 0 {
		goto a0
	}
	a9 = bT
	ah = A
a1:
	fW = m.G1
	if fW == 0 {
		goto a2
	}
	dh = a9
	di = W
a3:
	ba = dh
	ai = di
	dj = X
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fY = m.G1
	if fY == 0 {
		goto a5
	}
	bb = dj
a6:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(g == 14) != 0 {
		goto a7
	}
	bU = bb
a8:
	f3 = m.G1
	if f3 == 0 {
		goto a9
	}
	dn = ba
	do = ai
	dp = bU
ba:
	bV = dn
	bW = do
	bX = dp
j:
	f4 = m.G1
	if f4 == 0 {
		goto bb
	}
	dr = bV
	ds = bW
	bY = ah
bc:
	bd = dr
	aD = ds
	dt = bX
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f7 = m.G1
	if f7 == 0 {
		goto be
	}
	be = dt
bf:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(g == 15) != 0 {
		goto bg
	}
	du = be
bh:
	gc = m.G1
	if gc == 0 {
		goto bi
	}
	dw = bd
bj:
	H = dw
b:
	ge = m.G1
	if ge != 0 {
		goto bk
	}
	dx = c
bl:
	bg = dx
d:
	gf = m.G1
	if gf == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 40
	dC = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(B)))
	dE = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(B)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(B)+20))
	dI = *(*int32)(unsafe.Add(a, uint32(B)+24))
	dJ = *(*int32)(unsafe.Add(a, uint32(B)+28))
	dK = *(*int32)(unsafe.Add(a, uint32(B)+32))
	dL = *(*int32)(unsafe.Add(a, uint32(B)+36))
	dM = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bZ = dD
	bh = dM
	b0 = dE
	b1 = dF
	b2 = dG
	b3 = dH
	b4 = dI
	b5 = dJ
	b6 = dK
	b7 = dL
	goto o
a:
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = q
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 4
	gl = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = p
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 40
	m.StepsLeft = b
	return 0
p:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	g = dT
	goto q
r:
	b8 = m.G0
	b9 = b8 + -64
	m.G0 = b9
	ca = b8
	f = b9
	goto s
t:
	bg = 0
	goto d
v:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ce&3 == 0 {
		goto k
	}
	dX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if dX != dY {
		goto k
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dZ
k:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	S = ce
	aE = cf
	Z = base.B2i32(cf == 179)
	goto w
x:
	if Z != 0 {
		C = r
		cP = S
		cQ = aE
		ac = I
		aZ = Z
		at = ak
		ad = J
		ae = K
		goto al
	}
	bi = aE - 168
	switch bi {
	case 0:
	case 1:
		V = r
		cV = S
		bG = bi
		aw = I
		ax = Z
		cW = ak
		ay = J
		az = K
		goto av
	default:
		bI = r
		bJ = S
		bK = bi
		bL = I
		bM = Z
		bN = ak
		bO = J
		bP = K
		goto i
	}
	aF = c + 4
	al = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ch = base.B2i32(al != cg)
	if al != cg {
		e = r
		R = S
		s = ch
		t = I
		D = al
		w = aF
		u = J
		v = K
		goto c
	}
	ci = S & 32
	if ci != 0 {
		e = r
		R = ci
		s = ch
		t = I
		D = al
		w = aF
		u = J
		v = K
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r)+20))
	d1 = base.B2i32(aG == 0)
	if aG == 0 {
		e = r
		R = d1
		s = aG
		t = I
		D = al
		w = aF
		u = J
		v = K
		goto c
	}
	cj = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+cj<<4+8)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if bj == 176 {
		goto bn
	}
	ck = bj
bo:
	cl = ck & 255
	aI = cl
	L = aH
	aa = bj
	aJ = aH
	y = aF
	N = cj
	O = base.B2i32(cl == 177)
	goto y
bn:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+2)))
	ck = d2
	goto bo
z:
	if O == 0 {
		goto bp
	}
	aK = aJ
bq:
	d6 = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = base.B2i32(cm < 2)
	if cm < 2 {
		P = r
		bm = d7
		U = L
		bn = aK
		goto g
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+5)))
	d9 = *(*int32)(unsafe.Add(a, uint32(r)))
	T = d9
	aL = base.B2i32(d8&16 == 0)
	aM = aK
	goto A
bp:
	d4 = base.B2i32(aI != 139)
	if aI != 139 {
		P = r
		bm = d4
		U = L
		bn = aJ
		goto g
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(L)+20))
	aK = d5
	goto bq
B:
	if aL != 0 {
		aO = aL
		bl = L
		goto F
	}
	cn = *(*int32)(unsafe.Add(a, uint32(T)+40))
	if cn != 0 {
		H = cn
		goto b
	}
	eb = *(*int32)(unsafe.Add(a, uint32(L)+20))
	co = *(*int32)(unsafe.Add(a, uint32(eb)+20))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cp
	aN = co
	bk = cp
	goto C
D:
	m.StepsLeft = b - 1
	Fn2234(m, T, 16906625, f)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		h = T
		i = aN
		j = bk
		k = aa
		l = aM
		n = y
		o = N
		p = O
		q = 0
		goto a
	}
	goto E
G:
	m.StepsLeft = b - 1
	Fn2234(m, T, 16899237, 0)
	a = m.M
	b = m.StepsLeft
	cr = 1
	eg = m.G1
	if eg == cr {
		h = T
		i = aO
		j = bl
		k = aa
		l = aM
		n = y
		o = N
		p = O
		q = cr
		goto a
	}
	goto H
I:
	ej = *(*int32)(unsafe.Add(a, uint32(P)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	cs = *(*int32)(unsafe.Add(a, uint32(P)+12))
	el = base.B2i32(cs == 0)
	if cs == 0 {
		bo = el
		bp = U
		bq = aa
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ct = base.B2i32(aa != 168)
	if ct == 0 {
		goto br
	}
	cw = ct
bs:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = aj
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aj
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aj
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = aj
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aj
	em = 65437
	*(*uint16)(unsafe.Add(a, uint32(f)+40)) = uint16(em)
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = am
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = U
	en = 179
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(en)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 262144
	bo = am
	bp = f + 8
	bq = cw
l:
	br = bo
	aP = bp
	an = bq
	x = ek
	goto J
br:
	cu = *(*int32)(unsafe.Add(a, uint32(U)+28))
	cv = base.B2i32(cu == am)
	if cu == am {
		bo = am
		bp = U
		bq = cv
		goto l
	}
	cw = cv
	goto bs
K:
	cx = 0
	m.StepsLeft = b - 1
	ep = Fn2993(m, x, aP, cx, cx)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		h = P
		i = br
		j = aP
		k = an
		l = x
		n = y
		o = N
		p = O
		q = 2
		goto a
	}
	d = ep
	goto L
M:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(x)+83)))
	aQ = base.B2i32(es == 0)
	goto N
O:
	if aQ != 0 {
		z = P
		goto S
	}
	eu = base.B2i32(d == 0)
	if d == 0 {
		H = d
		goto b
	}
	bs = eu
	goto P
Q:
	m.StepsLeft = b - 1
	Fn2166(m, x, d)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		h = bs
		i = d
		j = aQ
		k = an
		l = x
		n = y
		o = N
		p = O
		q = 3
		goto a
	}
	goto R
T:
	ez = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if ez != 0 {
		goto bt
	}
bu:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if eB == 171 {
		goto bv
	}
bw:
	eI = *(*int32)(unsafe.Add(a, uint32(z)))
	aR = eI
	goto U
bt:
	eA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = eA | 2097152
	goto bu
bv:
	cy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cy&532480 == 0 {
		bu = d
		goto m
	}
	ao = d
	cz = cy
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cz&524288 != 0 {
		goto by
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if eD != 114 {
		bu = ao
		goto m
	}
	cA = ao + 12
bz:
	bt = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if cB&532480 != 0 {
		ao = bt
		cz = cB
		goto bx
	}
	bu = bt
m:
	eE = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+4)))
	eG = 156
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(eG)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.B2i32(eF == 0)
	eH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = eH | 2048
	goto bw
by:
	eC = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	cA = eC + 8
	goto bz
V:
	m.StepsLeft = b - 1
	eK = Fn2437(m, aR, d)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		h = z
		i = d
		j = aR
		k = an
		l = x
		n = y
		o = N
		p = O
		q = 4
		goto a
	}
	aS = eK
	goto W
X:
	cC = *(*int32)(unsafe.Add(a, uint32(z)+24))
	eN = *(*int32)(unsafe.Add(a, uint32(cC+N<<4+8)))
	eO = *(*int32)(unsafe.Add(a, uint32(z)))
	aT = eO
	ap = eN
	aq = cC
	goto Y
Z:
	m.StepsLeft = b - 1
	eQ = Fn2437(m, aT, ap)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		h = z
		i = d
		j = aT
		k = aS
		l = x
		n = y
		o = ap
		p = aq
		q = 5
		goto a
	}
	ab = eQ
	goto aa
ab:
	bv = aS
	goto ac
ad:
	if bv == 0 {
		goto bA
	}
	cD = ap
bB:
	eV = *(*int32)(unsafe.Add(a, uint32(z)))
	if ab != 0 {
		goto bC
	}
	cE = 19320333
bD:
	aU = cE
	aV = eV
	bx = cD
	goto ae
bA:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bw = base.B2i32(ar == 114)
	if ar == 114 {
		by = z
		G = d
		aW = ar
		aX = bw
		goto h
	}
	eU = base.B2i32(ar == 168)
	if ar == 168 {
		by = z
		G = d
		aW = eU
		aX = bw
		goto h
	}
	cD = bw
	goto bB
bC:
	eW = *(*int32)(unsafe.Add(a, uint32(ab)))
	cE = eW
	goto bD
af:
	m.StepsLeft = b - 1
	eY = Fn3246(m, aV, d, aU)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		h = aU
		i = d
		j = ab
		k = aV
		l = x
		n = y
		o = bx
		p = aq
		q = 6
		goto a
	}
	cF = eY
	goto ag
ah:
	e1 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = e1 & -513
	e2 = *(*int32)(unsafe.Add(a, uint32(y)))
	as = e2 & 3
	cG = 0
	cH = base.B2i32(as == cG)
	if cH == cG {
		goto bE
	}
	cO = cH
bF:
	bB = as
	bC = cO
	goto ai
bE:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if G != 0 {
		goto bG
	}
bH:
	cO = aY
	goto bF
bG:
	Q = G
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+36)) = aY
	cI = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = cI | as
	if cI&4096 != 0 {
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if bz == 0 {
		goto f
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if e3 <= 0 {
		goto f
	}
	bA = 8
	cJ = bz
	cK = 0
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bA+cJ)))
	m.StepsLeft = b - 1
	Fn3092(m, e4, aY, as)
	a = m.M
	b = m.StepsLeft
	cL = cK + 1
	cM = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	e5 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if cL < e5 {
		bA = bA + 16
		cJ = cM
		cK = cL
		goto bJ
	}
f:
	e6 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	m.StepsLeft = b - 1
	Fn3092(m, e6, aY, as)
	a = m.M
	b = m.StepsLeft
	cN = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if cN != 0 {
		Q = cN
		goto bI
	}
	goto bH
aj:
	m.StepsLeft = b - 1
	Fn2166(m, x, c)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		h = bB
		i = G
		j = bC
		k = aW
		l = x
		n = y
		o = aX
		p = aq
		q = 7
		goto a
	}
	goto ak
am:
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fb = base.B2i32(a0 != cR)
	if a0 != cR {
		bI = C
		bJ = fb
		bK = a0
		bL = ac
		bM = aZ
		bN = at
		bO = ad
		bP = ae
		goto i
	}
	fc = *(*int32)(unsafe.Add(a, uint32(C)+20))
	a1 = fc
	bD = a0
	goto an
ao:
	if a1 != 0 {
		cT = a1
		bE = bD
		bF = aZ
		goto at
	}
	fe = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cS
	ff = *(*int32)(unsafe.Add(a, uint32(C)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	au = cS
	af = fe
	av = fg
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn2166(m, av, c)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		h = C
		i = au
		j = af
		k = ac
		l = av
		n = at
		o = ad
		p = ae
		q = 8
		goto a
	}
	goto ar
as:
	if af != 0 {
		r = C
		c = af
		cb = au
		cc = af
		I = ac
		cd = av
		ak = at
		J = ad
		K = ae
		goto u
	}
	bg = au
	goto d
au:
	cU = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cU
	e = C
	R = cU
	s = bE
	t = ac
	D = bF
	w = c + 4
	u = ad
	v = ae
	goto c
aw:
	bH = c + 4
	cX = *(*int32)(unsafe.Add(a, uint32(V)+20))
	fm = base.B2i32(cX == 0)
	if cX == 0 {
		e = V
		R = fm
		s = bG
		t = aw
		D = ax
		w = bH
		u = ay
		v = az
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cY = *(*int32)(unsafe.Add(a, uint32(V)+16))
	fn = base.B2i32(aA < cY)
	if aA < cY {
		e = V
		R = fn
		s = aA
		t = aw
		D = ax
		w = bH
		u = ay
		v = az
		goto c
	}
	cZ = aA - 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(cZ)
	e = V
	R = cZ
	s = aA
	t = aw
	D = ax
	w = bH
	u = ay
	v = az
	goto c
ax:
	c0 = bN
	goto ay
az:
	fq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = fq
	goto aA
aB:
	m.StepsLeft = b - 1
	fs = Fn3269(m, e, a2)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		h = e
		i = a2
		j = s
		k = t
		l = D
		n = w
		o = u
		p = v
		q = 9
		goto a
	}
	bQ = fs
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bQ
	fv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a3 = fv
	goto aE
aF:
	m.StepsLeft = b - 1
	fx = Fn3269(m, e, a3)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		h = e
		i = a3
		j = s
		k = t
		l = D
		n = w
		o = u
		p = v
		q = 10
		goto a
	}
	bR = fx
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bR
	fA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	aB = base.B2i32(fB&16 == 0)
	A = fA
	goto aI
aJ:
	c1 = fC
	goto aK
aL:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(g == 11) != 0 {
		goto bK
	}
bL:
	fF = m.G1
	if fF == 0 {
		a7 = aB
		W = s
		X = t
		goto e
	}
	goto aM
bK:
	c2 = 1
	m.StepsLeft = b - 1
	Fn3041(m, e, A, c2)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == c2 {
		h = e
		i = aB
		j = s
		k = t
		l = A
		n = w
		o = u
		p = v
		q = 11
		goto a
	}
	goto bL
aN:
	fH = base.B2i32(A == 0)
	if A == 0 {
		a7 = fH
		W = s
		X = t
		goto e
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(A)))
	fI = base.B2i32(c3 <= 0)
	if c3 <= 0 {
		a7 = fI
		W = s
		X = t
		goto e
	}
	c4 = 0
	c5 = A + 8
	goto aO
aQ:
	fK = *(*int32)(unsafe.Add(a, uint32(ag)))
	a5 = fK
	goto aR
aS:
	m.StepsLeft = b - 1
	fM = Fn3269(m, e, a5)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		h = e
		i = a4
		j = ag
		k = a5
		l = A
		n = w
		o = u
		p = v
		q = 12
		goto a
	}
	bS = fM
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(ag))) = bS
	c7 = ag + 16
	a6 = a4 + 1
	c8 = *(*int32)(unsafe.Add(a, uint32(A)))
	c9 = base.B2i32(a6 < c8)
	if a6 < c8 {
		a4 = a6
		ag = c7
		c6 = c9
		goto aP
	}
	da = a6
	db = c7
	dc = c9
	goto aV
aW:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(w)+3)))
	fQ = base.B2i32(dd&1 == 0)
	if dd&1 == 0 {
		H = fQ
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fR = *(*int32)(unsafe.Add(a, uint32(de)+40))
	a8 = fR
	Y = de
	goto aX
aY:
	m.StepsLeft = b - 1
	fT = Fn3269(m, e, a8)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		h = e
		i = a8
		j = W
		k = X
		l = A
		n = Y
		o = u
		p = v
		q = 13
		goto a
	}
	bT = fT
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(Y)+40)) = bT
	df = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	a9 = base.B2i32(df == 0)
	ah = df
	goto a1
a2:
	if a9 != 0 {
		bV = a9
		bW = W
		bX = X
		goto j
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ah)))
	fX = base.B2i32(dg <= 0)
	if dg <= 0 {
		bV = fX
		bW = W
		bX = X
		goto j
	}
	dh = 0
	di = ah + 8
	goto a3
a5:
	fZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	bb = fZ
	goto a6
a7:
	m.StepsLeft = b - 1
	f1 = Fn3269(m, e, bb)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		h = e
		i = ba
		j = ai
		k = bb
		l = ah
		n = Y
		o = u
		p = v
		q = 14
		goto a
	}
	bU = f1
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(ai))) = bU
	dk = ai + 16
	bc = ba + 1
	dl = *(*int32)(unsafe.Add(a, uint32(ah)))
	dm = base.B2i32(bc < dl)
	if bc < dl {
		ba = bc
		ai = dk
		dj = dm
		goto a4
	}
	dn = bc
	do = dk
	dp = dm
	goto ba
bb:
	aC = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	f5 = base.B2i32(aC == 0)
	if aC == 0 {
		H = f5
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aC)))
	f6 = base.B2i32(dq <= 0)
	if dq <= 0 {
		H = f6
		goto b
	}
	dr = 0
	ds = aC + 8
	bY = aC
	goto bc
be:
	f8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	be = f8
	goto bf
bg:
	m.StepsLeft = b - 1
	ga = Fn3269(m, e, be)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		h = e
		i = bd
		j = aD
		k = be
		l = bY
		n = Y
		o = u
		p = v
		q = 15
		goto a
	}
	du = ga
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(aD))) = du
	bf = bd + 1
	dv = *(*int32)(unsafe.Add(a, uint32(bY)))
	gd = base.B2i32(bf < dv)
	if bf < dv {
		bd = bf
		aD = aD + 16
		dt = gd
		goto bd
	}
	dw = bf
	goto bj
bk:
	dx = H
	goto bl
bm:
	m.G0 = f - -64
	m.StepsLeft = b
	return bg
}
func Fn3449(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, fy, fz, fA, fB, fC, C, fD, fE, fF, fG, fH, fI, fJ, fK, fL int32
	var fM, fN, fO, y, c4, cf, c5, c6, c7, c8, c9, da, aD, aE, db, fP int32
	var fQ, fR, fS, fT, fU, fV, aF, fW, fX, X, cg, bh, ch, dc, bi, ci int32
	var dd, de, df, fY, dg, dh, fZ, cj, f0, bj, ck, Y, g, Z, aa, aG int32
	var aH, aI, f1, cl, f2, di, dj, dk, dl, bk, cm, f3, dm, f4, f5, cn int32
	var f6, dn, co, bl, f7, f8, aJ, f9, do, ga, gb, dp, dq, gc, dr, aK int32
	var ap, gd, bm, ge, ds, gf, gg, ab, gh, bn, gi, gj, gk, dt, gl, aL int32
	var gm, gn, gp, cp, gq, du, dv, gr, dw, dx, dy, dz, bo, bp, bq, ac int32
	var gs, cq, gt, dA, dB, e, dC, dD, aM, c, aN, aO, x, aq, d, ad int32
	var T, f, gu, dE, aP, br, gv, aQ, gw, gx, gy, dF, gz, cr, dG, cs int32
	var aR, gA, gB, aS, gC, gD, gE, gF, h, gG, dH, gH, dI, bs, dJ, dK int32
	var dL, dM, ar, dN, bt, ct, cu, cv, gI, dO, dP, ae, bu, dQ, aT, cw int32
	var gJ, gK, bv, gL, dR, bw, bx, gM, dS, gN, gO, gP, gQ, dT, dU, gR int32
	var dV, aU, cx, gS, dW, by, dX, dY, dZ, d0, d1, aV, aW, as, af, gT int32
	var gU, aX, gV, at, gW, gX, D, gY, d2, au, gZ, av, g0, bz, d3, bA int32
	var ag, d4, g1, bB, bC, g2, d5, g3, g4, d6, g5, g6, d7, g7, g8, aY int32
	var g9, ha, cy, d8, bD, d9, hb, ea, eb, ec, cz, bE, bF, bG, bH, bI int32
	var cA, cB, bJ, aZ, aw, cC, hc, hd, he, a0, ed, a1, ee, ef, bK, ah int32
	var eg, hf, bL, hg, eh, hh, hi, ei, hj, hk, ej, hl, hm, a2, hn, cD int32
	var ek, bM, el, ho, em, en, cE, cF, cG, hp, cH, eo, ep, eq, er, es int32
	var et, eu, ev, ew, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, hq int32
	var ex, hr, ey, ax, ez, i, a3, a4, a5, hs, eA, ay, bN, ht, eB, eC int32
	var eD, eE, cT, eF, U, R, eG, eH, cU, hu, eI, eJ, eK, cV, bO, V int32
	var S, hv, hw, hx, bP, hy, hz, hA, hB, eL, bQ, hC, cW, ai, hD, hE int32
	var hF, bR, bS, hG, hH, hI, eM, hJ, hK, hL, eN, cX, cY, hM, bT, hN int32
	var hO, bU, bV, hP, hQ, hR, eO, eP, az, hS, bW, eQ, hT, eR, eS, eT int32
	var eU, eV, eW, eX, a6, aj, ak, al, am, I, A, hU, hV, eY, bX, hW int32
	var eZ, J, bY, hX, a7, hY, hZ, e0, cZ, e1, e2, h0, e3, a8, aA, W int32
	var aB, h1, h2, h3, h4, h5, bZ, h6, h7, h8, e4, h9, b0, ia, ib, a9 int32
	var b1, ic, b2, id, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, c0, F int32
	var G, H, ie, ig, b3, b4, ih, ii, ij, ba, ik, bb, c1, ff, fg, fh int32
	var z, fi, il, im, b5, bc, in, io, ip, b6, iq, ir, b7, bd, is, it int32
	var iu, b8, iv, iw, b9, be, ix, iy, iz, ca, iA, fj, fk, c2, cb, iB int32
	var fl, fm, iC, iD, cc, cd, iE, iF, iG, aC, iH, c3, bf, iI, fn, fo int32
	var fp, K, L, N, O, P, Q, iJ, iK, iL, bg, fq, fr, fs, ft, fu int32
	var fv, fw, iM, fx, an, ao, iN, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, iO, iP, iQ, iR, iS, iT, E, iU, iV, iW int32
	var ce, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8 int64
	B = 0
	fy = m.G1
	if fy == 2 {
		goto k
	}
	y = l0
	c4 = B
	cf = B
	c5 = B
	c6 = B
	c7 = B
	c8 = B
	c9 = B
	da = B
	aD = B
	aE = B
	db = B
l:
	fP = m.G1
	if fP == 2 {
		goto m
	}
	aF = B
n:
	fW = m.G1
	if fW == 0 {
		goto o
	}
	bj = c4
	ck = cf
	Y = c5
	g = c6
	Z = c7
	aa = c8
	aG = c9
	aH = da
	aI = db
p:
	f1 = m.G1
	if f1 == 0 {
		goto q
	}
	bk = bj
	cm = ck
r:
	f3 = m.G1
	dm = 0
	if base.B2i32(f3 == dm)|base.B2i32(aF == dm) != 0 {
		goto s
	}
	cn = cm
t:
	f6 = m.G1
	if cn != 0 {
		goto u
	}
	dn = 1
v:
	if dn == 0 {
		an = bk
		ao = g
		goto c
	}
	co = bk
	bl = cn
g:
	f7 = m.G1
	if f7 == 0 {
		goto w
	}
	aJ = co
x:
	f9 = m.G1
	if f9 == 0 {
		goto y
	}
	aK = bl
	ap = Z
z:
	gd = m.G1
	if gd == 0 {
		goto A
	}
	bm = aJ
B:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(aF == 1) != 0 {
		goto C
	}
D:
	gg = m.G1
	if gg == 0 {
		bo = aK
		bp = ap
		bq = aa
		ac = 1
		goto e
	}
	ab = bm
E:
	gh = m.G1
	if gh != 0 {
		goto F
	}
	bn = g - -64
G:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(aF == 2) != 0 {
		goto H
	}
	dt = bn
I:
	gl = m.G1
	if gl != 0 {
		goto J
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)+64))
	gm = *(*int32)(unsafe.Add(a, uint32(aL)+248))
	gn = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	*(*int32)(unsafe.Add(a, uint32(aL)+248)) = gm - gn
	gp = *(*int32)(unsafe.Add(a, uint32(g)+52))
	cp = gp & 32784
	gq = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = cp | gq
	du = *(*int32)(unsafe.Add(a, uint32(g)+48))
	dv = base.B2i32(0 < du)
	if 0 < du {
		bo = dv
		bp = aL
		bq = cp
		ac = 1
		goto e
	}
	gr = *(*int32)(unsafe.Add(a, uint32(aL)+40))
	dw = dv
	dx = aL
	dy = cp
	dz = base.B2i32(0 < gr)
K:
	bo = dw
	bp = dx
	bq = dy
	ac = dz
e:
	gs = m.G1
	if gs == 0 {
		goto L
	}
	dA = bo
	dB = aH
M:
	e = y
	dC = ac
	dD = dA
	aM = Y
	c = g
	aN = bp
	aO = bq
	x = aF
	aq = aG
	d = dB
	ad = aD
	T = aE
	f = aI
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gu = m.G1
	if gu == 0 {
		goto O
	}
	aP = dC
	br = dD
P:
	gv = m.G1
	if gv == 0 {
		goto Q
	}
	aQ = br
R:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(x == 3) != 0 {
		goto S
	}
T:
	gy = m.G1
	if gy == 0 {
		goto U
	}
	dG = aP
V:
	cs = dG
	aR = aQ
h:
	gA = m.G1
	if gA == 0 {
		goto W
	}
	aS = cs
X:
	gC = m.G1
	if gC|aS == 0 {
		goto Y
	}
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(x == 4) != 0 {
		goto Z
	}
	h = aN
aa:
	gG = m.G1
	if gG == 0 {
		goto ab
	}
	bt = aS
	ct = aR
	cu = aM
	cv = aO
ac:
	gI = m.G1
	if gI == 0 {
		goto ad
	}
	dO = bt
	dP = ct
ae:
	ae = dO
	bu = dP
	dQ = cu
	aT = cv
	cw = aq
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gJ = m.G1
	if gJ == 0 {
		goto ag
	}
	bv = dQ
ah:
	gL = m.G1
	if gL == 0 {
		goto ai
	}
	bw = bv
	bx = cw
aj:
	gM = m.G1
	if bx != 0 {
		goto ak
	}
	dS = 1
al:
	if dS != 0 {
		goto am
	}
	dU = aT
an:
	gR = m.G1
	if gR == 0 {
		goto ao
	}
ap:
	dV = bw
	aU = dU
	cx = bx
aq:
	gS = m.G1
	if gS == 0 {
		goto ar
	}
	dY = ae
	dZ = bu
	d0 = dV
as:
	d1 = dY
	aV = dZ
	aW = d0
	as = aU
	af = cx
at:
	gT = m.G1
	if gT == 0 {
		goto au
	}
	aX = d1
av:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(x == 6) != 0 {
		goto aw
	}
	D = ad
ax:
	gY = m.G1
	if gY == 0 {
		goto ay
	}
	cA = aX
	cB = aV
	bJ = aW
	aZ = as
	aw = af
	cC = T
az:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(x == 7) != 0 {
		goto aA
	}
aB:
	he = m.G1
	if he == 0 {
		goto aC
	}
	cN = cA
	cO = cB
	cP = bJ
	cQ = aZ
	cR = aw
	cS = cC
aD:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(x == 8) != 0 {
		goto aE
	}
aF:
	ey = cN
	ax = cO
	ez = cP
	i = h
	a3 = cQ
	a4 = cR
	a5 = cS
aG:
	hs = m.G1
	if hs == 0 {
		goto aH
	}
	ay = ey
	bN = ez
aI:
	ht = m.G1
	if ht == 0 {
		goto aJ
	}
	eD = bN
	eE = a3
aK:
	cT = ay
	eF = ax
	U = eD
	R = eE
	eG = a4
	eH = D
	cU = a5
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hu = m.G1
	if hu == 0 {
		goto aM
	}
	cV = cT
	bO = eF
	V = eG
	S = eH
aN:
	hv = m.G1
	if hv == 0 {
		goto aO
	}
	bP = cV
aP:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(x == 9) != 0 {
		goto aQ
	}
aR:
	hA = m.G1
	if hA == 0 {
		goto aS
	}
	eL = bP
aT:
	bQ = eL
aU:
	hC = m.G1
	if hC == 0 {
		goto aV
	}
	cW = bO
	ai = cU
aW:
	hD = m.G1
	if hD == 0 {
		goto aX
	}
	bR = bQ
	bS = cW
aY:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(x == 10) != 0 {
		goto aZ
	}
	eM = bS
a0:
	hJ = m.G1
	if hJ == 0 {
		goto a1
	}
	eN = bR
a2:
	cX = eN
	cY = eM
a3:
	hM = m.G1
	if hM != 0 {
		goto a4
	}
	bT = base.B2i32(cX&8 == 0)
a5:
	hN = m.G1
	if hN == 0 {
		goto a6
	}
	bU = bT
	bV = cY
a7:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(x == 11) != 0 {
		goto a8
	}
	eO = bV
a9:
	eP = bU
	az = eO
ba:
	hS = m.G1
	if hS == 0 {
		goto bb
	}
	eU = eP
	eV = U
	eW = R
	eX = V
bc:
	a6 = eU
	aj = az
	ak = eV
	al = eW
	am = eX
	I = S
	A = ai
d:
	hU = m.G1
	if hU == 0 {
		goto bd
	}
	bX = a6
be:
	hW = m.G1
	if hW == 0 {
		goto bf
	}
	J = bX
	bY = aj
bg:
	hX = m.G1
	if hX == 0 {
		goto bh
	}
	a8 = bY
	aA = ak
	W = al
	aB = am
bi:
	h1 = m.G1
	if h1 == 0 {
		goto bj
	}
bk:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(x == 12) != 0 {
		goto bl
	}
bm:
	h4 = m.G1
	if h4 == 0 {
		goto bn
	}
bo:
	h5 = m.G1
	if h5 != 0 {
		goto bp
	}
	bZ = c - -64
bq:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(x == 13) != 0 {
		goto br
	}
	e4 = bZ
bs:
	h9 = m.G1
	if h9 == 0 {
		goto bt
	}
	e8 = J
	e9 = e4
	fa = aA
	fb = aB
	fc = I
bu:
	fd = e8
	fe = e9
	c0 = fa
	F = W
	G = fb
	H = fc
bv:
	ie = m.G1
	if ie == 0 {
		goto bw
	}
	b3 = fd
	b4 = fe
bx:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(x == 14) != 0 {
		goto by
	}
	ba = b3
bz:
	ik = m.G1
	if ik == 0 {
		goto bA
	}
	ff = b4
	fg = c0
bB:
	fh = ba
	z = ff
	fi = fg
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	il = m.G1
	if il == 0 {
		goto bD
	}
	b5 = fh
	bc = fi
bE:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(x == 15) != 0 {
		goto bF
	}
	b6 = b5
bG:
	iq = m.G1
	if iq == 0 {
		goto bH
	}
	b7 = b6
	bd = bc
bI:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(x == 16) != 0 {
		goto bJ
	}
	b8 = b7
bK:
	iv = m.G1
	if iv == 0 {
		goto bL
	}
	b9 = b8
	be = bd
bM:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(x == 17) != 0 {
		goto bN
	}
	ca = b9
bO:
	iA = m.G1
	if iA == 0 {
		goto bP
	}
	fk = ca
bQ:
	c2 = fk
	cb = be
i:
	iB = m.G1
	if iB == 0 {
		goto bR
	}
	fl = c2
	fm = cb
bS:
	iC = m.G1
	if iC == 0 {
		goto bT
	}
	cc = fl
	cd = fm
bU:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(x == 18) != 0 {
		goto bV
	}
	aC = cc
bW:
	iH = m.G1
	if iH == 0 {
		goto bX
	}
	fo = z
	fp = cd
bY:
	K = aC
	L = fo
	N = fp
	O = F
	P = G
	Q = H
b:
	iJ = m.G1
	if iJ == 0 {
		goto bZ
	}
b0:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(x == 19) != 0 {
		goto b1
	}
b2:
	bg = K
	fq = L
	fr = N
	fs = i
	ft = O
	fu = P
	fv = Q
	fw = A
b3:
	iM = m.G1
	if iM == 0 {
		goto b4
	}
b5:
	an = bg
	ao = c
c:
	iN = m.G1
	if iN == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 48
	fC = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = *(*int32)(unsafe.Add(a, uint32(C)))
	fE = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fG = *(*int32)(unsafe.Add(a, uint32(C)+16))
	fH = *(*int32)(unsafe.Add(a, uint32(C)+20))
	fI = *(*int32)(unsafe.Add(a, uint32(C)+24))
	fJ = *(*int32)(unsafe.Add(a, uint32(C)+28))
	fK = *(*int32)(unsafe.Add(a, uint32(C)+32))
	fL = *(*int32)(unsafe.Add(a, uint32(C)+36))
	fM = *(*int32)(unsafe.Add(a, uint32(C)+40))
	fN = *(*int32)(unsafe.Add(a, uint32(C)+44))
	fO = *(*int32)(unsafe.Add(a, uint32(C)+4))
	y = fD
	c4 = fO
	cf = fE
	c5 = fF
	c6 = fG
	c7 = fH
	c8 = fI
	c9 = fJ
	da = fK
	aD = fL
	aE = fM
	db = fN
	goto l
a:
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = w
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 4
	iT = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(E))) = j
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(E)+44)) = v
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW + 48
	m.StepsLeft = b
	return 0
m:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	aF = fV
	goto n
o:
	fX = m.G0
	X = fX - 112
	m.G0 = X
	cg = *(*int32)(unsafe.Add(a, uint32(y)))
	bh = *(*int32)(unsafe.Add(a, uint32(y)+276))
	ce = 0
	*(*int64)(unsafe.Add(a, uint32(X)+56)) = ce
	*(*int64)(unsafe.Add(a, uint32(X)+48)) = ce
	*(*int64)(unsafe.Add(a, uint32(X)+40)) = ce
	*(*int64)(unsafe.Add(a, uint32(X)+32)) = ce
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = y
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+28))
	if bi == 0 {
		goto b7
	}
	ci = ch + 12
	dd = -1
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = dd + 1
	df = *(*int32)(unsafe.Add(a, uint32(ci)))
	fY = base.B2i32(df != bi)
	if df != bi {
		ci = ci + 16
		dd = de
		goto b8
	}
	dg = fY
	dh = de
b9:
	fZ = *(*int32)(unsafe.Add(a, uint32(ch+dh<<4)))
	m.StepsLeft = b - 1
	cj = Fn2397(m, cg, dc, fZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+116)) = cj
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+8)))
	*(*uint8)(unsafe.Add(a, uint32(y)+25)) = uint8(f0)
	bj = base.B2i32(cj == 0)
	ck = dg
	Y = bh
	g = X
	Z = cj
	aa = bi
	aG = ch
	aH = dc
	aI = cg
	goto p
b7:
	dg = cf
	dh = -32768
	goto b9
q:
	if bj != 0 {
		co = bj
		bl = ck
		goto g
	}
	cl = 1
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+43)))
	di = base.B2i32(f2 == cl)
	if di == 0 {
		goto ca
	}
	dl = di
cb:
	bk = cl
	cm = dl
	goto r
ca:
	dj = int32(*(*int16)(unsafe.Add(a, uint32(Z)+34)))
	dk = base.B2i32(0 < dj)
	if 0 < dj {
		co = cl
		bl = dk
		goto g
	}
	dl = dk
	goto cb
s:
	m.StepsLeft = b - 1
	f4 = Fn3012(m, y, Z)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		j = y
		k = bk
		l = cm
		n = Y
		o = g
		p = Z
		q = aa
		r = aG
		s = aH
		t = aD
		u = aE
		v = aI
		w = 0
		goto a
	}
	cn = f4
	goto t
u:
	dn = f6
	goto v
w:
	f8 = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	aJ = f8
	goto x
y:
	do = 0
	if aJ == do {
		bo = bl
		bp = Z
		bq = aa
		ac = do
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = g + 28
	ga = *(*int32)(unsafe.Add(a, uint32(y)+248))
	gb = *(*int32)(unsafe.Add(a, uint32(aJ)+24))
	dp = ga + gb
	*(*int32)(unsafe.Add(a, uint32(y)+248)) = dp
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = dq
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = dq
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = 1418
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = 1419
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = y
	gc = *(*int32)(unsafe.Add(a, uint32(y)))
	dr = *(*int32)(unsafe.Add(a, uint32(gc)+140))
	aK = dr
	ap = base.B2i32(dp <= dr)
	goto z
A:
	if ap != 0 {
		ab = aJ
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aK
	bm = g + 16
	goto B
C:
	m.StepsLeft = b - 1
	Fn2234(m, y, 16970736, bm)
	a = m.M
	b = m.StepsLeft
	ds = 1
	gf = m.G1
	if gf == ds {
		j = y
		k = bm
		l = aK
		n = Y
		o = g
		p = ap
		q = aa
		r = aG
		s = aH
		t = aD
		u = aE
		v = aI
		w = ds
		goto a
	}
	goto D
F:
	bn = aK
	goto G
H:
	m.StepsLeft = b - 1
	gj = Fn2389(m, bn, ab)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		j = y
		k = ab
		l = bn
		n = Y
		o = g
		p = ap
		q = aa
		r = aG
		s = aH
		t = aD
		u = aE
		v = aI
		w = 2
		goto a
	}
	dt = gj
	goto I
J:
	dw = dt
	dx = ap
	dy = aa
	dz = ab
	goto K
L:
	if ac != 0 {
		an = ac
		ao = g
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	gt = base.B2i32(cq == 0)
	if cq == 0 {
		an = ac
		ao = g
		goto c
	}
	dA = gt
	dB = cq
	goto M
O:
	dE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aP = dE
	br = base.B2i32(dE == 0)
	goto P
Q:
	if br != 0 {
		cs = aP
		aR = br
		goto h
	}
	aQ = c + 28
	goto R
S:
	m.StepsLeft = b - 1
	Fn3023(m, e, aP, aQ)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		j = e
		k = aP
		l = aQ
		n = aM
		o = c
		p = aN
		q = aO
		r = aq
		s = d
		t = ad
		u = T
		v = f
		w = 3
		goto a
	}
	goto T
U:
	dF = *(*int32)(unsafe.Add(a, uint32(e)+40))
	gz = base.B2i32(dF == 0)
	if dF == 0 {
		cs = gz
		aR = aQ
		goto h
	}
	cr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cr != 0 {
		an = cr
		ao = c
		goto c
	}
	dG = cr
	goto V
W:
	gB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aS = gB
	goto X
Y:
	bg = 0
	fq = aR
	fr = aM
	fs = aN
	ft = aO
	fu = aq
	fv = ad
	fw = T
	goto b3
Z:
	m.StepsLeft = b - 1
	gE = Fn3166(m, f, aS, 0)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		j = e
		k = aS
		l = aR
		n = aM
		o = c
		p = aN
		q = aO
		r = aq
		s = d
		t = ad
		u = T
		v = f
		w = 4
		goto a
	}
	h = gE
	goto aa
ab:
	if h == 0 {
		goto cc
	}
	iX = *(*int64)(unsafe.Add(a, uint32(h)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = i2
	dH = h + 8
	gH = *(*int32)(unsafe.Add(a, uint32(h)))
	dI = 48
	bs = gH*dI - dI
	dJ = 0
	dK = base.B2i32(bs == dJ)
	if dK == dJ {
		goto cd
	}
	dM = dK
ce:
	ar = dH + bs
	i3 = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(ar)+40)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(ar)+32)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(ar)+24)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(ar)+16)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(ar))) = i8
	dN = *(*int32)(unsafe.Add(a, uint32(h)))
	bt = base.B2i32(dN <= 0)
	ct = bs
	cu = dM
	cv = dN
	goto ac
cc:
	an = 7
	ao = c
	goto c
cd:
	dL = h + 56
	base.MemoryCopy(m, dH, dL, bs)
	dM = dL
	goto ce
ad:
	if bt != 0 {
		d1 = bt
		aV = ct
		aW = cu
		as = cv
		af = aq
		goto at
	}
	dO = h + 48
	dP = 0
	goto ae
ag:
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(ae-26))))
	bv = gK & 8
	goto ah
ai:
	if bv != 0 {
		dV = bv
		aU = aT
		cx = cw
		goto aq
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ae)))
	bw = dR
	bx = base.B2i32(dR == 0)
	goto aj
ak:
	dS = gM
	goto al
am:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(x == 5) != 0 {
		goto cf
	}
cg:
	gP = m.G1
	if gP != 0 {
		goto ch
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(h)))
	dT = gQ
ci:
	dU = dT
	goto an
cf:
	m.StepsLeft = b - 1
	Fn2166(m, f, bw)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		j = e
		k = ae
		l = bu
		n = bw
		o = c
		p = h
		q = aT
		r = bx
		s = d
		t = ad
		u = T
		v = f
		w = 5
		goto a
	}
	goto cg
ch:
	dT = aT
	goto ci
ao:
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	goto ap
ar:
	dW = ae + 48
	by = bu + 1
	dX = base.B2i32(by < aU)
	if by < aU {
		ae = dW
		bu = by
		dQ = dX
		aT = aU
		cw = cx
		goto af
	}
	dY = dW
	dZ = by
	d0 = dX
	goto as
au:
	gU = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aX = gU
	goto av
aw:
	at = 0
	m.StepsLeft = b - 1
	gW = Fn2896(m, e, aX, h, at, at, at, at, at, at)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		j = e
		k = aX
		l = aV
		n = aW
		o = c
		p = h
		q = as
		r = af
		s = d
		t = ad
		u = T
		v = f
		w = 6
		goto a
	}
	D = gW
	goto ax
ay:
	if D == 0 {
		goto cj
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+20))
	gZ = base.B2i32(au == 0)
	if au == 0 {
		bE = gZ
		bF = aV
		bG = aW
		bH = as
		bI = af
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	g0 = base.B2i32(av <= 0)
	if av <= 0 {
		bE = g0
		bF = aV
		bG = av
		bH = as
		bI = af
		goto f
	}
	bz = av & 3
	d3 = 0
	if 4 <= uint32(av) {
		goto ck
	}
	cy = d3
	d8 = af
cl:
	bD = au + cy<<4 + 17
	d9 = bz
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(bD))))
	ea = 1
	eb = hb&65532 | ea
	*(*uint16)(unsafe.Add(a, uint32(bD))) = uint16(eb)
	ec = bD + 16
	cz = d9 - ea
	if cz != 0 {
		bD = ec
		d9 = cz
		goto cm
	}
	bE = ec
	bF = cz
	bG = eb
	bH = cy
	bI = d8
f:
	cA = bE
	cB = bF
	bJ = bG
	aZ = bH
	aw = bI
	cC = au
	goto az
cj:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d2
	ey = aX
	ax = 7
	ez = aW
	i = d2
	a3 = as
	a4 = af
	a5 = T
	goto aG
ck:
	bA = av & 2147483644
	ag = au + 65
	d4 = d3
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g1 = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	bB = 65532
	bC = 1
	g2 = g1&bB | bC
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(g2)
	d5 = ag - 48
	g3 = int32(*(*uint16)(unsafe.Add(a, uint32(d5))))
	g4 = g3&bB | bC
	*(*uint16)(unsafe.Add(a, uint32(d5))) = uint16(g4)
	d6 = ag - 32
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(d6))))
	g6 = g5&bB | bC
	*(*uint16)(unsafe.Add(a, uint32(d6))) = uint16(g6)
	d7 = ag - 16
	g7 = int32(*(*uint16)(unsafe.Add(a, uint32(d7))))
	g8 = g7&bB | bC
	*(*uint16)(unsafe.Add(a, uint32(d7))) = uint16(g8)
	aY = d4 + 4
	g9 = base.B2i32(aY != bA)
	if aY != bA {
		ag = ag - -64
		d4 = aY
		goto cn
	}
	ha = base.B2i32(bz == 0)
	if bz == 0 {
		bE = ha
		bF = bz
		bG = g9
		bH = aY
		bI = bA
		goto f
	}
	cy = aY
	d8 = bA
	goto cl
aA:
	m.StepsLeft = b - 1
	Fn3023(m, e, D, 0)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		j = e
		k = cA
		l = cB
		n = bJ
		o = c
		p = h
		q = aZ
		r = aw
		s = d
		t = D
		u = cC
		v = f
		w = 7
		goto a
	}
	goto aB
aC:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if a0 == 0 {
		goto co
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 0 < a1 {
		goto cp
	}
	er = *(*int32)(unsafe.Add(a, uint32(e)+40))
	es = er
	et = base.B2i32(er != 0)
	eu = a1
	ev = aZ
	ew = aw
cq:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = 0
	cI = es
	cJ = et
	cK = eu
	cL = ev
	cM = ew
j:
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = 0
	cN = cI
	cO = cJ
	cP = cK
	cQ = cL
	cR = cM
	cS = a0
	goto aD
co:
	ed = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cI = ed
	cJ = base.B2i32(ed != 0)
	cK = bJ
	cL = aZ
	cM = aw
	goto j
cp:
	ee = a1 & 3
	ef = 0
	if 4 <= uint32(a1) {
		goto cr
	}
	cD = ef
	ek = aw
cs:
	bM = a0 + cD<<4 + 17
	el = ee
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ho = int32(*(*uint16)(unsafe.Add(a, uint32(bM))))
	em = ho & 65532
	*(*uint16)(unsafe.Add(a, uint32(bM))) = uint16(em)
	en = el - 1
	if en != 0 {
		bM = bM + 16
		el = en
		goto ct
	}
	cE = em
	cF = cD
	cG = ek
cu:
	hp = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cH = 0
	eo = base.B2i32(hp != cH)
	ep = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eq = base.B2i32(ep == cH)
	if ep == cH {
		cI = eq
		cJ = eo
		cK = cE
		cL = cF
		cM = cG
		goto j
	}
	es = eq
	et = eo
	eu = cE
	ev = cF
	ew = cG
	goto cq
cr:
	bK = a1 & 2147483644
	ah = a0 + 65
	eg = ef
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hf = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	bL = 65532
	hg = hf & bL
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(hg)
	eh = ah - 48
	hh = int32(*(*uint16)(unsafe.Add(a, uint32(eh))))
	hi = hh & bL
	*(*uint16)(unsafe.Add(a, uint32(eh))) = uint16(hi)
	ei = ah - 32
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(ei))))
	hk = hj & bL
	*(*uint16)(unsafe.Add(a, uint32(ei))) = uint16(hk)
	ej = ah - 16
	hl = int32(*(*uint16)(unsafe.Add(a, uint32(ej))))
	hm = hl & bL
	*(*uint16)(unsafe.Add(a, uint32(ej))) = uint16(hm)
	a2 = eg + 4
	hn = base.B2i32(a2 != bK)
	if a2 != bK {
		ah = ah - -64
		eg = a2
		goto cv
	}
	if ee == 0 {
		cE = hn
		cF = a2
		cG = bK
		goto cu
	}
	cD = a2
	ek = bK
	goto cs
aE:
	ex = 1
	m.StepsLeft = b - 1
	Fn2755(m, f, D, ex)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == ex {
		j = e
		k = cN
		l = cO
		n = cP
		o = c
		p = h
		q = cQ
		r = cR
		s = d
		t = D
		u = cS
		v = f
		w = 8
		goto a
	}
	goto aF
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	eA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = eA
	bN = base.B2i32(eA == 0)
	goto aI
aJ:
	if bN != 0 {
		a6 = ay
		aj = ax
		ak = bN
		al = a3
		am = a4
		I = D
		A = a5
		goto d
	}
	eB = *(*int32)(unsafe.Add(a, uint32(ay)))
	eC = base.B2i32(eB <= 0)
	if eB <= 0 {
		a6 = ay
		aj = ax
		ak = eC
		al = a3
		am = a4
		I = D
		A = a5
		goto d
	}
	if ax != 0 {
		a6 = ay
		aj = ax
		ak = eC
		al = a3
		am = a4
		I = D
		A = a5
		goto d
	}
	eD = 40
	eE = 1
	goto aK
aM:
	eI = cT + U
	eJ = eI - 19
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(eJ))))
	cV = eK
	bO = base.B2i32(eK&4 == 0)
	V = eI
	S = eJ
	goto aN
aO:
	if bO != 0 {
		bQ = cV
		goto aU
	}
	hw = *(*int32)(unsafe.Add(a, uint32(V+12)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	bP = hx
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn3023(m, e, bP, 0)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		j = e
		k = bP
		l = bO
		n = U
		o = c
		p = i
		q = R
		r = V
		s = d
		t = S
		u = cU
		v = f
		w = 9
		goto a
	}
	goto aR
aS:
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	eL = hB
	goto aT
aV:
	cW = 0
	ai = bQ & 2048
	goto aW
aX:
	if ai != 0 {
		cX = bQ
		cY = cW
		goto a3
	}
	hE = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = hE - 1
	hF = *(*int32)(unsafe.Add(a, uint32(V+8)))
	bR = c + 28
	bS = hF
	goto aY
aZ:
	m.StepsLeft = b - 1
	hH = Fn2983(m, bR, bS)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		j = e
		k = bR
		l = bS
		n = U
		o = c
		p = i
		q = R
		r = V
		s = d
		t = S
		u = ai
		v = f
		w = 10
		goto a
	}
	eM = hH
	goto a0
a1:
	hK = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = hK + 1
	hL = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	eN = hL
	goto a2
a4:
	bT = cX
	goto a5
a6:
	if bT != 0 {
		eP = bT
		az = cY
		goto ba
	}
	hO = *(*int32)(unsafe.Add(a, uint32(V)))
	bU = c + 28
	bV = hO
	goto a7
a8:
	m.StepsLeft = b - 1
	hQ = Fn2982(m, bU, bV)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		j = e
		k = bU
		l = bV
		n = U
		o = c
		p = i
		q = R
		r = V
		s = d
		t = S
		u = ai
		v = f
		w = 11
		goto a
	}
	eO = hQ
	goto a9
bb:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(bW)))
	hT = base.B2i32(eQ <= R)
	if eQ <= R {
		a6 = bW
		aj = az
		ak = U
		al = R
		am = hT
		I = S
		A = ai
		goto d
	}
	eR = U + 48
	eS = R + 1
	eT = base.B2i32(az == 0)
	if az == 0 {
		cT = bW
		eF = az
		U = eR
		R = eS
		eG = eT
		eH = S
		cU = ai
		goto aL
	}
	eU = bW
	eV = eR
	eW = eS
	eX = eT
	goto bc
bd:
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+83)))
	if hV != 0 {
		goto cw
	}
	eY = aj
cx:
	bX = eY
	goto be
cw:
	eY = 7
	goto cx
bf:
	if bX != 0 {
		K = bX
		L = aj
		N = ak
		O = al
		P = am
		Q = I
		goto b
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	J = eZ
	bY = base.B2i32(eZ == 0)
	goto bg
bh:
	if bY != 0 {
		fd = J
		fe = bY
		c0 = ak
		F = al
		G = am
		H = I
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = c + 28
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hY = *(*int32)(unsafe.Add(a, uint32(a7)+248))
	hZ = *(*int32)(unsafe.Add(a, uint32(J)+24))
	e0 = hY + hZ
	*(*int32)(unsafe.Add(a, uint32(a7)+248)) = e0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 1419
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = a7
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cZ & -134254609
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = e1
	if cZ&524288 != 0 {
		goto cy
	}
	e2 = 1418
cz:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = e2
	h0 = *(*int32)(unsafe.Add(a, uint32(a7)))
	e3 = *(*int32)(unsafe.Add(a, uint32(h0)+140))
	a8 = a7
	aA = base.B2i32(e0 <= e3)
	W = cZ
	aB = e3
	goto bi
cy:
	e2 = e1
	goto cz
bj:
	if aA != 0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn2234(m, a8, 16970736, c)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		j = e
		k = J
		l = a8
		n = aA
		o = c
		p = i
		q = W
		r = aB
		s = d
		t = I
		u = A
		v = f
		w = 12
		goto a
	}
	goto bm
bn:
	K = 1
	L = a8
	N = aA
	O = W
	P = aB
	Q = I
	goto b
bp:
	bZ = a8
	goto bq
br:
	m.StepsLeft = b - 1
	h7 = Fn2389(m, bZ, J)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		j = e
		k = J
		l = bZ
		n = aA
		o = c
		p = i
		q = W
		r = aB
		s = d
		t = I
		u = A
		v = f
		w = 13
		goto a
	}
	e4 = h7
	goto bs
bt:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ia = *(*int32)(unsafe.Add(a, uint32(b0)+248))
	ib = *(*int32)(unsafe.Add(a, uint32(J)+24))
	*(*int32)(unsafe.Add(a, uint32(b0)+248)) = ia - ib
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	b1 = a9 & 32784
	ic = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b2 = b1 | ic
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a9 | W&134254608
	id = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if 0 < id {
		goto cA
	}
	e5 = 1
	e6 = *(*int32)(unsafe.Add(a, uint32(b0)+40))
	e7 = base.B2i32(0 < e6)
	if 0 < e6 {
		K = e5
		L = e7
		N = a9
		O = W
		P = b2
		Q = b1
		goto b
	}
	e8 = e5
	e9 = e7
	fa = a9
	fb = b2
	fc = b1
	goto bu
cA:
	K = 1
	L = b0
	N = a9
	O = W
	P = b2
	Q = b1
	goto b
bw:
	ig = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b3 = c + 28
	b4 = ig
	goto bx
by:
	m.StepsLeft = b - 1
	ii = Fn2982(m, b3, b4)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		j = e
		k = b3
		l = b4
		n = c0
		o = c
		p = i
		q = F
		r = G
		s = d
		t = H
		u = A
		v = f
		w = 14
		goto a
	}
	ba = ii
	goto bz
bA:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+28))
	c1 = base.B2i32(bb == 0)
	if bb == 0 {
		K = ba
		L = bb
		N = c1
		O = F
		P = G
		Q = H
		goto b
	}
	if ba != 0 {
		K = ba
		L = bb
		N = c1
		O = F
		P = G
		Q = H
		goto b
	}
	ff = bb
	fg = c1
	goto bB
bD:
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 512
	im = *(*int32)(unsafe.Add(a, uint32(z)))
	b5 = c + 28
	bc = im
	goto bE
bF:
	m.StepsLeft = b - 1
	io = Fn2982(m, b5, bc)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		j = e
		k = b5
		l = z
		n = bc
		o = c
		p = i
		q = F
		r = G
		s = d
		t = H
		u = A
		v = f
		w = 15
		goto a
	}
	b6 = io
	goto bG
bH:
	if b6 != 0 {
		c2 = b6
		cb = bc
		goto i
	}
	ir = *(*int32)(unsafe.Add(a, uint32(z)+8))
	b7 = c + 28
	bd = ir
	goto bI
bJ:
	m.StepsLeft = b - 1
	it = Fn2982(m, b7, bd)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		j = e
		k = b7
		l = z
		n = bd
		o = c
		p = i
		q = F
		r = G
		s = d
		t = H
		u = A
		v = f
		w = 16
		goto a
	}
	b8 = it
	goto bK
bL:
	if b8 != 0 {
		c2 = b8
		cb = bd
		goto i
	}
	iw = *(*int32)(unsafe.Add(a, uint32(z)+12))
	b9 = c + 28
	be = iw
	goto bM
bN:
	m.StepsLeft = b - 1
	iy = Fn2983(m, b9, be)
	a = m.M
	b = m.StepsLeft
	iz = m.G1
	if iz == 1 {
		j = e
		k = b9
		l = z
		n = be
		o = c
		p = i
		q = F
		r = G
		s = d
		t = H
		u = A
		v = f
		w = 17
		goto a
	}
	ca = iy
	goto bO
bP:
	fj = base.B2i32(ca == 0)
	if ca == 0 {
		fl = fj
		fm = be
		goto bS
	}
	fk = fj
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	K = 1
	L = z
	N = cb
	O = F
	P = G
	Q = H
	goto b
bT:
	iD = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cc = c + 28
	cd = iD
	goto bU
bV:
	m.StepsLeft = b - 1
	iF = Fn2983(m, cc, cd)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		j = e
		k = cc
		l = z
		n = cd
		o = c
		p = i
		q = F
		r = G
		s = d
		t = H
		u = A
		v = f
		w = 18
		goto a
	}
	aC = iF
	goto bW
bX:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c3
	bf = *(*int32)(unsafe.Add(a, uint32(z)+16))
	iI = base.B2i32(bf == c3)
	if bf == c3 {
		K = aC
		L = bf
		N = iI
		O = F
		P = G
		Q = H
		goto b
	}
	fn = base.B2i32(aC == 0)
	if aC == 0 {
		fh = aC
		z = bf
		fi = fn
		goto bC
	}
	fo = bf
	fp = fn
	goto bY
bZ:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn2754(m, f, i)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		j = e
		k = K
		l = L
		n = N
		o = c
		p = i
		q = O
		r = P
		s = d
		t = Q
		u = A
		v = f
		w = 19
		goto a
	}
	goto b2
b4:
	if bg != 0 {
		an = bg
		ao = c
		goto c
	}
	fx = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if fx != 0 {
		dC = bg
		dD = fq
		aM = fr
		aN = fs
		aO = ft
		aq = fu
		d = fx
		ad = fv
		T = fw
		goto N
	}
	goto b5
b6:
	m.G0 = ao + 112
	m.StepsLeft = b
	return an
}
func Fn3524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var j, jl, jm, jn, jo, jp, h, jq, jr, js, jt, ju, jv, jw, jx, jy int32
	var jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO int32
	var jP, b, c, w, p, de, fg, fh, fi, ck, fj, fk, fl, bm, bn, cl int32
	var bo, bp, cm, cn, bq, br, bs, bt, bu, bv, bw, jQ, jR, jS, jT, jU int32
	var jV, jW, G, jX, jY, bx, co, fm, fn, fo, a2, cp, by, g, bz, cq int32
	var jZ, H, fp, bA, fq, df, j0, av, bB, fr, fs, j1, ft, fu, dg, j2 int32
	var j3, j4, fv, fw, fx, aw, j5, fy, j6, fz, j7, fA, j8, j9, ka, kb int32
	var dh, di, bC, kc, dj, kd, dk, dl, fB, a3, ke, kf, bD, bE, kg, bF int32
	var bG, bH, bI, S, dm, C, a4, fC, cr, dn, do, kh, a5, bJ, fD, fE int32
	var ki, fF, fG, dp, kj, kk, kl, fH, fI, fJ, ax, km, fK, kn, fL, ko int32
	var fM, kp, kq, kr, ks, dq, dr, bK, kt, ds, ku, dt, du, fN, a6, kv int32
	var kw, bL, bM, cs, fO, fP, fQ, bN, a7, bO, bP, bQ, bR, bS, ct, dv int32
	var dw, bT, dx, dy, dz, dA, kx, fR, ky, kz, f, l, a8, fS, fT, cu int32
	var dB, cv, kA, fU, fV, bU, cw, a9, kB, ay, bV, bW, fW, kC, dC, bX int32
	var kD, fX, fY, dD, fZ, f0, ba, bY, f1, f2, kE, f3, f4, dE, kF, kG int32
	var kH, f5, f6, f7, az, kI, f8, kJ, f9, kK, ga, kL, kM, kN, kO, dF int32
	var dG, bZ, kP, dH, kQ, dI, dJ, gb, bb, kR, gc, gd, dK, cx, cy, cz int32
	var cA, cB, cC, cD, dL, dM, dN, dO, kS, ge, gf, kT, kU, kV, dP, kW int32
	var gg, gh, gi, gj, gk, gl, gm, gn, gp, kX, cE, gq, gr, dQ, gs, kY int32
	var dR, cF, gt, kZ, bc, b0, gu, gv, k0, gw, gx, dS, k1, k2, k3, gy int32
	var gz, gA, aA, k4, gB, k5, gC, k6, gD, k7, k8, k9, la, dT, dU, b1 int32
	var lb, dV, lc, dW, dX, gE, aB, ld, cG, cH, aC, dY, gF, cI, gG, gH int32
	var le, b2, cJ, gI, lf, dZ, lg, aD, b3, gJ, gK, lh, gL, gM, d0, li int32
	var lj, lk, gN, gO, gP, aE, ll, gQ, lm, gR, ln, gS, lo, lp, lq, lr int32
	var d1, d2, b4, ls, d3, lt, d4, d5, gT, aF, lu, d6, d7, d8, d9, ea int32
	var eb, gU, cK, ec, ed, ee, cL, ef, cM, eg, eh, ei, x, lv, gV, I int32
	var J, K, T, gW, gX, gY, gZ, g0, g1, g2, ej, g3, g4, ek, g5, g6 int32
	var n, g7, g8, g9, lw, b5, el, ha, U, em, hb, lx, en, eo, ly, hc int32
	var bd, b6, hd, he, lz, hf, hg, ep, lA, lB, lC, hh, hi, hj, aG, lD int32
	var hk, lE, hl, lF, hm, lG, lH, lI, lJ, eq, er, b7, lK, es, lL, et int32
	var eu, hn, aH, lM, ev, ew, ho, q, ex, cN, hp, lN, cO, ey, lO, hq int32
	var be, b8, hr, hs, lP, ht, hu, ez, lQ, lR, lS, hv, hw, hx, aI, lT int32
	var hy, lU, hz, lV, hA, lW, lX, lY, lZ, eA, eB, b9, l5, eC, l6, eD int32
	var eE, hB, aJ, l7, hC, hD, eF, hE, hF, hG, hH, cP, y, eG, eH, cQ int32
	var cR, cS, D, z, s, L, E, F, v, A, l8, hI, hJ, ca, k, aK int32
	var eI, eJ, V, eK, hK, l9, eL, eM, hL, bf, cb, hM, hN, ma, hO, hP int32
	var eN, mb, mc, md, hQ, hR, hS, aL, me, hT, mf, hU, mg, hV, mh, mi int32
	var mj, mk, eO, eP, cc, ml, eQ, mm, eR, eS, hW, aM, mn, cT, bg, hX int32
	var o, hY, eT, hZ, h0, mo, eU, eV, h1, bh, cd, h2, h3, mp, h4, h5 int32
	var eW, mq, mr, ms, h6, h7, h8, aN, mt, h9, mu, ia, mv, ib, mw, mx int32
	var my, mz, eX, eY, ce, mA, eZ, mB, e0, e1, ic, aO, mC, cU, cV, cW int32
	var id, ie, e2, e3, ig, mD, mE, ih, e4, ii, ij, mF, cX, ik, il, e5 int32
	var bi, bj, aP, aQ, aR, aS, aT, mG, cf, mH, im, mI, mJ, mK, cg, mL int32
	var e6, in, cY, mM, mN, mO, ch, mP, mQ, cZ, t, N, c0, W, O, B int32
	var P, Q, mR, r, c1, mS, c2, mT, io, mU, mV, mW, mX, mY, ip, e7 int32
	var mZ, iq, m0, ir, is, m1, c3, m2, it, m3, m4, m5, m6, m7, iu, iv int32
	var iw, m8, c4, m9, ix, c5, e8, c6, e9, na, nb, nc, c7, nd, ne, bk int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, nf, iy, iz, iA, iB, c8, iC, iD int32
	var iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT int32
	var ng, nh, ni, bl, nj, nk, nl, nm, nn, c9, no, np, nq, nr, u, R int32
	var iU, iV, ns, nt, nu, nv, nw, nx, ny, iW, nz, nA, da, nB, ci, iX int32
	var iY, fa, iZ, nC, fb, nD, nE, nF, cj, nG, fc, fd, nH, i0, nI, nJ int32
	var i1, nK, nL, nM, nN, nO, nP, nQ, nR, db, nS, nT, nU, nV, fe, nW int32
	var nX, i2, i3, d, nY, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, nZ, n0, n1 int32
	var n2, n3, n4, i, n5, n6, n7 int32
	var i4, i5, i6, ff, dc, i7, i8, i9, dd, ja, jb, jc, jd, je, jf, jg int64
	var jh, ji, jj, jk int64
	_ = nE
	j = 0
	jl = m.G1
	if jl == 2 {
		goto ai
	}
	b = l0
	c = l1
	w = l2
	p = l3
	de = l4
	fg = j
	fh = j
	fi = j
	ck = j
	fj = j
	fk = j
	fl = j
	bm = j
	bn = j
	cl = j
	bo = j
	bp = j
	cm = j
	cn = j
	bq = j
	br = j
	bs = j
	bt = j
	bu = j
	bv = j
	bw = j
aj:
	jQ = m.G1
	if jQ == 2 {
		goto ak
	}
	G = j
al:
	jX = m.G1
	if jX == 0 {
		goto am
	}
	a2 = fg
	cp = fh
	by = fi
	g = fj
	bz = fk
	cq = fl
an:
	jZ = m.G1
	if jZ == 0 {
		goto ao
	}
	ct = w
	dv = p
	dw = de
	bT = a2
	dx = by
	dy = ck
	dz = bz
	dA = cq
ap:
	kx = m.G1
	fR = 0
	if base.B2i32(kx == fR)|base.B2i32(G == fR) != 0 {
		goto aq
	}
ar:
	kz = m.G1
	if kz == 0 {
		fe = bT
		goto C
	}
	f = ct
	l = dv
	a8 = dw
	fS = bT
	fT = dx
	cu = dy
	dB = dz
	cv = dA
as:
	kA = m.G1
	if kA == 0 {
		goto at
	}
	bU = fS
	cw = cp
	a9 = fT
au:
	kB = m.G1
	if kB == 0 {
		goto av
	}
	cC = bU
	cD = cw
	dL = a9
	dM = cu
	dN = dB
	dO = cv
aw:
	kS = m.G1
	if base.B2i32(kS == 0)|base.B2i32(G == 1) != 0 {
		goto ax
	}
ay:
	kU = m.G1
	if kU == 0 {
		goto az
	}
	gh = cC
	gi = cD
aA:
	gj = gh
	gk = gi
	gl = dL
	gm = dM
	gn = dN
	gp = dO
aB:
	kX = m.G1
	if kX == 0 {
		goto aC
	}
	cK = l
	ec = gj
	ed = gk
	ee = gl
	cL = gm
	ef = gn
	cM = gp
	eg = bm
	eh = cl
	ei = cm
	x = cn
aD:
	lv = m.G1
	if lv == 0 {
		goto aE
	}
	I = bq
	J = bu
	K = bv
	T = bw
aF:
	gW = cK
	gX = a8
	gY = ec
	gZ = ed
	g0 = ee
	g1 = cL
	g2 = ef
	ej = cM
	g3 = eg
	g4 = bn
	ek = eh
	g5 = bo
	g6 = bp
	n = ei
	g7 = br
	g8 = bs
	g9 = bt
aG:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	lw = m.G1
	if lw == 0 {
		goto aH
	}
	cP = gW
	y = gX
	eG = gY
	eH = gZ
	cQ = g0
	cR = g1
	cS = g2
	D = g3
	z = g4
	s = g5
	L = g6
	E = n
	F = g7
	v = g8
	A = g9
aI:
	l8 = m.G1
	if l8 == 0 {
		goto aJ
	}
	e5 = cP
	bi = eG
	bj = eH
	aP = cQ
	aQ = cR
	aR = cS
	aS = ej
	aT = ek
aK:
	mG = m.G1
	if mG == 0 {
		goto aL
	}
	cf = e5
aM:
	mH = m.G1
	if base.B2i32(mH == 0)|base.B2i32(G == 2) != 0 {
		goto aN
	}
aO:
	mJ = m.G1
	if mJ == 0 {
		goto aP
	}
	cg = cf
aQ:
	mL = m.G1
	if mL == 0 {
		goto aR
	}
	cY = y
aS:
	mM = m.G1
	if base.B2i32(mM == 0)|base.B2i32(G == 3) != 0 {
		goto aT
	}
	ch = bi
aU:
	mP = m.G1
	if mP == 0 {
		goto aV
	}
	cZ = cg
	t = cY
	N = ch
	c0 = bj
	W = aP
	O = aQ
	B = aR
	P = aS
	Q = aT
D:
	mR = m.G1
	if mR == 0 {
		goto aW
	}
	r = cZ
	c1 = c0
aX:
	mS = m.G1
	if mS == 0 {
		goto aY
	}
	c2 = c1
aZ:
	mT = m.G1
	if base.B2i32(mT == 0)|base.B2i32(G == 4) != 0 {
		goto a0
	}
a1:
	mV = m.G1
	if mV == 0 {
		goto a2
	}
	is = c2
a3:
	m1 = m.G1
	if m1 != 0 {
		goto a4
	}
	c3 = r + 1
a5:
	m2 = m.G1
	if base.B2i32(m2 == 0)|base.B2i32(G == 5) != 0 {
		goto a6
	}
a7:
	m4 = m.G1
	if m4 == 0 {
		goto a8
	}
	c5 = r
	e8 = t
	c6 = c3
	e9 = W
a9:
	na = m.G1
	if base.B2i32(na == 0)|base.B2i32(G == 6) != 0 {
		goto ba
	}
	c7 = N
bb:
	nd = m.G1
	if nd == 0 {
		goto bc
	}
bd:
	bk = c5
	aU = e8
	aV = c7
	aW = c6
	aX = e9
	aY = O
	aZ = B
	a0 = P
	a1 = Q
c:
	nf = m.G1
	if nf == 0 {
		goto be
	}
	iz = bk
bf:
	iA = iz
	iB = aU
	c8 = aV
	iC = aW
	iD = aX
	iE = aY
	iF = aZ
	iG = a0
	iH = D
	iI = z
	iJ = a1
	iK = s
	iL = L
	iM = E
	iN = I
	iO = F
	iP = v
	iQ = A
	iR = J
	iS = K
	iT = T
bg:
	ng = m.G1
	if ng == 0 {
		goto bh
	}
bi:
	ni = m.G1
	if base.B2i32(ni == 0)|base.B2i32(G == 7) != 0 {
		goto bj
	}
bk:
	fe = c8
C:
	nW = m.G1
	if nW == 0 {
		goto bl
	}
	i3 = fe
bm:
	d = i3
a:
	nY = m.G1
	if nY == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo - 104
	jp = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(jp)))
	jq = *(*int32)(unsafe.Add(a, uint32(h)))
	jr = *(*int32)(unsafe.Add(a, uint32(h)+8))
	js = *(*int32)(unsafe.Add(a, uint32(h)+12))
	jt = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ju = *(*int32)(unsafe.Add(a, uint32(h)+20))
	jv = *(*int32)(unsafe.Add(a, uint32(h)+24))
	jw = *(*int32)(unsafe.Add(a, uint32(h)+28))
	jx = *(*int32)(unsafe.Add(a, uint32(h)+32))
	jy = *(*int32)(unsafe.Add(a, uint32(h)+36))
	jz = *(*int32)(unsafe.Add(a, uint32(h)+40))
	jA = *(*int32)(unsafe.Add(a, uint32(h)+44))
	jB = *(*int32)(unsafe.Add(a, uint32(h)+48))
	jC = *(*int32)(unsafe.Add(a, uint32(h)+52))
	jD = *(*int32)(unsafe.Add(a, uint32(h)+56))
	jE = *(*int32)(unsafe.Add(a, uint32(h)+60))
	jF = *(*int32)(unsafe.Add(a, uint32(h)+64))
	jG = *(*int32)(unsafe.Add(a, uint32(h)+68))
	jH = *(*int32)(unsafe.Add(a, uint32(h)+72))
	jI = *(*int32)(unsafe.Add(a, uint32(h)+76))
	jJ = *(*int32)(unsafe.Add(a, uint32(h)+80))
	jK = *(*int32)(unsafe.Add(a, uint32(h)+84))
	jL = *(*int32)(unsafe.Add(a, uint32(h)+88))
	jM = *(*int32)(unsafe.Add(a, uint32(h)+92))
	jN = *(*int32)(unsafe.Add(a, uint32(h)+96))
	jO = *(*int32)(unsafe.Add(a, uint32(h)+100))
	jP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = jq
	c = jP
	w = jr
	p = js
	de = jt
	fg = ju
	fh = jv
	fi = jw
	ck = jx
	fj = jy
	fk = jz
	fl = jA
	bm = jB
	bn = jC
	cl = jD
	bo = jE
	bp = jF
	cm = jG
	cn = jH
	bq = jI
	br = jJ
	bs = jK
	bt = jL
	bu = jM
	bv = jN
	bw = jO
	goto aj
b:
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(n0))) = au
	n1 = m.G2
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(n1))) = n3 + 4
	n4 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = af
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = ag
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = ah
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = ai
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = aj
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = ak
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = al
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = am
	*(*int32)(unsafe.Add(a, uint32(i)+76)) = an
	*(*int32)(unsafe.Add(a, uint32(i)+80)) = ao
	*(*int32)(unsafe.Add(a, uint32(i)+84)) = ap
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = aq
	*(*int32)(unsafe.Add(a, uint32(i)+92)) = ar
	*(*int32)(unsafe.Add(a, uint32(i)+96)) = as
	*(*int32)(unsafe.Add(a, uint32(i)+100)) = at
	n5 = m.G2
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = n7 + 104
	m.StepsLeft = e
	return 0
ak:
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT - 4
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	G = jW
	goto al
am:
	jY = m.G0
	bx = jY - 32
	m.G0 = bx
	co = 0
	*(*int32)(unsafe.Add(a, uint32(bx)+28)) = co
	*(*int32)(unsafe.Add(a, uint32(bx)+24)) = co
	*(*int32)(unsafe.Add(a, uint32(bx)+20)) = co
	fm = *(*int32)(unsafe.Add(a, uint32(w)))
	fn = fm + p
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(fn))))
	a2 = co
	cp = fn
	by = fo
	g = bx
	bz = fm
	cq = base.B2i32(fo&15 == 12)
	goto an
ao:
	if cq != 0 {
		f = w
		l = p
		a8 = de
		fS = a2
		fT = by
		cu = ck
		dB = bz
		cv = cq
		goto as
	}
	H = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fp = base.B2i32(uint32(p) < uint32(H))
	if fp == 0 {
		goto bo
	}
	bA = int32(uint32(by) >> 4)
	fq = 1
	if 192 <= uint32(by) {
		goto bp
	}
	bD = bA
	bE = fq
bq:
	i5 = base.I64_extend_i32_u(bE) + (base.I64_extend_i32_u(p) + base.I64_extend_i32_u(bD)&255)
	if uint64(base.I64_extend_i32_u(H)) < uint64(i5) {
		goto br
	}
bs:
	bF = bE
	bG = H
	bH = bD & 255
	bI = bD
	S = bE
m:
	dm = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(C) <= uint32(c) {
		goto bt
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(a4+c))))
	cr = int32(uint32(fC) >> 4)
	dn = 1
	if 192 <= uint32(fC) {
		goto bu
	}
	bL = cr
	bM = dn
bv:
	ff = base.I64_extend_i32_u(bM) + (base.I64_extend_i32_u(c) + base.I64_extend_i32_u(bL)&255)
	if uint64(base.I64_extend_i32_u(C)) < uint64(ff) {
		goto bw
	}
	fP = C
	fQ = S
bx:
	bN = bM
	a7 = bL & 255
	bO = bL
	bP = fP
	bQ = a4
	bR = bM
	bS = fQ
n:
	ct = bN + a7
	dv = a7
	dw = bO
	bT = bF + bH
	dx = bP
	dy = bQ
	dz = bR
	dA = bS
	goto ap
bo:
	bF = 0
	bG = H
	bH = a2
	bI = ck
	S = fp
	goto m
bp:
	if bA == 12 {
		goto by
	}
	av = g + 28
	bB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	switch bA - 13 {
	case 0:
		goto bz
	case 1:
		goto bA
	default:
	}
	fv = p + 8
	if uint32(bB) <= uint32(fv) {
		goto bB
	}
	fx = *(*int32)(unsafe.Add(a, uint32(w)))
	aw = fx + p
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+1))))
	if j5 != 0 {
		goto bC
	}
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+2))))
	if j6 != 0 {
		goto bD
	}
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+3))))
	if j7 != 0 {
		goto bE
	}
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+4))))
	if j8 != 0 {
		dk = 0
		dl = 0
		goto E
	}
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+6))))
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(aw+5))))
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(aw+7))))
	dh = j9<<16 | ka<<24 | kb<<8
	di = fv + fx
	bC = 9
F:
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	dj = dh | kc
	i4 = base.I64_extend_i32_u(bC) + (base.I64_extend_i32_u(dj) + base.I64_extend_i32_u(p))
	if uint64(i4) <= uint64(base.I64_extend_i32_u(bB)) {
		dk = bC
		dl = dj
		goto E
	}
	kd = *(*int32)(unsafe.Add(a, uint32(w)+40))
	if uint64(base.I64_extend_i32_u(bB-kd)) < uint64(i4) {
		goto p
	}
	dk = bC
	dl = dj
E:
	*(*int32)(unsafe.Add(a, uint32(av))) = dl
	a3 = dk
d:
	ke = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bF = a3
	bG = av
	bH = ke
	bI = bA
	S = fq
	goto m
bF:
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(df+bz))))
	bD = kf
	bE = 2
	goto bq
by:
	df = p + 1
	j0 = base.B2i32(uint32(df) < uint32(H))
	if uint32(df) < uint32(H) {
		goto bF
	}
	bF = 0
	bG = H
	bH = a2
	bI = bA
	S = j0
	goto m
p:
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(av))) = fB
	a3 = fB
	goto d
bA:
	ft = p + 4
	if uint32(bB) <= uint32(ft) {
		goto p
	}
	fu = *(*int32)(unsafe.Add(a, uint32(w)))
	dg = fu + p
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(dg+2))))
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(dg+1))))
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(dg+3))))
	dh = j2<<16 | j3<<24 | j4<<8
	di = ft + fu
	bC = 5
	goto F
bz:
	fr = p + 2
	if uint32(bB) <= uint32(fr) {
		goto p
	}
	fs = *(*int32)(unsafe.Add(a, uint32(w)))
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(p+fs+1))))
	dh = j1 << 8
	di = fs + fr
	bC = 3
	goto F
bB:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(av))) = fw
	a3 = fw
	goto d
bC:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(av))) = fy
	a3 = fy
	goto d
bD:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(av))) = fz
	a3 = fz
	goto d
bE:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(av))) = fA
	a3 = fA
	goto d
br:
	kg = *(*int32)(unsafe.Add(a, uint32(w)+40))
	if uint64(base.I64_extend_i32_u(H-kg)) < uint64(i5) {
		bF = 0
		bG = H
		bH = a2
		bI = bD
		S = bE
		goto m
	}
	goto bs
bt:
	bN = 0
	a7 = dm
	bO = bG
	bP = C
	bQ = bI
	bR = bz
	bS = S
	goto n
bu:
	if cr == 12 {
		goto bG
	}
	a5 = g + 28
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch cr - 13 {
	case 0:
		goto bH
	case 1:
		goto bI
	default:
	}
	fH = c + 8
	if uint32(bJ) <= uint32(fH) {
		goto bJ
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(b)))
	ax = fJ + c
	km = int32(*(*uint8)(unsafe.Add(a, uint32(ax+1))))
	if km != 0 {
		goto bK
	}
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(ax+2))))
	if kn != 0 {
		goto bL
	}
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(ax+3))))
	if ko != 0 {
		goto bM
	}
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(ax+4))))
	if kp != 0 {
		dt = 0
		du = 0
		goto G
	}
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(ax+6))))
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(ax+5))))
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(ax+7))))
	dq = kq<<16 | kr<<24 | ks<<8
	dr = fH + fJ
	bK = 9
H:
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	ds = dq | kt
	i6 = base.I64_extend_i32_u(bK) + (base.I64_extend_i32_u(ds) + base.I64_extend_i32_u(c))
	if uint64(i6) <= uint64(base.I64_extend_i32_u(bJ)) {
		dt = bK
		du = ds
		goto G
	}
	ku = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint64(base.I64_extend_i32_u(bJ-ku)) < uint64(i6) {
		goto q
	}
	dt = bK
	du = ds
G:
	*(*int32)(unsafe.Add(a, uint32(a5))) = du
	a6 = dt
e:
	kv = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bN = a6
	a7 = kv
	bO = cr
	bP = C
	bQ = a4
	bR = dn
	bS = S
	goto n
bN:
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(do+a4))))
	bL = kw
	bM = 2
	goto bv
bG:
	do = c + 1
	kh = base.B2i32(uint32(do) < uint32(C))
	if uint32(do) < uint32(C) {
		goto bN
	}
	bN = 0
	a7 = dm
	bO = kh
	bP = C
	bQ = a4
	bR = dn
	bS = S
	goto n
q:
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(a5))) = fN
	a6 = fN
	goto e
bI:
	fF = c + 4
	if uint32(bJ) <= uint32(fF) {
		goto q
	}
	fG = *(*int32)(unsafe.Add(a, uint32(b)))
	dp = fG + c
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(dp+2))))
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(dp+1))))
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(dp+3))))
	dq = kj<<16 | kk<<24 | kl<<8
	dr = fF + fG
	bK = 5
	goto H
bH:
	fD = c + 2
	if uint32(bJ) <= uint32(fD) {
		goto q
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b)))
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(c+fE+1))))
	dq = ki << 8
	dr = fE + fD
	bK = 3
	goto H
bJ:
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(a5))) = fI
	a6 = fI
	goto e
bK:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(a5))) = fK
	a6 = fK
	goto e
bL:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(a5))) = fL
	a6 = fL
	goto e
bM:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(a5))) = fM
	a6 = fM
	goto e
bw:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	fO = base.B2i32(uint64(base.I64_extend_i32_u(C-cs)) < uint64(ff))
	if uint64(base.I64_extend_i32_u(C-cs)) < uint64(ff) {
		bN = 0
		a7 = dm
		bO = bL
		bP = fO
		bQ = a4
		bR = bM
		bS = cs
		goto n
	}
	fP = fO
	fQ = cs
	goto bx
aq:
	m.StepsLeft = e - 1
	Fn2839(m, b, c, ct, cp, bT)
	a = m.M
	e = m.StepsLeft
	ky = m.G1
	if ky == 1 {
		X = ct
		Y = dv
		Z = dw
		aa = bT
		ab = cp
		ac = dx
		ad = dy
		ae = dz
		af = dA
		ag = bm
		ah = bn
		ai = cl
		aj = bo
		ak = bp
		al = cm
		am = cn
		an = bq
		ao = br
		ap = bs
		aq = bt
		ar = bu
		as = bv
		at = bw
		au = 0
		goto b
	}
	goto ar
at:
	fU = *(*int32)(unsafe.Add(a, uint32(b)))
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(fU+c))))
	bU = fV
	cw = base.B2i32(fV&15 == 12)
	a9 = fU
	goto au
av:
	if cw != 0 {
		gj = bU
		gk = cw
		gl = a9
		gm = cu
		gn = dB
		gp = cv
		goto aB
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(ay) <= uint32(c) {
		gc = cu
		gd = cv
		goto I
	}
	bV = int32(uint32(bU) >> 4)
	bW = base.B2i32(uint32(bU) < 192)
	if bW == 0 {
		goto bO
	}
	dC = 1
	bX = bV
bP:
	dc = base.I64_extend_i32_u(dC) + (base.I64_extend_i32_u(c) + base.I64_extend_i32_u(bX)&255)
	kD = base.B2i32(uint64(dc) <= uint64(base.I64_extend_i32_u(ay)))
	if uint64(dc) <= uint64(base.I64_extend_i32_u(ay)) {
		fZ = kD
		goto J
	}
	fX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	fY = base.B2i32(uint64(dc) <= uint64(base.I64_extend_i32_u(ay-fX)))
	if uint64(dc) <= uint64(base.I64_extend_i32_u(ay-fX)) {
		fZ = fY
		goto J
	}
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = dD
	cx = dD
	cy = dD
	cz = fY
	cA = bX
	cB = bW
r:
	cC = cx
	cD = c + cy
	dL = cz
	dM = cA
	dN = ay
	dO = cB
	goto aw
I:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = dK
	cx = dK
	cy = dK
	cz = a9
	cA = gc
	cB = gd
	goto r
bQ:
	ba = g + 28
	bY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch bV - 13 {
	case 0:
		goto bR
	case 1:
		goto bS
	default:
	}
	f5 = c + 8
	if uint32(bY) <= uint32(f5) {
		goto bT
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(b)))
	az = f7 + c
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(az+1))))
	if kI != 0 {
		goto bU
	}
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(az+2))))
	if kJ != 0 {
		goto bV
	}
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(az+3))))
	if kK != 0 {
		goto bW
	}
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(az+4))))
	if kL != 0 {
		dI = 0
		dJ = 0
		goto K
	}
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(az+6))))
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(az+5))))
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(az+7))))
	dF = kM<<16 | kN<<24 | kO<<8
	dG = f5 + f7
	bZ = 9
L:
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	dH = dF | kP
	i7 = base.I64_extend_i32_u(bZ) + (base.I64_extend_i32_u(dH) + base.I64_extend_i32_u(c))
	if uint64(i7) <= uint64(base.I64_extend_i32_u(bY)) {
		dI = bZ
		dJ = dH
		goto K
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint64(base.I64_extend_i32_u(bY-kQ)) < uint64(i7) {
		goto s
	}
	dI = bZ
	dJ = dH
K:
	*(*int32)(unsafe.Add(a, uint32(ba))) = dJ
	bb = dI
f:
	kR = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cx = kR
	cy = bb
	cz = a9
	cA = bV
	cB = bW
	goto r
bO:
	if bV != 12 {
		goto bQ
	}
	fW = c + 1
	if uint32(ay) <= uint32(fW) {
		gc = bV
		gd = bW
		goto I
	}
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(fW+a9))))
	dC = 2
	bX = kC
	goto bP
J:
	f0 = bX & 255
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = f0
	cx = f0
	cy = dC
	cz = fZ
	cA = bX
	cB = bW
	goto r
s:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(ba))) = gb
	bb = gb
	goto f
bS:
	f3 = c + 4
	if uint32(bY) <= uint32(f3) {
		goto s
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(b)))
	dE = f4 + c
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(dE+2))))
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(dE+1))))
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(dE+3))))
	dF = kF<<16 | kG<<24 | kH<<8
	dG = f3 + f4
	bZ = 5
	goto L
bR:
	f1 = c + 2
	if uint32(bY) <= uint32(f1) {
		goto s
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b)))
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(c+f2+1))))
	dF = kE << 8
	dG = f2 + f1
	bZ = 3
	goto L
bT:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(ba))) = f6
	bb = f6
	goto f
bU:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(ba))) = f8
	bb = f8
	goto f
bV:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(ba))) = f9
	bb = f9
	goto f
bW:
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(ba))) = ga
	bb = ga
	goto f
ax:
	ge = 0
	m.StepsLeft = e - 1
	Fn2839(m, b, cD, cC, ge, ge)
	a = m.M
	e = m.StepsLeft
	gf = 1
	kT = m.G1
	if kT == gf {
		X = f
		Y = l
		Z = a8
		aa = cC
		ab = cD
		ac = dL
		ad = dM
		ae = dN
		af = dO
		ag = bm
		ah = bn
		ai = cl
		aj = bo
		ak = bp
		al = cm
		am = cn
		an = bq
		ao = br
		ap = bs
		aq = bt
		ar = bu
		as = bv
		at = bw
		au = gf
		goto b
	}
	goto ay
az:
	kV = *(*int32)(unsafe.Add(a, uint32(b)))
	dP = kV + c
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	gg = kW&240 | 12
	*(*uint8)(unsafe.Add(a, uint32(dP))) = uint8(gg)
	gh = dP
	gi = gg
	goto aA
aC:
	cE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(cE) <= uint32(l) {
		goto bX
	}
	gq = *(*int32)(unsafe.Add(a, uint32(f)))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(gq+l))))
	dQ = int32(uint32(gr) >> 4)
	if 192 <= uint32(gr) {
		goto bY
	}
	dR = dQ
	cF = 1
bZ:
	gt = dR & 255
	i8 = base.I64_extend_i32_u(cF) + (base.I64_extend_i32_u(l) + base.I64_extend_i32_u(dR)&255)
	if uint64(i8) <= uint64(base.I64_extend_i32_u(cE)) {
		cG = cF
		cH = gt
		goto t
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if uint64(i8) <= uint64(base.I64_extend_i32_u(cE-kZ)) {
		cG = cF
		cH = gt
		goto t
	}
	d = 2
	goto a
bX:
	d = 2
	goto a
t:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(aC) <= uint32(c) {
		goto b0
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(dY+c))))
	cI = int32(uint32(gF) >> 4)
	if 192 <= uint32(gF) {
		goto b1
	}
	b2 = cI
	cJ = 1
b2:
	gI = b2 & 255
	dd = base.I64_extend_i32_u(cJ) + (base.I64_extend_i32_u(c) + base.I64_extend_i32_u(b2)&255)
	lf = base.B2i32(uint64(dd) <= uint64(base.I64_extend_i32_u(aC)))
	if uint64(dd) <= uint64(base.I64_extend_i32_u(aC)) {
		d6 = b2
		d7 = aC
		d8 = cJ
		d9 = gI
		ea = lf
		goto u
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	lg = base.B2i32(uint64(dd) <= uint64(base.I64_extend_i32_u(aC-dZ)))
	if uint64(dd) <= uint64(base.I64_extend_i32_u(aC-dZ)) {
		d6 = b2
		d7 = lg
		d8 = cJ
		d9 = gI
		ea = dZ
		goto u
	}
	d = 1
	goto a
b3:
	bc = g + 28
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	switch dQ - 13 {
	case 0:
		goto b4
	case 1:
		goto b5
	default:
	}
	gy = l + 8
	if uint32(b0) <= uint32(gy) {
		goto b6
	}
	gA = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = gA + l
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(aA+1))))
	if k4 != 0 {
		goto b7
	}
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(aA+2))))
	if k5 != 0 {
		goto b8
	}
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(aA+3))))
	if k6 != 0 {
		goto b9
	}
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(aA+4))))
	if k7 != 0 {
		dW = 0
		dX = 0
		goto M
	}
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(aA+6))))
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(aA+5))))
	la = int32(*(*uint8)(unsafe.Add(a, uint32(aA+7))))
	dT = k8<<16 | k9<<24 | la<<8
	dU = gy + gA
	b1 = 9
N:
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	dV = dT | lb
	i9 = base.I64_extend_i32_u(b1) + (base.I64_extend_i32_u(dV) + base.I64_extend_i32_u(l))
	if uint64(i9) <= uint64(base.I64_extend_i32_u(b0)) {
		dW = b1
		dX = dV
		goto M
	}
	lc = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if uint64(base.I64_extend_i32_u(b0-lc)) < uint64(i9) {
		goto v
	}
	dW = b1
	dX = dV
M:
	*(*int32)(unsafe.Add(a, uint32(bc))) = dX
	aB = dW
g:
	if aB == 0 {
		goto ca
	}
	ld = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cG = aB
	cH = ld
	goto t
bY:
	if dQ != 12 {
		goto b3
	}
	gs = l + 1
	if !(uint32(cE) <= uint32(gs)) {
		kY = int32(*(*uint8)(unsafe.Add(a, uint32(gs+gq))))
		dR = kY
		cF = 2
		goto bZ
	}
	d = 2
	goto a
v:
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(bc))) = gE
	aB = gE
	goto g
b5:
	gw = l + 4
	if uint32(b0) <= uint32(gw) {
		goto v
	}
	gx = *(*int32)(unsafe.Add(a, uint32(f)))
	dS = gx + l
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(dS+2))))
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(dS+1))))
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(dS+3))))
	dT = k1<<16 | k2<<24 | k3<<8
	dU = gw + gx
	b1 = 5
	goto N
b4:
	gu = l + 2
	if uint32(b0) <= uint32(gu) {
		goto v
	}
	gv = *(*int32)(unsafe.Add(a, uint32(f)))
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(l+gv+1))))
	dT = k0 << 8
	dU = gv + gu
	b1 = 3
	goto N
b6:
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(bc))) = gz
	aB = gz
	goto g
b7:
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(bc))) = gB
	aB = gB
	goto g
b8:
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(bc))) = gC
	aB = gC
	goto g
b9:
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(bc))) = gD
	aB = gD
	goto g
ca:
	d = 2
	goto a
b0:
	d = 1
	goto a
u:
	eb = l + cG
	gU = eb + cH
	cK = base.B2i32(uint32(gU) <= uint32(eb))
	ec = d6
	ed = d7
	ee = cG
	cL = d8
	ef = cH
	cM = d9
	eg = ea
	eh = dY
	ei = eb
	x = gU
	goto aD
cb:
	aD = g + 28
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch cI - 13 {
	case 0:
		goto cc
	case 1:
		goto cd
	default:
	}
	gN = c + 8
	if uint32(b3) <= uint32(gN) {
		goto ce
	}
	gP = *(*int32)(unsafe.Add(a, uint32(b)))
	aE = gP + c
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(aE+1))))
	if ll != 0 {
		goto cf
	}
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(aE+2))))
	if lm != 0 {
		goto cg
	}
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(aE+3))))
	if ln != 0 {
		goto ch
	}
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(aE+4))))
	if lo != 0 {
		d4 = 0
		d5 = 0
		goto O
	}
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(aE+6))))
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(aE+5))))
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(aE+7))))
	d1 = lp<<16 | lq<<24 | lr<<8
	d2 = gN + gP
	b4 = 9
P:
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	d3 = d1 | ls
	ja = base.I64_extend_i32_u(b4) + (base.I64_extend_i32_u(d3) + base.I64_extend_i32_u(c))
	if uint64(ja) <= uint64(base.I64_extend_i32_u(b3)) {
		d4 = b4
		d5 = d3
		goto O
	}
	lt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint64(base.I64_extend_i32_u(b3-lt)) < uint64(ja) {
		goto w
	}
	d4 = b4
	d5 = d3
O:
	*(*int32)(unsafe.Add(a, uint32(aD))) = d5
	aF = d4
h:
	if aF == 0 {
		goto ci
	}
	lu = *(*int32)(unsafe.Add(a, uint32(g)+28))
	d6 = cI
	d7 = aD
	d8 = aF
	d9 = lu
	ea = bm
	goto u
b1:
	if cI != 12 {
		goto cb
	}
	gG = 1
	gH = c + gG
	if uint32(aC) <= uint32(gH) {
		d = gG
		goto a
	}
	le = int32(*(*uint8)(unsafe.Add(a, uint32(gH+dY))))
	b2 = le
	cJ = 2
	goto b2
w:
	gT = 0
	*(*int32)(unsafe.Add(a, uint32(aD))) = gT
	aF = gT
	goto h
cd:
	gL = c + 4
	if uint32(b3) <= uint32(gL) {
		goto w
	}
	gM = *(*int32)(unsafe.Add(a, uint32(b)))
	d0 = gM + c
	li = int32(*(*uint8)(unsafe.Add(a, uint32(d0+2))))
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(d0+1))))
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(d0+3))))
	d1 = li<<16 | lj<<24 | lk<<8
	d2 = gL + gM
	b4 = 5
	goto P
cc:
	gJ = c + 2
	if uint32(b3) <= uint32(gJ) {
		goto w
	}
	gK = *(*int32)(unsafe.Add(a, uint32(b)))
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(c+gK+1))))
	d1 = lh << 8
	d2 = gK + gJ
	b4 = 3
	goto P
ce:
	gO = 0
	*(*int32)(unsafe.Add(a, uint32(aD))) = gO
	aF = gO
	goto h
cf:
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(aD))) = gQ
	aF = gQ
	goto h
cg:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(aD))) = gR
	aF = gR
	goto h
ch:
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(aD))) = gS
	aF = gS
	goto h
ci:
	d = 1
	goto a
aE:
	if cK != 0 {
		iA = cK
		iB = a8
		c8 = ec
		iC = ed
		iD = ee
		iE = cL
		iF = ef
		iG = cM
		iH = eg
		iI = bn
		iJ = eh
		iK = bo
		iL = bp
		iM = ei
		iN = bq
		iO = br
		iP = bs
		iQ = bt
		iR = bu
		iS = bv
		iT = bw
		goto bg
	}
	gV = c + cL
	I = a8 + 1
	J = gV
	K = base.B2i32(999 < uint32(a8))
	T = gV + cM
	goto aF
aH:
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(b5+n))))
	ha = el & 15
	if uint32(ha-11) < 4294967292 {
		goto cj
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(U) <= uint32(n) {
		goto ck
	}
	em = int32(uint32(el) >> 4)
	if 192 <= uint32(el) {
		goto cl
	}
	en = em
	eo = 1
cm:
	jb = base.I64_extend_i32_u(eo) + (base.I64_extend_i32_u(n) + base.I64_extend_i32_u(en)&255)
	if uint64(jb) <= uint64(base.I64_extend_i32_u(U)) {
		goto Q
	}
	ly = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if uint64(jb) <= uint64(base.I64_extend_i32_u(U-ly)) {
		goto Q
	}
	d = 2
	goto a
cj:
	d = 2
	goto a
ck:
	d = 2
	goto a
R:
	ho = n + ew
	q = ev + ho
	if uint32(x) <= uint32(q) {
		goto cn
	}
	if uint32(U) <= uint32(q) {
		goto co
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(b5+q))))
	cN = int32(uint32(ex) >> 4)
	if 192 <= uint32(ex) {
		goto cp
	}
	cO = cN
	ey = 1
cq:
	jd = base.I64_extend_i32_u(ey) + (base.I64_extend_i32_u(q) + base.I64_extend_i32_u(cO)&255)
	if uint64(jd) <= uint64(base.I64_extend_i32_u(U)) {
		goto S
	}
	lO = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if uint64(jd) <= uint64(base.I64_extend_i32_u(U-lO)) {
		goto S
	}
	d = 2
	goto a
cr:
	bd = g + 16
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	switch em - 13 {
	case 0:
		goto cs
	case 1:
		goto ct
	default:
	}
	hh = n + 8
	if uint32(b6) <= uint32(hh) {
		goto cu
	}
	hj = *(*int32)(unsafe.Add(a, uint32(f)))
	aG = hj + n
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(aG+1))))
	if lD != 0 {
		goto cv
	}
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(aG+2))))
	if lE != 0 {
		goto cw
	}
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(aG+3))))
	if lF != 0 {
		goto cx
	}
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(aG+4))))
	if lG != 0 {
		et = 0
		eu = 0
		goto T
	}
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+6))))
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(aG+5))))
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(aG+7))))
	eq = lH<<16 | lI<<24 | lJ<<8
	er = hh + hj
	b7 = 9
U:
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	es = eq | lK
	jc = base.I64_extend_i32_u(b7) + (base.I64_extend_i32_u(es) + base.I64_extend_i32_u(n))
	if uint64(jc) <= uint64(base.I64_extend_i32_u(b6)) {
		et = b7
		eu = es
		goto T
	}
	lL = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if uint64(base.I64_extend_i32_u(b6-lL)) < uint64(jc) {
		goto x
	}
	et = b7
	eu = es
T:
	*(*int32)(unsafe.Add(a, uint32(bd))) = eu
	aH = et
i:
	if aH == 0 {
		goto cy
	}
	lM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ev = lM
	ew = aH
	goto R
cl:
	if em != 12 {
		goto cr
	}
	hb = n + 1
	if !(uint32(U) <= uint32(hb)) {
		lx = int32(*(*uint8)(unsafe.Add(a, uint32(hb+b5))))
		en = lx
		eo = 2
		goto cm
	}
	d = 2
	goto a
Q:
	hc = en & 255
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = hc
	ev = hc
	ew = eo
	goto R
x:
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(bd))) = hn
	aH = hn
	goto i
ct:
	hf = n + 4
	if uint32(b6) <= uint32(hf) {
		goto x
	}
	hg = *(*int32)(unsafe.Add(a, uint32(f)))
	ep = hg + n
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(ep+2))))
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(ep+1))))
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(ep+3))))
	eq = lA<<16 | lB<<24 | lC<<8
	er = hf + hg
	b7 = 5
	goto U
cs:
	hd = n + 2
	if uint32(b6) <= uint32(hd) {
		goto x
	}
	he = *(*int32)(unsafe.Add(a, uint32(f)))
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(n+he+1))))
	eq = lz << 8
	er = he + hd
	b7 = 3
	goto U
cu:
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(bd))) = hi
	aH = hi
	goto i
cv:
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(bd))) = hk
	aH = hk
	goto i
cw:
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(bd))) = hl
	aH = hl
	goto i
cx:
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(bd))) = hm
	aH = hm
	goto i
cy:
	d = 2
	goto a
cn:
	d = 2
	goto a
co:
	d = 2
	goto a
V:
	hE = hC + eF
	hF = hE + q
	if uint32(x) < uint32(hF) {
		goto cz
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	hH = T + hG
	cP = base.B2i32(uint32(J) < uint32(hH))
	y = hH
	eG = hD
	eH = eF
	cQ = b5
	cR = ho
	cS = ha
	D = n
	z = q
	s = ev
	L = ew
	E = hF
	F = ex
	v = hE
	A = hG
	goto aI
cA:
	be = g + 12
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	switch cN - 13 {
	case 0:
		goto cB
	case 1:
		goto cC
	default:
	}
	hv = q + 8
	if uint32(b8) <= uint32(hv) {
		goto cD
	}
	hx = *(*int32)(unsafe.Add(a, uint32(f)))
	aI = hx + q
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(aI+1))))
	if lT != 0 {
		goto cE
	}
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(aI+2))))
	if lU != 0 {
		goto cF
	}
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(aI+3))))
	if lV != 0 {
		goto cG
	}
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(aI+4))))
	if lW != 0 {
		eD = 0
		eE = 0
		goto W
	}
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(aI+6))))
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(aI+5))))
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(aI+7))))
	eA = lX<<16 | lY<<24 | lZ<<8
	eB = hv + hx
	b9 = 9
X:
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(eB))))
	eC = eA | l5
	je = base.I64_extend_i32_u(b9) + (base.I64_extend_i32_u(eC) + base.I64_extend_i32_u(q))
	if uint64(je) <= uint64(base.I64_extend_i32_u(b8)) {
		eD = b9
		eE = eC
		goto W
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if uint64(base.I64_extend_i32_u(b8-l6)) < uint64(je) {
		goto y
	}
	eD = b9
	eE = eC
W:
	*(*int32)(unsafe.Add(a, uint32(be))) = eE
	aJ = eD
j:
	if aJ == 0 {
		goto cH
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	hC = l7
	hD = cN
	eF = aJ
	goto V
cp:
	if cN != 12 {
		goto cA
	}
	hp = q + 1
	if !(uint32(U) <= uint32(hp)) {
		lN = int32(*(*uint8)(unsafe.Add(a, uint32(hp+b5))))
		cO = lN
		ey = 2
		goto cq
	}
	d = 2
	goto a
S:
	hq = cO & 255
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = hq
	hC = hq
	hD = cO
	eF = ey
	goto V
y:
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(be))) = hB
	aJ = hB
	goto j
cC:
	ht = q + 4
	if uint32(b8) <= uint32(ht) {
		goto y
	}
	hu = *(*int32)(unsafe.Add(a, uint32(f)))
	ez = hu + q
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(ez+2))))
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(ez+1))))
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(ez+3))))
	eA = lQ<<16 | lR<<24 | lS<<8
	eB = ht + hu
	b9 = 5
	goto X
cB:
	hr = q + 2
	if uint32(b8) <= uint32(hr) {
		goto y
	}
	hs = *(*int32)(unsafe.Add(a, uint32(f)))
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(q+hs+1))))
	eA = lP << 8
	eB = hs + hr
	b9 = 3
	goto X
cD:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(be))) = hw
	aJ = hw
	goto j
cE:
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(be))) = hy
	aJ = hy
	goto j
cF:
	hz = 0
	*(*int32)(unsafe.Add(a, uint32(be))) = hz
	aJ = hz
	goto j
cG:
	hA = 0
	*(*int32)(unsafe.Add(a, uint32(be))) = hA
	aJ = hA
	goto j
cH:
	d = 2
	goto a
cz:
	d = 2
	goto a
aJ:
	if cP == 0 {
		goto cI
	}
	hI = base.B2i32(cS == 7) | base.B2i32(cS == 10)
	hJ = cQ + cR
	ca = *(*int32)(unsafe.Add(a, uint32(b)))
	k = J
cJ:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	aK = 1
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(k+ca))))
	eJ = eI & 15
	if uint32(eJ-11) < 4294967292 {
		d = aK
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(V) <= uint32(k) {
		d = aK
		goto a
	}
	eK = int32(uint32(eI) >> 4)
	if 192 <= uint32(eI) {
		goto cK
	}
	eL = eK
	eM = 1
cL:
	jf = base.I64_extend_i32_u(eM) + (base.I64_extend_i32_u(k) + base.I64_extend_i32_u(eL)&255)
	if uint64(jf) <= uint64(base.I64_extend_i32_u(V)) {
		goto Y
	}
	if uint64(jf) <= uint64(base.I64_extend_i32_u(V-A)) {
		goto Y
	}
	d = aK
	goto a
cI:
	cZ = cP
	t = y
	N = eG
	c0 = eH
	W = cQ
	O = cR
	B = F & 15
	P = ej
	Q = ek
	goto D
cM:
	ik = F & 15
	il = base.B2i32(uint32(y) <= uint32(cX))
	if uint32(y) <= uint32(cX) {
		cZ = o
		t = y
		N = cU
		c0 = il
		W = k
		O = cT
		B = ik
		P = cV
		Q = bg
		goto D
	}
	e5 = o
	bi = cU
	bj = il
	aP = k
	aQ = cT
	aR = ik
	aS = cV
	aT = bg
	goto aK
Z:
	hX = k + cT
	o = hX + bg
	if uint32(y) <= uint32(o) {
		d = aK
		goto a
	}
	if uint32(V) <= uint32(o) {
		d = aK
		goto a
	}
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(o+ca))))
	eT = int32(uint32(hY) >> 4)
	if 192 <= uint32(hY) {
		goto cN
	}
	eU = eT
	eV = 1
cO:
	jh = base.I64_extend_i32_u(eV) + (base.I64_extend_i32_u(o) + base.I64_extend_i32_u(eU)&255)
	if uint64(jh) <= uint64(base.I64_extend_i32_u(V)) {
		goto aa
	}
	if uint64(jh) <= uint64(base.I64_extend_i32_u(V-A)) {
		goto aa
	}
	d = 1
	goto a
cP:
	bf = g + 24
	cb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch eK - 13 {
	case 0:
		goto cQ
	case 1:
		goto cR
	default:
	}
	hQ = k + 8
	if uint32(cb) <= uint32(hQ) {
		goto cS
	}
	hS = *(*int32)(unsafe.Add(a, uint32(b)))
	aL = hS + k
	me = int32(*(*uint8)(unsafe.Add(a, uint32(aL+1))))
	if me != 0 {
		goto cT
	}
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(aL+2))))
	if mf != 0 {
		goto cU
	}
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(aL+3))))
	if mg != 0 {
		goto cV
	}
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(aL+4))))
	if mh != 0 {
		eR = 0
		eS = 0
		goto ab
	}
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(aL+6))))
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(aL+5))))
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(aL+7))))
	eO = mi<<16 | mj<<24 | mk<<8
	eP = hQ + hS
	cc = 9
ac:
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(eP))))
	eQ = eO | ml
	jg = base.I64_extend_i32_u(cc) + (base.I64_extend_i32_u(eQ) + base.I64_extend_i32_u(k))
	if uint64(jg) <= uint64(base.I64_extend_i32_u(cb)) {
		eR = cc
		eS = eQ
		goto ab
	}
	mm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint64(base.I64_extend_i32_u(cb-mm)) < uint64(jg) {
		goto z
	}
	eR = cc
	eS = eQ
ab:
	*(*int32)(unsafe.Add(a, uint32(bf))) = eS
	aM = eR
k:
	if aM == 0 {
		goto cW
	}
	mn = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cT = aM
	bg = mn
	goto Z
cK:
	if eK != 12 {
		goto cP
	}
	hK = k + 1
	if uint32(V) <= uint32(hK) {
		d = aK
		goto a
	}
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(hK+ca))))
	eL = l9
	eM = 2
	goto cL
Y:
	hL = eL & 255
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = hL
	cT = eM
	bg = hL
	goto Z
z:
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(bf))) = hW
	aM = hW
	goto k
cR:
	hO = k + 4
	if uint32(cb) <= uint32(hO) {
		goto z
	}
	hP = *(*int32)(unsafe.Add(a, uint32(b)))
	eN = hP + k
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(eN+2))))
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(eN+1))))
	md = int32(*(*uint8)(unsafe.Add(a, uint32(eN+3))))
	eO = mb<<16 | mc<<24 | md<<8
	eP = hO + hP
	cc = 5
	goto ac
cQ:
	hM = k + 2
	if uint32(cb) <= uint32(hM) {
		goto z
	}
	hN = *(*int32)(unsafe.Add(a, uint32(b)))
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(k+hN+1))))
	eO = ma << 8
	eP = hN + hM
	cc = 3
	goto ac
cS:
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(bf))) = hR
	aM = hR
	goto k
cT:
	hT = 0
	*(*int32)(unsafe.Add(a, uint32(bf))) = hT
	aM = hT
	goto k
cU:
	hU = 0
	*(*int32)(unsafe.Add(a, uint32(bf))) = hU
	aM = hU
	goto k
cV:
	hV = 0
	*(*int32)(unsafe.Add(a, uint32(bf))) = hV
	aM = hV
	goto k
cW:
	d = aK
	goto a
ad:
	cW = cU + (o + cV)
	if uint32(y) < uint32(cW) {
		goto cX
	}
	id = ca + hX
	ie = base.B2i32(eJ == 10) | base.B2i32(eJ == 7)
	if ie&hI != 0 {
		goto cY
	}
	m.StepsLeft = e - 1
	mF = Fn2840(m, hJ, s, hI, id, bg, ie)
	a = m.M
	e = m.StepsLeft
	if mF == 0 {
		goto A
	}
	cX = k
ae:
	goto cM
cZ:
	bh = g + 20
	cd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch eT - 13 {
	case 0:
		goto c0
	case 1:
		goto c1
	default:
	}
	h6 = o + 8
	if uint32(cd) <= uint32(h6) {
		goto c2
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(b)))
	aN = h8 + o
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(aN+1))))
	if mt != 0 {
		goto c3
	}
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(aN+2))))
	if mu != 0 {
		goto c4
	}
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(aN+3))))
	if mv != 0 {
		goto c5
	}
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(aN+4))))
	if mw != 0 {
		e0 = 0
		e1 = 0
		goto af
	}
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(aN+6))))
	my = int32(*(*uint8)(unsafe.Add(a, uint32(aN+5))))
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(aN+7))))
	eX = mx<<16 | my<<24 | mz<<8
	eY = h6 + h8
	ce = 9
ag:
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(eY))))
	eZ = eX | mA
	ji = base.I64_extend_i32_u(ce) + (base.I64_extend_i32_u(eZ) + base.I64_extend_i32_u(o))
	if uint64(ji) <= uint64(base.I64_extend_i32_u(cd)) {
		e0 = ce
		e1 = eZ
		goto af
	}
	mB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint64(base.I64_extend_i32_u(cd-mB)) < uint64(ji) {
		goto B
	}
	e0 = ce
	e1 = eZ
af:
	*(*int32)(unsafe.Add(a, uint32(bh))) = e1
	aO = e0
l:
	if aO == 0 {
		goto c6
	}
	mC = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cU = mC
	cV = aO
	goto ad
cN:
	if eT != 12 {
		goto cZ
	}
	hZ = 1
	h0 = o + hZ
	if uint32(V) <= uint32(h0) {
		d = hZ
		goto a
	}
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(ca+h0))))
	eU = mo
	eV = 2
	goto cO
aa:
	h1 = eU & 255
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = h1
	cU = h1
	cV = eV
	goto ad
B:
	ic = 0
	*(*int32)(unsafe.Add(a, uint32(bh))) = ic
	aO = ic
	goto l
c1:
	h4 = o + 4
	if uint32(cd) <= uint32(h4) {
		goto B
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(b)))
	eW = h5 + o
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(eW+2))))
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(eW+1))))
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(eW+3))))
	eX = mq<<16 | mr<<24 | ms<<8
	eY = h4 + h5
	ce = 5
	goto ag
c0:
	h2 = o + 2
	if uint32(cd) <= uint32(h2) {
		goto B
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(b)))
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(o+h3+1))))
	eX = mp << 8
	eY = h3 + h2
	ce = 3
	goto ag
c2:
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(bh))) = h7
	aO = h7
	goto l
c3:
	h9 = 0
	*(*int32)(unsafe.Add(a, uint32(bh))) = h9
	aO = h9
	goto l
c4:
	ia = 0
	*(*int32)(unsafe.Add(a, uint32(bh))) = ia
	aO = ia
	goto l
c5:
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(bh))) = ib
	aO = ib
	goto l
c6:
	d = 1
	goto a
cX:
	d = 1
	goto a
A:
	if uint32(cW) < uint32(y) {
		k = cW
		goto cJ
	}
	cX = cW
	goto ae
cY:
	if bg != s {
		goto A
	}
	if s != 0 {
		goto c7
	}
c8:
	ij = 0
c9:
	if ij != 0 {
		goto A
	}
	cX = k
	goto ae
c7:
	e2 = hJ
	e3 = id
	ig = s
da:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(e2))))
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(e3))))
	ih = mD - mE
	if ih != 0 {
		ij = ih
		goto c9
	}
	e4 = 1
	ii = ig - e4
	if ii != 0 {
		e2 = e2 + e4
		e3 = e3 + e4
		ig = ii
		goto da
	}
	goto c8
aL:
	if aR != 0 {
		cg = e5
		goto aQ
	}
	cf = bi + (aT + (aQ + aS))
	goto aM
aN:
	im = 0
	m.StepsLeft = e - 1
	Fn2839(m, b, aP, cf, im, im)
	a = m.M
	e = m.StepsLeft
	mI = m.G1
	if mI == 1 {
		X = f
		Y = cf
		Z = y
		aa = bi
		ab = bj
		ac = aP
		ad = aQ
		ae = aR
		af = aS
		ag = D
		ah = z
		ai = aT
		aj = s
		ak = L
		al = E
		am = x
		an = I
		ao = F
		ap = v
		aq = A
		ar = J
		as = K
		at = T
		au = 2
		goto b
	}
	goto aO
aP:
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	if mK == 0 {
		bk = cf
		aU = y
		aV = bi
		aW = bj
		aX = aP
		aY = aQ
		aZ = aR
		a0 = aS
		a1 = aT
		goto c
	}
	d = 3
	goto a
aR:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e6
	in = base.B2i32(K == e6)
	if in != e6 {
		cY = in
		goto aS
	}
	d = 4
	goto a
aT:
	m.StepsLeft = e - 1
	mN = Fn3524(m, b, cg, f, z, I)
	a = m.M
	e = m.StepsLeft
	mO = m.G1
	if mO == 1 {
		X = f
		Y = cg
		Z = cY
		aa = bi
		ab = bj
		ac = aP
		ad = aQ
		ae = aR
		af = aS
		ag = D
		ah = z
		ai = aT
		aj = s
		ak = L
		al = E
		am = x
		an = I
		ao = F
		ap = v
		aq = A
		ar = J
		as = K
		at = T
		au = 3
		goto b
	}
	ch = mN
	goto aU
aV:
	if ch != 0 {
		d = ch
		goto a
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A + mQ
	bk = cg
	aU = cY
	aV = ch
	aW = bj
	aX = aP
	aY = aQ
	aZ = aR
	a0 = aS
	a1 = aT
	goto c
aW:
	if B == 0 {
		bk = cZ
		aU = t
		aV = N
		aW = c0
		aX = W
		aY = O
		aZ = B
		a0 = P
		a1 = Q
		goto c
	}
	r = s + L
	c1 = base.B2i32(B == 12)
	goto aX
aY:
	if c1 != 0 {
		is = c1
		goto a3
	}
	c2 = r + v
	goto aZ
a0:
	io = 0
	m.StepsLeft = e - 1
	Fn2839(m, b, t, io, io, c2)
	a = m.M
	e = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		X = f
		Y = r
		Z = t
		aa = N
		ab = c2
		ac = W
		ad = O
		ae = B
		af = P
		ag = D
		ah = z
		ai = Q
		aj = s
		ak = L
		al = E
		am = x
		an = I
		ao = F
		ap = v
		aq = A
		ar = J
		as = K
		at = T
		au = 4
		goto b
	}
	goto a1
a2:
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	if mW != 0 {
		goto db
	}
	if r != 0 {
		goto dc
	}
	e7 = W
dd:
	mZ = base.B2i32(v == 0)
	if v == 0 {
		bk = r
		aU = t
		aV = N
		aW = mZ
		aX = e7
		aY = O
		aZ = B
		a0 = P
		a1 = Q
		goto c
	}
	iq = *(*int32)(unsafe.Add(a, uint32(b)))
	m0 = *(*int32)(unsafe.Add(a, uint32(f)))
	ir = z + m0
	base.MemoryCopy(m, iq+t+r, ir, v)
	bk = r
	aU = ir
	aV = N
	aW = iq
	aX = e7
	aY = O
	aZ = B
	a0 = P
	a1 = Q
	goto c
db:
	d = 3
	goto a
dc:
	mX = *(*int32)(unsafe.Add(a, uint32(b)))
	mY = *(*int32)(unsafe.Add(a, uint32(f)))
	ip = D + mY
	base.MemoryCopy(m, mX+t, ip, r)
	e7 = ip
	goto dd
a4:
	c3 = is
	goto a5
a6:
	it = 0
	m.StepsLeft = e - 1
	Fn2839(m, b, t, it, it, c3)
	a = m.M
	e = m.StepsLeft
	m3 = m.G1
	if m3 == 1 {
		X = f
		Y = r
		Z = t
		aa = N
		ab = c3
		ac = W
		ad = O
		ae = B
		af = P
		ag = D
		ah = z
		ai = Q
		aj = s
		ak = L
		al = E
		am = x
		an = I
		ao = F
		ap = v
		aq = A
		ar = J
		as = K
		at = T
		au = 5
		goto b
	}
	goto a7
a8:
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	if m5 != 0 {
		goto de
	}
	if r != 0 {
		goto df
	}
	iv = W
dg:
	iw = r + t
	m8 = *(*int32)(unsafe.Add(a, uint32(b)))
	c4 = 0
	*(*uint8)(unsafe.Add(a, uint32(iw+m8))) = uint8(c4)
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c4
	ix = base.B2i32(K == c4)
	if ix == c4 {
		goto dh
	}
	c5 = iw
	e8 = ix
	c6 = m9
	e9 = iv
	goto a9
de:
	d = 3
	goto a
df:
	m6 = *(*int32)(unsafe.Add(a, uint32(b)))
	m7 = *(*int32)(unsafe.Add(a, uint32(f)))
	iu = D + m7
	base.MemoryCopy(m, m6+t, iu, r)
	iv = iu
	goto dg
dh:
	d = 4
	goto a
ba:
	m.StepsLeft = e - 1
	nb = Fn3524(m, b, c5, f, z, I)
	a = m.M
	e = m.StepsLeft
	nc = m.G1
	if nc == 1 {
		X = f
		Y = c5
		Z = e8
		aa = N
		ab = c6
		ac = e9
		ad = O
		ae = B
		af = P
		ag = D
		ah = z
		ai = Q
		aj = s
		ak = L
		al = E
		am = x
		an = I
		ao = F
		ap = v
		aq = A
		ar = J
		as = K
		at = T
		au = 6
		goto b
	}
	c7 = nb
	goto bb
bc:
	if c7 != 0 {
		d = c7
		goto a
	}
	ne = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c6 + ne
	goto bd
be:
	iy = base.B2i32(uint32(E) < uint32(x))
	if uint32(E) < uint32(x) {
		gW = iy
		gX = aU
		gY = aV
		gZ = aW
		g0 = aX
		g1 = aY
		g2 = aZ
		ej = a0
		g3 = D
		g4 = z
		ek = a1
		g5 = s
		g6 = L
		n = E
		g7 = F
		g8 = v
		g9 = A
		goto aG
	}
	iz = iy
	goto bf
bh:
	nh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if nh == 0 {
		fe = c8
		goto C
	}
	goto bi
bj:
	bl = 0
	nj = m.G1
	if nj == 2 {
		goto di
	}
	u = b
	R = c
	iU = bl
	iV = bl
dj:
	ns = m.G1
	if ns == 2 {
		goto dk
	}
	iW = bl
dl:
	nz = m.G1
	if nz == 0 {
		goto dm
	}
	fc = iU
	fd = iV
dn:
	nH = m.G1
	i0 = 0
	if base.B2i32(nH == i0)|base.B2i32(iW == i0) != 0 {
		goto do
	}
	i1 = R
dp:
	nK = m.G1
	if nK == 0 {
		goto dq
	}
ah:
	nV = m.G1
	if nV == 1 {
		X = f
		Y = iA
		Z = iB
		aa = c8
		ab = iC
		ac = iD
		ad = iE
		ae = iF
		af = iG
		ag = iH
		ah = iI
		ai = iJ
		aj = iK
		ak = iL
		al = iM
		am = x
		an = iN
		ao = iO
		ap = iP
		aq = iQ
		ar = iR
		as = iS
		at = iT
		au = 7
		goto b
	}
	goto bk
di:
	nk = m.G2
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = nm - 16
	nn = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(nn)))
	no = *(*int32)(unsafe.Add(a, uint32(c9)))
	np = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	nq = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	nr = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	u = no
	R = nr
	iU = np
	iV = nq
	goto dj
dr:
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = 0
	nO = m.G2
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = nQ + 4
	nR = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(db))) = u
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(db)+8)) = fc
	*(*int32)(unsafe.Add(a, uint32(db)+12)) = fd
	nS = m.G2
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = nU + 16
	goto ah
dk:
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv - 4
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	iW = ny
	goto dl
dm:
	nA = m.G0
	da = nA - 16
	m.G0 = da
	nB = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ci
	if uint32(ci) <= uint32(R) {
		cj = bl
		goto o
	}
	iX = *(*int32)(unsafe.Add(a, uint32(u)))
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(iX+R))))
	fa = int32(uint32(iY) >> 4)
	if 192 <= uint32(iY) {
		goto ds
	}
	fb = fa
	jj = 1
dt:
	jk = jj + (base.I64_extend_i32_u(R) + base.I64_extend_i32_u(fb)&255)
	if uint64(base.I64_extend_i32_u(ci)) < uint64(jk) {
		goto du
	}
dv:
	cj = fb & 255
o:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = nB
	nG = *(*int32)(unsafe.Add(a, uint32(u)+40))
	fc = cj + nG
	fd = da
	goto dn
dw:
	m.StepsLeft = e - 1
	nE = Fn2828(m, u, R, da+12, fa)
	a = m.M
	e = m.StepsLeft
	nF = *(*int32)(unsafe.Add(a, uint32(da)+12))
	cj = nF
	goto o
ds:
	if fa != 12 {
		goto dw
	}
	iZ = R + 1
	if uint32(ci) <= uint32(iZ) {
		cj = bl
		goto o
	}
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(iZ+iX))))
	fb = nC
	jj = 2
	goto dt
du:
	nD = *(*int32)(unsafe.Add(a, uint32(u)+40))
	if uint64(base.I64_extend_i32_u(ci-nD)) < uint64(jk) {
		cj = bl
		goto o
	}
	goto dv
do:
	m.StepsLeft = e - 1
	nI = Fn2852(m, u, R, fc)
	a = m.M
	e = m.StepsLeft
	nJ = m.G1
	if nJ == 1 {
		goto dr
	}
	i1 = nI
	goto dp
dq:
	nL = *(*int32)(unsafe.Add(a, uint32(u)+40))
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = nL + i1
	m.G0 = fd + 16
	goto ah
bl:
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	if nX != 0 {
		goto dx
	}
	i2 = 0
dy:
	i3 = i2
	goto bm
dx:
	i2 = 3
	goto dy
bn:
	m.G0 = g + 32
	m.StepsLeft = e
	return d
}
func Fn4298(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, hW, hX, hY, hZ, h0, A, h1, h2, h3, h4, h5, h6, h7, h8, h9 int32
	var ia, ib, E, e, ea, z, eb, ec, y, ed, v, Y, t, ic, id, ie int32
	var ig, ih, ii, ij, f, ik, il, ee, ef, im, c, cU, u, in, io, ip int32
	var aA, cV, iq, a5, ir, eg, cW, is, it, iu, iv, iw, eh, ix, iy, ei int32
	var ej, iz, iA, iB, iC, iD, iE, iF, ek, iG, iH, el, iI, a6, a7, iJ int32
	var iK, em, a8, iL, en, iM, iN, eo, cX, iO, iP, iQ, iR, iS, iT, iU int32
	var ep, iV, iW, iX, eq, iY, a9, iZ, er, cY, aB, i0, cZ, i1, i2, i3 int32
	var i4, i5, es, i6, i7, et, eu, i8, i9, ja, jb, jc, jd, je, ev, jf int32
	var jg, ew, jh, ba, bb, ji, jj, ex, bc, jk, ey, jl, jm, ez, c0, jn int32
	var jo, jp, jq, jr, js, jt, eA, ju, jv, jw, eB, eC, jx, c1, jy, c2 int32
	var c3, jz, c4, jA, jB, jC, jD, jE, eD, jF, jG, eE, eF, jH, jI, jJ int32
	var jK, jL, jM, jN, eG, jO, jP, eH, jQ, bd, be, jR, jS, eI, bf, jT int32
	var eJ, jU, jV, eK, c5, jW, jX, jY, jZ, j0, j1, j2, eL, j3, j4, j5 int32
	var eM, j6, c6, j7, j8, eN, Z, aC, j9, bg, ka, eO, kb, kc, d, kd int32
	var ke, bh, kf, c7, kg, eP, kh, ki, kj, F, kk, eQ, kl, c8, km, c9 int32
	var eR, eS, bi, da, db, kn, ko, aD, ai, s, kp, bj, kq, bk, kr, ks int32
	var kt, ku, kv, dc, kw, kx, ky, aa, dd, de, kz, kA, kB, kC, kD, kE int32
	var kF, df, kG, eT, kH, kI, ab, kJ, dg, kK, dh, eU, eV, eW, eX, eY int32
	var eZ, e0, e1, bl, e2, kL, di, kM, kN, e3, kO, kP, e4, e5, e6, e7 int32
	var kQ, kR, kS, kT, kU, kV, dj, kW, kX, kY, e8, kZ, aE, k0, k1, dk int32
	var k2, e9, dl, k3, dm, k4, k5, k6, k7, k8, fa, k9, la, fb, fc, lb int32
	var lc, ld, le, lf, lg, lh, fd, li, lj, fe, lk, bm, bn, ll, lm, ff int32
	var bo, ln, fg, lo, lp, fh, dn, lq, lr, ls, lt, lu, lv, lw, fi, lx int32
	var ly, lz, fj, lA, G, lB, lC, lD, lE, fk, aj, bp, lF, bq, lG, lH int32
	var br, aF, aG, lI, lJ, lK, bs, lL, fl, lM, fm, fn, ak, bt, bu, bv int32
	var lN, fo, fp, fq, fr, do, aH, al, bw, lO, fs, lP, D, bx, lQ, dp int32
	var ft, dq, lR, dr, lS, lT, lU, lV, lW, fu, lX, lY, fv, fw, lZ, l2 int32
	var l3, l4, l5, l6, l7, fx, l8, l9, fy, ma, by, bz, mb, mc, fz, bA int32
	var md, fA, me, mf, fB, ds, mg, mh, mi, mj, mk, ml, mm, fC, mn, mo int32
	var mp, fD, mq, H, mr, ms, fE, mt, fF, am, bB, mu, bC, mv, mw, bD int32
	var aI, aJ, mx, my, mz, bE, mA, fG, mB, fH, fI, an, bF, bG, bH, fJ int32
	var mC, fK, ac, U, I, x, bI, mD, mE, bJ, mF, mG, mH, dt, mI, mJ int32
	var mK, mL, du, mM, fL, dv, mN, dw, mO, mP, mQ, mR, mS, fM, mT, mU int32
	var fN, fO, mV, mW, mX, mY, mZ, m0, m1, fP, m2, m3, fQ, m4, bK, bL int32
	var m5, m6, fR, bM, m7, fS, m8, m9, fT, dx, na, nb, nc, nd, ne, nf int32
	var ng, fU, nh, ni, nj, fV, nk, J, nl, nm, nn, no, fW, ao, bN, np int32
	var bO, nq, nr, bP, aK, aL, ns, nt, nu, bQ, nv, fX, nw, fY, fZ, ap int32
	var bR, bS, bT, nx, f0, f1, f2, f3, aM, aN, V, bU, ny, nz, bV, nA int32
	var nB, bW, nC, f4, nD, aO, nE, nF, nG, nH, nI, bX, nJ, nK, nL, nM int32
	var bY, f5, f6, f7, nN, nO, nP, nQ, nR, nS, nT, f8, nU, nV, dy, f9 int32
	var ga, gb, gc, gd, nW, bZ, nX, ge, b0, gf, b1, nY, gg, nZ, gh, gi int32
	var gj, gk, gl, n0, dz, dA, n1, gm, dB, n2, n3, n4, n5, n6, n7, n8 int32
	var n9, b2, oa, ob, oc, od, oe, of, gn, w, dC, b3, og, gp, gq, dD int32
	var dE, oh, dF, oi, oj, ok, ol, om, gr, on, oo, gs, gt, op, oq, or int32
	var os, ot, ou, ov, gu, ow, ox, gv, oy, b4, b5, oz, oA, gw, b6, oB int32
	var gx, oC, oD, gy, dG, oE, oF, oG, oH, oI, oJ, oK, gz, oL, oM, oN int32
	var gA, oO, K, oP, oQ, gB, oR, oS, gC, aq, b7, oT, b8, oU, oV, b9 int32
	var aP, aQ, oW, oX, oY, ca, oZ, gD, o0, gE, gF, ar, cb, cc, cd, gG int32
	var o1, gH, aR, aS, W, L, o2, o3, o4, ce, o5, dH, o6, o7, o8, o9 int32
	var pa, dI, pb, pc, pd, ad, dJ, dK, pe, pf, pg, ph, pi, pj, pk, dL int32
	var pl, gI, pm, pn, ae, po, dM, pp, dN, gJ, gK, gL, gM, gN, gO, gP int32
	var gQ, cf, gR, pq, dO, pr, ps, gS, pt, pu, gT, gU, gV, gW, pv, pw int32
	var px, py, pz, pA, dP, pB, pC, pD, gX, pE, af, pF, pG, cg, pH, gY int32
	var gZ, dQ, pI, dR, pJ, pK, pL, pM, pN, g0, pO, pP, g1, g2, pQ, pR int32
	var pS, pT, pU, pV, pW, g3, pX, pY, g4, pZ, ch, ci, p0, p1, g5, cj int32
	var p2, g6, p3, p4, g7, dS, p5, p6, p7, p8, p9, qa, qb, g8, qc, qd int32
	var qe, g9, qf, N, qg, qh, ha, qi, qj, hb, as, ck, qk, dT, ql, cl int32
	var aT, aU, qm, qn, qo, cm, qp, qq, hc, at, cn, co, cp, hd, qr, he int32
	var aV, cq, aW, aX, aY, qs, qt, cr, cs, qu, qv, qw, qx, X, qy, hf int32
	var qz, qA, dU, qB, hg, qC, hh, hi, hj, au, ag, O, P, Q, qD, ct int32
	var qE, hk, qF, qG, dV, dW, qH, qI, aZ, qJ, qK, dX, qL, hl, dY, qM int32
	var dZ, qN, qO, qP, qQ, qR, hm, qS, qT, hn, ho, qU, qV, qW, qX, qY int32
	var qZ, q0, hp, q1, q2, hq, q3, cu, cv, q4, q5, hr, cw, q6, hs, q7 int32
	var q8, ht, d0, q9, ra, rb, rc, rd, re, rf, hu, rg, rh, ri, hv, rj int32
	var R, rk, rl, rm, rn, hw, av, cx, ro, cy, rp, rq, cz, a0, a1, rr int32
	var rs, rt, cA, ru, hx, rv, hy, hz, aw, cB, cC, cD, rw, hA, hB, hC int32
	var hD, d1, ah, S, cE, rx, ry, cF, ax, rz, rA, rB, rC, d2, rD, hE int32
	var d3, rE, d4, rF, rG, rH, rI, rJ, hF, rK, rL, hG, hH, rM, rN, rO int32
	var rP, rQ, rR, rS, hI, rT, rU, hJ, rV, cG, cH, rW, rX, hK, cI, rY int32
	var hL, rZ, r0, hM, d5, r1, r2, r3, r4, r5, r6, r7, hN, r8, r9, sa int32
	var hO, sb, T, sc, sd, se, sf, hP, ay, cJ, sg, d6, sh, cK, a2, a3 int32
	var si, sj, sk, cL, sl, sm, hQ, az, cM, cN, cO, hR, sn, hS, cP, cQ int32
	var cR, cS, so, sp, cT, sq, hT, sr, ss, st, d7, su, d8, sv, d9, sw int32
	var sx, sy, sz, a4, sA, g, h, i, j, k, l, n, o, p, q, r int32
	var sB, sC, sD, sE, sF, sG, B, sH, sI, sJ int32
	var hU, hV int64
	C = 0
	hW = m.G1
	if hW == 2 {
		goto ag
	}
	E = l0
	e = l1
	ea = C
	z = C
	eb = C
	ec = C
	y = C
	ed = C
	v = C
	Y = C
	t = C
ah:
	ic = m.G1
	if ic == 2 {
		goto ai
	}
	f = C
aj:
	ik = m.G1
	if ik == 0 {
		goto ak
	}
	c = eb
	cU = ec
	u = ed
al:
	in = m.G1
	if in == 0 {
		goto am
	}
	aA = ea
	cV = cU
an:
	iq = m.G1
	if iq == 0 {
		goto ao
	}
	a5 = cV
ap:
	ir = m.G1
	eg = 0
	if base.B2i32(ir == eg)|base.B2i32(f == eg) != 0 {
		goto aq
	}
	a9 = aA
ar:
	iZ = m.G1
	if iZ == 0 {
		goto as
	}
	cY = a9
	aB = a5
at:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(f == 1) != 0 {
		goto au
	}
	c1 = cY
av:
	jy = m.G1
	if jy == 0 {
		goto aw
	}
	c3 = c1
ax:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(f == 2) != 0 {
		goto ay
	}
	c6 = aB
az:
	j7 = m.G1
	if j7 == 0 {
		goto aA
	}
	eN = c6
aB:
	Z = c3
	aC = eN
f:
	j9 = m.G1
	if j9 != 0 {
		goto aC
	}
	bg = aC & 1
aD:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(f == 3) != 0 {
		goto aE
	}
	d = bg
aF:
	kd = m.G1
	if kd == 0 {
		goto aG
	}
	bh = E
aH:
	kf = m.G1
	if kf|bh == 0 {
		goto aI
	}
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(f == 4) != 0 {
		goto aJ
	}
	F = bh
aK:
	kk = m.G1
	if kk == 0 {
		goto aL
	}
	eR = Z
	eS = Y
aM:
	bi = F
	da = eR
	db = eS
aN:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(f == 5) != 0 {
		goto aO
	}
aP:
	aD = bi
	ai = da
	s = db
c:
	kp = m.G1
	if kp != 0 {
		goto aQ
	}
	bj = d + 32
aR:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(f == 6) != 0 {
		goto aS
	}
	aE = ai
aT:
	k0 = m.G1
	if k0 == 0 {
		goto aU
	}
	dk = bj
aV:
	k2 = m.G1
	if k2 == 0 {
		goto aW
	}
	dl = dk
aX:
	k3 = m.G1
	if base.B2i32(k3 == 0)|base.B2i32(f == 7) != 0 {
		goto aY
	}
	G = aE
aZ:
	lB = m.G1
	if lB == 0 {
		goto a0
	}
	aj = dl
	bp = z
a1:
	lF = m.G1
	if lF == 0 {
		goto a2
	}
	br = G
	aF = bp
	aG = y
a3:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(f == 8) != 0 {
		goto a4
	}
	bs = br
a5:
	lL = m.G1
	if lL == 0 {
		goto a6
	}
	fm = aj
	fn = bs
a7:
	ak = fm
	bt = fn
	bu = aF
	bv = aG
g:
	lN = m.G1
	if lN != 0 {
		goto a8
	}
	fo = c + 16
	if ak != 0 {
		goto a9
	}
	fp = fo
ba:
	fq = fo
	fr = fp
bb:
	do = fq
	aH = bu
	al = bv
	bw = fr
p:
	lO = m.G1
	if lO == 0 {
		goto bc
	}
	D = bw
	bx = do
bd:
	lQ = m.G1
	if lQ == 0 {
		goto be
	}
	dq = bx
bf:
	lR = m.G1
	if base.B2i32(lR == 0)|base.B2i32(f == 9) != 0 {
		goto bg
	}
	H = aH
bh:
	mr = m.G1
	if mr == 0 {
		goto bi
	}
	am = dq
	bB = al
bj:
	mu = m.G1
	if mu == 0 {
		goto bk
	}
	bD = H
	aI = bB
	aJ = v
bl:
	mx = m.G1
	if base.B2i32(mx == 0)|base.B2i32(f == 10) != 0 {
		goto bm
	}
	bE = bD
bn:
	mA = m.G1
	if mA == 0 {
		goto bo
	}
	fH = am
	fI = bE
bp:
	an = fH
	bF = fI
	bG = aI
	bH = aJ
h:
	if an != 0 {
		goto bq
	}
	fJ = D + 16
br:
	mC = m.G1
	if mC != 0 {
		goto bs
	}
	fK = fJ
bt:
	ac = an
	U = bF
	I = bG
	x = bH
	bI = fK
q:
	mD = m.G1
	if mD == 0 {
		goto bu
	}
	bJ = bI
bv:
	mF = m.G1
	if base.B2i32(mF == 0)|base.B2i32(f == 11) != 0 {
		goto bw
	}
	dt = bJ
bx:
	mI = m.G1
	if base.B2i32(mI == 0)|base.B2i32(f == 12) != 0 {
		goto by
	}
bz:
	mK = m.G1
	if mK == 0 {
		goto bA
	}
	du = dt
bB:
	mM = m.G1
	if mM == 0 {
		goto bC
	}
	dv = du
bD:
	mN = m.G1
	if base.B2i32(mN == 0)|base.B2i32(f == 13) != 0 {
		goto bE
	}
	J = ac
bF:
	nl = m.G1
	if nl == 0 {
		goto bG
	}
	ao = dv
	bN = U
bH:
	np = m.G1
	if np == 0 {
		goto bI
	}
	bP = J
	aK = bN
	aL = I
bJ:
	ns = m.G1
	if base.B2i32(ns == 0)|base.B2i32(f == 14) != 0 {
		goto bK
	}
	bQ = bP
bL:
	nv = m.G1
	if nv == 0 {
		goto bM
	}
	fY = ao
	fZ = bQ
bN:
	ap = fY
	bR = fZ
	bS = aK
	bT = aL
i:
	nx = m.G1
	if nx != 0 {
		goto bO
	}
	f0 = c + 16
	if ap != 0 {
		goto bP
	}
	f1 = f0
bQ:
	f2 = f0
	f3 = f1
bR:
	aM = f2
	aN = bS
	V = bT
	bU = f3
r:
	ny = m.G1
	if ny == 0 {
		goto bS
	}
	bV = bU
bT:
	nA = m.G1
	if nA == 0 {
		goto bU
	}
	bW = bV
bV:
	nC = m.G1
	if bW != 0 {
		goto bW
	}
	f4 = 1
bX:
	if f4 != 0 {
		goto bY
	}
bZ:
	oe = m.G1
	if oe == 0 {
		goto b0
	}
	w = bW
	dC = aM
	b3 = aN
b1:
	og = m.G1
	if og == 0 {
		goto b2
	}
	dD = dC
	dE = b3
b3:
	oh = m.G1
	if base.B2i32(oh == 0)|base.B2i32(f == 16) != 0 {
		goto b4
	}
	K = dE
b5:
	oP = m.G1
	if oP == 0 {
		goto b6
	}
	aq = dD
	b7 = V
b7:
	oT = m.G1
	if oT == 0 {
		goto b8
	}
	b9 = K
	aP = b7
	aQ = x
b9:
	oW = m.G1
	if base.B2i32(oW == 0)|base.B2i32(f == 17) != 0 {
		goto ca
	}
	ca = b9
cb:
	oZ = m.G1
	if oZ == 0 {
		goto cc
	}
	gE = aq
	gF = ca
cd:
	ar = gE
	cb = gF
	cc = aP
	cd = aQ
j:
	if ar != 0 {
		goto ce
	}
	gG = w
cf:
	o1 = m.G1
	if o1 != 0 {
		goto cg
	}
	gH = gG
ch:
	aR = gH
	aS = cb
	W = cc
	L = cd
k:
	o2 = m.G1
	if o2 == 0 {
		goto ci
	}
	ce = aR
cj:
	o5 = m.G1
	if base.B2i32(o5 == 0)|base.B2i32(f == 18) != 0 {
		goto ck
	}
	af = ce
cl:
	pF = m.G1
	if pF == 0 {
		goto cm
	}
	cg = aS
cn:
	pH = m.G1
	if pH == 0 {
		goto co
	}
	dQ = cg
cp:
	pI = m.G1
	if base.B2i32(pI == 0)|base.B2i32(f == 19) != 0 {
		goto cq
	}
	N = W
cr:
	qg = m.G1
	if qg == 0 {
		goto cs
	}
	as = dQ
	ck = L
ct:
	qk = m.G1
	if qk == 0 {
		goto cu
	}
	cl = N
	aT = ck
	aU = t
cv:
	qm = m.G1
	if base.B2i32(qm == 0)|base.B2i32(f == 20) != 0 {
		goto cw
	}
	cm = cl
cx:
	qp = m.G1
	if qp == 0 {
		goto cy
	}
	hc = as
cz:
	at = hc
	cn = cm
	co = aT
	cp = aU
l:
	if at != 0 {
		goto cA
	}
	hd = w
cB:
	qr = m.G1
	if qr != 0 {
		goto cC
	}
	he = hd
cD:
	aV = he
	cq = at
	aW = cn
	aX = co
	aY = cp
m:
	qs = m.G1
	if qs == 0 {
		goto cE
	}
	cr = aV
	cs = cq
cF:
	qu = m.G1
	if base.B2i32(qu == 0)|base.B2i32(f == 21) != 0 {
		goto cG
	}
cH:
	qw = m.G1
	if qw == 0 {
		goto cI
	}
	hi = cr
cJ:
	hj = hi
	au = af
	ag = cs
	O = aW
	P = aX
	Q = aY
cK:
	qD = m.G1
	if qD != 0 {
		goto cL
	}
	ct = base.B2i32(e == 10)
cM:
	qE = m.G1
	if qE == 0 {
		goto cN
	}
	dW = ct
cO:
	qH = m.G1
	if base.B2i32(qH == 0)|base.B2i32(f == 22) != 0 {
		goto cP
	}
cQ:
	aZ = dW
d:
	qJ = m.G1
	if qJ == 0 {
		goto cR
	}
	dX = aZ
cS:
	qL = m.G1
	if qL == 0 {
		goto cT
	}
	dY = dX
cU:
	qM = m.G1
	if base.B2i32(qM == 0)|base.B2i32(f == 23) != 0 {
		goto cV
	}
	R = e
cW:
	rk = m.G1
	if rk == 0 {
		goto cX
	}
	av = dY
	cx = au
cY:
	ro = m.G1
	if ro == 0 {
		goto cZ
	}
	cz = R
	a0 = cx
	a1 = ag
c0:
	rr = m.G1
	if base.B2i32(rr == 0)|base.B2i32(f == 24) != 0 {
		goto c1
	}
	cA = cz
c2:
	ru = m.G1
	if ru == 0 {
		goto c3
	}
	hy = av
	hz = cA
c4:
	aw = hy
	cB = hz
	cC = a0
	cD = a1
n:
	rw = m.G1
	if rw != 0 {
		goto c5
	}
	hA = c + 16
	if aw != 0 {
		goto c6
	}
	hB = hA
c7:
	hC = hA
	hD = hB
c8:
	d1 = hC
	ah = cC
	S = cD
	cE = hD
s:
	rx = m.G1
	if rx == 0 {
		goto c9
	}
	cF = cE
	ax = d1
da:
	rz = m.G1
	if base.B2i32(rz == 0)|base.B2i32(f == 25) != 0 {
		goto db
	}
dc:
	rB = m.G1
	if rB == 0 {
		goto dd
	}
	d2 = cF
de:
	rD = m.G1
	if rD == 0 {
		goto df
	}
	d3 = d2
dg:
	rE = m.G1
	if base.B2i32(rE == 0)|base.B2i32(f == 26) != 0 {
		goto dh
	}
	T = ax
di:
	sc = m.G1
	if sc == 0 {
		goto dj
	}
	ay = d3
	cJ = ah
dk:
	sg = m.G1
	if sg == 0 {
		goto dl
	}
	cK = T
	a2 = cJ
	a3 = S
dm:
	si = m.G1
	if base.B2i32(si == 0)|base.B2i32(f == 27) != 0 {
		goto dn
	}
	cL = cK
do:
	sl = m.G1
	if sl == 0 {
		goto dp
	}
	hQ = ay
dq:
	az = hQ
	cM = cL
	cN = a2
	cO = a3
o:
	if az != 0 {
		goto dr
	}
	hR = c + 16
ds:
	sn = m.G1
	if sn != 0 {
		goto dt
	}
	hS = hR
du:
	cP = cM
	cQ = cN
	cR = cO
	cS = hS
t:
	so = m.G1
	if so == 0 {
		goto dv
	}
	cT = cS
dw:
	sq = m.G1
	if cT != 0 {
		goto dx
	}
	hT = 1
dy:
	if hT != 0 {
		goto dz
	}
dA:
	st = m.G1
	if st != 0 {
		goto dB
	}
	d7 = base.B2i32(s == 0)
dC:
	su = m.G1
	if su == 0 {
		goto dD
	}
	d9 = c
dE:
	sw = m.G1
	if base.B2i32(sw == 0)|base.B2i32(f == 29) != 0 {
		goto dF
	}
b:
	sy = m.G1
	if sy == 0 {
		goto dG
	}
dH:
	a4 = d
e:
	sA = m.G1
	if sA == 0 {
		goto dI
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ - 44
	h0 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(h0)))
	h1 = *(*int32)(unsafe.Add(a, uint32(A)))
	h2 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	h3 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	h4 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	h5 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	h6 = *(*int32)(unsafe.Add(a, uint32(A)+24))
	h7 = *(*int32)(unsafe.Add(a, uint32(A)+28))
	h8 = *(*int32)(unsafe.Add(a, uint32(A)+32))
	h9 = *(*int32)(unsafe.Add(a, uint32(A)+36))
	ia = *(*int32)(unsafe.Add(a, uint32(A)+40))
	ib = *(*int32)(unsafe.Add(a, uint32(A)+4))
	E = h1
	e = ib
	ea = h2
	z = h3
	eb = h4
	ec = h5
	y = h6
	ed = h7
	v = h8
	Y = h9
	t = ia
	goto ah
a:
	sB = m.G2
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	*(*int32)(unsafe.Add(a, uint32(sC))) = r
	sD = m.G2
	sE = m.G2
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	*(*int32)(unsafe.Add(a, uint32(sD))) = sF + 4
	sG = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(sG)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = q
	sH = m.G2
	sI = m.G2
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	*(*int32)(unsafe.Add(a, uint32(sH))) = sJ + 44
	m.StepsLeft = b
	return 0
ai:
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig - 4
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	f = ij
	goto aj
ak:
	il = m.G0
	ee = il - 16
	m.G0 = ee
	ef = *(*int32)(unsafe.Add(a, uint32(E+4)))
	im = *(*int32)(unsafe.Add(a, uint32(ef)))
	c = ef
	cU = base.B2i32(im&8223 == 8194)
	u = ee
	goto al
am:
	if cU == 0 {
		goto dJ
	}
	io = *(*int32)(unsafe.Add(a, uint32(c+68)))
	if E != io {
		goto dK
	}
	ip = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	aA = base.B2i32(ip != 1)
	cV = 0
	goto an
dJ:
	a4 = c
	goto e
dK:
	a4 = c
	goto e
ao:
	if aA != 0 {
		Z = aA
		aC = cV
		goto f
	}
	a5 = 0
	goto ap
aq:
	cW = 0
	is = m.G1
	if is == 2 {
		goto dL
	}
	ei = cW
	ej = cW
dM:
	iz = m.G1
	if iz == 2 {
		goto dN
	}
	ek = cW
dO:
	iG = m.G1
	if iG == 0 {
		goto dP
	}
	a6 = ei
	a7 = ej
dQ:
	iJ = m.G1
	if iJ == 0 {
		goto dR
	}
	a8 = a6
dS:
	iL = m.G1
	en = 0
	if base.B2i32(iL == en)|base.B2i32(ek == en) != 0 {
		goto dT
	}
	eo = a8
dU:
	cX = eo
u:
	iO = m.G1
	if iO == 0 {
		goto dV
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	iY = m.G1
	if iY == 1 {
		g = E
		h = e
		i = aA
		j = z
		k = c
		l = a5
		n = y
		o = v
		p = Y
		q = t
		r = 0
		goto a
	}
	a9 = eq
	goto ar
dL:
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv - 8
	iw = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(iw)))
	ix = *(*int32)(unsafe.Add(a, uint32(eh)))
	iy = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	ei = ix
	ej = iy
	goto dM
dW:
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = 0
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 4
	iU = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = a8
	*(*int32)(unsafe.Add(a, uint32(ep)+4)) = a7
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 8
	eq = 0
	goto v
dN:
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC - 4
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	ek = iF
	goto dO
dP:
	iH = m.G0
	el = iH - 16
	m.G0 = el
	iI = *(*int32)(unsafe.Add(a, _consts[6]))
	a6 = iI
	a7 = el
	goto dQ
dR:
	if a6 == 0 {
		goto dX
	}
	iK = *(*int32)(unsafe.Add(a, _consts[7]))
	if iK == 0 {
		cX = a6
		goto u
	}
	m.StepsLeft = b - 1
	em = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = em
	a8 = em
	goto dS
dX:
	cX = 20100480
	goto u
dT:
	m.StepsLeft = b - 1
	iM = Fn11049(m, a8)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		goto dW
	}
	eo = iM
	goto dU
dV:
	m.G0 = a7 + 16
	eq = cX
	goto v
as:
	er = base.B2i32(a9 == 0)
	if a9 == 0 {
		Z = er
		aC = a5
		goto f
	}
	cY = er
	aB = 0
	goto at
au:
	cZ = 0
	i1 = m.G1
	if i1 == 2 {
		goto dY
	}
	et = cZ
	eu = cZ
dZ:
	i8 = m.G1
	if i8 == 2 {
		goto d0
	}
	ev = cZ
d1:
	jf = m.G1
	if jf == 0 {
		goto d2
	}
	ba = et
	bb = eu
d3:
	ji = m.G1
	if ji == 0 {
		goto d4
	}
	bc = ba
d5:
	jk = m.G1
	ey = 0
	if base.B2i32(jk == ey)|base.B2i32(ev == ey) != 0 {
		goto d6
	}
	ez = bc
d7:
	c0 = ez
w:
	jn = m.G1
	if jn == 0 {
		goto d8
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	eC = 1
	jx = m.G1
	if jx == eC {
		g = E
		h = e
		i = cY
		j = z
		k = c
		l = aB
		n = y
		o = v
		p = Y
		q = t
		r = eC
		goto a
	}
	c1 = eB
	goto av
dY:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 8
	i5 = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(i5)))
	i6 = *(*int32)(unsafe.Add(a, uint32(es)))
	i7 = *(*int32)(unsafe.Add(a, uint32(es)+4))
	et = i6
	eu = i7
	goto dZ
d9:
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = 0
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 4
	jt = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = bc
	*(*int32)(unsafe.Add(a, uint32(eA)+4)) = bb
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 8
	eB = 0
	goto x
d0:
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb - 4
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	ev = je
	goto d1
d2:
	jg = m.G0
	ew = jg - 16
	m.G0 = ew
	jh = *(*int32)(unsafe.Add(a, _consts[6]))
	ba = jh
	bb = ew
	goto d3
d4:
	if ba == 0 {
		goto ea
	}
	jj = *(*int32)(unsafe.Add(a, _consts[7]))
	if jj == 0 {
		c0 = ba
		goto w
	}
	m.StepsLeft = b - 1
	ex = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = ex
	bc = ex
	goto d5
ea:
	c0 = 20100480
	goto w
d6:
	m.StepsLeft = b - 1
	jl = Fn11049(m, bc)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		goto d9
	}
	ez = jl
	goto d7
d8:
	m.G0 = bb + 16
	eB = c0
	goto x
aw:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1+72))))
	if c2 != 0 {
		Z = c2
		aC = aB
		goto f
	}
	c3 = c2
	goto ax
ay:
	c4 = 0
	jA = m.G1
	if jA == 2 {
		goto eb
	}
	eE = c4
	eF = c4
ec:
	jH = m.G1
	if jH == 2 {
		goto ed
	}
	eG = c4
ee:
	jO = m.G1
	if jO == 0 {
		goto ef
	}
	bd = eE
	be = eF
eg:
	jR = m.G1
	if jR == 0 {
		goto eh
	}
	bf = bd
ei:
	jT = m.G1
	eJ = 0
	if base.B2i32(jT == eJ)|base.B2i32(eG == eJ) != 0 {
		goto ej
	}
	eK = bf
ek:
	c5 = eK
y:
	jW = m.G1
	if jW == 0 {
		goto el
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	j6 = m.G1
	if j6 == 1 {
		g = E
		h = e
		i = c3
		j = z
		k = c
		l = aB
		n = y
		o = v
		p = Y
		q = t
		r = 2
		goto a
	}
	c6 = eM
	goto az
eb:
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD - 8
	jE = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(jE)))
	jF = *(*int32)(unsafe.Add(a, uint32(eD)))
	jG = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	eE = jF
	eF = jG
	goto ec
em:
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = 0
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 + 4
	j2 = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = bf
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = be
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 + 8
	eM = 0
	goto z
ed:
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK - 4
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	eG = jN
	goto ee
ef:
	jP = m.G0
	eH = jP - 16
	m.G0 = eH
	jQ = *(*int32)(unsafe.Add(a, _consts[6]))
	bd = jQ
	be = eH
	goto eg
eh:
	if bd == 0 {
		goto en
	}
	jS = *(*int32)(unsafe.Add(a, _consts[7]))
	if jS == 0 {
		c5 = bd
		goto y
	}
	m.StepsLeft = b - 1
	eI = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = eI
	bf = eI
	goto ei
en:
	c5 = 20100480
	goto y
ej:
	m.StepsLeft = b - 1
	jU = Fn11049(m, bf)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		goto em
	}
	eK = jU
	goto ek
el:
	m.G0 = be + 16
	eM = c5
	goto z
aA:
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(c6+73))))
	eN = j8 ^ 1
	goto aB
aC:
	bg = aC
	goto aD
aE:
	eO = 0
	m.StepsLeft = b - 1
	kb = Fn4291(m, 2, eO, bg, eO)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		g = E
		h = e
		i = Z
		j = z
		k = c
		l = bg
		n = y
		o = v
		p = Y
		q = t
		r = 3
		goto a
	}
	d = kb
	goto aF
aG:
	ke = *(*int32)(unsafe.Add(a, uint32(E)))
	bh = base.B2i32(ke&31 != 2)
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d
	c7 = 1
	kg = base.B2i32(d == 0)
	if d == 0 {
		aD = kg
		ai = Z
		s = c7
		goto c
	}
	eP = base.B2i32(d&3 == 0)
	if d&3 == 0 {
		bi = d
		da = eP
		db = c7
		goto aN
	}
	aD = d
	ai = eP
	s = c7
	goto c
aJ:
	m.StepsLeft = b - 1
	ki = Fn4298(m, c, 10)
	a = m.M
	b = m.StepsLeft
	kj = m.G1
	if kj == 1 {
		g = bh
		h = e
		i = Z
		j = z
		k = c
		l = d
		n = y
		o = v
		p = Y
		q = t
		r = 4
		goto a
	}
	F = ki
	goto aK
aL:
	eQ = 4
	kl = *(*int32)(unsafe.Add(a, uint32(c+eQ)))
	*(*int32)(unsafe.Add(a, uint32(d+eQ))) = F
	c8 = base.B2i32(F != kl)
	km = base.B2i32(F == 0)
	if F == 0 {
		aD = F
		ai = km
		s = c8
		goto c
	}
	c9 = F & 3
	if c9 != 0 {
		aD = F
		ai = c9
		s = c8
		goto c
	}
	eR = c9
	eS = c8
	goto aM
aO:
	m.StepsLeft = b - 1
	Fn5526(m, d, bi)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == 1 {
		g = bi
		h = e
		i = da
		j = z
		k = c
		l = d
		n = y
		o = v
		p = db
		q = t
		r = 5
		goto a
	}
	goto aP
aQ:
	bj = aD
	goto aR
aS:
	bk = 0
	kr = m.G1
	if kr == 2 {
		goto eo
	}
	aa = bk
	dd = bk
	de = bk
ep:
	kz = m.G1
	if kz == 2 {
		goto eq
	}
	df = bk
er:
	kG = m.G1
	eT = 0
	if base.B2i32(kG == eT)|base.B2i32(df == eT) != 0 {
		goto es
	}
	ab = de
et:
	kJ = m.G1
	if kJ == 0 {
		goto eu
	}
	dg = dd
ev:
	kK = m.G1
	if kK == 0 {
		goto ew
	}
	bl = aa
	e2 = dg
ex:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(df == 1) != 0 {
		goto ey
	}
	e3 = bl
ez:
	kO = m.G1
	if kO == 0 {
		goto eA
	}
A:
	kP = m.G1
	if kP == 0 {
		goto eB
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	kZ = m.G1
	if kZ == 1 {
		g = bj
		h = e
		i = ai
		j = z
		k = c
		l = d
		n = y
		o = v
		p = s
		q = t
		r = 6
		goto a
	}
	aE = e8
	goto aT
eo:
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku - 12
	kv = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(kv)))
	kw = *(*int32)(unsafe.Add(a, uint32(dc)))
	kx = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	ky = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	aa = kw
	dd = ky
	de = kx
	goto ep
C:
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = e7
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU + 4
	kV = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = e4
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = e5
	*(*int32)(unsafe.Add(a, uint32(dj)+8)) = e6
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY + 12
	e8 = 0
	goto B
eq:
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC - 4
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	df = kF
	goto er
es:
	m.StepsLeft = b - 1
	kH = Fn5695(m, 16)
	a = m.M
	b = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		e4 = aa
		e5 = dd
		e6 = de
		e7 = 0
		goto C
	}
	ab = kH
	goto et
eu:
	hU = 0
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = hU
	*(*int64)(unsafe.Add(a, uint32(ab))) = hU
	dg = base.B2i32(aa <= 0)
	goto ev
ew:
	if dg != 0 {
		goto A
	}
	dh = 2
	eU = 3
	eV = int32(uint32(aa) >> (uint(eU) % 32))
	eW = eV | int32(uint32(int32(uint32(aa)>>(uint(dh)%32))|aa|eV)>>(uint(dh)%32))
	eX = 4
	eY = eW | int32(uint32(eW)>>(uint(eX)%32))
	eZ = eY | int32(uint32(eY)>>8)
	e0 = int32(uint32(eZ) >> 16)
	e1 = (eZ|e0)<<(uint(dh)%32) + eX
	*(*int32)(unsafe.Add(a, uint32(ab))) = e1
	bl = e1 << (uint(eU) % 32)
	e2 = e0
	goto ex
ey:
	di = 1
	m.StepsLeft = b - 1
	kM = Fn5534(m, di, bl)
	a = m.M
	b = m.StepsLeft
	kN = m.G1
	if kN == di {
		e4 = bl
		e5 = e2
		e6 = ab
		e7 = di
		goto C
	}
	e3 = kM
	goto ez
eA:
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = e3
	goto A
eB:
	e8 = ab
	goto B
aU:
	*(*int32)(unsafe.Add(a, uint32(bj))) = aE
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	dk = base.B2i32(k1&1 == 0)
	goto aV
aW:
	if dk == 0 {
		goto eC
	}
eD:
	do = aE
	aH = z
	al = y
	bw = c + 16
	goto p
eE:
	dl = e9
	goto aX
eC:
	e9 = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if e9 != 0 {
		goto eE
	}
	goto eD
aY:
	dm = 0
	k4 = m.G1
	if k4 == 2 {
		goto eF
	}
	fb = dm
	fc = dm
eG:
	lb = m.G1
	if lb == 2 {
		goto eH
	}
	fd = dm
eI:
	li = m.G1
	if li == 0 {
		goto eJ
	}
	bm = fb
	bn = fc
eK:
	ll = m.G1
	if ll == 0 {
		goto eL
	}
	bo = bm
eM:
	ln = m.G1
	fg = 0
	if base.B2i32(ln == fg)|base.B2i32(fd == fg) != 0 {
		goto eN
	}
	fh = bo
eO:
	dn = fh
D:
	lq = m.G1
	if lq == 0 {
		goto eP
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	lA = m.G1
	if lA == 1 {
		g = dl
		h = e
		i = aE
		j = z
		k = c
		l = d
		n = y
		o = v
		p = s
		q = t
		r = 7
		goto a
	}
	G = fj
	goto aZ
eF:
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 - 8
	k8 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(k8)))
	k9 = *(*int32)(unsafe.Add(a, uint32(fa)))
	la = *(*int32)(unsafe.Add(a, uint32(fa)+4))
	fb = k9
	fc = la
	goto eG
eQ:
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = 0
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv + 4
	lw = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = bo
	*(*int32)(unsafe.Add(a, uint32(fi)+4)) = bn
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz + 8
	fj = 0
	goto E
eH:
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le - 4
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	fd = lh
	goto eI
eJ:
	lj = m.G0
	fe = lj - 16
	m.G0 = fe
	lk = *(*int32)(unsafe.Add(a, _consts[6]))
	bm = lk
	bn = fe
	goto eK
eL:
	if bm == 0 {
		goto eR
	}
	lm = *(*int32)(unsafe.Add(a, _consts[7]))
	if lm == 0 {
		dn = bm
		goto D
	}
	m.StepsLeft = b - 1
	ff = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = ff
	bo = ff
	goto eM
eR:
	dn = 20100480
	goto D
eN:
	m.StepsLeft = b - 1
	lo = Fn11049(m, bo)
	a = m.M
	b = m.StepsLeft
	lp = m.G1
	if lp == 1 {
		goto eQ
	}
	fh = lo
	goto eO
eP:
	m.G0 = bn + 16
	fj = dn
	goto E
a0:
	if G == 0 {
		goto F
	}
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(G+72))))
	if lC != 0 {
		goto F
	}
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(G+73))))
	if lD == 0 {
		do = G
		aH = z
		al = y
		bw = c + 16
		goto p
	}
F:
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	fk = 0
	aj = fk
	bp = base.B2i32(lE&1 == fk)
	goto a1
a2:
	if bp != 0 {
		ak = aj
		bt = G
		bu = bp
		bv = y
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c+96)))
	lG = base.B2i32(bq == 0)
	if bq == 0 {
		ak = aj
		bt = G
		bu = bq
		bv = lG
		goto g
	}
	lH = *(*int32)(unsafe.Add(a, uint32(G)))
	br = lH
	aF = bq
	aG = u + 4
	goto a3
a4:
	m.StepsLeft = b - 1
	lJ = Fn9298(m, aF, br, aG)
	a = m.M
	b = m.StepsLeft
	lK = m.G1
	if lK == 1 {
		g = aj
		h = e
		i = br
		j = aF
		k = c
		l = d
		n = aG
		o = v
		p = s
		q = t
		r = 8
		goto a
	}
	bs = lJ
	goto a5
a6:
	fl = base.B2i32(bs == 0)
	if bs == 0 {
		ak = aj
		bt = fl
		bu = aF
		bv = aG
		goto g
	}
	lM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fm = lM
	fn = fl
	goto a7
a8:
	fq = bt
	fr = ak
	goto bb
a9:
	fp = ak
	goto ba
bc:
	fs = *(*int32)(unsafe.Add(a, uint32(bw+44)))
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(fs)+2)))
	D = fs
	bx = base.B2i32(lP&1 == 0)
	goto bd
be:
	if bx == 0 {
		goto eS
	}
	ft = bx
eT:
	ac = ft
	U = aH
	I = al
	x = v
	bI = D + 16
	goto q
eU:
	dq = dp
	goto bf
eS:
	dp = *(*int32)(unsafe.Add(a, uint32(D+96)))
	if dp != 0 {
		goto eU
	}
	ft = dp
	goto eT
bg:
	dr = 0
	lS = m.G1
	if lS == 2 {
		goto eV
	}
	fv = dr
	fw = dr
eW:
	lZ = m.G1
	if lZ == 2 {
		goto eX
	}
	fx = dr
eY:
	l8 = m.G1
	if l8 == 0 {
		goto eZ
	}
	by = fv
	bz = fw
e0:
	mb = m.G1
	if mb == 0 {
		goto e1
	}
	bA = by
e2:
	md = m.G1
	fA = 0
	if base.B2i32(md == fA)|base.B2i32(fx == fA) != 0 {
		goto e3
	}
	fB = bA
e4:
	ds = fB
G:
	mg = m.G1
	if mg == 0 {
		goto e5
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	mq = m.G1
	if mq == 1 {
		g = D
		h = e
		i = dq
		j = aH
		k = c
		l = d
		n = al
		o = v
		p = s
		q = t
		r = 9
		goto a
	}
	H = fD
	goto bh
eV:
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV - 8
	lW = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(lW)))
	lX = *(*int32)(unsafe.Add(a, uint32(fu)))
	lY = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	fv = lX
	fw = lY
	goto eW
e6:
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = 0
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml + 4
	mm = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = bA
	*(*int32)(unsafe.Add(a, uint32(fC)+4)) = bz
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp + 8
	fD = 0
	goto H
eX:
	l2 = m.G2
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l4 - 4
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	fx = l7
	goto eY
eZ:
	l9 = m.G0
	fy = l9 - 16
	m.G0 = fy
	ma = *(*int32)(unsafe.Add(a, _consts[6]))
	by = ma
	bz = fy
	goto e0
e1:
	if by == 0 {
		goto e7
	}
	mc = *(*int32)(unsafe.Add(a, _consts[7]))
	if mc == 0 {
		ds = by
		goto G
	}
	m.StepsLeft = b - 1
	fz = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = fz
	bA = fz
	goto e2
e7:
	ds = 20100480
	goto G
e3:
	m.StepsLeft = b - 1
	me = Fn11049(m, bA)
	a = m.M
	b = m.StepsLeft
	mf = m.G1
	if mf == 1 {
		goto e6
	}
	fB = me
	goto e4
e5:
	m.G0 = bz + 16
	fD = ds
	goto H
bi:
	if H == 0 {
		goto I
	}
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(H+72))))
	if ms != 0 {
		goto I
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(H+73))))
	if fE == 0 {
		ac = fE
		U = H
		I = al
		x = v
		bI = D + 16
		goto q
	}
I:
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	fF = 0
	am = fF
	bB = base.B2i32(mt&1 == fF)
	goto bj
bk:
	if bB != 0 {
		an = am
		bF = H
		bG = bB
		bH = v
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(D+96)))
	mv = base.B2i32(bC == 0)
	if bC == 0 {
		an = am
		bF = H
		bG = bC
		bH = mv
		goto h
	}
	mw = *(*int32)(unsafe.Add(a, uint32(H)))
	bD = mw
	aI = bC
	aJ = u + 4
	goto bl
bm:
	m.StepsLeft = b - 1
	my = Fn9298(m, aI, bD, aJ)
	a = m.M
	b = m.StepsLeft
	mz = m.G1
	if mz == 1 {
		g = D
		h = e
		i = am
		j = bD
		k = c
		l = d
		n = aI
		o = aJ
		p = s
		q = t
		r = 10
		goto a
	}
	bE = my
	goto bn
bo:
	fG = base.B2i32(bE == 0)
	if bE == 0 {
		an = am
		bF = fG
		bG = aI
		bH = aJ
		goto h
	}
	mB = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fH = mB
	fI = fG
	goto bp
bq:
	fJ = an
	goto br
bs:
	fK = D
	goto bt
bu:
	mE = *(*int32)(unsafe.Add(a, uint32(bI+4)))
	bJ = mE
	goto bv
bw:
	m.StepsLeft = b - 1
	mG = Fn4289(m, d, bJ, 0)
	a = m.M
	b = m.StepsLeft
	mH = m.G1
	if mH == 1 {
		g = bJ
		h = e
		i = ac
		j = U
		k = c
		l = d
		n = I
		o = x
		p = s
		q = t
		r = 11
		goto a
	}
	dt = mG
	goto bx
by:
	m.StepsLeft = b - 1
	Fn10661(m, d, c)
	a = m.M
	b = m.StepsLeft
	mJ = m.G1
	if mJ == 1 {
		g = dt
		h = e
		i = ac
		j = U
		k = c
		l = d
		n = I
		o = x
		p = s
		q = t
		r = 12
		goto a
	}
	goto bz
bA:
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	du = base.B2i32(mL&1 == 0)
	goto bB
bC:
	if du == 0 {
		goto e8
	}
e9:
	aM = ac
	aN = U
	V = I
	bU = c + 16
	goto r
fa:
	dv = fL
	goto bD
e8:
	fL = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if fL != 0 {
		goto fa
	}
	goto e9
bE:
	dw = 0
	mO = m.G1
	if mO == 2 {
		goto fb
	}
	fN = dw
	fO = dw
fc:
	mV = m.G1
	if mV == 2 {
		goto fd
	}
	fP = dw
fe:
	m2 = m.G1
	if m2 == 0 {
		goto ff
	}
	bK = fN
	bL = fO
fg:
	m5 = m.G1
	if m5 == 0 {
		goto fh
	}
	bM = bK
fi:
	m7 = m.G1
	fS = 0
	if base.B2i32(m7 == fS)|base.B2i32(fP == fS) != 0 {
		goto fj
	}
	fT = bM
fk:
	dx = fT
J:
	na = m.G1
	if na == 0 {
		goto fl
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	nk = m.G1
	if nk == 1 {
		g = dv
		h = e
		i = ac
		j = U
		k = c
		l = d
		n = I
		o = x
		p = s
		q = t
		r = 13
		goto a
	}
	J = fV
	goto bF
fb:
	mP = m.G2
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR - 8
	mS = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(mS)))
	mT = *(*int32)(unsafe.Add(a, uint32(fM)))
	mU = *(*int32)(unsafe.Add(a, uint32(fM)+4))
	fN = mT
	fO = mU
	goto fc
fm:
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = 0
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf + 4
	ng = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = bM
	*(*int32)(unsafe.Add(a, uint32(fU)+4)) = bL
	nh = m.G2
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = nj + 8
	fV = 0
	goto K
fd:
	mW = m.G2
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = mY - 4
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	fP = m1
	goto fe
ff:
	m3 = m.G0
	fQ = m3 - 16
	m.G0 = fQ
	m4 = *(*int32)(unsafe.Add(a, _consts[6]))
	bK = m4
	bL = fQ
	goto fg
fh:
	if bK == 0 {
		goto fn
	}
	m6 = *(*int32)(unsafe.Add(a, _consts[7]))
	if m6 == 0 {
		dx = bK
		goto J
	}
	m.StepsLeft = b - 1
	fR = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = fR
	bM = fR
	goto fi
fn:
	dx = 20100480
	goto J
fj:
	m.StepsLeft = b - 1
	m8 = Fn11049(m, bM)
	a = m.M
	b = m.StepsLeft
	m9 = m.G1
	if m9 == 1 {
		goto fm
	}
	fT = m8
	goto fk
fl:
	m.G0 = bL + 16
	fV = dx
	goto K
bG:
	if J == 0 {
		goto L
	}
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(J+72))))
	if nm != 0 {
		goto L
	}
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(J+73))))
	if nn == 0 {
		aM = J
		aN = U
		V = I
		bU = c + 16
		goto r
	}
L:
	no = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	fW = 0
	ao = fW
	bN = base.B2i32(no&1 == fW)
	goto bH
bI:
	if bN != 0 {
		ap = ao
		bR = J
		bS = bN
		bT = I
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c+96)))
	nq = base.B2i32(bO == 0)
	if bO == 0 {
		ap = ao
		bR = J
		bS = bO
		bT = nq
		goto i
	}
	nr = *(*int32)(unsafe.Add(a, uint32(J)))
	bP = nr
	aK = bO
	aL = u + 4
	goto bJ
bK:
	m.StepsLeft = b - 1
	nt = Fn9298(m, aK, bP, aL)
	a = m.M
	b = m.StepsLeft
	nu = m.G1
	if nu == 1 {
		g = ao
		h = e
		i = bP
		j = aK
		k = c
		l = d
		n = aL
		o = x
		p = s
		q = t
		r = 14
		goto a
	}
	bQ = nt
	goto bL
bM:
	fX = base.B2i32(bQ == 0)
	if bQ == 0 {
		ap = ao
		bR = fX
		bS = aK
		bT = aL
		goto i
	}
	nw = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fY = nw
	fZ = fX
	goto bN
bO:
	f2 = bR
	f3 = ap
	goto bR
bP:
	f1 = ap
	goto bQ
bS:
	nz = *(*int32)(unsafe.Add(a, uint32(bU+20)))
	bV = base.B2i32(nz == 0)
	goto bT
bU:
	if bV != 0 {
		hj = bV
		au = aM
		ag = aN
		O = V
		P = x
		Q = t
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = d
	nB = *(*int32)(unsafe.Add(a, _consts[8]))
	bW = nB
	goto bV
bW:
	f4 = nC
	goto bX
bY:
	nD = m.G1
	if base.B2i32(nD == 0)|base.B2i32(f == 15) != 0 {
		goto fo
	}
fp:
	goto bZ
fo:
	aO = 0
	nE = m.G1
	if nE == 2 {
		goto fq
	}
	bY = u
	f5 = aO
	f6 = aO
	f7 = aO
fr:
	nN = m.G1
	if nN == 2 {
		goto fs
	}
	f8 = aO
ft:
	nU = m.G1
	if nU == 0 {
		goto fu
	}
	ge = aO
	b0 = f5
	gf = f6
	b1 = f7
fv:
	nY = m.G1
	if nY == 0 {
		goto fw
	}
	dA = gf
fx:
	n1 = m.G1
	gm = 0
	if base.B2i32(n1 == gm)|base.B2i32(f8 == gm) != 0 {
		goto fy
	}
M:
	n3 = m.G1
	if n3 == 0 {
		goto fz
	}
N:
	od = m.G1
	if od == 1 {
		g = bW
		h = e
		i = aM
		j = aN
		k = c
		l = d
		n = V
		o = x
		p = s
		q = t
		r = 15
		goto a
	}
	goto fp
fq:
	nF = m.G2
	nG = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = nH - 16
	nI = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(nI)))
	nJ = *(*int32)(unsafe.Add(a, uint32(bX)))
	nK = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	nL = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	nM = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	bY = nJ
	f5 = nM
	f6 = nK
	f7 = nL
	goto fr
fA:
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = dB
	n6 = m.G2
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = n8 + 4
	n9 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = bY
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = dA
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = b0
	oa = m.G2
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = oc + 16
	goto N
fs:
	nO = m.G2
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = nQ - 4
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	f8 = nT
	goto ft
fu:
	nV = m.G0
	dy = nV - 16
	m.G0 = dy
	f9 = *(*int32)(unsafe.Add(a, _consts[9]))
	ga = *(*int32)(unsafe.Add(a, _consts[8]))
	if ga != 0 {
		bZ = ga
		goto O
	}
	m.StepsLeft = b - 1
	gb = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dy)+8)) = gb
	gc = 0
	gd = *(*int32)(unsafe.Add(a, uint32(gb+28)))
	if gd == gc {
		bZ = gc
		goto O
	}
	nW = *(*int32)(unsafe.Add(a, uint32(gd+12)))
	bZ = nW
O:
	nX = *(*int32)(unsafe.Add(a, uint32(f9+44)))
	ge = base.B2i32(bZ != nX)
	b0 = dy
	gf = bZ
	b1 = f9
	goto fv
fw:
	if ge == 0 {
		goto fB
	}
	gi = *(*int32)(unsafe.Add(a, _consts[8]))
	if gi != 0 {
		dz = gi
		goto P
	}
	m.StepsLeft = b - 1
	gj = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = gj
	gk = 0
	gl = *(*int32)(unsafe.Add(a, uint32(gj+28)))
	if gl == gk {
		dz = gk
		goto P
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(gl+12)))
	dz = n0
P:
	dA = dz
	goto fx
fB:
	gg = b1 + 48
	nZ = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = nZ + 1
	*(*int32)(unsafe.Add(a, uint32(gg))) = gh
	*(*int32)(unsafe.Add(a, uint32(bY))) = gh
	goto M
fy:
	dB = 0
	m.StepsLeft = b - 1
	Fn11339(m, dA, b1, dB, dB, bY)
	a = m.M
	b = m.StepsLeft
	n2 = m.G1
	if n2 == 1 {
		goto fA
	}
	goto M
fz:
	m.G0 = b0 + 16
	goto N
b0:
	of = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	gn = c + 16
	w = gn
	dC = gn
	b3 = base.B2i32(of&1 == 0)
	goto b1
b2:
	if b3 != 0 {
		aR = dC
		aS = b3
		W = V
		L = x
		goto k
	}
	gp = *(*int32)(unsafe.Add(a, uint32(c+96)))
	gq = base.B2i32(gp == 0)
	if gp == 0 {
		aR = w
		aS = gq
		W = V
		L = x
		goto k
	}
	dD = w
	dE = gq
	goto b3
b4:
	dF = 0
	oi = m.G1
	if oi == 2 {
		goto fC
	}
	gs = dF
	gt = dF
fD:
	op = m.G1
	if op == 2 {
		goto fE
	}
	gu = dF
fF:
	ow = m.G1
	if ow == 0 {
		goto fG
	}
	b4 = gs
	b5 = gt
fH:
	oz = m.G1
	if oz == 0 {
		goto fI
	}
	b6 = b4
fJ:
	oB = m.G1
	gx = 0
	if base.B2i32(oB == gx)|base.B2i32(gu == gx) != 0 {
		goto fK
	}
	gy = b6
fL:
	dG = gy
Q:
	oE = m.G1
	if oE == 0 {
		goto fM
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	oO = m.G1
	if oO == 1 {
		g = w
		h = e
		i = dD
		j = dE
		k = c
		l = d
		n = V
		o = x
		p = s
		q = t
		r = 16
		goto a
	}
	K = gA
	goto b5
fC:
	oj = m.G2
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(oj))) = ol - 8
	om = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(om)))
	on = *(*int32)(unsafe.Add(a, uint32(gr)))
	oo = *(*int32)(unsafe.Add(a, uint32(gr)+4))
	gs = on
	gt = oo
	goto fD
fN:
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oG))) = 0
	oH = m.G2
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = oJ + 4
	oK = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = b6
	*(*int32)(unsafe.Add(a, uint32(gz)+4)) = b5
	oL = m.G2
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = oN + 8
	gA = 0
	goto R
fE:
	oq = m.G2
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = os - 4
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	gu = ov
	goto fF
fG:
	ox = m.G0
	gv = ox - 16
	m.G0 = gv
	oy = *(*int32)(unsafe.Add(a, _consts[6]))
	b4 = oy
	b5 = gv
	goto fH
fI:
	if b4 == 0 {
		goto fO
	}
	oA = *(*int32)(unsafe.Add(a, _consts[7]))
	if oA == 0 {
		dG = b4
		goto Q
	}
	m.StepsLeft = b - 1
	gw = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = gw
	b6 = gw
	goto fJ
fO:
	dG = 20100480
	goto Q
fK:
	m.StepsLeft = b - 1
	oC = Fn11049(m, b6)
	a = m.M
	b = m.StepsLeft
	oD = m.G1
	if oD == 1 {
		goto fN
	}
	gy = oC
	goto fL
fM:
	m.G0 = b5 + 16
	gA = dG
	goto R
b6:
	if K == 0 {
		goto S
	}
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(K+72))))
	if oQ != 0 {
		goto S
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(K+73))))
	oR = base.B2i32(gB != 1)
	if gB != 1 {
		aR = w
		aS = K
		W = oR
		L = x
		goto k
	}
S:
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	gC = 0
	aq = gC
	b7 = base.B2i32(oS&1 == gC)
	goto b7
b8:
	if b7 != 0 {
		ar = aq
		cb = K
		cc = b7
		cd = x
		goto j
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c+96)))
	oU = base.B2i32(b8 == 0)
	if b8 == 0 {
		ar = aq
		cb = K
		cc = b8
		cd = oU
		goto j
	}
	oV = *(*int32)(unsafe.Add(a, uint32(K)))
	b9 = oV
	aP = b8
	aQ = u + 12
	goto b9
ca:
	m.StepsLeft = b - 1
	oX = Fn9298(m, aP, b9, aQ)
	a = m.M
	b = m.StepsLeft
	oY = m.G1
	if oY == 1 {
		g = w
		h = e
		i = aq
		j = b9
		k = c
		l = d
		n = aP
		o = aQ
		p = s
		q = t
		r = 17
		goto a
	}
	ca = oX
	goto cb
cc:
	gD = base.B2i32(ca == 0)
	if ca == 0 {
		ar = aq
		cb = gD
		cc = aP
		cd = aQ
		goto j
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	gE = o0
	gF = gD
	goto cd
ce:
	gG = ar
	goto cf
cg:
	gH = ar
	goto ch
ci:
	o3 = *(*int32)(unsafe.Add(a, uint32(aR+20)))
	o4 = *(*int32)(unsafe.Add(a, uint32(o3+4)))
	ce = o4
	goto cj
ck:
	dH = 0
	o6 = m.G1
	if o6 == 2 {
		goto fP
	}
	ad = ce
	dJ = dH
	dK = dH
fQ:
	pe = m.G1
	if pe == 2 {
		goto fR
	}
	dL = dH
fS:
	pl = m.G1
	gI = 0
	if base.B2i32(pl == gI)|base.B2i32(dL == gI) != 0 {
		goto fT
	}
	ae = dK
fU:
	po = m.G1
	if po == 0 {
		goto fV
	}
	dM = dJ
fW:
	pp = m.G1
	if pp == 0 {
		goto fX
	}
	cf = ad
	gR = dM
fY:
	pq = m.G1
	if base.B2i32(pq == 0)|base.B2i32(dL == 1) != 0 {
		goto fZ
	}
	gS = cf
f0:
	pt = m.G1
	if pt == 0 {
		goto f1
	}
T:
	pu = m.G1
	if pu == 0 {
		goto f2
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	pE = m.G1
	if pE == 1 {
		g = w
		h = e
		i = ce
		j = aS
		k = c
		l = d
		n = W
		o = L
		p = s
		q = t
		r = 18
		goto a
	}
	af = gX
	goto cl
fP:
	o7 = m.G2
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = o9 - 12
	pa = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(pa)))
	pb = *(*int32)(unsafe.Add(a, uint32(dI)))
	pc = *(*int32)(unsafe.Add(a, uint32(dI)+8))
	pd = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	ad = pb
	dJ = pd
	dK = pc
	goto fQ
V:
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(pw))) = gW
	px = m.G2
	py = m.G2
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(px))) = pz + 4
	pA = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(pA)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = gT
	*(*int32)(unsafe.Add(a, uint32(dP)+4)) = gU
	*(*int32)(unsafe.Add(a, uint32(dP)+8)) = gV
	pB = m.G2
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pB))) = pD + 12
	gX = 0
	goto U
fR:
	pf = m.G2
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(pf))) = ph - 4
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	dL = pk
	goto fS
fT:
	m.StepsLeft = b - 1
	pm = Fn5695(m, 16)
	a = m.M
	b = m.StepsLeft
	pn = m.G1
	if pn == 1 {
		gT = ad
		gU = dJ
		gV = dK
		gW = 0
		goto V
	}
	ae = pm
	goto fU
fV:
	hV = 0
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = hV
	*(*int64)(unsafe.Add(a, uint32(ae))) = hV
	dM = base.B2i32(ad <= 0)
	goto fW
fX:
	if dM != 0 {
		goto T
	}
	dN = 2
	gJ = 3
	gK = int32(uint32(ad) >> (uint(gJ) % 32))
	gL = gK | int32(uint32(int32(uint32(ad)>>(uint(dN)%32))|ad|gK)>>(uint(dN)%32))
	gM = 4
	gN = gL | int32(uint32(gL)>>(uint(gM)%32))
	gO = gN | int32(uint32(gN)>>8)
	gP = int32(uint32(gO) >> 16)
	gQ = (gO|gP)<<(uint(dN)%32) + gM
	*(*int32)(unsafe.Add(a, uint32(ae))) = gQ
	cf = gQ << (uint(gJ) % 32)
	gR = gP
	goto fY
fZ:
	dO = 1
	m.StepsLeft = b - 1
	pr = Fn5534(m, dO, cf)
	a = m.M
	b = m.StepsLeft
	ps = m.G1
	if ps == dO {
		gT = cf
		gU = gR
		gV = ae
		gW = dO
		goto V
	}
	gS = pr
	goto f0
f1:
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = gS
	goto T
f2:
	gX = ae
	goto U
cm:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = af
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cg = base.B2i32(pG&1 == 0)
	goto cn
co:
	if cg != 0 {
		aV = w
		cq = cg
		aW = W
		aX = L
		aY = t
		goto m
	}
	gY = *(*int32)(unsafe.Add(a, uint32(c+96)))
	gZ = base.B2i32(gY == 0)
	if gY == 0 {
		aV = w
		cq = gZ
		aW = W
		aX = L
		aY = t
		goto m
	}
	dQ = gZ
	goto cp
cq:
	dR = 0
	pJ = m.G1
	if pJ == 2 {
		goto f3
	}
	g1 = dR
	g2 = dR
f4:
	pQ = m.G1
	if pQ == 2 {
		goto f5
	}
	g3 = dR
f6:
	pX = m.G1
	if pX == 0 {
		goto f7
	}
	ch = g1
	ci = g2
f8:
	p0 = m.G1
	if p0 == 0 {
		goto f9
	}
	cj = ch
ga:
	p2 = m.G1
	g6 = 0
	if base.B2i32(p2 == g6)|base.B2i32(g3 == g6) != 0 {
		goto gb
	}
	g7 = cj
gc:
	dS = g7
W:
	p5 = m.G1
	if p5 == 0 {
		goto gd
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	qf = m.G1
	if qf == 1 {
		g = w
		h = e
		i = af
		j = dQ
		k = c
		l = d
		n = W
		o = L
		p = s
		q = t
		r = 19
		goto a
	}
	N = g9
	goto cr
f3:
	pK = m.G2
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = pM - 8
	pN = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(pN)))
	pO = *(*int32)(unsafe.Add(a, uint32(g0)))
	pP = *(*int32)(unsafe.Add(a, uint32(g0)+4))
	g1 = pO
	g2 = pP
	goto f4
ge:
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(p7))) = 0
	p8 = m.G2
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(p8))) = qa + 4
	qb = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = cj
	*(*int32)(unsafe.Add(a, uint32(g8)+4)) = ci
	qc = m.G2
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = qe + 8
	g9 = 0
	goto X
f5:
	pR = m.G2
	pS = m.G2
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	*(*int32)(unsafe.Add(a, uint32(pR))) = pT - 4
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	g3 = pW
	goto f6
f7:
	pY = m.G0
	g4 = pY - 16
	m.G0 = g4
	pZ = *(*int32)(unsafe.Add(a, _consts[6]))
	ch = pZ
	ci = g4
	goto f8
f9:
	if ch == 0 {
		goto gf
	}
	p1 = *(*int32)(unsafe.Add(a, _consts[7]))
	if p1 == 0 {
		dS = ch
		goto W
	}
	m.StepsLeft = b - 1
	g5 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = g5
	cj = g5
	goto ga
gf:
	dS = 20100480
	goto W
gb:
	m.StepsLeft = b - 1
	p3 = Fn11049(m, cj)
	a = m.M
	b = m.StepsLeft
	p4 = m.G1
	if p4 == 1 {
		goto ge
	}
	g7 = p3
	goto gc
gd:
	m.G0 = ci + 16
	g9 = dS
	goto X
cs:
	if N == 0 {
		goto Y
	}
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(N+72))))
	if qh != 0 {
		goto Y
	}
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(N+73))))
	qi = base.B2i32(ha != 1)
	if ha != 1 {
		aV = w
		cq = qi
		aW = N
		aX = L
		aY = t
		goto m
	}
Y:
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	hb = 0
	as = hb
	ck = base.B2i32(qj&1 == hb)
	goto ct
cu:
	if ck != 0 {
		at = as
		cn = N
		co = ck
		cp = t
		goto l
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if dT == 0 {
		at = as
		cn = N
		co = dT
		cp = t
		goto l
	}
	ql = *(*int32)(unsafe.Add(a, uint32(N)))
	cl = ql
	aT = dT
	aU = u + 12
	goto cv
cw:
	m.StepsLeft = b - 1
	qn = Fn9298(m, aT, cl, aU)
	a = m.M
	b = m.StepsLeft
	qo = m.G1
	if qo == 1 {
		g = w
		h = e
		i = af
		j = as
		k = c
		l = d
		n = cl
		o = aT
		p = s
		q = aU
		r = 20
		goto a
	}
	cm = qn
	goto cx
cy:
	if cm == 0 {
		at = as
		cn = cm
		co = aT
		cp = aU
		goto l
	}
	qq = *(*int32)(unsafe.Add(a, uint32(u)+12))
	hc = qq
	goto cz
cA:
	hd = at
	goto cB
cC:
	he = w
	goto cD
cE:
	qt = *(*int32)(unsafe.Add(a, uint32(aV+20)))
	cr = qt
	cs = u + 4
	goto cF
cG:
	m.StepsLeft = b - 1
	Fn9906(m, cr, 2026, cs)
	a = m.M
	b = m.StepsLeft
	qv = m.G1
	if qv == 1 {
		g = cr
		h = e
		i = af
		j = cs
		k = c
		l = d
		n = aW
		o = aX
		p = s
		q = aY
		r = 21
		goto a
	}
	goto cH
cI:
	qx = *(*int32)(unsafe.Add(a, _consts[8]))
	if qx == 0 {
		goto gg
	}
gh:
	hh = d + 36
	*(*int32)(unsafe.Add(a, uint32(hh))) = af
	hi = hh
	goto cJ
gg:
	X = *(*int32)(unsafe.Add(a, _consts[9]))
	qy = *(*int32)(unsafe.Add(a, uint32(X+184)))
	hf = *(*int32)(unsafe.Add(a, uint32(X+44)))
	if qy != hf {
		goto Z
	}
	qz = *(*int32)(unsafe.Add(a, uint32(X+188)))
	qA = *(*int32)(unsafe.Add(a, uint32(X+48)))
	if qz != qA {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn9966(m, X, hf)
	a = m.M
	b = m.StepsLeft
Z:
	dU = X + 48
	qB = *(*int32)(unsafe.Add(a, uint32(dU)))
	hg = qB - 1
	*(*int32)(unsafe.Add(a, uint32(dU))) = hg
	*(*int32)(unsafe.Add(a, uint32(u))) = hg
	qC = *(*int32)(unsafe.Add(a, uint32(dU)))
	if qC == 0 {
		goto gi
	}
gj:
	goto gh
gi:
	*(*int32)(unsafe.Add(a, uint32(X+44))) = 0
	m.StepsLeft = b - 1
	Fn9948(m, X+40)
	a = m.M
	b = m.StepsLeft
	goto gj
cL:
	ct = hj
	goto cM
cN:
	if ct != 0 {
		aZ = ct
		goto d
	}
	hk = *(*int32)(unsafe.Add(a, uint32(d)))
	qF = base.B2i32(hk&8223 != 8194)
	if hk&8223 != 8194 {
		aZ = qF
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d+68))) = e
	qG = base.B2i32(e == 0)
	if e == 0 {
		aZ = qG
		goto d
	}
	dV = e & 3
	if dV != 0 {
		aZ = dV
		goto d
	}
	dW = dV
	goto cO
cP:
	m.StepsLeft = b - 1
	Fn5526(m, d, e)
	a = m.M
	b = m.StepsLeft
	qI = m.G1
	if qI == 1 {
		g = dW
		h = e
		i = au
		j = ag
		k = c
		l = d
		n = O
		o = P
		p = s
		q = Q
		r = 22
		goto a
	}
	goto cQ
cR:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = d
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	dX = base.B2i32(qK&1 == 0)
	goto cS
cT:
	if dX == 0 {
		goto gk
	}
gl:
	d1 = e
	ah = au
	S = ag
	cE = c + 16
	goto s
gm:
	dY = hl
	goto cU
gk:
	hl = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if hl != 0 {
		goto gm
	}
	goto gl
cV:
	dZ = 0
	qN = m.G1
	if qN == 2 {
		goto gn
	}
	hn = dZ
	ho = dZ
gp:
	qU = m.G1
	if qU == 2 {
		goto gq
	}
	hp = dZ
gr:
	q1 = m.G1
	if q1 == 0 {
		goto gs
	}
	cu = hn
	cv = ho
gt:
	q4 = m.G1
	if q4 == 0 {
		goto gu
	}
	cw = cu
gv:
	q6 = m.G1
	hs = 0
	if base.B2i32(q6 == hs)|base.B2i32(hp == hs) != 0 {
		goto gw
	}
	ht = cw
gx:
	d0 = ht
aa:
	q9 = m.G1
	if q9 == 0 {
		goto gy
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	rj = m.G1
	if rj == 1 {
		g = dY
		h = e
		i = au
		j = ag
		k = c
		l = d
		n = O
		o = P
		p = s
		q = Q
		r = 23
		goto a
	}
	R = hv
	goto cW
gn:
	qO = m.G2
	qP = m.G2
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	*(*int32)(unsafe.Add(a, uint32(qO))) = qQ - 8
	qR = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(qR)))
	qS = *(*int32)(unsafe.Add(a, uint32(hm)))
	qT = *(*int32)(unsafe.Add(a, uint32(hm)+4))
	hn = qS
	ho = qT
	goto gp
gz:
	ra = m.G2
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	*(*int32)(unsafe.Add(a, uint32(rb))) = 0
	rc = m.G2
	rd = m.G2
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	*(*int32)(unsafe.Add(a, uint32(rc))) = re + 4
	rf = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(rf)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = cw
	*(*int32)(unsafe.Add(a, uint32(hu)+4)) = cv
	rg = m.G2
	rh = m.G2
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	*(*int32)(unsafe.Add(a, uint32(rg))) = ri + 8
	hv = 0
	goto ab
gq:
	qV = m.G2
	qW = m.G2
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	*(*int32)(unsafe.Add(a, uint32(qV))) = qX - 4
	qY = m.G2
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)))
	hp = q0
	goto gr
gs:
	q2 = m.G0
	hq = q2 - 16
	m.G0 = hq
	q3 = *(*int32)(unsafe.Add(a, _consts[6]))
	cu = q3
	cv = hq
	goto gt
gu:
	if cu == 0 {
		goto gA
	}
	q5 = *(*int32)(unsafe.Add(a, _consts[7]))
	if q5 == 0 {
		d0 = cu
		goto aa
	}
	m.StepsLeft = b - 1
	hr = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = hr
	cw = hr
	goto gv
gA:
	d0 = 20100480
	goto aa
gw:
	m.StepsLeft = b - 1
	q7 = Fn11049(m, cw)
	a = m.M
	b = m.StepsLeft
	q8 = m.G1
	if q8 == 1 {
		goto gz
	}
	ht = q7
	goto gx
gy:
	m.G0 = cv + 16
	hv = d0
	goto ab
cX:
	if R == 0 {
		goto ac
	}
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(R+72))))
	if rl != 0 {
		goto ac
	}
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(R+73))))
	if rm == 0 {
		d1 = R
		ah = au
		S = ag
		cE = c + 16
		goto s
	}
ac:
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	hw = 0
	av = hw
	cx = base.B2i32(rn&1 == hw)
	goto cY
cZ:
	if cx != 0 {
		aw = av
		cB = R
		cC = cx
		cD = ag
		goto n
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c+96)))
	rp = base.B2i32(cy == 0)
	if cy == 0 {
		aw = av
		cB = R
		cC = cy
		cD = rp
		goto n
	}
	rq = *(*int32)(unsafe.Add(a, uint32(R)))
	cz = rq
	a0 = cy
	a1 = u + 4
	goto c0
c1:
	m.StepsLeft = b - 1
	rs = Fn9298(m, a0, cz, a1)
	a = m.M
	b = m.StepsLeft
	rt = m.G1
	if rt == 1 {
		g = av
		h = cz
		i = a0
		j = a1
		k = c
		l = d
		n = O
		o = P
		p = s
		q = Q
		r = 24
		goto a
	}
	cA = rs
	goto c2
c3:
	hx = base.B2i32(cA == 0)
	if cA == 0 {
		aw = av
		cB = hx
		cC = a0
		cD = a1
		goto n
	}
	rv = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hy = rv
	hz = hx
	goto c4
c5:
	hC = cB
	hD = aw
	goto c8
c6:
	hB = aw
	goto c7
c9:
	ry = *(*int32)(unsafe.Add(a, uint32(cE+16)))
	cF = ry
	ax = u + 12
	goto da
db:
	m.StepsLeft = b - 1
	Fn9906(m, cF, 2025, ax)
	a = m.M
	b = m.StepsLeft
	rA = m.G1
	if rA == 1 {
		g = cF
		h = ax
		i = ah
		j = S
		k = c
		l = d
		n = O
		o = P
		p = s
		q = Q
		r = 25
		goto a
	}
	goto dc
dd:
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	d2 = base.B2i32(rC&1 == 0)
	goto de
df:
	if d2 == 0 {
		goto gB
	}
gC:
	cP = ax
	cQ = ah
	cR = S
	cS = c + 16
	goto t
gD:
	d3 = hE
	goto dg
gB:
	hE = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if hE != 0 {
		goto gD
	}
	goto gC
dh:
	d4 = 0
	rF = m.G1
	if rF == 2 {
		goto gE
	}
	hG = d4
	hH = d4
gF:
	rM = m.G1
	if rM == 2 {
		goto gG
	}
	hI = d4
gH:
	rT = m.G1
	if rT == 0 {
		goto gI
	}
	cG = hG
	cH = hH
gJ:
	rW = m.G1
	if rW == 0 {
		goto gK
	}
	cI = cG
gL:
	rY = m.G1
	hL = 0
	if base.B2i32(rY == hL)|base.B2i32(hI == hL) != 0 {
		goto gM
	}
	hM = cI
gN:
	d5 = hM
ad:
	r1 = m.G1
	if r1 == 0 {
		goto gO
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	sb = m.G1
	if sb == 1 {
		g = d3
		h = ax
		i = ah
		j = S
		k = c
		l = d
		n = O
		o = P
		p = s
		q = Q
		r = 26
		goto a
	}
	T = hO
	goto di
gE:
	rG = m.G2
	rH = m.G2
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	*(*int32)(unsafe.Add(a, uint32(rG))) = rI - 8
	rJ = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(rJ)))
	rK = *(*int32)(unsafe.Add(a, uint32(hF)))
	rL = *(*int32)(unsafe.Add(a, uint32(hF)+4))
	hG = rK
	hH = rL
	goto gF
gP:
	r2 = m.G2
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	*(*int32)(unsafe.Add(a, uint32(r3))) = 0
	r4 = m.G2
	r5 = m.G2
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	*(*int32)(unsafe.Add(a, uint32(r4))) = r6 + 4
	r7 = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(r7)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = cI
	*(*int32)(unsafe.Add(a, uint32(hN)+4)) = cH
	r8 = m.G2
	r9 = m.G2
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	*(*int32)(unsafe.Add(a, uint32(r8))) = sa + 8
	hO = 0
	goto ae
gG:
	rN = m.G2
	rO = m.G2
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	*(*int32)(unsafe.Add(a, uint32(rN))) = rP - 4
	rQ = m.G2
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)))
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	hI = rS
	goto gH
gI:
	rU = m.G0
	hJ = rU - 16
	m.G0 = hJ
	rV = *(*int32)(unsafe.Add(a, _consts[6]))
	cG = rV
	cH = hJ
	goto gJ
gK:
	if cG == 0 {
		goto gQ
	}
	rX = *(*int32)(unsafe.Add(a, _consts[7]))
	if rX == 0 {
		d5 = cG
		goto ad
	}
	m.StepsLeft = b - 1
	hK = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = hK
	cI = hK
	goto gL
gQ:
	d5 = 20100480
	goto ad
gM:
	m.StepsLeft = b - 1
	rZ = Fn11049(m, cI)
	a = m.M
	b = m.StepsLeft
	r0 = m.G1
	if r0 == 1 {
		goto gP
	}
	hM = rZ
	goto gN
gO:
	m.G0 = cH + 16
	hO = d5
	goto ae
dj:
	if T == 0 {
		goto af
	}
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(T+72))))
	if sd != 0 {
		goto af
	}
	se = int32(*(*uint8)(unsafe.Add(a, uint32(T+73))))
	if se == 0 {
		cP = T
		cQ = ah
		cR = S
		cS = c + 16
		goto t
	}
af:
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	hP = 0
	ay = hP
	cJ = base.B2i32(sf&1 == hP)
	goto dk
dl:
	if cJ != 0 {
		az = ay
		cM = T
		cN = cJ
		cO = S
		goto o
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if d6 == 0 {
		az = ay
		cM = T
		cN = d6
		cO = S
		goto o
	}
	sh = *(*int32)(unsafe.Add(a, uint32(T)))
	cK = sh
	a2 = d6
	a3 = u + 4
	goto dm
dn:
	m.StepsLeft = b - 1
	sj = Fn9298(m, a2, cK, a3)
	a = m.M
	b = m.StepsLeft
	sk = m.G1
	if sk == 1 {
		g = ay
		h = cK
		i = a2
		j = a3
		k = c
		l = d
		n = O
		o = P
		p = s
		q = Q
		r = 27
		goto a
	}
	cL = sj
	goto do
dp:
	if cL == 0 {
		az = ay
		cM = cL
		cN = a2
		cO = a3
		goto o
	}
	sm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hQ = sm
	goto dq
dr:
	hR = az
	goto ds
dt:
	hS = az
	goto du
dv:
	sp = *(*int32)(unsafe.Add(a, uint32(cS+44)))
	cT = base.B2i32(c == sp)
	goto dw
dx:
	hT = sq
	goto dy
dz:
	sr = m.G1
	if base.B2i32(sr == 0)|base.B2i32(f == 28) != 0 {
		goto gR
	}
gS:
	goto dA
gR:
	m.StepsLeft = b - 1
	Fn4301(m, d, c)
	a = m.M
	b = m.StepsLeft
	ss = m.G1
	if ss == 1 {
		g = cT
		h = cP
		i = cQ
		j = cR
		k = c
		l = d
		n = O
		o = P
		p = s
		q = Q
		r = 28
		goto a
	}
	goto gS
dB:
	d7 = cT
	goto dC
dD:
	if d7 != 0 {
		goto b
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	sv = *(*int32)(unsafe.Add(a, uint32(d8)))
	if sv&8223 != 8194 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d8+68))) = d
	if d == 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	d9 = d8
	goto dE
dF:
	m.StepsLeft = b - 1
	Fn5526(m, d9, d)
	a = m.M
	b = m.StepsLeft
	sx = m.G1
	if sx == 1 {
		g = d7
		h = cP
		i = cQ
		j = cR
		k = d9
		l = d
		n = O
		o = P
		p = s
		q = Q
		r = 29
		goto a
	}
	goto b
dG:
	if d == 0 {
		a4 = d
		goto e
	}
	if d&3 != 0 {
		a4 = d
		goto e
	}
	sz = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = sz | 8192
	goto dH
dI:
	m.G0 = u + 16
	m.StepsLeft = b
	return a4
}
func Fn4299(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, iz, iA, iB, iC, iD, J, iE, iF, iG, iH, iI, iJ, iK, d, c int32
	var ei, aV, az, ej, Y, iL, iM, iN, iO, iP, iQ, iR, e, iS, iT, ek int32
	var iU, cT, l, iV, el, cU, iW, em, cV, iX, iY, iZ, i0, i1, en, i2 int32
	var i3, eo, ep, i4, i5, i6, i7, i8, i9, ja, eq, jb, jc, er, jd, aW int32
	var aX, je, jf, es, aY, jg, et, jh, ji, eu, cW, jj, jk, jl, jm, jn int32
	var jo, jp, ev, jq, jr, js, ew, jt, q, ju, jv, jw, jx, ex, Z, aZ int32
	var jy, a0, jz, jA, a1, aA, aB, jB, jC, ey, jD, a2, jE, ez, jF, eA int32
	var eB, aa, a3, a4, a5, jG, eC, eD, eE, eF, ab, K, y, a6, jH, jI int32
	var a7, jJ, jK, cX, jL, eG, cY, jM, cZ, jN, jO, jP, jQ, jR, eH, jS int32
	var jT, eI, eJ, jU, jV, jW, jX, jY, jZ, j0, eK, j1, j2, eL, j3, a8 int32
	var a9, j4, j5, eM, ba, j6, eN, j7, j8, eO, c0, j9, ka, kb, kc, kd int32
	var ke, kf, eP, kg, kh, ki, eQ, kj, r, kk, kl, km, kn, eR, ac, bb int32
	var ko, bc, kp, kq, bd, aC, aD, kr, ks, kt, be, ku, eS, kv, eT, eU int32
	var ad, bf, bg, bh, kw, eV, eW, eX, eY, ae, af, ag, bi, kx, ky, bj int32
	var kz, kA, kB, kC, kD, kE, kF, kG, bk, kH, kI, kJ, kK, kL, kM, kN int32
	var kO, eZ, e0, kP, kQ, kR, kS, kT, kU, kV, e1, kW, kX, kY, kZ, k0 int32
	var k1, k2, k3, bl, k4, k5, c1, k6, k7, k8, k9, la, e2, lb, lc, e3 int32
	var e4, ld, le, lf, lg, lh, li, lj, e5, lk, ll, e6, lm, bm, bn, ln int32
	var lo, e7, bo, lp, e8, lq, lr, e9, c2, ls, lt, lu, lv, lw, lx, ly int32
	var fa, lz, lA, lB, fb, lC, z, lD, lE, fc, c3, c4, c5, lF, lG, lH int32
	var fd, c6, bp, lI, fe, ff, fg, bq, aE, ah, lJ, lK, c7, lL, fh, c8 int32
	var lM, c9, lN, lO, lP, lQ, lR, fi, lS, lT, fj, fk, lU, lV, lW, lX int32
	var lY, lZ, l2, fl, l3, l4, fm, l5, br, bs, l6, l7, fn, bt, l8, fo int32
	var l9, ma, fp, da, mb, mc, md, me, mf, mg, mh, fq, mi, mj, mk, fr int32
	var ml, s, mm, mn, mo, mp, fs, ai, bu, mq, bv, mr, ms, bw, aF, aG int32
	var mt, mu, mv, bx, mw, ft, mx, fu, fv, aj, by, bz, bA, my, fw, fx int32
	var fy, fz, ak, L, A, bB, mz, mA, bC, mB, mC, db, mD, fA, dc, mE int32
	var dd, mF, mG, mH, mI, mJ, fB, mK, mL, fC, fD, mM, mN, mO, mP, mQ int32
	var mR, mS, fE, mT, mU, fF, mV, bD, bE, mW, mX, fG, bF, mY, fH, mZ int32
	var m0, fI, de, m1, m2, m3, m4, m5, m6, m7, fJ, m8, m9, na, fK, nb int32
	var t, nc, nd, ne, nf, fL, al, bG, ng, bH, nh, ni, bI, aH, aI, nj int32
	var nk, nl, bJ, nm, fM, nn, fN, fO, am, bK, bL, bM, no, fP, fQ, fR int32
	var fS, df, bN, o, bO, np, dg, fT, nq, nr, fU, ns, bP, N, nt, bQ int32
	var nu, nv, nw, nx, ny, bR, nz, nA, nB, nC, B, dh, di, dj, nD, nE int32
	var nF, nG, nH, nI, nJ, bS, nK, fV, fW, nL, nM, O, nN, fX, nO, fY int32
	var nP, fZ, dk, P, nQ, nR, f0, nS, f1, nT, dl, nU, dm, f2, f3, f4 int32
	var f5, f6, f7, f8, f9, bT, ga, dn, nV, gb, nW, nX, gc, nY, nZ, do int32
	var dp, dq, dr, ds, n0, n1, n2, n3, n4, n5, bU, n6, n7, n8, gd, n9 int32
	var n, oa, an, ob, dt, oc, od, oe, of, og, bV, oh, oi, oj, ok, du int32
	var dv, ge, gf, ol, om, on, oo, op, oq, or, gg, os, ot, gh, dw, gi int32
	var ou, ov, gj, dx, aJ, ow, gk, ox, oy, oz, oA, oB, oC, oD, oE, bW int32
	var oF, oG, oH, oI, oJ, oK, bX, oL, oM, dy, oN, oO, oP, oQ, oR, gl int32
	var oS, oT, gm, gn, oU, oV, oW, oX, oY, oZ, o0, gp, o1, o2, gq, o3 int32
	var bY, bZ, o4, o5, gr, b0, o6, gs, o7, o8, gt, dz, o9, pa, pb, pc int32
	var pd, pe, pf, gu, pg, ph, pi, gv, pj, C, pk, pl, gw, dA, dB, dC int32
	var pm, pn, po, gx, ao, b1, pp, pq, dD, dE, pr, ps, b2, ap, Q, D int32
	var pt, pu, dF, pv, gy, dG, pw, dH, px, py, pz, pA, pB, gz, pC, pD int32
	var gA, gB, pE, pF, pG, pH, pI, pJ, pK, gC, pL, pM, gD, pN, b3, b4 int32
	var pO, pP, gE, b5, pQ, gF, pR, pS, gG, dI, pT, pU, pV, pW, pX, pY int32
	var pZ, gH, p0, p1, p2, gI, p3, u, p4, p5, p6, p7, gJ, aq, b6, p8 int32
	var b7, p9, qa, b8, aK, aL, qb, qc, qd, b9, qe, gK, qf, gL, gM, ar int32
	var ca, cb, cc, qg, gN, gO, gP, gQ, aM, v, p, cd, qh, gR, qi, qj int32
	var ce, qk, ql, dJ, qm, qn, qo, qp, qq, gS, qr, qs, gT, gU, qt, qu int32
	var qv, qw, qx, qy, qz, gV, qA, qB, gW, qC, cf, cg, qD, qE, gX, ch int32
	var qF, gY, qG, qH, gZ, dK, qI, qJ, qK, qL, qM, qN, qO, g0, qP, qQ int32
	var qR, g1, qS, E, qT, qU, g2, dL, dM, dN, qV, qW, qX, g3, as, ci int32
	var qY, dO, qZ, g4, g5, dP, q0, q1, g6, q2, q3, dQ, q4, g7, dR, q5 int32
	var dS, q6, q7, q8, q9, ra, g8, rb, rc, g9, ha, rd, re, rf, rg, rh int32
	var ri, rj, hb, rk, rl, hc, rm, cj, ck, rn, ro, hd, cl, rp, he, rq int32
	var rr, hf, dT, rs, rt, ru, rv, rw, rx, ry, hg, rz, rA, rB, hh, rC int32
	var w, rD, rE, rF, rG, hi, at, cm, rH, cn, rI, rJ, co, aN, aO, rK int32
	var rL, rM, cp, rN, hj, rO, hk, hl, au, cq, cr, cs, rP, hm, hn, ho int32
	var hp, aP, av, F, ct, rQ, rR, dU, rS, rT, cu, rU, dV, hq, dW, rV int32
	var dX, rW, rX, rY, rZ, r0, hr, r1, r2, hs, ht, r3, r4, r5, r6, r7 int32
	var r8, r9, hu, sa, sb, hv, sc, cv, cw, sd, se, hw, cx, sf, hx, sg int32
	var sh, hy, dY, si, sj, sk, sl, sm, sn, so, hz, sp, sq, sr, hA, ss int32
	var x, st, su, hB, sv, hC, aw, cy, sw, dZ, sx, cz, aQ, aR, sy, sz int32
	var sA, cA, sB, hD, sC, hE, hF, ax, cB, cC, cD, hG, sD, hH, d0, aS int32
	var G, H, cE, sE, sF, sG, R, cF, sH, cG, sI, aT, sJ, sK, sL, sM int32
	var sN, cH, sO, sP, sQ, sR, cI, hI, hJ, hK, sS, sT, sU, sV, sW, sX int32
	var sY, hL, sZ, s0, d1, hM, hN, hO, hP, hQ, s1, cJ, s2, hR, cK, hS int32
	var cL, s3, hT, s4, hU, hV, hW, hX, hY, s5, d2, d3, s6, hZ, d4, s7 int32
	var s8, s9, ta, tb, tc, td, te, cM, tf, tg, th, ti, h0, tj, tk, cN int32
	var tl, d5, tm, tn, to, tp, tq, d6, tr, ts, tt, S, d7, d8, tu, tv int32
	var tw, tx, ty, tz, tA, d9, tB, h1, tC, tD, T, tE, ea, tF, eb, h2 int32
	var h3, h4, h5, h6, h7, h8, h9, cO, ia, tG, ec, tH, tI, ib, tJ, tK int32
	var ic, id, ie, ig, tL, tM, tN, tO, tP, tQ, ed, tR, tS, tT, ih, tU int32
	var U, tV, ay, tW, tX, tY, tZ, I, t0, ii, t1, t2, ee, t3, ij, t4 int32
	var t5, aU, t6, ik, t7, ef, t8, t9, ua, ub, uc, il, ud, ue, im, in int32
	var uf, ug, uh, ui, uj, uk, ul, io, um, un, ip, uo, cP, cQ, up, uq int32
	var iq, cR, ur, ir, us, ut, is, eg, uu, uv, uw, ux, uy, uz, uA, it int32
	var uB, uC, uD, iu, uE, V, uF, uG, uH, uI, uJ, uK, eh, uL, iv, uM int32
	var iw, cS, uN, uO, uP, uQ, f, g, h, i, j, k, uR, uS, uT, uU int32
	var uV, uW, W, uX, uY, uZ int32
	var ix, iy int64
	X = 0
	iz = m.G1
	if iz == 2 {
		goto ap
	}
	d = l0
	c = l1
	ei = X
	aV = X
	az = X
	ej = X
	Y = X
aq:
	iL = m.G1
	if iL == 2 {
		goto ar
	}
	e = X
as:
	iS = m.G1
	if iS == 0 {
		goto at
	}
	cT = ei
	l = ej
au:
	iV = m.G1
	if iV == 0 {
		goto av
	}
	cU = cT
aw:
	iW = m.G1
	em = 0
	if base.B2i32(iW == em)|base.B2i32(e == em) != 0 {
		goto ax
	}
	q = aV
ay:
	ju = m.G1
	if ju == 0 {
		goto az
	}
	Z = cU
	aZ = az
aA:
	jy = m.G1
	if jy == 0 {
		goto aB
	}
	a1 = q
	aA = aZ
	aB = Y
aC:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(e == 1) != 0 {
		goto aD
	}
	a2 = a1
aE:
	jE = m.G1
	if jE == 0 {
		goto aF
	}
	eA = Z
	eB = a2
aG:
	aa = eA
	a3 = eB
	a4 = aA
	a5 = aB
b:
	jG = m.G1
	if jG != 0 {
		goto aH
	}
	eC = d + 16
	if aa != 0 {
		goto aI
	}
	eD = eC
aJ:
	eE = eC
	eF = eD
aK:
	ab = eE
	K = a4
	y = a5
	a6 = eF
n:
	jH = m.G1
	if jH == 0 {
		goto aL
	}
	a7 = a6
aM:
	jJ = m.G1
	if jJ == 0 {
		goto aN
	}
	cX = a7
aO:
	jL = m.G1
	if jL == 0 {
		goto aP
	}
	cY = cX
aQ:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(e == 2) != 0 {
		goto aR
	}
	r = ab
aS:
	kk = m.G1
	if kk == 0 {
		goto aT
	}
	ac = cY
	bb = K
aU:
	ko = m.G1
	if ko == 0 {
		goto aV
	}
	bd = r
	aC = bb
	aD = y
aW:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(e == 3) != 0 {
		goto aX
	}
	be = bd
aY:
	ku = m.G1
	if ku == 0 {
		goto aZ
	}
	eT = ac
	eU = be
a0:
	ad = eT
	bf = eU
	bg = aC
	bh = aD
c:
	kw = m.G1
	if kw != 0 {
		goto a1
	}
	eV = d + 16
	if ad != 0 {
		goto a2
	}
	eW = eV
a3:
	eX = eV
	eY = eW
a4:
	ae = eX
	af = bg
	ag = bh
	bi = eY
o:
	kx = m.G1
	if kx == 0 {
		goto a5
	}
	bj = bi
a6:
	kz = m.G1
	if base.B2i32(kz == 0)|base.B2i32(e == 4) != 0 {
		goto a7
	}
a8:
	k2 = m.G1
	if k2 == 0 {
		goto a9
	}
	bl = bj
ba:
	k4 = m.G1
	if k4|bl == 0 {
		c6 = ae
		bp = d + 16
		goto p
	}
	k5 = m.G1
	if base.B2i32(k5 == 0)|base.B2i32(e == 5) != 0 {
		goto bb
	}
	z = bl
bc:
	lD = m.G1
	if lD == 0 {
		goto bd
	}
	c5 = ae
be:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(e == 6) != 0 {
		goto bf
	}
	fd = z
bg:
	c6 = c5
	bp = fd
p:
	lI = m.G1
	if lI == 0 {
		goto bh
	}
	ff = bp
bi:
	fg = ff
	bq = c6
	aE = af
	ah = ag
bj:
	lJ = m.G1
	if lJ == 0 {
		goto bk
	}
	c7 = fg
bl:
	lL = m.G1
	if lL == 0 {
		goto bm
	}
	c8 = c7
bn:
	lM = m.G1
	if base.B2i32(lM == 0)|base.B2i32(e == 7) != 0 {
		goto bo
	}
	s = bq
bp:
	mm = m.G1
	if mm == 0 {
		goto bq
	}
	ai = c8
	bu = aE
br:
	mq = m.G1
	if mq == 0 {
		goto bs
	}
	bw = s
	aF = bu
	aG = ah
bt:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(e == 8) != 0 {
		goto bu
	}
	bx = bw
bv:
	mw = m.G1
	if mw == 0 {
		goto bw
	}
	fu = ai
	fv = bx
bx:
	aj = fu
	by = fv
	bz = aF
	bA = aG
d:
	my = m.G1
	if my != 0 {
		goto by
	}
	fw = c + 16
	if aj != 0 {
		goto bz
	}
	fx = fw
bA:
	fy = fw
	fz = fx
bB:
	ak = fy
	L = bz
	A = bA
	bB = fz
q:
	mz = m.G1
	if mz == 0 {
		goto bC
	}
	bC = bB
bD:
	mB = m.G1
	if mB == 0 {
		goto bE
	}
	db = bC
bF:
	mD = m.G1
	if mD == 0 {
		goto bG
	}
	dc = db
bH:
	mE = m.G1
	if base.B2i32(mE == 0)|base.B2i32(e == 9) != 0 {
		goto bI
	}
	t = ak
bJ:
	nc = m.G1
	if nc == 0 {
		goto bK
	}
	al = dc
	bG = L
bL:
	ng = m.G1
	if ng == 0 {
		goto bM
	}
	bI = t
	aH = bG
	aI = A
bN:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(e == 10) != 0 {
		goto bO
	}
	bJ = bI
bP:
	nm = m.G1
	if nm == 0 {
		goto bQ
	}
	fN = al
	fO = bJ
bR:
	am = fN
	bK = fO
	bL = aH
	bM = aI
e:
	no = m.G1
	if no != 0 {
		goto bS
	}
	fP = c + 16
	if am != 0 {
		goto bT
	}
	fQ = fP
bU:
	fR = fP
	fS = fQ
bV:
	df = fR
	bN = bL
	o = bM
	bO = fS
r:
	np = m.G1
	if np == 0 {
		goto bW
	}
	bP = bO
	N = df
bX:
	nt = m.G1
	if base.B2i32(nt == 0)|base.B2i32(e == 11) != 0 {
		goto bY
	}
	n = bP
bZ:
	oa = m.G1
	if oa == 0 {
		goto b0
	}
	an = bN
b1:
	ob = m.G1
	if base.B2i32(ob == 0)|base.B2i32(e == 12) != 0 {
		goto b2
	}
b3:
	oJ = m.G1
	if oJ == 0 {
		goto b4
	}
	bX = N
b5:
	oL = m.G1
	if oL|bX == 0 {
		ao = an
		b1 = d + 16
		goto s
	}
	oM = m.G1
	if base.B2i32(oM == 0)|base.B2i32(e == 13) != 0 {
		goto b6
	}
	C = bX
b7:
	pk = m.G1
	if pk == 0 {
		goto b8
	}
	dC = an
b9:
	pm = m.G1
	if base.B2i32(pm == 0)|base.B2i32(e == 14) != 0 {
		goto ca
	}
	gx = C
cb:
	ao = dC
	b1 = gx
s:
	pp = m.G1
	if pp == 0 {
		goto cc
	}
	dE = b1
cd:
	pr = m.G1
	if base.B2i32(pr == 0)|base.B2i32(e == 15) != 0 {
		goto ce
	}
cf:
	b2 = n
	ap = dE
	Q = ao
	D = o
f:
	pt = m.G1
	if pt == 0 {
		goto cg
	}
	dF = b2
ch:
	pv = m.G1
	if pv == 0 {
		goto ci
	}
	dG = dF
cj:
	pw = m.G1
	if base.B2i32(pw == 0)|base.B2i32(e == 16) != 0 {
		goto ck
	}
	u = ap
cl:
	p4 = m.G1
	if p4 == 0 {
		goto cm
	}
	aq = dG
	b6 = Q
cn:
	p8 = m.G1
	if p8 == 0 {
		goto co
	}
	b8 = u
	aK = b6
	aL = D
cp:
	qb = m.G1
	if base.B2i32(qb == 0)|base.B2i32(e == 17) != 0 {
		goto cq
	}
	b9 = b8
cr:
	qe = m.G1
	if qe == 0 {
		goto cs
	}
	gL = aq
	gM = b9
ct:
	ar = gL
	ca = gM
	cb = aK
	cc = aL
g:
	qg = m.G1
	if qg != 0 {
		goto cu
	}
	gN = d + 16
	if ar != 0 {
		goto cv
	}
	gO = gN
cw:
	gP = gN
	gQ = gO
cx:
	aM = gP
	v = cb
	p = cc
	cd = gQ
t:
	qh = m.G1
	if qh == 0 {
		goto cy
	}
	ce = cd
cz:
	qk = m.G1
	if qk|ce == 0 {
		as = aM
		ci = d + 16
		goto u
	}
	ql = m.G1
	if base.B2i32(ql == 0)|base.B2i32(e == 18) != 0 {
		goto cA
	}
	E = ce
cB:
	qT = m.G1
	if qT == 0 {
		goto cC
	}
	dN = aM
cD:
	qV = m.G1
	if base.B2i32(qV == 0)|base.B2i32(e == 19) != 0 {
		goto cE
	}
	g3 = E
cF:
	as = dN
	ci = g3
u:
	qY = m.G1
	if qY == 0 {
		goto cG
	}
	dO = ci
cH:
	qZ = m.G1
	if qZ|dO == 0 {
		goto cI
	}
	dP = dO
cJ:
	q0 = m.G1
	if base.B2i32(q0 == 0)|base.B2i32(e == 20) != 0 {
		goto cK
	}
cL:
	g6 = dP
cM:
	q2 = m.G1
	if q2 == 0 {
		goto cN
	}
	dQ = g6
cO:
	q4 = m.G1
	if q4 == 0 {
		goto cP
	}
	dR = dQ
cQ:
	q5 = m.G1
	if base.B2i32(q5 == 0)|base.B2i32(e == 21) != 0 {
		goto cR
	}
	w = as
cS:
	rD = m.G1
	if rD == 0 {
		goto cT
	}
	at = dR
	cm = v
cU:
	rH = m.G1
	if rH == 0 {
		goto cV
	}
	co = w
	aN = cm
	aO = p
cW:
	rK = m.G1
	if base.B2i32(rK == 0)|base.B2i32(e == 22) != 0 {
		goto cX
	}
	cp = co
cY:
	rN = m.G1
	if rN == 0 {
		goto cZ
	}
	hk = at
	hl = cp
c0:
	au = hk
	cq = hl
	cr = aN
	cs = aO
h:
	rP = m.G1
	if rP != 0 {
		goto c1
	}
	hm = c + 16
	if au != 0 {
		goto c2
	}
	hn = hm
c3:
	ho = hm
	hp = hn
c4:
	aP = ho
	av = cr
	F = cs
	ct = hp
v:
	rQ = m.G1
	if rQ == 0 {
		goto c5
	}
	dU = ct
c6:
	rS = m.G1
	if rS == 0 {
		goto c7
	}
	cu = dU
c8:
	rU = m.G1
	if rU == 0 {
		goto c9
	}
	dW = cu
da:
	rV = m.G1
	if base.B2i32(rV == 0)|base.B2i32(e == 23) != 0 {
		goto db
	}
	x = aP
dc:
	st = m.G1
	if st == 0 {
		goto dd
	}
	aw = dW
	cy = av
de:
	sw = m.G1
	if sw == 0 {
		goto df
	}
	cz = x
	aQ = cy
	aR = F
dg:
	sy = m.G1
	if base.B2i32(sy == 0)|base.B2i32(e == 24) != 0 {
		goto dh
	}
	cA = cz
di:
	sB = m.G1
	if sB == 0 {
		goto dj
	}
	hE = aw
	hF = cA
dk:
	ax = hE
	cB = hF
	cC = aQ
	cD = aR
i:
	if ax != 0 {
		goto dl
	}
	hG = c + 16
dm:
	sD = m.G1
	if sD != 0 {
		goto dn
	}
	hH = hG
do:
	d0 = ax
	aS = cB
	G = cC
	H = cD
	cE = hH
w:
	sE = m.G1
	if sE == 0 {
		goto dp
	}
	R = cE
	cF = d0
dq:
	sH = m.G1
	if sH == 0 {
		goto dr
	}
	cG = cF
ds:
	sI = m.G1
	if base.B2i32(sI == 0)|base.B2i32(e == 25) != 0 {
		goto dt
	}
du:
	h0 = cG
dv:
	tj = m.G1
	if tj == 0 {
		goto dw
	}
	cN = h0
dx:
	tl = m.G1
	if base.B2i32(tl == 0)|base.B2i32(e == 26) != 0 {
		goto dy
	}
	U = cN
dz:
	tV = m.G1
	if tV == 0 {
		goto dA
	}
	ay = aS
dB:
	tW = m.G1
	if base.B2i32(tW == 0)|base.B2i32(e == 27) != 0 {
		goto dC
	}
dD:
	tY = m.G1
	if tY == 0 {
		goto dE
	}
	aU = R
dF:
	t6 = m.G1
	if aU != 0 {
		goto dG
	}
	ik = 1
dH:
	if ik != 0 {
		goto dI
	}
	iv = aU
dJ:
	uM = m.G1
	if uM != 0 {
		goto dK
	}
	iw = d + 16
dL:
	cS = iw
x:
	uN = m.G1
	if uN == 0 {
		goto dM
	}
dN:
	uO = m.G1
	if base.B2i32(uO == 0)|base.B2i32(e == 30) != 0 {
		goto dO
	}
y:
	uQ = m.G1
	if uQ == 0 {
		goto dP
	}
dQ:
	m.StepsLeft = b
	return
ap:
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC - 28
	iD = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(iD)))
	iE = *(*int32)(unsafe.Add(a, uint32(J)))
	iF = *(*int32)(unsafe.Add(a, uint32(J)+8))
	iG = *(*int32)(unsafe.Add(a, uint32(J)+12))
	iH = *(*int32)(unsafe.Add(a, uint32(J)+16))
	iI = *(*int32)(unsafe.Add(a, uint32(J)+20))
	iJ = *(*int32)(unsafe.Add(a, uint32(J)+24))
	iK = *(*int32)(unsafe.Add(a, uint32(J)+4))
	d = iE
	c = iK
	ei = iF
	aV = iG
	az = iH
	ej = iI
	Y = iJ
	goto aq
a:
	uR = m.G2
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	*(*int32)(unsafe.Add(a, uint32(uS))) = k
	uT = m.G2
	uU = m.G2
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	*(*int32)(unsafe.Add(a, uint32(uT))) = uV + 4
	uW = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(uW)))
	*(*int32)(unsafe.Add(a, uint32(W))) = d
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = j
	uX = m.G2
	uY = m.G2
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)))
	*(*int32)(unsafe.Add(a, uint32(uX))) = uZ + 28
	m.StepsLeft = b
	return
ar:
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO - 4
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	e = iR
	goto as
at:
	iT = m.G0
	ek = iT - 16
	m.G0 = ek
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	cT = base.B2i32(iU&1 == 0)
	l = ek
	goto au
av:
	if cT == 0 {
		goto dR
	}
dS:
	ab = aV
	K = az
	y = Y
	a6 = d + 16
	goto n
dT:
	cU = el
	goto aw
dR:
	el = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if el != 0 {
		goto dT
	}
	goto dS
ax:
	cV = 0
	iX = m.G1
	if iX == 2 {
		goto dU
	}
	eo = cV
	ep = cV
dV:
	i4 = m.G1
	if i4 == 2 {
		goto dW
	}
	eq = cV
dX:
	jb = m.G1
	if jb == 0 {
		goto dY
	}
	aW = eo
	aX = ep
dZ:
	je = m.G1
	if je == 0 {
		goto d0
	}
	aY = aW
d1:
	jg = m.G1
	et = 0
	if base.B2i32(jg == et)|base.B2i32(eq == et) != 0 {
		goto d2
	}
	eu = aY
d3:
	cW = eu
z:
	jj = m.G1
	if jj == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	jt = m.G1
	if jt == 1 {
		f = c
		g = cU
		h = aV
		i = az
		j = Y
		k = 0
		goto a
	}
	q = ew
	goto ay
dU:
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 - 8
	i1 = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(i1)))
	i2 = *(*int32)(unsafe.Add(a, uint32(en)))
	i3 = *(*int32)(unsafe.Add(a, uint32(en)+4))
	eo = i2
	ep = i3
	goto dV
d5:
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = 0
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 4
	jp = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = aY
	*(*int32)(unsafe.Add(a, uint32(ev)+4)) = aX
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 8
	ew = 0
	goto A
dW:
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 4
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	eq = ja
	goto dX
dY:
	jc = m.G0
	er = jc - 16
	m.G0 = er
	jd = *(*int32)(unsafe.Add(a, _consts[6]))
	aW = jd
	aX = er
	goto dZ
d0:
	if aW == 0 {
		goto d6
	}
	jf = *(*int32)(unsafe.Add(a, _consts[7]))
	if jf == 0 {
		cW = aW
		goto z
	}
	m.StepsLeft = b - 1
	es = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = es
	aY = es
	goto d1
d6:
	cW = 20100480
	goto z
d2:
	m.StepsLeft = b - 1
	jh = Fn11049(m, aY)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		goto d5
	}
	eu = jh
	goto d3
d4:
	m.G0 = aX + 16
	ew = cW
	goto A
az:
	if q == 0 {
		goto B
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(q+72))))
	if jv != 0 {
		goto B
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(q+73))))
	if jw == 0 {
		ab = q
		K = az
		y = Y
		a6 = d + 16
		goto n
	}
B:
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ex = 0
	Z = ex
	aZ = base.B2i32(jx&1 == ex)
	goto aA
aB:
	if aZ != 0 {
		aa = Z
		a3 = q
		a4 = aZ
		a5 = Y
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d+96)))
	jz = base.B2i32(a0 == 0)
	if a0 == 0 {
		aa = Z
		a3 = q
		a4 = a0
		a5 = jz
		goto b
	}
	jA = *(*int32)(unsafe.Add(a, uint32(q)))
	a1 = jA
	aA = a0
	aB = l + 8
	goto aC
aD:
	m.StepsLeft = b - 1
	jC = Fn9298(m, aA, a1, aB)
	a = m.M
	b = m.StepsLeft
	ey = 1
	jD = m.G1
	if jD == ey {
		f = c
		g = Z
		h = a1
		i = aA
		j = aB
		k = ey
		goto a
	}
	a2 = jC
	goto aE
aF:
	ez = base.B2i32(a2 == 0)
	if a2 == 0 {
		aa = Z
		a3 = ez
		a4 = aA
		a5 = aB
		goto b
	}
	jF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	eA = jF
	eB = ez
	goto aG
aH:
	eE = a3
	eF = aa
	goto aK
aI:
	eD = aa
	goto aJ
aL:
	jI = *(*int32)(unsafe.Add(a, uint32(a6+20)))
	a7 = base.B2i32(jI == 0)
	goto aM
aN:
	if a7 != 0 {
		fg = a7
		bq = ab
		aE = K
		ah = y
		goto bj
	}
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	cX = base.B2i32(jK&1 == 0)
	goto aO
aP:
	if cX == 0 {
		goto d7
	}
d8:
	ae = ab
	af = K
	ag = y
	bi = d + 16
	goto o
d9:
	cY = eG
	goto aQ
d7:
	eG = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if eG != 0 {
		goto d9
	}
	goto d8
aR:
	cZ = 0
	jN = m.G1
	if jN == 2 {
		goto ea
	}
	eI = cZ
	eJ = cZ
eb:
	jU = m.G1
	if jU == 2 {
		goto ec
	}
	eK = cZ
ed:
	j1 = m.G1
	if j1 == 0 {
		goto ee
	}
	a8 = eI
	a9 = eJ
ef:
	j4 = m.G1
	if j4 == 0 {
		goto eg
	}
	ba = a8
eh:
	j6 = m.G1
	eN = 0
	if base.B2i32(j6 == eN)|base.B2i32(eK == eN) != 0 {
		goto ei
	}
	eO = ba
ej:
	c0 = eO
C:
	j9 = m.G1
	if j9 == 0 {
		goto ek
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	kj = m.G1
	if kj == 1 {
		f = c
		g = cY
		h = ab
		i = K
		j = y
		k = 2
		goto a
	}
	r = eQ
	goto aS
ea:
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ - 8
	jR = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(jR)))
	jS = *(*int32)(unsafe.Add(a, uint32(eH)))
	jT = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	eI = jS
	eJ = jT
	goto eb
el:
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = 0
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 4
	kf = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = ba
	*(*int32)(unsafe.Add(a, uint32(eP)+4)) = a9
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + 8
	eQ = 0
	goto D
ec:
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX - 4
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	eK = j0
	goto ed
ee:
	j2 = m.G0
	eL = j2 - 16
	m.G0 = eL
	j3 = *(*int32)(unsafe.Add(a, _consts[6]))
	a8 = j3
	a9 = eL
	goto ef
eg:
	if a8 == 0 {
		goto em
	}
	j5 = *(*int32)(unsafe.Add(a, _consts[7]))
	if j5 == 0 {
		c0 = a8
		goto C
	}
	m.StepsLeft = b - 1
	eM = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = eM
	ba = eM
	goto eh
em:
	c0 = 20100480
	goto C
ei:
	m.StepsLeft = b - 1
	j7 = Fn11049(m, ba)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == 1 {
		goto el
	}
	eO = j7
	goto ej
ek:
	m.G0 = a9 + 16
	eQ = c0
	goto D
aT:
	if r == 0 {
		goto E
	}
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(r+72))))
	if kl != 0 {
		goto E
	}
	km = int32(*(*uint8)(unsafe.Add(a, uint32(r+73))))
	if km == 0 {
		ae = r
		af = K
		ag = y
		bi = d + 16
		goto o
	}
E:
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	eR = 0
	ac = eR
	bb = base.B2i32(kn&1 == eR)
	goto aU
aV:
	if bb != 0 {
		ad = ac
		bf = r
		bg = bb
		bh = y
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d+96)))
	kp = base.B2i32(bc == 0)
	if bc == 0 {
		ad = ac
		bf = r
		bg = bc
		bh = kp
		goto c
	}
	kq = *(*int32)(unsafe.Add(a, uint32(r)))
	bd = kq
	aC = bc
	aD = l + 8
	goto aW
aX:
	m.StepsLeft = b - 1
	ks = Fn9298(m, aC, bd, aD)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == 1 {
		f = c
		g = ac
		h = bd
		i = aC
		j = aD
		k = 3
		goto a
	}
	be = ks
	goto aY
aZ:
	eS = base.B2i32(be == 0)
	if be == 0 {
		ad = ac
		bf = eS
		bg = aC
		bh = aD
		goto c
	}
	kv = *(*int32)(unsafe.Add(a, uint32(l)+8))
	eT = kv
	eU = eS
	goto a0
a1:
	eX = bf
	eY = ad
	goto a4
a2:
	eW = ad
	goto a3
a5:
	ky = *(*int32)(unsafe.Add(a, uint32(bi+20)))
	bj = ky
	goto a6
a7:
	kA = m.G1
	if kA == 2 {
		goto en
	}
	bk = bj
eo:
	kH = m.G1
	kI = m.G1
	if kI == 2 {
		goto ep
	}
	eZ = 0
eq:
	if base.B2i32(kH == 0)|base.B2i32(eZ == 0) != 0 {
		goto er
	}
es:
	kQ = m.G1
	if kQ == 0 {
		goto et
	}
F:
	k1 = m.G1
	if k1 == 1 {
		f = c
		g = bj
		h = ae
		i = af
		j = ag
		k = 4
		goto a
	}
	goto a8
en:
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD - 4
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	bk = kG
	goto eo
eu:
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = e0
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	e1 = 4
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV + e1
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = bk
	kY = m.G2
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = k0 + e1
	goto F
ep:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 4
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	eZ = kO
	goto eq
er:
	e0 = 0
	m.StepsLeft = b - 1
	Fn9907(m, bk, 2996, e0)
	a = m.M
	b = m.StepsLeft
	kP = m.G1
	if kP == 1 {
		goto eu
	}
	goto es
et:
	m.StepsLeft = b - 1
	Fn9899(m, bk)
	a = m.M
	b = m.StepsLeft
	goto F
a9:
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	bl = base.B2i32(k3&64 == 0)
	goto ba
bb:
	c1 = 0
	k6 = m.G1
	if k6 == 2 {
		goto ev
	}
	e3 = c1
	e4 = c1
ew:
	ld = m.G1
	if ld == 2 {
		goto ex
	}
	e5 = c1
ey:
	lk = m.G1
	if lk == 0 {
		goto ez
	}
	bm = e3
	bn = e4
eA:
	ln = m.G1
	if ln == 0 {
		goto eB
	}
	bo = bm
eC:
	lp = m.G1
	e8 = 0
	if base.B2i32(lp == e8)|base.B2i32(e5 == e8) != 0 {
		goto eD
	}
	e9 = bo
eE:
	c2 = e9
G:
	ls = m.G1
	if ls == 0 {
		goto eF
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	lC = m.G1
	if lC == 1 {
		f = c
		g = bl
		h = ae
		i = af
		j = ag
		k = 5
		goto a
	}
	z = fb
	goto bc
ev:
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 - 8
	la = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(la)))
	lb = *(*int32)(unsafe.Add(a, uint32(e2)))
	lc = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	e3 = lb
	e4 = lc
	goto ew
eG:
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = 0
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx + 4
	ly = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = bo
	*(*int32)(unsafe.Add(a, uint32(fa)+4)) = bn
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB + 8
	fb = 0
	goto H
ex:
	le = m.G2
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(le))) = lg - 4
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	e5 = lj
	goto ey
ez:
	ll = m.G0
	e6 = ll - 16
	m.G0 = e6
	lm = *(*int32)(unsafe.Add(a, _consts[6]))
	bm = lm
	bn = e6
	goto eA
eB:
	if bm == 0 {
		goto eH
	}
	lo = *(*int32)(unsafe.Add(a, _consts[7]))
	if lo == 0 {
		c2 = bm
		goto G
	}
	m.StepsLeft = b - 1
	e7 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = e7
	bo = e7
	goto eC
eH:
	c2 = 20100480
	goto G
eD:
	m.StepsLeft = b - 1
	lq = Fn11049(m, bo)
	a = m.M
	b = m.StepsLeft
	lr = m.G1
	if lr == 1 {
		goto eG
	}
	e9 = lq
	goto eE
eF:
	m.G0 = bn + 16
	fb = c2
	goto H
bd:
	lE = base.B2i32(z == 0)
	if z == 0 {
		c4 = lE
		goto j
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(z+72))))
	if fc != 0 {
		c4 = fc
		goto j
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(z+73))))
	if c3 != 0 {
		c4 = c3
		goto j
	}
	c6 = c3
	bp = d + 16
	goto p
j:
	c5 = c4
	goto be
bf:
	m.StepsLeft = b - 1
	lG = Fn4274(m, d, z)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		f = c
		g = z
		h = c5
		i = af
		j = ag
		k = 6
		goto a
	}
	fd = lG
	goto bg
bh:
	fe = bp + 20
	*(*int32)(unsafe.Add(a, uint32(fe))) = 0
	ff = fe
	goto bi
bk:
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	c7 = base.B2i32(lK&1 == 0)
	goto bl
bm:
	if c7 == 0 {
		goto eI
	}
eJ:
	ak = bq
	L = aE
	A = ah
	bB = c + 16
	goto q
eK:
	c8 = fh
	goto bn
eI:
	fh = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if fh != 0 {
		goto eK
	}
	goto eJ
bo:
	c9 = 0
	lN = m.G1
	if lN == 2 {
		goto eL
	}
	fj = c9
	fk = c9
eM:
	lU = m.G1
	if lU == 2 {
		goto eN
	}
	fl = c9
eO:
	l3 = m.G1
	if l3 == 0 {
		goto eP
	}
	br = fj
	bs = fk
eQ:
	l6 = m.G1
	if l6 == 0 {
		goto eR
	}
	bt = br
eS:
	l8 = m.G1
	fo = 0
	if base.B2i32(l8 == fo)|base.B2i32(fl == fo) != 0 {
		goto eT
	}
	fp = bt
eU:
	da = fp
I:
	mb = m.G1
	if mb == 0 {
		goto eV
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	ml = m.G1
	if ml == 1 {
		f = c
		g = c8
		h = bq
		i = aE
		j = ah
		k = 7
		goto a
	}
	s = fr
	goto bp
eL:
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ - 8
	lR = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(lR)))
	lS = *(*int32)(unsafe.Add(a, uint32(fi)))
	lT = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	fj = lS
	fk = lT
	goto eM
eW:
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(md))) = 0
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg + 4
	mh = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = bt
	*(*int32)(unsafe.Add(a, uint32(fq)+4)) = bs
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk + 8
	fr = 0
	goto J
eN:
	lV = m.G2
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = lX - 4
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	l2 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	fl = l2
	goto eO
eP:
	l4 = m.G0
	fm = l4 - 16
	m.G0 = fm
	l5 = *(*int32)(unsafe.Add(a, _consts[6]))
	br = l5
	bs = fm
	goto eQ
eR:
	if br == 0 {
		goto eX
	}
	l7 = *(*int32)(unsafe.Add(a, _consts[7]))
	if l7 == 0 {
		da = br
		goto I
	}
	m.StepsLeft = b - 1
	fn = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = fn
	bt = fn
	goto eS
eX:
	da = 20100480
	goto I
eT:
	m.StepsLeft = b - 1
	l9 = Fn11049(m, bt)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == 1 {
		goto eW
	}
	fp = l9
	goto eU
eV:
	m.G0 = bs + 16
	fr = da
	goto J
bq:
	if s == 0 {
		goto K
	}
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(s+72))))
	if mn != 0 {
		goto K
	}
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(s+73))))
	if mo == 0 {
		ak = s
		L = aE
		A = ah
		bB = c + 16
		goto q
	}
K:
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	fs = 0
	ai = fs
	bu = base.B2i32(mp&1 == fs)
	goto br
bs:
	if bu != 0 {
		aj = ai
		by = s
		bz = bu
		bA = ah
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c+96)))
	mr = base.B2i32(bv == 0)
	if bv == 0 {
		aj = ai
		by = s
		bz = bv
		bA = mr
		goto d
	}
	ms = *(*int32)(unsafe.Add(a, uint32(s)))
	bw = ms
	aF = bv
	aG = l + 8
	goto bt
bu:
	m.StepsLeft = b - 1
	mu = Fn9298(m, aF, bw, aG)
	a = m.M
	b = m.StepsLeft
	mv = m.G1
	if mv == 1 {
		f = c
		g = ai
		h = bw
		i = aF
		j = aG
		k = 8
		goto a
	}
	bx = mu
	goto bv
bw:
	ft = base.B2i32(bx == 0)
	if bx == 0 {
		aj = ai
		by = ft
		bz = aF
		bA = aG
		goto d
	}
	mx = *(*int32)(unsafe.Add(a, uint32(l)+8))
	fu = mx
	fv = ft
	goto bx
by:
	fy = by
	fz = aj
	goto bB
bz:
	fx = aj
	goto bA
bC:
	mA = *(*int32)(unsafe.Add(a, uint32(bB+32)))
	bC = base.B2i32(mA == 0)
	goto bD
bE:
	if bC != 0 {
		b2 = bC
		ap = ak
		Q = L
		D = A
		goto f
	}
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	db = base.B2i32(mC&1 == 0)
	goto bF
bG:
	if db == 0 {
		goto eY
	}
eZ:
	df = ak
	bN = L
	o = A
	bO = c + 16
	goto r
e0:
	dc = fA
	goto bH
eY:
	fA = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if fA != 0 {
		goto e0
	}
	goto eZ
bI:
	dd = 0
	mF = m.G1
	if mF == 2 {
		goto e1
	}
	fC = dd
	fD = dd
e2:
	mM = m.G1
	if mM == 2 {
		goto e3
	}
	fE = dd
e4:
	mT = m.G1
	if mT == 0 {
		goto e5
	}
	bD = fC
	bE = fD
e6:
	mW = m.G1
	if mW == 0 {
		goto e7
	}
	bF = bD
e8:
	mY = m.G1
	fH = 0
	if base.B2i32(mY == fH)|base.B2i32(fE == fH) != 0 {
		goto e9
	}
	fI = bF
fa:
	de = fI
L:
	m1 = m.G1
	if m1 == 0 {
		goto fb
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	nb = m.G1
	if nb == 1 {
		f = c
		g = dc
		h = ak
		i = L
		j = A
		k = 9
		goto a
	}
	t = fK
	goto bJ
e1:
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI - 8
	mJ = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(mJ)))
	mK = *(*int32)(unsafe.Add(a, uint32(fB)))
	mL = *(*int32)(unsafe.Add(a, uint32(fB)+4))
	fC = mK
	fD = mL
	goto e2
fc:
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = 0
	m4 = m.G2
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m6 + 4
	m7 = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = bF
	*(*int32)(unsafe.Add(a, uint32(fJ)+4)) = bE
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na + 8
	fK = 0
	goto M
e3:
	mN = m.G2
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = mP - 4
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	fE = mS
	goto e4
e5:
	mU = m.G0
	fF = mU - 16
	m.G0 = fF
	mV = *(*int32)(unsafe.Add(a, _consts[6]))
	bD = mV
	bE = fF
	goto e6
e7:
	if bD == 0 {
		goto fd
	}
	mX = *(*int32)(unsafe.Add(a, _consts[7]))
	if mX == 0 {
		de = bD
		goto L
	}
	m.StepsLeft = b - 1
	fG = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = fG
	bF = fG
	goto e8
fd:
	de = 20100480
	goto L
e9:
	m.StepsLeft = b - 1
	mZ = Fn11049(m, bF)
	a = m.M
	b = m.StepsLeft
	m0 = m.G1
	if m0 == 1 {
		goto fc
	}
	fI = mZ
	goto fa
fb:
	m.G0 = bE + 16
	fK = de
	goto M
bK:
	if t == 0 {
		goto N
	}
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(t+72))))
	if nd != 0 {
		goto N
	}
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(t+73))))
	if ne == 0 {
		df = t
		bN = L
		o = A
		bO = c + 16
		goto r
	}
N:
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	fL = 0
	al = fL
	bG = base.B2i32(nf&1 == fL)
	goto bL
bM:
	if bG != 0 {
		am = al
		bK = t
		bL = bG
		bM = A
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c+96)))
	nh = base.B2i32(bH == 0)
	if bH == 0 {
		am = al
		bK = t
		bL = bH
		bM = nh
		goto e
	}
	ni = *(*int32)(unsafe.Add(a, uint32(t)))
	bI = ni
	aH = bH
	aI = l + 8
	goto bN
bO:
	m.StepsLeft = b - 1
	nk = Fn9298(m, aH, bI, aI)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		f = c
		g = al
		h = bI
		i = aH
		j = aI
		k = 10
		goto a
	}
	bJ = nk
	goto bP
bQ:
	fM = base.B2i32(bJ == 0)
	if bJ == 0 {
		am = al
		bK = fM
		bL = aH
		bM = aI
		goto e
	}
	nn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	fN = nn
	fO = fM
	goto bR
bS:
	fR = bK
	fS = am
	goto bV
bT:
	fQ = am
	goto bU
bW:
	dg = *(*int32)(unsafe.Add(a, uint32(bO+32)))
	fT = dg + 20
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(dg+16))))
	if nq&1 == 0 {
		goto fe
	}
	fU = fT
ff:
	ns = *(*int32)(unsafe.Add(a, uint32(fU+4)))
	bP = ns
	N = dg
	goto bX
fe:
	nr = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = nr
	goto ff
bY:
	bQ = 0
	nu = m.G1
	if nu == 2 {
		goto fg
	}
	B = bP
	dh = bQ
	di = bQ
	dj = bQ
fh:
	nD = m.G1
	if nD == 2 {
		goto fi
	}
	bS = bQ
fj:
	nK = m.G1
	fV = 0
	if base.B2i32(nK == fV)|base.B2i32(bS == fV) != 0 {
		goto fk
	}
	O = dj
fl:
	nN = m.G1
	if nN == 0 {
		goto fm
	}
	dk = dh
	P = di
fn:
	nQ = m.G1
	if base.B2i32(nQ == 0)|base.B2i32(bS == 1) != 0 {
		goto fo
	}
	f1 = dk
fp:
	nT = m.G1
	if nT == 0 {
		goto fq
	}
	dl = f1
fr:
	nU = m.G1
	if nU == 0 {
		goto fs
	}
	bT = B
	ga = dl
	dn = P
ft:
	nV = m.G1
	if base.B2i32(nV == 0)|base.B2i32(bS == 2) != 0 {
		goto fu
	}
	gc = bT
fv:
	nY = m.G1
	if nY == 0 {
		goto fw
	}
O:
	nZ = m.G1
	if nZ == 0 {
		goto fx
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	n9 = m.G1
	if n9 == 1 {
		f = c
		g = bP
		h = N
		i = bN
		j = o
		k = 11
		goto a
	}
	n = gd
	goto bZ
fg:
	nv = m.G2
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nv))) = nx - 16
	ny = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(ny)))
	nz = *(*int32)(unsafe.Add(a, uint32(bR)))
	nA = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	nB = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	nC = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	B = nz
	dh = nC
	di = nA
	dj = nB
	goto fh
k:
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(n1))) = ds
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 + 4
	n5 = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = do
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = dp
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = dq
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = dr
	n6 = m.G2
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = n8 + 16
	gd = 0
	goto P
fi:
	nE = m.G2
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nE))) = nG - 4
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	bS = nJ
	goto fj
fk:
	fW = 0
	m.StepsLeft = b - 1
	nL = Fn5532(m, fW, 16, 19475424)
	a = m.M
	b = m.StepsLeft
	nM = m.G1
	if nM == 1 {
		do = B
		dp = dh
		dq = di
		dr = dj
		ds = fW
		goto k
	}
	O = nL
	goto fl
fm:
	fX = O + 20
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(O+16))))
	fY = nO & 1
	if fY != 0 {
		goto fy
	}
	nP = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = nP
fz:
	dk = fY
	P = fZ
	goto fn
fy:
	fZ = fX
	goto fz
fo:
	m.StepsLeft = b - 1
	nR = Fn8232(m, O)
	a = m.M
	b = m.StepsLeft
	f0 = 1
	nS = m.G1
	if nS == f0 {
		do = B
		dp = dk
		dq = P
		dr = O
		ds = f0
		goto k
	}
	f1 = nR
	goto fp
fq:
	ix = 0
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = ix
	*(*int64)(unsafe.Add(a, uint32(P))) = ix
	dl = base.B2i32(B <= 0)
	goto fr
fs:
	if dl != 0 {
		goto O
	}
	dm = 2
	f2 = 3
	f3 = int32(uint32(B) >> (uint(f2) % 32))
	f4 = f3 | int32(uint32(int32(uint32(B)>>(uint(dm)%32))|B|f3)>>(uint(dm)%32))
	f5 = 4
	f6 = f4 | int32(uint32(f4)>>(uint(f5)%32))
	f7 = f6 | int32(uint32(f6)>>8)
	f8 = int32(uint32(f7) >> 16)
	f9 = (f7|f8)<<(uint(dm)%32) + f5
	*(*int32)(unsafe.Add(a, uint32(P))) = f9
	bT = f9 << (uint(f2) % 32)
	ga = f8
	dn = P + 12
	goto ft
fu:
	gb = 1
	m.StepsLeft = b - 1
	nW = Fn5534(m, gb, bT)
	a = m.M
	b = m.StepsLeft
	nX = m.G1
	if nX == gb {
		do = bT
		dp = ga
		dq = dn
		dr = O
		ds = 2
		goto k
	}
	gc = nW
	goto fv
fw:
	*(*int32)(unsafe.Add(a, uint32(dn))) = gc
	goto O
fx:
	gd = O
	goto P
b0:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	an = l + 8
	goto b1
b2:
	dt = 0
	oc = m.G1
	if oc == 2 {
		goto fA
	}
	du = 2027
	dv = an
	ge = dt
	gf = dt
fB:
	ol = m.G1
	if ol == 2 {
		goto fC
	}
	gg = dt
fD:
	os = m.G1
	if os == 0 {
		goto fE
	}
	dx = ge
	aJ = gf
fF:
	ow = m.G1
	gk = 0
	if base.B2i32(ow == gk)|base.B2i32(gg == gk) != 0 {
		goto fG
	}
fH:
	oy = m.G1
	if oy == 0 {
		goto fI
	}
Q:
	oI = m.G1
	if oI == 1 {
		f = c
		g = n
		h = N
		i = an
		j = o
		k = 12
		goto a
	}
	goto b3
fA:
	od = m.G2
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(od))) = of - 16
	og = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(og)))
	oh = *(*int32)(unsafe.Add(a, uint32(bV)))
	oi = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	oj = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	ok = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	du = oh
	dv = oi
	ge = ok
	gf = oj
	goto fB
fJ:
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = 0
	oB = m.G2
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = oD + 4
	oE = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = du
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = dv
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = dx
	oF = m.G2
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = oH + 16
	goto Q
fC:
	om = m.G2
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(om))) = oo - 4
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	gg = or
	goto fD
fE:
	ot = m.G0
	gh = 16
	dw = ot - gh
	m.G0 = dw
	*(*int32)(unsafe.Add(a, uint32(dw)+12)) = N
	gi = N + 20
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(N+gh))))
	if ou&1 != 0 {
		goto fK
	}
	ov = *(*int32)(unsafe.Add(a, uint32(gi)))
	gj = ov
fL:
	dx = gj
	aJ = dw
	goto fF
fK:
	gj = gi
	goto fL
fG:
	m.StepsLeft = b - 1
	Fn9906(m, dx, du, dv)
	a = m.M
	b = m.StepsLeft
	ox = m.G1
	if ox == 1 {
		goto fJ
	}
	goto fH
fI:
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = aJ + 12
	m.G0 = aJ + 16
	goto Q
b4:
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	bX = base.B2i32(oK&64 == 0)
	goto b5
b6:
	dy = 0
	oN = m.G1
	if oN == 2 {
		goto fM
	}
	gm = dy
	gn = dy
fN:
	oU = m.G1
	if oU == 2 {
		goto fO
	}
	gp = dy
fP:
	o1 = m.G1
	if o1 == 0 {
		goto fQ
	}
	bY = gm
	bZ = gn
fR:
	o4 = m.G1
	if o4 == 0 {
		goto fS
	}
	b0 = bY
fT:
	o6 = m.G1
	gs = 0
	if base.B2i32(o6 == gs)|base.B2i32(gp == gs) != 0 {
		goto fU
	}
	gt = b0
fV:
	dz = gt
R:
	o9 = m.G1
	if o9 == 0 {
		goto fW
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	pj = m.G1
	if pj == 1 {
		f = c
		g = n
		h = bX
		i = an
		j = o
		k = 13
		goto a
	}
	C = gv
	goto b7
fM:
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ - 8
	oR = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(oR)))
	oS = *(*int32)(unsafe.Add(a, uint32(gl)))
	oT = *(*int32)(unsafe.Add(a, uint32(gl)+4))
	gm = oS
	gn = oT
	goto fN
fX:
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(pb))) = 0
	pc = m.G2
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(pc))) = pe + 4
	pf = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = b0
	*(*int32)(unsafe.Add(a, uint32(gu)+4)) = bZ
	pg = m.G2
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	*(*int32)(unsafe.Add(a, uint32(pg))) = pi + 8
	gv = 0
	goto S
fO:
	oV = m.G2
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = oX - 4
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	gp = o0
	goto fP
fQ:
	o2 = m.G0
	gq = o2 - 16
	m.G0 = gq
	o3 = *(*int32)(unsafe.Add(a, _consts[6]))
	bY = o3
	bZ = gq
	goto fR
fS:
	if bY == 0 {
		goto fY
	}
	o5 = *(*int32)(unsafe.Add(a, _consts[7]))
	if o5 == 0 {
		dz = bY
		goto R
	}
	m.StepsLeft = b - 1
	gr = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = gr
	b0 = gr
	goto fT
fY:
	dz = 20100480
	goto R
fU:
	m.StepsLeft = b - 1
	o7 = Fn11049(m, b0)
	a = m.M
	b = m.StepsLeft
	o8 = m.G1
	if o8 == 1 {
		goto fX
	}
	gt = o7
	goto fV
fW:
	m.G0 = bZ + 16
	gv = dz
	goto S
b8:
	pl = base.B2i32(C == 0)
	if C == 0 {
		dB = pl
		goto l
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(C+72))))
	if gw != 0 {
		dB = gw
		goto l
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(C+73))))
	if dA != 0 {
		dB = dA
		goto l
	}
	ao = dA
	b1 = d + 16
	goto s
l:
	dC = dB
	goto b9
ca:
	m.StepsLeft = b - 1
	pn = Fn4274(m, d, C)
	a = m.M
	b = m.StepsLeft
	po = m.G1
	if po == 1 {
		f = c
		g = n
		h = C
		i = dC
		j = o
		k = 14
		goto a
	}
	gx = pn
	goto cb
cc:
	*(*int32)(unsafe.Add(a, uint32(b1+32))) = n
	pq = base.B2i32(n == 0)
	if n == 0 {
		b2 = n
		ap = pq
		Q = ao
		D = o
		goto f
	}
	dD = n & 3
	if dD != 0 {
		b2 = n
		ap = dD
		Q = ao
		D = o
		goto f
	}
	dE = dD
	goto cd
ce:
	m.StepsLeft = b - 1
	Fn5526(m, d, n)
	a = m.M
	b = m.StepsLeft
	ps = m.G1
	if ps == 1 {
		f = c
		g = n
		h = dE
		i = ao
		j = o
		k = 15
		goto a
	}
	goto cf
cg:
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	dF = base.B2i32(pu&1 == 0)
	goto ch
ci:
	if dF == 0 {
		goto fZ
	}
f0:
	aM = ap
	v = Q
	p = D
	cd = d + 16
	goto t
f1:
	dG = gy
	goto cj
fZ:
	gy = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if gy != 0 {
		goto f1
	}
	goto f0
ck:
	dH = 0
	px = m.G1
	if px == 2 {
		goto f2
	}
	gA = dH
	gB = dH
f3:
	pE = m.G1
	if pE == 2 {
		goto f4
	}
	gC = dH
f5:
	pL = m.G1
	if pL == 0 {
		goto f6
	}
	b3 = gA
	b4 = gB
f7:
	pO = m.G1
	if pO == 0 {
		goto f8
	}
	b5 = b3
f9:
	pQ = m.G1
	gF = 0
	if base.B2i32(pQ == gF)|base.B2i32(gC == gF) != 0 {
		goto ga
	}
	gG = b5
gb:
	dI = gG
T:
	pT = m.G1
	if pT == 0 {
		goto gc
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	p3 = m.G1
	if p3 == 1 {
		f = c
		g = dG
		h = ap
		i = Q
		j = D
		k = 16
		goto a
	}
	u = gI
	goto cl
f2:
	py = m.G2
	pz = m.G2
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	*(*int32)(unsafe.Add(a, uint32(py))) = pA - 8
	pB = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(pB)))
	pC = *(*int32)(unsafe.Add(a, uint32(gz)))
	pD = *(*int32)(unsafe.Add(a, uint32(gz)+4))
	gA = pC
	gB = pD
	goto f3
gd:
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = 0
	pW = m.G2
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = pY + 4
	pZ = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = b5
	*(*int32)(unsafe.Add(a, uint32(gH)+4)) = b4
	p0 = m.G2
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = p2 + 8
	gI = 0
	goto U
f4:
	pF = m.G2
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = pH - 4
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	gC = pK
	goto f5
f6:
	pM = m.G0
	gD = pM - 16
	m.G0 = gD
	pN = *(*int32)(unsafe.Add(a, _consts[6]))
	b3 = pN
	b4 = gD
	goto f7
f8:
	if b3 == 0 {
		goto ge
	}
	pP = *(*int32)(unsafe.Add(a, _consts[7]))
	if pP == 0 {
		dI = b3
		goto T
	}
	m.StepsLeft = b - 1
	gE = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = gE
	b5 = gE
	goto f9
ge:
	dI = 20100480
	goto T
ga:
	m.StepsLeft = b - 1
	pR = Fn11049(m, b5)
	a = m.M
	b = m.StepsLeft
	pS = m.G1
	if pS == 1 {
		goto gd
	}
	gG = pR
	goto gb
gc:
	m.G0 = b4 + 16
	gI = dI
	goto U
cm:
	if u == 0 {
		goto V
	}
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(u+72))))
	if p5 != 0 {
		goto V
	}
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(u+73))))
	if p6 == 0 {
		aM = u
		v = Q
		p = D
		cd = d + 16
		goto t
	}
V:
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	gJ = 0
	aq = gJ
	b6 = base.B2i32(p7&1 == gJ)
	goto cn
co:
	if b6 != 0 {
		ar = aq
		ca = u
		cb = b6
		cc = D
		goto g
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d+96)))
	p9 = base.B2i32(b7 == 0)
	if b7 == 0 {
		ar = aq
		ca = u
		cb = b7
		cc = p9
		goto g
	}
	qa = *(*int32)(unsafe.Add(a, uint32(u)))
	b8 = qa
	aK = b7
	aL = l + 8
	goto cp
cq:
	m.StepsLeft = b - 1
	qc = Fn9298(m, aK, b8, aL)
	a = m.M
	b = m.StepsLeft
	qd = m.G1
	if qd == 1 {
		f = c
		g = aq
		h = b8
		i = aK
		j = aL
		k = 17
		goto a
	}
	b9 = qc
	goto cr
cs:
	gK = base.B2i32(b9 == 0)
	if b9 == 0 {
		ar = aq
		ca = gK
		cb = aK
		cc = aL
		goto g
	}
	qf = *(*int32)(unsafe.Add(a, uint32(l)+8))
	gL = qf
	gM = gK
	goto ct
cu:
	gP = ca
	gQ = ar
	goto cx
cv:
	gO = ar
	goto cw
cy:
	gR = *(*int32)(unsafe.Add(a, uint32(cd+16)))
	qi = *(*int32)(unsafe.Add(a, uint32(gR+12)))
	m.StepsLeft = b - 1
	Fn5623(m, qi)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5623(m, gR)
	a = m.M
	b = m.StepsLeft
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ce = base.B2i32(qj&64 == 0)
	goto cz
cA:
	dJ = 0
	qm = m.G1
	if qm == 2 {
		goto gf
	}
	gT = dJ
	gU = dJ
gg:
	qt = m.G1
	if qt == 2 {
		goto gh
	}
	gV = dJ
gi:
	qA = m.G1
	if qA == 0 {
		goto gj
	}
	cf = gT
	cg = gU
gk:
	qD = m.G1
	if qD == 0 {
		goto gl
	}
	ch = cf
gm:
	qF = m.G1
	gY = 0
	if base.B2i32(qF == gY)|base.B2i32(gV == gY) != 0 {
		goto gn
	}
	gZ = ch
gp:
	dK = gZ
W:
	qI = m.G1
	if qI == 0 {
		goto gq
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	qS = m.G1
	if qS == 1 {
		f = c
		g = ce
		h = aM
		i = v
		j = p
		k = 18
		goto a
	}
	E = g1
	goto cB
gf:
	qn = m.G2
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(qn))) = qp - 8
	qq = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(qq)))
	qr = *(*int32)(unsafe.Add(a, uint32(gS)))
	qs = *(*int32)(unsafe.Add(a, uint32(gS)+4))
	gT = qr
	gU = qs
	goto gg
gr:
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	*(*int32)(unsafe.Add(a, uint32(qK))) = 0
	qL = m.G2
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = qN + 4
	qO = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = ch
	*(*int32)(unsafe.Add(a, uint32(g0)+4)) = cg
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR + 8
	g1 = 0
	goto X
gh:
	qu = m.G2
	qv = m.G2
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qu))) = qw - 4
	qx = m.G2
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	gV = qz
	goto gi
gj:
	qB = m.G0
	gW = qB - 16
	m.G0 = gW
	qC = *(*int32)(unsafe.Add(a, _consts[6]))
	cf = qC
	cg = gW
	goto gk
gl:
	if cf == 0 {
		goto gs
	}
	qE = *(*int32)(unsafe.Add(a, _consts[7]))
	if qE == 0 {
		dK = cf
		goto W
	}
	m.StepsLeft = b - 1
	gX = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = gX
	ch = gX
	goto gm
gs:
	dK = 20100480
	goto W
gn:
	m.StepsLeft = b - 1
	qG = Fn11049(m, ch)
	a = m.M
	b = m.StepsLeft
	qH = m.G1
	if qH == 1 {
		goto gr
	}
	gZ = qG
	goto gp
gq:
	m.G0 = cg + 16
	g1 = dK
	goto X
cC:
	qU = base.B2i32(E == 0)
	if E == 0 {
		dM = qU
		goto m
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(E+72))))
	if g2 != 0 {
		dM = g2
		goto m
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(E+73))))
	if dL != 0 {
		dM = dL
		goto m
	}
	as = dL
	ci = d + 16
	goto u
m:
	dN = dM
	goto cD
cE:
	m.StepsLeft = b - 1
	qW = Fn4274(m, d, E)
	a = m.M
	b = m.StepsLeft
	qX = m.G1
	if qX == 1 {
		f = c
		g = E
		h = dN
		i = v
		j = p
		k = 19
		goto a
	}
	g3 = qW
	goto cF
cG:
	*(*int32)(unsafe.Add(a, uint32(ci+16))) = 0
	dO = d & 3
	goto cH
cI:
	g4 = *(*int32)(unsafe.Add(a, uint32(d)))
	g5 = base.B2i32(g4&31 == 28)
	if g4&31 == 28 {
		g6 = g5
		goto cM
	}
	dP = g5
	goto cJ
cK:
	m.StepsLeft = b - 1
	Fn10661(m, d, c)
	a = m.M
	b = m.StepsLeft
	q1 = m.G1
	if q1 == 1 {
		f = c
		g = dP
		h = as
		i = v
		j = p
		k = 20
		goto a
	}
	goto cL
cN:
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	dQ = base.B2i32(q3&1 == 0)
	goto cO
cP:
	if dQ == 0 {
		goto gt
	}
gu:
	aP = as
	av = v
	F = p
	ct = c + 16
	goto v
gv:
	dR = g7
	goto cQ
gt:
	g7 = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if g7 != 0 {
		goto gv
	}
	goto gu
cR:
	dS = 0
	q6 = m.G1
	if q6 == 2 {
		goto gw
	}
	g9 = dS
	ha = dS
gx:
	rd = m.G1
	if rd == 2 {
		goto gy
	}
	hb = dS
gz:
	rk = m.G1
	if rk == 0 {
		goto gA
	}
	cj = g9
	ck = ha
gB:
	rn = m.G1
	if rn == 0 {
		goto gC
	}
	cl = cj
gD:
	rp = m.G1
	he = 0
	if base.B2i32(rp == he)|base.B2i32(hb == he) != 0 {
		goto gE
	}
	hf = cl
gF:
	dT = hf
Y:
	rs = m.G1
	if rs == 0 {
		goto gG
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	rC = m.G1
	if rC == 1 {
		f = c
		g = dR
		h = as
		i = v
		j = p
		k = 21
		goto a
	}
	w = hh
	goto cS
gw:
	q7 = m.G2
	q8 = m.G2
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	*(*int32)(unsafe.Add(a, uint32(q7))) = q9 - 8
	ra = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(ra)))
	rb = *(*int32)(unsafe.Add(a, uint32(g8)))
	rc = *(*int32)(unsafe.Add(a, uint32(g8)+4))
	g9 = rb
	ha = rc
	goto gx
gH:
	rt = m.G2
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	*(*int32)(unsafe.Add(a, uint32(ru))) = 0
	rv = m.G2
	rw = m.G2
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	*(*int32)(unsafe.Add(a, uint32(rv))) = rx + 4
	ry = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(ry)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = cl
	*(*int32)(unsafe.Add(a, uint32(hg)+4)) = ck
	rz = m.G2
	rA = m.G2
	rB = *(*int32)(unsafe.Add(a, uint32(rA)))
	*(*int32)(unsafe.Add(a, uint32(rz))) = rB + 8
	hh = 0
	goto Z
gy:
	re = m.G2
	rf = m.G2
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	*(*int32)(unsafe.Add(a, uint32(re))) = rg - 4
	rh = m.G2
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	hb = rj
	goto gz
gA:
	rl = m.G0
	hc = rl - 16
	m.G0 = hc
	rm = *(*int32)(unsafe.Add(a, _consts[6]))
	cj = rm
	ck = hc
	goto gB
gC:
	if cj == 0 {
		goto gI
	}
	ro = *(*int32)(unsafe.Add(a, _consts[7]))
	if ro == 0 {
		dT = cj
		goto Y
	}
	m.StepsLeft = b - 1
	hd = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ck)+12)) = hd
	cl = hd
	goto gD
gI:
	dT = 20100480
	goto Y
gE:
	m.StepsLeft = b - 1
	rq = Fn11049(m, cl)
	a = m.M
	b = m.StepsLeft
	rr = m.G1
	if rr == 1 {
		goto gH
	}
	hf = rq
	goto gF
gG:
	m.G0 = ck + 16
	hh = dT
	goto Z
cT:
	if w == 0 {
		goto aa
	}
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(w+72))))
	if rE != 0 {
		goto aa
	}
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(w+73))))
	if rF == 0 {
		aP = w
		av = v
		F = p
		ct = c + 16
		goto v
	}
aa:
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	hi = 0
	at = hi
	cm = base.B2i32(rG&1 == hi)
	goto cU
cV:
	if cm != 0 {
		au = at
		cq = w
		cr = cm
		cs = p
		goto h
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c+96)))
	rI = base.B2i32(cn == 0)
	if cn == 0 {
		au = at
		cq = w
		cr = cn
		cs = rI
		goto h
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(w)))
	co = rJ
	aN = cn
	aO = l + 8
	goto cW
cX:
	m.StepsLeft = b - 1
	rL = Fn9298(m, aN, co, aO)
	a = m.M
	b = m.StepsLeft
	rM = m.G1
	if rM == 1 {
		f = c
		g = at
		h = co
		i = aN
		j = aO
		k = 22
		goto a
	}
	cp = rL
	goto cY
cZ:
	hj = base.B2i32(cp == 0)
	if cp == 0 {
		au = at
		cq = hj
		cr = aN
		cs = aO
		goto h
	}
	rO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	hk = rO
	hl = hj
	goto c0
c1:
	ho = cq
	hp = au
	goto c4
c2:
	hn = au
	goto c3
c5:
	rR = *(*int32)(unsafe.Add(a, uint32(ct+20)))
	dU = base.B2i32(rR == 0)
	goto c6
c7:
	if dU != 0 {
		goto y
	}
	rT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cu = base.B2i32(rT&1 == 0)
	goto c8
c9:
	if cu == 0 {
		goto gJ
	}
	hq = cu
gK:
	d0 = hq
	aS = aP
	G = av
	H = F
	cE = c + 16
	goto w
gL:
	dW = dV
	goto da
gJ:
	dV = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if dV != 0 {
		goto gL
	}
	hq = dV
	goto gK
db:
	dX = 0
	rW = m.G1
	if rW == 2 {
		goto gM
	}
	hs = dX
	ht = dX
gN:
	r3 = m.G1
	if r3 == 2 {
		goto gO
	}
	hu = dX
gP:
	sa = m.G1
	if sa == 0 {
		goto gQ
	}
	cv = hs
	cw = ht
gR:
	sd = m.G1
	if sd == 0 {
		goto gS
	}
	cx = cv
gT:
	sf = m.G1
	hx = 0
	if base.B2i32(sf == hx)|base.B2i32(hu == hx) != 0 {
		goto gU
	}
	hy = cx
gV:
	dY = hy
ab:
	si = m.G1
	if si == 0 {
		goto gW
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	ss = m.G1
	if ss == 1 {
		f = c
		g = dW
		h = aP
		i = av
		j = F
		k = 23
		goto a
	}
	x = hA
	goto dc
gM:
	rX = m.G2
	rY = m.G2
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	*(*int32)(unsafe.Add(a, uint32(rX))) = rZ - 8
	r0 = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(r0)))
	r1 = *(*int32)(unsafe.Add(a, uint32(hr)))
	r2 = *(*int32)(unsafe.Add(a, uint32(hr)+4))
	hs = r1
	ht = r2
	goto gN
gX:
	sj = m.G2
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	*(*int32)(unsafe.Add(a, uint32(sk))) = 0
	sl = m.G2
	sm = m.G2
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	*(*int32)(unsafe.Add(a, uint32(sl))) = sn + 4
	so = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(so)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = cx
	*(*int32)(unsafe.Add(a, uint32(hz)+4)) = cw
	sp = m.G2
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(sp))) = sr + 8
	hA = 0
	goto ac
gO:
	r4 = m.G2
	r5 = m.G2
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	*(*int32)(unsafe.Add(a, uint32(r4))) = r6 - 4
	r7 = m.G2
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	hu = r9
	goto gP
gQ:
	sb = m.G0
	hv = sb - 16
	m.G0 = hv
	sc = *(*int32)(unsafe.Add(a, _consts[6]))
	cv = sc
	cw = hv
	goto gR
gS:
	if cv == 0 {
		goto gY
	}
	se = *(*int32)(unsafe.Add(a, _consts[7]))
	if se == 0 {
		dY = cv
		goto ab
	}
	m.StepsLeft = b - 1
	hw = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = hw
	cx = hw
	goto gT
gY:
	dY = 20100480
	goto ab
gU:
	m.StepsLeft = b - 1
	sg = Fn11049(m, cx)
	a = m.M
	b = m.StepsLeft
	sh = m.G1
	if sh == 1 {
		goto gX
	}
	hy = sg
	goto gV
gW:
	m.G0 = cw + 16
	hA = dY
	goto ac
dd:
	if x == 0 {
		goto ad
	}
	su = int32(*(*uint8)(unsafe.Add(a, uint32(x+72))))
	if su != 0 {
		goto ad
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(x+73))))
	if hB == 0 {
		d0 = hB
		aS = x
		G = av
		H = F
		cE = c + 16
		goto w
	}
ad:
	sv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	hC = 0
	aw = hC
	cy = base.B2i32(sv&1 == hC)
	goto de
df:
	if cy != 0 {
		ax = aw
		cB = x
		cC = cy
		cD = F
		goto i
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if dZ == 0 {
		ax = aw
		cB = x
		cC = dZ
		cD = F
		goto i
	}
	sx = *(*int32)(unsafe.Add(a, uint32(x)))
	cz = sx
	aQ = dZ
	aR = l + 8
	goto dg
dh:
	m.StepsLeft = b - 1
	sz = Fn9298(m, aQ, cz, aR)
	a = m.M
	b = m.StepsLeft
	sA = m.G1
	if sA == 1 {
		f = c
		g = aw
		h = cz
		i = aQ
		j = aR
		k = 24
		goto a
	}
	cA = sz
	goto di
dj:
	hD = base.B2i32(cA == 0)
	if cA == 0 {
		ax = aw
		cB = hD
		cC = aQ
		cD = aR
		goto i
	}
	sC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	hE = sC
	hF = hD
	goto dk
dl:
	hG = ax
	goto dm
dn:
	hH = c
	goto do
dp:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	sF = *(*int32)(unsafe.Add(a, _consts[8]))
	sG = *(*int32)(unsafe.Add(a, uint32(cE+20)))
	R = sG
	cF = sF
	goto dq
dr:
	if cF != 0 {
		h0 = cF
		goto dv
	}
	cG = l + 4
	goto ds
dt:
	aT = 0
	sJ = m.G1
	if sJ == 2 {
		goto gZ
	}
	cI = cG
	hI = aT
	hJ = aT
	hK = aT
g0:
	sS = m.G1
	if sS == 2 {
		goto g1
	}
	hL = aT
g2:
	sZ = m.G1
	if sZ == 0 {
		goto g3
	}
	hR = aT
	cK = hI
	hS = hJ
	cL = hK
g4:
	s3 = m.G1
	if s3 == 0 {
		goto g5
	}
	d3 = hS
g6:
	s6 = m.G1
	hZ = 0
	if base.B2i32(s6 == hZ)|base.B2i32(hL == hZ) != 0 {
		goto g7
	}
ae:
	s8 = m.G1
	if s8 == 0 {
		goto g8
	}
af:
	ti = m.G1
	if ti == 1 {
		f = R
		g = cG
		h = aS
		i = G
		j = H
		k = 25
		goto a
	}
	goto du
gZ:
	sK = m.G2
	sL = m.G2
	sM = *(*int32)(unsafe.Add(a, uint32(sL)))
	*(*int32)(unsafe.Add(a, uint32(sK))) = sM - 16
	sN = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(sN)))
	sO = *(*int32)(unsafe.Add(a, uint32(cH)))
	sP = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	sQ = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	sR = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	cI = sO
	hI = sR
	hJ = sP
	hK = sQ
	goto g0
g9:
	s9 = m.G2
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	*(*int32)(unsafe.Add(a, uint32(ta))) = d4
	tb = m.G2
	tc = m.G2
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	*(*int32)(unsafe.Add(a, uint32(tb))) = td + 4
	te = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(te)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cI
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = d3
	*(*int32)(unsafe.Add(a, uint32(cM)+8)) = cL
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = cK
	tf = m.G2
	tg = m.G2
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	*(*int32)(unsafe.Add(a, uint32(tf))) = th + 16
	goto af
g1:
	sT = m.G2
	sU = m.G2
	sV = *(*int32)(unsafe.Add(a, uint32(sU)))
	*(*int32)(unsafe.Add(a, uint32(sT))) = sV - 4
	sW = m.G2
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	sY = *(*int32)(unsafe.Add(a, uint32(sX)))
	hL = sY
	goto g2
g3:
	s0 = m.G0
	d1 = s0 - 16
	m.G0 = d1
	hM = *(*int32)(unsafe.Add(a, _consts[9]))
	hN = *(*int32)(unsafe.Add(a, _consts[8]))
	if hN != 0 {
		cJ = hN
		goto ag
	}
	m.StepsLeft = b - 1
	hO = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d1)+8)) = hO
	hP = 0
	hQ = *(*int32)(unsafe.Add(a, uint32(hO+28)))
	if hQ == hP {
		cJ = hP
		goto ag
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(hQ+12)))
	cJ = s1
ag:
	s2 = *(*int32)(unsafe.Add(a, uint32(hM+44)))
	hR = base.B2i32(cJ != s2)
	cK = d1
	hS = cJ
	cL = hM
	goto g4
g5:
	if hR == 0 {
		goto ha
	}
	hV = *(*int32)(unsafe.Add(a, _consts[8]))
	if hV != 0 {
		d2 = hV
		goto ah
	}
	m.StepsLeft = b - 1
	hW = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cK)+12)) = hW
	hX = 0
	hY = *(*int32)(unsafe.Add(a, uint32(hW+28)))
	if hY == hX {
		d2 = hX
		goto ah
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(hY+12)))
	d2 = s5
ah:
	d3 = d2
	goto g6
ha:
	hT = cL + 48
	s4 = *(*int32)(unsafe.Add(a, uint32(hT)))
	hU = s4 + 1
	*(*int32)(unsafe.Add(a, uint32(hT))) = hU
	*(*int32)(unsafe.Add(a, uint32(cI))) = hU
	goto ae
g7:
	d4 = 0
	m.StepsLeft = b - 1
	Fn11339(m, d3, cL, d4, d4, cI)
	a = m.M
	b = m.StepsLeft
	s7 = m.G1
	if s7 == 1 {
		goto g9
	}
	goto ae
g8:
	m.G0 = cK + 16
	goto af
dw:
	tk = *(*int32)(unsafe.Add(a, uint32(R+4)))
	cN = tk
	goto dx
dy:
	d5 = 0
	tm = m.G1
	if tm == 2 {
		goto hb
	}
	S = cN
	d7 = d5
	d8 = d5
hc:
	tu = m.G1
	if tu == 2 {
		goto hd
	}
	d9 = d5
he:
	tB = m.G1
	h1 = 0
	if base.B2i32(tB == h1)|base.B2i32(d9 == h1) != 0 {
		goto hf
	}
	T = d8
hg:
	tE = m.G1
	if tE == 0 {
		goto hh
	}
	ea = d7
hi:
	tF = m.G1
	if tF == 0 {
		goto hj
	}
	cO = S
	ia = ea
hk:
	tG = m.G1
	if base.B2i32(tG == 0)|base.B2i32(d9 == 1) != 0 {
		goto hl
	}
	ib = cO
hm:
	tJ = m.G1
	if tJ == 0 {
		goto hn
	}
ai:
	tK = m.G1
	if tK == 0 {
		goto ho
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	tU = m.G1
	if tU == 1 {
		f = R
		g = cN
		h = aS
		i = G
		j = H
		k = 26
		goto a
	}
	U = ih
	goto dz
hb:
	tn = m.G2
	to = m.G2
	tp = *(*int32)(unsafe.Add(a, uint32(to)))
	*(*int32)(unsafe.Add(a, uint32(tn))) = tp - 12
	tq = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(tq)))
	tr = *(*int32)(unsafe.Add(a, uint32(d6)))
	ts = *(*int32)(unsafe.Add(a, uint32(d6)+8))
	tt = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	S = tr
	d7 = tt
	d8 = ts
	goto hc
ak:
	tL = m.G2
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	*(*int32)(unsafe.Add(a, uint32(tM))) = ig
	tN = m.G2
	tO = m.G2
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	*(*int32)(unsafe.Add(a, uint32(tN))) = tP + 4
	tQ = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(tQ)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ic
	*(*int32)(unsafe.Add(a, uint32(ed)+4)) = id
	*(*int32)(unsafe.Add(a, uint32(ed)+8)) = ie
	tR = m.G2
	tS = m.G2
	tT = *(*int32)(unsafe.Add(a, uint32(tS)))
	*(*int32)(unsafe.Add(a, uint32(tR))) = tT + 12
	ih = 0
	goto aj
hd:
	tv = m.G2
	tw = m.G2
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	*(*int32)(unsafe.Add(a, uint32(tv))) = tx - 4
	ty = m.G2
	tz = *(*int32)(unsafe.Add(a, uint32(ty)))
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	d9 = tA
	goto he
hf:
	m.StepsLeft = b - 1
	tC = Fn5695(m, 16)
	a = m.M
	b = m.StepsLeft
	tD = m.G1
	if tD == 1 {
		ic = S
		id = d7
		ie = d8
		ig = 0
		goto ak
	}
	T = tC
	goto hg
hh:
	iy = 0
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = iy
	*(*int64)(unsafe.Add(a, uint32(T))) = iy
	ea = base.B2i32(S <= 0)
	goto hi
hj:
	if ea != 0 {
		goto ai
	}
	eb = 2
	h2 = 3
	h3 = int32(uint32(S) >> (uint(h2) % 32))
	h4 = h3 | int32(uint32(int32(uint32(S)>>(uint(eb)%32))|S|h3)>>(uint(eb)%32))
	h5 = 4
	h6 = h4 | int32(uint32(h4)>>(uint(h5)%32))
	h7 = h6 | int32(uint32(h6)>>8)
	h8 = int32(uint32(h7) >> 16)
	h9 = (h7|h8)<<(uint(eb)%32) + h5
	*(*int32)(unsafe.Add(a, uint32(T))) = h9
	cO = h9 << (uint(h2) % 32)
	ia = h8
	goto hk
hl:
	ec = 1
	m.StepsLeft = b - 1
	tH = Fn5534(m, ec, cO)
	a = m.M
	b = m.StepsLeft
	tI = m.G1
	if tI == ec {
		ic = cO
		id = ia
		ie = T
		ig = ec
		goto ak
	}
	ib = tH
	goto hm
hn:
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ib
	goto ai
ho:
	ih = T
	goto aj
dA:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = U
	ay = l + 8
	goto dB
dC:
	m.StepsLeft = b - 1
	Fn9906(m, R, 2026, ay)
	a = m.M
	b = m.StepsLeft
	tX = m.G1
	if tX == 1 {
		f = R
		g = U
		h = ay
		i = G
		j = H
		k = 27
		goto a
	}
	goto dD
dE:
	tZ = *(*int32)(unsafe.Add(a, _consts[8]))
	if tZ == 0 {
		goto hp
	}
hq:
	t5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	aU = t5 & 64
	goto dF
hp:
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	t0 = *(*int32)(unsafe.Add(a, uint32(I+184)))
	ii = *(*int32)(unsafe.Add(a, uint32(I+44)))
	if t0 != ii {
		goto al
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(I+188)))
	t2 = *(*int32)(unsafe.Add(a, uint32(I+48)))
	if t1 != t2 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn9966(m, I, ii)
	a = m.M
	b = m.StepsLeft
al:
	ee = I + 48
	t3 = *(*int32)(unsafe.Add(a, uint32(ee)))
	ij = t3 - 1
	*(*int32)(unsafe.Add(a, uint32(ee))) = ij
	*(*int32)(unsafe.Add(a, uint32(l+4))) = ij
	t4 = *(*int32)(unsafe.Add(a, uint32(ee)))
	if t4 == 0 {
		goto hr
	}
hs:
	goto hq
hr:
	*(*int32)(unsafe.Add(a, uint32(I+44))) = 0
	m.StepsLeft = b - 1
	Fn9948(m, I+40)
	a = m.M
	b = m.StepsLeft
	goto hs
dG:
	ik = t6
	goto dH
dI:
	t7 = m.G1
	if base.B2i32(t7 == 0)|base.B2i32(e == 28) != 0 {
		goto ht
	}
	V = aU
hu:
	uF = m.G1
	if uF == 0 {
		goto hv
	}
hw:
	uI = m.G1
	if base.B2i32(uI == 0)|base.B2i32(e == 29) != 0 {
		goto hx
	}
	eh = V
hy:
	uL = m.G1
	if uL == 0 {
		cS = eh
		goto x
	}
	iv = eh
	goto dJ
ht:
	ef = 0
	t8 = m.G1
	if t8 == 2 {
		goto hz
	}
	im = ef
	in = ef
hA:
	uf = m.G1
	if uf == 2 {
		goto hB
	}
	io = ef
hC:
	um = m.G1
	if um == 0 {
		goto hD
	}
	cP = im
	cQ = in
hE:
	up = m.G1
	if up == 0 {
		goto hF
	}
	cR = cP
hG:
	ur = m.G1
	ir = 0
	if base.B2i32(ur == ir)|base.B2i32(io == ir) != 0 {
		goto hH
	}
	is = cR
hI:
	eg = is
am:
	uu = m.G1
	if uu == 0 {
		goto hJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	uE = m.G1
	if uE == 1 {
		f = aU
		g = U
		h = ay
		i = G
		j = H
		k = 28
		goto a
	}
	V = iu
	goto hu
hz:
	t9 = m.G2
	ua = m.G2
	ub = *(*int32)(unsafe.Add(a, uint32(ua)))
	*(*int32)(unsafe.Add(a, uint32(t9))) = ub - 8
	uc = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(uc)))
	ud = *(*int32)(unsafe.Add(a, uint32(il)))
	ue = *(*int32)(unsafe.Add(a, uint32(il)+4))
	im = ud
	in = ue
	goto hA
hK:
	uv = m.G2
	uw = *(*int32)(unsafe.Add(a, uint32(uv)))
	*(*int32)(unsafe.Add(a, uint32(uw))) = 0
	ux = m.G2
	uy = m.G2
	uz = *(*int32)(unsafe.Add(a, uint32(uy)))
	*(*int32)(unsafe.Add(a, uint32(ux))) = uz + 4
	uA = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(uA)))
	*(*int32)(unsafe.Add(a, uint32(it))) = cR
	*(*int32)(unsafe.Add(a, uint32(it)+4)) = cQ
	uB = m.G2
	uC = m.G2
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	*(*int32)(unsafe.Add(a, uint32(uB))) = uD + 8
	iu = 0
	goto an
hB:
	ug = m.G2
	uh = m.G2
	ui = *(*int32)(unsafe.Add(a, uint32(uh)))
	*(*int32)(unsafe.Add(a, uint32(ug))) = ui - 4
	uj = m.G2
	uk = *(*int32)(unsafe.Add(a, uint32(uj)))
	ul = *(*int32)(unsafe.Add(a, uint32(uk)))
	io = ul
	goto hC
hD:
	un = m.G0
	ip = un - 16
	m.G0 = ip
	uo = *(*int32)(unsafe.Add(a, _consts[6]))
	cP = uo
	cQ = ip
	goto hE
hF:
	if cP == 0 {
		goto hL
	}
	uq = *(*int32)(unsafe.Add(a, _consts[7]))
	if uq == 0 {
		eg = cP
		goto am
	}
	m.StepsLeft = b - 1
	iq = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cQ)+12)) = iq
	cR = iq
	goto hG
hL:
	eg = 20100480
	goto am
hH:
	m.StepsLeft = b - 1
	us = Fn11049(m, cR)
	a = m.M
	b = m.StepsLeft
	ut = m.G1
	if ut == 1 {
		goto hK
	}
	is = us
	goto hI
hJ:
	m.G0 = cQ + 16
	iu = eg
	goto an
hv:
	if V == 0 {
		goto ao
	}
	uG = int32(*(*uint8)(unsafe.Add(a, uint32(V+72))))
	if uG != 0 {
		goto ao
	}
	uH = int32(*(*uint8)(unsafe.Add(a, uint32(V+73))))
	if uH == 0 {
		cS = d + 16
		goto x
	}
ao:
	goto hw
hx:
	m.StepsLeft = b - 1
	uJ = Fn4274(m, d, V)
	a = m.M
	b = m.StepsLeft
	uK = m.G1
	if uK == 1 {
		f = V
		g = U
		h = ay
		i = G
		j = H
		k = 29
		goto a
	}
	eh = uJ
	goto hy
dK:
	iw = iv
	goto dL
dM:
	*(*int32)(unsafe.Add(a, uint32(cS+20))) = U
	goto dN
dO:
	m.StepsLeft = b - 1
	Fn5628(m, d)
	a = m.M
	b = m.StepsLeft
	uP = m.G1
	if uP == 1 {
		f = cS
		g = U
		h = ay
		i = G
		j = H
		k = 30
		goto a
	}
	goto y
dP:
	m.G0 = l + 16
	goto dQ
}
func Fn5775(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, cm, cn, co, cp, cq, e, cr, cs, ct, cu, cv, cw, cx, cy, aj int32
	var ak, A, aY, aZ, a0, a1, a2, cz, cA, cB, cC, cD, cE, cF, k, cG int32
	var cH, d, f, cI, a3, cJ, cK, cL, K, a4, a5, a6, a7, al, a8, cM int32
	var a9, cN, am, an, p, c, B, g, l, n, cO, ba, cP, cQ, q, cR int32
	var cS, bb, cT, cU, cV, cW, cX, bc, cY, cZ, L, bd, c0, c1, ao, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, be, da, db, bf, dc, dd, de, df, dg int32
	var dh, di, bg, dj, dk, dl, bh, bi, dm, N, dn, bj, bk, do, h, dp int32
	var C, dq, dr, ds, dt, du, O, dv, dw, dx, dy, D, bl, bm, bn, dz int32
	var dA, dB, dC, dD, dE, dF, bo, dG, dH, bp, bq, br, bs, dI, bt, bu int32
	var bv, dJ, dK, dL, ap, bw, aq, ar, as, bx, by, at, dM, bz, dN, dO int32
	var dP, dQ, dR, dS, dT, dU, P, dV, dW, dX, bA, dY, bB, dZ, d0, r int32
	var au, d1, d2, bC, bD, bE, bF, d3, av, bG, bH, aw, ax, d4, Q, d5 int32
	var d6, d7, d8, d9, E, ea, eb, ec, ed, ee, F, s, bI, bJ, ay, ef int32
	var eg, eh, ei, ej, ek, el, R, em, en, bK, eo, ep, az, i, eq, S int32
	var er, bL, es, et, T, eu, ev, U, ew, ex, bM, ey, aA, ez, eA, eB int32
	var aB, aC, aD, eC, bN, eD, eE, eF, aE, aF, aG, aH, aI, eG, eH, eI int32
	var eJ, eK, eL, G, eM, eN, eO, eP, eQ, bO, eR, V, W, eS, bP, eT int32
	var eU, eV, eW, eX, aJ, eY, eZ, e0, X, Y, bQ, e1, e2, e3, e4, e5 int32
	var e6, e7, bR, e8, e9, Z, aK, fa, bS, bT, fb, fc, fd, fe, ff, fg int32
	var fh, fi, aL, fj, fk, fl, fm, aa, H, ab, fn, bU, fo, bV, fp, fq int32
	var fr, fs, ft, bW, fu, fv, aM, aN, bX, fw, bY, aO, aP, aQ, I, bZ int32
	var b0, fx, fy, fz, b1, b2, ac, aR, fA, fB, fC, fD, fE, fF, ad, fG int32
	var fH, fI, fJ, ae, aS, aT, aU, fK, fL, fM, fN, fO, fP, fQ, fR, b3 int32
	var b4, fS, fT, b5, fU, fV, fW, fX, fY, fZ, f0, af, f1, f2, f3, b6 int32
	var f4, b7, f5, ag, f6, b8, f7, f8, f9, b9, ga, gb, ca, gc, cb, cc int32
	var cd, ce, cf, gd, ge, gf, cg, ch, ci, cj, gg, ah, gh, aV, gi, ck int32
	var aW, aX, cl, gj, J, gk, gl, ai, gm, t, u, v, w, x, y, z int32
	var gn, gp, gq, gr, gs, gt, j, gu, gv, gw int32
	_ = eD
	o = 0
	cm = m.G1
	if cm == 2 {
		goto m
	}
	aj = l0
	ak = l1
	A = l2
	aY = o
	aZ = o
	a0 = o
	a1 = o
	a2 = o
n:
	cz = m.G1
	if cz == 2 {
		goto o
	}
	k = o
p:
	cG = m.G1
	if cG == 0 {
		goto q
	}
	an = aj
	p = ak
	c = aY
	B = aZ
	g = a0
	l = a1
	n = a2
r:
	cO = m.G1
	ba = 0
	if base.B2i32(cO == ba)|base.B2i32(k == ba) != 0 {
		goto s
	}
	q = an
t:
	cR = m.G1
	if cR == 0 {
		goto u
	}
v:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(k == 1) != 0 {
		goto w
	}
	N = q
x:
	dn = m.G1
	if dn == 0 {
		goto y
	}
	h = p
z:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(k == 2) != 0 {
		goto A
	}
	bB = N
B:
	dZ = m.G1
	if dZ == 0 {
		goto C
	}
	aw = bB
	ax = B
D:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(k == 3) != 0 {
		goto E
	}
F:
	eQ = m.G1
	if eQ == 0 {
		goto G
	}
	V = aw
	W = ax
H:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(k == 4) != 0 {
		goto I
	}
J:
	aa = V
	H = h
	ab = W
c:
	fn = m.G1
	if fn == 0 {
		goto K
	}
	aM = aa
	aN = ab
	bX = l
L:
	fw = m.G1
	if fw == 0 {
		goto M
	}
	bY = H
	aO = aN
	aP = bX
N:
	aQ = aM
	I = bY
	bZ = g
	b0 = n
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = m.G1
	if fx == 0 {
		goto P
	}
	ac = bZ
	aR = b0
Q:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(k == 5) != 0 {
		goto R
	}
	b7 = ac
S:
	f5 = m.G1
	if f5 == 0 {
		goto T
	}
	ce = I
	cf = b7
U:
	gd = m.G1
	if gd == 0 {
		goto V
	}
	cg = ce
	ch = cf
W:
	ci = cg
	cj = ch
X:
	gg = m.G1
	if gg == 0 {
		goto Y
	}
Z:
	m.StepsLeft = b
	return
m:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 32
	cq = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(e)))
	cs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cx = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = cr
	ak = cy
	A = cs
	aY = ct
	aZ = cu
	a0 = cv
	a1 = cw
	a2 = cx
	goto n
a:
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = z
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 4
	gt = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = y
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 32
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
	k = cF
	goto p
q:
	cH = m.G0
	d = cH + -64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aj
	f = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = f
	cI = *(*int32)(unsafe.Add(a, uint32(f+76)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = cI
	a3 = f + 8
	cJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(a3)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cL
	K = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ak
	a4 = 10
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = a4
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = K
	a5 = 12
	a6 = *(*int32)(unsafe.Add(a, uint32(f+a5)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(f+28)))
	al = *(*int32)(unsafe.Add(a, uint32(a7+16)))
	a8 = *(*int32)(unsafe.Add(a, uint32(al+44)))
	cM = *(*int32)(unsafe.Add(a, uint32(a7+a5)))
	a9 = base.B2i32(a8 != cM)
	if a9 == K {
		goto aa
	}
	am = K
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = am
	an = am
	p = f
	c = d
	B = a9
	g = a6
	l = al
	n = a8
	goto r
aa:
	cN = *(*int32)(unsafe.Add(a, uint32(al+48)))
	am = cN
	goto ab
s:
	m.StepsLeft = b - 1
	cP = Fn5695(m, 49176)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		t = an
		u = p
		v = B
		w = g
		x = l
		y = n
		z = 0
		goto a
	}
	q = cP
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[11]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	goto v
w:
	bb = 0
	cT = m.G1
	if cT == 2 {
		goto ac
	}
	L = q
	bd = bb
ad:
	c0 = m.G0
	c1 = m.G1
	if c1 != 0 {
		goto ae
	}
	ao = c0
af:
	c2 = m.G1
	c3 = m.G1
	if c3 == 2 {
		goto ag
	}
	be = bb
ah:
	if base.B2i32(c2 == 0)|base.B2i32(be == 0) != 0 {
		goto ai
	}
	bf = L
aj:
	dc = m.G1
	if dc == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bi = 1
	dm = m.G1
	if dm == bi {
		t = q
		u = p
		v = B
		w = g
		x = l
		y = n
		z = bi
		goto a
	}
	N = bh
	goto x
al:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = L
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = ao
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 8
	bh = 0
	goto f
ac:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 8
	cX = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(bc)))
	cZ = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	L = cY
	bd = cZ
	goto ad
ae:
	ao = bd
	goto af
ag:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	be = c9
	goto ah
ai:
	m.StepsLeft = b - 1
	da = Fn12260(m, L)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto al
	}
	bf = da
	goto aj
ak:
	m.G0 = ao
	bh = bf
	goto f
y:
	if N != 0 {
		do = *(*int32)(unsafe.Add(a, uint32(c)+28))
		h = do
		goto z
	}
	bj = p + 12
	bk = c + 4
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	aa = bj
	H = p
	ab = bk
	goto c
A:
	C = 0
	dq = m.G1
	if dq == 2 {
		goto am
	}
	D = h
	bl = C
	bm = C
	bn = C
an:
	dz = m.G1
	if dz == 2 {
		goto ao
	}
	bo = C
ap:
	dG = m.G1
	dH = m.G1
	if dH != 0 {
		goto aq
	}
	bp = 12
	bq = *(*int32)(unsafe.Add(a, uint32(D+bp)))
	br = 16
	bs = bq + br
	dI = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(D+28)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu+br)))
	dJ = *(*int32)(unsafe.Add(a, uint32(bv+44)))
	dK = *(*int32)(unsafe.Add(a, uint32(bu+bp)))
	if dJ == dK {
		goto ar
	}
	ap = bt
as:
	bw = *(*int32)(unsafe.Add(a, uint32(bq+20)))
	aq = dI
	ar = bw
	as = ap
	bx = base.B2i32(ap == bw)
at:
	if bx != 0 {
		goto au
	}
	by = 1
av:
	at = 0
	dM = m.G1
	if base.B2i32(dM == at)|base.B2i32(bo == at) != 0 {
		goto aw
	}
	bz = at
ax:
	if bz != 0 {
		goto ay
	}
az:
	dO = m.G1
	if dO == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dY = m.G1
	if dY == 1 {
		t = N
		u = h
		v = B
		w = g
		x = l
		y = n
		z = 2
		goto a
	}
	bB = bA
	goto B
am:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 16
	du = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(O)))
	dw = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(O)+12))
	D = dv
	bl = dy
	bm = dw
	bn = dx
	goto an
aB:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = 0
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(P))) = D
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aq
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 16
	bA = 0
	goto g
ao:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	bo = dF
	goto ap
aq:
	aq = bl
	ar = bm
	as = bn
	bx = C
	goto at
ar:
	dL = *(*int32)(unsafe.Add(a, uint32(bv+48)))
	ap = dL
	goto as
au:
	by = dG
	goto av
aw:
	bz = by
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn11346(m, D, ar, as)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		goto aB
	}
	goto az
aA:
	bA = aq
	goto g
C:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d0 + 1
	r = *(*int32)(unsafe.Add(a, uint32(c)+52))
	au = 10
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = au
	d1 = base.B2i32(r == au)
	if r == au {
		aa = r
		H = h
		ab = d1
		goto c
	}
	d2 = m.G0
	bC = *(*int32)(unsafe.Add(a, _consts[8]))
	if bC != 0 {
		av = bC
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(d2-16)+12)) = bD
	bE = 0
	bF = *(*int32)(unsafe.Add(a, uint32(bD+28)))
	if bF == bE {
		av = bE
		goto h
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(bF+12)))
	av = d3
h:
	bG = *(*int32)(unsafe.Add(a, uint32(av+312)))
	bH = base.B2i32(bG == 2)
	if bG == 2 {
		aa = r
		H = h
		ab = bH
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	aw = r
	ax = bH
	goto D
E:
	Q = 0
	d5 = m.G1
	if d5 == 2 {
		goto aC
	}
	F = 16995063
	s = c
	bI = Q
	bJ = Q
	ay = Q
aD:
	ef = m.G1
	if ef == 2 {
		goto aE
	}
	R = Q
aF:
	em = m.G1
	if em == 0 {
		goto aG
	}
	az = bI
	i = bJ
aH:
	eq = m.G1
	if eq == 0 {
		goto aI
	}
	S = az
aJ:
	er = m.G1
	bL = 0
	if base.B2i32(er == bL)|base.B2i32(R == bL) != 0 {
		goto aK
	}
	T = S
aL:
	eu = m.G1
	if eu == 0 {
		goto aM
	}
	U = ay
aN:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(R == 1) != 0 {
		goto aO
	}
	aA = s
aP:
	ez = m.G1
	if ez == 0 {
		goto aQ
	}
	aB = F
	aC = aA
	aD = T
aR:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(R == 2) != 0 {
		goto aS
	}
i:
	eF = m.G1
	if eF == 0 {
		goto aT
	}
j:
	eP = m.G1
	if eP == 1 {
		t = aw
		u = h
		v = ax
		w = g
		x = l
		y = n
		z = 3
		goto a
	}
	goto F
aC:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 20
	d9 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(E)))
	eb = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(E)+16))
	ee = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = ea
	s = ee
	bI = eb
	bJ = ec
	ay = ed
	goto aD
d:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = aI
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aE
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aH
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 20
	goto j
aE:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	R = el
	goto aF
aG:
	en = m.G0
	bK = en - 16
	m.G0 = bK
	m.StepsLeft = b - 1
	eo = Fn10879(m)
	a = m.M
	b = m.StepsLeft
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	az = base.B2i32(ep == 2)
	i = bK
	goto aH
aI:
	if az != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = s
	S = i + 8
	goto aJ
aK:
	m.StepsLeft = b - 1
	es = Fn11001(m, S)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		aE = F
		aF = s
		aG = S
		aH = ay
		aI = 0
		goto d
	}
	T = es
	goto aL
aM:
	ev = *(*int32)(unsafe.Add(a, uint32(i)+8))
	U = ev
	goto aN
aO:
	m.StepsLeft = b - 1
	ex = Fn4967(m, 0, T, U, F, s)
	a = m.M
	b = m.StepsLeft
	bM = 1
	ey = m.G1
	if ey == bM {
		aE = F
		aF = s
		aG = T
		aH = U
		aI = bM
		goto d
	}
	aA = ex
	goto aP
aQ:
	eA = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aA
	eB = *(*int32)(unsafe.Add(a, _consts[13]))
	aB = eA
	aC = eB
	aD = i + 12
	goto aR
aS:
	bN = 1
	m.StepsLeft = b - 1
	eD = Fn10856(m, aB, aC, bN, aD)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == bN {
		aE = aB
		aF = aC
		aG = aD
		aH = U
		aI = 2
		goto d
	}
	goto i
aT:
	m.G0 = i + 16
	goto j
G:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eR = *(*int32)(unsafe.Add(a, uint32(bO+76)))
	V = bO
	W = eR
	goto H
I:
	bP = 0
	eT = m.G1
	if eT == 2 {
		goto aU
	}
	X = V
	Y = W
	bQ = bP
aV:
	e1 = m.G1
	if e1 == 2 {
		goto aW
	}
	bR = bP
aX:
	e8 = m.G1
	if e8 == 0 {
		goto aY
	}
	aK = bQ
aZ:
	fa = m.G1
	bS = 0
	if base.B2i32(fa == bS)|base.B2i32(bR == bS) != 0 {
		goto a0
	}
a1:
	fc = m.G1
	if fc == 0 {
		goto a2
	}
k:
	fm = m.G1
	if fm == 1 {
		t = V
		u = h
		v = W
		w = g
		x = l
		y = n
		z = 4
		goto a
	}
	goto J
aU:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 12
	eX = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = *(*int32)(unsafe.Add(a, uint32(aJ)))
	eZ = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	X = eY
	Y = eZ
	bQ = e0
	goto aV
a3:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = bT
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = X
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = aK
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 12
	goto k
aW:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	bR = e7
	goto aX
aY:
	e9 = m.G0
	Z = e9 - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = Y
	aK = Z
	goto aZ
a0:
	bT = 0
	m.StepsLeft = b - 1
	Fn5126(m, X, Y, 2, bT)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		goto a3
	}
	goto a1
a2:
	m.G0 = aK + 16
	goto k
K:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fo = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bV = 8
	fp = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(fo+bV))) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fr = *(*int32)(unsafe.Add(a, uint32(fq+bV)))
	fs = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(fr+4))) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bW = ft + 76
	fu = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(bW))) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aM = bU
	aN = base.B2i32(fv <= bU)
	bX = bW
	goto L
M:
	if aN != 0 {
		ci = H
		cj = g
		goto X
	}
	bY = aM<<2 + 4
	aO = A + 12
	aP = A + 20
	goto N
P:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if fy&32 != 0 {
		goto a4
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aP)))
	b1 = fz
a5:
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+I)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b2
	ac = b2
	aR = c + 60
	goto Q
a4:
	b1 = aO
	goto a5
R:
	fB = m.G1
	if fB == 2 {
		goto a6
	}
	ae = ac
	aS = 3569
	aT = 1
	aU = aR
a7:
	fK = m.G1
	fL = m.G1
	if fL == 2 {
		goto a8
	}
	b3 = 0
a9:
	if base.B2i32(fK == 0)|base.B2i32(b3 == 0) != 0 {
		goto ba
	}
	b5 = ae
bb:
	fU = m.G1
	if fU == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	f4 = m.G1
	if f4 == 1 {
		t = aQ
		u = I
		v = aO
		w = ac
		x = aP
		y = aR
		z = 5
		goto a
	}
	b7 = b6
	goto S
a6:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 16
	fF = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = *(*int32)(unsafe.Add(a, uint32(ad)))
	fH = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = fG
	aS = fH
	aT = fI
	aU = fJ
	goto a7
bd:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = b4
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aU
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 16
	b6 = 0
	goto l
a8:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 4
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	b3 = fR
	goto a9
ba:
	b4 = 0
	m.StepsLeft = b - 1
	fS = Fn10752(m, ae, aS, aT, aU, 10, b4)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		goto bd
	}
	b5 = fS
	goto bb
bc:
	b6 = b5
	goto l
T:
	ag = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ag
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b8 = 8
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(f6+b8))) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8+b8)))
	b9 = 4
	ga = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(f9+b9))) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ca = gb + 76
	gc = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(ca))) = gc
	cb = I + b9
	cc = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cd = base.B2i32(ag < cc)
	if ag < cc {
		aQ = ag
		I = cb
		bZ = cd
		b0 = ca
		goto O
	}
	ce = cb
	cf = cd
	goto U
V:
	ge = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cg = gf
	ch = ge
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(ci+12))) = cj
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gh = m.G0
	aV = gh - 16
	m.G0 = aV
	if ah == 0 {
		goto e
	}
	gi = *(*int32)(unsafe.Add(a, _consts[9]))
	if gi != 0 {
		goto be
	}
	m.StepsLeft = b - 1
	Fn12592(m, ah)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = aV + 16
	m.G0 = c - -64
	goto Z
be:
	ck = *(*int32)(unsafe.Add(a, _consts[8]))
	if ck == 0 {
		goto bf
	}
	J = ck
bg:
	if J == 0 {
		ai = J
		goto b
	}
	gk = *(*int32)(unsafe.Add(a, _consts[14]))
	if gk != 0 {
		ai = J
		goto b
	}
	gl = *(*int32)(unsafe.Add(a, uint32(J+328)))
	m.StepsLeft = b - 1
	Fn5620(m, gl, ah)
	a = m.M
	b = m.StepsLeft
	goto e
b:
	m.StepsLeft = b - 1
	gm = Fn5502(m, ai)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5620(m, gm, ah)
	a = m.M
	b = m.StepsLeft
	goto e
bf:
	m.StepsLeft = b - 1
	aW = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = aW
	aX = 0
	if aW == aX {
		ai = aX
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aW+28)))
	if cl == 0 {
		ai = aX
		goto b
	}
	gj = *(*int32)(unsafe.Add(a, uint32(cl+12)))
	J = gj
	goto bg
}
func Fn5787(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, kf, kg, kh, ki, kj, e, kk, kl, km, kn, ko, kp, kq, kr, ks int32
	var kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI int32
	var kJ, kK, kL, g, gU, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, x, y, z, as, A, B, C, D, E, F, G, H, kM int32
	var kN, kO, kP, kQ, kR, kS, I, kT, kU, br, kV, gV, kW, gW, kX, ey int32
	var kY, ez, kZ, k0, cg, k1, gX, gY, k2, eA, k3, gZ, g0, k4, g1, g2 int32
	var bs, bt, g3, g4, eB, eC, eD, eE, eF, eG, eH, eI, g5, eJ, az, g6 int32
	var k5, eK, g7, ch, eL, ax, k6, g8, g9, eM, eN, eO, eP, eQ, ha, eR int32
	var eS, J, eT, k7, k8, hb, bu, ci, k9, hc, la, cj, ck, cl, hd, he int32
	var cm, hf, hg, bv, eU, bw, lb, hh, lc, ld, hi, eV, cn, le, hj, bx int32
	var ay, hk, lf, co, lg, lh, hl, eW, li, lj, eX, lk, hm, eY, hn, ho int32
	var hp, eZ, e0, ll, hq, cp, hr, hs, ht, hu, e1, e2, e3, e4, e5, e6 int32
	var e7, e8, e9, lm, cq, hv, hw, hx, fa, cr, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, ln, lo, lp, cB, hy, hz, hA, hB, by, hC, bz, bA, bB int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, lq, lr, ls, lt, aA, K, lu int32
	var lv, lw, lx, ly, bL, lz, aB, fb, lA, hD, lB, hE, hF, hG, hH, hI int32
	var hJ, hK, hL, cC, hM, fc, fd, fe, ff, fg, fh, fi, hN, fj, fk, fl int32
	var fm, fn, fo, fp, cD, fq, hO, fr, cE, cF, fs, ft, fu, fv, fw, fx int32
	var lC, lD, fy, hP, cG, fz, fA, lE, hQ, cH, hR, cI, cJ, cK, cL, cM int32
	var cN, cO, j, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int32
	var c2, fB, c3, c4, c5, c6, lF, hS, lG, bM, lH, lI, fC, hT, hU, lJ int32
	var hV, hW, hX, hY, hZ, h0, h1, h2, h3, bN, h4, h5, h6, fD, fE, h7 int32
	var fF, bO, h8, bP, fG, fH, fI, h9, fJ, fK, ia, c7, ib, fL, ic, id int32
	var fM, c8, fN, fO, fP, fQ, lK, fR, lL, ie, lM, ig, ih, c9, fS, fT int32
	var fU, lN, ii, ij, h, bQ, fV, aC, bR, aD, aE, aF, aG, aH, lO, da int32
	var lP, lQ, db, ik, bS, dc, lR, il, lS, lT, lU, lV, k, L, lW, dd int32
	var l, N, w, aI, O, lX, lY, aJ, im, in, de, lZ, io, ip, l1, iq int32
	var l2, bT, ir, is, df, fW, it, iu, fX, l3, iv, iw, fY, ix, iy, l4 int32
	var aK, iz, iA, iB, fZ, l5, aL, iC, bU, iD, l6, f0, iE, l7, bV, iF int32
	var dg, l8, iG, iH, dh, l9, iI, iJ, ma, iK, mb, iL, mc, md, iM, me int32
	var mf, iN, mg, iO, mh, iP, mi, f1, mj, f2, iQ, iR, f3, f4, mk, ml int32
	var iS, mm, iT, bW, bX, bY, bZ, b0, mn, iU, mo, aM, aN, at, au, av int32
	var n, mp, mq, mr, di, f5, iV, ms, mt, mu, aO, mv, iW, dj, f6, dk int32
	var f7, mw, iX, iY, iZ, i0, i1, i2, i3, i4, i5, o, p, q, r, s int32
	var t, u, v, mx, i6, i7, i8, f8, i9, ja, jb, jc, f9, ga, gb, gc int32
	var gd, ge, gf, gg, gh, gi, my, jd, dl, je, jf, jg, jh, dm, gj, dn int32
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD int32
	var aP, dE, dF, dG, dH, dI, dJ, dK, dL, dM, mz, dN, ji, jj, jk, b1 int32
	var jl, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var gk, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, mA, ee, jm, gl int32
	var gm, mB, mC, c, b2, b3, b4, b5, b6, b7, b8, b9, aQ, ca, aR, aS int32
	var cb, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var mD, mE, mF, gn, mG, jn, jo, jp, gp, mH, a8, jq, jr, js, ef, jt int32
	var ju, jv, jw, jx, mI, jy, jz, jA, mJ, mK, mL, mM, mN, gq, mO, jB int32
	var jC, cc, mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY, jD, jE, gr, mZ int32
	var m0, m1, m2, m3, jF, m4, gs, eg, m5, aw, a9, ba, gt, eh, bb, m6 int32
	var m7, gu, m8, jG, ei, jH, m9, na, jI, gv, bc, gw, nb, ej, nc, jJ int32
	var jK, gx, jL, jM, gy, jN, gz, jO, gA, jP, jQ, jR, jS, nd, ne, ek int32
	var el, nf, jT, em, en, eo, ep, eq, er, es, ng, nh, gB, ni, jU, jV int32
	var jW, nj, nk, gC, nl, jX, cd, gD, gE, gF, gG, gH, gI, gJ, gK, gL int32
	var gM, nm, nn, no, np, nq, jY, jZ, nr, et, ns, nt, nu, nv, nw, eu int32
	var nx, ny, nz, nA, ce, j0, j1, j2, nB, nC, nD, nE, nF, nG, nH, j3 int32
	var nI, nJ, cf, gN, nK, nL, j4, nM, i, gO, gP, nN, ev, gQ, nO, j5 int32
	var nP, nQ, gR, gS, nR, j6, j7, nS, nT, nU, nV, nW, nX, nY, nZ, n0 int32
	var ew, n1, n2, n3, n4, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, n5, n6, n7, n8, n9, oa, f, ob, oc, od int32
	var oe, of, og, oh, oi, j8 int64
	var oj, ok, ex, j9, ol, ka, kb, gT, kc, kd, ke, om float64
	d = 0
	kf = m.G1
	if kf == 2 {
		goto r
	}
	g = l0
	gU = d
	bd = d
	be = d
	bf = d
	bg = d
	bh = d
	bi = d
	bj = d
	bk = d
	bl = d
	bm = d
	bn = d
	bo = d
	bp = d
	bq = d
	x = d
	y = d
	z = d
	as = d
	A = d
	B = d
	C = d
	D = d
	E = d
	F = d
	G = d
	H = d
s:
	kM = m.G1
	if kM == 2 {
		goto t
	}
	I = d
u:
	kT = m.G1
	if kT == 0 {
		goto v
	}
	br = gU
w:
	kV = m.G1
	if br != 0 {
		goto x
	}
	gV = 1
y:
	if gV != 0 {
		goto z
	}
	hB = br
	by = bd
	hC = be
	bz = bf
	bA = bg
	bB = bh
	bC = bi
	bD = bj
	bE = bk
	bF = bl
	bG = bm
	bH = bn
	bI = bo
	bJ = bp
	bK = bq
A:
	lq = m.G1
	if lq == 0 {
		goto B
	}
	aA = hB
	K = hC
C:
	lu = m.G1
	if lu == 0 {
		goto D
	}
	hE = aA
	hF = K
	hG = x
	hH = y
	hI = as
	hJ = A
	hK = B
	hL = C
E:
	cC = g
	hM = hE
	fc = by
	fd = hF
	fe = bz
	ff = bA
	fg = bB
	fh = bC
	fi = bD
	hN = bE
	fj = bF
	fk = bG
	fl = bH
	fm = bI
	fn = I
	fo = bJ
	fp = bK
	cD = hG
	fq = hH
	hO = z
	fr = hI
	cE = hJ
	cF = hK
	fs = hL
	ft = D
	fu = E
	fv = F
	fw = G
	fx = H
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lC = m.G1
	if lC == 0 {
		goto G
	}
	cG = hM
	fz = hN
	fA = hO
H:
	lE = m.G1
	if cG != 0 {
		goto I
	}
	hQ = 1
J:
	if hQ != 0 {
		goto K
	}
	b1 = cC
	jl = cG
	dO = fc
	dP = fd
	dQ = fe
	dR = ff
	dS = fg
	dT = fh
	dU = fi
	dV = fz
	dW = fj
	dX = fk
	dY = fl
	dZ = fm
	d0 = fn
	d1 = fo
	d2 = fp
	gk = cD
	d3 = fq
	d4 = fA
	d5 = fr
	d6 = cE
	d7 = cF
	d8 = fs
	d9 = ft
	ea = fu
	eb = fv
	ec = fw
	ed = fx
L:
	mA = m.G1
	if mA == 0 {
		goto M
	}
	gl = jl
	gm = gk
N:
	mB = m.G1
	if base.B2i32(mB == 0)|base.B2i32(d0 == 5) != 0 {
		goto O
	}
P:
	c = b1
	b2 = gl
	b3 = dO
	b4 = dP
	b5 = dQ
	b6 = dR
	b7 = dS
	b8 = dT
	b9 = dU
	aQ = dV
	ca = dW
	aR = dX
	aS = dY
	cb = dZ
	aT = d0
	aU = d1
	aV = d2
	aW = gm
	aX = d3
	aY = d4
	aZ = d5
	a0 = d6
	a1 = d7
	a2 = d8
	a3 = d9
	a4 = ea
	a5 = eb
	a6 = ec
	a7 = ed
f:
	mD = m.G1
	if base.B2i32(mD == 0)|base.B2i32(aT == 6) != 0 {
		goto Q
	}
R:
	mF = m.G1
	if mF == 0 {
		goto S
	}
	cd = c
	gD = b2
	gE = b3
	gF = b4
	gG = b5
	gH = b6
	gI = b7
	gJ = b8
	gK = b9
	gL = ca
	gM = cb
T:
	nm = m.G1
	if base.B2i32(nm == 0)|base.B2i32(aT == 7) != 0 {
		goto U
	}
V:
	no = m.G1
	np = m.G1
	if np != 0 {
		goto W
	}
	nq = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	jY = base.B2i32(nq&2 == 0)
X:
	if jY != 0 {
		goto Y
	}
	jZ = 1
Z:
	if jZ != 0 {
		goto aa
	}
ab:
	m.StepsLeft = b
	return
r:
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki - 112
	kj = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(kj)))
	kk = *(*int32)(unsafe.Add(a, uint32(e)))
	kl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	km = *(*int32)(unsafe.Add(a, uint32(e)+12))
	kn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ko = *(*int32)(unsafe.Add(a, uint32(e)+20))
	kp = *(*int32)(unsafe.Add(a, uint32(e)+24))
	kq = *(*int32)(unsafe.Add(a, uint32(e)+28))
	kr = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ks = *(*int32)(unsafe.Add(a, uint32(e)+36))
	kt = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ku = *(*int32)(unsafe.Add(a, uint32(e)+44))
	kv = *(*int32)(unsafe.Add(a, uint32(e)+48))
	kw = *(*int32)(unsafe.Add(a, uint32(e)+52))
	kx = *(*int32)(unsafe.Add(a, uint32(e)+56))
	ky = *(*int32)(unsafe.Add(a, uint32(e)+60))
	kz = *(*int32)(unsafe.Add(a, uint32(e)+64))
	kA = *(*int32)(unsafe.Add(a, uint32(e)+68))
	kB = *(*int32)(unsafe.Add(a, uint32(e)+72))
	kC = *(*int32)(unsafe.Add(a, uint32(e)+76))
	kD = *(*int32)(unsafe.Add(a, uint32(e)+80))
	kE = *(*int32)(unsafe.Add(a, uint32(e)+84))
	kF = *(*int32)(unsafe.Add(a, uint32(e)+88))
	kG = *(*int32)(unsafe.Add(a, uint32(e)+92))
	kH = *(*int32)(unsafe.Add(a, uint32(e)+96))
	kI = *(*int32)(unsafe.Add(a, uint32(e)+100))
	kJ = *(*int32)(unsafe.Add(a, uint32(e)+104))
	kK = *(*int32)(unsafe.Add(a, uint32(e)+108))
	kL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = kk
	gU = kL
	bd = kl
	be = km
	bf = kn
	bg = ko
	bh = kp
	bi = kr
	bj = kq
	bk = ks
	bl = kt
	bm = ku
	bn = kv
	bo = kw
	bp = kx
	bq = ky
	x = kz
	y = kA
	z = kB
	as = kC
	A = kD
	B = kE
	C = kF
	D = kG
	E = kH
	F = kI
	G = kJ
	H = kK
	goto s
a:
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = ar
	n7 = m.G2
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = n9 + 4
	oa = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = am
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = an
	*(*int32)(unsafe.Add(a, uint32(f)+100)) = ao
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = ap
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = aq
	ob = m.G2
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(ob))) = od + 112
	m.StepsLeft = b
	return
t:
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP - 4
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	I = kS
	goto u
v:
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(g+1400))))
	br = base.B2i32(kU != 1)
	goto w
x:
	gV = kV
	goto y
z:
	kW = m.G1
	gW = 0
	if base.B2i32(kW == gW)|base.B2i32(I == gW) != 0 {
		goto ac
	}
ad:
	ey = br
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(I == 1) != 0 {
		goto af
	}
	cg = ey
ag:
	k1 = m.G1
	if k1 == 0 {
		goto ah
	}
	gY = cg
ai:
	k2 = m.G1
	if k2 == 0 {
		goto aj
	}
	g1 = gY
	g2 = be
	bs = bf
	bt = bo
	g3 = bp
ak:
	g4 = g1
	eB = bd
	eC = g2
	eD = bg
	eE = bh
	eF = bi
	eG = bj
	eH = bk
	eI = bl
	g5 = bm
	eJ = bn
	az = g3
	g6 = bq
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k5 = m.G1
	if k5 == 0 {
		goto am
	}
	ch = g4
	eL = g5
	ax = g6
an:
	k6 = m.G1
	if ch != 0 {
		goto ao
	}
	g8 = 1
ap:
	if g8 != 0 {
		goto aq
	}
	fa = ch
	cr = eB
	cs = eC
	ct = eD
	cu = eE
	cv = eF
	cw = eG
	cx = eH
	cy = eI
	cz = eL
	cA = eJ
ar:
	ln = m.G1
	if base.B2i32(ln == 0)|base.B2i32(I == 3) != 0 {
		goto as
	}
at:
	lp = m.G1
	if lp == 0 {
		goto au
	}
	hz = fa
	hA = az
av:
	hB = hz
	by = cr
	hC = cs
	bz = bs
	bA = ct
	bB = cu
	bC = cv
	bD = cw
	bE = cx
	bF = cy
	bG = cz
	bH = cA
	bI = bt
	bJ = hA
	bK = ax
	goto A
ac:
	m.StepsLeft = b - 1
	Fn5795(m, g)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		P = g
		Q = br
		R = bd
		S = be
		T = bf
		U = bg
		V = bh
		W = bi
		X = bj
		Y = bk
		Z = bl
		aa = bm
		ab = bn
		ac = bo
		ad = bp
		ae = bq
		af = x
		ag = y
		ah = z
		ai = as
		aj = A
		ak = B
		al = C
		am = D
		an = E
		ao = F
		ap = G
		aq = H
		ar = 0
		goto a
	}
	goto ad
af:
	ez = 1
	m.StepsLeft = b - 1
	kZ = Fn5784(m, g, ez, 2147483647)
	a = m.M
	b = m.StepsLeft
	k0 = m.G1
	if k0 == ez {
		P = g
		Q = ey
		R = bd
		S = be
		T = bf
		U = bg
		V = bh
		W = bi
		X = bj
		Y = bk
		Z = bl
		aa = bm
		ab = bn
		ac = bo
		ad = bp
		ae = bq
		af = x
		ag = y
		ah = z
		ai = as
		aj = A
		ak = B
		al = C
		am = D
		an = E
		ao = F
		ap = G
		aq = H
		ar = ez
		goto a
	}
	cg = kZ
	goto ag
ah:
	gX = base.B2i32(cg == 0)
	if cg == 0 {
		ey = gX
		goto ae
	}
	gY = gX
	goto ai
aj:
	eA = g + 1400
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	gZ = 0
	g0 = base.B2i32(k3 == gZ)
	if g0 == gZ {
		goto aw
	}
ax:
	g1 = g0
	g2 = eA
	bs = g + 776
	bt = g + 780
	g3 = 0
	goto ak
aw:
	k4 = 0
	*(*uint8)(unsafe.Add(a, uint32(eA))) = uint8(k4)
	goto ax
am:
	eK = az*88 + g + 80
	g7 = *(*int32)(unsafe.Add(a, uint32(eK)))
	ch = base.B2i32(g7 == eK)
	eL = g7
	ax = eK
	goto an
ao:
	g8 = k6
	goto ap
aq:
	g9 = ch
	eM = eB
	eN = eC
	eO = eD
	eP = eE
	eQ = eF
	ha = eG
	eR = eH
	eS = eI
	J = eL
	eT = eJ
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k7 = m.G1
	if k7 == 0 {
		goto az
	}
	bu = g9
	ci = ha
aA:
	k9 = m.G1
	if k9 == 0 {
		goto aB
	}
	cj = eO
	ck = eP
	cl = eQ
	hd = ci
	he = eS
	cm = eT
aC:
	hf = eM
	hg = eN
	bv = hd
	eU = eR
	bw = he
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lb = m.G1
	if lb == 0 {
		goto aE
	}
	eV = hf
	cn = hg
aF:
	le = m.G1
	if le == 0 {
		goto aG
	}
	hj = cn
aH:
	bx = eV
	ay = hj
	hk = eU
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lf = m.G1
	if lf != 0 {
		goto aJ
	}
	co = base.B2i32(bx&1 == 0)
aK:
	lg = m.G1
	if lg == 0 {
		goto aL
	}
	eW = co
aM:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(I == 2) != 0 {
		goto aN
	}
aO:
	eX = eW
aP:
	lk = m.G1
	if lk == 0 {
		goto aQ
	}
	hn = bx
	ho = ay
aR:
	hp = hn
	eZ = ho
	e0 = eX
aS:
	ll = m.G1
	if ll == 0 {
		goto aT
	}
	hs = hp
	ht = bv
	hu = bw
aU:
	e1 = hs
	e2 = eZ
	e3 = cj
	e4 = ck
	e5 = cl
	e6 = ht
	e7 = e0
	e8 = hu
	e9 = cm
aV:
	lm = m.G1
	if lm == 0 {
		goto aW
	}
	hw = bu
	hx = J
aX:
	fa = hw
	cr = e1
	cs = e2
	ct = e3
	cu = e4
	cv = e5
	cw = e6
	cx = e7
	cy = e8
	cz = hx
	cA = e9
	goto ar
az:
	k8 = int32(*(*uint16)(unsafe.Add(a, uint32(J-34))))
	hb = int32(uint32(k8+31) >> 5)
	bu = hb
	ci = base.B2i32(hb == 0)
	goto aA
aB:
	if ci != 0 {
		e1 = eM
		e2 = eN
		e3 = eO
		e4 = eP
		e5 = eQ
		e6 = ci
		e7 = eR
		e8 = eS
		e9 = eT
		goto aV
	}
	hc = int32(*(*int16)(unsafe.Add(a, uint32(J-36))))
	la = *(*int32)(unsafe.Add(a, uint32(J-48)))
	cj = J + 8
	ck = hc
	cl = J + 264
	hd = la
	he = 0
	cm = hc << 5
	goto aC
aE:
	hh = bw << 2
	lc = *(*int32)(unsafe.Add(a, uint32(hh+cj)))
	ld = *(*int32)(unsafe.Add(a, uint32(hh+cl)))
	hi = lc & ld
	eV = hi
	cn = base.B2i32(hi == 0)
	goto aF
aG:
	if cn != 0 {
		hp = eV
		eZ = cn
		e0 = eU
		goto aS
	}
	hj = bv
	goto aH
aJ:
	co = hk
	goto aK
aL:
	if co != 0 {
		eX = co
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = ay
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	hl = int32(uint32(lh)>>5) & 1
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(hl)
	eW = hl
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn5697(m, ay)
	a = m.M
	b = m.StepsLeft
	lj = m.G1
	if lj == 1 {
		P = g
		Q = bu
		R = bx
		S = ay
		T = bs
		U = cj
		V = ck
		W = cl
		X = bv
		Y = eW
		Z = bw
		aa = J
		ab = cm
		ac = bt
		ad = az
		ae = ax
		af = x
		ag = y
		ah = z
		ai = as
		aj = A
		ak = B
		al = C
		am = D
		an = E
		ao = F
		ap = G
		aq = H
		ar = 2
		goto a
	}
	goto aO
aQ:
	hm = ay + ck
	eY = int32(uint32(bx) >> 1)
	if eY != 0 {
		bx = eY
		ay = hm
		hk = eX
		goto aI
	}
	hn = eY
	ho = hm
	goto aR
aT:
	hq = bv + cm
	cp = bw + 1
	hr = base.B2i32(cp != bu)
	if cp != bu {
		hf = hr
		hg = eZ
		bv = hq
		eU = e0
		bw = cp
		goto aD
	}
	hs = hr
	ht = hq
	hu = cp
	goto aU
aW:
	cq = *(*int32)(unsafe.Add(a, uint32(J)))
	hv = base.B2i32(ax != cq)
	if ax != cq {
		g9 = hv
		eM = e1
		eN = e2
		eO = e3
		eP = e4
		eQ = e5
		ha = e6
		eR = e7
		eS = e8
		J = cq
		eT = e9
		goto ay
	}
	hw = hv
	hx = cq
	goto aX
as:
	m.StepsLeft = b - 1
	Fn5786(m, g)
	a = m.M
	b = m.StepsLeft
	lo = m.G1
	if lo == 1 {
		P = g
		Q = fa
		R = cr
		S = cs
		T = bs
		U = ct
		V = cu
		W = cv
		X = cw
		Y = cx
		Z = cy
		aa = cz
		ab = cA
		ac = bt
		ad = az
		ae = ax
		af = x
		ag = y
		ah = z
		ai = as
		aj = A
		ak = B
		al = C
		am = D
		an = E
		ao = F
		ap = G
		aq = H
		ar = 3
		goto a
	}
	goto at
au:
	cB = az + 1
	hy = base.B2i32(cB != 5)
	if cB != 5 {
		g4 = hy
		eB = cr
		eC = cs
		eD = ct
		eE = cu
		eF = cv
		eG = cw
		eH = cx
		eI = cy
		g5 = cz
		eJ = cA
		az = cB
		g6 = ax
		goto al
	}
	hz = hy
	hA = cB
	goto av
B:
	lr = 0
	*(*uint8)(unsafe.Add(a, uint32(g+520))) = uint8(lr)
	ls = *(*int32)(unsafe.Add(a, _consts[9]))
	lt = *(*int32)(unsafe.Add(a, _consts[8]))
	aA = lt
	K = ls
	goto C
D:
	if aA == 0 {
		goto aY
	}
aZ:
	lw = *(*int32)(unsafe.Add(a, uint32(K+584)))
	if lw != 0 {
		aB = K
		goto d
	}
	lx = *(*int32)(unsafe.Add(a, _consts[16]))
	if lx != 0 {
		aB = K
		goto d
	}
	ly = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if ly&1 != 0 {
		aB = K
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(K+32)))
	if bL == 0 {
		c = g
		b2 = aA
		b3 = by
		b4 = bL
		b5 = bz
		b6 = bA
		b7 = bB
		b8 = bC
		b9 = bD
		aQ = bE
		ca = bF
		aR = bG
		aS = bH
		cb = bI
		aT = I
		aU = bJ
		aV = bK
		aW = x
		aX = y
		aY = z
		aZ = as
		a0 = A
		a1 = B
		a2 = C
		a3 = D
		a4 = E
		a5 = F
		a6 = G
		a7 = H
		goto f
	}
	lz = *(*int32)(unsafe.Add(a, uint32(bL+332)))
	if lz == 0 {
		c = g
		b2 = aA
		b3 = by
		b4 = bL
		b5 = bz
		b6 = bA
		b7 = bB
		b8 = bC
		b9 = bD
		aQ = bE
		ca = bF
		aR = bG
		aS = bH
		cb = bI
		aT = I
		aU = bJ
		aV = bK
		aW = x
		aX = y
		aY = z
		aZ = as
		a0 = A
		a1 = B
		a2 = C
		a3 = D
		a4 = E
		a5 = F
		a6 = G
		a7 = H
		goto f
	}
	aB = bL
d:
	fb = g + 16
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(fb))))
	if lA&128 != 0 {
		c = g
		b2 = aA
		b3 = by
		b4 = aB
		b5 = bz
		b6 = bA
		b7 = bB
		b8 = bC
		b9 = bD
		aQ = bE
		ca = bF
		aR = bG
		aS = bH
		cb = bI
		aT = I
		aU = bJ
		aV = bK
		aW = x
		aX = y
		aY = z
		aZ = fb
		a0 = A
		a1 = B
		a2 = C
		a3 = D
		a4 = E
		a5 = F
		a6 = G
		a7 = H
		goto f
	}
	hD = g + 520
	lB = 1
	*(*uint8)(unsafe.Add(a, uint32(hD))) = uint8(lB)
	hE = hD
	hF = aB
	hG = 0
	hH = g + 12
	hI = fb
	hJ = g + 776
	hK = g + 780
	hL = g + 17
	goto E
aY:
	lv = *(*int32)(unsafe.Add(a, uint32(K+24)))
	if lv != 1 {
		aB = K
		goto d
	}
	goto aZ
G:
	lD = 0
	*(*uint8)(unsafe.Add(a, uint32(cE))) = uint8(lD)
	*(*int32)(unsafe.Add(a, uint32(cF))) = 10
	fy = cD*88 + cC + 80
	hP = *(*int32)(unsafe.Add(a, uint32(fy)))
	cG = base.B2i32(hP == fy)
	fz = hP
	fA = fy
	goto H
I:
	hQ = lE
	goto J
K:
	cH = cC
	hR = cG
	cI = fc
	cJ = fd
	cK = fe
	cL = ff
	cM = fg
	cN = fh
	cO = fi
	j = fz
	cP = fj
	cQ = fk
	cR = fl
	cS = fm
	cT = fn
	cU = fo
	cV = fp
	cW = cD
	cX = fq
	cY = fA
	cZ = fr
	c0 = cE
	c1 = cF
	c2 = fs
	fB = ft
	c3 = fu
	c4 = fv
	c5 = fw
	c6 = fx
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lF = m.G1
	if lF == 0 {
		goto a1
	}
	bM = hR
a2:
	lH = m.G1
	if lH == 0 {
		goto a3
	}
	hV = bM
	hW = cO
	hX = cP
	hY = cS
	hZ = fB
	h0 = c3
	h1 = c4
	h2 = c5
	h3 = c6
a4:
	bN = cH
	h4 = hV
	h5 = cI
	h6 = cJ
	fD = cK
	fE = cL
	h7 = cM
	fF = cN
	bO = hW
	h8 = j
	bP = hX
	fG = cQ
	fH = cR
	fI = hY
	h9 = cT
	fJ = cU
	fK = cV
	ia = cW
	c7 = cX
	ib = cY
	fL = cZ
	ic = c0
	id = c1
	fM = c2
	c8 = hZ
	fN = h0
	fO = h1
	fP = h2
	fQ = h3
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lK = m.G1
	if lK == 0 {
		goto a6
	}
	c9 = h4
	fS = h5
	fT = h6
	fU = h7
a7:
	lN = m.G1
	if lN == 0 {
		goto a8
	}
	ii = fS
a9:
	ij = c9
	h = ii
	bQ = fT
	fV = fD
	aC = fE
	bR = fU
	aD = fF
	aE = fG
	aF = fH
	aG = fJ
	aH = fK
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lO = m.G1
	if lO != 0 {
		goto bb
	}
	da = base.B2i32(bQ&1 == 0)
bc:
	lP = m.G1
	if lP == 0 {
		goto bd
	}
	bS = da
	dc = fV
be:
	lR = m.G1
	if bS != 0 {
		goto bf
	}
	il = 1
bg:
	if il != 0 {
		goto bh
	}
bi:
	lV = m.G1
	if lV == 0 {
		goto bj
	}
	iY = bS
	iZ = dc
	i0 = aC
	i1 = aD
	i2 = aE
	i3 = aF
	i4 = aG
	i5 = aH
bk:
	o = iY
	p = iZ
	q = i0
	r = i1
	s = i2
	t = i3
	u = i4
	v = i5
b:
	mx = m.G1
	if mx == 0 {
		goto bl
	}
	i9 = h
	ja = bQ
	jb = bR
bm:
	jc = o
	f9 = i9
	ga = ja
	gb = p
	gc = q
	gd = jb
	ge = r
	gf = s
	gg = t
	gh = u
	gi = v
bn:
	my = m.G1
	if my == 0 {
		goto bo
	}
	jf = jc
	jg = bO
	jh = bP
bp:
	dm = bN
	gj = jf
	dn = f9
	do = ga
	dp = gb
	dq = gc
	dr = gd
	ds = ge
	dt = jg
	du = h8
	dv = jh
	dw = gf
	dx = gg
	dy = fI
	dz = h9
	dA = gh
	dB = gi
	dC = ia
	dD = c7
	aP = ib
	dE = fL
	dF = ic
	dG = id
	dH = fM
	dI = c8
	dJ = fN
	dK = fO
	dL = fP
	dM = fQ
h:
	mz = m.G1
	if mz == 0 {
		goto bq
	}
	jj = gj
	jk = du
br:
	b1 = dm
	jl = jj
	dO = dn
	dP = do
	dQ = dp
	dR = dq
	dS = dr
	dT = ds
	dU = dt
	dV = jk
	dW = dv
	dX = dw
	dY = dx
	dZ = dy
	d0 = dz
	d1 = dA
	d2 = dB
	gk = dC
	d3 = dD
	d4 = aP
	d5 = dE
	d6 = dF
	d7 = dG
	d8 = dH
	d9 = dI
	ea = dJ
	eb = dK
	ec = dL
	ed = dM
	goto L
a1:
	hS = 24
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(j-hS))))
	bM = base.B2i32(lG&hS == 0)
	goto a2
a3:
	if bM != 0 {
		dm = cH
		gj = bM
		dn = cI
		do = cJ
		dp = cK
		dq = cL
		dr = cM
		ds = cN
		dt = cO
		du = j
		dv = cP
		dw = cQ
		dx = cR
		dy = cS
		dz = cT
		dA = cU
		dB = cV
		dC = cW
		dD = cX
		aP = cY
		dE = cZ
		dF = c0
		dG = c1
		dH = c2
		dI = fB
		dJ = c3
		dK = c4
		dL = c5
		dM = c6
		goto h
	}
	lI = int32(*(*uint16)(unsafe.Add(a, uint32(j-34))))
	fC = int32(uint32(lI+31) >> 5)
	if fC == 0 {
		dm = cH
		gj = bM
		dn = cI
		do = cJ
		dp = cK
		dq = cL
		dr = cM
		ds = cN
		dt = cO
		du = j
		dv = cP
		dw = cQ
		dx = cR
		dy = cS
		dz = cT
		dA = cU
		dB = cV
		dC = cW
		dD = cX
		aP = cY
		dE = cZ
		dF = c0
		dG = c1
		dH = c2
		dI = fC
		dJ = c3
		dK = c4
		dL = c5
		dM = c6
		goto h
	}
	hT = int32(*(*int16)(unsafe.Add(a, uint32(j-36))))
	hU = j - 48
	lJ = *(*int32)(unsafe.Add(a, uint32(hU)))
	hV = hU
	hW = lJ
	hX = 0
	hY = hT
	hZ = fC
	h0 = j + 264
	h1 = j + 1288
	h2 = j + 1544
	h3 = hT << 5
	goto a4
a6:
	fR = bP << 2
	lL = *(*int32)(unsafe.Add(a, uint32(fO+fR)))
	ie = *(*int32)(unsafe.Add(a, uint32(fR+fP)))
	lM = *(*int32)(unsafe.Add(a, uint32(fR+fN)))
	ig = lM ^ -1
	ih = (lL | ie) & ig
	c9 = base.B2i32(ih == 0)
	fS = ig
	fT = ih
	fU = ie
	goto a7
a8:
	if c9 != 0 {
		jc = c9
		f9 = fS
		ga = fT
		gb = fD
		gc = fE
		gd = fU
		ge = fF
		gf = fG
		gg = fH
		gh = fJ
		gi = fK
		goto bn
	}
	ii = bO
	goto a9
bb:
	da = ij
	goto bc
bd:
	if da != 0 {
		o = da
		p = fV
		q = aC
		r = aD
		s = aE
		t = aF
		u = aG
		v = aH
		goto b
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(h)))
	db = lQ & 31
	if uint32(db) <= 30 {
		goto bs
	}
bt:
	bS = base.B2i32(bR&1 == 0)
	dc = db
	goto be
bs:
	ik = int32(1) << (uint(db) % 32) & 1610612737
	if ik != 0 {
		o = ik
		p = db
		q = aC
		r = aD
		s = aE
		t = aF
		u = aG
		v = aH
		goto b
	}
	goto bt
bf:
	il = lR
	goto bg
bh:
	lS = m.G1
	if base.B2i32(lS == 0)|base.B2i32(h9 == 4) != 0 {
		goto bu
	}
bv:
	lU = m.G1
	if lU == 0 {
		o = bS
		p = dc
		q = aC
		r = aD
		s = aE
		t = aF
		u = aG
		v = aH
		goto b
	}
	goto bi
bu:
	m.StepsLeft = b - 1
	Fn5586(m, bN, h)
	a = m.M
	b = m.StepsLeft
	lT = m.G1
	if lT == 1 {
		P = bN
		Q = bS
		R = h
		S = bQ
		T = dc
		U = aC
		V = bR
		W = aD
		X = bO
		Y = h8
		Z = bP
		aa = aE
		ab = aF
		ac = fI
		ad = aG
		ae = aH
		af = ia
		ag = c7
		ah = ib
		ai = fL
		aj = ic
		ak = id
		al = fM
		am = c8
		an = fN
		ao = fO
		ap = fP
		aq = fQ
		ar = 4
		goto a
	}
	goto bv
bj:
	k = h & -65536
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	oe = *(*int64)(unsafe.Add(a, uint32(L+8)))
	lW = *(*int32)(unsafe.Add(a, uint32(L+4)))
	dd = base.I32_wrap_i64(int64(uint64(oe*base.I64_extend_i32_u(h-lW)) >> 48))
	l = int32(1) << (uint(dd) % 32)
	N = int32(uint32(dd) >> 5)
	w = L + N<<2
	aI = w + 316
	O = *(*int32)(unsafe.Add(a, uint32(aI)))
	if l&O != 0 {
		o = dd
		p = L
		q = l
		r = w
		s = O
		t = aI
		u = k
		v = N
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = int32(int64(l) | int64(O))
	lX = *(*int32)(unsafe.Add(a, uint32(w+60)))
	if lX&l == 0 {
		goto bw
	}
	mh = *(*int32)(unsafe.Add(a, uint32(L+36)))
	iP = mh + 800
	mi = *(*int32)(unsafe.Add(a, uint32(iP)))
	f1 = mi + 1
	*(*int32)(unsafe.Add(a, uint32(iP))) = f1
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	if mj != 0 {
		bW = f1
		bX = w
		bY = O
		bZ = aI
		b0 = N
		goto c
	}
	aM = f1
	aN = w
	at = O
	au = aI
	av = N
i:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(fL))))
	mp = base.B2i32(n&256 == 0)
	if n&256 == 0 {
		o = mp
		p = n
		q = aM
		r = aN
		s = at
		t = au
		u = k
		v = av
		goto b
	}
	mq = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if mq != 0 {
		goto bx
	}
	mt = base.B2i32(n&64 == 0)
	if n&64 == 0 {
		o = mt
		p = n
		q = aM
		r = aN
		s = at
		t = au
		u = k
		v = av
		goto b
	}
	mu = *(*int32)(unsafe.Add(a, uint32(k)))
	aO = mu
by:
	oi = *(*int64)(unsafe.Add(a, uint32(aO+8)))
	mv = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	iW = base.I32_wrap_i64(int64(uint64(oi*base.I64_extend_i32_u(h-mv)) >> 48))
	dj = int32(1) << (uint(iW) % 32)
	f6 = aO + int32(uint32(iW)>>3)&8188 + 1852
	dk = *(*int32)(unsafe.Add(a, uint32(f6)))
	if dj&dk != 0 {
		o = f6
		p = aO
		q = dj
		r = dk
		s = at
		t = au
		u = k
		v = av
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f6))) = int32(int64(dj) | int64(dk))
	f7 = aO + 24
	mw = int32(*(*uint16)(unsafe.Add(a, uint32(f7))))
	iX = mw + 1
	*(*uint16)(unsafe.Add(a, uint32(f7))) = uint16(iX)
	iY = iX
	iZ = f7
	i0 = dj
	i1 = dk
	i2 = at
	i3 = au
	i4 = k
	i5 = av
	goto bk
c:
	mn = *(*int32)(unsafe.Add(a, uint32(L+36)))
	iU = mn + 504
	mo = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = mo + 1
	aM = bW
	aN = bX
	at = bY
	au = bZ
	av = b0
	goto i
j:
	f4 = f3<<2 + f2 + 572
	mk = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = mk | iQ
	ml = *(*int32)(unsafe.Add(a, uint32(f2+36)))
	iS = ml + 804
	mm = *(*int32)(unsafe.Add(a, uint32(iS)))
	iT = mm + 1
	*(*int32)(unsafe.Add(a, uint32(iS))) = iT
	bW = iT
	bX = f4
	bY = io
	bZ = iR
	b0 = f3
	goto c
bz:
	*(*int32)(unsafe.Add(a, uint32(h))) = iq | 32
	f2 = L
	iQ = l
	iR = de
	f3 = N
	goto j
bw:
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	if lY == 0 {
		aM = l
		aN = w
		at = O
		au = aI
		av = N
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if aJ&32 == 0 {
		goto bA
	}
	md = int32(*(*uint8)(unsafe.Add(a, uint32(fM))))
	if md&8 != 0 {
		bW = l
		bX = w
		bY = O
		bZ = aJ
		b0 = N
		goto c
	}
	iM = w + 572
	me = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = int32(int64(me) | int64(l))
	mf = *(*int32)(unsafe.Add(a, uint32(L+36)))
	iN = mf + 804
	mg = *(*int32)(unsafe.Add(a, uint32(iN)))
	iO = mg + 1
	*(*int32)(unsafe.Add(a, uint32(iN))) = iO
	bW = iO
	bX = w
	bY = O
	bZ = aJ
	b0 = N
	goto c
bA:
	if base.B2i32(aJ&30 != 2)&base.B2i32(aJ&31 != 28) == 0 {
		goto bB
	}
	iw = h & -65536
	fY = *(*int32)(unsafe.Add(a, uint32(iw)))
	ix = fY + 2108
	og = *(*int64)(unsafe.Add(a, uint32(fY+8)))
	iy = 4
	l4 = *(*int32)(unsafe.Add(a, uint32(fY+iy)))
	aK = base.I32_wrap_i64(int64(uint64(og*base.I64_extend_i32_u(h-l4)) >> 48))
	iz = 2
	iA = int32(uint32(aK) >> (uint(iz) % 32))
	iB = ix + iA&16376
	fZ = ix + (iA|iy)&16380
	l5 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	aL = 1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	bU = int32(uint32(l5)>>(uint(aK)%32))<<(uint(aL)%32)&iz | int32(uint32(iC)>>(uint(aK)%32))&aL + aL
	iD = base.I32_rotl(int32(-2), aK)
	*(*int32)(unsafe.Add(a, uint32(iB))) = int32(int64(bU&aL<<(uint(aK)%32)) | int64(iC&iD))
	l6 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = int32(int64(l6&iD) | int64(int32(uint32(bU)>>(uint(aL)%32))&aL<<(uint(aK)%32)))
	f0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if f0&256 != 0 {
		goto bC
	}
	if bU == 3 {
		goto bD
	}
	iH = f0 & -289
bE:
	*(*int32)(unsafe.Add(a, uint32(h))) = iH
k:
	if bU == 3 {
		goto bF
	}
bG:
	bW = l
	bX = w
	bY = O
	bZ = aJ
	b0 = N
	goto c
bB:
	im = L + 2108
	in = int32(uint32(dd) >> 2)
	de = im + in&16376
	lZ = *(*int32)(unsafe.Add(a, uint32(de)))
	io = int32(int64(lZ) | int64(l))
	*(*int32)(unsafe.Add(a, uint32(de))) = io
	ip = im + (in|4)&16380
	l1 = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = int32(int64(l1) | int64(l))
	iq = *(*int32)(unsafe.Add(a, uint32(h)))
	if iq&256 == 0 {
		goto bz
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(h)))
	bT = l2
	ir = de
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	is = bT | 32
	if bT != is {
		goto bI
	}
	iu = ir
bJ:
	fX = *(*int32)(unsafe.Add(a, uint32(k)))
	of = *(*int64)(unsafe.Add(a, uint32(fX+8)))
	l3 = *(*int32)(unsafe.Add(a, uint32(fX+4)))
	iv = base.I32_wrap_i64(int64(uint64(of*base.I64_extend_i32_u(h-l3)) >> 48))
	f2 = fX
	iQ = int32(1) << (uint(iv) % 32)
	iR = iu
	f3 = int32(uint32(iv) >> 5)
	goto j
bI:
	df = *(*int32)(unsafe.Add(a, uint32(h)))
	fW = base.B2i32(df == bT)
	if df == bT {
		goto bK
	}
	it = df
bL:
	*(*int32)(unsafe.Add(a, uint32(h))) = it
	if fW == 0 {
		bT = df
		ir = fW
		goto bH
	}
	iu = fW
	goto bJ
bK:
	it = is
	goto bL
bC:
	if bU == 3 {
		goto bM
	}
	iE = 0
bN:
	l7 = *(*int32)(unsafe.Add(a, uint32(h)))
	bV = l7
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iF = bV&-33 | iE
	if iF == bV {
		goto k
	}
	dg = *(*int32)(unsafe.Add(a, uint32(h)))
	l8 = base.B2i32(bV == dg)
	if bV == dg {
		goto bP
	}
	iG = dg
bQ:
	*(*int32)(unsafe.Add(a, uint32(h))) = iG
	if l8 == 0 {
		bV = dg
		goto bO
	}
	goto k
bM:
	iE = 32
	goto bN
bP:
	iG = iF
	goto bQ
bD:
	iH = f0 | 32
	goto bE
bF:
	dh = *(*int32)(unsafe.Add(a, uint32(iw)))
	oh = *(*int64)(unsafe.Add(a, uint32(dh+8)))
	l9 = *(*int32)(unsafe.Add(a, uint32(dh+4)))
	iI = base.I32_wrap_i64(int64(uint64(oh*base.I64_extend_i32_u(h-l9)) >> 48))
	iJ = dh + int32(uint32(iI)>>3)&8188 + 572
	ma = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iK = 1
	*(*int32)(unsafe.Add(a, uint32(iJ))) = int32(int64(ma) | int64(iK<<(uint(iI)%32)))
	mb = *(*int32)(unsafe.Add(a, uint32(dh+36)))
	iL = mb + 804
	mc = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = mc + iK
	goto bG
bx:
	mr = base.B2i32(n&64 == 0)
	if n&64 == 0 {
		o = mr
		p = n
		q = aM
		r = aN
		s = at
		t = au
		u = k
		v = av
		goto b
	}
	di = 0
	f5 = *(*int32)(unsafe.Add(a, uint32(k)))
	iV = *(*int32)(unsafe.Add(a, uint32(f5+36)))
	ms = base.B2i32(base.B2i32(n&128 == di)&base.B2i32(iV != bN) == di)
	if base.B2i32(n&128 == di)&base.B2i32(iV != bN) == di {
		aO = f5
		goto by
	}
	o = ms
	p = f5
	q = aM
	r = aN
	s = at
	t = au
	u = k
	v = av
	goto b
bl:
	i6 = 1
	i7 = int32(uint32(bR) >> (uint(i6) % 32))
	i8 = h + fI
	f8 = int32(uint32(bQ) >> (uint(i6) % 32))
	if f8 != 0 {
		ij = o
		h = i8
		bQ = f8
		fV = p
		aC = q
		bR = i7
		aD = r
		aE = s
		aF = t
		aG = u
		aH = v
		goto ba
	}
	i9 = i8
	ja = f8
	jb = i7
	goto bm
bo:
	jd = bO + fQ
	dl = bP + 1
	je = base.B2i32(c8 != dl)
	if c8 != dl {
		h4 = je
		h5 = f9
		h6 = ga
		fD = gb
		fE = gc
		h7 = gd
		fF = ge
		bO = jd
		bP = dl
		fG = gf
		fH = gg
		fJ = gh
		fK = gi
		goto a5
	}
	jf = je
	jg = jd
	jh = dl
	goto bp
bq:
	dN = *(*int32)(unsafe.Add(a, uint32(du)))
	ji = base.B2i32(aP != dN)
	if aP != dN {
		cH = dm
		hR = ji
		cI = dn
		cJ = do
		cK = dp
		cL = dq
		cM = dr
		cN = ds
		cO = dt
		j = dN
		cP = dv
		cQ = dw
		cR = dx
		cS = dy
		cT = dz
		cU = dA
		cV = dB
		cW = dC
		cX = dD
		cY = aP
		cZ = dE
		c0 = dF
		c1 = dG
		c2 = dH
		fB = dI
		c3 = dJ
		c4 = dK
		c5 = dL
		c6 = dM
		goto a0
	}
	jj = ji
	jk = dN
	goto br
M:
	ee = gk + 1
	jm = base.B2i32(ee != 5)
	if ee != 5 {
		cC = b1
		hM = jm
		fc = dO
		fd = dP
		fe = dQ
		ff = dR
		fg = dS
		fh = dT
		fi = dU
		hN = dV
		fj = dW
		fk = dX
		fl = dY
		fm = dZ
		fn = d0
		fo = d1
		fp = d2
		cD = ee
		fq = d3
		hO = d4
		fr = d5
		cE = d6
		cF = d7
		fs = d8
		ft = d9
		fu = ea
		fv = eb
		fw = ec
		fx = ed
		goto F
	}
	gl = jm
	gm = ee
	goto N
O:
	m.StepsLeft = b - 1
	Fn5786(m, b1)
	a = m.M
	b = m.StepsLeft
	mC = m.G1
	if mC == 1 {
		P = b1
		Q = gl
		R = dO
		S = dP
		T = dQ
		U = dR
		V = dS
		W = dT
		X = dU
		Y = dV
		Z = dW
		aa = dX
		ab = dY
		ac = dZ
		ad = d1
		ae = d2
		af = gm
		ag = d3
		ah = d4
		ai = d5
		aj = d6
		ak = d7
		al = d8
		am = d9
		an = ea
		ao = eb
		ap = ec
		aq = ed
		ar = 5
		goto a
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5797(m, c)
	a = m.M
	b = m.StepsLeft
	mE = m.G1
	if mE == 1 {
		P = c
		Q = b2
		R = b3
		S = b4
		T = b5
		U = b6
		V = b7
		W = b8
		X = b9
		Y = aQ
		Z = ca
		aa = aR
		ab = aS
		ac = cb
		ad = aU
		ae = aV
		af = aW
		ag = aX
		ah = aY
		ai = aZ
		aj = a0
		ak = a1
		al = a2
		am = a3
		an = a4
		ao = a5
		ap = a6
		aq = a7
		ar = 6
		goto a
	}
	goto R
S:
	gn = *(*int32)(unsafe.Add(a, _consts[19]))
	if c == gn {
		goto bR
	}
	gp = 1
bS:
	mH = int32(*(*uint16)(unsafe.Add(a, uint32(c+16))))
	a8 = *(*int32)(unsafe.Add(a, uint32(c+504)))
	jq = *(*int32)(unsafe.Add(a, uint32(c+460)))
	jr = *(*int32)(unsafe.Add(a, uint32(c+372)))
	js = *(*int32)(unsafe.Add(a, uint32(c+284)))
	ef = *(*int32)(unsafe.Add(a, uint32(c+196)))
	jt = *(*int32)(unsafe.Add(a, uint32(c+108)))
	ju = *(*int32)(unsafe.Add(a, _consts[20]))
	oj = *(*float64)(unsafe.Add(a, _consts[21]))
	jv = 0
	jw = *(*int32)(unsafe.Add(a, _consts[19]))
	if jw == c {
		goto bT
	}
	jA = 1
bU:
	mJ = *(*int32)(unsafe.Add(a, uint32(c+460)))
	mK = *(*int32)(unsafe.Add(a, uint32(c+372)))
	mL = *(*int32)(unsafe.Add(a, uint32(c+284)))
	mM = *(*int32)(unsafe.Add(a, uint32(c+196)))
	mN = *(*int32)(unsafe.Add(a, uint32(c+108)))
	gq = mJ + (mK + (mL + (mM + mN)))
	mO = *(*int32)(unsafe.Add(a, uint32(c+504)))
	jB = gq - mO
	if c == jw {
		goto bV
	}
	jC = 20082476
bW:
	cc = *(*int32)(unsafe.Add(a, uint32(jC)))
	mP = int32(*(*int16)(unsafe.Add(a, uint32(c+376))))
	mQ = base.I32_div_u_s(cc, mP)
	mR = int32(*(*int16)(unsafe.Add(a, uint32(c+112))))
	mS = base.I32_div_u_s(cc, mR)
	mT = int32(*(*int16)(unsafe.Add(a, uint32(c+24))))
	mU = base.I32_div_u_s(cc, mT)
	mV = int32(*(*int16)(unsafe.Add(a, uint32(c+200))))
	mW = base.I32_div_u_s(cc, mV)
	mX = int32(*(*int16)(unsafe.Add(a, uint32(c+288))))
	mY = base.I32_div_u_s(cc, mX)
	jD = (mQ + (mS + mU + mW + mY)) * jA
	ok = *(*float64)(unsafe.Add(a, _consts[22]))
	jE = base.I32_trunc_sat_f64_u(base.F64_mul(ok, base.F64_convert_i32_u(gq)))
	if uint32(jE) < uint32(jD) {
		goto bX
	}
	gr = jE
bY:
	if uint32(jB) <= uint32(gr) {
		gs = jv
		goto l
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(c+456)))
	m0 = *(*int32)(unsafe.Add(a, uint32(c+368)))
	m1 = *(*int32)(unsafe.Add(a, uint32(c+280)))
	m2 = *(*int32)(unsafe.Add(a, uint32(c+192)))
	m3 = *(*int32)(unsafe.Add(a, uint32(c+104)))
	jF = mZ + (m0 + (m1 + (m2 + m3)))
	if jF == 0 {
		gs = jv
		goto l
	}
	m4 = base.I32_div_u_s(jF*(jB-gr), gq)
	gs = m4
l:
	*(*int32)(unsafe.Add(a, uint32(c+544))) = gs
	eg = mH & 2048
	m5 = *(*int32)(unsafe.Add(a, uint32(c+548)))
	if m5 != 0 {
		gy = jt
		jN = jq
		gz = jr
		jO = gp
		gA = js
		goto m
	}
	aw = jq + (jr + (js + (jt + ef)))
	a9 = aw - a8
	ex = base.F64_convert_i32_u(aw)
	ba = base.I32_trunc_sat_f64_u(base.F64_mul(oj, ex))
	gt = ju * gp
	eh = base.B2i32(uint32(ba) < uint32(gt))
	if uint32(ba) < uint32(gt) {
		goto bZ
	}
	bb = ba
b0:
	if uint32(bb) <= uint32(a9) {
		gy = eh
		jN = aw
		gz = ba
		jO = bb
		gA = a9
		goto m
	}
	if eg == 0 {
		goto n
	}
	if uint32(int32(uint32(bb*7)>>3)) <= uint32(a9) {
		em = eh
		en = aw
		eo = ba
		ep = bb
		eq = ef
		er = a9
		es = a8
		goto g
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(c+712)))
	m7 = *(*int32)(unsafe.Add(a, uint32(c+788)))
	if uint32(m6-m7) < 3 {
		goto n
	}
	gu = c + 784
	m8 = *(*int32)(unsafe.Add(a, uint32(gu)))
	jG = m8 | 1
	*(*int32)(unsafe.Add(a, uint32(gu))) = jG
	em = jG
	en = gu
	eo = ba
	ep = bb
	eq = ef
	er = a9
	es = a8
g:
	ng = *(*int32)(unsafe.Add(a, uint32(c+792)))
	nh = *(*int32)(unsafe.Add(a, uint32(c+796)))
	if uint32(nh) < uint32(ng) {
		goto b1
	}
	jV = em
	jW = en
b2:
	nj = *(*int32)(unsafe.Add(a, uint32(c+804)))
	nk = *(*int32)(unsafe.Add(a, uint32(c+808)))
	if uint32(nk) < uint32(nj) {
		goto b3
	}
	jX = jW
b4:
	cd = base.B2i32(eg == 0)
	gD = jV
	gE = jX
	gF = eg
	gG = eo
	gH = ju
	gI = ep
	gJ = gn
	gK = eq
	gL = er
	gM = es
	goto T
bR:
	mG = *(*int32)(unsafe.Add(a, _consts[9]))
	jn = *(*int32)(unsafe.Add(a, uint32(mG+24)))
	jo = 8
	if uint32(jn) < uint32(jo) {
		goto b5
	}
	jp = jo
b6:
	gp = jp
	goto bS
b5:
	jp = jn
	goto b6
bT:
	jx = 8
	mI = *(*int32)(unsafe.Add(a, _consts[9]))
	jy = *(*int32)(unsafe.Add(a, uint32(mI+24)))
	if uint32(jx) <= uint32(jy) {
		goto b7
	}
	jz = jy
b8:
	jA = jz
	goto bU
b7:
	jz = jx
	goto b8
bV:
	jC = 20082472
	goto bW
bX:
	gr = jD
	goto bY
o:
	kd = *(*float64)(unsafe.Add(a, _consts[23]))
	nd = *(*int32)(unsafe.Add(a, uint32(c+804)))
	ke = base.F64_convert_i32_u(nd)
	*(*int32)(unsafe.Add(a, uint32(c+808))) = base.I32_trunc_sat_f64_u(base.F64_mul(kd, ke))
	ne = *(*int32)(unsafe.Add(a, uint32(c+792)))
	ek = base.I32_trunc_sat_f64_u(base.F64_mul(kd, base.F64_convert_i32_u(ne)))
	om = *(*float64)(unsafe.Add(a, _consts[24]))
	el = base.I32_trunc_sat_f64_u(base.F64_mul(om, ke))
	nf = base.B2i32(uint32(el) < uint32(ek))
	if uint32(el) < uint32(ek) {
		goto b9
	}
	jT = el
ca:
	*(*int32)(unsafe.Add(a, uint32(c+796))) = jT
	em = jP
	en = ek
	eo = jQ
	ep = el
	eq = nf
	er = jR
	es = jS
	goto g
m:
	if eg != 0 {
		em = gy
		en = jN
		eo = gz
		ep = jO
		eq = ef
		er = gA
		es = a8
		goto g
	}
	jP = gy
	jQ = gz
	jR = gA
	jS = a8
	goto o
bZ:
	bb = gt
	goto b0
n:
	ei = int32(*(*int16)(unsafe.Add(a, uint32(c+24))))
	j9 = *(*float64)(unsafe.Add(a, _consts[25]))
	if base.F64_eq(j9, float64(0)) != 0 {
		goto cb
	}
	if aw == 0 {
		goto cc
	}
	ka = base.F64_div(base.F64_convert_i32_u(a8), base.F64_mul(base.F64_sub(float64(1), j9), ex))
	kb = *(*float64)(unsafe.Add(a, _consts[26]))
	if base.F64_gt(ka, kb) != 0 {
		goto cd
	}
	gT = ka
ce:
	jI = base.F64_lt(gT, float64(1))
	if jI != 0 {
		goto cf
	}
	kc = gT
cg:
	gv = jI
	bc = base.I32_trunc_sat_f64_u(base.F64_mul(kc, ex))
p:
	gw = *(*int32)(unsafe.Add(a, _consts[27]))
	if gw != 0 {
		goto ch
	}
	jK = gv
	gx = bc
	jL = gw
ci:
	if aw == gx {
		goto cj
	}
	jM = gx - aw
ck:
	*(*int32)(unsafe.Add(a, uint32(c+548))) = ei * jM
	jP = jK
	jQ = ei
	jR = a9
	jS = jL
	goto o
cb:
	ol = *(*float64)(unsafe.Add(a, _consts[26]))
	gv = eh
	bc = base.I32_trunc_sat_f64_u(base.F64_mul(ol, ex))
	goto p
cc:
	if c == gn {
		goto cl
	}
	jH = 20082476
cm:
	m9 = *(*int32)(unsafe.Add(a, uint32(jH)))
	na = base.I32_div_u_s(m9, ei)
	gv = eh
	bc = na
	goto p
cl:
	jH = 20082472
	goto cm
cd:
	gT = kb
	goto ce
cf:
	kc = float64(1.1)
	goto cg
ch:
	nb = base.I32_div_u_s(gw, ei)
	ej = aw + nb
	nc = base.B2i32(uint32(bc) < uint32(ej))
	if uint32(bc) < uint32(ej) {
		goto cn
	}
	jJ = ej
co:
	jK = nc
	gx = jJ
	jL = ej
	goto ci
cn:
	jJ = bc
	goto co
cj:
	jM = 1
	goto ck
b9:
	jT = ek
	goto ca
b1:
	gB = c + 784
	ni = *(*int32)(unsafe.Add(a, uint32(gB)))
	jU = ni | 4
	*(*int32)(unsafe.Add(a, uint32(gB))) = jU
	jV = jU
	jW = gB
	goto b2
b3:
	gC = c + 784
	nl = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = nl | 2
	jX = gC
	goto b4
U:
	m.StepsLeft = b - 1
	Fn8318(m, cd)
	a = m.M
	b = m.StepsLeft
	nn = m.G1
	if nn == 1 {
		P = cd
		Q = gD
		R = gE
		S = gF
		T = gG
		U = gH
		V = gI
		W = gJ
		X = gK
		Y = aQ
		Z = gL
		aa = aR
		ab = aS
		ac = gM
		ad = aU
		ae = aV
		af = aW
		ag = aX
		ah = aY
		ai = aZ
		aj = a0
		ak = a1
		al = a2
		am = a3
		an = a4
		ao = a5
		ap = a6
		aq = a7
		ar = 7
		goto a
	}
	goto V
W:
	jY = cd
	goto X
Y:
	jZ = no
	goto Z
aa:
	nr = m.G1
	if base.B2i32(nr == 0)|base.B2i32(aT == 8) != 0 {
		goto cp
	}
cq:
	goto ab
cp:
	et = 0
	ns = m.G1
	if ns == 2 {
		goto cr
	}
	ce = 33554432
	j0 = et
	j1 = et
	j2 = et
cs:
	nB = m.G1
	if nB == 2 {
		goto ct
	}
	j3 = et
cu:
	nI = m.G1
	if nI == 0 {
		goto cv
	}
	i = j0
	gO = j1
	gP = j2
cw:
	nN = m.G1
	if nN == 0 {
		goto cx
	}
	gR = ce
	gS = gP
cy:
	nR = m.G1
	j6 = 0
	if base.B2i32(nR == j6)|base.B2i32(j3 == j6) != 0 {
		goto cz
	}
e:
	nT = m.G1
	if nT == 0 {
		goto cA
	}
q:
	n4 = m.G1
	if n4 == 1 {
		P = cd
		Q = gD
		R = gE
		S = gF
		T = gG
		U = gH
		V = gI
		W = gJ
		X = gK
		Y = aQ
		Z = gL
		aa = aR
		ab = aS
		ac = gM
		ad = aU
		ae = aV
		af = aW
		ag = aX
		ah = aY
		ai = aZ
		aj = a0
		ak = a1
		al = a2
		am = a3
		an = a4
		ao = a5
		ap = a6
		aq = a7
		ar = 8
		goto a
	}
	goto cq
cr:
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv - 16
	nw = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(nw)))
	nx = *(*int32)(unsafe.Add(a, uint32(eu)))
	ny = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	nz = *(*int32)(unsafe.Add(a, uint32(eu)+8))
	nA = *(*int32)(unsafe.Add(a, uint32(eu)+12))
	ce = nx
	j0 = ny
	j1 = nA
	j2 = nz
	goto cs
cB:
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nW))) = j7
	nX = m.G2
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = nZ + 4
	n0 = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = gR
	*(*int32)(unsafe.Add(a, uint32(ew)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(ew)+8)) = gS
	*(*int32)(unsafe.Add(a, uint32(ew)+12)) = gO
	n1 = m.G2
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(n1))) = n3 + 16
	goto q
ct:
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE - 4
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	j3 = nH
	goto cu
cv:
	nJ = m.G0
	cf = nJ - 48
	m.G0 = cf
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = gN
	nK = *(*int32)(unsafe.Add(a, _consts[8]))
	if nK == gN {
		goto cC
	}
	j4 = gN
cD:
	nM = *(*int32)(unsafe.Add(a, _consts[28]))
	i = cf
	gO = j4
	gP = base.B2i32(nM&ce == 0)
	goto cw
cC:
	m.StepsLeft = b - 1
	Fn11340(m, cf+4)
	a = m.M
	b = m.StepsLeft
	nL = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	j4 = nL
	goto cD
cx:
	if gP != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	ev = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ev
	gQ = *(*int32)(unsafe.Add(a, uint32(ev+8)))
	if gQ == 0 {
		goto e
	}
	nO = *(*int32)(unsafe.Add(a, uint32(ev+28)))
	j5 = *(*int32)(unsafe.Add(a, uint32(nO+16)))
	nP = *(*int32)(unsafe.Add(a, uint32(j5+524)))
	if nP&ce == 0 {
		goto e
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(gQ+12)))
	j8 = 0
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = j8
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = nQ
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = gQ
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ev
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ce
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = j8
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = 0
	gR = i + 4
	gS = j5 + 520
	goto cy
cz:
	j7 = 0
	m.StepsLeft = b - 1
	Fn11358(m, gR, gS, j7)
	a = m.M
	b = m.StepsLeft
	nS = m.G1
	if nS == 1 {
		goto cB
	}
	goto e
cA:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = gO
	nU = *(*int32)(unsafe.Add(a, _consts[8]))
	if nU == 0 {
		goto cE
	}
cF:
	m.G0 = i + 48
	goto q
cE:
	m.StepsLeft = b - 1
	Fn11341(m, i+4)
	a = m.M
	b = m.StepsLeft
	goto cF
}
func Fn5841(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aa, jr, js, jt, ju, jv, V, jw, jx, jy, jz, jA, jB, jC, jD, jE int32
	var jF, jG, jH, jI, jJ, jK, jL, jM, b, s, fw, br, W, fx, fy, A int32
	var ab, bF, aU, u, v, w, x, y, t, jN, jO, jP, jQ, jR, jS, jT int32
	var z, jU, jV, fz, fA, jW, ca, d, ac, jX, fB, fC, jY, dK, jZ, fD int32
	var cb, bg, j0, fE, j1, j2, bs, j3, j4, aG, j5, aV, j6, aM, j7, fF int32
	var dL, j8, fG, fH, fI, fJ, fK, j9, cc, cd, fL, fM, fN, fO, ka, dM int32
	var kb, fP, fQ, fR, fS, kc, dN, fT, kd, fU, ke, dO, dP, dQ, ce, T int32
	var U, kf, kg, cf, bG, kh, fV, ki, kj, kk, kl, km, cg, kn, ko, kp int32
	var kq, dR, dS, bH, fW, kr, ks, kt, ku, kv, kw, kx, fX, ky, kz, dT int32
	var dU, kA, fY, kB, kC, fZ, kD, kE, kF, kG, kH, kI, kJ, ch, kK, kL int32
	var kM, f0, f1, kN, dV, kO, bI, aC, kP, kQ, ci, kR, f2, kS, dW, kT int32
	var f3, cj, bt, kU, kV, kW, bu, kX, kY, aH, kZ, bv, k0, aI, k1, bJ int32
	var dX, f4, f5, f6, f7, f8, aD, ai, af, ak, k2, k3, ck, k4, f9, k5 int32
	var k6, k7, cl, cm, k8, k9, la, bw, lb, lc, bh, aN, ld, aJ, le, ga int32
	var dY, lf, aW, aO, aw, ax, lg, gb, cn, dZ, lh, gc, gd, ge, bx, li int32
	var gf, bK, by, lj, lk, ll, co, bL, lm, gg, ln, lo, lp, lq, lr, cp int32
	var ls, lt, lu, lv, d0, d1, bM, gh, lw, lx, ly, lz, lA, lB, lC, gi int32
	var lD, lE, d2, d3, lF, gj, lG, lH, gk, lI, lJ, lK, lL, lM, lN, lO int32
	var cq, lP, lQ, lR, gl, lS, d4, lT, d5, cr, lU, d6, d7, gm, gn, gp int32
	var cs, gq, lV, lW, ct, bN, lX, gr, lY, lZ, l2, l3, l4, cu, l5, l6 int32
	var l7, l8, d8, d9, bO, gs, l9, ma, mb, mc, md, me, mf, gt, mg, mh int32
	var ea, eb, mi, gu, mj, mk, gv, ml, mm, mn, mo, mp, mq, mr, cv, ms int32
	var mt, mu, gw, mv, ec, mw, gx, gy, gz, ad, gA, gB, mx, bP, gC, gD int32
	var my, bQ, gE, mz, mA, bR, mB, mC, mD, mE, mF, mG, ed, cw, cx, cy int32
	var bS, bi, aX, aY, ae, X, mH, mI, ee, gF, mJ, gG, gH, mK, gI, g int32
	var mL, cz, cA, mM, gJ, mN, mO, mP, mQ, mR, cB, mS, mT, mU, mV, ef int32
	var eg, bT, gK, mW, mX, mY, mZ, m0, m1, m2, gL, m3, m4, eh, ei, m5 int32
	var gM, m6, m7, gN, m8, m9, na, nb, nc, nd, ne, cC, nf, ng, nh, gO int32
	var ni, gP, nj, gQ, bU, gR, nk, gS, cD, ej, cE, ag, nl, nm, ek, gT int32
	var nn, gU, gV, no, gW, h, np, cF, cG, nq, gX, nr, ns, nt, nu, nv int32
	var cH, nw, nx, ny, nz, el, em, bV, gY, nA, nB, nC, nD, nE, nF, nG int32
	var gZ, nH, nI, en, eo, nJ, g0, nK, nL, g1, nM, nN, nO, nP, nQ, nR int32
	var nS, cI, nT, nU, nV, g2, nW, g3, nX, nY, g4, g5, bz, g6, ep, nZ int32
	var g7, ah, eq, cJ, Y, n0, n1, er, g8, n2, g9, ha, n3, hb, i, n4 int32
	var cK, bW, n5, hc, n6, n7, n8, n9, oa, cL, ob, oc, od, oe, es, et int32
	var bX, hd, of, og, oh, oi, oj, ok, ol, he, om, on, eu, ev, oo, hf int32
	var op, oq, hg, or, os, ot, ou, ov, ow, ox, cM, oy, oz, oA, hh, oB int32
	var ew, oC, bY, bZ, oD, hi, hj, ex, ey, oE, oF, oG, hk, aZ, cN, bA int32
	var oH, cO, aE, oI, oJ, oK, ez, hl, oL, hm, hn, oM, ho, j, oN, cP int32
	var cQ, oO, hp, oP, oQ, oR, oS, oT, cR, oU, oV, oW, oX, eA, eB, b0 int32
	var hq, oY, oZ, o0, o1, o2, o3, o4, hr, o5, o6, eC, eD, o7, hs, o8 int32
	var o9, ht, pa, pb, pc, pd, pe, pf, pg, cS, ph, pi, pj, hu, pk, hv int32
	var pl, hw, a0, eE, eF, pm, hx, bB, b1, bC, ay, pn, po, eG, hy, pp int32
	var hz, hA, pq, hB, k, pr, cT, cU, ps, hC, pt, pu, pv, pw, px, cV int32
	var py, pz, pA, pB, eH, eI, b2, hD, pC, pD, pE, pF, pG, pH, pI, hE int32
	var pJ, pK, eJ, eK, pL, hF, pM, pN, hG, pO, pP, pQ, pR, pS, pT, pU int32
	var cW, pV, pW, pX, hH, pY, hI, pZ, p0, hJ, hK, aK, b3, aF, p1, cX int32
	var p2, cY, bj, p3, hL, p4, eL, hM, p5, hN, hO, p6, hP, l, p7, cZ int32
	var c0, p8, hQ, p9, qa, qb, qc, qd, c1, qe, qf, qg, qh, eM, eN, b4 int32
	var hR, qi, qj, qk, ql, qm, qn, qo, hS, qp, qq, eO, eP, qr, hT, qs int32
	var qt, hU, qu, qv, qw, qx, qy, qz, qA, c2, qB, qC, qD, hV, qE, hW int32
	var qF, hX, a1, bD, bk, qG, qH, eQ, hY, qI, hZ, h0, qJ, h1, n, qK int32
	var c3, c4, qL, h2, qM, qN, qO, qP, qQ, c5, qR, qS, qT, qU, eR, eS int32
	var c6, h3, qV, qW, qX, qY, qZ, q0, q1, h4, q2, q3, eT, eU, q4, h5 int32
	var q5, q6, q7, q8, q9, ra, rb, rc, rd, c7, re, rf, rg, rh, ri, h6 int32
	var a2, aP, aQ, aR, aS, rj, rk, c8, h7, h8, rl, eV, h9, rm, ia, ib int32
	var rn, ic, o, ro, c9, eW, da, rp, id, rq, rr, rs, rt, ru, db, rv int32
	var rw, rx, ry, eX, eY, b5, ie, rz, rA, rB, rC, rD, rE, rF, ig, rG int32
	var rH, eZ, e0, rI, ih, rJ, rK, ii, rL, rM, rN, rO, rP, rQ, rR, dc int32
	var rS, rT, rU, ij, rV, ik, dd, de, df, dg, dh, di, dj, dk, dl, dm int32
	var dn, do, rW, il, a3, a4, a5, bl, a6, a7, a8, a9, ba, bb, bc, bd int32
	var rX, rY, be, rZ, im, r0, r1, e1, r2, in, r3, r4, e2, io, r5, ip int32
	var iq, r6, ir, e, bm, r7, e3, is, r8, it, iu, r9, iv, p, sa, dp int32
	var dq, e4, sb, iw, sc, sd, se, sf, sg, dr, sh, si, sj, sk, e5, e6 int32
	var b6, ix, sl, sm, sn, so, sp, sq, sr, iy, ss, st, e7, e8, su, iz int32
	var sv, sw, iA, sx, sy, sz, sA, sB, sC, sD, ds, sE, sF, sG, iB, sH int32
	var iC, sI, iD, sJ, aj, aL, az, al, aA, am, an, aB, ao, ap, aq, ar int32
	var as, at, au, sK, iE, sL, e9, sM, dt, sN, sO, sP, sQ, sR, du, sS int32
	var sT, sU, sV, aT, iF, iG, iH, sW, sX, sY, sZ, s0, s1, s2, iI, s3 int32
	var fa, b7, s4, s5, s6, s7, s8, dv, fb, bn, s9, iJ, ta, tb, fc, tc int32
	var dw, iK, fd, td, iL, bf, te, tf, tg, th, ti, tj, tk, dx, tl, tm int32
	var tn, iM, to, dy, tp, iN, bo, tq, fe, iO, tr, iP, iQ, ts, iR, q int32
	var tt, dz, dA, ff, tu, iS, tv, tw, tx, ty, tz, dB, tA, tB, tC, tD int32
	var fg, fh, b8, iT, tE, tF, tG, tH, tI, tJ, tK, iU, tL, tM, fi, fj int32
	var tN, iV, tO, tP, iW, tQ, tR, tS, tT, tU, tV, tW, dC, tX, tY, tZ int32
	var iX, t0, iY, t1, av, bp, iZ, t2, i0, i1, i2, i3, b9, fk, bE, dD int32
	var t3, i4, t4, t5, t6, t7, t8, t9, ua, fl, ub, uc, ud, ue, uf, ug int32
	var uh, ui, i5, uj, uk, i6, ul, um, un, uo, up, uq, ur, i7, us, ut int32
	var uu, uv, uw, i8, ux, fm, uy, uz, fn, fo, i9, uA, uB, uC, uD, bq int32
	var uE, fp, ja, uF, jb, jc, uG, jd, f, uH, fq, je, uI, jf, jg, uJ int32
	var jh, r, uK, fr, ji, jj, jk, uL, jl, uM, uN, uO, uP, uQ, dE, uR int32
	var uS, uT, uU, fs, ft, dF, jm, uV, uW, uX, uY, uZ, u0, u1, jn, u2 int32
	var u3, fu, fv, u4, jo, u5, u6, u7, u8, u9, va, vb, vc, vd, dG, ve int32
	var vf, vg, vh, vi, jp, vj, vk, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, vl, vm, vn, vo, vp, vq, Z, vr int32
	var vs, vt int32
	var dH, dI, dJ, vu, jq, vv int64
	_, _ = q5, u5
	aa = 0
	jr = m.G1
	if jr == 2 {
		goto aw
	}
	b = l0
	s = l1
	fw = aa
	br = aa
	W = aa
	fx = aa
	fy = aa
	A = aa
	ab = aa
	bF = aa
	aU = aa
	u = aa
	v = aa
	w = aa
	x = aa
	y = aa
	t = aa
ax:
	jN = m.G1
	if jN == 2 {
		goto ay
	}
	z = aa
az:
	jU = m.G1
	if jU == 0 {
		goto aA
	}
	ca = fw
	d = fx
	ac = fy
aB:
	jX = m.G1
	if jX == 0 {
		goto aC
	}
	cb = ca
	bg = bF
aD:
	j0 = m.G1
	fE = 0
	if base.B2i32(j0 == fE)|base.B2i32(z == fE) != 0 {
		goto aE
	}
	bs = cb
aF:
	j3 = m.G1
	if j3 == 0 {
		goto aG
	}
	dQ = bs
	ce = br
	T = bg
	U = aU
aH:
	kf = m.G1
	if kf == 0 {
		goto aI
	}
	cf = dQ
	bG = ac
aJ:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(z == 1) != 0 {
		goto aK
	}
	dV = cf
aL:
	kO = m.G1
	if kO == 0 {
		dd = dV
		de = ce
		df = W
		dg = bG
		dh = A
		di = ab
		dj = u
		dk = v
		dl = w
		dm = x
		dn = y
		do = t
		goto u
	}
	bI = dV
	aC = bG
aM:
	kP = m.G1
	if kP == 0 {
		goto aN
	}
	ci = ce
aO:
	kR = m.G1
	if kR == 0 {
		goto aP
	}
	cj = ci
	bt = ab
aQ:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(z == 2) != 0 {
		goto aR
	}
	bu = cj
aS:
	kX = m.G1
	if kX == 0 {
		goto aT
	}
	f5 = bu
	f6 = W
	f7 = A
	f8 = bt
aU:
	aD = f5
	ai = f6
	af = f7
	ak = f8
q:
	k2 = m.G1
	if k2 == 0 {
		goto aV
	}
	ck = bI
aW:
	k4 = m.G1
	if k4 == 0 {
		goto aX
	}
	cl = ck
	cm = aD
aY:
	k8 = m.G1
	if base.B2i32(k8 == 0)|base.B2i32(z == 3) != 0 {
		goto aZ
	}
	bw = cl
a0:
	lb = m.G1
	if lb == 0 {
		goto a1
	}
	aW = bw
	aO = cm
	aw = ai
	ax = ak
r:
	lg = m.G1
	if lg == 0 {
		goto a2
	}
	cn = aW
	dZ = aC
a3:
	lh = m.G1
	if cn != 0 {
		goto a4
	}
	gc = 1
a5:
	if gc != 0 {
		goto a6
	}
	gp = cn
	cs = aO
	gq = dZ
a7:
	lV = m.G1
	if lV == 0 {
		goto a8
	}
	ct = gp
	bN = gq
a9:
	lX = m.G1
	if base.B2i32(lX == 0)|base.B2i32(z == 5) != 0 {
		goto ba
	}
	ec = ct
bb:
	mw = m.G1
	if mw == 0 {
		dd = ec
		de = cs
		df = aw
		dg = bN
		dh = af
		di = ax
		dj = u
		dk = v
		dl = w
		dm = x
		dn = y
		do = t
		goto u
	}
	gx = ec
	gy = cs
	gz = aw
	ad = bN
	gA = af
	gB = ax
bc:
	mx = m.G1
	if mx == 0 {
		goto bd
	}
	ed = gx
	cw = gy
	cx = gz
	cy = gA
	bS = gB
	bi = u
	aX = v
	aY = w
	ae = x
	X = y
be:
	mH = m.G1
	if mH == 0 {
		goto bf
	}
	cz = ed
	cA = cw
bg:
	mM = m.G1
	if base.B2i32(mM == 0)|base.B2i32(z == 6) != 0 {
		goto bh
	}
	gP = cz
bi:
	nj = m.G1
	if nj != 0 {
		goto bj
	}
	gQ = 1
bk:
	bU = gQ
	gR = cA
bl:
	nk = m.G1
	if nk == 0 {
		goto bm
	}
	cD = gR
	ej = cx
	cE = cy
	ag = t
bn:
	nl = m.G1
	if nl == 0 {
		goto bo
	}
	cF = cD
	cG = ej
bp:
	nq = m.G1
	if base.B2i32(nq == 0)|base.B2i32(z == 7) != 0 {
		goto bq
	}
	g3 = cF
br:
	nX = m.G1
	if nX == 0 {
		goto bs
	}
	g4 = bU
	g5 = cG
bt:
	bz = g4
	g6 = g3
	ep = g5
bu:
	nZ = m.G1
	if nZ == 0 {
		goto bv
	}
	ah = g6
	eq = ep
	cJ = cE
	Y = bS
bw:
	n0 = m.G1
	if n0 == 0 {
		goto bx
	}
	cK = eq
	bW = cJ
by:
	n5 = m.G1
	if base.B2i32(n5 == 0)|base.B2i32(z == 8) != 0 {
		goto bz
	}
	ew = cK
bA:
	oC = m.G1
	if oC == 0 {
		goto bB
	}
	bY = ew
	bZ = bW
bC:
	oD = m.G1
	if oD == 0 {
		goto bD
	}
	ex = bz
	ey = bY
bE:
	oE = m.G1
	if base.B2i32(oE == 0)|base.B2i32(z == 9) != 0 {
		goto bF
	}
	hk = ey
bG:
	aZ = ex
	cN = hk
	bA = bZ
v:
	oH = m.G1
	if oH == 0 {
		goto bH
	}
	cO = cN
	aE = bi
bI:
	oI = m.G1
	if oI == 0 {
		goto bJ
	}
	cP = cO
	cQ = bA
bK:
	oO = m.G1
	if base.B2i32(oO == 0)|base.B2i32(z == 10) != 0 {
		goto bL
	}
	hv = cP
bM:
	pl = m.G1
	if pl != 0 {
		goto bN
	}
	hw = aZ + 1
bO:
	a0 = hw
	eE = hv
	eF = cQ
A:
	pm = m.G1
	if pm == 0 {
		goto bP
	}
	bB = eE
	b1 = eF
	bC = aX
	ay = aY
bQ:
	pn = m.G1
	if pn == 0 {
		goto bR
	}
	cT = b1
	cU = bC
bS:
	ps = m.G1
	if base.B2i32(ps == 0)|base.B2i32(z == 11) != 0 {
		goto bT
	}
	hI = cT
bU:
	pZ = m.G1
	if pZ == 0 {
		goto bV
	}
	hJ = a0
	hK = hI
bW:
	aK = hJ
	b3 = hK
	aF = cU
w:
	p1 = m.G1
	if p1 != 0 {
		goto bX
	}
	cX = base.B2i32(b3&2048 == 0)
bY:
	p2 = m.G1
	if p2 == 0 {
		goto bZ
	}
	cY = bB
	bj = cX
b0:
	p3 = m.G1
	if p3 == 0 {
		goto b1
	}
	cZ = cY
	c0 = aE
b2:
	p8 = m.G1
	if base.B2i32(p8 == 0)|base.B2i32(z == 12) != 0 {
		goto b3
	}
	hW = cZ
b4:
	qF = m.G1
	if qF != 0 {
		goto b5
	}
	hX = aK + 1
b6:
	a1 = hX
	bD = hW
	bk = c0
x:
	qG = m.G1
	if qG == 0 {
		goto b7
	}
	c3 = bD
	c4 = Y
b8:
	qL = m.G1
	if base.B2i32(qL == 0)|base.B2i32(z == 13) != 0 {
		goto b9
	}
ca:
	ri = m.G1
	if ri != 0 {
		goto cb
	}
	h6 = a1 + 1
cc:
	a2 = h6
	aP = c3
	aQ = bj
	aR = c4
	aS = bk
y:
	rj = m.G1
	if rj == 0 {
		goto cd
	}
	c9 = a2
	eW = ah
	da = ad
ce:
	rp = m.G1
	if base.B2i32(rp == 0)|base.B2i32(z == 14) != 0 {
		goto cf
	}
	ik = c9
cg:
	dd = ik
	de = eW
	df = aP
	dg = da
	dh = aQ
	di = aR
	dj = aS
	dk = aF
	dl = ay
	dm = ae
	dn = X
	do = ag
u:
	rW = m.G1
	if rW != 0 {
		goto ch
	}
	il = 1
ci:
	a3 = il
	a4 = de
	a5 = df
	bl = dg
	a6 = dh
	a7 = di
	a8 = dj
	a9 = dk
	ba = dl
	bb = dm
	bc = dn
	bd = do
t:
	rX = m.G1
	if rX == 0 {
		goto cj
	}
	dp = b
	dq = a3
	e4 = bl
ck:
	sb = m.G1
	if base.B2i32(sb == 0)|base.B2i32(z == 15) != 0 {
		goto cl
	}
	iC = dp
cm:
	sI = m.G1
	if sI == 0 {
		goto cn
	}
	aj = iC
	aL = dq
	az = a4
	al = a5
	aA = e4
	am = a6
	an = a7
	aB = T
	ao = U
	ap = a8
	aq = a9
	ar = ba
	as = bb
	at = bc
	au = bd
p:
	sK = m.G1
	if sK == 0 {
		goto co
	}
	e9 = aL
cp:
	sM = m.G1
	if base.B2i32(sM == 0)|base.B2i32(z == 16) != 0 {
		goto cq
	}
	dy = e9
cr:
	tp = m.G1
	if tp == 0 {
		goto cs
	}
	dz = aj
	dA = s
	ff = dy
ct:
	tu = m.G1
	if base.B2i32(tu == 0)|base.B2i32(z == 17) != 0 {
		goto cu
	}
	iY = dz
cv:
	t1 = m.G1
	if t1 == 0 {
		goto o
	}
	av = iY
	bp = dA
	iZ = ff
cw:
	t2 = m.G1
	if t2 == 0 {
		goto cx
	}
	b9 = iZ
	fk = az
	bE = aA
	dD = aB
cy:
	t3 = m.G1
	if base.B2i32(t3 == 0)|base.B2i32(z == 18) != 0 {
		goto cz
	}
	fm = fk
cA:
	uy = m.G1
	if uy == 0 {
		goto cB
	}
	fr = av
	ji = fm
	jj = bE
	jk = ao
cC:
	uL = m.G1
	if base.B2i32(uL == 0)|base.B2i32(z == 19) != 0 {
		goto cD
	}
cE:
	vi = m.G1
	if vi == 0 {
		goto cF
	}
o:
	vk = m.G1
	if vk == 0 {
		goto cG
	}
cH:
	m.StepsLeft = c
	return
aw:
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju - 68
	jv = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(jv)))
	jw = *(*int32)(unsafe.Add(a, uint32(V)))
	jx = *(*int32)(unsafe.Add(a, uint32(V)+8))
	jy = *(*int32)(unsafe.Add(a, uint32(V)+12))
	jz = *(*int32)(unsafe.Add(a, uint32(V)+16))
	jA = *(*int32)(unsafe.Add(a, uint32(V)+20))
	jB = *(*int32)(unsafe.Add(a, uint32(V)+24))
	jC = *(*int32)(unsafe.Add(a, uint32(V)+28))
	jD = *(*int32)(unsafe.Add(a, uint32(V)+32))
	jE = *(*int32)(unsafe.Add(a, uint32(V)+36))
	jF = *(*int32)(unsafe.Add(a, uint32(V)+40))
	jG = *(*int32)(unsafe.Add(a, uint32(V)+44))
	jH = *(*int32)(unsafe.Add(a, uint32(V)+48))
	jI = *(*int32)(unsafe.Add(a, uint32(V)+52))
	jJ = *(*int32)(unsafe.Add(a, uint32(V)+56))
	jK = *(*int32)(unsafe.Add(a, uint32(V)+60))
	jL = *(*int32)(unsafe.Add(a, uint32(V)+64))
	jM = *(*int32)(unsafe.Add(a, uint32(V)+4))
	b = jw
	s = jM
	fw = jx
	br = jy
	W = jz
	fx = jA
	fy = jB
	A = jC
	ab = jD
	bF = jE
	aU = jF
	u = jG
	v = jI
	w = jH
	x = jJ
	y = jK
	t = jL
	goto ax
n:
	vl = m.G2
	vm = *(*int32)(unsafe.Add(a, uint32(vl)))
	*(*int32)(unsafe.Add(a, uint32(vm))) = S
	vn = m.G2
	vo = m.G2
	vp = *(*int32)(unsafe.Add(a, uint32(vo)))
	*(*int32)(unsafe.Add(a, uint32(vn))) = vp + 4
	vq = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(vq)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = B
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(Z)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(Z)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(Z)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(Z)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(Z)+40)) = K
	*(*int32)(unsafe.Add(a, uint32(Z)+44)) = L
	*(*int32)(unsafe.Add(a, uint32(Z)+48)) = O
	*(*int32)(unsafe.Add(a, uint32(Z)+52)) = N
	*(*int32)(unsafe.Add(a, uint32(Z)+56)) = P
	*(*int32)(unsafe.Add(a, uint32(Z)+60)) = Q
	*(*int32)(unsafe.Add(a, uint32(Z)+64)) = R
	vr = m.G2
	vs = m.G2
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	*(*int32)(unsafe.Add(a, uint32(vr))) = vt + 68
	m.StepsLeft = c
	return
ay:
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ - 4
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	z = jT
	goto az
aA:
	jV = m.G0
	fz = jV - 224
	m.G0 = fz
	fA = *(*int32)(unsafe.Add(a, uint32(s)))
	jW = *(*int32)(unsafe.Add(a, uint32(fA+536)))
	ca = base.B2i32(uint32(b) < uint32(jW))
	d = fz
	ac = fA
	goto aB
aC:
	if ca != 0 {
		aj = b
		aL = ca
		az = br
		al = W
		aA = ac
		am = A
		an = ab
		aB = bF
		ao = aU
		ap = u
		aq = v
		ar = w
		as = x
		at = y
		au = t
		goto p
	}
	fB = b & 3
	if fB != 0 {
		aj = b
		aL = fB
		az = br
		al = W
		aA = ac
		am = A
		an = ab
		aB = bF
		ao = aU
		ap = u
		aq = v
		ar = w
		as = x
		at = y
		au = t
		goto p
	}
	fC = *(*int32)(unsafe.Add(a, uint32(ac+540)))
	jY = base.B2i32(uint32(fC) < uint32(b))
	if uint32(fC) < uint32(b) {
		aj = b
		aL = jY
		az = br
		al = W
		aA = ac
		am = A
		an = ab
		aB = bF
		ao = aU
		ap = u
		aq = v
		ar = w
		as = x
		at = y
		au = t
		goto p
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ac+524)))
	if dK != 0 {
		goto cI
	}
	fD = 0
cJ:
	cb = fD
	bg = dK + 8
	goto aD
cI:
	jZ = *(*int32)(unsafe.Add(a, uint32(dK)))
	fD = jZ
	goto cJ
aE:
	m.StepsLeft = c - 1
	j1 = Fn12548(m, b, bg, cb, 4, 2734)
	a = m.M
	c = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		B = b
		C = s
		D = cb
		E = br
		F = W
		G = ac
		H = A
		I = ab
		J = bg
		K = aU
		L = u
		N = v
		O = w
		P = x
		Q = y
		R = t
		S = 0
		goto n
	}
	bs = j1
	goto aF
aG:
	j4 = base.B2i32(bs == 0)
	if bs == 0 {
		aj = b
		aL = bs
		az = j4
		al = W
		aA = ac
		am = A
		an = ab
		aB = bg
		ao = aU
		ap = u
		aq = v
		ar = w
		as = x
		at = y
		au = t
		goto p
	}
	aG = *(*int32)(unsafe.Add(a, uint32(bs)))
	j5 = base.B2i32(aG == 0)
	if aG == 0 {
		aj = b
		aL = aG
		az = j5
		al = W
		aA = ac
		am = A
		an = ab
		aB = bg
		ao = aU
		ap = u
		aq = v
		ar = w
		as = x
		at = y
		au = t
		goto p
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(aG+18))))
	j6 = base.B2i32(aV == 0)
	if aV == 0 {
		aj = b
		aL = aG
		az = j6
		al = W
		aA = ac
		am = A
		an = ab
		aB = bg
		ao = aV
		ap = u
		aq = v
		ar = w
		as = x
		at = y
		au = t
		goto p
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	j7 = base.B2i32(uint32(b) < uint32(aM))
	if uint32(b) < uint32(aM) {
		aj = b
		aL = aG
		az = j7
		al = W
		aA = ac
		am = A
		an = ab
		aB = aM
		ao = aV
		ap = u
		aq = v
		ar = w
		as = x
		at = y
		au = t
		goto p
	}
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(aG+16))))
	dL = base.B2i32(uint32(aM+aV*fF) <= uint32(b))
	if uint32(aM+aV*fF) <= uint32(b) {
		aj = b
		aL = aG
		az = dL
		al = W
		aA = ac
		am = A
		an = ab
		aB = aM
		ao = aV
		ap = u
		aq = v
		ar = w
		as = x
		at = y
		au = t
		goto p
	}
	dH = *(*int64)(unsafe.Add(a, uint32(aG+8)))
	j8 = base.B2i32(uint64(dH) <= uint64(dH*base.I64_extend_i32_u(b-aM)&281474976710655))
	if uint64(dH) <= uint64(dH*base.I64_extend_i32_u(b-aM)&281474976710655) {
		aj = b
		aL = j8
		az = dL
		al = W
		aA = ac
		am = A
		an = ab
		aB = aM
		ao = aV
		ap = u
		aq = v
		ar = w
		as = x
		at = y
		au = t
		goto p
	}
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(ac+16))))
	fH = fG & 192
	if fH != 0 {
		dO = dL
		dP = 0
		goto B
	}
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = fI
	fJ = *(*int32)(unsafe.Add(a, _consts[8]))
	if fJ != 0 {
		dO = fJ
		dP = fI
		goto B
	}
	fK = d + 220
	j9 = m.G0
	cc = j9 - 16
	m.G0 = cc
	cd = *(*int32)(unsafe.Add(a, _consts[9]))
	fL = *(*int32)(unsafe.Add(a, _consts[8]))
	if fL != 0 {
		dM = fL
		goto C
	}
	m.StepsLeft = c - 1
	fM = Fn10996(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cc)+8)) = fM
	fN = 0
	fO = *(*int32)(unsafe.Add(a, uint32(fM+28)))
	if fO == fN {
		dM = fN
		goto C
	}
	ka = *(*int32)(unsafe.Add(a, uint32(fO+12)))
	dM = ka
C:
	kb = *(*int32)(unsafe.Add(a, uint32(cd+44)))
	if dM != kb {
		goto cK
	}
cL:
	fT = cd + 48
	kd = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = kd + 1
	*(*int32)(unsafe.Add(a, uint32(fT))) = fU
	*(*int32)(unsafe.Add(a, uint32(fK))) = fU
	m.G0 = cc + 16
	ke = *(*int32)(unsafe.Add(a, uint32(d)+220))
	dO = fK
	dP = ke
B:
	dQ = fG
	ce = dO
	T = fH
	U = dP
	goto aH
cK:
	fP = *(*int32)(unsafe.Add(a, _consts[8]))
	if fP != 0 {
		dN = fP
		goto D
	}
	m.StepsLeft = c - 1
	fQ = Fn10996(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = fQ
	fR = 0
	fS = *(*int32)(unsafe.Add(a, uint32(fQ+28)))
	if fS == fR {
		dN = fR
		goto D
	}
	kc = *(*int32)(unsafe.Add(a, uint32(fS+12)))
	dN = kc
D:
	m.StepsLeft = c - 1
	Fn9947(m, cd+40)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cd+44))) = dN
	goto cL
aI:
	if b != 0 {
		bI = dQ
		aC = ac
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b
	kg = *(*int32)(unsafe.Add(a, _consts[29]))
	cf = kg
	bG = d + 48
	goto aJ
aK:
	fV = 0
	ki = m.G1
	if ki == 2 {
		goto cM
	}
	dR = cf
	dS = 17009738
	bH = bG
	fW = fV
cN:
	kr = m.G1
	if kr == 2 {
		goto cO
	}
	fX = fV
cP:
	ky = m.G1
	if ky == 0 {
		goto cQ
	}
	dU = fW
cR:
	kA = m.G1
	fY = 0
	if base.B2i32(kA == fY)|base.B2i32(fX == fY) != 0 {
		goto cS
	}
	fZ = bH
cT:
	kD = m.G1
	if kD == 0 {
		goto cU
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	f1 = 1
	kN = m.G1
	if kN == f1 {
		B = b
		C = s
		D = cf
		E = ce
		F = W
		G = bG
		H = A
		I = ab
		J = T
		K = U
		L = u
		N = v
		O = w
		P = x
		Q = y
		R = t
		S = f1
		goto n
	}
	dV = f0
	goto aL
cM:
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl - 16
	km = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(km)))
	kn = *(*int32)(unsafe.Add(a, uint32(cg)))
	ko = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	kp = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	kq = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	dR = kn
	dS = ko
	bH = kp
	fW = kq
	goto cN
cV:
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = 0
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI + 4
	kJ = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = dR
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = dS
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = dU
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM + 16
	f0 = 0
	goto E
cO:
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku - 4
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	fX = kx
	goto cP
cQ:
	kz = m.G0
	dT = kz - 16
	m.G0 = dT
	*(*int32)(unsafe.Add(a, uint32(dT)+12)) = bH
	dU = dT
	goto cR
cS:
	m.StepsLeft = c - 1
	kB = Fn12297(m, dR, dS, bH)
	a = m.M
	c = m.StepsLeft
	kC = m.G1
	if kC == 1 {
		goto cV
	}
	fZ = kB
	goto cT
cU:
	m.G0 = dU + 16
	f0 = fZ
	goto E
aN:
	kQ = *(*int32)(unsafe.Add(a, uint32(aC+536)))
	ci = base.B2i32(uint32(b) < uint32(kQ))
	goto aO
aP:
	if ci != 0 {
		aD = ci
		ai = W
		af = A
		ak = ab
		goto q
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aC+540)))
	kS = base.B2i32(uint32(f2) < uint32(b))
	if uint32(f2) < uint32(b) {
		aD = kS
		ai = W
		af = A
		ak = ab
		goto q
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aC+524)))
	if dW != 0 {
		goto cW
	}
	f3 = 0
cX:
	cj = f3
	bt = dW + 8
	goto aQ
cW:
	kT = *(*int32)(unsafe.Add(a, uint32(dW)))
	f3 = kT
	goto cX
aR:
	m.StepsLeft = c - 1
	kV = Fn12548(m, b, bt, cj, 4, 2734)
	a = m.M
	c = m.StepsLeft
	kW = m.G1
	if kW == 1 {
		B = b
		C = s
		D = bI
		E = cj
		F = W
		G = aC
		H = A
		I = bt
		J = T
		K = U
		L = u
		N = v
		O = w
		P = x
		Q = y
		R = t
		S = 2
		goto n
	}
	bu = kV
	goto aS
aT:
	kY = base.B2i32(bu == 0)
	if bu == 0 {
		aD = bu
		ai = kY
		af = A
		ak = bt
		goto q
	}
	aH = *(*int32)(unsafe.Add(a, uint32(bu)))
	kZ = base.B2i32(aH == 0)
	if aH == 0 {
		aD = aH
		ai = kZ
		af = A
		ak = bt
		goto q
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(aH+18))))
	k0 = base.B2i32(bv == 0)
	if bv == 0 {
		aD = aH
		ai = k0
		af = A
		ak = bv
		goto q
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	k1 = base.B2i32(uint32(b) < uint32(aI))
	if uint32(b) < uint32(aI) {
		aD = aH
		ai = aI
		af = k1
		ak = bv
		goto q
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(aH+16))))
	dX = base.B2i32(uint32(bv*bJ+aI) <= uint32(b))
	if uint32(bv*bJ+aI) <= uint32(b) {
		aD = aH
		ai = aI
		af = bJ
		ak = dX
		goto q
	}
	dI = *(*int64)(unsafe.Add(a, uint32(aH+8)))
	f4 = base.B2i32(uint64(dI*base.I64_extend_i32_u(b-aI)&281474976710655) < uint64(dI))
	if uint64(dI*base.I64_extend_i32_u(b-aI)&281474976710655) < uint64(dI) {
		gx = bI
		gy = f4
		gz = aI
		ad = aC
		gA = bJ
		gB = dX
		goto bc
	}
	f5 = f4
	f6 = aI
	f7 = bJ
	f8 = dX
	goto aU
aV:
	if bI&128 != 0 {
		k3 = *(*int32)(unsafe.Add(a, _consts[30]))
		ck = base.B2i32(uint32(b) < uint32(k3))
		goto aW
	}
	a3 = 0
	a4 = aD
	a5 = ai
	bl = aC
	a6 = af
	a7 = ak
	a8 = u
	a9 = v
	ba = w
	bb = x
	bc = y
	bd = t
	goto t
aX:
	if ck != 0 {
		aW = ck
		aO = aD
		aw = ai
		ax = ak
		goto r
	}
	f9 = *(*int32)(unsafe.Add(a, _consts[31]))
	k5 = base.B2i32(uint32(f9) < uint32(b))
	if uint32(f9) < uint32(b) {
		aW = k5
		aO = aD
		aw = ai
		ax = ak
		goto r
	}
	k6 = *(*int32)(unsafe.Add(a, _consts[32]))
	k7 = *(*int32)(unsafe.Add(a, _consts[33]))
	cl = k7
	cm = k6
	goto aY
aZ:
	m.StepsLeft = c - 1
	k9 = Fn12548(m, b, cl, cm, 4, 2734)
	a = m.M
	c = m.StepsLeft
	la = m.G1
	if la == 1 {
		B = b
		C = s
		D = cl
		E = cm
		F = ai
		G = aC
		H = af
		I = ak
		J = T
		K = U
		L = u
		N = v
		O = w
		P = x
		Q = y
		R = t
		S = 3
		goto n
	}
	bw = k9
	goto a0
a1:
	lc = base.B2i32(bw == 0)
	if bw == 0 {
		aW = bw
		aO = lc
		aw = ai
		ax = ak
		goto r
	}
	bh = *(*int32)(unsafe.Add(a, uint32(bw)))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(bh+18))))
	ld = base.B2i32(aN == 0)
	if aN == 0 {
		aW = bh
		aO = ld
		aw = ai
		ax = aN
		goto r
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	le = base.B2i32(uint32(b) < uint32(aJ))
	if uint32(b) < uint32(aJ) {
		aW = bh
		aO = aJ
		aw = le
		ax = aN
		goto r
	}
	ga = int32(*(*uint16)(unsafe.Add(a, uint32(bh+16))))
	dY = base.B2i32(uint32(aN*ga+aJ) <= uint32(b))
	if uint32(aN*ga+aJ) <= uint32(b) {
		aW = bh
		aO = aJ
		aw = dY
		ax = aN
		goto r
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(bh+8)))
	lf = base.B2i32(uint64(dJ) <= uint64(dJ*base.I64_extend_i32_u(b-aJ)&281474976710655))
	if uint64(dJ) <= uint64(dJ*base.I64_extend_i32_u(b-aJ)&281474976710655) {
		aW = lf
		aO = aJ
		aw = dY
		ax = aN
		goto r
	}
	a3 = 0
	a4 = aJ
	a5 = dY
	bl = aC
	a6 = af
	a7 = aN
	a8 = u
	a9 = v
	ba = w
	bb = x
	bc = y
	bd = t
	goto t
a2:
	gb = *(*int32)(unsafe.Add(a, uint32(aC+468)))
	cn = base.B2i32(gb == 0)
	dZ = gb
	goto a3
a4:
	gc = lh
	goto a5
a6:
	gd = cn
	ge = aO
	bx = dZ
cY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	li = m.G1
	if li == 0 {
		goto cZ
	}
	bK = gd
	by = ge
c0:
	lj = m.G1
	if lj == 0 {
		goto c1
	}
	co = bK
	bL = bx
c2:
	lm = m.G1
	if base.B2i32(lm == 0)|base.B2i32(z == 4) != 0 {
		goto c3
	}
	d4 = co
c4:
	lT = m.G1
	if lT == 0 {
		dd = d4
		de = by
		df = aw
		dg = bL
		dh = af
		di = ax
		dj = u
		dk = v
		dl = w
		dm = x
		dn = y
		do = t
		goto u
	}
	d5 = d4
	cr = bL
F:
	lU = m.G1
	if lU == 0 {
		goto c5
	}
	gm = d5
	gn = cr
c6:
	gp = gm
	cs = by
	gq = gn
	goto a7
cZ:
	gf = *(*int32)(unsafe.Add(a, uint32(bx+44)))
	bK = gf
	by = base.B2i32(uint32(b) < uint32(gf))
	goto c0
c1:
	if by != 0 {
		d5 = bK
		cr = bx
		goto F
	}
	lk = base.B2i32(uint32(bK+65536) <= uint32(b))
	if uint32(bK+65536) <= uint32(b) {
		d5 = lk
		cr = bx
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bx
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = b
	ll = *(*int32)(unsafe.Add(a, _consts[29]))
	co = ll
	bL = d + 80
	goto c2
c3:
	gg = 0
	ln = m.G1
	if ln == 2 {
		goto c7
	}
	d0 = co
	d1 = 17010605
	bM = bL
	gh = gg
c8:
	lw = m.G1
	if lw == 2 {
		goto c9
	}
	gi = gg
da:
	lD = m.G1
	if lD == 0 {
		goto db
	}
	d3 = gh
dc:
	lF = m.G1
	gj = 0
	if base.B2i32(lF == gj)|base.B2i32(gi == gj) != 0 {
		goto dd
	}
	gk = bM
de:
	lI = m.G1
	if lI == 0 {
		goto df
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	lS = m.G1
	if lS == 1 {
		B = b
		C = s
		D = co
		E = by
		F = aw
		G = bL
		H = af
		I = ax
		J = T
		K = U
		L = u
		N = v
		O = w
		P = x
		Q = y
		R = t
		S = 4
		goto n
	}
	d4 = gl
	goto c4
c7:
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq - 16
	lr = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(lr)))
	ls = *(*int32)(unsafe.Add(a, uint32(cp)))
	lt = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	lu = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	lv = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	d0 = ls
	d1 = lt
	bM = lu
	gh = lv
	goto c8
dg:
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = 0
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN + 4
	lO = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = d0
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = d1
	*(*int32)(unsafe.Add(a, uint32(cq)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(cq)+12)) = d3
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR + 16
	gl = 0
	goto G
c9:
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz - 4
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	gi = lC
	goto da
db:
	lE = m.G0
	d2 = lE - 16
	m.G0 = d2
	*(*int32)(unsafe.Add(a, uint32(d2)+12)) = bM
	d3 = d2
	goto dc
dd:
	m.StepsLeft = c - 1
	lG = Fn12297(m, d0, d1, bM)
	a = m.M
	c = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		goto dg
	}
	gk = lG
	goto de
df:
	m.G0 = d3 + 16
	gl = gk
	goto G
c5:
	d6 = cr + 40
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if d7 != 0 {
		gd = d6
		ge = by
		bx = d7
		goto cY
	}
	gm = d6
	gn = d7
	goto c6
a8:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = b
	lW = *(*int32)(unsafe.Add(a, _consts[29]))
	ct = lW
	bN = d - -64
	goto a9
ba:
	gr = 0
	lY = m.G1
	if lY == 2 {
		goto dh
	}
	d8 = ct
	d9 = 17009788
	bO = bN
	gs = gr
di:
	l9 = m.G1
	if l9 == 2 {
		goto dj
	}
	gt = gr
dk:
	mg = m.G1
	if mg == 0 {
		goto dl
	}
	eb = gs
dm:
	mi = m.G1
	gu = 0
	if base.B2i32(mi == gu)|base.B2i32(gt == gu) != 0 {
		goto dn
	}
	gv = bO
do:
	ml = m.G1
	if ml == 0 {
		goto dp
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	mv = m.G1
	if mv == 1 {
		B = b
		C = s
		D = ct
		E = cs
		F = aw
		G = bN
		H = af
		I = ax
		J = T
		K = U
		L = u
		N = v
		O = w
		P = x
		Q = y
		R = t
		S = 5
		goto n
	}
	ec = gw
	goto bb
dh:
	lZ = m.G2
	l2 = m.G2
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l3 - 16
	l4 = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(l4)))
	l5 = *(*int32)(unsafe.Add(a, uint32(cu)))
	l6 = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	l7 = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	l8 = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	d8 = l5
	d9 = l6
	bO = l7
	gs = l8
	goto di
dq:
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = 0
	mo = m.G2
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = mq + 4
	mr = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = d8
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = d9
	*(*int32)(unsafe.Add(a, uint32(cv)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = eb
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu + 16
	gw = 0
	goto H
dj:
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc - 4
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	gt = mf
	goto dk
dl:
	mh = m.G0
	ea = mh - 16
	m.G0 = ea
	*(*int32)(unsafe.Add(a, uint32(ea)+12)) = bO
	eb = ea
	goto dm
dn:
	m.StepsLeft = c - 1
	mj = Fn12297(m, d8, d9, bO)
	a = m.M
	c = m.StepsLeft
	mk = m.G1
	if mk == 1 {
		goto dq
	}
	gv = mj
	goto do
dp:
	m.G0 = eb + 16
	gw = gv
	goto H
bd:
	bP = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	gC = bP + 2108
	vu = *(*int64)(unsafe.Add(a, uint32(bP+8)))
	gD = 4
	my = *(*int32)(unsafe.Add(a, uint32(bP+gD)))
	bQ = base.I32_wrap_i64(int64(uint64(vu*base.I64_extend_i32_u(b-my)) >> 48))
	gE = int32(uint32(bQ) >> 2)
	mz = *(*int32)(unsafe.Add(a, uint32(gC+gE&16376)))
	mA = *(*int32)(unsafe.Add(a, uint32((gE|gD)&16380+gC)))
	bR = bP + int32(uint32(bQ)>>3)&8188
	mB = *(*int32)(unsafe.Add(a, uint32(bR+1084)))
	mC = *(*int32)(unsafe.Add(a, uint32(bR+828)))
	mD = *(*int32)(unsafe.Add(a, uint32(bR+316)))
	mE = *(*int32)(unsafe.Add(a, uint32(bR+572)))
	mF = *(*int32)(unsafe.Add(a, uint32(bR+60)))
	mG = int32(*(*uint16)(unsafe.Add(a, uint32(bP+18))))
	ed = 0
	cw = mG
	cx = int32(uint32(mA)>>(uint(bQ)%32)) << 1
	cy = int32(uint32(mz) >> (uint(bQ) % 32))
	bS = bQ
	bi = mF
	aX = mE
	aY = mD
	ae = mB
	X = mC
	goto be
bf:
	if cw != 0 {
		bU = ed
		gR = cw
		goto bl
	}
	if b == 0 {
		goto I
	}
	if b&3 != 0 {
		goto I
	}
	mI = *(*int32)(unsafe.Add(a, uint32(b)))
	gF = mI & 31
dr:
	switch gF {
	case 0:
		gI = 16930731
		goto J
	case 1:
		goto ds
	case 2:
		goto dt
	case 3:
		goto du
	case 4:
		goto dv
	case 5:
		goto dw
	case 6:
		goto dx
	case 7:
		goto dy
	case 8:
		goto dz
	case 9:
		goto dA
	case 10:
		goto dB
	case 11:
		goto dC
	case 12:
		goto dD
	case 13:
		goto dE
	case 14:
		goto dF
	case 15:
		goto dG
	default:
	case 17:
		goto dH
	case 18:
		goto dI
	case 19:
		goto dJ
	case 20:
		goto dK
	case 21:
		goto dL
	case 22:
		goto dM
	case 26:
		goto dN
	case 28:
		goto dO
	case 29:
		goto dP
	case 30:
		goto dQ
	}
	g = 16837796
a:
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = g
	mL = *(*int32)(unsafe.Add(a, _consts[29]))
	cz = mL
	cA = d + 208
	goto bg
J:
	g = gI
	goto a
dR:
	mK = *(*int32)(unsafe.Add(a, uint32(ee<<2)+uint32(_consts[34])))
	gI = mK
	goto J
I:
	ee = base.I32_rotl(b, int32(31))
	if base.B2i32(uint32(ee) <= 5)&(int32(base.Ui32(int32(43))>>(uint(ee)%32))&1) != 0 {
		goto dR
	}
	gF = b&1 | 20
	goto dr
dD:
	if b == 0 {
		goto dS
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(b+16)))
	gG = *(*int32)(unsafe.Add(a, uint32(mJ&-2)))
	if gG != 0 {
		goto dT
	}
	gH = 16938631
dU:
	g = gH
	goto a
dP:
	g = 16931577
	goto a
dQ:
	g = 16937203
	goto a
dO:
	g = 16919156
	goto a
dN:
	g = 16923628
	goto a
dM:
	g = 16929445
	goto a
dL:
	g = 16926142
	goto a
dK:
	g = 16926368
	goto a
dJ:
	g = 16930335
	goto a
dI:
	g = 16929966
	goto a
dH:
	g = 16926732
	goto a
dG:
	g = 16927440
	goto a
dF:
	g = 16915153
	goto a
dE:
	g = 16928200
	goto a
dC:
	g = 16931285
	goto a
dB:
	g = 16926151
	goto a
dA:
	g = 16918129
	goto a
dz:
	g = 16928168
	goto a
dy:
	g = 16914863
	goto a
dx:
	g = 16923311
	goto a
dw:
	g = 16928580
	goto a
dv:
	g = 16918269
	goto a
du:
	g = 16931208
	goto a
dt:
	g = 16919100
	goto a
ds:
	g = 16918253
	goto a
dS:
	g = 16938631
	goto a
dT:
	gH = gG
	goto dU
bh:
	gJ = 0
	mN = m.G1
	if mN == 2 {
		goto dV
	}
	ef = cz
	eg = 17010031
	bT = cA
	gK = gJ
dW:
	mW = m.G1
	if mW == 2 {
		goto dX
	}
	gL = gJ
dY:
	m3 = m.G1
	if m3 == 0 {
		goto dZ
	}
	ei = gK
d0:
	m5 = m.G1
	gM = 0
	if base.B2i32(m5 == gM)|base.B2i32(gL == gM) != 0 {
		goto d1
	}
	gN = bT
d2:
	m8 = m.G1
	if m8 == 0 {
		goto d3
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	ni = m.G1
	if ni == 1 {
		B = b
		C = s
		D = cz
		E = cA
		F = cx
		G = ad
		H = cy
		I = bS
		J = T
		K = U
		L = bi
		N = aX
		O = aY
		P = ae
		Q = X
		R = t
		S = 6
		goto n
	}
	gP = gO
	goto bi
dV:
	mO = m.G2
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mQ - 16
	mR = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(mR)))
	mS = *(*int32)(unsafe.Add(a, uint32(cB)))
	mT = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	mU = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	mV = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	ef = mS
	eg = mT
	bT = mU
	gK = mV
	goto dW
d4:
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(na))) = 0
	nb = m.G2
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nb))) = nd + 4
	ne = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = ef
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = eg
	*(*int32)(unsafe.Add(a, uint32(cC)+8)) = bT
	*(*int32)(unsafe.Add(a, uint32(cC)+12)) = ei
	nf = m.G2
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = nh + 16
	gO = 0
	goto K
dX:
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ - 4
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	gL = m2
	goto dY
dZ:
	m4 = m.G0
	eh = m4 - 16
	m.G0 = eh
	*(*int32)(unsafe.Add(a, uint32(eh)+12)) = bT
	ei = eh
	goto d0
d1:
	m.StepsLeft = c - 1
	m6 = Fn12297(m, ef, eg, bT)
	a = m.M
	c = m.StepsLeft
	m7 = m.G1
	if m7 == 1 {
		goto d4
	}
	gN = m6
	goto d2
d3:
	m.G0 = ei + 16
	gO = gN
	goto K
bj:
	gQ = gP
	goto bk
bm:
	gS = *(*int32)(unsafe.Add(a, uint32(b)))
	cD = gS & 31
	ej = gS
	cE = cy & 1
	ag = cx & 2
	goto bn
bo:
	if cD != 0 {
		bz = bU
		g6 = cD
		ep = ej
		goto bu
	}
	if b == 0 {
		goto L
	}
	if b&3 != 0 {
		goto L
	}
	nm = *(*int32)(unsafe.Add(a, uint32(b)))
	gT = nm & 31
d5:
	switch gT {
	case 0:
		gW = 16930731
		goto M
	case 1:
		goto d6
	case 2:
		goto d7
	case 3:
		goto d8
	case 4:
		goto d9
	case 5:
		goto ea
	case 6:
		goto eb
	case 7:
		goto ec
	case 8:
		goto ed
	case 9:
		goto ee
	case 10:
		goto ef
	case 11:
		goto eg
	case 12:
		goto eh
	case 13:
		goto ei
	case 14:
		goto ej
	case 15:
		goto ek
	default:
	case 17:
		goto el
	case 18:
		goto em
	case 19:
		goto en
	case 20:
		goto eo
	case 21:
		goto ep
	case 22:
		goto eq
	case 26:
		goto er
	case 28:
		goto es
	case 29:
		goto et
	case 30:
		goto eu
	}
	h = 16837796
b:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = h
	np = *(*int32)(unsafe.Add(a, _consts[29]))
	cF = np
	cG = d + 192
	goto bp
M:
	h = gW
	goto b
ev:
	no = *(*int32)(unsafe.Add(a, uint32(ek<<2)+uint32(_consts[34])))
	gW = no
	goto M
L:
	ek = base.I32_rotl(b, int32(31))
	if base.B2i32(uint32(ek) <= 5)&(int32(base.Ui32(int32(43))>>(uint(ek)%32))&1) != 0 {
		goto ev
	}
	gT = b&1 | 20
	goto d5
eh:
	if b == 0 {
		goto ew
	}
	nn = *(*int32)(unsafe.Add(a, uint32(b+16)))
	gU = *(*int32)(unsafe.Add(a, uint32(nn&-2)))
	if gU != 0 {
		goto ex
	}
	gV = 16938631
ey:
	h = gV
	goto b
et:
	h = 16931577
	goto b
eu:
	h = 16937203
	goto b
es:
	h = 16919156
	goto b
er:
	h = 16923628
	goto b
eq:
	h = 16929445
	goto b
ep:
	h = 16926142
	goto b
eo:
	h = 16926368
	goto b
en:
	h = 16930335
	goto b
em:
	h = 16929966
	goto b
el:
	h = 16926732
	goto b
ek:
	h = 16927440
	goto b
ej:
	h = 16915153
	goto b
ei:
	h = 16928200
	goto b
eg:
	h = 16931285
	goto b
ef:
	h = 16926151
	goto b
ee:
	h = 16918129
	goto b
ed:
	h = 16928168
	goto b
ec:
	h = 16914863
	goto b
eb:
	h = 16923311
	goto b
ea:
	h = 16928580
	goto b
d9:
	h = 16918269
	goto b
d8:
	h = 16931208
	goto b
d7:
	h = 16919100
	goto b
d6:
	h = 16918253
	goto b
ew:
	h = 16938631
	goto b
ex:
	gV = gU
	goto ey
bq:
	gX = 0
	nr = m.G1
	if nr == 2 {
		goto ez
	}
	el = cF
	em = 17010359
	bV = cG
	gY = gX
eA:
	nA = m.G1
	if nA == 2 {
		goto eB
	}
	gZ = gX
eC:
	nH = m.G1
	if nH == 0 {
		goto eD
	}
	eo = gY
eE:
	nJ = m.G1
	g0 = 0
	if base.B2i32(nJ == g0)|base.B2i32(gZ == g0) != 0 {
		goto eF
	}
	g1 = bV
eG:
	nM = m.G1
	if nM == 0 {
		goto eH
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	nW = m.G1
	if nW == 1 {
		B = b
		C = s
		D = bU
		E = cF
		F = cG
		G = ad
		H = cE
		I = bS
		J = T
		K = U
		L = bi
		N = aX
		O = aY
		P = ae
		Q = X
		R = ag
		S = 7
		goto n
	}
	g3 = g2
	goto br
ez:
	ns = m.G2
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = nu - 16
	nv = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(nv)))
	nw = *(*int32)(unsafe.Add(a, uint32(cH)))
	nx = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	ny = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	nz = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	el = nw
	em = nx
	bV = ny
	gY = nz
	goto eA
eI:
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = 0
	nP = m.G2
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = nR + 4
	nS = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = el
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = em
	*(*int32)(unsafe.Add(a, uint32(cI)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(cI)+12)) = eo
	nT = m.G2
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = nV + 16
	g2 = 0
	goto N
eB:
	nB = m.G2
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = nD - 4
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	gZ = nG
	goto eC
eD:
	nI = m.G0
	en = nI - 16
	m.G0 = en
	*(*int32)(unsafe.Add(a, uint32(en)+12)) = bV
	eo = en
	goto eE
eF:
	m.StepsLeft = c - 1
	nK = Fn12297(m, el, em, bV)
	a = m.M
	c = m.StepsLeft
	nL = m.G1
	if nL == 1 {
		goto eI
	}
	g1 = nK
	goto eG
eH:
	m.G0 = eo + 16
	g2 = g1
	goto N
bs:
	nY = *(*int32)(unsafe.Add(a, uint32(b)))
	g4 = bU + 1
	g5 = nY
	goto bt
bv:
	g7 = ep & 31
	ah = int32(1) << (uint(bS) % 32)
	eq = g7
	cJ = base.B2i32(g7 != 29)
	Y = cE | ag
	goto bw
bx:
	if cJ != 0 {
		bY = eq
		bZ = cJ
		goto bC
	}
	if b == 0 {
		goto O
	}
	if b&3 != 0 {
		goto O
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(b)))
	g8 = n1 & 31
eJ:
	switch g8 {
	case 0:
		hb = 16930731
		goto P
	case 1:
		goto eK
	case 2:
		goto eL
	case 3:
		goto eM
	case 4:
		goto eN
	case 5:
		goto eO
	case 6:
		goto eP
	case 7:
		goto eQ
	case 8:
		goto eR
	case 9:
		goto eS
	case 10:
		goto eT
	case 11:
		goto eU
	case 12:
		goto eV
	case 13:
		goto eW
	case 14:
		goto eX
	case 15:
		goto eY
	default:
	case 17:
		goto eZ
	case 18:
		goto e0
	case 19:
		goto e1
	case 20:
		goto e2
	case 21:
		goto e3
	case 22:
		goto e4
	case 26:
		goto e5
	case 28:
		goto e6
	case 29:
		goto e7
	case 30:
		goto e8
	}
	i = 16837796
c:
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = i
	n4 = *(*int32)(unsafe.Add(a, _consts[29]))
	cK = n4
	bW = d + 176
	goto by
P:
	i = hb
	goto c
e9:
	n3 = *(*int32)(unsafe.Add(a, uint32(er<<2)+uint32(_consts[34])))
	hb = n3
	goto P
O:
	er = base.I32_rotl(b, int32(31))
	if base.B2i32(uint32(er) <= 5)&(int32(base.Ui32(int32(43))>>(uint(er)%32))&1) != 0 {
		goto e9
	}
	g8 = b&1 | 20
	goto eJ
eV:
	if b == 0 {
		goto fa
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	g9 = *(*int32)(unsafe.Add(a, uint32(n2&-2)))
	if g9 != 0 {
		goto fb
	}
	ha = 16938631
fc:
	i = ha
	goto c
e7:
	i = 16931577
	goto c
e8:
	i = 16937203
	goto c
e6:
	i = 16919156
	goto c
e5:
	i = 16923628
	goto c
e4:
	i = 16929445
	goto c
e3:
	i = 16926142
	goto c
e2:
	i = 16926368
	goto c
e1:
	i = 16930335
	goto c
e0:
	i = 16929966
	goto c
eZ:
	i = 16926732
	goto c
eY:
	i = 16927440
	goto c
eX:
	i = 16915153
	goto c
eW:
	i = 16928200
	goto c
eU:
	i = 16931285
	goto c
eT:
	i = 16926151
	goto c
eS:
	i = 16918129
	goto c
eR:
	i = 16928168
	goto c
eQ:
	i = 16914863
	goto c
eP:
	i = 16923311
	goto c
eO:
	i = 16928580
	goto c
eN:
	i = 16918269
	goto c
eM:
	i = 16931208
	goto c
eL:
	i = 16919100
	goto c
eK:
	i = 16918253
	goto c
fa:
	i = 16938631
	goto c
fb:
	ha = g9
	goto fc
bz:
	hc = 0
	n6 = m.G1
	if n6 == 2 {
		goto fd
	}
	es = cK
	et = 17010400
	bX = bW
	hd = hc
fe:
	of = m.G1
	if of == 2 {
		goto ff
	}
	he = hc
fg:
	om = m.G1
	if om == 0 {
		goto fh
	}
	ev = hd
fi:
	oo = m.G1
	hf = 0
	if base.B2i32(oo == hf)|base.B2i32(he == hf) != 0 {
		goto fj
	}
	hg = bX
fk:
	or = m.G1
	if or == 0 {
		goto fl
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	oB = m.G1
	if oB == 1 {
		B = b
		C = s
		D = bz
		E = ah
		F = cK
		G = ad
		H = bW
		I = Y
		J = T
		K = U
		L = bi
		N = aX
		O = aY
		P = ae
		Q = X
		R = ag
		S = 8
		goto n
	}
	ew = hh
	goto bA
fd:
	n7 = m.G2
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = n9 - 16
	oa = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(oa)))
	ob = *(*int32)(unsafe.Add(a, uint32(cL)))
	oc = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	od = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	oe = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	es = ob
	et = oc
	bX = od
	hd = oe
	goto fe
fm:
	os = m.G2
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = 0
	ou = m.G2
	ov = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(ou))) = ow + 4
	ox = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = es
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = et
	*(*int32)(unsafe.Add(a, uint32(cM)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = ev
	oy = m.G2
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = oA + 16
	hh = 0
	goto Q
ff:
	og = m.G2
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(og))) = oi - 4
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	he = ol
	goto fg
fh:
	on = m.G0
	eu = on - 16
	m.G0 = eu
	*(*int32)(unsafe.Add(a, uint32(eu)+12)) = bX
	ev = eu
	goto fi
fj:
	m.StepsLeft = c - 1
	op = Fn12297(m, es, et, bX)
	a = m.M
	c = m.StepsLeft
	oq = m.G1
	if oq == 1 {
		goto fm
	}
	hg = op
	goto fk
fl:
	m.G0 = ev + 16
	hh = hg
	goto Q
bB:
	aZ = bz + 1
	cN = ew
	bA = bW
	goto v
bD:
	if bz != 0 {
		aZ = bz
		cN = bY
		bA = bZ
		goto v
	}
	hi = 0
	hj = base.B2i32(bY == 12)
	if bY == 12 {
		aZ = hi
		cN = hj
		bA = bZ
		goto v
	}
	ex = hi
	ey = hj
	goto bE
bF:
	m.StepsLeft = c - 1
	oF = Fn5576(m, b)
	a = m.M
	c = m.StepsLeft
	oG = m.G1
	if oG == 1 {
		B = b
		C = s
		D = ex
		E = ah
		F = ey
		G = ad
		H = bZ
		I = Y
		J = T
		K = U
		L = bi
		N = aX
		O = aY
		P = ae
		Q = X
		R = ag
		S = 9
		goto n
	}
	hk = oF
	goto bG
bH:
	cO = base.B2i32(Y == 0)
	aE = ah & bi
	goto bI
bJ:
	if cO != 0 {
		a0 = aZ
		eE = cO
		eF = bA
		goto A
	}
	oJ = base.B2i32(aE == 0)
	if aE == 0 {
		a0 = aZ
		eE = oJ
		eF = bA
		goto A
	}
	if b == 0 {
		goto R
	}
	if b&3 != 0 {
		goto R
	}
	oK = *(*int32)(unsafe.Add(a, uint32(b)))
	hl = oK & 31
fn:
	switch hl {
	case 0:
		ho = 16930731
		goto S
	case 1:
		goto fo
	case 2:
		goto fp
	case 3:
		goto fq
	case 4:
		goto fr
	case 5:
		goto fs
	case 6:
		goto ft
	case 7:
		goto fu
	case 8:
		goto fv
	case 9:
		goto fw
	case 10:
		goto fx
	case 11:
		goto fy
	case 12:
		goto fz
	case 13:
		goto fA
	case 14:
		goto fB
	case 15:
		goto fC
	default:
	case 17:
		goto fD
	case 18:
		goto fE
	case 19:
		goto fF
	case 20:
		goto fG
	case 21:
		goto fH
	case 22:
		goto fI
	case 26:
		goto fJ
	case 28:
		goto fK
	case 29:
		goto fL
	case 30:
		goto fM
	}
	j = 16837796
d:
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = j
	oN = *(*int32)(unsafe.Add(a, _consts[29]))
	cP = oN
	cQ = d + 160
	goto bK
S:
	j = ho
	goto d
fN:
	oM = *(*int32)(unsafe.Add(a, uint32(ez<<2)+uint32(_consts[34])))
	ho = oM
	goto S
R:
	ez = base.I32_rotl(b, int32(31))
	if base.B2i32(uint32(ez) <= 5)&(int32(base.Ui32(int32(43))>>(uint(ez)%32))&1) != 0 {
		goto fN
	}
	hl = b&1 | 20
	goto fn
fz:
	if b == 0 {
		goto fO
	}
	oL = *(*int32)(unsafe.Add(a, uint32(b+16)))
	hm = *(*int32)(unsafe.Add(a, uint32(oL&-2)))
	if hm != 0 {
		goto fP
	}
	hn = 16938631
fQ:
	j = hn
	goto d
fL:
	j = 16931577
	goto d
fM:
	j = 16937203
	goto d
fK:
	j = 16919156
	goto d
fJ:
	j = 16923628
	goto d
fI:
	j = 16929445
	goto d
fH:
	j = 16926142
	goto d
fG:
	j = 16926368
	goto d
fF:
	j = 16930335
	goto d
fE:
	j = 16929966
	goto d
fD:
	j = 16926732
	goto d
fC:
	j = 16927440
	goto d
fB:
	j = 16915153
	goto d
fA:
	j = 16928200
	goto d
fy:
	j = 16931285
	goto d
fx:
	j = 16926151
	goto d
fw:
	j = 16918129
	goto d
fv:
	j = 16928168
	goto d
fu:
	j = 16914863
	goto d
ft:
	j = 16923311
	goto d
fs:
	j = 16928580
	goto d
fr:
	j = 16918269
	goto d
fq:
	j = 16931208
	goto d
fp:
	j = 16919100
	goto d
fo:
	j = 16918253
	goto d
fO:
	j = 16938631
	goto d
fP:
	hn = hm
	goto fQ
bL:
	hp = 0
	oP = m.G1
	if oP == 2 {
		goto fR
	}
	eA = cP
	eB = 17010443
	b0 = cQ
	hq = hp
fS:
	oY = m.G1
	if oY == 2 {
		goto fT
	}
	hr = hp
fU:
	o5 = m.G1
	if o5 == 0 {
		goto fV
	}
	eD = hq
fW:
	o7 = m.G1
	hs = 0
	if base.B2i32(o7 == hs)|base.B2i32(hr == hs) != 0 {
		goto fX
	}
	ht = b0
fY:
	pa = m.G1
	if pa == 0 {
		goto fZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	pk = m.G1
	if pk == 1 {
		B = b
		C = s
		D = aZ
		E = ah
		F = cP
		G = ad
		H = cQ
		I = Y
		J = T
		K = U
		L = aE
		N = aX
		O = aY
		P = ae
		Q = X
		R = ag
		S = 10
		goto n
	}
	hv = hu
	goto bM
fR:
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS - 16
	oT = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(oT)))
	oU = *(*int32)(unsafe.Add(a, uint32(cR)))
	oV = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	oW = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	oX = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	eA = oU
	eB = oV
	b0 = oW
	hq = oX
	goto fS
f0:
	pb = m.G2
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	*(*int32)(unsafe.Add(a, uint32(pc))) = 0
	pd = m.G2
	pe = m.G2
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	*(*int32)(unsafe.Add(a, uint32(pd))) = pf + 4
	pg = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = eA
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = eB
	*(*int32)(unsafe.Add(a, uint32(cS)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(cS)+12)) = eD
	ph = m.G2
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = pj + 16
	hu = 0
	goto T
fT:
	oZ = m.G2
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o1 - 4
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	hr = o4
	goto fU
fV:
	o6 = m.G0
	eC = o6 - 16
	m.G0 = eC
	*(*int32)(unsafe.Add(a, uint32(eC)+12)) = b0
	eD = eC
	goto fW
fX:
	m.StepsLeft = c - 1
	o8 = Fn12297(m, eA, eB, b0)
	a = m.M
	c = m.StepsLeft
	o9 = m.G1
	if o9 == 1 {
		goto f0
	}
	ht = o8
	goto fY
fZ:
	m.G0 = eD + 16
	hu = ht
	goto T
bN:
	hw = aZ
	goto bO
bP:
	hx = int32(*(*uint16)(unsafe.Add(a, uint32(ad+16))))
	bB = ah & aX
	b1 = hx
	bC = base.B2i32(hx&3 == 1)
	ay = ah & aY
	goto bQ
bR:
	if bC != 0 {
		aK = a0
		b3 = b1
		aF = bC
		goto w
	}
	if bB == 0 {
		aK = a0
		b3 = b1
		aF = bC
		goto w
	}
	if ay != 0 {
		aK = a0
		b3 = b1
		aF = bC
		goto w
	}
	if b == 0 {
		goto U
	}
	if b&3 != 0 {
		goto U
	}
	po = *(*int32)(unsafe.Add(a, uint32(b)))
	hy = po & 31
f1:
	switch hy {
	case 0:
		hB = 16930731
		goto V
	case 1:
		goto f2
	case 2:
		goto f3
	case 3:
		goto f4
	case 4:
		goto f5
	case 5:
		goto f6
	case 6:
		goto f7
	case 7:
		goto f8
	case 8:
		goto f9
	case 9:
		goto ga
	case 10:
		goto gb
	case 11:
		goto gc
	case 12:
		goto gd
	case 13:
		goto ge
	case 14:
		goto gf
	case 15:
		goto gg
	default:
	case 17:
		goto gh
	case 18:
		goto gi
	case 19:
		goto gj
	case 20:
		goto gk
	case 21:
		goto gl
	case 22:
		goto gm
	case 26:
		goto gn
	case 28:
		goto gp
	case 29:
		goto gq
	case 30:
		goto gr
	}
	k = 16837796
e:
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = k
	pr = *(*int32)(unsafe.Add(a, _consts[29]))
	cT = pr
	cU = d + 144
	goto bS
V:
	k = hB
	goto e
gs:
	pq = *(*int32)(unsafe.Add(a, uint32(eG<<2)+uint32(_consts[34])))
	hB = pq
	goto V
U:
	eG = base.I32_rotl(b, int32(31))
	if base.B2i32(uint32(eG) <= 5)&(int32(base.Ui32(int32(43))>>(uint(eG)%32))&1) != 0 {
		goto gs
	}
	hy = b&1 | 20
	goto f1
gd:
	if b == 0 {
		goto gt
	}
	pp = *(*int32)(unsafe.Add(a, uint32(b+16)))
	hz = *(*int32)(unsafe.Add(a, uint32(pp&-2)))
	if hz != 0 {
		goto gu
	}
	hA = 16938631
gv:
	k = hA
	goto e
gq:
	k = 16931577
	goto e
gr:
	k = 16937203
	goto e
gp:
	k = 16919156
	goto e
gn:
	k = 16923628
	goto e
gm:
	k = 16929445
	goto e
gl:
	k = 16926142
	goto e
gk:
	k = 16926368
	goto e
gj:
	k = 16930335
	goto e
gi:
	k = 16929966
	goto e
gh:
	k = 16926732
	goto e
gg:
	k = 16927440
	goto e
gf:
	k = 16915153
	goto e
ge:
	k = 16928200
	goto e
gc:
	k = 16931285
	goto e
gb:
	k = 16926151
	goto e
ga:
	k = 16918129
	goto e
f9:
	k = 16928168
	goto e
f8:
	k = 16914863
	goto e
f7:
	k = 16923311
	goto e
f6:
	k = 16928580
	goto e
f5:
	k = 16918269
	goto e
f4:
	k = 16931208
	goto e
f3:
	k = 16919100
	goto e
f2:
	k = 16918253
	goto e
gt:
	k = 16938631
	goto e
gu:
	hA = hz
	goto gv
bT:
	hC = 0
	pt = m.G1
	if pt == 2 {
		goto gw
	}
	eH = cT
	eI = 17010282
	b2 = cU
	hD = hC
gx:
	pC = m.G1
	if pC == 2 {
		goto gy
	}
	hE = hC
gz:
	pJ = m.G1
	if pJ == 0 {
		goto gA
	}
	eK = hD
gB:
	pL = m.G1
	hF = 0
	if base.B2i32(pL == hF)|base.B2i32(hE == hF) != 0 {
		goto gC
	}
	hG = b2
gD:
	pO = m.G1
	if pO == 0 {
		goto gE
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	pY = m.G1
	if pY == 1 {
		B = b
		C = s
		D = a0
		E = ah
		F = bB
		G = ad
		H = cT
		I = Y
		J = T
		K = U
		L = aE
		N = cU
		O = ay
		P = ae
		Q = X
		R = ag
		S = 11
		goto n
	}
	hI = hH
	goto bU
gw:
	pu = m.G2
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = pw - 16
	px = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(px)))
	py = *(*int32)(unsafe.Add(a, uint32(cV)))
	pz = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	pA = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	pB = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	eH = py
	eI = pz
	b2 = pA
	hD = pB
	goto gx
gF:
	pP = m.G2
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(pQ))) = 0
	pR = m.G2
	pS = m.G2
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	*(*int32)(unsafe.Add(a, uint32(pR))) = pT + 4
	pU = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = eH
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = eI
	*(*int32)(unsafe.Add(a, uint32(cW)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(cW)+12)) = eK
	pV = m.G2
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = pX + 16
	hH = 0
	goto W
gy:
	pD = m.G2
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = pF - 4
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	hE = pI
	goto gz
gA:
	pK = m.G0
	eJ = pK - 16
	m.G0 = eJ
	*(*int32)(unsafe.Add(a, uint32(eJ)+12)) = b2
	eK = eJ
	goto gB
gC:
	m.StepsLeft = c - 1
	pM = Fn12297(m, eH, eI, b2)
	a = m.M
	c = m.StepsLeft
	pN = m.G1
	if pN == 1 {
		goto gF
	}
	hG = pM
	goto gD
gE:
	m.G0 = eK + 16
	hH = hG
	goto W
bV:
	p0 = int32(*(*uint16)(unsafe.Add(a, uint32(ad+16))))
	hJ = a0 + 1
	hK = p0
	goto bW
bX:
	cX = b3
	goto bY
bZ:
	if cX != 0 {
		a2 = aK
		aP = bB
		aQ = cX
		aR = Y
		aS = aE
		goto y
	}
	cY = base.B2i32(bB == 0)
	bj = ah & ae
	goto b0
b1:
	if cY != 0 {
		a1 = aK
		bD = cY
		bk = aE
		goto x
	}
	hL = base.B2i32(Y == 3)
	if Y == 3 {
		a1 = aK
		bD = hL
		bk = aE
		goto x
	}
	if aE != 0 {
		a1 = aK
		bD = hL
		bk = aE
		goto x
	}
	if b == 0 {
		goto X
	}
	if b&3 != 0 {
		goto X
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(b)))
	hM = p4 & 31
gG:
	switch hM {
	case 0:
		hP = 16930731
		goto Y
	case 1:
		goto gH
	case 2:
		goto gI
	case 3:
		goto gJ
	case 4:
		goto gK
	case 5:
		goto gL
	case 6:
		goto gM
	case 7:
		goto gN
	case 8:
		goto gO
	case 9:
		goto gP
	case 10:
		goto gQ
	case 11:
		goto gR
	case 12:
		goto gS
	case 13:
		goto gT
	case 14:
		goto gU
	case 15:
		goto gV
	default:
	case 17:
		goto gW
	case 18:
		goto gX
	case 19:
		goto gY
	case 20:
		goto gZ
	case 21:
		goto g0
	case 22:
		goto g1
	case 26:
		goto g2
	case 28:
		goto g3
	case 29:
		goto g4
	case 30:
		goto g5
	}
	l = 16837796
f:
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = l
	p7 = *(*int32)(unsafe.Add(a, _consts[29]))
	cZ = p7
	c0 = d + 128
	goto b2
Y:
	l = hP
	goto f
g6:
	p6 = *(*int32)(unsafe.Add(a, uint32(eL<<2)+uint32(_consts[34])))
	hP = p6
	goto Y
X:
	eL = base.I32_rotl(b, int32(31))
	if base.B2i32(uint32(eL) <= 5)&(int32(base.Ui32(int32(43))>>(uint(eL)%32))&1) != 0 {
		goto g6
	}
	hM = b&1 | 20
	goto gG
gS:
	if b == 0 {
		goto g7
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	hN = *(*int32)(unsafe.Add(a, uint32(p5&-2)))
	if hN != 0 {
		goto g8
	}
	hO = 16938631
g9:
	l = hO
	goto f
g4:
	l = 16931577
	goto f
g5:
	l = 16937203
	goto f
g3:
	l = 16919156
	goto f
g2:
	l = 16923628
	goto f
g1:
	l = 16929445
	goto f
g0:
	l = 16926142
	goto f
gZ:
	l = 16926368
	goto f
gY:
	l = 16930335
	goto f
gX:
	l = 16929966
	goto f
gW:
	l = 16926732
	goto f
gV:
	l = 16927440
	goto f
gU:
	l = 16915153
	goto f
gT:
	l = 16928200
	goto f
gR:
	l = 16931285
	goto f
gQ:
	l = 16926151
	goto f
gP:
	l = 16918129
	goto f
gO:
	l = 16928168
	goto f
gN:
	l = 16914863
	goto f
gM:
	l = 16923311
	goto f
gL:
	l = 16928580
	goto f
gK:
	l = 16918269
	goto f
gJ:
	l = 16931208
	goto f
gI:
	l = 16919100
	goto f
gH:
	l = 16918253
	goto f
g7:
	l = 16938631
	goto f
g8:
	hO = hN
	goto g9
b3:
	hQ = 0
	p9 = m.G1
	if p9 == 2 {
		goto ha
	}
	eM = cZ
	eN = 17010078
	b4 = c0
	hR = hQ
hb:
	qi = m.G1
	if qi == 2 {
		goto hc
	}
	hS = hQ
hd:
	qp = m.G1
	if qp == 0 {
		goto he
	}
	eP = hR
hf:
	qr = m.G1
	hT = 0
	if base.B2i32(qr == hT)|base.B2i32(hS == hT) != 0 {
		goto hg
	}
	hU = b4
hh:
	qu = m.G1
	if qu == 0 {
		goto hi
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	qE = m.G1
	if qE == 1 {
		B = b
		C = s
		D = aK
		E = ah
		F = cZ
		G = ad
		H = bj
		I = Y
		J = T
		K = U
		L = c0
		N = aF
		O = ay
		P = ae
		Q = X
		R = ag
		S = 12
		goto n
	}
	hW = hV
	goto b4
ha:
	qa = m.G2
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(qa))) = qc - 16
	qd = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(qd)))
	qe = *(*int32)(unsafe.Add(a, uint32(c1)))
	qf = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	qg = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	qh = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	eM = qe
	eN = qf
	b4 = qg
	hR = qh
	goto hb
hj:
	qv = m.G2
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qw))) = 0
	qx = m.G2
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = qz + 4
	qA = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = eM
	*(*int32)(unsafe.Add(a, uint32(c2)+4)) = eN
	*(*int32)(unsafe.Add(a, uint32(c2)+8)) = b4
	*(*int32)(unsafe.Add(a, uint32(c2)+12)) = eP
	qB = m.G2
	qC = m.G2
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	*(*int32)(unsafe.Add(a, uint32(qB))) = qD + 16
	hV = 0
	goto Z
hc:
	qj = m.G2
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(qj))) = ql - 4
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	hS = qo
	goto hd
he:
	qq = m.G0
	eO = qq - 16
	m.G0 = eO
	*(*int32)(unsafe.Add(a, uint32(eO)+12)) = b4
	eP = eO
	goto hf
hg:
	m.StepsLeft = c - 1
	qs = Fn12297(m, eM, eN, b4)
	a = m.M
	c = m.StepsLeft
	qt = m.G1
	if qt == 1 {
		goto hj
	}
	hU = qs
	goto hh
hi:
	m.G0 = eP + 16
	hV = hU
	goto Z
b5:
	hX = aK
	goto b6
b7:
	if bj == 0 {
		a2 = a1
		aP = bD
		aQ = bj
		aR = Y
		aS = bk
		goto y
	}
	if Y == 3 {
		a2 = a1
		aP = bD
		aQ = bj
		aR = Y
		aS = bk
		goto y
	}
	if b == 0 {
		goto aa
	}
	if b&3 != 0 {
		goto aa
	}
	qH = *(*int32)(unsafe.Add(a, uint32(b)))
	hY = qH & 31
hk:
	switch hY {
	case 0:
		h1 = 16930731
		goto ab
	case 1:
		goto hl
	case 2:
		goto hm
	case 3:
		goto hn
	case 4:
		goto ho
	case 5:
		goto hp
	case 6:
		goto hq
	case 7:
		goto hr
	case 8:
		goto hs
	case 9:
		goto ht
	case 10:
		goto hu
	case 11:
		goto hv
	case 12:
		goto hw
	case 13:
		goto hx
	case 14:
		goto hy
	case 15:
		goto hz
	default:
	case 17:
		goto hA
	case 18:
		goto hB
	case 19:
		goto hC
	case 20:
		goto hD
	case 21:
		goto hE
	case 22:
		goto hF
	case 26:
		goto hG
	case 28:
		goto hH
	case 29:
		goto hI
	case 30:
		goto hJ
	}
	n = 16837796
g:
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = n
	qK = *(*int32)(unsafe.Add(a, _consts[29]))
	c3 = qK
	c4 = d + 112
	goto b8
ab:
	n = h1
	goto g
hK:
	qJ = *(*int32)(unsafe.Add(a, uint32(eQ<<2)+uint32(_consts[34])))
	h1 = qJ
	goto ab
aa:
	eQ = base.I32_rotl(b, int32(31))
	if base.B2i32(uint32(eQ) <= 5)&(int32(base.Ui32(int32(43))>>(uint(eQ)%32))&1) != 0 {
		goto hK
	}
	hY = b&1 | 20
	goto hk
hw:
	if b == 0 {
		goto hL
	}
	qI = *(*int32)(unsafe.Add(a, uint32(b+16)))
	hZ = *(*int32)(unsafe.Add(a, uint32(qI&-2)))
	if hZ != 0 {
		goto hM
	}
	h0 = 16938631
hN:
	n = h0
	goto g
hI:
	n = 16931577
	goto g
hJ:
	n = 16937203
	goto g
hH:
	n = 16919156
	goto g
hG:
	n = 16923628
	goto g
hF:
	n = 16929445
	goto g
hE:
	n = 16926142
	goto g
hD:
	n = 16926368
	goto g
hC:
	n = 16930335
	goto g
hB:
	n = 16929966
	goto g
hA:
	n = 16926732
	goto g
hz:
	n = 16927440
	goto g
hy:
	n = 16915153
	goto g
hx:
	n = 16928200
	goto g
hv:
	n = 16931285
	goto g
hu:
	n = 16926151
	goto g
ht:
	n = 16918129
	goto g
hs:
	n = 16928168
	goto g
hr:
	n = 16914863
	goto g
hq:
	n = 16923311
	goto g
hp:
	n = 16928580
	goto g
ho:
	n = 16918269
	goto g
hn:
	n = 16931208
	goto g
hm:
	n = 16919100
	goto g
hl:
	n = 16918253
	goto g
hL:
	n = 16938631
	goto g
hM:
	h0 = hZ
	goto hN
b9:
	h2 = 0
	qM = m.G1
	if qM == 2 {
		goto hO
	}
	eR = c3
	eS = 17010661
	c6 = c4
	h3 = h2
hP:
	qV = m.G1
	if qV == 2 {
		goto hQ
	}
	h4 = h2
hR:
	q2 = m.G1
	if q2 == 0 {
		goto hS
	}
	eU = h3
hT:
	q4 = m.G1
	h5 = 0
	if base.B2i32(q4 == h5)|base.B2i32(h4 == h5) != 0 {
		goto hU
	}
hV:
	q7 = m.G1
	if q7 == 0 {
		goto hW
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	rh = m.G1
	if rh == 1 {
		B = b
		C = s
		D = a1
		E = ah
		F = c3
		G = ad
		H = bj
		I = c4
		J = T
		K = U
		L = bk
		N = aF
		O = ay
		P = ae
		Q = X
		R = ag
		S = 13
		goto n
	}
	goto ca
hO:
	qN = m.G2
	qO = m.G2
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(qN))) = qP - 16
	qQ = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(qQ)))
	qR = *(*int32)(unsafe.Add(a, uint32(c5)))
	qS = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	qT = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	qU = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	eR = qR
	eS = qS
	c6 = qT
	h3 = qU
	goto hP
hX:
	q8 = m.G2
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	*(*int32)(unsafe.Add(a, uint32(q9))) = 0
	ra = m.G2
	rb = m.G2
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	*(*int32)(unsafe.Add(a, uint32(ra))) = rc + 4
	rd = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(rd)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = eR
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = eS
	*(*int32)(unsafe.Add(a, uint32(c7)+8)) = c6
	*(*int32)(unsafe.Add(a, uint32(c7)+12)) = eU
	re = m.G2
	rf = m.G2
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	*(*int32)(unsafe.Add(a, uint32(re))) = rg + 16
	goto ac
hQ:
	qW = m.G2
	qX = m.G2
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = qY - 4
	qZ = m.G2
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)))
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	h4 = q1
	goto hR
hS:
	q3 = m.G0
	eT = q3 - 16
	m.G0 = eT
	*(*int32)(unsafe.Add(a, uint32(eT)+12)) = c6
	eU = eT
	goto hT
hU:
	m.StepsLeft = c - 1
	q5 = Fn12297(m, eR, eS, c6)
	a = m.M
	c = m.StepsLeft
	q6 = m.G1
	if q6 == 1 {
		goto hX
	}
	goto hV
hW:
	m.G0 = eU + 16
	goto ac
cb:
	h6 = a1
	goto cc
cd:
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(ad+1400))))
	if rk != 1 {
		a3 = a2
		a4 = ah
		a5 = aP
		bl = ad
		a6 = aQ
		a7 = aR
		a8 = aS
		a9 = aF
		ba = ay
		bb = ae
		bc = X
		bd = ag
		goto t
	}
	c8 = base.B2i32(ah&X == 0)
	if ah&X == 0 {
		a3 = a2
		a4 = c8
		a5 = aP
		bl = ad
		a6 = aQ
		a7 = aR
		a8 = aS
		a9 = aF
		ba = ay
		bb = ae
		bc = X
		bd = ag
		goto t
	}
	h7 = int32(*(*uint16)(unsafe.Add(a, uint32(ad+16))))
	h8 = base.B2i32(h7&3 == 1)
	if h7&3 == 1 {
		a3 = a2
		a4 = c8
		a5 = aP
		bl = h8
		a6 = aQ
		a7 = aR
		a8 = aS
		a9 = aF
		ba = ay
		bb = ae
		bc = X
		bd = ag
		goto t
	}
	if ay != 0 {
		a3 = a2
		a4 = c8
		a5 = aP
		bl = h8
		a6 = aQ
		a7 = aR
		a8 = aS
		a9 = aF
		ba = ay
		bb = ae
		bc = X
		bd = ag
		goto t
	}
	if b == 0 {
		goto ad
	}
	if b&3 != 0 {
		goto ad
	}
	rl = *(*int32)(unsafe.Add(a, uint32(b)))
	h9 = rl & 31
hY:
	switch h9 {
	case 0:
		ic = 16930731
		goto ae
	case 1:
		goto hZ
	case 2:
		goto h0
	case 3:
		goto h1
	case 4:
		goto h2
	case 5:
		goto h3
	case 6:
		goto h4
	case 7:
		goto h5
	case 8:
		goto h6
	case 9:
		goto h7
	case 10:
		goto h8
	case 11:
		goto h9
	case 12:
		goto ia
	case 13:
		goto ib
	case 14:
		goto ic
	case 15:
		goto id
	default:
	case 17:
		goto ie
	case 18:
		goto ig
	case 19:
		goto ih
	case 20:
		goto ii
	case 21:
		goto ij
	case 22:
		goto ik
	case 26:
		goto il
	case 28:
		goto im
	case 29:
		goto in
	case 30:
		goto io
	}
	o = 16837796
h:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = o
	ro = *(*int32)(unsafe.Add(a, _consts[29]))
	c9 = ro
	eW = c8
	da = d + 96
	goto ce
ae:
	o = ic
	goto h
ip:
	rn = *(*int32)(unsafe.Add(a, uint32(eV<<2)+uint32(_consts[34])))
	ic = rn
	goto ae
ad:
	eV = base.I32_rotl(b, int32(31))
	if base.B2i32(uint32(eV) <= 5)&(int32(base.Ui32(int32(43))>>(uint(eV)%32))&1) != 0 {
		goto ip
	}
	h9 = b&1 | 20
	goto hY
ia:
	if b == 0 {
		goto iq
	}
	rm = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ia = *(*int32)(unsafe.Add(a, uint32(rm&-2)))
	if ia != 0 {
		goto ir
	}
	ib = 16938631
is:
	o = ib
	goto h
in:
	o = 16931577
	goto h
io:
	o = 16937203
	goto h
im:
	o = 16919156
	goto h
il:
	o = 16923628
	goto h
ik:
	o = 16929445
	goto h
ij:
	o = 16926142
	goto h
ii:
	o = 16926368
	goto h
ih:
	o = 16930335
	goto h
ig:
	o = 16929966
	goto h
ie:
	o = 16926732
	goto h
id:
	o = 16927440
	goto h
ic:
	o = 16915153
	goto h
ib:
	o = 16928200
	goto h
h9:
	o = 16931285
	goto h
h8:
	o = 16926151
	goto h
h7:
	o = 16918129
	goto h
h6:
	o = 16928168
	goto h
h5:
	o = 16914863
	goto h
h4:
	o = 16923311
	goto h
h3:
	o = 16928580
	goto h
h2:
	o = 16918269
	goto h
h1:
	o = 16931208
	goto h
h0:
	o = 16919100
	goto h
hZ:
	o = 16918253
	goto h
iq:
	o = 16938631
	goto h
ir:
	ib = ia
	goto is
cf:
	id = 0
	rq = m.G1
	if rq == 2 {
		goto it
	}
	eX = c9
	eY = 17010172
	b5 = da
	ie = id
iu:
	rz = m.G1
	if rz == 2 {
		goto iv
	}
	ig = id
iw:
	rG = m.G1
	if rG == 0 {
		goto ix
	}
	e0 = ie
iy:
	rI = m.G1
	ih = 0
	if base.B2i32(rI == ih)|base.B2i32(ig == ih) != 0 {
		goto iz
	}
	ii = b5
iA:
	rL = m.G1
	if rL == 0 {
		goto iB
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	rV = m.G1
	if rV == 1 {
		B = b
		C = s
		D = c9
		E = eW
		F = aP
		G = da
		H = aQ
		I = aR
		J = T
		K = U
		L = aS
		N = aF
		O = ay
		P = ae
		Q = X
		R = ag
		S = 14
		goto n
	}
	ik = ij
	goto cg
it:
	rr = m.G2
	rs = m.G2
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(rr))) = rt - 16
	ru = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(ru)))
	rv = *(*int32)(unsafe.Add(a, uint32(db)))
	rw = *(*int32)(unsafe.Add(a, uint32(db)+4))
	rx = *(*int32)(unsafe.Add(a, uint32(db)+8))
	ry = *(*int32)(unsafe.Add(a, uint32(db)+12))
	eX = rv
	eY = rw
	b5 = rx
	ie = ry
	goto iu
iC:
	rM = m.G2
	rN = *(*int32)(unsafe.Add(a, uint32(rM)))
	*(*int32)(unsafe.Add(a, uint32(rN))) = 0
	rO = m.G2
	rP = m.G2
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	*(*int32)(unsafe.Add(a, uint32(rO))) = rQ + 4
	rR = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(rR)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = eX
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = eY
	*(*int32)(unsafe.Add(a, uint32(dc)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(dc)+12)) = e0
	rS = m.G2
	rT = m.G2
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	*(*int32)(unsafe.Add(a, uint32(rS))) = rU + 16
	ij = 0
	goto af
iv:
	rA = m.G2
	rB = m.G2
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	*(*int32)(unsafe.Add(a, uint32(rA))) = rC - 4
	rD = m.G2
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	ig = rF
	goto iw
ix:
	rH = m.G0
	eZ = rH - 16
	m.G0 = eZ
	*(*int32)(unsafe.Add(a, uint32(eZ)+12)) = b5
	e0 = eZ
	goto iy
iz:
	m.StepsLeft = c - 1
	rJ = Fn12297(m, eX, eY, b5)
	a = m.M
	c = m.StepsLeft
	rK = m.G1
	if rK == 1 {
		goto iC
	}
	ii = rJ
	goto iA
iB:
	m.G0 = e0 + 16
	ij = ii
	goto af
ch:
	il = dd
	goto ci
cj:
	if T != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = U
	rY = *(*int32)(unsafe.Add(a, _consts[8]))
	if rY != 0 {
		goto z
	}
	be = *(*int32)(unsafe.Add(a, _consts[9]))
	rZ = *(*int32)(unsafe.Add(a, uint32(be+184)))
	im = *(*int32)(unsafe.Add(a, uint32(be+44)))
	if rZ != im {
		goto ag
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(be+188)))
	r1 = *(*int32)(unsafe.Add(a, uint32(be+48)))
	if r0 != r1 {
		goto ag
	}
	m.StepsLeft = c - 1
	Fn9966(m, be, im)
	a = m.M
	c = m.StepsLeft
ag:
	e1 = be + 48
	r2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	in = r2 - 1
	*(*int32)(unsafe.Add(a, uint32(e1))) = in
	*(*int32)(unsafe.Add(a, uint32(d+220))) = in
	r3 = *(*int32)(unsafe.Add(a, uint32(e1)))
	if r3 == 0 {
		goto iD
	}
z:
	if a3 == 0 {
		goto o
	}
	if b == 0 {
		goto ah
	}
	if b&3 != 0 {
		goto ah
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(b)))
	io = r4 & 31
iE:
	switch io {
	case 0:
		ir = 16930731
		goto ai
	case 1:
		goto iF
	case 2:
		goto iG
	case 3:
		goto iH
	case 4:
		goto iI
	case 5:
		goto iJ
	case 6:
		goto iK
	case 7:
		goto iL
	case 8:
		goto iM
	case 9:
		goto iN
	case 10:
		goto iO
	case 11:
		goto iP
	case 12:
		goto iQ
	case 13:
		goto iR
	case 14:
		goto iS
	case 15:
		goto iT
	default:
	case 17:
		goto iU
	case 18:
		goto iV
	case 19:
		goto iW
	case 20:
		goto iX
	case 21:
		goto iY
	case 22:
		goto iZ
	case 26:
		goto i0
	case 28:
		goto i1
	case 29:
		goto i2
	case 30:
		goto i3
	}
	e = 16837796
i:
	bm = *(*int32)(unsafe.Add(a, uint32(s+20)))
	if bm == 0 {
		goto aj
	}
	if bm&3 != 0 {
		goto aj
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(bm)))
	is = r7 & 31
i4:
	switch is {
	case 0:
		iv = 16930731
		goto ak
	case 1:
		goto i5
	case 2:
		goto i6
	case 3:
		goto i7
	case 4:
		goto i8
	case 5:
		goto i9
	case 6:
		goto ja
	case 7:
		goto jb
	case 8:
		goto jc
	case 9:
		goto jd
	case 10:
		goto je
	case 11:
		goto jf
	case 12:
		goto jg
	case 13:
		goto jh
	case 14:
		goto ji
	case 15:
		goto jj
	default:
	case 17:
		goto jk
	case 18:
		goto jl
	case 19:
		goto jm
	case 20:
		goto jn
	case 21:
		goto jo
	case 22:
		goto jp
	case 26:
		goto jq
	case 28:
		goto jr
	case 29:
		goto js
	case 30:
		goto jt
	}
	p = 16837796
j:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = e
	sa = *(*int32)(unsafe.Add(a, _consts[29]))
	dp = sa
	dq = d + 32
	e4 = e
	goto ck
iD:
	*(*int32)(unsafe.Add(a, uint32(be+44))) = 0
	m.StepsLeft = c - 1
	Fn9948(m, be+40)
	a = m.M
	c = m.StepsLeft
	goto z
ai:
	e = ir
	goto i
ju:
	r6 = *(*int32)(unsafe.Add(a, uint32(e2<<2)+uint32(_consts[34])))
	ir = r6
	goto ai
ah:
	e2 = base.I32_rotl(b, int32(31))
	if base.B2i32(uint32(e2) <= 5)&(int32(base.Ui32(int32(43))>>(uint(e2)%32))&1) != 0 {
		goto ju
	}
	io = b&1 | 20
	goto iE
iQ:
	if b == 0 {
		goto jv
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ip = *(*int32)(unsafe.Add(a, uint32(r5&-2)))
	if ip != 0 {
		goto jw
	}
	iq = 16938631
jx:
	e = iq
	goto i
i2:
	e = 16931577
	goto i
i3:
	e = 16937203
	goto i
i1:
	e = 16919156
	goto i
i0:
	e = 16923628
	goto i
iZ:
	e = 16929445
	goto i
iY:
	e = 16926142
	goto i
iX:
	e = 16926368
	goto i
iW:
	e = 16930335
	goto i
iV:
	e = 16929966
	goto i
iU:
	e = 16926732
	goto i
iT:
	e = 16927440
	goto i
iS:
	e = 16915153
	goto i
iR:
	e = 16928200
	goto i
iP:
	e = 16931285
	goto i
iO:
	e = 16926151
	goto i
iN:
	e = 16918129
	goto i
iM:
	e = 16928168
	goto i
iL:
	e = 16914863
	goto i
iK:
	e = 16923311
	goto i
iJ:
	e = 16928580
	goto i
iI:
	e = 16918269
	goto i
iH:
	e = 16931208
	goto i
iG:
	e = 16919100
	goto i
iF:
	e = 16918253
	goto i
jv:
	e = 16938631
	goto i
jw:
	iq = ip
	goto jx
ak:
	p = iv
	goto j
jy:
	r9 = *(*int32)(unsafe.Add(a, uint32(e3<<2)+uint32(_consts[34])))
	iv = r9
	goto ak
aj:
	e3 = base.I32_rotl(bm, int32(31))
	if base.B2i32(uint32(e3) <= 5)&(int32(base.Ui32(int32(43))>>(uint(e3)%32))&1) != 0 {
		goto jy
	}
	is = bm&1 | 20
	goto i4
jg:
	if bm == 0 {
		goto jz
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(bm+16)))
	it = *(*int32)(unsafe.Add(a, uint32(r8&-2)))
	if it != 0 {
		goto jA
	}
	iu = 16938631
jB:
	p = iu
	goto j
js:
	p = 16931577
	goto j
jt:
	p = 16937203
	goto j
jr:
	p = 16919156
	goto j
jq:
	p = 16923628
	goto j
jp:
	p = 16929445
	goto j
jo:
	p = 16926142
	goto j
jn:
	p = 16926368
	goto j
jm:
	p = 16930335
	goto j
jl:
	p = 16929966
	goto j
jk:
	p = 16926732
	goto j
jj:
	p = 16927440
	goto j
ji:
	p = 16915153
	goto j
jh:
	p = 16928200
	goto j
jf:
	p = 16931285
	goto j
je:
	p = 16926151
	goto j
jd:
	p = 16918129
	goto j
jc:
	p = 16928168
	goto j
jb:
	p = 16914863
	goto j
ja:
	p = 16923311
	goto j
i9:
	p = 16928580
	goto j
i8:
	p = 16918269
	goto j
i7:
	p = 16931208
	goto j
i6:
	p = 16919100
	goto j
i5:
	p = 16918253
	goto j
jz:
	p = 16938631
	goto j
jA:
	iu = it
	goto jB
cl:
	iw = 0
	sc = m.G1
	if sc == 2 {
		goto jC
	}
	e5 = dp
	e6 = 17011544
	b6 = dq
	ix = iw
jD:
	sl = m.G1
	if sl == 2 {
		goto jE
	}
	iy = iw
jF:
	ss = m.G1
	if ss == 0 {
		goto jG
	}
	e8 = ix
jH:
	su = m.G1
	iz = 0
	if base.B2i32(su == iz)|base.B2i32(iy == iz) != 0 {
		goto jI
	}
	iA = b6
jJ:
	sx = m.G1
	if sx == 0 {
		goto jK
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	sH = m.G1
	if sH == 1 {
		B = dp
		C = s
		D = dq
		E = a4
		F = a5
		G = e4
		H = a6
		I = a7
		J = T
		K = U
		L = a8
		N = a9
		O = ba
		P = bb
		Q = bc
		R = bd
		S = 15
		goto n
	}
	iC = iB
	goto cm
jC:
	sd = m.G2
	se = m.G2
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	*(*int32)(unsafe.Add(a, uint32(sd))) = sf - 16
	sg = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(sg)))
	sh = *(*int32)(unsafe.Add(a, uint32(dr)))
	si = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	sj = *(*int32)(unsafe.Add(a, uint32(dr)+8))
	sk = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	e5 = sh
	e6 = si
	b6 = sj
	ix = sk
	goto jD
jL:
	sy = m.G2
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	*(*int32)(unsafe.Add(a, uint32(sz))) = 0
	sA = m.G2
	sB = m.G2
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	*(*int32)(unsafe.Add(a, uint32(sA))) = sC + 4
	sD = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(sD)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = e5
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = e6
	*(*int32)(unsafe.Add(a, uint32(ds)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(ds)+12)) = e8
	sE = m.G2
	sF = m.G2
	sG = *(*int32)(unsafe.Add(a, uint32(sF)))
	*(*int32)(unsafe.Add(a, uint32(sE))) = sG + 16
	iB = 0
	goto al
jE:
	sm = m.G2
	sn = m.G2
	so = *(*int32)(unsafe.Add(a, uint32(sn)))
	*(*int32)(unsafe.Add(a, uint32(sm))) = so - 4
	sp = m.G2
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	iy = sr
	goto jF
jG:
	st = m.G0
	e7 = st - 16
	m.G0 = e7
	*(*int32)(unsafe.Add(a, uint32(e7)+12)) = b6
	e8 = e7
	goto jH
jI:
	m.StepsLeft = c - 1
	sv = Fn12297(m, e5, e6, b6)
	a = m.M
	c = m.StepsLeft
	sw = m.G1
	if sw == 1 {
		goto jL
	}
	iA = sv
	goto jJ
jK:
	m.G0 = e8 + 16
	iB = iA
	goto al
cn:
	iD = s + 8
	sJ = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = sJ + 1
	goto o
co:
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(s+4))))
	sL = base.B2i32(iE != 1)
	if iE != 1 {
		goto o
	}
	e9 = sL
	goto cp
cq:
	dt = 0
	sN = m.G1
	if sN == 2 {
		goto jM
	}
	aT = aj
	iF = dt
	iG = dt
	iH = dt
jN:
	sW = m.G1
	if sW == 2 {
		goto jO
	}
	iI = dt
jP:
	s3 = m.G1
	if s3 == 0 {
		goto jQ
	}
	fa = iF
	b7 = iH
jR:
	s4 = m.G1
	if s4 == 0 {
		goto jS
	}
	dv = fa
	fb = iG
	bn = b7
jT:
	s9 = m.G1
	iJ = 0
	if base.B2i32(s9 == iJ)|base.B2i32(iI == iJ) != 0 {
		goto jU
	}
	fc = dv
jV:
	tc = m.G1
	if tc == 0 {
		goto jW
	}
	iL = bn
jX:
	bf = iL
s:
	te = m.G1
	if te == 0 {
		goto jY
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	to = m.G1
	if to == 1 {
		B = aj
		C = s
		D = e9
		E = az
		F = al
		G = aA
		H = am
		I = an
		J = aB
		K = ao
		L = ap
		N = aq
		O = ar
		P = as
		Q = at
		R = au
		S = 16
		goto n
	}
	dy = iM
	goto cr
jM:
	sO = m.G2
	sP = m.G2
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)))
	*(*int32)(unsafe.Add(a, uint32(sO))) = sQ - 16
	sR = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(sR)))
	sS = *(*int32)(unsafe.Add(a, uint32(du)))
	sT = *(*int32)(unsafe.Add(a, uint32(du)+4))
	sU = *(*int32)(unsafe.Add(a, uint32(du)+8))
	sV = *(*int32)(unsafe.Add(a, uint32(du)+12))
	aT = sS
	iF = sT
	iG = sV
	iH = sU
	goto jN
jZ:
	tf = m.G2
	tg = *(*int32)(unsafe.Add(a, uint32(tf)))
	*(*int32)(unsafe.Add(a, uint32(tg))) = 0
	th = m.G2
	ti = m.G2
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	*(*int32)(unsafe.Add(a, uint32(th))) = tj + 4
	tk = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(tk)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = aT
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = dv
	*(*int32)(unsafe.Add(a, uint32(dx)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(dx)+12)) = fb
	tl = m.G2
	tm = m.G2
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	*(*int32)(unsafe.Add(a, uint32(tl))) = tn + 16
	iM = 0
	goto am
jO:
	sX = m.G2
	sY = m.G2
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	*(*int32)(unsafe.Add(a, uint32(sX))) = sZ - 4
	s0 = m.G2
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)))
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	iI = s2
	goto jP
jQ:
	fa = aT & 3
	b7 = 0
	goto jR
jS:
	if fa != 0 {
		bf = b7
		goto s
	}
	s5 = *(*int32)(unsafe.Add(a, _consts[30]))
	if uint32(aT) < uint32(s5) {
		bf = b7
		goto s
	}
	s6 = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(s6) < uint32(aT) {
		bf = b7
		goto s
	}
	s7 = *(*int32)(unsafe.Add(a, _consts[32]))
	s8 = *(*int32)(unsafe.Add(a, _consts[33]))
	dv = s8
	fb = s7
	bn = 0
	goto jT
jU:
	m.StepsLeft = c - 1
	ta = Fn12548(m, aT, dv, fb, 4, 2734)
	a = m.M
	c = m.StepsLeft
	tb = m.G1
	if tb == 1 {
		goto jZ
	}
	fc = ta
	goto jV
jW:
	if fc == 0 {
		bf = bn
		goto s
	}
	dw = *(*int32)(unsafe.Add(a, uint32(fc)))
	iK = int32(*(*uint16)(unsafe.Add(a, uint32(dw+18))))
	if iK == 0 {
		bf = bn
		goto s
	}
	fd = *(*int32)(unsafe.Add(a, uint32(dw+4)))
	if uint32(aT) < uint32(fd) {
		bf = bn
		goto s
	}
	td = int32(*(*uint16)(unsafe.Add(a, uint32(dw+16))))
	if uint32(td*iK+fd) <= uint32(aT) {
		bf = bn
		goto s
	}
	jq = *(*int64)(unsafe.Add(a, uint32(dw+8)))
	iL = base.B2i32(uint64(jq*base.I64_extend_i32_u(aT-fd)&281474976710655) < uint64(jq))
	goto jX
jY:
	iM = bf
	goto am
cs:
	if dy != 0 {
		av = aj
		bp = s
		iZ = dy
		goto cw
	}
	iN = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if iN != 0 {
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, uint32(s+20)))
	if bo == 0 {
		goto an
	}
	if bo&3 != 0 {
		goto an
	}
	tq = *(*int32)(unsafe.Add(a, uint32(bo)))
	iO = tq & 31
j0:
	switch iO {
	case 0:
		iR = 16930731
		goto ao
	case 1:
		goto j1
	case 2:
		goto j2
	case 3:
		goto j3
	case 4:
		goto j4
	case 5:
		goto j5
	case 6:
		goto j6
	case 7:
		goto j7
	case 8:
		goto j8
	case 9:
		goto j9
	case 10:
		goto ka
	case 11:
		goto kb
	case 12:
		goto kc
	case 13:
		goto kd
	case 14:
		goto ke
	case 15:
		goto kf
	default:
	case 17:
		goto kg
	case 18:
		goto kh
	case 19:
		goto ki
	case 20:
		goto kj
	case 21:
		goto kk
	case 22:
		goto kl
	case 26:
		goto km
	case 28:
		goto kn
	case 29:
		goto ko
	case 30:
		goto kp
	}
	q = 16837796
k:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aj
	tt = *(*int32)(unsafe.Add(a, _consts[29]))
	dz = tt
	dA = d + 16
	ff = iN
	goto ct
ao:
	q = iR
	goto k
kq:
	ts = *(*int32)(unsafe.Add(a, uint32(fe<<2)+uint32(_consts[34])))
	iR = ts
	goto ao
an:
	fe = base.I32_rotl(bo, int32(31))
	if base.B2i32(uint32(fe) <= 5)&(int32(base.Ui32(int32(43))>>(uint(fe)%32))&1) != 0 {
		goto kq
	}
	iO = bo&1 | 20
	goto j0
kc:
	if bo == 0 {
		goto kr
	}
	tr = *(*int32)(unsafe.Add(a, uint32(bo+16)))
	iP = *(*int32)(unsafe.Add(a, uint32(tr&-2)))
	if iP != 0 {
		goto ks
	}
	iQ = 16938631
kt:
	q = iQ
	goto k
ko:
	q = 16931577
	goto k
kp:
	q = 16937203
	goto k
kn:
	q = 16919156
	goto k
km:
	q = 16923628
	goto k
kl:
	q = 16929445
	goto k
kk:
	q = 16926142
	goto k
kj:
	q = 16926368
	goto k
ki:
	q = 16930335
	goto k
kh:
	q = 16929966
	goto k
kg:
	q = 16926732
	goto k
kf:
	q = 16927440
	goto k
ke:
	q = 16915153
	goto k
kd:
	q = 16928200
	goto k
kb:
	q = 16931285
	goto k
ka:
	q = 16926151
	goto k
j9:
	q = 16918129
	goto k
j8:
	q = 16928168
	goto k
j7:
	q = 16914863
	goto k
j6:
	q = 16923311
	goto k
j5:
	q = 16928580
	goto k
j4:
	q = 16918269
	goto k
j3:
	q = 16931208
	goto k
j2:
	q = 16919100
	goto k
j1:
	q = 16918253
	goto k
kr:
	q = 16938631
	goto k
ks:
	iQ = iP
	goto kt
cu:
	iS = 0
	tv = m.G1
	if tv == 2 {
		goto ku
	}
	fg = dz
	fh = 17011502
	b8 = dA
	iT = iS
kv:
	tE = m.G1
	if tE == 2 {
		goto kw
	}
	iU = iS
kx:
	tL = m.G1
	if tL == 0 {
		goto ky
	}
	fj = iT
kz:
	tN = m.G1
	iV = 0
	if base.B2i32(tN == iV)|base.B2i32(iU == iV) != 0 {
		goto kA
	}
	iW = b8
kB:
	tQ = m.G1
	if tQ == 0 {
		goto kC
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	t0 = m.G1
	if t0 == 1 {
		B = dz
		C = dA
		D = ff
		E = az
		F = al
		G = aA
		H = am
		I = an
		J = aB
		K = ao
		L = ap
		N = aq
		O = ar
		P = as
		Q = at
		R = au
		S = 17
		goto n
	}
	iY = iX
	goto cv
ku:
	tw = m.G2
	tx = m.G2
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	*(*int32)(unsafe.Add(a, uint32(tw))) = ty - 16
	tz = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(tz)))
	tA = *(*int32)(unsafe.Add(a, uint32(dB)))
	tB = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	tC = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	tD = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	fg = tA
	fh = tB
	b8 = tC
	iT = tD
	goto kv
kD:
	tR = m.G2
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	*(*int32)(unsafe.Add(a, uint32(tS))) = 0
	tT = m.G2
	tU = m.G2
	tV = *(*int32)(unsafe.Add(a, uint32(tU)))
	*(*int32)(unsafe.Add(a, uint32(tT))) = tV + 4
	tW = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(tW)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = fg
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = fh
	*(*int32)(unsafe.Add(a, uint32(dC)+8)) = b8
	*(*int32)(unsafe.Add(a, uint32(dC)+12)) = fj
	tX = m.G2
	tY = m.G2
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	*(*int32)(unsafe.Add(a, uint32(tX))) = tZ + 16
	iX = 0
	goto ap
kw:
	tF = m.G2
	tG = m.G2
	tH = *(*int32)(unsafe.Add(a, uint32(tG)))
	*(*int32)(unsafe.Add(a, uint32(tF))) = tH - 4
	tI = m.G2
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)))
	iU = tK
	goto kx
ky:
	tM = m.G0
	fi = tM - 16
	m.G0 = fi
	*(*int32)(unsafe.Add(a, uint32(fi)+12)) = b8
	fj = fi
	goto kz
kA:
	m.StepsLeft = c - 1
	tO = Fn12297(m, fg, fh, b8)
	a = m.M
	c = m.StepsLeft
	tP = m.G1
	if tP == 1 {
		goto kD
	}
	iW = tO
	goto kB
kC:
	m.G0 = fj + 16
	iX = iW
	goto ap
cx:
	i0 = *(*int32)(unsafe.Add(a, uint32(bp)))
	i1 = *(*int32)(unsafe.Add(a, uint32(av&-65536)))
	i2 = *(*int32)(unsafe.Add(a, uint32(i1+36)))
	if i0 == i2 {
		goto o
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(bp+24))))
	if i3 != 0 {
		goto o
	}
	b9 = i0
	fk = i3
	bE = i1
	dD = i2
	goto cy
cz:
	i4 = 0
	t4 = m.G1
	if t4 == 2 {
		goto kE
	}
	fl = i4
kF:
	ub = m.G1
	uc = m.G1
	if uc == 2 {
		goto kG
	}
	i5 = i4
kH:
	if base.B2i32(ub == 0)|base.B2i32(i5 == 0) != 0 {
		goto kI
	}
	i6 = fl
kJ:
	ul = m.G1
	if ul == 0 {
		goto kK
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	ux = m.G1
	if ux == 1 {
		B = av
		C = bp
		D = b9
		E = fk
		F = al
		G = bE
		H = am
		I = an
		J = dD
		K = ao
		L = ap
		N = aq
		O = ar
		P = as
		Q = at
		R = au
		S = 18
		goto n
	}
	fm = i8
	goto cA
kE:
	t5 = m.G2
	t6 = m.G2
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)))
	*(*int32)(unsafe.Add(a, uint32(t5))) = t7 - 4
	t8 = m.G2
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	ua = *(*int32)(unsafe.Add(a, uint32(t9)))
	fl = ua
	goto kF
kL:
	un = m.G2
	uo = *(*int32)(unsafe.Add(a, uint32(un)))
	*(*int32)(unsafe.Add(a, uint32(uo))) = 0
	up = m.G2
	uq = m.G2
	ur = *(*int32)(unsafe.Add(a, uint32(uq)))
	i7 = 4
	*(*int32)(unsafe.Add(a, uint32(up))) = ur + i7
	us = m.G2
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	*(*int32)(unsafe.Add(a, uint32(ut))) = fl
	uu = m.G2
	uv = m.G2
	uw = *(*int32)(unsafe.Add(a, uint32(uv)))
	*(*int32)(unsafe.Add(a, uint32(uu))) = uw + i7
	i8 = 0
	goto aq
kG:
	ud = m.G2
	ue = m.G2
	uf = *(*int32)(unsafe.Add(a, uint32(ue)))
	*(*int32)(unsafe.Add(a, uint32(ud))) = uf - 4
	ug = m.G2
	uh = *(*int32)(unsafe.Add(a, uint32(ug)))
	ui = *(*int32)(unsafe.Add(a, uint32(uh)))
	i5 = ui
	goto kH
kI:
	m.StepsLeft = c - 1
	uj = Fn4224(m)
	a = m.M
	c = m.StepsLeft
	uk = m.G1
	if uk == 1 {
		goto kL
	}
	i6 = uj
	goto kJ
kK:
	um = *(*int32)(unsafe.Add(a, uint32(i6+8)))
	i8 = um
	goto aq
cB:
	if av == fm {
		goto o
	}
	vv = *(*int64)(unsafe.Add(a, uint32(bE+8)))
	uz = *(*int32)(unsafe.Add(a, uint32(bE+4)))
	fn = base.I32_wrap_i64(int64(uint64(vv*base.I64_extend_i32_u(av-uz)) >> 48))
	fo = int32(1) << (uint(fn) % 32)
	i9 = bE + int32(uint32(fn)>>5)<<2
	uA = *(*int32)(unsafe.Add(a, uint32(i9+1340)))
	if fo&uA != 0 {
		goto o
	}
	uB = *(*int32)(unsafe.Add(a, uint32(i9+1596)))
	if uB&fo != 0 {
		goto o
	}
	uC = int32(*(*uint8)(unsafe.Add(a, uint32(b9+16))))
	if uC&128 != 0 {
		goto o
	}
	uD = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if uD&1 != 0 {
		goto o
	}
	bq = *(*int32)(unsafe.Add(a, uint32(bp+20)))
	if bq == 0 {
		goto ar
	}
	if bq&3 != 0 {
		goto ar
	}
	uE = *(*int32)(unsafe.Add(a, uint32(bq)))
	ja = uE & 31
kM:
	switch ja {
	case 0:
		jd = 16930731
		goto as
	case 1:
		goto kN
	case 2:
		goto kO
	case 3:
		goto kP
	case 4:
		goto kQ
	case 5:
		goto kR
	case 6:
		goto kS
	case 7:
		goto kT
	case 8:
		goto kU
	case 9:
		goto kV
	case 10:
		goto kW
	case 11:
		goto kX
	case 12:
		goto kY
	case 13:
		goto kZ
	case 14:
		goto k0
	case 15:
		goto k1
	default:
	case 17:
		goto k2
	case 18:
		goto k3
	case 19:
		goto k4
	case 20:
		goto k5
	case 21:
		goto k6
	case 22:
		goto k7
	case 26:
		goto k8
	case 28:
		goto k9
	case 29:
		goto la
	case 30:
		goto lb
	}
	f = 16837796
l:
	if av == 0 {
		goto at
	}
	if av&3 != 0 {
		goto at
	}
	uH = *(*int32)(unsafe.Add(a, uint32(av)))
	je = uH & 31
lc:
	switch je {
	case 0:
		jh = 16930731
		goto au
	case 1:
		goto ld
	case 2:
		goto le
	case 3:
		goto lf
	case 4:
		goto lg
	case 5:
		goto lh
	case 6:
		goto li
	case 7:
		goto lj
	case 8:
		goto lk
	case 9:
		goto ll
	case 10:
		goto lm
	case 11:
		goto ln
	case 12:
		goto lo
	case 13:
		goto lp
	case 14:
		goto lq
	case 15:
		goto lr
	default:
	case 17:
		goto ls
	case 18:
		goto lt
	case 19:
		goto lu
	case 20:
		goto lv
	case 21:
		goto lw
	case 22:
		goto lx
	case 26:
		goto ly
	case 28:
		goto lz
	case 29:
		goto lA
	case 30:
		goto lB
	}
	r = 16837796
m:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dD
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	uK = *(*int32)(unsafe.Add(a, _consts[29]))
	fr = uK
	ji = fo
	jj = f
	jk = fn
	goto cC
as:
	f = jd
	goto l
lC:
	uG = *(*int32)(unsafe.Add(a, uint32(fp<<2)+uint32(_consts[34])))
	jd = uG
	goto as
ar:
	fp = base.I32_rotl(bq, int32(31))
	if base.B2i32(uint32(fp) <= 5)&(int32(base.Ui32(int32(43))>>(uint(fp)%32))&1) != 0 {
		goto lC
	}
	ja = bq&1 | 20
	goto kM
kY:
	if bq == 0 {
		goto lD
	}
	uF = *(*int32)(unsafe.Add(a, uint32(bq+16)))
	jb = *(*int32)(unsafe.Add(a, uint32(uF&-2)))
	if jb != 0 {
		goto lE
	}
	jc = 16938631
lF:
	f = jc
	goto l
la:
	f = 16931577
	goto l
lb:
	f = 16937203
	goto l
k9:
	f = 16919156
	goto l
k8:
	f = 16923628
	goto l
k7:
	f = 16929445
	goto l
k6:
	f = 16926142
	goto l
k5:
	f = 16926368
	goto l
k4:
	f = 16930335
	goto l
k3:
	f = 16929966
	goto l
k2:
	f = 16926732
	goto l
k1:
	f = 16927440
	goto l
k0:
	f = 16915153
	goto l
kZ:
	f = 16928200
	goto l
kX:
	f = 16931285
	goto l
kW:
	f = 16926151
	goto l
kV:
	f = 16918129
	goto l
kU:
	f = 16928168
	goto l
kT:
	f = 16914863
	goto l
kS:
	f = 16923311
	goto l
kR:
	f = 16928580
	goto l
kQ:
	f = 16918269
	goto l
kP:
	f = 16931208
	goto l
kO:
	f = 16919100
	goto l
kN:
	f = 16918253
	goto l
lD:
	f = 16938631
	goto l
lE:
	jc = jb
	goto lF
au:
	r = jh
	goto m
lG:
	uJ = *(*int32)(unsafe.Add(a, uint32(fq<<2)+uint32(_consts[34])))
	jh = uJ
	goto au
at:
	fq = base.I32_rotl(av, int32(31))
	if base.B2i32(uint32(fq) <= 5)&(int32(base.Ui32(int32(43))>>(uint(fq)%32))&1) != 0 {
		goto lG
	}
	je = av&1 | 20
	goto lc
lo:
	if av == 0 {
		goto lH
	}
	uI = *(*int32)(unsafe.Add(a, uint32(av+16)))
	jf = *(*int32)(unsafe.Add(a, uint32(uI&-2)))
	if jf != 0 {
		goto lI
	}
	jg = 16938631
lJ:
	r = jg
	goto m
lA:
	r = 16931577
	goto m
lB:
	r = 16937203
	goto m
lz:
	r = 16919156
	goto m
ly:
	r = 16923628
	goto m
lx:
	r = 16929445
	goto m
lw:
	r = 16926142
	goto m
lv:
	r = 16926368
	goto m
lu:
	r = 16930335
	goto m
lt:
	r = 16929966
	goto m
ls:
	r = 16926732
	goto m
lr:
	r = 16927440
	goto m
lq:
	r = 16915153
	goto m
lp:
	r = 16928200
	goto m
ln:
	r = 16931285
	goto m
lm:
	r = 16926151
	goto m
ll:
	r = 16918129
	goto m
lk:
	r = 16928168
	goto m
lj:
	r = 16914863
	goto m
li:
	r = 16923311
	goto m
lh:
	r = 16928580
	goto m
lg:
	r = 16918269
	goto m
lf:
	r = 16931208
	goto m
le:
	r = 16919100
	goto m
ld:
	r = 16918253
	goto m
lH:
	r = 16938631
	goto m
lI:
	jg = jf
	goto lJ
cD:
	jl = 0
	uM = m.G1
	if uM == 2 {
		goto lK
	}
	fs = fr
	ft = 17011928
	dF = d
	jm = jl
lL:
	uV = m.G1
	if uV == 2 {
		goto lM
	}
	jn = jl
lN:
	u2 = m.G1
	if u2 == 0 {
		goto lO
	}
	fv = jm
lP:
	u4 = m.G1
	jo = 0
	if base.B2i32(u4 == jo)|base.B2i32(jn == jo) != 0 {
		goto lQ
	}
lR:
	u7 = m.G1
	if u7 == 0 {
		goto lS
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	vh = m.G1
	if vh == 1 {
		B = fr
		C = bp
		D = b9
		E = ji
		F = al
		G = jj
		H = am
		I = an
		J = dD
		K = jk
		L = ap
		N = aq
		O = ar
		P = as
		Q = at
		R = au
		S = 19
		goto n
	}
	goto cE
lK:
	uN = m.G2
	uO = m.G2
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	*(*int32)(unsafe.Add(a, uint32(uN))) = uP - 16
	uQ = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(uQ)))
	uR = *(*int32)(unsafe.Add(a, uint32(dE)))
	uS = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	uT = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	uU = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	fs = uR
	ft = uS
	dF = uT
	jm = uU
	goto lL
lT:
	u8 = m.G2
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)))
	*(*int32)(unsafe.Add(a, uint32(u9))) = 0
	va = m.G2
	vb = m.G2
	vc = *(*int32)(unsafe.Add(a, uint32(vb)))
	*(*int32)(unsafe.Add(a, uint32(va))) = vc + 4
	vd = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(vd)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = fs
	*(*int32)(unsafe.Add(a, uint32(dG)+4)) = ft
	*(*int32)(unsafe.Add(a, uint32(dG)+8)) = dF
	*(*int32)(unsafe.Add(a, uint32(dG)+12)) = fv
	ve = m.G2
	vf = m.G2
	vg = *(*int32)(unsafe.Add(a, uint32(vf)))
	*(*int32)(unsafe.Add(a, uint32(ve))) = vg + 16
	goto av
lM:
	uW = m.G2
	uX = m.G2
	uY = *(*int32)(unsafe.Add(a, uint32(uX)))
	*(*int32)(unsafe.Add(a, uint32(uW))) = uY - 4
	uZ = m.G2
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)))
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)))
	jn = u1
	goto lN
lO:
	u3 = m.G0
	fu = u3 - 16
	m.G0 = fu
	*(*int32)(unsafe.Add(a, uint32(fu)+12)) = dF
	fv = fu
	goto lP
lQ:
	m.StepsLeft = c - 1
	u5 = Fn12297(m, fs, ft, dF)
	a = m.M
	c = m.StepsLeft
	u6 = m.G1
	if u6 == 1 {
		goto lT
	}
	goto lR
lS:
	m.G0 = fv + 16
	goto av
cF:
	jp = bp + 8
	vj = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = vj + 1
	goto o
cG:
	m.G0 = d + 224
	goto cH
}
func Fn6765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, eY, eZ, e0, e1, e2, D, e3, e4, e5, e6, e7, e8, e9, fa, fb int32
	var fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, c, N, g, ac int32
	var b0, T, c0, c1, c2, c3, b1, be, b2, c4, aB, an, bf, U, V, W int32
	var X, fo, fp, fq, fr, fs, ft, fu, h, fv, fw, ao, b3, c5, fx, b4 int32
	var b5, bg, bh, f, b6, fy, c6, fz, fA, d, fB, b7, fC, c7, c8, c9 int32
	var b8, b9, fD, fE, da, fF, fG, db, aC, bi, ca, cb, cc, fH, fI, dc int32
	var fJ, e, fK, fL, dd, de, df, dg, dh, fM, fN, fO, di, cd, dj, dk int32
	var dl, fP, dm, fQ, fR, aD, bj, bk, aE, ce, i, fS, dn, fT, fU, aF int32
	var fV, do, dp, fW, dq, fX, bl, bm, bn, bo, bp, fY, fZ, f0, R, f1 int32
	var dr, ds, f2, dt, du, dv, dw, Y, O, aa, P, bq, f3, dx, dy, ap int32
	var aG, f4, f5, f6, f7, f8, br, f9, ga, gb, aH, gc, cf, gd, dz, ge int32
	var cg, gf, gg, aq, dA, gh, dB, gi, ch, gj, gk, dC, bs, bt, aI, aJ int32
	var aK, aL, aM, gl, gm, gn, bu, gp, gq, gr, dD, aN, gs, ci, gt, dE int32
	var cj, ck, dF, gu, aO, gv, gw, bv, gx, cl, cm, dG, dH, dI, dJ, ar int32
	var dK, as, at, au, av, aw, gy, cn, gz, gA, gB, ax, bw, aP, gC, dL int32
	var gD, gE, bx, aQ, by, gF, co, gG, gH, gI, gJ, gK, cp, gL, gM, gN int32
	var cq, dM, cr, gO, gP, gQ, gR, gS, gT, gU, aR, gV, gW, aS, bz, cs int32
	var gX, dN, dO, gY, gZ, aT, g0, aU, g1, ct, cu, g2, dP, g3, g4, ae int32
	var g5, g6, g7, g8, g9, aV, ha, hb, hc, dQ, hd, bA, bB, bC, he, hf int32
	var hg, hh, hi, hj, cv, hk, hl, hm, dR, hn, bD, ho, hp, hq, dS, aW int32
	var ay, E, af, G, H, I, J, K, hr, bE, hs, ht, hu, bF, bG, hv int32
	var dT, hw, hx, aX, hy, dU, dV, dW, dX, dY, hz, dZ, d0, d1, cw, cx int32
	var hA, hB, d2, d3, bH, cy, S, hC, cz, hD, hE, hF, cA, d4, d5, d6 int32
	var hG, d7, cB, hH, d8, d9, hI, cC, hJ, ea, bI, cD, aY, aZ, a0, hK int32
	var hL, hM, ag, hN, bJ, hO, cE, cF, hP, hQ, cG, hR, eb, hS, hT, a1 int32
	var bK, a2, a3, hU, hV, hW, cH, hX, cI, cJ, bL, a4, bM, hY, ec, cK int32
	var hZ, bN, ed, h0, ee, h1, ef, cL, a5, a6, az, ad, a7, a8, h2, h3 int32
	var eg, eh, cM, cN, h4, h5, h6, ei, ej, ah, h7, a9, h8, h9, ia, ib int32
	var ic, id, bO, bP, bQ, ie, ig, ih, ek, el, ai, em, en, Q, aj, ii int32
	var eo, ep, ij, eq, bR, ik, cO, ak, er, es, et, eu, ba, il, ev, ew int32
	var cP, im, cQ, bS, bT, bU, in, io, ip, bV, bW, iq, ex, ir, is, bb int32
	var it, cR, cS, ey, ez, eA, eB, eC, eD, cT, eE, iu, eF, iv, eG, eH int32
	var eI, eJ, cU, cV, al, iw, ix, iy, Z, iz, eK, eL, iA, eM, iB, iC int32
	var cW, iD, iE, bc, eN, iF, eO, iG, cX, iH, cY, am, cZ, iI, iJ, iK int32
	var iL, iM, iN, iO, iP, bX, iQ, iR, iS, iT, iU, iV, iW, iX, eP, eQ int32
	var iY, iZ, eR, i0, i1, i2, i3, i4, i5, eS, i6, i7, i8, i9, ja, eT int32
	var jb, ab, jc, jd, je, aA, bd, jf, jg, jh, bY, bZ, ji, jj, jk, jl int32
	var jm, jn, jo, jp, jq, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, jr, js, jt, ju, jv, jw, F, jx int32
	var jy, jz int32
	var eU, eV, eW, eX int64
	_ = jo
	L = 0
	eY = m.G1
	if eY == 2 {
		goto u
	}
	c = l0
	N = l1
	g = l2
	ac = l3
	b0 = l4
	T = l5
	c0 = L
	c1 = L
	c2 = L
	c3 = L
	b1 = L
	be = L
	b2 = L
	c4 = L
	aB = L
	an = L
	bf = L
	U = L
	V = L
	W = L
	X = L
v:
	fo = m.G1
	if fo == 2 {
		goto w
	}
	h = L
x:
	fv = m.G1
	if fv == 0 {
		goto y
	}
	b5 = c0
	bg = c1
	bh = c2
	f = c3
	b6 = c4
z:
	fy = m.G1
	c6 = 0
	if base.B2i32(fy == c6)|base.B2i32(h == c6) != 0 {
		goto A
	}
	d = b6
B:
	fB = m.G1
	if fB == 0 {
		goto C
	}
	aC = b5
	bi = bg
	ca = bh
	cb = b1
	cc = b2
D:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(h == 1) != 0 {
		goto E
	}
	e = cb
F:
	fK = m.G1
	if fK == 0 {
		goto G
	}
	aD = aC
	bj = bi
	bk = ca
	aE = be
	ce = cc
	i = bf
H:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(h == 2) != 0 {
		goto I
	}
	aF = bj
J:
	fV = m.G1
	if fV == 0 {
		goto K
	}
	bl = aD
	bm = aF
	bn = bk
	bo = ce
	bp = aB
L:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(h == 3) != 0 {
		goto M
	}
	R = bm
N:
	f1 = m.G1
	if f1 == 0 {
		goto O
	}
	Y = bl
	O = bn
	aa = bo
	P = bp
	bq = an
P:
	f3 = m.G1
	if f3 == 0 {
		goto Q
	}
	ap = aE
	aG = bq
R:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(h == 4) != 0 {
		goto S
	}
T:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(h == 5) != 0 {
		goto U
	}
	br = T
V:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(h == 6) != 0 {
		goto W
	}
	aH = aa
X:
	gc = m.G1
	if gc == 0 {
		goto Y
	}
	bs = br
	bt = ap
	aI = aG
	aJ = U
	aK = V
	aL = W
	aM = X
Z:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(h == 7) != 0 {
		goto aa
	}
	bu = bt
ab:
	gp = m.G1
	if gp == 0 {
		goto ac
	}
	dG = N
	dH = bs
ad:
	dI = dG
	dJ = dH
	ar = bu
	dK = aH
	as = aI
	at = aJ
	au = aK
	av = aL
	aw = aM
ae:
	gy = m.G1
	if gy == 0 {
		goto af
	}
	bx = dI
	aQ = dJ
	by = dK
ag:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(h == 8) != 0 {
		goto ah
	}
	bD = bx
ai:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(h == 9) != 0 {
		goto aj
	}
	dS = bD
ak:
	aW = dS
	ay = aQ
	E = ar
	af = by
	G = as
	H = at
	I = au
	J = av
	K = aw
b:
	hr = m.G1
	if hr != 0 {
		goto al
	}
	bE = base.B2i32(O&2114 != 66)
am:
	hs = m.G1
	if hs == 0 {
		goto an
	}
	bF = bE
	bG = ay
ao:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(h == 10) != 0 {
		goto ap
	}
	aX = bF
aq:
	hy = m.G1
	if hy == 0 {
		goto ar
	}
	dW = bG
as:
	dX = aX
	dY = dW
at:
	hz = m.G1
	if hz == 0 {
		goto au
	}
	bH = dX
	cy = dY
	S = af
av:
	hC = m.G1
	if hC == 0 {
		goto aw
	}
	bI = bH
	cD = cy
	aY = Y
	aZ = R
	a0 = O
ax:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(h == 11) != 0 {
		goto ay
	}
	ag = bI
az:
	hN = m.G1
	if hN != 0 {
		goto aA
	}
	bJ = base.B2i32(ag == 0)
aB:
	hO = m.G1
	if hO == 0 {
		goto aC
	}
	cF = bJ
aD:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(h == 12) != 0 {
		goto aE
	}
aF:
	cG = cF
j:
	hR = m.G1
	if hR == 0 {
		goto aG
	}
	a1 = ag
	bK = cG
	a2 = aY
	a3 = aZ
aH:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(h == 13) != 0 {
		goto aI
	}
	cH = a0
aJ:
	hX = m.G1
	if hX == 0 {
		el = a1
		ai = bK
		em = a2
		en = a3
		Q = cH
		aj = P
		goto aK
	}
	cI = a1
	cJ = bK
	bL = a2
	a4 = a3
	bM = cH
k:
	hY = m.G1
	if hY == 0 {
		goto aL
	}
	a5 = cI
	a6 = cJ
	az = bL
	ad = a4
	a7 = bM
	a8 = P
aM:
	h2 = m.G1
	if h2 == 0 {
		goto aN
	}
	cN = a6
aO:
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(h == 14) != 0 {
		goto aP
	}
	ei = a5
aQ:
	ej = cN
	ah = ei
aR:
	h7 = m.G1
	if h7 != 0 {
		goto aS
	}
	a9 = base.B2i32(ah == 0)
aT:
	h8 = m.G1
	if h8 == 0 {
		goto aU
	}
aV:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(h == 15) != 0 {
		goto aW
	}
g:
	ib = m.G1
	if ib == 0 {
		goto aX
	}
	bO = ah
	bP = az
	bQ = ad
aY:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(h == 16) != 0 {
		goto aZ
	}
	ek = a7
a0:
	el = bO
	ai = a9
	em = bP
	en = bQ
	Q = ek
	aj = a8
aK:
	ii = m.G1
	if ii == 0 {
		goto a1
	}
	bS = el
	bT = em
	bU = en
a2:
	in = m.G1
	if in == 0 {
		goto a3
	}
	bV = bS
	bW = g
a4:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(h == 17) != 0 {
		goto a5
	}
	bb = bV
a6:
	it = m.G1
	if it == 0 {
		goto a7
	}
	ez = bW
	eA = bT
	eB = bU
a8:
	eC = bb
	eD = ez
	cT = eA
	eE = eB
a9:
	iu = m.G1
	if iu == 0 {
		goto ba
	}
	cU = eC
	cV = eD
	al = eE
bb:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(h == 18) != 0 {
		goto bc
	}
	Z = cU
bd:
	iz = m.G1
	if iz == 0 {
		goto be
	}
	bc = cV
	eN = cT
bf:
	iF = m.G1
	if iF == 0 {
		goto bg
	}
	am = bc
	cZ = eN
bh:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(h == 19) != 0 {
		goto bi
	}
	ab = cZ
bj:
	jc = m.G1
	if jc == 0 {
		goto bk
	}
bl:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(h == 20) != 0 {
		goto bm
	}
bn:
	aA = am
	bd = ab
c:
	jf = m.G1
	if jf == 0 {
		goto bo
	}
	bY = c
	bZ = bd
bp:
	ji = m.G1
	if ji == 0 {
		goto bq
	}
br:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(h == 21) != 0 {
		goto bs
	}
d:
	jm = m.G1
	if jm == 0 {
		goto bt
	}
bu:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(h == 22) != 0 {
		goto bv
	}
bw:
	jq = m.G1
	if jq == 0 {
		goto bx
	}
by:
	m.StepsLeft = b
	return
u:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 84
	e2 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(D)))
	e4 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	e7 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	e8 = *(*int32)(unsafe.Add(a, uint32(D)+24))
	e9 = *(*int32)(unsafe.Add(a, uint32(D)+28))
	fa = *(*int32)(unsafe.Add(a, uint32(D)+32))
	fb = *(*int32)(unsafe.Add(a, uint32(D)+36))
	fc = *(*int32)(unsafe.Add(a, uint32(D)+40))
	fd = *(*int32)(unsafe.Add(a, uint32(D)+44))
	fe = *(*int32)(unsafe.Add(a, uint32(D)+48))
	ff = *(*int32)(unsafe.Add(a, uint32(D)+52))
	fg = *(*int32)(unsafe.Add(a, uint32(D)+56))
	fh = *(*int32)(unsafe.Add(a, uint32(D)+60))
	fi = *(*int32)(unsafe.Add(a, uint32(D)+64))
	fj = *(*int32)(unsafe.Add(a, uint32(D)+68))
	fk = *(*int32)(unsafe.Add(a, uint32(D)+72))
	fl = *(*int32)(unsafe.Add(a, uint32(D)+76))
	fm = *(*int32)(unsafe.Add(a, uint32(D)+80))
	fn = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c = e3
	N = fn
	g = e4
	ac = e5
	b0 = e6
	T = e7
	c0 = e8
	c1 = e9
	c2 = fa
	c3 = fb
	b1 = fc
	be = fd
	b2 = fe
	c4 = ff
	aB = fg
	an = fh
	bf = fi
	U = fj
	V = fk
	W = fl
	X = fm
	goto v
a:
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(js))) = C
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv + 4
	jw = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(F))) = j
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = b0
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(F)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(F)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(F)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(F)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(F)+56)) = v
	*(*int32)(unsafe.Add(a, uint32(F)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(F)+64)) = x
	*(*int32)(unsafe.Add(a, uint32(F)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(F)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(F)+76)) = A
	*(*int32)(unsafe.Add(a, uint32(F)+80)) = B
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz + 84
	m.StepsLeft = b
	return
w:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	h = fu
	goto x
y:
	fw = m.G0
	ao = fw - 208
	m.G0 = ao
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(ao)+200)) = b3
	*(*int64)(unsafe.Add(a, uint32(ao)+192)) = 0
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	*(*int32)(unsafe.Add(a, uint32(ao)+204)) = ao + 192
	if c5&16 != 0 {
		goto bz
	}
	b4 = b3
bA:
	b5 = b4
	bg = b3
	bh = b4 + 44
	f = ao
	b6 = c5
	goto z
bz:
	fx = *(*int32)(unsafe.Add(a, uint32(c+8)))
	b4 = fx
	goto bA
A:
	m.StepsLeft = b - 1
	fz = Fn6656(m, bh, 36)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		j = c
		k = N
		l = g
		n = T
		o = b5
		p = bg
		q = bh
		r = b1
		s = be
		t = b2
		u = b6
		v = aB
		w = an
		x = bf
		y = U
		z = V
		A = W
		B = X
		C = 0
		goto a
	}
	d = fz
	goto B
C:
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	b7 = c + 8
	fC = *(*int32)(unsafe.Add(a, uint32(b7)))
	c7 = fC + 68
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = c8 + 1
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9
	eU = 4294967295
	*(*int64)(unsafe.Add(a, uint32(d+24))) = eU
	b8 = 16
	*(*int64)(unsafe.Add(a, uint32(d+b8))) = eU
	*(*int32)(unsafe.Add(a, uint32(d+12))) = c8
	b9 = d + 32
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	fE = fD & 192
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(fE)
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	fF = base.B2i32(da&b8 == 0)
	if da&b8 == 0 {
		goto bB
	}
	fG = *(*int32)(unsafe.Add(a, uint32(b7)))
	db = fG
bC:
	aC = b7
	bi = db + 44
	ca = fF
	cb = b9
	cc = c9
	goto D
bB:
	db = bg
	goto bC
E:
	m.StepsLeft = b - 1
	fI = Fn6656(m, bi, 36)
	a = m.M
	b = m.StepsLeft
	dc = 1
	fJ = m.G1
	if fJ == dc {
		j = c
		k = N
		l = g
		n = T
		o = aC
		p = bi
		q = ca
		r = cb
		s = be
		t = cc
		u = d
		v = aB
		w = an
		x = bf
		y = U
		z = V
		A = W
		B = X
		C = dc
		goto a
	}
	e = fI
	goto F
G:
	*(*int64)(unsafe.Add(a, uint32(e))) = 1
	fL = *(*int32)(unsafe.Add(a, uint32(aC)))
	dd = fL + 68
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = de + 1
	eV = 4294967295
	*(*int64)(unsafe.Add(a, uint32(e+24))) = eV
	*(*int64)(unsafe.Add(a, uint32(e+16))) = eV
	df = 12
	*(*int32)(unsafe.Add(a, uint32(e+df))) = de
	dg = 32
	dh = e + dg
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	fN = fM & 192
	*(*uint8)(unsafe.Add(a, uint32(dh))) = uint8(fN)
	fO = *(*int32)(unsafe.Add(a, uint32(aC)))
	di = d + 8
	cd = ac + df
	dj = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dj
	*(*int32)(unsafe.Add(a, uint32(cd))) = d
	dk = 4
	*(*int32)(unsafe.Add(a, uint32(dj+dk))) = d
	dl = fO + dg
	fP = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(dl))) = dm
	fQ = *(*int32)(unsafe.Add(a, uint32(g+dk)))
	fR = *(*int32)(unsafe.Add(a, uint32(g)))
	aD = cd
	bj = fR
	bk = fQ
	aE = dm
	ce = di
	i = fP
	goto H
I:
	dn = 0
	m.StepsLeft = b - 1
	fT = Fn6652(m, c, bj, bk, 8, dn, dn)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		j = c
		k = N
		l = g
		n = T
		o = aD
		p = bj
		q = bk
		r = e
		s = aE
		t = ce
		u = d
		v = aB
		w = an
		x = i
		y = U
		z = V
		A = W
		B = X
		C = 2
		goto a
	}
	aF = fT
	goto J
K:
	do = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aF+8))) = do
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF
	*(*int32)(unsafe.Add(a, uint32(do+4))) = aF
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = dp
	*(*int32)(unsafe.Add(a, uint32(f)+184)) = dp
	fW = *(*int32)(unsafe.Add(a, uint32(N+44)))
	dq = N + 32
	fX = *(*int32)(unsafe.Add(a, uint32(dq)))
	bl = dq
	bm = fX
	bn = fW
	bo = f + 188
	bp = f + 184
	goto L
M:
	m.StepsLeft = b - 1
	fZ = Fn6949(m, bm, bn, bo, bp, c, ac, T, g)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		j = c
		k = N
		l = g
		n = T
		o = bl
		p = bm
		q = bn
		r = e
		s = aE
		t = bo
		u = d
		v = bp
		w = an
		x = i
		y = U
		z = V
		A = W
		B = X
		C = 3
		goto a
	}
	R = fZ
	goto N
O:
	dr = *(*int32)(unsafe.Add(a, uint32(bl)))
	if dr != 0 {
		goto bD
	}
	dt = 0
bE:
	du = *(*int32)(unsafe.Add(a, uint32(f)+188))
	dv = du | 260
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(N+44)))
	Y = dv
	O = du
	aa = dw
	P = dt
	bq = base.B2i32(dw == 0)
	goto P
bD:
	ds = 2
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(dr+ds))))
	dt = int32(uint32(f2&4) >> (uint(ds) % 32))
	goto bE
Q:
	if bq != 0 {
		dI = N
		dJ = T
		ar = aE
		dK = aa
		as = bq
		at = U
		au = V
		av = W
		aw = X
		goto ae
	}
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	dy = base.B2i32(dx != 14)
	if dx != 14 {
		aW = N
		ay = T
		E = 0
		af = aa
		G = dy
		H = U
		I = V
		J = W
		K = X
		goto b
	}
	ap = f - -64
	aG = dy
	goto R
S:
	m.StepsLeft = b - 1
	Fn6697(m, aa, ap, T)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		j = c
		k = N
		l = g
		n = T
		o = Y
		p = R
		q = O
		r = e
		s = ap
		t = aa
		u = d
		v = P
		w = aG
		x = i
		y = U
		z = V
		A = W
		B = X
		C = 4
		goto a
	}
	goto T
U:
	m.StepsLeft = b - 1
	f7 = Fn6733(m, c)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		j = c
		k = N
		l = g
		n = T
		o = Y
		p = R
		q = O
		r = e
		s = ap
		t = aa
		u = d
		v = P
		w = aG
		x = i
		y = U
		z = V
		A = W
		B = X
		C = 5
		goto a
	}
	br = f7
	goto V
W:
	m.StepsLeft = b - 1
	ga = Fn9387(m, br)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		j = c
		k = N
		l = g
		n = br
		o = Y
		p = R
		q = O
		r = e
		s = ap
		t = aa
		u = d
		v = P
		w = aG
		x = i
		y = U
		z = V
		A = W
		B = X
		C = 6
		goto a
	}
	aH = ga
	goto X
Y:
	cf = c + 8
	gd = *(*int32)(unsafe.Add(a, uint32(cf)))
	dz = *(*int32)(unsafe.Add(a, uint32(gd+76)))
	ge = *(*int32)(unsafe.Add(a, uint32(g)))
	cg = *(*int32)(unsafe.Add(a, uint32(c+4)))
	gf = *(*int32)(unsafe.Add(a, uint32(cg+28)))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(cg+84))))
	if gg&64 != 0 {
		ch = 2
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(cg+28)))
	dA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if aq == 0 {
		goto m
	}
	if aq&3 != 0 {
		goto m
	}
	if dA&31 == 5 {
		ch = aq
		goto l
	}
m:
	if dA&8192 != 0 {
		goto bF
	}
	gh = *(*int32)(unsafe.Add(a, uint32(aq+20)))
	dB = gh
bG:
	gi = *(*int32)(unsafe.Add(a, uint32(dB+4)))
	ch = gi
l:
	gj = *(*int32)(unsafe.Add(a, uint32(cf)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj+100)))
	if dz != 0 {
		goto bH
	}
	dC = 0
bI:
	bs = cf
	bt = dC
	aI = ge
	aJ = f - -64
	aK = gf
	aL = ch
	aM = gk
	goto Z
bF:
	dB = aq + 12
	goto bG
bH:
	dC = dz + 1
	goto bI
aa:
	m.StepsLeft = b - 1
	gm = Fn7023(m, aJ, aH, aK, aL, aI, c, bt, 2, aM)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		j = c
		k = N
		l = g
		n = bs
		o = Y
		p = R
		q = O
		r = e
		s = bt
		t = aH
		u = d
		v = P
		w = aI
		x = i
		y = aJ
		z = aK
		A = aL
		B = aM
		C = 7
		goto a
	}
	bu = gm
	goto ab
ac:
	gq = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(gq+32))) = bu
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+160)))
	dD = base.B2i32(gr != 1)
	if dD == 0 {
		goto bJ
	}
	cl = dD
bK:
	cm = *(*int32)(unsafe.Add(a, uint32(N+44)))
	if cm != 0 {
		aW = cm
		ay = cl
		E = bu
		af = aH
		G = aI
		H = aJ
		I = aK
		J = aL
		K = aM
		goto b
	}
	dG = cm
	dH = cl
	goto ad
bJ:
	aN = *(*int32)(unsafe.Add(a, uint32(f)+152))
	gs = m.G0
	ci = gs - 16
	m.G0 = ci
	if aN == 0 {
		goto h
	}
	gt = *(*int32)(unsafe.Add(a, _consts[9]))
	if gt != 0 {
		goto bL
	}
	m.StepsLeft = b - 1
	Fn12592(m, aN)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = ci + 16
	cl = aN
	goto bK
bL:
	dE = *(*int32)(unsafe.Add(a, _consts[8]))
	if dE == 0 {
		goto bM
	}
	aO = dE
bN:
	if aO == 0 {
		bv = aO
		goto e
	}
	gv = *(*int32)(unsafe.Add(a, _consts[14]))
	if gv != 0 {
		bv = aO
		goto e
	}
	gw = *(*int32)(unsafe.Add(a, uint32(aO+328)))
	m.StepsLeft = b - 1
	Fn5620(m, gw, aN)
	a = m.M
	b = m.StepsLeft
	goto h
e:
	m.StepsLeft = b - 1
	gx = Fn5502(m, bv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5620(m, gx, aN)
	a = m.M
	b = m.StepsLeft
	goto h
bM:
	m.StepsLeft = b - 1
	cj = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = cj
	ck = 0
	if cj == ck {
		bv = ck
		goto e
	}
	dF = *(*int32)(unsafe.Add(a, uint32(cj+28)))
	if dF == 0 {
		bv = ck
		goto e
	}
	gu = *(*int32)(unsafe.Add(a, uint32(dF+12)))
	aO = gu
	goto bN
af:
	cn = *(*int32)(unsafe.Add(a, uint32(c+4)))
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(cn+86))))
	if gz&32 != 0 {
		goto bO
	}
	ax = cn
bP:
	eW = *(*int64)(unsafe.Add(a, uint32(ax+16)))
	if eW&1 == 0 {
		goto bQ
	}
	bw = ax + 17
bR:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(bw))))
	if aP&4096 != 0 {
		aW = ax
		ay = bw
		E = ar
		af = aP
		G = as
		H = at
		I = au
		J = av
		K = aw
		goto b
	}
	gC = aP | 4096
	*(*uint16)(unsafe.Add(a, uint32(bw))) = uint16(gC)
	dL = *(*int32)(unsafe.Add(a, _consts[9]))
	gD = *(*int32)(unsafe.Add(a, _consts[36]))
	if int32(uint32(gD)>>4)&1 == 0 {
		aW = ax
		ay = dL
		E = ar
		af = aP
		G = as
		H = at
		I = au
		J = av
		K = aw
		goto b
	}
	gE = *(*int32)(unsafe.Add(a, uint32(ax+32)))
	bx = gE
	aQ = dL + 692
	by = aP
	goto ag
bO:
	gA = *(*int32)(unsafe.Add(a, uint32(cn+108)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA+4)))
	ax = gB
	goto bP
bQ:
	bw = base.I32_wrap_i64(eW)
	goto bR
ah:
	co = 0
	gG = m.G1
	if gG == 2 {
		goto bS
	}
	cq = bx
	dM = co
	cr = co
bT:
	gO = m.G1
	if gO == 2 {
		goto bU
	}
	aR = co
bV:
	gV = m.G1
	if gV == 0 {
		goto bW
	}
	bz = cq
	cs = dM
bX:
	gX = m.G1
	dN = 0
	if base.B2i32(gX == dN)|base.B2i32(aR == dN) != 0 {
		goto bY
	}
	aT = bz
bZ:
	g0 = m.G1
	if g0 != 0 {
		goto b0
	}
	aU = base.B2i32(aT&1 == 0)
b1:
	g1 = m.G1
	if g1 == 0 {
		goto b2
	}
	cu = aT
b3:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(aR == 1) != 0 {
		goto b4
	}
b5:
	g4 = m.G1
	if g4 == 0 {
		goto b6
	}
	ae = cu
b7:
	g5 = m.G1
	if g5 == 0 {
		goto b8
	}
b9:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(aR == 2) != 0 {
		goto ca
	}
cb:
	g9 = m.G1
	if g9 == 0 {
		goto cc
	}
	aV = ae
n:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(aR == 3) != 0 {
		goto cd
	}
	dQ = aV
ce:
	hd = m.G1
	if hd == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hn = m.G1
	if hn == 1 {
		j = c
		k = bx
		l = g
		n = aQ
		o = Y
		p = R
		q = O
		r = e
		s = ar
		t = by
		u = d
		v = P
		w = as
		x = i
		y = at
		z = au
		A = av
		B = aw
		C = 8
		goto a
	}
	bD = dR
	goto ai
bS:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 12
	gK = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = *(*int32)(unsafe.Add(a, uint32(cp)))
	gM = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	gN = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	cq = gL
	dM = gN
	cr = gM
	goto bT
f:
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = bC
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 4
	hj = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = bA
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = cs
	*(*int32)(unsafe.Add(a, uint32(cv)+8)) = bB
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 12
	dR = 0
	goto o
bU:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 4
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	aR = gU
	goto bV
bW:
	gW = m.G0
	aS = gW - 16
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = cq
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = 0
	bz = aS + 8 | 1
	cs = aS
	goto bX
bY:
	dO = 0
	m.StepsLeft = b - 1
	gY = Fn9366(m, 20082984, bz, dO)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		bA = bz
		bB = cr
		bC = dO
		goto f
	}
	aT = gY
	goto bZ
b0:
	aU = cr
	goto b1
b2:
	if aU != 0 {
		ae = aT
		goto b7
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aT&-2)))
	if ct&255 == 14 {
		aV = ct
		goto n
	}
	cu = ct
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn4989(m, 16847765, 0)
	a = m.M
	b = m.StepsLeft
	dP = 1
	g3 = m.G1
	if g3 == dP {
		bA = cu
		bB = aU
		bC = dP
		goto f
	}
	goto b5
b6:
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	if ae == 0 {
		goto p
	}
	if ae&2 != 0 {
		goto p
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if g6&31 == 20 {
		aV = ae
		goto n
	}
p:
	goto b9
ca:
	m.StepsLeft = b - 1
	Fn4989(m, 16847765, 0)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		bA = ae
		bB = aU
		bC = 2
		goto f
	}
	goto cb
cc:
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	m.StepsLeft = b - 1
	hb = Fn9850(m, aV)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		bA = aV
		bB = aU
		bC = 3
		goto f
	}
	dQ = hb
	goto ce
cf:
	m.G0 = cs + 16
	dR = dQ
	goto o
aj:
	m.StepsLeft = b - 1
	hp = Fn9347(m, aQ, bD)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		j = c
		k = bD
		l = g
		n = aQ
		o = Y
		p = R
		q = O
		r = e
		s = ar
		t = by
		u = d
		v = P
		w = as
		x = i
		y = at
		z = au
		A = av
		B = aw
		C = 9
		goto a
	}
	dS = hp
	goto ak
al:
	bE = aW
	goto am
an:
	if bE != 0 {
		dX = bE
		dY = ay
		goto at
	}
	ht = *(*int32)(unsafe.Add(a, uint32(g+4)))
	hu = *(*int32)(unsafe.Add(a, uint32(g)))
	bF = hu
	bG = ht
	goto ao
ap:
	dT = 0
	m.StepsLeft = b - 1
	hw = Fn6652(m, c, bF, bG, 54, dT, dT)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		j = c
		k = bF
		l = g
		n = bG
		o = Y
		p = R
		q = O
		r = e
		s = E
		t = af
		u = d
		v = P
		w = G
		x = i
		y = H
		z = I
		A = J
		B = K
		C = 10
		goto a
	}
	aX = hw
	goto aq
ar:
	dU = *(*int32)(unsafe.Add(a, uint32(f)+204))
	*(*int32)(unsafe.Add(a, uint32(aX+8))) = dU
	dV = dU + 4
	*(*int32)(unsafe.Add(a, uint32(dV))) = aX
	*(*int32)(unsafe.Add(a, uint32(f)+204)) = aX
	dW = dV
	goto as
au:
	dZ = *(*int32)(unsafe.Add(a, uint32(f)+196))
	d0 = 0
	d1 = base.B2i32(dZ == d0)
	if d1 == d0 {
		goto cg
	}
	d2 = d1
	d3 = af
ch:
	bH = base.B2i32(P == 0)
	cy = d2
	S = d3
	goto av
cg:
	cw = ac + 12
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx+4))) = dZ
	hA = *(*int32)(unsafe.Add(a, uint32(f)+204))
	*(*int32)(unsafe.Add(a, uint32(cw))) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(f)+196))
	*(*int32)(unsafe.Add(a, uint32(hB+8))) = cx
	d2 = cw
	d3 = cx
	goto ch
aw:
	if bH != 0 {
		cI = bH
		cJ = cy
		bL = Y
		a4 = R
		bM = O
		goto k
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c+4)))
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(cz+86))))
	if hD&32 != 0 {
		goto ci
	}
	cA = cz
cj:
	eX = *(*int64)(unsafe.Add(a, uint32(cA+16)))
	d4 = base.I32_wrap_i64(eX)
	if eX&1 == 0 {
		goto ck
	}
	d5 = cA + 17
cl:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5)+1)))
	hG = base.B2i32(d6&32 == 0)
	if d6&32 == 0 {
		cI = hG
		cJ = d4
		bL = Y
		a4 = R
		bM = O
		goto k
	}
	d7 = O | 8452
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = d7
	cB = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if cB != 0 {
		goto cm
	}
	d8 = d7
	d9 = R
cn:
	hI = *(*int32)(unsafe.Add(a, uint32(c+8)))
	cC = hI + 96
	hJ = *(*int32)(unsafe.Add(a, uint32(cC)))
	ea = hJ + 1
	*(*int32)(unsafe.Add(a, uint32(cC))) = ea
	bI = d8
	cD = ea
	aY = cB
	aZ = d9
	a0 = cC
	goto ax
ci:
	hE = *(*int32)(unsafe.Add(a, uint32(cz+108)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE+4)))
	cA = hF
	goto cj
ck:
	d5 = d4
	goto cl
cm:
	hH = *(*int32)(unsafe.Add(a, uint32(cB)))
	d8 = O | 8484
	d9 = R + hH
	goto cn
ay:
	m.StepsLeft = b - 1
	hL = Fn10808(m, 0, bI, aZ, aY)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		j = c
		k = bI
		l = g
		n = cD
		o = aY
		p = aZ
		q = a0
		r = e
		s = E
		t = S
		u = d
		v = P
		w = G
		x = i
		y = H
		z = I
		A = J
		B = K
		C = 11
		goto a
	}
	ag = hL
	goto az
aA:
	bJ = cD
	goto aB
aC:
	if bJ != 0 {
		cG = bJ
		goto j
	}
	cE = ag & 3
	if cE != 0 {
		cG = cE
		goto j
	}
	cF = cE
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn5526(m, c, ag)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		j = c
		k = ag
		l = g
		n = cF
		o = aY
		p = aZ
		q = a0
		r = e
		s = E
		t = S
		u = d
		v = P
		w = G
		x = i
		y = H
		z = I
		A = J
		B = K
		C = 12
		goto a
	}
	goto aF
aG:
	eb = g + 4
	hS = *(*int32)(unsafe.Add(a, uint32(eb)))
	hT = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ag
	a1 = f + 48
	bK = eb
	a2 = hS
	a3 = hT
	goto aH
aI:
	m.StepsLeft = b - 1
	hV = Fn6655(m, c, a3, a2, 79, 2, a1)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		j = c
		k = a1
		l = g
		n = bK
		o = a2
		p = a3
		q = a0
		r = e
		s = E
		t = S
		u = d
		v = P
		w = G
		x = i
		y = H
		z = I
		A = J
		B = K
		C = 13
		goto a
	}
	cH = hV
	goto aJ
aL:
	ec = base.B2i32(E != 0)
	cK = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if cK != 0 {
		goto co
	}
	bN = bL
	ed = a4
cp:
	h0 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ee = h0 + 96
	h1 = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = h1 + 1
	ef = ec | bN&8291
	if ef != 0 {
		goto cq
	}
	cL = bN | 16
cr:
	a5 = cK
	a6 = base.B2i32(8191 < uint32(cL))
	az = cL
	ad = ed
	a7 = ef
	a8 = ec
	goto aM
co:
	hZ = *(*int32)(unsafe.Add(a, uint32(cK)))
	bN = bM | 292
	ed = a4 + hZ
	goto cp
cq:
	cL = bN
	goto cr
aN:
	if a6 != 0 {
		cM = a6
		goto i
	}
	if a5 != 0 {
		cM = a6
		goto i
	}
	h3 = base.B2i32(7 < uint32(ad))
	if 7 < uint32(ad) {
		cM = h3
		goto i
	}
	eg = 1
	eh = ad << (uint(eg) % 32)
	ej = eh
	ah = eh | az<<4 | eg
	goto aR
i:
	cN = cM
	goto aO
aP:
	m.StepsLeft = b - 1
	h5 = Fn10808(m, 0, az, ad, a5)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == 1 {
		j = c
		k = a5
		l = g
		n = cN
		o = az
		p = ad
		q = a7
		r = e
		s = E
		t = S
		u = d
		v = a8
		w = G
		x = i
		y = H
		z = I
		A = J
		B = K
		C = 14
		goto a
	}
	ei = h5
	goto aQ
aS:
	a9 = ej
	goto aT
aU:
	if a9 != 0 {
		goto g
	}
	if ah&3 != 0 {
		goto g
	}
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn5526(m, c, ah)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		j = c
		k = ah
		l = g
		n = a9
		o = az
		p = ad
		q = a7
		r = e
		s = E
		t = S
		u = d
		v = a8
		w = G
		x = i
		y = H
		z = I
		A = J
		B = K
		C = 15
		goto a
	}
	goto g
aX:
	ic = *(*int32)(unsafe.Add(a, uint32(g+4)))
	id = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ah
	bO = f + 32
	bP = ic
	bQ = id
	goto aY
aZ:
	m.StepsLeft = b - 1
	ig = Fn6655(m, c, bQ, bP, 78, 2, bO)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		j = c
		k = bO
		l = g
		n = a9
		o = bP
		p = bQ
		q = a7
		r = e
		s = E
		t = S
		u = d
		v = a8
		w = G
		x = i
		y = H
		z = I
		A = J
		B = K
		C = 16
		goto a
	}
	ek = ig
	goto a0
a1:
	eo = ac + 12
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = ep
	*(*int32)(unsafe.Add(a, uint32(eo))) = Q
	*(*int32)(unsafe.Add(a, uint32(ep+4))) = Q
	ij = *(*int32)(unsafe.Add(a, uint32(Q)))
	if ij == 2 {
		cO = Q
		goto q
	}
	eq = Q
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(eq+8)))
	if bR == 0 {
		goto ct
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bR)))
	if ik&-2 != 2 {
		eq = bR
		goto cs
	}
	cO = bR
q:
	ak = cO
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	es = er - 68
	if int32(1)<<(uint(es)%32)&3073 != 0 {
		goto cu
	}
	et = 0
cv:
	if et != 0 {
		goto s
	}
	if er == 25 {
		goto s
	}
	eu = ak
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(eu+8)))
	if ba == 0 {
		ak = ba
		goto r
	}
	il = *(*int32)(unsafe.Add(a, uint32(ba)))
	if il&-2 != 2 {
		eu = ba
		goto cw
	}
	ak = ba
	goto r
ct:
	cO = 0
	goto q
cx:
	ev = 4
	ew = e + ev
	cP = ak + ev
	im = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = im
	*(*int32)(unsafe.Add(a, uint32(cP))) = e
	*(*int32)(unsafe.Add(a, uint32(e+8))) = ak
	cQ = *(*int32)(unsafe.Add(a, uint32(ew)))
	if cQ != 0 {
		goto cy
	}
cz:
	if ak == Q {
		goto cA
	}
cB:
	bS = base.B2i32(b0 == 0)
	bT = cQ
	bU = cP
	goto a2
s:
	goto cx
cu:
	et = base.B2i32(uint32(es) <= 11)
	goto cv
cy:
	*(*int32)(unsafe.Add(a, uint32(cQ+8))) = e
	goto cz
cA:
	*(*int32)(unsafe.Add(a, uint32(ac+12))) = e
	goto cB
a3:
	if bS != 0 {
		eC = bS
		eD = g
		cT = bT
		eE = bU
		goto a9
	}
	io = *(*int32)(unsafe.Add(a, uint32(g)))
	ip = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bV = io
	bW = ip
	goto a4
a5:
	ex = 0
	m.StepsLeft = b - 1
	ir = Fn6652(m, c, bV, bW, 9, ex, ex)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		j = c
		k = bV
		l = bW
		n = ai
		o = bT
		p = bU
		q = Q
		r = e
		s = E
		t = S
		u = d
		v = aj
		w = G
		x = i
		y = H
		z = I
		A = J
		B = K
		C = 17
		goto a
	}
	bb = ir
	goto a6
a7:
	cR = ac + 12
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(bb+8))) = cS
	*(*int32)(unsafe.Add(a, uint32(cR))) = bb
	ey = cS + 4
	*(*int32)(unsafe.Add(a, uint32(ey))) = bb
	ez = ey
	eA = cR
	eB = cS
	goto a8
ba:
	eF = c + 8
	iv = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(iv+32))) = i
	eG = f + 16
	eH = 1
	eI = e | eH
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = eI
	eJ = d | eH
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = eJ
	*(*int32)(unsafe.Add(a, uint32(f))) = 9
	cU = eJ
	cV = eG
	al = eF
	goto bb
bc:
	m.StepsLeft = b - 1
	ix = Fn3889(m, 5, f)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		j = c
		k = cU
		l = cV
		n = ai
		o = cT
		p = al
		q = Q
		r = e
		s = E
		t = S
		u = d
		v = aj
		w = G
		x = i
		y = H
		z = I
		A = J
		B = K
		C = 18
		goto a
	}
	Z = ix
	goto bd
be:
	eK = 28
	eL = d + eK
	iA = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = iA + 1
	eM = d + 32
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(eM))))
	iC = iB | 8
	*(*uint8)(unsafe.Add(a, uint32(eM))) = uint8(iC)
	cW = e + eK
	iD = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = iD + 2
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bc = iE & 16
	eN = cW
	goto bf
bg:
	if bc == 0 {
		goto cC
	}
	cX = *(*int32)(unsafe.Add(a, uint32(al)))
	iH = *(*int32)(unsafe.Add(a, uint32(cX+4)))
	if iH != 2 {
		aA = bc
		bd = cX
		goto c
	}
	cY = cX
cD:
	am = cY + 4
	cZ = cY
	goto bh
cC:
	eO = 0
	iG = *(*int32)(unsafe.Add(a, 4))
	if iG == 2 {
		cY = eO
		goto cD
	}
	aA = bc
	bd = eO
	goto c
bi:
	iJ = m.G1
	if iJ == 2 {
		goto cE
	}
	bX = 3
cF:
	iQ = m.G1
	iR = m.G1
	if iR == 2 {
		goto cG
	}
	eP = 0
cH:
	if base.B2i32(iQ == 0)|base.B2i32(eP == 0) != 0 {
		goto cI
	}
	eR = bX
cJ:
	i0 = m.G1
	if i0 == 0 {
		goto cK
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jb = m.G1
	if jb == 1 {
		j = c
		k = Z
		l = am
		n = ai
		o = cZ
		p = al
		q = Q
		r = e
		s = E
		t = S
		u = d
		v = aj
		w = G
		x = i
		y = H
		z = I
		A = J
		B = K
		C = 19
		goto a
	}
	ab = eT
	goto bj
cE:
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM - 4
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	bX = iP
	goto cF
cL:
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = eQ
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	eS = 4
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 + eS
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = bX
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + eS
	eT = 0
	goto t
cG:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 4
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	eP = iX
	goto cH
cI:
	eQ = 0
	m.StepsLeft = b - 1
	iY = Fn3887(m, eQ, bX)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		goto cL
	}
	eR = iY
	goto cJ
cK:
	eT = eR
	goto t
bk:
	*(*int32)(unsafe.Add(a, uint32(am))) = ab
	if ab == 0 {
		aA = am
		bd = ab
		goto c
	}
	if ab&3 != 0 {
		aA = am
		bd = ab
		goto c
	}
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn5526(m, c, ab)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		j = c
		k = Z
		l = am
		n = ai
		o = ab
		p = al
		q = Q
		r = e
		s = E
		t = S
		u = d
		v = aj
		w = G
		x = i
		y = H
		z = I
		A = J
		B = K
		C = 20
		goto a
	}
	goto bn
bo:
	jg = *(*int32)(unsafe.Add(a, uint32(c+8)))
	jh = *(*int32)(unsafe.Add(a, uint32(jg+4)))
	bY = base.B2i32(Z == 0)
	bZ = jh
	goto bp
bq:
	if bY != 0 {
		goto d
	}
	if Z&3 != 0 {
		goto d
	}
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	if jj&8 != 0 {
		goto d
	}
	goto br
bs:
	m.StepsLeft = b - 1
	Fn10463(m, Z)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		j = bY
		k = Z
		l = aA
		n = ai
		o = bZ
		p = al
		q = Q
		r = e
		s = E
		t = S
		u = d
		v = aj
		w = G
		x = i
		y = H
		z = I
		A = J
		B = K
		C = 21
		goto a
	}
	goto d
bt:
	*(*int32)(unsafe.Add(a, uint32(Z+4))) = 0
	goto bu
bv:
	m.StepsLeft = b - 1
	jo = Fn3907(m, bZ, Z)
	a = m.M
	b = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		j = bY
		k = Z
		l = aA
		n = ai
		o = bZ
		p = al
		q = Q
		r = e
		s = E
		t = S
		u = d
		v = aj
		w = G
		x = i
		y = H
		z = I
		A = J
		B = K
		C = 22
		goto a
	}
	goto bw
bx:
	m.G0 = f + 208
	goto by
}
func Fn6826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, f7, f8, f9, ga, gb, A, gc, gd, ge, gf, gg, gh, gi, gj, gk int32
	var gl, gm, gn, gp, e, aa, ab, as, bh, dM, dN, dO, dP, ac, ad, ae int32
	var af, gq, gr, gs, gt, gu, gv, gw, g, gx, gy, dQ, dR, dS, bi, P int32
	var U, u, gz, dT, gA, bj, bk, bl, bm, gB, dU, dV, gC, gD, at, gE int32
	var dW, dX, bn, bo, bp, ag, gF, cq, gG, gH, gI, gJ, gK, dY, gL, gM int32
	var dZ, d0, gN, gO, gP, gQ, gR, gS, gT, d1, gU, gV, d2, gW, bq, au int32
	var gX, gY, d3, gZ, g0, g1, g2, g3, g4, g5, g6, g7, d4, g8, g9, ha int32
	var d5, d6, hb, cr, hc, br, hd, ah, he, hf, hg, hh, hi, J, hj, hk int32
	var hl, hm, hn, ho, hp, hq, hr, av, bs, cs, aw, d7, d8, d9, ea, eb int32
	var hs, ht, hu, hv, hw, hx, hy, bt, hz, hA, ct, ec, hB, cu, hC, ed int32
	var cv, cw, bu, cx, cy, hD, ee, ef, hE, hF, Q, hG, hH, bv, hI, hJ int32
	var eg, hK, hL, hM, hN, hO, hP, hQ, cz, cA, cB, hR, hS, hT, hU, hV int32
	var hW, K, hX, hY, hZ, h0, h1, c, cC, ax, cD, eh, h2, h3, bw, ei int32
	var ay, ej, ek, h4, el, az, aA, h5, em, h6, h7, h8, en, cE, h9, cF int32
	var eo, ia, bx, ep, eq, ib, er, es, d, f, w, G, z, cG, cH, y int32
	var aB, D, ic, id, ie, cI, by, ig, ih, ii, et, ij, eu, ev, cJ, cK int32
	var ik, il, im, in, io, ew, ex, ey, cL, bz, L, cM, bA, ip, ez, cN int32
	var iq, ir, is, it, iu, iv, iw, ix, bB, iy, iz, iA, iB, iC, iD, iE int32
	var iF, eA, eB, iG, iH, eC, iI, iJ, iK, iL, iM, iN, eD, iO, iP, iQ int32
	var iR, iS, eE, iT, v, iU, iV, bC, eF, ai, aC, eG, iW, iX, bD, iY int32
	var iZ, i0, bE, i1, i2, i3, cO, i4, eH, cP, eI, eJ, N, eK, eL, i5 int32
	var aD, H, i6, i7, cQ, cR, i8, i9, aE, ja, jb, jc, jd, je, jf, jg int32
	var jh, bF, ji, jj, jk, jl, jm, jn, jo, jp, eM, jq, jr, js, jt, ju int32
	var jv, jw, eN, jx, jy, jz, jA, jB, eO, jC, eP, jD, bG, jE, jF, jG int32
	var cS, eQ, bH, bI, bJ, aF, jH, eR, jI, jJ, aj, jK, cT, eS, bK, cU int32
	var cV, aG, jL, jM, jN, jO, aH, bL, aI, jP, eT, jQ, jR, cW, jS, cX int32
	var cY, aJ, eU, cZ, c0, c1, jT, eV, eW, c2, c3, c4, c5, c6, c7, c8 int32
	var x, F, V, aK, eX, E, eY, eZ, jU, e0, jV, jW, R, B, bM, jX int32
	var e1, jY, jZ, c9, e2, bN, S, j0, j1, j2, aL, bO, aM, j3, e3, j4 int32
	var j5, da, j6, bP, e4, db, j7, j8, dc, j9, ka, bQ, aN, W, X, kb int32
	var aO, kc, e5, kd, ke, dd, kf, e6, bR, kg, bS, kh, e7, ki, kj, e8 int32
	var de, ak, df, dg, kk, dh, di, e9, fa, fb, fc, bT, fd, bU, aP, kl int32
	var fe, km, dj, bV, kn, ko, ff, fg, kp, fh, kq, fi, fj, dk, bW, kr int32
	var fk, fl, ks, kt, al, ku, fm, fn, dl, fo, dm, bX, kv, kw, kx, fp int32
	var fq, dn, do, dp, ky, kz, kA, bY, bZ, kB, fr, kC, kD, aQ, kE, fs int32
	var ft, aR, dq, aS, aT, aU, aV, b0, kF, kG, fu, kH, kI, fv, b1, kJ int32
	var fw, kK, kL, am, kM, fx, fy, fz, aW, aX, aY, aZ, an, a0, a1, kN int32
	var kO, kP, fA, a2, fB, b2, b3, dr, ds, b4, kQ, fC, b5, b6, kR, kS int32
	var kT, dt, fD, b7, b8, b9, ca, kU, fE, kV, kW, a3, kX, du, fF, fG int32
	var fH, fI, fJ, dv, dw, dx, kY, fK, dy, fL, fM, a4, cb, ao, dz, dA int32
	var a5, a6, a7, kZ, fN, dB, k0, k1, cc, a8, dC, ap, aq, k2, cd, ce int32
	var k3, fO, k4, k5, a9, k6, fP, fQ, fR, cf, cg, k7, ch, k8, fS, k9 int32
	var la, ba, lb, fT, fU, Y, bb, dD, dE, ar, dF, bc, bd, lc, ld, le int32
	var ci, cj, ck, lf, fV, lg, lh, be, li, dG, lj, lk, cl, cm, dH, ll int32
	var fW, lm, ln, fX, cn, bf, fY, T, Z, fZ, bg, co, lo, dI, f0, dJ int32
	var dK, lp, lq, lr, ls, lt, lu, lv, lw, cp, lx, ly, lz, lA, lB, lC int32
	var lD, lE, f1, lF, lG, lH, lI, lJ, lK, lL, f2, lM, lN, lO, lP, lQ int32
	var f3, lR, f4, lS, dL, lT, lU, lV, lW, f5, lX, f6, O, lY, h, i int32
	var j, k, l, n, o, p, q, r, s, t, lZ, l5, l6, l7, l8, l9 int32
	var C, ma, mb, mc int32
	I = 0
	f7 = m.G1
	if f7 == 2 {
		goto t
	}
	e = l0
	aa = l1
	ab = l2
	as = l3
	bh = l4
	dM = I
	dN = I
	dO = I
	dP = I
	ac = I
	ad = I
	ae = I
	af = I
u:
	gq = m.G1
	if gq == 2 {
		goto v
	}
	g = I
w:
	gx = m.G1
	if gx == 0 {
		goto x
	}
	bi = dM
	P = dN
	U = dO
	u = dP
y:
	gz = m.G1
	if gz == 0 {
		goto z
	}
	bj = ab
	bk = as
	bl = bh
	bm = bi
A:
	gB = m.G1
	dU = 0
	if base.B2i32(gB == dU)|base.B2i32(g == dU) != 0 {
		goto B
	}
	at = bk
C:
	gE = m.G1
	if gE == 0 {
		goto D
	}
	bn = bj
	bo = at
	bp = bl
	ag = bm
E:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(g == 1) != 0 {
		goto F
	}
	cr = aa
G:
	hc = m.G1
	if hc == 0 {
		goto H
	}
	br = cr
I:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(g == 2) != 0 {
		goto J
	}
K:
	h1 = m.G1
	if h1 == 0 {
		goto L
	}
	c = br
	cC = bn
	ax = bo
	cD = bp
	eh = ag
M:
	h2 = m.G1
	h3 = m.G1
	if h3 != 0 {
		goto N
	}
	bw = base.B2i32(ax == 0)
O:
	if bw != 0 {
		goto P
	}
	ei = 1
Q:
	if ei != 0 {
		goto R
	}
	bx = cC
	ep = cD
	eq = bw
S:
	ib = m.G1
	if ib == 0 {
		goto T
	}
	er = ax
	es = U
	d = ad
	f = af
U:
	w = bx
	G = er
	z = ep
	cG = eq
	cH = P
	y = es
	aB = ac
	D = ae
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ic = m.G1
	if ic == 0 {
		goto V
	}
	cI = cG
	by = cH
W:
	ig = m.G1
	if ig == 0 {
		goto X
	}
	L = cI
	cM = by
	bA = aB
Y:
	ip = m.G1
	if ip|cM == 0 {
		goto Z
	}
	cN = cM
aa:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(g == 4) != 0 {
		goto ab
	}
	v = cN
ac:
	iU = m.G1
	iV = m.G1
	if iV != 0 {
		goto ad
	}
	bC = base.B2i32(L == 0)
ae:
	if bC != 0 {
		goto af
	}
	eF = 1
ag:
	if eF != 0 {
		goto ah
	}
	N = G
	eK = L
	eL = bC
ai:
	i5 = m.G1
	if i5 == 0 {
		goto aj
	}
	aD = eK
	H = eL
ak:
	i6 = m.G1
	if i6 == 0 {
		goto al
	}
	cR = aD
am:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(g == 7) != 0 {
		goto an
	}
ao:
	aE = cR
c:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(g == 8) != 0 {
		goto ap
	}
	eP = aE
aq:
	jD = m.G1
	if jD != 0 {
		goto ar
	}
	bG = base.B2i32(y == 0)
as:
	jE = m.G1
	if jE == 0 {
		goto at
	}
	bH = z
	bI = bG
	bJ = y
	aF = D
au:
	jH = m.G1
	if base.B2i32(jH == 0)|base.B2i32(g == 9) != 0 {
		goto av
	}
	aj = bI
aw:
	jK = m.G1
	if jK == 0 {
		goto ax
	}
	bK = bH
	cU = aj
	cV = bJ
	aG = aF
ay:
	jL = m.G1
	if jL == 0 {
		goto az
	}
	aH = bK
	bL = cU
	aI = cV
aA:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(g == 10) != 0 {
		goto aB
	}
	cW = bL
aC:
	jS = m.G1
	if jS == 0 {
		cn = w
		bf = N
		fY = aH
		T = cW
		Z = v
		fZ = aI
		bg = H
		co = aG
		goto aD
	}
	cX = N
	cY = aH
	aJ = cW
	eU = v
	cZ = aI
	c0 = H
	c1 = aG
aE:
	jT = m.G1
	if jT == 0 {
		goto aF
	}
	eW = eU
aG:
	c2 = cX
	c3 = cY
	c4 = aJ
	c5 = eW
	c6 = cZ
	c7 = c0
	c8 = c1
j:
	x = w
	F = c2
	V = c3
	aK = c4
	eX = c5
	E = c6
	eY = c7
	eZ = c8
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jU = m.G1
	if jU == 0 {
		goto aI
	}
	R = eX
	B = eY
	bM = eZ
aJ:
	jX = m.G1
	if jX == 0 {
		goto aK
	}
	bN = aK
	S = bM
aL:
	j0 = m.G1
	if j0 == 0 {
		goto aM
	}
	aL = V
	bO = bN
	aM = R
aN:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(g == 11) != 0 {
		goto aO
	}
	da = bO
aP:
	j6 = m.G1
	if j6 == 0 {
		de = aL
		ak = da
		df = aM
		dg = E
		goto k
	}
	bP = aL
	e4 = da
	db = aM
aQ:
	j7 = m.G1
	if j7 == 0 {
		goto aR
	}
	bQ = bP
	aN = e4
	W = db
	X = E
aS:
	kb = m.G1
	if kb == 0 {
		goto aT
	}
	aO = bQ
aU:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(g == 12) != 0 {
		goto aV
	}
	dd = aN
aW:
	kf = m.G1
	if kf == 0 {
		de = aO
		ak = dd
		df = W
		dg = X
		goto k
	}
	e6 = aO
	bR = dd
aX:
	kg = m.G1
	if kg == 0 {
		goto aY
	}
	bS = e6
aZ:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(g == 13) != 0 {
		goto a0
	}
	e8 = bR
a1:
	de = bS
	ak = e8
	df = W
	dg = X
k:
	kk = m.G1
	if kk == 0 {
		goto a2
	}
	fa = de
	fb = df
	fc = dg
a3:
	bT = fa
	fd = ak
	bU = fb
	aP = fc
a4:
	kl = m.G1
	if kl == 0 {
		goto a5
	}
	dj = F
	bV = fd
a6:
	kn = m.G1
	if kn == 0 {
		goto a7
	}
	dk = dj
	bW = bV
a8:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(g == 14) != 0 {
		goto a9
	}
	al = bW
ba:
	ku = m.G1
	if ku == 0 {
		goto bb
	}
	dm = dk
	bX = al
bc:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(g == 15) != 0 {
		goto bd
	}
	fp = dm
be:
	fq = fp
	dn = bT
	do = bX
	dp = bU
bf:
	ky = m.G1
	if ky == 0 {
		goto bg
	}
	bY = x
	bZ = fq
bh:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(g == 16) != 0 {
		goto bi
	}
	aQ = do
bj:
	kE = m.G1
	if kE == 0 {
		goto bk
	}
	aR = bY
	dq = bZ
	aS = dn
	aT = aQ
	aU = dp
	aV = aP
	b0 = S
bl:
	kF = m.G1
	if kF == 0 {
		goto bm
	}
	b1 = dq
bn:
	kJ = m.G1
	if base.B2i32(kJ == 0)|base.B2i32(g == 17) != 0 {
		goto bo
	}
	am = b1
bp:
	kM = m.G1
	if kM == 0 {
		goto bq
	}
	aW = aR
	aX = am
	aY = aS
	aZ = aT
	an = aU
	a0 = aV
	a1 = b0
d:
	kN = m.G1
	if base.B2i32(kN == 0)|base.B2i32(g == 18) != 0 {
		goto br
	}
	fA = aX
bs:
	a2 = aW
	fB = fA
	b2 = aY
	b3 = aZ
	dr = an
	ds = a0
	b4 = a1
bt:
	kQ = m.G1
	if kQ == 0 {
		goto bu
	}
	b5 = fB
	b6 = ds
bv:
	kR = m.G1
	if kR == 0 {
		goto bw
	}
	b7 = b5
	b8 = b2
	b9 = dr
	ca = b6
bx:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(g == 19) != 0 {
		goto by
	}
	a3 = b7
bz:
	kX = m.G1
	if kX == 0 {
		goto bA
	}
	fG = b8
	fH = b9
	fI = ca
bB:
	fJ = a3
	dv = fG
	dw = fH
	dx = fI
bC:
	kY = m.G1
	if kY == 0 {
		goto bD
	}
	fL = fJ
	fM = b3
bE:
	a4 = a2
	cb = fL
	ao = dv
	dz = fM
	dA = dw
	a5 = dx
	a6 = B
	a7 = b4
bF:
	kZ = m.G1
	if kZ == 0 {
		goto bG
	}
	cc = a4
	a8 = cb
	dC = dz
	ap = dA
	aq = a5
bH:
	k2 = m.G1
	if k2 == 0 {
		goto bI
	}
	cd = cc
	ce = dC
bJ:
	k3 = m.G1
	if base.B2i32(k3 == 0)|base.B2i32(g == 20) != 0 {
		goto bK
	}
	a9 = a8
bL:
	k6 = m.G1
	if k6 == 0 {
		goto bM
	}
	fR = cd
	cf = a9
	cg = ce
bN:
	k7 = m.G1
	if k7 == 0 {
		goto bO
	}
	ch = fR
bP:
	k8 = m.G1
	if base.B2i32(k8 == 0)|base.B2i32(g == 21) != 0 {
		goto bQ
	}
	ba = cf
bR:
	lb = m.G1
	if lb == 0 {
		goto bS
	}
	Y = ch
	bb = ba
	dD = ao
	dE = cg
	ar = ap
	dF = aq
	bc = a6
	bd = a7
l:
	lc = m.G1
	if lc == 0 {
		goto bT
	}
	ci = dD
	cj = dE
	ck = dF
bU:
	lf = m.G1
	if base.B2i32(lf == 0)|base.B2i32(g == 22) != 0 {
		goto bV
	}
	be = cj
bW:
	li = m.G1
	if li == 0 {
		goto bX
	}
	cl = ci
	cm = be
	dH = ck
bY:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(g == 23) != 0 {
		goto bZ
	}
	fX = cm
b0:
	cn = Y
	bf = bb
	fY = cl
	T = fX
	Z = ar
	fZ = dH
	bg = bc
	co = bd
aD:
	lo = m.G1
	if lo == 0 {
		goto b1
	}
	dJ = fY
	dK = fZ
b2:
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(g == 24) != 0 {
		goto b3
	}
	f4 = dJ
b4:
	lS = m.G1
	if lS != 0 {
		goto b5
	}
	dL = base.B2i32(Z == 0)
b6:
	lT = m.G1
	if lT == 0 {
		goto b7
	}
b8:
	lU = m.G1
	if base.B2i32(lU == 0)|base.B2i32(g == 25) != 0 {
		goto b9
	}
e:
	lW = m.G1
	if lW == 0 {
		goto ca
	}
cb:
	lX = m.G1
	if lX != 0 {
		goto cc
	}
	f6 = 1
cd:
	O = f6
b:
	lY = m.G1
	if lY == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 52
	gb = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = *(*int32)(unsafe.Add(a, uint32(A)))
	gd = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(A)+12))
	gf = *(*int32)(unsafe.Add(a, uint32(A)+16))
	gg = *(*int32)(unsafe.Add(a, uint32(A)+20))
	gh = *(*int32)(unsafe.Add(a, uint32(A)+24))
	gi = *(*int32)(unsafe.Add(a, uint32(A)+28))
	gj = *(*int32)(unsafe.Add(a, uint32(A)+32))
	gk = *(*int32)(unsafe.Add(a, uint32(A)+36))
	gl = *(*int32)(unsafe.Add(a, uint32(A)+40))
	gm = *(*int32)(unsafe.Add(a, uint32(A)+44))
	gn = *(*int32)(unsafe.Add(a, uint32(A)+48))
	gp = *(*int32)(unsafe.Add(a, uint32(A)+4))
	e = gc
	aa = gp
	ab = gd
	as = ge
	bh = gf
	dM = gg
	dN = gh
	dO = gi
	dP = gj
	ac = gk
	ad = gl
	ae = gm
	af = gn
	goto u
a:
	lZ = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = t
	l6 = m.G2
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = l8 + 4
	l9 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(C))) = e
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(C)+48)) = s
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc + 52
	m.StepsLeft = b
	return 0
v:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 4
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	g = gw
	goto w
x:
	gy = m.G0
	dQ = gy - 176
	m.G0 = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(ab)))
	dS = int32(uint32(dR)>>8) & 127
	bi = dS
	P = dR
	U = dS - 43
	u = dQ
	goto y
z:
	switch U {
	case 0:
		c = aa
		cC = ab
		ax = as
		cD = bh
		eh = bi
		goto M
	case 1:
	default:
		bn = ab
		bo = as
		bp = bh
		ag = bi
		goto E
	}
	dT = 0
	if as != 0 {
		O = dT
		goto b
	}
	gA = *(*int32)(unsafe.Add(a, uint32(ab+20)))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 1
	bj = P >> 15
	bk = gA
	bl = u + 16
	bm = dT
	goto A
B:
	dV = 1
	m.StepsLeft = b - 1
	gC = Fn6655(m, e, bj, bk, 45, dV, bl)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == dV {
		h = aa
		i = bj
		j = bk
		k = bl
		l = bm
		n = P
		o = U
		p = ac
		q = ad
		r = ae
		s = af
		t = 0
		goto a
	}
	at = gC
	goto C
D:
	dW = aa + 12
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(at+8))) = dX
	*(*int32)(unsafe.Add(a, uint32(dW))) = at
	*(*int32)(unsafe.Add(a, uint32(dX+4))) = at
	O = bm
	goto b
F:
	cq = 0
	gG = m.G1
	if gG == 2 {
		goto cf
	}
	dZ = cq
	d0 = cq
cg:
	gN = m.G1
	if gN == 2 {
		goto ch
	}
	d1 = cq
ci:
	gU = m.G1
	if gU == 0 {
		goto cj
	}
	bq = dZ
	au = d0
ck:
	gX = m.G1
	if gX == 0 {
		goto cl
	}
cm:
	gY = m.G1
	d3 = 0
	if base.B2i32(gY == d3)|base.B2i32(d1 == d3) != 0 {
		goto cn
	}
co:
	g0 = m.G1
	if g0 == 0 {
		goto cp
	}
cq:
	g1 = m.G1
	if g1 == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	d6 = 1
	hb = m.G1
	if hb == d6 {
		h = aa
		i = bn
		j = bo
		k = bp
		l = ag
		n = P
		o = U
		p = ac
		q = ad
		r = ae
		s = af
		t = d6
		goto a
	}
	cr = d5
	goto G
cf:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 8
	gK = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = *(*int32)(unsafe.Add(a, uint32(dY)))
	gM = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	dZ = gM
	d0 = gL
	goto cg
cs:
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = 0
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 4
	g7 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = au
	*(*int32)(unsafe.Add(a, uint32(d4)+4)) = bq
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 8
	d5 = 0
	goto m
ch:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 4
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	d1 = gT
	goto ci
cj:
	gV = m.G0
	d2 = gV - 16
	m.G0 = d2
	m.StepsLeft = b - 1
	gW = Fn7279(m, ag)
	a = m.M
	b = m.StepsLeft
	bq = gW
	au = d2
	goto ck
cl:
	if bq != 0 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = ag
	goto cm
cn:
	m.StepsLeft = b - 1
	Fn4989(m, 16907745, au)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		goto cs
	}
	goto co
cp:
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	m.G0 = au + 16
	d5 = bq
	goto m
H:
	*(*int32)(unsafe.Add(a, uint32(u))) = cr
	br = P >> 15
	goto I
J:
	ah = 0
	he = m.G1
	if he == 2 {
		goto ct
	}
	av = e
	bs = br
	cs = 16812502
	aw = u
	d7 = ah
	d8 = ah
	d9 = ah
	ea = ah
	eb = ah
cu:
	hs = m.G1
	if hs == 2 {
		goto cv
	}
	bt = ah
cw:
	hz = m.G1
	if hz == 0 {
		goto cx
	}
	cv = d7
	cw = d8
	bu = d9
	cx = ea
	cy = eb
cy:
	hD = m.G1
	ee = 0
	if base.B2i32(hD == ee)|base.B2i32(bt == ee) != 0 {
		goto cz
	}
	Q = aw
cA:
	hG = m.G1
	if hG == 0 {
		goto cB
	}
	bv = bs
cC:
	hI = m.G1
	if hI == 0 {
		goto cD
	}
cE:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(bt == 1) != 0 {
		goto cF
	}
f:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(bt == 2) != 0 {
		goto cG
	}
cH:
	hN = m.G1
	if hN == 0 {
		goto g
	}
cI:
	hO = m.G1
	if hO == 0 {
		goto cJ
	}
g:
	hQ = m.G1
	if hQ == 0 {
		goto cK
	}
n:
	h0 = m.G1
	if h0 == 1 {
		h = br
		i = bn
		j = bo
		k = bp
		l = ag
		n = P
		o = U
		p = ac
		q = ad
		r = ae
		s = af
		t = 2
		goto a
	}
	goto K
ct:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 36
	hi = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(hi)))
	hj = *(*int32)(unsafe.Add(a, uint32(J)))
	hk = *(*int32)(unsafe.Add(a, uint32(J)+8))
	hl = *(*int32)(unsafe.Add(a, uint32(J)+12))
	hm = *(*int32)(unsafe.Add(a, uint32(J)+16))
	hn = *(*int32)(unsafe.Add(a, uint32(J)+20))
	ho = *(*int32)(unsafe.Add(a, uint32(J)+24))
	hp = *(*int32)(unsafe.Add(a, uint32(J)+28))
	hq = *(*int32)(unsafe.Add(a, uint32(J)+32))
	hr = *(*int32)(unsafe.Add(a, uint32(J)+4))
	av = hj
	bs = hr
	cs = hk
	aw = hl
	d7 = hm
	d8 = hn
	d9 = ho
	ea = hp
	eb = hq
	goto cu
h:
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = cB
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 4
	hW = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(K))) = av
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = cs
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = cA
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = cv
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = cw
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = bu
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = cx
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = cy
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 36
	goto n
cv:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 4
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	bt = hy
	goto cw
cx:
	hA = m.G0
	ct = hA - 16
	m.G0 = ct
	ec = av + 8
	hB = *(*int32)(unsafe.Add(a, uint32(ec)))
	cu = *(*int32)(unsafe.Add(a, uint32(hB)))
	m.StepsLeft = b - 1
	hC = Fn7028(m, av)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = aw
	if cu != 6 {
		goto cL
	}
	ed = 0
cM:
	cv = cu
	cw = ct
	bu = ec
	cx = ed
	cy = hC
	goto cy
cL:
	ed = cu
	goto cM
cz:
	ef = 0
	m.StepsLeft = b - 1
	hE = Fn4958(m, cx, cy, bs, -1, ef, cs, aw)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		cz = bs
		cA = aw
		cB = ef
		goto h
	}
	Q = hE
	goto cA
cB:
	switch cv {
	case 0:
		goto cI
	default:
		goto g
	case 2:
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = Q
	bv = base.B2i32(Q == 0)
	goto cC
cD:
	if bv != 0 {
		goto f
	}
	if Q&3 != 0 {
		goto f
	}
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn5526(m, av, Q)
	a = m.M
	b = m.StepsLeft
	eg = 1
	hK = m.G1
	if hK == eg {
		cz = bv
		cA = Q
		cB = eg
		goto h
	}
	goto f
cG:
	m.StepsLeft = b - 1
	Fn5188(m, Q)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		cz = bv
		cA = Q
		cB = 2
		goto h
	}
	goto cH
cJ:
	hP = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = 6
	goto g
cK:
	m.G0 = cw + 16
	goto n
L:
	O = -1
	goto b
N:
	bw = eh
	goto O
P:
	ei = h2
	goto Q
R:
	ay = cC
	ej = cD
	ek = bw
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h4 = m.G1
	if h4 == 0 {
		goto cO
	}
	az = ej
	aA = ek
cP:
	h5 = m.G1
	if az != 0 {
		goto cQ
	}
	em = 1
cR:
	if em != 0 {
		goto cS
	}
	cE = az
cT:
	h9 = m.G1
	if h9 == 0 {
		goto cU
	}
	eo = ay
cV:
	ia = m.G1
	if ia == 0 {
		goto cW
	}
	bx = eo
	ep = cE
	eq = aA
	goto S
cO:
	el = *(*int32)(unsafe.Add(a, uint32(ay+24)))
	az = base.B2i32(el == 0)
	aA = el
	goto cP
cQ:
	em = h5
	goto cR
cS:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(g == 3) != 0 {
		goto cX
	}
	en = az
cY:
	cE = en
	goto cT
cX:
	m.StepsLeft = b - 1
	h7 = Fn6662(m, e, c, aA, ax)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		h = c
		i = ay
		j = ax
		k = az
		l = aA
		n = P
		o = U
		p = ac
		q = ad
		r = ae
		s = af
		t = 3
		goto a
	}
	en = h7
	goto cY
cU:
	cF = *(*int32)(unsafe.Add(a, uint32(ay+32)))
	if cF != 0 {
		ay = cF
		ej = cE
		ek = aA
		goto cN
	}
	eo = cF
	goto cV
cW:
	O = 1
	goto b
T:
	er = bx
	es = 0
	d = c + 12
	f = bx + 20
	goto U
V:
	id = *(*int32)(unsafe.Add(a, uint32(G+24)))
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	cI = 1
	by = int32(uint32(ie)>>8)&127 - 59
	goto W
X:
	switch by {
	case 0, 1, 2, 3, 9, 36, 37, 38, 42, 50, 52:
	case 4:
		goto cZ
	default:
		c2 = G
		c3 = z
		c4 = cI
		c5 = by
		c6 = y
		c7 = aB
		c8 = D
		goto j
	}
c0:
	eu = *(*int32)(unsafe.Add(a, uint32(G+32)))
	if eu == 0 {
		goto c1
	}
	cJ = 1
	cK = eu
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ik = *(*int32)(unsafe.Add(a, uint32(cK+24)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	switch int32(uint32(il)>>8)&127 - 59 {
	case 0, 1, 2, 3, 9, 36, 37, 38, 42, 50, 52:
		goto o
	case 4:
		goto c3
	default:
	}
c4:
	cL = cJ
	bz = 0
p:
	L = cL
	cM = bz & (base.B2i32(y == 0) & z)
	bA = bz
	goto Y
cZ:
	ih = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih+100)))
	et = int32(*(*uint16)(unsafe.Add(a, uint32(ii))))
	ij = base.B2i32(et&192 != 64)
	if et&192 != 64 {
		c2 = G
		c3 = z
		c4 = 1
		c5 = ij
		c6 = y
		c7 = aB
		c8 = D
		goto j
	}
	goto c0
c1:
	ev = 1
	cL = ev
	bz = ev
	goto p
c5:
	cL = ex
	bz = ew
	goto p
o:
	ew = 1
	ex = cJ + ew
	ey = *(*int32)(unsafe.Add(a, uint32(cK+32)))
	if ey != 0 {
		cJ = ex
		cK = ey
		goto c2
	}
	goto c5
c3:
	im = *(*int32)(unsafe.Add(a, uint32(e+8)))
	in = *(*int32)(unsafe.Add(a, uint32(im+100)))
	io = int32(*(*uint16)(unsafe.Add(a, uint32(in))))
	if io&192 != 64 {
		goto c4
	}
	goto o
Z:
	ez = base.B2i32(L < 64)
	if L < 64 {
		cX = G
		cY = z
		aJ = L
		eU = ez
		cZ = y
		c0 = bA
		c1 = D
		goto aE
	}
	cN = ez
	goto aa
ab:
	ir = m.G1
	if ir == 2 {
		goto c6
	}
	bB = L
c7:
	iy = m.G1
	iz = m.G1
	if iz == 2 {
		goto c8
	}
	eA = 0
c9:
	if base.B2i32(iy == 0)|base.B2i32(eA == 0) != 0 {
		goto da
	}
	eC = bB
db:
	iI = m.G1
	if iI == 0 {
		goto dc
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	iT = m.G1
	if iT == 1 {
		h = c
		i = w
		j = G
		k = z
		l = L
		n = cN
		o = y
		p = bA
		q = d
		r = D
		s = f
		t = 4
		goto a
	}
	v = eE
	goto ac
c6:
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu - 4
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	bB = ix
	goto c7
dd:
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = eB
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	eD = 4
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + eD
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = bB
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + eD
	eE = 0
	goto q
c8:
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC - 4
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	eA = iF
	goto c9
da:
	eB = 0
	m.StepsLeft = b - 1
	iG = Fn3887(m, eB, bB)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		goto dd
	}
	eC = iG
	goto db
dc:
	eE = eC
	goto q
ad:
	bC = bA
	goto ae
af:
	eF = iU
	goto ag
ah:
	ai = G
	aC = L
	eG = bC
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iW = m.G1
	if iW == 0 {
		goto df
	}
	bD = eG
dg:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(g == 5) != 0 {
		goto dh
	}
	bE = bD
di:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(g == 6) != 0 {
		goto dj
	}
	cO = bE
dk:
	i4 = m.G1
	if i4 == 0 {
		goto dl
	}
	eI = ai
	eJ = aC
dm:
	N = eI
	eK = eJ
	eL = cO
	goto ai
df:
	iX = *(*int32)(unsafe.Add(a, uint32(ai+24)))
	bD = iX
	goto dg
dh:
	m.StepsLeft = b - 1
	iZ = Fn6840(m, bD, e)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == 1 {
		h = c
		i = w
		j = ai
		k = z
		l = aC
		n = v
		o = y
		p = bD
		q = d
		r = D
		s = f
		t = 5
		goto a
	}
	bE = iZ
	goto di
dj:
	m.StepsLeft = b - 1
	i2 = Fn3907(m, v, bE)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == 1 {
		h = c
		i = w
		j = ai
		k = z
		l = aC
		n = v
		o = y
		p = bE
		q = d
		r = D
		s = f
		t = 6
		goto a
	}
	cO = i2
	goto dk
dl:
	eH = *(*int32)(unsafe.Add(a, uint32(ai+32)))
	cP = aC - 1
	if cP != 0 {
		ai = eH
		aC = cP
		eG = cO
		goto de
	}
	eI = eH
	eJ = cP
	goto dm
aj:
	aD = base.B2i32(v == 0)
	H = v & 3
	goto ak
al:
	if aD != 0 {
		aE = aD
		goto c
	}
	if H != 0 {
		aE = aD
		goto c
	}
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	cQ = i7 & 8
	if cQ != 0 {
		aE = cQ
		goto c
	}
	cR = cQ
	goto am
an:
	m.StepsLeft = b - 1
	Fn10463(m, v)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		h = c
		i = w
		j = N
		k = z
		l = cR
		n = v
		o = y
		p = H
		q = d
		r = D
		s = f
		t = 7
		goto a
	}
	goto ao
ap:
	jb = m.G1
	if jb == 2 {
		goto dn
	}
	bF = v
do:
	ji = m.G1
	jj = m.G1
	if jj == 2 {
		goto dp
	}
	eM = 0
dq:
	if base.B2i32(ji == 0)|base.B2i32(eM == 0) != 0 {
		goto dr
	}
ds:
	jr = m.G1
	if jr == 0 {
		goto dt
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	jC = m.G1
	if jC == 1 {
		h = c
		i = w
		j = N
		k = z
		l = aE
		n = v
		o = y
		p = H
		q = d
		r = D
		s = f
		t = 8
		goto a
	}
	eP = eO
	goto aq
dn:
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je - 4
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	bF = jh
	goto do
du:
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = 0
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	eN = 4
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + eN
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = bF
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB + eN
	eO = 0
	goto r
dp:
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm - 4
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	eM = jp
	goto dq
dr:
	m.StepsLeft = b - 1
	Fn8231(m, bF)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		goto du
	}
	goto ds
dt:
	eO = bF
	goto r
ar:
	bG = eP
	goto as
at:
	if bG != 0 {
		bK = z
		cU = bG
		cV = y
		aG = D
		goto ay
	}
	jF = *(*int32)(unsafe.Add(a, uint32(f)))
	jG = *(*int32)(unsafe.Add(a, uint32(w)))
	cS = 1
	*(*int32)(unsafe.Add(a, uint32(u)+160)) = y<<(uint(cS)%32) | cS
	if z&cS != 0 {
		goto dv
	}
	eQ = 52
dw:
	bH = eQ
	bI = jF
	bJ = jG >> 15
	aF = u + 160
	goto au
dv:
	eQ = 45
	goto dw
av:
	eR = 1
	m.StepsLeft = b - 1
	jI = Fn6655(m, e, bJ, bI, bH, eR, aF)
	a = m.M
	b = m.StepsLeft
	jJ = m.G1
	if jJ == eR {
		h = c
		i = w
		j = N
		k = bH
		l = bI
		n = v
		o = bJ
		p = H
		q = d
		r = aF
		s = f
		t = 9
		goto a
	}
	aj = jI
	goto aw
ax:
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(aj+8))) = cT
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	eS = cT + 4
	*(*int32)(unsafe.Add(a, uint32(eS))) = aj
	Y = w
	bb = N
	dD = eS
	dE = aj
	ar = v
	dF = cT
	bc = H
	bd = aF
	goto l
az:
	jM = base.B2i32(bK&1 == 0)
	if bK&1 == 0 {
		Y = w
		bb = N
		dD = jM
		dE = cU
		ar = v
		dF = cV
		bc = H
		bd = aG
		goto l
	}
	jN = *(*int32)(unsafe.Add(a, uint32(f)))
	jO = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(u)+128)) = v
	aH = jO >> 15
	bL = jN
	aI = u + 128
	goto aA
aB:
	eT = 1
	m.StepsLeft = b - 1
	jQ = Fn6655(m, e, aH, bL, 47, eT, aI)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == eT {
		h = c
		i = w
		j = N
		k = aH
		l = bL
		n = v
		o = aI
		p = H
		q = d
		r = aG
		s = f
		t = 10
		goto a
	}
	cW = jQ
	goto aC
aF:
	eV = base.B2i32(aJ == 0)
	if aJ == 0 {
		a4 = w
		cb = cX
		ao = cY
		dz = aJ
		dA = eV
		a5 = cZ
		a6 = c0
		a7 = c1
		goto bF
	}
	eW = eV
	goto aG
aI:
	e0 = F + 32
	jV = *(*int32)(unsafe.Add(a, uint32(e0)))
	jW = *(*int32)(unsafe.Add(a, uint32(F+24)))
	R = jW
	B = e0
	bM = jV
	goto aJ
aK:
	if bM != 0 {
		aR = x
		dq = F
		aS = V
		aT = aK
		aU = R
		aV = E
		b0 = bM
		goto bl
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(R)))
	jY = base.B2i32(e1&32512 != 11520)
	if e1&32512 != 11520 {
		aW = x
		aX = F
		aY = V
		aZ = aK
		an = R
		a0 = E
		a1 = jY
		goto d
	}
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(R+28))))
	c9 = jZ & 1
	if c9 != 0 {
		aW = x
		aX = F
		aY = V
		aZ = aK
		an = R
		a0 = E
		a1 = c9
		goto d
	}
	e2 = 0
	bN = base.B2i32(base.B2i32(E == e2)&V == e2)
	S = c9
	goto aL
aM:
	if bN != 0 {
		bP = V
		e4 = bN
		db = R
		goto aQ
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(x+20)))
	j2 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = 1
	aL = j2 >> 15
	bO = j1
	aM = u + 32
	goto aN
aO:
	e3 = 1
	m.StepsLeft = b - 1
	j4 = Fn6655(m, e, aL, bO, 45, e3, aM)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == e3 {
		h = c
		i = x
		j = F
		k = aL
		l = bO
		n = aM
		o = E
		p = B
		q = d
		r = S
		s = f
		t = 11
		goto a
	}
	da = j4
	goto aP
aR:
	j8 = base.B2i32(E == 0)
	if E == 0 {
		bT = bP
		fd = j8
		bU = db
		aP = E
		goto a4
	}
	dc = 1
	j9 = *(*int32)(unsafe.Add(a, uint32(x)))
	ka = *(*int32)(unsafe.Add(a, uint32(x+20)))
	bQ = base.B2i32(bP&dc == 0)
	aN = E<<(uint(dc)%32) | dc
	W = j9 >> 15
	X = ka
	goto aS
aT:
	if bQ != 0 {
		e6 = bQ
		bR = aN
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = aN
	aO = u + 48
	goto aU
aV:
	e5 = 1
	m.StepsLeft = b - 1
	kd = Fn6655(m, e, W, X, 45, e5, aO)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == e5 {
		h = c
		i = x
		j = F
		k = aO
		l = aN
		n = W
		o = X
		p = B
		q = d
		r = S
		s = f
		t = 12
		goto a
	}
	dd = kd
	goto aW
aY:
	*(*int32)(unsafe.Add(a, uint32(u)+64)) = bR
	bS = u - -64
	goto aZ
a0:
	e7 = 1
	m.StepsLeft = b - 1
	ki = Fn6655(m, e, W, X, 52, e7, bS)
	a = m.M
	b = m.StepsLeft
	kj = m.G1
	if kj == e7 {
		h = c
		i = x
		j = F
		k = bS
		l = bR
		n = W
		o = X
		p = B
		q = d
		r = S
		s = f
		t = 13
		goto a
	}
	e8 = ki
	goto a1
a2:
	dh = c + 12
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(ak+8))) = di
	*(*int32)(unsafe.Add(a, uint32(dh))) = ak
	e9 = di + 4
	*(*int32)(unsafe.Add(a, uint32(e9))) = ak
	fa = e9
	fb = dh
	fc = di
	goto a3
a5:
	fe = F + 24
	km = *(*int32)(unsafe.Add(a, uint32(fe)))
	dj = fe
	bV = km
	goto a6
a7:
	if bV != 0 {
		dm = dj
		bX = bV
		goto bc
	}
	ko = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ff = ko - -64
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	if fg != 0 {
		goto dx
	}
	kp = *(*int32)(unsafe.Add(a, uint32(e+4)))
	fh = kp + 36
	kq = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = fh
	fj = kq
dy:
	dk = fi
	bW = fj
	goto a8
dx:
	fi = ff
	fj = fg
	goto dy
a9:
	fk = 14
	fl = 0
	m.StepsLeft = b - 1
	ks = Fn6652(m, e, bW, -1, fk, fl, fl)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == 1 {
		h = c
		i = x
		j = dk
		k = bT
		l = bW
		n = bU
		o = aP
		p = B
		q = d
		r = S
		s = f
		t = fk
		goto a
	}
	al = ks
	goto ba
bb:
	fm = al + 8
	fn = c + 12
	dl = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = dl
	*(*int32)(unsafe.Add(a, uint32(fn))) = al
	fo = dl + 4
	*(*int32)(unsafe.Add(a, uint32(fo))) = al
	fq = fo
	dn = fm
	do = al
	dp = dl
	goto bf
bd:
	m.StepsLeft = b - 1
	kw = Fn6662(m, e, c, bX, 0)
	a = m.M
	b = m.StepsLeft
	kx = m.G1
	if kx == 1 {
		h = c
		i = x
		j = dm
		k = bT
		l = bX
		n = bU
		o = aP
		p = B
		q = d
		r = S
		s = f
		t = 15
		goto a
	}
	fp = kw
	goto be
bg:
	kz = *(*int32)(unsafe.Add(a, uint32(x)))
	kA = *(*int32)(unsafe.Add(a, uint32(x+20)))
	bY = kA
	bZ = kz >> 15
	goto bh
bi:
	fr = 0
	m.StepsLeft = b - 1
	kC = Fn6652(m, e, bZ, bY, 46, fr, fr)
	a = m.M
	b = m.StepsLeft
	kD = m.G1
	if kD == 1 {
		h = c
		i = bY
		j = bZ
		k = dn
		l = do
		n = dp
		o = aP
		p = B
		q = d
		r = S
		s = f
		t = 16
		goto a
	}
	aQ = kC
	goto bj
bk:
	fs = c + 12
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(aQ+8))) = ft
	*(*int32)(unsafe.Add(a, uint32(fs))) = aQ
	*(*int32)(unsafe.Add(a, uint32(ft+4))) = aQ
	O = 1
	goto b
bm:
	if aU != 0 {
		aW = aR
		aX = dq
		aY = aS
		aZ = aT
		an = aU
		a0 = aV
		a1 = b0
		goto d
	}
	kG = *(*int32)(unsafe.Add(a, uint32(e+8)))
	fu = *(*int32)(unsafe.Add(a, uint32(kG - -64)))
	if fu != 0 {
		goto dz
	}
	kH = *(*int32)(unsafe.Add(a, uint32(e+4)))
	kI = *(*int32)(unsafe.Add(a, uint32(kH+36)))
	fv = kI
dA:
	b1 = fv
	goto bn
dz:
	fv = fu
	goto dA
bo:
	fw = 0
	m.StepsLeft = b - 1
	kK = Fn6652(m, e, b1, -1, 14, fw, fw)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		h = c
		i = aR
		j = b1
		k = aS
		l = aT
		n = aU
		o = aV
		p = B
		q = d
		r = b0
		s = f
		t = 17
		goto a
	}
	am = kK
	goto bp
bq:
	fx = am + 8
	fy = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fy
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	fz = fy + 4
	*(*int32)(unsafe.Add(a, uint32(fz))) = am
	a2 = aR
	fB = am
	b2 = aS
	b3 = aT
	dr = fz
	ds = aV
	b4 = fx
	goto bt
br:
	m.StepsLeft = b - 1
	kO = Fn6662(m, e, c, an, 0)
	a = m.M
	b = m.StepsLeft
	kP = m.G1
	if kP == 1 {
		h = c
		i = aW
		j = aX
		k = aY
		l = aZ
		n = an
		o = a0
		p = B
		q = d
		r = a1
		s = f
		t = 18
		goto a
	}
	fA = kO
	goto bs
bu:
	fC = ds + 1
	b5 = base.B2i32(fC < 256)
	b6 = fC
	goto bv
bw:
	if b5 != 0 {
		fJ = b5
		dv = b2
		dw = dr
		dx = b6
		goto bC
	}
	kS = *(*int32)(unsafe.Add(a, uint32(f)))
	kT = *(*int32)(unsafe.Add(a, uint32(a2)))
	dt = 1
	*(*int32)(unsafe.Add(a, uint32(u)+112)) = b6<<(uint(dt)%32) | dt
	if b2&dt != 0 {
		goto dB
	}
	fD = 52
dC:
	b7 = kS
	b8 = fD
	b9 = kT >> 15
	ca = u + 112
	goto bx
dB:
	fD = 45
	goto dC
by:
	fE = 1
	m.StepsLeft = b - 1
	kV = Fn6655(m, e, b9, b7, b8, fE, ca)
	a = m.M
	b = m.StepsLeft
	kW = m.G1
	if kW == fE {
		h = c
		i = a2
		j = b7
		k = b8
		l = b3
		n = b9
		o = ca
		p = B
		q = d
		r = b4
		s = f
		t = 19
		goto a
	}
	a3 = kV
	goto bz
bA:
	du = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(a3+8))) = du
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	*(*int32)(unsafe.Add(a, uint32(du+4))) = a3
	fF = 0
	fG = fF
	fH = du
	fI = fF
	goto bB
bD:
	fK = *(*int32)(unsafe.Add(a, uint32(B)))
	dy = b3 - 1
	if dy != 0 {
		x = a2
		F = fK
		V = dv
		aK = dy
		eX = dw
		E = dx
		eY = B
		eZ = b4
		goto aH
	}
	fL = fK
	fM = dy
	goto bE
bG:
	if cb != 0 {
		w = a4
		G = cb
		z = ao
		cG = dz
		cH = dA
		y = a5
		aB = a6
		D = a7
		goto i
	}
	fN = 1
	if a5 == 0 {
		O = fN
		goto b
	}
	dB = 1
	k0 = *(*int32)(unsafe.Add(a, uint32(a4)))
	k1 = *(*int32)(unsafe.Add(a, uint32(a4+20)))
	cc = base.B2i32(ao&dB == 0)
	a8 = a5<<(uint(dB)%32) | dB
	dC = fN
	ap = k0 >> 15
	aq = k1
	goto bH
bI:
	if cc != 0 {
		fR = cc
		cf = a8
		cg = dC
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(u)+80)) = a8
	cd = u + 80
	ce = 1
	goto bJ
bK:
	fO = 1
	m.StepsLeft = b - 1
	k4 = Fn6655(m, e, ap, aq, 45, fO, cd)
	a = m.M
	b = m.StepsLeft
	k5 = m.G1
	if k5 == fO {
		h = c
		i = cd
		j = a8
		k = ao
		l = ce
		n = ap
		o = aq
		p = a6
		q = d
		r = a7
		s = f
		t = 20
		goto a
	}
	a9 = k4
	goto bL
bM:
	fP = c + 12
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(a9+8))) = fQ
	*(*int32)(unsafe.Add(a, uint32(fP))) = a9
	*(*int32)(unsafe.Add(a, uint32(fQ+4))) = a9
	O = ce
	goto b
bO:
	*(*int32)(unsafe.Add(a, uint32(u)+96)) = cf
	ch = u + 96
	goto bP
bQ:
	fS = 1
	m.StepsLeft = b - 1
	k9 = Fn6655(m, e, ap, aq, 52, fS, ch)
	a = m.M
	b = m.StepsLeft
	la = m.G1
	if la == fS {
		h = c
		i = ch
		j = cf
		k = ao
		l = cg
		n = ap
		o = aq
		p = a6
		q = d
		r = a7
		s = f
		t = 21
		goto a
	}
	ba = k9
	goto bR
bS:
	fT = c + 12
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(ba+8))) = fU
	*(*int32)(unsafe.Add(a, uint32(fT))) = ba
	*(*int32)(unsafe.Add(a, uint32(fU+4))) = ba
	O = cg
	goto b
bT:
	ld = *(*int32)(unsafe.Add(a, uint32(f)))
	le = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(u)+144)) = ar
	ci = le >> 15
	cj = ld
	ck = u + 144
	goto bU
bV:
	fV = 1
	m.StepsLeft = b - 1
	lg = Fn6655(m, e, ci, cj, 7, fV, ck)
	a = m.M
	b = m.StepsLeft
	lh = m.G1
	if lh == fV {
		h = c
		i = Y
		j = bb
		k = ci
		l = cj
		n = ar
		o = ck
		p = bc
		q = d
		r = bd
		s = f
		t = 22
		goto a
	}
	be = lg
	goto bW
bX:
	dG = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(be+8))) = dG
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	*(*int32)(unsafe.Add(a, uint32(dG+4))) = be
	lj = *(*int32)(unsafe.Add(a, uint32(f)))
	lk = *(*int32)(unsafe.Add(a, uint32(Y)))
	cl = lk >> 15
	cm = lj
	dH = dG
	goto bY
bZ:
	fW = 0
	m.StepsLeft = b - 1
	lm = Fn6652(m, e, cl, cm, 51, fW, fW)
	a = m.M
	b = m.StepsLeft
	ln = m.G1
	if ln == 1 {
		h = c
		i = Y
		j = bb
		k = cl
		l = cm
		n = ar
		o = dH
		p = bc
		q = d
		r = bd
		s = f
		t = 23
		goto a
	}
	fX = lm
	goto b0
b1:
	dI = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(T+8))) = dI
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	f0 = dI + 4
	*(*int32)(unsafe.Add(a, uint32(f0))) = T
	dJ = f0
	dK = dI
	goto b2
b3:
	lq = m.G1
	if lq == 2 {
		goto dD
	}
	cp = Z
dE:
	lx = m.G1
	ly = m.G1
	if ly == 2 {
		goto dF
	}
	f1 = 0
dG:
	if base.B2i32(lx == 0)|base.B2i32(f1 == 0) != 0 {
		goto dH
	}
dI:
	lG = m.G1
	if lG == 0 {
		goto dJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	lR = m.G1
	if lR == 1 {
		h = c
		i = cn
		j = bf
		k = dJ
		l = T
		n = Z
		o = dK
		p = bg
		q = d
		r = co
		s = f
		t = 24
		goto a
	}
	f4 = f3
	goto b4
dD:
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt - 4
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	cp = lw
	goto dE
dK:
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = 0
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	f2 = 4
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL + f2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = cp
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ + f2
	f3 = 0
	goto s
dF:
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB - 4
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	f1 = lE
	goto dG
dH:
	m.StepsLeft = b - 1
	Fn8231(m, cp)
	a = m.M
	b = m.StepsLeft
	lF = m.G1
	if lF == 1 {
		goto dK
	}
	goto dI
dJ:
	f3 = cp
	goto s
b5:
	dL = f4
	goto b6
b7:
	if dL != 0 {
		goto e
	}
	if bg != 0 {
		goto e
	}
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn5526(m, e, Z)
	a = m.M
	b = m.StepsLeft
	lV = m.G1
	if lV == 1 {
		h = c
		i = cn
		j = bf
		k = dL
		l = T
		n = Z
		o = dK
		p = bg
		q = d
		r = co
		s = f
		t = 25
		goto a
	}
	goto e
ca:
	f5 = 0
	if bf != 0 {
		w = cn
		G = bf
		z = f5
		cG = T
		cH = Z
		y = f5
		aB = bg
		D = co
		goto i
	}
	goto cb
cc:
	f6 = T
	goto cd
ce:
	m.G0 = u + 176
	m.StepsLeft = b
	return O
}
func Fn7821(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aH, kH, kI, kJ, kK, kL, ag, kM, kN, kO, kP, kQ, kR, kS, kT, r int32
	var O, p, fB, I, fC, J, s, kU, kV, kW, kX, kY, kZ, k0, f, k1 int32
	var k2, cW, K, Q, k3, k4, bv, k5, fD, k6, k7, v, k8, fE, fF, fG int32
	var k9, la, fH, cX, lb, lc, bw, ld, le, fI, lf, C, lg, fJ, fK, lh int32
	var li, fL, cY, lj, lk, bx, ll, lm, ln, D, lo, fM, fN, lp, lq, fO int32
	var cZ, lr, ls, by, lt, lu, lv, E, lw, fP, fQ, lx, ly, fR, fS, lz int32
	var fT, bz, bA, lA, fU, lB, bB, lC, lD, lE, lF, lG, c0, lH, lI, lJ int32
	var bC, c1, fV, lK, lL, lM, lN, lO, lP, lQ, fW, lR, lS, c2, lT, fX int32
	var fY, lU, lV, fZ, lW, lX, lY, lZ, l3, l4, l5, c3, l6, l7, l8, f0 int32
	var l9, f1, a3, ma, mb, bD, mc, md, me, t, mf, f2, f3, f4, f5, mg int32
	var f6, mh, bE, c4, c5, c6, mi, mj, mk, c7, ml, a4, f7, aI, c8, c9 int32
	var da, mm, mn, bF, mo, mp, mq, F, mr, f8, f9, ms, mt, aJ, ga, aK int32
	var db, dc, dd, mu, mv, bG, mw, mx, my, w, mz, gb, gc, mA, mB, mC int32
	var c, d, e, gd, ge, gf, mD, gg, mE, gh, x, ah, an, mF, mG, gi int32
	var bH, ao, mH, gj, mI, de, df, dg, mJ, mK, a5, bI, a6, gk, mL, dh int32
	var gl, mM, gm, gn, mN, bJ, gp, mO, gq, di, dj, mP, dk, mQ, gr, gs int32
	var mR, mS, dl, mT, a7, bK, mU, ap, mV, mW, aL, mX, aM, mY, mZ, m0 int32
	var m1, m2, aN, m3, m4, m5, m6, m7, m8, R, gt, gu, gv, gw, gx, m9 int32
	var na, nb, nc, nd, ne, nf, dm, ng, nh, gy, gz, gA, gB, gC, gD, dn int32
	var a8, ai, do, dp, ni, dq, gE, bL, nj, dr, ds, bM, dt, du, nk, gF int32
	var gG, nl, nm, dv, dw, gH, nn, no, np, dx, dy, dz, dA, dB, nq, gI int32
	var nr, bN, ns, gJ, gK, gL, gM, gN, gO, nt, nu, nv, nw, nx, ny, aO int32
	var nz, nA, nB, gP, nC, bO, nD, gQ, nE, aq, nF, nG, nH, nI, nJ, ar int32
	var nK, nL, nM, nN, nO, nP, nQ, S, dC, gR, gS, gT, gU, dD, nR, nS int32
	var nT, nU, nV, nW, nX, dE, nY, nZ, gV, n0, n1, aP, aQ, n2, gW, n3 int32
	var gX, dF, dG, n4, gY, gZ, n5, n6, dH, dI, g0, n7, n8, n9, dJ, dK int32
	var dL, dM, dN, oa, g1, ob, bP, oc, g2, g3, g4, g5, g6, g7, od, oe int32
	var of, og, oh, oi, as, oj, ok, ol, g8, om, dO, on, g9, bQ, bR, oo int32
	var bS, ha, hb, op, hc, hd, dP, dQ, oq, he, or, os, ot, ou, ov, bT int32
	var ow, ox, oy, oz, bU, dR, a9, hf, oA, oB, oC, oD, oE, oF, oG, hg int32
	var oH, oI, bV, oJ, hh, oK, oL, T, oM, hi, hj, oN, oO, oP, oQ, oR int32
	var oS, oT, oU, bW, oV, oW, oX, hk, oY, dS, oZ, ba, bX, o0, hl, dT int32
	var dU, hm, hn, ho, dV, bY, dW, bZ, hp, o1, dX, o2, o3, bb, b0, bc int32
	var hq, o4, dY, hr, o5, hs, ht, hu, o6, b1, hv, o7, hw, dZ, o8, bd int32
	var b2, b3, o9, b4, hx, hy, pa, hz, hA, d0, d1, pb, hB, pc, pd, pe int32
	var pf, pg, b5, ph, pi, pj, pk, b6, d2, be, hC, pl, pm, pn, po, pp int32
	var pq, pr, hD, ps, pt, b7, pu, hE, pv, pw, U, px, hF, hG, py, pz int32
	var pA, pB, pC, pD, pE, pF, b8, pG, pH, pI, hH, pJ, d3, pK, at, hI int32
	var pL, hJ, hK, P, V, G, pM, pN, d4, b9, pO, bf, pP, pQ, pR, pS int32
	var pT, aR, pU, pV, pW, pX, pY, pZ, au, av, hL, d5, hM, hN, p0, p1 int32
	var p2, p3, p4, p5, p6, d6, p7, hO, d7, bg, p8, p9, d8, qa, hP, ca int32
	var cb, cc, qb, hQ, qc, hR, d9, qd, qe, qf, hS, hT, hU, hV, ea, eb int32
	var ec, qg, ed, qh, hW, qi, qj, hX, bh, qk, hY, hZ, h0, h1, ql, qm int32
	var qn, qo, qp, qq, aS, qr, qs, qt, ee, qu, cd, qv, h2, h3, qw, h4 int32
	var h5, h6, aT, H, u, qx, qy, qz, h7, qA, ce, ef, h8, qB, bi, bj int32
	var qC, aw, qD, qE, qF, qG, qH, ax, qI, qJ, qK, qL, qM, qN, qO, W int32
	var eg, h9, ia, ib, ic, eh, qP, qQ, qR, qS, qT, qU, qV, ei, qW, qX int32
	var id, qY, qZ, aU, aV, q0, ie, q1, ig, ej, ek, q2, ih, ii, q3, q4 int32
	var el, em, ij, q5, q6, q7, en, eo, ep, eq, er, q8, ik, q9, cf, ra int32
	var il, im, in, io, ip, iq, rb, rc, rd, re, rf, rg, ay, rh, ri, rj int32
	var ir, rk, es, rl, is, it, et, cg, rm, aj, rn, ro, rp, rq, rr, X int32
	var rs, rt, ru, rv, rw, rx, ry, rz, rA, L, bk, eu, ch, ev, iu, iv int32
	var iw, ew, rB, rC, rD, rE, rF, rG, rH, ex, rI, rJ, ix, rK, rL, rM int32
	var iy, iz, rN, rO, ci, cj, ey, ez, rP, iA, rQ, rR, iB, rS, iC, rT int32
	var rU, iD, rV, rW, rX, ck, eA, eB, eC, rY, rZ, iE, r0, iF, r1, iG int32
	var iH, iI, iJ, iK, r2, r3, r4, r5, r6, r7, Y, r8, r9, sa, sb, sc int32
	var aW, iL, eD, bl, sd, az, se, aX, sf, sg, sh, si, sj, aY, sk, sl int32
	var sm, sn, so, sp, Z, iM, iN, iO, iP, iQ, sq, sr, ss, st, su, sv int32
	var sw, eE, sx, sy, iR, iS, iT, iU, iV, iW, eF, bm, ak, eG, eH, sz int32
	var eI, iX, cl, sA, eJ, eK, cm, eL, eM, sB, iY, iZ, sC, sD, eN, eO int32
	var i0, sE, sF, sG, eP, eQ, eR, eS, eT, sH, i1, sI, cn, sJ, i2, i3 int32
	var i4, i5, i6, i7, sK, sL, sM, sN, sO, sP, aZ, sQ, sR, sS, i8, sT int32
	var co, sU, i9, sV, aA, sW, sX, sY, sZ, s0, aB, s1, s2, s3, s4, s5 int32
	var s6, s7, aa, eU, ja, jb, jc, jd, eV, s8, s9, ta, tb, tc, td, te int32
	var eW, tf, tg, je, th, ti, a0, a1, tj, jf, tk, jg, eX, eY, tl, jh int32
	var ji, tm, tn, eZ, e0, jj, to, tp, tq, e1, e2, e3, e4, e5, tr, jk int32
	var ts, cp, tt, jl, jm, jn, jo, jp, jq, tu, tv, tw, tx, ty, tz, aC int32
	var tA, tB, tC, jr, tD, cq, tE, js, tF, jt, tG, tH, tI, tJ, tK, cr int32
	var tL, tM, tN, tO, cs, e6, bn, ju, tP, tQ, tR, tS, tT, tU, tV, jv int32
	var tW, tX, ct, tY, jw, tZ, t0, ab, t1, jx, jy, t2, t3, t4, t5, t6 int32
	var t7, t8, t9, cu, ua, ub, uc, jz, ud, bo, ue, uf, jA, ug, jB, jC int32
	var cv, cw, uh, jD, ui, a2, cx, uj, uk, ul, cy, um, un, uo, up, jE int32
	var cz, uq, jF, ur, us, ut, uu, uv, cA, uw, ux, uy, uz, cB, e7, bp int32
	var jG, uA, uB, uC, uD, uE, uF, uG, jH, uH, uI, cC, uJ, jI, uK, uL int32
	var ac, uM, jJ, jK, uN, uO, uP, uQ, uR, uS, uT, uU, cD, uV, uW, uX int32
	var jL, uY, bq, uZ, u0, jM, u1, al, aD, aE, aF, u2, jN, u3, u4, u5 int32
	var u6, u7, cE, u8, u9, va, vb, cF, e8, br, jO, vc, vd, ve, vf, vg int32
	var vh, vi, jP, vj, vk, cG, vl, jQ, vm, vn, ad, vo, jR, jS, vp, vq int32
	var vr, vs, vt, vu, vv, vw, cH, vx, vy, vz, jT, vA, e9, vB, cI, jU int32
	var fa, fb, fc, vC, vD, cJ, vE, vF, vG, y, vH, jV, jW, vI, vJ, cK int32
	var jX, fd, fe, ff, vK, vL, cL, vM, vN, vO, z, vP, jY, jZ, vQ, vR int32
	var cM, j0, fg, fh, fi, vS, vT, cN, vU, vV, vW, A, vX, j1, j2, vY int32
	var vZ, cO, j3, fj, fk, fl, v0, v1, cP, v2, v3, v4, B, v5, j4, j5 int32
	var v6, v7, bs, j6, j7, j8, j9, v8, cQ, v9, fm, bt, wa, fn, ka, wb int32
	var wc, fo, kb, wd, we, fp, kc, wf, wg, kd, cR, wh, fq, ke, fr, wi int32
	var aG, wj, wk, wl, wm, wn, ae, wo, wp, wq, wr, ws, wt, wu, wv, ww int32
	var N, bu, fs, cS, ft, kf, kg, kh, fu, wx, wy, wz, wA, wB, wC, wD int32
	var fv, wE, wF, ki, wG, wH, wI, kj, kk, wJ, wK, cT, cU, fw, fx, wL int32
	var kl, wM, wN, km, wO, kn, wP, wQ, ko, wR, wS, wT, cV, fy, fz, fA int32
	var wU, wV, kp, wW, kq, wX, kr, ks, kt, ku, kv, wY, wZ, w0, w1, w2 int32
	var w3, af, w4, w5, w6, w7, q, w8, g, h, i, j, k, l, n, o int32
	var w9, xa, xb, xc, xd, xe, am, xf, xg, xh int32
	var kw, xi, xj, kx, xk, xl, ky, xm, xn, kz, xo, xp, kA, xq, xr, kB int64
	var xs, xt, kC, xu, xv, xw, xx, xy, xz, xA, xB, xC, xD, xE, xF, kD int64
	var xG, xH, kE, xI, xJ, kF, xK, xL, kG, xM, xN int64
	aH = 0
	kH = m.G1
	if kH == 2 {
		goto T
	}
	r = l0
	O = l1
	p = l2
	fB = aH
	I = aH
	fC = aH
	J = aH
	s = aH
U:
	kU = m.G1
	if kU == 2 {
		goto V
	}
	f = aH
W:
	k1 = m.G1
	if k1 == 0 {
		goto X
	}
	K = fB
	Q = fC
Y:
	k3 = m.G1
	if k3 == 0 {
		goto Z
	}
	bv = O
aa:
	k5 = m.G1
	fD = 0
	if base.B2i32(k5 == fD)|base.B2i32(f == fD) != 0 {
		goto ab
	}
	v = K
ac:
	k8 = m.G1
	if k8 == 0 {
		goto ad
	}
	fH = bv
	cX = v
ae:
	lb = m.G1
	if lb == 0 {
		goto af
	}
	bw = fH
ag:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(f == 1) != 0 {
		goto ah
	}
	C = cX
ai:
	lg = m.G1
	if lg == 0 {
		goto aj
	}
	fL = bw
	cY = C
ak:
	lj = m.G1
	if lj == 0 {
		goto al
	}
	bx = fL
am:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(f == 2) != 0 {
		goto an
	}
	D = cY
ao:
	lo = m.G1
	if lo == 0 {
		goto ap
	}
	fO = bx
	cZ = D
aq:
	lr = m.G1
	if lr == 0 {
		goto ar
	}
	by = fO
as:
	lt = m.G1
	if base.B2i32(lt == 0)|base.B2i32(f == 3) != 0 {
		goto at
	}
	E = cZ
au:
	lw = m.G1
	if lw == 0 {
		goto av
	}
	fR = by
	fS = E
aw:
	lz = m.G1
	if lz == 0 {
		goto ax
	}
	bz = fR
	bA = fS
ay:
	lA = m.G1
	if bA != 0 {
		goto az
	}
	fU = 1
aA:
	if fU != 0 {
		goto aB
	}
	a3 = bz
aC:
	ma = m.G1
	if ma == 0 {
		goto aD
	}
	bD = bA
aE:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(f == 5) != 0 {
		goto aF
	}
	t = bD
aG:
	mf = m.G1
	if mf == 0 {
		goto aH
	}
	bE = r
	c4 = p
	c5 = I
	c6 = J
aI:
	mi = m.G1
	if base.B2i32(mi == 0)|base.B2i32(f == 6) != 0 {
		goto aJ
	}
	c7 = a3
aK:
	ml = m.G1
	if ml == 0 {
		goto aL
	}
	a4 = bE
	f7 = c7
	aI = c4
	c8 = t
	c9 = c5
	da = c6
aM:
	mm = m.G1
	if mm == 0 {
		goto aN
	}
	bF = f7
aO:
	mo = m.G1
	if base.B2i32(mo == 0)|base.B2i32(f == 7) != 0 {
		goto aP
	}
	F = c8
aQ:
	mr = m.G1
	if mr == 0 {
		goto aR
	}
	aJ = a4
	ga = bF
	aK = aI
	db = F
	dc = c9
	dd = da
aS:
	mu = m.G1
	if mu == 0 {
		goto aT
	}
	bG = ga
aU:
	mw = m.G1
	if base.B2i32(mw == 0)|base.B2i32(f == 8) != 0 {
		goto aV
	}
	w = db
aW:
	mz = m.G1
	if mz == 0 {
		goto aX
	}
	c = aJ
	d = bG
	e = aK
	gd = w
	ge = dc
	gf = dd
aY:
	mD = m.G1
	if mD == 0 {
		goto aZ
	}
	x = gd
	ah = ge
	an = gf
a0:
	mF = m.G1
	if mF == 0 {
		goto a1
	}
	bH = ah
	ao = an
a2:
	mH = m.G1
	if mH == 0 {
		goto a3
	}
	ap = bH
a4:
	mV = m.G1
	if mV == 0 {
		goto a5
	}
	aL = x
a6:
	mX = m.G1
	if base.B2i32(mX == 0)|base.B2i32(f == 9) != 0 {
		goto a7
	}
	bO = ap
a8:
	nD = m.G1
	if bO != 0 {
		goto a9
	}
	gQ = 1
ba:
	if gQ == 0 {
		q = aL
		goto b
	}
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(f == 10) != 0 {
		goto bb
	}
	dO = bO
bc:
	on = m.G1
	if dO != 0 {
		goto bd
	}
	g9 = 1
be:
	if g9 == 0 {
		q = aL
		goto b
	}
	bQ = aL
	bR = dO
h:
	oo = m.G1
	if oo == 0 {
		goto bf
	}
	dP = bQ
	dQ = bR
bg:
	oq = m.G1
	if base.B2i32(oq == 0)|base.B2i32(f == 11) != 0 {
		goto bh
	}
	dS = dP
bi:
	oZ = m.G1
	if oZ == 0 {
		q = dS
		goto b
	}
	ba = dS
	bX = dQ
i:
	o0 = m.G1
	if o0 == 0 {
		goto bj
	}
	b3 = bX
bk:
	o9 = m.G1
	if o9 == 0 {
		goto bl
	}
	d0 = ba
	d1 = b3
bm:
	pb = m.G1
	if base.B2i32(pb == 0)|base.B2i32(f == 12) != 0 {
		goto bn
	}
	d3 = d0
bo:
	pK = m.G1
	if pK == 0 {
		q = d3
		goto b
	}
	at = d3
	hI = d1
bp:
	pL = m.G1
	if pL == 0 {
		goto bq
	}
	P = hI
	V = ao
	G = s
br:
	pM = m.G1
	if pM == 0 {
		goto bs
	}
	b9 = at
bt:
	pO = m.G1
	if base.B2i32(pO == 0)|base.B2i32(f == 13) != 0 {
		goto bu
	}
	cd = b9
bv:
	qv = m.G1
	if qv == 0 {
		goto bw
	}
	h4 = cd
	h5 = P
	h6 = V
bx:
	aT = h4
	H = h5
	u = h6
c:
	qx = m.G1
	if qx == 0 {
		goto by
	}
	bi = aT
	bj = H
bz:
	qC = m.G1
	if base.B2i32(qC == 0)|base.B2i32(f == 14) != 0 {
		goto bA
	}
	es = d
bB:
	rl = m.G1
	if rl == 0 {
		goto bC
	}
	et = es
	cg = bi
bD:
	rm = m.G1
	if base.B2i32(rm == 0)|base.B2i32(f == 15) != 0 {
		goto bE
	}
bF:
	sc = m.G1
	if sc == 0 {
		q = cg
		goto b
	}
	aW = et
	iL = cg
	eD = bj
	bl = u
bG:
	sd = m.G1
	if sd != 0 {
		goto bH
	}
	az = 0
bI:
	se = m.G1
	if base.B2i32(se == 0)|base.B2i32(f == 16) != 0 {
		goto bJ
	}
	co = eD
bK:
	sU = m.G1
	if co != 0 {
		goto bL
	}
	i9 = 1
bM:
	if i9 == 0 {
		q = az
		goto b
	}
	sV = m.G1
	if base.B2i32(sV == 0)|base.B2i32(f == 17) != 0 {
		goto bN
	}
	cq = co
bO:
	tE = m.G1
	if cq != 0 {
		goto bP
	}
	js = 1
bQ:
	if js == 0 {
		q = az
		goto b
	}
	tF = m.G1
	if base.B2i32(tF == 0)|base.B2i32(f == 18) != 0 {
		goto bR
	}
	bo = az
bS:
	ue = m.G1
	if ue == 0 {
		goto bT
	}
	jB = aW
	jC = bo
	cv = cq
	cw = bl
bU:
	uh = m.G1
	if uh == 0 {
		goto bV
	}
	a2 = jB
	cx = jC
bW:
	uj = m.G1
	if uj == 0 {
		goto bX
	}
	cy = cx
bY:
	um = m.G1
	if base.B2i32(um == 0)|base.B2i32(f == 19) != 0 {
		goto bZ
	}
b0:
	uo = m.G1
	if uo == 0 {
		goto b1
	}
	jE = cy
b2:
	cz = jE
b3:
	uq = m.G1
	if base.B2i32(uq == 0)|base.B2i32(f == 20) != 0 {
		goto b4
	}
	bq = cz
b5:
	uZ = m.G1
	if uZ == 0 {
		goto b6
	}
	al = a2
	aD = bq
	aE = cv
	aF = cw
d:
	u2 = m.G1
	if base.B2i32(u2 == 0)|base.B2i32(f == 21) != 0 {
		goto b7
	}
	e9 = aD
b8:
	vB = m.G1
	if vB == 0 {
		q = e9
		goto b
	}
	cI = al
	jU = e9
	fa = aE
	fb = aF
	fc = G
b9:
	vC = m.G1
	if vC == 0 {
		goto ca
	}
	cJ = jU
cb:
	vE = m.G1
	if base.B2i32(vE == 0)|base.B2i32(f == 22) != 0 {
		goto cc
	}
	y = cJ
cd:
	vH = m.G1
	if vH == 0 {
		goto ce
	}
	cK = cI
	jX = y
	fd = fa
	fe = fb
	ff = fc
cf:
	vK = m.G1
	if vK == 0 {
		goto cg
	}
	cL = jX
ch:
	vM = m.G1
	if base.B2i32(vM == 0)|base.B2i32(f == 23) != 0 {
		goto ci
	}
	z = cL
cj:
	vP = m.G1
	if vP == 0 {
		goto ck
	}
	cM = cK
	j0 = z
	fg = fd
	fh = fe
	fi = ff
cl:
	vS = m.G1
	if vS == 0 {
		goto cm
	}
	cN = j0
cn:
	vU = m.G1
	if base.B2i32(vU == 0)|base.B2i32(f == 24) != 0 {
		goto co
	}
	A = cN
cp:
	vX = m.G1
	if vX == 0 {
		goto cq
	}
	cO = cM
	j3 = A
	fj = fg
	fk = fh
	fl = fi
cr:
	v0 = m.G1
	if v0 == 0 {
		goto cs
	}
	cP = j3
ct:
	v2 = m.G1
	if base.B2i32(v2 == 0)|base.B2i32(f == 25) != 0 {
		goto cu
	}
	B = cP
cv:
	v5 = m.G1
	if v5 == 0 {
		goto cw
	}
	bs = cO
	j6 = B
	j7 = fj
	j8 = fk
	j9 = fl
cx:
	v8 = m.G1
	if v8 == 0 {
		goto cy
	}
	fr = j6
cz:
	wi = m.G1
	if base.B2i32(wi == 0)|base.B2i32(f == 26) != 0 {
		goto cA
	}
cB:
	q = fr
b:
	w8 = m.G1
	if w8 == 0 {
		goto cC
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK - 32
	kL = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(kL)))
	kM = *(*int32)(unsafe.Add(a, uint32(ag)))
	kN = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	kO = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	kP = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	kQ = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	kR = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	kS = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	kT = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	r = kM
	O = kT
	p = kN
	fB = kO
	I = kP
	fC = kQ
	J = kR
	s = kS
	goto U
a:
	w9 = m.G2
	xa = *(*int32)(unsafe.Add(a, uint32(w9)))
	*(*int32)(unsafe.Add(a, uint32(xa))) = o
	xb = m.G2
	xc = m.G2
	xd = *(*int32)(unsafe.Add(a, uint32(xc)))
	*(*int32)(unsafe.Add(a, uint32(xb))) = xd + 4
	xe = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(xe)))
	*(*int32)(unsafe.Add(a, uint32(am))) = g
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(am)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(am)+28)) = n
	xf = m.G2
	xg = m.G2
	xh = *(*int32)(unsafe.Add(a, uint32(xg)))
	*(*int32)(unsafe.Add(a, uint32(xf))) = xh + 32
	m.StepsLeft = b
	return 0
V:
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX - 4
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	f = k0
	goto W
X:
	k2 = m.G0
	cW = k2 - 16
	m.G0 = cW
	*(*int32)(unsafe.Add(a, uint32(cW)+12)) = 0
	K = O - 288
	Q = cW
	goto Y
Z:
	switch K {
	case 0:
	case 1:
		fH = O
		cX = K
		goto ae
	case 2:
		fL = O
		cY = K
		goto ak
	case 3:
		fO = O
		cZ = K
		goto aq
	default:
		c = r
		d = O
		e = p
		gd = K
		ge = I
		gf = J
		goto aY
	case 16:
		a4 = r
		f7 = O
		aI = p
		c8 = K
		c9 = I
		da = J
		goto aM
	case 17:
		fR = O
		fS = K
		goto aw
	case 18:
		aJ = r
		ga = O
		aK = p
		db = K
		dc = I
		dd = J
		goto aS
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(r+204)))
	bv = k4
	goto aa
ab:
	m.StepsLeft = b - 1
	k6 = Fn7281(m, bv, 94, 28, 4)
	a = m.M
	b = m.StepsLeft
	k7 = m.G1
	if k7 == 1 {
		g = r
		h = bv
		i = p
		j = K
		k = I
		l = J
		n = s
		o = 0
		goto a
	}
	v = k6
	goto ac
ad:
	kw = 0
	*(*int64)(unsafe.Add(a, uint32(v+4))) = kw
	*(*int64)(unsafe.Add(a, uint32(v+12))) = kw
	*(*int32)(unsafe.Add(a, uint32(v+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(v))) = 24064
	xi = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(v+12))) = xi
	xj = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(v+4))) = xj
	fE = 1
	*(*int32)(unsafe.Add(a, uint32(v+24))) = fE
	fF = r + 208
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(v+20))) = fG
	*(*int32)(unsafe.Add(a, uint32(fF))) = fG + fE
	k9 = *(*int32)(unsafe.Add(a, uint32(v)))
	la = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k9&32767 | la<<15
	q = v
	goto b
af:
	lc = *(*int32)(unsafe.Add(a, uint32(r+204)))
	bw = lc
	goto ag
ah:
	m.StepsLeft = b - 1
	le = Fn7281(m, bw, 95, 24, 4)
	a = m.M
	b = m.StepsLeft
	fI = 1
	lf = m.G1
	if lf == fI {
		g = r
		h = bw
		i = p
		j = cX
		k = I
		l = J
		n = s
		o = fI
		goto a
	}
	C = le
	goto ai
aj:
	kx = 0
	*(*int64)(unsafe.Add(a, uint32(C+4))) = kx
	*(*int64)(unsafe.Add(a, uint32(C+12))) = kx
	*(*int32)(unsafe.Add(a, uint32(C+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(C))) = 24320
	xk = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(C+12))) = xk
	xl = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(C+4))) = xl
	fJ = r + 208
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(C+20))) = fK
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fK + 1
	lh = *(*int32)(unsafe.Add(a, uint32(C)))
	li = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(C))) = lh&32767 | li<<15
	q = C
	goto b
al:
	lk = *(*int32)(unsafe.Add(a, uint32(r+204)))
	bx = lk
	goto am
an:
	m.StepsLeft = b - 1
	lm = Fn7281(m, bx, 96, 24, 4)
	a = m.M
	b = m.StepsLeft
	ln = m.G1
	if ln == 1 {
		g = r
		h = bx
		i = p
		j = cY
		k = I
		l = J
		n = s
		o = 2
		goto a
	}
	D = lm
	goto ao
ap:
	ky = 0
	*(*int64)(unsafe.Add(a, uint32(D+4))) = ky
	*(*int64)(unsafe.Add(a, uint32(D+12))) = ky
	*(*int32)(unsafe.Add(a, uint32(D+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(D))) = 24576
	xm = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(D+12))) = xm
	xn = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(D+4))) = xn
	fM = r + 208
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(D+20))) = fN
	*(*int32)(unsafe.Add(a, uint32(fM))) = fN + 1
	lp = *(*int32)(unsafe.Add(a, uint32(D)))
	lq = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(D))) = lp&32767 | lq<<15
	q = D
	goto b
ar:
	ls = *(*int32)(unsafe.Add(a, uint32(r+204)))
	by = ls
	goto as
at:
	m.StepsLeft = b - 1
	lu = Fn7281(m, by, 97, 24, 4)
	a = m.M
	b = m.StepsLeft
	lv = m.G1
	if lv == 1 {
		g = r
		h = by
		i = p
		j = cZ
		k = I
		l = J
		n = s
		o = 3
		goto a
	}
	E = lu
	goto au
av:
	kz = 0
	*(*int64)(unsafe.Add(a, uint32(E+4))) = kz
	*(*int64)(unsafe.Add(a, uint32(E+12))) = kz
	*(*int32)(unsafe.Add(a, uint32(E+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(E))) = 24832
	xo = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(E+12))) = xo
	xp = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(E+4))) = xp
	fP = r + 208
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(E+20))) = fQ
	*(*int32)(unsafe.Add(a, uint32(fP))) = fQ + 1
	lx = *(*int32)(unsafe.Add(a, uint32(E)))
	ly = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(E))) = lx&32767 | ly<<15
	q = E
	goto b
ax:
	fT = *(*int32)(unsafe.Add(a, uint32(r+152)))
	bz = fT
	bA = base.B2i32(fT != 2)
	goto ay
az:
	fU = lA
	goto aA
aB:
	lB = m.G1
	if base.B2i32(lB == 0)|base.B2i32(f == 4) != 0 {
		goto cD
	}
	f1 = bz
cE:
	a3 = f1
	goto aC
cD:
	bB = 0
	lC = m.G1
	if lC == 2 {
		goto cF
	}
	bC = bB
	c1 = bB
	fV = bB
cG:
	lK = m.G1
	if lK == 2 {
		goto cH
	}
	fW = bB
cI:
	lR = m.G1
	if lR == 0 {
		goto cJ
	}
	c2 = fV
cK:
	lT = m.G1
	fX = 0
	if base.B2i32(lT == fX)|base.B2i32(fW == fX) != 0 {
		goto cL
	}
	fZ = bC
cM:
	lW = m.G1
	if lW == 0 {
		goto cN
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	l9 = m.G1
	if l9 == 1 {
		g = r
		h = bz
		i = p
		j = bA
		k = I
		l = J
		n = s
		o = 4
		goto a
	}
	f1 = f0
	goto cE
cF:
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF - 12
	lG = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(lG)))
	lH = *(*int32)(unsafe.Add(a, uint32(c0)))
	lI = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	lJ = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	bC = lH
	c1 = lI
	fV = lJ
	goto cG
cO:
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = fY
	lZ = m.G2
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l4 + 4
	l5 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = bC
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = c1
	*(*int32)(unsafe.Add(a, uint32(c3)+8)) = c2
	l6 = m.G2
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = l8 + 12
	f0 = 0
	goto r
cH:
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN - 4
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	fW = lQ
	goto cI
cJ:
	lS = *(*int32)(unsafe.Add(a, _consts[37]))
	c2 = lS
	goto cK
cL:
	fY = 0
	m.StepsLeft = b - 1
	lU = Fn9419(m, c2, bC, c1, fY)
	a = m.M
	b = m.StepsLeft
	lV = m.G1
	if lV == 1 {
		goto cO
	}
	fZ = lU
	goto cM
cN:
	f0 = fZ
	goto r
aD:
	mb = *(*int32)(unsafe.Add(a, uint32(r+204)))
	bD = mb
	goto aE
aF:
	m.StepsLeft = b - 1
	md = Fn7281(m, bD, 110, 28, 4)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == 1 {
		g = r
		h = a3
		i = p
		j = bD
		k = I
		l = J
		n = s
		o = 5
		goto a
	}
	t = md
	goto aG
aH:
	kA = 0
	*(*int64)(unsafe.Add(a, uint32(t+4))) = kA
	*(*int64)(unsafe.Add(a, uint32(t+12))) = kA
	*(*int32)(unsafe.Add(a, uint32(t+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(t))) = 28160
	xq = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(t+12))) = xq
	xr = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(t+4))) = xr
	f2 = t + 20
	f3 = r + 208
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4
	f5 = f4 + 1
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5
	mg = *(*int32)(unsafe.Add(a, uint32(p)))
	f6 = mg << 15
	mh = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = f6 | mh&32767
	bE = t + 24
	c4 = f6
	c5 = f5
	c6 = f2
	goto aI
aJ:
	m.StepsLeft = b - 1
	mj = Fn7666(m, t, a3)
	a = m.M
	b = m.StepsLeft
	mk = m.G1
	if mk == 1 {
		g = bE
		h = a3
		i = c4
		j = t
		k = c5
		l = c6
		n = s
		o = 6
		goto a
	}
	c7 = mj
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(bE))) = c7
	q = t
	goto b
aN:
	mn = *(*int32)(unsafe.Add(a, uint32(a4+204)))
	bF = mn
	goto aO
aP:
	m.StepsLeft = b - 1
	mp = Fn7281(m, bF, 109, 24, 4)
	a = m.M
	b = m.StepsLeft
	mq = m.G1
	if mq == 1 {
		g = a4
		h = bF
		i = aI
		j = c8
		k = c9
		l = da
		n = s
		o = 7
		goto a
	}
	F = mp
	goto aQ
aR:
	kB = 0
	*(*int64)(unsafe.Add(a, uint32(F+4))) = kB
	*(*int64)(unsafe.Add(a, uint32(F+12))) = kB
	*(*int32)(unsafe.Add(a, uint32(F+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(F))) = 27904
	xs = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	*(*int64)(unsafe.Add(a, uint32(F+12))) = xs
	xt = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(F+4))) = xt
	f8 = a4 + 208
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(F+20))) = f9
	*(*int32)(unsafe.Add(a, uint32(f8))) = f9 + 1
	ms = *(*int32)(unsafe.Add(a, uint32(F)))
	mt = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ms&32767 | mt<<15
	q = F
	goto b
aT:
	mv = *(*int32)(unsafe.Add(a, uint32(aJ+204)))
	bG = mv
	goto aU
aV:
	m.StepsLeft = b - 1
	mx = Fn7281(m, bG, 111, 28, 4)
	a = m.M
	b = m.StepsLeft
	my = m.G1
	if my == 1 {
		g = aJ
		h = bG
		i = aK
		j = db
		k = dc
		l = dd
		n = s
		o = 8
		goto a
	}
	w = mx
	goto aW
aX:
	kC = 0
	*(*int64)(unsafe.Add(a, uint32(w+4))) = kC
	*(*int64)(unsafe.Add(a, uint32(w+12))) = kC
	*(*int32)(unsafe.Add(a, uint32(w+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(w))) = 28416
	xu = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	*(*int64)(unsafe.Add(a, uint32(w+12))) = xu
	xv = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(w+4))) = xv
	gb = aJ + 208
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(w+20))) = gc
	mA = *(*int32)(unsafe.Add(a, uint32(aJ+156)))
	*(*int32)(unsafe.Add(a, uint32(w+24))) = mA
	*(*int32)(unsafe.Add(a, uint32(gb))) = gc + 1
	mB = *(*int32)(unsafe.Add(a, uint32(w)))
	mC = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(w))) = mB&32767 | mC<<15
	q = w
	goto b
aZ:
	gg = d & 14
	mE = base.B2i32(174 < uint32(d))
	if 174 < uint32(d) {
		goto cP
	}
	gh = -1
cQ:
	x = gg
	ah = gh
	an = mE
	goto a0
cP:
	gh = int32(uint32(gg) >> 1)
	goto cQ
a1:
	switch ah {
	case 0:
	case 1:
		cK = d
		jX = x
		fd = ah
		fe = an
		ff = s
		goto cf
	default:
		bs = d
		j6 = x
		j7 = ah
		j8 = an
		j9 = s
		goto cx
	case 3:
		cI = d
		jU = x
		fa = ah
		fb = an
		fc = s
		goto b9
	case 5:
		cM = d
		j0 = x
		fg = ah
		fh = an
		fi = s
		goto cl
	case 6:
		cO = d
		j3 = x
		fj = ah
		fk = an
		fl = s
		goto cr
	}
	mG = *(*int32)(unsafe.Add(a, uint32(c+128)))
	gi = *(*int32)(unsafe.Add(a, uint32(mG+4)))
	bH = gi
	ao = base.B2i32(uint32(gi) < 2)
	goto a2
a3:
	if ao != 0 {
		ba = x
		bX = bH
		goto i
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bH+12)))
	mI = base.B2i32(gj == 0)
	if gj == 0 {
		ba = x
		bX = mI
		goto i
	}
	de = Q + 12
	df = *(*int32)(unsafe.Add(a, uint32(c+128)))
	dg = *(*int32)(unsafe.Add(a, uint32(df+4)))
	if 2 <= uint32(dg) {
		goto cR
	}
	gr = dg
cS:
	gs = 0
	if gr != 1 {
		a7 = gs
		goto e
	}
	if uint32(d) < 3904 {
		goto s
	}
	if d&14 != 0 {
		goto s
	}
	if 4294967285 < uint32(int32(uint32(d)>>4)-253) {
		a7 = gs
		goto e
	}
s:
	mR = *(*int32)(unsafe.Add(a, uint32(c+236)))
	m.StepsLeft = b - 1
	mS = Fn6675(m, d, mR)
	a = m.M
	b = m.StepsLeft
	bK = mS
t:
	mU = base.B2i32(bK == 0)
	if bK == 0 {
		ba = x
		bX = mU
		goto i
	}
	ap = base.B2i32(uint32(d) < 3904)
	goto a4
e:
	bK = a7
	goto t
cT:
	dl = 1
	if de == 0 {
		a7 = dl
		goto e
	}
	if a5 == 0 {
		a7 = dl
		goto e
	}
	mT = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(de))) = mT + bJ
	a7 = dl
	goto e
cR:
	mJ = *(*int32)(unsafe.Add(a, uint32(df+8)))
	mK = *(*int32)(unsafe.Add(a, uint32(df)))
	a5 = mJ
	bI = dg
	a6 = mK
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a6) < 2 {
		goto u
	}
	gk = *(*int32)(unsafe.Add(a, uint32(a6+4)))
	if gk <= 0 {
		goto u
	}
	mL = *(*int32)(unsafe.Add(a, uint32(a6)))
	dh = mL
	gl = gk
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mM = *(*int32)(unsafe.Add(a, uint32(dh)))
	if d == mM {
		goto cW
	}
	gm = gl - 1
	if gm != 0 {
		dh = dh + 4
		gl = gm
		goto cV
	}
u:
	gn = *(*int32)(unsafe.Add(a, uint32(bI+4)))
	if 0 < gn {
		goto cX
	}
cY:
	di = *(*int32)(unsafe.Add(a, uint32(bI+12)))
	dj = 0
	if de == dj {
		dk = dj
		goto v
	}
	if a5 == 0 {
		dk = dj
		goto v
	}
	mP = *(*int32)(unsafe.Add(a, uint32(a5+12)))
	dk = mP
v:
	mQ = *(*int32)(unsafe.Add(a, uint32(a6+12)))
	if 1 < uint32(di) {
		a5 = dk
		bI = di
		a6 = mQ
		goto cU
	}
	gr = di
	goto cS
cW:
	bK = 1
	goto t
cX:
	mN = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = 0
	gp = gn
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mO = *(*int32)(unsafe.Add(a, uint32(bJ+mN)))
	if mO == d {
		goto cT
	}
	gq = gp - 1
	if gq != 0 {
		bJ = bJ + 4
		gp = gq
		goto cZ
	}
	goto cY
a5:
	if ap != 0 {
		bQ = x
		bR = ap
		goto h
	}
	if x != 0 {
		bQ = x
		bR = ap
		goto h
	}
	mW = base.B2i32(uint32(int32(uint32(d)>>4)-253) < 4294967286)
	if uint32(int32(uint32(d)>>4)-253) < 4294967286 {
		bQ = mW
		bR = ap
		goto h
	}
	aL = 0
	goto a6
a7:
	aM = 0
	mY = m.G1
	if mY == 2 {
		goto c0
	}
	R = c
	gt = aM
	gu = aM
	gv = aM
	gw = aM
	gx = aM
c1:
	m9 = m.G1
	if m9 == 2 {
		goto c2
	}
	dm = aM
c3:
	ng = m.G1
	if ng == 0 {
		goto c4
	}
	dn = gt
	a8 = gu
	ai = gv
	do = gw
	dp = gx
c5:
	ni = m.G1
	if ni == 0 {
		goto c6
	}
	ds = dn
	bM = a8
	dt = do
	du = dp
c7:
	nk = m.G1
	gF = 0
	if base.B2i32(nk == gF)|base.B2i32(dm == gF) != 0 {
		goto c8
	}
c9:
	nm = m.G1
	if nm == 0 {
		goto da
	}
	dx = R
	dy = ds
	dz = bM
	dA = dt
	dB = du
db:
	nq = m.G1
	if base.B2i32(nq == 0)|base.B2i32(dm == 1) != 0 {
		goto dc
	}
dd:
	bN = dy
j:
	ns = m.G1
	if ns == 0 {
		goto de
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	nC = m.G1
	if nC == 1 {
		g = c
		h = d
		i = e
		j = aL
		k = ap
		l = ao
		n = s
		o = 9
		goto a
	}
	bO = gP
	goto a8
c0:
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 - 24
	m2 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(m2)))
	m3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	m4 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	m5 = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	m6 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	m7 = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	m8 = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	R = m3
	gt = m8
	gu = m4
	gv = m5
	gw = m6
	gx = m7
	goto c1
x:
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(nu))) = gO
	nv = m.G2
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nv))) = nx + 4
	ny = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = gJ
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = gL
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = gM
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = gN
	*(*int32)(unsafe.Add(a, uint32(aO)+20)) = gK
	nz = m.G2
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = nB + 24
	gP = 0
	goto w
c2:
	na = m.G2
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(na))) = nc - 4
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	dm = nf
	goto c3
c4:
	nh = m.G0
	gy = 16
	gz = nh - gy
	m.G0 = gz
	gA = *(*int32)(unsafe.Add(a, uint32(R+128)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA+gy)))
	gC = *(*int32)(unsafe.Add(a, uint32(gA+20)))
	gD = 0
	dn = gD
	a8 = gB
	ai = gz
	do = gC
	dp = base.B2i32(gB|gC == gD)
	goto c5
c6:
	if dp != 0 {
		bN = dn
		goto j
	}
	if a8 != 0 {
		goto df
	}
	dq = 16828563
dg:
	gE = *(*int32)(unsafe.Add(a, uint32(R+148)))
	if a8 != 0 {
		goto dh
	}
	bL = do
di:
	if bL != 0 {
		goto dj
	}
	dr = -1
dk:
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = dr
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = gE
	*(*int32)(unsafe.Add(a, uint32(ai))) = dq
	ds = dq
	bM = bL
	dt = dr
	du = gE
	goto c7
df:
	dq = 16826120
	goto dg
dh:
	bL = a8
	goto di
dj:
	nj = *(*int32)(unsafe.Add(a, uint32(bL)))
	dr = nj >> 15
	goto dk
c8:
	gG = 0
	m.StepsLeft = b - 1
	Fn7710(m, R, gG, 16875291, ai)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		gJ = R
		gK = ds
		gL = bM
		gM = dt
		gN = du
		gO = gG
		goto x
	}
	goto c9
da:
	dv = 1
	dw = bM + 4
	if dw == 0 {
		bN = dv
		goto j
	}
	gH = *(*int32)(unsafe.Add(a, uint32(R+144)))
	nn = *(*int32)(unsafe.Add(a, uint32(dw)))
	if gH != nn {
		bN = dv
		goto j
	}
	no = *(*int32)(unsafe.Add(a, uint32(R+260)))
	np = *(*int32)(unsafe.Add(a, uint32(R+28)))
	dx = np
	dy = dv
	dz = dw
	dA = gH
	dB = no
	goto db
dc:
	m.StepsLeft = b - 1
	Fn7846(m, ai, dB, dz, dA, dx)
	a = m.M
	b = m.StepsLeft
	gI = 1
	nr = m.G1
	if nr == gI {
		gJ = dx
		gK = dy
		gL = dz
		gM = dA
		gN = dB
		gO = gI
		goto x
	}
	goto dd
de:
	m.G0 = ai + 16
	gP = bN
	goto w
a9:
	gQ = nD
	goto ba
bb:
	aq = 0
	nF = m.G1
	if nF == 2 {
		goto dl
	}
	S = c
	dC = aq
	gR = aq
	gS = aq
	gT = aq
	gU = aq
	dD = aq
dm:
	nR = m.G1
	if nR == 2 {
		goto dn
	}
	dE = aq
do:
	nY = m.G1
	if nY == 0 {
		goto dp
	}
	aP = gR
	aQ = gS
dq:
	n2 = m.G1
	if n2 == 0 {
		goto dr
	}
	dF = gT
	dG = gU
ds:
	n4 = m.G1
	gY = 0
	if base.B2i32(n4 == gY)|base.B2i32(dE == gY) != 0 {
		goto dt
	}
du:
	n6 = m.G1
	if n6 == 0 {
		goto dv
	}
	dJ = dC
	dK = aP
	dL = dF
	dM = dG
	dN = dD
dw:
	oa = m.G1
	if base.B2i32(oa == 0)|base.B2i32(dE == 1) != 0 {
		goto dx
	}
dy:
	bP = dL
k:
	oc = m.G1
	if oc == 0 {
		goto dz
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	om = m.G1
	if om == 1 {
		g = c
		h = d
		i = e
		j = aL
		k = bO
		l = ao
		n = s
		o = 10
		goto a
	}
	dO = g8
	goto bc
dl:
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI - 28
	nJ = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nK = *(*int32)(unsafe.Add(a, uint32(ar)))
	nL = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	nM = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	nN = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	nO = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	nP = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	nQ = *(*int32)(unsafe.Add(a, uint32(ar)+24))
	S = nK
	dC = nQ
	gR = nL
	gS = nM
	gT = nN
	gU = nO
	dD = nP
	goto dm
z:
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = g7
	of = m.G2
	og = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(of))) = oh + 4
	oi = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(as))) = S
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = g3
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = g4
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = g5
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = g6
	*(*int32)(unsafe.Add(a, uint32(as)+24)) = g2
	oj = m.G2
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(oj))) = ol + 28
	g8 = 0
	goto y
dn:
	nS = m.G2
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = nU - 4
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	dE = nX
	goto do
dp:
	nZ = m.G0
	gV = nZ - 16
	m.G0 = gV
	n0 = *(*int32)(unsafe.Add(a, uint32(S+128)))
	n1 = *(*int32)(unsafe.Add(a, uint32(n0+28)))
	aP = n1
	aQ = gV
	goto dq
dr:
	if aP != 0 {
		gW = *(*int32)(unsafe.Add(a, uint32(S+148)))
		n3 = *(*int32)(unsafe.Add(a, uint32(aP)))
		gX = n3 >> 15
		*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = gX
		*(*int32)(unsafe.Add(a, uint32(aQ))) = gW
		dF = gW
		dG = gX
		goto ds
	}
	bP = 0
	goto k
dt:
	gZ = 0
	m.StepsLeft = b - 1
	Fn7710(m, S, gZ, 16875494, aQ)
	a = m.M
	b = m.StepsLeft
	n5 = m.G1
	if n5 == 1 {
		g2 = dC
		g3 = aP
		g4 = dF
		g5 = dG
		g6 = dD
		g7 = gZ
		goto z
	}
	goto du
dv:
	dH = 1
	dI = aP + 4
	if dI == 0 {
		bP = dH
		goto k
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(S+144)))
	n7 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if g0 != n7 {
		bP = dH
		goto k
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(S+260)))
	n9 = *(*int32)(unsafe.Add(a, uint32(S+28)))
	dJ = n9
	dK = dI
	dL = dH
	dM = g0
	dN = n8
	goto dw
dx:
	m.StepsLeft = b - 1
	Fn7846(m, S, dN, dK, dM, dJ)
	a = m.M
	b = m.StepsLeft
	g1 = 1
	ob = m.G1
	if ob == g1 {
		g2 = dJ
		g3 = dK
		g4 = dL
		g5 = dM
		g6 = dN
		g7 = g1
		goto z
	}
	goto dy
dz:
	m.G0 = aQ + 16
	g8 = bP
	goto y
bd:
	g9 = on
	goto be
bf:
	bS = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	ha = 0
	hb = base.B2i32(bS == ha)
	if hb == ha {
		goto dA
	}
	hd = hb
dB:
	dP = bS
	dQ = hd
	goto bg
dA:
	op = *(*int32)(unsafe.Add(a, uint32(bS)))
	hc = op | -2147483648
	*(*int32)(unsafe.Add(a, uint32(bS))) = hc
	hd = hc
	goto dB
bh:
	he = 0
	or = m.G1
	if or == 2 {
		goto dC
	}
	bU = c
	dR = d
	a9 = e
	hf = he
dD:
	oA = m.G1
	if oA == 2 {
		goto dE
	}
	hg = he
dF:
	oH = m.G1
	if oH == 0 {
		goto dG
	}
	bV = hf
dH:
	oJ = m.G1
	hh = 0
	if base.B2i32(oJ == hh)|base.B2i32(hg == hh) != 0 {
		goto dI
	}
	T = bV
dJ:
	oM = m.G1
	if oM == 0 {
		goto dK
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	oY = m.G1
	if oY == 1 {
		g = c
		h = d
		i = e
		j = dP
		k = dQ
		l = ao
		n = s
		o = 11
		goto a
	}
	dS = hk
	goto bi
dC:
	os = m.G2
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(os))) = ou - 16
	ov = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(ov)))
	ow = *(*int32)(unsafe.Add(a, uint32(bT)))
	ox = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	oy = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	oz = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	bU = ow
	dR = ox
	a9 = oy
	hf = oz
	goto dD
dL:
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = 0
	oR = m.G2
	oS = m.G2
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	*(*int32)(unsafe.Add(a, uint32(oR))) = oT + 4
	oU = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bU
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = dR
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = bV
	oV = m.G2
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = oX + 16
	hk = 0
	goto A
dE:
	oB = m.G2
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = oD - 4
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	hg = oG
	goto dF
dG:
	oI = *(*int32)(unsafe.Add(a, uint32(bU+204)))
	bV = oI
	goto dH
dI:
	m.StepsLeft = b - 1
	oK = Fn7281(m, bV, 49, 28, 4)
	a = m.M
	b = m.StepsLeft
	oL = m.G1
	if oL == 1 {
		goto dL
	}
	T = oK
	goto dJ
dK:
	m.StepsLeft = b - 1
	Fn7278(m, T, 49)
	a = m.M
	b = m.StepsLeft
	xw = *(*int64)(unsafe.Add(a, uint32(a9)+8))
	*(*int64)(unsafe.Add(a, uint32(T+12))) = xw
	xx = *(*int64)(unsafe.Add(a, uint32(a9)))
	*(*int64)(unsafe.Add(a, uint32(T+4))) = xx
	*(*int32)(unsafe.Add(a, uint32(T+24))) = dR
	hi = bU + 208
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(T+20))) = hj
	*(*int32)(unsafe.Add(a, uint32(hi))) = hj + 1
	oN = *(*int32)(unsafe.Add(a, uint32(T)))
	oO = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(T))) = oN&32767 | oO<<15
	hk = T
	goto A
bj:
	hl = Q + 12
	dT = 0
	dU = *(*int32)(unsafe.Add(a, uint32(c+128)))
	hm = *(*int32)(unsafe.Add(a, uint32(dU)))
	hn = *(*int32)(unsafe.Add(a, uint32(dU+8)))
	ho = *(*int32)(unsafe.Add(a, uint32(dU+4)))
	if ho == dT {
		goto dM
	}
	dV = hm
	bY = hn
	dW = ho
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(dW+12)))
	if 2 <= uint32(bZ) {
		goto dO
	}
	if bZ != 1 {
		bb = dV
		b0 = bY
		bc = dW
		goto l
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(c+236)))
	m.StepsLeft = b - 1
	o3 = Fn6676(m, d, o2)
	a = m.M
	b = m.StepsLeft
	b2 = o3
m:
	b3 = base.B2i32(b2 == 0)
	goto bk
l:
	if uint32(bb) < 2 {
		goto B
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bb+4)))
	if hq <= 0 {
		goto B
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(bb)))
	dY = o4
	hr = hq
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(dY)))
	if d == o5 {
		goto dQ
	}
	hs = hr - 1
	if hs != 0 {
		dY = dY + 4
		hr = hs
		goto dP
	}
B:
	ht = 0
	if uint32(bc) < 2 {
		bd = ht
		goto f
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bc+4)))
	if hu <= 0 {
		bd = ht
		goto f
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(bc)))
	b1 = 0
	hv = hu
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(b1+o6)))
	if o7 == d {
		goto dS
	}
	hw = hv - 1
	if hw != 0 {
		b1 = b1 + 4
		hv = hw
		goto dR
	}
	b2 = 0
	goto m
dM:
	bb = hm
	b0 = hn
	bc = dT
	goto l
dO:
	hp = *(*int32)(unsafe.Add(a, uint32(dV+12)))
	if bY != 0 {
		goto dT
	}
	dX = 0
dU:
	if bZ != 0 {
		dV = hp
		bY = dX
		dW = bZ
		goto dN
	}
	bb = hp
	b0 = dX
	bc = dT
	goto l
dT:
	o1 = *(*int32)(unsafe.Add(a, uint32(bY+12)))
	dX = o1
	goto dU
dQ:
	b2 = 1
	goto m
f:
	b2 = bd
	goto m
dS:
	dZ = 1
	if hl == 0 {
		bd = dZ
		goto f
	}
	if b0 == 0 {
		bd = dZ
		goto f
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = o8 + b1
	bd = dZ
	goto f
bl:
	if b3 != 0 {
		at = ba
		hI = b3
		goto bp
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	hx = 0
	hy = base.B2i32(b4 == hx)
	if hy == hx {
		goto dV
	}
	hA = hy
dW:
	d0 = b4
	d1 = hA
	goto bm
dV:
	pa = *(*int32)(unsafe.Add(a, uint32(b4)))
	hz = pa | -2147483648
	*(*int32)(unsafe.Add(a, uint32(b4))) = hz
	hA = hz
	goto dW
bn:
	hB = 0
	pc = m.G1
	if pc == 2 {
		goto dX
	}
	b6 = c
	d2 = d
	be = e
	hC = hB
dY:
	pl = m.G1
	if pl == 2 {
		goto dZ
	}
	hD = hB
d0:
	ps = m.G1
	if ps == 0 {
		goto d1
	}
	b7 = hC
d2:
	pu = m.G1
	hE = 0
	if base.B2i32(pu == hE)|base.B2i32(hD == hE) != 0 {
		goto d3
	}
	U = b7
d4:
	px = m.G1
	if px == 0 {
		goto d5
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	pJ = m.G1
	if pJ == 1 {
		g = c
		h = d
		i = e
		j = d0
		k = d1
		l = ao
		n = s
		o = 12
		goto a
	}
	d3 = hH
	goto bo
dX:
	pd = m.G2
	pe = m.G2
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	*(*int32)(unsafe.Add(a, uint32(pd))) = pf - 16
	pg = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(pg)))
	ph = *(*int32)(unsafe.Add(a, uint32(b5)))
	pi = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	pj = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	pk = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	b6 = ph
	d2 = pi
	be = pj
	hC = pk
	goto dY
d6:
	pA = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	*(*int32)(unsafe.Add(a, uint32(pB))) = 0
	pC = m.G2
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(pC))) = pE + 4
	pF = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(pF)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b6
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = d2
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = b7
	pG = m.G2
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pG))) = pI + 16
	hH = 0
	goto C
dZ:
	pm = m.G2
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(pm))) = po - 4
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	hD = pr
	goto d0
d1:
	pt = *(*int32)(unsafe.Add(a, uint32(b6+204)))
	b7 = pt
	goto d2
d3:
	m.StepsLeft = b - 1
	pv = Fn7281(m, b7, 48, 28, 4)
	a = m.M
	b = m.StepsLeft
	pw = m.G1
	if pw == 1 {
		goto d6
	}
	U = pv
	goto d4
d5:
	m.StepsLeft = b - 1
	Fn7278(m, U, 48)
	a = m.M
	b = m.StepsLeft
	xy = *(*int64)(unsafe.Add(a, uint32(be)+8))
	*(*int64)(unsafe.Add(a, uint32(U+12))) = xy
	xz = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(U+4))) = xz
	*(*int32)(unsafe.Add(a, uint32(U+24))) = d2
	hF = b6 + 208
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(U+20))) = hG
	*(*int32)(unsafe.Add(a, uint32(hF))) = hG + 1
	py = *(*int32)(unsafe.Add(a, uint32(U)))
	pz = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(U))) = py&32767 | pz<<15
	hH = U
	goto C
bq:
	hJ = *(*int32)(unsafe.Add(a, uint32(c+128)))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ+4)))
	P = hK
	V = hJ
	G = base.B2i32(uint32(hK) < 2)
	goto br
bs:
	if G != 0 {
		aT = at
		H = P
		u = V
		goto c
	}
	pN = *(*int32)(unsafe.Add(a, uint32(P+12)))
	if pN == 0 {
		aT = at
		H = P
		u = V
		goto c
	}
	if uint32(d) < 3904 {
		aT = at
		H = P
		u = V
		goto c
	}
	if at != 0 {
		aT = at
		H = P
		u = V
		goto c
	}
	d4 = int32(uint32(d)>>4) - 243
	if 9 < uint32(d4) {
		aT = d4
		H = P
		u = V
		goto c
	}
	b9 = d4
	goto bt
bu:
	bf = 0
	pP = m.G1
	if pP == 2 {
		goto d7
	}
	au = c
	av = b9
	hL = bf
	d5 = bf
	hM = bf
	hN = bf
d8:
	p0 = m.G1
	if p0 == 2 {
		goto d9
	}
	d6 = bf
ea:
	p7 = m.G1
	if p7 == 0 {
		goto eb
	}
	d7 = hL
	bg = hM
ec:
	p8 = m.G1
	if p8 == 0 {
		goto ed
	}
	ca = d7
	cb = bg
	cc = hN
ee:
	qb = m.G1
	hQ = 0
	if cb&base.B2i32(qb == hQ) == hQ {
		goto ef
	}
eg:
	qf = m.G1
	if qf == 0 {
		goto eh
	}
	hV = ca
	ea = d5
	eb = cb
ei:
	ec = hV
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qg = m.G1
	if qg != 0 {
		goto ek
	}
	ed = ec<<4 + 3905
el:
	qh = m.G1
	if base.B2i32(qh == 0)|base.B2i32(d6 == 1) != 0 {
		goto em
	}
en:
	qj = m.G1
	if qj == 0 {
		goto eo
	}
ep:
	bh = eb
g:
	qk = m.G1
	if qk == 0 {
		goto eq
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	qu = m.G1
	if qu == 1 {
		g = c
		h = d
		i = e
		j = b9
		k = P
		l = V
		n = G
		o = 13
		goto a
	}
	cd = ee
	goto bv
d7:
	pQ = m.G2
	pR = m.G2
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	*(*int32)(unsafe.Add(a, uint32(pQ))) = pS - 24
	pT = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(pT)))
	pU = *(*int32)(unsafe.Add(a, uint32(aR)))
	pV = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	pW = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	pX = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	pY = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	pZ = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	au = pU
	av = pV
	hL = pW
	d5 = pZ
	hM = pX
	hN = pY
	goto d8
D:
	ql = m.G2
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	*(*int32)(unsafe.Add(a, uint32(qm))) = h1
	qn = m.G2
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(qn))) = qp + 4
	qq = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(qq)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = au
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = hY
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = h0
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = cc
	*(*int32)(unsafe.Add(a, uint32(aS)+20)) = hZ
	qr = m.G2
	qs = m.G2
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	*(*int32)(unsafe.Add(a, uint32(qr))) = qt + 24
	ee = 0
	goto n
d9:
	p1 = m.G2
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = p3 - 4
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	d6 = p6
	goto ea
eb:
	hO = 0
	d7 = base.B2i32(av < hO)
	bg = hO
	goto ec
ed:
	if d7 != 0 {
		bh = bg
		goto g
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(au+128)))
	d8 = *(*int32)(unsafe.Add(a, uint32(p9)))
	if uint32(d8) < 2 {
		bh = bg
		goto g
	}
	qa = *(*int32)(unsafe.Add(a, uint32(d8+12)))
	if uint32(qa) < 2 {
		bh = bg
		goto g
	}
	hP = *(*int32)(unsafe.Add(a, uint32(au+216)))
	ca = hP
	cb = base.B2i32(hP != -1)
	cc = d8
	goto ee
ef:
	qc = m.G1
	hR = 0
	if base.B2i32(qc == hR)|base.B2i32(d6 == hR) != 0 {
		goto er
	}
es:
	qe = m.G1
	if qe == 0 {
		goto et
	}
	goto eg
er:
	d9 = 0
	m.StepsLeft = b - 1
	Fn7710(m, au, d9, 16901476, d9)
	a = m.M
	b = m.StepsLeft
	qd = m.G1
	if qd == 1 {
		hY = ca
		hZ = d5
		h0 = cb
		h1 = d9
		goto D
	}
	goto es
et:
	ee = 0
	goto n
eh:
	if ca < av {
		goto eu
	}
ev:
	hS = 1
	hT = cc + 4
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	if av <= hU {
		bh = hS
		goto g
	}
	hV = hU
	ea = hT
	eb = hS
	goto ei
eu:
	*(*int32)(unsafe.Add(a, uint32(au+216))) = av
	goto ev
ek:
	ed = ec
	goto el
em:
	m.StepsLeft = b - 1
	Fn7838(m, au, 10632, 16808155, cc, ed)
	a = m.M
	b = m.StepsLeft
	hW = 1
	qi = m.G1
	if qi == hW {
		hY = ed
		hZ = ea
		h0 = eb
		h1 = hW
		goto D
	}
	goto en
eo:
	hX = *(*int32)(unsafe.Add(a, uint32(ea)))
	if hX < av {
		ec = hX
		goto ej
	}
	goto ep
eq:
	ee = bh
	goto n
bw:
	if cd != 0 {
		aW = d
		iL = cd
		eD = P
		bl = V
		goto bG
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(c+128)))
	h3 = h2 + 4
	qw = *(*int32)(unsafe.Add(a, uint32(h3)))
	h4 = h3
	h5 = qw
	h6 = h2
	goto bx
by:
	qy = base.B2i32(uint32(H) < 2)
	if uint32(H) < 2 {
		al = d
		aD = qy
		aE = H
		aF = u
		goto d
	}
	qz = base.B2i32(d != 4049)
	if d != 4049 {
		al = d
		aD = qz
		aE = H
		aF = u
		goto d
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(H+12)))
	qA = base.B2i32(h7 == 0)
	if h7 == 0 {
		al = d
		aD = qA
		aE = H
		aF = u
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	ef = base.B2i32(uint32(ce) < 2)
	if uint32(ce) < 2 {
		al = d
		aD = ce
		aE = ef
		aF = u
		goto d
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(ce+12)))
	qB = base.B2i32(uint32(h8) < 2)
	if uint32(h8) < 2 {
		al = d
		aD = qB
		aE = ef
		aF = u
		goto d
	}
	bi = 0
	bj = ef
	goto bz
bA:
	aw = 0
	qD = m.G1
	if qD == 2 {
		goto ew
	}
	W = c
	eg = aw
	h9 = aw
	ia = aw
	ib = aw
	ic = aw
	eh = aw
ex:
	qP = m.G1
	if qP == 2 {
		goto ey
	}
	ei = aw
ez:
	qW = m.G1
	if qW == 0 {
		goto eA
	}
	aU = h9
	aV = ia
eB:
	q0 = m.G1
	if q0 == 0 {
		goto eC
	}
	ej = ib
	ek = ic
eD:
	q2 = m.G1
	ih = 0
	if base.B2i32(q2 == ih)|base.B2i32(ei == ih) != 0 {
		goto eE
	}
eF:
	q4 = m.G1
	if q4 == 0 {
		goto eG
	}
	en = eg
	eo = aU
	ep = ej
	eq = ek
	er = eh
eH:
	q8 = m.G1
	if base.B2i32(q8 == 0)|base.B2i32(ei == 1) != 0 {
		goto eI
	}
eJ:
	cf = ep
o:
	ra = m.G1
	if ra == 0 {
		goto eK
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	rk = m.G1
	if rk == 1 {
		g = c
		h = d
		i = e
		j = bi
		k = bj
		l = u
		n = G
		o = 14
		goto a
	}
	es = ir
	goto bB
ew:
	qE = m.G2
	qF = m.G2
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	*(*int32)(unsafe.Add(a, uint32(qE))) = qG - 28
	qH = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(qH)))
	qI = *(*int32)(unsafe.Add(a, uint32(ax)))
	qJ = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	qK = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	qL = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	qM = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	qN = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	qO = *(*int32)(unsafe.Add(a, uint32(ax)+24))
	W = qI
	eg = qO
	h9 = qJ
	ia = qK
	ib = qL
	ic = qM
	eh = qN
	goto ex
F:
	rb = m.G2
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	*(*int32)(unsafe.Add(a, uint32(rc))) = iq
	rd = m.G2
	re = m.G2
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	*(*int32)(unsafe.Add(a, uint32(rd))) = rf + 4
	rg = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(rg)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = W
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = im
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = in
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = io
	*(*int32)(unsafe.Add(a, uint32(ay)+20)) = ip
	*(*int32)(unsafe.Add(a, uint32(ay)+24)) = il
	rh = m.G2
	ri = m.G2
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	*(*int32)(unsafe.Add(a, uint32(rh))) = rj + 28
	ir = 0
	goto E
ey:
	qQ = m.G2
	qR = m.G2
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	*(*int32)(unsafe.Add(a, uint32(qQ))) = qS - 4
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	ei = qV
	goto ez
eA:
	qX = m.G0
	id = qX - 16
	m.G0 = id
	qY = *(*int32)(unsafe.Add(a, uint32(W+128)))
	qZ = *(*int32)(unsafe.Add(a, uint32(qY+24)))
	aU = qZ
	aV = id
	goto eB
eC:
	if aU != 0 {
		ie = *(*int32)(unsafe.Add(a, uint32(W+148)))
		q1 = *(*int32)(unsafe.Add(a, uint32(aU)))
		ig = q1 >> 15
		*(*int32)(unsafe.Add(a, uint32(aV)+4)) = ig
		*(*int32)(unsafe.Add(a, uint32(aV))) = ie
		ej = ie
		ek = ig
		goto eD
	}
	cf = 0
	goto o
eE:
	ii = 0
	m.StepsLeft = b - 1
	Fn7710(m, W, ii, 16875385, aV)
	a = m.M
	b = m.StepsLeft
	q3 = m.G1
	if q3 == 1 {
		il = eg
		im = aU
		in = ej
		io = ek
		ip = eh
		iq = ii
		goto F
	}
	goto eF
eG:
	el = 1
	em = aU + 4
	if em == 0 {
		cf = el
		goto o
	}
	ij = *(*int32)(unsafe.Add(a, uint32(W+144)))
	q5 = *(*int32)(unsafe.Add(a, uint32(em)))
	if ij != q5 {
		cf = el
		goto o
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(W+260)))
	q7 = *(*int32)(unsafe.Add(a, uint32(W+28)))
	en = q7
	eo = em
	ep = el
	eq = ij
	er = q6
	goto eH
eI:
	m.StepsLeft = b - 1
	Fn7846(m, W, er, eo, eq, en)
	a = m.M
	b = m.StepsLeft
	ik = 1
	q9 = m.G1
	if q9 == ik {
		il = en
		im = eo
		in = ep
		io = eq
		ip = er
		iq = ik
		goto F
	}
	goto eJ
eK:
	m.G0 = aV + 16
	ir = cf
	goto E
bC:
	if es != 0 {
		q = bi
		goto b
	}
	is = *(*int32)(unsafe.Add(a, uint32(c+216)))
	it = base.B2i32(is != -1)
	if is != -1 {
		jB = it
		jC = bi
		cv = bj
		cw = u
		goto bU
	}
	et = it
	cg = 0
	goto bD
bE:
	aj = 0
	rn = m.G1
	if rn == 2 {
		goto eL
	}
	L = c
	bk = aj
	eu = 16901476
	ch = aj
	ev = aj
	iu = aj
	iv = aj
	iw = aj
	ew = aj
eM:
	rB = m.G1
	if rB == 2 {
		goto eN
	}
	ex = aj
eO:
	rI = m.G1
	if rI == 0 {
		goto eP
	}
	ci = bk
	cj = iu
	ey = iv
	ez = iw
eQ:
	rP = m.G1
	iA = 0
	if base.B2i32(rP == iA)|base.B2i32(ex == iA) != 0 {
		goto eR
	}
	iB = ci
eS:
	rS = m.G1
	if rS == 0 {
		goto eT
	}
	ck = L
	eA = iB
	eB = ev
	eC = ew
eU:
	rY = m.G1
	if base.B2i32(rY == 0)|base.B2i32(ex == 1) != 0 {
		goto eV
	}
	iF = ck
eW:
	r1 = m.G1
	if r1 == 0 {
		goto eX
	}
G:
	sb = m.G1
	if sb == 1 {
		g = c
		h = et
		i = e
		j = cg
		k = bj
		l = u
		n = G
		o = 15
		goto a
	}
	goto bF
eL:
	ro = m.G2
	rp = m.G2
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	*(*int32)(unsafe.Add(a, uint32(ro))) = rq - 36
	rr = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(rr)))
	rs = *(*int32)(unsafe.Add(a, uint32(X)))
	rt = *(*int32)(unsafe.Add(a, uint32(X)+8))
	ru = *(*int32)(unsafe.Add(a, uint32(X)+12))
	rv = *(*int32)(unsafe.Add(a, uint32(X)+16))
	rw = *(*int32)(unsafe.Add(a, uint32(X)+20))
	rx = *(*int32)(unsafe.Add(a, uint32(X)+24))
	ry = *(*int32)(unsafe.Add(a, uint32(X)+28))
	rz = *(*int32)(unsafe.Add(a, uint32(X)+32))
	rA = *(*int32)(unsafe.Add(a, uint32(X)+4))
	L = rs
	bk = rA
	eu = rt
	ch = ru
	ev = rv
	iu = rw
	iv = rx
	iw = ry
	ew = rz
	goto eM
H:
	r2 = m.G2
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	*(*int32)(unsafe.Add(a, uint32(r3))) = iK
	r4 = m.G2
	r5 = m.G2
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	*(*int32)(unsafe.Add(a, uint32(r4))) = r6 + 4
	r7 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(r7)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = iG
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = iH
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = eu
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = ch
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = iI
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = cj
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = ey
	*(*int32)(unsafe.Add(a, uint32(Y)+28)) = ez
	*(*int32)(unsafe.Add(a, uint32(Y)+32)) = iJ
	r8 = m.G2
	r9 = m.G2
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	*(*int32)(unsafe.Add(a, uint32(r8))) = sa + 36
	goto G
eN:
	rC = m.G2
	rD = m.G2
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	*(*int32)(unsafe.Add(a, uint32(rC))) = rE - 4
	rF = m.G2
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	ex = rH
	goto eO
eP:
	rJ = m.G0
	ix = rJ - 16
	m.G0 = ix
	if bk != 0 {
		goto eY
	}
	rL = *(*int32)(unsafe.Add(a, uint32(L+40)))
	rM = *(*int32)(unsafe.Add(a, uint32(L+36)))
	iy = rL - rM
	iz = L + 144
eZ:
	rN = *(*int32)(unsafe.Add(a, uint32(iz)))
	rO = *(*int32)(unsafe.Add(a, uint32(L+180)))
	ci = rO
	cj = ix
	ey = iy
	ez = rN
	goto eQ
eY:
	rK = *(*int32)(unsafe.Add(a, uint32(bk+12)))
	iy = rK
	iz = bk + 8
	goto eZ
eR:
	m.StepsLeft = b - 1
	rQ = Fn6198(m, ci)
	a = m.M
	b = m.StepsLeft
	rR = m.G1
	if rR == 1 {
		iG = L
		iH = ci
		iI = ev
		iJ = ew
		iK = 0
		goto H
	}
	iB = rQ
	goto eS
eT:
	iC = L + 240
	rT = int32(*(*uint16)(unsafe.Add(a, uint32(iC))))
	rU = rT | 4096
	*(*uint16)(unsafe.Add(a, uint32(iC))) = uint16(rU)
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = ch
	iD = L + 260
	rV = *(*int32)(unsafe.Add(a, uint32(iD)))
	rW = *(*int32)(unsafe.Add(a, uint32(L+152)))
	rX = *(*int32)(unsafe.Add(a, uint32(L+156)))
	ck = rX
	eA = iD
	eB = rV
	eC = rW
	goto eU
eV:
	m.StepsLeft = b - 1
	rZ = Fn4958(m, eB, eC, ez, ey, ck, eu, ch)
	a = m.M
	b = m.StepsLeft
	iE = 1
	r0 = m.G1
	if r0 == iE {
		iG = ck
		iH = eA
		iI = eB
		iJ = eC
		iK = iE
		goto H
	}
	iF = rZ
	goto eW
eX:
	*(*int32)(unsafe.Add(a, uint32(eA))) = iF
	m.G0 = cj + 16
	goto G
bH:
	az = iL
	goto bI
bJ:
	aX = 0
	sf = m.G1
	if sf == 2 {
		goto e0
	}
	Z = c
	iM = aX
	iN = aX
	iO = aX
	iP = aX
	iQ = aX
e1:
	sq = m.G1
	if sq == 2 {
		goto e2
	}
	eE = aX
e3:
	sx = m.G1
	if sx == 0 {
		goto e4
	}
	eF = iM
	bm = iN
	ak = iO
	eG = iP
	eH = iQ
e5:
	sz = m.G1
	if sz == 0 {
		goto e6
	}
	eK = eF
	cm = bm
	eL = eG
	eM = eH
e7:
	sB = m.G1
	iY = 0
	if base.B2i32(sB == iY)|base.B2i32(eE == iY) != 0 {
		goto e8
	}
e9:
	sD = m.G1
	if sD == 0 {
		goto fa
	}
	eP = Z
	eQ = eK
	eR = cm
	eS = eL
	eT = eM
fb:
	sH = m.G1
	if base.B2i32(sH == 0)|base.B2i32(eE == 1) != 0 {
		goto fc
	}
fd:
	cn = eQ
p:
	sJ = m.G1
	if sJ == 0 {
		goto fe
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	sT = m.G1
	if sT == 1 {
		g = c
		h = aW
		i = e
		j = az
		k = eD
		l = bl
		n = G
		o = 16
		goto a
	}
	co = i8
	goto bK
e0:
	sg = m.G2
	sh = m.G2
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	*(*int32)(unsafe.Add(a, uint32(sg))) = si - 24
	sj = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(sj)))
	sk = *(*int32)(unsafe.Add(a, uint32(aY)))
	sl = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	sm = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	sn = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	so = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	sp = *(*int32)(unsafe.Add(a, uint32(aY)+20))
	Z = sk
	iM = sp
	iN = sl
	iO = sm
	iP = sn
	iQ = so
	goto e1
J:
	sK = m.G2
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	*(*int32)(unsafe.Add(a, uint32(sL))) = i7
	sM = m.G2
	sN = m.G2
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	*(*int32)(unsafe.Add(a, uint32(sM))) = sO + 4
	sP = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(sP)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = i2
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = i4
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = i5
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = i6
	*(*int32)(unsafe.Add(a, uint32(aZ)+20)) = i3
	sQ = m.G2
	sR = m.G2
	sS = *(*int32)(unsafe.Add(a, uint32(sR)))
	*(*int32)(unsafe.Add(a, uint32(sQ))) = sS + 24
	i8 = 0
	goto I
e2:
	sr = m.G2
	ss = m.G2
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	*(*int32)(unsafe.Add(a, uint32(sr))) = st - 4
	su = m.G2
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	eE = sw
	goto e3
e4:
	sy = m.G0
	iR = 16
	iS = sy - iR
	m.G0 = iS
	iT = *(*int32)(unsafe.Add(a, uint32(Z+128)))
	iU = *(*int32)(unsafe.Add(a, uint32(iT+iR)))
	iV = *(*int32)(unsafe.Add(a, uint32(iT+20)))
	iW = 0
	eF = iW
	bm = iU
	ak = iS
	eG = iV
	eH = base.B2i32(iU|iV == iW)
	goto e5
e6:
	if eH != 0 {
		cn = eF
		goto p
	}
	if bm != 0 {
		goto ff
	}
	eI = 16828563
fg:
	iX = *(*int32)(unsafe.Add(a, uint32(Z+148)))
	if bm != 0 {
		goto fh
	}
	cl = eG
fi:
	if cl != 0 {
		goto fj
	}
	eJ = -1
fk:
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = eJ
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = iX
	*(*int32)(unsafe.Add(a, uint32(ak))) = eI
	eK = eI
	cm = cl
	eL = eJ
	eM = iX
	goto e7
ff:
	eI = 16826120
	goto fg
fh:
	cl = bm
	goto fi
fj:
	sA = *(*int32)(unsafe.Add(a, uint32(cl)))
	eJ = sA >> 15
	goto fk
e8:
	iZ = 0
	m.StepsLeft = b - 1
	Fn7710(m, Z, iZ, 16875291, ak)
	a = m.M
	b = m.StepsLeft
	sC = m.G1
	if sC == 1 {
		i2 = Z
		i3 = eK
		i4 = cm
		i5 = eL
		i6 = eM
		i7 = iZ
		goto J
	}
	goto e9
fa:
	eN = 1
	eO = cm + 4
	if eO == 0 {
		cn = eN
		goto p
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(Z+144)))
	sE = *(*int32)(unsafe.Add(a, uint32(eO)))
	if i0 != sE {
		cn = eN
		goto p
	}
	sF = *(*int32)(unsafe.Add(a, uint32(Z+260)))
	sG = *(*int32)(unsafe.Add(a, uint32(Z+28)))
	eP = sG
	eQ = eN
	eR = eO
	eS = i0
	eT = sF
	goto fb
fc:
	m.StepsLeft = b - 1
	Fn7846(m, ak, eT, eR, eS, eP)
	a = m.M
	b = m.StepsLeft
	i1 = 1
	sI = m.G1
	if sI == i1 {
		i2 = eP
		i3 = eQ
		i4 = eR
		i5 = eS
		i6 = eT
		i7 = i1
		goto J
	}
	goto fd
fe:
	m.G0 = ak + 16
	i8 = cn
	goto I
bL:
	i9 = sU
	goto bM
bN:
	aA = 0
	sW = m.G1
	if sW == 2 {
		goto fl
	}
	aa = c
	eU = aA
	ja = aA
	jb = aA
	jc = aA
	jd = aA
	eV = aA
fm:
	s8 = m.G1
	if s8 == 2 {
		goto fn
	}
	eW = aA
fo:
	tf = m.G1
	if tf == 0 {
		goto fp
	}
	a0 = ja
	a1 = jb
fq:
	tj = m.G1
	if tj == 0 {
		goto fr
	}
	eX = jc
	eY = jd
fs:
	tl = m.G1
	jh = 0
	if base.B2i32(tl == jh)|base.B2i32(eW == jh) != 0 {
		goto ft
	}
fu:
	tn = m.G1
	if tn == 0 {
		goto fv
	}
	e1 = eU
	e2 = a0
	e3 = eX
	e4 = eY
	e5 = eV
fw:
	tr = m.G1
	if base.B2i32(tr == 0)|base.B2i32(eW == 1) != 0 {
		goto fx
	}
fy:
	cp = e3
q:
	tt = m.G1
	if tt == 0 {
		goto fz
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	tD = m.G1
	if tD == 1 {
		g = c
		h = aW
		i = e
		j = az
		k = co
		l = bl
		n = G
		o = 17
		goto a
	}
	cq = jr
	goto bO
fl:
	sX = m.G2
	sY = m.G2
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	*(*int32)(unsafe.Add(a, uint32(sX))) = sZ - 28
	s0 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(s0)))
	s1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	s2 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	s3 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	s4 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	s5 = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	s6 = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	s7 = *(*int32)(unsafe.Add(a, uint32(aB)+24))
	aa = s1
	eU = s7
	ja = s2
	jb = s3
	jc = s4
	jd = s5
	eV = s6
	goto fm
L:
	tu = m.G2
	tv = *(*int32)(unsafe.Add(a, uint32(tu)))
	*(*int32)(unsafe.Add(a, uint32(tv))) = jq
	tw = m.G2
	tx = m.G2
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	*(*int32)(unsafe.Add(a, uint32(tw))) = ty + 4
	tz = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(tz)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aa
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = jm
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = jn
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = jo
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = jp
	*(*int32)(unsafe.Add(a, uint32(aC)+24)) = jl
	tA = m.G2
	tB = m.G2
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	*(*int32)(unsafe.Add(a, uint32(tA))) = tC + 28
	jr = 0
	goto K
fn:
	s9 = m.G2
	ta = m.G2
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	*(*int32)(unsafe.Add(a, uint32(s9))) = tb - 4
	tc = m.G2
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	eW = te
	goto fo
fp:
	tg = m.G0
	je = tg - 16
	m.G0 = je
	th = *(*int32)(unsafe.Add(a, uint32(aa+128)))
	ti = *(*int32)(unsafe.Add(a, uint32(th+28)))
	a0 = ti
	a1 = je
	goto fq
fr:
	if a0 != 0 {
		jf = *(*int32)(unsafe.Add(a, uint32(aa+148)))
		tk = *(*int32)(unsafe.Add(a, uint32(a0)))
		jg = tk >> 15
		*(*int32)(unsafe.Add(a, uint32(a1)+4)) = jg
		*(*int32)(unsafe.Add(a, uint32(a1))) = jf
		eX = jf
		eY = jg
		goto fs
	}
	cp = 0
	goto q
ft:
	ji = 0
	m.StepsLeft = b - 1
	Fn7710(m, aa, ji, 16875494, a1)
	a = m.M
	b = m.StepsLeft
	tm = m.G1
	if tm == 1 {
		jl = eU
		jm = a0
		jn = eX
		jo = eY
		jp = eV
		jq = ji
		goto L
	}
	goto fu
fv:
	eZ = 1
	e0 = a0 + 4
	if e0 == 0 {
		cp = eZ
		goto q
	}
	jj = *(*int32)(unsafe.Add(a, uint32(aa+144)))
	to = *(*int32)(unsafe.Add(a, uint32(e0)))
	if jj != to {
		cp = eZ
		goto q
	}
	tp = *(*int32)(unsafe.Add(a, uint32(aa+260)))
	tq = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	e1 = tq
	e2 = e0
	e3 = eZ
	e4 = jj
	e5 = tp
	goto fw
fx:
	m.StepsLeft = b - 1
	Fn7846(m, aa, e5, e2, e4, e1)
	a = m.M
	b = m.StepsLeft
	jk = 1
	ts = m.G1
	if ts == jk {
		jl = e1
		jm = e2
		jn = e3
		jo = e4
		jp = e5
		jq = jk
		goto L
	}
	goto fy
fz:
	m.G0 = a1 + 16
	jr = cp
	goto K
bP:
	js = tE
	goto bQ
bR:
	jt = 0
	tG = m.G1
	if tG == 2 {
		goto fA
	}
	cs = c
	e6 = aW
	bn = e
	ju = jt
fB:
	tP = m.G1
	if tP == 2 {
		goto fC
	}
	jv = jt
fD:
	tW = m.G1
	if tW == 0 {
		goto fE
	}
	ct = ju
fF:
	tY = m.G1
	jw = 0
	if base.B2i32(tY == jw)|base.B2i32(jv == jw) != 0 {
		goto fG
	}
	ab = ct
fH:
	t1 = m.G1
	if t1 == 0 {
		goto fI
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ud = m.G1
	if ud == 1 {
		g = c
		h = aW
		i = e
		j = az
		k = cq
		l = bl
		n = G
		o = 18
		goto a
	}
	bo = jz
	goto bS
fA:
	tH = m.G2
	tI = m.G2
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	*(*int32)(unsafe.Add(a, uint32(tH))) = tJ - 16
	tK = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(tK)))
	tL = *(*int32)(unsafe.Add(a, uint32(cr)))
	tM = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	tN = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	tO = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	cs = tL
	e6 = tM
	bn = tN
	ju = tO
	goto fB
fJ:
	t4 = m.G2
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)))
	*(*int32)(unsafe.Add(a, uint32(t5))) = 0
	t6 = m.G2
	t7 = m.G2
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)))
	*(*int32)(unsafe.Add(a, uint32(t6))) = t8 + 4
	t9 = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(t9)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cs
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = e6
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(cu)+12)) = ct
	ua = m.G2
	ub = m.G2
	uc = *(*int32)(unsafe.Add(a, uint32(ub)))
	*(*int32)(unsafe.Add(a, uint32(ua))) = uc + 16
	jz = 0
	goto M
fC:
	tQ = m.G2
	tR = m.G2
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	*(*int32)(unsafe.Add(a, uint32(tQ))) = tS - 4
	tT = m.G2
	tU = *(*int32)(unsafe.Add(a, uint32(tT)))
	tV = *(*int32)(unsafe.Add(a, uint32(tU)))
	jv = tV
	goto fD
fE:
	tX = *(*int32)(unsafe.Add(a, uint32(cs+204)))
	ct = tX
	goto fF
fG:
	m.StepsLeft = b - 1
	tZ = Fn7281(m, ct, 49, 28, 4)
	a = m.M
	b = m.StepsLeft
	t0 = m.G1
	if t0 == 1 {
		goto fJ
	}
	ab = tZ
	goto fH
fI:
	m.StepsLeft = b - 1
	Fn7278(m, ab, 49)
	a = m.M
	b = m.StepsLeft
	xA = *(*int64)(unsafe.Add(a, uint32(bn)+8))
	*(*int64)(unsafe.Add(a, uint32(ab+12))) = xA
	xB = *(*int64)(unsafe.Add(a, uint32(bn)))
	*(*int64)(unsafe.Add(a, uint32(ab+4))) = xB
	*(*int32)(unsafe.Add(a, uint32(ab+24))) = e6
	jx = cs + 208
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(ab+20))) = jy
	*(*int32)(unsafe.Add(a, uint32(jx))) = jy + 1
	t2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	t3 = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = t2&32767 | t3<<15
	jz = ab
	goto M
bT:
	uf = *(*int32)(unsafe.Add(a, uint32(c+128)))
	jA = uf + 24
	ug = *(*int32)(unsafe.Add(a, uint32(jA)))
	if ug != 0 {
		q = bo
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(jA))) = bo
	q = bo
	goto b
bV:
	jD = c + 220
	ui = *(*int32)(unsafe.Add(a, uint32(jD)))
	a2 = jD
	cx = ui
	goto bW
bX:
	if cx != 0 {
		cz = cx
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = 153
	uk = *(*int32)(unsafe.Add(a, uint32(c+128)))
	ul = *(*int32)(unsafe.Add(a, uint32(uk)))
	cy = ul
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn7838(m, c, 13442, 16808145, cy, 153)
	a = m.M
	b = m.StepsLeft
	un = m.G1
	if un == 1 {
		g = c
		h = a2
		i = e
		j = cy
		k = cv
		l = cw
		n = G
		o = 19
		goto a
	}
	goto b0
b1:
	up = *(*int32)(unsafe.Add(a, uint32(a2)))
	jE = up
	goto b2
b4:
	jF = 0
	ur = m.G1
	if ur == 2 {
		goto fK
	}
	cB = c
	e7 = cz
	bp = e
	jG = jF
fL:
	uA = m.G1
	if uA == 2 {
		goto fM
	}
	jH = jF
fN:
	uH = m.G1
	if uH == 0 {
		goto fO
	}
	cC = jG
fP:
	uJ = m.G1
	jI = 0
	if base.B2i32(uJ == jI)|base.B2i32(jH == jI) != 0 {
		goto fQ
	}
	ac = cC
fR:
	uM = m.G1
	if uM == 0 {
		goto fS
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	uY = m.G1
	if uY == 1 {
		g = c
		h = a2
		i = e
		j = cz
		k = cv
		l = cw
		n = G
		o = 20
		goto a
	}
	bq = jL
	goto b5
fK:
	us = m.G2
	ut = m.G2
	uu = *(*int32)(unsafe.Add(a, uint32(ut)))
	*(*int32)(unsafe.Add(a, uint32(us))) = uu - 16
	uv = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(uv)))
	uw = *(*int32)(unsafe.Add(a, uint32(cA)))
	ux = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	uy = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	uz = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	cB = uw
	e7 = ux
	bp = uy
	jG = uz
	goto fL
fT:
	uP = m.G2
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)))
	*(*int32)(unsafe.Add(a, uint32(uQ))) = 0
	uR = m.G2
	uS = m.G2
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	*(*int32)(unsafe.Add(a, uint32(uR))) = uT + 4
	uU = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(uU)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cB
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = e7
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(cD)+12)) = cC
	uV = m.G2
	uW = m.G2
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	*(*int32)(unsafe.Add(a, uint32(uV))) = uX + 16
	jL = 0
	goto N
fM:
	uB = m.G2
	uC = m.G2
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	*(*int32)(unsafe.Add(a, uint32(uB))) = uD - 4
	uE = m.G2
	uF = *(*int32)(unsafe.Add(a, uint32(uE)))
	uG = *(*int32)(unsafe.Add(a, uint32(uF)))
	jH = uG
	goto fN
fO:
	uI = *(*int32)(unsafe.Add(a, uint32(cB+204)))
	cC = uI
	goto fP
fQ:
	m.StepsLeft = b - 1
	uK = Fn7281(m, cC, 49, 28, 4)
	a = m.M
	b = m.StepsLeft
	uL = m.G1
	if uL == 1 {
		goto fT
	}
	ac = uK
	goto fR
fS:
	m.StepsLeft = b - 1
	Fn7278(m, ac, 49)
	a = m.M
	b = m.StepsLeft
	xC = *(*int64)(unsafe.Add(a, uint32(bp)+8))
	*(*int64)(unsafe.Add(a, uint32(ac+12))) = xC
	xD = *(*int64)(unsafe.Add(a, uint32(bp)))
	*(*int64)(unsafe.Add(a, uint32(ac+4))) = xD
	*(*int32)(unsafe.Add(a, uint32(ac+24))) = e7
	jJ = cB + 208
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(ac+20))) = jK
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jK + 1
	uN = *(*int32)(unsafe.Add(a, uint32(ac)))
	uO = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = uN&32767 | uO<<15
	jL = ac
	goto N
b6:
	u0 = *(*int32)(unsafe.Add(a, uint32(c+128)))
	jM = u0 + 28
	u1 = *(*int32)(unsafe.Add(a, uint32(jM)))
	if u1 != 0 {
		q = bq
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(jM))) = bq
	q = bq
	goto b
b7:
	jN = 0
	u3 = m.G1
	if u3 == 2 {
		goto fU
	}
	cF = c
	e8 = al
	br = e
	jO = jN
fV:
	vc = m.G1
	if vc == 2 {
		goto fW
	}
	jP = jN
fX:
	vj = m.G1
	if vj == 0 {
		goto fY
	}
	cG = jO
fZ:
	vl = m.G1
	jQ = 0
	if base.B2i32(vl == jQ)|base.B2i32(jP == jQ) != 0 {
		goto f0
	}
	ad = cG
f1:
	vo = m.G1
	if vo == 0 {
		goto f2
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	vA = m.G1
	if vA == 1 {
		g = c
		h = al
		i = e
		j = aD
		k = aE
		l = aF
		n = G
		o = 21
		goto a
	}
	e9 = jT
	goto b8
fU:
	u4 = m.G2
	u5 = m.G2
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	*(*int32)(unsafe.Add(a, uint32(u4))) = u6 - 16
	u7 = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(u7)))
	u8 = *(*int32)(unsafe.Add(a, uint32(cE)))
	u9 = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	va = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	vb = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	cF = u8
	e8 = u9
	br = va
	jO = vb
	goto fV
f3:
	vr = m.G2
	vs = *(*int32)(unsafe.Add(a, uint32(vr)))
	*(*int32)(unsafe.Add(a, uint32(vs))) = 0
	vt = m.G2
	vu = m.G2
	vv = *(*int32)(unsafe.Add(a, uint32(vu)))
	*(*int32)(unsafe.Add(a, uint32(vt))) = vv + 4
	vw = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(vw)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cF
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = e8
	*(*int32)(unsafe.Add(a, uint32(cH)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = cG
	vx = m.G2
	vy = m.G2
	vz = *(*int32)(unsafe.Add(a, uint32(vy)))
	*(*int32)(unsafe.Add(a, uint32(vx))) = vz + 16
	jT = 0
	goto O
fW:
	vd = m.G2
	ve = m.G2
	vf = *(*int32)(unsafe.Add(a, uint32(ve)))
	*(*int32)(unsafe.Add(a, uint32(vd))) = vf - 4
	vg = m.G2
	vh = *(*int32)(unsafe.Add(a, uint32(vg)))
	vi = *(*int32)(unsafe.Add(a, uint32(vh)))
	jP = vi
	goto fX
fY:
	vk = *(*int32)(unsafe.Add(a, uint32(cF+204)))
	cG = vk
	goto fZ
f0:
	m.StepsLeft = b - 1
	vm = Fn7281(m, cG, 39, 28, 4)
	a = m.M
	b = m.StepsLeft
	vn = m.G1
	if vn == 1 {
		goto f3
	}
	ad = vm
	goto f1
f2:
	m.StepsLeft = b - 1
	Fn7278(m, ad, 39)
	a = m.M
	b = m.StepsLeft
	xE = *(*int64)(unsafe.Add(a, uint32(br)+8))
	*(*int64)(unsafe.Add(a, uint32(ad+12))) = xE
	xF = *(*int64)(unsafe.Add(a, uint32(br)))
	*(*int64)(unsafe.Add(a, uint32(ad+4))) = xF
	*(*int32)(unsafe.Add(a, uint32(ad+24))) = e8
	jR = cF + 208
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(ad+20))) = jS
	*(*int32)(unsafe.Add(a, uint32(jR))) = jS + 1
	vp = *(*int32)(unsafe.Add(a, uint32(ad)))
	vq = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = vp&32767 | vq<<15
	jT = ad
	goto O
ca:
	vD = *(*int32)(unsafe.Add(a, uint32(c+204)))
	cJ = vD
	goto cb
cc:
	m.StepsLeft = b - 1
	vF = Fn7281(m, cJ, 50, 28, 4)
	a = m.M
	b = m.StepsLeft
	vG = m.G1
	if vG == 1 {
		g = c
		h = cI
		i = e
		j = cJ
		k = fa
		l = fb
		n = fc
		o = 22
		goto a
	}
	y = vF
	goto cd
ce:
	kD = 0
	*(*int64)(unsafe.Add(a, uint32(y+4))) = kD
	*(*int64)(unsafe.Add(a, uint32(y+12))) = kD
	*(*int32)(unsafe.Add(a, uint32(y+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(y))) = 12800
	xG = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(y+12))) = xG
	xH = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(y+4))) = xH
	*(*int32)(unsafe.Add(a, uint32(y+24))) = cI
	jV = c + 208
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(y+20))) = jW
	*(*int32)(unsafe.Add(a, uint32(jV))) = jW + 1
	vI = *(*int32)(unsafe.Add(a, uint32(y)))
	vJ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(y))) = vI&32767 | vJ<<15
	q = y
	goto b
cg:
	vL = *(*int32)(unsafe.Add(a, uint32(c+204)))
	cL = vL
	goto ch
ci:
	m.StepsLeft = b - 1
	vN = Fn7281(m, cL, 51, 28, 4)
	a = m.M
	b = m.StepsLeft
	vO = m.G1
	if vO == 1 {
		g = c
		h = cK
		i = e
		j = cL
		k = fd
		l = fe
		n = ff
		o = 23
		goto a
	}
	z = vN
	goto cj
ck:
	kE = 0
	*(*int64)(unsafe.Add(a, uint32(z+4))) = kE
	*(*int64)(unsafe.Add(a, uint32(z+12))) = kE
	*(*int32)(unsafe.Add(a, uint32(z+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(z))) = 13056
	xI = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(z+12))) = xI
	xJ = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(z+4))) = xJ
	*(*int32)(unsafe.Add(a, uint32(z+24))) = cK
	jY = c + 208
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(z+20))) = jZ
	*(*int32)(unsafe.Add(a, uint32(jY))) = jZ + 1
	vQ = *(*int32)(unsafe.Add(a, uint32(z)))
	vR = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(z))) = vQ&32767 | vR<<15
	q = z
	goto b
cm:
	vT = *(*int32)(unsafe.Add(a, uint32(c+204)))
	cN = vT
	goto cn
co:
	m.StepsLeft = b - 1
	vV = Fn7281(m, cN, 52, 28, 4)
	a = m.M
	b = m.StepsLeft
	vW = m.G1
	if vW == 1 {
		g = c
		h = cM
		i = e
		j = cN
		k = fg
		l = fh
		n = fi
		o = 24
		goto a
	}
	A = vV
	goto cp
cq:
	kF = 0
	*(*int64)(unsafe.Add(a, uint32(A+4))) = kF
	*(*int64)(unsafe.Add(a, uint32(A+12))) = kF
	*(*int32)(unsafe.Add(a, uint32(A+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(A))) = 13312
	xK = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(A+12))) = xK
	xL = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(A+4))) = xL
	*(*int32)(unsafe.Add(a, uint32(A+24))) = cM
	j1 = c + 208
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(A+20))) = j2
	*(*int32)(unsafe.Add(a, uint32(j1))) = j2 + 1
	vY = *(*int32)(unsafe.Add(a, uint32(A)))
	vZ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(A))) = vY&32767 | vZ<<15
	q = A
	goto b
cs:
	v1 = *(*int32)(unsafe.Add(a, uint32(c+204)))
	cP = v1
	goto ct
cu:
	m.StepsLeft = b - 1
	v3 = Fn7281(m, cP, 53, 28, 4)
	a = m.M
	b = m.StepsLeft
	v4 = m.G1
	if v4 == 1 {
		g = c
		h = cO
		i = e
		j = cP
		k = fj
		l = fk
		n = fl
		o = 25
		goto a
	}
	B = v3
	goto cv
cw:
	kG = 0
	*(*int64)(unsafe.Add(a, uint32(B+4))) = kG
	*(*int64)(unsafe.Add(a, uint32(B+12))) = kG
	*(*int32)(unsafe.Add(a, uint32(B+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(B))) = 13568
	xM = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(B+12))) = xM
	xN = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(B+4))) = xN
	*(*int32)(unsafe.Add(a, uint32(B+24))) = cO
	j4 = c + 208
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(B+20))) = j5
	*(*int32)(unsafe.Add(a, uint32(j4))) = j5 + 1
	v6 = *(*int32)(unsafe.Add(a, uint32(B)))
	v7 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(B))) = v6&32767 | v7<<15
	q = B
	goto b
cy:
	cQ = 0
	v9 = m.G0
	fm = v9 - 16
	if 174 < uint32(bs) {
		goto f4
	}
	bt = bs
f5:
	if bt == 0 {
		fq = cQ
		goto P
	}
	wa = *(*int32)(unsafe.Add(a, _consts[38]))
	if uint32(wa) <= uint32(bt) {
		fq = cQ
		goto P
	}
	fn = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(fm)+12)) = fn
	ka = fn + 20
	wb = int32(*(*uint8)(unsafe.Add(a, uint32(fn+16))))
	if wb&1 == 0 {
		goto f6
	}
	fo = ka
f7:
	kb = int32(uint32(bt) >> 9)
	wd = *(*int32)(unsafe.Add(a, uint32(fo)))
	if uint32(wd) <= uint32(kb) {
		cR = cQ
		goto Q
	}
	we = *(*int32)(unsafe.Add(a, uint32(fo+4)))
	fp = *(*int32)(unsafe.Add(a, uint32(we+kb<<2)))
	if fp == 0 {
		cR = cQ
		goto Q
	}
	kc = fp + 20
	wf = int32(*(*uint8)(unsafe.Add(a, uint32(fp+16))))
	if wf&1 == 0 {
		goto f8
	}
	kd = kc
f9:
	cR = kd + bt&511<<3 + 8
Q:
	*(*int32)(unsafe.Add(a, uint32(fm)+8)) = fm + 12
	if cR == 0 {
		goto ga
	}
	wh = *(*int32)(unsafe.Add(a, uint32(cR+4)))
	fq = wh
P:
	ke = fq
gb:
	*(*int32)(unsafe.Add(a, uint32(Q))) = ke
	fr = 0
	goto cz
f4:
	bt = int32(uint32(bs) >> 4)
	goto f5
f6:
	wc = *(*int32)(unsafe.Add(a, uint32(ka)))
	fo = wc
	goto f7
f8:
	wg = *(*int32)(unsafe.Add(a, uint32(kc)))
	kd = wg
	goto f9
ga:
	ke = 0
	goto gb
cA:
	aG = 0
	wj = m.G1
	if wj == 2 {
		goto gc
	}
	N = c
	bu = aG
	fs = 16796898
	cS = Q
	ft = aG
	kf = aG
	kg = aG
	kh = aG
	fu = aG
gd:
	wx = m.G1
	if wx == 2 {
		goto ge
	}
	fv = aG
gf:
	wE = m.G1
	if wE == 0 {
		goto gg
	}
	cT = bu
	cU = kf
	fw = kg
	fx = kh
gh:
	wL = m.G1
	kl = 0
	if base.B2i32(wL == kl)|base.B2i32(fv == kl) != 0 {
		goto gi
	}
	km = cT
gj:
	wO = m.G1
	if wO == 0 {
		goto gk
	}
	cV = N
	fy = km
	fz = ft
	fA = fu
gl:
	wU = m.G1
	if base.B2i32(wU == 0)|base.B2i32(fv == 1) != 0 {
		goto gm
	}
	kq = cV
gn:
	wX = m.G1
	if wX == 0 {
		goto gp
	}
R:
	w7 = m.G1
	if w7 == 1 {
		g = c
		h = bs
		i = e
		j = fr
		k = j7
		l = j8
		n = j9
		o = 26
		goto a
	}
	goto cB
gc:
	wk = m.G2
	wl = m.G2
	wm = *(*int32)(unsafe.Add(a, uint32(wl)))
	*(*int32)(unsafe.Add(a, uint32(wk))) = wm - 36
	wn = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(wn)))
	wo = *(*int32)(unsafe.Add(a, uint32(ae)))
	wp = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	wq = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	wr = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	ws = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	wt = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	wu = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	wv = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	ww = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	N = wo
	bu = ww
	fs = wp
	cS = wq
	ft = wr
	kf = ws
	kg = wt
	kh = wu
	fu = wv
	goto gd
S:
	wY = m.G2
	wZ = *(*int32)(unsafe.Add(a, uint32(wY)))
	*(*int32)(unsafe.Add(a, uint32(wZ))) = kv
	w0 = m.G2
	w1 = m.G2
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)))
	*(*int32)(unsafe.Add(a, uint32(w0))) = w2 + 4
	w3 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(w3)))
	*(*int32)(unsafe.Add(a, uint32(af))) = kr
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ks
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = fs
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = cS
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = kt
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = cU
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = fw
	*(*int32)(unsafe.Add(a, uint32(af)+28)) = fx
	*(*int32)(unsafe.Add(a, uint32(af)+32)) = ku
	w4 = m.G2
	w5 = m.G2
	w6 = *(*int32)(unsafe.Add(a, uint32(w5)))
	*(*int32)(unsafe.Add(a, uint32(w4))) = w6 + 36
	goto R
ge:
	wy = m.G2
	wz = m.G2
	wA = *(*int32)(unsafe.Add(a, uint32(wz)))
	*(*int32)(unsafe.Add(a, uint32(wy))) = wA - 4
	wB = m.G2
	wC = *(*int32)(unsafe.Add(a, uint32(wB)))
	wD = *(*int32)(unsafe.Add(a, uint32(wC)))
	fv = wD
	goto gf
gg:
	wF = m.G0
	ki = wF - 16
	m.G0 = ki
	if bu != 0 {
		goto gq
	}
	wH = *(*int32)(unsafe.Add(a, uint32(N+40)))
	wI = *(*int32)(unsafe.Add(a, uint32(N+36)))
	kj = wH - wI
	kk = N + 144
gr:
	wJ = *(*int32)(unsafe.Add(a, uint32(kk)))
	wK = *(*int32)(unsafe.Add(a, uint32(N+180)))
	cT = wK
	cU = ki
	fw = kj
	fx = wJ
	goto gh
gq:
	wG = *(*int32)(unsafe.Add(a, uint32(bu+12)))
	kj = wG
	kk = bu + 8
	goto gr
gi:
	m.StepsLeft = b - 1
	wM = Fn6198(m, cT)
	a = m.M
	b = m.StepsLeft
	wN = m.G1
	if wN == 1 {
		kr = N
		ks = cT
		kt = ft
		ku = fu
		kv = 0
		goto S
	}
	km = wM
	goto gj
gk:
	kn = N + 240
	wP = int32(*(*uint16)(unsafe.Add(a, uint32(kn))))
	wQ = wP | 4096
	*(*uint16)(unsafe.Add(a, uint32(kn))) = uint16(wQ)
	*(*int32)(unsafe.Add(a, uint32(cU)+12)) = cS
	ko = N + 260
	wR = *(*int32)(unsafe.Add(a, uint32(ko)))
	wS = *(*int32)(unsafe.Add(a, uint32(N+152)))
	wT = *(*int32)(unsafe.Add(a, uint32(N+156)))
	cV = wT
	fy = ko
	fz = wR
	fA = wS
	goto gl
gm:
	m.StepsLeft = b - 1
	wV = Fn4958(m, fz, fA, fx, fw, cV, fs, cS)
	a = m.M
	b = m.StepsLeft
	kp = 1
	wW = m.G1
	if wW == kp {
		kr = cV
		ks = fy
		kt = fz
		ku = fA
		kv = kp
		goto S
	}
	kq = wV
	goto gn
gp:
	*(*int32)(unsafe.Add(a, uint32(fy))) = kq
	m.G0 = cU + 16
	goto R
cC:
	m.G0 = Q + 16
	m.StepsLeft = b
	return q
}
func Fn7915(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, gg, gh, gi, gj, gk, R, gl, gm, gn, gp, gq, gr, gs, gt, c int32
	var ce, y, dw, dx, dy, dz, dA, gu, gv, gw, gx, gy, gz, gA, f, gB int32
	var gC, dB, dC, gD, gE, r, aj, aI, X, H, gF, bi, dD, dE, bj, bk int32
	var gG, gH, dF, dG, dH, cf, cg, ch, bl, gI, dI, dJ, gJ, gK, bm, gL int32
	var dK, gM, dL, dM, dN, L, gN, Y, ci, gO, gP, dO, dP, gQ, dQ, dR int32
	var S, dS, gR, bn, gS, gT, dT, dU, gU, cj, ck, bo, gV, cl, gW, gX int32
	var bp, gY, gZ, dV, dW, Z, g0, bq, cm, aa, dX, g1, dY, dZ, d0, d1 int32
	var g2, g3, br, cn, co, cp, g4, g5, bs, g6, d2, g7, g8, d3, d4, g9 int32
	var D, ak, s, al, ha, ab, d5, hb, d6, d7, aJ, aK, aL, hc, d8, hd int32
	var he, hf, d9, ea, hg, eb, hh, hi, ec, ed, bt, ee, bu, hj, ef, hk int32
	var aM, aN, eg, hl, eh, hm, bv, bw, aO, aP, aQ, bx, hn, by, ho, hp int32
	var hq, hr, hs, aR, ht, hu, hv, hw, hx, bz, bA, bB, aS, ei, hy, hz int32
	var hA, hB, hC, hD, hE, cq, hF, hG, ej, hH, hI, am, ek, hJ, hK, el int32
	var em, hL, hM, cr, hN, hO, hP, cs, ct, cu, hQ, cv, hR, hS, hT, en int32
	var eo, ep, eq, er, hU, hV, hW, hX, hY, hZ, aT, h0, h1, h2, h3, h4 int32
	var h5, h6, bC, bD, h7, bE, h8, h9, ia, ib, ic, aU, id, ie, ig, ih int32
	var ii, bF, bG, bH, aV, es, ij, ik, il, im, in, io, ip, cw, iq, ir int32
	var et, is, it, an, eu, iu, iv, ev, ew, iw, ix, cx, iy, iz, iA, cy int32
	var cz, cA, iB, cB, iC, iD, iE, ex, ey, ez, eA, eB, iF, iG, iH, iI int32
	var iJ, iK, aW, iL, iM, iN, iO, iP, d, ac, E, z, u, ad, I, iQ int32
	var cC, iR, iS, eC, iT, eD, iU, bI, aX, iV, iW, eE, eF, eG, cD, cE int32
	var bJ, iX, eH, iY, iZ, bK, i0, eI, i1, eJ, eK, eL, T, eM, i2, aY int32
	var cF, i3, i4, cG, eN, i5, eO, eP, eQ, eR, eS, aZ, ao, a0, J, i6 int32
	var eT, i7, bL, bM, i8, i9, ja, bN, jb, bO, cH, eU, eV, eW, eX, eY int32
	var eZ, e0, ap, A, aq, bP, jc, jd, je, e1, jf, cI, bQ, bR, bS, ar int32
	var jg, e2, e3, e4, a1, e5, bT, a2, jh, K, bU, ji, jj, jk, e6, jl int32
	var e7, a3, e8, jm, e9, fa, fb, fc, fd, a4, a5, a6, as, U, a7, jn int32
	var fe, jo, jp, bV, at, ae, au, jq, jr, js, a8, jt, bW, ju, jv, ff int32
	var cJ, jw, af, jx, jy, jz, jA, jB, N, jC, jD, jE, jF, jG, jH, jI int32
	var jJ, jK, F, a9, cK, bX, cL, fg, fh, fi, cM, jL, jM, jN, jO, jP int32
	var jQ, jR, cN, jS, jT, fj, jU, jV, jW, fk, fl, jX, jY, bY, bZ, cO int32
	var cP, jZ, fm, j0, j1, fn, j2, fo, j3, j4, fp, j5, j6, j7, b0, cQ int32
	var cR, cS, j8, j9, fq, ka, fr, kb, fs, ft, fu, fv, fw, kc, kd, ke int32
	var kf, kg, kh, O, ki, kj, kk, kl, km, fx, kn, fy, ko, cT, fz, cU int32
	var kp, b1, cV, cW, kq, kr, ks, fA, av, aw, B, ax, ba, kt, ku, kv int32
	var kw, ay, bb, bc, b2, bd, be, bf, kx, b3, ky, V, kz, kA, kB, kC int32
	var kD, P, kE, kF, kG, kH, kI, kJ, kK, kL, kM, G, bg, cX, b4, cY int32
	var fB, fC, fD, cZ, kN, kO, kP, kQ, kR, kS, kT, c0, kU, kV, fE, kW int32
	var kX, kY, fF, fG, kZ, k0, b5, b6, c1, c2, k1, fH, k2, k3, fI, k4 int32
	var fJ, k5, k6, fK, k7, k8, k9, b7, c3, c4, c5, la, lb, fL, lc, fM int32
	var ld, fN, fO, fP, fQ, fR, le, lf, lg, lh, li, lj, Q, lk, ll, lm int32
	var ln, lo, c6, fS, c7, c8, b8, c9, fT, lp, da, fU, db, dc, b9, dd int32
	var fV, lq, de, df, dg, dh, ca, di, dj, lr, fW, fX, e, bh, v, x int32
	var w, g, h, ls, C, lt, lu, fY, lv, lw, az, lx, dk, ly, fZ, lz int32
	var lA, aA, lB, dl, lC, f0, lD, lE, aB, lF, dm, lG, f1, lH, lI, aC int32
	var lJ, dn, lK, f2, lL, lM, aD, lN, do, lO, f3, lP, lQ, aE, lR, dp int32
	var lS, f4, lT, lU, aF, lV, dq, lW, f5, lX, lY, aG, lZ, dr, l3, f6 int32
	var l4, l5, ag, l6, l7, cb, l8, l9, cc, ma, mb, mc, f7, md, f8, ds int32
	var me, f9, mf, mg, mh, mi, mj, dt, mk, ml, mm, ah, du, ga, mn, mo int32
	var mp, mq, mr, ms, mt, gb, mu, mv, aH, gc, mw, gd, mx, cd, my, ge int32
	var mz, mA, mB, mC, mD, mE, mF, mG, dv, mH, mI, mJ, mK, mL, gf, t int32
	var mM, i, j, k, l, n, o, p, q, mN, mO, mP, mQ, mR, mS, W int32
	var mT, mU, mV int32
	_, _, _ = hR, iC, mb
	ai = 0
	gg = m.G1
	if gg == 2 {
		goto C
	}
	c = l0
	ce = l1
	y = l2
	dw = ai
	dx = ai
	dy = ai
	dz = ai
	dA = ai
D:
	gu = m.G1
	if gu == 2 {
		goto E
	}
	f = ai
F:
	gB = m.G1
	if gB == 0 {
		goto G
	}
	r = dw
	aj = dx
	aI = dy
	X = dz
	H = dA
H:
	gF = m.G1
	if gF == 0 {
		goto I
	}
	bj = ce
	bk = aI
J:
	gG = m.G1
	if gG == 0 {
		goto K
	}
	ch = bj
	bl = bk
L:
	gI = m.G1
	dI = 0
	if base.B2i32(gI == dI)|base.B2i32(f == dI) != 0 {
		goto M
	}
	bm = ch
N:
	gL = m.G1
	if gL != 0 {
		goto O
	}
	if bm != 0 {
		ay = c
		bb = bm
		bc = y
		b2 = r
		bd = aj
		be = bl
		bf = X
		goto i
	}
	dK = c + 40
	gM = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = dK
	dM = gM
P:
	dN = dL
	L = dM
Q:
	gN = m.G1
	if gN == 0 {
		goto R
	}
	S = dN
	dS = L
S:
	gR = m.G1
	if gR != 0 {
		goto T
	}
	bn = base.B2i32(uint32(aj) <= uint32(r))
U:
	gS = m.G1
	if gS == 0 {
		goto V
	}
	ck = bn
	bo = dS
W:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(f == 1) != 0 {
		goto X
	}
	bp = ck
Y:
	gY = m.G1
	if gY != 0 {
		goto Z
	}
	if bp != 0 {
		D = S
		ak = bp
		s = bo
		al = X
		goto d
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(c+40)))
	dV = gZ
aa:
	dW = bo
	Z = dV
ab:
	g0 = m.G1
	if g0 == 0 {
		goto ac
	}
	br = S
	cn = Z
	co = dW
	cp = X
ad:
	g4 = m.G1
	if g4 == 0 {
		goto ae
	}
	bs = br
af:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(f == 2) != 0 {
		goto ag
	}
	d3 = bs
ah:
	d4 = d3
ai:
	g9 = m.G1
	if g9 == 0 {
		goto aj
	}
	D = d4
	ak = cn
	s = co
	al = cp
d:
	ha = m.G1
	if ha == 0 {
		goto ak
	}
	aJ = r
	aK = ak
	aL = al
al:
	hc = m.G1
	if aK != 0 {
		goto am
	}
	d8 = 1
an:
	if d8 != 0 {
		goto ao
	}
	ea = aK
ap:
	hg = m.G1
	if hg == 0 {
		goto aq
	}
	bv = c
	bw = D
	aO = y
	aP = aJ
	aQ = ea
	bx = aL
ar:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(f == 4) != 0 {
		goto as
	}
at:
	h4 = m.G1
	if h4 == 0 {
		goto au
	}
	bC = bv
	bD = bw
av:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(f == 5) != 0 {
		goto aw
	}
ax:
	iP = m.G1
	if iP == 0 {
		t = aP
		goto b
	}
	d = bC
	ac = bD
	E = aO
	z = aP
	u = aQ
	ad = s
	I = bx
c:
	iQ = m.G1
	if iQ != 0 {
		goto ay
	}
	cC = base.B2i32(4294967285 < uint32(u-58))
az:
	iR = m.G1
	if iR == 0 {
		goto aA
	}
	bI = cC
	aX = ad
aB:
	iV = m.G1
	if iV == 0 {
		goto aC
	}
	cE = bI
	bJ = I
aD:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(f == 6) != 0 {
		goto aE
	}
	bK = cE
aF:
	i0 = m.G1
	if i0 == 0 {
		goto aG
	}
	eJ = bK
	eK = aX
aH:
	eL = eJ
	T = eK
	eM = bJ
aI:
	i2 = m.G1
	if i2 == 0 {
		goto aJ
	}
	eQ = eL
	eR = E
	eS = eM
aK:
	aZ = eQ
	ao = eR
	a0 = T
	J = eS
e:
	i6 = m.G1
	if i6 == 0 {
		goto aL
	}
	bL = aZ
	bM = a0
aM:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(f == 7) != 0 {
		goto aN
	}
	bN = bL
aO:
	jb = m.G1
	if jb == 0 {
		goto aP
	}
	eW = bN
	eX = ao
	eY = u
	eZ = bM
aQ:
	e0 = eW
	ap = eX
	A = eY
	aq = eZ
	bP = J
aR:
	jc = m.G1
	if jc == 0 {
		goto aS
	}
	cI = e0
	bQ = ap
	bR = A
	bS = aq
	ar = bP
j:
	jg = m.G1
	if jg == 0 {
		goto aT
	}
	e3 = cI
aU:
	e4 = e3
	a1 = bQ
	e5 = bR
	bT = bS
	a2 = ar
aV:
	jh = m.G1
	if jh == 0 {
		goto aW
	}
	fa = e4
	fb = z
	fc = e5
	fd = bT
aX:
	a4 = fa
	a5 = a1
	a6 = fb
	as = fc
	U = fd
	a7 = a2
f:
	jn = m.G1
	if jn == 0 {
		goto aY
	}
	bV = a4
	at = a5
	ae = a6
	au = a7
aZ:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(f == 8) != 0 {
		goto a0
	}
	a8 = as
a1:
	jt = m.G1
	if jt != 0 {
		goto a2
	}
	bW = base.B2i32(0 < a8)
a3:
	ju = m.G1
	if ju == 0 {
		goto a4
	}
	cJ = bW
a5:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(f == 9) != 0 {
		goto a6
	}
a7:
	km = m.G1
	if km == 0 {
		t = ae
		goto b
	}
	fx = cJ
a8:
	kn = m.G1
	if kn == 0 {
		goto a9
	}
	b1 = fx
	cV = a8
	cW = U
ba:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(f == 10) != 0 {
		goto bb
	}
bc:
	ks = m.G1
	if ks == 0 {
		t = ae
		goto b
	}
	fA = b1
	av = at
	aw = ae
	B = cV
	ax = cW
	ba = au
bd:
	kt = m.G1
	if kt == 0 {
		goto be
	}
	ay = d
	bb = fA
	bc = av
	b2 = aw
	bd = B
	be = ax
	bf = ba
i:
	kx = m.G1
	if kx != 0 {
		goto bf
	}
	b3 = 0
bg:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(f == 11) != 0 {
		goto bh
	}
bi:
	lo = m.G1
	if lo == 0 {
		t = b3
		goto b
	}
	c6 = ay
	fS = bb
	c7 = bc
	c8 = b3
	b8 = bd
	c9 = be
	fT = bf
bj:
	lp = m.G1
	if lp == 0 {
		goto bk
	}
	da = c6
	fU = fS
	db = c7
	dc = c8
	b9 = b8
	dd = c9
	fV = fT
bl:
	lq = m.G1
	if lq == 0 {
		goto bm
	}
	de = da
	df = fU
	dg = db
	dh = dc
	ca = b9
	di = dd
	dj = fV
k:
	lr = m.G1
	if lr != 0 {
		goto bn
	}
	fW = ca
	fX = 0
bo:
	e = de
	bh = dg
	v = dh
	x = ca
	w = di
	g = fW
	h = fX
g:
	ls = m.G1
	if ls == 0 {
		goto bp
	}
	C = bh
bq:
	lt = m.G1
	if lt == 0 {
		goto br
	}
bs:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(f == 12) != 0 {
		goto bt
	}
	az = v
bu:
	lx = m.G1
	if lx == 0 {
		goto bv
	}
	dk = az
bw:
	ly = m.G1
	if base.B2i32(ly == 0)|base.B2i32(f == 13) != 0 {
		goto bx
	}
	aA = dk
by:
	lB = m.G1
	if lB == 0 {
		goto bz
	}
	dl = aA
bA:
	lC = m.G1
	if base.B2i32(lC == 0)|base.B2i32(f == 14) != 0 {
		goto bB
	}
	aB = dl
bC:
	lF = m.G1
	if lF == 0 {
		goto bD
	}
	dm = aB
bE:
	lG = m.G1
	if base.B2i32(lG == 0)|base.B2i32(f == 15) != 0 {
		goto bF
	}
	aC = dm
bG:
	lJ = m.G1
	if lJ == 0 {
		goto bH
	}
	dn = aC
bI:
	lK = m.G1
	if base.B2i32(lK == 0)|base.B2i32(f == 16) != 0 {
		goto bJ
	}
	aD = dn
bK:
	lN = m.G1
	if lN == 0 {
		goto bL
	}
	do = aD
bM:
	lO = m.G1
	if base.B2i32(lO == 0)|base.B2i32(f == 17) != 0 {
		goto bN
	}
	aE = do
bO:
	lR = m.G1
	if lR == 0 {
		goto bP
	}
	dp = aE
bQ:
	lS = m.G1
	if base.B2i32(lS == 0)|base.B2i32(f == 18) != 0 {
		goto bR
	}
	aF = dp
bS:
	lV = m.G1
	if lV == 0 {
		goto bT
	}
	dq = aF
bU:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(f == 19) != 0 {
		goto bV
	}
	aG = dq
bW:
	lZ = m.G1
	if lZ == 0 {
		goto bX
	}
	dr = aG
bY:
	l3 = m.G1
	if base.B2i32(l3 == 0)|base.B2i32(f == 20) != 0 {
		goto bZ
	}
	ag = dr
b0:
	l6 = m.G1
	if l6 == 0 {
		goto b1
	}
	cb = h
b2:
	l8 = m.G1
	if l8 == 0 {
		goto b3
	}
	cc = cb
b4:
	ma = m.G1
	if base.B2i32(ma == 0)|base.B2i32(f == 21) != 0 {
		goto b5
	}
b6:
	f7 = cc
b7:
	md = m.G1
	if md == 0 {
		goto b8
	}
	f8 = f7
	ds = ag
b9:
	me = m.G1
	if base.B2i32(me == 0)|base.B2i32(f == 22) != 0 {
		goto ca
	}
cb:
	mL = m.G1
	if mL != 0 {
		goto cc
	}
	gf = 0
cd:
	t = gf
b:
	mM = m.G1
	if mM == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 32
	gk = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(gk)))
	gl = *(*int32)(unsafe.Add(a, uint32(R)))
	gm = *(*int32)(unsafe.Add(a, uint32(R)+8))
	gn = *(*int32)(unsafe.Add(a, uint32(R)+12))
	gp = *(*int32)(unsafe.Add(a, uint32(R)+16))
	gq = *(*int32)(unsafe.Add(a, uint32(R)+20))
	gr = *(*int32)(unsafe.Add(a, uint32(R)+24))
	gs = *(*int32)(unsafe.Add(a, uint32(R)+28))
	gt = *(*int32)(unsafe.Add(a, uint32(R)+4))
	c = gl
	ce = gt
	y = gm
	dw = gn
	dx = gp
	dy = gq
	dz = gr
	dA = gs
	goto D
a:
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = q
	mP = m.G2
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR + 4
	mS = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(W))) = i
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(W)+28)) = H
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV + 32
	m.StepsLeft = b
	return 0
E:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 4
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	f = gA
	goto F
G:
	gC = m.G0
	dB = gC - 32
	m.G0 = dB
	dC = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	gD = *(*int32)(unsafe.Add(a, uint32(c+44)))
	gE = *(*int32)(unsafe.Add(a, uint32(c+40)))
	r = gE
	aj = gD
	aI = dC
	X = dC & 577
	H = dB
	goto H
I:
	if X == 0 {
		goto cf
	}
	dE = aI
cg:
	bj = base.B2i32(uint32(aj) <= uint32(r))
	bk = dE
	goto J
cf:
	bi = 2064
	dD = base.B2i32(aI&bi != bi)
	if aI&bi != bi {
		S = ce
		dS = dD
		goto S
	}
	dE = dD
	goto cg
K:
	if bj != 0 {
		cf = bj
		cg = bk
		goto l
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(c+240))))
	dF = gH & 64
	if dF != 0 {
		cf = dF
		cg = bk
		goto l
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c+32)))
	dH = base.B2i32(uint32(dG) < 2)
	if uint32(dG) < 2 {
		dN = dH
		L = r
		goto Q
	}
	cf = dH
	cg = r
l:
	ch = cf
	bl = cg
	goto L
M:
	dJ = 1
	m.StepsLeft = b - 1
	gJ = Fn7899(m, c, dJ)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == dJ {
		i = c
		j = ch
		k = y
		l = r
		n = aj
		o = bl
		p = X
		q = 0
		goto a
	}
	bm = gJ
	goto N
O:
	dL = bm
	dM = bl
	goto P
R:
	Y = L + 1
	*(*int32)(unsafe.Add(a, uint32(c+40))) = Y
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	gO = base.B2i32(ci != 13)
	if ci != 13 {
		d = c
		ac = gO
		E = y
		z = r
		u = ci
		ad = L
		I = Y
		goto c
	}
	gP = *(*int32)(unsafe.Add(a, uint32(c+44)))
	dO = base.B2i32(uint32(Y) < uint32(gP))
	if dO == 0 {
		goto ch
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	gQ = base.B2i32(dP != 10)
	if dP != 10 {
		d = c
		ac = gQ
		E = y
		z = r
		u = 13
		ad = L
		I = Y
		goto c
	}
	dQ = c + 40
	dR = L + 2
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dR
	d = c
	ac = dQ
	E = dR
	z = r
	u = 10
	ad = L
	I = Y
	goto c
ch:
	d = c
	ac = dO
	E = y
	z = r
	u = 13
	ad = L
	I = Y
	goto c
T:
	bn = aj
	goto U
V:
	if bn != 0 {
		cj = bn
		goto m
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(c+240))))
	dT = gT & 64
	if dT != 0 {
		cj = dT
		goto m
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c+32)))
	gU = base.B2i32(uint32(dU) < 2)
	if uint32(dU) < 2 {
		dW = gU
		Z = r
		goto ab
	}
	cj = r
m:
	ck = cj
	bo = -1
	goto W
X:
	cl = 1
	m.StepsLeft = b - 1
	gW = Fn7899(m, c, cl)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == cl {
		i = c
		j = S
		k = y
		l = r
		n = ck
		o = bo
		p = X
		q = cl
		goto a
	}
	bp = gW
	goto Y
Z:
	dV = bp
	goto aa
ac:
	bq = Z + 1
	*(*int32)(unsafe.Add(a, uint32(c+40))) = bq
	cm = 13
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if aa == cm {
		goto ci
	}
	d1 = base.B2i32(aa != 61)
	if aa != 61 {
		D = S
		ak = d1
		s = aa
		al = aa
		goto d
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = 37
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(c+241))))
	br = base.B2i32(g3&1 == 0)
	cn = d1
	co = aa
	cp = aa
	goto ad
ci:
	dX = *(*int32)(unsafe.Add(a, uint32(c+44)))
	g1 = base.B2i32(uint32(dX) <= uint32(bq))
	if uint32(dX) <= uint32(bq) {
		D = S
		ak = Z
		s = cm
		al = g1
		goto d
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	dZ = base.B2i32(dY != 10)
	if dY != 10 {
		D = S
		ak = Z
		s = cm
		al = dZ
		goto d
	}
	d0 = Z + 2
	*(*int32)(unsafe.Add(a, uint32(c+40))) = d0
	D = S
	ak = d0
	s = 10
	al = dZ
	goto d
ae:
	if br != 0 {
		d4 = br
		goto ai
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	bs = g5
	goto af
ag:
	d2 = 1
	m.StepsLeft = b - 1
	g7 = Fn7679(m, c, bs, d2, 10447)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == d2 {
		i = c
		j = bs
		k = y
		l = r
		n = cn
		o = co
		p = cp
		q = 2
		goto a
	}
	d3 = g7
	goto ah
aj:
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = 1
	t = 326
	goto b
ak:
	ab = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	if D == 0 {
		goto n
	}
	if ab&48 == 0 {
		goto n
	}
	switch s + 1 {
	case 0:
		ay = c
		bb = D
		bc = y
		b2 = r
		bd = s
		be = s
		bf = ab
		goto i
	default:
		d = c
		ac = D
		E = y
		z = r
		u = s
		ad = s
		I = ab
		goto c
	case 10, 11, 12, 13, 14, 33:
	}
o:
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(c+241))))
	d6 = 1
	if ab&384 != 0 {
		goto cj
	}
	d7 = d6
ck:
	aJ = d7
	aK = base.B2i32(hb&d6 == 0)
	aL = ab
	goto al
n:
	d5 = 115
	if s != d5 {
		goto o
	}
	if ab&4096 != 0 {
		d = c
		ac = D
		E = y
		z = r
		u = d5
		ad = s
		I = ab
		goto c
	}
	goto o
cj:
	d7 = 16
	goto ck
am:
	d8 = hc
	goto an
ao:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(f == 3) != 0 {
		goto cl
	}
	d9 = aK
cm:
	ea = d9
	goto ap
cl:
	m.StepsLeft = b - 1
	he = Fn7679(m, c, aL, aJ, 10453)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == 1 {
		i = c
		j = D
		k = y
		l = aJ
		n = aK
		o = s
		p = aL
		q = 3
		goto a
	}
	d9 = he
	goto cm
aq:
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = aJ
	if s == -1 {
		aM = aL
		goto h
	}
	eb = c + 240
	hh = int32(*(*uint16)(unsafe.Add(a, uint32(eb))))
	hi = hh & 65471
	*(*uint16)(unsafe.Add(a, uint32(eb))) = uint16(hi)
	ec = c + 40
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bt = ed - 1
	*(*int32)(unsafe.Add(a, uint32(ec))) = bt
	ee = *(*int32)(unsafe.Add(a, uint32(c+36)))
	bu = base.B2i32(uint32(bt) <= uint32(ee))
	if uint32(bt) <= uint32(ee) {
		aM = bu
		goto h
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if hj != 10 {
		aM = bu
		goto h
	}
	ef = ed - 2
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	if hk != 13 {
		aM = bu
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+40))) = ef
	aM = bu
h:
	aN = 37
	if D == 0 {
		t = aN
		goto b
	}
	if y&904 != 0 {
		t = aN
		goto b
	}
	if uint32(s-9) < 5 {
		t = aN
		goto b
	}
	if s == 32 {
		t = aN
		goto b
	}
	eg = c + 148
	hl = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = c + 144
	hm = *(*int32)(unsafe.Add(a, uint32(eh)))
	bv = eh
	bw = hl
	aO = hm
	aP = aN
	aQ = eg
	bx = aM
	goto ar
as:
	by = 0
	ho = m.G1
	if ho == 2 {
		goto cn
	}
	bz = bw
	bA = aO
	bB = 16822709
	aS = by
	ei = by
co:
	hy = m.G1
	if hy == 2 {
		goto cp
	}
	cq = by
cq:
	hF = m.G1
	if hF == 0 {
		goto cr
	}
	am = ei
	ek = by
cs:
	hJ = m.G1
	if hJ == 0 {
		goto ct
	}
cu:
	hK = m.G1
	el = 0
	if base.B2i32(hK == el)|base.B2i32(cq == el) != 0 {
		goto cv
	}
	cr = aS
cw:
	hN = m.G1
	if hN == 0 {
		goto cx
	}
	cs = bz
	ct = bA
	cu = bB
cy:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(cq == 1) != 0 {
		goto cz
	}
p:
	hT = m.G1
	if hT == 0 {
		goto cA
	}
q:
	h3 = m.G1
	if h3 == 1 {
		i = bv
		j = bw
		k = aO
		l = aP
		n = aQ
		o = s
		p = bx
		q = 4
		goto a
	}
	goto at
cn:
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr - 20
	hs = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(hs)))
	ht = *(*int32)(unsafe.Add(a, uint32(aR)))
	hu = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	hw = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	hx = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	bz = ht
	bA = hu
	bB = hv
	aS = hw
	ei = hx
	goto co
r:
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = er
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 4
	hZ = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = en
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = eo
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = ep
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = eq
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = am
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 20
	goto q
cp:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 4
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	cq = hE
	goto cq
cr:
	hG = m.G0
	ej = hG - 16
	m.G0 = ej
	m.StepsLeft = b - 1
	hH = Fn10879(m)
	a = m.M
	b = m.StepsLeft
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	am = ej
	ek = base.B2i32(hI&-3 == 0)
	goto cs
ct:
	if ek != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = aS
	goto cu
cv:
	em = 0
	m.StepsLeft = b - 1
	hL = Fn4967(m, em, bz, bA, bB, aS)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		en = bz
		eo = bA
		ep = bB
		eq = aS
		er = em
		goto r
	}
	cr = hL
	goto cw
cx:
	hO = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = cr
	hP = *(*int32)(unsafe.Add(a, _consts[13]))
	cs = hP
	ct = am + 12
	cu = hO
	goto cy
cz:
	cv = 1
	m.StepsLeft = b - 1
	hR = Fn10856(m, cu, cs, cv, ct)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == cv {
		en = cs
		eo = ct
		ep = cu
		eq = cr
		er = cv
		goto r
	}
	goto p
cA:
	m.G0 = am + 16
	goto q
au:
	h5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	h6 = *(*int32)(unsafe.Add(a, uint32(bv)))
	bC = h6
	bD = h5
	goto av
aw:
	bE = 0
	h8 = m.G1
	if h8 == 2 {
		goto cB
	}
	bF = bD
	bG = bC
	bH = 16852105
	aV = bE
	es = bE
cC:
	ij = m.G1
	if ij == 2 {
		goto cD
	}
	cw = bE
cE:
	iq = m.G1
	if iq == 0 {
		goto cF
	}
	an = es
	eu = bE
cG:
	iu = m.G1
	if iu == 0 {
		goto cH
	}
cI:
	iv = m.G1
	ev = 0
	if base.B2i32(iv == ev)|base.B2i32(cw == ev) != 0 {
		goto cJ
	}
	cx = aV
cK:
	iy = m.G1
	if iy == 0 {
		goto cL
	}
	cy = bF
	cz = bG
	cA = bH
cM:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(cw == 1) != 0 {
		goto cN
	}
s:
	iE = m.G1
	if iE == 0 {
		goto cO
	}
t:
	iO = m.G1
	if iO == 1 {
		i = bC
		j = bD
		k = aO
		l = aP
		n = aQ
		o = s
		p = bx
		q = 5
		goto a
	}
	goto ax
cB:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 20
	ic = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(ic)))
	id = *(*int32)(unsafe.Add(a, uint32(aU)))
	ie = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	ih = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	ii = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	bF = id
	bG = ie
	bH = ig
	aV = ih
	es = ii
	goto cC
u:
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = eB
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 4
	iK = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = ex
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = ey
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = ez
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = eA
	*(*int32)(unsafe.Add(a, uint32(aW)+16)) = an
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 20
	goto t
cD:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 4
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	cw = ip
	goto cE
cF:
	ir = m.G0
	et = ir - 16
	m.G0 = et
	m.StepsLeft = b - 1
	is = Fn10879(m)
	a = m.M
	b = m.StepsLeft
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	an = et
	eu = base.B2i32(it&-3 == 0)
	goto cG
cH:
	if eu != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = aV
	goto cI
cJ:
	ew = 0
	m.StepsLeft = b - 1
	iw = Fn4967(m, ew, bF, bG, bH, aV)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		ex = bF
		ey = bG
		ez = bH
		eA = aV
		eB = ew
		goto u
	}
	cx = iw
	goto cK
cL:
	iz = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = cx
	iA = *(*int32)(unsafe.Add(a, _consts[13]))
	cy = iA
	cz = an + 12
	cA = iz
	goto cM
cN:
	cB = 1
	m.StepsLeft = b - 1
	iC = Fn10856(m, cA, cy, cB, cz)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == cB {
		ex = cy
		ey = cz
		ez = cA
		eA = cx
		eB = cB
		goto u
	}
	goto s
cO:
	m.G0 = an + 16
	goto t
ay:
	cC = ac
	goto az
aA:
	if cC != 0 {
		goto v
	}
	if 4294967269 < uint32(u&-33-91) {
		goto v
	}
	iS = base.B2i32(uint32(u) < 128)
	if uint32(u) < 128 {
		e0 = iS
		ap = E
		A = u
		aq = 81
		bP = I
		goto aR
	}
	eC = d + 40
	iT = *(*int32)(unsafe.Add(a, uint32(eC)))
	e4 = eC
	a1 = E
	e5 = u
	bT = iT
	a2 = I
	goto aV
v:
	eD = *(*int32)(unsafe.Add(a, uint32(d+40)))
	iU = *(*int32)(unsafe.Add(a, uint32(d+44)))
	bI = base.B2i32(uint32(iU) <= uint32(eD))
	aX = eD
	goto aB
aC:
	if bI != 0 {
		cD = bI
		goto w
	}
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(d+240))))
	eE = iW & 64
	if eE != 0 {
		cD = eE
		goto w
	}
	eF = *(*int32)(unsafe.Add(a, uint32(d+32)))
	eG = base.B2i32(uint32(eF) < 2)
	if uint32(eF) < 2 {
		eL = eG
		T = aX
		eM = I
		goto aI
	}
	cD = eG
w:
	cE = cD
	bJ = -1
	goto aD
aE:
	eH = 1
	m.StepsLeft = b - 1
	iY = Fn7899(m, d, eH)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == eH {
		i = d
		j = cE
		k = E
		l = z
		n = u
		o = aX
		p = bJ
		q = 6
		goto a
	}
	bK = iY
	goto aF
aG:
	if bK != 0 {
		aZ = bK
		ao = E
		a0 = aX
		J = bJ
		goto e
	}
	eI = d + 40
	i1 = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = eI
	eK = i1
	goto aH
aJ:
	aY = T + 1
	*(*int32)(unsafe.Add(a, uint32(d+40))) = aY
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	i3 = base.B2i32(cF != 13)
	if cF != 13 {
		aZ = aY
		ao = i3
		a0 = T
		J = cF
		goto e
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(d+44)))
	cG = base.B2i32(uint32(aY) < uint32(i4))
	if cG == 0 {
		goto cP
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	i5 = base.B2i32(eN != 10)
	if eN != 10 {
		aZ = i5
		ao = cG
		a0 = T
		J = 13
		goto e
	}
	eO = d + 40
	eP = T + 2
	*(*int32)(unsafe.Add(a, uint32(eO))) = eP
	eQ = eO
	eR = eP
	eS = 10
	goto aK
cP:
	aZ = aY
	ao = cG
	a0 = T
	J = 13
	goto e
aL:
	eT = *(*int32)(unsafe.Add(a, uint32(d+156)))
	i7 = *(*int32)(unsafe.Add(a, uint32(eT+48)))
	bL = i7
	bM = eT
	goto aM
aN:
	m.StepsLeft = b - 1
	i9 = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, J, 13, bM)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		i = d
		j = bL
		k = ao
		l = z
		n = u
		o = bM
		p = J
		q = 7
		goto a
	}
	bN = i9
	goto aO
aP:
	bO = d + 40
	cH = *(*int32)(unsafe.Add(a, uint32(bO)))
	if bN != 0 {
		cI = bN
		bQ = bO
		bR = u
		bS = cH
		ar = J
		goto j
	}
	eU = int32(*(*int8)(unsafe.Add(a, uint32(cH-1))))
	eV = base.B2i32(eU < 0)
	if eU < 0 {
		cI = eV
		bQ = bO
		bR = u
		bS = cH
		ar = J
		goto j
	}
	eW = eV
	eX = bO
	eY = J
	eZ = u
	goto aQ
aS:
	jd = base.B2i32(59 < A)
	if 59 < A {
		fA = jd
		av = ap
		aw = z
		B = A
		ax = aq
		ba = bP
		goto bd
	}
	je = base.B2i32(A == -1)
	if A == -1 {
		ay = d
		bb = je
		bc = ap
		b2 = z
		bd = A
		be = aq
		bf = bP
		goto i
	}
	e1 = 41
	jf = base.B2i32(A != 40)
	if A != 40 {
		de = d
		df = jf
		dg = ap
		dh = z
		ca = A
		di = aq
		dj = e1
		goto k
	}
	e = d
	bh = ap
	v = z
	x = A
	w = aq
	g = e1
	h = A
	goto g
aT:
	e2 = base.B2i32(ar == -1)
	if ar == -1 {
		a4 = e2
		a5 = bQ
		a6 = z
		as = bR
		U = bS
		a7 = ar
		goto f
	}
	e3 = e2
	goto aU
aW:
	K = bT - 1
	*(*int32)(unsafe.Add(a, uint32(d+40))) = K
	bU = d + 240
	ji = int32(*(*uint16)(unsafe.Add(a, uint32(bU))))
	jj = ji & 65471
	*(*uint16)(unsafe.Add(a, uint32(bU))) = uint16(jj)
	jk = *(*int32)(unsafe.Add(a, uint32(d+36)))
	e6 = base.B2i32(uint32(jk) < uint32(K))
	if e6 == 0 {
		goto cQ
	}
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	e7 = base.B2i32(jl == 10)
	if e7 == 0 {
		goto cR
	}
	a3 = bT - 2
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	jm = base.B2i32(e8 != 13)
	if e8 != 13 {
		a4 = jm
		a5 = a1
		a6 = K
		as = a3
		U = K
		a7 = a2
		goto f
	}
	e9 = d + 40
	*(*int32)(unsafe.Add(a, uint32(e9))) = a3
	fa = e9
	fb = K
	fc = a3
	fd = a3
	goto aX
cQ:
	a4 = e6
	a5 = a1
	a6 = K
	as = bU
	U = K
	a7 = a2
	goto f
cR:
	a4 = e7
	a5 = a1
	a6 = K
	as = bU
	U = K
	a7 = a2
	goto f
aY:
	fe = d + 156
	jo = *(*int32)(unsafe.Add(a, uint32(fe)))
	jp = *(*int32)(unsafe.Add(a, uint32(d+44)))
	bV = jp
	at = jo
	ae = 0
	au = fe
	goto aZ
a0:
	m.StepsLeft = b - 1
	jr = Fn4528(m, U, bV, at)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		i = d
		j = bV
		k = at
		l = ae
		n = as
		o = U
		p = au
		q = 8
		goto a
	}
	a8 = jr
	goto a1
a2:
	bW = bV
	goto a3
a4:
	if bW != 0 {
		fx = bW
		goto a8
	}
	jv = *(*int32)(unsafe.Add(a, uint32(au)))
	ff = *(*int32)(unsafe.Add(a, uint32(jv+4)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ff
	cJ = ff
	goto a5
a6:
	af = 0
	jx = m.G1
	if jx == 2 {
		goto cS
	}
	F = d
	a9 = af
	cK = 16963278
	bX = H
	cL = af
	fg = af
	fh = af
	fi = af
	cM = af
cT:
	jL = m.G1
	if jL == 2 {
		goto cU
	}
	cN = af
cV:
	jS = m.G1
	if jS == 0 {
		goto cW
	}
	bY = a9
	bZ = fg
	cO = fh
	cP = fi
cX:
	jZ = m.G1
	fm = 0
	if base.B2i32(jZ == fm)|base.B2i32(cN == fm) != 0 {
		goto cY
	}
	fn = bY
cZ:
	j2 = m.G1
	if j2 == 0 {
		goto c0
	}
	b0 = F
	cQ = fn
	cR = cL
	cS = cM
c1:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(cN == 1) != 0 {
		goto c2
	}
	fr = b0
c3:
	kb = m.G1
	if kb == 0 {
		goto c4
	}
x:
	kl = m.G1
	if kl == 1 {
		i = d
		j = cJ
		k = at
		l = ae
		n = a8
		o = U
		p = au
		q = 9
		goto a
	}
	goto a7
cS:
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA - 36
	jB = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(jB)))
	jC = *(*int32)(unsafe.Add(a, uint32(N)))
	jD = *(*int32)(unsafe.Add(a, uint32(N)+8))
	jE = *(*int32)(unsafe.Add(a, uint32(N)+12))
	jF = *(*int32)(unsafe.Add(a, uint32(N)+16))
	jG = *(*int32)(unsafe.Add(a, uint32(N)+20))
	jH = *(*int32)(unsafe.Add(a, uint32(N)+24))
	jI = *(*int32)(unsafe.Add(a, uint32(N)+28))
	jJ = *(*int32)(unsafe.Add(a, uint32(N)+32))
	jK = *(*int32)(unsafe.Add(a, uint32(N)+4))
	F = jC
	a9 = jK
	cK = jD
	bX = jE
	cL = jF
	fg = jG
	fh = jH
	fi = jI
	cM = jJ
	goto cT
y:
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = fw
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 4
	kh = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(O))) = fs
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ft
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = cK
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bX
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = fu
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = bZ
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = cO
	*(*int32)(unsafe.Add(a, uint32(O)+28)) = cP
	*(*int32)(unsafe.Add(a, uint32(O)+32)) = fv
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + 36
	goto x
cU:
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO - 4
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	cN = jR
	goto cV
cW:
	jT = m.G0
	fj = jT - 16
	m.G0 = fj
	if a9 != 0 {
		goto c5
	}
	jV = *(*int32)(unsafe.Add(a, uint32(F+40)))
	jW = *(*int32)(unsafe.Add(a, uint32(F+36)))
	fk = jV - jW
	fl = F + 144
c6:
	jX = *(*int32)(unsafe.Add(a, uint32(fl)))
	jY = *(*int32)(unsafe.Add(a, uint32(F+180)))
	bY = jY
	bZ = fj
	cO = fk
	cP = jX
	goto cX
c5:
	jU = *(*int32)(unsafe.Add(a, uint32(a9+12)))
	fk = jU
	fl = a9 + 8
	goto c6
cY:
	m.StepsLeft = b - 1
	j0 = Fn6198(m, bY)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		fs = F
		ft = bY
		fu = cL
		fv = cM
		fw = 0
		goto y
	}
	fn = j0
	goto cZ
c0:
	fo = F + 240
	j3 = int32(*(*uint16)(unsafe.Add(a, uint32(fo))))
	j4 = j3 | 4096
	*(*uint16)(unsafe.Add(a, uint32(fo))) = uint16(j4)
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = bX
	fp = F + 260
	j5 = *(*int32)(unsafe.Add(a, uint32(fp)))
	j6 = *(*int32)(unsafe.Add(a, uint32(F+152)))
	j7 = *(*int32)(unsafe.Add(a, uint32(F+156)))
	b0 = j7
	cQ = fp
	cR = j5
	cS = j6
	goto c1
c2:
	m.StepsLeft = b - 1
	j9 = Fn4958(m, cR, cS, cP, cO, b0, cK, bX)
	a = m.M
	b = m.StepsLeft
	fq = 1
	ka = m.G1
	if ka == fq {
		fs = b0
		ft = cQ
		fu = cR
		fv = cS
		fw = fq
		goto y
	}
	fr = j9
	goto c3
c4:
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fr
	m.G0 = bZ + 16
	goto x
a9:
	fy = d + 40
	ko = *(*int32)(unsafe.Add(a, uint32(fy)))
	cT = a8 + ko
	*(*int32)(unsafe.Add(a, uint32(fy))) = cT
	fz = *(*int32)(unsafe.Add(a, uint32(d+144)))
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = fz
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = fz
	cU = *(*int32)(unsafe.Add(a, uint32(d+36)))
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = cT - cU
	kp = *(*int32)(unsafe.Add(a, uint32(d+48)))
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = kp - cU
	b1 = H + 16
	cV = cT
	cW = cU
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn7689(m, d, b1, 16860212)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		i = d
		j = b1
		k = at
		l = ae
		n = cV
		o = cW
		p = au
		q = 10
		goto a
	}
	goto bc
be:
	ku = base.B2i32(B == 60)
	if B == 60 {
		da = d
		fU = ku
		db = av
		dc = aw
		b9 = B
		dd = ax
		fV = ba
		goto bl
	}
	kv = base.B2i32(B == 91)
	if B == 91 {
		c6 = d
		fS = kv
		c7 = av
		c8 = aw
		b8 = B
		c9 = ax
		fT = ba
		goto bj
	}
	kw = base.B2i32(B != 123)
	if B != 123 {
		de = d
		df = kw
		dg = av
		dh = aw
		ca = B
		di = ax
		dj = ba
		goto k
	}
	e = d
	bh = av
	v = aw
	x = B
	w = ax
	g = 125
	h = B
	goto g
bf:
	b3 = b2
	goto bg
bh:
	V = 0
	kz = m.G1
	if kz == 2 {
		goto c7
	}
	G = ay
	bg = V
	cX = 16880433
	b4 = V
	cY = V
	fB = V
	fC = V
	fD = V
	cZ = V
c8:
	kN = m.G1
	if kN == 2 {
		goto c9
	}
	c0 = V
da:
	kU = m.G1
	if kU == 0 {
		goto db
	}
	b5 = bg
	b6 = fB
	c1 = fC
	c2 = fD
dc:
	k1 = m.G1
	fH = 0
	if base.B2i32(k1 == fH)|base.B2i32(c0 == fH) != 0 {
		goto dd
	}
	fI = b5
de:
	k4 = m.G1
	if k4 == 0 {
		goto df
	}
	b7 = G
	c3 = fI
	c4 = cY
	c5 = cZ
dg:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(c0 == 1) != 0 {
		goto dh
	}
	fM = b7
di:
	ld = m.G1
	if ld == 0 {
		goto dj
	}
z:
	ln = m.G1
	if ln == 1 {
		i = ay
		j = bb
		k = bc
		l = b3
		n = bd
		o = be
		p = bf
		q = 11
		goto a
	}
	goto bi
c7:
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC - 36
	kD = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(kD)))
	kE = *(*int32)(unsafe.Add(a, uint32(P)))
	kF = *(*int32)(unsafe.Add(a, uint32(P)+8))
	kG = *(*int32)(unsafe.Add(a, uint32(P)+12))
	kH = *(*int32)(unsafe.Add(a, uint32(P)+16))
	kI = *(*int32)(unsafe.Add(a, uint32(P)+20))
	kJ = *(*int32)(unsafe.Add(a, uint32(P)+24))
	kK = *(*int32)(unsafe.Add(a, uint32(P)+28))
	kL = *(*int32)(unsafe.Add(a, uint32(P)+32))
	kM = *(*int32)(unsafe.Add(a, uint32(P)+4))
	G = kE
	bg = kM
	cX = kF
	b4 = kG
	cY = kH
	fB = kI
	fC = kJ
	fD = kK
	cZ = kL
	goto c8
A:
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = fR
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 4
	lj = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = fN
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = fO
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = b4
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = fP
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = b6
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = c1
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = c2
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = fQ
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm + 36
	goto z
c9:
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ - 4
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	c0 = kT
	goto da
db:
	kV = m.G0
	fE = kV - 16
	m.G0 = fE
	if bg != 0 {
		goto dk
	}
	kX = *(*int32)(unsafe.Add(a, uint32(G+40)))
	kY = *(*int32)(unsafe.Add(a, uint32(G+36)))
	fF = kX - kY
	fG = G + 144
dl:
	kZ = *(*int32)(unsafe.Add(a, uint32(fG)))
	k0 = *(*int32)(unsafe.Add(a, uint32(G+180)))
	b5 = k0
	b6 = fE
	c1 = fF
	c2 = kZ
	goto dc
dk:
	kW = *(*int32)(unsafe.Add(a, uint32(bg+12)))
	fF = kW
	fG = bg + 8
	goto dl
dd:
	m.StepsLeft = b - 1
	k2 = Fn6198(m, b5)
	a = m.M
	b = m.StepsLeft
	k3 = m.G1
	if k3 == 1 {
		fN = G
		fO = b5
		fP = cY
		fQ = cZ
		fR = 0
		goto A
	}
	fI = k2
	goto de
df:
	fJ = G + 240
	k5 = int32(*(*uint16)(unsafe.Add(a, uint32(fJ))))
	k6 = k5 | 4096
	*(*uint16)(unsafe.Add(a, uint32(fJ))) = uint16(k6)
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = b4
	fK = G + 260
	k7 = *(*int32)(unsafe.Add(a, uint32(fK)))
	k8 = *(*int32)(unsafe.Add(a, uint32(G+152)))
	k9 = *(*int32)(unsafe.Add(a, uint32(G+156)))
	b7 = k9
	c3 = fK
	c4 = k7
	c5 = k8
	goto dg
dh:
	m.StepsLeft = b - 1
	lb = Fn4958(m, c4, c5, c2, c1, b7, cX, b4)
	a = m.M
	b = m.StepsLeft
	fL = 1
	lc = m.G1
	if lc == fL {
		fN = b7
		fO = c3
		fP = c4
		fQ = c5
		fR = fL
		goto A
	}
	fM = lb
	goto di
dj:
	*(*int32)(unsafe.Add(a, uint32(c3))) = fM
	m.G0 = b6 + 16
	goto z
bk:
	e = c6
	bh = c7
	v = c8
	x = b8
	w = c9
	g = 93
	h = b8
	goto g
bm:
	e = da
	bh = db
	v = dc
	x = b9
	w = dd
	g = 62
	h = b9
	goto g
bn:
	fW = dj
	fX = df
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(e+48))) = v - 1
	C = w - 73
	goto bq
br:
	switch C {
	case 0:
		dn = v
		goto bI
	default:
		f8 = h
		ds = v
		goto b9
	case 8:
	case 14:
		dl = v
		goto bA
	case 32:
		do = v
		goto bM
	case 40:
		dk = v
		goto bw
	case 41:
		dq = v
		goto bU
	case 42:
		dr = v
		goto bY
	case 46:
		dm = v
		goto bE
	case 47:
		dp = v
		goto bQ
	}
	goto bs
bt:
	fY = 1
	m.StepsLeft = b - 1
	lv = Fn5534(m, fY, 36)
	a = m.M
	b = m.StepsLeft
	lw = m.G1
	if lw == fY {
		i = e
		j = h
		k = C
		l = v
		n = x
		o = w
		p = g
		q = 12
		goto a
	}
	az = lv
	goto bu
bv:
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e+8))) = az
	t = 338
	goto b
bx:
	fZ = 1
	m.StepsLeft = b - 1
	lz = Fn5534(m, fZ, 36)
	a = m.M
	b = m.StepsLeft
	lA = m.G1
	if lA == fZ {
		i = e
		j = h
		k = C
		l = dk
		n = x
		o = w
		p = g
		q = 13
		goto a
	}
	aA = lz
	goto by
bz:
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e+8))) = aA
	t = 338
	goto b
bB:
	f0 = 1
	m.StepsLeft = b - 1
	lD = Fn5534(m, f0, 36)
	a = m.M
	b = m.StepsLeft
	lE = m.G1
	if lE == f0 {
		i = e
		j = h
		k = C
		l = dl
		n = x
		o = w
		p = g
		q = 14
		goto a
	}
	aB = lD
	goto bC
bD:
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = 16394
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e+8))) = aB
	t = 341
	goto b
bF:
	f1 = 1
	m.StepsLeft = b - 1
	lH = Fn5534(m, f1, 36)
	a = m.M
	b = m.StepsLeft
	lI = m.G1
	if lI == f1 {
		i = e
		j = h
		k = C
		l = dm
		n = x
		o = w
		p = g
		q = 15
		goto a
	}
	aC = lH
	goto bG
bH:
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = 16392
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e+8))) = aC
	t = 342
	goto b
bJ:
	f2 = 1
	m.StepsLeft = b - 1
	lL = Fn5534(m, f2, 36)
	a = m.M
	b = m.StepsLeft
	lM = m.G1
	if lM == f2 {
		i = e
		j = h
		k = C
		l = dn
		n = x
		o = w
		p = g
		q = 16
		goto a
	}
	aD = lL
	goto bK
bL:
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = 16394
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e+8))) = aD
	t = 343
	goto b
bN:
	f3 = 1
	m.StepsLeft = b - 1
	lP = Fn5534(m, f3, 36)
	a = m.M
	b = m.StepsLeft
	lQ = m.G1
	if lQ == f3 {
		i = e
		j = h
		k = C
		l = do
		n = x
		o = w
		p = g
		q = 17
		goto a
	}
	aE = lP
	goto bO
bP:
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = 16392
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e+8))) = aE
	t = 344
	goto b
bR:
	f4 = 1
	m.StepsLeft = b - 1
	lT = Fn5534(m, f4, 36)
	a = m.M
	b = m.StepsLeft
	lU = m.G1
	if lU == f4 {
		i = e
		j = h
		k = C
		l = dp
		n = x
		o = w
		p = g
		q = 18
		goto a
	}
	aF = lT
	goto bS
bT:
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e+8))) = aF
	t = 339
	goto b
bV:
	f5 = 1
	m.StepsLeft = b - 1
	lX = Fn5534(m, f5, 36)
	a = m.M
	b = m.StepsLeft
	lY = m.G1
	if lY == f5 {
		i = e
		j = h
		k = C
		l = dq
		n = x
		o = w
		p = g
		q = 19
		goto a
	}
	aG = lX
	goto bW
bX:
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e+8))) = aG
	t = 340
	goto b
bZ:
	f6 = 1
	m.StepsLeft = b - 1
	l4 = Fn5534(m, f6, 36)
	a = m.M
	b = m.StepsLeft
	l5 = m.G1
	if l5 == f6 {
		i = e
		j = h
		k = C
		l = dr
		n = x
		o = w
		p = g
		q = 20
		goto a
	}
	ag = l4
	goto b0
b1:
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = 16
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e+8))) = ag
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(e+241))))
	cb = base.B2i32(l7&1 == 0)
	goto b2
b3:
	if cb != 0 {
		f7 = cb
		goto b7
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(e - -64)))
	cc = l9
	goto b4
b5:
	m.StepsLeft = b - 1
	mb = Fn7679(m, e, cc, 4224, 10437)
	a = m.M
	b = m.StepsLeft
	mc = m.G1
	if mc == 1 {
		i = e
		j = cc
		k = C
		l = ag
		n = x
		o = w
		p = g
		q = 21
		goto a
	}
	goto b6
b8:
	*(*int32)(unsafe.Add(a, uint32(e - -64))) = 4224
	t = 337
	goto b
ca:
	f9 = 0
	mf = m.G1
	if mf == 2 {
		goto dm
	}
	ah = e
	du = 16860212
	ga = f9
dn:
	mn = m.G1
	if mn == 2 {
		goto do
	}
	gb = f9
dp:
	mu = m.G1
	if mu == 0 {
		goto dq
	}
	cd = ga
dr:
	my = m.G1
	ge = 0
	if base.B2i32(my == ge)|base.B2i32(gb == ge) != 0 {
		goto ds
	}
dt:
	mA = m.G1
	if mA == 0 {
		goto du
	}
B:
	mK = m.G1
	if mK == 1 {
		i = e
		j = f8
		k = C
		l = ds
		n = x
		o = w
		p = g
		q = 22
		goto a
	}
	goto cb
dm:
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi - 12
	mj = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(mj)))
	mk = *(*int32)(unsafe.Add(a, uint32(dt)))
	ml = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	mm = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	ah = mk
	du = ml
	ga = mm
	goto dn
dv:
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = 0
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF + 4
	mG = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = ah
	*(*int32)(unsafe.Add(a, uint32(dv)+4)) = du
	*(*int32)(unsafe.Add(a, uint32(dv)+8)) = cd
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ + 12
	goto B
do:
	mo = m.G2
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = mq - 4
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	gb = mt
	goto dp
dq:
	mv = m.G0
	aH = mv - 16
	m.G0 = aH
	gc = *(*int32)(unsafe.Add(a, uint32(ah+144)))
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = gc
	*(*int32)(unsafe.Add(a, uint32(aH))) = gc
	mw = *(*int32)(unsafe.Add(a, uint32(ah+40)))
	gd = *(*int32)(unsafe.Add(a, uint32(ah+36)))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = mw - gd
	mx = *(*int32)(unsafe.Add(a, uint32(ah+48)))
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = mx - gd
	cd = aH
	goto dr
ds:
	m.StepsLeft = b - 1
	Fn7689(m, ah, cd, du)
	a = m.M
	b = m.StepsLeft
	mz = m.G1
	if mz == 1 {
		goto dv
	}
	goto dt
du:
	m.G0 = cd + 16
	goto B
cc:
	gf = ds
	goto cd
ce:
	m.G0 = H + 32
	m.StepsLeft = b
	return t
}
func Fn8545(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aK, km, kn, ko, kp, kq, an, kr, ks, kt, ku, kv, kw, d, c, fQ int32
	var dI, ao, fR, kx, ky, kz, kA, kB, kC, kD, f, kE, kF, fS, kG, bI int32
	var aL, kH, fT, kI, kJ, bJ, kK, dJ, fU, fV, dK, B, bK, dL, kL, ap int32
	var dM, kM, kN, aM, fW, fX, kO, fY, fZ, f0, dN, f1, kP, dO, dP, aN int32
	var aO, kQ, bL, kR, kS, kT, kU, kV, aP, kW, kX, kY, kZ, k0, aq, bM int32
	var f2, f3, f4, k1, k2, k3, k4, k5, k6, k7, dQ, k8, k9, ae, f5, aQ int32
	var bN, bO, la, f6, lb, lc, aR, ld, dR, le, dS, bP, lf, lg, f7, bQ int32
	var f8, lh, dT, li, lj, dU, lk, f9, ga, gb, ll, gc, gd, ge, lm, ln int32
	var lo, lp, lq, lr, aS, ls, lt, lu, gf, gg, lv, aT, lw, bR, gh, bS int32
	var lx, dV, aU, dW, bT, ly, gi, gj, gk, V, E, F, lz, aV, lA, gl int32
	var lB, gm, dX, v, lC, bU, lD, aW, dY, gn, gp, lE, gq, gr, lF, gs int32
	var dZ, d0, lG, aX, gt, lH, bV, gu, d1, d2, d3, bW, lI, bX, lJ, lK int32
	var lL, lM, lN, aY, lO, lP, lQ, lR, lS, ar, bY, gv, gw, gx, lT, lU int32
	var lV, lW, lX, lY, lZ, d4, l2, l3, af, gy, aZ, bZ, b0, l4, gz, l5 int32
	var l6, a0, l7, d5, l8, d6, b1, l9, ma, gA, b2, gB, mb, d7, mc, md int32
	var d8, me, gC, gD, gE, mf, gF, gG, gH, mg, mh, mi, mj, mk, ml, a1 int32
	var mm, mn, mo, gI, mp, b3, mq, gJ, gK, d9, ea, mr, ms, gL, e, R int32
	var C, z, mt, mu, b4, mv, mw, mx, eb, my, b5, mz, gM, mA, gN, b6 int32
	var s, mB, W, ec, mC, mD, ed, mE, ee, b7, mF, a2, gO, mG, b8, gP int32
	var ef, eg, eh, a3, mH, b9, mI, mJ, mK, mL, mM, a4, mN, mO, mP, mQ int32
	var mR, as, ca, gQ, gR, gS, mS, mT, mU, mV, mW, mX, mY, ei, mZ, m0 int32
	var ag, gT, a5, cb, cc, m1, gU, m2, m3, a6, m4, ej, m5, ek, cd, m6 int32
	var m7, gV, ce, gW, m8, el, m9, na, em, nb, gX, gY, gZ, nc, g0, g1 int32
	var g2, nd, ne, nf, ng, nh, ni, a7, nj, nk, nl, g3, nm, a8, nn, g4 int32
	var a9, no, g5, np, g6, g7, en, cf, nq, g8, g9, eo, cg, nr, ha, ch int32
	var t, ns, ba, nt, bb, hb, nu, hc, hd, nv, he, ep, eq, nw, bc, hf int32
	var nx, ci, hg, er, es, et, bd, ny, cj, nz, nA, nB, nC, nD, be, nE int32
	var nF, nG, nH, nI, at, ck, hh, hi, hj, nJ, nK, nL, nM, nN, nO, nP int32
	var eu, nQ, nR, ah, hk, bf, cl, cm, nS, hl, nT, nU, bg, nV, ev, nW int32
	var ew, cn, nX, nY, hm, co, hn, nZ, ex, n0, n1, ey, n2, ho, hp, hq int32
	var n3, hr, hs, ht, n4, n5, n6, n7, n8, n9, bh, oa, ob, oc, hu, od int32
	var bi, oe, ez, cp, of, hv, hw, bj, bk, og, hx, bl, oh, hy, cq, bm int32
	var oi, eA, oj, ok, ol, om, on, au, oo, op, oq, or, os, ot, eB, cr int32
	var cs, ct, hz, hA, ou, ov, ow, ox, oy, oz, oA, eC, oB, oC, eD, hB int32
	var oD, oE, oF, cu, cv, eE, oG, hC, hD, oH, oI, X, oJ, oK, hE, cw int32
	var cx, eF, oL, hF, hG, hH, oM, hI, hJ, hK, hL, oN, hM, oO, oP, hN int32
	var hO, hP, hQ, oQ, oR, oS, oT, oU, oV, av, oW, oX, oY, hR, oZ, G int32
	var o0, o1, hS, eG, o2, o3, o4, bn, cy, cz, cA, cB, o5, hT, o6, hU int32
	var hV, u, w, cC, g, bo, o7, cD, o8, Y, H, o9, pa, pb, cE, pc int32
	var cF, pd, hW, hX, eH, eI, pe, cG, pf, pg, ph, pi, pj, bp, pk, pl int32
	var pm, pn, po, aw, cH, hY, hZ, h0, pp, pq, pr, ps, pt, pu, pv, eJ int32
	var pw, px, ai, h1, bq, cI, cJ, py, h2, pz, pA, br, pB, eK, pC, eL int32
	var cK, pD, pE, h3, cL, h4, pF, eM, pG, pH, eN, pI, h5, h6, h7, pJ int32
	var h8, h9, ia, pK, pL, pM, pN, pO, pP, bs, pQ, pR, pS, ib, pT, bt int32
	var pU, ic, pV, id, pW, ie, ig, ih, eO, pX, ii, ij, eP, aj, pY, pZ int32
	var ik, il, p0, p1, p2, p3, im, in, p4, cM, p5, io, ip, cN, cO, p6 int32
	var eQ, p7, p8, p9, qa, qb, cP, qc, qd, qe, qf, cQ, Z, iq, ir, qg int32
	var qh, qi, qj, qk, ql, qm, cR, qn, qo, eR, is, cS, eS, qp, it, qq int32
	var qr, J, qs, cT, qt, qu, iu, qv, qw, eT, qx, qy, qz, qA, qB, eU int32
	var eV, eW, eX, qC, qD, qE, qF, qG, qH, cU, qI, qJ, qK, iv, qL, eY int32
	var qM, r, K, L, y, qN, S, iw, eZ, e0, ix, qO, e1, iy, iz, qP int32
	var iA, iB, iC, e2, e3, iD, qQ, iE, bu, bv, iF, iG, bw, bx, qR, qS int32
	var qT, by, qU, qV, qW, qX, iH, iI, qY, cV, cW, qZ, e4, q0, q1, q2 int32
	var q3, q4, cX, q5, q6, q7, q8, cY, aa, iJ, iK, q9, ra, rb, rc, rd int32
	var re, rf, cZ, rg, rh, e5, iL, c0, e6, ri, iM, rj, rk, N, rl, c1 int32
	var rm, rn, iN, ro, rp, e7, rq, rr, rs, rt, ru, e8, e9, fa, fb, rv int32
	var rw, rx, ry, rz, rA, c2, rB, rC, rD, iO, rE, fc, rF, o, p, O int32
	var A, q, rG, c3, rH, c4, rI, rJ, c5, rK, rL, rM, c6, rN, rO, c7 int32
	var rP, rQ, rR, fd, rS, iP, iQ, rT, iR, iS, rU, fe, bz, rV, iT, rW int32
	var rX, rY, rZ, r0, iU, r1, r2, bA, iV, r3, r4, r5, r6, r7, r8, r9 int32
	var ff, sa, c8, sb, iW, iX, iY, iZ, i0, fg, c9, sc, i1, sd, se, fh int32
	var sf, da, i2, sg, sh, i3, si, i4, sj, i5, i6, i7, sk, sl, sm, sn int32
	var so, sp, i8, sq, sr, ss, db, st, dc, su, sv, sw, dd, sx, sy, bB int32
	var sz, i9, sA, sB, sC, sD, sE, ja, sF, sG, bC, jb, sH, sI, sJ, sK int32
	var sL, sM, sN, fi, sO, de, sP, jc, jd, je, jf, jg, fj, df, sQ, jh int32
	var sR, sS, fk, sT, dg, ji, sU, sV, jj, sW, jk, sX, jl, jm, jn, sY int32
	var sZ, s0, s1, s2, s3, jo, s4, s5, s6, dh, s7, di, s8, s9, ta, jp int32
	var jq, D, I, tb, dj, tc, jr, js, jt, ju, td, fl, fm, te, dk, tf int32
	var tg, th, ti, tj, dl, tk, tl, tm, jv, jw, jx, tn, to, tp, tq, tr int32
	var ts, tt, fn, tu, tv, fo, jy, tw, dm, dn, fp, tx, jz, ty, tz, ab int32
	var tA, fq, tB, tC, tD, jA, tE, tF, jB, jC, jD, tG, tH, tI, tJ, tK int32
	var tL, do, tM, tN, tO, jE, tP, fr, tQ, ax, dp, ak, tR, tS, jF, fs int32
	var tT, jG, jH, jI, jJ, jK, U, dq, ay, az, tU, jL, aA, tV, dr, ft int32
	var tW, tX, tY, fu, tZ, aB, P, jM, ac, t0, bD, t1, t2, al, t3, t4 int32
	var ds, t5, t6, t7, dt, t8, t9, ua, du, ub, uc, ud, fv, ue, aC, bE int32
	var bF, uf, jN, ug, uh, ui, uj, uk, dv, ul, um, un, uo, fw, fx, fy int32
	var jO, up, uq, ur, us, ut, uu, uv, fz, uw, ux, aD, dw, dx, am, uy int32
	var jP, jQ, uz, uA, uB, uC, fA, uD, fB, uE, uF, jR, uG, jS, jT, uH int32
	var uI, uJ, uK, uL, uM, dy, uN, uO, uP, jU, uQ, fC, uR, fD, fE, fF int32
	var fG, fH, uS, jV, uT, uU, uV, uW, uX, uY, uZ, jW, u0, u1, u2, u3 int32
	var u4, u5, u6, jX, u7, u8, fI, u9, jY, jZ, va, vb, vc, vd, ve, vf int32
	var vg, j0, vh, vi, vj, vk, vl, vm, vn, T, bG, aE, aF, aG, vo, j1 int32
	var bH, vp, j2, dz, dA, vq, fJ, vr, vs, vt, vu, vv, aH, vw, vx, vy int32
	var vz, vA, vB, fK, dB, dC, dD, j3, j4, vC, vD, vE, vF, vG, vH, vI int32
	var fL, vJ, vK, fM, j5, vL, vM, vN, dE, dF, fN, vO, j6, j7, vP, vQ int32
	var ad, vR, vS, j8, dG, dH, fO, vT, j9, ka, kb, vU, kc, kd, ke, kf int32
	var vV, kg, vW, vX, kh, ki, kj, kk, vY, vZ, v0, v1, v2, v3, aI, v4 int32
	var v5, v6, kl, v7, Q, v8, v9, wa, wb, x, wc, h, i, j, k, l int32
	var n, wd, we, wf, wg, wh, wi, aJ, wj, wk, wl int32
	var wm, wn, fP float64
	aK = 0
	km = m.G1
	if km == 2 {
		goto aG
	}
	d = l0
	c = l1
	fQ = aK
	dI = aK
	ao = aK
	fR = aK
aH:
	kx = m.G1
	if kx == 2 {
		goto aI
	}
	f = aK
aJ:
	kE = m.G1
	if kE == 0 {
		goto aK
	}
	bI = fQ
	aL = fR
aL:
	kH = m.G1
	fT = 0
	if base.B2i32(kH == fT)|base.B2i32(f == fT) != 0 {
		goto aM
	}
	bJ = bI
aN:
	kK = m.G1
	if kK == 0 {
		goto aO
	}
	B = bJ
	bK = dI
	dL = ao
aP:
	kL = m.G1
	if kL == 0 {
		goto aQ
	}
	ap = bK
	dM = dL
aR:
	kM = m.G1
	if kM == 0 {
		goto aS
	}
	aN = ap
	aO = dM
aT:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(f == 1) != 0 {
		goto aU
	}
	aT = B
aV:
	lw = m.G1
	if lw == 0 {
		goto aW
	}
	bR = aT
	gh = aN
	bS = aO
aX:
	lx = m.G1
	if lx == 0 {
		goto aY
	}
	aU = bR
	dW = gh
	bT = bS
K:
	ly = m.G1
	if ly == 0 {
		goto aZ
	}
	gj = aU
	gk = dW
a0:
	V = gj
	E = gk
	F = bT
f:
	lz = m.G1
	if lz != 0 {
		goto a1
	}
	aV = base.B2i32(c == 0)
a2:
	lA = m.G1
	if lA == 0 {
		goto a3
	}
	dX = aV
	v = E
a4:
	lC = m.G1
	if lC == 0 {
		goto a5
	}
	d3 = dX
	bW = F
a6:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(f == 2) != 0 {
		goto a7
	}
	b3 = d3
a8:
	mq = m.G1
	if mq == 0 {
		goto a9
	}
	gK = b3
ba:
	d9 = gK
	ea = bW
L:
	mr = m.G1
	if mr == 0 {
		goto bb
	}
	gL = c
bc:
	e = gL
	R = d9
	C = v
	z = ea
e:
	mt = m.G1
	if mt == 0 {
		goto bd
	}
	b4 = R
be:
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(f == 3) != 0 {
		goto bf
	}
	eb = b4
bg:
	my = m.G1
	if my != 0 {
		goto bh
	}
	b5 = base.B2i32(eb == 0)
bi:
	mz = m.G1
	if mz == 0 {
		goto bj
	}
	b6 = b5
	s = C
bk:
	mB = m.G1
	if mB == 0 {
		goto bl
	}
	W = b6
	ec = z
bm:
	mC = m.G1
	if mC == 0 {
		goto bn
	}
	eh = W
	a3 = ec
bo:
	mH = m.G1
	if base.B2i32(mH == 0)|base.B2i32(f == 4) != 0 {
		goto bp
	}
	a8 = eh
bq:
	nn = m.G1
	if nn == 0 {
		goto br
	}
	g4 = a8
	a9 = a3
bs:
	no = m.G1
	if no == 0 {
		goto bt
	}
	en = g4
	cf = a9
M:
	nq = m.G1
	if nq == 0 {
		goto bu
	}
	g9 = en
bv:
	eo = g9
	cg = cf
N:
	nr = m.G1
	if nr == 0 {
		goto bw
	}
	ch = eo
	t = s
bx:
	ns = m.G1
	if ns == 0 {
		goto by
	}
	et = ch
	bd = cg
bz:
	ny = m.G1
	if base.B2i32(ny == 0)|base.B2i32(f == 5) != 0 {
		goto bA
	}
	bi = et
bB:
	oe = m.G1
	if oe == 0 {
		goto bC
	}
	ez = bi
	cp = bd
O:
	of = m.G1
	if of == 0 {
		goto bD
	}
	hw = ez
bE:
	bj = hw
	bk = cp
P:
	og = m.G1
	if og == 0 {
		goto bF
	}
	cq = d
	bm = e
bG:
	oi = m.G1
	if base.B2i32(oi == 0)|base.B2i32(f == 6) != 0 {
		goto bH
	}
	G = t
bI:
	o0 = m.G1
	if o0 == 0 {
		goto bJ
	}
	eG = cq
bK:
	o2 = m.G1
	if base.B2i32(o2 == 0)|base.B2i32(f == 7) != 0 {
		goto bL
	}
bM:
	o4 = m.G1
	if o4 == 0 {
		x = G
		goto b
	}
	bn = eG
	cy = bm
	cz = bj
	cA = G
	cB = bk
v:
	o5 = m.G1
	if o5 == 0 {
		goto bN
	}
	hU = cz
	hV = cA
bO:
	u = bn
	w = cy
	cC = hU
	g = hV
	bo = cB
w:
	o7 = m.G1
	if o7 != 0 {
		goto bP
	}
	cD = g & 1
bQ:
	o8 = m.G1
	if o8 == 0 {
		goto bR
	}
	Y = cD
	H = bo
bS:
	o9 = m.G1
	if o9 == 0 {
		goto bT
	}
	eI = Y
bU:
	pe = m.G1
	if base.B2i32(pe == 0)|base.B2i32(f == 8) != 0 {
		goto bV
	}
	bt = eI
bW:
	pU = m.G1
	if pU == 0 {
		goto bX
	}
	ic = bt
bY:
	pV = m.G1
	if pV == 0 {
		goto bZ
	}
	ih = ic
	eO = H
b0:
	pX = m.G1
	if pX == 0 {
		goto b1
	}
	ij = ih
b2:
	eP = ij
	aj = eO
Q:
	pY = m.G1
	if pY == 0 {
		goto b3
	}
	cN = u
	cO = eP
b4:
	p6 = m.G1
	if base.B2i32(p6 == 0)|base.B2i32(f == 9) != 0 {
		goto b5
	}
	eY = g
b6:
	qM = m.G1
	if qM == 0 {
		x = eY
		goto b
	}
	r = cN
	K = cO
	L = eY
	y = aj
c:
	qN = m.G1
	if qN == 0 {
		goto b7
	}
	bw = K
	bx = L
b8:
	qR = m.G1
	if base.B2i32(qR == 0)|base.B2i32(f == 10) != 0 {
		goto b9
	}
	by = w
ca:
	qU = m.G1
	if qU == 0 {
		goto cb
	}
	cW = r
cc:
	qZ = m.G1
	if base.B2i32(qZ == 0)|base.B2i32(f == 11) != 0 {
		goto cd
	}
	fc = bx
ce:
	rF = m.G1
	if rF == 0 {
		x = fc
		goto b
	}
	o = cW
	p = by
	O = bw
	A = fc
	q = y
d:
	rG = m.G1
	if rG != 0 {
		goto cf
	}
	c3 = base.B2i32(p&1 == 0)
cg:
	rH = m.G1
	if rH == 0 {
		goto ch
	}
	c4 = c3
ci:
	rI = m.G1
	if rI == 0 {
		goto cj
	}
	c5 = c4
ck:
	rK = m.G1
	if base.B2i32(rK == 0)|base.B2i32(f == 12) != 0 {
		goto cl
	}
	c6 = A
cm:
	rN = m.G1
	if rN == 0 {
		goto cn
	}
	c7 = c5
co:
	rP = m.G1
	if base.B2i32(rP == 0)|base.B2i32(f == 13) != 0 {
		goto cp
	}
	fd = c7
cq:
	rS = m.G1
	if rS == 0 {
		jq = p
		D = fd
		I = c6
		goto cr
	}
	iP = fd
	iQ = c6
cs:
	rT = m.G1
	if rT == 0 {
		goto ct
	}
	fe = iP
	bz = iQ
cu:
	rV = m.G1
	if base.B2i32(rV == 0)|base.B2i32(f == 14) != 0 {
		goto cv
	}
	dc = fe
cw:
	su = m.G1
	if base.B2i32(su == 0)|base.B2i32(f == 15) != 0 {
		goto cx
	}
	dd = bz
cy:
	sx = m.G1
	if sx == 0 {
		goto cz
	}
	bB = dc
cA:
	sz = m.G1
	if base.B2i32(sz == 0)|base.B2i32(f == 16) != 0 {
		goto cB
	}
	di = p
cC:
	s8 = m.G1
	if base.B2i32(s8 == 0)|base.B2i32(f == 17) != 0 {
		goto cD
	}
	jp = bB
cE:
	jq = di
	D = jp
	I = dd
cr:
	tb = m.G1
	if tb != 0 {
		goto cF
	}
	dj = base.B2i32(I == 0)
cG:
	tc = m.G1
	if tc == 0 {
		goto cH
	}
	fl = o
	fm = dj
cI:
	te = m.G1
	if base.B2i32(te == 0)|base.B2i32(f == 18) != 0 {
		goto cJ
	}
	fr = I
cK:
	tQ = m.G1
	if tQ == 0 {
		x = fr
		goto b
	}
	ax = fl
	dp = fm
	ak = fr
x:
	tR = m.G1
	if tR == 0 {
		goto cL
	}
	jI = dp
	jJ = D
	jK = ak
cM:
	U = ax
	dq = jI
	ay = jJ
	az = jK
y:
	tU = m.G1
	if tU == 0 {
		goto cN
	}
	dr = U
	ft = dq
cO:
	tW = m.G1
	if base.B2i32(tW == 0)|base.B2i32(f == 19) != 0 {
		goto cP
	}
	fu = az
cQ:
	tZ = m.G1
	if tZ == 0 {
		x = fu
		goto b
	}
	aB = dr
	P = ft
	jM = ay
	ac = fu
cR:
	t0 = m.G1
	if t0 != 0 {
		goto cS
	}
	bD = base.B2i32(P == 0)
cT:
	t1 = m.G1
	if t1 == 0 {
		goto cU
	}
	al = bD
cV:
	t3 = m.G1
	if t3 == 0 {
		goto cW
	}
	ds = aB
cX:
	t5 = m.G1
	if base.B2i32(t5 == 0)|base.B2i32(f == 20) != 0 {
		goto cY
	}
cZ:
	t7 = m.G1
	if t7 == 0 {
		goto c0
	}
	dt = ds
c1:
	t8 = m.G1
	if base.B2i32(t8 == 0)|base.B2i32(f == 21) != 0 {
		goto c2
	}
	du = dt
c3:
	ub = m.G1
	if base.B2i32(ub == 0)|base.B2i32(f == 22) != 0 {
		goto c4
	}
	fv = ac
c5:
	ue = m.G1
	if ue == 0 {
		x = fv
		goto b
	}
	aC = du
	bE = al
	bF = fv
z:
	uf = m.G1
	if base.B2i32(uf == 0)|base.B2i32(f == 23) != 0 {
		goto c6
	}
	fC = bF
c7:
	uR = m.G1
	if uR == 0 {
		x = fC
		goto b
	}
	fD = aC
	fE = P
	fF = bE
	fG = fC
	fH = q
c8:
	uS = m.G1
	if base.B2i32(uS == 0)|base.B2i32(f == 24) != 0 {
		goto c9
	}
da:
	vn = m.G1
	if vn == 0 {
		goto db
	}
	T = fD
	bG = fE
	aE = fF
	aF = fG
	aG = fH
h:
	vo = m.G1
	if vo == 0 {
		goto dc
	}
	dz = T
	dA = bG
dd:
	vq = m.G1
	if base.B2i32(vq == 0)|base.B2i32(f == 25) != 0 {
		goto de
	}
	Q = aF
df:
	v8 = m.G1
	if v8 == 0 {
		goto dg
	}
dh:
	wa = m.G1
	if base.B2i32(wa == 0)|base.B2i32(f == 26) != 0 {
		goto di
	}
dj:
	x = Q
b:
	wc = m.G1
	if wc == 0 {
		goto dk
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp - 24
	kq = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(kq)))
	kr = *(*int32)(unsafe.Add(a, uint32(an)))
	ks = *(*int32)(unsafe.Add(a, uint32(an)+8))
	kt = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ku = *(*int32)(unsafe.Add(a, uint32(an)+16))
	kv = *(*int32)(unsafe.Add(a, uint32(an)+20))
	kw = *(*int32)(unsafe.Add(a, uint32(an)+4))
	d = kr
	c = kw
	fQ = ks
	dI = kt
	ao = ku
	fR = kv
	goto aH
a:
	wd = m.G2
	we = *(*int32)(unsafe.Add(a, uint32(wd)))
	*(*int32)(unsafe.Add(a, uint32(we))) = n
	wf = m.G2
	wg = m.G2
	wh = *(*int32)(unsafe.Add(a, uint32(wg)))
	*(*int32)(unsafe.Add(a, uint32(wf))) = wh + 4
	wi = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(wi)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = h
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(aJ)+20)) = aL
	wj = m.G2
	wk = m.G2
	wl = *(*int32)(unsafe.Add(a, uint32(wk)))
	*(*int32)(unsafe.Add(a, uint32(wj))) = wl + 24
	m.StepsLeft = b
	return 0
aI:
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA - 4
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	f = kD
	goto aJ
aK:
	kF = m.G0
	fS = kF - 16
	m.G0 = fS
	kG = *(*int32)(unsafe.Add(a, _consts[40]))
	bI = kG
	aL = fS
	goto aL
aM:
	m.StepsLeft = b - 1
	kI = Fn7513(m, c, bI)
	a = m.M
	b = m.StepsLeft
	kJ = m.G1
	if kJ == 1 {
		h = d
		i = c
		j = bI
		k = dI
		l = ao
		n = 0
		goto a
	}
	bJ = kI
	goto aN
aO:
	if bJ == 0 {
		goto dl
	}
	dJ = c & 3
	if c == 0 {
		dK = ao
		goto R
	}
	if dJ != 0 {
		dK = ao
		goto R
	}
	fU = *(*int32)(unsafe.Add(a, uint32(c)))
	fV = base.B2i32(fU&31 == 4)
	if fU&31 == 4 {
		V = dJ
		E = 0
		F = fV
		goto f
	}
	dK = fV
R:
	B = dJ
	bK = c & 1
	dL = dK
	goto aP
dl:
	V = bJ
	E = c & 3
	F = ao
	goto f
aQ:
	if bK != 0 {
		aU = B
		dW = bK
		bT = dL
		goto K
	}
	ap = c & 2
	dM = base.B2i32(c == 0)
	goto aR
aS:
	if dM != 0 {
		goto S
	}
	if ap != 0 {
		goto S
	}
	kN = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = kN&31 - 4
	switch aM {
	case 0:
		bR = B
		gh = ap
		bS = aM
		goto aX
	default:
	case 6:
		aU = B
		dW = ap
		bT = aM
		goto K
	case 11:
		goto dm
	}
S:
	kO = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	fY = kO & 32
	if fY != 0 {
		dP = fY
		goto A
	}
	fZ = 0
	f0 = base.B2i32(c == fZ)
	if f0 == base.B2i32(ap == fZ) {
		goto dn
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c+4)))
	f1 = *(*int32)(unsafe.Add(a, _consts[37]))
	kP = base.B2i32(dN == f1)
	if dN == f1 {
		dP = kP
		goto A
	}
	dO = *(*int32)(unsafe.Add(a, _consts[42]))
	if dN != dO {
		dP = dO
		goto A
	}
	V = B
	E = B
	F = dO
	goto f
dm:
	fW = *(*int32)(unsafe.Add(a, uint32(c+12)))
	fX = base.B2i32(fW == 1)
	if fW == 1 {
		T = d
		bG = c
		aE = fX
		aF = B
		aG = aM
		goto h
	}
	V = fX
	E = B
	F = aM
	goto f
A:
	aN = B
	aO = dP
	goto aT
dn:
	V = B
	E = B
	F = f0
	goto f
aU:
	bL = 0
	kR = m.G1
	if kR == 2 {
		goto do
	}
	aq = c
	bM = 1
	f2 = bL
	f3 = bL
	f4 = bL
dp:
	k1 = m.G1
	if k1 == 2 {
		goto dq
	}
	dQ = bL
dr:
	k8 = m.G1
	if k8 == 0 {
		goto ds
	}
	aQ = f2
	bN = f3
	bO = f4
dt:
	la = m.G1
	f6 = 0
	if base.B2i32(la == f6)|base.B2i32(dQ == f6) != 0 {
		goto du
	}
	aR = bN
dv:
	ld = m.G1
	if ld != 0 {
		goto dw
	}
	dR = base.B2i32(aR == 0)
dx:
	le = m.G1
	if le == 0 {
		goto dy
	}
	f8 = aR
dz:
	lh = m.G1
	if base.B2i32(lh == 0)|base.B2i32(dQ == 1) != 0 {
		goto dA
	}
	dU = aq
dB:
	lk = m.G1
	if lk != 0 {
		goto dC
	}
	if dU&-3 != 0 {
		goto dD
	}
	f9 = 0
dE:
	ga = f9
dF:
	gb = ga
dG:
	ll = m.G1
	if ll == 0 {
		goto dH
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	gg = 1
	lv = m.G1
	if lv == gg {
		h = d
		i = c
		j = B
		k = aN
		l = aO
		n = gg
		goto a
	}
	aT = gf
	goto aV
do:
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU - 20
	kV = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(kV)))
	kW = *(*int32)(unsafe.Add(a, uint32(aP)))
	kX = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	kY = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	kZ = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	k0 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	aq = kW
	bM = k0
	f2 = kX
	f3 = kY
	f4 = kZ
	goto dp
U:
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = ge
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq + 4
	lr = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aq
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = gc
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = gd
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu + 20
	gf = 0
	goto T
dq:
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 - 4
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	dQ = k7
	goto dr
ds:
	k9 = m.G0
	ae = k9 - 32
	m.G0 = ae
	f5 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(ae)+28)) = f5
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 303130
	aQ = ae
	bN = f5
	bO = ae + 8
	goto dt
du:
	m.StepsLeft = b - 1
	lb = Fn10736(m, bN, aq, 140, bO)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		gc = bN
		gd = bO
		ge = 0
		goto U
	}
	aR = lb
	goto dv
dw:
	dR = bO
	goto dx
dy:
	if dR != 0 {
		bQ = aR
		goto i
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	if dS == 0 {
		bQ = dS
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(dS+8)))
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if lf&15 != 1 {
		bQ = bP
		goto i
	}
	lg = *(*int32)(unsafe.Add(a, uint32(bP+8)))
	if lg != 3612 {
		bQ = bP
		goto i
	}
	if aq == bM {
		goto dI
	}
	f7 = 0
dJ:
	gb = f7
	goto dG
i:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bM
	f8 = bQ
	goto dz
dI:
	f7 = 6
	goto dJ
dA:
	dT = 1
	m.StepsLeft = b - 1
	li = Fn10737(m, aq, 140, dT, aQ)
	a = m.M
	b = m.StepsLeft
	lj = m.G1
	if lj == dT {
		gc = f8
		gd = dR
		ge = dT
		goto U
	}
	dU = li
	goto dB
dC:
	ga = dU
	goto dF
dD:
	f9 = 6
	goto dE
dH:
	m.G0 = aQ + 32
	gf = gb
	goto T
aW:
	if aT != 0 {
		T = d
		bG = c
		aE = aT
		aF = aN
		aG = aO
		goto h
	}
	V = aT
	E = aN
	F = aO
	goto f
aY:
	wm = *(*float64)(unsafe.Add(a, uint32(c+12)))
	dV = base.F64_ne(wm, float64(0))
	if dV != 0 {
		V = dV
		E = bR
		F = bS
		goto f
	}
	T = d
	bG = c
	aE = dV
	aF = bR
	aG = bS
	goto h
aZ:
	gi = base.B2i32(c == 1)
	if c == 1 {
		T = d
		bG = c
		aE = gi
		aF = aU
		aG = bT
		goto h
	}
	gj = gi
	gk = aU
	goto a0
a1:
	aV = V
	goto a2
a3:
	if aV != 0 {
		e = c
		R = aV
		C = E
		z = F
		goto e
	}
	if E != 0 {
		e = c
		R = aV
		C = E
		z = F
		goto e
	}
	gl = *(*int32)(unsafe.Add(a, uint32(c)))
	lB = base.B2i32(gl&31 != 15)
	if gl&31 != 15 {
		e = c
		R = lB
		C = E
		z = F
		goto e
	}
	gm = *(*int32)(unsafe.Add(a, uint32(c+16)))
	dX = gm & 1
	v = gm
	goto a4
a5:
	if dX != 0 {
		dY = F
		goto V
	}
	bU = v & 2
	if v == 0 {
		goto W
	}
	if bU != 0 {
		goto W
	}
	lD = *(*int32)(unsafe.Add(a, uint32(v)))
	aW = lD&31 - 10
	switch aW {
	case 0:
		dY = aW
		goto V
	default:
	case 5:
		goto dK
	}
W:
	lF = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	gs = lF & 32
	if gs != 0 {
		d1 = bU
		d2 = gs
		goto X
	}
	dZ = 0
	d0 = base.B2i32(v == dZ)
	lG = base.B2i32(d0 == base.B2i32(bU == dZ))
	if d0 == base.B2i32(bU == dZ) {
		e = c
		R = lG
		C = v
		z = d0
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(v+4)))
	gt = *(*int32)(unsafe.Add(a, _consts[37]))
	lH = base.B2i32(aX == gt)
	if aX == gt {
		d1 = aX
		d2 = lH
		goto X
	}
	bV = *(*int32)(unsafe.Add(a, _consts[42]))
	gu = base.B2i32(bV == aX)
	if bV == aX {
		e = c
		R = gu
		C = v
		z = bV
		goto e
	}
	d1 = gu
	d2 = bV
X:
	d3 = d1
	bW = d2
	goto a6
dK:
	gp = *(*int32)(unsafe.Add(a, uint32(v+12)))
	lE = base.B2i32(gp != 3)
	if gp != 3 {
		e = c
		R = lE
		C = v
		z = aW
		goto e
	}
	gq = *(*int32)(unsafe.Add(a, uint32(v+16)))
	gr = base.B2i32(gq == 3)
	if gq == 3 {
		d9 = gr
		ea = aW
		goto L
	}
	e = c
	R = gr
	C = v
	z = aW
	goto e
V:
	gn = base.B2i32(v == 3)
	if v == 3 {
		d9 = gn
		ea = dY
		goto L
	}
	e = c
	R = gn
	C = v
	z = dY
	goto e
a7:
	bX = 0
	lJ = m.G1
	if lJ == 2 {
		goto dL
	}
	ar = v
	bY = 3
	gv = bX
	gw = bX
	gx = bX
dM:
	lT = m.G1
	if lT == 2 {
		goto dN
	}
	d4 = bX
dO:
	l2 = m.G1
	if l2 == 0 {
		goto dP
	}
	aZ = gv
	bZ = gw
	b0 = gx
dQ:
	l4 = m.G1
	gz = 0
	if base.B2i32(l4 == gz)|base.B2i32(d4 == gz) != 0 {
		goto dR
	}
	a0 = bZ
dS:
	l7 = m.G1
	if l7 != 0 {
		goto dT
	}
	d5 = base.B2i32(a0 == 0)
dU:
	l8 = m.G1
	if l8 == 0 {
		goto dV
	}
	gB = a0
dW:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(d4 == 1) != 0 {
		goto dX
	}
	d8 = ar
dY:
	me = m.G1
	if me != 0 {
		goto dZ
	}
	if d8&-3 != 0 {
		goto d0
	}
	gC = 0
d1:
	gD = gC
d2:
	gE = gD
d3:
	mf = m.G1
	if mf == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	mp = m.G1
	if mp == 1 {
		h = d
		i = c
		j = d3
		k = v
		l = bW
		n = 2
		goto a
	}
	b3 = gI
	goto a8
dL:
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM - 20
	lN = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(lN)))
	lO = *(*int32)(unsafe.Add(a, uint32(aY)))
	lP = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	lQ = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	lR = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	lS = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	ar = lO
	bY = lS
	gv = lP
	gw = lQ
	gx = lR
	goto dM
Z:
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = gH
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk + 4
	ml = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = ar
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = gF
	*(*int32)(unsafe.Add(a, uint32(a1)+16)) = gG
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo + 20
	gI = 0
	goto Y
dN:
	lU = m.G2
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = lW - 4
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	d4 = lZ
	goto dO
dP:
	l3 = m.G0
	af = l3 - 32
	m.G0 = af
	gy = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(af)+28)) = gy
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 303130
	aZ = af
	bZ = gy
	b0 = af + 8
	goto dQ
dR:
	m.StepsLeft = b - 1
	l5 = Fn10736(m, bZ, ar, 140, b0)
	a = m.M
	b = m.StepsLeft
	l6 = m.G1
	if l6 == 1 {
		gF = bZ
		gG = b0
		gH = 0
		goto Z
	}
	a0 = l5
	goto dS
dT:
	d5 = b0
	goto dU
dV:
	if d5 != 0 {
		b2 = a0
		goto j
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	if d6 == 0 {
		b2 = d6
		goto j
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d6+8)))
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if l9&15 != 1 {
		b2 = b1
		goto j
	}
	ma = *(*int32)(unsafe.Add(a, uint32(b1+8)))
	if ma != 3612 {
		b2 = b1
		goto j
	}
	if ar == bY {
		goto d5
	}
	gA = 0
d6:
	gE = gA
	goto d3
j:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bY
	gB = b2
	goto dW
d5:
	gA = 6
	goto d6
dX:
	d7 = 1
	m.StepsLeft = b - 1
	mc = Fn10737(m, ar, 140, d7, aZ)
	a = m.M
	b = m.StepsLeft
	md = m.G1
	if md == d7 {
		gF = gB
		gG = d5
		gH = d7
		goto Z
	}
	d8 = mc
	goto dY
dZ:
	gD = d8
	goto d2
d0:
	gC = 6
	goto d1
d4:
	m.G0 = aZ + 32
	gI = gE
	goto Y
a9:
	gJ = base.B2i32(b3 == 0)
	if b3 == 0 {
		e = c
		R = gJ
		C = v
		z = bW
		goto e
	}
	gK = gJ
	goto ba
bb:
	ms = *(*int32)(unsafe.Add(a, uint32(c+12)))
	gL = ms
	goto bc
bd:
	mu = *(*int32)(unsafe.Add(a, _consts[40]))
	b4 = mu
	goto be
bf:
	m.StepsLeft = b - 1
	mw = Fn7513(m, e, b4)
	a = m.M
	b = m.StepsLeft
	mx = m.G1
	if mx == 1 {
		h = d
		i = e
		j = b4
		k = C
		l = z
		n = 3
		goto a
	}
	eb = mw
	goto bg
bh:
	b5 = eb
	goto bi
bj:
	if b5 != 0 {
		o = d
		p = e
		O = b5
		A = C
		q = z
		goto d
	}
	if e == 0 {
		goto aa
	}
	if e&3 != 0 {
		goto aa
	}
	gM = *(*int32)(unsafe.Add(a, uint32(e)))
	mA = base.B2i32(gM&31 == 4)
	if gM&31 == 4 {
		o = d
		p = e
		O = mA
		A = C
		q = z
		goto d
	}
aa:
	gN = *(*int32)(unsafe.Add(a, uint32(d+16)))
	b6 = gN & 1
	s = gN
	goto bk
bl:
	if b6 != 0 {
		en = b6
		cf = z
		goto M
	}
	W = s & 2
	ec = base.B2i32(s == 0)
	goto bm
bn:
	if ec != 0 {
		goto ab
	}
	if W != 0 {
		goto ab
	}
	mD = *(*int32)(unsafe.Add(a, uint32(s)))
	ed = mD&31 - 10
	switch ed {
	case 0:
		en = W
		cf = ed
		goto M
	default:
	case 5:
		g4 = W
		a9 = ed
		goto bs
	}
ab:
	mE = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	ee = mE & 32
	if ee != 0 {
		ef = W
		eg = ee
		goto ac
	}
	b7 = 0
	mF = base.B2i32(base.B2i32(W == b7) == base.B2i32(s == b7))
	if base.B2i32(W == b7) == base.B2i32(s == b7) {
		o = d
		p = e
		O = mF
		A = s
		q = ee
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	gO = *(*int32)(unsafe.Add(a, _consts[37]))
	mG = base.B2i32(a2 == gO)
	if a2 == gO {
		ef = a2
		eg = mG
		goto ac
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[42]))
	gP = base.B2i32(b8 == a2)
	if b8 == a2 {
		o = d
		p = e
		O = gP
		A = s
		q = b8
		goto d
	}
	ef = gP
	eg = b8
ac:
	eh = ef
	a3 = eg
	goto bo
bp:
	b9 = 0
	mI = m.G1
	if mI == 2 {
		goto d7
	}
	as = s
	ca = 3
	gQ = b9
	gR = b9
	gS = b9
d8:
	mS = m.G1
	if mS == 2 {
		goto d9
	}
	ei = b9
ea:
	mZ = m.G1
	if mZ == 0 {
		goto eb
	}
	a5 = gQ
	cb = gR
	cc = gS
ec:
	m1 = m.G1
	gU = 0
	if base.B2i32(m1 == gU)|base.B2i32(ei == gU) != 0 {
		goto ed
	}
	a6 = cb
ee:
	m4 = m.G1
	if m4 != 0 {
		goto ef
	}
	ej = base.B2i32(a6 == 0)
eg:
	m5 = m.G1
	if m5 == 0 {
		goto eh
	}
	gW = a6
ei:
	m8 = m.G1
	if base.B2i32(m8 == 0)|base.B2i32(ei == 1) != 0 {
		goto ej
	}
	em = as
ek:
	nb = m.G1
	if nb != 0 {
		goto el
	}
	if em&-3 != 0 {
		goto em
	}
	gX = 0
en:
	gY = gX
eo:
	gZ = gY
ep:
	nc = m.G1
	if nc == 0 {
		goto eq
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	nm = m.G1
	if nm == 1 {
		h = d
		i = e
		j = eh
		k = s
		l = a3
		n = 4
		goto a
	}
	a8 = g3
	goto bq
d7:
	mJ = m.G2
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = mL - 20
	mM = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(mM)))
	mN = *(*int32)(unsafe.Add(a, uint32(a4)))
	mO = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	mP = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	mQ = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	mR = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	as = mN
	ca = mR
	gQ = mO
	gR = mP
	gS = mQ
	goto d8
ae:
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = g2
	nf = m.G2
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = nh + 4
	ni = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = as
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = g0
	*(*int32)(unsafe.Add(a, uint32(a7)+16)) = g1
	nj = m.G2
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = nl + 20
	g3 = 0
	goto ad
d9:
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV - 4
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	ei = mY
	goto ea
eb:
	m0 = m.G0
	ag = m0 - 32
	m.G0 = ag
	gT = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(ag)+28)) = gT
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 303130
	a5 = ag
	cb = gT
	cc = ag + 8
	goto ec
ed:
	m.StepsLeft = b - 1
	m2 = Fn10736(m, cb, as, 140, cc)
	a = m.M
	b = m.StepsLeft
	m3 = m.G1
	if m3 == 1 {
		g0 = cb
		g1 = cc
		g2 = 0
		goto ae
	}
	a6 = m2
	goto ee
ef:
	ej = cc
	goto eg
eh:
	if ej != 0 {
		ce = a6
		goto k
	}
	ek = *(*int32)(unsafe.Add(a, uint32(a6+8)))
	if ek == 0 {
		ce = ek
		goto k
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ek+8)))
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if m6&15 != 1 {
		ce = cd
		goto k
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(cd+8)))
	if m7 != 3612 {
		ce = cd
		goto k
	}
	if as == ca {
		goto er
	}
	gV = 0
es:
	gZ = gV
	goto ep
k:
	*(*int32)(unsafe.Add(a, uint32(a5))) = ca
	gW = ce
	goto ei
er:
	gV = 6
	goto es
ej:
	el = 1
	m.StepsLeft = b - 1
	m9 = Fn10737(m, as, 140, el, a5)
	a = m.M
	b = m.StepsLeft
	na = m.G1
	if na == el {
		g0 = gW
		g1 = ej
		g2 = el
		goto ae
	}
	em = m9
	goto ek
el:
	gY = em
	goto eo
em:
	gX = 6
	goto en
eq:
	m.G0 = a5 + 32
	g3 = gZ
	goto ad
br:
	if a8 != 0 {
		eo = a8
		cg = a3
		goto N
	}
	o = d
	p = e
	O = a8
	A = s
	q = a3
	goto d
bt:
	g5 = *(*int32)(unsafe.Add(a, uint32(s+12)))
	np = base.B2i32(g5 != 3)
	if g5 != 3 {
		o = d
		p = e
		O = np
		A = s
		q = a9
		goto d
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(s+16)))
	g7 = base.B2i32(g6 != 3)
	if g6 != 3 {
		o = d
		p = e
		O = g7
		A = s
		q = a9
		goto d
	}
	eo = g7
	cg = a9
	goto N
bu:
	g8 = base.B2i32(s != 3)
	if s != 3 {
		o = d
		p = e
		O = g8
		A = s
		q = cf
		goto d
	}
	g9 = g8
	goto bv
bw:
	ha = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ch = ha & 1
	t = ha
	goto bx
by:
	if ch != 0 {
		ez = ch
		cp = cg
		goto O
	}
	ba = t & 2
	if t == 0 {
		goto af
	}
	if ba != 0 {
		goto af
	}
	nt = *(*int32)(unsafe.Add(a, uint32(t)))
	bb = nt&31 - 10
	switch bb {
	case 0:
		ez = ba
		cp = bb
		goto O
	default:
	case 5:
		goto et
	}
af:
	nv = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	he = nv & 32
	if he != 0 {
		er = ba
		es = he
		goto ag
	}
	ep = 0
	eq = base.B2i32(t == ep)
	nw = base.B2i32(eq == base.B2i32(ba == ep))
	if eq == base.B2i32(ba == ep) {
		u = d
		w = e
		cC = nw
		g = t
		bo = eq
		goto w
	}
	bc = *(*int32)(unsafe.Add(a, uint32(t+4)))
	hf = *(*int32)(unsafe.Add(a, _consts[37]))
	nx = base.B2i32(bc == hf)
	if bc == hf {
		er = bc
		es = nx
		goto ag
	}
	ci = *(*int32)(unsafe.Add(a, _consts[42]))
	hg = base.B2i32(ci == bc)
	if ci == bc {
		u = d
		w = e
		cC = hg
		g = t
		bo = ci
		goto w
	}
	er = hg
	es = ci
ag:
	et = er
	bd = es
	goto bz
et:
	hb = *(*int32)(unsafe.Add(a, uint32(t+12)))
	nu = base.B2i32(hb != 3)
	if hb != 3 {
		u = d
		w = e
		cC = nu
		g = t
		bo = bb
		goto w
	}
	hc = *(*int32)(unsafe.Add(a, uint32(t+16)))
	hd = base.B2i32(hc != 3)
	if hc != 3 {
		bn = d
		cy = e
		cz = hd
		cA = t
		cB = bb
		goto v
	}
	bj = hd
	bk = bb
	goto P
bA:
	cj = 0
	nz = m.G1
	if nz == 2 {
		goto eu
	}
	at = t
	ck = 3
	hh = cj
	hi = cj
	hj = cj
ev:
	nJ = m.G1
	if nJ == 2 {
		goto ew
	}
	eu = cj
ex:
	nQ = m.G1
	if nQ == 0 {
		goto ey
	}
	bf = hh
	cl = hi
	cm = hj
ez:
	nS = m.G1
	hl = 0
	if base.B2i32(nS == hl)|base.B2i32(eu == hl) != 0 {
		goto eA
	}
	bg = cl
eB:
	nV = m.G1
	if nV != 0 {
		goto eC
	}
	ev = base.B2i32(bg == 0)
eD:
	nW = m.G1
	if nW == 0 {
		goto eE
	}
	hn = bg
eF:
	nZ = m.G1
	if base.B2i32(nZ == 0)|base.B2i32(eu == 1) != 0 {
		goto eG
	}
	ey = at
eH:
	n2 = m.G1
	if n2 != 0 {
		goto eI
	}
	if ey&-3 != 0 {
		goto eJ
	}
	ho = 0
eK:
	hp = ho
eL:
	hq = hp
eM:
	n3 = m.G1
	if n3 == 0 {
		goto eN
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	od = m.G1
	if od == 1 {
		h = d
		i = e
		j = et
		k = t
		l = bd
		n = 5
		goto a
	}
	bi = hu
	goto bB
eu:
	nA = m.G2
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = nC - 20
	nD = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(nD)))
	nE = *(*int32)(unsafe.Add(a, uint32(be)))
	nF = *(*int32)(unsafe.Add(a, uint32(be)+8))
	nG = *(*int32)(unsafe.Add(a, uint32(be)+12))
	nH = *(*int32)(unsafe.Add(a, uint32(be)+16))
	nI = *(*int32)(unsafe.Add(a, uint32(be)+4))
	at = nE
	ck = nI
	hh = nF
	hi = nG
	hj = nH
	goto ev
ai:
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = ht
	n6 = m.G2
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = n8 + 4
	n9 = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = at
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = ck
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = hr
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = hs
	oa = m.G2
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = oc + 20
	hu = 0
	goto ah
ew:
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM - 4
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	eu = nP
	goto ex
ey:
	nR = m.G0
	ah = nR - 32
	m.G0 = ah
	hk = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(ah)+28)) = hk
	*(*int32)(unsafe.Add(a, uint32(ah)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 303130
	bf = ah
	cl = hk
	cm = ah + 8
	goto ez
eA:
	m.StepsLeft = b - 1
	nT = Fn10736(m, cl, at, 140, cm)
	a = m.M
	b = m.StepsLeft
	nU = m.G1
	if nU == 1 {
		hr = cl
		hs = cm
		ht = 0
		goto ai
	}
	bg = nT
	goto eB
eC:
	ev = cm
	goto eD
eE:
	if ev != 0 {
		co = bg
		goto l
	}
	ew = *(*int32)(unsafe.Add(a, uint32(bg+8)))
	if ew == 0 {
		co = ew
		goto l
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ew+8)))
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if nX&15 != 1 {
		co = cn
		goto l
	}
	nY = *(*int32)(unsafe.Add(a, uint32(cn+8)))
	if nY != 3612 {
		co = cn
		goto l
	}
	if at == ck {
		goto eO
	}
	hm = 0
eP:
	hq = hm
	goto eM
l:
	*(*int32)(unsafe.Add(a, uint32(bf))) = ck
	hn = co
	goto eF
eO:
	hm = 6
	goto eP
eG:
	ex = 1
	m.StepsLeft = b - 1
	n0 = Fn10737(m, at, 140, ex, bf)
	a = m.M
	b = m.StepsLeft
	n1 = m.G1
	if n1 == ex {
		hr = hn
		hs = ev
		ht = ex
		goto ai
	}
	ey = n0
	goto eH
eI:
	hp = ey
	goto eL
eJ:
	ho = 6
	goto eK
eN:
	m.G0 = bf + 32
	hu = hq
	goto ah
bC:
	if bi != 0 {
		bj = bi
		bk = bd
		goto P
	}
	bn = d
	cy = e
	cz = bi
	cA = t
	cB = bd
	goto v
bD:
	hv = base.B2i32(t != 3)
	if t != 3 {
		bn = d
		cy = e
		cz = hv
		cA = t
		cB = cp
		goto v
	}
	hw = hv
	goto bE
bF:
	if d == 0 {
		goto aj
	}
	if d&3 != 0 {
		goto aj
	}
	bl = d + 4
m:
	oh = *(*int32)(unsafe.Add(a, uint32(bl)))
	hy = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = hy
	cq = hy
	bm = oh
	goto bG
aj:
	switch d {
	case 0:
		bl = 20116356
		goto m
	default:
	case 2:
		goto eQ
	case 6:
		goto eR
	}
	if d&1 != 0 {
		goto eS
	}
	hx = 20117852
eT:
	bl = hx
	goto m
eR:
	bl = 20116352
	goto m
eQ:
	bl = 20116348
	goto m
eS:
	hx = 20116284
	goto eT
bH:
	eA = 0
	oj = m.G1
	if oj == 2 {
		goto eU
	}
	eB = cq
	cr = bm
	cs = 15
	ct = 20
	hz = eA
	hA = eA
eV:
	ou = m.G1
	if ou == 2 {
		goto eW
	}
	eC = eA
eX:
	oB = m.G1
	if oB == 0 {
		goto eY
	}
	cu = eB
	cv = hz
	eE = hA
eZ:
	oG = m.G1
	hC = 0
	if base.B2i32(oG == hC)|base.B2i32(eC == hC) != 0 {
		goto e0
	}
	X = cu
e1:
	oJ = m.G1
	oK = m.G1
	if oK != 0 {
		goto e2
	}
	hE = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	if X&3 != 0 {
		goto B
	}
	cw = *(*int32)(unsafe.Add(a, uint32(X)))
	if cw&31 != 26 {
		goto B
	}
	if cw&127002 == 53274 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cw & -131078
	hG = cw
	hH = hE
e3:
	oM = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	hI = hG
	hJ = hH
	hK = base.B2i32(oM&64 == 0)
e4:
	if hK != 0 {
		goto e5
	}
	hL = 1
e6:
	if hL != 0 {
		goto e7
	}
e8:
	oP = m.G1
	if oP == 0 {
		goto e9
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	oZ = m.G1
	if oZ == 1 {
		h = cq
		i = bm
		j = bj
		k = t
		l = bk
		n = 6
		goto a
	}
	G = hR
	goto bI
eU:
	ok = m.G2
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = om - 24
	on = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(on)))
	oo = *(*int32)(unsafe.Add(a, uint32(au)))
	op = *(*int32)(unsafe.Add(a, uint32(au)+8))
	oq = *(*int32)(unsafe.Add(a, uint32(au)+12))
	or = *(*int32)(unsafe.Add(a, uint32(au)+16))
	os = *(*int32)(unsafe.Add(a, uint32(au)+20))
	ot = *(*int32)(unsafe.Add(a, uint32(au)+4))
	eB = oo
	cr = ot
	cs = op
	ct = oq
	hz = or
	hA = os
	goto eV
al:
	oQ = m.G2
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	*(*int32)(unsafe.Add(a, uint32(oR))) = hQ
	oS = m.G2
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = oU + 4
	oV = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(av))) = hN
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = hO
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = hP
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = cv
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = eE
	oW = m.G2
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = oY + 24
	hR = 0
	goto ak
eW:
	ov = m.G2
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = ox - 4
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	eC = oA
	goto eX
eY:
	oC = m.G0
	eD = oC - 16
	m.G0 = eD
	hB = 12
	oD = *(*int32)(unsafe.Add(a, uint32(eB+28)))
	oE = *(*int32)(unsafe.Add(a, uint32(oD+hB)))
	oF = *(*int32)(unsafe.Add(a, uint32(oE+328)))
	cu = oF
	cv = eD
	eE = eD + hB
	goto eZ
e0:
	hD = 1
	m.StepsLeft = b - 1
	oH = Fn5519(m, cu, cr, cs, hD, ct, eE)
	a = m.M
	b = m.StepsLeft
	oI = m.G1
	if oI == hD {
		hN = cu
		hO = cs
		hP = ct
		hQ = 0
		goto al
	}
	X = oH
	goto e1
e2:
	hI = cs
	hJ = ct
	hK = cr
	goto e4
B:
	cx = int32(uint32(hE-12) >> 2)
	eF = 127
	oL = base.B2i32(uint32(cx) < uint32(eF))
	if uint32(cx) < uint32(eF) {
		goto fa
	}
	hF = eF
fb:
	*(*int32)(unsafe.Add(a, uint32(X+8))) = hF<<19 | 1610612736
	hG = oL
	hH = cx
	goto e3
fa:
	hF = cx
	goto fb
e5:
	hL = oJ
	goto e6
e7:
	oN = m.G1
	if base.B2i32(oN == 0)|base.B2i32(eC == 1) != 0 {
		goto fc
	}
fd:
	goto e8
fc:
	m.StepsLeft = b - 1
	Fn5520(m, X)
	a = m.M
	b = m.StepsLeft
	hM = 1
	oO = m.G1
	if oO == hM {
		hN = X
		hO = hI
		hP = hJ
		hQ = hM
		goto al
	}
	goto fd
e9:
	m.G0 = cv + 16
	hR = X
	goto ak
bJ:
	*(*int64)(unsafe.Add(a, uint32(G+12))) = 12884901891
	if G == 0 {
		x = G
		goto b
	}
	if G&3 != 0 {
		x = G
		goto b
	}
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	hS = o1 & 8
	if hS != 0 {
		x = G
		goto b
	}
	eG = hS
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn10463(m, G)
	a = m.M
	b = m.StepsLeft
	o3 = m.G1
	if o3 == 1 {
		h = eG
		i = bm
		j = bj
		k = G
		l = bk
		n = 7
		goto a
	}
	goto bM
bN:
	hT = bn + 12
	o6 = *(*int32)(unsafe.Add(a, uint32(hT)))
	hU = hT
	hV = o6
	goto bO
bP:
	cD = cC
	goto bQ
bR:
	if cD != 0 {
		ih = cD
		eO = bo
		goto b0
	}
	Y = g & 2
	H = base.B2i32(g == 0)
	goto bS
bT:
	if H != 0 {
		goto am
	}
	if Y != 0 {
		goto am
	}
	pa = *(*int32)(unsafe.Add(a, uint32(g)))
	switch pa&31 - 10 {
	case 0:
		r = u
		K = Y
		L = g
		y = H
		goto c
	default:
	case 5:
		ic = Y
		goto bY
	}
am:
	pb = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if pb&32 != 0 {
		eH = Y
		goto an
	}
	cE = 0
	pc = base.B2i32(base.B2i32(Y == cE) == base.B2i32(g == cE))
	if base.B2i32(Y == cE) == base.B2i32(g == cE) {
		r = u
		K = pc
		L = g
		y = H
		goto c
	}
	cF = *(*int32)(unsafe.Add(a, uint32(g+4)))
	pd = *(*int32)(unsafe.Add(a, _consts[37]))
	if cF == pd {
		eH = cF
		goto an
	}
	hW = *(*int32)(unsafe.Add(a, _consts[42]))
	hX = base.B2i32(hW == cF)
	if hW == cF {
		r = u
		K = hX
		L = g
		y = H
		goto c
	}
	eH = hX
an:
	eI = eH
	goto bU
bV:
	cG = 0
	pf = m.G1
	if pf == 2 {
		goto fe
	}
	aw = g
	cH = -1
	hY = cG
	hZ = cG
	h0 = cG
ff:
	pp = m.G1
	if pp == 2 {
		goto fg
	}
	eJ = cG
fh:
	pw = m.G1
	if pw == 0 {
		goto fi
	}
	bq = hY
	cI = hZ
	cJ = h0
fj:
	py = m.G1
	h2 = 0
	if base.B2i32(py == h2)|base.B2i32(eJ == h2) != 0 {
		goto fk
	}
	br = cI
fl:
	pB = m.G1
	if pB != 0 {
		goto fm
	}
	eK = base.B2i32(br == 0)
fn:
	pC = m.G1
	if pC == 0 {
		goto fo
	}
	h4 = br
fp:
	pF = m.G1
	if base.B2i32(pF == 0)|base.B2i32(eJ == 1) != 0 {
		goto fq
	}
	eN = aw
fr:
	pI = m.G1
	if pI != 0 {
		goto fs
	}
	if eN&-3 != 0 {
		goto ft
	}
	h5 = 0
fu:
	h6 = h5
fv:
	h7 = h6
fw:
	pJ = m.G1
	if pJ == 0 {
		goto fx
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	pT = m.G1
	if pT == 1 {
		h = u
		i = w
		j = eI
		k = g
		l = H
		n = 8
		goto a
	}
	bt = ib
	goto bW
fe:
	pg = m.G2
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	*(*int32)(unsafe.Add(a, uint32(pg))) = pi - 20
	pj = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(pj)))
	pk = *(*int32)(unsafe.Add(a, uint32(bp)))
	pl = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	pm = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	pn = *(*int32)(unsafe.Add(a, uint32(bp)+16))
	po = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	aw = pk
	cH = po
	hY = pl
	hZ = pm
	h0 = pn
	goto ff
ap:
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = ia
	pM = m.G2
	pN = m.G2
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	*(*int32)(unsafe.Add(a, uint32(pM))) = pO + 4
	pP = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = aw
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = h8
	*(*int32)(unsafe.Add(a, uint32(bs)+16)) = h9
	pQ = m.G2
	pR = m.G2
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	*(*int32)(unsafe.Add(a, uint32(pQ))) = pS + 20
	ib = 0
	goto ao
fg:
	pq = m.G2
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = ps - 4
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	eJ = pv
	goto fh
fi:
	px = m.G0
	ai = px - 32
	m.G0 = ai
	h1 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(ai)+28)) = h1
	*(*int32)(unsafe.Add(a, uint32(ai)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 303130
	bq = ai
	cI = h1
	cJ = ai + 8
	goto fj
fk:
	m.StepsLeft = b - 1
	pz = Fn10736(m, cI, aw, 140, cJ)
	a = m.M
	b = m.StepsLeft
	pA = m.G1
	if pA == 1 {
		h8 = cI
		h9 = cJ
		ia = 0
		goto ap
	}
	br = pz
	goto fl
fm:
	eK = cJ
	goto fn
fo:
	if eK != 0 {
		cL = br
		goto n
	}
	eL = *(*int32)(unsafe.Add(a, uint32(br+8)))
	if eL == 0 {
		cL = eL
		goto n
	}
	cK = *(*int32)(unsafe.Add(a, uint32(eL+8)))
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	if pD&15 != 1 {
		cL = cK
		goto n
	}
	pE = *(*int32)(unsafe.Add(a, uint32(cK+8)))
	if pE != 3612 {
		cL = cK
		goto n
	}
	if aw == cH {
		goto fy
	}
	h3 = 0
fz:
	h7 = h3
	goto fw
n:
	*(*int32)(unsafe.Add(a, uint32(bq))) = cH
	h4 = cL
	goto fp
fy:
	h3 = 6
	goto fz
fq:
	eM = 1
	m.StepsLeft = b - 1
	pG = Fn10737(m, aw, 140, eM, bq)
	a = m.M
	b = m.StepsLeft
	pH = m.G1
	if pH == eM {
		h8 = h4
		h9 = eK
		ia = eM
		goto ap
	}
	eN = pG
	goto fr
fs:
	h6 = eN
	goto fv
ft:
	h5 = 6
	goto fu
fx:
	m.G0 = bq + 32
	ib = h7
	goto ao
bX:
	if bt != 0 {
		eP = bt
		aj = H
		goto Q
	}
	r = u
	K = bt
	L = g
	y = H
	goto c
bZ:
	id = *(*int32)(unsafe.Add(a, uint32(g+12)))
	pW = base.B2i32(id != -1)
	if id != -1 {
		r = u
		K = pW
		L = g
		y = H
		goto c
	}
	ie = *(*int32)(unsafe.Add(a, uint32(g+16)))
	ig = base.B2i32(ie != 3)
	if ie != 3 {
		r = u
		K = ig
		L = g
		y = H
		goto c
	}
	eP = ig
	aj = H
	goto Q
b1:
	ii = base.B2i32(g != -1)
	if g != -1 {
		r = u
		K = ii
		L = g
		y = eO
		goto c
	}
	ij = ii
	goto b2
b3:
	if w&1 == 0 {
		goto fA
	}
fB:
	if u == 0 {
		goto aq
	}
	if u&3 != 0 {
		goto aq
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	cM = p1
C:
	if w&1 != 0 {
		goto fC
	}
	m.StepsLeft = b - 1
	p5 = Fn4210(m, w)
	a = m.M
	b = m.StepsLeft
	io = p5
fD:
	if io != 0 {
		goto fE
	}
	ip = 3
fF:
	cN = ip
	cO = cM
	goto b4
fA:
	pZ = base.B2i32(w == 0)
	if w == 0 {
		r = u
		K = pZ
		L = g
		y = aj
		goto c
	}
	ik = w & 2
	if ik != 0 {
		r = u
		K = ik
		L = g
		y = aj
		goto c
	}
	il = *(*int32)(unsafe.Add(a, uint32(w)))
	p0 = base.B2i32(il&31 != 10)
	if il&31 != 10 {
		r = u
		K = p0
		L = g
		y = aj
		goto c
	}
	goto fB
aq:
	switch u {
	case 0:
		in = 20116356
		goto fG
	default:
	case 2:
		goto fH
	case 6:
		goto fI
	}
	if u&1 != 0 {
		goto fJ
	}
	im = 20117852
fK:
	in = im
fG:
	p4 = *(*int32)(unsafe.Add(a, uint32(in)))
	cM = p4
	goto C
fI:
	p3 = *(*int32)(unsafe.Add(a, _consts[44]))
	cM = p3
	goto C
fH:
	p2 = *(*int32)(unsafe.Add(a, _consts[45]))
	cM = p2
	goto C
fJ:
	im = 20116284
	goto fK
fC:
	io = w << 30 >> 31 & 6
	goto fD
fE:
	ip = -1
	goto fF
b5:
	eQ = 0
	p7 = m.G1
	if p7 == 2 {
		goto fL
	}
	cQ = cO
	Z = cN
	iq = eQ
	ir = eQ
fM:
	qg = m.G1
	if qg == 2 {
		goto fN
	}
	cR = eQ
fO:
	qn = m.G1
	if qn == 0 {
		goto fP
	}
	cS = iq
	eS = ir
fQ:
	qp = m.G1
	it = 0
	if base.B2i32(qp == it)|base.B2i32(cR == it) != 0 {
		goto fR
	}
	J = cQ
fS:
	qs = m.G1
	if qs == 0 {
		goto fT
	}
	cT = cS
fU:
	qt = m.G1
	if qt == 0 {
		goto fV
	}
fW:
	qu = m.G1
	if base.B2i32(qu == 0)|base.B2i32(cR == 1) != 0 {
		goto fX
	}
D:
	qw = m.G1
	if qw == 0 {
		goto fY
	}
	eT = Z
fZ:
	qx = m.G1
	if qx == 0 {
		goto f0
	}
f1:
	qz = m.G1
	if base.B2i32(qz == 0)|base.B2i32(cR == 2) != 0 {
		goto f2
	}
o:
	qB = m.G1
	if qB == 0 {
		goto f3
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	qL = m.G1
	if qL == 1 {
		h = cN
		i = w
		j = cO
		k = g
		l = aj
		n = 9
		goto a
	}
	eY = iv
	goto b6
fL:
	p8 = m.G2
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(p8))) = qa - 16
	qb = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(qb)))
	qc = *(*int32)(unsafe.Add(a, uint32(cP)))
	qd = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	qe = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	qf = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	cQ = qc
	Z = qf
	iq = qd
	ir = qe
	goto fM
E:
	qC = m.G2
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	*(*int32)(unsafe.Add(a, uint32(qD))) = eX
	qE = m.G2
	qF = m.G2
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	*(*int32)(unsafe.Add(a, uint32(qE))) = qG + 4
	qH = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = eU
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = eV
	*(*int32)(unsafe.Add(a, uint32(cU)+8)) = eW
	*(*int32)(unsafe.Add(a, uint32(cU)+12)) = eS
	qI = m.G2
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	*(*int32)(unsafe.Add(a, uint32(qI))) = qK + 16
	iv = 0
	goto ar
fN:
	qh = m.G2
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = qj - 4
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	cR = qm
	goto fO
fP:
	qo = m.G0
	eR = qo - 16
	m.G0 = eR
	m.StepsLeft = b - 1
	is = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(eR)+12)) = is
	cS = is
	eS = eR
	goto fQ
fR:
	m.StepsLeft = b - 1
	qq = Fn5521(m, cS, cQ, 15, 20)
	a = m.M
	b = m.StepsLeft
	qr = m.G1
	if qr == 1 {
		eU = cQ
		eV = Z
		eW = cS
		eX = 0
		goto E
	}
	J = qq
	goto fS
fT:
	*(*int32)(unsafe.Add(a, uint32(J+12))) = Z
	cT = base.B2i32(Z == 0)
	goto fU
fV:
	if cT != 0 {
		goto D
	}
	if Z&3 != 0 {
		goto D
	}
	goto fW
fX:
	m.StepsLeft = b - 1
	Fn5526(m, J, Z)
	a = m.M
	b = m.StepsLeft
	iu = 1
	qv = m.G1
	if qv == iu {
		eU = J
		eV = Z
		eW = cT
		eX = iu
		goto E
	}
	goto D
fY:
	*(*int32)(unsafe.Add(a, uint32(J+16))) = 3
	eT = base.B2i32(J == 0)
	goto fZ
f0:
	if eT != 0 {
		goto o
	}
	if J&3 != 0 {
		goto o
	}
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if qy&8 != 0 {
		goto o
	}
	goto f1
f2:
	m.StepsLeft = b - 1
	Fn10463(m, J)
	a = m.M
	b = m.StepsLeft
	qA = m.G1
	if qA == 1 {
		eU = J
		eV = eT
		eW = cT
		eX = 2
		goto E
	}
	goto o
f3:
	m.G0 = eS + 16
	iv = J
	goto ar
b7:
	S = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if S&1 != 0 {
		goto f4
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if eZ&16384 == 0 {
		goto f5
	}
	e1 = 1
	iy = eZ & 16744448
	if iy == 0 {
		bu = e1
		goto g
	}
	iz = S + 12
	qP = *(*int32)(unsafe.Add(a, uint32(iz)))
	if qP == 0 {
		goto f6
	}
	bv = 0
F:
	iF = base.B2i32(bv == 0)
	if bv == 0 {
		o = r
		p = w
		O = iF
		A = S
		q = y
		goto d
	}
	iG = iF
f7:
	bw = iG
	bx = S
	goto b8
f4:
	iw = base.B2i32(S == 1)
	if S == 1 {
		iG = iw
		goto f7
	}
	o = r
	p = w
	O = iw
	A = S
	q = y
	goto d
g:
	bv = bu
	goto F
as:
	bu = 1
	goto g
at:
	e3 = e2<<2 + iC - 4
	iD = e2
f8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(e3)))
	if qQ != 0 {
		goto f9
	}
	iE = iD - 1
	if iE != 0 {
		e3 = e3 - 4
		iD = iE
		goto f8
	}
	goto as
f6:
	if iy == 32768 {
		bu = e1
		goto g
	}
	iB = int32(uint32(eZ)>>15) & 511
	if iB == 0 {
		bu = e1
		goto g
	}
	iC = iz
	e2 = iB
	goto at
ga:
	iA = 1
	if e0 != iA {
		iC = ix
		e2 = e0
		goto at
	}
	bu = iA
	goto g
f5:
	e0 = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if e0 == 0 {
		goto as
	}
	ix = *(*int32)(unsafe.Add(a, uint32(S+16)))
	qO = *(*int32)(unsafe.Add(a, uint32(ix)))
	if qO == 0 {
		goto ga
	}
	bv = 0
	goto F
f9:
	bv = 0
	goto F
b9:
	m.StepsLeft = b - 1
	qS = Fn7299(m, w)
	a = m.M
	b = m.StepsLeft
	qT = m.G1
	if qT == 1 {
		h = r
		i = w
		j = bw
		k = bx
		l = y
		n = 10
		goto a
	}
	by = qS
	goto ca
cb:
	if by != 0 {
		fD = r
		fE = by
		fF = bw
		fG = bx
		fH = y
		goto c8
	}
	if r == 0 {
		goto au
	}
	if r&3 != 0 {
		goto au
	}
	qV = *(*int32)(unsafe.Add(a, uint32(r+4)))
	cV = qV
G:
	cW = cV
	goto cc
au:
	switch r {
	case 0:
		iI = 20116356
		goto gb
	default:
	case 2:
		goto gc
	case 6:
		goto gd
	}
	if r&1 != 0 {
		goto ge
	}
	iH = 20117852
gf:
	iI = iH
gb:
	qY = *(*int32)(unsafe.Add(a, uint32(iI)))
	cV = qY
	goto G
gd:
	qX = *(*int32)(unsafe.Add(a, _consts[44]))
	cV = qX
	goto G
gc:
	qW = *(*int32)(unsafe.Add(a, _consts[45]))
	cV = qW
	goto G
ge:
	iH = 20116284
	goto gf
cd:
	e4 = 0
	q0 = m.G1
	if q0 == 2 {
		goto gg
	}
	cY = cW
	aa = 1
	iJ = e4
	iK = e4
gh:
	q9 = m.G1
	if q9 == 2 {
		goto gi
	}
	cZ = e4
gj:
	rg = m.G1
	if rg == 0 {
		goto gk
	}
	c0 = iJ
	e6 = iK
gl:
	ri = m.G1
	iM = 0
	if base.B2i32(ri == iM)|base.B2i32(cZ == iM) != 0 {
		goto gm
	}
	N = cY
gn:
	rl = m.G1
	if rl == 0 {
		goto gp
	}
	c1 = c0
gq:
	rm = m.G1
	if rm == 0 {
		goto gr
	}
gs:
	rn = m.G1
	if base.B2i32(rn == 0)|base.B2i32(cZ == 1) != 0 {
		goto gt
	}
H:
	rp = m.G1
	if rp == 0 {
		goto gu
	}
	e7 = aa
gv:
	rq = m.G1
	if rq == 0 {
		goto gw
	}
gx:
	rs = m.G1
	if base.B2i32(rs == 0)|base.B2i32(cZ == 2) != 0 {
		goto gy
	}
p:
	ru = m.G1
	if ru == 0 {
		goto gz
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	rE = m.G1
	if rE == 1 {
		h = cW
		i = by
		j = bw
		k = bx
		l = y
		n = 11
		goto a
	}
	fc = iO
	goto ce
gg:
	q1 = m.G2
	q2 = m.G2
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	*(*int32)(unsafe.Add(a, uint32(q1))) = q3 - 16
	q4 = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(q4)))
	q5 = *(*int32)(unsafe.Add(a, uint32(cX)))
	q6 = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	q7 = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	q8 = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	cY = q5
	aa = q8
	iJ = q6
	iK = q7
	goto gh
I:
	rv = m.G2
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	*(*int32)(unsafe.Add(a, uint32(rw))) = fb
	rx = m.G2
	ry = m.G2
	rz = *(*int32)(unsafe.Add(a, uint32(ry)))
	*(*int32)(unsafe.Add(a, uint32(rx))) = rz + 4
	rA = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(rA)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = e8
	*(*int32)(unsafe.Add(a, uint32(c2)+4)) = e9
	*(*int32)(unsafe.Add(a, uint32(c2)+8)) = fa
	*(*int32)(unsafe.Add(a, uint32(c2)+12)) = e6
	rB = m.G2
	rC = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = rD + 16
	iO = 0
	goto av
gi:
	ra = m.G2
	rb = m.G2
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	*(*int32)(unsafe.Add(a, uint32(ra))) = rc - 4
	rd = m.G2
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	cZ = rf
	goto gj
gk:
	rh = m.G0
	e5 = rh - 16
	m.G0 = e5
	m.StepsLeft = b - 1
	iL = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e5)+12)) = iL
	c0 = iL
	e6 = e5
	goto gl
gm:
	m.StepsLeft = b - 1
	rj = Fn5521(m, c0, cY, 15, 20)
	a = m.M
	b = m.StepsLeft
	rk = m.G1
	if rk == 1 {
		e8 = cY
		e9 = aa
		fa = c0
		fb = 0
		goto I
	}
	N = rj
	goto gn
gp:
	*(*int32)(unsafe.Add(a, uint32(N+12))) = aa
	c1 = base.B2i32(aa == 0)
	goto gq
gr:
	if c1 != 0 {
		goto H
	}
	if aa&3 != 0 {
		goto H
	}
	goto gs
gt:
	m.StepsLeft = b - 1
	Fn5526(m, N, aa)
	a = m.M
	b = m.StepsLeft
	iN = 1
	ro = m.G1
	if ro == iN {
		e8 = N
		e9 = aa
		fa = c1
		fb = iN
		goto I
	}
	goto H
gu:
	*(*int32)(unsafe.Add(a, uint32(N+16))) = 3
	e7 = base.B2i32(N == 0)
	goto gv
gw:
	if e7 != 0 {
		goto p
	}
	if N&3 != 0 {
		goto p
	}
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	if rr&8 != 0 {
		goto p
	}
	goto gx
gy:
	m.StepsLeft = b - 1
	Fn10463(m, N)
	a = m.M
	b = m.StepsLeft
	rt = m.G1
	if rt == 1 {
		e8 = N
		e9 = e7
		fa = c1
		fb = 2
		goto I
	}
	goto p
gz:
	m.G0 = e6 + 16
	iO = N
	goto av
cf:
	c3 = O
	goto cg
ch:
	if c3 != 0 {
		aB = o
		P = p
		jM = c3
		ac = A
		goto cR
	}
	c4 = base.B2i32(p < 2)
	goto ci
cj:
	if c4 != 0 {
		iP = c4
		iQ = A
		goto cs
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(o+12)))
	c5 = rJ
	goto ck
cl:
	m.StepsLeft = b - 1
	rL = Fn7373(m, c5, p)
	a = m.M
	b = m.StepsLeft
	rM = m.G1
	if rM == 1 {
		h = o
		i = p
		j = c5
		k = A
		l = q
		n = 12
		goto a
	}
	c6 = rL
	goto cm
cn:
	rO = *(*int32)(unsafe.Add(a, uint32(o+16)))
	c7 = rO
	goto co
cp:
	m.StepsLeft = b - 1
	rQ = Fn7373(m, c7, p)
	a = m.M
	b = m.StepsLeft
	rR = m.G1
	if rR == 1 {
		h = o
		i = p
		j = c7
		k = c6
		l = q
		n = 13
		goto a
	}
	fd = rQ
	goto cq
ct:
	iR = 3
	if 0 <= p {
		U = o
		dq = p
		ay = iR
		az = iR
		goto y
	}
	iS = o + 16
	rU = *(*int32)(unsafe.Add(a, uint32(iS)))
	fe = iS
	bz = rU
	goto cu
cv:
	iT = 0
	rW = m.G1
	if rW == 2 {
		goto gA
	}
	bA = p
	iV = iT
gB:
	r3 = m.G1
	if r3 == 2 {
		goto gC
	}
	ff = iT
gD:
	sa = m.G1
	if sa != 0 {
		goto gE
	}
	c8 = base.B2i32(bA&1 == 0)
gF:
	sb = m.G1
	if sb == 0 {
		goto gG
	}
	fg = bA
	c9 = c8
gH:
	sc = m.G1
	i1 = 0
	if base.B2i32(sc == i1)|base.B2i32(ff == i1) != 0 {
		goto gI
	}
	fh = fg
gJ:
	sf = m.G1
	if sf == 0 {
		goto gK
	}
	da = fh
	i2 = c9
gL:
	sg = m.G1
	if base.B2i32(sg == 0)|base.B2i32(ff == 1) != 0 {
		goto gM
	}
	i4 = da
gN:
	sj = m.G1
	if sj == 0 {
		goto gO
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	st = m.G1
	if st == 1 {
		h = o
		i = p
		j = fe
		k = bz
		l = q
		n = 14
		goto a
	}
	dc = db
	goto cw
gA:
	rX = m.G2
	rY = m.G2
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	*(*int32)(unsafe.Add(a, uint32(rX))) = rZ - 8
	r0 = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(r0)))
	r1 = *(*int32)(unsafe.Add(a, uint32(iU)))
	r2 = *(*int32)(unsafe.Add(a, uint32(iU)+4))
	bA = r1
	iV = r2
	goto gB
aw:
	sk = m.G2
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	*(*int32)(unsafe.Add(a, uint32(sl))) = i7
	sm = m.G2
	sn = m.G2
	so = *(*int32)(unsafe.Add(a, uint32(sn)))
	*(*int32)(unsafe.Add(a, uint32(sm))) = so + 4
	sp = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(sp)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = i5
	*(*int32)(unsafe.Add(a, uint32(i8)+4)) = i6
	sq = m.G2
	sr = m.G2
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	*(*int32)(unsafe.Add(a, uint32(sq))) = ss + 8
	db = 0
	goto q
gC:
	r4 = m.G2
	r5 = m.G2
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	*(*int32)(unsafe.Add(a, uint32(r4))) = r6 - 4
	r7 = m.G2
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	ff = r9
	goto gD
gE:
	c8 = iV
	goto gF
gG:
	if c8 != 0 {
		da = bA
		i2 = c8
		goto gL
	}
	iW = 0
	iX = bA >> 1
	iY = iW - iX
	iZ = base.B2i32(iX == -1073741824)
	if iZ != iW {
		fg = iZ
		c9 = iY
		goto gH
	}
	i0 = 1
	db = iY<<(uint(i0)%32) | i0
	goto q
gI:
	m.StepsLeft = b - 1
	sd = Fn4118(m, c9)
	a = m.M
	b = m.StepsLeft
	se = m.G1
	if se == 1 {
		i5 = fg
		i6 = c9
		i7 = 0
		goto aw
	}
	fh = sd
	goto gJ
gK:
	db = fh
	goto q
gM:
	m.StepsLeft = b - 1
	sh = Fn4169(m, da)
	a = m.M
	b = m.StepsLeft
	i3 = 1
	si = m.G1
	if si == i3 {
		i5 = da
		i6 = i2
		i7 = i3
		goto aw
	}
	i4 = sh
	goto gN
gO:
	db = i4
	goto q
cx:
	m.StepsLeft = b - 1
	sv = Fn7373(m, bz, dc)
	a = m.M
	b = m.StepsLeft
	sw = m.G1
	if sw == 1 {
		h = o
		i = p
		j = dc
		k = bz
		l = q
		n = 15
		goto a
	}
	dd = sv
	goto cy
cz:
	sy = *(*int32)(unsafe.Add(a, uint32(o+12)))
	bB = sy
	goto cA
cB:
	i9 = 0
	sA = m.G1
	if sA == 2 {
		goto gP
	}
	bC = p
	jb = i9
gQ:
	sH = m.G1
	if sH == 2 {
		goto gR
	}
	fi = i9
gS:
	sO = m.G1
	if sO != 0 {
		goto gT
	}
	de = base.B2i32(bC&1 == 0)
gU:
	sP = m.G1
	if sP == 0 {
		goto gV
	}
	fj = bC
	df = de
gW:
	sQ = m.G1
	jh = 0
	if base.B2i32(sQ == jh)|base.B2i32(fi == jh) != 0 {
		goto gX
	}
	fk = fj
gY:
	sT = m.G1
	if sT == 0 {
		goto gZ
	}
	dg = fk
	ji = df
g0:
	sU = m.G1
	if base.B2i32(sU == 0)|base.B2i32(fi == 1) != 0 {
		goto g1
	}
	jk = dg
g2:
	sX = m.G1
	if sX == 0 {
		goto g3
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	s7 = m.G1
	if s7 == 1 {
		h = o
		i = p
		j = bB
		k = dd
		l = q
		n = 16
		goto a
	}
	di = dh
	goto cC
gP:
	sB = m.G2
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	*(*int32)(unsafe.Add(a, uint32(sB))) = sD - 8
	sE = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(sE)))
	sF = *(*int32)(unsafe.Add(a, uint32(ja)))
	sG = *(*int32)(unsafe.Add(a, uint32(ja)+4))
	bC = sF
	jb = sG
	goto gQ
ax:
	sY = m.G2
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	*(*int32)(unsafe.Add(a, uint32(sZ))) = jn
	s0 = m.G2
	s1 = m.G2
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	*(*int32)(unsafe.Add(a, uint32(s0))) = s2 + 4
	s3 = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(s3)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jl
	*(*int32)(unsafe.Add(a, uint32(jo)+4)) = jm
	s4 = m.G2
	s5 = m.G2
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	*(*int32)(unsafe.Add(a, uint32(s4))) = s6 + 8
	dh = 0
	goto r
gR:
	sI = m.G2
	sJ = m.G2
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
	*(*int32)(unsafe.Add(a, uint32(sI))) = sK - 4
	sL = m.G2
	sM = *(*int32)(unsafe.Add(a, uint32(sL)))
	sN = *(*int32)(unsafe.Add(a, uint32(sM)))
	fi = sN
	goto gS
gT:
	de = jb
	goto gU
gV:
	if de != 0 {
		dg = bC
		ji = de
		goto g0
	}
	jc = 0
	jd = bC >> 1
	je = jc - jd
	jf = base.B2i32(jd == -1073741824)
	if jf != jc {
		fj = jf
		df = je
		goto gW
	}
	jg = 1
	dh = je<<(uint(jg)%32) | jg
	goto r
gX:
	m.StepsLeft = b - 1
	sR = Fn4118(m, df)
	a = m.M
	b = m.StepsLeft
	sS = m.G1
	if sS == 1 {
		jl = fj
		jm = df
		jn = 0
		goto ax
	}
	fk = sR
	goto gY
gZ:
	dh = fk
	goto r
g1:
	m.StepsLeft = b - 1
	sV = Fn4169(m, dg)
	a = m.M
	b = m.StepsLeft
	jj = 1
	sW = m.G1
	if sW == jj {
		jl = dg
		jm = ji
		jn = jj
		goto ax
	}
	jk = sV
	goto g2
g3:
	dh = jk
	goto r
cD:
	m.StepsLeft = b - 1
	s9 = Fn7373(m, bB, di)
	a = m.M
	b = m.StepsLeft
	ta = m.G1
	if ta == 1 {
		h = o
		i = di
		j = bB
		k = dd
		l = q
		n = 17
		goto a
	}
	jp = s9
	goto cE
cF:
	dj = jq
	goto cG
cH:
	if dj != 0 {
		ax = o
		dp = dj
		ak = I
		goto x
	}
	jr = I & 3
	if jr != 0 {
		ax = o
		dp = jr
		ak = I
		goto x
	}
	js = *(*int32)(unsafe.Add(a, uint32(I)))
	jt = base.B2i32(js&31 != 4)
	if js&31 != 4 {
		ax = o
		dp = jt
		ak = I
		goto x
	}
	if D == 0 {
		x = I
		goto b
	}
	if D&3 != 0 {
		x = I
		goto b
	}
	ju = *(*int32)(unsafe.Add(a, uint32(D)))
	td = base.B2i32(ju&31 != 4)
	if ju&31 != 4 {
		x = I
		goto b
	}
	fl = td
	fm = jt
	goto cI
cJ:
	dk = 0
	tf = m.G1
	if tf == 2 {
		goto g4
	}
	fP = math.Float64frombits(uint64(0x7ff8000000000000))
	jv = dk
	jw = dk
	jx = dk
g5:
	tn = m.G1
	if tn == 2 {
		goto g6
	}
	fn = dk
g7:
	tu = m.G1
	if tu == 0 {
		goto g8
	}
	dm = jv
	dn = jw
	fp = jx
g9:
	tx = m.G1
	jz = 0
	if base.B2i32(tx == jz)|base.B2i32(fn == jz) != 0 {
		goto ha
	}
	ab = dm
hb:
	tA = m.G1
	if tA == 0 {
		goto hc
	}
	fq = dn
hd:
	tB = m.G1
	if tB == 0 {
		goto he
	}
hf:
	tD = m.G1
	if base.B2i32(tD == 0)|base.B2i32(fn == 1) != 0 {
		goto hg
	}
s:
	tF = m.G1
	if tF == 0 {
		goto hh
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	tP = m.G1
	if tP == 1 {
		h = fl
		i = fm
		j = D
		k = I
		l = q
		n = 18
		goto a
	}
	fr = jE
	goto cK
g4:
	tg = m.G2
	th = m.G2
	ti = *(*int32)(unsafe.Add(a, uint32(th)))
	*(*int32)(unsafe.Add(a, uint32(tg))) = ti - 20
	tj = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(tj)))
	wn = *(*float64)(unsafe.Add(a, uint32(dl)))
	tk = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	tl = *(*int32)(unsafe.Add(a, uint32(dl)+16))
	tm = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	fP = wn
	jv = tm
	jw = tk
	jx = tl
	goto g5
az:
	tG = m.G2
	tH = *(*int32)(unsafe.Add(a, uint32(tG)))
	*(*int32)(unsafe.Add(a, uint32(tH))) = jD
	tI = m.G2
	tJ = m.G2
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)))
	*(*int32)(unsafe.Add(a, uint32(tI))) = tK + 4
	tL = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(tL)))
	*(*float64)(unsafe.Add(a, uint32(do))) = fP
	*(*int32)(unsafe.Add(a, uint32(do)+8)) = jB
	*(*int32)(unsafe.Add(a, uint32(do)+12)) = jC
	*(*int32)(unsafe.Add(a, uint32(do)+16)) = fp
	tM = m.G2
	tN = m.G2
	tO = *(*int32)(unsafe.Add(a, uint32(tN)))
	*(*int32)(unsafe.Add(a, uint32(tM))) = tO + 20
	jE = 0
	goto ay
g6:
	to = m.G2
	tp = m.G2
	tq = *(*int32)(unsafe.Add(a, uint32(tp)))
	*(*int32)(unsafe.Add(a, uint32(to))) = tq - 4
	tr = m.G2
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	fn = tt
	goto g7
g8:
	tv = m.G0
	fo = tv - 16
	m.G0 = fo
	m.StepsLeft = b - 1
	jy = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fo)+12)) = jy
	tw = *(*int32)(unsafe.Add(a, _consts[46]))
	dm = jy
	dn = tw
	fp = fo
	goto g9
ha:
	m.StepsLeft = b - 1
	ty = Fn5521(m, dm, dn, 4, 20)
	a = m.M
	b = m.StepsLeft
	tz = m.G1
	if tz == 1 {
		jB = dm
		jC = dn
		jD = 0
		goto az
	}
	ab = ty
	goto hb
hc:
	*(*float64)(unsafe.Add(a, uint32(ab+12))) = fP
	fq = base.B2i32(ab == 0)
	goto hd
he:
	if fq != 0 {
		goto s
	}
	if ab&3 != 0 {
		goto s
	}
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	if tC&8 != 0 {
		goto s
	}
	goto hf
hg:
	m.StepsLeft = b - 1
	Fn10463(m, ab)
	a = m.M
	b = m.StepsLeft
	jA = 1
	tE = m.G1
	if tE == jA {
		jB = ab
		jC = fq
		jD = jA
		goto az
	}
	goto s
hh:
	m.G0 = fp + 16
	jE = ab
	goto ay
cL:
	tS = base.B2i32(D == 0)
	if D == 0 {
		U = ax
		dq = tS
		ay = D
		az = ak
		goto y
	}
	jF = D & 3
	if jF != 0 {
		U = ax
		dq = jF
		ay = D
		az = ak
		goto y
	}
	fs = *(*int32)(unsafe.Add(a, uint32(D)))
	tT = base.B2i32(fs&31 == 4)
	if fs&31 == 4 {
		goto hi
	}
	jG = D
hj:
	if fs&31 == 4 {
		goto hk
	}
	jH = ak
hl:
	jI = tT
	jJ = jG
	jK = jH
	goto cM
hi:
	jG = 3
	goto hj
hk:
	jH = 1
	goto hl
cN:
	if U == 0 {
		goto aA
	}
	if U&3 != 0 {
		goto aA
	}
	aA = U + 4
t:
	tV = *(*int32)(unsafe.Add(a, uint32(aA)))
	dr = tV
	ft = aA
	goto cO
aA:
	switch U {
	case 0:
		aA = 20116356
		goto t
	default:
	case 2:
		goto hm
	case 6:
		goto hn
	}
	if U&1 != 0 {
		goto ho
	}
	jL = 20117852
hp:
	aA = jL
	goto t
hn:
	aA = 20116352
	goto t
hm:
	aA = 20116348
	goto t
ho:
	jL = 20116284
	goto hp
cP:
	m.StepsLeft = b - 1
	tX = Fn8532(m, dr, az, ay)
	a = m.M
	b = m.StepsLeft
	tY = m.G1
	if tY == 1 {
		h = dr
		i = ft
		j = ay
		k = az
		l = q
		n = 19
		goto a
	}
	fu = tX
	goto cQ
cS:
	bD = jM
	goto cT
cU:
	if bD != 0 {
		aC = aB
		bE = bD
		bF = ac
		goto z
	}
	if P&2 != 0 {
		aC = aB
		bE = bD
		bF = ac
		goto z
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(P)))
	al = t2&31 - 4
	goto cV
cW:
	switch al {
	case 0, 11:
		dt = aB
		goto c1
	default:
		aC = aB
		bE = al
		bF = ac
		goto z
	case 6:
	}
	t4 = *(*int32)(unsafe.Add(a, _consts[47]))
	ds = t4
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn4959(m, ds, 16883994, 0)
	a = m.M
	b = m.StepsLeft
	t6 = m.G1
	if t6 == 1 {
		h = ds
		i = P
		j = al
		k = ac
		l = q
		n = 20
		goto a
	}
	goto cZ
c0:
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	m.StepsLeft = b - 1
	t9 = Fn8543(m, dt)
	a = m.M
	b = m.StepsLeft
	ua = m.G1
	if ua == 1 {
		h = dt
		i = P
		j = al
		k = ac
		l = q
		n = 21
		goto a
	}
	du = t9
	goto c3
c4:
	m.StepsLeft = b - 1
	uc = Fn7316(m, du, P)
	a = m.M
	b = m.StepsLeft
	ud = m.G1
	if ud == 1 {
		h = du
		i = P
		j = al
		k = ac
		l = q
		n = 22
		goto a
	}
	fv = uc
	goto c5
c6:
	jN = 0
	ug = m.G1
	if ug == 2 {
		goto hq
	}
	fw = aC
	fx = P
	fy = 134
	jO = jN
hr:
	up = m.G1
	if up == 2 {
		goto hs
	}
	fz = jN
ht:
	uw = m.G1
	if uw == 0 {
		goto hu
	}
	dw = fw
	dx = fx
	am = jO
hv:
	uy = m.G1
	jP = 0
	if base.B2i32(uy == jP)|base.B2i32(fz == jP) != 0 {
		goto hw
	}
hx:
	uA = m.G1
	if uA == 0 {
		goto hy
	}
	fA = dw
hz:
	uD = m.G1
	if base.B2i32(uD == 0)|base.B2i32(fz == 1) != 0 {
		goto hA
	}
	jR = dx
hB:
	uG = m.G1
	if uG == 0 {
		goto hC
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	uQ = m.G1
	if uQ == 1 {
		h = aC
		i = P
		j = bE
		k = bF
		l = q
		n = 23
		goto a
	}
	fC = jU
	goto c7
hq:
	uh = m.G2
	ui = m.G2
	uj = *(*int32)(unsafe.Add(a, uint32(ui)))
	*(*int32)(unsafe.Add(a, uint32(uh))) = uj - 16
	uk = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(uk)))
	ul = *(*int32)(unsafe.Add(a, uint32(dv)))
	um = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	un = *(*int32)(unsafe.Add(a, uint32(dv)+8))
	uo = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	fw = ul
	fx = um
	fy = un
	jO = uo
	goto hr
aC:
	uH = m.G2
	uI = *(*int32)(unsafe.Add(a, uint32(uH)))
	*(*int32)(unsafe.Add(a, uint32(uI))) = jT
	uJ = m.G2
	uK = m.G2
	uL = *(*int32)(unsafe.Add(a, uint32(uK)))
	*(*int32)(unsafe.Add(a, uint32(uJ))) = uL + 4
	uM = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(uM)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = jS
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = dx
	*(*int32)(unsafe.Add(a, uint32(dy)+8)) = fy
	*(*int32)(unsafe.Add(a, uint32(dy)+12)) = am
	uN = m.G2
	uO = m.G2
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	*(*int32)(unsafe.Add(a, uint32(uN))) = uP + 16
	jU = 0
	goto aB
hs:
	uq = m.G2
	ur = m.G2
	us = *(*int32)(unsafe.Add(a, uint32(ur)))
	*(*int32)(unsafe.Add(a, uint32(uq))) = us - 4
	ut = m.G2
	uu = *(*int32)(unsafe.Add(a, uint32(ut)))
	uv = *(*int32)(unsafe.Add(a, uint32(uu)))
	fz = uv
	goto ht
hu:
	ux = m.G0
	aD = ux - 16
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = fx
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = fw
	dw = aD + 12
	dx = aD + 8
	am = aD
	goto hv
hw:
	jQ = 1
	m.StepsLeft = b - 1
	Fn7301(m, dw, dx, jQ)
	a = m.M
	b = m.StepsLeft
	uz = m.G1
	if uz == jQ {
		jS = dw
		jT = 0
		goto aC
	}
	goto hx
hy:
	uB = *(*int32)(unsafe.Add(a, uint32(am)+8))
	*(*int32)(unsafe.Add(a, uint32(am))) = uB
	uC = *(*int32)(unsafe.Add(a, uint32(am)+12))
	fA = uC
	goto hz
hA:
	fB = 1
	m.StepsLeft = b - 1
	uE = Fn10737(m, fA, fy, fB, am)
	a = m.M
	b = m.StepsLeft
	uF = m.G1
	if uF == fB {
		jS = fA
		jT = fB
		goto aC
	}
	jR = uE
	goto hB
hC:
	m.G0 = am + 16
	jU = jR
	goto aB
c9:
	jV = 0
	uT = m.G1
	if uT == 2 {
		goto hD
	}
	jW = jV
hE:
	u0 = m.G1
	if u0 == 2 {
		goto hF
	}
	jX = jV
hG:
	u7 = m.G1
	if u7 == 0 {
		goto hH
	}
	fI = jW
hI:
	u9 = m.G1
	jY = 0
	if base.B2i32(u9 == jY)|base.B2i32(jX == jY) != 0 {
		goto hJ
	}
hK:
	vb = m.G1
	if vb == 0 {
		goto hL
	}
hM:
	vm = m.G1
	if vm == 1 {
		h = fD
		i = fE
		j = fF
		k = fG
		l = fH
		n = 24
		goto a
	}
	goto da
hD:
	uU = m.G2
	uV = m.G2
	uW = *(*int32)(unsafe.Add(a, uint32(uV)))
	*(*int32)(unsafe.Add(a, uint32(uU))) = uW - 4
	uX = m.G2
	uY = *(*int32)(unsafe.Add(a, uint32(uX)))
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)))
	jW = uZ
	goto hE
hN:
	vc = m.G2
	vd = *(*int32)(unsafe.Add(a, uint32(vc)))
	*(*int32)(unsafe.Add(a, uint32(vd))) = jZ
	ve = m.G2
	vf = m.G2
	vg = *(*int32)(unsafe.Add(a, uint32(vf)))
	j0 = 4
	*(*int32)(unsafe.Add(a, uint32(ve))) = vg + j0
	vh = m.G2
	vi = *(*int32)(unsafe.Add(a, uint32(vh)))
	*(*int32)(unsafe.Add(a, uint32(vi))) = fI
	vj = m.G2
	vk = m.G2
	vl = *(*int32)(unsafe.Add(a, uint32(vk)))
	*(*int32)(unsafe.Add(a, uint32(vj))) = vl + j0
	goto hM
hF:
	u1 = m.G2
	u2 = m.G2
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	*(*int32)(unsafe.Add(a, uint32(u1))) = u3 - 4
	u4 = m.G2
	u5 = *(*int32)(unsafe.Add(a, uint32(u4)))
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	jX = u6
	goto hG
hH:
	u8 = *(*int32)(unsafe.Add(a, _consts[48]))
	fI = u8
	goto hI
hJ:
	jZ = 0
	m.StepsLeft = b - 1
	Fn4959(m, fI, 16952362, jZ)
	a = m.M
	b = m.StepsLeft
	va = m.G1
	if va == 1 {
		goto hN
	}
	goto hK
hL:
	base.Wasm_trap_unreachable()
	for {
	}
db:
	base.Wasm_trap_unreachable()
	for {
	}
dc:
	if T == 0 {
		goto aD
	}
	if T&3 != 0 {
		goto aD
	}
	bH = T + 4
u:
	vp = *(*int32)(unsafe.Add(a, uint32(bH)))
	j2 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = j2
	dz = j2
	dA = vp
	goto dd
aD:
	switch T {
	case 0:
		bH = 20116356
		goto u
	default:
	case 2:
		goto hO
	case 6:
		goto hP
	}
	if T&1 != 0 {
		goto hQ
	}
	j1 = 20117852
hR:
	bH = j1
	goto u
hP:
	bH = 20116352
	goto u
hO:
	bH = 20116348
	goto u
hQ:
	j1 = 20116284
	goto hR
de:
	fJ = 0
	vr = m.G1
	if vr == 2 {
		goto hS
	}
	fK = dz
	dB = dA
	dC = 15
	dD = 20
	j3 = fJ
	j4 = fJ
hT:
	vC = m.G1
	if vC == 2 {
		goto hU
	}
	fL = fJ
hV:
	vJ = m.G1
	if vJ == 0 {
		goto hW
	}
	dE = fK
	dF = j3
	fN = j4
hX:
	vO = m.G1
	j6 = 0
	if base.B2i32(vO == j6)|base.B2i32(fL == j6) != 0 {
		goto hY
	}
	ad = dE
hZ:
	vR = m.G1
	vS = m.G1
	if vS != 0 {
		goto h0
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	if ad&3 != 0 {
		goto J
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if dG&31 != 26 {
		goto J
	}
	if dG&127002 == 53274 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dG & -131078
	ka = dG
	kb = j8
h1:
	vU = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	kc = ka
	kd = kb
	ke = base.B2i32(vU&64 == 0)
h2:
	if ke != 0 {
		goto h3
	}
	kf = 1
h4:
	if kf != 0 {
		goto h5
	}
h6:
	vX = m.G1
	if vX == 0 {
		goto h7
	}
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	v7 = m.G1
	if v7 == 1 {
		h = dz
		i = dA
		j = aE
		k = aF
		l = aG
		n = 25
		goto a
	}
	Q = kl
	goto df
hS:
	vs = m.G2
	vt = m.G2
	vu = *(*int32)(unsafe.Add(a, uint32(vt)))
	*(*int32)(unsafe.Add(a, uint32(vs))) = vu - 24
	vv = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(vv)))
	vw = *(*int32)(unsafe.Add(a, uint32(aH)))
	vx = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	vy = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	vz = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	vA = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	vB = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	fK = vw
	dB = vB
	dC = vx
	dD = vy
	j3 = vz
	j4 = vA
	goto hT
aF:
	vY = m.G2
	vZ = *(*int32)(unsafe.Add(a, uint32(vY)))
	*(*int32)(unsafe.Add(a, uint32(vZ))) = kk
	v0 = m.G2
	v1 = m.G2
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)))
	*(*int32)(unsafe.Add(a, uint32(v0))) = v2 + 4
	v3 = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(v3)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = kh
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = dB
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = ki
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = kj
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = dF
	*(*int32)(unsafe.Add(a, uint32(aI)+20)) = fN
	v4 = m.G2
	v5 = m.G2
	v6 = *(*int32)(unsafe.Add(a, uint32(v5)))
	*(*int32)(unsafe.Add(a, uint32(v4))) = v6 + 24
	kl = 0
	goto aE
hU:
	vD = m.G2
	vE = m.G2
	vF = *(*int32)(unsafe.Add(a, uint32(vE)))
	*(*int32)(unsafe.Add(a, uint32(vD))) = vF - 4
	vG = m.G2
	vH = *(*int32)(unsafe.Add(a, uint32(vG)))
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	fL = vI
	goto hV
hW:
	vK = m.G0
	fM = vK - 16
	m.G0 = fM
	j5 = 12
	vL = *(*int32)(unsafe.Add(a, uint32(fK+28)))
	vM = *(*int32)(unsafe.Add(a, uint32(vL+j5)))
	vN = *(*int32)(unsafe.Add(a, uint32(vM+328)))
	dE = vN
	dF = fM
	fN = fM + j5
	goto hX
hY:
	j7 = 1
	m.StepsLeft = b - 1
	vP = Fn5519(m, dE, dB, dC, j7, dD, fN)
	a = m.M
	b = m.StepsLeft
	vQ = m.G1
	if vQ == j7 {
		kh = dE
		ki = dC
		kj = dD
		kk = 0
		goto aF
	}
	ad = vP
	goto hZ
h0:
	kc = dC
	kd = dD
	ke = dB
	goto h2
J:
	dH = int32(uint32(j8-12) >> 2)
	fO = 127
	vT = base.B2i32(uint32(dH) < uint32(fO))
	if uint32(dH) < uint32(fO) {
		goto h8
	}
	j9 = fO
h9:
	*(*int32)(unsafe.Add(a, uint32(ad+8))) = j9<<19 | 1610612736
	ka = vT
	kb = dH
	goto h1
h8:
	j9 = dH
	goto h9
h3:
	kf = vR
	goto h4
h5:
	vV = m.G1
	if base.B2i32(vV == 0)|base.B2i32(fL == 1) != 0 {
		goto ia
	}
ib:
	goto h6
ia:
	m.StepsLeft = b - 1
	Fn5520(m, ad)
	a = m.M
	b = m.StepsLeft
	kg = 1
	vW = m.G1
	if vW == kg {
		kh = ad
		ki = kc
		kj = kd
		kk = kg
		goto aF
	}
	goto ib
h7:
	m.G0 = dF + 16
	kl = ad
	goto aE
dg:
	*(*int64)(unsafe.Add(a, uint32(Q+12))) = 12884901891
	if Q == 0 {
		x = Q
		goto b
	}
	if Q&3 != 0 {
		x = Q
		goto b
	}
	v9 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if v9&8 != 0 {
		x = Q
		goto b
	}
	goto dh
di:
	m.StepsLeft = b - 1
	Fn10463(m, Q)
	a = m.M
	b = m.StepsLeft
	wb = m.G1
	if wb == 1 {
		h = dz
		i = dA
		j = aE
		k = Q
		l = aG
		n = 26
		goto a
	}
	goto dj
dk:
	m.G0 = aL + 16
	m.StepsLeft = b
	return x
}
func Fn9944(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, k9, la, lb, lc, ld, l, le, lf, lg, lh, li, lj, lk, ll, lm int32
	var ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, a2 int32
	var gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW int32
	var gX, gY, gZ, g0, g1, g2, g3, lC, lD, lE, lF, lG, lH, lI, g4, lJ int32
	var lK, g5, g6, g7, lL, eL, eM, eN, eO, g8, lM, g9, lN, ha, hb, hc int32
	var hd, he, hf, hg, hh, hi, ac, g, hj, cA, hk, hl, c, hm, n, d int32
	var ak, hn, bl, al, am, ho, e, h, o, p, an, ao, j, q, k, lO int32
	var cB, lP, eP, a8, lQ, bv, lR, hp, lS, lT, hq, cC, eQ, a9, ba, bm int32
	var ap, f, lU, cD, cE, lV, hr, cF, lW, hs, bK, lX, lY, lZ, l2, l3 int32
	var cG, l4, l5, l6, l7, cH, ht, hu, hv, l8, l9, ma, mb, mc, md, me int32
	var hw, mf, mg, eR, hx, hy, hz, hA, hB, mh, cI, mi, hC, cJ, hD, cK int32
	var mj, hE, mk, hF, hG, hH, hI, hJ, ml, eS, eT, mm, hK, eU, mn, mo int32
	var mp, mq, mr, ms, mt, mu, cL, mv, mw, mx, my, mz, hL, hM, bb, mA int32
	var hN, mB, mC, eV, mD, hO, mE, hP, cM, mF, cN, bw, mG, hQ, mH, hR int32
	var mI, mJ, cO, mK, mL, mM, cP, mN, eW, mO, hS, cQ, hT, hU, cR, mP int32
	var hV, mQ, aK, bL, eX, mR, mS, mT, mU, hW, hX, hY, cS, bM, mV, hZ int32
	var mW, mX, bN, h0, cT, cU, mY, eY, mZ, m0, m1, m2, m3, cV, m4, m5 int32
	var m6, m7, bO, aL, h1, h2, m8, m9, na, nb, nc, nd, ne, bP, nf, ng int32
	var nh, bQ, bR, ni, bS, nj, nk, eZ, nl, h3, nm, nn, cW, no, h4, np int32
	var nq, e0, e1, nr, ns, nt, e2, e3, nu, nv, nw, h5, e4, nx, cX, cY int32
	var cZ, ny, nz, nA, nB, nC, nD, c0, nE, nF, nG, bT, nH, c1, nI, h6 int32
	var h7, nJ, nK, h8, h9, ia, ib, e5, bU, nL, c2, nM, e6, ic, id, ie int32
	var bV, ig, aM, ih, ii, ij, nN, ik, il, im, in, io, nO, e7, c3, bW int32
	var c4, nP, nQ, nR, ip, nS, c5, iq, ir, is, nT, nU, it, iu, e8, bX int32
	var bx, bY, bZ, by, nV, nW, iv, nX, c6, c7, nY, b0, iw, ix, iy, iz int32
	var iA, iB, b1, b2, bn, b3, c8, iC, c9, b4, b5, b6, t, da, db, nZ int32
	var e9, iD, n0, n1, n2, iE, bo, iF, bp, dc, dd, iG, iH, iI, n3, n4 int32
	var iJ, fa, b7, iK, n5, iL, iM, iN, u, ad, iO, aa, X, a3, iP, bq int32
	var bc, iQ, bd, fb, be, n6, iR, iS, fc, i, Y, n7, n8, iT, iU, n9 int32
	var iV, oa, iW, ob, iX, oc, iY, iZ, od, de, fd, oe, of, og, b8, df int32
	var oh, i0, i1, i2, aN, W, i3, i4, dg, bz, oi, i5, fe, b9, oj, ok int32
	var dh, ol, ff, fg, i6, i7, fh, bA, om, fi, on, oo, op, oq, or, i8 int32
	var os, ot, i9, ja, ou, ov, ow, ox, oy, oz, oA, jb, oB, oC, jc, oD int32
	var di, dj, oE, oF, jd, dk, oG, je, oH, oI, jf, fj, oJ, oK, oL, oM int32
	var oN, oO, oP, jg, oQ, oR, oS, jh, oT, bf, oU, oV, ji, oW, jj, bB int32
	var dl, oX, dm, oY, oZ, dn, ca, cb, o0, o1, o2, do, o3, jk, o4, jl int32
	var jm, bC, dp, dq, dr, jn, o5, jo, fk, ds, dt, du, o6, jp, jq, jr int32
	var js, dv, fl, bg, bh, o7, o8, o9, ab, pa, cc, jt, pb, ju, pc, jv int32
	var jw, pd, dw, fm, fn, pe, pf, pg, bD, aq, fo, cd, dx, bE, ph, pi int32
	var dy, pj, fp, fq, jx, jy, fr, bF, pk, fs, pl, pm, pn, po, pp, jz int32
	var pq, pr, jA, jB, ps, pt, pu, pv, pw, px, py, jC, pz, pA, jD, pB int32
	var dz, dA, pC, pD, jE, dB, pE, jF, pF, pG, jG, ft, pH, pI, pJ, pK int32
	var pL, pM, pN, jH, pO, pP, pQ, jI, pR, a4, pS, pT, jJ, pU, jK, bG int32
	var dC, pV, dD, pW, pX, dE, ce, cf, pY, pZ, p0, dF, p1, jL, p2, jM int32
	var jN, bH, dG, dH, dI, jO, p3, jP, dJ, dK, dL, dM, dN, p4, fu, jQ int32
	var cg, fv, ch, ci, cj, ck, p5, jR, fw, p6, dO, dP, dQ, dR, dS, dT int32
	var p7, jS, dU, fx, fy, dV, dW, dX, p8, jT, p9, jU, dY, cl, dZ, cm int32
	var d0, d1, d2, d3, d4, d5, d6, d7, qa, qb, d8, qc, cn, qd, qe, qf int32
	var qg, qh, co, qi, qj, qk, ql, qm, d9, jV, jW, ea, jX, qn, qo, qp int32
	var qq, qr, qs, qt, cp, qu, qv, fz, jY, jZ, qw, qx, j0, j1, qy, eb int32
	var ec, ed, qz, j2, qA, qB, br, qC, qD, j3, qE, bs, qF, j4, j5, j6 int32
	var j7, qG, fA, j8, ee, qH, qI, qJ, qK, qL, ef, eg, eh, ei, qM, qN int32
	var qO, qP, qQ, qR, cq, qS, qT, qU, j9, qV, ej, qW, ek, qX, qY, qZ int32
	var fB, ka, kb, kc, kd, ke, kf, kg, kh, fC, ki, kj, kk, kl, q0, q1 int32
	var el, em, fD, en, eo, ep, eq, er, es, fE, et, eu, ev, ew, q2, q3 int32
	var km, ae, a5, bI, aO, ar, as, at, au, av, aw, Z, ax, bt, ay, af int32
	var az, aA, ag, aB, aC, aD, aE, aF, aG, aH, q4, q5, ex, q6, q7, q8 int32
	var kn, q9, fF, fG, ko, ra, rb, cr, fH, ey, rc, kp, rd, kq, re, rf int32
	var rg, rh, ri, kr, rj, rk, ez, ks, rl, rm, rn, ro, rp, rq, rr, fI int32
	var rs, rt, ru, eA, rv, kt, rw, rx, eB, ry, ku, rz, rA, kv, kw, rB int32
	var rC, rD, rE, rF, rG, kx, rH, rI, rJ, ky, rK, kz, eC, rL, fJ, fK int32
	var kA, kB, kC, kD, fL, fM, fN, rM, rN, rO, rP, rQ, rR, rS, rT, fO int32
	var rU, rV, rW, rX, rY, rZ, r0, r1, kE, r2, r3, r4, r5, r6, r7, r8 int32
	var kF, r9, sa, sb, sc, sd, se, sf, aP, aQ, bu, bi, a6, bj, v, bk int32
	var aR, aI, aS, a7, aT, aU, aV, ah, aW, aX, ai, aj, aY, aZ, a0, aJ int32
	var a1, sg, eD, sh, si, kG, fP, fQ, sj, sk, kH, kI, sl, kJ, sm, cs int32
	var ct, cu, eE, sn, fR, kK, eF, fS, eG, fT, so, sp, fU, fV, fW, fX int32
	var sq, cv, sr, ss, st, su, sv, cw, sw, sx, sy, sz, sA, fY, kL, fZ int32
	var kM, f0, sB, sC, sD, sE, sF, sG, sH, kN, sI, sJ, f1, kO, kP, f2 int32
	var cx, kQ, sK, f3, f4, f5, sL, f6, kR, eH, kS, sM, kT, f7, kU, sN int32
	var kV, kW, cy, f8, f9, ga, sO, kX, sP, sQ, sR, sS, kY, kZ, sT, sU int32
	var sV, k0, sW, sX, sY, sZ, s0, s1, s2, s3, cz, s4, s5, s6, s7, gb int32
	var k1, gc, gd, ge, gf, s8, s9, eI, gg, gh, gi, gj, gk, eJ, gl, gm int32
	var gn, gp, gq, eK, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC int32
	var ta, tb, tc, td, te, tf, tg, th, bJ, ti, tj, tk, tl, tm, tn, to int32
	var gD, tp, k2, tq, tr, k3, ts, tt, k4, gE, tu, k5, tv, tw, k6, k7 int32
	var tx, ty, tz, tA, tB, k8, tC, tD, tE, tF, tG, tH, tI, gF, gG, tJ int32
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, tK, tL, tM, tN, tO, tP, r int32
	var tQ, tR, tS int32
	_, _ = mW, sP
	s = 0
	k9 = m.G1
	if k9 == 2 {
		goto R
	}
	a2 = l0
	gH = l1
	gI = s
	gJ = s
	gK = s
	gL = s
	gM = s
	gN = s
	gO = s
	gP = s
	gQ = s
	gR = s
	gS = s
	gT = s
	gU = s
	gV = s
	gW = s
	gX = s
	gY = s
	gZ = s
	g0 = s
	g1 = s
	g2 = s
	g3 = s
S:
	lC = m.G1
	if lC == 2 {
		goto T
	}
	g4 = s
U:
	lJ = m.G1
	if lJ == 0 {
		goto V
	}
	eL = gI
	eM = gJ
	eN = gM
	eO = gR
	g8 = gX
W:
	lM = m.G1
	if lM == 0 {
		goto X
	}
	ha = eL
	hb = gO
	hc = eO
	hd = gV
	he = gW
	hf = gY
	hg = g1
	hh = g2
	hi = g3
Y:
	ac = a2
	g = gH
	hj = ha
	cA = eM
	hk = gK
	hl = gL
	c = eN
	hm = gN
	n = g4
	d = hb
	ak = gP
	hn = gQ
	bl = hc
	al = gS
	am = gT
	ho = gU
	e = hd
	h = he
	o = g8
	p = hf
	an = gZ
	ao = g0
	j = hg
	q = hh
	k = hi
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lO = m.G1
	if lO == 0 {
		goto aa
	}
	cC = hj
	eQ = cA
	a9 = hk
	ba = hl
	bm = hm
	ap = hn
	f = ho
ab:
	lU = m.G1
	if lU == 0 {
		goto ac
	}
	cD = cC
	cE = eQ
ad:
	lV = m.G1
	if lV == 0 {
		goto ae
	}
	cF = cE
af:
	lW = m.G1
	hs = 0
	if base.B2i32(lW == hs)|base.B2i32(n == hs) != 0 {
		goto ag
	}
ah:
	mz = m.G1
	if mz == 0 {
		goto ai
	}
	hP = cF
aj:
	cM = hP
j:
	mF = m.G1
	if mF == 0 {
		goto ak
	}
	cN = cD
	bw = cM
al:
	mG = m.G1
	if cN != 0 {
		goto am
	}
	hQ = 1
an:
	if hQ != 0 {
		goto ao
	}
ap:
	mJ = m.G1
	if mJ != 0 {
		goto aq
	}
	cO = base.B2i32(bw == 0)
ar:
	mK = m.G1
	if mK == 0 {
		goto as
	}
	cP = cO
at:
	mN = m.G1
	if mN == 0 {
		goto au
	}
	hS = cP
	cQ = bw
av:
	hT = hS
	hU = bm
	cR = bl
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mP = m.G1
	if mP == 0 {
		goto ax
	}
	cT = hT
	cU = hU
ay:
	mY = m.G1
	if base.B2i32(mY == 0)|base.B2i32(n == 2) != 0 {
		goto az
	}
	c1 = cT
aA:
	nI = m.G1
	if nI == 0 {
		goto aB
	}
	h6 = c1
	h7 = cU
aC:
	nJ = m.G1
	if nJ == 0 {
		goto aD
	}
	h9 = h6
aE:
	ia = h9
	ib = cQ
	e5 = h7
	bU = cR
aF:
	nL = m.G1
	if nL == 0 {
		goto aG
	}
	id = ia
	ie = ib
	bV = a9
	ig = e5
aH:
	aM = id
	ih = ie
	ii = ba
	ij = ig
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nN = m.G1
	if nN == 0 {
		goto aJ
	}
	c3 = ih
	bW = ii
	c4 = ij
aK:
	nP = m.G1
	if base.B2i32(nP == 0)|base.B2i32(n == 3) != 0 {
		goto aL
	}
	ip = c3
aM:
	nS = m.G1
	if nS == 0 {
		goto aN
	}
	ir = aM
	is = ip
aO:
	nT = m.G1
	if nT == 0 {
		goto aP
	}
	iu = ir
aQ:
	e8 = iu
	bX = is
	bx = bV
	bY = bW
	bZ = c4
	by = bU
n:
	nV = m.G1
	if nV == 0 {
		goto aR
	}
	ix = e8
	iy = bX
	iz = bY
	iA = bZ
	iB = am
aS:
	b1 = ac
	b2 = ix
	bn = iy
	b3 = bx
	c8 = iz
	iC = iA
	c9 = ak
	b4 = ap
	b5 = by
	b6 = al
	t = iB
	da = an
	db = ao
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nZ = m.G1
	if nZ == 0 {
		goto aU
	}
	iL = b2
	iM = bn
	iN = c8
	u = iC
	ad = c9
	iO = b5
	aa = da
	X = db
aV:
	a3 = b1
	iP = iL
	bq = iM
	bc = b3
	iQ = iN
	bd = b4
	fb = iO
	be = b6
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n6 = m.G1
	if n6 == 0 {
		goto aX
	}
	fc = iP
	i = iQ
	Y = fb
aY:
	n7 = m.G1
	if n7 == 0 {
		goto aZ
	}
	de = a3
	fd = fc
a0:
	oe = m.G1
	if base.B2i32(oe == 0)|base.B2i32(n == 4) != 0 {
		goto a1
	}
a2:
	og = m.G1
	if og == 0 {
		goto a3
	}
	b8 = de
	df = fd
k:
	oh = m.G1
	if oh == 0 {
		goto a4
	}
	i1 = df
	i2 = bq
a5:
	aN = b8
	W = i1
	i3 = i2
	i4 = bc
	dg = bd
	bz = be
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oi = m.G1
	if oi == 0 {
		goto a7
	}
	fe = i3
	b9 = i4
a8:
	oj = m.G1
	if oj == 0 {
		goto a9
	}
	dh = fe
ba:
	ol = m.G1
	if ol == 0 {
		goto bb
	}
	fh = dh
	bA = dg
bc:
	om = m.G1
	if base.B2i32(om == 0)|base.B2i32(n == 5) != 0 {
		goto bd
	}
	bf = b9
be:
	oU = m.G1
	if oU == 0 {
		goto bf
	}
	bB = fh
	dl = bz
bg:
	oX = m.G1
	if oX == 0 {
		goto bh
	}
	dn = bf
	ca = bA
	cb = dl
bi:
	o0 = m.G1
	if base.B2i32(o0 == 0)|base.B2i32(n == 6) != 0 {
		goto bj
	}
	do = dn
bk:
	o3 = m.G1
	if o3 == 0 {
		goto bl
	}
	jl = bB
	jm = do
bm:
	bC = jl
	dp = jm
	dq = ca
	dr = cb
l:
	if bC != 0 {
		goto bn
	}
	jn = W + 16
bo:
	o5 = m.G1
	if o5 != 0 {
		goto bp
	}
	jo = jn
bq:
	fk = bC
	ds = dq
	dt = dr
	du = jo
o:
	o6 = m.G1
	if o6 == 0 {
		goto br
	}
	jr = fk
	js = du
bs:
	dv = jr
	fl = js
	bg = ds
	bh = dt
bt:
	o7 = m.G1
	if base.B2i32(o7 == 0)|base.B2i32(n == 7) != 0 {
		goto bu
	}
	ab = dv
bv:
	pa = m.G1
	if pa == 0 {
		goto bw
	}
	dw = aN
	fm = W
	fn = fl
bx:
	pe = m.G1
	if base.B2i32(pe == 0)|base.B2i32(n == 8) != 0 {
		goto by
	}
bz:
	pg = m.G1
	if pg == 0 {
		goto bA
	}
	bD = dw
	aq = fm
	fo = ab
	cd = fn
	dx = bg
	bE = bh
p:
	ph = m.G1
	if ph == 0 {
		goto bB
	}
	dy = fo
bC:
	pj = m.G1
	if pj == 0 {
		goto bD
	}
	fr = dy
	bF = dx
bE:
	pk = m.G1
	if base.B2i32(pk == 0)|base.B2i32(n == 9) != 0 {
		goto bF
	}
	a4 = cd
bG:
	pS = m.G1
	if pS == 0 {
		goto bH
	}
	bG = fr
	dC = bE
bI:
	pV = m.G1
	if pV == 0 {
		goto bJ
	}
	dE = a4
	ce = bF
	cf = dC
bK:
	pY = m.G1
	if base.B2i32(pY == 0)|base.B2i32(n == 10) != 0 {
		goto bL
	}
	dF = dE
bM:
	p1 = m.G1
	if p1 == 0 {
		goto bN
	}
	jM = bG
	jN = dF
bO:
	bH = jM
	dG = jN
	dH = ce
	dI = cf
m:
	if bH != 0 {
		goto bP
	}
	jO = aq + 16
bQ:
	p3 = m.G1
	if p3 != 0 {
		goto bR
	}
	jP = jO
bS:
	dJ = bH
	dK = dG
	dL = dH
	dM = dI
	dN = jP
q:
	p4 = m.G1
	if p4 == 0 {
		goto bT
	}
	jQ = dN
bU:
	cg = bD
	fv = jQ
	ch = dJ
	ci = dK
	cj = dL
	ck = dM
r:
	p5 = m.G1
	if p5 == 0 {
		goto bV
	}
	fw = fv
bW:
	p6 = m.G1
	if p6 == 0 {
		ae = cg
		a5 = g
		bI = fw
		aO = ch
		ar = ci
		as = i
		at = c
		au = u
		av = n
		aw = d
		Z = ad
		ax = cj
		bt = Y
		ay = ck
		af = t
		az = f
		aA = e
		ag = h
		aB = o
		aC = p
		aD = aa
		aE = X
		aF = j
		aG = q
		aH = k
		goto b
	}
	dO = cg
	dP = fw
	dQ = ch
	dR = ci
	dS = cj
	dT = ck
s:
	p7 = m.G1
	if g != 0 {
		goto bX
	}
	jS = 1
bY:
	if jS == 0 {
		ae = dO
		a5 = g
		bI = dP
		aO = dQ
		ar = dR
		as = i
		at = c
		au = u
		av = n
		aw = d
		Z = ad
		ax = dS
		bt = Y
		ay = dT
		af = t
		az = f
		aA = e
		ag = h
		aB = o
		aC = p
		aD = aa
		aE = X
		aF = j
		aG = q
		aH = k
		goto b
	}
	dU = dO
	fx = dP
	fy = dQ
	dV = dR
	dW = dS
	dX = dT
t:
	p8 = m.G1
	if p8 == 0 {
		goto bZ
	}
	jU = dU
	dY = fx
	cl = fy
	dZ = dV
	cm = i
	d0 = u
	d1 = ad
	d2 = dW
	d3 = Y
	d4 = dX
	d5 = t
	d6 = aa
	d7 = X
b0:
	qa = m.G1
	if qa == 0 {
		goto b1
	}
	d8 = jU
b2:
	qc = m.G1
	if base.B2i32(qc == 0)|base.B2i32(n == 11) != 0 {
		goto b3
	}
	ej = d8
b4:
	qW = m.G1
	if qW != 0 {
		goto b5
	}
	ek = c + 4
b6:
	qX = m.G1
	if base.B2i32(qX == 0)|base.B2i32(n == 12) != 0 {
		goto b7
	}
b8:
	qZ = m.G1
	if qZ == 0 {
		goto b9
	}
	fB = ej
	ka = ek
	kb = dY
	kc = cl
	kd = dZ
	ke = cm
	kf = d0
	kg = d1
	kh = d2
	fC = d3
	ki = d4
	kj = d5
	kk = d6
	kl = d7
ca:
	q0 = m.G1
	if q0 == 0 {
		goto cb
	}
	el = fB
	em = ka
	fD = kb
	en = kc
	eo = kd
	ep = ke
	eq = kf
	er = kg
	es = kh
	fE = fC
	et = ki
	eu = kj
	ev = kk
	ew = kl
u:
	q2 = m.G1
	if q2 == 0 {
		goto cc
	}
	ae = el
	a5 = em
	bI = fD
	aO = en
	ar = eo
	as = ep
	at = c
	au = eq
	av = n
	aw = d
	Z = er
	ax = es
	bt = fE
	ay = et
	af = eu
	az = f
	aA = e
	ag = h
	aB = o
	aC = p
	aD = ev
	aE = ew
	aF = j
	aG = q
	aH = k
b:
	q4 = m.G1
	if q4 == 0 {
		goto cd
	}
	ex = bI
ce:
	q6 = m.G1
	if base.B2i32(q6 == 0)|base.B2i32(av == 13) != 0 {
		goto cf
	}
	kn = ex
cg:
	q9 = m.G1
	if q9 == 0 {
		goto ch
	}
	cr = a5
	fH = kn
	ey = bt
ci:
	rc = m.G1
	if cr != 0 {
		goto cj
	}
	kp = 1
ck:
	if kp != 0 {
		goto cl
	}
	eC = Z
cm:
	rL = m.G1
	if rL == 0 {
		goto cn
	}
	fL = ae
	fM = fH
	fN = aO
co:
	rM = m.G1
	if base.B2i32(rM == 0)|base.B2i32(av == 15) != 0 {
		goto cp
	}
cq:
	sf = m.G1
	if sf == 0 {
		goto cr
	}
	aP = fL
	aQ = cr
	bu = fM
	bi = fN
	a6 = ar
	bj = as
	v = at
	bk = au
	aR = av
	aI = aw
	aS = eC
	a7 = ax
	aT = ey
	aU = ay
	aV = af
	ah = az
	aW = aA
	aX = ag
	ai = aB
	aj = aC
	aY = aD
	aZ = aE
	a0 = aF
	aJ = aG
	a1 = aH
c:
	sg = m.G1
	if sg == 0 {
		goto cs
	}
	eD = bu
ct:
	sh = m.G1
	if sh == 0 {
		goto cu
	}
	cs = eD
	ct = bi
	cu = bj
	eE = bk
cv:
	sn = m.G1
	if sn == 0 {
		goto cw
	}
	eF = ct
	fS = a6
	eG = eE
	fT = a7
cx:
	so = m.G1
	if base.B2i32(so == 0)|base.B2i32(aR == 16) != 0 {
		goto cy
	}
cz:
	fU = eF
	fV = fS
	fW = eG
	fX = fT
cA:
	sq = m.G1
	if base.B2i32(sq == 0)|base.B2i32(aR == 17) != 0 {
		goto cB
	}
cC:
	gb = cs
	k1 = fU
	gc = fV
	gd = cu
	ge = fW
	gf = fX
cD:
	s8 = m.G1
	if s8 == 0 {
		goto cE
	}
	eI = aP
	gg = aQ
	gh = gb
	gi = k1
	gj = gc
	gk = gd
	eJ = v
	gl = ge
	gm = aR
	gn = aI
	gp = aS
	gq = gf
	eK = aT
	gr = aU
	gs = aV
	gt = ah
	gu = aW
	gv = aX
	gw = ai
	gx = aj
	gy = aY
	gz = aZ
	gA = a0
	gB = aJ
	gC = a1
v:
	ta = m.G1
	if base.B2i32(ta == 0)|base.B2i32(gm == 18) != 0 {
		goto cF
	}
cG:
	tI = m.G1
	if tI == 0 {
		goto cH
	}
	gF = eJ
	gG = eK
w:
	tJ = m.G1
	if tJ == 0 {
		goto cI
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc - 96
	ld = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ld)))
	le = *(*int32)(unsafe.Add(a, uint32(l)))
	lf = *(*int32)(unsafe.Add(a, uint32(l)+8))
	lg = *(*int32)(unsafe.Add(a, uint32(l)+12))
	lh = *(*int32)(unsafe.Add(a, uint32(l)+16))
	li = *(*int32)(unsafe.Add(a, uint32(l)+20))
	lj = *(*int32)(unsafe.Add(a, uint32(l)+24))
	lk = *(*int32)(unsafe.Add(a, uint32(l)+28))
	ll = *(*int32)(unsafe.Add(a, uint32(l)+32))
	lm = *(*int32)(unsafe.Add(a, uint32(l)+36))
	ln = *(*int32)(unsafe.Add(a, uint32(l)+40))
	lo = *(*int32)(unsafe.Add(a, uint32(l)+44))
	lp = *(*int32)(unsafe.Add(a, uint32(l)+48))
	lq = *(*int32)(unsafe.Add(a, uint32(l)+52))
	lr = *(*int32)(unsafe.Add(a, uint32(l)+56))
	ls = *(*int32)(unsafe.Add(a, uint32(l)+60))
	lt = *(*int32)(unsafe.Add(a, uint32(l)+64))
	lu = *(*int32)(unsafe.Add(a, uint32(l)+68))
	lv = *(*int32)(unsafe.Add(a, uint32(l)+72))
	lw = *(*int32)(unsafe.Add(a, uint32(l)+76))
	lx = *(*int32)(unsafe.Add(a, uint32(l)+80))
	ly = *(*int32)(unsafe.Add(a, uint32(l)+84))
	lz = *(*int32)(unsafe.Add(a, uint32(l)+88))
	lA = *(*int32)(unsafe.Add(a, uint32(l)+92))
	lB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a2 = le
	gH = lB
	gI = lf
	gJ = lg
	gK = lh
	gL = li
	gM = lj
	gN = lk
	gO = ll
	gP = ln
	gQ = lm
	gR = lo
	gS = lp
	gT = lq
	gU = lr
	gV = ls
	gW = lt
	gX = lu
	gY = lv
	gZ = lw
	g0 = lx
	g1 = ly
	g2 = lz
	g3 = lA
	goto S
a:
	tK = m.G2
	tL = *(*int32)(unsafe.Add(a, uint32(tK)))
	*(*int32)(unsafe.Add(a, uint32(tL))) = V
	tM = m.G2
	tN = m.G2
	tO = *(*int32)(unsafe.Add(a, uint32(tN)))
	*(*int32)(unsafe.Add(a, uint32(tM))) = tO + 4
	tP = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(tP)))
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
	tQ = m.G2
	tR = m.G2
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	*(*int32)(unsafe.Add(a, uint32(tQ))) = tS + 96
	m.StepsLeft = b
	return 0
T:
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF - 4
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	g4 = lI
	goto U
V:
	lK = m.G0
	g5 = lK - 48
	m.G0 = g5
	g6 = a2 + 24
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(g7+84))))
	eL = lL
	eM = g7
	eN = g5
	eO = 0
	g8 = g6
	goto W
X:
	if eL != 0 {
		gF = eN
		gG = eO
		goto w
	}
	g9 = eM + 76
	lN = *(*int32)(unsafe.Add(a, uint32(g9)))
	ha = g9
	hb = a2 + 160
	hc = 0
	hd = a2 + 212
	he = a2 + 180
	hf = a2 + 164
	hg = lN
	hh = a2 + 161
	hi = a2 + 184
	goto Y
aa:
	cB = cA + 16
	lP = *(*int32)(unsafe.Add(a, uint32(cB)))
	eP = cA + 20
	a8 = lP
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	bv = *(*int32)(unsafe.Add(a, uint32(cB)))
	lR = base.B2i32(a8 == bv)
	if a8 == bv {
		goto cK
	}
	hp = bv
cL:
	*(*int32)(unsafe.Add(a, uint32(cB))) = hp
	lS = base.B2i32(bv != a8)
	if bv != a8 {
		a8 = bv
		goto cJ
	}
	lT = *(*int32)(unsafe.Add(a, uint32(eP)))
	hq = a8 & (lT ^ -1)
	cC = base.B2i32(hq == 0)
	eQ = a8
	a9 = eP
	ba = cB
	bm = lS
	ap = lR
	f = hq
	goto ab
cK:
	hp = lQ & a8
	goto cL
ac:
	if cC != 0 {
		fB = ac
		ka = g
		kb = cC
		kc = eQ
		kd = a9
		ke = ba
		kf = bm
		kg = ak
		kh = ap
		fC = bl
		ki = al
		kj = am
		kk = an
		kl = ao
		goto ca
	}
	cD = f & 4
	cE = base.B2i32(f&32 == 0)
	goto ad
ae:
	if cE != 0 {
		cM = cE
		goto j
	}
	hr = *(*int32)(unsafe.Add(a, _consts[8]))
	if hr != 0 {
		cM = hr
		goto j
	}
	cF = c + 4
	goto af
ag:
	bK = 0
	lX = m.G1
	if lX == 2 {
		goto cM
	}
	cH = cF
	ht = bK
	hu = bK
	hv = bK
cN:
	l8 = m.G1
	if l8 == 2 {
		goto cO
	}
	hw = bK
cP:
	mf = m.G1
	if mf == 0 {
		goto cQ
	}
	hC = bK
	cJ = ht
	hD = hu
	cK = hv
cR:
	mj = m.G1
	if mj == 0 {
		goto cS
	}
	eT = hD
cT:
	mm = m.G1
	hK = 0
	if base.B2i32(mm == hK)|base.B2i32(hw == hK) != 0 {
		goto cU
	}
x:
	mo = m.G1
	if mo == 0 {
		goto cV
	}
y:
	my = m.G1
	if my == 1 {
		w = ac
		x = g
		y = cD
		z = cF
		A = a9
		B = ba
		C = c
		D = bm
		E = d
		F = ak
		G = ap
		H = bl
		I = al
		J = am
		K = f
		L = e
		N = h
		O = o
		P = p
		Q = an
		R = ao
		S = j
		T = q
		U = k
		V = 0
		goto a
	}
	goto ah
cM:
	lY = m.G2
	lZ = m.G2
	l2 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l2 - 16
	l3 = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(l3)))
	l4 = *(*int32)(unsafe.Add(a, uint32(cG)))
	l5 = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	l6 = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	l7 = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	cH = l4
	ht = l7
	hu = l5
	hv = l6
	goto cN
cW:
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = eU
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt + 4
	mu = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cH
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = eT
	*(*int32)(unsafe.Add(a, uint32(cL)+8)) = cK
	*(*int32)(unsafe.Add(a, uint32(cL)+12)) = cJ
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx + 16
	goto y
cO:
	l9 = m.G2
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(l9))) = mb - 4
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	hw = me
	goto cP
cQ:
	mg = m.G0
	eR = mg - 16
	m.G0 = eR
	hx = *(*int32)(unsafe.Add(a, _consts[9]))
	hy = *(*int32)(unsafe.Add(a, _consts[8]))
	if hy != 0 {
		cI = hy
		goto z
	}
	m.StepsLeft = b - 1
	hz = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(eR)+8)) = hz
	hA = 0
	hB = *(*int32)(unsafe.Add(a, uint32(hz+28)))
	if hB == hA {
		cI = hA
		goto z
	}
	mh = *(*int32)(unsafe.Add(a, uint32(hB+12)))
	cI = mh
z:
	mi = *(*int32)(unsafe.Add(a, uint32(hx+44)))
	hC = base.B2i32(cI != mi)
	cJ = eR
	hD = cI
	cK = hx
	goto cR
cS:
	if hC == 0 {
		goto cX
	}
	hG = *(*int32)(unsafe.Add(a, _consts[8]))
	if hG != 0 {
		eS = hG
		goto A
	}
	m.StepsLeft = b - 1
	hH = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cJ)+12)) = hH
	hI = 0
	hJ = *(*int32)(unsafe.Add(a, uint32(hH+28)))
	if hJ == hI {
		eS = hI
		goto A
	}
	ml = *(*int32)(unsafe.Add(a, uint32(hJ+12)))
	eS = ml
A:
	eT = eS
	goto cT
cX:
	hE = cK + 48
	mk = *(*int32)(unsafe.Add(a, uint32(hE)))
	hF = mk + 1
	*(*int32)(unsafe.Add(a, uint32(hE))) = hF
	*(*int32)(unsafe.Add(a, uint32(cH))) = hF
	goto x
cU:
	eU = 0
	m.StepsLeft = b - 1
	Fn11339(m, eT, cK, eU, eU, cH)
	a = m.M
	b = m.StepsLeft
	mn = m.G1
	if mn == 1 {
		goto cW
	}
	goto x
cV:
	m.G0 = cJ + 16
	goto y
ai:
	hL = *(*int32)(unsafe.Add(a, _consts[8]))
	if hL != 0 {
		cM = hL
		goto j
	}
	hM = c + 4
	bb = *(*int32)(unsafe.Add(a, _consts[9]))
	mA = *(*int32)(unsafe.Add(a, uint32(bb+184)))
	hN = *(*int32)(unsafe.Add(a, uint32(bb+44)))
	if mA != hN {
		goto B
	}
	mB = *(*int32)(unsafe.Add(a, uint32(bb+188)))
	mC = *(*int32)(unsafe.Add(a, uint32(bb+48)))
	if mB != mC {
		goto B
	}
	m.StepsLeft = b - 1
	Fn9966(m, bb, hN)
	a = m.M
	b = m.StepsLeft
B:
	eV = bb + 48
	mD = *(*int32)(unsafe.Add(a, uint32(eV)))
	hO = mD - 1
	*(*int32)(unsafe.Add(a, uint32(eV))) = hO
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO
	mE = *(*int32)(unsafe.Add(a, uint32(eV)))
	if mE == 0 {
		goto cY
	}
cZ:
	hP = hM
	goto aj
cY:
	*(*int32)(unsafe.Add(a, uint32(bb+44))) = 0
	m.StepsLeft = b - 1
	Fn9948(m, bb+40)
	a = m.M
	b = m.StepsLeft
	goto cZ
ak:
	cN = base.B2i32(cD == 0)
	bw = f & 8
	goto al
am:
	hQ = mG
	goto an
ao:
	mH = m.G1
	if base.B2i32(mH == 0)|base.B2i32(n == 1) != 0 {
		goto c0
	}
c1:
	goto ap
c0:
	m.StepsLeft = b - 1
	Fn11414(m)
	a = m.M
	b = m.StepsLeft
	hR = 1
	mI = m.G1
	if mI == hR {
		w = ac
		x = g
		y = cN
		z = bw
		A = a9
		B = ba
		C = c
		D = bm
		E = d
		F = ak
		G = ap
		H = bl
		I = al
		J = am
		K = f
		L = e
		N = h
		O = o
		P = p
		Q = an
		R = ao
		S = j
		T = q
		U = k
		V = hR
		goto a
	}
	goto c1
aq:
	cO = cN
	goto ar
as:
	if cO != 0 {
		e8 = cO
		bX = bw
		bx = a9
		bY = ba
		bZ = bm
		by = bl
		goto n
	}
	mL = *(*int32)(unsafe.Add(a, uint32(ac+16)))
	mM = *(*int32)(unsafe.Add(a, uint32(mL+36)))
	cP = base.B2i32(mM != ac)
	goto at
au:
	if cP != 0 {
		ia = cP
		ib = bw
		e5 = bm
		bU = bl
		goto aF
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	mO = eW & 252
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(mO)
	hS = eW
	cQ = eW & 3
	goto av
ax:
	hV = 0
	mQ = *(*int32)(unsafe.Add(a, _consts[49]))
	if mQ != 0 {
		goto c2
	}
	hY = hV
c3:
	bN = hY
c4:
	h0 = base.B2i32(bN == 0)
	if bN == 0 {
		h6 = bN
		h7 = h0
		goto aC
	}
	cT = bN
	cU = h0
	goto ay
e:
	mV = *(*int32)(unsafe.Add(a, uint32(bM)))
	hZ = 1
	*(*int32)(unsafe.Add(a, uint32(bM))) = mV - hZ
	mW = 20117772
	mX = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = mX - hZ
	bN = cS
	goto c4
c5:
	cS = bL + 1
	bM = aK + 20117520
	goto e
c6:
	cS = bL + 2
	bM = aK + 20117524
	goto e
c7:
	cS = eX
	bM = aK + 20117528
	goto e
c2:
	aK = hV
	bL = 1
	eX = 4
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mR = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[50])))
	if mR != 0 {
		cS = bL
		bM = aK + 20117516
		goto e
	}
	mS = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[51])))
	if mS != 0 {
		goto c5
	}
	mT = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[52])))
	if mT != 0 {
		goto c6
	}
	mU = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[53])))
	if mU != 0 {
		goto c7
	}
	hW = 4
	hX = aK + 16
	if hX != 256 {
		aK = hX
		bL = bL + hW
		eX = eX + hW
		goto c8
	}
	hY = 0
	goto c3
az:
	eY = 0
	mZ = m.G1
	if mZ == 2 {
		goto c9
	}
	bO = ac
	aL = cT
	h1 = eY
	h2 = eY
da:
	m8 = m.G1
	if m8 == 2 {
		goto db
	}
	bP = eY
dc:
	nf = m.G1
	if nf == 0 {
		goto dd
	}
	bQ = h1
	bR = h2
de:
	ni = m.G1
	if ni == 0 {
		goto df
	}
	bS = bR
dg:
	nj = m.G1
	if nj == 0 {
		goto dh
	}
	eZ = aL
di:
	nl = m.G1
	h3 = 0
	if base.B2i32(nl == h3)|base.B2i32(bP == h3) != 0 {
		goto dj
	}
dk:
	nn = m.G1
	if nn == 0 {
		goto dl
	}
	cW = eZ
dm:
	no = m.G1
	if base.B2i32(no == 0)|base.B2i32(bP == 1) != 0 {
		goto dn
	}
do:
	nq = m.G1
	if nq == 0 {
		goto dp
	}
	e0 = cW
	e1 = bS
dq:
	nr = m.G1
	if base.B2i32(nr == 0)|base.B2i32(bP == 2) != 0 {
		goto dr
	}
ds:
	nt = m.G1
	if nt == 0 {
		goto dt
	}
	e2 = e0
	e3 = e1
du:
	nu = m.G1
	if base.B2i32(nu == 0)|base.B2i32(bP == 3) != 0 {
		goto dv
	}
	h5 = bQ
dw:
	e4 = h5
C:
	nx = m.G1
	if nx == 0 {
		goto dx
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	nH = m.G1
	if nH == 1 {
		w = ac
		x = g
		y = cT
		z = cQ
		A = a9
		B = ba
		C = c
		D = cU
		E = d
		F = ak
		G = ap
		H = cR
		I = al
		J = am
		K = f
		L = e
		N = h
		O = o
		P = p
		Q = an
		R = ao
		S = j
		T = q
		U = k
		V = 2
		goto a
	}
	c1 = bT
	goto aA
c9:
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 - 16
	m3 = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(m3)))
	m4 = *(*int32)(unsafe.Add(a, uint32(cV)))
	m5 = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	m6 = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	m7 = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	bO = m4
	aL = m5
	h1 = m7
	h2 = m6
	goto da
f:
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = cZ
	nA = m.G2
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = nC + 4
	nD = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = bO
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = cX
	*(*int32)(unsafe.Add(a, uint32(c0)+8)) = cY
	*(*int32)(unsafe.Add(a, uint32(c0)+12)) = bQ
	nE = m.G2
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nE))) = nG + 16
	bT = 0
	goto d
db:
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb - 4
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	bP = ne
	goto dc
dd:
	ng = *(*int32)(unsafe.Add(a, _consts[9]))
	nh = *(*int32)(unsafe.Add(a, uint32(ng+aL<<2+260)))
	bQ = 0
	bR = nh
	goto de
df:
	switch bR {
	case 0:
	default:
		e2 = aL
		e3 = bR
		goto du
	case 10:
		e0 = aL
		e1 = bR
		goto dq
	}
	if 15 < uint32(aL) {
		e4 = bQ
		goto C
	}
	bS = int32(1) << (uint(aL) % 32) & 54282
	goto dg
dh:
	if bS != 0 {
		cW = aL
		goto dm
	}
	nk = base.B2i32(aL != 2)
	if aL != 2 {
		e4 = bQ
		goto C
	}
	eZ = nk
	goto di
dj:
	m.StepsLeft = b - 1
	Fn10087(m, bO)
	a = m.M
	b = m.StepsLeft
	nm = m.G1
	if nm == 1 {
		cX = eZ
		cY = bS
		cZ = 0
		goto f
	}
	goto dk
dl:
	bT = 0
	goto d
dn:
	m.StepsLeft = b - 1
	Fn10085(m, bO, cW)
	a = m.M
	b = m.StepsLeft
	h4 = 1
	np = m.G1
	if np == h4 {
		cX = cW
		cY = bS
		cZ = h4
		goto f
	}
	goto do
dp:
	bT = 0
	goto d
dr:
	m.StepsLeft = b - 1
	Fn10088(m, bO)
	a = m.M
	b = m.StepsLeft
	ns = m.G1
	if ns == 1 {
		cX = e0
		cY = e1
		cZ = 2
		goto f
	}
	goto ds
dt:
	bT = 0
	goto d
dv:
	m.StepsLeft = b - 1
	nv = Fn9244(m, e3, e2)
	a = m.M
	b = m.StepsLeft
	nw = m.G1
	if nw == 1 {
		cX = e2
		cY = e3
		cZ = 3
		goto f
	}
	h5 = nv
	goto dw
dx:
	bT = e4
	goto d
aB:
	hT = c1
	hU = cU
	cR = c1 | cR
	goto aw
aD:
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	h8 = cQ | nK&252
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(h8)
	h9 = h8
	goto aE
aG:
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	nM = base.B2i32(e == c2)
	if e == c2 {
		e8 = c2
		bX = nM
		bx = a9
		bY = ba
		bZ = e5
		by = bU
		goto n
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ic = e6 & 252
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ic)
	id = c2
	ie = e6
	bV = e6 & 3
	ig = ic
	goto aH
aJ:
	ik = *(*int32)(unsafe.Add(a, uint32(aM)))
	il = 4
	im = *(*int32)(unsafe.Add(a, uint32(aM+il)))
	*(*int32)(unsafe.Add(a, uint32(ik+il))) = im
	*(*int32)(unsafe.Add(a, uint32(im))) = ik
	in = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	io = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(aM+16))))
	e7 = nO & 2
	if e7 != 0 {
		jU = ac
		dY = aM
		cl = in
		dZ = bV
		cm = io
		d0 = e7
		d1 = ak
		d2 = ap
		d3 = bU
		d4 = al
		d5 = am
		d6 = an
		d7 = ao
		goto b0
	}
	c3 = in
	bW = io
	c4 = e7
	goto aK
aL:
	m.StepsLeft = b - 1
	nQ = m.T0[bW].(func(*base.Module, int32) int32)(m, c3)
	a = m.M
	b = m.StepsLeft
	nR = m.G1
	if nR == 1 {
		w = ac
		x = g
		y = aM
		z = c3
		A = bV
		B = bW
		C = c
		D = c4
		E = d
		F = ak
		G = ap
		H = bU
		I = al
		J = am
		K = f
		L = e
		N = h
		O = o
		P = p
		Q = an
		R = ao
		S = j
		T = q
		U = k
		V = 3
		goto a
	}
	ip = nQ
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn5720(m, aM, 20)
	a = m.M
	b = m.StepsLeft
	c5 = *(*int32)(unsafe.Add(a, uint32(e)))
	iq = base.B2i32(e != c5)
	if e != c5 {
		aM = c5
		ih = iq
		ii = bW
		ij = c4
		goto aI
	}
	ir = c5
	is = iq
	goto aO
aP:
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	it = bV | nU&252
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(it)
	iu = it
	goto aQ
aR:
	nW = base.B2i32(f&2 == 0)
	if f&2 == 0 {
		aP = ac
		aQ = g
		bu = nW
		bi = bX
		a6 = bx
		bj = bY
		v = c
		bk = bZ
		aR = n
		aI = d
		aS = ak
		a7 = ap
		aT = by
		aU = al
		aV = am
		ah = f
		aW = e
		aX = h
		ai = o
		aj = p
		aY = an
		aZ = ao
		a0 = j
		aJ = q
		a1 = k
		goto c
	}
	iv = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	nX = base.B2i32(iv < 0)
	if iv < 0 {
		aP = ac
		aQ = g
		bu = nX
		bi = bX
		a6 = bx
		bj = bY
		v = c
		bk = bZ
		aR = n
		aI = d
		aS = ak
		a7 = ap
		aT = by
		aU = al
		aV = am
		ah = f
		aW = e
		aX = h
		ai = o
		aj = p
		aY = an
		aZ = ao
		a0 = j
		aJ = q
		a1 = k
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(h)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if c7&8192 != 0 {
		goto dy
	}
	nY = *(*int32)(unsafe.Add(a, uint32(c6+12)))
	b0 = nY
dz:
	iw = base.B2i32(b0 == 0)
	if b0 == 0 {
		aP = ac
		aQ = g
		bu = c7
		bi = c6
		a6 = bx
		bj = b0
		v = c
		bk = iw
		aR = n
		aI = d
		aS = ak
		a7 = ap
		aT = by
		aU = al
		aV = am
		ah = f
		aW = e
		aX = h
		ai = o
		aj = p
		aY = an
		aZ = ao
		a0 = j
		aJ = q
		a1 = k
		goto c
	}
	ix = c7
	iy = c6
	iz = b0
	iA = iw
	iB = 0
	goto aS
dy:
	b0 = int32(uint32(c7)>>15) & 127
	goto dz
aU:
	e9 = b2 & 8192
	if e9 == 0 {
		goto dA
	}
	n2 = base.B2i32(int32(uint32(b2)>>15)&127 <= t)
	if int32(uint32(b2)>>15)&127 <= t {
		el = b1
		em = g
		fD = n2
		en = bn
		eo = b3
		ep = c8
		eq = e9
		er = c9
		es = b4
		fE = b5
		et = b6
		eu = t
		ev = da
		ew = db
		goto u
	}
	iE = bn + 12
dB:
	bo = *(*int32)(unsafe.Add(a, uint32(iE+t<<2)))
	if bo == 0 {
		goto D
	}
	if bo&3 != 0 {
		goto D
	}
	bp = bo + 4
g:
	dc = *(*int32)(unsafe.Add(a, uint32(k)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	iG = 0
	iH = base.B2i32(dd&8192 == iG)
	if iH == iG {
		goto dC
	}
	iI = dc + 20
	n3 = *(*int32)(unsafe.Add(a, uint32(iI)))
	n4 = *(*int32)(unsafe.Add(a, uint32(dc+12)))
	iJ = iI
	fa = n3
	b7 = n4
dD:
	iK = base.B2i32(b7 <= 0)
	if b7 <= 0 {
		ae = b1
		a5 = g
		bI = iK
		aO = bp
		ar = b3
		as = dd
		at = c
		au = iJ
		av = n
		aw = d
		Z = bo
		ax = b4
		bt = b5
		ay = b6
		af = t
		az = f
		aA = e
		ag = h
		aB = o
		aC = p
		aD = fa
		aE = b7
		aF = j
		aG = q
		aH = k
		goto b
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(bp)))
	iL = iK
	iM = bp
	iN = dd
	u = n5
	ad = bo
	iO = 0
	aa = fa
	X = b7
	goto aV
D:
	switch bo {
	case 0:
		bp = 20116356
		goto g
	default:
	case 2:
		goto dE
	case 6:
		goto dF
	}
	if bo&1 != 0 {
		goto dG
	}
	iF = 20117852
dH:
	bp = iF
	goto g
dA:
	iD = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	n0 = base.B2i32(iD <= t)
	if iD <= t {
		el = b1
		em = g
		fD = n0
		en = bn
		eo = b3
		ep = c8
		eq = e9
		er = c9
		es = b4
		fE = b5
		et = b6
		eu = t
		ev = da
		ew = db
		goto u
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(bn+20)))
	iE = n1
	goto dB
dF:
	bp = 20116352
	goto g
dE:
	bp = 20116348
	goto g
dG:
	iF = 20116284
	goto dH
dC:
	iJ = iH
	fa = dc + 12
	b7 = int32(uint32(dd)>>15) & 127
	goto dD
aX:
	iR = fb + 1
	iS = *(*int32)(unsafe.Add(a, uint32(aa+(X-iR)<<2)))
	fc = base.B2i32(iS&255 == 14)
	i = iS
	Y = iR
	goto aY
aZ:
	if fc == 0 {
		goto dI
	}
dJ:
	iV = *(*int32)(unsafe.Add(a, _consts[54]))
	oa = base.B2i32(u == iV)
	if u == iV {
		cg = a3
		fv = oa
		ch = bq
		ci = bc
		cj = bd
		ck = be
		goto r
	}
	iW = *(*int32)(unsafe.Add(a, _consts[55]))
	ob = base.B2i32(i == iW)
	if i == iW {
		ae = a3
		a5 = g
		bI = ob
		aO = bq
		ar = bc
		as = i
		at = c
		au = u
		av = n
		aw = d
		Z = ad
		ax = bd
		bt = Y
		ay = be
		af = t
		az = f
		aA = e
		ag = h
		aB = o
		aC = p
		aD = aa
		aE = X
		aF = j
		aG = q
		aH = k
		goto b
	}
	iX = *(*int32)(unsafe.Add(a, _consts[56]))
	oc = base.B2i32(i == iX)
	if i == iX {
		dO = a3
		dP = oc
		dQ = bq
		dR = bc
		dS = bd
		dT = be
		goto s
	}
	iY = *(*int32)(unsafe.Add(a, _consts[57]))
	iZ = base.B2i32(i == iY)
	if i == iY {
		dU = a3
		fx = iZ
		fy = bq
		dV = bc
		dW = bd
		dX = be
		goto t
	}
	od = *(*int32)(unsafe.Add(a, _consts[58]))
	de = od
	fd = iZ
	goto a0
dI:
	n8 = base.B2i32(i == 0)
	if i == 0 {
		b8 = a3
		df = n8
		goto k
	}
	iT = i & 3
	if iT != 0 {
		b8 = a3
		df = iT
		goto k
	}
	iU = *(*int32)(unsafe.Add(a, uint32(i)))
	n9 = base.B2i32(iU&31 != 20)
	if iU&31 != 20 {
		b8 = a3
		df = n9
		goto k
	}
	goto dJ
a1:
	m.StepsLeft = b - 1
	Fn4959(m, de, 16874648, 0)
	a = m.M
	b = m.StepsLeft
	of = m.G1
	if of == 1 {
		w = de
		x = g
		y = fd
		z = bq
		A = bc
		B = i
		C = c
		D = u
		E = d
		F = ad
		G = bd
		H = Y
		I = be
		J = t
		K = f
		L = e
		N = h
		O = o
		P = p
		Q = aa
		R = X
		S = j
		T = q
		U = k
		V = 4
		goto a
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	i0 = base.B2i32(u == 0)
	if u == 0 {
		cg = b8
		fv = u
		ch = i0
		ci = bc
		cj = bd
		ck = be
		goto r
	}
	i1 = u
	i2 = i0
	goto a5
a7:
	i5 = *(*int32)(unsafe.Add(a, uint32(W)))
	fe = i5
	b9 = base.B2i32(i5&31 != 28)
	goto a8
a9:
	if b9 != 0 {
		dh = base.B2i32(fe&65536 == 0)
		goto ba
	}
	ok = *(*int32)(unsafe.Add(a, uint32(W+4)))
	dv = ok
	fl = b9
	bg = dg
	bh = bz
	goto bt
bb:
	if dh == 0 {
		goto dK
	}
	i6 = dh
	i7 = dg
dL:
	fk = i6
	ds = i7
	dt = bz
	du = W + 16
	goto o
dM:
	fh = fg
	bA = ff
	goto bc
dK:
	ff = W + 96
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	if fg != 0 {
		goto dM
	}
	i6 = fg
	i7 = ff
	goto dL
bd:
	fi = 0
	on = m.G1
	if on == 2 {
		goto dN
	}
	i9 = fi
	ja = fi
dO:
	ou = m.G1
	if ou == 2 {
		goto dP
	}
	jb = fi
dQ:
	oB = m.G1
	if oB == 0 {
		goto dR
	}
	di = i9
	dj = ja
dS:
	oE = m.G1
	if oE == 0 {
		goto dT
	}
	dk = di
dU:
	oG = m.G1
	je = 0
	if base.B2i32(oG == je)|base.B2i32(jb == je) != 0 {
		goto dV
	}
	jf = dk
dW:
	fj = jf
E:
	oJ = m.G1
	if oJ == 0 {
		goto dX
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	oT = m.G1
	if oT == 1 {
		w = aN
		x = g
		y = W
		z = fh
		A = b9
		B = i
		C = c
		D = u
		E = d
		F = ad
		G = bA
		H = Y
		I = bz
		J = t
		K = f
		L = e
		N = h
		O = o
		P = p
		Q = aa
		R = X
		S = j
		T = q
		U = k
		V = 5
		goto a
	}
	bf = jh
	goto be
dN:
	oo = m.G2
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = oq - 8
	or = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(or)))
	os = *(*int32)(unsafe.Add(a, uint32(i8)))
	ot = *(*int32)(unsafe.Add(a, uint32(i8)+4))
	i9 = os
	ja = ot
	goto dO
dY:
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = 0
	oM = m.G2
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oM))) = oO + 4
	oP = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = dk
	*(*int32)(unsafe.Add(a, uint32(jg)+4)) = dj
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS + 8
	jh = 0
	goto F
dP:
	ov = m.G2
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = ox - 4
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	jb = oA
	goto dQ
dR:
	oC = m.G0
	jc = oC - 16
	m.G0 = jc
	oD = *(*int32)(unsafe.Add(a, _consts[6]))
	di = oD
	dj = jc
	goto dS
dT:
	if di == 0 {
		goto dZ
	}
	oF = *(*int32)(unsafe.Add(a, _consts[7]))
	if oF == 0 {
		fj = di
		goto E
	}
	m.StepsLeft = b - 1
	jd = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dj)+12)) = jd
	dk = jd
	goto dU
dZ:
	fj = 20100480
	goto E
dV:
	m.StepsLeft = b - 1
	oH = Fn11049(m, dk)
	a = m.M
	b = m.StepsLeft
	oI = m.G1
	if oI == 1 {
		goto dY
	}
	jf = oH
	goto dW
dX:
	m.G0 = dj + 16
	jh = fj
	goto F
bf:
	if bf == 0 {
		goto G
	}
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(bf+72))))
	if oV != 0 {
		goto G
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(bf+73))))
	if ji == 0 {
		fk = ji
		ds = bA
		dt = bz
		du = W + 16
		goto o
	}
G:
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(W)+2)))
	jj = 0
	bB = jj
	dl = base.B2i32(oW&1 == jj)
	goto bg
bh:
	if dl != 0 {
		bC = bB
		dp = bf
		dq = bA
		dr = dl
		goto l
	}
	dm = *(*int32)(unsafe.Add(a, uint32(bA)))
	oY = base.B2i32(dm == 0)
	if dm == 0 {
		bC = bB
		dp = bf
		dq = dm
		dr = oY
		goto l
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(bf)))
	dn = oZ
	ca = dm
	cb = c + 4
	goto bi
bj:
	m.StepsLeft = b - 1
	o1 = Fn9298(m, ca, dn, cb)
	a = m.M
	b = m.StepsLeft
	o2 = m.G1
	if o2 == 1 {
		w = aN
		x = g
		y = W
		z = bB
		A = dn
		B = i
		C = c
		D = u
		E = d
		F = ad
		G = ca
		H = Y
		I = cb
		J = t
		K = f
		L = e
		N = h
		O = o
		P = p
		Q = aa
		R = X
		S = j
		T = q
		U = k
		V = 6
		goto a
	}
	do = o1
	goto bk
bl:
	jk = base.B2i32(do == 0)
	if do == 0 {
		bC = bB
		dp = jk
		dq = ca
		dr = cb
		goto l
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jl = o4
	jm = jk
	goto bm
bn:
	jn = bC
	goto bo
bp:
	jo = dp
	goto bq
br:
	jp = *(*int32)(unsafe.Add(a, uint32(du+44)))
	jq = base.B2i32(jp != W)
	if jp != W {
		bD = aN
		aq = W
		fo = W
		cd = jq
		dx = ds
		bE = dt
		goto p
	}
	jr = W
	js = jq
	goto bs
bu:
	m.StepsLeft = b - 1
	o8 = Fn5894(m, i, dv)
	a = m.M
	b = m.StepsLeft
	o9 = m.G1
	if o9 == 1 {
		w = aN
		x = g
		y = W
		z = dv
		A = fl
		B = i
		C = c
		D = u
		E = d
		F = ad
		G = bg
		H = Y
		I = bh
		J = t
		K = f
		L = e
		N = h
		O = o
		P = p
		Q = aa
		R = X
		S = j
		T = q
		U = k
		V = 7
		goto a
	}
	ab = o8
	goto bv
bw:
	cc = base.B2i32(ab == 2)
	if ab == 2 {
		bD = aN
		aq = W
		fo = ab
		cd = cc
		dx = bg
		bE = bh
		goto p
	}
	jt = *(*int32)(unsafe.Add(a, _consts[55]))
	pb = base.B2i32(ab == jt)
	if ab == jt {
		ae = aN
		a5 = g
		bI = pb
		aO = ab
		ar = cc
		as = i
		at = c
		au = u
		av = n
		aw = d
		Z = ad
		ax = bg
		bt = Y
		ay = bh
		af = t
		az = f
		aA = e
		ag = h
		aB = o
		aC = p
		aD = aa
		aE = X
		aF = j
		aG = q
		aH = k
		goto b
	}
	ju = *(*int32)(unsafe.Add(a, _consts[56]))
	pc = base.B2i32(ab == ju)
	if ab == ju {
		dO = aN
		dP = pc
		dQ = ab
		dR = cc
		dS = bg
		dT = bh
		goto s
	}
	jv = *(*int32)(unsafe.Add(a, _consts[57]))
	jw = base.B2i32(ab == jv)
	if ab == jv {
		dU = aN
		fx = jw
		fy = ab
		dV = cc
		dW = bg
		dX = bh
		goto t
	}
	pd = *(*int32)(unsafe.Add(a, _consts[58]))
	dw = pd
	fm = jw
	fn = cc
	goto bx
by:
	m.StepsLeft = b - 1
	Fn4959(m, dw, 16874648, 0)
	a = m.M
	b = m.StepsLeft
	pf = m.G1
	if pf == 1 {
		w = dw
		x = g
		y = fm
		z = ab
		A = fn
		B = i
		C = c
		D = u
		E = d
		F = ad
		G = bg
		H = Y
		I = bh
		J = t
		K = f
		L = e
		N = h
		O = o
		P = p
		Q = aa
		R = X
		S = j
		T = q
		U = k
		V = 8
		goto a
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+2)))
	dy = base.B2i32(pi&1 == 0)
	goto bC
bD:
	if dy == 0 {
		goto d0
	}
	jx = dy
	jy = dx
d1:
	dJ = jx
	dK = cd
	dL = jy
	dM = bE
	dN = aq + 16
	goto q
d2:
	fr = fq
	bF = fp
	goto bE
d0:
	fp = aq + 96
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	if fq != 0 {
		goto d2
	}
	jx = fq
	jy = fp
	goto d1
bF:
	fs = 0
	pl = m.G1
	if pl == 2 {
		goto d3
	}
	jA = fs
	jB = fs
d4:
	ps = m.G1
	if ps == 2 {
		goto d5
	}
	jC = fs
d6:
	pz = m.G1
	if pz == 0 {
		goto d7
	}
	dz = jA
	dA = jB
d8:
	pC = m.G1
	if pC == 0 {
		goto d9
	}
	dB = dz
ea:
	pE = m.G1
	jF = 0
	if base.B2i32(pE == jF)|base.B2i32(jC == jF) != 0 {
		goto eb
	}
	jG = dB
ec:
	ft = jG
H:
	pH = m.G1
	if pH == 0 {
		goto ed
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	pR = m.G1
	if pR == 1 {
		w = bD
		x = g
		y = aq
		z = fr
		A = cd
		B = i
		C = c
		D = u
		E = d
		F = ad
		G = bF
		H = Y
		I = bE
		J = t
		K = f
		L = e
		N = h
		O = o
		P = p
		Q = aa
		R = X
		S = j
		T = q
		U = k
		V = 9
		goto a
	}
	a4 = jI
	goto bG
d3:
	pm = m.G2
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(pm))) = po - 8
	pp = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(pp)))
	pq = *(*int32)(unsafe.Add(a, uint32(jz)))
	pr = *(*int32)(unsafe.Add(a, uint32(jz)+4))
	jA = pq
	jB = pr
	goto d4
ee:
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = 0
	pK = m.G2
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = pM + 4
	pN = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(pN)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = dB
	*(*int32)(unsafe.Add(a, uint32(jH)+4)) = dA
	pO = m.G2
	pP = m.G2
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(pO))) = pQ + 8
	jI = 0
	goto I
d5:
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv - 4
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	jC = py
	goto d6
d7:
	pA = m.G0
	jD = pA - 16
	m.G0 = jD
	pB = *(*int32)(unsafe.Add(a, _consts[6]))
	dz = pB
	dA = jD
	goto d8
d9:
	if dz == 0 {
		goto ef
	}
	pD = *(*int32)(unsafe.Add(a, _consts[7]))
	if pD == 0 {
		ft = dz
		goto H
	}
	m.StepsLeft = b - 1
	jE = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dA)+12)) = jE
	dB = jE
	goto ea
ef:
	ft = 20100480
	goto H
eb:
	m.StepsLeft = b - 1
	pF = Fn11049(m, dB)
	a = m.M
	b = m.StepsLeft
	pG = m.G1
	if pG == 1 {
		goto ee
	}
	jG = pF
	goto ec
ed:
	m.G0 = dA + 16
	jI = ft
	goto I
bH:
	if a4 == 0 {
		goto J
	}
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(a4+72))))
	if pT != 0 {
		goto J
	}
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(a4+73))))
	if jJ == 0 {
		dJ = jJ
		dK = a4
		dL = bF
		dM = bE
		dN = aq + 16
		goto q
	}
J:
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+2)))
	jK = 0
	bG = jK
	dC = base.B2i32(pU&1 == jK)
	goto bI
bJ:
	if dC != 0 {
		bH = bG
		dG = a4
		dH = bF
		dI = dC
		goto m
	}
	dD = *(*int32)(unsafe.Add(a, uint32(bF)))
	pW = base.B2i32(dD == 0)
	if dD == 0 {
		bH = bG
		dG = a4
		dH = dD
		dI = pW
		goto m
	}
	pX = *(*int32)(unsafe.Add(a, uint32(a4)))
	dE = pX
	ce = dD
	cf = c + 4
	goto bK
bL:
	m.StepsLeft = b - 1
	pZ = Fn9298(m, ce, dE, cf)
	a = m.M
	b = m.StepsLeft
	p0 = m.G1
	if p0 == 1 {
		w = bD
		x = g
		y = aq
		z = bG
		A = dE
		B = i
		C = c
		D = u
		E = d
		F = ad
		G = ce
		H = Y
		I = cf
		J = t
		K = f
		L = e
		N = h
		O = o
		P = p
		Q = aa
		R = X
		S = j
		T = q
		U = k
		V = 10
		goto a
	}
	dF = pZ
	goto bM
bN:
	jL = base.B2i32(dF == 0)
	if dF == 0 {
		bH = bG
		dG = jL
		dH = ce
		dI = cf
		goto m
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jM = p2
	jN = jL
	goto bO
bP:
	jO = bH
	goto bQ
bR:
	jP = aq
	goto bS
bT:
	fu = *(*int32)(unsafe.Add(a, uint32(dN+4)))
	if fu != 0 {
		aN = bD
		W = fu
		i3 = dJ
		i4 = dK
		dg = dL
		bz = dM
		goto a6
	}
	jQ = fu
	goto bU
bV:
	jR = base.B2i32(Y != X)
	if Y != X {
		a3 = cg
		iP = jR
		bq = ch
		bc = ci
		iQ = i
		bd = cj
		fb = Y
		be = ck
		goto aW
	}
	fw = jR
	goto bW
bX:
	jS = p7
	goto bY
bZ:
	jT = *(*int32)(unsafe.Add(a, uint32(h)))
	p9 = *(*int32)(unsafe.Add(a, uint32(jT)))
	b1 = dU
	b2 = p9
	bn = jT
	b3 = dV
	c8 = i
	iC = u
	c9 = ad
	b4 = dW
	b5 = Y
	b6 = dX
	t = t + 1
	da = aa
	db = X
	goto aT
b1:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cm
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 3
	qb = *(*int32)(unsafe.Add(a, _consts[59]))
	d8 = qb
	goto b2
b3:
	cn = 0
	qd = m.G1
	if qd == 2 {
		goto eg
	}
	d9 = d8
	jV = cn
	jW = cn
	ea = cn
	jX = cn
eh:
	qn = m.G1
	if qn == 2 {
		goto ei
	}
	cp = cn
ej:
	qu = m.G1
	if qu == 0 {
		goto ek
	}
	eb = jV
	ec = jW
	ed = jX
el:
	qz = m.G1
	j2 = 0
	if base.B2i32(qz == j2)|base.B2i32(cp == j2) != 0 {
		goto em
	}
	br = d9
en:
	qC = m.G1
	if base.B2i32(qC == 0)|base.B2i32(cp == 1) != 0 {
		goto eo
	}
	bs = eb
ep:
	qF = m.G1
	if qF == 0 {
		goto eq
	}
	ee = ea
er:
	qH = m.G1
	if base.B2i32(qH == 0)|base.B2i32(cp == 2) != 0 {
		goto es
	}
et:
	qJ = m.G1
	if base.B2i32(qJ == 0)|base.B2i32(cp == 3) != 0 {
		goto eu
	}
ev:
	qL = m.G1
	if qL == 0 {
		goto ew
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	qV = m.G1
	if qV == 1 {
		w = d8
		x = g
		y = dY
		z = cl
		A = dZ
		B = cm
		C = c
		D = d0
		E = d
		F = d1
		G = d2
		H = d3
		I = d4
		J = d5
		K = f
		L = e
		N = h
		O = o
		P = p
		Q = d6
		R = d7
		S = j
		T = q
		U = k
		V = 11
		goto a
	}
	ej = j9
	goto b4
eg:
	qe = m.G2
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(qe))) = qg - 20
	qh = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(qh)))
	qi = *(*int32)(unsafe.Add(a, uint32(co)))
	qj = *(*int32)(unsafe.Add(a, uint32(co)+8))
	qk = *(*int32)(unsafe.Add(a, uint32(co)+12))
	ql = *(*int32)(unsafe.Add(a, uint32(co)+16))
	qm = *(*int32)(unsafe.Add(a, uint32(co)+4))
	d9 = qi
	jV = qm
	jW = qj
	ea = qk
	jX = ql
	goto eh
h:
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qN))) = ei
	qO = m.G2
	qP = m.G2
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	*(*int32)(unsafe.Add(a, uint32(qO))) = qQ + 4
	qR = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(qR)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = ef
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = eg
	*(*int32)(unsafe.Add(a, uint32(cq)+8)) = ec
	*(*int32)(unsafe.Add(a, uint32(cq)+12)) = eh
	*(*int32)(unsafe.Add(a, uint32(cq)+16)) = ed
	qS = m.G2
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(qS))) = qU + 20
	j9 = 0
	goto K
ei:
	qo = m.G2
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(qo))) = qq - 4
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	cp = qt
	goto ej
ek:
	qv = m.G0
	fz = qv - 16
	m.G0 = fz
	jY = *(*int32)(unsafe.Add(a, _consts[8]))
	if jY != 0 {
		goto ex
	}
	jZ = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(fz)+8)) = jZ
	qw = *(*int32)(unsafe.Add(a, uint32(jZ+28)))
	qx = *(*int32)(unsafe.Add(a, uint32(qw+12)))
	j0 = qx
ey:
	j1 = j0 + 328
	qy = *(*int32)(unsafe.Add(a, uint32(j1)))
	eb = j1
	ec = fz
	ed = qy
	goto el
ex:
	j0 = jY
	goto ey
em:
	m.StepsLeft = b - 1
	qA = Fn5535(m, ed, d9, 264, 19480624)
	a = m.M
	b = m.StepsLeft
	qB = m.G1
	if qB == 1 {
		ef = d9
		eg = eb
		eh = ea
		ei = 0
		goto h
	}
	br = qA
	goto en
eo:
	m.StepsLeft = b - 1
	qD = Fn5004(m, br, 19480624)
	a = m.M
	b = m.StepsLeft
	j3 = 1
	qE = m.G1
	if qE == j3 {
		ef = br
		eg = eb
		eh = ea
		ei = j3
		goto h
	}
	bs = qD
	goto ep
eq:
	j4 = *(*int32)(unsafe.Add(a, _consts[8]))
	if j4 != 0 {
		fA = j4
		goto L
	}
	j5 = 0
	j6 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(ec)+12)) = j6
	j7 = *(*int32)(unsafe.Add(a, uint32(j6+28)))
	if j7 == j5 {
		fA = j5
		goto L
	}
	qG = *(*int32)(unsafe.Add(a, uint32(j7+12)))
	fA = qG
L:
	*(*int32)(unsafe.Add(a, uint32(bs+12))) = fA
	j8 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(bs+16))) = j8
	ee = j8
	goto er
es:
	m.StepsLeft = b - 1
	Fn11073(m, bs, br, ee)
	a = m.M
	b = m.StepsLeft
	qI = m.G1
	if qI == 1 {
		ef = br
		eg = bs
		eh = ee
		ei = 2
		goto h
	}
	goto et
eu:
	m.StepsLeft = b - 1
	Fn4745(m, bs, ed)
	a = m.M
	b = m.StepsLeft
	qK = m.G1
	if qK == 1 {
		ef = br
		eg = bs
		eh = ee
		ei = 3
		goto h
	}
	goto ev
ew:
	m.G0 = ec + 16
	j9 = br
	goto K
b5:
	ek = g
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn10051(m, ej, ek)
	a = m.M
	b = m.StepsLeft
	qY = m.G1
	if qY == 1 {
		w = ej
		x = ek
		y = dY
		z = cl
		A = dZ
		B = cm
		C = c
		D = d0
		E = d
		F = d1
		G = d2
		H = d3
		I = d4
		J = d5
		K = f
		L = e
		N = h
		O = o
		P = p
		Q = d6
		R = d7
		S = j
		T = q
		U = k
		V = 12
		goto a
	}
	goto b8
b9:
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	q1 = *(*int32)(unsafe.Add(a, uint32(fB+24)))
	*(*int32)(unsafe.Add(a, uint32(q1+76))) = j
	gF = c
	gG = fC
	goto w
cc:
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	km = q3 | 128
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(km)
	aP = el
	aQ = em
	bu = km
	bi = en
	a6 = eo
	bj = ep
	v = c
	bk = eq
	aR = n
	aI = d
	aS = er
	a7 = es
	aT = 1
	aU = et
	aV = eu
	ah = f
	aW = e
	aX = h
	ai = o
	aj = p
	aY = ev
	aZ = ew
	a0 = j
	aJ = q
	a1 = k
	goto c
cd:
	q5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	ex = q5
	goto ce
cf:
	m.StepsLeft = b - 1
	q7 = Fn3955(m, ex, af)
	a = m.M
	b = m.StepsLeft
	q8 = m.G1
	if q8 == 1 {
		w = ae
		x = a5
		y = ex
		z = aO
		A = ar
		B = as
		C = at
		D = au
		E = aw
		F = Z
		G = ax
		H = bt
		I = ay
		J = af
		K = az
		L = aA
		N = ag
		O = aB
		P = aC
		Q = aD
		R = aE
		S = aF
		T = aG
		U = aH
		V = 13
		goto a
	}
	kn = q7
	goto cg
ch:
	fF = 1
	fG = base.B2i32(Z == 10)
	if Z == 10 {
		aP = ae
		aQ = a5
		bu = fG
		bi = aO
		a6 = ar
		bj = as
		v = at
		bk = au
		aR = av
		aI = aw
		aS = Z
		a7 = ax
		aT = fF
		aU = ay
		aV = af
		ah = az
		aW = aA
		aX = ag
		ai = aB
		aj = aC
		aY = aD
		aZ = aE
		a0 = aF
		aJ = aG
		a1 = aH
		goto c
	}
	if int32(1)<<(uint(Z)%32)&131082 != 0 {
		goto ez
	}
	ko = 0
eA:
	if ko != 0 {
		eI = ae
		gg = a5
		gh = fG
		gi = aO
		gj = ar
		gk = as
		eJ = at
		gl = au
		gm = av
		gn = aw
		gp = Z
		gq = ax
		eK = fF
		gr = ay
		gs = af
		gt = az
		gu = aA
		gv = ag
		gw = aB
		gx = aC
		gy = aD
		gz = aE
		gA = aF
		gB = aG
		gC = aH
		goto v
	}
	ra = *(*int32)(unsafe.Add(a, uint32(ae+16)))
	rb = *(*int32)(unsafe.Add(a, uint32(ra+220)))
	cr = base.B2i32(Z != rb)
	fH = fG
	ey = fF
	goto ci
ez:
	ko = base.B2i32(uint32(Z) <= 17)
	goto eA
cj:
	kp = rc
	goto ck
cl:
	rd = m.G1
	if base.B2i32(rd == 0)|base.B2i32(av == 14) != 0 {
		goto eB
	}
	kz = Z
eC:
	eC = kz
	goto cm
eB:
	kq = 0
	re = m.G1
	if re == 2 {
		goto eD
	}
	ez = Z
	ks = kq
eE:
	rl = m.G1
	if rl == 2 {
		goto eF
	}
	fI = kq
eG:
	rs = m.G1
	if rs == 0 {
		goto eH
	}
	eA = ks
eI:
	rv = m.G1
	kt = 0
	if base.B2i32(rv == kt)|base.B2i32(fI == kt) != 0 {
		goto eJ
	}
	eB = eA
eK:
	ry = m.G1
	if base.B2i32(ry == 0)|base.B2i32(fI == 1) != 0 {
		goto eL
	}
eM:
	rA = m.G1
	if rA == 0 {
		goto eN
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	rK = m.G1
	if rK == 1 {
		w = ae
		x = cr
		y = fH
		z = aO
		A = ar
		B = as
		C = at
		D = au
		E = aw
		F = Z
		G = ax
		H = ey
		I = ay
		J = af
		K = az
		L = aA
		N = ag
		O = aB
		P = aC
		Q = aD
		R = aE
		S = aF
		T = aG
		U = aH
		V = 14
		goto a
	}
	kz = ky
	goto eC
eD:
	rf = m.G2
	rg = m.G2
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	*(*int32)(unsafe.Add(a, uint32(rf))) = rh - 8
	ri = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(ri)))
	rj = *(*int32)(unsafe.Add(a, uint32(kr)))
	rk = *(*int32)(unsafe.Add(a, uint32(kr)+4))
	ez = rj
	ks = rk
	goto eE
N:
	rB = m.G2
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	*(*int32)(unsafe.Add(a, uint32(rC))) = kw
	rD = m.G2
	rE = m.G2
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	*(*int32)(unsafe.Add(a, uint32(rD))) = rF + 4
	rG = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(rG)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = ez
	*(*int32)(unsafe.Add(a, uint32(kx)+4)) = kv
	rH = m.G2
	rI = m.G2
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(rH))) = rJ + 8
	ky = 0
	goto M
eF:
	rm = m.G2
	rn = m.G2
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(rm))) = ro - 4
	rp = m.G2
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	fI = rr
	goto eG
eH:
	rt = *(*int32)(unsafe.Add(a, uint32(ez+4)))
	m.StepsLeft = b - 1
	ru = Fn7493(m, rt)
	a = m.M
	b = m.StepsLeft
	eA = ru
	goto eI
eJ:
	m.StepsLeft = b - 1
	rw = Fn7506(m, eA)
	a = m.M
	b = m.StepsLeft
	rx = m.G1
	if rx == 1 {
		kv = eA
		kw = 0
		goto N
	}
	eB = rw
	goto eK
eL:
	m.StepsLeft = b - 1
	Fn7496(m, eB, ez)
	a = m.M
	b = m.StepsLeft
	ku = 1
	rz = m.G1
	if rz == ku {
		kv = eB
		kw = ku
		goto N
	}
	goto eM
eN:
	ky = eB
	goto M
cn:
	fJ = ae + 160
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(fJ))))
	kA = 1
	kB = base.B2i32(uint32(kA) < uint32(fK&3-kA))
	if kB == 0 {
		goto eO
	}
	kD = kB
eP:
	fL = kD
	fM = fJ
	fN = fK
	goto co
eO:
	kC = fK & 252
	*(*uint8)(unsafe.Add(a, uint32(fJ))) = uint8(kC)
	kD = kC
	goto eP
cp:
	rN = m.G1
	if rN == 2 {
		goto eQ
	}
	fO = eC
eR:
	rU = m.G1
	rV = m.G1
	if rV == 2 {
		goto eS
	}
	kE = 0
eT:
	if base.B2i32(rU == 0)|base.B2i32(kE == 0) != 0 {
		goto eU
	}
eV:
	r3 = m.G1
	if r3 == 0 {
		goto eW
	}
eX:
	se = m.G1
	if se == 1 {
		w = fL
		x = cr
		y = fM
		z = fN
		A = ar
		B = as
		C = at
		D = au
		E = aw
		F = eC
		G = ax
		H = ey
		I = ay
		J = af
		K = az
		L = aA
		N = ag
		O = aB
		P = aC
		Q = aD
		R = aE
		S = aF
		T = aG
		U = aH
		V = 15
		goto a
	}
	goto cq
eQ:
	rO = m.G2
	rP = m.G2
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	*(*int32)(unsafe.Add(a, uint32(rO))) = rQ - 4
	rR = m.G2
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	fO = rT
	goto eR
eY:
	r4 = m.G2
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	*(*int32)(unsafe.Add(a, uint32(r5))) = 0
	r6 = m.G2
	r7 = m.G2
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	kF = 4
	*(*int32)(unsafe.Add(a, uint32(r6))) = r8 + kF
	r9 = m.G2
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	*(*int32)(unsafe.Add(a, uint32(sa))) = fO
	sb = m.G2
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	*(*int32)(unsafe.Add(a, uint32(sb))) = sd + kF
	goto eX
eS:
	rW = m.G2
	rX = m.G2
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	*(*int32)(unsafe.Add(a, uint32(rW))) = rY - 4
	rZ = m.G2
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)))
	kE = r1
	goto eT
eU:
	m.StepsLeft = b - 1
	Fn5154(m, fO, 6, 10)
	a = m.M
	b = m.StepsLeft
	r2 = m.G1
	if r2 == 1 {
		goto eY
	}
	goto eV
eW:
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	if ah&16 != 0 {
		eI = aP
		gg = aQ
		gh = bu
		gi = bi
		gj = a6
		gk = bj
		eJ = v
		gl = bk
		gm = aR
		gn = aI
		gp = aS
		gq = a7
		eK = aT
		gr = aU
		gs = aV
		gt = ah
		gu = aW
		gv = aX
		gw = ai
		gx = aj
		gy = aY
		gz = aZ
		gA = a0
		gB = aJ
		gC = a1
		goto v
	}
	eD = base.B2i32(ah&1 == 0)
	goto ct
cu:
	if eD != 0 {
		gb = eD
		k1 = bi
		gc = a6
		gd = bj
		ge = bk
		gf = a7
		goto cD
	}
	si = *(*int32)(unsafe.Add(a, _consts[60]))
	kG = si * 1000
	fP = int32(*(*int8)(unsafe.Add(a, uint32(aJ))))
	fQ = 0
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if sj&3 == fQ {
		goto eZ
	}
e0:
	if fQ < fP {
		goto e1
	}
	kH = int32(uint32(kG) >> (uint(fQ-fP) % 32))
e2:
	kI = *(*int32)(unsafe.Add(a, uint32(ai)))
	sl = *(*int32)(unsafe.Add(a, uint32(kI+28)))
	kJ = *(*int32)(unsafe.Add(a, uint32(sl+12)))
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(kJ+22))))
	cs = kH
	ct = kI
	cu = kJ
	eE = base.B2i32(sm&32 == 0)
	goto cv
eZ:
	sk = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = sk + 10000
	goto e0
e1:
	kH = kG << (uint(fP) % 32)
	goto e2
cw:
	if eE != 0 {
		fU = ct
		fV = a6
		fW = eE
		fX = a7
		goto cA
	}
	fR = *(*int32)(unsafe.Add(a, uint32(ct+8)))
	kK = *(*int32)(unsafe.Add(a, uint32(fR+12)))
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = 10
	*(*int64)(unsafe.Add(a, uint32(v)+28)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(v)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = kK
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = fR
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ct
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = 0
	eF = v + 4
	fS = fR
	eG = cu + 16
	fT = kK
	goto cx
cy:
	m.StepsLeft = b - 1
	Fn11358(m, eF, eG, 0)
	a = m.M
	b = m.StepsLeft
	sp = m.G1
	if sp == 1 {
		w = aP
		x = aQ
		y = cs
		z = eF
		A = fS
		B = cu
		C = v
		D = eG
		E = aI
		F = aS
		G = fT
		H = aT
		I = aU
		J = aV
		K = ah
		L = aW
		N = aX
		O = ai
		P = aj
		Q = aY
		R = aZ
		S = a0
		T = aJ
		U = a1
		V = 16
		goto a
	}
	goto cz
cB:
	cv = 0
	sr = m.G1
	if sr == 2 {
		goto e3
	}
	fY = cs
	kL = cv
	fZ = cv
	kM = cv
	f0 = cv
e4:
	sB = m.G1
	if sB == 2 {
		goto e5
	}
	kN = cv
e6:
	sI = m.G1
	if sI == 0 {
		goto e7
	}
	f6 = kL
	kR = fZ
	eH = kM
	kS = f0
e8:
	sM = m.G1
	if sM == 0 {
		goto e9
	}
	cy = fY
	f8 = f6
	f9 = kR
	ga = kS
fa:
	sO = m.G1
	kX = 0
	if base.B2i32(sO == kX)|base.B2i32(kN == kX) != 0 {
		goto fb
	}
fc:
	sR = m.G1
	if sR == 0 {
		goto fd
	}
i:
	sX = m.G1
	if sX == 0 {
		goto fe
	}
O:
	s7 = m.G1
	if s7 == 1 {
		w = aP
		x = aQ
		y = cs
		z = fU
		A = fV
		B = cu
		C = v
		D = fW
		E = aI
		F = aS
		G = fX
		H = aT
		I = aU
		J = aV
		K = ah
		L = aW
		N = aX
		O = ai
		P = aj
		Q = aY
		R = aZ
		S = a0
		T = aJ
		U = a1
		V = 17
		goto a
	}
	goto cC
e3:
	ss = m.G2
	st = m.G2
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	*(*int32)(unsafe.Add(a, uint32(ss))) = su - 20
	sv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(sv)))
	sw = *(*int32)(unsafe.Add(a, uint32(cw)))
	sx = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	sy = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	sz = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	sA = *(*int32)(unsafe.Add(a, uint32(cw)+16))
	fY = sw
	kL = sx
	fZ = sA
	kM = sy
	f0 = sz
	goto e4
ff:
	sY = m.G2
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	*(*int32)(unsafe.Add(a, uint32(sZ))) = 0
	s0 = m.G2
	s1 = m.G2
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	*(*int32)(unsafe.Add(a, uint32(s0))) = s2 + 4
	s3 = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(s3)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cy
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = f8
	*(*int32)(unsafe.Add(a, uint32(cz)+8)) = eH
	*(*int32)(unsafe.Add(a, uint32(cz)+12)) = ga
	*(*int32)(unsafe.Add(a, uint32(cz)+16)) = f9
	s4 = m.G2
	s5 = m.G2
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	*(*int32)(unsafe.Add(a, uint32(s4))) = s6 + 20
	goto O
e5:
	sC = m.G2
	sD = m.G2
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	*(*int32)(unsafe.Add(a, uint32(sC))) = sE - 4
	sF = m.G2
	sG = *(*int32)(unsafe.Add(a, uint32(sF)))
	sH = *(*int32)(unsafe.Add(a, uint32(sG)))
	kN = sH
	goto e6
e7:
	sJ = m.G0
	f1 = sJ - 16
	m.G0 = f1
	kO = *(*int32)(unsafe.Add(a, _consts[8]))
	if kO != 0 {
		f3 = kO
		f4 = fZ
		f5 = f0
		goto P
	}
	m.StepsLeft = b - 1
	kP = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f1)+8)) = kP
	f2 = 0
	cx = *(*int32)(unsafe.Add(a, uint32(kP+28)))
	kQ = base.B2i32(cx == f2)
	if cx == f2 {
		f3 = f2
		f4 = cx
		f5 = kQ
		goto P
	}
	sK = *(*int32)(unsafe.Add(a, uint32(cx+12)))
	f3 = sK
	f4 = cx
	f5 = kQ
P:
	m.StepsLeft = b - 1
	sL = Fn8245(m, f3)
	a = m.M
	b = m.StepsLeft
	f6 = base.B2i32(sL == 1)
	kR = f4
	eH = f1
	kS = f5
	goto e8
e9:
	if f6 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	kT = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(eH)+12)) = kT
	f7 = *(*int32)(unsafe.Add(a, uint32(kT+28)))
	kU = f7 + 164
	sN = *(*int32)(unsafe.Add(a, uint32(kU)))
	if uint32(sN) < uint32(fY) {
		goto i
	}
	kV = f7 + 24
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[61]))) = 0
	cy = kV
	f8 = f7
	f9 = kU
	ga = kW + 112
	goto fa
fb:
	m.StepsLeft = b - 1
	sP = Fn12267(m, ga)
	a = m.M
	b = m.StepsLeft
	sQ = m.G1
	if sQ == 1 {
		goto ff
	}
	goto fc
fd:
	sS = *(*int32)(unsafe.Add(a, uint32(cy)))
	m.StepsLeft = b - 1
	Fn10064(m, sS+104)
	a = m.M
	b = m.StepsLeft
	kY = 0
	*(*int32)(unsafe.Add(a, uint32(f9))) = kY
	kZ = *(*int32)(unsafe.Add(a, uint32(f8+12)))
	sT = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(kZ+228))) = sT
	sU = *(*int32)(unsafe.Add(a, uint32(kZ+244)))
	if sU == kY {
		goto i
	}
	sV = *(*int32)(unsafe.Add(a, uint32(cy)))
	k0 = sV + 16
	sW = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = sW | 4
	goto i
fe:
	m.G0 = eH + 16
	goto O
cE:
	s9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	ac = aP
	g = aQ
	hj = gb
	cA = s9
	hk = gc
	hl = gd
	c = v
	hm = ge
	n = aR
	d = aI
	ak = aS
	hn = gf
	bl = aT
	al = aU
	am = aV
	ho = ah
	e = aW
	h = aX
	o = ai
	p = aj
	an = aY
	ao = aZ
	j = a0
	q = aJ
	k = a1
	goto Z
cF:
	tb = m.G1
	if tb == 2 {
		goto fg
	}
	bJ = eI
fh:
	ti = m.G1
	if ti == 2 {
		goto fi
	}
	gD = 0
fj:
	tp = m.G1
	k2 = 0
	if base.B2i32(tp == k2)|base.B2i32(gD == k2) != 0 {
		goto fk
	}
fl:
	tr = m.G1
	if tr == 0 {
		goto fm
	}
	gE = bJ
fn:
	tu = m.G1
	if base.B2i32(tu == 0)|base.B2i32(gD == 1) != 0 {
		goto fo
	}
fp:
	tw = m.G1
	if tw == 0 {
		goto fq
	}
fr:
	tH = m.G1
	if tH == 1 {
		w = eI
		x = gg
		y = gh
		z = gi
		A = gj
		B = gk
		C = eJ
		D = gl
		E = gn
		F = gp
		G = gq
		H = eK
		I = gr
		J = gs
		K = gt
		L = gu
		N = gv
		O = gw
		P = gx
		Q = gy
		R = gz
		S = gA
		T = gB
		U = gC
		V = 18
		goto a
	}
	goto cG
fg:
	tc = m.G2
	td = m.G2
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	*(*int32)(unsafe.Add(a, uint32(tc))) = te - 4
	tf = m.G2
	tg = *(*int32)(unsafe.Add(a, uint32(tf)))
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	bJ = th
	goto fh
Q:
	tx = m.G2
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	*(*int32)(unsafe.Add(a, uint32(ty))) = k7
	tz = m.G2
	tA = m.G2
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	k8 = 4
	*(*int32)(unsafe.Add(a, uint32(tz))) = tB + k8
	tC = m.G2
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	*(*int32)(unsafe.Add(a, uint32(tD))) = k6
	tE = m.G2
	tF = m.G2
	tG = *(*int32)(unsafe.Add(a, uint32(tF)))
	*(*int32)(unsafe.Add(a, uint32(tE))) = tG + k8
	goto fr
fi:
	tj = m.G2
	tk = m.G2
	tl = *(*int32)(unsafe.Add(a, uint32(tk)))
	*(*int32)(unsafe.Add(a, uint32(tj))) = tl - 4
	tm = m.G2
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	gD = to
	goto fj
fk:
	m.StepsLeft = b - 1
	Fn10081(m, bJ)
	a = m.M
	b = m.StepsLeft
	tq = m.G1
	if tq == 1 {
		k6 = bJ
		k7 = 0
		goto Q
	}
	goto fl
fm:
	k3 = bJ + 160
	ts = int32(*(*uint8)(unsafe.Add(a, uint32(k3))))
	tt = ts&236 | 16
	*(*uint8)(unsafe.Add(a, uint32(k3))) = uint8(tt)
	k4 = *(*int32)(unsafe.Add(a, uint32(bJ+24)))
	*(*int32)(unsafe.Add(a, uint32(k4+76))) = 17
	gE = k4
	goto fn
fo:
	m.StepsLeft = b - 1
	Fn10053(m, gE, 8)
	a = m.M
	b = m.StepsLeft
	k5 = 1
	tv = m.G1
	if tv == k5 {
		k6 = gE
		k7 = k5
		goto Q
	}
	goto fp
fq:
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	m.G0 = gF + 48
	m.StepsLeft = b
	return gG
}
func Fn10334(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, gJ, gK, gL, gM, gN, B, gO, gP, gQ, gR, gS, gT, gU, gV, gW int32
	var gX, gY, aO, d, dF, dG, dH, aP, cv, ak, al, am, an, gZ, g0, g1 int32
	var g2, g3, g4, g5, e, g6, g7, dI, dJ, be, bf, c, g8, bg, dK, dL int32
	var dM, dN, bh, bi, bj, g9, dO, cw, ha, hb, hc, hd, he, cx, hf, hg int32
	var hh, aQ, dP, dQ, hi, hj, hk, hl, hm, hn, ho, dR, hp, dS, hq, bk int32
	var bl, hr, dT, cy, hs, ht, ao, hu, cz, dU, hv, dV, dW, hw, hx, hy int32
	var hz, hA, hB, cA, hC, hD, hE, dX, hF, cB, hG, J, dY, av, hH, bm int32
	var hI, dZ, d0, d1, bn, hJ, hK, d2, hL, cC, hM, bo, aR, hN, bp, hO int32
	var d3, hP, hQ, d4, aS, bq, u, hR, br, aT, hS, hT, hU, d5, aU, bs int32
	var hV, hW, hX, hY, d6, K, hZ, bt, d7, d8, d9, h0, h1, h2, cD, ea int32
	var eb, ec, ed, cE, ee, h3, h4, ef, h5, h6, cF, cG, cH, aV, bu, bv int32
	var cI, r, s, h7, eg, eh, h8, cJ, h9, ia, ib, ic, id, cK, ie, ig int32
	var ih, aW, ei, ej, ii, ij, ik, il, im, in, io, ek, ip, el, iq, bw int32
	var bx, ir, em, cL, is, it, ap, iu, cM, en, iv, eo, ep, iw, ix, iy int32
	var iz, iA, iB, cN, iC, iD, iE, eq, iF, er, es, aa, iG, et, aw, by int32
	var aX, t, iH, eu, ev, ew, bz, iI, ex, iJ, iK, iL, iM, iN, cO, iO int32
	var ey, iP, iQ, iR, iS, iT, iU, iV, ez, iW, eA, iX, bA, iY, eB, eC int32
	var iZ, i0, T, i1, eD, eE, eF, i2, eG, i3, i4, i5, i6, i7, i8, i9 int32
	var cP, ja, jb, jc, cQ, jd, cR, je, eH, L, jf, bB, jg, eI, eJ, eK int32
	var bC, jh, ji, jj, cS, jk, bD, ax, jl, bE, jm, eL, jn, jo, eM, bF int32
	var E, jp, ay, bG, jq, eN, cT, eO, eP, eQ, eR, bH, bI, jr, cU, js int32
	var jt, ju, jv, jw, cV, jx, jy, jz, aY, eS, eT, jA, jB, jC, jD, jE int32
	var jF, jG, eU, jH, eV, jI, bJ, bK, jJ, eW, cW, jK, jL, aq, jM, cX int32
	var eX, jN, eY, eZ, jO, jP, jQ, jR, jS, jT, cY, jU, jV, jW, e0, jX int32
	var cZ, jY, N, e1, jZ, bL, j0, e2, e3, e4, bM, j1, j2, j3, c0, j4 int32
	var az, bN, j5, bO, j6, e5, j7, j8, e6, O, ab, j9, e7, bP, aA, ka int32
	var e8, e9, fa, bQ, kb, fb, kc, kd, ke, kf, kg, c1, kh, fc, ki, kj int32
	var kk, kl, km, kn, ko, fd, kp, fe, kq, bR, kr, ff, fg, ks, kt, U int32
	var ku, fh, fi, fj, kv, fk, kw, kx, ky, kz, kA, kB, kC, c2, kD, kE int32
	var kF, c3, kG, c4, kH, fl, P, kI, bS, kJ, fm, fn, fo, bT, kK, kL int32
	var kM, c5, kN, bU, aB, kO, bV, kP, fp, kQ, kR, fq, bW, F, kS, fr int32
	var bX, w, kT, fs, c6, c7, ft, fu, fv, fw, bY, bZ, b0, kU, c8, kV int32
	var kW, kX, kY, kZ, c9, k0, k1, k2, aZ, fx, fy, k3, k4, k5, k6, k7 int32
	var k8, k9, fz, la, fA, lb, b1, b2, lc, fB, da, ld, le, ar, lf, db int32
	var fC, lg, fD, fE, lh, li, lj, lk, ll, lm, dc, ln, lo, lp, fF, lq int32
	var dd, lr, Q, fG, a0, ls, b3, lt, fH, fI, fJ, b4, lu, lv, lw, de int32
	var lx, aC, b5, ly, b6, lz, fK, lA, lB, fL, x, b7, b8, lC, b9, aD int32
	var C, lD, lE, lF, df, lG, lH, fM, lI, lJ, y, fN, fO, lK, fP, fQ int32
	var fR, z, dg, lL, dh, lM, lN, lO, lP, lQ, di, lR, lS, lT, ca, aE int32
	var fS, lU, lV, lW, lX, lY, lZ, l2, fT, l3, l4, fU, aF, l5, fV, l6 int32
	var l7, ac, l8, fW, fX, l9, ma, dj, fY, cb, dk, a1, dl, fZ, f0, mb int32
	var dm, mc, f1, dn, md, me, mf, mg, mh, mi, do, mj, mk, ml, f2, mm int32
	var cc, mn, mo, cd, mp, f3, mq, mr, G, ms, f4, f5, mt, f6, R, V int32
	var W, mu, a2, a3, v, mv, ce, cf, cg, mw, mx, my, a4, ch, ci, mz int32
	var mA, mB, aG, aH, mC, mD, mE, f7, dp, H, mF, mG, mH, f8, mI, ad int32
	var f9, ga, cj, A, mJ, gb, gc, gd, dq, mK, dr, mL, mM, mN, mO, mP int32
	var ds, mQ, mR, mS, ck, aI, ge, mT, mU, mV, mW, mX, mY, mZ, gf, m0 int32
	var m1, gg, aJ, m2, gh, m3, m4, ae, m5, gi, gj, m6, m7, dt, gk, cl int32
	var du, a5, dv, gl, gm, m8, dw, m9, gn, dx, na, nb, nc, nd, ne, nf int32
	var dy, ng, nh, ni, gp, nj, cm, nk, nl, cn, nm, gq, nn, no, af, np int32
	var gr, gs, nq, gt, dz, gu, a6, a7, nr, aK, aL, aM, ns, dA, dB, nt int32
	var nu, nv, f, g, h, i, j, k, l, n, o, p, nw, nx, ny, nz int32
	var nA, nB, D, nC, nD, nE int32
	var nF, X, co, a8, nG, nH, as, gv, gw, ag, a9, ah, cp, ba, nI, nJ int64
	var at, gx, gy, ai, bb, au, gz, dC, Y, bc, cq, gA, cr, gB, Z, gC int64
	var aj, gD, gE, gF, dD, nK, gG, S, cs, ct, gH, cu, gI, dE, bd, aN int64
	var nL, nM, nN, q int64
	I = 0
	gJ = m.G1
	if gJ == 2 {
		goto E
	}
	aO = l0
	d = l1
	dF = I
	dG = I
	dH = I
	aP = I
	cv = I
	X = 0
	ak = I
	al = I
	am = I
	an = I
F:
	gZ = m.G1
	if gZ == 2 {
		goto G
	}
	e = I
H:
	g6 = m.G1
	if g6 == 0 {
		goto I
	}
	be = dF
	bf = dG
	c = dH
J:
	g8 = m.G1
	if g8 == 0 {
		goto K
	}
	bh = be
	bi = bf
	bj = cv
L:
	g9 = m.G1
	dO = 0
	if base.B2i32(g9 == dO)|base.B2i32(e == dO) != 0 {
		goto M
	}
	cB = bj
N:
	hG = m.G1
	if hG == 0 {
		aS = bh
		bq = bi
		u = cB
		goto f
	}
	J = bh
	dY = bi
	av = cB
O:
	hH = m.G1
	if hH != 0 {
		goto P
	}
	bm = base.B2i32(J == 0)
Q:
	hI = m.G1
	if hI == 0 {
		goto R
	}
	bn = bm
S:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(e == 1) != 0 {
		goto T
	}
	cC = av
U:
	hM = m.G1
	if hM == 0 {
		aS = J
		bq = bn
		u = cC
		goto f
	}
	bo = bn
	aR = cC
g:
	hN = m.G1
	if hN == 0 {
		goto V
	}
	bp = bo
W:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(e == 2) != 0 {
		goto X
	}
	d4 = aR
Y:
	aS = J
	bq = bp
	u = d4
f:
	hR = m.G1
	if hR == 0 {
		goto Z
	}
	br = bq
	aT = aP
aa:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(e == 3) != 0 {
		goto ab
	}
ac:
	hU = m.G1
	if hU == 0 {
		goto ad
	}
	aU = aS
	bs = br
ae:
	hV = m.G1
	if hV|bs == 0 {
		K = aU >> 1
		goto af
	}
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(e == 4) != 0 {
		goto ag
	}
	d6 = aU
ah:
	K = d6
af:
	hZ = m.G1
	if hZ == 0 {
		goto ai
	}
	cH = K
	aV = bs
	bu = aT
	bv = ak
	cI = al
	r = am
	s = an
aj:
	h7 = m.G1
	if h7|bu == 0 {
		goto ak
	}
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(e == 5) != 0 {
		goto al
	}
	er = cH
am:
	es = aV
	aa = er
an:
	iG = m.G1
	if iG == 0 {
		goto ao
	}
	aw = es
	by = bu
	aX = bv
	t = cI
ap:
	iH = m.G1
	if iH == 0 {
		goto aq
	}
	bz = by
	a8 = X
ar:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(e == 6) != 0 {
		goto as
	}
	cR = aX
at:
	je = m.G1
	if je == 0 {
		bF = bz
		ah = a8
		E = cR
		goto h
	}
	eH = bz
	a9 = a8
	L = cR
au:
	jf = m.G1
	if jf != 0 {
		goto av
	}
	bB = base.B2i32(L == 0)
aw:
	jg = m.G1
	if jg == 0 {
		goto ax
	}
	bC = bB
ay:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(e == 7) != 0 {
		goto az
	}
	cS = L
aA:
	jk = m.G1
	if jk == 0 {
		bF = bC
		ah = a9
		E = cS
		goto h
	}
	bD = bC
	ax = cS
i:
	jl = m.G1
	if jl == 0 {
		goto aB
	}
	bE = bD
aC:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(e == 8) != 0 {
		goto aD
	}
	eM = ax
aE:
	bF = bE
	ah = a9
	E = eM
h:
	jp = m.G1
	if jp == 0 {
		goto aF
	}
	ay = aw
	bG = bF
aG:
	jq = m.G1
	if jq == 0 {
		goto aH
	}
	bH = aa
	bI = bG
aI:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(e == 9) != 0 {
		goto aJ
	}
	cZ = bH
aK:
	jY = m.G1
	if jY == 0 {
		O = cZ
		ab = bI
		goto j
	}
	N = cZ
	e1 = bI
aL:
	jZ = m.G1
	if jZ != 0 {
		goto aM
	}
	bL = base.B2i32(N == 0)
aN:
	j0 = m.G1
	if j0 == 0 {
		goto aO
	}
	bM = bL
aP:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(e == 10) != 0 {
		goto aQ
	}
	c0 = N
aR:
	j4 = m.G1
	if j4 == 0 {
		O = c0
		ab = bM
		goto j
	}
	az = c0
	bN = bM
k:
	j5 = m.G1
	if j5 == 0 {
		goto aS
	}
	bO = bN
aT:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(e == 11) != 0 {
		goto aU
	}
	e6 = az
aV:
	O = e6
	ab = bO
j:
	j9 = m.G1
	if j9 == 0 {
		goto aW
	}
	bP = ay
	aA = E
aX:
	ka = m.G1
	if ka == 0 {
		goto aY
	}
	bQ = bP
	ba = ah
aZ:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(e == 12) != 0 {
		goto a0
	}
	c4 = u
a1:
	kH = m.G1
	if kH == 0 {
		bW = bQ
		F = c4
		au = ba
		goto l
	}
	fl = bQ
	P = c4
	bb = ba
a2:
	kI = m.G1
	if kI != 0 {
		goto a3
	}
	bS = base.B2i32(P == 0)
a4:
	kJ = m.G1
	if kJ == 0 {
		goto a5
	}
	bT = bS
a6:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(e == 13) != 0 {
		goto a7
	}
	c5 = P
a8:
	kN = m.G1
	if kN == 0 {
		bW = bT
		F = c5
		au = bb
		goto l
	}
	bU = bT
	aB = c5
m:
	kO = m.G1
	if kO == 0 {
		goto a9
	}
	bV = bU
ba:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(e == 14) != 0 {
		goto bb
	}
	fq = aB
bc:
	bW = bV
	F = fq
	au = bb
l:
	kS = m.G1
	if kS == 0 {
		goto bd
	}
	bX = bW
	w = aA
be:
	kT = m.G1
	if kT == 0 {
		goto bf
	}
	bY = O
	bZ = bX
	b0 = ab
bg:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(e == 15) != 0 {
		goto bh
	}
	dd = bY
bi:
	lr = m.G1
	if lr == 0 {
		x = dd
		b7 = bZ
		b8 = b0
		goto n
	}
	Q = dd
	fG = bZ
	a0 = b0
bj:
	ls = m.G1
	if ls != 0 {
		goto bk
	}
	b3 = base.B2i32(Q == 0)
bl:
	lt = m.G1
	if lt == 0 {
		goto bm
	}
	b4 = b3
bn:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(e == 16) != 0 {
		goto bo
	}
	de = Q
bp:
	lx = m.G1
	if lx == 0 {
		x = de
		b7 = b4
		b8 = a0
		goto n
	}
	aC = de
	b5 = b4
o:
	ly = m.G1
	if ly == 0 {
		goto bq
	}
	b6 = b5
br:
	lz = m.G1
	if base.B2i32(lz == 0)|base.B2i32(e == 17) != 0 {
		goto bs
	}
	fL = aC
bt:
	x = fL
	b7 = b6
	b8 = a0
n:
	lC = m.G1
	if lC == 0 {
		goto bu
	}
	b9 = b7
	aD = b8
	C = F
	Y = au
bv:
	lD = m.G1
	if base.B2i32(lD == 0)|base.B2i32(e == 18) != 0 {
		goto bw
	}
bx:
	lF = m.G1
	if lF != 0 {
		goto by
	}
	df = base.B2i32(x == 0)
bz:
	lG = m.G1
	if lG == 0 {
		goto bA
	}
	z = x
	dg = df
bB:
	lL = m.G1
	if base.B2i32(lL == 0)|base.B2i32(e == 19) != 0 {
		goto bC
	}
	cc = dg
bD:
	mn = m.G1
	if mn == 0 {
		goto bE
	}
	cd = cc
	bc = Y
bF:
	mp = m.G1
	if base.B2i32(mp == 0)|base.B2i32(e == 20) != 0 {
		goto bG
	}
	G = C
bH:
	ms = m.G1
	if ms == 0 {
		goto bI
	}
	R = z
	V = cd
	W = G
	Z = bc
b:
	mu = m.G1
	if mu != 0 {
		goto bJ
	}
	gC = base.I64_extend_i32_u(R)
bK:
	a2 = R
	a3 = V
	v = W
	aj = gC
d:
	mv = m.G1
	if mv == 0 {
		goto bL
	}
	ce = a2
	cf = a3
	cg = aD
bM:
	mw = m.G1
	if base.B2i32(mw == 0)|base.B2i32(e == 21) != 0 {
		goto bN
	}
bO:
	my = m.G1
	if my == 0 {
		goto bP
	}
	a4 = ce
	ch = cf
	ci = cg
	dD = aj
bQ:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(e == 22) != 0 {
		goto bR
	}
bS:
	mB = m.G1
	if mB == 0 {
		goto bT
	}
	aG = ch
	aH = ci
	S = dD
bU:
	mC = m.G1
	if base.B2i32(mC == 0)|base.B2i32(e == 23) != 0 {
		goto bV
	}
bW:
	mE = m.G1
	if mE == 0 {
		goto bX
	}
	dp = d
	H = a4
bY:
	mF = m.G1
	if mF == 0 {
		goto bZ
	}
	cj = dp
	A = H
b0:
	mJ = m.G1
	if mJ == 0 {
		goto b1
	}
	dq = cj
b2:
	mK = m.G1
	if base.B2i32(mK == 0)|base.B2i32(e == 24) != 0 {
		goto b3
	}
	cm = dq
b4:
	nk = m.G1
	if nk == 0 {
		goto b5
	}
	cn = cm
	cs = S
b6:
	nm = m.G1
	if base.B2i32(nm == 0)|base.B2i32(e == 25) != 0 {
		goto b7
	}
	af = v
b8:
	np = m.G1
	if np == 0 {
		goto b9
	}
	a6 = cn
	a7 = af
	bd = cs
e:
	nr = m.G1
	if nr == 0 {
		goto ca
	}
cb:
	aK = a6
	aL = A
	aM = a7
	aN = bd
c:
	ns = m.G1
	if ns == 0 {
		goto cc
	}
	dA = aK
	dB = aG
cd:
	nt = m.G1
	if base.B2i32(nt == 0)|base.B2i32(e == 26) != 0 {
		goto ce
	}
cf:
	nv = m.G1
	if nv == 0 {
		goto cg
	}
ch:
	m.StepsLeft = b
	return
E:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 52
	gN = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(B)))
	gP = *(*int32)(unsafe.Add(a, uint32(B)+8))
	gQ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	gR = *(*int32)(unsafe.Add(a, uint32(B)+16))
	gS = *(*int32)(unsafe.Add(a, uint32(B)+20))
	gT = *(*int32)(unsafe.Add(a, uint32(B)+24))
	nF = *(*int64)(unsafe.Add(a, uint32(B)+28))
	gU = *(*int32)(unsafe.Add(a, uint32(B)+36))
	gV = *(*int32)(unsafe.Add(a, uint32(B)+40))
	gW = *(*int32)(unsafe.Add(a, uint32(B)+44))
	gX = *(*int32)(unsafe.Add(a, uint32(B)+48))
	gY = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aO = gO
	d = gY
	dF = gQ
	dG = gP
	dH = gR
	aP = gS
	cv = gT
	X = nF
	ak = gU
	al = gV
	am = gW
	an = gX
	goto F
a:
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = p
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA + 4
	nB = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aO
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(D)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+48)) = o
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE + 52
	m.StepsLeft = b
	return
G:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	e = g5
	goto H
I:
	g7 = m.G0
	dI = g7 - 224
	m.G0 = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(d)))
	be = dJ
	bf = base.B2i32(dJ&1 == 0)
	c = dI
	goto J
K:
	if bf != 0 {
		J = be
		dY = bf
		av = cv
		goto O
	}
	bg = be >> 1
	dK = bg - 1900
	dL = base.B2i32(bg < -1073739924)
	if dL != 0 {
		bh = bg
		bi = dL
		bj = dK
		goto L
	}
	dM = 1
	dN = dK << (uint(dM) % 32)
	aS = bg
	bq = dN
	u = dN | dM
	goto f
M:
	cw = 0
	ha = m.G1
	if ha == 2 {
		goto ci
	}
	aQ = bj
	dP = cw
	dQ = cw
cj:
	hi = m.G1
	if hi == 2 {
		goto ck
	}
	dR = cw
cl:
	hp = m.G1
	if hp == 0 {
		goto cm
	}
	bk = dP
	bl = dQ
cn:
	hr = m.G1
	dT = 0
	if base.B2i32(hr == dT)|base.B2i32(dR == dT) != 0 {
		goto co
	}
	ao = bk
cp:
	hu = m.G1
	if hu == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	hF = m.G1
	if hF == 1 {
		f = d
		g = bh
		h = bi
		i = aP
		j = bj
		q = X
		k = ak
		l = al
		n = am
		o = an
		p = 0
		goto a
	}
	cB = dX
	goto N
ci:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 12
	he = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(he)))
	hf = *(*int32)(unsafe.Add(a, uint32(cx)))
	hg = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	aQ = hf
	dP = hg
	dQ = hh
	goto cj
cr:
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = 0
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 4
	hB = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = aQ
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(cA)+8)) = bl
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 12
	dX = 0
	goto u
ck:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 4
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	dR = ho
	goto cl
cm:
	dS = aQ >> 31
	hq = *(*int32)(unsafe.Add(a, _consts[54]))
	bk = hq
	bl = dS ^ aQ - dS
	goto cn
co:
	cy = 1
	m.StepsLeft = b - 1
	hs = Fn4097(m, bk, cy, cy)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == cy {
		goto cr
	}
	ao = hs
	goto cp
cq:
	cz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if cz&16384 != 0 {
		goto cs
	}
	hv = *(*int32)(unsafe.Add(a, uint32(ao+16)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = bl
	dV = cz
	dW = 1
ct:
	*(*int32)(unsafe.Add(a, uint32(ao+12))) = dW
	if aQ < 0 {
		goto cu
	}
cv:
	dX = ao
	goto u
cs:
	dU = cz&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(ao))) = dU
	dV = dU
	dW = bl
	goto ct
cu:
	*(*int32)(unsafe.Add(a, uint32(ao))) = dV & -8193
	goto cv
P:
	bm = dY
	goto Q
R:
	if bm != 0 {
		bo = bm
		aR = av
		goto g
	}
	dZ = J & 2
	if dZ != 0 {
		bo = dZ
		aR = av
		goto g
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(J)))
	d1 = base.B2i32(d0&31 != 10)
	if d0&31 != 10 {
		bo = d1
		aR = av
		goto g
	}
	bn = d1
	goto S
T:
	m.StepsLeft = b - 1
	hK = Fn4176(m, J, 3801)
	a = m.M
	b = m.StepsLeft
	d2 = 1
	hL = m.G1
	if hL == d2 {
		f = d
		g = J
		h = bn
		i = aP
		j = av
		q = X
		k = ak
		l = al
		n = am
		o = an
		p = d2
		goto a
	}
	cC = hK
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 3801
	bp = c + 144
	goto W
X:
	d3 = 1
	m.StepsLeft = b - 1
	hP = Fn10737(m, J, 45, d3, bp)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == d3 {
		f = d
		g = J
		h = bp
		i = aP
		j = aR
		q = X
		k = ak
		l = al
		n = am
		o = an
		p = 2
		goto a
	}
	d4 = hP
	goto Y
Z:
	br = c + 204
	aT = c + 200
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn10313(m, u, 801, br, aT)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		f = d
		g = aS
		h = br
		i = aT
		j = u
		q = X
		k = ak
		l = al
		n = am
		o = an
		p = 3
		goto a
	}
	goto ac
ad:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+200))
	aU = d5
	bs = base.B2i32(d5&1 == 0)
	goto ae
ag:
	m.StepsLeft = b - 1
	hX = Fn7322(m, aU)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		f = d
		g = aU
		h = bs
		i = aT
		j = u
		q = X
		k = ak
		l = al
		n = am
		o = an
		p = 4
		goto a
	}
	d6 = hX
	goto ah
ai:
	bt = *(*int32)(unsafe.Add(a, uint32(d+16)))
	d7 = 2
	d8 = K - 69
	if d8 < 0 {
		goto cw
	}
	d9 = int32(uint32(d8) >> (uint(d7) % 32))
cx:
	h0 = int32(*(*uint16)(unsafe.Add(a, uint32(d+20))))
	if K < 0 {
		goto cy
	}
	h2 = base.I32_rem_u_s(K, int32(400))
	cD = h2
cz:
	if cD&3 != 0 {
		cE = 19478784
		goto v
	}
	ea = cD + 1900
	eb = 100
	ec = base.I32_div_u_s(ea, eb)
	if ea != ec*eb {
		cE = 19478752
		goto v
	}
	if ec&3 != 0 {
		goto cA
	}
	ed = 19478752
cB:
	cE = ed
v:
	ee = 1
	h3 = int32(*(*int16)(unsafe.Add(a, uint32(cE+int32(uint32(bt)>>9)&15<<(uint(ee)%32)-2))))
	h4 = base.I32_div_s(K+299, int32(400))
	ef = K - ee
	if ef < 0 {
		goto cC
	}
	h6 = base.I32_div_u_s(ef, int32(100))
	cF = h6
cD:
	cG = h3 + (d9 + (int32(uint32(bt)>>13)&31 + h4)) - cF
	cH = cG
	aV = cG - 25550
	bu = base.B2i32(cG+1073716274 < 0)
	bv = int32(uint32(bt)>>18) & 31 * 3600
	cI = cF
	r = h0
	s = int32(uint32(bt)>>23) & 63 * 60
	goto aj
cw:
	d9 = int32(uint32(68-K)>>(uint(d7)%32)) ^ -1
	goto cx
cy:
	h1 = base.I32_rem_u_s(K^-1, int32(400))
	cD = 399 - h1
	goto cz
cA:
	ed = 19478784
	goto cB
cC:
	h5 = base.I32_div_u_s(0-K, int32(100))
	cF = h5 ^ -1
	goto cD
ak:
	eg = 1
	eh = aV << (uint(eg) % 32)
	es = eh
	aa = eh | eg
	goto an
al:
	cJ = 0
	h9 = m.G1
	if h9 == 2 {
		goto cE
	}
	aW = aV
	ei = cJ
	ej = cJ
cF:
	ii = m.G1
	if ii == 2 {
		goto cG
	}
	ek = cJ
cH:
	ip = m.G1
	if ip == 0 {
		goto cI
	}
	bw = ei
	bx = ej
cJ:
	ir = m.G1
	em = 0
	if base.B2i32(ir == em)|base.B2i32(ek == em) != 0 {
		goto cK
	}
	ap = bw
cL:
	iu = m.G1
	if iu == 0 {
		goto cM
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	iF = m.G1
	if iF == 1 {
		f = d
		g = cH
		h = aV
		i = bu
		j = u
		q = X
		k = bv
		l = cI
		n = r
		o = s
		p = 5
		goto a
	}
	er = eq
	goto am
cE:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 12
	id = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(id)))
	ie = *(*int32)(unsafe.Add(a, uint32(cK)))
	ig = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	aW = ie
	ei = ig
	ej = ih
	goto cF
cN:
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = 0
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 4
	iB = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = aW
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(cN)+8)) = bx
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 12
	eq = 0
	goto w
cG:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 4
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ek = io
	goto cH
cI:
	el = aW >> 31
	iq = *(*int32)(unsafe.Add(a, _consts[54]))
	bw = iq
	bx = el ^ aW - el
	goto cJ
cK:
	cL = 1
	m.StepsLeft = b - 1
	is = Fn4097(m, bw, cL, cL)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == cL {
		goto cN
	}
	ap = is
	goto cL
cM:
	cM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cM&16384 != 0 {
		goto cO
	}
	iv = *(*int32)(unsafe.Add(a, uint32(ap+16)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = bx
	eo = cM
	ep = 1
cP:
	*(*int32)(unsafe.Add(a, uint32(ap+12))) = ep
	if aW < 0 {
		goto cQ
	}
cR:
	eq = ap
	goto w
cO:
	en = cM&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(ap))) = en
	eo = en
	ep = bx
	goto cP
cQ:
	*(*int32)(unsafe.Add(a, uint32(ap))) = eo & -8193
	goto cR
ao:
	et = *(*int32)(unsafe.Add(a, uint32(c)+204))
	aw = bv + s
	by = base.B2i32(et&1 == 0)
	aX = et
	t = r & 63
	goto ap
aq:
	if by != 0 {
		eH = by
		a9 = X
		L = aX
		goto au
	}
	co = base.I64_extend_i32_s(aX>>1) * 97
	eu = base.B2i32(2147483647 < uint64(co+1073741824))
	if eu != 0 {
		bz = eu
		a8 = co
		goto ar
	}
	ev = 1
	ew = base.I32_wrap_i64(co) << (uint(ev) % 32)
	bF = ew
	ah = co
	E = ew | ev
	goto h
as:
	ex = 0
	iJ = m.G1
	if iJ == 2 {
		goto cS
	}
	as = a8
	ey = ex
	gv = 0
cT:
	iP = m.G1
	if iP == 2 {
		goto cU
	}
	ez = ex
cV:
	iW = m.G1
	if iW == 0 {
		goto cW
	}
	bA = ey
	ag = gv
cX:
	iY = m.G1
	eB = 0
	if base.B2i32(iY == eB)|base.B2i32(ez == eB) != 0 {
		goto cY
	}
	T = bA
cZ:
	i1 = m.G1
	if i1 == 0 {
		goto c0
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	jd = m.G1
	if jd == 1 {
		f = d
		g = aa
		h = aw
		i = bz
		j = u
		q = a8
		k = aX
		l = t
		n = r
		o = s
		p = 6
		goto a
	}
	cR = cQ
	goto at
cS:
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM - 20
	iN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(iN)))
	nG = *(*int64)(unsafe.Add(a, uint32(cO)))
	nH = *(*int64)(unsafe.Add(a, uint32(cO)+12))
	iO = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	as = nG
	ey = iO
	gv = nH
	goto cT
c1:
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = 0
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 + 4
	i9 = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int64)(unsafe.Add(a, uint32(cP))) = as
	*(*int32)(unsafe.Add(a, uint32(cP)+8)) = bA
	*(*int64)(unsafe.Add(a, uint32(cP)+12)) = ag
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + 20
	cQ = 0
	goto p
cU:
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS - 4
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	ez = iV
	goto cV
cW:
	if !(uint64(as+1073741824) <= 2147483647) {
		gw = as >> 63
		iX = *(*int32)(unsafe.Add(a, _consts[54]))
		bA = iX
		ag = gw ^ as - gw
		goto cX
	}
	eA = 1
	cQ = base.I32_wrap_i64(as)<<(uint(eA)%32) | eA
	goto p
cY:
	eC = 1
	m.StepsLeft = b - 1
	iZ = Fn4097(m, bA, 2, eC)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == eC {
		goto c1
	}
	T = iZ
	goto cZ
c0:
	eD = *(*int32)(unsafe.Add(a, uint32(T)))
	if eD&16384 != 0 {
		goto c2
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(T+16)))
	*(*int64)(unsafe.Add(a, uint32(i2))) = ag
	if 4294967296 <= uint64(ag) {
		goto c3
	}
	eG = base.B2i32(base.I32_wrap_i64(ag) != 0)
c4:
	*(*int32)(unsafe.Add(a, uint32(T+12))) = eG
c5:
	if as < 0 {
		goto c6
	}
c7:
	cQ = T
	goto p
c2:
	*(*int64)(unsafe.Add(a, uint32(T+12))) = ag
	if base.I32_wrap_i64(ag) != 0 {
		goto c8
	}
	eE = 0
c9:
	if 4294967296 <= uint64(ag) {
		goto da
	}
	eF = eE
db:
	*(*int32)(unsafe.Add(a, uint32(T))) = eD&-16744449 | eF
	goto c5
c8:
	eE = 32768
	goto c9
da:
	eF = 65536
	goto db
c3:
	eG = 2
	goto c4
c6:
	i3 = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = i3 & -8193
	goto c7
av:
	bB = eH
	goto aw
ax:
	if bB != 0 {
		bD = bB
		ax = L
		goto i
	}
	eI = L & 2
	if eI != 0 {
		bD = eI
		ax = L
		goto i
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(L)))
	eK = base.B2i32(eJ&31 != 10)
	if eJ&31 != 10 {
		bD = eK
		ax = L
		goto i
	}
	bC = eK
	goto ay
az:
	m.StepsLeft = b - 1
	ji = Fn4177(m, L, 195)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		f = d
		g = aa
		h = aw
		i = bC
		j = u
		q = a9
		k = L
		l = t
		n = r
		o = s
		p = 7
		goto a
	}
	cS = ji
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 195
	bE = c + 128
	goto aC
aD:
	eL = 1
	m.StepsLeft = b - 1
	jn = Fn10737(m, ax, 42, eL, bE)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == eL {
		f = d
		g = aa
		h = aw
		i = bE
		j = u
		q = a9
		k = ax
		l = t
		n = r
		o = s
		p = 8
		goto a
	}
	eM = jn
	goto aE
aF:
	ay = aw + t
	bG = base.B2i32(aa&E&1 == 0)
	goto aG
aH:
	if bG != 0 {
		N = aa
		e1 = bG
		goto aL
	}
	eN = 1
	cT = aa>>(uint(eN)%32) + E>>(uint(eN)%32)
	eO = 0
	eP = base.B2i32(cT+1073741824 < eO)
	if eP != eO {
		bH = cT
		bI = eP
		goto aI
	}
	eQ = 1
	eR = cT << (uint(eQ) % 32)
	O = eR | eQ
	ab = eR
	goto j
aJ:
	cU = 0
	js = m.G1
	if js == 2 {
		goto dc
	}
	aY = bH
	eS = cU
	eT = cU
dd:
	jA = m.G1
	if jA == 2 {
		goto de
	}
	eU = cU
df:
	jH = m.G1
	if jH == 0 {
		goto dg
	}
	bJ = eS
	bK = eT
dh:
	jJ = m.G1
	eW = 0
	if base.B2i32(jJ == eW)|base.B2i32(eU == eW) != 0 {
		goto di
	}
	aq = bJ
dj:
	jM = m.G1
	if jM == 0 {
		goto dk
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	jX = m.G1
	if jX == 1 {
		f = d
		g = bH
		h = ay
		i = bI
		j = u
		q = ah
		k = E
		l = t
		n = r
		o = s
		p = 9
		goto a
	}
	cZ = e0
	goto aK
dc:
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv - 12
	jw = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(jw)))
	jx = *(*int32)(unsafe.Add(a, uint32(cV)))
	jy = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	jz = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	aY = jx
	eS = jy
	eT = jz
	goto dd
dl:
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = 0
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS + 4
	jT = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = aY
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(cY)+8)) = bK
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW + 12
	e0 = 0
	goto x
de:
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD - 4
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	eU = jG
	goto df
dg:
	eV = aY >> 31
	jI = *(*int32)(unsafe.Add(a, _consts[54]))
	bJ = jI
	bK = eV ^ aY - eV
	goto dh
di:
	cW = 1
	m.StepsLeft = b - 1
	jK = Fn4097(m, bJ, cW, cW)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == cW {
		goto dl
	}
	aq = jK
	goto dj
dk:
	cX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cX&16384 != 0 {
		goto dm
	}
	jN = *(*int32)(unsafe.Add(a, uint32(aq+16)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = bK
	eY = cX
	eZ = 1
dn:
	*(*int32)(unsafe.Add(a, uint32(aq+12))) = eZ
	if aY < 0 {
		goto do
	}
dp:
	e0 = aq
	goto x
dm:
	eX = cX&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(aq))) = eX
	eY = eX
	eZ = bK
	goto dn
do:
	*(*int32)(unsafe.Add(a, uint32(aq))) = eY & -8193
	goto dp
aM:
	bL = e1
	goto aN
aO:
	if bL != 0 {
		az = N
		bN = bL
		goto k
	}
	e2 = N & 3
	if e2 != 0 {
		az = N
		bN = e2
		goto k
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(N)))
	e4 = base.B2i32(e3&31 != 10)
	if e3&31 != 10 {
		az = N
		bN = e4
		goto k
	}
	bM = e4
	goto aP
aQ:
	m.StepsLeft = b - 1
	j2 = Fn4171(m, N, E)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		f = d
		g = N
		h = ay
		i = bM
		j = u
		q = ah
		k = E
		l = t
		n = r
		o = s
		p = 10
		goto a
	}
	c0 = j2
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = E
	bO = c + 112
	goto aT
aU:
	e5 = 1
	m.StepsLeft = b - 1
	j7 = Fn10737(m, az, 43, e5, bO)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == e5 {
		f = d
		g = az
		h = ay
		i = bO
		j = u
		q = ah
		k = E
		l = t
		n = r
		o = s
		p = 11
		goto a
	}
	e6 = j7
	goto aV
aW:
	e7 = 1
	bP = base.B2i32(u&e7 == 0)
	aA = ay << (uint(e7) % 32)
	goto aX
aY:
	if bP != 0 {
		fl = bP
		P = u
		bb = ah
		goto a2
	}
	cp = base.I64_extend_i32_s(u>>1) * 365
	e8 = base.B2i32(2147483647 < uint64(cp+1073741824))
	if e8 != 0 {
		bQ = e8
		ba = cp
		goto aZ
	}
	e9 = 1
	fa = base.I32_wrap_i64(cp) << (uint(e9) % 32)
	bW = fa
	F = fa | e9
	au = cp
	goto l
a0:
	fb = 0
	kc = m.G1
	if kc == 2 {
		goto dq
	}
	at = ba
	fc = fb
	gx = 0
dr:
	ki = m.G1
	if ki == 2 {
		goto ds
	}
	fd = fb
dt:
	kp = m.G1
	if kp == 0 {
		goto du
	}
	bR = fc
	ai = gx
dv:
	kr = m.G1
	ff = 0
	if base.B2i32(kr == ff)|base.B2i32(fd == ff) != 0 {
		goto dw
	}
	U = bR
dx:
	ku = m.G1
	if ku == 0 {
		goto dy
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	kG = m.G1
	if kG == 1 {
		f = d
		g = O
		h = bQ
		i = ab
		j = u
		q = ba
		k = aA
		l = t
		n = r
		o = s
		p = 12
		goto a
	}
	c4 = c3
	goto a1
dq:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 20
	kg = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(kg)))
	nI = *(*int64)(unsafe.Add(a, uint32(c1)))
	nJ = *(*int64)(unsafe.Add(a, uint32(c1)+12))
	kh = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	at = nI
	fc = kh
	gx = nJ
	goto dr
dz:
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = 0
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB + 4
	kC = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int64)(unsafe.Add(a, uint32(c2))) = at
	*(*int32)(unsafe.Add(a, uint32(c2)+8)) = bR
	*(*int64)(unsafe.Add(a, uint32(c2)+12)) = ai
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF + 20
	c3 = 0
	goto q
ds:
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl - 4
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	fd = ko
	goto dt
du:
	if !(uint64(at+1073741824) <= 2147483647) {
		gy = at >> 63
		kq = *(*int32)(unsafe.Add(a, _consts[54]))
		bR = kq
		ai = gy ^ at - gy
		goto dv
	}
	fe = 1
	c3 = base.I32_wrap_i64(at)<<(uint(fe)%32) | fe
	goto q
dw:
	fg = 1
	m.StepsLeft = b - 1
	ks = Fn4097(m, bR, 2, fg)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == fg {
		goto dz
	}
	U = ks
	goto dx
dy:
	fh = *(*int32)(unsafe.Add(a, uint32(U)))
	if fh&16384 != 0 {
		goto dA
	}
	kv = *(*int32)(unsafe.Add(a, uint32(U+16)))
	*(*int64)(unsafe.Add(a, uint32(kv))) = ai
	if 4294967296 <= uint64(ai) {
		goto dB
	}
	fk = base.B2i32(base.I32_wrap_i64(ai) != 0)
dC:
	*(*int32)(unsafe.Add(a, uint32(U+12))) = fk
dD:
	if at < 0 {
		goto dE
	}
dF:
	c3 = U
	goto q
dA:
	*(*int64)(unsafe.Add(a, uint32(U+12))) = ai
	if base.I32_wrap_i64(ai) != 0 {
		goto dG
	}
	fi = 0
dH:
	if 4294967296 <= uint64(ai) {
		goto dI
	}
	fj = fi
dJ:
	*(*int32)(unsafe.Add(a, uint32(U))) = fh&-16744449 | fj
	goto dD
dG:
	fi = 32768
	goto dH
dI:
	fj = 65536
	goto dJ
dB:
	fk = 2
	goto dC
dE:
	kw = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = kw & -8193
	goto dF
a3:
	bS = fl
	goto a4
a5:
	if bS != 0 {
		bU = bS
		aB = P
		goto m
	}
	fm = P & 2
	if fm != 0 {
		bU = fm
		aB = P
		goto m
	}
	fn = *(*int32)(unsafe.Add(a, uint32(P)))
	fo = base.B2i32(fn&31 != 10)
	if fn&31 != 10 {
		bU = fo
		aB = P
		goto m
	}
	bT = fo
	goto a6
a7:
	m.StepsLeft = b - 1
	kL = Fn4177(m, P, 731)
	a = m.M
	b = m.StepsLeft
	kM = m.G1
	if kM == 1 {
		f = d
		g = O
		h = bT
		i = ab
		j = P
		q = bb
		k = aA
		l = t
		n = r
		o = s
		p = 13
		goto a
	}
	c5 = kL
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 731
	bV = c + 96
	goto ba
bb:
	fp = 1
	m.StepsLeft = b - 1
	kQ = Fn10737(m, aB, 42, fp, bV)
	a = m.M
	b = m.StepsLeft
	kR = m.G1
	if kR == fp {
		f = d
		g = O
		h = bV
		i = ab
		j = aB
		q = bb
		k = aA
		l = t
		n = r
		o = s
		p = 14
		goto a
	}
	fq = kQ
	goto bc
bd:
	fr = 1
	bX = base.B2i32(O&F&fr == 0)
	w = aA | fr
	goto be
bf:
	if bX != 0 {
		Q = O
		fG = bX
		a0 = ab
		goto bj
	}
	fs = 1
	c6 = O >> (uint(fs) % 32)
	c7 = c6 + F>>(uint(fs)%32)
	ft = 0
	fu = base.B2i32(c7+1073741824 < ft)
	if fu != ft {
		bY = c7
		bZ = fu
		b0 = c6
		goto bg
	}
	fv = 1
	fw = c7 << (uint(fv) % 32)
	x = fw | fv
	b7 = fw
	b8 = c6
	goto n
bh:
	c8 = 0
	kV = m.G1
	if kV == 2 {
		goto dK
	}
	aZ = bY
	fx = c8
	fy = c8
dL:
	k3 = m.G1
	if k3 == 2 {
		goto dM
	}
	fz = c8
dN:
	la = m.G1
	if la == 0 {
		goto dO
	}
	b1 = fx
	b2 = fy
dP:
	lc = m.G1
	fB = 0
	if base.B2i32(lc == fB)|base.B2i32(fz == fB) != 0 {
		goto dQ
	}
	ar = b1
dR:
	lf = m.G1
	if lf == 0 {
		goto dS
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	lq = m.G1
	if lq == 1 {
		f = d
		g = bY
		h = bZ
		i = b0
		j = F
		q = au
		k = w
		l = t
		n = r
		o = s
		p = 15
		goto a
	}
	dd = fF
	goto bi
dK:
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY - 12
	kZ = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k0 = *(*int32)(unsafe.Add(a, uint32(c9)))
	k1 = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	k2 = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	aZ = k0
	fx = k1
	fy = k2
	goto dL
dT:
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(li))) = 0
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll + 4
	lm = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = aZ
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(dc)+8)) = b2
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp + 12
	fF = 0
	goto y
dM:
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 - 4
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	fz = k9
	goto dN
dO:
	fA = aZ >> 31
	lb = *(*int32)(unsafe.Add(a, _consts[54]))
	b1 = lb
	b2 = fA ^ aZ - fA
	goto dP
dQ:
	da = 1
	m.StepsLeft = b - 1
	ld = Fn4097(m, b1, da, da)
	a = m.M
	b = m.StepsLeft
	le = m.G1
	if le == da {
		goto dT
	}
	ar = ld
	goto dR
dS:
	db = *(*int32)(unsafe.Add(a, uint32(ar)))
	if db&16384 != 0 {
		goto dU
	}
	lg = *(*int32)(unsafe.Add(a, uint32(ar+16)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = b2
	fD = db
	fE = 1
dV:
	*(*int32)(unsafe.Add(a, uint32(ar+12))) = fE
	if aZ < 0 {
		goto dW
	}
dX:
	fF = ar
	goto y
dU:
	fC = db&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(ar))) = fC
	fD = fC
	fE = b2
	goto dV
dW:
	*(*int32)(unsafe.Add(a, uint32(ar))) = fD & -8193
	goto dX
bk:
	b3 = fG
	goto bl
bm:
	if b3 != 0 {
		aC = Q
		b5 = b3
		goto o
	}
	fH = Q & 3
	if fH != 0 {
		aC = Q
		b5 = fH
		goto o
	}
	fI = *(*int32)(unsafe.Add(a, uint32(Q)))
	fJ = base.B2i32(fI&31 != 10)
	if fI&31 != 10 {
		aC = Q
		b5 = fJ
		goto o
	}
	b4 = fJ
	goto bn
bo:
	m.StepsLeft = b - 1
	lv = Fn4171(m, Q, F)
	a = m.M
	b = m.StepsLeft
	lw = m.G1
	if lw == 1 {
		f = d
		g = Q
		h = b4
		i = a0
		j = F
		q = au
		k = w
		l = t
		n = r
		o = s
		p = 16
		goto a
	}
	de = lv
	goto bp
bq:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = F
	b6 = c + 80
	goto br
bs:
	fK = 1
	m.StepsLeft = b - 1
	lA = Fn10737(m, aC, 43, fK, b6)
	a = m.M
	b = m.StepsLeft
	lB = m.G1
	if lB == fK {
		f = d
		g = aC
		h = b6
		i = a0
		j = F
		q = au
		k = w
		l = t
		n = r
		o = s
		p = 17
		goto a
	}
	fL = lA
	goto bt
bu:
	gz = 2000000001
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = gz
	dC = base.I64_extend_i32_u(w)
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = dC
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = gz
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = dC
	b9 = c + 192
	aD = c + 72
	C = c - -64
	Y = dC
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn10221(m, b9, aD, C)
	a = m.M
	b = m.StepsLeft
	lE = m.G1
	if lE == 1 {
		f = d
		g = x
		h = b9
		i = aD
		j = C
		q = Y
		k = w
		l = t
		n = r
		o = s
		p = 18
		goto a
	}
	goto bx
by:
	df = b9
	goto bz
bA:
	if df != 0 {
		y = x
		goto r
	}
	if x&3 != 0 {
		y = x
		goto r
	}
	lH = *(*int32)(unsafe.Add(a, uint32(x)))
	if lH&31 != 15 {
		y = x
		goto r
	}
	fM = *(*int32)(unsafe.Add(a, uint32(x+16)))
	lI = base.B2i32(fM != 3)
	if fM != 3 {
		R = x
		V = lI
		W = C
		Z = Y
		goto b
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(x+12)))
	y = lJ
r:
	fN = 0
	fO = base.B2i32(y&1 == fN)
	if fO == fN {
		goto dY
	}
	lK = base.B2i32(y == 0)
	if y == 0 {
		R = y
		V = lK
		W = C
		Z = Y
		goto b
	}
	fP = y & 2
	if fP != 0 {
		R = y
		V = fP
		W = C
		Z = Y
		goto b
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(y)))
	fR = base.B2i32(fQ&31 != 10)
	if fQ&31 != 10 {
		R = y
		V = fR
		W = C
		Z = Y
		goto b
	}
	z = y
	dg = fR
	goto bB
dY:
	a2 = y
	a3 = fO
	v = C
	aj = base.I64_extend_i32_s(y)
	goto d
bC:
	dh = 0
	lM = m.G1
	if lM == 2 {
		goto dZ
	}
	ca = z
	aE = dh
	fS = dh
d0:
	lU = m.G1
	if lU == 2 {
		goto d1
	}
	fT = dh
d2:
	l3 = m.G1
	if l3 == 0 {
		goto d3
	}
	aF = fS
d4:
	l5 = m.G1
	fV = 0
	if base.B2i32(l5 == fV)|base.B2i32(fT == fV) != 0 {
		goto d5
	}
	ac = ca
d6:
	l8 = m.G1
	if l8 == 0 {
		goto d7
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	mm = m.G1
	if mm == 1 {
		f = d
		g = z
		h = dg
		i = aD
		j = C
		q = Y
		k = w
		l = t
		n = r
		o = s
		p = 19
		goto a
	}
	cc = f2
	goto bD
dZ:
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP - 12
	lQ = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lR = *(*int32)(unsafe.Add(a, uint32(di)))
	lS = *(*int32)(unsafe.Add(a, uint32(di)+8))
	lT = *(*int32)(unsafe.Add(a, uint32(di)+4))
	ca = lR
	aE = lT
	fS = lS
	goto d0
d8:
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(me))) = 0
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh + 4
	mi = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(do))) = ca
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(do)+8)) = aF
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml + 12
	f2 = 0
	goto z
d1:
	lV = m.G2
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = lX - 4
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	l2 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	fT = l2
	goto d2
d3:
	l4 = m.G0
	fU = l4 - 16
	m.G0 = fU
	aF = fU
	goto d4
d5:
	m.StepsLeft = b - 1
	l6 = Fn7542(m, ca)
	a = m.M
	b = m.StepsLeft
	l7 = m.G1
	if l7 == 1 {
		goto d8
	}
	ac = l6
	goto d6
d7:
	if ac&1 != 0 {
		goto d9
	}
	fX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if fX&16384 == 0 {
		goto ea
	}
	dj = ac + 12
	fY = int32(uint32(fX)>>15) & 511
eb:
	cb = dj
	dk = fY<<2 + dj
ec:
	a1 = dk
	dl = cb - dk
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a1) <= uint32(cb) {
		goto ee
	}
	fZ = 4
	f0 = a1 - fZ
	mb = *(*int32)(unsafe.Add(a, uint32(f0)))
	if mb == 0 {
		a1 = f0
		dl = dl + fZ
		goto ed
	}
ee:
	if a1 == cb {
		goto ef
	}
	mc = *(*int32)(unsafe.Add(a, uint32(a1-4)))
	f1 = base.I32_clz(mc)
	if aE != 0 {
		goto eg
	}
eh:
	dn = 0 - (dl + int32(uint32(f1)>>3))
A:
	m.G0 = aF + 16
	f2 = dn
	goto z
d9:
	fW = ac >> 31
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = ac>>1 ^ fW - fW
	cb = aF + 12
	dk = aF + 16
	goto ec
ea:
	l9 = *(*int32)(unsafe.Add(a, uint32(ac+16)))
	ma = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	dj = l9
	fY = ma
	goto eb
ef:
	dm = 0
	if aE == dm {
		dn = dm
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	dn = dm
	goto A
eg:
	*(*int32)(unsafe.Add(a, uint32(aE))) = f1 & 7
	goto eh
bE:
	mo = base.B2i32(8 < uint32(cc))
	if 8 < uint32(cc) {
		R = z
		V = mo
		W = C
		Z = Y
		goto b
	}
	cd = c + 216
	bc = 1
	goto bF
bG:
	f3 = 1
	m.StepsLeft = b - 1
	mq = Fn4122(m, z, cd, f3, 8, 0, 64)
	a = m.M
	b = m.StepsLeft
	mr = m.G1
	if mr == f3 {
		f = d
		g = z
		h = cd
		i = aD
		j = C
		q = bc
		k = w
		l = t
		n = r
		o = s
		p = 20
		goto a
	}
	G = mq
	goto bH
bI:
	f4 = G + 1
	switch f4 {
	case 0:
		goto ei
	case 1:
		a2 = z
		a3 = f4
		v = G
		aj = bc
		goto d
	default:
	}
	mt = base.B2i32(G != 1)
	if G != 1 {
		R = z
		V = mt
		W = G
		Z = bc
		goto b
	}
	cr = *(*int64)(unsafe.Add(a, uint32(c)+216))
	f6 = base.B2i32(4611686018427387903 < uint64(cr))
	if 4611686018427387903 < uint64(cr) {
		R = z
		V = f6
		W = G
		Z = cr
		goto b
	}
	gB = 1
	a2 = z
	a3 = f6
	v = G
	aj = cr<<(uint(gB)%64) | gB
	goto d
ei:
	cq = *(*int64)(unsafe.Add(a, uint32(c)+216))
	f5 = base.B2i32(4611686018427387904 < uint64(cq))
	if 4611686018427387904 < uint64(cq) {
		R = z
		V = f5
		W = G
		Z = cq
		goto b
	}
	gA = 1
	a2 = z
	a3 = f5
	v = G
	aj = gA - cq<<(uint(gA)%64)
	goto d
bJ:
	gC = Z
	goto bK
bL:
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = aj
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aj
	gD = 2000000001
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = gD
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = gD
	ce = c + 48
	cf = c + 176
	cg = c + 56
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn10221(m, cf, cg, ce)
	a = m.M
	b = m.StepsLeft
	mx = m.G1
	if mx == 1 {
		f = d
		g = ce
		h = cf
		i = cg
		j = v
		q = aj
		k = w
		l = t
		n = r
		o = s
		p = 21
		goto a
	}
	goto bO
bP:
	gE = 172801
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = gE
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(c)+176))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = gF
	a4 = c + 32
	ch = c + 184
	ci = c + 40
	dD = gF
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn10221(m, ch, ci, a4)
	a = m.M
	b = m.StepsLeft
	mA = m.G1
	if mA == 1 {
		f = d
		g = a4
		h = ch
		i = ci
		j = v
		q = dD
		k = w
		l = t
		n = r
		o = s
		p = 22
		goto a
	}
	goto bS
bT:
	nK = *(*int64)(unsafe.Add(a, uint32(c)+192))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = nK
	gG = *(*int64)(unsafe.Add(a, uint32(c)+184))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = gG
	aG = c + 24
	aH = c + 16
	S = gG
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn10222(m, aO, aG, aH)
	a = m.M
	b = m.StepsLeft
	mD = m.G1
	if mD == 1 {
		f = d
		g = a4
		h = aG
		i = aH
		j = v
		q = S
		k = w
		l = t
		n = r
		o = s
		p = 23
		goto a
	}
	goto bW
bX:
	f7 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	dp = base.B2i32(f7 == 0)
	H = f7
	goto bY
bZ:
	if dp != 0 {
		ad = H
		goto s
	}
	if H&3 != 0 {
		ad = H
		goto s
	}
	mG = *(*int32)(unsafe.Add(a, uint32(H)))
	if mG&31 != 15 {
		ad = H
		goto s
	}
	mH = *(*int32)(unsafe.Add(a, uint32(H+16)))
	f8 = base.B2i32(mH == 3)
	if f8 == 0 {
		goto ej
	}
	mI = *(*int32)(unsafe.Add(a, uint32(H+12)))
	ad = mI
s:
	f9 = 0
	ga = base.B2i32(ad&1 == f9)
	if ga == f9 {
		goto ek
	}
	cj = base.B2i32(ad == 0)
	A = ad
	goto b0
ej:
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = base.I64_extend_i32_u(H)
	aK = f8
	aL = H
	aM = v
	aN = S
	goto c
ek:
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = base.I64_extend_i32_s(ad)
	aK = ga
	aL = ad
	aM = v
	aN = S
	goto c
b1:
	if cj != 0 {
		a6 = cj
		a7 = v
		bd = S
		goto e
	}
	gb = A & 2
	if gb != 0 {
		a6 = gb
		a7 = v
		bd = S
		goto e
	}
	gc = *(*int32)(unsafe.Add(a, uint32(A)))
	gd = base.B2i32(gc&31 != 10)
	if gc&31 != 10 {
		a6 = gd
		a7 = v
		bd = S
		goto e
	}
	dq = gd
	goto b2
b3:
	dr = 0
	mL = m.G1
	if mL == 2 {
		goto el
	}
	ck = A
	aI = dr
	ge = dr
em:
	mT = m.G1
	if mT == 2 {
		goto en
	}
	gf = dr
eo:
	m0 = m.G1
	if m0 == 0 {
		goto ep
	}
	aJ = ge
eq:
	m2 = m.G1
	gh = 0
	if base.B2i32(m2 == gh)|base.B2i32(gf == gh) != 0 {
		goto er
	}
	ae = ck
es:
	m5 = m.G1
	if m5 == 0 {
		goto et
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	nj = m.G1
	if nj == 1 {
		f = dq
		g = A
		h = aG
		i = aH
		j = v
		q = S
		k = w
		l = t
		n = r
		o = s
		p = 24
		goto a
	}
	cm = gp
	goto b4
el:
	mM = m.G2
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = mO - 12
	mP = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(mP)))
	mQ = *(*int32)(unsafe.Add(a, uint32(ds)))
	mR = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	mS = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	ck = mQ
	aI = mS
	ge = mR
	goto em
eu:
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(nb))) = 0
	nc = m.G2
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = ne + 4
	nf = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = ck
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(dy)+8)) = aJ
	ng = m.G2
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ng))) = ni + 12
	gp = 0
	goto B
en:
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW - 4
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	gf = mZ
	goto eo
ep:
	m1 = m.G0
	gg = m1 - 16
	m.G0 = gg
	aJ = gg
	goto eq
er:
	m.StepsLeft = b - 1
	m3 = Fn7542(m, ck)
	a = m.M
	b = m.StepsLeft
	m4 = m.G1
	if m4 == 1 {
		goto eu
	}
	ae = m3
	goto es
et:
	if ae&1 != 0 {
		goto ev
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if gj&16384 == 0 {
		goto ew
	}
	dt = ae + 12
	gk = int32(uint32(gj)>>15) & 511
ex:
	cl = dt
	du = gk<<2 + dt
ey:
	a5 = du
	dv = cl - du
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a5) <= uint32(cl) {
		goto eA
	}
	gl = 4
	gm = a5 - gl
	m8 = *(*int32)(unsafe.Add(a, uint32(gm)))
	if m8 == 0 {
		a5 = gm
		dv = dv + gl
		goto ez
	}
eA:
	if a5 == cl {
		goto eB
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(a5-4)))
	gn = base.I32_clz(m9)
	if aI != 0 {
		goto eC
	}
eD:
	dx = 0 - (dv + int32(uint32(gn)>>3))
C:
	m.G0 = aJ + 16
	gp = dx
	goto B
ev:
	gi = ae >> 31
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = ae>>1 ^ gi - gi
	cl = aJ + 12
	du = aJ + 16
	goto ey
ew:
	m6 = *(*int32)(unsafe.Add(a, uint32(ae+16)))
	m7 = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	dt = m6
	gk = m7
	goto ex
eB:
	dw = 0
	if aI == dw {
		dx = dw
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	dx = dw
	goto C
eC:
	*(*int32)(unsafe.Add(a, uint32(aI))) = gn & 7
	goto eD
b5:
	nl = base.B2i32(8 < uint32(cm))
	if 8 < uint32(cm) {
		a6 = nl
		a7 = v
		bd = S
		goto e
	}
	cn = c + 216
	cs = 1
	goto b6
b7:
	gq = 1
	m.StepsLeft = b - 1
	nn = Fn4122(m, A, cn, gq, 8, 0, 64)
	a = m.M
	b = m.StepsLeft
	no = m.G1
	if no == gq {
		f = cn
		g = A
		h = aG
		i = aH
		j = v
		q = cs
		k = w
		l = t
		n = r
		o = s
		p = 25
		goto a
	}
	af = nn
	goto b8
b9:
	gr = af + 1
	switch gr {
	case 0:
		goto eE
	case 1:
		gu = gr
		dE = cs
		goto D
	default:
	}
	nq = base.B2i32(af != 1)
	if af != 1 {
		dz = nq
		goto t
	}
	cu = *(*int64)(unsafe.Add(a, uint32(c)+216))
	gt = base.B2i32(4611686018427387903 < uint64(cu))
	if 4611686018427387903 < uint64(cu) {
		dz = gt
		goto t
	}
	gI = 1
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = cu<<(uint(gI)%64) | gI
	aK = gt
	aL = A
	aM = af
	aN = cu
	goto c
D:
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = dE
	aK = gu
	aL = A
	aM = af
	aN = dE
	goto c
t:
	gu = dz
	dE = base.I64_extend_i32_u(A)
	goto D
eE:
	ct = *(*int64)(unsafe.Add(a, uint32(c)+216))
	gs = base.B2i32(4611686018427387904 < uint64(ct))
	if 4611686018427387904 < uint64(ct) {
		dz = gs
		goto t
	}
	gH = 1
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = gH - ct<<(uint(gH)%64)
	aK = gs
	aL = A
	aM = af
	aN = ct
	goto c
ca:
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = base.I64_extend_i32_u(A)
	goto cb
cc:
	nL = *(*int64)(unsafe.Add(a, uint32(aO)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(c)+160))
	*(*int64)(unsafe.Add(a, uint32(c))) = nM
	dA = c + 216
	dB = c + 8
	goto cd
ce:
	m.StepsLeft = b - 1
	Fn10222(m, dA, dB, c)
	a = m.M
	b = m.StepsLeft
	nu = m.G1
	if nu == 1 {
		f = dA
		g = aL
		h = dB
		i = aH
		j = aM
		q = aN
		k = w
		l = t
		n = r
		o = s
		p = 26
		goto a
	}
	goto cf
cg:
	nN = *(*int64)(unsafe.Add(a, uint32(c)+216))
	*(*int64)(unsafe.Add(a, uint32(aO))) = nN
	m.G0 = c + 224
	goto ch
}
func Fn11956(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var G, gC, gD, gE, gF, gG, z, gH, gI, gJ, gK, gL, gM, gN, gO, gP int32
	var gQ, gR, gS, gT, gU, x, bq, eb, cF, cG, ec, aT, aA, ed, aB, ee int32
	var K, L, N, gV, gW, gX, gY, gZ, g0, g1, g, g2, g3, ef, g4, eg int32
	var g5, b, cH, U, f, g6, eh, g7, g8, ei, ej, cI, aU, br, g9, ek int32
	var ha, aV, aW, hb, el, hc, hd, em, he, en, hf, al, aX, bs, hg, hh int32
	var hi, cJ, hj, eo, ep, cK, eq, bt, bu, aC, aD, aE, aF, hk, cL, hl int32
	var hm, hn, ho, hp, V, hq, hr, hs, ht, hu, hv, hw, hx, hy, bv, cM int32
	var cN, cO, cP, cQ, cR, cS, er, hz, hA, hB, hC, hD, hE, hF, es, hG int32
	var et, am, eu, hH, hI, cT, ev, ew, bw, hJ, ex, hK, hL, ey, P, hM int32
	var hN, hO, hP, hQ, hR, hS, hT, W, hU, hV, hW, ez, hX, aG, hY, aH int32
	var aY, hZ, eA, h0, h1, h2, h3, h4, bx, h5, h6, h7, h8, by, af, cU int32
	var eB, h9, ia, ib, ic, id, ie, ig, eC, ih, ii, Q, eD, ij, ik, eE int32
	var il, im, in, cV, bz, io, eF, ip, iq, eG, ir, is, it, iu, iv, iw int32
	var ix, bA, iy, iz, iA, eH, iB, bB, iC, iD, iE, d, X, bC, eI, Y int32
	var bD, aZ, H, a0, iF, bE, iG, iH, iI, iJ, bF, bG, iK, iL, iM, iN int32
	var bH, iO, eJ, iP, eK, eL, iQ, eM, eN, iR, eO, eP, iS, eQ, eR, bI int32
	var a1, bJ, a2, an, ao, ap, aq, iT, cW, iU, iV, iW, iX, iY, Z, iZ int32
	var i0, i1, i2, i3, i4, i5, i6, i7, bK, cX, cY, cZ, c0, c1, c2, c3 int32
	var eS, i8, i9, ja, jb, jc, jd, je, eT, jf, eU, ar, eV, jg, jh, c4 int32
	var eW, eX, bL, ji, eY, jj, jk, eZ, R, jl, jm, jn, jo, jp, jq, jr int32
	var js, aa, jt, ju, jv, e0, jw, as, jx, jy, c5, jz, jA, e1, a3, a4 int32
	var e2, e3, aI, a5, c6, bM, bN, bO, at, au, jB, jC, jD, e4, jE, e5 int32
	var jF, bP, a6, av, jG, jH, jI, c7, jJ, e6, c8, c9, e7, bQ, bR, aJ int32
	var aK, aL, aM, a7, jK, da, jL, jM, jN, jO, jP, ab, jQ, jR, jS, jT int32
	var jU, jV, jW, jX, jY, bS, db, dc, dd, de, df, dg, dh, e8, jZ, j0 int32
	var j1, j2, j3, j4, j5, e9, j6, fa, aw, fb, j7, j8, di, fc, fd, bT int32
	var j9, fe, ka, kb, ff, S, kc, kd, ke, kf, kg, kh, ki, kj, ac, kk int32
	var kl, km, fg, kn, aN, ko, aO, a8, kp, fh, kq, kr, ks, kt, ku, bU int32
	var kv, kw, kx, ky, bV, ag, dj, fi, kz, kA, kB, kC, kD, kE, kF, fj int32
	var kG, kH, T, fk, kI, kJ, fl, kK, kL, kM, dk, bW, kN, fm, kO, kP int32
	var fn, kQ, kR, kS, kT, kU, kV, kW, bX, kX, kY, kZ, fo, k0, bY, k1 int32
	var k2, k3, bZ, dl, b0, fp, dm, fq, dn, do, dp, dq, dr, ds, k4, b1 int32
	var b2, k5, k6, e, b3, dt, du, I, dv, dw, y, A, B, C, D, k7 int32
	var fr, fs, ad, J, b4, b5, aP, k8, ax, k9, ft, dx, dy, la, lb, lc int32
	var O, ld, fu, a9, dz, fv, ba, b6, le, lf, lg, dA, ah, ay, lh, li int32
	var b7, lj, bb, lk, fw, ll, lm, ln, lo, fx, lp, b8, bc, bd, be, lq int32
	var lr, ls, fy, fz, fA, fB, fC, lt, lu, b9, ca, cb, cc, lv, lw, lx int32
	var fD, dB, fE, fF, dC, cd, bf, dD, ly, lz, ce, bg, lA, lB, lC, bh int32
	var dE, cf, aQ, cg, ch, fG, lD, fH, bi, lE, fI, lF, lG, fJ, lH, dF int32
	var lI, ai, aR, lJ, fK, lK, fL, fM, fN, fO, bj, lL, fP, lM, lN, dG int32
	var lO, fQ, lP, E, dH, dI, dJ, fR, dK, lQ, fS, fT, fU, fV, ci, cj int32
	var dL, dM, dN, dO, lR, lS, lT, dP, lU, fW, lV, fX, fY, fZ, f0, f1 int32
	var lW, bk, ck, bl, bm, bn, bo, bp, lX, dQ, lY, lZ, l2, l3, l4, aj int32
	var l5, l6, l7, l8, l9, ma, mb, mc, cl, dR, dS, dT, dU, dV, dW, f2 int32
	var md, me, mf, mg, mh, mi, mj, f3, mk, f4, az, f5, ml, mm, dX, f6 int32
	var f7, cm, mn, f8, mo, mp, f9, ae, mq, mr, ms, mt, mu, mv, mw, mx int32
	var ak, my, mz, mA, ga, mB, cn, mC, mD, dY, dZ, co, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, mE, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var cz, cA, cB, cC, cD, mF, gb, mG, mH, mI, mJ, mK, mL, mM, gc, mN int32
	var mO, mP, mQ, mR, mS, mT, gd, mU, mV, d9, mW, ge, gf, mX, mY, mZ int32
	var m0, m1, m2, m3, m4, gg, m5, m6, m7, m8, m9, na, nb, gh, gi, gj int32
	var gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, nc, gx, nd, ne int32
	var nf, ng, nh, ni, nj, gy, nk, nl, nm, nn, no, np, nq, gz, nr, ns int32
	var aS, ea, nt, gA, nu, nv, nw, nx, ny, nz, nA, nB, gB, nC, nD, nE int32
	var nF, nG, nH, nI, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, nJ, nK, nL, nM, nN, nO, F, nP, nQ, nR int32
	var nS, nT, nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3, n4, cE, n5, n6 int64
	var n7, n8, n9, oa, ob, oc, od, oe, of, og, oh, oi, oj, ok, ol, om int64
	var on, oo, op, oq, or, os, ot, ou, ov, ow int64
	_, _ = mX, nu
	G = 0
	gC = m.G1
	if gC == 2 {
		goto t
	}
	x = l0
	bq = l1
	eb = G
	cF = G
	cG = G
	ec = G
	aT = G
	aA = G
	ed = G
	aB = G
	ee = G
	K = G
	L = G
	N = G
u:
	gV = m.G1
	if gV == 2 {
		goto v
	}
	g = G
w:
	g2 = m.G1
	if g2 == 0 {
		goto x
	}
	b = eb
	cH = ec
	U = ed
	f = ee
y:
	g6 = m.G1
	eh = 0
	if base.B2i32(g6 == eh)|base.B2i32(g == eh) != 0 {
		goto z
	}
A:
	g8 = m.G1
	if g8 == 0 {
		goto B
	}
	cI = cF
	aU = cG
	br = cH
C:
	g9 = m.G1
	if g9 == 0 {
		goto D
	}
	aV = bq
	aW = cI
E:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(g == 1) != 0 {
		goto F
	}
G:
	hd = m.G1
	if hd == 0 {
		goto H
	}
	al = aU
	aX = br
	bs = aT
I:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(g == 2) != 0 {
		goto J
	}
	cJ = bs
K:
	hj = m.G1
	if hj == 0 {
		goto L
	}
	bt = aV
	bu = aW
	aC = cJ
	aD = aA
	aE = U
	aF = aB
M:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(g == 3) != 0 {
		goto N
	}
	aG = bu
O:
	hY = m.G1
	if hY == 0 {
		goto P
	}
	aH = bt
	aY = aX
Q:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(g == 4) != 0 {
		goto R
	}
	bB = x
S:
	iC = m.G1
	if iC == 0 {
		goto T
	}
	d = bB
	X = aH
	bC = aG
	eI = al
	Y = aY
	bD = aC
	aZ = aD
	H = aE
	a0 = aF
U:
	iF = m.G1
	if iF == 0 {
		goto V
	}
	bE = eI
W:
	iG = m.G1
	if iG == 0 {
		goto X
	}
	bF = bC
	bG = bE
Y:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(g == 5) != 0 {
		goto Z
	}
aa:
	iM = m.G1
	if iM == 0 {
		goto ab
	}
	bH = bD
ac:
	iO = m.G1
	if iO == 0 {
		goto ad
	}
	bI = bF
	a1 = bG
	bJ = bH
	a2 = aZ
	an = a0
	ao = K
	ap = L
	aq = N
ae:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(g == 6) != 0 {
		goto af
	}
	as = bI
ag:
	jx = m.G1
	if jx == 0 {
		goto ah
	}
	aI = as
	a5 = a1
	c6 = bJ
	bM = a2
	bN = an
	bO = ao
	at = ap
	au = aq
ai:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(g == 7) != 0 {
		goto aj
	}
ak:
	jD = m.G1
	if jD == 0 {
		goto al
	}
	bP = X
	a6 = Y
	av = c6
am:
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(g == 8) != 0 {
		goto an
	}
	c7 = bM
ao:
	jJ = m.G1
	if jJ == 0 {
		goto ap
	}
	bQ = bP
	bR = aI
	aJ = a5
	aK = c7
	aL = H
	aM = bN
	a7 = bO
aq:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(g == 9) != 0 {
		goto ar
	}
	aN = bR
as:
	ko = m.G1
	if ko == 0 {
		goto at
	}
	aO = bQ
	a8 = a6
au:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(g == 10) != 0 {
		goto av
	}
	bY = d
aw:
	k1 = m.G1
	if k1 == 0 {
		goto ax
	}
	bZ = bY
	dl = aO
	b0 = aN
	fp = aJ
	dm = a8
	fq = av
	dn = aK
	do = aL
	dp = aM
	dq = a7
	dr = at
	ds = au
ay:
	k4 = m.G1
	if k4 == 0 {
		goto az
	}
	b1 = fp
	b2 = fq
aA:
	k5 = m.G1
	if base.B2i32(k5 == 0)|base.B2i32(g == 11) != 0 {
		goto aB
	}
aC:
	e = bZ
	b3 = dl
	dt = b0
	du = b1
	I = dm
	dv = b2
	dw = dn
	y = do
	A = dp
	B = dq
	C = dr
	D = ds
e:
	k7 = m.G1
	if k7 == 0 {
		goto aD
	}
	fs = b3
	ad = du
	J = dw
aE:
	b4 = fs
	b5 = dt
	aP = dv
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	k8 = m.G1
	if k8 == 0 {
		goto aF
	}
	dx = b4
	dy = b5
aG:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(g == 12) != 0 {
		goto aH
	}
	O = dy
aI:
	ld = m.G1
	if ld == 0 {
		goto aJ
	}
	ba = dx
	b6 = aP
aK:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(g == 13) != 0 {
		goto aL
	}
aM:
	lg = m.G1
	if lg == 0 {
		b4 = ba
		b5 = O
		aP = b6
		goto c
	}
	dA = ba
	ah = O
	ay = b6
f:
	lh = m.G1
	if lh == 0 {
		goto aN
	}
	b7 = dA
aO:
	lj = m.G1
	if lj == 0 {
		goto aP
	}
	bb = b7
aQ:
	lk = m.G1
	if bb != 0 {
		goto aR
	}
	fw = 1
aS:
	if fw != 0 {
		goto aT
	}
aU:
	lo = m.G1
	if lo == 0 {
		goto aV
	}
	b8 = bb
	bc = ah
	bd = ad
	be = I
aW:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(g == 15) != 0 {
		goto aX
	}
aY:
	ls = m.G1
	if ls == 0 {
		goto aZ
	}
	fz = b8
	fA = bc
	fB = bd
	fC = be
a0:
	lt = m.G1
	if lt == 0 {
		goto a1
	}
	b9 = fz
	ca = fA
	cb = fB
	cc = fC
a2:
	lv = m.G1
	if base.B2i32(lv == 0)|base.B2i32(g == 16) != 0 {
		goto a3
	}
a4:
	lx = m.G1
	if lx == 0 {
		goto a5
	}
	fE = b9
	fF = ca
a6:
	dC = fE
	cd = fF
	bf = cb
	dD = cc
g:
	ly = m.G1
	if ly == 0 {
		goto a7
	}
	ce = dC
	bg = dD
a8:
	lA = m.G1
	if base.B2i32(lA == 0)|base.B2i32(g == 17) != 0 {
		goto a9
	}
ba:
	lC = m.G1
	if lC == 0 {
		goto bb
	}
	ci = ce
	cj = cd
	dL = bf
	dM = bg
	dN = ay
	dO = J
bc:
	lR = m.G1
	if base.B2i32(lR == 0)|base.B2i32(g == 18) != 0 {
		goto bd
	}
	dP = ci
be:
	lU = m.G1
	if lU == 0 {
		goto bf
	}
	bk = dP
	ck = cj
	bl = dL
	bm = dM
	bn = dN
	bo = dO
	bp = y
bg:
	lX = m.G1
	if base.B2i32(lX == 0)|base.B2i32(g == 19) != 0 {
		goto bh
	}
	cn = ck
bi:
	mC = m.G1
	if base.B2i32(mC == 0)|base.B2i32(g == 20) != 0 {
		goto bj
	}
bk:
	dY = e
	dZ = bk
	co = cn
	d0 = bl
	d1 = bm
	d2 = bn
	d3 = bo
	d4 = bp
	d5 = A
	d6 = B
	d7 = C
	d8 = D
h:
	mE = m.G1
	if mE == 0 {
		goto bl
	}
	cp = dY
	cq = dZ
	cr = b
	cs = co
	ct = d0
	cu = d1
	cv = d2
	cw = d3
	cx = g
	cy = d4
	cz = d5
	cA = f
	cB = d6
	cC = d7
	cD = d8
i:
	mF = m.G1
	if base.B2i32(mF == 0)|base.B2i32(cx == 21) != 0 {
		goto bm
	}
bn:
	nb = m.G1
	if nb == 0 {
		goto bo
	}
	gh = cp
	gi = cq
	gj = cr
	gk = cs
	gl = ct
	gm = cu
	gn = cv
	gp = cw
	gq = cx
	gr = cy
	gs = cz
	gt = cA
	gu = cB
	gv = cC
	gw = cD
bp:
	nc = m.G1
	if base.B2i32(nc == 0)|base.B2i32(gq == 22) != 0 {
		goto bq
	}
br:
	nI = m.G1
	if nI == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 56
	gG = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = *(*int32)(unsafe.Add(a, uint32(z)))
	gI = *(*int32)(unsafe.Add(a, uint32(z)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	gK = *(*int32)(unsafe.Add(a, uint32(z)+16))
	gL = *(*int32)(unsafe.Add(a, uint32(z)+20))
	gM = *(*int32)(unsafe.Add(a, uint32(z)+24))
	gN = *(*int32)(unsafe.Add(a, uint32(z)+28))
	gO = *(*int32)(unsafe.Add(a, uint32(z)+32))
	gP = *(*int32)(unsafe.Add(a, uint32(z)+36))
	gQ = *(*int32)(unsafe.Add(a, uint32(z)+40))
	gR = *(*int32)(unsafe.Add(a, uint32(z)+44))
	gS = *(*int32)(unsafe.Add(a, uint32(z)+48))
	gT = *(*int32)(unsafe.Add(a, uint32(z)+52))
	gU = *(*int32)(unsafe.Add(a, uint32(z)+4))
	x = gH
	bq = gU
	eb = gI
	cF = gJ
	cG = gK
	ec = gL
	aT = gM
	aA = gN
	ed = gO
	aB = gP
	ee = gQ
	K = gR
	L = gS
	N = gT
	goto u
a:
	nJ = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = w
	nL = m.G2
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = nN + 4
	nO = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(F))) = h
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(F)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(F)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(F)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(F)+52)) = v
	nP = m.G2
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = nR + 56
	m.StepsLeft = c
	return 0
v:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g = g1
	goto w
x:
	g3 = m.G0
	ef = g3 - 224
	m.G0 = ef
	g4 = *(*int32)(unsafe.Add(a, uint32(x+204)))
	eg = x + 200
	g5 = *(*int32)(unsafe.Add(a, uint32(eg)))
	b = ef
	cH = eg
	U = g5
	f = g4
	goto y
z:
	m.StepsLeft = c - 1
	Fn11836(m, x)
	a = m.M
	c = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		h = x
		i = bq
		j = b
		k = cF
		l = cG
		n = cH
		o = aT
		p = aA
		q = U
		r = aB
		s = f
		t = K
		u = L
		v = N
		w = 0
		goto a
	}
	goto A
B:
	ei = x + 196
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	cI = ej
	aU = base.B2i32(ej != 146)
	br = ei
	goto C
D:
	if aU != 0 {
		d = x
		X = bq
		bC = cI
		eI = aU
		Y = br
		bD = aT
		aZ = aA
		H = U
		a0 = aB
		goto U
	}
	ek = x + 192
	ha = *(*int32)(unsafe.Add(a, uint32(ek)))
	aV = ha
	aW = ek
	goto E
F:
	m.StepsLeft = c - 1
	Fn11836(m, x)
	a = m.M
	c = m.StepsLeft
	el = 1
	hc = m.G1
	if hc == el {
		h = x
		i = aV
		j = b
		k = aW
		l = aU
		n = br
		o = aT
		p = aA
		q = U
		r = aB
		s = f
		t = K
		u = L
		v = N
		w = el
		goto a
	}
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 19498024
	em = x + 28
	he = *(*int32)(unsafe.Add(a, uint32(em)))
	en = he + 1
	*(*int32)(unsafe.Add(a, uint32(em))) = en
	hf = *(*int32)(unsafe.Add(a, uint32(x)))
	al = hf
	aX = en
	bs = x + 184
	goto I
J:
	m.StepsLeft = c - 1
	hh = Fn12029(m, x, bs)
	a = m.M
	c = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		h = x
		i = aV
		j = b
		k = aW
		l = al
		n = aX
		o = bs
		p = aA
		q = U
		r = aB
		s = f
		t = K
		u = L
		v = N
		w = 2
		goto a
	}
	cJ = hh
	goto K
L:
	eo = *(*int32)(unsafe.Add(a, uint32(aW)))
	ep = *(*int32)(unsafe.Add(a, uint32(x+188)))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eo - ep
	cK = *(*int32)(unsafe.Add(a, uint32(x+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ep - cK
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aV - cK
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f - U
	eq = U - cK
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eo - U
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eq
	nS = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = nW
	bt = cJ | 2
	bu = b + 40
	aC = b + 32
	aD = b + 24
	aE = b + 16
	aF = b + 8
	goto M
N:
	cL = 0
	hl = m.G1
	if hl == 2 {
		goto bt
	}
	bv = al
	cM = aX
	cN = bt
	cO = bu
	cP = aC
	cQ = aD
	cR = aE
	cS = aF
	er = cL
bu:
	hz = m.G1
	if hz == 2 {
		goto bv
	}
	es = cL
bw:
	hG = m.G1
	if hG == 0 {
		goto bx
	}
	am = er
	eu = cL
by:
	hH = m.G1
	if hH == 0 {
		goto bz
	}
bA:
	hJ = m.G1
	ex = 0
	if base.B2i32(hJ == ex)|base.B2i32(es == ex) != 0 {
		goto bB
	}
	ey = am
bC:
	P = ey
bD:
	hM = m.G1
	if hM == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hX = m.G1
	if hX == 1 {
		h = x
		i = bt
		j = b
		k = bu
		l = al
		n = aX
		o = aC
		p = aD
		q = aE
		r = aF
		s = f
		t = K
		u = L
		v = N
		w = 3
		goto a
	}
	aG = ez
	goto O
bt:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 36
	hp = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(hp)))
	hq = *(*int32)(unsafe.Add(a, uint32(V)))
	hr = *(*int32)(unsafe.Add(a, uint32(V)+8))
	hs = *(*int32)(unsafe.Add(a, uint32(V)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(V)+16))
	hu = *(*int32)(unsafe.Add(a, uint32(V)+20))
	hv = *(*int32)(unsafe.Add(a, uint32(V)+24))
	hw = *(*int32)(unsafe.Add(a, uint32(V)+28))
	hx = *(*int32)(unsafe.Add(a, uint32(V)+32))
	hy = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bv = hq
	cM = hy
	cN = hr
	cO = hs
	cP = ht
	cQ = hu
	cR = hv
	cS = hw
	er = hx
	goto bu
bF:
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = 0
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 4
	hT = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(W))) = bv
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = cM
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = cN
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = cO
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = cP
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = cQ
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = cR
	*(*int32)(unsafe.Add(a, uint32(W)+28)) = cS
	*(*int32)(unsafe.Add(a, uint32(W)+32)) = am
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 36
	ez = 0
	goto j
bv:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 4
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	es = hF
	goto bw
bx:
	et = *(*int32)(unsafe.Add(a, uint32(bv)))
	am = et
	eu = base.B2i32(et == 0)
	goto by
bz:
	if eu != 0 {
		goto k
	}
	hI = *(*int32)(unsafe.Add(a, uint32(am+4)))
	cT = *(*int32)(unsafe.Add(a, uint32(am+8)))
	ev = hI - cT
	ew = am + cT
	bw = (-12 - ew) & 3
	if uint32(ev) < uint32(bw) {
		goto k
	}
	if !(uint32(ev-bw) < 48) {
		*(*int32)(unsafe.Add(a, uint32(am+8))) = bw + cT + 48
		P = bw + (ew + 12)
		goto bD
	}
k:
	goto bA
bB:
	m.StepsLeft = c - 1
	hK = Fn11465(m, bv, 48, 4)
	a = m.M
	c = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		goto bF
	}
	ey = hK
	goto bC
bE:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = cM
	*(*uint16)(unsafe.Add(a, uint32(P)+2)) = uint16(cN)
	hN = 126
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(hN)
	nX = *(*int64)(unsafe.Add(a, uint32(cS)))
	*(*int64)(unsafe.Add(a, uint32(P)+40)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(cR)))
	*(*int64)(unsafe.Add(a, uint32(P)+32)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(cQ)))
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(cP)))
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(cO)))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = n1
	ez = P
	goto j
P:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 0
	aH = aG + 2
	aY = b + 176
	goto Q
R:
	eA = 0
	h0 = m.G1
	if h0 == 2 {
		goto bG
	}
	by = x
	af = aG
	cU = aY
	eB = eA
bH:
	h9 = m.G1
	if h9 == 2 {
		goto bI
	}
	eC = eA
bJ:
	ih = m.G1
	if ih == 0 {
		goto bK
	}
	cV = by
	bz = eB
bL:
	io = m.G1
	eF = 0
	if base.B2i32(io == eF)|base.B2i32(eC == eF) != 0 {
		goto bM
	}
	eG = af
bN:
	ir = m.G1
	if ir == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	iB = m.G1
	if iB == 1 {
		h = x
		i = aH
		j = b
		k = aG
		l = al
		n = aY
		o = aC
		p = aD
		q = aE
		r = aF
		s = f
		t = K
		u = L
		v = N
		w = 4
		goto a
	}
	bB = eH
	goto S
bG:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 16
	h4 = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(h4)))
	h5 = *(*int32)(unsafe.Add(a, uint32(bx)))
	h6 = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	h7 = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	h8 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	by = h5
	af = h8
	cU = h6
	eB = h7
	goto bH
bP:
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(it))) = 0
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + 4
	ix = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = cV
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = cU
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = bz
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 16
	eH = 0
	goto l
bI:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 4
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	eC = ig
	goto bJ
bK:
	ii = m.G0
	Q = ii - 32
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q))) = by
	eD = af + 40
	m.StepsLeft = c - 1
	ij = Fn12140(m, eD)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ij
	m.StepsLeft = c - 1
	ik = Fn12141(m, eD)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ik
	eE = 0
	*(*uint16)(unsafe.Add(a, uint32(Q)+18)) = uint16(eE)
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = eE
	il = *(*int32)(unsafe.Add(a, uint32(by+336)))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = il
	im = int32(*(*uint16)(unsafe.Add(a, uint32(af+2))))
	*(*uint16)(unsafe.Add(a, uint32(Q)+16)) = uint16(im)
	n2 = *(*int64)(unsafe.Add(a, uint32(af+8)))
	*(*int64)(unsafe.Add(a, uint32(Q)+20)) = n2
	in = *(*int32)(unsafe.Add(a, uint32(af+24)))
	cV = in
	bz = Q
	goto bL
bM:
	m.StepsLeft = c - 1
	ip = Fn12070(m, bz, cU, cV, af)
	a = m.M
	c = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		goto bP
	}
	eG = ip
	goto bN
bO:
	m.G0 = bz + 32
	eH = eG
	goto l
T:
	iD = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	iE = iD | bB
	*(*uint16)(unsafe.Add(a, uint32(aH))) = uint16(iE)
	dY = bB
	dZ = aH
	co = aG
	d0 = al
	d1 = aY
	d2 = aC
	d3 = aD
	d4 = aE
	d5 = aF
	d6 = K
	d7 = L
	d8 = N
	goto h
V:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 0
	bE = base.B2i32(bC != 154)
	goto W
X:
	if bE != 0 {
		e = d
		b3 = X
		dt = bC
		du = bE
		I = Y
		dv = bD
		dw = aZ
		y = H
		A = a0
		B = K
		C = L
		D = N
		goto e
	}
	n3 = *(*int64)(unsafe.Add(a, uint32(d+416)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n3
	iH = *(*int32)(unsafe.Add(a, uint32(d+444)))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = iH
	n4 = *(*int64)(unsafe.Add(a, uint32(d+436)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n4
	iI = *(*int32)(unsafe.Add(a, uint32(d+204)))
	iJ = *(*int32)(unsafe.Add(a, uint32(d+200)))
	bF = iJ
	bG = iI
	goto Y
Z:
	m.StepsLeft = c - 1
	Fn11836(m, d)
	a = m.M
	c = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		h = d
		i = X
		j = b
		k = bF
		l = bG
		n = Y
		o = bD
		p = aZ
		q = H
		r = a0
		s = f
		t = K
		u = L
		v = N
		w = 5
		goto a
	}
	goto aa
ab:
	iN = *(*int32)(unsafe.Add(a, uint32(d+196)))
	bH = base.B2i32(iN == 146)
	goto ac
ad:
	if bH != 0 {
		aI = bF
		a5 = bG
		c6 = bH
		bM = aZ
		bN = a0
		bO = K
		at = L
		au = N
		goto ai
	}
	eJ = d + 28
	iP = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = 1
	eL = iP + eK
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL
	iQ = *(*int32)(unsafe.Add(a, uint32(d+192)))
	eM = *(*int32)(unsafe.Add(a, uint32(d+188)))
	eN = iQ - eM
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eN
	iR = *(*int32)(unsafe.Add(a, uint32(d+172)))
	eO = eM - iR
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eO
	cE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cE
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(d+477))))
	iS = *(*int32)(unsafe.Add(a, uint32(d)))
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n5
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cE
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n6
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cE
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n7
	if eP == eK {
		goto bQ
	}
	eQ = 0
bR:
	if eP == 255 {
		goto bS
	}
	eR = eQ
bT:
	bI = eR
	a1 = eL
	bJ = iS
	a2 = b + 152
	an = b + 144
	ao = b + 136
	ap = b + 128
	aq = b + 120
	goto ae
bQ:
	eQ = 18
	goto bR
bS:
	eR = 32
	goto bT
af:
	cW = 0
	iU = m.G1
	if iU == 2 {
		goto bU
	}
	bK = bJ
	cX = a1
	cY = bI
	cZ = a2
	c0 = an
	c1 = ao
	c2 = ap
	c3 = aq
	eS = cW
bV:
	i8 = m.G1
	if i8 == 2 {
		goto bW
	}
	eT = cW
bX:
	jf = m.G1
	if jf == 0 {
		goto bY
	}
	ar = eS
	eV = cW
bZ:
	jg = m.G1
	if jg == 0 {
		goto b0
	}
b1:
	ji = m.G1
	eY = 0
	if base.B2i32(ji == eY)|base.B2i32(eT == eY) != 0 {
		goto b2
	}
	eZ = ar
b3:
	R = eZ
b4:
	jl = m.G1
	if jl == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	jw = m.G1
	if jw == 1 {
		h = d
		i = X
		j = b
		k = bI
		l = a1
		n = Y
		o = bJ
		p = a2
		q = H
		r = an
		s = f
		t = ao
		u = ap
		v = aq
		w = 6
		goto a
	}
	as = e0
	goto ag
bU:
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX - 36
	iY = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(iY)))
	iZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	i0 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	i1 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	i2 = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	i3 = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	i4 = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	i5 = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	i6 = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	i7 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bK = iZ
	cX = i7
	cY = i0
	cZ = i1
	c0 = i2
	c1 = i3
	c2 = i4
	c3 = i5
	eS = i6
	goto bV
b6:
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = 0
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr + 4
	js = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bK
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = cX
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = cY
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = cZ
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = c0
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = c1
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = c2
	*(*int32)(unsafe.Add(a, uint32(aa)+28)) = c3
	*(*int32)(unsafe.Add(a, uint32(aa)+32)) = ar
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv + 36
	e0 = 0
	goto m
bW:
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb - 4
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	eT = je
	goto bX
bY:
	eU = *(*int32)(unsafe.Add(a, uint32(bK)))
	ar = eU
	eV = base.B2i32(eU == 0)
	goto bZ
b0:
	if eV != 0 {
		goto n
	}
	jh = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	c4 = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	eW = jh - c4
	eX = ar + c4
	bL = (-12 - eX) & 3
	if uint32(eW) < uint32(bL) {
		goto n
	}
	if !(uint32(eW-bL) < 48) {
		*(*int32)(unsafe.Add(a, uint32(ar+8))) = bL + c4 + 48
		R = bL + (eX + 12)
		goto b4
	}
n:
	goto b1
b2:
	m.StepsLeft = c - 1
	jj = Fn11465(m, bK, 48, 4)
	a = m.M
	c = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		goto b6
	}
	eZ = jj
	goto b3
b5:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = cX
	*(*uint16)(unsafe.Add(a, uint32(R)+2)) = uint16(cY)
	jm = 142
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(jm)
	n8 = *(*int64)(unsafe.Add(a, uint32(c3)))
	*(*int64)(unsafe.Add(a, uint32(R)+40)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(c2)))
	*(*int64)(unsafe.Add(a, uint32(R)+32)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(c1)))
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(c0)))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(cZ)))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = oc
	e0 = R
	goto m
ah:
	jy = *(*int32)(unsafe.Add(a, uint32(d+336)))
	if jy == 19489852 {
		goto b7
	}
	e1 = a1
b8:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if a3 == -1 {
		cp = d
		cq = X
		cr = b
		cs = as
		ct = e1
		cu = Y
		cv = a3
		cw = a2
		cx = g
		cy = H
		cz = an
		cA = f
		cB = ao
		cC = ap
		cD = aq
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	e2 = base.B2i32(a4&31 == 0)
	if a4&31 == 0 {
		bZ = d
		dl = X
		b0 = as
		fp = a4
		dm = Y
		fq = a3
		dn = e2
		do = H
		dp = an
		dq = ao
		dr = ap
		ds = aq
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a4 + 4
	e3 = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e3
	e = d
	b3 = X
	dt = as
	du = e3
	I = Y
	dv = a3
	dw = e2
	y = H
	A = an
	B = ao
	C = ap
	D = aq
	goto e
b7:
	c5 = as + 2
	jz = int32(*(*uint16)(unsafe.Add(a, uint32(c5))))
	jA = jz | 8
	*(*uint16)(unsafe.Add(a, uint32(c5))) = uint16(jA)
	e1 = c5
	goto b8
aj:
	m.StepsLeft = c - 1
	Fn11836(m, d)
	a = m.M
	c = m.StepsLeft
	jC = m.G1
	if jC == 1 {
		h = d
		i = X
		j = b
		k = aI
		l = a5
		n = Y
		o = c6
		p = bM
		q = H
		r = bN
		s = f
		t = bO
		u = at
		v = au
		w = 7
		goto a
	}
	goto ak
al:
	e4 = d + 28
	jE = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = jE + 1
	*(*int32)(unsafe.Add(a, uint32(e4))) = e5
	jF = *(*int32)(unsafe.Add(a, uint32(d)))
	bP = d + 184
	a6 = e5
	av = jF
	goto am
an:
	m.StepsLeft = c - 1
	jH = Fn12029(m, d, bP)
	a = m.M
	c = m.StepsLeft
	jI = m.G1
	if jI == 1 {
		h = d
		i = bP
		j = b
		k = aI
		l = a5
		n = a6
		o = av
		p = bM
		q = H
		r = bN
		s = f
		t = bO
		u = at
		v = au
		w = 8
		goto a
	}
	c7 = jH
	goto ao
ap:
	e6 = *(*int32)(unsafe.Add(a, uint32(d+192)))
	c8 = *(*int32)(unsafe.Add(a, uint32(d+188)))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e6 - c8
	c9 = *(*int32)(unsafe.Add(a, uint32(d+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c8 - c9
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a5 - aI
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aI - c9
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f - H
	e7 = H - c9
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e7
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = e6 - H
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e7
	od = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = oh
	bQ = c7 | 2
	bR = b + 72
	aJ = b + 80
	aK = b - -64
	aL = b + 56
	aM = b + 48
	a7 = c8
	goto aq
ar:
	da = 0
	jL = m.G1
	if jL == 2 {
		goto b9
	}
	bS = av
	db = a6
	dc = bQ
	dd = aJ
	de = bR
	df = aK
	dg = aL
	dh = aM
	e8 = da
ca:
	jZ = m.G1
	if jZ == 2 {
		goto cb
	}
	e9 = da
cc:
	j6 = m.G1
	if j6 == 0 {
		goto cd
	}
	aw = e8
	fb = da
ce:
	j7 = m.G1
	if j7 == 0 {
		goto cf
	}
cg:
	j9 = m.G1
	fe = 0
	if base.B2i32(j9 == fe)|base.B2i32(e9 == fe) != 0 {
		goto ch
	}
	ff = aw
ci:
	S = ff
cj:
	kc = m.G1
	if kc == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	kn = m.G1
	if kn == 1 {
		h = d
		i = bQ
		j = b
		k = bR
		l = aJ
		n = a6
		o = av
		p = aK
		q = aL
		r = aM
		s = f
		t = a7
		u = at
		v = au
		w = 9
		goto a
	}
	aN = fg
	goto as
b9:
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO - 36
	jP = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(jP)))
	jQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	jR = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	jS = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	jT = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	jU = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	jV = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	jW = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	jX = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	jY = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bS = jQ
	db = jY
	dc = jR
	dd = jS
	de = jT
	df = jU
	dg = jV
	dh = jW
	e8 = jX
	goto ca
cl:
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = 0
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + 4
	kj = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = bS
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = dc
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = dd
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = de
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = df
	*(*int32)(unsafe.Add(a, uint32(ac)+24)) = dg
	*(*int32)(unsafe.Add(a, uint32(ac)+28)) = dh
	*(*int32)(unsafe.Add(a, uint32(ac)+32)) = aw
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km + 36
	fg = 0
	goto o
cb:
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 - 4
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	e9 = j5
	goto cc
cd:
	fa = *(*int32)(unsafe.Add(a, uint32(bS)))
	aw = fa
	fb = base.B2i32(fa == 0)
	goto ce
cf:
	if fb != 0 {
		goto p
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	di = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	fc = j8 - di
	fd = aw + di
	bT = (-12 - fd) & 3
	if uint32(fc) < uint32(bT) {
		goto p
	}
	if !(uint32(fc-bT) < 48) {
		*(*int32)(unsafe.Add(a, uint32(aw+8))) = bT + di + 48
		S = bT + (fd + 12)
		goto cj
	}
p:
	goto cg
ch:
	m.StepsLeft = c - 1
	ka = Fn11465(m, bS, 48, 4)
	a = m.M
	c = m.StepsLeft
	kb = m.G1
	if kb == 1 {
		goto cl
	}
	ff = ka
	goto ci
ck:
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = db
	*(*uint16)(unsafe.Add(a, uint32(S)+2)) = uint16(dc)
	kd = 126
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(kd)
	oi = *(*int64)(unsafe.Add(a, uint32(dh)))
	*(*int64)(unsafe.Add(a, uint32(S)+40)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(dg)))
	*(*int64)(unsafe.Add(a, uint32(S)+32)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(df)))
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(de)))
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(dd)))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = om
	fg = S
	goto o
at:
	aO = aN + 2
	a8 = b + 176
	goto au
av:
	fh = 0
	kq = m.G1
	if kq == 2 {
		goto cm
	}
	bV = d
	ag = aN
	dj = a8
	fi = fh
cn:
	kz = m.G1
	if kz == 2 {
		goto co
	}
	fj = fh
cp:
	kG = m.G1
	if kG == 0 {
		goto cq
	}
	dk = bV
	bW = fi
cr:
	kN = m.G1
	fm = 0
	if base.B2i32(kN == fm)|base.B2i32(fj == fm) != 0 {
		goto cs
	}
	fn = ag
ct:
	kQ = m.G1
	if kQ == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	k0 = m.G1
	if k0 == 1 {
		h = d
		i = aO
		j = b
		k = aN
		l = aJ
		n = a8
		o = av
		p = aK
		q = aL
		r = aM
		s = f
		t = a7
		u = at
		v = au
		w = 10
		goto a
	}
	bY = fo
	goto aw
cm:
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt - 16
	ku = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(ku)))
	kv = *(*int32)(unsafe.Add(a, uint32(bU)))
	kw = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	kx = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	ky = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	bV = kv
	ag = ky
	dj = kw
	fi = kx
	goto cn
cv:
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = 0
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV + 4
	kW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = dk
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = dj
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = bW
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ + 16
	fo = 0
	goto q
co:
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC - 4
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	fj = kF
	goto cp
cq:
	kH = m.G0
	T = kH - 32
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T))) = bV
	fk = ag + 40
	m.StepsLeft = c - 1
	kI = Fn12140(m, fk)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = kI
	m.StepsLeft = c - 1
	kJ = Fn12141(m, fk)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = kJ
	fl = 0
	*(*uint16)(unsafe.Add(a, uint32(T)+18)) = uint16(fl)
	*(*int32)(unsafe.Add(a, uint32(T)+28)) = fl
	kK = *(*int32)(unsafe.Add(a, uint32(bV+336)))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = kK
	kL = int32(*(*uint16)(unsafe.Add(a, uint32(ag+2))))
	*(*uint16)(unsafe.Add(a, uint32(T)+16)) = uint16(kL)
	on = *(*int64)(unsafe.Add(a, uint32(ag+8)))
	*(*int64)(unsafe.Add(a, uint32(T)+20)) = on
	kM = *(*int32)(unsafe.Add(a, uint32(ag+24)))
	dk = kM
	bW = T
	goto cr
cs:
	m.StepsLeft = c - 1
	kO = Fn12070(m, bW, dj, dk, ag)
	a = m.M
	c = m.StepsLeft
	kP = m.G1
	if kP == 1 {
		goto cv
	}
	fn = kO
	goto ct
cu:
	m.G0 = bW + 32
	fo = fn
	goto q
ax:
	k2 = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	k3 = k2 | bY
	*(*uint16)(unsafe.Add(a, uint32(aO))) = uint16(k3)
	dY = bY
	dZ = aO
	co = aN
	d0 = aJ
	d1 = a8
	d2 = av
	d3 = aK
	d4 = aL
	d5 = aM
	d6 = a7
	d7 = at
	d8 = au
	goto h
az:
	b1 = bZ + 156
	b2 = b + 168
	goto aA
aB:
	m.StepsLeft = c - 1
	Fn11573(m, b1, b2, b0)
	a = m.M
	c = m.StepsLeft
	k6 = m.G1
	if k6 == 1 {
		h = bZ
		i = dl
		j = b
		k = b0
		l = b1
		n = dm
		o = b2
		p = dn
		q = do
		r = dp
		s = f
		t = dq
		u = dr
		v = ds
		w = 11
		goto a
	}
	goto aC
aD:
	fr = b3 + 1
	fs = fr
	ad = fr & 65535
	J = e + 156
	goto aE
aF:
	ax = *(*int32)(unsafe.Add(a, uint32(I)))
	k9 = base.B2i32(ax == 1)
	if ax == 1 {
		dA = k9
		ah = ax
		ay = aP
		goto f
	}
	ft = base.B2i32(ax == 146)
	if ax == 146 {
		dA = ft
		ah = ax
		ay = aP
		goto f
	}
	dx = ft
	dy = ax
	goto aG
aH:
	m.StepsLeft = c - 1
	lb = Fn11957(m, e, ad)
	a = m.M
	c = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		h = e
		i = dx
		j = b
		k = dy
		l = ad
		n = I
		o = aP
		p = J
		q = y
		r = A
		s = f
		t = B
		u = C
		v = D
		w = 12
		goto a
	}
	O = lb
	goto aI
aJ:
	fu = base.B2i32(O == 0)
	if O == 0 {
		b4 = fu
		b5 = O
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if a9 == -1 {
		cp = e
		cq = fu
		cr = b
		cs = O
		ct = ad
		cu = I
		cv = a9
		cw = J
		cx = g
		cy = y
		cz = A
		cA = f
		cB = B
		cC = C
		cD = D
		goto i
	}
	dz = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if dz&31 == 0 {
		ba = b + 168
		b6 = a9
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dz + 4
	fv = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fv
	b4 = fv
	b5 = O
	aP = a9
	goto c
aL:
	m.StepsLeft = c - 1
	Fn11573(m, J, ba, O)
	a = m.M
	c = m.StepsLeft
	lf = m.G1
	if lf == 1 {
		h = e
		i = ba
		j = b
		k = O
		l = ad
		n = I
		o = b6
		p = J
		q = y
		r = A
		s = f
		t = B
		u = C
		v = D
		w = 13
		goto a
	}
	goto aM
aN:
	li = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = li
	oo = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = oo
	b7 = base.B2i32(ah == 1)
	goto aO
aP:
	if b7 != 0 {
		fz = b7
		fA = ah
		fB = ad
		fC = I
		goto a0
	}
	bb = base.B2i32(ah != 146)
	goto aQ
aR:
	fw = lk
	goto aS
aT:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(g == 14) != 0 {
		goto cw
	}
cx:
	ln = m.G1
	if ln == 0 {
		dC = bb
		cd = ah
		bf = ad
		dD = I
		goto g
	}
	goto aU
cw:
	m.StepsLeft = c - 1
	Fn11836(m, e)
	a = m.M
	c = m.StepsLeft
	lm = m.G1
	if lm == 1 {
		h = e
		i = bb
		j = b
		k = ah
		l = ad
		n = I
		o = ay
		p = J
		q = y
		r = A
		s = f
		t = B
		u = C
		v = D
		w = 14
		goto a
	}
	goto cx
aV:
	fx = *(*int32)(unsafe.Add(a, uint32(e+192)))
	lp = *(*int32)(unsafe.Add(a, uint32(e+172)))
	b8 = e + 4
	bc = fx
	bd = fx - lp
	be = e + 276
	goto aW
aX:
	m.StepsLeft = c - 1
	Fn11531(m, b8, be, bd, 0, 255)
	a = m.M
	c = m.StepsLeft
	lr = m.G1
	if lr == 1 {
		h = e
		i = b8
		j = b
		k = bc
		l = bd
		n = be
		o = ay
		p = J
		q = y
		r = A
		s = f
		t = B
		u = C
		v = D
		w = 15
		goto a
	}
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(e+184))) = 0
	fy = e + 188
	*(*int32)(unsafe.Add(a, uint32(fy))) = bc
	dC = fy
	cd = bc
	bf = bd
	dD = be
	goto g
a1:
	lu = *(*int32)(unsafe.Add(a, uint32(e+172)))
	b9 = e + 4
	ca = f - y
	cb = y - lu
	cc = e + 276
	goto a2
a3:
	m.StepsLeft = c - 1
	Fn11531(m, b9, cc, cb, ca, 255)
	a = m.M
	c = m.StepsLeft
	lw = m.G1
	if lw == 1 {
		h = e
		i = b9
		j = b
		k = ca
		l = cb
		n = cc
		o = ay
		p = J
		q = y
		r = A
		s = f
		t = B
		u = C
		v = D
		w = 16
		goto a
	}
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	fD = e + 192
	dB = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dB
	fE = fD
	fF = dB
	goto a6
a7:
	lz = *(*int32)(unsafe.Add(a, uint32(e)))
	ce = lz
	bg = b + 168
	goto a8
a9:
	m.StepsLeft = c - 1
	Fn11574(m, J, ce, bg)
	a = m.M
	c = m.StepsLeft
	lB = m.G1
	if lB == 1 {
		h = e
		i = ce
		j = b
		k = cd
		l = bf
		n = bg
		o = ay
		p = J
		q = y
		r = A
		s = f
		t = B
		u = C
		v = D
		w = 17
		goto a
	}
	goto ba
bb:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bh == 0 {
		goto cy
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)+172))
	cf = 0
	aQ = 2
cz:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cg = *(*int32)(unsafe.Add(a, uint32(dE+cf<<2)))
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(cg))))
	switch ch - 48 {
	case 0:
		goto cA
	case 1:
		E = ch
		goto b
	default:
	}
	if ch != 142 {
		gh = e
		gi = cf
		gj = b
		gk = aQ
		gl = ch
		gm = cg
		gn = bh
		gp = dE
		gq = g
		gr = y
		gs = A
		gt = f
		gu = B
		gv = C
		gw = D
		goto bp
	}
	fG = cg + 2
	lD = int32(*(*uint16)(unsafe.Add(a, uint32(fG))))
	fH = lD | 18
	*(*uint16)(unsafe.Add(a, uint32(fG))) = uint16(fH)
	dJ = aQ
	fR = fH
cB:
	dK = cf + 1
	lQ = base.B2i32(bh != dK)
	if bh != dK {
		cf = dK
		aQ = dJ
		goto cz
	}
	fS = dJ
	fT = fR
	fU = lQ
	fV = dE
cC:
	ci = b + 176
	cj = fS
	dL = fT
	dM = fU
	dN = bh
	dO = fV
	goto bc
cy:
	fS = 2
	fT = bf
	fU = bg
	fV = J
	goto cC
d:
	dJ = dH | 8192
	fR = dI
	goto cB
b:
	dH = aQ & 65533
	dI = E
	goto d
cA:
	bi = *(*int32)(unsafe.Add(a, uint32(cg+24)))
	lE = base.B2i32(bi == 0)
	if bi == 0 {
		E = lE
		goto b
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bi+16)))
	lF = base.B2i32(fI != 1)
	if fI != 1 {
		E = lF
		goto b
	}
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(bi+2))))
	fJ = lG & 8
	if fJ != 0 {
		E = fJ
		goto b
	}
	lH = *(*int32)(unsafe.Add(a, uint32(bi+20)))
	dF = *(*int32)(unsafe.Add(a, uint32(lH)))
	lI = base.B2i32(dF == 0)
	if dF == 0 {
		E = lI
		goto b
	}
	ai = dF
cD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if aR != 11 {
		goto cE
	}
	fM = *(*int32)(unsafe.Add(a, uint32(ai+28)))
	if fM != 0 {
		E = fM
		goto b
	}
	fN = *(*int32)(unsafe.Add(a, uint32(ai+32)))
	if fN != 0 {
		E = fN
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, uint32(ai+36)))
	if fO != 0 {
		E = fO
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ai+24)))
	lL = base.B2i32(bj == 0)
	if bj == 0 {
		E = lL
		goto b
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bj+16)))
	lM = base.B2i32(fP != 1)
	if fP != 1 {
		E = lM
		goto b
	}
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(bj+2))))
	dG = lN & 8
	if dG != 0 {
		E = dG
		goto b
	}
	lO = *(*int32)(unsafe.Add(a, uint32(bj+20)))
	fQ = *(*int32)(unsafe.Add(a, uint32(lO)))
	if fQ != 0 {
		ai = fQ
		goto cD
	}
	E = dG
	goto b
cF:
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(ai+2))))
	if lP&32 != 0 {
		dH = aQ
		dI = aR
		goto d
	}
	E = aR
	goto b
cE:
	if aR == 86 {
		goto cF
	}
	lJ = base.B2i32(aR != 142)
	if aR != 142 {
		E = lJ
		goto b
	}
	fK = ai + 2
	lK = int32(*(*uint16)(unsafe.Add(a, uint32(fK))))
	fL = lK | 18
	*(*uint16)(unsafe.Add(a, uint32(fK))) = uint16(fL)
	dH = aQ
	dI = fL
	goto d
bd:
	m.StepsLeft = c - 1
	lS = Fn12029(m, e, ci)
	a = m.M
	c = m.StepsLeft
	lT = m.G1
	if lT == 1 {
		h = e
		i = ci
		j = b
		k = cj
		l = dL
		n = dM
		o = dN
		p = dO
		q = y
		r = A
		s = f
		t = B
		u = C
		v = D
		w = 18
		goto a
	}
	dP = lS
	goto be
bf:
	fW = e + 28
	lV = *(*int32)(unsafe.Add(a, uint32(fW)))
	fX = lV + 1
	*(*int32)(unsafe.Add(a, uint32(fW))) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fY - y
	fZ = *(*int32)(unsafe.Add(a, uint32(e+172)))
	f0 = y - fZ
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f - y
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fY - f1
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f1 - fZ
	lW = *(*int32)(unsafe.Add(a, uint32(e)))
	op = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = or
	os = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = os
	bk = (dP | cj) & 65535
	ck = b + 112
	bl = lW
	bm = fX
	bn = b + 104
	bo = b + 96
	bp = b + 88
	goto bg
bh:
	dQ = 0
	lY = m.G1
	if lY == 2 {
		goto cG
	}
	cl = bl
	dR = bm
	dS = bk
	dT = ck
	dU = bn
	dV = bo
	dW = bp
	f2 = dQ
cH:
	md = m.G1
	if md == 2 {
		goto cI
	}
	f3 = dQ
cJ:
	mk = m.G1
	if mk == 0 {
		goto cK
	}
	az = f2
	f5 = dQ
cL:
	ml = m.G1
	if ml == 0 {
		goto cM
	}
cN:
	mn = m.G1
	f8 = 0
	if base.B2i32(mn == f8)|base.B2i32(f3 == f8) != 0 {
		goto cO
	}
	f9 = az
cP:
	ae = f9
cQ:
	mq = m.G1
	if mq == 0 {
		goto cR
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	mB = m.G1
	if mB == 1 {
		h = e
		i = bk
		j = b
		k = ck
		l = bl
		n = bm
		o = bn
		p = bo
		q = bp
		r = A
		s = f
		t = B
		u = C
		v = D
		w = 19
		goto a
	}
	cn = ga
	goto bi
cG:
	lZ = m.G2
	l2 = m.G2
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l3 - 32
	l4 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(l4)))
	l5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	l6 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	l7 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	l8 = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	l9 = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	ma = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	mb = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	mc = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cl = l5
	dR = mc
	dS = l6
	dT = l7
	dU = l8
	dV = l9
	dW = ma
	f2 = mb
	goto cH
cS:
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = 0
	mu = m.G2
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = mw + 4
	mx = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = cl
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = dR
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = dS
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = dT
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = dU
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = dV
	*(*int32)(unsafe.Add(a, uint32(ak)+24)) = dW
	*(*int32)(unsafe.Add(a, uint32(ak)+28)) = az
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA + 32
	ga = 0
	goto r
cI:
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg - 4
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	f3 = mj
	goto cJ
cK:
	f4 = *(*int32)(unsafe.Add(a, uint32(cl)))
	az = f4
	f5 = base.B2i32(f4 == 0)
	goto cL
cM:
	if f5 != 0 {
		goto s
	}
	mm = *(*int32)(unsafe.Add(a, uint32(az+4)))
	dX = *(*int32)(unsafe.Add(a, uint32(az+8)))
	f6 = mm - dX
	f7 = az + dX
	cm = (-12 - f7) & 3
	if uint32(f6) < uint32(cm) {
		goto s
	}
	if !(uint32(f6-cm) < 40) {
		*(*int32)(unsafe.Add(a, uint32(az+8))) = cm + dX + 40
		ae = cm + (f7 + 12)
		goto cQ
	}
s:
	goto cN
cO:
	m.StepsLeft = c - 1
	mo = Fn11465(m, cl, 40, 4)
	a = m.M
	c = m.StepsLeft
	mp = m.G1
	if mp == 1 {
		goto cS
	}
	f9 = mo
	goto cP
cR:
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = dR
	*(*uint16)(unsafe.Add(a, uint32(ae)+2)) = uint16(dS)
	mr = 85
	*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(mr)
	ot = *(*int64)(unsafe.Add(a, uint32(dW)))
	*(*int64)(unsafe.Add(a, uint32(ae)+32)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(dV)))
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(dU)))
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(dT)))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = ow
	ga = ae
	goto r
bj:
	m.StepsLeft = c - 1
	Fn12081(m, e, cn)
	a = m.M
	c = m.StepsLeft
	mD = m.G1
	if mD == 1 {
		h = e
		i = bk
		j = b
		k = cn
		l = bl
		n = bm
		o = bn
		p = bo
		q = bp
		r = A
		s = f
		t = B
		u = C
		v = D
		w = 20
		goto a
	}
	goto bk
bl:
	m.G0 = b + 224
	m.StepsLeft = c
	return co
bm:
	gb = 0
	mG = m.G1
	if mG == 2 {
		goto cT
	}
	gc = gb
cU:
	mN = m.G1
	if mN == 2 {
		goto cV
	}
	gd = gb
cW:
	mU = m.G1
	if mU == 0 {
		goto cX
	}
	d9 = gc
cY:
	mW = m.G1
	ge = 0
	if base.B2i32(mW == ge)|base.B2i32(gd == ge) != 0 {
		goto cZ
	}
c0:
	mZ = m.G1
	if mZ == 0 {
		goto c1
	}
c2:
	na = m.G1
	if na == 1 {
		h = cp
		i = cq
		j = cr
		k = cs
		l = ct
		n = cu
		o = cv
		p = cw
		q = cy
		r = cz
		s = cA
		t = cB
		u = cC
		v = cD
		w = 21
		goto a
	}
	goto bn
cT:
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ - 4
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	gc = mM
	goto cU
c3:
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = 0
	m2 = m.G2
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	gg = 4
	*(*int32)(unsafe.Add(a, uint32(m2))) = m4 + gg
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = d9
	m7 = m.G2
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = m9 + gg
	goto c2
cV:
	mO = m.G2
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mQ - 4
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	gd = mT
	goto cW
cX:
	mV = *(*int32)(unsafe.Add(a, _consts[29]))
	d9 = mV
	goto cY
cZ:
	gf = 1
	m.StepsLeft = c - 1
	mX = Fn12537(m, 17003747, 33, gf, d9)
	a = m.M
	c = m.StepsLeft
	mY = m.G1
	if mY == gf {
		goto c3
	}
	goto c0
c1:
	m.StepsLeft = c - 1
	Fn12384(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	gx = 0
	nd = m.G1
	if nd == 2 {
		goto c4
	}
	gy = gx
c5:
	nk = m.G1
	if nk == 2 {
		goto c6
	}
	gz = gx
c7:
	nr = m.G1
	if nr == 0 {
		goto c8
	}
	ea = gy
c9:
	nt = m.G1
	gA = 0
	if base.B2i32(nt == gA)|base.B2i32(gz == gA) != 0 {
		goto da
	}
db:
	nw = m.G1
	if nw == 0 {
		goto dc
	}
dd:
	nH = m.G1
	if nH == 1 {
		h = gh
		i = gi
		j = gj
		k = gk
		l = gl
		n = gm
		o = gn
		p = gp
		q = gr
		r = gs
		s = gt
		t = gu
		u = gv
		v = gw
		w = 22
		goto a
	}
	goto br
c4:
	ne = m.G2
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = ng - 4
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	gy = nj
	goto c5
de:
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = 0
	nz = m.G2
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	gB = 4
	*(*int32)(unsafe.Add(a, uint32(nz))) = nB + gB
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(nD))) = ea
	nE = m.G2
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nE))) = nG + gB
	goto dd
c6:
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn - 4
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	gz = nq
	goto c7
c8:
	ns = m.G0
	aS = ns - 16
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = 5033
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = 16808179
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = 16909505
	*(*int32)(unsafe.Add(a, uint32(aS))) = 16983646
	ea = aS
	goto c9
da:
	m.StepsLeft = c - 1
	nu = Fn12531(m, 20085344, 17012581, ea)
	a = m.M
	c = m.StepsLeft
	nv = m.G1
	if nv == 1 {
		goto de
	}
	goto db
dc:
	m.StepsLeft = c - 1
	Fn12384(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, hk, hl, hm, hn, ho, f, hp, hq, hr, hs, ht, hu, hv, hw, hx int32
	var hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, j, i, ai, d, bz int32
	var eh, bA, cR, cS, bB, cT, ei, ej, ek, cU, cV, cW, aj, ak, al, hJ int32
	var hK, hL, hM, hN, hO, hP, o, hQ, hR, el, cX, k, hS, bC, bD, bE int32
	var bF, em, cY, bG, cZ, en, hT, c0, eo, hU, hV, ep, eq, hW, er, c1 int32
	var es, c2, et, eu, ev, ew, ex, ey, ez, eA, c3, c4, bH, eB, c5, c6 int32
	var c7, q, c8, hX, c9, N, eC, Y, eD, eE, eF, eG, eH, eI, eJ, bI int32
	var eK, eL, bJ, da, eM, eN, db, dc, be, bf, eO, bg, bK, bL, bM, eP int32
	var dd, aD, am, eQ, eR, eS, eT, an, ao, aE, eU, S, eV, eW, bN, ap int32
	var aq, ar, hY, de, bO, bP, bQ, L, hZ, T, h0, eX, h1, h2, h3, h4 int32
	var h5, h6, h7, eY, h8, eZ, e0, h9, ia, e1, ib, ic, e2, id, ie, e3 int32
	var e4, ig, ih, ii, df, ij, e5, ik, il, im, in, io, ip, iq, bh, ir int32
	var aF, is, e6, dg, bR, it, e7, iu, iv, e8, bi, bS, bj, iw, dh, ix int32
	var iy, bT, e9, fa, iz, fb, fc, fd, fe, aV, di, Z, dj, iA, iB, ff int32
	var bU, bV, bW, as, bX, at, iC, iD, iE, iF, iG, iH, iI, iJ, fg, iK int32
	var fh, fi, iL, iM, fj, iN, iO, fk, iP, iQ, fl, fm, iR, iS, iT, dk int32
	var iU, fn, iV, iW, iX, iY, iZ, i0, i1, bk, i2, bY, i3, fo, fp, dl int32
	var bZ, fq, dm, fr, dn, i4, i5, i6, b0, b1, b2, i7, i8, bl, au, aW int32
	var aX, aY, aZ, a0, i9, fs, ft, ja, c, fu, l, aG, do, dp, dq, b3 int32
	var fv, b4, b5, b6, b7, jb, fw, b8, dr, jc, fx, jd, fy, ds, b9, fz int32
	var ca, fA, fB, fC, a1, fD, cb, bm, je, dt, fE, fF, du, a2, jf, jg int32
	var jh, cc, ji, bn, jj, jk, jl, jm, jn, aH, jo, jp, jq, jr, js, jt int32
	var ju, aI, dv, dw, fG, fH, fI, fJ, jv, jw, jx, jy, jz, jA, jB, fK int32
	var jC, jD, fL, fM, fN, dx, dy, av, dz, jE, dA, jF, jG, dB, dC, jH int32
	var fO, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, aJ, jR, jS, jT, jU, cd int32
	var jV, dD, fP, fQ, dE, fR, fS, fT, jW, r, fU, e, ce, dF, dG, dH int32
	var p, jX, jY, cf, jZ, fV, fW, V, aw, aa, ab, ax, fX, O, fY, fZ int32
	var bo, ac, dI, ad, j0, dJ, cg, a3, ch, P, j1, Q, j2, j3, j4, W int32
	var j5, j6, f0, f1, ci, cj, j7, bp, j8, j9, ka, kb, kc, aK, kd, ke int32
	var kf, kg, kh, ki, kj, aL, dK, dL, f2, f3, f4, f5, kk, kl, km, kn int32
	var ko, kp, kq, f6, kr, ks, f7, f8, f9, dM, dN, ay, dO, kt, dP, ku int32
	var kv, dQ, dR, kw, ga, kx, ky, kz, kA, kB, kC, kD, kE, kF, aM, kG int32
	var kH, kI, kJ, gb, a4, kK, gc, dS, ck, kL, gd, kM, kN, ge, bq, cl int32
	var kO, gf, kP, kQ, gg, gh, kR, gi, gj, a5, gk, gl, ae, dT, dU, kS int32
	var kT, gm, cm, cn, co, cp, cq, br, kU, kV, kW, cr, kX, gn, gp, gq int32
	var dV, cs, gr, gs, dW, kY, kZ, k0, ct, cu, cv, k1, k2, bs, az, a6 int32
	var a7, a8, a9, ba, k3, gt, gu, gv, dX, k4, gw, dY, gx, gy, gz, gA int32
	var gB, gC, gD, gE, gF, gG, gH, k5, gI, gJ, aN, af, aA, aB, aO, gK int32
	var X, gL, gM, bt, aP, dZ, aQ, k6, d0, d1, gN, gO, bb, R, k7, k8 int32
	var cw, U, k9, la, lb, ag, lc, ld, gP, gQ, cx, cy, le, bu, lf, lg int32
	var lh, li, lj, aR, lk, ll, lm, ln, lo, lp, lq, aS, d2, d3, gR, gS int32
	var gT, gU, lr, ls, lt, lu, lv, lw, lx, gV, ly, lz, gW, gX, gY, d4 int32
	var d5, aC, d6, lA, d7, lB, lC, d8, d9, lD, gZ, lE, lF, lG, lH, lI int32
	var lJ, lK, lL, lM, aT, lN, lO, lP, lQ, g0, cz, lR, cA, lS, g1, g2 int32
	var bc, g3, g4, ah, ea, eb, lT, lU, g5, cB, cC, cD, cE, cF, bv, lV int32
	var lW, lX, cG, lY, g6, g7, g8, cH, bw, g9, ha, cI, lZ, l5, l6, cJ int32
	var bx, by, l7, l8, l9, hb, cK, hc, hd, ec, ed, ma, he, mb, mc, hf int32
	var ee, ef, cL, md, hg, me, mf, hh, bd, cM, cN, cO, cP, cQ, mg, hi int32
	var mh, hj, g, mi, s, t, u, v, w, x, y, z, A, B, C, D int32
	var E, F, G, H, I, J, K, mj, mk, ml, mm, mn, mo, h, mp, mq int32
	var mr int32
	var ms, mt, mu, mv, mw, aU, mx, my, mz, eg, mA, mB, mC, mD, mE, mF int64
	var mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS int64
	n = 0
	hk = m.G1
	if hk == 2 {
		goto v
	}
	j = l0
	i = l1
	ai = l2
	d = l3
	bz = l4
	eh = n
	bA = n
	cR = n
	cS = n
	bB = n
	cT = n
	ei = n
	ej = n
	ek = n
	cU = n
	cV = n
	cW = n
	aj = n
	ak = n
	al = n
w:
	hJ = m.G1
	if hJ == 2 {
		goto x
	}
	o = n
y:
	hQ = m.G1
	if hQ == 0 {
		goto z
	}
	cX = eh
	k = ei
A:
	hS = m.G1
	if hS == 0 {
		goto B
	}
	c3 = ai
	c4 = cX
	bH = bA
	eB = cR
	c5 = cS
	c6 = bB
	c7 = cT
	q = ej
	c8 = ek
C:
	hX = m.G1
	if hX == 0 {
		goto D
	}
	aD = c3
	am = bz
	eQ = c4
	eR = bH
	eS = eB
	eT = c7
	an = c8
	ao = cU
	aE = cV
E:
	eU = j
	S = eQ
	eV = eR
	eW = eS
	bN = c5
	ap = c6
	aq = eT
	ar = cW
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hY = m.G1
	if hY == 0 {
		goto G
	}
	bP = eU
	bQ = eV
	L = eW
H:
	hZ = m.G1
	if hZ == 0 {
		goto I
	}
	T = bP
J:
	h0 = m.G1
	eX = 0
	if base.B2i32(h0 == eX)|base.B2i32(o == eX) != 0 {
		goto K
	}
	aF = bQ
L:
	is = m.G1
	if is == 0 {
		goto M
	}
	bR = bN
N:
	it = m.G1
	if it == 0 {
		goto O
	}
	bi = T
	bS = aF
	bj = bR
P:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(o == 1) != 0 {
		goto Q
	}
R:
	iy = m.G1
	if iy == 0 {
		goto S
	}
	bT = bi
	e9 = bS
	fa = bj
T:
	iz = m.G1
	if iz == 0 {
		goto U
	}
	fb = fa
	fc = aq
V:
	fd = S
	fe = e9
	aV = fb
	di = ap
	Z = fc
	dj = ar
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iA = m.G1
	if iA == 0 {
		goto X
	}
	bU = fd
	bV = fe
	bW = aV
	as = di
	bX = Z
	at = dj
Y:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(o == 2) != 0 {
		goto Z
	}
	bY = as
aa:
	i3 = m.G1
	if i3 == 0 {
		goto ab
	}
	fp = bY
ac:
	dl = bU
	bZ = bV
	fq = bW
	dm = fp
	fr = bX
	dn = at
ad:
	i4 = m.G1
	if i4 == 0 {
		goto ae
	}
	b0 = bT
	b1 = fq
	b2 = fr
af:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(o == 3) != 0 {
		goto ag
	}
ah:
	bl = b0
	au = dl
	aW = bZ
	aX = b1
	aY = dm
	aZ = b2
	a0 = dn
e:
	i9 = m.G1
	if i9 == 0 {
		goto ai
	}
	ft = bl
aj:
	ja = m.G1
	if ja == 0 {
		goto ak
	}
	c = ft
	fu = aD
	l = am
	aG = au
	do = aW
	dp = L
	dq = aX
	b3 = aY
	fv = aZ
	b4 = an
	b5 = ao
	b6 = aE
	b7 = a0
al:
	jb = m.G1
	if jb == 0 {
		goto am
	}
	b8 = fu
	dr = fv
an:
	jc = m.G1
	if jc == 0 {
		goto ao
	}
	ds = b8
	b9 = d
	fz = aG
	ca = dp
	fA = dq
	fB = dr
ap:
	fC = i
	a1 = fz
	fD = do
	cb = fA
	bm = fB
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	je = m.G1
	if je == 0 {
		goto ar
	}
	du = fC
	a2 = fD
as:
	jf = m.G1
	if jf == 0 {
		goto at
	}
	cc = du
au:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(o == 4) != 0 {
		goto av
	}
aw:
	cd = cc
n:
	jV = m.G1
	if jV == 0 {
		goto ax
	}
	fR = a1
	fS = cb
	fT = bm
ay:
	jW = m.G1
	if jW == 0 {
		g = ca
		goto a
	}
	r = cd
	fU = ds
	e = b9
	ce = fR
	dF = a2
	dG = ca
	dH = fS
	p = fT
az:
	jX = m.G1
	if jX == 0 {
		goto aA
	}
	cf = fU
aB:
	jZ = m.G1
	if jZ == 0 {
		goto aC
	}
	fW = cf
	V = b5
	aw = b6
	aa = aj
	ab = ak
	ax = al
aD:
	fX = fW
	O = ce
	fY = dF
	fZ = dG
	bo = dH
	ac = b3
	dI = b4
	ad = b7
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j0 = m.G1
	if j0 == 0 {
		goto aF
	}
	a3 = fX
	ch = fY
	P = fZ
aG:
	j1 = m.G1
	if j1 == 0 {
		goto aH
	}
	Q = dI
aI:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(o == 5) != 0 {
		goto aJ
	}
	W = ch
aK:
	j5 = m.G1
	if j5 == 0 {
		goto aL
	}
	ci = a3
	cj = bo
aM:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(o == 6) != 0 {
		goto aN
	}
aO:
	gb = ci
	a4 = cj
aP:
	kK = m.G1
	if kK == 0 {
		goto aQ
	}
	ck = gb
aR:
	kL = m.G1
	if kL == 0 {
		goto aS
	}
	bq = ck
	cl = W
aT:
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(o == 7) != 0 {
		goto aU
	}
aV:
	kQ = m.G1
	if kQ == 0 {
		goto aW
	}
	gg = bq
	gh = cl
aX:
	kR = m.G1
	if kR == 0 {
		goto aY
	}
	gi = gg
	gj = a4
aZ:
	a5 = gi
	gk = O
	gl = gh
	ae = gj
	dT = ac
	dU = ad
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kS = m.G1
	if kS == 0 {
		goto a1
	}
	cm = a5
	cn = gk
	co = gl
	cp = ae
	cq = dT
	br = dU
a2:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(o == 8) != 0 {
		goto a3
	}
	cr = cq
a4:
	kX = m.G1
	if kX == 0 {
		goto a5
	}
	gp = cr
a6:
	gq = cm
	dV = cn
	cs = co
	gr = cp
	gs = gp
	dW = br
a7:
	kY = m.G1
	if kY == 0 {
		goto a8
	}
	ct = gq
	cu = gr
	cv = gs
a9:
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(o == 9) != 0 {
		goto ba
	}
bb:
	bs = ct
	az = dV
	a6 = cs
	a7 = cu
	a8 = cv
	a9 = Q
	ba = dW
f:
	k3 = m.G1
	if k3 == 0 {
		goto bc
	}
	gv = bs
	dX = P
bd:
	k4 = m.G1
	if k4 == 0 {
		g = dX
		goto a
	}
	gw = gv
	dY = az
	gx = a6
	gy = dX
	gz = a7
	gA = a8
	gB = a9
	gC = V
	gD = aw
	gE = ba
	gF = aa
	gG = ab
	gH = ax
be:
	k5 = m.G1
	if k5 == 0 {
		goto bf
	}
	gJ = gw
	aN = gC
	af = gD
	aA = gF
	aB = gG
	aO = gH
bg:
	gK = gJ
	X = dY
	gL = gx
	gM = gy
	bt = gz
	aP = gA
	dZ = gB
	aQ = gE
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k6 = m.G1
	if k6 == 0 {
		goto bi
	}
	gO = gK
	bb = gL
	R = gM
bj:
	k7 = m.G1
	if k7 == 0 {
		goto bk
	}
	cw = gO
	U = dZ
bl:
	k9 = m.G1
	if base.B2i32(k9 == 0)|base.B2i32(o == 10) != 0 {
		goto bm
	}
	ag = bb
bn:
	lc = m.G1
	if lc == 0 {
		goto bo
	}
	cx = cw
	cy = bt
bp:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(o == 11) != 0 {
		goto bq
	}
br:
	g0 = cx
	cz = cy
bs:
	lR = m.G1
	if lR == 0 {
		goto bt
	}
	cA = g0
bu:
	lS = m.G1
	if lS == 0 {
		goto bv
	}
	g1 = cA
	g2 = cz
bw:
	bc = g1
	g3 = X
	g4 = ag
	ah = g2
	ea = aP
	eb = aQ
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lT = m.G1
	if lT == 0 {
		goto by
	}
	cB = bc
	cC = g3
	cD = g4
	cE = ah
	cF = ea
	bv = eb
bz:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(o == 12) != 0 {
		goto bA
	}
	cG = cF
bB:
	lY = m.G1
	if lY == 0 {
		goto bC
	}
	g7 = cG
bD:
	g8 = cB
	cH = cC
	bw = cD
	g9 = cE
	ha = g7
	cI = bv
bE:
	lZ = m.G1
	if lZ == 0 {
		goto bF
	}
	cJ = g8
	bx = g9
	by = ha
bG:
	l7 = m.G1
	if base.B2i32(l7 == 0)|base.B2i32(o == 13) != 0 {
		goto bH
	}
bI:
	l9 = m.G1
	if l9 == 0 {
		bd = cH
		cM = bw
		cN = bx
		cO = by
		cP = U
		cQ = cI
		goto g
	}
	hb = cJ
	cK = cH
	hc = bw
	hd = bx
	ec = by
	ed = cI
bJ:
	ma = m.G1
	if ma == 0 {
		goto bK
	}
	ee = hb
	ef = hc
	cL = hd
bL:
	md = m.G1
	if base.B2i32(md == 0)|base.B2i32(o == 14) != 0 {
		goto bM
	}
bN:
	mf = m.G1
	if mf != 0 {
		goto bO
	}
	hh = cK + 1
bP:
	bd = hh
	cM = ef
	cN = cL
	cO = ec
	cP = U
	cQ = ed
g:
	mg = m.G1
	if mg == 0 {
		goto bQ
	}
	hj = R
bR:
	g = hj
a:
	mi = m.G1
	if mi == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 80
	ho = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = *(*int32)(unsafe.Add(a, uint32(f)))
	hq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	hr = *(*int32)(unsafe.Add(a, uint32(f)+12))
	hs = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ht = *(*int32)(unsafe.Add(a, uint32(f)+20))
	hu = *(*int32)(unsafe.Add(a, uint32(f)+24))
	hv = *(*int32)(unsafe.Add(a, uint32(f)+28))
	hw = *(*int32)(unsafe.Add(a, uint32(f)+32))
	hx = *(*int32)(unsafe.Add(a, uint32(f)+36))
	hy = *(*int32)(unsafe.Add(a, uint32(f)+40))
	hz = *(*int32)(unsafe.Add(a, uint32(f)+44))
	hA = *(*int32)(unsafe.Add(a, uint32(f)+48))
	hB = *(*int32)(unsafe.Add(a, uint32(f)+52))
	hC = *(*int32)(unsafe.Add(a, uint32(f)+56))
	hD = *(*int32)(unsafe.Add(a, uint32(f)+60))
	hE = *(*int32)(unsafe.Add(a, uint32(f)+64))
	hF = *(*int32)(unsafe.Add(a, uint32(f)+68))
	hG = *(*int32)(unsafe.Add(a, uint32(f)+72))
	hH = *(*int32)(unsafe.Add(a, uint32(f)+76))
	hI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = hp
	i = hI
	ai = hq
	d = hr
	bz = hs
	eh = ht
	bA = hu
	cR = hv
	cS = hw
	bB = hx
	cT = hy
	ei = hz
	ej = hA
	ek = hB
	cU = hC
	cV = hD
	cW = hE
	aj = hF
	ak = hG
	al = hH
	goto w
b:
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = K
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn + 4
	mo = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = J
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr + 80
	m.StepsLeft = b
	return 0
x:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 4
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	o = hP
	goto y
z:
	hR = m.G0
	el = hR - 32
	m.G0 = el
	cX = base.B2i32(0 < d)
	k = el
	goto A
B:
	if cX == 0 {
		goto bT
	}
	bC = j + 496
	bD = j + 544
	ms = *(*int64)(unsafe.Add(a, uint32(bD)))
	if ms == 0 {
		goto o
	}
	mt = *(*int64)(unsafe.Add(a, uint32(ai)))
	mu = *(*int64)(unsafe.Add(a, uint32(bC)))
	if mt != mu {
		goto o
	}
	mv = *(*int64)(unsafe.Add(a, uint32(ai+8)))
	mw = *(*int64)(unsafe.Add(a, uint32(j+504)))
	if mv == mw {
		ew = bA
		ex = cR
		ey = cS
		ez = bB
		eA = cT
		goto bU
	}
o:
	bE = j + 528
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(bE))) = aU
	bF = j + 512
	*(*int64)(unsafe.Add(a, uint32(bF))) = aU
	*(*int64)(unsafe.Add(a, uint32(j+568))) = aU
	*(*int64)(unsafe.Add(a, uint32(j+560))) = aU
	*(*int64)(unsafe.Add(a, uint32(j+552))) = aU
	*(*int64)(unsafe.Add(a, uint32(j+536))) = aU
	*(*int64)(unsafe.Add(a, uint32(j+520))) = aU
	*(*int64)(unsafe.Add(a, uint32(bD))) = 1
	em = 1
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(em)
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(em)
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if cY != 0 {
		goto bV
	}
	et = bA
	eu = cY
	ev = bB
bW:
	my = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(bC)+8)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(bC))) = mz
	ew = et
	ex = eu
	ey = bF
	ez = ev
	eA = bE
bU:
	c3 = base.B2i32(uint32(d) < 8)
	c4 = 0
	bH = ew
	eB = ex
	c5 = ey
	c6 = ez
	c7 = eA
	q = bD
	c8 = bC
	goto C
bT:
	g = 0
	goto a
bV:
	bG = ai
	cZ = cY
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = bF + cZ&15
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	c0 = 1
	eo = 4
	hU = int32(int64(hT) | int64(c0<<(uint(int32(uint32(cZ&240)>>(uint(eo)%32)))%32)))
	*(*uint8)(unsafe.Add(a, uint32(en))) = uint8(hU)
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	ep = int32(uint32(hV) >> (uint(eo) % 32))
	eq = bE + ep
	hW = c0 << (uint(ep) % 32)
	*(*uint8)(unsafe.Add(a, uint32(eq))) = uint8(hW)
	er = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	c1 = bD + int32(uint32(er)>>3)&24
	mx = *(*int64)(unsafe.Add(a, uint32(c1)))
	*(*int64)(unsafe.Add(a, uint32(c1))) = mx | int64(1)<<(uint(base.I64_extend_i32_u(er))%64)
	es = bG + c0
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	if c2 != 0 {
		bG = es
		cZ = c2
		goto bX
	}
	et = c1
	eu = c2
	ev = eq
	goto bW
D:
	if c3 == 0 {
		goto bY
	}
	eN = c4
	db = bH
	dc = c7
bZ:
	be = eN
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = int32(*(*int8)(unsafe.Add(a, uint32(i+be))))
	if bf < 0 {
		bg = be
		bK = db
		bL = bf
		bM = dc
		goto p
	}
	mI = *(*int64)(unsafe.Add(a, uint32(q+int32(uint32(bf)>>3)&536870904)))
	if base.I32_wrap_i64(int64(uint64(mI)>>(uint(base.I64_extend_i32_u(bf))%64)))&1 != 0 {
		dd = be
		goto h
	}
	eO = be + 1
	if eO != d {
		be = eO
		goto b0
	}
	bg = d
	bK = db
	bL = bf
	bM = dc
p:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(j+486))))
	if eP != 0 {
		c = j
		fu = eP
		l = bz
		aG = bg
		do = bK
		dp = bL
		dq = c5
		b3 = c6
		fv = bM
		b4 = c8
		b5 = cU
		b6 = cV
		b7 = cW
		goto al
	}
	if !(uint32(bg) < uint32(d)) {
		g = 0
		goto a
	}
	aD = bz - 1
	am = j + 172
	eQ = bg
	eR = bK
	eS = bL
	eT = bM
	an = j + 276
	ao = j + 4
	aE = j + 336
	goto E
h:
	g = i + dd
	goto a
b1:
	dd = N + 7
	goto h
b2:
	g = i + (N + 6)
	goto a
b3:
	g = i + (N + 5)
	goto a
b4:
	g = i + (N + 4)
	goto a
b5:
	g = i + (N + 3)
	goto a
b6:
	g = i + (N + 2)
	goto a
b7:
	g = i + (N + 1)
	goto a
bY:
	c9 = d & 2147483640
	N = 0
	eC = bH
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = i + N
	eg = *(*int64)(unsafe.Add(a, uint32(Y)))
	if eg&-9187201950435737472 != 0 {
		bJ = N
		da = eC
		eM = Y
		goto b9
	}
	mA = *(*int64)(unsafe.Add(a, uint32(q+int32(uint32(base.I32_wrap_i64(eg))>>3)&8)))
	if base.I32_wrap_i64(int64(uint64(mA)>>(uint(eg)%64)))&1 != 0 {
		dd = N
		goto h
	}
	eD = 1
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(Y+eD))))
	mB = *(*int64)(unsafe.Add(a, uint32(q+int32(uint32(eE)>>3)&24)))
	if base.I32_wrap_i64(int64(uint64(mB)>>(uint(base.I64_extend_i32_u(eE))%64)))&eD != 0 {
		goto b7
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(Y+2))))
	mC = *(*int64)(unsafe.Add(a, uint32(q+int32(uint32(eF)>>3)&24)))
	if base.I32_wrap_i64(int64(uint64(mC)>>(uint(base.I64_extend_i32_u(eF))%64)))&1 != 0 {
		goto b6
	}
	eG = 3
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(Y+eG))))
	mD = *(*int64)(unsafe.Add(a, uint32(q+int32(uint32(eH)>>(uint(eG)%32))&24)))
	if base.I32_wrap_i64(int64(uint64(mD)>>(uint(base.I64_extend_i32_u(eH))%64)))&1 != 0 {
		goto b5
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(Y+4))))
	mE = *(*int64)(unsafe.Add(a, uint32(q+int32(uint32(eI)>>3)&24)))
	if base.I32_wrap_i64(int64(uint64(mE)>>(uint(base.I64_extend_i32_u(eI))%64)))&1 != 0 {
		goto b4
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(Y+5))))
	mF = *(*int64)(unsafe.Add(a, uint32(q+int32(uint32(eJ)>>3)&24)))
	if base.I32_wrap_i64(int64(uint64(mF)>>(uint(base.I64_extend_i32_u(eJ))%64)))&1 != 0 {
		goto b3
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(Y+6))))
	mG = *(*int64)(unsafe.Add(a, uint32(q+int32(uint32(bI)>>3)&24)))
	if base.I32_wrap_i64(int64(uint64(mG)>>(uint(base.I64_extend_i32_u(bI))%64)))&1 != 0 {
		goto b2
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(Y+7))))
	mH = *(*int64)(unsafe.Add(a, uint32(q+int32(uint32(eK)>>3)&24)))
	if base.I32_wrap_i64(int64(uint64(mH)>>(uint(base.I64_extend_i32_u(eK))%64)))&1 != 0 {
		goto b1
	}
	eL = N + 16
	if uint32(eL) <= uint32(d) {
		N = N + 8
		eC = bI
		goto b8
	}
	bJ = c9
	da = bI
	eM = eL
b9:
	if uint32(d) <= uint32(bJ) {
		bg = bJ
		bK = da
		bL = eM
		bM = c9
		goto p
	}
	eN = bJ
	db = da
	dc = c9
	goto bZ
G:
	de = i + S
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	mJ = *(*int64)(unsafe.Add(a, uint32(q+int32(uint32(bO)>>3)&24)))
	if base.I32_wrap_i64(int64(uint64(mJ)>>(uint(base.I64_extend_i32_u(bO))%64)))&1 != 0 {
		g = de
		goto a
	}
	bP = base.B2i32(base.I32_extend8_s(bO) < 0)
	bQ = bO
	L = de
	goto H
I:
	if bP != 0 {
		T = d - S
		goto J
	}
	bl = bP
	au = S + 1
	aW = bQ
	aX = bN
	aY = ap
	aZ = aq
	a0 = ar
	goto e
K:
	h1 = m.G1
	if h1 == 2 {
		goto ca
	}
	eY = 0
cb:
	h8 = m.G1
	eZ = 0
	if base.B2i32(h8 == eZ)&base.B2i32(eZ <= T) != 0 {
		goto cc
	}
	ij = m.G1
	e5 = 0
	if base.B2i32(ij == e5)|base.B2i32(eY == e5) != 0 {
		goto cd
	}
ce:
	il = m.G1
	if il == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ir = m.G1
	if ir == 1 {
		s = T
		t = i
		u = aD
		v = d
		w = am
		x = S
		y = bQ
		z = L
		A = bN
		B = ap
		C = aq
		D = an
		E = ao
		F = aE
		G = ar
		H = aj
		I = ak
		J = al
		K = 0
		goto b
	}
	aF = bh
	goto L
cg:
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(in))) = 0
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 4
	bh = 0
	goto c
ca:
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 - 4
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	eY = h7
	goto cb
cc:
	e0 = 0
	if T == e0 {
		df = e0
		goto q
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(h9)+uint32(_consts[62]))))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(ia)+uint32(_consts[63]))))
	if e1 == 0 {
		goto ch
	}
	if T == 1 {
		goto i
	}
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(L+1))))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(ib)+uint32(_consts[62]))))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(ic+e1<<4)+uint32(_consts[63]))))
	if e2 == 0 {
		goto ci
	}
	if T == 2 {
		goto i
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(L+2))))
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(id)+uint32(_consts[62]))))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(ie+e2<<4)+uint32(_consts[63]))))
	if e3 == 0 {
		goto cj
	}
	if T == 3 {
		goto i
	}
	e4 = 4
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(L+3))))
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(ig)+uint32(_consts[62]))))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(ih+e3<<(uint(e4)%32))+uint32(_consts[63]))))
	if ii == 0 {
		df = e4
		goto q
	}
i:
	df = 0
q:
	bh = df
	goto c
ch:
	bh = 1
	goto c
ci:
	bh = 2
	goto c
cj:
	bh = 3
	goto c
cd:
	m.StepsLeft = b - 1
	Fn12441(m, 16952671, 16909586, 365, 16857049)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		goto cg
	}
	goto ce
cf:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	e6 = 0
	dg = base.B2i32(aF == e6)
	if dg != e6 {
		bR = dg
		goto N
	}
	bl = T
	au = S + aF
	aW = aF
	aX = dg
	aY = ap
	aZ = aq
	a0 = ar
	goto e
O:
	switch aD {
	case 0:
	case 1:
		goto ck
	default:
		bT = T
		e9 = aF
		fa = bR
		goto T
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	iu = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = iu
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(e7+9))))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = iv
	e8 = *(*int32)(unsafe.Add(a, uint32(am)))
	mK = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = mK
	bi = k + 16
	bS = e8
	bj = L - e8
	goto P
ck:
	bl = T
	au = S + 1
	aW = aF
	aX = bR
	aY = ap
	aZ = aq
	a0 = ar
	goto e
Q:
	dh = 1
	m.StepsLeft = b - 1
	Fn11537(m, ao, an, bj, dh, 153, bi)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == dh {
		s = bi
		t = i
		u = aD
		v = d
		w = am
		x = S
		y = bS
		z = L
		A = bj
		B = ap
		C = aq
		D = an
		E = ao
		F = aE
		G = ar
		H = aj
		I = ak
		J = al
		K = dh
		goto b
	}
	goto R
S:
	bl = bi
	au = S + 1
	aW = bS
	aX = bj
	aY = ap
	aZ = aq
	a0 = ar
	goto e
U:
	fb = -1
	fc = S + 1
	goto V
X:
	iB = base.B2i32(uint32(d) <= uint32(Z))
	if uint32(d) <= uint32(Z) {
		dl = Z
		bZ = aV
		fq = iB
		dm = di
		fr = Z
		dn = dj
		goto ad
	}
	ff = 1
	bU = Z
	bV = aV
	bW = aV - ff
	as = bT + aV
	bX = Z + ff
	at = i + Z
	goto Y
Z:
	iD = m.G1
	if iD == 2 {
		goto cl
	}
	fg = 0
cm:
	iK = m.G1
	fh = 0
	if base.B2i32(iK == fh)&base.B2i32(fh <= as) != 0 {
		goto cn
	}
	iU = m.G1
	fn = 0
	if base.B2i32(iU == fn)|base.B2i32(fg == fn) != 0 {
		goto co
	}
cp:
	iW = m.G1
	if iW == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i2 = m.G1
	if i2 == 1 {
		s = bT
		t = i
		u = aD
		v = d
		w = am
		x = bU
		y = bV
		z = L
		A = bW
		B = as
		C = bX
		D = an
		E = ao
		F = aE
		G = at
		H = aj
		I = ak
		J = al
		K = 2
		goto b
	}
	bY = bk
	goto aa
cr:
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = 0
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 4
	bk = 0
	goto d
cl:
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG - 4
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	fg = iJ
	goto cm
cn:
	fi = 0
	if as == fi {
		dk = fi
		goto r
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(iL)+uint32(_consts[62]))))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(iM)+uint32(_consts[63]))))
	if fj == 0 {
		goto cs
	}
	if as == 1 {
		goto j
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(at+1))))
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(iN)+uint32(_consts[62]))))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(iO+fj<<4)+uint32(_consts[63]))))
	if fk == 0 {
		goto ct
	}
	if as == 2 {
		goto j
	}
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(at+2))))
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(iP)+uint32(_consts[62]))))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(iQ+fk<<4)+uint32(_consts[63]))))
	if fl == 0 {
		goto cu
	}
	if as == 3 {
		goto j
	}
	fm = 4
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(at+3))))
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(iR)+uint32(_consts[62]))))
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(iS+fl<<(uint(fm)%32))+uint32(_consts[63]))))
	if iT == 0 {
		dk = fm
		goto r
	}
j:
	dk = 0
r:
	bk = dk
	goto d
cs:
	bk = 1
	goto d
ct:
	bk = 2
	goto d
cu:
	bk = 3
	goto d
co:
	m.StepsLeft = b - 1
	Fn12441(m, 16952671, 16909586, 365, 16857049)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		goto cr
	}
	goto cp
cq:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	fo = base.B2i32(bY == 0)
	if bY == 0 {
		fd = bU
		fe = bV
		aV = bW
		di = fo
		Z = bX
		dj = at
		goto W
	}
	fp = fo
	goto ac
ae:
	i5 = *(*int32)(unsafe.Add(a, uint32(am)))
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	b0 = i6
	b1 = 0 - bZ
	b2 = L - i5
	goto af
ag:
	m.StepsLeft = b - 1
	Fn11532(m, ao, an, b2, b1, 154, b0)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		s = b0
		t = i
		u = aD
		v = d
		w = am
		x = dl
		y = bZ
		z = L
		A = b1
		B = dm
		C = b2
		D = an
		E = ao
		F = aE
		G = dn
		H = aj
		I = ak
		J = al
		K = 3
		goto b
	}
	goto ah
ai:
	fs = base.B2i32(uint32(au) < uint32(d))
	if uint32(au) < uint32(d) {
		eU = fs
		S = au
		eV = aW
		eW = L
		bN = aX
		ap = aY
		aq = aZ
		ar = a0
		goto F
	}
	ft = fs
	goto aj
ak:
	g = 0
	goto a
am:
	fw = *(*int32)(unsafe.Add(a, uint32(c+336)))
	b8 = base.B2i32(fw != 19489864)
	dr = fw
	goto an
ao:
	if b8 != 0 {
		r = i
		fU = b8
		e = d
		ce = aG
		dF = do
		dG = dp
		dH = dq
		p = dr
		goto az
	}
	fx = 0
	jd = base.B2i32(uint32(d) <= uint32(aG))
	if uint32(d) <= uint32(aG) {
		g = fx
		goto a
	}
	fy = i + aG
	ds = jd
	b9 = c + 172
	fz = fy
	ca = fx
	fA = d - aG
	fB = fy
	goto ap
ar:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	mL = *(*int64)(unsafe.Add(a, uint32(q+int32(uint32(dt)>>3)&24)))
	fE = 0
	fF = base.B2i32(base.I32_wrap_i64(int64(uint64(mL)>>(uint(base.I64_extend_i32_u(dt))%64)))&1 == fE)
	if fF != fE {
		du = fF
		a2 = dt
		goto as
	}
	g = a1
	goto a
at:
	if l != 0 {
		cd = du
		goto n
	}
	jg = base.B2i32(0 <= base.I32_extend8_s(a2))
	if 0 <= base.I32_extend8_s(a2) {
		cd = jg
		goto n
	}
	jh = *(*int32)(unsafe.Add(a, uint32(b9)))
	cc = bm - jh
	goto au
av:
	bn = 0
	jj = m.G1
	if jj == 2 {
		goto cv
	}
	aI = c
	dv = cc
	dw = 1
	fG = bn
	fH = bn
	fI = bn
	fJ = bn
cw:
	jv = m.G1
	if jv == 2 {
		goto cx
	}
	fK = bn
cy:
	jC = m.G1
	if jC == 0 {
		goto cz
	}
	dx = fG
	dy = fH
	av = fI
	dz = fJ
cA:
	jE = m.G1
	if jE == 0 {
		goto cB
	}
	dB = dy
	dC = dz
cC:
	jH = m.G1
	fO = 0
	if base.B2i32(jH == fO)|base.B2i32(fK == fO) != 0 {
		goto cD
	}
k:
	jJ = m.G1
	if jJ == 0 {
		goto cE
	}
s:
	jU = m.G1
	if jU == 1 {
		s = c
		t = cc
		u = ds
		v = b9
		w = l
		x = a1
		y = a2
		z = ca
		A = cb
		B = b3
		C = bm
		D = b4
		E = b5
		F = b6
		G = b7
		H = aj
		I = ak
		J = al
		K = 4
		goto b
	}
	goto aw
cv:
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm - 28
	jn = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(jn)))
	jo = *(*int32)(unsafe.Add(a, uint32(aH)))
	jp = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	jq = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	jr = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	js = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	jt = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	ju = *(*int32)(unsafe.Add(a, uint32(aH)+24))
	aI = jo
	dv = jp
	dw = jq
	fG = ju
	fH = jr
	fI = js
	fJ = jt
	goto cw
cF:
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = 0
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP + 4
	jQ = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = dv
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = dw
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = dB
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(aJ)+20)) = dC
	*(*int32)(unsafe.Add(a, uint32(aJ)+24)) = dx
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT + 28
	goto s
cx:
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy - 4
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	fK = jB
	goto cy
cz:
	jD = m.G0
	fL = jD - 16
	m.G0 = fL
	fM = aI + 456
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	dx = fM
	dy = base.B2i32(fN == 0)
	av = fL
	dz = fN
	goto cA
cB:
	if dy != 0 {
		goto k
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aI+336)))
	if dz == dA {
		goto k
	}
	jF = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = jF
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(dA+9))))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = jG
	mM = *(*int64)(unsafe.Add(a, uint32(av)+8))
	*(*int64)(unsafe.Add(a, uint32(av))) = mM
	dB = aI + 4
	dC = aI + 276
	goto cC
cD:
	m.StepsLeft = b - 1
	Fn11537(m, dB, dC, dv, dw, 187, av)
	a = m.M
	b = m.StepsLeft
	jI = m.G1
	if jI == 1 {
		goto cF
	}
	goto k
cE:
	jK = *(*int32)(unsafe.Add(a, uint32(aI+336)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = jK
	m.G0 = av + 16
	goto s
ax:
	dD = 1
	fP = bm + dD
	fQ = a1 + dD
	dE = cb - dD
	if dE != 0 {
		fC = cd
		a1 = fQ
		fD = a2
		cb = dE
		bm = fP
		goto aq
	}
	fR = fQ
	fS = dE
	fT = fP
	goto ay
aA:
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	cf = base.B2i32(uint32(jY) < 2)
	goto aB
aC:
	if cf != 0 {
		gw = cf
		dY = ce
		gx = dF
		gy = dG
		gz = dH
		gA = b3
		gB = b4
		gC = b5
		gD = b6
		gE = b7
		gF = aj
		gG = ak
		gH = al
		goto be
	}
	fV = base.B2i32(uint32(ce) < uint32(e))
	if fV != 0 {
		fW = fV
		V = c + 172
		aw = l - 1
		aa = c + 276
		ab = c + 4
		ax = c + 336
		goto aD
	}
	g = 0
	goto a
aF:
	dJ = r + O
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(dJ))))
	mN = *(*int64)(unsafe.Add(a, uint32(q+int32(uint32(cg)>>3)&24)))
	if base.I32_wrap_i64(int64(uint64(mN)>>(uint(base.I64_extend_i32_u(cg))%64)))&1 != 0 {
		g = dJ
		goto a
	}
	a3 = base.B2i32(base.I32_extend8_s(cg) < 0)
	ch = cg
	P = dJ
	goto aG
aH:
	if a3 != 0 {
		Q = e - O
		goto aI
	}
	bs = a3
	az = O + 1
	a6 = ch
	a7 = bo
	a8 = ac
	a9 = dI
	ba = ad
	goto f
aJ:
	m.StepsLeft = b - 1
	j3 = Fn11547(m, p, P, Q)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		s = c
		t = r
		u = a3
		v = e
		w = l
		x = O
		y = ch
		z = P
		A = bo
		B = ac
		C = p
		D = Q
		E = V
		F = aw
		G = ad
		H = aa
		I = ab
		J = ax
		K = 5
		goto b
	}
	W = j3
	goto aK
aL:
	if l != 0 {
		gb = a3
		a4 = bo
		goto aP
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(V)))
	f0 = 1
	if uint32(W) <= uint32(f0) {
		goto cG
	}
	f1 = W
cH:
	ci = f1
	cj = P - j6
	goto aM
cG:
	f1 = f0
	goto cH
aN:
	bp = 0
	j8 = m.G1
	if j8 == 2 {
		goto cI
	}
	aL = c
	dK = cj
	dL = ci
	f2 = bp
	f3 = bp
	f4 = bp
	f5 = bp
cJ:
	kk = m.G1
	if kk == 2 {
		goto cK
	}
	f6 = bp
cL:
	kr = m.G1
	if kr == 0 {
		goto cM
	}
	dM = f2
	dN = f3
	ay = f4
	dO = f5
cN:
	kt = m.G1
	if kt == 0 {
		goto cO
	}
	dQ = dN
	dR = dO
cP:
	kw = m.G1
	ga = 0
	if base.B2i32(kw == ga)|base.B2i32(f6 == ga) != 0 {
		goto cQ
	}
l:
	ky = m.G1
	if ky == 0 {
		goto cR
	}
t:
	kJ = m.G1
	if kJ == 1 {
		s = c
		t = r
		u = ci
		v = e
		w = l
		x = O
		y = W
		z = P
		A = cj
		B = ac
		C = p
		D = Q
		E = V
		F = aw
		G = ad
		H = aa
		I = ab
		J = ax
		K = 6
		goto b
	}
	goto aO
cI:
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb - 28
	kc = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(kc)))
	kd = *(*int32)(unsafe.Add(a, uint32(aK)))
	ke = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	kg = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	kh = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	ki = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	kj = *(*int32)(unsafe.Add(a, uint32(aK)+24))
	aL = kd
	dK = ke
	dL = kf
	f2 = kj
	f3 = kg
	f4 = kh
	f5 = ki
	goto cJ
cS:
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = 0
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE + 4
	kF = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = dK
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = dL
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = dQ
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(aM)+20)) = dR
	*(*int32)(unsafe.Add(a, uint32(aM)+24)) = dM
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI + 28
	goto t
cK:
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn - 4
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	f6 = kq
	goto cL
cM:
	ks = m.G0
	f7 = ks - 16
	m.G0 = f7
	f8 = aL + 456
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	dM = f8
	dN = base.B2i32(f9 == 0)
	ay = f7
	dO = f9
	goto cN
cO:
	if dN != 0 {
		goto l
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aL+336)))
	if dO == dP {
		goto l
	}
	ku = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = ku
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(dP+9))))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = kv
	mO = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	*(*int64)(unsafe.Add(a, uint32(ay))) = mO
	dQ = aL + 4
	dR = aL + 276
	goto cP
cQ:
	m.StepsLeft = b - 1
	Fn11537(m, dQ, dR, dK, dL, 187, ay)
	a = m.M
	b = m.StepsLeft
	kx = m.G1
	if kx == 1 {
		goto cS
	}
	goto l
cR:
	kz = *(*int32)(unsafe.Add(a, uint32(aL+336)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = kz
	m.G0 = ay + 16
	goto t
aQ:
	gc = 0
	dS = base.B2i32(W == gc)
	if dS != gc {
		ck = dS
		goto aR
	}
	bs = dS
	az = O + W
	a6 = W
	a7 = a4
	a8 = ac
	a9 = Q
	ba = ad
	goto f
aS:
	switch aw {
	case 0:
	case 1:
		goto cT
	default:
		gg = ck
		gh = W
		goto aX
	}
	gd = *(*int32)(unsafe.Add(a, uint32(ax)))
	kM = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = kM
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(gd+9))))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = kN
	ge = *(*int32)(unsafe.Add(a, uint32(V)))
	mP = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(k))) = mP
	bq = P - ge
	cl = ge
	goto aT
cT:
	bs = ck
	az = O + 1
	a6 = W
	a7 = a4
	a8 = ac
	a9 = Q
	ba = ad
	goto f
aU:
	gf = 1
	m.StepsLeft = b - 1
	Fn11537(m, ab, aa, bq, gf, 153, k)
	a = m.M
	b = m.StepsLeft
	kP = m.G1
	if kP == gf {
		s = c
		t = r
		u = bq
		v = e
		w = l
		x = O
		y = cl
		z = P
		A = a4
		B = ac
		C = p
		D = Q
		E = V
		F = aw
		G = ad
		H = aa
		I = ab
		J = ax
		K = 7
		goto b
	}
	goto aV
aW:
	bs = bq
	az = O + 1
	a6 = cl
	a7 = a4
	a8 = ac
	a9 = Q
	ba = ad
	goto f
aY:
	gi = -1
	gj = O + 1
	goto aZ
a1:
	kT = base.B2i32(uint32(e) <= uint32(ae))
	if uint32(e) <= uint32(ae) {
		gq = kT
		dV = ae
		cs = a5
		gr = ae
		gs = dT
		dW = dU
		goto a7
	}
	gm = 1
	cm = a5 - gm
	cn = ae
	co = a5
	cp = ae + gm
	cq = a5 + Q
	br = r + ae
	goto a2
a3:
	m.StepsLeft = b - 1
	kV = Fn11547(m, p, br, cq)
	a = m.M
	b = m.StepsLeft
	kW = m.G1
	if kW == 1 {
		s = c
		t = r
		u = cm
		v = e
		w = l
		x = cn
		y = co
		z = P
		A = cp
		B = cq
		C = p
		D = Q
		E = V
		F = aw
		G = br
		H = aa
		I = ab
		J = ax
		K = 8
		goto b
	}
	cr = kV
	goto a4
a5:
	gn = base.B2i32(cr == 0)
	if cr == 0 {
		a5 = cm
		gk = cn
		gl = co
		ae = cp
		dT = gn
		dU = br
		goto a0
	}
	gp = gn
	goto a6
a8:
	kZ = *(*int32)(unsafe.Add(a, uint32(V)))
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	ct = k0
	cu = 0 - cs
	cv = P - kZ
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn11532(m, ab, aa, cv, cu, 154, ct)
	a = m.M
	b = m.StepsLeft
	k2 = m.G1
	if k2 == 1 {
		s = c
		t = r
		u = ct
		v = e
		w = l
		x = dV
		y = cs
		z = P
		A = cu
		B = cv
		C = p
		D = Q
		E = V
		F = aw
		G = dW
		H = aa
		I = ab
		J = ax
		K = 9
		goto b
	}
	goto bb
bc:
	gt = 0
	gu = base.B2i32(uint32(az) < uint32(e))
	if uint32(az) < uint32(e) {
		fX = gu
		O = az
		fY = a6
		fZ = gt
		bo = a7
		ac = a8
		dI = a9
		ad = ba
		goto aE
	}
	gv = gu
	dX = gt
	goto bd
bf:
	gI = base.B2i32(uint32(dY) < uint32(e))
	if gI != 0 {
		gJ = gI
		aN = base.B2i32(l == 2)
		af = c + 172
		aA = c + 276
		aB = c + 4
		aO = c + 336
		goto bg
	}
	g = 0
	goto a
bi:
	d0 = r + X
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	mQ = *(*int64)(unsafe.Add(a, uint32(q+int32(uint32(d1)>>3)&24)))
	gN = base.I32_wrap_i64(int64(uint64(mQ)>>(uint(base.I64_extend_i32_u(d1))%64))) & 1
	if gN != 0 {
		g = d0
		goto a
	}
	gO = gN
	bb = d1
	R = d0
	goto bj
bk:
	if aN == 0 {
		goto cU
	}
cV:
	bd = X + 1
	cM = bb
	cN = bt
	cO = aP
	cP = dZ
	cQ = aQ
	goto g
cW:
	cw = k8
	U = e - X
	goto bl
cU:
	k8 = base.B2i32(base.I32_extend8_s(bb) < 0)
	if base.I32_extend8_s(bb) < 0 {
		goto cW
	}
	goto cV
bm:
	m.StepsLeft = b - 1
	la = Fn11547(m, p, R, U)
	a = m.M
	b = m.StepsLeft
	lb = m.G1
	if lb == 1 {
		s = c
		t = r
		u = cw
		v = e
		w = l
		x = X
		y = bb
		z = R
		A = bt
		B = aP
		C = p
		D = U
		E = aN
		F = af
		G = aQ
		H = aA
		I = aB
		J = aO
		K = 10
		goto b
	}
	ag = la
	goto bn
bo:
	if l != 0 {
		g0 = cw
		cz = bt
		goto bs
	}
	ld = *(*int32)(unsafe.Add(a, uint32(af)))
	gP = 1
	if uint32(ag) <= uint32(gP) {
		goto cX
	}
	gQ = ag
cY:
	cx = gQ
	cy = R - ld
	goto bp
cX:
	gQ = gP
	goto cY
bq:
	bu = 0
	lf = m.G1
	if lf == 2 {
		goto cZ
	}
	aS = c
	d2 = cy
	d3 = cx
	gR = bu
	gS = bu
	gT = bu
	gU = bu
c0:
	lr = m.G1
	if lr == 2 {
		goto c1
	}
	gV = bu
c2:
	ly = m.G1
	if ly == 0 {
		goto c3
	}
	d4 = gR
	d5 = gS
	aC = gT
	d6 = gU
c4:
	lA = m.G1
	if lA == 0 {
		goto c5
	}
	d8 = d5
	d9 = d6
c6:
	lD = m.G1
	gZ = 0
	if base.B2i32(lD == gZ)|base.B2i32(gV == gZ) != 0 {
		goto c7
	}
m:
	lF = m.G1
	if lF == 0 {
		goto c8
	}
u:
	lQ = m.G1
	if lQ == 1 {
		s = c
		t = r
		u = cx
		v = e
		w = l
		x = X
		y = ag
		z = R
		A = cy
		B = aP
		C = p
		D = U
		E = aN
		F = af
		G = aQ
		H = aA
		I = aB
		J = aO
		K = 11
		goto b
	}
	goto br
cZ:
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li - 28
	lj = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(lj)))
	lk = *(*int32)(unsafe.Add(a, uint32(aR)))
	ll = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	lm = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	ln = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	lo = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	lp = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	lq = *(*int32)(unsafe.Add(a, uint32(aR)+24))
	aS = lk
	d2 = ll
	d3 = lm
	gR = lq
	gS = ln
	gT = lo
	gU = lp
	goto c0
c9:
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = 0
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL + 4
	lM = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = d2
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = d3
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = d8
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(aT)+20)) = d9
	*(*int32)(unsafe.Add(a, uint32(aT)+24)) = d4
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP + 28
	goto u
c1:
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu - 4
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	gV = lx
	goto c2
c3:
	lz = m.G0
	gW = lz - 16
	m.G0 = gW
	gX = aS + 456
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	d4 = gX
	d5 = base.B2i32(gY == 0)
	aC = gW
	d6 = gY
	goto c4
c5:
	if d5 != 0 {
		goto m
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aS+336)))
	if d6 == d7 {
		goto m
	}
	lB = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = lB
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(d7+9))))
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = lC
	mR = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	*(*int64)(unsafe.Add(a, uint32(aC))) = mR
	d8 = aS + 4
	d9 = aS + 276
	goto c6
c7:
	m.StepsLeft = b - 1
	Fn11537(m, d8, d9, d2, d3, 187, aC)
	a = m.M
	b = m.StepsLeft
	lE = m.G1
	if lE == 1 {
		goto c9
	}
	goto m
c8:
	lG = *(*int32)(unsafe.Add(a, uint32(aS+336)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = lG
	m.G0 = aC + 16
	goto u
bt:
	if ag == 0 {
		cA = base.B2i32(l == 1)
		goto bu
	}
	bd = X + ag
	cM = ag
	cN = cz
	cO = aP
	cP = U
	cQ = aQ
	goto g
bv:
	if cA != 0 {
		hb = cA
		cK = X
		hc = ag
		hd = cz
		ec = aP
		ed = aQ
		goto bJ
	}
	g1 = -1
	g2 = X + 1
	goto bw
by:
	lU = base.B2i32(uint32(e) <= uint32(ah))
	if uint32(e) <= uint32(ah) {
		g8 = lU
		cH = ah
		bw = bc
		g9 = ah
		ha = ea
		cI = eb
		goto bE
	}
	g5 = 1
	cB = bc - g5
	cC = ah
	cD = bc
	cE = ah + g5
	cF = bc + U
	bv = r + ah
	goto bz
bA:
	m.StepsLeft = b - 1
	lW = Fn11547(m, p, bv, cF)
	a = m.M
	b = m.StepsLeft
	lX = m.G1
	if lX == 1 {
		s = c
		t = r
		u = cB
		v = e
		w = l
		x = cC
		y = cD
		z = R
		A = cE
		B = cF
		C = p
		D = U
		E = aN
		F = af
		G = bv
		H = aA
		I = aB
		J = aO
		K = 12
		goto b
	}
	cG = lW
	goto bB
bC:
	g6 = base.B2i32(cG == 0)
	if cG == 0 {
		bc = cB
		g3 = cC
		g4 = cD
		ah = cE
		ea = g6
		eb = bv
		goto bx
	}
	g7 = g6
	goto bD
bF:
	l5 = *(*int32)(unsafe.Add(a, uint32(af)))
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	cJ = l6
	bx = 0 - bw
	by = R - l5
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn11532(m, aB, aA, by, bx, 154, cJ)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == 1 {
		s = c
		t = r
		u = cJ
		v = e
		w = l
		x = cH
		y = bw
		z = R
		A = bx
		B = by
		C = p
		D = U
		E = aN
		F = af
		G = cI
		H = aA
		I = aB
		J = aO
		K = 13
		goto b
	}
	goto bI
bK:
	he = *(*int32)(unsafe.Add(a, uint32(aO)))
	mb = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = mb
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(he+9))))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = mc
	hf = *(*int32)(unsafe.Add(a, uint32(af)))
	mS = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = mS
	ee = k + 8
	ef = hf
	cL = R - hf
	goto bL
bM:
	hg = 1
	m.StepsLeft = b - 1
	Fn11537(m, aB, aA, cL, hg, 153, ee)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == hg {
		s = c
		t = r
		u = ee
		v = e
		w = l
		x = cK
		y = ef
		z = R
		A = cL
		B = ec
		C = p
		D = U
		E = aN
		F = af
		G = ed
		H = aA
		I = aB
		J = aO
		K = 14
		goto b
	}
	goto bN
bO:
	hh = cK
	goto bP
bQ:
	hi = 0
	mh = base.B2i32(uint32(bd) < uint32(e))
	if uint32(bd) < uint32(e) {
		gK = mh
		X = bd
		gL = cM
		gM = hi
		bt = cN
		aP = cO
		dZ = cP
		aQ = cQ
		goto bh
	}
	hj = hi
	goto bR
bS:
	m.G0 = k + 32
	m.StepsLeft = b
	return g
}
func Fn12209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, e7, e8, e9, fa, fb, G, fc, fd, fe, ff, fg, fh, fi, fj, fk int32
	var fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, K, c, d, cq, cr, cs int32
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, B, fv, fw, fx int32
	var fy, fz, fA, fB, f, fC, cF, cG, cH, ao, cI, cJ, cK, cL, cM, bU int32
	var bV, bW, O, bX, P, bY, bZ, b0, b1, b2, fD, cN, fE, cO, aZ, aA int32
	var a0, fF, fG, cP, Q, R, S, T, U, V, W, X, cQ, A, cR, cS int32
	var fH, cT, fI, a1, C, D, fJ, cU, cV, fK, fL, a2, fM, a3, fN, b3 int32
	var fO, fP, a4, fQ, aF, fR, cW, fS, cX, fT, fU, a5, fV, fW, a6, fX int32
	var cY, fY, fZ, a7, f0, cZ, b4, f1, c0, f2, f3, a8, f4, f5, a9, f6 int32
	var c1, f7, f8, ba, f9, c2, b5, ga, c3, gb, gc, bb, gd, ge, bc, gf int32
	var c4, gg, gh, bd, gi, c5, b6, gj, c6, gk, gl, be, gm, gn, bf, gp int32
	var c7, gq, gr, bg, gs, c8, b7, gt, c9, gu, gv, bh, gw, gx, bi, gy int32
	var da, gz, gA, bj, gB, db, b8, gC, dc, gD, gE, bk, gF, gG, bl, gH int32
	var dd, gI, gJ, bm, gK, de, aE, gL, bn, df, dg, dh, di, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, gM, dj, bo, dk, dl, bp, bq, gN int32
	var br, gO, dm, gP, gQ, bs, gR, bt, gS, dn, gT, gU, bu, gV, bv, gW int32
	var do, dp, dq, dr, ds, dt, du, dv, dw, am, dx, dy, ac, dz, dA, dB int32
	var dC, dD, dE, gX, aC, gY, b9, dF, dG, dH, ap, dI, dJ, ad, ae, af int32
	var ab, ag, ah, ai, aj, ak, dK, F, dL, gZ, dM, g0, ca, H, g1, g2 int32
	var g3, bw, g4, aR, g5, dN, g6, dO, g7, g8, bx, g9, dP, dQ, ha, by int32
	var hb, aS, hc, dR, hd, dS, he, hf, bz, hg, dT, dU, hh, hi, aT, hj int32
	var dV, hk, dW, hl, hm, bA, hn, dX, cb, ho, aU, hp, dY, hq, dZ, hr int32
	var hs, bB, ht, d0, d1, cc, hu, d2, hv, hw, bC, hx, d3, d4, cd, hy int32
	var d5, hz, hA, bD, hB, d6, d7, ce, hC, d8, hD, hE, bE, hF, d9, aV int32
	var hG, bF, ea, bG, bH, hH, eb, bI, ec, cf, cg, ch, hI, hJ, hK, bJ int32
	var hL, ed, ee, ef, eg, eh, ei, al, aq, ej, ek, el, em, en, eo, ep int32
	var eq, er, es, hM, aD, hN, et, eu, ev, ew, ex, aB, ey, ez, ar, as int32
	var at, au, av, aw, ax, ay, an, az, eA, E, eB, hO, eC, hP, ci, N int32
	var hQ, hR, hS, bK, hT, aW, hU, eD, hV, eE, hW, hX, bL, hY, eF, cj int32
	var hZ, aX, h0, eG, h1, eH, h2, h3, bM, h4, eI, ck, h5, aY, h6, eJ int32
	var h7, eK, h8, h9, bN, ia, eL, eM, cl, ib, eN, ic, id, bO, ie, eO int32
	var eP, cm, ig, eQ, ih, ii, bP, ij, eR, eS, cn, ik, eT, il, im, bQ int32
	var in, eU, eV, co, io, eW, ip, iq, bR, ir, eX, bS, is, bT, eY, eZ int32
	var e0, it, e1, cp, iu, e2, e, iv, g, h, i, j, k, l, n, o int32
	var p, q, r, s, t, u, v, w, x, iw, ix, iy, iz, iA, iB, I int32
	var iC, iD, iE int32
	var e3, iF, iG, Y, Z, e4, e5, e6, L, J, y, z int64
	aa = 0
	e3 = 0
	e7 = m.G1
	if e7 == 2 {
		goto f
	}
	K = l0
	c = l1
	d = l2
	cq = l3
	cr = aa
	cs = aa
	ct = aa
	cu = aa
	cv = aa
	cw = aa
	cx = aa
	cy = aa
	cz = aa
	cA = aa
	cB = aa
	cC = aa
	cD = aa
	cE = aa
	Y = e3
	Z = e3
	B = aa
g:
	fv = m.G1
	if fv == 2 {
		goto h
	}
	f = aa
i:
	fC = m.G1
	if fC == 0 {
		goto j
	}
	cH = cq
	ao = cw
	cI = cx
	cJ = cz
k:
	cK = cH
	cL = cr
	cM = cs
	bU = ct
	bV = cu
	bW = cv
	O = cI
	bX = cy
	P = cJ
	bY = cA
	bZ = cB
	b0 = cC
	b1 = cD
	b2 = cE
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fD = m.G1
	if fD == 0 {
		goto m
	}
	aZ = cK
	aA = cL
	a0 = cM
n:
	fF = m.G1
	if fF == 0 {
		goto o
	}
	cP = aA
	Q = bU
	R = bV
	S = bX
	T = bY
	U = bZ
	V = b0
	W = b1
	X = b2
p:
	cQ = aZ
	A = cP
	cR = a0
	cS = bW
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = m.G1
	if fH == 0 {
		goto r
	}
	a1 = cQ
	C = cR
	D = cS
s:
	fJ = m.G1
	cU = 0
	if base.B2i32(fJ == cU)|base.B2i32(f == cU) != 0 {
		goto t
	}
	a2 = a1
u:
	fM = m.G1
	if fM == 0 {
		goto v
	}
	a3 = a2
w:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	a4 = a3
y:
	fQ = m.G1
	if fQ == 0 {
		goto z
	}
	aF = a4
A:
	fR = m.G1
	if aF != 0 {
		goto B
	}
	cW = 1
C:
	if cW == 0 {
		aE = aF
		goto c
	}
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
	a5 = aF
E:
	fV = m.G1
	if fV == 0 {
		goto F
	}
	a6 = a5
G:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	a7 = a6
I:
	f0 = m.G1
	if f0 == 0 {
		goto J
	}
	b4 = a7
K:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	a8 = b4
M:
	f4 = m.G1
	if f4 == 0 {
		goto N
	}
	a9 = a8
O:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
	ba = a9
Q:
	f9 = m.G1
	if f9 == 0 {
		goto R
	}
	b5 = ba
S:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(f == 6) != 0 {
		goto T
	}
	bb = b5
U:
	gd = m.G1
	if gd == 0 {
		goto V
	}
	bc = bb
W:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(f == 7) != 0 {
		goto X
	}
	bd = bc
Y:
	gi = m.G1
	if gi == 0 {
		goto Z
	}
	b6 = bd
aa:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(f == 8) != 0 {
		goto ab
	}
	be = b6
ac:
	gm = m.G1
	if gm == 0 {
		goto ad
	}
	bf = be
ae:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(f == 9) != 0 {
		goto af
	}
	bg = bf
ag:
	gs = m.G1
	if gs == 0 {
		goto ah
	}
	b7 = bg
ai:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(f == 10) != 0 {
		goto aj
	}
	bh = b7
ak:
	gw = m.G1
	if gw == 0 {
		goto al
	}
	bi = bh
am:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(f == 11) != 0 {
		goto an
	}
	bj = bi
ao:
	gB = m.G1
	if gB == 0 {
		goto ap
	}
	b8 = bj
aq:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(f == 12) != 0 {
		goto ar
	}
	bk = b8
as:
	gF = m.G1
	if gF == 0 {
		goto at
	}
	bl = bk
au:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(f == 13) != 0 {
		goto av
	}
	bm = bl
aw:
	gK = m.G1
	if bm != 0 {
		goto ax
	}
	de = 1
ay:
	if de == 0 {
		e = bm
		goto a
	}
	aE = bm
c:
	gL = m.G1
	if gL == 0 {
		goto az
	}
	dg = aE
	dh = A
aA:
	di = dg
	aG = dh
	aH = C
	aI = Q
	aJ = R
	aK = D
	aL = S
	aM = T
	aN = U
	aO = V
	aP = W
	aQ = X
aB:
	gM = m.G1
	if gM == 0 {
		goto aC
	}
	dl = di
	bp = O
	bq = P
aD:
	gN = m.G1
	if gN == 0 {
		goto aE
	}
	br = dl
aF:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(f == 14) != 0 {
		goto aG
	}
	bs = br
aH:
	gR = m.G1
	if gR == 0 {
		goto aI
	}
	bt = bs
aJ:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(f == 15) != 0 {
		goto aK
	}
	bu = bt
aL:
	gV = m.G1
	if gV == 0 {
		goto aM
	}
	do = K
	dp = bu
	dq = aJ
	dr = aL
aN:
	ds = do
	dt = dp
	du = aG
	dv = aH
	dw = aI
	am = dq
	dx = aK
	dy = bp
	ac = dr
	dz = bq
	dA = aM
	dB = aN
	dC = aO
	dD = aP
	dE = aQ
	e4 = Y
	e5 = Z
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gX = m.G1
	if gX == 0 {
		goto aP
	}
	ap = ds
	dI = dt
	dJ = du
	ad = dw
	ae = dx
	af = dy
	ab = dz
	ag = dA
	ah = dB
	ai = dC
	aj = dD
	ak = dE
	L = e4
	J = e5
aQ:
	dK = dI
	F = dJ
	dL = dv
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gZ = m.G1
	if gZ == 0 {
		goto aS
	}
	ca = dK
	H = dL
aT:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(f == 16) != 0 {
		goto aU
	}
	bw = ca
aV:
	g4 = m.G1
	if g4 == 0 {
		goto aW
	}
	aR = bw
aX:
	g5 = m.G1
	if aR != 0 {
		goto aY
	}
	dN = 1
aZ:
	if dN != 0 {
		goto a0
	}
	dQ = aR
a1:
	ha = m.G1
	if ha != 0 {
		goto a2
	}
	by = base.B2i32(L != 0)
a3:
	hb = m.G1
	if hb == 0 {
		goto a4
	}
	aS = by
a5:
	hc = m.G1
	if aS != 0 {
		goto a6
	}
	dR = 1
a7:
	if dR != 0 {
		goto a8
	}
	dU = aS
a9:
	hh = m.G1
	if hh == 0 {
		goto ba
	}
	aT = dU
bb:
	hj = m.G1
	if aT != 0 {
		goto bc
	}
	dV = 1
bd:
	if dV != 0 {
		goto be
	}
	cb = aT
bf:
	ho = m.G1
	if ho == 0 {
		goto bg
	}
	aU = cb
bh:
	hp = m.G1
	if aU != 0 {
		goto bi
	}
	dY = 1
bj:
	if dY != 0 {
		goto bk
	}
	cc = aU
bl:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(f == 21) != 0 {
		goto bm
	}
	bC = cc
bn:
	hx = m.G1
	if hx == 0 {
		goto bo
	}
	d4 = bC
bp:
	cd = d4
bq:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(f == 22) != 0 {
		goto br
	}
	bD = cd
bs:
	hB = m.G1
	if hB == 0 {
		goto bt
	}
	d7 = bD
bu:
	ce = d7
bv:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(f == 23) != 0 {
		goto bw
	}
	bE = ce
bx:
	hF = m.G1
	if bE != 0 {
		goto by
	}
	d9 = 1
bz:
	if d9 == 0 {
		e = bE
		goto a
	}
	aV = bE
d:
	hG = m.G1
	if hG == 0 {
		goto bA
	}
	bG = aV
	bH = F
bB:
	hH = m.G1
	if hH == 0 {
		goto bC
	}
	cf = ap
	cg = am
	ch = ac
bD:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(f == 24) != 0 {
		goto bE
	}
	bJ = bG
bF:
	hL = m.G1
	if hL == 0 {
		goto bG
	}
	ed = ad
	ee = cg
bH:
	ef = cf
	eg = bJ
	eh = bH
	ei = H
	al = ed
	aq = ee
	ej = ae
	ek = af
	el = ch
	em = ab
	en = ag
	eo = ah
	ep = ai
	eq = aj
	er = ak
	es = B
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hM = m.G1
	if hM == 0 {
		goto bJ
	}
	aB = ef
	ey = eg
	ez = eh
	ar = ej
	as = ek
	at = el
	au = em
	av = en
	aw = eo
	ax = ep
	ay = eq
	an = er
	az = es
bK:
	eA = ey
	E = ez
	eB = ei
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hO = m.G1
	if hO == 0 {
		goto bM
	}
	ci = eA
	N = eB
bN:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(f == 25) != 0 {
		goto bO
	}
	bK = ci
bP:
	hT = m.G1
	if hT == 0 {
		goto bQ
	}
	aW = bK
bR:
	hU = m.G1
	if aW != 0 {
		goto bS
	}
	eD = 1
bT:
	if eD != 0 {
		goto bU
	}
	cj = aW
bV:
	hZ = m.G1
	if hZ == 0 {
		goto bW
	}
	aX = cj
bX:
	h0 = m.G1
	if aX != 0 {
		goto bY
	}
	eG = 1
bZ:
	if eG != 0 {
		goto b0
	}
	ck = aX
b1:
	h5 = m.G1
	if h5 == 0 {
		goto b2
	}
	aY = ck
b3:
	h6 = m.G1
	if aY != 0 {
		goto b4
	}
	eJ = 1
b5:
	if eJ != 0 {
		goto b6
	}
	cl = aY
b7:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(f == 29) != 0 {
		goto b8
	}
	bO = cl
b9:
	ie = m.G1
	if ie == 0 {
		goto ca
	}
	eP = bO
cb:
	cm = eP
cc:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(f == 30) != 0 {
		goto cd
	}
	bP = cm
ce:
	ij = m.G1
	if ij == 0 {
		goto cf
	}
	eS = bP
cg:
	cn = eS
ch:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(f == 31) != 0 {
		goto ci
	}
	bQ = cn
cj:
	in = m.G1
	if in == 0 {
		goto ck
	}
	eV = bQ
cl:
	co = eV
cm:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(f == 32) != 0 {
		goto cn
	}
	bR = co
co:
	ir = m.G1
	if bR != 0 {
		goto cp
	}
	eX = 1
cq:
	if eX == 0 {
		e = bR
		goto a
	}
	bS = bR
e:
	is = m.G1
	if is == 0 {
		goto cr
	}
	eZ = bS
	e0 = E
cs:
	it = m.G1
	if it == 0 {
		goto ct
	}
	e2 = eZ
cu:
	e = e2
a:
	iv = m.G1
	if iv == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 92
	fb = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(G)))
	fd = *(*int32)(unsafe.Add(a, uint32(G)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(G)+16))
	fg = *(*int32)(unsafe.Add(a, uint32(G)+20))
	fh = *(*int32)(unsafe.Add(a, uint32(G)+24))
	fi = *(*int32)(unsafe.Add(a, uint32(G)+28))
	fj = *(*int32)(unsafe.Add(a, uint32(G)+32))
	fk = *(*int32)(unsafe.Add(a, uint32(G)+36))
	fl = *(*int32)(unsafe.Add(a, uint32(G)+40))
	fm = *(*int32)(unsafe.Add(a, uint32(G)+44))
	fn = *(*int32)(unsafe.Add(a, uint32(G)+48))
	fo = *(*int32)(unsafe.Add(a, uint32(G)+52))
	fp = *(*int32)(unsafe.Add(a, uint32(G)+56))
	fq = *(*int32)(unsafe.Add(a, uint32(G)+60))
	fr = *(*int32)(unsafe.Add(a, uint32(G)+64))
	fs = *(*int32)(unsafe.Add(a, uint32(G)+68))
	iF = *(*int64)(unsafe.Add(a, uint32(G)+72))
	iG = *(*int64)(unsafe.Add(a, uint32(G)+80))
	ft = *(*int32)(unsafe.Add(a, uint32(G)+88))
	fu = *(*int32)(unsafe.Add(a, uint32(G)+4))
	K = fc
	c = fu
	d = fd
	cq = fe
	cr = ff
	cs = fg
	ct = fh
	cu = fi
	cv = fj
	cw = fk
	cx = fl
	cy = fm
	cz = fn
	cA = fo
	cB = fp
	cC = fq
	cD = fr
	cE = fs
	Y = iF
	Z = iG
	B = ft
	goto g
b:
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = x
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 4
	iB = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(I))) = g
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+36)) = ao
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(I)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(I)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(I)+56)) = s
	*(*int32)(unsafe.Add(a, uint32(I)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(I)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(I)+68)) = v
	*(*int64)(unsafe.Add(a, uint32(I)+72)) = y
	*(*int64)(unsafe.Add(a, uint32(I)+80)) = z
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = w
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 92
	m.StepsLeft = b
	return 0
h:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	f = fB
	goto i
j:
	cF = m.G0
	cG = cF - 16
	m.G0 = cG
	cH = cF
	ao = cG
	cI = 0
	cJ = 19503608
	goto k
m:
	cN = O * 20
	fE = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[64])))
	cO = fE & 7
	aZ = cO
	aA = cN
	a0 = base.B2i32(cO == 0)
	goto n
o:
	if a0 != 0 {
		di = aZ
		aG = aA
		aH = a0
		aI = bU
		aJ = bV
		aK = bW
		aL = bX
		aM = bY
		aN = bZ
		aO = b0
		aP = b1
		aQ = b2
		goto aB
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[65])))
	cP = 0
	Q = aA + 19503616
	R = fG
	S = aZ << 2
	T = aA + 19503628
	U = aA + 19503624
	V = aA + 19503620
	W = aA + 19503612
	X = aA + 19503608
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = R
	cT = A + P
	fI = *(*int32)(unsafe.Add(a, uint32(cT)))
	a1 = ao + 12
	C = fI
	D = cT
	goto s
t:
	cV = 1
	m.StepsLeft = b - 1
	fK = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, C, a1, cV, d)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == cV {
		g = K
		h = a1
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		y = Y
		z = Z
		w = B
		x = 0
		goto b
	}
	a2 = fK
	goto u
v:
	if a2 != 0 {
		e = a2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = C
	a3 = ao + 12
	goto w
x:
	b3 = 1
	m.StepsLeft = b - 1
	fO = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, R, a3, b3, d)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == b3 {
		g = K
		h = a3
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		y = Y
		z = Z
		w = B
		x = b3
		goto b
	}
	a4 = fO
	goto y
z:
	if a4 != 0 {
		e = a4
		goto a
	}
	aF = base.B2i32(A == 0)
	goto A
B:
	cW = fR
	goto C
D:
	cX = 1
	m.StepsLeft = b - 1
	fT = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, C, X, cX, d)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == cX {
		g = K
		h = aF
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		y = Y
		z = Z
		w = B
		x = 2
		goto b
	}
	a5 = fT
	goto E
F:
	if a5 != 0 {
		e = a5
		goto a
	}
	fW = *(*int32)(unsafe.Add(a, uint32(X)))
	a6 = fW
	goto G
H:
	cY = 1
	m.StepsLeft = b - 1
	fY = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, a6, D, cY, d)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == cY {
		g = K
		h = a6
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		y = Y
		z = Z
		w = B
		x = 3
		goto b
	}
	a7 = fY
	goto I
J:
	if a7 != 0 {
		e = a7
		goto a
	}
	cZ = base.B2i32(A == 4)
	if A == 4 {
		aE = cZ
		goto c
	}
	b4 = cZ
	goto K
L:
	c0 = 1
	m.StepsLeft = b - 1
	f2 = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, C, W, c0, d)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == c0 {
		g = K
		h = b4
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		y = Y
		z = Z
		w = B
		x = 4
		goto b
	}
	a8 = f2
	goto M
N:
	if a8 != 0 {
		e = a8
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(W)))
	a9 = f5
	goto O
P:
	c1 = 1
	m.StepsLeft = b - 1
	f7 = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, a9, D, c1, d)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == c1 {
		g = K
		h = a9
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		y = Y
		z = Z
		w = B
		x = 5
		goto b
	}
	ba = f7
	goto Q
R:
	if ba != 0 {
		e = ba
		goto a
	}
	c2 = base.B2i32(A == 8)
	if A == 8 {
		aE = c2
		goto c
	}
	b5 = c2
	goto S
T:
	c3 = 1
	m.StepsLeft = b - 1
	gb = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, C, Q, c3, d)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == c3 {
		g = K
		h = b5
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		y = Y
		z = Z
		w = B
		x = 6
		goto b
	}
	bb = gb
	goto U
V:
	if bb != 0 {
		e = bb
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(Q)))
	bc = ge
	goto W
X:
	c4 = 1
	m.StepsLeft = b - 1
	gg = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, bc, D, c4, d)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == c4 {
		g = K
		h = bc
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		y = Y
		z = Z
		w = B
		x = 7
		goto b
	}
	bd = gg
	goto Y
Z:
	if bd != 0 {
		e = bd
		goto a
	}
	c5 = base.B2i32(A == 12)
	if A == 12 {
		aE = c5
		goto c
	}
	b6 = c5
	goto aa
ab:
	c6 = 1
	m.StepsLeft = b - 1
	gk = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, C, V, c6, d)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == c6 {
		g = K
		h = b6
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		y = Y
		z = Z
		w = B
		x = 8
		goto b
	}
	be = gk
	goto ac
ad:
	if be != 0 {
		e = be
		goto a
	}
	gn = *(*int32)(unsafe.Add(a, uint32(V)))
	bf = gn
	goto ae
af:
	c7 = 1
	m.StepsLeft = b - 1
	gq = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, bf, D, c7, d)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == c7 {
		g = K
		h = bf
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		y = Y
		z = Z
		w = B
		x = 9
		goto b
	}
	bg = gq
	goto ag
ah:
	if bg != 0 {
		e = bg
		goto a
	}
	c8 = base.B2i32(A == 16)
	if A == 16 {
		aE = c8
		goto c
	}
	b7 = c8
	goto ai
aj:
	c9 = 1
	m.StepsLeft = b - 1
	gu = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, C, U, c9, d)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == c9 {
		g = K
		h = b7
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		y = Y
		z = Z
		w = B
		x = 10
		goto b
	}
	bh = gu
	goto ak
al:
	if bh != 0 {
		e = bh
		goto a
	}
	gx = *(*int32)(unsafe.Add(a, uint32(U)))
	bi = gx
	goto am
an:
	da = 1
	m.StepsLeft = b - 1
	gz = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, bi, D, da, d)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == da {
		g = K
		h = bi
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		y = Y
		z = Z
		w = B
		x = 11
		goto b
	}
	bj = gz
	goto ao
ap:
	if bj != 0 {
		e = bj
		goto a
	}
	db = base.B2i32(A == 20)
	if A == 20 {
		aE = db
		goto c
	}
	b8 = db
	goto aq
ar:
	dc = 1
	m.StepsLeft = b - 1
	gD = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, C, T, dc, d)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == dc {
		g = K
		h = b8
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		y = Y
		z = Z
		w = B
		x = 12
		goto b
	}
	bk = gD
	goto as
at:
	if bk != 0 {
		e = bk
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, uint32(T)))
	bl = gG
	goto au
av:
	dd = 1
	m.StepsLeft = b - 1
	gI = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, bl, D, dd, d)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == dd {
		g = K
		h = bl
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		y = Y
		z = Z
		w = B
		x = 13
		goto b
	}
	bm = gI
	goto aw
ax:
	de = gK
	goto ay
az:
	bn = A + 4
	df = base.B2i32(S != bn)
	if S != bn {
		cQ = df
		A = bn
		cR = C
		cS = D
		goto q
	}
	dg = df
	dh = bn
	goto aA
aC:
	dj = P + 20
	bo = O + 1
	dk = base.B2i32(bo != 1470)
	if bo != 1470 {
		cK = dk
		cL = aG
		cM = aH
		bU = aI
		bV = aJ
		bW = aK
		O = bo
		bX = aL
		P = dj
		bY = aM
		bZ = aN
		b0 = aO
		b1 = aP
		b2 = aQ
		goto l
	}
	dl = dk
	bp = bo
	bq = dj
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = 105
	br = ao + 12
	goto aF
aG:
	dm = 1
	m.StepsLeft = b - 1
	gP = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, 73, br, dm, d)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == dm {
		g = K
		h = br
		i = aG
		j = aH
		k = aI
		l = aJ
		n = aK
		o = bp
		p = aL
		q = bq
		r = aM
		s = aN
		t = aO
		u = aP
		v = aQ
		y = Y
		z = Z
		w = B
		x = 14
		goto b
	}
	bs = gP
	goto aH
aI:
	if bs != 0 {
		e = bs
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = 73
	bt = ao + 12
	goto aJ
aK:
	dn = 1
	m.StepsLeft = b - 1
	gT = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, 105, bt, dn, d)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == dn {
		g = K
		h = bt
		i = aG
		j = aH
		k = aI
		l = aJ
		n = aK
		o = bp
		p = aL
		q = bq
		r = aM
		s = aN
		t = aO
		u = aP
		v = aQ
		y = Y
		z = Z
		w = B
		x = 15
		goto b
	}
	bu = gT
	goto aL
aM:
	if bu != 0 {
		e = bu
		goto a
	}
	bv = 0
	gW = base.B2i32(K&1073741824 == bv)
	if K&1073741824 == bv {
		e = bv
		goto a
	}
	do = gW
	dp = bv
	dq = 19533036
	dr = 0
	goto aN
aP:
	aC = ac * 24
	gY = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[66])))
	b9 = gY & 7
	dF = 1
	if uint32(dF) < uint32(b9) {
		goto cw
	}
	dG = dF
cx:
	dH = ac & 536870911
	e6 = int64(1) << (uint(base.I64_extend_i32_u(dH)) % 64)
	ap = aC + 19533048
	dI = b9
	dJ = 0
	ad = aC + 19533044
	ae = aC + 19533024
	af = base.B2i32(dH == 6)
	ab = dG << 2
	ag = aC + 19533056
	ah = aC + 19533060
	ai = aC + 19533052
	aj = aC + 19533040
	ak = aC + 19533036
	L = e6 & 540431957423390527
	J = e6 & 36028794880032896
	goto aQ
cw:
	dG = b9
	goto cx
aS:
	dM = F + am
	g0 = *(*int32)(unsafe.Add(a, uint32(dM)))
	ca = dM
	H = g0
	goto aT
aU:
	m.StepsLeft = b - 1
	g2 = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, ae, 2, d)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		g = ap
		h = ca
		i = F
		j = H
		k = ad
		l = am
		n = ae
		o = af
		p = ac
		q = ab
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		y = L
		z = J
		w = B
		x = 16
		goto b
	}
	bw = g2
	goto aV
aW:
	if bw != 0 {
		e = bw
		goto a
	}
	aR = base.B2i32(F == 0)
	goto aX
aY:
	dN = g5
	goto aZ
a0:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(f == 17) != 0 {
		goto cy
	}
	bx = aR
cz:
	g9 = m.G1
	if bx != 0 {
		goto cA
	}
	dP = 1
cB:
	if dP == 0 {
		e = bx
		goto a
	}
	dQ = bx
	goto a1
cy:
	dO = 1
	m.StepsLeft = b - 1
	g7 = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, ak, dO, d)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == dO {
		g = ap
		h = aR
		i = F
		j = H
		k = ad
		l = am
		n = ae
		o = af
		p = ac
		q = ab
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		y = L
		z = J
		w = B
		x = 17
		goto b
	}
	bx = g7
	goto cz
cA:
	dP = g9
	goto cB
a2:
	by = dQ
	goto a3
a4:
	if by != 0 {
		aV = by
		goto d
	}
	aS = base.B2i32(F == 4)
	goto a5
a6:
	dR = hc
	goto a7
a8:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(f == 18) != 0 {
		goto cC
	}
	bz = aS
cD:
	hg = m.G1
	if bz != 0 {
		goto cE
	}
	dT = 1
cF:
	if dT == 0 {
		e = bz
		goto a
	}
	dU = bz
	goto a9
cC:
	dS = 1
	m.StepsLeft = b - 1
	he = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, aj, dS, d)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == dS {
		g = ap
		h = aS
		i = F
		j = H
		k = ad
		l = am
		n = ae
		o = af
		p = ac
		q = ab
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		y = L
		z = J
		w = B
		x = 18
		goto b
	}
	bz = he
	goto cD
cE:
	dT = hg
	goto cF
ba:
	hi = base.B2i32(J != 0)
	if J != 0 {
		aV = hi
		goto d
	}
	aT = base.B2i32(F == 8)
	goto bb
bc:
	dV = hj
	goto bd
be:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(f == 19) != 0 {
		goto cG
	}
	bA = aT
cH:
	hn = m.G1
	if bA != 0 {
		goto cI
	}
	dX = 1
cJ:
	if dX == 0 {
		e = bA
		goto a
	}
	cb = bA
	goto bf
cG:
	dW = 1
	m.StepsLeft = b - 1
	hl = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, ad, dW, d)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == dW {
		g = ap
		h = aT
		i = F
		j = H
		k = ad
		l = am
		n = ae
		o = af
		p = ac
		q = ab
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		y = L
		z = J
		w = B
		x = 19
		goto b
	}
	bA = hl
	goto cH
cI:
	dX = hn
	goto cJ
bg:
	if af != 0 {
		aV = cb
		goto d
	}
	aU = base.B2i32(F == 12)
	goto bh
bi:
	dY = hp
	goto bj
bk:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(f == 20) != 0 {
		goto cK
	}
	bB = aU
cL:
	ht = m.G1
	if ht == 0 {
		goto cM
	}
	d1 = bB
cN:
	cc = d1
	goto bl
cK:
	dZ = 1
	m.StepsLeft = b - 1
	hr = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, ap, dZ, d)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == dZ {
		g = ap
		h = aU
		i = F
		j = H
		k = ad
		l = am
		n = ae
		o = af
		p = ac
		q = ab
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		y = L
		z = J
		w = B
		x = 20
		goto b
	}
	bB = hr
	goto cL
cM:
	if bB != 0 {
		e = bB
		goto a
	}
	d0 = base.B2i32(F == 16)
	if F == 16 {
		cd = d0
		goto bq
	}
	d1 = d0
	goto cN
bm:
	d2 = 1
	m.StepsLeft = b - 1
	hv = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, ai, d2, d)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == d2 {
		g = ap
		h = cc
		i = F
		j = H
		k = ad
		l = am
		n = ae
		o = af
		p = ac
		q = ab
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		y = L
		z = J
		w = B
		x = 21
		goto b
	}
	bC = hv
	goto bn
bo:
	if bC != 0 {
		e = bC
		goto a
	}
	d3 = base.B2i32(F == 20)
	if F == 20 {
		ce = d3
		goto bv
	}
	d4 = d3
	goto bp
br:
	d5 = 1
	m.StepsLeft = b - 1
	hz = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, ag, d5, d)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == d5 {
		g = ap
		h = cd
		i = F
		j = H
		k = ad
		l = am
		n = ae
		o = af
		p = ac
		q = ab
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		y = L
		z = J
		w = B
		x = 22
		goto b
	}
	bD = hz
	goto bs
bt:
	if bD != 0 {
		e = bD
		goto a
	}
	d6 = base.B2i32(F == 24)
	if F == 24 {
		aV = d6
		goto d
	}
	d7 = d6
	goto bu
bw:
	d8 = 1
	m.StepsLeft = b - 1
	hD = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, ah, d8, d)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == d8 {
		g = ap
		h = ce
		i = F
		j = H
		k = ad
		l = am
		n = ae
		o = af
		p = ac
		q = ab
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		y = L
		z = J
		w = B
		x = 23
		goto b
	}
	bE = hD
	goto bx
by:
	d9 = hF
	goto bz
bA:
	bF = F + 4
	ea = base.B2i32(ab != bF)
	if ab != bF {
		dK = ea
		F = bF
		dL = H
		goto aR
	}
	bG = ea
	bH = bF
	goto bB
bC:
	eb = am + 24
	bI = ac + 1
	ec = base.B2i32(bI != 58)
	if bI != 58 {
		ds = ec
		dt = bG
		du = bH
		dv = H
		dw = ad
		am = eb
		dx = ae
		dy = af
		ac = bI
		dz = ab
		dA = ag
		dB = ah
		dC = ai
		dD = aj
		dE = ak
		e4 = L
		e5 = J
		goto aO
	}
	cf = ec
	cg = eb
	ch = bI
	goto bD
bE:
	m.StepsLeft = b - 1
	hJ = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, 304, 19534416, 2, d)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		g = cf
		h = bG
		i = bH
		j = H
		k = ad
		l = cg
		n = ae
		o = af
		p = ch
		q = ab
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		y = L
		z = J
		w = B
		x = 24
		goto b
	}
	bJ = hJ
	goto bF
bG:
	if bJ != 0 {
		e = bJ
		goto a
	}
	ed = 0
	ee = 19534464
	goto bH
bJ:
	aD = al * 28
	hN = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[67])))
	et = hN & 7
	eu = 1
	if uint32(eu) < uint32(et) {
		goto cO
	}
	ev = eu
cP:
	ew = 5
	ex = al & 13
	aB = aD + 19534480
	ey = ex
	ez = 0
	ar = aD + 19534448
	as = aD + 19534468
	at = ex - ew
	au = al&1073741823 - ew
	av = aD + 19534488
	aw = aD + 19534484
	ax = aD + 19534476
	ay = aD + 19534464
	an = ev << 2
	az = aD + 19534472
	goto bK
cO:
	ev = et
	goto cP
bM:
	eC = E + aq
	hP = *(*int32)(unsafe.Add(a, uint32(eC)))
	ci = eC
	N = hP
	goto bN
bO:
	m.StepsLeft = b - 1
	hR = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, N, ar, 3, d)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		g = aB
		h = ci
		i = E
		j = N
		k = al
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = av
		s = aw
		t = ax
		u = ay
		v = an
		y = L
		z = J
		w = az
		x = 25
		goto b
	}
	bK = hR
	goto bP
bQ:
	if bK != 0 {
		e = bK
		goto a
	}
	aW = base.B2i32(E == 0)
	goto bR
bS:
	eD = hU
	goto bT
bU:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(f == 26) != 0 {
		goto cQ
	}
	bL = aW
cR:
	hY = m.G1
	if bL != 0 {
		goto cS
	}
	eF = 1
cT:
	if eF == 0 {
		e = bL
		goto a
	}
	cj = bL
	goto bV
cQ:
	eE = 1
	m.StepsLeft = b - 1
	hW = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, N, ay, eE, d)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == eE {
		g = aB
		h = aW
		i = E
		j = N
		k = al
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = av
		s = aw
		t = ax
		u = ay
		v = an
		y = L
		z = J
		w = az
		x = 26
		goto b
	}
	bL = hW
	goto cR
cS:
	eF = hY
	goto cT
bW:
	switch au {
	case 0, 3:
	default:
		bS = cj
		goto e
	}
	aX = base.B2i32(E == 4)
	goto bX
bY:
	eG = h0
	goto bZ
b0:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(f == 27) != 0 {
		goto cU
	}
	bM = aX
cV:
	h4 = m.G1
	if bM != 0 {
		goto cW
	}
	eI = 1
cX:
	if eI == 0 {
		e = bM
		goto a
	}
	ck = bM
	goto b1
cU:
	eH = 1
	m.StepsLeft = b - 1
	h2 = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, N, as, eH, d)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == eH {
		g = aB
		h = aX
		i = E
		j = N
		k = al
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = av
		s = aw
		t = ax
		u = ay
		v = an
		y = L
		z = J
		w = az
		x = 27
		goto b
	}
	bM = h2
	goto cV
cW:
	eI = h4
	goto cX
b2:
	switch at {
	case 0, 3:
		bS = ck
		goto e
	default:
	}
	aY = base.B2i32(E == 8)
	goto b3
b4:
	eJ = h6
	goto b5
b6:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(f == 28) != 0 {
		goto cY
	}
	bN = aY
cZ:
	ia = m.G1
	if ia == 0 {
		goto c0
	}
	eM = bN
c1:
	cl = eM
	goto b7
cY:
	eK = 1
	m.StepsLeft = b - 1
	h8 = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, N, az, eK, d)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == eK {
		g = aB
		h = aY
		i = E
		j = N
		k = al
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = av
		s = aw
		t = ax
		u = ay
		v = an
		y = L
		z = J
		w = az
		x = 28
		goto b
	}
	bN = h8
	goto cZ
c0:
	if bN != 0 {
		e = bN
		goto a
	}
	eL = base.B2i32(E == 12)
	if E == 12 {
		cm = eL
		goto cc
	}
	eM = eL
	goto c1
b8:
	eN = 1
	m.StepsLeft = b - 1
	ic = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, N, ax, eN, d)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == eN {
		g = aB
		h = cl
		i = E
		j = N
		k = al
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = av
		s = aw
		t = ax
		u = ay
		v = an
		y = L
		z = J
		w = az
		x = 29
		goto b
	}
	bO = ic
	goto b9
ca:
	if bO != 0 {
		e = bO
		goto a
	}
	eO = base.B2i32(E == 16)
	if E == 16 {
		cn = eO
		goto ch
	}
	eP = eO
	goto cb
cd:
	eQ = 1
	m.StepsLeft = b - 1
	ih = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, N, aB, eQ, d)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == eQ {
		g = aB
		h = cm
		i = E
		j = N
		k = al
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = av
		s = aw
		t = ax
		u = ay
		v = an
		y = L
		z = J
		w = az
		x = 30
		goto b
	}
	bP = ih
	goto ce
cf:
	if bP != 0 {
		e = bP
		goto a
	}
	eR = base.B2i32(E == 20)
	if E == 20 {
		co = eR
		goto cm
	}
	eS = eR
	goto cg
ci:
	eT = 1
	m.StepsLeft = b - 1
	il = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, N, aw, eT, d)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == eT {
		g = aB
		h = cn
		i = E
		j = N
		k = al
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = av
		s = aw
		t = ax
		u = ay
		v = an
		y = L
		z = J
		w = az
		x = 31
		goto b
	}
	bQ = il
	goto cj
ck:
	if bQ != 0 {
		e = bQ
		goto a
	}
	eU = base.B2i32(E == 24)
	if E == 24 {
		bS = eU
		goto e
	}
	eV = eU
	goto cl
cn:
	eW = 1
	m.StepsLeft = b - 1
	ip = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, N, av, eW, d)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == eW {
		g = aB
		h = co
		i = E
		j = N
		k = al
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = av
		s = aw
		t = ax
		u = ay
		v = an
		y = L
		z = J
		w = az
		x = 32
		goto b
	}
	bR = ip
	goto co
cp:
	eX = ir
	goto cq
cr:
	bT = E + 4
	eY = base.B2i32(an != bT)
	if an != bT {
		eA = eY
		E = bT
		eB = N
		goto bL
	}
	eZ = eY
	e0 = bT
	goto cs
ct:
	e1 = 0
	cp = al + 1
	iu = base.B2i32(cp != 14)
	if cp != 14 {
		ef = iu
		eg = e1
		eh = e0
		ei = N
		al = cp
		aq = aq + 28
		ej = ar
		ek = as
		el = at
		em = au
		en = av
		eo = aw
		ep = ax
		eq = ay
		er = an
		es = az
		goto bI
	}
	e2 = e1
	goto cu
cv:
	m.G0 = ao + 16
	m.StepsLeft = b
	return e
}
